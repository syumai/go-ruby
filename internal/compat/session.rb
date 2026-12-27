# Single-threaded WASI cannot block waiting for a writer. A pipe holds
# bytes until consumed. Empty reads with an open writer would block.
class IO
  def self.pipe
    require 'stringio'
    data = +''.b
    reader = StringIO.new(data, 'r')
    writer = StringIO.new(data, 'a')
    class << reader
      undef_method :size, :length, :seek, :rewind
    end
    reader.define_singleton_method(:writer_closed?) { writer.closed? }
    reader.define_singleton_method(:read_nonblock) do |length, buffer = nil, exception: true|
      if !writer.closed? && eof? && length > 0
        raise IO::EAGAINWaitReadable if exception
        next :wait_readable
      end
      super(length, buffer, exception: exception)
    end
    reader.define_singleton_method(:read) do |*args|
      raise Errno::EAGAIN if !writer.closed? && eof? && args.first != 0
      super(*args)
    end
    return reader, writer unless block_given?
    begin
      yield reader, writer
    ensure
      reader.close
      writer.close
    end
  end
end
