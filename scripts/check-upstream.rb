# Compare the native package to an independently unpacked copy of the pinned
# source gem. Require the complete mkmf object set, not a replacement bridge.
require "json"
require "digest"
require "tmpdir"
require "rubygems/package"

dir, name, feature, *objects = ARGV
gems = JSON.parse(File.read("#{dir}/gruby-extension.json")).fetch("Gems")
if name == "--rails"
  targets = [
    %w[bigdecimal bigdecimal bigdecimal.o missing.o],
    %w[bootsnap bootsnap/bootsnap bootsnap.o],
    %w[date date_core date_core.o date_parse.o date_strftime.o date_strptime.o],
    %w[ffi ffi_c],
    %w[io-console io/console console.o],
    %w[json json/ext/generator generator.o],
    %w[json json/ext/parser parser.o],
    %w[msgpack msgpack/msgpack],
    %w[nio4r nio4r_ext bytebuffer.o monitor.o nio4r_ext.o selector.o],
    %w[nokogiri nokogiri/nokogiri],
    %w[openssl openssl],
    %w[prism prism/prism],
    %w[rbs rbs_extension],
    %w[sqlite3 sqlite3/sqlite3_native aggregator.o backup.o database.o exception.o sqlite3.o statement.o]
  ]
  actual = gems.flat_map { |id, gem| gem.fetch("features").map { |m| [id, m.fetch("feature")] } }
  abort "unexpected Rails extension set" unless actual.sort == targets.map { |t| t.take(2) }.sort
else
  targets = [[name, feature, *objects]]
end

targets.each do |name, feature, *objects|
  gem = gems.fetch(name)
  id = "#{name}-#{gem.fetch("version")}"
  cache = ENV.fetch("GRUBY_GEM_CACHE") do
    base = RUBY_PLATFORM.include?("darwin") ? File.expand_path("~/Library/Caches") :
      ENV.fetch("XDG_CACHE_HOME", File.expand_path("~/.cache"))
    File.join(base, "gruby/gems")
  end
  archive = File.join(cache, "#{id}.gem")
  abort "wrong archive for #{id}" unless Digest::SHA256.file(archive).hexdigest == gem.fetch("sha")
  mod = gem.fetch("features").find { |m| m.fetch("feature") == feature } or abort "missing #{feature}"
  abort "wrong target for #{id}" unless mod.fetch("feature") == feature
  if name == "sqlite3"
    # Both load and link artifacts must resolve SQLite calls privately.
    %w[module.o module.so].each do |file|
      path = File.join(dir, "modules", mod.fetch("entry"), file)
      refs = IO.popen(["nm", "-u", path], &:read)
      abort "unresolved SQLite dependency in #{file}" unless $?.success? && !refs.match?(/\b_?sqlite3_/)
    end
  end
  Dir.mktmpdir do |root|
    Gem::Package.new(archive).extract_files(root)
    if name == "openssl"
      objects = Dir.glob("ext/openssl/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
    elsif name == "nokogiri"
      objects = Dir.glob("{ext/nokogiri,gumbo-parser/src}/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
    elsif name == "ffi"
      objects = Dir.glob("ext/ffi_c/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
    elsif name == "msgpack"
      objects = Dir.glob("ext/msgpack/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
    elsif name == "rbs"
      objects = Dir.glob("{ext/rbs_extension,src}/**/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
    elsif name == "prism"
      objects = Dir.glob("{ext/prism,src}/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
    end
    abort "wrong object set for #{id}" unless mod.fetch("objects").sort == objects.sort
    expected = Dir.glob(name == "nokogiri" ? "{ext,src,include,wasm,gumbo-parser}/**/*" : "{ext,src,include,wasm}/**/*", base: root).sort.filter_map do |file|
      path = File.join(root, file)
      "#{Digest::SHA256.file(path).hexdigest}  #{file}\n" if File.file?(path)
    end.join
    actual = File.read("#{dir}/licenses/#{id}/UPSTREAM.sha256")
    abort "upstream source mismatch for #{id}" if expected.empty? || actual != expected
  end
  puts "verified #{id} #{feature} (#{objects.size} objects)"
end
