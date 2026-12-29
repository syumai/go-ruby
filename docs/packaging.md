# Packaging applications

## Build a standalone binary

The builder generates a Go launcher and compiles it with the application embedded.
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

## Serve a Rack application

```sh
gruby serve -root ./app -I '/vendor/*/lib' -env RACK_ENV=production /config.ru
```

The guest root must include Rack 3, the application and its gems. Quote guest globs
so the host shell leaves them intact. The default address is 127.0.0.1:9292.
Use `-addr 127.0.0.1:0` to pick a free port. The first stdout line gives
the bound address. Use Ctrl-C to stop.

Set worker defaults at build time or pass them to `gruby rack run`,
`gruby serve` or the resulting server. Command-line arguments take
precedence over environment variables, then build defaults.

| Flag | Environment | Default | Effect |
| --- | --- | --- | --- |
| `-workers` | `GRUBY_WORKERS` | 1 | Persistent VMs to boot before listening |
| `-max-requests` | `GRUBY_MAX_REQUESTS` | 0 | Retire after this many calls per VM. Zero disables scheduled replacement |
| `-max-memory` | `GRUBY_MAX_MEMORY` | 0 | Linear memory bytes per VM. Zero uses the 256 MiB reactor ceiling |
| `-max-inflight` | `GRUBY_MAX_INFLIGHT` | 0 | Limit requests per pool from upload to final write. Excess receives 503 |
| `-prewarm` | `GRUBY_PREWARM` | 0 | Use 1 to boot replacements immediately after retirement |
| `-stream` | `GRUBY_STREAM` | 0 | Use 1 to flush chunks synchronously, bypassing the 16 MiB buffered response limit |
| `-shutdown-timeout` | `GRUBY_SHUTDOWN_TIMEOUT` | 10 | Seconds to drain HTTP on interrupt or SIGTERM before closing connections |

Streaming holds a worker during writes. An exception after the first write
aborts the connection. Both modes buffer up to 8 MiB of input and accept
up to 1 MiB of serialized response headers. Native code may take longer to return.

For development, `gruby serve -watch 1s -root app config.ru` hashes regular
files periodically and boots a replacement pool on changes. A failed boot
keeps the existing pool. Allow memory for both generations during reload.

Each worker reruns config.ru. Make startup safe to repeat, keep shared
state outside Ruby and allow time for a cold start on the next request
after retirement. The memory ceiling excludes host allocations.
For Go callers, keep the source filesystem available for replacement VMs.

Repeat `-env NAME=value` to set guest variables or `-env NAME` to copy a
specific host variable when set. Use `-data-dir` for writable storage.
For trusted code only, `-db pg=PG_DSN` and `-db mysql2=MYSQL_DSN` grant
SQL access using connection strings from the named host variables.

## Rails and native gems

The [Rails example](https://github.com/syumai/go-ruby-examples/tree/main/rails)
uses Rails 8.1.4.1, Action View, encrypted cookies and Active Record.
SQLite3 and MessagePack are compiled into the guest. The database lives
in the session's filesystem by default. Use the example's `-data-dir` option
to keep the SQLite database across restarts.

For trusted native SDK extensions, use the [link and load workflow](../ext).
To customize the Wasm interpreter, build extensions in a prepared
[ruby-wasm checkout](https://github.com/syumai/ruby-wasm) with
`bin/gruby ext build -sdk ../ruby-wasm`. This runs trusted gem build
scripts against the target Ruby configuration. Update extensions.lock in
the SDK to change the input set. Run `make relink` in ruby-wasm, then
follow the [runtime refresh steps](development.md#refresh-the-standard-interpreter).
For a single application, use the [isolated build](development.md#build-an-application-specific-gruby).
The sync step applies memfs.patch and memfs-cow.patch to
enable guest symbolic links in the generated WASI filesystem.

## Exporting bundled licenses

```sh
gruby licenses -strict > runtime-notices.txt
gruby licenses -root ./app > app-notices.txt
gruby licenses -binary ./server -root ./app > THIRD-PARTY-NOTICES.txt
```

Run the gruby built for the same application profile. The report includes
the go-ruby MIT license first, followed by runtime and dependency notices,
including the reactor hash, static extension manifest and Go module
versions. Library callers can walk `ruby.DistributionFiles()` as an fs.FS.
Use `-root` for an unpacked application. The scanner reads notice files,
checks the root and common vendor and gems layouts, and never evaluates
gemspecs. It cannot infer arbitrary dependencies from Gemfile.lock alone.

Like go-php, `-binary` reads Go build metadata without running the target.
Additional Go modules use the local module cache (override with `-modcache`).
Runtime texts always come from the invoking gruby. A different executable
requires manual verification, as do local replacements and missing notices.
`-strict` prints the report and exits nonzero for unresolved items.
Check [distribution requirements](../DISTRIBUTION.md) separately.

Project commands cache selected Ruby files from gems.txt in the private
user cache under `gruby/expanded-v1`. Keep this cache trusted. Its checksum
detects accidental corruption. The original archive is verified on every
run, including offline runs. Delete the derived directory to regenerate it.
Explicit `gem install` still produces a standalone directory.
