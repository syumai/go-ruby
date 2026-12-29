require "go_services"

module GrubyExtension
  # Keep copies and identity references local to a single invocation.
  class Encoder
    def initialize(strings = nil)
      @strings = strings
      @refs = {}.compare_by_identity
      @next = 0
      @bytes = 0
    end

    def encode(value, depth = 0)
      raise ArgumentError, "extension argument nesting" if depth > 16
      if @refs.key?(value)
        return record("r", [@refs[value]].pack("V"))
      end
      tag, data = case value
                  when Array, Hash
                    hash = Hash === value
                    values = hash ? value.flat_map { |k, v| [k.to_s, v] } : value
                    raise ArgumentError, "too many elements" if values.size > 4096
                    body = [values.size].pack("V")
                    values.each { |item| body << encode(item, depth + 1) }
                    [hash ? "H" : "A", body]
                  when String
                    utf8 = value.encoding == Encoding::UTF_8
                    if @strings
                      @strings << value
                      [utf8 ? "T" : "S", [@strings.length - 1].pack("V")]
                    else
                      [utf8 ? "u" : "s", value.b]
                    end
                  when Integer
                    raise RangeError unless value.between?(-(1 << 63), (1 << 64)-1)
                    [value.bit_length > 63 ? "U" : "i", value.to_s]
                  when Float then ["d", [value].pack("E")]
                  when nil then ["n", ""]
                  when true then ["t", ""]
                  when false then ["f", ""]
                  else
                    raise TypeError, "unsupported extension argument" if depth.zero?
                    ["o", ""] # Opaque array elements support identity comparisons.
                  end
      raise ArgumentError, "too many extension values" if @next >= 4096
      @refs[value] = @next
      @next += 1
      record(tag, data)
    end

    def record(tag, data)
      @bytes += 6 + (%w[A H].include?(tag) ? 4 : data.bytesize)
      raise ArgumentError, "extension input exceeds 64 KiB" if @bytes > 65536
      tag.b + [data.bytesize].pack("V") + data + "\0"
    end
  end

  def self.receiver(obj)
    return obj if String === obj || Integer === obj || Array === obj || Hash === obj
    return {} if Module === obj
    obj.instance_variables.to_h { |key| [key.to_s.delete_prefix("@"), obj.instance_variable_get(key)] }
  end

  def self.linear(name, index, args)
    strings = []
    encoder = Encoder.new(strings)
    input = args.map { |arg| encoder.encode(arg) }.join
    decode(__native_call(name, index, input, strings), args)
  end

  def self.invoke(name, index, args)
    encoder = Encoder.new
    request(name, index, args, args.map { |arg| encoder.encode(arg) }.join)
  end

  # Legacy packages accept only scalar tags and no back-references.
  def self.call(name, index, args)
    input = args.map do |arg|
      raise TypeError unless [String, Integer, NilClass, TrueClass, FalseClass].any? { |k| k === arg }
      raise RangeError if Integer === arg && arg.bit_length > 63
      Encoder.new.encode(String === arg ? arg.b : arg)
    end.join
    request(name, index, args, input)
  end

  def self.request(name, index, args, input)
    raise ArgumentError, "extension input exceeds 64 KiB" if input.bytesize > 65536
    reply = GoServices.request(op: "extension", driver: name, id: index, payload: [input].pack("m0"))
    raise RuntimeError, reply["error"] if reply["error"]
    decode(reply.fetch("value").unpack1("m0"), args)
  end

  def self.decode(result, args)
    case result.byteslice(0, 1)
    when "s" then result.byteslice(1..)
    when "u" then result.byteslice(1..).force_encoding(Encoding::UTF_8)
    when "a" then args.fetch(result.getbyte(1))
    when "i" then result.unpack1("@1q<")
    when "U" then result.unpack1("@1Q<")
    when "d" then result.unpack1("@1E")
    when "t" then true
    when "f" then false
    when "n" then nil
    when "A"
      array = []
      pos = 1
      while pos < result.bytesize
        len = result.unpack1("V", offset: pos)
        array << decode(result.byteslice(pos+4, len), args)
        pos += 4 + len
      end
      array
    when "e"
      klass, message = result.byteslice(1..).split("\n", 2)
      raise Object.const_get(klass.delete("+")), message
    else raise TypeError, "invalid extension result"
    end
  end
end
