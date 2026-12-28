# go-ruby

**[Distribution and third-party licenses](DISTRIBUTION.md)**

Include runtime and dependency notices when shipping gruby or embedding the VM. The project’s [MIT license](LICENSE) covers its original code.

Embed CRuby 4.1.0 in Go or run it with gruby. The generated interpreter
is included in this repository. Building it requires Go 1.26 or newer.
The executable runs without cgo, an installed Ruby, or an external Wasm
runtime.

## gruby

```sh
make gruby
bin/gruby -v
bin/gruby -e 'puts (1..6).map { |n| n * 2 }.sum'
bin/gruby script.rb arg1 arg2
echo 'p RUBY_ENGINE' | bin/gruby
bin/gruby -i
```

A terminal with no arguments opens the REPL. Use `:q`, `:quit`, Ctrl-D or
Ruby's `exit` to leave it. The line reader recognizes common incomplete
expressions such as a missing `end`. It uses the session's top-level binding
and prints inspected results. A raised Ruby exception leaves the REPL live.

```text
gruby> x = 6
=> 6
gruby> x * 7
=> 42
```

## Embed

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

## Persistent storage

Set `ruby.Config{DataDir: "/path/to/store"}` or supply `-data-dir` to
give a trusted guest read and write access to one existing directory at
`/data`. The path must be unused in the application snapshot. Use a
dedicated directory outside the application tree and a single writer for
SQLite. Host files in the mount can be changed or deleted immediately.
Other guest paths remain private. The host filesystem root is rejected.

```sh
store=$(mktemp -d)
bin/gruby -data-dir "$store" -e 'File.write("/data/message", "hello")'
bin/gruby -data-dir "$store" -e 'puts File.read("/data/message")'
```

## Hosting applications

Use `bin/gruby -root ./app -I /lib -e 'load "/main.rb"'` to run a multi-file
program.

### Build a standalone binary

Use Go 1.26+ and a gruby installed with `go install github.com/syumai/go-ruby/cmd/gruby@latest`
or `make gruby` and a copy of bin/gruby on PATH. Like gperl, the builder
generates a Go launcher and compiles it with the application embedded.
It uses the matching go-ruby source module. Keep the module cache or
development checkout available during builds. Set `GRUBY_SOURCE` to an
absolute module directory if you moved it. Custom reactors require their
corresponding generated module.

