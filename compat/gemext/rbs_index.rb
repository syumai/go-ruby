# Build a file:// RubyGems index from only the gruby-verified archives.
# Read package metadata without running any gem's extensions or scripts.
require "rubygems/package"
require "digest"
require "fileutils"
require "zlib"

manifest, cache, root, *extra = ARGV
base = File.join(root, "mirror")
quick = File.join(base, "quick", "Marshal.4.8")
FileUtils.mkdir_p(quick)
FileUtils.mkdir_p(File.join(base, "gems"))
pins = [manifest, *extra].flat_map { |path| File.readlines(path, chomp: true) }
specs = pins.sort.map do |line|
  name, version, sha = line.split
  file = File.join(cache, "#{name}-#{version}.gem")
  abort "bad checksum for #{name}" unless Digest::SHA256.file(file).hexdigest == sha
  spec = Gem::Package.new(file).spec
  abort "unexpected package #{name}" unless spec.full_name == "#{name}-#{version}"
  FileUtils.cp(file, File.join(base, "gems"))
  File.binwrite(File.join(quick, "#{spec.full_name}.gemspec.rz"), Zlib::Deflate.deflate(Marshal.dump(spec)))
  [spec.name, spec.version, spec.platform.to_s]
end
latest = specs.group_by(&:first).values.map { |group| group.max_by { |row| row[1] } }
{"specs" => specs, "latest_specs" => latest, "prerelease_specs" => []}.each do |name, index|
  Zlib::GzipWriter.open(File.join(base, "#{name}.4.8.gz")) do |gz|
    gz.mtime = 0
    gz.write(Marshal.dump(index))
  end
end
# The guest home is /tmp. Bundler.with_unbundled_env removes BUNDLE_* variables.
config = File.join(root, "tmp", ".bundle")
FileUtils.mkdir_p(config)
File.write(File.join(config, "config"), %Q{BUNDLE_MIRROR__HTTPS://RUBYGEMS__ORG/: "file:///mirror/"\n})
# RubyGems itself uses its own source list independently of Bundler.
File.write(File.join(root, "tmp", ".gemrc"), "---\n:sources:\n- file:///mirror/\n")
