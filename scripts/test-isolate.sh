#!/bin/sh
set -eu
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
mkdir test
echo 'FIRST = true; at_exit { exit 7 }' >test/a_test.rb
echo 'raise if defined?(FIRST); puts $0; exit 9' >test/b_test.rb
echo 'puts :finished' >test/c_test.rb
"$gruby" test -isolate -c -o checks
mv test sources
code=0
./checks >results || code=$?
test "$code" = 7
test "$(cat results)" = "$(printf '/test/b_test.rb\nfinished')"
./checks licenses >/dev/null

echo 'minitest 5.25.5 391b6c6cb43a4802bfb7c93af1ebe2ac66a210293f4a3fb7db36f2fc7dc2c756' >gems.txt
mkdir test
for name in first second; do
  cat >test/${name}_test.rb <<'RUBY'
require "minitest/autorun"
raise if defined?(SameTest)
class SameTest < Minitest::Test
  def test_skip
    skip "fixture"
  end
end
RUBY
done
"$gruby" test -isolate >results
test "$(grep -c '0 failures, 0 errors, 1 skips' results)" = 2
