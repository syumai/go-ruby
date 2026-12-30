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
	// A suspended call returns Limit plus its payload length. A rejected
	// nested invocation must leave the original continuation intact.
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
