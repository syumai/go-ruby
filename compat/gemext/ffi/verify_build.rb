# The suite's MAKE command runs inside a child Wasm VM. Only an up-to-date
# build for the exact input set and invocation can be reused here.
require "json"
require "digest/sha2"
manifest = JSON.parse(File.binread("/ffi-build.json"))
abort "different fixture make arguments" unless ARGV == manifest.fetch("args")
files = Dir["*.c", "*.h", "GNUmakefile", "libtest.so"].sort
abort "different fixture files" unless files == manifest.fetch("files").keys.sort
files.each do |path|
  digest = Digest::SHA256.hexdigest(File.binread(path))
  abort "stale fixture #{path}" unless digest == manifest["files"][path]
end
puts "Verified prebuilt FFI fixture #{manifest["files"]["libtest.so"]}"
