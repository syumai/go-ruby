#!/bin/sh
# Use the Gemfile and Gemfile.lock of a fresh Rails 8.1.4.1 application.
set -eu
app=${1:-compat/gemext/rails}
if [ "$#" -eq 0 ]; then
  # Bundler 4.1.4 and the platform used when generating the fixture.
  export GRUBY_BUNDLER_SHA256=${GRUBY_BUNDLER_SHA256:-06422046a19bb67b046795d744a662f01d03a7c5e8ef44afbc3431f31c8dee2f}
  export GRUBY_GEM_PLATFORM=${GRUBY_GEM_PLATFORM:-arm64-darwin}
fi
checker="$PWD/scripts/check-upstream.rb"
gruby=${GRUBY:-"$PWD/bin/gruby"}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/app"
cp "$app/Gemfile" "$app/Gemfile.lock" "$tmp/app/"
cp -R compat/gemext/bootsnap/lib "$tmp/app/lib"
subsets="nokogiri nio4r prism ffi bootsnap io-console bigdecimal json msgpack date rbs openssl sqlite3"
{
  cat compat/gemext/sdk/test/rails_extensions.rb
  for gem in $subsets; do
    cat "compat/gemext/$gem/main.rb"
  done
  cat compat/gemext/openssl/active_support.rb compat/gemext/sqlite3/active_record.rb
} > "$tmp/app/main.rb"
export GRUBY_BUNDLE_WITHOUT=development:test GRUBY_BUNDLE_PRUNE=1
cd "$tmp/app"
"$gruby" ext build -lock Gemfile.lock -o "$tmp/bundle.grubyext"
"$gruby" ext build -lock Gemfile.lock -o "$tmp/subsets.grubyext" $subsets
"${GRUBY_RUBY:-ruby}" "$checker" "$tmp/subsets.grubyext" --rails
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -ext "$tmp/bundle.grubyext" -ext "$tmp/subsets.grubyext" -o "$tmp/$mode" main.rb
  "$tmp/$mode" > "$tmp/results" || { cat "$tmp/results"; exit 1; }
  cat "$tmp/results"
  for gem in erb websocket-driver ed25519 bcrypt_pbkdf puma racc $subsets; do
    version=$(awk -v gem="$gem" '/^    [a-z]/ && $1 == gem {gsub(/[()]/, "", $2); sub(/-.*/, "", $2); print $2; exit}' Gemfile.lock)
    test -n "$version"
    printf '%s %s\n' "$gem" "$version"
  done > "$tmp/expected"
  LC_ALL=C sort -o "$tmp/expected" "$tmp/expected"
  awk -v mode="$mode" '$1 == "ok" && $2 == "wasm32-wasi" && $3 == mode {print $4, $5}' "$tmp/results" | LC_ALL=C sort > "$tmp/actual"
  diff -u "$tmp/expected" "$tmp/actual"
  grep -Fxq 'PASS ActiveSupport verifier and encryptor' "$tmp/results"
  grep -Fxq "PASS ActiveRecord SQLite3::MemoryDatabase" "$tmp/results"
done
