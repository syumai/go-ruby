require "gruby_json"
require "gruby_json_parser"
class << JSON
  alias __wasm_parse parse
  def parse(source, **opts)
    if opts.empty? && source.instance_of?(String) && source.bytesize < 64000 &&
        source.encoding == Encoding::UTF_8 && source.valid_encoding?
      begin
        return __native_parse(source)
      rescue ArgumentError, RangeError
        # Let Wasm report parser diagnostics and handle larger frames.
      end
    end
    __wasm_parse(source, **opts)
  end

  alias __wasm_generate generate
  def generate(value, opts = nil)
    unless opts.nil?
      keys = %i[indent space space_before array_nl object_nl]
      unless opts.instance_of?(Hash) && (opts.keys - keys).empty? &&
          opts.values.all? { |s| s.instance_of?(String) && s.ascii_only? && !s.empty? && s.bytesize < 1024 }
        return __wasm_generate(value, opts)
      end
    end
    return __wasm_generate(value, opts) unless __native_json?(value, 0)
    begin
      opts ? __native_format(value, opts.values_at(*keys)) : __native_generate(value)
    rescue ArgumentError, RangeError
      __wasm_generate(value, opts)
    end
  end

  private
  def __native_json?(value, depth)
    return false if depth > 16
    case value
    when String
      value.instance_of?(String) && value.encoding == Encoding::UTF_8 &&
        value.valid_encoding? && value.bytesize < 64000
    when Symbol
      __native_json?(value.name, depth)
    when Integer
      value.bit_length <= 62
    when Float
      value.finite?
    when Array
      value.instance_of?(Array) && value.size < 4096 && value.all? { |v| __native_json?(v, depth + 1) }
    when Hash
      value.instance_of?(Hash) && value.size < 2048 && value.all? do |k, v|
        (String === k || Symbol === k) && __native_json?(k, depth + 1) && __native_json?(v, depth + 1)
      end
    when nil, true, false then true
    else false
    end
  end
end
