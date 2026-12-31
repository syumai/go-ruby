package internal

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/syumai/rubywasm2go"
	"github.com/syumai/rubywasm2go/base"
)

// Image captures the CRuby or verified Rack boot boundary. Never snapshot user code,
// host descriptors, application files or extension state.
type Image struct {
	memory        []byte
	globals       []uint64
	handle, limit uint64
}

func BootImage(ctx context.Context, env []string, limit uint64, rack fs.FS) (*Image, error) {
	for _, v := range env {
		if strings.HasPrefix(v, "RUBYOPT=") || strings.HasPrefix(v, "RUBYLIB=") {
			return nil, errors.New("snapshot excludes Ruby startup overrides")
		}
	}
	var src Reactor
	defer src.Release()
	if err := src.mount(nil, false); err != nil {
		return nil, err
	}
	if err := src.Open(ctx, Config{Env: env}, limit); err != nil {
		return nil, err
	}
	if rack != nil {
		if err := src.preloadRack(ctx, rack); err != nil {
			return nil, err
		}
	}
	m := src.m.g
	size := m.MemSize.Load()
	return &Image{memory: append([]byte(nil), wasm2go.Memory(m)[:size]...), globals: base.SaveGlobals(m), handle: src.handle, limit: m.MaxMem}, nil
}

func (r *Reactor) Restore(ctx context.Context, cfg Config, img *Image) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if img == nil || img.handle == 0 || uint64(len(img.memory)) > img.limit {
		return errors.New("invalid CRuby boot image")
	}
	cfg.FS = r.files
	return r.restoreMemory(base.NewWASI(cfg), img.memory, img.globals, img.handle, img.limit)
}

// restoreMemory copies src synchronously. Only boot images may retain a
// snapshot. A guest fork borrows src while its parent is suspended.
func (r *Reactor) restoreMemory(wasi *base.WasiStubs, src []byte, globals []uint64, handle, limit uint64) error {
	r.wasi = wasi
	memory, err := base.MapMemory(int(limit))
	if err != nil {
		return fmt.Errorf("map CRuby snapshot: %w", err)
	}
	r.mapping = memory
	copy(memory, src)
	r.m = &Module{g: wasm2go.NewFromSnapshot(r.wasi, memory, uint64(len(src)), globals)}
	r.handle = handle
	return nil
}
