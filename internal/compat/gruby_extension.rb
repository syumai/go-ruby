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

  # Callback arguments normally retain their Ruby identity. An adapter
  # can explicitly snapshot a bounded array of values instead. Nested
  # ordinary Ruby objects still travel as handles, never as guest pointers.
  class CallbackArray < Array
    def self.snapshot(values, depth = 0)
      raise ArgumentError, "extension argument nesting" if depth > 16
      raise ArgumentError, "too many elements" if values.size > 4096
      new(values.map { |v| Array === v ? snapshot(v, depth + 1) : v }).freeze
    end
  end

  # Keep copies and identity references local to a single invocation.
  class Encoder
    def initialize(strings = nil, roots = nil, owner = nil, managed = false)
      @managed = managed
      @packed = managed == :packed || managed == :identity
      @graph = managed == :graph || @packed
      @roots, @owner = roots, owner
      @strings = strings
      @refs = {}.compare_by_identity
      @next = 0
      @bytes = 0
    end

    attr_reader :roots, :strings

    def request(name, managed, args)
      @owner, @managed = name, managed
      @packed = managed == :packed || managed == :identity
      @graph = managed == :graph || @packed
      return encode(args[0]) if args.length == 1
      @input ||= "".b
      args.each { |arg| @input << encode(arg) }
      @input
    end

    def release
      @roots.clear
      @strings.clear
      @refs.clear
      @input&.clear
      @owner = nil
      @next = @bytes = 0
      self
    end

    def encode(value, depth = 0)
      raise ArgumentError, "extension argument nesting" if depth > 16
      if @refs.key?(value)
        return record("r", [@refs[value]].pack("V"))
      end
      # Protocol 6 assigns container IDs before walking children, so a
      # child can refer to an ancestor through a normal identity handle.
      graph = @graph && (Array === value || Hash === value)
      remember(value) if graph
      tag, data = encode_value(value, depth)
      remember(value) unless graph
      record(tag, data)
    end

    def remember(value)
      raise ArgumentError, "too many extension values" if @next >= 4096
      @roots << value if @roots
      @refs[value] = @next
      @next += 1
    end

    def encode_value(value, depth)
      # A callback can outlive the current linear memory mapping. Keep
      # mutable containers in Ruby and pass opaque identity handles.
      if @managed == :callback
        case value
        when CallbackArray, String, Integer, Float, Symbol, nil, true, false
        else return ["o", ""]
        end
      end
      case value
      when Array, Hash
        hash = Hash === value
        values = if !hash
                   value
                 elsif @roots
                   value.flatten(1)
                 else
                   value.flat_map { |k, v| [k.to_s, v] }
                 end
        raise ArgumentError, "too many elements" if values.size > 4096
        identity = hash && @managed == :identity && value.compare_by_identity?
        if @packed && !identity && depth < 16 && values.size >= 8 &&
           values.all? { |v| Integer === v && v.bit_length <= 30 }
          # Small wasm32 integers leave bit pattern 01 available for
          # existing object IDs. Preserve ordinary traversal order.
          words = values.map do |v|
            if (id = @refs[v])
              0x40000000 | id
            else
              remember(v)
              v
            end
          end
          kind = hash ? "W" : "P"
          return [value.frozen? ? kind.downcase : kind, words.pack("l<*")]
        end
        body = [values.size].pack("V")
        values.each { |item| body << encode(item, depth + 1) }
        kind = hash ? "H" : "A"
        kind = hash ? "K" : "L" if @graph
        kind = "Q" if identity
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
          body = [@strings.length - 1].pack("V") + type
          if @managed
            slots = value.instance_variable_get(:@__gruby_refs)
            body << "\0" << encode_slots(slots) if slots
          end
          ["D", body]
        else
          raise TypeError, "unsupported extension argument" if depth.zero? && @managed != :identity
          ["o", ""]
        end
      end
    end

    # Slot contents are identity handles only. Never walk an object graph
    # reachable from a slot, which may contain the TypedData itself.
    def encode_slots(slots)
      raise TypeError unless Array === slots
      raise ArgumentError, "too many references" if @next + slots.length >= 4096
      body = [slots.length].pack("V")
      slots.each do |item|
        @roots << item
        @next += 1
        tag = case item
              when nil then "n"
              when true then "t"
              when false then "f"
              else "o"
              end
        body << record(tag, "")
      end
      @roots << slots
      @next += 1
      record(slots.frozen? ? "a" : "A", body)
    end

    def record(tag, data)
      # Child records have already charged their own bytes.
      @bytes += case tag
                when "A", "H", "a", "h", "K", "L", "k", "l", "Q", "q" then 10
                else 6 + data.bytesize
                end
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

  def self.resumable(name, index, args, &block)
    roots = []
    encoder = Encoder.new(nil, roots, name, :callback)
    request = block ? "P".b + encoder.encode(block) : "I".b
    request << args.map { |v| encoder.encode(v) }.join
    depth = Thread.current[:gruby_call_depth].to_i
    raise SystemStackError, "gruby callback nesting" if depth >= 16
    token = nil
    begin
      Thread.current[:gruby_call_depth] = depth + 1
      loop do
        result = __native_call(name, index, request, [])
        case result.getbyte(0)
        when "J".ord
          token = result.byteslice(1, 4)
          result = "A".b + result.byteslice(5..)
        when "B".ord # Protocols 5 and 6
          token = "".b
          result.setbyte(0, "A".ord)
        else
          token = nil
          return decode(result, args, roots, name)
        end
        target, method, *values = decode(result, args, roots, name)
        request = "R".b + token + encoder.encode(target.__send__(method, *values))
      end
    ensure
      Thread.current[:gruby_call_depth] = depth
      __native_call(name, index, "X".b + token, []) if token
    end
  end

  def self.identity(name, index, args)
    objects(name, index, args, :identity)
  end

  def self.packed(name, index, args)
    objects(name, index, args, :packed)
  end

  def self.graph(name, index, args)
    objects(name, index, args, :graph)
  end

  def self.managed(name, index, args)
    objects(name, index, args, true)
  end

  def self.objects(name, index, args, managed = false)
    # Each VM retains one empty frame. A nested call cannot borrow
    # the active frame, even during argument conversion or exceptions.
    encoder = @idle_frame || Encoder.new([], [])
    @idle_frame = nil
    input = encoder.request(name, managed, args)
    roots = encoder.roots
    result = __native_call(name, index, input, encoder.strings)
    pos = 0
    while result.getbyte(pos) == "M".ord
      id, len = result.unpack("V2", offset: pos + 1)
      __replace(roots.fetch(id), decode(result.byteslice(pos+9, len), args, roots, name))
      pos += 9 + len
    end
    payload = pos.zero? ? result : result.byteslice(pos..)
    if managed && payload.start_with?("C")
      payload.setbyte(0, "A".ord)
      target, method, *values = decode(payload, args, roots, name)
      depth = Thread.current[:gruby_call_depth].to_i
      raise SystemStackError, "gruby callback nesting" if depth >= 16
      begin
        Thread.current[:gruby_call_depth] = depth + 1
        return target.public_send(method, *values)
      ensure
        Thread.current[:gruby_call_depth] = depth
      end
    end
    decode(payload, args, roots, name)
  ensure
    @idle_frame = encoder.release if encoder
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
      object = __wrap(Object.const_get(klass.delete("+")), owner + "\0" + type, data)
      object.instance_variable_set(:@__gruby_refs, [])
      object
    when "V"
      roots.values_at(*result.unpack("@1V*"))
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
