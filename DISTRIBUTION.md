# Redistribution of go-ruby and gruby

## go-ruby source

[LICENSE](LICENSE) is the MIT license for the original work by syumai in
`github.com/syumai/go-ruby`. It covers the public API, Rack adapter, gruby
CLI, original compatibility code, tests, documentation and build scripts.
Keep the copyright and permission notice with copies or substantial
portions of this work.

## Bundled and linked components

| Component | License and attribution |
| --- | --- |
| Generated bridge and runtime support | [Wasmify](LICENSE.wasmify) and [wasm2go](LICENSE.wasm2go) have separate MIT notices. |
| [rubywasm2go](https://github.com/syumai/rubywasm2go) | The pinned module's license statement and distribution guide are under [licenses/go/github.com/syumai](licenses/go/github.com/syumai). Its MIT support code currently shares the exact notice in [LICENSE](LICENSE). |
| CRuby 4.1.0 and [Ruby standard library subset](internal/stdlib.zip) | This build uses [BSD-2-Clause](LICENSE-BSDL) where available. [LICENSE-RUBY](LICENSE-RUBY) contains the alternative terms. Both texts come from the [CRuby source archive](https://cache.ruby-lang.org/pub/ruby/4.1/ruby-4.1.0.tar.xz). See [LEGAL](licenses/LEGAL) for individual files. |
| Adapted nio4r files | [MIT notice for nio4r](licenses/nio4r.md) |
| Native extensions and static libraries | [Reactor notes](licenses/REACTOR.md) and [component notices](licenses/) |
| Go runtime and dependencies | [Versioned notices](licenses/go/) |

## Shipping a binary

Run `sh scripts/package.sh` from a clean checkout to package the standard
CLI for the current host with these files. The archive is written to `bin/gruby_*.tar.gz`.

For a binary, Go module or application containing the translated VM, provide
the notices from the matching build. To ship them as separate files, include
`LICENSE`, `LICENSE-RUBY`, `LICENSE-BSDL`, `LICENSE.wasmify`, `LICENSE.wasm2go`,
`DISTRIBUTION.md`, `ruby.sha256` and the complete `licenses/` directory.
Alternatively, ship the reviewed output of `gruby licenses -strict` for the CLI
or `./server licenses -strict` for a server built by gruby. Keep any required
source links and separately distributed application notices with the release.

* Read [the reactor notices](licenses/REACTOR.md). CRuby's BSD option
  requires the copyright, conditions and disclaimer with binaries.
  See [LICENSE-BSDL](LICENSE-BSDL), [LICENSE-RUBY](LICENSE-RUBY) and
  [the file-specific notices](licenses/LEGAL).
  Use the LEGAL file to review components with other terms.
* licenses/go includes runtime and dependency notices for the standard
  gruby build. Check the actual build with `go version -m ./bin/gruby`
  or the corresponding application binary. Refresh notices when changing
  Go versions, dependencies, build tags or platform. Check nested and
  vendored code as well. Include applicable Apache-2.0 NOTICE content
  and identify modified Apache-licensed files.
* The nio4r 2.7.5 Ruby buffer, monitor and version files are adapted under
  MIT for guest memory streams. Keep licenses/nio4r.md. The built-in
  adapters for SQL, HTML/XML and cryptography use Go libraries. Loading
  real gems, distributing database drivers or bundling native libraries
  changes the dependency list.
* An application built with bundle.sh needs the notices from its own
  generated module. Rebuild older profiles without licenses/extensions.lock
  or missing native notices. Review any additional gems, services and files
  mounted at runtime. The gruby CLI now links the PostgreSQL
  and MySQL drivers even when no database access is granted. Keep the
  notices in licenses/go. For the unmodified MySQL driver, tell recipients
  where to obtain the [v1.11.0 source](https://github.com/go-sql-driver/mysql/tree/v1.11.0)
  and keep any covered modifications available under MPL-2.0.

These notes describe the checked profile. Review the precise release contents
and any source delivery obligations before shipping.

## Native gem applications

Use the generated application's own `licenses -strict` command. It records
the build Ruby, link mode, source gem versions, hashes and discovered
notices. Standard distribution notices can include components unused in a
native build. Check the actual CRuby installation and its standard library,
private archives, transitive dependencies and system libraries separately.
The launcher packages files from the build host. A successful scan cannot
verify their complete licensing or source distribution requirements.
