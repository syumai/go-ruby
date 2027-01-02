#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/json.grubyext" json@3.3.2
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/json.grubyext" json json/ext/generator generator.o
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/json.grubyext" json json/ext/parser parser.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/json -ext "$tmp/json.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode json 3.3.2 generator" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem json 3.3.2' "$tmp/notices"
done
