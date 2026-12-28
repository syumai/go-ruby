# Redistribution of go-ruby and gruby

Run `sh scripts/package.sh` from a clean checkout to package the standard CLI for the current host
with these files. The archive is written to `bin/gruby_*.tar.gz`.

For a binary, Go module or application containing the translated VM, provide
the notices from the matching build. To ship them as separate files, include
`LICENSE`, `LICENSE-RUBY`, `LICENSE-BSDL`, `LICENSE.wasmify`, `LICENSE.wasm2go`,
`DISTRIBUTION.md`, `ruby.sha256` and the complete `licenses/` directory.
Alternatively, ship the reviewed output of `gruby licenses -strict` for the CLI
or `./server licenses -strict` for a server built by gruby. Keep any required
source links and separately distributed application notices with the release.

The original project code, Wasmify and wasm2go use MIT terms.
The standard build imports [rubywasm2go](https://github.com/syumai/rubywasm2go).
Its license statement and distribution guide are in the matching version
under licenses/go. Its LICENSE-MIT is this project's LICENSE. The two
CRuby texts and component notices are shared between the modules.
Keep original notices in source distributions. The generated VM includes
the CRuby runtime, static libraries and embedded Ruby code.
This build uses the BSD-2-Clause option for CRuby where available.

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
