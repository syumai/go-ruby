package p75

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p65"
	"math"
	"unsafe"
)

func Fn100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, i, Q, R, S, T, j, c, t, u, U int32
	var V, W, X, Y, Z, aa, g, ab, y, ac, ad, d, ae, h, af, ag int32
	var ah, ai, z, aj, ak, al, am, an, A, ao, ap, e, B, aq, ar, as int32
	var at, au, av, aw, C, ax, ay, v, az, aA, w, aB, D, E, aC, aD int32
	var F, G, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN, I, J, aO int32
	var f, aP, k, aQ, aR, aS, aT, l, x, aU, aV, aW, n, o, p, q int32
	var aX, aY, aZ, a0, a1, a2, r, a3, a4, a5 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	j = l0
	c = l1
	t = s
	u = s
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = s
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(g == y) != 0 {
		goto i
	}
	d = t
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	h = base.B2i32(c&-3 == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	f = c
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	k = d
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	l = f
	x = k
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Q
	c = T
	t = R
	u = S
	goto f
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	g = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn1043(m, j, 17107704)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = c
		o = t
		p = u
		q = 0
		goto a
	}
	d = ac
	goto j
k:
	h = u
	goto l
m:
	if h == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 2
z:
	if c&3 != 0 {
		l = c
		x = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 5 {
		l = c
		x = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto n
	}
	goto A
o:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto B
	}
	e = c
	B = z
C:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	C = z
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	v = B
G:
	az = m.G1
	if az == 0 {
		goto H
	}
	w = v
I:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(C == D) != 0 {
		goto J
	}
	F = e
K:
	G = F
L:
	aE = m.G1
	if aE == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aO = m.G1
	if aO == J {
		n = c
		o = d
		p = h
		q = J
		goto a
	}
	f = I
	goto p
B:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = ao
	B = ap
	goto C
N:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	I = 0
	goto d
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = aw
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	v = base.B2i32(ay&51200 == 2048)
	goto G
H:
	if v != 0 {
		G = e
		goto L
	}
	m.StepsLeft = b - 1
	aA = Fn2806(m, e)
	a = m.M
	b = m.StepsLeft
	w = aA
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	aC = Fn3985(m, w, e, E)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == E {
		goto N
	}
	F = aC
	goto K
M:
	I = G
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	k = base.B2i32(f == 0)
	goto r
s:
	if k != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, j, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = f
		o = k
		p = h
		q = 2
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn1019(m, l, 5)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		n = l
		o = x
		p = h
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, i, Q, R, S, T, j, c, t, u, U int32
	var V, W, X, Y, Z, aa, g, ab, y, ac, ad, d, ae, h, af, ag int32
	var ah, ai, z, aj, ak, al, am, an, A, ao, ap, e, B, aq, ar, as int32
	var at, au, av, aw, C, ax, ay, v, az, aA, w, aB, D, E, aC, aD int32
	var F, G, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN, I, J, aO int32
	var f, aP, k, aQ, aR, aS, aT, l, x, aU, aV, aW, n, o, p, q int32
	var aX, aY, aZ, a0, a1, a2, r, a3, a4, a5 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	j = l0
	c = l1
	t = s
	u = s
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = s
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(g == y) != 0 {
		goto i
	}
	d = t
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	h = base.B2i32(c&-3 == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	f = c
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	k = d
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	l = f
	x = k
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Q
	c = T
	t = R
	u = S
	goto f
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	g = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn1043(m, j, 17107704)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = c
		o = t
		p = u
		q = 0
		goto a
	}
	d = ac
	goto j
k:
	h = u
	goto l
m:
	if h == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b
	return 2
z:
	if c&3 != 0 {
		l = c
		x = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 5 {
		l = c
		x = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto n
	}
	goto A
o:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto B
	}
	e = c
	B = z
C:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	C = z
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	v = B
G:
	az = m.G1
	if az == 0 {
		goto H
	}
	w = v
I:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(C == D) != 0 {
		goto J
	}
	F = e
K:
	G = F
L:
	aE = m.G1
	if aE == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aO = m.G1
	if aO == J {
		n = c
		o = d
		p = h
		q = J
		goto a
	}
	f = I
	goto p
B:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = ao
	B = ap
	goto C
N:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	I = 0
	goto d
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = aw
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	v = base.B2i32(ay&51200 == 2048)
	goto G
H:
	if v != 0 {
		G = e
		goto L
	}
	m.StepsLeft = b - 1
	aA = Fn2806(m, e)
	a = m.M
	b = m.StepsLeft
	w = aA
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	aC = Fn3985(m, w, e, E)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == E {
		goto N
	}
	F = aC
	goto K
M:
	I = G
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	k = base.B2i32(f == 0)
	goto r
s:
	if k != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, j, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = f
		o = k
		p = h
		q = 2
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn1019(m, l, 5)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		n = l
		o = x
		p = h
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, i, Q, R, S, T, j, c, t, u, U int32
	var V, W, X, Y, Z, aa, g, ab, y, ac, ad, d, ae, h, af, ag int32
	var ah, ai, z, aj, ak, al, am, an, A, ao, ap, e, B, aq, ar, as int32
	var at, au, av, aw, C, ax, ay, v, az, aA, w, aB, D, E, aC, aD int32
	var F, G, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN, I, J, aO int32
	var f, aP, k, aQ, aR, aS, aT, l, x, aU, aV, aW, n, o, p, q int32
	var aX, aY, aZ, a0, a1, a2, r, a3, a4, a5 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	j = l0
	c = l1
	t = s
	u = s
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = s
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(g == y) != 0 {
		goto i
	}
	d = t
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	h = base.B2i32(c&-3 == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	f = c
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	k = d
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	l = f
	x = k
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Q
	c = T
	t = R
	u = S
	goto f
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	g = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn1043(m, j, 17107704)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = c
		o = t
		p = u
		q = 0
		goto a
	}
	d = ac
	goto j
k:
	h = u
	goto l
m:
	if h == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b
	return 2
z:
	if c&3 != 0 {
		l = c
		x = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 5 {
		l = c
		x = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto n
	}
	goto A
o:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto B
	}
	e = c
	B = z
C:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	C = z
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	v = B
G:
	az = m.G1
	if az == 0 {
		goto H
	}
	w = v
I:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(C == D) != 0 {
		goto J
	}
	F = e
K:
	G = F
L:
	aE = m.G1
	if aE == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aO = m.G1
	if aO == J {
		n = c
		o = d
		p = h
		q = J
		goto a
	}
	f = I
	goto p
B:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = ao
	B = ap
	goto C
N:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	I = 0
	goto d
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = aw
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	v = base.B2i32(ay&51200 == 2048)
	goto G
H:
	if v != 0 {
		G = e
		goto L
	}
	m.StepsLeft = b - 1
	aA = Fn2806(m, e)
	a = m.M
	b = m.StepsLeft
	w = aA
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	aC = Fn3985(m, w, e, E)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == E {
		goto N
	}
	F = aC
	goto K
M:
	I = G
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	k = base.B2i32(f == 0)
	goto r
s:
	if k != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, j, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = f
		o = k
		p = h
		q = 2
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn1019(m, l, 5)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		n = l
		o = x
		p = h
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, i, Q, R, S, T, j, c, t, u, U int32
	var V, W, X, Y, Z, aa, g, ab, y, ac, ad, d, ae, h, af, ag int32
	var ah, ai, z, aj, ak, al, am, an, A, ao, ap, e, B, aq, ar, as int32
	var at, au, av, aw, C, ax, ay, v, az, aA, w, aB, D, E, aC, aD int32
	var F, G, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN, I, J, aO int32
	var f, aP, k, aQ, aR, aS, aT, l, x, aU, aV, aW, n, o, p, q int32
	var aX, aY, aZ, a0, a1, a2, r, a3, a4, a5 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	j = l0
	c = l1
	t = s
	u = s
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = s
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(g == y) != 0 {
		goto i
	}
	d = t
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	h = base.B2i32(c&-3 == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	f = c
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	k = d
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	l = f
	x = k
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Q
	c = T
	t = R
	u = S
	goto f
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	g = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn1043(m, j, 17107704)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = c
		o = t
		p = u
		q = 0
		goto a
	}
	d = ac
	goto j
k:
	h = u
	goto l
m:
	if h == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b
	return 2
z:
	if c&3 != 0 {
		l = c
		x = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 5 {
		l = c
		x = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto n
	}
	goto A
o:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto B
	}
	e = c
	B = z
C:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	C = z
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	v = B
G:
	az = m.G1
	if az == 0 {
		goto H
	}
	w = v
I:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(C == D) != 0 {
		goto J
	}
	F = e
K:
	G = F
L:
	aE = m.G1
	if aE == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aO = m.G1
	if aO == J {
		n = c
		o = d
		p = h
		q = J
		goto a
	}
	f = I
	goto p
B:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = ao
	B = ap
	goto C
N:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	I = 0
	goto d
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = aw
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	v = base.B2i32(ay&51200 == 2048)
	goto G
H:
	if v != 0 {
		G = e
		goto L
	}
	m.StepsLeft = b - 1
	aA = Fn2806(m, e)
	a = m.M
	b = m.StepsLeft
	w = aA
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	aC = Fn3985(m, w, e, E)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == E {
		goto N
	}
	F = aC
	goto K
M:
	I = G
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	k = base.B2i32(f == 0)
	goto r
s:
	if k != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, j, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = f
		o = k
		p = h
		q = 2
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn1019(m, l, 5)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		n = l
		o = x
		p = h
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, i, Q, R, S, T, j, c, t, u, U int32
	var V, W, X, Y, Z, aa, g, ab, y, ac, ad, d, ae, h, af, ag int32
	var ah, ai, z, aj, ak, al, am, an, A, ao, ap, e, B, aq, ar, as int32
	var at, au, av, aw, C, ax, ay, v, az, aA, w, aB, D, E, aC, aD int32
	var F, G, aE, aF, aG, aH, aI, aJ, aK, H, aL, aM, aN, I, J, aO int32
	var f, aP, k, aQ, aR, aS, aT, l, x, aU, aV, aW, n, o, p, q int32
	var aX, aY, aZ, a0, a1, a2, r, a3, a4, a5 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	j = l0
	c = l1
	t = s
	u = s
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = s
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(g == y) != 0 {
		goto i
	}
	d = t
j:
	ae = m.G1
	if ae != 0 {
		goto k
	}
	h = base.B2i32(c&-3 == 0)
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	f = c
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	k = d
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	l = f
	x = k
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Q
	c = T
	t = R
	u = S
	goto f
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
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
	g = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn1043(m, j, 17107704)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = c
		o = t
		p = u
		q = 0
		goto a
	}
	d = ac
	goto j
k:
	h = u
	goto l
m:
	if h == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b
	return 2
z:
	if c&3 != 0 {
		l = c
		x = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 5 {
		l = c
		x = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto n
	}
	goto A
o:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto B
	}
	e = c
	B = z
C:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	C = z
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	v = B
G:
	az = m.G1
	if az == 0 {
		goto H
	}
	w = v
I:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(C == D) != 0 {
		goto J
	}
	F = e
K:
	G = F
L:
	aE = m.G1
	if aE == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aO = m.G1
	if aO == J {
		n = c
		o = d
		p = h
		q = J
		goto a
	}
	f = I
	goto p
B:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = ao
	B = ap
	goto C
N:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	I = 0
	goto d
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = aw
	goto E
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	v = base.B2i32(ay&51200 == 2048)
	goto G
H:
	if v != 0 {
		G = e
		goto L
	}
	m.StepsLeft = b - 1
	aA = Fn2806(m, e)
	a = m.M
	b = m.StepsLeft
	w = aA
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	aC = Fn3985(m, w, e, E)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == E {
		goto N
	}
	F = aC
	goto K
M:
	I = G
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	k = base.B2i32(f == 0)
	goto r
s:
	if k != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, j, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = f
		o = k
		p = h
		q = 2
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn1019(m, l, 5)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		n = l
		o = x
		p = h
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn176(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, B, C, D, E, l, F, G, c, g, H, I, J, K, L int32
	var N, O, P, n, o, Q, R, d, S, p, T, h, q, i, r, s int32
	var t, u, v, w, e, x, y, U, j, V, W, X, Y, Z, aa, z int32
	var ab, ac, ad int32
	var f int64
	k = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	c = l0
	g = k
b:
	H = m.G1
	I = m.G1
	if I == 2 {
		goto c
	}
	n = k
d:
	if base.B2i32(H == 0)|base.B2i32(n == 0) != 0 {
		goto e
	}
	d = g
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = F
	g = G
	goto b
h:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = o
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	m.StepsLeft = b
	return 0
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = P
	goto d
e:
	o = 0
	m.StepsLeft = b - 1
	Q = Fn169(m, o, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto h
	}
	d = Q
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&8192 != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	h = T
j:
	if c != 0 {
		goto k
	}
	j = p
l:
	if j&8192 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	m.StepsLeft = b
	return d
i:
	h = d + 8
	goto j
k:
	q = c & 7
	if q == 0 {
		goto n
	}
	i = h
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	s = i + 4
	t = r - 1
	if t != 0 {
		i = s
		r = t
		goto o
	}
	u = c & -8
	v = s
p:
	if 8 <= uint32(c) {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	j = U
	goto l
n:
	u = c
	v = h
	goto p
q:
	w = u
	e = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 8589934594
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	*(*int64)(unsafe.Add(a, uint32(e+24))) = f
	*(*int64)(unsafe.Add(a, uint32(e+16))) = f
	x = 8
	*(*int64)(unsafe.Add(a, uint32(e+x))) = f
	y = w - x
	if y != 0 {
		w = y
		e = e + 32
		goto s
	}
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = j&-4161537 | c<<15
	m.StepsLeft = b
	return d
}
func Fn230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, h, v, w, x int32
	var y, ak, al, am, an, ao, ap, aq, n, ar, as, z, A, B, o, p int32
	var at, C, q, i, D, e, r, au, av, j, aw, E, ax, ay, az, aA int32
	var aB, aC, aD, k, aE, aF, aG, aH, aI, aJ, aK, aL, F, aM, aN, G int32
	var aO, H, aP, aQ, aR, aS, aT, I, aU, aV, aW, aX, aY, J, aZ, c int32
	var K, a0, l, a1, a2, a3, L, a4, N, s, a5, O, P, Q, R, S int32
	var t, a6, T, U, V, W, u, X, Y, Z, a7, a8, a9, ba, bb, bc int32
	var f, bd, be, bf int32
	g = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	h = l0
	v = l1
	w = g
	x = g
	y = g
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	n = g
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	o = w
	p = x
h:
	at = m.G1
	if o != 0 {
		goto i
	}
	C = 1
j:
	if C != 0 {
		goto k
	}
	t = p
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = af
	v = aj
	w = ag
	x = ah
	y = ai
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = b
	return 0
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	n = aq
	goto f
g:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	z = as + h
	A = z + 103
	B = int32(uint32(A*-862048943)>>15) | A*1520566272 ^ z
	o = base.B2i32(h <= 0)
	p = int32(uint32(B*461845907)>>21) | B*967612416
	goto h
i:
	C = at
	goto j
k:
	q = h
	i = v
	D = o
	e = p
	r = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if au == 0 {
		goto o
	}
	j = D
p:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(n == E) != 0 {
		goto q
	}
	c = j
r:
	K = 1
	a0 = m.G1
	if a0 != 0 {
		goto s
	}
	l = base.B2i32(c&K == 0)
t:
	a1 = m.G1
	if l|a1 == 0 {
		s = c >> (uint(K) % 32)
		goto u
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	N = c
w:
	s = N
u:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	S = e
y:
	t = S
	goto l
o:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = av
	goto p
q:
	ax = m.G1
	if ax == 2 {
		goto z
	}
	k = j
A:
	aE = m.G1
	aF = m.G1
	if aF == 2 {
		goto B
	}
	F = 0
C:
	if base.B2i32(aE == 0)|base.B2i32(F == 0) != 0 {
		goto D
	}
	G = k
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		X = j
		Y = r
		Z = 0
		goto a
	}
	c = J
	goto r
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	k = aD
	goto A
G:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + I
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + I
	J = 0
	goto b
B:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	F = aL
	goto C
D:
	m.StepsLeft = b - 1
	aM = Fn1616(m, k, 1005)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto G
	}
	G = aM
	goto E
F:
	H = 1
	J = G<<(uint(H)%32) | H
	goto b
s:
	l = r
	goto t
v:
	m.StepsLeft = b - 1
	a3 = Fn2657(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	a4 = m.G1
	if a4 == L {
		X = c
		Y = l
		Z = L
		goto a
	}
	N = a3
	goto w
x:
	O = e + s
	P = int32(uint32(O*-862048943)>>15) | O*1520566272 ^ e
	Q = int32(uint32(P*461845907)>>21) | P*967612416
	R = q - 1
	if R != 0 {
		q = R
		i = i + 4
		D = s
		e = Q
		r = l
		goto n
	}
	S = Q
	goto y
m:
	T = 16
	U = (int32(uint32(t)>>(uint(T)%32)) ^ t) * -2048144789
	V = (int32(uint32(U)>>13) ^ U) * -1028477387
	W = int32(uint32(V)>>(uint(T)%32)) ^ V
	u = 1
	m.StepsLeft = b
	return (int32(uint32(W)>>(uint(u)%32))&1073741824|W&1073741823)<<(uint(u)%32) | u
}
func Fn232(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, h, ac, ad, ae, af, d, i, C, q, ag int32
	var j, ah, ai, aj, ak, al, am, an, r, ao, D, ap, aq, c, ar, s int32
	var as, E, t, at, F, au, av, aw, ax, ay, e, az, aA, aB, aC, aD int32
	var k, u, l, v, w, aE, aF, aG, aH, aI, aJ, aK, x, aL, G, aM int32
	var aN, y, aO, aP, z, aQ, aR, H, aS, I, aT, J, K, L, aU, aV int32
	var aW, aX, aY, aZ, f, a0, a1, a2, N, O, a3, n, a4, P, a5, A int32
	var Q, a6, B, R, S, g, a7, T, U, V, W, a8, a9, ba, bb, bc int32
	var bd, o, be, bf, bg int32
	p = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	d = l0
	i = l1
	C = p
	q = p
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	j = 2
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	r = p
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(r == D) != 0 {
		goto k
	}
	c = i
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	s = base.B2i32(c == 2)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	t = j
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	n = t
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	S = n
t:
	g = S
a:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	i = af
	C = ad
	q = ae
	goto f
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = b
	return 0
g:
	j = C
	goto h
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = an
	goto j
k:
	m.StepsLeft = b - 1
	ap = Fn2847(m, i, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		T = i
		U = j
		V = q
		W = 0
		goto b
	}
	c = ap
	goto l
m:
	s = q
	goto n
o:
	if s != 0 {
		g = j
		goto a
	}
	E = 1
	if d == c {
		g = E
		goto a
	}
	t = E
	goto p
q:
	F = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	k = 104
	u = d
	l = c
	v = c
	w = F
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	x = F
y:
	aL = m.G1
	G = 0
	if base.B2i32(aL == G)|base.B2i32(x == G) != 0 {
		goto z
	}
	y = l
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	z = w
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(x == 1) != 0 {
		goto D
	}
	I = k
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = 1
	a3 = m.G1
	if a3 == O {
		T = c
		U = t
		V = s
		W = O
		goto b
	}
	n = N
	goto r
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = az
	u = aD
	l = aA
	v = aB
	w = aC
	goto w
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	N = 0
	goto c
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	x = aK
	goto y
z:
	m.StepsLeft = b - 1
	aM = Fn1459(m, l)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		J = l
		K = w
		L = 0
		goto d
	}
	y = aM
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	z = aP
	goto C
D:
	m.StepsLeft = b - 1
	aR = Fn4446(m, k, u, y, v, 0, z)
	a = m.M
	b = m.StepsLeft
	H = 1
	aS = m.G1
	if aS == H {
		J = y
		K = z
		L = H
		goto d
	}
	I = aR
	goto E
F:
	N = I
	goto c
s:
	if n != 10 {
		g = n
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P&8192 != 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = a5
H:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&8192 != 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = a6
J:
	if A == B {
		g = 1
		goto a
	}
	if 0 < A-B {
		goto K
	}
	R = -1
L:
	S = R
	goto t
G:
	A = int32(uint32(P)>>15) & 127
	goto H
I:
	B = int32(uint32(Q)>>15) & 127
	goto J
K:
	R = 3
	goto L
u:
	m.StepsLeft = b
	return g
}
func Fn361(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, T, U, V, W, X, j, Y, Z, aa, d, w, x, ab, ac, ad int32
	var ae, af, ag, ah, k, ai, y, aj, ak, g, l, al, z, A, am, an int32
	var ao, ap, aq, e, ar, as, at, au, av, n, o, p, q, B, aw, ax int32
	var ay, az, aA, aB, aC, C, aD, r, D, aE, E, F, s, t, aF, G int32
	var h, H, aG, aH, I, aI, aJ, aK, aL, aM, aN, aO, f, aP, aQ, aR int32
	var J, aS, b, aT, aU, aV, K, aW, aX, L, N, u, O, aY, P, Q int32
	var R, S, aZ, a0, a1, a2, a3, a4, v, a5, a6, a7 int32
	i = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	d = l0
	w = i
	x = i
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	k = i
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	g = w
	l = x
h:
	al = m.G1
	z = 0
	if base.B2i32(al == z)|base.B2i32(k == z) != 0 {
		goto i
	}
	b = g
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
l:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = Y
	w = aa
	x = Z
	goto d
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	m.StepsLeft = c
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
	goto f
g:
	if !(0 <= d+1073741824) {
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		g = ak
		l = aj
		goto h
	}
	y = 1
	m.StepsLeft = c
	return d<<(uint(y)%32) | y
i:
	A = 0
	am = m.G1
	if am == 2 {
		goto p
	}
	n = g
	o = l
	p = 10
	q = 20
	B = A
q:
	aw = m.G1
	if aw == 2 {
		goto r
	}
	C = A
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	s = n
	t = B
u:
	aF = m.G1
	G = 0
	if base.B2i32(aF == G)|base.B2i32(C == G) != 0 {
		goto v
	}
	I = s
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		R = g
		S = 0
		goto a
	}
	b = J
	goto j
p:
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
	n = ar
	o = as
	p = at
	q = au
	B = av
	goto q
y:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = h
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	J = 0
	goto b
r:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	C = aC
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if r != 0 {
		goto z
	}
	E = r
	F = 0
A:
	s = E
	t = F
	goto u
z:
	D = r + 12
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	E = D
	F = aE
	goto A
v:
	h = 0
	H = 1
	m.StepsLeft = c - 1
	aG = Fn1438(m, t, o, p, h, h, h, H, q)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == H {
		goto y
	}
	I = aG
	goto w
x:
	J = I
	goto b
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU&-253953 | 57344
	goto l
m:
	m.StepsLeft = c - 1
	Fn4765(m, b)
	a = m.M
	c = m.StepsLeft
	K = 1
	aW = m.G1
	if aW == K {
		R = b
		S = K
		goto a
	}
	goto n
o:
	L = d >> 31
	N = L ^ d - L
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&16384 != 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	P = u
	Q = 1
C:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = Q
	if d < 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return b
B:
	O = u&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = O
	Q = N
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = P & -8193
	goto E
}
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn429(m, d, h, e, c, k, g)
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
	Fn429(m, d, h, k, g, e, c)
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
	Fn346(m, d, h, e, c, k, g, W, W)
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
func Fn378(m *base.Module, l0 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, R, S, T, U, V, j, W, X, v, w, Y, Z, aa, ab, ac int32
	var ad, ae, k, af, x, ag, ah, g, l, ai, y, z, aj, ak, al, am int32
	var an, e, ao, ap, aq, ar, as, n, o, p, q, A, at, au, av, aw int32
	var ax, ay, az, B, aA, r, C, aB, D, E, s, t, aC, F, h, G int32
	var aD, aE, H, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, I, aP int32
	var b, aQ, aR, aS, J, aT, aU, K, L, N, aV, O, P, Q, aW, aX int32
	var aY, aZ, a0, a1, u, a2, a3, a4 int32
	var a5, d int64
	i = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	v = i
	w = i
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	k = i
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	g = v
	l = w
h:
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(k == y) != 0 {
		goto i
	}
	b = g
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
l:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aU = m.G1
	if aU == 0 {
		goto o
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
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	a5 = *(*int64)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = a5
	v = X
	w = W
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = c
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	goto f
g:
	if !(uint64(d) <= 1073741823) {
		ag = *(*int32)(unsafe.Add(a, _consts[1]))
		ah = *(*int32)(unsafe.Add(a, _consts[2]))
		g = ah
		l = ag
		goto h
	}
	x = 1
	m.StepsLeft = c
	return base.I32_wrap_i64(d)<<(uint(x)%32) | x
i:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	n = g
	o = l
	p = 10
	q = 20
	A = z
q:
	at = m.G1
	if at == 2 {
		goto r
	}
	B = z
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	s = n
	t = A
u:
	aC = m.G1
	F = 0
	if base.B2i32(aC == F)|base.B2i32(B == F) != 0 {
		goto v
	}
	H = s
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		P = g
		Q = 0
		goto a
	}
	b = I
	goto j
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = ao
	o = ap
	p = aq
	q = ar
	A = as
	goto q
y:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = h
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	I = 0
	goto b
r:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = az
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if r != 0 {
		goto z
	}
	D = r
	E = 0
A:
	s = D
	t = E
	goto u
z:
	C = r + 12
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	E = aB
	goto A
v:
	h = 0
	G = 1
	m.StepsLeft = c - 1
	aD = Fn1438(m, t, o, p, h, h, h, G, q)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == G {
		goto y
	}
	H = aD
	goto w
x:
	I = H
	goto b
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR&-253953 | 90112
	goto l
m:
	m.StepsLeft = c - 1
	Fn4765(m, b)
	a = m.M
	c = m.StepsLeft
	J = 1
	aT = m.G1
	if aT == J {
		P = b
		Q = J
		goto a
	}
	goto n
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K&16384 != 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = d
	if 4294967296 <= uint64(d) {
		goto C
	}
	O = base.B2i32(base.I32_wrap_i64(d) != 0)
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = O
	m.StepsLeft = c
	return b
B:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = d
	if base.I32_wrap_i64(d) != 0 {
		goto E
	}
	L = 0
F:
	if 4294967296 <= uint64(d) {
		goto G
	}
	N = L
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-229377 | N
	m.StepsLeft = c
	return b
E:
	L = 32768
	goto F
G:
	N = 65536
	goto H
C:
	O = 2
	goto D
}
func Fn391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, am, an, ao, ap, aq, g, ar, as, at, au, h, u, N, O, av int32
	var aw, ax, ay, az, aA, aB, v, aC, aD, P, w, i, j, aE, l, x int32
	var Q, R, S, T, y, aF, U, z, aG, aH, aI, aJ, aK, A, aL, aM int32
	var B, C, aN, aO, aP, aQ, aR, aS, aT, D, aU, V, aV, aW, c, aX int32
	var E, aY, n, aZ, a0, F, o, p, G, a1, W, q, X, Y, H, a2 int32
	var Z, a3, a4, aa, ab, ac, a5, a6, a7, a8, a9, ba, I, bb, bc, bd int32
	var f, be, J, bf, bg, ad, bh, ae, r, bi, af, ag, bj, bk, bl, bm int32
	var bn, bo, k, bp, bq, br int32
	var bs, ah, ai, d, aj, s, bt, K, bu, L float64
	var e, ak, al int64
	t = 0
	am = m.G1
	if am == 2 {
		goto h
	}
	h = l0
	u = l1
	N = t
	O = t
	ah = float64(0)
i:
	av = m.G1
	if av == 2 {
		goto j
	}
	v = t
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	w = u
	i = N
	j = O
	d = ah
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	y = w
	K = d
o:
	aF = m.G1
	U = 0
	if base.B2i32(aF == U)|base.B2i32(v == U) != 0 {
		goto p
	}
	J = y
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	ae = i
s:
	r = ae
c:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*float64)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ar
	u = au
	N = at
	O = as
	ah = bs
	goto i
e:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = i
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = b
	return 0
j:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = aB
	goto k
l:
	aD = m.G0
	P = aD - 16
	m.G0 = P
	ai = *(*float64)(unsafe.Add(a, uint32(u+8)))
	w = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(ai)&9223372036854775807))
	i = 0
	j = P
	d = ai
	goto m
n:
	if w != 0 {
		r = i
		goto c
	}
	l = j + 8
	e = base.I64_reinterpret_f64(d)
	x = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	Q = x - 1023
	if 1075 <= uint32(x) {
		goto u
	}
	if uint32(x) <= 1022 {
		goto v
	}
	ak = base.I64_extend_i32_u(Q)
	if e<<(uint(ak)%64)&4503599627370495 == 0 {
		goto w
	}
	al = int64(-4503599627370496) >> (uint(ak) % 64) & e
	*(*int64)(unsafe.Add(a, uint32(l))) = al
	aj = base.F64_sub(d, base.F64_reinterpret_i64(al))
x:
	s = aj
d:
	if base.F64_ne(s, float64(0)) != 0 {
		r = i
		goto c
	}
	R = 0
	S = base.B2i32(h&1 == R)
	if S == R {
		goto y
	}
	bt = *(*float64)(unsafe.Add(a, uint32(j)+8))
	y = S
	K = bt
	goto o
u:
	*(*float64)(unsafe.Add(a, uint32(l))) = d
	if base.B2i32(Q == 1024)&base.B2i32(e&4503599627370495 != 0) != 0 {
		aj = d
		goto x
	}
	s = base.F64_reinterpret_i64(e & int64(-9223372036854775807-1))
	goto d
v:
	*(*int64)(unsafe.Add(a, uint32(l))) = e & int64(-9223372036854775807-1)
	s = d
	goto d
w:
	*(*float64)(unsafe.Add(a, uint32(l))) = d
	s = base.F64_reinterpret_i64(e & int64(-9223372036854775807-1))
	goto d
y:
	if base.F64_eq(base.F64_convert_i32_s(h>>1), d) != 0 {
		goto z
	}
	T = 0
A:
	r = T
	goto c
z:
	T = 6
	goto A
p:
	z = 0
	aG = m.G1
	if aG == 2 {
		goto B
	}
	L = K
	B = z
	C = z
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	D = z
E:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(D == V) != 0 {
		goto F
	}
	c = B
G:
	aX = m.G1
	if aX != 0 {
		goto H
	}
	E = base.B2i32(c == 0)
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	H = E
K:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(D == 1) != 0 {
		goto L
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	be = m.G1
	if be == 1 {
		af = y
		ag = 0
		goto e
	}
	J = f
	goto q
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aK)))
	bu = *(*float64)(unsafe.Add(a, uint32(A)))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	L = bu
	B = aM
	C = aL
	goto C
f:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ac
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*float64)(unsafe.Add(a, uint32(I))) = L
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	f = 0
	goto a
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = aT
	goto E
F:
	m.StepsLeft = b - 1
	aV = Fn386(m, L)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		aa = B
		ab = C
		ac = 0
		goto f
	}
	c = aV
	goto G
H:
	E = C
	goto I
J:
	if E != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&31 != 10 {
		goto b
	}
	if n&16384 != 0 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = aZ
	o = a0
O:
	if o == 0 {
		goto P
	}
	p = o
	G = F + o<<2 - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 != 0 {
		goto R
	}
	W = p - 1
	if W != 0 {
		p = W
		G = G - 4
		goto Q
	}
	f = 1
	goto a
N:
	F = c + 8
	o = int32(uint32(n)>>15) & 7
	goto O
P:
	f = 1
	goto a
R:
	if p != 1 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	if n&8192 != 0 {
		goto S
	}
	if !(1073741824 < uint32(q)) {
		Y = 1
		f = Y - q<<(uint(Y)%32)
		goto a
	}
g:
	H = p
	goto K
S:
	if 1073741823 < uint32(q) {
		goto g
	}
	X = 1
	f = q<<(uint(X)%32) | X
	goto a
L:
	m.StepsLeft = b - 1
	Fn352(m, c, H)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a3 = m.G1
	if a3 == Z {
		aa = c
		ab = H
		ac = Z
		goto f
	}
	goto b
M:
	f = c
	goto a
r:
	m.StepsLeft = b - 1
	bg = Fn392(m, h, J)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bh = m.G1
	if bh == ad {
		af = J
		ag = ad
		goto e
	}
	ae = bg
	goto s
t:
	m.G0 = j + 16
	m.StepsLeft = b
	return r
}
func Fn555(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, R, S, T, U, V, j, W, X, Y, Z, e, C, d, D, aa int32
	var ab, ac, ad, ae, af, ag, f, ah, ai, aj, k, l, ak, E, F, al int32
	var am, an, ao, ap, g, aq, ar, as, at, au, v, w, x, y, G, av int32
	var aw, ax, ay, az, aA, aB, H, aC, z, I, aD, J, K, A, B, aE int32
	var L, n, N, aF, aG, O, aH, aI, aJ, aK, aL, aM, aN, h, aO, aP int32
	var aQ, P, aR, c, aS, i, aT, aU, Q, aV, aW, o, aX, aY, aZ, a0 int32
	var a1, a2, p, q, r, s, a3, a4, a5, a6, a7, a8, t, a9, ba, bb int32
	u = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	e = l0
	C = u
	d = 1
	D = u
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	f = u
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	k = C
	l = D
j:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(f == E) != 0 {
		goto k
	}
	c = k
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	i = l
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
p:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
b:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	o = d
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
c:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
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
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = Z
	C = X
	d = W
	D = Y
	goto f
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = s
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	k = aj
	l = ai
	goto j
k:
	F = 0
	al = m.G1
	if al == 2 {
		goto z
	}
	v = k
	w = l
	x = 14
	y = 16
	G = F
A:
	av = m.G1
	if av == 2 {
		goto B
	}
	H = F
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	A = v
	B = G
E:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(H == L) != 0 {
		goto F
	}
	O = A
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = m.G1
	if aR == 1 {
		p = k
		q = d
		r = l
		s = 0
		goto a
	}
	c = P
	goto l
z:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = aq
	w = ar
	x = as
	y = at
	G = au
	goto A
I:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = n
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	P = 0
	goto d
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = aB
	goto C
D:
	z = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if z != 0 {
		goto J
	}
	J = z
	K = 0
K:
	A = J
	B = K
	goto E
J:
	I = z + 12
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = I
	K = aD
	goto K
F:
	n = 0
	N = 1
	m.StepsLeft = b - 1
	aF = Fn1438(m, B, w, x, n, n, n, N, y)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == N {
		goto I
	}
	O = aF
	goto G
H:
	P = O
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	i = base.B2i32(d == 0)
	goto n
o:
	if i != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn1499(m, c, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aV = m.G1
	if aV == Q {
		p = c
		q = d
		r = i
		s = Q
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	o = base.B2i32(e == 0)
	goto s
t:
	if o != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1499(m, c, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		p = c
		q = o
		r = i
		s = 2
		goto a
	}
	goto c
w:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = c
		q = o
		r = i
		s = 3
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return c
}
func Fn656(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, O, P, Q, R, S, s, T, U, b, t, V, W, X, Y, Z int32
	var aa, ab, k, ac, e, ad, ae, af, ag, ah, g, ai, l, aj, ak, u int32
	var al, h, v, w, am, x, an, ao, j, ap, y, aq, z, A, B, n int32
	var ar, as, d, f, at, o, au, av, aw, ax, ay, C, az, aA, D, E int32
	var aB, aC, aD, aE, aF, aG, aH, F, aI, aJ, p, aK, aL, q, r, aM int32
	var G, aN, aO, aP, aQ, aR, aS, aT, aU, H, aV, aW, aX, I, aY, aZ int32
	var J, K, L, a0, a1, a2, a3, a4, a5, N, a6, a7, a8 int32
	i = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	b = l0
	t = i
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = i
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	e = base.B2i32(b == 0)
h:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto i
	}
	if e != 0 {
		d = b
		f = e
		goto a
	}
	if b&3 != 0 {
		d = b
		f = e
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af&31 != 12 {
		d = b
		f = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(ag-1) {
		d = b
		f = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ah != 17109184 {
		d = b
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if g != 0 {
		goto j
	}
	l = i
k:
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	if l < aj {
		goto l
	}
	u = 0
m:
	if u != g {
		d = b
		f = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	h = g
	v = al
n:
	if v != 0 {
		goto o
	}
	w = 1
p:
	if w != 0 {
		goto q
	}
	B = b
	n = h
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	d = B
	f = n
a:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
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
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = T
	t = U
	goto d
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = L
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = c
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
	e = t
	goto h
i:
	h = e
	v = i
	goto n
j:
	ai = *(*int32)(unsafe.Add(a, uint32(g+68)))
	l = ai & 16777215
	goto k
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l*12)+uint32(_consts[6])))
	u = ak
	goto m
o:
	w = ad
	goto p
q:
	am = m.G1
	x = 0
	if base.B2i32(am == x)|base.B2i32(k == x) != 0 {
		goto w
	}
	j = h
x:
	ap = m.G1
	if ap != 0 {
		goto y
	}
	if j < 0 {
		d = b
		f = j
		goto a
	}
	y = b + 16
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	A = aq
z:
	B = z
	n = A
	goto r
w:
	m.StepsLeft = c - 1
	an = Fn603(m, h)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		J = b
		K = h
		L = 0
		goto b
	}
	j = an
	goto x
y:
	z = b
	A = j
	goto z
s:
	as = *(*int32)(unsafe.Add(a, uint32(n+68)))
	m.StepsLeft = c
	return as << 7 >> 31 & 6
t:
	o = 0
	au = m.G1
	if au == 2 {
		goto A
	}
	D = o
	E = o
B:
	aB = m.G1
	if aB == 2 {
		goto C
	}
	F = o
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	q = D
	r = E
F:
	aM = m.G1
	G = 0
	if base.B2i32(aM == G)|base.B2i32(F == G) != 0 {
		goto G
	}
H:
	aO = m.G1
	if aO == 0 {
		goto I
	}
J:
	I = 1
	aY = m.G1
	if aY == I {
		J = d
		K = f
		L = I
		goto b
	}
	goto u
A:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aA
	E = az
	goto B
K:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	goto J
C:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aH
	goto D
E:
	aJ = m.G0
	p = aJ - 16
	m.G0 = p
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = c - 1
	aL = Fn2806(m, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	q = aK
	r = p
	goto F
G:
	m.StepsLeft = c - 1
	Fn1016(m, q, 16903374, r)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, aX, aY, aZ, a0, a1, P, a2, a3, a4, w, h, z, a5, a6, a7 int32
	var a8, a9, ba, bb, x, bc, ap, bd, A, be, bf, B, bg, aq, Q, bh int32
	var bi, bj, bk, bl, C, bm, bn, bo, bp, i, j, ar, k, bq, br, bs int32
	var bt, bu, bv, bw, d, bx, D, by, bz, as, bA, bB, at, c, bC, bD int32
	var e, au, bE, av, bF, bG, aw, bH, R, bI, l, bJ, bK, bL, n, bM int32
	var bN, bO, f, bP, bQ, ax, bR, bS, ay, bT, az, aA, aB, bU, bV, S int32
	var bW, bX, bY, o, p, q, r, s, bZ, b0, b1, b2, b3, b4, E, b5 int32
	var b6, b7, T, b8, U, b9, V, ca, W, cb, cc, cd, ce, cf, X, cg int32
	var ch, ci, Y, Z, aC, cj, ck, cl, cm, cn, co, cp, aD, cq, cr, F int32
	var aa, cs, aE, ct, cu, aF, cv, cw, cx, cy, cz, cA, cB, ab, cC, cD int32
	var cE, aG, aH, cF, t, cG, aI, G, cH, H, cI, cJ, cK, cL, cM, u int32
	var cN, cO, cP, cQ, cR, cS, ac, I, ad, y, ae, aJ, cT, cU, cV, cW int32
	var cX, cY, cZ, af, c0, c1, g, ag, J, ah, K, c2, aK, ai, c3, aL int32
	var aM, c4, c5, aj, c6, c7, ak, al, c8, c9, aN, da, aO, db, aP, aQ int32
	var aR, aS, dc, dd, de, df, dg, dh, v, di, dj, dk, aT, dl, aU, dm int32
	var dn, am, aV, do, aW, dp, dq, L, N, O, dr, ds, dt, du, dv, dw int32
	var an, dx, dy, dz int32
	ao = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	w = l0
	h = l1
	z = l2
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	x = ao
j:
	bc = m.G1
	if bc != 0 {
		goto k
	}
	ap = base.B2i32(2 <= uint32(w))
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	A = w
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	B = A
p:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(x == aq) != 0 {
		goto q
	}
	U = B
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	V = U
t:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
	t = V
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	G = h
x:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(x == 2) != 0 {
		goto y
	}
	aU = t
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	am = aU
	aV = G
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(x == 3) != 0 {
		goto C
	}
D:
	dq = m.G1
	if dq == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	w = a2
	h = a3
	z = a4
	goto h
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = O
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = z
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	m.StepsLeft = b
	return 0
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	x = bb
	goto j
k:
	ap = ao
	goto l
m:
	if ap != 0 {
		am = w
		aV = h
		goto B
	}
	A = base.B2i32(w != 1)
	goto n
o:
	if A != 0 {
		V = A
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	B = bf
	goto p
q:
	Q = 0
	bh = m.G1
	if bh == 2 {
		goto F
	}
	i = z
	j = B
	ar = Q
	k = Q
G:
	bq = m.G1
	if bq == 2 {
		goto H
	}
	d = Q
I:
	bx = m.G1
	if bx != 0 {
		goto J
	}
	D = base.B2i32(j&1 == 0)
K:
	by = m.G1
	if D|by != 0 {
		goto L
	}
	c = j >> 1
M:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto N
	}
	e = base.B2i32(c < 0)
O:
	if e != 0 {
		goto P
	}
	au = 1
Q:
	if au != 0 {
		goto R
	}
	az = i
	aA = e
	aB = k
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	S = az
U:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		L = B
		N = h
		O = 0
		goto b
	}
	U = T
	goto r
F:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = bm
	j = bp
	ar = bn
	k = bo
	goto G
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = s
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	T = 0
	goto c
H:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	d = bw
	goto I
J:
	D = ar
	goto K
L:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(d == as) != 0 {
		goto Y
	}
	at = j
Z:
	c = at
	goto M
Y:
	m.StepsLeft = b - 1
	bA = Fn2657(m, j)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = i
		p = j
		q = D
		r = k
		s = 0
		goto a
	}
	at = bA
	goto Z
N:
	e = D
	goto O
P:
	au = bC
	goto Q
R:
	bE = m.G1
	if c != 0 {
		goto aa
	}
	av = 1
ab:
	if av != 0 {
		goto ac
	}
	l = i
ad:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 2) != 0 {
		goto ae
	}
	n = k
af:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 3) != 0 {
		goto ag
	}
	f = e
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
aj:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 4) != 0 {
		goto ak
	}
	ay = l
al:
	bT = m.G1
	if bT == 0 {
		goto am
	}
	az = ay
	aA = f
	aB = n
	goto S
aa:
	av = bE
	goto ab
ac:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto an
	}
	R = i
ao:
	bI = m.G1
	if bI == 0 {
		goto ap
	}
	l = R
	goto ad
an:
	m.StepsLeft = b - 1
	bG = Fn168(m, 0)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bH = m.G1
	if bH == aw {
		o = i
		p = c
		q = e
		r = k
		s = aw
		goto a
	}
	R = bG
	goto ao
ap:
	T = R
	goto c
ae:
	m.StepsLeft = b - 1
	bK = Fn168(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = l
		p = c
		q = e
		r = k
		s = 2
		goto a
	}
	n = bK
	goto af
ag:
	m.StepsLeft = b - 1
	bN = Fn1861(m, 5, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = l
		p = c
		q = e
		r = n
		s = 3
		goto a
	}
	f = bN
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = c
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = n
	goto aj
ak:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn5062(m, l, 3073, ax, ax, 450, f)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		o = l
		p = c
		q = f
		r = n
		s = 4
		goto a
	}
	ay = bR
	goto al
am:
	T = n
	goto c
T:
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	S = bV
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16834206, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		o = S
		p = c
		q = aA
		r = aB
		s = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return U
u:
	W = 0
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	Y = 5
	Z = W
	aC = W
ar:
	cj = m.G1
	if cj == 2 {
		goto as
	}
	aD = W
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	F = Y
	aa = aC
av:
	cs = m.G1
	aE = 0
	if base.B2i32(cs == aE)|base.B2i32(aD == aE) != 0 {
		goto aw
	}
	aF = F
ax:
	cv = m.G1
	if cv == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cF = m.G1
	if cF == aH {
		L = V
		N = h
		O = aH
		goto b
	}
	t = aG
	goto v
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	ch = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = cg
	Z = ch
	aC = ci
	goto ar
az:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = F
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	aG = 0
	goto d
as:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aD = cp
	goto at
au:
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	F = Y<<12 | 26
	aa = cr
	goto av
aw:
	m.StepsLeft = b - 1
	ct = Fn1440(m, aa, Z, F, 20)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto az
	}
	aF = ct
	goto ax
ay:
	aG = aF
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 0
	aI = t + 8
	*(*int64)(unsafe.Add(a, uint32(aI))) = 2
	G = aI
	goto x
y:
	H = 0
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	ac = z
	I = 3073
	ad = H
	y = 418
	ae = t
	aJ = H
aB:
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	af = H
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	J = ac
	ah = ad
	K = aJ
aF:
	c2 = m.G1
	if J != 0 {
		goto aG
	}
	aK = 1
aH:
	ai = 0
	c3 = m.G1
	if base.B2i32(c3 == ai)|base.B2i32(af == ai) != 0 {
		goto aI
	}
	aL = ai
aJ:
	if aL != 0 {
		goto aK
	}
	aj = ah
aL:
	c6 = m.G1
	if c6 == 0 {
		goto aM
	}
	ak = J
	al = I
aN:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(af == 1) != 0 {
		goto aO
	}
	aO = y
aP:
	db = m.G1
	if db == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		L = t
		N = G
		O = 2
		goto b
	}
	aU = aT
	goto z
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 24
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ac = cN
	I = cO
	ad = cP
	y = cQ
	ae = cR
	aJ = cS
	goto aB
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aS
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = K
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	aT = 0
	goto e
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	af = cZ
	goto aD
aE:
	c1 = m.G0
	g = c1 - 32
	m.G0 = g
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	J = base.B2i32(y == ag)
	ah = ag
	K = g
	goto aF
aG:
	aK = c2
	goto aH
aI:
	aL = aK
	goto aJ
aK:
	aM = 0
	m.StepsLeft = b - 1
	c4 = Fn2940(m, y, ae, aM, -1)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aP = J
		aQ = I
		aR = ah
		aS = aM
		goto f
	}
	aj = c4
	goto aL
aM:
	c7 = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = K + 12
	al = c7
	goto aN
aO:
	m.StepsLeft = b - 1
	c9 = Fn5061(m, 2859, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	aN = 1
	da = m.G1
	if da == aN {
		aP = ak
		aQ = al
		aR = aj
		aS = aN
		goto f
	}
	aO = c9
	goto aP
aQ:
	m.G0 = K + 32
	aT = aO
	goto e
A:
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b
	return dn
C:
	aW = 1
	m.StepsLeft = b - 1
	Fn4903(m, am, 0, aW)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == aW {
		L = am
		N = aV
		O = 3
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn720(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aZ, a0, a1, a2, a3, N, a4, a5, a6, d, at, k, a7, a8, a9 int32
	var ba, bb, bc, bd, e, be, bf, bg, bh, w, bi, bj, bk, au, bl, bm int32
	var av, x, bn, aw, bo, bp, y, bq, l, br, bs, bt, bu, bv, f, bw int32
	var bx, by, bz, bA, bB, z, O, P, Q, R, ax, bC, bD, bE, bF, bG int32
	var bH, bI, ay, bJ, bK, S, bL, az, bM, bN, aA, bO, bP, bQ, bR, bS int32
	var bT, bU, g, bV, bW, bX, aB, aC, bY, T, bZ, n, A, b0, B, b1 int32
	var b2, b3, b4, b5, U, b6, b7, b8, aD, aE, aF, b9, ca, cb, cc, cd int32
	var ce, cf, C, cg, ch, ci, cj, o, p, D, ck, aG, cl, aH, cm, cn int32
	var V, co, E, cp, cq, aI, cr, h, cs, aJ, W, ct, cu, cv, aK, cw int32
	var X, Y, Z, cx, cy, cz, cA, cB, cC, aa, cD, cE, cF, ab, cG, q int32
	var cH, ac, cI, cJ, cK, cL, cM, ad, cN, cO, cP, ae, af, aL, cQ, cR int32
	var cS, cT, cU, cV, cW, aM, cX, cY, F, ag, cZ, aN, c0, c1, aO, c2 int32
	var c3, c4, c5, c6, c7, c8, ah, c9, da, db, aP, dc, r, dd, de, G int32
	var df, dg, dh, di, dj, i, dk, dl, dm, dn, do, dp, ai, H, aj, I int32
	var ak, aQ, dq, dr, ds, dt, du, dv, dw, al, dx, dy, c, am, J, an int32
	var K, dz, aR, ao, dA, aS, aT, dB, dC, ap, dD, dE, aq, ar, dF, dG int32
	var aU, dH, dI, aV, aW, aX, aY, dJ, dK, dL, dM, dN, dO, j, dP, dQ int32
	var dR, dS, dT, s, t, u, v, dU, dV, dW, dX, dY, dZ, as, d0, d1 int32
	var d2 int32
	_ = dG
	L = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	d = l0
	at = L
	k = L
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	e = L
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	w = at
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	x = w
o:
	bn = m.G1
	aw = 0
	if base.B2i32(bn == aw)|base.B2i32(e == aw) != 0 {
		goto p
	}
	y = x
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	T = d
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	n = T
	A = y
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	q = k
w:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	r = A
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d = a4
	at = a6
	k = a5
	goto i
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = v
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = s
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = u
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 12
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto k
l:
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	bh = Fn4896(m, bg)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(bh != 0)
	goto m
n:
	if w != 0 {
		n = d
		A = w
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	au = Fn4907(m, bk)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto E
	}
	av = 0
F:
	x = av
	goto o
E:
	bl = *(*int32)(unsafe.Add(a, uint32(au+8)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+20)))
	av = bm
	goto F
p:
	m.StepsLeft = b - 1
	bo = Fn4347(m, x)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = d
		t = x
		u = k
		v = 0
		goto a
	}
	y = bo
	goto q
r:
	l = 0
	br = m.G1
	if br == 2 {
		goto G
	}
	z = d
	O = y
	P = l
	Q = l
	R = l
	ax = l
H:
	bC = m.G1
	if bC == 2 {
		goto I
	}
	ay = l
J:
	bJ = m.G1
	if bJ == 0 {
		goto K
	}
	S = ax
L:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(ay == az) != 0 {
		goto M
	}
	aA = z
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	bY = m.G1
	if bY == aC {
		s = d
		t = y
		u = k
		v = aC
		goto a
	}
	T = aB
	goto s
G:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = bw
	O = bx
	P = by
	Q = bz
	R = bA
	ax = bB
	goto H
P:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aB = 0
	goto d
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ay = bI
	goto J
K:
	m.StepsLeft = b - 1
	bK = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	S = bK
	goto L
M:
	m.StepsLeft = b - 1
	bM = Fn869(m, z, O, P, Q, R, S)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto P
	}
	aA = bM
	goto N
O:
	aB = aA
	goto d
t:
	m.StepsLeft = b
	return T
v:
	B = 0
	b1 = m.G1
	if b1 == 2 {
		goto Q
	}
	aD = B
	aE = B
	aF = B
R:
	b9 = m.G1
	if b9 == 2 {
		goto S
	}
	C = B
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	o = aD
	p = aE
	D = aF
V:
	ck = m.G1
	if p != 0 {
		goto W
	}
	aG = 1
X:
	if aG != 0 {
		goto Y
	}
	E = o
Z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(C == 1) != 0 {
		goto aa
	}
	h = E
ab:
	cs = m.G1
	if cs == 0 {
		goto ac
	}
	W = p
ad:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(C == 2) != 0 {
		goto ae
	}
	aK = W
af:
	cw = m.G1
	if cw == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cG = m.G1
	if cG == 1 {
		s = n
		t = A
		u = k
		v = 2
		goto a
	}
	q = ab
	goto w
Q:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aD = b6
	aE = b8
	aF = b7
	goto R
c:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	ab = 0
	goto b
S:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	C = cf
	goto T
U:
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ci = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, _consts[2]))
	o = ch
	p = base.B2i32(ci == 0)
	D = cj
	goto V
W:
	aG = ck
	goto X
Y:
	cl = m.G1
	aH = 0
	if base.B2i32(cl == aH)|base.B2i32(C == aH) != 0 {
		goto ah
	}
	V = o
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	E = V
	goto Z
ah:
	m.StepsLeft = b - 1
	cm = Fn1440(m, D, o, 8199, 8)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		X = o
		Y = p
		Z = 0
		goto c
	}
	V = cm
	goto ai
aj:
	ab = V
	goto b
aa:
	m.StepsLeft = b - 1
	cq = Fn1440(m, D, E, 7, 20)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cr = m.G1
	if cr == aI {
		X = E
		Y = p
		Z = aI
		goto c
	}
	h = cq
	goto ab
ac:
	aJ = h + 12
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	W = aJ
	goto ad
ae:
	m.StepsLeft = b - 1
	cu = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		X = h
		Y = W
		Z = 2
		goto c
	}
	aK = cu
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aK
	ab = h
	goto b
x:
	ac = 0
	cI = m.G1
	if cI == 2 {
		goto ak
	}
	ae = 5
	af = ac
	aL = ac
al:
	cQ = m.G1
	if cQ == 2 {
		goto am
	}
	aM = ac
an:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	F = ae
	ag = aL
ap:
	cZ = m.G1
	aN = 0
	if base.B2i32(cZ == aN)|base.B2i32(aM == aN) != 0 {
		goto aq
	}
	aO = F
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dc = m.G1
	if dc == 1 {
		s = n
		t = A
		u = q
		v = 3
		goto a
	}
	r = aP
	goto y
ak:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	cO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = cN
	af = cO
	aL = cP
	goto al
at:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	aP = 0
	goto e
am:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aM = cW
	goto an
ao:
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	F = ae<<12 | 26
	ag = cY
	goto ap
aq:
	m.StepsLeft = b - 1
	c0 = Fn1440(m, ag, af, F, 20)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto at
	}
	aO = c0
	goto ar
as:
	aP = aO
	goto e
z:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+8))) = q
	goto A
B:
	G = 0
	df = m.G1
	if df == 2 {
		goto au
	}
	ai = n
	H = 3073
	aj = G
	I = 453
	ak = r
	aQ = G
av:
	dq = m.G1
	if dq == 2 {
		goto aw
	}
	al = G
ax:
	dx = m.G1
	if dx == 0 {
		goto ay
	}
	J = ai
	an = aj
	K = aQ
az:
	dz = m.G1
	if J != 0 {
		goto aA
	}
	aR = 1
aB:
	ao = 0
	dA = m.G1
	if base.B2i32(dA == ao)|base.B2i32(al == ao) != 0 {
		goto aC
	}
	aS = ao
aD:
	if aS != 0 {
		goto aE
	}
	ap = an
aF:
	dD = m.G1
	if dD == 0 {
		goto aG
	}
	aq = J
	ar = H
aH:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(al == 1) != 0 {
		goto aI
	}
aJ:
	dI = m.G1
	if dI == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		s = n
		t = r
		u = q
		v = 4
		goto a
	}
	goto C
au:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 24
	dj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	do = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ai = dk
	H = dl
	aj = dm
	I = dn
	ak = do
	aQ = dp
	goto av
g:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aY
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 24
	goto f
aw:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	al = dw
	goto ax
ay:
	dy = m.G0
	c = dy - 32
	m.G0 = c
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	J = base.B2i32(I == am)
	an = am
	K = c
	goto az
aA:
	aR = dz
	goto aB
aC:
	aS = aR
	goto aD
aE:
	aT = 0
	m.StepsLeft = b - 1
	dB = Fn2940(m, I, ak, aT, -1)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aV = J
		aW = H
		aX = an
		aY = aT
		goto g
	}
	ap = dB
	goto aF
aG:
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = K + 12
	ar = dE
	goto aH
aI:
	m.StepsLeft = b - 1
	dG = Fn5061(m, 2859, aq, ap, ar)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dH = m.G1
	if dH == aU {
		aV = aq
		aW = ar
		aX = ap
		aY = aU
		goto g
	}
	goto aJ
aK:
	m.G0 = K + 32
	goto f
D:
	m.StepsLeft = b
	return q
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aj, ak, al, d, am, an, ao, ap, aq, I, i, e, f, J int32
	var ar, as, at, au, av, aw, ax, j, ay, az, K, c, k, aA, aB, aC int32
	var L, N, aD, aE, aF, aG, aH, s, aI, aJ, aK, l, t, O, aL, aM int32
	var aN, aO, aP, aQ, aR, P, aS, aT, u, aU, Q, aV, aW, R, aX, aY int32
	var aZ, a0, a1, a2, a3, v, a4, a5, a6, S, a7, T, g, a8, U, a9 int32
	var n, o, ba, bb, bc, bd, be, bf, p, bg, bh, bi, bj, q, w, x int32
	var y, bk, bl, bm, bn, bo, bp, bq, br, V, W, bs, bt, X, bu, bv int32
	var bw, bx, by, bz, bA, r, bB, bC, bD, Y, Z, bE, z, bF, A, bG int32
	var aa, B, bH, ab, bI, bJ, bK, bL, bM, bN, bO, ac, bP, bQ, bR, bS int32
	var bT, bU, bV, ad, bW, bX, C, bY, ae, bZ, b0, b1, b2, b3, b4, b5 int32
	var af, b6, b7, b8, b9, ca, cb, cc, ag, cd, D, E, F, G, H, ce int32
	var cf, cg, ch, ci, cj, h, ck, cl, cm int32
	ah = m.G1
	if ah == 2 {
		goto e
	}
	I = l0
	i = l1
	e = l2
	f = l3
	J = l4
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	j = 0
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	c = I
	k = J
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
l:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(j == L) != 0 {
		goto m
	}
	T = k
n:
	g = T
b:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	n = e
	o = f
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	z = n
r:
	bF = m.G1
	if bF != 0 {
		goto s
	}
	A = z & -3
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	B = c
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	ag = B
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	I = am
	i = an
	e = ao
	f = ap
	J = aq
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto h
i:
	az = m.G0
	K = az - 16
	m.G0 = K
	c = K
	k = 2
	goto j
k:
	switch e {
	case 0:
		g = k
		goto b
	case 1:
		goto B
	default:
	}
	goto l
B:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aB
	goto b
m:
	N = 0
	aD = m.G1
	if aD == 2 {
		goto C
	}
	l = e
	t = f
	O = N
D:
	aL = m.G1
	if aL == 2 {
		goto E
	}
	P = N
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	u = O
H:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(P == Q) != 0 {
		goto I
	}
	R = l
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		D = c
		E = e
		F = f
		G = k
		H = 0
		goto a
	}
	T = S
	goto n
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	l = aI
	t = aJ
	O = aK
	goto D
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	S = 0
	goto c
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	u = aT
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn172(m, u, l, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto L
	}
	R = aV
	goto J
K:
	S = R
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	U = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(i+U)))
	n = a9
	o = c + U
	goto p
q:
	bb = m.G1
	if bb == 2 {
		goto M
	}
	q = n
	w = 141
	x = 1
	y = o
N:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto O
	}
	V = 0
P:
	if base.B2i32(bk == 0)|base.B2i32(V == 0) != 0 {
		goto Q
	}
	X = q
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	bE = m.G1
	if bE == Z {
		D = c
		E = n
		F = o
		G = g
		H = Z
		goto a
	}
	z = Y
	goto r
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bg
	w = bh
	x = bi
	y = bj
	goto N
T:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	Y = 0
	goto d
O:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	V = br
	goto P
Q:
	W = 1
	m.StepsLeft = b - 1
	bs = Fn4948(m, q, w, x, y, W)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == W {
		goto T
	}
	X = bs
	goto R
S:
	Y = X
	goto d
s:
	A = z
	goto t
u:
	if A != 0 {
		ag = c
		goto z
	}
	aa = i + 8
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	B = aa
	goto v
w:
	ab = 0
	bI = m.G1
	if bI == 2 {
		goto U
	}
	ac = ab
V:
	bP = m.G1
	if bP == 2 {
		goto W
	}
	ad = ab
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	C = ac
Z:
	bY = m.G1
	ae = 0
	if base.B2i32(bY == ae)|base.B2i32(ad == ae) != 0 {
		goto aa
	}
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 1 {
		D = B
		E = A
		F = o
		G = g
		H = 2
		goto a
	}
	goto x
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ac = bO
	goto V
ae:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + af
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = C
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + af
	goto ad
W:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ad = bV
	goto X
Y:
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	C = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5134(m, C, 2)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = ag + 16
	m.StepsLeft = b
	return 2
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aj, ak, al, d, am, an, ao, ap, aq, I, i, e, f, J int32
	var ar, as, at, au, av, aw, ax, j, ay, az, K, c, k, aA, aB, aC int32
	var L, N, aD, aE, aF, aG, aH, s, aI, aJ, aK, l, t, O, aL, aM int32
	var aN, aO, aP, aQ, aR, P, aS, aT, u, aU, Q, aV, aW, R, aX, aY int32
	var aZ, a0, a1, a2, a3, v, a4, a5, a6, S, a7, T, g, a8, U, a9 int32
	var n, o, ba, bb, bc, bd, be, bf, p, bg, bh, bi, bj, q, w, x int32
	var y, bk, bl, bm, bn, bo, bp, bq, br, V, W, bs, bt, X, bu, bv int32
	var bw, bx, by, bz, bA, r, bB, bC, bD, Y, Z, bE, z, bF, A, bG int32
	var aa, B, bH, ab, bI, bJ, bK, bL, bM, bN, bO, ac, bP, bQ, bR, bS int32
	var bT, bU, bV, ad, bW, bX, C, bY, ae, bZ, b0, b1, b2, b3, b4, b5 int32
	var af, b6, b7, b8, b9, ca, cb, cc, ag, cd, D, E, F, G, H, ce int32
	var cf, cg, ch, ci, cj, h, ck, cl, cm int32
	ah = m.G1
	if ah == 2 {
		goto e
	}
	I = l0
	i = l1
	e = l2
	f = l3
	J = l4
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	j = 0
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	c = I
	k = J
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
l:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(j == L) != 0 {
		goto m
	}
	T = k
n:
	g = T
b:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	n = e
	o = f
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	z = n
r:
	bF = m.G1
	if bF != 0 {
		goto s
	}
	A = base.B2i32(z&-3 == 0)
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	B = c
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	ag = B
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	I = am
	i = an
	e = ao
	f = ap
	J = aq
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto h
i:
	az = m.G0
	K = az - 16
	m.G0 = K
	c = K
	k = 2
	goto j
k:
	switch e {
	case 0:
		g = k
		goto b
	case 1:
		goto B
	default:
	}
	goto l
B:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aB
	goto b
m:
	N = 0
	aD = m.G1
	if aD == 2 {
		goto C
	}
	l = e
	t = f
	O = N
D:
	aL = m.G1
	if aL == 2 {
		goto E
	}
	P = N
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	u = O
H:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(P == Q) != 0 {
		goto I
	}
	R = l
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		D = c
		E = e
		F = f
		G = k
		H = 0
		goto a
	}
	T = S
	goto n
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	l = aI
	t = aJ
	O = aK
	goto D
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	S = 0
	goto c
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	P = aR
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	u = aT
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn172(m, u, l, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto L
	}
	R = aV
	goto J
K:
	S = R
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	U = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(i+U)))
	n = a9
	o = c + U
	goto p
q:
	bb = m.G1
	if bb == 2 {
		goto M
	}
	q = n
	w = 141
	x = 1
	y = o
N:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto O
	}
	V = 0
P:
	if base.B2i32(bk == 0)|base.B2i32(V == 0) != 0 {
		goto Q
	}
	X = q
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	bE = m.G1
	if bE == Z {
		D = c
		E = n
		F = o
		G = g
		H = Z
		goto a
	}
	z = Y
	goto r
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bg
	w = bh
	x = bi
	y = bj
	goto N
T:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	Y = 0
	goto d
O:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	V = br
	goto P
Q:
	W = 1
	m.StepsLeft = b - 1
	bs = Fn4948(m, q, w, x, y, W)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == W {
		goto T
	}
	X = bs
	goto R
S:
	Y = X
	goto d
s:
	A = z
	goto t
u:
	if A != 0 {
		ag = c
		goto z
	}
	aa = i + 8
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	B = aa
	goto v
w:
	ab = 0
	bI = m.G1
	if bI == 2 {
		goto U
	}
	ac = ab
V:
	bP = m.G1
	if bP == 2 {
		goto W
	}
	ad = ab
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
	C = ac
Z:
	bY = m.G1
	ae = 0
	if base.B2i32(bY == ae)|base.B2i32(ad == ae) != 0 {
		goto aa
	}
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 1 {
		D = B
		E = A
		F = o
		G = g
		H = 2
		goto a
	}
	goto x
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ac = bO
	goto V
ae:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + af
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = C
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + af
	goto ad
W:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ad = bV
	goto X
Y:
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	C = bX
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5134(m, C, 2)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = ag + 16
	m.StepsLeft = b
	return 2
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, h, ar, as, at, au, v, i, d, e, av, aw int32
	var ax, ay, az, aA, aB, c, aC, J, w, aD, aE, aF, aG, aH, j, aI int32
	var aJ, aK, aL, k, x, K, L, aM, aN, aO, aP, aQ, aR, aS, y, aT int32
	var N, aU, z, aV, O, aW, A, aX, P, aY, B, l, aZ, Q, a0, R int32
	var S, a1, a2, a3, n, a4, T, a5, U, a6, V, a7, a8, a9, ba, bb int32
	var bc, o, bd, be, bf, W, bg, C, bh, p, bi, q, bj, bk, r, bl int32
	var bm, X, bn, Y, bo, D, bp, Z, bq, br, bs, bt, bu, E, bv, bw int32
	var bx, s, F, aa, by, bz, bA, bB, bC, bD, bE, ab, bF, bG, G, bH int32
	var ac, bI, bJ, ad, bK, bL, bM, bN, bO, bP, bQ, H, bR, bS, bT, ae int32
	var bU, af, t, bV, bW, bX, bY, ag, bZ, ah, b0, b1, b2, b3, b4, b5 int32
	var b6, ai, b7, b8, b9, ca, cb, cc, cd, aj, ce, cf, I, cg, ak, ch int32
	var ci, cj, ck, cl, cm, cn, al, co, cp, cq, cr, cs, ct, cu, f, g int32
	var cv, cw, cx, cy, cz, cA, u, cB, cC, cD int32
	_ = bW
	am = m.G1
	if am == 2 {
		goto e
	}
	v = l0
	i = l1
	d = l2
	e = l3
f:
	av = m.G1
	if av == 2 {
		goto g
	}
	c = 0
h:
	aC = m.G1
	J = 0
	if base.B2i32(aC == J)|base.B2i32(c == J) != 0 {
		goto i
	}
	C = v
j:
	bh = m.G1
	if bh != 0 {
		goto k
	}
	p = base.B2i32(C&-3 == 0)
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	q = p
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	r = q
p:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(c == 1) != 0 {
		goto q
	}
	Y = r
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	D = Y
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
	af = D
v:
	t = af
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	ag = t
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(c == 4) != 0 {
		goto B
	}
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = ar
	i = as
	d = at
	e = au
	goto f
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = g
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	m.StepsLeft = b
	return 0
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	c = aB
	goto h
i:
	w = 0
	aD = m.G1
	if aD == 2 {
		goto E
	}
	k = d
	x = e
	K = w
	L = w
F:
	aM = m.G1
	if aM == 2 {
		goto G
	}
	y = w
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	B = K
	l = L
J:
	aZ = m.G1
	if l != 0 {
		goto K
	}
	Q = 1
L:
	if Q != 0 {
		goto M
	}
N:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	U = k
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		f = v
		g = 0
		goto a
	}
	C = W
	goto j
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aI
	x = aJ
	K = aL
	L = aK
	goto F
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	W = 0
	goto b
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto H
I:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = *(*int32)(unsafe.Add(a, uint32(N+8)))
	z = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aV&2 == 0 {
		goto R
	}
	P = z
S:
	aY = *(*int32)(unsafe.Add(a, uint32(P-4)))
	B = N
	l = aY
	goto J
R:
	O = z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O-4)))
	A = aW & -4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aX&2 == 0 {
		O = A
		goto T
	}
	P = A
	goto S
K:
	Q = aZ
	goto L
M:
	a0 = m.G1
	R = 0
	if base.B2i32(a0 == R)|base.B2i32(y == R) != 0 {
		goto U
	}
V:
	a2 = m.G1
	if a2 == 0 {
		goto W
	}
	goto N
U:
	S = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, S)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		V = S
		goto c
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	n = 0
	m.StepsLeft = b - 1
	a4 = Fn5056(m, B, l, k, x, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = 1
	a5 = m.G1
	if a5 == T {
		V = T
		goto c
	}
	U = a4
	goto P
Q:
	W = U
	goto b
k:
	p = C
	goto l
m:
	if p != 0 {
		ag = p
		goto A
	}
	q = 2
	goto n
o:
	switch d {
	case 0:
		t = q
		goto w
	case 1:
	default:
		D = q
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	r = bk
	goto p
q:
	m.StepsLeft = b - 1
	bm = Fn183(m, i, r)
	a = m.M
	b = m.StepsLeft
	X = 1
	bn = m.G1
	if bn == X {
		f = r
		g = X
		goto a
	}
	Y = bm
	goto r
s:
	m.StepsLeft = b
	return 2
u:
	Z = 0
	bq = m.G1
	if bq == 2 {
		goto X
	}
	s = d
	F = e
	aa = Z
Y:
	by = m.G1
	if by == 2 {
		goto Z
	}
	ab = Z
aa:
	bF = m.G1
	if bF == 0 {
		goto ab
	}
	G = aa
ac:
	bH = m.G1
	ac = 0
	if base.B2i32(bH == ac)|base.B2i32(ab == ac) != 0 {
		goto ad
	}
	ad = s
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		f = D
		g = 2
		goto a
	}
	af = ae
	goto v
X:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	s = bv
	F = bw
	aa = bx
	goto Y
ag:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	ae = 0
	goto d
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ab = bE
	goto aa
ab:
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	G = bG
	goto ac
ad:
	m.StepsLeft = b - 1
	bI = Fn172(m, G, s, F)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ag
	}
	ad = bI
	goto ae
af:
	ae = ad
	goto d
x:
	m.StepsLeft = b - 1
	bW = Fn183(m, i, t)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = t
		g = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return 2
B:
	ah = 0
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	ai = ah
ai:
	b7 = m.G1
	if b7 == 2 {
		goto aj
	}
	aj = ah
ak:
	ce = m.G1
	if ce == 0 {
		goto al
	}
	I = ai
am:
	cg = m.G1
	ak = 0
	if base.B2i32(cg == ak)|base.B2i32(aj == ak) != 0 {
		goto an
	}
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
aq:
	ct = m.G1
	if ct == 1 {
		f = ag
		g = 4
		goto a
	}
	goto C
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ai = b6
	goto ai
ar:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + al
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = I
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + al
	goto aq
aj:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aj = cd
	goto ak
al:
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	I = cf
	goto am
an:
	m.StepsLeft = b - 1
	Fn5134(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, R, c, S, T, U, V, W, x, e, f, g, y int32
	var X, Y, Z, aa, ab, ac, ad, h, ae, z, af, p, i, ag, ah, j int32
	var k, ai, aj, l, ak, A, al, am, B, an, q, ao, C, ap, aq, ar int32
	var as, at, r, au, av, aw, n, s, D, ax, ay, az, aA, aB, aC, aD int32
	var E, aE, aF, t, aG, F, aH, aI, G, aJ, aK, aL, aM, aN, aO, aP int32
	var u, aQ, aR, aS, H, I, aT, J, o, aU, aV, aW, K, aX, L, aY int32
	var v, w, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7 int32
	N = m.G1
	if N == 2 {
		goto c
	}
	x = l0
	e = l1
	f = l2
	g = l3
	y = l4
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	h = 0
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	p = x
	i = y
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	j = p
	k = e
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	l = j
l:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(h == A) != 0 {
		goto m
	}
	B = l
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	q = B
p:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	J = q
r:
	o = J
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	K = o
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	L = K
w:
	aY = m.G1
	if aY == 0 {
		goto x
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
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = S
	e = T
	f = U
	g = V
	y = W
	goto d
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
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
	z = e + 16
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	p = z
	i = af
	goto h
i:
	if i != 0 {
		L = p
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	j = 2
	k = ah
	goto j
k:
	switch f {
	case 0:
		o = j
		goto s
	case 1:
	default:
		q = j
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	l = aj
	goto l
m:
	m.StepsLeft = b - 1
	al = Fn183(m, k, l)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = l
		w = 0
		goto a
	}
	B = al
	goto n
o:
	m.StepsLeft = b
	return 2
q:
	C = 0
	ap = m.G1
	if ap == 2 {
		goto y
	}
	n = f
	s = g
	D = C
z:
	ax = m.G1
	if ax == 2 {
		goto A
	}
	E = C
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	t = D
D:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(E == F) != 0 {
		goto E
	}
	G = n
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = 1
	aT = m.G1
	if aT == I {
		v = q
		w = I
		goto a
	}
	J = H
	goto r
y:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = au
	s = av
	D = aw
	goto z
H:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	H = 0
	goto b
A:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	E = aD
	goto B
C:
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	t = aF
	goto D
E:
	m.StepsLeft = b - 1
	aH = Fn172(m, t, n, s)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto H
	}
	G = aH
	goto F
G:
	H = G
	goto b
t:
	m.StepsLeft = b - 1
	aV = Fn183(m, k, o)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = o
		w = 2
		goto a
	}
	K = aV
	goto u
v:
	m.StepsLeft = b
	return 2
x:
	*(*int32)(unsafe.Add(a, uint32(L))) = i - 1
	m.StepsLeft = b
	return 2
}
func Fn835(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, t, T, u, v, w, U, e, V, k, x, y, z, A, c int32
	var W, l, B, X, f, Y, n, Z, aa, o, g, C, p, D, q, E int32
	var F, G, ab, h, ac, H, I, J, ad, i, ae, r, s, af, K, L int32
	var ag, N, O, ah, P, ai, aj, ak, al, Q, am, j, an, R int32
	var ao, ap, aq int64
	S = m.G0
	d = S - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if t != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
		u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
		v = *(*int32)(unsafe.Add(a, _consts[12]))
		if v == 0 {
			w = 12
			U = m.G0
			e = U - 16
			m.G0 = e
			m.StepsLeft = b - 1
			Fn4418(m, e+w)
			a = m.M
			b = m.StepsLeft
			V = *(*int32)(unsafe.Add(a, uint32(e)+12))
			if uint32(d+w) < uint32(V) {
				k = 1
			} else {
				k = -1
			}
			*(*int32)(unsafe.Add(a, _consts[12])) = k
			m.G0 = e + 16
			x = k
		} else {
			x = v
		}
		y = *(*int32)(unsafe.Add(a, _consts[13]))
		z = 0
		if x <= z {
			A = T - y
		} else {
			A = z
		}
		c = t + A
		ao = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
		*(*int64)(unsafe.Add(a, uint32(c))) = aq
		W = *(*int32)(unsafe.Add(a, uint32(c)))
		l = *(*int32)(unsafe.Add(a, _consts[12]))
		if l == 0 {
			B = 12
			X = m.G0
			f = X - 16
			m.G0 = f
			m.StepsLeft = b - 1
			Fn4418(m, f+B)
			a = m.M
			b = m.StepsLeft
			Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
			if uint32(d+B) < uint32(Y) {
				n = 1
			} else {
				n = -1
			}
			*(*int32)(unsafe.Add(a, _consts[12])) = n
			m.G0 = f + 16
			Z = *(*int32)(unsafe.Add(a, _consts[13]))
			aa = *(*int32)(unsafe.Add(a, _consts[12]))
			o = aa
			g = Z
			C = n
		} else {
			o = l
			g = y
			C = l
		}
		p = c + 12
		D = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		q = c + 4
		E = 0
		if C <= E {
			F = D
		} else {
			F = E
		}
		*(*int32)(unsafe.Add(a, uint32(q))) = W + F
		if o != 0 {
			s = o
		} else {
			G = 12
			ab = m.G0
			h = ab - 16
			m.G0 = h
			m.StepsLeft = b - 1
			Fn4418(m, h+G)
			a = m.M
			b = m.StepsLeft
			ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
			if uint32(d+G) < uint32(ac) {
				H = 1
			} else {
				H = -1
			}
			*(*int32)(unsafe.Add(a, _consts[12])) = H
			m.G0 = h + 16
			I = *(*int32)(unsafe.Add(a, _consts[12]))
			if I != 0 {
				s = I
			} else {
				J = 12
				ad = m.G0
				i = ad - 16
				m.G0 = i
				m.StepsLeft = b - 1
				Fn4418(m, i+J)
				a = m.M
				b = m.StepsLeft
				ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
				if uint32(d+J) < uint32(ae) {
					r = 1
				} else {
					r = -1
				}
				*(*int32)(unsafe.Add(a, _consts[12])) = r
				m.G0 = i + 16
				s = r
			}
		}
		af = *(*int32)(unsafe.Add(a, uint32(q)))
		K = 0
		if K < s {
			L = g
		} else {
			L = K - g
		}
		*(*int32)(unsafe.Add(a, uint32(q))) = af + L
		ag = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = ag - g
		N = 24
		O = u + 4
		ah = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(c+N))) = ah
		*(*int32)(unsafe.Add(a, uint32(O))) = c
		P = u + N
		ai = *(*int32)(unsafe.Add(a, uint32(P)))
		*(*int32)(unsafe.Add(a, uint32(P))) = ai - 1
		aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
		ak = *(*int32)(unsafe.Add(a, uint32(aj+20)))
		if ak == 0 {
		} else {
			al = *(*int32)(unsafe.Add(a, _consts[12]))
			if al != 0 {
			} else {
				Q = 12
				am = m.G0
				j = am - 16
				m.G0 = j
				m.StepsLeft = b - 1
				Fn4418(m, j+Q)
				a = m.M
				b = m.StepsLeft
				an = *(*int32)(unsafe.Add(a, uint32(j)+12))
				if uint32(d+Q) < uint32(an) {
					R = 1
				} else {
					R = -1
				}
				*(*int32)(unsafe.Add(a, _consts[12])) = R
				m.G0 = j + 16
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = 0
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 0
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, L, N, O, P, p, Q, R, S, T, c, q, f, g, U int32
	var V, W, X, Y, Z, aa, e, ab, w, ac, ad, ae, af, ag, ah, ai int32
	var x, aj, ak, al, am, an, y, z, ao, ap, aq, ar, as, at, au, av int32
	var aw, A, ax, ay, az, aA, aB, aC, aD, B, aE, aF, aG, aH, aI, aJ int32
	var aK, C, aL, aM, r, aN, D, E, aO, aP, F, aQ, aR, aS, aT, aU int32
	var aV, G, aW, aX, aY, aZ, a0, H, I, a1, d, a2, a3, a4, h, a5 int32
	var s, a6, t, a7, a8, a9, ba, J, bb, bc, v, bd, be, bf, i, j int32
	var k, l, n, bg, bh, bi, bj, bk, bl, u, bm, bn, bo int32
	o = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
	q = o
	f = o
	g = o
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	e = o
h:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(e == w) != 0 {
		goto i
	}
j:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
	d = q
l:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 2) != 0 {
		goto m
	}
	h = f
n:
	a5 = m.G1
	if a5 != 0 {
		goto o
	}
	s = base.B2i32(h == 0)
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	t = h
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
b:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	J = t
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	v = c
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 4) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf == 0 {
		goto B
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
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	T = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = Q
	q = T
	f = S
	g = R
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = n
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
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
	e = aa
	goto h
i:
	ac = m.G1
	if ac == 2 {
		goto C
	}
	x = 0
D:
	aj = m.G1
	if aj == 0 {
		goto E
	}
F:
	an = m.G1
	y = 0
	if base.B2i32(an == y)|base.B2i32(x == y) != 0 {
		goto G
	}
H:
	ap = m.G1
	if ap == 0 {
		goto I
	}
c:
	av = m.G1
	if av == 1 {
		i = c
		j = q
		k = f
		l = g
		n = 0
		goto a
	}
	goto j
J:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = z
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	goto c
C:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = ai
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	am = Fn4896(m, al)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto c
	}
	goto F
G:
	z = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, z)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto J
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = 0
	ax = m.G1
	if ax == 2 {
		goto K
	}
	B = A
L:
	aE = m.G1
	if aE == 2 {
		goto M
	}
	C = A
N:
	aL = m.G1
	if aL == 0 {
		goto O
	}
	r = B
P:
	aN = m.G1
	D = 0
	if base.B2i32(aN == D)|base.B2i32(C == D) != 0 {
		goto Q
	}
	F = r
R:
	aQ = m.G1
	if aQ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = 1
	a1 = m.G1
	if a1 == I {
		i = c
		j = q
		k = f
		l = g
		n = I
		goto a
	}
	d = H
	goto l
K:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = aD
	goto L
T:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = E
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + G
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = r
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + G
	H = 0
	goto d
M:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	C = aK
	goto N
O:
	aM = *(*int32)(unsafe.Add(a, _consts[14]))
	r = aM
	goto P
Q:
	E = 0
	m.StepsLeft = b - 1
	aO = Fn2943(m, r, E)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto T
	}
	F = aO
	goto R
S:
	H = F
	goto d
m:
	m.StepsLeft = b - 1
	a3 = Fn1043(m, c, 17109672)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = c
		j = d
		k = f
		l = g
		n = 2
		goto a
	}
	h = a3
	goto n
o:
	s = g
	goto p
q:
	if s != 0 {
		J = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	t = base.B2i32(d == 0)
	goto r
s:
	if t != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, c, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		i = c
		j = d
		k = t
		l = s
		n = 3
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return c
x:
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	v = bc
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, v, 16811292, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		i = v
		j = d
		k = J
		l = s
		n = 4
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, j, c, F, q int32
	var r, al, g, am, an, ao, ap, aq, ar, as, s, at, G, au, av, t int32
	var aw, ax, k, H, ay, az, u, v, aA, l, w, x, aB, y, I, aC int32
	var aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, n, z, A, J, o int32
	var K, aN, aO, aP, aQ, aR, aS, aT, L, aU, aV, B, aW, N, aX, C int32
	var D, p, h, aY, O, P, aZ, a0, Q, a1, a2, a3, a4, a5, a6, a7 int32
	var e, a8, a9, ba, R, S, bb, T, bc, U, bd, V, W, X, Y, Z int32
	var aa, be, bf, bg, bh, bi, bj, i, bk, bl, bm int32
	E = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	j = l0
	c = l1
	F = l2
	q = l3
	r = E
e:
	al = m.G1
	if al != 0 {
		goto f
	}
	g = c + 12
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	s = E
i:
	at = m.G1
	G = 0
	if base.B2i32(at == G)|base.B2i32(s == G) != 0 {
		goto j
	}
	t = r
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	l = j
	w = g
	x = q
m:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	T = l
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ag
	c = ak
	F = ah
	q = ai
	r = aj
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Z
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
f:
	g = F
	goto g
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = as
	goto i
j:
	m.StepsLeft = b - 1
	au = Fn1043(m, j, 17109404)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		W = j
		X = g
		Y = q
		Z = r
		aa = 0
		goto a
	}
	t = au
	goto k
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ax&2 == 0 {
		u = g
		v = 1
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H&8192 != 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k+16)))
	az = *(*int32)(unsafe.Add(a, uint32(k+8)))
	u = ay
	v = az
b:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	l = v
	w = u
	x = aA
	goto m
q:
	u = k + 8
	v = int32(uint32(H)>>15) & 127
	goto b
n:
	y = 0
	I = 2
	aC = m.G1
	if aC == I {
		goto r
	}
	n = x
	z = l
	A = w
	J = y
	o = I
	K = y
s:
	aN = m.G1
	if aN == 2 {
		goto t
	}
	L = y
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	C = n
	D = J
	p = o
	h = K
w:
	aY = m.G1
	O = 0
	if base.B2i32(aY == O)|base.B2i32(L == O) != 0 {
		goto x
	}
	Q = p
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	bb = m.G1
	if bb == S {
		W = l
		X = w
		Y = x
		Z = t
		aa = S
		goto a
	}
	T = R
	goto o
r:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = aH
	z = aI
	A = aJ
	J = aM
	o = aK
	K = aL
	goto s
A:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = P
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	R = 0
	goto c
t:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	L = aT
	goto u
v:
	aV = m.G0
	B = aV - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != 2 {
		goto B
	}
	N = 0
C:
	aX = *(*int32)(unsafe.Add(a, uint32(n+16)))
	C = aX
	D = aW
	p = N
	h = B
	goto w
B:
	N = o
	goto C
x:
	P = 0
	m.StepsLeft = b - 1
	aZ = Fn5116(m, D, C, z, A, P, p)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto A
	}
	Q = aZ
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	R = Q
	goto c
p:
	if T&-3 != 0 {
		goto D
	}
	U = c + 16
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bd | 1
	V = 0
E:
	m.StepsLeft = b
	return V
D:
	V = c
	goto E
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bg, bh, bi, bj, bk, s, bl, bm, bn, bo, bp, t, D, E, aD int32
	var ae, bq, br, bs, bt, bu, bv, bw, j, bx, by, F, bz, aE, aF, bA int32
	var bB, bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, af, bO int32
	var aG, bP, bQ, bR, aH, bS, bT, bU, bV, aI, bW, aJ, bX, aK, bY, bZ int32
	var b0, b1, b2, aL, b3, b4, b5, b6, b7, aM, b8, e, b9, ca, k, cb int32
	var ag, cc, cd, ce, cf, cg, l, ch, ci, cj, ck, cl, cm, G, f, n int32
	var o, ah, ai, cn, co, cp, cq, cr, cs, ct, u, cu, aN, cv, cw, c int32
	var cx, aO, cy, cz, aj, p, v, cA, cB, aP, cC, cD, H, cE, cF, cG int32
	var cH, ak, cI, cJ, cK, cL, I, J, K, L, N, cM, cN, cO, cP, cQ int32
	var cR, q, cS, cT, cU, aQ, aR, cV, O, cW, al, cX, cY, cZ, c0, c1 int32
	var am, c2, c3, c4, g, an, P, c5, c6, c7, c8, c9, da, db, Q, dc int32
	var ao, dd, ap, aS, aT, aU, de, df, aV, dg, dh, aW, di, dj, dk, dl int32
	var dm, aq, dn, do, dp, dq, dr, ds, ar, dt, du, dv, aX, dw, as, dx int32
	var aY, at, dy, dz, dA, dB, dC, au, dD, dE, dF, h, av, R, dG, dH int32
	var dI, dJ, dK, dL, dM, S, dN, aw, dO, ax, aZ, a0, a1, dP, dQ, a2 int32
	var dR, dS, a3, dT, dU, dV, dW, dX, ay, dY, dZ, d0, d1, d2, d3, az int32
	var d4, d5, d6, a4, d7, aA, d8, a5, d9, ea, eb, ec, ed, T, ee, ef int32
	var eg, eh, r, i, U, a6, ei, ej, ek, el, em, en, eo, w, ep, a7 int32
	var eq, er, x, es, a8, et, eu, a9, ev, V, ew, ex, W, ey, ez, ba int32
	var eA, bb, bc, bd, eB, aB, eC, eD, eE, eF, eG, X, Y, eH, eI, eJ int32
	var aC, eK, eL, eM, eN, Z, aa, ab, eO, eP, eQ, eR, eS, eT, ac, eU int32
	var eV, eW, be, eX, bf, eY, y, z, A, B, eZ, e0, e1, e2, e3, e4 int32
	var C, e5, e6, e7 int32
	_ = eL
	ad = 0
	bg = m.G1
	if bg == 2 {
		goto u
	}
	t = l0
	D = l1
	E = l2
	aD = ad
	ae = ad
v:
	bq = m.G1
	if bq == 2 {
		goto w
	}
	j = ad
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	F = aD
z:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(j == aE) != 0 {
		goto A
	}
	e = F
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	k = ae
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	O = t
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	as = O
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	aA = as
J:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
	bf = aA
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bl
	D = bp
	E = bm
	aD = bn
	ae = bo
	goto v
a:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = B
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	m.StepsLeft = b
	return 0
w:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	j = bw
	goto x
y:
	by = *(*int32)(unsafe.Add(a, _consts[15]))
	F = by
	goto z
A:
	aF = 0
	bA = m.G1
	if bA == 2 {
		goto N
	}
	d = F
O:
	bH = m.G1
	if bH == 2 {
		goto P
	}
	af = aF
Q:
	bO = m.G1
	if bO != 0 {
		goto R
	}
	aG = base.B2i32(d == 0)
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
U:
	bR = m.G1
	aH = 0
	if base.B2i32(bR == aH)|base.B2i32(af == aH) != 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
Y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(af == 1) != 0 {
		goto Z
	}
	aJ = d
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G1
	if b8 == 1 {
		y = t
		z = F
		A = ae
		B = 0
		goto a
	}
	e = aM
	goto B
N:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	d = bG
	goto O
o:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aK
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aL
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = d
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + aL
	aM = 0
	goto n
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	af = bN
	goto Q
R:
	aG = aF
	goto S
T:
	if aG != 0 {
		goto p
	}
	if d&3 != 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ&31 == 2 {
		goto Y
	}
p:
	goto U
V:
	m.StepsLeft = b - 1
	Fn1019(m, d, 2)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aK = 0
		goto o
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	bV = Fn2815(m, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bW = m.G1
	if bW == aI {
		aK = aI
		goto o
	}
	aJ = bV
	goto aa
ab:
	aM = aJ
	goto n
C:
	ca = *(*int32)(unsafe.Add(a, _consts[16]))
	k = ca
	goto D
E:
	ag = 0
	cc = m.G1
	if cc == 2 {
		goto ac
	}
	G = k
	f = t
	n = D
	o = E
	ah = ag
	ai = ag
ad:
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	u = ag
af:
	cu = m.G1
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(u == aN) != 0 {
		goto ag
	}
	c = ah
ah:
	cx = m.G1
	if cx == 0 {
		goto ai
	}
	p = G
	v = ai
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
al:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(u == 1) != 0 {
		goto am
	}
f:
	cD = m.G1
	if cD == 0 {
		goto an
	}
	H = f
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
aq:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 2) != 0 {
		goto ar
	}
g:
	cH = m.G1
	if cH == 0 {
		goto as
	}
	ak = p
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
av:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(u == 3) != 0 {
		goto aw
	}
h:
	cL = m.G1
	if cL == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aR = 1
	cV = m.G1
	if cV == aR {
		y = t
		z = e
		A = k
		B = aR
		goto a
	}
	O = aQ
	goto F
ac:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	G = ch
	f = cm
	n = ci
	o = cj
	ah = ck
	ai = cl
	goto ad
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = N
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = L
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 24
	aQ = 0
	goto q
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	u = ct
	goto af
ag:
	m.StepsLeft = b - 1
	cv = Fn1447(m, G, 12, 17110272)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		I = G
		J = f
		K = ah
		L = ai
		N = 0
		goto b
	}
	c = cv
	goto ah
ai:
	aO = c + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if cy&2 == 0 {
		goto ay
	}
	aj = aO
az:
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	p = aj
	v = base.B2i32(f == 0)
	goto aj
ay:
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	aj = cz
	goto az
ak:
	if v != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn1499(m, c, f)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cC = m.G1
	if cC == aP {
		I = p
		J = f
		K = c
		L = v
		N = aP
		goto b
	}
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = n
	H = base.B2i32(n == 0)
	goto ao
ap:
	if H != 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1499(m, c, n)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		I = p
		J = H
		K = c
		L = v
		N = 2
		goto b
	}
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = o
	ak = base.B2i32(o == 0)
	goto at
au:
	if ak != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1499(m, c, o)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		I = ak
		J = H
		K = c
		L = v
		N = 3
		goto b
	}
	goto h
ax:
	aQ = c
	goto q
G:
	al = 0
	cX = m.G1
	if cX == 2 {
		goto aA
	}
	g = e
	an = 3473
	P = O
aB:
	c5 = m.G1
	if c5 == 2 {
		goto aC
	}
	Q = al
aD:
	dc = m.G1
	if dc != 0 {
		goto aE
	}
	ao = base.B2i32(g == 0)
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	aT = ao
	aU = al
aH:
	de = m.G1
	if de == 0 {
		goto aI
	}
aJ:
	df = m.G1
	aV = 0
	if base.B2i32(df == aV)|base.B2i32(Q == aV) != 0 {
		goto aK
	}
i:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(Q == 1) != 0 {
		goto aL
	}
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(Q == 2) != 0 {
		goto aO
	}
aP:
	dm = m.G1
	if dm == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dw = m.G1
	if dw == 1 {
		y = O
		z = e
		A = k
		B = 2
		goto a
	}
	as = aX
	goto H
aA:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g = c2
	an = c3
	P = c4
	goto aB
j:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aq
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = P
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	aX = 0
	goto r
aC:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	Q = db
	goto aD
aE:
	ao = al
	goto aF
aG:
	if ao != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = ap & 31
	if aS == 27 {
		goto c
	}
	if ap&2048 != 0 {
		goto c
	}
	aT = ap
	aU = base.B2i32(aS != 5)
	goto aH
aI:
	if aU != 0 {
		goto i
	}
	if aT&49152 == 0 {
		goto i
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4019(m, g)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		aq = 0
		goto j
	}
	goto i
aL:
	m.StepsLeft = b - 1
	Fn4817(m, g, an, P)
	a = m.M
	b = m.StepsLeft
	aW = 1
	di = m.G1
	if di == aW {
		aq = aW
		goto j
	}
	goto aM
aN:
	aX = P
	goto r
aO:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		aq = 2
		goto j
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aY = 2
	at = 0
	dy = m.G1
	if dy == aY {
		goto aR
	}
	h = e
	av = 3425
	R = aY
aS:
	dG = m.G1
	if dG == 2 {
		goto aT
	}
	S = at
aU:
	dN = m.G1
	if dN != 0 {
		goto aV
	}
	aw = base.B2i32(h == 0)
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	a0 = aw
	a1 = at
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
a0:
	dQ = m.G1
	a2 = 0
	if base.B2i32(dQ == a2)|base.B2i32(S == a2) != 0 {
		goto a1
	}
k:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(S == 1) != 0 {
		goto a2
	}
a3:
	dU = m.G1
	if dU == 0 {
		goto a4
	}
d:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(S == 2) != 0 {
		goto a5
	}
a6:
	dX = m.G1
	if dX == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d7 = m.G1
	if d7 == 1 {
		y = as
		z = e
		A = k
		B = 3
		goto a
	}
	aA = a4
	goto J
aR:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	h = dD
	av = dE
	R = dF
	goto aS
l:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ay
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(az))) = h
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = R
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	a4 = 0
	goto s
aT:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	S = dM
	goto aU
aV:
	aw = at
	goto aW
aX:
	if aw != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = ax & 31
	if aZ == 27 {
		goto d
	}
	if ax&2048 != 0 {
		goto d
	}
	a0 = ax
	a1 = base.B2i32(aZ != 5)
	goto aY
aZ:
	if a1 != 0 {
		goto k
	}
	if a0&49152 == 0 {
		goto k
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4019(m, h)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ay = 0
		goto l
	}
	goto k
a2:
	m.StepsLeft = b - 1
	Fn4817(m, h, av, R)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dT = m.G1
	if dT == a3 {
		ay = a3
		goto l
	}
	goto a3
a4:
	a4 = R
	goto s
a5:
	m.StepsLeft = b - 1
	Fn1119(m, h)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		ay = 2
		goto l
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a5 = 0
	d9 = m.G1
	if d9 == 2 {
		goto a8
	}
	r = e
	i = D
	U = E
	a6 = a5
a9:
	ei = m.G1
	if ei == 2 {
		goto ba
	}
	w = a5
bb:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	x = a6
bd:
	es = m.G1
	a8 = 0
	if base.B2i32(es == a8)|base.B2i32(w == a8) != 0 {
		goto be
	}
	a9 = U
bf:
	ev = m.G1
	if ev != 0 {
		goto bg
	}
	V = base.B2i32(i == 10)
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
	W = V
bj:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(w == 1) != 0 {
		goto bk
	}
	bb = i
bl:
	bc = bb
	bd = W
bm:
	eB = m.G1
	if eB != 0 {
		goto bn
	}
	aB = base.B2i32(x == 0)
bo:
	eC = m.G1
	if eC == 0 {
		goto bp
	}
	X = aB
	Y = bd
bq:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(w == 2) != 0 {
		goto br
	}
	aC = Y
bs:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(w == 3) != 0 {
		goto bt
	}
m:
	eN = m.G1
	if eN == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eX = m.G1
	if eX == 1 {
		y = aA
		z = e
		A = k
		B = 4
		goto a
	}
	bf = be
	goto L
a8:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	ef = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = ee
	i = eh
	U = ef
	a6 = eg
	goto a9
e:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ab
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = x
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	be = 0
	goto t
ba:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	w = eo
	goto bb
bc:
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	eq = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	er = Fn4978(m, a7, eq+28)
	a = m.M
	b = m.StepsLeft
	x = er
	goto bd
be:
	m.StepsLeft = b - 1
	et = Fn4816(m, r, 3633, U)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		Z = i
		aa = U
		ab = 0
		goto e
	}
	a9 = et
	goto bf
bg:
	V = a9
	goto bh
bi:
	if V != 0 {
		bc = i
		bd = V
		goto bm
	}
	ex = *(*int32)(unsafe.Add(a, _consts[17]))
	W = ex
	goto bj
bk:
	m.StepsLeft = b - 1
	ez = Fn4816(m, r, W, i)
	a = m.M
	b = m.StepsLeft
	ba = 1
	eA = m.G1
	if eA == ba {
		Z = i
		aa = W
		ab = ba
		goto e
	}
	bb = ez
	goto bl
bn:
	aB = bc
	goto bo
bp:
	if aB != 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE&2147418113 == 2040070145 {
		goto m
	}
	eF = *(*int32)(unsafe.Add(a, uint32(x+8)))
	eG = *(*int32)(unsafe.Add(a, _consts[18]))
	X = eG
	Y = eF
	goto bq
br:
	m.StepsLeft = b - 1
	eI = Fn2452(m, Y)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		Z = X
		aa = Y
		ab = 2
		goto e
	}
	aC = eI
	goto bs
bt:
	m.StepsLeft = b - 1
	eL = Fn4816(m, r, X, aC)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		Z = X
		aa = aC
		ab = 3
		goto e
	}
	goto m
bu:
	be = r
	goto t
M:
	m.StepsLeft = b
	return bf
}
func Fn1063(m *base.Module, l0 int32) int32 {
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
	x = 3473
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
	a1 = Fn4807(m, g, x, 2)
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
		d = 17863916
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
	Y = 17865128
K:
	d = Y
	goto a
I:
	d = 17863912
	goto a
H:
	d = 17863908
	goto a
J:
	Y = 17863836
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
	bA = Fn2805(m, z)
	a = m.M
	b = m.StepsLeft
	n = bA
	o = 2
	C = B
	p = B + 15
	goto Q
R:
	m.StepsLeft = b - 1
	bC = Fn4764(m, n, p, 2766)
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
	bH = Fn4014(m, q)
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
	cc = Fn4062(m, s)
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
	ch = Fn2845(m, s, 5, 16831442, 3361)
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
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ac, ad, ae, af, ag, i, ah, ai, aj, j, c, k, ak, al, am int32
	var an, ao, ap, aq, l, ar, D, E, as, at, au, av, aw, n, ax, ay int32
	var az, d, o, F, aA, aB, aC, aD, aE, aF, aG, p, aH, aI, e, f int32
	var q, aJ, G, aK, aL, r, aM, s, aN, aO, H, aP, I, J, aQ, aR int32
	var aS, aT, aU, aV, t, aW, aX, aY, K, aZ, u, a0, a1, a2, a3, a4 int32
	var a5, L, a6, a7, v, g, a8, a9, ba, bb, bc, bd, be, w, bf, N int32
	var bg, bh, bi, bj, bk, O, bl, bm, h, x, bn, bo, bp, bq, br, bs int32
	var bt, y, bu, P, bv, bw, z, bx, Q, by, R, S, bz, bA, bB, bC int32
	var bD, bE, T, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, A int32
	var bR, bS, bT, bU, bV, bW, bX, bY, U, bZ, b0, b1, b2, b3, b4, b5 int32
	var V, b6, b7, b8, b9, ca, W, cb, cc, X, cd, ce, cf, cg, ch, ci int32
	var Y, cj, ck, cl, Z, cm, cn, aa, ab, co, cp, cq, cr, cs, ct, B int32
	var cu, cv, cw int32
	C = 0
	ac = m.G1
	if ac == 2 {
		goto g
	}
	j = l0
	c = l1
	k = l2
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	l = C
j:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = c
l:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
n:
	cn = m.G1
	if cn == 0 {
		goto o
	}
	m.StepsLeft = b
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = ah
	c = ai
	k = aj
	goto h
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ab
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	m.StepsLeft = b
	return
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto j
k:
	E = 0
	as = m.G1
	if as == 2 {
		goto p
	}
	d = c
	o = k
	F = E
q:
	aA = m.G1
	if aA == 2 {
		goto r
	}
	p = E
s:
	aH = m.G1
	if aH == 0 {
		goto t
	}
	f = o
	q = F
u:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(p == G) != 0 {
		goto v
	}
	r = d
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	H = f
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		aa = c
		ab = 0
		goto a
	}
	u = K
	goto l
p:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = ax
	o = az
	F = ay
	goto q
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	K = 0
	goto b
r:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
	goto s
t:
	aI = m.G0
	e = aI - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	f = e + 12
	q = e
	goto u
v:
	m.StepsLeft = b - 1
	aK = Fn1109(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		I = d
		J = 0
		goto c
	}
	r = aK
	goto w
x:
	s = 1
	m.StepsLeft = b - 1
	aN = Fn2836(m, s, f, r)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == s {
		I = r
		J = s
		goto c
	}
	H = aN
	goto y
z:
	m.G0 = q + 16
	K = H
	goto b
m:
	a1 = m.G1
	if a1 == 2 {
		goto A
	}
	v = j
	g = u
B:
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	w = C
D:
	bf = m.G1
	N = 0
	if base.B2i32(bf == N)|base.B2i32(w == N) != 0 {
		goto E
	}
F:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
J:
	Z = 1
	cm = m.G1
	if cm == Z {
		aa = u
		ab = Z
		goto a
	}
	goto n
A:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = a7
	g = a6
	goto B
d:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = X
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto J
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	w = be
	goto D
E:
	bg = m.G1
	if bg == 2 {
		goto K
	}
	h = g
	x = v
L:
	bn = m.G1
	if bn == 2 {
		goto M
	}
	y = 0
N:
	bu = m.G1
	P = 0
	if base.B2i32(bu == P)|base.B2i32(y == P) != 0 {
		goto O
	}
	z = h
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(y == 1) != 0 {
		goto Q
	}
e:
	bI = m.G1
	if bI == 1 {
		X = 0
		goto d
	}
	goto F
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	bm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = bl
	x = bm
	goto L
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = S
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	goto e
M:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	y = bt
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn502(m, h)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		R = h
		S = 0
		goto f
	}
	z = bv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn472(m, z, x)
	a = m.M
	b = m.StepsLeft
	Q = 1
	by = m.G1
	if by == Q {
		R = z
		S = Q
		goto f
	}
	goto e
G:
	bK = m.G1
	if bK == 2 {
		goto R
	}
	A = g
S:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto T
	}
	U = 0
U:
	if base.B2i32(bR == 0)|base.B2i32(U == 0) != 0 {
		goto V
	}
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
Y:
	W = 1
	cb = m.G1
	if cb == W {
		X = W
		goto d
	}
	goto H
R:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	A = bQ
	goto S
Z:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + V
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = A
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + V
	goto Y
T:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	U = bY
	goto U
V:
	m.StepsLeft = b - 1
	Fn1149(m, A, 6, 10)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, E, F, G, d, H, I, J, K, L, o, p, j, q int32
	var r, N, O, P, Q, R, S, T, s, t, c, u, v, U, w, e int32
	var x, y, f, h, k, V, z, W, l, n, X, A, Y, Z, aa, B int32
	var ab, ac, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	_ = Y
	i = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	o = l0
	p = l1
	j = l2
	q = i
	r = i
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	s = i
g:
	t = o
	c = p
	u = q
	v = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = m.G1
	if U == 0 {
		goto i
	}
	f = t
	h = u
	k = v
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	l = h
	n = k
l:
	X = m.G1
	A = 0
	if base.B2i32(X == A)|base.B2i32(s == A) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
a:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = H
	p = I
	j = J
	q = L
	r = K
	goto e
q:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = b
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto g
i:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
b:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = x
	h = y
	k = base.B2i32(y&31 != 3)
	goto j
c:
	switch c {
	case 0:
		e = 17863916
		goto b
	default:
	case 2:
		goto r
	case 6:
		goto s
	}
	if c&1 != 0 {
		goto t
	}
	w = 17865128
u:
	e = w
	goto b
s:
	e = 17863912
	goto b
r:
	e = 17863908
	goto b
t:
	w = 17863836
	goto u
k:
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	z = f & 3
	if z != 0 {
		goto a
	}
	W = base.B2i32(h&32768 == 0)
	if h&32768 == 0 {
		goto a
	}
	l = W
	n = z
	goto l
m:
	m.StepsLeft = b - 1
	Y = Fn183(m, j, f)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto q
	}
	goto n
o:
	B = c + 8
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	t = B
	c = ab
	u = l
	v = n
	goto h
p:
	m.StepsLeft = b
	return 0
}
func Fn1277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ac, ad, ae, af, ag, q, ah, ai, aj, c, F, G, ak, al, am int32
	var an, ao, ap, aq, i, ar, as, H, r, e, at, au, av, j, aw, I int32
	var s, ax, J, ay, az, f, aA, k, aB, t, aC, aD, aE, aF, aG, g int32
	var aH, aI, aJ, aK, aL, l, u, v, w, x, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, K, L, aU, aV, N, aW, aX, aY, aZ, a0, a1, a2, h, a3 int32
	var a4, a5, O, P, a6, y, a7, n, a8, z, a9, ba, bb, bc, bd, Q int32
	var be, bf, o, R, bg, bh, bi, bj, bk, bl, bm, S, bn, T, d, U int32
	var bo, bp, bq, V, br, bs, A, bt, W, bu, bv, bw, bx, by, bz, bA int32
	var X, bB, bC, bD, Y, bE, Z, bF, bG, aa, ab, bH, B, C, D, bI int32
	var bJ, bK, bL, bM, bN, E, bO, bP, bQ int32
	p = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	c = l0
	F = p
	G = p
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	i = p
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	r = F
	e = G
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	j = r
m:
	aw = m.G1
	if j != 0 {
		goto n
	}
	I = 1
o:
	if I != 0 {
		goto p
	}
	k = j
q:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	y = c
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	n = y
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	Z = n
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	aa = Z
y:
	ab = aa
z:
	bH = m.G1
	if bH == 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ah
	F = aj
	G = ai
	goto g
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = D
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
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
	i = aq
	goto i
j:
	as = m.G0
	H = as - 16
	m.G0 = H
	r = base.B2i32(c == 0)
	e = H
	goto k
l:
	if r != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 == 5 {
		ab = c
		goto z
	}
b:
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	j = av
	goto m
n:
	I = aw
	goto o
p:
	s = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(i == J) != 0 {
		goto C
	}
	f = s
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
F:
	k = f
	goto q
C:
	m.StepsLeft = b - 1
	ay = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		B = c
		C = s
		D = 0
		goto a
	}
	f = ay
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[19])) = f
	if f == 0 {
		s = f
		goto B
	}
	goto F
r:
	t = 0
	aC = m.G1
	if aC == 2 {
		goto G
	}
	l = c
	u = k
	v = t
	w = t
	x = c
H:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto I
	}
	K = t
J:
	if base.B2i32(aM == 0)|base.B2i32(K == 0) != 0 {
		goto K
	}
	N = l
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = 1
	a6 = m.G1
	if a6 == P {
		B = c
		C = k
		D = P
		goto a
	}
	y = O
	goto s
G:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = aH
	u = aI
	v = aJ
	w = aK
	x = aL
	goto H
N:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = L
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	O = 0
	goto c
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	K = aT
	goto J
K:
	L = 0
	m.StepsLeft = b - 1
	aU = Fn4928(m, l, u, v, w, x, L)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto N
	}
	N = aU
	goto L
M:
	O = N
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	n = e + 12
	goto u
v:
	z = 0
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	o = n
	R = z
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	S = z
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	d = R
	U = z
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
V:
	bq = m.G1
	V = 0
	if base.B2i32(bq == V)|base.B2i32(S == V) != 0 {
		goto W
	}
	A = d
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
Z:
	W = A
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		B = n
		C = k
		D = 2
		goto a
	}
	Z = Y
	goto w
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	o = be
	R = bf
	goto P
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = d
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	Y = 0
	goto d
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	S = bm
	goto R
S:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	d = T
	U = base.B2i32(T == 0)
	goto T
U:
	if U != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp&31 == 5 {
		W = d
		goto aa
	}
e:
	goto V
W:
	m.StepsLeft = b - 1
	br = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ac
	}
	A = br
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto Z
ab:
	Y = W
	goto d
x:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = bG
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return ab
}
func Fn1336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, H, I, J, K, L, g, N, O, P, Q, c, d, w, x, R int32
	var S, T, U, V, W, X, h, Y, Z, y, i, e, aa, z, f, A int32
	var ab, ac, B, ad, ae, C, p, af, j, k, l, ag, ah, D, ai, q int32
	var aj, r, E, F, ak, G, al, am, s, t, u, v, an, ao, ap, aq int32
	var ar, as, n, at, au, av int32
	o = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	c = l0
	d = l1
	w = l2
	x = o
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	h = o
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	i = w
	e = x
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	if i != 0 {
		r = c
		E = d
		F = i
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	f = z
	A = base.B2i32(z&1 == 0)
j:
	ab = m.G1
	if A|ab == 0 {
		goto k
	}
	ac = m.G1
	B = 0
	if base.B2i32(ac == B)|base.B2i32(h == B) != 0 {
		goto l
	}
	C = f
m:
	p = C
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	j = c
	k = d
	l = p
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	q = j
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	r = q
	E = k
	F = l
i:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	am = m.G1
	if am == 0 {
		goto v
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
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = N
	d = O
	w = P
	x = Q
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
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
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
	Z = m.G0
	y = Z - 16
	m.G0 = y
	i = base.B2i32(c <= 0)
	e = y
	goto g
h:
	f = i
	A = o
	goto j
k:
	p = f >> 1
	goto n
l:
	m.StepsLeft = b - 1
	ad = Fn2680(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		s = c
		t = d
		u = f
		v = 0
		goto a
	}
	C = ad
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	j = c - 1
	k = d + 4
	l = e + 12
	goto p
q:
	m.StepsLeft = b - 1
	ah = Fn1412(m, 917, j, k, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		s = j
		t = k
		u = l
		v = D
		goto a
	}
	q = ah
	goto r
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
t:
	G = 1
	m.StepsLeft = b - 1
	Fn4903(m, r, G, -1)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == G {
		s = r
		t = E
		u = F
		v = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ag, ah, ai, aj, ak, j, al, am, an, ao, w, k, e, Q, ap int32
	var aq, ar, as, at, au, av, f, aw, ax, c, x, R, ay, y, l, g int32
	var az, S, T, aA, z, d, aB, U, V, aC, aD, W, aE, aF, n, aG int32
	var aH, X, aI, aJ, A, B, aK, o, aL, aM, aN, aO, aP, C, aQ, aR int32
	var aS, h, Y, Z, aT, aU, aV, aW, aX, aY, aZ, aa, a0, a1, a2, a3 int32
	var a4, D, E, F, a5, ab, a6, a7, a8, a9, ba, G, bb, bc, bd, p int32
	var H, i, be, bf, bg, bh, bi, bj, bk, q, bl, ac, bm, bn, r, bo int32
	var bp, ad, bq, I, br, bs, bt, J, K, L, bu, bv, bw, bx, by, bz int32
	var N, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, O, bL, bM, bN int32
	var bO, bP, ae, af, bQ, bR, bS, bT, s, t, u, bU, bV, bW, bX, bY int32
	var bZ, v, b0, b1, b2 int32
	_, _ = aH, bR
	P = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	w = l0
	k = l1
	e = l2
	Q = P
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	f = P
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	l = w
	g = Q
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	z = l
	d = e
k:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(f == U) != 0 {
		goto l
	}
	W = z
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	n = W
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	A = n
	B = d
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	ae = A
	af = B
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = al
	k = ao
	e = am
	Q = an
	goto e
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = u
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	f = av
	goto g
h:
	ax = m.G0
	c = ax - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	x = 0
	R = *(*int32)(unsafe.Add(a, _consts[20]))
	if R == x {
		y = x
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R+60)))
	if ay != 0 {
		y = x
		goto c
	}
	y = 1
c:
	l = y
	g = c
	goto i
j:
	if l != 0 {
		A = l
		B = e
		goto s
	}
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	T = base.B2i32(S != 0)
	if S != 0 {
		ae = T
		af = e
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, _consts[21]))
	z = T
	d = aA
	goto k
l:
	V = 1
	m.StepsLeft = b - 1
	aC = Fn6017(m, 16915769, 8, V, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == V {
		s = z
		t = d
		u = 0
		goto a
	}
	W = aC
	goto m
n:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = aF
	goto o
p:
	m.StepsLeft = b - 1
	aH = Fn5876(m, d, k, n)
	a = m.M
	b = m.StepsLeft
	X = 1
	aI = m.G1
	if aI == X {
		s = n
		t = d
		u = X
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	h = g
	Y = o
	Z = o
B:
	aT = m.G1
	if aT == 2 {
		goto C
	}
	aa = o
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	D = h
	E = Y
	F = Z
F:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(aa == ab) != 0 {
		goto G
	}
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bO = m.G1
	if bO == 1 {
		s = A
		t = B
		u = 2
		goto a
	}
	goto u
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	h = aQ
	Y = aS
	Z = aR
	goto B
K:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(O))) = D
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto J
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	aa = aZ
	goto D
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	D = a4
	E = a2
	F = a1
	goto F
G:
	a6 = m.G1
	if a6 == 2 {
		goto L
	}
	p = E
	H = D
	i = F
M:
	be = m.G1
	if be == 2 {
		goto N
	}
	q = o
O:
	bl = m.G1
	ac = 0
	if base.B2i32(bl == ac)|base.B2i32(q == ac) != 0 {
		goto P
	}
	r = p
Q:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
	I = i
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(q == 2) != 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	bD = m.G1
	if bD == 1 {
		goto K
	}
	goto H
L:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	bc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	p = bc
	H = bd
	i = bb
	goto M
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = H
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	goto W
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	q = bk
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn3931(m, p, H)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		J = p
		K = i
		L = 0
		goto b
	}
	r = bm
	goto Q
R:
	m.StepsLeft = b - 1
	bp = Fn1020(m, i, r)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bq = m.G1
	if bq == ad {
		J = r
		K = i
		L = ad
		goto b
	}
	I = bp
	goto S
T:
	m.StepsLeft = b - 1
	Fn1138(m, I)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		J = r
		K = I
		L = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	bR = Fn4425(m, 931, g)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		s = ae
		t = af
		u = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1468(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, K, L, N, O, e, P, Q, R, S, T, f, s, t, u int32
	var v, U, V, W, X, Y, Z, aa, n, ab, o, w, x, ac, i, c int32
	var j, k, ad, y, ae, z, A, af, ag, B, p, l, ah, C, ai, aj int32
	var g, D, ak, al, am, q, r, an, E, ao, ap, F, G, H, I, aq int32
	var ar, as, at, au, av, h, aw, ax, ay int32
	d = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	f = l0
	s = d
	t = d
	u = d
	v = d
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	n = d
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	i = s
	c = t
	j = u
	k = v
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	p = j
	l = k
j:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(n == C) != 0 {
		goto k
	}
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	g = p
	D = l
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	q = f
	r = D
p:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = P
	s = T
	t = Q
	u = R
	v = S
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 20
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = aa
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto a
	}
	if o&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	x = w + 556
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	i = x
	c = o
	j = ac
	k = w
	goto h
i:
	if j != 0 {
		g = j
		D = k
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+552)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y+12))))
	z = 0
	A = base.B2i32(ae&128 == z)
	if A != z {
		p = A
		l = y
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 == 30 {
		goto t
	}
	B = c
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	m.StepsLeft = b
	return
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = ag
	goto u
k:
	m.StepsLeft = b - 1
	Fn1467(m, l, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		F = f
		G = p
		H = l
		I = 0
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(g+4)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	q = am
	r = al
	goto p
q:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		F = q
		G = g
		H = r
		I = E
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto a
}
func Fn1502(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, w, x, y, z, A, f, B, C, b, g, D, E, F, G, H int32
	var I, J, h, K, L, i, N, j, e, O, P, k, Q, l, R, S int32
	var n, T, U, o, V, W, X, Y, p, q, Z, r, s, aa, t, u int32
	var ab, ac, ad, ae, af, ag, ah, ai, v, aj, ak, al int32
	d = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	b = l0
	g = d
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	h = d
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	j = d
	e = g
g:
	O = m.G1
	if O == 0 {
		goto h
	}
i:
	U = m.G1
	o = 0
	if base.B2i32(U == o)|base.B2i32(h == o) != 0 {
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
a:
	m.StepsLeft = c
	return
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = B
	g = C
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
	v = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 8
	m.StepsLeft = c
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
	goto e
f:
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	i = *(*int32)(unsafe.Add(a, uint32(L+552)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	j = base.B2i32(N&8 == 0)
	e = i
	goto g
h:
	if j != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	k = b & 65535
	Q = base.I32_div_u_s(k, int32(640))
	l = P + Q<<2
	R = *(*int32)(unsafe.Add(a, uint32(l+456)))
	S = base.I32_div_u_s(k, int32(20))
	n = int32(1) << (uint(S) % 32)
	if R&n == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l+1280)))
	if T&n != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn1503(m, e, b)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto o
	}
	goto k
l:
	m.StepsLeft = c
	return
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y&32 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	q = b & 65535
	Z = base.I32_div_u_s(q, int32(640))
	r = p + Z<<2 + 1692
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = base.I32_div_u_s(q, int32(20))
	t = int32(1) << (uint(aa) % 32)
	if s&t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(t) | int64(s))
	u = p + 12
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ac = ab | 2
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ac)
	goto a
}
func Fn1507(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, D, E, F, G, H, i, I, J, K, b, q, r, L, N, O int32
	var P, Q, R, S, j, T, U, k, V, W, X, l, Y, s, d, e int32
	var Z, t, aa, ab, f, ac, g, u, v, n, w, o, ad, ae, x, y int32
	var af, z, ag, A, B, C, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	h = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	b = l0
	q = h
	r = h
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	j = h
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	d = q
	e = r
h:
	Z = m.G1
	t = 0
	if base.B2i32(Z == t)|base.B2i32(j == t) != 0 {
		goto i
	}
	f = d
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	x = f
	y = e
l:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = c
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = I
	q = K
	r = J
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = C
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
	m.StepsLeft = c
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	j = S
	goto f
g:
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	k = *(*int32)(unsafe.Add(a, uint32(U+552)))
	V = *(*int32)(unsafe.Add(a, uint32(k+444)))
	if uint32(b) < uint32(V) {
		goto a
	}
	W = base.I32_rem_u_s(b, int32(20))
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(k+448)))
	if uint32(X) < uint32(b) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+432)))
	if l != 0 {
		goto n
	}
	s = 0
o:
	d = s
	e = l + 8
	goto h
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	s = Y
	goto o
i:
	m.StepsLeft = c - 1
	aa = Fn6027(m, b, e, d, 4, 939)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		A = d
		B = e
		C = 0
		goto b
	}
	f = aa
	goto j
k:
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if uint32(b) < uint32(v) {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(v+n*u) <= uint32(b) {
		goto a
	}
	w = 65532
	o = b & w
	ad = base.I32_rem_u_s(o, int32(20))
	ae = base.I32_rem_u_s((o-ad)&w, n)
	if ae != 0 {
		goto a
	}
	x = n
	y = o
	goto l
m:
	m.StepsLeft = c - 1
	Fn5141(m, b)
	a = m.M
	c = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		A = x
		B = y
		C = z
		goto b
	}
	goto a
	goto a
}
func Fn1510(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, C, D, E, F, G, g, H, I, J, K, k, l, s, t, L int32
	var N, O, P, Q, R, S, n, T, U, d, V, o, u, W, h, e int32
	var b, p, X, v, Y, Z, aa, w, ab, x, q, r, ac, ad, y, ae int32
	var af, z, A, B, ag, ah, ai, aj, ak, al, i, am, an, ao int32
	var f int64
	_ = ad
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	k = l0
	l = l1
	s = j
	t = j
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
	e = l
	b = s
	p = t
g:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(n == v) != 0 {
		goto h
	}
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	q = h
	r = e
k:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
m:
	af = m.G1
	if af == 0 {
		goto n
	}
o:
	m.StepsLeft = c
	return
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = H
	l = I
	s = J
	t = K
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	m.StepsLeft = c
	return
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
	d = U + -64
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	o = *(*int32)(unsafe.Add(a, uint32(V+552)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	u = o + 12
	W = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	h = W
	e = u
	b = d
	p = o
	goto g
h:
	m.StepsLeft = c - 1
	Fn1511(m, p)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		z = h
		A = e
		B = 0
		goto a
	}
	goto i
j:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	w = 16
	ab = aa | w
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ab)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(h&w == 0))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	x = b + 4
	q = x
	r = x
	goto k
l:
	m.StepsLeft = c - 1
	ad = Fn1161(m, 953, q, 954, r)
	a = m.M
	c = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = q
		A = r
		B = y
		goto a
	}
	goto m
n:
	m.G0 = b - -64
	goto o
}
func Fn1542(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, e, i, j, f, g, k, b int32
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = h & 31
c:
	switch d {
	case 0:
		b = 16877528
		goto a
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
	return 16815667
a:
	return b
C:
	k = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[23])))
	b = k
	goto a
b:
	c = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(c) <= 5)&(int32(base.Ui32(int32(43))>>(uint(c)%32))&1) != 0 {
		goto C
	}
	d = l0&1 | 20
	goto c
o:
	e = 16884055
	if l0 == 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 2 < uint32(i-1) {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f != 0 {
		goto D
	}
	g = 16884055
E:
	return g
A:
	return 16878078
B:
	return 16882896
z:
	return 16870844
y:
	return 16872727
x:
	return 16876676
w:
	return 16874004
v:
	return 16874114
u:
	return 16877245
t:
	return 16877065
s:
	return 16874449
r:
	return 16875018
q:
	return 16868700
p:
	return 16875593
n:
	return 16877853
m:
	return 16874013
l:
	return 16870322
k:
	return 16875545
j:
	return 16868561
i:
	return 16872547
h:
	return 16876164
g:
	return 16870347
f:
	return 16877780
e:
	return 16870799
d:
	return 16870331
D:
	g = f
	goto E
}
func Fn1582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, x, ab, y, ac, ad, ae, af, ag, ah, ai, z int32
	var aj, ak, d, al, f, k, A, c, B, l, am, C, n, D, E, F int32
	var g, o, an, G, p, ao, ap, aq, ar, as, q, at, au, H, I, av int32
	var aw, ax, ay, az, aA, aB, r, aC, aD, aE, h, s, aF, J, aG, aH int32
	var e, aI, aJ, K, aK, aL, L, N, aM, aN, aO, aP, aQ, aR, t, aS int32
	var aT, aU, O, aV, P, aW, aX, aY, aZ, a0, a1, a2, Q, a3, a4, a5 int32
	var a6, R, i, S, a7, a8, a9, ba, u, T, U, bb, V, j, v, bc float64
	var w float64
	W = m.G1
	if W == 2 {
		goto d
	}
	y = l0
	R = float64(0)
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	z = 0
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	o = y
	v = R
i:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(z == G) != 0 {
		goto j
	}
	P = o
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = *(*float64)(unsafe.Add(a, uint32(x)+4))
	y = ab
	R = a6
	goto e
m:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*float64)(unsafe.Add(a, uint32(Q)+4)) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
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
	z = ai
	goto g
h:
	i = float64(0)
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	d = *(*int32)(unsafe.Add(a, uint32(ak+552)))
	al = *(*int32)(unsafe.Add(a, uint32(d+472)))
	if al == 0 {
		g = d
		j = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+488)))
	if f == 0 {
		g = d
		j = i
		goto a
	}
	k = f & 3
	A = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if uint32(f) < 4 {
		goto n
	}
	c = A + 128
	B = 0
	S = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(c-120)))
	a8 = *(*float64)(unsafe.Add(a, uint32(c-80)))
	a9 = *(*float64)(unsafe.Add(a, uint32(c-40)))
	ba = *(*float64)(unsafe.Add(a, uint32(c)))
	u = base.F64_add(base.F64_add(base.F64_add(base.F64_add(S, a7), a8), a9), ba)
	l = B + 4
	if f&-4 != l {
		c = c + 160
		B = l
		S = u
		goto o
	}
	am = base.B2i32(k == 0)
	if k == 0 {
		g = am
		j = u
		goto a
	}
	C = l
	T = u
p:
	n = A + C*40 + 8
	D = k
	U = T
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*float64)(unsafe.Add(a, uint32(n)))
	V = base.F64_add(U, bb)
	E = n + 40
	F = D - 1
	if F != 0 {
		n = E
		D = F
		U = V
		goto q
	}
	g = E
	j = V
a:
	o = g
	v = j
	goto i
n:
	C = 0
	T = i
	goto p
j:
	p = 0
	ao = m.G1
	if ao == 2 {
		goto r
	}
	w = v
	H = p
	I = p
s:
	av = m.G1
	if av == 2 {
		goto t
	}
	r = p
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	h = H
	s = I
w:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(r == J) != 0 {
		goto x
	}
	e = h
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
A:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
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
b:
	aV = m.G1
	if aV == 1 {
		goto m
	}
	P = O
	goto k
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	bc = *(*float64)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	w = bc
	H = au
	I = at
	goto s
c:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = N
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(t))) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	O = 0
	goto b
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	r = aB
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	h = aE
	s = aD
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn1440(m, h, s, 4, 16)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		L = h
		N = 0
		goto c
	}
	e = aG
	goto y
z:
	*(*float64)(unsafe.Add(a, uint32(e+8))) = w
	goto A
B:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	K = 1
	aK = m.G1
	if aK == K {
		L = e
		N = K
		goto c
	}
	goto C
D:
	O = e
	goto b
l:
	m.StepsLeft = b
	return P
}
func Fn1592(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var g, n, o, E, h, p, q, e, c, i, f, r, b, j, s, k int32
	var F, t, G, u, H, I, J, v, l, w, x, y, z, A, K, B int32
	var C, L, D, N int32
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	n = g + 4
	o = base.I32_rem_u_s(n, int32(20))
	if o == 0 {
		E = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
		e = E
		c = n
	} else {
		h = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
		p = g - o
		q = p + 24
		if 19 < uint32(q&65532-20) {
			e = h
			c = q
		} else {
			e = h
			c = h + p + 4
		}
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = c
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = l0
	i = base.I32_extend16_s(e)
	f = base.I32_div_u_s(g-c+65536, i)
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(f)
	r = f*i + c
	if uint32(c) < uint32(r) {
		j = c
		k = 0
		b = j
		s = k
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = 0
			F = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
			t = b & 65535
			G = base.I32_div_u_s(t, int32(320))
			u = F + G<<2 + 2516
			H = *(*int32)(unsafe.Add(a, uint32(u)))
			I = base.I32_div_u_s(t, int32(20))
			*(*int32)(unsafe.Add(a, uint32(u))) = H & int32(int64(int32(3)<<(uint(I<<1)%32))^int64(int32(-1)))
			*(*int32)(unsafe.Add(a, uint32(b+4))) = s
			J = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = J & -33
			v = b + i
			if uint32(v) < uint32(r) {
				j = v
				k = b
				b = j
				s = k
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1+32))) = b
	} else {
	}
	l = l1 + 36
	w = 40
	*(*int32)(unsafe.Add(a, uint32(l))) = l0 + w
	x = l0 + 44
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l1+w))) = y
	z = 4
	*(*uint16)(unsafe.Add(a, uint32(l1+z))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	A = l0 + z
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = K + B
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	C = l0 - -64
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = L + B
	D = l0 + 68
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = N + f&65535
	m.StepsLeft = d
	return
}
func Fn1636(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, c, B, C, D int32
	var E, ai, aj, ak, al, am, an, ao, k, ap, aq, ar, as, F, G, at int32
	var H, I, J, l, n, d, q, au, K, L, av, aw, ax, ay, az, h int32
	var aA, aB, aC, aD, aE, r, s, t, u, N, aF, aG, aH, aI, aJ, aK int32
	var aL, O, aM, v, P, aN, Q, R, w, x, aO, S, o, T, aP, aQ int32
	var U, aR, aS, aT, aU, aV, aW, aX, i, aY, aZ, a0, V, a1, e, a2 int32
	var p, a3, a4, W, a5, a6, a7, a8, X, a9, y, z, A, ba, bb, bc int32
	var bd, be, bf, j, bg, bh, bi int32
	f = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	B = f
	C = f
	D = f
	E = f
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	k = f
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	l = B
	n = C
	d = D
	q = E
i:
	au = m.G1
	K = 0
	if base.B2i32(au == K)|base.B2i32(k == K) != 0 {
		goto j
	}
	e = n
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	p = l
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
	X = c
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = ad
	B = ae
	C = ah
	D = af
	E = ag
	goto e
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = A
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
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
	k = ao
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 32768
	if G == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+24)))
	H = at
u:
	if H != 0 {
		goto v
	}
	I = 48
w:
	if G != 0 {
		goto x
	}
	J = 48
y:
	l = J
	n = ar
	d = aq
	q = as
	goto i
t:
	H = int32(uint32(F)>>16) & 15
	goto u
v:
	I = 44
	goto w
x:
	J = I
	goto y
j:
	L = 0
	av = m.G1
	if av == 2 {
		goto z
	}
	r = q
	s = n
	t = 8
	u = l
	N = L
A:
	aF = m.G1
	if aF == 2 {
		goto B
	}
	O = L
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	w = r
	x = N
E:
	aO = m.G1
	S = 0
	if base.B2i32(aO == S)|base.B2i32(O == S) != 0 {
		goto F
	}
	U = w
G:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		y = l
		z = n
		A = 0
		goto b
	}
	e = V
	goto k
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = aA
	s = aB
	t = aC
	u = aD
	N = aE
	goto A
I:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = o
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	V = 0
	goto c
B:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto C
D:
	v = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if v != 0 {
		goto J
	}
	Q = v
	R = 0
K:
	w = Q
	x = R
	goto E
J:
	P = v + 12
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	R = aN
	goto K
F:
	o = 0
	T = 1
	m.StepsLeft = b - 1
	aP = Fn1438(m, x, s, t, o, o, o, T, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == T {
		goto I
	}
	U = aP
	goto G
H:
	V = U
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	p = base.B2i32(d == 0)
	goto m
n:
	if p != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn1499(m, e, d)
	a = m.M
	b = m.StepsLeft
	W = 1
	a5 = m.G1
	if a5 == W {
		y = p
		z = e
		A = W
		goto b
	}
	goto a
q:
	m.StepsLeft = b - 1
	a7 = Fn1635(m, e, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		y = p
		z = e
		A = 2
		goto b
	}
	X = a7
	goto r
s:
	m.StepsLeft = b
	return X
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, ar, as, at, au, av, q, aw, ax, ay, az, r, e, g, Z, aA int32
	var aB, aC, aD, aE, aF, aG, s, aH, aI, t, u, aJ, aa, aK, aL, F int32
	var aM, i, aN, f, ab, G, H, I, aO, j, aP, aQ, aR, aS, aT, k int32
	var aU, aV, aW, aX, aY, c, ac, ad, J, K, aZ, a0, a1, a2, a3, a4 int32
	var a5, v, a6, ae, w, x, a7, af, a8, ag, a9, ba, d, bb, y, L int32
	var z, A, bc, ah, ai, B, C, bd, aj, be, bf, ak, bg, al, N, bh int32
	var bi, am, bj, an, ao, O, P, bk, bl, bm, bn, ap, h, bo, Q, R int32
	var S, T, U, bp, bq, br, bs, bt, bu, l, bv, bw, bx, aq, by, D int32
	var n, bz, o, p, bA, bB, bC, V, W, X, bD, bE, bF, bG, bH, bI int32
	var E, bJ, bK, bL int32
	Y = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	r = l0
	e = l1
	g = l2
	Z = Y
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	s = Y
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	u = Z
l:
	aJ = m.G1
	aa = 0
	if base.B2i32(aJ == aa)|base.B2i32(s == aa) != 0 {
		goto m
	}
	F = r
n:
	aM = m.G1
	if aM != 0 {
		goto o
	}
	i = F & -3
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	H = i
	I = e
r:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	D = H
	n = I
c:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	o = D
	p = n
b:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	bC = m.G1
	if bC == 0 {
		goto x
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
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aw
	e = az
	g = ax
	Z = ay
	goto h
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = X
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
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
	s = aG
	goto j
k:
	aI = m.G0
	t = aI - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	aK = Fn5058(m, 2, u)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		V = r
		W = e
		X = 0
		goto d
	}
	F = aK
	goto n
o:
	i = F
	goto p
q:
	if i == 0 {
		goto y
	}
	if g == 0 {
		o = i
		p = e
		goto b
	}
	if g&3 != 0 {
		o = i
		p = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = f & 31
	if ab == 27 {
		o = f
		p = e
		goto b
	}
	if f&2048 != 0 {
		o = f
		p = e
		goto b
	}
	G = 2
	if ab != 5 {
		D = f
		n = G
		goto c
	}
	if f&49152 == 0 {
		D = f
		n = G
		goto c
	}
	H = f
	I = G
	goto r
y:
	D = i
	n = 0
	goto c
s:
	j = 0
	aP = m.G1
	if aP == 2 {
		goto z
	}
	c = g
	ac = j
	ad = j
	J = j
	K = j
A:
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	v = j
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	w = ac
	x = ad
E:
	a7 = m.G1
	if x != 0 {
		goto F
	}
	af = 1
G:
	if af == 0 {
		h = w
		goto a
	}
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(v == ag) != 0 {
		goto H
	}
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	y = w
	L = x
	z = J
	A = K
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	B = y
	C = L
M:
	bd = m.G1
	if C != 0 {
		goto N
	}
	aj = 1
O:
	if aj != 0 {
		goto P
	}
	N = B
Q:
	bh = m.G1
	if bh == 0 {
		goto R
	}
	an = N
	ao = C
S:
	O = an
	P = ao
T:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(v == 2) != 0 {
		goto U
	}
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	ap = O
X:
	h = ap
a:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
f:
	aq = 1
	by = m.G1
	if by == aq {
		V = H
		W = I
		X = aq
		goto d
	}
	goto t
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aU
	ac = aY
	ad = aV
	J = aX
	K = aW
	goto A
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = U
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	goto f
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	v = a5
	goto C
D:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ae
	x = base.B2i32(ae&1074321408 == 0)
	goto E
F:
	af = a7
	goto G
H:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		Q = w
		R = x
		S = J
		T = K
		U = 0
		goto e
	}
	goto I
J:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		h = d
		goto a
	}
	if d&1073745920 == 0 {
		h = d
		goto a
	}
	if c == 0 {
		h = d
		goto a
	}
	if c&3 != 0 {
		h = d
		goto a
	}
	if d&31 == 27 {
		h = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = d
	L = 1
	z = base.B2i32(uint32(d&532676608) < 12582912)
	A = bb
	goto K
L:
	if z != 0 {
		O = y
		P = L
		goto T
	}
	ah = 127
	ai = int32(uint32(y)>>22) & ah
	B = ai
	C = base.B2i32(ai != ah)
	goto M
N:
	aj = bd
	goto O
P:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(v == 1) != 0 {
		goto Z
	}
	al = B
aa:
	N = al
	goto Q
Z:
	m.StepsLeft = b - 1
	bf = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bg = m.G1
	if bg == ak {
		Q = B
		R = C
		S = z
		T = A
		U = ak
		goto e
	}
	al = bf
	goto aa
R:
	m.StepsLeft = b - 1
	bi = Fn611(m, N)
	a = m.M
	b = m.StepsLeft
	am = bi + 12
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bj
	goto S
U:
	m.StepsLeft = b - 1
	Fn3975(m, c, A, 0, P)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Q = O
		R = P
		S = z
		T = A
		U = 2
		goto e
	}
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bn
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -3145729
	goto f
u:
	m.G0 = u + 16
	m.StepsLeft = b
	return n
v:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		V = o
		W = p
		X = 2
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, B, C, D, E, F, g, G, H, I, J, c, h, r, v, K int32
	var L, N, O, P, Q, R, d, S, T, i, U, j, e, V, k, W int32
	var w, X, Y, f, Z, aa, ab, x, ac, y, s, ad, ae, af, t, ag int32
	var l, ah, ai, aj, z, A, ak, n, o, p, al, am, an, ao, ap, aq int32
	var q, ar, as, at int32
	u = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	c = l0
	h = l1
	r = l2
	v = u
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	d = u
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	j = r
	e = v
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	k = j
i:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(d == w) != 0 {
		goto j
	}
	f = k
k:
	Z = m.G1
	if base.B2i32(Z == 0)&base.B2i32(f != -1) != 0 {
		A = f
		goto l
	}
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
	y = f
n:
	s = y
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 2) != 0 {
		goto p
	}
	t = c
q:
	ag = m.G1
	if ag != 0 {
		goto r
	}
	l = e + 8
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
	z = l
u:
	A = z
l:
	ak = m.G1
	if ak == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = G
	h = J
	r = H
	v = I
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = p
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	d = R
	goto e
f:
	T = m.G0
	i = T - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j = U & 128
	e = i
	goto g
h:
	if j != 0 {
		s = j
		goto o
	}
	k = e + 8
	goto i
j:
	m.StepsLeft = b - 1
	X = Fn1640(m, c, h, 1026, k)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		n = c
		o = k
		p = 0
		goto a
	}
	f = X
	goto k
m:
	m.StepsLeft = b - 1
	ab = Fn1638(m, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		n = c
		o = f
		p = x
		goto a
	}
	y = ab
	goto n
p:
	m.StepsLeft = b - 1
	ae = Fn1638(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		n = c
		o = s
		p = 2
		goto a
	}
	t = ae
	goto q
r:
	l = s
	goto s
t:
	m.StepsLeft = b - 1
	ai = Fn3956(m, t, h, 1026, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		n = t
		o = l
		p = 3
		goto a
	}
	z = ai
	goto u
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn1703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, al, am, an, ao, ap, B, aq, ar, as, d, f, R, at, au, av int32
	var aw, ax, ay, az, p, aA, i, aB, j, S, h, T, aC, aD, U, k int32
	var aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, aN, c, V, W, C, D int32
	var aO, aP, aQ, aR, aS, aT, aU, q, aV, X, r, s, aW, Y, aX, Z int32
	var aY, aZ, e, a0, t, E, u, v, a1, aa, ab, w, x, a2, ac, a3 int32
	var a4, ad, a5, ae, F, a6, a7, af, a8, ag, ah, G, H, a9, ba, bb int32
	var bc, ai, g, bd, I, J, K, L, N, be, bf, bg, bh, bi, bj, n int32
	var bk, bl, bm, bn, bo, bp, aj, y, bq, z, br, bs, ak, bt, bu, o int32
	var bv, bw, bx, O, P, by, bz, bA, bB, bC, bD, Q, bE, bF, bG int32
	A = 0
	al = m.G1
	if al == 2 {
		goto h
	}
	d = l0
	f = l1
	R = A
i:
	at = m.G1
	if at == 2 {
		goto j
	}
	p = A
k:
	aA = m.G1
	if aA != 0 {
		goto l
	}
	i = base.B2i32(d == 0)
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	h = i
	T = A
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
q:
	aD = m.G1
	U = 0
	if base.B2i32(aD == U)|base.B2i32(p == U) != 0 {
		goto r
	}
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	aj = h
u:
	y = aj
f:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	z = y
w:
	br = m.G1
	if br == 0 {
		goto x
	}
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
c:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	o = z
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(p == 2) != 0 {
		goto B
	}
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+4))
	as = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d = aq
	f = ar
	R = as
	goto i
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	m.StepsLeft = b
	return 0
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	p = az
	goto k
l:
	i = R
	goto m
n:
	if i != 0 {
		o = i
		goto b
	}
	if d&3 != 0 {
		o = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	S = j & 31
	if S == 27 {
		o = j
		goto b
	}
	if j&2048 != 0 {
		o = j
		goto b
	}
	h = j
	T = base.B2i32(S != 5)
	goto o
p:
	if T != 0 {
		y = h
		goto f
	}
	if h&49152 == 0 {
		y = h
		goto f
	}
	goto q
r:
	k = 0
	aE = m.G1
	if aE == 2 {
		goto E
	}
	c = d
	V = k
	W = k
	C = k
	D = k
F:
	aO = m.G1
	if aO == 2 {
		goto G
	}
	q = k
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	r = V
	s = W
J:
	aW = m.G1
	if s != 0 {
		goto K
	}
	Y = 1
L:
	if Y == 0 {
		g = r
		goto a
	}
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(q == Z) != 0 {
		goto M
	}
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
	t = r
	E = s
	u = C
	v = D
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	w = t
	x = E
R:
	a2 = m.G1
	if x != 0 {
		goto S
	}
	ac = 1
T:
	if ac != 0 {
		goto U
	}
	F = w
V:
	a6 = m.G1
	if a6 == 0 {
		goto W
	}
	ag = F
	ah = x
X:
	G = ag
	H = ah
Y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(q == 2) != 0 {
		goto Z
	}
aa:
	bb = m.G1
	if bb == 0 {
		goto ab
	}
	ai = G
ac:
	g = ai
a:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
g:
	bn = m.G1
	if bn == 1 {
		O = h
		P = 0
		goto d
	}
	goto s
E:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aJ
	V = aN
	W = aK
	C = aM
	D = aL
	goto F
e:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = N
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	goto g
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	q = aU
	goto H
I:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	r = X
	s = base.B2i32(X&1074321408 == 0)
	goto J
K:
	Y = aW
	goto L
M:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		I = r
		J = s
		K = C
		L = D
		N = 0
		goto e
	}
	goto N
O:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		g = e
		goto a
	}
	if e&1073745920 == 0 {
		g = e
		goto a
	}
	if c == 0 {
		g = e
		goto a
	}
	if c&3 != 0 {
		g = e
		goto a
	}
	if e&31 == 27 {
		g = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = e
	E = 1
	u = base.B2i32(uint32(e&532676608) < 12582912)
	v = a0
	goto P
Q:
	if u != 0 {
		G = t
		H = E
		goto Y
	}
	aa = 127
	ab = int32(uint32(t)>>22) & aa
	w = ab
	x = base.B2i32(ab != aa)
	goto R
S:
	ac = a2
	goto T
U:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(q == 1) != 0 {
		goto ae
	}
	ae = w
af:
	F = ae
	goto V
ae:
	m.StepsLeft = b - 1
	a4 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a5 = m.G1
	if a5 == ad {
		I = w
		J = x
		K = u
		L = v
		N = ad
		goto e
	}
	ae = a4
	goto af
W:
	m.StepsLeft = b - 1
	a7 = Fn611(m, F)
	a = m.M
	b = m.StepsLeft
	af = a7 + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	ah = a8
	goto X
Z:
	m.StepsLeft = b - 1
	Fn3975(m, c, v, 0, H)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		I = G
		J = H
		K = u
		L = v
		N = 2
		goto e
	}
	goto aa
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = bc
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = g & -3145729
	goto g
t:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = bp
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = y & -16385
	z = base.B2i32(f == 0)
	goto w
x:
	if z != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn1499(m, d, f)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		O = z
		P = ak
		goto d
	}
	goto c
A:
	m.StepsLeft = b
	return f
B:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		O = o
		P = 2
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	t = aB
	goto w
x:
	m.StepsLeft = b - 1
	aD = Fn169(m, t, k)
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
	aV = Fn1650(m, v, n, q)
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
	aY = Fn183(m, g, o)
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
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, a9, ba, bb, bc, bd, B, be, bf, bg, bh, aw, ai, aj, j, bi int32
	var bj, bk, bl, bm, bn, bo, k, bp, bq, C, l, D, br, ax, ak, bs int32
	var bt, bu, bv, bw, ay, bx, by, E, az, bz, bA, bB, bC, bD, bE, bF int32
	var aA, bG, aB, e, aC, bH, bI, bJ, aD, bK, bL, al, bM, aE, bN, bO int32
	var bP, bQ, bR, bS, bT, aF, bU, bV, bW, aG, bX, aH, bY, bZ, n, F int32
	var b0, G, b1, b2, b3, b4, b5, o, b6, b7, b8, b9, ca, c, g, am int32
	var aI, an, cb, cc, cd, ce, cf, cg, ch, p, ci, cj, aJ, d, ck, aK int32
	var cl, cm, h, cn, co, q, cp, cq, aL, cr, cs, aM, ct, ao, ap, cu int32
	var cv, aN, cw, aq, cx, ar, r, cy, cz, cA, H, I, cB, cC, cD, aO int32
	var as, aP, cE, cF, at, cG, cH, cI, J, K, L, N, O, cJ, cK, cL int32
	var cM, cN, cO, s, cP, cQ, cR, aQ, aR, cS, P, cT, Q, cU, cV, cW int32
	var cX, cY, R, cZ, c0, c1, c2, t, aS, aT, u, c3, c4, c5, c6, c7 int32
	var c8, c9, i, da, db, aU, dc, S, v, dd, T, de, aV, df, au, dg int32
	var dh, aW, di, f, dj, dk, w, dl, dm, dn, U, do, dp, dq, V, dr int32
	var ds, dt, aX, du, dv, x, y, z, A, dw, dx, dy, dz, dA, dB, W int32
	var dC, dD, dE, aY, dF, X, dG, av, dH, dI, Y, dJ, aZ, dK, dL, dM int32
	var dN, dO, a0, dP, dQ, Z, a1, dR, dS, dT, dU, dV, dW, dX, a2, dY int32
	var dZ, aa, ab, d0, a3, d1, d2, a4, d3, d4, d5, d6, d7, d8, d9, a5 int32
	var ea, eb, ec, a6, ed, a7, a8, ee, ac, ad, ae, af, ef, eg, eh, ei int32
	var ej, ek, ag, el, em, en int32
	_ = ds
	ah = 0
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	aw = l0
	ai = l1
	aj = ah
	j = ah
k:
	bi = m.G1
	if bi == 2 {
		goto l
	}
	k = ah
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	l = aw
	D = ai
o:
	br = m.G1
	ax = 0
	if base.B2i32(br == ax)|base.B2i32(k == ax) != 0 {
		goto p
	}
	aH = D
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	n = aH
	F = aj
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	P = F
u:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	X = P
w:
	dG = m.G1
	if dG != 0 {
		goto x
	}
	av = base.B2i32(X == 2)
y:
	dH = m.G1
	if dH == 0 {
		goto z
	}
	Y = n
A:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	a7 = Y
C:
	a8 = a7
D:
	ee = m.G1
	if ee == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	bf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aw = be
	ai = bh
	aj = bf
	j = bg
	goto k
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = af
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	m.StepsLeft = b
	return 0
l:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	k = bo
	goto m
n:
	bq = m.G0
	C = bq - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ai
	l = C
	D = C + 12
	goto o
p:
	ak = 0
	bs = m.G1
	if bs == 2 {
		goto F
	}
	E = D
	az = ak
G:
	bz = m.G1
	if bz == 2 {
		goto H
	}
	aA = ak
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	e = az
	aC = ak
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
M:
	bJ = m.G1
	aD = 0
	if base.B2i32(bJ == aD)|base.B2i32(aA == aD) != 0 {
		goto N
	}
	al = e
O:
	bM = m.G1
	if bM == 0 {
		goto P
	}
Q:
	aE = al
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		ac = D
		ad = aj
		ae = j
		af = 0
		goto b
	}
	aH = aG
	goto q
F:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	by = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	E = bx
	az = by
	goto G
T:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aG = 0
	goto d
H:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aA = bF
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	e = aB
	aC = base.B2i32(aB == 0)
	goto K
L:
	if aC != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI&31 == 5 {
		aE = e
		goto R
	}
e:
	goto M
N:
	m.StepsLeft = b - 1
	bK = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto T
	}
	al = bK
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(E))) = al
	goto Q
S:
	aG = aE
	goto d
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = 2
	F = bZ
	goto s
t:
	G = 0
	b1 = m.G1
	if b1 == 2 {
		goto U
	}
	c = F
	g = 16843524
	am = G
	aI = G
	an = G
V:
	cb = m.G1
	if cb == 2 {
		goto W
	}
	p = G
X:
	ci = m.G1
	if ci == 0 {
		goto Y
	}
	d = aI
Z:
	ck = m.G1
	aK = 0
	if base.B2i32(ck == aK)|base.B2i32(p == aK) != 0 {
		goto aa
	}
	h = am
ab:
	cn = m.G1
	if cn == 0 {
		goto ac
	}
	q = an
ad:
	cp = m.G1
	if cp == 0 {
		goto ae
	}
	ap = h
af:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto ag
	}
	aq = c
ah:
	cx = m.G1
	if cx == 0 {
		goto ai
	}
	ar = aq
	r = ap
f:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	H = ar
	I = g
ak:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 2) != 0 {
		goto al
	}
am:
	cD = m.G1
	if cD == 0 {
		goto an
	}
	aO = H
	as = I
	aP = r
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	at = aO
aq:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(p == 3) != 0 {
		goto ar
	}
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = 1
	cS = m.G1
	if cS == aR {
		ac = n
		ad = F
		ae = j
		af = aR
		goto b
	}
	P = aQ
	goto u
U:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = b6
	g = ca
	am = b7
	aI = b8
	an = b9
	goto V
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = O
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = N
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aQ = 0
	goto g
W:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	p = ch
	goto X
Y:
	cj = m.G0
	aJ = cj - 32
	m.G0 = aJ
	d = aJ
	goto Z
aa:
	m.StepsLeft = b - 1
	cl = Fn606(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		J = c
		K = g
		L = am
		N = an
		O = 0
		goto c
	}
	h = cl
	goto ab
ac:
	co = *(*int32)(unsafe.Add(a, uint32(h+12)))
	q = base.B2i32(co != 1)
	goto ad
ae:
	if q != 0 {
		ar = c
		r = h
		goto f
	}
	m.StepsLeft = b - 1
	cq = Fn601(m, h)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		ar = c
		r = h
		goto f
	}
	aL = c + 12
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr&32 != 0 {
		goto au
	}
	aM = aL
av:
	ct = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	ao = Fn6036(m, aM, 0, ct)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		aO = c
		as = g
		aP = ao
		goto ao
	}
	ap = ao
	goto af
au:
	cs = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cs
	goto av
ag:
	m.StepsLeft = b - 1
	cv = Fn4061(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cw = m.G1
	if cw == aN {
		J = c
		K = g
		L = ap
		N = q
		O = aN
		goto c
	}
	aq = cv
	goto ah
ai:
	m.G0 = d + 32
	aQ = aq
	goto g
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cz
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	H = cA
	I = d + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1016(m, H, 16802718, I)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		J = H
		K = I
		L = r
		N = q
		O = 2
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	at = cF
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, at, 16835888, d)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		J = at
		K = as
		L = aP
		N = q
		O = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Q = 0
	cU = m.G1
	if cU == 2 {
		goto aw
	}
	t = P
	aS = Q
	aT = Q
	u = Q
ax:
	c3 = m.G1
	if c3 == 2 {
		goto ay
	}
	i = Q
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
	S = aS
	v = aT
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	T = S
aD:
	de = m.G1
	aV = 0
	if base.B2i32(de == aV)|base.B2i32(i == aV) != 0 {
		goto aE
	}
aF:
	au = T
aG:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(i == 1) != 0 {
		goto aH
	}
	f = t
aI:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	w = au
aK:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(i == 2) != 0 {
		goto aL
	}
	U = u
aM:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto aN
	}
	V = f
aO:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 4) != 0 {
		goto aP
	}
aQ:
	aX = V
aR:
	du = m.G1
	if du == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		ac = n
		ad = P
		ae = j
		af = 2
		goto b
	}
	X = aY
	goto w
aw:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = cZ
	aS = c0
	aT = c1
	u = c2
	goto ax
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = A
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = z
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	aY = 0
	goto h
ay:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	i = c9
	goto az
aA:
	db = m.G0
	aU = db - 16
	m.G0 = aU
	dc = *(*int32)(unsafe.Add(a, _consts[26]))
	S = dc
	v = aU
	goto aB
aC:
	if S != 0 {
		au = S
		goto aG
	}
	T = v + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5339(m, T)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		x = t
		y = T
		z = u
		A = 0
		goto a
	}
	goto aF
aH:
	m.StepsLeft = b - 1
	dh = Fn5938(m, t)
	a = m.M
	b = m.StepsLeft
	aW = 1
	di = m.G1
	if di == aW {
		x = t
		y = au
		z = u
		A = aW
		goto a
	}
	f = dh
	goto aI
aJ:
	if f != 0 {
		m.StepsLeft = b - 1
		dk = Fn6046(m, f)
		a = m.M
		b = m.StepsLeft
		w = dk
		goto aK
	}
	aX = 2
	goto aR
aL:
	m.StepsLeft = b - 1
	dm = Fn643(m)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		x = f
		y = w
		z = u
		A = 2
		goto a
	}
	U = dm
	goto aM
aN:
	m.StepsLeft = b - 1
	dp = Fn4022(m, f, w, U)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		x = f
		y = w
		z = U
		A = 3
		goto a
	}
	V = dp
	goto aO
aP:
	m.StepsLeft = b - 1
	ds = Fn2812(m, V)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		x = V
		y = w
		z = U
		A = 4
		goto a
	}
	goto aQ
aS:
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	if dv == 0 {
		goto aT
	}
aU:
	m.G0 = v + 16
	aY = aX
	goto h
aT:
	m.StepsLeft = b - 1
	Fn5342(m, v+12)
	a = m.M
	b = m.StepsLeft
	goto aU
x:
	av = j
	goto y
z:
	if av != 0 {
		a8 = n
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = dI
	goto A
B:
	aZ = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	Z = X
	a1 = aZ
aW:
	dR = m.G1
	if dR == 2 {
		goto aX
	}
	a2 = aZ
aY:
	dY = m.G1
	if dY == 0 {
		goto aZ
	}
	ab = a1
a0:
	d0 = m.G1
	a3 = 0
	if base.B2i32(d0 == a3)|base.B2i32(a2 == a3) != 0 {
		goto a1
	}
	a4 = Z
a2:
	d3 = m.G1
	if d3 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		ac = Y
		ad = X
		ae = av
		af = 3
		goto b
	}
	a7 = a6
	goto C
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(a0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = dP
	a1 = dQ
	goto aW
a4:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ab
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	a6 = 0
	goto i
aX:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	a2 = dX
	goto aY
aZ:
	dZ = m.G0
	aa = dZ - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y
	ab = aa
	goto a0
a1:
	m.StepsLeft = b - 1
	d1 = Fn171(m, 2, ab)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto a4
	}
	a4 = d1
	goto a2
a3:
	m.G0 = ab + 16
	a6 = a4
	goto i
E:
	m.G0 = l + 16
	m.StepsLeft = b
	return a8
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, E, F, G, H, I, q, J, K, L, c, d, v, N, O, P int32
	var Q, R, S, T, e, U, V, w, h, x, W, y, X, Y, Z, i int32
	var aa, z, ab, ac, f, ad, A, j, ae, r, af, ag, B, C, s, ah int32
	var ai, k, aj, ak, al, g, l, am, D, an, ao, n, o, p, ap, aq int32
	var ar, as, at, au, t, av, aw, ax int32
	u = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	d = l1
	v = l2
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	e = u
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	h = v
	x = u
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	i = d
j:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(e == z) != 0 {
		goto k
	}
	f = i
l:
	ad = m.G1
	if ad == 0 {
		goto m
	}
	j = c
n:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	B = j
p:
	C = B
	s = f
q:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	k = C
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	g = k
	l = s
b:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	ao = m.G1
	if ao == 0 {
		goto y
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
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = J
	d = K
	v = L
	goto d
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = p
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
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
	V = m.G0
	w = V - 16
	m.G0 = w
	h = w
	x = base.B2i32(c == 0)
	goto h
i:
	if x != 0 {
		C = c
		s = d
		goto q
	}
	if c <= 0 {
		g = c
		l = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	Z = Fn4895(m, Y)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		g = c
		l = y
		goto b
	}
	i = y
	goto j
k:
	m.StepsLeft = b - 1
	ab = Fn1634(m, i)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		n = c
		o = i
		p = 0
		goto a
	}
	f = ab
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	A = c - 1
	if A != 0 {
		g = A
		l = f
		goto b
	}
	j = h + 12
	goto n
o:
	r = 1
	m.StepsLeft = b - 1
	af = Fn2809(m, r, j)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == r {
		n = j
		o = f
		p = r
		goto a
	}
	B = af
	goto p
r:
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	k = ai
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16829163, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		n = k
		o = s
		p = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = 0
	m.StepsLeft = b - 1
	Fn4903(m, g, D, D)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		n = g
		o = l
		p = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, as, at, au, av, aw, q, ax, ay, az, aA, r, F, g, aa, aB int32
	var aC, aD, aE, aF, aG, aH, s, aI, aJ, t, e, u, aK, ab, aL, aM int32
	var G, aN, i, aO, f, ac, H, I, J, aP, j, aQ, aR, aS, aT, aU int32
	var k, aV, aW, aX, aY, aZ, c, ad, ae, K, L, a0, a1, a2, a3, a4 int32
	var a5, a6, v, a7, af, w, x, a8, ag, a9, ah, ba, bb, d, bc, y int32
	var N, z, A, bd, ai, aj, B, C, be, ak, bf, bg, al, bh, am, O int32
	var bi, bj, an, bk, ao, ap, P, Q, bl, bm, bn, bo, aq, h, bp, R int32
	var S, T, U, V, bq, br, bs, bt, bu, bv, l, bw, bx, by, ar, bz int32
	var D, n, bA, o, p, bB, bC, bD, W, X, Y, bE, bF, bG, bH, bI int32
	var bJ, E, bK, bL, bM int32
	Z = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	r = l0
	F = l1
	g = l2
	aa = Z
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	s = Z
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	e = F
	u = aa
l:
	aK = m.G1
	ab = 0
	if base.B2i32(aK == ab)|base.B2i32(s == ab) != 0 {
		goto m
	}
	G = r
n:
	aN = m.G1
	if aN != 0 {
		goto o
	}
	i = G & -3
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	I = i
	J = e
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	D = I
	n = J
c:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	o = D
	p = n
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = ax
	F = aA
	g = ay
	aa = az
	goto h
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = Y
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	s = aH
	goto j
k:
	aJ = m.G0
	t = aJ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	e = 0
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	aL = Fn5058(m, 2, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		W = r
		X = e
		Y = 0
		goto d
	}
	G = aL
	goto n
o:
	i = G
	goto p
q:
	if i != 0 {
		D = i
		n = e
		goto c
	}
	if g == 0 {
		o = i
		p = e
		goto b
	}
	if g&3 != 0 {
		o = i
		p = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = f & 31
	if ac == 27 {
		o = f
		p = e
		goto b
	}
	if f&2048 != 0 {
		o = f
		p = e
		goto b
	}
	H = 2
	if ac != 5 {
		D = f
		n = H
		goto c
	}
	if f&49152 == 0 {
		D = f
		n = H
		goto c
	}
	I = f
	J = H
	goto r
s:
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto y
	}
	c = g
	ad = j
	ae = j
	K = j
	L = j
z:
	a0 = m.G1
	if a0 == 2 {
		goto A
	}
	v = j
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	w = ad
	x = ae
D:
	a8 = m.G1
	if x != 0 {
		goto E
	}
	ag = 1
F:
	if ag == 0 {
		h = w
		goto a
	}
	a9 = m.G1
	ah = 0
	if base.B2i32(a9 == ah)|base.B2i32(v == ah) != 0 {
		goto G
	}
H:
	bb = m.G1
	if bb == 0 {
		goto I
	}
	y = w
	N = x
	z = K
	A = L
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	B = y
	C = N
L:
	be = m.G1
	if C != 0 {
		goto M
	}
	ak = 1
N:
	if ak != 0 {
		goto O
	}
	O = B
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	ao = O
	ap = C
R:
	P = ao
	Q = ap
S:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(v == 2) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	aq = P
W:
	h = aq
a:
	bp = m.G1
	if bp == 0 {
		goto X
	}
f:
	ar = 1
	bz = m.G1
	if bz == ar {
		W = I
		X = J
		Y = ar
		goto d
	}
	goto t
y:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aV
	ad = aZ
	ae = aW
	K = aY
	L = aX
	goto z
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = V
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	goto f
A:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	v = a6
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	w = af
	x = base.B2i32(af&1074321408 == 0)
	goto D
E:
	ag = a8
	goto F
G:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		R = w
		S = x
		T = K
		U = L
		V = 0
		goto e
	}
	goto H
I:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		h = d
		goto a
	}
	if d&1073745920 == 0 {
		h = d
		goto a
	}
	if c == 0 {
		h = d
		goto a
	}
	if c&3 != 0 {
		h = d
		goto a
	}
	if d&31 == 27 {
		h = d
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = d
	N = 1
	z = base.B2i32(uint32(d&532676608) < 12582912)
	A = bc
	goto J
K:
	if z != 0 {
		P = y
		Q = N
		goto S
	}
	ai = 127
	aj = int32(uint32(y)>>22) & ai
	B = aj
	C = base.B2i32(aj != ai)
	goto L
M:
	ak = be
	goto N
O:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(v == 1) != 0 {
		goto Y
	}
	am = B
Z:
	O = am
	goto P
Y:
	m.StepsLeft = b - 1
	bg = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bh = m.G1
	if bh == al {
		R = B
		S = C
		T = z
		U = A
		V = al
		goto e
	}
	am = bg
	goto Z
Q:
	m.StepsLeft = b - 1
	bj = Fn611(m, O)
	a = m.M
	b = m.StepsLeft
	an = bj + 12
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = an
	ap = bk
	goto R
T:
	m.StepsLeft = b - 1
	Fn3975(m, c, A, 0, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		R = P
		S = Q
		T = z
		U = A
		V = 2
		goto e
	}
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bo
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -3145729
	goto f
u:
	m.G0 = u + 16
	m.StepsLeft = b
	return n
v:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		W = o
		X = p
		Y = 2
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, V, c, E, s, aN int32
	var aO, aP, aQ, aR, aS, aT, f, aU, aV, W, g, aW, X, aX, aY, e int32
	var aZ, Y, i, Z, j, aa, ab, ac, k, a0, t, a1, a2, a3, a4, a5 int32
	var u, a6, a7, a8, a9, v, ad, ae, af, ba, bb, bc, bd, be, bf, bg int32
	var F, bh, bi, G, w, x, H, bj, ag, bk, bl, y, bm, bn, ah, ai int32
	var bo, bp, aj, bq, ak, al, br, am, an, bs, bt, bu, bv, bw, bx, z int32
	var by, bz, bA, ao, ap, bB, l, bC, aq, ar, bD, bE, bF, bG, bH, I int32
	var bI, bJ, bK, A, J, as, bL, bM, bN, bO, bP, bQ, bR, at, bS, bT int32
	var K, bU, au, av, bV, bW, aw, bX, bY, bZ, b0, b1, b2, b3, L, b4 int32
	var b5, b6, ax, b7, h, b8, N, b9, ca, cb, cc, cd, O, ce, cf, cg int32
	var P, d, ay, ch, ci, cj, ck, cl, cm, cn, Q, co, cp, R, az, B int32
	var cq, cr, cs, aA, ct, cu, S, cv, T, cw, cx, aB, cy, cz, aC, aD int32
	var cA, cB, cC, cD, cE, cF, U, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var n, o, p, q, cP, cQ, cR, cS, cT, cU, C, cV, cW, cX int32
	var cY, cZ int64
	_, _ = cx, cM
	D = 0
	aE = m.G1
	if aE == 2 {
		goto j
	}
	V = l0
	c = l1
	E = D
	s = D
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	f = D
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	g = V
o:
	aW = m.G1
	X = 0
	if base.B2i32(aW == X)|base.B2i32(f == X) != 0 {
		goto p
	}
	e = E
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	k = c
s:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	l = s
u:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	h = k
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
A:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = aJ
	c = aM
	E = aK
	s = aL
	goto k
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = q
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	m.StepsLeft = b
	return 0
l:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	f = aT
	goto m
n:
	aV = m.G0
	W = aV - 16
	m.G0 = W
	g = W
	goto o
p:
	m.StepsLeft = b - 1
	aX = Fn1043(m, c, 17111700)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		n = c
		o = E
		p = s
		q = 0
		goto a
	}
	e = aX
	goto q
r:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	i = c + 4
b:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z != 0 {
		goto E
	}
F:
	ac = 0
G:
	k = ac
	goto s
c:
	switch c {
	case 0:
		i = 17863916
		goto b
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if c&1 != 0 {
		goto J
	}
	Y = 17865128
K:
	i = Y
	goto b
I:
	i = 17863912
	goto b
H:
	i = 17863908
	goto b
J:
	Y = 17863836
	goto K
E:
	j = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(j&3 == 0)&base.B2i32(aa&8223 == 8194) != 0 {
		goto M
	}
	if aa&31 != 28 {
		ac = j
		goto G
	}
M:
	ab = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ab != 0 {
		j = ab
		goto L
	}
	goto F
t:
	t = 0
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	v = k
	ad = t
	ae = t
	af = t
O:
	ba = m.G1
	if ba == 2 {
		goto P
	}
	F = t
Q:
	bh = m.G1
	if bh == 0 {
		goto R
	}
	w = ad
	x = ae
	H = af
S:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(F == ag) != 0 {
		goto T
	}
	y = v
U:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto V
	}
	ah = base.B2i32(y == 2)
W:
	if ah != 0 {
		goto X
	}
	ai = 1
Y:
	if ai != 0 {
		goto Z
	}
	al = w
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	bB = m.G1
	if bB == ap {
		n = k
		o = e
		p = s
		q = ap
		goto a
	}
	l = ao
	goto u
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = a6
	ad = a9
	ae = a7
	af = a8
	goto O
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	ao = 0
	goto d
P:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	F = bg
	goto Q
R:
	bi = m.G0
	G = bi - 16
	m.G0 = G
	w = 2
	x = G + 15
	H = G
	goto S
T:
	m.StepsLeft = b - 1
	bk = Fn4764(m, v, x, 2766)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		am = v
		an = 0
		goto e
	}
	y = bk
	goto U
V:
	ah = x
	goto W
X:
	ai = bm
	goto Y
Z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(F == 1) != 0 {
		goto ac
	}
	ak = w
ad:
	al = ak
	goto aa
ac:
	m.StepsLeft = b - 1
	bp = Fn4014(m, y)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bq = m.G1
	if bq == aj {
		am = y
		an = aj
		goto e
	}
	ak = bp
	goto ad
ab:
	m.G0 = H + 16
	ao = al
	goto d
v:
	aq = 2
	ar = 0
	bD = m.G1
	if bD == aq {
		goto ae
	}
	A = 16887436
	J = aq
	as = ar
af:
	bL = m.G1
	if bL == 2 {
		goto ag
	}
	at = ar
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	K = as
aj:
	bU = m.G1
	au = 0
	if base.B2i32(bU == au)|base.B2i32(at == au) != 0 {
		goto ak
	}
	aw = A
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = m.G1
	if b7 == 1 {
		n = k
		o = e
		p = l
		q = 2
		goto a
	}
	h = ax
	goto w
ae:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	A = bI
	J = bJ
	as = bK
	goto af
an:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = av
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = A
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	ax = 0
	goto f
ag:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	at = bR
	goto ah
ai:
	bT = *(*int32)(unsafe.Add(a, _consts[27]))
	K = bT
	goto aj
ak:
	av = 0
	m.StepsLeft = b - 1
	bV = Fn4007(m, K, A, J, av)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto an
	}
	aw = bV
	goto al
am:
	ax = aw
	goto f
x:
	N = 0
	b9 = m.G1
	if b9 == 2 {
		goto ao
	}
	P = h
	d = l
	ay = N
ap:
	ch = m.G1
	if ch == 2 {
		goto aq
	}
	Q = N
ar:
	co = m.G1
	if co == 0 {
		goto as
	}
	az = N
	B = ay
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
av:
	cs = m.G1
	aA = 0
	if base.B2i32(cs == aA)|base.B2i32(Q == aA) != 0 {
		goto aw
	}
	S = d
ax:
	cv = m.G1
	if cv == 0 {
		goto ay
	}
az:
	T = S
aA:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(Q == 1) != 0 {
		goto aB
	}
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G1
	if cJ == 1 {
		n = h
		o = e
		p = l
		q = 3
		goto a
	}
	goto y
ao:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	cf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ce
	d = cf
	ay = cg
	goto ap
h:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aD
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = B
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto g
aq:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	Q = cn
	goto ar
as:
	cp = m.G0
	R = cp - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	az = base.B2i32(d == 0)
	B = R
	goto at
au:
	if az != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if cr&31 == 5 {
		T = d
		goto aA
	}
i:
	goto av
aw:
	m.StepsLeft = b - 1
	ct = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aC = d
		aD = 0
		goto h
	}
	S = ct
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	goto az
aB:
	m.StepsLeft = b - 1
	cx = Fn4079(m, P, T)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cy = m.G1
	if cy == aB {
		aC = T
		aD = aB
		goto h
	}
	goto aC
aD:
	m.G0 = B + 16
	goto g
z:
	cY = *(*int64)(unsafe.Add(a, uint32(e)))
	cZ = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(g))) = cY
	goto A
B:
	m.StepsLeft = b - 1
	cM = Fn3921(m, h, 16886377, g)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		n = h
		o = e
		p = l
		q = 4
		goto a
	}
	goto C
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return h
}
func Fn1874(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[28]))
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
	ad = Fn5888(m, c, 3, x)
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
	ah = 17841772
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if y == d {
		goto y
	}
	z = d
z:
	*(*int32)(unsafe.Add(a, _consts[28])) = z
	if uint32(d) < uint32(c) {
		y = d
		goto x
	}
	A = d
	B = d
	goto n
v:
	ag = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn1035(m, 16894177, e)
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
func Fn1950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, ai, aj, ak, al, g, am, an, ao, ap, e, c, I, J, aq int32
	var ar, as, at, au, av, aw, h, ax, ay, K, az, aA, L, N, aB, aC int32
	var O, P, Q, R, S, f, s, T, aD, U, aE, aF, aG, i, aH, V int32
	var W, aI, aJ, X, aK, j, k, aL, t, aM, aN, aO, aP, aQ, l, aR int32
	var aS, aT, aU, n, u, Y, Z, aV, aW, aX, aY, aZ, a0, a1, aa, a2 int32
	var a3, a4, v, w, a5, ab, a6, a7, ac, a8, a9, ba, bb, bc, bd, be int32
	var o, bf, bg, bh, ad, ae, bi, x, bj, bk, y, z, bl, bm, bn, bo int32
	var bp, bq, p, br, bs, bt, bu, A, B, C, D, bv, bw, bx, by, bz int32
	var bA, bB, bC, af, ag, bD, bE, bF, bG, bH, bI, bJ, bK, bL, q, bM int32
	var bN, bO, bP, bQ, E, F, G, H, bR, bS, bT, bU, bV, bW, r, bX int32
	var bY, bZ int32
	_ = bD
	d = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	e = l0
	c = l1
	I = d
	J = d
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	h = d
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	S = d
	f = I
	s = J
	T = d
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	i = s
l:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto m
	}
	X = e
n:
	aK = m.G1
	if aK == 0 {
		goto b
	}
	j = X
	k = i
o:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	x = j
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	y = x
	z = c
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
b:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = am
	c = an
	I = ap
	J = ao
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = H
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	m.StepsLeft = b
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	h = aw
	goto h
i:
	ay = m.G0
	K = ay - 16
	m.G0 = K
	az = *(*int32)(unsafe.Add(a, _consts[26]))
	if az != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	if N == aC {
		goto x
	}
	O = N + 192
y:
	P = O
z:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	S = base.B2i32(Q == R)
	f = K
	s = Q
	T = R
	goto j
w:
	P = 17860520
	goto z
x:
	O = 17860520
	goto y
k:
	if S == 0 {
		goto A
	}
B:
	aG = *(*int32)(unsafe.Add(a, _consts[21]))
	i = aG
	goto l
A:
	U = 8
	aE = *(*int32)(unsafe.Add(a, uint32(T+U)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+U)))
	if 0 <= aF {
		j = e
		k = s
		goto o
	}
	goto B
m:
	W = 1
	m.StepsLeft = b - 1
	aI = Fn6017(m, e, W, c, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == W {
		E = e
		F = c
		G = i
		H = 0
		goto a
	}
	X = aI
	goto n
p:
	t = 0
	aM = m.G1
	if aM == 2 {
		goto C
	}
	n = j
	u = c
	Y = t
	Z = t
D:
	aV = m.G1
	if aV == 2 {
		goto E
	}
	aa = t
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	v = Y
	w = Z
H:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(aa == ab) != 0 {
		goto I
	}
	ac = n
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bi = m.G1
	if bi == ae {
		E = j
		F = c
		G = k
		H = ae
		goto a
	}
	x = ad
	goto q
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aR
	u = aS
	Y = aU
	Z = aT
	goto D
L:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ad = 0
	goto c
E:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	aa = a1
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, _consts[31]))
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	v = a4
	w = a3
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn3998(m, v, n, u, w)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto L
	}
	ac = a6
	goto J
K:
	ad = ac
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	bk = *(*int32)(unsafe.Add(a, _consts[32]))
	y = bk
	z = f + 12
	goto s
t:
	bm = m.G1
	if bm == 2 {
		goto M
	}
	A = k
	B = y
	C = 1
	D = z
N:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto O
	}
	af = 0
P:
	if base.B2i32(bv == 0)|base.B2i32(af == 0) != 0 {
		goto Q
	}
R:
	bF = m.G1
	if bF == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		E = y
		F = z
		G = k
		H = 2
		goto a
	}
	goto b
M:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = br
	B = bs
	C = bt
	D = bu
	goto N
S:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	goto d
O:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	af = bC
	goto P
Q:
	ag = 1
	m.StepsLeft = b - 1
	bD = Fn4948(m, A, B, C, D, ag)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == ag {
		goto S
	}
	goto R
u:
	m.G0 = f + 16
	goto v
}
func Fn1951(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, c, R, S, T, aK int32
	var aL, aM, aN, aO, aP, aQ, j, aR, aS, U, aT, k, aU, l, aV, V int32
	var n, aW, x, e, W, X, Y, Z, y, aa, ab, ac, z, ad, ae, aX int32
	var g, af, aY, aZ, ag, ah, a0, a1, ai, aj, ak, al, am, h, A, f int32
	var an, a2, ao, a3, a4, a5, o, a6, ap, aq, a7, a8, ar, a9, p, q int32
	var ba, B, bb, bc, bd, be, bf, r, bg, bh, bi, bj, s, C, as, at int32
	var bk, bl, bm, bn, bo, bp, bq, au, br, bs, bt, D, E, bu, av, bv int32
	var bw, aw, bx, by, bz, bA, bB, bC, bD, t, bE, bF, bG, ax, ay, bH int32
	var F, bI, bJ, G, H, bK, bL, bM, bN, bO, bP, u, bQ, bR, bS, bT int32
	var I, J, K, L, bU, bV, bW, bX, bY, bZ, b0, b1, az, aA, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, v, cb, cc, cd, ce, cf, N, O, P int32
	var Q, cg, ch, ci, cj, ck, cl, w, cm, cn, co int32
	_ = b2
	d = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	R = d
	S = d
	T = d
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	j = d
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	am = d
	h = R
	A = S
	f = T
	an = d
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	o = A
n:
	a6 = m.G1
	ap = 0
	if base.B2i32(a6 == ap)|base.B2i32(j == ap) != 0 {
		goto o
	}
	ar = c
p:
	a9 = m.G1
	if a9 == 0 {
		goto d
	}
	p = ar
	q = o
q:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	F = p
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	G = F
	H = f
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
d:
	cf = m.G1
	if cf == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aG
	R = aJ
	S = aH
	T = aI
	goto h
c:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = Q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	m.StepsLeft = b
	return
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	j = aQ
	goto j
k:
	aS = m.G0
	U = aS - 16
	m.G0 = U
	if c&3 == 0 {
		e = c
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aT == 0 {
		goto y
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aU == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aV == 0 {
		g = l
		goto b
	}
	V = 3
	n = c + V
	if n&V == 0 {
		e = n
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aW == 0 {
		g = n
		goto b
	}
	x = c + 4
	if x&3 != 0 {
		g = x
		goto b
	}
	e = x
a:
	W = e - 5
	X = e - 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	y = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = y
		goto z
	}
	ac = Z
	z = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aX != 0 {
		ac = ae
		z = z + ad
		goto A
	}
	g = ae
b:
	af = g - c
B:
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
	if aY != 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	if ah == a1 {
		goto D
	}
	ai = ah + 192
E:
	aj = ai
F:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, _consts[30]))
	am = base.B2i32(ak == al)
	h = U
	A = ak
	f = af
	an = al
	goto l
y:
	af = 0
	goto B
C:
	aj = 17860520
	goto F
D:
	ai = 17860520
	goto E
m:
	if am == 0 {
		goto G
	}
H:
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
	o = a5
	goto n
G:
	ao = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(an+ao)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+ao)))
	if 0 <= a4 {
		p = c
		q = A
		goto q
	}
	goto H
o:
	aq = 1
	m.StepsLeft = b - 1
	a7 = Fn6017(m, c, aq, f, o)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == aq {
		N = c
		O = o
		P = f
		Q = 0
		goto c
	}
	ar = a7
	goto p
r:
	B = 0
	bb = m.G1
	if bb == 2 {
		goto I
	}
	s = p
	C = f
	as = B
	at = B
J:
	bk = m.G1
	if bk == 2 {
		goto K
	}
	au = B
L:
	br = m.G1
	if br == 0 {
		goto M
	}
	D = as
	E = at
N:
	bu = m.G1
	av = 0
	if base.B2i32(bu == av)|base.B2i32(au == av) != 0 {
		goto O
	}
	aw = s
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = 1
	bH = m.G1
	if bH == ay {
		N = p
		O = q
		P = f
		Q = ay
		goto c
	}
	F = ax
	goto s
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bg
	C = bh
	as = bj
	at = bi
	goto J
R:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = D
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	ax = 0
	goto e
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	au = bq
	goto L
M:
	bs = *(*int32)(unsafe.Add(a, _consts[31]))
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	D = bt
	E = bs
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn3998(m, D, s, C, E)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto R
	}
	aw = bv
	goto P
Q:
	ax = aw
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	G = bJ
	H = h + 12
	goto u
v:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	I = q
	J = G
	K = 1
	L = H
T:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto U
	}
	az = 0
V:
	if base.B2i32(bU == 0)|base.B2i32(az == 0) != 0 {
		goto W
	}
X:
	b4 = m.G1
	if b4 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		N = G
		O = q
		P = H
		Q = 2
		goto c
	}
	goto d
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	I = bQ
	J = bR
	K = bS
	L = bT
	goto T
Y:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	goto f
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	az = b1
	goto V
W:
	aA = 1
	m.StepsLeft = b - 1
	b2 = Fn4948(m, I, J, K, L, aA)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aA {
		goto Y
	}
	goto X
w:
	m.G0 = h + 16
	goto x
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ah, ai, aj, ak, al, f, am, an, ao, ap, aq, g, l, h, I int32
	var J, ar, as, at, au, av, aw, ax, n, ay, az, aA, K, L, aB, aC int32
	var N, O, P, i, r, aD, Q, aE, R, aF, aG, S, aH, j, aI, aJ int32
	var o, aK, T, s, t, aL, aM, U, aN, e, aO, V, W, u, X, aP int32
	var aQ, aR, aS, v, aT, w, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2 int32
	var a3, a4, a5, p, x, y, z, A, Y, Z, a6, a7, a8, a9, ba, bb int32
	var bc, aa, bd, ab, be, bf, ac, B, C, D, bg, ad, bh, bi, ae, bj int32
	var bk, bl, bm, bn, bo, bp, d, bq, br, bs, af, bt, ag, bu, E, F int32
	var G, H, bv, bw, bx, by, bz, bA, k, bB, bC, bD int32
	q = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	g = l0
	l = l1
	h = l2
	I = q
	J = q
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	n = q
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	i = I
	r = J
h:
	aD = m.G1
	Q = 0
	if i&base.B2i32(aD == Q) == Q {
		goto i
	}
	j = g
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	o = h
l:
	aK = m.G1
	if o != 0 {
		goto m
	}
	T = 1
n:
	if T != 0 {
		goto o
	}
	u = o
	X = i
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	v = X
r:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	ag = j
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = am
	l = aq
	h = an
	I = ao
	J = ap
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = H
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	n = ax
	goto f
g:
	az = *(*int32)(unsafe.Add(a, _consts[26]))
	if az != 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(K+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	if L == aC {
		goto w
	}
	N = L + 188
x:
	O = N
y:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = base.B2i32(P != h)
	r = P
	goto h
v:
	O = 17860516
	goto y
w:
	N = 17860516
	goto x
i:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(n == R) != 0 {
		goto z
	}
	S = g
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = S
	goto j
z:
	m.StepsLeft = b - 1
	aF = Fn1945(m, g, l, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		E = g
		F = h
		G = i
		H = 0
		goto a
	}
	S = aF
	goto A
B:
	m.StepsLeft = b
	return 2
k:
	aJ = *(*int32)(unsafe.Add(a, _consts[33]))
	o = aJ
	goto l
m:
	T = aK
	goto n
o:
	s = o
	t = i
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	e = s
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	W = t
G:
	u = e
	X = W
	goto p
D:
	m.StepsLeft = b - 1
	aM = Fn4342(m, 16791996, 4)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		E = j
		F = s
		G = t
		H = U
		goto a
	}
	e = aM
	goto E
F:
	*(*int32)(unsafe.Add(a, _consts[33])) = e
	V = base.B2i32(e == 0)
	if e == 0 {
		s = e
		t = V
		goto C
	}
	W = V
	goto G
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aS = Fn4895(m, aR)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(aS != 0)
	goto r
s:
	w = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	p = r
	x = u
	y = j
	z = l
	A = v
	Y = w
	Z = w
I:
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	aa = w
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	B = A
	C = Y
	D = Z
M:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(aa == ad) != 0 {
		goto N
	}
	ae = p
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		E = j
		F = u
		G = v
		H = 2
		goto a
	}
	ag = af
	goto t
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = aZ
	x = a0
	y = a1
	z = a2
	A = a3
	Y = a5
	Z = a4
	goto I
Q:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 28
	af = 0
	goto b
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = bc
	goto K
L:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	if A != 0 {
		goto R
	}
	ac = 1
S:
	B = ac
	C = bf
	D = ab
	goto M
R:
	ac = 4
	goto S
N:
	m.StepsLeft = b - 1
	bh = Fn5048(m, D, p, x, y, z, B, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto Q
	}
	ae = bh
	goto O
P:
	af = ae
	goto b
u:
	m.StepsLeft = b
	return ag
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aK, aL, aM, aN, aO, j, aP, aQ, aR, aS, aT, k, x, l, ao int32
	var ap, aU, aV, aW, aX, aY, aZ, a0, y, a1, aq, n, N, a2, ar, a3 int32
	var as, O, a4, a5, a6, a7, a8, o, a9, ba, bb, bc, bd, d, z, e int32
	var P, A, be, bf, bg, bh, bi, bj, bk, p, bl, at, bm, bn, Q, bo int32
	var B, bp, bq, au, br, c, q, bs, bt, bu, bv, C, D, bw, bx, av int32
	var by, R, bz, h, r, s, bA, bB, bC, t, bD, S, T, U, V, bE int32
	var bF, bG, E, F, G, H, I, bH, bI, bJ, bK, bL, bM, u, bN, bO int32
	var bP, W, bQ, X, bR, v, bS, bT, J, bU, aw, Y, Z, bV, bW, ax int32
	var bX, i, bY, ay, az, aa, aA, bZ, b0, b1, b2, ab, b3, ac, b4, b5 int32
	var b6, b7, b8, f, b9, ca, cb, cc, cd, ce, cf, K, ad, ae, af, ag int32
	var aB, aC, cg, ch, ci, cj, ck, cl, cm, aD, cn, aE, co, cp, aF, ah int32
	var ai, aj, cq, aG, cr, cs, aH, ct, cu, cv, cw, cx, cy, cz, g, cA int32
	var cB, cC, aI, cD, aJ, cE, ak, al, am, an, cF, cG, cH, cI, cJ, cK int32
	var w, cL, cM, cN int32
	L = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	k = l0
	x = l1
	l = l2
	ao = L
	ap = L
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	y = L
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	n = ao
	N = ap
m:
	a2 = m.G1
	ar = 0
	if n&base.B2i32(a2 == ar) == ar {
		goto n
	}
	v = k
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	J = l
q:
	bU = m.G1
	if J != 0 {
		goto r
	}
	aw = 1
s:
	if aw != 0 {
		goto t
	}
	aa = J
	aA = n
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	ab = aA
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(y == 2) != 0 {
		goto x
	}
	aJ = v
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aP
	x = aT
	l = aQ
	ao = aR
	ap = aS
	goto i
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = an
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = N
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	m.StepsLeft = b
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = a0
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	n = base.B2i32(aq != l)
	N = aq
	goto m
n:
	a3 = m.G1
	as = 0
	if base.B2i32(a3 == as)|base.B2i32(y == as) != 0 {
		goto A
	}
	X = k
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	v = X
	goto o
A:
	O = 0
	a4 = m.G1
	if a4 == 2 {
		goto D
	}
	d = k
	z = x
	e = l
	P = O
	A = O
E:
	be = m.G1
	if be == 2 {
		goto F
	}
	p = O
G:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(p == at) != 0 {
		goto H
	}
	Q = P
I:
	bo = m.G1
	if bo != 0 {
		goto J
	}
	B = base.B2i32(Q == 0)
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	c = B
	q = A
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	C = e
	D = q
O:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 1) != 0 {
		goto P
	}
	R = d
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	h = R
	r = C
	s = D
d:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(p == 2) != 0 {
		goto S
	}
	t = r
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	S = h
	T = t
	U = c
	V = s
e:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(p == 3) != 0 {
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
		ak = k
		al = l
		am = n
		an = 0
		goto b
	}
	X = W
	goto B
D:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = a9
	z = bd
	e = ba
	P = bb
	A = bc
	goto E
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = I
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	W = 0
	goto c
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	p = bk
	goto G
H:
	m.StepsLeft = b - 1
	bm = Fn1958(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		E = d
		F = e
		G = P
		H = A
		I = 0
		goto a
	}
	Q = bm
	goto I
J:
	B = Q
	goto K
L:
	if B != 0 {
		S = d
		T = e
		U = B
		V = A
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	au = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = *(*int32)(unsafe.Add(a, _consts[35]))
	c = au
	q = base.B2i32(au != br)
	goto M
N:
	if q != 0 {
		h = d
		r = e
		s = q
		goto d
	}
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 == 11 {
		h = d
		r = e
		s = q
		goto d
	}
f:
	m.StepsLeft = b - 1
	bu = Fn1162(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	C = bu
	D = base.B2i32(bv != 0)
	goto O
P:
	m.StepsLeft = b - 1
	bx = Fn5052(m, c, C, d, z, D)
	a = m.M
	b = m.StepsLeft
	av = 1
	by = m.G1
	if by == av {
		E = d
		F = C
		G = c
		H = D
		I = av
		goto a
	}
	R = bx
	goto Q
R:
	W = R
	goto c
S:
	m.StepsLeft = b - 1
	bB = Fn1959(m, h, z, r)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		E = h
		F = r
		G = c
		H = s
		I = 2
		goto a
	}
	t = bB
	goto T
U:
	if t == 2 {
		S = h
		T = t
		U = c
		V = s
		goto e
	}
	W = t
	goto c
V:
	m.StepsLeft = b - 1
	Fn1879(m)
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
C:
	m.StepsLeft = b
	return X
p:
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	J = bT
	goto q
r:
	aw = bU
	goto s
t:
	Y = J
	Z = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(y == 1) != 0 {
		goto Z
	}
	i = Y
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	az = Z
ac:
	aa = i
	aA = az
	goto u
Z:
	m.StepsLeft = b - 1
	bW = Fn4342(m, 16841488, 8)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bX = m.G1
	if bX == ax {
		ak = v
		al = Y
		am = Z
		an = ax
		goto b
	}
	i = bW
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[36])) = i
	ay = base.B2i32(i == 0)
	if i == 0 {
		Y = i
		Z = ay
		goto Y
	}
	az = ay
	goto ac
v:
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	m.StepsLeft = b - 1
	b2 = Fn4895(m, b1)
	a = m.M
	b = m.StepsLeft
	ab = base.B2i32(b2 != 0)
	goto w
x:
	ac = 0
	b4 = m.G1
	if b4 == 2 {
		goto ad
	}
	K = N
	ad = aa
	ae = v
	af = x
	ag = ab
	aB = ac
	aC = ac
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aD = ac
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	ah = ag
	ai = aB
	aj = aC
ai:
	cq = m.G1
	aG = 0
	if base.B2i32(cq == aG)|base.B2i32(aD == aG) != 0 {
		goto aj
	}
	aH = K
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		ak = v
		al = aa
		am = ab
		an = 2
		goto b
	}
	aJ = aI
	goto y
ad:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	K = b9
	ad = ca
	ae = cb
	af = cc
	ag = cd
	aB = cf
	aC = ce
	goto ae
am:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 28
	aI = 0
	goto g
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto ag
ah:
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	co = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	if ag != 0 {
		goto an
	}
	aF = 1
ao:
	ah = aF
	ai = cp
	aj = aE
	goto ai
an:
	aF = 4
	goto ao
aj:
	m.StepsLeft = b - 1
	cr = Fn5048(m, aj, K, ad, ae, af, ah, ai)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto am
	}
	aH = cr
	goto ak
al:
	aI = aH
	goto g
z:
	m.StepsLeft = b
	return aJ
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, g, l, h, J int32
	var K, an, ao, ap, aq, ar, as, at, n, au, L, i, r, av, N, aw int32
	var O, ax, ay, s, az, j, aA, aB, o, aC, P, t, u, aD, aE, Q int32
	var aF, e, aG, R, S, v, T, aH, aI, aJ, aK, w, aL, x, aM, aN int32
	var aO, aP, aQ, c, aR, aS, aT, aU, aV, aW, aX, p, y, z, A, B int32
	var U, V, aY, aZ, a0, a1, a2, a3, a4, W, a5, X, a6, a7, Y, C int32
	var D, E, a8, Z, a9, ba, aa, bb, bc, bd, be, bf, bg, bh, d, bi int32
	var bj, bk, ab, bl, ac, bm, F, G, H, I, bn, bo, bp, bq, br, bs int32
	var k, bt, bu, bv int32
	q = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	l = l1
	h = l2
	J = q
	K = q
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	n = q
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	i = J
	r = K
h:
	av = m.G1
	N = 0
	if i&base.B2i32(av == N) == N {
		goto i
	}
	j = g
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	o = h
l:
	aC = m.G1
	if o != 0 {
		goto m
	}
	P = 1
n:
	if P != 0 {
		goto o
	}
	v = o
	T = i
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	w = T
r:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	ac = j
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ai
	l = am
	h = aj
	J = ak
	K = al
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = I
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	n = at
	goto f
g:
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	i = base.B2i32(L != h)
	r = L
	goto h
i:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(n == O) != 0 {
		goto v
	}
	s = g
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	j = s
	goto j
v:
	m.StepsLeft = b - 1
	ax = Fn2070(m, g, l, h)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		F = g
		G = h
		H = i
		I = 0
		goto a
	}
	s = ax
	goto w
x:
	m.StepsLeft = b
	return s
k:
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	o = aB
	goto l
m:
	P = aC
	goto n
o:
	t = o
	u = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	e = t
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	S = u
C:
	v = e
	T = S
	goto p
z:
	m.StepsLeft = b - 1
	aE = Fn4342(m, 16798096, 9)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aF = m.G1
	if aF == Q {
		F = j
		G = t
		H = u
		I = Q
		goto a
	}
	e = aE
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[37])) = e
	R = base.B2i32(e == 0)
	if e == 0 {
		t = e
		u = R
		goto y
	}
	S = R
	goto C
q:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aK = Fn4895(m, aJ)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(aK != 0)
	goto r
s:
	x = 0
	aM = m.G1
	if aM == 2 {
		goto D
	}
	p = r
	y = v
	z = j
	A = l
	B = w
	U = x
	V = x
E:
	aY = m.G1
	if aY == 2 {
		goto F
	}
	W = x
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	C = B
	D = U
	E = V
I:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(W == Z) != 0 {
		goto J
	}
	aa = p
K:
	bb = m.G1
	if bb == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		F = j
		G = v
		H = w
		I = 2
		goto a
	}
	ac = ab
	goto t
D:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = aR
	y = aS
	z = aT
	A = aU
	B = aV
	U = aX
	V = aW
	goto E
M:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	ab = 0
	goto b
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto G
H:
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if B != 0 {
		goto N
	}
	Y = 1
O:
	C = Y
	D = a7
	E = X
	goto I
N:
	Y = 4
	goto O
J:
	m.StepsLeft = b - 1
	a9 = Fn5048(m, E, p, y, z, A, C, D)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto M
	}
	aa = a9
	goto K
L:
	ab = aa
	goto b
u:
	m.StepsLeft = b
	return ac
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, K, L, N, O, i, P, Q, R, S, e, f, q, y, T int32
	var U, V, W, X, Y, Z, j, aa, k, ab, ac, h, z, ad, A, c int32
	var ae, af, ag, B, C, D, r, l, ah, E, ai, aj, F, g, d, ak int32
	var G, al, am, n, s, t, an, H, I, ao, ap, u, v, w, x, aq int32
	var ar, as, at, au, av, o, aw, ax, ay int32
	p = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	e = l0
	f = l1
	q = l2
	y = p
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	j = p
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	k = base.B2i32(e <= 0)
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	h = k
	z = p
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	r = e
	l = f
m:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(j == E) != 0 {
		goto n
	}
	F = r
o:
	g = l
	d = F
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	n = d
	s = g
	t = h
c:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	e = P
	f = Q
	q = R
	y = S
	goto e
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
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
	j = Z
	goto g
h:
	k = y
	goto i
j:
	if k != 0 {
		n = e
		s = f
		t = k
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	h = ac
	z = base.B2i32(e != 1)
	goto k
l:
	A = 0
	if z == A {
		g = f
		d = A
		goto a
	}
	if e != 2 {
		n = e
		s = f
		t = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == ae {
		g = c
		d = 0
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[39]))
	if af == c {
		g = c
		d = 1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	if ag == c {
		g = c
		d = 2
		goto a
	}
	B = 1
	C = 0
	D = base.B2i32(c&B == C)
	if D == C {
		g = c
		d = c >> (uint(B) % 32)
		goto a
	}
	r = D
	l = c
	goto m
n:
	m.StepsLeft = b - 1
	ai = Fn2657(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		u = r
		v = l
		w = h
		x = 0
		goto b
	}
	F = ai
	goto o
p:
	m.StepsLeft = b - 1
	Fn2134(m, q, h, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		u = d
		v = g
		w = h
		x = G
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return 1
s:
	H = 1
	I = 2
	m.StepsLeft = b - 1
	Fn4903(m, n, H, I)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == H {
		u = n
		v = s
		w = t
		x = I
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ae, af, ag, ah, ai, v, aj, ak, al, d, w, x, am, an, ao int32
	var ap, aq, ar, as, g, at, K, au, av, y, aw, ax, L, ay, c, h int32
	var az, aA, aB, aC, N, aD, aE, O, aF, aG, aH, l, n, aI, i, aJ int32
	var aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, aU, o, z, A, B int32
	var C, P, Q, aV, aW, aX, aY, aZ, a0, a1, R, a2, S, a3, a4, T int32
	var D, E, F, a5, U, a6, a7, V, a8, a9, ba, bb, bc, bd, be, f int32
	var bf, bg, bh, W, X, bi, G, bj, j, p, bk, bl, bm, k, bn, bo int32
	var Y, bp, bq, br, bs, bt, bu, bv, Z, bw, bx, by, bz, bA, bB, bC int32
	var aa, bD, bE, H, bF, ab, ac, bG, bH, bI, bJ, bK, bL, bM, ad, bN int32
	var bO, bP, bQ, bR, bS, bT, I, bU, q, r, s, t, bV, bW, bX, bY int32
	var bZ, b0, J, b1, b2, b3 int32
	u = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	d = l0
	w = u
	x = u
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	g = u
i:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(g == K) != 0 {
		goto j
	}
	y = w
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	c = y
	h = x
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	l = d
	n = h
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	G = l
q:
	bj = m.G1
	if bj == 0 {
		I = G
		goto b
	}
	j = G
	p = n
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	k = j
s:
	bn = m.G1
	if base.B2i32(bn == 0)&base.B2i32(k != 2) != 0 {
		I = k
		goto b
	}
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 3) != 0 {
		goto t
	}
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	I = k
b:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+8))
	al = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = aj
	w = al
	x = ak
	goto g
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = t
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	m.StepsLeft = b
	return 0
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto i
j:
	m.StepsLeft = b - 1
	au = Fn1958(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		q = d
		r = w
		s = x
		t = 0
		goto a
	}
	y = au
	goto k
l:
	if y != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
		L = *(*int32)(unsafe.Add(a, uint32(ax+4)))
		ay = *(*int32)(unsafe.Add(a, _consts[35]))
		c = L
		h = base.B2i32(L != ay)
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	if h != 0 {
		j = d
		p = h
		goto c
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 == 11 {
		j = d
		p = h
		goto c
	}
d:
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	N = Fn4907(m, aC)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto x
	}
	O = 0
y:
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aH = Fn4895(m, aG)
	a = m.M
	b = m.StepsLeft
	l = O
	n = base.B2i32(aH != 0)
	goto o
x:
	aD = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	O = aE
	goto y
p:
	i = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	o = c
	z = l
	A = i
	B = i
	C = n
	P = i
	Q = i
A:
	aV = m.G1
	if aV == 2 {
		goto B
	}
	R = i
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	D = C
	E = P
	F = Q
E:
	a5 = m.G1
	U = 0
	if base.B2i32(a5 == U)|base.B2i32(R == U) != 0 {
		goto F
	}
	V = o
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bi = m.G1
	if bi == X {
		q = l
		r = c
		s = n
		t = X
		goto a
	}
	G = W
	goto q
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = aO
	z = aP
	A = aQ
	B = aR
	C = aS
	P = aU
	Q = aT
	goto A
I:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 28
	W = 0
	goto e
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	R = a1
	goto C
D:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	if C != 0 {
		goto J
	}
	T = 0
K:
	D = T
	E = a4
	F = S
	goto E
J:
	T = 3
	goto K
F:
	m.StepsLeft = b - 1
	a6 = Fn5048(m, F, o, z, A, B, D, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto I
	}
	V = a6
	goto G
H:
	W = V
	goto e
r:
	m.StepsLeft = b - 1
	bl = Fn2073(m, j)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = j
		r = c
		s = p
		t = 2
		goto a
	}
	k = bl
	goto s
t:
	Y = 0
	bp = m.G1
	if bp == 2 {
		goto L
	}
	Z = Y
M:
	bw = m.G1
	if bw == 2 {
		goto N
	}
	aa = Y
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = Z
Q:
	bF = m.G1
	ab = 0
	if base.B2i32(bF == ab)|base.B2i32(aa == ab) != 0 {
		goto R
	}
S:
	bH = m.G1
	if bH == 0 {
		goto T
	}
U:
	bS = m.G1
	if bS == 1 {
		q = k
		r = c
		s = p
		t = 3
		goto a
	}
	goto u
L:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Z = bv
	goto M
V:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ac
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ad
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ad
	goto U
N:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aa = bC
	goto O
P:
	bE = *(*int32)(unsafe.Add(a, _consts[41]))
	H = bE
	goto Q
R:
	ac = 0
	m.StepsLeft = b - 1
	Fn1016(m, H, 16860395, ac)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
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
	return I
}
func Fn2103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, R, S, T, g, U, V, W, X, c, C, D, q, Y int32
	var Z, aa, ab, ac, ad, ae, h, af, ag, E, ah, i, d, ai, F, r int32
	var s, aj, G, ak, al, e, am, H, I, j, t, an, u, ao, ap, aq int32
	var ar, as, k, at, au, av, aw, l, v, w, x, ax, ay, az, aA, aB int32
	var aC, aD, aE, J, K, aF, aG, L, aH, aI, aJ, aK, aL, aM, aN, n int32
	var aO, aP, aQ, N, O, aR, o, aS, y, aT, aU, aV, aW, aX, aY, z int32
	var A, B, aZ, a0, a1, a2, a3, a4, p, a5, a6, a7 int32
	_ = aW
	f = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	c = l0
	C = f
	D = f
	q = f
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	h = f
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	i = C
	d = D
i:
	ai = m.G1
	if i != 0 {
		goto j
	}
	F = 1
k:
	if F != 0 {
		goto l
	}
	j = i
	t = q
m:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	o = j
o:
	aS = m.G1
	if aS != 0 {
		goto p
	}
	y = base.B2i32(10 < uint32(o))
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
a:
	aY = m.G1
	if aY == 0 {
		goto u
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = U
	C = X
	D = V
	q = W
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = B
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	h = ae
	goto g
h:
	ag = m.G0
	E = ag - 16
	m.G0 = E
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	i = ah
	d = E
	goto i
j:
	F = ai
	goto k
l:
	r = i
	s = q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(h == G) != 0 {
		goto w
	}
	e = r
x:
	am = m.G1
	if am == 0 {
		goto y
	}
	I = s
z:
	j = e
	t = I
	goto m
w:
	m.StepsLeft = b - 1
	ak = Fn4342(m, 16885668, 7)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		z = r
		A = s
		B = 0
		goto b
	}
	e = ak
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[42])) = e
	H = base.B2i32(e == 0)
	if e == 0 {
		r = e
		s = H
		goto v
	}
	I = H
	goto z
n:
	u = 0
	ao = m.G1
	if ao == 2 {
		goto A
	}
	l = c
	v = j
	w = u
	x = u
B:
	ax = m.G1
	ay = m.G1
	if ay == 2 {
		goto C
	}
	J = u
D:
	if base.B2i32(ax == 0)|base.B2i32(J == 0) != 0 {
		goto E
	}
	L = l
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = 1
	aR = m.G1
	if aR == O {
		z = j
		A = t
		B = O
		goto b
	}
	o = N
	goto o
A:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = at
	v = au
	w = av
	x = aw
	goto B
H:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	N = 0
	goto c
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = aE
	goto D
E:
	K = 0
	m.StepsLeft = b - 1
	aF = Fn4928(m, l, v, w, x, 10, K)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto H
	}
	L = aF
	goto F
G:
	N = L
	goto c
p:
	y = t
	goto q
r:
	if y != 0 {
		goto a
	}
	if int32(1)<<(uint(o)%32)&1029 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	goto s
t:
	m.StepsLeft = b - 1
	aW = Fn1158(m, 1217, c, 1218, c, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		z = o
		A = y
		B = 2
		goto b
	}
	goto a
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, f, P, Q, R, S, c, g, h, i, T, U int32
	var V, W, X, Y, Z, j, aa, ab, ac, d, ad, v, ae, w, af, ag int32
	var ah, ai, aj, ak, al, p, am, an, ao, ap, aq, ar, as, x, at, au int32
	var q, y, k, av, z, aw, ax, A, ay, az, aA, aB, aC, aD, B, aE int32
	var aF, aG, aH, aI, r, aJ, s, aK, C, l, aL, D, aM, E, aN, e int32
	var aO, F, G, n, aP, aQ, aR, H, I, aS, t, u, aT, aU, aV, aW int32
	var aX, aY, o, aZ, a0, a1 int32
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	g = l1
	h = l2
	i = l3
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	j = 0
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	d = h
h:
	ad = m.G1
	if d != 0 {
		goto i
	}
	v = 1
j:
	if v != 0 {
		goto k
	}
	l = d
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	e = l
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	n = e
p:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	H = n
r:
	I = H
s:
	aS = m.G1
	if aS == 0 {
		goto t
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
	c = P
	g = Q
	h = R
	i = S
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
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
	j = Z
	goto f
g:
	if h != 0 {
		n = h
		goto p
	}
	if i != 0 {
		I = 1
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	d = ac
	goto h
i:
	v = ad
	goto j
k:
	ae = m.G1
	w = 0
	if base.B2i32(ae == w)|base.B2i32(j == w) != 0 {
		goto u
	}
	s = d
v:
	aK = m.G1
	if aK != 0 {
		goto w
	}
	C = s >> 1
x:
	l = C
	goto l
u:
	af = m.G1
	if af == 2 {
		goto y
	}
	p = c
z:
	am = m.G1
	if am == 2 {
		goto A
	}
	x = 0
B:
	at = m.G1
	if at == 0 {
		goto C
	}
	k = p
D:
	av = m.G1
	z = 0
	if base.B2i32(av == z)|base.B2i32(x == z) != 0 {
		goto E
	}
	A = k
F:
	ay = m.G1
	if ay == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G1
	if aJ == 1 {
		t = d
		u = 0
		goto a
	}
	s = r
	goto v
y:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	p = al
	goto z
H:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + B
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = k
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + B
	r = 0
	goto b
A:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	x = as
	goto B
C:
	au = *(*int32)(unsafe.Add(a, uint32(p+8)))
	q = *(*int32)(unsafe.Add(a, uint32(au - -64)))
	if !(0 <= q+1073741824) {
		k = q
		goto D
	}
	y = 1
	r = q<<(uint(y)%32) | y
	goto b
E:
	m.StepsLeft = b - 1
	aw = Fn360(m, k)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto H
	}
	A = aw
	goto F
G:
	r = A
	goto b
w:
	C = s
	goto x
m:
	D = 0
	m.StepsLeft = b - 1
	aM = Fn2244(m, c, l, -1, 17, D, D)
	a = m.M
	b = m.StepsLeft
	E = 1
	aN = m.G1
	if aN == E {
		t = l
		u = E
		goto a
	}
	e = aM
	goto n
o:
	F = g + 12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(G+4))) = e
	m.StepsLeft = b
	return 1
q:
	m.StepsLeft = b - 1
	aQ = Fn2254(m, c, g, n, i)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		t = n
		u = 2
		goto a
	}
	H = aQ
	goto r
t:
	m.StepsLeft = b
	return I
}
func Fn2280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, i, e, o, J int32
	var K, aI, aJ, aK, aL, aM, aN, aO, p, aP, aQ, L, N, aR, O, f int32
	var g, q, P, aS, r, Q, l, s, R, S, t, T, U, u, V, W int32
	var v, X, Y, aT, w, aU, Z, x, aV, aW, aX, aY, aZ, y, a0, a1 int32
	var a2, c, z, A, a3, a4, a5, a6, a7, a8, a9, B, ba, aa, bb, bc int32
	var d, bd, C, be, D, ab, ac, ad, ae, af, ag, ah, n, ai, bf, bg int32
	var aj, bh, ak, bi, bj, al, am, an, ao, bk, bl, bm, bn, bo, bp, E int32
	var bq, br, bs, ap, bt, F, bu, bv, G, bw, bx, aq, ar, H, as, I int32
	var by, bz, at, bA, bB, bC, au, av, aw, bD, bE, bF, bG, bH, bI, j int32
	var bJ, bK, bL int32
	var ax int64
	_ = bz
	k = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	i = l0
	e = l1
	o = k
	J = k
	K = k
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	p = k
j:
	aP = m.G1
	if aP != 0 {
		goto k
	}
	aQ = m.G0
	L = aQ - 16
	m.G0 = L
	N = i + 12
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(aR+80)))
	f = O
	g = L
	q = N
	P = base.B2i32(O == 0)
l:
	aS = m.G1
	if P|aS == 0 {
		goto m
	}
	aU = m.G1
	Z = 0
	if base.B2i32(aU == Z)|base.B2i32(p == Z) != 0 {
		goto n
	}
	F = f
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
q:
	G = F
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	I = i
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
a:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aD
	e = aH
	o = aE
	J = aF
	K = aG
	goto h
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aw
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	p = aO
	goto j
k:
	f = o
	g = J
	q = K
	P = o
	goto l
m:
	r = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q <= r {
		w = r
		goto c
	}
	if 170 < uint32(e) {
		goto w
	}
	l = e
x:
	s = *(*int32)(unsafe.Add(a, uint32(f+12)))
	R = 1
	S = Q - R
	t = l & S
	T = *(*int32)(unsafe.Add(a, uint32(s+t<<3)))
	if l != int32(uint32(T)>>(uint(R)%32)) {
		goto y
	}
	Y = t
z:
	aT = *(*int32)(unsafe.Add(a, uint32(s+Y<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aT
	w = 1
c:
	if w == 0 {
		G = f
		goto r
	}
	goto a
w:
	l = int32(uint32(e) >> 4)
	goto x
y:
	U = t
	u = 1
	V = T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V&1 == 0 {
		w = r
		goto c
	}
	W = 1
	v = (U + u) & S
	X = *(*int32)(unsafe.Add(a, uint32(s+v<<3)))
	if l != int32(uint32(X)>>(uint(W)%32)) {
		U = v
		u = u + W
		V = X
		goto A
	}
	Y = v
	goto z
n:
	x = 0
	aV = m.G1
	if aV == 2 {
		goto B
	}
	c = 1
	z = x
	A = x
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	B = x
E:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(B == aa) != 0 {
		goto F
	}
	d = A
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	C = z
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	n = c
	ai = C
K:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(B == 1) != 0 {
		goto L
	}
	ak = n
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
d:
	bj = m.G1
	if bj == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		au = i
		av = f
		aw = 0
		goto b
	}
	F = ap
	goto o
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = a0
	z = a1
	A = a2
	goto C
f:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ao
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = an
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ap = 0
	goto e
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	B = a9
	goto E
F:
	m.StepsLeft = b - 1
	bb = Fn1509(m, 16)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		al = c
		am = z
		an = A
		ao = 0
		goto f
	}
	d = bb
	goto G
H:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	C = base.B2i32(c <= 0)
	goto I
J:
	if C != 0 {
		goto d
	}
	D = 2
	ab = int32(uint32(c) >> 3)
	ac = ab | int32(uint32(int32(uint32(c)>>(uint(D)%32))|c|ab)>>(uint(D)%32))
	ad = 4
	ae = ac | int32(uint32(ac)>>(uint(ad)%32))
	af = ae | int32(uint32(ae)>>8)
	ag = int32(uint32(af) >> 16)
	ah = (af|ag)<<(uint(D)%32) + ad
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	n = ah
	ai = ag
	goto K
L:
	m.StepsLeft = b - 1
	bg = Fn1441(m, n, 8)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bh = m.G1
	if bh == aj {
		al = n
		am = ai
		an = d
		ao = aj
		goto f
	}
	ak = bg
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	goto d
O:
	ap = d
	goto e
p:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(bv+80))) = F
	goto q
s:
	bx = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aq = bx + 164
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + H
	as = ar<<(uint(H)%32) | H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = as
	I = as
	goto t
u:
	m.StepsLeft = b - 1
	bz = Fn4373(m, G, e, I)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		au = I
		av = G
		aw = at
		goto b
	}
	goto a
v:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	m.StepsLeft = b
	return bC
}
func Fn2349(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, N, O, P, Q, h, R, S, T, U, d, p, q, r, V int32
	var W, X, Y, Z, aa, ab, n, ac, ad, s, ae, t, u, e, i, f int32
	var af, ag, v, o, ah, ai, aj, ak, al, w, am, an, x, y, ao, ap int32
	var aq, ar, as, at, au, z, av, aw, A, ax, B, j, g, ay, az, C int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, E, aM, k int32
	var aN, aO, F, aP, aQ, G, aR, aS, H, I, aT, J, K, aU, aV, aW int32
	var aX, aY, aZ, l, a0, a1, a2 int32
	c = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	p = c
	q = c
	r = c
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = c
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	u = c
	e = p
	i = q
	f = r
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	ag = m.G1
	v = 0
	if base.B2i32(ag == v)|base.B2i32(n == v) != 0 {
		goto k
	}
	k = d
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	G = k
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	H = i
t:
	I = H
u:
	aT = m.G1
	if aT == 0 {
		goto v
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
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = R
	p = U
	q = S
	r = T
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
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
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
	n = ab
	goto f
g:
	ad = m.G0
	s = ad - 16
	m.G0 = s
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(uint32(ae)>>8) & 127
	u = t - 31
	e = t
	i = 0
	f = s
	goto h
i:
	switch u {
	case 0, 1, 5, 6, 9, 72:
		G = d
		goto r
	default:
	case 7, 8:
		I = i
		goto u
	}
	goto j
k:
	o = 0
	ah = m.G1
	if ah == 2 {
		goto w
	}
	x = o
	y = o
x:
	ao = m.G1
	if ao == 2 {
		goto y
	}
	z = o
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	j = x
	g = y
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
D:
	az = m.G1
	C = 0
	if base.B2i32(az == C)|base.B2i32(z == C) != 0 {
		goto E
	}
F:
	aB = m.G1
	if aB == 0 {
		goto G
	}
H:
	aC = m.G1
	if aC == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		J = d
		K = 0
		goto a
	}
	k = E
	goto l
w:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = an
	y = am
	goto x
J:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	E = 0
	goto b
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto z
A:
	aw = m.G0
	A = aw - 16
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
	ax = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[44])))
	B = ax
	goto L
C:
	if j != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto D
E:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, g)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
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
	Fn1035(m, 16803444, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	aP = m.G1
	if aP == F {
		J = k
		K = F
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aS = *(*int32)(unsafe.Add(a, uint32(G+24)))
	H = aS
	goto t
v:
	m.G0 = f + 16
	m.StepsLeft = b
	return I
}
func Fn2473(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, F, G, H, I, k, J, K, L, e, l, n, N, O, P int32
	var Q, R, S, T, f, U, v, V, W, o, X, w, x, Y, d, g int32
	var h, Z, y, aa, z, ab, ac, ad, A, i, ae, af, c, B, ag, C int32
	var ah, D, ai, p, aj, ak, al, q, r, s, t, am, an, ao, ap, aq int32
	var ar, u, as, at, au int32
	j = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	e = l0
	l = j
	n = j
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	f = j
f:
	U = m.G1
	v = 0
	if base.B2i32(U == v)|base.B2i32(f == v) != 0 {
		goto g
	}
	o = e
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	d = o
	g = l
	h = n
j:
	Z = m.G1
	if d != 0 {
		goto k
	}
	y = 1
l:
	if y != 0 {
		goto m
	}
	i = d
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	p = i
p:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	al = m.G1
	if al == 0 {
		goto s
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
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = J
	l = L
	n = K
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	f = T
	goto f
g:
	m.StepsLeft = b - 1
	V = Fn1043(m, e, 17117908)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		q = e
		r = l
		s = n
		t = 0
		goto a
	}
	o = V
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = w + 8
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = Y
	g = w
	h = x
	goto j
k:
	y = Z
	goto l
m:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	ac = m.G1
	if ac != 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	A = ad
w:
	i = A
	goto n
t:
	m.StepsLeft = b - 1
	Fn2265(m, g)
	a = m.M
	b = m.StepsLeft
	z = 1
	ab = m.G1
	if ab == z {
		q = d
		r = g
		s = h
		t = z
		goto a
	}
	goto u
v:
	A = d
	goto w
o:
	af = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if af == 0 {
		ai = *(*int32)(unsafe.Add(a, _consts[4]))
		p = ai
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(i+52)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if B&31 == 5 {
		D = c
		goto x
	}
b:
	if B&8192 != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = ag
z:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah
x:
	m.StepsLeft = b
	return D
y:
	C = c + 8
	goto z
q:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16851226, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		q = p
		r = g
		s = h
		t = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2474(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, F, G, H, I, k, J, K, L, e, l, n, N, O, P int32
	var Q, R, S, T, f, U, v, V, W, o, X, w, x, Y, d, g int32
	var h, Z, y, aa, z, ab, ac, ad, A, i, ae, af, c, B, ag, C int32
	var ah, D, ai, p, aj, ak, al, q, r, s, t, am, an, ao, ap, aq int32
	var ar, u, as, at, au int32
	j = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	e = l0
	l = j
	n = j
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	f = j
f:
	U = m.G1
	v = 0
	if base.B2i32(U == v)|base.B2i32(f == v) != 0 {
		goto g
	}
	o = e
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	d = o
	g = l
	h = n
j:
	Z = m.G1
	if d != 0 {
		goto k
	}
	y = 1
l:
	if y != 0 {
		goto m
	}
	i = d
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	p = i
p:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	al = m.G1
	if al == 0 {
		goto s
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
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = J
	l = L
	n = K
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	f = T
	goto f
g:
	m.StepsLeft = b - 1
	V = Fn1043(m, e, 17117908)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		q = e
		r = l
		s = n
		t = 0
		goto a
	}
	o = V
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = w + 8
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = Y
	g = w
	h = x
	goto j
k:
	y = Z
	goto l
m:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	ac = m.G1
	if ac != 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	A = ad
w:
	i = A
	goto n
t:
	m.StepsLeft = b - 1
	Fn2265(m, g)
	a = m.M
	b = m.StepsLeft
	z = 1
	ab = m.G1
	if ab == z {
		q = d
		r = g
		s = h
		t = z
		goto a
	}
	goto u
v:
	A = d
	goto w
o:
	af = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if af == 0 {
		ai = *(*int32)(unsafe.Add(a, _consts[4]))
		p = ai
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(i+52)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if B&31 == 5 {
		D = c
		goto x
	}
b:
	if B&8192 != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = ag
z:
	ah = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ah
x:
	m.StepsLeft = b
	return D
y:
	C = c + 8
	goto z
q:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16851226, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		q = p
		r = g
		s = h
		t = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2479(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, F, G, H, I, i, J, K, L, N, c, s, t, u, O int32
	var P, Q, R, S, T, U, e, V, y, W, X, v, Y, z, A, Z int32
	var f, d, g, aa, B, ab, C, ac, ad, ae, D, w, af, ag, j, ah int32
	var ai, k, aj, ak, al, x, am, an, ao, l, n, o, p, q, ap, aq int32
	var ar, as, at, au, r, av, aw, ax int32
	h = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	c = l0
	s = h
	t = h
	u = h
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	e = h
e:
	V = m.G1
	y = 0
	if base.B2i32(V == y)|base.B2i32(e == y) != 0 {
		goto f
	}
	v = t
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	f = s
	d = v
	g = u
i:
	aa = m.G1
	if f != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
	w = f
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	j = w
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	k = c
q:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	x = k
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = J
	s = K
	t = N
	u = L
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = q
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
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
	e = U
	goto e
f:
	m.StepsLeft = b - 1
	W = Fn1043(m, c, 17117908)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		l = c
		n = s
		o = t
		p = u
		q = 0
		goto a
	}
	v = W
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	A = z + 8
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	f = Z
	d = z
	g = A
	goto i
j:
	B = aa
	goto k
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	ad = m.G1
	if ad != 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ae
B:
	w = D
	goto m
y:
	m.StepsLeft = b - 1
	Fn2265(m, d)
	a = m.M
	b = m.StepsLeft
	C = 1
	ac = m.G1
	if ac == C {
		l = c
		n = f
		o = d
		p = g
		q = C
		goto a
	}
	goto z
A:
	D = f
	goto B
n:
	ag = *(*int32)(unsafe.Add(a, uint32(w+60)))
	j = ag
	goto o
p:
	if j != 0 {
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	k = ai
	goto q
r:
	m.StepsLeft = b - 1
	Fn1016(m, k, 16851226, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		l = k
		n = j
		o = d
		p = g
		q = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn2460(m, d, 1554, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		l = x
		n = j
		o = d
		p = g
		q = 3
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return x
}
func Fn2494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ax, ay, az, aA, aB, x, aC, aD, aE, c, y, p, aF, aG, aH int32
	var aI, aJ, aK, aL, f, aM, z, aN, aO, aP, P, aQ, aR, Q, R, aS int32
	var aT, aU, aV, aW, S, aX, aY, q, T, aZ, a0, a1, a2, a3, a4, a5 int32
	var U, a6, a7, A, a8, V, a9, ba, W, bb, bc, bd, be, bf, bg, bh int32
	var X, bi, bj, bk, Y, bl, B, bm, r, bn, C, bo, bp, bq, br, bs int32
	var D, bt, bu, bv, g, Z, aa, bw, bx, by, bz, bA, bB, bC, ab, bD int32
	var bE, ac, bF, ad, E, F, bG, ae, af, bH, bI, ag, bJ, bK, bL, bM int32
	var bN, bO, bP, G, bQ, bR, bS, ah, ai, bT, H, bU, s, bV, j, bW int32
	var bX, bY, bZ, b0, k, b1, b2, b3, b4, b5, e, aj, ak, al, am, b6 int32
	var b7, b8, b9, ca, cb, cc, t, cd, ce, cf, cg, an, ao, ch, ap, aq int32
	var ar, u, v, h, I, ci, as, cj, ck, i, cl, w, cm, cn, at, co int32
	var cp, cq, cr, au, cs, J, K, L, ct, cu, cv, cw, cx, cy, l, cz int32
	var cA, cB, av, cC, aw, d, cD, cE, cF, cG, cH, cI, cJ, n, o, cK int32
	var cL, cM, cN, cO, cP, N, cQ, cR, cS int32
	_, _ = cE, cH
	O = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	c = l0
	y = l1
	p = l2
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	f = O
k:
	aM = m.G1
	if aM != 0 {
		goto l
	}
	z = base.B2i32(c == 0)
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	P = z
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
q:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(f == Q) != 0 {
		goto r
	}
	B = c
s:
	bm = m.G1
	if bm == 0 {
		d = B
		goto a
	}
	r = B
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	H = r
v:
	bU = m.G1
	if bU == 0 {
		d = H
		goto a
	}
	s = H
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aw = s
y:
	d = aw
a:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = aC
	y = aD
	p = aE
	goto i
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = o
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	m.StepsLeft = b
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto k
l:
	z = O
	goto m
n:
	if z != 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aO != 0 {
		d = c
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aP&31 - 5
	goto o
p:
	switch P {
	case 0:
	default:
		d = c
		goto a
	case 2:
		r = c
		goto t
	case 3:
		s = c
		goto w
	}
	goto q
r:
	R = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	q = c
	T = R
F:
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	U = R
H:
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	A = T
J:
	a8 = m.G1
	V = 0
	if base.B2i32(a8 == V)|base.B2i32(U == V) != 0 {
		goto K
	}
	W = q
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bl = m.G1
	if bl == 1 {
		n = c
		o = 0
		goto b
	}
	B = Y
	goto s
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q = aX
	T = aY
	goto F
N:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	Y = 0
	goto e
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	U = a5
	goto H
I:
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	A = a7
	goto J
K:
	m.StepsLeft = b - 1
	a9 = Fn4012(m, A, q)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto N
	}
	W = a9
	goto L
M:
	Y = W
	goto e
u:
	C = 0
	bo = m.G1
	if bo == 2 {
		goto O
	}
	g = r
	Z = C
	aa = C
P:
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	ab = C
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	E = Z
	F = aa
T:
	bG = m.G1
	ae = 0
	if base.B2i32(bG == ae)|base.B2i32(ab == ae) != 0 {
		goto U
	}
	ag = g
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = 1
	bT = m.G1
	if bT == ai {
		n = r
		o = ai
		goto b
	}
	H = ah
	goto v
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g = bt
	Z = bv
	aa = bu
	goto P
X:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = af
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	ah = 0
	goto f
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ab = bC
	goto R
S:
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if ac&8192 != 0 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ad = bF
Z:
	E = bE
	F = ad
	goto T
Y:
	ad = int32(uint32(ac)>>15) & 127
	goto Z
U:
	af = 0
	m.StepsLeft = b - 1
	bH = Fn195(m, g, E, af, F)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto X
	}
	ag = bH
	goto V
W:
	ah = ag
	goto f
x:
	j = 0
	bW = m.G1
	if bW == 2 {
		goto aa
	}
	e = s
	aj = j
	ak = j
	al = j
	am = j
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ac
	}
	t = j
ad:
	cd = m.G1
	if cd == 0 {
		goto ae
	}
	u = aj
	v = ak
	h = al
	I = am
af:
	ci = m.G1
	as = 0
	if base.B2i32(ci == as)|base.B2i32(t == as) != 0 {
		goto ag
	}
	i = v
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	w = u
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(t == 1) != 0 {
		goto am
	}
c:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(t == 2) != 0 {
		goto an
	}
	au = e
ao:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cC = m.G1
	if cC == 1 {
		n = s
		o = 2
		goto b
	}
	aw = av
	goto y
aa:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = b1
	aj = b2
	ak = b5
	al = b3
	am = b4
	goto ab
d:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = L
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	av = 0
	goto g
ac:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	t = cc
	goto ad
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cf = *(*int32)(unsafe.Add(a, _consts[25]))
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = an & 32768
	if ao == 0 {
		goto aq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ap = ch
ar:
	if ap != 0 {
		goto as
	}
	aq = 48
at:
	if ao != 0 {
		goto au
	}
	ar = 48
av:
	u = ar
	v = cf
	h = ce
	I = cg
	goto af
aq:
	ap = int32(uint32(an)>>16) & 15
	goto ar
as:
	aq = 44
	goto at
au:
	ar = aq
	goto av
ag:
	m.StepsLeft = b - 1
	cj = Fn1440(m, I, v, 8, u)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		J = u
		K = v
		L = 0
		goto d
	}
	i = cj
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = h
	w = base.B2i32(h == 0)
	goto aj
ak:
	if w != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn1499(m, i, h)
	a = m.M
	b = m.StepsLeft
	at = 1
	co = m.G1
	if co == at {
		J = w
		K = i
		L = at
		goto d
	}
	goto c
an:
	m.StepsLeft = b - 1
	cq = Fn1635(m, i, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		J = w
		K = i
		L = 2
		goto d
	}
	au = cq
	goto ao
ap:
	av = au
	goto g
z:
	m.StepsLeft = b - 1
	cE = Fn183(m, p, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = d
		o = 3
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	cH = Fn183(m, p, y)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = d
		o = 4
		goto b
	}
	goto C
D:
	m.StepsLeft = b
	return 0
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, g, d int32
	var w, x, y, z, A, ad, ae, af, ag, ah, ai, aj, B, ak, C, al int32
	var k, l, h, am, D, E, F, G, n, o, H, i, p, an, ao, ap int32
	var I, aq, q, ar, J, as, at, au, av, aw, K, ax, ay, j, r, az int32
	var aA, aB, aC, aD, aE, aF, s, aG, L, aH, aI, t, aJ, N, aK, O int32
	var P, aL, aM, aN, aO, aP, aQ, Q, aR, aS, aT, aU, aV, u, v, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	f = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	d = l1
	w = f
	x = f
	y = f
	z = f
	A = f
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	B = f
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	l = w
	h = x
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	E = l
	F = h
	G = y
	n = z
	o = A
k:
	H = E
	i = F
	p = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an == 0 {
		goto m
	}
	q = H
n:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(B == J) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
a:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = W
	d = ac
	w = X
	x = Y
	y = Z
	z = aa
	A = ab
	goto e
s:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 28
	m.StepsLeft = b
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	B = aj
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+8)))
	k = al
u:
	l = base.B2i32(k <= 0)
	h = k
	goto i
t:
	k = int32(uint32(C)>>15) & 127
	goto u
j:
	if l != 0 {
		goto a
	}
	D = h << 2
	E = D
	F = D - 4
	G = h + 1
	n = d + 8
	o = d + 16
	goto k
m:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ao&32 != 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	I = ap
w:
	aq = *(*int32)(unsafe.Add(a, uint32(I+i)))
	q = aq
	goto n
v:
	I = n
	goto w
o:
	as = m.G1
	if as == 2 {
		goto x
	}
	j = g
	r = q
y:
	az = m.G1
	if az == 2 {
		goto z
	}
	s = 0
A:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(s == L) != 0 {
		goto B
	}
	t = j
C:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
b:
	aU = m.G1
	if aU == 1 {
		goto s
	}
	goto p
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = ax
	r = ay
	goto y
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = r
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto b
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	s = aF
	goto A
B:
	m.StepsLeft = b - 1
	aH = Fn502(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		O = j
		P = 0
		goto c
	}
	t = aH
	goto C
D:
	m.StepsLeft = b - 1
	Fn472(m, t, r)
	a = m.M
	b = m.StepsLeft
	N = 1
	aK = m.G1
	if aK == N {
		O = t
		P = N
		goto c
	}
	goto b
q:
	u = 1
	v = p - u
	aW = base.B2i32(uint32(u) < uint32(v))
	if uint32(u) < uint32(v) {
		H = aW
		i = i - 4
		p = v
		goto l
	}
	goto a
r:
	m.StepsLeft = b
	return g
}
func Fn2590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, at, au, n, B, av, c, aw, f, X, o, ax, C, d, ay, az float64
	var aA, g, aB, D, e, E, aC, F, p, q float64
	var aD, aE, aF, aG, aH, r, aI, aJ, h, G, aK, aL, aM, aN, aO, aP int32
	var aQ, i, aR, Y, aS, aT, Z, aU, aV, s, aW, aa, aX, H, aY, I int32
	var aZ, a0, a1, a2, a3, J, a4, a5, ab, ac, a6, a7, a8, a9, ba, bb int32
	var bc, K, bd, be, bf, t, L, bg, ad, bh, bi, j, bj, bk, ae, bl int32
	var bm, af, ag, bn, bo, bp, bq, br, bs, N, bt, bu, bv, ah, bw, O int32
	var bx, u, by, P, ai, aj, v, k, w, bz, Q, bA, bB, bC, bD, bE int32
	var R, bF, bG, ak, al, bH, bI, bJ, bK, bL, bM, bN, S, bO, bP, bQ int32
	var x, T, bR, am, bS, bT, l, bU, bV, an, bW, bX, ao, ap, bY, bZ int32
	var b0, b1, b2, b3, U, b4, b5, b6, aq, b7, ar, b8, y, z, b9, ca int32
	var cb, cc, cd, ce, A, cf, cg, ch int32
	var as, V int64
	W = float64(0)
	aD = m.G1
	if aD == 2 {
		goto i
	}
	h = l0
	G = l1
	n = W
	B = W
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	i = 0
l:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)|base.B2i32(i == Y) != 0 {
		goto m
	}
	c = B
n:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	f = n
p:
	aV = m.G1
	if aV != 0 {
		goto q
	}
	s = base.F64_ne(c, float64(0))
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	H = s
	o = f
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	O = H
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	u = O
	d = o
c:
	by = m.G1
	if by == 0 {
		goto x
	}
	E = d
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	ar = u
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*float64)(unsafe.Add(a, uint32(r)+8))
	au = *(*float64)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = aI
	G = aJ
	n = at
	B = au
	goto j
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = q
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	m.StepsLeft = b
	return 0
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto l
m:
	m.StepsLeft = b - 1
	av = Fn2868(m, G)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		y = h
		p = n
		q = B
		z = 0
		goto b
	}
	c = av
	goto n
o:
	m.StepsLeft = b - 1
	aw = Fn2868(m, h)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aU = m.G1
	if aU == Z {
		y = h
		p = n
		q = c
		z = Z
		goto b
	}
	f = aw
	goto p
q:
	s = h
	goto r
s:
	if s != 0 {
		u = s
		d = f
		goto c
	}
	aa = base.F64_ne(f, float64(0))
	if aa != 0 {
		u = aa
		d = f
		goto c
	}
	aX = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		goto C
	}
	X = f
D:
	H = aX
	o = X
	goto t
C:
	X = base.F64_copysign(float64(3.141592653589793), f)
	goto D
u:
	I = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	C = o
	ab = I
	ac = I
F:
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	K = I
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	t = ab
	L = ac
J:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(K == ad) != 0 {
		goto K
	}
	j = t
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
N:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(K == 1) != 0 {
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
d:
	bw = m.G1
	if bw == 1 {
		y = H
		p = o
		q = c
		z = 2
		goto b
	}
	O = ah
	goto v
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	ax = *(*float64)(unsafe.Add(a, uint32(J)))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	C = ax
	ab = a5
	ac = a4
	goto F
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ag
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*float64)(unsafe.Add(a, uint32(N))) = C
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = L
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ah = 0
	goto d
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	K = bc
	goto H
I:
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	t = bf
	L = be
	goto J
K:
	m.StepsLeft = b - 1
	bh = Fn1440(m, t, L, 4, 16)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		af = t
		ag = 0
		goto e
	}
	j = bh
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(j+8))) = C
	goto N
O:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bl = m.G1
	if bl == ae {
		af = j
		ag = ae
		goto e
	}
	goto P
Q:
	ah = j
	goto d
w:
	m.StepsLeft = b
	return O
x:
	if base.F64_eq(c, c)&base.F64_eq(d, d) == 0 {
		goto R
	}
	as = base.I64_reinterpret_f64(c)
	P = base.I32_wrap_i64(int64(uint64(as) >> 32))
	ai = base.I32_wrap_i64(as)
	if P-1072693248|ai == 0 {
		goto S
	}
	aj = int32(uint32(P)>>30) & 2
	V = base.I64_reinterpret_f64(d)
	v = aj | base.I32_wrap_i64(int64(uint64(V)>>63))
	k = base.I32_wrap_i64(int64(uint64(V)>>32)) & 2147483647
	if k|base.I32_wrap_i64(V) == 0 {
		goto T
	}
	w = P & 2147483647
	if w|ai == 0 {
		goto U
	}
	if w == 2146435072 {
		goto V
	}
	if base.B2i32(k != 2146435072)&base.B2i32(uint32(k) <= uint32(w+67108864)) == 0 {
		goto W
	}
	if aj != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	aA = Fn5966(m, base.F64_abs(base.F64_div(d, c)))
	a = m.M
	b = m.StepsLeft
	g = aA
Z:
	switch v - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		D = g
	}
f:
	e = D
a:
	E = e
	goto y
R:
	e = base.F64_add(d, c)
	goto a
S:
	m.StepsLeft = b - 1
	ay = Fn5966(m, d)
	a = m.M
	b = m.StepsLeft
	e = ay
	goto a
T:
	switch v - 2 {
	case 0:
		goto ad
	case 1:
	default:
		D = d
		goto f
	}
	e = float64(-3.141592653589793)
	goto a
ad:
	e = float64(3.141592653589793)
	goto a
U:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
ae:
	aB = *(*float64)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[45])))
	D = aB
	goto f
V:
	if k != 2146435072 {
		goto ae
	}
	az = *(*float64)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[46])))
	e = az
	goto a
W:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
X:
	if uint32(k+67108864) < uint32(w) {
		g = float64(0)
		goto Z
	}
	goto Y
ac:
	e = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ab:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
aa:
	e = base.F64_neg(g)
	goto a
z:
	Q = 0
	bA = m.G1
	if bA == 2 {
		goto af
	}
	F = E
	ak = Q
	al = Q
ag:
	bH = m.G1
	if bH == 2 {
		goto ah
	}
	S = Q
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
	x = ak
	T = al
ak:
	bR = m.G1
	am = 0
	if base.B2i32(bR == am)|base.B2i32(S == am) != 0 {
		goto al
	}
	l = x
am:
	bU = m.G1
	if bU == 0 {
		goto an
	}
ao:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(S == 1) != 0 {
		goto ap
	}
aq:
	bX = m.G1
	if bX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b7 = m.G1
	if b7 == 1 {
		y = u
		p = E
		q = c
		z = 3
		goto b
	}
	ar = aq
	goto A
af:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bE)))
	aC = *(*float64)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	F = aC
	ak = bG
	al = bF
	goto ag
h:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ap
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*float64)(unsafe.Add(a, uint32(U))) = F
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = T
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aq = 0
	goto g
ah:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = bN
	goto ai
aj:
	bP = *(*int32)(unsafe.Add(a, _consts[24]))
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	x = bQ
	T = bP
	goto ak
al:
	m.StepsLeft = b - 1
	bS = Fn1440(m, x, T, 4, 16)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ao = x
		ap = 0
		goto h
	}
	l = bS
	goto am
an:
	*(*float64)(unsafe.Add(a, uint32(l+8))) = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4765(m, l)
	a = m.M
	b = m.StepsLeft
	an = 1
	bW = m.G1
	if bW == an {
		ao = l
		ap = an
		goto h
	}
	goto aq
ar:
	aq = l
	goto g
B:
	m.StepsLeft = b
	return ar
}
func Fn2591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, au, av, o, B, aw, c, ax, f, Y, p, ay, C, d, az, aA float64
	var aB, g, aC, D, e, E, aD, F, q, r float64
	var aE, aF, aG, aH, aI, h, aJ, aK, aL, s, G, H, aM, aN, aO, aP int32
	var aQ, aR, aS, i, aT, Z, aU, aV, aa, aW, aX, t, aY, ab, aZ, I int32
	var a0, J, a1, a2, a3, a4, a5, K, a6, a7, ac, ad, a8, a9, ba, bb int32
	var bc, bd, be, L, bf, bg, bh, u, N, bi, ae, bj, bk, j, bl, bm int32
	var af, bn, bo, ag, ah, bp, bq, br, bs, bt, bu, O, bv, bw, bx, ai int32
	var by, P, bz, v, bA, Q, aj, ak, w, k, x, bB, R, bC, bD, bE int32
	var bF, bG, S, bH, bI, al, am, bJ, bK, bL, bM, bN, bO, bP, T, bQ int32
	var bR, bS, y, U, bT, an, bU, bV, l, bW, bX, ao, bY, bZ, ap, aq int32
	var b0, b1, b2, b3, b4, b5, V, b6, b7, b8, ar, b9, as, ca, z, A int32
	var cb, cc, cd, ce, cf, cg, n, ch, ci, cj int32
	var at, W int64
	X = float64(0)
	aE = m.G1
	if aE == 2 {
		goto i
	}
	s = l0
	G = l1
	H = l2
	o = X
	B = X
j:
	aM = m.G1
	if aM == 2 {
		goto k
	}
	i = 0
l:
	aT = m.G1
	Z = 0
	if base.B2i32(aT == Z)|base.B2i32(i == Z) != 0 {
		goto m
	}
	c = B
n:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	f = o
p:
	aX = m.G1
	if aX != 0 {
		goto q
	}
	t = base.F64_ne(c, float64(0))
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	I = t
	p = f
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	P = I
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	v = P
	d = p
c:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	E = d
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	as = v
A:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*float64)(unsafe.Add(a, uint32(h)+12))
	av = *(*float64)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = aJ
	G = aL
	H = aK
	o = au
	B = av
	goto j
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = A
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = q
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = r
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	m.StepsLeft = b
	return 0
k:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto l
m:
	m.StepsLeft = b - 1
	aw = Fn2868(m, H)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = s
		q = o
		r = B
		A = 0
		goto b
	}
	c = aw
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn2868(m, G)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aW = m.G1
	if aW == aa {
		z = s
		q = o
		r = c
		A = aa
		goto b
	}
	f = ax
	goto p
q:
	t = s
	goto r
s:
	if t != 0 {
		v = t
		d = f
		goto c
	}
	ab = base.F64_ne(f, float64(0))
	if ab != 0 {
		v = ab
		d = f
		goto c
	}
	aZ = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		goto C
	}
	Y = f
D:
	I = aZ
	p = Y
	goto t
C:
	Y = base.F64_copysign(float64(3.141592653589793), f)
	goto D
u:
	J = 0
	a1 = m.G1
	if a1 == 2 {
		goto E
	}
	C = p
	ac = J
	ad = J
F:
	a8 = m.G1
	if a8 == 2 {
		goto G
	}
	L = J
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	u = ac
	N = ad
J:
	bi = m.G1
	ae = 0
	if base.B2i32(bi == ae)|base.B2i32(L == ae) != 0 {
		goto K
	}
	j = u
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
N:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(L == 1) != 0 {
		goto O
	}
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		z = I
		q = p
		r = c
		A = 2
		goto b
	}
	P = ai
	goto v
E:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	ay = *(*float64)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	C = ay
	ac = a7
	ad = a6
	goto F
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*float64)(unsafe.Add(a, uint32(O))) = C
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	ai = 0
	goto d
G:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	L = be
	goto H
I:
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	u = bh
	N = bg
	goto J
K:
	m.StepsLeft = b - 1
	bj = Fn1440(m, u, N, 4, 16)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		ag = u
		ah = 0
		goto e
	}
	j = bj
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(j+8))) = C
	goto N
O:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	af = 1
	bn = m.G1
	if bn == af {
		ag = j
		ah = af
		goto e
	}
	goto P
Q:
	ai = j
	goto d
w:
	m.StepsLeft = b
	return P
x:
	if base.F64_eq(c, c)&base.F64_eq(d, d) == 0 {
		goto R
	}
	at = base.I64_reinterpret_f64(c)
	Q = base.I32_wrap_i64(int64(uint64(at) >> 32))
	aj = base.I32_wrap_i64(at)
	if Q-1072693248|aj == 0 {
		goto S
	}
	ak = int32(uint32(Q)>>30) & 2
	W = base.I64_reinterpret_f64(d)
	w = ak | base.I32_wrap_i64(int64(uint64(W)>>63))
	k = base.I32_wrap_i64(int64(uint64(W)>>32)) & 2147483647
	if k|base.I32_wrap_i64(W) == 0 {
		goto T
	}
	x = Q & 2147483647
	if x|aj == 0 {
		goto U
	}
	if x == 2146435072 {
		goto V
	}
	if base.B2i32(k != 2146435072)&base.B2i32(uint32(k) <= uint32(x+67108864)) == 0 {
		goto W
	}
	if ak != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	aB = Fn5966(m, base.F64_abs(base.F64_div(d, c)))
	a = m.M
	b = m.StepsLeft
	g = aB
Z:
	switch w - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		D = g
	}
f:
	e = D
a:
	E = e
	goto y
R:
	e = base.F64_add(d, c)
	goto a
S:
	m.StepsLeft = b - 1
	az = Fn5966(m, d)
	a = m.M
	b = m.StepsLeft
	e = az
	goto a
T:
	switch w - 2 {
	case 0:
		goto ad
	case 1:
	default:
		D = d
		goto f
	}
	e = float64(-3.141592653589793)
	goto a
ad:
	e = float64(3.141592653589793)
	goto a
U:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
ae:
	aC = *(*float64)(unsafe.Add(a, uint32(w<<3)+uint32(_consts[45])))
	D = aC
	goto f
V:
	if k != 2146435072 {
		goto ae
	}
	aA = *(*float64)(unsafe.Add(a, uint32(w<<3)+uint32(_consts[46])))
	e = aA
	goto a
W:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
X:
	if uint32(k+67108864) < uint32(x) {
		g = float64(0)
		goto Z
	}
	goto Y
ac:
	e = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ab:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
aa:
	e = base.F64_neg(g)
	goto a
z:
	R = 0
	bC = m.G1
	if bC == 2 {
		goto af
	}
	F = E
	al = R
	am = R
ag:
	bJ = m.G1
	if bJ == 2 {
		goto ah
	}
	T = R
ai:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	y = al
	U = am
ak:
	bT = m.G1
	an = 0
	if base.B2i32(bT == an)|base.B2i32(T == an) != 0 {
		goto al
	}
	l = y
am:
	bW = m.G1
	if bW == 0 {
		goto an
	}
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(T == 1) != 0 {
		goto ap
	}
aq:
	bZ = m.G1
	if bZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		z = v
		q = E
		r = c
		A = 3
		goto b
	}
	as = ar
	goto A
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bG)))
	aD = *(*float64)(unsafe.Add(a, uint32(S)))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	F = aD
	al = bI
	am = bH
	goto ag
h:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aq
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*float64)(unsafe.Add(a, uint32(V))) = F
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	ar = 0
	goto g
ah:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto ai
aj:
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	y = bS
	U = bR
	goto ak
al:
	m.StepsLeft = b - 1
	bU = Fn1440(m, y, U, 4, 16)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		ap = y
		aq = 0
		goto h
	}
	l = bU
	goto am
an:
	*(*float64)(unsafe.Add(a, uint32(l+8))) = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4765(m, l)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bY = m.G1
	if bY == ao {
		ap = l
		aq = ao
		goto h
	}
	goto aq
ar:
	ar = l
	goto g
B:
	m.StepsLeft = b
	return as
}
func Fn2608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, p, al, am, q, r, an, ao, ap, aq, ar, as int32
	var at, s, au, G, av, aw, t, k, ax, u, ay, az, aA, aB, aC, v int32
	var aD, aE, H, I, aF, aG, aH, aI, aJ, aK, aL, w, aM, aN, aO, l int32
	var x, aP, J, aQ, aR, h, aS, aT, K, aU, aV, L, N, aW, aX, aY int32
	var aZ, a0, a1, y, a2, a3, a4, O, P, a5, Q, a6, R, a7, a8, a9 int32
	var ba, bb, bc, z, bd, be, bf int32
	var bg, A, bh, d, e, bi, S, bj, T, U, c, B, n, V, W, X float64
	var f, Y, Z, C, aa, D, g, ab, o, i, ac, E, bk, F, ad float64
	var ae, j, af int64
	ag = m.G1
	if ag == 2 {
		goto i
	}
	q = l0
	r = l1
	A = float64(0)
j:
	an = m.G1
	if an == 2 {
		goto k
	}
	s = 0
l:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(s == G) != 0 {
		goto m
	}
	d = A
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	E = d
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
	Q = q
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = *(*float64)(unsafe.Add(a, uint32(p)+8))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = al
	r = am
	A = bg
	goto j
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = R
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = ad
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = b
	return 0
k:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	s = at
	goto l
m:
	m.StepsLeft = b - 1
	bh = Fn2868(m, r)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		ad = A
		R = 0
		goto c
	}
	d = bh
	goto n
o:
	e = base.F64_abs(d)
	ae = base.I64_reinterpret_f64(d)
	t = base.I32_wrap_i64(int64(uint64(ae)>>52)) & 2047
	if 1049 <= uint32(t) {
		goto t
	}
	if 1024 <= uint32(t) {
		goto u
	}
	if uint32(t) < 997 {
		i = e
		goto a
	}
	T = base.F64_mul(d, d)
	U = float64(1)
	c = base.F64_add(e, base.F64_div(T, base.F64_add(base.F64_sqrt(base.F64_add(T, U)), U)))
	B = float64(0)
	j = base.I64_reinterpret_f64(c)
	if j <= 4601133429810003967 {
		goto v
	}
	if uint64(j) <= 9218868437227405311 {
		goto d
	}
	o = c
b:
	i = o
a:
	if ae < 0 {
		goto w
	}
	ac = i
x:
	E = ac
	goto p
t:
	m.StepsLeft = b - 1
	bi = Fn5986(m, e)
	a = m.M
	b = m.StepsLeft
	i = base.F64_add(bi, float64(0.6931471805599453))
	goto a
u:
	S = float64(1)
	m.StepsLeft = b - 1
	bj = Fn5986(m, base.F64_add(base.F64_add(e, e), base.F64_div(S, base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), S))))))
	a = m.M
	b = m.StepsLeft
	i = bj
	goto a
e:
	o = ab
	goto b
f:
	C = base.F64_div(f, base.F64_add(f, float64(2)))
	aa = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	D = base.F64_mul(C, C)
	g = base.F64_mul(D, D)
	ab = base.F64_add(base.F64_mul(Y, float64(0.6931471803691238)), base.F64_add(f, base.F64_sub(base.F64_add(base.F64_mul(C, base.F64_add(aa, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(D, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), Z), aa)))
	goto e
d:
	n = base.F64_add(c, float64(1))
	af = base.I64_reinterpret_f64(n)
	k = base.I32_wrap_i64(int64(uint64(af)>>32)) + 614242
	if uint32(k) <= 1129316351 {
		goto y
	}
	W = B
z:
	X = base.F64_convert_i32_s(int32(uint32(k)>>20) - 1023)
	f = base.F64_add(base.F64_reinterpret_i64(af&4294967295|base.I64_extend_i32_u(k&1048575+1072079006)<<32), float64(-1))
	Y = X
	Z = base.F64_add(base.F64_mul(X, float64(1.9082149292705877e-10)), W)
	goto f
v:
	if 13830554455654793216 <= uint64(j) {
		goto A
	}
	if uint32(base.I32_wrap_i64(int64(uint64(j)>>31))) < 2034237440 {
		goto B
	}
	if 13822319959671308288 <= uint64(j) {
		goto d
	}
	f = c
	Y = B
	Z = B
	goto f
A:
	if base.F64_eq(c, float64(-1)) != 0 {
		ab = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	o = base.F64_div(base.F64_sub(c, c), float64(0))
	goto b
B:
	o = c
	goto b
y:
	if 1074790399 < uint32(k) {
		goto C
	}
	V = base.F64_sub(c, base.F64_add(n, float64(-1)))
D:
	W = base.F64_div(V, n)
	goto z
C:
	V = base.F64_add(base.F64_sub(c, n), float64(1))
	goto D
w:
	ac = base.F64_neg(i)
	goto x
q:
	u = 0
	ay = m.G1
	if ay == 2 {
		goto E
	}
	F = E
	H = u
	I = u
F:
	aF = m.G1
	if aF == 2 {
		goto G
	}
	w = u
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	l = H
	x = I
J:
	aP = m.G1
	J = 0
	if base.B2i32(aP == J)|base.B2i32(w == J) != 0 {
		goto K
	}
	h = l
L:
	aS = m.G1
	if aS == 0 {
		goto M
	}
N:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = 1
	a5 = m.G1
	if a5 == P {
		ad = E
		R = P
		goto c
	}
	Q = O
	goto r
E:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	bk = *(*float64)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	F = bk
	H = aE
	I = aD
	goto F
h:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = N
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*float64)(unsafe.Add(a, uint32(y))) = F
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	O = 0
	goto g
G:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto H
I:
	aN = *(*int32)(unsafe.Add(a, _consts[24]))
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	l = aO
	x = aN
	goto J
K:
	m.StepsLeft = b - 1
	aQ = Fn1440(m, l, x, 4, 16)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		L = l
		N = 0
		goto h
	}
	h = aQ
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(h+8))) = F
	goto N
O:
	m.StepsLeft = b - 1
	Fn4765(m, h)
	a = m.M
	b = m.StepsLeft
	K = 1
	aU = m.G1
	if aU == K {
		L = h
		N = K
		goto h
	}
	goto P
Q:
	O = h
	goto g
s:
	m.StepsLeft = b
	return Q
}
func Fn2615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, U, g, V, A, aS int32
	var aT, aU, aV, aW, aX, aY, h, aZ, W, X, B, i, a0, Y, a1, a2 int32
	var e, Z, C, a3, D, a4, E, a5, a6, a7, a8, a9, F, ba, bb, aa int32
	var ab, bc, bd, be, bf, bg, bh, bi, G, bj, bk, bl, q, H, bm, ac int32
	var bn, bo, j, bp, bq, ad, br, bs, ae, af, bt, bu, bv, bw, bx, by int32
	var I, bz, bA, bB, ag, ah, bC, k, bD, ai, l, aj, bE, ak, bF, J int32
	var bG, bH, bI, bJ, bK, K, bL, bM, bN, n, al, am, bO, bP, bQ, bR int32
	var bS, bT, bU, L, bV, bW, bX, r, N, bY, an, bZ, b0, c, b1, b2 int32
	var b3, ao, b4, b5, ap, aq, O, ar, b6, as, at, au, av, b7, b8, b9 int32
	var ca, cb, cc, P, cd, ce, cf, aw, cg, ax, Q, ch, ay, ci, cj, ck int32
	var cl, cm, az, cn, co, s, aA, cp, cq, cr, cs, ct, cu, cv, aB, cw int32
	var cx, t, u, cy, aC, cz, cA, aD, cB, cC, cD, cE, cF, cG, cH, aE int32
	var cI, cJ, cK, aF, cL, aG, cM, v, w, x, cN, cO, cP, cQ, cR, cS int32
	var o, cT, cU, cV int32
	var cW, R, cX, d, cY, aH, S, p, cZ, T, y float64
	var aI int64
	z = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	U = l0
	g = l1
	V = z
	A = z
	R = float64(0)
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	h = z
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	B = U
	i = V
m:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(h == Y) != 0 {
		goto n
	}
	d = R
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	D = B
	p = d
q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	k = g
s:
	bD = m.G1
	if bD != 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = ai
	aj = base.B2i32(ai+1073741824 < 0)
u:
	bE = m.G1
	if aj|bE == 0 {
		goto v
	}
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	ax = l
x:
	Q = ax
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	aG = k
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = aO
	g = aR
	V = aP
	A = aQ
	R = cW
	goto i
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = x
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	h = aY
	goto k
l:
	W = m.G0
	X = W - 16
	m.G0 = X
	B = W
	i = X
	goto m
n:
	m.StepsLeft = b - 1
	cX = Fn2868(m, g)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		v = B
		w = g
		y = R
		x = 0
		goto a
	}
	d = cX
	goto o
p:
	e = i + 12
	aI = base.I64_reinterpret_f64(d)
	Z = 2047
	C = base.I32_wrap_i64(int64(uint64(aI)>>52)) & Z
	if C != Z {
		goto C
	}
	aH = d
D:
	S = aH
b:
	D = e
	p = S
	goto q
C:
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = C - 1022
		aH = base.F64_reinterpret_i64(aI&-9218868437227405313 | 4602678819172646912)
		goto D
	}
	if base.F64_eq(d, float64(0)) == 0 {
		m.StepsLeft = b - 1
		cY = Fn5982(m, base.F64_mul(d, float64(1.8446744073709552e+19)), e)
		a = m.M
		b = m.StepsLeft
		a3 = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = a3 + -64
		S = cY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	S = d
	goto b
r:
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto E
	}
	T = p
	aa = E
	ab = E
F:
	bc = m.G1
	if bc == 2 {
		goto G
	}
	G = E
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	q = aa
	H = ab
J:
	bm = m.G1
	ac = 0
	if base.B2i32(bm == ac)|base.B2i32(G == ac) != 0 {
		goto K
	}
	j = q
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(G == 1) != 0 {
		goto O
	}
P:
	bs = m.G1
	if bs == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bC = m.G1
	if bC == ah {
		v = D
		w = g
		y = p
		x = ah
		goto a
	}
	k = ag
	goto s
E:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	cZ = *(*float64)(unsafe.Add(a, uint32(F)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	T = cZ
	aa = bb
	ab = ba
	goto F
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = af
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*float64)(unsafe.Add(a, uint32(I))) = T
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	ag = 0
	goto c
G:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	G = bi
	goto H
I:
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	q = bl
	H = bk
	goto J
K:
	m.StepsLeft = b - 1
	bn = Fn1440(m, q, H, 4, 16)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ae = q
		af = 0
		goto d
	}
	j = bn
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(j+8))) = T
	goto N
O:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	ad = 1
	br = m.G1
	if br == ad {
		ae = j
		af = ad
		goto d
	}
	goto P
Q:
	ag = j
	goto c
t:
	l = D
	aj = A
	goto u
v:
	ak = 1
	Q = l<<(uint(ak)%32) | ak
	goto y
w:
	J = 0
	bG = m.G1
	if bG == 2 {
		goto R
	}
	n = l
	al = J
	am = J
S:
	bO = m.G1
	if bO == 2 {
		goto T
	}
	L = J
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	r = al
	N = am
W:
	bY = m.G1
	an = 0
	if base.B2i32(bY == an)|base.B2i32(L == an) != 0 {
		goto X
	}
	c = r
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
aa:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = m.G1
	if cg == 1 {
		v = l
		w = k
		y = p
		x = 2
		goto a
	}
	ax = aw
	goto x
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = bL
	al = bN
	am = bM
	goto S
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = av
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aw = 0
	goto e
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	L = bU
	goto U
V:
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	r = bX
	N = bW
	goto W
X:
	m.StepsLeft = b - 1
	bZ = Fn1440(m, r, N, 10, 20)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		au = r
		av = 0
		goto f
	}
	c = bZ
	goto Y
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b2&-253953 | 57344
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	b4 = m.G1
	if b4 == ao {
		au = c
		av = ao
		goto f
	}
	goto ac
ad:
	ap = n >> 31
	aq = ap ^ n - ap
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&16384 != 0 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq
	as = O
	at = 1
af:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = at
	if n < 0 {
		goto ag
	}
ah:
	aw = c
	goto e
ae:
	ar = O&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = ar
	at = aq
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = as & -8193
	goto ah
z:
	ay = 0
	ci = m.G1
	if ci == 2 {
		goto ai
	}
	s = Q
	aA = ay
aj:
	cp = m.G1
	if cp == 2 {
		goto ak
	}
	aB = ay
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
	u = aA
an:
	cy = m.G1
	aC = 0
	if base.B2i32(cy == aC)|base.B2i32(aB == aC) != 0 {
		goto ao
	}
	aD = s
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cL = m.G1
	if cL == 1 {
		v = Q
		w = k
		y = p
		x = 3
		goto a
	}
	aG = aF
	goto A
ai:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	co = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = cn
	aA = co
	goto aj
ar:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = u
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aF = 0
	goto g
ak:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aB = cv
	goto al
am:
	cx = m.G0
	t = cx - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	u = t
	goto an
ao:
	m.StepsLeft = b - 1
	cz = Fn171(m, 2, u)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ar
	}
	aD = cz
	goto ap
aq:
	m.G0 = u + 16
	aF = aD
	goto g
B:
	m.G0 = i + 16
	m.StepsLeft = b
	return aG
}
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, n, o, C int32
	var X, Y, D, aI, aJ, aK, aL, aM, aN, aO, p, aP, aQ, d, q, f int32
	var r, aR, Z, aS, aT, aU, aV, s, h, t, aW, aa, aX, aY, aZ, a0 int32
	var a1, i, a2, a3, a4, a5, a6, u, E, v, F, G, a7, a8, a9, ba int32
	var bb, bc, bd, H, be, ab, bf, bg, I, bh, bi, J, bj, bk, ac, bl int32
	var ad, bm, ae, af, ag, bn, bo, bp, bq, br, bs, j, bt, bu, bv, ah int32
	var ai, bw, w, bx, by, aj, ak, bz, K, bA, bB, bC, bD, bE, x, bF int32
	var bG, bH, bI, L, c, al, am, bJ, bK, bL, bM, bN, bO, bP, N, bQ int32
	var bR, an, y, k, bS, bT, ao, bU, O, z, A, bV, ap, bW, bX, P int32
	var bY, Q, aq, bZ, b0, ar, R, as, b1, b2, b3, S, b4, at, b5, b6 int32
	var au, av, aw, b7, b8, b9, ca, cb, cc, B, cd, ce, cf, cg, ch, ci int32
	var T, U, V, W, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	l = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = l0
	o = l1
	C = l2
	X = l
	Y = l
	D = l
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	p = l
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	q = C
	f = X
	r = Y
k:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(p == Z) != 0 {
		goto l
	}
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	s = q
	h = r
	t = D
o:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	w = s
q:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto r
	}
	aj = base.B2i32(w != 10)
s:
	if aj != 0 {
		goto t
	}
	ak = 1
u:
	if ak != 0 {
		goto v
	}
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = aC
	o = aH
	C = aD
	X = aE
	Y = aF
	D = aG
	goto g
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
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
	p = aO
	goto i
j:
	aQ = m.G0
	d = aQ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	q = d + 8
	f = d
	r = d + 12
	goto k
l:
	m.StepsLeft = b - 1
	Fn2639(m, q, r)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		T = q
		U = r
		V = D
		W = 0
		goto a
	}
	goto m
n:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = aV
	h = aU
	t = f + 4
	goto o
p:
	aa = 0
	aX = m.G1
	if aX == 2 {
		goto y
	}
	u = 1634
	E = s
	v = h
	F = t
	G = aa
z:
	a7 = m.G1
	if a7 == 2 {
		goto A
	}
	H = aa
B:
	be = m.G1
	ab = 0
	if base.B2i32(be == ab)|base.B2i32(H == ab) != 0 {
		goto C
	}
	I = v
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	J = G
F:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(H == 1) != 0 {
		goto G
	}
	ad = u
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bw = m.G1
	if bw == ai {
		T = s
		U = h
		V = t
		W = ai
		goto a
	}
	w = ah
	goto q
y:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = a2
	E = a6
	v = a3
	F = a4
	G = a5
	goto z
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ag
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	ah = 0
	goto c
A:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = bd
	goto B
C:
	m.StepsLeft = b - 1
	bf = Fn1459(m, v)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ae = v
		af = G
		ag = 0
		goto d
	}
	I = bf
	goto D
E:
	m.StepsLeft = b - 1
	bi = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	J = bi
	goto F
G:
	m.StepsLeft = b - 1
	bk = Fn4446(m, u, E, I, F, 0, J)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bl = m.G1
	if bl == ac {
		ae = I
		af = J
		ag = ac
		goto d
	}
	ad = bk
	goto H
I:
	ah = ad
	goto c
r:
	aj = h
	goto s
t:
	ak = bx
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto J
	}
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	goto w
J:
	K = 0
	bA = m.G1
	if bA == 2 {
		goto M
	}
	L = n
	c = o
	al = K
	am = K
N:
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	N = K
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
	y = al
	k = am
R:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	A = y
T:
	bV = m.G1
	ap = 0
	if base.B2i32(bV == ap)|base.B2i32(N == ap) != 0 {
		goto U
	}
	P = c
V:
	bY = m.G1
	if bY == 0 {
		R = P
		as = A
		goto W
	}
	Q = P
	aq = A
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	ar = Q
Z:
	R = ar
	as = aq
W:
	b1 = m.G1
	if b1 == 0 {
		goto aa
	}
	S = as
ab:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(N == 1) != 0 {
		goto ac
	}
ad:
	b6 = m.G1
	if b6 == 0 {
		goto ae
	}
af:
	cg = m.G1
	if cg == 1 {
		T = w
		U = h
		V = t
		W = 2
		goto a
	}
	goto K
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	L = bF
	c = bI
	al = bG
	am = bH
	goto N
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aw
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	goto af
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	N = bP
	goto P
Q:
	bR = m.G0
	an = bR - 16
	m.G0 = an
	y = base.B2i32(c&255 == 14)
	k = an
	goto R
S:
	if y != 0 {
		z = y
		goto b
	}
	bT = base.B2i32(c == 0)
	if c == 0 {
		z = bT
		goto b
	}
	ao = c & 3
	if ao != 0 {
		z = ao
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bU&31 - 4
	switch O {
	case 0, 16:
		z = O
	default:
		Q = c
		aq = O
		goto X
	}
b:
	A = z
	goto T
U:
	m.StepsLeft = b - 1
	bW = Fn2823(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		au = c
		av = A
		aw = 0
		goto e
	}
	P = bW
	goto V
Y:
	m.StepsLeft = b - 1
	b0 = Fn2806(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = b0
	goto Z
aa:
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	b3 = Fn2806(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	S = b2
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16922201, k)
	a = m.M
	b = m.StepsLeft
	at = 1
	b5 = m.G1
	if b5 == at {
		au = R
		av = S
		aw = at
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = f + 16
	m.StepsLeft = b
	return w
}
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, d, L, N, O, P, Q, R, l, c, t int32
	var u, v, w, S, T, U, V, W, X, Y, n, Z, aa, h, x, y int32
	var ab, ac, o, p, i, f, j, q, r, ad, z, ae, af, A, ag, ah int32
	var ai, k, s, aj, ak, B, al, C, am, D, E, F, an, ao, ap, aq int32
	var ar, as, e, at, au, av int32
	g = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	l = l0
	c = l1
	t = l2
	u = g
	v = g
	w = g
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = g
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = c
	f = t
	j = u
	q = v
	r = w
h:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(n == z) != 0 {
		goto i
	}
	A = i
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	k = A
	s = j
l:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	C = k
n:
	am = m.G1
	if am == 0 {
		goto o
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
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
	c = R
	t = N
	u = O
	v = P
	w = Q
	goto d
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 24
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
	h = aa - 16
	m.G0 = h
	if c == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&8192 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = ab
	p = ac
b:
	i = p
	f = h
	j = o
	q = h + 12
	r = h + 8
	goto h
p:
	x = 0
	o = x
	p = x
	goto b
q:
	o = c + 8
	p = int32(uint32(y)>>15) & 127
	goto b
i:
	m.StepsLeft = b - 1
	ae = Fn2773(m, i, j, q, r)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = i
		E = j
		F = 0
		goto a
	}
	A = ae
	goto j
k:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = ai
	s = ah
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn2678(m, l, k, s, 0)
	a = m.M
	b = m.StepsLeft
	B = 1
	al = m.G1
	if al == B {
		D = k
		E = s
		F = B
		goto a
	}
	C = ak
	goto n
o:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, R, S, T, U, h, V, W, X, Y, Z, i, v, q, w int32
	var x, aa, ab, ac, ad, ae, af, ag, e, ah, B, C, ai, aj, ak, al int32
	var am, D, an, ao, r, E, ap, aq, ar, as, at, au, av, F, aw, ax int32
	var y, ay, G, az, aA, H, aB, aC, aD, aE, aF, aG, aH, I, aI, aJ int32
	var aK, J, aL, c, aM, aN, z, K, f, d, L, aO, aP, s, aQ, aR int32
	var N, aS, g, aT, A, aU, aV, aW, aX, t, aY, aZ, a0, O, a1, P int32
	var a2, j, k, l, n, o, a3, a4, a5, a6, a7, a8, p, a9, ba, bb int32
	u = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	i = l0
	v = l1
	q = l2
	w = u
	x = u
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = u
f:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(e == B) != 0 {
		goto g
	}
	c = x
h:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto i
	}
	z = base.B2i32(i <= 0)
j:
	if z != 0 {
		goto k
	}
	K = 1
l:
	if K != 0 {
		goto m
	}
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = V
	v = Z
	q = W
	w = X
	x = Y
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = o
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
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
	e = ag
	goto f
g:
	C = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	r = i
	E = C
q:
	ap = m.G1
	if ap == 2 {
		goto r
	}
	F = C
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	y = E
u:
	ay = m.G1
	G = 0
	if base.B2i32(ay == G)|base.B2i32(F == G) != 0 {
		goto v
	}
	H = r
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G1
	if aL == 1 {
		j = i
		k = v
		l = w
		n = x
		o = 0
		goto a
	}
	c = J
	goto h
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = an
	E = ao
	goto q
y:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = y
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	J = 0
	goto b
r:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = av
	goto s
t:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	y = ax
	goto u
v:
	m.StepsLeft = b - 1
	az = Fn169(m, y, r)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto y
	}
	H = az
	goto w
x:
	J = H
	goto b
i:
	z = w
	goto j
k:
	K = aM
	goto l
m:
	f = i
	d = v
	L = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if aO == 0 {
		goto A
	}
	s = L
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	g = s
D:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	t = g
H:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	O = t
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
L:
	goto n
A:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aP
	goto B
C:
	m.StepsLeft = b - 1
	aR = Fn2839(m, q, s)
	a = m.M
	b = m.StepsLeft
	N = 1
	aS = m.G1
	if aS == N {
		j = f
		k = d
		l = s
		n = c
		o = N
		goto a
	}
	g = aR
	goto D
E:
	A = 1
	m.StepsLeft = b - 1
	Fn4999(m, q, g, A, 0, A)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == A {
		j = f
		k = d
		l = g
		n = c
		o = 2
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	aW = Fn4347(m, g)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		j = f
		k = d
		l = g
		n = c
		o = 3
		goto a
	}
	t = aW
	goto H
I:
	m.StepsLeft = b - 1
	aZ = Fn183(m, c, t)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = f
		k = d
		l = t
		n = c
		o = 4
		goto a
	}
	O = aZ
	goto J
K:
	P = f - 1
	if P != 0 {
		f = P
		d = d + 4
		L = O
		goto z
	}
	goto L
o:
	m.StepsLeft = b
	return c
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, e, G, H, I, J, K, r, s, n, c, f int32
	var L, N, O, P, Q, R, S, h, T, U, t, d, i, V, W, j int32
	var X, u, Y, Z, v, aa, w, k, ab, ac, x, ad, ae, y, af, z int32
	var l, ag, ah, ai, A, aj, o, p, q, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	B = m.G1
	if B == 2 {
		goto b
	}
	r = l0
	s = l1
	n = l2
	c = l3
	f = l4
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	h = 0
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	d = r
	i = s
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	j = i
i:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(h == u) != 0 {
		goto j
	}
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	v = j
m:
	aa = m.G1
	if aa != 0 {
		goto n
	}
	w = 0
o:
	k = w
p:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto q
	}
	x = base.B2i32(c&1 == 0)
r:
	if ab|x != 0 {
		goto s
	}
	l = c >> 1
t:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	A = l
v:
	aj = m.G1
	if aj == 0 {
		goto w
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
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = G
	s = H
	n = I
	c = J
	f = K
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	h = S
	goto e
f:
	U = m.G0
	t = U - 16
	m.G0 = t
	d = t
	i = 1
	goto g
h:
	switch f {
	case 0:
		v = i
		goto m
	default:
	case 6:
		k = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16816850
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	j = W
	goto i
j:
	m.StepsLeft = b - 1
	Fn1016(m, j, 17119344, d)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		o = j
		p = c
		q = 0
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = v
	goto o
q:
	x = f
	goto r
s:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	z = c
y:
	l = z
	goto t
x:
	m.StepsLeft = b - 1
	ae = Fn2657(m, c)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		o = k
		p = c
		q = y
		goto a
	}
	z = ae
	goto y
u:
	m.StepsLeft = b - 1
	ah = Fn2852(m, n, l, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		o = k
		p = l
		q = 2
		goto a
	}
	A = ah
	goto v
w:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, j, f, u, K int32
	var L, ak, al, am, an, ao, ap, aq, l, ar, as, N, c, n, at, au int32
	var o, p, av, O, v, aw, ax, ay, az, aA, g, aB, aC, aD, aE, aF int32
	var aG, e, q, w, r, P, Q, aH, aI, aJ, aK, aL, aM, aN, R, aO int32
	var aP, S, s, b, aQ, T, U, aR, V, x, y, z, aS, W, aT, aU int32
	var A, aV, aW, aX, B, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7 int32
	var X, a8, Y, C, D, a9, ba, Z, bb, E, bc, bd, F, be, bf, bg int32
	var G, H, I, J, bh, bi, bj, bk, bl, bm, k, bn, bo, bp int32
	t = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	j = l0
	f = l1
	u = l2
	K = t
	L = t
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	l = t
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	c = K
	n = L
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	o = f
	p = n
k:
	av = m.G1
	O = 0
	if base.B2i32(av == O)|base.B2i32(l == O) != 0 {
		goto l
	}
	Y = o
m:
	C = Y
	D = p
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	E = C
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	F = j
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	m.StepsLeft = d
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = af
	f = aj
	u = ag
	K = ah
	L = ai
	goto e
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = J
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = d
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto g
h:
	as = m.G0
	N = as - 32
	m.G0 = N
	c = N
	n = base.B2i32(uint32(f-127) < 4294967201)
	goto i
j:
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = f & 255
		o = c + 27
		p = c + 16
		goto k
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = f
	D = n
	goto n
l:
	v = 0
	aw = m.G1
	if aw == 2 {
		goto v
	}
	e = o
	q = 5
	w = 16780553
	r = p
	P = v
	Q = v
w:
	aH = m.G1
	if aH == 2 {
		goto x
	}
	R = v
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	s = P
	b = Q
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	y = q
	z = s
C:
	aS = m.G1
	W = 0
	if base.B2i32(aS == W)|base.B2i32(R == W) != 0 {
		goto D
	}
	A = z
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
G:
	B = A
b:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		G = j
		H = o
		I = p
		J = 0
		goto a
	}
	Y = X
	goto m
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e = aB
	q = aC
	w = aD
	r = aE
	P = aG
	Q = aF
	goto w
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	X = 0
	goto c
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto y
z:
	aP = m.G0
	S = aP - 32
	m.G0 = S
	s = base.B2i32(e == 0)
	b = S
	goto A
B:
	if s == 0 {
		goto J
	}
	U = s
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	aR = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2337
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if e != 0 {
		goto L
	}
	x = V
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = b + 4
	z = U
	goto C
J:
	T = -1
	if q <= 0 {
		B = T
		goto b
	}
	U = T
	goto K
L:
	x = q - 1
	goto M
D:
	m.StepsLeft = d - 1
	aT = Fn3926(m, y, w, r)
	a = m.M
	d = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	A = aT
	goto E
F:
	if e == 0 {
		B = A
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aX)
	goto G
H:
	m.G0 = b + 32
	X = B
	goto c
o:
	m.StepsLeft = d - 1
	ba = Fn4119(m, u)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		G = j
		H = C
		I = D
		J = Z
		goto a
	}
	E = ba
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bd
	goto r
s:
	m.StepsLeft = d - 1
	Fn1016(m, F, 16911447, c)
	a = m.M
	d = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = F
		H = E
		I = D
		J = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj, l, c, x int32
	var E, F, G, ak, al, am, an, ao, ap, aq, H, ar, as, n, I, at int32
	var au, J, K, av, aw, y, o, z, d, A, ax, L, p, ay, az, aA int32
	var aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, j, h, q, r, s, t int32
	var N, aK, aL, aM, aN, aO, aP, aQ, B, aR, aS, u, O, aT, aU, aV int32
	var P, aW, v, Q, R, aX, S, T, aY, aZ, C, a0, w, a1, a2, U int32
	var a3, V, a4, W, X, a5, a6, a7, a8, a9, ba, f, bb, bc, bd, D int32
	var be, Y, bf, bg, bh, bi, bj, bk, bl, i, bm, bn, bo int32
	k = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	l = l0
	c = l1
	x = l2
	E = k
	F = k
	G = k
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	H = k
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	y = l
	o = c
	z = E
	d = F
	A = G
i:
	ax = m.G1
	L = 0
	if base.B2i32(ax == L)|base.B2i32(H == L) != 0 {
		goto j
	}
	Y = o
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	l = ae
	c = af
	x = ag
	E = aj
	F = ah
	G = ai
	goto e
m:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	H = aq
	goto g
h:
	as = m.G0
	n = as - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&8192 != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	J = at
	K = au
o:
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = *(*int32)(unsafe.Add(a, uint32(l+16)))
	y = aw
	o = K
	z = J
	d = n
	A = av
	goto i
n:
	J = c + 8
	K = int32(uint32(I)>>15) & 127
	goto o
j:
	p = 0
	ay = m.G1
	if ay == 2 {
		goto p
	}
	j = A
	h = y
	q = o
	r = z
	s = x
	t = p
	N = p
q:
	aK = m.G1
	if aK == 2 {
		goto r
	}
	B = p
s:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto t
	}
	u = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if O != 3 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	u = aV
	goto u
a:
	be = m.G1
	if be == 1 {
		goto m
	}
	Y = D
	goto k
p:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	j = aD
	h = aE
	q = aF
	r = aG
	s = aH
	t = aI
	N = aJ
	goto q
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	D = 0
	goto a
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = aQ
	goto s
t:
	v = N
	Q = p
w:
	if Q != 0 {
		goto x
	}
	R = 1
y:
	if R != 0 {
		goto z
	}
	w = j
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(B == 1) != 0 {
		goto B
	}
	V = w
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	v = P
	Q = base.B2i32(aW&1 == 0)
	goto w
E:
	P = 10
	goto c
v:
	if O == 2 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	P = aT
	goto c
x:
	R = aR
	goto y
z:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(B == S) != 0 {
		goto F
	}
	C = j
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	w = C
	goto A
F:
	T = 0
	m.StepsLeft = b - 1
	aY = Fn5117(m, j, h, v, q, r, s, t, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		W = j
		X = T
		goto b
	}
	C = aY
	goto G
H:
	D = C
	goto a
B:
	m.StepsLeft = b - 1
	a2 = Fn5118(m, w, h, v, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	a3 = m.G1
	if a3 == U {
		W = w
		X = U
		goto b
	}
	V = a2
	goto C
D:
	D = V
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	m.G0 = d + 16
	m.StepsLeft = b
	return Y
}
func Fn2985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK, e, l, ab, n, aL int32
	var aM, aN, aO, aP, aQ, aR, o, aS, aT, ac, f, aU, ad, ae, aV, aW int32
	var aX, aY, aZ, af, a0, a1, c, ag, a2, a3, a4, a5, a6, a7, a8, i int32
	var a9, ba, F, bb, ah, G, bc, ai, aj, bd, be, p, bf, ak, bg, bh int32
	var al, bi, q, bj, bk, r, bl, bm, bn, s, bo, bp, bq, t, br, u int32
	var v, w, bs, bt, bu, bv, bw, bx, am, by, bz, bA, an, bB, H, bC int32
	var x, bD, bE, ao, bF, y, bG, bH, ap, bI, bJ, I, J, bK, z, bL int32
	var bM, bN, bO, bP, g, bQ, bR, bS, bT, bU, bV, K, A, L, j, N int32
	var aq, bW, bX, bY, bZ, b0, b1, b2, O, b3, b4, d, P, B, Q, C int32
	var b5, ar, R, b6, as, at, b7, b8, S, b9, ca, T, U, cb, cc, au int32
	var cd, av, ce, aw, ax, ay, az, cf, cg, ch, ci, cj, ck, h, cl, cm int32
	var cn, aA, co, V, cp, W, cq, aB, cr, cs, X, Y, Z, aa, ct, cu int32
	var cv, cw, cx, cy, D, cz, cA, cB int32
	E = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	e = l0
	l = l1
	ab = E
	n = E
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	o = E
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	f = ab
l:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(o == ad) != 0 {
		goto m
	}
	H = l
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	x = H
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	y = x
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	I = e
	J = n
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	V = y
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aH
	l = aK
	ab = aI
	n = aJ
	goto h
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aa
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	o = aR
	goto j
k:
	aT = m.G0
	ac = aT - 16
	m.G0 = ac
	f = ac
	goto l
m:
	ae = 0
	aV = m.G1
	if aV == 2 {
		goto x
	}
	c = l
	ag = ae
y:
	a2 = m.G1
	if a2 == 2 {
		goto z
	}
	i = ae
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	F = ag
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	G = F
E:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(i == ai) != 0 {
		goto F
	}
	p = G
G:
	bf = m.G1
	if p != 0 {
		goto H
	}
	ak = 1
I:
	if ak == 0 {
		t = c
		goto c
	}
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	q = c
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	r = p
M:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
	s = q
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	t = s
c:
	br = m.G1
	if br == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		X = e
		Y = l
		Z = n
		aa = 0
		goto b
	}
	H = an
	goto n
x:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c = a0
	ag = a1
	goto y
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = w
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	an = 0
	goto d
z:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto A
B:
	m.StepsLeft = b - 1
	ba = Fn1042(m, c, 17120188)
	a = m.M
	b = m.StepsLeft
	F = ba
	goto C
D:
	if F != 0 {
		t = c
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn1042(m, c, 17120260)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		t = c
		goto c
	}
	G = ah
	goto E
F:
	aj = 1
	m.StepsLeft = b - 1
	bd = Fn5007(m, c, 3457, aj)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == aj {
		u = c
		v = G
		w = 0
		goto a
	}
	p = bd
	goto G
H:
	ak = bf
	goto I
J:
	m.StepsLeft = b - 1
	bh = Fn3987(m, 16857097, 27)
	a = m.M
	b = m.StepsLeft
	al = 1
	bi = m.G1
	if bi == al {
		u = c
		v = p
		w = al
		goto a
	}
	q = bh
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	r = bk
	goto M
N:
	m.StepsLeft = b - 1
	bm = Fn1020(m, r, q)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = q
		v = r
		w = 2
		goto a
	}
	s = bm
	goto O
P:
	m.StepsLeft = b - 1
	Fn1138(m, s)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		u = s
		v = r
		w = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	an = t
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	x = f + 8
	goto p
q:
	m.StepsLeft = b - 1
	bE = Fn172(m, 0, 2, x)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bF = m.G1
	if bF == ao {
		X = e
		Y = x
		Z = n
		aa = ao
		goto b
	}
	y = bE
	goto r
s:
	bH = *(*int32)(unsafe.Add(a, _consts[47]))
	ap = 16
	bI = *(*int32)(unsafe.Add(a, uint32(e+ap)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+ap))))
	I = bJ
	J = bH
	goto t
u:
	z = 0
	bL = m.G1
	if bL == 2 {
		goto T
	}
	K = J
	A = 3089
	L = z
	j = 1915
	N = y
	aq = z
U:
	bW = m.G1
	if bW == 2 {
		goto V
	}
	O = z
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	B = K
	Q = L
	C = aq
Y:
	b5 = m.G1
	if B != 0 {
		goto Z
	}
	ar = 1
aa:
	R = 0
	b6 = m.G1
	if base.B2i32(b6 == R)|base.B2i32(O == R) != 0 {
		goto ab
	}
	as = R
ac:
	if as != 0 {
		goto ad
	}
	S = Q
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	T = B
	U = A
ag:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(O == 1) != 0 {
		goto ah
	}
	av = j
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G1
	if co == 1 {
		X = I
		Y = y
		Z = J
		aa = 2
		goto b
	}
	V = aA
	goto v
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 24
	bP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = bQ
	A = bR
	L = bS
	j = bT
	N = bU
	aq = bV
	goto U
f:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = az
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	aA = 0
	goto e
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	O = b2
	goto W
X:
	b4 = m.G0
	d = b4 - 32
	m.G0 = d
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	B = base.B2i32(j == P)
	Q = P
	C = d
	goto Y
Z:
	ar = b5
	goto aa
ab:
	as = ar
	goto ac
ad:
	at = 0
	m.StepsLeft = b - 1
	b7 = Fn2940(m, j, N, at, -1)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aw = B
		ax = A
		ay = Q
		az = at
		goto f
	}
	S = b7
	goto ae
af:
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	T = C + 12
	U = ca
	goto ag
ah:
	m.StepsLeft = b - 1
	cc = Fn5061(m, 2859, T, S, U)
	a = m.M
	b = m.StepsLeft
	au = 1
	cd = m.G1
	if cd == au {
		aw = T
		ax = U
		ay = S
		az = au
		goto f
	}
	av = cc
	goto ai
aj:
	m.G0 = C + 32
	aA = av
	goto e
w:
	W = 16
	cq = *(*int32)(unsafe.Add(a, uint32(V+W)))
	aB = cq + W
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cs = I&2 | cr&253
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cs)
	m.G0 = f + W
	m.StepsLeft = b
	return V
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4903(m, b, t, 3)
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
	Z = Fn5068(m, g, c, 2)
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
func Fn3032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, av, aw, ax, ay, az, n, aA, aB, aC, aD, o, g, E, F, aE int32
	var aF, aG, aH, aI, aJ, aK, d, aL, ad, aM, aN, c, aO, aP, G, e int32
	var aQ, ae, H, aR, aS, af, aT, p, aU, aV, aW, aX, aY, aZ, I, a0 int32
	var a1, a2, q, J, K, a3, a4, a5, a6, a7, a8, a9, L, ba, ag, bb int32
	var bc, N, bd, ah, be, bf, ai, aj, bg, bh, bi, bj, bk, bl, O, bm int32
	var bn, bo, bp, bq, h, br, r, bs, bt, bu, bv, bw, s, bx, by, bz int32
	var bA, P, ak, Q, R, bB, bC, bD, bE, bF, bG, bH, t, bI, bJ, u int32
	var v, f, bK, al, bL, bM, w, bN, am, bO, x, y, bP, bQ, an, bR int32
	var z, bS, bT, bU, ao, bV, S, T, U, V, bW, bX, bY, bZ, b0, b1 int32
	var A, b2, b3, b4, ap, b5, W, b6, aq, b7, b8, b9, ca, cb, cc, X int32
	var cd, ce, cf, B, Y, Z, cg, ch, ci, cj, ck, cl, cm, aa, cn, ar int32
	var co, cp, ab, cq, as, cr, cs, at, au, ct, cu, cv, cw, cx, cy, ac int32
	var cz, cA, cB, cC, cD, cE, i, j, k, l, cF, cG, cH, cI, cJ, cK int32
	var C, cL, cM, cN int32
	D = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	o = l0
	g = l1
	E = D
	F = D
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	d = D
j:
	aL = m.G1
	ad = 0
	if base.B2i32(aL == ad)|base.B2i32(d == ad) != 0 {
		goto k
	}
	c = E
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	G = g
	e = F
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	H = G
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	p = H
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	h = p
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	W = e
x:
	b6 = m.G1
	if W != 0 {
		goto y
	}
	aq = 1
z:
	if aq == 0 {
		goto c
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
c:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aA
	g = aD
	E = aB
	F = aC
	goto h
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	m.StepsLeft = b
	return 0
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto j
k:
	m.StepsLeft = b - 1
	aM = Fn4359(m, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = g
		j = E
		k = F
		l = 0
		goto a
	}
	c = aM
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	G = aP
	e = base.B2i32(c == 0)
	goto n
o:
	if e != 0 {
		h = G
		goto v
	}
	ae = base.B2i32(c&14 == 0) & base.B2i32(170 < uint32(c))
	if ae != 0 {
		goto c
	}
	H = ae
	goto p
q:
	m.StepsLeft = b - 1
	aS = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	aT = m.G1
	if aT == af {
		i = H
		j = c
		k = e
		l = af
		goto a
	}
	p = aS
	goto r
s:
	aV = m.G1
	if aV == 2 {
		goto E
	}
	q = 16804658
	J = o
	K = p
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	L = 0
H:
	ba = m.G1
	ag = 0
	if base.B2i32(ba == ag)|base.B2i32(L == ag) != 0 {
		goto I
	}
	N = q
J:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(L == 1) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	bp = m.G1
	if bp == 1 {
		i = p
		j = c
		k = e
		l = 2
		goto a
	}
	goto t
E:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = a0
	J = a1
	K = a2
	goto F
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aj
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ai
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	goto N
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	L = a9
	goto H
I:
	m.StepsLeft = b - 1
	bb = Fn3989(m, q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ai = q
		aj = 0
		goto d
	}
	N = bb
	goto J
K:
	m.StepsLeft = b - 1
	Fn1137(m, N, J, K)
	a = m.M
	b = m.StepsLeft
	ah = 1
	be = m.G1
	if be == ah {
		ai = N
		aj = ah
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	r = 0
	bs = m.G1
	if bs == 2 {
		goto O
	}
	P = h
	ak = r
	Q = r
	R = r
P:
	bB = m.G1
	if bB == 2 {
		goto Q
	}
	t = r
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	v = P
	f = ak
T:
	bK = m.G1
	al = 0
	if base.B2i32(bK == al)|base.B2i32(t == al) != 0 {
		goto U
	}
	w = Q
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	x = v
	y = R
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(t == 1) != 0 {
		goto Y
	}
	z = x
Z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(t == 2) != 0 {
		goto aa
	}
	ao = z
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		i = h
		j = c
		k = e
		l = 3
		goto a
	}
	W = ap
	goto x
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	by = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	P = bx
	ak = by
	Q = bA
	R = bz
	goto P
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = V
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	ap = 0
	goto e
Q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	t = bH
	goto R
S:
	bJ = m.G0
	u = bJ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = P
	v = u + 12
	f = u
	goto T
U:
	m.StepsLeft = b - 1
	bL = Fn4055(m, v)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		S = v
		T = Q
		U = R
		V = 0
		goto b
	}
	w = bL
	goto V
W:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(am+8)))
	x = am
	y = bO
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn606(m, x)
	a = m.M
	b = m.StepsLeft
	an = 1
	bR = m.G1
	if bR == an {
		S = x
		T = w
		U = y
		V = an
		goto b
	}
	z = bQ
	goto Z
aa:
	m.StepsLeft = b - 1
	bT = Fn4340(m, w, y, z, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		S = z
		T = w
		U = y
		V = 2
		goto b
	}
	ao = bT
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	ap = base.B2i32(ao == 0)
	goto e
y:
	aq = b6
	goto z
A:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	B = 16804658
	Y = o
	Z = h
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aa = 0
ag:
	cn = m.G1
	ar = 0
	if base.B2i32(cn == ar)|base.B2i32(aa == ar) != 0 {
		goto ah
	}
	ab = B
ai:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(aa == 1) != 0 {
		goto aj
	}
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
am:
	cC = m.G1
	if cC == 1 {
		i = h
		j = c
		k = W
		l = 4
		goto a
	}
	goto B
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+8))
	B = cd
	Y = ce
	Z = cf
	goto ae
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = au
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = at
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	goto am
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aa = cm
	goto ag
ah:
	m.StepsLeft = b - 1
	co = Fn3989(m, B)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		at = B
		au = 0
		goto f
	}
	ab = co
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1137(m, ab, Y, Z)
	a = m.M
	b = m.StepsLeft
	as = 1
	cr = m.G1
	if cr == as {
		at = ab
		au = as
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return c
}
func Fn3036(m *base.Module, l0 int32) {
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
	Fn1468(m, c)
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
	Fn1468(m, i)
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
	Fn1468(m, j)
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
	Fn1468(m, k)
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
	Fn1468(m, q)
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
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, y, z, A, B, C, e, D, E, F, G, b, f, l, t, H int32
	var I, J, K, L, N, O, g, P, Q, u, d, R, v, S, T, n int32
	var U, h, V, W, X, i, Y, w, Z, aa, x, ab, j, ac, ad, o int32
	var ae, af, ag, p, q, r, ah, ai, aj, ak, al, am, k, an, ao, ap int32
	s = 0
	y = m.G1
	if y == 2 {
		goto d
	}
	b = l0
	f = l1
	l = l2
	t = s
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	g = s
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	d = t
i:
	R = m.G1
	v = 0
	if base.B2i32(R == v)|base.B2i32(g == v) != 0 {
		goto j
	}
	n = f
k:
	U = m.G1
	if U != 0 {
		goto l
	}
	h = base.B2i32(n == 0)
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	i = b
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
	x = i
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	j = x
b:
	ac = m.G1
	if ac == 0 {
		goto u
	}
	o = j
v:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ag = m.G1
	if ag == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = D
	f = G
	l = E
	t = F
	goto e
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	m.StepsLeft = c
	return 0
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
	d = u
	goto i
j:
	m.StepsLeft = c - 1
	S = Fn3047(m, l, b, f)
	a = m.M
	c = m.StepsLeft
	T = m.G1
	if T == 1 {
		p = b
		q = f
		r = 0
		goto a
	}
	n = S
	goto k
l:
	h = n
	goto m
n:
	if h != 0 {
		x = b
		goto s
	}
	if b&255 == 14 {
		j = b
		goto b
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 == 20 {
		j = b
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	i = X
	goto o
p:
	m.StepsLeft = c - 1
	Fn1016(m, i, 16816735, 0)
	a = m.M
	c = m.StepsLeft
	w = 1
	Z = m.G1
	if Z == w {
		p = i
		q = h
		r = w
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = d + 16
	m.StepsLeft = c
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	o = ad
	goto v
w:
	m.StepsLeft = c - 1
	Fn1016(m, o, 16923651, d)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		p = o
		q = h
		r = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, a7, a8, a9, ba, bb, R, bc, bd, be, S, f, at, bf, bg, bh int32
	var bi, bj, bk, bl, c, bm, bn, i, u, v, bo, au, w, bp, bq, br int32
	var bs, bt, T, bu, bv, bw, j, av, aw, bx, by, bz, bA, bB, bC, bD int32
	var k, bE, bF, ax, ay, d, az, l, bG, bH, bI, aA, bJ, bK, U, bL int32
	var x, bM, n, bN, bO, aB, bP, y, bQ, aC, bR, z, bS, bT, bU, V int32
	var bV, W, bW, bX, bY, A, B, C, bZ, b0, b1, b2, b3, b4, X, b5 int32
	var b6, b7, aD, b8, D, b9, aE, ca, cb, cc, cd, ce, Y, cf, cg, ch int32
	var Z, o, aa, ci, cj, ck, cl, cm, cn, co, ab, cp, cq, E, cr, aF int32
	var aG, cs, ct, F, cu, cv, ac, cw, cx, aH, cy, aI, cz, aJ, aK, aL int32
	var cA, cB, cC, cD, cE, cF, ad, cG, cH, cI, aM, aN, cJ, ae, cK, aO int32
	var cL, cM, aP, cN, G, cO, H, cP, cQ, cR, cS, cT, af, cU, cV, cW int32
	var p, aQ, aR, cX, cY, cZ, c0, c1, c2, c3, q, c4, c5, aS, aT, e int32
	var aU, r, c6, c7, c8, aV, c9, da, ag, db, I, dc, s, dd, de, aW int32
	var df, J, dg, aX, dh, K, di, dj, dk, ah, dl, ai, dm, dn, do, L int32
	var N, O, dp, dq, dr, ds, dt, du, aj, dv, dw, dx, aY, dy, P, dz int32
	var aZ, dA, dB, dC, dD, dE, ak, dF, dG, dH, al, t, am, dI, dJ, dK int32
	var dL, dM, dN, dO, an, dP, dQ, Q, dR, a0, a1, dS, dT, ao, dU, dV int32
	var ap, dW, dX, a2, dY, dZ, a3, a4, a5, d0, d1, d2, d3, d4, d5, aq int32
	var d6, d7, d8, d9, ea, a6, eb, ec, ed, g, h, ee, ef, eg, eh, ei int32
	var ej, ar, ek, el, em int32
	_, _ = dX, eb
	as = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	S = l0
	f = l2
	at = as
m:
	bf = m.G1
	if bf == 2 {
		goto n
	}
	c = as
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	u = S
	v = at
q:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(c == au) != 0 {
		goto r
	}
	D = u
s:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	ae = D
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	aP = ae
w:
	cN = m.G1
	if cN != 0 {
		goto x
	}
	G = v + 8
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	P = G
A:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 4) != 0 {
		goto B
	}
C:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	be = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bc
	f = bd
	at = be
	goto m
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = h
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = v
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	m.StepsLeft = b
	return 0
n:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	c = bl
	goto o
p:
	bn = m.G0
	i = bn - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	u = i + 12
	v = i
	goto q
r:
	w = 0
	bp = m.G1
	if bp == 2 {
		goto G
	}
	j = u
	av = w
	aw = w
H:
	bx = m.G1
	if bx == 2 {
		goto I
	}
	k = w
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	d = av
	az = w
	l = aw
L:
	bG = m.G1
	if bG == 0 {
		goto M
	}
N:
	bI = m.G1
	aA = 0
	if base.B2i32(bI == aA)|base.B2i32(k == aA) != 0 {
		goto O
	}
	U = d
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
R:
	x = U
S:
	bM = m.G1
	if bM != 0 {
		goto T
	}
	n = l + 12
U:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 1) != 0 {
		goto V
	}
	y = x
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	z = y
Y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 2) != 0 {
		goto Z
	}
aa:
	bU = m.G1
	if bU == 0 {
		goto ab
	}
	V = z
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	W = V
ae:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 3) != 0 {
		goto af
	}
ag:
	bY = m.G1
	if bY == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		g = u
		h = 0
		goto a
	}
	D = aD
	goto s
G:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	bv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+8))
	j = bu
	av = bv
	aw = bw
	goto H
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = C
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aD = 0
	goto d
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	k = bD
	goto J
K:
	bF = m.G0
	ax = bF - 16
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	d = ay
	az = base.B2i32(ay == 0)
	l = ax
	goto L
M:
	if az != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH&31 == 5 {
		x = d
		goto S
	}
e:
	goto N
O:
	m.StepsLeft = b - 1
	bJ = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		A = j
		B = d
		C = 0
		goto b
	}
	U = bJ
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	goto R
T:
	n = j
	goto U
V:
	m.StepsLeft = b - 1
	bO = Fn4059(m, x, n)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bP = m.G1
	if bP == aB {
		A = n
		B = x
		C = aB
		goto b
	}
	y = bO
	goto W
X:
	if y != 0 {
		V = y
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bR != 0 {
		W = aC
		goto ae
	}
	z = aC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		A = n
		B = z
		C = 2
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.G0 = l + 16
	aD = V
	goto d
af:
	m.StepsLeft = b - 1
	Fn1016(m, W, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		A = n
		B = W
		C = 3
		goto b
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aE = 0
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	Z = f
	o = D
	aa = aE
aj:
	ci = m.G1
	if ci == 2 {
		goto ak
	}
	ab = aE
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	E = Z
an:
	cr = m.G1
	aF = 0
	if base.B2i32(cr == aF)|base.B2i32(ab == aF) != 0 {
		goto ao
	}
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	F = E
ar:
	cu = m.G1
	if cu == 0 {
		goto as
	}
	ac = aa
at:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ab == 1) != 0 {
		goto au
	}
	aI = F
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cJ = m.G1
	if cJ == aN {
		g = D
		h = aN
		goto a
	}
	ae = aM
	goto u
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = cf
	o = cg
	aa = ch
	goto aj
g:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aL
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aK
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aM = 0
	goto f
ak:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ab = co
	goto al
am:
	if o != 0 {
		F = Z
		goto ar
	}
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	E = cq
	goto an
ao:
	aG = 0
	m.StepsLeft = b - 1
	Fn1016(m, E, 16820794, aG)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aJ = E
		aK = aa
		aL = aG
		goto g
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	cv = Fn6046(m, o)
	a = m.M
	b = m.StepsLeft
	ac = cv
	goto at
au:
	m.StepsLeft = b - 1
	cx = Fn4020(m, F, o, ac)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cy = m.G1
	if cy == aH {
		aJ = F
		aK = ac
		aL = aH
		goto g
	}
	aI = cx
	goto av
aw:
	aM = aI
	goto f
v:
	aO = 1
	m.StepsLeft = b - 1
	cL = Fn4020(m, f, 16887428, aO)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aO {
		g = ae
		h = 2
		goto a
	}
	aP = cL
	goto w
x:
	G = aP
	goto y
z:
	H = 0
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	p = G
	aQ = H
	aR = H
ay:
	cX = m.G1
	if cX == 2 {
		goto az
	}
	q = H
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	e = aQ
	aU = H
	r = aR
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
aE:
	c8 = m.G1
	aV = 0
	if base.B2i32(c8 == aV)|base.B2i32(q == aV) != 0 {
		goto aF
	}
	ag = e
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
aI:
	I = ag
aJ:
	dc = m.G1
	if dc != 0 {
		goto aK
	}
	s = r + 12
aL:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(q == 1) != 0 {
		goto aM
	}
	J = I
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	K = J
aP:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(q == 2) != 0 {
		goto aQ
	}
aR:
	dk = m.G1
	if dk == 0 {
		goto aS
	}
	ah = K
aT:
	dl = m.G1
	if dl == 0 {
		goto aU
	}
	ai = ah
aV:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 3) != 0 {
		goto aW
	}
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		g = G
		h = 3
		goto a
	}
	P = aY
	goto A
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	cV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	p = cU
	aQ = cV
	aR = cW
	goto ay
c:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = O
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = L
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	aY = 0
	goto h
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto aA
aB:
	c5 = m.G0
	aS = c5 - 16
	m.G0 = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	e = aT
	aU = base.B2i32(aT == 0)
	r = aS
	goto aC
aD:
	if aU != 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c7&31 == 5 {
		I = e
		goto aJ
	}
i:
	goto aE
aF:
	m.StepsLeft = b - 1
	c9 = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		L = p
		N = e
		O = 0
		goto c
	}
	ag = c9
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	goto aI
aK:
	s = p
	goto aL
aM:
	m.StepsLeft = b - 1
	de = Fn4059(m, I, s)
	a = m.M
	b = m.StepsLeft
	aW = 1
	df = m.G1
	if df == aW {
		L = s
		N = I
		O = aW
		goto c
	}
	J = de
	goto aN
aO:
	if J != 0 {
		ah = J
		goto aT
	}
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	dh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if dh != 0 {
		ai = aX
		goto aV
	}
	K = aX
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		L = s
		N = K
		O = 2
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.G0 = r + 16
	aY = ah
	goto h
aW:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		L = s
		N = ai
		O = 3
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aZ = 0
	dA = m.G1
	if dA == 2 {
		goto aZ
	}
	al = f
	t = P
	am = aZ
a0:
	dI = m.G1
	if dI == 2 {
		goto a1
	}
	an = aZ
a2:
	dP = m.G1
	if dP == 0 {
		goto a3
	}
	Q = al
a4:
	dR = m.G1
	a0 = 0
	if base.B2i32(dR == a0)|base.B2i32(an == a0) != 0 {
		goto a5
	}
a6:
	dT = m.G1
	if dT == 0 {
		goto a7
	}
	ao = Q
a8:
	dU = m.G1
	if dU == 0 {
		goto a9
	}
	ap = am
ba:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(an == 1) != 0 {
		goto bb
	}
bc:
	dZ = m.G1
	if dZ == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d9 = m.G1
	if d9 == 1 {
		g = P
		h = 4
		goto a
	}
	goto C
aZ:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(ak)))
	dG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = dF
	t = dG
	am = dH
	goto a0
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = a5
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a3
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a4
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	goto j
a1:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	an = dO
	goto a2
a3:
	if t != 0 {
		ao = al
		goto a8
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = dQ
	goto a4
a5:
	a1 = 0
	m.StepsLeft = b - 1
	Fn1016(m, Q, 16820794, a1)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a3 = Q
		a4 = am
		a5 = a1
		goto k
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	dV = Fn6046(m, t)
	a = m.M
	b = m.StepsLeft
	ap = dV
	goto ba
bb:
	m.StepsLeft = b - 1
	dX = Fn4020(m, ao, t, ap)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dY = m.G1
	if dY == a2 {
		a3 = ao
		a4 = ap
		a5 = a2
		goto k
	}
	goto bc
D:
	a6 = 1
	m.StepsLeft = b - 1
	eb = Fn4020(m, f, 16938476, a6)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == a6 {
		g = P
		h = 5
		goto a
	}
	goto E
F:
	m.G0 = v + 16
	m.StepsLeft = b
	return 0
}
func Fn3096(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, ag, ah, ai, aj, w, ak, al, am, an, c, D, Q, x, ao int32
	var ap, aq, ar, as, at, au, d, av, aw, R, h, ax, S, ay, az, E int32
	var aA, aB, e, aC, aD, T, aE, F, aF, U, aG, G, i, aH, f, aI int32
	var aJ, aK, aL, aM, j, aN, aO, aP, aQ, aR, k, V, W, X, Y, aS int32
	var aT, aU, aV, aW, aX, aY, y, aZ, Z, a0, a1, a2, l, n, z, A int32
	var a3, aa, a4, ab, a5, a6, H, a7, o, a8, a9, ac, ba, p, bb, B int32
	var I, bc, ad, bd, be, J, bf, bg, K, L, N, O, bh, bi, bj, bk int32
	var bl, bm, q, bn, bo, bp, P, bq, g, br, bs, bt, bu, bv, bw, bx int32
	var ae, by, r, s, t, u, bz, bA, bB, bC, bD, bE, C, bF, bG, bH int32
	_ = bt
	v = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	c = l0
	D = v
	Q = v
	x = v
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	d = v
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	h = Q
i:
	ax = m.G1
	S = 0
	if base.B2i32(ax == S)|base.B2i32(d == S) != 0 {
		goto j
	}
	E = D
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	e = E
m:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	F = c
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	G = F
	i = x
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	g = G
s:
	br = m.G1
	if br == 0 {
		goto t
	}
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 4) != 0 {
		goto x
	}
	ae = g
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ak
	D = an
	Q = al
	x = am
	goto e
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = u
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = t
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	d = au
	goto g
h:
	aw = m.G0
	R = aw - 16
	m.G0 = R
	h = R
	goto i
j:
	m.StepsLeft = b - 1
	ay = Fn1043(m, c, 17120428)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		r = c
		s = D
		t = x
		u = 0
		goto a
	}
	E = ay
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	e = aB
	goto m
n:
	m.StepsLeft = b - 1
	aD = Fn1043(m, c, 17120428)
	a = m.M
	b = m.StepsLeft
	T = 1
	aE = m.G1
	if aE == T {
		r = c
		s = e
		t = x
		u = T
		goto a
	}
	F = aD
	goto o
p:
	U = F + 4
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	G = U
	i = aG
	goto q
r:
	f = 0
	aI = m.G1
	if aI == 2 {
		goto A
	}
	k = f
	V = f
	W = f
	X = f
	Y = f
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	y = f
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	l = V
	n = W
	z = X
	A = Y
F:
	a3 = m.G1
	if l != 0 {
		goto G
	}
	aa = 1
H:
	if aa != 0 {
		goto I
	}
	o = k
J:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(y == 1) != 0 {
		goto K
	}
	p = l
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	B = o
	I = n
N:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(y == 2) != 0 {
		goto O
	}
	J = B
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = m.G1
	if bq == 1 {
		r = G
		s = e
		t = i
		u = 2
		goto a
	}
	g = P
	goto s
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aN
	V = aR
	W = aO
	X = aP
	Y = aQ
	goto B
c:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = O
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	P = 0
	goto b
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	y = aY
	goto D
E:
	Z = k + 13
	m.StepsLeft = b - 1
	a0 = Fn1448(m, Z)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = *(*int32)(unsafe.Add(a, _consts[27]))
	l = base.B2i32(a0 == 0)
	n = Z
	z = a1
	A = a2
	goto F
G:
	aa = a3
	goto H
I:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(y == ab) != 0 {
		goto R
	}
	H = k
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	o = H
	goto J
R:
	m.StepsLeft = b - 1
	a5 = Fn1440(m, z, A, 5, n)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		K = k
		L = l
		N = n
		O = 0
		goto c
	}
	H = a5
	goto S
T:
	P = H
	goto b
K:
	m.StepsLeft = b - 1
	a9 = Fn1440(m, z, A, 8197, 20)
	a = m.M
	b = m.StepsLeft
	ac = 1
	ba = m.G1
	if ba == ac {
		K = o
		L = l
		N = n
		O = ac
		goto c
	}
	p = a9
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(p+16))) = o
	B = o + 1
	I = p + 12
	goto N
O:
	ad = 1
	m.StepsLeft = b - 1
	bd = Fn1544(m, B, ad)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == ad {
		K = B
		L = p
		N = I
		O = 2
		goto c
	}
	J = bd
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bg)
	P = p
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto u
v:
	m.StepsLeft = b - 1
	bt = Fn3921(m, g, 16854977, h)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		r = g
		s = e
		t = i
		u = 3
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	bw = Fn3117(m, g, i)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		r = g
		s = e
		t = i
		u = 4
		goto a
	}
	ae = bw
	goto y
z:
	m.G0 = h + 16
	m.StepsLeft = b
	return ae
}
func Fn3208(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, L, N, O, P, Q, f, R, S, T, U, d, g, y, z, V int32
	var W, X, Y, Z, aa, ab, n, ac, ad, A, b, o, ae, af, h, ag int32
	var B, ah, ai, p, aj, C, q, r, ak, D, al, am, an, ao, ap, i int32
	var aq, ar, as, at, s, t, u, E, au, av, aw, ax, ay, az, aA, F int32
	var aB, aC, e, v, w, aD, G, x, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, j, aN, aO, aP, H, aQ, aR, aS, aT, aU, aV, I, J, K, aW int32
	var aX, aY, aZ, a0, a1, k, a2, a3, a4 int32
	_ = aE
	l = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	d = l0
	g = l1
	y = l
	z = l
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	n = l
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	b = y
	o = z
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	h = o
l:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(n == B) != 0 {
		goto m
	}
	p = d
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	q = p
	r = h
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
b:
	aT = m.G1
	if aT == 0 {
		goto t
	}
a:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = R
	g = U
	y = S
	z = T
	goto f
c:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = K
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = c
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto h
i:
	ad = m.G0
	A = ad - 32
	m.G0 = A
	b = A
	o = base.B2i32(d == 0)
	goto j
k:
	if o != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if af&1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2006
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2007
	h = b + 16
	goto l
m:
	m.StepsLeft = c - 1
	ah = Fn3149(m, d, h)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = d
		J = h
		K = 0
		goto c
	}
	p = ah
	goto n
o:
	if p != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2008
	q = C
	r = b + 8
	goto p
q:
	D = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	s = q
	t = 2009
	u = r
	E = D
x:
	au = m.G1
	if au == 2 {
		goto y
	}
	F = D
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	v = t
	w = E
B:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(F == G) != 0 {
		goto C
	}
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = 1
	aQ = m.G1
	if aQ == H {
		I = q
		J = r
		K = H
		goto c
	}
	goto r
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = aq
	t = ar
	u = as
	E = at
	goto x
F:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = x
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	goto d
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	F = aA
	goto z
A:
	aC = m.G0
	e = aC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	v = e + 8
	w = e
	goto B
C:
	x = 0
	m.StepsLeft = c - 1
	aE = Fn3958(m, s, 2338, x, v, x)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto F
	}
	goto D
E:
	m.G0 = w + 16
	goto d
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aS == 0 {
		goto a
	}
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
	goto a
u:
	m.G0 = b + 32
	goto v
}
func Fn3238(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, I, J, K, L, N, s, O, P, Q, j, k, l, R, S, T int32
	var U, V, W, X, e, Y, w, Z, aa, c, ab, x, ac, ad, ae, af int32
	var ag, y, ah, ai, n, z, aj, ak, al, am, an, ao, ap, A, aq, ar int32
	var t, as, B, at, au, C, av, aw, ax, ay, az, aA, aB, D, aC, aD int32
	var aE, E, F, aF, d, aG, o, aH, aI, aJ, p, aK, aL, aM, G, aN int32
	var aO, H, q, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, f, g, h int32
	var i, aY, aZ, a0, a1, a2, a3, v, a4, a5, a6 int32
	_, _ = aQ, aV
	r = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	j = l0
	k = r
	l = r
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	e = r
f:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(e == w) != 0 {
		goto g
	}
	c = j
h:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
	d = l
j:
	aG = m.G1
	if aG != 0 {
		goto k
	}
	o = c + 4
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 2) != 0 {
		goto m
	}
	p = o
n:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto o
	}
	G = p
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	q = G
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto s
	}
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	u = c
v:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 5) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = O
	k = Q
	l = P
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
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
	e = X
	goto f
g:
	m.StepsLeft = b - 1
	Z = Fn1043(m, j, 17121404)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		f = j
		g = k
		h = l
		i = 0
		goto a
	}
	c = Z
	goto h
i:
	x = 0
	ac = m.G1
	if ac == 2 {
		goto z
	}
	n = 3
	z = x
A:
	aj = m.G1
	if aj == 2 {
		goto B
	}
	A = x
C:
	aq = m.G1
	if aq == 0 {
		goto D
	}
	t = z
E:
	as = m.G1
	B = 0
	if base.B2i32(as == B)|base.B2i32(A == B) != 0 {
		goto F
	}
	C = n
G:
	av = m.G1
	if av == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aF = m.G1
	if aF == F {
		f = c
		g = k
		h = l
		i = F
		goto a
	}
	d = E
	goto j
z:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = ah
	z = ai
	goto A
I:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
	E = 0
	goto b
B:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	A = ap
	goto C
D:
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	t = ar
	goto E
F:
	m.StepsLeft = b - 1
	at = Fn169(m, t, n)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto I
	}
	C = at
	goto G
H:
	E = C
	goto b
k:
	o = k
	goto l
m:
	m.StepsLeft = b - 1
	aI = Fn364(m, o, 624, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		f = c
		g = o
		h = d
		i = 2
		goto a
	}
	p = aI
	goto n
o:
	m.StepsLeft = b - 1
	aL = Fn183(m, d, p)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		f = c
		g = p
		h = d
		i = 3
		goto a
	}
	G = aL
	goto p
q:
	aO = *(*int32)(unsafe.Add(a, uint32(c+2504)))
	H = 1
	q = aO<<(uint(H)%32) | H
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn183(m, d, q)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = q
		h = d
		i = 4
		goto a
	}
	goto t
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aT
	goto v
w:
	m.StepsLeft = b - 1
	aV = Fn183(m, d, u)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = u
		g = q
		h = d
		i = 5
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return d
}
func Fn3242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, u, aG, aH, aI, aJ, d, c, Q, R, aK int32
	var aL, aM, aN, aO, aP, aQ, v, aR, S, h, T, i, U, V, W, X int32
	var j, Y, k, Z, aa, ab, w, e, aS, ac, aT, ad, aU, aV, f, aW int32
	var l, aX, aY, ae, aZ, g, a0, af, C, D, ag, a1, a2, ah, E, ai int32
	var aj, ak, a3, a4, al, a5, a6, a7, a8, F, G, a9, x, ba, bb, bc int32
	var bd, be, n, bf, bg, bh, bi, bj, o, p, am, an, ao, bk, bl, bm int32
	var bn, bo, bp, bq, H, br, bs, ap, y, z, q, bt, aq, bu, ar, bv int32
	var bw, r, bx, I, by, bz, J, bA, bB, as, K, bC, at, au, av, bD int32
	var aw, ax, ay, bE, bF, bG, bH, bI, bJ, s, bK, bL, bM, az, bN, aA int32
	var t, bO, L, N, O, P, bP, bQ, bR, bS, bT, bU, A, bV, bW, bX int32
	B = 0
	aB = m.G1
	if aB == 2 {
		goto i
	}
	d = l0
	c = l1
	Q = B
	R = B
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	v = B
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	w = Q
	e = R
n:
	aS = m.G1
	if w != 0 {
		goto o
	}
	ac = 1
p:
	if ac == 0 {
		t = e
		goto a
	}
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(v == ad) != 0 {
		goto q
	}
	f = d
r:
	aW = m.G1
	if aW != 0 {
		goto s
	}
	l = f + 4
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(v == 1) != 0 {
		goto u
	}
	g = c
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	F = f
	G = g
x:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 2) != 0 {
		goto y
	}
	aA = e
z:
	t = aA
a:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = aG
	c = aJ
	Q = aH
	R = aI
	goto j
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = P
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	m.StepsLeft = b
	return 0
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	v = aQ
	goto l
m:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	h = d + 4
b:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		goto B
	}
C:
	W = 0
D:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	j = c + 4
c:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y != 0 {
		goto E
	}
F:
	ab = 0
G:
	w = base.B2i32(W != ab)
	e = 0
	goto n
e:
	switch d {
	case 0:
		h = 17863916
		goto b
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if d&1 != 0 {
		goto J
	}
	S = 17865128
K:
	h = S
	goto b
I:
	h = 17863912
	goto b
H:
	h = 17863908
	goto b
J:
	S = 17863836
	goto K
B:
	i = T
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(i&3 == 0)&base.B2i32(U&8223 == 8194) != 0 {
		goto M
	}
	if U&31 != 28 {
		W = i
		goto D
	}
M:
	V = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if V != 0 {
		i = V
		goto L
	}
	goto C
f:
	switch c {
	case 0:
		j = 17863916
		goto c
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if c&1 != 0 {
		goto P
	}
	X = 17865128
Q:
	j = X
	goto c
O:
	j = 17863912
	goto c
N:
	j = 17863908
	goto c
P:
	X = 17863836
	goto Q
E:
	k = Y
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(k&3 == 0)&base.B2i32(Z&8223 == 8194) != 0 {
		goto S
	}
	if Z&31 != 28 {
		ab = k
		goto G
	}
S:
	aa = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aa != 0 {
		k = aa
		goto R
	}
	goto F
o:
	ac = aS
	goto p
q:
	m.StepsLeft = b - 1
	aU = Fn1043(m, d, 17121404)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		L = d
		N = c
		O = w
		P = 0
		goto d
	}
	f = aU
	goto r
s:
	l = w
	goto t
u:
	m.StepsLeft = b - 1
	aY = Fn1043(m, c, 17121404)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aZ = m.G1
	if aZ == ae {
		L = f
		N = c
		O = l
		P = ae
		goto d
	}
	g = aY
	goto v
w:
	af = g + 4
	C = l
	D = af
	ag = 2496
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ah = a1 - a2
	if ah != 0 {
		aj = ah
		goto U
	}
	E = 1
	ai = ag - E
	if ai != 0 {
		C = C + E
		D = D + E
		ag = ai
		goto T
	}
	aj = 0
U:
	if aj != 0 {
		t = e
		goto a
	}
	ak = 2500
	a3 = *(*int32)(unsafe.Add(a, uint32(f+ak)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+ak)))
	if a3-l != a4-af {
		t = e
		goto a
	}
	al = 2504
	a5 = *(*int32)(unsafe.Add(a, uint32(f+al)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g+al)))
	if a5 != a6 {
		t = e
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = a8
	G = a7
	goto x
y:
	x = 0
	ba = m.G1
	if ba == 2 {
		goto V
	}
	o = F
	p = G
	am = x
	an = x
	ao = x
W:
	bk = m.G1
	if bk == 2 {
		goto X
	}
	H = x
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	y = am
	z = an
	q = ao
aa:
	bt = m.G1
	if z != 0 {
		goto ab
	}
	aq = 1
ac:
	if aq != 0 {
		goto ad
	}
	av = y
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bN = m.G1
	if bN == 1 {
		L = F
		N = G
		O = l
		P = 2
		goto d
	}
	aA = az
	goto z
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bf
	p = bj
	am = bg
	an = bh
	ao = bi
	goto W
h:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ay
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	az = 0
	goto g
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	H = bq
	goto Y
Z:
	bs = m.G0
	ap = bs - 16
	m.G0 = ap
	y = 6
	z = base.B2i32(o == p)
	q = ap
	goto aa
ab:
	aq = bt
	goto ac
ad:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(H == ar) != 0 {
		goto ag
	}
	r = y
ah:
	bx = m.G1
	if bx != 0 {
		goto ai
	}
	I = base.B2i32(r != 10)
aj:
	by = m.G1
	if by == 0 {
		goto ak
	}
al:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(H == 1) != 0 {
		goto am
	}
	as = r
an:
	K = as
ao:
	bC = m.G1
	if bC != 0 {
		goto ap
	}
	if K&-3 != 0 {
		goto aq
	}
	at = 0
ar:
	au = at
as:
	av = au
	goto ae
ag:
	m.StepsLeft = b - 1
	bv = Fn4917(m, o, p)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aw = y
		ax = z
		ay = 0
		goto h
	}
	r = bv
	goto ah
ai:
	I = z
	goto aj
ak:
	if I != 0 {
		K = r
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto al
am:
	J = 1
	m.StepsLeft = b - 1
	bA = Fn5050(m, o, 140, J, q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == J {
		aw = r
		ax = I
		ay = J
		goto h
	}
	as = bA
	goto an
ap:
	au = K
	goto as
aq:
	at = 6
	goto ar
af:
	m.G0 = q + 16
	az = av
	goto g
A:
	m.StepsLeft = b
	return t
}
func Fn3247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, P, Q, R, S, T, t, U, V, W, C, e, h, X, Y, Z int32
	var aa, ab, ac, ad, f, ae, g, af, ag, D, ah, ai, E, c, aj, i int32
	var ak, al, am, an, ao, j, ap, aq, ar, as, k, u, F, G, at, au int32
	var av, aw, ax, ay, az, H, aA, aB, aC, v, w, aD, I, aE, aF, J int32
	var aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, aP, K, L, aQ, d, aR int32
	var x, aS, N, aT, aU, O, n, aV, aW, aX, y, aY, aZ, o, a0, a1 int32
	var a2, z, a3, p, q, r, s, a4, a5, a6, a7, a8, a9, A, ba, bb int32
	var bc int32
	B = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	C = l0
	e = l1
	h = B
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	f = B
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	g = base.B2i32(e&1 == 0)
i:
	af = m.G1
	if g|af != 0 {
		goto j
	}
	c = e >> 1
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	d = g
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	x = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	n = x
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	y = c
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
	o = d
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	z = o
b:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	C = U
	e = W
	h = V
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	f = ad
	goto g
h:
	g = C
	goto i
j:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(f == D) != 0 {
		goto z
	}
	E = e
A:
	c = E
	goto k
z:
	m.StepsLeft = b - 1
	ah = Fn2680(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = g
		q = e
		r = h
		s = 0
		goto a
	}
	E = ah
	goto A
l:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto B
	}
	k = i
	u = c
	F = i
	G = i
C:
	at = m.G1
	if at == 2 {
		goto D
	}
	H = i
E:
	aA = m.G1
	if aA == 0 {
		goto F
	}
	v = F
	w = G
G:
	aD = m.G1
	I = 0
	if base.B2i32(aD == I)|base.B2i32(H == I) != 0 {
		goto H
	}
	J = k
I:
	aG = m.G1
	if aG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 1
	aQ = m.G1
	if aQ == L {
		p = g
		q = c
		r = h
		s = L
		goto a
	}
	d = K
	goto m
B:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = ap
	u = aq
	F = as
	G = ar
	goto C
K:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	K = 0
	goto c
D:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = az
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	aC = *(*int32)(unsafe.Add(a, _consts[27]))
	v = aC
	w = aB
	goto G
H:
	m.StepsLeft = b - 1
	aE = Fn3998(m, v, k, u, w)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto K
	}
	J = aE
	goto I
J:
	K = J
	goto c
n:
	x = h
	goto o
p:
	if x != 0 {
		z = d
		goto b
	}
	N = d + 12
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aT&32 != 0 {
		goto L
	}
	O = N
M:
	n = O
	goto q
L:
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aU
	goto M
r:
	m.StepsLeft = b - 1
	aW = Fn3221(m, n, c, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		p = d
		q = c
		r = n
		s = 2
		goto a
	}
	y = aW
	goto s
t:
	if y == 0 {
		z = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[48]))
	o = aZ
	goto u
v:
	m.StepsLeft = b - 1
	Fn1016(m, o, 16822788, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = o
		q = y
		r = n
		s = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return z
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aa, ab, ac, ad, ae, f, af, ag, ah, ai, g, q, h, u, aj int32
	var ak, al, am, an, ao, ap, d, aq, H, ar, as, c, at, au, I, av int32
	var i, aw, ax, r, ay, J, az, aA, aB, aC, aD, K, aE, aF, v, L int32
	var aG, aH, aI, aJ, aK, aL, aM, N, aN, aO, w, aP, x, y, aQ, O int32
	var aR, aS, aT, aU, aV, aW, aX, aY, P, aZ, a0, a1, a2, a3, s, a4 int32
	var Q, a5, a6, z, a7, a8, a9, ba, bb, A, bc, bd, R, S, be, bf int32
	var bg, bh, bi, bj, bk, B, bl, bm, bn, t, C, bo, T, bp, bq, j int32
	var br, bs, U, bt, bu, V, W, bv, bw, bx, by, bz, bA, D, bB, bC int32
	var bD, X, bE, Y, Z, bF, k, l, n, bG, bH, bI, bJ, bK, bL, o int32
	var bM, bN, bO int32
	var bP, e, bQ, E, bR, F, p float64
	G = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	g = l0
	q = l1
	h = l2
	u = G
	e = float64(0)
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	d = G
g:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(d == H) != 0 {
		goto h
	}
	c = u
i:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
	i = g
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	r = i
m:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	s = r
q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 3) != 0 {
		goto r
	}
	E = e
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 4) != 0 {
		goto t
	}
	Y = s
u:
	Z = Y
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*float64)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = af
	q = ai
	h = ag
	u = ah
	e = bP
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = n
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = p
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
	goto g
h:
	m.StepsLeft = b - 1
	ar = Fn3223(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		k = g
		l = u
		p = e
		n = 0
		goto a
	}
	c = ar
	goto i
j:
	m.StepsLeft = b - 1
	au = Fn3253(m, g, q, h, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		k = g
		l = c
		p = e
		n = I
		goto a
	}
	i = au
	goto k
l:
	switch i {
	case 0:
	default:
		Z = i
		goto v
	case 2:
		s = i
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	r = ax
	goto m
n:
	J = 0
	az = m.G1
	if az == 2 {
		goto x
	}
	v = r
	L = J
y:
	aG = m.G1
	if aG == 2 {
		goto z
	}
	N = J
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	x = v
	y = L
C:
	aQ = m.G1
	O = 0
	if base.B2i32(aQ == O)|base.B2i32(N == O) != 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
G:
	a2 = m.G1
	if a2 == 1 {
		k = r
		l = c
		p = e
		n = 2
		goto a
	}
	goto o
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	v = aE
	L = aF
	goto y
H:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = y
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	goto G
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto A
B:
	aO = m.G0
	w = aO - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	x = aP
	y = w
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16923340, y)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto H
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Q = 1
	m.StepsLeft = b - 1
	bQ = Fn3225(m, h, c, Q)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Q {
		k = s
		l = c
		p = e
		n = 3
		goto a
	}
	E = bQ
	goto s
t:
	z = 0
	a7 = m.G1
	if a7 == 2 {
		goto I
	}
	F = E
	R = z
	S = z
J:
	be = m.G1
	if be == 2 {
		goto K
	}
	B = z
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	t = R
	C = S
N:
	bo = m.G1
	T = 0
	if base.B2i32(bo == T)|base.B2i32(B == T) != 0 {
		goto O
	}
	j = t
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
R:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(B == 1) != 0 {
		goto S
	}
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		k = s
		l = c
		p = E
		n = 4
		goto a
	}
	Y = X
	goto u
I:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	bR = *(*float64)(unsafe.Add(a, uint32(A)))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = bR
	R = bd
	S = bc
	goto J
c:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = W
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*float64)(unsafe.Add(a, uint32(D))) = F
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	X = 0
	goto b
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	B = bk
	goto L
M:
	bm = *(*int32)(unsafe.Add(a, _consts[24]))
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	t = bn
	C = bm
	goto N
O:
	m.StepsLeft = b - 1
	bp = Fn1440(m, t, C, 4, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		V = t
		W = 0
		goto c
	}
	j = bp
	goto P
Q:
	*(*float64)(unsafe.Add(a, uint32(j+8))) = F
	goto R
S:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	U = 1
	bt = m.G1
	if bt == U {
		V = j
		W = U
		goto c
	}
	goto T
U:
	X = j
	goto b
w:
	m.StepsLeft = b
	return Z
}
func Fn3329(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ag, ah, ai, aj, ak, o, al, am, an, b, G, H, ao, ap, aq int32
	var ar, as, at, au, p, av, I, d, q, aw, ax, ay, J, K, r, az int32
	var L, s, aA, aB, aC, aD, aE, t, aF, aG, aH, e, N, u, aI, aJ int32
	var aK, aL, aM, aN, aO, v, aP, i, aQ, O, w, P, Q, x, y, aR int32
	var R, aS, aT, z, aU, f, S, aV, g, A, aW, aX, aY, aZ, T, a0 int32
	var U, j, a1, V, W, X, Y, a2, a3, a4, a5, a6, a7, B, a8, a9 int32
	var ba, k, bb, C, bc, Z, h, bd, be, l, D, bf, bg, aa, bh, ab int32
	var E, bi, ac, ad, ae, af, bj, bk, bl, bm, bn, bo, F, bp, bq, br int32
	n = 0
	ag = m.G1
	if ag == 2 {
		goto h
	}
	b = l0
	G = n
	H = n
i:
	ao = m.G1
	if ao == 2 {
		goto j
	}
	p = n
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	d = G
	q = H
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	r = q
o:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(p == L) != 0 {
		goto p
	}
	C = r
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	l = b
	D = d
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	ab = l
u:
	E = ab
d:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = al
	G = am
	H = an
	goto i
e:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = af
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	m.StepsLeft = c
	return 0
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = I
	q = base.B2i32(I&1 == 0)
	goto m
n:
	if q == 0 {
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	J = ay & 32
	if J != 0 {
		E = b
		goto d
	}
	K = J
x:
	r = K
	goto o
w:
	ax = base.B2i32(d < 0)
	if d < 0 {
		K = ax
		goto x
	}
	E = b
	goto d
p:
	s = 0
	aA = m.G1
	if aA == 2 {
		goto y
	}
	e = d
	N = s
	u = s
z:
	aI = m.G1
	if aI == 2 {
		goto A
	}
	v = s
B:
	aP = m.G1
	if aP != 0 {
		goto C
	}
	i = base.B2i32(e&1 == 0)
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	x = e
	y = i
F:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(v == R) != 0 {
		goto G
	}
	z = x
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	f = z
	S = y
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	g = S
	A = u
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(v == 1) != 0 {
		goto O
	}
	U = g
P:
	j = U
c:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bb = m.G1
	if bb == 1 {
		ac = b
		ad = d
		ae = r
		af = 0
		goto e
	}
	C = k
	goto q
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = aF
	N = aH
	u = aG
	goto z
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	k = 0
	goto a
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto B
C:
	i = N
	goto D
E:
	if i != 0 {
		f = e
		S = i
		goto J
	}
	O = e >> 31
	w = e>>1 ^ O - O
	P = base.B2i32(1073741823 < uint32(w))
	if P != 0 {
		x = w
		y = P
		goto F
	}
	Q = 1
	k = w<<(uint(Q)%32) | Q
	goto a
G:
	m.StepsLeft = c - 1
	aS = Fn360(m, 1073741824)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		V = x
		W = y
		X = u
		Y = 0
		goto f
	}
	z = aS
	goto H
I:
	k = z
	goto a
K:
	g = 2
	A = base.B2i32(f == 0)
	goto L
M:
	if A != 0 {
		j = g
		goto c
	}
	if f&2 != 0 {
		j = g
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX&31 != 10 {
		j = g
		goto c
	}
	goto N
O:
	m.StepsLeft = c - 1
	aZ = Fn425(m, f)
	a = m.M
	c = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		V = f
		W = g
		X = A
		Y = T
		goto f
	}
	U = aZ
	goto P
Q:
	k = j
	goto a
r:
	if b == 0 {
		goto g
	}
	if b&3 != 0 {
		goto g
	}
	h = b + 4
b:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	be = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = be
	D = bd
	goto s
g:
	switch b {
	case 0:
		h = 17863916
		goto b
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if b&1 != 0 {
		goto T
	}
	Z = 17865128
U:
	h = Z
	goto b
S:
	h = 17863912
	goto b
R:
	h = 17863908
	goto b
T:
	Z = 17863836
	goto U
t:
	m.StepsLeft = c - 1
	bg = Fn3317(m, D, C, l)
	a = m.M
	c = m.StepsLeft
	aa = 1
	bh = m.G1
	if bh == aa {
		ac = l
		ad = D
		ae = C
		af = aa
		goto e
	}
	ab = bg
	goto u
v:
	m.StepsLeft = c
	return E
}
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, W, X, Y, Z, aa, t, ab, ac, ad, c, C, D, ae, af, ag int32
	var ah, ai, aj, ak, u, al, E, d, f, am, an, i, v, j, F, ao int32
	var k, ap, aq, ar, l, n, o, as, G, at, au, av, aw, ax, w, ay int32
	var az, aA, p, x, q, aB, aC, aD, aE, aF, aG, aH, y, aI, H, aJ int32
	var aK, r, aL, I, aM, aN, J, K, aO, aP, aQ, aR, aS, aT, z, aU int32
	var aV, aW, L, aX, N, g, e, h, aY, O, P, Q, aZ, a0, A, a1 int32
	var R, a2, a3, S, T, U, V, a4, a5, a6, a7, a8, a9, B, ba, bb int32
	var bc int32
	s = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	C = s
	D = s
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	u = s
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	d = C
	f = D
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	l = c
	n = d
	o = f
l:
	as = m.G1
	G = 0
	if base.B2i32(as == G)|base.B2i32(u == G) != 0 {
		goto m
	}
	N = n
n:
	g = l
	e = N
	h = o
a:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	O = g
	P = e
	Q = h
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	A = O
r:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = ab
	C = ad
	D = ac
	goto f
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = T
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	u = ak
	goto h
i:
	E = 2
	d = E
	f = base.B2i32(l1 == E)
	goto j
k:
	if f != 0 {
		g = c
		e = d
		h = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if an == 0 {
		O = c
		P = d
		Q = f
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if i <= c {
		g = c
		e = d
		h = i
		goto a
	}
	if c < 0 {
		goto v
	}
	j = c
w:
	F = 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	k = *(*int32)(unsafe.Add(a, uint32(ao+j<<(uint(F)%32))))
	if k == -1 {
		g = j
		e = F
		h = k
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+j<<2)))
	l = ar - k
	n = ap
	o = k
	goto l
v:
	v = c + i
	if v <= 0 {
		g = v
		e = d
		h = i
		goto a
	}
	j = v
	goto w
m:
	at = m.G1
	if at == 2 {
		goto x
	}
	p = n
	x = o
	q = l
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	y = 0
A:
	aI = m.G1
	H = 0
	if base.B2i32(aI == H)|base.B2i32(y == H) != 0 {
		goto B
	}
	r = q
C:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(y == 1) != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		S = l
		T = n
		U = o
		V = 0
		goto b
	}
	N = L
	goto n
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	p = ay
	x = az
	q = aA
	goto y
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = K
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	L = 0
	goto c
z:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = aH
	goto A
B:
	m.StepsLeft = b - 1
	aJ = Fn4066(m, p, x, q)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = q
		K = 0
		goto d
	}
	r = aJ
	goto C
D:
	m.StepsLeft = b - 1
	Fn4052(m, r, p)
	a = m.M
	b = m.StepsLeft
	I = 1
	aM = m.G1
	if aM == I {
		J = r
		K = I
		goto d
	}
	goto E
F:
	L = r
	goto c
o:
	m.StepsLeft = b
	return e
q:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	A = a0
	goto r
s:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		S = A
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
func Fn3435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ap, aq, ar, as, at, w, au, av, aw, k, c, K, ax, ay, az int32
	var aA, aB, aC, aD, h, aE, l, aF, aG, L, aH, n, N, o, aI, O int32
	var aJ, aK, aL, aM, aN, aO, aP, d, aQ, aR, aS, aT, aU, aV, aW, P int32
	var aX, aY, aZ, Q, p, a0, R, S, a1, a2, T, a3, a4, a5, a6, a7 int32
	var a8, U, a9, ba, bb, bc, bd, x, be, y, bf, f, i, bg, bh, bi int32
	var bj, bk, bl, bm, bn, q, bo, bp, bq, br, bs, bt, bu, bv, V, bw int32
	var bx, W, by, bz, bA, bB, bC, bD, X, bE, bF, bG, bH, bI, Y, Z int32
	var bJ, aa, g, j, bK, bL, ab, ac, bM, ad, z, bN, bO, bP, bQ, bR int32
	var A, bS, bT, bU, B, ae, af, bV, bW, bX, bY, bZ, b0, b1, ag, b2 int32
	var r, b3, e, b4, b5, b6, b7, b8, b9, ah, ca, cb, C, cc, ai, cd int32
	var D, ce, s, E, F, cf, aj, ak, cg, ch, ci, cj, ck, cl, cm, G int32
	var cn, co, cp, cq, cr, cs, H, al, ct, cu, am, cv, an, ao, t, u int32
	var v, cw, cx, cy, cz, cA, cB, I, cC, cD, cE int32
	J = 0
	ap = m.G1
	if ap == 2 {
		goto i
	}
	k = l0
	c = l1
	K = J
j:
	ax = m.G1
	if ax == 2 {
		goto k
	}
	h = J
l:
	aE = m.G1
	if aE != 0 {
		goto m
	}
	l = base.B2i32(c&255 == 14)
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	o = l
p:
	aI = m.G1
	O = 0
	if base.B2i32(aI == O)|base.B2i32(h == O) != 0 {
		goto q
	}
	y = c
r:
	bf = m.G1
	if bf == 0 {
		g = y
		j = o
		goto e
	}
	f = y
	i = o
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	aa = f
t:
	g = aa
	j = i
e:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto u
	}
	ab = base.B2i32(g != 2)
v:
	if ab != 0 {
		goto w
	}
	ac = 1
x:
	if ac != 0 {
		goto y
	}
z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	am = k
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = au
	c = aw
	K = av
	goto j
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = v
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = u
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	m.StepsLeft = b
	return 0
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto l
m:
	l = K
	goto n
o:
	if l != 0 {
		N = l
		goto D
	}
	aG = base.B2i32(c == 0)
	if c == 0 {
		f = c
		i = aG
		goto b
	}
	L = c & 3
	if L != 0 {
		f = c
		i = L
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aH&31 - 5
	switch n {
	case 0:
		g = c
		j = n
		goto e
	default:
		f = c
		i = n
		goto b
	case 15:
		N = n
	}
D:
	o = N
	goto p
q:
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	d = c
F:
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	P = 0
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	p = d
J:
	a0 = m.G1
	R = 0
	if base.B2i32(a0 == R)|base.B2i32(P == R) != 0 {
		goto K
	}
	T = p
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		t = c
		u = o
		v = 0
		goto a
	}
	y = x
	goto r
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	d = aP
	goto F
N:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + U
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = p
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + U
	x = 0
	goto c
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	P = aW
	goto H
I:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY&31 == 20 {
		aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
		x = aZ
		goto c
	}
f:
	if 43775 < uint32(d) {
		goto O
	}
	Q = 8
P:
	p = int32(uint32(d) >> (uint(Q) % 32))
	goto J
O:
	Q = 12
	goto P
K:
	S = 0
	m.StepsLeft = b - 1
	a1 = Fn4333(m, p, S)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	T = a1
	goto L
M:
	x = T
	goto c
s:
	bh = m.G1
	if bh == 2 {
		goto Q
	}
	q = f
R:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto S
	}
	V = 0
T:
	if base.B2i32(bo == 0)|base.B2i32(V == 0) != 0 {
		goto U
	}
	W = q
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = 1
	bJ = m.G1
	if bJ == Z {
		t = f
		u = i
		v = Z
		goto a
	}
	aa = Y
	goto t
Q:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	q = bn
	goto R
X:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + X
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + X
	Y = 0
	goto g
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	V = bv
	goto T
U:
	m.StepsLeft = b - 1
	bw = Fn2847(m, q, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto X
	}
	W = bw
	goto V
W:
	Y = W
	goto g
u:
	ab = j
	goto v
w:
	ac = bK
	goto x
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	goto z
Y:
	ad = 2
	z = 0
	bN = m.G1
	if bN == ad {
		goto ab
	}
	B = ad
	ae = z
	af = z
ac:
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	ag = z
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	E = ae
	F = af
ag:
	cf = m.G1
	aj = 0
	if base.B2i32(cf == aj)|base.B2i32(ag == aj) != 0 {
		goto ah
	}
h:
	cq = m.G1
	if cq == 1 {
		t = g
		u = j
		v = 2
		goto a
	}
	goto Z
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = bS
	ae = bT
	af = bU
	goto ac
ai:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	goto h
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ag = b1
	goto ae
af:
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	b3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	e = b3
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4 != 0 {
		goto ak
	}
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7&2147418113 == 1717960705 {
		goto am
	}
	ah = e + 28
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(ah) < uint32(ca+cb<<2) {
		e = ah
		goto aj
	}
	s = 0
d:
	E = s
	F = r
	goto ag
an:
	C = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cc&2 != 0 {
		s = C
		goto d
	}
	ai = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	D = cd & -4
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ce&2 == 0 {
		ai = D
		goto ao
	}
	s = D
	goto d
ak:
	b5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b5 != 0 {
		goto an
	}
	goto al
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	s = b9
	goto d
ah:
	ak = 1
	m.StepsLeft = b - 1
	Fn4951(m, F, E, ak, B)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == ak {
		goto ai
	}
	goto h
aa:
	m.StepsLeft = b
	return 0
A:
	H = 0
	al = 1
	m.StepsLeft = b - 1
	ct = Fn3394(m, k, g, H, H, al, H)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == al {
		t = g
		u = j
		v = 3
		goto a
	}
	am = ct
	goto B
C:
	an = 0
	if an <= am {
		goto ap
	}
	ao = an
aq:
	m.StepsLeft = b
	return ao
ap:
	ao = 6
	goto aq
}
func Fn3467(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ah, ai, aj, ak, al, w, am, an, ao, c, N, d, ap, aq, ar int32
	var as, at, au, av, k, aw, ax, l, ay, e, az, aA, aB, n, aC, aD int32
	var aE, o, f, g, aF, O, aG, aH, aI, aJ, aK, x, aL, aM, aN, p int32
	var y, q, aO, aP, aQ, aR, aS, aT, aU, z, aV, P, aW, aX, r, aY int32
	var Q, aZ, a0, R, S, a1, a2, a3, a4, a5, a6, A, a7, a8, a9, T int32
	var ba, s, bb, h, i, j, bc, t, bd, be, bf, bg, bh, B, bi, bj int32
	var bk, u, C, U, bl, bm, bn, bo, bp, bq, br, V, bs, bt, D, bu int32
	var W, X, bv, bw, Y, bx, by, bz, bA, bB, bC, bD, E, bE, bF, bG int32
	var Z, aa, bH, ab, F, ac, ad, bI, ae, af, ag, bJ, bK, G, bL, bM int32
	var bN, H, I, J, K, bO, bP, bQ, bR, bS, bT, L, bU, bV, bW int32
	v = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	c = l0
	N = v
	d = v
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	k = v
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	l = N
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	e = l
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	o = c
	f = e
	g = d
o:
	aF = m.G1
	O = 0
	if base.B2i32(aF == O)|base.B2i32(k == O) != 0 {
		goto p
	}
	s = o
q:
	bb = m.G1
	if base.B2i32(bb == 0)&base.B2i32(s != 2) != 0 {
		F = s
		ac = f
		ad = g
		goto r
	}
	h = s
	i = f
	j = g
a:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	ab = h
t:
	F = ab
	ac = i
	ad = j
r:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	ae = F
	af = ac
	ag = ad
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	G = ae
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = am
	N = ao
	d = an
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = K
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	m.StepsLeft = b
	return 0
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	k = av
	goto i
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = base.B2i32(ax == 0)
	goto k
l:
	if l != 0 {
		ae = c
		af = l
		ag = d
		goto v
	}
	e = base.B2i32(c == 2)
	goto m
n:
	if e != 0 {
		h = c
		i = e
		j = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aA <= 0 {
		h = c
		i = e
		j = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = *(*int32)(unsafe.Add(a, uint32(aB)))
	if n == -1 {
		h = c
		i = n
		j = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	o = aE - n
	f = n
	g = aC
	goto o
p:
	aG = m.G1
	if aG == 2 {
		goto B
	}
	p = g
	y = f
	q = o
C:
	aO = m.G1
	if aO == 2 {
		goto D
	}
	z = 0
E:
	aV = m.G1
	P = 0
	if base.B2i32(aV == P)|base.B2i32(z == P) != 0 {
		goto F
	}
	r = q
G:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(z == 1) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		H = o
		I = f
		J = g
		K = 0
		goto b
	}
	s = T
	goto q
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	p = aL
	y = aM
	q = aN
	goto C
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	T = 0
	goto c
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	z = aU
	goto E
F:
	m.StepsLeft = b - 1
	aW = Fn4066(m, p, y, q)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		R = q
		S = 0
		goto d
	}
	r = aW
	goto G
H:
	m.StepsLeft = b - 1
	Fn4052(m, r, p)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aZ = m.G1
	if aZ == Q {
		R = r
		S = Q
		goto d
	}
	goto I
J:
	T = r
	goto c
s:
	t = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	u = t
	C = t
	U = t
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	V = t
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	D = U
P:
	bu = m.G1
	W = 0
	if base.B2i32(bu == W)|base.B2i32(V == W) != 0 {
		goto Q
	}
	Y = u
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bH = m.G1
	if bH == aa {
		H = h
		I = i
		J = j
		K = aa
		goto b
	}
	ab = Z
	goto t
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	u = bi
	C = bj
	U = bk
	goto L
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = X
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	Z = 0
	goto e
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	V = br
	goto N
O:
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	D = bt
	goto P
Q:
	X = 0
	m.StepsLeft = b - 1
	bv = Fn4007(m, D, u, C, X)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto T
	}
	Y = bv
	goto R
S:
	Z = Y
	goto e
u:
	m.StepsLeft = b
	return F
w:
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	G = bK
	goto x
y:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		H = G
		I = af
		J = ag
		K = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, bi, B, h, bj, G, n, af, ag, bk, p, bl, C, i, bm, H int32
	var I, ah, ai, bn, q, bo, aj, bp, ak, al, am, J, an, bq, r, ao int32
	var ap, br, aq, bs, ar, as, bt, K, at, L, bu, bv, bw, c, bx, au int32
	var by, av, aw, ax, N, ay, bz, s, bA, D, j, bB, O, P, az, aA int32
	var bC, t, bD, aB, bE, aC, aD, aE, Q, aF, bF, u, aG, aH, bG, aI int32
	var bH, aJ, aK, bI, R, aL, S, bJ, bK, bL, d, aM, aN, bM, v, bN int32
	var E, k, bO, T, U, aO, aP, bP, w, bQ, aQ, bR, aR, aS, aT, V int32
	var aU, bS, x, aV, aW, bT, aX, bU, aY, aZ, bV, W, a0, X, bW, bX int32
	var bY, e, bZ, a1, a2, b0, Y, a3, Z, a4, b1, y, b2, F, l, b3 int32
	var aa, ab, a5, a6, b4, z, b5, a7, b6, a8, a9, ba, ac, bb, b7, A int32
	var bc, bd, b8, be, b9, bf, bg, ca, ad, bh, ae, cb, cc, cd, f, ce int32
	var g int32
	o = 0
	bi = m.G0
	B = bi - 16
	m.G0 = B
	h = l0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(h)))
	switch bj - 5 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		a2 = 20
		goto f
	default:
		g = o
	}
a:
	m.G0 = B + 16
	m.StepsLeft = a
	return g
m:
	Y = *(*int32)(unsafe.Add(b, uint32(h+4)))
	if Y&16 != 0 {
		g = o
		goto a
	}
	if Y&8 != 0 {
		goto q
	}
	Z = h + 4
	a4 = 16
	*(*int32)(unsafe.Add(b, uint32(Z))) = Y | a4
	b1 = *(*int32)(unsafe.Add(b, uint32(h+24)))
	y = 0
	b2 = m.G0
	F = b2 - a4
	m.G0 = F
	l = b1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(l)))
	switch b3 - 5 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		bg = 20
		goto g
	default:
		f = y
	}
b:
	m.G0 = F + 16
	ce = *(*int32)(unsafe.Add(b, uint32(Z)))
	*(*int32)(unsafe.Add(b, uint32(Z))) = ce & -17
	g = f
	goto a
f:
	b0 = *(*int32)(unsafe.Add(b, uint32(h+a2)))
	h = b0
	goto k
n:
	a1 = *(*int32)(unsafe.Add(b, uint32(h+4)))
	if base.I32_popcnt(a1) != 1 {
		g = o
		goto a
	}
	if 3 < uint32(base.I32_ctz(a1)-10) {
		g = o
		goto a
	}
	a2 = 8
	goto f
l:
	bM = *(*int32)(unsafe.Add(b, uint32(h+8)))
	v = 0
	bN = m.G0
	E = bN - 16
	m.G0 = E
	k = bM
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = *(*int32)(unsafe.Add(b, uint32(k)))
	switch bO - 5 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		aZ = 20
		goto h
	default:
		e = v
	}
c:
	m.G0 = E + 16
	if e != 1 {
		g = e
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(h+12)))
	g = base.B2i32(bZ != 0)
	goto a
p:
	N = h
	ay = 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(N+4)))
	s = 0
	bA = m.G0
	D = bA - 16
	m.G0 = D
	j = bz
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = *(*int32)(unsafe.Add(b, uint32(j)))
	switch bB - 5 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		aK = 20
		goto i
	default:
		d = s
	}
d:
	m.G0 = D + 16
	if d < 0 {
		goto K
	}
	if d == 2 {
		goto L
	}
	aM = d & ay
	aN = *(*int32)(unsafe.Add(b, uint32(N+8)))
	if aN != 0 {
		N = aN
		ay = aM
		goto D
	}
	g = aM
	goto a
o:
	G = h
	n = l2
	af = o
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = G + 4
	bk = *(*int32)(unsafe.Add(b, uint32(ag)))
	p = 0
	bl = m.G0
	C = bl - 16
	m.G0 = C
	i = bk
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = *(*int32)(unsafe.Add(b, uint32(i)))
	switch bm - 5 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		as = 20
		goto j
	default:
		c = p
	}
e:
	m.G0 = C + 16
	if c < 0 {
		goto T
	}
	if c == 2 {
		goto U
	}
	if n != 0 {
		goto V
	}
	av = 0
W:
	aw = c | af
	ax = *(*int32)(unsafe.Add(b, uint32(G+8)))
	if ax != 0 {
		G = ax
		n = av
		af = aw
		goto M
	}
	g = aw
	goto a
P:
	K = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if K&16 != 0 {
		c = p
		goto e
	}
	if K&8 != 0 {
		goto X
	}
	L = i + 4
	*(*int32)(unsafe.Add(b, uint32(L))) = K | 16
	bu = *(*int32)(unsafe.Add(b, uint32(i+24)))
	m.StepsLeft = a - 1
	bv = Fn3506(m, bu, l1, n)
	b = m.M
	a = m.StepsLeft
	bw = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*int32)(unsafe.Add(b, uint32(L))) = bw & -17
	c = bv
	goto e
j:
	bt = *(*int32)(unsafe.Add(b, uint32(i+as)))
	i = bt
	goto N
Q:
	ar = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if base.I32_popcnt(ar) != 1 {
		c = p
		goto e
	}
	if 3 < uint32(base.I32_ctz(ar)-10) {
		c = p
		goto e
	}
	as = 8
	goto j
O:
	br = *(*int32)(unsafe.Add(b, uint32(i+8)))
	m.StepsLeft = a - 1
	aq = Fn3506(m, br, l1, n)
	b = m.M
	a = m.StepsLeft
	if aq != 1 {
		c = aq
		goto e
	}
	bs = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = base.B2i32(bs != 0)
	goto e
S:
	J = i
	an = 1
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = *(*int32)(unsafe.Add(b, uint32(J+4)))
	m.StepsLeft = a - 1
	r = Fn3506(m, bq, l1, n)
	b = m.M
	a = m.StepsLeft
	if r < 0 {
		goto Z
	}
	if r == 2 {
		goto aa
	}
	ao = r & an
	ap = *(*int32)(unsafe.Add(b, uint32(J+8)))
	if ap != 0 {
		J = ap
		an = ao
		goto Y
	}
	c = ao
	goto e
R:
	H = i
	I = n
	ah = p
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = H + 4
	bn = *(*int32)(unsafe.Add(b, uint32(ai)))
	m.StepsLeft = a - 1
	q = Fn3506(m, bn, l1, I)
	b = m.M
	a = m.StepsLeft
	if q < 0 {
		goto ac
	}
	if q == 2 {
		goto ad
	}
	if I != 0 {
		goto ae
	}
	ak = 0
af:
	al = q | ah
	am = *(*int32)(unsafe.Add(b, uint32(H+8)))
	if am != 0 {
		H = am
		I = ak
		ah = al
		goto ab
	}
	c = al
	goto e
ac:
	c = q
	goto e
ad:
	c = q
	goto e
ae:
	bo = *(*int32)(unsafe.Add(b, uint32(ai)))
	m.StepsLeft = a - 1
	aj = Fn3512(m, bo, C+12, l1)
	b = m.M
	a = m.StepsLeft
	if aj != 0 {
		c = aj
		goto e
	}
	bp = *(*int32)(unsafe.Add(b, uint32(C)+12))
	ak = base.B2i32(bp == 0)
	goto af
Z:
	c = r
	goto e
aa:
	c = r
	goto e
X:
	if n != 0 {
		goto ag
	}
	at = 1
ah:
	c = at
	goto e
ag:
	at = 2
	goto ah
T:
	g = c
	goto a
U:
	g = c
	goto a
V:
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	m.StepsLeft = a - 1
	au = Fn3512(m, bx, B+12, l1)
	b = m.M
	a = m.StepsLeft
	if au != 0 {
		g = au
		goto a
	}
	by = *(*int32)(unsafe.Add(b, uint32(B)+12))
	av = base.B2i32(by == 0)
	goto W
G:
	R = *(*int32)(unsafe.Add(b, uint32(j+4)))
	if R&16 != 0 {
		d = s
		goto d
	}
	if R&8 != 0 {
		goto ai
	}
	S = j + 4
	*(*int32)(unsafe.Add(b, uint32(S))) = R | 16
	bJ = *(*int32)(unsafe.Add(b, uint32(j+24)))
	m.StepsLeft = a - 1
	bK = Fn3506(m, bJ, l1, l2)
	b = m.M
	a = m.StepsLeft
	bL = *(*int32)(unsafe.Add(b, uint32(S)))
	*(*int32)(unsafe.Add(b, uint32(S))) = bL & -17
	d = bK
	goto d
i:
	bI = *(*int32)(unsafe.Add(b, uint32(j+aK)))
	j = bI
	goto E
H:
	aJ = *(*int32)(unsafe.Add(b, uint32(j+4)))
	if base.I32_popcnt(aJ) != 1 {
		d = s
		goto d
	}
	if 3 < uint32(base.I32_ctz(aJ)-10) {
		d = s
		goto d
	}
	aK = 8
	goto i
F:
	bG = *(*int32)(unsafe.Add(b, uint32(j+8)))
	m.StepsLeft = a - 1
	aI = Fn3506(m, bG, l1, l2)
	b = m.M
	a = m.StepsLeft
	if aI != 1 {
		d = aI
		goto d
	}
	bH = *(*int32)(unsafe.Add(b, uint32(j+12)))
	d = base.B2i32(bH != 0)
	goto d
J:
	Q = j
	aF = 1
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = *(*int32)(unsafe.Add(b, uint32(Q+4)))
	m.StepsLeft = a - 1
	u = Fn3506(m, bF, l1, l2)
	b = m.M
	a = m.StepsLeft
	if u < 0 {
		goto ak
	}
	if u == 2 {
		goto al
	}
	aG = u & aF
	aH = *(*int32)(unsafe.Add(b, uint32(Q+8)))
	if aH != 0 {
		Q = aH
		aF = aG
		goto aj
	}
	d = aG
	goto d
I:
	O = j
	P = l2
	az = s
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = O + 4
	bC = *(*int32)(unsafe.Add(b, uint32(aA)))
	m.StepsLeft = a - 1
	t = Fn3506(m, bC, l1, P)
	b = m.M
	a = m.StepsLeft
	if t < 0 {
		goto an
	}
	if t == 2 {
		goto ao
	}
	if P != 0 {
		goto ap
	}
	aC = 0
aq:
	aD = t | az
	aE = *(*int32)(unsafe.Add(b, uint32(O+8)))
	if aE != 0 {
		O = aE
		P = aC
		az = aD
		goto am
	}
	d = aD
	goto d
an:
	d = t
	goto d
ao:
	d = t
	goto d
ap:
	bD = *(*int32)(unsafe.Add(b, uint32(aA)))
	m.StepsLeft = a - 1
	aB = Fn3512(m, bD, D+12, l1)
	b = m.M
	a = m.StepsLeft
	if aB != 0 {
		d = aB
		goto d
	}
	bE = *(*int32)(unsafe.Add(b, uint32(D)+12))
	aC = base.B2i32(bE == 0)
	goto aq
ak:
	d = u
	goto d
al:
	d = u
	goto d
ai:
	if l2 != 0 {
		goto ar
	}
	aL = 1
as:
	d = aL
	goto d
ar:
	aL = 2
	goto as
K:
	g = d
	goto a
L:
	g = d
	goto a
z:
	W = *(*int32)(unsafe.Add(b, uint32(k+4)))
	if W&16 != 0 {
		e = v
		goto c
	}
	if W&8 != 0 {
		goto at
	}
	X = k + 4
	*(*int32)(unsafe.Add(b, uint32(X))) = W | 16
	bW = *(*int32)(unsafe.Add(b, uint32(k+24)))
	m.StepsLeft = a - 1
	bX = Fn3506(m, bW, l1, l2)
	b = m.M
	a = m.StepsLeft
	bY = *(*int32)(unsafe.Add(b, uint32(X)))
	*(*int32)(unsafe.Add(b, uint32(X))) = bY & -17
	e = bX
	goto c
h:
	bV = *(*int32)(unsafe.Add(b, uint32(k+aZ)))
	k = bV
	goto x
A:
	aY = *(*int32)(unsafe.Add(b, uint32(k+4)))
	if base.I32_popcnt(aY) != 1 {
		e = v
		goto c
	}
	if 3 < uint32(base.I32_ctz(aY)-10) {
		e = v
		goto c
	}
	aZ = 8
	goto h
y:
	bT = *(*int32)(unsafe.Add(b, uint32(k+8)))
	m.StepsLeft = a - 1
	aX = Fn3506(m, bT, l1, l2)
	b = m.M
	a = m.StepsLeft
	if aX != 1 {
		e = aX
		goto c
	}
	bU = *(*int32)(unsafe.Add(b, uint32(k+12)))
	e = base.B2i32(bU != 0)
	goto c
C:
	V = k
	aU = 1
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = *(*int32)(unsafe.Add(b, uint32(V+4)))
	m.StepsLeft = a - 1
	x = Fn3506(m, bS, l1, l2)
	b = m.M
	a = m.StepsLeft
	if x < 0 {
		goto av
	}
	if x == 2 {
		goto aw
	}
	aV = x & aU
	aW = *(*int32)(unsafe.Add(b, uint32(V+8)))
	if aW != 0 {
		V = aW
		aU = aV
		goto au
	}
	e = aV
	goto c
B:
	T = k
	U = l2
	aO = v
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = T + 4
	bP = *(*int32)(unsafe.Add(b, uint32(aP)))
	m.StepsLeft = a - 1
	w = Fn3506(m, bP, l1, U)
	b = m.M
	a = m.StepsLeft
	if w < 0 {
		goto ay
	}
	if w == 2 {
		goto az
	}
	if U != 0 {
		goto aA
	}
	aR = 0
aB:
	aS = w | aO
	aT = *(*int32)(unsafe.Add(b, uint32(T+8)))
	if aT != 0 {
		T = aT
		U = aR
		aO = aS
		goto ax
	}
	e = aS
	goto c
ay:
	e = w
	goto c
az:
	e = w
	goto c
aA:
	bQ = *(*int32)(unsafe.Add(b, uint32(aP)))
	m.StepsLeft = a - 1
	aQ = Fn3512(m, bQ, E+12, l1)
	b = m.M
	a = m.StepsLeft
	if aQ != 0 {
		e = aQ
		goto c
	}
	bR = *(*int32)(unsafe.Add(b, uint32(E)+12))
	aR = base.B2i32(bR == 0)
	goto aB
av:
	e = x
	goto c
aw:
	e = x
	goto c
at:
	if l2 != 0 {
		goto aC
	}
	a0 = 1
aD:
	e = a0
	goto c
aC:
	a0 = 2
	goto aD
q:
	if l2 != 0 {
		goto aE
	}
	a3 = 1
aF:
	g = a3
	goto a
aE:
	a3 = 2
	goto aF
t:
	ad = *(*int32)(unsafe.Add(b, uint32(l+4)))
	if ad&16 != 0 {
		f = y
		goto b
	}
	if ad&8 != 0 {
		goto aG
	}
	ae = l + 4
	*(*int32)(unsafe.Add(b, uint32(ae))) = ad | 16
	cb = *(*int32)(unsafe.Add(b, uint32(l+24)))
	m.StepsLeft = a - 1
	cc = Fn3506(m, cb, l1, l2)
	b = m.M
	a = m.StepsLeft
	cd = *(*int32)(unsafe.Add(b, uint32(ae)))
	*(*int32)(unsafe.Add(b, uint32(ae))) = cd & -17
	f = cc
	goto b
g:
	ca = *(*int32)(unsafe.Add(b, uint32(l+bg)))
	l = ca
	goto r
u:
	bf = *(*int32)(unsafe.Add(b, uint32(l+4)))
	if base.I32_popcnt(bf) != 1 {
		f = y
		goto b
	}
	if 3 < uint32(base.I32_ctz(bf)-10) {
		f = y
		goto b
	}
	bg = 8
	goto g
s:
	b8 = *(*int32)(unsafe.Add(b, uint32(l+8)))
	m.StepsLeft = a - 1
	be = Fn3506(m, b8, l1, l2)
	b = m.M
	a = m.StepsLeft
	if be != 1 {
		f = be
		goto b
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(l+12)))
	f = base.B2i32(b9 != 0)
	goto b
w:
	ac = l
	bb = 1
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(ac+4)))
	m.StepsLeft = a - 1
	A = Fn3506(m, b7, l1, l2)
	b = m.M
	a = m.StepsLeft
	if A < 0 {
		goto aI
	}
	if A == 2 {
		goto aJ
	}
	bc = A & bb
	bd = *(*int32)(unsafe.Add(b, uint32(ac+8)))
	if bd != 0 {
		ac = bd
		bb = bc
		goto aH
	}
	f = bc
	goto b
v:
	aa = l
	ab = l2
	a5 = y
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = aa + 4
	b4 = *(*int32)(unsafe.Add(b, uint32(a6)))
	m.StepsLeft = a - 1
	z = Fn3506(m, b4, l1, ab)
	b = m.M
	a = m.StepsLeft
	if z < 0 {
		goto aL
	}
	if z == 2 {
		goto aM
	}
	if ab != 0 {
		goto aN
	}
	a8 = 0
aO:
	a9 = z | a5
	ba = *(*int32)(unsafe.Add(b, uint32(aa+8)))
	if ba != 0 {
		aa = ba
		ab = a8
		a5 = a9
		goto aK
	}
	f = a9
	goto b
aL:
	f = z
	goto b
aM:
	f = z
	goto b
aN:
	b5 = *(*int32)(unsafe.Add(b, uint32(a6)))
	m.StepsLeft = a - 1
	a7 = Fn3512(m, b5, F+12, l1)
	b = m.M
	a = m.StepsLeft
	if a7 != 0 {
		f = a7
		goto b
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(F)+12))
	a8 = base.B2i32(b6 == 0)
	goto aO
aI:
	f = A
	goto b
aJ:
	f = A
	goto b
aG:
	if l2 != 0 {
		goto aP
	}
	bh = 1
aQ:
	f = bh
	goto b
aP:
	bh = 2
	goto aQ
}
func Fn3622(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, B, C, D, E, F, e, G, H, I, J, f, d, p, j, K int32
	var L, N, O, P, Q, R, k, S, T, q, b, U, r, V, W, l int32
	var X, s, n, t, Y, Z, u, o, g, aa, ab, v, ac, w, ad, x int32
	var y, z, A, ae, af, ag, ah, ai, aj, h, ak, al, am int32
	i = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	d = l1
	p = i
	j = i
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	k = i
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	b = p
g:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(k == r) != 0 {
		goto h
	}
	l = j
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	o = f
	g = d
k:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	w = g
m:
	ad = m.G1
	if ad == 0 {
		goto n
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
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = G
	d = J
	p = H
	j = I
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = c
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto e
f:
	T = m.G0
	q = T - 96
	m.G0 = q
	b = q
	goto g
h:
	m.StepsLeft = c - 1
	V = Fn3619(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		x = f
		y = d
		z = j
		A = 0
		goto a
	}
	l = V
	goto i
j:
	s = b + 4
	n = 0
	base.MemoryFill(m, s, n, int32(72))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 30
	t = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+516)))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	u = b + 76
	o = u
	g = u
	goto k
l:
	m.StepsLeft = c - 1
	ab = Fn1161(m, 2281, o, 2282, g)
	a = m.M
	c = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		x = o
		y = g
		z = l
		A = v
		goto a
	}
	w = ab
	goto m
n:
	m.G0 = b + 96
	m.StepsLeft = c
	return w
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(g+172)))
	h = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn2626(m, h, 20, 40)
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
	r = g + 176
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = e
	return b
}
func Fn3681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, an, ao, ap, aq, ar, g, as, at, au, av, aw, ax, f, o, y int32
	var R, p, q, ay, az, aA, aB, aC, aD, aE, r, aF, aG, S, l, aH int32
	var T, aI, aJ, s, aK, t, aL, h, aM, i, aN, aO, aP, aQ, aR, d int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, c, n, z, u, A, U, V int32
	var W, B, a1, a2, a3, a4, a5, a6, a7, C, a8, a9, X, ba, bb, bc int32
	var Y, Z, bd, be, v, w, D, E, bf, aa, bg, bh, ab, bi, ac, bj int32
	var ad, bk, bl, bm, x, F, G, H, bn, bo, ae, bp, af, bq, ag, ah int32
	var ai, aj, ak, br, bs, bt, bu, bv, bw, e, bx, by, bz, al, bA, bB int32
	var am, bC, bD, bE, I, J, K, bF, bG, bH, L, N, O, P, Q, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ int32
	k = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	o = l1
	y = k
	R = k
	p = k
	q = k
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	r = k
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	l = R
j:
	aH = m.G1
	T = 0
	if base.B2i32(aH == T)|base.B2i32(r == T) != 0 {
		goto k
	}
	s = o
l:
	aK = m.G1
	if aK != 0 {
		goto m
	}
	t = base.B2i32(s == 0)
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	h = s
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	I = t
	J = p
	K = q
t:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
a:
	bH = m.G1
	if bH == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = as
	o = ax
	y = at
	R = au
	p = av
	q = aw
	goto f
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = P
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = aE
	goto h
i:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	l = S
	goto j
k:
	m.StepsLeft = b - 1
	aI = Fn3782(m, f, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		L = o
		N = y
		O = p
		P = q
		Q = 0
		goto b
	}
	s = aI
	goto l
m:
	t = y
	goto n
o:
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16819606
	h = s + 4
	goto p
q:
	i = 0
	aN = m.G1
	if aN == 2 {
		goto x
	}
	c = f
	n = h
	z = 16804314
	u = l
	A = i
	U = i
	V = i
	W = i
	B = i
y:
	a1 = m.G1
	if a1 == 2 {
		goto z
	}
	C = i
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	v = n
	w = U
	D = V
	E = W
C:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(C == aa) != 0 {
		goto D
	}
	ab = v
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	x = c
	F = ab
	G = A
	H = B
G:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(C == 1) != 0 {
		goto H
	}
	af = x
I:
	bq = m.G1
	if bq == 0 {
		goto J
	}
c:
	al = 1
	bA = m.G1
	if bA == al {
		L = h
		N = t
		O = p
		P = q
		Q = al
		goto b
	}
	goto r
x:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aS
	n = a0
	z = aT
	u = aU
	A = aV
	U = aW
	V = aX
	W = aY
	B = aZ
	goto y
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ak
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 36
	goto c
z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	C = a7
	goto A
B:
	a9 = m.G0
	X = a9 - 16
	m.G0 = X
	if n != 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Y = bb - bc
	Z = c + 116
L:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	be = *(*int32)(unsafe.Add(a, uint32(c+148)))
	v = be
	w = X
	D = Y
	E = bd
	goto C
K:
	ba = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Y = ba
	Z = n + 8
	goto L
D:
	m.StepsLeft = b - 1
	bg = Fn1903(m, v)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ag = c
		ah = v
		ai = A
		aj = B
		ak = 0
		goto d
	}
	ab = bg
	goto E
F:
	ac = c + 208
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj | 512
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	ad = c + 212
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+128)))
	x = bm
	F = ad
	G = bk
	H = bl
	goto G
H:
	m.StepsLeft = b - 1
	bo = Fn1015(m, G, H, E, D, x, z, u)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bp = m.G1
	if bp == ae {
		ag = x
		ah = F
		ai = G
		aj = H
		ak = ae
		goto d
	}
	af = bo
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	m.G0 = w + 16
	goto c
s:
	am = *(*int32)(unsafe.Add(a, uint32(f+116)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != bC {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(f+212)))
	I = am
	J = bE
	K = bD
	goto t
u:
	m.StepsLeft = b - 1
	Fn3778(m, f, J, h, I, K)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		L = h
		N = I
		O = J
		P = K
		Q = 2
		goto b
	}
	goto a
v:
	m.G0 = l + 16
	goto w
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, aj, ak, al, am, an, l, ao, ap, aq, ar, h, i, j, H, as int32
	var at, au, av, aw, ax, ay, u, az, n, aA, I, J, v, aB, K, g int32
	var aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP, c int32
	var k, w, o, x, L, N, O, y, aQ, aR, aS, aT, aU, aV, aW, z int32
	var aX, aY, P, aZ, a0, a1, Q, R, a2, a3, p, q, A, B, a4, S int32
	var a5, a6, T, a7, U, a8, V, a9, ba, bb, r, C, D, E, bc, bd int32
	var W, be, X, bf, Y, Z, aa, ab, ac, bg, bh, bi, bj, bk, bl, f int32
	var bm, bn, bo, bp, F, bq, br, s, bs, bt, ad, bu, b, bv, ae, af int32
	var bw, bx, ag, ah, by, bz, bA, bB, bC, bD, t, bE, bF, bG int32
	var ai, bH, bI int64
	G = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	h = l0
	i = l1
	j = l2
	H = G
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	u = G
h:
	az = m.G1
	if az != 0 {
		goto i
	}
	n = base.B2i32(i == 0)
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	v = n
l:
	aB = m.G1
	K = 0
	if base.B2i32(aB == K)|base.B2i32(u == K) != 0 {
		goto m
	}
n:
	F = v
a:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	s = F
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
	b = s
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = ao
	i = ap
	j = aq
	H = ar
	goto f
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	m.StepsLeft = d
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = ay
	goto h
i:
	n = H
	goto j
k:
	if n != 0 {
		F = n
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = base.B2i32(I&32512 != 20224)
	if I&32512 != 20224 {
		F = J
		goto a
	}
	v = J
	goto l
m:
	g = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	c = h
	k = g
	w = 16821025
	o = g
	x = g
	L = g
	N = g
	O = g
	y = g
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	z = g
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	p = k
	q = L
	A = N
	B = O
y:
	a4 = m.G1
	S = 0
	if base.B2i32(a4 == S)|base.B2i32(z == S) != 0 {
		goto z
	}
	T = p
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	r = c
	C = T
	D = x
	E = y
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
	X = r
E:
	bf = m.G1
	if bf == 0 {
		goto F
	}
c:
	bp = m.G1
	if bp == 1 {
		ag = v
		ah = 0
		goto b
	}
	goto n
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 36
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aH
	k = aP
	w = aI
	o = aJ
	x = aK
	L = aL
	N = aM
	O = aN
	y = aO
	goto u
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ab
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 36
	goto c
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto w
x:
	aY = m.G0
	P = aY - 16
	m.G0 = P
	if k != 0 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Q = a0 - a1
	R = c + 116
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c+148)))
	p = a3
	q = P
	A = Q
	B = a2
	goto y
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Q = aZ
	R = k + 8
	goto H
z:
	m.StepsLeft = d - 1
	a5 = Fn1903(m, p)
	a = m.M
	d = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		Y = c
		Z = p
		aa = x
		ab = y
		ac = 0
		goto d
	}
	T = a5
	goto A
B:
	U = c + 208
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 | 512
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	V = c + 212
	a9 = *(*int32)(unsafe.Add(a, uint32(V)))
	ba = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+128)))
	r = bb
	C = V
	D = a9
	E = ba
	goto C
D:
	m.StepsLeft = d - 1
	bd = Fn1015(m, D, E, B, A, r, w, o)
	a = m.M
	d = m.StepsLeft
	W = 1
	be = m.G1
	if be == W {
		Y = r
		Z = C
		aa = D
		ab = E
		ac = W
		goto d
	}
	X = bd
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	m.G0 = q + 16
	goto c
o:
	br = *(*int32)(unsafe.Add(a, uint32(h+172)))
	s = br
	goto p
q:
	m.StepsLeft = d - 1
	bt = Fn2626(m, s, 47, 28)
	a = m.M
	d = m.StepsLeft
	ad = 1
	bu = m.G1
	if bu == ad {
		ag = s
		ah = ad
		goto b
	}
	b = bt
	goto r
s:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 12032
	bH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bI
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	ae = h + 176
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = af + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw&32767 | bx<<15
	m.StepsLeft = d
	return b
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, A, B, C, D, d, E, F, G, H, I, g, k, l, h, e int32
	var J, K, L, N, O, P, Q, n, R, S, i, q, o, T, r, U int32
	var V, p, W, X, j, Y, Z, s, aa, b, ab, t, u, ac, ad, v int32
	var w, x, ae, af, ag, ah, ai, aj, f, ak, al, am int32
	var y, an, ao int64
	z = m.G1
	if z == 2 {
		goto b
	}
	g = l0
	k = l1
	l = l2
	h = l3
	e = l4
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	n = 0
e:
	R = m.G1
	S = m.G1
	if S != 0 {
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
	T = m.G1
	if base.B2i32(T == o)|base.B2i32(n == o) != 0 {
		goto j
	}
	r = o
k:
	if r != 0 {
		goto l
	}
	p = h
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	j = i
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	b = j
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 20
	D = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = E
	k = F
	l = G
	h = H
	e = I
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 20
	m.StepsLeft = c
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	n = Q
	goto e
f:
	i = l
	goto g
h:
	q = R
	goto i
j:
	r = q
	goto k
l:
	m.StepsLeft = c - 1
	U = Fn4331(m, h)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		v = i
		w = h
		x = 0
		goto a
	}
	p = U
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(g+172)))
	j = X
	goto o
p:
	m.StepsLeft = c - 1
	Z = Fn2626(m, j, 103, 36)
	a = m.M
	c = m.StepsLeft
	s = 1
	aa = m.G1
	if aa == s {
		v = j
		w = p
		x = s
		goto a
	}
	b = Z
	goto q
r:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = y
	*(*int64)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	t = g + 176
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac&32767 | ad<<15
	m.StepsLeft = c
	return b
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, v, w, x, y, z, f, A, B, C, D, g, h, e, o, E int32
	var F, G, H, I, J, K, p, L, d, N, O, q, k, P, l, i int32
	var Q, r, R, S, b, T, s, t, U, V, W, X, Y, Z, aa, ab int32
	var j, ac, ad, ae int32
	var u, af, ag int64
	n = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
	h = l1
	e = l2
	o = n
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	p = n
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	l = h
	i = o
h:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(p == r) != 0 {
		goto i
	}
	b = i
j:
	T = m.G1
	if T == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = A
	h = B
	e = C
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
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	p = K
	goto f
g:
	if h != 0 {
		goto m
	}
n:
	k = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(g+172)))
	l = k
	i = P
	goto h
m:
	d = h
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	switch int32(uint32(N)>>8)&127 - 1 {
	case 0:
		goto p
	default:
		k = d
		goto a
	case 17:
		goto b
	}
q:
	goto n
b:
	q = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if q != 0 {
		d = q
		goto o
	}
	goto q
p:
	O = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if O != d {
		k = d
		goto a
	}
	goto b
i:
	m.StepsLeft = c - 1
	R = Fn2626(m, i, 99, 28)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto l
	}
	b = R
	goto j
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 25344
	af = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	s = g + 176
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = c
	return b
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, u, v, w, x, y, d, z, A, B, C, D, E, g, j, f int32
	var h, k, n, F, G, H, I, J, K, L, o, N, O, l, P, p int32
	var Q, R, b, S, q, r, T, U, s, V, W, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, af int32
	var t, ag, ah, ai, aj int64
	i = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	j = l1
	f = l2
	h = l3
	k = i
	n = i
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	o = i
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	l = n
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = k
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
	j = A
	f = B
	h = C
	k = D
	n = E
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 24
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
	O = *(*int32)(unsafe.Add(a, uint32(g+172)))
	l = O
	goto f
g:
	m.StepsLeft = c - 1
	Q = Fn2626(m, l, 79, 52)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 20224
	ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ah
	q = g + 176
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	s = b + 32
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = V & 254
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(W)
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aj
	m.StepsLeft = c
	return b
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, z, A, B, C, f, D, E, F, G, g, e, b, i, H, I int32
	var J, K, L, N, O, l, P, Q, R, n, o, S, d, p, q, T int32
	var r, j, s, U, V, k, W, t, X, u, v, Y, w, Z, aa, x int32
	var ab, ac, ad, ae, af, ag, ah, h, ai, aj, ak int32
	var al int64
	y = m.G1
	if y == 2 {
		goto b
	}
	g = l0
	e = l1
	b = l2
	i = l3
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	l = 0
e:
	P = m.G1
	if P == 0 {
		goto f
	}
g:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(l == w) != 0 {
		goto h
	}
	x = g
i:
	ab = m.G1
	if ab == 0 {
		goto j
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
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = D
	e = E
	b = F
	i = G
	goto c
k:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = c
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	l = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q&32512 != 11008 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	n = R & 32512
	if n == 19968 {
		goto l
	}
	d = e
	p = n
m:
	if p != 11008 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if q != 0 {
		goto n
	}
	r = d
o:
	j = 28
	s = d + j
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(b+j)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + V
	k = 32
	*(*int32)(unsafe.Add(a, uint32(r+k))) = b
	W = *(*int32)(unsafe.Add(a, uint32(d+k)))
	t = *(*int32)(unsafe.Add(a, uint32(b+k)))
	if t != 0 {
		goto p
	}
	u = b
q:
	*(*int32)(unsafe.Add(a, uint32(W+j))) = u
	v = 12
	al = *(*int64)(unsafe.Add(a, uint32(b+v)))
	*(*int64)(unsafe.Add(a, uint32(d+v))) = al
	m.StepsLeft = c
	return d
a:
	goto g
l:
	o = *(*int32)(unsafe.Add(a, uint32(e+24)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	d = o
	p = S & 32512
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(q+28)))
	r = T
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(t+28)))
	u = X
	goto q
h:
	m.StepsLeft = c - 1
	Z = Fn3790(m, g, e, b, i)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto k
	}
	x = Z
	goto i
j:
	m.StepsLeft = c
	return x
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, g, p, k, B int32
	var C, ak, al, am, an, ao, ap, aq, D, ar, E, as, l, q, at, F int32
	var au, G, H, av, aw, ax, ay, az, I, aA, aB, d, J, aC, aD, aE int32
	var aF, aG, aH, aI, n, aJ, o, aK, aL, aM, h, aN, K, aO, aP, i int32
	var aQ, r, s, aR, L, aS, aT, N, O, aU, aV, aW, t, u, v, aX int32
	var aY, aZ, a0, a1, a2, P, a3, a4, a5, Q, a6, c, a7, R, a8, S int32
	var a9, w, T, x, y, U, ba, V, z, A, W, X, Y, Z, bb, bc int32
	var bd, be, bf, bg, j, bh, bi, bj int32
	var bk int64
	e = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	g = l0
	p = l1
	k = l2
	B = e
	C = e
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	D = e
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	l = B
	q = C
h:
	at = m.G1
	if l != 0 {
		goto i
	}
	F = 1
j:
	if F != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = af
	p = aj
	k = ag
	B = ah
	C = ai
	goto d
m:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	m.StepsLeft = b
	return
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = aq
	goto f
g:
	E = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g+209))))
	l = base.B2i32(as&E == 0)
	q = E
	goto h
i:
	F = at
	goto j
k:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(D == G) != 0 {
		goto n
	}
	c = l
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
q:
	goto l
n:
	H = 0
	av = m.G1
	if av == 2 {
		goto r
	}
	d = 24
	J = H
s:
	aC = m.G1
	if aC == 2 {
		goto t
	}
	n = H
u:
	aJ = m.G1
	if aJ != 0 {
		goto v
	}
	o = base.B2i32(d < 0)
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	h = o
y:
	aN = m.G1
	K = 0
	if base.B2i32(aN == K)|base.B2i32(n == K) != 0 {
		goto z
	}
	i = d
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	r = i
	s = h
C:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	N = r
	O = s
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		goto m
	}
	c = Q
	goto o
r:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = aA
	J = aB
	goto s
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = v
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = t
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = u
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto b
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	n = aI
	goto u
v:
	o = J
	goto w
x:
	if o != 0 {
		r = d
		s = o
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+552)))
	h = aM
	goto y
z:
	m.StepsLeft = b - 1
	aO = Fn1430(m, h, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		t = d
		u = h
		v = 0
		goto a
	}
	i = aO
	goto A
B:
	if i == 0 {
		N = i
		O = h
		goto G
	}
	Q = i
	goto b
D:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	L = 1
	aS = m.G1
	if aS == L {
		t = r
		u = s
		v = L
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = N
		u = O
		v = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	R = g + 132
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if S <= 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+36)))
	w = a9
	T = S
	x = 1
	y = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if U == 9 {
		goto M
	}
	if U != 32 {
		goto N
	}
	V = y
O:
	z = V
	A = x + 1
P:
	W = 1
	X = T - W
	if X != 0 {
		w = w + W
		T = X
		x = A
		y = z
		goto L
	}
	Y = A
	Z = z
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	bk = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	goto q
K:
	Y = q
	Z = e
	goto Q
M:
	ba = base.I32_div_s(x-1, int32(8))
	z = y
	A = ba<<3 + 9
	goto P
N:
	V = 1
	goto O
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, w, x, y, z, A, c, B, C, D, E, F, G, H, g, j int32
	var k, h, l, f, o, I, J, K, L, N, O, P, p, Q, R, i int32
	var S, q, T, U, b, V, r, s, t, u, W, X, Y, Z, aa, ab int32
	var ac, ad, d, ae, af, ag int32
	var v, ah, ai int64
	n = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	h = l3
	l = l4
	f = l5
	o = n
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	p = n
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	i = o
f:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = i
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 28
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = B
	j = C
	k = D
	h = E
	l = F
	f = G
	o = H
	goto b
j:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 28
	m.StepsLeft = e
	return 0
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	p = P
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(g+172)))
	i = R
	goto f
g:
	m.StepsLeft = e - 1
	T = Fn2626(m, i, 105, 40)
	a = m.M
	e = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	b = T
	goto h
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26880
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l
	if h != 0 {
		goto k
	}
	r = -1
l:
	if k != 0 {
		goto m
	}
	s = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = s
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	t = g + 176
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	m.StepsLeft = e
	return b
k:
	r = h
	goto l
m:
	s = r
	goto n
}
func Fn3807(m *base.Module, l0 int32) int32 {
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+208))))
	if T&8 != 0 {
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
	W = Fn3806(m, b, e)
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
func Fn3830(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, as, at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, j, K int32
	var L, N, O, P, Q, aE, aF, aG, aH, aI, aJ, aK, v, aL, aM, R int32
	var aN, S, aO, T, aP, n, o, k, p, w, x, aQ, U, aR, aS, q int32
	var aT, y, aU, aV, V, z, aW, h, aX, aY, aZ, a0, a1, d, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, b, l, A, r, B, W, X, Y, C int32
	var bb, bc, bd, be, bf, bg, bh, D, bi, bj, Z, bk, bl, bm, aa, ab int32
	var bn, bo, s, t, E, F, bp, ac, bq, br, ad, bs, ae, bt, af, bu int32
	var bv, bw, u, G, H, I, bx, by, ag, bz, ah, bA, ai, aj, ak, al int32
	var am, bB, bC, bD, bE, bF, bG, e, bH, bI, bJ, an, bK, bL, J, bM int32
	var bN, bO, ao, ap, aq, ar, bP, bQ, bR, bS, bT, bU, i, bV, bW, bX int32
	f = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	j = l0
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	v = f
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	n = K
	o = L
	k = N
	p = O
	w = P
	x = Q
j:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(v == U) != 0 {
		goto k
	}
	q = n
l:
	aT = m.G1
	if aT != 0 {
		goto m
	}
	y = base.B2i32(0 < q)
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	z = p
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bL = m.G1
	if bL == 0 {
		goto a
	}
	J = z
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
a:
	bO = m.G1
	if bO == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ax
	K = aD
	L = ay
	N = az
	O = aA
	P = aB
	Q = aC
	goto f
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ar
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
	m.StepsLeft = c
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto h
i:
	aM = m.G0
	R = aM - 16
	m.G0 = R
	aN = *(*int32)(unsafe.Add(a, uint32(j+44)))
	S = j + 128
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	T = j + 40
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	n = aP - 1
	o = aN
	k = R
	p = T
	w = S
	x = aO
	goto j
k:
	m.StepsLeft = c - 1
	aR = Fn637(m, n, o, x)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ao = n
		ap = o
		aq = p
		ar = 0
		goto b
	}
	q = aR
	goto l
m:
	y = o
	goto n
o:
	if y != 0 {
		J = p
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	z = V
	goto p
q:
	h = 0
	aX = m.G1
	if aX == 2 {
		goto w
	}
	b = j
	l = h
	A = 16900201
	r = k
	B = h
	W = h
	X = h
	Y = h
	C = h
x:
	bb = m.G1
	if bb == 2 {
		goto y
	}
	D = h
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	s = l
	t = W
	E = X
	F = Y
B:
	bp = m.G1
	ac = 0
	if base.B2i32(bp == ac)|base.B2i32(D == ac) != 0 {
		goto C
	}
	ad = s
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	u = b
	G = ad
	H = B
	I = C
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(D == 1) != 0 {
		goto G
	}
	ah = u
H:
	bA = m.G1
	if bA == 0 {
		goto I
	}
c:
	an = 1
	bK = m.G1
	if bK == an {
		ao = q
		ap = y
		aq = z
		ar = an
		goto b
	}
	goto r
w:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 36
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = a2
	l = ba
	A = a3
	r = a4
	B = a5
	W = a6
	X = a7
	Y = a8
	C = a9
	goto x
d:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = am
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 36
	goto c
y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	D = bh
	goto z
A:
	bj = m.G0
	Z = bj - 16
	m.G0 = Z
	if l != 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aa = bl - bm
	ab = b + 116
K:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+148)))
	s = bo
	t = Z
	E = aa
	F = bn
	goto B
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aa = bk
	ab = l + 8
	goto K
C:
	m.StepsLeft = c - 1
	bq = Fn1903(m, s)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		ai = b
		aj = s
		ak = B
		al = C
		am = 0
		goto d
	}
	ad = bq
	goto D
E:
	ae = b + 208
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt | 512
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	af = b + 212
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+124)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+128)))
	u = bw
	G = af
	H = bu
	I = bv
	goto F
G:
	m.StepsLeft = c - 1
	by = Fn1015(m, H, I, F, E, u, A, r)
	a = m.M
	c = m.StepsLeft
	ag = 1
	bz = m.G1
	if bz == ag {
		ai = u
		aj = G
		ak = H
		al = I
		am = ag
		goto d
	}
	ah = by
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	m.G0 = t + 16
	goto c
t:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q + bN - 1
	goto a
u:
	m.G0 = k + 16
	goto v
}
func Fn3850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = w + 12
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if a0&32 != 0 {
		goto w
	}
	aa = Z
x:
	ab = w + 8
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
	if h == n {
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
	bt = Fn4066(m, C, S, D)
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
	Fn4052(m, E, C)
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
	bJ = Fn3653(m, F, V)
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
func Fn3950(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var l, n, o, A, p, B, q, d, C, e, j, f, D, k, E, r int32
	var F, G, g, s, t, u, b, H, I, J, K, h, v, i, w, L int32
	var x, y, z int32
	var N int64
	l = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if uint32(l) < uint32(n) {
		o = 28
		A = *(*int32)(unsafe.Add(a, uint32(l1+o)))
		p = l0 + 2
		B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		q = l0 + 16
		d = *(*int32)(unsafe.Add(a, uint32(q)))
		C = *(*int32)(unsafe.Add(a, uint32(l0+o)))
		e = 0
		j = l
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			f = A + j*12
			D = *(*int32)(unsafe.Add(a, uint32(f)))
			if D != -1 {
				k = C + e*12
				if f != k {
					E = *(*int32)(unsafe.Add(a, uint32(f)+8))
					*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
					N = *(*int64)(unsafe.Add(a, uint32(f)))
					*(*int64)(unsafe.Add(a, uint32(k))) = N
				} else {
				}
				if d == 0 {
				} else {
					r = -1
					F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
					G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
					g = *(*int32)(unsafe.Add(a, uint32(q)))
					s = *(*int32)(unsafe.Add(a, uint32(f)))
					t = s
					u = s
					for {
						c--
						if c < 0 {
							c = base.StepsOut(m, c)
						}
						b = t & int32(int64(r<<(uint(F)%32))^int64(r))
						switch G {
						case 0:
							H = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
							h = H
						case 1:
							I = int32(*(*uint16)(unsafe.Add(a, uint32(g+b<<1))))
							h = I
						case 2:
							J = *(*int32)(unsafe.Add(a, uint32(g+b<<2)))
							h = J
						default:
							K = *(*int32)(unsafe.Add(a, uint32(g+b<<2)))
							h = K
						}
						if 2 <= uint32(h) {
							v = int32(uint32(u) >> 11)
							t = v + b*5 + 1
							u = v
							continue
						}
						break
						break
					}
					i = e + 2
					switch B {
					case 0:
						*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(i)
					case 1:
						*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(i)
					case 2:
						*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = i
					default:
						*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = i
					}
				}
				w = l0 + 12
				L = *(*int32)(unsafe.Add(a, uint32(w)))
				x = 1
				*(*int32)(unsafe.Add(a, uint32(w))) = L + x
				y = e + x
			} else {
				y = e
			}
			z = j + 1
			if z != n {
				e = y
				j = z
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn4016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, e, R, S, T int32
	var U, aE, aF, aG, aH, aI, aJ, aK, p, aL, V, aM, aN, f, g, q int32
	var r, aO, W, aP, X, Y, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY int32
	var aZ, v, w, x, y, Z, a0, a1, a2, a3, a4, a5, a6, aa, a7, z int32
	var ab, a8, ac, ad, A, B, a9, ae, s, af, ba, bb, ag, bc, bd, be int32
	var bf, bg, bh, bi, i, bj, bk, bl, ah, bm, C, bn, j, bo, ai, bp int32
	var bq, br, bs, bt, k, bu, bv, bw, bx, by, D, E, F, G, aj, bz int32
	var bA, bB, bC, bD, bE, bF, ak, bG, H, al, bH, am, an, I, J, bI int32
	var ao, t, ap, bJ, bK, aq, bL, bM, bN, bO, bP, bQ, bR, l, bS, bT int32
	var bU, ar, as, bV, n, bW, u, K, bX, at, bY, bZ, L, b0, b1, N int32
	var O, P, Q, b2, b3, b4, b5, b6, b7, o, b8, b9, ca int32
	c = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	e = l0
	R = c
	S = c
	T = c
	U = c
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	p = c
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	f = R
	g = S
	q = T
	r = U
i:
	aO = m.G1
	if f != 0 {
		goto j
	}
	W = 1
k:
	if W != 0 {
		goto l
	}
	j = e
m:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	n = f
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	u = j
	K = g
q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 2) != 0 {
		goto r
	}
	L = u
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = az
	R = aD
	S = aA
	T = aB
	U = aC
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = r
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = b
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto g
h:
	V = e + 13
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = *(*int32)(unsafe.Add(a, _consts[27]))
	f = base.B2i32(base.B2i32(uint32(V) < 321) == 0)
	g = V
	q = aM
	r = aN
	goto i
j:
	W = aO
	goto k
l:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(p == X) != 0 {
		goto u
	}
	C = e
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	j = C
	goto m
u:
	Y = 0
	aQ = m.G1
	if aQ == 2 {
		goto x
	}
	v = q
	w = r
	x = 5
	y = g
	Z = Y
y:
	a0 = m.G1
	if a0 == 2 {
		goto z
	}
	aa = Y
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	A = v
	B = Z
C:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(aa == ae) != 0 {
		goto D
	}
	ag = A
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = m.G1
	if bm == 1 {
		N = e
		O = f
		P = g
		Q = 0
		goto a
	}
	C = ah
	goto v
x:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = aV
	w = aW
	x = aX
	y = aY
	Z = aZ
	goto y
G:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = s
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ah = 0
	goto b
z:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	aa = a6
	goto A
B:
	z = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if z != 0 {
		goto H
	}
	ac = z
	ad = 0
I:
	A = ac
	B = ad
	goto C
H:
	ab = z + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ab
	ad = a8
	goto I
D:
	s = 0
	af = 1
	m.StepsLeft = b - 1
	ba = Fn1438(m, B, w, x, s, s, s, af, y)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == af {
		goto G
	}
	ag = ba
	goto E
F:
	ah = ag
	goto b
w:
	m.StepsLeft = b
	return C
n:
	ai = 0
	bp = m.G1
	if bp == 2 {
		goto J
	}
	D = q
	E = r
	F = 8197
	G = 20
	aj = ai
K:
	bz = m.G1
	if bz == 2 {
		goto L
	}
	ak = ai
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	I = D
	J = aj
O:
	bI = m.G1
	ao = 0
	if base.B2i32(bI == ao)|base.B2i32(ak == ao) != 0 {
		goto P
	}
	aq = I
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 1
	bV = m.G1
	if bV == as {
		N = j
		O = f
		P = g
		Q = as
		goto a
	}
	n = ar
	goto o
J:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(k)+16))
	D = bu
	E = bv
	F = bw
	G = bx
	aj = by
	goto K
S:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = t
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	ar = 0
	goto c
L:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ak = bF
	goto M
N:
	H = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if H != 0 {
		goto T
	}
	am = H
	an = 0
U:
	I = am
	J = an
	goto O
T:
	al = H + 12
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	an = bH
	goto U
P:
	t = 0
	ap = 1
	m.StepsLeft = b - 1
	bJ = Fn1438(m, J, E, F, t, t, t, ap, G)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == ap {
		goto S
	}
	aq = bJ
	goto Q
R:
	ar = aq
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = j
	u = j + 1
	K = n + 12
	goto q
r:
	at = 1
	m.StepsLeft = b - 1
	bY = Fn1544(m, u, at)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == at {
		N = u
		O = n
		P = K
		Q = 2
		goto a
	}
	L = bY
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(b1)
	m.StepsLeft = b
	return n
}
func Fn4025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, as, at, au, av, o, aw, ax, ay, az, c, L, N, z, aA int32
	var aB, aC, aD, aE, aF, aG, f, aH, O, g, P, h, Q, R, S, aI int32
	var p, i, aJ, T, U, aK, aL, aM, aN, aO, j, aP, aQ, aR, aS, aT int32
	var A, B, C, D, V, aU, aV, aW, aX, aY, aZ, a0, W, a1, E, X int32
	var a2, Y, Z, F, G, a3, aa, q, ab, a4, a5, ac, a6, a7, a8, a9 int32
	var ba, bb, bc, k, bd, be, bf, ad, bg, r, bh, bi, ae, bj, e, bk int32
	var bl, bm, af, ag, s, ah, ai, bn, bo, bp, aj, H, bq, I, br, bs int32
	var bt, bu, bv, ak, bw, bx, d, t, by, bz, bA, bB, bC, bD, bE, l int32
	var bF, J, bG, K, al, am, an, bH, bI, ao, bJ, bK, bL, ap, bM, bN int32
	var bO, bP, bQ, bR, bS, u, bT, bU, bV, bW, bX, bY, aq, bZ, b0, b1 int32
	var b2, b3, b4, b5, v, w, x, b6, b7, b8, b9, ca, cb, y, cc, cd int32
	var ce int32
	_ = bL
	n = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	c = l0
	L = n
	N = n
	z = n
j:
	aA = m.G1
	if aA == 2 {
		goto k
	}
	f = n
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	p = L
	i = N
n:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(f == T) != 0 {
		goto o
	}
	r = p
p:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	e = r
r:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 127
	ag = int32(uint32(bm)>>22) & af
	s = ag
	ah = base.B2i32(ag != af)
t:
	if ah != 0 {
		goto u
	}
	ai = 1
v:
	if ai != 0 {
		goto w
	}
	H = s
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	L = az
	N = ax
	z = ay
	goto j
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = x
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = b
	return 0
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	f = aG
	goto l
m:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	g = c + 4
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P != 0 {
		goto B
	}
C:
	S = 0
D:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	p = S
	i = aI
	goto n
f:
	switch c {
	case 0:
		g = 17863916
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if c&1 != 0 {
		goto G
	}
	O = 17865128
H:
	g = O
	goto b
F:
	g = 17863912
	goto b
E:
	g = 17863908
	goto b
G:
	O = 17863836
	goto H
B:
	h = P
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(Q&8223 == 8194) != 0 {
		goto J
	}
	if Q&31 != 28 {
		S = h
		goto D
	}
J:
	R = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if R != 0 {
		h = R
		goto I
	}
	goto C
o:
	U = 0
	aK = m.G1
	if aK == 2 {
		goto K
	}
	A = i
	B = p
	C = 8197
	D = 20
	V = U
L:
	aU = m.G1
	if aU == 2 {
		goto M
	}
	W = U
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	F = A
	G = V
P:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(W == aa) != 0 {
		goto Q
	}
	ac = F
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = m.G1
	if bg == 1 {
		v = p
		w = i
		x = 0
		goto a
	}
	r = ad
	goto p
K:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = aP
	B = aQ
	C = aR
	D = aS
	V = aT
	goto L
T:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = q
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	ad = 0
	goto g
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	W = a0
	goto N
O:
	E = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if E != 0 {
		goto U
	}
	Y = E
	Z = 0
V:
	F = Y
	G = Z
	goto P
U:
	X = E + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = X
	Z = a2
	goto V
Q:
	q = 0
	ab = 1
	m.StepsLeft = b - 1
	a4 = Fn1438(m, G, B, C, q, q, q, ab, D)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == ab {
		goto T
	}
	ac = a4
	goto R
S:
	ad = ac
	goto g
q:
	m.StepsLeft = b - 1
	bi = Fn3982(m, r, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bj = m.G1
	if bj == ae {
		v = r
		w = i
		x = ae
		goto a
	}
	e = bi
	goto r
s:
	s = i
	ah = z
	goto t
u:
	ai = bk
	goto v
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 2) != 0 {
		goto W
	}
	aj = s
X:
	H = aj
	goto x
W:
	m.StepsLeft = b - 1
	bo = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		v = e
		w = s
		x = 2
		goto a
	}
	aj = bo
	goto X
y:
	I = 0
	br = m.G1
	if br == 2 {
		goto Y
	}
	d = e
	t = H
Z:
	by = m.G1
	if by == 2 {
		goto aa
	}
	l = I
ab:
	bF = m.G1
	if bF != 0 {
		goto ac
	}
	J = base.B2i32(d == 0)
ad:
	bG = m.G1
	if bG == 0 {
		goto ae
	}
	am = J
	an = I
af:
	bH = m.G1
	if bH == 0 {
		goto ag
	}
ah:
	bI = m.G1
	ao = 0
	if base.B2i32(bI == ao)|base.B2i32(l == ao) != 0 {
		goto ai
	}
e:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 1) != 0 {
		goto aj
	}
ak:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
		goto al
	}
am:
	bP = m.G1
	if bP == 0 {
		goto h
	}
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 3) != 0 {
		goto an
	}
ao:
	bS = m.G1
	if bS == 0 {
		goto ap
	}
h:
	b2 = m.G1
	if b2 == 1 {
		v = e
		w = H
		x = 3
		goto a
	}
	goto z
Y:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	d = bw
	t = bx
	goto Z
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = u
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = t
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	goto h
aa:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	l = bE
	goto ab
ac:
	J = I
	goto ad
ae:
	if J != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	al = K & 31
	if al == 27 {
		goto c
	}
	if K&2048 != 0 {
		goto c
	}
	am = K
	an = base.B2i32(al != 5)
	goto af
ag:
	if an != 0 {
		goto e
	}
	if am&49152 == 0 {
		goto e
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		u = 0
		goto d
	}
	goto e
aj:
	m.StepsLeft = b - 1
	bL = Fn620(m, t)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bM = m.G1
	if bM == ap {
		u = ap
		goto d
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn625(m, d, t)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		u = 2
		goto d
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = 3
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b4&3145728 | b5&-3145729
	m.StepsLeft = b
	return e
}
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, e, W, X, Y, Z, aa, c, d, p, q int32
	var r, ab, ac, ad, ae, af, ag, ah, h, ai, G, aj, ak, s, al, i int32
	var am, an, H, t, ao, u, I, J, j, k, v, l, K, L, ap, aq int32
	var N, ar, O, n, as, w, P, at, au, x, av, y, o, aw, ax, ay int32
	var Q, z, az, A, B, C, D, E, F, aA, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI int32
	g = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	d = l1
	p = g
	q = g
	r = g
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	h = g
g:
	ai = m.G1
	G = 0
	if base.B2i32(ai == G)|base.B2i32(h == G) != 0 {
		goto h
	}
	s = p
i:
	al = m.G1
	if al != 0 {
		goto j
	}
	i = base.B2i32(d < 0)
k:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto l
	}
	if i != 0 {
		z = d
		goto b
	}
	if s != 0 {
		z = d
		goto b
	}
	H = c + 12
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&8192 != 0 {
		goto m
	}
	u = H
n:
	I = 127
	J = int32(uint32(t)>>22) & I
	j = J
	k = u
	v = t
	l = d + u
	K = base.B2i32(J != I)
o:
	if K != 0 {
		goto p
	}
	L = 1
q:
	if L != 0 {
		goto r
	}
	n = j
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	y = c
	o = n
u:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	Q = o
w:
	z = Q
b:
	az = m.G1
	if az == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	d = aa
	p = X
	q = Y
	r = Z
	goto e
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	h = ah
	goto g
h:
	m.StepsLeft = b - 1
	aj = Fn4046(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		A = c
		B = d
		C = p
		D = q
		E = r
		F = 0
		goto a
	}
	s = aj
	goto i
j:
	i = q
	goto k
l:
	j = d
	k = s
	v = i
	l = r
	K = i
	goto o
m:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	u = ao
	goto n
p:
	L = am
	goto q
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	O = j
z:
	n = O
	goto s
y:
	m.StepsLeft = b - 1
	aq = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	ar = m.G1
	if ar == N {
		A = c
		B = j
		C = k
		D = v
		E = l
		F = N
		goto a
	}
	O = aq
	goto z
t:
	w = 0
	if n < w {
		x = w
		goto c
	}
	P = n & 16777215
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if at <= P {
		x = w
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(P*12)+uint32(_consts[6])))
	x = au
c:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	y = av & 3145728
	o = x
	goto u
v:
	m.StepsLeft = b - 1
	ax = Fn4044(m, k, l, o, y)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		A = y
		B = o
		C = k
		D = v
		E = l
		F = 2
		goto a
	}
	Q = ax
	goto w
x:
	m.StepsLeft = b
	return z
}
func Fn4083(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, f, ab, ac, ad, ae, c, v, w, n, af int32
	var ag, ah, ai, aj, ak, al, o, am, x, g, d, an, y, ao, z, ap int32
	var p, A, h, aq, B, C, i, q, ar, D, r, as, E, at, au, j int32
	var av, s, F, aw, ax, t, G, ay, H, I, J, u, K, az, aA, k int32
	var L, N, O, aB, aC, P, aD, Q, aE, R, S, T, U, V, aF, aG int32
	var aH, aI, aJ, aK, l, aL, aM, aN int32
	e = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	v = e
	w = e
	n = e
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	o = e
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	g = v
	d = w
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	p = g
	A = e
	h = n
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	i = p
	q = d
l:
	ar = m.G1
	if i != 0 {
		goto m
	}
	D = 1
n:
	r = 0
	as = m.G1
	if base.B2i32(as == r)|base.B2i32(o == r) != 0 {
		goto o
	}
	E = r
p:
	if E != 0 {
		goto q
	}
	j = q
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	H = c
	I = i
t:
	J = H
	u = I
	K = j
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	k = J
	L = u
	N = K
	O = h
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	Q = k
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = ab
	v = ac
	w = ad
	n = ae
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = V
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = base.B2i32(x&65536 == 0)
	d = x
	goto h
i:
	if g != 0 {
		k = c
		L = g
		N = d
		O = n
		goto w
	}
	y = c + 12
	if d&8192 != 0 {
		goto A
	}
	z = y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = 1
	A = base.B2i32(uint32(d&532676608) < 12582912)
	h = z + ap
	goto j
A:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ao
	goto B
k:
	if A != 0 {
		J = c
		u = p
		K = d
		goto u
	}
	B = 127
	C = int32(uint32(d)>>22) & B
	i = base.B2i32(C != B)
	q = C
	goto l
m:
	D = ar
	goto n
o:
	E = D
	goto p
q:
	m.StepsLeft = b - 1
	at = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		R = c
		S = i
		T = q
		U = h
		V = 0
		goto a
	}
	j = at
	goto r
s:
	s = 0
	if j < s {
		t = s
		goto b
	}
	F = j & 16777215
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	if aw <= F {
		t = s
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F*12)+uint32(_consts[6])))
	t = ax
b:
	G = t + 12
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	I = ay
	goto t
v:
	aA = *(*int32)(unsafe.Add(a, uint32(u+h)))
	m.StepsLeft = b
	return aA
x:
	m.StepsLeft = b - 1
	aC = Fn3978(m, k)
	a = m.M
	b = m.StepsLeft
	P = 1
	aD = m.G1
	if aD == P {
		R = k
		S = L
		T = N
		U = O
		V = P
		goto a
	}
	Q = aC
	goto y
z:
	m.StepsLeft = b
	return Q
}
func Fn4088(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = 8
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
	ai = Fn4085(m, e, c)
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
	D = e + 12
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if al&32 != 0 {
		goto p
	}
	q = D
q:
	E = c + 12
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
func Fn4236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, k, T, U, V, W, X, t, x, y, z int32
	var A, Y, Z, aa, ab, ac, ad, ae, e, af, C, ag, ah, ai, aj, ak int32
	var al, am, d, an, ao, ap, aq, ar, as, at, D, au, av, aw, E, u int32
	var ax, F, G, ay, az, H, aA, aB, aC, aD, aE, aF, I, aG, aH, aI int32
	var aJ, aK, B, aL, c, aM, J, aN, aO, aP, aQ, aR, K, v, f, g int32
	var h, aS, aT, L, aU, i, aV, aW, aX, aY, aZ, w, a0, a1, a2, N int32
	var a3, l, n, o, p, q, r, a4, a5, a6, a7, a8, a9, s, ba, bb int32
	var bc int32
	j = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	t = l0
	x = j
	y = j
	z = j
	A = j
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	e = j
g:
	af = m.G1
	C = 0
	if base.B2i32(af == C)|base.B2i32(e == C) != 0 {
		goto h
	}
	c = t
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	v = x
	f = y
	g = z
	h = A
k:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	i = v
m:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 2) != 0 {
		goto n
	}
o:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 3) != 0 {
		goto p
	}
	w = c
q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 4) != 0 {
		goto r
	}
	N = w
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = T
	x = X
	y = U
	z = V
	A = W
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = r
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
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
	e = ae
	goto g
h:
	ag = m.G1
	if ag == 2 {
		goto u
	}
	d = t
v:
	an = m.G1
	if an == 2 {
		goto w
	}
	D = 0
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	u = d
z:
	ax = m.G1
	F = 0
	if base.B2i32(ax == F)|base.B2i32(D == F) != 0 {
		goto A
	}
	H = u
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G1
	if aL == 1 {
		l = t
		n = x
		o = y
		p = z
		q = A
		r = 0
		goto a
	}
	c = B
	goto i
u:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	d = am
	goto v
D:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + I
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = u
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + I
	B = 0
	goto b
w:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto x
y:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&31 == 20 {
		aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
		B = aw
		goto b
	}
c:
	if 43775 < uint32(d) {
		goto E
	}
	E = 8
F:
	u = int32(uint32(d) >> (uint(E) % 32))
	goto z
E:
	E = 12
	goto F
A:
	G = 0
	m.StepsLeft = b - 1
	ay = Fn4333(m, u, G)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto D
	}
	H = ay
	goto B
C:
	B = H
	goto b
j:
	J = c + 12
	aN = *(*int32)(unsafe.Add(a, _consts[27]))
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aQ&32 != 0 {
		goto G
	}
	K = J
H:
	v = K
	f = aP
	g = aN
	h = aO
	goto k
G:
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aR
	goto H
l:
	m.StepsLeft = b - 1
	aT = Fn3998(m, g, v, h, f)
	a = m.M
	b = m.StepsLeft
	L = 1
	aU = m.G1
	if aU == L {
		l = c
		n = v
		o = f
		p = g
		q = h
		r = L
		goto a
	}
	i = aT
	goto m
n:
	m.StepsLeft = b - 1
	Fn4052(m, i, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		l = c
		n = i
		o = f
		p = g
		q = h
		r = 2
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	aY = Fn4090(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		l = c
		n = i
		o = f
		p = g
		q = h
		r = 3
		goto a
	}
	w = aY
	goto q
r:
	m.StepsLeft = b - 1
	a1 = Fn4345(m, w)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		l = w
		n = i
		o = f
		p = g
		q = h
		r = 4
		goto a
	}
	N = a1
	goto s
t:
	m.StepsLeft = b
	return N
}
func Fn4255(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, B, C, D, E, F, s, G, H, b, t, I, J, K, L, N int32
	var O, P, e, Q, f, R, u, S, o, T, v, U, V, g, W, w int32
	var X, h, Y, Z, x, aa, i, ab, d, ac, ad, ae, y, p, z, af int32
	var j, q, ag, ah, ai, k, l, n, aj, ak, al, am, an, ao, A, ap int32
	var aq, ar int32
	r = 0
	B = m.G1
	if B == 2 {
		goto e
	}
	b = l0
	t = r
f:
	I = m.G1
	if I == 2 {
		goto g
	}
	e = r
h:
	Q = m.G1
	if Q != 0 {
		goto i
	}
	f = base.B2i32(b == 0)
j:
	R = m.G1
	if R == 0 {
		goto k
	}
	o = f
l:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(e == v) != 0 {
		goto m
	}
	g = o
n:
	W = m.G1
	if W == 0 {
		goto o
	}
	h = g
c:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	i = h
q:
	ab = m.G1
	if base.B2i32(ab == 0)&base.B2i32(i == 2) != 0 {
		j = b
		q = i
		goto d
	}
	d = i
b:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	y = b
s:
	p = y
	z = d
t:
	af = m.G1
	if af == 0 {
		goto u
	}
	j = p
	q = z
d:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 8
	F = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = G
	t = H
	goto f
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	m.StepsLeft = c
	return 0
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto h
i:
	f = t
	goto j
k:
	if f != 0 {
		h = f
		goto c
	}
	u = b & 3
	if u != 0 {
		h = u
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	switch S&31 - 5 {
	case 0:
		d = b
		goto b
	case 1:
		p = b
		z = b
		goto t
	default:
	}
	o = b
	goto l
m:
	m.StepsLeft = c - 1
	U = Fn2847(m, b, 5, 16831442, 3265)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		k = b
		l = o
		n = 0
		goto a
	}
	g = U
	goto n
o:
	if g != 2 {
		d = g
		goto b
	}
	w = 2
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&31 == 6 {
		d = w
		goto b
	}
	j = b
	q = w
	goto d
p:
	m.StepsLeft = c - 1
	Z = Fn2847(m, b, 5, 16831442, 3265)
	a = m.M
	c = m.StepsLeft
	x = 1
	aa = m.G1
	if aa == x {
		k = b
		l = h
		n = x
		goto a
	}
	i = Z
	goto q
r:
	m.StepsLeft = c - 1
	ad = Fn3408(m, d)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		k = b
		l = d
		n = 2
		goto a
	}
	y = ad
	goto s
u:
	m.StepsLeft = c
	return p
v:
	m.StepsLeft = c - 1
	Fn1019(m, j, 6)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		k = j
		l = q
		n = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, d, c, D, ap, aq, ar int32
	var as, at, au, av, r, aw, s, E, ax, f, ay, F, g, G, h, H int32
	var I, J, K, i, L, j, N, O, P, Q, az, t, R, aA, u, S int32
	var v, aB, T, U, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK, aL, n int32
	var w, o, x, y, aM, aN, aO, aP, aQ, aR, aS, z, aT, V, aU, aV int32
	var A, aW, aX, B, aY, aZ, W, a0, X, a1, Y, Z, aa, a2, a3, a4 int32
	var a5, a6, a7, l, a8, a9, ba, ab, bb, ac, e, bc, ad, bd, ae, be int32
	var bf, af, ag, bg, bh, bi, bj, bk, bl, C, bm, bn, bo int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	d = l0
	c = l1
	D = p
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
	s = D
	E = p
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	v = s
p:
	aB = m.G1
	T = 0
	if base.B2i32(aB == T)|base.B2i32(r == T) != 0 {
		goto q
	}
	ac = v
r:
	e = ac
a:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	ad = e
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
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
	D = an
	goto j
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	E = base.B2i32(d == c)
	goto n
o:
	if E != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 0 {
		goto x
	}
y:
	J = 0
z:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	i = c + 4
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L != 0 {
		goto A
	}
B:
	P = 0
C:
	if J != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&1040384 != 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = az
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1040384 != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = aA
G:
	S = base.B2i32(u != t)
	if u != t {
		ad = S
		goto t
	}
	v = S
	goto p
e:
	switch d {
	case 0:
		g = 17863916
		goto b
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if d&1 != 0 {
		goto J
	}
	F = 17865128
K:
	g = F
	goto b
I:
	g = 17863912
	goto b
H:
	g = 17863908
	goto b
J:
	F = 17863836
	goto K
x:
	h = G
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(H&8223 == 8194) != 0 {
		goto M
	}
	if H&31 != 28 {
		J = h
		goto z
	}
M:
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if I != 0 {
		h = I
		goto L
	}
	goto y
f:
	switch c {
	case 0:
		i = 17863916
		goto c
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if c&1 != 0 {
		goto P
	}
	K = 17865128
Q:
	i = K
	goto c
O:
	i = 17863912
	goto c
N:
	i = 17863908
	goto c
P:
	K = 17863836
	goto Q
A:
	j = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(j&3 == 0)&base.B2i32(N&8223 == 8194) != 0 {
		goto S
	}
	if N&31 != 28 {
		P = j
		goto C
	}
S:
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if O != 0 {
		j = O
		goto R
	}
	goto B
D:
	t = int32(uint32(Q)>>13) & 127
	goto E
F:
	u = int32(uint32(R)>>13) & 127
	goto G
q:
	U = 0
	aC = m.G1
	if aC == 2 {
		goto T
	}
	n = 2528
	w = d
	o = c
	x = c
	y = U
U:
	aM = m.G1
	if aM == 2 {
		goto V
	}
	z = U
W:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(z == V) != 0 {
		goto X
	}
	A = o
Y:
	aW = m.G1
	if aW == 0 {
		goto Z
	}
	B = y
aa:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(z == 1) != 0 {
		goto ab
	}
	X = n
ac:
	a1 = m.G1
	if a1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G1
	if bb == 1 {
		af = v
		ag = 0
		goto d
	}
	ac = ab
	goto r
T:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = aH
	w = aL
	o = aI
	x = aJ
	y = aK
	goto U
h:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aa
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	ab = 0
	goto g
V:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto W
X:
	m.StepsLeft = b - 1
	aU = Fn1459(m, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		Y = o
		Z = y
		aa = 0
		goto h
	}
	A = aU
	goto Y
Z:
	m.StepsLeft = b - 1
	aX = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	B = aX
	goto aa
ab:
	m.StepsLeft = b - 1
	aZ = Fn4446(m, n, w, A, x, 0, B)
	a = m.M
	b = m.StepsLeft
	W = 1
	a0 = m.G1
	if a0 == W {
		Y = A
		Z = B
		aa = W
		goto h
	}
	X = aZ
	goto ac
ad:
	ab = X
	goto g
s:
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn1035(m, 16789894, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	be = m.G1
	if be == ae {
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
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, d, c, D, ap, aq, ar int32
	var as, at, au, av, r, aw, s, E, ax, f, ay, F, g, G, h, H int32
	var I, J, K, i, L, j, N, O, P, Q, az, t, R, aA, u, S int32
	var v, aB, T, U, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK, aL, n int32
	var w, o, x, y, aM, aN, aO, aP, aQ, aR, aS, z, aT, V, aU, aV int32
	var A, aW, aX, B, aY, aZ, W, a0, X, a1, Y, Z, aa, a2, a3, a4 int32
	var a5, a6, a7, l, a8, a9, ba, ab, bb, ac, e, bc, ad, bd, ae, be int32
	var bf, af, ag, bg, bh, bi, bj, bk, bl, C, bm, bn, bo int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	d = l0
	c = l1
	D = p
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
	s = D
	E = p
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	v = s
p:
	aB = m.G1
	T = 0
	if base.B2i32(aB == T)|base.B2i32(r == T) != 0 {
		goto q
	}
	ac = v
r:
	e = ac
a:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	ad = e
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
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
	D = an
	goto j
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	E = base.B2i32(d == c)
	goto n
o:
	if E != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 0 {
		goto x
	}
y:
	J = 0
z:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	i = c + 4
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L != 0 {
		goto A
	}
B:
	P = 0
C:
	if J != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&1040384 != 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = az
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1040384 != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = aA
G:
	S = base.B2i32(u != t)
	if u != t {
		ad = S
		goto t
	}
	v = S
	goto p
e:
	switch d {
	case 0:
		g = 17863916
		goto b
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if d&1 != 0 {
		goto J
	}
	F = 17865128
K:
	g = F
	goto b
I:
	g = 17863912
	goto b
H:
	g = 17863908
	goto b
J:
	F = 17863836
	goto K
x:
	h = G
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(H&8223 == 8194) != 0 {
		goto M
	}
	if H&31 != 28 {
		J = h
		goto z
	}
M:
	I = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if I != 0 {
		h = I
		goto L
	}
	goto y
f:
	switch c {
	case 0:
		i = 17863916
		goto c
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if c&1 != 0 {
		goto P
	}
	K = 17865128
Q:
	i = K
	goto c
O:
	i = 17863912
	goto c
N:
	i = 17863908
	goto c
P:
	K = 17863836
	goto Q
A:
	j = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(j&3 == 0)&base.B2i32(N&8223 == 8194) != 0 {
		goto S
	}
	if N&31 != 28 {
		P = j
		goto C
	}
S:
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if O != 0 {
		j = O
		goto R
	}
	goto B
D:
	t = int32(uint32(Q)>>13) & 127
	goto E
F:
	u = int32(uint32(R)>>13) & 127
	goto G
q:
	U = 0
	aC = m.G1
	if aC == 2 {
		goto T
	}
	n = 2529
	w = d
	o = c
	x = c
	y = U
U:
	aM = m.G1
	if aM == 2 {
		goto V
	}
	z = U
W:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(z == V) != 0 {
		goto X
	}
	A = o
Y:
	aW = m.G1
	if aW == 0 {
		goto Z
	}
	B = y
aa:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(z == 1) != 0 {
		goto ab
	}
	X = n
ac:
	a1 = m.G1
	if a1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G1
	if bb == 1 {
		af = v
		ag = 0
		goto d
	}
	ac = ab
	goto r
T:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = aH
	w = aL
	o = aI
	x = aJ
	y = aK
	goto U
h:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aa
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	ab = 0
	goto g
V:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto W
X:
	m.StepsLeft = b - 1
	aU = Fn1459(m, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		Y = o
		Z = y
		aa = 0
		goto h
	}
	A = aU
	goto Y
Z:
	m.StepsLeft = b - 1
	aX = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	B = aX
	goto aa
ab:
	m.StepsLeft = b - 1
	aZ = Fn4446(m, n, w, A, x, 0, B)
	a = m.M
	b = m.StepsLeft
	W = 1
	a0 = m.G1
	if a0 == W {
		Y = A
		Z = B
		aa = W
		goto h
	}
	X = aZ
	goto ac
ad:
	ab = X
	goto g
s:
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn1035(m, 16789894, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	be = m.G1
	if be == ae {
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
func Fn4344(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aS, aT, aU, aV, aW, x, aX, aY, aZ, a0, y, ai, aj, z, a1 int32
	var a2, a3, a4, a5, a6, a7, k, a8, a9, ak, ba, A, l, bb, B, bc int32
	var al, e, bd, be, bf, bg, bh, f, bi, bj, bk, bl, bm, bn, S, am int32
	var an, ao, ap, aq, bo, bp, bq, br, bs, bt, bu, ar, bv, as, at, bw int32
	var bx, n, au, o, p, by, bz, av, aw, bA, bB, T, ax, bC, U, V int32
	var W, bD, bE, ay, bF, az, X, Y, bG, aA, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, aB, bP, aC, bQ, bR, bS, bT, bU, bV, g, bW, bX, bY, bZ int32
	var Z, b0, q, b1, b2, b3, b4, b5, r, b6, b7, b8, b9, ca, C, aD int32
	var aE, aF, aG, cb, cc, cd, ce, cf, cg, ch, s, ci, cj, aa, ck, D int32
	var E, h, F, cl, aH, cm, cn, ab, co, ac, cp, c, cq, cr, aI, cs int32
	var ct, d, G, t, cu, aJ, cv, cw, cx, u, cy, cz, cA, ad, cB, ae int32
	var cC, cD, cE, aK, i, cF, H, I, J, K, L, cG, cH, cI, cJ, cK int32
	var cL, v, cM, cN, cO, aL, aM, cP, j, cQ, cR, aN, af, cS, aO, cT int32
	var N, cU, aP, cV, cW, cX, ag, cY, ah, cZ, c0, c1, aQ, aR, c2, O int32
	var P, Q, c3, c4, c5, c6, c7, c8, R, c9, da, db int32
	_ = bH
	w = 0
	aS = m.G1
	if aS == 2 {
		goto i
	}
	y = l0
	ai = w
	aj = w
	z = w
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	k = w
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	A = ai
	l = aj
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	B = A
p:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(k == al) != 0 {
		goto q
	}
r:
	Z = B
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	j = Z
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	N = z
w:
	cU = m.G1
	aP = 0
	if N&base.B2i32(cU == aP) == aP {
		goto x
	}
	ah = j
y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
	aQ = ah
A:
	aR = aQ
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aX
	ai = a0
	aj = aY
	z = aZ
	goto j
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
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
	k = a7
	goto l
m:
	a9 = m.G0
	ak = a9 - 16
	m.G0 = ak
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	A = ba
	l = ak
	goto n
o:
	if A != 0 {
		Z = A
		goto s
	}
	B = l + 12
	goto p
q:
	e = 0
	bd = m.G1
	if bd == 2 {
		goto D
	}
	S = B
	am = e
	an = e
	ao = e
	ap = e
	aq = e
E:
	bo = m.G1
	if bo == 2 {
		goto F
	}
	ar = e
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
	n = am
	au = an
	o = ap
	p = aq
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	U = n
	V = au
	W = p
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
	X = V
	Y = ao
M:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(ar == aA) != 0 {
		goto N
	}
O:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
f:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
c:
	bO = m.G1
	if bO == 0 {
		goto R
	}
g:
	bZ = m.G1
	if bZ == 1 {
		O = B
		P = z
		Q = 0
		goto b
	}
	goto r
D:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = bi
	am = bj
	an = bk
	ao = bn
	ap = bl
	aq = bm
	goto E
S:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	goto g
F:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ar = bu
	goto G
H:
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	at = as + 32
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	bx = *(*int32)(unsafe.Add(a, _consts[26]))
	n = bx
	au = at
	o = as
	p = bw
	goto I
J:
	if n == 0 {
		goto T
	}
	if n != p {
		T = n
		goto e
	}
	goto c
e:
	ax = o + 45
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	U = T
	V = base.B2i32(bC != 1)
	W = ax
	goto K
U:
	aw = av + 12
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if p == bA {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	T = bB
	goto e
T:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	if av != 0 {
		goto U
	}
	if p != 0 {
		T = 0
		goto e
	}
	goto c
L:
	if V != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = bE + 28
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[50]))) = 0
	X = az + 88
	Y = ay
	goto M
N:
	m.StepsLeft = b - 1
	bH = Fn5860(m, X)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto S
	}
	goto O
P:
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+24)))
	m.StepsLeft = b - 1
	Fn4418(m, bL+80)
	a = m.M
	b = m.StepsLeft
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bM != 0 {
		goto V
	}
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(o+32))) = U
	goto c
R:
	aB = o + 36
	bP = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bP + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
	goto g
t:
	q = 0
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	C = y
	aD = q
	aE = q
	aF = q
	aG = q
X:
	cb = m.G1
	if cb == 2 {
		goto Y
	}
	s = q
Z:
	ci = m.G1
	if ci == 0 {
		goto aa
	}
	D = aD
	E = aE
	h = aF
	F = aG
ab:
	cl = m.G1
	aH = 0
	if base.B2i32(cl == aH)|base.B2i32(s == aH) != 0 {
		goto ac
	}
	ab = C
ad:
	co = m.G1
	if co != 0 {
		goto ae
	}
	ac = base.B2i32(ab == 0)
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	d = ac
	G = D
	t = E
ah:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(s == 1) != 0 {
		goto ai
	}
aj:
	cw = m.G1
	if cw == 0 {
		goto ak
	}
	u = G
al:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(s == 2) != 0 {
		goto am
	}
	ad = h
an:
	cB = m.G1
	if cB != 0 {
		goto ao
	}
	ae = t & 14
ap:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(s == 3) != 0 {
		goto aq
	}
	aK = u
ar:
	i = aK
a:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = 1
	cP = m.G1
	if cP == aM {
		O = Z
		P = z
		Q = aM
		goto b
	}
	j = aL
	goto u
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = b6
	aD = ca
	aE = b7
	aF = b9
	aG = b8
	goto X
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = L
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aL = 0
	goto h
Y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	s = ch
	goto Z
aa:
	cj = m.G0
	aa = cj - 16
	m.G0 = aa
	ck = *(*int32)(unsafe.Add(a, _consts[49]))
	D = 0
	E = ck
	h = aa + 12
	F = aa
	goto ab
ac:
	m.StepsLeft = b - 1
	cm = Fn3944(m, E, C, h)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		H = C
		I = D
		J = E
		K = h
		L = 0
		goto d
	}
	ab = cm
	goto ad
ae:
	ac = ab
	goto af
ag:
	if ac != 0 {
		i = D
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if c == 0 {
		i = c
		goto a
	}
	if c&3 != 0 {
		i = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq&31 != 20 {
		i = c
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn1456(m, c)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		i = c
		goto a
	}
	aI = c + 12
	cs = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = cs
	G = c
	t = ct
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4337(m, d, G)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cv = m.G1
	if cv == aJ {
		H = d
		I = G
		J = t
		K = h
		L = aJ
		goto d
	}
	goto aj
ak:
	cx = *(*int32)(unsafe.Add(a, _consts[51]))
	u = cx
	goto al
am:
	m.StepsLeft = b - 1
	cz = Fn606(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		H = d
		I = u
		J = t
		K = h
		L = 2
		goto d
	}
	ad = cz
	goto an
ao:
	ae = t
	goto ap
aq:
	m.StepsLeft = b - 1
	cD = Fn4338(m, u, d, ad, ae)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		H = d
		I = u
		J = ae
		K = ad
		L = 3
		goto d
	}
	aK = cD
	goto ar
as:
	m.G0 = F + 16
	aL = i
	goto h
v:
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	if cR == 0 {
		goto at
	}
au:
	N = base.B2i32(j == 0)
	goto w
at:
	aN = *(*int32)(unsafe.Add(a, _consts[22]))
	af = aN + 36
	cS = *(*int32)(unsafe.Add(a, uint32(af)))
	aO = cS - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aO
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aO
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if cT == 0 {
		goto av
	}
aw:
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(aN+32))) = 0
	goto aw
x:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(k == 2) != 0 {
		goto ax
	}
	ag = j
ay:
	cY = m.G1
	if cY == 0 {
		aR = ag
		goto B
	}
	ah = ag
	goto y
ax:
	m.StepsLeft = b - 1
	cW = Fn4335(m, j)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		O = j
		P = N
		Q = 2
		goto b
	}
	ag = cW
	goto ay
z:
	m.StepsLeft = b - 1
	c0 = Fn4336(m, y, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		O = ah
		P = N
		Q = 3
		goto b
	}
	aQ = c0
	goto A
C:
	m.G0 = l + 16
	m.StepsLeft = b
	return aR
}
func Fn4392(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, G, H, I, J, e, K, L, N, O, P, c, x, o, y int32
	var p, Q, R, S, T, U, V, W, h, X, z, A, q, f, Y, B int32
	var Z, aa, i, ab, C, ac, ad, j, k, ae, af, D, ag, l, ah, r int32
	var ai, aj, n, ak, al, am, E, an, s, t, u, v, w, ao, ap, aq int32
	var ar, as, at, g, au, av, aw int32
	d = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	c = l0
	x = d
	o = d
	y = d
	p = d
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	h = d
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	q = x
	f = y
g:
	Y = m.G1
	B = 0
	if base.B2i32(Y == B)|base.B2i32(h == B) != 0 {
		goto h
	}
	i = o
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	j = q
	k = p
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	l = j
m:
	ah = m.G1
	if ah != 0 {
		goto n
	}
	r = base.B2i32(l == 0)
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	n = c
q:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	E = n
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = K
	x = P
	o = L
	y = N
	p = O
	goto c
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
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
	h = W
	goto e
f:
	z = m.G0
	A = z - 16
	m.G0 = A
	q = z
	f = A
	goto g
h:
	m.StepsLeft = b - 1
	Z = Fn1043(m, c, 17208608)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		s = c
		t = q
		u = o
		v = p
		w = 0
		goto a
	}
	i = Z
	goto i
j:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(C+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(C+24)))
	j = ad
	k = ac
	goto k
l:
	m.StepsLeft = b - 1
	af = Fn4393(m, i, k, j)
	a = m.M
	b = m.StepsLeft
	D = 1
	ag = m.G1
	if ag == D {
		s = c
		t = j
		u = i
		v = k
		w = D
		goto a
	}
	l = af
	goto m
n:
	r = i
	goto o
p:
	if r != 0 {
		E = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	n = aj
	goto q
r:
	m.StepsLeft = b - 1
	Fn1016(m, n, 16804314, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = n
		t = l
		u = r
		v = k
		w = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = f + 16
	m.StepsLeft = b
	return E
}
func Fn4508(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, C, D, E, F, G, h, H, I, J, d, o, p, K, L, N int32
	var O, P, Q, R, i, S, q, r, j, e, T, s, U, V, b, W int32
	var X, t, f, k, Y, u, v, Z, l, w, aa, x, ab, ac, y, z int32
	var A, ad, ae, af, ag, ah, ai, n, aj, ak, al int32
	var B, am int64
	g = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	d = l0
	o = g
	p = g
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	i = g
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	j = o
	e = p
h:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(i == s) != 0 {
		goto i
	}
	b = j
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	l = d
	w = b
l:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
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
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = H
	o = J
	p = I
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	m.StepsLeft = c
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = R
	goto f
g:
	q = m.G0
	r = q - 16
	m.G0 = r
	j = q
	e = r
	goto h
i:
	m.StepsLeft = c - 1
	U = Fn1043(m, d, 17208756)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		y = d
		z = j
		A = 0
		goto b
	}
	b = U
	goto j
k:
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	B = *(*int64)(unsafe.Add(a, uint32(X+152)))
	t = b + 8
	am = *(*int64)(unsafe.Add(a, uint32(t)))
	if B != am {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if f == 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k&31 != 7 {
		goto a
	}
	if k&8192 != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+8)))
	u = Y
s:
	m.G0 = e + 16
	if u != 0 {
		goto t
	}
	v = 6
u:
	m.StepsLeft = c
	return v
p:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b
	*(*int64)(unsafe.Add(a, uint32(t))) = B
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Z
	w = f
	goto l
r:
	u = int32(uint32(k)>>15) & 127
	goto s
t:
	v = 0
	goto u
m:
	m.StepsLeft = c - 1
	Fn1016(m, l, 16855760, e)
	a = m.M
	c = m.StepsLeft
	x = 1
	ab = m.G1
	if ab == x {
		y = l
		z = w
		A = x
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, c, n, D int32
	var r, E, s, af, ag, ah, ai, aj, ak, al, o, am, an, F, G, g int32
	var H, h, I, J, K, i, t, ao, L, ap, aq, j, ar, as, p, at int32
	var au, N, k, O, l, P, Q, u, v, q, av, R, aw, ax, w, x int32
	var ay, S, az, aA, T, aB, y, z, A, B, C, aC, aD, aE, aF, aG int32
	var aH, e, aI, aJ, aK int32
	f = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	c = l0
	n = l1
	D = f
	r = f
	E = f
	s = f
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	o = f
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	i = D
	t = E
k:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(o == L) != 0 {
		goto l
	}
	j = r
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	p = s
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	v = c
	q = n
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	w = v
	x = q
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	T = w
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 24
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Z
	n = ae
	D = aa
	r = ac
	E = ab
	s = ad
	goto g
c:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 24
	m.StepsLeft = b
	return 0
h:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto i
j:
	an = m.G0
	F = an - 16
	m.G0 = F
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
a:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 0 {
		goto y
	}
z:
	K = 0
A:
	i = F
	t = K
	goto k
d:
	switch c {
	case 0:
		g = 17863916
		goto a
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	if c&1 != 0 {
		goto D
	}
	G = 17865128
E:
	g = G
	goto a
C:
	g = 17863912
	goto a
B:
	g = 17863908
	goto a
D:
	G = 17863836
	goto E
y:
	h = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(I&8223 == 8194) != 0 {
		goto G
	}
	if I&31 != 28 {
		K = h
		goto A
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if J != 0 {
		h = J
		goto F
	}
	goto z
l:
	m.StepsLeft = b - 1
	ap = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		y = c
		z = n
		A = r
		B = s
		C = 0
		goto c
	}
	j = ap
	goto m
n:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	p = base.B2i32(as&14336 != 6144)
	goto o
p:
	if p != 0 {
		w = c
		x = n
		goto u
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	k = c + 4
b:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O != 0 {
		goto H
	}
I:
	u = 0
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	v = u
	q = au
	goto q
e:
	switch c {
	case 0:
		k = 17863916
		goto b
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	N = 17865128
N:
	k = N
	goto b
L:
	k = 17863912
	goto b
K:
	k = 17863908
	goto b
M:
	N = 17863836
	goto N
H:
	l = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(l&3 == 0)&base.B2i32(P&8223 == 8194) != 0 {
		goto P
	}
	if P&31 != 28 {
		u = l
		goto J
	}
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if Q != 0 {
		l = Q
		goto O
	}
	goto I
r:
	m.StepsLeft = b - 1
	Fn1016(m, q, 16922462, i)
	a = m.M
	b = m.StepsLeft
	R = 1
	aw = m.G1
	if aw == R {
		y = v
		z = q
		A = j
		B = p
		C = R
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	S = 1
	m.StepsLeft = b - 1
	az = Fn4642(m, t, j, x, S)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == S {
		y = w
		z = x
		A = j
		B = p
		C = 2
		goto c
	}
	T = az
	goto w
x:
	m.G0 = i + 16
	m.StepsLeft = b
	return T
}
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, c, n, D int32
	var r, E, s, ae, af, ag, ah, ai, aj, ak, o, al, am, F, G, g int32
	var H, h, I, J, K, i, t, an, L, ao, ap, j, aq, ar, p, as int32
	var at, N, k, O, l, P, Q, u, v, q, au, R, av, aw, w, x int32
	var ax, ay, az, S, aA, y, z, A, B, C, aB, aC, aD, aE, aF, aG int32
	var e, aH, aI, aJ int32
	f = 0
	T = m.G1
	if T == 2 {
		goto f
	}
	c = l0
	n = l1
	D = f
	r = f
	E = f
	s = f
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	o = f
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	i = D
	t = E
k:
	an = m.G1
	L = 0
	if base.B2i32(an == L)|base.B2i32(o == L) != 0 {
		goto l
	}
	j = r
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	p = s
o:
	as = m.G1
	if as == 0 {
		goto p
	}
	v = c
	q = n
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	w = v
	x = q
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	S = w
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Y
	n = ad
	D = Z
	r = ab
	E = aa
	s = ac
	goto g
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = C
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	m.StepsLeft = b
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = ak
	goto i
j:
	am = m.G0
	F = am - 16
	m.G0 = F
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
a:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 0 {
		goto y
	}
z:
	K = 0
A:
	i = F
	t = K
	goto k
d:
	switch c {
	case 0:
		g = 17863916
		goto a
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	if c&1 != 0 {
		goto D
	}
	G = 17865128
E:
	g = G
	goto a
C:
	g = 17863912
	goto a
B:
	g = 17863908
	goto a
D:
	G = 17863836
	goto E
y:
	h = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(h&3 == 0)&base.B2i32(I&8223 == 8194) != 0 {
		goto G
	}
	if I&31 != 28 {
		K = h
		goto A
	}
G:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if J != 0 {
		h = J
		goto F
	}
	goto z
l:
	m.StepsLeft = b - 1
	ao = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = c
		z = n
		A = r
		B = s
		C = 0
		goto c
	}
	j = ao
	goto m
n:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	p = base.B2i32(ar&14336 != 6144)
	goto o
p:
	if p != 0 {
		w = c
		x = n
		goto u
	}
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	k = c + 4
b:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O != 0 {
		goto H
	}
I:
	u = 0
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	v = u
	q = at
	goto q
e:
	switch c {
	case 0:
		k = 17863916
		goto b
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	N = 17865128
N:
	k = N
	goto b
L:
	k = 17863912
	goto b
K:
	k = 17863908
	goto b
M:
	N = 17863836
	goto N
H:
	l = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(l&3 == 0)&base.B2i32(P&8223 == 8194) != 0 {
		goto P
	}
	if P&31 != 28 {
		u = l
		goto J
	}
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if Q != 0 {
		l = Q
		goto O
	}
	goto I
r:
	m.StepsLeft = b - 1
	Fn1016(m, q, 16922462, i)
	a = m.M
	b = m.StepsLeft
	R = 1
	av = m.G1
	if av == R {
		y = v
		z = q
		A = j
		B = p
		C = R
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	ay = Fn4642(m, t, j, x, -1)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		y = w
		z = x
		A = j
		B = p
		C = 2
		goto c
	}
	S = ay
	goto w
x:
	m.G0 = i + 16
	m.StepsLeft = b
	return S
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, E, F, G, H, I, h, J, K, L, N, b, d, w, x, O int32
	var P, Q, R, S, T, U, i, V, W, y, p, f, X, j, Y, z int32
	var A, B, q, Z, C, aa, ab, r, ac, e, g, ad, ae, s, af, ag int32
	var k, ah, ai, aj, D, l, ak, t, u, v, al, am, an, ao, ap, aq int32
	var n, ar, as, at int32
	o = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	d = l1
	w = o
	x = o
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	i = o
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	p = w
	f = x
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	j = p
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	q = j
m:
	Z = m.G1
	C = 0
	if base.B2i32(Z == C)|base.B2i32(i == C) != 0 {
		goto n
	}
	r = b
o:
	ac = m.G1
	if ac == 0 {
		l = r >> 1
		goto a
	}
	e = r
	g = q
b:
	ad = m.G1
	if ad == 0 {
		goto p
	}
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	k = g
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	D = k
u:
	l = D
a:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = J
	d = N
	w = K
	x = L
	goto e
c:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = c
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i = U
	goto g
h:
	W = m.G0
	y = W - 16
	m.G0 = y
	p = base.B2i32(b&d&1 == 0)
	f = y
	goto i
j:
	if p != 0 {
		j = base.B2i32(b == 0)
		goto k
	}
	if b < d {
		l = -1
		goto a
	}
	l = base.B2i32(d < b)
	goto a
l:
	if j != 0 {
		e = b
		g = j
		goto b
	}
	z = b & 3
	if z != 0 {
		e = b
		g = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = base.B2i32(A&31 != 10)
	if A&31 != 10 {
		e = b
		g = B
		goto b
	}
	q = B
	goto m
n:
	m.StepsLeft = c - 1
	aa = Fn390(m, b, d)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		t = b
		u = q
		v = 0
		goto c
	}
	r = aa
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto q
r:
	s = 1
	m.StepsLeft = c - 1
	af = Fn5050(m, e, 135, s, f)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == s {
		t = e
		u = g
		v = s
		goto c
	}
	k = af
	goto s
t:
	m.StepsLeft = c - 1
	ai = Fn355(m, k, e, d)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		t = e
		u = k
		v = 2
		goto c
	}
	D = ai
	goto u
v:
	m.G0 = f + 16
	m.StepsLeft = c
	return l
}
func Fn4703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, g, t, c, H int32
	var I, ah, ai, aj, ak, al, am, an, l, ao, ap, n, aq, o, u, h int32
	var ar, J, as, at, p, au, K, av, L, aw, ax, ay, az, aA, N, aB int32
	var aC, d, O, aD, aE, aF, aG, aH, aI, aJ, q, aK, r, aL, aM, aN int32
	var i, aO, P, aP, aQ, j, aR, v, w, aS, Q, aT, aU, R, S, aV int32
	var aW, aX, x, y, z, aY, aZ, a0, a1, a2, a3, T, a4, a5, a6, U int32
	var V, a7, e, a8, A, a9, ba, bb, B, C, W, bc, bd, be, D, E int32
	var F, G, bf, bg, bh, bi, bj, bk, k, bl, bm, bn int32
	s = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	g = l0
	t = l1
	c = l2
	H = s
	I = s
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	l = s
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	o = t
	u = H
	h = I
i:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(l == J) != 0 {
		goto j
	}
	p = o
k:
	au = m.G1
	if p != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
o:
	be = m.G1
	if be == 0 {
		goto p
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
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ac
	t = ag
	c = ad
	H = ae
	I = af
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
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
	l = an
	goto g
h:
	ap = m.G0
	n = ap - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aq
	u = n
	h = n + 12
	goto i
j:
	m.StepsLeft = b - 1
	as = Fn3944(m, o, g, h)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		D = o
		E = c
		F = h
		G = 0
		goto a
	}
	p = as
	goto k
l:
	K = au
	goto m
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	e = p
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	B = e
	C = c
	W = h
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	goto o
q:
	L = 0
	aw = m.G1
	if aw == 2 {
		goto w
	}
	d = 8
	O = L
x:
	aD = m.G1
	if aD == 2 {
		goto y
	}
	q = L
z:
	aK = m.G1
	if aK != 0 {
		goto A
	}
	r = base.B2i32(d < 0)
B:
	aL = m.G1
	if aL == 0 {
		goto C
	}
	i = r
D:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(q == P) != 0 {
		goto E
	}
	j = d
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	v = j
	w = i
H:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	R = v
	S = w
L:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 2) != 0 {
		goto M
	}
N:
	aX = m.G1
	if aX == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a7 = m.G1
	if a7 == V {
		D = p
		E = c
		F = h
		G = V
		goto a
	}
	e = U
	goto r
w:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d = aB
	O = aC
	goto x
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = z
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	U = 0
	goto c
y:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = aJ
	goto z
A:
	r = O
	goto B
C:
	if r != 0 {
		v = d
		w = r
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+552)))
	i = aN
	goto D
E:
	m.StepsLeft = b - 1
	aP = Fn1430(m, i, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		x = d
		y = i
		z = 0
		goto b
	}
	j = aP
	goto F
G:
	if j == 0 {
		R = j
		S = i
		goto L
	}
	U = j
	goto c
I:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aT = m.G1
	if aT == Q {
		x = v
		y = w
		z = Q
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		x = R
		y = S
		z = 2
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	A = c + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = e
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	B = ba
	C = bb
	W = A
	goto t
u:
	m.StepsLeft = b - 1
	Fn3951(m, B, g, C)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		D = B
		E = C
		F = W
		G = 2
		goto a
	}
	goto v
p:
	m.G0 = u + 16
	m.StepsLeft = b
	return 0
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, C, D, E, F, G, i, H, I, J, K, j, o, p, s, L int32
	var N, O, P, Q, R, S, t, T, q, U, u, v, c, d, r, e int32
	var f, g, V, w, W, k, x, y, X, h, Y, z, Z, aa, A, B int32
	var ab, ac, ad, ae, af, ag, l, ah, ai, aj int32
	n = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	j = l0
	o = l1
	p = l2
	s = n
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	t = n
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	u = s
	v = n
h:
	d = j
	e = u
	g = v
	c = d
	r = e
	f = g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto i
	}
	h = r
j:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(t == z) != 0 {
		goto k
	}
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = H
	o = I
	p = J
	s = K
	goto d
n:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = b
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = S
	goto f
g:
	if j == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	U = base.B2i32(q == 0)
	if q == 0 {
		goto a
	}
	u = U
	v = q
	goto h
i:
	switch f {
	case 0:
		goto a
	default:
	case 9, 10, 11, 12, 13, 32, 44:
		goto o
	}
	k = 0
	x = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch x {
	case 0, 9, 10, 11, 12, 13, 32, 44:
		goto q
	default:
	}
	y = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+k+y))))
	k = k + y
	x = X
	goto p
o:
	w = c + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = w
	e = f
	g = W
	c = d
	r = e
	f = g
	goto b
q:
	h = k
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, c, h, p)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	goto l
m:
	A = c + h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B != 0 {
		d = A
		e = h
		g = B
		c = d
		r = e
		f = g
		goto b
	}
	goto a
	goto a
}
func Fn4763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aU, aV, aW, aX, aY, E, aZ, a0, a1, h, d, ai, a2, a3, a4 int32
	var a5, a6, a7, a8, i, a9, ba, aj, c, bb, j, bc, ak, t, bd, be int32
	var bf, bg, bh, k, bi, bj, bk, bl, bm, F, u, al, G, am, bn, bo int32
	var bp, bq, br, bs, bt, H, bu, an, I, J, K, bv, ao, bw, bx, e int32
	var by, ap, bz, bA, aq, L, bB, ar, bC, bD, as, at, au, bE, bF, bG int32
	var bH, bI, bJ, l, bK, bL, bM, av, bN, N, bO, O, P, bP, n, bQ int32
	var v, bR, bS, bT, bU, bV, o, bW, bX, bY, bZ, b0, Q, w, aw, R int32
	var ax, b1, b2, b3, b4, b5, b6, b7, S, b8, ay, T, U, V, b9, az int32
	var ca, cb, f, cc, aA, cd, ce, aB, W, cf, aC, cg, ch, aD, aE, aF int32
	var ci, cj, ck, cl, cm, cn, p, co, cp, cq, aG, aH, cr, X, cs, x int32
	var y, ct, cu, z, cv, cw, cx, cy, cz, q, cA, cB, cC, cD, cE, Y int32
	var A, aI, Z, aJ, cF, cG, cH, cI, cJ, cK, cL, aa, cM, aK, ab, ac int32
	var ad, cN, aL, cO, cP, g, cQ, aM, cR, cS, aN, ae, cT, aO, cU, cV int32
	var aP, aQ, aR, cW, cX, cY, cZ, c0, c1, r, c2, c3, c4, aS, c5, aT int32
	var af, s, c6, c7, c8, B, C, D, c9, da, db, dc, dd, de, ag, df int32
	var dg, dh int32
	ah = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	h = l0
	d = l1
	ai = ah
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	i = ah
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	c = ai
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	j = h
p:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(i == ak) != 0 {
		goto q
	}
	N = d
r:
	bO = m.G1
	if bO == 0 {
		af = j
		s = N
		goto b
	}
	O = j
	P = N
s:
	bP = m.G1
	if bP == 0 {
		goto t
	}
	n = O
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	X = P
w:
	cs = m.G1
	if cs == 0 {
		af = n
		s = X
		goto b
	}
	x = n
	y = X
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	aT = y
B:
	af = x
	s = aT
b:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = aZ
	d = a1
	ai = a0
	goto j
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = D
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = c
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto l
m:
	ba = m.G0
	aj = ba - 48
	m.G0 = aj
	c = aj
	goto n
o:
	switch d {
	case 0:
		O = h
		P = d
		goto s
	default:
		x = h
		y = d
		goto x
	case 2:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	j = c + 16
	goto p
q:
	t = 0
	bd = m.G1
	if bd == 2 {
		goto F
	}
	F = 16886091
	u = j
	al = t
	G = t
	am = t
G:
	bn = m.G1
	if bn == 2 {
		goto H
	}
	H = t
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	J = al
	K = am
K:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(H == ao) != 0 {
		goto L
	}
	e = J
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	L = G
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(H == 1) != 0 {
		goto P
	}
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		B = j
		C = d
		D = 0
		goto a
	}
	N = av
	goto r
F:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = bi
	u = bm
	al = bj
	G = bk
	am = bl
	goto G
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	av = 0
	goto c
H:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	H = bt
	goto I
J:
	an = m.G0
	I = an - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = u
	J = an
	K = I
	goto K
L:
	m.StepsLeft = b - 1
	bw = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		as = J
		at = G
		au = 0
		goto d
	}
	e = bw
	goto M
N:
	ap = e + 12
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bz&32 != 0 {
		goto S
	}
	aq = ap
T:
	L = aq
	goto O
S:
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bA
	goto T
P:
	m.StepsLeft = b - 1
	Fn3923(m, e, L, F, u)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bC = m.G1
	if bC == ar {
		as = e
		at = L
		au = ar
		goto d
	}
	goto Q
R:
	m.G0 = K + 16
	av = e
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	n = c + 32
	goto u
v:
	v = 0
	bR = m.G1
	if bR == 2 {
		goto U
	}
	Q = 16886103
	w = n
	aw = v
	R = v
	ax = v
V:
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	S = v
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	U = aw
	V = ax
Z:
	b9 = m.G1
	az = 0
	if base.B2i32(b9 == az)|base.B2i32(S == az) != 0 {
		goto aa
	}
	f = U
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	W = R
ad:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(S == 1) != 0 {
		goto ae
	}
af:
	ch = m.G1
	if ch == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = 1
	cr = m.G1
	if cr == aH {
		B = n
		C = P
		D = aH
		goto a
	}
	X = aG
	goto w
U:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = bW
	w = b0
	aw = bX
	R = bY
	ax = bZ
	goto V
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aG = 0
	goto e
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	S = b7
	goto X
Y:
	ay = m.G0
	T = ay - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	U = ay
	V = T
	goto Z
aa:
	m.StepsLeft = b - 1
	ca = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aD = U
		aE = R
		aF = 0
		goto f
	}
	f = ca
	goto ab
ac:
	aA = f + 12
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cd&32 != 0 {
		goto ah
	}
	aB = aA
ai:
	W = aB
	goto ad
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = ce
	goto ai
ae:
	m.StepsLeft = b - 1
	Fn3923(m, f, W, Q, w)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cg = m.G1
	if cg == aC {
		aD = f
		aE = W
		aF = aC
		goto f
	}
	goto af
ag:
	m.G0 = V + 16
	aG = f
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto z
A:
	z = 0
	cv = m.G1
	if cv == 2 {
		goto aj
	}
	Y = 16886116
	A = c
	aI = z
	Z = z
	aJ = z
ak:
	cF = m.G1
	if cF == 2 {
		goto al
	}
	aa = z
am:
	cM = m.G1
	if cM == 0 {
		goto an
	}
	ac = aI
	ad = aJ
ao:
	cN = m.G1
	aL = 0
	if base.B2i32(cN == aL)|base.B2i32(aa == aL) != 0 {
		goto ap
	}
	g = ac
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	ae = Z
as:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(aa == 1) != 0 {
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
g:
	c5 = m.G1
	if c5 == 1 {
		B = x
		C = y
		D = 2
		goto a
	}
	aT = aS
	goto B
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = cA
	A = cE
	aI = cB
	Z = cC
	aJ = cD
	goto ak
h:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aR
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ad
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	aS = 0
	goto g
al:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aa = cL
	goto am
an:
	aK = m.G0
	ab = aK - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	ac = aK
	ad = ab
	goto ao
ap:
	m.StepsLeft = b - 1
	cO = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aP = ac
		aQ = Z
		aR = 0
		goto h
	}
	g = cO
	goto aq
ar:
	aM = g + 12
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cR&32 != 0 {
		goto aw
	}
	aN = aM
ax:
	ae = aN
	goto as
aw:
	cS = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cS
	goto ax
at:
	m.StepsLeft = b - 1
	Fn3923(m, g, ae, Y, A)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cU = m.G1
	if cU == aO {
		aP = g
		aQ = ae
		aR = aO
		goto h
	}
	goto au
av:
	m.G0 = ad + 16
	aS = g
	goto g
C:
	m.StepsLeft = b - 1
	Fn4765(m, s)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		B = af
		C = s
		D = 3
		goto a
	}
	goto D
E:
	m.G0 = c + 48
	m.StepsLeft = b
	return s
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, e, w, x, N int32
	var h, aK, aL, aM, aN, aO, aP, aQ, i, aR, ae, O, aS, aT, aU, aV int32
	var aW, P, aX, aY, aZ, j, af, ag, a0, a1, a2, a3, a4, a5, a6, ah int32
	var a7, a8, a9, Q, R, ba, ai, bb, bc, aj, bd, be, bf, bg, bh, bi int32
	var bj, S, bk, bl, bm, ak, bn, k, bo, l, bp, n, y, o, p, bq int32
	var br, q, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, c, al, am int32
	var T, U, bC, bD, bE, bF, bG, bH, bI, z, bJ, an, A, B, bK, ao int32
	var bL, ap, bM, bN, d, bO, C, V, D, E, bP, aq, ar, F, G, bQ int32
	var as, bR, bS, at, bT, au, W, bU, bV, av, bW, aw, ax, X, Y, bX int32
	var bY, bZ, b0, ay, f, b1, Z, aa, ab, ac, ad, b2, b3, b4, b5, b6 int32
	var b7, s, b8, b9, ca, az, cb, cc, cd, ce, t, u, cf, cg, ch, H int32
	var I, J, K, ci, cj, ck, cl, cm, cn, v, co, cp, cq int32
	L = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = l0
	w = l1
	x = l2
	N = L
	h = L
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	i = L
k:
	aR = m.G1
	ae = 0
	if base.B2i32(aR == ae)|base.B2i32(i == ae) != 0 {
		goto l
	}
	k = N
m:
	bo = m.G1
	if bo != 0 {
		goto n
	}
	l = base.B2i32(e == 0)
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	o = l
	p = h
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
s:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	t = o
	u = p
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = aF
	w = aG
	x = aH
	N = aJ
	h = aI
	goto i
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = K
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = I
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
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
	O = 0
	aS = m.G1
	if aS == 2 {
		goto A
	}
	j = w
	af = O
	ag = O
B:
	a0 = m.G1
	if a0 == 2 {
		goto C
	}
	ah = O
D:
	a7 = m.G1
	if a7 == 0 {
		goto E
	}
	Q = af
	R = ag
F:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(ah == ai) != 0 {
		goto G
	}
	aj = j
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		H = w
		I = N
		J = h
		K = 0
		goto c
	}
	k = ak
	goto m
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j = aX
	af = aZ
	ag = aY
	goto B
J:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	ak = 0
	goto f
C:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ah = a6
	goto D
E:
	m.StepsLeft = b - 1
	a8 = Fn6046(m, j)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, _consts[53]))
	Q = a8
	R = a9
	goto F
G:
	m.StepsLeft = b - 1
	bb = Fn4341(m, j, Q, R)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto J
	}
	aj = bb
	goto H
I:
	ak = aj
	goto f
n:
	l = w
	goto o
p:
	if l != 0 {
		t = l
		u = h
		goto b
	}
	if e&3 != 0 {
		t = l
		u = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	y = n & 31
	if y == 27 {
		t = n
		u = y
		goto b
	}
	if n&2048 != 0 {
		t = n
		u = y
		goto b
	}
	o = n
	p = base.B2i32(y != 5)
	goto q
r:
	if p != 0 {
		goto d
	}
	if o&49152 == 0 {
		goto d
	}
	goto s
t:
	q = 0
	bs = m.G1
	if bs == 2 {
		goto K
	}
	c = e
	al = q
	am = q
	T = q
	U = q
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	z = q
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	A = al
	B = am
P:
	bK = m.G1
	if B != 0 {
		goto Q
	}
	ao = 1
R:
	if ao == 0 {
		f = A
		goto a
	}
	bL = m.G1
	ap = 0
	if base.B2i32(bL == ap)|base.B2i32(z == ap) != 0 {
		goto S
	}
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	C = A
	V = B
	D = T
	E = U
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	F = C
	G = V
X:
	bQ = m.G1
	if G != 0 {
		goto Y
	}
	as = 1
Z:
	if as != 0 {
		goto aa
	}
	W = F
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	aw = W
	ax = G
ad:
	X = aw
	Y = ax
ae:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(z == 2) != 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	ay = X
ai:
	f = ay
a:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
g:
	az = 1
	cb = m.G1
	if cb == az {
		H = o
		I = k
		J = p
		K = az
		goto c
	}
	goto d
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bx
	al = bB
	am = by
	T = bA
	U = bz
	goto L
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ad
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ab
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	goto g
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	z = bI
	goto N
O:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	A = an
	B = base.B2i32(an&1074321408 == 0)
	goto P
Q:
	ao = bK
	goto R
S:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		Z = A
		aa = B
		ab = T
		ac = U
		ad = 0
		goto e
	}
	goto T
U:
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
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = d
	V = 1
	D = base.B2i32(uint32(d&532676608) < 12582912)
	E = bO
	goto V
W:
	if D != 0 {
		X = C
		Y = V
		goto ae
	}
	aq = 127
	ar = int32(uint32(C)>>22) & aq
	F = ar
	G = base.B2i32(ar != aq)
	goto X
Y:
	as = bQ
	goto Z
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(z == 1) != 0 {
		goto ak
	}
	au = F
al:
	W = au
	goto ab
ak:
	m.StepsLeft = b - 1
	bS = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bT = m.G1
	if bT == at {
		Z = F
		aa = G
		ab = D
		ac = E
		ad = at
		goto e
	}
	au = bS
	goto al
ac:
	m.StepsLeft = b - 1
	bV = Fn611(m, W)
	a = m.M
	b = m.StepsLeft
	av = bV + 12
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = av
	ax = bW
	goto ad
af:
	m.StepsLeft = b - 1
	Fn3975(m, c, E, 0, Y)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		Z = X
		aa = Y
		ab = D
		ac = E
		ad = 2
		goto e
	}
	goto ag
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = b0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto g
u:
	m.StepsLeft = b - 1
	Fn4817(m, e, k, x)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		H = o
		I = k
		J = p
		K = 2
		goto c
	}
	goto v
w:
	m.StepsLeft = b
	return x
x:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		H = t
		I = k
		J = u
		K = 3
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4952(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ab, ac, ad, ae, af, t, ag, ah, ai, h, u, I, aj, ak, al int32
	var am, an, ao, ap, i, aq, j, ar, as, J, K, v, L, w, N, at int32
	var k, au, av, x, y, aw, O, P, ax, ay, l, az, aA, n, o, aB int32
	var aC, Q, aD, p, aE, e, R, aF, aG, aH, aI, aJ, c, aK, aL, aM int32
	var aN, aO, aP, q, z, A, S, r, T, aQ, aR, aS, aT, aU, aV, aW int32
	var U, aX, aY, B, aZ, V, a0, C, D, s, f, a1, W, X, a2, a3 int32
	var Y, a4, a5, a6, a7, a8, a9, ba, d, bb, bc, bd, Z, be, aa, bf int32
	var E, F, G, bg, bh, bi, bj, bk, bl, H, bm, bn, bo int32
	g = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	h = l0
	u = g
	I = g
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	i = g
f:
	aq = m.G1
	if aq != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j+4)))
	J = ar + as<<2
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	v = K
	L = J
	w = j
	N = base.B2i32(uint32(J) <= uint32(K))
h:
	at = m.G1
	if N|at == 0 {
		goto i
	}
	y = v
j:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(i == O) != 0 {
		goto k
	}
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	l = y
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	n = h
	o = l
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	p = n
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	aa = p
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = ag
	u = ah
	I = ai
	goto d
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = G
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = w
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto f
g:
	v = u
	L = g
	w = I
	N = u
	goto h
i:
	k = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(k+16)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av&128 == 0 {
		l = k
		goto n
	}
	x = k + 28
	if uint32(x) < uint32(L) {
		k = x
		goto v
	}
	y = x
	goto j
k:
	P = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16845945, P)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		E = h
		F = y
		G = P
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = h
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	n = l + 12
	o = aA
	goto p
q:
	m.StepsLeft = b - 1
	aC = Fn4906(m, w, n, o, 0)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aD = m.G1
	if aD == Q {
		E = n
		F = o
		G = Q
		goto a
	}
	p = aC
	goto r
s:
	e = 0
	R = 2
	aF = m.G1
	if aF == R {
		goto w
	}
	q = p
	z = e
	A = e
	S = e
	r = R
	T = e
x:
	aQ = m.G1
	if aQ == 2 {
		goto y
	}
	U = e
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	C = q
	D = S
	s = r
	f = T
B:
	a1 = m.G1
	W = 0
	if base.B2i32(a1 == W)|base.B2i32(U == W) != 0 {
		goto C
	}
	Y = s
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G1
	if be == 1 {
		E = p
		F = o
		G = 2
		goto a
	}
	aa = Z
	goto t
w:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = aK
	z = aL
	A = aM
	S = aP
	r = aN
	T = aO
	goto x
F:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	Z = 0
	goto b
y:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto z
A:
	aY = m.G0
	B = aY - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if r != 2 {
		goto G
	}
	V = 0
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	C = a0
	D = aZ
	s = V
	f = B
	goto B
G:
	V = r
	goto H
C:
	X = 0
	m.StepsLeft = b - 1
	a2 = Fn5116(m, D, C, z, A, X, s)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto F
	}
	Y = a2
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	Z = Y
	goto b
u:
	m.StepsLeft = b
	return aa
}
func Fn4960(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aE, aF, aG, aH, aI, G, aJ, aK, aL, d, k, aa, aM, aN, aO int32
	var aP, aQ, aR, aS, f, aT, r, aU, H, s, aV, ab, aW, ac, ad, aX int32
	var aY, aZ, a0, a1, ae, a2, a3, y, af, a4, a5, a6, a7, a8, a9, ba int32
	var I, bb, bc, z, bd, ag, J, be, ah, bf, bg, t, bh, K, bi, bj int32
	var ai, bk, aj, bl, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu int32
	var an, bv, g, bw, ao, bx, by, bz, bA, bB, L, bC, bD, bE, e, l int32
	var ap, bF, bG, bH, bI, bJ, bK, bL, h, bM, u, bN, N, v, bO, aq int32
	var bP, ar, bQ, bR, i, bS, as, bT, bU, bV, bW, bX, O, bY, bZ, b0 int32
	var A, b1, b2, n, o, b3, b4, b5, b6, b7, b8, P, b9, ca, cb, at int32
	var cc, cd, ce, cf, B, cg, ch, ci, cj, ck, C, cl, cm, cn, co, Q int32
	var R, au, av, cp, cq, cr, cs, ct, cu, cv, S, cw, cx, j, cy, T int32
	var aw, cz, D, w, c, U, cA, ax, cB, cC, cD, ay, cE, az, V, W int32
	var cF, cG, aA, cH, cI, aB, aC, aD, cJ, cK, cL, cM, cN, cO, E, cP int32
	var cQ, cR, cS, X, cT, cU, cV, F, cW, cX, p, q, cY, cZ, c0, c1 int32
	var c2, c3, Y, c4, c5, c6 int32
	var x int64
	_ = cG
	Z = 0
	aE = m.G1
	if aE == 2 {
		goto k
	}
	d = l0
	k = l1
	aa = Z
l:
	aM = m.G1
	if aM == 2 {
		goto m
	}
	f = Z
n:
	aT = m.G1
	if aT != 0 {
		goto o
	}
	r = base.B2i32(d == 0)
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	s = r
r:
	aV = m.G1
	if s != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	X = s
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto w
	}
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	F = X
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 5) != 0 {
		goto z
	}
f:
	m.StepsLeft = b
	return
k:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = aJ
	k = aL
	aa = aK
	goto l
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = q
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	m.StepsLeft = b
	return
m:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto n
o:
	r = aa
	goto p
q:
	if r != 0 {
		F = r
		goto c
	}
	if d&3 != 0 {
		F = r
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&31 != 3 {
		F = H
		goto c
	}
	s = base.B2i32(H&32768 == 0)
	goto r
s:
	ab = aV
	goto t
u:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(f == ac) != 0 {
		goto A
	}
	g = s
B:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	X = g
	goto v
A:
	ad = 0
	aX = m.G1
	if aX == 2 {
		goto I
	}
	y = d
	af = ad
J:
	a4 = m.G1
	if a4 == 2 {
		goto K
	}
	I = ad
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	z = af
N:
	bd = m.G1
	if z != 0 {
		goto O
	}
	ag = 1
P:
	if ag != 0 {
		goto Q
	}
	K = z
R:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(I == 1) != 0 {
		goto S
	}
	aj = y
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G1
	if bv == 1 {
		p = s
		q = 0
		goto a
	}
	g = an
	goto B
I:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = a2
	af = a3
	goto J
h:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	an = 0
	goto g
K:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	I = ba
	goto L
M:
	bc = *(*int32)(unsafe.Add(a, _consts[54]))
	z = bc
	goto N
O:
	ag = bd
	goto P
Q:
	J = z
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(I == ah) != 0 {
		goto W
	}
	t = J
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
Z:
	K = t
	goto R
W:
	m.StepsLeft = b - 1
	bf = Fn4342(m, 16867496, 17)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ak = J
		al = 0
		goto h
	}
	t = bf
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[54])) = t
	if t == 0 {
		J = t
		goto V
	}
	goto Z
S:
	m.StepsLeft = b - 1
	bj = Fn4808(m, y, K)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bk = m.G1
	if bk == ai {
		ak = K
		al = ai
		goto h
	}
	aj = bj
	goto T
U:
	an = aj
	goto g
C:
	ao = 0
	bx = m.G1
	if bx == 2 {
		goto aa
	}
	e = g
	l = k
	ap = ao
ab:
	bF = m.G1
	if bF == 2 {
		goto ac
	}
	h = ao
ad:
	bM = m.G1
	if bM != 0 {
		goto ae
	}
	u = base.B2i32(e == 0)
af:
	bN = m.G1
	if bN == 0 {
		goto ag
	}
	v = u
ah:
	bO = m.G1
	if v != 0 {
		goto ai
	}
	aq = 1
aj:
	if aq != 0 {
		goto ak
	}
	O = v
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 4) != 0 {
		goto am
	}
an:
	b0 = m.G1
	if b0 == 0 {
		goto d
	}
	A = O
e:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 5) != 0 {
		goto ao
	}
d:
	at = 1
	cc = m.G1
	if cc == at {
		p = g
		q = at
		goto a
	}
	goto D
aa:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = bC
	l = bE
	ap = bD
	goto ab
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = o
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto d
ac:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto ad
ae:
	u = ap
	goto af
ag:
	if u != 0 {
		A = u
		goto e
	}
	if e&3 != 0 {
		A = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N&31 != 3 {
		A = N
		goto e
	}
	v = base.B2i32(N&32768 == 0)
	goto ah
ai:
	aq = bO
	goto aj
ak:
	bP = m.G1
	ar = 0
	if base.B2i32(bP == ar)|base.B2i32(h == ar) != 0 {
		goto ap
	}
	i = v
aq:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto ar
	}
as:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 2) != 0 {
		goto at
	}
au:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 3) != 0 {
		goto av
	}
aw:
	O = i
	goto al
ap:
	m.StepsLeft = b - 1
	bQ = Fn1165(m, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = v
		o = 0
		goto b
	}
	i = bQ
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4960(m, i, l)
	a = m.M
	b = m.StepsLeft
	as = 1
	bT = m.G1
	if bT == as {
		n = i
		o = as
		goto b
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn442(m, i, 2834, l)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		n = i
		o = 2
		goto b
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn1510(m, 2835, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		n = i
		o = 3
		goto b
	}
	goto aw
am:
	m.StepsLeft = b - 1
	Fn442(m, e, 2836, l)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		n = O
		o = 4
		goto b
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4964(m, e, l)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		n = A
		o = 5
		goto b
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn442(m, g, 2834, k)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		p = g
		q = 2
		goto a
	}
	goto F
G:
	B = 0
	cg = m.G1
	if cg == 2 {
		goto ax
	}
	Q = 2835
	R = B
	au = B
	av = B
ay:
	cp = m.G1
	if cp == 2 {
		goto az
	}
	S = B
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	D = Q
	w = R
	c = au
	U = av
aC:
	cA = m.G1
	ax = 0
	if base.B2i32(cA == ax)|base.B2i32(S == ax) != 0 {
		goto aD
	}
aE:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	V = D
	W = w
aG:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(S == 1) != 0 {
		goto aH
	}
aI:
	cI = m.G1
	if cI == 0 {
		goto aJ
	}
i:
	cS = m.G1
	if cS == 1 {
		p = g
		q = 3
		goto a
	}
	goto H
ax:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	co = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Q = cl
	R = cm
	au = cn
	av = co
	goto ay
j:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aD
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	goto i
az:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	S = cv
	goto aA
aB:
	cx = m.G0
	j = cx + -64
	m.G0 = j
	cy = *(*int32)(unsafe.Add(a, _consts[22]))
	T = *(*int32)(unsafe.Add(a, uint32(cy+552)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	aw = T + 12
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	D = cz
	w = aw
	c = j
	U = T
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1511(m, U)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aB = D
		aC = w
		aD = 0
		goto j
	}
	goto aE
aF:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ay = 16
	cE = cD | ay
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cE)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(base.B2i32(D&ay == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = x
	az = c + 4
	V = az
	W = az
	goto aG
aH:
	m.StepsLeft = b - 1
	cG = Fn1161(m, 953, V, 954, W)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cH = m.G1
	if cH == aA {
		aB = V
		aC = W
		aD = aA
		goto j
	}
	goto aI
aJ:
	m.G0 = c - -64
	goto i
w:
	m.StepsLeft = b - 1
	Fn442(m, d, 2836, k)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		p = X
		q = 4
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	Fn4964(m, d, k)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		p = F
		q = 5
		goto a
	}
	goto f
	goto f
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = Fn4359(m, n)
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
	Fn4997(m, h, d)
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
	aW = Fn3989(m, 16804742)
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
	Fn1137(m, x, t, u)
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
func Fn5014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, am, an, ao, ap, aq, j, ar, as, at, au, av, n, v, k, O int32
	var P, aw, ax, ay, az, aA, aB, aC, o, aD, aE, Q, p, f, aF, R int32
	var g, d, S, aG, aH, q, aI, T, aJ, aK, e, aL, aM, U, aN, aO int32
	var V, w, W, X, Y, Z, aa, aP, ab, ac, ad, aQ, aR, x, aS, ae int32
	var aT, aU, aV, aW, aX, y, aY, aZ, a0, c, z, af, a1, a2, a3, a4 int32
	var a5, a6, a7, r, a8, s, a9, ag, A, B, ba, ah, ai, C, bb, aj int32
	var bc, bd, t, be, h, i, bf, bg, ak, bh, al, D, E, bi, bj, bk int32
	var F, G, H, bl, bm, bn, bo, bp, bq, I, br, bs, bt, bu, bv, J int32
	var K, L, N, bw, bx, by, bz, bA, bB, l, bC, bD, bE int32
	u = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	n = l0
	v = l1
	k = l2
	O = u
	P = u
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	o = u
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	p = O
	f = P
i:
	aF = m.G1
	if p != 0 {
		goto j
	}
	R = 1
k:
	if R != 0 {
		goto l
	}
	Y = n
	Z = v
	aa = p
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
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = ar
	v = av
	k = as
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
	l = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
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
	o = aC
	goto g
h:
	aE = m.G0
	Q = aE - 16
	m.G0 = Q
	p = base.B2i32(n <= 0)
	f = Q
	goto i
j:
	R = aF
	goto k
l:
	g = n
	d = v
	S = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto v
	}
	q = S
w:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(o == T) != 0 {
		goto x
	}
	e = q
y:
	aL = m.G1
	if aL|e == 0 {
		ab = g
		ac = d
		ad = e
		goto o
	}
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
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
	q = f + 12
	goto w
x:
	m.StepsLeft = b - 1
	aJ = Fn4359(m, q)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = g
		K = d
		L = q
		N = 0
		goto b
	}
	e = aJ
	goto y
z:
	m.StepsLeft = b - 1
	Fn5003(m, k, e)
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
	return k
p:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = aR
	goto q
r:
	ae = 0
	aT = m.G1
	if aT == 2 {
		goto D
	}
	c = k
	z = x
	af = ae
E:
	a1 = m.G1
	if a1 == 2 {
		goto F
	}
	r = ae
G:
	a8 = m.G1
	if a8 != 0 {
		goto H
	}
	s = base.B2i32(c == 0)
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	C = s
K:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(r == aj) != 0 {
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
	h = c
	i = t
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(r == 1) != 0 {
		goto O
	}
	al = i
P:
	D = h
	E = al
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(r == 2) != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aY
	z = a0
	af = aZ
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
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = z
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
	r = a7
	goto G
H:
	s = af
	goto I
J:
	if s != 0 {
		h = c
		i = s
		goto a
	}
	ag = c & 3
	if ag != 0 {
		h = c
		i = ag
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&8223 == 8194 {
		goto U
	}
	ai = base.B2i32(A&31 != 3)
	if A&31 != 3 {
		h = c
		i = ai
		goto a
	}
	C = ai
	goto K
U:
	B = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba&30 == 2 {
		goto V
	}
	ah = c
W:
	h = ah
	i = B
	goto a
V:
	ah = B
	goto W
L:
	m.StepsLeft = b - 1
	bc = Fn3987(m, 16910088, 41)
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
	bg = Fn3987(m, 16909900, 40)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bh = m.G1
	if bh == ak {
		F = h
		G = i
		H = ak
		goto c
	}
	al = bg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1137(m, E, D, z)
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
func Fn5015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, az, aA, aB, aC, aD, q, aE, aF, aG, aH, r, s, I, Z, aI int32
	var aJ, aK, aL, aM, aN, aO, f, aP, aQ, t, u, v, aR, aa, aS, aT int32
	var d, aU, aV, w, aW, J, aX, aY, aZ, a0, a1, x, a2, a3, a4, a5 int32
	var g, K, ab, ac, a6, a7, a8, a9, ba, bb, bc, L, bd, be, ad, ae int32
	var y, N, bf, af, bg, bh, O, bi, ag, bj, bk, ah, ai, bl, bm, bn int32
	var bo, bp, bq, z, br, bs, bt, aj, bu, bv, A, bw, P, bx, by, bz int32
	var bA, bB, Q, bC, bD, bE, c, ak, al, bF, bG, bH, bI, bJ, bK, bL int32
	var i, bM, bN, am, R, j, bO, bP, an, ao, ap, B, bQ, aq, bR, bS int32
	var S, bT, h, ar, bU, as, bV, e, k, bW, bX, at, bY, C, bZ, T int32
	var D, b0, b1, b2, au, U, av, b3, V, aw, b4, b5, W, b6, b7, b8 int32
	var E, F, G, b9, ca, cb, cc, cd, ce, X, cf, cg, ch, ax, ci, l int32
	var cj, ck, cl, cm, cn, ay, co, n, o, p, cp, cq, cr, cs, ct, cu int32
	var H, cv, cw, cx int32
	Y = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	r = l0
	s = l1
	I = l2
	Z = Y
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	f = Y
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	u = I
	v = Z
l:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(f == aa) != 0 {
		goto m
	}
	d = u
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	w = s
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	A = w
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	l = A
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto y
	}
	ay = d
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aE
	s = aH
	I = aF
	Z = aG
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = p
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto j
k:
	aQ = m.G0
	t = aQ - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	u = t + 12
	v = t
	goto l
m:
	m.StepsLeft = b - 1
	aS = Fn4359(m, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		n = s
		o = u
		p = 0
		goto a
	}
	d = aS
	goto n
o:
	if d != 0 {
		A = s
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = aV
	goto p
q:
	J = 0
	aX = m.G1
	if aX == 2 {
		goto B
	}
	g = r
	K = w
	ab = J
	ac = J
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	L = J
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	y = ab
	N = ac
G:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(L == af) != 0 {
		goto H
	}
	O = y
I:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(L == 1) != 0 {
		goto J
	}
K:
	bk = m.G1
	if bk == 0 {
		goto L
	}
M:
	aj = 1
	bu = m.G1
	if bu == aj {
		n = w
		o = d
		p = aj
		goto a
	}
	goto r
B:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = a2
	K = a5
	ab = a3
	ac = a4
	goto C
e:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	goto M
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	L = bc
	goto E
F:
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be&31 != 3 {
		goto c
	}
	ad = 41
	ae = 16910088
N:
	y = ae
	N = ad
	goto G
c:
	ad = 40
	ae = 16909900
	goto N
H:
	m.StepsLeft = b - 1
	bg = Fn3987(m, y, N)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ah = y
		ai = 0
		goto e
	}
	O = bg
	goto I
J:
	m.StepsLeft = b - 1
	Fn1137(m, O, g, K)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bj = m.G1
	if bj == ag {
		ah = O
		ai = ag
		goto e
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	P = 0
	bx = m.G1
	if bx == 2 {
		goto O
	}
	c = A
	ak = P
	al = P
P:
	bF = m.G1
	if bF == 2 {
		goto Q
	}
	i = P
R:
	bM = m.G1
	if bM == 0 {
		goto S
	}
	R = ak
	j = al
T:
	bO = m.G1
	if bO|R == 0 {
		goto U
	}
	B = R
V:
	bQ = m.G1
	aq = 0
	if base.B2i32(bQ == aq)|base.B2i32(i == aq) != 0 {
		goto W
	}
	S = c
X:
	bT = m.G1
	if bT == 0 {
		U = S
		av = B
		goto Y
	}
	h = S
	ar = B
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	e = h
	k = ar
d:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto ab
	}
	C = k
ac:
	bZ = m.G1
	if base.B2i32(bZ == 0)&base.B2i32(C == 2) != 0 {
		V = e
		aw = C
		goto ad
	}
	T = e
	D = C
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto af
	}
	au = T
ag:
	U = au
	av = D
Y:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	V = U
	aw = av
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	W = V
aj:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto ak
	}
al:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		n = A
		o = d
		p = 2
		goto a
	}
	l = ax
	goto v
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = bC
	ak = bE
	al = bD
	goto P
b:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = G
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = j
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	ax = 0
	goto f
Q:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	i = bL
	goto R
S:
	bN = m.G0
	am = bN - 16
	m.G0 = am
	R = base.B2i32(c&255 == 14)
	j = am
	goto T
U:
	bP = base.B2i32(c == 0)
	if c == 0 {
		e = c
		k = bP
		goto d
	}
	an = c & 3
	if an != 0 {
		e = c
		k = an
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = base.B2i32(ao&31 != 20)
	if ao&31 != 20 {
		h = c
		ar = ap
		goto Z
	}
	B = ap
	goto V
W:
	m.StepsLeft = b - 1
	bR = Fn4335(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		E = c
		F = B
		G = 0
		goto b
	}
	S = bR
	goto X
aa:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = base.B2i32(as&31 != 5)
	if as&31 != 5 {
		e = h
		k = bV
		goto d
	}
	T = h
	D = h
	goto ae
ab:
	m.StepsLeft = b - 1
	bX = Fn2847(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	at = 1
	bY = m.G1
	if bY == at {
		E = e
		F = k
		G = at
		goto b
	}
	C = bX
	goto ac
af:
	m.StepsLeft = b - 1
	b1 = Fn4344(m, D)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		E = T
		F = D
		G = 2
		goto b
	}
	au = b1
	goto ag
ah:
	m.G0 = j + 16
	ax = U
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	W = b5
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, W, 16831385, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		E = W
		F = aw
		G = 3
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn5005(m, r, l, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = l
		o = d
		p = 3
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	cm = Fn4347(m, l)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = l
		o = d
		p = 4
		goto a
	}
	ay = cm
	goto z
A:
	m.G0 = v + 16
	m.StepsLeft = b
	return ay
}
func Fn5065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, z, A int32
	var B, j, O, r, s, at, au, av, aw, ax, ay, az, C, aA, aB, d int32
	var P, D, t, aC, Q, u, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL int32
	var aM, aN, k, l, n, o, R, S, aO, aP, aQ, aR, aS, aT, aU, v int32
	var aV, aW, T, p, e, aX, U, aY, aZ, w, a0, V, a1, a2, h, a3 int32
	var W, E, a4, a5, x, a6, X, a7, a8, Y, Z, a9, ba, F, G, bb int32
	var bc, bd, H, I, J, K, be, bf, bg, bh, bi, bj, i, bk, bl, bm int32
	var aa, bn, q, bo, bp, bq, L, N, br, bs, ab, bt, ac, bu, ad, ae int32
	var af, ag, bv, bw, bx, by, bz, bA, f, bB, bC, bD int32
	y = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	z = l0
	A = l1
	B = l2
	j = l3
	O = y
	r = y
	s = 3073
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	C = y
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	D = z
	t = O
i:
	aC = m.G1
	Q = 0
	if base.B2i32(aC == Q)|base.B2i32(C == Q) != 0 {
		goto j
	}
	q = r
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	L = D
	N = s
m:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(C == 1) != 0 {
		goto n
	}
	ac = j
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = am
	A = ap
	B = aq
	j = ar
	O = as
	r = ao
	s = an
	goto e
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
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
	C = az
	goto g
h:
	aB = m.G0
	d = aB - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	P = j & 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	D = P
	t = d
	goto i
j:
	u = 0
	aD = m.G1
	if aD == 2 {
		goto q
	}
	k = A
	l = B
	n = u
	o = -1
	R = u
	S = u
r:
	aO = m.G1
	if aO == 2 {
		goto s
	}
	v = u
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	p = R
	e = S
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	w = p
x:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(v == V) != 0 {
		goto y
	}
	h = w
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	E = h
B:
	a4 = m.G1
	if a4 == 0 {
		goto C
	}
	x = k
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(v == 1) != 0 {
		goto E
	}
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	Y = x
	Z = E
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	F = Y
	G = l
J:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(v == 2) != 0 {
		goto K
	}
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		ad = D
		ae = r
		af = s
		ag = 0
		goto b
	}
	q = aa
	goto k
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aI
	l = aN
	n = aJ
	o = aK
	R = aL
	S = aM
	goto r
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = K
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	aa = 0
	goto c
s:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	v = aU
	goto t
u:
	aW = m.G0
	T = aW - 32
	m.G0 = T
	p = base.B2i32(uint32(n-65536) <= 4294901758)
	e = T
	goto v
w:
	if p != 0 {
		E = p
		goto B
	}
	if uint32(o-65536) <= 4294901758 {
		Y = k
		Z = p
		goto H
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aZ = Fn5121(m, U, aY)
	a = m.M
	b = m.StepsLeft
	w = aZ
	goto x
y:
	m.StepsLeft = b - 1
	a1 = Fn1861(m, 4, w)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		H = k
		I = l
		J = w
		K = 0
		goto a
	}
	h = a1
	goto z
A:
	W = 16
	*(*int32)(unsafe.Add(a, uint32(h+W))) = n&65535 | o<<(uint(W)%32)
	*(*int32)(unsafe.Add(a, uint32(h+12))) = l
	*(*int32)(unsafe.Add(a, uint32(h+8))) = k
	m.G0 = e + 32
	aa = h
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	a5 = *(*int32)(unsafe.Add(a, _consts[55]))
	x = a5
	goto D
E:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16863135, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	a7 = m.G1
	if a7 == X {
		H = x
		I = l
		J = E
		K = X
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	ba = *(*int32)(unsafe.Add(a, _consts[55]))
	F = ba
	G = e + 16
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16863094, G)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		H = F
		I = G
		J = Z
		K = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if j&2 != 0 {
		goto N
	}
O:
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	L = t + 12
	N = bq
	goto m
N:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bp | 65536
	goto O
n:
	m.StepsLeft = b - 1
	bs = Fn5061(m, 2859, L, q, N)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bt = m.G1
	if bt == ab {
		ad = L
		ae = q
		af = N
		ag = ab
		goto b
	}
	ac = bs
	goto o
p:
	m.G0 = t + 32
	m.StepsLeft = b
	return ac
}
func Fn5096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ai, aj, ak, al, am, i, an, ao, ap, aq, f, c, g, Q, ar int32
	var as, at, au, av, aw, ax, h, ay, R, az, j, S, aA, T, aB, aC int32
	var aD, k, l, aE, aF, U, aG, V, aH, aI, aJ, n, o, aK, x, aL int32
	var aM, aN, aO, aP, y, aQ, aR, aS, d, z, p, aT, aU, aV, aW, aX int32
	var aY, aZ, q, a0, A, a1, B, W, X, Y, a2, a3, Z, a4, a5, aa int32
	var a6, a7, a8, a9, ba, C, bb, bc, bd, be, bf, bg, D, bh, bi, bj int32
	var ab, bk, ac, bl, bm, bn, E, F, bo, G, bp, bq, br, bs, bt, H int32
	var bu, bv, bw, e, I, J, bx, by, bz, bA, bB, bC, bD, r, bE, K int32
	var bF, L, ad, ae, af, bG, bH, ag, bI, bJ, ah, bK, bL, bM, bN, bO int32
	var N, bP, bQ, bR, bS, bT, bU, O, bV, bW, bX, bY, bZ, s, t, u int32
	var v, b0, b1, b2, b3, b4, b5, w, b6, b7, b8 int32
	P = 0
	ai = m.G1
	if ai == 2 {
		goto j
	}
	f = l0
	c = l1
	g = l2
	Q = P
k:
	ar = m.G1
	if ar == 2 {
		goto l
	}
	h = P
m:
	ay = m.G1
	R = 1
	az = m.G1
	if az != 0 {
		goto n
	}
	j = base.B2i32(R < f)
o:
	if j != 0 {
		goto p
	}
	S = R
q:
	if S != 0 {
		goto r
	}
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	k = f
	l = j
u:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	V = k
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	n = V
	o = l
y:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	ac = n
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	E = ac
	F = c
C:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bZ = m.G1
	if bZ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = an
	c = aq
	g = ao
	Q = ap
	goto k
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = v
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	m.StepsLeft = b
	return 0
l:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto m
n:
	j = Q
	goto o
p:
	S = ay
	goto q
r:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(h == T) != 0 {
		goto G
	}
H:
	aC = m.G1
	if aC == 0 {
		goto I
	}
	goto s
G:
	m.StepsLeft = b - 1
	Fn4903(m, f, 2, -1)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		s = f
		t = c
		u = j
		v = 0
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k = f - 2
	l = c + 8
	goto u
v:
	m.StepsLeft = b - 1
	aF = Fn5036(m, k, l, 0)
	a = m.M
	b = m.StepsLeft
	U = 1
	aG = m.G1
	if aG == U {
		s = k
		t = c
		u = l
		v = U
		goto a
	}
	V = aF
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	n = aJ
	o = aI
	goto y
z:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto J
	}
	d = g
	z = n
	p = o
K:
	aT = m.G1
	if aT == 2 {
		goto L
	}
	q = x
M:
	a0 = m.G1
	if a0 != 0 {
		goto N
	}
	A = base.B2i32(d == 0)
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	X = A
	Y = x
Q:
	a2 = m.G1
	if a2 == 0 {
		goto R
	}
S:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(q == Z) != 0 {
		goto T
	}
d:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto U
	}
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(q == 2) != 0 {
		goto X
	}
Y:
	ba = m.G1
	if ba == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bk = m.G1
	if bk == 1 {
		s = n
		t = c
		u = o
		v = 2
		goto a
	}
	ac = ab
	goto A
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = aQ
	z = aR
	p = aS
	goto K
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	ab = 0
	goto h
L:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = aZ
	goto M
N:
	A = x
	goto O
P:
	if A != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	W = B & 31
	if W == 27 {
		goto b
	}
	if B&2048 != 0 {
		goto b
	}
	X = B
	Y = base.B2i32(W != 5)
	goto Q
R:
	if Y != 0 {
		goto d
	}
	if X&49152 == 0 {
		goto d
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		C = 0
		goto e
	}
	goto d
U:
	m.StepsLeft = b - 1
	Fn4817(m, d, z, p)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a6 = m.G1
	if a6 == aa {
		C = aa
		goto e
	}
	goto V
W:
	ab = p
	goto h
X:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		C = 2
		goto e
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bn = *(*int32)(unsafe.Add(a, _consts[57]))
	E = bn
	F = bm
	goto C
D:
	G = 0
	bp = m.G1
	if bp == 2 {
		goto aa
	}
	e = g
	I = E
	J = F
ab:
	bx = m.G1
	if bx == 2 {
		goto ac
	}
	r = G
ad:
	bE = m.G1
	if bE != 0 {
		goto ae
	}
	K = base.B2i32(e == 0)
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	ae = K
	af = G
ah:
	bG = m.G1
	if bG == 0 {
		goto ai
	}
aj:
	bH = m.G1
	ag = 0
	if base.B2i32(bH == ag)|base.B2i32(r == ag) != 0 {
		goto ak
	}
f:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(r == 1) != 0 {
		goto al
	}
am:
	bL = m.G1
	if bL == 0 {
		goto i
	}
c:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(r == 2) != 0 {
		goto an
	}
ao:
	bO = m.G1
	if bO == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bY = m.G1
	if bY == 1 {
		s = E
		t = F
		u = o
		v = 3
		goto a
	}
	goto E
aa:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = bu
	I = bv
	J = bw
	goto ab
g:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = N
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = J
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	goto i
ac:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	r = bD
	goto ad
ae:
	K = G
	goto af
ag:
	if K != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = L & 31
	if ad == 27 {
		goto c
	}
	if L&2048 != 0 {
		goto c
	}
	ae = L
	af = base.B2i32(ad != 5)
	goto ah
ai:
	if af != 0 {
		goto f
	}
	if ae&49152 == 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4019(m, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		N = 0
		goto g
	}
	goto f
al:
	m.StepsLeft = b - 1
	Fn4817(m, e, I, J)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bK = m.G1
	if bK == ah {
		N = ah
		goto g
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		N = 2
		goto g
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b
	return g
}
func Fn5116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, C, D, E, F, G, c, H, I, J, K, L, N, O, f, e int32
	var g, h, i, j, r, P, Q, R, S, T, U, V, p, W, X, k int32
	var s, Y, Z, aa, t, ab, l, u, v, ac, w, x, ad, ae, q, af int32
	var n, ag, ah, y, ai, z, aj, A, B, ak, al, am, an, ao, ap, d int32
	var aq, ar, as int32
	o = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	f = l0
	e = l1
	g = l2
	h = l3
	i = l4
	j = l5
	r = o
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	p = o
f:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto g
	}
	k = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if s != 3 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	k = aa
	goto h
c:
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
	f = H
	e = I
	g = J
	h = K
	i = L
	j = N
	r = O
	goto d
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 28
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
	p = V
	goto f
g:
	l = r
	u = o
j:
	if u != 0 {
		goto k
	}
	v = 1
l:
	if v != 0 {
		goto m
	}
	n = f
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	z = n
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	l = t
	u = base.B2i32(ab&1 == 0)
	goto j
r:
	t = 10
	goto b
i:
	if s == 2 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	t = Y
	goto b
k:
	v = W
	goto l
m:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(p == w) != 0 {
		goto s
	}
	q = f
t:
	af = m.G1
	if af == 0 {
		goto u
	}
	n = q
	goto n
s:
	x = 0
	m.StepsLeft = b - 1
	ad = Fn5117(m, f, e, l, g, h, i, j, x)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		A = f
		B = x
		goto a
	}
	q = ad
	goto t
u:
	m.StepsLeft = b
	return q
o:
	m.StepsLeft = b - 1
	ah = Fn5118(m, n, e, l, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	y = 1
	ai = m.G1
	if ai == y {
		A = n
		B = y
		goto a
	}
	z = ah
	goto p
q:
	m.StepsLeft = b
	return z
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, d, J, K, L, N, O, h, e, p, q int32
	var r, P, Q, R, S, T, U, V, i, W, s, t, j, u, X, Y int32
	var v, c, w, k, l, Z, aa, ab, x, ac, ad, ae, n, o, af, y int32
	var ag, ah, z, A, B, C, D, ai, aj, ak, al, am, an, f, ao, ap int32
	var aq int32
	g = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	h = l0
	e = l1
	p = l2
	q = g
	r = g
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	i = g
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	c = p
	w = g
	k = q
	l = r
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
j:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(i == x) != 0 {
		goto k
	}
l:
	ad = m.G1
	if ad == 0 {
		goto m
	}
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	n = h
	o = e
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = J
	e = K
	p = L
	q = O
	r = N
	goto d
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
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
	i = V
	goto f
g:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = s + 8
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j + 28
	u = j + 32
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	c = v
	w = base.B2i32(v == 0)
	k = X
	l = s
	goto h
i:
	if w != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 == 8 {
		goto n
	}
b:
	goto j
k:
	m.StepsLeft = b - 1
	Fn1019(m, c, 8)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		B = h
		C = e
		D = 0
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n = h - 1
	o = e + 4
	goto p
q:
	m.StepsLeft = b - 1
	Fn1686(m, n, o, c)
	a = m.M
	b = m.StepsLeft
	y = 1
	ag = m.G1
	if ag == y {
		B = n
		C = o
		D = y
		goto a
	}
	goto r
s:
	z = l + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A+4))) = k
	*(*int32)(unsafe.Add(a, uint32(z))) = A - 28
	m.StepsLeft = b
	return c
}
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, C, D, E, F, G, b, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, h, d, i, s, t, u, v, w, x, y, T, U, V int32
	var W, X, Y, Z, z, aa, ab, ac, ad, ae, af, ag, ah, ai, j, k int32
	var l, n, o, p, q, r, aj, A, ak, al, B, am, an, ao, ap, aq int32
	var ar, as, c, at, au, av int32
	e = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	s = e
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
b:
	T = m.G1
	if T == 2 {
		goto c
	}
	z = e
d:
	aa = m.G1
	if aa == 0 {
		goto e
	}
	j = d
	k = s
	l = t
	n = u
	o = v
	p = w
	q = x
	r = y
f:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(z == A) != 0 {
		goto g
	}
	B = g
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = H
	h = I
	d = J
	i = K
	s = S
	t = L
	u = N
	v = O
	w = P
	x = Q
	y = R
	goto b
j:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 44
	m.StepsLeft = f
	return 0
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = Z
	goto d
e:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = ai
	k = ah
	l = ab
	n = ac
	o = ad
	p = ae
	q = af
	r = ag
	goto f
g:
	m.StepsLeft = f - 1
	ak = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, k, j)
	a = m.M
	f = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto j
	}
	B = ak
	goto h
i:
	m.StepsLeft = f
	return B
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, O, P, Q, R, S, d, T, U, V, W, X, Y, Z, h, x int32
	var c, k, l, n, o, aa, ab, ac, ad, ae, af, ag, p, ah, ai, i int32
	var aj, ak, y, z, al, A, B, am, j, q, an, C, D, ao, ap, f int32
	var r, aq, ar, as, at, au, av, s, t, u, v, w, aw, ax, E, ay int32
	var F, az, G, H, I, J, K, L, N, aA, aB, aC, aD, aE, aF, e int32
	var aG, aH, aI int32
	g = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	h = l0
	x = l1
	c = l2
	k = l3
	l = g
	n = g
	o = g
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	p = g
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	i = x
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	j = h
	q = i
j:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(p == C) != 0 {
		goto k
	}
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	f = j
	r = q
a:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	s = r
	t = c
	u = l
	v = n
	w = o
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	F = f
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 28
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = T
	x = U
	c = V
	k = W
	l = Z
	n = X
	o = Y
	goto d
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = N
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 28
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
	p = ag
	goto f
g:
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	i = ai
	goto h
i:
	if i != 0 {
		f = h
		r = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	al = *(*int32)(unsafe.Add(a, uint32(y+16)))
	A = *(*int32)(unsafe.Add(a, uint32(al+20)))
	B = base.B2i32(z == A)
	if z == A {
		f = h
		r = B
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	j = am
	q = B
	goto j
k:
	D = 0
	m.StepsLeft = b - 1
	Fn1016(m, j, 16805131, D)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		G = j
		H = q
		I = c
		J = l
		K = n
		L = o
		N = D
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = ar
	t = av
	u = au
	v = as
	w = at
	goto o
p:
	m.StepsLeft = b - 1
	ax = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, s, v, w, u, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	ay = m.G1
	if ay == E {
		G = f
		H = s
		I = t
		J = u
		K = v
		L = w
		N = E
		goto b
	}
	F = ax
	goto q
r:
	m.StepsLeft = b
	return F
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, D, E, F, G, H, b, I, J, K, L, N, O, P, Q, R int32
	var S, T, g, s, c, h, t, u, v, w, x, y, z, U, V, W int32
	var X, Y, Z, aa, A, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, i int32
	var j, k, l, n, o, p, q, r, al, B, am, an, C, ao, ap, aq int32
	var ar, as, at, au, d, av, aw, ax int32
	e = 0
	D = m.G1
	if D == 2 {
		goto a
	}
	g = l0
	s = l1
	c = l2
	h = l3
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	A = e
d:
	ab = m.G1
	if ab == 0 {
		goto e
	}
	i = s
	j = c
	k = t
	l = u
	n = v
	o = w
	p = x
	q = y
	r = z
f:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(A == B) != 0 {
		goto g
	}
	C = g
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 44
	H = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = I
	s = J
	c = K
	h = L
	t = T
	u = N
	v = O
	w = P
	x = Q
	y = R
	z = S
	goto b
j:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 44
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
	A = aa
	goto d
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+32)))
	i = ac
	j = ak
	k = aj
	l = ad
	n = ae
	o = af
	p = ag
	q = ah
	r = ai
	goto f
g:
	m.StepsLeft = f - 1
	am = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, k, j)
	a = m.M
	f = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto j
	}
	C = am
	goto h
i:
	m.StepsLeft = f
	return C
}
func Fn5336(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, T, U, V, W, f, X, Y, Z, aa, ab, c, E, v, F int32
	var w, ac, ad, ae, af, ag, ah, ai, g, aj, G, l, x, ak, H, d int32
	var y, h, I, al, am, n, an, J, ao, ap, K, i, j, aq, L, ar int32
	var N, as, at, O, z, P, Q, A, B, R, C, au, av, o, aw, ax int32
	var ay, az, D, aA, aB, p, q, r, s, t, u, aC, aD, aE, aF, aG int32
	var aH, k, aI, aJ, aK int32
	e = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	E = e
	v = e
	F = e
	w = e
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = e
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	l = E
	x = F
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	H = l
j:
	d = H
	y = v
	h = x
	I = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = m.G1
	if al == 0 {
		goto l
	}
	n = I
m:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(g == J) != 0 {
		goto n
	}
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	i = y
	j = n
q:
	aq = m.G1
	L = 0
	if i&base.B2i32(aq == L) == L {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	P = d
	Q = h
u:
	A = P
	B = i
	R = Q
	C = j
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	o = R
x:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	D = c
B:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = X
	E = Y
	v = ab
	F = Z
	w = aa
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(G == 0)
	x = G
	goto h
i:
	if l != 0 {
		A = l
		B = v
		R = x
		C = w
		goto v
	}
	H = c + 16
	goto j
l:
	am = *(*int32)(unsafe.Add(a, uint32(d-4)))
	n = am
	goto m
n:
	m.StepsLeft = b - 1
	Fn1469(m, n)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = c
		q = d
		r = y
		s = h
		t = n
		u = 0
		goto a
	}
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	i = base.B2i32(K == 0)
	j = K
	goto q
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	goto s
D:
	m.StepsLeft = b - 1
	Fn1466(m, j)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		p = c
		q = d
		r = i
		s = h
		t = j
		u = N
		goto a
	}
	goto E
t:
	O = d + 12
	z = h - 1
	if z != 0 {
		d = O
		y = i
		h = z
		I = j
		goto k
	}
	P = O
	Q = z
	goto u
w:
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn1466(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = c
		q = A
		r = B
		s = o
		t = C
		u = 2
		goto a
	}
	goto z
A:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = az
	goto B
C:
	m.StepsLeft = b - 1
	Fn1466(m, D)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = D
		q = A
		r = B
		s = o
		t = C
		u = 3
		goto a
	}
	goto b
	goto b
}
func Fn5343(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, J, K, L, N, e, O, P, Q, R, S, p, q, r, s int32
	var t, T, U, V, W, X, Y, Z, u, aa, v, w, x, ab, y, ac int32
	var h, z, ad, i, g, j, k, ae, af, A, ag, B, l, n, ah, C int32
	var ai, aj, ak, al, am, D, an, ao, c, E, ap, aq, o, ar, as, at int32
	var au, av, aw, ax, ay, F, az, aA, aB, aC, aD, aE, aF, aG, aH, G int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV, aW int32
	var aX, aY, f, aZ, a0, a1 int32
	d = 0
	I = m.G1
	if I == 2 {
		goto e
	}
	p = d
	q = d
	r = d
	s = d
	t = d
f:
	T = m.G1
	if T == 2 {
		goto g
	}
	u = d
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	i = p
	g = q
	j = r
	k = s
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	l = k
	n = t
l:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(u == C) != 0 {
		goto m
	}
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
b:
	aR = m.G1
	if aR == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = S
	q = O
	r = P
	s = Q
	t = R
	goto f
r:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return
g:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = Z
	goto h
i:
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if w != 0 {
		h = w
		goto c
	}
	x = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if y == x {
		h = x
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y+12)))
	h = ac
c:
	z = v + 45
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	i = z
	g = v
	j = h
	k = base.B2i32(ad != 1)
	goto j
k:
	if k != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	A = af + 28
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50]))) = 0
	l = A
	n = B + 88
	goto l
m:
	ai = m.G1
	if ai == 2 {
		goto s
	}
	c = n
	E = 0
t:
	ap = m.G0
	aq = m.G1
	if aq != 0 {
		goto u
	}
	o = ap
v:
	ar = m.G1
	as = m.G1
	if as == 2 {
		goto w
	}
	F = 0
x:
	if base.B2i32(ar == 0)|base.B2i32(F == 0) != 0 {
		goto y
	}
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = m.G1
	if aL == 1 {
		goto r
	}
	goto n
B:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	goto d
s:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = an
	E = ao
	goto t
u:
	o = E
	goto v
w:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto x
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	switch az {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 3:
		goto E
	}
	m.StepsLeft = b - 1
	Fn5941(m, 16912567, 16864219, 108, 16825460)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	if aA == 1 {
		goto B
	}
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 6152
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	m.StepsLeft = b - 1
	Fn6071(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = 2
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto a
D:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = 2
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto a
A:
	m.G0 = o
	goto d
o:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+24)))
	aP = m.G0
	*(*int32)(unsafe.Add(a, uint32(aO+80))) = aP - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aQ != 0 {
		goto F
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = j
	H = g + 36
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
	goto q
}
func Fn5348(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, S, T, U, V, W, i, X, Y, Z, c, v, w, aa, ab, ac int32
	var ad, ae, af, ag, x, ah, y, ai, aj, z, j, ak, k, h, al, A int32
	var d, l, am, an, B, C, e, D, n, E, F, o, G, ao, ap, p int32
	var H, I, aq, ar, J, q, r, as, K, at, au, av, L, N, f, O int32
	var s, P, Q, t, R, aw, ax, ay, az, aA, aB, u, aC, aD, aE int32
	g = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	c = l0
	v = g
	w = g
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	x = g
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	z = g
	j = v
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	q = j
	r = w
l:
	as = m.G1
	K = 0
	if base.B2i32(as == K)|base.B2i32(x == K) != 0 {
		goto m
	}
a:
	au = m.G1
	if au == 0 {
		goto n
	}
d:
	av = m.G1
	if av == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = X
	v = Y
	w = Z
	goto f
q:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	m.StepsLeft = b
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = ag
	goto h
i:
	y = c + 12
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = y
	j = aj
	goto j
k:
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(k)
	h = c + 4
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 0 {
		goto r
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if ar != 0 {
		goto d
	}
	J = k
s:
	q = J
	r = al
	goto l
r:
	d = A
	l = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if am&2 != 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao | ap
	p = d + 16
v:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H != 0 {
		d = H
		l = p
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if aq == 0 {
		J = I
		goto s
	}
	if I != 0 {
		goto a
	}
	goto d
u:
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[22]))
	if B != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
b:
	p = l
	goto v
w:
	C = *(*int32)(unsafe.Add(a, uint32(B+552)))
	m.StepsLeft = b - 1
	e = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	D = C + 4
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(n) < uint32(e) {
		goto x
	}
	E = e
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = n - E
	F = C + 632
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(o) < uint32(e) {
		goto z
	}
	G = e
A:
	*(*int32)(unsafe.Add(a, uint32(F))) = o - G
	goto b
x:
	E = n
	goto y
z:
	G = o
	goto A
m:
	m.StepsLeft = b - 1
	Fn5349(m, r, q)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto q
	}
	goto a
n:
	m.StepsLeft = b
	return
o:
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	if L != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
c:
	goto p
B:
	N = *(*int32)(unsafe.Add(a, uint32(L+552)))
	m.StepsLeft = b - 1
	f = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto c
	}
	O = N + 4
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(s) < uint32(f) {
		goto C
	}
	P = f
D:
	*(*int32)(unsafe.Add(a, uint32(O))) = s - P
	Q = N + 632
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(t) < uint32(f) {
		goto E
	}
	R = f
F:
	*(*int32)(unsafe.Add(a, uint32(Q))) = t - R
	goto c
C:
	P = s
	goto D
E:
	R = t
	goto F
}
func Fn5379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, j, D, E, F, G, H, I, J, e int32
	var K, L, k, d, l, N, O, c, n, P, o, Q, p, R, f, S int32
	var q, r, T, U, s, V, W, g, X, t, Y, Z, u, aa, ab, ac int32
	var h, i, ad, ae, af, ag, ah, v, ai, aj, ak, al, am int32
	w = m.G1
	if w == 2 {
		goto c
	}
	j = l0
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	e = 0
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	d = j
	l = l1
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	f = d
j:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(e == q) != 0 {
		goto k
	}
l:
	U = m.G1
	if U == 0 {
		goto m
	}
	s = f
n:
	V = m.G1
	if V == 0 {
		goto o
	}
	g = s
p:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
	u = g
t:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	ac = m.G1
	if ac == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + v
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + v
	m.StepsLeft = b
	return 0
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	e = J
	goto f
g:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(L+56)))
	d = k
	l = base.B2i32(k == 0)
	goto h
i:
	if l != 0 {
		R = *(*int32)(unsafe.Add(a, _consts[48]))
		f = R
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if O&32 == 0 {
		s = d
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if c == 10 {
		u = c
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if n&61471 == 28698 {
		p = 2
		goto x
	}
b:
	if n&8192 != 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q
x:
	m.StepsLeft = b
	return p
y:
	o = c + 8
	goto z
k:
	r = 0
	m.StepsLeft = b - 1
	Fn1016(m, f, 16850702, r)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		h = f
		i = r
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = *(*int32)(unsafe.Add(a, _consts[48]))
	g = W
	goto p
q:
	m.StepsLeft = b - 1
	Fn1016(m, g, 16784462, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	Y = m.G1
	if Y == t {
		h = g
		i = t
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn1035(m, 16846006, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = u
		i = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, h, Q, R, S, T, d, t, e, u, U int32
	var V, W, X, Y, Z, aa, v, ab, ac, w, x, f, y, z, g, A int32
	var n, B, C, o, D, E, c, F, p, ad, G, ae, af, i, q, ag int32
	var H, ah, ai, r, aj, j, s, ak, I, J, al, am, an, ao, ap, aq int32
	var ar, k, as, at, au int32
	l = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	d = l0
	t = l1
	e = l2
	u = l
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	v = l
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	c = t
	F = l
	p = u
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	i = e
	q = p
j:
	ag = m.G1
	H = 0
	if base.B2i32(ag == H)|base.B2i32(v == H) != 0 {
		goto k
	}
	r = d
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	j = r
	s = i
b:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	I = j
o:
	J = I
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = Q
	t = R
	e = S
	u = T
	goto d
r:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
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
	v = aa
	goto f
g:
	ac = m.G0
	w = ac - 16
	m.G0 = w
	x = e + 8
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f != 0 {
		goto s
	}
t:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	c = w
	F = base.B2i32(E == 10)
	p = E
	goto h
s:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	if y != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto t
u:
	z = *(*int32)(unsafe.Add(a, uint32(y+552)))
	m.StepsLeft = b - 1
	g = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto a
	}
	A = z + 4
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(n) < uint32(g) {
		goto v
	}
	B = g
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = n - B
	C = z + 632
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(o) < uint32(g) {
		goto x
	}
	D = g
y:
	*(*int32)(unsafe.Add(a, uint32(C))) = o - D
	goto a
v:
	B = n
	goto w
x:
	D = o
	goto y
i:
	if F != 0 {
		j = d
		s = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 10 {
		j = d
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	i = af
	q = ae
	goto j
k:
	m.StepsLeft = b - 1
	ah = m.T0[i].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto r
	}
	r = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	J = r
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = j
	I = 2
	goto o
q:
	m.G0 = c + 16
	m.StepsLeft = b
	return J
}
func Fn5461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, v, h, w, i, j, k, l, n, o, c, p, q int32
	var r, d, s, x, t, y, u int32
	e = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 129 {
		goto d
	}
	if l1 < 2 {
		goto a
	}
	f = b + 95
	if uint32(f&255) <= 8 {
		goto e
	}
	if uint32((b+80)&255) <= 71 {
		goto f
	}
	if uint32(b) <= 160 {
		goto g
	}
	l = b + 1
	n = l & 255
	o = base.B2i32(n != l)
	if uint32(n) < 171 {
		q = o
		goto c
	}
	c = o
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if p == 127 {
		d = c
		goto b
	}
	if uint32((p+95)&255) < 159 {
		d = c
		goto b
	}
	return 2
d:
	return 1
a:
	return 0
b:
	if uint32((b+86)&255) <= 5 {
		goto i
	}
	if base.B2i32(uint32(b) < 248)|d == 0 {
		goto j
	}
	if 6 < uint32(f&255) {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if u == 127 {
		goto a
	}
	if uint32((u+95)&255) <= 158 {
		goto a
	}
	return 2
c:
	if b&254 != 168 {
		d = q
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if r == 127 {
		goto a
	}
	if uint32((r+95)&255) < 159 {
		goto a
	}
	return 2
e:
	g = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if uint32((v+g)&255) < 162 {
		q = e
		goto c
	}
	return 2
f:
	h = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if uint32((w+h)&255) < 162 {
		c = e
		goto h
	}
	return 2
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if uint32(i) < 64 {
		goto a
	}
	j = 127
	if i&j != j {
		goto k
	}
	k = 0
l:
	return k
k:
	k = 2
	goto l
i:
	s = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if uint32((x+s)&255) < 162 {
		goto a
	}
	return 2
j:
	t = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	if uint32((y+t)&255) < 162 {
		goto a
	}
	return 2
}
func Fn5594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, ad, ae, c, af, r, k, s, ag, t, ah int32
	var u, ai, aj, v, ak, w, x, al, am, an, ao, ap, aq, ar, y, as int32
	var at, au, av, aw, ax, ay, z, az, aA, d, l, aB, A, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, B, aK, aL, aM, aN, aO, aP, aQ, aR, C, aS int32
	var aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, a3, a4, a5, E, a6 int32
	var a7, e, n, a8, F, a9, ba, bb, bc, bd, be, bf, bg, G, bh, bi int32
	var bj, bk, bl, H, bm, bn, bo, I, bp, bq, br, bs, bt, bu, bv, J int32
	var bw, bx, by, bz, bA, bB, bC, K, bD, bE, f, o, bF, L, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, N, bO, bP, bQ, bR, bS, bT, bU, bV, O int32
	var bW, bX, bY, bZ, b0, b1, b2, P, b3, b4, b5, b6, b7, b8, b9, Q int32
	var ca, cb, g, p, cc, R, cd, ce, cf, cg, ch, ci, cj, ck, S, cl int32
	var cm, cn, co, cp, cq, cr, cs, T, ct, cu, cv, cw, cx, cy, cz, U int32
	var cA, cB, cC, cD, cE, cF, cG, V, cH, cI, h, q, cJ, W, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, X, cS, cT, cU, cV, cW, cX, cY, i, cZ int32
	var c0, c1, c2, c3 int32
	_, _, _, _, _ = aC, a9, bG, cd, cK
	j = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	c = j
c:
	af = m.G1
	if af != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = r
	s = base.B2i32(r == 0)
e:
	ag = m.G1
	if s|ag == 0 {
		goto f
	}
	ak = m.G1
	w = 0
	if base.B2i32(ak == w)|base.B2i32(c == w) != 0 {
		goto g
	}
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
j:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(c == 1) != 0 {
		goto k
	}
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
n:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(c == 2) != 0 {
		goto o
	}
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
r:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(c == 3) != 0 {
		goto s
	}
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(c == 4) != 0 {
		goto w
	}
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
	m.StepsLeft = b
	return
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = i
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	m.StepsLeft = b
	return
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	c = ae
	goto c
d:
	k = j
	s = j
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 0 {
		goto j
	}
	if uint32(t) < uint32(k) {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	u = k - ah
	if u < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5548(m, l2, u)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = ai - aj
	if v < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5548(m, l2, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	x = 0
	al = m.G1
	if al == 2 {
		goto z
	}
	y = x
A:
	as = m.G1
	if as == 2 {
		goto B
	}
	z = x
C:
	az = m.G1
	if az == 0 {
		goto D
	}
	l = y
E:
	aB = m.G1
	A = 0
	if base.B2i32(aB == A)|base.B2i32(z == A) != 0 {
		goto F
	}
G:
	aE = m.G1
	if aE == 0 {
		goto H
	}
I:
	aP = m.G1
	if aP == 1 {
		i = 0
		goto a
	}
	goto h
z:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	y = ar
	goto A
J:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + B
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = l
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + B
	goto I
B:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = ay
	goto C
D:
	aA = m.G0
	d = aA - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16818727
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16864358
	*(*int32)(unsafe.Add(a, uint32(d))) = 16783802
	l = d
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn6012(m, 17843864, 16936608, l)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto J
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = 0
	aS = m.G1
	if aS == 2 {
		goto K
	}
	D = C
L:
	aZ = m.G1
	if aZ == 2 {
		goto M
	}
	E = C
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	n = D
P:
	a8 = m.G1
	F = 0
	if base.B2i32(a8 == F)|base.B2i32(E == F) != 0 {
		goto Q
	}
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
T:
	H = 1
	bm = m.G1
	if bm == H {
		i = H
		goto a
	}
	goto l
K:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	D = aY
	goto L
U:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + G
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + G
	goto T
M:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	E = a5
	goto N
O:
	a7 = m.G0
	e = a7 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16818727
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16864358
	*(*int32)(unsafe.Add(a, uint32(e))) = 16854243
	n = e
	goto P
Q:
	m.StepsLeft = b - 1
	a9 = Fn6012(m, 17843864, 16936608, n)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = 0
	bp = m.G1
	if bp == 2 {
		goto V
	}
	J = I
W:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	K = I
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	o = J
aa:
	bF = m.G1
	L = 0
	if base.B2i32(bF == L)|base.B2i32(K == L) != 0 {
		goto ab
	}
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 1 {
		i = 2
		goto a
	}
	goto p
V:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	J = bv
	goto W
af:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + N
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = o
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + N
	goto ae
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	K = bC
	goto Y
Z:
	bE = m.G0
	f = bE - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16818727
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16864358
	*(*int32)(unsafe.Add(a, uint32(f))) = 16854224
	o = f
	goto aa
ab:
	m.StepsLeft = b - 1
	bG = Fn6012(m, 17843864, 16936608, o)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = 0
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	P = O
ah:
	b3 = m.G1
	if b3 == 2 {
		goto ai
	}
	Q = O
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	p = P
al:
	cc = m.G1
	R = 0
	if base.B2i32(cc == R)|base.B2i32(Q == R) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
ap:
	cq = m.G1
	if cq == 1 {
		i = 3
		goto a
	}
	goto t
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	P = b2
	goto ah
aq:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + S
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = p
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + S
	goto ap
ai:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	Q = b9
	goto aj
ak:
	cb = m.G0
	g = cb - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 22
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16890958
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16864358
	*(*int32)(unsafe.Add(a, uint32(g))) = 16868870
	p = g
	goto al
am:
	m.StepsLeft = b - 1
	cd = Fn6012(m, 17843864, 16936608, p)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	T = 0
	ct = m.G1
	if ct == 2 {
		goto ar
	}
	U = T
as:
	cA = m.G1
	if cA == 2 {
		goto at
	}
	V = T
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	q = U
aw:
	cJ = m.G1
	W = 0
	if base.B2i32(cJ == W)|base.B2i32(V == W) != 0 {
		goto ax
	}
ay:
	cM = m.G1
	if cM == 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 1 {
		i = 4
		goto a
	}
	goto x
ar:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	U = cz
	goto as
aB:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + X
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + X
	goto aA
at:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	V = cG
	goto au
av:
	cI = m.G0
	h = cI - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 22
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16890958
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16864358
	*(*int32)(unsafe.Add(a, uint32(h))) = 16868870
	q = h
	goto aw
ax:
	m.StepsLeft = b - 1
	cK = Fn6012(m, 17843864, 16936608, q)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, W, X, Y, Z, e, aa, ab, ac, ad, ae, u, g, h, v int32
	var w, af, ag, ah, ai, aj, ak, al, n, am, x, an, i, j, k, ao int32
	var ap, y, z, aq, ar, as, at, au, av, aw, A, ax, ay, az, aA, aB int32
	var aC, aD, B, aE, aF, c, o, aG, C, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, D, aP, aQ, aR, aS, aT, aU, aV, aW, E, p, aX, aY, q, aZ int32
	var a0, F, a1, a2, a3, a4, a5, a6, a7, G, a8, a9, ba, bb, bc, bd int32
	var be, H, bf, bg, d, r, bh, I, bi, bj, bk, bl, bm, bn, bo, bp int32
	var J, bq, br, bs, bt, bu, K, bv, bw, bx, L, N, by, O, P, Q int32
	var s, R, bz, bA, bB, t, S, T, U, bC, bD, bE, bF, bG, bH, f int32
	var bI, bJ, bK int32
	_, _ = aH, bi
	l = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	u = l0
	g = l1
	h = l2
	v = l
	w = l
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	n = l
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	i = u
	j = v
	k = w
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
j:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(n == y) != 0 {
		goto k
	}
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
n:
	aW = m.G1
	if aW != 0 {
		goto o
	}
	E = 16
p:
	p = E
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	q = k
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
	}
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
y:
	bx = m.G1
	if bx != 0 {
		goto z
	}
	L = 16
A:
	N = L
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = aa
	g = ab
	h = ac
	v = ae
	w = ad
	goto d
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = U
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = al
	goto f
g:
	x = 40
	an = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	i = x
	j = x
	k = an - 137
	goto h
i:
	switch k {
	case 0:
		goto n
	default:
	case 4, 6:
		p = j
		goto q
	}
	goto j
k:
	z = 0
	aq = m.G1
	if aq == 2 {
		goto D
	}
	A = z
E:
	ax = m.G1
	if ax == 2 {
		goto F
	}
	B = z
G:
	aE = m.G1
	if aE == 0 {
		goto H
	}
	o = A
I:
	aG = m.G1
	C = 0
	if base.B2i32(aG == C)|base.B2i32(B == C) != 0 {
		goto J
	}
K:
	aJ = m.G1
	if aJ == 0 {
		goto L
	}
M:
	aU = m.G1
	if aU == 1 {
		S = j
		T = k
		U = 0
		goto a
	}
	goto l
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	A = aw
	goto E
N:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + D
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = o
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + D
	goto M
F:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = aD
	goto G
H:
	aF = m.G0
	c = aF - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 321
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835160
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(c))) = 16912678
	o = c
	goto I
J:
	m.StepsLeft = b - 1
	aH = Fn6012(m, 17843864, 16936608, o)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = j
	goto p
r:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	q = aY - 137
	goto s
t:
	switch q {
	case 0:
		goto y
	default:
	case 4, 6:
		N = i
		goto B
	}
	goto u
v:
	F = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	G = F
P:
	a8 = m.G1
	if a8 == 2 {
		goto Q
	}
	H = F
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	r = G
T:
	bh = m.G1
	I = 0
	if base.B2i32(bh == I)|base.B2i32(H == I) != 0 {
		goto U
	}
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
X:
	K = 1
	bv = m.G1
	if bv == K {
		S = p
		T = q
		U = K
		goto a
	}
	goto w
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = a7
	goto P
Y:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + J
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + J
	goto X
Q:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	H = be
	goto R
S:
	bg = m.G0
	d = bg - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 321
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835160
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(d))) = 16912678
	r = d
	goto T
U:
	m.StepsLeft = b - 1
	bi = Fn6012(m, 17843864, 16936608, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	L = i
	goto A
C:
	O = g + p
	P = N + h
	Q = 4
	s = *(*int32)(unsafe.Add(a, uint32(O+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	if uint32(s) < uint32(R) {
		goto Z
	}
	if uint32(R) < uint32(s) {
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	bB = Fn5854(m, bz, bA, s)
	a = m.M
	b = m.StepsLeft
	t = bB
b:
	m.StepsLeft = b
	return t
Z:
	t = -1
	goto b
aa:
	t = 1
	goto b
}
func Fn5623(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, N, O, p, d, q, P, Q, r, e, s, R, S, t, g, u int32
	var v, h, w, x, y, z, i, A, j, T, B, C, U, V, W, f int32
	var D, X, Y, k, E, c, Z, aa, ab, ac, F, ad, G, l, H, I int32
	var ae, n, J, K, L int32
	o = 0
	N = *(*int32)(unsafe.Add(b, uint32(l0+312)))
	if N == 2 {
		O = *(*int32)(unsafe.Add(b, uint32(l0+304)))
		m.StepsLeft = a - 1
		Fn6053(m, O)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+268)))
	if p != 0 {
		d = p
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			q = *(*int32)(unsafe.Add(b, uint32(d)))
			P = int32(*(*uint8)(unsafe.Add(b, uint32(d+20))))
			if P == 1 {
				Q = *(*int32)(unsafe.Add(b, uint32(d+16)))
				m.StepsLeft = a - 1
				Fn6053(m, Q)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn6053(m, d)
			b = m.M
			a = m.StepsLeft
			if q != 0 {
				d = q
				continue
			}
			break
			break
		}
	} else {
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0+256)))
	if r != 0 {
		e = r
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			s = *(*int32)(unsafe.Add(b, uint32(e)))
			R = int32(*(*uint8)(unsafe.Add(b, uint32(e+20))))
			if R == 1 {
				S = *(*int32)(unsafe.Add(b, uint32(e+16)))
				m.StepsLeft = a - 1
				Fn6053(m, S)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			m.StepsLeft = a - 1
			Fn6053(m, e)
			b = m.M
			a = m.StepsLeft
			if s != 0 {
				e = s
				continue
			}
			break
			break
		}
	} else {
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+224)))
	if t != 0 {
		g = t
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			u = *(*int32)(unsafe.Add(b, uint32(g)))
			m.StepsLeft = a - 1
			Fn6053(m, g)
			b = m.M
			a = m.StepsLeft
			if u != 0 {
				g = u
				continue
			}
			break
			break
		}
	} else {
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	if v != 0 {
		h = v
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			w = *(*int32)(unsafe.Add(b, uint32(h)))
			m.StepsLeft = a - 1
			Fn6053(m, h)
			b = m.M
			a = m.StepsLeft
			if w != 0 {
				h = w
				continue
			}
			break
			break
		}
	} else {
	}
	x = l0 + 316
	y = l0 + 328
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		i = z
		A = o
		j = o
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			T = *(*int32)(unsafe.Add(b, uint32(x)))
			B = *(*int32)(unsafe.Add(b, uint32(T+j)))
			C = B & 1073741823
			if C == 0 {
				f = i
			} else {
				if B&-1073741824 != 1073741824 {
					f = i
				} else {
					U = *(*int32)(unsafe.Add(b, uint32(l0+320)))
					V = *(*int32)(unsafe.Add(b, uint32(U+C<<3-8)))
					m.StepsLeft = a - 1
					Fn6053(m, V)
					b = m.M
					a = m.StepsLeft
					W = *(*int32)(unsafe.Add(b, uint32(y)))
					f = W
				}
			}
			D = A + 1
			if uint32(D) < uint32(f) {
				i = f
				A = D
				j = j + 8
				continue
			}
			break
			break
		}
	} else {
	}
	X = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	Fn6053(m, X)
	b = m.M
	a = m.StepsLeft
	Y = *(*int32)(unsafe.Add(b, uint32(l0+344)))
	m.StepsLeft = a - 1
	Fn6053(m, Y)
	b = m.M
	a = m.StepsLeft
	k = l0 + 276
	E = *(*int32)(unsafe.Add(b, uint32(k)))
	if E != 0 {
		c = E
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			Z = *(*int32)(unsafe.Add(b, uint32(c)))
			*(*int32)(unsafe.Add(b, uint32(k))) = Z
			aa = *(*int32)(unsafe.Add(b, uint32(c+8)))
			if aa != 0 {
				ab = *(*int32)(unsafe.Add(b, uint32(c+12)))
				m.StepsLeft = a - 1
				Fn6053(m, ab)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			ac = *(*int32)(unsafe.Add(b, uint32(c+20)))
			if ac != 0 {
				F = c + 24
				ad = *(*int32)(unsafe.Add(b, uint32(F)))
				m.StepsLeft = a - 1
				Fn6053(m, ad)
				b = m.M
				a = m.StepsLeft
				*(*int32)(unsafe.Add(b, uint32(F))) = 0
				*(*int64)(unsafe.Add(b, uint32(c+16))) = 0
			} else {
			}
			m.StepsLeft = a - 1
			Fn6053(m, c)
			b = m.M
			a = m.StepsLeft
			G = *(*int32)(unsafe.Add(b, uint32(k)))
			if G != 0 {
				c = G
				continue
			}
			break
			break
		}
	} else {
	}
	l = l0 + 176
	H = *(*int32)(unsafe.Add(b, uint32(l)))
	if 4 <= uint32(H) {
		I = l0 + 28
		ae = *(*int32)(unsafe.Add(b, uint32(I)))
		n = ae
		J = H
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(l))) = J - 1
			K = *(*int32)(unsafe.Add(b, uint32(n+32)))
			m.StepsLeft = a - 1
			Fn6053(m, n)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(I))) = K
			L = *(*int32)(unsafe.Add(b, uint32(l)))
			if 3 < uint32(L) {
				n = K
				J = L
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5651(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, f, Z, aa, ab, ac, ad, o, c, x, p int32
	var q, ae, af, ag, ah, ai, aj, ak, r, al, am, j, an, ao, y, ap int32
	var aq, k, l, n, ar, z, as, at, s, au, A, B, C, av, aw, D int32
	var d, e, ax, ay, az, aA, aB, aC, aD, aE, E, aF, F, G, aG, aH int32
	var H, aI, aJ, I, aK, aL, J, K, aM, aN, aO, t, aP, L, aQ, aR int32
	var aS, aT, aU, aV, aW, g, N, aX, O, u, aY, v, aZ, P, w, a0 int32
	var Q, R, S, T, a1, a2, a3, a4, a5, a6, h, a7, a8, a9 int32
	i = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	o = l0
	c = l1
	x = i
	p = i
	q = i
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = i
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	j = x
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	k = j
	l = p
	n = q
l:
	ar = m.G1
	z = 0
	if base.B2i32(ar == z)|base.B2i32(r == z) != 0 {
		goto m
	}
	s = k
n:
	au = m.G1
	if au == 0 {
		u = s
		goto o
	}
	A = s
	B = l
	C = n
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	d = A
	e = B
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	O = d
t:
	u = O
o:
	aY = m.G1
	if aY == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = Z
	c = ad
	x = aa
	p = ab
	q = ac
	goto f
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = T
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = b
	return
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+387))))
	j = base.B2i32(am != 1)
	goto j
k:
	if j != 0 {
		A = j
		B = p
		C = q
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+184)))
	y = *(*int32)(unsafe.Add(a, uint32(c+208)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+288)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = y
	l = ao - y
	n = aq
	goto l
m:
	m.StepsLeft = b - 1
	as = m.T0[n].(func(*base.Module, int32, int32) int32)(m, k, l)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		Q = k
		R = l
		S = n
		T = 0
		goto c
	}
	s = as
	goto n
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c+184)))
	D = *(*int32)(unsafe.Add(a, uint32(c+208)))
	d = D
	e = aw - D
	goto r
s:
	ay = m.G1
	if ay == 2 {
		goto w
	}
	E = 0
x:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)&base.B2i32(F <= e) != 0 {
		goto y
	}
	aP = m.G1
	L = 0
	if base.B2i32(aP == L)|base.B2i32(E == L) != 0 {
		goto z
	}
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 1
	aX = m.G1
	if aX == N {
		Q = d
		R = e
		S = C
		T = N
		goto c
	}
	O = g
	goto t
C:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	g = 0
	goto a
w:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	E = aE
	goto x
y:
	G = 0
	if e == G {
		t = G
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[64]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[65]))))
	if H == 0 {
		goto D
	}
	if e == 1 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[64]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+H<<4)+uint32(_consts[65]))))
	if I == 0 {
		goto E
	}
	if e == 2 {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[64]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aL+I<<4)+uint32(_consts[65]))))
	if J == 0 {
		goto F
	}
	if e == 3 {
		goto b
	}
	K = 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[64]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+J<<(uint(K)%32))+uint32(_consts[65]))))
	if aO == 0 {
		t = K
		goto d
	}
b:
	t = 0
d:
	g = t
	goto a
D:
	g = 1
	goto a
E:
	g = 2
	goto a
F:
	g = 3
	goto a
z:
	m.StepsLeft = b - 1
	Fn5941(m, 16891962, 16864341, 2288, 16828547)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto C
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = c + 208
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	P = 1
	if uint32(u) <= uint32(P) {
		goto G
	}
	w = u
H:
	m.StepsLeft = b - 1
	Fn5546(m, o, aZ, w)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + a0
	goto v
G:
	w = P
	goto H
}
func Fn5662(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, O, P, Q, R, S, g, T, U, V, W, o, d, y, z, X int32
	var Y, Z, aa, ab, ac, ad, A, ae, af, B, p, h, ag, b, e, ah int32
	var ai, i, aj, C, D, ak, al, am, an, ao, j, ap, aq, ar, as, q int32
	var r, f, E, at, au, av, aw, ax, ay, az, F, aA, aB, s, t, aC int32
	var G, aD, aE, H, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, I int32
	var aP, J, aQ, u, aR, aS, K, L, N, v, aT, w, x, aU, aV, aW int32
	var aX, aY, aZ, l, a0, a1, a2 int32
	_ = aT
	n = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	o = l0
	d = l1
	y = n
	z = n
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	A = n
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	b = y
	e = z
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	i = o
j:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(A == C) != 0 {
		goto k
	}
	J = i
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	u = J
n:
	aR = m.G1
	if aR == 0 {
		goto o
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
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = T
	d = W
	y = U
	z = V
	goto d
p:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	A = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	p = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(44)))
	m.StepsLeft = c - 1
	h = Fn6052(m, p)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if ag&3 == 0 {
		goto a
	}
	if p == 0 {
		goto a
	}
	base.MemoryFill(m, h, int32(0), p)
a:
	b = h
	e = B
	goto h
i:
	if b != 0 {
		u = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 44
	ai = *(*int32)(unsafe.Add(a, _consts[21]))
	i = ai
	goto j
k:
	D = 0
	ak = m.G1
	if ak == 2 {
		goto q
	}
	q = i
	r = 16925499
	f = e
	E = D
r:
	at = m.G1
	if at == 2 {
		goto s
	}
	F = D
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	t = E
v:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(F == G) != 0 {
		goto w
	}
	H = f
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		goto p
	}
	J = I
	goto l
q:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = ap
	r = aq
	f = ar
	E = as
	goto r
z:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	I = 0
	goto b
s:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = az
	goto t
u:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	t = s
	goto v
w:
	m.StepsLeft = c - 1
	aD = Fn5876(m, q, r, f)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto z
	}
	H = aD
	goto x
y:
	m.G0 = t + 16
	I = H
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 131078
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	K = aS + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = base.B2i32(v == 164)
	if v == 164 {
		goto A
	}
	w = L
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if v == 164 {
		goto C
	}
	x = N
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	m.G0 = e + 16
	m.StepsLeft = c
	return b
A:
	w = 0
	goto B
C:
	x = 0
	goto D
}
func Fn5719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, u, Y, Z, c, v, aa, ab, ac, ad, ae int32
	var af, ag, n, ah, ai, w, o, f, aj, g, d, x, ak, al, am, y int32
	var z, an, ao, A, B, C, ap, i, aq, D, E, ar, as, at, au, av int32
	var j, aw, ax, ay, az, p, q, k, F, aA, aB, aC, aD, aE, aF, aG int32
	var G, aH, aI, r, s, aJ, H, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var l, aT, aU, aV, aW, aX, I, aY, J, aZ, a0, a1, a2, a3, a4, a5 int32
	var K, a6, a7, a8, a9, ba, bb, bc, L, bd, be, e, t, bf, N, bg int32
	var bh, bi, bj, bk, bl, bm, bn, O, bo, bp, bq, br, bs, P, bt, bu int32
	var Q, R, bv, bw, bx, by, bz, bA, S, bB, bC, bD int32
	var bE, bF int64
	_, _ = aK, bg
	h = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	v = h
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	n = h
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	g = v
	d = h
	x = h
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	i = c
k:
	aq = m.G1
	D = 0
	if base.B2i32(aq == D)|base.B2i32(n == D) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	I = i
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = Y
	v = Z
	goto e
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = R
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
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
	n = ag
	goto g
h:
	ai = m.G0
	w = ai - 16
	m.G0 = w
	o = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	f = Fn6052(m, o)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if aj&3 == 0 {
		goto a
	}
	if o == 0 {
		goto a
	}
	base.MemoryFill(m, f, int32(0), o)
a:
	g = w
	d = f
	x = base.B2i32(f == 0)
	goto i
j:
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 28
		ap = *(*int32)(unsafe.Add(a, _consts[21]))
		i = ap
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al != 108 {
		I = c
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 1
	z = am + y
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	an = 137
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	bE = *(*int64)(unsafe.Add(a, uint32(c+304)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bE
	ao = *(*int32)(unsafe.Add(a, uint32(c+312)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	bF = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bF
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+381))))
	if A == y {
		goto s
	}
	B = 0
t:
	if A == 255 {
		goto u
	}
	C = B
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(C)
	m.G0 = g + 16
	m.StepsLeft = b
	return d
s:
	B = 18
	goto t
u:
	C = 32
	goto v
l:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto w
	}
	p = i
	q = 16925499
	k = g
	F = E
x:
	aA = m.G1
	if aA == 2 {
		goto y
	}
	G = E
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	s = F
B:
	aJ = m.G1
	H = 0
	if base.B2i32(aJ == H)|base.B2i32(G == H) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		Q = i
		R = 0
		goto b
	}
	goto m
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
	p = aw
	q = ax
	k = ay
	F = az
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
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	goto c
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	G = aG
	goto z
A:
	aI = m.G0
	r = aI - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	s = r
	goto B
C:
	m.StepsLeft = b - 1
	aK = Fn5876(m, p, q, k)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto F
	}
	goto D
E:
	m.G0 = s + 16
	goto c
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	J = 0
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	K = J
H:
	a6 = m.G1
	if a6 == 2 {
		goto I
	}
	L = J
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	t = K
L:
	bf = m.G1
	N = 0
	if base.B2i32(bf == N)|base.B2i32(L == N) != 0 {
		goto M
	}
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
P:
	P = 1
	bt = m.G1
	if bt == P {
		Q = I
		R = P
		goto b
	}
	goto q
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	K = a5
	goto H
Q:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + O
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = t
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + O
	goto P
I:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	L = bc
	goto J
K:
	be = m.G0
	e = be - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 6900
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16838031
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(e))) = 16867841
	t = e
	goto L
M:
	m.StepsLeft = b - 1
	bg = Fn6012(m, 17843864, 16936608, t)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, P, Q, R, S, T, d, U, V, W, X, Y, Z, p, h, q int32
	var i, x, y, aa, ab, ac, ad, ae, af, ag, z, ah, ai, A, r, j int32
	var aj, b, f, ak, al, k, am, B, C, an, ao, ap, aq, ar, l, as int32
	var at, au, av, s, t, g, D, aw, ax, ay, az, aA, aB, aC, E, aD int32
	var aE, u, v, aF, F, aG, aH, G, aI, aJ, aK, aL, aM, aN, aO, n int32
	var aP, aQ, aR, H, aS, I, aT, w, aU, aV, aW, J, K, L, N, aX int32
	var aY, O, aZ, a0, a1, a2, a3, a4, e, a5, a6, a7 int32
	o = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	p = l0
	h = l1
	q = l2
	i = l3
	x = o
	y = o
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	z = o
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	b = x
	f = y
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	k = p
j:
	am = m.G1
	B = 0
	if base.B2i32(am == B)|base.B2i32(z == B) != 0 {
		goto k
	}
	I = k
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	w = I
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = U
	h = V
	q = W
	i = X
	x = Y
	y = Z
	goto d
p:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	m.StepsLeft = c
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = ag
	goto f
g:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	r = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = c - 1
	j = Fn6052(m, r)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if aj&3 == 0 {
		goto a
	}
	if r == 0 {
		goto a
	}
	base.MemoryFill(m, j, int32(0), r)
a:
	b = j
	f = A
	goto h
i:
	if b != 0 {
		w = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 52
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	k = al
	goto j
k:
	C = 0
	an = m.G1
	if an == 2 {
		goto q
	}
	s = k
	t = 16925499
	g = f
	D = C
r:
	aw = m.G1
	if aw == 2 {
		goto s
	}
	E = C
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	v = D
v:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(E == F) != 0 {
		goto w
	}
	G = g
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		goto p
	}
	I = H
	goto l
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	s = as
	t = at
	g = au
	D = av
	goto r
z:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	H = 0
	goto b
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	E = aC
	goto t
u:
	aE = m.G0
	u = aE - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	v = u
	goto v
w:
	m.StepsLeft = c - 1
	aG = Fn5876(m, s, t, g)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto z
	}
	G = aG
	goto x
y:
	m.G0 = v + 16
	H = G
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aV = 25
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	J = aW + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	N = 4
	aX = *(*int32)(unsafe.Add(a, uint32(i+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h+K)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	O = *(*int32)(unsafe.Add(a, uint32(h+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	m.G0 = f + 16
	m.StepsLeft = c
	return b
}
func Fn5740(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, U, V, W, X, Y, Z, aa, f, ab, o, p, q, ac, r, s int32
	var g, h, ad, t, u, v, i, w, x, y, z, j, A, B, C, k int32
	var D, E, F, ae, G, H, af, ag, ah, ai, aj, ak, al, I, am, an int32
	var ao, ap, aq, ar, as, J, at, au, c, l, av, K, aw, ax, ay, az int32
	var aA, aB, aC, aD, L, aE, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN int32
	var aO, aP, aQ, aR, aS, O, aT, aU, aV, aW, aX, aY, aZ, P, a0, a1 int32
	var d, n, a2, Q, a3, a4, a5, a6, a7, a8, a9, ba, R, bb, bc, bd int32
	var be, bf, S, bg, bh, T, bi, bj, bk, bl, bm int32
	_, _ = aw, a3
	e = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = e
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	p = e
	q = e
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
i:
	ae = m.G1
	G = 0
	if base.B2i32(ae == G)|base.B2i32(f == G) != 0 {
		goto j
	}
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
a:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	m.StepsLeft = b
	return
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = T
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o
	q = base.B2i32(8 < uint32(o))
	goto g
h:
	if q == 0 {
		goto p
	}
	u = p - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = 16
	w = 73244475
	x = (l1 ^ int32(uint32(l1)>>(uint(i)%32))) * w
	y = (int32(uint32(x)>>(uint(i)%32)) ^ x) * w
	z = int32(uint32(y)>>(uint(i)%32)) ^ y
	j = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = j & u
	B = *(*int32)(unsafe.Add(a, uint32(A*24+v)))
	if B == 0 {
		goto a
	}
	if l1 == B {
		k = A
		D = v
		goto c
	}
	C = j + 1
	if u&(z^C) != 0 {
		j = C
		goto q
	}
	goto a
c:
	if k == -1 {
		goto a
	}
	E = D + k*24 + 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto r
	}
	goto i
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = s
	h = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad == l1 {
		k = h
		D = s
		goto c
	}
	t = h + 1
	if r != t {
		g = g + 24
		h = t
		goto s
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(E))) = F - 1
	m.StepsLeft = b
	return
j:
	H = 0
	af = m.G1
	if af == 2 {
		goto t
	}
	I = H
u:
	am = m.G1
	if am == 2 {
		goto v
	}
	J = H
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	l = I
y:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(J == K) != 0 {
		goto z
	}
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
C:
	aJ = m.G1
	if aJ == 1 {
		T = 0
		goto b
	}
	goto k
t:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	I = al
	goto u
D:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + L
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + L
	goto C
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	J = as
	goto w
x:
	au = m.G0
	c = au - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 921
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16860996
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(c))) = 16891871
	l = c
	goto y
z:
	m.StepsLeft = b - 1
	aw = Fn6012(m, 17843864, 16936608, l)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	N = 0
	aM = m.G1
	if aM == 2 {
		goto E
	}
	O = N
F:
	aT = m.G1
	if aT == 2 {
		goto G
	}
	P = N
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	n = O
J:
	a2 = m.G1
	Q = 0
	if base.B2i32(a2 == Q)|base.B2i32(P == Q) != 0 {
		goto K
	}
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
N:
	S = 1
	bg = m.G1
	if bg == S {
		T = S
		goto b
	}
	goto n
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	O = aS
	goto F
O:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + R
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + R
	goto N
G:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	P = aZ
	goto H
I:
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 918
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16860996
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(d))) = 16868805
	n = d
	goto J
K:
	m.StepsLeft = b - 1
	a3 = Fn6012(m, 17843864, 16936608, n)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, Q, R, S, T, U, t, V, W, e, u, X, Y, Z, aa, ab int32
	var ac, ad, j, ae, af, v, ag, f, w, ah, k, b, ai, aj, ak, x int32
	var y, al, z, A, am, an, B, C, ao, ap, aq, ar, as, at, au, D int32
	var av, aw, ax, ay, az, aA, aB, E, aC, aD, d, l, aE, F, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, G, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var n, aW, H, aX, aY, aZ, a0, a1, g, a2, a3, a4, a5, o, p, h int32
	var I, a6, a7, a8, a9, ba, bb, bc, J, bd, be, q, r, bf, K, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, br, L, bs, bt, N int32
	var O, bu, bv, bw, bx, by, bz, P, bA, bB, bC int32
	_, _ = aF, bg
	s = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	e = l0
	u = s
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	j = s
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	af = m.G0
	v = af - 16
	m.G0 = v
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = v
	w = base.B2i32(ag != 160)
i:
	ah = m.G1
	if w|ah == 0 {
		goto j
	}
	an = m.G1
	B = 0
	if base.B2i32(an == B)|base.B2i32(j == B) != 0 {
		goto k
	}
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	n = e
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = V
	u = W
	goto e
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = O
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = f
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	m.StepsLeft = c
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto g
h:
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = c - 1
	b = Fn6052(m, k)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if ai&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
a:
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aj = 9
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = l2 + 8
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if l1 != 0 {
		goto t
	}
	A = y
u:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	m.G0 = f + 16
	m.StepsLeft = c
	return b
t:
	A = l1 + 12
	goto u
k:
	C = 0
	ao = m.G1
	if ao == 2 {
		goto v
	}
	D = C
w:
	av = m.G1
	if av == 2 {
		goto x
	}
	E = C
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	l = D
A:
	aE = m.G1
	F = 0
	if base.B2i32(aE == F)|base.B2i32(E == F) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 1 {
		N = e
		O = 0
		goto b
	}
	goto l
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	D = au
	goto w
F:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + G
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = l
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + G
	goto E
x:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	E = aB
	goto y
z:
	aD = m.G0
	d = aD - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2338
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16836881
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(d))) = 16872307
	l = d
	goto A
B:
	m.StepsLeft = c - 1
	aF = Fn6012(m, 17843864, 16936608, l)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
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
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 28
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	n = aV
	goto p
q:
	H = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	o = n
	p = 16925499
	h = f
	I = H
H:
	a6 = m.G1
	if a6 == 2 {
		goto I
	}
	J = H
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	r = I
L:
	bf = m.G1
	K = 0
	if base.B2i32(bf == K)|base.B2i32(J == K) != 0 {
		goto M
	}
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 1
	bs = m.G1
	if bs == L {
		N = n
		O = L
		goto b
	}
	goto r
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = a2
	p = a3
	h = a4
	I = a5
	goto H
P:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	goto c
I:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	J = bc
	goto J
K:
	be = m.G0
	q = be - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto L
M:
	m.StepsLeft = c - 1
	bg = Fn5876(m, o, p, h)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto P
	}
	goto N
O:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, U, V, W, X, Y, Z, aa, f, ab, o, p, q, ac, r, s int32
	var g, h, ad, t, u, v, i, w, x, y, z, j, A, B, C, k int32
	var D, E, F, ae, G, H, af, ag, ah, ai, aj, ak, al, I, am, an int32
	var ao, ap, aq, ar, as, J, at, au, c, l, av, K, aw, ax, ay, az int32
	var aA, aB, aC, aD, L, aE, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN int32
	var aO, aP, aQ, aR, aS, O, aT, aU, aV, aW, aX, aY, aZ, P, a0, a1 int32
	var d, n, a2, Q, a3, a4, a5, a6, a7, a8, a9, ba, R, bb, bc, bd int32
	var be, bf, S, bg, bh, T, bi, bj, bk, bl, bm int32
	_, _ = aw, a3
	e = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = e
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	p = e
	q = e
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
i:
	ae = m.G1
	G = 0
	if base.B2i32(ae == G)|base.B2i32(f == G) != 0 {
		goto j
	}
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
a:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	m.StepsLeft = b
	return
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = T
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aa
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o
	q = base.B2i32(8 < uint32(o))
	goto g
h:
	if q == 0 {
		goto p
	}
	u = p - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = 16
	w = 73244475
	x = (l1 ^ int32(uint32(l1)>>(uint(i)%32))) * w
	y = (int32(uint32(x)>>(uint(i)%32)) ^ x) * w
	z = int32(uint32(y)>>(uint(i)%32)) ^ y
	j = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = j & u
	B = *(*int32)(unsafe.Add(a, uint32(A*24+v)))
	if B == 0 {
		goto a
	}
	if l1 == B {
		k = A
		D = v
		goto c
	}
	C = j + 1
	if u&(z^C) != 0 {
		j = C
		goto q
	}
	goto a
c:
	if k == -1 {
		goto a
	}
	E = D + k*24 + 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		goto r
	}
	goto i
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = s
	h = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad == l1 {
		k = h
		D = s
		goto c
	}
	t = h + 1
	if r != t {
		g = g + 24
		h = t
		goto s
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	m.StepsLeft = b
	return
j:
	H = 0
	af = m.G1
	if af == 2 {
		goto t
	}
	I = H
u:
	am = m.G1
	if am == 2 {
		goto v
	}
	J = H
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	l = I
y:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(J == K) != 0 {
		goto z
	}
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
C:
	aJ = m.G1
	if aJ == 1 {
		T = 0
		goto b
	}
	goto k
t:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	I = al
	goto u
D:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + L
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + L
	goto C
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	J = as
	goto w
x:
	au = m.G0
	c = au - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 906
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861400
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(c))) = 16868825
	l = c
	goto y
z:
	m.StepsLeft = b - 1
	aw = Fn6012(m, 17843864, 16936608, l)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	N = 0
	aM = m.G1
	if aM == 2 {
		goto E
	}
	O = N
F:
	aT = m.G1
	if aT == 2 {
		goto G
	}
	P = N
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	n = O
J:
	a2 = m.G1
	Q = 0
	if base.B2i32(a2 == Q)|base.B2i32(P == Q) != 0 {
		goto K
	}
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
N:
	S = 1
	bg = m.G1
	if bg == S {
		T = S
		goto b
	}
	goto n
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	O = aS
	goto F
O:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + R
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + R
	goto N
G:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	P = aZ
	goto H
I:
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 903
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861400
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(d))) = 16868805
	n = d
	goto J
K:
	m.StepsLeft = b - 1
	a3 = Fn6012(m, 17843864, 16936608, n)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, O, P, Q, R, S, d, T, U, V, W, X, p, h, i, w int32
	var x, Y, Z, aa, ab, ac, ad, ae, y, af, ag, z, q, j, ah, b int32
	var e, ai, aj, k, ak, A, B, al, am, an, ao, ap, l, aq, ar, as int32
	var at, r, s, f, C, au, av, aw, ax, ay, az, aA, D, aB, aC, t int32
	var u, aD, E, aE, aF, F, aG, aH, aI, aJ, aK, aL, aM, n, aN, aO int32
	var aP, G, aQ, H, aR, v, aS, aT, aU, I, J, K, L, aV, aW, N int32
	var aX, aY, aZ, a0, a1, a2, g, a3, a4, a5 int32
	o = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	p = l0
	h = l1
	i = l2
	w = o
	x = o
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	y = o
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	b = w
	e = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	k = p
j:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(y == A) != 0 {
		goto k
	}
	H = k
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	v = H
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
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = T
	h = U
	i = V
	w = W
	x = X
	goto d
p:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	m.StepsLeft = c
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	y = ae
	goto f
g:
	ag = m.G0
	z = ag - 16
	m.G0 = z
	q = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = c - 1
	j = Fn6052(m, q)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if ah&3 == 0 {
		goto a
	}
	if q == 0 {
		goto a
	}
	base.MemoryFill(m, j, int32(0), q)
a:
	b = j
	e = z
	goto h
i:
	if b != 0 {
		v = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 64
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	k = aj
	goto j
k:
	B = 0
	al = m.G1
	if al == 2 {
		goto q
	}
	r = k
	s = 16925499
	f = e
	C = B
r:
	au = m.G1
	if au == 2 {
		goto s
	}
	D = B
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	u = C
v:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(D == E) != 0 {
		goto w
	}
	F = f
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = m.G1
	if aQ == 1 {
		goto p
	}
	H = G
	goto l
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	r = aq
	s = ar
	f = as
	C = at
	goto r
z:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	G = 0
	goto b
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	D = aA
	goto t
u:
	aC = m.G0
	t = aC - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	u = t
	goto v
w:
	m.StepsLeft = c - 1
	aE = Fn5876(m, r, s, f)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto z
	}
	F = aE
	goto x
y:
	m.G0 = u + 16
	G = F
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aT = 7
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	I = aU + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(i+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = 4
	aV = *(*int32)(unsafe.Add(a, uint32(i+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	N = *(*int32)(unsafe.Add(a, uint32(h+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	m.G0 = e + 16
	m.StepsLeft = c
	return b
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, i, j, u int32
	var v, w, x, V, W, X, Y, Z, aa, ab, n, ac, ad, c, d, o int32
	var p, q, ae, y, af, ag, r, k, ah, ai, z, aj, A, ak, al, am int32
	var B, an, s, ao, l, ap, C, t, D, aq, E, ar, as, F, at, au int32
	var G, H, I, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	var e int64
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
	j = l1
	u = l2
	v = h
	w = h
	x = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = u
	o = v
	p = w
	q = x
h:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(n == y) != 0 {
		goto i
	}
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = i
	k = j
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	A = k
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = P
	j = Q
	u = R
	v = U
	w = S
	x = T
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 24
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
	n = ab
	goto f
g:
	ad = m.G0
	c = ad - 80
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	d = c
	o = c + 4
	p = c + 68
	q = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	Fn5823(m, i, j, p, q, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		G = i
		H = j
		I = 0
		goto a
	}
	goto j
k:
	r = d + 68
	k = d + 8
	goto l
m:
	m.StepsLeft = b - 1
	ai = Fn5822(m, r, k, 0)
	a = m.M
	b = m.StepsLeft
	z = 1
	aj = m.G1
	if aj == z {
		G = r
		H = k
		I = z
		goto a
	}
	A = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if al == 2 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn5587(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, d+32)
	a = m.M
	b = m.StepsLeft
	B = d + 44
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if an != 0 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn6053(m, au)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 80
	m.StepsLeft = b
	return A
p:
	am = *(*int32)(unsafe.Add(a, uint32(d+68)))
	m.StepsLeft = b - 1
	Fn6053(m, am)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	s = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+48)))
	l = ao + s*12
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 0 {
		goto u
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn6053(m, as)
	a = m.M
	b = m.StepsLeft
	F = s + 1
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(F) < uint32(at) {
		s = F
		goto t
	}
	goto s
u:
	C = 0
	t = C
	D = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn5587(m, aq+t)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(ar) {
		t = t + 12
		D = E
		goto v
	}
	goto b
	goto b
}
func Fn5804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, i, j, u int32
	var v, w, x, V, W, X, Y, Z, aa, ab, n, ac, ad, c, d, o int32
	var p, q, ae, y, af, ag, r, k, ah, ai, z, aj, A, ak, al, am int32
	var B, an, s, ao, l, ap, C, t, D, aq, E, ar, as, F, at, au int32
	var G, H, I, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	var e int64
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
	j = l1
	u = l2
	v = h
	w = h
	x = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = u
	o = v
	p = w
	q = x
h:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(n == y) != 0 {
		goto i
	}
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = i
	k = j
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	A = k
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = P
	j = Q
	u = R
	v = U
	w = S
	x = T
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 24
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
	n = ab
	goto f
g:
	ad = m.G0
	c = ad - 80
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	d = c
	o = c + 4
	p = c + 68
	q = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	Fn5823(m, i, j, p, q, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		G = i
		H = j
		I = 0
		goto a
	}
	goto j
k:
	r = d + 68
	k = d + 8
	goto l
m:
	m.StepsLeft = b - 1
	ai = Fn5824(m, r, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	aj = m.G1
	if aj == z {
		G = r
		H = k
		I = z
		goto a
	}
	A = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if al == 2 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn5587(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, d+32)
	a = m.M
	b = m.StepsLeft
	B = d + 44
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if an != 0 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn6053(m, au)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 80
	m.StepsLeft = b
	return A
p:
	am = *(*int32)(unsafe.Add(a, uint32(d+68)))
	m.StepsLeft = b - 1
	Fn6053(m, am)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	s = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+48)))
	l = ao + s*12
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 0 {
		goto u
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn6053(m, as)
	a = m.M
	b = m.StepsLeft
	F = s + 1
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(F) < uint32(at) {
		s = F
		goto t
	}
	goto s
u:
	C = 0
	t = C
	D = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn5587(m, aq+t)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(ar) {
		t = t + 12
		D = E
		goto v
	}
	goto b
	goto b
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, i, j, u int32
	var v, w, x, V, W, X, Y, Z, aa, ab, n, ac, ad, c, d, o int32
	var p, q, ae, y, af, ag, r, k, ah, ai, z, aj, A, ak, al, am int32
	var B, an, s, ao, l, ap, C, t, D, aq, E, ar, as, F, at, au int32
	var G, H, I, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	var e int64
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
	j = l1
	u = l2
	v = h
	w = h
	x = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = u
	o = v
	p = w
	q = x
h:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(n == y) != 0 {
		goto i
	}
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = i
	k = j
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	A = k
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = P
	j = Q
	u = R
	v = U
	w = S
	x = T
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 24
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
	n = ab
	goto f
g:
	ad = m.G0
	c = ad - 80
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	d = c
	o = c + 4
	p = c + 68
	q = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	Fn5823(m, i, j, p, q, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		G = i
		H = j
		I = 0
		goto a
	}
	goto j
k:
	r = d + 68
	k = d + 8
	goto l
m:
	m.StepsLeft = b - 1
	ai = Fn5829(m, r, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	aj = m.G1
	if aj == z {
		G = r
		H = k
		I = z
		goto a
	}
	A = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if al == 2 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn5587(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, d+32)
	a = m.M
	b = m.StepsLeft
	B = d + 44
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if an != 0 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn6053(m, au)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 80
	m.StepsLeft = b
	return A
p:
	am = *(*int32)(unsafe.Add(a, uint32(d+68)))
	m.StepsLeft = b - 1
	Fn6053(m, am)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	s = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+48)))
	l = ao + s*12
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 0 {
		goto u
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn6053(m, as)
	a = m.M
	b = m.StepsLeft
	F = s + 1
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(F) < uint32(at) {
		s = F
		goto t
	}
	goto s
u:
	C = 0
	t = C
	D = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn5587(m, aq+t)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(ar) {
		t = t + 12
		D = E
		goto v
	}
	goto b
	goto b
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, i, j, v int32
	var w, x, y, V, W, X, Y, Z, aa, ab, n, ac, ad, c, d, o int32
	var p, q, ae, z, af, ag, r, k, ah, s, ai, aj, A, ak, al, am int32
	var B, an, t, ao, l, ap, C, u, D, aq, E, ar, as, F, at, au int32
	var G, H, I, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	var e int64
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
	j = l1
	v = l2
	w = h
	x = h
	y = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = v
	o = w
	p = x
	q = y
h:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(n == z) != 0 {
		goto i
	}
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = i
	k = j
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	A = k
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = P
	j = Q
	v = R
	w = U
	x = S
	y = T
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 24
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
	n = ab
	goto f
g:
	ad = m.G0
	c = ad - 80
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	d = c
	o = c + 4
	p = c + 68
	q = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	Fn5823(m, i, j, p, q, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		G = i
		H = j
		I = 0
		goto a
	}
	goto j
k:
	r = d + 68
	k = d + 8
	goto l
m:
	s = 1
	m.StepsLeft = b - 1
	ai = Fn5822(m, r, k, s)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == s {
		G = r
		H = k
		I = s
		goto a
	}
	A = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if al == 2 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn5587(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, d+32)
	a = m.M
	b = m.StepsLeft
	B = d + 44
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if an != 0 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn6053(m, au)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 80
	m.StepsLeft = b
	return A
p:
	am = *(*int32)(unsafe.Add(a, uint32(d+68)))
	m.StepsLeft = b - 1
	Fn6053(m, am)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	t = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+48)))
	l = ao + t*12
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 0 {
		goto u
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn6053(m, as)
	a = m.M
	b = m.StepsLeft
	F = t + 1
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(F) < uint32(at) {
		t = F
		goto t
	}
	goto s
u:
	C = 0
	u = C
	D = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn5587(m, aq+u)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(ar) {
		u = u + 12
		D = E
		goto v
	}
	goto b
	goto b
}
func Fn5817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, i, j, u int32
	var v, w, x, V, W, X, Y, Z, aa, ab, n, ac, ad, c, d, o int32
	var p, q, ae, y, af, ag, r, k, ah, ai, z, aj, A, ak, al, am int32
	var B, an, s, ao, l, ap, C, t, D, aq, E, ar, as, F, at, au int32
	var G, H, I, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	var e int64
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
	j = l1
	u = l2
	v = h
	w = h
	x = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = u
	o = v
	p = w
	q = x
h:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(n == y) != 0 {
		goto i
	}
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = i
	k = j
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	A = k
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = P
	j = Q
	u = R
	v = U
	w = S
	x = T
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 24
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
	n = ab
	goto f
g:
	ad = m.G0
	c = ad - 80
	m.G0 = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	d = c
	o = c + 4
	p = c + 68
	q = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	Fn5823(m, i, j, p, q, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		G = i
		H = j
		I = 0
		goto a
	}
	goto j
k:
	r = d + 68
	k = d + 8
	goto l
m:
	m.StepsLeft = b - 1
	ai = Fn5830(m, r, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	aj = m.G1
	if aj == z {
		G = r
		H = k
		I = z
		goto a
	}
	A = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if al == 2 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn5587(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, d+32)
	a = m.M
	b = m.StepsLeft
	B = d + 44
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if an != 0 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn6053(m, au)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 80
	m.StepsLeft = b
	return A
p:
	am = *(*int32)(unsafe.Add(a, uint32(d+68)))
	m.StepsLeft = b - 1
	Fn6053(m, am)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	s = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+48)))
	l = ao + s*12
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap != 0 {
		goto u
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn6053(m, as)
	a = m.M
	b = m.StepsLeft
	F = s + 1
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(F) < uint32(at) {
		s = F
		goto t
	}
	goto s
u:
	C = 0
	t = C
	D = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn5587(m, aq+t)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(ar) {
		t = t + 12
		D = E
		goto v
	}
	goto b
	goto b
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, q, r, R, g, s, S, h, t, T, U, i, u, V, v int32
	var d, w, x, j, y, z, A, B, C, k, l, W, D, E, F, G int32
	var H, n, e, I, J, X, f, Y, K, Z, L, aa, N, O, P, Q int32
	var o int32
	p = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	if q < p {
		goto a
	}
	if l0+1 == l1 {
		i = p
		goto b
	}
	r = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(R|q<<8)+uint32(_consts[66]))))
	if g < 0 {
		goto e
	}
	if l0+2 == l1 {
		i = r
		goto b
	}
	s = 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	h = int32(*(*int8)(unsafe.Add(a, uint32(S|g<<8)+uint32(_consts[66]))))
	if h < 0 {
		goto f
	}
	t = l0 + 3
	if t == l1 {
		i = s
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T|h<<8)+uint32(_consts[66]))))
	if U != 255 {
		goto a
	}
	d = 4
c:
	w = -1
	x = int32(int64(w<<(uint(7-d)%32))^int64(w)) & c
	j = d - 1
	y = j & 3
	if y != 0 {
		goto g
	}
	G = l0
	H = j
	n = x
h:
	if uint32(d-2) < 3 {
		o = n
		goto d
	}
	e = G + 4
	I = H
	J = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	K = 12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	L = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	N = X&f | ((Y&f|(J<<(uint(K)%32)|Z&f<<(uint(L)%32)))<<(uint(K)%32) | aa&f<<(uint(L)%32))
	O = 4
	P = I - O
	if P != 0 {
		e = e + O
		I = P
		J = N
		goto i
	}
	o = N
d:
	m.StepsLeft = b
	return o
a:
	if uint32(c) < 254 {
		o = c
		goto d
	}
	if c == 254 {
		goto j
	}
	Q = -1
k:
	m.StepsLeft = b
	return Q
b:
	u = 2
	V = *(*int32)(unsafe.Add(a, uint32(c<<(uint(u)%32))+uint32(_consts[67])))
	v = i - V
	if v < u {
		goto a
	}
	d = v
	goto c
e:
	if g != -1 {
		goto a
	}
	d = 2
	goto c
f:
	if h == -1 {
		d = 3
		goto c
	}
	goto a
g:
	z = l0
	A = j
	B = x
	C = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 1
	l = z + k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = W&63 | B<<6
	E = A - k
	F = C - k
	if F != 0 {
		z = l
		A = E
		B = D
		C = F
		goto l
	}
	G = l
	H = E
	n = D
	goto h
j:
	Q = -2
	goto k
}
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	q = -1
	goto a
k:
	m.StepsLeft = b - 1
	Y = Fn5891(m, g, h, i, j, c)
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
	ac = Fn5891(m, g, h, i, j, 0)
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
func Fn5898(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, i, y, c, z, A, B, C, D, E, F, j int32
	var G, H, k, I, l, J, K, L, N, O, n, P, d, Q, R, S int32
	var T, U, V, W, X, o, Y, Z, p, aa, ab, ac, ad, ae, af, ag int32
	var q, ah, ai, aj, r, ak, e, al, g, am, an, ao, ap, aq, ar, as int32
	var s, at, au, av int32
	var aw, f, ax, h int64
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	f = l1
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	j = 0
f:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto g
	}
	k = base.B2i32(0 <= f)
h:
	if G|k == 0 {
		goto i
	}
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(j == l) != 0 {
		goto j
	}
	e = c
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	g = e
a:
	am = m.G1
	if am == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int64)(unsafe.Add(a, uint32(i)+4))
	c = y
	f = aw
	goto d
n:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	m.StepsLeft = b
	return 0
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	j = F
	goto f
g:
	k = 0
	goto h
i:
	g = 28
	goto a
j:
	J = m.G1
	if J == 2 {
		goto o
	}
	d = c
	h = f
p:
	Q = m.G1
	R = m.G1
	if R == 2 {
		goto q
	}
	o = 0
r:
	if base.B2i32(Q == 0)|base.B2i32(o == 0) != 0 {
		goto s
	}
	p = d
t:
	aa = m.G1
	if aa == 0 {
		r = p & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = m.G1
	if ak == 1 {
		goto n
	}
	e = r
	goto k
o:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int64)(unsafe.Add(a, uint32(n)+4))
	d = P
	h = ax
	goto p
u:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
	r = 0
	goto b
q:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	o = X
	goto r
s:
	m.StepsLeft = b - 1
	Y = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, d, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto u
	}
	p = Y
	goto t
l:
	if e != 0 {
		g = e
		goto a
	}
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[29])) = g
	m.StepsLeft = b
	return -1
}
func Fn5999(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
func Fn6063(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var n, h, a, i, o, p, q, j, k, r, s, d, e, f int64
	var t, b, l, g int32
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	h = base.I64_reinterpret_f64(l1)
	a = h & 4503599627370495
	i = int64(uint64(h)>>52) & 2047
	if i != n {
		if i != 2047 {
			d = i + 15360
			e = int64(uint64(a) >> 4)
			f = a << 60
		} else {
			d = 32767
			e = int64(uint64(a) >> 4)
			f = a << 60
		}
	} else {
		if a == 0 {
			o = 0
			d = o
			e = n
			f = o
		} else {
			p = 0
			l = base.I32_wrap_i64(base.I64_clz(a))
			g = l + 49
			if g&64 != 0 {
				j = 0
				k = a << (uint(base.I64_extend_i32_u(l+-15)) % 64)
			} else {
				if g == 0 {
					j = a
					k = p
				} else {
					q = base.I64_extend_i32_u(g)
					j = a << (uint(q) % 64)
					k = p<<(uint(q)%64) | int64(uint64(a)>>(uint(base.I64_extend_i32_u(64-g))%64))
				}
			}
			*(*int64)(unsafe.Add(c, uint32(b))) = j
			*(*int64)(unsafe.Add(c, uint32(b)+8)) = k
			r = *(*int64)(unsafe.Add(c, uint32(b)+8))
			s = *(*int64)(unsafe.Add(c, uint32(b)))
			d = base.I64_extend_i32_u(15372 - l)
			e = r ^ 281474976710656
			f = s
		}
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = h&int64(-9223372036854775807-1) | d<<48 | e
	m.G0 = b + 16
	return
}
