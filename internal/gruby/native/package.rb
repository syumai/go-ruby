# Executed by the host CRuby selected with GRUBY_RUBY.
require "rubygems/package"
require "rbconfig"
require "digest"
require "json"
require "tmpdir"
require "tempfile"
require "shellwords"
require "fileutils"
require "open-uri"

abort "native extensions require CRuby 4.1 or later" unless RUBY_ENGINE == "ruby" && RUBY_VERSION >= "4.1"
CFG = RbConfig::CONFIG
DEST, LOCK, PINS, RESOLVE, CACHE, *sources = ARGV
OFFLINE = ENV["GRUBY_OFFLINE"] == "1"
DEFAULTS = DEFAULT_PINS.lines.to_h { |l| n,v,d = l.split; [n,[v,d]] }
KNOWN = %w[
  bcrypt bigdecimal bootsnap date debug erb json msgpack prism puma racc rbs
  sqlite3 stringio strscan websocket-driver nokogiri pg mysql2 nio4r openssl
  psych ffi io-console zlib digest oj yajl-ruby redcarpet rmagick
  concurrent-ruby-ext bson ruby-prof hiredis-client google-protobuf
]

def fetch(name, version, sha)
  abort "invalid gem name/version" unless name.match?(/\A[\w.-]+\z/) && version.match?(/\A\d[\w.-]*\z/)
  file = "#{name}-#{version}.gem"
  path = File.join(CACHE, file)
  unless sha
    abort "missing source digest for #{file}" if OFFLINE || (!LOCK.empty? && RESOLVE != "true")
    url = "https://rubygems.org/api/v2/rubygems/#{name}/versions/#{version}.json?platform=ruby"
    data = JSON.parse(URI.open(url, &:read))
    abort "invalid metadata for #{file}" unless data.values_at("name","version","platform") == [name,version,"ruby"]
    sha = data.fetch("sha")
  end
  unless File.file?(path)
    abort "offline: missing #{file}" if OFFLINE
    FileUtils.mkdir_p(CACHE)
    Tempfile.create(["download", ".gem"], CACHE) do |tmp|
      URI.open("https://rubygems.org/gems/#{file}") { |io| IO.copy_stream(io, tmp) }
      tmp.close
      abort "checksum mismatch for #{file}" unless Digest::SHA256.file(tmp.path).hexdigest == sha
      File.rename(tmp.path, path)
    end
  end
  abort "checksum mismatch for #{file}" unless Digest::SHA256.file(path).hexdigest == sha
  path
end

def inputs(sources)
  if LOCK.empty?
    return sources.map do |source|
      next File.absolute_path(source) if source.end_with?(".gem")
      name, version = source.split("@", 2)
      pinned, sha = DEFAULTS[name]
      version ||= pinned
      abort "specify #{name}@VERSION" unless version
      fetch(name, version, version == pinned ? sha : nil)
    end
  end
  lock = File.read(LOCK)
  hashes = {}
  unless PINS.empty?
    File.foreach(PINS) do |line|
      n,v,d = line.split
      next unless n
      abort "conflicting pins for #{n}" if hashes.fetch([n,v],d) != d
      hashes[[n,v]] = d
    end
  end
  lock.scan(/^  ([\w.-]+) \(([\w.]+)\) sha256=(\h{64})$/) do |n,v,d|
    abort "conflicting checksum for #{n}" if hashes.fetch([n,v],d) != d
    hashes[[n,v]] = d
  end
  specs = lock.scan(/^GEM\n((?:[ \t].*\n)*)/).flat_map { |block| block.first.scan(/^    ([\w.-]+) \(([\w.]+)(?:-[^)]*)?\)$/) }
  specs.uniq.filter_map do |n,v|
    next unless KNOWN.include?(n)
    pinned, sha = DEFAULTS[n]
    fetch(n, v, hashes[[n,v]] || (v == pinned ? sha : nil))
  end
end

def run(*cmd)
  system(*cmd, exception: true)
end

