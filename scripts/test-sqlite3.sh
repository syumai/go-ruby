#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/sqlite3.grubyext" sqlite3@2.12.0
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/sqlite3.grubyext" sqlite3 sqlite3/sqlite3_native aggregator.o backup.o database.o exception.o sqlite3.o statement.o
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/sqlite3 -ext "$tmp/sqlite3.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode sqlite3 2.12.0 memory" "$tmp/result"
  GRUBY_GUEST_FORK=1 PATH="$tmp" "$tmp/test" fork > "$tmp/fork"
  grep -Fx "ok fork isolated sqlite3 handles" "$tmp/fork"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'SQLite version-3.49.1 ext/misc/uint.c' "$tmp/notices"
  grep -Fq 'SQLite 3.55.0 (packaged engine)' "$tmp/notices"
  grep -q 'Native gem sqlite3 2.12.0' "$tmp/notices"
done
