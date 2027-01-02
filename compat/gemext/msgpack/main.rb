require "msgpack"
[MessagePack, MessagePack::Factory.new].each do |codec|
  raise unless codec.unpack([0xdf, 1, 0, 1].pack("CNCC")) == {0 => 1}
  begin
    codec.unpack([0xdf, 0x80000001, 0, 1].pack("CNCC"))
    raise "truncated map accepted"
  rescue EOFError
  end
end
raise unless RUBY_PLATFORM == "wasm64-wasi" && GRUBY_NATIVE_GEMS.fetch("msgpack") == "1.8.8"
raise unless MessagePack.method(:__native_pack).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
[0, 127, 128, 255, 256, 65536, 1 << 40, (1 << 64) - 1, -33, -200, -(1 << 40), 1.5,
 nil, false, true, "日本語", "\x00\xff".b, [1, 2, nil], {"nested" => ["a", true, {"id" => 123}]}].each do |value|
  bytes = MessagePack.__native_pack(value)
  raise value.inspect unless bytes == MessagePack.__wasm_pack(value) && bytes == MessagePack.pack(value)
  raise value.inspect unless MessagePack.unpack(bytes) == value
end
raise unless MessagePack.__native_pack(:title) == MessagePack.__wasm_pack(:title)
[{"id".encode("US-ASCII") => [42]}, "a" * 70000].each do |value|
  raise unless MessagePack.dump(value) == MessagePack.__wasm_pack(value)
end
require "stringio"
sink = StringIO.new("".b)
raise unless MessagePack.pack([42, "雪"], sink).nil?
raise unless sink.string == MessagePack.__wasm_pack([42, "雪"])
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} msgpack 1.8.8 packer"
