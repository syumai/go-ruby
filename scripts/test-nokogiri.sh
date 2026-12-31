#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/noko.grubyext" nokogiri@1.20.0
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/noko.grubyext" nokogiri nokogiri/nokogiri
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/nokogiri -ext "$tmp/noko.grubyext" -o "$tmp/test"
  GRUBY_GUEST_FORK=1 PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode nokogiri 1.20.0 readers" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'libxml2 2.13.9 (document and schema engines)' "$tmp/notices"
  grep -q 'libxslt and libexslt 1.1.43' "$tmp/notices"
  grep -q 'Native gem nokogiri 1.20.0' "$tmp/notices"
done
