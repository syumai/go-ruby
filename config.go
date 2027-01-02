package ruby

import (
	"database/sql"
	"io"
	"io/fs"
)

// Config sets the guest inputs and the host capabilities granted to a session.
type Config struct {
	// GuestUID reports this numeric user and group inside the guest. Files
	// created after mounting inherit it. The default is zero. This metadata
	// does not grant or restrict host permissions. Incompatible with DataDir.
	GuestUID uint32
	// TCPAllow grants raw outbound TCP connections to exact host:port pairs.
	// Empty by default. Child VMs do not inherit this capability.
	TCPAllow []string
	// GuestProcesses enables synchronous Ruby children in fresh Wasm sessions
	// and cooperative Fiber tasks. No host processes are started.
	GuestProcesses bool
	// GuestFork enables isolated block forks with guest memory copies,
	// TCP listeners and pipes. It also enables GuestProcesses.
	GuestFork bool
	// SendMail grants trusted guest code access to a host-supplied mail delivery callback.
	SendMail func(from string, to []string, message []byte) error
	// MaxMemoryBytes limits Wasm linear memory. Zero uses 256 MiB. The linked reactor sets the maximum (3 GiB in the standard build).
	MaxMemoryBytes uint64
	// FS is copied into a private writable filesystem. Symlinks are skipped.
	FS fs.FS
	// Databases grants trusted Ruby code full SQL access to these pools.
	// Supported keys are "pg" and "mysql2". The caller owns the pools.
	Databases map[string]*sql.DB
	// DataDir optionally exposes an existing writable host directory at /data.
	DataDir   string
	LoadPaths []string
	Stdin     io.Reader
	Env       []string
	Args      []string
}
