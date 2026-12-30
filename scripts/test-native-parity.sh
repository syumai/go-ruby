#!/bin/sh
# Compile one fixture against the host CRuby headers and both SDK modes.
set -eu
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp ext/testdata/parity/parity.c ext/testdata/parity/main.rb LICENSE "$work/"
cd "$work"
ruby="${GRUBY_RUBY:-ruby}"
"$ruby" -v
"$ruby" -rmkmf -e 'create_makefile("parity")'
make
"$ruby" -I. main.rb >host.log
test "$(wc -l <host.log)" -eq 21
"$gruby" ext build -o sdk parity.c
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -ext sdk -o app main.rb
  ./app >"$mode.log"
  diff -u host.log "$mode.log"
  echo "ok $mode"
done
