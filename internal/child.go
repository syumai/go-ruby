package internal

import (
	"context"
	"encoding/base64"
	"os"

	"github.com/syumai/rubywasm2go/base"
)

type childKey struct{}
type parentKey struct{}
type ChildRunner func(context.Context, string, []byte) (map[string]any, error)

// Only the parent evaluator accesses pending. A child can exchange messages
// with its immediate parent, never with another session or a host socket.
type childScope struct {
	run     ChildRunner
	pending map[int]*childRelay
}
type childRelay struct {
	out    chan response
	in     chan string
	cancel context.CancelFunc
	done   chan struct{}
}

func WithChild(ctx context.Context, run ChildRunner) (context.Context, func()) {
	scope := &childScope{run: run, pending: make(map[int]*childRelay)}
	return context.WithValue(ctx, childKey{}, scope), func() {
		for _, relay := range scope.pending {
			relay.stop()
		}
	}
}

func (r *childRelay) stop() {
	r.cancel()
	<-r.done
}

func (f *guestFS) childProcess(name string, flags int, q serviceRequest) (base.File, error) {
	ctx := f.db.ctx
	scope, ok := ctx.Value(childKey{}).(*childScope)
	if !ok {
		return nil, os.ErrPermission
	}
	if q.Action == "socket" || q.Action == "message" {
		parent, _ := ctx.Value(parentKey{}).(*childRelay)
		if parent == nil || len(q.Payload) > 96<<10 {
			return nil, os.ErrPermission
		}
		select {
		case parent.out <- response{q.Action: q.Payload}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		select {
		case data := <-parent.in:
			return f.respond(name, flags, response{"data": data})
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if scope.run == nil {
		return nil, os.ErrPermission
	}
	id := q.ID
	var relay *childRelay
	switch q.Action {
	case "resume", "cancel":
		relay = scope.pending[id]
		if relay == nil || len(q.Payload) > 96<<10 {
			return nil, os.ErrInvalid
		}
		if q.Action == "cancel" {
			delete(scope.pending, id)
			relay.stop()
			return f.respond(name, flags, response{})
		}
		select {
		case relay.in <- q.Payload:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	case "", "start", "fork":
		code, err := base64.StdEncoding.DecodeString(q.Payload)
		if err != nil {
			return nil, os.ErrInvalid
		}
		run := func(child context.Context, parent *childRelay) response {
			capture := &childFiles{dir: q.Cwd}
			child = context.WithValue(child, childFilesKey{}, capture)
			result, err := scope.run(context.WithValue(child, parentKey{}, parent), string(code), q.Stdin)
			if err != nil {
				return response{"error": err.Error()}
			}
			if q.Cwd != "" {
				files, err := capture.read()
				if err != nil {
					return response{"error": err.Error()}
				}
				result["files"] = files
			}
			return result
		}
		if q.Action == "" {
			return f.respond(name, flags, run(ctx, nil))
		}
		if len(scope.pending) >= 8 {
			return nil, os.ErrPermission
		}
		if q.Action == "fork" {
			parent, ok := ctx.Value(forkKey{}).(*Reactor)
			if !ok || parent.files != f {
				return nil, os.ErrPermission
			}
			copy, err := parent.copyGuest()
			if err != nil {
				return f.respond(name, flags, response{"error": err.Error()})
			}
			run = copy.run
		}
		child, cancel := context.WithCancel(ctx)
		relay = &childRelay{make(chan response), make(chan string), cancel, make(chan struct{})}
		f.childSerial++
		id = f.childSerial
		scope.pending[id] = relay
		go func() {
			defer close(relay.done)
			result := run(child, relay)
			select {
			case relay.out <- result:
			case <-child.Done():
			}
		}()
	default:
		return nil, os.ErrInvalid
	}
	select {
	case result := <-relay.out:
		if result["socket"] != nil || result["message"] != nil {
			result["id"] = id
		} else {
			delete(scope.pending, id)
			relay.stop()
		}
		return f.respond(name, flags, result)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
