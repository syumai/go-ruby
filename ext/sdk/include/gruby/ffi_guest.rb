# Operations that need a guest address, clock, process or descriptor use
# the VM's own resources. Never pass guest addresses to the host libc.
module FFI
  module GuestLibC
    class Allocation < Pointer
      def initialize(size)
        raise RangeError unless Integer === size && (0..16_777_216).cover?(size)
        allocate_bytes(1, size)
      end
      def release = release_storage
    end

    class Stream < Pointer
      attr_reader :file
      def initialize(path, mode)
        allocate_bytes(1, 0)
        @file = File.open(path, mode)
      end
    end

    def self.call(op, a = nil, b = nil, c = nil, d = nil)
      case op
      when :getpid
        Process.pid
      when :read
        raise ArgumentError unless Integer === a && AbstractMemory === b && Integer === c && (0..b.size).cover?(c)
        begin
          # The descriptor belongs to WASI. Leave ownership with its caller.
          io = IO.for_fd(a, autoclose: false)
          data = io.sysread(c)
          b.write_bytes(data)
          data.bytesize
        rescue EOFError
          0
        rescue SystemCallError => e
          LastError.error = e.errno
          -1
        end
      when :malloc
        Allocation.new(a)
      when :realloc
        return Allocation.new(b) if a.nil? || (Pointer === a && a.null?)
        raise ArgumentError unless Allocation === a
        copy = Allocation.new(b)
        copy.write_bytes(a.read_bytes([a.size, b].min))
        a.release
        copy
      when :free
        return if a.nil? || (Pointer === a && a.null?)
        raise ArgumentError unless Allocation === a
        a.release
        nil
      when :strdup
        raise ArgumentError unless String === a && !a.include?("\0")
        Allocation.new(a.bytesize + 1).put_string(0, a)
      when :gettimeofday
        raise ArgumentError unless b.nil? || (Pointer === b && b.null?)
        now = Time.now
        a.write_bytes([now.to_i, now.usec].pack(FORMATS.fetch(:long) * 2))
        0
      when :memset, :memcpy
        raise ArgumentError unless AbstractMemory === a && Integer === c && (0..a.size).cover?(c)
        if op == :memset
          a.write_bytes((Integer(b) & 255).chr.b * c)
        else
          a.__copy_from__(b, c)
        end
      when :fopen
        raise ArgumentError unless String === a && String === b
        begin
          Stream.new(a, b)
        rescue SystemCallError => e
          LastError.error = e.errno
          Pointer::NULL
        end
      when :fclose
        raise ArgumentError unless Stream === a
        a.file.close
        0
      when :fwrite
        raise ArgumentError unless Stream === d && Integer === b && Integer === c && b >= 0 && c >= 0
        return 0 if b.zero? || c.zero?
        data = String === a ? a.byteslice(0, b * c) : a.read_bytes(b * c)
        raise ArgumentError unless data.bytesize == b * c
        d.file.write(data) / b
      else
        raise ArgumentError, "unknown guest function"
      end
    end
  end
end
