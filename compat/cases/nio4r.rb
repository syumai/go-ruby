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
