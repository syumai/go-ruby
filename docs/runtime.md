# Runtime and host adapters

The embedded library includes RubyGems sources, JSON, YAML, Date, BigDecimal,
StringIO, StringScanner, Ripper, Pathname, zlib and selected encodings.
Supply vendored pure Ruby dependencies. Dynamic extensions, native threads,
external network sockets and host subprocesses are unavailable by default. SQL pools
are opt-in. IO.pipe uses single-threaded streams in the guest filesystem.
Both ends report 4,096 bytes for `pathconf(Etc::PC_PIPE_BUF)`. When the
nonblocking buffer has insufficient space, a write at or below
that limit returns `:wait_writable` with
`exception: false` or raises `IO::WaitWritable`. Larger writes can be
partial. The default capacity is 64 KiB. With `require "fcntl"`, both
ends support `F_GETPIPE_SZ` and `F_SETPIPE_SZ`. The guest rounds capacity
up to a power of two between 4 KiB and 1 MiB. A resize below the unread
byte count raises `Errno::EBUSY`. This limit applies to nonblocking writes
within the current guest VM.

After `require "fcntl"`, guest descriptors numbered 4 and above support
`F_DUPFD`, `F_DUPFD_CLOEXEC`, `F_DUP2FD` and `F_DUP2FD_CLOEXEC`. The first
two allocate the lowest free guest number at or above the requested
minimum and set close-on-exec. The latter two select an exact slot,
replacing its previous descriptor. Standard streams and the preopened
root (0–3) cannot be replaced. Duplicates share the file position and
have separate close-on-exec flags. `F_GETFD`, `F_SETFD` and
`IO#close_on_exec?` expose the WASI descriptor table. New unmarked
WASI slots report false. Setting a flag does not enable host process
execution or change which streams are passed to independent child VMs.

For writable guest memory files, `Fcntl::F_PREALLOCATE` accepts a mutable
32-byte Darwin `fstore_t` packed with `L<l<q<q<q<`. Use
`Fcntl::F_PEOFPOSMODE`, offset zero and a positive length. The runtime
reserves that many additional contiguous bytes after the existing capacity
and writes the allocated count to the last field. The operation preserves
file contents, size, modification time and position. Reservations are
all-or-nothing and persist on the inode after close. The backing store
after an explicit reservation is limited to 64 MiB. Mounted files and
physical volume placement are unsupported.

After `require "fcntl"`, named regular files in guest memory support
`F_GETLK`, `F_SETLK` and `F_SETLKW`. Pack the lock type, origin, start,
length and PID using the wasm32-wasi layout `s<s<x4q<q<l<x4`. A zero
length covers future growth. A negative length covers bytes before the
start. `F_GETLK` writes the conflicting record or `F_UNLCK` into the
supplied mutable string. Closing a descriptor for the file releases
the process's locks. Locks are advisory and separate from `File#flock`.

A block fork that copies the Wasm heap sees its suspended parent's locks.
A conflicting request raises `Errno::EAGAIN` for `F_SETLK` and
`Errno::EDEADLK` for `F_SETLKW` because the parent cannot resume until
the child finishes. The lock table is local to this fork tree. It does
not coordinate independent VMs, host mounts or relay-based children.

