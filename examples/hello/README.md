# Hello Ruby

Run these commands in this directory with Go 1.27.5+.

## Install

```sh
go install github.com/syumai/go-ruby/cmd/gruby@latest
```

## Build

```sh
gruby build -o hello hello.rb
gruby test -c -o checks
```

## Run

```sh
./hello Ruby
./checks
```

For development, use `gruby run hello.rb Ruby` and `gruby test`.
The latter discovers [the Minitest case](test/greeting_test.rb).

Inspect the bundled licenses with the following commands.

```sh
./hello licenses -strict
./checks licenses -strict
```
