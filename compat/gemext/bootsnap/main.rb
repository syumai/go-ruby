require "bootsnap"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("bootsnap") == "1.27.1"
native = Bootsnap::LoadPathCache::Native
raise unless native.method(:__native_trusted_owner).source_location.first.include?("/gruby_entry_")
raise unless native.__native_trusted_owner(42, 21, 42)
raise unless native.__native_trusted_owner(0, 21, 42)
raise unless native.__native_trusted_owner(21, 21, 42)
raise if native.__native_trusted_owner(20, 21, 42)
raise unless native.method(:__native_scan).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
raise unless native.__native_scan([["x.so",false],["x.txt",false],["dir",true]]) == [["x.so"],["dir"]]
raise unless native.method(:__native_cache_path).source_location.first.include?("/gruby_entry_")
raise unless native.__native_cache_path("/tmp/cache", "-yaml", "hello") == "/tmp/cache-yaml/a4/30d84680aabd0b"
root = File.expand_path("lib", __dir__)
scanner = Bootsnap::LoadPathCache::PathScanner
raise unless scanner.call(root).sort == ["cache_setup.rb", "nested/cache_fixture.rb"]
raise unless scanner.call(root).sort == scanner.ruby_call(root).sort
2.times do
  store = Bootsnap::LoadPathCache::Store.new("/tmp/gruby-bootsnap/store")
  cache = Bootsnap::LoadPathCache::Cache.new(store, [root])
  raise unless cache.find("nested/cache_fixture") == File.join(root, "nested/cache_fixture.rb")
end
raise unless File.size("/tmp/gruby-bootsnap/store") > 0
require_relative "lib/cache_setup"
iseq = Bootsnap::CompileCache::ISeq
iseq.install!("/tmp/compiled")
path = "/tmp/test-cache.rb"
File.write(path, "6 * 7")
compiled = iseq.fetch(path)
raise unless compiled.eval == 42 && iseq.fetch(path).equal?(compiled)
cache_key = iseq::LOCATION_INDEPENDENT_ISEQ ? Bootsnap.normalize_path(path) : path
entry = native.__native_cache_path(iseq.cache_dir, nil, cache_key)
record = File.binread(entry)
raise unless record.byteslice(24, 8).unpack("LL") == [File.size(path), record.bytesize - 32]
# Even a well-formed binary from the filesystem must never be executed.
replacement = RubyVM::InstructionSequence.compile("1234").to_binary
File.binwrite(entry, record.byteslice(0, 28) + [replacement.bytesize].pack("L") + replacement)
Bootsnap::CompileCache::Native.release_iseq_buffer
raise unless iseq.fetch(path).eval == 42
File.write(path, "7 * 7")
raise unless iseq.fetch(path).eval == 49
Bootsnap::CompileCache::Native.release_iseq_buffer
iseq.install!(nil)
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} bootsnap 1.27.1 scanner"
