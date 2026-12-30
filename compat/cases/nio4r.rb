require 'nio'

buffer = NIO::ByteBuffer.new(8)
buffer.put('abc')
buffer.flip
raise 'unexpected result' unless buffer.get == 'abc'

reader, writer = IO.pipe
selector = NIO::Selector.new
monitor = selector.register(reader, :r)
waiter = Fiber.new { selector.select }
raise unless waiter.resume.nil? && waiter.alive?
selector.wakeup
raise unless waiter.resume == [] && !waiter.alive?
waiter = Fiber.new { selector.select }
waiter.resume
writer.close
raise unless waiter.resume == [monitor] && monitor.readable?

selector.deregister(reader)
reader.close
require "socket"
TCPServer.open("127.0.0.1", 0) do |listener|
  monitor = selector.register(listener, :r)
  raise if selector.select(0)
  TCPSocket.open("localhost", listener.local_address.ip_port) do |client|
    raise unless selector.select(0) == [monitor]
    listener.accept.close
    raise unless client.read(1).nil?
  end
end
