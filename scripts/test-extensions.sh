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
for mode in wasm link load; do
  GRUBYNATIVE=$mode "$gruby" ext build -o "$work/$mode" demo.c
  "$gruby" build -ext "$work/$mode" -o "$work/app" main.rb
  test "$("$work/app")" = 42
  "$work/app" licenses -strict > "$work/notices"
  grep -q 'licenses/extensions/demo/LICENSE' "$work/notices"
done
unset WASI_SDK_PATH
"$gruby" test -c -ext "$work/wasm" -ext "$work/flags" -o "$work/check" main.rb both.rb
"$work/check"
