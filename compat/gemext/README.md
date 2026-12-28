# Native gem regression tests

[Gemfile.lock](Gemfile.lock) is a test fixture containing the 16 source
gem versions and checksums used in the Fizzy compatibility build. It selects
native components only. The application also needs the Ruby logger gem
listed in [gems.txt](gems.txt).

Prepare the [ruby-wasm SDK](https://github.com/syumai/ruby-wasm#build)
with `make wasm`, then export `GRUBY_SDK` as its absolute path.
Use Python 3.12+ and a host Ruby with YAML. Only build trusted gems.

## Build

```sh
gruby ext build -prelink -lock Gemfile.lock -o gems.grubyext
gruby test -c -ext gems.grubyext -o checks
```

## Run

```sh
./checks
./checks licenses -strict
```

The suite checks the actual registered C features in Ruby's loaded feature
list. It covers MessagePack round trips, SQLite queries, bcrypt passwords,
JSON encoding and parsing, Prism and RBS parsing, and extension initialization
for the debugger, Bootsnap and Puma. This does not test interactive debugging,
process management or the Puma network server.

From the go-ruby root, `sh scripts/test-gem-extensions.sh` runs the same
checks in a temporary directory after `make gruby`. Set `GRUBY_GEM_CACHE`
to a directory of previously downloaded name-version.gem archives to reuse them.
