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
var rackLimits = []string{"workers", "jobs", "cable", "max-requests", "max-memory", "max-inflight", "stream", "prewarm", "snapshot", "shutdown-timeout"}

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

func serveFS(ctx context.Context, args []string, out, diagnostics io.Writer, embedded fs.FS, prepare func(string, bool) (fs.FS, error)) int {
	f := flag.NewFlagSet("gruby serve", flag.ContinueOnError)
	f.SetOutput(diagnostics)
	var root string
	var rails bool
	if prepare != nil {
		f.BoolVar(&rails, "rails", false, "include Rails application, config, schema and public assets")
	}
	var watch time.Duration
	if embedded == nil {
		f.DurationVar(&watch, "watch", 0, "reload an explicit -root on change (e.g. 1s)")
		f.StringVar(&root, "root", "", "directory to copy into the guest")
	}
	maxInflight := f.Int("max-inflight", 0, "maximum requests including uploads and response writes (0 unlimited)")
	stream := f.Int("stream", 0, "stream Rack chunks (1) or buffer responses (0)")
	prewarm := f.Int("prewarm", 0, "start replacements immediately (1) or on demand (0)")
	timeout := f.Int("shutdown-timeout", 10, "seconds to drain requests on shutdown")
	snapshot := f.Int("snapshot", 0, "restore workers from a CRuby image (1) or verified Rack 3.2.9 image (2)")
	cable := f.Int("cable", 0, "enable Action Cable WebSockets (1)")
	jobs := f.Int("jobs", 0, "poll WASI::Jobs every N milliseconds (single persistent worker)")
	port := f.Int("inbox-port", 0, "deliver job output to a loopback ActivityPub inbox using GRUBY_INBOX_TOKEN")
	workers := f.Int("workers", 1, "independent Rack interpreters")
	maxRequests := f.Int("max-requests", 0, "calls per interpreter before recycling (0 keeps workers warm)")
	addr := f.String("addr", "127.0.0.1:9292", "HTTP listen address")
	data := f.String("data-dir", "", "writable host directory mounted at /data")
	var cfg ruby.Config
	smtpEnv := f.String("smtp", "", "host variable with SMTP relay URL (trusted apps only)")
	f.Uint64Var(&cfg.MaxMemoryBytes, "max-memory", 0, "linear memory limit per worker in bytes (0 uses 256 MiB, maximum set by linked reactor)")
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
	secret := os.Getenv("GRUBY_INBOX_TOKEN")
	if *jobs < 0 || *jobs > 60000 || *jobs > 0 && (*workers != 1 || *maxRequests != 0 || watch != 0) || *port != 0 && (*jobs == 0 || *port < 1 || *port > 65535 || len(secret) < 32) {
		fmt.Fprintln(diagnostics, "invalid job or inbox configuration")
		return 2
	}
	if *cable < 0 || *cable > 1 || *cable == 1 && watch != 0 || *snapshot < 0 || *snapshot > 2 || watch < 0 || watch > 0 && root == "" || f.NArg() > 1 || *workers < 1 || *maxRequests < 0 || *maxInflight < 0 || *stream < 0 || *stream > 1 || *prewarm < 0 || *prewarm > 1 || *timeout < 0 || *timeout > 86400 {
		f.Usage()
		return 2
	}
	entry := "config.ru"
	if f.NArg() == 1 {
		entry = f.Arg(0)
	}
	fail := func(err error) int { fmt.Fprintln(diagnostics, err); return 1 }
	if rails && root != "" {
		return fail(errors.New("-rails and -root are mutually exclusive"))
	}
	if *smtpEnv != "" {
		send, err := smtpRelay(os.Getenv(*smtpEnv))
		if err != nil {
			return fail(err)
		}
		cfg.SendMail = send
		cfg.Env = append(cfg.Env, "GRUBY_SMTP=1")
	}
	cfg.FS = embedded
	if embedded == nil {
		if root == "" && prepare != nil {
			dir, err := prepare(entry, rails)
			if err != nil {
				return fail(err)
			}
			cfg.FS, entry = dir, filepath.Base(entry)
			paths = append(paths, projectPaths...)
		} else {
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
	opts := rack.Options{Cable: *cable == 1, PreloadRack: *snapshot == 2, Snapshot: *snapshot == 1, Workers: *workers, MaxRequests: *maxRequests, MaxInflight: *maxInflight, Stream: *stream == 1, Prewarm: *prewarm == 1}
	var handler http.Handler
	if watch > 0 {
		h, closePool, err := rack.Watch(ctx, cfg, entry, opts, watch, func(err error) { fmt.Fprintln(diagnostics, "reload:", err) })
		if err != nil {
			return fail(err)
		}
		defer closePool()
		handler = h
	} else {
		h, err := rack.NewPool(ctx, cfg, entry, opts)
		handler = h
		if err != nil {
			return fail(err)
		}
		defer func() {
			end, cancel := context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
			defer cancel()
			h.Close(end)
		}()
		if *jobs > 0 {
			jobCtx, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			go func() {
				defer close(done)
				runJobs(jobCtx, h, time.Duration(*jobs)*time.Millisecond, *port, secret, diagnostics)
			}()
			defer func() { cancel(); <-done }()
		}
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return fail(err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	drained := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(drained)
		end, cancel := context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
		defer cancel()
		if srv.Shutdown(end) != nil {
			srv.Close()
		}
	})
	defer func() {
		if !stop() {
			<-drained
		}
	}()
	fmt.Fprintln(out, listener.Addr())
	if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fail(err)
	}
	return 0
}
