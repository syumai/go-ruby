require "gruby_msgpack"
module MessagePack
  class << self
    alias __wasm_pack pack
    def pack(value, io = nil, options = nil)
      if io.nil? && options.nil? && DefaultFactory.registered_types(:packer).empty? &&
          __native_packable?(value, 0)
        begin
          return __native_pack(value)
        rescue ArgumentError, RangeError
          # The Wasm implementation can handle values beyond the SDK frame.
        end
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
