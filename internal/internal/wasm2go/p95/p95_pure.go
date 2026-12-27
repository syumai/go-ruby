package p95

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p85"
	"unsafe"
)

func Fn97(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, v, w, x, y, d, z, A, B, C, e, c, k, l, D int32
	var E, F, G, H, I, J, f, K, q, L, N, g, O, h, P, Q int32
	var r, R, s, S, t, T, U, V, W, X, n, o, p, Y, Z, aa int32
	var ab, ac, ad, i, ae, af, ag int32
	j = 0
	u = m.G1
	if u == 2 {
		goto d
	}
	e = l0
	c = l1
	k = j
	l = j
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	f = j
g:
	K = m.G1
	q = 0
	if base.B2i32(K == q)|base.B2i32(f == q) != 0 {
		goto h
	}
	g = k
i:
	O = m.G1
	if O != 0 {
		goto j
	}
	h = base.B2i32(c&-3 == 0)
k:
	P = m.G1
	if P == 0 {
		goto l
	}
m:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
a:
	U = m.G1
	if U == 0 {
		goto o
	}
c:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = z
	c = A
	k = C
	l = B
	goto e
b:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
	m.StepsLeft = b
	return 0
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	f = J
	goto g
h:
	m.StepsLeft = b - 1
	L = Fn2338(m, e, 17127016)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		n = k
		o = l
		p = 0
		goto b
	}
	g = L
	goto i
j:
	h = l
	goto k
l:
	if h != 0 {
		goto a
	}
	if c&3 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 8 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&32768 == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	s = R
t:
	if s == 0 {
		goto a
	}
	goto m
s:
	s = int32(uint32(r)>>16) & 15
	goto t
n:
	m.StepsLeft = b - 1
	Fn2848(m, c, 111, g)
	a = m.M
	b = m.StepsLeft
	t = 1
	T = m.G1
	if T == t {
		n = g
		o = h
		p = t
		goto b
	}
	goto a
o:
	m.StepsLeft = b
	return e
p:
	m.StepsLeft = b - 1
	Fn2314(m, c, 8)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		n = g
		o = h
		p = 2
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn149(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, u, v, w, x, o, y, z, c, p, A, B, C, D, E int32
	var F, G, d, H, I, h, J, q, K, L, N, i, O, r, P, Q int32
	var R, j, S, T, U, V, k, W, X, Y, Z, l, aa, ab, e, f int32
	var g, ac, ad, ae, af, ag, ah, s, ai, aj, ak int32
	n = 0
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	p = n
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	d = n
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	h = p
h:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(d == q) != 0 {
		goto i
	}
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	i = h
l:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	j = i
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	k = j
t:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	Y = m.G1
	if Y == 0 {
		goto w
	}
	l = c
x:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = y
	p = z
	goto d
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	m.StepsLeft = b
	return
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn2688(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = N
	goto l
m:
	m.StepsLeft = b - 1
	Fn2688(m, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	P = m.G1
	if P == r {
		e = c
		f = i
		g = r
		goto a
	}
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn2688(m, j)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = V
	goto t
u:
	m.StepsLeft = b - 1
	Fn2688(m, k)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = Z
	goto x
y:
	m.StepsLeft = b - 1
	Fn2688(m, l)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		e = l
		f = k
		g = 4
		goto a
	}
	goto b
	goto b
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, x, y, z, A, B, i, C, D, E, c, j, d, F, G, H int32
	var I, J, K, L, e, N, O, r, s, P, t, Q, u, R, S, k int32
	var T, f, U, V, g, W, X, v, Y, l, Z, h, aa, w, ab, ac int32
	var n, o, ad, ae, af, ag, ah, ai, p, aj, ak, al int32
	q = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
	j = l1
	d = l2
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	e = q
f:
	N = m.G1
	O = m.G1
	if O != 0 {
		goto g
	}
	r = base.B2i32(c < 0)
h:
	if r != 0 {
		goto i
	}
	s = 1
j:
	if s == 0 {
		h = c
		goto b
	}
	P = m.G1
	if c != 0 {
		goto k
	}
	t = 1
l:
	if t != 0 {
		goto m
	}
	f = c
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	g = f
p:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	l = g
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
	h = l
b:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
u:
	ac = m.G1
	if ac == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = C
	j = D
	d = E
	goto d
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	m.StepsLeft = b
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	e = L
	goto f
g:
	r = q
	goto h
i:
	s = N
	goto j
k:
	t = P
	goto l
m:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(e == u) != 0 {
		goto w
	}
	k = c
x:
	T = m.G1
	if T == 0 {
		goto y
	}
	f = k
	goto n
w:
	m.StepsLeft = b - 1
	R = Fn239(m, d, 3)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		n = c
		o = 0
		goto a
	}
	k = R
	goto x
y:
	m.StepsLeft = b
	return k
o:
	if f != 1 {
		h = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	g = V
	goto p
q:
	m.StepsLeft = b - 1
	X = Fn239(m, d, g)
	a = m.M
	b = m.StepsLeft
	v = 1
	Y = m.G1
	if Y == v {
		n = g
		o = v
		goto a
	}
	l = X
	goto r
s:
	m.StepsLeft = b
	return l
t:
	w = 1
	m.StepsLeft = b - 1
	Fn6149(m, h, 0, w)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == w {
		n = h
		o = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, j, D, E, F, c, k, q, G, H, I int32
	var J, K, L, N, e, O, P, r, d, s, Q, R, t, f, S, u int32
	var v, T, U, g, V, W, w, X, l, Y, h, Z, x, aa, ab, n int32
	var o, ac, ad, ae, af, ag, ah, p, ai, aj, ak int32
	i = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	k = l2
	q = i
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	e = i
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	d = q
	s = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	f = c
j:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(e == u) != 0 {
		goto k
	}
	g = f
l:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	l = g
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
	h = l
b:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = D
	k = E
	q = F
	goto d
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = b
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	e = N
	goto f
g:
	P = m.G0
	r = P - 16
	m.G0 = r
	d = r
	s = base.B2i32(c < 0)
	goto h
i:
	if s != 0 {
		h = c
		goto b
	}
	if c != 0 {
		goto s
	}
	t = 3
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	f = t
	goto j
s:
	if c != 1 {
		h = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = R
	goto t
k:
	v = 1
	m.StepsLeft = b - 1
	T = Fn6295(m, f, 42, v, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == v {
		n = f
		o = 0
		goto a
	}
	g = T
	goto l
m:
	m.StepsLeft = b - 1
	W = Fn244(m, k, g)
	a = m.M
	b = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		n = g
		o = w
		goto a
	}
	l = W
	goto n
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
p:
	x = 1
	m.StepsLeft = b - 1
	Fn6149(m, h, 0, x)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == x {
		n = h
		o = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn284(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, z, A, B, C, D, j, E, F, e, k, G, f, H, I, J int32
	var K, L, N, O, P, l, Q, R, b, S, g, n, T, U, d, o int32
	var p, h, q, r, s, t, u, v, w, x, V, W, X, Y, Z, aa int32
	var y, ab, ac, ad int32
	i = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	e = l0
	k = i
b:
	G = m.G1
	if G != 0 {
		goto c
	}
	f = 1
d:
	H = m.G1
	I = m.G1
	if I == 2 {
		goto e
	}
	l = i
f:
	if base.B2i32(H == 0)|base.B2i32(l == 0) != 0 {
		goto g
	}
	b = e
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	m.StepsLeft = c
	return 0
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = E
	k = F
	goto b
c:
	f = k
	goto d
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = P
	goto f
g:
	m.StepsLeft = c - 1
	Q = Fn2338(m, e, 17127700)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&128 != 0 {
		goto k
	}
	x = f
l:
	m.StepsLeft = c
	return x
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g&8 == 0 {
		goto m
	}
	w = n
n:
	x = int32(uint32(w)>>11)&62 | 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = g | 8
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = T + U
	o = 86400
	if 86399 < uint32(d) {
		goto o
	}
	p = d
p:
	if d < 0 {
		goto q
	}
	h = p
r:
	q = 3600
	r = base.I32_div_s(h, q)
	s = h - r*q
	t = 60
	u = base.I32_div_s(base.I32_extend16_s(s), t)
	v = n&66977792 | r<<12 | base.I32_extend16_s(s-u*t) | base.I32_extend16_s(u)<<6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = v
	goto n
o:
	p = d - o
	goto p
q:
	h = d + o
	goto r
}
func Fn376(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, bj, bk, bl, bm, bn, y, bo, bp, bq, br, b, aa, z, ab, bs int32
	var bt, bu, bv, bw, bx, by, n, bz, aw, ac, bA, bB, bC, bD, bE, ad int32
	var bF, bG, bH, d, ax, ay, bI, bJ, bK, bL, bM, bN, bO, ae, bP, az int32
	var g, o, bQ, bR, A, af, B, aA, bS, C, bT, bU, bV, D, E, F int32
	var bW, aB, bX, bY, aC, p, h, q, bZ, aD, aE, aF, b0, b1, ag, b2 int32
	var aG, b3, b4, aH, aI, aJ, aK, b5, b6, b7, b8, b9, ca, ah, cb, cc int32
	var cd, aL, ce, r, cf, aM, ai, cg, ch, ci, cj, ck, aj, cl, cm, cn int32
	var e, aN, aO, co, cp, cq, cr, cs, ct, cu, ak, cv, aP, i, s, cw int32
	var cx, G, al, H, aQ, cy, I, cz, cA, cB, J, K, L, cC, aR, cD int32
	var cE, aS, t, j, u, cF, aT, aU, aV, cG, cH, am, cI, aW, cJ, cK int32
	var aX, aY, aZ, a0, cL, cM, cN, cO, cP, cQ, an, cR, cS, cT, a1, a2 int32
	var cU, N, cV, ao, cW, cX, cY, cZ, c0, ap, c1, c2, c3, f, a3, a4 int32
	var c4, c5, c6, c7, c8, c9, da, aq, db, a5, k, v, dc, dd, O, ar int32
	var P, a6, de, Q, df, dg, dh, R, S, T, di, a7, dj, dk, a8, w int32
	var l, x, dl, a9, ba, bb, dm, dn, as, do, bc, dp, dq, bd, be, bf int32
	var bg, dr, ds, dt, du, dv, dw, at, dx, dy, dz, bh, dA, au, dB, dC int32
	var bi, av, dD, dE, dF, U, V, W, X, dG, dH, dI, dJ, dK, dL, Y int32
	var dM, dN, dO int32
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto k
	}
	b = l0
	aa = l1
	z = Z
	ab = Z
l:
	bs = m.G1
	if bs == 2 {
		goto m
	}
	n = Z
n:
	bz = m.G1
	aw = 0
	if base.B2i32(bz == aw)|base.B2i32(n == aw) != 0 {
		goto o
	}
	r = ab
p:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	N = z
r:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	au = b
t:
	dB = m.G1
	if dB == 0 {
		goto u
	}
	av = N
v:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
x:
	dF = m.G1
	if dF == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = bo
	aa = br
	z = bp
	ab = bq
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = X
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	m.StepsLeft = c
	return 0
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	n = by
	goto n
o:
	ac = 0
	bA = m.G1
	if bA == 2 {
		goto z
	}
	d = 1
	ax = ac
	ay = ac
A:
	bI = m.G1
	if bI == 2 {
		goto B
	}
	ae = ac
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	g = ax
	o = ay
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	D = d
	E = g
	F = o
G:
	bW = m.G1
	aB = 0
	if base.B2i32(bW == aB)|base.B2i32(ae == aB) != 0 {
		goto H
	}
	aC = E
I:
	p = D
	h = aC
	q = F
b:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	aD = p
	aE = h
	aF = q
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	ag = aD
M:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(ae == 1) != 0 {
		goto N
	}
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		U = b
		V = z
		W = ab
		X = 0
		goto a
	}
	r = aL
	goto p
z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = bF
	ax = bH
	ay = bG
	goto A
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aK
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aI
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	aL = 0
	goto e
B:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ae = bO
	goto C
D:
	az = 2
	g = az
	o = base.B2i32(b == az)
	goto E
F:
	if o != 0 {
		p = d
		h = g
		q = o
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bR == 0 {
		aD = d
		aE = g
		aF = o
		goto K
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if A <= d {
		p = d
		h = g
		q = A
		goto b
	}
	if d < 0 {
		goto Q
	}
	B = d
R:
	aA = 2
	bS = *(*int32)(unsafe.Add(a, uint32(b+24)))
	C = *(*int32)(unsafe.Add(a, uint32(bS+B<<(uint(aA)%32))))
	if C == -1 {
		p = B
		h = aA
		q = C
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+B<<2)))
	D = bV - C
	E = bT
	F = C
	goto G
Q:
	af = d + A
	if af <= 0 {
		p = af
		h = g
		q = A
		goto b
	}
	B = af
	goto R
H:
	m.StepsLeft = c - 1
	bX = Fn5304(m, E, F, D)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aH = D
		aI = E
		aJ = F
		aK = 0
		goto f
	}
	aC = bX
	goto I
J:
	aL = h
	goto e
L:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = b1
	goto M
N:
	m.StepsLeft = c - 1
	Fn2311(m, ag, 16876968, 0)
	a = m.M
	c = m.StepsLeft
	aG = 1
	b3 = m.G1
	if b3 == aG {
		aH = ag
		aI = aE
		aJ = aF
		aK = aG
		goto f
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aM = 2
	ai = 0
	cg = m.G1
	if cg == aM {
		goto S
	}
	e = aM
	aN = ai
	aO = ai
T:
	co = m.G1
	if co == 2 {
		goto U
	}
	ak = ai
V:
	cv = m.G1
	if cv == 0 {
		goto W
	}
	i = aN
	s = aO
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
	J = e
	K = i
	L = s
Z:
	cC = m.G1
	aR = 0
	if base.B2i32(cC == aR)|base.B2i32(ak == aR) != 0 {
		goto aa
	}
	aS = K
ab:
	t = J
	j = aS
	u = L
c:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	aT = t
	aU = j
	aV = u
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
	am = aT
af:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ak == 1) != 0 {
		goto ag
	}
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = 1
	cU = m.G1
	if cU == a2 {
		U = b
		V = z
		W = r
		X = a2
		goto a
	}
	N = a1
	goto r
S:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	cm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e = cl
	aN = cn
	aO = cm
	goto T
h:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = a0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aY
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	a1 = 0
	goto g
U:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ak = cu
	goto V
W:
	aP = 2
	i = aP
	s = base.B2i32(b == aP)
	goto X
Y:
	if s != 0 {
		t = e
		j = i
		u = s
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cx == 0 {
		aT = e
		aU = i
		aV = s
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if G <= e {
		t = e
		j = i
		u = G
		goto c
	}
	if e < 0 {
		goto aj
	}
	H = e
ak:
	aQ = 2
	cy = *(*int32)(unsafe.Add(a, uint32(b+24)))
	I = *(*int32)(unsafe.Add(a, uint32(cy+H<<(uint(aQ)%32))))
	if I == -1 {
		t = H
		j = aQ
		u = I
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+H<<2)))
	J = cB - I
	K = cz
	L = I
	goto Z
aj:
	al = e + G
	if al <= 0 {
		t = al
		j = i
		u = G
		goto c
	}
	H = al
	goto ak
aa:
	m.StepsLeft = c - 1
	cD = Fn5304(m, K, L, J)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aX = J
		aY = K
		aZ = L
		a0 = 0
		goto h
	}
	aS = cD
	goto ab
ac:
	a1 = j
	goto g
ae:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	am = cH
	goto af
ag:
	m.StepsLeft = c - 1
	Fn2311(m, am, 16876968, 0)
	a = m.M
	c = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		aX = am
		aY = aU
		aZ = aV
		a0 = aW
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = 0
	cW = m.G1
	if cW == 2 {
		goto al
	}
	f = 3
	a3 = ao
	a4 = ao
am:
	c4 = m.G1
	if c4 == 2 {
		goto an
	}
	aq = ao
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	k = a3
	v = a4
aq:
	dc = m.G1
	if dc == 0 {
		goto ar
	}
	R = f
	S = k
	T = v
as:
	di = m.G1
	a7 = 0
	if base.B2i32(di == a7)|base.B2i32(aq == a7) != 0 {
		goto at
	}
	a8 = S
au:
	w = R
	l = a8
	x = T
d:
	dl = m.G1
	if dl == 0 {
		goto av
	}
	a9 = w
	ba = l
	bb = x
aw:
	dm = m.G1
	if dm == 0 {
		goto ax
	}
	as = a9
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aq == 1) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		U = b
		V = N
		W = r
		X = 2
		goto a
	}
	au = bh
	goto t
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = c1
	a3 = c3
	a4 = c2
	goto am
j:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bg
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bd
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = be
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	bh = 0
	goto i
an:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aq = da
	goto ao
ap:
	a5 = 2
	k = a5
	v = base.B2i32(b == a5)
	goto aq
ar:
	if v != 0 {
		w = f
		l = k
		x = v
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if dd == 0 {
		a9 = f
		ba = k
		bb = v
		goto aw
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if O <= f {
		w = f
		l = k
		x = O
		goto d
	}
	if f < 0 {
		goto aC
	}
	P = f
aD:
	a6 = 2
	de = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(de+P<<(uint(a6)%32))))
	if Q == -1 {
		w = P
		l = a6
		x = Q
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+P<<2)))
	R = dh - Q
	S = df
	T = Q
	goto as
aC:
	ar = f + O
	if ar <= 0 {
		w = ar
		l = k
		x = O
		goto d
	}
	P = ar
	goto aD
at:
	m.StepsLeft = c - 1
	dj = Fn5304(m, S, T, R)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bd = R
		be = S
		bf = T
		bg = 0
		goto j
	}
	a8 = dj
	goto au
av:
	bh = l
	goto i
ax:
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	as = dn
	goto ay
az:
	m.StepsLeft = c - 1
	Fn2311(m, as, 16876968, 0)
	a = m.M
	c = m.StepsLeft
	bc = 1
	dp = m.G1
	if dp == bc {
		bd = as
		be = ba
		bf = bb
		bg = bc
		goto j
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = c - 1
	dC = Fn395(m, N)
	a = m.M
	c = m.StepsLeft
	bi = 1
	av = dC<<(uint(bi)%32) | bi
	goto v
w:
	m.StepsLeft = c - 1
	Fn398(m, aa, au, av, r, 0)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		U = au
		V = av
		W = r
		X = 3
		goto a
	}
	goto x
y:
	m.StepsLeft = c
	return 1
}
func Fn377(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, bj, bk, bl, bm, bn, y, bo, bp, bq, br, b, aa, ab, z, bs int32
	var bt, bu, bv, bw, bx, by, n, bz, aw, ac, bA, bB, bC, bD, bE, ad int32
	var bF, bG, bH, d, ax, ay, bI, bJ, bK, bL, bM, bN, bO, ae, bP, az int32
	var g, o, bQ, bR, A, af, B, aA, bS, C, bT, bU, bV, D, E, F int32
	var bW, aB, bX, bY, aC, p, h, q, bZ, aD, aE, aF, b0, b1, ag, b2 int32
	var aG, b3, b4, aH, aI, aJ, aK, b5, b6, b7, b8, b9, ca, ah, cb, cc int32
	var cd, aL, ce, r, cf, aM, ai, cg, ch, ci, cj, ck, aj, cl, cm, cn int32
	var e, aN, aO, co, cp, cq, cr, cs, ct, cu, ak, cv, aP, i, s, cw int32
	var cx, G, al, H, aQ, cy, I, cz, cA, cB, J, K, L, cC, aR, cD int32
	var cE, aS, t, j, u, cF, aT, aU, aV, cG, cH, am, cI, aW, cJ, cK int32
	var aX, aY, aZ, a0, cL, cM, cN, cO, cP, cQ, an, cR, cS, cT, a1, a2 int32
	var cU, N, cV, ao, cW, cX, cY, cZ, c0, ap, c1, c2, c3, f, a3, a4 int32
	var c4, c5, c6, c7, c8, c9, da, aq, db, a5, k, v, dc, dd, O, ar int32
	var P, a6, de, Q, df, dg, dh, R, S, T, di, a7, dj, dk, a8, w int32
	var l, x, dl, a9, ba, bb, dm, dn, as, do, bc, dp, dq, bd, be, bf int32
	var bg, dr, ds, dt, du, dv, dw, at, dx, dy, dz, bh, dA, au, dB, dC int32
	var bi, av, dD, dE, dF, U, V, W, X, dG, dH, dI, dJ, dK, dL, Y int32
	var dM, dN, dO int32
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto k
	}
	b = l0
	aa = l1
	ab = Z
	z = Z
l:
	bs = m.G1
	if bs == 2 {
		goto m
	}
	n = Z
n:
	bz = m.G1
	aw = 0
	if base.B2i32(bz == aw)|base.B2i32(n == aw) != 0 {
		goto o
	}
	r = ab
p:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	N = z
r:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	au = b
t:
	dB = m.G1
	if dB == 0 {
		goto u
	}
	av = r
v:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
x:
	dF = m.G1
	if dF == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = bo
	aa = br
	ab = bp
	z = bq
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = X
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	m.StepsLeft = c
	return 0
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	n = by
	goto n
o:
	ac = 0
	bA = m.G1
	if bA == 2 {
		goto z
	}
	d = 1
	ax = ac
	ay = ac
A:
	bI = m.G1
	if bI == 2 {
		goto B
	}
	ae = ac
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	g = ax
	o = ay
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	D = d
	E = g
	F = o
G:
	bW = m.G1
	aB = 0
	if base.B2i32(bW == aB)|base.B2i32(ae == aB) != 0 {
		goto H
	}
	aC = E
I:
	p = D
	h = aC
	q = F
b:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	aD = p
	aE = h
	aF = q
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	ag = aD
M:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(ae == 1) != 0 {
		goto N
	}
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		U = b
		V = ab
		W = z
		X = 0
		goto a
	}
	r = aL
	goto p
z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = bF
	ax = bH
	ay = bG
	goto A
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aK
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aI
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	aL = 0
	goto e
B:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ae = bO
	goto C
D:
	az = 2
	g = az
	o = base.B2i32(b == az)
	goto E
F:
	if o != 0 {
		p = d
		h = g
		q = o
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bR == 0 {
		aD = d
		aE = g
		aF = o
		goto K
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if A <= d {
		p = d
		h = g
		q = A
		goto b
	}
	if d < 0 {
		goto Q
	}
	B = d
R:
	aA = 2
	bS = *(*int32)(unsafe.Add(a, uint32(b+24)))
	C = *(*int32)(unsafe.Add(a, uint32(bS+B<<(uint(aA)%32))))
	if C == -1 {
		p = B
		h = aA
		q = C
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+B<<2)))
	D = bV - C
	E = bT
	F = C
	goto G
Q:
	af = d + A
	if af <= 0 {
		p = af
		h = g
		q = A
		goto b
	}
	B = af
	goto R
H:
	m.StepsLeft = c - 1
	bX = Fn5304(m, E, F, D)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aH = D
		aI = E
		aJ = F
		aK = 0
		goto f
	}
	aC = bX
	goto I
J:
	aL = h
	goto e
L:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = b1
	goto M
N:
	m.StepsLeft = c - 1
	Fn2311(m, ag, 16876968, 0)
	a = m.M
	c = m.StepsLeft
	aG = 1
	b3 = m.G1
	if b3 == aG {
		aH = ag
		aI = aE
		aJ = aF
		aK = aG
		goto f
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aM = 2
	ai = 0
	cg = m.G1
	if cg == aM {
		goto S
	}
	e = aM
	aN = ai
	aO = ai
T:
	co = m.G1
	if co == 2 {
		goto U
	}
	ak = ai
V:
	cv = m.G1
	if cv == 0 {
		goto W
	}
	i = aN
	s = aO
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
	J = e
	K = i
	L = s
Z:
	cC = m.G1
	aR = 0
	if base.B2i32(cC == aR)|base.B2i32(ak == aR) != 0 {
		goto aa
	}
	aS = K
ab:
	t = J
	j = aS
	u = L
c:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	aT = t
	aU = j
	aV = u
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
	am = aT
af:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ak == 1) != 0 {
		goto ag
	}
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = 1
	cU = m.G1
	if cU == a2 {
		U = b
		V = r
		W = z
		X = a2
		goto a
	}
	N = a1
	goto r
S:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	cm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e = cl
	aN = cn
	aO = cm
	goto T
h:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = a0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aY
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	a1 = 0
	goto g
U:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ak = cu
	goto V
W:
	aP = 2
	i = aP
	s = base.B2i32(b == aP)
	goto X
Y:
	if s != 0 {
		t = e
		j = i
		u = s
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cx == 0 {
		aT = e
		aU = i
		aV = s
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if G <= e {
		t = e
		j = i
		u = G
		goto c
	}
	if e < 0 {
		goto aj
	}
	H = e
ak:
	aQ = 2
	cy = *(*int32)(unsafe.Add(a, uint32(b+24)))
	I = *(*int32)(unsafe.Add(a, uint32(cy+H<<(uint(aQ)%32))))
	if I == -1 {
		t = H
		j = aQ
		u = I
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+H<<2)))
	J = cB - I
	K = cz
	L = I
	goto Z
aj:
	al = e + G
	if al <= 0 {
		t = al
		j = i
		u = G
		goto c
	}
	H = al
	goto ak
aa:
	m.StepsLeft = c - 1
	cD = Fn5304(m, K, L, J)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aX = J
		aY = K
		aZ = L
		a0 = 0
		goto h
	}
	aS = cD
	goto ab
ac:
	a1 = j
	goto g
ae:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	am = cH
	goto af
ag:
	m.StepsLeft = c - 1
	Fn2311(m, am, 16876968, 0)
	a = m.M
	c = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		aX = am
		aY = aU
		aZ = aV
		a0 = aW
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = 0
	cW = m.G1
	if cW == 2 {
		goto al
	}
	f = 3
	a3 = ao
	a4 = ao
am:
	c4 = m.G1
	if c4 == 2 {
		goto an
	}
	aq = ao
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	k = a3
	v = a4
aq:
	dc = m.G1
	if dc == 0 {
		goto ar
	}
	R = f
	S = k
	T = v
as:
	di = m.G1
	a7 = 0
	if base.B2i32(di == a7)|base.B2i32(aq == a7) != 0 {
		goto at
	}
	a8 = S
au:
	w = R
	l = a8
	x = T
d:
	dl = m.G1
	if dl == 0 {
		goto av
	}
	a9 = w
	ba = l
	bb = x
aw:
	dm = m.G1
	if dm == 0 {
		goto ax
	}
	as = a9
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aq == 1) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		U = b
		V = r
		W = N
		X = 2
		goto a
	}
	au = bh
	goto t
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = c1
	a3 = c3
	a4 = c2
	goto am
j:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bg
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bd
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = be
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	bh = 0
	goto i
an:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aq = da
	goto ao
ap:
	a5 = 2
	k = a5
	v = base.B2i32(b == a5)
	goto aq
ar:
	if v != 0 {
		w = f
		l = k
		x = v
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if dd == 0 {
		a9 = f
		ba = k
		bb = v
		goto aw
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if O <= f {
		w = f
		l = k
		x = O
		goto d
	}
	if f < 0 {
		goto aC
	}
	P = f
aD:
	a6 = 2
	de = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(de+P<<(uint(a6)%32))))
	if Q == -1 {
		w = P
		l = a6
		x = Q
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+P<<2)))
	R = dh - Q
	S = df
	T = Q
	goto as
aC:
	ar = f + O
	if ar <= 0 {
		w = ar
		l = k
		x = O
		goto d
	}
	P = ar
	goto aD
at:
	m.StepsLeft = c - 1
	dj = Fn5304(m, S, T, R)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bd = R
		be = S
		bf = T
		bg = 0
		goto j
	}
	a8 = dj
	goto au
av:
	bh = l
	goto i
ax:
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	as = dn
	goto ay
az:
	m.StepsLeft = c - 1
	Fn2311(m, as, 16876968, 0)
	a = m.M
	c = m.StepsLeft
	bc = 1
	dp = m.G1
	if dp == bc {
		bd = as
		be = ba
		bf = bb
		bg = bc
		goto j
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = c - 1
	dC = Fn395(m, r)
	a = m.M
	c = m.StepsLeft
	bi = 1
	av = dC<<(uint(bi)%32) | bi
	goto v
w:
	m.StepsLeft = c - 1
	Fn398(m, aa, au, av, N, 0)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		U = au
		V = av
		W = N
		X = 3
		goto a
	}
	goto x
y:
	m.StepsLeft = c
	return 1
}
func Fn716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, N, O, P, Q, R, q, S, T, U, f, c, r, V, W, X int32
	var Y, Z, aa, ab, e, ac, w, ad, ae, d, af, g, ag, h, ah, ai int32
	var aj, ak, al, am, x, an, ao, i, j, ap, aq, ar, as, at, au, av int32
	var y, aw, z, ax, A, ay, az, aA, B, C, aB, aC, aD, aE, aF, aG int32
	var D, aH, aI, aJ, E, aK, aL, s, aM, aN, aO, t, aP, aQ, aR, aS int32
	var aT, aU, F, aV, aW, k, l, aX, aY, aZ, a0, a1, a2, a3, G, a4 int32
	var H, a5, I, a6, a7, a8, J, K, a9, ba, bb, bc, bd, be, L, bf int32
	var bg, bh, bi, bj, n, o, p, bk, bl, bm, bn, bo, bp, u, bq, br int32
	var bs int32
	v = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	f = l0
	c = l1
	r = v
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	e = v
g:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(e == w) != 0 {
		goto h
	}
	d = f
i:
	af = m.G1
	if af != 0 {
		goto j
	}
	g = base.B2i32(c&1 == 0)
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	h = g
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	s = h
q:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	t = s
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = S
	c = U
	r = T
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = p
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn2338(m, f, 17144664)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		n = f
		o = r
		p = 0
		goto a
	}
	d = ad
	goto i
j:
	g = r
	goto k
l:
	if g != 0 {
		s = g
		goto q
	}
	h = c >> 1
	goto m
n:
	ai = m.G1
	if ai == 2 {
		goto w
	}
	i = d
	j = h
x:
	ap = m.G1
	if ap == 2 {
		goto y
	}
	y = 0
z:
	aw = m.G1
	if i != 0 {
		goto A
	}
	z = 1
B:
	if z != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
b:
	E = 1
	aK = m.G1
	if aK == E {
		n = d
		o = h
		p = E
		goto a
	}
	goto o
w:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = an
	j = ao
	goto x
F:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	goto b
y:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	y = av
	goto z
A:
	z = aw
	goto B
C:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(y == A) != 0 {
		goto G
	}
H:
	az = m.G1
	if az == 0 {
		goto I
	}
	goto D
G:
	m.StepsLeft = b - 1
	Fn7188(m, 16812370, 16875796, 538, 16789195)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto F
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	B = 2
	if 8 <= uint32(j-B) {
		goto J
	}
	C = j
K:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = C
	goto b
J:
	C = B
	goto K
p:
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b - 1
	aN = Fn3881(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		n = d
		o = s
		p = 2
		goto a
	}
	t = aN
	goto s
t:
	aQ = m.G1
	if aQ == 2 {
		goto L
	}
	k = d
	l = t
M:
	aX = m.G1
	if aX == 2 {
		goto N
	}
	G = 0
O:
	a4 = m.G1
	if k != 0 {
		goto P
	}
	H = 1
Q:
	if H != 0 {
		goto R
	}
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
c:
	bi = m.G1
	if bi == 1 {
		n = d
		o = t
		p = 3
		goto a
	}
	goto u
L:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = aV
	l = aW
	goto M
U:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	goto c
N:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	G = a3
	goto O
P:
	H = a4
	goto Q
R:
	a5 = m.G1
	I = 0
	if base.B2i32(a5 == I)|base.B2i32(G == I) != 0 {
		goto V
	}
W:
	a7 = m.G1
	if a7 == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = b - 1
	Fn7188(m, 16812370, 16875796, 538, 16789195)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	J = 2
	if 8 <= uint32(l-J) {
		goto Y
	}
	K = l
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = K
	goto c
Y:
	K = J
	goto Z
v:
	m.StepsLeft = b
	return c
}
func Fn718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, K, L, N, O, P, q, Q, R, S, f, c, r, T, U, V int32
	var W, X, Y, Z, e, aa, w, ab, ac, d, ad, g, ae, h, af, ag int32
	var ah, ai, aj, ak, x, al, am, i, j, an, ao, ap, aq, ar, as, at int32
	var y, au, z, av, A, aw, ax, ay, B, az, aA, aB, aC, aD, aE, C int32
	var aF, aG, aH, D, aI, aJ, s, aK, aL, aM, t, aN, aO, aP, aQ, aR int32
	var aS, E, aT, aU, k, l, aV, aW, aX, aY, aZ, a0, a1, F, a2, G int32
	var a3, H, a4, a5, a6, I, a7, a8, a9, ba, bb, bc, J, bd, be, bf int32
	var bg, bh, n, o, p, bi, bj, bk, bl, bm, bn, u, bo, bp, bq int32
	v = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	f = l0
	c = l1
	r = v
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	e = v
g:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(e == w) != 0 {
		goto h
	}
	d = f
i:
	ad = m.G1
	if ad != 0 {
		goto j
	}
	g = base.B2i32(c&1 == 0)
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	h = g
m:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	s = h
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	t = s
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = Q
	c = S
	r = R
	goto e
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = p
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	m.StepsLeft = b
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn2338(m, f, 17144664)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		n = f
		o = r
		p = 0
		goto a
	}
	d = ab
	goto i
j:
	g = r
	goto k
l:
	if g != 0 {
		s = g
		goto q
	}
	h = c >> 1
	goto m
n:
	ag = m.G1
	if ag == 2 {
		goto w
	}
	i = d
	j = h
x:
	an = m.G1
	if an == 2 {
		goto y
	}
	y = 0
z:
	au = m.G1
	if i != 0 {
		goto A
	}
	z = 1
B:
	if z != 0 {
		goto C
	}
D:
	ay = m.G1
	if ay == 0 {
		goto E
	}
b:
	D = 1
	aI = m.G1
	if aI == D {
		n = d
		o = h
		p = D
		goto a
	}
	goto o
w:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = al
	j = am
	goto x
F:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	goto b
y:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	y = at
	goto z
A:
	z = au
	goto B
C:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(y == A) != 0 {
		goto G
	}
H:
	ax = m.G1
	if ax == 0 {
		goto I
	}
	goto D
G:
	m.StepsLeft = b - 1
	Fn7188(m, 16812370, 16875796, 550, 16835516)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto F
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if j < 0 {
		goto J
	}
	B = j
K:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = B
	goto b
J:
	B = -1
	goto K
p:
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b - 1
	aL = Fn3881(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		n = d
		o = s
		p = 2
		goto a
	}
	t = aL
	goto s
t:
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = d
	l = t
M:
	aV = m.G1
	if aV == 2 {
		goto N
	}
	F = 0
O:
	a2 = m.G1
	if k != 0 {
		goto P
	}
	G = 1
Q:
	if G != 0 {
		goto R
	}
S:
	a6 = m.G1
	if a6 == 0 {
		goto T
	}
c:
	bg = m.G1
	if bg == 1 {
		n = d
		o = t
		p = 3
		goto a
	}
	goto u
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = aT
	l = aU
	goto M
U:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	goto c
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	F = a1
	goto O
P:
	G = a2
	goto Q
R:
	a3 = m.G1
	H = 0
	if base.B2i32(a3 == H)|base.B2i32(F == H) != 0 {
		goto V
	}
W:
	a5 = m.G1
	if a5 == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = b - 1
	Fn7188(m, 16812370, 16875796, 550, 16835516)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if l < 0 {
		goto Y
	}
	I = l
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = I
	goto c
Y:
	I = -1
	goto Z
v:
	m.StepsLeft = b
	return c
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, s, t, u, v, w, d, x, y, z, A, B, C, f, j, k int32
	var g, n, l, D, E, F, G, H, I, J, o, K, L, h, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad int64
	i = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	g = l3
	n = i
	l = i
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = i
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	h = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = x
	j = y
	k = z
	g = B
	n = C
	l = A
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = c
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	o = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(f)+172))
	h = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn3848(m, h, 19, 36)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	m.StepsLeft = c
	return b
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, f, i, j int32
	var k, g, n, E, F, G, H, I, J, K, o, L, N, h, O, p int32
	var q, P, Q, b, R, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	i = l1
	j = l2
	k = l3
	g = l4
	n = l
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	o = l
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	h = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 24
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = y
	i = z
	j = A
	k = B
	g = C
	n = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 24
	m.StepsLeft = c
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto d
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+172))
	h = N
	goto f
g:
	q = 0
	m.StepsLeft = c - 1
	P = Fn3848(m, h, q, 36)
	a = m.M
	c = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	b = P
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	m.StepsLeft = c
	return b
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	i = x
	j = y
	f = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, h, 88, 32)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22528
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, i, j int32
	var k, g, n, D, E, F, G, H, I, J, o, K, L, h, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	i = l1
	j = l2
	k = l3
	g = l4
	n = l
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = l
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	h = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = x
	i = y
	j = z
	k = A
	g = B
	n = C
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = c
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	o = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(f)+172))
	h = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn3848(m, h, 8, 36)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	m.StepsLeft = c
	return b
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	j = l1
	f = l2
	h = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	i = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	j = x
	f = y
	h = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	i = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, i, 46, 44)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11776
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ad
	m.StepsLeft = c
	return b
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	j = l1
	f = l2
	h = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	i = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	j = x
	f = y
	h = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	i = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, i, 14, 48)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 3584
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	m.StepsLeft = c
	return b
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	j = l1
	f = l2
	h = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	i = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	j = x
	f = y
	h = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	i = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, i, 15, 48)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 3840
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	m.StepsLeft = c
	return b
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	i = x
	j = y
	f = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, h, 24, 36)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 6144
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	i = x
	j = y
	f = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, h, 75, 32)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 19200
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, u, v, w, x, y, f, z, A, B, C, d, i, e, l, D int32
	var E, F, G, H, I, J, j, K, L, g, N, n, O, P, b, Q int32
	var o, R, S, T, U, p, V, q, W, r, s, X, Y, Z, aa, ab int32
	var ac, h, ad, ae, af int32
	var t, ag, ah int64
	k = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	i = l1
	e = l2
	l = k
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = k
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	g = l
g:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(j == n) != 0 {
		goto h
	}
	b = g
i:
	Q = m.G1
	if Q == 0 {
		goto j
	}
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	q = d
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = z
	i = C
	e = A
	l = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
	m.StepsLeft = c
	return 0
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = J
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(d)+172))
	g = L
	goto g
h:
	m.StepsLeft = c - 1
	O = Fn3848(m, g, 101, 28)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = g
		s = 0
		goto a
	}
	b = O
	goto i
j:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 25856
	ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	o = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = o + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	goto k
l:
	m.StepsLeft = c - 1
	U = Fn4160(m, d, i)
	a = m.M
	c = m.StepsLeft
	p = 1
	V = m.G1
	if V == p {
		r = b
		s = p
		goto a
	}
	q = U
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	m.StepsLeft = c
	return b
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	i = x
	j = y
	f = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, h, 90, 32)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23040
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	i = x
	j = y
	f = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, h, 91, 32)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23296
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	j = l1
	f = l2
	h = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	i = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	j = x
	f = y
	h = z
	l = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+172))
	i = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn3848(m, i, 78, 44)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 19968
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ad
	m.StepsLeft = c
	return b
}
func Fn852(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ae, af, ag, ah, ai, f, aj, ak, al, am, an, d, c, E, F int32
	var G, ao, ap, aq, ar, as, at, au, s, av, aw, H, ax, k, ay, l int32
	var az, I, n, aA, t, e, J, K, L, N, u, O, P, Q, v, R int32
	var S, aB, g, T, aC, h, o, w, aD, U, V, aE, aF, aG, aH, aI int32
	var p, aJ, aK, aL, aM, q, x, y, W, aN, aO, aP, aQ, aR, aS, aT int32
	var X, aU, aV, z, aW, Y, aX, aY, Z, aZ, a0, a1, a2, a3, a4, a5 int32
	var r, a6, a7, a8, aa, a9, A, ba, bb, bc, B, C, bd, D, be, bf int32
	var bg, bh, bi, ab, ac, ad, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = be
	j = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	d = l0
	c = l1
	E = j
	F = j
	G = j
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	s = j
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	h = E
	o = F
	w = G
j:
	aD = m.G1
	U = 0
	if base.B2i32(aD == U)|base.B2i32(s == U) != 0 {
		goto k
	}
	A = c
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	B = A
	C = o
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aj
	c = an
	E = ak
	F = al
	G = am
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	m.StepsLeft = b
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto h
i:
	aw = m.G0
	H = aw - 16
	m.G0 = H
	if c&3 == 0 {
		e = c
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 0 {
		goto s
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		g = l
		goto b
	}
	I = 3
	n = c + I
	if n&I == 0 {
		e = n
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aA == 0 {
		g = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		g = t
		goto b
	}
	e = t
a:
	J = e - 5
	K = e - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto t
	}
	Q = N
	v = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = Q + R
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aB != 0 {
		Q = S
		v = v + R
		goto u
	}
	g = S
b:
	T = g - c
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+128))
	h = H
	o = T
	w = aC
	goto j
s:
	T = 0
	goto v
k:
	V = 0
	aE = m.G1
	if aE == 2 {
		goto w
	}
	q = c
	x = o
	y = w
	W = V
x:
	aN = m.G1
	if aN == 2 {
		goto y
	}
	X = V
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	z = W
B:
	aW = m.G1
	Y = 0
	if base.B2i32(aW == Y)|base.B2i32(X == Y) != 0 {
		goto C
	}
	Z = q
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G1
	if a9 == 1 {
		ab = c
		ac = o
		ad = 0
		goto c
	}
	A = aa
	goto l
w:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aJ
	x = aK
	y = aL
	W = aM
	goto x
F:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	aa = 0
	goto d
y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = aT
	goto z
A:
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aV
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn5236(m, z, q, x, y)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto F
	}
	Z = aX
	goto D
E:
	aa = Z
	goto d
m:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	B = bc
	C = bb
	goto n
o:
	D = 1
	m.StepsLeft = b - 1
	be = Fn6295(m, C, B, D, h)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == D {
		ab = B
		ac = C
		ad = D
		goto c
	}
	goto p
q:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+208)))
	bi = bh | 512
	*(*uint16)(unsafe.Add(a, uint32(d)+208)) = uint16(bi)
	m.G0 = h + 16
	goto r
}
func Fn888(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, y, z, A, B, C, i, D, E, F, b, o, p, G, H, I int32
	var J, K, L, N, q, O, r, P, d, j, Q, R, s, S, e, T int32
	var t, U, V, k, W, X, u, f, v, Y, l, w, Z, aa, x, g int32
	var ab, ac, ad, ae, af, ag, ah, n, ai, aj, ak int32
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	b = l0
	o = h
	p = h
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	q = h
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	d = o
	j = p
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	e = j
j:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(q == t) != 0 {
		goto k
	}
	k = d
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	u = k
n:
	f = u
	v = e
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	x = v
q:
	g = x
a:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = D
	o = F
	p = E
	goto d
s:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	q = N
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = r
	j = base.B2i32(uint32(P) <= uint32(r))
	goto h
i:
	if j != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if R&8 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = base.B2i32(uint32(s) < 2)
	if uint32(s) < 2 {
		f = d
		v = S
		goto o
	}
b:
	e = -1
	goto j
k:
	m.StepsLeft = c - 1
	U = Fn876(m, b)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto s
	}
	k = U
	goto l
m:
	if k != 0 {
		g = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = X
	goto n
p:
	l = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 13 {
		g = w
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(Z) <= uint32(l) {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 10 {
		g = 13
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f + 2
	x = 10
	goto q
t:
	m.StepsLeft = c
	return 13
r:
	m.StepsLeft = c
	return g
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var q, aO, bY, aP, aQ, aR, aS, aT, aU, aV, aW, G, S, aX, T, r int64
	var U, aY, V, e, W, s, X, t, Y, f, Z, c, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, bZ, a7, a8, a9, H, aa, u, ab, ba, ac, g, ad int64
	var v, ae, h, af, w, ag, bb, ah, b0, b1, ai, aj, bc, b2, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, I, ak, bo, al, x, am, bp int64
	var an, i, ao, y, ap, z, aq, j, ar, d, bq, br, bs, bt, bu, bv int64
	var bw, bx, b3, by, bz, bA, J, as, A, at, bB, au, k, av, B, aw int64
	var l, ax, C, ay, bC, az, b4, b5, aA, aB, bD, b6, bE, bF, bG, bH int64
	var b7, bI, bJ, bK, b8 int64
	var aC, bL, bM, n, K, D, aD, bN, aE, aF, o, aG, L, N, bO, bP int32
	var aH, O, bQ, aI, bR, P, E, aJ, bS, aK, aL, p, aM, Q, R, bT int32
	var bU, bV, bW, aN, bX, F int32
	if l2 == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aC = int32(uint32(base.I32_wrap_i64(q))>>3) & 127
	if aC != 0 {
		goto c
	}
	aH = l1
	O = l2
d:
	if 128 <= uint32(O) {
		goto e
	}
	bX = aH
	F = O
f:
	if F == 0 {
		goto a
	}
	if F != 0 {
		goto g
	}
h:
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	bJ = bI + base.I64_extend_i32_u(F<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bJ
	if uint64(bJ) < uint64(bI) {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b8 + 1
	goto a
i:
	if l2 != 0 {
		goto j
	}
k:
	bK = q + base.I64_extend_i32_u(l2<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bK
	if uint64(q) <= uint64(bK) {
		goto a
	}
	goto b
c:
	bL = l0 + 80
	bM = bL + aC
	n = 128 - aC
	if uint32(l2) < uint32(n) {
		goto i
	}
	if n != 0 {
		goto l
	}
m:
	aO = q + base.I64_extend_i32_u(n<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aO
	if uint64(aO) < uint64(q) {
		goto n
	}
o:
	K = l0 + 80
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = aR
	T = aT
	U = aV
	V = aP
	W = aQ
	X = aS
	Y = aU
	Z = aW
	aD = 0
	G = S
	aX = T
	r = U
	aY = V
	e = W
	s = X
	t = Y
	f = Z
	D = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int64)(unsafe.Add(a, uint32(bL+D)))
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	a6 = c<<(uint(aZ)%64) | c&a0<<(uint(a1)%64) | (c&a2<<(uint(a3)%64) | c&a4<<(uint(a5)%64)) | (int64(uint64(c)>>(uint(a5)%64))&a4 | int64(uint64(c)>>(uint(a3)%64))&a2 | (int64(uint64(c)>>(uint(a1)%64))&a0 | int64(uint64(c)>>(uint(aZ)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0+D+80))) = a6
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
	a7 = bZ + (a6 + (aX + (base.I64_rotl(e, int64(50)) ^ base.I64_rotl(e, int64(46)) ^ base.I64_rotl(e, int64(23))) + (s ^ (s^G)&e)))
	a8 = a7 + (base.I64_rotl(f, int64(36)) ^ base.I64_rotl(f, int64(30)) ^ base.I64_rotl(f, int64(25)) + (f&(r^t) ^ r&t))
	a9 = aY + a7
	bN = D + 8
	if bN != 128 {
		S = e
		T = s
		U = f
		V = t
		W = a9
		X = G
		Y = r
		Z = a8
		aD = bN
		G = S
		aX = T
		r = U
		aY = V
		e = W
		s = X
		t = Y
		f = Z
		D = aD
		goto p
	}
	aF = 17225088
	aa = e
	ab = f
	ac = s
	ad = a9
	ae = G
	af = a8
	ag = r
	ah = t
	aG = 30
	aE = aF
	H = aa
	u = ab
	ba = ac
	g = ad
	v = ae
	h = af
	w = ag
	bb = ah
	o = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 15
	N = 3
	bO = K + (o-14)&L<<(uint(N)%32)
	b0 = *(*int64)(unsafe.Add(a, uint32(bO)))
	b1 = *(*int64)(unsafe.Add(a, uint32(K+(o-5)&L<<(uint(N)%32))))
	ai = *(*int64)(unsafe.Add(a, uint32(K+(o-13)&L<<(uint(N)%32))))
	aj = *(*int64)(unsafe.Add(a, uint32(K+o&L<<(uint(N)%32))))
	bc = b0 + (b1 + (base.I64_rotl(ai, int64(63)) ^ base.I64_rotl(ai, int64(56)) ^ int64(uint64(ai)>>7)) + (base.I64_rotl(aj, int64(45)) ^ base.I64_rotl(aj, int64(3)) ^ int64(uint64(aj)>>6)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = bc
	b2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	bd = bc + (b2 + (ba + (base.I64_rotl(g, int64(50)) ^ base.I64_rotl(g, int64(46)) ^ base.I64_rotl(g, int64(23))) + (v ^ (v^H)&g)))
	be = base.I64_rotl(h, int64(36)) ^ base.I64_rotl(h, int64(30)) ^ base.I64_rotl(h, int64(25)) + (h&(u^w) ^ u&w) + bd
	bf = bd + bb
	bP = o + 1
	if bP != 94 {
		aF = aE + 8
		aa = g
		ab = h
		ac = v
		ad = bf
		ae = H
		af = be
		ag = u
		ah = w
		aG = bP
		aE = aF
		H = aa
		u = ab
		ba = ac
		g = ad
		v = ae
		h = af
		w = ag
		bb = ah
		o = aG
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = v + aT
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = H + aS
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g + aR
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf + aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w + aP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u + aU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h + aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = be + aW
	aH = l1 + n
	O = l2 - n
	goto d
l:
	base.MemoryCopy(m, bM, l1, n)
	goto m
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bY + 1
	goto o
e:
	bQ = l0 + 80
	aI = aH
	bR = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, bQ, aI, int32(128))
	P = l0 + 80
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	ak = bi
	al = bk
	am = bm
	an = bg
	ao = bh
	ap = bj
	aq = bl
	ar = bn
	aJ = 0
	I = ak
	bo = al
	x = am
	bp = an
	i = ao
	y = ap
	z = aq
	j = ar
	E = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int64)(unsafe.Add(a, uint32(bQ+E)))
	bq = 56
	br = 65280
	bs = 40
	bt = 16711680
	bu = 24
	bv = 4278190080
	bw = 8
	bx = d<<(uint(bq)%64) | d&br<<(uint(bs)%64) | (d&bt<<(uint(bu)%64) | d&bv<<(uint(bw)%64)) | (int64(uint64(d)>>(uint(bw)%64))&bv | int64(uint64(d)>>(uint(bu)%64))&bt | (int64(uint64(d)>>(uint(bs)%64))&br | int64(uint64(d)>>(uint(bq)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0+E+80))) = bx
	b3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	by = b3 + (bx + (bo + (base.I64_rotl(i, int64(50)) ^ base.I64_rotl(i, int64(46)) ^ base.I64_rotl(i, int64(23))) + (y ^ (y^I)&i)))
	bz = by + (base.I64_rotl(j, int64(36)) ^ base.I64_rotl(j, int64(30)) ^ base.I64_rotl(j, int64(25)) + (j&(x^z) ^ x&z))
	bA = bp + by
	bS = E + 8
	if bS != 128 {
		ak = i
		al = y
		am = j
		an = z
		ao = bA
		ap = I
		aq = x
		ar = bz
		aJ = bS
		I = ak
		bo = al
		x = am
		bp = an
		i = ao
		y = ap
		z = aq
		j = ar
		E = aJ
		goto s
	}
	aL = 17225088
	as = i
	at = j
	au = y
	av = bA
	aw = I
	ax = bz
	ay = x
	az = z
	aM = 30
	aK = aL
	J = as
	A = at
	bB = au
	k = av
	B = aw
	l = ax
	C = ay
	bC = az
	p = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 15
	R = 3
	bT = P + (p-14)&Q<<(uint(R)%32)
	b4 = *(*int64)(unsafe.Add(a, uint32(bT)))
	b5 = *(*int64)(unsafe.Add(a, uint32(P+(p-5)&Q<<(uint(R)%32))))
	aA = *(*int64)(unsafe.Add(a, uint32(P+(p-13)&Q<<(uint(R)%32))))
	aB = *(*int64)(unsafe.Add(a, uint32(P+p&Q<<(uint(R)%32))))
	bD = b4 + (b5 + (base.I64_rotl(aA, int64(63)) ^ base.I64_rotl(aA, int64(56)) ^ int64(uint64(aA)>>7)) + (base.I64_rotl(aB, int64(45)) ^ base.I64_rotl(aB, int64(3)) ^ int64(uint64(aB)>>6)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = bD
	b6 = *(*int64)(unsafe.Add(a, uint32(aK)))
	bE = bD + (b6 + (bB + (base.I64_rotl(k, int64(50)) ^ base.I64_rotl(k, int64(46)) ^ base.I64_rotl(k, int64(23))) + (B ^ (B^J)&k)))
	bF = base.I64_rotl(l, int64(36)) ^ base.I64_rotl(l, int64(30)) ^ base.I64_rotl(l, int64(25)) + (l&(A^C) ^ A&C) + bE
	bG = bE + bC
	bU = p + 1
	if bU != 94 {
		aL = aK + 8
		as = k
		at = l
		au = B
		av = bG
		aw = J
		ax = bF
		ay = A
		az = C
		aM = bU
		aK = aL
		J = as
		A = at
		bB = au
		k = av
		B = aw
		l = ax
		C = ay
		bC = az
		p = aM
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = B + bk
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = J + bj
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k + bi
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bG + bh
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C + bg
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A + bl
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l + bm
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF + bn
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bH + 1024
	if 18446744073709550592 <= uint64(bH) {
		goto u
	}
v:
	bV = 128
	bW = aI + bV
	aN = bR - bV
	if 127 < uint32(aN) {
		aI = bW
		bR = aN
		goto r
	}
	bX = bW
	F = aN
	goto f
u:
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b7 + 1
	goto v
g:
	base.MemoryCopy(m, l0+80, bX, F)
	goto h
j:
	base.MemoryCopy(m, bM, l1, l2)
	goto k
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, n, c, t, o, h, u, v, p, w, i, f, q, r, x, j int32
	var b, s, d, y, k, l, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c = n & 255
	if 0 <= n {
		goto c
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	if o < 0 {
		b = c
		goto a
	}
	h = g + 1
	if l2 != h {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[5])))
	i = 0 - w
e:
	if i < 2 {
		b = c
		goto a
	}
	if uint32(l2) <= uint32(h) {
		b = c
		goto a
	}
	f = 0
	q = c
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = f + g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	j = x | q<<8
	if i <= f+2 {
		b = j
		goto a
	}
	if uint32(r+2) < uint32(l2) {
		f = f + 1
		q = j
		goto f
	}
	b = j
a:
	if uint32(b-33376) <= 25 {
		goto g
	}
	if uint32(b-33695) <= 23 {
		goto h
	}
	if 32 < uint32(b-33856) {
		d = b
		goto b
	}
	if 33870 < uint32(b) {
		goto i
	}
	s = 48
j:
	d = s + b
b:
	if d&65280 != 0 {
		goto k
	}
	k = l3
l:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	l = k - l3 + 1
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + z
	m.StepsLeft = e
	return l
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	l = 1
	goto m
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|o<<8)+uint32(_consts[4]))))
	if v == 255 {
		goto n
	}
	p = -1
o:
	i = p
	goto e
n:
	p = 2
	goto o
g:
	d = b + 33
	goto b
h:
	d = b + 32
	goto b
i:
	s = 49
	goto j
k:
	y = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	k = l3 + 1
	goto l
}
func Fn1056(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, k, ad, ae, af, ag, d, l, n, o, ah int32
	var ai, aj, ak, al, am, an, p, ao, J, f, ap, aq, ar, as, at, g int32
	var au, av, aw, ax, ay, q, h, K, L, N, az, aA, aB, aC, aD, aE int32
	var aF, u, aG, aH, O, aI, aJ, c, v, aK, aL, aM, r, w, aN, P int32
	var Q, aO, aP, x, aQ, aR, aS, y, z, A, aT, B, aU, aV, aW, R int32
	var S, T, U, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, a8 int32
	var V, a9, e, ba, W, C, D, bb, bc, s, bd, be, bf, X, bg, bh int32
	var bi, E, F, G, H, I, bj, bk, bl, bm, bn, bo, t, bp, bq, br int32
	_ = aU
	j = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	d = l0
	l = j
	n = j
	o = j
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	p = j
h:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(p == J) != 0 {
		goto i
	}
j:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
	e = l
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	C = n
	D = o
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	s = d
p:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(p == 2) != 0 {
		goto q
	}
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	X = s
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = ad
	l = ag
	n = ae
	o = af
	goto f
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = I
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	m.StepsLeft = b
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	p = an
	goto h
i:
	f = 0
	ap = m.G1
	if ap == 2 {
		goto v
	}
	q = 16871889
	h = f
	K = f
	L = f
	N = f
w:
	az = m.G1
	if az == 2 {
		goto x
	}
	u = f
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	c = K
	v = L
A:
	aK = m.G1
	if aK == 0 {
		goto B
	}
	r = v
	w = N
C:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(u == P) != 0 {
		goto D
	}
	x = h
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	y = q
	z = x
	A = r
G:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
b:
	aW = m.G1
	if aW == 0 {
		goto I
	}
c:
	a6 = m.G1
	if a6 == 1 {
		E = d
		F = l
		G = n
		H = o
		I = 0
		goto a
	}
	goto j
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = au
	h = ay
	K = av
	L = aw
	N = ax
	goto w
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = U
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto c
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	u = aF
	goto y
z:
	aH = m.G0
	O = aH - 16
	m.G0 = O
	m.StepsLeft = b - 1
	aI = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	c = O
	v = base.B2i32(aJ&-3 == 0)
	goto A
B:
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b - 1
	aL = Fn6351(m, c+8)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = aL
	w = aM
	goto C
D:
	Q = 0
	m.StepsLeft = b - 1
	aO = Fn2318(m, Q, r, w, q, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		R = q
		S = h
		T = r
		U = Q
		goto d
	}
	x = aO
	goto E
F:
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	y = aR
	z = aS
	A = c + 12
	goto G
H:
	B = 1
	m.StepsLeft = b - 1
	aU = Fn6250(m, y, z, B, A)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == B {
		R = y
		S = z
		T = A
		U = B
		goto d
	}
	goto b
I:
	m.G0 = c + 16
	goto c
k:
	m.StepsLeft = b - 1
	a8 = Fn2338(m, d, 17228784)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		E = d
		F = l
		G = n
		H = o
		I = V
		goto a
	}
	e = a8
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = base.B2i32(W != 2)
	D = W
	goto n
o:
	if C != 0 {
		X = d
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	s = bc
	goto p
q:
	m.StepsLeft = b - 1
	Fn2311(m, s, 16792751, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		E = s
		F = e
		G = C
		H = D
		I = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bi & -2
	m.StepsLeft = b
	return X
}
func Fn1083(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, A, B, C, g, D, E, F, c, h, o, G, i, H int32
	var I, J, K, L, N, O, j, P, p, Q, R, d, S, e, k, T int32
	var q, U, V, r, W, s, t, X, l, Y, u, Z, aa, v, w, x int32
	var ab, ac, ad, ae, af, ag, n, ah, ai, aj int32
	f = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	h = f
	o = f
c:
	G = m.G1
	if G != 0 {
		goto d
	}
	i = 2
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	j = f
g:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(j == p) != 0 {
		goto h
	}
	d = h
i:
	S = m.G1
	if S == 0 {
		goto j
	}
	l = c
k:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = D
	h = F
	o = E
	goto c
a:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
	m.StepsLeft = b
	return 0
d:
	i = o
	goto e
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
	goto g
h:
	m.StepsLeft = b - 1
	Q = Fn2338(m, c, 17228784)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		v = c
		w = h
		x = 0
		goto a
	}
	d = Q
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 2 {
		X = *(*int32)(unsafe.Add(a, _consts[9]))
		l = X
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k <= T {
		goto o
	}
	t = i
p:
	m.StepsLeft = b
	return t
o:
	if k == 0 {
		goto q
	}
	q = e + 12
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&8192 != 0 {
		goto r
	}
	r = q
s:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r+k-1))))
	if W == 10 {
		goto t
	}
	s = 0
u:
	t = s
	goto p
q:
	m.StepsLeft = b
	return 6
r:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	r = V
	goto s
t:
	s = 6
	goto u
l:
	m.StepsLeft = b - 1
	Fn2311(m, l, 16792751, 0)
	a = m.M
	b = m.StepsLeft
	u = 1
	Z = m.G1
	if Z == u {
		v = l
		w = d
		x = u
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aa, ab, ac, ad, ae, r, af, ag, ah, d, i, j, ai, aj, ak int32
	var al, am, an, ao, k, ap, I, e, aq, ar, as, at, au, f, av, aw int32
	var ax, ay, az, l, g, J, K, L, aA, aB, aC, aD, aE, aF, aG, s int32
	var aH, aI, N, aJ, aK, c, t, aL, aM, aN, n, u, aO, O, P, aP int32
	var aQ, v, aR, aS, aT, w, x, y, aU, z, aV, aW, aX, Q, R, S int32
	var T, aY, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, U, ba int32
	var o, bb, V, A, B, bc, bd, p, be, bf, bg, W, bh, C, X, Y int32
	var Z, D, E, F, G, bi, bj, bk, bl, bm, bn, H, bo, bp, bq int32
	_ = aV
	q = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = l0
	i = q
	j = q
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	k = q
h:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(k == I) != 0 {
		goto i
	}
j:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
	o = d
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	A = i
	B = j
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	p = o
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	W = p
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = af
	i = ah
	j = ag
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = G
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	k = ao
	goto h
i:
	e = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	l = 16871773
	g = e
	J = e
	K = e
	L = e
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	s = e
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	c = J
	t = K
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	n = t
	u = L
C:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(s == O) != 0 {
		goto D
	}
	v = g
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	w = l
	x = v
	y = n
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(s == 1) != 0 {
		goto H
	}
b:
	aX = m.G1
	if aX == 0 {
		goto I
	}
c:
	a7 = m.G1
	if a7 == 1 {
		D = d
		E = i
		F = j
		G = 0
		goto a
	}
	goto j
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = av
	g = az
	J = aw
	K = ax
	L = ay
	goto w
d:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = T
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	goto c
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	s = aG
	goto y
z:
	aI = m.G0
	N = aI - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aJ = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = N
	t = base.B2i32(aK&-3 == 0)
	goto A
B:
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	aM = Fn6351(m, c+8)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = aM
	u = aN
	goto C
D:
	P = 0
	m.StepsLeft = b - 1
	aP = Fn2318(m, P, n, u, l, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		Q = l
		R = g
		S = n
		T = P
		goto d
	}
	v = aP
	goto E
F:
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	w = aS
	x = aT
	y = c + 12
	goto G
H:
	z = 1
	m.StepsLeft = b - 1
	aV = Fn6250(m, w, x, z, y)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == z {
		Q = w
		R = x
		S = y
		T = z
		goto d
	}
	goto b
I:
	m.G0 = c + 16
	goto c
k:
	m.StepsLeft = b - 1
	a9 = Fn2338(m, d, 17228784)
	a = m.M
	b = m.StepsLeft
	U = 1
	ba = m.G1
	if ba == U {
		D = d
		E = i
		F = j
		G = U
		goto a
	}
	o = a9
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	A = V
	B = base.B2i32(V != 2)
	goto n
o:
	if B != 0 {
		W = o
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	p = bd
	goto p
q:
	m.StepsLeft = b - 1
	Fn2311(m, p, 16792751, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		D = p
		E = A
		F = B
		G = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	C = 1
	X = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X <= Y {
		goto J
	}
	Z = (X-Y)<<(uint(C)%32) | C
K:
	m.StepsLeft = b
	return Z
J:
	Z = C
	goto K
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, d, D, E, F, G, H, g, p, j, q int32
	var r, I, J, K, L, N, O, P, s, Q, k, c, R, t, S, u int32
	var T, v, U, e, h, V, W, l, n, o, X, w, Y, Z, x, aa int32
	var ab, ac, ad, ae, af, ag, f, ah, ai, aj int32
	i = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	g = l0
	p = l1
	j = l2
	q = i
	r = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	s = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	l = p
	n = q
	o = r
g:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(s == w) != 0 {
		goto h
	}
	x = g
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 20
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = D
	p = E
	j = F
	q = H
	r = G
	goto c
k:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 20
	m.StepsLeft = b
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = P
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = k + 12
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	t = R & 8192
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if S == 1 {
		goto l
	}
	if t == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = v
	h = v + U
a:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l = W + e
	n = h
	o = V + e
	goto g
l:
	if t == 0 {
		e = c
		h = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	e = u
	h = u
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = c
	h = T + c
	goto a
h:
	m.StepsLeft = b - 1
	Y = Fn4982(m, g, n, o, l, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto k
	}
	x = Y
	goto i
j:
	m.StepsLeft = b
	return x
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, n, c, t, o, h, u, v, p, w, i, f, q, r, x, j int32
	var b, s, d, y, k, l, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c = n & 255
	if 0 <= n {
		goto c
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	if o < 0 {
		b = c
		goto a
	}
	h = g + 1
	if l2 != h {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[11])))
	i = 0 - w
e:
	if i < 2 {
		b = c
		goto a
	}
	if uint32(l2) <= uint32(h) {
		b = c
		goto a
	}
	f = 0
	q = c
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = f + g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	j = x | q<<8
	if i <= f+2 {
		b = j
		goto a
	}
	if uint32(r+2) < uint32(l2) {
		f = f + 1
		q = j
		goto f
	}
	b = j
a:
	if uint32(b-33376) <= 25 {
		goto g
	}
	if uint32(b-33695) <= 23 {
		goto h
	}
	if 32 < uint32(b-33856) {
		d = b
		goto b
	}
	if 33870 < uint32(b) {
		goto i
	}
	s = 48
j:
	d = s + b
b:
	if d&65280 != 0 {
		goto k
	}
	k = l3
l:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	l = k - l3 + 1
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + z
	m.StepsLeft = e
	return l
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	l = 1
	goto m
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|o<<8)+uint32(_consts[10]))))
	if v == 255 {
		goto n
	}
	p = -1
o:
	i = p
	goto e
n:
	p = 2
	goto o
g:
	d = b + 33
	goto b
h:
	d = b + 32
	goto b
i:
	s = 49
	goto j
k:
	y = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	k = l3 + 1
	goto l
}
func Fn1247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, az, aA, aB, aC, aD, B, aE, aF, aG, o, C, D, aH, aI, aJ int32
	var aK, aL, aM, aN, E, aO, T, F, aP, aQ, aR, aS, aT, p, aU, aV int32
	var aW, aX, f, c, e, U, aY, aZ, a0, a1, a2, a3, a4, h, a5, V int32
	var W, i, a6, G, j, a7, X, Y, a8, a9, k, ba, bb, l, n, bc int32
	var Z, bd, aa, be, q, bf, r, bg, ab, bh, bi, H, bj, ac, ad, I int32
	var ae, bk, af, ag, ah, ai, bl, bm, J, bn, bo, bp, s, t, u, v int32
	var w, bq, br, bs, bt, bu, bv, x, bw, bx, by, K, bz, g, bA, aj int32
	var bB, ak, bC, y, d, L, bD, N, bE, bF, bG, bH, bI, al, bJ, bK int32
	var am, O, bL, bM, bN, bO, bP, bQ, bR, an, bS, bT, P, bU, ao, bV int32
	var bW, z, bX, ap, bY, bZ, Q, R, b0, b1, b2, b3, b4, b5, aq, b6 int32
	var b7, b8, ar, as, b9, at, ca, au, av, aw, ax, cb, cc, cd, ce, cf int32
	var cg, S, ch, ci, cj int32
	var ay int64
	A = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	o = l0
	C = A
	D = A
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	E = A
i:
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(E == T) != 0 {
		goto j
	}
	g = C
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	d = o
	L = D
m:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(E == 1) != 0 {
		goto n
	}
	at = L
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	o = aE
	C = aG
	D = aF
	goto g
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = au
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	m.StepsLeft = b
	return 0
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	E = aN
	goto i
j:
	F = 0
	aP = m.G1
	if aP == 2 {
		goto q
	}
	f = o
	c = 76
	e = 17835928
	U = F
r:
	aY = m.G1
	if aY == 2 {
		goto s
	}
	h = F
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	W = F
	i = U
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	j = i
x:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(h == X) != 0 {
		goto y
	}
	k = e
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	l = k
	n = j
d:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	q = l
C:
	bf = m.G1
	if bf != 0 {
		goto D
	}
	r = q + 16
E:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	H = c
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
I:
	ac = r
	ad = H
	I = q
	ae = n
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	af = ac
	ag = ad
	ah = I
	ai = ae
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	J = af
N:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bz = m.G1
	if bz == 1 {
		au = o
		av = C
		aw = D
		ax = 0
		goto c
	}
	g = K
	goto k
q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = aU
	c = aV
	e = aW
	U = aX
	goto r
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = w
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	K = 0
	goto b
s:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	h = a4
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(e+32)))
	W = base.B2i32(V&2 == 0)
	i = V
	goto v
w:
	if W != 0 {
		l = e
		n = i
		goto d
	}
	if i&1 == 0 {
		af = f
		ag = c
		ah = e
		ai = i
		goto L
	}
	G = c + 16
	if 320 < uint32(G) {
		l = e
		n = G
		goto d
	}
	j = G
	goto x
y:
	Y = 0
	m.StepsLeft = b - 1
	a8 = Fn2668(m, f, 2, Y, e, j)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		s = f
		t = c
		u = e
		v = j
		w = Y
		goto a
	}
	k = a8
	goto z
A:
	bb = base.B2i32(c == 0)
	if c == 0 {
		ac = bb
		ad = c
		I = k
		ae = j
		goto J
	}
	base.MemoryFill(m, k+16, int32(0), c)
	K = k
	goto b
B:
	Z = 0
	m.StepsLeft = b - 1
	bd = Fn2668(m, f, Z, Z, l, 20)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		s = f
		t = c
		u = l
		v = n
		w = aa
		goto a
	}
	q = bd
	goto C
D:
	r = f
	goto E
F:
	ab = 1
	m.StepsLeft = b - 1
	bh = Fn2663(m, ab, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == ab {
		s = r
		t = c
		u = q
		v = n
		w = 2
		goto a
	}
	H = bh
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	goto I
K:
	K = I
	goto b
M:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bm
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, J, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		s = J
		t = ag
		u = ah
		v = ai
		w = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = g + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	ak = bB & 2
	if ak == 0 {
		goto R
	}
	y = aj
S:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(y))) = 8589934592
	d = y
	L = ak
	goto m
R:
	bC = *(*int32)(unsafe.Add(a, uint32(aj)))
	y = bC
	goto S
n:
	N = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	am = N
	O = N
U:
	bL = m.G1
	if bL == 2 {
		goto V
	}
	an = N
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	P = am
Y:
	bU = m.G1
	ao = 0
	if base.B2i32(bU == ao)|base.B2i32(an == ao) != 0 {
		goto Z
	}
	z = O
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	b9 = m.G1
	if b9 == as {
		au = d
		av = g
		aw = L
		ax = as
		goto c
	}
	at = ar
	goto o
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = bJ
	O = bK
	goto U
ac:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = P
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = O
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	ar = 0
	goto e
V:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	an = bR
	goto W
X:
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	P = bT
	goto Y
Z:
	m.StepsLeft = b - 1
	bV = Fn2669(m, P, 20, 17936640)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ac
	}
	z = bV
	goto aa
ab:
	ap = z + 16
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	if bY&2 == 0 {
		goto ad
	}
	Q = ap
ae:
	R = Q + 12
	*(*int32)(unsafe.Add(a, uint32(Q+16))) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = R
	ar = z
	goto e
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	Q = bZ
	goto ae
p:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 942
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 943
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 17835976
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = g
	m.StepsLeft = b
	return g
}
func Fn1271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, P, Q, R, S, T, n, U, V, W, e, o, f, X, Y, Z int32
	var aa, ab, ac, ad, g, ae, x, af, ag, c, ah, ai, h, aj, y, z int32
	var i, j, k, ak, A, al, B, am, an, ao, ap, aq, C, ar, as, d int32
	var D, at, au, av, aw, ax, ay, az, E, aA, aB, p, aC, F, aD, aE int32
	var G, aF, aG, aH, aI, aJ, aK, aL, H, aM, aN, aO, I, J, aP, K int32
	var q, aQ, L, N, O, aR, aS, r, aT, aU, aV, s, t, u, v, aW int32
	var aX, aY, aZ, a0, a1, w, a2, a3, a4 int32
	l = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	e = l0
	o = l
	f = l
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	g = l
f:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(g == x) != 0 {
		goto g
	}
	c = o
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = e
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	i = h
	j = c
	k = f
l:
	ak = m.G1
	A = 0
	if k&base.B2i32(ak == A) == A {
		goto m
	}
	q = i
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	L = q
	N = j
	O = k
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	r = L
r:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = U
	o = W
	f = V
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad
	goto f
g:
	m.StepsLeft = b - 1
	af = Fn2338(m, e, 17835988)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		s = e
		t = o
		u = f
		v = 0
		goto a
	}
	c = af
	goto h
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.B2i32(ai&1 == 0)
	goto j
k:
	if h != 0 {
		L = h
		N = c
		O = f
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	z = 2
	i = z
	j = y
	k = base.B2i32(y == z)
	goto l
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	K = i
w:
	q = K
	goto n
v:
	B = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	d = j
	D = B
y:
	at = m.G1
	if at == 2 {
		goto z
	}
	E = B
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	p = D
C:
	aC = m.G1
	F = 0
	if base.B2i32(aC == F)|base.B2i32(E == F) != 0 {
		goto D
	}
	G = d
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = 1
	aP = m.G1
	if aP == J {
		s = i
		t = j
		u = k
		v = J
		goto a
	}
	K = I
	goto w
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = ar
	D = as
	goto y
G:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	I = 0
	goto b
z:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = az
	goto A
B:
	m.StepsLeft = b - 1
	aB = Fn4032(m, d)
	a = m.M
	b = m.StepsLeft
	p = aB
	goto C
D:
	m.StepsLeft = b - 1
	aD = Fn5250(m, p, d)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto G
	}
	G = aD
	goto E
F:
	I = G
	goto b
o:
	m.StepsLeft = b
	return q
q:
	aS = *(*int32)(unsafe.Add(a, _consts[13]))
	r = aS
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, r, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = r
		t = N
		u = O
		v = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, P, Q, R, S, T, n, U, V, W, e, o, f, X, Y, Z int32
	var aa, ab, ac, ad, g, ae, x, af, ag, c, ah, ai, h, aj, y, z int32
	var i, j, k, ak, A, al, B, am, an, ao, ap, aq, C, ar, as, d int32
	var D, at, au, av, aw, ax, ay, az, E, aA, aB, p, aC, F, aD, aE int32
	var G, aF, aG, aH, aI, aJ, aK, aL, H, aM, aN, aO, I, J, aP, K int32
	var q, aQ, L, N, O, aR, aS, r, aT, aU, aV, s, t, u, v, aW int32
	var aX, aY, aZ, a0, a1, w, a2, a3, a4 int32
	l = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	e = l0
	o = l
	f = l
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	g = l
f:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(g == x) != 0 {
		goto g
	}
	c = o
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = e
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	i = h
	j = c
	k = f
l:
	ak = m.G1
	A = 0
	if k&base.B2i32(ak == A) == A {
		goto m
	}
	q = i
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	L = q
	N = j
	O = k
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	r = L
r:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = U
	o = W
	f = V
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad
	goto f
g:
	m.StepsLeft = b - 1
	af = Fn2338(m, e, 17835988)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		s = e
		t = o
		u = f
		v = 0
		goto a
	}
	c = af
	goto h
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.B2i32(ai&1 == 0)
	goto j
k:
	if h != 0 {
		L = h
		N = c
		O = f
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+100))
	z = 2
	i = z
	j = y
	k = base.B2i32(y == z)
	goto l
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	K = i
w:
	q = K
	goto n
v:
	B = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	d = j
	D = B
y:
	at = m.G1
	if at == 2 {
		goto z
	}
	E = B
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	p = D
C:
	aC = m.G1
	F = 0
	if base.B2i32(aC == F)|base.B2i32(E == F) != 0 {
		goto D
	}
	G = d
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = 1
	aP = m.G1
	if aP == J {
		s = i
		t = j
		u = k
		v = J
		goto a
	}
	K = I
	goto w
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = ar
	D = as
	goto y
G:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	I = 0
	goto b
z:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = az
	goto A
B:
	m.StepsLeft = b - 1
	aB = Fn4032(m, d)
	a = m.M
	b = m.StepsLeft
	p = aB
	goto C
D:
	m.StepsLeft = b - 1
	aD = Fn5250(m, p, d)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto G
	}
	G = aD
	goto E
F:
	I = G
	goto b
o:
	m.StepsLeft = b
	return q
q:
	aS = *(*int32)(unsafe.Add(a, _consts[13]))
	r = aS
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, r, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = r
		t = N
		u = O
		v = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1273(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, T, U, V, W, z, X, Y, f, k, Z, aa, ab, ac, ad int32
	var ae, af, g, ag, A, ah, ai, d, aj, ak, h, al, l, B, i, am int32
	var n, an, ao, ap, aq, ar, o, as, at, au, e, C, D, av, aw, ax int32
	var ay, az, aA, aB, p, aC, aD, aE, j, q, aF, E, aG, aH, c, aI int32
	var aJ, aK, F, aL, aM, G, H, r, I, aN, J, K, L, N, aO, aP int32
	var aQ, aR, aS, aT, s, aU, aV, aW, O, P, aX, t, aY, Q, aZ, a0 int32
	var u, a1, a2, a3, v, w, x, a4, a5, a6, a7, a8, a9, R, ba, bb int32
	var bc int32
	y = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	f = l0
	k = y
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	g = y
g:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(g == A) != 0 {
		goto h
	}
	d = f
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	h = k
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	i = d
m:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	t = i
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	Q = t
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	u = Q
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = X
	k = Y
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = af
	goto g
h:
	m.StepsLeft = b - 1
	ah = Fn2338(m, f, 17835988)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		v = f
		w = k
		x = 0
		goto a
	}
	d = ah
	goto i
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = base.B2i32(ak&1 == 0)
	goto k
l:
	if h != 0 {
		Q = d
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(0 <= l+1073741824) {
		i = l
		goto m
	}
	B = 1
	m.StepsLeft = b
	return l<<(uint(B)%32) | B
n:
	n = 0
	an = m.G1
	if an == 2 {
		goto w
	}
	e = i
	C = n
	D = n
x:
	av = m.G1
	if av == 2 {
		goto y
	}
	p = n
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	j = C
	q = D
B:
	aF = m.G1
	E = 0
	if base.B2i32(aF == E)|base.B2i32(p == E) != 0 {
		goto C
	}
	c = j
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
F:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = 1
	aX = m.G1
	if aX == P {
		v = i
		w = h
		x = P
		goto a
	}
	t = O
	goto o
w:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	au = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = as
	C = au
	D = at
	goto x
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	O = 0
	goto b
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	p = aB
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	j = aE
	q = aD
	goto B
C:
	m.StepsLeft = b - 1
	aG = Fn2662(m, j, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		L = j
		N = 0
		goto c
	}
	c = aG
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ&-253953 | 57344
	goto F
G:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aL = m.G1
	if aL == F {
		L = c
		N = F
		goto c
	}
	goto H
I:
	G = e >> 31
	H = G ^ e - G
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	J = r
	K = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = K
	if e < 0 {
		goto L
	}
M:
	O = c
	goto b
J:
	I = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = I
	K = H
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = J & -8193
	goto M
p:
	m.StepsLeft = b
	return t
r:
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	u = a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, u, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		v = u
		w = h
		x = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1274(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, x, y, z, A, B, h, C, D, E, e, c, i, F, G, H int32
	var I, J, K, L, f, N, s, O, P, d, Q, R, g, S, t, u int32
	var j, T, U, v, V, k, W, w, X, Y, l, Z, aa, ab, n, o int32
	var p, ac, ad, ae, af, ag, ah, q, ai, aj, ak int32
	r = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	e = l0
	c = l1
	i = r
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	f = r
e:
	N = m.G1
	s = 0
	if base.B2i32(N == s)|base.B2i32(f == s) != 0 {
		goto f
	}
	d = e
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	g = i
i:
	S = m.G1
	if S == 0 {
		goto j
	}
	j = g
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	k = j
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	w = k
o:
	X = m.G1
	if X == 0 {
		goto p
	}
	l = d
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = C
	c = E
	i = D
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = L
	goto e
f:
	m.StepsLeft = b - 1
	O = Fn2338(m, e, 17835988)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		n = e
		o = i
		p = 0
		goto a
	}
	d = O
	goto g
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = base.B2i32(R&1 == 0)
	goto i
j:
	if g != 0 {
		w = g
		goto o
	}
	t = 0
	u = base.B2i32(c&1 == t)
	if u != t {
		j = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = c >> 1
	m.StepsLeft = b
	return c
l:
	m.StepsLeft = b - 1
	U = Fn3881(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	V = m.G1
	if V == v {
		n = d
		o = j
		p = v
		goto a
	}
	k = U
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = k
	m.StepsLeft = b
	return c
p:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	l = Y
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, l, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		n = l
		o = w
		p = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1279(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, x, y, z, A, k, B, C, D, d, l, e, E, F, G int32
	var H, I, J, K, f, L, u, N, O, g, P, Q, h, R, S, i int32
	var T, v, U, V, c, W, X, Y, n, o, Z, aa, ab, p, q, r int32
	var s, ac, ad, ae, af, ag, ah, t, ai, aj, ak int32
	j = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	d = l0
	l = j
	e = j
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	f = j
e:
	L = m.G1
	u = 0
	if base.B2i32(L == u)|base.B2i32(f == u) != 0 {
		goto f
	}
	g = d
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	h = l
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	i = g
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	c = i
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	n = h
	o = e
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = B
	l = D
	e = C
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = K
	goto e
f:
	m.StepsLeft = b - 1
	N = Fn2338(m, d, 17835988)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		p = d
		q = l
		r = e
		s = 0
		goto a
	}
	g = N
	goto g
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = Q & 1
	goto i
j:
	if h != 0 {
		c = g
		goto o
	}
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	i = S
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, i, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		p = i
		q = h
		r = e
		s = v
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	n = Y
	o = X
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		p = c
		q = n
		r = o
		s = 2
		goto a
	}
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 2
	m.StepsLeft = b
	return n
}
func Fn1364(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, I, J, K, L, N, f, O, P, Q, R, d, u, v, w, S int32
	var T, U, V, W, X, Y, n, Z, aa, ab, x, ac, y, g, h, o int32
	var p, ad, z, ae, af, ag, ah, ai, i, aj, ak, al, am, j, q, r int32
	var s, an, ao, ap, aq, ar, as, at, au, A, B, av, aw, C, ax, ay int32
	var az, aA, aB, aC, aD, k, aE, aF, aG, D, aH, c, aI, t, aJ, aK int32
	var aL, E, aM, aN, aO, F, G, H, aP, aQ, aR, aS, aT, aU, l, aV int32
	var aW, aX int32
	e = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	d = l0
	u = e
	v = e
	w = e
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	n = e
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	g = d
	h = u
	o = v
	p = w
i:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(n == z) != 0 {
		goto j
	}
	c = g
k:
	aI = m.G1
	if aI != 0 {
		goto l
	}
	t = base.B2i32(c == 0)
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
o:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = O
	u = R
	v = P
	w = Q
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto g
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	x = 2
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == x {
		goto u
	}
	y = x
v:
	g = d + 4
	h = aa
	o = ab
	p = y
	goto i
u:
	y = 1
	goto v
j:
	ae = m.G1
	if ae == 2 {
		goto w
	}
	j = h
	q = o
	r = p
	s = g
x:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto y
	}
	A = 0
z:
	if base.B2i32(an == 0)|base.B2i32(A == 0) != 0 {
		goto A
	}
	C = j
B:
	ax = m.G1
	if ax == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		F = g
		G = h
		H = 0
		goto a
	}
	c = D
	goto k
w:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aj
	q = ak
	r = al
	s = am
	goto x
D:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	D = 0
	goto b
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto z
A:
	B = 1
	m.StepsLeft = b - 1
	av = Fn6194(m, j, q, r, s, B)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == B {
		goto D
	}
	C = av
	goto B
C:
	D = C
	goto b
l:
	t = h
	goto m
n:
	if t != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 == 5 {
		goto s
	}
c:
	goto o
p:
	m.StepsLeft = b - 1
	Fn2314(m, c, 5)
	a = m.M
	b = m.StepsLeft
	E = 1
	aM = m.G1
	if aM == E {
		F = c
		G = t
		H = E
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return c
}
func Fn1518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, y, z, A, B, C, k, D, E, F, e, c, s, G, H, I int32
	var J, K, L, N, f, O, g, P, Q, t, R, S, u, d, T, h int32
	var U, V, i, W, v, X, Y, j, Z, w, aa, ab, x, ac, l, n int32
	var o, p, ad, ae, af, ag, ah, ai, q, aj, ak, al int32
	r = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	c = l1
	s = r
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	f = r
e:
	O = m.G1
	if O != 0 {
		goto f
	}
	g = base.B2i32(c&1 == 0)
g:
	P = m.G1
	if g|P != 0 {
		goto h
	}
	d = c >> 1
i:
	T = m.G1
	if T != 0 {
		goto j
	}
	h = base.B2i32(0 <= d)
k:
	U = m.G1
	if U == 0 {
		goto l
	}
	i = e
m:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	j = i
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	x = j
s:
	ac = m.G1
	if ac == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = D
	c = F
	s = E
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	m.StepsLeft = b
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto e
f:
	g = s
	goto g
h:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(f == t) != 0 {
		goto u
	}
	u = c
v:
	d = u
	goto i
u:
	m.StepsLeft = b - 1
	R = Fn3881(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		l = e
		n = c
		o = g
		p = 0
		goto a
	}
	u = R
	goto v
j:
	h = g
	goto k
l:
	if h != 0 {
		j = e
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	i = V
	goto m
n:
	m.StepsLeft = b - 1
	Fn2311(m, i, 16842134, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	X = m.G1
	if X == v {
		l = i
		n = d
		o = h
		p = v
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	w = 1
	m.StepsLeft = b - 1
	aa = Fn1411(m, j, 0, d, w)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == w {
		l = j
		n = d
		o = h
		p = 2
		goto a
	}
	x = aa
	goto s
t:
	m.StepsLeft = b
	return x
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, k, J, K, g, c, L, N, O, P, Q, R int32
	var S, i, T, l, U, n, V, W, o, p, d, e, q, X, Y, r int32
	var Z, aa, s, f, ab, t, ac, ad, ae, af, ag, ah, u, ai, aj, h int32
	var j, ak, al, am, an, ao, ap, aq, ar, v, as, at, w, au, av, aw int32
	var ax, ay, az, aA, x, aB, aC, aD, y, z, aE, A, aF, B, C, aG int32
	var aH, aI, aJ, aK, aL, D, aM, aN, aO int32
	E = m.G1
	if E == 2 {
		goto c
	}
	g = l0
	c = l1
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	i = 0
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l&8192 != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	n = U
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V&32 != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = W
k:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = n
	e = p
	q = base.B2i32(p&1 == 0)
l:
	X = m.G1
	if q|X == 0 {
		goto m
	}
	Y = m.G1
	r = 0
	if base.B2i32(Y == r)|base.B2i32(i == r) != 0 {
		goto n
	}
	s = e
o:
	f = s
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
r:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	A = d
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 8
	I = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = J
	c = K
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return 0
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	i = S
	goto f
g:
	d = g
	e = c
	q = l2
	goto l
h:
	n = int32(uint32(l)>>15) & 127
	goto i
j:
	o = c + 8
	goto k
m:
	f = e >> 1
	goto p
n:
	m.StepsLeft = b - 1
	Z = Fn3881(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		B = e
		C = 0
		goto a
	}
	s = Z
	goto o
q:
	if f < 0 {
		goto v
	}
	if d <= 0 {
		goto w
	}
	goto r
v:
	m.StepsLeft = b
	return 1
w:
	if f != 0 {
		goto x
	}
	t = 3
y:
	m.StepsLeft = b
	return t
x:
	t = 1
	goto y
s:
	ad = m.G1
	if ad == 2 {
		goto z
	}
	h = d
	j = f
A:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto B
	}
	v = 0
C:
	if base.B2i32(ak == 0)|base.B2i32(v == 0) != 0 {
		goto D
	}
	w = h
E:
	au = m.G1
	if au == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = 1
	aE = m.G1
	if aE == z {
		B = f
		C = z
		goto a
	}
	A = y
	goto t
z:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = ai
	j = aj
	goto A
G:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	y = 0
	goto b
B:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto C
D:
	m.StepsLeft = b - 1
	as = Fn3889(m, h, j)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto G
	}
	w = as
	goto E
F:
	y = w
	goto b
u:
	m.StepsLeft = b
	return A
}
func Fn1575(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, O, P, Q, R, S, j, T, U, V, f, v, w, W, X, Y int32
	var Z, aa, ab, ac, k, ad, ae, af, g, l, ag, x, y, ah, ai, aj int32
	var ak, al, d, am, an, ao, ap, aq, n, o, p, q, z, ar, as, at int32
	var au, av, aw, ax, A, ay, r, B, az, C, D, s, t, aA, E, h int32
	var F, aB, aC, G, aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, H int32
	var aN, b, aO, aP, aQ, I, aR, aS, J, aT, K, L, N, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	i = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	f = l0
	v = i
	w = i
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	k = i
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	g = v
	l = w
h:
	ag = m.G1
	x = 0
	if base.B2i32(ag == x)|base.B2i32(k == x) != 0 {
		goto i
	}
	b = g
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
l:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = T
	v = V
	w = U
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = c
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	k = ac
	goto f
g:
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	g = af
	l = ae
	goto h
i:
	y = 0
	ah = m.G1
	if ah == 2 {
		goto p
	}
	n = g
	o = l
	p = 10
	q = 20
	z = y
q:
	ar = m.G1
	if ar == 2 {
		goto r
	}
	A = y
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	s = n
	t = z
u:
	aA = m.G1
	E = 0
	if base.B2i32(aA == E)|base.B2i32(A == E) != 0 {
		goto v
	}
	G = s
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		L = g
		N = 0
		goto a
	}
	b = H
	goto j
p:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = am
	o = an
	p = ao
	q = ap
	z = aq
	goto q
y:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = h
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	H = 0
	goto b
r:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	A = ax
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if r != 0 {
		goto z
	}
	C = r
	D = 0
A:
	s = C
	t = D
	goto u
z:
	B = r + 12
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	C = B
	D = az
	goto A
v:
	h = 0
	F = 1
	m.StepsLeft = c - 1
	aB = Fn2660(m, t, o, p, h, h, h, F, q)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == F {
		goto y
	}
	G = aB
	goto w
x:
	H = G
	goto b
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP&-253953 | 57344
	goto l
m:
	m.StepsLeft = c - 1
	Fn6011(m, b)
	a = m.M
	c = m.StepsLeft
	I = 1
	aR = m.G1
	if aR == I {
		L = b
		N = I
		goto a
	}
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&16384 != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = f
	K = 1
C:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = K
	m.StepsLeft = c
	return b
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = J&-229377 | 32768
	K = f
	goto C
}
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, P, Q, R, S, T, c, U, V, W, X, Y, i, j, d, x int32
	var y, Z, aa, ab, ac, ad, ae, af, l, ag, ah, n, z, o, p, ai int32
	var A, B, aj, ak, e, al, q, am, an, C, ao, ap, aq, ar, as, r int32
	var at, au, av, k, D, s, aw, ax, ay, az, aA, aB, aC, t, aD, aE int32
	var E, f, aF, F, aG, aH, u, aI, aJ, v, aK, G, aL, aM, H, I int32
	var aN, aO, aP, aQ, aR, aS, w, aT, aU, aV, J, aW, aX, aY, K, L int32
	var N, O, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	h = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	i = l0
	j = l1
	d = h
	x = h
	y = h
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	l = h
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	o = x
	p = y
i:
	ai = m.G1
	A = 0
	if base.B2i32(ai == A)|base.B2i32(l == A) != 0 {
		goto j
	}
	e = j
k:
	al = m.G1
	if al != 0 {
		goto l
	}
	q = base.B2i32(d == 0)
m:
	am = m.G1
	if am == 0 {
		goto n
	}
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
a:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = U
	j = Y
	d = V
	x = W
	y = X
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto g
h:
	ah = m.G0
	n = ah - 16
	m.G0 = n
	if d != 0 {
		goto t
	}
	z = n + 12
u:
	o = n
	p = z
	goto i
t:
	z = 0
	goto u
j:
	B = 0
	m.StepsLeft = b - 1
	aj = Fn1589(m, i, -1, p, B, j, 7)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		L = j
		N = d
		O = B
		goto b
	}
	e = aj
	goto k
l:
	q = d
	goto m
n:
	if q != 0 {
		goto a
	}
	if e != 2 {
		goto a
	}
	goto o
p:
	C = 0
	ao = m.G1
	if ao == 2 {
		goto v
	}
	k = i
	D = C
	s = 16926670
w:
	aw = m.G1
	if aw == 2 {
		goto x
	}
	t = C
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	f = D
A:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(t == F) != 0 {
		goto B
	}
	u = k
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	v = u
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
I:
	J = 1
	aW = m.G1
	if aW == J {
		L = e
		N = q
		O = J
		goto b
	}
	goto q
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = at
	D = av
	s = au
	goto w
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	goto I
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto y
z:
	aE = m.G0
	E = aE - 16
	m.G0 = E
	f = E
	goto A
B:
	m.StepsLeft = b - 1
	aG = Fn5240(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = k
		I = 0
		goto c
	}
	u = aG
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	v = aJ
	goto E
F:
	m.StepsLeft = b - 1
	Fn2311(m, v, 16940252, f)
	a = m.M
	b = m.StepsLeft
	G = 1
	aL = m.G1
	if aL == G {
		H = v
		I = G
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = o + 16
	if e == 2 {
		goto J
	}
	K = e
K:
	m.StepsLeft = b
	return K
J:
	K = 1
	goto K
}
func Fn1653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ad, ae, af, ag, ah, w, ai, aj, d, c, ak, al, am, an, ao int32
	var ap, aq, f, ar, as, x, at, au, y, z, av, aw, ax, ay, az, A int32
	var aA, aB, h, B, aC, aD, aE, aF, aG, aH, aI, C, aJ, aK, i, j int32
	var aL, D, aM, aN, E, aO, aP, aQ, aR, aS, aT, aU, F, aV, aW, aX int32
	var G, aY, t, aZ, e, a0, a1, a2, a3, a4, a5, a6, a7, k, a8, a9 int32
	var ba, bb, bc, bd, be, bf, H, I, bg, bh, J, bi, bj, bk, bl, bm int32
	var bn, K, bo, bp, bq, br, bs, L, N, bt, g, bu, bv, bw, bx, by int32
	var bz, bA, bB, l, bC, bD, bE, bF, bG, bH, bI, bJ, O, P, bK, bL int32
	var Q, bM, bN, bO, bP, bQ, bR, R, bS, bT, bU, bV, bW, S, bX, u int32
	var bY, T, bZ, b0, b1, b2, b3, U, b4, b5, n, V, b6, b7, b8, b9 int32
	var ca, cb, cc, W, cd, ce, o, p, cf, X, cg, ch, Y, ci, cj, ck int32
	var cl, cm, cn, co, Z, cp, cq, cr, aa, cs, ab, ct, q, r, s, cu int32
	var cv, cw, cx, cy, cz, ac, cA, cB, cC int32
	v = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	d = l0
	c = l1
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	f = v
j:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto k
	}
	x = c & 1
l:
	if ar|x == 0 {
		goto m
	}
n:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(f == y) != 0 {
		goto o
	}
	t = d
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	e = t
b:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	g = e
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	u = c
u:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
	ab = g
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = ai
	c = aj
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	m.StepsLeft = b
	return 0
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	f = aq
	goto j
k:
	x = v
	goto l
m:
	if c == 0 {
		e = d
		goto b
	}
	if c&2 != 0 {
		e = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 10 {
		e = d
		goto b
	}
	goto n
o:
	z = 0
	av = m.G1
	if av == 2 {
		goto y
	}
	h = d
	B = z
z:
	aC = m.G1
	if aC == 2 {
		goto A
	}
	C = z
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	j = B
D:
	aL = m.G1
	D = 0
	if base.B2i32(aL == D)|base.B2i32(C == D) != 0 {
		goto E
	}
	E = h
F:
	aO = m.G1
	if aO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		q = d
		r = c
		s = 0
		goto a
	}
	t = G
	goto p
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = aA
	B = aB
	goto z
H:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	G = 0
	goto c
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	C = aI
	goto B
C:
	aK = m.G0
	i = aK - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	j = i
	goto D
E:
	m.StepsLeft = b - 1
	aM = Fn1388(m, 2, j)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto H
	}
	E = aM
	goto F
G:
	m.G0 = j + 16
	G = E
	goto c
q:
	m.StepsLeft = b
	return t
r:
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	k = e
J:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	H = 0
L:
	if base.B2i32(a8 == 0)|base.B2i32(H == 0) != 0 {
		goto M
	}
	J = k
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	bt = m.G1
	if bt == N {
		q = e
		r = c
		s = N
		goto a
	}
	g = L
	goto s
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto J
P:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + K
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = k
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + K
	L = 0
	goto d
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	H = bf
	goto L
M:
	I = 1
	m.StepsLeft = b - 1
	bg = Fn4087(m, k, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == I {
		goto P
	}
	J = bg
	goto N
O:
	L = J
	goto d
t:
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	l = c
R:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto S
	}
	O = 0
T:
	if base.B2i32(bC == 0)|base.B2i32(O == 0) != 0 {
		goto U
	}
	Q = l
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bX = m.G1
	if bX == 1 {
		q = g
		r = c
		s = 2
		goto a
	}
	u = S
	goto u
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	l = bB
	goto R
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + R
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = l
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + R
	S = 0
	goto e
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto T
U:
	P = 1
	m.StepsLeft = b - 1
	bK = Fn4087(m, l, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == P {
		goto X
	}
	Q = bK
	goto V
W:
	S = Q
	goto e
v:
	T = 0
	bZ = m.G1
	if bZ == 2 {
		goto Y
	}
	n = g
	V = T
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	W = T
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	p = V
ad:
	cf = m.G1
	X = 0
	if base.B2i32(cf == X)|base.B2i32(W == X) != 0 {
		goto ae
	}
	Y = n
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		q = g
		r = u
		s = 3
		goto a
	}
	ab = aa
	goto w
Y:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = b4
	V = b5
	goto Z
ah:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = p
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	aa = 0
	goto f
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	W = cc
	goto ab
ac:
	ce = m.G0
	o = ce - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	p = o
	goto ad
ae:
	m.StepsLeft = b - 1
	cg = Fn1388(m, 2, p)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ah
	}
	Y = cg
	goto af
ag:
	m.G0 = p + 16
	aa = Y
	goto f
x:
	m.StepsLeft = b
	return ab
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, d, c, p, q int32
	var s, af, ag, ah, ai, aj, ak, al, e, am, F, t, an, ao, ap, aq int32
	var ar, u, as, at, au, h, G, H, av, aw, ax, ay, az, aA, aB, I int32
	var aC, aD, aE, v, w, aF, J, aG, aH, K, aI, aJ, aK, aL, aM, aN int32
	var aO, x, aP, aQ, aR, L, aS, f, aT, N, aU, aV, aW, aX, r, aY int32
	var y, aZ, a0, a1, a2, a3, z, a4, a5, a6, i, O, P, a7, a8, a9 int32
	var ba, bb, bc, bd, Q, be, bf, bg, A, B, bh, R, bi, bj, S, bk int32
	var bl, bm, bn, bo, bp, bq, C, br, bs, bt, T, bu, D, bv, U, bw int32
	var j, k, l, n, bx, by, bz, bA, bB, bC, o, bD, bE, bF int32
	E = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	d = l0
	c = l1
	p = l2
	q = l3
	s = E
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	e = E
h:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(e == F) != 0 {
		goto i
	}
	f = s
j:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
l:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 2) != 0 {
		goto m
	}
	r = d
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 3) != 0 {
		goto o
	}
	D = c
p:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 4) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aa
	c = ae
	p = ab
	q = ac
	s = ad
	goto f
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = n
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto h
i:
	t = 0
	an = m.G1
	if an == 2 {
		goto r
	}
	h = c
	G = t
	H = t
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	I = t
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	v = G
	w = H
w:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(I == J) != 0 {
		goto x
	}
	K = h
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		j = d
		k = c
		l = s
		n = 0
		goto a
	}
	f = L
	goto j
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h = as
	G = au
	H = at
	goto s
A:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	L = 0
	goto c
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	I = aB
	goto u
v:
	m.StepsLeft = b - 1
	aD = Fn7293(m, h)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	v = aD
	w = aE
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn5581(m, h, v, w)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto A
	}
	K = aG
	goto y
z:
	L = K
	goto c
k:
	m.StepsLeft = b - 1
	Fn6218(m, d, f, p, q, 2)
	a = m.M
	b = m.StepsLeft
	N = 1
	aU = m.G1
	if aU == N {
		j = d
		k = c
		l = f
		n = N
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	aW = Fn1717(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		j = d
		k = c
		l = f
		n = 2
		goto a
	}
	r = aW
	goto n
o:
	y = 0
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	i = c
	O = y
	P = y
C:
	a7 = m.G1
	if a7 == 2 {
		goto D
	}
	Q = y
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	A = O
	B = P
G:
	bh = m.G1
	R = 0
	if base.B2i32(bh == R)|base.B2i32(Q == R) != 0 {
		goto H
	}
	S = i
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		j = r
		k = c
		l = f
		n = 3
		goto a
	}
	D = T
	goto p
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	i = a4
	O = a6
	P = a5
	goto C
K:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	T = 0
	goto d
D:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Q = bd
	goto E
F:
	m.StepsLeft = b - 1
	bf = Fn7293(m, i)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, _consts[17]))
	A = bf
	B = bg
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn5581(m, i, A, B)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto K
	}
	S = bi
	goto I
J:
	T = S
	goto d
q:
	U = 1
	m.StepsLeft = b - 1
	Fn6218(m, r, D, p, q, U)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == U {
		j = r
		k = D
		l = f
		n = 4
		goto a
	}
	goto b
	goto b
}
func Fn1820(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, P, Q, R, S, h, T, U, V, W, f, s, t, u, X int32
	var Y, Z, aa, ab, ac, ad, v, ae, af, w, x, ag, j, k, ah, y int32
	var z, A, B, ai, aj, l, C, d, n, e, D, E, o, ak, F, al int32
	var am, an, ao, ap, aq, ar, G, as, at, au, av, aw, ax, ay, H, az int32
	var aA, g, aB, I, J, K, aC, p, q, r, aD, L, aE, aF, aG, aH int32
	var aI, aJ, aK, N, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, i, aY, aZ, a0 int32
	c = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	f = l0
	s = c
	t = c
	u = c
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	v = c
g:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = w + 16
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	k = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if k == j {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = *(*int32)(unsafe.Add(a, uint32(k+16)))
	z = y
	A = ah
	B = y + 32
j:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if ai == A {
		goto k
	}
	l = j
l:
	C = *(*int32)(unsafe.Add(a, uint32(w+20)))
	d = C
	n = ag
	e = l
	D = base.B2i32(l == C)
m:
	if D != 0 {
		goto n
	}
	E = 1
o:
	o = 0
	ak = m.G1
	if base.B2i32(ak == o)|base.B2i32(v == o) != 0 {
		goto p
	}
	F = o
q:
	if F != 0 {
		goto r
	}
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = T
	s = U
	t = W
	u = V
	goto e
u:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	v = ad
	goto g
h:
	d = s
	n = t
	e = u
	D = c
	goto m
i:
	z = 0
	A = c
	B = 32
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(z+36)))
	l = aj
	goto l
n:
	E = ae
	goto o
p:
	F = E
	goto q
r:
	al = m.G1
	if al == 2 {
		goto v
	}
	G = f
w:
	as = m.G1
	if as == 2 {
		goto x
	}
	H = 0
y:
	az = m.G1
	if az == 0 {
		goto z
	}
	r = G
A:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(H == L) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
a:
	aQ = m.G1
	if aQ == 1 {
		goto u
	}
	goto s
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	G = ar
	goto w
E:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + N
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = r
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + N
	goto a
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = ay
	goto y
z:
	aA = m.G0
	g = aA - 16
	m.G0 = g
	if !(uint32(d) <= uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		r = g
		goto A
	}
	if uint32(e) <= uint32(d) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	J = I + 36
	K = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		q = K
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	p = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	if p != 0 {
		q = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I+32))) = 0
b:
	m.G0 = g + 16
	goto a
c:
	if uint32(d) < uint32(q) {
		K = q
		goto F
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn2330(m, 16782729, r)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto E
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return n
}
func Fn1834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, x, j, y, z, d, k, A, B, C, D, E int32
	var F, G, h, H, I, l, c, J, n, K, L, e, N, O, f, P int32
	var o, Q, R, g, S, T, U, V, W, p, X, q, r, Y, Z, aa int32
	var ab, ac, ad, s, ae, af, ag int32
	i = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	d = l0
	k = i
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	h = i
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = k
g:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(h == n) != 0 {
		goto h
	}
	e = d
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	f = e
k:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	R = m.G1
	if R == 0 {
		goto n
	}
	g = f
o:
	S = m.G1
	if S == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = y
	k = z
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 8
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	h = G
	goto e
f:
	I = m.G0
	l = I - 16
	m.G0 = l
	c = l
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn2338(m, d, 17836944)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		q = d
		r = 0
		goto a
	}
	e = K
	goto i
j:
	if e != 0 {
		g = e
		goto o
	}
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	f = O
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, f, 16816278, 0)
	a = m.M
	b = m.StepsLeft
	o = 1
	Q = m.G1
	if Q == o {
		q = f
		r = o
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(g+72)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))))
	V = U & 247
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = W + 140
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = X - 1
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, n, y, z, A, c, f, o, B, C, D, E int32
	var F, G, H, d, I, q, J, K, e, L, N, r, O, g, P, Q int32
	var h, R, S, T, i, U, V, W, s, X, j, k, l, Y, Z, aa int32
	var ab, ac, ad, p, ae, af, ag int32
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	f = l1
	o = l2
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	d = 0
e:
	I = m.G1
	q = 0
	if base.B2i32(I == q)|base.B2i32(d == q) != 0 {
		goto f
	}
	e = f
g:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
	g = c
i:
	P = m.G1
	if P == 0 {
		goto j
	}
	h = g
k:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(d == 2) != 0 {
		goto l
	}
m:
	T = m.G1
	if T == 0 {
		goto n
	}
	i = h
o:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(d == 3) != 0 {
		goto p
	}
	s = i
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = y
	f = z
	o = A
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = l
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	d = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn2447(m, c, f)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		j = c
		k = f
		l = 0
		goto a
	}
	e = J
	goto g
h:
	m.StepsLeft = b - 1
	N = Fn2338(m, o, 17836944)
	a = m.M
	b = m.StepsLeft
	r = 1
	O = m.G1
	if O == r {
		j = c
		k = e
		l = r
		goto a
	}
	g = N
	goto i
j:
	if g != 0 {
		i = g
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	h = Q
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, h, 16816278, 0)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		j = h
		k = e
		l = 2
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	V = Fn1838(m, i, e)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		j = i
		k = e
		l = 3
		goto a
	}
	s = V
	goto q
r:
	m.StepsLeft = b
	return s
}
func Fn1891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, v, K, L, h, d, N, O, P, Q, R, S int32
	var T, e, U, w, V, W, c, X, x, Y, Z, y, f, aa, ab, z int32
	var ac, i, ad, j, ae, af, k, ag, ah, ai, aj, ak, al, l, am, an int32
	var ao, g, n, o, ap, aq, ar, as, at, au, av, p, aw, A, ax, ay int32
	var q, az, B, aA, aB, C, D, aC, aD, aE, aF, aG, aH, r, aI, aJ int32
	var aK, aL, aM, aN, s, t, u, aO, aP, aQ, aR, aS, aT, E, aU, aV int32
	var aW int32
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
	d = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	e = 0
f:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(e == w) != 0 {
		goto g
	}
	c = h
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	f = d
j:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
	i = f
l:
	ad = m.G1
	if ad != 0 {
		goto m
	}
	j = base.B2i32(0 <= i)
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	k = j
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
t:
	aN = m.G1
	if aN == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = K
	d = L
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto f
g:
	m.StepsLeft = b - 1
	V = Fn1903(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		s = h
		t = d
		u = 0
		goto a
	}
	c = V
	goto h
i:
	x = c + 12
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Y&32 != 0 {
		goto v
	}
	y = x
w:
	f = y
	goto j
v:
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Z
	goto w
k:
	m.StepsLeft = b - 1
	ab = Fn5659(m, 1274, f, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	z = 1
	ac = m.G1
	if ac == z {
		s = c
		t = f
		u = z
		goto a
	}
	i = ab
	goto l
m:
	j = i
	goto n
o:
	if j != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	k = af
	goto p
q:
	ah = m.G1
	if ah == 2 {
		goto x
	}
	g = 16811972
	n = k
	o = c
y:
	ap = m.G1
	if ap == 2 {
		goto z
	}
	p = 0
A:
	aw = m.G1
	A = 0
	if base.B2i32(aw == A)|base.B2i32(p == A) != 0 {
		goto B
	}
	q = g
C:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
G:
	aL = m.G1
	if aL == 1 {
		s = c
		t = k
		u = 2
		goto a
	}
	goto r
x:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = am
	n = an
	o = ao
	goto y
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = D
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	goto G
z:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	p = av
	goto A
B:
	m.StepsLeft = b - 1
	ax = Fn2411(m, g, n, o)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		C = g
		D = 0
		goto b
	}
	q = ax
	goto C
D:
	m.StepsLeft = b - 1
	Fn2434(m, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	aA = m.G1
	if aA == B {
		C = q
		D = B
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return 1
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, ag, ah, ai, aj, J, ak, al, e, k, am, an, ao, ap, aq int32
	var ar, as, g, at, w, au, x, K, L, N, av, aw, O, h, ax, ay int32
	var az, aA, aB, i, aC, aD, aE, aF, aG, c, P, Q, y, z, aH, aI int32
	var aJ, aK, aL, aM, aN, l, aO, R, n, o, aP, S, aQ, T, aR, aS int32
	var d, aT, p, A, q, r, aU, U, V, s, t, aV, W, aW, aX, X int32
	var aY, Y, B, aZ, a0, Z, a1, aa, ab, C, D, a2, a3, a4, a5, ac int32
	var f, a6, E, F, G, H, I, a7, a8, a9, ba, bb, bc, j, bd, be int32
	var bf, bg, bh, bi, ad, bj, bk, bl, bm, bn, bo, bp, u, bq, br, bs int32
	var bt, bu, bv, ae, bw, bx, by int32
	_ = bi
	v = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	e = l0
	k = l1
h:
	am = m.G1
	if am == 2 {
		goto i
	}
	g = v
j:
	at = m.G1
	if at != 0 {
		goto k
	}
	w = base.B2i32(e == 0)
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	L = w
	N = v
n:
	av = m.G1
	if av == 0 {
		goto o
	}
p:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(g == O) != 0 {
		goto q
	}
d:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
b:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = ak
	k = al
	goto h
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = u
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = e
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = k
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	m.StepsLeft = b
	return
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto j
k:
	w = v
	goto l
m:
	if w != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	K = x & 31
	if K == 27 {
		goto b
	}
	if x&2048 != 0 {
		goto b
	}
	L = x
	N = base.B2i32(K != 5)
	goto n
o:
	if N != 0 {
		goto d
	}
	if L&49152 == 0 {
		goto d
	}
	goto p
q:
	h = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	c = e
	P = h
	Q = h
	y = h
	z = h
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	l = h
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	n = P
	o = Q
E:
	aP = m.G1
	if o != 0 {
		goto F
	}
	S = 1
G:
	if S == 0 {
		f = n
		goto a
	}
	aQ = m.G1
	T = 0
	if base.B2i32(aQ == T)|base.B2i32(l == T) != 0 {
		goto H
	}
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	p = n
	A = o
	q = y
	r = z
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	s = p
	t = A
M:
	aV = m.G1
	if t != 0 {
		goto N
	}
	W = 1
O:
	if W != 0 {
		goto P
	}
	B = s
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
	aa = B
	ab = t
S:
	C = aa
	D = ab
T:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 2) != 0 {
		goto U
	}
V:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
	ac = C
X:
	f = ac
a:
	a6 = m.G1
	if a6 == 0 {
		goto Y
	}
f:
	bg = m.G1
	if bg == 1 {
		u = 0
		goto c
	}
	goto d
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aC
	P = aG
	Q = aD
	y = aF
	z = aE
	goto A
e:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	goto f
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	l = aN
	goto C
D:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	n = R
	o = base.B2i32(R&1074321408 == 0)
	goto E
F:
	S = aP
	goto G
H:
	m.StepsLeft = b - 1
	Fn5221(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		E = n
		F = o
		G = y
		H = z
		I = 0
		goto e
	}
	goto I
J:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		f = d
		goto a
	}
	if d&1073745920 == 0 {
		f = d
		goto a
	}
	if c == 0 {
		f = d
		goto a
	}
	if c&3 != 0 {
		f = d
		goto a
	}
	if d&31 == 27 {
		f = d
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = d
	A = 1
	q = base.B2i32(uint32(d&532676608) < 12582912)
	r = aT
	goto K
L:
	if q != 0 {
		C = p
		D = A
		goto T
	}
	U = 127
	V = int32(uint32(p)>>22) & U
	s = V
	t = base.B2i32(V != U)
	goto M
N:
	W = aV
	goto O
P:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 1) != 0 {
		goto Z
	}
	Y = s
aa:
	B = Y
	goto Q
Z:
	m.StepsLeft = b - 1
	aX = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aY = m.G1
	if aY == X {
		E = s
		F = t
		G = q
		H = r
		I = X
		goto e
	}
	Y = aX
	goto aa
R:
	m.StepsLeft = b - 1
	a0 = Fn1951(m, B)
	a = m.M
	b = m.StepsLeft
	Z = a0 + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = Z
	ab = a1
	goto S
U:
	m.StepsLeft = b - 1
	Fn5213(m, c, r, 0, D)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		E = C
		F = D
		G = q
		H = r
		I = 2
		goto e
	}
	goto V
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = a5
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto f
r:
	m.StepsLeft = b - 1
	bi = Fn1965(m, k)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bj = m.G1
	if bj == ad {
		u = ad
		goto c
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn1970(m, e, k)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		u = 2
		goto c
	}
	goto u
v:
	m.StepsLeft = b
	return
w:
	m.StepsLeft = b - 1
	Fn2415(m, e)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		u = 3
		goto c
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, z, A, B, C, f, D, E, F, G, e, c, n, o, H int32
	var I, J, K, L, N, O, k, P, Q, p, R, g, d, S, q, T int32
	var U, h, V, r, W, l, s, X, t, Y, Z, aa, u, v, w, x int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj int32
	j = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	c = l1
	n = j
	o = j
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	k = j
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	g = n
	d = o
g:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(k == q) != 0 {
		goto h
	}
	h = g
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	l = e
	s = c
k:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = D
	c = G
	n = E
	o = F
	goto c
a:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	k = O
	goto e
f:
	Q = m.G0
	p = Q - 16
	m.G0 = p
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	g = R
	d = p
	goto g
h:
	m.StepsLeft = b - 1
	T = m.T0[g].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = e
		v = c
		w = g
		x = 0
		goto a
	}
	h = T
	goto i
j:
	if h != 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	l = W
	s = r
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, l, 16804278, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	Y = m.G1
	if Y == t {
		u = l
		v = s
		w = h
		x = t
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn1991(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, k, z, A, l, n, B, C, D, E, F int32
	var G, H, o, I, J, d, K, g, p, L, N, h, i, c, O, q int32
	var P, Q, j, R, r, S, T, s, e, U, V, W, X, Y, Z, aa int32
	var t, ab, ac, ad int32
	f = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	l = f
	n = f
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	o = f
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	d = n
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	i = l
	c = d
i:
	O = m.G1
	q = 0
	if base.B2i32(O == q)|base.B2i32(o == q) != 0 {
		goto j
	}
	j = i
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	s = c
m:
	e = s
a:
	U = m.G1
	if U == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = A
	n = z
	goto c
o:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = H
	goto e
f:
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	d = J
	goto g
h:
	if d != 0 {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if !(0 <= g) {
		i = g
		c = 0
		goto i
	}
	p = g & 16777215
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	if p < L {
		goto p
	}
	h = 0
q:
	*(*int32)(unsafe.Add(a, _consts[23])) = h
	m.StepsLeft = b
	return h
p:
	N = *(*int32)(unsafe.Add(a, uint32(p*12)+uint32(_consts[26])))
	h = N
	goto q
j:
	m.StepsLeft = b - 1
	P = Fn1987(m)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto o
	}
	j = P
	goto k
l:
	if j < 0 {
		e = c
		goto a
	}
	r = j & 16777215
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	if S <= r {
		e = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r*12)+uint32(_consts[26])))
	s = T
	goto m
n:
	m.StepsLeft = b
	return e
}
func Fn2000(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, n, Y, Z, aa, e, D, f, ab, ac, ad int32
	var ae, af, ag, ah, g, ai, aj, E, c, ak, F, al, am, h, an, ao int32
	var o, ap, aq, ar, as, at, G, au, av, i, H, aw, ax, ay, az, aA int32
	var aB, aC, I, aD, aE, p, aF, J, aG, aH, K, aI, aJ, aK, aL, aM int32
	var aN, aO, L, aP, aQ, aR, N, O, aS, q, aT, aU, r, s, aV, P int32
	var aW, aX, aY, aZ, a0, j, a1, a2, a3, a4, t, u, v, Q, a5, a6 int32
	var a7, a8, a9, ba, bb, R, bc, bd, d, w, x, be, S, y, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, k, bo, bp, bq, br, bs, bt, z, A int32
	var B, bu, bv, bw, bx, by, bz, C, bA, bB, bC int32
	_ = bf
	l = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	D = l
	f = l
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	g = l
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	c = D
i:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(g == F) != 0 {
		goto j
	}
	h = e
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	q = h
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	r = q
	s = f
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = Y
	D = aa
	f = Z
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = B
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	m.StepsLeft = b
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = ah
	goto g
h:
	aj = m.G0
	E = aj - 16
	m.G0 = E
	c = E
	goto i
j:
	m.StepsLeft = b - 1
	al = Fn1942(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		z = e
		A = f
		B = 0
		goto a
	}
	h = al
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	goto m
n:
	o = 0
	ap = m.G1
	if ap == 2 {
		goto u
	}
	i = o
	H = o
v:
	aw = m.G1
	if aw == 2 {
		goto w
	}
	I = o
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	p = H
z:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(I == J) != 0 {
		goto A
	}
	K = i
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 1
	aS = m.G1
	if aS == O {
		z = h
		A = f
		B = O
		goto a
	}
	q = N
	goto o
u:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = au
	H = av
	goto v
D:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	N = 0
	goto b
w:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = aC
	goto x
y:
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	p = aE
	goto z
A:
	m.StepsLeft = b - 1
	aG = Fn1386(m, p, i)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto D
	}
	K = aG
	goto B
C:
	N = K
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aU = *(*int32)(unsafe.Add(a, _consts[28]))
	r = aU
	s = c + 8
	goto q
r:
	P = 0
	aW = m.G1
	if aW == 2 {
		goto E
	}
	t = r
	u = 1316
	v = s
	Q = P
F:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	R = P
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	w = u
	x = Q
J:
	be = m.G1
	S = 0
	if base.B2i32(be == S)|base.B2i32(R == S) != 0 {
		goto K
	}
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	br = m.G1
	if br == 1 {
		z = r
		A = s
		B = 2
		goto a
	}
	goto s
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = a1
	u = a2
	v = a3
	Q = a4
	goto F
N:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = y
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	goto c
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = bb
	goto H
I:
	bd = m.G0
	d = bd - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	w = d + 8
	x = d
	goto J
K:
	y = 0
	m.StepsLeft = b - 1
	bf = Fn5196(m, t, 3216, y, w, y)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto N
	}
	goto L
M:
	m.G0 = x + 16
	goto c
t:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
}
func Fn2034(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aK, aL, aM, aN, aO, ah, aP, aQ, d, ai, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, aZ, a0, a1, n, a2, a3, a4, aj, a5, a6, ak, o int32
	var a7, al, a8, a9, p, ba, q, bb, bc, bd, be, bf, e, bg, bh, bi int32
	var bj, bk, bl, r, G, H, I, J, am, bm, bn, bo, bp, bq, br, bs int32
	var an, bt, bu, K, bv, ao, bw, bx, ap, by, bz, bA, bB, bC, bD, bE int32
	var f, bF, bG, bH, aq, ar, bI, L, bJ, s, N, bK, t, bL, bM, bN int32
	var bO, bP, O, bQ, bR, bS, as, at, au, bT, bU, bV, bW, bX, bY, bZ int32
	var u, b0, b1, b2, b3, k, l, v, b4, av, b5, aw, b6, b7, P, b8 int32
	var w, b9, ca, ax, cb, g, cc, ay, Q, cd, ce, cf, az, cg, R, S int32
	var T, ch, ci, cj, ck, cl, cm, U, cn, co, cp, V, cq, x, cr, y int32
	var cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, W, z, X, A int32
	var Y, aA, cD, cE, cF, cG, cH, cI, cJ, Z, cK, cL, c, aa, B, ab int32
	var C, cM, aB, ac, cN, aC, aD, cO, cP, ad, cQ, cR, ae, af, cS, cT int32
	var aE, cU, cV, aF, aG, aH, aI, cW, cX, cY, cZ, c0, c1, i, c2, c3 int32
	var c4, c5, c6, D, E, F, c7, c8, c9, da, db, dc, aJ, dd, de, df int32
	_ = cT
	ag = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	d = l0
	ai = ag
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	j = ag
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	n = ai
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	o = n
n:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(j == al) != 0 {
		goto o
	}
	p = o
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	L = d
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	s = L
	N = p
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	x = N
v:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	c6 = m.G1
	if c6 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aP
	ai = aQ
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = E
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto j
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a1 = Fn6142(m, a0)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(a1 != 0)
	goto l
m:
	if n != 0 {
		s = d
		N = n
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	aj = Fn6153(m, a4)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto z
	}
	ak = 0
A:
	o = ak
	goto n
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ak = a6
	goto A
o:
	m.StepsLeft = b - 1
	a8 = Fn5587(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		D = d
		E = o
		F = 0
		goto a
	}
	p = a8
	goto p
q:
	q = 0
	bb = m.G1
	if bb == 2 {
		goto B
	}
	r = d
	G = p
	H = q
	I = q
	J = 1375
	am = q
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	an = q
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	K = am
G:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(an == ao) != 0 {
		goto H
	}
	ap = r
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bI = m.G1
	if bI == ar {
		D = d
		E = p
		F = ar
		goto a
	}
	L = aq
	goto r
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = bg
	G = bh
	H = bi
	I = bj
	J = bk
	am = bl
	goto C
K:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto d
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto E
F:
	m.StepsLeft = b - 1
	bu = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	K = bu
	goto G
H:
	m.StepsLeft = b - 1
	bw = Fn2166(m, r, G, H, I, J, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto K
	}
	ap = bw
	goto I
J:
	aq = ap
	goto d
s:
	m.StepsLeft = b
	return L
u:
	t = 0
	bL = m.G1
	if bL == 2 {
		goto L
	}
	as = t
	at = t
	au = t
M:
	bT = m.G1
	if bT == 2 {
		goto N
	}
	u = t
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	k = as
	l = at
	v = au
Q:
	b4 = m.G1
	if l != 0 {
		goto R
	}
	av = 1
S:
	if av != 0 {
		goto T
	}
	w = k
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto V
	}
	g = w
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	Q = l
Y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
	az = Q
aa:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = m.G1
	if cq == 1 {
		D = s
		E = N
		F = 2
		goto a
	}
	x = V
	goto v
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = bQ
	at = bS
	au = bR
	goto M
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	V = 0
	goto b
N:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = bZ
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	b2 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	k = b1
	l = base.B2i32(b2 == 0)
	v = b3
	goto Q
R:
	av = b4
	goto S
T:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(u == aw) != 0 {
		goto ac
	}
	P = k
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	w = P
	goto U
ac:
	m.StepsLeft = b - 1
	b6 = Fn2662(m, v, k, 8199, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		R = k
		S = l
		T = 0
		goto c
	}
	P = b6
	goto ad
ae:
	V = P
	goto b
V:
	m.StepsLeft = b - 1
	ca = Fn2662(m, v, w, 7, 20)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cb = m.G1
	if cb == ax {
		R = w
		S = l
		T = ax
		goto c
	}
	g = ca
	goto W
X:
	ay = g + 12
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	Q = ay
	goto Y
Z:
	m.StepsLeft = b - 1
	ce = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		R = g
		S = Q
		T = 2
		goto c
	}
	az = ce
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = az
	V = g
	goto b
w:
	y = 0
	cs = m.G1
	if cs == 2 {
		goto af
	}
	W = s
	z = 3073
	X = y
	A = 1385
	Y = x
	aA = y
ag:
	cD = m.G1
	if cD == 2 {
		goto ah
	}
	Z = y
ai:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	B = W
	ab = X
	C = aA
ak:
	cM = m.G1
	if B != 0 {
		goto al
	}
	aB = 1
am:
	ac = 0
	cN = m.G1
	if base.B2i32(cN == ac)|base.B2i32(Z == ac) != 0 {
		goto an
	}
	aC = ac
ao:
	if aC != 0 {
		goto ap
	}
	ad = ab
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ae = B
	af = z
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		D = s
		E = x
		F = 3
		goto a
	}
	goto x
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cx
	z = cy
	X = cz
	A = cA
	Y = cB
	aA = cC
	goto ag
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aI
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
ah:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto ai
aj:
	cL = m.G0
	c = cL - 32
	m.G0 = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	B = base.B2i32(A == aa)
	ab = aa
	C = c
	goto ak
al:
	aB = cM
	goto am
an:
	aC = aB
	goto ao
ap:
	aD = 0
	m.StepsLeft = b - 1
	cO = Fn4356(m, A, Y, aD, -1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aF = B
		aG = z
		aH = ab
		aI = aD
		goto f
	}
	ad = cO
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = C + 12
	af = cR
	goto as
at:
	m.StepsLeft = b - 1
	cT = Fn6306(m, 3737, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cU = m.G1
	if cU == aE {
		aF = ae
		aG = af
		aH = ad
		aI = aE
		goto f
	}
	goto au
av:
	m.G0 = C + 32
	goto e
y:
	m.StepsLeft = b
	return x
}
func Fn2035(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aK, aL, aM, aN, aO, ah, aP, aQ, d, ai, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, aZ, a0, a1, n, a2, a3, a4, aj, a5, a6, ak, o int32
	var a7, al, a8, a9, p, ba, q, bb, bc, bd, be, bf, e, bg, bh, bi int32
	var bj, bk, bl, r, G, H, I, J, am, bm, bn, bo, bp, bq, br, bs int32
	var an, bt, bu, K, bv, ao, bw, bx, ap, by, bz, bA, bB, bC, bD, bE int32
	var f, bF, bG, bH, aq, ar, bI, L, bJ, s, N, bK, t, bL, bM, bN int32
	var bO, bP, O, bQ, bR, bS, as, at, au, bT, bU, bV, bW, bX, bY, bZ int32
	var u, b0, b1, b2, b3, k, l, v, b4, av, b5, aw, b6, b7, P, b8 int32
	var w, b9, ca, ax, cb, g, cc, ay, Q, cd, ce, cf, az, cg, R, S int32
	var T, ch, ci, cj, ck, cl, cm, U, cn, co, cp, V, cq, x, cr, y int32
	var cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, W, z, X, A int32
	var Y, aA, cD, cE, cF, cG, cH, cI, cJ, Z, cK, cL, c, aa, B, ab int32
	var C, cM, aB, ac, cN, aC, aD, cO, cP, ad, cQ, cR, ae, af, cS, cT int32
	var aE, cU, cV, aF, aG, aH, aI, cW, cX, cY, cZ, c0, c1, i, c2, c3 int32
	var c4, c5, c6, D, E, F, c7, c8, c9, da, db, dc, aJ, dd, de, df int32
	_ = cT
	ag = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	d = l0
	ai = ag
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	j = ag
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	n = ai
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	o = n
n:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(j == al) != 0 {
		goto o
	}
	p = o
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	L = d
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	s = L
	N = p
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	x = N
v:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	c6 = m.G1
	if c6 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aP
	ai = aQ
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = E
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto j
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a1 = Fn6142(m, a0)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(a1 != 0)
	goto l
m:
	if n != 0 {
		s = d
		N = n
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	aj = Fn6153(m, a4)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto z
	}
	ak = 0
A:
	o = ak
	goto n
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ak = a6
	goto A
o:
	m.StepsLeft = b - 1
	a8 = Fn5587(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		D = d
		E = o
		F = 0
		goto a
	}
	p = a8
	goto p
q:
	q = 0
	bb = m.G1
	if bb == 2 {
		goto B
	}
	r = d
	G = p
	H = q
	I = q
	J = 1375
	am = q
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	an = q
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	K = am
G:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(an == ao) != 0 {
		goto H
	}
	ap = r
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bI = m.G1
	if bI == ar {
		D = d
		E = p
		F = ar
		goto a
	}
	L = aq
	goto r
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = bg
	G = bh
	H = bi
	I = bj
	J = bk
	am = bl
	goto C
K:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto d
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto E
F:
	m.StepsLeft = b - 1
	bu = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	K = bu
	goto G
H:
	m.StepsLeft = b - 1
	bw = Fn2166(m, r, G, H, I, J, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto K
	}
	ap = bw
	goto I
J:
	aq = ap
	goto d
s:
	m.StepsLeft = b
	return L
u:
	t = 0
	bL = m.G1
	if bL == 2 {
		goto L
	}
	as = t
	at = t
	au = t
M:
	bT = m.G1
	if bT == 2 {
		goto N
	}
	u = t
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	k = as
	l = at
	v = au
Q:
	b4 = m.G1
	if l != 0 {
		goto R
	}
	av = 1
S:
	if av != 0 {
		goto T
	}
	w = k
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto V
	}
	g = w
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	Q = l
Y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
	az = Q
aa:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = m.G1
	if cq == 1 {
		D = s
		E = N
		F = 2
		goto a
	}
	x = V
	goto v
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = bQ
	at = bS
	au = bR
	goto M
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	V = 0
	goto b
N:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = bZ
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	b2 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	k = b1
	l = base.B2i32(b2 == 0)
	v = b3
	goto Q
R:
	av = b4
	goto S
T:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(u == aw) != 0 {
		goto ac
	}
	P = k
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	w = P
	goto U
ac:
	m.StepsLeft = b - 1
	b6 = Fn2662(m, v, k, 8199, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		R = k
		S = l
		T = 0
		goto c
	}
	P = b6
	goto ad
ae:
	V = P
	goto b
V:
	m.StepsLeft = b - 1
	ca = Fn2662(m, v, w, 7, 20)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cb = m.G1
	if cb == ax {
		R = w
		S = l
		T = ax
		goto c
	}
	g = ca
	goto W
X:
	ay = g + 12
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	Q = ay
	goto Y
Z:
	m.StepsLeft = b - 1
	ce = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		R = g
		S = Q
		T = 2
		goto c
	}
	az = ce
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = az
	V = g
	goto b
w:
	y = 0
	cs = m.G1
	if cs == 2 {
		goto af
	}
	W = s
	z = 3073
	X = y
	A = 1386
	Y = x
	aA = y
ag:
	cD = m.G1
	if cD == 2 {
		goto ah
	}
	Z = y
ai:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	B = W
	ab = X
	C = aA
ak:
	cM = m.G1
	if B != 0 {
		goto al
	}
	aB = 1
am:
	ac = 0
	cN = m.G1
	if base.B2i32(cN == ac)|base.B2i32(Z == ac) != 0 {
		goto an
	}
	aC = ac
ao:
	if aC != 0 {
		goto ap
	}
	ad = ab
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ae = B
	af = z
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		D = s
		E = x
		F = 3
		goto a
	}
	goto x
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cx
	z = cy
	X = cz
	A = cA
	Y = cB
	aA = cC
	goto ag
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aI
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
ah:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto ai
aj:
	cL = m.G0
	c = cL - 32
	m.G0 = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	B = base.B2i32(A == aa)
	ab = aa
	C = c
	goto ak
al:
	aB = cM
	goto am
an:
	aC = aB
	goto ao
ap:
	aD = 0
	m.StepsLeft = b - 1
	cO = Fn4356(m, A, Y, aD, -1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aF = B
		aG = z
		aH = ab
		aI = aD
		goto f
	}
	ad = cO
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = C + 12
	af = cR
	goto as
at:
	m.StepsLeft = b - 1
	cT = Fn6306(m, 3737, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cU = m.G1
	if cU == aE {
		aF = ae
		aG = af
		aH = ad
		aI = aE
		goto f
	}
	goto au
av:
	m.G0 = C + 32
	goto e
y:
	m.StepsLeft = b
	return x
}
func Fn2036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aK, aL, aM, aN, aO, ah, aP, aQ, d, ai, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, aZ, a0, a1, n, a2, a3, a4, aj, a5, a6, ak, o int32
	var a7, al, a8, a9, p, ba, q, bb, bc, bd, be, bf, e, bg, bh, bi int32
	var bj, bk, bl, r, G, H, I, J, am, bm, bn, bo, bp, bq, br, bs int32
	var an, bt, bu, K, bv, ao, bw, bx, ap, by, bz, bA, bB, bC, bD, bE int32
	var f, bF, bG, bH, aq, ar, bI, L, bJ, s, N, bK, t, bL, bM, bN int32
	var bO, bP, O, bQ, bR, bS, as, at, au, bT, bU, bV, bW, bX, bY, bZ int32
	var u, b0, b1, b2, b3, k, l, v, b4, av, b5, aw, b6, b7, P, b8 int32
	var w, b9, ca, ax, cb, g, cc, ay, Q, cd, ce, cf, az, cg, R, S int32
	var T, ch, ci, cj, ck, cl, cm, U, cn, co, cp, V, cq, x, cr, y int32
	var cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, W, z, X, A int32
	var Y, aA, cD, cE, cF, cG, cH, cI, cJ, Z, cK, cL, c, aa, B, ab int32
	var C, cM, aB, ac, cN, aC, aD, cO, cP, ad, cQ, cR, ae, af, cS, cT int32
	var aE, cU, cV, aF, aG, aH, aI, cW, cX, cY, cZ, c0, c1, i, c2, c3 int32
	var c4, c5, c6, D, E, F, c7, c8, c9, da, db, dc, aJ, dd, de, df int32
	_ = cT
	ag = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	d = l0
	ai = ag
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	j = ag
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	n = ai
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	o = n
n:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(j == al) != 0 {
		goto o
	}
	p = o
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	L = d
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	s = L
	N = p
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	x = N
v:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	c6 = m.G1
	if c6 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aP
	ai = aQ
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = E
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto j
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a1 = Fn6142(m, a0)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(a1 != 0)
	goto l
m:
	if n != 0 {
		s = d
		N = n
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	aj = Fn6153(m, a4)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto z
	}
	ak = 0
A:
	o = ak
	goto n
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ak = a6
	goto A
o:
	m.StepsLeft = b - 1
	a8 = Fn5587(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		D = d
		E = o
		F = 0
		goto a
	}
	p = a8
	goto p
q:
	q = 0
	bb = m.G1
	if bb == 2 {
		goto B
	}
	r = d
	G = p
	H = q
	I = q
	J = 1375
	am = q
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	an = q
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	K = am
G:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(an == ao) != 0 {
		goto H
	}
	ap = r
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bI = m.G1
	if bI == ar {
		D = d
		E = p
		F = ar
		goto a
	}
	L = aq
	goto r
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = bg
	G = bh
	H = bi
	I = bj
	J = bk
	am = bl
	goto C
K:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto d
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto E
F:
	m.StepsLeft = b - 1
	bu = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	K = bu
	goto G
H:
	m.StepsLeft = b - 1
	bw = Fn2166(m, r, G, H, I, J, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto K
	}
	ap = bw
	goto I
J:
	aq = ap
	goto d
s:
	m.StepsLeft = b
	return L
u:
	t = 0
	bL = m.G1
	if bL == 2 {
		goto L
	}
	as = t
	at = t
	au = t
M:
	bT = m.G1
	if bT == 2 {
		goto N
	}
	u = t
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	k = as
	l = at
	v = au
Q:
	b4 = m.G1
	if l != 0 {
		goto R
	}
	av = 1
S:
	if av != 0 {
		goto T
	}
	w = k
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto V
	}
	g = w
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	Q = l
Y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
	az = Q
aa:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = m.G1
	if cq == 1 {
		D = s
		E = N
		F = 2
		goto a
	}
	x = V
	goto v
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = bQ
	at = bS
	au = bR
	goto M
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	V = 0
	goto b
N:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = bZ
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	b2 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	k = b1
	l = base.B2i32(b2 == 0)
	v = b3
	goto Q
R:
	av = b4
	goto S
T:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(u == aw) != 0 {
		goto ac
	}
	P = k
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	w = P
	goto U
ac:
	m.StepsLeft = b - 1
	b6 = Fn2662(m, v, k, 8199, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		R = k
		S = l
		T = 0
		goto c
	}
	P = b6
	goto ad
ae:
	V = P
	goto b
V:
	m.StepsLeft = b - 1
	ca = Fn2662(m, v, w, 7, 20)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cb = m.G1
	if cb == ax {
		R = w
		S = l
		T = ax
		goto c
	}
	g = ca
	goto W
X:
	ay = g + 12
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	Q = ay
	goto Y
Z:
	m.StepsLeft = b - 1
	ce = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		R = g
		S = Q
		T = 2
		goto c
	}
	az = ce
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = az
	V = g
	goto b
w:
	y = 0
	cs = m.G1
	if cs == 2 {
		goto af
	}
	W = s
	z = 3073
	X = y
	A = 1387
	Y = x
	aA = y
ag:
	cD = m.G1
	if cD == 2 {
		goto ah
	}
	Z = y
ai:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	B = W
	ab = X
	C = aA
ak:
	cM = m.G1
	if B != 0 {
		goto al
	}
	aB = 1
am:
	ac = 0
	cN = m.G1
	if base.B2i32(cN == ac)|base.B2i32(Z == ac) != 0 {
		goto an
	}
	aC = ac
ao:
	if aC != 0 {
		goto ap
	}
	ad = ab
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ae = B
	af = z
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		D = s
		E = x
		F = 3
		goto a
	}
	goto x
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cx
	z = cy
	X = cz
	A = cA
	Y = cB
	aA = cC
	goto ag
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aI
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
ah:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto ai
aj:
	cL = m.G0
	c = cL - 32
	m.G0 = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	B = base.B2i32(A == aa)
	ab = aa
	C = c
	goto ak
al:
	aB = cM
	goto am
an:
	aC = aB
	goto ao
ap:
	aD = 0
	m.StepsLeft = b - 1
	cO = Fn4356(m, A, Y, aD, -1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aF = B
		aG = z
		aH = ab
		aI = aD
		goto f
	}
	ad = cO
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = C + 12
	af = cR
	goto as
at:
	m.StepsLeft = b - 1
	cT = Fn6306(m, 3737, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cU = m.G1
	if cU == aE {
		aF = ae
		aG = af
		aH = ad
		aI = aE
		goto f
	}
	goto au
av:
	m.G0 = C + 32
	goto e
y:
	m.StepsLeft = b
	return x
}
func Fn2038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aK, aL, aM, aN, aO, ah, aP, aQ, d, ai, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, aZ, a0, a1, n, a2, a3, a4, aj, a5, a6, ak, o int32
	var a7, al, a8, a9, p, ba, q, bb, bc, bd, be, bf, e, bg, bh, bi int32
	var bj, bk, bl, r, G, H, I, J, am, bm, bn, bo, bp, bq, br, bs int32
	var an, bt, bu, K, bv, ao, bw, bx, ap, by, bz, bA, bB, bC, bD, bE int32
	var f, bF, bG, bH, aq, ar, bI, L, bJ, s, N, bK, t, bL, bM, bN int32
	var bO, bP, O, bQ, bR, bS, as, at, au, bT, bU, bV, bW, bX, bY, bZ int32
	var u, b0, b1, b2, b3, k, l, v, b4, av, b5, aw, b6, b7, P, b8 int32
	var w, b9, ca, ax, cb, g, cc, ay, Q, cd, ce, cf, az, cg, R, S int32
	var T, ch, ci, cj, ck, cl, cm, U, cn, co, cp, V, cq, x, cr, y int32
	var cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, W, z, X, A int32
	var Y, aA, cD, cE, cF, cG, cH, cI, cJ, Z, cK, cL, c, aa, B, ab int32
	var C, cM, aB, ac, cN, aC, aD, cO, cP, ad, cQ, cR, ae, af, cS, cT int32
	var aE, cU, cV, aF, aG, aH, aI, cW, cX, cY, cZ, c0, c1, i, c2, c3 int32
	var c4, c5, c6, D, E, F, c7, c8, c9, da, db, dc, aJ, dd, de, df int32
	_ = cT
	ag = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	d = l0
	ai = ag
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	j = ag
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	n = ai
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	o = n
n:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(j == al) != 0 {
		goto o
	}
	p = o
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	L = d
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	s = L
	N = p
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	x = N
v:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	c6 = m.G1
	if c6 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aP
	ai = aQ
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = E
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto j
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a1 = Fn6142(m, a0)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(a1 != 0)
	goto l
m:
	if n != 0 {
		s = d
		N = n
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	aj = Fn6153(m, a4)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto z
	}
	ak = 0
A:
	o = ak
	goto n
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ak = a6
	goto A
o:
	m.StepsLeft = b - 1
	a8 = Fn5587(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		D = d
		E = o
		F = 0
		goto a
	}
	p = a8
	goto p
q:
	q = 0
	bb = m.G1
	if bb == 2 {
		goto B
	}
	r = d
	G = p
	H = q
	I = q
	J = 1375
	am = q
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	an = q
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	K = am
G:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(an == ao) != 0 {
		goto H
	}
	ap = r
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bI = m.G1
	if bI == ar {
		D = d
		E = p
		F = ar
		goto a
	}
	L = aq
	goto r
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = bg
	G = bh
	H = bi
	I = bj
	J = bk
	am = bl
	goto C
K:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto d
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto E
F:
	m.StepsLeft = b - 1
	bu = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	K = bu
	goto G
H:
	m.StepsLeft = b - 1
	bw = Fn2166(m, r, G, H, I, J, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto K
	}
	ap = bw
	goto I
J:
	aq = ap
	goto d
s:
	m.StepsLeft = b
	return L
u:
	t = 0
	bL = m.G1
	if bL == 2 {
		goto L
	}
	as = t
	at = t
	au = t
M:
	bT = m.G1
	if bT == 2 {
		goto N
	}
	u = t
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	k = as
	l = at
	v = au
Q:
	b4 = m.G1
	if l != 0 {
		goto R
	}
	av = 1
S:
	if av != 0 {
		goto T
	}
	w = k
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto V
	}
	g = w
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	Q = l
Y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
	az = Q
aa:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = m.G1
	if cq == 1 {
		D = s
		E = N
		F = 2
		goto a
	}
	x = V
	goto v
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = bQ
	at = bS
	au = bR
	goto M
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	V = 0
	goto b
N:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = bZ
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	b2 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	k = b1
	l = base.B2i32(b2 == 0)
	v = b3
	goto Q
R:
	av = b4
	goto S
T:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(u == aw) != 0 {
		goto ac
	}
	P = k
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	w = P
	goto U
ac:
	m.StepsLeft = b - 1
	b6 = Fn2662(m, v, k, 8199, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		R = k
		S = l
		T = 0
		goto c
	}
	P = b6
	goto ad
ae:
	V = P
	goto b
V:
	m.StepsLeft = b - 1
	ca = Fn2662(m, v, w, 7, 20)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cb = m.G1
	if cb == ax {
		R = w
		S = l
		T = ax
		goto c
	}
	g = ca
	goto W
X:
	ay = g + 12
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	Q = ay
	goto Y
Z:
	m.StepsLeft = b - 1
	ce = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		R = g
		S = Q
		T = 2
		goto c
	}
	az = ce
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = az
	V = g
	goto b
w:
	y = 0
	cs = m.G1
	if cs == 2 {
		goto af
	}
	W = s
	z = 3073
	X = y
	A = 1389
	Y = x
	aA = y
ag:
	cD = m.G1
	if cD == 2 {
		goto ah
	}
	Z = y
ai:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	B = W
	ab = X
	C = aA
ak:
	cM = m.G1
	if B != 0 {
		goto al
	}
	aB = 1
am:
	ac = 0
	cN = m.G1
	if base.B2i32(cN == ac)|base.B2i32(Z == ac) != 0 {
		goto an
	}
	aC = ac
ao:
	if aC != 0 {
		goto ap
	}
	ad = ab
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ae = B
	af = z
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		D = s
		E = x
		F = 3
		goto a
	}
	goto x
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cx
	z = cy
	X = cz
	A = cA
	Y = cB
	aA = cC
	goto ag
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aI
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
ah:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto ai
aj:
	cL = m.G0
	c = cL - 32
	m.G0 = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	B = base.B2i32(A == aa)
	ab = aa
	C = c
	goto ak
al:
	aB = cM
	goto am
an:
	aC = aB
	goto ao
ap:
	aD = 0
	m.StepsLeft = b - 1
	cO = Fn4356(m, A, Y, aD, -1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aF = B
		aG = z
		aH = ab
		aI = aD
		goto f
	}
	ad = cO
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = C + 12
	af = cR
	goto as
at:
	m.StepsLeft = b - 1
	cT = Fn6306(m, 3737, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cU = m.G1
	if cU == aE {
		aF = ae
		aG = af
		aH = ad
		aI = aE
		goto f
	}
	goto au
av:
	m.G0 = C + 32
	goto e
y:
	m.StepsLeft = b
	return x
}
func Fn2041(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, ay, az, aA, aB, aC, W, aD, aE, d, X, aF, aG, aH, aI, aJ int32
	var aK, aL, i, aM, aN, aO, aP, j, aQ, aR, aS, Y, aT, aU, Z, k int32
	var aV, aa, aW, aX, l, aY, n, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	var a7, a8, a9, o, A, B, C, D, ab, ba, bb, bc, bd, be, bf, bg int32
	var ac, bh, bi, E, bj, ad, bk, bl, ae, bm, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv, af, ag, bw, F, bx, p, G, by, H, bz, bA, bB int32
	var bC, bD, ah, bE, bF, ai, aj, bG, bH, bI, bJ, bK, bL, bM, ak, bN int32
	var bO, bP, q, I, bQ, al, bR, bS, J, bT, bU, bV, bW, bX, bY, bZ int32
	var am, b0, b1, b2, an, b3, r, b4, s, b5, b6, b7, b8, b9, g, ca int32
	var cb, cc, cd, ce, cf, K, t, L, u, N, ao, cg, ch, ci, cj, ck int32
	var cl, cm, O, cn, co, c, P, v, Q, w, cp, ap, R, cq, aq, ar int32
	var cr, cs, S, ct, cu, T, U, cv, cw, as, cx, cy, at, au, av, aw int32
	var cz, cA, cB, cC, cD, cE, h, cF, cG, cH, cI, cJ, x, y, z, cK int32
	var cL, cM, cN, cO, cP, ax, cQ, cR, cS int32
	_ = cw
	V = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	d = l0
	X = V
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	i = V
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	j = X
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	k = j
m:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(i == aa) != 0 {
		goto n
	}
	l = k
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	F = d
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	p = F
	G = l
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	r = G
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 3) != 0 {
		goto v
	}
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = aD
	X = aE
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = z
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = x
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = y
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	m.StepsLeft = b
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto i
j:
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	aP = Fn6142(m, aO)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(aP != 0)
	goto k
l:
	if j != 0 {
		p = d
		G = j
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	Y = Fn6153(m, aS)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto y
	}
	Z = 0
z:
	k = Z
	goto m
y:
	aT = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	Z = aU
	goto z
n:
	m.StepsLeft = b - 1
	aW = Fn5587(m, k)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		x = d
		y = k
		z = 0
		goto a
	}
	l = aW
	goto o
p:
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto A
	}
	o = d
	A = l
	B = n
	C = n
	D = 1375
	ab = n
B:
	ba = m.G1
	if ba == 2 {
		goto C
	}
	ac = n
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	E = ab
F:
	bj = m.G1
	ad = 0
	if base.B2i32(bj == ad)|base.B2i32(ac == ad) != 0 {
		goto G
	}
	ae = o
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bw = m.G1
	if bw == ag {
		x = d
		y = l
		z = ag
		goto a
	}
	F = af
	goto q
A:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = a4
	A = a5
	B = a6
	C = a7
	D = a8
	ab = a9
	goto B
J:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	af = 0
	goto b
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bg
	goto D
E:
	m.StepsLeft = b - 1
	bi = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	E = bi
	goto F
G:
	m.StepsLeft = b - 1
	bk = Fn2166(m, o, A, B, C, D, E)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto J
	}
	ae = bk
	goto H
I:
	af = ae
	goto b
r:
	m.StepsLeft = b
	return F
t:
	H = 0
	bz = m.G1
	if bz == 2 {
		goto K
	}
	ai = H
	aj = H
L:
	bG = m.G1
	if bG == 2 {
		goto M
	}
	ak = H
N:
	bN = m.G1
	if bN == 0 {
		goto O
	}
	q = ai
	I = aj
P:
	bQ = m.G1
	al = 0
	if base.B2i32(bQ == al)|base.B2i32(ak == al) != 0 {
		goto Q
	}
	J = q
R:
	bT = m.G1
	if bT == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		x = p
		y = G
		z = 2
		goto a
	}
	r = an
	goto u
K:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bE
	aj = bF
	goto L
T:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(am))) = q
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = I
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	an = 0
	goto c
M:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	goto N
O:
	bO = *(*int32)(unsafe.Add(a, _consts[29]))
	bP = *(*int32)(unsafe.Add(a, _consts[15]))
	q = bP
	I = bO
	goto P
Q:
	m.StepsLeft = b - 1
	bR = Fn2662(m, q, I, 8, 48)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto T
	}
	J = bR
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 2
	an = J
	goto c
v:
	s = 0
	b5 = m.G1
	if b5 == 2 {
		goto U
	}
	K = p
	t = 3073
	L = s
	u = 1393
	N = r
	ao = s
V:
	cg = m.G1
	if cg == 2 {
		goto W
	}
	O = s
X:
	cn = m.G1
	if cn == 0 {
		goto Y
	}
	v = K
	Q = L
	w = ao
Z:
	cp = m.G1
	if v != 0 {
		goto aa
	}
	ap = 1
ab:
	R = 0
	cq = m.G1
	if base.B2i32(cq == R)|base.B2i32(O == R) != 0 {
		goto ac
	}
	aq = R
ad:
	if aq != 0 {
		goto ae
	}
	S = Q
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
	T = v
	U = t
ah:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(O == 1) != 0 {
		goto ai
	}
aj:
	cy = m.G1
	if cy == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		x = p
		y = r
		z = 3
		goto a
	}
	goto w
U:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 24
	b9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = ca
	t = cb
	L = cc
	u = cd
	N = ce
	ao = cf
	goto V
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aw
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	goto d
W:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	O = cm
	goto X
Y:
	co = m.G0
	c = co - 32
	m.G0 = c
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	v = base.B2i32(u == P)
	Q = P
	w = c
	goto Z
aa:
	ap = cp
	goto ab
ac:
	aq = ap
	goto ad
ae:
	ar = 0
	m.StepsLeft = b - 1
	cr = Fn4356(m, u, N, ar, -1)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		at = v
		au = t
		av = Q
		aw = ar
		goto e
	}
	S = cr
	goto af
ag:
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	T = w + 12
	U = cu
	goto ah
ai:
	m.StepsLeft = b - 1
	cw = Fn6306(m, 3737, T, S, U)
	a = m.M
	b = m.StepsLeft
	as = 1
	cx = m.G1
	if cx == as {
		at = T
		au = U
		av = S
		aw = as
		goto e
	}
	goto aj
ak:
	m.G0 = w + 32
	goto d
x:
	m.StepsLeft = b
	return r
}
func Fn2063(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aK, aL, aM, aN, aO, ah, aP, aQ, d, ai, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, aZ, a0, a1, o, a2, a3, a4, aj, a5, a6, ak, p int32
	var a7, al, a8, a9, q, ba, k, bb, bc, bd, be, bf, e, bg, bh, bi int32
	var bj, bk, bl, r, G, H, I, J, am, bm, bn, bo, bp, bq, br, bs int32
	var an, bt, bu, K, bv, ao, bw, bx, ap, by, bz, bA, bB, bC, bD, bE int32
	var f, bF, bG, bH, aq, ar, bI, L, bJ, s, N, bK, t, bL, bM, bN int32
	var bO, bP, O, bQ, bR, bS, as, at, au, bT, bU, bV, bW, bX, bY, bZ int32
	var u, b0, b1, b2, b3, l, n, v, b4, av, b5, aw, b6, b7, P, b8 int32
	var w, b9, ca, ax, cb, g, cc, ay, Q, cd, ce, cf, az, cg, R, S int32
	var T, ch, ci, cj, ck, cl, cm, U, cn, co, cp, V, cq, x, cr, y int32
	var cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, W, z, X, A int32
	var Y, aA, cD, cE, cF, cG, cH, cI, cJ, Z, cK, cL, c, aa, B, ab int32
	var C, cM, aB, ac, cN, aC, aD, cO, cP, ad, cQ, cR, ae, af, cS, cT int32
	var aE, cU, cV, aF, aG, aH, aI, cW, cX, cY, cZ, c0, c1, i, c2, c3 int32
	var c4, c5, c6, D, E, F, c7, c8, c9, da, db, dc, aJ, dd, de, df int32
	_ = cT
	ag = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	d = l0
	ai = ag
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	j = ag
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	o = ai
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	p = o
n:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(j == al) != 0 {
		goto o
	}
	q = p
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	L = d
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	s = L
	N = q
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	x = N
v:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
x:
	c6 = m.G1
	if c6 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = aP
	ai = aQ
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = E
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto j
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a1 = Fn6142(m, a0)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(a1 != 0)
	goto l
m:
	if o != 0 {
		s = d
		N = o
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	aj = Fn6153(m, a4)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto z
	}
	ak = 0
A:
	p = ak
	goto n
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ak = a6
	goto A
o:
	m.StepsLeft = b - 1
	a8 = Fn5587(m, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		D = d
		E = p
		F = 0
		goto a
	}
	q = a8
	goto p
q:
	k = 0
	bb = m.G1
	if bb == 2 {
		goto B
	}
	r = d
	G = q
	H = k
	I = k
	J = k
	am = k
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	an = k
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	K = am
G:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(an == ao) != 0 {
		goto H
	}
	ap = r
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bI = m.G1
	if bI == ar {
		D = d
		E = q
		F = ar
		goto a
	}
	L = aq
	goto r
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = bg
	G = bh
	H = bi
	I = bj
	J = bk
	am = bl
	goto C
K:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	aq = 0
	goto d
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto E
F:
	m.StepsLeft = b - 1
	bu = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	K = bu
	goto G
H:
	m.StepsLeft = b - 1
	bw = Fn2166(m, r, G, H, I, J, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto K
	}
	ap = bw
	goto I
J:
	aq = ap
	goto d
s:
	m.StepsLeft = b
	return L
u:
	t = 0
	bL = m.G1
	if bL == 2 {
		goto L
	}
	as = t
	at = t
	au = t
M:
	bT = m.G1
	if bT == 2 {
		goto N
	}
	u = t
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	l = as
	n = at
	v = au
Q:
	b4 = m.G1
	if n != 0 {
		goto R
	}
	av = 1
S:
	if av != 0 {
		goto T
	}
	w = l
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto V
	}
	g = w
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	Q = n
Y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
	az = Q
aa:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = m.G1
	if cq == 1 {
		D = s
		E = N
		F = 2
		goto a
	}
	x = V
	goto v
L:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = bQ
	at = bS
	au = bR
	goto M
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	V = 0
	goto b
N:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	u = bZ
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	b2 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	l = b1
	n = base.B2i32(b2 == 0)
	v = b3
	goto Q
R:
	av = b4
	goto S
T:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(u == aw) != 0 {
		goto ac
	}
	P = l
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	w = P
	goto U
ac:
	m.StepsLeft = b - 1
	b6 = Fn2662(m, v, l, 8199, 8)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		R = l
		S = n
		T = 0
		goto c
	}
	P = b6
	goto ad
ae:
	V = P
	goto b
V:
	m.StepsLeft = b - 1
	ca = Fn2662(m, v, w, 7, 20)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cb = m.G1
	if cb == ax {
		R = w
		S = n
		T = ax
		goto c
	}
	g = ca
	goto W
X:
	ay = g + 12
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	Q = ay
	goto Y
Z:
	m.StepsLeft = b - 1
	ce = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		R = g
		S = Q
		T = 2
		goto c
	}
	az = ce
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = az
	V = g
	goto b
w:
	y = 0
	cs = m.G1
	if cs == 2 {
		goto af
	}
	W = s
	z = 3073
	X = y
	A = 1428
	Y = x
	aA = y
ag:
	cD = m.G1
	if cD == 2 {
		goto ah
	}
	Z = y
ai:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	B = W
	ab = X
	C = aA
ak:
	cM = m.G1
	if B != 0 {
		goto al
	}
	aB = 1
am:
	ac = 0
	cN = m.G1
	if base.B2i32(cN == ac)|base.B2i32(Z == ac) != 0 {
		goto an
	}
	aC = ac
ao:
	if aC != 0 {
		goto ap
	}
	ad = ab
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ae = B
	af = z
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		D = s
		E = x
		F = 3
		goto a
	}
	goto x
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cx
	z = cy
	X = cz
	A = cA
	Y = cB
	aA = cC
	goto ag
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aI
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
ah:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto ai
aj:
	cL = m.G0
	c = cL - 32
	m.G0 = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	B = base.B2i32(A == aa)
	ab = aa
	C = c
	goto ak
al:
	aB = cM
	goto am
an:
	aC = aB
	goto ao
ap:
	aD = 0
	m.StepsLeft = b - 1
	cO = Fn4356(m, A, Y, aD, -1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aF = B
		aG = z
		aH = ab
		aI = aD
		goto f
	}
	ad = cO
	goto aq
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = C + 12
	af = cR
	goto as
at:
	m.StepsLeft = b - 1
	cT = Fn6306(m, 3737, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cU = m.G1
	if cU == aE {
		aF = ae
		aG = af
		aH = ad
		aI = aE
		goto f
	}
	goto au
av:
	m.G0 = C + 32
	goto e
y:
	m.StepsLeft = b
	return x
}
func Fn2073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aP, aQ, aR, aS, aT, K, aU, aV, aW, j, aj, ak, aX, aY, aZ int32
	var a0, a1, a2, a3, k, a4, a5, a6, al, a7, am, L, N, a8, an, O int32
	var a9, ba, bb, bc, bd, ao, be, bf, ap, aq, bg, bh, bi, bj, bk, bl int32
	var bm, ar, bn, bo, bp, s, P, bq, as, br, bs, Q, bt, bu, bv, bw int32
	var bx, by, bz, at, bA, bB, bC, au, bD, d, bE, bF, t, bG, bH, bI int32
	var bJ, bK, h, bL, bM, bN, bO, bP, bQ, R, u, S, l, T, av, bR int32
	var bS, bT, bU, bV, bW, bX, U, bY, bZ, e, V, v, W, w, b0, aw int32
	var X, b1, ax, ay, b2, b3, Y, b4, b5, Z, aa, b6, b7, az, b8, aA int32
	var b9, aB, aC, aD, aE, ca, cb, cc, cd, ce, cf, i, cg, ch, ci, aF int32
	var aG, cj, ab, ck, cl, cm, ac, cn, ad, co, cp, cq, cr, cs, ae, ct int32
	var cu, cv, c, x, aH, cw, cx, cy, cz, cA, cB, cC, n, cD, o, cE int32
	var p, y, z, f, cF, aI, af, cG, aJ, cH, cI, cJ, aK, ag, g, cK int32
	var cL, A, aL, cM, aM, cN, cO, cP, aN, cQ, B, C, cR, aO, cS, cT int32
	var cU, q, r, cV, cW, cX, D, E, F, cY, cZ, c0, c1, c2, c3, ah int32
	var c4, c5, c6, c7, c8, G, H, I, c9, da, db, dc, dd, de, ai, df int32
	var dg, dh int32
	J = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	j = l0
	aj = J
	ak = J
k:
	aX = m.G1
	if aX == 2 {
		goto l
	}
	k = J
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	L = aj
	N = ak
o:
	a8 = m.G1
	an = 0
	if base.B2i32(a8 == an)|base.B2i32(k == an) != 0 {
		goto p
	}
	d = L
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	ab = j
u:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	ac = ab
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = aU
	aj = aW
	ak = aV
	goto k
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = N
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	m.StepsLeft = b
	return 0
l:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	k = a3
	goto m
n:
	a5 = *(*int32)(unsafe.Add(a, _consts[15]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	al = Fn6142(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(al != 0)
	if al != 0 {
		goto A
	}
	am = 1440
B:
	L = a7
	N = am
	goto o
A:
	am = 1439
	goto B
p:
	O = 0
	a9 = m.G1
	if a9 == 2 {
		goto C
	}
	ap = O
	aq = O
D:
	bg = m.G1
	if bg == 2 {
		goto E
	}
	ar = O
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	s = ap
	P = aq
H:
	bq = m.G1
	as = 0
	if base.B2i32(bq == as)|base.B2i32(ar == as) != 0 {
		goto I
	}
	Q = s
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = m.G1
	if bD == 1 {
		G = j
		H = L
		I = 0
		goto a
	}
	d = au
	goto q
C:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = be
	aq = bf
	goto D
L:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	au = 0
	goto e
E:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ar = bm
	goto F
G:
	bo = *(*int32)(unsafe.Add(a, _consts[29]))
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	s = bp
	P = bo
	goto H
I:
	m.StepsLeft = b - 1
	br = Fn2662(m, s, P, 8, 48)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto L
	}
	Q = br
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 2
	au = Q
	goto e
r:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
f:
	goto s
t:
	t = 0
	bG = m.G1
	if bG == 2 {
		goto M
	}
	R = j
	u = 3073
	S = t
	l = N
	T = d
	av = t
N:
	bR = m.G1
	if bR == 2 {
		goto O
	}
	U = t
P:
	bY = m.G1
	if bY == 0 {
		goto Q
	}
	v = R
	W = S
	w = av
R:
	b0 = m.G1
	if v != 0 {
		goto S
	}
	aw = 1
T:
	X = 0
	b1 = m.G1
	if base.B2i32(b1 == X)|base.B2i32(U == X) != 0 {
		goto U
	}
	ax = X
V:
	if ax != 0 {
		goto W
	}
	Y = W
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	Z = v
	aa = u
Z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(U == 1) != 0 {
		goto aa
	}
	aA = l
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = 1
	cj = m.G1
	if cj == aG {
		G = j
		H = d
		I = aG
		goto a
	}
	ab = aF
	goto u
M:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = bL
	u = bM
	S = bN
	l = bO
	T = bP
	av = bQ
	goto N
h:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aE
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aF = 0
	goto g
O:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	U = bX
	goto P
Q:
	bZ = m.G0
	e = bZ - 32
	m.G0 = e
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	v = base.B2i32(l == V)
	W = V
	w = e
	goto R
S:
	aw = b0
	goto T
U:
	ax = aw
	goto V
W:
	ay = 0
	m.StepsLeft = b - 1
	b2 = Fn4356(m, l, T, ay, -1)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aB = v
		aC = u
		aD = W
		aE = ay
		goto h
	}
	Y = b2
	goto X
Y:
	b5 = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = w + 12
	aa = b5
	goto Z
aa:
	m.StepsLeft = b - 1
	b7 = Fn6306(m, 3737, Z, Y, aa)
	a = m.M
	b = m.StepsLeft
	az = 1
	b8 = m.G1
	if b8 == az {
		aB = Z
		aC = aa
		aD = Y
		aE = az
		goto h
	}
	aA = b7
	goto ab
ac:
	m.G0 = w + 32
	aF = aA
	goto g
v:
	m.StepsLeft = b - 1
	cl = Fn2895(m, d)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		G = ab
		H = d
		I = 2
		goto a
	}
	ac = cl
	goto w
x:
	ad = 0
	co = m.G1
	if co == 2 {
		goto ad
	}
	c = d
	x = ad
	aH = ad
ae:
	cw = m.G1
	if cw == 2 {
		goto af
	}
	n = ad
ag:
	cD = m.G1
	if cD != 0 {
		goto ah
	}
	o = base.B2i32(c == 0)
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	z = x
	f = o
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	af = z
am:
	cG = m.G1
	aJ = 0
	if base.B2i32(cG == aJ)|base.B2i32(n == aJ) != 0 {
		goto an
	}
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	aK = f
aq:
	ag = af
	g = aK
i:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto ar
	}
	A = base.B2i32(uint32(g) < 33554432)
as:
	if A != 0 {
		goto at
	}
	aL = 1
au:
	if aL != 0 {
		goto av
	}
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	B = A
	C = g
ay:
	cR = m.G1
	if B != 0 {
		goto az
	}
	aO = 1
aA:
	if aO != 0 {
		goto aB
	}
aC:
	cU = m.G1
	if cU == 0 {
		goto b
	}
	q = B
	r = C
c:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 3) != 0 {
		goto aD
	}
aE:
	cX = m.G1
	if cX == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c7 = m.G1
	if c7 == 1 {
		G = ac
		H = d
		I = 3
		goto a
	}
	goto y
ad:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	cu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	c = ct
	x = cv
	aH = cu
	goto ae
d:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = D
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto b
af:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	n = cC
	goto ag
ah:
	o = aH
	goto ai
aj:
	if o != 0 {
		q = x
		r = o
		goto c
	}
	if c&3 != 0 {
		q = x
		r = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	y = p & 31
	if y == 27 {
		q = y
		r = p
		goto c
	}
	if p&2048 != 0 {
		q = y
		r = p
		goto c
	}
	z = base.B2i32(y != 5)
	f = p
	goto ak
al:
	if z != 0 {
		ag = z
		g = f
		goto i
	}
	aI = base.B2i32(f&49152 == 0)
	if f&49152 == 0 {
		ag = aI
		g = f
		goto i
	}
	af = aI
	goto am
an:
	m.StepsLeft = b - 1
	Fn5257(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		D = af
		E = f
		F = 0
		goto d
	}
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = cJ
	goto aq
ar:
	A = ag
	goto as
at:
	aL = cK
	goto au
av:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 1) != 0 {
		goto aG
	}
aH:
	cO = m.G1
	if cO == 0 {
		goto b
	}
	goto aw
aG:
	m.StepsLeft = b - 1
	Fn2848(m, c, 1899, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cN = m.G1
	if cN == aM {
		D = A
		E = g
		F = aM
		goto d
	}
	goto aH
ax:
	if g&32768 != 0 {
		aN = c + 12
		m.StepsLeft = b - 1
		Fn5179(m, aN)
		a = m.M
		b = m.StepsLeft
		cQ = *(*int32)(unsafe.Add(a, uint32(c)))
		B = base.B2i32(cQ&-33521664 != 32768)
		C = aN
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g & 16809983
	goto b
az:
	aO = cR
	goto aA
aB:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(n == 2) != 0 {
		goto aI
	}
aJ:
	goto aC
aI:
	m.StepsLeft = b - 1
	Fn5207(m, C)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		D = B
		E = C
		F = 2
		goto d
	}
	goto aJ
aD:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		D = q
		E = r
		F = 3
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b
	return ac
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, an, k, ao, ap, aq, ar, I, l, c, n, as, at int32
	var au, av, aw, ax, ay, o, az, p, aA, aB, aC, J, K, aD, aE, aF int32
	var aG, aH, x, aI, aJ, aK, q, y, L, aL, aM, aN, aO, aP, aQ, aR int32
	var N, aS, aT, z, aU, O, aV, aW, P, aX, aY, aZ, a0, a1, a2, a3 int32
	var A, a4, a5, a6, Q, a7, R, d, a8, a9, r, ba, s, bb, bc, bd int32
	var be, bf, e, bg, bh, bi, bj, bk, f, g, S, T, U, bl, bm, bn int32
	var bo, bp, bq, br, B, bs, bt, V, t, u, h, bu, W, bv, X, bw int32
	var bx, i, by, C, bz, bA, D, bB, bC, Y, E, bD, Z, aa, ab, bE int32
	var ac, ad, ae, bF, bG, bH, bI, bJ, bK, j, bL, bM, bN, af, ag, bO int32
	var v, bP, bQ, ah, ai, bR, bS, bT, F, G, H, bU, bV, bW, bX, bY int32
	var bZ, w, b0, b1, b2 int32
	aj = m.G1
	if aj == 2 {
		goto f
	}
	I = l0
	l = l1
	c = l2
	n = l3
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	o = 0
i:
	az = m.G1
	if az != 0 {
		goto j
	}
	p = 2
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
m:
	aC = m.G1
	J = 0
	if base.B2i32(aC == J)|base.B2i32(o == J) != 0 {
		goto n
	}
	R = p
o:
	d = R
b:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	r = c
q:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	v = d
s:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto t
	}
	ah = base.B2i32(v == 0)
u:
	if ah != 0 {
		goto v
	}
	ai = 1
w:
	if ai != 0 {
		goto x
	}
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = ao
	l = ap
	c = aq
	n = ar
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = H
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	m.StepsLeft = b
	return 0
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = ay
	goto i
j:
	p = I
	goto k
l:
	switch c {
	case 0:
		d = p
		goto b
	case 1:
		goto A
	default:
	}
	goto m
A:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	d = aB
	goto b
n:
	K = 0
	aD = m.G1
	if aD == 2 {
		goto B
	}
	q = c
	y = n
	L = K
C:
	aL = m.G1
	if aL == 2 {
		goto D
	}
	N = K
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	z = L
G:
	aU = m.G1
	O = 0
	if base.B2i32(aU == O)|base.B2i32(N == O) != 0 {
		goto H
	}
	P = q
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		F = p
		G = c
		H = 0
		goto a
	}
	R = Q
	goto o
B:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	q = aI
	y = aJ
	L = aK
	goto C
K:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	Q = 0
	goto c
D:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	N = aR
	goto E
F:
	aT = *(*int32)(unsafe.Add(a, _consts[27]))
	z = aT
	goto G
H:
	m.StepsLeft = b - 1
	aV = Fn1389(m, z, q, y)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto K
	}
	P = aV
	goto I
J:
	Q = P
	goto c
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	r = a9
	goto q
r:
	s = 0
	bb = m.G1
	if bb == 2 {
		goto L
	}
	f = d
	g = r
	S = s
	T = s
	U = s
M:
	bl = m.G1
	if bl == 2 {
		goto N
	}
	B = s
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	t = S
	u = T
	h = U
Q:
	bu = m.G1
	if u != 0 {
		goto R
	}
	W = 1
S:
	if W != 0 {
		goto T
	}
	ab = t
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bO = m.G1
	if bO == ag {
		F = d
		G = r
		H = ag
		goto a
	}
	v = af
	goto s
L:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bg
	g = bk
	S = bh
	T = bi
	U = bj
	goto M
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	af = 0
	goto d
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	B = br
	goto O
P:
	bt = m.G0
	V = bt - 16
	m.G0 = V
	t = 6
	u = base.B2i32(f == g)
	h = V
	goto Q
R:
	W = bu
	goto S
T:
	bv = m.G1
	X = 0
	if base.B2i32(bv == X)|base.B2i32(B == X) != 0 {
		goto W
	}
	i = t
X:
	by = m.G1
	if by != 0 {
		goto Y
	}
	C = base.B2i32(i != 10)
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
ab:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(B == 1) != 0 {
		goto ac
	}
	Y = i
ad:
	E = Y
ae:
	bD = m.G1
	if bD != 0 {
		goto af
	}
	if E&-3 != 0 {
		goto ag
	}
	Z = 0
ah:
	aa = Z
ai:
	ab = aa
	goto U
W:
	m.StepsLeft = b - 1
	bw = Fn6163(m, f, g)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ac = t
		ad = u
		ae = 0
		goto e
	}
	i = bw
	goto X
Y:
	C = u
	goto Z
aa:
	if C != 0 {
		E = i
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	goto ab
ac:
	D = 1
	m.StepsLeft = b - 1
	bB = Fn6295(m, f, 140, D, h)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == D {
		ac = i
		ad = C
		ae = D
		goto e
	}
	Y = bB
	goto ad
af:
	aa = E
	goto ai
ag:
	Z = 6
	goto ah
V:
	m.G0 = h + 16
	af = ab
	goto d
t:
	ah = v
	goto u
v:
	ai = bP
	goto w
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 2) != 0 {
		goto aj
	}
ak:
	goto y
aj:
	m.StepsLeft = b - 1
	Fn2153(m, l)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = v
		G = r
		H = 2
		goto a
	}
	goto ak
z:
	m.StepsLeft = b
	return 2
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, ar, as, at, au, k, av, aw, ax, ay, t, c, u, v, az, aA int32
	var aB, aC, aD, aE, aF, e, aG, F, w, aH, aI, aJ, aK, aL, l, aM int32
	var aN, aO, aP, n, x, G, H, aQ, aR, aS, aT, aU, aV, aW, y, aX int32
	var I, aY, z, aZ, J, a0, A, a1, K, a2, B, o, a3, L, a4, N int32
	var O, a5, a6, a7, p, a8, P, a9, Q, ba, R, bb, bc, bd, be, bf int32
	var bg, q, bh, bi, bj, S, bk, C, bl, bm, g, T, bn, U, bo, bp int32
	var bq, br, bs, bt, bu, V, bv, bw, bx, by, bz, bA, bB, W, bC, bD int32
	var bE, X, d, bF, Y, bG, Z, bH, bI, aa, ab, bJ, bK, bL, bM, bN int32
	var bO, ac, bP, bQ, bR, bS, bT, D, ad, bU, h, bV, ae, bW, bX, bY int32
	var bZ, b0, af, b1, b2, r, f, b3, b4, b5, b6, b7, b8, b9, ag, ca int32
	var ah, cb, cc, ai, cd, ce, cf, cg, ch, ci, cj, aj, ck, cl, cm, cn int32
	var co, ak, cp, cq, cr, cs, ct, cu, cv, al, cw, cx, cy, cz, cA, cB int32
	var cC, am, cD, cE, E, cF, an, cG, cH, cI, cJ, cK, cL, cM, ao, cN int32
	var cO, cP, cQ, cR, cS, cT, ap, cU, cV, cW, i, j, cX, cY, cZ, c0 int32
	var c1, c2, s, c3, c4, c5 int32
	aq = m.G1
	if aq == 2 {
		goto f
	}
	t = l0
	c = l1
	u = l2
	v = l3
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	e = 0
i:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(e == F) != 0 {
		goto j
	}
	C = t
k:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto l
	}
	g = base.B2i32(C&-3 == 0)
m:
	if g != 0 {
		goto n
	}
	T = 1
o:
	if T != 0 {
		goto p
	}
	ap = g
q:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 4) != 0 {
		goto r
	}
s:
	cW = m.G1
	if cW == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = av
	c = aw
	u = ax
	v = ay
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = j
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = v
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto i
j:
	w = 0
	aH = m.G1
	if aH == 2 {
		goto u
	}
	n = u
	x = v
	G = w
	H = w
v:
	aQ = m.G1
	if aQ == 2 {
		goto w
	}
	y = w
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	B = G
	o = H
z:
	a3 = m.G1
	if o != 0 {
		goto A
	}
	L = 1
B:
	if L != 0 {
		goto C
	}
D:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	Q = n
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G1
	if bk == 1 {
		i = t
		j = 0
		goto a
	}
	C = S
	goto k
u:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aM
	x = aN
	G = aP
	H = aO
	goto v
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = R
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	S = 0
	goto d
w:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aW
	goto x
y:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = *(*int32)(unsafe.Add(a, uint32(I+8)))
	z = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aZ&2 == 0 {
		goto H
	}
	K = z
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(K-4)))
	B = I
	o = a2
	goto z
H:
	J = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J-4)))
	A = a0 & -4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a1&2 == 0 {
		J = A
		goto J
	}
	K = A
	goto I
A:
	L = a3
	goto B
C:
	a4 = m.G1
	N = 0
	if base.B2i32(a4 == N)|base.B2i32(y == N) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
	goto D
K:
	O = 0
	m.StepsLeft = b - 1
	Fn6159(m, 16826544, 2, O)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		R = O
		goto e
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	p = 0
	m.StepsLeft = b - 1
	a8 = Fn6301(m, B, o, n, x, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	P = 1
	a9 = m.G1
	if a9 == P {
		R = P
		goto e
	}
	Q = a8
	goto F
G:
	S = Q
	goto d
l:
	g = C
	goto m
n:
	T = bl
	goto o
p:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	h = g
O:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
Q:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
S:
	cT = m.G1
	if cT == 0 {
		goto T
	}
	ap = h
	goto q
N:
	U = 0
	bo = m.G1
	if bo == 2 {
		goto U
	}
	V = U
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	W = U
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	X = c
	d = V
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
ab:
	bG = m.G1
	Z = 0
	if base.B2i32(bG == Z)|base.B2i32(W == Z) != 0 {
		goto ac
	}
	aa = d
ad:
	ab = aa
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bU = m.G1
	if bU == ad {
		i = g
		j = ad
		goto a
	}
	h = D
	goto O
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	V = bu
	goto V
ag:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ac
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ac
	D = 0
	goto c
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	W = bB
	goto X
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	X = bE & 1
	d = bD
	goto Z
aa:
	if X != 0 {
		ab = d
		goto ae
	}
	if !(uint32(d) <= 1073741823) {
		goto ab
	}
	Y = 1
	D = d<<(uint(Y)%32) | Y
	goto c
ac:
	m.StepsLeft = b - 1
	bH = Fn1575(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ag
	}
	aa = bH
	goto ad
af:
	D = ab
	goto c
P:
	ae = 0
	bW = m.G1
	if bW == 2 {
		goto ah
	}
	r = c
	f = h
ai:
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	ag = ae
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	ah = ae
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
ao:
	cc = m.G1
	ai = 0
	if base.B2i32(cc == ai)|base.B2i32(ag == ai) != 0 {
		goto ap
	}
b:
	cn = m.G1
	if cn == 1 {
		i = h
		j = 2
		goto a
	}
	goto Q
ah:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	r = b1
	f = b2
	goto ai
aq:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = f
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	goto b
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ag = b9
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = f
	ah = base.B2i32(f == 0)
	goto am
an:
	if ah != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2721(m, r, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aq
	}
	goto b
R:
	ak = 0
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	al = ak
as:
	cw = m.G1
	if cw == 2 {
		goto at
	}
	am = ak
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	E = al
aw:
	cF = m.G1
	an = 0
	if base.B2i32(cF == an)|base.B2i32(am == an) != 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
aA:
	cS = m.G1
	if cS == 1 {
		i = h
		j = 3
		goto a
	}
	goto S
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	al = cv
	goto as
aB:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + ao
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = E
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + ao
	goto aA
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	am = cC
	goto au
av:
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	E = cE
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6379(m, E, 2)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn2153(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = ap
		j = 4
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return 2
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, aC, aD, aE, aF, n, aG, aH, aI, aJ, B, o, h, p, aK, aL int32
	var aM, aN, aO, aP, aQ, i, aR, T, C, aS, aT, aU, aV, aW, q, aX int32
	var aY, aZ, a0, r, D, U, V, a1, a2, a3, a4, a5, a6, a7, E, a8 int32
	var W, a9, F, ba, X, bb, G, bc, Y, bd, H, s, be, Z, bf, aa int32
	var ab, bg, bh, bi, t, bj, ac, bk, ad, bl, ae, bm, bn, bo, bp, bq int32
	var br, u, bs, bt, bu, af, bv, d, bw, bx, by, bz, bA, bB, bC, bD int32
	var v, bE, bF, bG, bH, bI, bJ, bK, bL, ag, bM, bN, ah, bO, bP, bQ int32
	var bR, bS, bT, ai, bU, bV, bW, bX, bY, aj, ak, bZ, j, b0, b1, al int32
	var am, b2, b3, b4, b5, b6, k, b7, b8, b9, ca, cb, e, cc, cd, ce int32
	var cf, cg, ch, l, w, I, an, J, K, ci, cj, ck, cl, cm, cn, co int32
	var L, cp, cq, ao, f, cr, ap, cs, ct, c, cu, aq, ar, cv, N, O int32
	var P, Q, cw, as, cx, at, cy, au, R, S, cz, av, cA, cB, aw, ax int32
	var ay, az, aA, cC, cD, cE, cF, cG, cH, g, cI, cJ, cK, cL, cM, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, A, cT, cU, cV int32
	_ = b3
	aB = m.G1
	if aB == 2 {
		goto h
	}
	B = l0
	o = l1
	h = l2
	p = l3
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	i = 0
k:
	aR = m.G1
	T = 0
	if base.B2i32(aR == T)|base.B2i32(i == T) != 0 {
		goto l
	}
	d = p
m:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	j = h
o:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto p
	}
	al = base.B2i32(j != 2)
q:
	if al != 0 {
		goto r
	}
	am = 1
s:
	if am != 0 {
		goto t
	}
u:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto v
	}
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	B = aG
	o = aH
	h = aI
	p = aJ
	goto i
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	m.StepsLeft = b
	return 0
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto k
l:
	C = 0
	aS = m.G1
	if aS == 2 {
		goto y
	}
	r = h
	D = p
	U = C
	V = C
z:
	a1 = m.G1
	if a1 == 2 {
		goto A
	}
	E = C
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	H = U
	s = V
D:
	be = m.G1
	if s != 0 {
		goto E
	}
	Z = 1
F:
	if Z != 0 {
		goto G
	}
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(E == 1) != 0 {
		goto I
	}
	ad = r
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		x = h
		y = p
		z = 0
		goto a
	}
	d = af
	goto m
y:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aX
	D = aY
	U = a0
	V = aZ
	goto z
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	af = 0
	goto b
A:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	E = a7
	goto B
C:
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	a9 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	F = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ba&2 == 0 {
		goto L
	}
	Y = F
M:
	bd = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	H = W
	s = bd
	goto D
L:
	X = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(X-4)))
	G = bb & -4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bc&2 == 0 {
		X = G
		goto N
	}
	Y = G
	goto M
E:
	Z = be
	goto F
G:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(E == aa) != 0 {
		goto O
	}
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	goto H
O:
	ab = 0
	m.StepsLeft = b - 1
	Fn6159(m, 16826544, 2, ab)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ae = ab
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	t = 0
	m.StepsLeft = b - 1
	bj = Fn6301(m, H, s, r, D, t, t, t, t)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bk = m.G1
	if bk == ac {
		ae = ac
		goto c
	}
	ad = bj
	goto J
K:
	af = ad
	goto b
n:
	bx = m.G1
	if bx == 2 {
		goto R
	}
	v = d
S:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto T
	}
	ag = 0
U:
	if base.B2i32(bE == 0)|base.B2i32(ag == 0) != 0 {
		goto V
	}
	ah = v
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bZ = m.G1
	if bZ == ak {
		x = h
		y = d
		z = ak
		goto a
	}
	j = aj
	goto o
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	v = bD
	goto S
Y:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ai
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = v
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ai
	aj = 0
	goto d
T:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ag = bL
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn4073(m, v, 7, 16780132, 3249)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto Y
	}
	ah = bM
	goto W
X:
	aj = ah
	goto d
p:
	al = B
	goto q
r:
	am = b0
	goto s
t:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	goto u
Z:
	m.StepsLeft = b - 1
	b3 = Fn1400(m, o, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		x = j
		y = d
		z = 2
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return 2
v:
	k = 0
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	l = o
	w = j
	I = k
	an = k
	J = k
	K = k
ad:
	ci = m.G1
	if ci == 2 {
		goto ae
	}
	L = k
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	f = an
ah:
	cr = m.G1
	ap = 0
	if base.B2i32(cr == ap)|base.B2i32(L == ap) != 0 {
		goto ai
	}
	c = w
aj:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
	O = I
	P = J
	Q = K
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
	R = c
	S = O
an:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(L == 1) != 0 {
		goto ao
	}
e:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		x = j
		y = d
		z = 3
		goto a
	}
	goto w
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = cc
	w = ch
	I = cd
	an = ce
	J = cf
	K = cg
	goto ad
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aA
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	goto f
ae:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	L = co
	goto af
ag:
	cq = m.G0
	ao = cq - 16
	m.G0 = ao
	f = ao
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn4071(m, w, 7, 16780132, 3249)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aw = w
		ax = I
		ay = J
		az = K
		aA = 0
		goto g
	}
	c = cs
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq & 8192
	if ar != 0 {
		goto aq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = cv
ar:
	O = base.B2i32(N <= 0)
	P = N
	Q = ar
	goto al
aq:
	N = int32(uint32(aq)>>15) & 127
	goto ar
am:
	if O != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if as&8192 != 0 {
		goto as
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l+8)))
	at = cx
at:
	if Q != 0 {
		goto au
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = cy
av:
	R = au
	S = at
	goto an
as:
	at = int32(uint32(as)>>15) & 127
	goto at
au:
	au = c + 8
	goto av
ao:
	m.StepsLeft = b - 1
	Fn1444(m, l, S, 0, R, P)
	a = m.M
	b = m.StepsLeft
	av = 1
	cA = m.G1
	if cA == av {
		aw = R
		ax = S
		ay = P
		az = Q
		aA = av
		goto g
	}
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	goto f
x:
	m.StepsLeft = b
	return 2
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, k, ah, ai, aj, ak, I, f, e, l, al, am int32
	var an, ao, ap, aq, ar, n, as, o, at, au, av, J, K, aw, ax, ay int32
	var az, aA, v, aB, aC, aD, p, w, L, aE, aF, aG, aH, aI, aJ, aK int32
	var N, aL, aM, x, aN, O, aO, aP, P, aQ, aR, aS, aT, aU, aV, aW int32
	var y, aX, aY, aZ, Q, a0, R, c, a1, S, a2, a3, a4, a5, a6, g int32
	var a7, a8, a9, ba, bb, d, q, r, s, T, bc, bd, be, bf, bg, bh int32
	var bi, t, bj, bk, h, bl, U, bm, V, bn, bo, i, bp, bq, br, W int32
	var bs, X, z, bt, A, bu, bv, bw, Y, Z, bx, B, C, D, by, bz int32
	var bA, bB, bC, bD, j, bE, bF, bG, aa, ab, bH, E, bI, bJ, bK, bL int32
	var F, G, H, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU int32
	ac = m.G1
	if ac == 2 {
		goto g
	}
	I = l0
	f = l1
	e = l2
	l = l3
h:
	al = m.G1
	if al == 2 {
		goto i
	}
	n = 0
j:
	as = m.G1
	if as != 0 {
		goto k
	}
	o = 2
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(n == J) != 0 {
		goto o
	}
	R = o
p:
	c = R
d:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	E = e
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
a:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = ah
	f = ai
	e = aj
	l = ak
	goto h
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = H
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	m.StepsLeft = b
	return 0
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = ar
	goto j
k:
	o = I
	goto l
m:
	switch e {
	case 0:
		c = o
		goto d
	case 1:
		goto w
	default:
	}
	goto n
w:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	c = au
	goto d
o:
	K = 0
	aw = m.G1
	if aw == 2 {
		goto x
	}
	p = e
	w = l
	L = K
y:
	aE = m.G1
	if aE == 2 {
		goto z
	}
	N = K
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	x = L
C:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(N == O) != 0 {
		goto D
	}
	P = p
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G1
	if a0 == 1 {
		F = o
		G = e
		H = 0
		goto b
	}
	R = Q
	goto p
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	p = aB
	w = aC
	L = aD
	goto y
G:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	Q = 0
	goto e
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	N = aK
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, _consts[27]))
	x = aM
	goto C
D:
	m.StepsLeft = b - 1
	aO = Fn1389(m, x, p, w)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto G
	}
	P = aO
	goto E
F:
	Q = P
	goto e
q:
	S = 0
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	d = f
	q = c
	r = 1445
	s = f
	T = S
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	t = S
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	h = T
M:
	bl = m.G1
	if h != 0 {
		goto N
	}
	U = 1
O:
	if U != 0 {
		goto P
	}
	z = h
Q:
	bt = m.G1
	if bt != 0 {
		goto R
	}
	A = d + 12
S:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(t == 2) != 0 {
		goto T
	}
	Y = z
U:
	Z = Y
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = 1
	bH = m.G1
	if bH == ab {
		F = c
		G = e
		H = ab
		goto b
	}
	E = aa
	goto r
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = a7
	q = bb
	r = a8
	s = a9
	T = ba
	goto I
c:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	aa = 0
	goto f
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	t = bi
	goto K
L:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = bk & 128
	goto M
N:
	U = bl
	goto O
P:
	bm = m.G1
	V = 0
	if base.B2i32(bm == V)|base.B2i32(t == V) != 0 {
		goto X
	}
	i = h
Y:
	bp = m.G1
	if base.B2i32(bp == 0)&base.B2i32(i != -1) != 0 {
		Z = i
		goto V
	}
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 1) != 0 {
		goto Z
	}
	X = i
aa:
	z = X
	goto Q
X:
	m.StepsLeft = b - 1
	bn = Fn2862(m, d, q, r, s)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		B = d
		C = h
		D = 0
		goto c
	}
	i = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	br = Fn2860(m, d)
	a = m.M
	b = m.StepsLeft
	W = 1
	bs = m.G1
	if bs == W {
		B = d
		C = i
		D = W
		goto c
	}
	X = br
	goto aa
R:
	A = d
	goto S
T:
	m.StepsLeft = b - 1
	bv = Fn5194(m, A, q, r, s)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		B = A
		C = z
		D = 2
		goto c
	}
	Y = bv
	goto U
W:
	aa = Z
	goto f
s:
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn2721(m, f, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = c
		G = E
		H = 2
		goto b
	}
	goto a
v:
	m.StepsLeft = b
	return 2
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, d, R, S, T, U, i, j, c, e, V, W int32
	var X, Y, Z, aa, ab, k, ac, ad, ae, t, u, af, ag, ah, ai, aj int32
	var l, ak, al, am, f, n, v, an, ao, ap, aq, ar, as, at, w, au int32
	var av, o, aw, x, ax, ay, y, az, aA, aB, aC, aD, aE, aF, p, aG int32
	var aH, aI, z, aJ, A, q, aK, B, aL, r, g, aM, aN, C, aO, aP int32
	var aQ, aR, aS, aT, aU, D, aV, aW, aX, aY, aZ, a0, a1, E, a2, a3 int32
	var s, a4, F, a5, a6, a7, a8, a9, ba, bb, G, bc, bd, be, bf, bg int32
	var H, bh, bi, bj, bk, I, J, K, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
	L = m.G1
	if L == 2 {
		goto d
	}
	i = l0
	j = l1
	c = l2
	e = l3
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	k = 0
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
i:
	ae = m.G1
	t = 0
	if base.B2i32(ae == t)|base.B2i32(k == t) != 0 {
		goto j
	}
	A = c
k:
	q = A
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	r = i
	g = q
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
p:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
a:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = R
	j = S
	c = T
	e = U
	goto e
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = K
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto g
h:
	switch c {
	case 0:
		goto a
	case 1:
		goto w
	default:
	}
	goto i
w:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	q = ad
	goto l
j:
	u = 0
	af = m.G1
	if af == 2 {
		goto x
	}
	f = c
	n = e
	v = u
y:
	an = m.G1
	if an == 2 {
		goto z
	}
	w = u
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	o = v
C:
	aw = m.G1
	x = 0
	if base.B2i32(aw == x)|base.B2i32(w == x) != 0 {
		goto D
	}
	y = f
E:
	az = m.G1
	if az == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G1
	if aJ == 1 {
		I = i
		J = c
		K = 0
		goto b
	}
	A = z
	goto k
x:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = ak
	n = al
	v = am
	goto y
G:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	z = 0
	goto c
z:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	w = at
	goto A
B:
	av = *(*int32)(unsafe.Add(a, _consts[27]))
	o = av
	goto C
D:
	m.StepsLeft = b - 1
	ax = Fn1389(m, o, f, n)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto G
	}
	y = ax
	goto E
F:
	z = y
	goto c
m:
	if q&-3 == 0 {
		goto a
	}
	B = j + 8
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	r = aL - 6
	g = B
	goto n
o:
	switch r {
	case 0:
	default:
		goto a
	case 4:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto p
q:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto H
	}
	D = C
I:
	aV = m.G1
	if aV == 2 {
		goto J
	}
	E = C
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	s = D
M:
	a4 = m.G1
	F = 0
	if base.B2i32(a4 == F)|base.B2i32(E == F) != 0 {
		goto N
	}
O:
	a6 = m.G1
	if a6 == 0 {
		goto P
	}
Q:
	H = 1
	bh = m.G1
	if bh == H {
		I = r
		J = g
		K = H
		goto b
	}
	goto r
H:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = aU
	goto I
R:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + G
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = s
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + G
	goto Q
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	E = a1
	goto K
L:
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	s = a3
	goto M
N:
	m.StepsLeft = b - 1
	Fn6379(m, s, 2)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = 6
	goto a
v:
	m.StepsLeft = b
	return 2
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, d, L, N, O, P, Q, r, k, g, h, s int32
	var R, S, T, U, V, W, X, l, Y, Z, t, c, i, aa, ab, ac int32
	var u, v, ad, ae, af, ag, ah, n, ai, aj, ak, j, o, w, al, am int32
	var an, ao, ap, aq, ar, x, as, at, p, au, y, av, aw, z, ax, ay int32
	var az, aA, aB, aC, aD, q, aE, aF, aG, A, aH, B, e, aI, aJ, aK int32
	var C, aL, D, aM, E, F, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV int32
	G = m.G1
	if G == 2 {
		goto d
	}
	r = l0
	k = l1
	g = l2
	h = l3
	s = l4
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	l = 0
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	c = r
	i = s
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
k:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(l == u) != 0 {
		goto l
	}
	B = i
m:
	e = B
a:
	aI = m.G1
	if aI == 0 {
		goto n
	}
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	D = e
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = L
	k = N
	g = O
	h = P
	s = Q
	goto e
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto g
h:
	Z = m.G0
	t = Z - 16
	m.G0 = t
	c = t
	i = 2
	goto i
j:
	switch g {
	case 0:
		e = i
		goto a
	case 1:
		goto s
	default:
	}
	goto k
s:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ab
	goto a
l:
	v = 0
	ad = m.G1
	if ad == 2 {
		goto t
	}
	j = g
	o = h
	w = v
u:
	al = m.G1
	if al == 2 {
		goto v
	}
	x = v
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	p = w
y:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(x == y) != 0 {
		goto z
	}
	z = j
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aH = m.G1
	if aH == 1 {
		E = i
		F = 0
		goto b
	}
	B = A
	goto m
t:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	j = ai
	o = aj
	w = ak
	goto u
C:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	A = 0
	goto c
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto w
x:
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	p = at
	goto y
z:
	m.StepsLeft = b - 1
	av = Fn1389(m, p, j, o)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto C
	}
	z = av
	goto A
B:
	A = z
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto o
p:
	m.StepsLeft = b - 1
	aK = Fn6303(m, 2, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	aL = m.G1
	if aL == C {
		E = e
		F = C
		goto b
	}
	D = aK
	goto q
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return D
}
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, Y, Z, aa, ab, ac, r, ad, ae, af, g, s, t, ag, ah, ai int32
	var aj, ak, al, am, h, an, G, ao, ap, i, aq, j, ar, u, H, I int32
	var as, k, v, at, J, au, av, l, K, aw, ax, ay, az, w, aA, n int32
	var aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, o, c, x, L int32
	var N, O, aM, aN, aO, aP, aQ, aR, aS, P, aT, aU, p, Q, aV, aW int32
	var R, S, aX, aY, y, q, z, d, A, aZ, T, U, a0, a1, V, a2 int32
	var a3, a4, a5, a6, a7, a8, f, a9, ba, bb, W, bc, X, bd, B, C int32
	var D, be, bf, bg, bh, bi, bj, E, bk, bl, bm int32
	F = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	g = l0
	s = l1
	t = F
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	h = F
f:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(h == G) != 0 {
		goto g
	}
	i = g
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	j = base.B2i32(i == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	k = i
	v = j
l:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	l = k
	K = v
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	w = K
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	X = l
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = ad
	s = af
	t = ae
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto f
g:
	m.StepsLeft = b - 1
	ao = Fn2338(m, g, 17837592)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		B = g
		C = t
		D = 0
		goto a
	}
	i = ao
	goto h
i:
	j = t
	goto j
k:
	if j == 0 {
		goto v
	}
	I = j
w:
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	k = as
	v = I
	goto l
v:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	H = base.B2i32(u != 10)
	if u != 10 {
		l = u
		K = H
		goto p
	}
	I = H
	goto w
m:
	m.StepsLeft = b - 1
	Fn2311(m, k, 16815364, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		B = k
		C = v
		D = J
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	az = Fn6141(m, ay)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(az != 0)
	goto r
s:
	n = 0
	aB = m.G1
	if aB == 2 {
		goto x
	}
	o = l
	c = s
	x = w
	L = n
	N = n
	O = n
y:
	aM = m.G1
	if aM == 2 {
		goto z
	}
	P = n
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	y = o
	q = c
	z = L
	d = N
	A = O
C:
	aZ = m.G1
	T = 0
	if base.B2i32(aZ == T)|base.B2i32(P == T) != 0 {
		goto D
	}
	V = q
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		B = l
		C = w
		D = 2
		goto a
	}
	X = W
	goto t
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = aG
	c = aH
	x = aI
	L = aL
	N = aJ
	O = aK
	goto y
G:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = U
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	W = 0
	goto b
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = aS
	goto A
B:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&8192 != 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = aV
	S = aW
I:
	aX = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = *(*int32)(unsafe.Add(a, uint32(o+16)))
	y = aY
	q = S
	z = R
	d = p
	A = aX
	goto C
H:
	R = c + 8
	S = int32(uint32(Q)>>15) & 127
	goto I
D:
	U = 0
	m.StepsLeft = b - 1
	a0 = Fn6361(m, A, y, q, z, x, U)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto G
	}
	V = a0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	m.G0 = d + 16
	W = V
	goto b
u:
	m.StepsLeft = b
	return X
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aq, ar, as, at, au, g, av, aw, ax, ay, az, Q, n, d, e int32
	var R, aA, aB, aC, aD, aE, aF, aG, o, aH, aI, S, aJ, aK, T, p int32
	var E, U, V, aL, h, q, W, F, aM, X, aN, Y, G, aO, aP, aQ int32
	var aR, aS, Z, aT, aU, aa, ab, aV, aW, aX, aY, aZ, a0, a1, ac, a2 int32
	var a3, a4, r, H, a5, ad, a6, a7, I, a8, a9, ba, bb, bc, bd, be int32
	var ae, bf, bg, bh, af, bi, f, bj, bk, ag, bl, s, bm, J, bn, bo int32
	var bp, bq, br, t, bs, bt, bu, bv, c, u, K, ah, bw, bx, by, bz int32
	var bA, bB, bC, i, bD, bE, v, bF, w, j, bG, x, bH, ai, bI, bJ int32
	var k, bK, bL, bM, aj, bN, ak, L, bO, bP, bQ, N, bR, y, bS, bT int32
	var bU, al, am, bV, z, A, B, bW, bX, bY, bZ, b0, b1, C, b2, b3 int32
	var b4, an, b5, ao, b6, ap, O, P, b7, b8, b9, ca, cb, cc, l, cd int32
	var ce, cf int32
	D = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	Q = l0
	n = l1
	d = l2
	e = l3
	R = D
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	o = D
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	q = Q
	W = D
	F = R
l:
	aM = m.G1
	X = 0
	if W&base.B2i32(aM == X) == X {
		goto m
	}
	s = q
n:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 2) != 0 {
		goto o
	}
	ao = s
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = av
	n = aw
	d = ax
	e = ay
	R = az
	goto h
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = P
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	m.StepsLeft = b
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto j
k:
	aI = *(*int32)(unsafe.Add(a, uint32(n+12)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&8192 != 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = aJ
	p = aK
s:
	E = 2
	if p == 0 {
		h = E
		goto c
	}
	if e < 0 {
		goto t
	}
	if p <= e {
		h = E
		goto c
	}
	V = e
u:
	aL = *(*int32)(unsafe.Add(a, uint32(T+V<<2)))
	h = aL
c:
	q = h
	W = base.B2i32(h != 2)
	F = aI
	goto l
r:
	T = d + 8
	p = int32(uint32(S)>>15) & 127
	goto s
t:
	U = p + e
	if 0 <= U {
		V = U
		goto u
	}
	h = E
	goto c
m:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(o == Y) != 0 {
		goto v
	}
	f = q
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
A:
	s = f
	goto n
v:
	G = 0
	aO = m.G1
	if aO == 2 {
		goto B
	}
	aa = G
	ab = G
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	ac = G
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	r = aa
	H = ab
G:
	a5 = m.G1
	ad = 0
	if base.B2i32(a5 == ad)|base.B2i32(ac == ad) != 0 {
		goto H
	}
	I = r
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		O = q
		P = 0
		goto b
	}
	f = af
	goto w
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = aT
	ab = aU
	goto C
K:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	af = 0
	goto d
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ac = a1
	goto E
F:
	a3 = *(*int32)(unsafe.Add(a, _consts[29]))
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	r = a4
	H = a3
	goto G
H:
	m.StepsLeft = b - 1
	a6 = Fn2662(m, r, H, 8, 48)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto K
	}
	I = a6
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 2
	af = I
	goto d
x:
	if f == 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
e:
	goto y
z:
	m.StepsLeft = b - 1
	Fn1398(m, d, e, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bl = m.G1
	if bl == ag {
		O = f
		P = ag
		goto b
	}
	goto A
o:
	J = 0
	bn = m.G1
	if bn == 2 {
		goto L
	}
	c = s
	u = F
	K = J
	ah = J
M:
	bw = m.G1
	if bw == 2 {
		goto N
	}
	i = J
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	w = K
	j = ah
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	x = w
S:
	bH = m.G1
	ai = 0
	if base.B2i32(bH == ai)|base.B2i32(i == ai) != 0 {
		goto T
	}
	k = x
U:
	bK = m.G1
	if base.B2i32(bK == 0)&base.B2i32(k != -1) != 0 {
		am = k
		goto V
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 1) != 0 {
		goto W
	}
	ak = k
X:
	L = ak
Y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
	N = c
aa:
	bR = m.G1
	if bR != 0 {
		goto ab
	}
	y = j + 8
ac:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto ad
	}
	al = y
ae:
	am = al
V:
	bV = m.G1
	if bV == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b5 = m.G1
	if b5 == 1 {
		O = s
		P = 2
		goto b
	}
	ao = an
	goto p
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bs
	u = bv
	K = bt
	ah = bu
	goto M
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = B
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	an = 0
	goto f
N:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	i = bC
	goto O
P:
	bE = m.G0
	v = bE - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = bF & 128
	j = v
	goto Q
R:
	if w != 0 {
		L = w
		goto Y
	}
	x = j + 8
	goto S
T:
	m.StepsLeft = b - 1
	bI = Fn2862(m, c, u, 1909, x)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		z = c
		A = x
		B = 0
		goto a
	}
	k = bI
	goto U
W:
	m.StepsLeft = b - 1
	bM = Fn2860(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bN = m.G1
	if bN == aj {
		z = c
		A = k
		B = aj
		goto a
	}
	ak = bM
	goto X
Z:
	m.StepsLeft = b - 1
	bP = Fn2860(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		z = c
		A = L
		B = 2
		goto a
	}
	N = bP
	goto aa
ab:
	y = L
	goto ac
ad:
	m.StepsLeft = b - 1
	bT = Fn5194(m, N, u, 1909, y)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		z = N
		A = y
		B = 3
		goto a
	}
	al = bT
	goto ae
af:
	m.G0 = j + 16
	an = am
	goto f
q:
	if ao != 0 {
		goto ag
	}
	ap = n
ah:
	m.StepsLeft = b
	return ap
ag:
	ap = 0
	goto ah
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, d, T, U, V, W, X, g, h, i, e int32
	var x, Y, Z, aa, ab, ac, ad, ae, n, af, ag, y, z, A, ah, B int32
	var ai, o, aj, c, C, ak, al, D, E, am, an, p, ao, ap, aq, q int32
	var r, s, ar, as, at, au, av, aw, j, ax, ay, az, aA, t, u, v int32
	var w, aB, aC, aD, aE, aF, aG, aH, aI, F, G, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, k, aS, aT, aU, H, aV, aW, I, J, K, L, N int32
	var aX, aY, aZ, a0, a1, a2, f, a3, a4, a5 int32
	_ = aJ
	l = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	g = l0
	h = l1
	i = l2
	e = l3
	x = l
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	n = l
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	c = x
	C = l
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(n == D) != 0 {
		goto m
	}
	p = e
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	q = g
	r = h
	s = i
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
a:
	aW = m.G1
	if aW == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = T
	h = U
	i = V
	e = W
	x = X
	goto f
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	m.StepsLeft = b
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto h
i:
	ag = m.G0
	y = ag - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	if z != 0 {
		o = z
		goto c
	}
	A = 0
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	B = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if B == A {
		o = A
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B+12)))
	o = ai
c:
	aj = *(*int32)(unsafe.Add(a, uint32(o+196)))
	c = y
	C = base.B2i32(aj == 2)
	goto j
k:
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto l
m:
	E = 0
	m.StepsLeft = b - 1
	am = Fn2318(m, E, g, h, i, e)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		I = g
		J = h
		K = i
		L = e
		N = E
		goto b
	}
	p = am
	goto n
o:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	q = aq
	r = c + 12
	s = ap
	goto p
q:
	as = m.G1
	if as == 2 {
		goto t
	}
	t = s
	u = q
	v = 1
	w = r
u:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto v
	}
	F = 0
w:
	if base.B2i32(aB == 0)|base.B2i32(F == 0) != 0 {
		goto x
	}
y:
	aL = m.G1
	if aL == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = 1
	aV = m.G1
	if aV == H {
		I = q
		J = r
		K = s
		L = p
		N = H
		goto b
	}
	goto a
t:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = ax
	u = ay
	v = az
	w = aA
	goto u
z:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	goto d
v:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = aI
	goto w
x:
	G = 1
	m.StepsLeft = b - 1
	aJ = Fn6194(m, t, u, v, w, G)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == G {
		goto z
	}
	goto y
r:
	m.G0 = c + 16
	goto s
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, S, T, U, V, W, e, X, Y, Z, aa, f, g, h, E, ab int32
	var ac, ad, ae, af, ag, ah, i, ai, aj, p, d, ak, F, q, al, am int32
	var an, ao, ap, j, aq, ar, as, at, r, s, t, u, au, av, aw, ax int32
	var ay, az, aA, v, aB, G, aC, aD, c, aE, H, aF, aG, I, w, aH int32
	var J, aI, aJ, K, L, N, aK, aL, aM, aN, aO, aP, k, aQ, aR, aS int32
	var O, aT, x, aU, aV, l, n, aW, aX, P, aY, y, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, z, a7, a8, a9, ba, bb, bc, bd, be, Q, bf, bg int32
	var bh, bi, bj, bk, bl, R, bm, bn, bo, bp, bq, br, bs, A, B, C int32
	var bt, bu, bv, bw, bx, by, o, bz, bA, bB int32
	D = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	f = l0
	g = l1
	h = l2
	E = D
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	i = D
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	d = E
i:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(i == F) != 0 {
		goto j
	}
	x = g
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	l = f
	n = x
m:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	y = l
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	m.StepsLeft = b
	return
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = X
	g = aa
	h = Y
	E = Z
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = C
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	i = ah
	goto g
h:
	aj = m.G0
	p = aj - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	d = p
	goto i
j:
	q = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	r = g
	s = h
	t = q
	u = q
t:
	au = m.G1
	if au == 2 {
		goto u
	}
	v = q
v:
	aB = m.G1
	G = 0
	if base.B2i32(aB == G)|base.B2i32(v == G) != 0 {
		goto w
	}
	c = u
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	w = t
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(v == 1) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		A = f
		B = g
		C = 0
		goto a
	}
	x = O
	goto k
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = aq
	s = at
	t = ar
	u = as
	goto t
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = N
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	O = 0
	goto b
u:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	v = aA
	goto v
w:
	m.StepsLeft = b - 1
	aC = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		K = t
		L = u
		N = 0
		goto c
	}
	c = aC
	goto x
y:
	H = c + 12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aF&32 != 0 {
		goto D
	}
	I = H
E:
	w = I
	goto z
D:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aG
	goto E
A:
	m.StepsLeft = b - 1
	Fn5161(m, c, w, r, s)
	a = m.M
	b = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		K = w
		L = c
		N = J
		goto c
	}
	goto B
C:
	O = c
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aV = *(*int32)(unsafe.Add(a, _consts[30]))
	l = d + 8
	n = aV
	goto m
n:
	m.StepsLeft = b - 1
	aX = Fn4062(m, 2, l, n)
	a = m.M
	b = m.StepsLeft
	P = 1
	aY = m.G1
	if aY == P {
		A = l
		B = n
		C = P
		goto a
	}
	y = aX
	goto o
p:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	z = y
G:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	Q = 0
I:
	if base.B2i32(a7 == 0)|base.B2i32(Q == 0) != 0 {
		goto J
	}
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
M:
	br = m.G1
	if br == 1 {
		A = y
		B = n
		C = 2
		goto a
	}
	goto q
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	z = a6
	goto G
N:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + R
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + R
	goto M
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Q = be
	goto I
J:
	m.StepsLeft = b - 1
	Fn2445(m, z, 6, 10)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ae, af, ag, ah, ai, q, aj, ak, al, f, g, d, am, an, ao int32
	var ap, aq, ar, as, h, at, G, au, i, av, H, I, r, aw, J, K int32
	var ax, ay, az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, L int32
	var aL, N, aM, aN, O, P, aO, Q, aP, aQ, R, j, aR, aS, aT, aU int32
	var aV, aW, S, aX, aY, aZ, a0, a1, T, a2, k, a3, a4, l, a5, s int32
	var a6, a7, a8, a9, ba, t, bb, bc, bd, e, u, n, be, bf, bg, bh int32
	var bi, bj, bk, o, bl, v, bm, w, U, V, W, bn, bo, X, bp, bq int32
	var Y, br, bs, bt, bu, bv, x, bw, bx, by, bz, bA, bB, y, bC, bD int32
	var bE, Z, aa, bF, ab, z, p, bG, A, ac, bH, ad, bI, bJ, B, C int32
	var D, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS int32
	F = 0
	ae = m.G1
	if ae == 2 {
		goto i
	}
	f = l0
	g = l1
	d = l2
j:
	am = m.G1
	if am == 2 {
		goto k
	}
	h = F
l:
	at = m.G1
	if at != 0 {
		goto m
	}
	G = base.B2i32(2 <= uint32(f))
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	i = f
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	r = i
r:
	aw = m.G1
	J = 0
	if base.B2i32(aw == J)|base.B2i32(h == J) != 0 {
		goto s
	}
	k = d
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	l = r
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	ab = l
x:
	z = ab
	p = k
f:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	A = z
	ac = p
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f = aj
	g = ak
	d = al
	goto j
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = D
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	m.StepsLeft = b
	return 0
k:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto l
m:
	G = F
	goto n
o:
	if G != 0 {
		A = f
		ac = d
		goto z
	}
	i = base.B2i32(f == 0)
	goto p
q:
	if i != 0 {
		z = i
		p = d
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = base.B2i32(d == H)
	if d == H {
		z = I
		p = d
		goto f
	}
	r = I
	goto r
s:
	K = 0
	ax = m.G1
	if ax == 2 {
		goto D
	}
	c = d
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	L = K
G:
	aL = m.G1
	if aL != 0 {
		goto H
	}
	N = base.B2i32(c == 0)
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
K:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(L == Q) != 0 {
		goto L
	}
	R = c
M:
	j = R
c:
	aR = m.G1
	if aR == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = m.G1
	if a2 == 1 {
		B = r
		C = d
		D = 0
		goto b
	}
	k = T
	goto t
D:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	c = aD
	goto E
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + S
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + S
	T = 0
	goto g
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = aK
	goto G
H:
	N = K
	goto I
J:
	if N != 0 {
		j = c
		goto c
	}
	if c&3 != 0 {
		j = c
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aN & 31
	if int32(1)<<(uint(O)%32)&1098768 != 0 {
		goto P
	}
	P = 0
Q:
	if P != 0 {
		j = c
		goto c
	}
	goto K
P:
	P = base.B2i32(uint32(O) <= 20)
	goto Q
L:
	m.StepsLeft = b - 1
	aP = Fn4040(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto O
	}
	R = aP
	goto M
N:
	T = j
	goto g
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	l = a4
	goto v
w:
	s = 0
	a6 = m.G1
	if a6 == 2 {
		goto R
	}
	e = k
	u = 3473
	n = l
S:
	be = m.G1
	if be == 2 {
		goto T
	}
	o = s
U:
	bl = m.G1
	if bl != 0 {
		goto V
	}
	v = base.B2i32(e == 0)
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	V = v
	W = s
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
aa:
	bo = m.G1
	X = 0
	if base.B2i32(bo == X)|base.B2i32(o == X) != 0 {
		goto ab
	}
d:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 1) != 0 {
		goto ac
	}
ad:
	bs = m.G1
	if bs == 0 {
		goto ae
	}
a:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(o == 2) != 0 {
		goto af
	}
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = 1
	bF = m.G1
	if bF == aa {
		B = l
		C = k
		D = aa
		goto b
	}
	ab = Z
	goto x
R:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e = bb
	u = bc
	n = bd
	goto S
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = x
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	Z = 0
	goto h
T:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	o = bk
	goto U
V:
	v = s
	goto W
X:
	if v != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	U = w & 31
	if U == 27 {
		goto a
	}
	if w&2048 != 0 {
		goto a
	}
	V = w
	W = base.B2i32(U != 5)
	goto Y
Z:
	if W != 0 {
		goto d
	}
	if V&49152 == 0 {
		goto d
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5257(m, e)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = 0
		goto e
	}
	goto d
ac:
	m.StepsLeft = b - 1
	Fn6063(m, e, u, n)
	a = m.M
	b = m.StepsLeft
	Y = 1
	br = m.G1
	if br == Y {
		x = Y
		goto e
	}
	goto ad
ae:
	Z = n
	goto h
af:
	m.StepsLeft = b - 1
	Fn2415(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		x = 2
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return p
A:
	ad = 1
	m.StepsLeft = b - 1
	Fn6149(m, A, 0, ad)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ad {
		B = A
		C = ac
		D = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, ay, az, aA, w, aB, aC, aD, x, h, e, aE, aF, aG, aH int32
	var aI, aJ, aK, f, aL, aM, W, aN, X, y, aO, aP, aQ, aR, aS, i int32
	var aT, aU, aV, aW, z, A, B, C, aX, aY, aZ, a0, a1, a2, a3, D int32
	var a4, Y, a5, a6, d, a7, Z, a8, a9, aa, E, ba, ab, bb, bc, ac int32
	var ad, ae, bd, be, bf, bg, bh, bi, j, bj, bk, bl, af, bm, k, bn int32
	var bo, l, bp, ag, bq, br, bs, bt, bu, F, bv, bw, bx, G, H, ah int32
	var by, bz, bA, bB, bC, bD, bE, I, bF, bG, n, o, p, bH, ai, bI int32
	var bJ, aj, bK, q, bL, J, bM, bN, ak, bO, al, am, bP, bQ, bR, bS int32
	var bT, bU, K, bV, bW, bX, an, ao, bY, g, bZ, b0, r, b1, L, b2 int32
	var b3, b4, b5, b6, N, b7, b8, b9, c, O, P, ca, cb, cc, cd, ce int32
	var cf, cg, s, ch, Q, ci, R, ap, aq, ar, cj, ck, as, cl, cm, at int32
	var cn, co, cp, cq, cr, S, cs, ct, cu, cv, cw, cx, T, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, U, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, au, cS, cT, cU, cV, cW, cX, cY, av, cZ, c0, c1, c2, c3 int32
	var c4, c5, t, u, v, c6, c7, c8, c9, da, db, V, dc, dd, de int32
	aw = m.G1
	if aw == 2 {
		goto j
	}
	x = l0
	h = l1
	e = l2
k:
	aE = m.G1
	if aE == 2 {
		goto l
	}
	f = 0
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(f == X) != 0 {
		goto p
	}
	k = e
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	l = h
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	g = k
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	r = l
w:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = aB
	h = aC
	e = aD
	goto k
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = v
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(V))) = x
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = u
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	m.StepsLeft = b
	return
l:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto m
n:
	aM = m.G0
	W = aM - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = e
	goto o
p:
	y = 0
	aO = m.G1
	if aO == 2 {
		goto C
	}
	z = h
	A = e
	B = y
	C = y
D:
	aX = m.G1
	if aX == 2 {
		goto E
	}
	D = y
F:
	a4 = m.G1
	Y = 0
	if base.B2i32(a4 == Y)|base.B2i32(D == Y) != 0 {
		goto G
	}
	d = C
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	E = B
J:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(D == 1) != 0 {
		goto K
	}
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = m.G1
	if bm == 1 {
		t = h
		u = e
		v = 0
		goto a
	}
	k = af
	goto q
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = aT
	A = aW
	B = aU
	C = aV
	goto D
f:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ae
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	af = 0
	goto e
E:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	goto F
G:
	m.StepsLeft = b - 1
	a5 = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ac = B
		ad = C
		ae = 0
		goto f
	}
	d = a5
	goto H
I:
	Z = d + 12
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a8&32 != 0 {
		goto N
	}
	aa = Z
O:
	E = aa
	goto J
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a9
	goto O
K:
	m.StepsLeft = b - 1
	Fn5161(m, d, E, z, A)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bb = m.G1
	if bb == ab {
		ac = E
		ad = d
		ae = ab
		goto f
	}
	goto L
M:
	af = d
	goto e
r:
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
	l = bo
	goto s
t:
	ag = 0
	bq = m.G1
	if bq == 2 {
		goto P
	}
	G = l
	H = k
	ah = ag
Q:
	by = m.G1
	if by == 2 {
		goto R
	}
	I = ag
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
	o = H
	p = ah
U:
	bH = m.G1
	ai = 0
	if base.B2i32(bH == ai)|base.B2i32(I == ai) != 0 {
		goto V
	}
	aj = o
W:
	bK = m.G1
	if bK != 0 {
		goto X
	}
	q = p + 12
Y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
	ak = q
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = 1
	bY = m.G1
	if bY == ao {
		t = l
		u = k
		v = ao
		goto a
	}
	g = an
	goto u
P:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = bv
	H = bx
	ah = bw
	goto Q
h:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	an = 0
	goto g
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	I = bE
	goto S
T:
	bG = m.G0
	n = bG - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	o = n + 12
	p = n
	goto U
V:
	m.StepsLeft = b - 1
	bI = Fn5289(m, o)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		al = o
		am = 0
		goto h
	}
	aj = bI
	goto W
X:
	q = aj
	goto Y
Z:
	J = 1
	m.StepsLeft = b - 1
	bM = Fn4062(m, J, q, G)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == J {
		al = q
		am = J
		goto h
	}
	ak = bM
	goto aa
ab:
	m.G0 = p + 16
	an = ak
	goto g
v:
	b0 = *(*int32)(unsafe.Add(a, _consts[32]))
	r = b0
	goto w
x:
	L = 0
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	c = g
	O = r
	P = x
ad:
	ca = m.G1
	if ca == 2 {
		goto ae
	}
	s = L
af:
	ch = m.G1
	if ch != 0 {
		goto ag
	}
	Q = base.B2i32(c == 0)
ah:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
	aq = Q
	ar = L
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
al:
	ck = m.G1
	as = 0
	if base.B2i32(ck == as)|base.B2i32(s == as) != 0 {
		goto am
	}
c:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(s == 1) != 0 {
		goto an
	}
ao:
	co = m.G1
	if co == 0 {
		goto i
	}
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 2) != 0 {
		goto ap
	}
aq:
	cr = m.G1
	if cr == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cB = m.G1
	if cB == 1 {
		t = r
		u = g
		v = 2
		goto a
	}
	goto y
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = b7
	O = b8
	P = b9
	goto ad
d:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = S
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = P
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 12
	goto i
ae:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	s = cg
	goto af
ag:
	Q = L
	goto ah
ai:
	if Q != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = R & 31
	if ap == 27 {
		goto b
	}
	if R&2048 != 0 {
		goto b
	}
	aq = R
	ar = base.B2i32(ap != 5)
	goto aj
ak:
	if ar != 0 {
		goto c
	}
	if aq&49152 == 0 {
		goto c
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5257(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		S = 0
		goto d
	}
	goto c
an:
	m.StepsLeft = b - 1
	Fn6063(m, c, O, P)
	a = m.M
	b = m.StepsLeft
	at = 1
	cn = m.G1
	if cn == at {
		S = at
		goto d
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		S = 2
		goto d
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cD = m.G1
	if cD == 2 {
		goto as
	}
	U = g
at:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto au
	}
	au = 0
av:
	if base.B2i32(cK == 0)|base.B2i32(au == 0) != 0 {
		goto aw
	}
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
az:
	c4 = m.G1
	if c4 == 1 {
		t = r
		u = g
		v = 3
		goto a
	}
	goto A
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	U = cJ
	goto at
aA:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + av
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = U
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + av
	goto az
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	au = cR
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2445(m, U, 6, 10)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aA
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2484(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, h, aB, aC, aD, aE, z, i, j, k, aF int32
	var aG, aH, aI, aJ, aK, aL, l, aM, T, d, aN, aO, aP, aQ, aR, aS int32
	var aT, U, aU, aV, aW, aX, aY, aZ, a0, V, a1, A, a2, a3, W, X int32
	var Y, n, Z, aa, a4, B, ab, a5, ac, C, D, a6, ad, ae, a7, a8 int32
	var o, a9, ba, bb, bc, bd, be, af, bf, bg, bh, bi, bj, ag, bk, p int32
	var bl, q, bm, bn, bo, bp, bq, E, br, bs, bt, ah, ai, aj, bu, bv int32
	var bw, bx, by, bz, bA, r, bB, bC, bD, bE, e, f, s, bF, ak, bG int32
	var al, bH, bI, F, bJ, t, bK, bL, am, bM, c, bN, an, G, bO, bP int32
	var bQ, ao, bR, H, I, J, bS, bT, bU, bV, bW, bX, K, bY, bZ, b0 int32
	var L, ap, b1, u, b2, b3, N, aq, v, ar, as, b4, at, w, x, b5 int32
	var au, b6, b7, b8, av, b9, O, P, Q, R, S, ca, cb, cc, cd, ce int32
	var cf, y, cg, ch, ci int32
	g = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	z = l0
	i = g
	j = g
	k = g
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	l = g
i:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(l == T) != 0 {
		goto j
	}
	p = z
k:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	u = i
m:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto n
	}
	N = base.B2i32(p == 0)
o:
	if N != 0 {
		goto p
	}
	aq = 1
q:
	if aq != 0 {
		goto r
	}
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = aB
	i = aE
	j = aC
	k = aD
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = S
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = b
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = aL
	goto i
j:
	d = 0
	aN = m.G1
	if aN == 2 {
		goto u
	}
	U = d
v:
	aU = m.G1
	if aU == 2 {
		goto w
	}
	V = d
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	Y = d
	n = U
	Z = d
	aa = d
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	D = n
B:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(V == ad) != 0 {
		goto C
	}
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	o = D
b:
	a9 = m.G1
	if a9 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		O = z
		P = i
		Q = j
		R = k
		S = 0
		goto a
	}
	p = ag
	goto k
u:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto v
G:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + af
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = D
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + af
	ag = 0
	goto e
w:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto x
y:
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	W = a2 + a3<<2
	X = *(*int32)(unsafe.Add(a, uint32(A+8)))
	Y = X
	n = 0
	Z = W
	aa = base.B2i32(uint32(W) <= uint32(X))
	goto z
A:
	if aa != 0 {
		o = n
		goto b
	}
	B = Y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B+16)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a5&128 == 0 {
		goto I
	}
	ac = B + 28
	if uint32(ac) < uint32(Z) {
		B = ac
		goto H
	}
	o = n
	goto b
I:
	m.StepsLeft = b - 1
	C = Fn6154(m, ab)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		o = C
		goto b
	}
	D = C
	goto B
C:
	ae = 0
	m.StepsLeft = b - 1
	Fn2330(m, 16855504, ae)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ag = o
	goto e
l:
	q = 0
	bm = m.G1
	if bm == 2 {
		goto J
	}
	ah = q
	ai = q
	aj = q
K:
	bu = m.G1
	if bu == 2 {
		goto L
	}
	r = q
M:
	bB = m.G1
	if bB == 0 {
		goto N
	}
	e = ah
	f = ai
	s = aj
O:
	bF = m.G1
	if f != 0 {
		goto P
	}
	ak = 1
Q:
	if ak != 0 {
		goto R
	}
	t = e
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	c = t
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	G = f
W:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	ao = G
Y:
	bR = m.G1
	if bR == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	b1 = m.G1
	if b1 == ap {
		O = p
		P = i
		Q = j
		R = k
		S = ap
		goto a
	}
	u = L
	goto m
J:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ah = br
	ai = bt
	aj = bs
	goto K
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = s
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	L = 0
	goto c
L:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	r = bA
	goto M
N:
	bC = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	bD = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, _consts[15]))
	e = bC
	f = base.B2i32(bD == 0)
	s = bE
	goto O
P:
	ak = bF
	goto Q
R:
	bG = m.G1
	al = 0
	if base.B2i32(bG == al)|base.B2i32(r == al) != 0 {
		goto aa
	}
	F = e
ab:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
	t = F
	goto S
aa:
	m.StepsLeft = b - 1
	bH = Fn2662(m, s, e, 8199, 8)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		H = e
		I = f
		J = 0
		goto d
	}
	F = bH
	goto ab
ac:
	L = F
	goto c
T:
	m.StepsLeft = b - 1
	bL = Fn2662(m, s, t, 7, 20)
	a = m.M
	b = m.StepsLeft
	am = 1
	bM = m.G1
	if bM == am {
		H = t
		I = f
		J = am
		goto d
	}
	c = bL
	goto U
V:
	an = c + 12
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	G = an
	goto W
X:
	m.StepsLeft = b - 1
	bP = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		H = c
		I = G
		J = 2
		goto d
	}
	ao = bP
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ao
	L = c
	goto c
n:
	N = j
	goto o
p:
	aq = b2
	goto q
r:
	v = p
	ar = N
	as = k
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	w = ar
	x = as
af:
	b5 = m.G1
	au = 0
	if x&base.B2i32(b5 == au) == au {
		goto ag
	}
ah:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
aj:
	goto s
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = at
	x = base.B2i32(at == 2)
	goto af
ag:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 2) != 0 {
		goto ak
	}
al:
	goto ah
ak:
	m.StepsLeft = b - 1
	Fn2848(m, w, 1684, u)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		O = v
		P = u
		Q = w
		R = x
		S = 2
		goto a
	}
	goto al
ai:
	av = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if av != 0 {
		v = av
		ar = w
		as = x
		goto ad
	}
	goto aj
t:
	m.StepsLeft = b
	return u
}
func Fn2539(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, X, Y, Z, aa, ab, h, ac, ad, ae, A, i, B, af, ag, ah int32
	var ai, aj, ak, al, o, am, an, C, f, g, ao, D, ap, aq, p, ar int32
	var q, as, E, at, r, au, av, aw, ax, ay, s, az, aA, F, G, aB int32
	var aC, aD, aE, aF, aG, aH, t, aI, H, aJ, aK, j, u, aL, I, aM int32
	var aN, b, aO, aP, aQ, J, aR, aS, K, L, N, aT, O, aU, P, Q int32
	var aV, aW, aX, aY, aZ, a0, v, a1, a2, a3, w, R, a4, S, k, a5 int32
	var T, U, a6, a7, a8, a9, ba, bb, l, bc, bd, be int32
	var bf, x, n, y, bg, d, V, e, W int64
	z = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	A = l0
	i = l1
	B = z
	x = 0
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	o = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = A
	g = B
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(o == D) != 0 {
		goto k
	}
	p = i
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	q = base.B2i32(p < 0)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	y = x
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	S = g
r:
	k = S
a:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = ac
	i = ae
	B = ad
	x = bf
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = W
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto h
i:
	an = m.G0
	C = an - 144
	m.G0 = C
	f = C
	g = 2
	goto j
k:
	m.StepsLeft = c - 1
	ap = Fn2504(m, i, f)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		T = i
		W = x
		U = 0
		goto c
	}
	p = ap
	goto l
m:
	q = p
	goto n
o:
	if q != 0 {
		k = g
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if n == 0 {
		k = g
		goto a
	}
	if !(uint64(n+1073741824) <= 2147483647) {
		y = n
		goto p
	}
	E = 1
	k = base.I32_wrap_i64(n)<<(uint(E)%32) | E
	goto a
q:
	r = 0
	au = m.G1
	if au == 2 {
		goto t
	}
	d = y
	F = r
	G = r
u:
	aB = m.G1
	if aB == 2 {
		goto v
	}
	t = r
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	j = F
	u = G
y:
	aL = m.G1
	I = 0
	if base.B2i32(aL == I)|base.B2i32(t == I) != 0 {
		goto z
	}
	b = j
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = 1
	a4 = m.G1
	if a4 == R {
		T = q
		W = y
		U = R
		goto c
	}
	S = w
	goto r
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	bg = *(*int64)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = bg
	F = aA
	G = az
	goto u
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = Q
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	w = 0
	goto b
v:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	t = aH
	goto w
x:
	if !(uint64(d+1073741824) <= 2147483647) {
		aJ = *(*int32)(unsafe.Add(a, _consts[14]))
		aK = *(*int32)(unsafe.Add(a, _consts[15]))
		j = aK
		u = aJ
		goto y
	}
	H = 1
	w = base.I32_wrap_i64(d)<<(uint(H)%32) | H
	goto b
z:
	m.StepsLeft = c - 1
	aM = Fn2662(m, j, u, 10, 20)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		P = j
		Q = 0
		goto d
	}
	b = aM
	goto A
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP&-253953 | 90112
	goto C
D:
	m.StepsLeft = c - 1
	Fn6011(m, b)
	a = m.M
	c = m.StepsLeft
	J = 1
	aR = m.G1
	if aR == J {
		P = b
		Q = J
		goto d
	}
	goto E
F:
	V = d >> 63
	e = V ^ d - V
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K&16384 != 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = e
	if 4294967296 <= uint64(e) {
		goto H
	}
	O = base.B2i32(base.I32_wrap_i64(e) != 0)
I:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = O
J:
	if d < 0 {
		goto K
	}
L:
	w = b
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto M
	}
	L = 0
N:
	if 4294967296 <= uint64(e) {
		goto O
	}
	N = L
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-229377 | N
	goto J
M:
	L = 32768
	goto N
O:
	N = 65536
	goto P
H:
	O = 2
	goto I
K:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU & -8193
	goto L
s:
	m.G0 = f + 144
	m.StepsLeft = c
	return k
}
func Fn2595(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, B, C, D, E, F, i, G, H, d, j, I, J, K, L, N int32
	var O, P, e, Q, v, R, S, c, T, U, f, V, w, x, k, W int32
	var X, y, Y, l, Z, z, aa, ab, n, ac, ad, ae, o, p, q, af int32
	var ag, ah, ai, aj, ak, r, al, am, an int32
	var ao, g, s, h, A, t int64
	u = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	d = l0
	j = u
	g = 0
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	e = u
e:
	Q = m.G1
	v = 0
	if base.B2i32(Q == v)|base.B2i32(e == v) != 0 {
		goto f
	}
	c = d
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	f = j
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	k = c
	h = g
k:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	l = k
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	z = l
	A = h
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	n = z
q:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
	d = G
	j = H
	g = ao
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = q
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = t
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = b
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto e
f:
	m.StepsLeft = b - 1
	R = Fn2338(m, d, 17838448)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		o = d
		p = j
		t = g
		q = 0
		goto a
	}
	c = R
	goto g
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+144))))
	f = base.B2i32(U == 0)
	goto i
j:
	if f != 0 {
		z = c
		A = g
		goto o
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	w = base.B2i32(1073741823 < uint64(s))
	if w != 0 {
		k = w
		h = s
		goto k
	}
	x = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(s)<<(uint(x)%32) | x
l:
	m.StepsLeft = b - 1
	X = Fn1596(m, h)
	a = m.M
	b = m.StepsLeft
	y = 1
	Y = m.G1
	if Y == y {
		o = k
		p = f
		t = h
		q = y
		goto a
	}
	l = X
	goto m
n:
	m.StepsLeft = b
	return l
p:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ab
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, n, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		o = n
		p = f
		t = A
		q = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2597(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, O, P, Q, R, S, y, T, U, e, k, V, W, X, Y, Z int32
	var aa, ab, f, ac, z, ad, ae, d, af, ag, g, ah, l, A, h, ai int32
	var n, aj, ak, al, am, an, o, ao, ap, aq, i, B, C, ar, as, at int32
	var au, av, aw, ax, p, ay, az, aA, j, q, aB, D, aC, aD, c, aE int32
	var aF, aG, E, aH, aI, F, aJ, G, H, I, aK, aL, aM, aN, aO, aP int32
	var r, aQ, aR, aS, J, K, aT, s, aU, L, aV, aW, t, aX, aY, aZ int32
	var u, v, w, a0, a1, a2, a3, a4, a5, N, a6, a7, a8 int32
	x = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	e = l0
	k = x
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	f = x
g:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(f == z) != 0 {
		goto h
	}
	d = e
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	g = k
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	h = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	s = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	L = s
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	t = L
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = T
	k = U
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = v
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn2338(m, e, 17838448)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = e
		v = k
		w = 0
		goto a
	}
	d = ad
	goto i
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	g = base.B2i32(ag == 0)
	goto k
l:
	if g != 0 {
		L = d
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if !(uint32(l) <= 1073741823) {
		h = l
		goto m
	}
	A = 1
	m.StepsLeft = b
	return l<<(uint(A)%32) | A
n:
	n = 0
	aj = m.G1
	if aj == 2 {
		goto w
	}
	i = h
	B = n
	C = n
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	p = n
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	j = B
	q = C
B:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(p == D) != 0 {
		goto C
	}
	c = j
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aT = m.G1
	if aT == K {
		u = h
		v = g
		w = K
		goto a
	}
	s = J
	goto o
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = ao
	B = aq
	C = ap
	goto x
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	J = 0
	goto b
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	j = aA
	q = az
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn2662(m, j, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		H = j
		I = 0
		goto c
	}
	c = aC
	goto D
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF&-253953 | 57344
	goto F
G:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aH = m.G1
	if aH == E {
		H = c
		I = E
		goto c
	}
	goto H
I:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&16384 != 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	G = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	J = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = F&-229377 | 32768
	G = i
	goto K
p:
	m.StepsLeft = b
	return s
r:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aW
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, t, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		u = t
		v = g
		w = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, O, P, Q, R, S, y, T, U, e, k, V, W, X, Y, Z int32
	var aa, ab, f, ac, z, ad, ae, d, af, ag, g, ah, l, A, h, ai int32
	var n, aj, ak, al, am, an, o, ao, ap, aq, i, B, C, ar, as, at int32
	var au, av, aw, ax, p, ay, az, aA, j, q, aB, D, aC, aD, c, aE int32
	var aF, aG, E, aH, aI, F, aJ, G, H, I, aK, aL, aM, aN, aO, aP int32
	var r, aQ, aR, aS, J, K, aT, s, aU, L, aV, aW, t, aX, aY, aZ int32
	var u, v, w, a0, a1, a2, a3, a4, a5, N, a6, a7, a8 int32
	x = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	e = l0
	k = x
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	f = x
g:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(f == z) != 0 {
		goto h
	}
	d = e
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	g = k
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	h = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	s = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	L = s
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	t = L
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = T
	k = U
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = v
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn2338(m, e, 17838448)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = e
		v = k
		w = 0
		goto a
	}
	d = ad
	goto i
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	g = base.B2i32(ag == 0)
	goto k
l:
	if g != 0 {
		L = d
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if !(uint32(l) <= 1073741823) {
		h = l
		goto m
	}
	A = 1
	m.StepsLeft = b
	return l<<(uint(A)%32) | A
n:
	n = 0
	aj = m.G1
	if aj == 2 {
		goto w
	}
	i = h
	B = n
	C = n
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	p = n
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	j = B
	q = C
B:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(p == D) != 0 {
		goto C
	}
	c = j
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aT = m.G1
	if aT == K {
		u = h
		v = g
		w = K
		goto a
	}
	s = J
	goto o
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = ao
	B = aq
	C = ap
	goto x
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	J = 0
	goto b
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	j = aA
	q = az
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn2662(m, j, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		H = j
		I = 0
		goto c
	}
	c = aC
	goto D
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF&-253953 | 57344
	goto F
G:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aH = m.G1
	if aH == E {
		H = c
		I = E
		goto c
	}
	goto H
I:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&16384 != 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	G = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	J = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = F&-229377 | 32768
	G = i
	goto K
p:
	m.StepsLeft = b
	return s
r:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aW
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, t, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		u = t
		v = g
		w = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2600(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, O, P, Q, R, S, y, T, U, e, k, V, W, X, Y, Z int32
	var aa, ab, f, ac, z, ad, ae, d, af, ag, g, ah, l, A, h, ai int32
	var n, aj, ak, al, am, an, o, ao, ap, aq, i, B, C, ar, as, at int32
	var au, av, aw, ax, p, ay, az, aA, j, q, aB, D, aC, aD, c, aE int32
	var aF, aG, E, aH, aI, F, aJ, G, H, I, aK, aL, aM, aN, aO, aP int32
	var r, aQ, aR, aS, J, K, aT, s, aU, L, aV, aW, t, aX, aY, aZ int32
	var u, v, w, a0, a1, a2, a3, a4, a5, N, a6, a7, a8 int32
	x = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	e = l0
	k = x
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	f = x
g:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(f == z) != 0 {
		goto h
	}
	d = e
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	g = k
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	h = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	s = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	L = s
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	t = L
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = T
	k = U
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = v
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn2338(m, e, 17838448)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = e
		v = k
		w = 0
		goto a
	}
	d = ad
	goto i
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	g = base.B2i32(ag == 0)
	goto k
l:
	if g != 0 {
		L = d
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if !(uint32(l) <= 1073741823) {
		h = l
		goto m
	}
	A = 1
	m.StepsLeft = b
	return l<<(uint(A)%32) | A
n:
	n = 0
	aj = m.G1
	if aj == 2 {
		goto w
	}
	i = h
	B = n
	C = n
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	p = n
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	j = B
	q = C
B:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(p == D) != 0 {
		goto C
	}
	c = j
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aT = m.G1
	if aT == K {
		u = h
		v = g
		w = K
		goto a
	}
	s = J
	goto o
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = ao
	B = aq
	C = ap
	goto x
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	J = 0
	goto b
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	j = aA
	q = az
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn2662(m, j, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		H = j
		I = 0
		goto c
	}
	c = aC
	goto D
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF&-253953 | 57344
	goto F
G:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aH = m.G1
	if aH == E {
		H = c
		I = E
		goto c
	}
	goto H
I:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&16384 != 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	G = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	J = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = F&-229377 | 32768
	G = i
	goto K
p:
	m.StepsLeft = b
	return s
r:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aW
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, t, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		u = t
		v = g
		w = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, O, P, Q, R, S, y, T, U, e, k, V, W, X, Y, Z int32
	var aa, ab, f, ac, z, ad, ae, d, af, ag, g, ah, l, A, h, ai int32
	var n, aj, ak, al, am, an, o, ao, ap, aq, i, B, C, ar, as, at int32
	var au, av, aw, ax, p, ay, az, aA, j, q, aB, D, aC, aD, c, aE int32
	var aF, aG, E, aH, aI, F, aJ, G, H, I, aK, aL, aM, aN, aO, aP int32
	var r, aQ, aR, aS, J, K, aT, s, aU, L, aV, aW, t, aX, aY, aZ int32
	var u, v, w, a0, a1, a2, a3, a4, a5, N, a6, a7, a8 int32
	x = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	e = l0
	k = x
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	f = x
g:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(f == z) != 0 {
		goto h
	}
	d = e
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	g = k
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	h = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	s = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	L = s
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	t = L
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = T
	k = U
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = v
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn2338(m, e, 17838448)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = e
		v = k
		w = 0
		goto a
	}
	d = ad
	goto i
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	g = base.B2i32(ag == 0)
	goto k
l:
	if g != 0 {
		L = d
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if !(uint32(l) <= 1073741823) {
		h = l
		goto m
	}
	A = 1
	m.StepsLeft = b
	return l<<(uint(A)%32) | A
n:
	n = 0
	aj = m.G1
	if aj == 2 {
		goto w
	}
	i = h
	B = n
	C = n
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	p = n
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	j = B
	q = C
B:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(p == D) != 0 {
		goto C
	}
	c = j
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aT = m.G1
	if aT == K {
		u = h
		v = g
		w = K
		goto a
	}
	s = J
	goto o
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = ao
	B = aq
	C = ap
	goto x
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	J = 0
	goto b
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	j = aA
	q = az
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn2662(m, j, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		H = j
		I = 0
		goto c
	}
	c = aC
	goto D
E:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF&-253953 | 57344
	goto F
G:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aH = m.G1
	if aH == E {
		H = c
		I = E
		goto c
	}
	goto H
I:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&16384 != 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	G = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	J = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = F&-229377 | 32768
	G = i
	goto K
p:
	m.StepsLeft = b
	return s
r:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aW
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, t, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		u = t
		v = g
		w = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2605(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, x, y, z, A, B, k, C, D, c, l, E, F, G, H, I int32
	var J, K, d, L, u, N, O, e, P, Q, f, R, S, g, T, v int32
	var U, V, h, W, X, i, Y, Z, aa, w, ab, n, o, p, ac, ad int32
	var ae, af, ag, ah, q, ai, aj, ak int32
	var al, j, am, r, s int64
	t = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	l = t
	j = 0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	d = t
e:
	L = m.G1
	u = 0
	if base.B2i32(L == u)|base.B2i32(d == u) != 0 {
		goto f
	}
	e = c
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	f = l
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	g = e
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	h = g
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	i = h
	r = j
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	w = i
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int64)(unsafe.Add(a, uint32(k)+8))
	c = C
	l = D
	j = al
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = s
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto e
f:
	m.StepsLeft = b - 1
	N = Fn2338(m, c, 17838448)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		n = c
		o = l
		s = j
		p = 0
		goto a
	}
	e = N
	goto g
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+144))))
	f = Q
	goto i
j:
	if f != 0 {
		h = e
		goto o
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	g = S
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		n = g
		o = f
		s = j
		p = v
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	am = *(*int64)(unsafe.Add(a, uint32(h+72)))
	X = *(*int32)(unsafe.Add(a, uint32(h+80)))
	i = X
	r = am
	goto q
r:
	m.StepsLeft = b - 1
	Z = Fn5800(m, r, i)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		n = i
		o = f
		s = r
		p = 2
		goto a
	}
	w = Z
	goto s
t:
	m.StepsLeft = b
	return w
}
func Fn2606(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, x, y, z, A, B, k, C, D, c, l, E, F, G, H, I int32
	var J, K, d, L, u, N, O, e, P, Q, f, R, S, g, T, v int32
	var U, V, h, W, X, i, Y, Z, aa, w, ab, n, o, p, ac, ad int32
	var ae, af, ag, ah, q, ai, aj, ak int32
	var al, j, am, r, s int64
	t = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	l = t
	j = 0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	d = t
e:
	L = m.G1
	u = 0
	if base.B2i32(L == u)|base.B2i32(d == u) != 0 {
		goto f
	}
	e = c
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	f = l
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	g = e
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	h = g
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	i = h
	r = j
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	w = i
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int64)(unsafe.Add(a, uint32(k)+8))
	c = C
	l = D
	j = al
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = s
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto e
f:
	m.StepsLeft = b - 1
	N = Fn2338(m, c, 17838448)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		n = c
		o = l
		s = j
		p = 0
		goto a
	}
	e = N
	goto g
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+144))))
	f = Q
	goto i
j:
	if f != 0 {
		h = e
		goto o
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	g = S
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		n = g
		o = f
		s = j
		p = v
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	am = *(*int64)(unsafe.Add(a, uint32(h+88)))
	X = *(*int32)(unsafe.Add(a, uint32(h+96)))
	i = X
	r = am
	goto q
r:
	m.StepsLeft = b - 1
	Z = Fn5800(m, r, i)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		n = i
		o = f
		s = r
		p = 2
		goto a
	}
	w = Z
	goto s
t:
	m.StepsLeft = b
	return w
}
func Fn2607(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, x, y, z, A, B, k, C, D, c, l, E, F, G, H, I int32
	var J, K, d, L, u, N, O, e, P, Q, f, R, S, g, T, v int32
	var U, V, h, W, X, i, Y, Z, aa, w, ab, n, o, p, ac, ad int32
	var ae, af, ag, ah, q, ai, aj, ak int32
	var al, j, am, r, s int64
	t = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	l = t
	j = 0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	d = t
e:
	L = m.G1
	u = 0
	if base.B2i32(L == u)|base.B2i32(d == u) != 0 {
		goto f
	}
	e = c
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	f = l
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	g = e
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	h = g
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	i = h
	r = j
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	w = i
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int64)(unsafe.Add(a, uint32(k)+8))
	c = C
	l = D
	j = al
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = s
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto e
f:
	m.StepsLeft = b - 1
	N = Fn2338(m, c, 17838448)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		n = c
		o = l
		s = j
		p = 0
		goto a
	}
	e = N
	goto g
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+144))))
	f = Q
	goto i
j:
	if f != 0 {
		h = e
		goto o
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	g = S
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		n = g
		o = f
		s = j
		p = v
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	am = *(*int64)(unsafe.Add(a, uint32(h+104)))
	X = *(*int32)(unsafe.Add(a, uint32(h+112)))
	i = X
	r = am
	goto q
r:
	m.StepsLeft = b - 1
	Z = Fn5800(m, r, i)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		n = i
		o = f
		s = r
		p = 2
		goto a
	}
	w = Z
	goto s
t:
	m.StepsLeft = b
	return w
}
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, U, V, W, X, Y, s, Z, aa, t, C, ab, ac, ad, ae, af int32
	var ag, ah, u, ai, aj, D, c, E, ak, F, al, am, an, G, H, ao int32
	var ap, aq, ar, as, i, at, au, av, aw, v, j, f, I, ax, ay, az int32
	var aA, aB, aC, aD, g, aE, aF, d, aG, k, h, aH, w, aI, x, e int32
	var aJ, J, K, aK, aL, L, aM, aN, l, aO, aP, N, aQ, aR, y, z int32
	var aS, aT, aU, aV, O, P, aW, aX, aY, aZ, n, o, p, a0, a1, a2 int32
	var a3, a4, a5, q, a6, a7, a8, a9, ba, bb, bc, Q, bd, be, R, bf int32
	var bg, bh, bi, bj, bk, A, bl, bm, bn int32
	var bo, S, T, B int64
	_, _, _ = aP, aT, aX
	r = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	t = l2
	C = r
	S = 0
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	u = r
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	c = C
	E = r
	B = S
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
j:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(u == G) != 0 {
		goto k
	}
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
p:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = Z
	C = aa
	S = bo
	goto d
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = R
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = B
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = b
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = ah
	goto f
g:
	aj = m.G0
	D = aj - 16
	m.G0 = D
	T = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	c = D
	E = base.B2i32(int64(uint64(T)>>32) == 0)
	B = T
	goto h
i:
	if E != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	if F != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto j
t:
	al = *(*int32)(unsafe.Add(a, uint32(F+552)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+12))))
	if am&32 != 0 {
		goto p
	}
	goto u
k:
	H = 0
	ao = m.G1
	if ao == 2 {
		goto v
	}
	v = t
	j = 16782428
	f = c
	I = H
w:
	ax = m.G1
	if ax == 2 {
		goto x
	}
	g = H
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	k = v
	h = I
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	x = k
	e = f
C:
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(g == J) != 0 {
		goto D
	}
	L = x
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	l = L
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	y = l
	z = e
K:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	O = y
	P = z
O:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
S:
	a9 = m.G1
	if a9 == 1 {
		R = 0
		goto b
	}
	goto l
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = at
	j = aw
	f = au
	I = av
	goto w
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = p
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	goto S
x:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto y
z:
	aF = m.G0
	d = aF - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	aG = Fn5666(m)
	a = m.M
	b = m.StepsLeft
	k = aG
	h = d
	goto A
B:
	if k != 0 {
		y = k
		z = f
		goto K
	}
	m.StepsLeft = b - 1
	w = Fn5773(m)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		O = w
		P = f
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	x = w
	e = aI
	goto C
D:
	K = 1
	m.StepsLeft = b - 1
	aK = Fn7264(m, 16934869, 8, K, e)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == K {
		n = x
		o = e
		p = 0
		goto a
	}
	L = aK
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = aN
	goto G
H:
	m.StepsLeft = b - 1
	aP = Fn7123(m, e, j, l)
	a = m.M
	b = m.StepsLeft
	N = 1
	aQ = m.G1
	if aQ == N {
		n = l
		o = e
		p = N
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	aT = Fn2807(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = y
		o = z
		p = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	aX = Fn5665(m, 1814, h)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		n = O
		o = P
		p = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(B)
q:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	Q = 1
	bd = m.G1
	if bd == Q {
		R = Q
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2730(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Q, R, S, T, U, h, V, W, X, Y, i, w, x, y, Z int32
	var aa, ab, ac, ad, ae, af, q, ag, ah, r, z, ai, aj, j, d, s int32
	var ak, A, al, am, c, an, B, ao, C, ap, aq, ar, as, at, au, av int32
	var D, aw, ax, ay, az, aA, aB, aC, e, aD, aE, k, aF, aG, f, aH int32
	var E, aI, F, G, aJ, aK, t, aL, H, aM, aN, l, aO, u, aP, aQ int32
	var v, aR, I, aS, aT, J, aU, aV, aW, n, o, aX, aY, aZ, a0, a1 int32
	var K, a2, a3, a4, a5, a6, L, a7, a8, a9, N, ba, O, P, bb, bc int32
	var bd, be, bf, bg, p, bh, bi, bj int32
	_ = aP
	g = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	i = l0
	w = g
	x = g
	y = g
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	q = g
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	j = w
	d = x
	s = y
h:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(q == A) != 0 {
		goto i
	}
	c = j
j:
	an = m.G1
	if c != 0 {
		goto k
	}
	B = 1
l:
	if B != 0 {
		goto m
	}
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = V
	w = Y
	x = W
	y = X
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = P
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = af
	goto f
g:
	ah = m.G0
	r = ah - 16
	m.G0 = r
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(z+552)))
	j = aj
	d = r
	s = z
	goto h
i:
	m.StepsLeft = b - 1
	al = Fn2652(m, j, 8)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		O = j
		P = 0
		goto b
	}
	c = al
	goto j
k:
	B = an
	goto l
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	goto n
q:
	C = 0
	ap = m.G1
	if ap == 2 {
		goto t
	}
	D = C
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	e = C
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	k = D
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	f = k
A:
	aH = m.G1
	if f != 0 {
		goto B
	}
	E = 1
C:
	if E != 0 {
		goto D
	}
	H = f
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	l = H
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
I:
	v = l
J:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
L:
	aT = m.G1
	if aT == 0 {
		goto M
	}
	J = v
N:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
R:
	L = 1
	a7 = m.G1
	if a7 == L {
		O = c
		P = L
		goto b
	}
	goto r
t:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	D = av
	goto u
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = o
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + K
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = n
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + K
	goto R
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto w
x:
	m.StepsLeft = b - 1
	aE = Fn5666(m)
	a = m.M
	b = m.StepsLeft
	k = aE
	goto y
z:
	if k != 0 {
		J = k
		goto N
	}
	m.StepsLeft = b - 1
	aG = Fn5773(m)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(aG == 0)
	goto A
B:
	E = aH
	goto C
D:
	aI = m.G1
	F = 0
	if base.B2i32(aI == F)|base.B2i32(e == F) != 0 {
		goto S
	}
	t = f
T:
	aL = m.G1
	if aL == 0 {
		v = t
		goto J
	}
	H = t
	goto E
S:
	G = 0
	m.StepsLeft = b - 1
	aJ = Fn5665(m, 1813, G)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		n = f
		o = G
		goto a
	}
	t = aJ
	goto T
F:
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	l = aN
	goto G
H:
	u = 1
	m.StepsLeft = b - 1
	aP = Fn7264(m, 16943362, 34, u, l)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == u {
		n = l
		o = u
		goto a
	}
	goto I
K:
	I = 1
	m.StepsLeft = b - 1
	Fn7189(m, I)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == I {
		n = v
		o = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		n = J
		o = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	N = s + 180
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	goto p
}
func Fn2840(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ak, al, am, an, ao, n, ap, aq, ar, h, A, o, as, at, au int32
	var av, aw, ax, ay, p, az, aA, B, e, aB, C, D, aC, aD, aE, aF int32
	var aG, E, aH, aI, c, F, aJ, aK, aL, aM, aN, aO, aP, q, aQ, r int32
	var aR, aS, G, H, I, s, aT, J, aU, aV, t, aW, i, K, aX, aY int32
	var aZ, u, a0, a1, L, a2, N, a3, O, P, Q, a4, a5, a6, a7, a8 int32
	var a9, R, ba, bb, bc, j, bd, d, be, S, bf, bg, T, U, V, k int32
	var bh, v, f, w, bi, bj, bk, W, bl, X, Y, bm, bn, Z, aa, ab int32
	var bo, bp, bq, br, bs, bt, x, bu, bv, bw int32
	var y, ac, g, ad, ae, z, af, ag, ah, ai, aj, bx, by int64
	l = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	h = l0
	A = l
	o = l
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	p = l
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	e = A
i:
	aB = m.G1
	C = 0
	if base.B2i32(aB == C)|base.B2i32(p == C) != 0 {
		goto j
	}
	d = h
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	f = d
	w = o
m:
	bi = m.G1
	if bi|w == 0 {
		Y = f >> 1
		goto n
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	X = f
p:
	Y = X
n:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = ap
	A = ar
	o = aq
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	m.StepsLeft = b
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto g
h:
	aA = m.G0
	B = aA - 16
	m.G0 = B
	e = B
	goto i
j:
	D = 0
	aC = m.G1
	if aC == 2 {
		goto r
	}
	c = h
	F = D
s:
	aJ = m.G1
	if aJ == 2 {
		goto t
	}
	q = D
u:
	aQ = m.G1
	if aQ != 0 {
		goto v
	}
	r = base.B2i32(c == 0)
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	s = r
y:
	aT = m.G1
	J = 0
	if base.B2i32(aT == J)|base.B2i32(q == J) != 0 {
		goto z
	}
	t = c
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	i = t
	K = s
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	u = K
E:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	N = i
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bd = m.G1
	if bd == 1 {
		Z = h
		aa = o
		ab = 0
		goto b
	}
	d = j
	goto k
r:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = aH
	F = aI
	goto s
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	j = 0
	goto a
t:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	q = aP
	goto u
v:
	r = F
	goto w
x:
	if r == 0 {
		goto I
	}
J:
	G = 0
	H = base.B2i32(c+1073741824 < G)
	if H == G {
		goto K
	}
	s = H
	goto y
I:
	aS = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		i = c
		K = aS
		goto C
	}
	goto J
K:
	I = 1
	j = c<<(uint(I)%32) | I
	goto a
z:
	m.StepsLeft = b - 1
	aU = Fn1576(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		O = c
		P = s
		Q = 0
		goto c
	}
	t = aU
	goto A
B:
	j = t
	goto a
D:
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+552)))
	u = aZ
	goto E
F:
	m.StepsLeft = b - 1
	a1 = Fn2683(m, u, i)
	a = m.M
	b = m.StepsLeft
	L = 1
	a2 = m.G1
	if a2 == L {
		O = i
		P = u
		Q = L
		goto c
	}
	N = a1
	goto G
H:
	j = N
	goto a
l:
	if d&1 == 0 {
		goto L
	}
	v = d
M:
	f = v
	w = base.B2i32(v&1 == 0)
	goto m
L:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&16384 == 0 {
		goto N
	}
	T = d + 8
	U = int32(uint32(S)>>15) & 7
O:
	m.StepsLeft = b - 1
	V = Fn4643(m, T, U<<2)
	a = m.M
	b = m.StepsLeft
	k = 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	v = (int32(uint32(V)>>(uint(k)%32))&1073741824|(int32(uint32(bh)>>13)&k^V&1073741823))<<(uint(k)%32) | k
	goto M
N:
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bf
	U = bg
	goto O
o:
	m.StepsLeft = b - 1
	bk = Fn3881(m, f)
	a = m.M
	b = m.StepsLeft
	W = 1
	bl = m.G1
	if bl == W {
		Z = f
		aa = w
		ab = W
		goto b
	}
	X = bk
	goto p
q:
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
	y = base.I64_extend_i32_u(bn+Y) + 2198850233
	ac = 0
	g = 32
	ad = 772520036
	ae = int64(uint64(y) >> (uint(g) % 64))
	z = 4294967295
	af = 3924458997
	ag = y & z
	ah = af * ag
	ai = int64(uint64(ah)>>(uint(g)%64)) + af*ae
	aj = ag*ad + ai&z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y*ac + ac + ad*ae + int64(uint64(ai)>>(uint(g)%64)) + int64(uint64(aj)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah&z | aj<<(uint(g)%64)
	bx = *(*int64)(unsafe.Add(a, uint32(e)))
	by = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(bx ^ by)
}
func Fn2855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, S, T, U, V, W, h, X, Y, Z, aa, d, y, z, A, ab int32
	var ac, ad, ae, af, ag, ah, n, ai, aj, B, ak, i, j, o, al, C int32
	var D, am, an, ao, ap, aq, e, ar, as, at, au, av, p, q, r, s int32
	var E, aw, ax, ay, az, aA, aB, aC, F, aD, t, G, aE, H, I, u int32
	var v, aF, J, k, K, aG, aH, L, aI, aJ, aK, aL, aM, aN, aO, f int32
	var aP, aQ, aR, N, aS, c, aT, w, aU, x, aV, aW, O, aX, aY, aZ int32
	var a0, P, Q, R, a1, a2, a3, a4, a5, a6, l, a7, a8, a9 int32
	_ = aW
	g = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	d = l0
	y = g
	z = g
	A = g
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	n = g
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	i = y
	j = z
	o = A
i:
	al = m.G1
	C = 0
	if base.B2i32(al == C)|base.B2i32(n == C) != 0 {
		goto j
	}
	c = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	w = j
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	x = w
o:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
a:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = X
	y = aa
	z = Y
	A = Z
	goto e
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	m.StepsLeft = b
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = ah
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if 4 < uint32(d) {
		goto t
	}
	B = 48
u:
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	i = ak
	j = aj
	o = B
	goto i
t:
	B = 44
	goto u
j:
	D = 0
	am = m.G1
	if am == 2 {
		goto v
	}
	p = i
	q = j
	r = 8
	s = o
	E = D
w:
	aw = m.G1
	if aw == 2 {
		goto x
	}
	F = D
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	u = p
	v = E
A:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(F == J) != 0 {
		goto B
	}
	L = u
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		P = i
		Q = j
		R = 0
		goto b
	}
	c = N
	goto k
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = ar
	q = as
	r = at
	s = au
	E = av
	goto w
E:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	N = 0
	goto c
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	F = aC
	goto y
z:
	t = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if t != 0 {
		goto F
	}
	H = t
	I = 0
G:
	u = H
	v = I
	goto A
F:
	G = t + 12
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	I = aE
	goto G
B:
	k = 0
	K = 1
	m.StepsLeft = b - 1
	aG = Fn2660(m, v, q, r, k, k, k, K, s)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == K {
		goto E
	}
	L = aG
	goto C
D:
	N = L
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	w = base.B2i32(uint32(d) < 5)
	goto m
n:
	if w != 0 {
		goto a
	}
	x = c + 12
	goto o
p:
	m.StepsLeft = b - 1
	aW = Fn5172(m, x, 17839016, d)
	a = m.M
	b = m.StepsLeft
	O = 1
	aX = m.G1
	if aX == O {
		P = c
		Q = x
		R = O
		goto b
	}
	goto q
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ | 32768
	goto a
s:
	m.StepsLeft = b
	return c
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, G, H, I, J, c, K, L, N, O, P, n, o, d, g int32
	var w, Q, R, S, T, U, V, W, p, X, q, Y, x, h, e, Z int32
	var y, aa, i, ab, z, ac, r, ad, ae, j, k, s, t, u, af, A int32
	var ag, l, ah, B, C, D, E, ai, aj, ak, al, am, an, f, ao, ap int32
	var aq int32
	v = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	n = l0
	o = l1
	d = l2
	g = l3
	w = v
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	p = v
g:
	X = m.G1
	if X != 0 {
		goto h
	}
	q = 1
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	h = n
	e = q
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	i = h
m:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(p == z) != 0 {
		goto n
	}
o:
	r = i
b:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	s = r
	t = g
	u = e
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	l = u
a:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = K
	o = L
	d = N
	g = O
	w = P
	goto e
c:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	p = W
	goto g
h:
	q = w
	goto i
j:
	if g != 0 {
		l = q
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	h = base.B2i32(x == 0)
	e = x
	goto k
l:
	if h != 0 {
		r = h
		goto b
	}
	y = e & 3
	if y != 0 {
		r = y
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	i = aa
	goto m
n:
	m.StepsLeft = b - 1
	Fn2721(m, i, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		B = i
		C = g
		D = e
		E = 0
		goto c
	}
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	k = 0
	if j == k {
		l = k
		goto a
	}
	if j&3 != 0 {
		l = k
		goto a
	}
	s = ae
	t = j
	u = k
	goto q
r:
	m.StepsLeft = b - 1
	Fn2721(m, s, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		B = s
		C = t
		D = u
		E = A
		goto c
	}
	goto s
t:
	m.StepsLeft = b
	return l
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, O, P, Q, R, S, c, T, U, V, W, X, d, o, p, q int32
	var r, Y, Z, aa, ab, ac, ad, ae, h, af, z, A, ag, ah, ai, aj int32
	var ak, B, al, am, i, C, an, ao, ap, aq, ar, as, at, D, au, av int32
	var s, aw, E, ax, ay, F, az, aA, aB, aC, aD, aE, aF, G, aG, aH int32
	var aI, H, aJ, e, aK, aL, t, I, j, f, J, aM, aN, k, aO, aP int32
	var K, aQ, l, aR, aS, aT, L, aU, N, aV, u, v, w, x, y, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	n = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	d = l0
	o = l1
	p = l2
	q = n
	r = n
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	h = n
f:
	af = m.G1
	z = 0
	if base.B2i32(af == z)|base.B2i32(h == z) != 0 {
		goto g
	}
	e = r
h:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto i
	}
	t = base.B2i32(d <= 0)
j:
	if t != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = T
	o = X
	p = U
	q = V
	r = W
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	m.StepsLeft = b
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto f
g:
	A = 0
	ag = m.G1
	if ag == 2 {
		goto p
	}
	i = d
	C = A
q:
	an = m.G1
	if an == 2 {
		goto r
	}
	D = A
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	s = C
u:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(D == E) != 0 {
		goto v
	}
	F = i
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G1
	if aJ == 1 {
		u = d
		v = o
		w = q
		x = r
		y = 0
		goto a
	}
	e = H
	goto h
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = al
	C = am
	goto q
y:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	H = 0
	goto b
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto s
t:
	av = *(*int32)(unsafe.Add(a, _consts[27]))
	s = av
	goto u
v:
	m.StepsLeft = b - 1
	ax = Fn1386(m, s, i)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto y
	}
	F = ax
	goto w
x:
	H = F
	goto b
i:
	t = q
	goto j
k:
	I = aK
	goto l
m:
	j = d
	f = o
	J = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto A
	}
	k = J
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	l = k
D:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	L = l
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
H:
	goto n
A:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	k = aN
	goto B
C:
	m.StepsLeft = b - 1
	aP = Fn2869(m, p, k)
	a = m.M
	b = m.StepsLeft
	K = 1
	aQ = m.G1
	if aQ == K {
		u = j
		v = f
		w = k
		x = e
		y = K
		goto a
	}
	l = aP
	goto D
E:
	m.StepsLeft = b - 1
	aS = Fn1400(m, e, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		u = j
		v = f
		w = l
		x = e
		y = 2
		goto a
	}
	L = aS
	goto F
G:
	N = j - 1
	if N != 0 {
		j = N
		f = f + 4
		J = L
		goto z
	}
	goto H
o:
	m.StepsLeft = b
	return e
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, r, D, g, E int32
	var F, am, an, ao, ap, aq, ar, as, s, at, S, au, av, h, aw, ax int32
	var t, ay, az, aA, aB, T, aC, aD, U, aE, aF, aG, aH, aI, u, aJ int32
	var aK, aL, aM, G, i, c, V, aN, aO, aP, aQ, aR, aS, aT, v, aU int32
	var aV, d, j, aW, k, w, aX, l, x, n, y, aY, W, H, aZ, X int32
	var a0, I, a1, Y, z, A, a2, a3, Z, a4, J, a5, o, p, e, a6 int32
	var a7, a8, K, L, N, O, a9, ba, bb, bc, bd, be, B, bf, bg, bh int32
	var aa, bi, ab, bj, P, Q, R, bk, bl, bm, bn, bo, bp, q, bq, br int32
	var bs int32
	_ = aB
	C = 0
	ac = m.G1
	if ac == 2 {
		goto g
	}
	r = l0
	D = l1
	g = l2
	E = C
	F = C
h:
	am = m.G1
	if am == 2 {
		goto i
	}
	s = C
j:
	at = m.G1
	S = 0
	if base.B2i32(at == S)|base.B2i32(s == S) != 0 {
		goto k
	}
	h = E
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	t = F
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
p:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(s == 2) != 0 {
		goto r
	}
	ab = r
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = ah
	D = al
	g = ai
	E = aj
	F = ak
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = R
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Q
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	m.StepsLeft = b
	return 0
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = as
	goto j
k:
	m.StepsLeft = b - 1
	au = Fn2856(m, g)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		P = E
		Q = F
		R = 0
		goto c
	}
	h = au
	goto l
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	t = base.B2i32(ax&128 == 0)
	goto n
o:
	if t != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if az != 17839008 {
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	aB = Fn2901(m, h)
	a = m.M
	b = m.StepsLeft
	T = 1
	aC = m.G1
	if aC == T {
		P = h
		Q = t
		R = T
		goto c
	}
	goto b
r:
	U = 0
	aE = m.G1
	if aE == 2 {
		goto u
	}
	G = r
	i = D
	c = h
	V = U
v:
	aN = m.G1
	if aN == 2 {
		goto w
	}
	v = U
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	k = G
	w = V
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	n = k
	y = i
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	H = n
D:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(v == X) != 0 {
		goto E
	}
F:
	I = H
e:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	z = I
	A = y
H:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(v == 1) != 0 {
		goto I
	}
	J = c
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	o = z
	p = A
	e = J
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(v == 2) != 0 {
		goto L
	}
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G1
	if bi == 1 {
		P = h
		Q = t
		R = 2
		goto c
	}
	ab = aa
	goto s
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = aJ
	i = aM
	c = aK
	V = aL
	goto v
d:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = O
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(B))) = K
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	aa = 0
	goto f
w:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	v = aT
	goto x
y:
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	aW = Fn2451(m)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(base.B2i32(aW != j))
	k = base.B2i32(c == j)
	w = d
	goto z
A:
	if k != 0 {
		o = k
		p = i
		e = c
		goto a
	}
	if c&3 != 0 {
		o = k
		p = i
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = l & 31
	if x == 27 {
		o = l
		p = x
		e = c
		goto a
	}
	if l&2048 != 0 {
		o = l
		p = x
		e = c
		goto a
	}
	n = l
	y = base.B2i32(x != 5)
	goto B
C:
	if y != 0 {
		I = n
		goto e
	}
	W = base.B2i32(n&49152 == 0)
	if n&49152 == 0 {
		I = W
		goto e
	}
	H = W
	goto D
E:
	m.StepsLeft = b - 1
	Fn5257(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		K = H
		L = y
		N = c
		O = 0
		goto d
	}
	goto F
G:
	Y = w + 12
	z = Y
	A = Y
	goto H
I:
	m.StepsLeft = b - 1
	a3 = Fn2457(m, 2032, z, 2033, A)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a4 = m.G1
	if a4 == Z {
		K = z
		L = A
		N = c
		O = Z
		goto d
	}
	J = a3
	goto J
K:
	m.G0 = w + 32
	aa = J
	goto f
L:
	m.StepsLeft = b - 1
	Fn2415(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		K = o
		L = p
		N = e
		O = 2
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return ab
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, H, I, J, K, L, g, N, O, P, Q, d, c, e, x, R int32
	var S, T, U, V, W, X, h, Y, i, Z, aa, j, ab, y, ac, ad int32
	var f, ae, z, k, l, af, n, ag, ah, A, ai, B, C, p, aj, q int32
	var D, E, F, ak, G, al, am, r, s, t, u, v, an, ao, ap, aq int32
	var ar, as, o, at, au, av int32
	w = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	c = l1
	e = l2
	x = w
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	h = w
e:
	Y = m.G1
	if Y != 0 {
		goto f
	}
	i = base.B2i32(d <= 0)
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	j = i
i:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(h == y) != 0 {
		goto j
	}
	f = e
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = d
	l = j
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	n = c
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	B = f
q:
	C = n
	p = B
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	q = k
	D = C
	E = p
	F = l
t:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	am = m.G1
	if am == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = N
	c = Q
	e = O
	x = P
	goto c
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto e
f:
	i = x
	goto g
h:
	if i != 0 {
		q = d
		D = c
		E = e
		F = i
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aa
	goto i
j:
	m.StepsLeft = b - 1
	ac = Fn2869(m, e, j)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		r = d
		s = c
		t = e
		u = j
		v = 0
		goto a
	}
	f = ac
	goto k
l:
	z = d - 1
	k = z
	l = base.B2i32(z == 0)
	goto m
n:
	if l != 0 {
		C = c
		p = f
		goto r
	}
	n = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn4097(m, k, n, f)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		r = k
		s = n
		t = f
		u = l
		v = A
		goto a
	}
	B = ah
	goto q
s:
	m.StepsLeft = b
	return p
u:
	G = 1
	m.StepsLeft = b - 1
	Fn6149(m, q, G, -1)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == G {
		r = q
		s = D
		t = E
		u = F
		v = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, K, L, N, O, c, P, Q, R, S, T, f, g, h, s int32
	var t, U, V, W, X, Y, Z, aa, o, ab, ac, u, ad, d, p, ae int32
	var v, w, af, ag, ah, ai, aj, x, ak, al, i, y, am, an, ao, ap int32
	var aq, ar, as, z, at, au, j, k, av, A, aw, ax, B, ay, az, aA int32
	var aB, aC, aD, aE, C, aF, aG, aH, D, aI, l, aJ, q, aK, r, aL int32
	var aM, E, aN, F, G, H, I, aO, aP, aQ, aR, aS, aT, e, aU, aV int32
	var aW int32
	n = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
	s = n
	t = n
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	o = n
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	d = s
	p = t
h:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(o == v) != 0 {
		goto i
	}
	l = f
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	q = g
l:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
	E = l
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = P
	g = T
	h = Q
	s = R
	t = S
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = aa
	goto f
g:
	ac = m.G0
	u = ac - 16
	m.G0 = u
	ad = *(*int32)(unsafe.Add(a, uint32(h+4)))
	d = u
	p = ad
	goto h
i:
	w = 0
	af = m.G1
	if af == 2 {
		goto p
	}
	i = g
	y = w
q:
	am = m.G1
	if am == 2 {
		goto r
	}
	z = w
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	k = y
u:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(z == A) != 0 {
		goto v
	}
	B = i
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		G = f
		H = g
		I = 0
		goto a
	}
	l = D
	goto j
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = ak
	y = al
	goto q
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	D = 0
	goto b
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto s
t:
	au = m.G0
	j = au - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	k = j
	goto u
v:
	m.StepsLeft = b - 1
	aw = Fn1388(m, 2, k)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	B = aw
	goto w
x:
	m.G0 = k + 16
	D = B
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	q = 1
	goto l
m:
	r = 1
	m.StepsLeft = b - 1
	aL = Fn6295(m, p, 141, r, d)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == r {
		G = l
		H = q
		I = r
		goto a
	}
	E = aL
	goto n
o:
	if E&-3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 6
	F = q
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
z:
	F = 0
	goto A
}
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, aC, aD, aE, aF, G, aG, aH, H, e, aI, aJ, aK, aL, aM, aN int32
	var aO, i, aP, aQ, f, aR, I, aS, J, aT, aU, aV, aW, aX, K, aY int32
	var aZ, j, L, a0, k, a1, a2, a3, a4, a5, a6, a7, a8, N, a9, ba int32
	var O, bb, P, n, o, Q, bc, R, g, p, S, T, U, V, W, q int32
	var X, Y, r, Z, aa, bd, ab, ac, s, ad, be, ae, af, t, bf, bg int32
	var bh, bi, bj, bk, ag, bl, bm, bn, ah, bo, d, bp, ai, aj, ak, u int32
	var bq, v, br, bs, bt, bu, bv, w, bw, bx, by, h, al, am, bz, bA int32
	var bB, bC, bD, bE, bF, x, bG, bH, bI, l, y, bJ, an, bK, bL, c int32
	var bM, bN, bO, ao, bP, bQ, ap, aq, z, ar, bR, as, at, au, av, bS int32
	var bT, bU, bV, bW, bX, A, bY, bZ, b0, aw, ax, b1, B, b2, ay, az int32
	var b3, b4, C, b5, b6, b7, D, E, F, b8, b9, ca, cb, cc, cd, aA int32
	var ce, cf, cg int32
	var ch, ci, cj int64
	aB = m.G1
	if aB == 2 {
		goto f
	}
	H = l0
	e = l2
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	i = 0
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	f = H
k:
	aR = m.G1
	if f != 0 {
		goto l
	}
	I = 1
m:
	if I != 0 {
		goto n
	}
	ay = f
	az = e
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	C = ay
q:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aG
	e = aH
	goto g
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = F
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = E
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto i
j:
	m.StepsLeft = b - 1
	aQ = Fn2337(m, e, 17941972)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(aQ == 0)
	goto k
l:
	I = aR
	goto m
n:
	aS = m.G1
	J = 0
	if base.B2i32(aS == J)|base.B2i32(i == J) != 0 {
		goto u
	}
	d = e
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	u = f
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	B = u
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	ay = B
	az = d
	goto o
u:
	aT = m.G1
	if aT == 2 {
		goto B
	}
	j = e
	L = 0
C:
	a0 = m.G1
	if a0 != 0 {
		goto D
	}
	k = -1
E:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	N = 0
G:
	if base.B2i32(a1 == 0)|base.B2i32(N == 0) != 0 {
		goto H
	}
	O = j
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		D = f
		E = e
		F = 0
		goto a
	}
	d = ah
	goto v
K:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = k
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	ah = 0
	goto b
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = aY
	L = aZ
	goto C
D:
	k = L
	goto E
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	N = a8
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn2338(m, j, 17941972)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto K
	}
	O = a9
	goto I
J:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if n == 0 {
		t = k
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if o == 0 {
		t = k
		goto c
	}
	Q = 8
	bc = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(bc+Q)))
	if o != R {
		goto L
	}
	g = 0
M:
	p = *(*int32)(unsafe.Add(a, uint32(n+8)))
	S = *(*int32)(unsafe.Add(a, uint32(p+88)))
	T = *(*int32)(unsafe.Add(a, uint32(p+96)))
	switch T {
	case 0:
		ae = T
		goto N
	case 1:
		s = S
		goto O
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(p+100)))
	if g <= 53 {
		goto P
	}
	q = g - 54
	X = U + int32(uint32(q)>>9)*80
	Y = X + 48
	r = int32(uint32(q)>>6) & 7
	if r != 0 {
		goto Q
	}
	aa = 0
R:
	cj = *(*int64)(unsafe.Add(a, uint32(Y+r<<3+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = base.I32_wrap_i64(base.I64_popcnt(cj<<(uint(base.I64_extend_i32_u(q^-1))%64))) + (bd + aa)
S:
	ac = 12
	s = S + ab*ac - ac
O:
	ad = 0
	if s == ad {
		af = ad
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ae = be
N:
	af = ae
T:
	t = af
c:
	ah = t
	goto b
L:
	g = (o-R)>>2 - 1
	goto M
P:
	V = 9
	W = base.I32_div_s(g, V)
	ch = *(*int64)(unsafe.Add(a, uint32(U+W<<3)))
	ab = base.I32_wrap_i64(int64(uint64(ch)>>(uint(base.I64_extend_i32_u((g-W*V)*7))%64))) & 127
	goto S
Q:
	ci = *(*int64)(unsafe.Add(a, uint32(X+56)))
	Z = 9
	aa = base.I32_wrap_i64(int64(uint64(ci)>>(uint(base.I64_extend_i32_u(r*Z-Z))%64))) & 511
	goto R
w:
	if d == -1 {
		goto U
	}
	ai = 0
	aj = base.B2i32(d+1073741824 < ai)
	if aj == ai {
		goto V
	}
	u = aj
	goto x
U:
	m.StepsLeft = b
	return 2
V:
	ak = 1
	m.StepsLeft = b
	return d<<(uint(ak)%32) | ak
y:
	v = 0
	br = m.G1
	if br == 2 {
		goto W
	}
	h = d
	al = v
	am = v
X:
	bz = m.G1
	if bz == 2 {
		goto Y
	}
	x = v
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	l = al
	y = am
ab:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(x == an) != 0 {
		goto ac
	}
	c = l
ad:
	bM = m.G1
	if bM == 0 {
		goto ae
	}
af:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(x == 1) != 0 {
		goto ag
	}
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	b1 = m.G1
	if b1 == ax {
		D = u
		E = d
		F = ax
		goto a
	}
	B = aw
	goto z
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = bw
	al = by
	am = bx
	goto X
e:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = av
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	aw = 0
	goto d
Y:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	x = bF
	goto Z
aa:
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	l = bI
	y = bH
	goto ab
ac:
	m.StepsLeft = b - 1
	bK = Fn2662(m, l, y, 10, 20)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		au = l
		av = 0
		goto e
	}
	c = bK
	goto ad
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bN&-253953 | 57344
	goto af
ag:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bP = m.G1
	if bP == ao {
		au = c
		av = ao
		goto e
	}
	goto ah
ai:
	ap = h >> 31
	aq = ap ^ h - ap
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&16384 != 0 {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aq
	as = z
	at = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = at
	if h < 0 {
		goto al
	}
am:
	aw = c
	goto d
aj:
	ar = z&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = ar
	at = aq
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = as & -8193
	goto am
A:
	m.StepsLeft = b
	return B
p:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = b4
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, C, 16867576, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		D = C
		E = az
		F = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ag, ah, ai, aj, ak, s, al, am, an, t, d, K, ao, ap, aq int32
	var ar, as, at, au, k, av, e, aw, ax, l, ay, L, N, az, aA, f int32
	var aB, u, aC, aD, aE, aF, aG, n, aH, aI, aJ, aK, o, v, w, O int32
	var aL, aM, aN, aO, aP, aQ, aR, P, aS, Q, R, aT, S, aU, x, y int32
	var aV, T, g, aW, aX, U, aY, aZ, a0, a1, a2, a3, a4, p, a5, a6 int32
	var a7, V, W, a8, h, a9, ba, X, bb, bc, bd, be, bf, Y, bg, bh int32
	var c, Z, bi, bj, bk, bl, bm, bn, bo, q, bp, r, bq, br, bs, i int32
	var bt, aa, bu, bv, j, bw, z, A, bx, ab, by, bz, ac, ad, bA, bB int32
	var bC, B, C, D, bD, bE, bF, bG, bH, bI, ae, bJ, bK, bL, af, bM int32
	var E, bN, F, G, H, bO, bP, bQ, bR, bS, bT, I, bU, bV, bW int32
	J = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	t = l0
	d = l1
	K = J
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	k = J
i:
	av = m.G1
	if av != 0 {
		goto j
	}
	e = base.B2i32(0 <= d)
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	l = t
m:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(k == L) != 0 {
		goto n
	}
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	f = l
q:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	h = e
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	E = f
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(s)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = al
	d = an
	K = am
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	m.StepsLeft = b
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto i
j:
	e = K
	goto k
l:
	if e != 0 {
		f = t
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	l = ax
	goto m
n:
	N = 0
	m.StepsLeft = b - 1
	Fn2311(m, l, 16921732, N)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = l
		G = e
		H = N
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto y
	}
	o = u
	v = 32794
	w = 20
	O = u
z:
	aL = m.G1
	if aL == 2 {
		goto A
	}
	P = u
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	y = O
D:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(P == T) != 0 {
		goto E
	}
	U = o
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = 1
	a8 = m.G1
	if a8 == W {
		F = f
		G = e
		H = W
		goto a
	}
	h = V
	goto s
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aH
	v = aK
	w = aI
	O = aJ
	goto z
H:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = g
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	V = 0
	goto c
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto B
C:
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	if Q != 0 {
		x = Q
		goto d
	}
	R = 0
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	S = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if S == R {
		x = R
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S+12)))
	x = aU
d:
	y = x
	goto D
E:
	g = 0
	m.StepsLeft = b - 1
	aW = Fn2660(m, y, o, v, g, g, g, g, w)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto H
	}
	U = aW
	goto F
G:
	V = U
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	goto u
v:
	X = 0
	bb = m.G1
	if bb == 2 {
		goto I
	}
	c = d
	Z = X
J:
	bi = m.G1
	if bi == 2 {
		goto K
	}
	q = X
L:
	bp = m.G1
	if bp != 0 {
		goto M
	}
	r = base.B2i32(c < 0)
N:
	bq = m.G1
	if bq == 0 {
		goto O
	}
	i = r
P:
	bt = m.G1
	aa = 0
	if base.B2i32(bt == aa)|base.B2i32(q == aa) != 0 {
		goto Q
	}
	j = c
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	z = j
	A = i
T:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	ac = z
	ad = A
X:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(q == 2) != 0 {
		goto Y
	}
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bM = m.G1
	if bM == 1 {
		F = f
		G = h
		H = 2
		goto a
	}
	E = af
	goto w
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c = bg
	Z = bh
	goto J
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = D
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	af = 0
	goto e
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	q = bo
	goto L
M:
	r = Z
	goto N
O:
	if r != 0 {
		z = c
		A = r
		goto T
	}
	br = *(*int32)(unsafe.Add(a, _consts[19]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+552)))
	i = bs
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn2652(m, i, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		B = c
		C = i
		D = 0
		goto b
	}
	j = bu
	goto R
S:
	if j == 0 {
		ac = j
		ad = i
		goto X
	}
	af = j
	goto e
U:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	ab = 1
	by = m.G1
	if by == ab {
		B = z
		C = A
		D = ab
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		B = ac
		C = ad
		D = 2
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = int32(uint32(d+3) >> 2)
	*(*int32)(unsafe.Add(a, uint32(h+8))) = E
	m.StepsLeft = b
	return E
}
func Fn3106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, K, L, N, O, f, P, Q, R, S, d, e, t, u, T int32
	var U, V, W, X, Y, Z, o, aa, ab, v, g, h, ac, w, p, ad int32
	var x, y, ae, af, ag, ah, ai, q, aj, ak, al, i, r, z, am, an int32
	var ao, ap, aq, ar, as, A, at, au, B, c, av, C, D, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, s, aG, aH, aI, aJ, aK, aL, j, aM int32
	var aN, k, aO, E, aP, aQ, F, aR, G, H, I, aS, aT, aU, aV, aW int32
	var aX, l, aY, aZ, a0 int32
	var a1 int64
	n = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	d = l0
	e = l1
	t = n
	u = n
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = n
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	g = t
	h = u
h:
	ac = m.G1
	if h != 0 {
		goto i
	}
	w = 1
j:
	p = 0
	ad = m.G1
	if base.B2i32(ad == p)|base.B2i32(o == p) != 0 {
		goto k
	}
	x = p
l:
	if x != 0 {
		goto m
	}
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	j = h
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	k = d
r:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	F = k
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = P
	e = Q
	t = S
	u = R
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = I
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto f
g:
	ab = m.G0
	v = ab - 16
	m.G0 = v
	g = v
	h = base.B2i32(e&-3 == 0)
	goto h
i:
	w = ac
	goto j
k:
	x = w
	goto l
m:
	y = 0
	ae = m.G1
	if ae == 2 {
		goto x
	}
	i = g
	r = e
	z = y
y:
	am = m.G1
	if am == 2 {
		goto z
	}
	A = y
A:
	at = m.G1
	if at == 0 {
		goto B
	}
	c = z
C:
	av = m.G1
	C = 0
	if base.B2i32(av == C)|base.B2i32(A == C) != 0 {
		goto D
	}
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
b:
	aJ = m.G1
	if aJ == 1 {
		G = d
		H = h
		I = 0
		goto a
	}
	goto n
x:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = aj
	r = ak
	z = al
	goto y
G:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	goto b
z:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	A = as
	goto A
B:
	au = m.G0
	B = au - 16
	m.G0 = B
	c = B
	goto C
D:
	D = 1
	m.StepsLeft = b - 1
	Fn5814(m, c, r, D)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == D {
		goto G
	}
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i))) = a1
	az = base.I32_div_s(ay, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_s(az)
	m.G0 = c + 16
	goto b
o:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = aL
	goto p
q:
	if j != 0 {
		F = d
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, _consts[35]))
	k = aN
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, k, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	aP = m.G1
	if aP == E {
		G = k
		H = j
		I = E
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(j+128))) = e
	m.G0 = g + 16
	m.StepsLeft = b
	return F
}
func Fn3109(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ay, az, aA, aB, aC, E, aD, aE, aF, e, ac, ad, aG, aH, aI int32
	var aJ, aK, aL, aM, n, aN, aO, aP, o, h, aQ, ae, af, aR, aS, aT int32
	var aU, aV, p, aW, aX, aY, aZ, i, q, r, ag, a0, a1, a2, a3, a4 int32
	var a5, a6, j, a7, a8, ah, ai, f, c, a9, aj, ak, al, ba, s, F int32
	var G, H, I, J, bb, am, bc, bd, t, k, g, be, bf, bg, an, bh int32
	var K, bi, u, bj, bk, bl, L, bm, bn, bo, ao, bp, v, w, x, y int32
	var bq, br, bs, bt, bu, bv, z, bw, bx, by, ap, bz, l, bA, A, bB int32
	var bC, bD, B, bE, N, bF, bG, bH, bI, bJ, O, bK, bL, bM, d, P int32
	var Q, bN, bO, bP, bQ, bR, bS, bT, C, bU, R, bV, S, aq, ar, as int32
	var bW, bX, at, bY, bZ, au, b0, b1, b2, b3, b4, T, b5, b6, b7, b8 int32
	var b9, ca, U, cb, cc, cd, av, ce, V, cf, cg, ch, ci, cj, ck, cl int32
	var cm, W, cn, co, cp, cq, cr, cs, ct, cu, aw, cv, cw, cx, cy, cz int32
	var cA, cB, ax, cC, cD, cE, cF, cG, cH, cI, X, Y, Z, aa, cJ, cK int32
	var cL, cM, cN, cO, ab, cP, cQ, cR int32
	D = 0
	ay = m.G1
	if ay == 2 {
		goto j
	}
	e = l0
	ac = D
	ad = D
k:
	aG = m.G1
	if aG == 2 {
		goto l
	}
	n = D
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	o = ac
	h = ad
o:
	aQ = m.G1
	ae = 0
	if base.B2i32(aQ == ae)|base.B2i32(n == ae) != 0 {
		goto p
	}
	l = o
q:
	bA = m.G1
	if bA != 0 {
		goto r
	}
	A = base.B2i32(h != 64)
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	B = e
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	V = B
f:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	m.StepsLeft = b
	return
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e = aD
	ac = aF
	ad = aE
	goto k
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	m.StepsLeft = b
	return
l:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = aM
	goto m
n:
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	aP = *(*int32)(unsafe.Add(a, uint32(e+24)))
	o = aP
	h = aO
	goto o
p:
	af = 0
	aR = m.G1
	if aR == 2 {
		goto A
	}
	i = 16844769
	q = h
	r = o
	ag = af
B:
	a0 = m.G1
	if a0 == 2 {
		goto C
	}
	j = af
D:
	a7 = m.G1
	if a7 == 0 {
		goto E
	}
	f = r
	c = ag
F:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
	H = i
	I = q
	J = f
H:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(j == am) != 0 {
		goto I
	}
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	t = H
	k = I
	g = J
L:
	be = m.G1
	if be == 0 {
		goto M
	}
N:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	K = t
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	u = K
R:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
	L = k
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
	ao = g
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G1
	if bz == 1 {
		X = e
		Y = o
		Z = h
		aa = 0
		goto c
	}
	l = ap
	goto q
A:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = aW
	q = aZ
	r = aX
	ag = aY
	goto B
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	ap = 0
	goto g
C:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
	goto D
E:
	a8 = m.G0
	ah = a8 - 16
	m.G0 = ah
	if r != 0 {
		goto X
	}
	ai = 2
Y:
	f = ai
	c = ah
	goto F
X:
	ai = r
	goto Y
G:
	if q != 0 {
		t = i
		k = q
		g = f
		goto L
	}
	if f == 2 {
		s = 16957783
		F = f
		goto h
	}
	aj = f + 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	al = base.B2i32(ak&32 == 0)
	if ak&32 == 0 {
		s = aj
		F = al
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = ba
	F = al
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if i != 0 {
		goto Z
	}
	G = 16920733
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = G
	I = s
	J = F
	goto H
Z:
	G = i
	goto aa
I:
	m.StepsLeft = b - 1
	Fn2330(m, 16909753, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		v = H
		w = I
		x = J
		y = 0
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	goto N
O:
	m.StepsLeft = b - 1
	bg = Fn5240(m, t)
	a = m.M
	b = m.StepsLeft
	an = 1
	bh = m.G1
	if bh == an {
		v = t
		w = k
		x = g
		y = an
		goto a
	}
	K = bg
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	u = c + 8
	goto R
S:
	m.StepsLeft = b - 1
	bk = Fn2405(m, k)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		v = u
		w = k
		x = g
		y = 2
		goto a
	}
	L = bk
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn4062(m, 2, u, L)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = u
		w = L
		x = g
		y = 3
		goto a
	}
	ao = bn
	goto V
W:
	m.G0 = c + 16
	ap = ao
	goto g
r:
	A = h
	goto s
t:
	if A != 0 {
		V = e
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bC&131072 == 0 {
		V = e
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, _consts[36]))
	B = bD
	goto u
v:
	N = 0
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	d = l
	P = B
	Q = 27
ac:
	bN = m.G1
	if bN == 2 {
		goto ad
	}
	C = N
ae:
	bU = m.G1
	if bU != 0 {
		goto af
	}
	R = base.B2i32(d == 0)
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	ar = R
	as = N
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
ak:
	bX = m.G1
	at = 0
	if base.B2i32(bX == at)|base.B2i32(C == at) != 0 {
		goto al
	}
d:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(C == 1) != 0 {
		goto am
	}
an:
	b1 = m.G1
	if b1 == 0 {
		goto i
	}
b:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(C == 2) != 0 {
		goto ao
	}
ap:
	b4 = m.G1
	if b4 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	av = 1
	ce = m.G1
	if ce == av {
		X = B
		Y = l
		Z = A
		aa = av
		goto c
	}
	goto w
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d = bK
	P = bL
	Q = bM
	goto ac
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = T
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	goto i
ad:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	C = bT
	goto ae
af:
	R = N
	goto ag
ah:
	if R != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = S & 31
	if aq == 27 {
		goto b
	}
	if S&2048 != 0 {
		goto b
	}
	ar = S
	as = base.B2i32(aq != 5)
	goto ai
aj:
	if as != 0 {
		goto d
	}
	if ar&49152 == 0 {
		goto d
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5257(m, d)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		T = 0
		goto e
	}
	goto d
am:
	m.StepsLeft = b - 1
	Fn6063(m, d, P, Q)
	a = m.M
	b = m.StepsLeft
	au = 1
	b0 = m.G1
	if b0 == au {
		T = au
		goto e
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2415(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = 2
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	W = l
as:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto at
	}
	aw = 0
au:
	if base.B2i32(cn == 0)|base.B2i32(aw == 0) != 0 {
		goto av
	}
aw:
	cw = m.G1
	if cw == 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 1 {
		X = V
		Y = l
		Z = A
		aa = 2
		goto c
	}
	goto y
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	W = cm
	goto as
az:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + ax
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = W
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + ax
	goto ay
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aw = cu
	goto au
av:
	m.StepsLeft = b - 1
	Fn2445(m, W, 6, 10)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, R, S, T, U, V, e, W, X, Y, Z, c, f, g, w, aa int32
	var ab, ac, ad, ae, af, ag, q, ah, ai, x, d, y, aj, ak, al, z int32
	var A, am, an, B, C, ao, ap, D, aq, h, i, j, ar, E, as, at int32
	var au, av, aw, k, ax, ay, az, aA, l, r, s, t, aB, aC, aD, aE int32
	var aF, aG, aH, aI, F, G, aJ, aK, H, aL, aM, aN, aO, aP, aQ, aR int32
	var n, aS, aT, aU, I, aV, J, aW, u, K, L, aX, v, aY, aZ, N int32
	var O, P, Q, a0, a1, a2, a3, a4, a5, o, a6, a7, a8 int32
	p = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	f = l1
	g = l2
	w = p
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	q = p
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	d = w
	y = p
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	h = c
	i = f
	j = g
j:
	ar = m.G1
	E = 0
	if base.B2i32(ar == E)|base.B2i32(q == E) != 0 {
		goto k
	}
	J = h
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	u = J
	K = i
	L = j
n:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = W
	f = X
	g = Y
	w = Z
	goto d
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = b
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto f
g:
	ai = m.G0
	x = ai - 16
	m.G0 = x
	d = x
	y = base.B2i32(2 <= uint32(c))
	goto h
i:
	if y != 0 {
		u = c
		K = f
		L = g
		goto n
	}
	if c == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ap
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	h = D
	i = aq
	j = d + 12
	goto j
r:
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	if ak != 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	z = *(*int32)(unsafe.Add(a, uint32(al+28)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	am = *(*int32)(unsafe.Add(a, uint32(z+16)))
	an = *(*int32)(unsafe.Add(a, uint32(am+20)))
	if A == an {
		goto u
	}
	B = A + 188
v:
	C = B
w:
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ao
	goto s
t:
	C = 18595076
	goto w
u:
	B = 18595076
	goto v
k:
	as = m.G1
	if as == 2 {
		goto x
	}
	l = h
	r = i
	s = 1
	t = j
y:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto z
	}
	F = 0
A:
	if base.B2i32(aB == 0)|base.B2i32(F == 0) != 0 {
		goto B
	}
	H = l
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		N = h
		O = i
		P = j
		Q = 0
		goto a
	}
	J = I
	goto l
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ax
	r = ay
	s = az
	t = aA
	goto y
E:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	I = 0
	goto b
z:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = aI
	goto A
B:
	G = 1
	m.StepsLeft = b - 1
	aJ = Fn6194(m, l, r, s, t, G)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == G {
		goto E
	}
	H = aJ
	goto C
D:
	I = H
	goto b
m:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
o:
	v = 1
	m.StepsLeft = b - 1
	Fn6149(m, u, 0, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == v {
		N = u
		O = K
		P = L
		Q = v
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, S, T, U, V, W, f, X, Y, Z, aa, ab, h, i, e, G int32
	var s, ac, ad, ae, af, ag, ah, ai, j, aj, ak, H, c, al, I, am int32
	var an, ao, ap, aq, k, l, n, ar, as, J, at, o, au, t, av, aw int32
	var ax, ay, az, u, aA, aB, aC, v, K, L, aD, aE, aF, aG, aH, aI int32
	var aJ, N, aK, p, aL, d, aM, aN, aO, aP, aQ, aR, O, aS, aT, w int32
	var aU, P, aV, x, aW, q, y, z, aX, Q, R, aY, aZ, a0, a1, a2 int32
	var a3, a4, A, a5, a6, a7, a8, a9, B, C, D, E, F, ba, bb, bc int32
	var bd, be, bf, g, bg, bh, bi int32
	r = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	h = l0
	i = l1
	e = l2
	G = r
	s = r
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	j = r
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	c = G
i:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(j == I) != 0 {
		goto j
	}
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	k = h
	l = i
	n = s
m:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	o = e
o:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = X
	i = ab
	e = Y
	G = Z
	s = aa
	goto e
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = F
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto g
h:
	ak = m.G0
	H = ak - 16
	m.G0 = H
	c = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn3343(m, h, i, c, e)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		B = h
		C = i
		D = e
		E = s
		F = 0
		goto a
	}
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aq
	l = ao
	n = ap & 1
	goto m
n:
	m.StepsLeft = b - 1
	as = Fn3131(m, k, l, n, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	at = m.G1
	if at == J {
		B = k
		C = l
		D = e
		E = n
		F = J
		goto a
	}
	o = as
	goto o
p:
	t = 0
	av = m.G1
	if av == 2 {
		goto s
	}
	v = o
	K = t
	L = t
t:
	aD = m.G1
	if aD == 2 {
		goto u
	}
	N = t
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	y = K
	z = L
x:
	aX = m.G1
	Q = 0
	if base.B2i32(aX == Q)|base.B2i32(N == Q) != 0 {
		goto y
	}
c:
	a8 = m.G1
	if a8 == 1 {
		B = k
		C = l
		D = o
		E = n
		F = 2
		goto a
	}
	goto q
s:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = aA
	K = aB
	L = aC
	goto t
z:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = R
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	goto c
u:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto v
w:
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = *(*int32)(unsafe.Add(a, uint32(p+8)))
	d = aL
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != 0 {
		goto B
	}
C:
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP&2147418113 == 1717960705 {
		goto D
	}
	O = d + 28
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(O) < uint32(aS+aT<<2) {
		d = O
		goto A
	}
	q = 0
b:
	y = q
	z = p
	goto x
E:
	w = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aU&2 != 0 {
		q = w
		goto b
	}
	P = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P-4)))
	x = aV & -4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aW&2 == 0 {
		P = x
		goto F
	}
	q = x
	goto b
B:
	aN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aN != 0 {
		goto E
	}
	goto C
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	q = aR
	goto b
y:
	R = 0
	m.StepsLeft = b - 1
	Fn6197(m, z, y, R, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto z
	}
	goto c
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
}
func Fn3253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, J, aJ, aK, aL, z, K, L, aM, aN, aO int32
	var aP, aQ, aR, aS, A, aT, ah, N, aU, aV, aW, aX, aY, ai, aZ, a0 int32
	var c, aj, a1, a2, a3, a4, a5, a6, a7, e, a8, q, a9, r, ak, s int32
	var al, ba, am, O, bb, an, bc, P, bd, t, be, B, bf, ao, bg, bh int32
	var g, bi, bj, bk, Q, bl, bm, C, bn, bo, bp, R, S, bq, br, bs int32
	var bt, T, bu, bv, bw, h, i, j, bx, by, bz, bA, bB, bC, ap, bD int32
	var bE, bF, aq, bG, k, bH, ar, D, E, bI, as, F, u, bJ, bK, U int32
	var bL, bM, bN, bO, bP, at, bQ, bR, d, au, bS, bT, bU, bV, bW, bX int32
	var bY, f, bZ, v, b0, w, av, x, aw, b1, ax, V, b2, ay, b3, W int32
	var b4, y, b5, G, b6, az, b7, b8, l, b9, ca, cb, X, cc, cd, H int32
	var ce, cf, cg, Y, Z, ch, ci, cj, ck, aa, cl, cm, cn, n, o, p int32
	var co, cp, cq, cr, cs, ct, aA, cu, cv, cw, aB, cx, cy, aC, aD, cz int32
	var cA, ab, cB, cC, cD, ac, ad, ae, af, cE, cF, cG, cH, cI, cJ, ag int32
	var cK, cL, cM int32
	I = 0
	aE = m.G1
	if aE == 2 {
		goto k
	}
	z = l0
	K = I
	L = I
l:
	aM = m.G1
	if aM == 2 {
		goto m
	}
	A = I
n:
	aT = m.G1
	ah = 0
	if base.B2i32(aT == ah)|base.B2i32(A == ah) != 0 {
		goto o
	}
	k = z
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	D = K
	E = L
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	F = D
	u = E
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
v:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
e:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	aC = F
	aD = u
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	ab = k
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 2) != 0 {
		goto B
	}
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	z = aJ
	K = aK
	L = aL
	goto l
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = af
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	m.StepsLeft = b
	return 0
m:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = aS
	goto n
o:
	N = 0
	aU = m.G1
	if aU == 2 {
		goto E
	}
	c = z
	aj = N
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	e = N
H:
	a8 = m.G1
	if a8 != 0 {
		goto I
	}
	q = base.B2i32(c == 0)
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	s = q
	al = N
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	O = s
N:
	bb = m.G1
	an = 0
	if base.B2i32(bb == an)|base.B2i32(e == an) != 0 {
		goto O
	}
P:
	P = O
g:
	bd = m.G1
	if bd == 0 {
		goto Q
	}
	B = P
R:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 1) != 0 {
		goto S
	}
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
	g = B
c:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto V
	}
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
	Q = g
Y:
	bl = m.G1
	if bl == 0 {
		goto Z
	}
	C = c
aa:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	R = C
	S = Q
ae:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	bs = m.G1
	if bs == 0 {
		goto ah
	}
	T = R
ai:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 5) != 0 {
		goto aj
	}
ak:
	bw = m.G1
	if bw == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = m.G1
	if bG == 1 {
		ac = z
		ad = K
		ae = L
		af = 0
		goto f
	}
	k = aq
	goto p
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c = aZ
	aj = a0
	goto F
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = j
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = h
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = i
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	aq = 0
	goto h
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	e = a7
	goto H
I:
	q = aj
	goto J
K:
	if q != 0 {
		g = q
		goto c
	}
	if c&3 != 0 {
		g = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = r & 31
	if ak == 27 {
		g = r
		goto c
	}
	if r&2048 != 0 {
		g = r
		goto c
	}
	s = r
	al = base.B2i32(ak != 5)
	goto L
M:
	if al != 0 {
		P = s
		goto g
	}
	am = base.B2i32(s&49152 == 0)
	if s&49152 == 0 {
		P = am
		goto g
	}
	O = am
	goto N
O:
	m.StepsLeft = b - 1
	Fn5257(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		h = c
		i = O
		j = 0
		goto a
	}
	goto P
Q:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t == 0 {
		Q = t
		goto Y
	}
	be = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if be < 0 {
		R = c
		S = t
		goto ae
	}
	B = t
	goto R
S:
	m.StepsLeft = b - 1
	Fn3150(m, B)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bg = m.G1
	if bg == ao {
		h = c
		i = B
		j = ao
		goto a
	}
	goto T
U:
	aq = c
	goto h
V:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		h = c
		i = g
		j = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	C = bm
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2311(m, C, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		h = C
		i = Q
		j = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn5654(m)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = R
		i = S
		j = 4
		goto a
	}
	goto ag
ah:
	bt = *(*int32)(unsafe.Add(a, _consts[35]))
	T = bt
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2311(m, T, 17839664, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = T
		i = S
		j = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(k+8)))
	D = base.B2i32(ar == 0)
	E = ar
	goto r
s:
	if D != 0 {
		aC = D
		aD = E
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(E - -64)))
	F = base.B2i32(as == 0)
	u = as
	goto t
u:
	if F != 0 {
		goto e
	}
	if k == u {
		goto e
	}
	goto v
w:
	U = 0
	bL = m.G1
	if bL == 2 {
		goto am
	}
	d = u
	au = U
an:
	bS = m.G1
	if bS == 2 {
		goto ao
	}
	f = U
ap:
	bZ = m.G1
	if bZ != 0 {
		goto aq
	}
	v = base.B2i32(d == 0)
ar:
	b0 = m.G1
	if b0 == 0 {
		goto as
	}
	x = v
	aw = U
at:
	b1 = m.G1
	if b1 == 0 {
		goto au
	}
	V = x
av:
	b2 = m.G1
	ay = 0
	if base.B2i32(b2 == ay)|base.B2i32(f == ay) != 0 {
		goto aw
	}
ax:
	W = V
i:
	b4 = m.G1
	if b4 == 0 {
		goto ay
	}
	G = W
az:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 1) != 0 {
		goto aA
	}
aB:
	b8 = m.G1
	if b8 == 0 {
		goto j
	}
	l = G
d:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 2) != 0 {
		goto aC
	}
aD:
	cb = m.G1
	if cb == 0 {
		goto aE
	}
	X = l
aF:
	cc = m.G1
	if cc == 0 {
		goto aG
	}
	H = d
aH:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 3) != 0 {
		goto aI
	}
aJ:
	cg = m.G1
	if cg == 0 {
		goto aK
	}
	Y = H
	Z = X
aL:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 4) != 0 {
		goto aM
	}
aN:
	cj = m.G1
	if cj == 0 {
		goto aO
	}
	aa = Y
aP:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
aR:
	cn = m.G1
	if cn == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = 1
	cx = m.G1
	if cx == aB {
		ac = k
		ad = F
		ae = u
		af = aB
		goto f
	}
	goto e
am:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	bR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d = bQ
	au = bR
	goto an
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = p
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = n
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = o
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	goto j
ao:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	f = bY
	goto ap
aq:
	v = au
	goto ar
as:
	if v != 0 {
		l = v
		goto d
	}
	if d&3 != 0 {
		l = v
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	av = w & 31
	if av == 27 {
		l = w
		goto d
	}
	if w&2048 != 0 {
		l = w
		goto d
	}
	x = w
	aw = base.B2i32(av != 5)
	goto at
au:
	if aw != 0 {
		W = x
		goto i
	}
	ax = base.B2i32(x&49152 == 0)
	if x&49152 == 0 {
		W = ax
		goto i
	}
	V = ax
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5257(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = d
		o = V
		p = 0
		goto b
	}
	goto ax
ay:
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if y == 0 {
		X = y
		goto aF
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if b5 < 0 {
		Y = d
		Z = y
		goto aL
	}
	G = y
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3150(m, G)
	a = m.M
	b = m.StepsLeft
	az = 1
	b7 = m.G1
	if b7 == az {
		n = d
		o = G
		p = az
		goto b
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2415(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = d
		o = l
		p = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cd = *(*int32)(unsafe.Add(a, _consts[35]))
	H = cd
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2311(m, H, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = H
		o = X
		p = 3
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn5654(m)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = Y
		o = Z
		p = 4
		goto b
	}
	goto aN
aO:
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	aa = ck
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2311(m, aa, 17839664, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = aa
		o = Z
		p = 5
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return k
z:
	cA = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = cA
	goto A
B:
	m.StepsLeft = b - 1
	Fn2311(m, ab, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ac = ab
		ad = aC
		ae = aD
		af = 2
		goto f
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, an, ao, ap, aq, ar, v, as, at, au, j, k, J, av, aw, ax int32
	var ay, az, aA, aB, w, aC, aD, x, y, e, aE, K, l, aF, L, n int32
	var aG, aH, aI, aJ, aK, z, aL, aM, aN, f, N, O, aO, aP, aQ, aR int32
	var aS, aT, aU, g, aV, aW, P, Q, c, R, h, aX, aY, aZ, S, a0 int32
	var a1, A, a2, o, a3, i, a4, a5, T, a6, p, a7, U, a8, q, a9 int32
	var ba, bb, B, bc, C, bd, be, bf, r, s, t, bg, bh, bi, bj, bk int32
	var bl, D, bm, bn, bo, V, bp, W, bq, X, br, u, bs, Y, bt, bu int32
	var bv, bw, bx, Z, by, bz, d, aa, bA, bB, bC, bD, bE, bF, bG, ab int32
	var bH, bI, E, bJ, bK, F, bL, ac, ad, bM, bN, ae, af, bO, bP, bQ int32
	var bR, bS, bT, bU, ag, bV, bW, bX, ah, ai, bY, aj, G, bZ, ak, b0 int32
	var al, am, b1, b2, b3, b4, b5, b6, H, b7, b8, b9 int32
	I = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	j = l0
	k = l1
	J = I
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	w = I
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	y = k
	e = J
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	l = y
n:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(w == L) != 0 {
		goto o
	}
	W = l
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	u = W
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	aj = u
t:
	G = aj
b:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(v)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = as
	k = au
	J = at
	goto h
c:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = am
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = e
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	m.StepsLeft = b
	return 0
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = aB
	goto j
k:
	aD = m.G0
	x = aD - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	y = k & -3
	e = x
	goto l
m:
	K = 0
	if y == K {
		G = K
		goto b
	}
	l = e + 12
	goto n
o:
	n = 0
	aG = m.G1
	if aG == 2 {
		goto v
	}
	f = l
	N = n
	O = n
w:
	aO = m.G1
	if aO == 2 {
		goto x
	}
	g = n
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	c = N
	R = n
	h = O
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
C:
	aZ = m.G1
	S = 0
	if base.B2i32(aZ == S)|base.B2i32(g == S) != 0 {
		goto D
	}
	A = c
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
G:
	o = A
H:
	a3 = m.G1
	if a3 != 0 {
		goto I
	}
	i = h + 12
J:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	p = o
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	q = p
N:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	B = q
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	C = B
T:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
V:
	bf = m.G1
	if bf == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		al = l
		am = 0
		goto c
	}
	W = V
	goto p
v:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f = aL
	N = aM
	O = aN
	goto w
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = t
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	V = 0
	goto d
x:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto y
z:
	aW = m.G0
	P = aW - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Q
	R = base.B2i32(Q == 0)
	h = P
	goto A
B:
	if R != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 == 5 {
		o = c
		goto H
	}
e:
	goto C
D:
	m.StepsLeft = b - 1
	a0 = Fn4071(m, c, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		r = f
		s = c
		t = 0
		goto a
	}
	A = a0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	goto G
I:
	i = f
	goto J
K:
	m.StepsLeft = b - 1
	a5 = Fn5298(m, o, i)
	a = m.M
	b = m.StepsLeft
	T = 1
	a6 = m.G1
	if a6 == T {
		r = i
		s = o
		t = T
		goto a
	}
	p = a5
	goto L
M:
	if p != 0 {
		B = p
		goto R
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a8 != 0 {
		C = U
		goto T
	}
	q = U
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, q, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		r = i
		s = q
		t = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = h + 16
	V = B
	goto d
U:
	m.StepsLeft = b - 1
	Fn2311(m, C, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = i
		s = C
		t = 3
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if br == 0 {
		G = 2
		goto b
	}
	u = X
	goto r
s:
	Y = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	d = u
	aa = Y
Y:
	bA = m.G1
	if bA == 2 {
		goto Z
	}
	ab = Y
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	E = aa
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	F = E
ae:
	bL = m.G1
	ac = 0
	if base.B2i32(bL == ac)|base.B2i32(ab == ac) != 0 {
		goto af
	}
	ae = d
ag:
	af = ae
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = 1
	bY = m.G1
	if bY == ai {
		al = u
		am = ai
		goto c
	}
	aj = ah
	goto t
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d = by
	aa = bz
	goto Y
aj:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = F
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	ah = 0
	goto f
Z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ab = bG
	goto aa
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	E = base.B2i32(bI&51200 == 2048)
	goto ac
ad:
	if E != 0 {
		af = d
		goto ah
	}
	m.StepsLeft = b - 1
	bK = Fn4032(m, d)
	a = m.M
	b = m.StepsLeft
	F = bK
	goto ae
af:
	ad = 1
	m.StepsLeft = b - 1
	bM = Fn5223(m, F, d, ad)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == ad {
		goto aj
	}
	ae = bM
	goto ag
ai:
	ah = af
	goto f
u:
	ak = 16
	b0 = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	*(*int32)(unsafe.Add(a, uint32(b0+20))) = G
	m.G0 = e + ak
	m.StepsLeft = b
	return j
}
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, ao, ap, aq, ar, u, as, at, au, j, J, v, av, aw, ax, ay int32
	var az, aA, aB, w, aC, aD, x, aE, y, e, z, aF, K, k, aG, L int32
	var l, aH, aI, aJ, aK, aL, A, aM, aN, aO, f, N, O, aP, aQ, aR int32
	var aS, aT, aU, aV, g, aW, aX, P, Q, c, R, h, aY, aZ, a0, S int32
	var a1, a2, B, a3, n, a4, i, a5, a6, T, a7, o, a8, U, a9, p int32
	var ba, bb, bc, C, bd, D, be, bf, bg, q, r, s, bh, bi, bj, bk int32
	var bl, bm, E, bn, bo, bp, V, bq, W, br, X, bs, t, bt, Y, bu int32
	var bv, bw, bx, by, Z, bz, bA, d, aa, bB, bC, bD, bE, bF, bG, bH int32
	var ab, bI, bJ, F, bK, bL, G, bM, ac, ad, bN, bO, ae, af, bP, bQ int32
	var bR, bS, bT, bU, bV, ag, bW, bX, bY, ah, ai, bZ, aj, H, b0, ak int32
	var b1, al, am, b2, b3, b4, b5, b6, b7, I, b8, b9, ca int32
	an = m.G1
	if an == 2 {
		goto g
	}
	j = l0
	J = l1
	v = l2
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	w = 0
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	y = j
	e = J
	z = v
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	k = y
n:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(w == L) != 0 {
		goto o
	}
	W = k
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	t = W
r:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	aj = t
t:
	H = aj
b:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	j = as
	J = at
	v = au
	goto h
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = am
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = al
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	m.StepsLeft = b
	return
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = aB
	goto j
k:
	aD = m.G0
	x = aD - 16
	m.G0 = x
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	y = j & -3
	e = x
	z = aE
	goto l
m:
	K = 0
	if y == K {
		H = K
		goto b
	}
	k = e + 12
	goto n
o:
	l = 0
	aH = m.G1
	if aH == 2 {
		goto w
	}
	f = k
	N = l
	O = l
x:
	aP = m.G1
	if aP == 2 {
		goto y
	}
	g = l
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	c = N
	R = l
	h = O
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
D:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(g == S) != 0 {
		goto E
	}
	B = c
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
H:
	n = B
I:
	a4 = m.G1
	if a4 != 0 {
		goto J
	}
	i = h + 12
K:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto L
	}
	o = n
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	p = o
O:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	C = p
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	D = C
U:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G1
	if bq == 1 {
		al = k
		am = 0
		goto c
	}
	W = V
	goto p
w:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f = aM
	N = aN
	O = aO
	goto x
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = s
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	V = 0
	goto d
y:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto z
A:
	aX = m.G0
	P = aX - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Q
	R = base.B2i32(Q == 0)
	h = P
	goto B
C:
	if R != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 == 5 {
		n = c
		goto I
	}
e:
	goto D
E:
	m.StepsLeft = b - 1
	a1 = Fn4071(m, c, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		q = f
		r = c
		s = 0
		goto a
	}
	B = a1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto H
J:
	i = f
	goto K
L:
	m.StepsLeft = b - 1
	a6 = Fn5298(m, n, i)
	a = m.M
	b = m.StepsLeft
	T = 1
	a7 = m.G1
	if a7 == T {
		q = i
		r = n
		s = T
		goto a
	}
	o = a6
	goto M
N:
	if o != 0 {
		C = o
		goto S
	}
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 != 0 {
		D = U
		goto U
	}
	p = U
	goto O
P:
	m.StepsLeft = b - 1
	Fn2311(m, p, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		q = i
		r = p
		s = 2
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = h + 16
	V = C
	goto d
V:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		q = i
		r = D
		s = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if bs == 0 {
		H = 2
		goto b
	}
	t = X
	goto r
s:
	Y = 0
	bu = m.G1
	if bu == 2 {
		goto Y
	}
	d = t
	aa = Y
Z:
	bB = m.G1
	if bB == 2 {
		goto aa
	}
	ab = Y
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	F = aa
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	G = F
af:
	bM = m.G1
	ac = 0
	if base.B2i32(bM == ac)|base.B2i32(ab == ac) != 0 {
		goto ag
	}
	ae = d
ah:
	af = ae
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = 1
	bZ = m.G1
	if bZ == ai {
		al = t
		am = ai
		goto c
	}
	aj = ah
	goto t
Y:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d = bz
	aa = bA
	goto Z
ak:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = G
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	ah = 0
	goto f
aa:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ab = bH
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.B2i32(bJ&51200 == 2048)
	goto ad
ae:
	if F != 0 {
		af = d
		goto ai
	}
	m.StepsLeft = b - 1
	bL = Fn4032(m, d)
	a = m.M
	b = m.StepsLeft
	G = bL
	goto af
ag:
	ad = 1
	m.StepsLeft = b - 1
	bN = Fn5223(m, G, d, ad)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ad {
		goto ak
	}
	ae = bN
	goto ah
aj:
	ah = af
	goto f
u:
	ak = 16
	b1 = *(*int32)(unsafe.Add(a, uint32(z+ak)))
	*(*int32)(unsafe.Add(a, uint32(b1+20))) = H
	m.G0 = e + ak
	goto v
}
func Fn3386(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, u, v, w, x, o, y, z, c, p, A, B, C, D, E int32
	var F, G, d, H, I, h, J, q, K, L, N, i, O, r, P, Q int32
	var R, j, S, T, U, V, k, W, X, Y, Z, l, aa, ab, e, f int32
	var g, ac, ad, ae, af, ag, ah, s, ai, aj, ak int32
	n = 0
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	p = n
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	d = n
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	h = p
h:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(d == q) != 0 {
		goto i
	}
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	i = h
l:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	j = i
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	k = j
t:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	Y = m.G1
	if Y == 0 {
		goto w
	}
	l = c
x:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = y
	p = z
	goto d
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	m.StepsLeft = b
	return
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	h = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn2691(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = N
	goto l
m:
	m.StepsLeft = b - 1
	Fn2691(m, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	P = m.G1
	if P == r {
		e = c
		f = i
		g = r
		goto a
	}
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn2691(m, j)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(c+20)))
	k = V
	goto t
u:
	m.StepsLeft = b - 1
	Fn2691(m, k)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c+36)))
	l = Z
	goto x
y:
	m.StepsLeft = b - 1
	Fn2691(m, l)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		e = l
		f = k
		g = 4
		goto a
	}
	goto b
	goto b
}
func Fn3397(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, d, e, B, C, D, E, F int32
	var G, H, f, I, k, J, K, c, L, g, l, N, n, o, O, P int32
	var Q, h, R, p, S, T, q, r, s, U, V, W, X, Y, Z, t int32
	var aa, ab, ac int32
	i = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	e = i
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	f = i
e:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(f == k) != 0 {
		goto f
	}
	c = e
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	h = d
i:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(f == 1) != 0 {
		goto j
	}
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = z
	e = A
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	f = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		q = d
		r = e
		s = 0
		goto a
	}
	c = J
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if g&32 != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[38]))
		h = Q
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return d
m:
	if g&2 != 0 {
		goto o
	}
	n = g
p:
	if n&4 != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 8589934592
	goto n
o:
	m.StepsLeft = b - 1
	Fn7301(m, l)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = N
	goto p
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if O != P {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7301(m, o-24)
	a = m.M
	b = m.StepsLeft
t:
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	goto t
j:
	m.StepsLeft = b - 1
	Fn2311(m, h, 16934299, 0)
	a = m.M
	b = m.StepsLeft
	p = 1
	S = m.G1
	if S == p {
		q = h
		r = c
		s = p
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, H, I, J, K, L, l, N, O, P, n, d, o, Q, R, S int32
	var T, U, V, W, e, X, Y, w, c, x, Z, aa, y, ab, ac, z int32
	var f, ad, g, ae, af, ag, ah, ai, h, aj, ak, al, am, i, p, A int32
	var B, an, ao, ap, aq, ar, as, at, C, au, av, aw, q, r, ax, D int32
	var ay, az, E, aA, aB, aC, aD, aE, aF, aG, j, aH, aI, aJ, F, G int32
	var aK, k, aL, aM, aN, aO, aP, s, t, aQ, aR, aS, aT, aU, aV, u int32
	var aW, aX, aY int32
	_ = aN
	v = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	n = l0
	d = l1
	o = v
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	e = v
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	Y = m.G0
	w = Y - 16
	m.G0 = w
	c = w
	x = base.B2i32(d&1 == 0)
h:
	Z = m.G1
	if x|Z != 0 {
		goto i
	}
	f = d >> 1
j:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
	k = f
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
n:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 2) != 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = N
	d = P
	o = O
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
	goto f
g:
	c = o
	x = o
	goto h
i:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(e == y) != 0 {
		goto r
	}
	z = d
s:
	f = z
	goto j
r:
	m.StepsLeft = b - 1
	ab = Fn3881(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		s = d
		t = 0
		goto a
	}
	z = ab
	goto s
k:
	g = 0
	ae = m.G1
	if ae == 2 {
		goto t
	}
	i = g
	p = f
	A = g
	B = g
u:
	an = m.G1
	if an == 2 {
		goto v
	}
	C = g
w:
	au = m.G1
	if au == 0 {
		goto x
	}
	q = A
	r = B
y:
	ax = m.G1
	D = 0
	if base.B2i32(ax == D)|base.B2i32(C == D) != 0 {
		goto z
	}
	E = i
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = 1
	aK = m.G1
	if aK == G {
		s = f
		t = G
		goto a
	}
	k = F
	goto l
t:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = aj
	p = ak
	A = am
	B = al
	goto u
C:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	F = 0
	goto b
v:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = at
	goto w
x:
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aw
	r = av
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn5236(m, q, i, p, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto C
	}
	E = ay
	goto A
B:
	F = E
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	goto n
o:
	m.StepsLeft = b - 1
	aN = Fn2457(m, 2295, c, 2296, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = k
		t = 2
		goto a
	}
	goto p
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn3409(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, d, e, D, E, F, G, H int32
	var I, J, f, K, k, L, N, c, O, l, g, n, o, P, p, q int32
	var Q, R, S, h, T, r, U, V, s, t, u, W, X, Y, Z, aa int32
	var ab, v, ac, ad, ae int32
	i = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	d = l0
	e = i
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	f = i
e:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(f == k) != 0 {
		goto f
	}
	c = e
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	h = d
i:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto j
	}
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = B
	e = C
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	f = J
	goto e
f:
	m.StepsLeft = b - 1
	L = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		s = d
		t = e
		u = 0
		goto a
	}
	c = L
	goto g
h:
	l = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g&32 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[38]))
		h = S
		goto i
	}
	n = g & -33
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
m:
	if g&2 != 0 {
		goto o
	}
	p = n
p:
	if p&4 != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 8589934592
	goto n
o:
	m.StepsLeft = b - 1
	Fn7301(m, o)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = P
	goto p
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	R = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if Q != R {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7301(m, q-24)
	a = m.M
	b = m.StepsLeft
t:
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	goto t
j:
	m.StepsLeft = b - 1
	Fn2311(m, h, 16934280, 0)
	a = m.M
	b = m.StepsLeft
	r = 1
	U = m.G1
	if U == r {
		s = h
		t = c
		u = r
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3546(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, P, Q, R, h, S, T, U, V, c, p, q, r, W int32
	var X, Y, Z, aa, ab, ac, n, ad, ae, s, af, t, u, e, i, f int32
	var ag, ah, v, o, ai, aj, ak, al, am, w, an, ao, x, y, ap, aq int32
	var ar, as, at, au, av, z, aw, ax, A, ay, B, j, g, az, aA, C int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, D, aK, aL, aM, E, aN, k int32
	var aO, aP, F, aQ, aR, G, aS, H, I, J, aT, aU, K, L, aV, aW int32
	var aX, aY, aZ, a0, l, a1, a2, a3 int32
	d = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	p = d
	q = d
	r = d
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	n = d
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = d
	e = p
	i = q
	f = r
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
j:
	ah = m.G1
	v = 0
	if base.B2i32(ah == v)|base.B2i32(n == v) != 0 {
		goto k
	}
	k = c
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	G = k
r:
	aS = m.G1
	if aS != 0 {
		goto s
	}
	H = 24
t:
	I = G
	J = H
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = S
	p = V
	q = T
	r = U
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = L
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = ac
	goto f
g:
	ae = m.G0
	s = ae - 16
	m.G0 = s
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(uint32(af)>>8) & 127
	u = t - 88
	e = t
	i = 28
	f = s
	goto h
i:
	switch u {
	case 0:
		I = c
		J = i
		goto u
	case 1:
		G = c
		goto r
	default:
	}
	goto j
k:
	o = 0
	ai = m.G1
	if ai == 2 {
		goto w
	}
	x = o
	y = o
x:
	ap = m.G1
	if ap == 2 {
		goto y
	}
	z = o
z:
	aw = m.G1
	if aw == 0 {
		goto A
	}
	j = x
	g = y
B:
	az = m.G1
	if az == 0 {
		goto C
	}
D:
	aA = m.G1
	C = 0
	if base.B2i32(aA == C)|base.B2i32(z == C) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
	}
H:
	aD = m.G1
	if aD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		K = c
		L = 0
		goto a
	}
	k = E
	goto l
w:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ao
	y = an
	goto x
J:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	E = 0
	goto b
y:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	z = av
	goto z
A:
	ax = m.G0
	A = ax - 16
	m.G0 = A
	if uint32(e) <= 111 {
		goto K
	}
	B = 0
L:
	j = B
	g = A
	goto B
K:
	ay = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[40])))
	B = ay
	goto L
C:
	if j != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto D
E:
	m.StepsLeft = b - 1
	Fn2330(m, 16874491, g)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto J
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = g + 16
	E = j
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto n
o:
	m.StepsLeft = b - 1
	Fn2330(m, 16806380, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	aQ = m.G1
	if aQ == F {
		K = k
		L = F
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = i
	goto t
v:
	aU = *(*int32)(unsafe.Add(a, uint32(I+J)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aU
}
func Fn3566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Z, aa, ab, ac, ad, i, ae, af, ag, ah, g, c, d, B, ai int32
	var aj, ak, al, am, an, ao, t, ap, j, aq, ar, k, as, C, D, at int32
	var au, av, aw, ax, l, ay, az, aA, aB, h, e, f, E, aC, aD, aE int32
	var aF, aG, aH, aI, u, aJ, n, aK, aL, o, aM, F, aN, aO, v, aP int32
	var aQ, w, p, aR, G, aS, H, aT, I, aU, J, aV, K, L, aW, N int32
	var O, P, aX, aY, aZ, a0, a1, a2, q, a3, a4, a5, x, a6, y, a7 int32
	var a8, z, r, a9, Q, ba, R, bb, S, bc, T, bd, U, V, be, W int32
	var X, Y, bf, bg, bh, bi, bj, bk, s, bl, bm, bn int32
	A = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	g = l0
	c = l1
	d = l2
	B = A
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = A
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	j = base.B2i32(d == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	k = j
k:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(t == C) != 0 {
		goto l
	}
	y = k
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	z = d
	r = y
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	S = g
q:
	bc = m.G1
	if S|bc == 0 {
		V = r
		goto r
	}
	T = r
s:
	bd = m.G1
	if bd != 0 {
		goto t
	}
	U = 1
u:
	V = U
r:
	be = m.G1
	if be == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = ae
	c = ah
	d = af
	B = ag
	goto e
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	t = ao
	goto g
h:
	j = B
	goto i
j:
	if j != 0 {
		T = j
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+32)))
	k = ar
	goto k
l:
	D = 0
	at = m.G1
	if at == 2 {
		goto w
	}
	h = g
	e = c
	f = k
	E = D
x:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	u = D
z:
	aJ = m.G1
	if aJ != 0 {
		goto A
	}
	n = base.B2i32(f == 0)
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	o = n
D:
	aM = m.G1
	F = 0
	if base.B2i32(aM == F)|base.B2i32(u == F) != 0 {
		goto E
	}
	v = o
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	w = f
	p = v
H:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	I = h
J:
	aU = m.G1
	if I|aU == 0 {
		L = p
		goto K
	}
	J = p
L:
	aV = m.G1
	if aV != 0 {
		goto M
	}
	K = 1
N:
	L = K
K:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a6 = m.G1
	if a6 == 1 {
		W = d
		X = k
		Y = 0
		goto b
	}
	y = x
	goto m
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = ay
	e = aB
	f = az
	E = aA
	goto x
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	x = 0
	goto a
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto z
A:
	n = E
	goto B
C:
	if n != 0 {
		J = n
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	o = aL
	goto D
E:
	m.StepsLeft = b - 1
	aN = Fn3566(m, h, e, o)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		N = f
		O = o
		P = 0
		goto c
	}
	v = aN
	goto F
G:
	if v != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
		w = aQ
		p = 0
		goto H
	}
	x = 0
	goto a
I:
	G = 0
	m.StepsLeft = b - 1
	aS = Fn3588(m, h, e, e, e, w, G, G)
	a = m.M
	b = m.StepsLeft
	H = 1
	aT = m.G1
	if aT == H {
		N = w
		O = p
		P = H
		goto c
	}
	I = aS
	goto J
M:
	K = J
	goto N
O:
	x = L
	goto a
n:
	if y != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(d+24)))
		z = a8
		r = 0
		goto o
	}
	m.StepsLeft = b
	return 0
p:
	Q = 0
	m.StepsLeft = b - 1
	ba = Fn3588(m, g, c, c, c, z, Q, Q)
	a = m.M
	b = m.StepsLeft
	R = 1
	bb = m.G1
	if bb == R {
		W = z
		X = r
		Y = R
		goto b
	}
	S = ba
	goto q
t:
	U = T
	goto u
v:
	m.StepsLeft = b
	return V
}
func Fn3741(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, P, Q, R, S, T, f, U, V, W, X, g, l, y, n, Y int32
	var Z, aa, ab, ac, ad, ae, h, af, ag, d, ah, z, A, ai, aj, o int32
	var ak, B, al, e, i, am, C, an, p, ao, ap, aq, ar, as, D, at int32
	var au, q, r, av, aw, ax, ay, az, aA, aB, s, aC, E, aD, aE, c int32
	var aF, F, aG, aH, aI, G, aJ, H, aK, I, J, K, aL, aM, aN, aO int32
	var aP, aQ, L, aR, aS, aT, N, O, aU, t, aV, u, aW, aX, aY, v int32
	var w, x, aZ, a0, a1, a2, a3, a4, j, a5, a6, a7 int32
	_ = aX
	k = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
	l = l1
	y = k
	n = k
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	h = k
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	d = y
j:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(h == z) != 0 {
		goto k
	}
	o = n
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	e = d
	i = o
n:
	am = m.G1
	if e != 0 {
		goto o
	}
	C = 1
p:
	if C != 0 {
		goto q
	}
	u = e
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = U
	l = X
	y = V
	n = W
	goto f
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	m.StepsLeft = b
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	d = ag
	goto j
k:
	A = 0
	m.StepsLeft = b - 1
	ai = Fn3720(m, d, g, A)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = d
		w = n
		x = A
		goto b
	}
	o = ai
	goto l
m:
	if o != 0 {
		goto a
	}
	B = d + 248
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	e = al
	i = B
	goto n
o:
	C = am
	goto p
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	t = e
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
w:
	u = t
	goto r
t:
	p = 0
	ao = m.G1
	if ao == 2 {
		goto x
	}
	q = p
	r = p
y:
	av = m.G1
	if av == 2 {
		goto z
	}
	s = p
A:
	aC = m.G1
	E = 0
	if base.B2i32(aC == E)|base.B2i32(s == E) != 0 {
		goto B
	}
	c = q
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
E:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	H = r
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = 1
	aU = m.G1
	if aU == O {
		v = e
		w = i
		x = O
		goto b
	}
	t = N
	goto u
x:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q = at
	r = au
	goto y
d:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	N = 0
	goto c
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = aB
	goto A
B:
	m.StepsLeft = b - 1
	aD = Fn2731(m, 32)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		J = q
		K = 0
		goto d
	}
	c = aD
	goto C
D:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(F)
	aG = 770
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17935624
	goto E
F:
	m.StepsLeft = b - 1
	aI = Fn2731(m, 48)
	a = m.M
	b = m.StepsLeft
	G = 1
	aJ = m.G1
	if aJ == G {
		J = c
		K = G
		goto d
	}
	H = aI
	goto G
H:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	N = c
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	goto w
s:
	m.StepsLeft = b - 1
	aX = Fn5194(m, u, g, 2450, l)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		v = u
		w = i
		x = 2
		goto b
	}
	goto a
	goto a
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aK, aL, aM, aN, aO, q, aP, aQ, aR, aS, G, r, f, ag, aT int32
	var aU, aV, aW, aX, aY, aZ, s, a0, a1, H, g, a2, ah, I, a3, a4 int32
	var a5, a6, a7, J, a8, a9, ba, c, ai, aj, bb, bc, bd, be, bf, bg int32
	var bh, j, bi, bj, ak, K, k, bk, bl, al, am, an, t, bm, ao, bn int32
	var bo, L, bp, h, ap, bq, aq, br, e, l, bs, bt, ar, bu, u, bv int32
	var N, v, bw, bx, by, as, O, at, bz, P, au, bA, bB, Q, bC, bD int32
	var bE, w, x, y, bF, bG, bH, bI, bJ, bK, R, bL, bM, bN, av, bO int32
	var z, bP, S, bQ, bR, bS, bT, bU, T, bV, bW, bX, d, aw, ax, bY int32
	var bZ, b0, b1, b2, b3, b4, n, b5, b6, ay, U, i, b7, az, b8, b9 int32
	var A, ca, aA, V, cb, aB, cc, cd, o, ce, p, cf, aC, cg, aD, ch int32
	var W, ci, B, cj, ck, cl, aE, cm, cn, aF, X, Y, co, cp, cq, aG int32
	var cr, C, D, E, cs, ct, cu, cv, cw, cx, Z, cy, cz, cA, aH, aI int32
	var cB, aa, cC, aJ, cD, ab, cE, cF, cG, ac, ad, ae, cH, cI, cJ, cK int32
	var cL, cM, F, cN, cO, cP int32
	af = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	G = l0
	r = l1
	f = l2
	ag = af
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	s = af
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	g = ag
m:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(s == ah) != 0 {
		goto n
	}
	z = r
o:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	aa = f
q:
	cC = m.G1
	if cC == 0 {
		goto r
	}
	ab = aa
s:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(s == 2) != 0 {
		goto t
	}
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	G = aP
	r = aS
	f = aQ
	ag = aR
	goto i
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ae
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto k
l:
	a1 = m.G0
	H = a1 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f
	g = H
	goto m
n:
	I = 0
	a3 = m.G1
	if a3 == 2 {
		goto w
	}
	c = r
	ai = I
	aj = I
x:
	bb = m.G1
	if bb == 2 {
		goto y
	}
	j = I
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	K = ai
	k = aj
B:
	bk = m.G1
	if bk|K == 0 {
		goto C
	}
	t = K
D:
	bm = m.G1
	ao = 0
	if base.B2i32(bm == ao)|base.B2i32(j == ao) != 0 {
		goto E
	}
	L = c
F:
	bp = m.G1
	if bp == 0 {
		O = L
		at = t
		goto G
	}
	h = L
	ap = t
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	e = h
	l = ap
d:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
	u = l
K:
	bv = m.G1
	if base.B2i32(bv == 0)&base.B2i32(u == 2) != 0 {
		P = e
		au = u
		goto L
	}
	N = e
	v = u
M:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	as = N
O:
	O = as
	at = v
G:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	P = O
	au = at
L:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	Q = P
R:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bO = m.G1
	if bO == 1 {
		ac = r
		ad = f
		ae = 0
		goto c
	}
	z = av
	goto o
w:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = a8
	ai = ba
	aj = a9
	goto x
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = y
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	av = 0
	goto e
y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	j = bh
	goto z
A:
	bj = m.G0
	ak = bj - 16
	m.G0 = ak
	K = base.B2i32(c&255 == 14)
	k = ak
	goto B
C:
	bl = base.B2i32(c == 0)
	if c == 0 {
		e = c
		l = bl
		goto d
	}
	al = c & 3
	if al != 0 {
		e = c
		l = al
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(am&31 != 20)
	if am&31 != 20 {
		h = c
		ap = an
		goto H
	}
	t = an
	goto D
E:
	m.StepsLeft = b - 1
	bn = Fn5575(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		w = c
		x = t
		y = 0
		goto a
	}
	L = bn
	goto F
I:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	br = base.B2i32(aq&31 != 5)
	if aq&31 != 5 {
		e = h
		l = br
		goto d
	}
	N = h
	v = h
	goto M
J:
	m.StepsLeft = b - 1
	bt = Fn4073(m, e, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bu = m.G1
	if bu == ar {
		w = e
		x = l
		y = ar
		goto a
	}
	u = bt
	goto K
N:
	m.StepsLeft = b - 1
	bx = Fn5584(m, v)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		w = N
		x = v
		y = 2
		goto a
	}
	as = bx
	goto O
P:
	m.G0 = k + 16
	av = O
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bB
	goto R
S:
	m.StepsLeft = b - 1
	Fn2311(m, Q, 16838773, k)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		w = Q
		x = au
		y = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	S = 0
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	d = f
	aw = S
	ax = S
W:
	bY = m.G1
	if bY == 2 {
		goto X
	}
	n = S
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	U = aw
	i = ax
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	A = U
ac:
	ca = m.G1
	if A != 0 {
		goto ad
	}
	aA = 1
ae:
	if aA != 0 {
		goto af
	}
	p = A
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto ah
	}
	W = d
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	B = W
ak:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(n == 2) != 0 {
		goto al
	}
	aE = B
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	aF = aE
ao:
	X = aF
	Y = p
ap:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 3) != 0 {
		goto aq
	}
	aG = Y
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	cB = m.G1
	if cB == aI {
		ac = z
		ad = f
		ae = aI
		goto c
	}
	aa = aH
	goto q
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = bV
	aw = bX
	ax = bW
	goto W
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = E
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = i
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 12
	aH = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	n = b4
	goto Y
Z:
	b6 = m.G0
	ay = b6 - 16
	m.G0 = ay
	U = base.B2i32(d == 0)
	i = ay
	goto aa
ab:
	if U != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = base.B2i32(az&31 == 5)
	if az&31 == 5 {
		X = d
		Y = b8
		goto ap
	}
g:
	b9 = *(*int32)(unsafe.Add(a, _consts[41]))
	A = b9
	goto ac
ad:
	aA = ca
	goto ae
af:
	V = A
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	aB = 0
	if base.B2i32(cb == aB)|base.B2i32(n == aB) != 0 {
		goto au
	}
	o = V
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
ax:
	p = o
	goto ag
au:
	m.StepsLeft = b - 1
	cc = Fn5582(m, 16835736, 7)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		C = d
		D = V
		E = 0
		goto b
	}
	o = cc
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[41])) = o
	if o == 0 {
		V = o
		goto at
	}
	goto ax
ah:
	aC = 0
	m.StepsLeft = b - 1
	cg = Fn6288(m, d, p, aC, aC, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	ch = m.G1
	if ch == aD {
		C = d
		D = p
		E = aD
		goto b
	}
	W = cg
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	B = i + 12
	goto ak
al:
	m.StepsLeft = b - 1
	ck = Fn5289(m, B)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		C = B
		D = p
		E = 2
		goto b
	}
	aE = ck
	goto am
an:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = cn
	goto ao
aq:
	m.StepsLeft = b - 1
	cp = Fn2500(m, X)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		C = X
		D = Y
		E = 3
		goto b
	}
	aG = cp
	goto ar
as:
	m.G0 = i + 16
	aH = aG
	goto f
r:
	aJ = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aa
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = cD
	goto s
t:
	m.StepsLeft = b - 1
	Fn6073(m, G, z, ab)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ac = z
		ad = ab
		ae = 2
		goto c
	}
	goto u
v:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn3780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, K, L, N, O, P, g, Q, R, S, T, e, h, d, t, U int32
	var V, W, X, Y, Z, aa, f, ab, B, ac, ad, ae, c, af, ag, C int32
	var ah, D, ai, E, i, j, aj, ak, al, u, am, an, ao, ap, aq, k int32
	var ar, as, at, au, v, w, F, G, av, aw, ax, ay, az, aA, aB, H int32
	var aC, aD, l, aE, x, y, z, aF, I, J, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, n, aP, aQ, aR, aS, aT, aU, aV, o, p, q, r, aW int32
	var aX, aY, aZ, a0, a1, s, a2, a3, a4 int32
	_, _ = aG, aU
	A = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	e = l0
	h = l1
	d = l2
	t = A
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	f = A
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(f == B) != 0 {
		goto h
	}
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	c = t
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	D = e
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	i = D
	j = d
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 3) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = Q
	h = T
	d = R
	t = S
	goto e
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = r
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
	goto g
h:
	m.StepsLeft = b - 1
	Fn3774(m, h, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		o = e
		p = d
		q = t
		r = 0
		goto b
	}
	goto i
j:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ae
	goto k
l:
	m.StepsLeft = b - 1
	ag = Fn5258(m, c, e, h)
	a = m.M
	b = m.StepsLeft
	C = 1
	ah = m.G1
	if ah == C {
		o = e
		p = d
		q = c
		r = C
		goto b
	}
	D = ag
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = base.B2i32(E == 0)
	j = E
	goto o
p:
	if i != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ak < 1024 {
		goto a
	}
	goto q
r:
	u = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	v = j
	w = c
	F = u
	G = u
v:
	av = m.G1
	if av == 2 {
		goto w
	}
	H = u
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	x = w
	y = F
	z = G
z:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(H == I) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		o = i
		p = j
		q = c
		r = 2
		goto b
	}
	goto s
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = ar
	w = as
	F = au
	G = at
	goto v
D:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	goto c
w:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = aB
	goto x
y:
	aD = m.G0
	l = aD - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	aE = *(*int32)(unsafe.Add(a, _consts[37]))
	x = aE
	y = l + 12
	z = l
	goto z
A:
	J = 1
	m.StepsLeft = b - 1
	aG = Fn6250(m, v, x, J, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == J {
		goto D
	}
	goto B
C:
	m.G0 = z + 16
	goto c
t:
	m.StepsLeft = b - 1
	aU = Fn5218(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		o = i
		p = j
		q = c
		r = 3
		goto b
	}
	goto a
	goto a
}
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, E, F, G, q, H, I, e, c, J, K, L, N, O int32
	var P, Q, g, R, r, S, h, T, s, f, t, U, V, u, W, X int32
	var v, d, Y, w, Z, aa, x, ab, y, j, i, ac, k, z, ad, A int32
	var ae, af, l, n, o, ag, ah, ai, aj, ak, al, B, am, an, ao int32
	p = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	c = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	g = p
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	r = base.B2i32(2 <= uint32(e))
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	h = e
j:
	T = m.G1
	if T != 0 {
		goto k
	}
	if h != 0 {
		j = h
		i = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	t = base.B2i32(s&1 == 0)
l:
	U = m.G1
	if t|U == 0 {
		goto m
	}
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(g == u) != 0 {
		goto n
	}
	v = f
o:
	d = v
p:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)&base.B2i32(w <= d) != 0 {
		j = d
		i = c
		goto b
	}
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	y = c
r:
	j = d
	i = y
b:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	k = j
	z = i
t:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = H
	c = I
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto f
g:
	r = p
	goto h
i:
	if r != 0 {
		k = e
		z = c
		goto t
	}
	h = base.B2i32(e == 0)
	goto j
k:
	f = h
	t = l1
	goto l
m:
	d = f >> 1
	goto p
n:
	m.StepsLeft = b - 1
	W = Fn3881(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		l = f
		n = c
		o = 0
		goto a
	}
	v = W
	goto o
q:
	m.StepsLeft = b - 1
	aa = Fn3888(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = 1
	ab = m.G1
	if ab == x {
		l = d
		n = c
		o = x
		goto a
	}
	y = aa
	goto r
s:
	m.StepsLeft = b
	return i
u:
	A = 1
	m.StepsLeft = b - 1
	Fn6149(m, k, 0, A)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == A {
		l = k
		n = z
		o = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, E, F, G, q, H, I, e, c, J, K, L, N, O int32
	var P, Q, g, R, r, S, h, T, s, f, t, U, V, u, W, X int32
	var v, d, Y, w, Z, aa, x, ab, y, j, i, ac, k, z, ad, A int32
	var ae, af, l, n, o, ag, ah, ai, aj, ak, al, B, am, an, ao int32
	p = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	c = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	g = p
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	r = base.B2i32(2 <= uint32(e))
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	h = e
j:
	T = m.G1
	if T != 0 {
		goto k
	}
	if h != 0 {
		j = h
		i = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	t = base.B2i32(s&1 == 0)
l:
	U = m.G1
	if t|U == 0 {
		goto m
	}
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(g == u) != 0 {
		goto n
	}
	v = f
o:
	d = v
p:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)&base.B2i32(w <= d) != 0 {
		j = d
		i = c
		goto b
	}
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	y = c
r:
	j = d
	i = y
b:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	k = j
	z = i
t:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = H
	c = I
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto f
g:
	r = p
	goto h
i:
	if r != 0 {
		k = e
		z = c
		goto t
	}
	h = base.B2i32(e == 0)
	goto j
k:
	f = h
	t = l1
	goto l
m:
	d = f >> 1
	goto p
n:
	m.StepsLeft = b - 1
	W = Fn3881(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		l = f
		n = c
		o = 0
		goto a
	}
	v = W
	goto o
q:
	m.StepsLeft = b - 1
	aa = Fn3895(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = 1
	ab = m.G1
	if ab == x {
		l = d
		n = c
		o = x
		goto a
	}
	y = aa
	goto r
s:
	m.StepsLeft = b
	return i
u:
	A = 1
	m.StepsLeft = b - 1
	Fn6149(m, k, 0, A)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == A {
		l = k
		n = z
		o = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, g, Q, R, S, T, s, c, t, n, U int32
	var V, W, X, Y, Z, aa, h, ab, u, v, o, d, ac, w, ad, ae int32
	var af, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, aq, ar, x, as int32
	var at, y, au, av, aw, ax, ay, az, z, aA, aB, aC, aD, aE, A, aF int32
	var e, aG, aH, B, C, aI, aJ, aK, aL, aM, aN, aO, aP, j, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, D, aY, aZ, E, a0, a1, a2, a3, a4, a5 int32
	var F, a6, a7, a8, a9, ba, G, H, bb, f, bc, bd, I, be, bf, J int32
	var p, bg, q, r, bh, bi, bj, bk, bl, bm, k, bn, bo, bp int32
	l = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	s = l0
	c = l1
	t = l
	n = l
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	h = l
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	o = s
	d = t
j:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(h == w) != 0 {
		goto k
	}
	e = o
l:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto m
	}
	B = base.B2i32(e != 2)
n:
	if B != 0 {
		goto o
	}
	C = 1
p:
	if C == 0 {
		p = e
		goto b
	}
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	f = e
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	J = f
v:
	p = J
b:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = Q
	c = T
	t = R
	n = S
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	m.StepsLeft = b
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto h
i:
	u = m.G0
	v = u - 16
	m.G0 = v
	o = u
	d = v
	goto j
k:
	ad = m.G1
	if ad == 2 {
		goto x
	}
	i = c
y:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto z
	}
	x = 0
A:
	if base.B2i32(ak == 0)|base.B2i32(x == 0) != 0 {
		goto B
	}
	y = i
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G1
	if aF == 1 {
		q = o
		r = 0
		goto a
	}
	e = A
	goto l
x:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	i = aj
	goto y
E:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + z
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + z
	A = 0
	goto c
z:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto A
B:
	m.StepsLeft = b - 1
	as = Fn4073(m, i, 7, 16780132, 3249)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto E
	}
	y = as
	goto C
D:
	A = y
	goto c
m:
	B = n
	goto n
o:
	C = aG
	goto p
q:
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	j = c
G:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto H
	}
	D = 0
I:
	if base.B2i32(aQ == 0)|base.B2i32(D == 0) != 0 {
		goto J
	}
	E = j
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = 1
	bb = m.G1
	if bb == H {
		q = e
		r = H
		goto a
	}
	f = G
	goto r
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	j = aP
	goto G
M:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + F
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + F
	G = 0
	goto d
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	D = aX
	goto I
J:
	m.StepsLeft = b - 1
	aY = Fn4073(m, j, 7, 16780132, 3345)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto M
	}
	E = aY
	goto K
L:
	G = E
	goto d
s:
	if f != 2 {
		p = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto t
u:
	I = 1
	m.StepsLeft = b - 1
	be = Fn1388(m, I, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == I {
		q = f
		r = 2
		goto a
	}
	J = be
	goto v
w:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
	l = k
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = k
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	i = y
	j = z
	e = A
	l = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, uint32(g+172)))
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, h, 88, 32)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22528
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, s, t, u, v, w, d, x, y, z, A, B, g, j, e, l int32
	var k, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	i = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	j = l1
	e = l2
	l = i
	k = i
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = i
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	j = y
	e = A
	l = B
	k = z
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, uint32(g+172)))
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, h, 38, 32)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 9728
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn4219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
	l = k
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = k
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	i = y
	j = z
	e = A
	l = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, uint32(g+172)))
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, h, 75, 32)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 19200
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn4226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
	l = k
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = k
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	i = y
	j = z
	e = A
	l = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, uint32(g+172)))
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, h, 90, 32)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23040
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
	l = k
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = k
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	i = y
	j = z
	e = A
	l = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, uint32(g+172)))
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, h, 91, 32)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23296
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn4241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, s, t, u, v, w, e, x, y, z, A, f, i, d, k, B int32
	var C, D, E, F, G, H, l, I, J, g, K, n, o, L, N, b int32
	var O, p, q, P, Q, R, S, T, U, V, W, h, X, Y, Z int32
	var r, aa, ab int64
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	i = l1
	d = l2
	k = j
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = j
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	g = k
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = x
	i = y
	d = z
	k = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(f+172)))
	g = J
	goto f
g:
	o = 1
	m.StepsLeft = c - 1
	L = Fn3848(m, g, o, 36)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == o {
		goto j
	}
	b = L
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	aa = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = f + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn4246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, d, w, x, y, z, e, h, i, k, A int32
	var B, C, D, E, F, G, l, H, I, f, J, n, K, L, b, N int32
	var O, o, p, P, Q, R, S, T, U, g, V, W, X int32
	var q, Y, Z int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	h = l1
	i = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	f = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = f
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = w
	h = x
	i = y
	k = z
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(e+172)))
	f = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn3848(m, f, 72, 36)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18432
	Y = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 32767
	o = e + 176
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	m.StepsLeft = c
	return b
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, e, w, x, y, z, f, i, d, k, A int32
	var B, C, D, E, F, G, l, H, I, g, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, h, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	i = l1
	d = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	g = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = w
	i = x
	d = y
	k = z
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(f+172)))
	g = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn3848(m, g, 73, 32)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18688
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	o = f + 176
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	m.StepsLeft = c
	return b
}
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, e, w, x, y, z, f, i, d, k, A int32
	var B, C, D, E, F, G, l, H, I, g, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, h, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	i = l1
	d = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	g = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = w
	i = x
	d = y
	k = z
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(f+172)))
	g = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn3848(m, g, 45, 32)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11520
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	o = f + 176
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	m.StepsLeft = c
	return b
}
func Fn4279(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ah, ai, aj, ak, al, k, am, an, ao, ap, h, g, H, I, aq int32
	var ar, as, at, au, av, aw, v, ax, ay, J, i, l, az, K, n, w int32
	var aA, L, f, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, b, j, x, o, y, N, O, P, z, aP, aQ, aR, aS, aT int32
	var aU, aV, A, aW, aX, Q, aY, aZ, a0, R, S, a1, a2, p, q, B int32
	var C, a3, T, a4, a5, U, a6, V, a7, W, a8, a9, ba, r, D, E int32
	var F, bb, bc, X, bd, Y, be, Z, aa, ab, ac, ad, bf, bg, bh, bi int32
	var bj, bk, e, bl, bm, bn, bo, s, bp, bq, br, G, bs, ae, bt, bu int32
	var af, ag, bv, bw, bx, by, bz, bA, t, bB, bC, bD int32
	u = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	h = l0
	g = l1
	H = u
	I = u
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	v = u
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	i = H
	l = I
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	w = l
l:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(v == L) != 0 {
		goto m
	}
n:
	s = w
a:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	G = s
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = am
	g = an
	H = ap
	I = ao
	goto f
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	m.StepsLeft = c
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	v = aw
	goto h
i:
	ay = m.G0
	J = ay - 16
	m.G0 = J
	i = J
	l = base.B2i32(uint32(g) < 3728)
	goto j
k:
	if l != 0 {
		s = l
		goto a
	}
	K = g & 14
	if K != 0 {
		s = K
		goto a
	}
	n = int32(uint32(g)>>4) - 232
	if 9 < uint32(n) {
		s = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	w = n
	goto l
m:
	f = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	b = h
	j = f
	x = 16813497
	o = i
	y = f
	N = f
	O = f
	P = f
	z = f
v:
	aP = m.G1
	if aP == 2 {
		goto w
	}
	A = f
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	p = j
	q = N
	B = O
	C = P
z:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(A == T) != 0 {
		goto A
	}
	U = p
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	r = b
	D = U
	E = y
	F = z
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	Y = r
F:
	be = m.G1
	if be == 0 {
		goto G
	}
c:
	bo = m.G1
	if bo == 1 {
		af = w
		ag = 0
		goto b
	}
	goto n
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aG
	j = aO
	x = aH
	o = aI
	y = aJ
	N = aK
	O = aL
	P = aM
	z = aN
	goto v
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 36
	goto c
w:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	A = aV
	goto x
y:
	aX = m.G0
	Q = aX - 16
	m.G0 = Q
	if j != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	R = aZ - a0
	S = b + 116
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	p = a2
	q = Q
	B = R
	C = a1
	goto z
H:
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	R = aY
	S = j + 8
	goto I
A:
	m.StepsLeft = c - 1
	a4 = Fn3124(m, p)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		Z = b
		aa = p
		ab = y
		ac = z
		ad = 0
		goto d
	}
	U = a4
	goto B
C:
	V = b + 208
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a7 | 512
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	W = b + 212
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+124)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+128)))
	r = ba
	D = W
	E = a8
	F = a9
	goto D
E:
	m.StepsLeft = c - 1
	bc = Fn2310(m, E, F, C, B, r, x, o)
	a = m.M
	c = m.StepsLeft
	X = 1
	bd = m.G1
	if bd == X {
		Z = r
		aa = D
		ab = E
		ac = F
		ad = X
		goto d
	}
	Y = bc
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	m.G0 = q + 16
	goto c
o:
	bq = *(*int32)(unsafe.Add(a, uint32(h+100)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	G = br
	goto p
q:
	m.StepsLeft = c - 1
	Fn4282(m, h, 15025, 16800307, G, g)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bt = m.G1
	if bt == ae {
		af = G
		ag = ae
		goto b
	}
	goto r
s:
	m.G0 = i + 16
	goto t
}
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, e, w, x, y, z, f, g, d, k, A int32
	var B, C, D, E, F, G, l, H, I, h, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, i, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	g = l1
	d = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	h = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = h
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = w
	g = x
	d = y
	k = z
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	if g != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(f+172)))
		h = I
		goto f
	}
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	K = Fn3848(m, h, 74, 32)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18944
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	o = f + 176
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	m.StepsLeft = c
	return b
}
func Fn4354(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, z, A, p, B, C, c, q, D, E, F, G, H int32
	var I, J, d, K, L, e, r, N, O, s, P, Q, f, R, t, S int32
	var T, l, u, g, U, V, n, W, o, X, Y, h, i, j, Z, aa int32
	var ab, ac, ad, ae, v, af, ag, ah int32
	k = 0
	w = m.G1
	if w == 2 {
		goto d
	}
	c = l0
	q = k
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	d = k
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	e = q
	r = k
i:
	N = m.G1
	if N == 0 {
		goto j
	}
k:
	O = m.G1
	s = 0
	if base.B2i32(O == s)|base.B2i32(d == s) != 0 {
		goto l
	}
m:
	Q = m.G1
	if Q != 0 {
		goto n
	}
	f = c + 8
o:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	T = m.G1
	if T == 0 {
		goto r
	}
	u = f
s:
	g = u
t:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
v:
	n = g
b:
	W = m.G1
	if W != 0 {
		goto w
	}
	o = c + 16
x:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
c:
	m.StepsLeft = b
	return
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = B
	q = C
	goto e
a:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 8
	m.StepsLeft = b
	return
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	d = J
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = c
	r = L
	goto i
j:
	switch r {
	case 0, 1:
	case 2, 3:
		g = e
		goto t
	default:
		n = e
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn2690(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		h = c
		i = e
		j = 0
		goto a
	}
	goto m
n:
	f = e
	goto o
p:
	m.StepsLeft = b - 1
	Fn2690(m, f)
	a = m.M
	b = m.StepsLeft
	t = 1
	S = m.G1
	if S == t {
		h = c
		i = f
		j = t
		goto a
	}
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l == 0 {
		n = l
		goto b
	}
	u = l + 4
	goto s
u:
	m.StepsLeft = b - 1
	Fn2690(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		h = c
		i = g
		j = 2
		goto a
	}
	goto v
w:
	o = c
	goto x
y:
	m.StepsLeft = b - 1
	Fn2690(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		h = o
		i = n
		j = 3
		goto a
	}
	goto c
	goto c
}
func Fn4363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, E, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, j, w int32
	var x, F, k, G, ai, aj, ak, al, am, an, ao, H, ap, aq, y, ar int32
	var I, as, z, A, l, h, at, J, n, au, av, aw, ax, ay, c, az int32
	var aA, aB, aC, aD, aE, aF, i, f, o, p, q, r, K, aG, aH, aI int32
	var aJ, aK, aL, aM, B, aN, aO, s, L, aP, aQ, aR, N, aS, t, O int32
	var P, aT, Q, R, aU, aV, C, aW, u, aX, aY, S, aZ, T, a0, U int32
	var V, a1, a2, a3, a4, a5, a6, d, a7, a8, a9, D, ba, W, bb, bc int32
	var bd, be, bf, bg, bh, g, bi, bj, bk int32
	v = 0
	E = 2
	X = m.G1
	if X == E {
		goto d
	}
	j = l0
	w = l1
	x = l2
	F = v
	k = E
	G = v
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	H = v
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	z = j
	A = F
	l = k
	h = G
i:
	at = m.G1
	J = 0
	if base.B2i32(at == J)|base.B2i32(H == J) != 0 {
		goto j
	}
	W = l
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = ac
	w = ad
	x = ae
	F = ah
	k = af
	G = ag
	goto e
m:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto g
h:
	aq = m.G0
	y = aq - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	if k != 2 {
		goto n
	}
	I = 0
o:
	as = *(*int32)(unsafe.Add(a, uint32(j+16)))
	z = as
	A = ar
	l = I
	h = y
	goto i
n:
	I = k
	goto o
j:
	n = 0
	au = m.G1
	if au == 2 {
		goto p
	}
	i = A
	f = z
	o = w
	p = x
	q = n
	r = l
	K = n
q:
	aG = m.G1
	if aG == 2 {
		goto r
	}
	B = n
s:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto t
	}
	s = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if L != 3 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	s = aR
	goto u
a:
	ba = m.G1
	if ba == 1 {
		goto m
	}
	W = D
	goto k
p:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = az
	f = aA
	o = aB
	p = aC
	q = aD
	r = aE
	K = aF
	goto q
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = V
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	D = 0
	goto a
r:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = aM
	goto s
t:
	t = K
	O = n
w:
	if O != 0 {
		goto x
	}
	P = 1
y:
	if P != 0 {
		goto z
	}
	u = i
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(B == 1) != 0 {
		goto B
	}
	T = u
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	t = N
	O = base.B2i32(aS&1 == 0)
	goto w
E:
	N = 10
	goto c
v:
	if L == 2 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	N = aP
	goto c
x:
	P = aN
	goto y
z:
	aT = m.G1
	Q = 0
	if base.B2i32(aT == Q)|base.B2i32(B == Q) != 0 {
		goto F
	}
	C = i
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	u = C
	goto A
F:
	R = 0
	m.StepsLeft = b - 1
	aU = Fn6362(m, i, f, t, o, p, q, r, R)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = i
		V = R
		goto b
	}
	C = aU
	goto G
H:
	D = C
	goto a
B:
	m.StepsLeft = b - 1
	aY = Fn6363(m, u, f, t, o, p, q, r)
	a = m.M
	b = m.StepsLeft
	S = 1
	aZ = m.G1
	if aZ == S {
		U = u
		V = S
		goto b
	}
	T = aY
	goto C
D:
	D = T
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	m.StepsLeft = b
	return W
}
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, d, S, T, U, V, W, n, o, v, h int32
	var w, X, Y, Z, aa, ab, ac, ad, i, ae, x, y, p, e, af, z int32
	var q, ag, ah, ai, aj, ak, A, al, am, B, C, an, ao, ap, aq, ar int32
	var as, at, D, au, av, E, aw, ax, ay, f, j, az, aA, aB, F, aC int32
	var G, aD, aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, I, aN, c, aO int32
	var aP, J, aQ, k, aR, K, r, aS, aT, aU, L, aV, s, t, u, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	l = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	n = l0
	o = l1
	v = l2
	h = l
	w = l
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	i = l
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	p = v
	e = w
h:
	af = m.G1
	z = 0
	if base.B2i32(af == z)|base.B2i32(i == z) != 0 {
		goto i
	}
	c = p
j:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	k = h
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	r = k
n:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	L = c
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = S
	o = W
	v = T
	h = U
	w = V
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	m.StepsLeft = b
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	i = ad
	goto f
g:
	x = m.G0
	y = x - 16
	m.G0 = y
	p = x
	e = y
	goto h
i:
	q = 0
	ag = m.G1
	if ag == 2 {
		goto r
	}
	B = q
	C = q
s:
	an = m.G1
	if an == 2 {
		goto t
	}
	D = q
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	f = B
	j = C
w:
	az = m.G1
	if az == 0 {
		goto x
	}
y:
	aB = m.G1
	F = 0
	if base.B2i32(aB == F)|base.B2i32(D == F) != 0 {
		goto z
	}
A:
	G = j
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		s = p
		t = h
		u = 0
		goto a
	}
	c = I
	goto j
r:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	am = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = am
	C = al
	goto s
D:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	I = 0
	goto b
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto u
v:
	av = m.G0
	E = av - 16
	m.G0 = E
	aw = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+48)))
	f = E
	j = ay
	goto w
x:
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 16863137
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, _consts[44]))
	G = aA
	goto B
z:
	m.StepsLeft = b - 1
	Fn2324(m, 16852950, f)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto D
	}
	goto A
C:
	m.G0 = f + 16
	I = G
	goto b
k:
	m.StepsLeft = b - 1
	aP = Fn6246(m, c, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	aQ = m.G1
	if aQ == J {
		s = c
		t = h
		u = J
		goto a
	}
	k = aP
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	if k != 0 {
		goto E
	}
	K = e + 12
F:
	r = K
	goto n
E:
	K = k + 16
	goto F
o:
	m.StepsLeft = b - 1
	aT = Fn4437(m, n, o, c, r)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = c
		t = r
		u = 2
		goto a
	}
	L = aT
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
}
func Fn4460(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, z, A, B, g, C, D, E, h, o, p, F, G, H int32
	var I, J, K, L, i, d, e, N, q, r, O, P, c, Q, s, j int32
	var R, S, t, T, k, U, l, V, W, X, Y, Z, aa, ab, ac, u int32
	var v, w, ad, ae, af, ag, ah, ai, n, aj, ak, al int32
	f = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	h = l0
	o = f
	p = f
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	i = f
f:
	d = o
	e = p
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(i == q) != 0 {
		goto g
	}
	c = d
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	j = e
j:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	k = j
l:
	U = m.G1
	if U == 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = C
	o = E
	p = D
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = w
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	m.StepsLeft = b
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	i = L
	goto f
g:
	r = 0
	m.StepsLeft = b - 1
	O = Fn4457(m, h, r)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		u = d
		v = e
		w = r
		goto b
	}
	c = O
	goto h
i:
	s = base.B2i32(c == 2)
	if c == 2 {
		d = c
		e = s
		goto a
	}
	j = s
	goto j
k:
	m.StepsLeft = b - 1
	S = Fn2338(m, c, 17929068)
	a = m.M
	b = m.StepsLeft
	t = 1
	T = m.G1
	if T == t {
		u = c
		v = j
		w = t
		goto b
	}
	k = S
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == -1 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	*(*int32)(unsafe.Add(a, uint32(aa+36))) = c
	ab = base.B2i32(l == 0)
	if l == 0 {
		d = c
		e = ab
		goto a
	}
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, _consts[22])) = V
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	X = *(*int32)(unsafe.Add(a, uint32(W+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+36)))
	m.StepsLeft = b
	return Y
o:
	m.StepsLeft = b
	return c
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ay, az, aA, aB, aC, w, aD, aE, aF, d, o, O, aG, aH, aI int32
	var aJ, aK, aL, aM, p, aN, q, P, aO, Q, aP, R, aQ, aR, x, aS int32
	var S, e, f, T, aT, aU, y, aV, aW, aX, aY, aZ, z, a0, a1, a2 int32
	var g, U, V, a3, a4, a5, a6, a7, a8, a9, A, ba, bb, bc, r, B int32
	var bd, W, be, bf, c, bg, bh, bi, X, bj, bk, Y, Z, C, aa, bl int32
	var ab, ac, ad, ae, bm, bn, bo, bp, bq, br, D, bs, bt, bu, af, ag int32
	var bv, ah, E, bw, s, bx, by, bz, bA, bB, h, bC, bD, bE, bF, bG int32
	var i, j, ai, aj, ak, bH, bI, bJ, bK, bL, bM, bN, F, bO, bP, al int32
	var t, u, k, bQ, am, bR, an, bS, bT, l, bU, G, bV, bW, H, bX int32
	var bY, ao, I, bZ, ap, aq, ar, b0, as, at, au, b1, b2, b3, b4, b5 int32
	var b6, n, b7, b8, b9, av, ca, aw, ax, cb, J, K, L, cc, cd, ce int32
	var cf, cg, ch, N, ci, cj, ck int32
	v = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	d = l0
	o = l1
	O = v
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	p = v
i:
	aN = m.G1
	if aN != 0 {
		goto j
	}
	q = 6
	P = base.B2i32(d == o)
k:
	aO = m.G1
	Q = 0
	if P&base.B2i32(aO == Q) == Q {
		goto l
	}
	ax = q
m:
	cb = m.G1
	if cb == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = aD
	o = aE
	O = aF
	goto g
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = L
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = aM
	goto i
j:
	q = O
	P = v
	goto k
l:
	aP = m.G1
	R = 0
	if base.B2i32(aP == R)|base.B2i32(p == R) != 0 {
		goto o
	}
	x = d
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	e = x
	f = q
r:
	T = 1
	aT = m.G1
	if aT|f == 0 {
		E = e<<(uint(T)%32) | T
		goto s
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	ah = e
u:
	E = ah
s:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	aw = f
w:
	ax = aw
	goto m
o:
	m.StepsLeft = b - 1
	aQ = Fn2338(m, d, 17929068)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		J = d
		K = q
		L = 0
		goto a
	}
	x = aQ
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	e = S
	f = base.B2i32(S+1073741824 < 0)
	goto r
t:
	y = 0
	aV = m.G1
	if aV == 2 {
		goto x
	}
	g = e
	U = y
	V = y
y:
	a3 = m.G1
	if a3 == 2 {
		goto z
	}
	A = y
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	r = U
	B = V
C:
	bd = m.G1
	W = 0
	if base.B2i32(bd == W)|base.B2i32(A == W) != 0 {
		goto D
	}
	c = r
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
G:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(A == 1) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		J = e
		K = f
		L = ag
		goto a
	}
	ah = af
	goto u
x:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = a0
	U = a2
	V = a1
	goto y
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	af = 0
	goto b
z:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	A = a9
	goto A
B:
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	bc = *(*int32)(unsafe.Add(a, _consts[15]))
	r = bc
	B = bb
	goto C
D:
	m.StepsLeft = b - 1
	be = Fn2662(m, r, B, 10, 20)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		ad = r
		ae = 0
		goto c
	}
	c = be
	goto E
F:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh&-253953 | 57344
	goto G
H:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	bj = m.G1
	if bj == X {
		ad = c
		ae = X
		goto c
	}
	goto I
J:
	Y = g >> 31
	Z = Y ^ g - Y
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&16384 != 0 {
		goto K
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	ab = C
	ac = 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ac
	if g < 0 {
		goto M
	}
N:
	af = c
	goto b
K:
	aa = C&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ab = aa
	ac = Z
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = ab & -8193
	goto N
v:
	s = 0
	bx = m.G1
	if bx == 2 {
		goto O
	}
	i = E
	j = o
	ai = s
	aj = s
	ak = s
P:
	bH = m.G1
	if bH == 2 {
		goto Q
	}
	F = s
R:
	bO = m.G1
	if bO == 0 {
		goto S
	}
	t = ai
	u = aj
	k = ak
T:
	bQ = m.G1
	if u != 0 {
		goto U
	}
	am = 1
V:
	if am != 0 {
		goto W
	}
	ar = t
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		J = E
		K = f
		L = 2
		goto a
	}
	aw = av
	goto w
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bC
	j = bG
	ai = bD
	aj = bE
	ak = bF
	goto P
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = au
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	av = 0
	goto d
Q:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	F = bN
	goto R
S:
	bP = m.G0
	al = bP - 16
	m.G0 = al
	t = 6
	u = base.B2i32(i == j)
	k = al
	goto T
U:
	am = bQ
	goto V
W:
	bR = m.G1
	an = 0
	if base.B2i32(bR == an)|base.B2i32(F == an) != 0 {
		goto Z
	}
	l = t
aa:
	bU = m.G1
	if bU != 0 {
		goto ab
	}
	G = base.B2i32(l != 10)
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
ae:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(F == 1) != 0 {
		goto af
	}
	ao = l
ag:
	I = ao
ah:
	bZ = m.G1
	if bZ != 0 {
		goto ai
	}
	if I&-3 != 0 {
		goto aj
	}
	ap = 0
ak:
	aq = ap
al:
	ar = aq
	goto X
Z:
	m.StepsLeft = b - 1
	bS = Fn6163(m, i, j)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		as = t
		at = u
		au = 0
		goto e
	}
	l = bS
	goto aa
ab:
	G = u
	goto ac
ad:
	if G != 0 {
		I = l
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto ae
af:
	H = 1
	m.StepsLeft = b - 1
	bX = Fn6295(m, i, 140, H, k)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == H {
		as = l
		at = G
		au = H
		goto e
	}
	ao = bX
	goto ag
ai:
	aq = I
	goto al
aj:
	ap = 6
	goto ak
Y:
	m.G0 = k + 16
	av = ar
	goto d
n:
	m.StepsLeft = b
	return ax
}
func Fn4529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, g, P, Q, R, S, T, U, V, h int32
	var W, q, X, Y, Z, aa, ab, ac, ad, c, ae, i, af, ag, ah, ai int32
	var aj, ak, al, am, r, an, ao, ap, aq, ar, as, at, j, au, av, aw int32
	var ax, ay, az, aA, aB, s, t, aC, aD, aE, aF, aG, aH, aI, aJ, u int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, v, aV, aW, aX, aY int32
	var aZ, a0, a1, d, a2, a3, a4, a5, a6, k, a7, a8, a9, w, x, y int32
	var ba, bb, bc, bd, be, bf, bg, l, bh, bi, z, bj, bk, e, f, n int32
	var bl, A, bm, bn, o, bo, bp, B, bq, br, C, D, bs, bt, bu, bv int32
	var bw, bx, p, by, bz, bA, E, bB, bC, F, bD, bE, bF, bG, bH, G int32
	var bI, bJ, bK, bL, bM int32
	_ = aC
	H = m.G1
	if H == 2 {
		goto e
	}
	g = l1
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	h = 0
h:
	W = m.G1
	q = 0
	if base.B2i32(W == q)|base.B2i32(h == q) != 0 {
		goto i
	}
j:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 1) != 0 {
		goto k
	}
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto f
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = F
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + G
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + G
	m.StepsLeft = b
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto h
i:
	X = m.G1
	if X == 2 {
		goto n
	}
	c = g
o:
	ae = m.G1
	i = 0
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto p
	}
	r = 0
q:
	if base.B2i32(base.B2i32(ae == i)&(c&1) == i)&(base.B2i32(af == i)|base.B2i32(r == 0)) != 0 {
		goto r
	}
b:
	a0 = m.G1
	if a0 == 1 {
		F = 0
		goto a
	}
	goto j
s:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + v
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = c
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + v
	goto b
n:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto o
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = am
	goto q
r:
	an = m.G1
	if an == 2 {
		goto t
	}
	j = c
u:
	au = m.G1
	av = m.G1
	if av == 2 {
		goto v
	}
	s = 0
w:
	if base.B2i32(au == 0)|base.B2i32(s == 0) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = m.G1
	if aP == 1 {
		goto s
	}
	goto b
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto u
z:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = t
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + u
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + u
	goto c
v:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = aB
	goto w
x:
	t = 0
	m.StepsLeft = b - 1
	aC = Fn3905(m, j, t)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto z
	}
	goto y
k:
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	w = d
	x = d
	y = d
B:
	ba = m.G1
	if ba == 2 {
		goto C
	}
	l = d
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	e = w
	f = x
	n = y
F:
	bl = m.G1
	A = 0
	if base.B2i32(bl == A)|base.B2i32(l == A) != 0 {
		goto G
	}
	o = e
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
J:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 1) != 0 {
		goto K
	}
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	E = 1
	bB = m.G1
	if bB == E {
		F = E
		goto a
	}
	goto l
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = a7
	x = a8
	y = a9
	goto B
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	goto N
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	l = bg
	goto D
E:
	bi = m.G0
	z = bi - 16
	m.G0 = z
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	bk = Fn2458(m)
	a = m.M
	b = m.StepsLeft
	e = bk
	f = z
	n = bj
	goto F
G:
	m.StepsLeft = b - 1
	bm = Fn5572(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		C = e
		D = 0
		goto d
	}
	o = bm
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, n, 16850975, f)
	a = m.M
	b = m.StepsLeft
	B = 1
	bq = m.G1
	if bq == B {
		C = o
		D = B
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, C, n, o, f, p, q, D, E, F, e, G, g, H, I, r int32
	var s, t, h, i, j, u, v, w, x, J, y, z, K, A, L, N int32
	var k, B, O, P, Q, l, c int32
	d = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+29))))
	if C != 0 {
		c = d
		goto a
	}
	n = l0 - -64
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o <= 0 {
		c = d
		goto a
	}
	f = o
	p = d
	q = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	e = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = base.I32_rem_s(e+E, D)
	g = F + G<<4
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 7 {
		goto e
	}
f:
	r = e + 1
	if r < f {
		e = r
		goto d
	}
	if q != 0 {
		i = f
		goto b
	}
	c = 0
a:
	m.StepsLeft = b
	return c
g:
	j = 1
	if i <= 0 {
		c = j
		goto a
	}
	u = l0 + 60
	v = l0 - -64
	w = l0 + 72
	x = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	K = base.I32_rem_s(y, z)
	A = J + K<<4
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L != 5 {
		c = j
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 5
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	l = Q
j:
	if 0 < l {
		x = l
		goto h
	}
	c = j
	goto a
b:
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	s = 1
	t = e + s
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < h {
		f = h
		p = t
		q = s
		goto c
	}
	i = h
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if I == l1 {
		goto k
	}
	goto f
i:
	k = 1
	B = x - k
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	O = base.I32_rem_s(y+k, z)
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + k
	l = B
	goto j
}
func Fn4562(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, g, Q, R, S, T, h, y, z, n, U int32
	var V, W, X, Y, Z, aa, o, ab, ac, d, c, i, ad, A, ae, af int32
	var p, ag, B, q, r, ah, C, ai, aj, ak, al, am, j, an, ao, ap int32
	var aq, s, t, u, D, ar, as, at, au, av, aw, ax, E, ay, az, e int32
	var v, w, aA, F, x, aB, aC, aD, aE, aF, aG, aH, aI, aJ, k, aK int32
	var aL, aM, G, aN, aO, H, I, J, aP, aQ, aR, aS, aT, aU, l, aV int32
	var aW, aX int32
	_ = aB
	f = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	h = l0
	y = f
	z = f
	n = f
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	o = f
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	c = y
	i = z
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(o == A) != 0 {
		goto j
	}
	p = i
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	q = p
	r = n
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
a:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = Q
	y = R
	z = T
	n = S
	goto e
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = b
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = aa
	goto g
h:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2894
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2908
	c = d
	i = d + 16
	goto i
j:
	m.StepsLeft = b - 1
	ae = Fn4564(m, h, i)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = i
		I = n
		J = 0
		goto b
	}
	p = ae
	goto k
l:
	if p != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2896
	q = B
	r = c + 8
	goto m
n:
	C = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	s = q
	t = 2897
	u = r
	D = C
q:
	ar = m.G1
	if ar == 2 {
		goto r
	}
	E = C
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	v = t
	w = D
u:
	aA = m.G1
	F = 0
	if base.B2i32(aA == F)|base.B2i32(E == F) != 0 {
		goto v
	}
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 1
	aN = m.G1
	if aN == G {
		H = q
		I = r
		J = G
		goto b
	}
	goto a
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = an
	t = ao
	u = ap
	D = aq
	goto q
y:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	goto c
r:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = ax
	goto s
t:
	az = m.G0
	e = az - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	v = e + 8
	w = e
	goto u
v:
	x = 0
	m.StepsLeft = b - 1
	aB = Fn5196(m, s, 3216, x, v, x)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto y
	}
	goto w
x:
	m.G0 = w + 16
	goto c
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
}
func Fn4616(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, av, aw, ax, ay, az, p, aA, aB, aC, c, O, P, aD, aE, aF int32
	var aG, aH, aI, aJ, q, aK, aL, aM, Q, R, f, r, S, aN, T, aO int32
	var U, s, aP, aQ, aR, aS, aT, j, aU, aV, aW, aX, t, u, v, V int32
	var aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, g, w, x, a7, X, y int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, k, bh, bi, bj, bk, bl, l int32
	var bm, bn, Y, Z, bo, z, bp, A, bq, n, br, bs, bt, bu, bv, B int32
	var bw, bx, by, d, aa, ab, bz, bA, bB, bC, bD, bE, bF, ac, bG, ad int32
	var bH, bI, ae, C, bJ, D, o, bK, af, e, E, bL, bM, bN, bO, F int32
	var ag, ah, bP, bQ, ai, G, H, bR, aj, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, I, b1, b2, b3, ak, b4, b5, al, J, b6, b7, am, b8, an int32
	var ao, h, ap, K, aq, ar, L, as, at, au, b9, ca, cb, cc, cd, ce int32
	var N, cf, cg, ch int32
	_ = a8
	i = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	c = l0
	O = i
	P = i
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	q = i
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	f = O
	r = P
	S = i
l:
	aN = m.G1
	T = 0
	if S&base.B2i32(aN == T) == T {
		goto m
	}
	Z = f
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	A = Z
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = aA
	O = aB
	P = aC
	goto h
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = au
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = r
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	m.StepsLeft = b
	return
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = aJ
	goto j
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c+32)))
	m.StepsLeft = b - 1
	Fn7301(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn7301(m, aM)
	a = m.M
	b = m.StepsLeft
	Q = c + 172
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = Q
	r = R
	S = base.B2i32(R == 0)
	goto l
m:
	aO = m.G1
	U = 0
	if base.B2i32(aO == U)|base.B2i32(q == U) != 0 {
		goto u
	}
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	Y = f
x:
	Z = Y
	goto n
u:
	s = 0
	aP = m.G1
	if aP == 2 {
		goto y
	}
	t = r
	u = 2930
	v = s
	V = s
z:
	aY = m.G1
	if aY == 2 {
		goto A
	}
	W = s
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	w = u
	x = V
D:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(W == X) != 0 {
		goto E
	}
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		at = f
		au = 0
		goto d
	}
	goto v
y:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = aU
	u = aV
	v = aW
	V = aX
	goto z
H:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	goto e
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto B
C:
	a6 = m.G0
	g = a6 - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	w = g + 8
	x = g
	goto D
E:
	y = 0
	m.StepsLeft = b - 1
	a8 = Fn5196(m, t, 3216, y, w, y)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto H
	}
	goto F
G:
	m.G0 = x + 16
	goto e
w:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+16)))
	m.StepsLeft = b - 1
	Fn2673(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l+28)))
	m.StepsLeft = b - 1
	Fn2673(m, bn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2673(m, l)
	a = m.M
	b = m.StepsLeft
	Y = l
	goto x
o:
	z = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if z != 0 {
		goto I
	}
J:
	A = c + 8
	goto p
I:
	bp = *(*int32)(unsafe.Add(a, uint32(z+12)))
	m.StepsLeft = b - 1
	Fn2673(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2673(m, z)
	a = m.M
	b = m.StepsLeft
	goto J
q:
	n = 0
	br = m.G1
	if br == 2 {
		goto K
	}
	d = A
	aa = n
	ab = n
L:
	bz = m.G1
	if bz == 2 {
		goto M
	}
	ac = n
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	ae = n
	C = aa
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
	G = C
	H = ab
R:
	bR = m.G1
	aj = 0
	if base.B2i32(bR == aj)|base.B2i32(ac == aj) != 0 {
		goto S
	}
a:
	bT = m.G1
	if bT == 0 {
		goto b
	}
f:
	bU = m.G1
	if bU == 0 {
		goto T
	}
b:
	ak = 1
	b4 = m.G1
	if b4 == ak {
		at = A
		au = ak
		goto d
	}
	goto r
K:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	by = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d = bw
	aa = bx
	ab = by
	goto L
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	goto b
M:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto N
O:
	ad = d + 12
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ae = ad
	C = bI
	goto P
Q:
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(D)
	o = d + 4
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af != 0 {
		goto V
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if bQ != 0 {
		goto f
	}
	ai = D
W:
	G = ai
	H = bK
	goto R
V:
	e = af
	E = d
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bL&2 != 0 {
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	bO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bN | bO
	F = e + 16
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if ag != 0 {
		e = ag
		E = F
		goto X
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if bP == 0 {
		ai = ah
		goto W
	}
	if ah != 0 {
		goto a
	}
	goto f
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	m.StepsLeft = b - 1
	Fn2673(m, e)
	a = m.M
	b = m.StepsLeft
	F = E
	goto Z
S:
	m.StepsLeft = b - 1
	Fn6595(m, H, G)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto U
	}
	goto a
T:
	m.StepsLeft = b - 1
	Fn2673(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	al = c + 204
	J = *(*int32)(unsafe.Add(a, uint32(al)))
	if J != 0 {
		goto aa
	}
ab:
	if c == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	if an != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
c:
	goto t
aa:
	b6 = *(*int32)(unsafe.Add(a, _consts[19]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+552)))
	am = b7 + 1168
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b8 - 1
	m.StepsLeft = b - 1
	Fn2728(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	goto ab
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(an+552)))
	m.StepsLeft = b - 1
	h = Fn7305(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto c
	}
	ap = ao + 4
	K = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(K) < uint32(h) {
		goto ad
	}
	aq = h
ae:
	*(*int32)(unsafe.Add(a, uint32(ap))) = K - aq
	ar = ao + 632
	L = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(L) < uint32(h) {
		goto af
	}
	as = h
ag:
	*(*int32)(unsafe.Add(a, uint32(ar))) = L - as
	goto c
ad:
	aq = K
	goto ae
af:
	as = L
	goto ag
}
func Fn4621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, g, D, E, F, G, o, c, e, p, H, I int32
	var J, K, L, N, O, j, P, Q, R, f, h, S, q, T, U, k int32
	var V, r, s, W, d, l, X, Y, n, Z, t, aa, ab, u, v, w int32
	var x, ac, ad, ae, af, ag, ah, i, ai, aj, ak int32
	y = m.G1
	if y == 2 {
		goto c
	}
	o = l0
	c = l1
	e = l2
	p = l3
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	j = 0
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	f = o
	h = p
h:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(j == q) != 0 {
		goto i
	}
	k = h
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	d = f
	l = k
l:
	X = m.G1
	if X == 0 {
		goto m
	}
	n = c
n:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
a:
	ab = m.G1
	if ab == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = D
	c = E
	e = F
	p = G
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(e+8)))
	f = R
	h = Q
	goto h
i:
	m.StepsLeft = b - 1
	T = Fn4570(m, h, f)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = f
		v = c
		w = h
		x = 0
		goto b
	}
	k = T
	goto j
k:
	if k == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(f+16)))
		W = *(*int32)(unsafe.Add(a, uint32(c)))
		d = s
		l = base.B2i32(s == W)
		goto l
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	m.StepsLeft = b
	return r
m:
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = Y
	goto n
o:
	m.StepsLeft = b - 1
	Fn2721(m, n, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	aa = m.G1
	if aa == t {
		u = d
		v = n
		w = l
		x = t
		goto b
	}
	goto a
p:
	m.StepsLeft = b
	return 0
}
func Fn4652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, v, w, x, y, h, z, A, B, c, d, o, C, D, E int32
	var F, G, H, I, f, J, K, g, p, L, q, N, O, i, P, Q int32
	var r, R, e, S, T, U, s, V, t, W, X, j, k, Y, Z, aa int32
	var ab, ac, ad, l, ae, af, ag int32
	n = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	d = l1
	o = n
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = n
e:
	J = m.G1
	K = m.G1
	if K != 0 {
		goto f
	}
	g = base.B2i32(c == d)
g:
	if g != 0 {
		goto h
	}
	p = 1
i:
	if p != 0 {
		goto j
	}
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = z
	d = B
	o = A
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	g = o
	goto g
h:
	p = J
	goto i
j:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(f == q) != 0 {
		goto m
	}
	i = g
n:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	e = i
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
	s = d
r:
	V = m.G1
	if V == 0 {
		goto s
	}
t:
	goto k
m:
	m.StepsLeft = b - 1
	N = Fn4046(m, c, d)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		j = g
		k = 0
		goto a
	}
	i = N
	goto n
o:
	m.StepsLeft = b - 1
	Q = Fn2338(m, c, 17930044)
	a = m.M
	b = m.StepsLeft
	r = 1
	R = m.G1
	if R == r {
		j = i
		k = r
		goto a
	}
	e = Q
	goto p
q:
	m.StepsLeft = b - 1
	T = Fn2338(m, d, 17930044)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		j = e
		k = 2
		goto a
	}
	s = T
	goto r
s:
	base.MemoryCopy(m, e, s, int32(2508))
	t = e + 2500
	W = *(*int32)(unsafe.Add(a, uint32(e+2504)))
	*(*int32)(unsafe.Add(a, uint32(t))) = t - W<<2 + 4
	goto t
l:
	m.StepsLeft = b
	return c
}
func Fn4663(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, as, at, au, av, aw, K, ax, ay, L, c, az, aA, aB, aC, aD int32
	var aE, aF, d, aG, aH, i, aI, N, j, aJ, aK, aL, aM, aN, k, aO int32
	var aP, aQ, aR, e, O, P, Q, aS, aT, aU, aV, aW, aX, aY, R, aZ int32
	var a0, S, a1, f, x, a2, a3, T, U, a4, a5, V, W, X, Y, y int32
	var z, a6, Z, a7, a8, A, a9, ba, aa, ab, B, bb, bc, bd, be, bf int32
	var bg, bh, l, bi, bj, bk, ac, bl, g, bm, ad, bn, C, bo, bp, n int32
	var bq, br, o, bs, D, bt, bu, bv, bw, bx, p, by, bz, bA, bB, q int32
	var r, ae, af, bC, bD, bE, bF, bG, bH, bI, E, bJ, ag, bK, bL, bM int32
	var ah, ai, bN, h, F, bO, aj, bP, ak, bQ, bR, G, bS, H, bT, bU int32
	var al, bV, bW, bX, bY, am, bZ, b0, b1, an, ao, b2, b3, b4, b5, b6 int32
	var b7, s, b8, b9, ca, cb, I, ap, cc, t, cd, ce, cf, aq, cg, u int32
	var v, w, ch, ci, cj, ck, cl, cm, ar, cn, co, cp int32
	_ = bU
	J = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	L = l0
	c = J
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	d = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	i = L
k:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(d == N) != 0 {
		goto l
	}
	g = i
m:
	bm = m.G1
	if g != 0 {
		goto n
	}
	ad = 1
o:
	if ad != 0 {
		goto p
	}
	I = g
	ap = c
q:
	cc = m.G1
	if cc != 0 {
		goto r
	}
	t = I + 4
s:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
	aq = t
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = ax
	c = ay
	goto g
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = w
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = aF
	goto i
j:
	aH = *(*int32)(unsafe.Add(a, _consts[46]))
	i = aH
	goto k
l:
	j = 0
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	e = i
	O = j
	P = j
	Q = j
x:
	aS = m.G1
	if aS == 2 {
		goto y
	}
	R = j
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	f = O
	x = P
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	y = x
	z = Q
D:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(R == Z) != 0 {
		goto E
	}
	A = e
F:
	a9 = m.G1
	if a9 != 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != 0 {
		goto H
	}
	aa = 0
I:
	ab = aa
J:
	B = ab
b:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		u = i
		v = c
		w = 0
		goto a
	}
	g = ac
	goto m
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = aO
	O = aR
	P = aP
	Q = aQ
	goto x
L:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	ac = 0
	goto c
y:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	R = aY
	goto z
A:
	a0 = m.G0
	S = a0 - 16
	m.G0 = S
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	f = S
	x = a1
	goto B
C:
	if x == 0 {
		goto M
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if V == 10 {
		goto O
	}
	W = V
P:
	B = W
	goto b
Q:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if Y == X {
		B = X
		goto b
	}
	y = Y
	z = f + 12
	goto D
M:
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	T = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	if U != a5 {
		goto Q
	}
	goto N
O:
	W = 0
	goto P
E:
	m.StepsLeft = b - 1
	a7 = Fn5182(m, y, e, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto L
	}
	A = a7
	goto F
G:
	ab = A
	goto J
H:
	aa = ba
	goto I
K:
	m.G0 = f + 16
	ac = B
	goto c
n:
	ad = bm
	goto o
p:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	n = g
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
	o = c
U:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
W:
	I = n
	ap = o
	goto q
R:
	C = 1
	m.StepsLeft = b - 1
	bo = Fn2663(m, C, 2508)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == C {
		u = g
		v = c
		w = C
		goto a
	}
	n = bo
	goto S
T:
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	o = br
	goto U
V:
	D = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	q = o
	r = n
	ae = D
	af = D
Y:
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	E = D
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	h = ae
	F = af
ac:
	bO = m.G1
	if h != 0 {
		goto ad
	}
	aj = 1
ae:
	if aj != 0 {
		goto af
	}
	H = h
ag:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(E == 1) != 0 {
		goto ah
	}
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
d:
	cb = m.G1
	if cb == 1 {
		u = n
		v = o
		w = 2
		goto a
	}
	goto W
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = by
	r = bB
	ae = bz
	af = bA
	goto Y
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ao
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	goto d
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	E = bI
	goto aa
ab:
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if ag != 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	ah = bM
al:
	ai = ah + 172
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	h = bN
	F = ai
	goto ac
ak:
	ah = ag
	goto al
ad:
	aj = bO
	goto ae
af:
	bP = m.G1
	ak = 0
	if base.B2i32(bP == ak)|base.B2i32(E == ak) != 0 {
		goto am
	}
	G = h
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
ap:
	H = G
	goto ag
am:
	m.StepsLeft = b - 1
	bQ = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		an = h
		ao = 0
		goto e
	}
	G = bQ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	goto ap
ah:
	m.StepsLeft = b - 1
	bU = Fn5185(m, H, q, r)
	a = m.M
	b = m.StepsLeft
	al = 1
	bV = m.G1
	if bV == al {
		an = H
		ao = al
		goto e
	}
	goto ai
aj:
	bX = *(*int32)(unsafe.Add(a, _consts[18]))
	if bX == 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = r
as:
	goto d
aq:
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	am = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(am+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	if bZ != b1 {
		goto as
	}
	goto ar
r:
	t = I
	goto s
t:
	m.StepsLeft = b - 1
	ce = Fn1582(m, t, 624, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		u = t
		v = ap
		w = 3
		goto a
	}
	aq = ce
	goto u
v:
	m.StepsLeft = b
	return aq
}
func Fn4721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, A, B, C, g, D, E, F, G, j, c, n, o, H int32
	var I, J, K, L, N, O, k, P, Q, p, q, d, e, r, R, S int32
	var s, t, T, U, u, h, V, l, W, X, Y, Z, v, aa, ab, w int32
	var x, ac, ad, ae, af, ag, ah, i, ai, aj, ak int32
	_ = Z
	f = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	j = l0
	c = l1
	n = f
	o = f
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	k = f
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	d = n
	e = o
	r = f
h:
	R = m.G1
	if R == 0 {
		goto i
	}
j:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(k == s) != 0 {
		goto k
	}
	u = d
l:
	h = u
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	l = h
o:
	W = m.G1
	if W == 0 {
		goto p
	}
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
a:
	ab = m.G1
	if ab == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = D
	c = E
	n = F
	o = G
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	k = O
	goto f
g:
	Q = m.G0
	p = Q - 16
	m.G0 = p
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = q
	e = p
	r = base.B2i32(q&1 == 0)
	goto h
i:
	if r == 0 {
		h = d - 2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto j
k:
	t = 1
	m.StepsLeft = b - 1
	T = Fn6295(m, d, 45, t, e)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == t {
		w = d
		x = 0
		goto b
	}
	u = T
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	l = base.B2i32(h != 1)
	goto o
p:
	if l != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	goto q
r:
	m.StepsLeft = b - 1
	Z = Fn6302(m, j)
	a = m.M
	b = m.StepsLeft
	v = 1
	aa = m.G1
	if aa == v {
		w = l
		x = v
		goto b
	}
	goto a
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return 0
}
func Fn4817(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, U, V, W, X, Y, o, Z, aa, ab, c, y, z, ac, ad, ae int32
	var af, ag, ah, ai, p, aj, A, e, d, ak, al, am, an, B, C, ao int32
	var ap, D, f, g, h, aq, E, ar, as, at, au, av, q, aw, ax, ay int32
	var i, r, j, az, aA, aB, aC, aD, aE, aF, s, aG, F, aH, aI, k int32
	var aJ, G, aK, aL, H, I, aM, aN, aO, aP, aQ, aR, t, aS, aT, aU int32
	var J, aV, K, u, l, v, aW, L, N, O, aX, aY, w, aZ, P, a0 int32
	var a1, Q, R, S, T, a2, a3, a4, a5, a6, a7, x, a8, a9, ba int32
	n = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	y = n
	z = n
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	p = n
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	e = y
	d = z
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	f = c
	g = e
	h = d
l:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(p == E) != 0 {
		goto m
	}
	K = g
n:
	u = f
	l = K
	v = h
a:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	L = u
	N = l
	O = v
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	w = L
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = Z
	y = ab
	z = aa
	goto f
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = ai
	goto h
i:
	A = 2
	e = A
	d = base.B2i32(c == A)
	goto j
k:
	if d != 0 {
		u = c
		l = e
		v = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if al == 0 {
		L = c
		N = e
		O = d
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+24)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == -1 {
		u = c
		l = e
		v = d
		goto a
	}
	B = 8
	C = *(*int32)(unsafe.Add(a, uint32(c+B)))
	ao = *(*int32)(unsafe.Add(a, uint32(C+B)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
	D = *(*int32)(unsafe.Add(a, uint32(ap)))
	f = D
	g = C
	h = ao - D
	goto l
m:
	ar = m.G1
	if ar == 2 {
		goto v
	}
	i = g
	r = f
	j = h
w:
	az = m.G1
	if az == 2 {
		goto x
	}
	s = 0
y:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(s == F) != 0 {
		goto z
	}
	k = j
A:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		Q = f
		R = g
		S = h
		T = 0
		goto b
	}
	K = J
	goto n
v:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = aw
	r = ax
	j = ay
	goto w
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = I
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	J = 0
	goto c
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	s = aF
	goto y
z:
	m.StepsLeft = b - 1
	aH = Fn5305(m, i, r, j)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		H = j
		I = 0
		goto d
	}
	k = aH
	goto A
B:
	m.StepsLeft = b - 1
	Fn5291(m, k, i)
	a = m.M
	b = m.StepsLeft
	G = 1
	aK = m.G1
	if aK == G {
		H = k
		I = G
		goto d
	}
	goto C
D:
	J = k
	goto c
o:
	m.StepsLeft = b
	return l
q:
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	w = aY
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, w, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	a0 = m.G1
	if a0 == P {
		Q = w
		R = N
		S = O
		T = P
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4831(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aL, aM, aN, aO, aP, ag, aQ, aR, h, ah, aS, aT, aU, aV, aW int32
	var aX, aY, n, aZ, i, a0, d, a1, a2, a3, a4, ai, a5, a6, A, a7 int32
	var aj, a8, B, a9, ba, ak, o, bb, al, am, C, bc, bd, p, an, g int32
	var be, bf, bg, ao, ap, D, bh, bi, bj, bk, bl, E, bm, bn, bo, F int32
	var aq, ar, bp, bq, br, bs, bt, bu, bv, as, bw, q, bx, e, by, bz int32
	var bA, bB, bC, bD, at, bE, bF, G, bG, au, bH, H, bI, r, I, J int32
	var bJ, av, aw, bK, bL, bM, bN, bO, bP, bQ, K, bR, bS, bT, bU, bV int32
	var bW, L, N, bX, bY, j, bZ, ax, b0, s, b1, b2, b3, b4, b5, k int32
	var b6, b7, b8, b9, ca, c, f, O, P, Q, cb, cc, cd, ce, cf, cg int32
	var ch, t, ci, ay, cj, ck, R, cl, u, cm, cn, az, S, co, T, aA int32
	var aB, v, w, U, x, aC, aD, cp, cq, aE, cr, aF, V, cs, ct, cu int32
	var W, y, cv, cw, cx, aG, X, cy, Y, Z, aa, ab, ac, ad, cz, cA int32
	var cB, cC, cD, cE, l, cF, cG, cH, aH, cI, aI, cJ, aJ, ae, af, cK int32
	var cL, cM, cN, cO, cP, aK, cQ, cR, cS int32
	z = 0
	aL = m.G1
	if aL == 2 {
		goto k
	}
	h = l0
	ah = z
l:
	aS = m.G1
	if aS == 2 {
		goto m
	}
	n = z
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	an = z
	g = ah
p:
	be = m.G1
	if be == 0 {
		goto q
	}
r:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(n == ao) != 0 {
		goto s
	}
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	j = h
x:
	bZ = m.G1
	ax = 0
	if base.B2i32(bZ == ax)&base.B2i32(j < ax) != 0 {
		goto y
	}
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	aI = j
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = aQ
	ah = aR
	goto l
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ae
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = g
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	m.StepsLeft = b
	return 0
m:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	n = aY
	goto n
o:
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	d = a0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 != 0 {
		goto D
	}
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4&2147418113 == 1717960705 {
		goto F
	}
	ai = d + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(ai) < uint32(a5+a6<<2) {
		d = ai
		goto C
	}
e:
	al = i + 52
G:
	am = 2
	C = *(*int32)(unsafe.Add(a, uint32(al)))
	if C == 0 {
		p = am
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if bc&61440 != 8192 {
		p = am
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C+8)))
	p = bd
f:
	an = base.B2i32(p == 0)
	g = p
	goto p
b:
	bb = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if bb == o {
		goto e
	}
	al = o - 8
	goto G
F:
	ba = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if ak == 0 {
		goto e
	}
	o = ak
	goto b
H:
	A = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a7&2 != 0 {
		o = A
		goto b
	}
	aj = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	B = a8 & -4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a9&2 == 0 {
		aj = B
		goto I
	}
	o = B
	goto b
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a2 != 0 {
		goto H
	}
	goto E
q:
	if an != 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf&31 == 5 {
		goto v
	}
g:
	goto r
s:
	ap = 2
	D = 0
	bh = m.G1
	if bh == ap {
		goto J
	}
	F = ap
	aq = D
	ar = D
K:
	bp = m.G1
	if bp == 2 {
		goto L
	}
	as = D
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	I = aq
	J = ar
O:
	bJ = m.G1
	av = 0
	if base.B2i32(bJ == av)|base.B2i32(as == av) != 0 {
		goto P
	}
h:
	bU = m.G1
	if bU == 1 {
		ae = h
		af = 0
		goto a
	}
	goto t
J:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bm
	aq = bn
	ar = bo
	goto K
Q:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	goto h
L:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	as = bv
	goto M
N:
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	e = bx
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if by != 0 {
		goto S
	}
T:
	bA = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB&2147418113 == 1717960705 {
		goto U
	}
	at = e + 28
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(at) < uint32(bE+bF<<2) {
		e = at
		goto R
	}
	r = 0
c:
	I = r
	J = q
	goto O
V:
	G = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bG&2 != 0 {
		r = G
		goto c
	}
	au = G
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(au-4)))
	H = bH & -4
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bI&2 == 0 {
		au = H
		goto W
	}
	r = H
	goto c
S:
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bz != 0 {
		goto V
	}
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	r = bD
	goto c
P:
	aw = 1
	m.StepsLeft = b - 1
	Fn6197(m, J, I, aw, F)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aw {
		goto Q
	}
	goto h
u:
	m.StepsLeft = b
	return 2
w:
	L = 0
	N = 1
	m.StepsLeft = b - 1
	bX = Fn4811(m, h, g, L, L, N, L)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == N {
		ae = h
		af = N
		goto a
	}
	j = bX
	goto x
y:
	m.StepsLeft = b
	return 2
z:
	s = 0
	b1 = m.G1
	if b1 == 2 {
		goto X
	}
	c = g
	f = j
	O = s
	P = s
	Q = s
Y:
	cb = m.G1
	if cb == 2 {
		goto Z
	}
	t = s
aa:
	ci = m.G1
	ay = 0
	if base.B2i32(ci == ay)|base.B2i32(t == ay) != 0 {
		goto ab
	}
	R = O
ac:
	cl = m.G1
	if cl != 0 {
		goto ad
	}
	u = base.B2i32(f < 0)
ae:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto af
	}
	if u != 0 {
		X = f
		goto i
	}
	if R != 0 {
		X = f
		goto i
	}
	az = c + 12
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&8192 != 0 {
		goto ag
	}
	T = az
ah:
	aA = 127
	aB = int32(uint32(S)>>22) & aA
	v = aB
	w = T
	U = S
	x = f + T
	aC = base.B2i32(aB != aA)
ai:
	if aC != 0 {
		goto aj
	}
	aD = 1
ak:
	if aD != 0 {
		goto al
	}
	V = v
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
	W = c
	y = V
ao:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 2) != 0 {
		goto ap
	}
	aG = y
aq:
	X = aG
i:
	cy = m.G1
	if cy == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cI = m.G1
	if cI == 1 {
		ae = j
		af = 2
		goto a
	}
	aI = aH
	goto A
X:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = b6
	f = ca
	O = b7
	P = b8
	Q = b9
	goto Y
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aH = 0
	goto j
Z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	t = ch
	goto aa
ab:
	m.StepsLeft = b - 1
	cj = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		Y = c
		Z = f
		aa = O
		ab = P
		ac = Q
		ad = 0
		goto d
	}
	R = cj
	goto ac
ad:
	u = P
	goto ae
af:
	v = f
	w = R
	U = u
	x = Q
	aC = u
	goto ai
ag:
	co = *(*int32)(unsafe.Add(a, uint32(az)))
	T = co
	goto ah
aj:
	aD = cm
	goto ak
al:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(t == 1) != 0 {
		goto as
	}
	aF = v
at:
	V = aF
	goto am
as:
	m.StepsLeft = b - 1
	cq = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cr = m.G1
	if cr == aE {
		Y = c
		Z = v
		aa = w
		ab = U
		ac = x
		ad = aE
		goto d
	}
	aF = cq
	goto at
an:
	m.StepsLeft = b - 1
	ct = Fn1951(m, V)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	W = cu & 3145728
	y = ct
	goto ao
ap:
	m.StepsLeft = b - 1
	cw = Fn5283(m, w, x, y, W)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		Y = W
		Z = y
		aa = w
		ab = U
		ac = x
		ad = 2
		goto d
	}
	aG = cw
	goto aq
ar:
	aH = X
	goto j
B:
	aJ = 1
	m.StepsLeft = b
	return aI<<(uint(aJ)%32) | aJ
}
func Fn4841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, af, ag, ah, ai, aj, q, ak, al, am, F, G, H, an, ao, ap int32
	var aq, ar, as, at, r, au, f, av, d, aw, ax, ay, az, I, aA, aB int32
	var s, aC, J, aD, t, aE, aF, K, h, aG, L, N, u, aH, aI, i int32
	var O, c, e, g, aJ, aK, aL, v, aM, j, k, aN, P, Q, aO, aP int32
	var aQ, aR, aS, w, aT, aU, aV, l, x, n, aW, aX, aY, aZ, a0, a1 int32
	var a2, y, a3, R, a4, a5, o, a6, S, a7, a8, T, U, a9, ba, bb int32
	var bc, bd, be, z, bf, bg, bh, V, bi, W, A, p, B, bj, X, Y int32
	var Z, bk, bl, C, bm, aa, bn, bo, ab, ac, ad, ae, bp, bq, br, bs int32
	var bt, bu, D, bv, bw, bx int32
	E = 0
	af = m.G1
	if af == 2 {
		goto h
	}
	F = l0
	G = l1
	H = E
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	r = E
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	c = F
	e = G
	g = H
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	j = c
	k = g
o:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(r == P) != 0 {
		goto p
	}
	W = e
q:
	A = j
	p = W
	B = k
b:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	X = A
	Y = p
	Z = B
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = X
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = ak
	G = am
	H = al
	goto i
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ad
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	m.StepsLeft = b
	return 0
j:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto k
l:
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	d = av
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 0 {
		goto z
	}
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az&2147418113 == 1717960705 {
		goto B
	}
	I = d + 28
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(I) < uint32(aA+aB<<2) {
		d = I
		goto y
	}
d:
	L = f + 52
C:
	N = 2
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	if u == 0 {
		i = N
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if aH&61440 != 8192 {
		i = N
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	i = aI
e:
	O = 2
	c = i
	e = O
	g = base.B2i32(i == O)
	goto m
a:
	aG = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if aG == h {
		goto d
	}
	L = h - 8
	goto C
B:
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	K = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if K == 0 {
		goto d
	}
	h = K
	goto a
D:
	s = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aC&2 != 0 {
		h = s
		goto a
	}
	J = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(J-4)))
	t = aD & -4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE&2 == 0 {
		J = t
		goto E
	}
	h = t
	goto a
z:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax != 0 {
		goto D
	}
	goto A
n:
	if g != 0 {
		A = c
		p = e
		B = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aK == 0 {
		X = c
		Y = e
		Z = g
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	v = *(*int32)(unsafe.Add(a, uint32(aL)))
	if v == -1 {
		A = c
		p = e
		B = v
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = aM
	k = v
	goto o
p:
	Q = 0
	aO = m.G1
	if aO == 2 {
		goto F
	}
	l = j
	x = Q
	n = k
G:
	aW = m.G1
	if aW == 2 {
		goto H
	}
	y = Q
I:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(y == R) != 0 {
		goto J
	}
	o = n
K:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(y == 1) != 0 {
		goto L
	}
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G1
	if bi == 1 {
		ab = j
		ac = e
		ad = k
		ae = 0
		goto c
	}
	W = V
	goto q
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l = aT
	x = aU
	n = aV
	goto G
g:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	V = 0
	goto f
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	y = a2
	goto I
J:
	m.StepsLeft = b - 1
	a4 = Fn5305(m, l, x, n)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		T = n
		U = 0
		goto g
	}
	o = a4
	goto K
L:
	m.StepsLeft = b - 1
	Fn5291(m, o, l)
	a = m.M
	b = m.StepsLeft
	S = 1
	a7 = m.G1
	if a7 == S {
		T = o
		U = S
		goto g
	}
	goto M
N:
	V = o
	goto f
r:
	m.StepsLeft = b
	return p
t:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bl
	goto u
v:
	m.StepsLeft = b - 1
	Fn2311(m, C, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bn = m.G1
	if bn == aa {
		ab = C
		ac = Y
		ad = Z
		ae = aa
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ah, ai, aj, ak, al, r, am, an, ao, F, G, H, ap, aq, ar int32
	var as, at, au, av, s, aw, f, ax, d, ay, az, aA, aB, I, aC, aD int32
	var t, aE, J, aF, u, aG, aH, K, h, aI, L, N, v, aJ, aK, i int32
	var O, c, g, e, aL, aM, aN, aO, P, Q, aP, aQ, R, j, k, l int32
	var aR, S, aS, aT, aU, aV, aW, w, aX, aY, aZ, n, x, o, a0, a1 int32
	var a2, a3, a4, a5, a6, y, a7, T, a8, a9, p, ba, U, bb, bc, V int32
	var W, bd, be, bf, bg, bh, bi, z, bj, bk, bl, X, bm, Y, A, q int32
	var B, bn, Z, aa, ab, bo, bp, C, bq, ac, br, bs, ad, ae, af, ag int32
	var bt, bu, bv, bw, bx, by, D, bz, bA, bB int32
	E = 0
	ah = m.G1
	if ah == 2 {
		goto h
	}
	F = l0
	G = l1
	H = E
i:
	ap = m.G1
	if ap == 2 {
		goto j
	}
	s = E
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	c = F
	g = G
	e = H
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	j = c
	k = g
	l = e
o:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(s == S) != 0 {
		goto p
	}
	Y = k
q:
	A = j
	q = Y
	B = l
b:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	Z = A
	aa = q
	ab = B
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	C = Z
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = am
	G = ao
	H = an
	goto i
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = af
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	m.StepsLeft = b
	return 0
j:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto k
l:
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	d = ax
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay != 0 {
		goto z
	}
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB&2147418113 == 1717960705 {
		goto B
	}
	I = d + 28
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(I) < uint32(aC+aD<<2) {
		d = I
		goto y
	}
d:
	L = f + 52
C:
	N = 2
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	if v == 0 {
		i = N
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ&61440 != 8192 {
		i = N
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v+12)))
	i = aK
e:
	O = 2
	c = i
	g = O
	e = base.B2i32(i == O)
	goto m
a:
	aI = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if aI == h {
		goto d
	}
	L = h - 8
	goto C
B:
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	K = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if K == 0 {
		goto d
	}
	h = K
	goto a
D:
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE&2 != 0 {
		h = t
		goto a
	}
	J = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J-4)))
	u = aF & -4
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aG&2 == 0 {
		J = u
		goto E
	}
	h = u
	goto a
z:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az != 0 {
		goto D
	}
	goto A
n:
	if e != 0 {
		A = c
		q = g
		B = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aM == 0 {
		Z = c
		aa = g
		ab = e
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == -1 {
		A = c
		q = g
		B = e
		goto b
	}
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(c+P)))
	aP = *(*int32)(unsafe.Add(a, uint32(Q+P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	j = R
	k = Q
	l = aP - R
	goto o
p:
	aS = m.G1
	if aS == 2 {
		goto F
	}
	n = k
	x = j
	o = l
G:
	a0 = m.G1
	if a0 == 2 {
		goto H
	}
	y = 0
I:
	a7 = m.G1
	T = 0
	if base.B2i32(a7 == T)|base.B2i32(y == T) != 0 {
		goto J
	}
	p = o
K:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(y == 1) != 0 {
		goto L
	}
M:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bm = m.G1
	if bm == 1 {
		ad = j
		ae = k
		af = l
		ag = 0
		goto c
	}
	Y = X
	goto q
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	n = aX
	x = aY
	o = aZ
	goto G
g:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = W
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = V
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	X = 0
	goto f
H:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	goto I
J:
	m.StepsLeft = b - 1
	a8 = Fn5305(m, n, x, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		V = o
		W = 0
		goto g
	}
	p = a8
	goto K
L:
	m.StepsLeft = b - 1
	Fn5291(m, p, n)
	a = m.M
	b = m.StepsLeft
	U = 1
	bb = m.G1
	if bb == U {
		V = p
		W = U
		goto g
	}
	goto M
N:
	X = p
	goto f
r:
	m.StepsLeft = b
	return q
t:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bp
	goto u
v:
	m.StepsLeft = b - 1
	Fn2311(m, C, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	br = m.G1
	if br == ac {
		ad = C
		ae = aa
		af = ab
		ag = ac
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, k, y, z, c, d, A, B, C, D, E int32
	var F, G, e, H, I, l, n, J, o, K, L, N, O, f, p, P int32
	var Q, q, R, S, r, T, U, V, W, g, X, Y, Z, h, i, aa int32
	var ab, ac, ad, ae, af, s, ag, ah, ai int32
	_, _ = K, S
	j = 0
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	d = l1
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	e = j
f:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto g
	}
	l = base.B2i32(c == d)
h:
	if l != 0 {
		goto i
	}
	n = 1
j:
	if n != 0 {
		goto k
	}
l:
	U = m.G1
	if U == 0 {
		goto m
	}
a:
	V = m.G1
	if V == 0 {
		goto n
	}
	g = c
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = y
	d = z
	goto d
b:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
	m.StepsLeft = b
	return 0
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	goto f
g:
	l = j
	goto h
i:
	n = H
	goto j
k:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(e == o) != 0 {
		goto s
	}
t:
	N = m.G1
	if N == 0 {
		goto u
	}
v:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	goto l
s:
	m.StepsLeft = b - 1
	K = Fn4046(m, c, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		h = c
		i = 0
		goto b
	}
	goto t
u:
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if O == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 0 {
		goto a
	}
	p = f + 12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if P&32 != 0 {
		goto y
	}
	q = p
z:
	if q == 0 {
		goto a
	}
	goto v
y:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Q
	goto z
w:
	m.StepsLeft = b - 1
	S = Fn4892(m, c, d)
	a = m.M
	b = m.StepsLeft
	r = 1
	T = m.G1
	if T == r {
		h = c
		i = r
		goto b
	}
	goto x
m:
	m.StepsLeft = b
	return c
n:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	g = W
	goto o
p:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16817506, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		h = g
		i = 2
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, k, b, l, n, d, o, e, f, p, q, r, g, s, h int32
	var i, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	k = m.G0
	b = k - 48
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if n != 0 {
		} else {
			d = l0 + 4
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			e = l0 + 20
			*(*int32)(unsafe.Add(a, uint32(d))) = e
			f = l0 + 8
			p = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = e + (p - o)
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		if r != 0 {
		} else {
			g = l1 + 4
			s = *(*int32)(unsafe.Add(a, uint32(g)))
			h = l1 + 20
			*(*int32)(unsafe.Add(a, uint32(g))) = h
			i = l1 + 8
			t = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = h + (t - s)
		}
	}
	return
}
func Fn4952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, c, G, H, I, J, K, L, N, f, g int32
	var k, l, n, t, u, O, P, Q, R, S, T, U, v, V, o, W int32
	var w, p, e, q, x, X, y, Y, h, r, i, Z, z, aa, ab, s int32
	var ac, A, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	j = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	g = l1
	k = l2
	l = l3
	n = l4
	t = j
	u = j
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	v = j
e:
	V = m.G1
	if V != 0 {
		goto f
	}
	o = base.B2i32(k == 0)
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	w = n
	p = o
i:
	e = k
	q = w
	x = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = m.G1
	if X == 0 {
		goto k
	}
	h = e
	r = q
	i = x
l:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(v == z) != 0 {
		goto m
	}
	s = h
n:
	ac = m.G1
	if s != 0 {
		goto o
	}
	A = 1
p:
	if A == 0 {
		e = s
		q = r
		x = i
		goto j
	}
a:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = G
	g = N
	k = H
	l = I
	n = J
	t = K
	u = L
	goto c
r:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 28
	m.StepsLeft = b
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	v = U
	goto e
f:
	o = t
	goto g
h:
	if o != 0 {
		goto a
	}
	w = n + 1
	p = f + 56
	goto i
k:
	y = q - 1
	if y <= 0 {
		goto s
	}
	if uint32(e) <= uint32(g) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	h = e - 1
	r = y
	i = Y
	goto l
s:
	m.StepsLeft = b
	return e
m:
	m.StepsLeft = b - 1
	aa = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, h, l, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto r
	}
	s = aa
	goto n
o:
	A = ac
	goto p
q:
	m.StepsLeft = b
	return 0
}
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, C, D, E, F, e, G, H, I, J, K, h, l, c, r int32
	var s, L, N, O, P, Q, R, S, t, T, n, o, U, u, d, v int32
	var i, V, W, j, X, w, Y, Z, f, aa, x, y, p, q, ab, z int32
	var A, ac, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	k = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	h = l0
	l = l1
	c = l2
	r = k
	s = k
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	t = k
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	n = r
	o = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	u = o
i:
	d = l
	v = n
	i = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto k
	}
	j = v
l:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(t == w) != 0 {
		goto m
	}
	f = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	z = i
p:
	A = z
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = G
	l = K
	c = H
	r = I
	s = J
	goto c
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = S
	goto e
f:
	n = base.B2i32(uint32(c) <= uint32(l))
	o = 0
	goto g
h:
	if n != 0 {
		A = o
		goto q
	}
	u = 0
	goto i
k:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	j = W
	goto l
m:
	m.StepsLeft = b - 1
	Y = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, d, c, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	f = Y
	goto n
o:
	x = i + 1
	if uint32(c) < uint32(d+f) {
		goto t
	}
	y = f
u:
	if 0 < f {
		p = y
		goto a
	}
	if -2 < f {
		p = 1
		goto a
	}
	p = c - d
a:
	q = p + d
	ab = base.B2i32(uint32(q) < uint32(c))
	if uint32(q) < uint32(c) {
		d = q
		v = ab
		i = x
		goto j
	}
	z = x
	goto p
t:
	y = c - d
	goto u
r:
	m.StepsLeft = b
	return A
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, A, l, v, n, o, d, g, B, p, q, e, c, C, h, r int32
	var i, s, D, E, w, t, F, x, j, G, y, z, u, f int32
	_ = B
	k = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l = -1
	v = l2 - 1
	if v < k {
		e = k
		goto b
	}
	n = v
	o = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = base.I32_div_s(n+o, int32(2))
	g = *(*int32)(unsafe.Add(a, uint32(l1+d*28)))
	if g == l3 {
		e = d
		goto b
	}
	B = base.B2i32(uint32(g) < uint32(l3))
	if uint32(g) < uint32(l3) {
		goto d
	}
	p = o
e:
	if uint32(g) < uint32(l3) {
		goto f
	}
	q = d - 1
g:
	if p <= q {
		n = q
		o = p
		goto c
	}
	e = d
b:
	if e < 0 {
		f = l
		goto a
	}
	if l2 <= e {
		f = l
		goto a
	}
	c = l1 + e*28
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != l3 {
		f = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = c
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r == -1 {
		f = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l5+r<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(l4+D*24+8)))
	w = A & -2
	t = E - base.B2i32(w == 68)
	F = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	x = F + r<<3
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	if t < j {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if G == 2147483647 {
		goto i
	}
	u = 1
	f = s + h + (j-u)*i + (t-j+u)*(i+u)
a:
	m.StepsLeft = b
	return f
d:
	p = d + 1
	goto e
f:
	q = n
	goto g
h:
	m.StepsLeft = b
	return s + h + t*i
i:
	y = w & 255
	z = 68
	m.StepsLeft = b
	return h + base.B2i32(y != z) + s + (j-base.B2i32(y == z))*i
}
func Fn5147(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, g, ah, ai, aj, ak, G, p, q, r, al int32
	var s, am, an, ao, ap, aq, ar, as, h, at, H, t, au, av, aw, ax int32
	var ay, I, az, aA, J, K, aB, aC, aD, aE, aF, aG, aH, L, aI, aJ int32
	var aK, i, u, aL, N, aM, aN, v, aO, aP, aQ, aR, aS, aT, aU, O int32
	var aV, aW, aX, P, aY, e, d, Q, w, aZ, a0, j, a1, R, a2, a3 int32
	var a4, a5, a6, S, a7, a8, k, T, a9, ba, bb, bc, bd, be, bf, U int32
	var bg, bh, c, V, bi, l, x, bj, W, y, bk, bl, X, bm, bn, bo int32
	var bp, bq, br, bs, Y, bt, bu, bv, Z, aa, bw, n, ab, bx, z, by int32
	var bz, bA, bB, A, bC, bD, B, C, D, E, F, bE, bF, bG, bH, bI int32
	var bJ, o, bK, bL, bM int32
	_ = bz
	f = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	G = l0
	p = f
	q = f
	r = f
e:
	al = m.G1
	if al != 0 {
		goto f
	}
	s = 17934880
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	h = f
i:
	at = m.G1
	H = 0
	if base.B2i32(at == H)|base.B2i32(h == H) != 0 {
		goto j
	}
	e = q
k:
	d = s
	Q = p
	w = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	j = Q
n:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	n = w
p:
	ab = 1
	bx = m.G1
	if bx != 0 {
		goto q
	}
	z = j<<(uint(ab)%32) | ab
r:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = ah
	p = ai
	q = ak
	r = aj
	goto e
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = F
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
f:
	s = G
	goto g
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto i
j:
	t = 0
	au = m.G1
	if au == 2 {
		goto x
	}
	J = t
	K = t
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	L = t
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	i = J
	u = K
C:
	aL = m.G1
	N = 0
	if base.B2i32(aL == N)|base.B2i32(L == N) != 0 {
		goto D
	}
	v = i
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		B = s
		C = p
		D = q
		E = r
		F = 0
		goto a
	}
	e = P
	goto k
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = az
	K = aA
	goto y
G:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	P = 0
	goto b
z:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	L = aH
	goto A
B:
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
	aK = *(*int32)(unsafe.Add(a, _consts[15]))
	i = aK
	u = aJ
	goto C
D:
	m.StepsLeft = b - 1
	aM = Fn2662(m, i, u, 8, 48)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto G
	}
	v = aM
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 2
	P = v
	goto b
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = a0
	goto n
o:
	R = 0
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	k = d
	T = R
I:
	a9 = m.G1
	if a9 == 2 {
		goto J
	}
	U = R
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	l = k
	x = T
M:
	bj = m.G1
	W = 0
	if base.B2i32(bj == W)|base.B2i32(U == W) != 0 {
		goto N
	}
	X = l
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = 1
	bw = m.G1
	if bw == aa {
		B = d
		C = j
		D = e
		E = w
		F = aa
		goto a
	}
	n = Z
	goto p
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	a8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = a7
	T = a8
	goto I
Q:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = y
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	Z = 0
	goto c
J:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	U = bf
	goto K
L:
	bh = m.G0
	c = bh - 32
	m.G0 = c
	m.StepsLeft = b - 1
	V = Fn7293(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	l = c + 12
	x = c
	goto M
N:
	y = 0
	m.StepsLeft = b - 1
	bk = Fn5219(m, l, y, y)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto Q
	}
	X = bk
	goto O
P:
	m.G0 = x + 32
	Z = X
	goto c
q:
	z = j
	goto r
s:
	m.StepsLeft = b - 1
	bz = Fn2883(m, e, n, z)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		B = d
		C = z
		D = e
		E = n
		F = 2
		goto a
	}
	goto t
u:
	A = d + 12
	bC = base.B2i32(uint32(A) < 17935288)
	if uint32(A) < 17935288 {
		d = A
		Q = bC
		w = n
		goto l
	}
	goto v
w:
	m.StepsLeft = b
	return e
}
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, s, t, u, e, v, w, x, y, b, f, d, g, z, A int32
	var B, C, D, E, F, l, G, H, n, i, I, o, j, J, p, K int32
	var L, k, N, O, P, Q, R, S, T, U, h, V, W, X int32
	q = m.G1
	if q == 2 {
		goto b
	}
	b = l0
	f = l1
	d = l2
	g = l3
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = 0
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	i = g
g:
	I = m.G1
	if I == 0 {
		goto h
	}
	j = f
i:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(l == p) != 0 {
		goto j
	}
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	k = j
a:
	N = m.G1
	if N == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = v
	f = w
	d = x
	g = y
	goto c
n:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto e
f:
	if g == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+68)))
	n = H & 16777215
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1073733627
	i = n
	goto g
o:
	n = 0
	goto p
h:
	if f != 0 {
		k = f
		goto a
	}
	o = 16957783
	if d == 0 {
		k = o
		goto a
	}
	j = o
	goto i
j:
	m.StepsLeft = c - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto n
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = i<<22 | -1073733627
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int32)(unsafe.Add(a, uint32(b+4))) = O
	m.StepsLeft = c
	return b
}
func Fn5234(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, E, F, G, H, h, I, J, K, c, q, r, L, N, O int32
	var P, Q, R, S, s, T, t, e, i, u, U, v, w, j, f, V int32
	var x, k, W, y, X, Y, g, Z, l, z, aa, ab, n, ac, ad, A int32
	var B, o, C, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, p, ap int32
	var aq, ar int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	q = d
	r = d
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	s = d
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	e = q
	i = r
	u = d
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	j = e
	f = i
i:
	V = m.G1
	if f != 0 {
		goto j
	}
	x = 1
k:
	k = 0
	W = m.G1
	if base.B2i32(W == k)|base.B2i32(s == k) != 0 {
		goto l
	}
	y = k
m:
	if y != 0 {
		goto n
	}
	g = j
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	A = g
	B = f
q:
	o = A
	C = B
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = I
	q = J
	r = K
	goto c
t:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	e = t
	i = -13
	u = base.B2i32(uint32(t&532676608) < 12582912)
	goto g
h:
	if u != 0 {
		o = e
		C = i
		goto r
	}
	v = 127
	w = int32(uint32(e)>>22) & v
	j = w
	f = base.B2i32(w != v)
	goto i
j:
	x = V
	goto k
l:
	y = x
	goto m
n:
	m.StepsLeft = b - 1
	X = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto t
	}
	g = X
	goto o
p:
	l = 0
	if g < l {
		n = l
		goto a
	}
	z = g & 16777215
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	if aa <= z {
		n = l
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z*12)+uint32(_consts[26])))
	n = ab
a:
	ac = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ad
	B = -12 - ac
	goto q
s:
	if o&8192 == 0 {
		goto u
	}
	if o&1073745920 != 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b
	return ai
u:
	af = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	m.StepsLeft = b
	return ag + C
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b
	return ah
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, v, w, x, y, e, z, A, B, b, f, g, C, D, E int32
	var F, G, H, I, h, J, n, K, d, L, o, N, p, O, P, i int32
	var Q, q, R, S, j, T, r, U, V, s, t, W, X, Y, Z, aa int32
	var ab, k, ac, ad, ae int32
	l = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	b = l0
	f = l1
	g = l2
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	h = l
f:
	J = m.G1
	if J != 0 {
		goto g
	}
	n = base.B2i32(b == 0)
h:
	K = m.G1
	if K == 0 {
		goto i
	}
j:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(h == p) != 0 {
		goto k
	}
	i = b
l:
	Q = m.G1
	if Q == 0 {
		goto m
	}
	q = i
n:
	R = m.G1
	if R == 0 {
		goto o
	}
	j = q
p:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	V = m.G1
	if V == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = z
	f = A
	g = B
	goto d
b:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
	m.StepsLeft = c
	return 0
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	h = I
	goto f
g:
	n = l
	goto h
i:
	if n != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	L = base.B2i32(d&31 == 27)
	if d&524288 != 0 {
		goto t
	}
	o = 1
u:
	if o == 0 {
		q = b
		goto n
	}
	if d&31 == 27 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 524288
a:
	goto j
t:
	o = L
	goto u
k:
	m.StepsLeft = c - 1
	O = Fn2457(m, f, g, 2271, b)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		s = b
		t = 0
		goto b
	}
	i = O
	goto l
m:
	m.StepsLeft = c
	return i
o:
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	j = S
	goto p
q:
	m.StepsLeft = c - 1
	Fn2311(m, j, 16838734, 0)
	a = m.M
	c = m.StepsLeft
	r = 1
	U = m.G1
	if U == r {
		s = j
		t = r
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5341(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, w, x, y, z, A, g, B, C, D, h, b, n, E, F, G int32
	var H, I, J, K, i, L, N, j, o, d, O, P, Q, p, R, S int32
	var k, T, e, U, q, V, r, W, s, X, t, u, v, Y, Z, aa int32
	var ab, ac, ad, l, ae, af, ag int32
	f = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	h = l0
	b = l1
	n = f
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	i = f
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	o = f
	d = n
h:
	O = m.G1
	if O == 0 {
		goto i
	}
j:
	Q = m.G1
	p = 0
	if base.B2i32(Q == p)|base.B2i32(i == p) != 0 {
		goto k
	}
	k = b
l:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	e = k
o:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	s = e
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = B
	b = C
	n = D
	goto d
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
	m.StepsLeft = c
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
	goto f
g:
	N = m.G0
	j = N - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	o = base.B2i32(b == 0)
	d = j
	goto h
i:
	if o != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P&31 == 5 {
		e = b
		goto o
	}
b:
	goto j
k:
	m.StepsLeft = c - 1
	R = Fn4071(m, b, 5, 16838830, 3265)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		u = b
		v = 0
		goto a
	}
	k = R
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	goto n
p:
	q = 0
	m.StepsLeft = c - 1
	V = Fn5342(m, h, e, q, q)
	a = m.M
	c = m.StepsLeft
	r = 1
	W = m.G1
	if W == r {
		u = e
		v = r
		goto a
	}
	s = V
	goto q
r:
	m.G0 = d + 16
	if s != -1 {
		goto s
	}
	t = 0
t:
	m.StepsLeft = c
	return t
s:
	t = 6
	goto t
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, o, g, h int32
	var p, q, E, ah, ai, aj, ak, al, am, an, r, ao, i, ap, aq, j int32
	var ar, F, G, as, at, k, au, av, s, t, u, aw, H, ax, ay, az int32
	var aA, aB, c, aC, aD, aE, aF, aG, aH, aI, l, v, w, x, n, y int32
	var I, aJ, aK, aL, aM, aN, aO, aP, J, aQ, z, K, aR, aS, A, B int32
	var C, aT, L, aU, aV, N, aW, aX, aY, aZ, a0, a1, a2, d, a3, a4 int32
	var a5, O, P, a6, Q, a7, R, S, T, U, V, a8, a9, ba, bb, bc int32
	var bd, f, be, bf, bg int32
	D = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	o = l0
	g = l1
	h = l2
	p = l3
	q = l4
	E = D
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	r = D
f:
	ao = m.G1
	if ao != 0 {
		goto g
	}
	i = base.B2i32(0 < g)
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	j = o
j:
	ar = m.G1
	F = 0
	if base.B2i32(ar == F)|base.B2i32(r == F) != 0 {
		goto k
	}
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	k = j
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	s = g
	t = h
	u = i
p:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	Q = k
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = ab
	g = ac
	h = ad
	p = ae
	q = af
	E = ag
	goto d
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	m.StepsLeft = b
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = an
	goto f
g:
	i = E
	goto h
i:
	if i != 0 {
		k = o
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	j = aq
	goto j
k:
	G = 0
	m.StepsLeft = b - 1
	Fn2311(m, j, 16826466, G)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		R = j
		S = g
		T = h
		U = i
		V = G
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	s = g - 1
	t = h + 4
	u = av
	goto p
q:
	H = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	l = u
	v = k
	w = s
	x = t
	n = q
	y = p
	I = H
u:
	aJ = m.G1
	if aJ == 2 {
		goto v
	}
	J = H
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	A = n
	B = y
	C = I
y:
	aT = m.G1
	L = 0
	if base.B2i32(aT == L)|base.B2i32(J == L) != 0 {
		goto z
	}
	N = l
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = 1
	a6 = m.G1
	if a6 == P {
		R = k
		S = s
		T = t
		U = u
		V = P
		goto a
	}
	Q = O
	goto r
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = aC
	v = aD
	w = aE
	x = aF
	n = aG
	y = aH
	I = aI
	goto u
C:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	O = 0
	goto b
v:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	J = aP
	goto w
x:
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if n != 2 {
		goto D
	}
E:
	if y != 0 {
		goto F
	}
	K = 0
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	A = K
	B = aS
	C = z
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(z - -64))) = n
	goto E
F:
	K = 3
	goto G
z:
	m.StepsLeft = b - 1
	aU = Fn6293(m, C, l, v, w, x, A, B)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto C
	}
	N = aU
	goto A
B:
	O = N
	goto b
s:
	m.StepsLeft = b
	return Q
}
func Fn5437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, x, y, z, A, B, r, C, D, E, c, g, h, F, G, H int32
	var I, J, K, L, e, N, v, O, P, i, Q, R, j, S, T, w int32
	var U, s, V, d, f, W, X, k, Y, Z, aa, l, ab, ac, ad, n int32
	var o, p, q, ae, af, ag, ah, ai, aj, t, ak, al, am int32
	u = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	g = l1
	h = u
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	e = u
e:
	N = m.G1
	v = 0
	if base.B2i32(N == v)|base.B2i32(e == v) != 0 {
		goto f
	}
	i = g
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	j = i
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
	s = c
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	d = s
	f = j
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	k = h
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	l = f
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = C
	g = E
	h = D
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	e = L
	goto e
f:
	m.StepsLeft = b - 1
	O = Fn5514(m, c, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		n = c
		o = g
		p = h
		q = 0
		goto a
	}
	i = O
	goto g
h:
	if i != 0 {
		d = c
		f = i
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	j = R
	goto i
j:
	m.StepsLeft = b - 1
	T = Fn5250(m, j, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	U = m.G1
	if U == w {
		n = c
		o = j
		p = h
		q = w
		goto a
	}
	s = T
	goto k
l:
	m.StepsLeft = b
	return s
n:
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	k = X - f
	goto o
p:
	m.StepsLeft = b - 1
	Z = Fn5305(m, d, f, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		n = d
		o = f
		p = k
		q = 2
		goto a
	}
	l = Z
	goto q
r:
	m.StepsLeft = b - 1
	Fn5291(m, l, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		n = d
		o = l
		p = k
		q = 3
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return l
}
func Fn5438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, q, z, A, c, f, B, C, D, E, F, G int32
	var H, e, I, r, J, K, g, L, N, h, O, P, s, Q, o, R int32
	var d, p, S, T, i, U, V, W, j, X, Y, Z, k, l, n, aa int32
	var ab, ac, ad, ae, af, t, ag, ah, ai int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	f = l1
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	e = 0
e:
	I = m.G1
	r = 0
	if base.B2i32(I == r)|base.B2i32(e == r) != 0 {
		goto f
	}
	g = f
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	h = g
i:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
	o = c
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	d = o
	p = h
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	i = p
o:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	j = i
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
s:
	Z = m.G1
	if Z == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = z
	f = A
	goto c
a:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = n
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	e = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn5515(m, c, f)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		k = c
		l = f
		n = 0
		goto a
	}
	g = J
	goto g
h:
	if g != 0 {
		d = c
		p = g
		goto m
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	h = N
	goto i
j:
	m.StepsLeft = b - 1
	P = Fn5250(m, h, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	Q = m.G1
	if Q == s {
		k = c
		l = h
		n = s
		goto a
	}
	o = P
	goto k
l:
	m.StepsLeft = b
	return o
n:
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i = T - p
	goto o
p:
	m.StepsLeft = b - 1
	V = Fn5305(m, d, 0, i)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		k = d
		l = i
		n = 2
		goto a
	}
	j = V
	goto q
r:
	m.StepsLeft = b - 1
	Fn5291(m, j, d)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		k = d
		l = j
		n = 3
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return j
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, X, Y, Z, aa, ab, h, ac, ad, ae, af, d, c, f, F, ag int32
	var ah, ai, aj, ak, al, am, i, an, j, ao, ap, k, aq, G, H, ar int32
	var as, at, au, av, s, aw, ax, ay, e, t, I, az, aA, aB, aC, aD int32
	var aE, aF, J, aG, aH, l, n, u, aI, K, aJ, aK, v, aL, aM, aN int32
	var L, aO, N, aP, aQ, aR, aS, aT, aU, w, aV, aW, aX, O, aY, g int32
	var aZ, P, o, p, a0, q, a1, a2, Q, a3, R, S, x, a4, y, T int32
	var U, V, a5, W, a6, a7, z, A, B, C, D, a8, a9, ba, bb, bc int32
	var bd, r, be, bf, bg int32
	E = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	d = l0
	c = l1
	f = l2
	F = E
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	i = E
f:
	an = m.G1
	if an != 0 {
		goto g
	}
	j = base.B2i32(d <= 0)
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	k = j
j:
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(i == G) != 0 {
		goto k
	}
	g = f
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	o = d
	p = k
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	q = c
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	R = g
r:
	S = q
	x = R
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	y = o
	T = S
	U = x
	V = p
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ac
	c = af
	f = ad
	F = ae
	goto d
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am
	goto f
g:
	j = F
	goto h
i:
	if j != 0 {
		y = d
		T = c
		U = f
		V = j
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	k = ap
	goto j
k:
	H = 0
	ar = m.G1
	if ar == 2 {
		goto y
	}
	e = f
	t = k
	I = H
z:
	az = m.G1
	if az == 2 {
		goto A
	}
	J = H
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	n = t
	u = I
D:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(J == K) != 0 {
		goto E
	}
	v = n
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		z = d
		A = c
		B = f
		C = k
		D = 0
		goto a
	}
	g = O
	goto l
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = aw
	t = ax
	I = ay
	goto z
H:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	O = 0
	goto b
A:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = aF
	goto B
C:
	aH = m.G0
	l = aH - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	n = l + 12
	u = l
	goto D
E:
	m.StepsLeft = b - 1
	aJ = Fn5540(m, e, n)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto H
	}
	v = aJ
	goto F
G:
	if v < 0 {
		goto I
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if aM&4064 != 0 {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = aN
K:
	aO = *(*int32)(unsafe.Add(a, uint32(L+v<<2)))
	N = aO
L:
	m.G0 = u + 16
	O = N
	goto b
I:
	N = 2
	goto L
J:
	L = e + 8
	goto K
m:
	P = d - 1
	o = P
	p = base.B2i32(P == 0)
	goto n
o:
	if p != 0 {
		S = c
		x = g
		goto s
	}
	q = c + 4
	goto p
q:
	m.StepsLeft = b - 1
	a2 = Fn4097(m, o, q, g)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a3 = m.G1
	if a3 == Q {
		z = o
		A = q
		B = g
		C = p
		D = Q
		goto a
	}
	R = a2
	goto r
t:
	m.StepsLeft = b
	return x
v:
	W = 1
	m.StepsLeft = b - 1
	Fn6149(m, y, W, -1)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == W {
		z = y
		A = T
		B = U
		C = V
		D = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, L, N, O, f, P, Q, R, S, T, p, q, i, z int32
	var A, U, V, W, X, Y, Z, aa, j, ab, ac, d, r, s, ad, B int32
	var ae, af, ag, ah, ai, k, aj, ak, al, am, c, l, g, t, an, ao int32
	var ap, aq, ar, as, at, C, au, av, u, aw, D, v, ax, E, ay, az int32
	var w, aA, aB, aC, aD, aE, aF, aG, aH, n, aI, aJ, aK, F, aL, e int32
	var aM, G, aN, aO, aP, aQ, H, aR, x, y, aS, aT, aU, aV, aW, aX int32
	var h, aY, aZ, a0 int32
	var I int64
	o = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	p = l0
	q = l1
	i = l2
	z = o
	A = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = o
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	r = z
	s = A
i:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(j == B) != 0 {
		goto j
	}
	e = i
k:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 2) != 0 {
		goto n
	}
	H = e
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = P
	q = T
	i = Q
	z = R
	A = S
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	m.StepsLeft = b
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = aa
	goto g
h:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	r = d
	s = d + 8
	goto i
j:
	ae = m.G1
	if ae == 2 {
		goto q
	}
	c = s
	l = p
	g = q
	t = i
r:
	an = m.G1
	if an == 2 {
		goto s
	}
	C = 0
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	u = t
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	v = l
x:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(C == E) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	w = v
b:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = m.G1
	if aL == 1 {
		x = i
		y = 0
		goto a
	}
	e = F
	goto k
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = aj
	l = ak
	g = al
	t = am
	goto r
C:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	F = 0
	goto c
s:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = at
	goto t
u:
	m.StepsLeft = b - 1
	av = Fn1940(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	u = av
	goto v
w:
	if l != 0 {
		w = l
		goto b
	}
	D = 16957783
	if g == 0 {
		w = D
		goto b
	}
	v = D
	goto x
y:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = u<<22 | -1073733627
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = g
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aB
	F = c
	goto c
l:
	m.StepsLeft = b - 1
	Fn5586(m, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aN = m.G1
	if aN == G {
		x = e
		y = G
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn5600(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		x = e
		y = 2
		goto a
	}
	H = aP
	goto o
p:
	m.G0 = r + 32
	m.StepsLeft = b
	return H
}
func Fn5641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, x, y, d, z, A, B, C, h, e, f, i, D, E int32
	var F, G, H, I, J, j, K, l, L, N, b, O, P, n, k, Q int32
	var R, o, S, p, T, q, r, s, U, V, W, X, Y, Z, g, aa int32
	var ab, ac int32
	var t, ad int64
	u = m.G1
	if u == 2 {
		goto b
	}
	h = l0
	e = l1
	f = l2
	i = l3
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = 0
e:
	K = m.G1
	l = 0
	if base.B2i32(K == l)|base.B2i32(j == l) != 0 {
		goto f
	}
	b = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	k = f
i:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
	p = b
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = z
	e = A
	f = B
	i = C
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = c
	return 0
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = J
	goto e
f:
	m.StepsLeft = c - 1
	L = Fn2338(m, e, 17936788)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		q = h
		r = f
		s = 0
		goto a
	}
	b = L
	goto g
h:
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	t = *(*int64)(unsafe.Add(a, uint32(P+152)))
	n = b + 8
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	if t != ad {
		goto m
	}
n:
	k = base.B2i32(f&-3 == 0)
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b
	*(*int64)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	goto n
j:
	m.StepsLeft = c - 1
	R = Fn5642(m, e, b, k, i)
	a = m.M
	c = m.StepsLeft
	o = 1
	S = m.G1
	if S == o {
		q = b
		r = k
		s = o
		goto a
	}
	p = R
	goto k
l:
	m.StepsLeft = c
	return p
}
func Fn5716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, P, Q, R, S, T, d, U, V, W, X, l, n, y, o, Y int32
	var Z, aa, ab, ac, ad, ae, p, af, ag, e, f, g, ah, z, ai, aj int32
	var c, ak, al, A, am, B, an, q, ao, r, h, C, i, s, D, E int32
	var t, F, G, u, H, I, v, J, K, ap, w, L, x, N, O, aq int32
	var ar, as, at, au, av, j, aw, ax, ay int32
	k = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	l = l0
	n = l1
	y = k
	o = k
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	p = k
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	f = n
	g = y
i:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(p == z) != 0 {
		goto j
	}
	c = f
k:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
	B = o
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = U
	n = X
	y = V
	o = W
	goto e
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = ae
	goto g
h:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	f = e + 12
	g = e
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn5599(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		N = f
		O = 0
		goto a
	}
	c = ai
	goto k
l:
	m.StepsLeft = b - 1
	al = Fn2338(m, l, 17940296)
	a = m.M
	b = m.StepsLeft
	A = 1
	am = m.G1
	if am == A {
		N = c
		O = A
		goto a
	}
	B = al
	goto m
n:
	q = 0
	if c == q {
		x = q
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B+24)))
	r = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	if r == 0 {
		x = q
		goto b
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C <= h {
		w = h
		goto c
	}
	if 170 < uint32(c) {
		goto o
	}
	i = c
p:
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	D = 1
	E = C - D
	t = i & E
	F = *(*int32)(unsafe.Add(a, uint32(s+t<<3)))
	if i != int32(uint32(F)>>(uint(D)%32)) {
		goto q
	}
	K = t
r:
	ap = *(*int32)(unsafe.Add(a, uint32(s+K<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ap
	w = 1
c:
	if w != 0 {
		goto s
	}
	L = h
t:
	x = L
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
o:
	i = int32(uint32(c) >> 4)
	goto p
q:
	G = t
	u = 1
	H = F
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H&1 == 0 {
		w = h
		goto c
	}
	I = 1
	v = (G + u) & E
	J = *(*int32)(unsafe.Add(a, uint32(s+v<<3)))
	if i != int32(uint32(J)>>(uint(I)%32)) {
		G = v
		u = u + I
		H = J
		goto u
	}
	K = v
	goto r
s:
	L = 6
	goto t
}
func Fn5752(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, V, W, X, Y, u, Z, aa, f, v, ab, g, ac, ad, ae int32
	var af, ag, ah, ai, j, aj, w, ak, al, d, am, an, x, h, ao, y int32
	var z, k, l, ap, n, aq, ar, as, at, au, o, av, aw, ax, e, A int32
	var B, ay, az, aA, aB, aC, aD, aE, p, aF, aG, aH, i, q, aI, C int32
	var aJ, aK, c, aL, aM, aN, D, aO, aP, E, F, r, G, aQ, H, I int32
	var J, K, aR, aS, aT, aU, aV, aW, s, aX, aY, aZ, L, N, a0, O int32
	var a1, P, Q, R, a2, a3, a4, a5, a6, a7, S, a8, a9, ba int32
	var T, bb int64
	t = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = l0
	v = t
e:
	ab = m.G1
	if ab != 0 {
		goto f
	}
	g = 0
g:
	ac = m.G1
	if ac == 2 {
		goto h
	}
	j = t
i:
	aj = m.G1
	w = 0
	if base.B2i32(aj == w)|base.B2i32(j == w) != 0 {
		goto j
	}
	d = f
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	k = d
	l = g
m:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	O = k
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = R
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	m.StepsLeft = b
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = Z
	v = aa
	goto e
f:
	g = v
	goto g
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto i
j:
	m.StepsLeft = b - 1
	ak = Fn2338(m, f, 17936788)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		P = f
		Q = g
		R = 0
		goto a
	}
	d = ak
	goto k
l:
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	T = *(*int64)(unsafe.Add(a, uint32(an+152)))
	x = d + 8
	bb = *(*int64)(unsafe.Add(a, uint32(x)))
	if T != bb {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ao = base.B2i32(h+1073741824 < 0)
	if h+1073741824 < 0 {
		goto r
	}
	y = h
s:
	z = 1
	m.StepsLeft = b
	return y<<(uint(z)%32) | z
r:
	k = ao
	l = h
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	y = g
	goto s
n:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto t
	}
	e = l
	A = n
	B = n
u:
	ay = m.G1
	if ay == 2 {
		goto v
	}
	p = n
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	i = A
	q = B
y:
	aI = m.G1
	C = 0
	if base.B2i32(aI == C)|base.B2i32(p == C) != 0 {
		goto z
	}
	c = i
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
C:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = 1
	a0 = m.G1
	if a0 == N {
		P = k
		Q = l
		R = N
		goto a
	}
	O = L
	goto o
t:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = av
	A = ax
	B = aw
	goto u
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	L = 0
	goto b
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	p = aE
	goto w
x:
	aG = *(*int32)(unsafe.Add(a, _consts[14]))
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	i = aH
	q = aG
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn2662(m, i, q, 10, 20)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = i
		K = 0
		goto c
	}
	c = aJ
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM&-253953 | 57344
	goto C
D:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	aO = m.G1
	if aO == D {
		J = c
		K = D
		goto c
	}
	goto E
F:
	E = e >> 31
	F = E ^ e - E
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = F
	H = r
	I = 1
H:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = I
	if e < 0 {
		goto I
	}
J:
	L = c
	goto b
G:
	G = r&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = G
	I = F
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = H & -8193
	goto J
p:
	m.StepsLeft = b
	return O
}
func Fn5855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, h, L, N, O, P, c, k, r, l, Q int32
	var R, S, T, U, V, W, n, X, Y, s, d, Z, t, aa, ab, o int32
	var ac, ad, u, p, q, ae, af, v, e, w, f, x, y, z, i, ag int32
	var A, ah, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, j int32
	var aq, ar, as int32
	g = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
	k = g
	r = g
	l = g
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	n = g
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	d = r
i:
	Z = m.G1
	t = 0
	if base.B2i32(Z == t)|base.B2i32(n == t) != 0 {
		goto j
	}
	o = k
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	p = o
	q = l
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	i = p
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	B = i
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = L
	k = P
	r = N
	l = O
	goto e
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W
	goto g
h:
	Y = m.G0
	s = Y - 16
	m.G0 = s
	d = s
	goto i
j:
	m.StepsLeft = b - 1
	aa = Fn2338(m, c, 17937184)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		D = k
		E = l
		F = 0
		goto b
	}
	o = aa
	goto k
l:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(o+28))))
	u = ad & 14336
	p = u
	q = base.B2i32(u != 6144)
	goto m
n:
	if q != 0 {
		B = p
		goto s
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
a:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto u
	}
v:
	z = 0
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	i = af
	goto o
c:
	switch c {
	case 0:
		e = 18598476
		goto a
	default:
	case 2:
		goto x
	case 6:
		goto y
	}
	if c&1 != 0 {
		goto z
	}
	v = 18599684
A:
	e = v
	goto a
y:
	e = 18598472
	goto a
x:
	e = 18598468
	goto a
z:
	v = 18598396
	goto A
u:
	f = w
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(f&3 == 0)&base.B2i32(x&8223 == 8194) != 0 {
		goto C
	}
	if x&31 != 28 {
		z = f
		goto w
	}
C:
	y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if y != 0 {
		f = y
		goto B
	}
	goto v
p:
	m.StepsLeft = b - 1
	Fn2311(m, i, 16941562, d)
	a = m.M
	b = m.StepsLeft
	A = 1
	ah = m.G1
	if ah == A {
		D = i
		E = q
		F = A
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = d + 16
	if B == 2048 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
D:
	C = 6
	goto E
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aa, ab, ac, ad, ae, f, af, ag, ah, ai, d, r, s, t, aj int32
	var ak, al, am, an, ao, ap, e, aq, F, G, ar, as, at, au, av, u int32
	var aw, ax, ay, g, v, H, az, aA, aB, aC, aD, aE, aF, I, aG, aH int32
	var w, aI, J, K, aJ, aK, L, aL, aM, aN, aO, aP, aQ, aR, x, aS int32
	var aT, aU, N, aV, c, aW, O, aX, aY, P, aZ, a0, Q, a1, a2, h int32
	var a3, R, a4, a5, a6, a7, a8, y, a9, ba, bb, z, A, S, bc, bd int32
	var be, bf, bg, bh, bi, B, bj, bk, i, j, k, bl, T, bm, bn, U int32
	var bo, l, bp, C, bq, br, V, bs, W, X, bt, bu, bv, bw, bx, by int32
	var D, bz, bA, bB, Y, bC, Z, bD, n, o, p, bE, bF, bG, bH, bI int32
	var bJ, q, bK, bL, bM int32
	E = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	t = E
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	e = E
h:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(e == F) != 0 {
		goto i
	}
	c = t
j:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
l:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto m
	}
	Q = d
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	h = Q
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 3) != 0 {
		goto q
	}
	Z = h
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = af
	r = ai
	s = ag
	t = ah
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto h
i:
	G = 0
	ar = m.G1
	if ar == 2 {
		goto t
	}
	g = 16927655
	v = 26
	H = G
u:
	az = m.G1
	if az == 2 {
		goto v
	}
	I = G
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	w = H
y:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(I == J) != 0 {
		goto z
	}
	L = g
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		n = d
		o = t
		p = 0
		goto a
	}
	c = N
	goto j
t:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	g = aw
	v = ax
	H = ay
	goto u
C:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	N = 0
	goto b
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = aF
	goto w
x:
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aH
	goto y
z:
	K = 0
	m.StepsLeft = b - 1
	aJ = Fn5245(m, w, g, v, K)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto C
	}
	L = aJ
	goto A
B:
	N = L
	goto b
k:
	m.StepsLeft = b - 1
	Fn5937(m, d, r, s, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aX = m.G1
	if aX == O {
		n = d
		o = c
		p = O
		goto a
	}
	goto l
m:
	P = 1
	m.StepsLeft = b - 1
	aZ = Fn5258(m, c, 16927645, P)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == P {
		n = d
		o = c
		p = 2
		goto a
	}
	Q = aZ
	goto n
o:
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	h = a2
	goto p
q:
	R = 0
	a4 = m.G1
	if a4 == 2 {
		goto D
	}
	z = h
	A = c
	S = R
E:
	bc = m.G1
	if bc == 2 {
		goto F
	}
	B = R
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	j = A
	k = S
I:
	bl = m.G1
	T = 0
	if base.B2i32(bl == T)|base.B2i32(B == T) != 0 {
		goto J
	}
	U = j
K:
	bo = m.G1
	if bo != 0 {
		goto L
	}
	l = k + 12
M:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
	V = l
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		n = h
		o = c
		p = 3
		goto a
	}
	Z = Y
	goto r
D:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = a9
	A = bb
	S = ba
	goto E
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = X
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	Y = 0
	goto c
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	B = bi
	goto G
H:
	bk = m.G0
	i = bk - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	j = i + 12
	k = i
	goto I
J:
	m.StepsLeft = b - 1
	bm = Fn5289(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		W = j
		X = 0
		goto d
	}
	U = bm
	goto K
L:
	l = U
	goto M
N:
	C = 1
	m.StepsLeft = b - 1
	bq = Fn4062(m, C, l, z)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == C {
		W = l
		X = C
		goto d
	}
	V = bq
	goto O
P:
	m.G0 = k + 16
	Y = V
	goto c
s:
	m.StepsLeft = b
	return Z
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, B, C, D, E, c, F, G, H, I, J, K, f, k, g int32
	var l, r, s, L, N, O, P, Q, R, S, n, T, U, d, h, i int32
	var o, V, t, u, W, X, p, Y, Z, q, aa, ab, v, ac, w, ad int32
	var x, y, z, ae, af, ag, ah, ai, aj, e, ak, al, am int32
	j = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l0
	k = l1
	g = l2
	l = l3
	r = j
	s = j
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	n = j
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	h = k
	i = r
	o = s
g:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(n == t) != 0 {
		goto h
	}
	p = h
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	q = g
k:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
	w = f
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 24
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = F
	k = K
	g = G
	l = H
	r = I
	s = J
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 24
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	n = S
	goto e
f:
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	h = d + 12
	i = d
	o = d + 8
	goto g
h:
	u = 1
	m.StepsLeft = b - 1
	W = Fn5943(m, u, h, o, g, l)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == u {
		x = h
		y = g
		z = 0
		goto a
	}
	p = W
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = Z
	goto k
l:
	m.StepsLeft = b - 1
	ab = Fn5944(m, q, f, p)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		x = p
		y = q
		z = v
		goto a
	}
	w = ab
	goto m
n:
	m.G0 = i + 16
	m.StepsLeft = b
	return w
}
func Fn5988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, v, e, f, w, x, y, g, l, H, z, h, i, c, A, I int32
	var n, o, p, B, C, D, q, E, r, s, J, t, u, j, k, F int32
	var G int32
	d = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if v == d {
		h = l0
		i = d
		c = l0
		goto a
	}
	e = l0 + 1
	f = v
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&255 != 32 {
		goto d
	}
e:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	x = e + 1
	if w != 0 {
		e = x
		f = w
		goto c
	}
	h = l0
	i = d
	c = x - 1
a:
	A = 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*int8)(unsafe.Add(b, uint32(I)+uint32(_consts[49]))))
	if n == -1 {
		goto f
	}
	if 10 <= n {
		u = A
		j = c
		k = d
		goto b
	}
	o = 0
	p = n
	B = c
	C = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	q = p + o*10
	if uint32(q) < uint32(p) {
		goto h
	}
	E = C
i:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(o)*10)>>32)) != 0 {
		goto j
	}
	r = E
k:
	s = B + 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	t = int32(*(*int8)(unsafe.Add(b, uint32(J)+uint32(_consts[49]))))
	if t == -1 {
		goto l
	}
	if t < 10 {
		o = q
		p = t
		B = s
		C = r
		goto g
	}
l:
	u = base.B2i32(r == 0)
	j = s
	k = q
b:
	if l1 != 0 {
		goto m
	}
n:
	if u == 0 {
		goto o
	}
	if i != 0 {
		goto p
	}
	G = k
q:
	m.StepsLeft = a
	return G
r:
	switch f&255 - 43 {
	case 0:
		y = e
		goto s
	default:
	case 2:
		goto t
	}
	y = e - 1
s:
	g = y
	l = 0
u:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H != 48 {
		h = l0
		i = l
		c = g
		goto a
	}
	z = g + 1
	h = z
	i = l
	c = z
	goto a
d:
	if uint32(base.I32_extend8_s(f)-14) < 4294967291 {
		goto r
	}
	goto e
t:
	g = e
	l = 1
	goto u
f:
	u = A
	j = c
	k = d
	goto b
h:
	E = D
	goto i
j:
	r = D
	goto k
m:
	if j == c {
		goto v
	}
	F = j
w:
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto n
v:
	F = h
	goto w
o:
	*(*int32)(unsafe.Add(b, _consts[22])) = 68
	m.StepsLeft = a
	return -1
p:
	G = 0 - k
	goto q
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, d, B, C, D, E, e, f, g, o, F int32
	var G, H, I, J, K, L, k, N, O, l, c, P, p, Q, R, h int32
	var S, T, q, U, r, V, i, s, t, u, v, W, X, Y, Z, aa int32
	var ab, j, ac, ad, ae int32
	n = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	e = l0
	f = l1
	g = l2
	o = n
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	k = n
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	c = o
g:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(k == p) != 0 {
		goto h
	}
	h = e
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	r = h
k:
	V = m.G1
	if V == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = B
	f = E
	g = C
	o = D
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = L
	goto e
f:
	O = m.G0
	l = O - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2
	c = l
	goto g
h:
	m.StepsLeft = b - 1
	Q = Fn6042(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		u = e
		v = 0
		goto a
	}
	h = Q
	goto i
j:
	m.StepsLeft = b - 1
	T = Fn6030(m, h)
	a = m.M
	b = m.StepsLeft
	q = 1
	U = m.G1
	if U == q {
		u = h
		v = q
		goto a
	}
	r = T
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 3659
	if g != 0 {
		goto n
	}
	s = 2249
o:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = s
	if f != 0 {
		goto p
	}
	t = 3652
q:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = t
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	goto m
n:
	s = g
	goto o
p:
	t = f
	goto q
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ag, ah, ai, aj, ak, v, al, am, an, e, w, j, ao, ap, aq int32
	var ar, as, at, au, k, av, x, aw, y, N, O, P, ax, ay, Q, g int32
	var az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, c, R, S, z, A int32
	var aJ, aK, aL, aM, aN, aO, aP, l, aQ, T, n, o, aR, U, aS, V int32
	var aT, aU, d, aV, p, B, q, r, aW, W, X, s, t, aX, Y, aY int32
	var aZ, Z, a0, aa, C, a1, a2, ab, a3, ac, ad, D, E, a4, a5, a6 int32
	var a7, ae, f, a8, F, G, H, I, J, a9, ba, bb, bc, bd, be, i int32
	var bf, bg, bh, bi, bj, af, bk, bl, bm, bn, bo, K, bp, bq, br, bs int32
	var bt, bu, L, bv, bw, bx int32
	u = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	e = l0
	w = l1
	j = l2
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	k = u
j:
	av = m.G1
	if av != 0 {
		goto k
	}
	x = base.B2i32(e == 0)
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	O = x
	P = u
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
p:
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(k == Q) != 0 {
		goto q
	}
c:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
b:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	am = *(*int32)(unsafe.Add(a, uint32(v)+4))
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e = al
	w = am
	j = an
	goto h
d:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = K
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	m.StepsLeft = b
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto j
k:
	x = u
	goto l
m:
	if x != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	N = y & 31
	if N == 27 {
		goto b
	}
	if y&2048 != 0 {
		goto b
	}
	O = y
	P = base.B2i32(N != 5)
	goto n
o:
	if P != 0 {
		goto c
	}
	if O&49152 == 0 {
		goto c
	}
	goto p
q:
	g = 0
	az = m.G1
	if az == 2 {
		goto x
	}
	c = e
	R = g
	S = g
	z = g
	A = g
y:
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	l = g
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	n = R
	o = S
C:
	aR = m.G1
	if o != 0 {
		goto D
	}
	U = 1
E:
	if U == 0 {
		f = n
		goto a
	}
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(l == V) != 0 {
		goto F
	}
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	p = n
	B = o
	q = z
	r = A
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	s = p
	t = B
K:
	aX = m.G1
	if t != 0 {
		goto L
	}
	Y = 1
M:
	if Y != 0 {
		goto N
	}
	C = s
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	ac = C
	ad = t
Q:
	D = ac
	E = ad
R:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
T:
	a6 = m.G1
	if a6 == 0 {
		goto U
	}
	ae = D
V:
	f = ae
a:
	a8 = m.G1
	if a8 == 0 {
		goto W
	}
f:
	bi = m.G1
	if bi == 1 {
		K = 0
		goto d
	}
	goto c
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aE
	R = aI
	S = aF
	z = aH
	A = aG
	goto y
e:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = J
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	goto f
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto A
B:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	n = T
	o = base.B2i32(T&1074321408 == 0)
	goto C
D:
	U = aR
	goto E
F:
	m.StepsLeft = b - 1
	Fn5221(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = n
		G = o
		H = z
		I = A
		J = 0
		goto e
	}
	goto G
H:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		f = d
		goto a
	}
	if d&1073745920 == 0 {
		f = d
		goto a
	}
	if c == 0 {
		f = d
		goto a
	}
	if c&3 != 0 {
		f = d
		goto a
	}
	if d&31 == 27 {
		f = d
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = d
	B = 1
	q = base.B2i32(uint32(d&532676608) < 12582912)
	r = aV
	goto I
J:
	if q != 0 {
		D = p
		E = B
		goto R
	}
	W = 127
	X = int32(uint32(p)>>22) & W
	s = X
	t = base.B2i32(X != W)
	goto K
L:
	Y = aX
	goto M
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto X
	}
	aa = s
Y:
	C = aa
	goto O
X:
	m.StepsLeft = b - 1
	aZ = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a0 = m.G1
	if a0 == Z {
		F = s
		G = t
		H = q
		I = r
		J = Z
		goto e
	}
	aa = aZ
	goto Y
P:
	m.StepsLeft = b - 1
	a2 = Fn1951(m, C)
	a = m.M
	b = m.StepsLeft
	ab = a2 + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ab
	ad = a3
	goto Q
S:
	m.StepsLeft = b - 1
	Fn5213(m, c, r, 0, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		F = D
		G = E
		H = q
		I = r
		J = 2
		goto e
	}
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = a7
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto f
r:
	m.StepsLeft = b - 1
	Fn6063(m, e, w, j)
	a = m.M
	b = m.StepsLeft
	af = 1
	bk = m.G1
	if bk == af {
		K = af
		goto d
	}
	goto s
t:
	m.StepsLeft = b
	return j
u:
	m.StepsLeft = b - 1
	Fn2415(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		K = 2
		goto d
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, au, av, aw, ax, ay, l, az, aA, aB, aC, r, h, J, K, aD int32
	var aE, aF, aG, aH, aI, aJ, L, aK, aL, N, O, d, c, s, aM, aN int32
	var t, aO, u, aP, P, e, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY int32
	var aZ, a0, v, Q, R, S, T, U, a1, a2, a3, a4, a5, a6, a7, V int32
	var a8, W, X, a9, ba, i, Y, j, k, bb, bc, Z, aa, bd, be, w int32
	var ab, bf, x, y, z, bg, bh, ac, bi, ad, A, B, bj, ae, bk, bl int32
	var bm, bn, bo, bp, bq, br, af, bs, ag, bt, bu, bv, bw, bx, by, g int32
	var bz, bA, bB, bC, bD, C, ah, n, D, ai, aj, E, ak, al, F, am int32
	var an, G, ao, ap, bE, o, bF, aq, H, bG, ar, bH, bI, bJ, I, bK int32
	var as, at, bL, bM, bN, bO, bP, bQ, bR, p, bS, bT, bU int32
	_ = bk
	q = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	r = l0
	h = l1
	J = q
	K = q
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	L = q
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	d = r
	c = J
	s = K
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	t = s
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	u = t
q:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(L == P) != 0 {
		goto r
	}
c:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	I = d
d:
	bK = m.G1
	if bK != 0 {
		goto t
	}
	as = 0
u:
	at = as
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	r = az
	h = aA
	J = aC
	K = aB
	goto i
x:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	L = aJ
	goto k
l:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(r+20)))
	d = O
	c = N
	s = base.B2i32(O == 0)
	goto m
n:
	if s != 0 {
		I = d
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	t = aN
	goto o
p:
	if t != 0 {
		goto c
	}
	u = c + 8
	goto q
r:
	e = 0
	aQ = m.G1
	if aQ == 2 {
		goto y
	}
	v = u
	Q = e
	R = e
	S = e
	T = e
	U = e
z:
	a1 = m.G1
	if a1 == 2 {
		goto A
	}
	V = e
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	i = Q
	Y = R
	j = T
	k = U
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	x = i
	y = Y
	z = k
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	A = y
	B = S
H:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(V == ae) != 0 {
		goto I
	}
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
e:
	bq = m.G1
	if bq == 0 {
		goto L
	}
a:
	br = m.G1
	if br == 0 {
		goto M
	}
f:
	bC = m.G1
	if bC == 1 {
		goto x
	}
	goto c
y:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = aV
	Q = aW
	R = aX
	S = a0
	T = aY
	U = aZ
	goto z
N:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	goto f
A:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	V = a7
	goto B
C:
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	X = W + 32
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
	i = ba
	Y = X
	j = W
	k = a9
	goto D
E:
	if i == 0 {
		goto O
	}
	if i != k {
		w = i
		goto b
	}
	goto a
b:
	ab = j + 45
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	x = w
	y = base.B2i32(bf != 1)
	z = ab
	goto F
P:
	aa = Z + 12
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if k == bd {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = be
	goto b
O:
	bc = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	if Z != 0 {
		goto P
	}
	if k != 0 {
		w = 0
		goto b
	}
	goto a
G:
	if y != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = bh + 28
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[50]))) = 0
	A = ad + 88
	B = ac
	goto H
I:
	m.StepsLeft = b - 1
	bk = Fn7107(m, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto N
	}
	goto J
K:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	m.StepsLeft = b - 1
	Fn5658(m, bo+80)
	a = m.M
	b = m.StepsLeft
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bp != 0 {
		goto Q
	}
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(j+32))) = x
	goto a
M:
	af = j + 36
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bs + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	goto f
s:
	C = 0
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= C {
		o = C
		goto g
	}
	if 170 < uint32(h) {
		goto R
	}
	n = h
S:
	D = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ai = 1
	aj = ah - ai
	E = n & aj
	ak = *(*int32)(unsafe.Add(a, uint32(D+E<<3)))
	if n != int32(uint32(ak)>>(uint(ai)%32)) {
		goto T
	}
	ap = E
U:
	bE = *(*int32)(unsafe.Add(a, uint32(D+ap<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bE
	o = 1
g:
	bF = *(*int32)(unsafe.Add(a, _consts[18]))
	if bF == 0 {
		goto V
	}
W:
	bI = base.B2i32(o == 0)
	if o == 0 {
		I = bI
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = bJ
	goto v
R:
	n = int32(uint32(h) >> 4)
	goto S
T:
	al = E
	F = 1
	am = ak
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am&1 == 0 {
		o = C
		goto g
	}
	an = 1
	G = (al + F) & aj
	ao = *(*int32)(unsafe.Add(a, uint32(D+G<<3)))
	if n != int32(uint32(ao)>>(uint(an)%32)) {
		al = G
		F = F + an
		am = ao
		goto X
	}
	ap = G
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	H = aq + 36
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = bG - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ar
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH == 0 {
		goto Y
	}
Z:
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(aq+32))) = 0
	goto Z
t:
	as = I
	goto u
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return at
}
func Fn6106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, D, E, F, G, H, e, I, J, K, L, f, c, g, v, N int32
	var O, P, Q, R, S, T, h, U, V, w, d, W, x, X, Y, Z int32
	var aa, ab, y, z, ac, ad, A, ae, l, af, n, ag, ah, ai, aj, ak int32
	var al, i, am, an, ao, ap, o, p, q, r, aq, ar, as, at, au, av int32
	var aw, ax, B, C, ay, az, aA, aB, aC, aD, aE, aF, aG, j, aH, aI int32
	var aJ, aK, aL, s, t, aM, aN, aO, aP, aQ, aR, k, aS, aT, aU int32
	_ = ay
	u = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	f = l0
	c = l1
	g = l2
	v = u
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	h = u
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	d = v
h:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(h == x) != 0 {
		goto i
	}
j:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+172))))
	y = base.B2i32(ab&1 == 0)
l:
	if y != 0 {
		goto m
	}
	z = 1
n:
	if z != 0 {
		goto o
	}
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = I
	c = L
	g = J
	v = K
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = t
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = b
	return
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto f
g:
	V = m.G0
	w = V - 16
	m.G0 = w
	d = w
	goto h
i:
	m.StepsLeft = b - 1
	Fn6075(m, f, c, g)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		s = c
		t = 0
		goto a
	}
	goto j
k:
	y = g
	goto l
m:
	z = Y
	goto n
o:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	l = c
t:
	af = m.G1
	if af == 0 {
		goto u
	}
	n = l
v:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	goto p
s:
	m.StepsLeft = b - 1
	ad = Fn5587(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ae = m.G1
	if ae == A {
		s = c
		t = A
		goto a
	}
	l = ad
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	n = d + 12
	goto v
w:
	ah = m.G1
	if ah == 2 {
		goto y
	}
	o = f
	p = 2865
	q = 1
	r = n
z:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto A
	}
	B = 0
B:
	if base.B2i32(aq == 0)|base.B2i32(B == 0) != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		s = n
		t = 2
		goto a
	}
	goto x
y:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = am
	p = an
	q = ao
	r = ap
	goto z
E:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	goto b
A:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	B = ax
	goto B
C:
	C = 1
	m.StepsLeft = b - 1
	ay = Fn6194(m, o, p, q, r, C)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == C {
		goto E
	}
	goto D
q:
	m.G0 = d + 16
	goto r
}
func Fn6242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, A, B, C, D, E, e, F, G, H, I, d, f, r, s int32
	var J, K, L, N, O, P, Q, l, R, S, g, T, h, i, U, t int32
	var V, W, c, X, Y, Z, aa, n, o, ab, ac, u, ad, v, p, ae int32
	var w, x, y, z, af, ag, ah, ai, aj, ak, j, al, am, an int32
	k = 0
	q = 2
	A = m.G1
	if A == q {
		goto c
	}
	d = l0
	f = q
	r = k
	s = k
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = k
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	h = r
	i = s
h:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(l == t) != 0 {
		goto i
	}
	c = f
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	n = d
	o = i
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	v = c
n:
	p = v
a:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = I
	f = F
	r = G
	s = H
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	l = Q
	goto f
g:
	S = m.G0
	g = S - 16
	m.G0 = g
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	h = g
	i = g + 12
	goto h
i:
	m.StepsLeft = b - 1
	V = Fn6239(m, f, d, i)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		w = d
		x = f
		y = i
		z = 0
		goto b
	}
	c = V
	goto j
k:
	if c == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Y != 0 {
		p = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = aa
	o = Z
	goto l
p:
	p = 0
	goto a
m:
	m.StepsLeft = b - 1
	ac = Fn6167(m, c, n, o)
	a = m.M
	b = m.StepsLeft
	u = 1
	ad = m.G1
	if ad == u {
		w = n
		x = c
		y = o
		z = u
		goto b
	}
	v = ac
	goto n
o:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn6304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, c, R, S, T, U, d, j, v, w, V int32
	var W, X, Y, Z, aa, ab, k, ac, x, ad, l, ae, y, af, n, ag int32
	var z, ah, o, e, ai, A, aj, B, C, D, ak, al, am, an, ao, p int32
	var ap, aq, ar, f, q, r, as, at, au, av, aw, ax, ay, s, az, E int32
	var aA, aB, t, aC, F, aD, aE, G, H, aF, aG, aH, aI, aJ, aK, u int32
	var aL, aM, aN, aO, aP, aQ, g, aR, I, aS, J, aT, K, aU, aV, aW int32
	var aX, aY, aZ, h, a0, a1, a2 int32
	i = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	j = l1
	v = i
	w = i
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = i
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	o = v
	e = w
h:
	ai = m.G1
	if e != 0 {
		goto i
	}
	A = 1
j:
	if A != 0 {
		goto k
	}
l:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	J = d
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = R
	j = S
	v = U
	w = T
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = b
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	ad = *(*int32)(unsafe.Add(a, uint32(x+8)))
	l = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae&2 == 0 {
		goto p
	}
	z = l
q:
	ah = *(*int32)(unsafe.Add(a, uint32(z-4)))
	o = x
	e = ah
	goto h
p:
	y = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(y-4)))
	n = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag&2 == 0 {
		y = n
		goto r
	}
	z = n
	goto q
i:
	A = ai
	goto j
k:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(k == B) != 0 {
		goto s
	}
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	goto l
s:
	C = 2
	D = 0
	ak = m.G1
	if ak == C {
		goto v
	}
	f = 16826544
	q = C
	r = D
w:
	as = m.G1
	if as == 2 {
		goto x
	}
	s = D
y:
	az = m.G1
	E = 0
	if base.B2i32(az == E)|base.B2i32(s == E) != 0 {
		goto z
	}
	t = f
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
E:
	aO = m.G1
	if aO == 1 {
		K = 0
		goto a
	}
	goto t
v:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = ap
	q = aq
	r = ar
	goto w
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = H
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	goto E
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	s = ay
	goto y
z:
	m.StepsLeft = b - 1
	aA = Fn6376(m, f, q, r)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		G = f
		H = 0
		goto b
	}
	t = aA
	goto A
B:
	m.StepsLeft = b - 1
	Fn2434(m, t)
	a = m.M
	b = m.StepsLeft
	F = 1
	aD = m.G1
	if aD == F {
		G = t
		H = F
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = 0
	m.StepsLeft = b - 1
	aR = Fn6301(m, o, e, d, j, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	I = 1
	aS = m.G1
	if aS == I {
		K = I
		goto a
	}
	J = aR
	goto n
o:
	m.StepsLeft = b
	return J
}
func Fn6308(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, C, D, E, F, G, c, H, I, J, K, L, N, O, d, o int32
	var p, q, r, s, t, P, Q, R, S, T, U, V, u, W, X, v int32
	var Y, w, Z, x, aa, y, ab, ac, ad, z, g, h, i, j, k, l int32
	var n, ae, A, af, ag, B, ah, ai, aj, ak, al, am, an, e, ao, ap int32
	var aq int32
	b = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	d = l0
	o = b
	p = b
	q = b
	r = b
	s = b
	t = b
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	u = b
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	g = d
	h = o
	i = p
	j = q
	k = r
	l = s
	n = t
f:
	ae = m.G1
	A = 0
	if base.B2i32(ae == A)|base.B2i32(u == A) != 0 {
		goto g
	}
	B = g
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 28
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = H
	o = O
	p = I
	q = J
	r = K
	s = L
	t = N
	goto b
j:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 28
	m.StepsLeft = f
	return 0
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = V
	goto d
e:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 4
	Y = *(*int32)(unsafe.Add(a, uint32(d+v)))
	w = 8
	Z = *(*int32)(unsafe.Add(a, uint32(d+w)))
	x = 12
	aa = *(*int32)(unsafe.Add(a, uint32(d+x)))
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = *(*int32)(unsafe.Add(a, uint32(y+w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+x)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ad != 0 {
		goto k
	}
	z = 1
l:
	g = z
	h = ac
	i = X
	j = Y
	k = Z
	l = aa
	n = y
	goto f
k:
	z = v
	goto l
g:
	m.StepsLeft = f - 1
	af = Fn6293(m, n, i, j, k, l, g, h)
	a = m.M
	f = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto j
	}
	B = af
	goto h
i:
	m.StepsLeft = f
	return B
}
func Fn6344(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, O, P, Q, R, S, f, T, U, V, W, c, x, o, p, X int32
	var Y, Z, aa, ab, ac, ad, g, ae, af, y, d, ag, z, ah, ai, aj int32
	var ak, al, A, am, an, h, q, ao, ap, aq, ar, as, at, au, av, B int32
	var aw, ax, C, ay, az, aA, aB, aC, aD, aE, D, aF, aG, aH, E, aI int32
	var i, aJ, aK, j, aL, aM, aN, aO, aP, aQ, F, aR, aS, k, r, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, G, a1, a2, H, a3, a4, a5, a6, a7 int32
	var a8, a9, I, ba, bb, bc, J, K, bd, s, be, l, bf, L, bg, bh int32
	var N, bi, t, u, v, w, bj, bk, bl, bm, bn, bo, n, bp, bq, br int32
	e = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	x = e
	o = e
	p = e
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	g = e
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	d = x
i:
	ag = m.G1
	z = 0
	if base.B2i32(ag == z)|base.B2i32(g == z) != 0 {
		goto j
	}
	i = o
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	j = p
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	s = c
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	l = s
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	N = l
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = T
	x = U
	o = W
	p = V
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = w
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	m.StepsLeft = b
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad
	goto g
h:
	af = m.G0
	y = af - 16
	m.G0 = y
	d = y
	goto i
j:
	ah = m.G1
	if ah == 2 {
		goto u
	}
	h = c
	q = 3473
v:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto w
	}
	B = 0
x:
	if base.B2i32(ao == 0)|base.B2i32(B == 0) != 0 {
		goto y
	}
	C = h
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		t = c
		u = o
		v = p
		w = 0
		goto a
	}
	i = E
	goto k
u:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = am
	q = an
	goto v
B:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	E = 0
	goto b
w:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	B = av
	goto x
y:
	m.StepsLeft = b - 1
	aw = Fn6053(m, h, q, 2)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto B
	}
	C = aw
	goto z
A:
	E = C
	goto b
l:
	aK = *(*int32)(unsafe.Add(a, _consts[51]))
	j = aK
	goto m
n:
	aM = m.G1
	if aM == 2 {
		goto C
	}
	k = c
	r = j
D:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto E
	}
	G = 0
F:
	if base.B2i32(aT == 0)|base.B2i32(G == 0) != 0 {
		goto G
	}
	H = k
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = 1
	bd = m.G1
	if bd == K {
		t = c
		u = i
		v = j
		w = K
		goto a
	}
	s = J
	goto o
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = aR
	r = aS
	goto D
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	J = 0
	goto c
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	G = a0
	goto F
G:
	m.StepsLeft = b - 1
	a1 = Fn6053(m, k, r, 2)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto J
	}
	H = a1
	goto H
I:
	J = H
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	l = d + 12
	goto q
r:
	L = 1
	m.StepsLeft = b - 1
	bg = Fn5158(m, L, l, i)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == L {
		t = l
		u = i
		v = j
		w = 2
		goto a
	}
	N = bg
	goto s
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return N
}
func Fn6377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, x, y, z, A, j, B, C, D, e, o, p, E, F, G int32
	var H, I, J, K, q, L, k, d, r, s, N, f, O, P, Q, g int32
	var h, l, i, R, t, S, T, u, v, U, V, W, X, Y, Z, aa int32
	var n, ab, ac, ad int32
	c = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	e = l0
	o = c
	p = c
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	q = c
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	k = o
	d = p
	r = c
	s = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	l = k
	i = d
j:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(q == t) != 0 {
		goto k
	}
	u = i
l:
	v = u
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = B
	o = D
	p = C
	goto d
o:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 12
	m.StepsLeft = b
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = K
	goto f
g:
	k = 16820781
	d = 2
	r = 16821140
	s = e - 1
	goto h
i:
	switch s {
	case 0:
		f = r
		goto a
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		g = k
		h = d
	default:
		v = d
		goto m
	}
b:
	l = g
	i = h
	goto j
a:
	if l1 != 10 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	P = *(*int32)(unsafe.Add(a, uint32(O+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	g = f
	h = Q
	goto b
p:
	f = 16834948
	goto a
r:
	g = 16847707
	h = d
	goto b
q:
	f = 16783516
	goto a
s:
	g = f
	h = l1
	goto b
k:
	m.StepsLeft = b - 1
	S = Fn6376(m, l, i, e)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto o
	}
	u = S
	goto l
n:
	m.StepsLeft = b
	return v
}
func Fn6381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, N, O, P, Q, R, g, S, T, U, c, d, v, V, W, X int32
	var Y, Z, aa, ab, w, ac, ad, e, h, x, y, i, z, f, j, A int32
	var B, k, C, D, l, E, F, n, G, H, ae, o, p, I, J, af int32
	var K, q, r, ag, ah, s, ai, L, aj, ak, al, am, an, ao, ap, aq int32
	var t, ar, as, at int32
	u = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	c = l0
	d = l1
	v = u
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	w = u
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	q = c
	r = v
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	s = q
k:
	ai = m.G1
	L = 0
	if base.B2i32(ai == L)|base.B2i32(w == L) != 0 {
		goto l
	}
b:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = S
	d = T
	v = U
	goto e
n:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = ab
	goto g
h:
	ad = m.G0
	e = ad - 16
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	h = l2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 12
	y = *(*int32)(unsafe.Add(a, uint32(h+x)))
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z <= i {
		o = i
		goto c
	}
	if 170 < uint32(c) {
		goto p
	}
	f = c
q:
	j = *(*int32)(unsafe.Add(a, uint32(y+12)))
	A = 1
	B = z - A
	k = f & B
	C = *(*int32)(unsafe.Add(a, uint32(j+k<<3)))
	if f != int32(uint32(C)>>(uint(A)%32)) {
		goto r
	}
	H = k
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j+H<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ae
	o = 1
c:
	if o != 0 {
		goto t
	}
u:
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if I != 0 {
		h = I
		goto o
	}
a:
	K = 0
v:
	q = base.B2i32(d == K)
	r = e
	goto i
w:
	J = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if J == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af&15 != 7 {
		K = p
		goto v
	}
	goto a
p:
	f = int32(uint32(c) >> 4)
	goto q
r:
	D = k
	l = 1
	E = C
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&1 == 0 {
		o = i
		goto c
	}
	F = 1
	n = (D + l) & B
	G = *(*int32)(unsafe.Add(a, uint32(j+n<<3)))
	if f != int32(uint32(G)>>(uint(F)%32)) {
		D = n
		l = l + F
		E = G
		goto x
	}
	H = n
	goto s
t:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto w
	}
	goto u
j:
	if q != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	s = ah
	goto k
l:
	m.StepsLeft = b - 1
	Fn6227(m, d, s)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto n
	}
	goto b
m:
	m.G0 = r + 16
	m.StepsLeft = b
	return 0
}
func Fn6404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, E, F, G, d, H, I, J, K, q, e, c, r, L int32
	var N, O, P, Q, R, S, i, T, j, U, V, k, l, s, W, X int32
	var f, n, Y, t, Z, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj int32
	var ak, al, am, an, u, ao, ap, v, aq, ar, as, at, au, av, w, aw int32
	var ax, ay, az, aA, x, aB, o, aC, y, aD, aE, z, aF, A, B, aG int32
	var aH, aI, aJ, aK, aL, h, aM, aN, aO int32
	p = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	q = l0
	e = l1
	c = l2
	r = p
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = p
g:
	T = m.G1
	if T != 0 {
		goto h
	}
	j = base.B2i32(c == 2)
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	f = j
	n = r
k:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(i == t) != 0 {
		goto l
	}
	o = c
m:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
a:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = H
	e = K
	c = I
	r = J
	goto e
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = B
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	m.StepsLeft = b
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	i = S
	goto g
h:
	j = q
	goto i
j:
	if j != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	k = V + 8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 28
	s = l + 32
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	f = k
	n = W
	goto k
l:
	Z = m.G1
	if Z == 2 {
		goto r
	}
	g = c
s:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto t
	}
	u = 0
u:
	if base.B2i32(ag == 0)|base.B2i32(u == 0) != 0 {
		goto v
	}
	v = g
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = m.G1
	if aB == 1 {
		A = c
		B = 0
		goto b
	}
	o = x
	goto m
r:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = af
	goto s
y:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + w
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + w
	x = 0
	goto c
t:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	u = an
	goto u
v:
	m.StepsLeft = b - 1
	ao = Fn4071(m, g, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto y
	}
	v = ao
	goto w
x:
	x = v
	goto c
n:
	m.StepsLeft = b - 1
	Fn2848(m, o, 3779, e)
	a = m.M
	b = m.StepsLeft
	y = 1
	aD = m.G1
	if aD == y {
		A = o
		B = y
		goto b
	}
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(z+4))) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = z - 28
	goto a
q:
	m.StepsLeft = b
	return e
}
func Fn6406(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, v, w, d, x, y, z, A, B, C, D int32
	var E, f, F, G, H, I, J, K, L, g, N, O, P, Q, R, S int32
	var T, h, U, V, c, W, i, j, X, Y, k, Z, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, n, ak, o, al, am, an, ao, ap, aq int32
	var p, ar, as, at, au, av int32
	e = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	d = l0
c:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(x == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
	o = d
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto c
i:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + p
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + p
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = E
	goto e
f:
	F = m.G1
	if F == 2 {
		goto j
	}
	g = e
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	h = e
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	c = g
o:
	W = m.G1
	i = 0
	if base.B2i32(W == i)|base.B2i32(h == i) != 0 {
		goto p
	}
	k = c
q:
	Z = m.G1
	if Z == 0 {
		n = k
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = m.G1
	if ak == 1 {
		goto i
	}
	o = n
	goto g
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto k
r:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + l
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + l
	n = 0
	goto a
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto m
n:
	V = *(*int32)(unsafe.Add(a, _consts[52]))
	c = V
	goto o
p:
	j = 1
	m.StepsLeft = b - 1
	X = Fn4359(m, c, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == j {
		goto r
	}
	k = X
	goto q
h:
	m.StepsLeft = b
	return o
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, w, x, y, z, A, b, B, C, D, E, F, G, H, I, g int32
	var h, d, i, p, q, r, s, J, K, L, N, O, P, Q, t, R int32
	var S, T, U, V, W, j, k, l, n, o, X, u, Y, Z, v, aa int32
	var ab, ac, ad, ae, af, ag, c, ah, ai, aj int32
	f = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	p = f
	q = f
	r = f
	s = f
b:
	J = m.G1
	if J == 2 {
		goto c
	}
	t = f
d:
	R = m.G1
	if R == 0 {
		goto e
	}
	j = d
	k = p
	l = q
	n = r
	o = s
f:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(t == u) != 0 {
		goto g
	}
	v = g
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 32
	A = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = B
	h = C
	d = D
	i = E
	p = I
	q = F
	r = G
	s = H
	goto b
j:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 32
	m.StepsLeft = e
	return 0
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	t = Q
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = W
	k = V
	l = S
	n = T
	o = U
	goto f
g:
	m.StepsLeft = e - 1
	Y = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, k, j)
	a = m.M
	e = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	v = Y
	goto h
i:
	m.StepsLeft = e
	return v
}
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, J, K, L, N, e, O, P, Q, R, f, d, k, l, S int32
	var T, U, V, W, X, Y, g, Z, aa, w, ab, ac, x, ad, ae, af int32
	var ag, h, ah, y, z, ai, aj, c, ak, A, al, am, an, ao, ap, n int32
	var aq, ar, as, i, o, B, at, au, av, aw, ax, ay, az, C, aA, aB int32
	var p, aC, D, aD, aE, E, aF, aG, aH, aI, aJ, aK, aL, q, aM, aN int32
	var aO, F, G, aP, r, aQ, aR, aS, H, aT, s, t, u, aU, aV, aW int32
	var aX, aY, aZ, j, a0, a1, a2 int32
	v = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	f = l0
	d = l1
	k = l2
	l = l3
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	g = v
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	w = v
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	h = f
k:
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(g == y) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	c = h
b:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	r = d
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 2) != 0 {
		goto q
	}
	H = c
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = O
	d = P
	k = Q
	l = R
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Y
	goto g
h:
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	w = aa
	goto i
j:
	if w != 0 {
		c = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	x = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(x+16)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	if ad == af {
		c = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	h = ag
	goto k
l:
	z = 0
	m.StepsLeft = b - 1
	Fn2311(m, h, 16808147, z)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		s = h
		t = d
		u = z
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = 0
	al = m.G1
	if al == 2 {
		goto t
	}
	i = d
	o = k
	B = A
u:
	at = m.G1
	if at == 2 {
		goto v
	}
	C = A
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	p = B
y:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(C == D) != 0 {
		goto z
	}
	E = i
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = 1
	aP = m.G1
	if aP == G {
		s = c
		t = d
		u = G
		goto a
	}
	r = F
	goto p
t:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = aq
	o = ar
	B = as
	goto u
C:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	F = 0
	goto c
v:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	C = az
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	p = aB
	goto y
z:
	m.StepsLeft = b - 1
	aD = Fn1389(m, p, i, o)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto C
	}
	E = aD
	goto A
B:
	F = E
	goto c
q:
	m.StepsLeft = b - 1
	aR = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		s = c
		t = r
		u = 2
		goto a
	}
	H = aR
	goto r
s:
	m.StepsLeft = b
	return H
}
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, I, J, K, L, d, N, O, P, Q, R, g, t, c, j int32
	var k, S, T, U, V, W, X, Y, l, Z, aa, h, ab, ac, u, v int32
	var ad, w, x, ae, i, n, af, y, z, ag, ah, e, o, ai, aj, ak int32
	var al, p, q, r, am, an, A, ao, B, ap, C, D, E, F, G, aq int32
	var ar, as, at, au, av, f, aw, ax, ay int32
	s = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	g = l0
	t = l1
	c = l2
	j = l3
	k = s
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	l = s
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	h = t
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	i = g
	n = h
j:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(l == y) != 0 {
		goto k
	}
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	e = i
	o = n
a:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	p = o
	q = c
	r = k
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	B = e
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = N
	t = O
	c = P
	j = Q
	k = R
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = G
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 20
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto f
g:
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	h = aa
	goto h
i:
	if h != 0 {
		e = g
		o = h
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	u = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	v = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(u+16)))
	w = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	x = base.B2i32(v == w)
	if v == w {
		e = g
		o = x
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	i = ae
	n = x
	goto j
k:
	z = 0
	m.StepsLeft = b - 1
	Fn2311(m, i, 16808147, z)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		C = i
		D = n
		E = c
		F = k
		G = z
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = aj
	q = al
	r = ak
	goto o
p:
	m.StepsLeft = b - 1
	an = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, p, r, q)
	a = m.M
	b = m.StepsLeft
	A = 1
	ao = m.G1
	if ao == A {
		C = e
		D = p
		E = q
		F = r
		G = A
		goto b
	}
	B = an
	goto q
r:
	m.StepsLeft = b
	return B
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, x, y, z, A, B, b, C, D, E, F, G, H, I, J, g int32
	var p, c, h, q, r, s, t, K, L, N, O, P, Q, R, u, S int32
	var T, U, V, W, X, Y, i, j, k, l, n, o, Z, v, aa, ab int32
	var w, ac, ad, ae, af, ag, ah, ai, d, aj, ak, al int32
	f = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	g = l0
	p = l1
	c = l2
	h = l3
	q = f
	r = f
	s = f
	t = f
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	u = f
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	i = p
	j = c
	k = q
	l = r
	n = s
	o = t
f:
	Z = m.G1
	v = 0
	if base.B2i32(Z == v)|base.B2i32(u == v) != 0 {
		goto g
	}
	w = g
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 32
	B = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = C
	p = D
	c = E
	h = F
	q = J
	r = G
	s = H
	t = I
	goto b
j:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 32
	m.StepsLeft = e
	return 0
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = R
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = T
	j = Y
	k = X
	l = U
	n = V
	o = W
	goto f
g:
	m.StepsLeft = e - 1
	aa = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, k, j)
	a = m.M
	e = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto j
	}
	w = aa
	goto h
i:
	m.StepsLeft = e
	return w
}
func Fn6578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, c, G, H, I, J, K, e, f, s, t int32
	var u, L, N, O, P, Q, R, S, k, T, U, l, V, g, h, n int32
	var W, v, o, X, Y, i, Z, p, aa, w, q, ab, x, r, ac, ad int32
	var ae, y, z, A, af, ag, ah, ai, aj, ak, d, al, am, an int32
	_ = ac
	j = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	e = l0
	f = l1
	s = l2
	t = j
	u = j
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	k = j
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	g = s
	h = t
	n = u
h:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(k == v) != 0 {
		goto i
	}
	i = f
j:
	Z = m.G1
	if Z != 0 {
		goto k
	}
	p = base.B2i32(i < 0)
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	q = p
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
a:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = G
	f = K
	s = H
	t = I
	u = J
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 20
	m.StepsLeft = b
	return 0
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = S
	goto f
g:
	U = m.G0
	l = U - 16
	m.G0 = l
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	g = l
	h = V
	n = l + 12
	goto h
i:
	o = 1
	m.StepsLeft = b - 1
	X = Fn6564(m, h, e, f, o, o, n)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == o {
		y = e
		z = f
		A = 0
		goto b
	}
	i = X
	goto j
k:
	p = e
	goto l
m:
	if p != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == 0 {
		goto a
	}
	q = w
	goto n
o:
	x = 0
	r = 1
	m.StepsLeft = b - 1
	ac = Fn6558(m, h, i, q, x, x, r)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == r {
		y = q
		z = i
		A = r
		goto b
	}
	goto a
p:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn6586(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, j, f, g, k, l, e, h, n, i int32
	b = *(*int32)(unsafe.Add(a, _consts[19]))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == 0 {
		goto c
	}
	if d != c {
		e = d
		goto b
	}
a:
	h = b + 36
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	i = n + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	goto a
d:
	g = f + 12
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	e = l
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	f = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if f != 0 {
		goto d
	}
	if c != 0 {
		e = 0
		goto b
	}
	goto a
	goto a
}
func Fn6623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, j, A, B, C, D, E, F, G, d int32
	var H, I, k, c, l, J, K, g, L, e, N, n, o, O, P, p int32
	var Q, R, f, S, q, T, U, r, V, W, X, h, i, Y, Z, aa int32
	var ab, ac, s, ad, ae, af, ag, ah int32
	t = m.G1
	if t == 2 {
		goto b
	}
	j = l0
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	d = 0
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = j
	l = l1
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	e = c
i:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(d == n) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	p = e
m:
	Q = m.G1
	if Q == 0 {
		goto n
	}
	f = p
o:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	U = m.G1
	if U == 0 {
		goto r
	}
	r = f
s:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	X = m.G1
	if X == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = z
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + s
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + s
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(I+56)))
	c = k
	l = base.B2i32(k == 0)
	goto g
h:
	if l != 0 {
		L = *(*int32)(unsafe.Add(a, _consts[47]))
		e = L
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if K&592 == 0 {
		p = c
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if g == 10 {
		r = g
		goto s
	}
	m.StepsLeft = b
	return g
j:
	o = 0
	m.StepsLeft = b - 1
	Fn2311(m, e, 16860472, o)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		h = e
		i = o
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	f = R
	goto o
p:
	m.StepsLeft = b - 1
	Fn2311(m, f, 16786093, 0)
	a = m.M
	b = m.StepsLeft
	q = 1
	T = m.G1
	if T == q {
		h = f
		i = q
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn2330(m, 16855529, 0)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		h = r
		i = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, j, A, B, C, D, E, F, G, d int32
	var H, I, k, c, l, J, K, g, L, e, N, n, o, O, P, p int32
	var Q, R, f, S, q, T, U, r, V, W, X, h, i, Y, Z, aa int32
	var ab, ac, s, ad, ae, af, ag, ah int32
	t = m.G1
	if t == 2 {
		goto b
	}
	j = l0
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	d = 0
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	c = j
	l = l1
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	e = c
i:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(d == n) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	p = e
m:
	Q = m.G1
	if Q == 0 {
		goto n
	}
	f = p
o:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	U = m.G1
	if U == 0 {
		goto r
	}
	r = f
s:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	X = m.G1
	if X == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = z
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + s
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + s
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(I+56)))
	c = k
	l = base.B2i32(k == 0)
	goto g
h:
	if l != 0 {
		L = *(*int32)(unsafe.Add(a, _consts[47]))
		e = L
		goto i
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if K&16512 == 0 {
		p = c
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if g == 10 {
		r = g
		goto s
	}
	m.StepsLeft = b
	return g
j:
	o = 0
	m.StepsLeft = b - 1
	Fn2311(m, e, 16860472, o)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		h = e
		i = o
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	f = R
	goto o
p:
	m.StepsLeft = b - 1
	Fn2311(m, f, 16786093, 0)
	a = m.M
	b = m.StepsLeft
	q = 1
	T = m.G1
	if T == q {
		h = f
		i = q
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn2330(m, 16855403, 0)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		h = r
		i = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, B, C, D, E, d, F, G, H, I, e, f, q, j, J int32
	var K, L, N, O, P, Q, k, R, S, l, c, T, r, U, V, n int32
	var W, X, g, o, p, Y, Z, s, aa, t, ab, ac, u, v, w, x int32
	var y, z, ad, ae, af, ag, ah, ai, h, aj, ak, al int32
	i = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	e = l0
	f = l1
	q = i
	j = i
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	k = i
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	c = q
h:
	T = m.G1
	r = 0
	if base.B2i32(T == r)|base.B2i32(k == r) != 0 {
		goto i
	}
	n = e
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	g = n
	o = f
	p = j
l:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	t = g
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = F
	f = I
	q = G
	j = H
	goto d
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 16
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	k = Q
	goto f
g:
	S = m.G0
	l = S - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	c = l
	goto h
i:
	m.StepsLeft = b - 1
	U = Fn2338(m, e, 17942484)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		w = e
		x = f
		y = j
		z = 0
		goto a
	}
	n = U
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	g = X
	o = c + 12
	p = c + 8
	goto l
m:
	m.StepsLeft = b - 1
	Z = Fn5182(m, g, o, p)
	a = m.M
	b = m.StepsLeft
	s = 1
	aa = m.G1
	if aa == s {
		w = g
		x = o
		y = p
		z = s
		goto a
	}
	t = Z
	goto n
o:
	if t != 0 {
		goto p
	}
b:
	v = 2
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	if u != 10 {
		v = u
		goto q
	}
	goto b
	goto b
}
func Fn6636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, C, D, d, E, F, G, H, e, f, q, j, I int32
	var J, K, L, N, O, P, k, Q, R, l, c, S, r, T, U, n int32
	var V, W, g, o, p, X, Y, s, Z, t, aa, ab, ac, u, v, w int32
	var x, y, ad, ae, af, ag, ah, ai, h, aj, ak, al int32
	i = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	e = l0
	f = l1
	q = i
	j = i
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	k = i
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	c = q
h:
	S = m.G1
	r = 0
	if base.B2i32(S == r)|base.B2i32(k == r) != 0 {
		goto i
	}
	n = e
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	g = n
	o = f
	p = j
l:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	t = g
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = E
	f = H
	q = F
	j = G
	goto d
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 16
	m.StepsLeft = b
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	k = P
	goto f
g:
	R = m.G0
	l = R - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	c = l
	goto h
i:
	m.StepsLeft = b - 1
	T = Fn2338(m, e, 17942484)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		v = e
		w = f
		x = j
		y = 0
		goto a
	}
	n = T
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	g = W
	o = c + 12
	p = c + 8
	goto l
m:
	m.StepsLeft = b - 1
	Y = Fn5182(m, g, o, p)
	a = m.M
	b = m.StepsLeft
	s = 1
	Z = m.G1
	if Z == s {
		v = g
		w = o
		x = p
		y = s
		goto a
	}
	t = Y
	goto n
o:
	if t != 0 {
		goto p
	}
b:
	u = 0
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 10 {
		u = 6
		goto q
	}
	goto b
	goto b
}
func Fn6641(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, as, at, au, av, aw, k, ax, ay, az, aA, e, W, y, l, aB int32
	var aC, aD, aE, aF, aG, aH, n, aI, aJ, X, c, aK, Y, aL, aM, o int32
	var aN, p, aO, aP, aQ, aR, aS, z, aT, aU, aV, Z, aa, ab, aW, aX int32
	var aY, aZ, a0, a1, a2, q, a3, a4, a5, a6, f, g, r, a7, ac, a8 int32
	var ad, a9, ba, A, bb, s, bc, bd, ae, be, d, bf, af, B, bg, bh int32
	var bi, ag, bj, C, D, E, bk, bl, bm, bn, bo, bp, F, bq, br, bs int32
	var G, ah, bt, t, bu, bv, H, I, bw, ai, bx, by, bz, bA, bB, u int32
	var bC, bD, bE, bF, J, K, L, aj, bG, bH, bI, bJ, bK, bL, bM, ak int32
	var bN, bO, h, N, O, bP, al, P, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, v, bZ, b0, b1, b2, b3, w, am, an, i, ao, Q, ap, aq, R int32
	var ar, S, T, U, V, b4, b5, b6, b7, b8, b9, x, ca, cb, cc int32
	_ = bQ
	j = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	e = l0
	W = j
	y = j
	l = j
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	n = j
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	c = W
k:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(n == Y) != 0 {
		goto l
	}
	o = y
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	t = e
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	H = o
	I = l
q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 2) != 0 {
		goto r
	}
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = ax
	W = ay
	y = aA
	l = az
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = V
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = aH
	goto i
j:
	aJ = m.G0
	X = aJ - 16
	m.G0 = X
	c = X
	goto k
l:
	m.StepsLeft = b - 1
	aL = Fn2338(m, e, 17942484)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = e
		T = y
		U = l
		V = 0
		goto a
	}
	o = aL
	goto m
n:
	p = 0
	aO = m.G1
	if aO == 2 {
		goto u
	}
	Z = p
	aa = p
	ab = p
v:
	aW = m.G1
	if aW == 2 {
		goto w
	}
	q = p
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	f = Z
	g = aa
	r = ab
z:
	a7 = m.G1
	if g != 0 {
		goto A
	}
	ac = 1
B:
	if ac != 0 {
		goto C
	}
	s = f
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	d = s
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	B = g
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	ag = B
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = 1
	bt = m.G1
	if bt == ah {
		S = e
		T = o
		U = l
		V = ah
		goto a
	}
	t = G
	goto o
u:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = aT
	aa = aV
	ab = aU
	goto v
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	G = 0
	goto b
w:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto x
y:
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	a5 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	f = a4
	g = base.B2i32(a5 == 0)
	r = a6
	goto z
A:
	ac = a7
	goto B
C:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(q == ad) != 0 {
		goto L
	}
	A = f
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	s = A
	goto D
L:
	m.StepsLeft = b - 1
	a9 = Fn2662(m, r, f, 8199, 8)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		C = f
		D = g
		E = 0
		goto c
	}
	A = a9
	goto M
N:
	G = A
	goto b
E:
	m.StepsLeft = b - 1
	bd = Fn2662(m, r, s, 7, 20)
	a = m.M
	b = m.StepsLeft
	ae = 1
	be = m.G1
	if be == ae {
		C = s
		D = g
		E = ae
		goto c
	}
	d = bd
	goto F
G:
	af = d + 12
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	B = af
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		C = d
		D = B
		E = 2
		goto c
	}
	ag = bh
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ag
	G = d
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3970
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	H = bv
	I = c + 4
	goto q
r:
	ai = 0
	bx = m.G1
	if bx == 2 {
		goto O
	}
	J = H
	K = 3966
	L = I
	aj = ai
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	ak = ai
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	N = K
	O = aj
T:
	bP = m.G1
	al = 0
	if base.B2i32(bP == al)|base.B2i32(ak == al) != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		S = t
		T = H
		U = I
		V = 2
		goto a
	}
	goto s
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = bC
	K = bD
	L = bE
	aj = bF
	goto P
X:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = P
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	goto e
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	goto R
S:
	bO = m.G0
	h = bO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	N = h + 8
	O = h
	goto T
U:
	P = 0
	m.StepsLeft = b - 1
	bQ = Fn5196(m, J, 3216, P, N, P)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto X
	}
	goto V
W:
	m.G0 = O + 16
	goto e
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	if am != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn7301(m, w)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
Y:
	an = *(*int32)(unsafe.Add(a, uint32(am+552)))
	m.StepsLeft = b - 1
	i = Fn7305(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, w)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto d
	}
	ao = an + 4
	Q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(Q) < uint32(i) {
		goto Z
	}
	ap = i
aa:
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q - ap
	aq = an + 632
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(R) < uint32(i) {
		goto ab
	}
	ar = i
ac:
	*(*int32)(unsafe.Add(a, uint32(aq))) = R - ar
	goto d
Z:
	ap = Q
	goto aa
ab:
	ar = R
	goto ac
}
func Fn6642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, as, at, au, av, aw, k, ax, ay, az, aA, e, W, y, l, aB int32
	var aC, aD, aE, aF, aG, aH, n, aI, aJ, X, c, aK, Y, aL, aM, o int32
	var aN, p, aO, aP, aQ, aR, aS, z, aT, aU, aV, Z, aa, ab, aW, aX int32
	var aY, aZ, a0, a1, a2, q, a3, a4, a5, a6, f, g, r, a7, ac, a8 int32
	var ad, a9, ba, A, bb, s, bc, bd, ae, be, d, bf, af, B, bg, bh int32
	var bi, ag, bj, C, D, E, bk, bl, bm, bn, bo, bp, F, bq, br, bs int32
	var G, ah, bt, t, bu, bv, H, I, bw, ai, bx, by, bz, bA, bB, u int32
	var bC, bD, bE, bF, J, K, L, aj, bG, bH, bI, bJ, bK, bL, bM, ak int32
	var bN, bO, h, N, O, bP, al, P, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, v, bZ, b0, b1, b2, b3, w, am, an, i, ao, Q, ap, aq, R int32
	var ar, S, T, U, V, b4, b5, b6, b7, b8, b9, x, ca, cb, cc int32
	_ = bQ
	j = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	e = l0
	W = j
	y = j
	l = j
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	n = j
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	c = W
k:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(n == Y) != 0 {
		goto l
	}
	o = y
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	t = e
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	H = o
	I = l
q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 2) != 0 {
		goto r
	}
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = ax
	W = ay
	y = aA
	l = az
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = V
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = aH
	goto i
j:
	aJ = m.G0
	X = aJ - 16
	m.G0 = X
	c = X
	goto k
l:
	m.StepsLeft = b - 1
	aL = Fn2338(m, e, 17942484)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = e
		T = y
		U = l
		V = 0
		goto a
	}
	o = aL
	goto m
n:
	p = 0
	aO = m.G1
	if aO == 2 {
		goto u
	}
	Z = p
	aa = p
	ab = p
v:
	aW = m.G1
	if aW == 2 {
		goto w
	}
	q = p
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	f = Z
	g = aa
	r = ab
z:
	a7 = m.G1
	if g != 0 {
		goto A
	}
	ac = 1
B:
	if ac != 0 {
		goto C
	}
	s = f
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	d = s
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	B = g
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	ag = B
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = 1
	bt = m.G1
	if bt == ah {
		S = e
		T = o
		U = l
		V = ah
		goto a
	}
	t = G
	goto o
u:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = aT
	aa = aV
	ab = aU
	goto v
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	G = 0
	goto b
w:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto x
y:
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	a5 = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	f = a4
	g = base.B2i32(a5 == 0)
	r = a6
	goto z
A:
	ac = a7
	goto B
C:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(q == ad) != 0 {
		goto L
	}
	A = f
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	s = A
	goto D
L:
	m.StepsLeft = b - 1
	a9 = Fn2662(m, r, f, 8199, 8)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		C = f
		D = g
		E = 0
		goto c
	}
	A = a9
	goto M
N:
	G = A
	goto b
E:
	m.StepsLeft = b - 1
	bd = Fn2662(m, r, s, 7, 20)
	a = m.M
	b = m.StepsLeft
	ae = 1
	be = m.G1
	if be == ae {
		C = s
		D = g
		E = ae
		goto c
	}
	d = bd
	goto F
G:
	af = d + 12
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	B = af
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		C = d
		D = B
		E = 2
		goto c
	}
	ag = bh
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ag
	G = d
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3971
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	H = bv
	I = c + 4
	goto q
r:
	ai = 0
	bx = m.G1
	if bx == 2 {
		goto O
	}
	J = H
	K = 3966
	L = I
	aj = ai
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	ak = ai
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	N = K
	O = aj
T:
	bP = m.G1
	al = 0
	if base.B2i32(bP == al)|base.B2i32(ak == al) != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		S = t
		T = H
		U = I
		V = 2
		goto a
	}
	goto s
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = bC
	K = bD
	L = bE
	aj = bF
	goto P
X:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = P
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	goto e
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	goto R
S:
	bO = m.G0
	h = bO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	N = h + 8
	O = h
	goto T
U:
	P = 0
	m.StepsLeft = b - 1
	bQ = Fn5196(m, J, 3216, P, N, P)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto X
	}
	goto V
W:
	m.G0 = O + 16
	goto e
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	if am != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn7301(m, w)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
Y:
	an = *(*int32)(unsafe.Add(a, uint32(am+552)))
	m.StepsLeft = b - 1
	i = Fn7305(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, w)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto d
	}
	ao = an + 4
	Q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(Q) < uint32(i) {
		goto Z
	}
	ap = i
aa:
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q - ap
	aq = an + 632
	R = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(R) < uint32(i) {
		goto ab
	}
	ar = i
ac:
	*(*int32)(unsafe.Add(a, uint32(aq))) = R - ar
	goto d
Z:
	ap = Q
	goto aa
ab:
	ar = R
	goto ac
}
func Fn6646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, B, C, D, E, d, F, G, H, I, e, f, r, j, J int32
	var K, L, N, O, P, Q, k, R, S, l, c, T, s, U, V, n int32
	var W, X, o, g, p, Y, Z, t, aa, u, ab, ac, q, v, w, x int32
	var y, z, ad, ae, af, ag, ah, ai, h, aj, ak, al int32
	i = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	e = l0
	f = l1
	r = i
	j = i
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = i
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	c = r
g:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(k == s) != 0 {
		goto h
	}
	n = e
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	o = n
	g = f
	p = j
k:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	u = g
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = F
	f = I
	r = G
	j = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 16
	m.StepsLeft = b
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	k = Q
	goto e
f:
	S = m.G0
	l = S - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	c = l
	goto g
h:
	m.StepsLeft = b - 1
	U = Fn2338(m, e, 17942528)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		w = e
		x = f
		y = j
		z = 0
		goto a
	}
	n = U
	goto i
j:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	o = X
	g = c + 12
	p = c + 8
	goto k
l:
	m.StepsLeft = b - 1
	Z = Fn5182(m, o, g, p)
	a = m.M
	b = m.StepsLeft
	t = 1
	aa = m.G1
	if aa == t {
		w = o
		x = g
		y = p
		z = t
		goto a
	}
	u = Z
	goto m
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	if u != 0 {
		goto o
	}
	q = 10
p:
	if q == 10 {
		goto q
	}
	v = q
r:
	m.StepsLeft = b
	return v
o:
	q = ac
	goto p
q:
	v = 2
	goto r
}
func Fn6860(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var h, l, i, e, n, o, f, g, p, q, r, c, j, u, k, s int32
	var t, d int32
	h = l0 + 8
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	i = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if uint32(i) <= uint32(l) {
		goto d
	}
	e = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = n - 42
	if 21 < uint32(o) {
		goto e
	}
	if int32(1)<<(uint(o)%32)&2097155 == 0 {
		goto e
	}
	d = e + 1
a:
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	if uint32(d) < uint32(i) {
		e = d
		goto h
	}
d:
	m.StepsLeft = a
	return
e:
	if n != 123 {
		goto d
	}
	f = e + 1
	*(*int32)(unsafe.Add(b, uint32(h))) = f
	if uint32(i) <= uint32(f) {
		goto b
	}
	g = e + 2
	p = 0
	q = i - 1 - e
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 1
	c = int32(*(*uint8)(unsafe.Add(b, uint32(g-r))))
	switch p - r {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	j = (c - 44) & 255
	if 14 <= uint32(j) {
		goto b
	}
	if int32(base.Ui32(int32(16369))>>(uint(j)%32))&1 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[54])))
	k = u
f:
	*(*int32)(unsafe.Add(b, uint32(h))) = g
	s = 1
	t = q - s
	if t != 0 {
		g = g + s
		p = k
		q = t
		goto i
	}
b:
	d = f
	goto a
c:
	k = 2
	goto f
g:
	d = g
	goto a
k:
	if uint32(c-48) < 10 {
		goto c
	}
	if c != 125 {
		d = f
		goto a
	}
	goto g
l:
	if 10 <= uint32((c-48)&255) {
		goto b
	}
	goto c
j:
	if uint32(c-48) < 10 {
		k = 1
		goto f
	}
	if c == 44 {
		goto c
	}
	if c == 125 {
		goto g
	}
	d = f
	goto a
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, d, Q, R, S, T, U, n, o, p, w int32
	var x, V, W, X, Y, Z, aa, ab, y, ac, ad, z, A, q, h, ae int32
	var e, c, af, ag, i, ah, B, C, ai, aj, ak, al, am, j, an, ao int32
	var ap, aq, r, s, f, D, ar, as, at, au, av, aw, ax, E, ay, az int32
	var t, u, aA, F, aB, aC, G, aD, aE, aF, aG, aH, aI, aJ, k, aK int32
	var aL, aM, H, aN, I, aO, v, aP, aQ, aR, J, aS, aT, aU, aV, aW int32
	var aX, g, aY, aZ, a0 int32
	l = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	n = l0
	o = l1
	p = l2
	w = l
	x = l
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	y = l
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	e = w
	c = x
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	i = n
j:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(y == B) != 0 {
		goto k
	}
	I = i
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	v = I
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Q
	o = R
	p = S
	w = U
	x = T
	goto d
p:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	m.StepsLeft = b
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto f
g:
	ad = m.G0
	z = 16
	A = ad - z
	m.G0 = A
	q = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(z))
	m.StepsLeft = b - 1
	h = Fn7300(m, q)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if ae&3 == 0 {
		goto a
	}
	if q == 0 {
		goto a
	}
	base.MemoryFill(m, h, int32(0), q)
a:
	e = A
	c = h
	goto h
i:
	if c != 0 {
		v = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	i = ag
	goto j
k:
	C = 0
	ai = m.G1
	if ai == 2 {
		goto q
	}
	r = i
	s = 16944681
	f = e
	D = C
r:
	ar = m.G1
	if ar == 2 {
		goto s
	}
	E = C
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	u = D
v:
	aA = m.G1
	F = 0
	if base.B2i32(aA == F)|base.B2i32(E == F) != 0 {
		goto w
	}
	G = f
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		goto p
	}
	I = H
	goto l
q:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = an
	s = ao
	f = ap
	D = aq
	goto r
z:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	H = 0
	goto b
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = ax
	goto t
u:
	az = m.G0
	t = az - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	u = t
	goto v
w:
	m.StepsLeft = b - 1
	aB = Fn7123(m, r, s, f)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto z
	}
	G = aB
	goto x
y:
	m.G0 = u + 16
	H = G
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aQ = 103
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	J = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	m.G0 = e + 16
	m.StepsLeft = b
	return c
}
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, I, J, K, L, h, N, O, P, Q, c, j, f, d, R int32
	var S, T, U, V, W, X, k, Y, t, l, n, Z, u, o, aa, v int32
	var ab, ac, w, ad, ae, g, p, af, q, ag, ah, ai, aj, ak, al, am int32
	var r, an, x, e, y, ao, z, ap, aq, ar, A, as, at, au, B, av int32
	var aw, C, ax, ay, az, aA, aB, D, aC, aD, E, F, G, aE, aF, aG int32
	var aH, aI, aJ, i, aK, aL, aM int32
	s = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	c = l0
	j = l1
	f = l2
	d = l3
f:
	R = m.G1
	if R == 2 {
		goto g
	}
	k = s
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	l = j
	n = s
j:
	Z = m.G1
	if Z|l == 0 {
		goto k
	}
	o = l
l:
	aa = m.G1
	v = 0
	if base.B2i32(aa == v)|base.B2i32(k == v) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	w = o
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	g = w
	p = f
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = N
	j = O
	f = P
	d = Q
	goto f
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	m.StepsLeft = b
	return
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	k = X
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+200)))
	l = base.B2i32(t == j)
	n = t
	goto j
k:
	u = base.B2i32(f != n)
	if f != n {
		w = u
		goto p
	}
	o = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		E = o
		F = f
		G = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c+196)))
	g = ae
	p = c + 264
	goto r
s:
	q = 0
	ag = m.G1
	if ag == 2 {
		goto w
	}
	r = q
x:
	an = m.G1
	if an == 0 {
		goto y
	}
	e = q
	y = q
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
B:
	ar = m.G1
	A = 0
	if base.B2i32(ar == A)|base.B2i32(r == A) != 0 {
		goto C
	}
D:
	at = m.G1
	if at == 0 {
		goto E
	}
b:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(r == 1) != 0 {
		goto F
	}
G:
	aw = m.G1
	if aw == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = 1
	aC = m.G1
	if aC == D {
		E = g
		F = p
		G = D
		goto a
	}
	goto t
d:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = C
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	goto c
w:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = am
	goto x
y:
	m.StepsLeft = b - 1
	x = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	e = x
	y = base.B2i32(x == 0)
	goto z
A:
	if y == 0 {
		goto I
	}
J:
	goto c
I:
	if 322 <= uint32(d) {
		goto B
	}
	if d == 96 {
		goto b
	}
	if d == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	z = d << 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	m.StepsLeft = b - 1
	Fn6835(m, p, e)
	a = m.M
	b = m.StepsLeft
	goto J
C:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		C = 0
		goto d
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	B = 1
	av = m.G1
	if av == B {
		C = B
		goto d
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 163
	*(*int32)(unsafe.Add(a, uint32(c+192))) = g
	goto v
}
func Fn7137(m *base.Module, l0 int32, l1 int64, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var H, b, I, l, e, J, n, i, o int32
	var p, f, q, r, j, s, t, u, g, v, w, x, y, z, A, K int64
	var L, B, h, d, C, k, D, E, F, G, N, O int64
	H = m.G0
	b = H - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1|int64(-9223372036854775807-1) == 0 {
		goto a
	}
	if uint64(l1) < 2 {
		goto b
	}
	I = m.G0
	l = 16
	e = I - l
	m.G0 = e
	J = m.G0
	n = J - l
	m.G0 = n
	p = 3087900671
	f = 3671234140
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(f) {
		goto d
	}
	j = f
e:
	s = -4 - j*-1266874889709551616
	t = 4000000000
	u = base.I64_div_u_s(s, t)
	g = u
	v = s - u*t
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(g) {
		goto g
	}
	y = g
h:
	z = y + j<<32
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	A = 9223372036
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	i = 16
	m.G0 = n + i
	o = b + i
	*(*int64)(unsafe.Add(a, uint32(o))) = z
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = A
	m.G0 = e + i
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(K == 0)&base.B2i32(uint64(L) < uint64(l1)) != 0 {
		goto a
	}
b:
	B = 1000000000
	h = 0
	d = 32
	C = int64(uint64(l1) >> (uint(d) % 64))
	k = 4294967295
	D = l1 & k
	E = D * B
	F = int64(uint64(E)>>(uint(d)%64)) + D*h
	G = B*C + F&k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h + h*l1 + C*h + int64(uint64(F)>>(uint(d)%64)) + int64(uint64(G)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E&k | G<<(uint(d)%64)
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	q = f - 1
	r = p + 4000000000
	if uint64(r) < 4294967296 {
		p = r
		f = q
		goto c
	}
	j = q
	goto e
g:
	w = g - 1
	x = v + 4000000000
	if uint64(x) < 4294967296 {
		g = w
		v = x
		goto f
	}
	y = w
	goto h
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, w, x, y, z, d, A, B, C, D, E, i, j, e, o int32
	var p, F, G, H, I, J, K, L, q, N, O, r, c, s, k, P int32
	var h, Q, t, R, S, l, T, U, u, n, V, W, X, Y, Z, aa int32
	var ab, f, ac, ad, ae int32
	g = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	i = l0
	j = l1
	e = l2
	o = g
	p = g
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	q = g
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	c = o
	s = g
	k = p
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	h = k
i:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(q == t) != 0 {
		goto j
	}
	l = e
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	u = h
m:
	n = u
a:
	V = m.G1
	if V == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = A
	j = B
	e = C
	o = E
	p = D
	goto c
o:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 20
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	q = L
	goto e
f:
	O = m.G0
	r = O - 16
	m.G0 = r
	c = r
	s = base.B2i32(0 <= e)
	k = -1
	goto g
h:
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		h = c + 12
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	n = k
	goto a
j:
	m.StepsLeft = b - 1
	R = Fn7158(m, i, j, e, h)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	l = R
	goto k
l:
	if l == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(c)+12))
		u = U
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = l
	n = -1
	goto a
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
}
func Fn7231(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, n, o, b, c, i, p, q, r, s, g, j, t float64
	var h, k, u float64
	var y int32
	var l, v, w, x int64
	_ = y
	d = base.F64_abs(l0)
	e = base.F64_abs(l1)
	y = base.B2i32(uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)))
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto b
	}
	f = e
c:
	l = base.I64_reinterpret_f64(f)
	v = int64(uint64(l) >> 52)
	if v != 2047 {
		goto d
	}
	u = f
e:
	return u
b:
	f = d
	goto c
d:
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto f
	}
	a = d
g:
	if l == 0 {
		goto h
	}
	w = base.I64_reinterpret_f64(a)
	x = int64(uint64(w) >> 52)
	if x == 2047 {
		goto i
	}
	if 65 <= base.I32_wrap_i64(x)-base.I32_wrap_i64(v) {
		goto j
	}
	if 6908521828386340864 <= uint64(w) {
		goto k
	}
	if 2580562586483294207 < uint64(l) {
		b = a
		c = f
		i = float64(1)
		goto a
	}
	o = float64(5.260135901548374e+210)
	b = base.F64_mul(a, o)
	c = base.F64_mul(f, o)
	i = float64(1.90109156629516e-211)
a:
	p = base.F64_mul(b, b)
	q = base.F64_mul(c, c)
	r = float64(1.34217729e+08)
	s = base.F64_mul(c, r)
	g = base.F64_add(s, base.F64_sub(c, s))
	j = base.F64_sub(c, g)
	t = base.F64_mul(b, r)
	h = base.F64_add(t, base.F64_sub(b, t))
	k = base.F64_sub(b, h)
	u = base.F64_mul(i, base.F64_sqrt(base.F64_add(p, base.F64_add(q, base.F64_add(base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(base.F64_add(g, g), j), base.F64_sub(base.F64_mul(g, g), q))), base.F64_add(base.F64_mul(k, k), base.F64_add(base.F64_mul(base.F64_add(h, h), k), base.F64_sub(base.F64_mul(h, h), p))))))))
	goto e
f:
	a = e
	goto g
h:
	return a
i:
	return a
j:
	return base.F64_add(d, e)
k:
	n = float64(1.90109156629516e-211)
	b = base.F64_mul(a, n)
	c = base.F64_mul(f, n)
	i = float64(5.260135901548374e+210)
	goto a
}
func Fn7248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[57]))
	if f != 0 {
		goto f
	}
	g = 18760132
	*(*int32)(unsafe.Add(b, _consts[57])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[22])) = 25
l:
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[22])) = 25
	goto l
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn7254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, x, y, z, e, A, B, C, D, c, h, i, j, E int32
	var F, G, H, I, J, K, k, L, p, N, O, l, P, Q, n, R int32
	var S, q, T, r, U, V, f, o, W, X, s, t, u, Y, Z, aa int32
	var ab, ac, ad, g, ae, af, ag int32
	d = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
	h = d
	i = d
	j = d
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	k = d
e:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(k == p) != 0 {
		goto f
	}
	l = i
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	n = h
i:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	r = j
k:
	U = m.G1
	if U == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = A
	h = B
	i = D
	j = C
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	k = K
	goto e
f:
	m.StepsLeft = b - 1
	N = Fn7255(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		s = h
		t = i
		u = 0
		goto a
	}
	l = N
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = Q
	goto i
j:
	m.StepsLeft = b - 1
	S = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	T = m.G1
	if T == q {
		s = n
		t = l
		u = q
		goto a
	}
	r = S
	goto k
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V&1 == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return l | r
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o != 0 {
		goto o
	}
p:
	if f != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, _consts[58]))
	if c == W {
		goto s
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn7301(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = f
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = o
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[58])) = f
	goto t
}
