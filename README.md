# go-ruby

Embed CRuby 3.4.9 in Go or run it with gruby. The generated interpreter
is included in this repository. Building it requires Go 1.25 or newer.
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

Config accepts Args, Env (KEY=VALUE entries) and Stdin. The host environment
and filesystem are not mounted. The CLI reads the named source file on
the host. Ruby code runs with WASI semantics, 32-bit pointers and selected
built-in libraries including JSON. RubyGems, arbitrary local require paths,
native extensions, subprocesses and native threads are unavailable.

## Development

Run `make test`. The Makefile disables compiler optimization for the large
Asyncify-generated functions to shorten the first build. Set
`GOFLAGS_RUBY=` to use default compiler optimizations.

The companion [ruby-wasm](https://github.com/syumai/ruby-wasm) checkout
is needed only for regeneration. Place it next to this directory and run
`make generate`. This calls Wasmify's Go plugin with wasm2go's pure Go
backend and interrupt checks. `ruby.sha256` identifies the source reactor.
The design follows [go-perl](https://github.com/goccy/go-perl) and
[perl-wasm](https://github.com/goccy/perl-wasm).

See [CRuby 3.4.9](https://cache.ruby-lang.org/pub/ruby/3.4/ruby-3.4.9.tar.xz),
[licenses](licenses), [Wasmify](LICENSE.wasmify) and [wasm2go](LICENSE.wasm2go).
