#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
"$gruby" ext build -o "$tmp/crypto.grubyext" openssl@4.1.0
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/crypto.grubyext" openssl openssl
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root compat/gemext/openssl -ext "$tmp/crypto.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm64-wasi $mode openssl 4.1.0 kdf hmac aes" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem openssl 4.1.0' "$tmp/notices"
done
