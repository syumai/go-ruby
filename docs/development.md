# Development

Run `make compat` for isolated gem and standard library cases or
`make compat CASES="rack mail"` for a subset. Run `make compat-upstream`
for selected Rails, SQLite, Rack, Roda, Sinatra, Ruby and JRuby tests.
See [compatibility testing](../compat/README.md) for coverage, dependency
pins, CI artifacts and regression thresholds.

Run `make test`. The Makefile disables compiler optimization only for the largest
Asyncify-generated functions to shorten the first build. Set
`GOFLAGS_RUBY=` to use default compiler optimizations.

During `make sync`, [scripts/locals](../scripts/locals) rewrites very large
generated functions to store their numeric temporaries in fixed-size local
arrays. Each temporary has its own slot of the original type. This bounds
the work the Go compiler spends merging variable definitions across branches
when users run `go install` without special compiler flags. Regenerate these
files with the script instead of editing individual array indices.

The companion [ruby-wasm](https://github.com/syumai/ruby-wasm) checkout
is needed only for regeneration. Place it next to this directory and run
`make generate`. This calls Wasmify's Go plugin with wasm2go's pure Go
backend and interrupt checks. `ruby.sha256` identifies the source reactor.
The design follows [go-perl](https://github.com/goccy/go-perl) and
[perl-wasm](https://github.com/goccy/perl-wasm).

See [CRuby 4.1.0](https://cache.ruby-lang.org/pub/ruby/4.1/ruby-4.1.0.tar.xz),
[licenses](../licenses), [Wasmify](../LICENSE.wasmify) and [wasm2go](../LICENSE.wasm2go).

## Refresh the standard interpreter

The public Go API and CLI use the version of
[rubywasm2go](https://github.com/syumai/rubywasm2go) in go.mod. Normal
consumers only need Go. Maintainers can reproduce the module from the
matching ruby-wasm SDK with these commands from go-ruby.

```sh
make generate
python3 scripts/export-runtime.py bin/.runtime-export
(cd bin/.runtime-export && shasum -a 256 -c ruby_wasm2go.sha256)
```

Use a new output directory. The export rewrites package imports and
linkname targets and includes the source reactor digest, generated files
and notices. Compare against the manifest in rubywasm2go with
`(cd bin/.runtime-export && shasum -a 256 -c ../../../rubywasm2go/ruby_wasm2go.sha256)`
when checking an unchanged release.

For a new release, replace the files listed in the previous runtime manifest,
remove obsolete chunks, review the license texts and publish the generated
module first. Pin it here with `go get github.com/syumai/rubywasm2go@REVISION`.
Update the versioned LICENSE and DISTRIBUTION.md in licenses/go, run
`go mod tidy`, then `make test` and both compatibility targets before
publishing go-ruby. Keep the bridge and stdlib from the same build.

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
for WASI and generates Go sources. The helper builds a separate Go module. It uses a private generated
runtime within that module so downstream users inherit the locked extensions
without a second replace directive.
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

## Refresh the purego profile

After building the standard SDK with `make wasm`, run `make purego` there.
Run `sh scripts/export-purego.sh` here with a fresh `bin/.pure-export`
destination. Publish its contents on the rubywasm2go purego branch using
the same manifest replacement and verification steps as the standard build.
Update the pin with `go get -modfile=_purego/profile.mod github.com/syumai/rubywasm2go@REVISION`.
Remove superseded notices under `_purego/licenses/go`, then run
`python3 scripts/pure-notices.py` and `make test`. Review the Racc notices
when updating the Ruby parser. TestPureGoBuild checks the backend choices,
rejected native requires, SQLite restrictions and standalone licenses.
