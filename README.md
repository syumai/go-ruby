# go-ruby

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
Go 1.26+ builds the interpreter without cgo, a Ruby installation or a Wasm runtime.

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

## RubyGems compatibility

[Compatibility CI](https://github.com/syumai/go-ruby/actions/workflows/compat.yml)
exercises 66 isolated library cases and 21 selected upstream suites.
The [baseline run](https://github.com/syumai/go-ruby/actions/runs/52319646358)
recorded 5,432 tests with 15 skips and no failures. These results cover
specific versions and APIs. See [coverage and regression checks](compat/README.md).

## Highlights

- **Pure Go**. Build with `CGO_ENABLED=0`. The standard library and static
  extensions such as SQLite3 and MessagePack travel with the executable.
- **Stateful sessions**. Keep local variables, loaded gems and application
  state between calls. Give independent workloads separate VMs.
- **Explicit host access**. Supply files, environment variables, storage
  and database pools through [Config](config.go). Cancel an evaluation
  using a Go context.
- **Rack on net/http**. Run a Rack application as a Go handler or build
  a standalone server. Try [Rails with Hotwire](https://github.com/syumai/go-ruby-examples/tree/main/rails).
- **Go-style tooling**. The [gruby command](cmd/gruby) runs scripts,
  downloads pinned gems and builds application and test binaries.
- **C extensions**. Use the [ruby-wasm SDK](docs/development.md) to compile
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
| `gruby build [-o out] script.rb` | Build a standalone executable |
| `gruby test [files or directories]` | Run tests, defaulting to `test/**/*_test.rb` |
| `gruby test -c [-o checks]` | Embed the test suite in an executable |
| `gruby rack run config.ru` | Serve a Rack app on 127.0.0.1:9292 |
| `gruby rack build -o server config.ru` | Build a standalone HTTP server |
| `gruby mod download [gems.txt]` | Populate and verify the gem cache |
| `gruby gem install -dir vendor gems.txt` | Install verified gem files |
| `gruby ext build` | Build supported C extensions with the SDK |
| `gruby licenses -strict` | Report notices and flag unresolved entries |

See [command usage](cmd/gruby/README.md), [packaging](docs/packaging.md)
and the [framework examples](https://github.com/syumai/go-ruby-examples).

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

- **Original go-ruby code** is available under [MIT](LICENSE), including
  the Go API, CLI and tests.
- **The interpreter** comes from [rubywasm2go](https://github.com/syumai/rubywasm2go),
  a translation of CRuby distributed under its [upstream terms](https://github.com/syumai/rubywasm2go/blob/main/LICENSE).
  This follows [go-perl](https://github.com/goccy/go-perl) and
  [perlwasm2go](https://github.com/goccy/perlwasm2go).
- **The bundled [standard library](internal/stdlib.zip)** is a repackaged
  subset of CRuby. This repository includes those Ruby sources in the ZIP.
  They retain their upstream terms.
- **CRuby 4.1.0** is distributed under a choice of the
  [Ruby License](LICENSE-RUBY) or [BSD-2-Clause](LICENSE-BSDL). This project
  uses the BSD option where available. Both files reproduce `COPYING` and
  `BSDL` from the [pinned CRuby release](https://cache.ruby-lang.org/pub/ruby/4.1/ruby-4.1.0.tar.xz).
  Individual files and bundled libraries can have separate terms. See
  [LEGAL](licenses/LEGAL) and [third-party notices](licenses/).

Run [`sh scripts/package.sh`](scripts/package.sh) from the repository root to include
the license texts and third-party notices alongside the runtime in one archive.

### Using go-ruby in your own project

- **Importing the module.** An import and a go.mod entry alone do not
  redistribute the runtime. If you vendor or copy the module, preserve
  the original copyright notices, conditions and disclaimers.
- **Shipping a binary.** A Go application, gruby command or standalone
  server embeds the interpreter and Ruby libraries. Include the BSD copyright,
  conditions and disclaimer in accompanying materials, along with the MIT
  and other applicable notices. Check [distribution requirements](DISTRIBUTION.md),
  including source availability for the MySQL driver when linked.
- **Your application.** The BSD terms allow commercial use and do not require
  your own source code to be released under the Ruby license. Review your
  gems and other dependencies separately.

Generate a notice file for the exact executable you ship. For a server
built with `gruby rack build`, run

```sh
./server licenses -strict > THIRD-PARTY-NOTICES.txt
```

For gruby itself, use `gruby licenses -strict`. Go embedders can read
[`ruby.DistributionFiles()`](notices.go) and add their application's notices.
See [notice export](docs/packaging.md#exporting-bundled-licenses) for custom builds.

This is a summary, not legal advice. The license texts govern.