def compile(root, name, ext)
  Dir.chdir(File.join(root, File.dirname(ext))) do
    args = %w[nokogiri sqlite3].include?(name) ? ["--enable-system-libraries"] : []
    args.concat(Shellwords.split(ENV["GRUBY_BUILD_#{name.upcase.tr('-', '_')}"].to_s))
    run(RbConfig.ruby, File.basename(ext), *args)
    File.open("Makefile", "a") do |file|
      file.puts <<~MAKE
        gruby-info:
        \t@echo "$(target_prefix)/$(TARGET)"
        \t@echo "$(DLLIB)"
        \t@echo "$(OBJS)"
        \t@echo "$(LIBPATH) $(LOCAL_LIBS) $(LIBS)"
      MAKE
    end
    run("make", "-j4", "all")
    feature, shared, objects, libs = IO.popen(["make", "-s", "gruby-info"], &:readlines).map(&:strip)
    abort "cannot inspect mkmf targets for #{name}" unless $?.success? && libs && !objects.empty?
    feature = feature.delete_prefix("/")
    abort "bad extension target #{feature}" unless feature.match?(%r{\A(?:[\w.-]+/)*\w+\z}) && !feature.include?("..")
    symbol = "Init_" + File.basename(feature)
    Dir.mkdir(File.join(DEST,"objects")) unless Dir.exist?(File.join(DEST,"objects"))
    obj = File.join(DEST, "objects", symbol + ".o")
    abort "duplicate symbol #{symbol}" if File.exist?(obj)
    dest = File.join(DEST,"shared",feature + "." + CFG["DLEXT"])
    FileUtils.mkdir_p(File.dirname(dest))
    FileUtils.cp(shared, dest)
    flags = Shellwords.split(libs).reject { |arg| arg.start_with?("-lruby") }
    # Some extconfs (notably Nokogiri) build private archives in the
    # temporary source tree. Fold these into the relocatable object.
    archives = flags.select { |f| f.end_with?(".a") && File.file?(f) }
    flags -= archives
    flags.reject! { |f| f == "-L." || f.start_with?("-L#{root}/") }
    inputs = Shellwords.split(objects) + archives
    if RUBY_PLATFORM.include?("darwin")
      run("ld", "-r", "-exported_symbol", "_#{symbol}", "-o", obj, *inputs)
    else
      run("ld", "-r", "-o", obj, *inputs)
      run("objcopy", "--keep-global-symbol=#{symbol}", obj)
    end
    {feature:, symbol:, flags:}
  end
end

gems = {}
inputs(sources).each do |archive|
  package = Gem::Package.new(archive)
  spec = package.spec
  name = spec.name
  abort "expected source gem #{spec.full_name}" unless spec.platform == "ruby" && !spec.extensions.empty? && File.basename(archive) == spec.full_name + ".gem"
  abort "duplicate gem #{name}" if gems.key?(name)
  warn "Building #{spec.full_name}"
  Dir.mktmpdir do |root|
    root = File.realpath(root)
    package.extract_files(root)
    FileUtils.mkdir_p("#{DEST}/specifications")
    File.write("#{DEST}/specifications/#{spec.full_name}.gemspec", spec.to_ruby_for_cache)
    lib = File.join(DEST,"gems",spec.full_name,"lib")
    FileUtils.mkdir_p(lib)
    FileUtils.cp_r("#{root}/lib/.", lib) if File.directory?("#{root}/lib")
    %w[stdlib core data].each do |dir|
      FileUtils.cp_r("#{root}/#{dir}", File.dirname(lib)) if File.directory?("#{root}/#{dir}")
    end
    notices = File.join(DEST,"licenses",spec.full_name)
    FileUtils.mkdir_p(notices)
    Dir.glob("#{root}/{LICENSE*,COPYING*,LICENCE*,NOTICE*,LEGAL*}", File::FNM_CASEFOLD).each do |path|
      FileUtils.cp(path, notices) if File.file?(path)
    end
    File.write("#{notices}/REVIEW.txt", "Check #{spec.full_name} license") if Dir.empty?(notices)
    features = spec.extensions.map { |ext| compile(root, name, ext) }
    gems[name] = {version: spec.version.to_s, sha: Digest::SHA256.file(archive).hexdigest, features:}
  end
end
abort "no native extensions selected" if gems.empty?
File.write("#{DEST}/gruby-extension.json", JSON.pretty_generate(ABI: 1, Mode: "cruby-native", Target: RUBY_DESCRIPTION, Gems: gems))
