#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/prism.grubyext" prism@2.3.0
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/prism.grubyext" prism prism/prism
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/prism -ext "$tmp/prism.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode prism 2.3.0 parser" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem prism 2.3.0' "$tmp/notices"
done
