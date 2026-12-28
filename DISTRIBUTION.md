# Redistribution of go-ruby and gruby

For a binary, Go module or application containing the translated VM, provide
LICENSE, LICENSE.wasmify, LICENSE.wasm2go, this file and the licenses/
directory with the release. The project, Wasmify and wasm2go use MIT terms.
Keep original notices in source distributions. The generated VM includes
the CRuby runtime, static libraries and embedded Ruby code.

* Read [the reactor notices](licenses/REACTOR.md). CRuby's BSD option
  requires the copyright, conditions and disclaimer with binaries.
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
