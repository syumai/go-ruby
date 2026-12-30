#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/date.grubyext" date@3.7.1
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/date.grubyext" date date_core date_core.o date_parse.o date_strftime.o date_strptime.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/date -ext "$tmp/date.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode date 3.7.1 calendar" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem date 3.7.1' "$tmp/notices"
done
