package rack

import (
	"context"
	"errors"
	"fmt"
	"sync"

	ruby "github.com/syumai/go-ruby"
)

// Options controls independent, persistent Rack interpreters.
type Options struct {
	Workers int
	// MaxRequests retires a worker after this many calls. Zero keeps it warm.
	MaxRequests int
}

type worker struct {
	session *ruby.Session
	calls   int
}

// Handler lends a single interpreter to each Rack evaluation.
type Handler struct {
	idle      chan worker
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
	start     func(context.Context) (*ruby.Session, error)
	limit     int
}

// New preserves a single application's state between calls.
func New(ctx context.Context, cfg ruby.Config, entry string) (*Handler, error) {
	return NewPool(ctx, cfg, entry, Options{Workers: 1})
}

// NewPool boots every worker before returning. Keep cfg.FS and other inputs
// available until Close. Replacements use the same configuration.
func NewPool(ctx context.Context, cfg ruby.Config, entry string, opts Options) (*Handler, error) {
	if opts.Workers < 1 || opts.MaxRequests < 0 {
		return nil, fmt.Errorf("Rack requires workers >= 1 and max-requests >= 0")
	}
	if opts.Workers > 1 && cfg.Stdin != nil {
		return nil, errors.New("Rack workers cannot share stdin")
	}
	h := &Handler{idle: make(chan worker, opts.Workers), done: make(chan struct{}), limit: opts.MaxRequests,
		start: func(ctx context.Context) (*ruby.Session, error) { return boot(ctx, cfg, entry) }}
	for i := 0; i < opts.Workers; i++ {
		s, err := h.start(ctx)
		if err != nil {
			for len(h.idle) > 0 {
				w := <-h.idle
				w.session.Close(ctx)
			}
			return nil, fmt.Errorf("Rack worker %d: %w", i+1, err)
		}
		h.idle <- worker{session: s}
	}
	return h, nil
}

func (h *Handler) eval(ctx context.Context, code string) (ruby.Result, error) {
	var w worker
	select {
	case <-ctx.Done():
		return ruby.Result{}, ctx.Err()
	case <-h.done:
		return ruby.Result{}, ruby.ErrClosed
	case w = <-h.idle:
	}
	defer func() { h.idle <- w }()
	select {
	case <-h.done:
		return ruby.Result{}, ruby.ErrClosed
	default:
	}
	if err := ctx.Err(); err != nil {
		return ruby.Result{}, err
	}
	if w.session == nil {
		s, err := h.start(ctx)
		if err != nil {
			return ruby.Result{}, err
		}
		w.session = s
	}
	result, err := w.session.Eval(ctx, code)
	w.calls++
	if err != nil || result.Exited || (h.limit > 0 && w.calls >= h.limit) {
		w.session.Close(ctx)
		w = worker{}
	}
	return result, err
}

// Close stops admission, waits for outstanding evaluations and runs at_exit.
func (h *Handler) Close(ctx context.Context) error {
	h.closeOnce.Do(func() {
		close(h.done)
		for range cap(h.idle) {
			w := <-h.idle
			if w.session != nil {
				_, err := w.session.Close(ctx)
				h.closeErr = errors.Join(h.closeErr, err)
			}
		}
	})
	return h.closeErr
}
