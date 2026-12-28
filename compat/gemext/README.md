# Native gem regression tests

[Gemfile.lock](Gemfile.lock) is a test fixture containing the 16 source
gem versions and checksums used in the Fizzy compatibility build. It selects
native components only. The application uses logger and tsort from
[gems.txt](gems.txt). Install the [native build prerequisites](../../ext)
and SQLite development headers.

## Build

```sh
gruby ext build -lock Gemfile.lock -o gems.grubyext
gruby test -c -ext gems.grubyext -o checks
GRUBYNATIVE=load gruby test -c -ext gems.grubyext -o checks-load
```

## Run

```sh
./checks
./checks-load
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

Set `GRUBY_TEST_CLIENTS=1` for [five additional gems](clients.lock).
Install the PostgreSQL and MySQL client development files, libxml2, libxslt,
OpenSSL and mini_portile2 first. The tests exercise client APIs locally
and do not require database servers.
