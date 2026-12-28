package ruby

import (
	"database/sql"
	"io"
	"io/fs"
)

// Config sets the guest inputs and the host capabilities granted to a session.
type Config struct {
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
