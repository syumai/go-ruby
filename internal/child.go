package internal

import (
	"context"
	"encoding/base64"
	"os"

	"github.com/syumai/rubywasm2go/base"
)

type childKey struct{}
type ChildRunner func(context.Context, string) (map[string]any, error)

func WithChild(ctx context.Context, run ChildRunner) context.Context {
	return context.WithValue(ctx, childKey{}, run)
}
func (f *guestFS) childProcess(name string, flags int, q serviceRequest) (base.File, error) {
	ctx := f.db.ctx
	run, ok := ctx.Value(childKey{}).(ChildRunner)
	if !ok {
		return nil, os.ErrPermission
	}
	code, err := base64.StdEncoding.DecodeString(q.Payload)
	if err != nil {
		return nil, os.ErrInvalid
	}
	result, err := run(ctx, string(code))
	if err != nil {
		result = response{"error": err.Error()}
	}
	return f.respond(name, flags, result)
}
