#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/ffi.grubyext" ffi@1.17.4
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/ffi.grubyext" ffi ffi_c
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/ffi -ext "$tmp/ffi.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode ffi 1.17.4 libffi" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem ffi 1.17.4' "$tmp/notices"
done

# Exercise the optional fixed ABI with a separate package. No guest file
# path is passed to dlopen and the default package has no extra entries.
cat >"$tmp/probe.c" <<'C'
#include <stdint.h>
#include <stdbool.h>
#include <string.h>
int32_t probe_twice(int32_t x, int32_t (*fn)(int32_t)) {
  return fn(fn(x));
}
int32_t probe_equal(const void *a, const char *b, size_t n) { return !memcmp(a, b, n); }
int32_t probe_read(void *ptr, int offset) {
  int32_t out;
  memcpy(&out, (char *)ptr + offset, sizeof(out));
  return out;
}
typedef struct { double v[2]; } ProbeVector;
ProbeVector probe_swap(ProbeVector in) {
  return (ProbeVector){{in.v[1], in.v[0]}};
}
double probe_sum(const ProbeVector *in) { return in->v[0] + in->v[1]; }
bool probe_flip(bool value) { return !value; }
void probe_pair(int32_t value, int64_t *out) {
  out[0] = value;
  out[1] = -(int64_t)value;
}
C
set -- -fPIC -O2
if [ "$(uname)" = Darwin ]; then set -- "$@" -flto; fi
"${CC:-cc}" "$@" -c "$tmp/probe.c" -o "$tmp/probe.o"
cat >"$tmp/bindings.json" <<JSON
{"library":"probe","objects":["$tmp/probe.o"],"license":"$PWD/LICENSE","records":{"vec":["double",2]},
  "callbacks":{"unary":[["int"],"int"]},
  "accessors":{"probe_read":["read","int"]},"functions":{
  "probe_flip":[["bool"],"bool"], "probe_pair":[["int","buffer_out"],"void",16],
  "probe_swap":[["vec"],"vec"], "probe_sum":[["ref:vec"],"double"],
  "probe_equal":[["bytes","cstring","length"],"int"],
  "probe_twice":[["int","unary"],"int"]}}
JSON
GRUBY_FFI_BINDINGS="$tmp/bindings.json" "$gruby" ext build -o "$tmp/probe.grubyext" ffi@1.17.4
mkdir "$tmp/app"
cat >"$tmp/app/main.rb" <<'RB'
require "ffi"
module Probe
  extend FFI::Library
  ffi_lib "probe"
  class Vector < FFI::Struct
    layout :x, :double, :y, :double
  end
  callback :unary, [:int], :int
  attach_function :probe_twice, [:int, :unary], :int
  attach_function :probe_swap, [Vector.by_value], Vector.by_value
  attach_function :probe_sum, [:pointer], :double
  attach_function :probe_read, [:pointer, :int], :int
  attach_function :probe_equal, [:pointer, :string, :size_t], :int
  attach_function :probe_flip, [:bool], :bool
  attach_function :probe_pair, [:int, :buffer_out], :void
end
raise unless Probe.probe_twice(1) { |x| Probe.probe_twice(x) { |y| y + 1 } } == 5
begin
  Probe.probe_twice(0) { raise RangeError, "callback aborted" }
  raise "callback exception lost"
rescue RangeError => error
  raise unless error.message == "callback aborted"
end
raise unless Probe.probe_twice(3, ->(x) { x * 2 }) == 12
vec = Probe::Vector.new
vec[:x], vec[:y] = 2.5, -1.0
swapped = Probe.probe_swap(vec)
raise unless swapped[:x] == -1.0 && swapped[:y] == 2.5 && Probe.probe_sum(vec.to_ptr) == 1.5
raise unless Probe.probe_flip(false) && !Probe.probe_flip(true)
out = FFI::Buffer.new(:long_long, 2)
Probe.probe_pair(-17, out)
raise unless out.get_int64(0) == -17 && out.get_int64(8) == 17
raise unless Probe.probe_read(out, 8) == 17
raise unless Probe.probe_equal("ab\0", "ab", 3) == 1
begin
  Probe.probe_read(out, 13)
  raise "out of bounds read"
rescue IndexError
end
[-> { FFI.__bound_call(5, [1].pack("l")) },
 -> { Probe.probe_equal("a", "abc", 2) }, -> { Probe.probe_equal("abc", "a", 3) },
 -> { Probe.probe_equal("", "a\0b", 0) }, -> { FFI.__bound_call(4, "\xff\xff") },
 -> { FFI.__bound_call(-1, "") }, -> { FFI.__bound_call(0, "\x02") },
 -> { FFI.__bound_call(2, "x" * 15) }, -> { FFI.__bound_call(3, "x" * 15) },
 -> { FFI.__bound_call(1, "a") }, -> { Probe.probe_pair(1, FFI::Buffer.new(8)) },
 -> { Probe.attach_function :probe_pair, [:int, :pointer], :void }].each do |attempt|
  begin
    attempt.call
    raise "invalid binding accepted"
  rescue ArgumentError
  end
end
module GuestIO
  extend FFI::Library
  ffi_lib "c"
  attach_function :read, [:int, :pointer, :size_t], :ssize_t
  attach_function :fopen, [:string, :string], :pointer
  attach_function :fwrite, [:pointer, :ulong, :ulong, :pointer], :ulong
  attach_function :fclose, [:pointer], :int
end
s = GuestIO.fopen("/tmp/ffi-roundtrip", "wb")
raise "open #{FFI.errno}" if s.null?
p = FFI::MemoryPointer.from_string("Hello")
raise "write" unless GuestIO.fwrite(p, 1, 5, s) == 5
GuestIO.fclose(s)
p.clear
File.open("/tmp/ffi-roundtrip", "rb") do |f|
  raise "read #{FFI.errno}" unless GuestIO.read(f.fileno, p, 5) == 5
  raise "content" unless p.read_string == "Hello"
end
File.unlink("/tmp/ffi-roundtrip")
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} ffi static bindings"
RB
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root "$tmp/app" -ext "$tmp/probe.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode ffi static bindings" "$tmp/result"
done
