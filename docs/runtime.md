# Runtime and host adapters

The embedded library includes RubyGems sources, JSON, YAML, Date, BigDecimal,
StringIO, StringScanner, Ripper, Pathname, zlib and selected encodings.
Supply vendored pure Ruby dependencies. Dynamic extensions, native threads,
guest sockets and subprocesses are unavailable. SQL pools are opt-in. IO.pipe uses
in-memory single-threaded streams. Timeout uses cooperative line tracing.
Use Go deadlines as an outer limit. The OpenSSL compatibility layer uses
Go crypto for SHA-family HMAC, HKDF, PBKDF2 and single-update AES-256-CTR, CBC or GCM. It does not
provide TLS, certificates, RSA or EC keys. This is experimental hosting
for trusted applications. Resource isolation for hostile inputs needs
additional controls outside the interpreter.

## Database and gem adapters

The [Sinatra example](https://github.com/syumai/go-ruby-examples/tree/main/sinatra/databases)
exercises the following interfaces over HTTP. Only bcrypt has a native WASI
build among these six gems. The adapters expose a subset of their Ruby APIs.

* Pass `ruby.Config{Databases: map[string]*sql.DB{"pg": postgresPool, "mysql2": mysqlPool}}`
  with database/sql pools opened by the caller. Omit either key to deny access.
  The caller owns the pools. Ruby connection arguments do not select servers,
  credentials or schemas. Give these capabilities only to trusted code with
  dedicated, least-privileged database roles. Any Ruby code in the VM can
  issue arbitrary SQL using the configured roles.
* PG.connect supports exec, exec_params, transactions and buffered results.
  Mysql2::Client supports query and positional statement execution. Connections
  stay pinned to their Ruby client and are discarded on close or VM release.
  Limits are eight open connections per VM, a ten-second timeout per operation,
  10,000 rows and 8 MiB of encoded row data per result. Use UTF-8 text and
  scalar parameters. Binary types, full driver-specific type conversion,
  streaming, COPY and Active Record adapter compatibility are outside this API.
* Nokogiri.HTML and Nokogiri.XML provide read-only snapshots with text,
  attributes, CSS queries for HTML and XPath queries for both. XML CSS supports
  simple descendant names. Nested queries reparse serialized markup. The parser
  uses Go HTML/XML libraries. It does not implement the mutable libxml2 DOM.
* NIO::Selector supports IO.pipe and StringIO readiness, polling and bounded
  waits in a single-threaded VM. With no timeout, a manually resumed
  nonblocking Fiber yields until readiness or wakeup. ByteBuffer and Monitor adapt nio4r 2.7.5
  sources under the [MIT license](../internal/compat/nio/LICENSE.md). No libev,
  cross-thread wakeups or TCP/UDP sockets are available.
* OpenSSL::Random.random_bytes, secure_compare, fixed_length_secure_compare,
  OpenSSL::KDF.hkdf and pbkdf2_hmac are supported alongside the digest, HMAC
  and AES APIs above. Network TLS belongs to the Go host.
* Standard builds load the upstream bcrypt gem and its compiled bcrypt_ext.
  The gem controls cost validation. Bound the work factor in your application
  before accepting untrusted hashes. Racc also uses its compiled C parser.

## Extension isolation

The standard interpreter and its bundled C gems run in Wasm linear memory.
Host services can access resources you grant. Explicit C SDK extensions
run as native code in the Go process. Adding a native CRuby gem package
switches the entire application to a native CRuby subprocess. Its Ruby
and C code can access the host filesystem, environment and network.
Both `link` and `load` require trusted applications and dependencies.
Build scripts also run on the host. Use OS isolation for untrusted workloads.
See the [extension guide](../ext) for the separate Wasm prelink workflow.
