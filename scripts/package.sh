#!/bin/sh
# Package the standard CLI from the repository root.
set -eu
make gruby
bin/gruby licenses -strict >/dev/null
archive="bin/gruby_$(go env GOOS)_$(go env GOARCH).tar.gz"
tar -czf "$archive" README.md LICENSE LICENSE-RUBY LICENSE-BSDL \
    LICENSE.wasmify LICENSE.wasm2go DISTRIBUTION.md licenses ruby.sha256 \
    -C bin gruby
echo "$archive"
