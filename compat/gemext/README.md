# C extension regression tests

Both suites execute Ruby in the Wasm interpreter. The native suite checks
`RUBY_PLATFORM` and method source locations so a bundled CRuby implementation
cannot accidentally satisfy an SDK test.

## Native link and load

Use the [SDK build prerequisites](../../ext) and work in [sdk](sdk).

```sh
cd sdk
gruby ext build -lock Gemfile.lock -o gems.grubyext
gruby test -c -ext gems.grubyext -o checks
GRUBYNATIVE=load gruby test -c -ext gems.grubyext -o checks-load
```

Run both applications.

```sh
./checks
./checks-load
./checks licenses -strict
./checks-load licenses -strict
```

From the repository root, `sh scripts/test-gem-extensions.sh` checks
all 13 [pinned SDK gems](sdk/Gemfile.lock) after `make gruby`. It removes
Ruby from the test process's PATH. The app build also uses a nonexistent
GRUBY_RUBY to catch any dependency on a build interpreter.

The [Rails C extension checklist](../../docs/rails-c-extensions.md) tracks
the subset relevant to Rails. Puma tests cover the upstream HTTP parser,
including a request split across two calls with an intervening GC.

The script uses Python 3 to [extract selected upstream tests](upstream/extract.py)
from checksum-verified gem archives. In each mode it runs 75 Test::Unit
cases from fast-stemmer, levenshtein and rdiscount and 16 Minitest cases
from murmurhash3. RDiscount marks its oversized input case as omitted
when the guest cannot allocate a string larger than 2 GiB.

## Wasm extensions

[Gemfile.lock](Gemfile.lock) pins 16 source gems from the Fizzy compatibility
build. The [tests](test/native_test.rb) check registered C features and
exercise their Ruby APIs. In this suite, those C extensions run inside
Wasm. Prepare [ruby-wasm](https://github.com/syumai/ruby-wasm) with
`make wasm`, set GRUBY_SDK to its absolute path and work in this directory.

```sh
gruby ext build -prelink -lock Gemfile.lock -o reactor.grubyext
gruby test -c -ext reactor.grubyext -o checks
./checks
./checks licenses -strict
```

[clients.lock](clients.lock) records five host-ABI gems outside the SDK
subset. They are not counted as passing native extension tests.

A prelinked Wasm package and an SDK package can share one application.
For example, from this directory, use the two packages prepared above.

```sh
cd sdk
GRUBYNATIVE=load gruby test -c -ext ../reactor.grubyext -ext gems.grubyext -o mixed
./mixed
```

The SDK's Ruby wrappers take precedence for names present in both packages.
The other Wasm extensions remain available.
