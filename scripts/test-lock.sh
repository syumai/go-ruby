#!/bin/sh
# Build a new lock using guest Bundler and run the same unmodified lock in
# independent sessions and a standalone executable.
set -eu
gruby="$PWD/bin/gruby"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
export GRUBY_BUNDLER_SHA256=1f76de64e7c5b5260d5e144f3f709a4369286f9154af08b3199702639860bb3b
cat > candidates.txt <<PINS
rack 3.2.9 8235c1d08f0c461bedcff4413bbeba888173e5b09e1332ae951c98f0ee460dcc
bundler 4.0.9 $GRUBY_BUNDLER_SHA256
PINS
cat > Gemfile <<'RUBY'
source "https://rubygems.org/"
gem "rack", "~> 3.2", group: :web
RUBY
"$gruby" mod lock candidates.txt > Gemfile.lock
cp Gemfile.lock original
echo 'abort "excluded group active" if Gem.loaded_specs.key?("rack")' >excluded.rb
GRUBY_BUNDLE_WITHOUT=web "$gruby" run excluded.rb
GRUBY_BUNDLE_WITHOUT=web "$gruby" build -o excluded excluded.rb
./excluded
echo 'abort "missing staged gem" if Dir["/locked/gems/rack-*"].empty?' >>excluded.rb
GRUBY_BUNDLE_WITHOUT=web "$gruby" run excluded.rb
cat >pruned.rb <<'RUBY'
abort if Gem.loaded_specs.key?("rack")
abort unless Dir["/locked/{gems,specifications}/rack-*"].empty?
abort unless File.read("/Gemfile.lock").include?("rack (3.2.9)")
RUBY
GRUBY_BUNDLE_PRUNE=1 GRUBY_BUNDLE_WITHOUT=web "$gruby" build -o pruned pruned.rb
./pruned
echo "rack 3.2.7 93e13e1c24f93556671d85d2d79fa228c3485815c50d7e2f265b5330c6528fb7" >>candidates.txt
"$gruby" mod lock -update rack candidates.txt >updated
grep -q "rack (3.2.9) sha256=" updated
"$gruby" mod download
echo "require 'rack'; abort unless Rack.release=='3.2.9' && Bundler::VERSION=='4.0.9'" >main.rb
"$gruby" run main.rb
"$gruby" build -o app main.rb
./app
mkdir test
for name in a b; do
  echo "raise if defined?(SEEN); SEEN=true; at_exit {puts '$name'}" > test/${name}_test.rb
done
"$gruby" test -isolate >results
test "$(cat results)" = "$(printf 'a\nb')"
cmp Gemfile.lock original
sed '/^PLATFORMS$/,/^$/c\
PLATFORMS\
  arm64-darwin\

' original >Gemfile.lock
echo 'abort unless Bundler.local_platform.to_s == "arm64-darwin" && RUBY_PLATFORM == "wasm32-wasi"' >variant.rb
GRUBY_GEM_PLATFORM=arm64-darwin "$gruby" run variant.rb
cp original Gemfile.lock
sed '/^CHECKSUMS$/,/^$/d' original >Gemfile.lock
cp Gemfile.lock legacy
export GRUBY_LOCK_PINS="$work/candidates.txt"
"$gruby" mod download
"$gruby" run main.rb
cmp Gemfile.lock legacy
unset GRUBY_LOCK_PINS
cp original Gemfile.lock
mkdir -p vendor/path/local/lib
cat >vendor/path/local/local.gemspec <<'RUBY'
Gem::Specification.new do |s|
  s.name = 'local'
  s.version = '1.0.0'
  s.summary = 'local'
  s.authors = ['test']
end
RUBY
echo 'LOCAL=42' >vendor/path/local/lib/local.rb
echo 'gem "local", path: "vendor/path/local"' >>Gemfile
printf 'PATH\n  remote: vendor/path/local\n  specs:\n    local (1.0.0)\n\n' >Gemfile.lock
sed '/^DEPENDENCIES$/a\
  local!
/^CHECKSUMS$/a\
  local (1.0.0)
' original >>Gemfile.lock
echo "require 'local'; abort unless LOCAL==42" >>main.rb
"$gruby" run main.rb
repo="$work/vendor/path/local"
git init -q "$repo"
git -C "$repo" add lib local.gemspec
git -C "$repo" -c user.name=fixture -c user.email=fixture@example.invalid commit -qm fixture
rev=$(git -C "$repo" rev-parse HEAD)
echo 'raise "used the working tree"' >"$repo/lib/local.rb"
url=https://example.invalid/local.git
export GRUBY_GIT_SOURCES="{\"$url\":\"$repo\"}"
sed "s|path: \"vendor/path/local\"|git: \"$url\"|" Gemfile >new
mv new Gemfile
{ printf 'GIT\n  remote: %s\n  revision: %s\n' "$url" "$rev"; tail -n +3 Gemfile.lock; } >new
mv new Gemfile.lock
"$gruby" run main.rb
