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

type forkChild struct {
	Reactor
	out, stderr bytes.Buffer
}

// copyGuest runs synchronously while the parent is suspended. Inherit only
// the guest memory filesystem and its open descriptors. Service files,
// request state and native extension instances belong to a single VM.
func (r *Reactor) copyGuest() (*forkChild, error) {
	mem, ok := r.files.(*guestFS).FS.(*base.MemFS)
	if !ok {
		return nil, errors.New("fork requires an in-memory guest filesystem")
	}
	g := &guestFS{FS: mem, transport: base.NewMemFS()}
	c := &forkChild{}
	c.files = g
	if _, err := g.linked.Open(); err != nil {
		c.Release()
		return nil, err
	}
	m := r.m.g
	src := wasm2go.Memory(m)[:m.MemSize.Load()]
	cfg := Config{FS: g, Stdout: &c.out, Stderr: &c.stderr}
	if err := c.restoreMemory(r.wasi.NewMemChild(cfg, mem), src, base.SaveGlobals(m), r.handle, m.MaxMem); err != nil {
		c.Release()
		return nil, err
	}
	return c, nil
}

func (c *forkChild) run(ctx context.Context, relay *childRelay) response {
	defer c.Release()
	child, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	child, finish := WithChild(context.WithValue(child, parentKey{}, relay), nil)
	defer finish()
	// Mode 2 permits a copied at_exit handler to invoke the saved block.
	raw, err := c.evaluate(child, "GuestProcess.run_copy", "(fork)", 2)
	status := 0
	if err != nil {
		var exit *base.WasiExitError
		if errors.As(err, &exit) {
			status = int(exit.Code)
		} else {
			return response{"error": err.Error(), "stderr": c.stderr.String()}
		}
	} else if len(raw) == 0 {
		return response{"error": "no result"}
	} else if raw[0] == 'e' {
		c.stderr.WriteString(raw[1:])
		status = 1
	} else if raw[0] == 'x' {
		status, err = strconv.Atoi(raw[1:])
		if err != nil {
			return response{"error": "invalid child exit status"}
		}
	} else if raw[0] != 'v' {
		return response{"error": "invalid child result"}
	}
	return response{"status": status, "stdout": []byte(c.out.String()), "stderr": []byte(c.stderr.String())}
}
