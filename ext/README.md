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

Prepare [ruby-wasm](https://github.com/syumai/ruby-wasm) with `make wasm`
and set `GRUBY_SDK` to its absolute path (default `../ruby-wasm`).
This path uses CRuby's real headers and the gem's own extconf.rb.
It requires Python 3.12+, make and a host Ruby with YAML. Set
`GRUBY_BASERUBY` to the host Ruby executable if needed. Configuration and
build scripts run on the host, so use trusted sources.

```sh
gruby ext build -o password.grubyext bcrypt@3.1.22
gruby ext build -o codecs.grubyext msgpack@1.8.7 json@2.21.2
gruby build -ext password.grubyext -ext codecs.grubyext -o app main.rb
```

Local source archives work too, for example
`gruby ext build -o db.grubyext ./sqlite3-2.11.0.gem`. Passing a source archive directly to `-ext` recompiles it each time. A plain gem name
selects a version in the SDK's extensions.lock. For other versions, use
`name@version` to resolve a source digest from RubyGems. Local archives
are trusted directly and their digests are recorded. Use a checksummed
lockfile or reviewed source pins for reproducibility.

```sh
gruby ext build -lock Gemfile.lock -prelink -o gems.grubyext
gruby build -ext gems.grubyext -o app main.rb
./app
./app licenses -strict
```

The lockfile stays unchanged. Use `-pins extensions.lock` for missing source
checksums or explicitly select `-resolve` to look them up. The existing
`-output` option still produces a [custom interpreter](../docs/development.md).
Use the application gem installer for other Ruby dependencies.

Gem packages contain WASI archives, Ruby files and notices. They replace
matching default features and keep the remaining defaults. CRuby objects
share one Wasm memory, so gruby links the selected set together before
translation. The first link may take several minutes. Generated reactors
are cached in the SDK's `.wasmify/linked-gems` directory. It is safe to
remove the cache between builds. With `-prelink`, the generated reactor
travels with the package. A single prelinked gem package can be used
without the SDK, Python or a host Ruby. Go, sh, patch and shasum are still
needed to build the executable. Combining multiple gem packages requires
the SDK to link the new set. Ordinary C SDK packages can be mixed in.

See the [16-gem suite](../compat/gemext) for verified versions. Gem packages
support Wasm only. Direct requests for unrecognized recipes fail, and
the lockfile path selects supported recipes only. Native database clients,
OpenSSL, Nokogiri and nio4r still use the existing compatibility paths.

## Choosing a backend

Leave `GRUBYNATIVE` unset for Wasm. A standalone C source then uses
WASI SDK clang and wasm2go v0.9.1. Each interpreter gets separate linear
memory capped at 16 MiB and a 50 million step budget per call. Prebuilt
Wasm packages and CRuby gems always stay in Wasm.

For trusted C sources, `GRUBYNATIVE` accepts two values. As in
[gperl](https://github.com/goccy/go-perl/blob/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/gperl/install.go#L219-L250),
the application builder selects how the executable carries native code.

| GRUBYNATIVE | How the application uses a native package |
| --- | --- |
| `link` | Link the relocatable object into the executable with cgo. |
| `load` | Embed the shared library, extract it to a private temporary directory, load it once with purego and remove the file. Requires a dynamic loader and executable temporary filesystem. |

```sh
GRUBYNATIVE=link gruby ext build -o native.grubyext demo.c
gruby build -ext native.grubyext -o hello-linked main.rb
GRUBYNATIVE=load gruby build -ext native.grubyext -o hello-shared main.rb
```

The first command compiles the source once and packages both forms.
Only the selected form enters the executable. With no override the app
uses the package's original choice, including packages built with
`GRUBYNATIVE=load`. Rebuild older native packages once to switch modes.
Preparing a native package requires ld and, on Linux, objcopy.

Native packages target the build host on macOS or Linux and may depend
on system libraries. Use `CC` to select the compiler. **Only enable native
code you trust with the host process's privileges.** Both native modes
serialize calls per package and share C globals across sessions. A native
crash can terminate the process. Treat all sources, archives and prebuilt
directories as trusted build inputs. Prebuilt packages contain Go code.
Ruby can invoke any registered method, but cannot select a new library path.

## API and distribution

The header implements a subset of the Ruby C API. It supports top-level
modules with singleton methods and module functions of fixed arity 0–4.
Values are binary strings, signed 64-bit integers, booleans and nil.
C `long` is 32 bits on wasm32. Never retain pointers to arguments.
The wire format allows 64 KiB each for encoded input and output including
framing, and up to 128 methods per package. See [demo.c](../examples/ext/demo.c).
Use the gem workflow above for CRuby objects, GC and extconf.rb.
Arbitrary CRuby shared objects cannot be loaded with this SDK.

The package copies the source directory's `LICENSE`. Include all required
library notices in the package's `LICENSE` before building the app.
Run `./app licenses -strict` to inspect the included manifest and notices.
A missing license triggers review. The check cannot determine whether
the supplied text covers all third-party code.
