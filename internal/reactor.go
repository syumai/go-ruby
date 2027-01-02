package internal

import (
	"context"
	"errors"
	"fmt"

	"github.com/syumai/rubywasm2go"
	"github.com/syumai/rubywasm2go/base"
)

type Reactor struct {
	forkEnabled bool
	m           *Module
	wasi        *base.WasiStubs
	files       base.FS
	handle      uint64
	mapping     []byte
}
type Config = base.WASIConfig

func (r *Reactor) Release() {
	if r.m != nil {
		wasm2go.ReleaseMemory(r.m.g)
	}
	if r.mapping != nil {
		base.UnmapMemory(r.mapping)
	}
	if r.wasi != nil {
		r.wasi.CloseAll()
	}
	if r.files != nil {
		r.files.Close()
	}
	*r = Reactor{}
}

func (r *Reactor) call(ctx context.Context, fn func() (string, error)) (result string, err error) {
	if err = ctx.Err(); err != nil {
		return
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("Ruby guest trap: %v", p)
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	}()
	if guest, ok := r.files.(*guestFS); ok {
		if x, ok := ctx.Value(exchangeKey{}).(*exchange); ok {
			borrowed := *x
			guest.x = &borrowed
			defer func() { guest.x = nil; borrowed.in = nil; borrowed.out = nil }()
		}
		guest.fcntl = r.fcntl
		defer func() { guest.fcntl = nil }()
		guest.tryFlock = r.tryFlock
		defer func() { guest.tryFlock = nil }()
		guest.tcp.ctx = ctx
		defer func() { guest.tcp.ctx = nil }()
		if r.forkEnabled {
			ctx = context.WithValue(ctx, forkKey{}, r)
		}
		guest.db.ctx = ctx
		defer func() { guest.db.ctx = nil }()
	}
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		r.m.g.Interrupt()
		if guest, ok := r.files.(*guestFS); ok {
			guest.linked.Interrupt()
		}
	})
	defer func() {
		if !stop() {
			<-done
		}
	}()
	return fn()
}

func (r *Reactor) Open(ctx context.Context, cfg Config, maxBytes uint64) error {
	r.captureChildFiles(ctx)
	cfg.FS = r.files
	r.wasi = base.NewWASI(cfg)
	r.m = &Module{g: wasm2go.NewWithWASI(r.wasi)}
	if maxBytes == 0 {
		maxBytes = 256 << 20
	}
	// Honor the maximum declared by the linked reactor before applying a smaller per-VM cap.
	if maxBytes > r.m.g.MaxMem || maxBytes < uint64(len(wasm2go.Memory(r.m.g))) {
		return fmt.Errorf("linear memory limit %d outside reactor range %d..%d", maxBytes, len(wasm2go.Memory(r.m.g)), r.m.g.MaxMem)
	}
	wasm2go.SetMaxMemory(r.m.g, maxBytes)
	_, err := r.call(ctx, func() (string, error) {
		wasm2go.Initialize(r.m.g)
		wasm2go.WasmInit(r.m.g)
		resp, err := r.m.invoke(0, 2, nil, wasm2go.Inv_0_2)
		if err != nil {
			return "", err
		}
		if err = pbExtractError(resp); err != nil {
			return "", err
		}
		r.handle = readScalarAtField(resp, 1, (*pbReader).readUint64)
		if r.handle == 0 {
			return "", errors.New("Ruby startup failed")
		}
		return "", nil
	})
	return err
}

func (r *Reactor) Eval(ctx context.Context, code, file string, script bool) (string, error) {
	var mode uint64
	if script {
		mode = 1
	}
	return r.evaluate(ctx, code, file, mode)
}

func (r *Reactor) evaluate(ctx context.Context, code, file string, mode uint64) (string, error) {
	return r.call(ctx, func() (string, error) {
		req := pbAppendUint64(nil, 1, r.handle)
		req = pbAppendString(req, 2, code)
		req = pbAppendString(req, 3, file)
		if mode != 0 {
			req = pbAppendUint64(req, 4, mode)
		}
		return frame(r.m.invoke(0, 1, req, wasm2go.Inv_0_1))
	})
}

func (r *Reactor) Close(ctx context.Context) (string, error) {
	return r.call(ctx, func() (string, error) {
		return frame(r.m.invoke(0, 0, pbAppendUint64(nil, 1, r.handle), wasm2go.Inv_0_0))
	})
}

func frame(resp []byte, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if err = pbExtractError(resp); err != nil {
		return "", err
	}
	return readScalarAtField(resp, 1, (*pbReader).readString), nil
}
