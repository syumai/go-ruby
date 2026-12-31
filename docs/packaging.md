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

If the application uses RubyGems discovery, install the same pins with
`gruby gem install -gem-home -dir app/vendor gems.txt`. This creates
`gems/` and `specifications/` under the destination, as with a lockfile.
Set `ENV["GEM_HOME"] = "/vendor"` before requiring RubyGems in the guest
and call `Gem.clear_paths` if RubyGems was already initialized.
Use `/vendor/gems/*/lib` for explicit load paths. Ruby scripts directly
under a gem's `bin/` or `exe/` with a Ruby shebang are included as data.
For example, with rake pinned, use `gem "rake"` and
`load Gem.bin_path("rake", "rake")` inside the VM.

Each non-comment line in gems.txt lists the gem name, version and lowercase
SHA-256 digest separated by spaces. Include transitive dependencies.
The installer retains engine classes in `app/`, common view formats, routes,
initializers, translations, migrations, root VERSION files and selected
web dashboard resources. It includes JavaScript modules under `app/assets/javascripts`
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
| `-snapshot` | `GRUBY_SNAPSHOT` | 0 | Use 1 for pristine CRuby or 2 for verified Rack 3.2.9 preloading |
| `-workers` | `GRUBY_WORKERS` | 1 | Persistent VMs to boot before listening |
| `-max-requests` | `GRUBY_MAX_REQUESTS` | 0 | Retire after this many calls per VM. Zero disables scheduled replacement |
| `-max-memory` | `GRUBY_MAX_MEMORY` | 0 | Linear memory bytes per VM. Zero uses 256 MiB. Maximum 1 GiB |
| `-max-inflight` | `GRUBY_MAX_INFLIGHT` | 0 | Limit requests per pool from upload to final write. Excess receives 503 |
| `-prewarm` | `GRUBY_PREWARM` | 0 | Use 1 to boot replacements immediately after retirement |
| `-stream` | `GRUBY_STREAM` | 0 | Use 1 to flush chunks synchronously, bypassing the 16 MiB buffered response limit |
| `-shutdown-timeout` | `GRUBY_SHUTDOWN_TIMEOUT` | 10 | Seconds to drain HTTP on interrupt or SIGTERM before closing connections |

Streaming holds a worker during writes. An exception after the first write
aborts the connection. After a streaming client disconnects, the next
write fails in Ruby and the VM has up to 250 ms to unwind through
body.close before interruption. Both modes buffer up to 8 MiB of input and accept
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

From a project containing `config.ru`, `config/application.rb` and verified
dependencies, inspect the input list before building. Supply a checksummed
`gems.txt` or use the supported frozen Gemfile.lock workflow below.

```sh
gruby rack build -rails -list config.ru
gruby rack build -rails -env RAILS_ENV=production -env SECRET_KEY_BASE -jobs 200 -o server config.ru
```

Run with a runtime `SECRET_KEY_BASE` in your environment.

```sh
./server
```

`gruby rack run -rails` uses the same file selection. The flag adds app
classes and templates, initializers, routes, locales, environment settings,
selected YAML configuration, schema, migrations and common static asset
formats. Precompile assets separately. The normal `lib/` tree is included.
Rails master keys, credential files under config, log, storage and existing
SQLite databases under db are excluded. Check the file list and contents,
especially `config/database.yml`, `config/storage.yml` and `lib/`, for
embedded secrets. Read secrets from explicitly passed environment variables.
Use a separately prepared `-root` tree for other layouts. These flags are
mutually exclusive.

### Rails runtime options

Choose the services your application uses. This example assumes an app
with Action Cable, Active Job, Active Storage and Mail already installed.
It selects the adapters after Rack initialization without editing the app.

```sh
gruby rack build -rails -env RAILS_ENV=production -env SECRET_KEY_BASE \
  -cable 1 -jobs 100 -env GRUBY_ACTIVE_JOB=wasi -env GRUBY_VARIANTS=1 \
  -o server config.ru
```

Set `SECRET_KEY_BASE` and `MAIL_RELAY_URL` on the host before starting.

```sh
mkdir -p data
./server -data-dir ./data -smtp MAIL_RELAY_URL
```

* **Action Cable** uses one persistent VM and the Rails async subscription
  adapter. Use a same-origin client with `actioncable-v1-json`. Rails routes,
  origin checks and connection callbacks still apply. Each socket buffers up
  to 128 frames. Text messages are limited to 64 KiB. Leave watch mode and
  request recycling off. Broadcasts stay within this process.
* **Active Job** uses one worker shared with HTTP. `-jobs 100` polls every
  100 ms. `GRUBY_ACTIVE_JOB=wasi` selects the adapter for subsequent jobs.
  For jobs queued during boot, require `wasi/active_job` and select
  `:wasi` in the Rails application before initialization. Without
  `-data-dir` jobs live in memory. With it, reserve a private directory for
  one server. The guest can access this directory, including serialized job
  arguments in `gruby-jobs.sqlite3`. A crash after execution can cause
  redelivery. Make jobs idempotent. Jobs that raise after Rails retries
  remain in the database with a failure class and count toward 1,024 slots.
