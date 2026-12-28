#!/bin/sh
# Refresh generated sources from a trusted ruby-wasm build.
set -eu
sdk=$1
test -s "$sdk/build/internal/internal/wasm2go/data.bin.gz"
test -s "$sdk/ruby-stdlib.zip"
test -s "$sdk/build/internal/ruby.go"
test -s "$sdk/ruby.wasm"
mkdir -p internal/internal
rm -rf internal/internal/wasm2go
cp -R "$sdk/build/internal/internal/wasm2go" internal/internal/
patch -p1 < memfs.patch
go run ./scripts/locals
cp "$sdk/build/internal/ruby.go" internal/
cp "$sdk/ruby-stdlib.zip" internal/stdlib.zip
(cd "$sdk" && shasum -a 256 ruby.wasm) > ruby.sha256