Stage only files you intend to share. The entire root becomes part of the
executable, including hidden files. Keep credentials and output files outside
it. For a directory containing config.ru and a separate [pins file](https://github.com/syumai/go-ruby-examples/blob/main/rack/gems.txt),

```sh
mkdir -p app
cp config.ru app/
gruby gem install -dir app/vendor gems.txt
gruby rack build -root app -I '/vendor/*/lib' -o server config.ru
./server -addr 127.0.0.1:9292
```

Each non-comment line in gems.txt lists the gem name, version and lowercase
SHA-256 digest separated by spaces. Include transitive dependencies.
The installer includes JavaScript modules under `app/assets/javascripts`
so a build can stage selected files for local browser use. The
[Rails example](https://github.com/syumai/go-ruby-examples/tree/main/rails)
uses this for Turbo and Stimulus. The installer populates a new directory from RubyGems.org and checks
each download or cache hit. `GRUBY_GEM_CACHE` overrides the default
gruby/gems directory in the OS user cache. Use `GRUBY_OFFLINE=1`
and `GOPROXY=off` after warming both caches.

For a [checksummed lockfile](https://github.com/syumai/go-ruby-examples/blob/main/rails-url-shortener/Makefile),
supply `-bundler-sha256` and optionally `-platform` and `-exclude`.
gruby installs Ruby source and data from the selected archives and creates
a RubyGems repository. Native shared libraries are skipped. Build a matching
interpreter for required static extensions first. This installer does not
resolve arbitrary Gemfiles, Git or path dependencies.

Use `gruby build -root app -o example main.rb` for a command-line program.
Both binary types read their embedded files in memory and support a
`licenses` subcommand. No external Ruby or gruby is needed at runtime.
A built server accepts the serve flags below except -root. ADDR and DATA_DIR
supply runtime defaults. Use `-env NAME` to pass a host variable at launch.
Literal `-env NAME=value` build options are visible in the binary.

### Serve a Rack application

```sh
gruby serve -root ./app -I '/vendor/*/lib' -env RACK_ENV=production /config.ru
```

Install the command by copying `bin/gruby` to a directory on PATH. The guest
root must include Rack 3, the application and its gems. Quote guest globs
so the host shell leaves them intact. The default address is 127.0.0.1:9292.
Use `-addr 127.0.0.1:0` to pick a free port. The first stdout line gives
the bound address. Use Ctrl-C to stop.

Repeat `-env NAME=value` to set guest variables or `-env NAME` to copy a
specific host variable when set. Use `-data-dir` for writable storage.
For trusted code only, `-db pg=PG_DSN` and `-db mysql2=MYSQL_DSN` grant
SQL access using connection strings from the named host variables.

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

The embedded library includes RubyGems sources, JSON, YAML, Date, BigDecimal,
StringIO, StringScanner, Ripper, Pathname, zlib and selected encodings.
Supply vendored pure Ruby dependencies. Dynamic extensions, native threads,
guest sockets and subprocesses are unavailable. SQL pools are opt-in. IO.pipe uses
in-memory single-threaded streams. Timeout uses cooperative line tracing.
Use Go deadlines as an outer limit. The OpenSSL compatibility layer uses
Go crypto for SHA-family HMAC, HKDF, PBKDF2 and single-update AES-256-CTR, CBC or GCM. It does not
provide TLS, certificates, RSA or EC keys. This is experimental hosting
for trusted applications. Resource isolation for hostile inputs needs
additional controls outside the interpreter.

## Rails and native gems

The [Rails example](https://github.com/syumai/go-ruby-examples/tree/main/rails)
uses Rails 8.1.4.1, Action View, encrypted cookies and Active Record.
SQLite3 and MessagePack are compiled into the guest. The database lives
in the session's filesystem by default. Use the example's `-data-dir` option
to keep the SQLite database across restarts.

Following gperl's SDK approach, build extensions in a prepared
[ruby-wasm checkout](https://github.com/syumai/ruby-wasm) with
`bin/gruby ext build -sdk ../ruby-wasm`. This runs trusted gem build
scripts against the target Ruby configuration. Update extensions.lock in
the SDK to change the input set. Run `make relink` in ruby-wasm, then
`make generate` and `make gruby` here to embed the new reactor.
The sync step applies memfs.patch to
enable guest symbolic links in the generated WASI filesystem.

## Performance

See the [five benchmark configurations](bench/README.md) and
[measurements](bench/results/results.md). Run `make bench-compare` and
`make bench` to repeat them.

Median milliseconds on an Apple M2 Pro with CRuby 4.1.0. The Node column
uses WASI. The metered column uses the sandbox-workers adapter on Node.
The Go column uses the default gruby compiler flags.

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

## Development

Run `make compat` for isolated gem and standard library cases or
`make compat CASES="rack mail"` for a subset. Run `make compat-upstream`
for selected Rails, SQLite, Rack, Roda, Sinatra, Ruby and JRuby tests.
See [compatibility testing](compat/README.md) for coverage, dependency
pins, CI artifacts and regression thresholds.

Run `make test`. The Makefile disables compiler optimization only for the largest
Asyncify-generated functions to shorten the first build. Set
`GOFLAGS_RUBY=` to use default compiler optimizations.

The companion [ruby-wasm](https://github.com/syumai/ruby-wasm) checkout
is needed only for regeneration. Place it next to this directory and run
`make generate`. This calls Wasmify's Go plugin with wasm2go's pure Go
backend and interrupt checks. `ruby.sha256` identifies the source reactor.
The design follows [go-perl](https://github.com/goccy/go-perl) and
[perl-wasm](https://github.com/goccy/perl-wasm).

See [CRuby 4.1.0](https://cache.ruby-lang.org/pub/ruby/4.1/ruby-4.1.0.tar.xz),
[licenses](licenses), [Wasmify](LICENSE.wasmify) and [wasm2go](LICENSE.wasm2go).

## Build an application-specific gruby

Prepare the sibling ruby-wasm SDK with `make -C ../ruby-wasm wasm`. For a
trusted application with a checksummed Gemfile.lock, run from go-ruby:

```sh
make gruby
bin/gruby ext build -sdk ../ruby-wasm -lock /path/to/Gemfile.lock -output /tmp/ruby-app
bash bundle.sh /tmp/ruby-app/current
/tmp/ruby-app/current/go-ruby/bin/gruby -e 'p GRUBY_NATIVE_GEMS'
```

The SDK executes host-side extconf.rb scripts, builds supported C extensions
for WASI and generates Go sources. The helper builds a separate Go module.
Use a Go module replace directive pointing at that directory to embed the
same VM. Supply the application's Ruby files and Bundler repository separately.
See the ruby-wasm README for recipe coverage and required checksums.

### Older lockfiles and platform packages

For a Gemfile.lock without CHECKSUMS, or with checksums only for binary
packages, create a separate list of source pins. Run the following from
go-ruby, using a dedicated output directory.

```sh
bin/gruby ext build -lock /path/to/Gemfile.lock -output /tmp/ruby-app -plan -resolve
cat /tmp/ruby-app/extensions.lock
# After reviewing the source versions and SHA-256 digests
bin/gruby ext build -lock /path/to/Gemfile.lock -output /tmp/ruby-app -pins /tmp/ruby-app/extensions.lock
bash bundle.sh /tmp/ruby-app/current
```

The planning step does not run gem build scripts. It queries RubyGems.org for
missing source hashes when explicitly given `-resolve`. Commit reviewed pins
alongside the project to reuse them without a metadata lookup. Builds verify
downloaded archives against these pins and reject conflicts with the lockfile.
Use `-wasm-only` to test a reactor before generating the Go module. The next
full build must omit this flag before running bundle.sh.

## Database and gem adapters

The [Sinatra example](https://github.com/syumai/go-ruby-examples/tree/main/sinatra/databases)
exercises the following interfaces over HTTP. Only bcrypt has a native WASI
build among these six gems. The adapters expose a subset of their Ruby APIs.

* Pass `ruby.Config{Databases: map[string]*sql.DB{"pg": postgresPool, "mysql2": mysqlPool}}`
  with database/sql pools opened by the caller. Omit either key to deny access.
  The caller owns the pools. Ruby connection arguments do not select servers,
  credentials or schemas. Give these capabilities only to trusted code with
  dedicated, least-privileged database roles. Any Ruby code in the VM can
  issue arbitrary SQL using the configured roles.
* PG.connect supports exec, exec_params, transactions and buffered results.
  Mysql2::Client supports query and positional statement execution. Connections
  stay pinned to their Ruby client and are discarded on close or VM release.
  Limits are eight open connections per VM, a ten-second timeout per operation,
  10,000 rows and 8 MiB of encoded row data per result. Use UTF-8 text and
  scalar parameters. Binary types, full driver-specific type conversion,
  streaming, COPY and Active Record adapter compatibility are outside this API.
* Nokogiri.HTML and Nokogiri.XML provide read-only snapshots with text,
  attributes, CSS queries for HTML and XPath queries for both. XML CSS supports
  simple descendant names. Nested queries reparse serialized markup. The parser
  uses Go HTML/XML libraries. It does not implement the mutable libxml2 DOM.
* NIO::Selector supports IO.pipe and StringIO readiness, polling and bounded
  waits in a single-threaded VM. ByteBuffer and Monitor adapt nio4r 2.7.5
  sources under the [MIT license](internal/compat/nio/LICENSE.md). No libev,
  cross-thread wakeups or TCP/UDP sockets are available.
* OpenSSL::Random.random_bytes, secure_compare, fixed_length_secure_compare,
  OpenSSL::KDF.hkdf and pbkdf2_hmac are supported alongside the digest, HMAC
  and AES APIs above. Network TLS belongs to the Go host.
* Standard builds provide BCrypt::Password.create and password verification via
  Go bcrypt with costs 4 through 14. A bundle built with the bcrypt recipe uses
  the locked gem's Ruby files and its compiled bcrypt_ext instead.

## Exporting bundled licenses

```sh
bin/gruby licenses -strict > runtime-notices.txt
bin/gruby licenses -root ./app > app-notices.txt
bin/gruby licenses -binary ./server -root ./app > THIRD-PARTY-NOTICES.txt
```

Run the gruby built for the same application profile. The report includes
the reactor hash, static extension manifest, embedded notices and Go module
versions. Library callers can walk `ruby.DistributionFiles()` as an fs.FS.
Use `-root` for an unpacked application. The scanner reads notice files,
checks the root and common vendor and gems layouts, and never evaluates
gemspecs. It cannot infer arbitrary dependencies from Gemfile.lock alone.

Like go-php, `-binary` reads Go build metadata without running the target.
Additional Go modules use the local module cache (override with `-modcache`).
Runtime texts always come from the invoking gruby. A different executable
requires manual verification, as do local replacements and missing notices.
`-strict` prints the report and exits nonzero for unresolved items.
Check [distribution requirements](DISTRIBUTION.md) separately.
