#!/bin/sh
# Run from the module root after make gruby.
set -eu
: "${WASI_SDK_PATH:?set WASI_SDK_PATH to the WASI SDK root}"
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd examples/ext
unset GRUBYNATIVE
"$gruby" ext sdk "$work/sdk"
test -f "$work/sdk/include/ruby.h"
"$gruby" ext build -o "$work/flags" flags.c
"$gruby" ext build -o "$work/wasm" demo.c
GRUBYNATIVE=link "$gruby" ext build -o "$work/native" demo.c
check_extension() {
  "$gruby" build -ext "$work/$1" -o "$work/app" main.rb
  test "$("$work/app")" = 42
  "$work/app" licenses -strict > "$work/notices"
  grep -q 'licenses/extensions/demo/LICENSE' "$work/notices"
  grep -q '"Mode":"'"$2"'"' "$work/notices"
}
check_extension wasm wasm
check_extension native link
GRUBYNATIVE=load check_extension native load
unset WASI_SDK_PATH
"$gruby" test -c -ext "$work/wasm" -ext "$work/flags" -o "$work/check" main.rb both.rb
"$work/check"
