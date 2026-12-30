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
#include <stdarg.h>
#include <pthread.h>
typedef void (*listener)(int);
typedef struct { listener fn; int value; } event;
static listener subscriber;
static void *deliver(void *arg) {
  event *e = arg;
  e->fn(e->value);
  return NULL;
}
void probe_post(listener fn, int value) {
  pthread_t worker;
  event e = { fn, value };
  if (!pthread_create(&worker, NULL, deliver, &e))
    pthread_join(worker, NULL);
}
void probe_register(listener fn) { subscriber = fn; }
void probe_trigger(int value) { probe_post(subscriber, value); }
void probe_pack(int64_t *out, const char *fmt, ...) {
  va_list args;
  va_start(args, fmt);
  while (*fmt) {
    if (*fmt++ == 'i') *out++ = va_arg(args, int);
    else *out++ = (int64_t)va_arg(args, double);
  }
  va_end(args);
}
int probe_combine(int x, ...) {
  va_list args;
  va_start(args, x);
  int (*a)(int) = va_arg(args, int (*)(int));
  int (*b)(int) = va_arg(args, int (*)(int));
  va_end(args);
  return a(x) - b(x);
}
#include <string.h>
typedef struct { int8_t kind; int32_t value; } ProbeItem;
int probe_store(ProbeItem *out, ProbeItem in) {
  memset(out, 0xff, sizeof(*out));
  out->kind = in.kind;
  out->value = in.value;
  return in.value;
}
void *probe_member(ProbeItem *item) { return item->kind ? &item->value : NULL; }
const void *probe_ref(const void *(*callback)(void)) { return callback ? callback() : NULL; }
const void *probe_foreign(const void *(*callback)(void)) {
  static int unrelated;
  callback();
  return &unrelated;
}
ProbeItem probe_transform(ProbeItem (*callback)(ProbeItem), ProbeItem item) {
  return callback(item);
}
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
{"library":"probe","objects":["$tmp/probe.o"],"license":"$PWD/LICENSE","records":{
  "vec":["double",2],"item":{"fields":["char","int"]}},
  "callbacks":{"unary":[["int"],"int"],"second":[["int"],"int"],
    "transform":[["item"],"item"],"get_ref":[[],"token"]},
  "nullable_callbacks":["probe_ref"],
  "format_outputs":{"probe_pack":[["buffer_out","string"],"void","id"]},
  "joined_notifications":{"probe_post":null,"probe_register":"probe_trigger"},
  "variadic_callbacks":{"probe_combine":1},
  "accessors":{"probe_read":["read","int"]},"functions":{
  "probe_flip":[["bool"],"bool"], "probe_pair":[["int","buffer_out"],"void",16],
  "probe_swap":[["vec"],"vec"], "probe_sum":[["ref:vec"],"double"],
  "probe_equal":[["bytes","cstring","length"],"int"],
  "probe_transform":[["transform","item"],"item"],
  "probe_ref":[["get_ref"],"token"], "probe_foreign":[["get_ref"],"token"],
  "probe_twice":[["int","unary"],"int"],
  "probe_combine":[["int","unary","second"],"int"],
  "probe_store":[["out:item","item"],"int"], "probe_member":[["ref:item"],"interior"]}}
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
  class Item < FFI::Struct
    layout :kind, :char, :value, :int
  end
  attach_function :probe_store, [:pointer, Item.by_value], :int
  attach_function :probe_member, [:pointer], :pointer
  attach_function :probe_pack, [:buffer_out, :string, :varargs], :void
  callback :get_ref, [], :pointer
  callback :transform, [Item.by_value], Item.by_value
  attach_function :probe_transform, [:transform, Item.by_value], Item.by_value
  attach_function :probe_ref, [:get_ref], :pointer
  attach_function :probe_foreign, [:get_ref], :pointer
  callback :unary, [:int], :int
  attach_function :probe_combine, [:int, :varargs], :int
  callback :listener, [:int], :void
  attach_function :probe_post, [:listener, :int], :void
  attach_function :probe_register, [:listener], :void
  attach_function :probe_trigger, [:int], :void
  attach_function :probe_twice, [:int, :unary], :int
  attach_function :probe_swap, [Vector.by_value], Vector.by_value
  attach_function :probe_sum, [:pointer], :double
  attach_function :probe_read, [:pointer, :int], :int
  attach_function :probe_equal, [:pointer, :string, :size_t], :int
  attach_function :probe_flip, [:bool], :bool
  attach_function :probe_pair, [:int, :buffer_out], :void
