# gruby

```sh
go install github.com/syumai/go-ruby/cmd/gruby@latest
gruby help
```

Use Go 1.27.5+ and put the Go binary directory on PATH. Keep the Go toolchain
available for building standalone executables.

## Run and build

`gruby run file.rb` and `gruby build file.rb` stage the entry file and the
lib directory beside it. A sibling gems.txt triggers verified installation
into an in-memory project filesystem. List the full dependency set, one
`name version sha256` per line. Warm the cache with `gruby mod download`.
Download verifies archive bytes without extracting them. For lockfiles
it accepts the same `-platform`, `-exclude` and `-bundler-sha256` options
as gem install. Set `GRUBY_OFFLINE=1` to require cached archives.

`gruby rack run` and `gruby rack build` default to config.ru and also include
a sibling app.rb. Use `-root` for additional files and custom layouts.
An explicit root includes the entire directory and requires you to stage
the gems and set load paths yourself. See [packaging](../../docs/packaging.md).

Use `gruby -max-memory 67108864 -e "puts 42"` to limit a direct
evaluation to 64 MiB of linear memory. Rack servers also accept
`-workers`, `-max-requests` and `-max-memory`. Each VM boots the app
separately. See [settings and defaults](../../docs/packaging.md#serve-a-rack-application).

## Test

`gruby test` stages lib and test from the current directory and runs
`*_test.rb` files under test in one interpreter. Pass project-relative
files or directories to select a subset. Include your test framework in
gems.txt. Minitest autorun hooks run on shutdown with a single worker.
A raised exception or a failing exit status fails the command.
Use `gruby test -isolate` to run each file in a fresh VM. All files run
in discovery order and the first failure status is returned. This option
cannot be combined with -c.

`gruby test -c` builds ruby.test. Use `-o` to choose the filename.
The binary carries the selected files, fixtures under test and dependencies.
Keep secrets out of directories that will be embedded.

## Interpreter and REPL

```sh
gruby -v
gruby -e 'puts (1..6).map { |n| n * 2 }.sum'
gruby script.rb arg1 arg2
echo 'p RUBY_ENGINE' | gruby
gruby -i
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

See [frozen projects](../../docs/packaging.md#frozen-projects) for guest
Bundler, local Git repositories, dependency updates, file listings,
the executable cache and OCI archives.
