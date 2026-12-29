# Ruby C extensions

Run these commands from this directory with Go and gruby on PATH.
Install a C compiler and linker, plus objcopy on Linux. The C header is
part of gruby. Native extensions run with host privileges. The default
is `GRUBYNATIVE=link`. Prefix the application build with `GRUBYNATIVE=load`
to load the packaged shared library at runtime.

The demo also checks that `Demo.swap_ends!` mutates a Ruby string directly
inside Wasm, including a 128 KiB buffer. A shared copy retains its original
bytes and attempting to mutate a frozen string raises `FrozenError`.

The standalone tests in [both.rb](both.rb) use [flags.c](flags.c) to
mutate arrays and hashes, distinguish symbol and string keys, and keep a
TypedData counter alive across garbage collection. Run the same checks
in both modes by rebuilding `checks` with `GRUBYNATIVE=load`.

## Build

```sh
gruby ext build demo.c
gruby ext build flags.c
gruby build -ext demo.grubyext -o hello main.rb
gruby test -c -ext demo.grubyext -ext flags.grubyext -o checks main.rb both.rb
gruby rack build -ext demo.grubyext -o server rack/config.ru
```

The first two commands create reusable directories. Choose a fresh
directory with `-o` to build another version. The Rack build installs
the pinned gem from [rack/gems.txt](rack/gems.txt) automatically.

## Run

```sh
./hello                 # 42
./checks                # 42, then ok
./hello licenses -strict
./server -addr 127.0.0.1:9292
```

From a second terminal, `curl http://127.0.0.1:9292/` prints `42`.
The executables contain their extensions. No SDK or extension directory
is needed at runtime.

For a temporary executable use `gruby run -ext demo.grubyext main.rb`.
See the [SDK guide](../../ext) for native builds, static libraries and limits.
