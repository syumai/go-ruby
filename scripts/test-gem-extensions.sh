#!/bin/sh
# Execute from the module root after make gruby.
set -eu
gruby="$PWD/bin/gruby"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
suite="$PWD/compat/gemext/upstream"
case $(uname -s) in
  Darwin) cache="$HOME/Library/Caches" ;;
  *) cache="${XDG_CACHE_HOME:-$HOME/.cache}" ;;
esac
export GRUBY_GEM_CACHE="${GRUBY_GEM_CACHE:-$cache/gruby/gems}"
cd compat/gemext/sdk
unset GRUBYNATIVE
"$gruby" ext build -lock Gemfile.lock -o "$tmp/gems.grubyext"
python3 "$suite/extract.py" "$GRUBY_GEM_CACHE" "$tmp/upstream"
cp "$suite/main.rb" "$tmp/upstream/"
"$gruby" gem install -dir "$tmp/upstream/vendor" "$suite/gems.txt"
export GRUBY_RUBY="$tmp/missing-ruby"
for mode in link load; do
  GRUBYNATIVE=$mode "$gruby" test -c -ext "$tmp/gems.grubyext" -o "$tmp/checks"
  PATH="$tmp" "$tmp/checks" > "$tmp/results"
  cat "$tmp/results"
  awk -v mode="$mode" '/^    [a-z]/ {gsub(/[()]/,"",$2); print "ok wasm32-wasi",mode,$1,$2}' Gemfile.lock | LC_ALL=C sort > "$tmp/expected"
  grep "^ok " "$tmp/results" | LC_ALL=C sort > "$tmp/actual"
  diff -u "$tmp/expected" "$tmp/actual"
  "$tmp/checks" licenses -strict > "$tmp/notices"
  grep -q "GRUBYNATIVE=$mode" "$tmp/notices"
  grep -q 'Build Ruby ruby ' "$tmp/notices"
  grep -q 'Ruby architecture .' "$tmp/notices"
  grep -q 'Build compiler .' "$tmp/notices"
  if [ "$mode" = load ]; then
    grep -q '"Libraries":' "$tmp/notices"
  fi
  grep -q 'Native gem websocket-driver 0.9.2' "$tmp/notices"
  GRUBYNATIVE=$mode "$gruby" build -root "$tmp/upstream" -ext "$tmp/gems.grubyext" -o "$tmp/up-tests"
  for runner in test-unit minitest; do
    PATH="$tmp" "$tmp/up-tests" "$runner" > "$tmp/log" 2>&1 || { cat "$tmp/log"; exit 1; }
    case $runner in
      test-unit)
        expected='^75 tests, [0-9]+ assertions, 0 failures, 0 errors, 0 pendings, [01] omissions'
        if grep -q '1 omissions' "$tmp/log"; then
          grep -q 'Omission: .*test_that_oversized_input_raises_argument_error' "$tmp/log"
        fi
        ;;
      minitest) expected='^16 runs, 36 assertions, 0 failures, 0 errors, 0 skips' ;;
    esac
    grep -E "$expected" "$tmp/log" || { cat "$tmp/log"; exit 1; }
  done
done
