#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
export GRUBY="$PWD/bin/gruby"
revision=3b61651ff18ffec5ab5d7ed63efc82d4a9c94f1e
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
    python3 suites.py
) || status=$?
cp -R "$work/results/." bin/suites/
test "$status" = 0
python3 compat/check.py "$work/baseline.md" "$work/results/README.md"
