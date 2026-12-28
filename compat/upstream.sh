#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export GRUBY="$PWD/bin/gruby"
revision=a4d17958b74628ae69ec0aec36bef0d3bee019e1
src=bin/examples-src
if ! test -d "$src/.git"; then
    git init -q "$src"
fi
if ! git -C "$src" cat-file -e "$revision^{commit}" 2>/dev/null; then
    git -C "$src" fetch --depth=1 https://github.com/syumai/go-ruby-examples.git "$revision"
fi
work=$(mktemp -d "$PWD/bin/upstream.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
git -C "$src" archive -o "$work/source.tar" "$revision"
tar -xf "$work/source.tar" -C "$work"
mkdir -p bin/suites bin/suite-cache
ln -s "$PWD/bin/suite-cache" "$work/.cache"
mv "$work/results/README.md" "$work/baseline.md"
rm -f "$work"/results/*.txt
status=0
(
    cd "$work"
    make FLAGS= prepare &&
    python3 prepare.py &&
    python3 suites.py &&
    make FLAGS= bcrypt-release-spec >results/bcrypt-rspec.txt 2>&1 &&
    grep -Fx '39 examples, 0 failures' results/bcrypt-rspec.txt &&
    make FLAGS= nio-spec >results/nio-rspec.txt 2>&1 &&
    grep -Fx '62 examples, 0 failures' results/nio-rspec.txt
) || status=$?
cp -R "$work/results/." bin/suites/
test "$status" = 0
python3 compat/check.py "$work/baseline.md" "$work/results/README.md"
