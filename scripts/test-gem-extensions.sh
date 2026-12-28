#!/bin/sh
# Execute from the module root after make gruby.
set -eu
export GRUBY_SDK="${GRUBY_SDK:-$PWD/../ruby-wasm}"
gruby="$PWD/bin/gruby"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd compat/gemext
"$gruby" ext build -prelink -lock Gemfile.lock -o "$tmp/gems.grubyext"
GRUBY_SDK="$tmp/no-sdk" "$gruby" test -c -ext "$tmp/gems.grubyext" -o "$tmp/checks"
"$tmp/checks"
"$tmp/checks" licenses -strict > "$tmp/notices"
grep -q 'Native gem sqlite3 2.11.0' "$tmp/notices"
