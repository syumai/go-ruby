#!/bin/sh
# Execute from the module root after make gruby.
set -eu
gruby="$PWD/bin/gruby"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd compat/gemext/sdk
unset GRUBYNATIVE
"$gruby" ext build -lock Gemfile.lock -o "$tmp/gems.grubyext"
export GRUBY_RUBY="$tmp/missing-ruby"
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" test -c -ext "$tmp/gems.grubyext" -o "$tmp/checks"
  PATH="$tmp" "$tmp/checks" > "$tmp/results"
  cat "$tmp/results"
  test "$(grep -c "^ok wasm32-wasi $mode " "$tmp/results")" -eq 4
  "$tmp/checks" licenses -strict > "$tmp/notices"
  grep -q "GRUBYNATIVE=$mode" "$tmp/notices"
  grep -q 'Native gem websocket-driver 0.9.2' "$tmp/notices"
done
