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
