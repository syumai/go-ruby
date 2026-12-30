#!/bin/sh
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
gruby="$PWD/bin/gruby"
mkdir "$tmp/app"
cp compat/gemext/rbs/main.rb compat/gemext/rbs/LICENSE "$tmp/app/"
"$gruby" gem install -dir "$tmp/app/vendor" compat/gemext/rbs/gems.txt
"$gruby" ext build -o "$tmp/rbs.grubyext" rbs@4.4.1 prism@2.3.0
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/rbs.grubyext" rbs rbs_extension
"${GRUBY_RUBY:-ruby}" scripts/check-upstream.rb "$tmp/rbs.grubyext" prism prism/prism
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" build -root "$tmp/app" -ext "$tmp/rbs.grubyext" -o "$tmp/test"
  PATH="$tmp" "$tmp/test" > "$tmp/result"
  grep -Fx "ok wasm32-wasi $mode rbs 4.4.1 parser" "$tmp/result"
  "$tmp/test" licenses -strict > "$tmp/notices"
  grep -q 'Native gem rbs 4.4.1' "$tmp/notices"
done
