#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/io-console.grubyext" io-console@0.9.6
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/io-console.grubyext" io-console io/console console.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/io-console -ext "$tmp/io-console.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode io-console 0.9.6 output" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem io-console 0.9.6' "$tmp/notices"
done
