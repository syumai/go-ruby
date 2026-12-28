require 'nio'

buffer = NIO::ByteBuffer.new(8)
buffer.put('abc')
buffer.flip
raise 'unexpected result' unless buffer.get == 'abc'
