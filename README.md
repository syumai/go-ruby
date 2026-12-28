# go-ruby

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![CI](https://github.com/syumai/go-ruby/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/syumai/go-ruby/actions/workflows/test.yml)
[![Ruby compatibility](https://github.com/syumai/go-ruby/actions/workflows/compat.yml/badge.svg?branch=main)](https://github.com/syumai/go-ruby/actions/workflows/compat.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/syumai/go-ruby.svg)](https://pkg.go.dev/github.com/syumai/go-ruby)

**Embed CRuby 4.1.0 in Go, or ship a Ruby program as a single executable.**

[ruby-wasm](https://github.com/syumai/ruby-wasm) compiles CRuby to WebAssembly.
[Wasmify](https://github.com/goccy/wasmify) and
[wasm2go](https://github.com/goccy/wasm2go) turn the interpreter into Go.
The generated interpreter ships as the pinned
[rubywasm2go](https://github.com/syumai/rubywasm2go) module. This repository
provides the Go API, bridge, embedded Ruby standard library and CLI.
Go 1.27.5+ builds the interpreter without cgo, a Ruby installation or a Wasm runtime.

```sh
go install github.com/syumai/go-ruby/cmd/gruby@latest
gruby run -e 'puts RUBY_DESCRIPTION'
```

The first build can take several minutes. For the Go API, add
`github.com/syumai/go-ruby` to your module and start a session.

```go
package main

import (
    "context"
    "fmt"
    "log"

    ruby "github.com/syumai/go-ruby"
)

func main() {
    ctx := context.Background()
    s, err := ruby.NewSession(ctx, ruby.Config{})
    if err != nil { log.Fatal(err) }
    defer s.Close(ctx)

    for _, code := range []string{"x = 40", "puts x; x + 2"} {
        r, err := s.Eval(ctx, code)
        if err != nil { log.Print(err); return }
        fmt.Print(r.Stdout, r.Stderr)
        if r.Exception != "" { log.Print(r.Exception); continue }
        if r.Exited { return }
        fmt.Println("=>", r.Value)
    }
}
```

## Ruby compatibility

[Compatibility CI](https://github.com/syumai/go-ruby/actions/workflows/compat.yml)
runs the [RubyGems and Bundler unit suites](compat/README.md#rubygems-and-bundler-upstream-tests)
with `make compat-tools`. These selected upstream files exercise the embedded
tools, including Gemfile evaluation, dependency resolution and lockfiles.

Separate jobs exercise 67 isolated library cases and 22 selected upstream
suites. The [baseline report](https://github.com/syumai/go-ruby-examples/blob/a4d17958b74628ae69ec0aec36bef0d3bee019e1/results/README.md)
records 5,583 tests with 18 skips or omissions and no failures. Additional RSpec
checks cover bcrypt and nio4r. See [coverage and regression checks](compat/README.md).

## Highlights

- **Pure Go**. Build with `CGO_ENABLED=0`. The standard library and static
  extensions for SQLite3, MessagePack, bcrypt and Racc travel with the executable.
- **Stateful sessions**. Keep local variables, loaded gems and application
  state between calls. Give independent workloads separate VMs.
- **Explicit host access**. Supply files, environment variables, storage
  and database pools through [Config](config.go). Cancel an evaluation
  using a Go context.
- **Rack on net/http**. Run a Rack application as a Go handler or build
  a standalone server. Try [Rails with Hotwire](https://github.com/syumai/go-ruby-examples/tree/main/rails).
- **Go-style tooling**. The [gruby command](cmd/gruby) runs scripts,
  downloads pinned gems and builds application and test binaries.
- **C extensions**. Build [reusable extensions](ext) with the bundled SDK.
  Use the [ruby-wasm SDK](docs/development.md) to compile
  supported locked gem versions into a custom interpreter.
- **Reproducible inputs**. Gem installation verifies SHA-256 digests.
  The interpreter fingerprint and bundled notices are available via `gruby licenses`.

## Calling Ruby from Go

Each session serializes calls and owns a VM. Eval returns the inspected
value, stdout and stderr for just that call. EvalFile takes a diagnostic
filename. Exec runs a script without inspecting its final expression.
Run creates a session for one script and combines its output with shutdown
output. Close runs at_exit hooks and releases memory. Check Result.Status,
Exception and Exited for guest outcomes. Traps and context interruption
return Go errors and invalidate the session. Use a context deadline for
long-running guest code. Provide bounded input and limit host resources
externally for untrusted workloads. Captured output buffers are unbounded.

Config accepts Args, Env (KEY=VALUE entries), Stdin, FS and LoadPaths.
The VM has a private writable in-memory filesystem. FS is a snapshot copied
at startup with symlinks skipped. Writes to this snapshot are discarded on shutdown.
Choose a small dedicated app directory and exclude credentials. No host
directory is mounted by default.

### Persistent storage

Set `ruby.Config{DataDir: "/path/to/store"}` or supply `-data-dir` to
give a trusted guest read and write access to one existing directory at
`/data`. The path must be unused in the application snapshot. Use a
dedicated directory outside the application tree and a single writer for
SQLite. Host files in the mount can be changed or deleted immediately.
Other guest paths remain private. The host filesystem root is rejected.

```sh
store=$(mktemp -d)
gruby -data-dir "$store" -e 'File.write("/data/message", "hello")'
gruby -data-dir "$store" -e 'puts File.read("/data/message")'
```

## Serving Rack applications

For embedding in Go, use [rack.New](rack/rack.go) with an fs.FS containing the
application, the Ruby sources of Rack 3 and its gems. Put their lib directories
on Config.LoadPaths. The [examples](https://github.com/syumai/go-ruby-examples)
include independent Rails, Rack, Roda and Sinatra applications and upstream tests.

The handler serializes requests in one persistent VM and shares application
state. Instantiate separate handlers for separate tenants. A canceled evaluation
invalidates the VM and the caller must replace the handler. The adapter buffers
request and response bodies (8 MiB and 16 MiB respectively), supports enumerable
response bodies and repeated headers, and does not support hijacking, WebSockets
or streaming. The response size check happens after enumeration.


See the [runtime limits](docs/runtime.md) for filesystem, socket, native
thread, database and extension support.

## The gruby command

The command layout and standalone build workflow follow
[goccy/go-perl](https://github.com/goccy/go-perl) and its
[gperl command](https://github.com/goccy/go-perl/tree/main/cmd/gperl).
The [Rack adapter](rack/) plays a similar role to go-perl’s PSGI adapter.

Install with `go install github.com/syumai/go-ruby/cmd/gruby@latest`.
You can run `gruby run -e 'puts 42'` from any directory.

### Build a standalone binary

From a checkout, try the [hello project](examples/hello).

```sh
cd examples/hello
gruby run hello.rb Ruby
gruby build -o hello hello.rb
./hello Ruby
gruby test
gruby test -c -o checks
./checks
```

| Command | Purpose |
| --- | --- |
| `gruby` | Start a REPL on a terminal or read piped input |
| `gruby run script.rb [args...]` | Stage a script, lib and pinned gems and run it |
| `gruby build [-purego \| -ext DIR ...] [-o out] script.rb` | Build a standalone executable |
| `gruby test [files or directories]` | Run tests, defaulting to `test/**/*_test.rb` |
| `gruby test -c [-purego \| -ext DIR ...] [-o checks]` | Embed the test suite in an executable |
| `gruby rack run config.ru` | Serve a Rack app on 127.0.0.1:9292 |
| `gruby rack build [-purego \| -ext DIR ...] -o server config.ru` | Build a standalone HTTP server |
| `gruby mod download [gems.txt]` | Populate and verify the gem cache |
| `gruby gem install -dir vendor gems.txt` | Install verified gem files |
| `gruby ext sdk DIR` | Export the bundled C header and entry adapter |
| `gruby ext build [-o DIR] file.c [library.a ...]` | Compile a reusable extension |
| `gruby ext build -sdk DIR` | Build supported gems in a ruby-wasm tree |
| `gruby licenses -strict` | Report notices and flag unresolved entries |

See [command usage](cmd/gruby/README.md), [packaging](docs/packaging.md)
and the [framework examples](https://github.com/syumai/go-ruby-examples).

### Add C extensions

From [examples/ext](examples/ext), set `WASI_SDK_PATH` to the WASI SDK root.

```sh
gruby ext build demo.c
gruby build -ext demo.grubyext -o hello main.rb
./hello
```

Repeat `-ext` for additional packages. The default build translates Wasm
to Go. For trusted C code only, set `GRUBYNATIVE=link` or `GRUBYNATIVE=load`
when compiling the extension. See the [SDK guide](ext) for the supported
Ruby C API subset, trust boundary and packaging requirements.

### Build native gems

With a prepared [ruby-wasm SDK](https://github.com/syumai/ruby-wasm),
build unmodified source gems into a reusable Wasm package.

```sh
export GRUBY_SDK="$PWD/../ruby-wasm"
gruby ext build -prelink -o gems.grubyext bcrypt@3.1.22 msgpack@1.8.7
gruby build -ext gems.grubyext -o app main.rb
```

Use `gruby ext build -lock Gemfile.lock -o gems.grubyext` to select
supported locked versions. Only run trusted gem build scripts.
See the [gem workflow](ext#build-cruby-gems-from-source) and
[compatibility tests](compat/gemext).

### Build without external C extensions

Use `-purego` to replace **all four external gem extensions** together.
The flag selects a [separate interpreter](https://github.com/syumai/rubywasm2go/tree/purego)
linked with an empty gem manifest. Both profiles build with `CGO_ENABLED=0`.
The first build downloads the additional Go modules.

```sh
gruby build -purego -o hello hello.rb
gruby rack build -purego -o server config.ru
gruby test -c -purego -o checks
```

| Gem | Backend in a purego executable |
| --- | --- |
| bcrypt | Go x/crypto/bcrypt, costs 4–14 |
| sqlite3 | modernc.org/sqlite, isolated in-memory databases only |
| msgpack | Go codec, JSON-compatible values with string keys |
| Racc | Upstream Ruby parser |

Inside Ruby, `GRUBY_PUREGO` is true and `GRUBY_NATIVE_GEMS` is empty.
Custom SDK runtimes and packaged shared libraries are rejected. There is
no native fallback for missing gem APIs. Run `./server licenses -strict`
to inspect the actual distribution.

CRuby and its standard extensions still run as Wasm translated to Go.
The Go adapters execute in the host process. The flag does not isolate
untrusted programs or revoke host capabilities. See [runtime limits](docs/runtime.md#purego-builds).

## Performance

See the [five benchmark configurations](bench/README.md) and
[measurements](bench/results/results.md). Run `make bench-compare` and
`make bench` to repeat them.

Median milliseconds on an Apple M2 Pro with CRuby 4.1.0. The Node column
uses WASI. The metered column uses the sandbox-workers adapter on Node.
The Go column uses the compiler flags from the project Makefile.

| Workload | Native | Node | Metered | Go |
| --- | ---: | ---: | ---: | ---: |
| Launch through first result | 8.0792 | 176.2264 | 185.3845 | 185.7823 |
| Warm evaluation of 6 * 7 | 0.1053 | 0.3163 | 0.3711 | 0.6945 |
| Compare 200 semantic versions | 0.3601 | 1.5275 | 2.0835 | 3.2074 |
| Sum 10,000 squares | 0.3969 | 2.0377 | 4.4487 | 4.1626 |

The harness verifies matching results across all five configurations.
Timings include pipe I/O and host scheduling. See the
[framework results](https://github.com/syumai/go-ruby-examples/blob/main/results/http.txt)
for warm Rack requests.

## Build an application-specific gruby

Use the [SDK instructions](docs/development.md#build-an-application-specific-gruby)
to build a separate gruby with C extensions pinned by a Gemfile.lock.

## Supply-chain verification

Check the [reactor digest](ruby.sha256) against your ruby-wasm build.
Each gem pin includes a version and SHA-256. Review the pins before
building. See [development and regeneration](docs/development.md).
The Wasm build follows [perl-wasm](https://github.com/goccy/perl-wasm).

## License

**go-ruby is licensed under the [MIT License](LICENSE).** This covers the
original Go API, Rack adapter, gruby CLI, tests and documentation.

The generated interpreter, [embedded Ruby standard library](internal/stdlib.zip)
and other third-party components retain their own licenses. For CRuby, this
build uses [BSD-2-Clause](LICENSE-BSDL) where available. The alternative
[Ruby License](LICENSE-RUBY) and [file-specific notices](licenses/LEGAL)
are included.

### Distributing an executable

Export the notices from the executable you ship. For example, after
`gruby rack build -o server config.ru`, run

```sh
./server licenses -strict > THIRD-PARTY-NOTICES.txt
```

For the CLI, use `gruby licenses -strict`. Go applications can read
[`ruby.DistributionFiles()`](notices.go). See the
[redistribution guide](DISTRIBUTION.md) for the component licenses,
packaging instructions and checks for application dependencies.
