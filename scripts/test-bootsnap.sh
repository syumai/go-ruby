#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/bootsnap.grubyext" bootsnap@1.27.1
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/bootsnap.grubyext" bootsnap bootsnap/bootsnap bootsnap.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/bootsnap -ext "$tmp/bootsnap.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode bootsnap 1.27.1 scanner" "$tmp/result"
  GRUBY_GUEST_UID=1001 PATH="$tmp" "$tmp/test" > "$tmp/nonroot"
  grep -Fx "ok wasm64-wasi $mode bootsnap 1.27.1 scanner" "$tmp/nonroot"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem bootsnap 1.27.1' "$tmp/notices"
done
