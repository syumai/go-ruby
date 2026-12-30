require "ffi"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("ffi") == "1.17.4"
raise unless FFI.method(:__native_call).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
raise unless FFI.method(:__memory).source_location.first == FFI.method(:__native_call).source_location.first
memory = FFI::Buffer.alloc_inout(:uint32, 2)
network = memory.order(:network)
network.put_uint32(0, 0x01020304)
raise unless memory.read_bytes(4) == "\x01\x02\x03\x04".b
memory[1].write_int(-3)
raise unless memory.get_int(4) == -3
copy = memory.dup
memory.clear
raise unless copy.get_int(4) == -3 && memory.get_int(4).zero?
begin
  FFI.__memory(7, "x")
  raise "short scalar accepted"
rescue ArgumentError
end
module LibProbe
  extend FFI::Library
  ffi_lib FFI::Library::LIBC
  attach_function :strlen, [:string], :size_t
  attach_function :strdup, [:string], :strptr
  attach_function :free, [:pointer], :void
  attach_function :memcpy, [:pointer, :pointer, :ulong], :pointer
  attach_function :strcmp, [:string, :string], :int
  attach_function :compare, :memcmp, [:buffer_in, :buffer_in, :size_t], :int
  attach_function :abs, [:int], :int
  attach_function :strspn, [:string, :string], :size_t
  attach_function :strcspn, [:string, :string], :size_t
  attach_function :strncmp, [:string, :string, :size_t], :int
end
raise unless LibProbe.strspn("1122x", "12") == 4 && LibProbe.strcspn("abc/def", "/") == 3
raise unless LibProbe.strncmp("abc", "abd", 2).zero? && LibProbe.strncmp("abc", "abd", 3) < 0
raise unless LibProbe.strlen("雪") == 3 && LibProbe.abs(-42) == 42
raise unless LibProbe.strcmp("a", "b") < 0
raise unless LibProbe.compare("a\0b", "a\0c", 2) == 0 && LibProbe.compare("a\0b", "a\0c", 3) < 0
begin
  LibProbe.compare("a", "", 1)
  raise "unchecked length"
rescue ArgumentError
end
begin
  LibProbe.attach_function :unknown, [], :int
  raise "unsupported FFI symbol"
rescue FFI::NotFoundError
end
begin
  LibProbe.strlen("a\0b")
  raise "embedded NUL accepted"
rescue ArgumentError
end
begin
  LibProbe.attach_function :abs, [:string], :int
  raise "incorrect signature accepted"
rescue ArgumentError
end
begin
  LibProbe.ffi_lib("unsupported")
  raise "unlisted library accepted"
rescue LoadError
end
str, allocated = LibProbe.strdup("abc")
view = allocated.slice(1, 2)
dest = FFI::MemoryPointer.new(:char, 4)
LibProbe.memcpy(dest, allocated, 4)
LibProbe.free(allocated)
raise unless str == "abc" && dest.read_string == str
begin
  view.read_string
  raise "released slice still readable"
rescue RuntimeError => error
  raise unless error.message == "released memory"
end
class ProbePair < FFI::Struct
  layout :a, :int, :b, :int
end
class ProbeUnion < FFI::Union
  layout :pair, ProbePair, :parts, [:int, 2]
end
record = ProbeUnion.new
record[:pair][:a] = 13
record[:parts][1] = -7
copy = record.dup
record[:pair][:b] = 42
raise unless copy[:parts].to_a == [13, -7] && record[:parts].to_a == [13, 42]
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} ffi 1.17.4 libffi"
