package ruby

import (
	"bytes"
	"context"
	"errors"

	"github.com/syumai/go-ruby/internal"
)

type depthKey struct{}

// Children get a new writable copy of the packaged app. Never inherit the
// parent's exchange, host stdin, mounted data, SQL pools or mail callback.
func guestRunner(cfg Config) internal.ChildRunner {
	defaults := Config{GuestUID: cfg.GuestUID, FS: cfg.FS, MaxMemoryBytes: cfg.MaxMemoryBytes, GuestProcesses: true}
	return func(ctx context.Context, code string, stdin []byte) (map[string]any, error) {
		depth, _ := ctx.Value(depthKey{}).(int)
		if depth >= 2 {
			return nil, errors.New("Wasm child nesting limit")
		}
		ctx = context.WithValue(ctx, depthKey{}, depth+1)
		child := defaults
		if len(stdin) != 0 {
			child.Stdin = bytes.NewReader(stdin)
		}
		var extra bytes.Buffer
		r, err := Run(internal.WithExchange(ctx, nil, &extra), code, child)
		if err != nil {
			return nil, err
		}
		return map[string]any{"stdout": []byte(r.Stdout), "stderr": []byte(r.Stderr + r.Exception), "extra": []byte(extra.String()), "status": r.Status}, nil
	}
}
