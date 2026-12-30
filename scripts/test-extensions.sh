#!/bin/sh
# Run from the module root after make gruby.
set -eu
unset WASI_SDK_PATH
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd examples/ext
unset GRUBYNATIVE
"$gruby" ext sdk "$work/sdk"
test -f "$work/sdk/include/ruby.h"
cc -I"$work/sdk/include" ../../ext/testdata/wire.c -o "$work/wire"
"$work/wire"
cc -pthread -I"$work/sdk/include" -DGRUBY_INIT=Init_flags -DGRUBY_ENTRY=callback_entry \
  flags.c "$work/sdk/entry.c" ../../ext/testdata/abort.c -o "$work/abort"
"$work/abort"
"$gruby" ext build -o "$work/flags" flags.c
"$gruby" ext build -o "$work/native" demo.c
check_extension() {
  "$gruby" build -ext "$work/$1" -o "$work/app" main.rb
  result=$("$work/app")
  test "$result" = 42
  "$work/app" licenses -strict > "$work/notices"
  grep -q 'licenses/extensions/demo/LICENSE' "$work/notices"
  grep -q '"Native":{"Format":' "$work/notices"
  if [ "$2" = load ]; then
    grep -q '"Libraries":' "$work/notices"
  fi
  grep -q '"Mode":"'"$2"'"' "$work/notices"
}

check_extension native link
GRUBYNATIVE=load check_extension native load
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" test -c -ext "$work/native" -ext "$work/flags" -o "$work/check" main.rb both.rb
  "$work/check"
done

# A stale adapter directory can have matching manifest strings while
# containing a relocatable object instead of a loadable library.
cp "$work/native/_go/module.o" "$work/native/_load/module.so"
if GRUBYNATIVE=load "$gruby" build -ext "$work/native" -o "$work/stale" main.rb 2>"$work/error"; then
  echo 'accepted wrong native module type' >&2
  exit 1
fi
grep -q 'incompatible native object' "$work/error"
test ! -e "$work/stale"
