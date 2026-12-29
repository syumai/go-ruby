package rack

import (
	"context"
	"crypto/sha256"
	"fmt"
	ruby "github.com/syumai/go-ruby"
	"io/fs"
	"net/http"
	"sync"
	"time"
)

type generation struct {
	h       *Handler
	serving sync.WaitGroup
}

// Watch serves a live source tree. Reloads boot an independent pool and
// switch traffic only after all workers are ready. The caller owns cfg.FS.
func Watch(ctx context.Context, cfg ruby.Config, entry string, opts Options, interval time.Duration, report func(error)) (http.Handler, func(), error) {
	if interval <= 0 || cfg.FS == nil {
		return nil, nil, fmt.Errorf("watch requires a live FS and positive interval")
	}
	digest := func() (string, error) {
		h := sha256.New()
		err := fs.WalkDir(cfg.FS, ".", func(n string, d fs.DirEntry, e error) error {
			if e != nil || d.IsDir() {
				return e
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("watch: unsupported file %q", n)
			}
			b, e := fs.ReadFile(cfg.FS, n)
			if e != nil {
				return e
			}
			fmt.Fprintf(h, "%q %x\n", n, sha256.Sum256(b))
			return nil
		})
		return string(h.Sum(nil)), err
	}
	last, err := digest()
	if err != nil {
		return nil, nil, err
	}
	first, err := NewPool(ctx, cfg, entry, opts)
	if err != nil {
		return nil, nil, err
	}
	var mu sync.Mutex
	current := &generation{h: first}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		g := current
		if g != nil {
			g.serving.Add(1)
		}
		mu.Unlock()
		if g == nil {
			http.Error(w, "stopped", 503)
			return
		}
		defer g.serving.Done()
		g.h.ServeHTTP(w, r)
	})
	swap := func(next *generation) {
		mu.Lock()
		old := current
		current = next
		mu.Unlock()
		if old != nil {
			old.serving.Wait()
			end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			old.h.Close(end)
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(interval)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			sum, e := digest()
			if e == nil && sum != last {
				last = sum
				var h *Handler
				h, e = NewPool(ctx, cfg, entry, opts)
				if e == nil {
					swap(&generation{h: h})
				}
			}
			if e != nil && report != nil && ctx.Err() == nil {
				report(e)
			}
		}
	}()
	return handler, sync.OnceFunc(func() { cancel(); <-done; swap(nil) }), nil
}
