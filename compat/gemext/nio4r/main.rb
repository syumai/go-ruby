require "nio"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("nio4r") == "2.8.1"
raise unless NIO::Selector.method(:__native_backends).source_location.first.include?("/gruby_entry_")
raise unless NIO::Selector.__native_backends.include?(:select)
buf = NIO::ByteBuffer.new(8)
%w[get << flip reset compact __native_read_from __native_write_to].each do |name|
  raise name unless buf.method(name).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
raise unless buf.capacity == 8 && buf.remaining == 8
buf << "a\0bc"
buf.flip
raise unless buf.get(2) == "a\0"
buf.mark
GC.start
raise unless buf.get == "bc" && buf.full?
buf.reset
buf.compact
buf << "de"
buf.flip
raise unless buf.to_a == "bcde".bytes
raise unless buf.get == "bcde"
begin
  buf.get(1)
  raise "underflow accepted"
rescue NIO::ByteBuffer::UnderflowError
end
begin
  buf.clear << "123456789"
  raise "overflow accepted"
rescue NIO::ByteBuffer::OverflowError
end
begin
  NIO::ByteBuffer.new(16385)
  raise "oversized buffer accepted"
rescue ArgumentError
end
class GuestStream
  def to_io = self
  def read_nonblock(n, exception:) = "x\0z".b.byteslice(0, n)
  def write_nonblock(data, exception:)
    raise unless data == "x\0z".b
    2
  end
end
stream = GuestStream.new
buf.clear
raise unless buf.read_from(stream) == 3
buf.flip
raise unless buf.write_to(stream) == 2 && buf.get == "z"
begin
  buf.write_to(stream)
  raise "empty write accepted"
rescue NIO::ByteBuffer::UnderflowError
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} nio4r 2.8.1 ByteBuffer"
