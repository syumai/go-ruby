package internal

import (
	"bytes"
	"context"
	"errors"
	"strconv"

	"github.com/syumai/rubywasm2go"
	"github.com/syumai/rubywasm2go/base"
)

type forkKey struct{}

func (r *Reactor) EnableFork() { r.forkEnabled = true }

// fork runs a block in an ephemeral VM with its own WASI streams and
// extension instances. Only the guest memory filesystem is shared. The
// parent stays inside childProcess until this VM has been released.
func (r *Reactor) fork(ctx context.Context) response {
	if r.closing {
		return response{"closing": true}
	}
	mem, ok := r.files.(*guestFS).FS.(*base.MemFS)
	if !ok {
		return response{"error": "not memory FS"}
	}
	g := &guestFS{FS: mem, transport: base.NewMemFS()}
	c := &Reactor{files: g}
	defer c.Release()
	if _, err := g.linked.Open(); err != nil {
		return response{"error": err.Error()}
	}
	m := r.m.g
	src := wasm2go.Memory(m)[:m.MemSize.Load()]
	var out, stderr bytes.Buffer
	cfg := Config{Stdout: &out, Stderr: &stderr}
	if err := c.restoreMemory(cfg, src, base.SaveGlobals(m), r.handle, m.MaxMem); err != nil {
		return response{"error": err.Error()}
	}
	// Keep cancellation without exposing parent services, request state
	// or the ability to recursively copy a child.
	child, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	raw, err := c.Eval(child, "GuestProcess.run_copy", "(fork)", true)
	status := 0
	if err != nil {
		var exit *base.WasiExitError
		if errors.As(err, &exit) {
			status = int(exit.Code)
		} else {
			return response{"error": err.Error(), "stderr": stderr.String()}
		}
	} else if len(raw) == 0 {
		return response{"error": "no result"}
	} else if raw[0] == 'e' {
		stderr.WriteString(raw[1:])
		status = 1
	} else if raw[0] == 'x' {
		status, err = strconv.Atoi(raw[1:])
		if err != nil {
			return response{"error": "invalid child exit status"}
		}
	} else if raw[0] != 'v' {
		return response{"error": "invalid child result"}
	}
	return response{"status": status, "stdout": []byte(out.String()), "stderr": []byte(stderr.String())}
}
