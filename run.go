package ruby

import (
	"context"
	"errors"
)

// Run executes code in a fresh session and includes output from at_exit handlers.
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
