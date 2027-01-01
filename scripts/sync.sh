#!/bin/sh
# Refresh the bridge and stdlib, keeping the default interpreter out of tree.
set -eu
sdk=$1
test -s "$sdk/build/internal/internal/wasm2go/data.bin"
test -s "$sdk/ruby-stdlib.zip"
test -s "$sdk/build/internal/ruby.go"
test -s "$sdk/ruby.wasm"
work=bin/.runtime-build
if test "${LOCAL_RUNTIME:-0}" = 1; then work=.; fi
root="$work/internal/internal/wasm2go"
mkdir -p "$work/internal/internal"
rm -rf "$root"
cp -R "$sdk/build/internal/internal/wasm2go" "$work/internal/internal/"
patch -d "$work" -p1 < memfs.patch
patch -d "$work" -p1 < memfs-cow.patch
patch -d "$work" -p1 < memfs-fork.patch
patch -d "$work" -p1 < memfs-preallocate.patch
go run ./scripts/locals "$root"
cp "$sdk/build/internal/ruby.go" internal/
cp "$sdk/ruby-stdlib.zip" internal/stdlib.zip
(cd "$sdk" && shasum -a 256 ruby.wasm) > ruby.sha256

# Custom Gemfile.lock builds must also work when imported via go.mod replace.
# A replace inside the generated module would be ignored by downstream Go apps.
from=github.com/syumai/go-ruby/internal/internal/wasm2go
to=github.com/syumai/rubywasm2go
if test "${LOCAL_RUNTIME:-0}" = 1; then old=$from; from=$to; to=$old; fi
for file in internal/*.go; do
    if grep -qF "$from" "$file"; then
        sed "s|$from|$to|g" "$file" > "$file.tmp"
        mv "$file.tmp" "$file"
    fi
done

if test "${LOCAL_RUNTIME:-0}" != 1; then
    cp "$sdk/extensions.lock" licenses/extensions.lock
    cp "$sdk/DISTRIBUTION.md" licenses/REACTOR.md
    rm -rf licenses/native
    cp -R "$sdk/licenses/native" licenses/
    cp -R "$sdk/licenses/dbm" "$sdk/licenses/sdbm" licenses/
fi
