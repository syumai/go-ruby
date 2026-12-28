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
The portable `-purego` profile rejects all add-on extensions.

## Choosing a backend

Set `GRUBYNATIVE` when compiling the C source. Prebuilt packages keep the
backend in their manifest. There is no automatic fallback to native code.

| GRUBYNATIVE | Build and execution |
| --- | --- |
| `wasm` (default) | WASI SDK clang, then wasm2go v0.9.1. Each interpreter gets separate linear memory, capped at 16 MiB, with a 50 million step budget per call. |
| `link` | Build a relocatable object and link it into the executable with cgo. Requires ld and, on Linux, objcopy. |
| `load` | Embed a shared library, extract it to a private temporary directory, load it once with purego and remove the file. Requires a dynamic loader and executable temporary filesystem. |

```sh
GRUBYNATIVE=link gruby ext build -o linked demo.c
GRUBYNATIVE=load gruby ext build -o shared demo.c
gruby build -ext linked -o hello-linked main.rb
gruby build -ext shared -o hello-shared main.rb
```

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
For gems that need CRuby's object model, GC, or extconf.rb, use the
[locked reactor build](../docs/development.md) for supported versions.
Arbitrary CRuby shared objects cannot be loaded with this SDK.

The package copies the source directory's `LICENSE`. Include all required
library notices in the package's `LICENSE` before building the app.
Run `./app licenses -strict` to inspect the included manifest and notices.
A missing license triggers review. The check cannot determine whether
the supplied text covers all third-party code.
