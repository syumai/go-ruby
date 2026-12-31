// Package ruby runs CRuby in isolated, stateful Go sessions.
package ruby

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"strconv"
	"strings"
	"sync"

	"github.com/syumai/go-ruby/internal"
)

var ErrClosed = errors.New("Ruby session closed")

// Value is Ruby's inspect representation. Ruby exceptions appear in Exception.
// Host errors and context cancellation are returned as Go errors.
type Result struct {
	Value, Stdout, Stderr, Exception string
	Exited                           bool
	Status                           int
}

type Session struct {
	mu       sync.Mutex
	vm       internal.Reactor
	out, err bytes.Buffer
	closed   bool
	child    internal.ChildRunner
}

func NewSession(ctx context.Context, cfg Config) (*Session, error) {
	return newSession(ctx, cfg, nil)
}

// Template reuses an immutable CRuby boot image within one trust domain.
// It holds the configured filesystem and environment for future sessions.
// Application setup, writable guest files and WASI descriptors are private.
type Template struct {
	cfg   Config
	image *internal.Image
}

// NewTemplate initializes CRuby before mounting any application inputs.
func NewTemplate(ctx context.Context, cfg Config) (*Template, error) {
	return newTemplate(ctx, cfg, nil)
}

// NewRackTemplate preloads a checked Rack distribution. The application
// and its configuration still run separately in each restored session.
func NewRackTemplate(ctx context.Context, cfg Config) (*Template, error) {
	if err := internal.CheckRackPaths(cfg.FS, cfg.LoadPaths); err != nil {
		return nil, err
	}
	for _, pair := range cfg.Env {
		if strings.HasPrefix(pair, "RUBY") || strings.HasPrefix(pair, "GEM_") || strings.HasPrefix(pair, "BUNDLE_") {
			return nil, errors.New("Rack preload excludes RubyGems and Bundler environment overrides")
		}
	}
	return newTemplate(ctx, cfg, cfg.FS)
}

func newTemplate(ctx context.Context, cfg Config, rack fs.FS) (*Template, error) {
	if cfg.Stdin != nil {
		return nil, errors.New("templates cannot share stdin")
	}
	cfg.Databases = maps.Clone(cfg.Databases)
	cfg.Env = append([]string(nil), cfg.Env...)
	cfg.TCPAllow = append([]string(nil), cfg.TCPAllow...)
	cfg.LoadPaths = append([]string(nil), cfg.LoadPaths...)
	cfg.Args = append([]string(nil), cfg.Args...)
	img, err := internal.BootImage(ctx, cfg.Env, cfg.MaxMemoryBytes, rack)
	if err != nil {
		return nil, err
	}
	return &Template{cfg: cfg, image: img}, nil
}

// NewSession restores a fresh interpreter and seeds Ruby's default PRNG.
func (t *Template) NewSession(ctx context.Context) (*Session, error) {
	if t == nil || t.image == nil {
		return nil, errors.New("uninitialized Ruby template")
	}
	return newSession(ctx, t.cfg, t.image)
}

