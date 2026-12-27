// Package ruby runs CRuby in isolated, stateful Go sessions.
package ruby

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"sync"

	"github.com/syumai/go-ruby/internal"
)

var ErrClosed = errors.New("Ruby session closed")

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
}

func NewSession(ctx context.Context, cfg Config) (*Session, error) {
	s := new(Session)
	if err := s.vm.Mount(cfg.FS); err != nil {
		s.vm.Release()
		return nil, err
	}
	s.vm.SetDatabases(cfg.Databases)
	if cfg.DataDir != "" {
		if err := s.vm.MountData(cfg.DataDir); err != nil {
			s.vm.Release()
			return nil, fmt.Errorf("mount /data: %w", err)
		}
	}
	err := s.vm.Open(ctx, internal.Config{Stdin: cfg.Stdin, Stdout: &s.out, Stderr: &s.err, Env: cfg.Env})
	if err != nil {
		s.vm.Release()
		return nil, fmt.Errorf("%w: %s", err, s.err.String())
	}
	{
		var setup strings.Builder
		setup.WriteString("require '/usr/local/lib/ruby/4.1.0/session.rb';")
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
	raw, err := s.vm.Close(ctx)
	r := Result{Stdout: s.out.String(), Stderr: s.err.String()}
	if err == nil {
		r.Status, err = strconv.Atoi(raw)
	}
	return r, err
}

func Run(ctx context.Context, code string, cfg Config) (Result, error) {
	s, err := NewSession(ctx, cfg)
	if err != nil {
		return Result{}, err
	}
	r, err := s.Exec(ctx, code, "-e")
	end, closeErr := s.Close(ctx)
	r.Stdout += end.Stdout
	r.Stderr += end.Stderr
	if end.Status != 0 {
		r.Status = end.Status
	}
	return r, errors.Join(err, closeErr)
}
