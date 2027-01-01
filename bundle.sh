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
cp -f go.mod go.sum flags.sh Makefile memfs.patch memfs-cow.patch memfs-fork.patch memfs-preallocate.patch config.go ruby.go run.go notices.go LICENSE LICENSE-RUBY LICENSE-BSDL LICENSE.wasm2go LICENSE.wasmify DISTRIBUTION.md "$dst/"
# This generated directory can contain notices from a previous module pin.
rm -rf "$dst/licenses"
cp -R licenses "$dst/"
rm -rf "$dst/licenses/native"
cp internal/compat/nio/LICENSE.md "$dst/licenses/nio4r.md"
cp "$sdk/extensions.lock" "$dst/licenses/extensions.lock"
if test -d "$sdk/licenses"; then
  cp -R "$sdk/licenses/." "$dst/licenses/"
  cp "$sdk/DISTRIBUTION.md" "$dst/licenses/REACTOR.md"
else
  echo "Older SDK without locked gem notices. Rebuild before distribution." >&2
fi
# Remove obsolete generated command sources left by pre-internal/gruby bundles.
for name in build build_test ext ext_test gems licenses licenses_test main_test serve serve_test; do
  rm -f "$dst/cmd/gruby/$name.go"
done
cp -R ext rack cmd scripts "$dst/"
# Remove obsolete fallback sources when refreshing an existing SDK build.
rm -f "$dst/internal/password.go" "$dst/internal/compat/bcrypt.rb"
cp -R internal/gruby internal/mod internal/compat internal/*.go "$dst/internal/"
cd "$dst"
LOCAL_RUNTIME=1 make sync RUBY_WASM="$sdk"
make gruby
