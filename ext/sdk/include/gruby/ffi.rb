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
  # Metadata lives in CRuby's traced, fixed-length record storage. It
  # contains Ruby values only and is never lent to a native function.
  class Metadata < GrubyExtension::Record
    def marshal_dump
      [__record_fields, instance_variables.to_h { |key| [key, instance_variable_get(key)] }]
    end
    def marshal_load(data)
      fields, variables = data
      __record_init(fields) if fields
      variables.each { |key, value| instance_variable_set(key, value) }
    end
  end
  class Type < Metadata
    def size = __record_field(0)
    def alignment = __record_field(1)
    def name = __record_field(2)
    def initialize(size, name = nil, alignment = size, *metadata)
      __record_init([size, alignment, name, *metadata])
      freeze
    end
    class Builtin < Type
      # The receiving VM resolves these against its own ABI.
      undef_method :marshal_dump, :marshal_load
      def _dump(_level) = name.to_s
      def self._load(name)
        type = Type.const_get(name.upcase, false)
        raise TypeError unless Type::Builtin === type
        type
      end
      def abi = __record_field(3)
      def format = __record_field(4)
    end
    class Mapped < Type
      def native_type = __record_field(2)
      def name = native_type.name
      def converter = __record_field(3)
      def initialize(converter)
        native = FFI.find_type(converter.native_type)
        __record_init([native.size, native.alignment, native, converter])
        freeze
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
    Type.const_set(name.upcase, Type::Builtin.new(size, name, align, abi, FORMATS[name]&.freeze))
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
  TypeDefs = {size_t: Type::SIZE_T, ssize_t: Type::LONG}
  [8, 16, 32, 64].each do |width|
    TypeDefs[:"int#{width}_t"] = Type.const_get("INT#{width}")
    TypeDefs[:"uint#{width}_t"] = Type.const_get("UINT#{width}")
  end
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
  require_relative "gruby_ffi_struct"

  require_relative "gruby_ffi_guest"
  require_relative "gruby_ffi_dispatcher"

  class DynamicLibrary < Metadata
    RTLD_LAZY = 1
    RTLD_NOW = 2
    RTLD_GLOBAL = 0x100
    def self.open(name, flags = RTLD_LAZY) = load_library(name, flags)
    @libraries = {}
    @symbols = {}
    @cells = {}
    class << self
      attr_reader :symbols, :cells
    end
    def self.registered?(name) = @libraries.key?(name)
    def self.register(name, functions, variables)
      @libraries[name] = new(name, functions, variables)
    end
    def self.load_library(name, _flags)
      if Array === name
        name.each do |item|
          begin
            return load_library(item, _flags)
          rescue LoadError
            next
          end
        end
        raise LoadError, "unsupported FFI libraries"
      end
      return (@libc ||= new("c")) if [nil, "c", :c, Platform::LIBC, CURRENT_PROCESS].include?(name)
      @libraries.fetch(name) { raise LoadError, "unsupported FFI library" }
    end
    def name = __record_field(0)
    def initialize(name, functions = nil, variables = {})
      __record_init([name, functions, variables])
    end
    def find_variable(name)
      pair = __record_field(2)[name]
      return unless pair
      return Variable.new(*pair) if pair.size == 2
      DynamicLibrary.cells[[self, name]] ||= PointerCell.new(pair.first)
    end
    class PointerCell < MemoryPointer
      def initialize(op)
        super(:pointer)
        @op = op
      end
      def put_pointer(offset, value)
        present = value && !value.null? ? 1 : 0
        raise ArgumentError unless FFI.__bound_call(@op, [present].pack("C")).first == "\1"
        super
      end
    end

    # The upstream attach_variable API expects memory. Expose a bounded
    # guest view refreshed from trusted getter/setter functions.
    class Variable < AbstractMemory
      def initialize(getter, setter)
        @getter, @setter = getter, setter
        allocate_bytes(1, fetch.bytesize)
      end
      def null? = false
      def fetch = FFI.__bound_call(@getter, "").first
      def get_bytes(offset, length)
        @bytes.replace(fetch)
        super
      end
      def put_bytes(...)
        @bytes.replace(fetch)
        super
        FFI.__bound_call(@setter, @bytes)
        self
      end
    end
    class Symbol < Pointer
      attr_reader :library, :name, :binding
      def initialize(library, name, binding)
        allocate_bytes(1, 0)
        @library, @name, @binding = library, name, binding
      end
    end
    def find_function(name)
      functions = __record_field(1)
      binding = functions ? functions[name] : (name if Function::SIGNATURES.key?(name))
      return unless binding
      DynamicLibrary.symbols[[self, name]] ||= Function.remember(Symbol.new(self, name, binding))
    end
    alias find_symbol find_function
  end
  class Function < Pointer
    @references = ObjectSpace::WeakMap.new
    def self.remember(ptr)
      @references[ptr.address] = ptr
      ptr
    end
    def self.resolve(ptr) = @references[ptr.address] || ptr
    def self.extended_bytes(value)
      raise TypeError unless Numeric === value
      text = value.to_s
      raise RangeError if text.bytesize >= 64 || text.include?("\0")
      [text].pack("Z64")
    end
    def self.extended_value(bytes)
      text = bytes.unpack1("Z64")
      return text.to_f if Platform::LONG_DOUBLE_SIZE <= 64
      require "bigdecimal"
      BigDecimal(text)
    end
    # A companion extension stores only a static C thunk. Its target lives
    # in this VM and is lent to the next extension method as a Ruby block.
    def self.companion(spec, binding)
      require "digest/sha2"
      path = spec.fetch("library")
      raise LoadError, "changed FFI companion" unless Digest::SHA256.hexdigest(File.binread(path)) == spec.fetch("sha256")
      owner = Object.const_get(spec.fetch("module"))
      method = spec.fetch("method")
      entry = owner.method(method)
      raise LoadError, "unexpected companion entry" unless entry.source_location.first == FFI.method(:__native_call).source_location.first
      @companion_origin = entry.source_location.first
      targets = (@retained ||= {})
      owner.define_singleton_method(method) do
        target = targets.fetch(binding.first)
        entry.call(&target.method(:__ffi_dispatch))
      end
      DynamicLibrary.register(path, {spec.fetch("register") => binding}, {})
      $LOADED_FEATURES << path
    end
    def self.companion_origin = @companion_origin
    def self.retain(op, invocation)
      @retained[op] = invocation
    end

    # Only this object is sent as a reference to the resumable SDK call.
    # Arguments and results are copies of values, never code pointers.
    class Invocation
      def token(value)
        @reference = value
        [value.nil? || (Pointer === value && value.null?) ? 0 : 1].pack("C")
      end
      def resolve(bytes, type)
        value = bytes == "\0" ? nil : @reference
        return value if type == Type::STRING
        value ||= Pointer::NULL
        raise TypeError unless Pointer === value
        return type.from_native(value, nil) if Type::Mapped === type
        if FunctionType === type && !value.null?
          return Function.new(type.return_type, type.param_types, value)
        end
        value
      end
      def registered? = !@targets.nil?
      def register(wire, callback, type)
        raise TypeError unless callback.respond_to?(:call)
        if Proc === callback && !callback.frozen?
          first = callback.instance_variable_get(:@__ffi_callback__)
          create = -> { Function.new(type.return_type, type.param_types, callback) }
          callback = if !first
            callback.instance_variable_set(:@__ffi_callback__, create.call)
          elsif first.param_types == type.param_types && first.return_type == type.return_type
            first
          else
            table = callback.instance_variable_get(:@__ffi_callback_table__) ||
              callback.instance_variable_set(:@__ffi_callback_table__, {})
            table[type] ||= create.call
          end
        end
        (@targets ||= {})[wire[4]] = [callback, type, wire[2], wire[1]]
      end
      def __ffi_dispatch(index, values)
        callback, signature, output, inputs = @targets.fetch(index)
        args = signature.param_types.zip(values, inputs).map do |type, bytes, input|
          next bytes if input == :cstring
          next @targets.fetch(bytes).first if FunctionType === type
          if Type::Struct === type
            next type.struct_class.new(MemoryPointer.new(bytes.bytesize).write_bytes(bytes))
          end
          next resolve(bytes, type) if [:pointer, :string].include?(type.name)
          next Function.extended_value(bytes) if type.name == :longdouble
          value = bytes.unpack1(Type::Builtin === type ? type.format : FORMATS.fetch(type.name))
          value = !value.zero? if type.name == :bool
          Type::Mapped === type ? type.from_native(value, nil) : value
        end
        result = callback.call(*args)
        type = signature.return_type
        return if type == Type::VOID
        if FunctionType === type
          return if result.nil?
          register(output, result, type)
          return true
        end
        result = type.to_native(result, nil) if Type::Mapped === type
        if Type::Struct === type
          raise TypeError unless type.struct_class === result
          return result.to_ptr.read_bytes(type.size)
        end
        return token(result) if type.name == :pointer
        result = result ? 1 : 0 if type.name == :bool
        return Function.extended_bytes(result) if type.name == :longdouble
        [result].pack(Type::Builtin === type ? type.format : FORMATS.fetch(type.name))
      end
    end

    attr_writer :autorelease
    def autorelease? = @autorelease != false
    def free
      raise RuntimeError, "not an allocated callback" unless @callable
      @callable = nil
      @released = true
      nil
    end
    SIGNATURES = {
      "getpid" => [:getpid, [], :uint],
      "gettimeofday" => [:gettimeofday, [:pointer, :pointer], :int],
      "read" => [:read, [:int, :pointer, :size_t], :long],
      "malloc" => [:malloc, [:size_t], :pointer],
      "realloc" => [:realloc, [:pointer, :size_t], :pointer],
      "free" => [:free, [:pointer], :void],
      "strdup" => [:strdup, [:string], :pointer],
      "memset" => [:memset, [:pointer, :int, :ulong], :pointer],
      "memcpy" => [:memcpy, [:pointer, :pointer, :ulong], :pointer],
      "fopen" => [:fopen, [:string, :string], :pointer],
      "fclose" => [:fclose, [:pointer], :int],
      "fwrite" => [:fwrite, [:pointer, :ulong, :ulong, :pointer], :ulong],
      "strlen" => [0, [:string], :size_t],
      "strcmp" => [1, [:string, :string], :int],
      "memcmp" => [2, [:buffer_in, :buffer_in, :size_t], :int],
      "abs" => [3, [:int], :int],
      "strspn" => [4, [:string, :string], :size_t],
      "strcspn" => [5, [:string, :string], :size_t],
      "strncmp" => [6, [:string, :string, :size_t], :int]
    }.freeze
    def initialize(result, args, name = nil, options = {}, &block)
      raise TypeError unless Array === args
      allocate_bytes(1, 0)
      options = {convention: :default}.merge(options)
      options[:convention] = :default if options[:convention] == "default"
      @type = FunctionType.new(result, args, options)
      result, args = @type.return_type, @type.param_types
      name = Function.resolve(name) if Pointer === name
      if DynamicLibrary::Symbol === name
        library = name.library
        name = name.binding
      end
      if block || name.respond_to?(:call)
        CallbackDispatcher.start if defined?(GuestProcess::Task)
        Function.remember(self)
        @callable = block || name
        return
      elsif Pointer === name
        @address = name.address
        @opaque = true
        return
      end
      raise TypeError unless Array === name || String === name
      @bound = Array === name
      @op, expected, returns, @output, identity, @accessor, extra, @nullable, @retain = @bound ? name : SIGNATURES.fetch(name)
      if extra && extra.first == :cell
        @cell = library.find_variable(extra.last)
      elsif extra && extra.first == :factory
        @factory = extra.last
      elsif extra && [7, 8, 9].include?(extra.first)
        @notification = extra
      elsif extra && extra.first != :tail
        raise ArgumentError unless [3, 4, 5].include?(extra.first)
        @handle = extra.first
      end
      @args, @result = expected, returns
      @param_types, @return_type, @enums = args, result, options[:enums]
      @word_identity = identity && options[:convention] == :default &&
        FFI.type_size(returns) == Type::POINTER.size && result == Type::POINTER &&
        args.size == 1 && Type::Mapped === args.first && StructByReference === args.first.converter
      return if @word_identity
      @callback_index = expected.index { |sig| Array === sig && sig.first == :callback }
      matches = lambda do |type, signature|
        if Array === signature && signature.first == :callback
          next type.name == :pointer || type.name == :buffer_in if signature[3]
          next true if type == Type::POINTER
          next FunctionType === type && type.param_types.size == signature[1].size &&
            type.param_types.zip(signature[1]).all? { |t, sig| matches.call(t, sig) } &&
            matches.call(type.return_type, signature[2])
        end
        if (@accessor&.first == :read || @op == :fwrite) && signature == :pointer && type == Type::STRING
          true
        elsif returns == :echo && signature == :ulong_long && type == Type::ULONG
          type.size == Type::ULONG_LONG.size
        elsif signature == :token
          [:pointer, :string, :function].include?(type.name)
        elsif @callback_index && [:char, :short, :int, :long, :long_long].include?(signature)
          [signature, :"u#{signature}"].include?(type.name)
        elsif signature == :bytes
          type == Type::POINTER
        elsif signature == :cstring
          type == Type::STRING
        elsif signature == :length
          type == Type::SIZE_T
        elsif signature == :int_as_char
          type.name == :char
        elsif signature == :echo || signature == :interior
          type.name == :pointer
        elsif ::Array === signature
          kind, width = signature
          if kind == :struct
            Type::Struct === type && type.size == width
          else
            [:pointer, :buffer_in, :buffer_out, :buffer_inout].include?(type.name)
          end
        else
          type.name == signature
        end
      end
      unless args.size == expected.size && args.zip(expected).all? { |t, sig| matches.call(t, sig) } &&
          matches.call(result, returns) && options[:convention] == :default
        # Declarations may be inspected without calling them. Never dispatch
        # a mismatched prototype through the native binding.
        if @bound && options[:convention] == :default && (expected.empty? || @callback_index)
          @incompatible = true
          return
        end
        raise ArgumentError, "unsupported FFI signature"
      end
      @result = result.name if @callback_index && Symbol === returns && result.name == :"u#{returns}"
    end
    def call(*args, &block)
      raise ArgumentError, "unsupported FFI signature" if @incompatible
      raise ArgumentError, "unregistered function pointer" if @opaque
      raise RuntimeError, "released callback" if @released
      if @callable
        raise ArgumentError unless args.size == param_types.size
        return @callable.call(*args)
      end
      args.insert(@callback_index, block) if block && @callback_index && args.size + 1 == @args.size
      raise ArgumentError unless args.size == @args.size
      if Symbol === @op
        value = GuestLibC.call(@op, *args)
        return Type::Mapped === @return_type ? @return_type.from_native(value, nil) : value
      end
      return FFI.__native_call(@op, *args) unless @bound
      if @cell
        return @cell.get_pointer(0) if args.empty?
        @cell.put_pointer(0, args.first)
        return
      end
      if @factory
        return if FFI.__bound_call(@op, "").first == "\0"
        return Function.new(@return_type.return_type, @return_type.param_types, @factory)
      end
      return CallbackDispatcher.invoke(@op, @notification, args) if @notification
      return BlockingHandle.invoke(@op, @handle, args) if @handle
      return access(*args) if @accessor
      if @word_identity
        ptr = @param_types.first.to_native(args.first, nil)
        token = [ptr.address].pack(FORMATS.fetch(@result))
        data, LastError.error = FFI.__bound_call(@op, token)
        raise ArgumentError, "unexpected pointer identity" unless data == token
        return ptr
      end
      invocation = output_record = base = nil
      packed = +"".b
      @args.each_with_index do |kind, i|
        value = args[i]
        type = @param_types[i]
        if Array === kind && kind.first == :callback
          next if value.nil? && @nullable
          if kind[3]
            value = value.to_ptr if value.respond_to?(:to_ptr)
            raise TypeError unless AbstractMemory === value
            value = value.get_pointer(kind[3] * Type::POINTER.size)
          end
          if kind[3] || type == Type::POINTER
            value = value.to_ptr if value.respond_to?(:to_ptr)
            value = Function.resolve(value) if Pointer === value
            raise TypeError unless Function === value
            type = value.send(:type)
            # For a void(void) notification, invoke the original Ruby block
            # with no arguments. Never cast its native function type.
            if kind[1].empty? && kind[2] == :void && value.send(:callable)
              value = value.send(:callable)
              type = FunctionType.new(:void, [])
            else
              raise ArgumentError unless type.param_types.map(&:name) == kind[1] && type.return_type.name == kind[2]
            end
          end
          (invocation ||= Invocation.new).register(kind, value, type)
          next
        end
        if Type::Mapped === type
          value = type.converter.to_native(value, nil)
        elsif Symbol === value && @enums
          value = @enums.__map_symbol(value)
        end
        if ::Array === kind
          if kind.first == :struct
            raise TypeError unless type.struct_class === value
            value = value.to_ptr
          end
          value = value.to_ptr if Struct === value
          output_record = value if kind.first == :out
          base = value if i.zero? && @result == :interior
          if kind.first == :out && String === value
            raise IndexError if value.bytesize < kind.last
            packed << value.b.byteslice(0, kind.last)
          else
            raise TypeError unless AbstractMemory === value
            packed << value.get_bytes(0, kind.last)
          end
          next
        end
        if kind == :token
          packed << (invocation ||= Invocation.new).token(value)
          next
        end
        if kind == :bytes || kind == :cstring
          if value.nil? && kind == :cstring
            packed << [65535].pack("S")
            next
          end
          value = value.read_bytes(args.last) if kind == :bytes && AbstractMemory === value
          raise ArgumentError unless String === value && value.bytesize < 4096
          raise ArgumentError if kind == :cstring && value.include?("\0")
          packed << [value.bytesize].pack("S") << value.b
          next
        end
        kind = :ulong if kind == :length
        if kind == :buffer_out
          raise TypeError unless AbstractMemory === value
          raise ArgumentError, "short output buffer" if value.size < @output
          next
        end
        if kind == :bool
          raise TypeError unless true.equal?(value) || false.equal?(value)
          value = value ? 1 : 0
        end
        if kind == :longdouble
          packed << Function.extended_bytes(value)
          next
        end
        kind = type.name if @callback_index && type.name == :"u#{kind}"
        format = FORMATS.fetch(kind)
        bytes = [value].pack(format)
        unless [:float, :double].include?(kind)
          raise RangeError unless bytes.unpack1(format) == value
        end
        packed << bytes
      end
      data, LastError.error, written = if invocation&.registered?
        FFI.__callback_call(@op, packed, invocation)
      else
        FFI.__bound_call(@op, packed)
      end
      Function.retain(@op, invocation) if @retain
      if output_record
        if String === output_record
          output_record.replace((written + output_record.b.byteslice(written.bytesize..)).force_encoding(output_record.encoding))
        else
          output_record.write_bytes(written)
        end
      end
      return (invocation || Invocation.new).resolve(data, @return_type) if @result == :token
      return base.slice(data) if @result == :interior
      return data.unpack1("c") if @result == :int_as_char
      args.last.put_bytes(0, data) if @output > 0
      return if @result == :void
      return data if @result == :cstring
      return Function.extended_value(data) if @result == :longdouble
      if @result == :echo
        ptr = Pointer.new(data.unpack1("Q"))
        return Type::Mapped === @return_type ? @return_type.from_native(ptr, nil) : ptr
      end
      if ::Array === @result
        ptr = MemoryPointer.new(data.bytesize).write_bytes(data)
        return @return_type.struct_class.new(ptr) if @result.first == :struct
        return Type::Mapped === @return_type ? @return_type.from_native(ptr, nil) : ptr
      end
      value = data.unpack1(FORMATS.fetch(@result))
      value = !value.zero? if @result == :bool
      Type::Mapped === @return_type ? @return_type.converter.from_native(value, nil) : value
    end
    def access(memory, offset, value = nil)
      action, kind = @accessor
      width = FFI.type_size(kind)
      memory = memory.to_ptr if memory.respond_to?(:to_ptr)
      offset = @param_types[1].to_native(offset, nil) if Type::Mapped === @param_types[1]
      raise ArgumentError unless Integer === offset && offset >= 0
      if String === memory && action == :read
        raise IndexError if offset + width > memory.bytesize
        bytes = memory.byteslice(offset, width).b
      else
        raise ArgumentError unless AbstractMemory === memory
        bytes = memory.get_bytes(offset, width)
      end
      if action == :write
        if kind == :pointer
          value = Pointer::NULL if value.nil?
          raise ArgumentError unless Pointer === value
          bytes = [value.address].pack(width == 8 ? "Q" : "L")
        else
          bytes = [value].pack(FORMATS.fetch(kind))
        end
      end
      data, LastError.error = FFI.__bound_call(@op, bytes.ljust(8, "\0"))
      if kind == :pointer
        token = data.unpack1(width == 8 ? "Q" : "L")
        if action == :write
          raise ArgumentError unless token == value.address
          memory.put_pointer(offset, value)
          return
        end
        ptr = AbstractMemory === memory ? memory.get_pointer(offset) : Pointer.new(token)
        raise ArgumentError unless token == ptr.address
        return @return_type == Type::STRING ? (ptr.read_string unless ptr.null?) : ptr
      end
      if action == :write
        memory.put_bytes(offset, data, 0, width)
        return
      end
      data.unpack1(FORMATS.fetch(kind))
    end
    private :access
    private attr_reader :type, :callable
    def attach(mod, name)
      fn = self
      mod.define_method(name) { |*args, &block| fn.call(*args, &block) }
      mod.send(:module_function, name) unless mod.singleton_class?
    end
  end
end
require "ffi/library"
require "ffi/function"
require_relative "gruby_ffi_variadic"
require_relative "gruby_ffi_ractor" if defined?(GuestProcess)

# Fiddle ships an FFI backend but CRuby normally selects fiddle.so.
# Fall back only when that extension itself is missing.
# Use a saved method like Bootsnap does. A prepended require would also be
# captured by Bootsnap's alias and would no longer have a valid super.
module Kernel
  alias_method :gruby_require_without_fiddle, :require
  private
  def require(feature)
    gruby_require_without_fiddle(feature)
  rescue LoadError => error
    raise unless feature == "fiddle.so" && error.path == feature
    require "fiddle/ffi_backend"
  end
end
