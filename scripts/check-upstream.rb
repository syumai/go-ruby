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
mod = gem.fetch("features").fetch(0)
abort "wrong target for #{id}" unless mod.fetch("feature") == feature
abort "wrong object set for #{id}" unless mod.fetch("objects").sort == objects.sort
Dir.mktmpdir do |root|
  Gem::Package.new(archive).extract_files(root)
  expected = Dir.glob("{ext,src,include}/**/*", base: root).sort.filter_map do |file|
    path = File.join(root, file)
    "#{Digest::SHA256.file(path).hexdigest}  #{file}\n" if File.file?(path)
  end.join
  actual = File.read("#{dir}/licenses/#{id}/UPSTREAM.sha256")
  abort "upstream source mismatch for #{id}" if expected.empty? || actual != expected
end
puts "verified #{id} #{feature} (#{objects.size} objects)"
