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
{"library":"probe","objects":["$tmp/probe.o"],"license":"$PWD/LICENSE","functions":{
  "probe_flip":[["bool"],"bool"], "probe_pair":[["int","buffer_out"],"void",16]}}
JSON
GRUBY_FFI_BINDINGS="$tmp/bindings.json" "$gruby" ext build -o "$tmp/probe.grubyext" ffi@1.17.4
mkdir "$tmp/app"
cat >"$tmp/app/main.rb" <<'RB'
require "ffi"
module Probe
  extend FFI::Library
  ffi_lib "probe"
  attach_function :probe_flip, [:bool], :bool
  attach_function :probe_pair, [:int, :buffer_out], :void
end
raise unless Probe.probe_flip(false) && !Probe.probe_flip(true)
out = FFI::Buffer.new(:long_long, 2)
Probe.probe_pair(-17, out)
raise unless out.get_int64(0) == -17 && out.get_int64(8) == 17
[-> { FFI.__bound_call(-1, "") }, -> { FFI.__bound_call(0, "\x02") },
 -> { FFI.__bound_call(1, "a") }, -> { Probe.probe_pair(1, FFI::Buffer.new(8)) },
 -> { Probe.attach_function :probe_pair, [:int, :pointer], :void }].each do |attempt|
  begin
    attempt.call
    raise "invalid binding accepted"
  rescue ArgumentError
  end
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} ffi static bindings"
RB
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root "$tmp/app" -ext "$tmp/probe.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode ffi static bindings" "$tmp/result"
done
