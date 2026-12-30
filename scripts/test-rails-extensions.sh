#!/bin/sh
# Use the Gemfile and Gemfile.lock of a fresh Rails 8.1.4.1 application.
set -eu
app=${1:?supply a rails new application directory}
gruby="$PWD/bin/gruby"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/app"
cp "$app/Gemfile" "$app/Gemfile.lock" "$tmp/app/"
cp -R compat/gemext/bootsnap/lib "$tmp/app/lib"
cp compat/gemext/bootsnap/setup.rb "$tmp/app/"
cat compat/gemext/sdk/test/rails_extensions.rb compat/gemext/nokogiri/main.rb \
  compat/gemext/nio4r/main.rb compat/gemext/prism/main.rb \
  compat/gemext/bootsnap/main.rb compat/gemext/io-console/main.rb compat/gemext/bigdecimal/main.rb compat/gemext/json/main.rb compat/gemext/msgpack/main.rb compat/gemext/date/main.rb compat/gemext/rbs/main.rb compat/gemext/openssl/main.rb compat/gemext/openssl/active_support.rb > "$tmp/app/main.rb"
export GRUBY_BUNDLE_WITHOUT=development:test GRUBY_BUNDLE_PRUNE=1
cd "$tmp/app"
"$gruby" ext build -lock Gemfile.lock -o "$tmp/bundle.grubyext"
"$gruby" ext build -lock Gemfile.lock -o "$tmp/subsets.grubyext" nokogiri openssl nio4r prism rbs date msgpack json bigdecimal io-console bootsnap
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -ext "$tmp/bundle.grubyext" -ext "$tmp/subsets.grubyext" -o "$tmp/$mode" main.rb
  "$tmp/$mode" > "$tmp/results"
  cat "$tmp/results"
  test "$(grep -c "^ok wasm32-wasi $mode " "$tmp/results")" = 17
  grep -Fxq 'PASS ActiveSupport verifier and encryptor' "$tmp/results"
done
