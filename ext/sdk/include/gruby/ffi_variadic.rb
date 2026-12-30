require "ffi/variadic"
module FFI
  class BlockingHandle < Pointer
    def initialize(token)
      super(token)
    end
    def self.invoke(op, kind, values)
      if kind == 3
        token = FFI.__extra_call(op, "")
        return token.zero? ? Pointer::NULL : new(token)
      end
      handle, *args = values
      raise ArgumentError unless BlockingHandle === handle
      token = handle.address
      return FFI.__extra_call(op, [token].pack("L")) if kind == 4
      raise ArgumentError unless args.all? { |x| Integer === x && (-2147483648..2147483647).cover?(x) }
      raise RangeError if kind == 5 && !(-128..127).cover?(args.first)
      ticket = FFI.__extra_call(op, [token, 0, *args].pack("L2l*"))
      poll = [token, ticket].pack("L2")
      loop do
        result = FFI.__extra_call(op, poll)
        return result unless result.nil?
        sleep(0.001) unless defined?(GuestProcess::Task) && GuestProcess::Task.step
      end
    end
  end

  # Upstream VariadicInvoker#call resolves typedefs and splits type/value
  # pairs. The SDK admits only tails declared by the build manifest.
  class VariadicInvoker
    attr_reader :return_type
    def initialize(binding, args, result, options)
      binding = binding.binding if DynamicLibrary::Symbol === binding
      raise ArgumentError unless Array === binding && binding[6] && options[:convention] == :default
      @binding, @options, @return_type = binding, options, result
      @type_map, @enums = options.values_at(:type_map, :enums)
      @fixed = args[0...-1]
      @kind, @detail = binding[6]
      raise ArgumentError unless [:tail, 1, 2, 6, 10].include?(@kind)
      expected = @kind == :tail ? binding[1].take(@detail) : binding[1]
      raise ArgumentError unless @fixed.map(&:name) == expected && result.name == binding[2]
    end

    PROMOTIONS = {
      "c" => [:char, "l"], "C" => [:uchar, "L"],
      "s" => [:short, "l"], "S" => [:ushort, "L"],
      "i" => [:int, "l"], "I" => [:uint, "L"],
      "l" => [:long, FORMATS[:long]], "L" => [:ulong, FORMATS[:ulong]],
      "j" => [:long_long, "q"], "f" => [:float, "d"], "d" => [:double, "d"]
    }.freeze

    def invoke(types, values)
      if @kind == :tail
        return Function.new(@return_type, types, @binding, @options).call(*values)
      end
      if @kind == 10
        length, text = values
        raise ArgumentError unless types == [Type::INT, Type::STRING] && String === text &&
          length == text.bytesize && length < 4096 && !text.include?("\0")
        record = @return_type.struct_class.new
        first, second = record.layout.fields
        raise TypeError unless first.type == Type::STRING && second.type == Type::INT &&
          record.layout.fields.size == 2 && first.offset.zero? && second.offset == Type::POINTER.size
        data, size = FFI.__extra_call(@binding[0], [length].pack("l") + text.b)
        record[first.name], record[second.name] = data, size
        return record
      end
      tail = types.drop(@fixed.size)
      raise ArgumentError if tail.size > 32
      if @kind == 6
        raise ArgumentError unless tail.all? { |t| t == Type::INT } && values.last == 0 && !tail.empty?
        return BlockingHandle.invoke(@binding[0], @kind, values)
      end
      buffer = values.first
      fmt = values[@fixed.size - 1]
      raise ArgumentError unless String === fmt && fmt.bytesize == tail.size &&
        AbstractMemory === buffer && buffer.size >= tail.size * 8
      data = +"".b
      if @kind == 2
        tag = values[1]
        tag = @fixed[1].to_native(tag, nil) if Type::Mapped === @fixed[1]
        data << [tag].pack("l")
      end
      data << fmt.b
      tail.each_with_index do |type, i|
        code = fmt.byteslice(i, 1)
        raise ArgumentError unless @detail.include?(code)
        expected, format = PROMOTIONS.fetch(code)
        name = type.name
        raise ArgumentError unless name == expected || (code == "i" && name == :uint) ||
          (code == "f" && name == :double)
        value = values[@fixed.size + i]
        if Type::Mapped === type
          value = type.to_native(value, nil)
        elsif Symbol === value && @enums
          value = @enums.__map_symbol(value)
        end
        data << [value].pack(format).ljust(8, "\0")
      end
      bytes, result = FFI.__extra_call(@binding[0], data)
      buffer.write_bytes(bytes)
      Type::Mapped === @return_type ? @return_type.from_native(result, nil) : result
    end
  end
end
