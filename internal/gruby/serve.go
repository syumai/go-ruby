package gruby

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	ruby "github.com/syumai/go-ruby"
	"github.com/syumai/go-ruby/rack"
)

// Shared by the CLI and generated servers. Explicit flags follow defaults.
var rackLimits = []string{"workers", "max-requests", "max-memory"}

func rackEnv() []string {
	var args []string
	for _, key := range rackLimits {
		name := "GRUBY_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
		if v := os.Getenv(name); v != "" {
			args = append(args, "-"+key, v)
		}
	}
	return args
}

var projectPaths = []string{"/lib", "/vendor/*/lib", "/vendor/concurrent-ruby-*/lib/concurrent-ruby"}

func serve(ctx context.Context, args []string, out, diagnostics io.Writer) int {
	return serveFS(ctx, args, out, diagnostics, nil, nil)
}

func serveFS(ctx context.Context, args []string, out, diagnostics io.Writer, embedded fs.FS, prepare func(string) (string, error)) int {
	f := flag.NewFlagSet("gruby serve", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	var root string
	if embedded == nil {
		f.StringVar(&root, "root", "", "directory to copy into the guest")
	}
	workers := f.Int("workers", 1, "independent Rack interpreters")
	maxRequests := f.Int("max-requests", 0, "calls per interpreter before recycling (0 keeps workers warm)")
	addr := f.String("addr", "127.0.0.1:9292", "HTTP listen address")
	data := f.String("data-dir", "", "writable host directory mounted at /data")
	var cfg ruby.Config
	f.Uint64Var(&cfg.MaxMemoryBytes, "max-memory", 0, "linear memory limit per worker in bytes (0 uses reactor ceiling)")
	var paths []string
	f.Func("I", "guest load path or directory glob (repeatable)", func(s string) error { paths = append(paths, s); return nil })
	f.Func("env", "guest NAME=value or host variable NAME (repeatable)", func(s string) error {
		name, _, explicit := strings.Cut(s, "=")
		if name == "" {
			return errors.New("empty environment name")
		}
		if !explicit {
			v, ok := os.LookupEnv(name)
			if !ok {
				return nil
			}
			s += "=" + v
		}
		for i, prev := range cfg.Env {
			if strings.HasPrefix(prev, name+"=") {
				cfg.Env[i] = s
				return nil
			}
		}
		cfg.Env = append(cfg.Env, s)
		return nil
	})
	cfg.Databases = map[string]*sql.DB{}
	defer func() {
		for _, db := range cfg.Databases {
			db.Close()
		}
	}()
	f.Func("db", "grant pg=DSN_ENV or mysql2=DSN_ENV to trusted code (repeatable)", func(s string) error {
		name, key, _ := strings.Cut(s, "=")
		driver := map[string]string{"pg": "postgres", "mysql2": "mysql"}[name]
		if driver == "" || os.Getenv(key) == "" || cfg.Databases[name] != nil {
			return errors.New("expected a unique driver and a populated DSN environment variable")
		}
		db, err := sql.Open(driver, os.Getenv(key))
		if err != nil {
			return fmt.Errorf("invalid %s configuration", name)
		}
		cfg.Databases[name] = db
		return nil
	})
	f.Usage = func() { fmt.Fprintln(diagnostics, "Usage: gruby serve [flags] [config.ru]"); f.PrintDefaults() }
	if embedded == nil {
		args = append(rackEnv(), args...)
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() > 1 || *workers < 1 || *maxRequests < 0 {
		f.Usage()
		return 2
	}
	entry := "config.ru"
	if f.NArg() == 1 {
		entry = f.Arg(0)
	}
	fail := func(err error) int { fmt.Fprintln(diagnostics, err); return 1 }
	cfg.FS = embedded
	if embedded == nil {
		if root == "" && prepare != nil {
			dir, err := prepare(entry)
			if err != nil {
				return fail(err)
			}
			defer os.RemoveAll(dir)
			root, entry = dir, filepath.Base(entry)
			paths = append(paths, projectPaths...)
		}
		if root == "" {
			root = "."
		}
		dir, err := os.OpenRoot(root)
		if err != nil {
			return fail(err)
		}
		defer dir.Close()
		cfg.FS = dir.FS()
	}
	cfg.DataDir = *data
	if *data != "" {
		cfg.Env = append(cfg.Env, "GRUBY_DATA_DIR=/data")
	}
	for _, p := range paths {
		if !strings.ContainsAny(p, "*?[") {
			cfg.LoadPaths = append(cfg.LoadPaths, p)
			continue
		}
		matches, err := fs.Glob(cfg.FS, strings.TrimPrefix(p, "/"))
		if err != nil {
			return fail(err)
		}
		for _, m := range matches {
			cfg.LoadPaths = append(cfg.LoadPaths, "/"+m)
		}
	}
	h, err := rack.NewPool(ctx, cfg, entry, rack.Options{Workers: *workers, MaxRequests: *maxRequests})
	if err != nil {
		return fail(err)
	}
	defer h.Close(context.Background())
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return fail(err)
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	stop := context.AfterFunc(ctx, func() { srv.Close() })
	defer stop()
	fmt.Fprintln(out, listener.Addr())
	if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fail(err)
	}
	return 0
}