end
item, copy = Probe::Item.new, Probe::Item.new
begin
  Probe.probe_member(item)
  raise "unrelated address accepted"
rescue ArgumentError
end
item[:kind], item[:value] = 1, 73
ref = item.to_ptr
raise unless Probe.probe_ref(nil).null?
raise unless Probe.probe_ref { ref }.equal?(ref)
changed = Probe.probe_transform(item) { |v| v[:value] += 1; v }
raise unless changed[:value] == 74 && item[:value] == 73
raise unless changed.to_ptr.get_bytes(1, 3) == "\0" * 3
begin
  Probe.probe_foreign { ref }
  raise "foreign callback pointer accepted"
rescue ArgumentError
end
raise unless Probe.probe_store(copy, item) == 73 && copy[:value] == 73
raise unless copy.to_ptr.get_bytes(1, 3) == "\0" * 3
Probe.probe_member(copy).write_int(41)
raise unless copy[:value] == 41 && item[:value] == 73
begin
  Probe.probe_trigger(0)
  raise "unregistered handler"
rescue ArgumentError
end
events = []
caller_thread = Thread.current
Probe.probe_register { |n| events << [Thread.current, n] }
Probe.probe_trigger(17)
Probe.probe_post(-3) { |n| events << [Thread.current, n] }
Probe.probe_register { |n| events << [Thread.current, n * 2] }
Probe.probe_trigger(4)
raise unless events.map(&:last) == [17, -3, 8]
raise unless events.map(&:first).uniq.size == 3
raise unless events.all? { |t, _| t.is_a?(Thread) && t != caller_thread && !t.alive? }
begin
  Probe.probe_post(5) { raise RangeError, "post failed" }
  raise "unhandled callback error"
rescue RangeError => error
  raise unless error.message == "post failed"
end
Probe.probe_trigger(3)
raise unless events.last.last == 6
buf = FFI::Buffer.new(:long_long, 2)
Probe.probe_pack(buf, "id", :int, -17, :double, 2.25)
raise unless buf.read_array_of_int64(2) == [-17, 2]
raise unless Probe.probe_combine(3, :unary, ->(i) { i + 2 }, :unary, ->(i) { i * 3 }) == -4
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
[-> { Probe.probe_pack(buf, "i", :double, 1.0) },
 -> { Probe.probe_pack(buf, "iii", :int, 1, :int, 2, :int, 3) },
 -> { FFI.__extra_call(1, "p" + "x" * 8) }, -> { FFI.__extra_call(1, "i") },
 -> { FFI.__bound_call(5, [1].pack("l")) },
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
module SharedProbe
  module Arithmetic
    extend FFI::Library
    ffi_lib "probe"
    callback :unary, [:int], :int
    attach_function :probe_twice, [:int, :unary], :int
    freeze
  end
  module Increment
    def self.call(n) = n + 1
  end
  fn = Ractor.make_shareable(FFI::Function.new(:int, [:int], Increment))
  record = Class.new(FFI::Struct) { layout :n, :int }.new
  record[:n] = 40
  value = Ractor.new(fn, Ractor.make_shareable(record)) do |callback, item|
    raise unless item.frozen? && ::FFI::Type::INT
    Arithmetic.probe_twice(item[:n], callback)
  end.value
  raise unless value == 42
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} ffi static bindings"
RB
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root "$tmp/app" -ext "$tmp/probe.grubyext" -o "$tmp/test"
  GRUBY_GUEST_PROCESSES=1 PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode ffi static bindings" "$tmp/result"
done