func newSession(ctx context.Context, cfg Config, img *internal.Image) (*Session, error) {
	if cfg.GuestUID > 0x7fffffff || (cfg.GuestUID != 0 && cfg.DataDir != "") {
		return nil, errors.New("guest UID requires a 31-bit ID and a private memory filesystem")
	}
	s := new(Session)
	if err := s.vm.Mount(cfg.FS); err != nil {
		s.vm.Release()
		return nil, err
	}
	imageEnd := s.vm.ImageEnd()
	s.vm.SetDatabases(cfg.Databases)
	s.vm.SetSendMail(cfg.SendMail)
	if err := s.vm.SetTCPAllow(cfg.TCPAllow); err != nil {
		s.vm.Release()
		return nil, err
	}
	if cfg.DataDir != "" {
		if err := s.vm.MountData(cfg.DataDir); err != nil {
			s.vm.Release()
			return nil, fmt.Errorf("mount /data: %w", err)
		}
	}
	wasi := internal.Config{Stdin: cfg.Stdin, Stdout: &s.out, Stderr: &s.err, Env: cfg.Env}
	var err error
	if img == nil {
		err = s.vm.Open(ctx, wasi, cfg.MaxMemoryBytes)
	} else {
		err = s.vm.Restore(ctx, wasi, img)
	}
	if err != nil {
		s.vm.Release()
		return nil, fmt.Errorf("%w: %s", err, s.err.String())
	}
	{
		var setup strings.Builder
		if img != nil {
			var seed [32]byte
			rand.Read(seed[:])
			fmt.Fprintf(&setup, "srand(0x%x);", seed)
		}
		fmt.Fprintf(&setup, "GrubyExtension.__guest_identity(%d,%d);", cfg.GuestUID, imageEnd)
		setup.WriteString("require '/usr/local/lib/ruby/4.1.0/session.rb';")
		if len(cfg.TCPAllow) > 0 {
			setup.WriteString("require 'gruby_socket/external';")
		}
		if cfg.GuestProcesses || cfg.GuestFork {
			s.child = guestRunner(cfg)
			setup.WriteString("require '/usr/local/lib/ruby/4.1.0/gruby_process.rb';")
			if cfg.GuestFork {
				s.vm.EnableFork()
				setup.WriteString("require 'gruby_fork';")
			}
		}
		for i := len(cfg.LoadPaths) - 1; i >= 0; i-- {
			fmt.Fprintf(&setup, "$LOAD_PATH.unshift(['%x'].pack('H*').force_encoding('UTF-8'));", cfg.LoadPaths[i])
		}
		setup.WriteString("ARGV.replace([")
		for _, arg := range cfg.Args {
			fmt.Fprintf(&setup, "['%x'].pack('H*').force_encoding('UTF-8'),", arg)
		}
		setup.WriteString("]); nil")
		r, err := s.Eval(ctx, setup.String())
		if err != nil {
			s.vm.Release()
			return nil, err
		}
		if r.Exception != "" {
			s.vm.Release()
			return nil, errors.New(r.Exception)
		}
	}
	return s, nil
}

func (s *Session) Eval(ctx context.Context, code string) (Result, error) {
	return s.EvalFile(ctx, code, "(eval)")
}

func (s *Session) EvalFile(ctx context.Context, code, filename string) (Result, error) {
	return s.eval(ctx, code, filename, false)
}

// Exec runs a script without invoking inspect on the final expression.
func (s *Session) Exec(ctx context.Context, code, filename string) (Result, error) {
	return s.eval(ctx, code, filename, true)
}

func (s *Session) eval(ctx context.Context, code, filename string, script bool) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Result{}, ErrClosed
	}
	if strings.ContainsRune(code, 0) || strings.ContainsRune(filename, 0) {
		return Result{}, errors.New("NUL in Ruby input")
	}
	s.out.Reset()
	s.err.Reset()
	if s.child != nil {
		var finish func()
		ctx, finish = internal.WithChild(ctx, s.child)
		defer finish()
	}
	raw, err := s.vm.Eval(ctx, code, filename, script)
	r := Result{Stdout: s.out.String(), Stderr: s.err.String()}
	if err == nil {
		if raw == "" {
			err = errors.New("empty Ruby response")
		} else {
			switch raw[0] {
			case 'v':
				r.Value = raw[1:]
			case 'e':
				r.Exception = raw[1:]
				r.Status = 1
			case 'x':
				r.Exited = true
				r.Status, err = strconv.Atoi(raw[1:])
			default:
				err = errors.New("invalid Ruby response")
			}
		}
	}
	if err != nil {
		s.closed = true
		s.vm.Release()
	}
	return r, err
}

// Close runs at_exit handlers and releases memory. Repeated calls are harmless.
func (s *Session) Close(ctx context.Context) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Result{}, nil
	}
	s.closed = true
	defer s.vm.Release()
	s.out.Reset()
	s.err.Reset()
	if s.child != nil {
		var finish func()
		ctx, finish = internal.WithChild(ctx, s.child)
		defer finish()
	}
	raw, err := s.vm.Close(ctx)
	r := Result{Stdout: s.out.String(), Stderr: s.err.String()}
	if err == nil {
		r.Status, err = strconv.Atoi(raw)
	}
	return r, err
}
