require "gruby_msgpack"
module MessagePack
  class << self
    alias __wasm_pack pack
    def pack(value, io = nil, options = nil)
      if (io.nil? || io.is_a?(IO) || (defined?(StringIO) && io.is_a?(StringIO))) && options.nil? && DefaultFactory.registered_types(:packer).empty? &&
          __native_packable?(value, 0)
        begin
          bytes = __native_pack(value)
        rescue ArgumentError, RangeError
          return __wasm_pack(value, io, options)
        end
        return bytes unless io
        # Guest IO must only be called once, even if write raises.
        io.write(bytes)
        return nil
      end
      __wasm_pack(value, io, options)
    end
    alias dump pack

    private
    # The SDK wire representation distinguishes UTF-8 and raw bytes only.
    # Delegate transcoding, custom types and oversized containers to the gem.
    def __native_packable?(value, depth)
      return false if depth > 16
      case value
      when String
        value.instance_of?(String) && value.bytesize < 64000 &&
          (value.encoding == Encoding::UTF_8 || value.encoding == Encoding::BINARY)
      when Array
        value.instance_of?(Array) && value.length < 4096 &&
          value.all? { |v| __native_packable?(v, depth + 1) }
      when Hash
        value.instance_of?(Hash) && value.length < 2048 &&
          value.all? { |k, v| __native_packable?(k, depth + 1) && __native_packable?(v, depth + 1) }
      when Symbol, Integer, Float, true, false, nil then true
      else false
      end
    end
  end
end

# Recursive extensions call back into Ruby and then re-enter the C unpacker.
# Bound these crossings before the Wasm stack traps. Ordinary container
# nesting still uses the upstream unpacker's own stack.
module MessagePack
  module WasmReadDepth
    def read
      depth = Thread.current[:gruby_msgpack_read_depth].to_i
      begin
        raise StackError, "stack level too deep" if depth >= 32
        Thread.current[:gruby_msgpack_read_depth] = depth + 1
        super
      ensure
        Thread.current[:gruby_msgpack_read_depth] = depth.zero? ? nil : depth
      end
    end
  end
  Unpacker.prepend(WasmReadDepth)
end

module MessagePack
  # The upstream map32 decoder multiplies the count by two in size_t.
  # On wasm32 that can wrap to a small number and accept truncated input.
  # For a complete string, each key and value needs at least one byte.
  module CheckedMapSize
    def load(source, options = nil)
      if String === source && source.getbyte(0) == 0xdf && source.bytesize >= 5
        pairs = source.unpack1("@1N")
        raise EOFError, "incomplete map" if pairs >= (1 << 31) && pairs * 2 > source.bytesize - 5
      end
      super
    end
    alias unpack load
  end
  singleton_class.prepend(CheckedMapSize)
  Factory.prepend(CheckedMapSize)
end
