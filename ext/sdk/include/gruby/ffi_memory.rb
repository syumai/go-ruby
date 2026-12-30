module FFI
  class NullPointerError < RuntimeError; end
  # A view owns a range of guest bytes. Only a single scalar at a time
  # crosses the native boundary. References never resolve host addresses.
  class AbstractMemory
    NATIVE_ORDER = Platform::BYTE_ORDER == Platform::BIG_ENDIAN ? :big : :little
    attr_reader :size, :type_size
    alias total size

    def allocate_bytes(type, count)
      @type_size = case type
      when Integer then type
      when Symbol then FFI.type_size(type)
      else Integer(type.size)
      end
      raise ArgumentError unless @type_size.positive? && Integer === count && count >= 0
      @size, @offset = @type_size * count, 0
      @order = NATIVE_ORDER
      @bytes, @refs = "\0".b * @size, {}
    end
    private :allocate_bytes

    def initialize_copy(other)
      super
      @bytes = other.get_bytes(0, size)
      @refs = @refs.each_with_object({}) do |(pos, ptr), copy|
        copy[pos - @offset] = ptr if pos >= @offset && pos + Type::POINTER.size <= @offset + size
      end
      @offset = 0
    end

    def slice(offset, length = size - offset)
      bounds(offset, length)
      view = self.class.allocate
      view.instance_variable_set(:@order, @order)
      view.instance_variable_set(:@bytes, @bytes)
      view.instance_variable_set(:@refs, @refs)
      view.instance_variable_set(:@offset, @offset + offset)
      view.instance_variable_set(:@size, length)
      view.instance_variable_set(:@type_size, @type_size)
      view
    end
    alias + slice
    def [](index) = slice(index * type_size)

    def order(*args)
      return @order if args.empty?
      raise ArgumentError unless args.size == 1
      value = args.first
      value = :big if value == :network
      raise ArgumentError unless [:little, :big].include?(value)
      return self if value == @order
      slice(0).tap { |view| view.instance_variable_set(:@order, value) }
    end

    def clear = put_bytes(0, "\0".b * size)

    def bounds(offset, length)
      raise NullPointerError if length > 0 && @opaque && null?
      raise ArgumentError, "opaque pointer" if length > 0 && @opaque
      # Ractor.make_shareable freezes live storage. Only release_storage
      # clears the backing string for every outstanding slice.
      raise RuntimeError, "released memory" if @bytes.frozen? && @bytes.empty? && size.positive?
      raise IndexError, "memory access out of bounds" if offset < 0 || length < 0 || offset + length > size
    end
    private :bounds

    def put_bytes(offset, data, start = 0, length = nil)
      raise NullPointerError if @opaque && null?
      raise FrozenError, "memory write to frozen buffer" if frozen?
      raise RangeError if start < 0
      raise IndexError if start > data.bytesize
      length ||= data.bytesize - start
      raise RangeError if length < 0 || start + length > data.bytesize
      bounds(offset, length)
      pos = @offset + offset
      @refs.delete_if { |key, _| key < pos + length && key + Type::POINTER.size > pos } if length > 0
      @bytes[pos, length] = data.byteslice(start, length).b
      self
    end

    def get_bytes(offset, length)
      bounds(offset, length)
      @bytes.byteslice(@offset + offset, length)
    end
    def write_bytes(...) = put_bytes(0, ...)
    def __copy_from__(source, length)
      refs = source.instance_variable_get(:@refs).dup
      start = source.instance_variable_get(:@offset)
      put_bytes(0, source.get_bytes(0, length))
      refs.each do |key, ref|
        pos = key - start
        @refs[@offset + pos] = ref if pos >= 0 && pos + Type::POINTER.size <= length
      end
      self
    end
    def read_bytes(length) = get_bytes(0, length)
    def put_string(offset, str) = put_bytes(offset, str.b + "\0")
    def get_string(offset, length = nil) = get_bytes(offset, length || size - offset).partition("\0").first
    def read_string(length = nil) = length ? read_bytes(length) : get_string(0)
    def write_string(str, length = str.bytesize) = put_bytes(0, str, 0, length)

    %i[int8 uint8 int16 uint16 int32 uint32 int64 uint64 float32 float64].each_with_index do |name, code|
      width = Type.const_get(name.upcase).size
      define_method("get_#{name}") do |offset|
        bytes = get_bytes(offset, width)
        FFI.__memory(code, @order == NATIVE_ORDER ? bytes : bytes.reverse)
      end
      define_method("put_#{name}") do |offset, value|
        if code >= 8
          raise TypeError if String === value || value.nil? || !value.respond_to?(:to_f)
          value = value.to_f
          raise TypeError unless Float === value
        else
          value = Integer.try_convert(value)
          raise TypeError if value.nil?
        end
        bytes = FFI.__memory(code, value)
        put_bytes(offset, @order == NATIVE_ORDER ? bytes : bytes.reverse)
      end
    end
    {char: :int8, uchar: :uint8, short: :int16, ushort: :uint16, int: :int32,
     uint: :uint32, long: :"int#{Platform::LONG_SIZE}", ulong: :"uint#{Platform::LONG_SIZE}",
     long_long: :int64, ulong_long: :uint64, float: :float32, double: :float64,
     size_t: :"uint#{Platform::ADDRESS_SIZE}"}.each do |name, base|
      alias_method "get_#{name}", "get_#{base}"
      alias_method "put_#{name}", "put_#{base}"
    end

    def get_bool(offset) = !get_uint8(offset).zero?
    def put_bool(offset, value) = put_uint8(offset, value ? 1 : 0)
    def get_array_of_string(offset, count = nil)
      width = Type::POINTER.size
      bounds(offset, count ? count * width : 0)
      result = []
      (count || (size - offset) / width).times do |i|
        ptr = get_pointer(offset + i * width)
        break if !count && ptr.null?
        result << (ptr.read_string unless ptr.null?)
      end
      result
    end
    def read_array_of_string(count = nil) = get_array_of_string(0, count)
    def put_pointer(offset, ptr)
      ptr ||= Pointer::NULL
      raise TypeError unless Pointer === ptr
      put_size_t(offset, ptr.address)
      @refs[@offset + offset] = ptr
      self
    end
    def get_pointer(offset)
      address = get_size_t(offset)
      @refs[@offset + offset] || Pointer.new(address)
    end

    Type.constants(false).each do |key|
      name = key.downcase
      next if name == :string || !method_defined?("get_#{name}")
      width = Type.const_get(key).size
      define_method("read_#{name}") { public_send("get_#{name}", 0) }
      define_method("write_#{name}") { |v| public_send("put_#{name}", 0, v) }
      define_method("read_array_of_#{name}") do |count|
        bounds(0, count * width)
        Array.new(count) { |i| public_send("get_#{name}", i * width) }
      end
      define_method("write_array_of_#{name}") do |values|
        raise TypeError unless Array === values
        bounds(0, values.size * width)
        values.each_with_index { |v, i| public_send("put_#{name}", i * width, v) }
        self
      end
    end
    def scalar_type(type)
      FFI.find_type(type).name
    rescue TypeError => e
      raise ArgumentError, e.message
    end
    private :scalar_type
    def read(type) = public_send("read_#{scalar_type(type)}")
    def write(type, value) = public_send("write_#{scalar_type(type)}", value)
  end

  class Buffer < AbstractMemory
    def initialize(type, count = 1, clear = true)
      allocate_bytes(type, count)
      yield self if block_given?
    end
    class << self
      alias alloc_in new
      alias alloc_out new
      alias alloc_inout new
    end
  end

  class Pointer < AbstractMemory
    def size_limit? = !@opaque || @limited == true
    def inspect
      "#<#{self.class} address=0x#{address.to_s(16)}#{size_limit? ? " size=#{size}" : ""}>"
    end
    def ==(other)
      other.nil? ? null? : Pointer === other && other.address == address
    end
    def slice(offset, length = size - offset)
      if @opaque
        raise IndexError if offset < 0 || length < 0 || (size_limit? && offset + length > size)
        view = Pointer.new(type_size, address + offset)
        view.instance_variable_set(:@size, length)
        view.instance_variable_set(:@limited, true)
        view.instance_variable_set(:@order, @order)
        return view
      end
      super.tap { |view| view.instance_variable_set(:@address, address + offset) }
    end
    alias + slice
    def initialize_copy(other)
      super
      @address = nil unless @opaque
    end
    def release_storage
      raise FrozenError if frozen?
      raise ArgumentError if @offset != 0 || @bytes.frozen? || size != @bytes.bytesize
      @refs.clear
      @bytes.clear.freeze
      nil
    end
    private :release_storage
    def initialize(type_or_address, address = nil)
      @type_size = address.nil? ? 1 : (Symbol === type_or_address ? FFI.type_size(type_or_address) : Integer(type_or_address))
      value = address.nil? ? type_or_address : address
      if Pointer === value
        @opaque, @limited = value.instance_variable_get(:@opaque), value.size_limit?
        @address = value.address
        @bytes, @refs, @offset, @order = %i[@bytes @refs @offset @order].map { |key| value.instance_variable_get(key) }
        @size = value.size
        return
      end
      @opaque = true
      @address = Integer(value)
      allocate_bytes(@type_size, 0)
    end
    def to_i = address
    def address = @address || object_id
    def null? = address.zero?
    NULL = new(0).freeze
  end

  class MemoryPointer < Pointer
    def free = release_storage
    attr_writer :autorelease
    def autorelease? = @autorelease != false
    def initialize(type, count = 1, clear = true)
      allocate_bytes(type, count)
      yield self if block_given?
    end
    def self.from_string(str)
      raise TypeError unless String === str
      new(:char, str.bytesize + 1).put_string(0, str)
    end
  end
end
require "ffi/pointer"
