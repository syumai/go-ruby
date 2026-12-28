#!/bin/sh
set -eu
bash bench/native.sh
(cd ../ruby-wasm && shasum -a 256 -c ../go-ruby/ruby.sha256 && npm ci)
bash bench/build.sh
python3 bench/compare.py
