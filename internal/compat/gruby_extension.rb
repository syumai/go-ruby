require "go_services"

module GrubyExtension
  class Data
    def self.allocate
      __gruby_allocate
    end

    def self.new(*args, **kw, &block)
      obj = allocate
      obj.__send__(:initialize, *args, **kw, &block)
      obj
    end
  end

  # Keep copies and identity references local to a single invocation.
  class Encoder
    def initialize(strings = nil, roots = nil, owner = nil)
      @roots, @owner = roots, owner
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
                    values = hash ? value.flat_map { |k, v| [@roots ? k : k.to_s, v] } : value
                    raise ArgumentError, "too many elements" if values.size > 4096
                    body = [values.size].pack("V")
                    values.each { |item| body << encode(item, depth + 1) }
                    kind = hash ? "H" : "A"
                    [@roots && value.frozen? ? kind.downcase : kind, body]
                  when Symbol
                    raise TypeError if !@roots && depth.zero?
                    @roots ? ["Y", value.to_s.b] : ["o", ""]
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
                    if @roots && (tag = GrubyExtension.__tag(value))
                      type = tag.delete_prefix(@owner + "\0")
                      raise TypeError, "foreign TypedData" if type == tag
                      @strings << value
                      ["D", [@strings.length - 1].pack("V") + type]
                    else
                      raise TypeError, "unsupported extension argument" if depth.zero?
                      ["o", ""]
                    end
                  end
      raise ArgumentError, "too many extension values" if @next >= 4096
      @roots << value if @roots
      @refs[value] = @next
      @next += 1
      record(tag, data)
    end

    def record(tag, data)
      @bytes += 6 + (%w[A H a h].include?(tag) ? 4 : data.bytesize)
      raise ArgumentError, "extension input exceeds 64 KiB" if @bytes > 65536
      tag.b + [data.bytesize].pack("V") + data + "\0"
    end
  end

  def self.receiver(obj)
    return obj if respond_to?(:__tag) && __tag(obj)
    return obj if String === obj || Integer === obj || Array === obj || Hash === obj
    return {} if Module === obj
    obj.instance_variables.to_h { |key| [key.to_s.delete_prefix("@"), obj.instance_variable_get(key)] }
  end

  def self.objects(name, index, args)
    buffers, roots = [], []
    encoder = Encoder.new(buffers, roots, name)
    input = args.map { |arg| encoder.encode(arg) }.join
    result = __native_call(name, index, input, buffers)
    pos = 0
    while result.getbyte(pos) == "M".ord
      id, len = result.unpack("V2", offset: pos + 1)
      __replace(roots.fetch(id), decode(result.byteslice(pos+9, len), args, roots, name))
      pos += 9 + len
    end
    decode(result.byteslice(pos..), args, roots, name)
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

  def self.decode(result, args, roots = nil, owner = nil)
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
    when "r" then roots.fetch(result.unpack1("@1V"))
    when "Y" then result.byteslice(1..).force_encoding(Encoding::UTF_8).to_sym
    when "D"
      klass, type, data = result.byteslice(1..).split("\0", 3)
      __wrap(Object.const_get(klass.delete("+")), owner + "\0" + type, data)
    when "A", "H"
      array = []
      pos = 1
      while pos < result.bytesize
        len = result.unpack1("V", offset: pos)
        array << decode(result.byteslice(pos+4, len), args, roots, owner)
        pos += 4 + len
      end
      result.start_with?("H") ? Hash[*array] : array
    when "e"
      klass, message = result.byteslice(1..).split("\n", 2)
      raise Object.const_get(klass.delete("+")), message
    else raise TypeError, "invalid extension result"
    end
  end
end
