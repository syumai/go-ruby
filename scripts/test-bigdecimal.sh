#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/bigdecimal.grubyext" bigdecimal@4.1.4
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/bigdecimal.grubyext" bigdecimal bigdecimal bigdecimal.o missing.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/bigdecimal -ext "$tmp/bigdecimal.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode bigdecimal 4.1.4 arithmetic" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem bigdecimal 4.1.4' "$tmp/notices"
done
