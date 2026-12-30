package ext

import "sync"

// Gate serializes access to a native SDK state. Linked instances share
// one gate. Each private shared library has its own gate.
type Gate struct {
	mu    sync.Mutex
	owner *guarded
}

type guarded struct {
	g *Gate
	m Module
}

func (g *Gate) Wrap(m Module) Module { return &guarded{g, m} }

func (a *guarded) Invoke(index int32, in, out []byte) int32 {
	g := a.g
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.owner != nil && (g.owner != a || index < 0) {
		return -1
	}
	n := a.m.Invoke(index, in, out)
	// Protocols 5 and 6 suspend the whole module. Protocol 7 keeps
	// continuations on the VM stack and returns ordinary lengths.
	if index >= 0 && n > Limit && n <= 2*Limit {
		g.owner = a
		return n - Limit
	}
	if n != -3 {
		g.owner = nil
	}
	return n
}

func (a *guarded) Close() {
	g := a.g
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.owner == a {
		a.m.Invoke(-2, nil, nil)
		g.owner = nil
	}
	a.m.Close()
}

// Interrupt signals cooperative native methods. The reactor waits for
// this call to finish before releasing any module. Taking the execution
// lock here would deadlock a method waiting for cancellation.
func (s Set) Interrupt() {
	for _, inst := range s {
		if a, ok := inst.module.(*guarded); ok {
			if m, ok := a.m.(interface{ Interrupt() }); ok {
				m.Interrupt()
			}
		}
	}
}
