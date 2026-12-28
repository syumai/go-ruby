#!/bin/sh
# Generate a clean rubywasm2go tree for the purego branch after make purego.
set -eu
sdk=${1:-../ruby-wasm}/build/purego
test -s "$sdk/build/internal/internal/wasm2go/data.bin"
test ! -s "$sdk/.wasmify/gem-libs"
test ! -s "$sdk/extensions.lock"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin/.runtime-build/internal/internal"
root=bin/.runtime-build/internal/internal/wasm2go
cp -R "$sdk/build/internal/internal/wasm2go" "$work/$root"
patch -d "$work/bin/.runtime-build" -p1 < memfs.patch
go run ./scripts/locals "$work/$root"
printf '\nconst NoExternalGems = true\n' >>"$work/$root/wasm2go.go"
(cd "$sdk" && shasum -a 256 ruby.wasm) >"$work/ruby.sha256"
cp "$work/ruby.sha256" _purego/
cp LICENSE LICENSE-* LICENSE.wasm* "$work/"
cp -R licenses "$work/"
rm -rf "$work/licenses/native" "$work/licenses/msgpack" "$work/licenses/sqlite3"
: >"$work/licenses/extensions.lock"
cp _purego/licenses/REACTOR.md "$work/licenses/"
here=$PWD
(cd "$work" && python3 "$here/scripts/export-runtime.py" "$here/bin/.pure-export")