[GuestProcesses](../compat/README.md#full-upstream-tests-for-the-13-explicit-native-profiles) enables cooperative
tasks and synchronous Ruby children in separate Wasm sessions.
For a Ruby child launched from a script file, CRuby's Ripper lexer checks
for a top-level `__END__` marker. The child can read the remaining bytes
from `DATA`, a guest file positioned after the marker. Requiring another
file with a marker leaves the main script's `DATA` unchanged.
All live tasks share the reactor's single guest thread. `Thread#native_thread_id`
returns its guest process ID while alive and `nil` after termination. This
value is local to the session and does not identify a host scheduler thread.
`system` and `spawn` accept output descriptors `1` and `2` as aliases for
`:out` and `:err`, including a shared destination such as
`[1, 2] => IO::NULL`. Duplicate destinations for the same descriptor raise
`ArgumentError` before the child starts.
With `ruby -`, the child reads its script from stdin and receives subsequent
arguments in `ARGV`. If `OPENSSL_CONF` points to a regular file under the
guest's `/tmp`, the child receives a copy before loading libraries. This
copy is limited to 65,535 bytes and does not follow symlinks or copy sibling
files. The existing working-directory snapshot is separate.

A Ruby child started in a directory below `/tmp/` receives a snapshot of
that directory at spawn. If a regular Gemfile is present in an ancestor
below `/tmp/`, the nearest such project root is included so Bundler can
discover it from a subdirectory. After exit, including `at_exit`, the parent
receives new directories and new or changed regular files from the child's
private memory filesystem. It leaves conflicting parent edits in place.
It does not import symlinks, removals, permission changes or timestamps.
The transfer excludes `/tmp` itself and mounted directories. Each snapshot
allows 512 entries and 256 KiB per file. The startup script and the returned
names plus contents each have a 512 KiB budget. The startup script encodes
file data in hex, so its effective input limit is smaller.

With `GuestProcesses`, `Kernel.exec` accepts the guest `ruby` or
`/usr/local/bin/ruby` command, including the argv pair used by Bundler.
It reads the remaining standard input, runs the command in a new Wasm
session, forwards standard output and error, and exits with the child's
status. The calling VM still runs Ruby exit handlers. No host descriptors
are inherited. The two-level child nesting limit also applies to exec.

With `GuestProcesses`, a small [Git adapter](../internal/compat/gruby_git.rb)
supports session-local repositories and read-only sources packaged as loose
Git objects under `/git-mirrors/<SHA-256 of the HTTPS URL>`. The mirror's
`HEAD` must contain a full SHA-1 commit ID. The adapter reads Git trees and
blobs, can stage and commit a guest directory, and supports a subset of clone,
fetch, reset, rev-parse, ls-tree and cat-file. It does not run the host Git
executable, use host credentials, contact a remote or run hooks. Repository
state in memory is lost at session close. Staging and checkout are limited
to 8,192 entries and 32 MiB of file data each.

A child can connect over loopback TCP to a guest listener that was already
open in its immediate parent at launch. The parent runs cooperative server
tasks while the child waits for replies. The relay transfers up to 16 KiB
per message and supports 128 connections per child and eight simultaneous
relays per evaluation. It never opens host sockets. Ending the evaluation
cancels and joins outstanding relays.

An empty guest pipe can yield a blocking read to a runnable task, including
a writer started by `Thread.start`. Zero-length reads and `read_nonblock`
do not schedule another task. A main-thread read with an open writer,
no data and no runnable task still raises `Errno::EAGAIN`.
Backticks and `%x` capture the guest command's stdout, forward stderr
and update `$?`. Ruby command strings and `IO.popen` accept quoted
literal arguments, including a single-quoted `-e` script containing
semicolons. The guest never passes the string to a host shell.
`Process.spawn` and `Kernel.spawn` use the same virtual children.
`Process.wait`, `waitpid`, `wait2` and `waitpid2` update the current
guest task's `$?`. `Process::Status.wait` returns a CRuby status without
changing it. With `Process::WNOHANG`, an unfinished child returns nil.
A poll queues deferred work for a cooperative scheduling point such as
`Thread.pass`. Input from a redirected guest pipe becomes available when
its writer closes. A tight polling loop without a scheduling point cannot
advance the child. `Process.kill(:KILL, pid)` cancels a deferred guest
child and reports signal 9. It cannot interrupt a running child or send
a signal to the host.

For a numeric guest identity, use `ruby.Config{GuestUID: 1001}` or set
`GRUBY_GUEST_UID=1001` when running a packaged script. The default is 0.
Values from 1 through 2147483647 set both user and group IDs. The image
starts owned by root. New files on the private memory filesystem belong
to the guest, including across rename, hard links and guest forks. The
reactor uses the last inode allocated at mount time as the boundary.
A nonzero ID is incompatible with a host-backed data directory.
These IDs describe guest metadata only. They do not implement POSIX
access control, change host credentials or isolate native extensions.

For scripts, opt into block forks with `GRUBY_GUEST_FORK=1` or
`ruby.Config{GuestFork: true}`. This also enables guest processes.
For ordinary blocks, `Process.fork { ... }` and `Kernel.fork { ... }` pause the
parent, copy its Wasm memory and globals, then invoke the original block
in a separate VM. Anonymous modules, methods and procs survive this copy.
Guest files on the in-memory filesystem are shared. The child gets a new
guest PID, fresh extension instances and separate standard streams.
The VM inherits open files from the same guest memory filesystem at
their original WASI descriptor numbers, with shared offsets. Host handles,
service files and native extension state are excluded. A block can fork
from an exit hook. The copied child cannot fork again and does not run
its own exit hooks.

An inherited pipe reader held in a local or instance variable can yield
once on an empty read or getbyte. The parent can then write a batch and
join the child with Process.wait. This supports workers reading marshalled
jobs. A continuous two-way pipeline can stall if it needs more input
after the join or fills the pipe before the parent joins.
The read-only block form of `IO.popen("-")` runs the same way and buffers
binary stdout until the child exits.

With a guest TCP listener, block forks use a source-based relay. The child reconstructs
the block from retained source with Marshal-compatible captures selected
by name. This path cannot preserve arbitrary receivers or lexical scopes.
One child may inherit a listener at a time. A parent can close its listener
and pipe ends, exchange stream data with the child, send TERM, INT or KILL
to a suspended child and wait for it. Waiting without input can raise
EAGAIN. Evaluation cancels outstanding relays when it ends.

Neither path forks the host or grants host descriptors, port binding or OS
signals. Use a Go deadline for untrusted scripts. Leave this experimental
option disabled for applications that rely on POSIX fork semantics.

Combined file redirections collect stdout followed by stderr. Open3
receives a cooperative `Process::Waiter`. Simple `echo`, `exit` and `:` invocations
are handled in the guest, with no host shell. Single-string `echo $NAME`
expands one variable from the guest environment. Shell pipelines and
command substitution remain unavailable. With `ruby -S`, the guest
searches RUBYPATH, then PATH if RUBYPATH is unset, defaulting to the
packaged Ruby libexec directory. This can start Bundler without granting
it external network access. The guest `chmod` command accepts octal modes
and simple symbolic changes using `rwxst` on private memory files.

`Dir.fchdir` verifies the directory descriptor against its virtual path.
For private memory files, `File#chmod` requires the original path to refer
to the same file. A request to keep the existing owner and group is
accepted. Changing ownership remains unsupported. File modes include
setuid, setgid and sticky bits as metadata only. Setting them cannot
grant privileges. The guest starts with a private `/tmp` of mode 01777.

With integer modes, `File.open`, `File.new` and `IO.sysopen` accept
`File::NOATIME` and `File::DIRECT` on guest memory files. Reads leave
the access time unchanged. MemFS reports modification time as access
time, so changing file contents can still change both. Memory files
have no host disk cache. With `DIRECT`, File objects also use synchronous
writes so other readers can see data before close. `IO.sysopen` returns
a raw descriptor and the caller controls Ruby buffering when wrapping it.
Both flags raise `Errno::ENOTSUP` on mounted host storage. These are
guest flags, with no disk alignment or durability guarantees.

Use `File.open("/tmp", File::RDWR | File::TMPFILE, 0600)` or
`Tempfile.create(anonymous: true)` for anonymous guest files.
The guest memory filesystem creates an exclusive file and removes its
directory entry before returning the descriptor. The file remains
readable and writable through that descriptor. The same flag works with
`IO.sysopen` and requires write access. A direct `TMPFILE` request on a
host mount raises `Errno::ENOTSUP`. Ruby's Tempfile library may then use
its own create-and-unlink fallback on that mount.

`Etc` exposes one virtual account and group (`root` for ID zero, `guest`
otherwise) and reports the guest WASI platform. Named home lookup uses
the guest home directory. Each lookup returns a fresh `Etc::Passwd`
record. The first five fields retain the WASI order of name, UID, GID,
home directory and shell. The extra fields describe the guest identity.
The password field is locked (`*`), GECOS is the account name, and the
comment identifies the WASI account. Password age and per-user quota are
zero because neither is configured. Editing the record has no effect on
guest permissions. These APIs never query host user or group databases.

When guest processes are enabled, `Process.kill(0, pid)` checks the reactor
and its pending children. The reactor has a single process group, normal
priority and no core dumps. The identity, process group, priority and
core limit setters accept their current values. Other values and nonzero
signals are rejected. No host PID is queried or signalled.

Guest Ractors run in separate Wasm instances. Joining a guest or waiting
for a message with untimed `Ractor.receive` in the parent starts a child.
The parent holds a shareable CRuby `Ractor::Guest` handle. Its default port
queues messages until launch. The child receives a marshalled copy of each
queued message. A child can send a marshalled message back to its immediate
parent via `Ractor.main.send` (up to 72 KiB before Base64). The VM pauses
there until the parent joins or waits for another message. End of evaluation
cancels suspended VMs. Up to eight relays can be active in one evaluation.

The guest can import ordinary instance methods of directly referenced,
top-level Ruby classes defined in the same source as the block. It does
not replay class bodies, copy class state, or transfer native handles.
Monitors receive exit or abort messages on completion. There is no parallel
thread in the parent, so `Ractor.count` counts local Ractors only. Timed
receives use the local port. Post-launch parent-to-child messages, mixed
or timed selection of guest handles and arbitrary closures are unsupported.
Timeout uses cooperative line tracing.
Use Go deadlines as an outer limit. The OpenSSL compatibility layer uses
Go crypto for SHA-family HMAC, HKDF, PBKDF2 and single-update AES-256-CTR, CBC or GCM. It does not
provide TLS, certificates, RSA or EC keys. The optional
[native OpenSSL extension](../ext/README.md#openssl-primitives) adds
guest TLS, certificate handling and selected key operations.
This is experimental hosting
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
* Nokogiri HTML CSS queries return nodes that support editing attributes,
  content and inner HTML, replacement and removal. XML and XPath results
  remain read-only snapshots. XML CSS supports simple descendant names.
  Queries reparse serialized markup using Go HTML/XML libraries. Parser
  normalization can change markup. Full libxml2 semantics and arbitrary
  Loofah scrubbers remain unsupported.
* `Config.TCPAllow` grants outbound TCP to exact `host:port` pairs in a
  session. Standalone scripts read a comma-separated list from the host's
  `GRUBY_TCP_ALLOW` at startup. The default is empty. Guest environment
  changes and child VMs cannot grant access. A DNS name is resolved on the
  host at connect time and non-global-unicast and private IPs are rejected.
  An explicit literal IP grant can reach local services. Only grant trusted
  destinations. The guest can send arbitrary bytes over these connections,
  with up to 32 live connections per session. TLS requires a separate trust
  store. These limits do not constrain host-native extensions.
* Requiring `socket` enables IPv4 TCP and UDP loopback within one VM.
  Connections are limited to `localhost` and `127.0.0.1`. Binding to
  `0.0.0.0` selects guest loopback. UNIX stream pairs and named listeners
  use a per-VM registry. Paths do not create filesystem nodes. Close
  listeners and bound sockets explicitly to release names and ports.
  `Addrinfo` provides endpoint metadata and TCP helpers. Socket options
  include keepalive, TCP_NODELAY and SO_LINGER. Closing a guest TCP stream
  with linger enabled and zero timeout signals a reset. The peer can
  read already delivered bytes before the next read raises ECONNRESET.
  Positive linger values are stored. There is no delayed send queue or
  kernel timer in the guest.
* Guest sockets allocate a VM-local number on the first `fileno` or `to_i`.
  `TCPSocket.for_fd` and the other guest socket classes can wrap a compatible
  open socket in the same VM. The views share the endpoint and buffers.
  Set `autoclose = false` on a borrowed view before closing it to keep
  the original socket open. These numbers cannot be used to open host sockets
  or passed to native system calls. Control messages are data objects only.
  Stream buffers
  hold 64 KiB per direction. Nonblocking reads and writes support readiness
  checks via `IO.select` and `Kernel.select`. Mixing guest endpoints with
  other descriptor types in the same select call is unsupported. Empty
  reads may raise a wait exception. Blocking accept and indefinite select
  require cooperative tasks. The native OpenSSL extension can exchange
  TLS records over these guest streams. External connections still
  require an explicit host integration.
* The guest's `/etc/resolv.conf` selects `127.0.0.1`. Unless a guest
  listener binds UDP port 53, the resolver answers single-question DNS
  requests up to 512 bytes using Ruby's `Resolv::DNS::Message`. It
  handles A and AAAA for localhost and PTR for both loopback addresses.
  Unknown names return NXDOMAIN. IPv6 addresses are metadata only.
  DNS requests never reach the host resolver or an external nameserver.
* NIO::Selector supports guest sockets, IO.pipe and StringIO readiness, polling and bounded
  waits in a single-threaded VM. With no timeout, a manually resumed
  nonblocking Fiber yields until readiness or wakeup. ByteBuffer and Monitor adapt nio4r 2.7.5
  sources under the [MIT license](../internal/compat/nio/LICENSE.md). The explicit
  [nio4r 2.8.1 profile](../ext/README.md#nio4r-byte-buffers) uses its own
  upstream Ruby selector and native ByteBuffer. Neither profile runs libev.
* OpenSSL::Random.random_bytes, secure_compare, fixed_length_secure_compare,
  OpenSSL::KDF.hkdf and pbkdf2_hmac are supported alongside the digest, HMAC
  and AES APIs above. Network TLS belongs to the Go host.
* Standard builds load the upstream bcrypt gem and its compiled bcrypt_ext.
  The gem controls cost validation. Bound the work factor in your application
  before accepting untrusted hashes. Racc also uses its compiled C parser.

## Extension isolation

CRuby always runs in Wasm linear memory. This includes scripts, Rack and
tests packaged with native SDK gems. The guest calls fixed method indices
in build-time registered modules. A synchronous WASI hook lends native
code the current linear memory, including writable string buffers. Go
validates the frame and offsets before dispatch. Both `link` and `load`
execute the extension with host privileges. Build scripts also run on the host. Use trusted extensions
and OS isolation for untrusted workloads. See the [extension guide](../ext).
