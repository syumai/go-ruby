require "ffi/version"
require "gruby_ffi"
module FFI
  module Platform
    LIBC = "c"
  end
  module NativeType
    VARARGS = :varargs
  end
  def self.make_shareable(obj) = obj.freeze
  class DynamicLibrary
    def self.load_library(name, _flags)
      raise LoadError, "unsupported FFI library" unless name == "c"
      new
    end
    def name = "c"
    def find_function(name)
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
      @op, expected, returns = SIGNATURES.fetch(name)
      unless args == expected && returns == result && options[:convention] == :default
        raise ArgumentError, "unsupported FFI signature"
      end
    end
    def call(*args) = FFI.__native_call(@op, *args)
    def attach(mod, name)
      fn = self
      mod.define_method(name) { |*args| fn.call(*args) }
      mod.send(:module_function, name)
    end
  end
end
require "ffi/library"
module FFI::Library
  def find_type(t) = t
end
