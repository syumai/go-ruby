require "rbconfig"
require "ffi/version"
require "gruby_ffi"
module FFI
  module Platform
    FFI.__abi.each_slice(2) { |key, value| const_set(key, value) }
  end
  require "ffi/platform"
  module NativeType
  end
  # The packaged FFI library runs on the native ABI. WASI's pack("l!")
  # uses the guest ABI, so select explicit widths for native longs.
  FORMATS = {
    char: "c", uchar: "C", short: "s", ushort: "S", int: "l", uint: "L",
    long: Platform::LONG_SIZE == 64 ? "q" : "l",
    ulong: Platform::LONG_SIZE == 64 ? "Q" : "L",
    long_long: "q", ulong_long: "Q", float: "f", double: "d", bool: "C"
  }.freeze
  class Type
    attr_reader :size, :name, :alignment
    def initialize(size, name = nil, alignment = size)
      @size, @name, @alignment = size, name, alignment
      freeze
    end
    class Builtin < Type; end
    class Mapped < Type
      attr_reader :converter, :native_type
      def initialize(converter)
        @converter = converter
        @native_type = FFI.find_type(converter.native_type)
        super(@native_type.size, @native_type.name, @native_type.alignment)
      end
    end
  end
  {char: :INT8, uchar: :INT8, short: :INT16, ushort: :INT16,
   int: :INT32, uint: :INT32, long: :LONG, ulong: :LONG, long_long: :INT64,
   ulong_long: :INT64, float: :FLOAT, double: :DOUBLE, bool: :INT8,
   string: :ADDRESS, pointer: :ADDRESS, buffer_in: :ADDRESS, buffer_out: :ADDRESS,
   buffer_inout: :ADDRESS, longdouble: :LONG_DOUBLE, size_t: :ADDRESS,
   void: nil, varargs: nil}.each do |name, abi|
    size = abi ? Platform.const_get("#{abi}_SIZE") / 8 : 0
    align = abi ? Platform.const_get("#{abi}_ALIGN") / 8 : 1
    Type.const_set(name.upcase, Type::Builtin.new(size, name, align))
  end
  {INT8: :CHAR, UINT8: :UCHAR, INT16: :SHORT, UINT16: :USHORT,
   INT32: :INT, UINT32: :UINT, INT64: :LONG_LONG, UINT64: :ULONG_LONG,
   FLOAT32: :FLOAT, FLOAT64: :DOUBLE}.each do |name, base|
    Type.const_set(name, Type.const_get(base))
  end
  Type.constants(false).each do |key|
    type = Type.const_get(key)
    next unless Type === type
    const_set("TYPE_#{key}", type)
    NativeType.const_set(key, type)
  end
  TypeDefs = {size_t: Type::SIZE_T}
  require "ffi/data_converter"
  require "ffi/types"
  require "ffi/library_path"
  require "ffi/enum"
  module LastError
    def self.error = Thread.current[:gruby_ffi_errno] || 0
    def self.error=(value)
      Thread.current[:gruby_ffi_errno] = Integer(value)
    end
  end
  require "ffi/errno"
  require_relative "gruby_ffi_memory"

  class DynamicLibrary
    @libraries = {}
    def self.register(name, functions)
      @libraries[name] = new(name, functions)
    end
    def self.load_library(name, _flags)
      return new("c") if ["c", Platform::LIBC].include?(name)
      @libraries.fetch(name) { raise LoadError, "unsupported FFI library" }
    end
    attr_reader :name
    def initialize(name, functions = nil)
      @name, @functions = name, functions
    end
    def find_function(name)
      return @functions[name] if @functions
      name if Function::SIGNATURES.key?(name)
    end
  end
  class Function
    SIGNATURES = {
      "strlen" => [0, [:string], :size_t],
      "strcmp" => [1, [:string, :string], :int],
      "memcmp" => [2, [:buffer_in, :buffer_in, :size_t], :int],
      "abs" => [3, [:int], :int],
      "strspn" => [4, [:string, :string], :size_t],
      "strcspn" => [5, [:string, :string], :size_t],
      "strncmp" => [6, [:string, :string, :size_t], :int]
    }.freeze
    def initialize(result, args, name, options)
      @bound = Array === name
      @op, expected, returns, @output = @bound ? name : SIGNATURES.fetch(name)
      @args, @result = expected, returns
      @param_types, @return_type, @enums = args, result, options[:enums]
      unless args.map(&:name) == expected && returns == result.name && options[:convention] == :default
        raise ArgumentError, "unsupported FFI signature"
      end
    end
    def call(*args)
      return FFI.__native_call(@op, *args) unless @bound
      raise ArgumentError unless args.size == @args.size
      packed = +"".b
      @args.each_with_index do |kind, i|
        value = args[i]
        type = @param_types[i]
        if Type::Mapped === type
          value = type.converter.to_native(value, nil)
        elsif Symbol === value && @enums
          value = @enums.__map_symbol(value)
        end
        if kind == :buffer_out
          raise TypeError unless AbstractMemory === value
          raise ArgumentError, "short output buffer" if value.size < @output
          next
        end
        if kind == :bool
          raise TypeError unless true.equal?(value) || false.equal?(value)
          value = value ? 1 : 0
        end
        format = FORMATS.fetch(kind)
        bytes = [value].pack(format)
        unless [:float, :double].include?(kind)
          raise RangeError unless bytes.unpack1(format) == value
        end
        packed << bytes
      end
      data, LastError.error = FFI.__bound_call(@op, packed)
      args.last.put_bytes(0, data) if @output > 0
      return if @result == :void
      value = data.unpack1(FORMATS.fetch(@result))
      value = !value.zero? if @result == :bool
      Type::Mapped === @return_type ? @return_type.converter.from_native(value, nil) : value
    end
    def attach(mod, name)
      fn = self
      mod.define_method(name) { |*args| fn.call(*args) }
      mod.send(:module_function, name)
    end
  end
end
require "ffi/library"
