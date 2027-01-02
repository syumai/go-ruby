#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/buffer.grubyext" nio4r@2.8.1
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/buffer.grubyext" nio4r nio4r_ext bytebuffer.o monitor.o nio4r_ext.o selector.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/nio4r -ext "$tmp/buffer.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode nio4r 2.8.1 ByteBuffer" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem nio4r 2.8.1' "$tmp/notices"
done
