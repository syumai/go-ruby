# gruby extension SDK

The SDK follows [gperl's XS workflow](https://github.com/goccy/go-perl/tree/main/xs)
and the [gphp extension commands](https://github.com/syumai/go-php/tree/main/ext).
Build an extension once and reuse the directory with multiple applications.
Start with the [worked example](../examples/ext).

## Commands

```sh
gruby ext sdk ./sdk
gruby ext build -I ./include -o myext.grubyext myext.c libhelper.a
gruby build -ext myext.grubyext -o app main.rb
```

The first command exports the [header](sdk/include/ruby.h) and entry adapter
for inspection or editor integration. Compilation always uses the bundled
SDK. Use an identifier as the file stem. For `myext.c`, define
`void Init_myext(void)`, then use `require "myext"` in Ruby.
Additional header paths (`-I`) and static archives are optional. Compile
archives for the same target as the extension, using PIC for native builds.

Repeat `-ext` for additional packages. It works with `build`, `run`, `test`,
`test -c`, `rack build` and `rack run`. Put the extension options first
on run commands. Passing a C file directly recompiles it for that invocation.
Run and uncompiled test commands build a temporary executable.
Standalone builds omit extension package directories from the guest filesystem.

## Build CRuby gems from source

Use CRuby 4.1 with development headers, make, a C compiler, ld and
(on Linux) objcopy. A CRuby built with `./configure --disable-shared`
and `make install` supplies the static library used for linking. Set
`GRUBY_RUBY` to its absolute Ruby executable if needed. Use the same
CRuby build for packaging and application builds.

```sh
gruby ext build -o password.grubyext bcrypt@3.1.22
gruby ext build -o codecs.grubyext msgpack@1.8.7 json@2.21.2
gruby build -ext password.grubyext -ext codecs.grubyext -o app main.rb
GRUBYNATIVE=load gruby build -ext password.grubyext -ext codecs.grubyext -o shared main.rb
```

Or supply a source archive such as `sqlite3-2.11.0.gem`. Passing it
directly to `-ext` recompiles it each time. Build scripts run on the host.
Only use trusted inputs. The packager runs the gem's extconf.rb and make,
then collects a relocatable object, a shared library, Ruby files, gemspec
and notices. It expects a conventional mkmf build. Gems that use custom
build systems or additional generated runtime assets may need extra work.

```sh
gruby ext build -lock Gemfile.lock -o gems.grubyext
gruby build -ext gems.grubyext -o app main.rb
./app
./app licenses -strict
```

The lockfile stays unchanged. The [packager](../internal/gruby/native/package.rb)
selects known native gems from the GEM section. Provide source checksums,
use `-pins extensions.lock` or explicitly request `-resolve`. Platform-specific
binary checksums cannot verify source archives. Explicit `name@version`
inputs use RubyGems digests or [bundled pins](../internal/gruby/native/defaults.lock).
Local archives are trusted directly. Use gems.txt for other Ruby dependencies.

Install the headers and libraries required by the gem. SQLite3 and
Nokogiri use system libraries. Nokogiri also needs mini_portile2 in the
build Ruby. Put pg_config and mysql_config on PATH. Pass additional
extconf options with e.g. `GRUBY_BUILD_PG=--with-pg-config=/path/to/pg_config`.
See the [compatibility suite](../compat/gemext).

## Choosing a backend

As in [gperl](https://github.com/goccy/go-perl/blob/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/gperl/install.go#L219-L250),
select the mode when building the application. One package contains both
forms. Only the selected form enters the executable.

| GRUBYNATIVE | C SDK | Native CRuby gems |
| --- | --- | --- |
| `link` (default) | Link into the Go executable using cgo | Link into the embedded CRuby executable with ruby_init_ext |
| `load` | Load the embedded library with purego | Load packaged shared objects with CRuby require |

The C SDK uses the standard interpreter and the restricted interface below.
Native gem packages instead run **the entire app** in a native CRuby child
process. They cannot be mixed with C SDK adapters or Wasm packages. The
launcher extracts the interpreter, standard library, gems and application
into a private temporary directory. It needs an executable temporary
filesystem. System shared libraries must be present on the deployment host.
Build and run on the same OS and architecture. Native Rack uses the same
buffered Go HTTP transport. Use native database gems and host paths. The
guest-only `-db` and virtual `/data` mount do not apply.

Both modes give native code host privileges. For sandboxed CRuby gems,
explicitly use `gruby ext build -prelink -lock Gemfile.lock -o reactor.grubyext`
with GRUBYNATIVE unset and GRUBY_SDK set to a prepared
[ruby-wasm](https://github.com/syumai/ruby-wasm) checkout. This separate
workflow supports the SDK's WASI recipes and uses Python 3.12+, make
and host Ruby with YAML. Existing prelinked packages stay in Wasm.

## API and distribution

The header implements a subset of the Ruby C API. It supports top-level
modules with singleton methods and module functions of fixed arity 0–4.
Values are binary strings, signed 64-bit integers, booleans and nil.
Never retain pointers to arguments.
The wire format allows 64 KiB each for encoded input and output including
framing, and up to 128 methods per package. See [demo.c](../examples/ext/demo.c).
Use the gem workflow above for CRuby objects, GC and extconf.rb.
Arbitrary CRuby shared objects cannot be loaded with this SDK.

The package copies the source directory's `LICENSE`. Include all required
library notices in the package's `LICENSE` before building the app.
Run `./app licenses -strict` to inspect the included manifest and notices.
A missing license triggers review. The check cannot determine whether
the supplied text covers all third-party code.