* **Active Storage** supports `resize_to_limit`, `resize_to_fit`,
  `resize_to_fill` and `resize_and_pad`. Input can be PNG, JPEG, GIF
  or WebP. It uses the first frame and emits JPEG or PNG. Limits include
  8 MiB of input, 8,192 pixels per side and 16 megapixels. Other operations
  may require a separate image processor.
* **SMTP** is a runtime grant for trusted apps. `-smtp MAIL_RELAY_URL` routes
  Mail's SMTP deliveries through the host URL, overriding the gem's relay
  settings. The guest controls the message, sender and up to 100 recipients.
  Keep this variable out of `-env`. Use `smtps://user:password@host:465`
  for implicit TLS or `smtp://host:587` for STARTTLS. Credentials use
  AUTH PLAIN over TLS. Only numeric loopback addresses without credentials
  can use plaintext. Omit this flag to deny access to the relay.

See the [executable checks](../compat/rails/README.md) for coverage.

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
The sync step applies memfs.patch, memfs-cow.patch and memfs-fork.patch to
enable symbolic links, hard links and descriptor inheritance in the generated
WASI memory filesystem. A fork only inherits open files backed by the same
guest memory filesystem. Service files and host descriptors stay private.
Hard links share contents and metadata within one guest. The first write
detaches the inode from the immutable application image. Hard links to,
from or within the host-backed `/data` mount are denied.

`File#flock` uses the guest memory filesystem's advisory locks. Shared and
exclusive locks cover all names of the same inode. Closing the open file
releases its lock. Nonblocking requests return false on contention. Blocking
requests retry cooperatively. Host-backed files are unsupported.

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
user cache under `gruby/expanded-v1`. Locked archives use
`gruby/locked-v2` for selected files and guest-generated gemspecs,
keyed by runtime module checksum, archive name and content digest.
Local replacements without a pinned runtime and `GRUBY_NOCACHE=1`
bypass the locked archive cache. Keep this cache trusted. Its checksum
detects accidental corruption. The original archive is verified on every
run, including offline runs. Delete the derived directory to regenerate it.
Explicit `gem install` still produces a standalone directory.

## Frozen projects

Project commands prefer a sibling `gems.txt`. If it is absent, a Gemfile
and a Gemfile.lock with CHECKSUMS activate guest Bundler. Set
`GRUBY_BUNDLER_SHA256` to the verified SHA-256 of the .gem for BUNDLED WITH.
Both files are copied byte for byte. RubyGems metadata and
`bundler/setup` run inside the guest. The original project stays unchanged.

For older locks without CHECKSUMS, set `GRUBY_LOCK_PINS` to a separate
trusted file with one `name version sha256` line per RubyGems.org archive,
including the exact Bundler version. You can also provide the Bundler
digest through `GRUBY_BUNDLER_SHA256`. Keep the file outside the project
or give it a name other than `gems.txt`. Extra versions are ignored.
Missing or conflicting pins stop the build. Locks with CHECKSUMS always
use their embedded gem hashes. The guest sees the original lock bytes
in both cases. See [the offline test](../scripts/test-lock.sh).

```sh
gruby mod download
gruby run main.rb
gruby build -list main.rb
gruby build -o app main.rb
./app
```

For a new Ruby-platform bundle, put all candidates (including exactly one
Bundler version) in a separate pins file in the gems.txt format. The
guest resolves the supplied set locally. The host can fetch missing archives
from RubyGems.org unless GRUBY_OFFLINE=1. Redirect to a separate file
and review before replacing an existing lock.

```sh
gruby mod lock candidates.txt > proposed.lock
gruby mod lock -update rack candidates.txt > updated.lock
```

Automatic staging supports RubyGems.org, PATH entries under
`vendor/path/NAME` and Git commits from trusted local repositories.
For Git, set `GRUBY_GIT_SOURCES` to a JSON map of exact URLs to repository
paths. gruby reads the locked commit with git archive. The working tree
and network are unused. PATH and Git staging includes a top-level
gemspec, notices and lib. Use run or build directly for these sources.
The download command handles archive pins only. For pinned submodules under lib, add an explicit mapping for each parent URL followed by # and its gitlink path. Additional app files may require explicit staging with
`-root`. Supply C extensions separately.

For multiple registries, give each registry a separate GEM section
with a single remote. Set `GRUBY_GEM_REGISTRIES` to the space-separated
list of additional HTTPS base URLs, including trailing slashes.
For example, `GRUBY_GEM_REGISTRIES=https://packages.example.org/team/ gruby mod download`
can fetch locked archives from `https://packages.example.org/team/gems/`.
The host matches URLs exactly, rejects credentials and redirects for
these registries and separates their caches by SHA-256 of the base URL.
Bundler itself comes from RubyGems.org. These settings apply to locked
archives, including older locks with external pins. New candidate lists
continue to use RubyGems.org.

