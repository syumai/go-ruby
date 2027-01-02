#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/msgpack.grubyext" msgpack@1.8.8
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/msgpack.grubyext" msgpack msgpack/msgpack
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/msgpack -ext "$tmp/msgpack.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode msgpack 1.8.8 packer" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem msgpack 1.8.8' "$tmp/notices"
done
