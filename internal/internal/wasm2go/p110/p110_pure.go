package p110

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p100"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, l, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, n, S, d, T, U, r, s, t, g, h, V, o int32
	var u, W, v, X, Y, Z, w, aa, i, ab, ac, ad, ae, x, j, k int32
	var af, y, ag, ah, z, A, B, ai, aj, ak, al, am, an, p, ao, ap int32
	var aq int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	n = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(n == v) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	j = g
	k = h
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = H
	e = J
	q = I
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = R
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		j = e
		k = d
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		j = e
		k = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	o = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17159216 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if u != 0 {
		o = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, h, 17159216)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 == 0 {
		goto v
	}
	i = w
w:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if ab != 0 {
		goto x
	}
y:
	x = 0
z:
	m.StepsLeft = b
	return x
v:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	i = aa
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+356))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+352))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<4-12)))
	if ae != 0 {
		x = 6
		goto z
	}
	goto y
r:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16817952)
	a = m.M
	b = m.StepsLeft
	y = 1
	ag = m.G1
	if ag == y {
		z = j
		A = k
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn248(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17161812 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17161812)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn353(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16854445)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17161812 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17161812)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn358(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16854445)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, o, L, N, O, c, e, w, P, Q, R int32
	var S, T, U, V, j, W, d, X, Y, x, y, z, f, g, Z, p int32
	var A, aa, B, ab, ac, ad, C, ae, D, k, af, ag, E, ah, q, ai int32
	var F, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	j = i
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	k = c
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = L
	e = O
	w = N
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17161812 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17161812)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ae
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn359(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ah = m.G1
	if ah == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = ag
	goto t
u:
	F = 1
	m.StepsLeft = b
	return q<<(uint(F)%32) | F
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16854445)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17161812 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17161812)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn362(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16854445)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, o, L, N, O, c, e, w, P, Q, R int32
	var S, T, U, V, j, W, d, X, Y, x, y, z, f, g, Z, p int32
	var A, aa, B, ab, ac, ad, C, ae, D, k, af, ag, E, ah, q, ai int32
	var F, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	j = i
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	k = c
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = L
	e = O
	w = N
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17161812 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17161812)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ae
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn364(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ah = m.G1
	if ah == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = ag
	goto t
u:
	if q != 0 {
		goto B
	}
	F = 0
C:
	m.StepsLeft = b
	return F
B:
	F = 6
	goto C
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16854445)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, o, L, N, O, c, e, w, P, Q, R int32
	var S, T, U, V, j, W, d, X, Y, x, y, z, f, g, Z, p int32
	var A, aa, B, ab, ac, ad, C, ae, D, k, af, ag, E, ah, q, ai int32
	var F, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	j = i
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	k = c
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = L
	e = O
	w = N
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17161812 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17161812)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ae
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn364(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ah = m.G1
	if ah == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = ag
	goto t
u:
	if q != 0 {
		goto B
	}
	F = 6
C:
	m.StepsLeft = b
	return F
B:
	F = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16854445)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn394(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, c, C, D, aM, aN, aO int32
	var aP, aQ, aR, aS, u, aT, aU, E, F, e, l, G, aV, aW, g, aX int32
	var H, aY, aZ, I, J, K, L, v, N, O, P, Q, R, S, T, w int32
	var a0, a1, U, V, W, a2, X, a3, a4, a5, a6, Y, a7, n, a8, a9 int32
	var ba, bb, bc, o, bd, be, bf, b, Z, aa, bg, bh, bi, bj, bk, bl int32
	var bm, ab, bn, bo, ac, ad, p, ae, f, bp, bq, br, x, af, ag, h int32
	var ah, ai, y, aj, ak, bs, al, am, z, bt, an, bu, bv, ao, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, q, bI, bJ, bK, ap, bL int32
	var bM, bN, aq, ar, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW int32
	var bX, s, bY, i, t, as, at, au, av, aw, ax, A, ay, az, aA, bZ float64
	var B, b0, aB, aC float64
	var aD int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	C = j
	D = j
	s = float64(0)
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	u = j
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	e = C
	l = D
	G = j
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	g = l
m:
	aX = m.G1
	H = 0
	if base.B2i32(aX == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	i = s
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	Y = g
	aA = i
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+12))
	c = aJ
	C = aK
	D = aL
	s = bX
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = aC
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = d
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto i
j:
	aU = m.G0
	E = aU - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	l = F
	G = F & 128
	goto k
l:
	if G != 0 {
		Y = l
		aA = s
		goto q
	}
	if l&4 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aW
	goto m
n:
	m.StepsLeft = d - 1
	bY = Fn360(m, c)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		aq = g
		aC = s
		ar = 0
		goto b
	}
	i = bY
	goto o
p:
	I = e + 12
	J = e + 8
	K = e + 4
	t = base.F64_convert_i32_s(g)
	if uint32(g-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(i, t) == 0)&base.F64_ne(i, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	L = g << 2
	v = L - 6884477
	if v < 0 {
		goto t
	}
	Q = 146097
	R = base.I32_div_u_s(v, Q)
	S = v - R*Q
	T = R
u:
	aD = base.I64_extend_i32_u(S|3) * 2939745
	w = base.I32_wrap_i64(aD)
	a0 = base.B2i32(3598247879 < uint32(w))
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_wrap_i64(int64(uint64(aD)>>32)) + T*100 + a0
	a1 = base.I32_div_u_s(w, int32(11758980))
	U = a1*2141 + 197913
	V = int32(uint32(U) >> 16)
	if 3598247879 < uint32(w) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	a2 = base.I32_div_u_s(U&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 | 4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5<<17 | a6<<22
	goto a
c:
	if base.F64_gt(i, t) != 0 {
		goto y
	}
	as = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	at = base.F64_sub(base.F64_add(as, base.F64_convert_i32_s(g+1)), base.F64_floor(base.F64_mul(as, float64(0.25))))
z:
	au = base.F64_add(at, float64(1524))
	av = float64(365.25)
	aw = base.F64_floor(base.F64_div(base.F64_add(au, float64(-122.1)), av))
	ax = base.F64_sub(au, base.F64_floor(base.F64_mul(aw, av)))
	A = base.F64_floor(base.F64_div(ax, float64(30.6001)))
	X = base.F64_le(A, float64(13))
	if X != 0 {
		goto A
	}
	ay = float64(-4715)
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_trunc_sat_f64_s(base.F64_add(aw, ay))
	if X != 0 {
		goto C
	}
	az = float64(-13)
D:
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_trunc_sat_f64_s(base.F64_add(A, az))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_trunc_sat_f64_s(base.F64_sub(ax, base.F64_floor(base.F64_mul(A, float64(30.6001)))))
	goto x
t:
	N = 6884476 - L
	O = 146097
	P = base.I32_div_u_s(N, O)
	S = P*O - N + 146096
	T = P ^ -1
	goto u
v:
	W = V - 12
	goto w
y:
	at = t
	goto z
A:
	ay = float64(-4716)
	goto B
C:
	az = float64(-1)
	goto D
r:
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	b = c
	Z = n
	aa = n
	B = float64(0)
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	ab = n
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	p = Z
	ae = n
	f = aa
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	z = p
L:
	bt = m.G1
	an = 0
	if base.B2i32(bt == an)|base.B2i32(ab == an) != 0 {
		goto M
	}
	aB = B
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
d:
	bB = m.G1
	if bB == 0 {
		goto P
	}
e:
	ap = 1
	bL = m.G1
	if bL == ap {
		aq = Y
		aC = aA
		ar = ap
		goto b
	}
	goto a
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(o)+12))
	b = bd
	Z = be
	aa = bf
	B = bZ
	goto F
Q:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = B
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto e
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ab = bm
	goto H
I:
	bo = m.G0
	ac = bo - 16
	m.G0 = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ad
	ae = ad & 4
	f = ac
	goto J
K:
	if ae != 0 {
		goto d
	}
	if p&2 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = 63
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = x&af - ag + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&af*60
	ah = 86400
	if 86399 < uint32(h) {
		goto S
	}
	ai = h
T:
	if h < 0 {
		goto U
	}
	y = ai
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aj = y
	ak = ag
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = aj + ak
	if al < 0 {
		goto X
	}
	am = base.B2i32(86399 < uint32(al))
Y:
	z = bs + am
	goto L
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = br
	ak = bq
	goto W
S:
	ai = h - ah
	goto T
U:
	y = h + ah
	goto V
X:
	am = -1
	goto Y
M:
	m.StepsLeft = d - 1
	b0 = Fn360(m, b)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto Q
	}
	aB = b0
	goto N
O:
	ao = 4
	m.StepsLeft = d - 1
	Fn361(m, z, aB, f+12, f+8, f+ao)
	a = m.M
	d = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx | ao
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by&131071 | bz<<22 | bA<<17
	goto d
P:
	m.G0 = f + 16
	goto e
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = e + 16
	m.StepsLeft = d
	return int32(uint32(bN)>>22) & 15
}
func Fn395(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, c, C, D, aM, aN, aO int32
	var aP, aQ, aR, aS, u, aT, aU, E, F, e, l, G, aV, aW, g, aX int32
	var H, aY, aZ, I, J, K, L, v, N, O, P, Q, R, S, T, w int32
	var a0, a1, U, V, W, a2, X, a3, a4, a5, a6, Y, a7, n, a8, a9 int32
	var ba, bb, bc, o, bd, be, bf, b, Z, aa, bg, bh, bi, bj, bk, bl int32
	var bm, ab, bn, bo, ac, ad, p, ae, f, bp, bq, br, x, af, ag, h int32
	var ah, ai, y, aj, ak, bs, al, am, z, bt, an, bu, bv, ao, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, q, bI, bJ, bK, ap, bL int32
	var bM, bN, aq, ar, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW int32
	var bX, s, bY, i, t, as, at, au, av, aw, ax, A, ay, az, aA, bZ float64
	var B, b0, aB, aC float64
	var aD int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	C = j
	D = j
	s = float64(0)
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	u = j
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	e = C
	l = D
	G = j
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	g = l
m:
	aX = m.G1
	H = 0
	if base.B2i32(aX == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	i = s
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	Y = g
	aA = i
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+12))
	c = aJ
	C = aK
	D = aL
	s = bX
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = aC
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = d
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto i
j:
	aU = m.G0
	E = aU - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	l = F
	G = F & 128
	goto k
l:
	if G != 0 {
		Y = l
		aA = s
		goto q
	}
	if l&4 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aW
	goto m
n:
	m.StepsLeft = d - 1
	bY = Fn360(m, c)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		aq = g
		aC = s
		ar = 0
		goto b
	}
	i = bY
	goto o
p:
	I = e + 12
	J = e + 8
	K = e + 4
	t = base.F64_convert_i32_s(g)
	if uint32(g-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(i, t) == 0)&base.F64_ne(i, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	L = g << 2
	v = L - 6884477
	if v < 0 {
		goto t
	}
	Q = 146097
	R = base.I32_div_u_s(v, Q)
	S = v - R*Q
	T = R
u:
	aD = base.I64_extend_i32_u(S|3) * 2939745
	w = base.I32_wrap_i64(aD)
	a0 = base.B2i32(3598247879 < uint32(w))
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_wrap_i64(int64(uint64(aD)>>32)) + T*100 + a0
	a1 = base.I32_div_u_s(w, int32(11758980))
	U = a1*2141 + 197913
	V = int32(uint32(U) >> 16)
	if 3598247879 < uint32(w) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	a2 = base.I32_div_u_s(U&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 | 4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5<<17 | a6<<22
	goto a
c:
	if base.F64_gt(i, t) != 0 {
		goto y
	}
	as = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	at = base.F64_sub(base.F64_add(as, base.F64_convert_i32_s(g+1)), base.F64_floor(base.F64_mul(as, float64(0.25))))
z:
	au = base.F64_add(at, float64(1524))
	av = float64(365.25)
	aw = base.F64_floor(base.F64_div(base.F64_add(au, float64(-122.1)), av))
	ax = base.F64_sub(au, base.F64_floor(base.F64_mul(aw, av)))
	A = base.F64_floor(base.F64_div(ax, float64(30.6001)))
	X = base.F64_le(A, float64(13))
	if X != 0 {
		goto A
	}
	ay = float64(-4715)
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_trunc_sat_f64_s(base.F64_add(aw, ay))
	if X != 0 {
		goto C
	}
	az = float64(-13)
D:
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_trunc_sat_f64_s(base.F64_add(A, az))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_trunc_sat_f64_s(base.F64_sub(ax, base.F64_floor(base.F64_mul(A, float64(30.6001)))))
	goto x
t:
	N = 6884476 - L
	O = 146097
	P = base.I32_div_u_s(N, O)
	S = P*O - N + 146096
	T = P ^ -1
	goto u
v:
	W = V - 12
	goto w
y:
	at = t
	goto z
A:
	ay = float64(-4716)
	goto B
C:
	az = float64(-1)
	goto D
r:
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	b = c
	Z = n
	aa = n
	B = float64(0)
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	ab = n
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	p = Z
	ae = n
	f = aa
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	z = p
L:
	bt = m.G1
	an = 0
	if base.B2i32(bt == an)|base.B2i32(ab == an) != 0 {
		goto M
	}
	aB = B
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
d:
	bB = m.G1
	if bB == 0 {
		goto P
	}
e:
	ap = 1
	bL = m.G1
	if bL == ap {
		aq = Y
		aC = aA
		ar = ap
		goto b
	}
	goto a
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(o)+12))
	b = bd
	Z = be
	aa = bf
	B = bZ
	goto F
Q:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = B
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto e
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ab = bm
	goto H
I:
	bo = m.G0
	ac = bo - 16
	m.G0 = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ad
	ae = ad & 4
	f = ac
	goto J
K:
	if ae != 0 {
		goto d
	}
	if p&2 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = 63
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = x&af - ag + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&af*60
	ah = 86400
	if 86399 < uint32(h) {
		goto S
	}
	ai = h
T:
	if h < 0 {
		goto U
	}
	y = ai
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aj = y
	ak = ag
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = aj + ak
	if al < 0 {
		goto X
	}
	am = base.B2i32(86399 < uint32(al))
Y:
	z = bs + am
	goto L
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = br
	ak = bq
	goto W
S:
	ai = h - ah
	goto T
U:
	y = h + ah
	goto V
X:
	am = -1
	goto Y
M:
	m.StepsLeft = d - 1
	b0 = Fn360(m, b)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto Q
	}
	aB = b0
	goto N
O:
	ao = 4
	m.StepsLeft = d - 1
	Fn361(m, z, aB, f+12, f+8, f+ao)
	a = m.M
	d = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx | ao
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by&131071 | bz<<22 | bA<<17
	goto d
P:
	m.G0 = f + 16
	goto e
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = e + 16
	m.StepsLeft = d
	return int32(uint32(bN)>>17) & 31
}
func Fn471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, y, X, Y, d, c, Z, aa, ab, ac, ad int32
	var ae, af, n, ag, z, h, ah, ai, aj, o, A, ak, p, al, am, B int32
	var an, C, D, E, ao, ap, q, aq, f, ar, F, as, at, au, av, aw int32
	var i, ax, ay, az, aA, r, s, t, G, aB, aC, aD, aE, aF, aG, aH int32
	var u, aI, aJ, g, j, k, e, aK, H, aL, aM, aN, aO, v, aP, w int32
	var aQ, aR, I, aS, J, K, aT, aU, aV, aW, aX, aY, l, aZ, a0, a1 int32
	var L, N, a2, O, a3, P, Q, a4, a5, a6, a7, a8, a9, R, ba, bb int32
	var bc int32
	x = 0
	S = m.G1
	if S == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Z = m.G1
	if Z == 2 {
		goto k
	}
	n = x
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	h = x
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
	f = q
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	O = f
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = X
	c = Y
	goto j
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
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	m.StepsLeft = b
	return 0
k:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = af
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = aj & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17173520 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ak & 31
	al = base.B2i32(p == 10)
	if h|al == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	B = am & 31
	goto f
q:
	D = 0
	E = 1
	m.StepsLeft = b - 1
	ao = Fn516(m, d, c, D, E)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == E {
		P = d
		Q = D
		goto c
	}
	q = ao
	goto r
s:
	m.StepsLeft = b
	return q
t:
	F = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	r = f
	s = c
	t = 43
	G = F
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	u = F
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	j = r
	k = s
	e = G
C:
	aK = m.G1
	H = 0
	if base.B2i32(aK == H)|base.B2i32(u == H) != 0 {
		goto D
	}
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	v = j
G:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	I = k
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = 1
	a2 = m.G1
	if a2 == N {
		P = f
		Q = N
		goto c
	}
	O = L
	goto u
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = ax
	s = ay
	t = az
	G = aA
	goto y
h:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = K
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	L = 0
	goto g
z:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	u = aH
	goto A
B:
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn4157(m, j, k)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		J = j
		K = 0
		goto h
	}
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aO
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aQ = Fn6899(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == w {
		J = v
		K = w
		goto h
	}
	I = aQ
	goto I
J:
	m.G0 = e + 16
	L = I
	goto g
v:
	m.StepsLeft = b
	return O
}
func Fn472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, y, W, X, d, c, Y, Z, aa, ab, ac int32
	var ad, ae, n, af, z, h, ag, ah, ai, o, A, aj, p, ak, al, B int32
	var am, C, D, an, ao, q, ap, f, aq, E, ar, as, at, au, av, i int32
	var aw, ax, ay, az, r, s, t, F, aA, aB, aC, aD, aE, aF, aG, u int32
	var aH, aI, g, j, k, e, aJ, G, aK, aL, aM, aN, v, aO, w, aP int32
	var aQ, H, aR, I, J, aS, aT, aU, aV, aW, aX, l, aY, aZ, a0, K int32
	var L, a1, N, a2, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	x = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = x
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = x
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	f = q
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	N = f
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = W
	c = X
	goto j
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17173520 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aj & 31
	ak = base.B2i32(p == 10)
	if h|ak == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	goto f
q:
	D = 0
	m.StepsLeft = b - 1
	an = Fn516(m, d, c, D, -1)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		O = d
		P = D
		goto c
	}
	q = an
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = f
	s = c
	t = 45
	F = E
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	u = E
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(u == G) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	v = j
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	H = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 1
	a1 = m.G1
	if a1 == L {
		O = f
		P = L
		goto c
	}
	N = K
	goto u
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = aw
	s = ax
	t = ay
	F = az
	goto y
h:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	K = 0
	goto g
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto A
B:
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn4157(m, j, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = j
		J = 0
		goto h
	}
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aN
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn6899(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		I = v
		J = w
		goto h
	}
	H = aP
	goto I
J:
	m.G0 = e + 16
	K = H
	goto g
v:
	m.StepsLeft = b
	return N
}
func Fn474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, y, W, X, d, c, Y, Z, aa, ab, ac int32
	var ad, ae, n, af, z, h, ag, ah, ai, o, A, aj, p, ak, al, B int32
	var am, C, D, an, ao, q, ap, f, aq, E, ar, as, at, au, av, i int32
	var aw, ax, ay, az, r, s, t, F, aA, aB, aC, aD, aE, aF, aG, u int32
	var aH, aI, g, j, k, e, aJ, G, aK, aL, aM, aN, v, aO, w, aP int32
	var aQ, H, aR, I, J, aS, aT, aU, aV, aW, aX, l, aY, aZ, a0, K int32
	var L, a1, N, a2, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	x = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = x
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = x
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	f = q
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	N = f
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = W
	c = X
	goto j
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17173520 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aj & 31
	ak = base.B2i32(p == 10)
	if h|ak == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	goto f
q:
	D = 0
	m.StepsLeft = b - 1
	an = Fn517(m, d, c, D)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		O = d
		P = D
		goto c
	}
	q = an
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = f
	s = c
	t = 42
	F = E
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	u = E
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(u == G) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	v = j
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	H = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 1
	a1 = m.G1
	if a1 == L {
		O = f
		P = L
		goto c
	}
	N = K
	goto u
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = aw
	s = ax
	t = ay
	F = az
	goto y
h:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	K = 0
	goto g
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto A
B:
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn4157(m, j, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = j
		J = 0
		goto h
	}
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aN
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn6899(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		I = v
		J = w
		goto h
	}
	H = aP
	goto I
J:
	m.G0 = e + 16
	K = H
	goto g
v:
	m.StepsLeft = b
	return N
}
func Fn475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, y, W, X, d, c, Y, Z, aa, ab, ac int32
	var ad, ae, n, af, z, h, ag, ah, ai, o, A, aj, p, ak, al, B int32
	var am, C, D, an, ao, q, ap, f, aq, E, ar, as, at, au, av, i int32
	var aw, ax, ay, az, r, s, t, F, aA, aB, aC, aD, aE, aF, aG, u int32
	var aH, aI, g, j, k, e, aJ, G, aK, aL, aM, aN, v, aO, w, aP int32
	var aQ, H, aR, I, J, aS, aT, aU, aV, aW, aX, l, aY, aZ, a0, K int32
	var L, a1, N, a2, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	x = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = x
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = x
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	f = q
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	N = f
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = W
	c = X
	goto j
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17173520 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aj & 31
	ak = base.B2i32(p == 10)
	if h|ak == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	goto f
q:
	D = 1
	m.StepsLeft = b - 1
	an = Fn518(m, d, c, D)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == D {
		O = d
		P = 0
		goto c
	}
	q = an
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = f
	s = c
	t = 47
	F = E
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	u = E
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(u == G) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	v = j
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	H = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 1
	a1 = m.G1
	if a1 == L {
		O = f
		P = L
		goto c
	}
	N = K
	goto u
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = aw
	s = ax
	t = ay
	F = az
	goto y
h:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	K = 0
	goto g
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto A
B:
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn4157(m, j, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = j
		J = 0
		goto h
	}
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aN
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn6899(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		I = v
		J = w
		goto h
	}
	H = aP
	goto I
J:
	m.G0 = e + 16
	K = H
	goto g
v:
	m.StepsLeft = b
	return N
}
func Fn477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, j, e, G, H int32
	var I, ah, ai, aj, ak, al, am, an, k, ao, ap, l, c, n, u, aq int32
	var J, K, ar, as, v, at, o, au, av, aw, L, ax, w, ay, p, az int32
	var N, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, x, y, z, O, aJ int32
	var aK, aL, aM, aN, aO, aP, A, aQ, aR, f, r, s, d, aS, P, aT int32
	var aU, aV, aW, B, aX, C, aY, aZ, Q, a0, R, S, a1, a2, a3, a4 int32
	var a5, a6, t, a7, a8, a9, T, ba, U, V, bb, D, E, F, bc, bd int32
	var be, bf, bg, bh, h, bi, bj, bk int32
	var W int64
	i = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	j = l0
	e = l1
	G = i
	H = i
	I = i
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	k = i
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	c = G
	n = H
	u = I
i:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(k == J) != 0 {
		goto j
	}
	v = n
k:
	at = m.G1
	if at != 0 {
		goto l
	}
	o = base.B2i32(v == 0)
m:
	au = m.G1
	if au == 0 {
		goto n
	}
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	w = e
q:
	ay = m.G1
	if ay == 0 {
		V = w
		goto r
	}
	p = w
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	U = p
u:
	V = U
r:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ac
	e = ag
	G = ad
	H = ae
	I = af
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto g
h:
	ap = m.G0
	l = ap - 32
	m.G0 = l
	c = l
	n = l + 24
	u = l + 16
	goto i
j:
	K = 0
	m.StepsLeft = b - 1
	ar = Fn523(m, j, e, n, u, K)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		D = e
		E = n
		F = K
		goto a
	}
	v = ar
	goto k
l:
	o = v
	goto m
n:
	if o != 0 {
		p = e
		goto s
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn511(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	ax = m.G1
	if ax == L {
		D = e
		E = o
		F = L
		goto a
	}
	w = aw
	goto q
t:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto w
	}
	x = j
	y = p
	z = 37
	O = N
x:
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	A = N
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
	r = x
	s = y
	d = O
B:
	aS = m.G1
	P = 0
	if base.B2i32(aS == P)|base.B2i32(A == P) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	B = r
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
	Q = s
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		D = p
		E = o
		F = 2
		goto a
	}
	U = T
	goto u
w:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	x = aF
	y = aG
	z = aH
	O = aI
	goto x
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	T = 0
	goto b
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	A = aP
	goto z
A:
	aR = m.G0
	f = aR - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	r = f + 12
	s = f + 8
	d = f
	goto B
C:
	m.StepsLeft = b - 1
	Fn4157(m, r, s)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		R = r
		S = 0
		goto c
	}
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = aW
	goto F
G:
	C = 1
	m.StepsLeft = b - 1
	aY = Fn6899(m, B, z, C, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == C {
		R = B
		S = C
		goto c
	}
	Q = aY
	goto H
I:
	m.G0 = d + 16
	T = Q
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return V
}
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, O, q, P, g, r, Q, s, R, t, j, u, v, S int64
	var w, x, k int64
	var y, z, d, l, A, B, c, C, D, E, F, G, H, I, h, J int32
	var K, T, U, n, e, V, L, N, i int32
	o = 0
	y = l0 + 20
	z = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= z {
		goto a
	}
	l = d
b:
	A = l & 3
	f = base.I64_extend_i32_s(l1)
	if 4 <= d {
		goto c
	}
	I = y
	u = o
d:
	h = I
	J = A
	v = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	w = S*f + v
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(w)
	x = int64(uint64(w) >> 32)
	K = J - 1
	if K != 0 {
		h = h + 4
		J = K
		v = x
		goto e
	}
	k = x
f:
	if k == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < T {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = U + 1
	m.StepsLeft = b - 1
	e = Fn8127(m, int32(int64(int32(4)<<(uint(n)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(1) << (uint(n) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = V<<2 + 8
	if L != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn8128(m, l0)
	a = m.M
	b = m.StepsLeft
	i = e
l:
	*(*uint32)(unsafe.Add(a, uint32(i+d<<2+20))) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d + 1
	m.StepsLeft = b
	return i
a:
	l = z
	goto b
c:
	B = l & 2147483644
	c = y
	p = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	q = O*f + p
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(q)
	C = 4
	D = c + C
	P = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	g = 32
	r = P*f + int64(uint64(q)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(r)
	E = c + 8
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	s = Q*f + int64(uint64(r)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(s)
	F = c + 12
	R = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	t = R*f + int64(uint64(s)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(t)
	j = int64(uint64(t) >> (uint(g) % 64))
	G = c + 16
	H = B - C
	if H != 0 {
		B = H
		c = G
		p = j
		goto m
	}
	if A == 0 {
		k = j
		goto f
	}
	I = G
	u = j
	goto d
g:
	m.StepsLeft = b
	return l0
h:
	i = l0
	goto l
i:
	m.StepsLeft = b - 1
	Fn8128(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	N = 12
	base.MemoryCopy(m, e+N, l0+N, L)
	goto k
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, k int32
	var l, g, h, i, o, F, G, H, I, J, K, L, p, N, O, j int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af, ag, ah, ai, aj int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	k = l1
	l = l2
	g = l3
	h = l4
	i = l5
	o = n
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	p = n
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	j = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = j
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 28
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = y
	k = z
	l = A
	g = B
	h = C
	i = D
	o = E
	goto b
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 28
	m.StepsLeft = e
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(f)+204))
	j = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn4142(m, j, 88, 64)
	a = m.M
	e = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22528
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	m.StepsLeft = e
	return b
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, k int32
	var l, g, h, i, o, F, G, H, I, J, K, L, p, N, O, j int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af, ag, ah, ai, aj int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	k = l1
	l = l2
	g = l3
	h = l4
	i = l5
	o = n
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	p = n
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	j = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = j
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 28
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = y
	k = z
	l = A
	g = B
	h = C
	i = D
	o = E
	goto b
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 28
	m.StepsLeft = e
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(f)+204))
	j = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn4142(m, j, 6, 64)
	a = m.M
	e = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 1536
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	m.StepsLeft = e
	return b
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, z, A, B, C, d, D, E, F, G, H, e, k, l, h, f int32
	var I, J, K, L, N, O, P, n, Q, R, i, q, o, S, r, T int32
	var U, p, V, W, j, X, Y, s, Z, b, aa, t, ab, ac, u, v int32
	var w, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	var x, am, an int64
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	k = l1
	l = l2
	h = l3
	f = l4
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	n = 0
e:
	Q = m.G1
	R = m.G1
	if R != 0 {
		goto f
	}
	i = base.B2i32(l == 150)
g:
	if i != 0 {
		goto h
	}
	q = 1
i:
	o = 0
	S = m.G1
	if base.B2i32(S == o)|base.B2i32(n == o) != 0 {
		goto j
	}
	r = o
k:
	if r != 0 {
		goto l
	}
	p = h
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	j = i
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	b = j
q:
	aa = m.G1
	if aa == 0 {
		goto r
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
	e = D
	k = E
	l = F
	h = G
	f = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = w
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = c
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = P
	goto e
f:
	i = l
	goto g
h:
	q = Q
	goto i
j:
	r = q
	goto k
l:
	m.StepsLeft = c - 1
	T = Fn6202(m, h)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = i
		v = h
		w = 0
		goto a
	}
	p = T
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(e)+204))
	j = W
	goto o
p:
	m.StepsLeft = c - 1
	Y = Fn4142(m, j, 103, 36)
	a = m.M
	c = m.StepsLeft
	s = 1
	Z = m.G1
	if Z == s {
		u = j
		v = p
		w = s
		goto a
	}
	b = Y
	goto q
r:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = x
	*(*int64)(unsafe.Add(a, uint32(b+12))) = x
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	am = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = t + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab&32767 | ac<<15
	m.StepsLeft = c
	return b
}
func Fn787(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ce, a8, ab, r, ac, B, cf, ad, t, cg, ae, a9, ch, ci, af int32
	var ba, cj, ck, ag, bb, cl, cm, bc, C, cn, ah, D, bd, co, s, ai int32
	var E, cp, aj, u, cq, ak, be, cr, cs, al, bf, ct, cu, am, bg, cv int32
	var cw, bh, F, cx, an, G, bi, cy, bj, cz, ao, cA, ap, bk, k, cB int32
	var bl, aq, H, ar, as, bm, cC, I, at, au, bn, cD, bo, cE, av, cF int32
	var aw, cG, cH, bp, bq, cI, cJ, cK, cL, br, cM, cN, cO, cP, cQ, cR int32
	var c, J, bs, v, bt, ax, bu, l, cS, bv, ay, K, az, aA, bw, cT int32
	var L, aB, aC, bx, cU, by, cV, aD, cW, aE, cX, cY, bz, bA, cZ, c0 int32
	var c1, c2, bB, c3, c4, c5, c6, c7, c8, d, N, bC, w, bD, n, c9 int32
	var bE, aF, O, aG, aH, bF, da, P, aI, aJ, bG, db, bH, dc, aK, dd int32
	var aL, de, df, bI, bJ, dg, dh, di, dj, bK, dk, dl, dm, dn, do, dp int32
	var e, Q, bL, x, aM, bM, o, dq, bN, aN, R, aO, aP, bO, dr, S int32
	var aQ, aR, bP, ds, bQ, dt, aS, du, aT, dv, dw, bR, bS, dx, dy, dz int32
	var dA, bT, dB, dC, dD, dE, dF, dG, f, T, bU, y, bV, p, dH, bW int32
	var aU, U, aV, aW, bX, dI, V, aX, aY, bY, dJ, bZ, dK, aZ, dL, a0 int32
	var dM, dN, b0, b1, dO, dP, dQ, dR, b2, dS, dT, dU, dV, dW, dX, g int32
	var W, b3, z, b4, q, dY, b5, a1, X, a2, a3, b6, dZ, Y, a4, a5 int32
	var b7, d0, b8, d1, a6, d2, a7, d3, d4, b9, ca, d5, d6, d7, d8, cb int32
	var d9, ea, eb, ec, ed, ee, h, Z, cc, A, i, aa, cd int32
	if 4294967293 < uint32(l0-1) {
		goto T
	}
	j = l0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = int32(uint32(ce)>>8) & 127
	switch a8 - 105 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	ab = 0
	switch a8 - 25 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		i = ab
	case 18:
		goto aa
	case 20:
		aa = 24
		goto h
	}
a:
	m.StepsLeft = b
	return i
T:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b
	return 0
h:
	cd = *(*int32)(unsafe.Add(a, uint32(j+aa)))
	if uint32(cd-1) < 4294967294 {
		j = cd
		goto U
	}
	goto ab
ac:
	aa = 32
	goto h
B:
	i = 1
	goto a
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if 4294967293 < uint32(b4-1) {
		goto ad
	}
	q = b4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	b5 = int32(uint32(dY)>>8) & 127
	switch b5 - 105 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	a1 = 0
	switch b5 - 25 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		h = a1
	case 18:
		goto ak
	case 20:
		Z = 24
		goto i
	}
b:
	A = h
j:
	if A == 0 {
		goto ac
	}
	goto B
X:
	aM = 1
	bM = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if 4294967293 < uint32(bM-aM) {
		goto al
	}
	o = bM
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = int32(uint32(dq)>>8) & 127
	switch bN - 105 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	aN = 0
	switch bN - 25 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		f = aN
	case 18:
		goto as
	case 20:
		T = 24
		goto k
	}
c:
	y = f
l:
	if y != 0 {
		i = aM
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if 4294967293 < uint32(bV-1) {
		goto at
	}
	p = bV
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = int32(uint32(dH)>>8) & 127
	switch bW - 105 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	aU = 0
	switch bW - 25 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		g = aU
	case 18:
		goto aA
	case 20:
		W = 24
		goto m
	}
d:
	z = g
n:
	if z != 0 {
		i = aM
		goto a
	}
	aa = 36
	goto h
V:
	ax = 1
	bu = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if 4294967293 < uint32(bu-ax) {
		goto aB
	}
	l = bu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	bv = int32(uint32(cS)>>8) & 127
	switch bv - 105 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	ay = 0
	switch bv - 25 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		d = ay
	case 18:
		goto aI
	case 20:
		N = 24
		goto o
	}
e:
	w = d
p:
	if w != 0 {
		i = ax
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if 4294967293 < uint32(bD-1) {
		goto aJ
	}
	n = bD
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = int32(uint32(c9)>>8) & 127
	switch bE - 105 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	aF = 0
	switch bE - 25 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		e = aF
	case 18:
		goto aQ
	case 20:
		Q = 24
		goto q
	}
f:
	x = e
r:
	if x != 0 {
		i = ax
		goto a
	}
	aa = 36
	goto h
aa:
	ap = j
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if 4294967293 < uint32(bk-1) {
		goto aS
	}
	k = bk
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = int32(uint32(cB)>>8) & 127
	switch bl - 105 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	aq = 0
	switch bl - 25 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		c = aq
	case 18:
		goto aZ
	case 20:
		J = 24
		goto s
	}
g:
	v = c
t:
	if v != 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if bt != 0 {
		ap = bt
		goto aR
	}
	m.StepsLeft = b
	return 0
u:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	m.StepsLeft = b
	return base.B2i32(cA != 95)
C:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = cz
	goto u
Z:
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if s == 3889 {
		i = ab
		goto a
	}
	ai = 1
	if uint32(s) < 175 {
		i = ai
		goto a
	}
	if s&14 != 0 {
		i = ai
		goto a
	}
	E = 0
	cp = m.G0
	aj = cp - 16
	if 174 < uint32(s) {
		goto a0
	}
	u = s
a1:
	if u == 0 {
		an = E
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cq) <= uint32(u) {
		an = E
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	be = ak + 20
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if cr&1 == 0 {
		goto a2
	}
	al = be
a3:
	bf = int32(uint32(u) >> 9)
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ct) <= uint32(bf) {
		F = E
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = *(*int32)(unsafe.Add(a, uint32(cu+bf<<2)))
	if am == 0 {
		F = E
		goto E
	}
	bg = am + 20
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cv&1 != 0 {
		goto a4
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = cw
a5:
	F = bh + u&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aj + 12
	if F == 0 {
		goto a6
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F+4)))
	an = cx
D:
	G = an
a7:
	if G == 0 {
		i = ai
		goto a
	}
	bi = G + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if cy&32 == 0 {
		ao = bi
		goto u
	}
	bj = bi
	goto C
Y:
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if r == 3889 {
		i = ab
		goto a
	}
	ac = 1
	if uint32(r) < 175 {
		i = ac
		goto a
	}
	if r&14 != 0 {
		i = ac
		goto a
	}
	B = 0
	cf = m.G0
	ad = cf - 16
	if 174 < uint32(r) {
		goto a8
	}
	t = r
a9:
	if t == 0 {
		ah = B
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg) <= uint32(t) {
		ah = B
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	a9 = ae + 20
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if ch&1 == 0 {
		goto ba
	}
	af = a9
bb:
	ba = int32(uint32(t) >> 9)
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(cj) <= uint32(ba) {
		C = B
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(ck+ba<<2)))
	if ag == 0 {
		C = B
		goto G
	}
	bb = ag + 20
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if cl&1 != 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cm
bd:
	C = bc + t&511<<3 + 8
G:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	if C == 0 {
		goto be
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ah = cn
F:
	D = ah
bf:
	if D == 0 {
		i = ac
		goto a
	}
	bd = D + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if co&32 != 0 {
		bj = bd
		goto C
	}
	ao = bd
	goto u
a8:
	t = int32(uint32(r) >> 4)
	goto a9
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = ci
	goto bb
bc:
	bc = bb
	goto bd
be:
	D = 0
	goto bf
a0:
	u = int32(uint32(s) >> 4)
	goto a1
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	al = cs
	goto a3
a4:
	bh = bg
	goto a5
a6:
	G = 0
	goto a7
aS:
	v = 0
	goto t
bg:
	v = 0
	goto t
s:
	bs = *(*int32)(unsafe.Add(a, uint32(k+J)))
	if uint32(bs-1) < 4294967294 {
		k = bs
		goto aT
	}
	goto bg
bh:
	J = 32
	goto s
H:
	c = 1
	goto g
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cR = Fn787(m, cQ)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto bh
	}
	goto H
aW:
	br = 1
	cM = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cN = Fn787(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		c = br
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cP = Fn787(m, cO)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		c = br
		goto g
	}
	J = 36
	goto s
aU:
	bq = 1
	cI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cJ = Fn787(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		c = bq
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cL = Fn787(m, cK)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		c = bq
		goto g
	}
	J = 36
	goto s
aZ:
	aw = k
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	m.StepsLeft = b - 1
	cH = Fn787(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if bp != 0 {
		aw = bp
		goto bi
	}
	v = 0
	goto t
v:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	v = base.B2i32(cF != 95)
	goto t
I:
	cE = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = cE
	goto v
aY:
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I == 3889 {
		c = aq
		goto g
	}
	at = 1
	if uint32(I) < 175 {
		c = at
		goto g
	}
	if I&14 != 0 {
		c = at
		goto g
	}
	m.StepsLeft = b - 1
	au = Fn6203(m, I)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		c = at
		goto g
	}
	bn = au + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if cD&32 == 0 {
		av = bn
		goto v
	}
	bo = bn
	goto I
aX:
	H = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if H == 3889 {
		c = aq
		goto g
	}
	ar = 1
	if uint32(H) < 175 {
		c = ar
		goto g
	}
	if H&14 != 0 {
		c = ar
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn6203(m, H)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		c = ar
		goto g
	}
	bm = as + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if cC&32 != 0 {
		bo = bm
		goto I
	}
	av = bm
	goto v
aB:
	w = 0
	goto p
bj:
	w = 0
	goto p
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l+N)))
	if uint32(bC-1) < 4294967294 {
		l = bC
		goto aC
	}
	goto bj
bk:
	N = 32
	goto o
J:
	d = 1
	goto e
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c8 = Fn787(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto bk
	}
	goto J
aF:
	bB = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c4 = Fn787(m, c3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		d = bB
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c6 = Fn787(m, c5)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		d = bB
		goto e
	}
	N = 36
	goto o
aD:
	bA = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c0 = Fn787(m, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		d = bA
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c2 = Fn787(m, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		d = bA
		goto e
	}
	N = 36
	goto o
aI:
	aE = l
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	m.StepsLeft = b - 1
	cY = Fn787(m, cX)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if bz != 0 {
		aE = bz
		goto bl
	}
	w = 0
	goto p
w:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	w = base.B2i32(cW != 95)
	goto p
K:
	cV = *(*int32)(unsafe.Add(a, uint32(by)))
	aD = cV
	goto w
aH:
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 3889 {
		d = ay
		goto e
	}
	aB = 1
	if uint32(L) < 175 {
		d = aB
		goto e
	}
	if L&14 != 0 {
		d = aB
		goto e
	}
	m.StepsLeft = b - 1
	aC = Fn6203(m, L)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		d = aB
		goto e
	}
	bx = aC + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if cU&32 == 0 {
		aD = bx
		goto w
	}
	by = bx
	goto K
aG:
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if K == 3889 {
		d = ay
		goto e
	}
	az = 1
	if uint32(K) < 175 {
		d = az
		goto e
	}
	if K&14 != 0 {
		d = az
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn6203(m, K)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		d = az
		goto e
	}
	bw = aA + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if cT&32 != 0 {
		by = bw
		goto K
	}
	aD = bw
	goto w
aJ:
	x = 0
	goto r
bm:
	x = 0
	goto r
q:
	bL = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	if uint32(bL-1) < 4294967294 {
		n = bL
		goto aK
	}
	goto bm
bn:
	Q = 32
	goto q
L:
	e = 1
	goto f
aM:
	do = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dp = Fn787(m, do)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto bn
	}
	goto L
aN:
	bK = 1
	dk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dl = Fn787(m, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		e = bK
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dn = Fn787(m, dm)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		e = bK
		goto f
	}
	Q = 36
	goto q
aL:
	bJ = 1
	dg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dh = Fn787(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		e = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dj = Fn787(m, di)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		e = bJ
		goto f
	}
	Q = 36
	goto q
aQ:
	aL = n
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	m.StepsLeft = b - 1
	df = Fn787(m, de)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if bI != 0 {
		aL = bI
		goto bo
	}
	x = 0
	goto r
x:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	x = base.B2i32(dd != 95)
	goto r
M:
	dc = *(*int32)(unsafe.Add(a, uint32(bH)))
	aK = dc
	goto x
aP:
	P = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if P == 3889 {
		e = aF
		goto f
	}
	aI = 1
	if uint32(P) < 175 {
		e = aI
		goto f
	}
	if P&14 != 0 {
		e = aI
		goto f
	}
	m.StepsLeft = b - 1
	aJ = Fn6203(m, P)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		e = aI
		goto f
	}
	bG = aJ + 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if db&32 == 0 {
		aK = bG
		goto x
	}
	bH = bG
	goto M
aO:
	O = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O == 3889 {
		e = aF
		goto f
	}
	aG = 1
	if uint32(O) < 175 {
		e = aG
		goto f
	}
	if O&14 != 0 {
		e = aG
		goto f
	}
	m.StepsLeft = b - 1
	aH = Fn6203(m, O)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		e = aG
		goto f
	}
	bF = aH + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if da&32 != 0 {
		bH = bF
		goto M
	}
	aK = bF
	goto x
al:
	y = 0
	goto l
bp:
	y = 0
	goto l
k:
	bU = *(*int32)(unsafe.Add(a, uint32(o+T)))
	if uint32(bU-1) < 4294967294 {
		o = bU
		goto am
	}
	goto bp
bq:
	T = 32
	goto k
N:
	f = 1
	goto c
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dG = Fn787(m, dF)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto bq
	}
	goto N
ap:
	bT = 1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dC = Fn787(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		f = bT
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dE = Fn787(m, dD)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		f = bT
		goto c
	}
	T = 36
	goto k
an:
	bS = 1
	dx = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dy = Fn787(m, dx)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		f = bS
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dA = Fn787(m, dz)
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		f = bS
		goto c
	}
	T = 36
	goto k
as:
	aT = o
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	m.StepsLeft = b - 1
	dw = Fn787(m, dv)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if bR != 0 {
		aT = bR
		goto br
	}
	y = 0
	goto l
y:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	y = base.B2i32(du != 95)
	goto l
O:
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aS = dt
	goto y
ar:
	S = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if S == 3889 {
		f = aN
		goto c
	}
	aQ = 1
	if uint32(S) < 175 {
		f = aQ
		goto c
	}
	if S&14 != 0 {
		f = aQ
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn6203(m, S)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		f = aQ
		goto c
	}
	bP = aR + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if ds&32 == 0 {
		aS = bP
		goto y
	}
	bQ = bP
	goto O
aq:
	R = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if R == 3889 {
		f = aN
		goto c
	}
	aO = 1
	if uint32(R) < 175 {
		f = aO
		goto c
	}
	if R&14 != 0 {
		f = aO
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn6203(m, R)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		f = aO
		goto c
	}
	bO = aP + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if dr&32 != 0 {
		bQ = bO
		goto O
	}
	aS = bO
	goto y
at:
	z = 0
	goto n
bs:
	z = 0
	goto n
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if uint32(b3-1) < 4294967294 {
		p = b3
		goto au
	}
	goto bs
bt:
	W = 32
	goto m
P:
	g = 1
	goto d
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dX = Fn787(m, dW)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto bt
	}
	goto P
ax:
	b2 = 1
	dS = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dT = Fn787(m, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		g = b2
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dV = Fn787(m, dU)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		g = b2
		goto d
	}
	W = 36
	goto m
av:
	b1 = 1
	dO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dP = Fn787(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		g = b1
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dR = Fn787(m, dQ)
	a = m.M
	b = m.StepsLeft
	if dR != 0 {
		g = b1
		goto d
	}
	W = 36
	goto m
aA:
	a0 = p
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	m.StepsLeft = b - 1
	dN = Fn787(m, dM)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if b0 != 0 {
		a0 = b0
		goto bu
	}
	z = 0
	goto n
z:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	z = base.B2i32(dL != 95)
	goto n
Q:
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aZ = dK
	goto z
az:
	V = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if V == 3889 {
		g = aU
		goto d
	}
	aX = 1
	if uint32(V) < 175 {
		g = aX
		goto d
	}
	if V&14 != 0 {
		g = aX
		goto d
	}
	m.StepsLeft = b - 1
	aY = Fn6203(m, V)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		g = aX
		goto d
	}
	bY = aY + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if dJ&32 == 0 {
		aZ = bY
		goto z
	}
	bZ = bY
	goto Q
ay:
	U = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if U == 3889 {
		g = aU
		goto d
	}
	aV = 1
	if uint32(U) < 175 {
		g = aV
		goto d
	}
	if U&14 != 0 {
		g = aV
		goto d
	}
	m.StepsLeft = b - 1
	aW = Fn6203(m, U)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		g = aV
		goto d
	}
	bX = aW + 16
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if dI&32 != 0 {
		bZ = bX
		goto Q
	}
	aZ = bX
	goto z
ad:
	A = 0
	goto j
bv:
	A = 0
	goto j
i:
	cc = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if uint32(cc-1) < 4294967294 {
		q = cc
		goto ae
	}
	goto bv
bw:
	Z = 32
	goto i
R:
	h = 1
	goto b
ag:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	ee = Fn787(m, ed)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto bw
	}
	goto R
ah:
	cb = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	ea = Fn787(m, d9)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = cb
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	ec = Fn787(m, eb)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		h = cb
		goto b
	}
	Z = 36
	goto i
af:
	ca = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	d6 = Fn787(m, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = ca
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	d8 = Fn787(m, d7)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		h = ca
		goto b
	}
	Z = 36
	goto i
ak:
	a7 = q
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	m.StepsLeft = b - 1
	d4 = Fn787(m, d3)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if b9 != 0 {
		a7 = b9
		goto bx
	}
	A = 0
	goto j
A:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	A = base.B2i32(d2 != 95)
	goto j
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	a6 = d1
	goto A
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if Y == 3889 {
		h = a1
		goto b
	}
	a4 = 1
	if uint32(Y) < 175 {
		h = a4
		goto b
	}
	if Y&14 != 0 {
		h = a4
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn6203(m, Y)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		h = a4
		goto b
	}
	b7 = a5 + 16
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if d0&32 == 0 {
		a6 = b7
		goto A
	}
	b8 = b7
	goto S
ai:
	X = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if X == 3889 {
		h = a1
		goto b
	}
	a2 = 1
	if uint32(X) < 175 {
		h = a2
		goto b
	}
	if X&14 != 0 {
		h = a2
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn6203(m, X)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		h = a2
		goto b
	}
	b6 = a3 + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if dZ&32 != 0 {
		b8 = b6
		goto S
	}
	a6 = b6
	goto A
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, U, V, W, X, Y, d, Z, aa, ab, ac, ad, e, j, f, G int32
	var r, ae, af, ag, ah, ai, aj, ak, k, al, am, s, g, an, H, t int32
	var ao, ap, aq, ar, as, l, at, au, av, aw, u, v, w, x, ax, ay int32
	var az, aA, aB, aC, aD, y, aE, I, aF, aG, c, aH, J, aI, aJ, K int32
	var z, aK, L, aL, aM, N, O, P, aN, aO, aP, aQ, aR, aS, n, aT int32
	var aU, aV, Q, aW, o, aX, aY, aZ, h, p, a0, R, a1, a2, S, a3 int32
	var A, a4, B, a5, a6, T, a7, a8, a9, ba, bb, C, D, E, F, bc int32
	var bd, be, bf, bg, bh, i, bi, bj, bk int32
	_ = a7
	q = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	j = l1
	f = l2
	G = q
	r = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	k = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	g = G
i:
	an = m.G1
	H = 0
	if base.B2i32(an == H)|base.B2i32(k == H) != 0 {
		goto j
	}
	o = j
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	h = f
	p = r
m:
	a0 = m.G1
	if h != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	B = h
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = Z
	j = ad
	f = aa
	G = ab
	r = ac
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto g
h:
	am = m.G0
	s = am - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	g = s
	goto i
j:
	t = 0
	ao = m.G1
	if ao == 2 {
		goto x
	}
	u = j
	v = f
	w = t
	x = t
y:
	ax = m.G1
	if ax == 2 {
		goto z
	}
	y = t
A:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(y == I) != 0 {
		goto B
	}
	c = x
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	z = w
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(y == 1) != 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		C = j
		D = f
		E = r
		F = 0
		goto a
	}
	o = Q
	goto k
x:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = at
	v = aw
	w = au
	x = av
	goto y
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = P
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	Q = 0
	goto b
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	y = aD
	goto A
B:
	m.StepsLeft = b - 1
	aF = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		N = w
		O = x
		P = 0
		goto c
	}
	c = aF
	goto C
D:
	J = c + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&32 != 0 {
		goto I
	}
	K = J
J:
	z = K
	goto E
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto J
F:
	m.StepsLeft = b - 1
	Fn5719(m, c, z, u, v)
	a = m.M
	b = m.StepsLeft
	L = 1
	aL = m.G1
	if aL == L {
		N = z
		O = c
		P = L
		goto c
	}
	goto G
H:
	Q = c
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	h = aZ
	p = aY
	goto m
n:
	R = a0
	goto o
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
	A = h
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
N:
	B = A
	goto q
K:
	m.StepsLeft = b - 1
	a2 = Fn6212(m, 16814199, 13)
	a = m.M
	b = m.StepsLeft
	S = 1
	a3 = m.G1
	if a3 == S {
		C = o
		D = h
		E = p
		F = S
		goto a
	}
	A = a2
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto s
t:
	T = 1
	m.StepsLeft = b - 1
	a7 = Fn6899(m, p, B, T, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == T {
		C = o
		D = B
		E = p
		F = 2
		goto a
	}
	goto u
v:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	bb = ba | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(bb)
	m.G0 = g + 16
	goto w
}
func Fn876(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, q, ab, ac, ad, c, e, C, ae, af, ag int32
	var ah, ai, aj, ak, k, al, d, am, an, D, E, F, f, g, ao, r int32
	var G, ap, H, aq, ar, as, I, at, J, au, av, l, aw, K, ax, ay int32
	var az, aA, aB, L, aC, aD, n, N, aE, aF, aG, aH, aI, aJ, aK, O int32
	var aL, aM, P, h, aN, aO, s, Q, aP, t, R, u, aQ, S, aR, aS int32
	var v, aT, aU, aV, aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, w int32
	var a4, i, o, p, a5, a6, a7, x, y, z, A, a8, a9, ba, bb, bc int32
	var bd, B, be, bf, bg int32
	j = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	e = j
	C = j
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	k = j
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	F = j
	f = e
	g = d
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(k == H) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	l = c
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	w = l
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	i = w
	o = f
	p = g
a:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ab
	e = ad
	C = ac
	goto f
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = A
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto h
i:
	d = C
	goto j
k:
	if d != 0 {
		i = c
		o = e
		p = d
		goto a
	}
	if c&3 != 0 {
		i = c
		o = e
		p = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		i = c
		o = e
		p = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = D & -2
	F = E
	f = D
	g = E
	goto l
m:
	r = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17273512 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if G != 0 {
		r = G
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17273512)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		x = c
		y = f
		z = g
		A = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	I = c + 20
	if f&1 != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at
C:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	av = *(*int32)(unsafe.Add(a, uint32(au+156)))
	l = av
	goto t
B:
	J = I
	goto C
u:
	K = 0
	ax = m.G1
	if ax == 2 {
		goto D
	}
	n = l
	N = K
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	O = K
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	h = N
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	u = n
K:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(O == S) != 0 {
		goto L
	}
M:
	aS = m.G1
	if aS == 0 {
		goto N
	}
	v = u
c:
	aT = m.G1
	if aT == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	a3 = m.G1
	if a3 == V {
		x = l
		y = f
		z = g
		A = V
		goto b
	}
	w = U
	goto v
D:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aC
	N = aD
	goto E
P:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto d
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto G
H:
	aM = m.G0
	P = aM - 16
	m.G0 = P
	h = P
	goto I
J:
	if n == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+68)))
	s = aO & 16777215
	Q = base.B2i32(255 < uint32(s))
	if Q == 0 {
		goto R
	}
	R = Q
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	u = R
	goto K
Q:
	v = 2
	goto c
R:
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	t = Fn1363(m, aP, s)
	a = m.M
	b = m.StepsLeft
	if t != 2 {
		v = t
		goto c
	}
	R = t
	goto S
L:
	m.StepsLeft = b - 1
	Fn2289(m, 16792301, h)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = h + 16
	U = v
	goto d
w:
	m.StepsLeft = b
	return w
x:
	m.StepsLeft = b - 1
	Fn2296(m, i, 16818012)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		x = i
		y = o
		z = p
		A = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn946(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, E, af, ag, c, F, ah, ai, aj, ak, al int32
	var am, an, g, ao, h, ap, x, i, aq, G, y, ar, H, as, at, l int32
	var au, av, aw, ax, ay, n, az, aA, aB, aC, d, e, j, I, aD, aE int32
	var aF, aG, aH, aI, aJ, z, aK, f, aL, aM, J, K, L, o, p, aN int32
	var A, N, aO, O, aP, aQ, aR, P, aS, Q, q, r, aT, aU, B, aV int32
	var R, aW, aX, S, T, U, V, aY, aZ, a0, a1, a2, a3, s, a4, a5 int32
	var a6, W, X, a7, t, a8, a9, k, ba, bb, bc, Y, bd, be, C, bf int32
	var bg, bh, u, v, w, bi, bj, bk, bl, bm, bn, Z, bo, bp, bq int32
	D = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	c = l0
	F = D
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	g = D
i:
	ao = m.G1
	if ao != 0 {
		goto j
	}
	h = base.B2i32(c == 0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	i = h
m:
	aq = m.G1
	if i != 0 {
		goto n
	}
	G = 1
o:
	y = 0
	ar = m.G1
	if base.B2i32(ar == y)|base.B2i32(g == y) != 0 {
		goto p
	}
	H = y
q:
	if H != 0 {
		goto r
	}
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	t = i
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	k = t
b:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	Y = k
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	C = c
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = af
	F = ag
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto i
j:
	h = F
	goto k
l:
	if h != 0 {
		k = h
		goto b
	}
	if c&3 != 0 {
		k = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&2048 != 0 {
		k = x
		goto b
	}
	i = base.B2i32(x&16415 != 16389)
	goto m
n:
	G = aq
	goto o
p:
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = c
		v = i
		w = 0
		goto a
	}
	goto s
t:
	l = 0
	au = m.G1
	if au == 2 {
		goto F
	}
	d = c
	e = 17277756
	j = l
	I = l
G:
	aD = m.G1
	if aD == 2 {
		goto H
	}
	z = l
I:
	aK = m.G1
	if aK != 0 {
		goto J
	}
	f = base.B2i32(d == 0)
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	L = l
	o = j
	p = f
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(z == O) != 0 {
		goto P
	}
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
S:
	aR = m.G1
	if aR == 0 {
		goto T
	}
	q = o
	r = p
c:
	aT = m.G1
	if aT == 0 {
		goto U
	}
	B = e
V:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto W
	}
X:
	aX = m.G1
	if aX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a7 = m.G1
	if a7 == X {
		u = c
		v = i
		w = X
		goto a
	}
	t = W
	goto u
F:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = az
	e = aA
	j = aC
	I = aB
	goto G
e:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	W = 0
	goto d
H:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto I
J:
	f = I
	goto K
L:
	if f != 0 {
		q = j
		r = f
		goto c
	}
	if d&3 != 0 {
		q = j
		r = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM&31 != 12 {
		q = j
		r = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = J & -2
	L = K
	o = J
	p = K
	goto M
N:
	A = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == A {
		goto S
	}
	N = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if N != 0 {
		A = N
		goto Z
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn2295(m, p, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		S = e
		T = o
		U = p
		V = 0
		goto e
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	P = d + 20
	if o&1 != 0 {
		goto aa
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aS
ab:
	W = Q
	goto d
aa:
	Q = P
	goto ab
U:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aU
	goto V
W:
	m.StepsLeft = b - 1
	Fn2296(m, d, B)
	a = m.M
	b = m.StepsLeft
	R = 1
	aW = m.G1
	if aW == R {
		S = B
		T = q
		U = r
		V = R
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if t == 0 {
		Y = t
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 & -196609
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = c
		v = k
		w = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	C = be
	goto B
C:
	m.StepsLeft = b - 1
	Fn2269(m, C, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = C
		v = Y
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn952(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ab, ac, ad, ae, af, u, ag, ah, ai, d, v, w, aj, ak, al int32
	var am, an, ao, ap, i, aq, H, j, ar, as, at, au, av, k, aw, ax int32
	var ay, az, c, e, h, I, aA, aB, aC, aD, aE, aF, aG, x, aH, f int32
	var aI, aJ, J, K, L, l, n, aK, y, N, aL, O, aM, aN, aO, P int32
	var aP, Q, o, p, aQ, aR, z, aS, R, aT, aU, S, T, U, V, aV int32
	var aW, aX, aY, aZ, a0, q, a1, a2, a3, W, a4, g, a5, r, a6, a7 int32
	var a8, X, a9, Y, ba, bb, Z, bc, s, bd, aa, be, bf, A, bg, bh int32
	var B, bi, bj, bk, C, D, E, F, bl, bm, bn, bo, bp, bq, G, br int32
	var bs, bt int32
	t = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = l0
	v = t
	w = t
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = t
i:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(i == H) != 0 {
		goto j
	}
	g = v
k:
	a5 = m.G1
	if a5 != 0 {
		goto l
	}
	r = base.B2i32(g == 0)
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	s = d
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	A = s
c:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	B = A
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = ag
	v = ai
	w = ah
	goto g
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	m.StepsLeft = b
	return 0
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = ap
	goto i
j:
	j = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	c = d
	e = 17277756
	h = j
	I = j
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	x = j
A:
	aH = m.G1
	if aH != 0 {
		goto B
	}
	f = base.B2i32(c == 0)
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	L = j
	l = h
	n = f
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
G:
	aL = m.G1
	O = 0
	if base.B2i32(aL == O)|base.B2i32(x == O) != 0 {
		goto H
	}
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	o = l
	p = n
b:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	z = e
N:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		C = d
		D = v
		E = w
		F = 0
		goto a
	}
	g = W
	goto k
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = aw
	e = ax
	h = az
	I = ay
	goto y
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = V
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	W = 0
	goto d
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = aG
	goto A
B:
	f = I
	goto C
D:
	if f != 0 {
		o = h
		p = f
		goto b
	}
	if c&3 != 0 {
		o = h
		p = f
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		o = h
		p = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	L = K
	l = J
	n = K
	goto E
F:
	y = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == y {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if N != 0 {
		y = N
		goto R
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2295(m, n, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = e
		T = l
		U = n
		V = 0
		goto e
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	P = c + 20
	if l&1 != 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP
T:
	W = Q
	goto d
S:
	Q = P
	goto T
M:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aR
	goto N
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, z)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		S = z
		T = o
		U = p
		V = R
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = w
	goto m
n:
	if r != 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[4]))
		s = bc
		goto o
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a7&1 == 0 {
		A = d
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	a9 = base.B2i32(X&1 == 0)
	if X&1 == 0 {
		A = a9
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 2 {
		goto U
	}
V:
	Z = 6
W:
	m.StepsLeft = b
	return Z
U:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb < ba {
		Z = 0
		goto W
	}
	goto V
p:
	m.StepsLeft = b - 1
	Fn2269(m, s, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		C = s
		D = g
		E = r
		F = aa
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	B = bh
	goto t
u:
	m.StepsLeft = b - 1
	Fn2269(m, B, 16846575, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		C = B
		D = g
		E = r
		F = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ag, ah, ai, aj, ak, al, am, p, an, ao, ap, aq, ar, as, at int32
	var q, au, C, av, aw, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, D, h, aK, aL, aM, aN, aO, i, aP, aQ, aR, aS int32
	var c, d, f, E, aT, aU, aV, aW, aX, aY, aZ, s, a0, e, a1, a2 int32
	var F, G, H, j, k, a3, t, I, a4, J, a5, a6, a7, K, a8, L int32
	var l, n, a9, ba, u, bb, N, bc, bd, O, P, Q, R, be, bf, bg int32
	var bh, bi, bj, o, bk, bl, bm, S, bn, v, bo, bp, w, bq, T, br int32
	var bs, U, V, bt, bu, bv, bw, bx, W, by, bz, bA, bB, bC, bD, bE int32
	var x, bF, bG, bH, bI, bJ, X, bK, bL, Y, Z, bM, bN, bO, bP, bQ int32
	var bR, bS, aa, bT, bU, y, bV, bW, bX, z, A, bY, ab, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ac, b7, b8, b9, ad, ca, cb, ae, cc, cd, ce int32
	var cf, cg, af, ch, ci, cj, ck, cl int32
	B = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	p = l2
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	q = B
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(q == C) != 0 {
		goto k
	}
l:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	cb = m.G1
	if cb == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto h
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ae
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + af
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = p
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + af
	m.StepsLeft = b
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = at
	goto j
k:
	av = m.G1
	if av == 2 {
		goto p
	}
	g = p
q:
	aC = m.G1
	if aC == 2 {
		goto r
	}
	r = B
s:
	aJ = m.G1
	D = 0
	if base.B2i32(aJ == D)|base.B2i32(r == D) != 0 {
		goto t
	}
	v = g
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	w = v
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
c:
	bD = m.G1
	if bD == 1 {
		ae = 0
		goto b
	}
	goto l
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto q
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = V
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + W
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = U
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + W
	goto c
r:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	goto s
t:
	h = 0
	aK = m.G1
	if aK == 2 {
		goto A
	}
	c = g
	d = 17277756
	f = h
	E = h
B:
	aT = m.G1
	if aT == 2 {
		goto C
	}
	s = h
D:
	a0 = m.G1
	if a0 != 0 {
		goto E
	}
	e = base.B2i32(c == 0)
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	H = h
	j = f
	k = e
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
J:
	a4 = m.G1
	J = 0
	if base.B2i32(a4 == J)|base.B2i32(s == J) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	l = j
	n = k
a:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	u = d
Q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = m.G1
	if bn == 1 {
		U = g
		V = 0
		goto d
	}
	v = S
	goto u
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aP
	d = aQ
	f = aS
	E = aR
	goto B
f:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = R
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	S = 0
	goto e
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto D
E:
	e = E
	goto F
G:
	if e != 0 {
		l = f
		n = e
		goto a
	}
	if c&3 != 0 {
		l = f
		n = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 12 {
		l = f
		n = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	j = F
	k = G
	goto H
I:
	t = H
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if I != 0 {
		t = I
		goto U
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn2295(m, k, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		O = d
		P = j
		Q = k
		R = 0
		goto f
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	K = c + 20
	if j&1 != 0 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a8
W:
	S = L
	goto e
V:
	L = K
	goto W
P:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	u = ba
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2296(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	bc = m.G1
	if bc == N {
		O = u
		P = l
		Q = n
		R = N
		goto f
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if v != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	w = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn2269(m, w, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	T = 1
	br = m.G1
	if br == T {
		U = w
		V = T
		goto d
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	Y = x
	Z = x
Y:
	bM = m.G1
	if bM == 2 {
		goto Z
	}
	aa = x
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	z = Y
	A = Z
ac:
	bY = m.G1
	ab = 0
	if base.B2i32(bY == ab)|base.B2i32(aa == ab) != 0 {
		goto ad
	}
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
ag:
	ad = 1
	ca = m.G1
	if ca == ad {
		ae = ad
		goto b
	}
	goto n
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	bL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bL
	Z = bK
	goto Y
ah:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto ag
Z:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aa = bS
	goto aa
ab:
	bU = m.G0
	y = bU - 16
	m.G0 = y
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	bW = Fn2427(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bX = Fn6203(m, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	z = bV
	A = y
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2269(m, z, 16858377, A)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, d, au, av, aw, ax, ay, h, t, u, v int32
	var I, az, aA, aB, aC, aD, aE, aF, w, aG, i, aH, J, K, j, e int32
	var L, k, aI, aJ, l, aK, N, aL, aM, x, aN, O, P, y, n, Q int32
	var o, z, A, B, aO, R, C, S, T, U, aP, V, p, W, X, Y int32
	var aQ, D, aR, aS, aT, aU, aV, E, aW, aX, aY, f, Z, aa, aZ, a0 int32
	var a1, a2, a3, a4, a5, ab, a6, ac, a7, q, r, a8, ad, F, a9, ba int32
	var c, bb, G, ae, bc, af, ag, bd, be, bf, bg, bh, bi, H, bj, bk int32
	var bl, ah, ai, bm, aj, bn, ak, al, am, an, ao, bo, bp, bq, br, bs int32
	var bt, g, bu, bv, bw int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	t = l1
	u = l2
	v = s
	I = s
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	w = s
f:
	aG = m.G1
	if aG != 0 {
		goto g
	}
	i = base.B2i32(0 < h)
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	J = h
	K = i
j:
	j = J
	e = t
	L = v
	k = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	if aI == 0 {
		goto l
	}
	l = L
m:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(w == N) != 0 {
		goto n
	}
	x = l
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	o = j
	z = e
	A = x
	B = k
q:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)&base.B2i32(o+1073741824 < R) != 0 {
		p = o
		W = z
		X = A
		Y = B
		goto r
	}
	C = o
	S = z
	T = A
	U = B
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	p = C
	W = S
	X = T
	Y = U
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	aj = p
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = au
	t = ay
	u = av
	v = ax
	I = aw
	goto d
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ao
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	w = aF
	goto f
g:
	i = I
	goto h
i:
	if i != 0 {
		J = 0
		K = h + 1
		goto j
	}
	C = 0
	S = t
	T = v
	U = i
	goto s
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = aJ
	goto m
n:
	m.StepsLeft = b - 1
	aL = Fn997(m, u, l)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		ak = j
		al = e
		am = l
		an = k
		ao = 0
		goto a
	}
	x = aL
	goto o
p:
	O = j + x
	P = e + 4
	y = 1
	n = k - y
	Q = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		j = O
		e = P
		L = Q
		k = n
		goto k
	}
	o = O
	z = P
	A = Q
	B = n
	goto q
t:
	V = 1
	m.StepsLeft = b
	return C<<(uint(V)%32) | V
u:
	D = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	f = p
	Z = D
	aa = D
y:
	aZ = m.G1
	if aZ == 2 {
		goto z
	}
	ab = D
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	q = Z
	r = aa
C:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ab == ad) != 0 {
		goto D
	}
	c = q
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = 1
	bm = m.G1
	if bm == ai {
		ak = p
		al = W
		am = X
		an = Y
		ao = ai
		goto a
	}
	aj = ah
	goto v
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = aW
	Z = aX
	aa = aY
	goto y
G:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ah = 0
	goto b
z:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ab = a5
	goto A
B:
	ac = f >> 31
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	q = a7
	r = ac ^ f - ac
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	a9 = Fn1529(m, q, F, F)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == F {
		goto G
	}
	c = a9
	goto E
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&16384 != 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	af = G
	ag = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	if f < 0 {
		goto J
	}
K:
	ah = c
	goto b
H:
	ae = G&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
	ag = r
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = af & -8193
	goto K
w:
	m.StepsLeft = b
	return aj
}
func Fn1047(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, l, G, H, n, aR int32
	var aS, aT, aU, aV, aW, aX, o, aY, Z, p, aZ, a0, a1, a2, a3, q int32
	var a4, a5, a6, a7, c, e, g, aa, a8, a9, ba, bb, bc, bd, be, I int32
	var bf, f, bg, bh, ab, ac, ad, r, s, bi, J, ae, bj, af, bk, bl int32
	var bm, ag, bn, ah, t, u, bo, bp, K, bq, ai, br, bs, aj, ak, al int32
	var am, bt, bu, bv, bw, bx, by, v, bz, bA, bB, an, bC, h, bD, ao int32
	var w, x, bE, ap, aq, y, z, A, B, bF, L, ar, C, bG, N, bH int32
	var bI, bJ, bK, bL, O, bM, bN, bO, i, as, at, bP, bQ, bR, bS, bT int32
	var bU, bV, au, bW, av, bX, D, E, bY, aw, P, bZ, b0, d, b1, Q int32
	var ax, b2, ay, az, b3, b4, b5, b6, b7, b8, R, b9, ca, cb, aA, aB int32
	var cc, aC, aD, S, cd, aE, aF, aG, aH, ce, cf, T, cg, ch, ci, U int32
	var V, W, X, Y, cj, ck, cl, cm, cn, co, F, cp, cq, cr int32
	j = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	l = l0
	G = j
	H = j
	n = j
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	o = j
i:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(o == Z) != 0 {
		goto j
	}
	h = l
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	w = G
	x = H
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	y = h
	z = w
	A = x
	B = n
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	C = y
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	aC = z
s:
	aD = C
	S = aC
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	aE = aD
	aF = S
	aG = A
	aH = B
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	T = aE
x:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aN
	G = aQ
	H = aO
	n = aP
	goto g
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = Y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	o = aX
	goto i
j:
	p = 0
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	c = l
	e = 17277820
	g = p
	aa = p
C:
	a8 = m.G1
	if a8 == 2 {
		goto D
	}
	I = p
E:
	bf = m.G1
	if bf != 0 {
		goto F
	}
	f = base.B2i32(c == 0)
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	ad = p
	r = g
	s = f
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
K:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(I == af) != 0 {
		goto L
	}
M:
	bl = m.G1
	if bl == 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	t = r
	u = s
b:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	K = e
R:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(I == 1) != 0 {
		goto S
	}
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		U = l
		V = G
		W = H
		X = n
		Y = 0
		goto a
	}
	h = an
	goto k
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = a4
	e = a5
	g = a7
	aa = a6
	goto C
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = am
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	an = 0
	goto c
D:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = be
	goto E
F:
	f = aa
	goto G
H:
	if f != 0 {
		t = g
		u = f
		goto b
	}
	if c&3 != 0 {
		t = g
		u = f
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		t = g
		u = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	ad = ac
	r = ab
	s = ac
	goto I
J:
	J = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == J {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ae != 0 {
		J = ae
		goto V
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn2295(m, s, e)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = e
		ak = r
		al = s
		am = 0
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ag = c + 20
	if r&1 != 0 {
		goto W
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bn
X:
	an = ah
	goto c
W:
	ah = ag
	goto X
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	K = bp
	goto R
S:
	m.StepsLeft = b - 1
	Fn2296(m, c, K)
	a = m.M
	b = m.StepsLeft
	ai = 1
	br = m.G1
	if br == ai {
		aj = K
		ak = t
		al = u
		am = ai
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = base.B2i32(ao == 2)
	x = ao
	goto m
n:
	if w != 0 {
		aE = h
		aF = w
		aG = x
		aH = n
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ap
	z = 1
	A = aq
	B = base.B2i32(aq <= ap)
	goto o
p:
	if B != 0 {
		aD = y
		S = z
		goto t
	}
	L = A - y
	if !(0 <= L+1073741824) {
		C = L
		goto q
	}
	ar = 1
	m.StepsLeft = b
	return L<<(uint(ar)%32) | ar
r:
	N = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	i = C
	as = N
	at = N
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	au = N
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	D = as
	E = at
ad:
	bY = m.G1
	aw = 0
	if base.B2i32(bY == aw)|base.B2i32(au == aw) != 0 {
		goto ae
	}
	d = D
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	cc = m.G1
	if cc == aB {
		U = C
		V = z
		W = A
		X = B
		Y = aB
		goto a
	}
	aC = aA
	goto s
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i = bM
	as = bN
	at = bO
	goto Z
ah:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = E
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aA = 0
	goto e
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	au = bV
	goto ab
ac:
	av = i >> 31
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	D = bX
	E = av ^ i - av
	goto ad
ae:
	P = 1
	m.StepsLeft = b - 1
	bZ = Fn1529(m, D, P, P)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == P {
		goto ah
	}
	d = bZ
	goto af
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&16384 != 0 {
		goto ai
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = E
	ay = Q
	az = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = az
	if i < 0 {
		goto ak
	}
al:
	aA = d
	goto e
ai:
	ax = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = ax
	az = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = ay & -8193
	goto al
u:
	m.StepsLeft = b
	return S
w:
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	T = cf
	goto x
y:
	m.StepsLeft = b - 1
	Fn2269(m, T, 16794616, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		U = T
		V = aF
		W = aG
		X = aH
		Y = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1164(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, J, K, L, N, O, i, P, Q, R, S, b, t, u, v, T int32
	var U, V, W, X, Y, Z, o, aa, p, d, ab, ac, w, g, ad, ae int32
	var x, q, h, j, y, af, ag, k, ah, z, ai, aj, ak, al, A, B int32
	var r, s, am, an, l, ao, C, ap, aq, D, E, e, ar, F, G, H int32
	var I, as, at, au, av, aw, ax, n, ay, az, aA int32
	f = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	b = l0
	t = f
	u = f
	v = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	p = t
	d = v
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	q = p
	h = u
	j = d
	y = f
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	k = q
l:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(o == z) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	A = k
	B = h
p:
	r = A
	s = B
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	l = j
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	E = l
w:
	e = E
a:
	ar = m.G1
	if ar == 0 {
		goto x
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
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = P
	t = Q
	u = S
	v = R
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	m.StepsLeft = c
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
	p = base.B2i32(b == 0)
	d = -2
	goto h
i:
	if p != 0 {
		e = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ac == 0 {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		e = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad != b {
		e = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 31 < uint32(ae-16180) {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+56))
	q = g
	h = w
	j = x
	y = base.B2i32(x == 0)
	goto j
k:
	if y != 0 {
		r = q
		s = h
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = ag
	goto l
m:
	m.StepsLeft = c - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, k, j)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		F = k
		G = h
		H = j
		I = 0
		goto b
	}
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = al
	B = ak
	goto p
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = an
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, l, r)
	a = m.M
	c = m.StepsLeft
	C = 1
	ap = m.G1
	if ap == C {
		F = r
		G = s
		H = l
		I = C
		goto b
	}
	goto u
v:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = D
	goto w
x:
	m.StepsLeft = c
	return e
}
func Fn1184(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, U, V, W, X, Y, r, Z, aa, ab, c, g, B, ac, ad, ae int32
	var af, ag, ah, ai, l, aj, d, ak, al, C, D, E, h, i, am, s int32
	var F, an, G, ao, ap, aq, H, ar, I, as, n, at, J, au, av, aw int32
	var ax, ay, K, az, aA, e, L, aB, aC, aD, aE, aF, aG, aH, N, aI int32
	var O, aJ, o, aK, P, t, aL, aM, f, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, u, T, aY, v, aZ, j, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	k = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	c = l0
	g = k
	B = k
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	l = k
g:
	aj = m.G1
	if aj != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	E = k
	h = g
	i = d
k:
	am = m.G1
	if am == 0 {
		goto l
	}
m:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(l == G) != 0 {
		goto n
	}
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	n = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	v = n
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	j = v
	p = h
	q = i
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = Z
	g = ab
	B = aa
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	l = ai
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		j = c
		p = g
		q = d
		goto a
	}
	if c&3 != 0 {
		j = c
		p = g
		q = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		j = c
		p = g
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C & -2
	E = D
	h = C
	i = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17884984 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, i, 17884984)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		w = c
		x = h
		y = i
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if h&1 != 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ar
B:
	as = *(*int32)(unsafe.Add(a, uint32(I)+36))
	n = as
	goto s
A:
	I = H
	goto B
t:
	J = 0
	au = m.G1
	if au == 2 {
		goto C
	}
	e = n
	L = J
D:
	aB = m.G1
	if aB == 2 {
		goto E
	}
	N = J
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	o = L
H:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(N == P) != 0 {
		goto I
	}
	f = o
J:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = 1
	aY = m.G1
	if aY == T {
		w = n
		x = h
		y = i
		z = T
		goto b
	}
	v = u
	goto u
C:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e = az
	L = aA
	goto D
L:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	u = 0
	goto c
E:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	N = aH
	goto F
G:
	if !(uint32(e) <= 1073741823) {
		aJ = *(*int32)(unsafe.Add(a, _consts[6]))
		o = aJ
		goto H
	}
	O = 1
	u = e<<(uint(O)%32) | O
	goto c
I:
	t = 1
	m.StepsLeft = b - 1
	aL = Fn1529(m, o, t, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == t {
		goto L
	}
	f = aL
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q&16384 != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = e
	R = 1
N:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = R
	u = f
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q&-16744449 | 32768
	R = e
	goto N
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn2296(m, j, 16834021)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = j
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1336(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, b, D, E int32
	var h, q, i, ad, ae, af, ag, ah, ai, aj, r, ak, s, al, F, G int32
	var j, t, am, u, v, w, H, an, g, k, l, n, o, ao, I, ap int32
	var aq, x, ar, y, z, A, B, C, as, at, J, au, K, p, av, L int32
	var N, O, P, Q, R, aw, ax, ay, az, aA, aB, f, aC, aD, aE int32
	d = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	b = l0
	D = d
	E = d
	h = d
	q = d
	i = d
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	r = d
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	s = base.B2i32(b == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	j = s
	t = E
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	g = j
	k = t
	l = h
	n = q
	o = i
m:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(r == I) != 0 {
		goto n
	}
	x = k
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	y = g
	z = x
	A = l
	B = n
	C = o
b:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	K = b
s:
	p = K
a:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = X
	D = Y
	E = ac
	h = Z
	q = aa
	i = ab
	goto e
c:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 24
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = aj
	goto g
h:
	s = D
	goto i
j:
	if s != 0 {
		p = b
		goto a
	}
	if b&3 != 0 {
		p = b
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = F & 2048
	if G != 0 {
		p = b
		goto a
	}
	j = F & 16789504
	t = G
	goto k
l:
	if j != 0 {
		y = j
		z = t
		A = h
		B = q
		C = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w <= u {
		y = u
		z = w
		A = h
		B = v
		C = i
		goto b
	}
	H = b + 20
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	g = u
	k = w
	l = an
	n = v
	o = H
	goto m
n:
	m.StepsLeft = c - 1
	ap = Fn2886(m, l, g, 4, k)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		L = g
		N = k
		O = l
		P = n
		Q = o
		R = 0
		goto c
	}
	x = ap
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	goto q
r:
	m.StepsLeft = c - 1
	at = Fn4351(m, b)
	a = m.M
	c = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		L = y
		N = z
		O = A
		P = B
		Q = C
		R = J
		goto c
	}
	K = at
	goto s
t:
	m.StepsLeft = c
	return p
}
func Fn1410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, F, G, H, c, I, J, K, L, N, O, P, f, k int32
	var q, r, s, t, u, Q, R, S, T, U, V, W, v, X, w, x int32
	var y, h, l, z, g, i, Y, A, Z, aa, B, ab, j, n, o, ac int32
	var C, ad, ae, p, af, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	e = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	k = l1
	q = e
	r = e
	s = e
	t = e
	u = e
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	v = e
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	x = r
	y = s
	h = t
	l = u
g:
	z = q
	g = x
	i = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = z
	n = g
	o = i
j:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	p = j
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 28
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = I
	k = P
	q = J
	r = K
	s = L
	t = N
	u = O
	goto c
p:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 28
	m.StepsLeft = b
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = W
	goto e
f:
	w = 0
	x = w
	y = w
	h = f + 12
	l = f + 20
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&8192 == 0 {
		goto q
	}
	if uint32(g) < uint32(int32(uint32(A)>>15)&127) {
		B = h
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	ab = *(*int32)(unsafe.Add(a, uint32(B+i)))
	j = ab
	n = g + 1
	o = i + 4
	goto j
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	B = aa
	goto a
q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if g < Z {
		goto r
	}
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	ad = Fn1399(m, j, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto p
	}
	p = ad
	goto l
m:
	ag = base.B2i32(p == 0)
	if p == 0 {
		z = ag
		g = n
		i = o
		goto h
	}
	goto n
o:
	m.StepsLeft = b
	return 6
}
func Fn1514(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, t, b, u, v, N int32
	var O, P, Q, R, S, T, w, U, k, V, l, n, f, x, o, W int32
	var X, g, p, Y, y, Z, aa, z, ab, ac, A, q, h, ad, r, B int32
	var ae, s, af, C, ag, i, ah, ai, aj, ak, al, am, j, an, ao, ap int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	t = l0
	b = l1
	u = d
	v = d
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	w = d
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	n = t
	f = u
	x = d
	o = v
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	g = n
	p = o
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(w == y) != 0 {
		goto j
	}
	z = f
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
	A = g
m:
	q = A
	h = z
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = I
	b = J
	u = L
	v = K
	goto c
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	m.StepsLeft = c
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	w = T
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = V
r:
	n = k
	f = 0
	x = base.B2i32(l < 2)
	o = l
	goto g
q:
	l = int32(uint32(k)>>15) & 127
	goto r
h:
	if x != 0 {
		q = n
		h = f
		goto n
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	g = X
	p = o - 1
	goto i
j:
	m.StepsLeft = c - 1
	Z = Fn5054(m, g, p)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto p
	}
	z = Z
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ac
	goto m
o:
	r = 2
	B = q & 8192
	if B != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ae
t:
	if s == 0 {
		i = r
		goto a
	}
	if h < 0 {
		i = r
		goto a
	}
	if s <= h {
		i = r
		goto a
	}
	if B != 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = af
v:
	ag = *(*int32)(unsafe.Add(a, uint32(C+h<<2)))
	i = ag
a:
	m.StepsLeft = c
	return i
s:
	s = int32(uint32(q)>>15) & 127
	goto t
u:
	C = b + 12
	goto v
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aq, ar, as, at, au, j, av, aw, ax, ay, az, aA, d, h, e int32
	var c, k, g, aB, aC, aD, aE, aF, aG, aH, p, aI, D, aJ, E, F int32
	var l, G, f, s, t, i, H, u, o, I, J, v, q, K, w, L int32
	var N, aK, O, x, P, aL, r, Q, R, S, T, aM, aN, U, aO, aP int32
	var aQ, aR, V, aS, aT, aU, W, aV, y, aW, aX, aY, aZ, a0, a1, n int32
	var a2, a3, a4 int32
	var a5, X, Y, Z, z, a6, aa, ab, ac, A, ad, a7, ae, af, a8, ag int64
	var ah, ai, aj, ak, B, a9, al, am, ba, an, ao, ap int64
	_ = aK
	C = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	d = l0
	h = l1
	e = l2
	c = l3
	k = l4
	g = l5
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	p = C
k:
	aI = m.G1
	if aI != 0 {
		goto l
	}
	D = base.B2i32(uint32(g) < uint32(c))
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
o:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(p == U) != 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)&base.B2i32(69 < uint32(g)) != 0 {
		goto d
	}
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
d:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
e:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = av
	h = aw
	e = ax
	c = ay
	k = az
	g = aA
	goto i
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = g
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = aH
	goto k
l:
	D = C
	goto m
n:
	if D != 0 {
		goto s
	}
	if 69 < uint32(c) {
		goto d
	}
	if e != k {
		goto f
	}
	if c != g {
		goto f
	}
	E = 0
	if h == E {
		goto g
	}
	F = h << 2
	if F == 0 {
		goto g
	}
	base.MemoryFill(m, d, int32(0), F)
g:
	if c == 0 {
		goto b
	}
	l = c - 1
	if l != 0 {
		goto x
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(e+l<<2)))
	if Q == 0 {
		goto b
	}
	R = d + l<<3
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	an = base.I64_extend_i32_u(Q)
	ao = ba + an*an
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(ao)
	ap = int64(uint64(ao) >> 32)
	if ap == 0 {
		goto b
	}
	S = 2
	T = d + l<<(uint(S)%32) + c<<(uint(S)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + base.I32_wrap_i64(ap)
b:
	m.StepsLeft = b
	return
f:
	goto o
x:
	G = 2
	f = E
	s = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f << 2
	i = *(*int32)(unsafe.Add(a, uint32(e+t)))
	if i == 0 {
		goto A
	}
	H = d + f<<3
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	X = base.I64_extend_i32_u(i)
	Y = a5 + X*X
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(Y)
	u = 1
	o = f + u
	Z = int64(uint64(Y) >> 32)
	z = base.I64_extend_i32_u(i << (uint(u) % 32))
	if (l-f)&u != 0 {
		goto B
	}
	A = Z
	v = o
C:
	if f != c-G {
		goto D
	}
	B = A
E:
	if B == 0 {
		r = o
		goto c
	}
	x = t + (d + c<<(uint(G)%32))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	al = B + a9
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(al)
	am = int64(uint64(al) >> 32)
	if am == 0 {
		r = o
		goto c
	}
	P = x + 4
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + base.I32_wrap_i64(am)
	r = o
c:
	if l != r {
		f = f + 1
		s = s + 4
		goto z
	}
	goto y
A:
	r = f + 1
	goto c
B:
	I = o << 2
	J = I + (d + t)
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(I+e))))
	ab = Z + a6 + aa*z
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(ab)
	if i < 0 {
		goto F
	}
	ac = 0
G:
	A = int64(uint64(ab)>>32) + ac
	v = f + 2
	goto C
F:
	ac = aa
	goto G
D:
	q = v << 2
	ad = A
	K = c - v
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = q + s
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	L = q + e
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	af = ad + a7 + ae*z
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(af)
	N = w + 4
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	aK = base.B2i32(i < 0)
	if i < 0 {
		goto I
	}
	ag = 0
J:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(L+4))))
	ai = a8 + (int64(uint64(af)>>32) + ag) + ah*z
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(ai)
	if i < 0 {
		goto K
	}
	aj = 0
L:
	ak = int64(uint64(ai)>>32) + aj
	O = K - 2
	if O != 0 {
		q = q + 8
		ad = ak
		K = O
		goto H
	}
	B = ak
	goto E
I:
	ag = ae
	goto J
K:
	aj = ah
	goto L
p:
	m.StepsLeft = b - 1
	Fn1618(m, d, h, e, c, k, g)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		y = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn1618(m, d, h, k, g, e, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aS = m.G1
	if aS == V {
		y = V
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return
w:
	W = 0
	m.StepsLeft = b - 1
	Fn1531(m, d, h, e, c, k, g, W, W)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		y = 2
		goto a
	}
	goto e
	goto e
}
func Fn1566(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, v, w, x, y, z, g, A, j, B, C, D, E, F, G, H int32
	var k, I, l, J, f, K, n, o, L, N, b, O, p, q, r, P int32
	var s, Q, R, S, T, U, V, W, h, X, Y, Z int32
	var aa, ab, e, t, u, c int64
	i = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	e = l0
	j = i
	t = 0
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = i
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	f = j
	c = t
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	b = f
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = aa
	j = A
	t = ab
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
	*(*int64)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = c
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = d
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto d
e:
	if !(uint64(e+1073741824) <= 2147483647) {
		u = e >> 63
		J = *(*int32)(unsafe.Add(a, _consts[6]))
		f = J
		c = u ^ e - u
		goto f
	}
	l = 1
	m.StepsLeft = d
	return base.I32_wrap_i64(e)<<(uint(l)%32) | l
g:
	o = 1
	m.StepsLeft = d - 1
	L = Fn1529(m, f, 2, o)
	a = m.M
	d = m.StepsLeft
	N = m.G1
	if N == o {
		goto j
	}
	b = L
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&16384 != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(P))) = c
	if 4294967296 <= uint64(c) {
		goto l
	}
	s = base.B2i32(base.I32_wrap_i64(c) != 0)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
n:
	if e < 0 {
		goto o
	}
p:
	m.StepsLeft = d
	return b
k:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = c
	if base.I32_wrap_i64(c) != 0 {
		goto q
	}
	q = 0
r:
	if 4294967296 <= uint64(c) {
		goto s
	}
	r = q
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = p&-16744449 | r
	goto n
q:
	q = 32768
	goto r
s:
	r = 65536
	goto t
l:
	s = 2
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q & -8193
	goto p
}
func Fn1625(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, b, V, W, t, u, X, Y, Z, h, v, aV, w, aa, ab, ac int32
	var ad, i, d, j, ae, af, ag, ah, ai, x, y, f, k, l, n, aj int32
	var z, A, B, ak, C, al, D, E, F, am, an, ao, ap, e, G, H int32
	var aq, ar, I, J, aW, as, at, K, au, L, av, N, o, p, aX, O int32
	var aY, aw, aZ, ax, a0, ay, az, q, aA, aB, r, aC, P, Q int32
	var a1, a2, aD, aE, R, a3, a4, aF, aG, aH, aI, aJ, aK, a5, S, aL int64
	var a6, a7, aM, a8, a9, aN, aO, T, aP, ba, bb, aQ, s, aR, bc, aS int64
	var aT, U, aU int64
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 2
	W = b << (uint(V) % 32)
	t = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	Y = 1
	if uint32(b) <= uint32(Y) {
		goto g
	}
	Z = b
h:
	h = X
	v = u + (X<<(uint(V)%32) - W) - t
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aV != 0 {
		goto j
	}
	w = u + h<<2
	aa = w - 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+W-t)))
	if ab == ac {
		i = -1
		goto c
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(w-8))))
	a2 = base.I64_div_u_s(a1|base.I64_extend_i32_u(ab)<<32, base.I64_extend_i32_u(ac))
	ad = base.I32_wrap_i64(a2)
	if ad != 0 {
		i = ad
		goto c
	}
	P = 0
d:
	Q = h - 1
	*(*int32)(unsafe.Add(a, uint32(u+Q<<2))) = P
	if uint32(b) < uint32(Q) {
		h = Q
		v = v - 4
		goto i
	}
	m.StepsLeft = c
	return 0
g:
	Z = Y
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = h
	m.StepsLeft = c
	return 0
c:
	d = w + (b^-1)<<2
	aD = 0
	j = 0
	ae = Z
	aE = aD
	R = aD
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = j + v
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(j+g))))
	aF = a4*base.I64_extend_i32_u(i) + aE
	aG = aF & 4294967295
	aH = a3 + (R - aG)
	if R != aG {
		goto l
	}
m:
	aI = 32
	aJ = int64(uint64(aF) >> (uint(aI) % 64))
	aK = aH >> (uint(aI) % 64)
	ag = ae - 1
	if ag != 0 {
		j = j + 4
		ae = ag
		aE = aJ
		R = aK
		goto k
	}
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	if aK-aJ == 0-a5 {
		P = i
		goto d
	}
	ah = i
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = ah - 1
	x = 0
	if uint32(b) <= uint32(b) {
		goto o
	}
	y = g
	f = d
p:
	S = base.I64_extend_i32_u(x)
	if b == 0 {
		s = S
		goto e
	}
	if b != 1 {
		goto q
	}
	ak = x
	aP = S
r:
	C = ak << 2
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(C+f))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(y+C))))
	aQ = ba + (aP + bb)
	*(*uint32)(unsafe.Add(a, uint32(d+C))) = uint32(aQ)
	s = int64(uint64(aQ) >> 32)
e:
	if uint32(b) < uint32(b) {
		goto s
	}
	U = s
t:
	if uint32(b) < uint32(b) {
		goto u
	}
	aU = U
v:
	r = base.B2i32(aU != 0)
a:
	aC = r
w:
	if aC == 0 {
		ah = ai
		goto n
	}
	P = ai
	goto d
l:
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(aH)
	goto m
o:
	y = d
	f = g
	goto p
q:
	k = y
	l = d
	n = f
	aj = x
	aL = S
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aM = a6 + (aL + a7)
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aM)
	z = 4
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(n+z))))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(k+z))))
	aN = 32
	aO = a8 + (a9 + int64(uint64(aM)>>(uint(aN)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l+z))) = uint32(aO)
	T = int64(uint64(aO) >> (uint(aN) % 64))
	A = 8
	B = aj + 2
	if b&-2 != B {
		k = k + A
		l = l + A
		n = n + A
		aj = B
		aL = T
		goto x
	}
	if b&1 == 0 {
		s = T
		goto e
	}
	ak = B
	aP = T
	goto r
b:
	G = 0
	if base.B2i32(d == f)&base.B2i32(b == b) != 0 {
		r = G
		goto a
	}
	if uint32(e) < uint32(b) {
		goto y
	}
	q = e
z:
	if uint32(b) <= uint32(q) {
		r = G
		goto a
	}
	aA = (b - q) << 2
	if aA == 0 {
		r = G
		goto a
	}
	aB = 0
	base.MemoryFill(m, d+q<<2, aB, aA)
	aC = aB
	goto w
s:
	al = b << 2
	D = f + al
	E = d + al
	F = b
	aR = s
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aR == 0 {
		e = F
		goto b
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aS = bc + 1
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(aS)
	am = 4
	aT = int64(uint64(aS) >> 32)
	an = F + 1
	if b != an {
		D = D + am
		E = E + am
		F = an
		aR = aT
		goto A
	}
	U = aT
	goto t
u:
	if U == 0 {
		e = b
		goto b
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = ao
	ap = b + ao
	if ap != b {
		e = ap
		goto b
	}
	aU = 0
	goto v
y:
	H = (b - e) & 3
	if H != 0 {
		goto B
	}
	K = e
C:
	if uint32(e-b) <= 4294967292 {
		goto D
	}
f:
	q = b
	goto z
B:
	aq = e << 2
	ar = H
	I = f + aq
	J = d + aq
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	as = 4
	at = ar - 1
	if at != 0 {
		ar = at
		I = I + as
		J = J + as
		goto E
	}
	K = H + e
	goto C
D:
	au = K << 2
	L = d
	av = b - K
	N = f
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = L + au
	p = au + N
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	O = 4
	aY = *(*int32)(unsafe.Add(a, uint32(p+O)))
	*(*int32)(unsafe.Add(a, uint32(o+O))) = aY
	aw = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(p+aw)))
	*(*int32)(unsafe.Add(a, uint32(o+aw))) = aZ
	ax = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(p+ax)))
	*(*int32)(unsafe.Add(a, uint32(o+ax))) = a0
	ay = 16
	az = av - O
	if az != 0 {
		L = L + ay
		av = az
		N = N + ay
		goto F
	}
	goto f
	goto f
}
func Fn1674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, L, N, O, P, c, Q, R, S, T, U, V, W, X, k int32
	var l, n, s, t, u, v, w, Y, Z, aa, ab, ac, ad, ae, x, af int32
	var f, y, ag, ah, z, A, B, o, C, D, g, E, h, p, F, ai int32
	var G, i, q, aj, H, ak, I, al, am, an, J, j, ao, r, ap, aq int32
	var ar, as, at, au, av, d, aw, ax, ay int32
	e = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	k = l0
	l = l1
	n = l2
	s = e
	t = e
	u = e
	v = e
	w = e
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	x = e
e:
	af = m.G1
	if af == 0 {
		goto f
	}
	B = k
	o = t
	C = u
	D = v
g:
	g = B
	E = s
	h = C
	p = D
	F = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = m.G1
	if ai == 0 {
		goto i
	}
	i = E
	q = F
j:
	aj = m.G1
	H = 0
	if i&base.B2i32(aj == H) == H {
		goto k
	}
	j = h
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 32
	P = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = Q
	l = R
	n = S
	s = X
	t = T
	u = U
	v = V
	w = W
	goto c
n:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ae
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(k+56)))
	switch f {
	case 0, 6:
		goto a
	default:
	}
	y = f + 12
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ag&4 != 0 {
		goto o
	}
	z = y
p:
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if A == 0 {
		goto a
	}
	B = z
	o = f
	C = A
	D = 0
	goto g
o:
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah
	goto p
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	i = base.B2i32(G == 0)
	q = G
	goto j
k:
	ak = m.G1
	I = 0
	if base.B2i32(ak == I)|base.B2i32(x == I) != 0 {
		goto q
	}
r:
	am = m.G1
	if am != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(o+4)))
	J = an
t:
	j = J
	goto l
q:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, q, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto n
	}
	goto r
s:
	J = h
	goto t
m:
	r = p + 1
	ap = base.B2i32(uint32(r) < uint32(j))
	if uint32(r) < uint32(j) {
		g = g + 4
		E = i
		h = j
		p = r
		F = ap
		goto h
	}
	goto a
	goto a
}
func Fn1696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, B, C, D, E, F, p, G, H, I, u, e, h, J, K, L int32
	var N, O, P, Q, f, R, S, v, i, T, w, x, U, V, c, W int32
	var X, g, Y, y, Z, aa, z, ab, A, ac, q, ad, j, ae, af, ag int32
	var d, ah, r, ai, aj, ak, al, k, l, n, o, am, an, ao, ap, aq int32
	var ar, s, as, at, au int32
	t = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	u = l0
	e = l1
	h = t
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	f = t
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	i = u
h:
	T = m.G1
	w = 0
	if base.B2i32(T == w)|base.B2i32(f == w) != 0 {
		goto i
	}
	c = e
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	g = i
l:
	Y = m.G1
	if g != 0 {
		goto m
	}
	y = 1
n:
	if y != 0 {
		goto o
	}
	q = g
p:
	ad = m.G1
	if ad != 0 {
		goto q
	}
	j = c + 4
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	d = q
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	r = j
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
x:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
b:
	al = m.G1
	if al == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u = G
	e = I
	h = H
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = o
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	f = Q
	goto f
g:
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if e != 0 {
		goto A
	}
	v = S
B:
	i = v
	goto h
A:
	v = e
	goto B
i:
	x = 0
	m.StepsLeft = b - 1
	U = Fn1682(m, i, x)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		k = i
		l = e
		n = h
		o = x
		goto a
	}
	c = U
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	g = base.B2i32(X&31 != 2)
	goto l
m:
	y = Y
	goto n
o:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	A = g
D:
	ac = m.G1
	if ac == 0 {
		goto E
	}
	q = A
	goto p
C:
	m.StepsLeft = b - 1
	aa = Fn1693(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ab = m.G1
	if ab == z {
		k = g
		l = c
		n = h
		o = z
		goto a
	}
	A = aa
	goto D
E:
	m.StepsLeft = b
	return c
q:
	j = h
	goto r
s:
	m.StepsLeft = b - 1
	af = Fn1695(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		k = q
		l = c
		n = j
		o = 2
		goto a
	}
	d = af
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	r = base.B2i32(d == 0)
	goto v
w:
	if r != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn2743(m, c, d)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		k = d
		l = c
		n = r
		o = 3
		goto a
	}
	goto b
z:
	m.StepsLeft = b
	return c
}
func Fn1789(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, B, af, ag, b, C, ah, ai, aj, ak, al int32
	var am, an, D, ao, E, ap, aq, ar, as, k, F, at, e, G, au, av int32
	var t, u, aw, H, l, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG int32
	var f, n, I, J, K, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, d int32
	var L, h, o, p, aQ, N, aR, aS, i, aT, w, aU, x, q, aV, aW int32
	var O, r, P, aX, y, aY, aZ, z, a0, Q, R, S, a1, T, U, V int32
	var a2, a3, a4, a5, a6, a7, j, a8, a9, ba, W, bb, X, bc, Y, A int32
	var bd, be, bf, bg, bh, bi, bj, Z, bk, bl, bm int32
	var bn float64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto g
	}
	b = l0
	C = s
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	D = s
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	k = C
	F = s
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	u = k
n:
	aw = m.G1
	H = 0
	if base.B2i32(aw == H)|base.B2i32(D == H) != 0 {
		goto o
	}
	X = b
p:
	bc = m.G1
	if bc != 0 {
		goto q
	}
	Y = base.B2i32(X != 0)
r:
	A = Y
c:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = af
	C = ag
	goto h
t:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return 0
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	D = an
	goto j
k:
	if b&1 == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return base.B2i32(b == 1)
b:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	k = as & 32
	F = E
	goto l
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aq&31 - 4 {
	case 0:
		goto x
	default:
		goto b
	case 11:
		goto y
	}
u:
	E = b & 2
	if b == 0 {
		goto b
	}
	if E != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&31 != 10 {
		goto w
	}
	goto v
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return base.B2i32(ar == 1)
x:
	bn = *(*float64)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return base.F64_eq(bn, float64(0))
m:
	if k != 0 {
		t = k
		goto d
	}
	e = 0
	if base.B2i32(F == e) == base.B2i32(b == e) {
		A = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	if G == au {
		t = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[13]))
	if av == G {
		A = e
		goto c
	}
	t = e
d:
	u = t
	goto n
o:
	l = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	f = b
	n = 1
	I = l
	J = l
	K = l
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	v = l
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	h = I
	o = J
	p = K
E:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(v == N) != 0 {
		goto F
	}
	i = o
G:
	aT = m.G1
	if aT != 0 {
		goto H
	}
	w = base.B2i32(i == 0)
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	P = i
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(v == 1) != 0 {
		goto L
	}
	z = f
M:
	a0 = m.G1
	if a0 != 0 {
		goto N
	}
	if z&-3 != 0 {
		goto O
	}
	Q = 0
P:
	R = Q
Q:
	S = R
R:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G1
	if bb == 1 {
		goto t
	}
	X = W
	goto p
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = aC
	n = aG
	I = aD
	J = aE
	K = aF
	goto A
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	W = 0
	goto e
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = aN
	goto C
D:
	aP = m.G0
	d = aP - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 303130
	h = d
	o = L
	p = d + 8
	goto E
F:
	m.StepsLeft = c - 1
	aR = Fn6898(m, o, f, 140, p)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		T = o
		U = p
		V = 0
		goto f
	}
	i = aR
	goto G
H:
	w = p
	goto I
J:
	if w != 0 {
		r = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x == 0 {
		r = x
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV&15 != 1 {
		r = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aW != 2658 {
		r = q
		goto a
	}
	if f == n {
		goto T
	}
	O = 0
U:
	S = O
	goto R
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	P = r
	goto K
T:
	O = 6
	goto U
L:
	y = 1
	m.StepsLeft = c - 1
	aY = Fn6899(m, f, 140, y, h)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == y {
		T = P
		U = w
		V = y
		goto f
	}
	z = aY
	goto M
N:
	R = z
	goto Q
O:
	Q = 6
	goto P
S:
	m.G0 = h + 32
	W = S
	goto e
q:
	Y = u
	goto r
s:
	m.StepsLeft = c
	return A
}
func Fn1791(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae int32
	var l, af, x, ag, y, n, o, ah, p, ai, z, aj, ak, f, al, q int32
	var am, A, e, an, g, ao, ap, aq, ar, as, h, at, au, av, B, C int32
	var D, aw, ax, ay, az, aA, aB, aC, r, aD, aE, s, E, aF, i, j int32
	var t, aG, F, aH, aI, d, aJ, u, aK, aL, aM, G, aN, aO, H, I int32
	var J, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX, K, L, aY, N, aZ int32
	var O, P, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9 int32
	var ba, bb, v float64
	w = 0
	R = m.G1
	if R == 2 {
		goto g
	}
	c = l0
h:
	Y = m.G1
	if Y == 2 {
		goto i
	}
	l = w
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	x = c & 1
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(l == z) != 0 {
		goto o
	}
	f = c
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	q = f
r:
	am = m.G1
	if am == 0 {
		goto s
	}
	e = q
a:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	N = e
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	c = X
	goto h
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + Q
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = O
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
	m.StepsLeft = b
	return 0
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = ae
	goto j
k:
	x = w
	goto l
m:
	if x == 0 {
		goto w
	}
	n = int32(uint32(c) >> 31)
x:
	if n != 0 {
		e = n
		goto a
	}
	m.StepsLeft = b
	return 1
c:
	goto n
y:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o&1 != 0 {
		goto z
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	p = base.B2i32(ah&32 == 0)
A:
	if p != 0 {
		e = p
		goto a
	}
	m.StepsLeft = b
	return 1
B:
	n = base.B2i32(y&8192 == 0)
	goto x
w:
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y&31 - 4 {
	case 0:
		q = c
		goto r
	default:
		goto c
	case 6:
		goto B
	case 11:
		goto y
	}
z:
	p = int32(uint32(o) >> 31)
	goto A
o:
	m.StepsLeft = b - 1
	aj = Fn4155(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		O = c
		P = 0
		goto d
	}
	f = aj
	goto p
q:
	if f != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b
	return 1
s:
	ba = *(*float64)(unsafe.Add(a, uint32(q+12)))
	A = base.F64_lt(ba, float64(0))
	if A != 0 {
		e = A
		goto a
	}
	m.StepsLeft = b
	return 1
t:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto C
	}
	v = float64(3.141592653589793)
	B = g
	C = g
	D = g
D:
	aw = m.G1
	if aw == 2 {
		goto E
	}
	r = g
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	i = B
	j = C
	t = D
H:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(r == F) != 0 {
		goto I
	}
	d = i
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	u = j
L:
	aK = m.G1
	if aK == 0 {
		goto M
	}
N:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto O
	}
b:
	aO = m.G1
	if aO == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 1
	aY = m.G1
	if aY == L {
		O = e
		P = L
		goto d
	}
	N = K
	goto u
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	bb = *(*float64)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = bb
	B = av
	C = at
	D = au
	goto D
f:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	K = 0
	goto e
E:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto F
G:
	aE = m.G0
	s = aE - 16
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	i = E
	j = aF
	t = s
	goto H
I:
	m.StepsLeft = b - 1
	aH = Fn2738(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		H = i
		I = j
		J = 0
		goto f
	}
	d = aH
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = v
	u = base.B2i32(d == 0)
	goto L
M:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aL&8 != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn6705(m, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	aN = m.G1
	if aN == G {
		H = d
		I = u
		J = G
		goto f
	}
	goto b
P:
	m.G0 = t + 16
	K = d
	goto e
v:
	m.StepsLeft = b
	return N
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, e, Z, aa, ab, ac, ad, D, g, h, i, E int32
	var ae, af, ag, ah, ai, aj, ak, j, al, F, am, u, k, an, ao, l int32
	var n, ap, aq, o, ar, G, as, at, H, au, v, av, w, aw, ax, ay int32
	var az, aA, p, aB, aC, aD, aE, d, q, I, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, r, aO, J, aP, aQ, c, aR, z, aS, aT, K int32
	var aU, aV, L, aW, N, O, P, aX, aY, aZ, a0, a1, a2, s, a3, a4 int32
	var a5, A, Q, a6, R, t, a7, a8, a9, S, ba, T, bb, B, C, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	U = m.G1
	if U == 2 {
		goto e
	}
	D = l0
	g = l1
	h = l2
	i = l3
	E = l4
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	j = 0
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	u = D
	k = E
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	l = u
	n = g
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	o = l
n:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(j == G) != 0 {
		goto o
	}
	H = o
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	v = H
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	R = v
t:
	t = R
u:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	S = t
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	T = S
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = Z
	g = aa
	h = ab
	i = ac
	E = ad
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = ak
	goto h
i:
	F = g + 12
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	u = F
	k = am
	goto j
k:
	if k != 0 {
		T = u
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = 2
	n = ao
	goto l
m:
	switch h {
	case 0:
		t = l
		goto u
	case 1:
	default:
		v = l
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	o = aq
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn1353(m, n, o)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		B = o
		C = 0
		goto a
	}
	H = as
	goto p
q:
	m.StepsLeft = b
	return 2
s:
	w = 0
	aw = m.G1
	if aw == 2 {
		goto A
	}
	d = h
	q = i
	I = w
	x = w
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	y = w
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	r = I
F:
	aO = m.G1
	J = 0
	if base.B2i32(aO == J)|base.B2i32(y == J) != 0 {
		goto G
	}
	c = r
H:
	aR = m.G1
	if aR != 0 {
		goto I
	}
	z = base.B2i32(d <= 0)
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
L:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(y == 1) != 0 {
		goto M
	}
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
b:
	aW = m.G1
	if aW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	a6 = m.G1
	if a6 == Q {
		B = v
		C = Q
		goto a
	}
	R = A
	goto t
A:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aB
	q = aE
	I = aC
	x = aD
	goto B
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	A = 0
	goto c
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto D
E:
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	r = aN
	goto F
G:
	m.StepsLeft = b - 1
	aP = Fn1339(m, r, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		N = r
		O = x
		P = 0
		goto d
	}
	c = aP
	goto H
I:
	z = x
	goto J
K:
	if z != 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn1343(m, c, 0, d, q, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aU = m.G1
	if aU == K {
		N = c
		O = z
		P = K
		goto d
	}
	goto N
O:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L&-4161537 | d<<15
	A = c
	goto c
P:
	A = c
	goto c
v:
	m.StepsLeft = b - 1
	a8 = Fn1353(m, n, t)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = t
		C = 2
		goto a
	}
	S = a8
	goto w
x:
	m.StepsLeft = b
	return 2
z:
	*(*int32)(unsafe.Add(a, uint32(T))) = k - 1
	m.StepsLeft = b
	return 2
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ab, ac, ad, ae, af, i, ag, ah, ai, aj, d, g, t, D, ak int32
	var al, am, an, ao, ap, aq, j, ar, as, E, F, h, at, au, G, H int32
	var I, av, aw, ax, k, J, K, L, N, O, ay, P, f, Q, az, l int32
	var aA, u, aB, aC, aD, aE, aF, n, aG, aH, aI, aJ, e, o, R, v int32
	var aK, aL, aM, aN, aO, aP, aQ, w, aR, aS, p, aT, S, aU, aV, c int32
	var aW, x, aX, aY, T, aZ, a0, U, a1, V, W, X, a2, a3, a4, a5 int32
	var a6, a7, q, a8, a9, ba, y, Y, bb, z, bc, Z, bd, be, aa, bf int32
	var A, B, C, bg, bh, bi, bj, bk, bl, r, bm, bn, bo int32
	s = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	d = l0
	g = l1
	t = l2
	D = s
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	j = s
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	F = s
	h = D
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(j == G) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	K = d
	L = g
r:
	N = K
	O = L
s:
	ay = m.G1
	if ay != 0 {
		goto t
	}
	P = 1
u:
	f = P
	Q = O
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	l = Q
x:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	z = l
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aa = f
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = ag
	g = ah
	t = ai
	D = aj
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto h
i:
	as = m.G0
	E = as - 16
	m.G0 = E
	F = base.B2i32(d < 0)
	h = E
	goto j
k:
	if F != 0 {
		goto D
	}
	switch d {
	case 0:
		N = d
		O = g
		goto s
	case 1:
		goto p
	default:
	}
D:
	goto l
m:
	H = 0
	I = 1
	m.StepsLeft = b - 1
	Fn6875(m, d, H, I)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == I {
		A = d
		B = g
		C = H
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	J = base.B2i32(k != 2)
	if k != 2 {
		f = k
		Q = J
		goto v
	}
	K = k
	L = J
	goto r
t:
	P = N
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	l = h + 12
	goto x
y:
	u = 0
	aB = m.G1
	if aB == 2 {
		goto E
	}
	e = 1
	o = l
	R = u
	v = u
F:
	aK = m.G1
	if aK == 2 {
		goto G
	}
	w = u
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	p = R
J:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(w == S) != 0 {
		goto K
	}
	c = p
L:
	aW = m.G1
	if aW != 0 {
		goto M
	}
	x = base.B2i32(e <= 0)
N:
	aX = m.G1
	if aX == 0 {
		goto O
	}
P:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(w == 1) != 0 {
		goto Q
	}
R:
	a0 = m.G1
	if a0 == 0 {
		goto S
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	bb = m.G1
	if bb == Y {
		A = f
		B = l
		C = Y
		goto a
	}
	z = y
	goto z
E:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aG
	o = aJ
	R = aH
	v = aI
	goto F
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = X
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	y = 0
	goto c
G:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	w = aQ
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	p = aS
	goto J
K:
	m.StepsLeft = b - 1
	aU = Fn1339(m, p, e)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		V = p
		W = v
		X = 0
		goto d
	}
	c = aU
	goto L
M:
	x = v
	goto N
O:
	if x != 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1343(m, c, 0, e, o, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		V = c
		W = x
		X = T
		goto d
	}
	goto R
S:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U&-4161537 | e<<15
	y = c
	goto c
T:
	y = c
	goto c
A:
	Z = 0
	m.StepsLeft = b - 1
	bd = Fn2212(m, t, Z, Z, f, z, 17887356)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		A = f
		B = z
		C = 2
		goto a
	}
	aa = bd
	goto B
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
}
func Fn2229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, Z, aa, ab, i, ac, ad, ae, af, b, s, d, t, ag, ah int32
	var ai, aj, ak, al, am, e, an, ao, f, ap, u, aq, ar, H, j, as int32
	var v, I, at, au, w, J, av, aw, x, K, ax, ay, L, k, az, y int32
	var z, l, aA, A, g, aB, B, N, aC, aD, C, O, aE, aF, D, P int32
	var aG, aH, Q, n, aI, E, R, S, h, aJ, T, U, aK, aL, aM, aN int32
	var V, aO, W, F, aP, aQ, aR, G, aS, o, aT, aU, aV, p, q, aW int32
	var aX, aY, aZ, a0, a1, r, a2, a3, a4 int32
	_ = aK
	X = m.G1
	if X == 2 {
		goto i
	}
	b = l0
	s = l1
	d = l2
	t = l4
j:
	ag = m.G1
	if ag == 2 {
		goto k
	}
	e = 0
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	h = b
n:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(e == T) != 0 {
		goto o
	}
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	W = h
r:
	F = W
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	G = F
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	o = G
c:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	aV = m.G1
	if aV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = ac
	s = ad
	d = ae
	t = af
	goto j
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = c
	return 0
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	e = am
	goto l
m:
	switch b {
	case 0:
		F = b
		goto s
	default:
	case 2:
		goto z
	}
	if b&255 != 14 {
		goto A
	}
B:
	f = 0
	ap = m.G0
	u = ap - 16
	if b == f {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq&31 != 20 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = ar
d:
	S = z
C:
	h = S
	goto n
z:
	l = 0
	aA = m.G0
	A = aA - 16
	if 174 < uint32(l3) {
		goto D
	}
	g = l3
E:
	if g == 0 {
		E = l
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB) <= uint32(g) {
		E = l
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	N = B + 20
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if aC&1 == 0 {
		goto F
	}
	C = N
G:
	O = int32(uint32(g) >> 9)
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aE) <= uint32(O) {
		n = l
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = *(*int32)(unsafe.Add(a, uint32(aF+O<<2)))
	if D == 0 {
		n = l
		goto f
	}
	P = D + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if aG&1 != 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aH
I:
	n = Q + g&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	if n == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n+4)))
	E = aI
e:
	R = E
K:
	S = R
	goto C
A:
	if b&3 != 0 {
		o = b
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao&31 != 20 {
		o = b
		goto c
	}
	goto B
b:
	if 44799 < uint32(b) {
		goto L
	}
	H = 8
M:
	j = int32(uint32(b) >> (uint(H) % 32))
	if j == 0 {
		y = f
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as) <= uint32(j) {
		y = f
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	I = v + 20
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if at&1 == 0 {
		goto N
	}
	w = I
O:
	J = int32(uint32(j) >> 9)
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(av) <= uint32(J) {
		k = f
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aw+J<<2)))
	if x == 0 {
		k = f
		goto h
	}
	K = x + 20
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if ax&1 != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ay
Q:
	k = L + j&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	if k == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(k+4)))
	y = az
g:
	z = y
	goto d
L:
	H = 12
	goto M
N:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	w = au
	goto O
P:
	L = K
	goto Q
R:
	z = 0
	goto d
D:
	g = int32(uint32(l3) >> 4)
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	C = aD
	goto G
H:
	Q = P
	goto I
J:
	R = 0
	goto K
o:
	U = 1
	m.StepsLeft = c - 1
	aK = Fn5839(m, d, 16916452, U)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == U {
		p = h
		q = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = c - 1
	aN = Fn5907(m, d, h)
	a = m.M
	c = m.StepsLeft
	V = 1
	aO = m.G1
	if aO == V {
		p = h
		q = V
		goto a
	}
	W = aN
	goto r
t:
	m.StepsLeft = c - 1
	aQ = Fn2224(m, s, d, t)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		p = F
		q = 2
		goto a
	}
	G = aQ
	goto u
v:
	m.StepsLeft = c
	return G
w:
	m.StepsLeft = c - 1
	Fn2272(m, o, 20)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = o
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2324(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, u, aB, aC, aD, c, v, w, aE, aF, aG int32
	var aH, aI, aJ, aK, f, aL, S, aM, aN, aO, aP, aQ, T, aR, aS, g int32
	var x, aT, aU, aV, aW, aX, aY, aZ, a0, U, a1, a2, V, a3, a4, a5 int32
	var a6, a7, a8, a9, W, ba, bb, bc, X, bd, h, be, i, bf, Y, d int32
	var bg, j, y, bh, k, bi, bj, bk, bl, bm, l, bn, bo, bp, bq, z int32
	var Z, aa, ab, br, bs, bt, bu, bv, bw, bx, A, by, bz, B, bA, n int32
	var o, C, p, bB, ac, bC, bD, q, bE, bF, ad, ae, bG, bH, af, bI int32
	var ag, ah, bJ, ai, aj, bK, bL, bM, bN, bO, bP, r, bQ, bR, bS, ak int32
	var al, bT, D, bU, E, F, bV, G, bW, bX, bY, bZ, b0, H, b1, b2 int32
	var b3, s, I, J, b4, b5, b6, b7, b8, b9, ca, K, cb, am, cc, cd int32
	var e, ce, cf, an, ao, cg, ch, ap, ci, aq, ar, cj, as, at, ck, cl int32
	var cm, cn, co, cp, L, cq, cr, cs, au, ct, av, cu, N, O, P, Q int32
	var cv, cw, cx, cy, cz, cA, R, cB, cC, cD int32
	t = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	c = l0
	v = t
	w = t
j:
	aE = m.G1
	if aE == 2 {
		goto k
	}
	f = t
l:
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(f == S) != 0 {
		goto m
	}
	h = v
n:
	be = m.G1
	if be != 0 {
		goto o
	}
	i = base.B2i32(h != 2)
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	j = c
	y = h
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	D = j
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	E = D
	F = y
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	av = E
x:
	cu = m.G1
	if cu == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aB
	v = aD
	w = aC
	goto j
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = Q
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	m.StepsLeft = b
	return 0
k:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto l
m:
	aM = m.G1
	if aM == 2 {
		goto z
	}
	g = c
	x = 3601
A:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto B
	}
	U = 0
C:
	if base.B2i32(aT == 0)|base.B2i32(U == 0) != 0 {
		goto D
	}
	V = g
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bd = m.G1
	if bd == 1 {
		N = c
		O = v
		P = w
		Q = 0
		goto b
	}
	h = X
	goto n
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = aR
	x = aS
	goto A
G:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	X = 0
	goto c
B:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	U = a0
	goto C
D:
	m.StepsLeft = b - 1
	a1 = Fn6759(m, g, x, 2)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto G
	}
	V = a1
	goto E
F:
	X = V
	goto c
o:
	i = w
	goto p
q:
	if i != 0 {
		E = c
		F = h
		goto v
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	d = c + 4
a:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	j = bg
	y = d
	goto r
d:
	switch c {
	case 0:
		d = 18650180
		goto a
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if c&1 != 0 {
		goto J
	}
	Y = 18651740
K:
	d = Y
	goto a
I:
	d = 18650176
	goto a
H:
	d = 18650172
	goto a
J:
	Y = 18650108
	goto K
s:
	k = 0
	bi = m.G1
	if bi == 2 {
		goto L
	}
	z = j
	Z = k
	aa = k
	ab = k
M:
	br = m.G1
	if br == 2 {
		goto N
	}
	A = k
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	n = z
	o = Z
	C = aa
	p = ab
Q:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(A == ac) != 0 {
		goto R
	}
	q = n
S:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto T
	}
	ad = base.B2i32(q == 2)
U:
	if ad != 0 {
		goto V
	}
	ae = 1
W:
	if ae != 0 {
		goto X
	}
	ah = o
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bT = m.G1
	if bT == al {
		N = j
		O = y
		P = i
		Q = al
		goto b
	}
	D = ak
	goto t
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	z = bn
	Z = bq
	aa = bo
	ab = bp
	goto M
f:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aj
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	ak = 0
	goto e
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = bx
	goto O
P:
	bz = m.G0
	B = bz - 16
	m.G0 = B
	m.StepsLeft = b - 1
	bA = Fn4330(m, z)
	a = m.M
	b = m.StepsLeft
	n = bA
	o = 2
	C = B
	p = B + 15
	goto Q
R:
	m.StepsLeft = b - 1
	bC = Fn6704(m, n, p, 3896)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ai = n
		aj = 0
		goto f
	}
	q = bC
	goto S
T:
	ad = p
	goto U
V:
	ae = bE
	goto W
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(A == 1) != 0 {
		goto aa
	}
	ag = o
ab:
	ah = ag
	goto Y
aa:
	m.StepsLeft = b - 1
	bH = Fn5834(m, q)
	a = m.M
	b = m.StepsLeft
	af = 1
	bI = m.G1
	if bI == af {
		ai = q
		aj = af
		goto f
	}
	ag = bH
	goto ab
Z:
	m.G0 = C + 16
	ak = ah
	goto e
u:
	m.StepsLeft = b
	return D
w:
	G = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	s = F
	I = G
	J = G
ad:
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	K = G
af:
	cb = m.G1
	am = 0
	if base.B2i32(cb == am)|base.B2i32(K == am) != 0 {
		goto ag
	}
	e = I
ah:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto ai
	}
	an = base.B2i32(e != 2)
aj:
	if an != 0 {
		goto ak
	}
	ao = 1
al:
	if ao != 0 {
		goto am
	}
	ar = e
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ct = m.G1
	if ct == 1 {
		N = E
		O = F
		P = i
		Q = 2
		goto b
	}
	av = au
	goto x
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = b1
	I = b3
	J = b2
	goto ad
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = at
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	au = 0
	goto g
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	K = ca
	goto af
ag:
	m.StepsLeft = b - 1
	cc = Fn5892(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		as = I
		at = 0
		goto h
	}
	e = cc
	goto ah
ai:
	an = J
	goto aj
ak:
	ao = ce
	goto al
am:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(K == 1) != 0 {
		goto ap
	}
	aq = e
aq:
	ar = aq
	goto an
ap:
	m.StepsLeft = b - 1
	ch = Fn4368(m, s, 5, 16845228, 3473)
	a = m.M
	b = m.StepsLeft
	ap = 1
	ci = m.G1
	if ci == ap {
		as = e
		at = ap
		goto h
	}
	aq = ch
	goto aq
ao:
	au = ar
	goto g
y:
	m.StepsLeft = b
	return av
}
func Fn2386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aH, aI, aJ, aK, aL, q, aM, aN, aO, aP, f, U, z, A, aQ int32
	var aR, aS, aT, aU, aV, aW, g, aX, aY, h, aZ, V, W, X, r, a0 int32
	var a1, a2, a3, a4, B, a5, a6, a7, C, Y, D, a8, a9, ba, bb, bc int32
	var bd, be, E, bf, bg, Z, c, aa, bh, ab, F, G, bi, H, bj, ac int32
	var bk, bl, I, bm, ad, bn, ae, bo, bp, af, ag, bq, br, bs, bt, bu int32
	var bv, J, bw, bx, by, ah, bz, i, bA, bB, ai, bC, d, bD, bE, aj int32
	var bF, bG, bH, bI, bJ, j, bK, bL, bM, bN, bO, k, bP, bQ, bR, bS int32
	var bT, K, L, l, ak, al, bU, bV, bW, bX, bY, bZ, b0, N, b1, b2 int32
	var O, am, b3, P, an, s, b4, b5, t, b6, ao, ap, b7, b8, Q, b9 int32
	var ca, cb, cc, R, cd, ce, aq, cf, ar, cg, as, at, au, ch, ci, cj int32
	var ck, cl, cm, n, cn, co, cp, av, cq, e, cr, cs, ct, S, cu, cv int32
	var o, cw, aw, u, ax, ay, az, aA, cx, cy, aB, T, cz, aC, aD, aE int32
	var v, w, x, cA, cB, cC, cD, cE, cF, y, cG, cH, cI int32
	var aF, aG, cJ int64
	p = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = l0
	U = p
	z = p
	A = p
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	g = p
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	h = U
l:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(g == V) != 0 {
		goto m
	}
	i = z
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	d = h
p:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto q
	}
	aj = base.B2i32(d != -1)
r:
	if base.B2i32(bD == 0)&aj == 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	e = d
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aM
	U = aP
	z = aN
	A = aO
	goto h
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = x
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = A
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = aW
	goto j
k:
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
	h = aY
	goto l
m:
	W = 12
	X = 8
	r = 0
	a0 = m.G1
	if a0 == 2 {
		goto z
	}
	C = h
	Y = r
	D = r
A:
	a8 = m.G1
	if a8 == 2 {
		goto B
	}
	E = r
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	c = Y
	aa = r
	aG = 0
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	H = D
G:
	bj = m.G1
	ac = 0
	if base.B2i32(bj == ac)|base.B2i32(E == ac) != 0 {
		goto H
	}
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	I = H
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
	ad = I
M:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(E == 1) != 0 {
		goto N
	}
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		v = h
		w = z
		x = 0
		goto a
	}
	i = ah
	goto n
z:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = a5
	Y = a6
	D = a7
	goto A
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ag
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(J))) = C
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ah = 0
	goto c
B:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	E = be
	goto C
D:
	bg = m.G0
	Z = bg - 16
	m.G0 = Z
	aF = base.I64_extend_i32_u(W) * base.I64_extend_i32_u(f)
	c = Z
	aa = base.I32_wrap_i64(int64(uint64(aF) >> 32))
	aG = aF
	goto E
F:
	if aa == 0 {
		goto Q
	}
	G = D
R:
	m.StepsLeft = b - 1
	bi = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		ad = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	H = G
	goto G
Q:
	ab = base.I32_wrap_i64(aG)
	F = ab + X
	if uint32(ab) <= uint32(F) {
		I = F
		goto K
	}
	G = F
	goto R
H:
	m.StepsLeft = b - 1
	Fn2727(m, C, 16783195, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		af = H
		ag = 0
		goto d
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = c + 16
	ah = I
	goto c
N:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bo = m.G1
	if bo == ae {
		af = ad
		ag = ae
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	bB = Fn7936(m, i, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bC = m.G1
	if bC == ai {
		v = h
		w = i
		x = ai
		goto a
	}
	d = bB
	goto p
q:
	aj = A
	goto r
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	goto t
S:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		v = d
		w = i
		x = 2
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	goto v
w:
	j = 0
	bK = m.G1
	if bK == 2 {
		goto V
	}
	K = j
	L = d
	l = 17888200
	ak = j
	al = j
W:
	bU = m.G1
	if bU == 2 {
		goto X
	}
	N = j
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	P = ak
	an = j
	s = al
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	t = K
ac:
	b6 = m.G1
	ao = 0
	if base.B2i32(b6 == ao)|base.B2i32(N == ao) != 0 {
		goto ad
	}
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	Q = t
ag:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	R = s
ai:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(N == 1) != 0 {
		goto aj
	}
	ar = l
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		v = d
		w = i
		x = 3
		goto a
	}
	e = av
	goto x
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	K = bP
	L = bQ
	l = bR
	ak = bT
	al = bS
	goto W
f:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = au
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	av = 0
	goto e
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	N = b0
	goto Y
Z:
	b2 = m.G0
	O = b2 - 16
	m.G0 = O
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = am
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+60))))
	P = O
	an = base.B2i32(b3&2 == 0)
	s = am
	goto aa
ab:
	if an != 0 {
		Q = K
		goto ag
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[17]))
	t = b5
	goto ac
ad:
	ap = 0
	m.StepsLeft = b - 1
	Fn2269(m, t, 16886377, ap)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		as = t
		at = s
		au = ap
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(s+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+328)))
	R = cc
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = Fn2747(m, R, Q, 0, L, l, 24)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cf = m.G1
	if cf == aq {
		as = Q
		at = R
		au = aq
		goto f
	}
	ar = ce
	goto ak
al:
	m.G0 = P + 16
	av = ar
	goto e
y:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cs | 256
	ct = m.G0
	S = ct - 16
	m.G0 = S
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	if cu == 0 {
		goto am
	}
an:
	o = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	cJ = *(*int64)(unsafe.Add(a, uint32(o+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aw = base.I32_wrap_i64(int64(uint64(cJ*base.I64_extend_i32_u(e-cw)) >> 48))
	u = int32(1) << (uint(aw) % 32)
	ax = o + int32(uint32(aw)>>5)<<2
	ay = ax + 1340
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if u&az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = int32(int64(u) | int64(az))
	aA = o + 28
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cy = cx | 16
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cy)
	aB = *(*int32)(unsafe.Add(a, uint32(o+36)))
	T = aB + 512
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cz + 1
	aC = ax + 1596
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD & int32(int64(u)^int64(int32(-1)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB+512))) = aE - 1
b:
	m.G0 = S + 16
	m.StepsLeft = b
	return e
am:
	cv = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cv
	goto an
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, d, Z, aa, ab, ac, ad, p, i, e, q, r int32
	var ae, af, ag, ah, ai, aj, ak, j, al, F, s, am, an, ao, ap, aq int32
	var f, ar, as, at, au, av, t, u, k, G, H, aw, ax, ay, az, aA int32
	var aB, aC, I, aD, aE, v, J, aF, aG, aH, w, x, aI, K, aJ, aK int32
	var L, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, aU, N, aV, c, aW int32
	var O, aX, aY, P, l, aZ, a0, Q, a1, n, a2, y, a3, R, a4, S int32
	var z, T, a5, o, A, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, h, bf, bg, bh int32
	U = m.G1
	if U == 2 {
		goto d
	}
	p = l0
	i = l1
	e = l2
	q = l3
	r = l4
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = 0
g:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(j == F) != 0 {
		goto h
	}
	c = i
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	l = p
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	n = c
m:
	a2 = m.G1
	if a2 != 0 {
		goto n
	}
	y = base.B2i32(r&-3 == 0)
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	A = l
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = Z
	i = aa
	e = ab
	q = ac
	r = ad
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = ak
	goto g
h:
	s = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	t = i
	u = 20
	k = 17888592
	G = s
	H = s
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	I = s
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	w = G
	x = H
y:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(I == K) != 0 {
		goto z
	}
	L = k
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		B = p
		C = i
		D = e
		E = 0
		goto b
	}
	c = N
	goto i
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = ar
	u = as
	k = at
	G = av
	H = au
	goto u
C:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	N = 0
	goto c
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = aC
	goto w
x:
	aE = m.G0
	v = aE - 16
	m.G0 = v
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	aF = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	w = aH
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn2750(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto C
	}
	L = aJ
	goto A
B:
	m.G0 = x + 16
	N = L
	goto c
j:
	O = c + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&1 != 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aY
E:
	l = P
	goto k
D:
	P = O
	goto E
l:
	m.StepsLeft = b - 1
	a0 = Fn2519(m, c, c, e, q)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a1 = m.G1
	if a1 == Q {
		B = l
		C = c
		D = e
		E = Q
		goto b
	}
	n = a0
	goto m
n:
	y = e
	goto o
p:
	if y != 0 {
		goto a
	}
	R = 8
	a4 = m.G0
	S = 16
	z = a4 - S
	m.G0 = z
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(T+28)))
	o = *(*int32)(unsafe.Add(a, uint32(a5+R)))
	m.G0 = z + S
	*(*int32)(unsafe.Add(a, uint32(l+R))) = o
	if o == 0 {
		goto a
	}
	if o&3 != 0 {
		goto a
	}
	A = o
	goto q
r:
	m.StepsLeft = b - 1
	Fn2743(m, n, A)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = A
		C = n
		D = y
		E = 2
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return n
}
func Fn2541(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, r, W, X, c, j, Y, Z, aa, ab, ac, ad int32
	var ae, k, af, e, ag, ah, f, ai, s, aj, ak, al, am, an, ao, ap int32
	var d, aq, ar, as, at, au, av, aw, t, ax, ay, az, aA, g, aB, u int32
	var aC, aD, v, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM, aN, aO, x int32
	var aP, h, aQ, y, aR, z, A, l, B, aS, aT, C, aU, D, E, aV int32
	var aW, n, aX, aY, aZ, a0, a1, a2, F, a3, a4, i, o, a5, a6, a7 int32
	var a8, a9, ba, bb, p, bc, G, bd, be, q, bf, H, bg, bh, I, J int32
	var bi, bj, bk, bl, bm, bn, K, bo, bp, bq, L, br, bs, N, O, P int32
	var bt, bu, bv, bw, bx, by, Q, bz, bA, bB int32
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	j = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	k = 0
g:
	af = m.G1
	if af != 0 {
		goto h
	}
	e = base.B2i32(j&64 == 0)
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	f = e
k:
	ai = m.G1
	s = 0
	if base.B2i32(ai == s)|base.B2i32(k == s) != 0 {
		goto l
	}
	h = f
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	y = h
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	E = y
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	n = c
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = W
	j = X
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = P
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	m.StepsLeft = b
	return
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	goto g
h:
	e = j
	goto i
j:
	if e != 0 {
		y = e
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ah
	goto k
l:
	aj = m.G1
	if aj == 2 {
		goto w
	}
	d = f
x:
	aq = m.G1
	if aq == 2 {
		goto y
	}
	t = 0
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	g = d
B:
	aB = m.G1
	u = 0
	if base.B2i32(aB == u)|base.B2i32(t == u) != 0 {
		goto C
	}
	v = g
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		N = c
		O = f
		P = 0
		goto a
	}
	h = x
	goto m
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
	goto x
F:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + w
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = g
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + w
	x = 0
	goto b
y:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	t = aw
	goto z
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn8128(m, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn8128(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8128(m, d)
	a = m.M
	b = m.StepsLeft
	g = ay
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn7977(m, g)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto F
	}
	v = aC
	goto D
E:
	x = v
	goto b
n:
	if h < 0 {
		E = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return
p:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 0 {
		goto I
	}
	D = z
J:
	m.StepsLeft = b - 1
	Fn8128(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto H
I:
	l = 0
	B = A
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+l)))
	m.StepsLeft = b - 1
	Fn8128(m, aT)
	a = m.M
	b = m.StepsLeft
	C = B - 1
	if C != 0 {
		l = l + 4
		B = C
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = aU
	goto J
r:
	aW = *(*int32)(unsafe.Add(a, _consts[19]))
	n = aW
	goto s
t:
	aY = m.G1
	if aY == 2 {
		goto L
	}
	i = n
	o = 16815654
M:
	a5 = m.G1
	if a5 == 2 {
		goto N
	}
	p = 0
O:
	bc = m.G1
	G = 0
	if base.B2i32(bc == G)|base.B2i32(p == G) != 0 {
		goto P
	}
	q = i
Q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto R
	}
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
U:
	L = 1
	br = m.G1
	if br == L {
		N = n
		O = E
		P = L
		goto a
	}
	goto u
L:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = a3
	o = a4
	goto M
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = J
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto U
N:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	p = bb
	goto O
P:
	m.StepsLeft = b - 1
	bd = Fn2368(m, i, o)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		I = i
		J = 0
		goto c
	}
	q = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2398(m, q)
	a = m.M
	b = m.StepsLeft
	H = 1
	bg = m.G1
	if bg == H {
		I = q
		J = H
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, g, T, U, V, W, c, d, x, y, X int32
	var Y, Z, aa, ab, ac, ad, h, ae, af, z, i, e, ag, A, f, B int32
	var ah, ai, C, aj, ak, al, am, an, ao, ap, j, aq, ar, as, at, au int32
	var av, aw, ax, D, E, ay, az, F, aA, aB, aC, aD, aE, aF, G, aG int32
	var aH, aI, aJ, aK, H, aL, I, q, aM, k, l, n, aN, aO, J, aP int32
	var r, aQ, s, K, L, aR, N, aS, aT, t, u, v, w, aU, aV, aW int32
	var aX, aY, aZ, o, a0, a1, a2 int32
	p = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	d = l1
	x = l2
	y = p
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	h = p
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	i = x
	e = y
h:
	ag = m.G1
	if ag != 0 {
		goto i
	}
	if i != 0 {
		s = c
		K = d
		L = i
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	f = A
	B = base.B2i32(A&1 == 0)
k:
	ah = m.G1
	if B|ah == 0 {
		goto l
	}
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(h == C) != 0 {
		goto m
	}
	I = f
n:
	q = I
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	k = c
	l = d
	n = q
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	r = k
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	s = r
	K = l
	L = n
j:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = T
	d = U
	x = V
	y = W
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	h = ad
	goto f
g:
	af = m.G0
	z = af - 16
	m.G0 = z
	i = base.B2i32(c <= 0)
	e = z
	goto h
i:
	f = i
	B = p
	goto k
l:
	q = f >> 1
	goto o
m:
	aj = m.G1
	if aj == 2 {
		goto x
	}
	j = f
y:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto z
	}
	D = 0
A:
	if base.B2i32(aq == 0)|base.B2i32(D == 0) != 0 {
		goto B
	}
	F = j
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G1
	if aL == 1 {
		t = c
		u = d
		v = f
		w = 0
		goto a
	}
	I = H
	goto n
x:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	j = ap
	goto y
E:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = E
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + G
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + G
	H = 0
	goto b
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ax
	goto A
B:
	E = 0
	m.StepsLeft = b - 1
	ay = Fn4200(m, j, E)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto E
	}
	F = ay
	goto C
D:
	H = F
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	k = c - 1
	l = d + 4
	n = e + 12
	goto q
r:
	m.StepsLeft = b - 1
	aO = Fn2703(m, 1757, k, l, n, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	aP = m.G1
	if aP == J {
		t = k
		u = l
		v = n
		w = J
		goto a
	}
	r = aO
	goto s
t:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
u:
	N = 1
	m.StepsLeft = b - 1
	Fn6875(m, s, N, -1)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == N {
		t = s
		u = K
		v = L
		w = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2793(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, G, b, q, r, s, H int32
	var I, J, K, L, N, O, t, P, l, f, Q, R, S, T, U, i int32
	var n, d, V, u, W, X, o, Y, j, v, p, Z, w, c, aa, ab int32
	var ac, ad, ae, af, ag, k, ah, ai, aj int32
	var x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	q = g
	r = g
	s = g
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = g
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	l = q
	f = s
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = l
	n = r
	d = f
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(t == u) != 0 {
		goto j
	}
	o = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	w = d
m:
	c = w
a:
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
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = D
	q = E
	r = G
	s = F
	goto c
o:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = e
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	l = b & 3
	f = 0
	goto g
h:
	if l != 0 {
		c = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(b) < uint32(R) {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(S) < uint32(b) {
		c = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	U = *(*int32)(unsafe.Add(a, _consts[23]))
	i = U
	n = T
	d = 0
	goto i
j:
	m.StepsLeft = e - 1
	W = Fn8101(m, b, i, n, 4, 1780)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto o
	}
	o = W
	goto k
l:
	if o == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j+18))))
	if v == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(b) < uint32(p) {
		c = d
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if uint32(Z*v+p) <= uint32(b) {
		c = d
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(uint64(x*base.I64_extend_i32_u(b-p)&281474976710655) < uint64(x))
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn2838(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aj, ak, al, am, an, z, ao, ap, A, B, aq, ar, as, at, au int32
	var av, aw, r, ax, ay, C, az, g, e, aA, h, aB, D, f, aC, aD int32
	var aE, aF, aG, i, aH, aI, aJ, aK, j, E, F, G, aL, aM, aN, aO int32
	var aP, aQ, aR, H, aS, aT, s, I, J, K, L, N, aU, k, aV, O int32
	var l, P, n, aW, Q, aX, R, S, T, U, V, aY, t, u, aZ, W int32
	var a0, a1, a2, a3, a4, a5, a6, a7, o, a8, a9, ba, bb, bc, X, v int32
	var w, Y, bd, Z, c, be, bf, bg, d, bh, bi, bj, aa, bk, bl, bm int32
	var bn, ab, bo, ac, ad, x, bp, ae, bq, br, bs, p, bt, bu, y, bv int32
	var af, bw, ag, ah, bx, by, bz, bA, bB, bC, ai, bD, bE, bF int32
	q = 0
	aj = m.G1
	if aj == 2 {
		goto h
	}
	A = q
	B = q
i:
	aq = m.G1
	if aq == 2 {
		goto j
	}
	r = q
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	g = A
	e = B
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	h = g
o:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(r == D) != 0 {
		goto p
	}
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	Z = h
s:
	c = Z
b:
	be = m.G1
	if be == 0 {
		goto t
	}
	d = c
a:
	bh = m.G1
	if bh != 0 {
		goto u
	}
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bi == 1 {
		goto v
	}
w:
	if d == 0 {
		goto x
	}
	ab = d + 328
y:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo
z:
	ad = ac
A:
	x = ad
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = ao
	B = ap
	goto i
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ah
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = e
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	m.StepsLeft = b
	return
j:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	r = aw
	goto k
l:
	ay = m.G0
	C = ay - 16
	m.G0 = C
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	g = az
	e = C
	goto m
n:
	if g != 0 {
		c = g
		goto b
	}
	h = e + 8
	goto o
p:
	f = 0
	aC = m.G1
	if aC == 2 {
		goto G
	}
	j = h
	E = f
	F = f
	G = f
H:
	aL = m.G1
	if aL == 2 {
		goto I
	}
	H = f
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	O = f
	l = E
	P = F
	n = G
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	u = P
N:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(H == W) != 0 {
		goto O
	}
d:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
e:
	bb = m.G1
	if bb == 1 {
		ag = h
		ah = 0
		goto c
	}
	goto q
G:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aH
	E = aK
	F = aI
	G = aJ
	goto H
Q:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	goto e
I:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	H = aR
	goto J
K:
	aT = m.G0
	s = aT - 16
	m.G0 = s
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	if J != 0 {
		k = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if N == L {
		k = L
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N+12)))
	k = aU
f:
	aV = *(*int32)(unsafe.Add(a, uint32(I+44)))
	O = base.B2i32(k != aV)
	l = s
	P = k
	n = I
	goto L
M:
	if O == 0 {
		goto R
	}
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if S != 0 {
		t = S
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		t = U
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+12)))
	t = aY
g:
	u = t
	goto N
R:
	Q = n + 48
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aX + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	goto d
O:
	m.StepsLeft = b - 1
	Fn7358(m, u, n, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto Q
	}
	goto d
P:
	m.G0 = l + 16
	goto e
r:
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if X != 0 {
		c = X
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = 0
	if v == w {
		d = w
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if Y == 0 {
		d = w
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = bd
	goto s
t:
	if c == 0 {
		d = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	if bf != 0 {
		d = c
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+328)))
	x = bg
	goto B
u:
	ad = d
	goto A
v:
	bj = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = bj + 616
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bk != 0 {
		ab = aa
		goto y
	}
	goto w
x:
	bl = *(*int32)(unsafe.Add(a, _consts[25]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	ac = bn
	goto z
C:
	m.StepsLeft = b - 1
	Fn2772(m, x)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		ag = x
		ah = ae
		goto c
	}
	goto D
E:
	bs = *(*int32)(unsafe.Add(a, _consts[18]))
	if bs == 0 {
		goto S
	}
T:
	m.G0 = e + 16
	goto F
S:
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	bt = *(*int32)(unsafe.Add(a, uint32(p+184)))
	bu = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if bt == bu {
	}
	y = p + 48
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	af = bv - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(e+8))) = af
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if bw == 0 {
		goto U
	}
V:
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(p+44))) = 0
	goto V
}
func Fn2870(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, i, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g & 31
c:
	switch c {
	case 0:
		f = 16902715
		goto b
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	default:
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	case 22:
		goto x
	case 26:
		goto y
	case 28:
		goto z
	case 29:
		goto A
	case 30:
		goto B
	}
	return 16825233
b:
	return f
C:
	i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	f = i
	goto b
a:
	b = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(b) <= 5)&(int32(base.Ui32(int32(43))>>(uint(b)%32))&1) != 0 {
		goto C
	}
	c = l0&1 | 20
	goto c
o:
	if l0 == 0 {
		goto D
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(h&-2)))
	if d != 0 {
		goto E
	}
	e = 16909972
F:
	return e
A:
	return 16903548
B:
	return 16908875
z:
	return 16893265
y:
	return 16896729
x:
	return 16901612
w:
	return 16898730
v:
	return 16898912
u:
	return 16902418
t:
	return 16902123
s:
	return 16899113
r:
	return 16899751
q:
	return 16890138
p:
	return 16900477
n:
	return 16903256
m:
	return 16898739
l:
	return 16892598
k:
	return 16900445
j:
	return 16889880
i:
	return 16896439
h:
	return 16900844
g:
	return 16892676
f:
	return 16903179
e:
	return 16893209
d:
	return 16892660
D:
	return 16909972
E:
	e = d
	goto F
}
func Fn2881(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, i, G, H, I, J, e, u, v, j, K int32
	var L, N, O, P, Q, R, k, S, T, w, U, V, o, c, d, W int32
	var X, Y, p, x, Z, q, y, aa, l, ab, z, ac, ad, r, ae, f int32
	var af, A, ag, ah, ai, g, aj, s, t, ak, al, am, an, ao, ap, n int32
	var aq, ar, as int32
	h = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	e = l0
	u = h
	v = h
	j = 107008
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	k = h
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	o = h
	c = u
	d = v
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	y = o
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	l = e
m:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(k == z) != 0 {
		goto n
	}
	r = l
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	f = r
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	g = c
a:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = G
	u = J
	v = I
	j = H
	goto e
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto g
h:
	T = m.G0
	w = T - 16
	m.G0 = w
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	V = *(*int32)(unsafe.Add(a, uint32(U+608)))
	o = V
	c = 1
	d = w
	goto i
j:
	if o != 0 {
		g = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if X&8 != 0 {
		g = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	if base.B2i32(Y != 0) == 0 {
		g = c
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	if x == p {
		q = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+168)))
	if Z != 0 {
		q = p
		goto c
	}
	q = 1
c:
	y = q
	goto k
l:
	if y != 0 {
		f = e
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	l = d + 8
	goto m
n:
	m.StepsLeft = b - 1
	ac = Fn6378(m, 1811, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		s = l
		t = 0
		goto b
	}
	r = ac
	goto o
p:
	g = base.B2i32(r != 0)
	goto a
r:
	m.StepsLeft = b - 1
	Fn2772(m, f)
	a = m.M
	b = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		s = f
		t = A
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2833(m, f, j)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		s = f
		t = 2
		goto b
	}
	goto u
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, al, am, an, ao, i, ap, aq, ar, as, d, P, Q, u, at int32
	var au, av, aw, ax, ay, az, j, aA, aB, R, aC, v, c, S, aD, T int32
	var w, x, y, aE, z, aF, U, A, V, aG, k, aH, B, aI, aJ, W int32
	var aK, X, C, aL, Y, Z, aM, aN, aO, aP, aQ, l, aR, aS, aT, aU int32
	var D, n, o, aa, aV, aW, aX, aY, aZ, a0, a1, p, a2, a3, e, a4 int32
	var g, q, a5, ab, a6, ac, a7, a8, ad, a9, E, ba, bb, h, bc, F int32
	var bd, be, ae, bf, bg, G, bh, bi, bj, bk, H, I, J, bl, bm, bn int32
	var bo, bp, bq, r, br, bs, bt, bu, bv, s, bw, bx, af, by, K, bz int32
	var ag, ah, bA, bB, bC, L, N, O, bD, bE, bF, bG, bH, bI, t, bJ int32
	var bK, bL int32
	var ai, aj int64
	_ = bi
	f = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l1
	P = f
	Q = f
	u = f
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	j = f
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	v = P
	c = Q
	S = f
	aj = 0
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	C = u
k:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(j == Y) != 0 {
		goto l
	}
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	s = C
o:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	K = d
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	ag = K
	ah = s
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = ap
	P = as
	Q = aq
	u = ar
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	m.StepsLeft = b
	return 0
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto g
h:
	aB = m.G0
	R = aB - 16
	m.G0 = R
	ai = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(d)
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	v = aC
	c = R
	S = base.I32_wrap_i64(int64(uint64(ai) >> 32))
	aj = ai
	goto i
j:
	if S == 0 {
		goto w
	}
	x = u
x:
	y = 0
	aE = m.G0
	z = aE - 16
	m.G0 = z
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	if aF != 0 {
		goto y
	}
	X = y
z:
	m.G0 = z + 16
	if X != 0 {
		ag = d
		ah = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	C = x
	goto k
w:
	T = base.I32_wrap_i64(aj)
	w = T + l2
	if uint32(T) <= uint32(w) {
		s = w
		goto o
	}
	x = w
	goto x
y:
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	if U == 0 {
		goto A
	}
	k = U
B:
	if k != 0 {
		goto C
	}
D:
	B = k
c:
	m.StepsLeft = b - 1
	aI = Fn2724(m, B)
	a = m.M
	b = m.StepsLeft
	W = aI
E:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(W+16))))
	X = int32(uint32(aK)>>6) & 1
	goto z
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+328)))
	W = aJ
	goto E
A:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if V == 0 {
		B = y
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V+12)))
	k = aG
	goto B
C:
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	if aH == 0 {
		goto F
	}
	goto D
l:
	Z = 0
	aM = m.G1
	if aM == 2 {
		goto G
	}
	D = v
	n = 16783195
	o = c
	aa = Z
H:
	aV = m.G1
	if aV == 2 {
		goto I
	}
	p = Z
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	g = D
	q = aa
L:
	a5 = m.G1
	if g != 0 {
		goto M
	}
	ab = 1
N:
	if ab != 0 {
		goto O
	}
	E = g
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	h = o
R:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	ae = E
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	G = ae
V:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 2) != 0 {
		goto W
	}
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
Z:
	bu = m.G1
	if bu == 1 {
		L = d
		N = C
		O = 0
		goto a
	}
	goto m
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = aR
	n = aU
	o = aS
	aa = aT
	goto H
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = J
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	goto Z
I:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = a1
	goto J
K:
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	a4 = Fn6463(m)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(a4 == 0)
	q = e
	goto L
M:
	ab = a5
	goto N
O:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(p == ac) != 0 {
		goto aa
	}
	ad = g
ab:
	a9 = m.G1
	if a9 == 0 {
		goto ac
	}
	E = ad
	goto P
aa:
	m.StepsLeft = b - 1
	a7 = Fn6378(m, 1773, q)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		H = g
		I = o
		J = 0
		goto b
	}
	ad = a7
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	h = bb
	goto R
S:
	F = 1
	m.StepsLeft = b - 1
	bd = Fn8092(m, 16949721, 8, F, h)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == F {
		H = E
		I = h
		J = F
		goto b
	}
	ae = bd
	goto T
U:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = bg
	goto V
W:
	m.StepsLeft = b - 1
	bi = Fn7947(m, h, n, G)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		H = G
		I = h
		J = 2
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	bx = Fn2867(m, s)
	a = m.M
	b = m.StepsLeft
	af = 1
	by = m.G1
	if by == af {
		L = d
		N = s
		O = af
		goto a
	}
	K = bx
	goto q
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return K
t:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		L = ag
		N = ah
		O = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ai, aj, ak, al, am, i, an, ao, ap, aq, d, N, O, P, ar int32
	var as, at, au, av, aw, ax, j, ay, az, Q, aA, v, c, aB, R, k int32
	var w, aC, x, aD, S, y, T, aE, l, aF, z, aG, aH, U, aI, V int32
	var W, A, aJ, X, Y, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, B int32
	var o, p, Z, aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, e, a2, f int32
	var r, a3, aa, a4, ab, a5, a6, ac, a7, C, a8, a9, g, ba, D, bb int32
	var bc, ad, bd, be, E, bf, bg, bh, bi, F, G, H, bj, bk, bl, bm int32
	var bn, bo, s, bp, bq, br, bs, bt, t, bu, bv, ae, bw, I, bx, af int32
	var ag, by, bz, bA, J, K, L, bB, bC, bD, bE, bF, bG, u, bH, bI int32
	var bJ int32
	var ah int64
	_ = bg
	h = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	d = l0
	N = h
	O = h
	P = h
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	j = h
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	v = N
	c = O
	ah = 0
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	A = P
k:
	aJ = m.G1
	X = 0
	if base.B2i32(aJ == X)|base.B2i32(j == X) != 0 {
		goto l
	}
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	t = A
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	I = d
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	af = I
	ag = t
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = an
	N = aq
	O = ao
	P = ap
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto g
h:
	az = m.G0
	Q = az - 32
	m.G0 = Q
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	v = aA
	c = Q
	ah = base.I64_extend_i32_u(d)
	goto i
j:
	R = base.I32_wrap_i64(ah)
	k = l1 + R
	if uint32(R) <= uint32(k) {
		t = k
		goto o
	}
	w = 0
	aC = m.G0
	x = aC - 16
	m.G0 = x
	aD = *(*int32)(unsafe.Add(a, _consts[25]))
	if aD != 0 {
		goto w
	}
	V = w
x:
	m.G0 = x + 16
	if V != 0 {
		af = d
		ag = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	A = k
	goto k
w:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if S == 0 {
		goto y
	}
	l = S
z:
	if l != 0 {
		goto A
	}
B:
	z = l
c:
	m.StepsLeft = b - 1
	aG = Fn2724(m, z)
	a = m.M
	b = m.StepsLeft
	U = aG
C:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(U+16))))
	V = int32(uint32(aI)>>6) & 1
	goto x
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l+328)))
	U = aH
	goto C
y:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	if y == 0 {
		z = w
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if T == 0 {
		z = w
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T+12)))
	l = aE
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, _consts[26]))
	if aF == 0 {
		goto D
	}
	goto B
l:
	Y = 0
	aK = m.G1
	if aK == 2 {
		goto E
	}
	B = v
	o = 16870788
	p = c
	Z = Y
F:
	aT = m.G1
	if aT == 2 {
		goto G
	}
	q = Y
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	f = B
	r = Z
J:
	a3 = m.G1
	if f != 0 {
		goto K
	}
	aa = 1
L:
	if aa != 0 {
		goto M
	}
	C = f
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	g = p
P:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 1) != 0 {
		goto Q
	}
	ad = C
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	E = ad
T:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto U
	}
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
X:
	bs = m.G1
	if bs == 1 {
		J = d
		K = A
		L = 0
		goto a
	}
	goto m
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = aP
	o = aS
	p = aQ
	Z = aR
	goto F
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = H
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	goto X
G:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = aZ
	goto H
I:
	a1 = m.G0
	e = a1 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	a2 = Fn6463(m)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(a2 == 0)
	r = e
	goto J
K:
	aa = a3
	goto L
M:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(q == ab) != 0 {
		goto Y
	}
	ac = f
Z:
	a7 = m.G1
	if a7 == 0 {
		goto aa
	}
	C = ac
	goto N
Y:
	m.StepsLeft = b - 1
	a5 = Fn6378(m, 1773, r)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		F = f
		G = p
		H = 0
		goto b
	}
	ac = a5
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
	g = a9
	goto P
Q:
	D = 1
	m.StepsLeft = b - 1
	bb = Fn8092(m, 16949721, 8, D, g)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == D {
		F = C
		G = g
		H = D
		goto b
	}
	ad = bb
	goto R
S:
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = be
	goto T
U:
	m.StepsLeft = b - 1
	bg = Fn7947(m, g, o, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		F = E
		G = g
		H = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	bv = Fn2867(m, t)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bw = m.G1
	if bw == ae {
		J = d
		K = t
		L = ae
		goto a
	}
	I = bv
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
t:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		J = af
		K = ag
		L = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2967(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, c, K, L, N, O, P, Q, g, d, t int32
	var u, v, w, R, S, T, U, V, W, X, n, Y, x, Z, aa, ab int32
	var h, i, o, p, ac, y, ad, ae, j, af, q, ag, ah, ai, r, k int32
	var aj, ak, z, al, A, s, am, l, an, B, C, D, E, ao, ap, aq int32
	var ar, as, at, e, au, av, aw int32
	f = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	g = l0
	d = l1
	t = f
	u = f
	v = f
	w = f
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	n = f
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	h = t
	i = u
	o = v
	p = w
h:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(n == y) != 0 {
		goto i
	}
	j = h
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	q = base.B2i32(j != 4)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	r = d
	k = j
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	A = k
p:
	s = A
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = K
	d = Q
	t = L
	u = N
	v = O
	w = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
	m.StepsLeft = b
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto f
g:
	x = d + 8
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ab
	i = Z
	o = x
	p = aa
	goto h
i:
	m.StepsLeft = b - 1
	ad = m.T0[p].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		B = d
		C = h
		D = i
		E = 0
		goto b
	}
	j = ad
	goto j
k:
	q = i
	goto l
m:
	if q != 0 {
		s = j
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = ai
	k = ah
	goto n
o:
	m.StepsLeft = b - 1
	ak = m.T0[r].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	al = m.G1
	if al == z {
		B = r
		C = k
		D = q
		E = z
		goto b
	}
	A = ak
	goto p
r:
	if s != 2 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto a
	}
	if l&3 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an & -536870913
a:
	m.StepsLeft = b
	return s
}
func Fn3039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, x, y, z, A, B, l, C, D, E, b, d, r, F, G, H int32
	var I, J, K, L, f, N, e, O, P, g, h, s, t, Q, u, R int32
	var S, T, v, n, U, i, V, W, w, X, Y, j, Z, aa, ab, o int32
	var p, ac, ad, ae, af, ag, ah, q, ai, aj, ak int32
	k = 0
	x = m.G1
	if x == 2 {
		goto d
	}
	b = l0
	d = l1
	r = k
e:
	F = m.G1
	if F == 2 {
		goto f
	}
	f = k
g:
	N = m.G1
	if N != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto j
	}
	if e != 0 {
		j = e
		goto a
	}
	if b&3 != 0 {
		j = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&2048 != 0 {
		j = g
		goto a
	}
	h = g
	s = base.B2i32(g&16415 != 16389)
k:
	if s != 0 {
		goto l
	}
	t = 1
m:
	if t != 0 {
		goto n
	}
	n = h
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	i = n
q:
	V = m.G1
	if V == 0 {
		goto r
	}
s:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
b:
	Y = m.G1
	if Y == 0 {
		goto u
	}
	j = i
a:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ab = m.G1
	if ab == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b = C
	d = D
	r = E
	goto e
c:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return 0
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = L
	goto g
h:
	e = r
	goto i
j:
	h = e
	s = k
	goto k
l:
	t = O
	goto m
n:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(f == u) != 0 {
		goto y
	}
z:
	S = m.G1
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	v = T
B:
	n = v
	goto o
y:
	m.StepsLeft = c - 1
	Fn5838(m, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		o = h
		p = 0
		goto c
	}
	goto z
A:
	v = h
	goto B
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = n & -16385
	i = base.B2i32(d == 0)
	goto q
r:
	if i != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn2743(m, b, d)
	a = m.M
	c = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		o = i
		p = w
		goto c
	}
	goto b
u:
	m.StepsLeft = c
	return d
v:
	m.StepsLeft = c - 1
	Fn2379(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		o = j
		p = 2
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, C, D, E, F, G, g, H, I, J, K, h, c, d, y, L int32
	var N, O, P, Q, R, S, i, T, U, j, k, V, z, W, X, q int32
	var Y, e, Z, f, A, r, s, aa, B, ab, t, l, ac, n, o, ad int32
	var ae, af, u, v, w, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	x = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	h = l0
	c = l1
	d = l2
	y = x
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = x
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	k = y
i:
	V = m.G1
	z = 0
	if base.B2i32(V == z)|base.B2i32(i == z) != 0 {
		goto j
	}
	q = h
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	e = q & -3
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	r = e
	s = c
o:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	t = r
	l = s
c:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	n = t
	o = l
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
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
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = H
	c = K
	d = I
	y = J
	goto e
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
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
	U = m.G0
	j = U - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	k = j
	goto i
j:
	m.StepsLeft = b - 1
	W = Fn7052(m, 2, k)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		u = h
		v = c
		w = 0
		goto b
	}
	q = W
	goto k
l:
	e = q
	goto m
n:
	if e == 0 {
		goto v
	}
	if d == 0 {
		n = e
		o = c
		goto a
	}
	if d&3 != 0 {
		n = e
		o = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&2048 != 0 {
		n = f
		o = c
		goto a
	}
	A = 2
	if f&16415 != 16389 {
		t = f
		l = A
		goto c
	}
	r = f
	s = A
	goto o
v:
	t = e
	l = 0
	goto c
p:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	ab = m.G1
	if ab == B {
		u = r
		v = s
		w = B
		goto b
	}
	goto q
r:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
s:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = n
		v = o
		w = 2
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, T, U, V, c, W, X, Y, Z, aa, ab, e, p, q int32
	var r, B, s, ac, ad, ae, af, ag, ah, ai, j, aj, ak, C, f, al int32
	var D, E, am, an, ao, ap, aq, F, ar, as, k, G, at, au, av, aw int32
	var ax, ay, az, H, aA, aB, t, aC, I, aD, aE, J, aF, aG, aH, aI int32
	var aJ, aK, aL, K, aM, aN, aO, L, aP, g, aQ, aR, u, N, l, h int32
	var O, aS, aT, n, aU, v, aV, aW, o, aX, aY, aZ, P, a0, Q, a1 int32
	var w, x, y, z, A, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	i = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	p = l1
	q = l2
	r = i
	B = i
	s = i
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	j = i
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	f = B
h:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(j == D) != 0 {
		goto i
	}
	g = s
j:
	aQ = m.G1
	aR = m.G1
	if aR != 0 {
		goto k
	}
	u = base.B2i32(e <= 0)
l:
	if u != 0 {
		goto m
	}
	N = 1
n:
	if N != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = W
	p = ab
	q = X
	r = Y
	B = Z
	s = aa
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto f
g:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	f = C
	goto h
i:
	E = 0
	am = m.G1
	if am == 2 {
		goto r
	}
	k = e
	G = E
s:
	at = m.G1
	if at == 2 {
		goto t
	}
	H = E
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	t = G
w:
	aC = m.G1
	I = 0
	if base.B2i32(aC == I)|base.B2i32(H == I) != 0 {
		goto x
	}
	J = k
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		w = e
		x = p
		y = r
		z = s
		A = 0
		goto a
	}
	g = L
	goto j
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = ar
	G = as
	goto s
A:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	L = 0
	goto b
t:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = az
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	t = aB
	goto w
x:
	m.StepsLeft = b - 1
	aD = Fn1339(m, t, k)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto A
	}
	J = aD
	goto y
z:
	L = J
	goto b
k:
	u = r
	goto l
m:
	N = aQ
	goto n
o:
	l = e
	h = p
	O = u
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto C
	}
	n = O
D:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	o = n
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	P = o
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
J:
	goto p
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	n = f + 12
	goto D
E:
	v = 1
	m.StepsLeft = b - 1
	aV = Fn3037(m, v, n, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == v {
		w = l
		x = h
		y = n
		z = g
		A = v
		goto a
	}
	o = aV
	goto F
G:
	m.StepsLeft = b - 1
	aY = Fn1353(m, g, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		w = l
		x = h
		y = o
		z = g
		A = 2
		goto a
	}
	P = aY
	goto H
I:
	Q = l - 1
	if Q != 0 {
		l = Q
		h = h + 4
		O = P
		goto B
	}
	goto J
q:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, H, I, J, K, c, L, N, O, P, Q, R, f, g, h int32
	var u, v, w, S, T, U, V, W, X, Y, n, Z, aa, o, ab, i int32
	var j, p, ac, x, ad, ae, q, af, k, ag, r, ah, l, s, ai, aj int32
	var y, ak, z, al, A, t, am, B, C, an, D, E, F, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	e = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
	u = e
	v = e
	w = e
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = e
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = u
	j = v
	p = w
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(n == x) != 0 {
		goto i
	}
	q = f
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	k = base.B2i32(q == 0)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	l = k
	s = i
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	z = g
p:
	al = m.G1
	if z != 0 {
		goto q
	}
	A = 1
r:
	if A == 0 {
		C = l
		goto s
	}
	t = l
a:
	am = m.G1
	if am == 0 {
		goto t
	}
	B = t
u:
	C = B
s:
	an = m.G1
	if an == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = L
	g = R
	h = N
	u = O
	v = P
	w = Q
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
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
	n = Y
	goto f
g:
	aa = m.G0
	o = aa - 16
	m.G0 = o
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ab
	j = o
	p = o + 12
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn3033(m, i, f, p)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		D = f
		E = i
		F = 0
		goto b
	}
	q = ad
	goto j
k:
	k = q
	goto l
m:
	if k != 0 {
		t = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = base.B2i32(r == 10)
	if r == 10 {
		t = ah
		goto a
	}
	l = 0
	s = r
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn1399(m, g, s)
	a = m.M
	b = m.StepsLeft
	y = 1
	ak = m.G1
	if ak == y {
		D = l
		E = s
		F = y
		goto b
	}
	z = aj
	goto p
q:
	A = al
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	B = 1
	goto u
v:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, d, Q, R, S, T, U, V, n, g, h int32
	var i, v, w, W, X, Y, Z, aa, ab, ac, o, ad, ae, p, c, q int32
	var af, x, ag, ah, ai, aj, ak, y, al, am, j, r, an, ao, ap, aq int32
	var ar, as, at, au, z, av, aw, A, ax, ay, az, aA, aB, aC, aD, B int32
	var aE, aF, aG, C, aH, D, aI, E, F, s, k, t, aJ, u, aK, aL int32
	var f, aM, G, H, I, J, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	var aW, aX, aY int64
	l = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	n = l0
	g = l1
	h = l2
	i = l3
	v = l
	w = l
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = l
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	c = v
	q = w
h:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(o == x) != 0 {
		goto i
	}
	D = h
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	s = g
	k = D
	t = i
l:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
	f = k
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 24
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = Q
	g = V
	h = R
	i = S
	v = T
	w = U
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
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
	o = ac
	goto f
g:
	ae = m.G0
	p = ae - 32
	m.G0 = p
	c = p
	q = p + 4
	goto h
i:
	ag = m.G1
	if ag == 2 {
		goto p
	}
	j = q
	r = h
q:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto r
	}
	z = 0
s:
	if base.B2i32(an == 0)|base.B2i32(z == 0) != 0 {
		goto t
	}
	A = j
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		G = g
		H = h
		I = i
		J = 0
		goto a
	}
	D = C
	goto j
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = al
	r = am
	goto q
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
	C = 0
	goto b
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto s
t:
	m.StepsLeft = b - 1
	av = Fn5724(m, j, 18003472, r)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto w
	}
	A = av
	goto u
v:
	C = A
	goto b
k:
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	if i != 0 {
		goto x
	}
	F = 53274
y:
	s = g & -1610612737
	k = E
	t = F
	goto l
x:
	F = 53530
	goto y
m:
	u = 1
	m.StepsLeft = b - 1
	aK = Fn2735(m, k, n, t, s, u, 36)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == u {
		G = s
		H = k
		I = t
		J = u
		goto a
	}
	f = aK
	goto n
o:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f+28))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f+20))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aY
	m.G0 = c + 32
	m.StepsLeft = b
	return f
}
func Fn3277(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, I, J, K, L, N, h, O, P, Q, R, c, s, n, t, S int32
	var T, U, V, W, X, Y, o, Z, aa, u, i, e, ab, j, v, p int32
	var f, ac, w, x, ad, ae, k, af, ag, y, ah, d, z, A, B, q int32
	var r, ai, C, D, aj, ak, E, al, am, F, G, H, an, ao, ap, aq int32
	var ar, as, l, at, au, av int32
	_ = ah
	g = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	s = g
	n = g
	t = g
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	o = g
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = s
	e = t
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	p = i
	f = n
j:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(o == w) != 0 {
		goto k
	}
	k = p
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	A = k
	B = f
n:
	q = A
	r = B
a:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	C = q
	D = r
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	m.StepsLeft = b
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = O
	s = R
	n = P
	t = Q
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = H
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = b
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto f
g:
	aa = m.G0
	u = aa - 16
	m.G0 = u
	i = base.B2i32(c < 0)
	e = u
	goto h
i:
	if i != 0 {
		q = i
		r = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	v = base.B2i32(uint32(c) <= uint32(j))
	if uint32(c) <= uint32(j) {
		q = v
		r = j
		goto a
	}
	p = v
	f = j
	goto j
k:
	x = 0
	m.StepsLeft = b - 1
	ad = Fn7957(m, c, 3, x)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		F = p
		G = f
		H = x
		goto b
	}
	k = ad
	goto l
m:
	if k == -1 {
		goto v
	}
w:
	y = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 18617920
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if y == d {
		goto y
	}
	z = d
z:
	*(*int32)(unsafe.Add(a, _consts[30])) = z
	if uint32(d) < uint32(c) {
		y = d
		goto x
	}
	A = d
	B = d
	goto n
v:
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	if ag == 8 {
		C = k
		D = f
		goto p
	}
	goto w
y:
	z = c
	goto z
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto r
s:
	m.StepsLeft = b - 1
	Fn2289(m, 16923611, e)
	a = m.M
	b = m.StepsLeft
	E = 1
	al = m.G1
	if al == E {
		F = C
		G = D
		H = E
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, e, B, C, D, E, f, c, d, o, F int32
	var G, H, I, J, K, L, p, N, q, r, O, P, Q, R, s, i int32
	var j, g, t, k, l, S, u, T, U, v, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae int32
	n = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	f = l0
	c = l1
	d = l2
	o = n
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	p = n
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	k = c
	l = o
h:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	v = f
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = B
	c = E
	d = C
	o = D
	goto d
l:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	p = L
	goto f
g:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if d == q {
		i = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 45 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if R != 0 {
		goto n
	}
	s = r
o:
	i = s
b:
	j = c & 503316480
	if j != 335544320 {
		goto p
	}
	g = 3
a:
	t = int32(uint32(c) >> 4)
	k = g | (int32(uint32(c)>>5)&128 | (t&2048 | c<<6&64) | t&1024)
	l = i
	goto h
m:
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	i = P
	goto b
n:
	s = Q
	goto o
p:
	if j == 268435456 {
		g = 2
		goto a
	}
	if j != 67108864 {
		g = q
		goto a
	}
	g = 1
	goto a
i:
	m.StepsLeft = b - 1
	T = Fn3299(m, f, k, l, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto l
	}
	v = T
	goto j
k:
	m.StepsLeft = b
	return v
}
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, i, u, j, aq int32
	var ar, aV, aW, aX, aY, aZ, a0, a1, v, a2, as, k, N, a3, at, a4 int32
	var au, O, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, f, w, g int32
	var P, x, bf, bg, bh, bi, bj, bk, bl, n, bm, av, bn, bo, Q, bp int32
	var y, bq, br, aw, c, z, bs, bt, bu, bv, A, B, bw, bx, ax, by int32
	var R, bz, o, C, D, bA, bB, bC, p, bD, S, T, U, V, bE, bF int32
	var bG, E, F, G, H, I, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP int32
	var W, bQ, X, bR, r, bS, bT, s, bU, ay, bV, bW, az, bX, Y, bY int32
	var Z, bZ, b0, aA, aa, aB, b1, b2, ab, b3, J, b4, b5, b6, b7, b8 int32
	var d, b9, ca, cb, cc, cd, ce, cf, cg, ac, ad, ae, af, ag, aC, aD int32
	var aE, ch, ci, cj, ck, cl, cm, cn, aF, co, cp, ah, ai, cq, cr, aG int32
	var K, aj, ak, al, cs, aH, ct, cu, aI, cv, cw, cx, cy, cz, cA, cB int32
	var e, cC, cD, cE, aJ, cF, aK, cG, am, an, ao, ap, cH, cI, cJ, cK int32
	var cL, cM, t, cN, cO, cP int32
	L = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	i = l0
	u = l1
	j = l2
	aq = L
	ar = L
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	v = L
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	k = aq
	N = ar
l:
	a3 = m.G1
	at = 0
	if k&base.B2i32(a3 == at) == at {
		goto m
	}
	r = i
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	s = j
p:
	bU = m.G1
	if s != 0 {
		goto q
	}
	ay = 1
r:
	if ay != 0 {
		goto s
	}
	Z = s
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	ab = k
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
	aK = r
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aQ
	u = aU
	j = aR
	aq = aS
	ar = aT
	goto h
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = N
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = b
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	v = a1
	goto j
k:
	as = *(*int32)(unsafe.Add(a, _consts[33]))
	k = base.B2i32(as != j)
	N = as
	goto l
m:
	a4 = m.G1
	au = 0
	if base.B2i32(a4 == au)|base.B2i32(v == au) != 0 {
		goto z
	}
	X = i
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	r = X
	goto n
z:
	O = 0
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	f = i
	w = u
	g = j
	P = O
	x = O
D:
	bf = m.G1
	if bf == 2 {
		goto E
	}
	n = O
F:
	bm = m.G1
	av = 0
	if base.B2i32(bm == av)|base.B2i32(n == av) != 0 {
		goto G
	}
	Q = P
H:
	bp = m.G1
	if bp != 0 {
		goto I
	}
	y = base.B2i32(Q == 0)
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	c = y
	z = x
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	A = g
	B = z
N:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	R = f
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	o = R
	C = A
	D = B
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	p = C
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	S = o
	T = p
	U = c
	V = D
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		am = i
		an = j
		ao = k
		ap = 0
		goto b
	}
	X = W
	goto A
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = ba
	w = be
	g = bb
	P = bc
	x = bd
	goto D
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = I
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	W = 0
	goto c
E:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto F
G:
	m.StepsLeft = b - 1
	bn = Fn3367(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		E = f
		F = g
		G = P
		H = x
		I = 0
		goto a
	}
	Q = bn
	goto H
I:
	y = Q
	goto J
K:
	if y != 0 {
		S = f
		T = g
		U = y
		V = x
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aw = *(*int32)(unsafe.Add(a, uint32(br+4)))
	c = aw
	z = base.B2i32(aw == 0)
	goto L
M:
	if z != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 == 11 {
		o = f
		C = g
		D = z
		goto R
	}
e:
	m.StepsLeft = b - 1
	bu = Fn2427(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	A = bu
	B = base.B2i32(bv != 0)
	goto N
O:
	m.StepsLeft = b - 1
	bx = Fn7045(m, c, A, f, w, B)
	a = m.M
	b = m.StepsLeft
	ax = 1
	by = m.G1
	if by == ax {
		E = f
		F = A
		G = c
		H = B
		I = ax
		goto a
	}
	R = bx
	goto P
Q:
	W = R
	goto c
S:
	m.StepsLeft = b - 1
	bB = Fn3368(m, o, w, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		E = o
		F = C
		G = c
		H = D
		I = 2
		goto a
	}
	p = bB
	goto T
U:
	if p == 2 {
		S = o
		T = p
		U = c
		V = D
		goto d
	}
	W = p
	goto c
V:
	m.StepsLeft = b - 1
	Fn3282(m)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		E = S
		F = T
		G = U
		H = V
		I = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return X
o:
	bT = *(*int32)(unsafe.Add(a, _consts[34]))
	s = bT
	goto p
q:
	ay = bU
	goto r
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(v == 1) != 0 {
		goto Y
	}
	Y = s
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
ab:
	Z = Y
	goto t
Y:
	m.StepsLeft = b - 1
	bW = Fn6212(m, 16857916, 8)
	a = m.M
	b = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		am = r
		an = s
		ao = k
		ap = az
		goto b
	}
	Y = bW
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[34])) = Y
	goto ab
u:
	b0 = m.G0
	aA = 16
	aa = b0 - aA
	m.G0 = aa
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
	b1 = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	b2 = Fn6861(m, b1)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aA
	ab = base.B2i32(b2 != 0)
	goto v
w:
	J = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	ac = N
	ad = Z
	ae = r
	af = u
	ag = ab
	aC = J
	aD = J
	aE = J
ad:
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	aF = J
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	K = ag
	aj = aC
	ak = aD
	al = aE
ah:
	cs = m.G1
	aH = 0
	if base.B2i32(cs == aH)|base.B2i32(aF == aH) != 0 {
		goto ai
	}
	aI = K
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		am = r
		an = Z
		ao = ab
		ap = 2
		goto b
	}
	aK = aJ
	goto x
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 32
	b8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = b9
	ad = ca
	ae = cb
	af = cc
	ag = cd
	aC = cg
	aD = ce
	aE = cf
	goto ad
al:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aj
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 32
	aJ = 0
	goto f
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aF = cn
	goto af
ag:
	cp = m.G0
	ah = cp - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	cq = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	if ag != 0 {
		goto am
	}
	aG = 1
an:
	K = aG
	aj = cr
	ak = ah
	al = ai
	goto ah
am:
	aG = 4
	goto an
ai:
	m.StepsLeft = b - 1
	ct = Fn7042(m, al, ac, ad, ae, af, K, aj)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto al
	}
	aI = ct
	goto aj
ak:
	m.G0 = ak + 16
	aJ = aI
	goto f
y:
	m.StepsLeft = b
	return aK
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ae, af, ag, ah, ai, e, aj, ak, al, am, an, f, l, g, L int32
	var N, ao, ap, aq, ar, as, at, au, n, av, O, h, r, aw, P, ax int32
	var Q, ay, az, s, aA, i, aB, aC, j, aD, R, aE, aF, S, aG, t int32
	var aH, u, aI, aJ, T, v, U, aK, aL, w, aM, o, aN, aO, aP, aQ int32
	var aR, c, aS, aT, aU, aV, aW, aX, aY, aZ, x, y, z, A, B, V int32
	var W, X, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8, C, D, a9, ba int32
	var Z, p, E, F, G, bb, aa, bc, bd, ab, be, bf, bg, bh, bi, bj int32
	var bk, d, bl, bm, bn, ac, bo, ad, bp, H, I, J, K, bq, br, bs int32
	var bt, bu, bv, k, bw, bx, by int32
	q = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	f = l0
	l = l1
	g = l2
	L = q
	N = q
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	n = q
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	h = L
	r = N
h:
	aw = m.G1
	P = 0
	if h&base.B2i32(aw == P) == P {
		goto i
	}
	i = f
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	j = g
l:
	aD = m.G1
	if j != 0 {
		goto m
	}
	R = 1
n:
	if R != 0 {
		goto o
	}
	u = j
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	w = h
r:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	ad = i
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	l = an
	g = ak
	L = al
	N = am
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = K
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	n = au
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[33]))
	h = base.B2i32(O != g)
	r = O
	goto h
i:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(n == Q) != 0 {
		goto v
	}
	s = f
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	i = s
	goto j
v:
	m.StepsLeft = b - 1
	ay = Fn3478(m, f, l, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		H = f
		I = g
		J = h
		K = 0
		goto a
	}
	s = ay
	goto w
x:
	m.StepsLeft = b
	return s
k:
	aC = *(*int32)(unsafe.Add(a, _consts[35]))
	j = aC
	goto l
m:
	R = aD
	goto n
o:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	t = j
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
B:
	u = t
	goto p
y:
	m.StepsLeft = b - 1
	aF = Fn6212(m, 16803158, 9)
	a = m.M
	b = m.StepsLeft
	S = 1
	aG = m.G1
	if aG == S {
		H = i
		I = j
		J = h
		K = S
		goto a
	}
	t = aF
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[35])) = t
	goto B
q:
	aJ = m.G0
	T = 16
	v = aJ - T
	m.G0 = v
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	aK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aL = Fn6861(m, aK)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + T
	w = base.B2i32(aL != 0)
	goto r
s:
	o = 0
	aN = m.G1
	if aN == 2 {
		goto C
	}
	x = r
	y = u
	z = i
	A = l
	B = w
	V = o
	W = o
	X = o
D:
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	Y = o
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	p = B
	E = V
	F = W
	G = X
H:
	bb = m.G1
	aa = 0
	if base.B2i32(bb == aa)|base.B2i32(Y == aa) != 0 {
		goto I
	}
	ab = p
J:
	be = m.G1
	if be == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		H = i
		I = u
		J = w
		K = 2
		goto a
	}
	ad = ac
	goto t
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = aS
	y = aT
	z = aU
	A = aV
	B = aW
	V = aZ
	W = aX
	X = aY
	goto D
L:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 32
	ac = 0
	goto b
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Y = a6
	goto F
G:
	a8 = m.G0
	C = a8 - 16
	m.G0 = C
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	a9 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if B != 0 {
		goto M
	}
	Z = 1
N:
	p = Z
	E = ba
	F = C
	G = D
	goto H
M:
	Z = 4
	goto N
I:
	m.StepsLeft = b - 1
	bc = Fn7042(m, G, x, y, z, A, p, E)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto L
	}
	ab = bc
	goto J
K:
	m.G0 = F + 16
	ac = ab
	goto b
u:
	m.StepsLeft = b
	return ad
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, a7, a8, a9, ba, bb, i, bc, bd, be, bf, bg, j, s, K, ap int32
	var aq, bh, bi, bj, bk, bl, bm, bn, t, bo, bp, u, k, l, bq, ar int32
	var L, br, bs, bt, bu, bv, N, bw, bx, by, d, v, as, bz, bA, bB int32
	var bC, bD, bE, bF, O, bG, bH, at, f, au, bI, bJ, bK, w, bL, av int32
	var aw, bM, ax, bN, x, bO, bP, bQ, P, bR, ay, bS, bT, az, aA, bU int32
	var bV, bW, bX, bY, bZ, Q, b0, b1, b2, b3, b4, aB, aC, R, y, z int32
	var b5, b6, A, b7, B, b8, b9, ca, cb, cc, n, cd, ce, cf, cg, ch int32
	var g, c, aD, aE, C, ci, cj, ck, cl, cm, cn, co, D, cp, S, o int32
	var cq, E, cr, aF, aG, aH, T, U, cs, aI, ct, cu, F, cv, cw, cx int32
	var aJ, cy, V, cz, h, aK, cA, aL, aM, W, aN, cB, G, X, Y, cC int32
	var cD, cE, aO, cF, aP, cG, cH, Z, aQ, cI, cJ, aa, cK, aR, aS, p int32
	var cL, ab, ac, ad, ae, af, cM, cN, cO, cP, cQ, cR, q, cS, cT, cU int32
	var H, aT, cV, ag, cW, cX, cY, I, cZ, ah, c0, c1, c2, c3, c4, aU int32
	var c5, c6, e, aV, c7, c8, c9, da, db, dc, dd, aW, de, aX, df, aY int32
	var ai, dg, aj, dh, di, aZ, dj, a0, a1, dk, dl, a2, a3, dm, dn, do int32
	var dp, dq, dr, ds, a4, dt, du, dv, a5, dw, a6, ak, dx, al, am, an int32
	var ao, dy, dz, dA, dB, dC, dD, r, dE, dF, dG int32
	J = 0
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	j = l0
	s = l1
	K = l2
	ap = J
	aq = J
n:
	bh = m.G1
	if bh == 2 {
		goto o
	}
	t = J
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	k = ap
	l = aq
r:
	bq = m.G1
	ar = 0
	if base.B2i32(bq == ar)|base.B2i32(t == ar) != 0 {
		goto s
	}
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	R = j
	y = s
	z = l
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	A = R
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
	ag = A
z:
	cW = m.G1
	if cW == 0 {
		goto A
	}
	I = ag
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(t == 2) != 0 {
		goto C
	}
	a6 = I
D:
	ak = a6
g:
	dx = m.G1
	if dx == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bc
	s = bg
	K = bd
	ap = be
	aq = bf
	goto n
c:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ao
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = an
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	m.StepsLeft = b
	return
o:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = bn
	goto p
q:
	bp = m.G0
	u = bp - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	k = u
	l = u + 12
	goto r
s:
	L = 0
	br = m.G1
	if br == 2 {
		goto G
	}
	d = j
	v = s
	as = L
H:
	bz = m.G1
	if bz == 2 {
		goto I
	}
	O = L
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	f = as
	au = L
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	w = d
N:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(O == av) != 0 {
		goto O
	}
P:
	ax = w
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	x = ax
d:
	bO = m.G1
	if bO == 0 {
		goto S
	}
	P = x
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(O == 1) != 0 {
		goto U
	}
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
h:
	b3 = m.G1
	if b3 == 1 {
		al = j
		am = s
		an = l
		ao = 0
		goto c
	}
	goto t
G:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d = bw
	v = bx
	as = by
	goto H
i:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	goto h
I:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	O = bF
	goto J
K:
	bH = m.G0
	at = bH - 32
	m.G0 = at
	f = at
	au = base.B2i32(d != 2)
	goto L
M:
	if au == 0 {
		goto X
	}
	if d == 0 {
		x = d
		goto d
	}
	if d&3 != 0 {
		x = d
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 != 5 {
		x = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	m.StepsLeft = b - 1
	bK = Fn6203(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bK
	w = f + 16
	goto N
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	ax = d
	goto Q
O:
	aw = 0
	m.StepsLeft = b - 1
	Fn2284(m, 16943772, aw, w)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		az = w
		aA = aw
		goto i
	}
	goto P
R:
	m.G0 = f + 32
	goto h
S:
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bQ = Fn6203(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	P = bP
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16845206, f)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bS = m.G1
	if bS == ay {
		az = P
		aA = ay
		goto i
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = 2
	R = aC
	y = aB
	z = base.B2i32(aB == aC)
	goto v
w:
	if z != 0 {
		ak = R
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[36]))
	A = b6
	goto x
y:
	B = 0
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	g = y
	c = A
	aD = B
	aE = B
	C = B
Z:
	ci = m.G1
	if ci == 2 {
		goto aa
	}
	D = B
ab:
	cp = m.G1
	if cp == 0 {
		goto ac
	}
	S = aD
	o = aE
ad:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	E = S
af:
	cr = m.G1
	if cr == 0 {
		goto ag
	}
	U = E
ah:
	cs = m.G1
	aI = 0
	if base.B2i32(cs == aI)|base.B2i32(D == aI) != 0 {
		goto ai
	}
	F = U
aj:
	cv = m.G1
	if cv|F == 0 {
		goto ak
	}
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(D == 1) != 0 {
		goto al
	}
	V = g
am:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	h = V
	aK = F
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	G = aK
	X = o
	Y = C
aq:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(D == 2) != 0 {
		goto ar
	}
	aO = X
as:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	aS = G
au:
	p = aS
a:
	cL = m.G1
	if cL == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = 1
	cV = m.G1
	if cV == aT {
		al = A
		am = y
		an = z
		ao = aT
		goto c
	}
	ag = H
	goto z
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = cd
	c = ch
	aD = ce
	aE = cf
	C = cg
	goto Z
e:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = af
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	H = 0
	goto b
aa:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ab
ac:
	S = 6
	o = base.B2i32(g == c)
	goto ad
ae:
	if o != 0 {
		p = S
		goto a
	}
	E = base.B2i32(c == 0)
	goto af
ag:
	if E != 0 {
		T = E
		goto j
	}
	aF = c & 3
	if aF != 0 {
		T = aF
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(aG&31 == 5)
	if aG&31 == 5 {
		h = g
		aK = aH
		goto ao
	}
	T = aH
j:
	U = T
	goto ah
ai:
	m.StepsLeft = b - 1
	ct = Fn7008(m, c, 3377)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ab = g
		ac = U
		ad = o
		ae = C
		af = 0
		goto e
	}
	F = ct
	goto aj
ak:
	H = 0
	goto b
al:
	m.StepsLeft = b - 1
	cx = Fn1399(m, c, g)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cy = m.G1
	if cy == aJ {
		ab = g
		ac = F
		ad = o
		ae = C
		af = aJ
		goto e
	}
	V = cx
	goto am
an:
	H = V
	goto b
ap:
	aL = 0
	aM = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+aM)))
	cB = base.B2i32(W != aN)
	if W != aN {
		p = aL
		goto a
	}
	G = aL
	X = cB
	Y = W
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn5913(m, h, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ab = h
		ac = G
		ad = X
		ae = Y
		af = 2
		goto e
	}
	aO = cD
	goto as
at:
	if aO == 0 {
		p = G
		goto a
	}
	aP = h + 16
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cG&32 != 0 {
		goto aw
	}
	Z = aP
ax:
	aQ = c + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto ay
	}
	aa = aQ
az:
	if aa == Z {
		p = 6
		goto a
	}
	m.StepsLeft = b - 1
	cK = Fn7927(m, Z, aa, Y)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto aA
	}
	aR = 6
aB:
	aS = aR
	goto au
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(aP)))
	Z = cH
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aa = cJ
	goto az
aA:
	aR = 0
	goto aB
av:
	H = p
	goto b
A:
	if ag == 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(k)+12))
		I = cY
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = cX
	goto g
C:
	ah = 0
	c0 = m.G1
	if c0 == 2 {
		goto aC
	}
	e = I
	aV = ah
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	aW = ah
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	aY = ah
	ai = aV
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
aJ:
	dj = m.G1
	a0 = 0
	if base.B2i32(dj == a0)|base.B2i32(aW == a0) != 0 {
		goto aK
	}
	a2 = e
aL:
	a3 = a2
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dw = m.G1
	if dw == 1 {
		al = I
		am = y
		an = z
		ao = 2
		goto c
	}
	a6 = a5
	goto D
aC:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	e = c5
	aV = c6
	goto aD
aO:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = e
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ai
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	a5 = 0
	goto k
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = dd
	goto aF
aG:
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	df = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aY = base.B2i32(aX != df)
	ai = aX
	goto aH
aI:
	if aY != 0 {
		goto l
	}
	if e == 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj&31 != 26 {
		goto f
	}
	if aj&127002 != 53274 {
		aZ = aj
		goto aP
	}
f:
	dh = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if dh&67633150 != 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = di
aP:
	if aZ&2048 != 0 {
		a3 = e
		goto aM
	}
l:
	goto aJ
aK:
	a1 = 1
	m.StepsLeft = b - 1
	dk = Fn5806(m, ai, e, a1)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == a1 {
		goto aO
	}
	a2 = dk
	goto aL
aN:
	a5 = a3
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	m.G0 = k + 16
	goto F
}
func Fn3483(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, am, an, ao, ap, aq, u, ar, as, at, f, v, w, au, av, aw int32
	var ax, ay, az, aA, h, aB, Q, aC, aD, x, aE, aF, R, e, j, aG int32
	var aH, aI, y, S, aJ, T, aK, aL, U, aM, V, z, W, aN, aO, k int32
	var l, aP, g, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, A, B, C, D, E, X, Y, Z, a3, a4, a5, a6, a7, a8, a9 int32
	var aa, ba, bb, F, G, bc, bd, ab, n, H, I, J, be, ac, bf, bg int32
	var ad, bh, bi, bj, bk, bl, bm, bn, d, bo, bp, bq, ae, af, br, K int32
	var bs, o, L, bt, bu, bv, i, bw, bx, ag, by, bz, bA, bB, bC, bD int32
	var bE, ah, bF, bG, bH, bI, bJ, bK, bL, ai, bM, bN, N, bO, aj, ak int32
	var bP, bQ, bR, bS, bT, bU, bV, al, bW, bX, bY, bZ, b0, b1, b2, O int32
	var b3, p, q, r, s, b4, b5, b6, b7, b8, b9, P, ca, cb, cc int32
	t = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	f = l0
	v = t
	w = t
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	h = t
h:
	aB = m.G1
	Q = 0
	if base.B2i32(aB == Q)|base.B2i32(h == Q) != 0 {
		goto i
	}
	x = v
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	e = x
	j = w
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	k = f
	l = j
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	K = k
p:
	bs = m.G1
	if bs == 0 {
		O = K
		goto b
	}
	o = K
	L = l
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	i = o
s:
	bw = m.G1
	if base.B2i32(bw == 0)&base.B2i32(i != 2) != 0 {
		O = i
		goto b
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 3) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	O = i
b:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = ar
	v = at
	w = as
	goto f
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = s
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = r
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	m.StepsLeft = b
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto h
i:
	m.StepsLeft = b - 1
	aC = Fn3367(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = f
		q = v
		r = w
		s = 0
		goto a
	}
	x = aC
	goto j
k:
	if x != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(f+20)))
		R = *(*int32)(unsafe.Add(a, uint32(aF+4)))
		e = R
		j = base.B2i32(R == 0)
		goto l
	}
	m.StepsLeft = b
	return 2
m:
	if j != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&31 == 11 {
		o = f
		L = j
		goto q
	}
c:
	aI = m.G0
	y = aI - 16
	m.G0 = y
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	aJ = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn6879(m, aJ)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto x
	}
	U = 0
y:
	m.G0 = y + 16
	aM = m.G0
	V = 16
	z = aM - V
	m.G0 = z
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = W
	aN = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	aO = Fn6861(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + V
	k = U
	l = base.B2i32(aO != 0)
	goto n
x:
	aK = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+32)))
	U = aL
	goto y
o:
	g = 0
	aQ = m.G1
	if aQ == 2 {
		goto z
	}
	A = e
	B = k
	C = g
	D = g
	E = l
	X = g
	Y = g
	Z = g
A:
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	aa = g
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	n = E
	H = X
	I = Y
	J = Z
E:
	be = m.G1
	ac = 0
	if base.B2i32(be == ac)|base.B2i32(aa == ac) != 0 {
		goto F
	}
	ad = n
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	br = m.G1
	if br == af {
		p = k
		q = e
		r = l
		s = af
		goto a
	}
	K = ae
	goto p
z:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = aV
	B = aW
	C = aX
	D = aY
	E = aZ
	X = a2
	Y = a0
	Z = a1
	goto A
I:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
	ae = 0
	goto d
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = a9
	goto C
D:
	bb = m.G0
	F = bb - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	bc = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if E != 0 {
		goto J
	}
	ab = 0
K:
	n = ab
	H = bd
	I = F
	J = G
	goto E
J:
	ab = 3
	goto K
F:
	m.StepsLeft = b - 1
	bf = Fn7042(m, J, A, B, C, D, n, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto I
	}
	ad = bf
	goto G
H:
	m.G0 = I + 16
	ae = ad
	goto d
r:
	m.StepsLeft = b - 1
	bu = Fn3481(m, o)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		p = o
		q = e
		r = L
		s = 2
		goto a
	}
	i = bu
	goto s
t:
	ag = 0
	by = m.G1
	if by == 2 {
		goto L
	}
	ah = ag
M:
	bF = m.G1
	if bF == 2 {
		goto N
	}
	ai = ag
O:
	bM = m.G1
	if bM == 0 {
		goto P
	}
	N = ah
Q:
	bO = m.G1
	aj = 0
	if base.B2i32(bO == aj)|base.B2i32(ai == aj) != 0 {
		goto R
	}
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
U:
	b1 = m.G1
	if b1 == 1 {
		p = i
		q = e
		r = L
		s = 3
		goto a
	}
	goto u
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ah = bE
	goto M
V:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ak
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + al
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + al
	goto U
N:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ai = bL
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, _consts[37]))
	N = bN
	goto Q
R:
	ak = 0
	m.StepsLeft = b - 1
	Fn2269(m, N, 16880300, ak)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return O
}
func Fn3636(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, z, aE, aF, aG, c, e, V, aH, aI, aJ int32
	var aK, aL, aM, aN, n, aO, d, aP, aQ, W, X, Y, f, g, aR, A int32
	var Z, aS, aa, aT, aU, aV, ab, aW, ac, o, aX, p, aY, aZ, a0, a1 int32
	var a2, q, a3, a4, a5, a6, B, ad, ae, af, a7, a8, a9, ba, bb, bc int32
	var bd, C, be, bf, D, E, bg, ag, F, ah, ai, aj, bh, ak, h, G int32
	var i, r, H, s, bi, bj, al, bk, bl, bm, am, an, I, t, J, bn int32
	var u, K, L, bo, ao, bp, bq, ap, br, aq, N, bs, O, ar, bt, as int32
	var v, bu, at, au, av, aw, bv, bw, bx, by, bz, bA, w, bB, bC, bD int32
	var j, ax, bE, P, bF, ay, k, x, y, bG, bH, bI, Q, R, S, T int32
	var bJ, bK, bL, bM, bN, bO, U, bP, bQ, bR int32
	l = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	e = l
	V = l
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	n = l
i:
	aO = m.G1
	if aO != 0 {
		goto j
	}
	d = base.B2i32(c == 0)
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	Y = l
	f = e
	g = d
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
o:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(n == aa) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	o = c
u:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	P = o
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	k = P
	x = f
	y = g
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	bI = m.G1
	if bI == 0 {
		goto A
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
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aE
	e = aG
	V = aF
	goto g
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = T
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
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
	n = aN
	goto i
j:
	d = V
	goto k
l:
	if d != 0 {
		k = c
		x = e
		y = d
		goto b
	}
	if c&3 != 0 {
		k = c
		x = e
		y = d
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		k = c
		x = e
		y = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	Y = X
	f = W
	g = X
	goto m
n:
	A = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17890288 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if Z != 0 {
		A = Z
		goto B
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17890288)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Q = c
		R = f
		S = g
		T = 0
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = c + 20
	if f&1 != 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aW
D:
	o = ac
	goto u
C:
	ac = ab
	goto D
v:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto E
	}
	B = o
	ad = p
	ae = p
	af = p
F:
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	C = p
H:
	be = m.G1
	if be == 0 {
		goto I
	}
	D = ad
	E = af
J:
	bg = m.G1
	if E != 0 {
		goto K
	}
	ag = 1
L:
	if ag == 0 {
		v = D
		goto d
	}
	F = B
	ah = D
	ai = ae
	aj = E
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto N
	}
	i = F
	r = ah
	H = ai
	s = aj
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
Q:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(C == al) != 0 {
		goto R
	}
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	I = r
	t = H
	J = s
W:
	bn = m.G1
	if bn == 0 {
		goto X
	}
	L = I
Y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(C == 1) != 0 {
		goto Z
	}
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	ap = L
ac:
	br = m.G1
	if br == 0 {
		goto ad
	}
	as = ap
ae:
	v = as
d:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = 1
	bE = m.G1
	if bE == ax {
		Q = o
		R = f
		S = g
		T = ax
		goto c
	}
	P = j
	goto w
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	B = a3
	ad = a4
	ae = a6
	af = a5
	goto F
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aw
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	j = 0
	goto a
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	C = bd
	goto H
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	D = 1
	E = bf & 128
	goto J
K:
	ag = bg
	goto L
N:
	ak = 0
	h = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if h == 2 {
		v = ak
		goto d
	}
	if h == 0 {
		goto ag
	}
	if h&3 != 0 {
		goto ah
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G&2048 != 0 {
		goto ai
	}
	i = h
	r = ak
	H = G
	s = G&31 - 5
	goto O
ag:
	j = 1
	goto a
ah:
	j = 1
	goto a
ai:
	j = 1
	goto a
P:
	switch s {
	case 0:
		v = r
		goto d
	default:
	case 7:
		goto U
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2296(m, i, 16819091)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		at = r
		au = H
		av = s
		aw = 0
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	am = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = am & -2
	I = an
	t = am
	J = an
	goto W
X:
	u = I
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17890288 {
		ap = u
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if K != 0 {
		u = K
		goto aj
	}
	L = K
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2295(m, J, 17890288)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bp = m.G1
	if bp == ao {
		at = L
		au = t
		av = J
		aw = ao
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aq = i + 20
	N = 1
	if t&N == 0 {
		goto ak
	}
	O = aq
al:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	bt = base.B2i32(ar&128 == 0)
	if ar&128 == 0 {
		F = O
		ah = N
		ai = t
		aj = bt
		goto M
	}
	as = N
	goto ae
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	O = bs
	goto al
af:
	j = v
	goto a
x:
	if P != 0 {
		goto am
	}
	ay = 0
an:
	m.StepsLeft = b
	return ay
am:
	ay = 6
	goto an
y:
	m.StepsLeft = b - 1
	Fn2296(m, k, 16819091)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Q = k
		R = x
		S = y
		T = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, h, e, z, c, i, p, d, A, N, q, r, O, B, s, t int32
	var f, C, D, E, F, G, u, v, w, P, H, j, Q, I, k, x int32
	var l, n, R, o, y, J, S, K, g int32
	_ = R
	L = m.G0
	h = L - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	z = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	p = *(*int32)(unsafe.Add(a, uint32(i+z)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	A = p + d<<2
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(N) <= uint32(c) {
		goto c
	}
	F = d - 8
	if uint32(F) <= uint32(d) {
		goto d
	}
	G = 0
e:
	u = A - 4
	v = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(G) {
		goto b
	}
	w = v - 1
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(c) < uint32(P) {
		u = u - 4
		v = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = w
	g = w + e
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
b:
	H = 8
	j = h + H
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(i+H)))
	k = 0
	x = Q - 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(uint32(x-k)>>1) + k
	n = *(*int32)(unsafe.Add(a, uint32(I+l<<2)))
	if c == n {
		goto h
	}
	R = base.B2i32(uint32(n) < uint32(c))
	if uint32(n) < uint32(c) {
		goto i
	}
	o = k
j:
	if uint32(n) < uint32(c) {
		goto k
	}
	y = l - 1
l:
	if uint32(o) <= uint32(y) {
		k = o
		x = y
		goto g
	}
	J = o - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J + e
	S = *(*int32)(unsafe.Add(a, uint32(I+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c - S
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = K - e
	g = K
	goto a
c:
	q = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(q) < uint32(r) {
		goto n
	}
o:
	g = d + e
	goto a
p:
	B = d + 9
	if uint32(B) < uint32(r) {
		goto q
	}
	s = r
r:
	if uint32(s) <= uint32(q) {
		goto b
	}
	t = d<<2 + p + 4
	f = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) < uint32(C) {
		goto t
	}
	if C == c {
		goto u
	}
	E = f + 1
	if s-1 != E {
		t = t + 4
		f = E
		goto s
	}
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(O) <= uint32(c) {
		goto p
	}
	goto o
q:
	s = B
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = f
	g = f + e
	goto a
u:
	D = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = D
	g = D + e
	goto a
d:
	G = F
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = e + l
	goto m
i:
	o = l + 1
	goto j
k:
	y = x
	goto l
}
func Fn3912(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, F, G, H, I, g, J, K, L, N, e, d, o, r, O int32
	var P, Q, R, S, T, U, p, V, W, h, X, s, Y, t, Z, i int32
	var f, aa, u, ab, v, ac, ad, c, ae, af, w, j, x, y, q, k int32
	var ag, ah, z, ai, A, B, C, aj, ak, al, am, an, ao, l, ap, aq int32
	var ar int32
	var D int64
	n = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	e = l0
	d = l1
	o = n
	r = n
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	p = n
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = r
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	i = o
	f = h
k:
	aa = m.G1
	if f != 0 {
		goto l
	}
	u = 1
m:
	if u == 0 {
		q = i
		k = f
		goto b
	}
	ab = m.G1
	v = 0
	if base.B2i32(ab == v)|base.B2i32(p == v) != 0 {
		goto n
	}
	c = i
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	y = f
q:
	q = c
	k = y
b:
	ag = m.G1
	if ag == 0 {
		goto r
	}
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = J
	d = K
	o = N
	r = L
	goto e
c:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = W
	goto i
j:
	if d == 0 {
		goto u
	}
	t = o
v:
	Z = *(*int32)(unsafe.Add(a, uint32(h+80)))
	i = t
	f = Z
	goto k
u:
	s = *(*int32)(unsafe.Add(a, uint32(h+80)))
	Y = base.B2i32(s == 0)
	if s == 0 {
		goto a
	}
	t = Y
	goto v
l:
	u = aa
	goto m
n:
	m.StepsLeft = b - 1
	ac = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		A = i
		B = f
		C = 0
		goto c
	}
	c = ac
	goto o
p:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = af + 80
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j != 0 {
		goto w
	}
	x = c
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if j == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	y = j
	goto q
w:
	x = j
	goto x
y:
	q = c
	k = c
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2743(m, e, d)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		A = q
		B = k
		C = z
		goto c
	}
	goto a
	goto a
}
func Fn3963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, d, J, K, L, N, O, P, l, f, n int32
	var o, u, v, Q, R, S, T, U, V, W, w, X, p, Y, x, y int32
	var q, c, z, i, Z, r, aa, A, j, g, ab, B, ac, C, ad, ae int32
	var af, s, D, h, ag, t, ah, ai, aj, ak, al, am, an, ao, e, ap int32
	var aq, ar int32
	k = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	l = l0
	f = l1
	n = l2
	o = l3
	u = k
	v = k
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	w = k
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	p = base.B2i32(l == f)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	y = o
	q = p
j:
	c = l
	z = y
	i = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z != 0 {
		goto l
	}
	r = base.B2i32(c == 0)
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = r
	g = i
o:
	ab = m.G1
	B = 0
	if g&base.B2i32(ab == B) == B {
		goto p
	}
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	D = g
s:
	h = D
a:
	ag = m.G1
	if ag == 0 {
		goto t
	}
b:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 24
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = J
	f = K
	n = L
	o = N
	u = P
	v = O
	goto d
v:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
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
	w = W
	goto f
g:
	p = v
	goto h
i:
	if p != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	y = x
	q = x
	goto j
l:
	r = z
	goto m
n:
	if r != 0 {
		h = i
		goto a
	}
	if c&3 != 0 {
		h = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A
	g = base.B2i32(A&127007 != 28698)
	goto o
p:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(w == C) != 0 {
		goto w
	}
x:
	ae = m.G1
	if ae == 0 {
		h = g
		goto a
	}
	goto q
w:
	m.StepsLeft = b - 1
	Fn3926(m, c, q)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto v
	}
	goto x
r:
	s = base.B2i32(j&389151 == 307226)
	if base.B2i32(s == 0)&base.B2i32(j&651295 != 569370) != 0 {
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 3947
	D = s
	goto s
t:
	t = c + n
	ah = base.B2i32(f != t)
	if f != t {
		c = t
		z = ah
		i = h
		goto k
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, F, G, H, I, g, J, K, L, N, c, n, t, u, O int32
	var P, Q, R, S, T, U, h, V, W, v, d, i, X, w, Y, x int32
	var Z, j, e, aa, y, ab, ac, f, ad, ae, af, z, ag, A, o, ah int32
	var p, B, ai, C, D, aj, ak, q, r, s, al, am, an, ao, ap, aq int32
	var k, ar, as, at int32
	l = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	c = l0
	n = l2
	t = l
	u = l
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	h = l
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	d = t
	i = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	j = c
	e = i
i:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(h == y) != 0 {
		goto j
	}
	f = j
k:
	ad = m.G1
	if ad|f != 0 {
		goto l
	}
	o = 2
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	p = o
	B = e
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = J
	n = K
	t = N
	u = L
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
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
	h = U
	goto e
f:
	W = m.G0
	v = W - 16
	m.G0 = v
	d = v
	i = base.B2i32(uint32(c-3) <= 4294967293)
	goto g
h:
	if i != 0 {
		p = c
		B = i
		goto o
	}
	w = 1
	if c != w {
		goto s
	}
	x = w
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	j = d + 12
	e = x
	goto i
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = base.B2i32(Y&-3 != 0)
	goto t
j:
	m.StepsLeft = b - 1
	ab = Fn6230(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = j
		r = e
		s = 0
		goto a
	}
	f = ab
	goto k
l:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	A = f
v:
	o = A
	goto m
u:
	m.StepsLeft = b - 1
	af = Fn6808(m, n, f, e)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		q = f
		r = e
		s = z
		goto a
	}
	A = af
	goto v
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
p:
	C = 1
	D = 2
	m.StepsLeft = b - 1
	Fn6875(m, p, C, D)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == C {
		q = p
		r = B
		s = D
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, t, ar, as, u, v, at, au, av, aw, ax, ay int32
	var az, w, aA, J, aB, aC, x, k, aD, l, aE, aF, aG, aH, aI, n int32
	var aJ, aK, aL, K, L, N, aM, aN, aO, aP, aQ, aR, aS, y, aT, aU int32
	var z, O, aV, o, p, A, aW, P, aX, aY, d, aZ, B, a0, a1, a2 int32
	var Q, a3, a4, R, S, T, a5, a6, a7, a8, a9, ba, q, bb, bc, bd int32
	var U, V, be, W, bf, X, bg, bh, bi, bj, bk, bl, C, bm, bn, bo int32
	var bp, D, bq, e, f, br, Y, bs, Z, aa, c, E, r, ab, ac, ad float64
	var g, ae, af, F, ag, G, h, ah, s, i, ai, H, bt, I, aj float64
	var ak, j, al int64
	am = m.G1
	if am == 2 {
		goto j
	}
	u = l0
	v = l1
	D = float64(0)
k:
	at = m.G1
	if at == 2 {
		goto l
	}
	w = 0
m:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(w == J) != 0 {
		goto n
	}
	e = D
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	H = e
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
	W = u
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*float64)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ar
	v = as
	D = bp
	goto k
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = X
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = u
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = aj
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	m.StepsLeft = b
	return 0
l:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	w = az
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn4391(m, v)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		aj = D
		X = 0
		goto d
	}
	e = bq
	goto o
p:
	f = base.F64_abs(e)
	ak = base.I64_reinterpret_f64(e)
	x = base.I32_wrap_i64(int64(uint64(ak)>>52)) & 2047
	if 1049 <= uint32(x) {
		goto u
	}
	if 1024 <= uint32(x) {
		goto v
	}
	if uint32(x) < 997 {
		i = f
		goto b
	}
	Z = base.F64_mul(e, e)
	aa = float64(1)
	c = base.F64_add(f, base.F64_div(Z, base.F64_add(base.F64_sqrt(base.F64_add(Z, aa)), aa)))
	E = float64(0)
	j = base.I64_reinterpret_f64(c)
	if j <= 4601133429810003967 {
		goto w
	}
	if uint64(j) <= 9218868437227405311 {
		goto e
	}
	s = c
c:
	i = s
b:
	if ak < 0 {
		goto x
	}
	ai = i
y:
	H = ai
	goto q
u:
	m.StepsLeft = b - 1
	br = Fn8063(m, f)
	a = m.M
	b = m.StepsLeft
	i = base.F64_add(br, float64(0.6931471805599453))
	goto b
v:
	Y = float64(1)
	m.StepsLeft = b - 1
	bs = Fn8063(m, base.F64_add(base.F64_add(f, f), base.F64_div(Y, base.F64_add(f, base.F64_sqrt(base.F64_add(base.F64_mul(e, e), Y))))))
	a = m.M
	b = m.StepsLeft
	i = bs
	goto b
f:
	s = ah
	goto c
g:
	F = base.F64_div(g, base.F64_add(g, float64(2)))
	ag = base.F64_mul(g, base.F64_mul(g, float64(0.5)))
	G = base.F64_mul(F, F)
	h = base.F64_mul(G, G)
	ah = base.F64_add(base.F64_mul(ae, float64(0.6931471803691238)), base.F64_add(g, base.F64_sub(base.F64_add(base.F64_mul(F, base.F64_add(ag, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(G, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), af), ag)))
	goto f
e:
	r = base.F64_add(c, float64(1))
	al = base.I64_reinterpret_f64(r)
	k = base.I32_wrap_i64(int64(uint64(al)>>32)) + 614242
	if uint32(k) <= 1129316351 {
		goto z
	}
	ac = E
A:
	ad = base.F64_convert_i32_s(int32(uint32(k)>>20) - 1023)
	g = base.F64_add(base.F64_reinterpret_i64(al&4294967295|base.I64_extend_i32_u(k&1048575+1072079006)<<32), float64(-1))
	ae = ad
	af = base.F64_add(base.F64_mul(ad, float64(1.9082149292705877e-10)), ac)
	goto g
w:
	if 13830554455654793216 <= uint64(j) {
		goto B
	}
	if uint32(base.I32_wrap_i64(int64(uint64(j)>>31))) < 2034237440 {
		goto C
	}
	if 13822319959671308288 <= uint64(j) {
		goto e
	}
	g = c
	ae = E
	af = E
	goto g
B:
	if base.F64_eq(c, float64(-1)) != 0 {
		ah = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	s = base.F64_div(base.F64_sub(c, c), float64(0))
	goto c
C:
	s = c
	goto c
z:
	if 1074790399 < uint32(k) {
		goto D
	}
	ab = base.F64_sub(c, base.F64_add(r, float64(-1)))
E:
	ac = base.F64_div(ab, r)
	goto A
D:
	ab = base.F64_add(base.F64_sub(c, r), float64(1))
	goto E
x:
	ai = base.F64_neg(i)
	goto y
r:
	l = 0
	aE = m.G1
	if aE == 2 {
		goto F
	}
	I = H
	K = l
	L = l
	N = l
G:
	aM = m.G1
	if aM == 2 {
		goto H
	}
	y = l
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	o = K
	p = L
	A = N
K:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(y == P) != 0 {
		goto L
	}
	d = o
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	B = p
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
Q:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto R
	}
a:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = 1
	be = m.G1
	if be == V {
		aj = H
		X = V
		goto d
	}
	W = U
	goto s
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	bt = *(*float64)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = bt
	K = aL
	L = aJ
	N = aK
	goto G
i:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = T
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*float64)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	U = 0
	goto h
H:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto I
J:
	aU = m.G0
	z = aU - 16
	m.G0 = z
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	o = O
	p = aV
	A = z
	goto K
L:
	m.StepsLeft = b - 1
	aX = Fn2738(m, o, p, 4, 20)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		R = o
		S = p
		T = 0
		goto i
	}
	d = aX
	goto M
N:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = I
	B = base.B2i32(d == 0)
	goto O
P:
	if B != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a1&8 != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6705(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a3 = m.G1
	if a3 == Q {
		R = d
		S = B
		T = Q
		goto i
	}
	goto a
S:
	m.G0 = A + 16
	U = d
	goto h
t:
	m.StepsLeft = b
	return W
}
func Fn4293(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aT, aU, aV, aW, aX, s, aY, aZ, a0, t, J, ag, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ah, v, ba, ai, aj, bb, bc, bd, be int32
	var bf, K, bg, bh, c, ak, bi, bj, bk, bl, bm, bn, bo, h, bp, L int32
	var bq, br, al, am, N, bs, an, bt, bu, ao, bv, bw, i, bx, by, ap int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, bK, o, p int32
	var bL, bM, bN, bO, bP, bQ, O, bR, bS, bT, bU, bV, as, bW, w, x int32
	var bX, P, bY, bZ, b0, b1, b2, j, b3, b4, b5, b6, b7, b8, Q, y int32
	var z, A, at, au, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, S, av int32
	var ci, cj, ck, B, C, T, cl, aw, ax, cm, cn, d, co, cp, ay, D int32
	var E, U, cq, az, aA, aB, cr, aC, aD, aE, aF, cs, aG, ct, cu, aH int32
	var aI, aJ, aK, cv, cw, cx, cy, cz, cA, k, cB, cC, cD, aL, aM, cE int32
	var e, cF, V, cG, cH, cI, cJ, cK, W, X, Y, cL, cM, cN, cO, cP int32
	var cQ, F, cR, cS, cT int32
	var cU, Z, cV, f, cW, cX, aa, ab, cY, ac, ad, aN, cZ, q, l, n float64
	var g, aO, aP, G, H, ae float64
	var r, af, aQ, aR, aS int64
	I = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	t = l0
	J = I
	ag = I
	Z = float64(0)
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	u = I
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = ag
n:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(u == ai) != 0 {
		goto o
	}
	n = Z
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	w = t
	x = J
	H = n
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	e = w
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	V = x
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
c:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(s)+12))
	t = aY
	J = aZ
	ag = a0
	Z = cU
	goto j
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto l
m:
	a9 = m.G0
	ah = a9 - 16
	m.G0 = ah
	v = ah
	goto n
o:
	aj = 0
	bb = m.G1
	if bb == 2 {
		goto A
	}
	c = t
	ak = aj
	f = float64(0)
B:
	bi = m.G1
	if bi == 2 {
		goto C
	}
	h = aj
D:
	bp = m.G1
	if bp != 0 {
		goto E
	}
	L = base.B2i32(c == 0)
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	N = L
H:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(h == an) != 0 {
		goto I
	}
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	ao = N
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	i = ao
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 1) != 0 {
		goto Q
	}
	aa = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	ab = aa
T:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	ac = ab
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
	ad = ac
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	aN = ad
ab:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	ar = c
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bU = m.G1
	if bU == 1 {
		W = t
		X = J
		ae = Z
		Y = 0
		goto d
	}
	n = l
	goto p
A:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cV = *(*float64)(unsafe.Add(a, uint32(K)+8))
	c = bg
	ak = bh
	f = cV
	goto B
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	l = float64(0)
	goto a
C:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto D
E:
	L = ak
	goto F
G:
	if L == 0 {
		goto af
	}
ag:
	al = 0
	am = base.B2i32(c&1 == al)
	if am == al {
		goto ah
	}
	N = am
	goto H
af:
	br = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ao = br
		goto L
	}
	goto ag
ah:
	l = base.F64_convert_i32_s(c >> 1)
	goto a
I:
	m.StepsLeft = b - 1
	Fn2312(m, c, 16795536)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = N
		q = f
		p = 0
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	i = bw&31 - 4
	goto N
O:
	switch i {
	case 0:
		goto ai
	case 1:
		ad = f
		goto X
	default:
		aN = f
		goto ab
	case 6:
	case 11:
		ab = f
		goto T
	}
	goto P
ai:
	cW = *(*float64)(unsafe.Add(a, uint32(c+12)))
	l = cW
	goto a
Q:
	m.StepsLeft = b - 1
	cX = Fn1575(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bz = m.G1
	if bz == ap {
		o = i
		q = f
		p = ap
		goto b
	}
	aa = cX
	goto R
S:
	l = aa
	goto a
U:
	m.StepsLeft = b - 1
	cY = Fn4389(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = i
		q = ab
		p = 2
		goto b
	}
	ac = cY
	goto V
W:
	l = ac
	goto a
Y:
	m.StepsLeft = b - 1
	Fn2312(m, c, 16795536)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = i
		q = ad
		p = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aq = 4
	m.StepsLeft = b - 1
	bI = Fn4368(m, c, aq, 16795536, 3505)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = i
		q = aN
		p = aq
		goto b
	}
	ar = bI
	goto ad
ae:
	cZ = *(*float64)(unsafe.Add(a, uint32(ar+12)))
	l = cZ
	goto a
q:
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(n, n)&base.F64_eq(g, g) == 0 {
		goto aj
	}
	r = base.I64_reinterpret_f64(n)
	af = base.I64_reinterpret_f64(g)
	if r != af {
		goto ak
	}
	aP = g
al:
	G = aP
e:
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	w = as
	x = bW
	H = G
	goto r
aj:
	G = base.F64_add(n, g)
	goto e
ak:
	aQ = 9223372036854775807
	aR = af & aQ
	aS = r & aQ
	if aS == 0 {
		goto am
	}
	if base.B2i32(0 <= r^af)&base.B2i32(uint64(aS) <= uint64(aR)) == 0 {
		goto an
	}
	aP = base.F64_reinterpret_i64(r + 1)
	goto al
am:
	if aR == 0 {
		goto ao
	}
	aO = base.F64_copysign(float64(5e-324), g)
ap:
	G = aO
	goto e
ao:
	aO = g
	goto ap
an:
	G = base.F64_reinterpret_i64(r - 1)
	goto e
s:
	P = 0
	bY = m.G1
	if bY == 2 {
		goto aq
	}
	Q = w
	y = x
	z = 4
	A = 20
	at = P
	au = P
ar:
	b9 = m.G1
	if b9 == 2 {
		goto as
	}
	R = P
at:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	B = Q
	C = at
	T = au
av:
	cl = m.G1
	aw = 0
	if base.B2i32(cl == aw)|base.B2i32(R == aw) != 0 {
		goto aw
	}
	d = B
ax:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto f
	}
	if D&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	aA = D
	aB = ay
az:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aC = aA
	aD = aB
	aE = base.B2i32(cr&64 == 0)
aA:
	if aE != 0 {
		goto aB
	}
	aF = 1
aC:
	if aF != 0 {
		goto aD
	}
aE:
	cu = m.G1
	if cu == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = 1
	cE = m.G1
	if cE == aM {
		W = w
		X = x
		ae = H
		Y = aM
		goto d
	}
	e = aL
	goto t
aq:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = b3
	y = b8
	z = b4
	A = b5
	at = b6
	au = b7
	goto ar
h:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	aL = 0
	goto g
as:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	R = cf
	goto at
au:
	ch = m.G0
	S = ch - 16
	m.G0 = S
	av = 12
	ci = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+av)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	B = ck
	C = S
	T = S + av
	goto av
aw:
	ax = 1
	m.StepsLeft = b - 1
	cm = Fn2736(m, B, y, z, ax, A, T)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == ax {
		aH = B
		aI = z
		aJ = A
		aK = 0
		goto h
	}
	d = cm
	goto ax
ay:
	aC = z
	aD = A
	aE = y
	goto aA
f:
	E = int32(uint32(ay-12) >> 2)
	U = 127
	cq = base.B2i32(uint32(E) < uint32(U))
	if uint32(E) < uint32(U) {
		goto aG
	}
	az = U
aH:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = az<<19 | 1610612736
	aA = cq
	aB = E
	goto az
aG:
	az = E
	goto aH
aB:
	aF = co
	goto aC
aD:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(R == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn2737(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = d
		aI = aC
		aJ = aD
		aK = aG
		goto h
	}
	goto aJ
aF:
	m.G0 = C + 16
	aL = d
	goto g
u:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = H
	V = base.B2i32(e == 0)
	goto v
w:
	if V != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cH&8 != 0 {
		goto c
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn6705(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		W = e
		X = V
		ae = H
		Y = 2
		goto d
	}
	goto c
z:
	m.G0 = v + 16
	m.StepsLeft = b
	return e
}
func Fn4294(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aT, aU, aV, aW, aX, s, aY, aZ, a0, t, J, ag, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ah, v, ba, ai, aj, bb, bc, bd, be int32
	var bf, K, bg, bh, c, ak, bi, bj, bk, bl, bm, bn, bo, h, bp, L int32
	var bq, br, al, am, N, bs, an, bt, bu, ao, bv, bw, i, bx, by, ap int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, bK, o, p int32
	var bL, bM, bN, bO, bP, bQ, O, bR, bS, bT, bU, bV, as, bW, w, x int32
	var bX, P, bY, bZ, b0, b1, b2, j, b3, b4, b5, b6, b7, b8, Q, y int32
	var z, A, at, au, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, S, av int32
	var ci, cj, ck, B, C, T, cl, aw, ax, cm, cn, d, co, cp, ay, D int32
	var E, U, cq, az, aA, aB, cr, aC, aD, aE, aF, cs, aG, ct, cu, aH int32
	var aI, aJ, aK, cv, cw, cx, cy, cz, cA, k, cB, cC, cD, aL, aM, cE int32
	var e, cF, V, cG, cH, cI, cJ, cK, W, X, Y, cL, cM, cN, cO, cP int32
	var cQ, F, cR, cS, cT int32
	var cU, Z, cV, f, cW, cX, aa, ab, cY, ac, ad, aN, cZ, q, l, n float64
	var g, aO, aP, G, H, ae float64
	var r, af, aQ, aR, aS int64
	I = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	t = l0
	J = I
	ag = I
	Z = float64(0)
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	u = I
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = ag
n:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(u == ai) != 0 {
		goto o
	}
	n = Z
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	w = t
	x = J
	H = n
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	e = w
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	V = x
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
c:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(s)+12))
	t = aY
	J = aZ
	ag = a0
	Z = cU
	goto j
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto l
m:
	a9 = m.G0
	ah = a9 - 16
	m.G0 = ah
	v = ah
	goto n
o:
	aj = 0
	bb = m.G1
	if bb == 2 {
		goto A
	}
	c = t
	ak = aj
	f = float64(0)
B:
	bi = m.G1
	if bi == 2 {
		goto C
	}
	h = aj
D:
	bp = m.G1
	if bp != 0 {
		goto E
	}
	L = base.B2i32(c == 0)
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	N = L
H:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(h == an) != 0 {
		goto I
	}
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	ao = N
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	i = ao
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 1) != 0 {
		goto Q
	}
	aa = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	ab = aa
T:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	ac = ab
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
	ad = ac
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	aN = ad
ab:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	ar = c
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bU = m.G1
	if bU == 1 {
		W = t
		X = J
		ae = Z
		Y = 0
		goto d
	}
	n = l
	goto p
A:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cV = *(*float64)(unsafe.Add(a, uint32(K)+8))
	c = bg
	ak = bh
	f = cV
	goto B
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	l = float64(0)
	goto a
C:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto D
E:
	L = ak
	goto F
G:
	if L == 0 {
		goto af
	}
ag:
	al = 0
	am = base.B2i32(c&1 == al)
	if am == al {
		goto ah
	}
	N = am
	goto H
af:
	br = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ao = br
		goto L
	}
	goto ag
ah:
	l = base.F64_convert_i32_s(c >> 1)
	goto a
I:
	m.StepsLeft = b - 1
	Fn2312(m, c, 16795536)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = N
		q = f
		p = 0
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	i = bw&31 - 4
	goto N
O:
	switch i {
	case 0:
		goto ai
	case 1:
		ad = f
		goto X
	default:
		aN = f
		goto ab
	case 6:
	case 11:
		ab = f
		goto T
	}
	goto P
ai:
	cW = *(*float64)(unsafe.Add(a, uint32(c+12)))
	l = cW
	goto a
Q:
	m.StepsLeft = b - 1
	cX = Fn1575(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bz = m.G1
	if bz == ap {
		o = i
		q = f
		p = ap
		goto b
	}
	aa = cX
	goto R
S:
	l = aa
	goto a
U:
	m.StepsLeft = b - 1
	cY = Fn4389(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = i
		q = ab
		p = 2
		goto b
	}
	ac = cY
	goto V
W:
	l = ac
	goto a
Y:
	m.StepsLeft = b - 1
	Fn2312(m, c, 16795536)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = i
		q = ad
		p = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aq = 4
	m.StepsLeft = b - 1
	bI = Fn4368(m, c, aq, 16795536, 3505)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = i
		q = aN
		p = aq
		goto b
	}
	ar = bI
	goto ad
ae:
	cZ = *(*float64)(unsafe.Add(a, uint32(ar+12)))
	l = cZ
	goto a
q:
	g = math.Float64frombits(uint64(0xfff0000000000000))
	if base.F64_eq(n, n)&base.F64_eq(g, g) == 0 {
		goto aj
	}
	r = base.I64_reinterpret_f64(n)
	af = base.I64_reinterpret_f64(g)
	if r != af {
		goto ak
	}
	aP = g
al:
	G = aP
e:
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	w = as
	x = bW
	H = G
	goto r
aj:
	G = base.F64_add(n, g)
	goto e
ak:
	aQ = 9223372036854775807
	aR = af & aQ
	aS = r & aQ
	if aS == 0 {
		goto am
	}
	if base.B2i32(0 <= r^af)&base.B2i32(uint64(aS) <= uint64(aR)) == 0 {
		goto an
	}
	aP = base.F64_reinterpret_i64(r + 1)
	goto al
am:
	if aR == 0 {
		goto ao
	}
	aO = base.F64_copysign(float64(5e-324), g)
ap:
	G = aO
	goto e
ao:
	aO = g
	goto ap
an:
	G = base.F64_reinterpret_i64(r - 1)
	goto e
s:
	P = 0
	bY = m.G1
	if bY == 2 {
		goto aq
	}
	Q = w
	y = x
	z = 4
	A = 20
	at = P
	au = P
ar:
	b9 = m.G1
	if b9 == 2 {
		goto as
	}
	R = P
at:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	B = Q
	C = at
	T = au
av:
	cl = m.G1
	aw = 0
	if base.B2i32(cl == aw)|base.B2i32(R == aw) != 0 {
		goto aw
	}
	d = B
ax:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto f
	}
	if D&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	aA = D
	aB = ay
az:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aC = aA
	aD = aB
	aE = base.B2i32(cr&64 == 0)
aA:
	if aE != 0 {
		goto aB
	}
	aF = 1
aC:
	if aF != 0 {
		goto aD
	}
aE:
	cu = m.G1
	if cu == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = 1
	cE = m.G1
	if cE == aM {
		W = w
		X = x
		ae = H
		Y = aM
		goto d
	}
	e = aL
	goto t
aq:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = b3
	y = b8
	z = b4
	A = b5
	at = b6
	au = b7
	goto ar
h:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	aL = 0
	goto g
as:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	R = cf
	goto at
au:
	ch = m.G0
	S = ch - 16
	m.G0 = S
	av = 12
	ci = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+av)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	B = ck
	C = S
	T = S + av
	goto av
aw:
	ax = 1
	m.StepsLeft = b - 1
	cm = Fn2736(m, B, y, z, ax, A, T)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == ax {
		aH = B
		aI = z
		aJ = A
		aK = 0
		goto h
	}
	d = cm
	goto ax
ay:
	aC = z
	aD = A
	aE = y
	goto aA
f:
	E = int32(uint32(ay-12) >> 2)
	U = 127
	cq = base.B2i32(uint32(E) < uint32(U))
	if uint32(E) < uint32(U) {
		goto aG
	}
	az = U
aH:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = az<<19 | 1610612736
	aA = cq
	aB = E
	goto az
aG:
	az = E
	goto aH
aB:
	aF = co
	goto aC
aD:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(R == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn2737(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = d
		aI = aC
		aJ = aD
		aK = aG
		goto h
	}
	goto aJ
aF:
	m.G0 = C + 16
	aL = d
	goto g
u:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = H
	V = base.B2i32(e == 0)
	goto v
w:
	if V != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cH&8 != 0 {
		goto c
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn6705(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		W = e
		X = V
		ae = H
		Y = 2
		goto d
	}
	goto c
z:
	m.G0 = v + 16
	m.StepsLeft = b
	return e
}
func Fn4342(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, N, O, P, Q, R, x, S, T, b, y, U, V, W, X, Y int32
	var Z, aa, e, ab, f, ac, h, z, A, i, j, ad, B, ae, af, p int32
	var ag, d, g, ah, C, ai, aj, D, q, ak, al, k, am, an, ao, r int32
	var E, ap, F, aq, ar, as, at, au, G, av, aw, s, H, ax, ay, az int32
	var aA, aB, aC, aD, I, aE, aF, t, aG, u, v, aH, J, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, K, aQ, aR, aS, aT, aU, l, n, o, aV, aW int32
	var aX, aY, aZ, a0, L, a1, a2, a3 int32
	w = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	b = l0
	y = w
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	e = w
f:
	ab = m.G1
	if ab != 0 {
		goto g
	}
	f = base.B2i32(b == 0)
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	j = f
j:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(e == B) != 0 {
		goto k
	}
	p = b
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	d = p
	g = j
b:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	D = d
	q = g
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	k = D
s:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
u:
	ao = m.G1
	if ao == 0 {
		goto v
	}
	r = k
	E = q
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	aU = m.G1
	if aU == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	y = T
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = o
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	m.StepsLeft = c
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = aa
	goto f
g:
	f = y
	goto h
i:
	if f != 0 {
		d = b
		g = f
		goto b
	}
	if b&3 != 0 {
		d = b
		g = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&31 != 2 {
		d = b
		g = h
		goto b
	}
	z = 8194
	if h&z == z {
		D = b
		q = h
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if A != -1 {
		goto A
	}
	i = 0
B:
	if i == 0 {
		r = b
		E = i
		goto w
	}
	j = i
	goto j
A:
	i = A
	goto B
k:
	m.StepsLeft = c - 1
	ae = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		l = b
		n = j
		o = 0
		goto a
	}
	p = ae
	goto l
m:
	m.StepsLeft = c
	return p
n:
	m.StepsLeft = c - 1
	Fn2272(m, d, 2)
	a = m.M
	c = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		l = d
		n = g
		o = C
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	k = al
	goto s
t:
	m.StepsLeft = c - 1
	Fn2269(m, k, 16799191, 0)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		l = k
		n = q
		o = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = 0
	aq = m.G1
	if aq == 2 {
		goto C
	}
	s = r
	H = F
D:
	ax = m.G1
	if ax == 2 {
		goto E
	}
	I = F
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	u = s
	v = H
H:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(I == J) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
L:
	aT = m.G1
	if aT == 1 {
		l = r
		n = E
		o = 3
		goto a
	}
	goto y
C:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = av
	H = aw
	goto D
M:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	goto L
E:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	I = aD
	goto F
G:
	aF = m.G0
	t = aF - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	u = aG
	v = t
	goto H
I:
	m.StepsLeft = c - 1
	Fn2269(m, u, 16956497, v)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ah, ai, aj, ak, al, i, am, an, ao, ap, d, u, c, L, aq int32
	var ar, as, at, au, av, aw, e, ax, ay, j, az, N, k, l, aA, O int32
	var aB, aC, f, aD, aE, P, v, Q, aF, aG, n, aH, R, aI, aJ, aK int32
	var aL, aM, g, aN, aO, aP, aQ, aR, w, x, y, z, S, aS, aT, aU int32
	var aV, aW, aX, aY, T, aZ, a0, U, A, B, V, a1, a2, a3, W, a4 int32
	var C, a5, X, a6, a7, a8, a9, ba, bb, bc, bd, be, h, bf, bg, bh int32
	var Y, bi, bj, D, E, bk, bl, o, bm, bn, bo, Z, F, aa, bp, ab int32
	var bq, br, bs, bt, bu, ac, bv, bw, G, ad, bx, by, bz, bA, bB, bC int32
	var bD, ae, bE, bF, H, bG, I, J, bH, af, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, ag, bQ, bR, bS, bT, bU, p, q, r, s, bV, bW, bX, bY int32
	var bZ, b0, t, b1, b2, b3 int32
	_ = a6
	K = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	d = l0
	u = l1
	c = l2
	L = K
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	e = K
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	j = L
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	l = j
j:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(e == O) != 0 {
		goto k
	}
	f = c
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	n = l
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	D = f
	E = n
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	o = d
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	Z = o
	F = D
	aa = E
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = am
	u = ap
	c = an
	L = ao
	goto d
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto f
g:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	j = base.B2i32(ay&8223 == 8194)
	goto h
i:
	if j != 0 {
		D = c
		E = j
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if N != -1 {
		goto B
	}
	k = 0
C:
	if k == 0 {
		Z = d
		F = c
		aa = k
		goto x
	}
	l = k
	goto j
B:
	k = N
	goto C
k:
	m.StepsLeft = b - 1
	aB = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		p = d
		q = c
		r = l
		s = 0
		goto a
	}
	f = aB
	goto l
m:
	aE = m.G0
	P = 16
	v = aE - P
	m.G0 = v
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aG = Fn6861(m, aF)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + P
	n = base.B2i32(aG != 0)
	goto n
o:
	R = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	w = f
	x = d
	y = u
	z = n
	S = R
E:
	aS = m.G1
	if aS == 2 {
		goto F
	}
	T = R
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	C = S
I:
	a5 = m.G1
	X = 0
	if base.B2i32(a5 == X)|base.B2i32(T == X) != 0 {
		goto J
	}
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
b:
	Y = 1
	bi = m.G1
	if bi == Y {
		p = d
		q = f
		r = n
		s = Y
		goto a
	}
	goto p
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = aN
	x = aO
	y = aP
	z = aQ
	S = aR
	goto E
M:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	goto b
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto G
H:
	a0 = m.G0
	U = 16
	A = a0 - U
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	V = B + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	a2 = Fn6862(m, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B+80))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(a3+U)))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a4 | 2048
	C = A
	goto I
J:
	m.StepsLeft = b - 1
	a6 = Fn7043(m, w, 3281, x, y, z)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto M
	}
	goto K
L:
	m.G0 = C + 16
	goto b
q:
	m.StepsLeft = b
	return f
s:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	o = bl
	goto t
u:
	m.StepsLeft = b - 1
	Fn2269(m, o, 16799191, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		p = o
		q = D
		r = E
		s = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ab = 0
	bq = m.G1
	if bq == 2 {
		goto N
	}
	G = F
	ad = ab
O:
	bx = m.G1
	if bx == 2 {
		goto P
	}
	ae = ab
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	I = G
	J = ad
S:
	bH = m.G1
	af = 0
	if base.B2i32(bH == af)|base.B2i32(ae == af) != 0 {
		goto T
	}
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 1 {
		p = Z
		q = F
		r = aa
		s = 3
		goto a
	}
	goto z
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	G = bv
	ad = bw
	goto O
X:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = I
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = J
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	goto W
P:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ae = bD
	goto Q
R:
	bF = m.G0
	H = bF - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	bG = *(*int32)(unsafe.Add(a, _consts[17]))
	I = bG
	J = H
	goto S
T:
	m.StepsLeft = b - 1
	Fn2269(m, I, 16956497, J)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, k, l, t int32
	var e, u, J, ao, h, ap, aq, ar, as, at, au, av, v, aw, K, w int32
	var ax, ay, az, aA, aB, n, aC, aD, aE, aF, o, x, y, z, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, L, N, aO, aP, O, aQ, aR, aS, aT, aU int32
	var aV, aW, p, aX, aY, aZ, P, a0, b, a1, a2, Q, i, a3, A, B int32
	var R, q, a4, C, j, a5, D, S, a6, a7, E, T, a8, a9, F, U int32
	var ba, bb, V, r, G, H, W, bc, bd, f, I, X, be, Y, bf, bg int32
	var Z, aa, ab, ac, bh, bi, bj, bk, bl, bm, g, bn, bo, bp int32
	s = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	k = l0
	l = l1
	t = l2
	e = l3
	u = s
	J = s
h:
	ao = m.G1
	if ao != 0 {
		goto i
	}
	h = 2
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	v = s
l:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(v == K) != 0 {
		goto m
	}
	b = u
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	I = l
	X = h
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = c
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = ai
	l = aj
	t = ak
	e = al
	u = am
	J = an
	goto h
i:
	h = J
	goto j
k:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto l
m:
	w = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	o = k
	x = e
	y = w
	z = w
u:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto v
	}
	L = w
w:
	if base.B2i32(aG == 0)|base.B2i32(L == 0) != 0 {
		goto x
	}
	O = o
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		Z = l
		aa = h
		ab = u
		ac = 0
		goto b
	}
	b = P
	goto n
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aC
	x = aD
	y = aE
	z = aF
	goto u
A:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	P = 0
	goto c
v:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	L = aN
	goto w
x:
	N = 0
	m.StepsLeft = c - 1
	aO = Fn6911(m, o, x, y, z, 10, N)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto A
	}
	O = aO
	goto y
z:
	P = O
	goto c
o:
	switch b - 2 {
	case 0, 8:
		R = h
		goto B
	default:
	}
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	A = h
	B = a2 & 31
e:
	if B != l {
		goto C
	}
	R = b
B:
	m.StepsLeft = c
	return R
C:
	q = 0
	a4 = m.G0
	C = a4 - 16
	if 174 < uint32(e) {
		goto D
	}
	j = e
E:
	if j == 0 {
		f = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5) <= uint32(j) {
		f = q
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	S = D + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if a6&1 == 0 {
		goto F
	}
	E = S
G:
	T = int32(uint32(j) >> 9)
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(a8) <= uint32(T) {
		r = q
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(a9+T<<2)))
	if F == 0 {
		r = q
		goto f
	}
	U = F + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if ba&1 != 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bb
I:
	r = V + j&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	G = 0
	if r == G {
		f = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if H == 0 {
		f = G
		goto a
	}
	W = H + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if bc&32 == 0 {
		f = W
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	f = bd
a:
	I = f
	X = A
	goto p
d:
	Q = 1
	i = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(i) <= 5)&(int32(base.Ui32(int32(43))>>(uint(i)%32))&Q) == 0 {
		A = i
		B = b&Q | 20
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[39])))
	A = i
	B = a3
	goto e
D:
	j = int32(uint32(e) >> 4)
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	E = a7
	goto G
H:
	V = U
	goto I
q:
	m.StepsLeft = c - 1
	Fn2316(m, k, t, I, b)
	a = m.M
	c = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		Z = I
		aa = X
		ab = b
		ac = Y
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4379(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, d, G, H, I, J, e, s, f, t, K int32
	var L, N, O, P, Q, R, k, S, T, l, c, n, U, u, v, V int32
	var W, o, X, p, Y, Z, g, h, aa, ab, q, ac, w, ad, ae, af int32
	var x, r, ag, y, z, A, ah, ai, aj, ak, al, am, i, an, ao, ap int32
	j = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	e = l0
	s = j
	f = 1
	t = j
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = j
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = s
	n = t
h:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(k == u) != 0 {
		goto i
	}
	o = e
j:
	X = m.G1
	if X != 0 {
		goto k
	}
	p = base.B2i32(o == 0)
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	g = p
	h = f
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	q = g
p:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
t:
	af = m.G1
	if af != 0 {
		goto u
	}
	x = 0
v:
	r = x
a:
	ag = m.G1
	if ag == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = G
	s = J
	f = I
	t = H
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = A
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto f
g:
	T = m.G0
	l = T - 16
	m.G0 = l
	c = l
	n = l + 12
	goto h
i:
	v = 1
	m.StepsLeft = b - 1
	V = Fn1752(m, e, 17898212, v, n)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == v {
		y = e
		z = f
		A = 0
		goto b
	}
	o = V
	goto j
k:
	p = o
	goto l
m:
	if p != 0 {
		r = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Z
	h = 1
	goto n
o:
	switch g {
	case 0:
		goto t
	default:
	case 6:
		r = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16826539
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	q = ab
	goto p
q:
	m.StepsLeft = b - 1
	Fn2269(m, q, 17898176, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	ad = m.G1
	if ad == w {
		y = q
		z = h
		A = w
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	x = h
	goto v
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
}
func Fn4390(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aa, ab, ac, ad, ae, F, af, ag, c, G, ah, ai, aj, ak, al int32
	var am, an, i, ao, j, ap, H, aq, ar, k, as, I, at, au, l, av int32
	var s, aw, ax, n, ay, az, J, aA, o, aB, K, aC, aD, L, aE, t int32
	var aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, p, q, u, r int32
	var v, N, aQ, g, aR, aS, aT, aU, aV, aW, aX, w, aY, O, x, aZ int32
	var a0, d, a1, a2, P, h, a3, y, z, Q, a4, A, R, a5, S, a6 int32
	var a7, T, U, V, W, a8, a9, ba, bb, bc, bd, f, be, bf, bg, X int32
	var bh, Y, B, bi, C, D, bj, bk, bl, bm, bn, bo, Z, bp, bq, br int32
	E = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
	G = E
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	i = E
k:
	ao = m.G1
	if ao != 0 {
		goto l
	}
	j = base.B2i32(c == 0)
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	k = j
o:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(i == I) != 0 {
		goto p
	}
	l = k
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	s = l
b:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	n = s
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	o = n
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	K = o
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
z:
	L = K
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	Y = c
C:
	B = Y
c:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = af
	G = ag
	goto i
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = D
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	m.StepsLeft = b
	return 0
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto k
l:
	j = G
	goto m
n:
	if j != 0 {
		s = j
		goto b
	}
	H = c & 3
	if H != 0 {
		s = H
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 == 4 {
		B = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[40]))
	k = ar
	goto o
p:
	m.StepsLeft = b - 1
	at = Fn4349(m, c, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = k
		D = 0
		goto a
	}
	l = at
	goto q
r:
	if l != 0 {
		K = l
		goto x
	}
	m.StepsLeft = b
	return 2
s:
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	n = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn4349(m, c, n)
	a = m.M
	b = m.StepsLeft
	J = 1
	aA = m.G1
	if aA == J {
		C = n
		D = J
		goto a
	}
	o = az
	goto v
w:
	if o != 0 {
		L = o
		goto A
	}
	m.StepsLeft = b
	return 2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 == 4 {
		B = c
		goto c
	}
	goto z
B:
	t = 0
	aF = m.G1
	if aF == 2 {
		goto E
	}
	p = c
	q = 4
	u = 16795536
	r = 3505
	v = t
	N = t
F:
	aQ = m.G1
	if aQ != 0 {
		goto G
	}
	g = 2
H:
	aR = m.G1
	if aR == 2 {
		goto I
	}
	w = t
J:
	aY = m.G1
	O = 0
	if base.B2i32(aY == O)|base.B2i32(w == O) != 0 {
		goto K
	}
	d = v
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	A = q
	R = g
N:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		C = L
		D = 2
		goto a
	}
	Y = X
	goto C
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	X = 0
	goto d
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = aK
	q = aL
	u = aM
	r = aN
	v = aO
	N = aP
	goto F
G:
	g = N
	goto H
I:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = aX
	goto J
K:
	x = 0
	m.StepsLeft = b - 1
	aZ = Fn7036(m, p, r, x, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		T = q
		U = g
		V = v
		W = x
		goto e
	}
	d = aZ
	goto L
M:
	switch d - 2 {
	case 0, 8:
		Q = g
		goto R
	default:
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	y = g
	z = a2 & 31
g:
	if z != q {
		goto S
	}
	Q = d
R:
	X = Q
	goto d
S:
	m.StepsLeft = b - 1
	a4 = Fn6220(m, r)
	a = m.M
	b = m.StepsLeft
	A = a4
	R = y
	goto N
f:
	P = 1
	h = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(h) <= 5)&(int32(base.Ui32(int32(43))>>(uint(h)%32))&P) == 0 {
		y = h
		z = d&P | 20
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[39])))
	y = h
	z = a3
	goto g
O:
	m.StepsLeft = b - 1
	Fn2316(m, p, u, A, d)
	a = m.M
	b = m.StepsLeft
	S = 1
	a6 = m.G1
	if a6 == S {
		T = A
		U = R
		V = d
		W = S
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return B
}
func Fn4495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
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
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	g = y
	j = z
	k = A
	f = B
	h = C
	n = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	N = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn4142(m, i, 83, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 21248
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, g, i int32
	var j, k, l, f, o, G, H, I, J, K, L, N, p, O, P, h int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	k = l3
	l = l4
	f = l5
	o = n
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	p = n
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	h = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = h
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 28
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = z
	i = A
	j = B
	k = C
	l = D
	f = E
	o = F
	goto b
j:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 28
	m.StepsLeft = e
	return 0
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(g+204)))
	h = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn4142(m, h, 20, 40)
	a = m.M
	e = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	b = R
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l
	*(*int32)(unsafe.Add(a, uint32(b+32))) = k
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = e
	return b
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, v, w, x, y, d, z, A, B, C, D, E, g, i, j int32
	var k, f, n, F, G, H, I, J, K, L, o, N, O, h, P, p int32
	var q, Q, R, b, S, r, s, T, U, V, W, X, Y, Z, aa, e int32
	var ab, ac, ad int32
	var t, ae, af int64
	l = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	k = l3
	f = l4
	n = l
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	o = l
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	h = n
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 24
	y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = z
	i = A
	j = B
	k = C
	f = D
	n = E
	goto b
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 24
	m.StepsLeft = c
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	o = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(g+204)))
	h = O
	goto f
g:
	q = 0
	m.StepsLeft = c - 1
	Q = Fn4142(m, h, q, 40)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = af
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	m.StepsLeft = c
	return b
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, j, v, n, k int32
	var w, an, ao, ap, aq, ar, as, at, x, au, G, o, av, aw, ax, ay int32
	var az, y, aA, aB, aC, p, e, H, aD, aE, aF, aG, aH, aI, aJ, z int32
	var aK, I, J, A, K, aL, L, q, aM, r, B, g, N, aN, s, O int32
	var P, aO, Q, R, f, aP, aQ, t, C, aR, S, aS, h, d, aT, D int32
	var aU, T, aV, U, V, W, aW, aX, aY, aZ, a0, a1, E, a2, a3, a4 int32
	var a5, a6, a7, u, a8, a9, X, ba, b, bb, Y, Z, bc, bd, aa, ab int32
	var be, bf, bg, bh, bi, bj, l, bk, bl, bm int32
	var ac, bn, bo int64
	F = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	j = l0
	v = l1
	n = l2
	k = l3
	w = F
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	x = F
h:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(x == G) != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	u = w
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(x == 1) != 0 {
		goto m
	}
	b = u
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = ai
	v = aj
	n = ak
	k = al
	w = am
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ab
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = c
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	x = at
	goto h
i:
	o = 0
	av = m.G1
	if av == 2 {
		goto p
	}
	p = j
	e = n
	H = o
q:
	aD = m.G1
	if aD == 2 {
		goto r
	}
	z = o
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	J = o
	A = H
	K = o
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	t = e
	C = A
w:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(z == S) != 0 {
		goto x
	}
y:
	h = t
	d = C
a:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	D = h
A:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(z == 1) != 0 {
		goto B
	}
b:
	a5 = m.G1
	if a5 == 1 {
		aa = w
		ab = 0
		goto c
	}
	goto j
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	p = aA
	e = aB
	H = aC
	goto q
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	goto b
r:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto s
t:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I
	A = 0
	K = base.B2i32(I&32512 == 20224)
	goto u
v:
	if K != 0 {
		goto C
	}
	r = e
	B = J
	g = A
D:
	switch int32(uint32(B)>>8)&127 - 76 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		s = r
		O = B
	}
G:
	if O&32512 != 11008 {
		h = s
		d = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+32)))
	if P != 0 {
		goto H
	}
	Q = s
I:
	R = Q + 24
J:
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == 0 {
		h = f
		d = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP&32512 != 11520 {
		h = f
		d = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if aQ != 0 {
		h = f
		d = g
		goto a
	}
	t = f + 4
	C = g
	goto w
C:
	L = *(*int32)(unsafe.Add(a, uint32(e+28)))
	q = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if q == 0 {
		h = q
		d = L
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	r = q
	B = aM
	g = L
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	s = N
	O = aN
	goto G
F:
	R = r + 28
	goto J
H:
	aO = *(*int32)(unsafe.Add(a, uint32(P+28)))
	Q = aO
	goto I
x:
	m.StepsLeft = c - 1
	Fn4493(m, p, t, 16788908)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		U = t
		V = C
		W = 0
		goto d
	}
	goto y
z:
	if d == 0 {
		goto b
	}
	D = d + 4
	goto A
B:
	m.StepsLeft = c - 1
	Fn4493(m, p, D, 16788872)
	a = m.M
	c = m.StepsLeft
	T = 1
	aV = m.G1
	if aV == T {
		U = D
		V = d
		W = T
		goto d
	}
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+204)))
	u = a7
	goto l
m:
	m.StepsLeft = c - 1
	a9 = Fn4142(m, u, 103, 36)
	a = m.M
	c = m.StepsLeft
	X = 1
	ba = m.G1
	if ba == X {
		aa = u
		ab = X
		goto c
	}
	b = a9
	goto n
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	bn = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 146
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	Y = j + 208
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc&32767 | bd<<15
	m.StepsLeft = c
	return b
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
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
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	g = y
	j = z
	k = A
	f = B
	h = C
	n = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	N = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn4142(m, i, 90, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23040
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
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
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	g = y
	j = z
	k = A
	f = B
	h = C
	n = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	N = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn4142(m, i, 91, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23296
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, x, y, z, A, f, B, C, D, E, e, g, h, d, F, G int32
	var H, I, J, K, L, l, N, n, o, O, P, i, Q, R, j, S int32
	var T, p, U, b, V, q, r, W, X, s, t, u, Y, Z, aa, ab int32
	var ac, ad, k, ae, af, ag int32
	var v, ah, ai int64
	w = m.G1
	if w == 2 {
		goto b
	}
	e = l0
	g = l1
	h = l2
	d = l3
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	l = 0
e:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(l == n) != 0 {
		goto f
	}
	i = g
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	j = h
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	b = j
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
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = B
	g = C
	h = D
	d = E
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
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
	m.StepsLeft = c
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto e
f:
	o = 0
	m.StepsLeft = c - 1
	O = Fn4489(m, e, g, h, o, d)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		s = g
		t = h
		u = o
		goto a
	}
	i = O
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(e+204)))
	j = R
	goto i
j:
	m.StepsLeft = c - 1
	T = Fn4142(m, j, 11, 32)
	a = m.M
	c = m.StepsLeft
	p = 1
	U = m.G1
	if U == p {
		s = i
		t = j
		u = p
		goto a
	}
	b = T
	goto k
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2816
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(i+32))) = b
	q = e + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	m.StepsLeft = c
	return b
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, S, T, U, V, W, e, X, Y, Z, aa, ab, f, j, t, B int32
	var C, ac, ad, ae, af, ag, ah, ai, g, aj, D, ak, c, k, al, E int32
	var am, F, u, an, ao, ap, aq, ar, G, as, at, v, w, au, av, aw int32
	var ax, ay, az, aA, x, aB, H, aC, aD, y, aE, aF, I, aG, d, aH int32
	var J, K, aI, aJ, aK, aL, aM, aN, L, aO, aP, aQ, N, aR, l, aS int32
	var h, aT, aU, O, aV, n, aW, aX, P, o, z, aY, aZ, a0, Q, a1 int32
	var A, R, a2, a3, p, q, r, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	s = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	f = l0
	j = l1
	t = l2
	B = s
	C = s
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	g = s
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	c = B
	k = C
j:
	al = m.G1
	if k != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	h = f
n:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	n = c
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	P = h
r:
	o = P
	z = n
s:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	Q = o
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	A = Q
	R = z
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
b:
	m.StepsLeft = b
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = X
	j = ab
	t = Y
	B = Z
	C = aa
	goto f
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = r
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = b
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto h
i:
	D = f + 136
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	c = D
	k = ak
	goto j
k:
	E = al
	goto l
m:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(g == F) != 0 {
		goto y
	}
	l = f
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	h = l
	goto n
y:
	u = 0
	an = m.G1
	if an == 2 {
		goto B
	}
	v = u
	w = u
C:
	au = m.G1
	if au == 2 {
		goto D
	}
	x = u
E:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(x == H) != 0 {
		goto F
	}
	y = w
G:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(x == 1) != 0 {
		goto H
	}
	d = v
I:
	aH = m.G1
	if aH == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		p = f
		q = c
		r = 0
		goto a
	}
	l = N
	goto z
B:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v = as
	w = at
	goto C
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	N = 0
	goto c
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	x = aA
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn2867(m, 48)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		J = w
		K = 0
		goto d
	}
	y = aC
	goto G
H:
	m.StepsLeft = b - 1
	aF = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		J = y
		K = I
		goto d
	}
	d = aF
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 18003472
	*(*int64)(unsafe.Add(a, uint32(d))) = 770
	N = d
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	o = l
	z = c
	goto s
o:
	m.StepsLeft = b - 1
	aU = Fn5738(m, k, j, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aV = m.G1
	if aV == O {
		p = h
		q = c
		r = O
		goto a
	}
	n = aU
	goto p
q:
	if n != 0 {
		A = h
		R = n
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+136)))
	P = aX
	goto r
t:
	m.StepsLeft = b - 1
	aZ = Fn5741(m, o, j, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		p = o
		q = z
		r = 2
		goto a
	}
	Q = aZ
	goto u
v:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn4493(m, A, t, 16859154)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		p = A
		q = R
		r = 3
		goto a
	}
	goto b
	goto b
}
func Fn4640(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, z, A, B, C, D, d, E, F, G, H, b, o, p, e, I int32
	var J, K, L, N, O, P, q, Q, r, R, f, l, S, T, s, U int32
	var g, V, t, W, X, u, Y, Z, v, h, w, aa, n, x, ab, ac int32
	var y, i, ad, ae, af, ag, ah, ai, aj, j, ak, al, am int32
	k = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	b = l0
	o = k
	p = k
	e = 1
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	q = k
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	f = o
	l = p
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	g = l
j:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(q == t) != 0 {
		goto k
	}
	u = e
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	v = f
n:
	h = v
	w = g
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	y = w
q:
	i = y
a:
	ad = m.G1
	if ad == 0 {
		goto r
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
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = E
	o = H
	p = G
	e = F
	goto d
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = c
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+40)))
	R = *(*int32)(unsafe.Add(a, uint32(b+44)))
	f = r
	l = base.B2i32(uint32(R) <= uint32(r))
	goto h
i:
	if l != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	if T&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+32)))
	U = base.B2i32(uint32(s) < 2)
	if uint32(s) < 2 {
		h = f
		w = U
		goto o
	}
b:
	g = -1
	goto j
k:
	m.StepsLeft = c - 1
	W = Fn4639(m, b, e)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto s
	}
	u = W
	goto l
m:
	if u != 0 {
		i = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+40)))
	v = Z
	goto n
p:
	n = h + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != 13 {
		i = x
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(ab) <= uint32(n) {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac != 10 {
		i = 13
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = h + 2
	y = 10
	goto q
t:
	m.StepsLeft = c
	return 13
r:
	m.StepsLeft = c
	return i
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, N, O, P, Q, c, R, S, T, U, V, d, k, e, x int32
	var y, W, X, Y, Z, aa, ab, ac, z, ad, A, l, n, o, p, B int32
	var ae, af, C, q, D, E, r, s, F, g, ag, t, G, ah, h, u int32
	var i, v, ai, H, aj, ak, I, al, J, K, w, am, an, ao, ap, aq int32
	var ar, as, f, at, au, av int32
	j = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	d = l0
	k = l1
	e = l2
	x = j
	y = j
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	z = j
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	r = k
	s = e
	F = x
	g = y
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	h = d
	u = r
	i = s
	v = F
i:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(z == H) != 0 {
		goto j
	}
	I = h
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	K = i
m:
	w = K
a:
	am = m.G1
	if am == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = R
	k = V
	e = S
	x = T
	y = U
	goto c
o:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	z = ac
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(d+44)))
	l = *(*int32)(unsafe.Add(a, uint32(d+40)))
	n = l + e
	if uint32(A) <= uint32(n-1) {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	E = 0
s:
	if E != 0 {
		goto t
	}
	r = base.B2i32(uint32(A) <= uint32(n))
	s = 1
	F = l
	g = n
	goto g
p:
	m.StepsLeft = b
	return 0
q:
	o = l
	p = k
	B = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = ae - af
	if C != 0 {
		E = C
		goto s
	}
	q = 1
	D = B - q
	if D != 0 {
		o = o + q
		p = p + q
		B = D
		goto u
	}
	goto r
t:
	m.StepsLeft = b
	return 0
h:
	if r != 0 {
		w = s
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 33 {
		goto v
	}
	if t == 63 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+156)))
	ah = *(*int32)(unsafe.Add(a, uint32(G+48)))
	h = G
	u = t
	i = 0
	v = ah
	goto i
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	aj = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, u, 13, h)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto o
	}
	I = aj
	goto k
l:
	if I != 0 {
		w = i
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	K = base.B2i32(J&255 != 95) & base.B2i32(0 <= J)
	goto m
n:
	m.StepsLeft = b
	return w
}
func Fn4707(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, as, at, au, av, aw, w, ax, ay, az, k, O, x, aA, aB, aC int32
	var aD, aE, aF, aG, l, aH, aI, P, f, aJ, Q, R, aK, aL, h, aM int32
	var aN, g, S, aO, T, aP, U, aQ, V, i, n, W, aR, aS, y, aT int32
	var aU, aV, aW, aX, z, aY, aZ, a0, j, X, Y, a1, a2, a3, a4, a5 int32
	var a6, a7, Z, a8, aa, a9, o, p, ba, ab, A, bb, bc, d, bd, B int32
	var ac, be, ad, ae, bf, bg, bh, bi, bj, bk, C, bl, bm, bn, af, ag int32
	var bo, ah, D, bp, q, bq, ai, E, br, bs, bt, bu, bv, r, bw, bx int32
	var by, bz, e, s, aj, F, bA, bB, bC, bD, bE, bF, bG, G, bH, bI int32
	var t, bJ, ak, bK, bL, c, bM, H, bN, bO, al, bP, bQ, am, bR, an int32
	var ao, ap, bS, bT, bU, bV, bW, bX, u, bY, bZ, b0, I, b1, aq, ar int32
	var b2, J, K, L, b3, b4, b5, b6, b7, b8, N, b9, ca, cb int32
	v = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	k = l0
	O = v
	x = v
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	l = v
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	f = O
l:
	aJ = m.G1
	Q = 0
	if base.B2i32(aJ == Q)|base.B2i32(l == Q) != 0 {
		goto m
	}
	h = k
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	i = h
	n = x
p:
	W = 1
	aR = m.G1
	if aR|n == 0 {
		D = i<<(uint(W)%32) | W
		goto q
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ah = i
s:
	D = ah
q:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	q = D
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	aq = q
w:
	ar = aq
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = ax
	O = az
	x = ay
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = L
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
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
	l = aG
	goto j
k:
	aI = m.G0
	P = aI - 16
	m.G0 = P
	f = P
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	aK = Fn4703(m, k, R)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		J = k
		K = x
		L = R
		goto a
	}
	h = aK
	goto n
o:
	if h == 0 {
		ar = 2
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	g = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	if S&31 == 5 {
		U = g
		goto z
	}
d:
	if S&8192 != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+20)))
	T = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aP
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	i = V
	n = base.B2i32(V+1073741824 < 0)
	goto p
A:
	T = g + 12
	goto B
r:
	y = 0
	aT = m.G1
	if aT == 2 {
		goto C
	}
	j = i
	X = y
	Y = y
D:
	a1 = m.G1
	if a1 == 2 {
		goto E
	}
	Z = y
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	o = X
	p = Y
H:
	ba = m.G1
	ab = 0
	if base.B2i32(ba == ab)|base.B2i32(Z == ab) != 0 {
		goto I
	}
	d = o
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = 1
	bo = m.G1
	if bo == ag {
		J = i
		K = n
		L = ag
		goto a
	}
	ah = af
	goto s
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j = aY
	X = aZ
	Y = a0
	goto D
L:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	af = 0
	goto e
E:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = a7
	goto F
G:
	aa = j >> 31
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	o = a9
	p = aa ^ j - aa
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	bb = Fn1529(m, o, A, A)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == A {
		goto L
	}
	d = bb
	goto J
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = p
	ad = B
	ae = 1
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ae
	if j < 0 {
		goto O
	}
P:
	af = d
	goto e
M:
	ac = B&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ad = ac
	ae = p
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad & -8193
	goto P
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	q = f + 8
	goto u
v:
	ai = 2
	E = 0
	br = m.G1
	if br == ai {
		goto Q
	}
	e = ai
	s = q
	aj = E
	F = E
R:
	bA = m.G1
	if bA == 2 {
		goto S
	}
	G = E
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	t = aj
V:
	bJ = m.G1
	ak = 0
	if base.B2i32(bJ == ak)|base.B2i32(G == ak) != 0 {
		goto W
	}
	c = t
X:
	bM = m.G1
	if bM != 0 {
		goto Y
	}
	H = base.B2i32(e <= 0)
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(G == 1) != 0 {
		goto ac
	}
ad:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
b:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		J = q
		K = n
		L = 2
		goto a
	}
	aq = I
	goto w
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bw
	s = bz
	aj = bx
	F = by
	goto R
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	I = 0
	goto c
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	G = bG
	goto T
U:
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	t = bI
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn1339(m, t, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		an = t
		ao = F
		ap = 0
		goto f
	}
	c = bK
	goto X
Y:
	H = F
	goto Z
aa:
	if H != 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1343(m, c, 0, e, s, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bP = m.G1
	if bP == al {
		an = c
		ao = H
		ap = al
		goto f
	}
	goto ad
ae:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am&-4161537 | e<<15
	I = c
	goto c
af:
	I = c
	goto c
y:
	m.G0 = f + 16
	m.StepsLeft = b
	return ar
}
func Fn4764(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, x, ab, o, ac, i, j, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	q = I
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = R
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	n = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17995360 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if u != 0 {
		n = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, h, 17995360)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(x+16)))
	o = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if o&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ac = Fn6218(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ac
v:
	x = w
	goto w
x:
	m.StepsLeft = b
	return o<<8 | 14
r:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16871837)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, x, ab, ac, o, ad, i, j, ae int32
	var y, af, ag, z, A, B, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	q = I
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = R
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	n = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17995360 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if u != 0 {
		n = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, h, 17995360)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	o = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	if o&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ad = Fn6218(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ad
v:
	x = w
	goto w
x:
	m.StepsLeft = b
	return o<<8 | 14
r:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16871837)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, y, z, A, B, C, h, D, E, F, b, i, l, G, H, I int32
	var J, K, L, N, j, O, P, n, c, o, p, Q, R, S, e, q int32
	var T, r, U, s, t, V, W, X, g, Y, Z, u, aa, v, ab, w int32
	var x, ac, ad, ae, af, ag, ah, k, ai, aj, ak int32
	f = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	i = l2
	l = f
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	j = f
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	c = l
	o = f
	p = f
g:
	Q = m.G1
	if Q|p == 0 {
		goto h
	}
i:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(j == s) != 0 {
		goto j
	}
k:
	W = m.G1
	if W == 0 {
		goto l
	}
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	g = b
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	v = g
q:
	ab = m.G1
	if ab == 0 {
		goto r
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
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = D
	i = E
	l = F
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = d
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto e
f:
	P = m.G0
	n = P - 16
	m.G0 = n
	c = n
	o = 1
	p = base.B2i32(b <= 0)
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if b != 1 {
		goto s
	}
	e = o
	q = 2
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if uint32(b) <= uint32(e) {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(e<<2+l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	r = e + 1
v:
	if b == r {
		goto m
	}
	goto i
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = 2
	q = S
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	r = e
	goto v
j:
	t = 1
	m.StepsLeft = d - 1
	Fn6875(m, b, t, 3)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == t {
		w = b
		x = 0
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	g = b + 1
	goto o
p:
	m.StepsLeft = d - 1
	Z = Fn7062(m, g, c, 2)
	a = m.M
	d = m.StepsLeft
	u = 1
	aa = m.G1
	if aa == u {
		w = g
		x = u
		goto a
	}
	v = Z
	goto q
r:
	m.G0 = c + 16
	m.StepsLeft = d
	return v
}
func Fn4803(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, z, A, B, C, o, D, E, F, c, p, s, G, H, I int32
	var J, K, L, N, d, O, P, t, e, Q, u, R, S, i, T, v int32
	var U, V, j, W, X, Y, k, Z, aa, ab, w, ac, l, q, ad, ae int32
	var af, x, ag, f, g, h, ah, ai, aj, ak, al, am, r, an, ao, ap int32
	n = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	p = n
	s = n
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	d = n
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	e = s
g:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(d == u) != 0 {
		goto h
	}
i:
	S = m.G1
	if S != 0 {
		goto j
	}
	i = c + 4
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if V != 0 {
		goto n
	}
	j = c + 8
o:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 2) != 0 {
		goto p
	}
q:
	Y = m.G1
	if Y != 0 {
		goto r
	}
	k = c + 12
s:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	ab = m.G1
	if ab == 0 {
		goto v
	}
	l = c
	q = k
w:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 4) != 0 {
		goto x
	}
y:
	af = m.G1
	if af == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = D
	p = E
	s = F
	goto c
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = h
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
	m.StepsLeft = b
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto e
f:
	P = m.G0
	t = P - 16
	m.G0 = t
	e = t
	goto g
h:
	m.StepsLeft = b - 1
	Fn2795(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		f = c
		g = p
		h = 0
		goto a
	}
	goto i
j:
	i = p
	goto k
l:
	m.StepsLeft = b - 1
	Fn2795(m, i)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		f = c
		g = i
		h = v
		goto a
	}
	goto m
n:
	j = i
	goto o
p:
	m.StepsLeft = b - 1
	Fn2795(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		f = c
		g = j
		h = 2
		goto a
	}
	goto q
r:
	k = j
	goto s
t:
	m.StepsLeft = b - 1
	Fn2795(m, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		f = c
		g = k
		h = 3
		goto a
	}
	goto u
v:
	w = c + 16
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	l = w
	q = e + 12
	goto w
x:
	m.StepsLeft = b - 1
	Fn2795(m, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		f = l
		g = q
		h = 4
		goto a
	}
	goto y
z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != ag {
		goto B
	}
C:
	m.G0 = e + 16
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	goto C
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, P, Q, R, S, T, d, U, V, W, X, Y, Z, f, o, p int32
	var q, r, s, aa, ab, ac, ad, ae, af, ag, j, ah, D, k, ai, aj int32
	var ak, al, am, g, an, ao, ap, aq, ar, t, u, l, E, F, as, at int32
	var au, av, aw, ax, ay, G, az, aA, v, H, aB, aC, aD, w, x, aE int32
	var I, aF, aG, J, aH, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ, K int32
	var aR, c, aS, L, aT, aU, N, n, aV, O, aW, aX, aY, aZ, y, a0 int32
	var a1, a2, a3, z, A, B, C, a4, a5, a6, a7, a8, a9, e, ba, bb int32
	var bc int32
	i = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	f = l0
	o = l1
	p = l2
	q = i
	r = i
	s = i
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	j = i
g:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(j == D) != 0 {
		goto h
	}
	c = r
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	n = q
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	y = f
o:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = U
	o = Z
	p = V
	q = X
	r = Y
	s = W
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	j = ag
	goto g
h:
	k = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	t = k
	u = 96
	l = 17995628
	E = k
	F = k
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	G = k
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	w = E
	x = F
y:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(G == I) != 0 {
		goto z
	}
	J = l
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		z = f
		A = q
		B = r
		C = 0
		goto a
	}
	c = K
	goto i
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = an
	u = ao
	l = ap
	E = ar
	F = aq
	goto u
C:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	K = 0
	goto c
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	G = ay
	goto w
x:
	aA = m.G0
	v = aA - 16
	m.G0 = v
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	aB = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	w = aD
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aF = Fn2750(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto C
	}
	J = aF
	goto A
B:
	m.G0 = x + 16
	K = J
	goto c
j:
	L = c + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aT&1 != 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aU
E:
	n = N
	goto k
D:
	N = L
	goto E
l:
	m.StepsLeft = b - 1
	Fn4819(m, f, o, p, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aW = m.G1
	if aW == O {
		z = f
		A = n
		B = c
		C = O
		goto a
	}
	goto m
n:
	if s != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n+33))))
	if aY&32 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	y = aZ
	goto o
p:
	m.StepsLeft = b - 1
	Fn2269(m, y, 16875303, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		z = y
		A = n
		B = c
		C = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return c
}
func Fn4827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aj, ak, al, am, an, g, ao, ap, aq, ar, h, i, c, J, as int32
	var at, au, av, aw, ax, ay, d, az, K, L, aA, aB, N, r, s, aC int32
	var O, P, aD, aE, aF, aG, aH, t, aI, aJ, aK, u, e, v, aL, aM int32
	var aN, aO, aP, aQ, aR, w, aS, aT, j, aU, Q, R, aV, aW, k, aX int32
	var aY, x, aZ, a0, S, a1, T, a2, U, V, W, a3, a4, a5, a6, a7 int32
	var a8, y, a9, ba, bb, X, bc, z, bd, A, be, bf, Y, bg, Z, bh int32
	var bi, aa, l, bj, ab, bk, bl, bm, bn, bo, B, bp, bq, br, C, f int32
	var D, bs, bt, bu, bv, bw, bx, by, E, bz, bA, n, bB, ac, ad, bC int32
	var bD, F, bE, bF, G, bG, bH, ae, bI, bJ, af, ag, ah, bK, bL, bM int32
	var bN, bO, bP, H, bQ, bR, bS, bT, bU, ai, bV, bW, bX, o, p, bY int32
	var bZ, b0, b1, b2, b3, q, b4, b5, b6 int32
	_, _ = bH, bV
	I = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	h = l0
	i = l1
	c = l2
	J = I
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	d = I
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = h
	s = J
k:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(d == O) != 0 {
		goto l
	}
	z = r
m:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	Y = z
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	l = Y
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ao
	i = ar
	c = ap
	J = aq
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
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
	d = ay
	goto i
j:
	K = h + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aA = base.B2i32(L&32 == 0)
	if L&32 == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	N = aB
x:
	r = aA
	s = N
	goto k
w:
	N = K
	goto x
l:
	P = 0
	aD = m.G1
	if aD == 2 {
		goto y
	}
	u = c
	e = s
	v = P
z:
	aL = m.G1
	if aL == 2 {
		goto A
	}
	w = P
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	j = u
D:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(w == Q) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	k = j
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	x = v
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(w == 1) != 0 {
		goto K
	}
	T = k
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		o = r
		p = 0
		goto a
	}
	z = X
	goto m
y:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = aI
	e = aJ
	v = aK
	goto z
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = W
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	X = 0
	goto b
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto B
C:
	if e != 0 {
		k = u
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	j = aT
	goto D
E:
	R = 0
	m.StepsLeft = b - 1
	Fn2269(m, j, 16831490, R)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = j
		V = v
		W = R
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	aY = Fn8120(m, e)
	a = m.M
	b = m.StepsLeft
	x = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn5839(m, k, e, x)
	a = m.M
	b = m.StepsLeft
	S = 1
	a1 = m.G1
	if a1 == S {
		U = k
		V = x
		W = S
		goto c
	}
	T = a0
	goto L
M:
	X = T
	goto b
n:
	A = 1
	m.StepsLeft = b - 1
	be = Fn5839(m, c, 16914298, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == A {
		o = z
		p = A
		goto a
	}
	Y = be
	goto o
p:
	Z = i + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bh&32 != 0 {
		goto N
	}
	aa = Z
O:
	l = aa
	goto q
N:
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi
	goto O
r:
	ab = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	C = c
	f = l
	D = ab
Q:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	E = ab
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	n = C
U:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(E == ac) != 0 {
		goto V
	}
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	F = n
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	G = D
aa:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
ac:
	bJ = m.G1
	if bJ == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		o = l
		p = 2
		goto a
	}
	goto s
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = bp
	f = bq
	D = br
	goto Q
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	goto d
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	E = by
	goto S
T:
	if f != 0 {
		F = C
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	n = bA
	goto U
V:
	ad = 0
	m.StepsLeft = b - 1
	Fn2269(m, n, 16831490, ad)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		af = n
		ag = D
		ah = ad
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	bF = Fn8120(m, f)
	a = m.M
	b = m.StepsLeft
	G = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	bH = Fn5839(m, F, f, G)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bI = m.G1
	if bI == ae {
		af = F
		ag = G
		ah = ae
		goto e
	}
	goto ac
t:
	ai = 1
	m.StepsLeft = b - 1
	bV = Fn5839(m, c, 16974672, ai)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == ai {
		o = l
		p = 3
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 0
}
func Fn4866(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, k, I, J, K, c, e, p, L, N, O int32
	var P, Q, R, S, l, T, d, U, V, q, r, s, g, h, W, n int32
	var t, X, u, Y, Z, aa, v, ab, w, x, y, i, j, ac, z, ad int32
	var ae, A, B, C, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	l = f
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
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
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = I
	e = K
	p = J
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = S
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17995564 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, h, 17995564)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		A = g
		B = h
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab
w:
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x&255 != 127 {
		goto x
	}
	y = int32(uint32(x)>>7)&510 | 1
y:
	m.StepsLeft = b
	return y
v:
	w = v
	goto w
x:
	y = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16796363)
	a = m.M
	b = m.StepsLeft
	z = 1
	ad = m.G1
	if ad == z {
		A = i
		B = j
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4868(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, F, G, H, I, k, J, K, L, c, e, q, N, O, P int32
	var Q, R, S, T, l, U, d, V, W, r, s, t, g, h, X, n int32
	var u, Y, v, Z, aa, ab, w, ac, x, ad, y, o, z, i, j, ae int32
	var A, af, ag, B, C, D, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	i = g
	j = h
a:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = J
	e = L
	q = K
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = D
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	l = T
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
		i = e
		j = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	n = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17995564 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if u != 0 {
		n = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, h, 17995564)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = g
		C = h
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ad & 127
	o = 1
	if 126 <= uint32(y-o) {
		goto x
	}
	z = y<<(uint(o)%32) | o
y:
	m.StepsLeft = b
	return z
v:
	x = w
	goto w
x:
	z = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16796363)
	a = m.M
	b = m.StepsLeft
	A = 1
	af = m.G1
	if af == A {
		B = i
		C = j
		D = A
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4943(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, E, F, G, H, I, e, J, K, L, N, b, f, j, d, O int32
	var P, Q, R, S, T, U, g, V, v, W, X, k, Y, l, Z, aa int32
	var n, ab, w, x, y, z, ac, o, ad, p, ae, af, A, ag, q, ah int32
	var r, B, ai, aj, ak, C, al, am, D, an, ao, s, t, u, ap, aq int32
	var ar, as, at, au, h, av, aw, ax int32
	i = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	f = l1
	j = i
	d = i
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	g = i
g:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(g == v) != 0 {
		goto h
	}
	k = j
i:
	Y = m.G1
	if Y != 0 {
		goto j
	}
	l = base.B2i32(k == 0)
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	p = l
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	q = d
o:
	ah = m.G1
	if ah|q == 0 {
		goto a
	}
	r = p
	B = q
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	D = b
t:
	an = m.G1
	if an == 0 {
		goto u
	}
a:
	m.StepsLeft = c
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = J
	f = N
	j = K
	d = L
	goto e
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = c
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	g = U
	goto g
h:
	m.StepsLeft = c - 1
	W = Fn2768(m, b)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		s = j
		t = d
		u = 0
		goto b
	}
	k = W
	goto i
j:
	l = k
	goto k
l:
	if l == 0 {
		goto v
	}
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	aa = m.G0
	n = aa - 16
	m.G0 = n
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	if w != 0 {
		o = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if z == y {
		o = y
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z+12)))
	o = ac
c:
	ad = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	m.G0 = n + 16
	if base.B2i32(ad == o) == 0 {
		goto a
	}
	p = 0
	goto m
v:
	r = base.B2i32(b&3 != 0)
	B = d
	goto p
n:
	m.StepsLeft = c - 1
	af = Fn2829(m, b)
	a = m.M
	c = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		s = p
		t = d
		u = A
		goto b
	}
	q = af
	goto o
q:
	if b == 0 {
		goto a
	}
	if r != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj&1 != 0 {
		goto a
	}
	goto r
s:
	C = 0
	m.StepsLeft = c - 1
	al = Fn4935(m, b, 2968, C, C)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		s = r
		t = B
		u = 2
		goto b
	}
	D = al
	goto t
u:
	if D == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	goto a
}
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, R, S, T, U, V, e, W, X, Y, Z, aa, c, g, x, y int32
	var z, ab, ac, ad, ae, af, ag, ah, A, ai, n, B, aj, ak, al, C int32
	var D, E, F, o, h, p, q, r, am, s, an, G, H, ao, ap, t int32
	var i, aq, I, J, ar, as, at, au, av, j, aw, ax, ay, az, k, u int32
	var v, K, aA, aB, aC, aD, aE, aF, aG, L, aH, aI, w, aJ, N, aK int32
	var aL, O, aM, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV, P, aW, Q int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, a8 int32
	d = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	c = l0
	g = l1
	x = d
	y = d
	z = d
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	A = d
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	o = c
	h = x
	p = y
	q = z
	r = d
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	s = o
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	i = s
n:
	aq = m.G1
	I = 0
	if base.B2i32(aq == I)|base.B2i32(A == I) != 0 {
		goto o
	}
	Q = i
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
a:
	aY = m.G1
	if aY == 0 {
		goto r
	}
b:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = W
	g = aa
	x = X
	y = Y
	z = Z
	goto f
t:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return 0
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	A = ah
	goto h
i:
	n = c + 48
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+52)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+44))))
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(E+C))) = D
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn8128(m, c)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(B == 0)
	h = B
	p = ak
	q = al
	r = aj
	goto j
u:
	m.StepsLeft = b - 1
	Fn8128(m, F)
	a = m.M
	b = m.StepsLeft
	goto v
k:
	if o != 0 {
		goto b
	}
	s = base.B2i32(g == 0)
	goto l
m:
	if s != 0 {
		goto a
	}
	G = 0
	if r < G {
		t = G
		goto c
	}
	H = r & 16777215
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
	if ao <= H {
		t = 0
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[42])))
	t = ap
c:
	i = t
	goto n
o:
	J = 0
	ar = m.G1
	if ar == 2 {
		goto w
	}
	k = h
	u = p
	v = i
	K = J
x:
	aA = m.G1
	if aA == 2 {
		goto y
	}
	L = J
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	w = K
B:
	aJ = m.G1
	N = 0
	if base.B2i32(aJ == N)|base.B2i32(L == N) != 0 {
		goto C
	}
	O = k
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G1
	if aW == 1 {
		goto t
	}
	Q = P
	goto p
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aw
	u = ax
	v = ay
	K = az
	goto x
F:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	P = 0
	goto d
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	L = aG
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	w = aI
	goto B
C:
	m.StepsLeft = b - 1
	aK = Fn5801(m, w, k, u, v)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto F
	}
	O = aK
	goto D
E:
	P = O
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	goto a
r:
	m.StepsLeft = b - 1
	Fn8128(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	m.StepsLeft = b
	return q & 1
}
func Fn5028(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, g, ae, af, ag, ah, c, y, z, A, ai int32
	var aj, ak, al, am, an, ao, B, ap, aq, h, C, l, ar, D, E, F int32
	var n, as, G, o, p, d, at, H, I, au, av, aw, ax, ay, i, az int32
	var aA, aB, aC, q, r, s, J, aD, aE, aF, aG, aH, aI, aJ, K, aK int32
	var aL, e, t, u, aM, L, v, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var j, aW, aX, aY, aZ, a0, N, O, P, Q, R, S, a1, w, T, x int32
	var a2, U, V, W, X, a3, a4, Y, a5, a6, a7, a8, a9, ba, bb, bc int32
	var k, bd, be, bf int32
	_ = aN
	f = 0
	Z = m.G1
	if Z == 2 {
		goto b
	}
	c = l0
	y = f
	z = f
	A = f
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	B = f
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	o = y
	p = z
	d = A
g:
	at = m.G1
	H = 0
	if base.B2i32(at == H)|base.B2i32(B == H) != 0 {
		goto h
	}
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ae
	y = ah
	z = af
	A = ag
	goto c
k:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = b
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	B = ao
	goto e
f:
	aq = m.G0
	h = aq - 16
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if C != 0 {
		goto l
	}
	E = 312
m:
	F = c + 36
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 5 <= uint32(n) {
		goto n
	}
	G = 0
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E + (int32(int64(G)+int64(int32(12)<<(uint(n)%32))) + 24)
	o = F
	p = h + 12
	d = h
	goto g
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 5 <= uint32(l) {
		goto p
	}
	D = 0
q:
	E = int32(int64(D)+int64(int32(12)<<(uint(l)%32))) + 336
	goto m
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[43])))
	D = ar << 2
	goto q
n:
	as = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[43])))
	G = as << 2
	goto o
h:
	I = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	q = o
	r = 3004
	s = p
	J = I
s:
	aD = m.G1
	if aD == 2 {
		goto t
	}
	K = I
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	t = r
	u = J
w:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(K == L) != 0 {
		goto x
	}
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aZ = m.G1
	if aZ == 1 {
		goto k
	}
	goto i
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = az
	r = aA
	s = aB
	J = aC
	goto s
A:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	goto a
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	K = aJ
	goto u
v:
	aL = m.G0
	e = aL - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	t = e + 8
	u = e
	goto w
x:
	v = 0
	m.StepsLeft = b - 1
	aN = Fn5753(m, q, 3410, v, t, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto A
	}
	goto y
z:
	m.G0 = u + 16
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if N == 0 {
		goto B
	}
	O = 0
	P = N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = O + 28
	R = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if R != 0 {
		O = Q
		P = R
		goto C
	}
	S = Q
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = S + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(c+288)))
	if T != 0 {
		goto E
	}
	W = w
F:
	X = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if X != 0 {
		goto G
	}
	Y = W
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+136)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+148)))
	m.G0 = d + 16
	m.StepsLeft = b
	return Y + (a6+a5)<<2
B:
	S = 0
	goto D
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 5 <= uint32(x) {
		goto I
	}
	U = 0
J:
	V = int32(int64(U)+int64(int32(12)<<(uint(x)%32))) + 24 + w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	W = V
	goto F
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[43])))
	U = a2 << 2
	goto J
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = a3<<3 + 16 + a4
	goto H
}
func Fn5136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, k, ad, ae, af, ag, e, d, J, K, ah int32
	var ai, aj, ak, al, am, an, l, ao, ap, L, N, O, f, g, aq, ar int32
	var P, Q, as, at, R, n, au, o, av, aw, ax, t, ay, az, aA, aB int32
	var aC, u, aD, aE, aF, v, S, w, aG, aH, aI, aJ, aK, aL, aM, p int32
	var aN, aO, h, q, x, aP, T, U, aQ, aR, i, aS, r, aT, y, z int32
	var aU, V, aV, aW, c, aX, aY, aZ, a0, a1, A, a2, B, C, D, a3 int32
	var a4, a5, a6, a7, a8, E, a9, ba, bb, W, X, bc, F, bd, be, bf int32
	var bg, G, H, I, bh, bi, bj, bk, bl, bm, s, bn, bo, bp int32
	_ = be
	j = 0
	Y = m.G1
	if Y == 2 {
		goto g
	}
	e = l0
	d = l1
	J = j
	K = j
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	l = j
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	O = j
	f = J
	g = K
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
n:
	ar = m.G1
	P = 0
	if base.B2i32(ar == P)|base.B2i32(l == P) != 0 {
		goto o
	}
	R = f
p:
	n = R
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	o = n
s:
	av = m.G1
	if av == 0 {
		goto t
	}
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	F = e
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
c:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = ad
	d = ae
	J = af
	K = ag
	goto h
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = I
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	m.StepsLeft = b
	return 0
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	l = an
	goto j
k:
	ap = m.G0
	L = ap - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.B2i32(N&1 == 0)
	f = N
	g = L
	goto l
m:
	if O == 0 {
		n = f - 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	goto n
o:
	Q = 1
	m.StepsLeft = b - 1
	as = Fn6899(m, f, 45, Q, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == Q {
		G = e
		H = f
		I = 0
		goto a
	}
	R = as
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = base.B2i32(n != 1)
	goto s
t:
	if o != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	goto u
v:
	t = 0
	ay = m.G1
	if ay == 2 {
		goto z
	}
	v = e
	S = t
	w = t
A:
	aG = m.G1
	if aG == 2 {
		goto B
	}
	p = t
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	q = v
	x = S
E:
	aP = m.G1
	T = 0
	if base.B2i32(aP == T)|base.B2i32(p == T) != 0 {
		goto F
	}
	i = q
G:
	aS = m.G1
	if aS != 0 {
		goto H
	}
	r = base.B2i32(i&1 == 0)
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	z = i
K:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
M:
	aW = m.G1
	if aW == 0 {
		goto N
	}
	c = z
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
Q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	A = c
d:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bc = m.G1
	if bc == X {
		G = e
		H = o
		I = X
		goto a
	}
	F = W
	goto w
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = aD
	S = aF
	w = aE
	goto A
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	W = 0
	goto e
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = aM
	goto C
D:
	aO = m.G0
	h = aO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	q = h + 8 | 1
	x = h
	goto E
F:
	U = 1
	m.StepsLeft = b - 1
	aQ = Fn5787(m, 18618320, q, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		B = q
		C = w
		D = 0
		goto b
	}
	i = aQ
	goto G
H:
	r = w
	goto I
J:
	if r != 0 {
		c = i
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(i&-2)))
	if y&255 == 14 {
		A = y
		goto d
	}
	z = y
	goto K
L:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	aV = m.G1
	if aV == V {
		B = z
		C = r
		D = V
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 == 20 {
		A = c
		goto d
	}
f:
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		B = c
		C = r
		D = 2
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = x + 16
	W = A
	goto e
x:
	m.StepsLeft = b - 1
	be = Fn7050(m, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = F
		H = o
		I = 2
		goto a
	}
	goto c
y:
	m.G0 = g + 16
	m.StepsLeft = b
	return 0
}
func Fn5238(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, W, X, Y, Z, aa, q, ab, ac, ad, b, z, A, ae, af, ag int32
	var ah, ai, aj, ak, r, al, B, d, e, am, an, ao, s, ap, aq, ar int32
	var as, at, C, D, E, au, F, g, h, i, av, G, aw, ax, ay, az int32
	var aA, t, aB, aC, aD, j, u, k, aE, aF, aG, aH, aI, aJ, aK, v int32
	var aL, H, aM, aN, l, aO, I, aP, aQ, J, K, aR, aS, aT, aU, aV int32
	var aW, w, aX, aY, aZ, L, a0, N, n, f, o, a1, O, P, Q, a2 int32
	var a3, x, a4, R, a5, a6, S, T, U, V, a7, a8, a9, ba, bb, bc int32
	var y, bd, be, bf int32
	p = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	b = l0
	z = p
	A = p
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = p
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	d = z
	e = A
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	g = b
	h = d
	i = e
l:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(r == G) != 0 {
		goto m
	}
	N = h
n:
	n = g
	f = N
	o = i
a:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	O = n
	P = f
	Q = o
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	x = O
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = ab
	z = ad
	A = ac
	goto f
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = c
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = ak
	goto h
i:
	B = 2
	d = B
	e = base.B2i32(b == B)
	goto j
k:
	if e != 0 {
		n = b
		f = d
		o = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if an == 0 {
		O = b
		P = d
		Q = e
		goto p
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ao&32 == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+44)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		n = b
		f = d
		o = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+48)))
	C = at
w:
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(b+D)))
	au = *(*int32)(unsafe.Add(a, uint32(E+D)))
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	g = E
	h = F
	i = au - F
	goto l
v:
	s = b + 36
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap == -1 {
		n = b
		f = d
		o = s
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	C = aq<<2 + s
	goto w
m:
	aw = m.G1
	if aw == 2 {
		goto x
	}
	j = g
	u = h
	k = i
y:
	aE = m.G1
	if aE == 2 {
		goto z
	}
	v = 0
A:
	aL = m.G1
	H = 0
	if base.B2i32(aL == H)|base.B2i32(v == H) != 0 {
		goto B
	}
	l = k
C:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(v == 1) != 0 {
		goto D
	}
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		S = g
		T = h
		U = i
		V = 0
		goto b
	}
	N = L
	goto n
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = aB
	u = aC
	k = aD
	goto y
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	L = 0
	goto c
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto A
B:
	m.StepsLeft = c - 1
	aM = Fn5896(m, j, u, k)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		J = k
		K = 0
		goto d
	}
	l = aM
	goto C
D:
	m.StepsLeft = c - 1
	Fn5882(m, l, j)
	a = m.M
	c = m.StepsLeft
	I = 1
	aP = m.G1
	if aP == I {
		J = l
		K = I
		goto d
	}
	goto E
F:
	L = l
	goto c
o:
	m.StepsLeft = c
	return f
q:
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	x = a3
	goto r
s:
	m.StepsLeft = c - 1
	Fn2269(m, x, 16886353, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	a5 = m.G1
	if a5 == R {
		S = x
		T = P
		U = Q
		V = R
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5255(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bc, bd, be, bf, bg, au, bh, bi, k, av, bj, bk, bl, bm, bn int32
	var bo, bp, l, bq, br, i, bs, e, bt, bu, bv, bw, aw, bx, by, L int32
	var bz, ax, bA, N, bB, bC, ay, j, bD, bE, az, bF, bG, aA, aB, O int32
	var bH, bI, t, c, aC, bJ, bK, bL, aD, aE, u, bM, bN, bO, bP, bQ int32
	var v, bR, bS, bT, bU, P, aF, aG, aH, bV, bW, bX, bY, bZ, b0, b1 int32
	var aI, b2, b3, Q, n, b4, f, b5, b6, b7, b8, b9, ca, aJ, cb, cc int32
	var R, cd, aK, ce, S, cf, w, T, U, V, cg, aL, aM, ch, ci, cj int32
	var ck, cl, cm, cn, co, x, cp, cq, cr, cs, ct, cu, W, X, cv, cw int32
	var o, cx, aN, cy, y, cz, cA, cB, cC, cD, p, cE, cF, cG, cH, cI int32
	var d, g, Y, Z, aa, cJ, cK, cL, cM, cN, cO, cP, z, cQ, aO, cR int32
	var cS, ab, cT, A, cU, cV, aP, ac, cW, ad, aQ, aR, B, C, ae, D int32
	var aS, aT, cX, cY, aU, cZ, aV, af, c0, c1, c2, ag, E, c3, c4, c5 int32
	var aW, ah, c6, ai, aj, ak, al, am, an, c7, c8, c9, da, db, dc, q int32
	var dd, de, df, aX, dg, r, dh, aY, aZ, a0, ao, di, ap, dj, dk, dl int32
	var dm, dn, aq, do, dp, dq, s, a1, a2, dr, ds, dt, du, dv, dw, dx int32
	var a3, dy, a4, dz, F, G, dA, a5, ar, dB, dC, h, dD, as, a6, dE int32
	var a7, a8, dF, dG, dH, dI, dJ, dK, at, dL, dM, dN, a9, dO, ba, dP int32
	var H, I, J, dQ, dR, dS, dT, dU, dV, bb, dW, dX, dY int32
	K = 0
	bc = m.G1
	if bc == 2 {
		goto m
	}
	k = l0
	av = K
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	l = K
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	c = av
	aC = K
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
t:
	bL = m.G1
	aD = 0
	if base.B2i32(bL == aD)|base.B2i32(l == aD) != 0 {
		goto u
	}
v:
	ct = m.G1
	if ct == 0 {
		goto w
	}
x:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	o = k
z:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)&base.B2i32(o < aN) != 0 {
		goto A
	}
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	r = c
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	ao = o
E:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	ba = ao
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k = bh
	av = bi
	goto n
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = J
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = I
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto p
q:
	br = m.G0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(br-16)+12)) = i
	bs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e = bs
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt != 0 {
		goto J
	}
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw&2147418113 == 1717960705 {
		goto L
	}
	aw = e + 28
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	by = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(aw) < uint32(bx+by<<2) {
		e = aw
		goto I
	}
b:
	aA = i + 68
M:
	aB = 2
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O == 0 {
		t = aB
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if bH&126976 != 8192 {
		t = aB
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O+8)))
	t = bI
f:
	c = t
	aC = base.B2i32(t == 0)
	goto r
g:
	aA = j - 8
	goto M
c:
	bD = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if bD == j {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	az = 5
	if bE&az != az {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	if bG&1 == 0 {
		goto g
	}
	goto b
L:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if ay == 0 {
		goto b
	}
	j = ay
	goto c
N:
	L = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bz&2 != 0 {
		j = L
		goto c
	}
	ax = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	N = bA & -4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bB&2 == 0 {
		ax = N
		goto O
	}
	j = N
	goto c
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bu != 0 {
		goto N
	}
	goto K
s:
	if aC != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 == 5 {
		goto x
	}
h:
	goto t
u:
	aE = 2
	u = 0
	bM = m.G1
	if bM == aE {
		goto P
	}
	P = aE
	aF = u
	aG = u
	aH = u
Q:
	bV = m.G1
	if bV == 2 {
		goto R
	}
	aI = u
S:
	b2 = m.G1
	if b2 == 0 {
		goto T
	}
	T = aF
	U = aG
	V = aH
U:
	cg = m.G1
	aL = 0
	if base.B2i32(cg == aL)|base.B2i32(aI == aL) != 0 {
		goto V
	}
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
i:
	cs = m.G1
	if cs == 1 {
		H = k
		I = c
		J = 0
		goto a
	}
	goto v
P:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bR
	aF = bS
	aG = bU
	aH = bT
	goto Q
Y:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto i
R:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aI = b1
	goto S
T:
	b3 = m.G0
	Q = b3 - 16
	m.G0 = Q
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	b4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	f = b4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b5 != 0 {
		goto aa
	}
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8&2147418113 == 1717960705 {
		goto ac
	}
	aJ = f + 28
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(aJ) < uint32(cb+cc<<2) {
		f = aJ
		goto Z
	}
	w = 0
d:
	T = w
	U = n
	V = Q
	goto U
ad:
	R = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cd&2 != 0 {
		w = R
		goto d
	}
	aK = R
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	S = ce & -4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cf&2 == 0 {
		aK = S
		goto ae
	}
	w = S
	goto d
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b6 != 0 {
		goto ad
	}
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	w = ca
	goto d
V:
	aM = 1
	m.StepsLeft = b - 1
	Fn6927(m, U, T, aM, P)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aM {
		goto Y
	}
	goto W
X:
	m.G0 = V + 16
	goto i
w:
	m.StepsLeft = b
	return 2
y:
	W = 0
	X = 1
	m.StepsLeft = b - 1
	cv = Fn5231(m, k, c, W, W, X, W)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == X {
		H = k
		I = c
		J = X
		goto a
	}
	o = cv
	goto z
A:
	m.StepsLeft = b
	return 2
B:
	y = 0
	cz = m.G1
	if cz == 2 {
		goto af
	}
	d = c
	g = o
	Y = y
	Z = y
	aa = y
ag:
	cJ = m.G1
	if cJ == 2 {
		goto ah
	}
	z = y
ai:
	cQ = m.G1
	aO = 0
	if base.B2i32(cQ == aO)|base.B2i32(z == aO) != 0 {
		goto aj
	}
	ab = Y
ak:
	cT = m.G1
	if cT != 0 {
		goto al
	}
	A = base.B2i32(g < 0)
am:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto an
	}
	if A != 0 {
		ah = g
		goto j
	}
	if ab != 0 {
		ah = g
		goto j
	}
	aP = d + 16
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac&8192 != 0 {
		goto ao
	}
	ad = aP
ap:
	aQ = 127
	aR = int32(uint32(ac)>>22) & aQ
	B = aR
	C = ad
	ae = ac
	D = g + ad
	aS = base.B2i32(aR != aQ)
aq:
	if aS != 0 {
		goto ar
	}
	aT = 1
as:
	if aT != 0 {
		goto at
	}
	af = B
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	ag = d
	E = af
aw:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(z == 2) != 0 {
		goto ax
	}
	aW = E
ay:
	ah = aW
j:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dg = m.G1
	if dg == 1 {
		H = o
		I = c
		J = 2
		goto a
	}
	r = aX
	goto C
af:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = cE
	g = cI
	Y = cF
	Z = cG
	aa = cH
	goto ag
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = an
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	aX = 0
	goto k
ah:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	z = cP
	goto ai
aj:
	m.StepsLeft = b - 1
	cR = Fn5876(m, d)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ai = d
		aj = g
		ak = Y
		al = Z
		am = aa
		an = 0
		goto e
	}
	ab = cR
	goto ak
al:
	A = Z
	goto am
an:
	B = g
	C = ab
	ae = A
	D = aa
	aS = A
	goto aq
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	ad = cW
	goto ap
ar:
	aT = cU
	goto as
at:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(z == 1) != 0 {
		goto aA
	}
	aV = B
aB:
	af = aV
	goto au
aA:
	m.StepsLeft = b - 1
	cY = Fn1843(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cZ = m.G1
	if cZ == aU {
		ai = d
		aj = B
		ak = C
		al = ae
		am = D
		an = aU
		goto e
	}
	aV = cY
	goto aB
av:
	m.StepsLeft = b - 1
	c1 = Fn1850(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = c2 & 3145728
	E = c1
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn5874(m, C, D, E, ag)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ai = ag
		aj = E
		ak = C
		al = ae
		am = D
		an = 2
		goto e
	}
	aW = c4
	goto ay
az:
	aX = ah
	goto k
D:
	aY = 0
	aZ = base.B2i32(r+1073741824 < aY)
	if aZ != aY {
		ao = aZ
		goto E
	}
	a0 = 1
	m.StepsLeft = b
	return r<<(uint(a0)%32) | a0
F:
	ap = 0
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	s = r
	a1 = ap
	a2 = ap
aD:
	dr = m.G1
	if dr == 2 {
		goto aE
	}
	a3 = ap
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	F = a1
	G = a2
aH:
	dA = m.G1
	a5 = 0
	if base.B2i32(dA == a5)|base.B2i32(a3 == a5) != 0 {
		goto aI
	}
	h = F
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		H = ao
		I = r
		J = 3
		goto a
	}
	ba = a9
	goto G
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	s = do
	a1 = dp
	a2 = dq
	goto aD
aL:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	a9 = 0
	goto l
aE:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a3 = dx
	goto aF
aG:
	a4 = s >> 31
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	F = dz
	G = a4 ^ s - a4
	goto aH
aI:
	ar = 1
	m.StepsLeft = b - 1
	dB = Fn1529(m, F, ar, ar)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == ar {
		goto aL
	}
	h = dB
	goto aJ
aK:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as&16384 != 0 {
		goto aM
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = G
	a7 = as
	a8 = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
	if s < 0 {
		goto aO
	}
aP:
	a9 = h
	goto l
aM:
	a6 = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	a7 = a6
	a8 = G
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 & -8193
	goto aP
H:
	m.StepsLeft = b
	return ba
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, R, f, i, c int32
	var u, v, w, S, T, U, V, W, X, Y, p, Z, aa, ab, ac, j int32
	var g, k, ad, ae, af, l, n, ag, x, ah, ai, q, aj, o, r, y int32
	var ak, z, s, t, al, am, A, an, B, ao, C, D, E, F, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	f = l0
	i = l1
	c = l2
	u = h
	v = h
	w = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	p = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	j = u
	g = v
	k = w
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	l = c
	n = j
i:
	ag = m.G1
	x = 0
	if base.B2i32(ag == x)|base.B2i32(p == x) != 0 {
		goto j
	}
	q = f
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	o = q
	r = l
	y = n
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	s = r
	t = y
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	B = o
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = L
	i = R
	c = N
	u = O
	v = P
	w = Q
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	p = Y
	goto e
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j = base.B2i32(ac&32 == 0)
	g = aa
	k = ab
	goto g
h:
	if j != 0 {
		o = f
		r = c
		y = j
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(c+48)))
	l = af
	n = ae
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn5261(m, f, i, k, g, n, l)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		C = f
		D = l
		E = n
		F = 0
		goto a
	}
	q = ah
	goto k
l:
	m.StepsLeft = b
	return q
n:
	z = r + 36
	s = z
	t = z + g<<2
	goto o
p:
	m.StepsLeft = b - 1
	am = Fn5261(m, o, i, k, g, s, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	an = m.G1
	if an == A {
		C = o
		D = s
		E = t
		F = A
		goto a
	}
	B = am
	goto q
r:
	m.StepsLeft = b
	return B
}
func Fn5269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ak, al, am, an, ao, t, ap, aq, ar, G, H, I, as, at, au int32
	var av, aw, ax, ay, u, az, aA, e, aB, d, aC, aD, aE, aF, J, aG int32
	var aH, v, aI, K, aJ, w, aK, aL, L, f, aM, aN, N, aO, aP, O int32
	var P, x, aQ, aR, j, Q, c, g, h, aS, aT, aU, y, aV, aW, aX int32
	var aY, aZ, R, S, T, a0, U, k, l, n, a1, V, a2, a3, a4, a5 int32
	var a6, z, a7, a8, a9, o, A, p, ba, bb, bc, bd, be, bf, bg, B int32
	var bh, W, bi, bj, q, bk, X, bl, bm, Y, Z, bn, bo, bp, bq, br int32
	var bs, C, bt, bu, bv, aa, bw, ab, r, i, s, bx, ac, ad, ae, by int32
	var bz, D, bA, af, bB, bC, ag, ah, ai, aj, bD, bE, bF, bG, bH, bI int32
	var E, bJ, bK, bL int32
	F = 0
	ak = m.G1
	if ak == 2 {
		goto i
	}
	G = l0
	H = l1
	I = F
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	u = F
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	c = G
	g = H
	h = I
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	k = c
	l = g
	n = h
p:
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)|base.B2i32(u == V) != 0 {
		goto q
	}
	ab = l
r:
	r = k
	i = ab
	s = n
a:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	ac = r
	ad = i
	ae = s
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	D = ac
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = ap
	H = ar
	I = aq
	goto j
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ai
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	m.StepsLeft = b
	return 0
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = ay
	goto l
m:
	aA = m.G0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aA-16)+12)) = e
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	d = aB
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC != 0 {
		goto A
	}
B:
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF&2147418113 == 1717960705 {
		goto C
	}
	J = d + 28
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(J) < uint32(aG+aH<<2) {
		d = J
		goto z
	}
b:
	O = e + 68
D:
	P = 2
	x = *(*int32)(unsafe.Add(a, uint32(O)))
	if x == 0 {
		j = P
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if aQ&126976 != 8192 {
		j = P
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x+12)))
	j = aR
e:
	Q = 2
	c = j
	g = Q
	h = base.B2i32(j == Q)
	goto n
f:
	O = f - 8
	goto D
c:
	aM = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if aM == f {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	N = 5
	if aN&N != N {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if aP&1 == 0 {
		goto f
	}
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if L == 0 {
		goto b
	}
	f = L
	goto c
E:
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aI&2 != 0 {
		f = v
		goto c
	}
	K = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K-4)))
	w = aJ & -4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aK&2 == 0 {
		K = w
		goto F
	}
	f = w
	goto c
A:
	aD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aD != 0 {
		goto E
	}
	goto B
o:
	if h != 0 {
		r = c
		i = g
		s = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aT == 0 {
		ac = c
		ad = g
		ae = h
		goto t
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aU&32 == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == -1 {
		r = c
		i = g
		s = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	R = aZ
H:
	S = 12
	T = *(*int32)(unsafe.Add(a, uint32(c+S)))
	a0 = *(*int32)(unsafe.Add(a, uint32(T+S)))
	U = *(*int32)(unsafe.Add(a, uint32(R)))
	k = T
	l = U
	n = a0 - U
	goto p
G:
	y = c + 36
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if aV == -1 {
		r = c
		i = g
		s = y
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	R = y + aW<<2
	goto H
q:
	a2 = m.G1
	if a2 == 2 {
		goto I
	}
	o = k
	A = l
	p = n
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	B = 0
L:
	bh = m.G1
	W = 0
	if base.B2i32(bh == W)|base.B2i32(B == W) != 0 {
		goto M
	}
	q = p
N:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bw = m.G1
	if bw == 1 {
		ag = k
		ah = l
		ai = n
		aj = 0
		goto d
	}
	ab = aa
	goto r
I:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = a7
	A = a8
	p = a9
	goto J
h:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	aa = 0
	goto g
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	B = bg
	goto L
M:
	m.StepsLeft = b - 1
	bi = Fn5896(m, o, A, p)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		Y = p
		Z = 0
		goto h
	}
	q = bi
	goto N
O:
	m.StepsLeft = b - 1
	Fn5882(m, q, o)
	a = m.M
	b = m.StepsLeft
	X = 1
	bl = m.G1
	if bl == X {
		Y = q
		Z = X
		goto h
	}
	goto P
Q:
	aa = q
	goto g
s:
	m.StepsLeft = b
	return i
u:
	bz = *(*int32)(unsafe.Add(a, _consts[17]))
	D = bz
	goto v
w:
	m.StepsLeft = b - 1
	Fn2269(m, D, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bB = m.G1
	if bB == af {
		ag = D
		ah = ad
		ai = ae
		aj = af
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, az, aA, aB, aC, aD, u, aE, aF, aG, j, c, R, aH, aI, aJ int32
	var aK, aL, aM, aN, k, aO, l, aP, aQ, S, aR, n, T, g, aS, v int32
	var aT, aU, U, o, aV, w, V, aW, aX, x, W, aY, aZ, y, X, a0 int32
	var a1, Y, p, a2, z, A, B, C, a3, Z, aa, a4, a5, a6, a7, a8 int32
	var a9, ba, d, bb, bc, bd, be, bf, bg, bh, ab, bi, ac, bj, bk, bl int32
	var ad, bm, bn, ae, af, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx int32
	var by, ah, bz, ai, f, h, bA, bB, aj, ak, bC, al, q, bD, bE, bF int32
	var bG, bH, r, bI, bJ, bK, bL, D, am, an, ao, bM, bN, bO, bP, bQ int32
	var bR, bS, ap, bT, bU, E, i, bV, e, bW, bX, bY, bZ, b0, b1, aq int32
	var b2, b3, F, b4, ar, b5, G, b6, s, H, I, J, b7, as, at, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, t, cg, ch, ci, au, cj, ck, cl, K int32
	var av, cm, cn, aw, co, ax, ay, L, N, O, cp, cq, cr, cs, ct, cu int32
	var P, cv, cw, cx int32
	Q = 0
	az = m.G1
	if az == 2 {
		goto m
	}
	j = l0
	c = l1
	R = Q
n:
	aH = m.G1
	if aH == 2 {
		goto o
	}
	k = Q
p:
	aO = m.G1
	if aO != 0 {
		goto q
	}
	l = base.B2i32(c&255 == 14)
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	C = l
t:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(k == Z) != 0 {
		goto u
	}
	ai = c
v:
	f = ai
	h = C
d:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto w
	}
	aj = base.B2i32(f != 2)
x:
	if aj != 0 {
		goto y
	}
	ak = 1
z:
	if ak != 0 {
		goto A
	}
B:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aw = j
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = aE
	c = aG
	R = aF
	goto n
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	m.StepsLeft = b
	return 0
o:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto p
q:
	l = R
	goto r
s:
	if l != 0 {
		T = l
		goto e
	}
	aQ = base.B2i32(c == 0)
	if c == 0 {
		B = aQ
		goto f
	}
	S = c & 3
	if S != 0 {
		B = S
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aR&31 - 5
	switch n {
	case 0:
		f = c
		h = n
		goto d
	default:
		B = n
	case 15:
		T = n
		goto e
	}
f:
	C = B
	goto t
e:
	g = 0
	aS = m.G0
	v = aS - 16
	if c == g {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 20 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = aU
g:
	f = A
	h = T
	goto d
b:
	if 44799 < uint32(c) {
		goto F
	}
	U = 8
G:
	o = int32(uint32(c) >> (uint(U) % 32))
	if o == 0 {
		z = g
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV) <= uint32(o) {
		z = g
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	V = w + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aW&1 == 0 {
		goto H
	}
	x = V
I:
	W = int32(uint32(o) >> 9)
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aY) <= uint32(W) {
		p = g
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aZ+W<<2)))
	if y == 0 {
		p = g
		goto i
	}
	X = y + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if a0&1 != 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a1
K:
	p = Y + o&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	if p == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = a2
h:
	A = z
	goto g
F:
	U = 12
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	x = aX
	goto I
J:
	Y = X
	goto K
L:
	A = 0
	goto g
u:
	aa = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	d = c
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	ab = aa
P:
	bi = m.G1
	if bi != 0 {
		goto Q
	}
	ac = base.B2i32(d == 0)
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
T:
	bl = m.G1
	ad = 0
	if base.B2i32(bl == ad)|base.B2i32(ab == ad) != 0 {
		goto U
	}
	ae = d
V:
	af = ae
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = m.G1
	if bz == 1 {
		L = c
		N = C
		O = 0
		goto a
	}
	ai = ah
	goto v
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	d = ba
	goto N
Y:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = d
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	ah = 0
	goto j
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ab = bh
	goto P
Q:
	ac = aa
	goto R
S:
	if ac != 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk&31 == 5 {
		af = d
		goto W
	}
k:
	goto T
U:
	m.StepsLeft = b - 1
	bm = Fn4370(m, d, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Y
	}
	ae = bm
	goto V
X:
	ah = af
	goto j
w:
	aj = h
	goto x
y:
	ak = bA
	goto z
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
aa:
	ck = m.G1
	if ck == 0 {
		goto ab
	}
	goto B
Z:
	al = 2
	q = 0
	bD = m.G1
	if bD == al {
		goto ac
	}
	D = al
	am = q
	an = q
	ao = q
ad:
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	ap = q
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	H = am
	I = an
	J = ao
ah:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(ap == as) != 0 {
		goto ai
	}
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
l:
	au = 1
	cj = m.G1
	if cj == au {
		L = f
		N = h
		O = au
		goto a
	}
	goto aa
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bI
	am = bJ
	an = bL
	ao = bK
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	goto l
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ap = bS
	goto af
ag:
	bU = m.G0
	E = bU - 16
	m.G0 = E
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	bV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e = bV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW != 0 {
		goto an
	}
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ&2147418113 == 1717960705 {
		goto ap
	}
	aq = e + 28
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(aq) < uint32(b2+b3<<2) {
		e = aq
		goto am
	}
	s = 0
c:
	H = s
	I = i
	J = E
	goto ah
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&2 != 0 {
		s = F
		goto c
	}
	ar = F
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	G = b5 & -4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b6&2 == 0 {
		ar = G
		goto ar
	}
	s = G
	goto c
an:
	bX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bX != 0 {
		goto aq
	}
	goto ao
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	s = b1
	goto c
ai:
	at = 1
	m.StepsLeft = b - 1
	Fn6927(m, I, H, at, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == at {
		goto al
	}
	goto aj
ak:
	m.G0 = J + 16
	goto l
ab:
	m.StepsLeft = b
	return 0
C:
	K = 0
	av = 1
	m.StepsLeft = b - 1
	cm = Fn5231(m, j, f, K, K, av, K)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == av {
		L = f
		N = h
		O = 2
		goto a
	}
	aw = cm
	goto D
E:
	ax = 0
	if ax <= aw {
		goto as
	}
	ay = ax
at:
	m.StepsLeft = b
	return ay
as:
	ay = 6
	goto at
}
func Fn5512(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, U, V, W, X, p, Y, Z, aa, c, f, D, ab, ac, ad int32
	var ae, af, ag, ah, k, ai, d, aj, ak, E, F, g, h, G, al, q int32
	var H, am, I, an, ao, ap, J, aq, K, ar, l, as, r, at, au, av int32
	var aw, ax, s, ay, az, aA, t, u, v, aB, aC, aD, aE, aF, aG, aH int32
	var w, aI, L, N, aJ, aK, e, aL, aM, aN, O, aO, P, aP, Q, R int32
	var aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, S, aZ, a0, i, n, o int32
	var a1, a2, a3, y, z, A, B, a4, a5, a6, a7, a8, a9, C, ba, bb int32
	var bc int32
	j = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	f = j
	D = j
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	k = j
h:
	ai = m.G1
	if ai != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	g = f
	h = d
	G = j
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(k == I) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	l = c
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	i = l
	n = g
	o = h
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = Y
	f = aa
	D = Z
	goto f
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	m.StepsLeft = b
	return
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
	goto h
i:
	d = D
	goto j
k:
	if d != 0 {
		i = c
		n = f
		o = d
		goto a
	}
	if c&3 != 0 {
		i = c
		n = f
		o = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		i = c
		n = f
		o = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	g = E
	h = F
	G = F
	goto l
m:
	q = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18001660 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, h, 18001660)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		y = c
		z = g
		A = h
		B = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = c + 20
	if g&1 != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aq
C:
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	l = ar
	goto t
B:
	K = J
	goto C
u:
	r = 0
	at = m.G1
	if at == 2 {
		goto D
	}
	t = l
	u = r
	v = r
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	w = r
G:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(w == L) != 0 {
		goto H
	}
	e = u
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
K:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(w == 1) != 0 {
		goto L
	}
	P = v
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
c:
	S = 1
	aZ = m.G1
	if aZ == S {
		y = l
		z = g
		A = h
		B = S
		goto b
	}
	goto v
D:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ay
	u = aA
	v = az
	goto E
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = R
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto G
H:
	N = 1
	m.StepsLeft = b - 1
	aJ = Fn2751(m, N, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == N {
		Q = u
		R = 0
		goto d
	}
	e = aJ
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	goto K
L:
	m.StepsLeft = b - 1
	aN = Fn2751(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	O = 1
	aO = m.G1
	if aO == O {
		Q = e
		R = O
		goto d
	}
	P = aN
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t+264))) = e
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn2296(m, i, 16817945)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		y = i
		z = n
		A = o
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR, F, v, W, X int32
	var Y, aS, aT, aU, aV, aW, aX, aY, G, aZ, w, Z, a0, a1, aa, ab int32
	var a2, ac, a3, h, ad, x, H, n, ae, a4, f, c, af, a5, ag, o int32
	var ah, ai, p, a6, aj, q, ak, al, r, a7, I, s, am, an, t, a8 int32
	var ao, ap, d, e, g, a9, y, J, ba, aq, ar, as, at, K, L, z int32
	var i, j, A, au, bb, av, aw, N, O, B, P, Q, bc, ax, bd, be int32
	var bf, bg, bh, R, bi, bj, bk, C, S, D, bl, bm, bn, bo, bp, bq int32
	var br, T, bs, ay, bt, bu, E, bv, az, bw, bx, aA, aB, by, bz, bA int32
	var bB, bC, bD, U, bE, bF, bG, aC, bH, V, bI, bJ, aD, bK, aE, aF int32
	var bL, aG, aH, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU int32
	k = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	F = l0
	v = l1
	W = l2
	X = k
	Y = k
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	G = k
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	h = v
	ad = W
	x = k
	H = X
	n = Y
	ae = k
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	B = h
	P = ad
	Q = n
p:
	bc = m.G1
	ax = 0
	if base.B2i32(bc == ax)|base.B2i32(G == ax) != 0 {
		goto q
	}
	V = B
r:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(G == 1) != 0 {
		goto s
	}
	aE = P
t:
	aF = aE
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	F = aN
	v = aO
	W = aP
	X = aR
	Y = aQ
	goto j
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aH
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	m.StepsLeft = b
	return 0
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	G = aY
	goto l
m:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = w + 16
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if a0&32 != 0 {
		goto w
	}
	aa = Z
x:
	ab = w + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = v + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = a3
	ad = ab
	x = aa
	H = w
	n = a2
	ae = ac
	goto n
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a1
	goto x
o:
	if h != 0 {
		goto y
	}
	f = n
	c = x
z:
	af = 0
	if c&3 == af {
		goto d
	}
	if f == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 == 10 {
		goto A
	}
	ag = 1
	o = f - ag
	ah = 0
	ai = base.B2i32(o != ah)
	p = c + ag
	if p&3 == ah {
		d = p
		e = o
		g = ai
		goto a
	}
	if o == 0 {
		d = p
		e = o
		g = ai
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a6 == 10 {
		i = p
		j = o
		goto b
	}
	aj = 2
	q = f - aj
	ak = 0
	al = base.B2i32(q != ak)
	r = c + aj
	if r&3 == ak {
		d = r
		e = q
		g = al
		goto a
	}
	if q == 0 {
		d = r
		e = q
		g = al
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a7 == 10 {
		i = r
		j = q
		goto b
	}
	I = 3
	s = f - I
	am = 0
	an = base.B2i32(s != am)
	t = c + I
	if t&I == am {
		d = t
		e = s
		g = an
		goto a
	}
	if s == 0 {
		d = t
		e = s
		g = an
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a8 == 10 {
		i = t
		j = s
		goto b
	}
	ao = 4
	ap = f - ao
	d = c + ao
	e = ap
	g = base.B2i32(ap != 0)
a:
	if g == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a9 == 10 {
		L = d
		z = e
		goto f
	}
	if uint32(e) < 4 {
		L = d
		z = e
		goto f
	}
	y = d
	J = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = ba ^ 168430090
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		i = y
		j = J
		goto b
	}
	as = 4
	at = y + as
	K = J - as
	if 3 < uint32(K) {
		y = at
		J = K
		goto B
	}
	L = at
	z = K
f:
	if z == 0 {
		goto e
	}
	i = L
	j = z
b:
	A = i
	au = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 10 == bb {
		goto D
	}
	av = 1
	aw = au - av
	if aw != 0 {
		A = A + av
		au = aw
		goto C
	}
e:
	N = 0
E:
	if N != 0 {
		goto F
	}
	O = f
G:
	*(*int32)(unsafe.Add(a, uint32(ae))) = h + O
	B = c - x
	P = c
	Q = O
	goto p
y:
	if n <= h {
		aF = 0
		goto u
	}
	f = n - h
	c = h + x
	goto z
d:
	d = c
	e = f
	g = base.B2i32(f != af)
	goto a
A:
	i = c
	j = f
	goto b
D:
	N = A
	goto E
F:
	O = N - c + 1
	goto G
q:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	C = H
	S = B
	D = Q
I:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	T = 0
K:
	bs = m.G1
	ay = 0
	if base.B2i32(bs == ay)|base.B2i32(T == ay) != 0 {
		goto L
	}
	E = D
M:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(T == 1) != 0 {
		goto N
	}
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bH = m.G1
	if bH == 1 {
		aG = B
		aH = 0
		goto c
	}
	V = aC
	goto r
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(R)+8))
	C = bi
	S = bj
	D = bk
	goto I
h:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aB
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aA
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	aC = 0
	goto g
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	T = br
	goto K
L:
	m.StepsLeft = b - 1
	bt = Fn5896(m, C, S, D)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aA = D
		aB = 0
		goto h
	}
	E = bt
	goto M
N:
	m.StepsLeft = b - 1
	Fn5882(m, E, C)
	a = m.M
	b = m.StepsLeft
	az = 1
	bw = m.G1
	if bw == az {
		aA = E
		aB = az
		goto h
	}
	goto O
P:
	aC = E
	goto g
s:
	m.StepsLeft = b - 1
	bJ = Fn4476(m, F, V)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bK = m.G1
	if bK == aD {
		aG = V
		aH = aD
		goto c
	}
	aE = bJ
	goto t
v:
	m.StepsLeft = b
	return aF
}
func Fn5540(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Q, R, S, T, U, k, V, W, X, Y, b, A, e, B, Z int32
	var aa, ab, ac, ad, ae, af, s, ag, f, d, ah, ai, C, D, t, g int32
	var h, aj, l, u, v, ak, E, al, am, F, an, G, w, ao, H, I int32
	var x, n, y, z, ap, i, o, p, q, aq, J, ar, as, K, L, N int32
	var O, P, at, au, av, aw, ax, ay, r, az, aA, aB int32
	j = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	b = l0
	A = j
	e = j
	B = j
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	s = j
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	f = A
	d = B
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	t = f
	g = e
	h = d
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	v = t
m:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(s == E) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	F = v
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	H = b
	I = F
s:
	x = H
	n = I
	y = g
	z = h
b:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	i = x
	o = n
	p = y
	q = z
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	as = m.G1
	if as == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = V
	A = W
	e = Y
	B = X
	goto e
c:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = P
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = c
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto g
h:
	f = 0
	d = base.B2i32(b == 2)
	goto i
j:
	if d != 0 {
		x = b
		n = f
		y = e
		z = d
		goto b
	}
	if b == 0 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	if b&3 != 0 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai&31 != 12 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	D = C & -2
	t = D
	g = C
	h = D
	goto k
l:
	l = t
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == 18001724 {
		F = l
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+52)))
	if u != 0 {
		l = u
		goto x
	}
	v = u
	goto m
n:
	m.StepsLeft = c - 1
	Fn2295(m, h, 18001724)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = b
		L = v
		N = g
		O = h
		P = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = b + 20
	w = g & 1
	if w != 0 {
		x = w
		n = G
		y = g
		z = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = w
	I = ao
	goto s
t:
	m.StepsLeft = c
	return n
u:
	m.StepsLeft = c - 1
	Fn2296(m, i, 16891472)
	a = m.M
	c = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		K = i
		L = o
		N = p
		O = q
		P = J
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aw, ax, ay, az, aA, v, aB, aC, aD, c, l, O, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, n, aN, P, aO, Q, o, aP, aQ, aR int32
	var aS, aT, p, aU, aV, aW, aX, g, R, S, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, w, a5, a6, e, a7, x, y, z, a8, U, V, a9, ba, q int32
	var bb, A, bc, bd, W, be, X, Y, bf, bg, bh, bi, bj, bk, r, bl int32
	var bm, bn, Z, bo, aa, bp, bq, h, br, bs, bt, bu, bv, bw, ab, bx int32
	var by, s, B, bz, bA, bB, bC, bD, bE, bF, bG, ac, C, ad, bH, bI int32
	var ae, bJ, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, bT, f int32
	var bU, bV, bW, bX, bY, bZ, ai, b0, b1, D, E, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, aj, ak, ca, cb, cc, cd, ce, cf, cg, al, ch, ci, cj int32
	var ck, cl, cm, t, cn, co, cp, cq, cr, cs, am, ct, cu, u, F, cv int32
	var cw, cx, cy, cz, cA, cB, cC, an, G, ao, cD, cE, ap, cF, cG, cH int32
	var cI, cJ, cK, cL, aq, cM, cN, cO, ar, cP, H, cQ, cR, cS, cT, cU int32
	var cV, as, cW, cX, I, J, cY, cZ, c0, c1, c2, c3, c4, c5, at, au int32
	var c6, c7, c8, c9, da, db, dc, dd, av, de, df, dg, dh, di, i, j int32
	var k, dj, dk, dl, dm, dn, do, K, dp, dq, dr int32
	var L int64
	_ = c6
	N = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	l = l1
	O = N
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	d = N
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	n = O
m:
	aN = m.G1
	if n != 0 {
		goto n
	}
	P = 1
o:
	if P != 0 {
		goto p
	}
q:
	di = m.G1
	if di == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aB
	l = aD
	O = aC
	goto i
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = k
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	m.StepsLeft = b
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto k
l:
	aM = *(*int32)(unsafe.Add(a, _consts[44]))
	n = base.B2i32(aM != c)
	goto m
n:
	P = aN
	goto o
p:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(d == Q) != 0 {
		goto s
	}
	aa = n
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	h = aa
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	f = c
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	t = h
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	H = f
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	goto q
s:
	o = 0
	aP = m.G1
	if aP == 2 {
		goto G
	}
	g = 16886046
	R = o
	S = o
	T = o
H:
	aY = m.G1
	if aY == 2 {
		goto I
	}
	w = o
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	x = R
	y = S
	z = T
L:
	a8 = m.G1
	U = 0
	if base.B2i32(a8 == U)|base.B2i32(w == U) != 0 {
		goto M
	}
	q = g
N:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	W = q
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		i = c
		j = n
		k = 0
		goto a
	}
	aa = Z
	goto t
G:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = aU
	R = aX
	S = aV
	T = aW
	goto H
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	Z = 0
	goto b
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = a4
	goto J
K:
	a6 = m.G0
	e = a6 - 32
	m.G0 = e
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	m.StepsLeft = b - 1
	a7 = Fn8120(m, g)
	a = m.M
	b = m.StepsLeft
	x = e
	y = e + 8
	z = a7
	goto L
M:
	V = 0
	m.StepsLeft = b - 1
	a9 = Fn5809(m, y, g, z, V)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = g
		Y = V
		goto c
	}
	q = a9
	goto N
O:
	A = 1
	m.StepsLeft = b - 1
	bc = Fn4013(m, q, A)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == A {
		X = q
		Y = A
		goto c
	}
	W = bc
	goto P
Q:
	m.G0 = x + 32
	Z = W
	goto b
u:
	bq = *(*int32)(unsafe.Add(a, _consts[45]))
	h = bq
	goto v
w:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	s = c
	B = h
S:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto T
	}
	ac = 0
U:
	if base.B2i32(bz == 0)|base.B2i32(ac == 0) != 0 {
		goto V
	}
	ae = s
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = 1
	bT = m.G1
	if bT == ah {
		i = c
		j = h
		k = ah
		goto a
	}
	f = ag
	goto x
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = bx
	B = by
	goto S
Y:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = C
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = B
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	ag = 0
	goto d
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ac = bG
	goto U
V:
	C = 0
	ad = 1
	m.StepsLeft = b - 1
	bH = Fn6812(m, s, B, C, ad, C)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ad {
		goto Y
	}
	ae = bH
	goto W
X:
	ag = ae
	goto d
y:
	bV = m.G1
	if bV == 2 {
		goto Z
	}
	D = l
	E = f
aa:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	aj = 0
ac:
	if base.B2i32(b2 == 0)|base.B2i32(aj == 0) != 0 {
		goto ad
	}
e:
	ck = m.G1
	if ck == 1 {
		i = f
		j = h
		k = 2
		goto a
	}
	goto z
Z:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = b0
	E = b1
	goto aa
ae:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = E
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto e
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto ac
ad:
	ak = 0
	m.StepsLeft = b - 1
	Fn1705(m, D, E, ak)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ae
	}
	goto e
A:
	cm = *(*int32)(unsafe.Add(a, _consts[46]))
	t = cm
	goto B
C:
	co = m.G1
	if co == 2 {
		goto af
	}
	u = f
	F = t
ag:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ah
	}
	an = 0
ai:
	if base.B2i32(cv == 0)|base.B2i32(an == 0) != 0 {
		goto aj
	}
	ap = u
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		i = f
		j = t
		k = 3
		goto a
	}
	H = ar
	goto D
af:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = ct
	F = cu
	goto ag
am:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = G
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = F
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	ar = 0
	goto f
ah:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	an = cC
	goto ai
aj:
	G = 0
	ao = 1
	m.StepsLeft = b - 1
	cD = Fn6812(m, u, F, G, ao, G)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ao {
		goto am
	}
	ap = cD
	goto ak
al:
	ar = ap
	goto f
E:
	cR = m.G1
	if cR == 2 {
		goto an
	}
	I = l
	J = H
ao:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto ap
	}
	at = 0
aq:
	if base.B2i32(cY == 0)|base.B2i32(at == 0) != 0 {
		goto ar
	}
g:
	dh = m.G1
	if dh == 1 {
		i = H
		j = t
		k = 4
		goto a
	}
	goto F
an:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	cX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	I = cW
	J = cX
	goto ao
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	goto g
ap:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	at = c5
	goto aq
ar:
	au = 1
	m.StepsLeft = b - 1
	c6 = Fn1708(m, I, au, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == au {
		goto as
	}
	goto g
r:
	m.StepsLeft = b
	return 2
}
func Fn5674(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, E, F, G, H, I, e, J, K, L, N, O, c, n, o, p int32
	var q, P, Q, R, S, T, U, V, r, W, X, s, t, u, Y, v int32
	var Z, w, j, f, h, aa, ab, k, l, ac, x, y, ad, ae, i, af int32
	var z, A, ag, B, ah, ai, aj, C, D, ak, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	d = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	c = l0
	n = d
	o = d
	p = d
	q = d
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	r = d
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	w = n
	j = o
	f = p
	h = q
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	k = w
	l = j
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(r == x) != 0 {
		goto i
	}
	i = f
j:
	af = m.G1
	if i != 0 {
		goto k
	}
	z = 1
l:
	if z == 0 {
		B = i
		goto m
	}
	A = i
n:
	ag = m.G1
	if ag == 0 {
		D = c&1811415040 | 335544321
		goto o
	}
	B = A
m:
	ah = m.G1
	if ah != 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, _consts[48]))
	aj = base.I32_div_s(B-ai, int32(20))
	C = aj | c&1878523904 | 268435456
q:
	D = C
o:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = J
	n = O
	o = K
	p = L
	q = N
	goto b
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = b
	return 0
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = V
	goto d
e:
	X = m.G0
	s = 16
	t = X - s
	m.G0 = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	v = Y + c&524287*20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v+s))))
	w = u
	j = base.B2i32(uint32(u) <= uint32(Z))
	f = v
	h = t
	goto f
g:
	if j != 0 {
		A = f
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, _consts[49]))
	k = h + 15
	l = ab
	goto h
i:
	y = 1
	m.StepsLeft = b - 1
	ad = Fn5675(m, f, l, 2, k, y)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == y {
		goto s
	}
	i = ad
	goto j
k:
	z = af
	goto l
p:
	C = c
	goto q
r:
	m.G0 = h + 16
	m.StepsLeft = b
	return D
}
func Fn5718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, z, A, B, C, D, e, E, F, G, H, I, J, c, g, k int32
	var h, r, s, K, L, N, O, P, Q, R, t, S, T, u, i, b int32
	var U, v, w, V, x, l, n, o, W, y, X, Y, p, Z, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, ai, f, aj, ak, al int32
	j = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	g = l1
	k = l2
	h = l3
	r = j
	s = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = j
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	i = r
	b = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = g
	o = i
i:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	p = o
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	q = p
a:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = E
	g = F
	k = G
	h = H
	r = J
	s = I
	goto c
o:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
	m.StepsLeft = d
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = R
	goto e
f:
	T = m.G0
	u = T - 32
	m.G0 = u
	i = base.B2i32(c == 0)
	b = u
	goto g
h:
	if i == 0 {
		goto p
	}
	w = i
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3407
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if c != 0 {
		goto r
	}
	l = x
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = b + 4
	o = w
	goto i
p:
	v = -1
	if g <= 0 {
		q = v
		goto a
	}
	w = v
	goto q
r:
	l = g - 1
	goto s
j:
	m.StepsLeft = d - 1
	X = Fn5717(m, n, k, h)
	a = m.M
	d = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	p = X
	goto k
l:
	if c == 0 {
		q = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	goto m
n:
	m.G0 = b + 32
	m.StepsLeft = d
	return q
}
func Fn5796(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ap, aq, ar, as, at, j, au, av, aw, ax, d, O, P, Q, ay int32
	var az, aA, aB, aC, aD, aE, k, aF, u, l, f, v, aG, R, S, w int32
	var n, aH, T, x, aI, U, aJ, aK, o, aL, V, W, aM, aN, y, X int32
	var aO, Y, Z, aa, p, aP, aQ, g, aR, q, aS, aT, aU, aV, aW, z int32
	var aX, aY, aZ, c, ab, ac, a0, a1, a2, a3, a4, a5, a6, ad, a7, ae int32
	var r, A, af, a8, ag, ah, B, s, a9, ai, C, ba, aj, bb, bc, D int32
	var bd, be, bf, bg, ak, al, e, E, bh, am, bi, F, an, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, G, bs, bt, bu, h, ao, bv, H, bw, I int32
	var bx, by, J, K, L, N, bz, bA, bB, bC, bD, bE, t, bF, bG, bH int32
	i = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	d = l0
	O = i
	P = i
	Q = i
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	k = i
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	l = O
	f = P
	v = Q
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	w = l
	n = v
m:
	aH = m.G1
	if n != 0 {
		goto n
	}
	T = 1
o:
	x = 0
	aI = m.G1
	if base.B2i32(aI == x)|base.B2i32(k == x) != 0 {
		goto p
	}
	U = x
q:
	if U != 0 {
		goto r
	}
	o = w
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	Y = o
	Z = n
u:
	aa = Y
	p = Z
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	g = aa
x:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	H = f
z:
	bw = m.G1
	if bw != 0 {
		goto A
	}
	I = H - g
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
c:
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = au
	O = ax
	P = av
	Q = aw
	goto g
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = L
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = aE
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&8192 != 0 {
		goto c
	}
	l = u
	f = base.B2i32(uint32(u&532676608) < 12582912)
	v = 1
	goto k
l:
	if f != 0 {
		aa = l
		p = v
		goto v
	}
	R = 127
	S = int32(uint32(l)>>22) & R
	w = S
	n = base.B2i32(S != R)
	goto m
n:
	T = aH
	goto o
p:
	U = T
	goto q
r:
	m.StepsLeft = b - 1
	aJ = Fn1843(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = w
		K = f
		L = n
		N = 0
		goto d
	}
	o = aJ
	goto s
t:
	V = 0
	if o < V {
		y = V
		goto e
	}
	W = o & 16777215
	aM = *(*int32)(unsafe.Add(a, _consts[41]))
	if aM <= W {
		y = 0
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[42])))
	y = aN
e:
	X = y + 12
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = X
	Z = aO
	goto u
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = aQ
	goto x
y:
	q = 0
	aS = m.G1
	if aS == 2 {
		goto D
	}
	c = d
	ab = q
	ac = q
E:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	ad = q
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	r = ab
	A = ac
	af = q
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	B = r
	s = A
K:
	a9 = m.G1
	if s != 0 {
		goto L
	}
	ai = 1
M:
	C = 0
	ba = m.G1
	if base.B2i32(ba == C)|base.B2i32(ad == C) != 0 {
		goto N
	}
	aj = C
O:
	if aj != 0 {
		goto P
	}
	D = B
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	ak = D
	al = s
S:
	e = ak
	E = al
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = 1
	bv = m.G1
	if bv == ao {
		J = g
		K = f
		L = p
		N = ao
		goto d
	}
	H = h
	goto z
D:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aX
	ab = aY
	ac = aZ
	goto E
V:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	h = 0
	goto a
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ad = a6
	goto G
H:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ae
	A = -17
	af = base.B2i32(uint32(ae&532676608) < 12582912)
	goto I
J:
	if af != 0 {
		e = r
		E = A
		goto T
	}
	ag = 127
	ah = int32(uint32(r)>>22) & ag
	B = ah
	s = base.B2i32(ah != ag)
	goto K
L:
	ai = a9
	goto M
N:
	aj = ai
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto V
	}
	D = bb
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn1850(m, D)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bg
	al = -16 - bf
	goto S
U:
	if e&8192 == 0 {
		goto W
	}
	if e&1073745920 != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	h = bl
	goto a
W:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if e&31 != 26 {
		goto b
	}
	if e&118810 == 53274 {
		goto b
	}
	if e&131072 != 0 {
		goto Y
	}
	am = 1610612736
Z:
	F = am
aa:
	an = 66584576
	if F&an != an {
		goto ab
	}
	m.StepsLeft = b - 1
	bj = Fn2734(m, c)
	a = m.M
	b = m.StepsLeft
	h = bj + E
	goto a
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = bi
	goto aa
Y:
	am = 1879048193
	goto Z
ab:
	h = E + (int32(uint32(F)>>17)&508 + 12)
	goto a
X:
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = bk
	goto a
A:
	I = H
	goto B
C:
	m.StepsLeft = b - 1
	Fn5795(m, d, g, I, p)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		J = g
		K = I
		L = p
		N = 2
		goto d
	}
	goto c
	goto c
}
func Fn5884(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, A, B, C, D, l, E, F, G, f, t, n, H, I, J int32
	var K, L, N, O, g, P, Q, u, e, R, v, S, T, c, U, h int32
	var V, w, x, W, X, d, Y, Z, aa, i, ab, y, ac, ad, j, ae int32
	var af, ag, o, ah, ai, aj, p, q, r, ak, al, am, an, ao, ap, s int32
	var aq, ar, as int32
	k = 0
	z = m.G1
	if z == 2 {
		goto d
	}
	f = l0
	t = k
	n = k
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	g = k
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	e = t
i:
	R = m.G1
	v = 0
	if base.B2i32(R == v)|base.B2i32(g == v) != 0 {
		goto j
	}
	c = f
k:
	U = m.G1
	if U != 0 {
		goto l
	}
	h = base.B2i32(c == -1)
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	i = c
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	j = i
b:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	o = j
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	t = G
	n = F
	goto e
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = r
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
	m.StepsLeft = b
	return
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto g
h:
	Q = m.G0
	u = Q - 16
	m.G0 = u
	e = u
	goto i
j:
	m.StepsLeft = b - 1
	S = Fn1843(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		p = f
		q = n
		r = 0
		goto a
	}
	c = S
	goto k
l:
	h = n
	goto m
n:
	if h != 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[17]))
		i = aa
		goto o
	}
	if 3 <= uint32(c) {
		goto x
	}
y:
	m.G0 = e + 16
	m.StepsLeft = b
	return
x:
	w = 0
	if c < w {
		d = w
		goto c
	}
	x = c & 16777215
	W = *(*int32)(unsafe.Add(a, _consts[41]))
	if W <= x {
		d = 0
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[42])))
	d = X
c:
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if Y != 1 {
		j = d
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if Z&1 != 0 {
		j = d
		goto b
	}
	goto y
p:
	m.StepsLeft = b - 1
	Fn2269(m, i, 16794853, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	ac = m.G1
	if ac == y {
		p = i
		q = h
		r = y
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = *(*int32)(unsafe.Add(a, _consts[50]))
	o = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn2269(m, o, 16808292, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = o
		q = h
		r = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, H, d, I, J, K, L, N, c, f, q, y int32
	var r, O, P, Q, R, S, T, U, g, V, W, h, i, j, X, z int32
	var Y, Z, k, aa, A, ab, ac, ad, s, l, t, n, ae, af, B, ag int32
	var o, ah, ai, C, aj, u, v, w, x, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	p = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	f = l1
	q = l2
	y = p
	r = p
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	g = p
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	i = q
	j = y
g:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(g == z) != 0 {
		goto h
	}
	k = f
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = k
	t = i
	n = r
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	o = t
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto n
	}
o:
	C = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = I
	f = N
	q = J
	y = K
	r = L
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	g = U
	goto e
f:
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	i = h + 12
	j = h
	goto g
h:
	m.StepsLeft = b - 1
	Y = Fn5897(m, c, f, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		u = f
		v = i
		w = r
		x = 0
		goto a
	}
	k = Y
	goto i
j:
	if k == 0 {
		goto r
	}
	A = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto s
	}
	s = A
t:
	l = k - s
	t = s
	n = ab
	goto k
r:
	C = 2
	goto p
s:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	s = ad
	goto t
l:
	m.StepsLeft = b - 1
	af = Fn5896(m, c, l, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		u = l
		v = t
		w = n
		x = B
		goto a
	}
	o = af
	goto m
n:
	m.StepsLeft = b - 1
	Fn5882(m, o, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = l
		v = o
		w = n
		x = 2
		goto a
	}
	goto o
q:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
}
func Fn5916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, g, R, S, T, U, V, e, c, v, w int32
	var x, W, X, Y, Z, aa, ab, ac, y, ad, l, n, ae, f, af, z int32
	var o, A, ag, p, j, k, ah, B, ai, aj, C, ak, D, al, am, q int32
	var E, an, ao, r, s, t, F, ap, aq, G, u, H, I, J, K, d int32
	var ar, as, at, au, av, aw, ax, h, ay, az, aA int32
	i = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	e = l0
	c = l1
	v = i
	w = i
	x = i
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	y = i
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	l = v
	n = x
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	p = l
	j = w
	k = n
i:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(y == B) != 0 {
		goto j
	}
	C = p
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	K = k
m:
	d = K
a:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = R
	c = S
	v = T
	w = V
	x = U
	goto c
o:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = ac
	goto e
f:
	l = base.B2i32(e == c)
	n = 6
	goto g
h:
	if l != 0 {
		d = n
		goto a
	}
	f = 0
	if c == f {
		d = f
		goto a
	}
	if c&3 != 0 {
		d = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 5 {
		d = f
		goto a
	}
	z = 12
	o = *(*int32)(unsafe.Add(a, uint32(e+z)))
	A = *(*int32)(unsafe.Add(a, uint32(c+z)))
	ag = base.B2i32(o != A)
	if o != A {
		d = f
		goto a
	}
	p = ag
	j = o
	k = f
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn5913(m, e, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto o
	}
	C = ai
	goto k
l:
	if C == 0 {
		d = k
		goto a
	}
	D = e + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if al&32 != 0 {
		goto p
	}
	q = D
q:
	E = c + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an&32 != 0 {
		goto r
	}
	r = E
s:
	if r == q {
		d = 6
		goto a
	}
	if j != 0 {
		goto t
	}
u:
	I = 0
v:
	if I != 0 {
		goto w
	}
	J = 6
x:
	K = J
	goto m
p:
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	q = am
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	r = ao
	goto s
t:
	s = q
	t = r
	F = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = ap - aq
	if G != 0 {
		I = G
		goto v
	}
	u = 1
	H = F - u
	if H != 0 {
		s = s + u
		t = t + u
		F = H
		goto y
	}
	goto u
w:
	J = 0
	goto x
n:
	m.StepsLeft = b
	return d
}
func Fn5970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, u, ah, ai, aj, d, c, K, ak, al, am int32
	var an, ao, ap, aq, j, ar, as, L, v, g, at, au, N, av, aw, k int32
	var ax, O, P, ay, az, l, aA, Q, aB, aC, aD, aE, aF, w, aG, aH int32
	var aI, n, x, R, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, p, q int32
	var r, aS, S, y, aT, aU, h, aV, z, aW, aX, s, aY, aZ, T, a0 int32
	var e, U, a1, V, a2, a3, a4, W, A, a5, B, C, D, a6, a7, a8 int32
	var a9, ba, bb, E, bc, bd, be, X, Y, bf, F, bg, i, f, bh, bi int32
	var Z, bj, bk, aa, ab, bl, G, H, I, bm, bn, bo, bp, bq, br, J int32
	var bs, bt, bu int32
	t = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	d = l0
	c = l1
	K = t
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	j = t
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	v = t
	g = K
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	N = v
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	k = d
o:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(j == O) != 0 {
		goto p
	}
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	l = k
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	F = c
u:
	bg = m.G1
	if bg == 0 {
		ab = F
		goto v
	}
	i = l
	f = F
a:
	bh = m.G1
	if bh == 0 {
		goto w
	}
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aa = f
z:
	ab = aa
v:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = ah
	c = ai
	K = aj
	goto g
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = I
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = b
	return 0
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto i
j:
	as = m.G0
	L = as - 16
	m.G0 = L
	v = base.B2i32(c == 0)
	g = L
	goto k
l:
	if v != 0 {
		i = d
		f = c
		goto a
	}
	if c&3 != 0 {
		i = d
		f = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	N = au&31 - 5
	goto m
n:
	switch N {
	case 0:
	case 1:
		l = d
		goto s
	default:
		i = d
		f = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	k = aw
	goto o
p:
	P = 0
	m.StepsLeft = b - 1
	Fn2269(m, k, 16831638, P)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		G = k
		H = c
		I = P
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	n = c
	x = l
	R = Q
C:
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	o = Q
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	q = x
	r = R
G:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(o == S) != 0 {
		goto H
	}
	h = q
I:
	aV = m.G1
	if aV != 0 {
		goto J
	}
	z = base.B2i32(0 <= h)
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	s = z
M:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto N
	}
	e = h
O:
	U = 1
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)&base.B2i32(V <= e+1073741824) != 0 {
		A = e<<(uint(U)%32) | U
		goto d
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	W = e
Q:
	A = W
d:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	bf = m.G1
	if bf == Y {
		G = l
		H = c
		I = Y
		goto b
	}
	F = X
	goto u
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = aG
	x = aI
	R = aH
	goto C
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	X = 0
	goto e
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto E
F:
	aR = m.G0
	p = aR - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	q = p + 12
	r = p
	goto G
H:
	y = 0
	m.StepsLeft = b - 1
	aT = Fn5254(m, n, q, y, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		B = n
		C = q
		D = y
		goto c
	}
	h = aT
	goto I
J:
	z = n
	goto K
L:
	if z == 0 {
		A = 2
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aX
	goto M
N:
	m.StepsLeft = b - 1
	aZ = Fn5894(m, s, h)
	a = m.M
	b = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		B = s
		C = h
		D = T
		goto c
	}
	e = aZ
	goto O
P:
	m.StepsLeft = b - 1
	a3 = Fn1546(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = s
		C = e
		D = 2
		goto c
	}
	W = a3
	goto Q
R:
	m.G0 = r + 16
	X = A
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto x
y:
	Z = 1
	m.StepsLeft = b - 1
	bj = Fn6899(m, f, 143, Z, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == Z {
		G = i
		H = f
		I = 2
		goto b
	}
	aa = bj
	goto z
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return ab
}
func Fn5980(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, N, c, v, w, p int32
	var q, O, P, Q, R, S, T, U, h, V, W, i, j, k, X, x int32
	var y, Y, Z, f, aa, z, ab, ac, ad, A, l, n, ae, af, B, ag int32
	var o, ah, ai, C, aj, r, s, t, u, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	v = d
	w = d
	p = d
	q = d
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	h = d
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	j = v
	k = w
g:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(h == x) != 0 {
		goto h
	}
	f = p
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = j
	n = q
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	o = l
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 2) != 0 {
		goto n
	}
o:
	C = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = I
	v = N
	w = J
	p = K
	q = L
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	h = U
	goto e
f:
	W = m.G0
	i = W - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	j = i + 12
	k = i
	goto g
h:
	y = 0
	m.StepsLeft = b - 1
	Y = Fn5897(m, c, y, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		r = j
		s = p
		t = q
		u = y
		goto a
	}
	f = Y
	goto i
j:
	if f == 0 {
		goto r
	}
	z = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto s
	}
	A = z
t:
	l = f - A
	n = ab
	goto k
r:
	C = 2
	goto p
s:
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ad
	goto t
l:
	m.StepsLeft = b - 1
	af = Fn5896(m, c, l, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		r = l
		s = f
		t = n
		u = B
		goto a
	}
	o = af
	goto m
n:
	m.StepsLeft = b - 1
	Fn5882(m, o, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = o
		s = f
		t = n
		u = 2
		goto a
	}
	goto o
q:
	m.G0 = k + 16
	m.StepsLeft = b
	return C
}
func Fn6027(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, h, aa, ab, ac, ad, c, y, z, A, ae int32
	var af, ag, ah, ai, aj, ak, i, al, B, C, am, p, an, D, E, q int32
	var r, s, F, ao, j, ap, aq, ar, g, as, G, H, at, au, t, k int32
	var av, aw, I, ax, d, ay, J, az, K, aA, aB, aC, aD, aE, L, aF int32
	var aG, l, N, aH, aI, aJ, aK, aL, aM, aN, O, aO, aP, n, aQ, P int32
	var u, aR, aS, e, aT, Q, aU, R, aV, aW, aX, aY, aZ, a0, S, a1 int32
	var a2, a3, T, a4, U, a5, v, w, x, a6, a7, a8, a9, ba, bb, o int32
	var bc, bd, be int32
	f = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	y = f
	z = f
	A = f
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	i = f
g:
	al = m.G1
	if al != 0 {
		goto h
	}
	B = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&8192 != 0 {
		goto i
	}
	p = B
j:
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = 127
	E = int32(uint32(C)>>22) & D
	q = p + an
	r = E
	s = p
	F = base.B2i32(E != D)
k:
	ao = m.G1
	j = 0
	ap = m.G1
	if base.B2i32(F&base.B2i32(ao == j) == j)&(base.B2i32(ap == j)|base.B2i32(i == j)) != 0 {
		goto l
	}
	g = r
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	k = c
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	d = k
q:
	ay = m.G1
	if base.B2i32(ay == 0)&base.B2i32(uint32(d) <= 1073741823) != 0 {
		goto r
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	U = d
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aa
	y = ad
	z = ac
	A = ab
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	i = ak
	goto g
h:
	q = y
	r = z
	s = A
	F = f
	goto k
i:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	p = am
	goto j
l:
	m.StepsLeft = b - 1
	aq = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		v = c
		w = r
		x = 0
		goto a
	}
	g = aq
	goto m
n:
	G = 0
	if g < G {
		t = G
		goto b
	}
	H = g & 16777215
	at = *(*int32)(unsafe.Add(a, _consts[41]))
	if at <= H {
		t = 0
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[42])))
	t = au
b:
	k = t
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn1886(m, s, q, 0, k)
	a = m.M
	b = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		v = k
		w = g
		x = I
		goto a
	}
	d = aw
	goto q
r:
	J = 1
	m.StepsLeft = b
	return d<<(uint(J)%32) | J
s:
	K = 0
	aA = m.G1
	if aA == 2 {
		goto v
	}
	l = d
	N = K
w:
	aH = m.G1
	if aH == 2 {
		goto x
	}
	O = K
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	n = N
A:
	aQ = m.G1
	P = 0
	if base.B2i32(aQ == P)|base.B2i32(O == P) != 0 {
		goto B
	}
	e = n
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		v = d
		w = g
		x = 2
		goto a
	}
	U = T
	goto t
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = aF
	N = aG
	goto w
E:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	T = 0
	goto c
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	O = aN
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	n = aP
	goto A
B:
	u = 1
	m.StepsLeft = b - 1
	aR = Fn1529(m, n, u, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == u {
		goto E
	}
	e = aR
	goto C
D:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = l
	R = 1
G:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = l
	goto G
u:
	m.StepsLeft = b
	return U
}
func Fn6082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, as, at, au, av, aw, y, ax, ay, az, d, c, V, aA, aB, aC int32
	var aD, aE, aF, aG, l, aH, aI, W, X, e, aJ, z, aK, aL, Y, n int32
	var aM, A, Z, aN, aO, B, aa, aP, aQ, C, ab, aR, aS, ac, o, aT int32
	var D, E, f, F, i, aU, aV, ad, aW, aX, p, aY, ae, af, aZ, a0 int32
	var q, a1, ag, a2, a3, a4, a5, a6, G, a7, a8, a9, r, H, ah, ba int32
	var bb, bc, bd, be, bf, bg, s, bh, bi, t, u, v, bj, ai, I, bk int32
	var bl, j, bm, J, bn, bo, w, bp, bq, aj, br, g, ak, bs, al, bt int32
	var bu, bv, am, K, bw, L, N, O, bx, by, bz, bA, bB, bC, P, bD int32
	var bE, bF, an, ao, bG, Q, bH, k, h, bI, bJ, ap, bK, bL, aq, ar int32
	var bM, R, S, T, bN, bO, bP, bQ, bR, bS, U, bT, bU, bV int32
	x = 0
	as = m.G1
	if as == 2 {
		goto j
	}
	d = l0
	c = l1
	V = x
k:
	aA = m.G1
	if aA == 2 {
		goto l
	}
	l = x
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	f = d
	F = x
	i = V
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ad = F
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	p = f
s:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(l == ae) != 0 {
		goto t
	}
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	q = p
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = c
y:
	bH = m.G1
	if bH == 0 {
		ar = Q
		goto z
	}
	k = q
	h = Q
a:
	bI = m.G1
	if bI == 0 {
		goto A
	}
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	aq = h
D:
	ar = aq
z:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = ax
	c = ay
	V = az
	goto k
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = T
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	m.StepsLeft = b
	return 0
l:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto m
n:
	aI = m.G0
	W = 16
	X = aI - W
	m.G0 = X
	e = 0
	aJ = m.G0
	z = aJ - W
	if d == e {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK&31 != 20 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = aL
e:
	f = E
	F = base.B2i32(c == e)
	i = X
	goto o
c:
	if 44799 < uint32(d) {
		goto F
	}
	Y = 8
G:
	n = int32(uint32(d) >> (uint(Y) % 32))
	if n == 0 {
		D = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aM) <= uint32(n) {
		D = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	Z = A + 20
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aN&1 == 0 {
		goto H
	}
	B = Z
I:
	aa = int32(uint32(n) >> 9)
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aP) <= uint32(aa) {
		o = e
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aQ+aa<<2)))
	if C == 0 {
		o = e
		goto g
	}
	ab = C + 20
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if aR&1 != 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aS
K:
	o = ac + n&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	if o == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = aT
f:
	E = D
	goto e
F:
	Y = 12
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = aO
	goto I
J:
	ac = ab
	goto K
L:
	E = 0
	goto e
p:
	if F != 0 {
		k = f
		h = c
		goto a
	}
	if c&3 != 0 {
		k = f
		h = c
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = aV&31 - 5
	goto q
r:
	switch ad {
	case 0:
	case 1:
		q = f
		goto w
	default:
		k = f
		h = c
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
	p = aX
	goto s
t:
	af = 0
	m.StepsLeft = b - 1
	Fn2269(m, p, 16831638, af)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		R = p
		S = c
		T = af
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	r = c
	H = q
	ah = ag
N:
	ba = m.G1
	if ba == 2 {
		goto O
	}
	s = ag
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	u = H
	v = ah
R:
	bj = m.G1
	ai = 0
	if base.B2i32(bj == ai)|base.B2i32(s == ai) != 0 {
		goto S
	}
	j = u
T:
	bm = m.G1
	if bm != 0 {
		goto U
	}
	J = base.B2i32(0 <= j)
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	w = J
X:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto Y
	}
	g = j
Z:
	ak = 1
	bs = m.G1
	al = 0
	if base.B2i32(bs == al)&base.B2i32(al <= g+1073741824) != 0 {
		K = g<<(uint(ak)%32) | ak
		goto h
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(s == 2) != 0 {
		goto aa
	}
	am = g
ab:
	K = am
h:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = 1
	bG = m.G1
	if bG == ao {
		R = q
		S = c
		T = ao
		goto b
	}
	Q = an
	goto y
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = a7
	H = a9
	ah = a8
	goto N
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	an = 0
	goto i
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	s = bg
	goto P
Q:
	bi = m.G0
	t = bi - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	u = t + 12
	v = t
	goto R
S:
	I = 0
	m.StepsLeft = b - 1
	bk = Fn5254(m, r, u, I, I)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		L = r
		N = u
		O = I
		goto d
	}
	j = bk
	goto T
U:
	J = r
	goto V
W:
	if J == 0 {
		K = 2
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bo
	goto X
Y:
	m.StepsLeft = b - 1
	bq = Fn5894(m, w, j)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		L = w
		N = j
		O = aj
		goto d
	}
	g = bq
	goto Z
aa:
	m.StepsLeft = b - 1
	bu = Fn1546(m, g)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		L = w
		N = g
		O = 2
		goto d
	}
	am = bu
	goto ab
ac:
	m.G0 = v + 16
	an = K
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto B
C:
	ap = 1
	m.StepsLeft = b - 1
	bK = Fn6899(m, h, 143, ap, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ap {
		R = k
		S = h
		T = 2
		goto b
	}
	aq = bK
	goto D
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return ar
}
func Fn6130(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, N, O, P, Q, R, d, S, T, U, V, u, b, v, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, w, n, e, ae, x, y, o, f int32
	var af, z, p, ag, A, ah, ai, g, aj, B, C, D, ak, al, q, am int32
	var an, ao, E, r, h, s, ap, aq, F, ar, t, as, at, G, au, H int32
	var I, J, K, L, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	u = l0
	b = l1
	v = j
	k = j
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = j
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = u
	e = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	o = n
	f = e
j:
	af = m.G1
	if f != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	g = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	r = g
	h = f
	s = k
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = h
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	G = t
w:
	au = m.G1
	if au == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S
	b = V
	v = T
	k = U
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	l = ac
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	n = w
	e = w & 3145728
	goto h
i:
	if e != 0 {
		G = e
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	o = y
	f = base.B2i32(y != x)
	goto j
k:
	z = af
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ah = Fn1843(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = o
		J = f
		K = k
		L = 0
		goto a
	}
	g = ah
	goto p
q:
	B = b + 16
	C = 0
	if g < C {
		q = C
		goto b
	}
	D = g & 16777215
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[42])))
	q = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an&32 != 0 {
		goto y
	}
	E = B
z:
	r = q
	h = E
	s = am
	goto r
y:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	E = ao
	goto z
s:
	m.StepsLeft = c - 1
	aq = Fn5814(m, h, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		I = r
		J = h
		K = s
		L = F
		goto a
	}
	t = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | at&-3145729
	goto v
x:
	if G != 3145728 {
		goto A
	}
	H = 0
B:
	m.StepsLeft = c
	return H
A:
	H = 6
	goto B
}
func Fn6131(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, N, O, P, Q, R, d, S, T, U, V, u, b, v, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, w, n, e, ae, x, y, o, f int32
	var af, z, p, ag, A, ah, ai, g, aj, B, C, D, ak, al, q, am int32
	var an, ao, E, r, h, s, ap, aq, F, ar, t, as, at, G, au, H int32
	var I, J, K, L, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	u = l0
	b = l1
	v = j
	k = j
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = j
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = u
	e = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	o = n
	f = e
j:
	af = m.G1
	if f != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	g = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	r = g
	h = f
	s = k
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = h
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	G = t
w:
	au = m.G1
	if au == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S
	b = V
	v = T
	k = U
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	l = ac
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	n = w
	e = w & 3145728
	goto h
i:
	if e != 0 {
		G = e
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	o = y
	f = base.B2i32(y != x)
	goto j
k:
	z = af
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ah = Fn1843(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = o
		J = f
		K = k
		L = 0
		goto a
	}
	g = ah
	goto p
q:
	B = b + 16
	C = 0
	if g < C {
		q = C
		goto b
	}
	D = g & 16777215
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[42])))
	q = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an&32 != 0 {
		goto y
	}
	E = B
z:
	r = q
	h = E
	s = am
	goto r
y:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	E = ao
	goto z
s:
	m.StepsLeft = c - 1
	aq = Fn5814(m, h, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		I = r
		J = h
		K = s
		L = F
		goto a
	}
	t = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | at&-3145729
	goto v
x:
	if G == 1048576 {
		goto A
	}
	H = 0
B:
	m.StepsLeft = c
	return H
A:
	H = 6
	goto B
}
func Fn6146(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, C, D, E, F, G, H, c, I, J, K, L, N, O, P int32
	var i, Q, o, R, p, S, d, T, U, q, j, V, r, e, W, X int32
	var s, t, u, g, Y, v, Z, aa, h, k, ab, w, ac, ad, f, ae int32
	var af, l, ag, x, ah, ai, y, z, aj, ak, al, am, an, A, ao, ap int32
	var aq, ar, as int32
	n = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	c = l0
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	i = n
g:
	Q = m.G1
	if Q != 0 {
		goto h
	}
	o = base.B2i32(c == 0)
i:
	R = m.G1
	if R == 0 {
		goto j
	}
k:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(i == w) != 0 {
		goto l
	}
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	f = c
a:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	l = f
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	c = H
	goto e
c:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = an + A
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = y
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + A
	m.StepsLeft = b
	return 0
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto g
h:
	o = n
	goto i
j:
	if o != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 2 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if S&32 == 0 {
		goto t
	}
	s = c
	t = p
u:
	if t&65536 != 0 {
		goto v
	}
	u = 96
w:
	g = *(*int32)(unsafe.Add(a, uint32(u+s)))
	Y = base.B2i32(g == 2)
	if g == 2 {
		f = Y
		goto a
	}
	v = g + 20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if Z&1 == 0 {
		goto x
	}
	h = v
y:
	if h == 0 {
		f = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 2 {
		f = k
		goto a
	}
	m.StepsLeft = b
	return k
b:
	goto k
t:
	d = c
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&8223 != 8194 {
		f = d
		goto a
	}
	if d == 0 {
		goto A
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if U&8220 != 0 {
		goto B
	}
	r = d
C:
	e = r
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if W&32 == 0 {
		d = e
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	s = e
	t = X
	goto u
A:
	e = 0
	goto D
B:
	q = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+20)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if V&8220 != 0 {
		q = j
		goto E
	}
	r = j
	goto C
v:
	u = 104
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	h = aa
	goto y
l:
	m.StepsLeft = b - 1
	Fn2272(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		y = c
		z = 0
		goto c
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	l = af
	goto p
q:
	m.StepsLeft = b - 1
	Fn2269(m, l, 16794047, 0)
	a = m.M
	b = m.StepsLeft
	x = 1
	ah = m.G1
	if ah == x {
		y = l
		z = x
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, d, c, F, ap, aq, ar int32
	var as, at, au, av, r, aw, s, G, ax, f, ay, H, g, k, az, I int32
	var t, aA, J, K, L, h, l, aB, N, u, aC, O, P, Q, aD, v int32
	var R, aE, w, S, x, aF, T, U, aG, aH, aI, aJ, aK, i, aL, aM int32
	var aN, aO, aP, n, y, o, z, A, aQ, aR, aS, aT, aU, aV, aW, B int32
	var aX, V, aY, aZ, C, a0, a1, D, a2, a3, W, a4, X, a5, Y, Z int32
	var aa, a6, a7, a8, a9, ba, bb, j, bc, bd, be, ab, bf, ac, e, bg int32
	var ad, bh, ae, bi, bj, af, ag, bk, bl, bm, bn, bo, bp, E, bq, br int32
	var bs int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	d = l0
	c = l1
	F = p
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	r = p
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	s = F
	G = p
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	x = s
p:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(r == T) != 0 {
		goto q
	}
	ac = x
r:
	e = ac
a:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ad = e
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = am
	c = ao
	F = an
	goto j
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return 0
k:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto l
m:
	s = 6
	G = base.B2i32(d == c)
	goto n
o:
	if G != 0 {
		e = s
		goto a
	}
	f = 0
	if c == f {
		e = f
		goto a
	}
	if c&3 != 0 {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 9 {
		e = f
		goto a
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	g = d + 4
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto x
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if az&8220 != 0 {
		goto y
	}
	J = k
z:
	K = J
A:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	h = c + 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aB&8220 != 0 {
		goto C
	}
	O = l
D:
	P = O
E:
	if K != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&1040384 != 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	v = aD
G:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1040384 != 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = aE
I:
	S = base.B2i32(w != v)
	if w != v {
		ad = S
		goto t
	}
	x = S
	goto p
e:
	switch d {
	case 0:
		g = 18650180
		goto b
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if d&1 != 0 {
		goto L
	}
	H = 18651740
M:
	g = H
	goto b
K:
	g = 18650176
	goto b
J:
	g = 18650172
	goto b
L:
	H = 18650108
	goto M
x:
	K = 0
	goto A
y:
	I = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I+20)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aA&8220 != 0 {
		I = t
		goto N
	}
	J = t
	goto z
f:
	switch c {
	case 0:
		h = 18650180
		goto c
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	L = 18651740
R:
	h = L
	goto c
P:
	h = 18650176
	goto c
O:
	h = 18650172
	goto c
Q:
	L = 18650108
	goto R
B:
	P = 0
	goto E
C:
	N = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		N = u
		goto S
	}
	O = u
	goto D
F:
	v = int32(uint32(Q)>>13) & 127
	goto G
H:
	w = int32(uint32(R)>>13) & 127
	goto I
q:
	U = 0
	aG = m.G1
	if aG == 2 {
		goto T
	}
	n = 3625
	y = d
	o = c
	z = c
	A = U
U:
	aQ = m.G1
	if aQ == 2 {
		goto V
	}
	B = U
W:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(B == V) != 0 {
		goto X
	}
	C = o
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	D = A
aa:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(B == 1) != 0 {
		goto ab
	}
	X = n
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G1
	if bf == 1 {
		af = x
		ag = 0
		goto d
	}
	ac = ab
	goto r
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aL
	y = aP
	o = aM
	z = aN
	A = aO
	goto U
h:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	ab = 0
	goto g
V:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = aW
	goto W
X:
	m.StepsLeft = b - 1
	aY = Fn2775(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = o
		Z = A
		aa = 0
		goto h
	}
	C = aY
	goto Y
Z:
	m.StepsLeft = b - 1
	a1 = Fn2429(m)
	a = m.M
	b = m.StepsLeft
	D = a1
	goto aa
ab:
	m.StepsLeft = b - 1
	a3 = Fn6400(m, n, y, C, z, 0, D)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		Y = C
		Z = D
		aa = W
		goto h
	}
	X = a3
	goto ac
ad:
	ab = X
	goto g
s:
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn2289(m, 16794000, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		af = ad
		ag = ae
		goto d
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, d, c, F, ap, aq, ar int32
	var as, at, au, av, r, aw, s, G, ax, f, ay, H, g, k, az, I int32
	var t, aA, J, K, L, h, l, aB, N, u, aC, O, P, Q, aD, v int32
	var R, aE, w, S, x, aF, T, U, aG, aH, aI, aJ, aK, i, aL, aM int32
	var aN, aO, aP, n, y, o, z, A, aQ, aR, aS, aT, aU, aV, aW, B int32
	var aX, V, aY, aZ, C, a0, a1, D, a2, a3, W, a4, X, a5, Y, Z int32
	var aa, a6, a7, a8, a9, ba, bb, j, bc, bd, be, ab, bf, ac, e, bg int32
	var ad, bh, ae, bi, bj, af, ag, bk, bl, bm, bn, bo, bp, E, bq, br int32
	var bs int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	d = l0
	c = l1
	F = p
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	r = p
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	s = F
	G = p
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	x = s
p:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(r == T) != 0 {
		goto q
	}
	ac = x
r:
	e = ac
a:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ad = e
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = am
	c = ao
	F = an
	goto j
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return 0
k:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto l
m:
	s = 6
	G = base.B2i32(d == c)
	goto n
o:
	if G != 0 {
		e = s
		goto a
	}
	f = 0
	if c == f {
		e = f
		goto a
	}
	if c&3 != 0 {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 9 {
		e = f
		goto a
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	g = d + 4
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto x
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if az&8220 != 0 {
		goto y
	}
	J = k
z:
	K = J
A:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	h = c + 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aB&8220 != 0 {
		goto C
	}
	O = l
D:
	P = O
E:
	if K != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&1040384 != 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	v = aD
G:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1040384 != 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = aE
I:
	S = base.B2i32(w != v)
	if w != v {
		ad = S
		goto t
	}
	x = S
	goto p
e:
	switch d {
	case 0:
		g = 18650180
		goto b
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if d&1 != 0 {
		goto L
	}
	H = 18651740
M:
	g = H
	goto b
K:
	g = 18650176
	goto b
J:
	g = 18650172
	goto b
L:
	H = 18650108
	goto M
x:
	K = 0
	goto A
y:
	I = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I+20)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aA&8220 != 0 {
		I = t
		goto N
	}
	J = t
	goto z
f:
	switch c {
	case 0:
		h = 18650180
		goto c
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	L = 18651740
R:
	h = L
	goto c
P:
	h = 18650176
	goto c
O:
	h = 18650172
	goto c
Q:
	L = 18650108
	goto R
B:
	P = 0
	goto E
C:
	N = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		N = u
		goto S
	}
	O = u
	goto D
F:
	v = int32(uint32(Q)>>13) & 127
	goto G
H:
	w = int32(uint32(R)>>13) & 127
	goto I
q:
	U = 0
	aG = m.G1
	if aG == 2 {
		goto T
	}
	n = 3626
	y = d
	o = c
	z = c
	A = U
U:
	aQ = m.G1
	if aQ == 2 {
		goto V
	}
	B = U
W:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(B == V) != 0 {
		goto X
	}
	C = o
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	D = A
aa:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(B == 1) != 0 {
		goto ab
	}
	X = n
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G1
	if bf == 1 {
		af = x
		ag = 0
		goto d
	}
	ac = ab
	goto r
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aL
	y = aP
	o = aM
	z = aN
	A = aO
	goto U
h:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	ab = 0
	goto g
V:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = aW
	goto W
X:
	m.StepsLeft = b - 1
	aY = Fn2775(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = o
		Z = A
		aa = 0
		goto h
	}
	C = aY
	goto Y
Z:
	m.StepsLeft = b - 1
	a1 = Fn2429(m)
	a = m.M
	b = m.StepsLeft
	D = a1
	goto aa
ab:
	m.StepsLeft = b - 1
	a3 = Fn6400(m, n, y, C, z, 0, D)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		Y = C
		Z = D
		aa = W
		goto h
	}
	X = a3
	goto ac
ad:
	ab = X
	goto g
s:
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn2289(m, 16794000, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		af = ad
		ag = ae
		goto d
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6195(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, R, S, T, U, V, n, W, X, Y, c, e, o, Z, aa, ab int32
	var ac, ad, ae, af, h, ag, ah, A, f, B, ai, aj, C, p, ak, al int32
	var am, an, ao, q, ap, aq, ar, g, D, E, as, at, au, av, aw, ax int32
	var ay, F, az, G, aA, i, j, aB, H, r, aC, aD, d, aE, s, I int32
	var aF, J, K, aG, aH, aI, aJ, aK, aL, t, aM, aN, aO, L, aP, N int32
	var O, u, aQ, k, aR, aS, P, aT, l, aU, aV, aW, Q, aX, aY, v int32
	var aZ, a0, a1, w, x, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	z = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	e = l1
	o = z
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = z
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	ah = m.G0
	A = ah - 16
	m.G0 = A
	f = A
	B = base.B2i32(e+1073741824 < 0)
h:
	ai = m.G1
	if B|ai != 0 {
		goto i
	}
	O = 1
	u = e<<(uint(O)%32) | O
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	k = u
l:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	l = k
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	v = l
p:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = W
	e = Y
	o = X
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	m.StepsLeft = b
	return 0
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = af
	goto f
g:
	f = o
	B = o
	goto h
i:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(h == C) != 0 {
		goto t
	}
	N = e
u:
	u = N
	goto j
t:
	p = 0
	ak = m.G1
	if ak == 2 {
		goto v
	}
	g = e
	D = p
	E = p
w:
	as = m.G1
	if as == 2 {
		goto x
	}
	F = p
y:
	az = m.G1
	if az == 0 {
		goto z
	}
	i = D
	j = E
A:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(F == H) != 0 {
		goto B
	}
	d = i
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		w = e
		x = 0
		goto a
	}
	N = L
	goto u
v:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = ap
	D = aq
	E = ar
	goto w
E:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	L = 0
	goto b
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto y
z:
	G = g >> 31
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	i = aA
	j = G ^ g - G
	goto A
B:
	r = 1
	m.StepsLeft = b - 1
	aC = Fn1529(m, i, r, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == r {
		goto E
	}
	d = aC
	goto C
D:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&16384 != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = j
	J = s
	K = 1
G:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = K
	if g < 0 {
		goto H
	}
I:
	L = d
	goto b
F:
	I = s&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = I
	K = j
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -8193
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	k = f + 12
	goto l
m:
	m.StepsLeft = b - 1
	aS = Fn6165(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		w = k
		x = P
		goto a
	}
	l = aS
	goto n
o:
	if !(0 <= l) {
		aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
		v = aY
		goto p
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aV&4064 != 0 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = aW
K:
	aX = *(*int32)(unsafe.Add(a, uint32(Q+l<<2)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aX
J:
	Q = c + 16
	goto K
q:
	m.StepsLeft = b - 1
	Fn6166(m, c, v)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = v
		x = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6299(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, H, I, J, K, g, L, N, O, c, e, s, P, Q, R int32
	var S, T, U, V, q, W, d, X, Y, t, u, v, h, i, Z, r int32
	var w, aa, x, ab, ac, ad, y, ae, z, A, j, k, af, B, ag, ah int32
	var C, D, E, ai, aj, ak, al, am, an, l, ao, ap, aq int32
	var ar, f, as, n, at, o, F int64
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l1
	e = p
	s = p
	f = 0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	q = p
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	v = l0
	h = e
	i = d
	n = f
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(q == x) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	j = h
	k = i
	o = n
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = L
	e = O
	s = N
	f = ar
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	q = V
	goto f
g:
	d = s
	goto h
i:
	if d != 0 {
		j = e
		k = d
		o = f
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		o = f
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		j = e
		k = d
		o = f
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	u = t & -2
	v = u
	h = t
	i = u
	n = as
	goto j
k:
	r = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18005248 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if w != 0 {
		r = w
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, i, 18005248)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = h
		D = i
		F = n
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = c + 20
	if h&1 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae
w:
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	if at == n {
		goto x
	}
	A = 0
y:
	m.StepsLeft = b
	return A
v:
	z = y
	goto w
x:
	A = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16781987)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		C = j
		D = k
		F = o
		E = B
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6380(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, E, F, c, G, H, I, J, K, L, N int32
	var d, O, k, P, Q, R, S, T, U, V, e, W, X, Y, Z, aa int32
	var ab, ac, l, ad, ae, f, af, n, ag, ah, ai, aj, ak, al, am, o int32
	var an, ao, ap, aq, ar, as, at, p, au, av, q, g, aw, ax, ay, az int32
	var aA, aB, aC, aD, h, aE, aF, aG, aH, aI, aJ, aK, r, aL, s, aM int32
	var i, aN, t, aO, aP, aQ, aR, aS, aT, aU, u, aV, aW, aX, aY, aZ int32
	var v, a0, a1, w, x, a2, a3, a4, a5, a6, y, a7, a8, a9, ba, bb int32
	_ = ag
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	d = j
f:
	O = m.G1
	k = 0
	if base.B2i32(O == k)|base.B2i32(d == k) != 0 {
		goto g
	}
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	g = c
j:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + y
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + y
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto f
g:
	P = m.G1
	if P == 2 {
		goto n
	}
	e = c
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	l = j
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	f = e
s:
	af = m.G1
	n = 0
	if base.B2i32(af == n)|base.B2i32(l == n) != 0 {
		goto t
	}
b:
	as = m.G1
	if as == 1 {
		w = c
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto o
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + o
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + o
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(e+180)))
	f = ae
	goto s
t:
	m.StepsLeft = b - 1
	ag = Fn1402(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto u
	}
	goto b
i:
	p = c + 160
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	av = au&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(av)
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(q+76))) = 17
	g = q
	goto j
k:
	ax = m.G1
	if ax == 2 {
		goto v
	}
	h = g
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	r = 0
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	i = h
A:
	aN = m.G1
	t = 0
	if base.B2i32(aN == t)|base.B2i32(r == t) != 0 {
		goto B
	}
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
E:
	v = 1
	a0 = m.G1
	if a0 == v {
		w = g
		x = v
		goto a
	}
	goto l
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto w
F:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + u
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = i
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + u
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	r = aK
	goto y
z:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = 8
	aM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	i = aM
	goto A
B:
	m.StepsLeft = b - 1
	Fn7931(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6532(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aq, ar, as, at, au, w, av, aw, ax, ay, d, H, I, J, az int32
	var aA, aB, aC, aD, aE, aF, f, aG, W, g, aH, aI, aJ, aK, aL, h int32
	var aM, aN, aO, aP, aQ, c, i, j, X, Y, aR, aS, aT, aU, aV, aW int32
	var aX, x, aY, aZ, Z, e, k, a0, a1, aa, ab, K, l, n, a2, y int32
	var L, N, a3, ac, a4, a5, ad, a6, ae, a7, z, a8, o, p, q, a9 int32
	var af, ba, bb, ag, ah, ai, bc, bd, be, O, bf, bg, bh, P, Q, R int32
	var S, bi, bj, bk, bl, bm, bn, r, bo, bp, bq, aj, br, T, bs, ak int32
	var al, s, U, t, bt, u, bu, bv, bw, am, bx, an, by, A, bz, bA int32
	var bB, ao, bC, V, bD, bE, bF, bG, bH, ap, B, C, D, E, F, bI int32
	var bJ, bK, bL, bM, bN, G, bO, bP, bQ int32
	_ = bE
	v = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	f = v
i:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(f == W) != 0 {
		goto j
	}
	T = H
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	s = T
	U = I
	t = J
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	u = U
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	an = d
s:
	by = m.G1
	if by == 0 {
		goto a
	}
	A = an
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ao = A
v:
	bC = m.G1
	if bC == 0 {
		goto a
	}
	V = ao
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
a:
	bG = m.G1
	if bG == 0 {
		goto y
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
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = av
	H = ay
	I = aw
	J = ax
	goto g
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = F
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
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
	f = aF
	goto i
j:
	g = 0
	aH = m.G1
	if aH == 2 {
		goto z
	}
	c = d
	i = g
	j = g
	X = g
	Y = g
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	x = g
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	e = X
	k = Y
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	K = i
	l = j
	n = e
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	N = K
I:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(x == ac) != 0 {
		goto J
	}
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	ad = N
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	o = ad
	p = l
	q = n
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	ag = o
	ah = p
	ai = q
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	O = ag
T:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	T = aj
	goto k
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = aM
	i = aN
	j = aQ
	X = aO
	Y = aP
	goto A
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = S
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	aj = 0
	goto e
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	x = aX
	goto C
D:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	e = base.B2i32(c == 0)
	k = Z
	goto E
F:
	if e != 0 {
		o = i
		p = j
		q = e
		goto c
	}
	if c&3 != 0 {
		o = i
		p = j
		q = e
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 12 {
		o = i
		p = j
		q = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = aa & -2
	K = ab
	l = aa
	n = ab
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18006512 {
		ad = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, n, 18006512)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		P = N
		Q = l
		R = n
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ae = c + 20
	if l&1 == 0 {
		goto Y
	}
	z = ae
Z:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a8&14336 == 6144 {
		ag = z
		ah = l
		ai = n
		goto R
	}
	m.G0 = k + 16
	aj = z
	goto e
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = a7
	goto Z
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		P = o
		Q = p
		R = q
		S = af
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bd = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	be = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	O = bd
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16957079, k)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = O
		Q = ah
		R = ai
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ak = T + 28
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	s = ak
	U = al
	t = al & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(U)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		V = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn6489(m, d)
	a = m.M
	b = m.StepsLeft
	am = 1
	bx = m.G1
	if bx == am {
		B = d
		C = s
		D = u
		E = t
		F = am
		goto b
	}
	an = bw
	goto s
u:
	m.StepsLeft = b - 1
	bA = Fn6506(m, A)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		B = A
		C = s
		D = u
		E = t
		F = 2
		goto b
	}
	ao = bA
	goto v
x:
	m.StepsLeft = b - 1
	bE = Fn6507(m, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = V
		C = s
		D = u
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ap = 1
	m.StepsLeft = b
	return bH<<(uint(ap)%32)&126 | ap
}
func Fn6533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18006512 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, o, 18006512)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bb = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16957079, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn6489(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn6506(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn6507(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>22)&126 | 1
}
func Fn6534(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18006512 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, o, 18006512)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bb = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16957079, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn6489(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn6506(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn6507(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>17)&62 | 1
}
func Fn6535(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18006512 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, o, 18006512)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bb = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16957079, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn6489(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn6506(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn6507(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>12)&62 | 1
}
func Fn6536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18006512 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, o, 18006512)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bb = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16957079, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn6489(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn6506(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn6507(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>8)&30 | 1
}
func Fn6537(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18006512 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, o, 18006512)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bb = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16957079, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn6489(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn6506(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn6507(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b
	return bE
}
func Fn6560(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, az, aA, aB, aC, aD, D, aE, aF, aG, u, E, F, aH, aI, aJ int32
	var aK, aL, aM, aN, G, aO, Y, f, aP, aQ, aR, aS, aT, g, aU, aV int32
	var aW, aX, aY, c, h, i, Z, aa, aZ, a0, a1, a2, a3, a4, a5, v int32
	var a6, a7, ab, d, j, a8, a9, ac, ad, H, k, l, ba, w, I, J int32
	var bb, ae, bc, bd, af, be, ag, bf, x, bg, n, o, p, bh, ah, bi int32
	var bj, ai, aj, ak, bk, bl, bm, K, bn, bo, bp, L, N, O, P, bq int32
	var br, bs, bt, bu, bv, q, bw, bx, by, al, bz, e, bA, bB, Q, bC int32
	var R, bD, bE, bF, bG, bH, r, bI, bJ, bK, bL, bM, S, T, y, am int32
	var an, bN, bO, bP, bQ, bR, bS, bT, ao, bU, bV, U, ap, bW, bX, bY int32
	var V, W, bZ, aq, b0, b1, ar, b2, b3, b4, b5, b6, b7, b8, s, b9 int32
	var ca, cb, as, at, cc, z, cd, A, au, ce, cf, B, av, cg, ch, ci int32
	var cj, t, aw, ax, ay, ck, cl, cm, cn, co, cp, X, cq, cr, cs int32
	var ct, cu, cv, cw int64
	C = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	u = l0
	E = C
	F = C
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	G = C
i:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(G == Y) != 0 {
		goto j
	}
	e = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	Q = u
m:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(G == 1) != 0 {
		goto n
	}
	z = F
o:
	cd = m.G1
	if cd == 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = aE
	E = aG
	F = aF
	goto g
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ay
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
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
	G = aN
	goto i
j:
	f = 0
	aP = m.G1
	if aP == 2 {
		goto q
	}
	c = u
	h = f
	i = f
	Z = f
	aa = f
r:
	aZ = m.G1
	if aZ == 2 {
		goto s
	}
	v = f
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	d = Z
	j = aa
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	H = h
	k = i
	l = d
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	J = H
z:
	bb = m.G1
	ae = 0
	if base.B2i32(bb == ae)|base.B2i32(v == ae) != 0 {
		goto A
	}
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	af = J
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	n = af
	o = k
	p = l
a:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(v == 1) != 0 {
		goto F
	}
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	ai = n
	aj = o
	ak = p
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	K = ai
K:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(v == 2) != 0 {
		goto L
	}
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		aw = u
		ax = E
		ay = 0
		goto c
	}
	e = al
	goto k
q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aU
	h = aV
	i = aY
	Z = aW
	aa = aX
	goto r
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = P
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	al = 0
	goto d
s:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	v = a5
	goto t
u:
	a7 = m.G0
	ab = a7 - 16
	m.G0 = ab
	d = base.B2i32(c == 0)
	j = ab
	goto v
w:
	if d != 0 {
		n = h
		o = i
		p = d
		goto a
	}
	if c&3 != 0 {
		n = h
		o = i
		p = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		n = h
		o = i
		p = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	H = ad
	k = ac
	l = ad
	goto x
y:
	w = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18006512 {
		af = w
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto O
	}
	J = I
	goto z
A:
	m.StepsLeft = b - 1
	Fn2295(m, l, 18006512)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		L = J
		N = k
		O = l
		P = 0
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ag = c + 20
	if k&1 == 0 {
		goto P
	}
	x = ag
Q:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(x+28))))
	if bg&14336 == 6144 {
		ai = x
		aj = k
		ak = l
		goto I
	}
	m.G0 = j + 16
	al = x
	goto d
P:
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = bf
	goto Q
F:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16858794)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bi = m.G1
	if bi == ah {
		L = n
		N = o
		O = p
		P = ah
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	bm = Fn4331(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	K = bl
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, K, 16957079, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		L = K
		N = aj
		O = ak
		P = 2
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = *(*int32)(unsafe.Add(a, _consts[51]))
	Q = bB
	goto m
n:
	R = 0
	bD = m.G1
	if bD == 2 {
		goto R
	}
	S = Q
	T = 32
	y = 18006512
	am = R
	an = R
S:
	bN = m.G1
	if bN == 2 {
		goto T
	}
	ao = R
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	V = am
	W = an
W:
	bZ = m.G1
	aq = 0
	if base.B2i32(bZ == aq)|base.B2i32(ao == aq) != 0 {
		goto X
	}
	ar = y
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	cc = m.G1
	if cc == at {
		aw = Q
		ax = e
		ay = at
		goto c
	}
	z = as
	goto o
R:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	S = bI
	T = bJ
	y = bK
	am = bM
	an = bL
	goto S
aa:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	as = 0
	goto e
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto U
V:
	bV = m.G0
	U = bV - 16
	m.G0 = U
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	bW = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	V = bY
	W = U
	goto W
X:
	m.StepsLeft = b - 1
	b0 = Fn2750(m, V, S, T, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto aa
	}
	ar = b0
	goto Y
Z:
	m.G0 = W + 16
	as = ar
	goto e
p:
	A = z + 20
	au = z + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ce&1 == 0 {
		goto ab
	}
	B = A
ac:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	*(*int32)(unsafe.Add(a, uint32(B+20))) = 2
	av = B + 28
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	ch = cg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ci&1 == 0 {
		goto ad
	}
	t = A
ae:
	ct = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cw
	m.StepsLeft = b
	return z
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	B = cf
	goto ac
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	t = cj
	goto ae
}
func Fn6643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, E, F, G, H, e, I, J, K, L, N, f, o, c, x int32
	var y, O, P, Q, R, S, T, U, i, V, W, j, X, k, p, g int32
	var Y, z, Z, aa, l, ab, A, ac, ad, B, ae, d, af, q, ag, ah int32
	var ai, r, s, C, aj, ak, al, t, u, v, w, am, an, ao, ap, aq int32
	var ar, h, as, at, au int32
	n = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	o = l1
	c = l2
	x = n
	y = n
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	i = n
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	k = o
	p = x
	g = y
g:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(i == z) != 0 {
		goto h
	}
	l = k
i:
	ab = m.G1
	if l != 0 {
		goto j
	}
	A = 1
k:
	if A != 0 {
		goto l
	}
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = I
	o = N
	c = J
	x = K
	y = L
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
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
	i = U
	goto e
f:
	W = m.G0
	j = W - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	k = X
	p = j
	g = j + 12
	goto g
h:
	m.StepsLeft = b - 1
	Z = Fn5738(m, k, f, g)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		t = k
		u = c
		v = g
		w = 0
		goto a
	}
	l = Z
	goto i
j:
	A = ab
	goto k
l:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	d = l
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	r = d
	s = c
	C = g
r:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	goto m
o:
	m.StepsLeft = b - 1
	ad = Fn2867(m, 8)
	a = m.M
	b = m.StepsLeft
	B = 1
	ae = m.G1
	if ae == B {
		t = l
		u = c
		v = g
		w = B
		goto a
	}
	d = ad
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	q = c + 8
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = ah
	s = ai
	C = q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5745(m, r, f, s)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		t = r
		u = s
		v = C
		w = 2
		goto a
	}
	goto t
n:
	m.G0 = p + 16
	m.StepsLeft = b
	return 0
}
func Fn6690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, aF, P, h, z, Q, R, S, e, T, U, V, W, X int32
	var Y, Z, t, aa, ab, aG, ac, aH, A, j, ad, ae, aI, B, u, v int32
	var i, af, ag, ah, f, aJ, k, ai, C, D, aj, ak, al, am, E, F int32
	var l, w, n, G, o, an, H, ao, I, g, c, p, ap, d, q, aq int32
	var ar, r, x, as, at, au int32
	var s, av, aw, aK, ax, aL, y, ay, aM, az, aN, aA, J, aB, aC, aO int64
	var aD, aE, K int64
	_ = aJ
	L = 0
	N = l1 & 3
	if N != 0 {
		goto i
	}
	i = l0
j:
	af = int32(uint32(l1) >> 2)
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[52]))
	if ag != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	f = Fn8127(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto n
	}
	if i != 0 {
		at = i
		goto d
	}
a:
	au = 0
o:
	m.StepsLeft = b
	return au
i:
	O = 0
	aF = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[53])))
	P = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h <= P {
		goto p
	}
	z = h
q:
	Q = z & 3
	R = l0 + 20
	s = base.I64_extend_i32_s(aF)
	av = base.I64_extend_i32_s(O)
	if 4 <= h {
		goto r
	}
	Z = R
	aB = av
s:
	t = Z
	aa = Q
	aC = aB
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	aD = aO*s + aC
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(aD)
	aE = int64(uint64(aD) >> 32)
	ab = aa - 1
	if ab != 0 {
		t = t + 4
		aa = ab
		aC = aE
		goto t
	}
	K = aE
u:
	if K == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < aG {
		goto w
	}
	ac = 4
	aH = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	A = aH + 1
	m.StepsLeft = b - 1
	j = Fn8127(m, int32(int64(ac<<(uint(A)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto x
	}
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(j+ad))) = int32(1) << (uint(A) % 32)
	*(*int32)(unsafe.Add(a, uint32(j+4))) = A
	ae = j + 12
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = aI<<2 + ad
	if B == 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	base.MemoryCopy(m, ae, l0+12, B)
e:
	m.StepsLeft = b - 1
	Fn8128(m, l0)
	a = m.M
	b = m.StepsLeft
	u = j
y:
	*(*uint32)(unsafe.Add(a, uint32(u+h<<2+20))) = uint32(K)
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h + 1
	v = u
f:
	if v == 0 {
		au = O
		goto o
	}
	i = v
	goto j
p:
	z = P
	goto q
r:
	S = z & 2147483644
	e = R
	aw = av
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ax = aK*s + aw
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ax)
	T = 4
	U = e + T
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	y = 32
	ay = aL*s + int64(uint64(ax)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(ay)
	V = e + 8
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	az = aM*s + int64(uint64(ay)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(az)
	W = e + 12
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	aA = aN*s + int64(uint64(az)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(aA)
	J = int64(uint64(aA) >> (uint(y) % 64))
	X = e + 16
	Y = S - T
	if Y != 0 {
		S = Y
		e = X
		aw = J
		goto z
	}
	if Q == 0 {
		K = J
		goto u
	}
	Z = X
	aB = J
	goto s
v:
	v = l0
	goto f
w:
	u = l0
	goto y
x:
	m.StepsLeft = b - 1
	Fn8128(m, l0)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
k:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn8128(m, at)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	E = i
	l = i
	n = aj
	o = al
	H = ak
	I = af
	am = E
	F = l
	w = n
	G = o
	an = H
	ao = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto A
	}
	g = F
	c = w
	p = ao
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p&1 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ap = Fn6691(m, g, c)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto C
	}
D:
	if ap == 0 {
		goto a
	}
	d = ap
E:
	q = int32(uint32(p) >> 1)
	if q == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != 0 {
		g = d
		c = aq
		p = q
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		g = d
		c = ar
		p = q
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn6691(m, c, c)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto G
	}
	if d == 0 {
		goto a
	}
	at = d
	goto d
c:
	aj = C
	ak = D
	al = 1
	goto g
l:
	C = ag
	D = L
	goto c
m:
	C = ah
	D = L
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 2684354560001
	aJ = 18652224
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	if k != 0 {
		goto H
	}
	ai = f
I:
	*(*int32)(unsafe.Add(a, _consts[52])) = ai
	if k == 0 {
		C = f
		D = k
		goto c
	}
	aj = f
	ak = k
	al = 0
	goto g
H:
	ai = k
	goto I
A:
	m.StepsLeft = b - 1
	Fn8128(m, w)
	a = m.M
	b = m.StepsLeft
	l = am
	n = an
	o = 1
	F = l
	w = n
	G = o
	goto h
J:
	E = d
	l = d
	n = r
	o = 0
	H = x
	I = q
	am = E
	F = l
	w = n
	G = o
	an = H
	ao = I
	goto h
B:
	d = g
	goto E
C:
	m.StepsLeft = b - 1
	Fn8128(m, g)
	a = m.M
	b = m.StepsLeft
	goto D
F:
	m.StepsLeft = b
	return d
G:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto K
	}
	as = r
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if x != 0 {
		goto J
	}
	g = d
	c = r
	p = q
	goto b
K:
	as = x
	goto L
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, N, O, P, Q, h, R, S, T, U, c, d, g, t, V int32
	var W, X, Y, Z, aa, ab, j, ac, ad, u, v, f, w, k, e, ae int32
	var x, af, ag, y, ah, l, ai, aj, ak, n, al, z, A, B, C, am int32
	var o, an, p, D, E, ao, F, q, G, ap, aq, ar, as, at, H, au int32
	var r, av, I, aw, ax, J, K, ay, az, aA, aB, aC, aD, i, aE, aF int32
	var aG int32
	s = 0
	L = m.G1
	if L == 2 {
		goto h
	}
	c = l0
	d = l1
	g = l2
	t = s
i:
	V = m.G1
	if V == 2 {
		goto j
	}
	j = s
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	k = d
	e = t
m:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(j == x) != 0 {
		goto n
	}
	y = c
o:
	ah = m.G1
	if ah != 0 {
		goto p
	}
	l = base.B2i32(e == 0)
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
b:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = R
	d = S
	g = T
	t = U
	goto i
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = K
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
j:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto k
l:
	if d == 0 {
		goto v
	}
	if d&3 != 0 {
		goto w
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ad&1 != 0 {
		goto x
	}
	u = 18
	if c == 0 {
		f = u
		goto a
	}
	if base.B2i32(c&14 == 2)&base.B2i32(174 < uint32(c)) != 0 {
		f = u
		goto a
	}
	if base.B2i32(c&14 == 12)&base.B2i32(174 < uint32(c)) != 0 {
		goto y
	}
	v = d
z:
	f = v
a:
	if g != 0 {
		goto A
	}
	w = 0
B:
	k = w
	e = f
	goto m
v:
	f = d
	goto a
w:
	f = d
	goto a
x:
	f = d
	goto a
y:
	v = 18
	goto z
A:
	w = g + 12
	goto B
n:
	m.StepsLeft = b - 1
	af = Fn5741(m, k, c, e)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		J = c
		K = 0
		goto c
	}
	y = af
	goto o
p:
	l = y
	goto q
r:
	if l != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aj&1 != 0 {
		goto d
	}
	ak = m.G0
	n = ak - 16
	m.G0 = n
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	if z != 0 {
		o = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if C == B {
		o = B
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(C+12)))
	o = am
e:
	an = *(*int32)(unsafe.Add(a, uint32(al+44)))
	m.G0 = n + 16
	if base.B2i32(an == o) == 0 {
		goto d
	}
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[25]))
	E = D + 584
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if ao == p {
		r = p
		goto f
	}
	F = 0
	q = F
	G = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ap == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D+580)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+q)))
	as = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	at = *(*int32)(unsafe.Add(a, uint32(as+36)))
	if ar == at {
		goto g
	}
	H = G + 1
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(H) < uint32(au) {
		q = q + 12
		G = H
		goto C
	}
	r = p
f:
	if r != 0 {
		goto b
	}
d:
	goto s
D:
	r = 1
	goto f
g:
	goto D
t:
	m.StepsLeft = b - 1
	Fn2743(m, g, e)
	a = m.M
	b = m.StepsLeft
	I = 1
	aw = m.G1
	if aw == I {
		J = l
		K = I
		goto c
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, D, E, F, G, H, f, I, J, K, L, b, e, g, q, N int32
	var O, P, Q, R, S, T, j, U, V, r, d, s, W, X, Y, Z int32
	var k, l, t, u, aa, ab, ac, ad, n, v, w, ae, af, x, ag, y int32
	var z, ah, ai, aj, o, ak, p, al, am, A, B, an, ao, ap, aq, ar int32
	var as, h, at, au, av int32
	var C, aw int64
	i = 0
	D = m.G1
	if D == 2 {
		goto e
	}
	b = l0
	e = l1
	g = l2
	q = i
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	j = i
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	d = q
	s = i
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(j == y) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto b
	}
c:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	o = e
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
b:
	am = m.G1
	if am == 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = I
	e = J
	g = K
	q = L
	goto f
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = c
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	j = T
	goto h
i:
	V = m.G0
	r = V - 16
	m.G0 = r
	d = r
	s = base.B2i32(b == 0)
	goto j
k:
	if s != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&30 != 2 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b+80)))
	if C == 0 {
		goto t
	}
	ad = m.G0
	n = ad - 16
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	if v != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	ae = *(*int32)(unsafe.Add(a, uint32(w+28)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	x = af
v:
	aw = *(*int64)(unsafe.Add(a, uint32(x+8)))
	m.G0 = n + 16
	if base.B2i32(C == aw) == 0 {
		goto c
	}
a:
	goto l
t:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	if Y != 0 {
		goto a
	}
	Z = m.G0
	k = 16
	l = Z - k
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(u+k)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	m.G0 = l + k
	if ac == aa {
		goto a
	}
	goto c
u:
	x = v
	goto v
m:
	z = 1
	m.StepsLeft = c - 1
	Fn6767(m, b, e, g, z)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == z {
		A = e
		B = 0
		goto d
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	o = d + 4
	goto p
q:
	p = 1
	m.StepsLeft = c - 1
	Fn6767(m, b, 3924, o, p)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == p {
		A = o
		B = p
		goto d
	}
	goto b
r:
	m.G0 = d + 16
	goto s
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, r, k, c, W int32
	var X, a4, a5, a6, a7, a8, a9, ba, s, bb, bc, Y, Z, t, e, l int32
	var bd, u, aa, be, bf, v, w, n, ab, ac, ad, ae, af, x, ag, ah int32
	var ai, y, aj, z, ak, al, bg, A, bh, am, bi, an, bj, ao, bk, bl int32
	var d, bm, B, ap, bn, bo, g, C, o, aq, ar, D, as, at, E, F int32
	var G, au, av, aw, H, I, J, ax, ay, az, aA, bp, aB, bq, aC, br int32
	var K, L, bs, aD, bt, bu, p, N, bv, aE, bw, bx, h, O, q, aF int32
	var aG, P, aH, aI, Q, R, S, aJ, aK, aL, T, U, V, aM, aN, aO int32
	var by, aP, bz, aQ, bA, bB, aR, aS, aT, bC, bD, bE, bF, bG, bH, i int32
	var bI, bJ, bK int32
	j = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	r = l0
	k = l1
	c = l2
	W = j
	X = j
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	s = j
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	t = j
	e = W
	l = X
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	am = t
m:
	bi = m.G1
	if am != 0 {
		goto n
	}
	an = 1
o:
	if an != 0 {
		goto p
	}
	p = c
	N = e
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
a:
	bB = m.G1
	if bB == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = aZ
	k = a0
	c = a1
	W = a2
	X = a3
	goto g
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aT
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	s = ba
	goto i
j:
	bc = m.G0
	Y = bc - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k+24)))
	t = base.B2i32(Z == 0)
	e = Z
	l = Y
	goto k
l:
	if t != 0 {
		goto a
	}
	u = 0
	aa = e + 20
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if be&1 == u {
		goto u
	}
	v = aa
v:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w <= 0 {
		A = u
		goto c
	}
	if 174 < uint32(c) {
		goto w
	}
	n = c
x:
	ab = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ac = 2
	ad = ab + w<<(uint(ac)%32)
	ae = 1
	af = w - ae
	x = n & af
	ag = *(*int32)(unsafe.Add(a, uint32(ad+x<<(uint(ac)%32))))
	if n != int32(uint32(ag)>>(uint(ae)%32)) {
		goto y
	}
	al = x
z:
	bg = *(*int32)(unsafe.Add(a, uint32(ab+al<<2)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bg
	A = 1
c:
	if A == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
	am = bh
	goto m
u:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = bf
	goto v
w:
	n = int32(uint32(c) >> 4)
	goto x
y:
	ah = x
	ai = ag
	y = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai&1 == 0 {
		A = u
		goto c
	}
	aj = 1
	z = (ah + y) & af
	ak = *(*int32)(unsafe.Add(a, uint32(ad+z<<2)))
	if n != int32(uint32(ak)>>(uint(aj)%32)) {
		ah = z
		ai = ak
		y = y + aj
		goto A
	}
	al = z
	goto z
n:
	an = bi
	goto o
p:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(s == ao) != 0 {
		goto B
	}
	d = e
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	L = c
E:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
G:
	bu = m.G1
	if bu == 0 {
		goto a
	}
	p = L
	N = d
	goto q
B:
	m.StepsLeft = b - 1
	bk = Fn6271(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aR = c
		aS = e
		aT = 0
		goto b
	}
	d = bk
	goto C
D:
	B = 0
	ap = d + 20
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bn&1 == B {
		goto H
	}
	g = ap
I:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C <= 0 {
		K = B
		goto d
	}
	if 174 < uint32(c) {
		goto J
	}
	o = c
K:
	aq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ar = 2
	D = aq + C<<(uint(ar)%32)
	as = 1
	at = C - as
	E = o & at
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<(uint(ar)%32))))
	if o != int32(uint32(F)>>(uint(as)%32)) {
		goto L
	}
	J = E
	ax = F
M:
	ay = D + J<<2
	az = 1
	if ax&az == 0 {
		goto N
	}
O:
	aB = g + 4
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq - aC
	*(*int32)(unsafe.Add(a, uint32(aq+J<<2))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = br & aC
	K = az
d:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	L = K
	goto E
H:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = bo
	goto I
J:
	o = int32(uint32(c) >> 4)
	goto K
L:
	G = 1
	au = E
	av = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av&1 == 0 {
		K = B
		goto d
	}
	aw = 1
	H = (G + au) & at
	I = *(*int32)(unsafe.Add(a, uint32(D+H<<2)))
	if o != int32(uint32(I)>>(uint(aw)%32)) {
		G = G + aw
		au = H
		av = I
		goto P
	}
	J = H
	ax = I
	goto M
N:
	aA = g + 8
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp - 1
	goto O
F:
	m.StepsLeft = b - 1
	Fn2743(m, r, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		aR = L
		aS = d
		aT = aD
		goto b
	}
	goto G
r:
	aE = N + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bw&1 == 0 {
		goto Q
	}
	h = aE
R:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O <= 0 {
		goto e
	}
	if 174 < uint32(p) {
		goto S
	}
	q = p
T:
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aG = 2
	P = aF + O<<(uint(aG)%32)
	aH = 1
	aI = O - aH
	Q = q & aI
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<(uint(aG)%32))))
	if q != int32(uint32(R)>>(uint(aH)%32)) {
		goto U
	}
	V = Q
	aM = R
V:
	aN = P + V<<2
	if aM&1 == 0 {
		goto W
	}
X:
	aP = h + 4
	bz = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bz - aQ
	*(*int32)(unsafe.Add(a, uint32(aF+V<<2))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & aQ
e:
	goto a
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = bx
	goto R
S:
	q = int32(uint32(p) >> 4)
	goto T
U:
	S = 1
	aJ = Q
	aK = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&1 == 0 {
		goto e
	}
	aL = 1
	T = (S + aJ) & aI
	U = *(*int32)(unsafe.Add(a, uint32(P+T<<2)))
	if q != int32(uint32(U)>>(uint(aL)%32)) {
		S = S + aL
		aJ = T
		aK = U
		goto Y
	}
	V = T
	aM = U
	goto V
W:
	aO = h + 8
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = by - 1
	goto X
s:
	m.G0 = l + 16
	goto t
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, h, I, J, K, L, i, j, k, r, N int32
	var d, O, P, Q, R, S, T, U, n, V, s, t, W, X, c, Y int32
	var o, Z, u, aa, p, e, ab, ac, ad, v, ae, f, af, w, ag, x int32
	var ah, y, g, ai, z, A, B, C, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar int32
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	i = l0
	j = l1
	k = l2
	r = q
e:
	N = m.G1
	if N != 0 {
		goto f
	}
	d = 0
g:
	O = m.G1
	if O == 2 {
		goto h
	}
	n = q
i:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(n == s) != 0 {
		goto j
	}
	c = j
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	o = base.B2i32(c == 0)
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	p = o
	e = d
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
q:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	f = e
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	x = f
u:
	ah = m.G1
	if ah != 0 {
		goto v
	}
	y = c
w:
	g = y
a:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = I
	j = L
	k = J
	r = K
	goto e
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return 0
f:
	d = r
	goto g
h:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	n = U
	goto i
j:
	t = 0
	m.StepsLeft = b - 1
	W = Fn6943(m, i, j, k, t)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = i
		A = j
		B = d
		C = t
		goto b
	}
	c = W
	goto k
l:
	o = i
	goto m
n:
	if o != 0 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if u == 0 {
		g = d
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	p = aa&15 - 7
	e = 0
	goto o
p:
	switch p {
	case 0:
		g = e
		goto a
	default:
		x = e
		goto u
	case 4:
	}
	goto q
r:
	m.StepsLeft = b - 1
	ad = Fn6990(m, 2, c, k)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		z = p
		A = c
		B = e
		C = v
		goto b
	}
	f = ad
	goto s
t:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag&15 != 7 {
		g = f
		goto a
	}
c:
	m.StepsLeft = b
	return 0
v:
	y = x
	goto w
x:
	m.StepsLeft = b
	return g
}
func Fn7010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, j, p, h, D int32
	var E, aj, ak, al, am, an, ao, ap, k, aq, ar, F, l, e, as, G int32
	var f, c, H, at, au, n, av, I, aw, ax, d, ay, az, J, aA, aB int32
	var K, q, L, N, O, P, Q, aC, R, S, T, aD, aE, r, aF, U int32
	var aG, aH, aI, aJ, aK, s, aL, aM, aN, t, u, v, aO, aP, aQ, aR int32
	var aS, aT, aU, w, aV, V, aW, aX, x, aY, W, aZ, a0, X, Y, a1 int32
	var a2, a3, a4, a5, a6, y, a7, a8, a9, ba, bb, z, A, B, C, bc int32
	var bd, be, bf, bg, bh, i, bi, bj, bk int32
	o = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	j = l0
	p = l1
	h = l2
	D = o
	E = o
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = o
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	l = D
	e = E
h:
	as = m.G1
	if l != 0 {
		goto i
	}
	G = 1
j:
	if G != 0 {
		goto k
	}
	O = j
	P = p
	Q = l
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	R = O
	S = P
	T = Q
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	r = R
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ae
	p = ai
	h = af
	D = ag
	E = ah
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
	return 0
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto f
g:
	ar = m.G0
	F = ar - 16
	m.G0 = F
	l = base.B2i32(j <= 0)
	e = F
	goto h
i:
	G = as
	goto j
k:
	f = j
	c = p
	H = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = m.G1
	if at == 0 {
		goto u
	}
	n = H
v:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(k == I) != 0 {
		goto w
	}
	d = n
x:
	ay = m.G1
	if ay|d == 0 {
		R = f
		S = c
		T = d
		goto n
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	L = f
	N = c
B:
	O = L
	P = N
	Q = d
	goto l
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	n = e + 12
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn6230(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		z = f
		A = c
		B = n
		C = 0
		goto a
	}
	d = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn6994(m, h, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aA = m.G1
	if aA == J {
		z = f
		A = c
		B = d
		C = J
		goto a
	}
	goto z
A:
	K = c + 4
	q = f - 1
	if q != 0 {
		f = q
		c = K
		H = d
		goto t
	}
	L = q
	N = K
	goto B
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
o:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = aE
	goto p
q:
	U = 0
	aG = m.G1
	if aG == 2 {
		goto C
	}
	t = h
	u = r
	v = U
D:
	aO = m.G1
	if aO == 2 {
		goto E
	}
	w = U
F:
	aV = m.G1
	V = 0
	if base.B2i32(aV == V)|base.B2i32(w == V) != 0 {
		goto G
	}
	x = v
H:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(w == 1) != 0 {
		goto I
	}
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 1 {
		z = r
		A = S
		B = T
		C = 2
		goto a
	}
	goto r
C:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aL
	u = aN
	v = aM
	goto D
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	goto L
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = aU
	goto F
G:
	m.StepsLeft = b - 1
	aW = Fn5812(m, 16810355)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		X = v
		Y = 0
		goto b
	}
	x = aW
	goto H
I:
	m.StepsLeft = b - 1
	Fn2397(m, x, t, u)
	a = m.M
	b = m.StepsLeft
	W = 1
	aZ = m.G1
	if aZ == W {
		X = x
		Y = W
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, am, an, ao, ap, aq, k, ar, as, at, au, av, o, v, l, O int32
	var P, aw, ax, ay, az, aA, aB, aC, p, aD, aE, Q, q, f, aF, R int32
	var g, d, S, aG, aH, r, aI, T, aJ, aK, e, aL, aM, U, aN, aO int32
	var V, w, W, X, Y, Z, aa, aP, ab, ac, ad, aQ, aR, x, aS, y int32
	var aT, aU, aV, aW, aX, z, aY, aZ, a0, c, A, ae, a1, a2, a3, a4 int32
	var a5, a6, a7, s, a8, af, h, ag, a9, B, ba, ah, ai, C, bb, aj int32
	var bc, bd, t, be, i, j, bf, bg, ak, bh, al, D, E, bi, bj, bk int32
	var F, G, H, bl, bm, bn, bo, bp, bq, I, br, bs, bt, bu, bv, J int32
	var K, L, N, bw, bx, by, bz, bA, bB, n, bC, bD, bE int32
	u = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	o = l0
	v = l1
	l = l2
	O = u
	P = u
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	p = u
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	q = O
	f = P
i:
	aF = m.G1
	if q != 0 {
		goto j
	}
	R = 1
k:
	if R != 0 {
		goto l
	}
	Y = o
	Z = v
	aa = q
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	ab = Y
	ac = Z
	ad = aa
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	x = ab
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 2) != 0 {
		goto r
	}
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = ar
	v = av
	l = as
	O = at
	P = au
	goto e
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = N
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = b
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	p = aC
	goto g
h:
	aE = m.G0
	Q = aE - 16
	m.G0 = Q
	q = base.B2i32(o <= 0)
	f = Q
	goto i
j:
	R = aF
	goto k
l:
	g = o
	d = v
	S = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto v
	}
	r = S
w:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(p == T) != 0 {
		goto x
	}
	e = r
y:
	aL = m.G1
	if aL|e == 0 {
		ab = g
		ac = d
		ad = e
		goto o
	}
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	W = g
	X = d
C:
	Y = W
	Z = X
	aa = e
	goto m
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	r = f + 12
	goto w
x:
	m.StepsLeft = b - 1
	aJ = Fn6230(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = g
		K = d
		L = r
		N = 0
		goto b
	}
	e = aJ
	goto y
z:
	m.StepsLeft = b - 1
	Fn7000(m, l, e)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		J = g
		K = d
		L = e
		N = U
		goto b
	}
	goto A
B:
	V = d + 4
	w = g - 1
	if w != 0 {
		g = w
		d = V
		S = e
		goto u
	}
	W = w
	X = V
	goto C
n:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
p:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = aR
	goto q
r:
	y = 0
	aT = m.G1
	if aT == 2 {
		goto D
	}
	c = l
	A = x
	ae = y
E:
	a1 = m.G1
	if a1 == 2 {
		goto F
	}
	s = y
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	h = ae
	ag = y
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	C = h
K:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(s == aj) != 0 {
		goto L
	}
	t = C
M:
	be = m.G1
	if base.B2i32(be == 0)&base.B2i32(t != 10) != 0 {
		D = c
		E = t
		goto N
	}
	i = c
	j = t
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(s == 1) != 0 {
		goto O
	}
	al = j
P:
	D = i
	E = al
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(s == 2) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
T:
	bu = m.G1
	if bu == 1 {
		J = x
		K = ac
		L = ad
		N = 2
		goto b
	}
	goto s
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = aY
	A = a0
	ae = aZ
	goto E
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	goto T
F:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a7
	goto G
H:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	h = af
	ag = base.B2i32(af&8223 != 8194)
	goto I
J:
	if ag == 0 {
		goto U
	}
	if c == 0 {
		i = c
		j = h
		goto a
	}
	if c&3 != 0 {
		i = c
		j = h
		goto a
	}
	ai = base.B2i32(h&31 != 3)
	if h&31 != 3 {
		i = c
		j = ai
		goto a
	}
	C = ai
	goto K
U:
	B = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba&30 == 2 {
		goto V
	}
	ah = c
W:
	i = ah
	j = B
	goto a
V:
	ah = B
	goto W
L:
	m.StepsLeft = b - 1
	bc = Fn5810(m, 16942316, 41)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		F = c
		G = C
		H = 0
		goto c
	}
	t = bc
	goto M
O:
	m.StepsLeft = b - 1
	bg = Fn5810(m, 16942128, 40)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bh = m.G1
	if bh == ak {
		F = i
		G = j
		H = ak
		goto c
	}
	al = bg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2397(m, E, D, A)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		F = D
		G = E
		H = 2
		goto c
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, k int32
	var f, l, v, S, T, U, V, W, X, Y, n, Z, aa, c, o, i int32
	var p, g, ab, w, q, ac, x, y, ad, ae, r, af, z, s, t, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	k = l3
	f = l4
	l = l5
	v = u
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = u
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	p = k
	g = v
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	q = 0
	ac = m.G1
	if base.B2i32(ac == q)|base.B2i32(n == q) != 0 {
		goto j
	}
	x = q
k:
	if x != 0 {
		goto l
	}
	r = p
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	s = i
	t = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	k = O
	f = P
	l = Q
	v = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	i = base.B2i32(f == o)
	p = o
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn4687(m, f, l, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = p
		F = y
		goto a
	}
	r = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn7057(m, 3995, s, r, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = s
		D = t
		E = r
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn7056(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, G, H, I, J, K, c, L, N, O, P, Q, R, S, T, e int32
	var r, s, t, u, v, w, x, U, V, W, X, Y, Z, aa, y, ab int32
	var ac, z, h, A, ad, B, ae, C, af, ag, ah, i, ai, aj, D, g int32
	var j, k, l, n, o, p, q, ak, E, al, am, F, an, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	b = 0
	G = m.G1
	if G == 2 {
		goto a
	}
	e = l0
	r = b
	s = b
	t = b
	u = b
	v = b
	w = b
	x = b
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	y = b
d:
	ab = m.G1
	if ab == 0 {
		goto e
	}
	g = e
	j = r
	k = s
	l = t
	n = u
	o = v
	p = w
	q = x
f:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(y == E) != 0 {
		goto g
	}
	F = g
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 32
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = L
	r = T
	s = O
	t = N
	u = P
	v = Q
	w = R
	x = S
	goto b
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 32
	m.StepsLeft = f
	return 0
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = aa
	goto d
e:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	A = 12
	ad = *(*int32)(unsafe.Add(a, uint32(e+A)))
	B = 8
	ae = *(*int32)(unsafe.Add(a, uint32(e+B)))
	C = 4
	af = *(*int32)(unsafe.Add(a, uint32(e+C)))
	ag = *(*int32)(unsafe.Add(a, uint32(e+z)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(i+B)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+A)))
	if ag != 0 {
		goto k
	}
	D = 1
l:
	g = ah
	j = i
	k = D
	l = h
	n = aj
	o = ad
	p = ae
	q = af
	goto f
k:
	D = C
	goto l
g:
	m.StepsLeft = f - 1
	al = Fn7042(m, j, g, q, p, o, k, n)
	a = m.M
	f = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto j
	}
	F = al
	goto h
i:
	m.G0 = l + 16
	m.StepsLeft = f
	return F
}
func Fn7058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, f int32
	var k, l, u, S, T, U, V, W, X, Y, n, Z, aa, c, v, i int32
	var o, g, ab, w, p, ac, x, y, ad, ae, q, af, z, r, s, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	t = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	f = l4
	k = l5
	l = l6
	u = t
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = t
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	o = l
	g = u
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	p = 0
	ac = m.G1
	if base.B2i32(ac == p)|base.B2i32(n == p) != 0 {
		goto j
	}
	x = p
k:
	if x != 0 {
		goto l
	}
	q = o
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	r = i
	s = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	f = O
	k = P
	l = Q
	u = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	v = 0
	i = base.B2i32(f == v)
	o = v
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn4687(m, f, k, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = o
		F = y
		goto a
	}
	q = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	r = g + 8
	s = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn7057(m, 3995, r, q, s)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = r
		D = s
		E = q
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn7121(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ar, as, at, au, av, n, aw, ax, ay, az, d, K, L, N, aA int32
	var aB, aC, aD, aE, aF, aG, O, aH, aI, y, o, aJ, aK, P, Q, R int32
	var S, p, z, A, T, aL, q, aM, aN, U, h, r, aO, V, aP, W int32
	var s, aQ, aR, aS, aT, aU, B, aV, aW, aX, i, X, Y, aY, aZ, a0 int32
	var a1, a2, a3, a4, C, a5, a6, a7, t, D, a8, u, a9, ba, bb, e int32
	var f, j, Z, bc, bd, be, aa, k, ab, bf, v, bg, ac, bh, bi, E int32
	var bj, ad, F, bk, bl, ae, bm, af, l, bn, bo, ag, G, bp, bq, ah int32
	var w, br, ai, aj, ak, bs, bt, bu, bv, bw, bx, H, by, bz, bA, al int32
	var bB, I, bC, am, bD, bE, bF, g, an, bG, ao, bH, ap, aq, J, bI int32
	var bJ, bK, bL, bM, bN, bO, x, bP, bQ, bR int32
	c = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	d = l0
	K = c
	L = c
	N = c
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	O = c
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	S = c
	p = K
	z = L
	A = N
	T = c
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	h = p
	r = A
n:
	aO = m.G1
	if h != 0 {
		goto o
	}
	V = 1
p:
	if V != 0 {
		goto q
	}
	am = h
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	aq = am
t:
	J = aq
b:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = aw
	K = ay
	L = az
	N = ax
	goto h
v:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	O = aG
	goto j
k:
	aI = m.G0
	y = aI - 16
	m.G0 = y
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o+4)))
	P = 2
	Q = aJ + aK<<(uint(P)%32)
	R = *(*int32)(unsafe.Add(a, uint32(o+8)))
	S = Q
	p = P
	z = y
	A = R
	T = base.B2i32(uint32(Q) <= uint32(R))
	goto l
m:
	if T == 0 {
		goto w
	}
x:
	if d == 0 {
		J = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	J = p
	goto b
y:
	h = base.B2i32(d == 0)
	r = q
	goto n
w:
	q = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aN&128 == 0 {
		goto y
	}
	U = q + 28
	if uint32(U) < uint32(S) {
		q = U
		goto z
	}
	goto x
o:
	V = aO
	goto p
q:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(O == W) != 0 {
		goto A
	}
	I = h
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
D:
	am = I
	goto r
A:
	s = 0
	aQ = m.G1
	if aQ == 2 {
		goto E
	}
	i = r
	X = s
	Y = s
F:
	aY = m.G1
	if aY == 2 {
		goto G
	}
	C = s
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	t = X
	D = Y
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	e = i
	f = t
	j = D
	Z = s
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	k = f
	ab = Z
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	v = e
P:
	bg = m.G1
	ac = 0
	if base.B2i32(bg == ac)|base.B2i32(C == ac) != 0 {
		goto Q
	}
	E = k
R:
	bj = m.G1
	if bj == 0 {
		l = E
		goto c
	}
	ad = v
	F = E
S:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(C == 1) != 0 {
		goto T
	}
	af = F
U:
	l = af
c:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	ag = l
W:
	G = ag
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	ah = G
Z:
	w = ah
a:
	br = m.G1
	if br == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		goto v
	}
	I = al
	goto B
E:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i = aV
	X = aW
	Y = aX
	goto F
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	al = 0
	goto d
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = a4
	goto H
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	t = 0
	D = a7 & 128
	goto J
K:
	if D != 0 {
		w = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a9 = base.B2i32(u == 0)
	if u == 0 {
		w = t
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	e = bb
	f = ba
	j = u
	Z = a9
	goto L
M:
	if e != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(f)))
		k = aa
		ab = base.B2i32(aa == e)
		goto N
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bd&31 == 0 {
		G = f
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+36)))
	l = be
	goto c
O:
	if ab != 0 {
		ad = e
		F = k
		goto S
	}
	v = (e - k) >> 2
	goto P
Q:
	m.StepsLeft = b - 1
	bh = Fn3949(m, j, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		ai = v
		aj = k
		ak = 0
		goto e
	}
	E = bh
	goto R
T:
	m.StepsLeft = b - 1
	bl = Fn3948(m, j, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		ai = ad
		aj = F
		ak = ae
		goto e
	}
	af = bl
	goto U
V:
	if l != 0 {
		w = l
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ag = bo
	goto W
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(G+36)))
	ah = bq
	goto Z
aa:
	al = w
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	goto D
s:
	bE = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	if an&31 == 5 {
		ap = g
		goto ab
	}
f:
	if an&8192 != 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ao = bG
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bH
ab:
	aq = ap
	goto t
ac:
	ao = g + 12
	goto ad
u:
	m.G0 = z + 16
	m.StepsLeft = b
	return J
}
func Fn7139(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aN, w, af, x, ag, aO, l, aP, y, aQ, aR, z, e, aS, aT int32
	var aU, aV, aW, ah, ai, A, aX, B, aj, C, ak, aY, n, aZ, D, a0 int32
	var a1, E, f, a2, a3, a4, a5, a6, al, am, F, a7, G, an, H, ao int32
	var a8, o, a9, I, ba, bb, J, g, bc, bd, be, bf, bg, ap, c, bh int32
	var aq, bi, ar, bj, d, bk, as, bl, at, bm, K, bn, L, au, N, av int32
	var bo, p, bp, q, bq, br, aw, bs, bt, bu, bv, ax, bw, ay, bx, O int32
	var by, r, az, h, bz, bA, bB, bC, bD, aA, aB, P, bE, Q, bF, R int32
	var aC, S, aD, bG, s, bH, T, bI, bJ, U, i, bK, bL, bM, bN, bO int32
	var aE, aF, V, bP, W, aG, X, aH, bQ, t, bR, Y, bS, bT, Z, j int32
	var bU, bV, bW, bX, bY, aI, aJ, aa, bZ, ab, aK, ac, aL, b0, u, b1 int32
	var ad, b2, b3, ae, k, b4, b5, b6, b7, b8, aM int32
	if l0 == 0 {
		goto h
	}
	v = 0
	aN = m.G0
	w = aN - 16
	m.G0 = w
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if af == v {
		goto x
	}
	l = af
y:
	if l != 0 {
		goto z
	}
A:
	y = l
i:
	m.StepsLeft = b - 1
	aQ = Fn2724(m, y)
	a = m.M
	b = m.StepsLeft
	z = aQ
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aS == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	if aU == z {
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if aV&128 == 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&31 != 30 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
a:
	m.G0 = w + 16
	ai = l0 + 552
	A = 0
	aX = m.G0
	B = aX - 16
	m.G0 = B
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	if aj == A {
		goto C
	}
	n = aj
D:
	if n != 0 {
		goto E
	}
F:
	D = n
k:
	m.StepsLeft = b - 1
	a0 = Fn2724(m, D)
	a = m.M
	b = m.StepsLeft
	E = a0
G:
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if a2 == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+36)))
	if a4 == E {
		goto l
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if a5&128 == 0 {
		goto b
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6&31 != 30 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = al
b:
	m.G0 = B + 16
	am = l0 + 716
	F = 0
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	an = *(*int32)(unsafe.Add(a, _consts[18]))
	if an == F {
		goto H
	}
	o = an
I:
	if o != 0 {
		goto J
	}
K:
	I = o
m:
	m.StepsLeft = b - 1
	ba = Fn2724(m, I)
	a = m.M
	b = m.StepsLeft
	J = ba
L:
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bc == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+36)))
	if be == J {
		goto n
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bf&128 == 0 {
		goto c
	}
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if bg&31 != 30 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ap == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
c:
	m.G0 = G + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	if c != 0 {
		goto M
	}
N:
	d = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if d != 0 {
		goto O
	}
P:
	K = 0
	bn = m.G0
	L = bn - 16
	m.G0 = L
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	if au == K {
		goto Q
	}
	p = au
R:
	if p != 0 {
		goto S
	}
T:
	q = p
o:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bq == 1 {
		goto U
	}
V:
	if q == 0 {
		goto W
	}
	ax = q + 328
X:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bw
Y:
	O = ay
Z:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	r = l0 + 260
	az = 65
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if bz&31 != 30 {
		goto g
	}
	if by&1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+36)))
	if bB == O {
		goto p
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bC&128 == 0 {
		aA = h
		goto ab
	}
p:
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aA = bD
ab:
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
g:
	aB = az - 1
	if aB != 0 {
		r = r + 4
		az = aB
		goto aa
	}
	m.G0 = L + 16
	P = l0 + 560
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if bE == 0 {
		goto h
	}
	Q = 0
	bF = m.G0
	R = bF - 16
	m.G0 = R
	aC = *(*int32)(unsafe.Add(a, _consts[18]))
	if aC == Q {
		goto ac
	}
	s = aC
ad:
	if s != 0 {
		goto ae
	}
af:
	T = s
q:
	m.StepsLeft = b - 1
	bI = Fn2724(m, T)
	a = m.M
	b = m.StepsLeft
	U = bI
ag:
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bK == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	if bM == U {
		goto r
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bN&128 == 0 {
		goto d
	}
r:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 30 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aE == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
d:
	m.G0 = R + 16
	aF = l0 + 564
	V = 0
	bP = m.G0
	W = bP - 16
	m.G0 = W
	aG = *(*int32)(unsafe.Add(a, _consts[18]))
	if aG == V {
		goto ah
	}
	t = aG
ai:
	if t != 0 {
		goto aj
	}
ak:
	Y = t
s:
	m.StepsLeft = b - 1
	bS = Fn2724(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = bS
al:
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if bU == 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+36)))
	if bW == Z {
		goto t
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bX&128 == 0 {
		goto e
	}
t:
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY&31 != 30 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aI == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aI
e:
	m.G0 = W + 16
	aJ = l0 + 568
	aa = 0
	bZ = m.G0
	ab = bZ - 16
	m.G0 = ab
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	if aK == aa {
		goto am
	}
	u = aK
an:
	if u != 0 {
		goto ao
	}
u:
	ad = u
v:
	m.StepsLeft = b - 1
	b2 = Fn2724(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = b2
ap:
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if b4 == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+36)))
	if b6 == ae {
		goto w
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if b7&128 == 0 {
		goto f
	}
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b8&31 != 30 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aM
f:
	m.G0 = ab + 16
h:
	m.StepsLeft = b
	return
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(l+328)))
	z = aR
	goto B
x:
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		y = v
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if ag == 0 {
		y = v
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	l = aO
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[26]))
	if aP == 0 {
		goto aq
	}
	goto A
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	E = a1
	goto G
C:
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	if C == 0 {
		D = A
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if ak == 0 {
		D = A
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	n = aY
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, _consts[26]))
	if aZ == 0 {
		goto ar
	}
	goto F
as:
	bb = *(*int32)(unsafe.Add(a, uint32(o+328)))
	J = bb
	goto L
H:
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	if H == 0 {
		I = F
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if ao == 0 {
		I = F
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	o = a8
	goto I
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a9 == 0 {
		goto as
	}
	goto K
M:
	if c != 0 {
		goto at
	}
au:
	goto N
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh != 0 {
		goto av
	}
aw:
	aq = c + 8
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bi != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn2805(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c+16)
	a = m.M
	b = m.StepsLeft
	ar = c + 20
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn2805(m, c+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, c - -64)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn2805(m, c)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2805(m, aq)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2805(m, ar)
	a = m.M
	b = m.StepsLeft
	goto aA
O:
	if d != 0 {
		goto aB
	}
aC:
	goto P
aB:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk != 0 {
		goto aD
	}
aE:
	as = d + 8
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if bl != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn2805(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d+16)
	a = m.M
	b = m.StepsLeft
	at = d + 20
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if bm != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn2805(m, d+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, d - -64)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2805(m, d)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2805(m, as)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2805(m, at)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	bx = *(*int32)(unsafe.Add(a, uint32(p+328)))
	O = bx
	goto Z
Q:
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N == 0 {
		q = K
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if av == 0 {
		q = K
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(av+12)))
	p = bo
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	if bp == 0 {
		goto aJ
	}
	goto T
U:
	br = *(*int32)(unsafe.Add(a, _consts[25]))
	aw = br + 616
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs != 0 {
		ax = aw
		goto X
	}
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, _consts[25]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+328)))
	ay = bv
	goto Y
aK:
	bJ = *(*int32)(unsafe.Add(a, uint32(s+328)))
	U = bJ
	goto ag
ac:
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aD == 0 {
		T = Q
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	s = bG
	goto ad
ae:
	bH = *(*int32)(unsafe.Add(a, _consts[26]))
	if bH == 0 {
		goto aK
	}
	goto af
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(t+328)))
	Z = bT
	goto al
ah:
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aH == 0 {
		Y = V
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	t = bQ
	goto ai
aj:
	bR = *(*int32)(unsafe.Add(a, _consts[26]))
	if bR == 0 {
		goto aL
	}
	goto ak
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(u+328)))
	ae = b3
	goto ap
am:
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	if ac == 0 {
		ad = aa
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aL == 0 {
		ad = aa
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	u = b0
	goto an
ao:
	b1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b1 == 0 {
		goto aM
	}
	goto u
	goto u
}
func Fn7141(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, n, S, T, U, c, y, z, V, W, X int32
	var Y, Z, aa, ab, o, ac, ad, A, ae, e, d, af, B, h, ag, p int32
	var ah, C, q, r, D, ai, f, aj, ak, i, al, E, am, an, ao, s int32
	var ap, F, t, u, G, aq, g, ar, as, j, at, k, au, H, av, aw int32
	var v, w, ax, ay, I, az, aA, J, K, L, aB, aC, aD, aE, aF, aG int32
	var x, aH, aI, aJ int32
	l = 0
	N = m.G1
	if N == 2 {
		goto g
	}
	c = l0
	y = l
	z = l
h:
	V = m.G1
	if V == 2 {
		goto i
	}
	o = l
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	e = y
	d = z
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = c
n:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(o == H) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	v = k
	w = e
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	m.StepsLeft = b
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = S
	y = U
	z = T
	goto h
e:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	m.StepsLeft = b
	return
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	o = ab
	goto j
k:
	ad = m.G0
	A = ad - 32
	m.G0 = A
	ae = *(*int32)(unsafe.Add(a, uint32(c+204)))
	e = ae
	d = A
	goto l
m:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		k = d + 16
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+208)))
	if B != 0 {
		v = c
		w = B
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+256)))
	ag = m.G0
	p = ag - 16
	m.G0 = p
	if h == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	if ah != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn8128(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = p + 16
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if E != 0 {
		goto y
	}
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	if an&4 != 0 {
		goto f
	}
	ao = m.G0
	s = ao - 16
	m.G0 = s
	if c == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[25]))
	if ap != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn8128(m, c)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = s + 16
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return
x:
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	if C == 0 {
		goto B
	}
	f = C
C:
	if f == 0 {
		i = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	if aj != 0 {
		i = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+328)))
	m.StepsLeft = b - 1
	Fn2813(m, ak, h)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	al = Fn2724(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, al, h)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	r = 0
	if q == r {
		i = r
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if D == 0 {
		i = r
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+12)))
	f = ai
	goto C
y:
	am = *(*int32)(unsafe.Add(a, uint32(E+36)))
	if am == c {
		goto f
	}
	goto z
A:
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	if F == 0 {
		goto D
	}
	g = F
E:
	if g == 0 {
		j = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[26]))
	if ar != 0 {
		j = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn2813(m, as, c)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	at = Fn2724(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, at, c)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	u = 0
	if t == u {
		j = u
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if G == 0 {
		j = u
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G+12)))
	g = aq
	goto E
o:
	m.StepsLeft = b - 1
	Fn2289(m, 16932300, k)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		J = k
		K = e
		L = 0
		goto e
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	goto t
u:
	m.StepsLeft = b - 1
	Fn2289(m, 16932348, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	az = m.G1
	if az == I {
		J = v
		K = w
		L = I
		goto e
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, h, z int32
	var c, k, l, n, o, ad, ae, af, ag, ah, ai, aj, p, ak, al, i int32
	var am, an, q, r, A, B, C, ao, D, E, ap, j, s, aq, F, G int32
	var ar, as, f, t, at, au, av, aw, ax, ay, u, v, w, x, y, az int32
	var aA, H, aB, I, aC, J, K, L, N, O, P, Q, aD, aE, aF, aG int32
	var aH, aI, e, aJ, aK, aL int32
	g = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	h = l0
	z = l1
	c = l2
	k = l3
	l = g
	n = g
	o = g
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	p = g
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	i = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	j = h
	s = i
j:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(p == F) != 0 {
		goto k
	}
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	f = j
	t = s
a:
	at = m.G1
	if at == 0 {
		goto n
	}
	u = t
	v = c
	w = l
	x = n
	y = o
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	I = f
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = W
	z = X
	c = Y
	k = Z
	l = ac
	n = aa
	o = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 28
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	p = aj
	goto f
g:
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	i = al
	goto h
i:
	if i != 0 {
		f = h
		t = i
		goto a
	}
	an = m.G0
	q = 16
	r = an - q
	m.G0 = r
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A+28)))
	C = *(*int32)(unsafe.Add(a, uint32(B+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(B+q)))
	D = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	m.G0 = r + q
	E = base.B2i32(D == C)
	if D == C {
		f = h
		t = E
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[55]))
	j = ap
	s = E
	goto j
k:
	G = 0
	m.StepsLeft = b - 1
	Fn2269(m, j, 16810847, G)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		J = j
		K = s
		L = c
		N = l
		O = n
		P = o
		Q = G
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	u = au
	v = ay
	w = ax
	x = av
	y = aw
	goto o
p:
	m.StepsLeft = b - 1
	aA = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, u, x, y, w, v)
	a = m.M
	b = m.StepsLeft
	H = 1
	aB = m.G1
	if aB == H {
		J = f
		K = u
		L = v
		N = w
		O = x
		P = y
		Q = H
		goto b
	}
	I = aA
	goto q
r:
	m.StepsLeft = b
	return I
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, B, C, D, E, F, b, G, H, I, J, K, L, N, O, P int32
	var Q, g, r, c, h, s, t, u, v, w, x, R, S, T, U, V int32
	var W, X, y, Y, Z, aa, ab, ac, ad, ae, af, ag, i, j, k, l int32
	var n, o, p, q, ah, z, ai, aj, A, ak, al, am, an, ao, ap, aq int32
	var d, ar, as, at int32
	e = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	g = l0
	r = l1
	c = l2
	h = l3
	s = e
	t = e
	u = e
	v = e
	w = e
	x = e
b:
	R = m.G1
	if R == 2 {
		goto c
	}
	y = e
d:
	Y = m.G1
	if Y == 0 {
		goto e
	}
	i = r
	j = c
	k = s
	l = t
	n = u
	o = v
	p = w
	q = x
f:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(y == z) != 0 {
		goto g
	}
	A = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = G
	r = H
	c = I
	h = J
	s = Q
	t = K
	u = L
	v = N
	w = O
	x = P
	goto b
j:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 40
	m.StepsLeft = f
	return 0
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	y = X
	goto d
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+20)))
	af = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = Z
	j = ag
	k = af
	l = aa
	n = ab
	o = ac
	p = ad
	q = ae
	goto f
g:
	m.StepsLeft = f - 1
	ai = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, k, j)
	a = m.M
	f = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto j
	}
	A = ai
	goto h
i:
	m.StepsLeft = f
	return A
}
func Fn7342(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, ae, k, af, ag, E, ah, q int32
	var ai, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18011704 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2295(m, g, 18011704)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	k = ae
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn7327(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ah = m.G1
	if ah == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = ag
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16825066)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, r, L, N, O, P, Q, R, S, s int32
	var T, U, i, t, c, V, d, u, W, v, w, x, j, X, k, l int32
	var Y, Z, n, aa, y, f, ab, o, ac, e, ad, ae, af, ag, z, g int32
	var ah, ai, A, h, aj, p, ak, q, al, B, C, am, an, ao, ap, aq int32
	var ar, as, D, at, au, av, aw, ax int32
	E = m.G1
	if E == 2 {
		goto f
	}
	r = l0
g:
	L = m.G1
	if L == 2 {
		goto h
	}
	s = 0
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	q = r
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(s == B) != 0 {
		goto l
	}
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = K
	goto g
o:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + D
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + D
	m.StepsLeft = b
	return 0
h:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto i
j:
	U = m.G0
	i = U - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if c == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[16]))
		q = ak
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if V == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if h == 0 {
		p = 2
		goto c
	}
	if h&1 != 0 {
		p = h<<8 | 14
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn6218(m, h)
	a = m.M
	b = m.StepsLeft
	p = aj
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return p
p:
	d = c + 24
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 0 {
		g = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = 16
	w = c + v
	x = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(W+v)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		goto r
	}
	y = j
s:
	f = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(ab)>>12)&31 - 2 {
	case 0:
		goto t
	default:
	case 4:
		e = f
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		g = z
		goto d
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
e:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	goto q
d:
	if g&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah&31 != 28 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = ai
	goto u
b:
	if w != 0 {
		goto v
	}
w:
	if x != 0 {
		goto x
	}
y:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	goto a
r:
	k = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if l != 0 {
		goto A
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	n = Z & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa&2 == 0 {
		k = n
		goto z
	}
	y = n
	goto s
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y&126976 == 24576 {
		e = l
		goto b
	}
	goto B
t:
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac&126976 != 24576 {
		goto a
	}
	e = o
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	goto y
l:
	C = 0
	m.StepsLeft = b - 1
	Fn2269(m, q, 16868642, C)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto o
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, r, L, N, O, P, Q, R, S, s int32
	var T, U, i, t, c, V, d, u, W, v, w, x, j, X, k, l int32
	var Y, Z, n, aa, y, f, ab, o, ac, e, ad, ae, af, ag, z, g int32
	var ah, ai, A, h, aj, p, ak, q, al, B, C, am, an, ao, ap, aq int32
	var ar, as, D, at, au, av, aw, ax int32
	E = m.G1
	if E == 2 {
		goto f
	}
	r = l0
g:
	L = m.G1
	if L == 2 {
		goto h
	}
	s = 0
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	q = r
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(s == B) != 0 {
		goto l
	}
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = K
	goto g
o:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + D
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + D
	m.StepsLeft = b
	return 0
h:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto i
j:
	U = m.G0
	i = U - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if c == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[16]))
		q = ak
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if V == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if h == 0 {
		p = 2
		goto c
	}
	if h&1 != 0 {
		p = h<<8 | 14
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn6218(m, h)
	a = m.M
	b = m.StepsLeft
	p = aj
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return p
p:
	d = c + 24
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 0 {
		g = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = 16
	w = c + v
	x = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(W+v)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		goto r
	}
	y = j
s:
	f = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(ab)>>12)&31 - 2 {
	case 0:
		goto t
	default:
	case 4:
		e = f
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		g = z
		goto d
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
e:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	goto q
d:
	if g&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah&31 != 28 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = ai
	goto u
b:
	if w != 0 {
		goto v
	}
w:
	if x != 0 {
		goto x
	}
y:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	goto a
r:
	k = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if l != 0 {
		goto A
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	n = Z & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa&2 == 0 {
		k = n
		goto z
	}
	y = n
	goto s
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y&126976 == 24576 {
		e = l
		goto b
	}
	goto B
t:
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac&126976 != 24576 {
		goto a
	}
	e = o
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	goto y
l:
	C = 0
	m.StepsLeft = b - 1
	Fn2269(m, q, 16868642, C)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto o
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, d, q, r, s, e, c, f, t, u, v, w int32
	var x, y, z, A, h, i, B, C, j, D, E, F, G, H, I, J int32
	var g, K, L, N int32
	k = m.G1
	if k == 2 {
		goto a
	}
	e = l0
	c = l1
	f = l2
b:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(t == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	C = m.G1
	if C == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 12
	p = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = q
	c = r
	f = s
	goto b
i:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	J = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 12
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto d
e:
	i = 1
	m.StepsLeft = b - 1
	Fn7522(m, e, c, i)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == i {
		goto i
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(D+j<<2))) = f
	goto h
}
func Fn7532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah, ai int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, g, 24, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 51
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 63
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, p, y, z, A, B, C, e, D, E, F, G, H, I, g, j int32
	var k, l, q, n, J, K, L, N, O, P, Q, r, R, s, b, t int32
	var S, T, o, u, v, h, U, w, V, W, x, c, X, Y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	var ai int64
	i = 0
	p = 2
	y = m.G1
	if y == p {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	q = i
	n = p
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	r = i
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	b = q
	t = i
g:
	S = m.G1
	if S == 0 {
		goto h
	}
i:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(r == w) != 0 {
		goto j
	}
	x = b
k:
	c = x
l:
	X = m.G1
	if X == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 24
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = D
	j = I
	k = F
	l = G
	q = H
	n = E
	goto c
n:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 24
	m.StepsLeft = d
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	r = Q
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	b = s
	t = base.B2i32(s == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	u = T - o
	v = b + o
	h = (-12 - v) & 3
	if uint32(u) < uint32(h) {
		goto a
	}
	if !(uint32(u-h) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 20
		c = h + (v + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	V = Fn7452(m, g, 20, 4)
	a = m.M
	d = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto n
	}
	x = V
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	Y = 69
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	ai = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 70
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah, ai int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, g, 24, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn7557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 128
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 20
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, g, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 135
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn7561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah, ai int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn7452(m, g, 24, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 141
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn7686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, Y, Z, aa, ab, ac, i, ad, ae, af, ag, ah, c, l, t, h int32
	var n, ai, aj, ak, al, am, an, ao, o, ap, p, aq, q, ar, I, as int32
	var at, r, s, au, J, j, av, aw, ax, ay, az, e, aA, aB, aC, aD int32
	var aE, aF, aG, f, u, v, K, L, N, O, aH, aI, aJ, aK, aL, aM int32
	var aN, P, aO, aP, Q, R, S, w, x, d, y, aQ, z, aR, aS, A int32
	var B, aT, T, aU, aV, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, a5 int32
	var a6, C, D, a7, U, a8, a9, V, W, ba, bb, bc, X, bd, E, F int32
	var G, be, bf, bg, bh, bi, bj, k, bk, bl, bm int32
	var bn int64
	H = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	l = l1
	t = l2
	h = l3
	n = H
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = H
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	p = t & 8
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	q = p
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	r = q
	s = n
m:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(o == J) != 0 {
		goto n
	}
o:
	C = r
	D = s
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	V = C
	W = D
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
v:
	bc = m.G1
	X = 0
	if base.B2i32(bc == X)&base.B2i32(base.I32_extend8_s(h) < X) != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = ad
	l = ae
	t = af
	h = ag
	n = ah
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto g
h:
	p = t
	goto i
j:
	if p != 0 {
		V = p
		W = n
		goto t
	}
	q = base.B2i32(0 <= base.I32_extend8_s(h))
	goto k
l:
	if q != 0 {
		C = q
		D = n
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+200)))
	as = *(*int32)(unsafe.Add(a, uint32(c+172)))
	at = *(*int32)(unsafe.Add(a, uint32(c+204)))
	r = at - I
	s = I - as
	goto m
n:
	j = 0
	av = m.G1
	if av == 2 {
		goto y
	}
	f = c
	u = s
	v = r
	K = j
	L = j
	N = j
	O = j
z:
	aH = m.G1
	if aH == 2 {
		goto A
	}
	P = j
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	w = K
	x = L
	d = N
	y = O
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	A = x
	B = y
F:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(P == T) != 0 {
		goto G
	}
b:
	aV = m.G1
	if aV == 0 {
		goto H
	}
c:
	a6 = m.G1
	if a6 == 1 {
		E = r
		F = s
		G = 0
		goto a
	}
	goto o
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = aA
	u = aB
	v = aC
	K = aG
	L = aD
	N = aE
	O = aF
	goto z
I:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	goto c
A:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto B
C:
	aP = m.G0
	Q = aP - 16
	m.G0 = Q
	R = f + 456
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = R
	x = base.B2i32(S == 0)
	d = Q
	y = S
	goto D
E:
	if x != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+336)))
	if y == z {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bn
	A = f + 4
	B = f + 276
	goto F
G:
	m.StepsLeft = b - 1
	Fn7501(m, A, B, u, v, 187, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, uint32(f+336)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	m.G0 = d + 16
	goto c
q:
	m.StepsLeft = b - 1
	Fn7468(m, l, h)
	a = m.M
	b = m.StepsLeft
	U = 1
	a8 = m.G1
	if a8 == U {
		E = C
		F = D
		G = U
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn7464(m, l, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		E = V
		F = W
		G = 2
		goto a
	}
	goto v
w:
	bd = *(*int32)(unsafe.Add(a, uint32(c+336)))
	*(*int32)(unsafe.Add(a, uint32(c+456))) = bd
	goto x
}
func Fn7716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, v, O, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, P, y, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	m.StepsLeft = b
	return 0
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = as
	goto g
h:
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 104)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6992
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16852970
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(f))) = 16902140
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn8087(m, 18620688, 16972695, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto F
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
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	v = 0
	O = 2
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = c
	P = v
	y = O
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bh
	P = bi
	y = bg
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn7452(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(y)
	by = 145
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, F, G, H, I, J, d, K, L, N, O, P, Q, R, b, i int32
	var j, g, k, t, l, S, T, U, V, W, X, Y, n, Z, u, h int32
	var o, aa, v, ab, w, ac, ad, ae, x, y, af, ag, p, q, r, s int32
	var ah, z, ai, aj, ak, A, B, C, D, E, al, am, an, ao, ap, aq int32
	var e, ar, as, at int32
	f = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	b = l0
	i = l1
	j = l2
	g = l3
	k = f
	t = f
	l = f
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = f
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	h = i
	o = t
g:
	aa = m.G1
	if h != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	p = h
	q = k
	r = o
	s = l
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	m.StepsLeft = c
	return
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 28
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = K
	i = L
	j = N
	g = O
	k = R
	t = P
	l = Q
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 28
	m.StepsLeft = c
	return
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(b+196)))
	h = base.B2i32(u != i)
	o = u
	goto g
h:
	v = aa
	goto i
j:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(n == w) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	goto k
r:
	m.StepsLeft = c - 1
	Fn7641(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		A = h
		B = k
		C = o
		D = l
		E = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c
	return
l:
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(g+x)))
	af = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ag = *(*int32)(unsafe.Add(a, uint32(g+8)))
	p = ag - y
	q = y - af
	r = b + x
	s = b + 276
	goto m
n:
	m.StepsLeft = c - 1
	Fn7497(m, r, s, q, p, j)
	a = m.M
	c = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		A = p
		B = q
		C = r
		D = s
		E = z
		goto a
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = ak
	goto q
}
func Fn7950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, j, K, L, N, c, e, s, O, P, Q int32
	var R, S, T, U, k, V, W, t, d, u, X, f, l, Y, n, v int32
	var o, Z, w, x, g, aa, ab, ac, y, z, p, ad, A, ae, af, ag int32
	var h, ah, B, q, ai, aj, ak, al, C, am, an, D, E, ao, ap, aq int32
	var ar, as, at, r, au, av, aw int32
	_, _ = ae, al
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = l3
	s = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	k = i
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	d = s
	u = i
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	v = l2
	o = e
j:
	Z = m.G1
	if v != 0 {
		goto k
	}
	w = 1
l:
	if w != 0 {
		goto m
	}
	q = o
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
a:
	an = m.G1
	if an == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = K
	e = L
	s = N
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	k = U
	goto f
g:
	W = m.G0
	t = W - 256
	m.G0 = t
	d = t
	u = base.B2i32(l2 <= e)
	goto h
i:
	if u != 0 {
		goto a
	}
	if l4&73728 != 0 {
		goto a
	}
	f = l2 - e
	l = 256
	Y = base.B2i32(uint32(f) < uint32(l))
	if uint32(f) < uint32(l) {
		goto t
	}
	n = l
u:
	if n != 0 {
		goto v
	}
w:
	v = Y
	o = f
	goto j
t:
	n = f
	goto u
v:
	base.MemoryFill(m, d, l1, n)
	goto w
k:
	w = Z
	goto l
m:
	x = l1
	g = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = ac & 32
z:
	if y != 0 {
		goto A
	}
	z = 1
B:
	p = 0
	ad = m.G1
	if base.B2i32(ad == p)|base.B2i32(k == p) != 0 {
		goto C
	}
	A = p
D:
	if A != 0 {
		goto E
	}
F:
	ag = m.G1
	if ag == 0 {
		goto G
	}
	B = g
H:
	q = B
	goto n
y:
	y = x
	goto z
A:
	z = aa
	goto B
C:
	A = z
	goto D
E:
	m.StepsLeft = b - 1
	ae = Fn8091(m, d, 256, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = g
		E = 0
		goto b
	}
	goto F
G:
	h = g - 256
	ah = base.B2i32(255 < uint32(h))
	if 255 < uint32(h) {
		x = ah
		g = h
		goto x
	}
	B = h
	goto H
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj&32 != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	al = Fn8091(m, d, q, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	am = m.G1
	if am == C {
		D = q
		E = C
		goto b
	}
	goto a
r:
	m.G0 = d + 256
	goto s
}
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, C, D, E, F, d, G, H, I, J, K, L, g, h, i int32
	var j, e, r, N, O, P, Q, R, S, T, l, U, V, s, c, t int32
	var W, u, n, X, v, Y, Z, o, aa, p, ab, ac, w, ad, x, q int32
	var ae, y, z, af, ag, ah, ai, aj, ak, f, al, am, an int32
	var A, ao int64
	k = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	g = l0
	h = l1
	i = l2
	j = l3
	e = l4
	r = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = k
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	c = r
	t = k
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	n = e
j:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(l == v) != 0 {
		goto k
	}
	o = n
l:
	aa = m.G1
	if aa == 0 {
		q = o
		goto a
	}
	p = o
m:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	x = p
o:
	q = x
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
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 24
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = G
	h = H
	i = I
	j = J
	e = K
	r = L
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
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 24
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
	l = T
	goto f
g:
	V = m.G0
	s = V - 16
	m.G0 = s
	c = s
	t = base.B2i32(e == 0)
	goto h
i:
	if t != 0 {
		p = e
		goto m
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(1000000 <= uint64(A)) {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		ao = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c))) = ao
		u = base.I32_wrap_i64(A) * 1000
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
		n = u
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	q = -1
	goto a
k:
	m.StepsLeft = b - 1
	Y = Fn7960(m, g, h, i, j, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		y = n
		z = 0
		goto b
	}
	o = Y
	goto l
n:
	m.StepsLeft = b - 1
	ac = Fn7960(m, g, h, i, j, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	ad = m.G1
	if ad == w {
		y = p
		z = w
		goto b
	}
	x = ac
	goto o
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