Set `GRUBY_GEM_PLATFORM=arm64-darwin`, for example, to select the Ruby
files from that locked variant alongside generic gems. The guest uses
the selected platform for RubyGems and Bundler resolution. Its
`RUBY_PLATFORM` remains `wasm32-wasi`. Host shared objects from the archive
are never loaded. Use a matching extension build where required.

`GRUBY_BUNDLE_WITH` and `GRUBY_BUNDLE_WITHOUT` set guest Bundler defaults
during staging. For example, `GRUBY_BUNDLE_WITHOUT=development:test gruby build main.rb`
excludes those groups from activation. The archive still contains the
staged gems. Explicit guest environment values take precedence.
Set `GRUBY_BUNDLE_PRUNE=1` to remove unselected registry gems and
their gemspecs after verification. This evaluates the Gemfile in a
guest at staging time and checks that frozen Bundler selects the same
versions again after pruning. Local and Git sources remain intact.
Use this for a fixed deployment configuration. Rebuild before enabling
groups that were removed. All downloads still need verified digests.

See the [Rails lock test](https://github.com/syumai/go-ruby-examples/tree/main/rails-url-shortener).
[The integration test](../scripts/test-lock.sh) exercises
the supported layouts.

## Preview files and package Linux executables

`gruby build -list script.rb` and `gruby rack build -list config.ru` print
guest file sizes and paths without producing an executable. The listing
includes project dependencies and excludes the Go runtime and native
objects. Review warnings about key files, executables and large files.
These filename checks cannot detect all secrets. An explicit -root
includes hidden files.

```sh
GOOS=linux GOARCH=arm64 gruby rack build -o server-linux config.ru
gruby oci -tag local-rack:demo -o image.tar server-linux
docker load -i image.tar
docker run --rm --pull=never -p 127.0.0.1:9292:9292 local-rack:demo
```

The archive contains a static Linux arm64 or amd64 executable and a tmp
directory. It runs as UID and GID 65532 with ADDR set to 0.0.0.0:9292.
The default image includes no shell, host libraries or CA bundle.
The Linux arm64 Rack example was verified with Docker on an arm64 host.

For a dynamically linked Linux executable, prepare a trusted flat directory
of regular files from the target system. Copy the ELF interpreter under its
basename and shared libraries under their SONAMEs. Dereference symlinks
while copying. Put accompanying notices in regular files directly under
`runtime/licenses/`.

```sh
gruby oci -runtime runtime -tag local-rack:native -o native.tar server-linux
docker load -i native.tar
```

The packager inspects ELF headers without running the executable. It checks
the interpreter under /lib or /lib64, direct and transitive DT_NEEDED entries
and required ELF version names. It includes every supplied library, including
those for dynamically loaded extensions. Supply those dependencies explicitly
and test the resulting image. Embedded modules, runtime file lookups and
individual symbol availability cannot be inferred from the executable alone.
The image stores the notices under /usr/share/licenses. The executable's
`licenses` command covers its own bundle, separate from these image files.
See the [offline Docker test](../scripts/test-oci-runtime.sh).

## Native runner cache

`gruby run -ext` and `gruby rack run -ext` cache binaries under
`gruby/runners` in the private user cache. The key covers the staged
application, Go files, generated adapters, extension objects, module
pins, target and selected compiler settings. Raw C or .gem arguments
still require preparing the extension before lookup. Prefer a prebuilt
extension directory. Keep this directory trusted and delete it after
changing system libraries or to remove old embedded application data.
Set GRUBY_NOCACHE=1 to bypass this executable cache.


## Rack preloading

For a project using `gems.txt` with Rack 3.2.9, try the following commands.

```sh
gruby rack build -snapshot 2 -workers 2 -o server config.ru
./server
```

The boot VM sees the embedded standard library and five
[hash-checked Rack files](../internal/rack_image.go). It loads RubyGems,
Rack and Rack::Builder before taking the image. No application code runs
in that VM. Each restore mounts the application, reseeds the default Ruby
PRNG and runs config.ru. File descriptors, application connections and
exit hooks created by config.ru belong to that worker.

This mode requires `/vendor/rack-3.2.9/lib` in the guest load path.
If an earlier load path such as `/lib` overrides one of the five
preloaded files, use `-snapshot 1` to preserve the application override.
Mode 2 rejects that collision, mismatched Rack sources, Bundler setup, RUBY*, GEM_* and
BUNDLE_* environment overrides and custom stdin. The boot VM has no
extension modules, data mounts or database grants. Each session opens
its own extensions and receives any configured grants and data mount.
The backing host directory, database pools and ordinary linked C globals
can still be shared. Use `load` for separate module globals.
Keep dependencies immutable for the lifetime
of the pool. Choose `-snapshot 1` for ordinary CRuby templates or
`-snapshot 0` to boot each interpreter independently.
