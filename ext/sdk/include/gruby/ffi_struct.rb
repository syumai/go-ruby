# Keep layout construction in ffi's StructLayoutBuilder. Its offsets refer
# to the same guest storage used by Buffer and MemoryPointer.
module FFI
  class Type
    class Struct < Type
      attr_reader :struct_class
      def initialize(klass)
        raise TypeError unless Class === klass && klass < FFI::Struct
        @struct_class = klass
        super(klass.size, :struct, klass.alignment)
      end
    end
    class Array < Type
      attr_reader :component_type, :length
      def initialize(type, length)
        @length = Integer(length)
        raise ArgumentError if @length.negative?
        @component_type = FFI.find_type(type)
        super(@component_type.size * @length, :array, @component_type.alignment)
      end
    end
    class Function < Type
      attr_reader :return_type, :param_types, :options
      def initialize(result, params, options = {})
        @return_type = FFI.find_type(result)
        @param_types = params.map { |t| FFI.find_type(t) }.freeze
        @options = options.dup.freeze
        super(POINTER.size, :function, POINTER.alignment)
      end
    end
    class Mapped
      def from_native(value, ctx) = converter.from_native(value, ctx)
      def to_native(value, ctx) = converter.to_native(value, ctx)
    end
  end
  StructByValue = Type::Struct
  FunctionType = CallbackInfo = Type::Function

  class StructLayout
    attr_reader :size, :alignment, :members, :fields
    def initialize(fields, size, alignment)
      @size, @alignment = size, alignment
      if fields[0...-1].any? { |f| Type::Array === f.type && f.type.length.zero? }
        raise TypeError, "a flexible array must be the final field"
      end
      @fields = fields.map(&:freeze).freeze
      @by_name = fields.to_h { |field| [field.name, field] }.freeze
      @members = @by_name.keys.freeze
    end
    def __union! = @union = true
    def [](key) = @by_name[key.to_sym]
    def to_a = fields.dup

    class Field
      attr_reader :name, :offset, :type
      def initialize(name, offset, type)
        @name, @offset, @type = name.to_sym, offset, type
      end
      def alignment = type.alignment
      def size = type.size
      def get(ptr) = ptr.public_send("get_#{type.name}", offset)
      def put(ptr, value) = ptr.public_send("put_#{type.name}", offset, value)
    end
    class Number < Field; end
    class Pointer < Field
      def put(ptr, value)
        value = value.to_ptr if value.respond_to?(:to_ptr)
        ptr.put_pointer(offset, value)
      end
    end
    class String < Field
      def get(ptr)
        data = ptr.get_pointer(offset)
        data.read_string unless data.null?
      end
      def put(ptr, value)
        ptr.put_pointer(offset, value && MemoryPointer.from_string(value))
      end
    end
    class Function < Pointer
      def get(ptr)
        fn = ptr.get_pointer(offset)
        return if fn.null?
        raise ArgumentError unless FFI::Function === fn
        fn
      end
      def put(ptr, value)
        if value && !(FFI::Function === value)
          raise TypeError unless value.respond_to?(:call)
          value = FFI::Function.new(type.return_type, type.param_types, value)
        end
        ptr.put_pointer(offset, value)
      end
    end
    class Array < Field
      def get(ptr)
        length = type.length.zero? ? ptr.size - offset : size
        FFI::Struct::InlineArray.new(ptr.slice(offset, length), type)
      end
      def put(ptr, value)
        raise NotImplementedError, "cannot set array field" unless type.component_type == Type::CHAR
        get(ptr).replace(value)
      end
    end
  end

  class Struct
    class << self
      alias alloc_in new
      alias alloc_out new
      alias alloc_inout new
    end
    def layout = @layout ||= self.class.layout
    def pointer = @pointer ||= MemoryPointer.new(layout.size)
    def initialize(pointer = nil, *spec)
      @layout = self.class.layout(*spec)
      raise "Invalid Struct layout" unless StructLayout === @layout
      raise TypeError unless pointer.nil? || AbstractMemory === pointer
      @pointer = pointer || MemoryPointer.new(@layout.size)
    end
    def initialize_copy(other)
      super
      @pointer = other.pointer.dup
    end
    def null? = pointer.null?
    def order(*args)
      return pointer.order if args.empty?
      self.class.new(pointer.order(*args))
    end
    def [](name)
      field = layout[name] or raise ArgumentError, "No such field '#{name}'"
      field.get(pointer)
    end
    def []=(name, value)
      raise FrozenError if frozen?
      field = layout[name] or raise ArgumentError, "No such field '#{name}'"
      field.put(pointer, value)
      value
    end

    class InlineArray
      include Enumerable
      attr_reader :size, :to_ptr
      alias length size
      def initialize(ptr, type)
        @to_ptr, @size, @type = ptr, type.length, type.component_type
        @size = ptr.size / @type.size if @size.zero? && @type.size.positive?
      end
      def field(index)
        raise IndexError unless (0...size).cover?(index)
        StructLayoutBuilder.new.send(:field_for_type, :element, @type.size * index, @type)
      end
      def [](index) = field(index).get(to_ptr)
      def []=(index, value)
        field(index).put(to_ptr, value)
      end
      def each
        return enum_for(:each) unless block_given?
        size.times { |i| yield self[i] }
        self
      end
      def to_s
        return super unless @type == Type::CHAR
        to_ptr.get_string(0)
      end
      def replace(value)
        if ::String === value && @type == Type::CHAR
          raise IndexError if value.bytesize > size
          to_ptr.clear.put_bytes(0, value)
        else
          raise IndexError if value.size > size
          value.each_with_index { |v, i| self[i] = v }
        end
      end
    end
  end
end
require "ffi/struct"
require "ffi/union"
require "ffi/autopointer"
require "ffi/managedstruct"

# The upstream builder marks unions after constructing the layout.
# Publish the immutable layout only after that final step.
module FFI
  module FreezeStructLayout
    def build = super.freeze
  end
  StructLayoutBuilder.prepend(FreezeStructLayout)
end
