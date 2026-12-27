#!/usr/bin/env bash
# Materialize a standalone go-ruby module without replacing the default VM.
set -eu
src=$(cd "$(dirname "$0")" && pwd)
sdk=$(cd "$1" && pwd -P)
test -s "$sdk/lock.sha256"
test -s "$sdk/ruby-stdlib.zip"
dst="$sdk/go-ruby"
mkdir -p "$dst/internal"
cd "$src"
cp -f go.mod go.sum flags.sh Makefile memfs.patch ruby.go LICENSE LICENSE.wasm2go "$dst/"
cp -R rack cmd "$dst/"
cp -R internal/compat internal/*.go "$dst/internal/"
cd "$dst"
make sync RUBY_WASM="$sdk"
make gruby
