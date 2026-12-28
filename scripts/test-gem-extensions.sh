#!/bin/sh
# Execute from the module root after make gruby.
set -eu
gruby="$PWD/bin/gruby"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd compat/gemext
unset GRUBYNATIVE
"$gruby" ext build -lock Gemfile.lock -o "$tmp/gems.grubyext"
set -- -ext "$tmp/gems.grubyext"
if [ "${GRUBY_TEST_CLIENTS:-}" = 1 ]; then
  "$gruby" ext build -lock clients.lock -o "$tmp/clients.grubyext"
  set -- "$@" -ext "$tmp/clients.grubyext"
fi
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" test -c "$@" -o "$tmp/checks"
  "$tmp/checks"
  "$tmp/checks" licenses -strict > "$tmp/notices"
  grep -q "GRUBYNATIVE=$mode" "$tmp/notices"
  grep -q 'Native gem sqlite3 2.11.0' "$tmp/notices"
done
