# Compare the native package to an independently unpacked copy of the pinned
# source gem. Require the complete mkmf object set, not a replacement bridge.
require "json"
require "digest"
require "tmpdir"
require "rubygems/package"

dir, name, feature, *objects = ARGV
gem = JSON.parse(File.read("#{dir}/gruby-extension.json")).fetch("Gems").fetch(name)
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
Dir.mktmpdir do |root|
  Gem::Package.new(archive).extract_files(root)
  if name == "nokogiri"
    objects = Dir.glob("ext/nokogiri/*.c", base: root).map { |path| File.basename(path, ".c") + ".o" }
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
  expected = Dir.glob("{ext,src,include,wasm}/**/*", base: root).sort.filter_map do |file|
    path = File.join(root, file)
    "#{Digest::SHA256.file(path).hexdigest}  #{file}\n" if File.file?(path)
  end.join
  actual = File.read("#{dir}/licenses/#{id}/UPSTREAM.sha256")
  abort "upstream source mismatch for #{id}" if expected.empty? || actual != expected
end
puts "verified #{id} #{feature} (#{objects.size} objects)"
