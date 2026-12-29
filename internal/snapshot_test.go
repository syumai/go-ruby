package internal

import (
	"github.com/syumai/rubywasm2go"
	"github.com/syumai/rubywasm2go/base"
	"strings"
	"testing"
)

// Probe only. A linear-memory snapshot cannot duplicate a host file
// descriptor, a native pointer, or the intent behind an at_exit hook.
func TestReactorSnapshot(t *testing.T) {
	var src Reactor
	if err := src.Mount(nil); err != nil {
		t.Fatal(err)
	}
	defer src.Release()
	if err := src.Open(t.Context(), Config{}, 0); err != nil {
		t.Fatal(err)
	}
	eval := func(r *Reactor, code string) string {
		frame, err := r.Eval(t.Context(), code, "(snapshot)", false)
		if err != nil {
			t.Fatal(err)
		}
		return frame
	}
	t.Log(eval(&src, `rand; $counter=0; $app=-> { $counter+=1 }; $f=File.open('/tmp/probe','w'); at_exit { puts 'hook' }; :ready`))
	clone := func() *Reactor {
		r := new(Reactor)
		if err := r.Mount(nil); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(r.Release)
		r.wasi = base.NewWASI(Config{FS: r.files})
		m := src.m.g
		size := m.MemSize.Load()
		mem := make([]byte, 64<<20)
		copy(mem, wasm2go.Memory(m)[:size])
		r.m = &Module{g: wasm2go.NewFromSnapshot(r.wasi, mem, size, base.SaveGlobals(m))}
		r.handle = src.handle
		return r
	}
	a, b := clone(), clone()
	for _, r := range []*Reactor{a, b} {
		result := eval(r, `raise unless $app.call==1; 'counter-ok'`)
		if !strings.Contains(result, "counter-ok") {
			t.Fatal(result)
		}
	}
	t.Log("PRNG", eval(a, "rand"), eval(b, "rand"))
	t.Log("clock", eval(a, "Time.now.to_f"), eval(b, "Time.now.to_f"))
	t.Log("descriptor", eval(a, "$f.syswrite('x')"))
	a.m.g.Interrupt()
	if got := eval(b, "$app.call == 2 ? 'alive' : 'bad'"); !strings.Contains(got, "alive") {
		t.Fatal(got)
	}
	for _, r := range []*Reactor{b, &src} {
		frame, err := r.Close(t.Context())
		t.Log("close", frame, err)
	}
}
