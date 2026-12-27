package p94

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p84"
	"math"
	"unsafe"
)

func Fn72(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, G, H, I, J, K, d, L, N, O, P, Q, R, c, g, h int32
	var p, q, i, S, T, U, V, W, X, Y, j, Z, z, aa, ab, k int32
	var ac, l, ad, r, ae, af, ag, A, s, n, o, ah, B, ai, aj, t int32
	var C, D, ak, E, F, al, am, u, v, w, x, y, an, ao, ap, aq int32
	var ar, as, e, at, au, av int32
	f = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	g = l1
	h = l2
	p = f
	q = f
	i = f
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	j = f
e:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(j == z) != 0 {
		goto f
	}
	k = q
g:
	ac = m.G1
	if ac != 0 {
		goto h
	}
	l = base.B2i32(uint32(c-3) <= 4294967293)
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	s = c
	n = l
	o = i
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	t = s
	C = n
	D = o
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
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
	c = L
	g = R
	h = N
	p = O
	q = P
	i = Q
	goto c
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = y
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 24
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
	j = Y
	goto e
f:
	m.StepsLeft = b - 1
	aa = Fn2338(m, h, 17126516)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		u = c
		v = p
		w = q
		x = i
		y = 0
		goto a
	}
	k = aa
	goto g
h:
	l = p
	goto i
j:
	if l != 0 {
		t = c
		C = l
		D = i
		goto o
	}
	r = 2
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = base.B2i32(c != r)
	if c != r {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = ag
t:
	s = af
	n = A
	o = ae
	goto k
s:
	A = r
	goto t
l:
	m.StepsLeft = b - 1
	Fn76(m, k, o, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ai = m.G1
	if ai == B {
		u = s
		v = n
		w = k
		x = o
		y = B
		goto a
	}
	goto m
n:
	m.StepsLeft = b
	return h
p:
	E = 1
	F = 2
	m.StepsLeft = b - 1
	Fn6149(m, t, E, F)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == E {
		u = t
		v = C
		w = k
		x = D
		y = F
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn78(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, r, c, s, D int32
	var E, aj, ak, al, am, an, ao, ap, t, aq, F, d, G, H, I, ar int32
	var J, as, u, h, v, at, K, au, av, aw, ax, ay, az, aA, i, aB int32
	var aC, aD, aE, aF, aG, aH, w, aI, L, aJ, aK, j, aL, aM, N, aN int32
	var O, aO, P, Q, aP, aQ, aR, aS, aT, R, aU, aV, aW, aX, aY, S int32
	var aZ, x, a0, a1, a2, a3, a4, a5, a6, k, a7, a8, a9, ba, l, y int32
	var z, n, bb, bc, bd, be, bf, bg, bh, o, bi, bj, T, bk, U, bl int32
	var bm, p, bn, bo, V, bp, A, bq, br, bs, B, C, bt, bu, bv, bw int32
	var bx, by, q, bz, bA, bB, W, bC, bD, X, Y, bE, bF, bG, bH, bI int32
	var bJ, f, bK, bL, bM int32
	var bN, bO, bP, bQ int64
	g = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	r = l0
	c = l1
	s = g
	D = g
	E = g
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	t = g
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	u = c
	h = D
	v = E
j:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(t == K) != 0 {
		goto k
	}
	x = s
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = ae
	c = af
	s = ai
	D = ag
	E = ah
	goto f
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = Y
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	m.StepsLeft = b
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	t = ap
	goto h
i:
	F = m.G0
	d = F + -64
	m.G0 = d
	G = 32
	m.StepsLeft = b - 1
	H = Fn7283(m, c, 0, G)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto r
	}
	I = G
s:
	if I == 32 {
		goto t
	}
	J = c
u:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	u = J
	h = d
	v = as
	goto j
r:
	I = H - c
	goto s
t:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ar)
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bQ
	J = F + -48
	goto u
k:
	au = m.G1
	if au == 2 {
		goto v
	}
	i = 16811123
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	w = 0
y:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(w == L) != 0 {
		goto z
	}
	j = i
A:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(w == 1) != 0 {
		goto B
	}
	O = j
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = m.G1
	if aZ == 1 {
		X = s
		Y = 0
		goto b
	}
	x = S
	goto l
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	i = aA
	goto w
d:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + R
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = P
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + R
	S = 0
	goto c
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn5240(m, i)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		P = i
		Q = 0
		goto d
	}
	j = aJ
	goto A
B:
	m.StepsLeft = b - 1
	aM = Fn6019(m, j)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		P = j
		Q = N
		goto d
	}
	O = aM
	goto C
D:
	S = O
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	goto n
o:
	a2 = m.G1
	if a2 == 2 {
		goto E
	}
	l = v
	y = x
	z = r
	n = h
F:
	bb = m.G1
	if bb == 2 {
		goto G
	}
	o = 0
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
J:
	bk = m.G1
	U = 0
	if base.B2i32(bk == U)|base.B2i32(o == U) != 0 {
		goto K
	}
	p = l
L:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 1) != 0 {
		goto M
	}
	A = p
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 2) != 0 {
		goto O
	}
P:
	bs = m.G1
	if bs == 0 {
		goto Q
	}
R:
	W = 1
	bC = m.G1
	if bC == W {
		X = x
		Y = W
		goto b
	}
	goto p
E:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = a7
	y = a8
	z = a9
	n = ba
	goto F
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = C
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	goto R
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = bh
	goto H
I:
	bj = m.G0
	T = bj - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn5166(m, l, z, n)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = l
		C = 0
		goto a
	}
	p = bl
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn2315(m, y, p)
	a = m.M
	b = m.StepsLeft
	V = 1
	bp = m.G1
	if bp == V {
		B = p
		C = V
		goto a
	}
	A = bo
	goto N
O:
	m.StepsLeft = b - 1
	Fn2434(m, A)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		B = A
		C = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn169(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, A, B, C, D, E, l, F, G, b, n, H, I, J, K, L int32
	var N, O, o, P, g, Q, R, h, i, p, S, q, r, T, U, V int32
	var W, X, Y, Z, s, aa, ab, ac, ad, ae, af, ag, t, ah, ai, d int32
	var j, aj, u, ak, al, am, an, ao, ap, aq, ar, v, as, at, au, av int32
	var aw, ax, ay, e, az, w, x, y, aA, aB, aC, aD, aE, aF, aG, aH int32
	var z, aI, aJ, aK int32
	var f int64
	_ = ak
	k = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	b = l0
	n = k
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	o = k
f:
	P = m.G1
	if P != 0 {
		goto g
	}
	g = base.B2i32(b == 0)
h:
	Q = m.G1
	if g|Q == 0 {
		goto i
	}
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(o == q) != 0 {
		goto j
	}
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	e = g
a:
	az = m.G1
	if az == 0 {
		goto m
	}
	x = e
n:
	y = x
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
b:
	aB = m.G1
	if aB == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = F
	n = G
	goto d
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	m.StepsLeft = c
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	o = O
	goto f
g:
	g = n
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	switch R - 4 {
	case 0:
		goto t
	default:
		goto b
	case 14, 15, 17:
	case 16:
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto b
	}
	y = p
	goto o
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		e = i
		goto a
	}
	m.StepsLeft = c - 1
	Fn7301(m, i)
	a = m.M
	c = m.StepsLeft
	e = i
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn7301(m, h)
	a = m.M
	c = m.StepsLeft
	e = h
	goto a
j:
	r = 0
	T = m.G1
	if T == 2 {
		goto v
	}
	s = r
w:
	aa = m.G1
	if aa == 2 {
		goto x
	}
	t = r
y:
	ah = m.G1
	if ah == 0 {
		goto z
	}
	j = s
A:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(t == u) != 0 {
		goto B
	}
C:
	am = m.G1
	if am == 0 {
		goto D
	}
E:
	ax = m.G1
	if ax == 1 {
		goto s
	}
	goto k
v:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = Z
	goto w
F:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + v
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + v
	goto E
x:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = ag
	goto y
z:
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 586
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16844961
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875796
	*(*int32)(unsafe.Add(a, uint32(d))) = 16827600
	j = d
	goto A
B:
	m.StepsLeft = c - 1
	ak = Fn7259(m, 18572104, 16955816, j)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto b
	}
	x = w
	goto n
p:
	m.StepsLeft = c - 1
	Fn7301(m, y)
	a = m.M
	c = m.StepsLeft
	goto b
q:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	goto r
}
func Fn285(m *base.Module, l0 int32) int32 {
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
	x = int32(uint32(w)>>5)&126 | 1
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
func Fn286(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, A, B, C, D, E, j, F, G, e, k, H, f, I, J, K int32
	var L, N, O, P, Q, l, R, S, b, T, g, n, U, V, d, o int32
	var p, h, q, r, s, t, u, v, w, x, y, W, X, Y, Z, aa int32
	var ab, z, ac, ad, ae int32
	i = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	e = l0
	k = i
b:
	H = m.G1
	if H != 0 {
		goto c
	}
	f = 1
d:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto e
	}
	l = i
f:
	if base.B2i32(I == 0)|base.B2i32(l == 0) != 0 {
		goto g
	}
	b = e
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	m.StepsLeft = c
	return 0
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = F
	k = G
	goto b
c:
	f = k
	goto d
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
	m.StepsLeft = c - 1
	R = Fn2338(m, e, 17127700)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	b = R
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&128 != 0 {
		goto k
	}
	y = f
l:
	m.StepsLeft = c
	return y
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g&8 == 0 {
		goto m
	}
	w = n
n:
	x = 1
	y = w<<(uint(x)%32)&126 | x
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = g | 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = U + V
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
func Fn351(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var z, b, i, d, A, B, j, e, C, D, k, f, l, n, o, g int32
	var p, q, r, s int32
	var h, t, u, v, w, x, y float64
	z = m.G0
	b = z - 16
	m.G0 = b
	h = base.F64_convert_i32_s(l0)
	if base.F64_gt(l2, h) != 0 {
		goto a
	}
	t = base.F64_floor(base.F64_div(base.F64_add(h, float64(-1.86721625e+06)), float64(36524.25)))
	u = base.F64_sub(base.F64_add(t, base.F64_convert_i32_s(l0+1)), base.F64_floor(base.F64_mul(t, float64(0.25))))
b:
	v = base.F64_add(u, float64(1524))
	w = float64(365.25)
	x = base.F64_floor(base.F64_div(base.F64_add(v, float64(-122.1)), w))
	if base.F64_le(base.F64_floor(base.F64_div(base.F64_sub(v, base.F64_floor(base.F64_mul(x, w))), float64(30.6001))), float64(13)) != 0 {
		goto c
	}
	y = float64(-4715)
d:
	i = base.I32_trunc_sat_f64_s(base.F64_add(x, y))
	*(*int32)(unsafe.Add(c, uint32(l3))) = i
	d = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn342(m, i, 1, d, l2, b+12, b+8, b+4, b)
	c = m.M
	a = m.StepsLeft
	if A == 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(c, uint32(b)+4))
	j = B + 6
	e = j - l1
	if e <= -2 {
		goto h
	}
	D = base.I32_rem_u_s(e+1, int32(7))
	k = D
i:
	f = k - j + l0
	if f <= -8 {
		goto j
	}
	g = 7
	p = f + g
	q = base.I32_div_u_s(p, g)
	r = p - q*g
	s = q
k:
	*(*int32)(unsafe.Add(c, uint32(l4))) = s
	*(*int32)(unsafe.Add(c, uint32(l5))) = r
	m.G0 = b + 16
	m.StepsLeft = a
	return
a:
	u = h
	goto b
c:
	y = float64(-4716)
	goto d
f:
	if d != 30 {
		d = d + 1
		goto e
	}
	goto g
h:
	C = base.I32_rem_u_s(-2-e, int32(7))
	k = 6 - C
	goto i
j:
	l = -8 - f
	n = 7
	o = base.I32_div_u_s(l, n)
	r = o*n - l + 6
	s = o ^ -1
	goto k
}
func Fn369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, an, ao, ap, aq, ar, A, as, at, au, e, B, C, av, aw, ax int32
	var ay, az, aA, aB, j, aC, Q, D, aD, aE, aF, aG, aH, E, aI, aJ int32
	var aK, f, R, S, aL, aM, aN, aO, aP, aQ, aR, F, aS, T, g, k int32
	var aT, aU, p, G, q, U, aV, r, aW, aX, aY, s, t, u, aZ, V int32
	var a0, a1, W, l, h, n, a2, X, Y, Z, a3, a4, H, a5, aa, a6 int32
	var a7, ab, ac, ad, ae, a8, a9, ba, bb, bc, bd, I, be, bf, bg, af int32
	var bh, i, bi, bj, v, bk, ag, J, bl, bm, ah, bn, o, bo, w, bp int32
	var bq, br, K, bs, c, bt, bu, bv, bw, bx, by, bz, ai, bA, aj, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ak, bN, al, L, d int32
	var am, N, bO, bP, bQ, bR, x, y, z, bS, bT, bU, bV, bW, bX, O int32
	var bY, bZ, b0 int32
	_ = bP
	P = 0
	an = m.G1
	if an == 2 {
		goto h
	}
	e = l0
	B = l1
	C = P
i:
	av = m.G1
	if av == 2 {
		goto j
	}
	j = P
k:
	aC = m.G1
	Q = 0
	if base.B2i32(aC == Q)|base.B2i32(j == Q) != 0 {
		goto l
	}
	i = C
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	v = e
o:
	bk = m.G1
	if v != 0 {
		goto p
	}
	ag = 1
q:
	if ag != 0 {
		goto r
	}
	w = v
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	K = w
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	N = i
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(j == 3) != 0 {
		goto x
	}
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	au = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = as
	B = au
	C = at
	goto i
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = y
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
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
	j = aB
	goto k
l:
	D = 0
	aD = m.G1
	if aD == 2 {
		goto A
	}
	f = 1
	R = D
	S = D
B:
	aL = m.G1
	if aL == 2 {
		goto C
	}
	F = D
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	g = R
	k = S
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	s = f
	t = g
	u = k
H:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(F == V) != 0 {
		goto I
	}
	W = t
J:
	l = s
	h = W
	n = u
c:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	X = l
	Y = h
	Z = n
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	H = X
N:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(F == 1) != 0 {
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
e:
	bh = m.G1
	if bh == 1 {
		x = e
		y = C
		z = 0
		goto b
	}
	i = af
	goto m
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = aI
	R = aK
	S = aJ
	goto B
f:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ac
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	af = 0
	goto e
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = aR
	goto D
E:
	T = 2
	g = T
	k = base.B2i32(e == T)
	goto F
G:
	if k != 0 {
		l = f
		h = g
		n = k
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		X = f
		Y = g
		Z = k
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if p <= f {
		l = f
		h = g
		n = p
		goto c
	}
	if f < 0 {
		goto R
	}
	q = f
S:
	U = 2
	aV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	r = *(*int32)(unsafe.Add(a, uint32(aV+q<<(uint(U)%32))))
	if r == -1 {
		l = q
		h = U
		n = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	s = aY - r
	t = aW
	u = r
	goto H
R:
	G = f + p
	if G <= 0 {
		l = G
		h = g
		n = p
		goto c
	}
	q = G
	goto S
I:
	m.StepsLeft = b - 1
	a0 = Fn5304(m, t, u, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		ab = s
		ac = t
		ad = u
		ae = 0
		goto f
	}
	W = a0
	goto J
K:
	af = h
	goto e
M:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	H = a4
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, H, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a6 = m.G1
	if a6 == aa {
		ab = H
		ac = Y
		ad = Z
		ae = aa
		goto f
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	v = bj
	goto o
p:
	ag = bk
	goto q
r:
	J = v
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	o = J
V:
	bo = m.G1
	if bo == 0 {
		goto W
	}
X:
	w = o
	goto s
U:
	m.StepsLeft = b - 1
	bm = Fn5582(m, 16780152, 4)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bn = m.G1
	if bn == ah {
		x = J
		y = i
		z = ah
		goto b
	}
	o = bm
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	if o == 0 {
		J = o
		goto T
	}
	goto X
t:
	m.StepsLeft = b - 1
	bq = Fn5587(m, w)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		x = w
		y = i
		z = 2
		goto b
	}
	K = bq
	goto u
v:
	c = i + 12
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bt&32 == 0 {
		goto Y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bw = Fn4350(m, 17135488, bv, 3)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto Z
	}
	d = 0
a:
	am = 1
	N = d<<(uint(am)%32) | am
	goto w
d:
	d = L
	goto a
g:
	m.StepsLeft = b - 1
	bN = Fn4350(m, 17135512, ak, 3)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto aa
	}
	al = 6
ab:
	L = al
	goto d
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn4350(m, 17135508, bK, 3)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bM
	goto g
ae:
	m.StepsLeft = b - 1
	bJ = Fn4350(m, 17135508, c, 3)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		ak = c
		goto g
	}
	d = 5
	goto a
af:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bG = Fn4350(m, 17135500, bF, 3)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		L = aj
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bI = Fn4350(m, 17135504, bH, 3)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto ac
	}
	d = 4
	goto a
ag:
	m.StepsLeft = b - 1
	bD = Fn4350(m, 17135500, c, 3)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		L = ai
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn4350(m, 17135504, c, 3)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto ae
	}
	d = 4
	goto a
ah:
	aj = 3
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bC = Fn4350(m, 17135496, bB, aj)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto af
	}
	d = 2
	goto a
ai:
	ai = 3
	m.StepsLeft = b - 1
	bA = Fn4350(m, 17135496, c, ai)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto ag
	}
	d = 2
	goto a
Z:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bz = Fn4350(m, 17135492, by, 3)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto ah
	}
	d = 1
	goto a
aj:
	m.StepsLeft = b - 1
	bx = Fn4350(m, 17135492, c, 3)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto ai
	}
	d = 1
	goto a
Y:
	m.StepsLeft = b - 1
	bu = Fn4350(m, 17135488, c, 3)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto aj
	}
	d = 0
	goto a
ad:
	d = 5
	goto a
aa:
	al = 7
	goto ab
x:
	m.StepsLeft = b - 1
	bP = Fn2883(m, B, K, N)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		x = K
		y = N
		z = 3
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ag, ah, ai, aj, ak, y, al, am, an, c, z, A, ao, ap, aq int32
	var ar, as, at, au, g, av, N, B, aw, ax, ay, az, aA, C, aB, aC int32
	var aD, d, O, P, aE, aF, aG, aH, aI, aJ, aK, D, aL, Q, e, h int32
	var aM, aN, n, E, o, R, aO, p, aP, aQ, aR, q, r, s, aS, S int32
	var aT, aU, T, i, f, j, aV, U, V, W, aW, aX, F, aY, X, aZ int32
	var a0, Y, Z, aa, ab, a1, a2, a3, a4, a5, a6, G, a7, a8, a9, ac int32
	var ba, k, bb, bc, t, bd, ad, H, be, bf, ae, bg, l, bh, u, bi int32
	var bj, bk, I, bl, bm, af, J, bn, bo, bp, bq, v, w, x, br, bs int32
	var bt, bu, bv, bw, K, bx, by, bz int32
	_ = bo
	L = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	c = l0
	z = l1
	A = L
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	g = L
h:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(g == N) != 0 {
		goto i
	}
	k = A
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	t = c
l:
	bd = m.G1
	if t != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
	u = t
p:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 2) != 0 {
		goto q
	}
	I = u
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	J = k
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto u
	}
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+8))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = al
	z = an
	A = am
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = v
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = w
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	m.StepsLeft = b
	return 0
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	g = au
	goto h
i:
	B = 0
	aw = m.G1
	if aw == 2 {
		goto x
	}
	d = 1
	O = B
	P = B
y:
	aE = m.G1
	if aE == 2 {
		goto z
	}
	D = B
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	e = O
	h = P
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	q = d
	r = e
	s = h
E:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(D == S) != 0 {
		goto F
	}
	T = r
G:
	i = q
	f = T
	j = s
b:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	U = i
	V = f
	W = j
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	F = U
K:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(D == 1) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		v = c
		w = A
		x = 0
		goto a
	}
	k = ac
	goto j
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d = aB
	O = aD
	P = aC
	goto y
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	ac = 0
	goto c
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = aK
	goto A
B:
	Q = 2
	e = Q
	h = base.B2i32(c == Q)
	goto C
D:
	if h != 0 {
		i = d
		f = e
		j = h
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aN == 0 {
		U = d
		V = e
		W = h
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if n <= d {
		i = d
		f = e
		j = n
		goto b
	}
	if d < 0 {
		goto O
	}
	o = d
P:
	R = 2
	aO = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = *(*int32)(unsafe.Add(a, uint32(aO+o<<(uint(R)%32))))
	if p == -1 {
		i = o
		f = R
		j = p
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+o<<2)))
	q = aR - p
	r = aP
	s = p
	goto E
O:
	E = d + n
	if E <= 0 {
		i = E
		f = e
		j = n
		goto b
	}
	o = E
	goto P
F:
	m.StepsLeft = b - 1
	aT = Fn5304(m, r, s, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		Y = q
		Z = r
		aa = s
		ab = 0
		goto d
	}
	T = aT
	goto G
H:
	ac = f
	goto c
J:
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aX
	goto K
L:
	m.StepsLeft = b - 1
	Fn2311(m, F, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	aZ = m.G1
	if aZ == X {
		Y = F
		Z = V
		aa = W
		ab = X
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	t = bc
	goto l
m:
	ad = bd
	goto n
o:
	H = t
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
	l = H
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
U:
	u = l
	goto p
R:
	m.StepsLeft = b - 1
	bf = Fn5582(m, 16821677, 3)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bg = m.G1
	if bg == ae {
		v = H
		w = k
		x = ae
		goto a
	}
	l = bf
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	if l == 0 {
		H = l
		goto Q
	}
	goto U
q:
	m.StepsLeft = b - 1
	bj = Fn5587(m, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		v = u
		w = k
		x = 2
		goto a
	}
	I = bj
	goto r
s:
	m.StepsLeft = b - 1
	bm = Fn395(m, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	J = bm<<(uint(af)%32) | af
	goto t
u:
	m.StepsLeft = b - 1
	bo = Fn2883(m, z, I, J)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		v = I
		w = J
		x = 3
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return 1
}
func Fn495(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, o, ag, ah, ai, b, H, I, aj, ak, al int32
	var am, an, ao, ap, J, aq, ar, K, p, h, as, at, L, N, O, j int32
	var au, P, k, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, i int32
	var q, Q, r, s, t, aG, aH, aI, aJ, aK, aL, aM, u, aN, aO, v int32
	var d, aP, R, aQ, aR, w, aS, S, T, e, U, x, y, z, aT, aU int32
	var A, B, C, D, E, F, aV, aW, V, aX, aY, W, X, Y, Z, aZ int32
	var a0, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, ba, aa, l, bb, bc int32
	var bd, be, bf, bg, bh, G, bi, bj, bk int32
	_ = aW
	n = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	b = l0
	H = n
	I = n
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	J = n
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	p = H
	h = I
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	j = p
m:
	au = m.G1
	P = 0
	if base.B2i32(au == P)|base.B2i32(J == P) != 0 {
		goto n
	}
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	aa = j
q:
	l = aa
a:
	bb = m.G1
	if bb == 0 {
		goto r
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
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = ag
	H = ah
	I = ai
	goto g
s:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = c
	return 0
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	J = ap
	goto i
j:
	ar = m.G0
	K = ar - 16
	m.G0 = K
	p = base.B2i32(b == 0)
	h = K
	goto k
l:
	if p != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	N = at & 31
t:
	switch N - 10 {
	case 0:
		goto u
	default:
		l = 0
		goto a
	case 11:
		goto v
	}
b:
	L = base.I32_rotl(b, int32(31))
	if 5 < uint32(L) {
		goto w
	}
	if int32(base.Ui32(int32(43))>>(uint(L)%32))&1 != 0 {
		l = 0
		goto a
	}
w:
	N = b&1 | 20
	goto t
u:
	j = h + 12
	goto m
v:
	O = 1
	l = int32(uint32(b^-1)>>(uint(O)%32)) & O
	goto a
n:
	k = 0
	av = m.G1
	if av == 2 {
		goto x
	}
	i = b
	q = j
	Q = k
	r = k
	s = k
	t = 1
y:
	aG = m.G1
	if aG == 2 {
		goto z
	}
	u = k
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	d = Q
C:
	aP = m.G1
	R = 0
	if base.B2i32(aP == R)|base.B2i32(u == R) != 0 {
		goto D
	}
	w = i
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	D = w
	E = r
	F = s
G:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
c:
	a8 = m.G1
	if a8 == 1 {
		goto s
	}
	goto o
x:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aA
	q = aF
	Q = aC
	r = aD
	s = aE
	t = aB
	goto y
d:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	goto c
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	u = aM
	goto A
B:
	aO = m.G0
	v = aO - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	d = v
	goto C
D:
	m.StepsLeft = c - 1
	aQ = Fn4075(m, i)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		W = i
		X = r
		Y = s
		Z = 0
		goto d
	}
	w = aQ
	goto E
F:
	S = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	T = 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e&T != 0 {
		goto K
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&8192 != 0 {
		goto L
	}
	z = -1
M:
	if y&16384 == 0 {
		goto N
	}
	A = int32(uint32(y)>>15) & 7
	B = z
	C = e + 8
e:
	D = C
	E = A
	F = B
	goto G
K:
	U = 1
	x = e >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e>>(uint(U)%32) ^ x - x
	A = T
	B = x | U
	C = d + 8
	goto e
L:
	z = 1
	goto M
N:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	A = aT
	B = z
	C = aU
	goto e
H:
	m.StepsLeft = c - 1
	aW = Fn1580(m, F, D, E, q, t, 4, 0, 194)
	a = m.M
	c = m.StepsLeft
	V = 1
	aX = m.G1
	if aX == V {
		W = D
		X = E
		Y = F
		Z = V
		goto d
	}
	goto I
J:
	m.G0 = d + 16
	goto c
p:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = (ba ^ -1) & 1
	goto q
r:
	m.G0 = h + 16
	m.StepsLeft = c
	return l
}
func Fn535(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, F, G, H, I, J, s, K, L, N, c, w, g, O, P, Q int32
	var R, S, T, U, d, V, x, e, y, f, z, A, B, h, W, C int32
	var X, Y, i, Z, aa, D, ab, j, ac, ad, k, ae, af, ag, t, ah int32
	var u, ai, aj, l, ak, al, am, E, an, n, o, p, q, ao, ap, aq int32
	var ar, as, at, v, au, av, aw int32
	r = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	c = l0
	w = r
	g = r
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	d = r
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = w
i:
	W = m.G1
	C = 0
	if base.B2i32(W == C)|base.B2i32(d == C) != 0 {
		goto j
	}
	i = h
k:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
	j = g
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	k = i
o:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(d == 2) != 0 {
		goto p
	}
	t = k
q:
	ah = m.G1
	if ah != 0 {
		goto r
	}
	u = base.B2i32(t == 1)
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	l = c
u:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	E = l
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = K
	w = N
	g = L
	goto e
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = q
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = b
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto g
h:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
b:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		goto A
	}
B:
	B = 0
C:
	h = B
	goto i
c:
	switch c {
	case 0:
		e = 18598476
		goto b
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if c&1 != 0 {
		goto F
	}
	x = 18599684
G:
	e = x
	goto b
E:
	e = 18598472
	goto b
D:
	e = 18598468
	goto b
F:
	x = 18598396
	goto G
A:
	f = y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(f&3 == 0)&base.B2i32(z&8223 == 8194) != 0 {
		goto I
	}
	if z&31 != 28 {
		B = f
		goto C
	}
I:
	A = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if A != 0 {
		f = A
		goto H
	}
	goto B
j:
	m.StepsLeft = b - 1
	X = Fn541(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		n = c
		o = h
		p = g
		q = 0
		goto a
	}
	i = X
	goto k
l:
	m.StepsLeft = b - 1
	aa = Fn2338(m, c, 17139888)
	a = m.M
	b = m.StepsLeft
	D = 1
	ab = m.G1
	if ab == D {
		n = c
		o = i
		p = g
		q = D
		goto a
	}
	j = aa
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = ad
	goto o
p:
	m.StepsLeft = b - 1
	af = m.T0[k].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		n = c
		o = k
		p = j
		q = 2
		goto a
	}
	t = af
	goto q
r:
	u = t
	goto s
t:
	if u != 0 {
		E = c
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	l = aj
	goto u
v:
	m.StepsLeft = b - 1
	Fn2311(m, l, 16913582, 0)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		n = l
		o = u
		p = j
		q = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b
	return E
}
func Fn560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, ab, ac, z, ad, ae, A, e, af, ag, ah, ai, aj, ak int32
	var al, h, am, i, an, ao, B, ap, aq, C, j, ar, k, D, d, l int32
	var o, as, E, at, p, au, F, av, aw, f, ax, G, H, ay, q, az int32
	var aA, aB, aC, aD, r, aE, aF, aG, g, I, J, aH, aI, aJ, aK, aL int32
	var aM, aN, s, aO, aP, aQ, n, t, aR, K, aS, aT, c, aU, aV, aW int32
	var L, aX, aY, N, O, u, P, aZ, Q, R, S, T, a0, a1, a2, a3 int32
	var a4, a5, v, a6, a7, a8, U, a9, V, W, ba, w, x, y, bb, bc int32
	var bd, be, bf, bg, X, bh, bi, bj int32
	Y = m.G1
	if Y == 2 {
		goto e
	}
	A = l0
	e = l1
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	h = 0
h:
	am = m.G1
	if am != 0 {
		goto i
	}
	i = base.B2i32(e&1 == 0)
j:
	an = m.G1
	if i|an != 0 {
		goto k
	}
	j = e >> 1
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	l = i
	o = j
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	p = o
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	f = p
t:
	ax = m.G1
	G = 0
	if base.B2i32(ax == G)&base.B2i32(G <= f+1073741824) != 0 {
		goto u
	}
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	V = f
w:
	W = V
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 8
	ac = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = ad
	e = ae
	goto f
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = x
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	m.StepsLeft = b
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = al
	goto h
i:
	i = A
	goto j
k:
	ao = m.G1
	B = 0
	if base.B2i32(ao == B)|base.B2i32(h == B) != 0 {
		goto z
	}
	C = e
A:
	j = C
	goto l
z:
	m.StepsLeft = b - 1
	ap = Fn3881(m, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		w = i
		x = e
		y = 0
		goto b
	}
	C = ap
	goto A
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	if uint32(j) <= 250 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	d = -1
a:
	l = base.B2i32(d != -1)
	o = d
	goto n
D:
	if -2 < k {
		goto E
	}
	switch k&255 - 1 {
	case 0:
		D = 200809
		goto F
	case 1:
		goto G
	default:
	case 3:
		goto H
	case 5, 6:
		goto I
	case 9:
		goto J
	case 10:
		goto K
	}
E:
	D = k
F:
	d = D
	goto a
B:
	k = int32(*(*int16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[6]))))
	if k != 0 {
		goto D
	}
	goto C
J:
	d = 0
	goto a
I:
	d = 1
	goto a
K:
	d = 2147483647
	goto a
H:
	d = 65536
	goto a
G:
	d = 131072
	goto a
o:
	if l != 0 {
		f = o
		goto t
	}
	E = 2
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if at == 0 {
		W = E
		goto x
	}
	p = E
	goto p
q:
	m.StepsLeft = b - 1
	Fn2409(m, 16841101)
	a = m.M
	b = m.StepsLeft
	F = 1
	av = m.G1
	if av == F {
		w = l
		x = p
		y = F
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	H = 1
	m.StepsLeft = b
	return f<<(uint(H)%32) | H
v:
	q = 0
	az = m.G1
	if az == 2 {
		goto L
	}
	g = f
	I = q
	J = q
M:
	aH = m.G1
	if aH == 2 {
		goto N
	}
	s = q
O:
	aO = m.G1
	if aO == 0 {
		goto P
	}
	n = I
	t = J
Q:
	aR = m.G1
	K = 0
	if base.B2i32(aR == K)|base.B2i32(s == K) != 0 {
		goto R
	}
	c = n
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
U:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
W:
	aY = m.G1
	if aY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		w = l
		x = f
		y = 2
		goto b
	}
	V = U
	goto w
L:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aE
	I = aG
	J = aF
	goto M
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	U = 0
	goto c
N:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	s = aN
	goto O
P:
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	n = aQ
	t = aP
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn2662(m, n, t, 10, 20)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		S = n
		T = 0
		goto d
	}
	c = aS
	goto S
T:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV&-253953 | 57344
	goto U
V:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aX = m.G1
	if aX == L {
		S = c
		T = L
		goto d
	}
	goto W
X:
	N = g >> 31
	O = N ^ g - N
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&16384 != 0 {
		goto Y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	Q = u
	R = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	if g < 0 {
		goto aa
	}
ab:
	U = c
	goto c
Y:
	P = u&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	R = O
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q & -8193
	goto ab
y:
	m.StepsLeft = b
	return W
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	f := m.M
	var n, p, b, a, o, d, q, r, s, t, u, v, e, c, g, i int32
	var j, w, k, l int32
	n = *(*int32)(unsafe.Add(f, uint32(l0)))
	p = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(p) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	b = l3
	a = n
	o = p
f:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = o + 1
	d = int32(*(*uint8)(unsafe.Add(f, uint32(o))))
	if d == 223 {
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(f, uint32(d<<1)+uint32(_consts[9]))))
	if t&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	e = b
	c = a | 262144
	g = d + 32
a:
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(g)
	if c&32768 != 0 {
		goto h
	}
	i = c
i:
	j = e + 1
	w = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(w) {
		k = j
		l = i
		goto b
	}
	if uint32(j) < uint32(l4) {
		b = j
		a = i
		o = w
		goto f
	}
	k = j
	l = i
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = l
	m.StepsLeft = h
	return k - l3
d:
	k = l3
	l = n
	goto b
e:
	k = l3
	l = n
	goto b
g:
	if a&8192 != 0 {
		goto j
	}
	if a&524288 == 0 {
		e = b
		c = a
		g = 223
		goto a
	}
	s = 115
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(s)
	e = b + 1
	c = a | 262144
	g = s
	goto a
j:
	q = 83
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(q)
	if a&32768 != 0 {
		goto k
	}
	r = q
l:
	e = b + 1
	c = a | 262144
	g = r
	goto a
k:
	r = 115
	goto l
c:
	u = d - 170
	if int32(1)<<(uint(u)%32)&67585 != 0 {
		goto m
	}
	v = 0
n:
	if v != 0 {
		e = b
		c = a
		g = d
		goto a
	}
	if d == 255 {
		e = b
		c = a
		g = d
		goto a
	}
	if t&64 == 0 {
		e = b
		c = a
		g = d
		goto a
	}
	if a&8192 == 0 {
		e = b
		c = a
		g = d
		goto a
	}
	e = b
	c = a | 262144
	g = d - 32
	goto a
m:
	v = base.B2i32(uint32(u) <= 16)
	goto n
h:
	i = c ^ 57344
	goto i
}
func Fn593(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aB, aC, aD, aE, aF, q, aG, aH, aI, aJ, r, F, G, s, aK int32
	var aL, aM, aN, aO, aP, aQ, t, aR, aa, H, aS, aT, aU, aV, aW, u int32
	var aX, aY, aZ, a0, e, c, d, ab, a1, a2, a3, a4, a5, a6, a7, h int32
	var a8, ac, ad, i, a9, I, j, ba, ae, af, bb, bc, k, bd, be, l int32
	var n, bf, ag, bg, ah, bh, v, bi, w, bj, ai, bk, bl, J, bm, aj int32
	var ak, K, al, bn, am, an, ao, ap, bo, bp, L, bq, br, bs, x, y int32
	var z, A, B, bt, bu, bv, bw, bx, by, C, bz, bA, bB, N, bC, f int32
	var bD, aq, bE, ar, bF, as, o, O, bG, P, bH, bI, bJ, bK, bL, at int32
	var bM, bN, au, Q, bO, bP, bQ, bR, bS, bT, bU, av, bV, bW, R, bX int32
	var aw, bY, bZ, D, b0, ax, b1, b2, S, T, b3, b4, b5, b6, b7, b8 int32
	var ay, b9, ca, cb, az, aA, cc, g, cd, U, ce, cf, cg, ch, V, W int32
	var X, Y, Z, ci, cj, ck, cl, cm, cn, E, co, cp, cq int32
	p = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	r = l0
	F = p
	G = p
	s = p
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	t = p
j:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(t == aa) != 0 {
		goto k
	}
	f = G
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	o = r
	O = F
n:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
	g = O
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	U = s
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(t == 2) != 0 {
		goto u
	}
b:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aG
	F = aJ
	G = aH
	s = aI
	goto h
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	m.StepsLeft = b
	return 0
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	t = aQ
	goto j
k:
	H = 0
	aS = m.G1
	if aS == 2 {
		goto w
	}
	e = r
	c = 12
	d = 17144604
	ab = H
x:
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	h = H
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	ad = H
	i = ab
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	j = i
D:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(h == ae) != 0 {
		goto E
	}
	k = d
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	l = k
	n = j
e:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	v = l
I:
	bi = m.G1
	if bi != 0 {
		goto J
	}
	w = v + 16
K:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	J = c
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
O:
	aj = w
	ak = J
	K = v
	al = n
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	am = aj
	an = ak
	ao = K
	ap = al
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	L = am
T:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		V = r
		W = F
		X = G
		Y = s
		Z = 0
		goto c
	}
	f = N
	goto l
w:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e = aX
	c = aY
	d = aZ
	ab = a0
	goto x
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = B
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	N = 0
	goto d
y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(d+32)))
	ad = base.B2i32(ac&2 == 0)
	i = ac
	goto B
C:
	if ad != 0 {
		l = d
		n = i
		goto e
	}
	if i&1 == 0 {
		am = e
		an = c
		ao = d
		ap = i
		goto R
	}
	I = c + 16
	if 320 < uint32(I) {
		l = d
		n = I
		goto e
	}
	j = I
	goto D
E:
	af = 0
	m.StepsLeft = b - 1
	bb = Fn2668(m, e, 2, af, d, j)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		x = e
		y = c
		z = d
		A = j
		B = af
		goto a
	}
	k = bb
	goto F
G:
	be = base.B2i32(c == 0)
	if c == 0 {
		aj = be
		ak = c
		K = k
		al = j
		goto P
	}
	base.MemoryFill(m, k+16, int32(0), c)
	N = k
	goto d
H:
	ag = 0
	m.StepsLeft = b - 1
	bg = Fn2668(m, e, ag, ag, l, 20)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bh = m.G1
	if bh == ah {
		x = e
		y = c
		z = l
		A = n
		B = ah
		goto a
	}
	v = bg
	goto I
J:
	w = e
	goto K
L:
	ai = 1
	m.StepsLeft = b - 1
	bk = Fn2663(m, ai, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ai {
		x = w
		y = c
		z = v
		A = n
		B = 2
		goto a
	}
	J = bk
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	goto O
Q:
	N = K
	goto d
S:
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	L = bp
	goto T
U:
	m.StepsLeft = b - 1
	Fn2311(m, L, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		x = L
		y = an
		z = ao
		A = ap
		B = 3
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = f + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ar = bE & 2
	if ar != 0 {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = bF
Y:
	o = as
	O = ar
	goto n
X:
	as = aq
	goto Y
o:
	P = 0
	bH = m.G1
	if bH == 2 {
		goto Z
	}
	au = P
	Q = P
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	av = P
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	R = au
ae:
	bX = m.G1
	aw = 0
	if base.B2i32(bX == aw)|base.B2i32(av == aw) != 0 {
		goto af
	}
	D = Q
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = 1
	cc = m.G1
	if cc == aA {
		V = o
		W = O
		X = f
		Y = s
		Z = aA
		goto c
	}
	g = az
	goto p
Z:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = bM
	Q = bN
	goto aa
ai:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	az = 0
	goto f
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	av = bU
	goto ac
ad:
	bW = *(*int32)(unsafe.Add(a, _consts[10]))
	R = bW
	goto ae
af:
	m.StepsLeft = b - 1
	bY = Fn2669(m, R, 20, 17936640)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ai
	}
	D = bY
	goto ag
ah:
	ax = D + 16
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+12))))
	if b1&2 == 0 {
		goto aj
	}
	S = ax
ak:
	T = S + 12
	*(*int32)(unsafe.Add(a, uint32(S+16))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = T
	az = D
	goto f
aj:
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	S = b2
	goto ak
q:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	U = base.B2i32(g == 0)
	goto r
s:
	if U != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn2721(m, f, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		V = o
		W = g
		X = f
		Y = U
		Z = 2
		goto c
	}
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(o))) = 8589934592
	m.StepsLeft = b
	return f
}
func Fn621(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, at, au, av, aw, ax, J, ay, az, g, K, aA, aB, aC, aD, aE int32
	var aF, aG, h, aH, aI, i, aJ, L, aK, aL, aM, aN, aO, N, aP, aQ int32
	var j, u, aR, aS, aT, aU, aV, aW, aX, aY, O, aZ, a0, P, a1, a2 int32
	var a3, a4, a5, a6, a7, Q, a8, a9, ba, R, bb, e, bc, k, bd, be int32
	var bf, l, bg, S, bh, bi, n, bj, f, bk, bl, bm, bn, bo, o, bp int32
	var bq, br, bs, c, T, U, v, bt, bu, bv, bw, bx, by, bz, w, bA int32
	var V, p, d, bB, W, bC, X, bD, x, Y, q, bE, Z, aa, r, y int32
	var bF, ab, z, bG, ac, bH, bI, A, bJ, bK, ad, bL, ae, af, ag, B int32
	var ah, bM, bN, s, ai, aj, ak, bO, bP, al, bQ, am, bR, an, ao, ap int32
	var aq, ar, bS, bT, bU, bV, bW, bX, t, bY, bZ, b0, C, b1, D, b2 int32
	var E, F, G, H, b3, b4, b5, b6, b7, b8, as, b9, ca, cb int32
	I = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	g = l0
	K = I
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	h = I
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	i = K
k:
	aJ = m.G1
	L = 0
	if base.B2i32(aJ == L)|base.B2i32(h == L) != 0 {
		goto l
	}
	e = g
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	k = base.B2i32(e == 0)
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	l = e
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	n = l
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	D = n
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = ay
	K = az
	goto g
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = H
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(as))) = F
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = G
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	h = aG
	goto i
j:
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	i = aI
	goto k
l:
	aK = m.G1
	if aK == 2 {
		goto y
	}
	j = g
	u = i
z:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto A
	}
	O = 0
B:
	if base.B2i32(aR == 0)|base.B2i32(O == 0) != 0 {
		goto C
	}
	P = j
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		F = g
		G = i
		H = 0
		goto a
	}
	e = R
	goto m
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = aP
	u = aQ
	goto z
F:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = u
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	R = 0
	goto c
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	O = aY
	goto B
C:
	m.StepsLeft = b - 1
	aZ = Fn6053(m, j, u, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto F
	}
	P = aZ
	goto D
E:
	R = P
	goto c
n:
	k = i
	goto o
p:
	if k != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be&31 == 5 {
		n = e
		goto u
	}
d:
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	l = bf
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, l, 16835791, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	bh = m.G1
	if bh == S {
		F = l
		G = k
		H = S
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = 0
	bk = m.G1
	if bk == 2 {
		goto G
	}
	c = n
	T = f
	U = f
	v = f
H:
	bt = m.G1
	if bt == 2 {
		goto I
	}
	w = f
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	p = T
	d = U
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	x = p
	Y = f
	q = v
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	r = x
	y = d
P:
	bF = m.G1
	if r != 0 {
		goto Q
	}
	ab = 1
R:
	z = 0
	bG = m.G1
	if base.B2i32(bG == z)|base.B2i32(w == z) != 0 {
		goto S
	}
	ac = z
T:
	if ac != 0 {
		goto U
	}
	A = y
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	ae = c
	af = r
X:
	ag = ae
	B = af
	ah = A
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	s = ag
	ai = B
	aj = ah
	ak = q
aa:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(w == 1) != 0 {
		goto ab
	}
	am = s
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b1 = m.G1
	if b1 == 1 {
		F = n
		G = k
		H = 2
		goto a
	}
	D = C
	goto w
G:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = bp
	T = bq
	U = br
	v = bs
	goto H
e:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aq
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	C = 0
	goto b
I:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	w = bz
	goto J
K:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	p = base.B2i32(V&65536 == 0)
	d = V
	goto L
M:
	if p != 0 {
		s = c
		ai = p
		aj = d
		ak = v
		goto aa
	}
	W = c + 12
	if d&8192 != 0 {
		goto ae
	}
	X = W
af:
	bD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = 1
	Y = base.B2i32(uint32(d&532676608) < 12582912)
	q = X + bD
	goto N
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bC
	goto af
O:
	if Y != 0 {
		ag = c
		B = x
		ah = d
		goto Y
	}
	Z = 127
	aa = int32(uint32(d)>>22) & Z
	r = base.B2i32(aa != Z)
	y = aa
	goto P
Q:
	ab = bF
	goto R
S:
	ac = ab
	goto T
U:
	m.StepsLeft = b - 1
	bH = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		an = c
		ao = r
		ap = y
		aq = q
		ar = 0
		goto e
	}
	A = bH
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn1951(m, A)
	a = m.M
	b = m.StepsLeft
	ad = bK + 12
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ad
	af = bL
	goto X
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(B+q)))
	C = bN
	goto b
ab:
	m.StepsLeft = b - 1
	bP = Fn5216(m, s)
	a = m.M
	b = m.StepsLeft
	al = 1
	bQ = m.G1
	if bQ == al {
		an = s
		ao = ai
		ap = aj
		aq = ak
		ar = al
		goto e
	}
	am = bP
	goto ac
ad:
	C = am
	goto b
x:
	E = 1
	m.StepsLeft = b
	return (D&1073741823|int32(uint32(D)>>(uint(E)%32))&1073741824)<<(uint(E)%32) | E
}
func Fn694(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, w, x, y, z, A, h, B, C, D, l, b, n, E, F, G int32
	var H, I, J, K, o, L, N, i, p, d, O, q, j, r, e, P int32
	var f, Q, s, t, R, S, u, v, T, U, V, W, X, Y, Z, k int32
	var aa, ab, ac int32
	g = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	l = l0
	b = l1
	n = g
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	o = g
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	j = l
	r = g
	e = n
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	f = b
j:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(o == s) != 0 {
		goto k
	}
	u = f
l:
	v = u
m:
	T = m.G1
	if T == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = B
	b = C
	n = D
	goto d
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 12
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
	o = K
	goto f
g:
	N = m.G0
	i = N - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	d = b + 4
a:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	j = q
	r = base.B2i32(O == q)
	e = i
	goto h
b:
	switch b {
	case 0:
		d = 18598476
		goto a
	default:
	case 2:
		goto p
	case 6:
		goto q
	}
	if b&1 != 0 {
		goto r
	}
	p = 18599684
s:
	d = p
	goto a
q:
	d = 18598472
	goto a
p:
	d = 18598468
	goto a
r:
	p = 18598396
	goto s
i:
	if r != 0 {
		v = b
		goto m
	}
	f = e + 12
	goto j
k:
	t = 1
	m.StepsLeft = c - 1
	R = Fn4062(m, t, f, j)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == t {
		goto o
	}
	u = R
	goto l
n:
	m.G0 = e + 16
	m.StepsLeft = c
	return v
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, j, k int32
	var g, h, n, D, E, F, G, H, I, J, o, K, L, i, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad, ae, af int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	g = l3
	h = l4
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
	i = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	g = A
	h = B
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	i = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn3848(m, i, 83, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 21248
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	m.StepsLeft = c
	return b
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, i int32
	var j, k, l, g, o, F, G, H, I, J, K, L, p, N, O, h int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	i = l1
	j = l2
	k = l3
	l = l4
	g = l5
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
	h = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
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
	i = z
	j = A
	k = B
	l = C
	g = D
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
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
	O = *(*int32)(unsafe.Add(a, uint32(f)+172))
	h = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn3848(m, h, 20, 40)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	m.StepsLeft = e
	return b
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, u, v, w, x, y, e, z, A, B, C, D, d, j, h, f int32
	var k, E, F, G, H, I, J, K, l, L, o, N, O, P, i, Q int32
	var R, p, S, b, T, q, U, V, r, s, W, X, Y, Z, aa, ab int32
	var g, ac, ad, ae int32
	var t, af, ag int64
	n = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	j = l1
	h = l2
	f = l3
	k = n
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	l = n
e:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(l == o) != 0 {
		goto f
	}
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	i = k
i:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	b = i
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
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 20
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = z
	j = A
	h = B
	f = C
	k = D
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 20
	m.StepsLeft = c
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto e
f:
	m.StepsLeft = c - 1
	Fn861(m, d, h)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		r = k
		s = 0
		goto a
	}
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)+172))
	i = P
	goto i
j:
	m.StepsLeft = c - 1
	R = Fn3848(m, i, 103, 36)
	a = m.M
	c = m.StepsLeft
	p = 1
	S = m.G1
	if S == p {
		r = i
		s = p
		goto a
	}
	b = R
	goto k
l:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = q + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = c
	return b
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, X, Y, g, Z, aa int32
	var ab int32
	var q, ac, ad, ae, af int64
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
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 20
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
	L = Fn3848(m, i, 79, 52)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 20224
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	p = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	S = R & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(S)
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = af
	m.StepsLeft = c
	return b
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, x, y, f, z, A, B, C, d, g, h, e, D, E int32
	var F, G, H, I, J, k, K, n, L, N, l, O, P, i, Q, R int32
	var o, S, b, T, p, U, V, q, r, s, W, X, Y, Z, aa, ab int32
	var j, ac, ad, ae int32
	var t, af, ag int64
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	e = l3
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	k = 0
e:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto f
	}
	l = g
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	i = h
i:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	b = i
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
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = z
	g = A
	h = B
	e = C
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	k = J
	goto e
f:
	m.StepsLeft = c - 1
	L = Fn749(m, d, g, h, e)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		q = g
		r = h
		s = 0
		goto a
	}
	l = L
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)+172))
	i = P
	goto i
j:
	m.StepsLeft = c - 1
	R = Fn3848(m, i, 11, 32)
	a = m.M
	c = m.StepsLeft
	o = 1
	S = m.G1
	if S == o {
		q = l
		r = i
		s = o
		goto a
	}
	b = R
	goto k
l:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2816
	af = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	p = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = p + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = c
	return b
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, z, A, i, ac int32
	var ad, aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, ae, a2, a3, a4, j int32
	var g, a5, af, a6, ag, B, a7, a8, a9, ba, bb, C, bc, bd, be, c int32
	var ah, D, bf, bg, bh, bi, bj, bk, bl, E, bm, bn, ai, aj, bo, F int32
	var G, bp, ak, H, bq, br, f, bs, I, bt, bu, bv, bw, al, bx, am int32
	var an, by, ao, ap, aq, bz, bA, bB, bC, bD, bE, J, bF, bG, bH, K int32
	var bI, k, bJ, bK, r, bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU int32
	var s, n, ar, as, at, bV, bW, bX, bY, bZ, b0, b1, L, b2, b3, au int32
	var b4, b5, e, N, b6, b7, b8, t, O, b9, av, aw, ca, cb, P, cc int32
	var cd, ce, Q, R, S, cf, T, cg, ch, ci, ax, ay, az, aA, cj, ck int32
	var cl, cm, cn, co, o, cp, cq, cr, aB, cs, aC, ct, cu, cv, cw, U int32
	var cx, aD, cy, cz, cA, cB, cC, u, cD, cE, cF, cG, V, W, d, X int32
	var cH, cI, cJ, cK, cL, cM, cN, v, cO, aE, cP, cQ, cR, aF, cS, cT int32
	var cU, cV, aG, cW, w, cX, cY, cZ, Y, Z, c0, c1, c2, c3, c4, c5 int32
	var x, c6, c7, c8, aH, c9, aI, da, aa, ab, db, dc, dd, de, df, dg int32
	var p, dh, di, dj int32
	_ = cg
	y = 0
	aJ = m.G1
	if aJ == 2 {
		goto l
	}
	z = l0
	A = l1
	i = l2
	ac = y
	ad = y
m:
	aT = m.G1
	if aT == 2 {
		goto n
	}
	q = y
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	j = ac
	g = ad
q:
	a5 = m.G1
	if j != 0 {
		goto r
	}
	af = 1
s:
	if af != 0 {
		goto t
	}
	aC = j
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	U = aC
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	aI = i
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = aO
	A = aS
	i = aP
	ac = aQ
	ad = aR
	goto m
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ab
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	m.StepsLeft = b
	return 0
n:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = aZ
	goto o
p:
	a1 = m.G0
	ae = a1 - 16
	m.G0 = ae
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	a4 = Fn6142(m, a3)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(base.B2i32(a4 != 0) == 0)
	g = ae
	goto q
r:
	af = a5
	goto s
t:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(q == ag) != 0 {
		goto A
	}
	k = j
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
D:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
F:
	aC = k
	goto u
A:
	B = 0
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	c = i
	ah = B
	D = B
H:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	E = B
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	G = ah
L:
	bp = m.G1
	ak = 0
	if base.B2i32(bp == ak)|base.B2i32(E == ak) != 0 {
		goto M
	}
	f = G
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	I = base.B2i32(f == 0)
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
R:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(E == 1) != 0 {
		goto S
	}
	am = f
T:
	an = am
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		aa = j
		ab = 0
		goto a
	}
	k = K
	goto B
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	be = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = bc
	ah = be
	D = bd
	goto H
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	K = 0
	goto b
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	E = bl
	goto J
K:
	bn = base.B2i32(c == 0)
	if c == 0 {
		F = bn
		goto c
	}
	ai = c & 3
	if ai != 0 {
		F = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(aj&31 != 5)
	if aj&31 != 5 {
		F = bo
		goto c
	}
	K = c
	goto b
c:
	G = F
	goto L
M:
	H = 0
	m.StepsLeft = b - 1
	bq = Fn6295(m, c, 3361, H, H)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ao = G
		ap = D
		aq = H
		goto e
	}
	f = bq
	goto N
O:
	I = D
	goto P
Q:
	if I != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu&31 == 5 {
		an = f
		goto U
	}
f:
	goto R
S:
	m.StepsLeft = b - 1
	bw = Fn4048(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bx = m.G1
	if bx == al {
		ao = f
		ap = I
		aq = al
		goto e
	}
	am = bw
	goto T
V:
	K = an
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	goto D
E:
	r = 0
	bL = m.G1
	if bL == 2 {
		goto W
	}
	s = 16872050
	n = g
	ar = r
	as = r
	at = r
X:
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	L = r
Z:
	b2 = m.G1
	if b2 == 0 {
		goto aa
	}
	e = ar
	N = as
ab:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	t = N
	O = at
ad:
	b9 = m.G1
	av = 0
	if base.B2i32(b9 == av)|base.B2i32(L == av) != 0 {
		goto ae
	}
	P = n
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	Q = s
	R = P
	S = t
ah:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(L == 1) != 0 {
		goto ai
	}
g:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
h:
	aB = 1
	cs = m.G1
	if cs == aB {
		aa = k
		ab = aB
		goto a
	}
	goto F
W:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = bQ
	n = bU
	ar = bR
	as = bS
	at = bT
	goto X
i:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aA
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = O
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	goto h
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	L = b1
	goto Z
aa:
	b3 = m.G0
	au = b3 - 16
	m.G0 = au
	m.StepsLeft = b - 1
	b4 = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = au
	N = base.B2i32(b5 == 2)
	goto ab
ac:
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	m.StepsLeft = b - 1
	b7 = Fn6351(m, e+8)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = b7
	O = b8
	goto ad
ae:
	aw = 0
	m.StepsLeft = b - 1
	ca = Fn2318(m, aw, t, O, s, n)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		ax = s
		ay = n
		az = t
		aA = aw
		goto i
	}
	P = ca
	goto af
ag:
	cd = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	ce = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = cd
	R = ce
	S = e + 12
	goto ah
ai:
	T = 1
	m.StepsLeft = b - 1
	cg = Fn6250(m, Q, R, T, S)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == T {
		ax = Q
		ay = R
		az = S
		aA = T
		goto i
	}
	goto g
aj:
	m.G0 = e + 16
	goto h
v:
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	m.StepsLeft = b - 1
	cw = Fn6141(m, cv)
	a = m.M
	b = m.StepsLeft
	U = base.B2i32(cw != 0)
	goto w
x:
	aD = 0
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	V = z
	W = A
	d = i
	X = U
al:
	cH = m.G1
	if cH == 2 {
		goto am
	}
	v = aD
an:
	cO = m.G1
	if cO != 0 {
		goto ao
	}
	aE = base.B2i32(d == 0)
ap:
	cP = m.G1
	if cP == 0 {
		goto aq
	}
ar:
	cR = m.G1
	aF = 0
	if base.B2i32(cR == aF)|base.B2i32(v == aF) != 0 {
		goto as
	}
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
av:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(v == 1) != 0 {
		goto aw
	}
	w = d
ax:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(v == 2) != 0 {
		goto ay
	}
az:
	cZ = m.G1
	if cZ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c9 = m.G1
	if c9 == 1 {
		aa = U
		ab = 2
		goto a
	}
	aI = aH
	goto y
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	V = cD
	W = cE
	d = cF
	X = cG
	goto al
d:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = Z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = X
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	aH = 0
	goto j
am:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	v = cN
	goto an
ao:
	aE = aD
	goto ap
aq:
	if aE != 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ&31 == 2 {
		goto av
	}
k:
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2314(m, d, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		Y = d
		Z = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cV = Fn4041(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cW = m.G1
	if cW == aG {
		Y = d
		Z = aG
		goto d
	}
	w = cV
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2462(m, w, V, W, X)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		Y = w
		Z = 2
		goto d
	}
	goto az
aA:
	aH = w
	goto j
z:
	m.G0 = g + 16
	m.StepsLeft = b
	return aI
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, V, W, X, Y, Z, j, aa, ab, ac, ad, k, s, e, t, ae int32
	var af, ag, ah, ai, aj, ak, f, al, D, am, an, g, ao, E, ap, F int32
	var aq, ar, as, at, au, G, av, aw, c, H, ax, ay, az, aA, aB, aC int32
	var aD, l, aE, n, aF, aG, aH, h, aI, I, aJ, aK, i, aL, u, v int32
	var aM, J, aN, aO, K, L, aP, aQ, aR, w, x, y, aS, aT, aU, aV int32
	var aW, aX, N, aY, aZ, a0, O, P, a1, d, a2, o, a3, z, a4, a5 int32
	var a6, a7, a8, Q, a9, ba, A, B, bb, bc, bd, be, bf, bg, bh, bi int32
	var R, S, bj, bk, bl, bm, bn, bo, bp, bq, br, T, bs, bt, bu, bv int32
	var bw, bx, by, U, bz, p, q, bA, bB, bC, bD, bE, bF, r, bG, bH int32
	var bI int32
	_ = bj
	C = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	k = l0
	s = l1
	e = l2
	t = C
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	f = C
h:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(f == D) != 0 {
		goto i
	}
	g = t
j:
	ao = m.G1
	if g != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	o = g
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 2) != 0 {
		goto o
	}
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 3) != 0 {
		goto q
	}
	U = k
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aa
	s = ad
	e = ab
	t = ac
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = q
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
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
	f = ak
	goto h
i:
	m.StepsLeft = b - 1
	am = Fn2338(m, e, 17228748)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = t
		q = 0
		goto a
	}
	g = am
	goto j
k:
	E = ao
	goto l
m:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	d = g
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
w:
	o = d
	goto n
t:
	F = 0
	aq = m.G1
	if aq == 2 {
		goto x
	}
	c = 24
	H = F
y:
	ax = m.G1
	if ax == 2 {
		goto z
	}
	l = F
A:
	aE = m.G1
	if aE != 0 {
		goto B
	}
	n = base.B2i32(c < 0)
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	h = n
E:
	aI = m.G1
	I = 0
	if base.B2i32(aI == I)|base.B2i32(l == I) != 0 {
		goto F
	}
	i = c
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	u = i
	v = h
I:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(l == 1) != 0 {
		goto J
	}
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	K = u
	L = v
M:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(l == 2) != 0 {
		goto N
	}
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = 1
	a1 = m.G1
	if a1 == P {
		p = g
		q = P
		goto a
	}
	d = O
	goto u
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = av
	H = aw
	goto y
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	O = 0
	goto c
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	l = aD
	goto A
B:
	n = H
	goto C
D:
	if n != 0 {
		u = c
		v = n
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+552)))
	h = aH
	goto E
F:
	m.StepsLeft = b - 1
	aJ = Fn2652(m, h, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		w = c
		x = h
		y = 0
		goto b
	}
	i = aJ
	goto G
H:
	if i == 0 {
		K = i
		L = h
		goto M
	}
	O = i
	goto c
J:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	J = 1
	aN = m.G1
	if aN == J {
		w = u
		x = v
		y = J
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		w = K
		x = L
		y = 2
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	goto w
o:
	z = 0
	a4 = m.G1
	if a4 == 2 {
		goto Q
	}
	A = z
	B = z
R:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto S
	}
	R = z
T:
	if base.B2i32(bb == 0)|base.B2i32(R == 0) != 0 {
		goto U
	}
V:
	bl = m.G1
	if bl == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		p = o
		q = 2
		goto a
	}
	goto p
Q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	A = a9
	B = ba
	goto R
W:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = S
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = B
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	goto d
S:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	R = bi
	goto T
U:
	S = 0
	m.StepsLeft = b - 1
	bj = Fn6281(m, A, B, S)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto W
	}
	goto V
q:
	m.StepsLeft = b - 1
	bx = Fn1041(m, k, s, o, e)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = o
		q = 3
		goto a
	}
	U = bx
	goto r
s:
	m.StepsLeft = b
	return U
}
func Fn994(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ag, ah, ai, aj, ak, F, al, am, h, i, an, ao, ap, aq, ar int32
	var as, at, e, au, G, r, av, aw, ax, ay, az, aA, aB, d, aC, aD int32
	var aE, aF, aG, aH, aI, s, aJ, t, aK, u, H, I, J, aL, aM, K int32
	var aN, aO, aP, L, aQ, aR, N, aS, aT, aU, aV, aW, O, aX, aY, aZ int32
	var a0, a1, P, a2, j, a3, a4, Q, a5, f, a6, k, a7, v, R, l int32
	var a8, w, a9, ba, bb, bc, bd, x, be, bf, bg, g, S, T, bh, bi int32
	var bj, bk, bl, bm, bn, y, bo, bp, bq, n, z, br, U, bs, bt, c int32
	var bu, bv, bw, V, bx, by, W, X, A, Y, bz, Z, aa, ab, ac, bA int32
	var bB, bC, bD, bE, bF, B, bG, bH, bI, ad, bJ, C, bK, ae, bL, bM int32
	var D, bN, bO, bP, o, p, q, bQ, bR, bS, bT, bU, bV, af, bW, bX int32
	var bY int32
	E = 0
	ag = m.G1
	if ag == 2 {
		goto h
	}
	h = l0
	i = E
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	e = E
k:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(e == G) != 0 {
		goto l
	}
	j = h
m:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	f = j
o:
	a6 = m.G1
	if a6 != 0 {
		goto p
	}
	k = base.B2i32(f == 0)
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	l = f
s:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	C = l
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	ae = C
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	D = ae
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = al
	i = am
	goto i
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = q
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(af))) = o
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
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
	e = at
	goto k
l:
	r = 0
	av = m.G1
	if av == 2 {
		goto C
	}
	d = h
D:
	aC = m.G1
	if aC == 2 {
		goto E
	}
	s = r
F:
	aJ = m.G1
	if aJ != 0 {
		goto G
	}
	t = base.B2i32(d == 0)
H:
	aK = m.G1
	if aK == 0 {
		goto I
	}
	I = t
	J = r
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
L:
	aM = m.G1
	K = 0
	if base.B2i32(aM == K)|base.B2i32(s == K) != 0 {
		goto M
	}
c:
	aO = m.G1
	if aO == 0 {
		goto N
	}
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto O
	}
P:
	aR = m.G1
	if aR == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		o = h
		p = i
		q = 0
		goto a
	}
	j = P
	goto m
C:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	d = aB
	goto D
e:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + O
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = d
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + O
	P = 0
	goto d
E:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto F
G:
	t = r
	goto H
I:
	if t != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	H = u & 31
	if H == 27 {
		goto b
	}
	if u&2048 != 0 {
		goto b
	}
	I = u
	J = base.B2i32(H != 5)
	goto J
K:
	if J != 0 {
		goto c
	}
	if I&49152 == 0 {
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn5257(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		N = 0
		goto e
	}
	goto c
N:
	P = d
	goto d
O:
	m.StepsLeft = b - 1
	Fn2415(m, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	aQ = m.G1
	if aQ == L {
		N = L
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	a4 = Fn2338(m, j, 17228748)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a5 = m.G1
	if a5 == Q {
		o = j
		p = i
		q = Q
		goto a
	}
	f = a4
	goto o
p:
	k = i
	goto q
r:
	if k != 0 {
		ae = f
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if !(0 <= v+1073741824) {
		l = v
		goto s
	}
	R = 1
	m.StepsLeft = b
	return v<<(uint(R)%32) | R
t:
	w = 0
	a9 = m.G1
	if a9 == 2 {
		goto R
	}
	g = l
	S = w
	T = w
S:
	bh = m.G1
	if bh == 2 {
		goto T
	}
	y = w
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	n = S
	z = T
W:
	br = m.G1
	U = 0
	if base.B2i32(br == U)|base.B2i32(y == U) != 0 {
		goto X
	}
	c = n
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
aa:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto ab
	}
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G1
	if bJ == 1 {
		o = l
		p = k
		q = 2
		goto a
	}
	C = ad
	goto u
R:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = be
	S = bg
	T = bf
	goto S
g:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	ad = 0
	goto f
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	y = bn
	goto U
V:
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	n = bq
	z = bp
	goto W
X:
	m.StepsLeft = b - 1
	bs = Fn2662(m, n, z, 10, 20)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ab = n
		ac = 0
		goto g
	}
	c = bs
	goto Y
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv&-253953 | 57344
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	bx = m.G1
	if bx == V {
		ab = c
		ac = V
		goto g
	}
	goto ac
ad:
	W = g >> 31
	X = W ^ g - W
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&16384 != 0 {
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = X
	Z = A
	aa = 1
af:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aa
	if g < 0 {
		goto ag
	}
ah:
	ad = c
	goto f
ae:
	Y = A&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	aa = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z & -8193
	goto ah
v:
	m.StepsLeft = b
	return C
x:
	bM = *(*int32)(unsafe.Add(a, _consts[16]))
	D = bM
	goto y
z:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = D
		p = k
		q = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, J, K, L, N, O, p, P, Q, R, e, d, w, S, T, U int32
	var V, W, X, Y, f, Z, h, aa, ab, x, ac, ad, y, g, ae, q int32
	var af, ag, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, r int32
	var at, s, au, t, z, A, B, av, aw, C, ax, ay, az, D, aA, aB int32
	var E, aC, aD, aE, aF, aG, F, aH, aI, aJ, aK, aL, G, H, aM, i int32
	var aN, aO, aP, j, aQ, aR, k, aS, aT, aU, I, aV, l, n, o, aW int32
	var aX, aY, aZ, a0, a1, u, a2, a3, a4 int32
	v = 0
	J = m.G1
	if J == 2 {
		goto f
	}
	e = l0
	d = l1
	w = v
g:
	S = m.G1
	if S == 2 {
		goto h
	}
	f = v
i:
	Z = m.G1
	if Z != 0 {
		goto j
	}
	h = base.B2i32(d&1 == 0)
k:
	aa = m.G1
	if h|aa != 0 {
		goto l
	}
	g = d >> 1
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	i = e
o:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
	j = i
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	k = j
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 3) != 0 {
		goto t
	}
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	I = k
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = P
	d = R
	w = Q
	goto g
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = o
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	m.StepsLeft = b
	return 0
h:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	f = Y
	goto i
j:
	h = w
	goto k
l:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(f == x) != 0 {
		goto y
	}
	y = h
z:
	g = y
	goto m
y:
	m.StepsLeft = b - 1
	ac = Fn3881(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		l = e
		n = h
		o = 0
		goto a
	}
	y = ac
	goto z
n:
	q = 0
	af = m.G1
	if af == 2 {
		goto A
	}
	c = e
B:
	am = m.G1
	if am == 2 {
		goto C
	}
	r = q
D:
	at = m.G1
	if at != 0 {
		goto E
	}
	s = base.B2i32(c == 0)
F:
	au = m.G1
	if au == 0 {
		goto G
	}
	A = s
	B = q
H:
	av = m.G1
	if av == 0 {
		goto I
	}
J:
	aw = m.G1
	C = 0
	if base.B2i32(aw == C)|base.B2i32(r == C) != 0 {
		goto K
	}
c:
	ay = m.G1
	if ay == 0 {
		goto L
	}
b:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(r == 1) != 0 {
		goto M
	}
N:
	aB = m.G1
	if aB == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = 1
	aM = m.G1
	if aM == H {
		l = e
		n = g
		o = H
		goto a
	}
	i = G
	goto o
A:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = al
	goto B
e:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + F
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = c
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + F
	G = 0
	goto d
C:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = as
	goto D
E:
	s = q
	goto F
G:
	if s != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	z = t & 31
	if z == 27 {
		goto b
	}
	if t&2048 != 0 {
		goto b
	}
	A = t
	B = base.B2i32(z != 5)
	goto H
I:
	if B != 0 {
		goto c
	}
	if A&49152 == 0 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5257(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		E = 0
		goto e
	}
	goto c
L:
	G = c
	goto d
M:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	aA = m.G1
	if aA == D {
		E = D
		goto e
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	aO = Fn2338(m, i, 17228748)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		l = i
		n = g
		o = 2
		goto a
	}
	j = aO
	goto q
r:
	if j != 0 {
		I = j
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	k = aR
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, k, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = k
		n = g
		o = 3
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	m.StepsLeft = b
	return d
}
func Fn1007(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ag, ah, ai, aj, ak, F, al, am, h, i, an, ao, ap, aq, ar int32
	var as, at, e, au, G, r, av, aw, ax, ay, az, aA, aB, d, aC, aD int32
	var aE, aF, aG, aH, aI, s, aJ, t, aK, u, H, I, J, aL, aM, K int32
	var aN, aO, aP, L, aQ, aR, N, aS, aT, aU, aV, aW, O, aX, aY, aZ int32
	var a0, a1, P, a2, j, a3, a4, Q, a5, f, a6, k, a7, v, R, l int32
	var a8, w, a9, ba, bb, bc, bd, x, be, bf, bg, g, S, T, bh, bi int32
	var bj, bk, bl, bm, bn, y, bo, bp, bq, n, z, br, U, bs, bt, c int32
	var bu, bv, bw, V, bx, by, W, X, A, Y, bz, Z, aa, ab, ac, bA int32
	var bB, bC, bD, bE, bF, B, bG, bH, bI, ad, bJ, C, bK, ae, bL, bM int32
	var D, bN, bO, bP, o, p, q, bQ, bR, bS, bT, bU, bV, af, bW, bX int32
	var bY int32
	E = 0
	ag = m.G1
	if ag == 2 {
		goto h
	}
	h = l0
	i = E
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	e = E
k:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(e == G) != 0 {
		goto l
	}
	j = h
m:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	f = j
o:
	a6 = m.G1
	if a6 != 0 {
		goto p
	}
	k = base.B2i32(f == 0)
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	l = f
s:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	C = l
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	ae = C
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	D = ae
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = al
	i = am
	goto i
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = q
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(af))) = o
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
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
	e = at
	goto k
l:
	r = 0
	av = m.G1
	if av == 2 {
		goto C
	}
	d = h
D:
	aC = m.G1
	if aC == 2 {
		goto E
	}
	s = r
F:
	aJ = m.G1
	if aJ != 0 {
		goto G
	}
	t = base.B2i32(d == 0)
H:
	aK = m.G1
	if aK == 0 {
		goto I
	}
	I = t
	J = r
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
L:
	aM = m.G1
	K = 0
	if base.B2i32(aM == K)|base.B2i32(s == K) != 0 {
		goto M
	}
c:
	aO = m.G1
	if aO == 0 {
		goto N
	}
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto O
	}
P:
	aR = m.G1
	if aR == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		o = h
		p = i
		q = 0
		goto a
	}
	j = P
	goto m
C:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	d = aB
	goto D
e:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + O
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = d
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + O
	P = 0
	goto d
E:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto F
G:
	t = r
	goto H
I:
	if t != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	H = u & 31
	if H == 27 {
		goto b
	}
	if u&2048 != 0 {
		goto b
	}
	I = u
	J = base.B2i32(H != 5)
	goto J
K:
	if J != 0 {
		goto c
	}
	if I&49152 == 0 {
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn5257(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		N = 0
		goto e
	}
	goto c
N:
	P = d
	goto d
O:
	m.StepsLeft = b - 1
	Fn2415(m, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	aQ = m.G1
	if aQ == L {
		N = L
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	a4 = Fn2338(m, j, 17228748)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a5 = m.G1
	if a5 == Q {
		o = j
		p = i
		q = Q
		goto a
	}
	f = a4
	goto o
p:
	k = i
	goto q
r:
	if k != 0 {
		ae = f
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(0 <= v+1073741824) {
		l = v
		goto s
	}
	R = 1
	m.StepsLeft = b
	return v<<(uint(R)%32) | R
t:
	w = 0
	a9 = m.G1
	if a9 == 2 {
		goto R
	}
	g = l
	S = w
	T = w
S:
	bh = m.G1
	if bh == 2 {
		goto T
	}
	y = w
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	n = S
	z = T
W:
	br = m.G1
	U = 0
	if base.B2i32(br == U)|base.B2i32(y == U) != 0 {
		goto X
	}
	c = n
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
aa:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto ab
	}
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G1
	if bJ == 1 {
		o = l
		p = k
		q = 2
		goto a
	}
	C = ad
	goto u
R:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = be
	S = bg
	T = bf
	goto S
g:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	ad = 0
	goto f
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	y = bn
	goto U
V:
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	n = bq
	z = bp
	goto W
X:
	m.StepsLeft = b - 1
	bs = Fn2662(m, n, z, 10, 20)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ab = n
		ac = 0
		goto g
	}
	c = bs
	goto Y
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv&-253953 | 57344
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	bx = m.G1
	if bx == V {
		ab = c
		ac = V
		goto g
	}
	goto ac
ad:
	W = g >> 31
	X = W ^ g - W
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&16384 != 0 {
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = X
	Z = A
	aa = 1
af:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aa
	if g < 0 {
		goto ag
	}
ah:
	ad = c
	goto f
ae:
	Y = A&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	aa = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z & -8193
	goto ah
v:
	m.StepsLeft = b
	return C
x:
	bM = *(*int32)(unsafe.Add(a, _consts[16]))
	D = bM
	goto y
z:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = D
		p = k
		q = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1082(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, y, z, A, B, i, C, D, E, d, j, k, F, G, H int32
	var I, J, K, L, e, N, t, O, P, c, Q, R, f, S, l, T int32
	var U, g, V, u, W, X, v, w, Y, Z, n, aa, ab, ac, o, p int32
	var q, r, ad, ae, af, ag, ah, ai, s, aj, ak, al int32
	h = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	d = l0
	j = h
	k = h
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	e = h
e:
	N = m.G1
	t = 0
	if base.B2i32(N == t)|base.B2i32(e == t) != 0 {
		goto f
	}
	c = j
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	f = k
i:
	S = m.G1
	if S == 0 {
		goto j
	}
	g = d
k:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	v = g
	w = f
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	n = v
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	ac = m.G1
	if ac == 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = C
	j = E
	k = D
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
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
	O = Fn2338(m, d, 17228784)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		o = d
		p = j
		q = k
		r = 0
		goto a
	}
	c = O
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = base.B2i32(R == 2)
	goto i
j:
	if f != 0 {
		U = *(*int32)(unsafe.Add(a, _consts[18]))
		g = U
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&1 == 0 {
		v = d
		w = l
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = l & -2
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16792751, 0)
	a = m.M
	b = m.StepsLeft
	u = 1
	W = m.G1
	if W == u {
		o = g
		p = c
		q = f
		r = u
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	n = Z
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, n, 16784062, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		o = n
		p = c
		q = w
		r = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1301(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, z, A, B, C, D, q, E, F, e, i, G, H, I, J, K int32
	var L, N, f, O, r, P, Q, c, R, S, g, T, h, U, j, V int32
	var W, d, X, s, Y, Z, t, aa, u, v, w, x, ab, ac, k, ad int32
	var ae, af, l, n, o, ag, ah, ai, aj, ak, al, y, am, an, ao int32
	p = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	e = l0
	i = p
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	f = p
e:
	O = m.G1
	r = 0
	if base.B2i32(O == r)|base.B2i32(f == r) != 0 {
		goto f
	}
	c = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	g = e
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	h = g
k:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	d = c
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	w = h
	x = d
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
	k = w
q:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(f == 2) != 0 {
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
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = E
	i = F
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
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
	m.StepsLeft = b - 1
	P = Fn2338(m, e, 17835988)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		l = e
		n = i
		o = 0
		goto a
	}
	c = P
	goto g
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = base.B2i32(S&1 == 0)
	goto i
j:
	if g != 0 {
		w = g
		x = c
		goto o
	}
	h = 2
	goto k
l:
	j = 1
	m.StepsLeft = b - 1
	V = Fn1344(m, c, j, 2)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == j {
		l = h
		n = c
		o = j
		goto a
	}
	d = V
	goto m
n:
	if d != 2 {
		goto u
	}
	v = h
v:
	m.StepsLeft = b
	return v
u:
	s = d + 12
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Y&32 != 0 {
		goto w
	}
	t = s
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	v = aa<<(uint(u)%32) | u
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Z
	goto x
p:
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	k = ac
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, k, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		l = k
		n = x
		o = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1387(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, q, at, au, av, L, N, O, aw, ax, ay int32
	var az, aA, aB, aC, k, aD, aE, aF, d, e, l, aG, P, aH, Q, R int32
	var aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, r, s, t, u, S int32
	var aS, aT, aU, aV, aW, aX, aY, T, aZ, v, U, a0, V, W, w, x int32
	var a1, X, n, Y, a2, a3, Z, a4, a5, a6, a7, a8, a9, ba, g, bb int32
	var bc, bd, aa, be, y, bf, o, bg, ab, bh, bi, bj, bk, bl, h, bm int32
	var bn, bo, bp, bq, z, A, B, C, ac, br, bs, bt, bu, bv, bw, bx int32
	var ad, by, D, ae, bz, af, ag, E, F, bA, ah, p, ai, bB, bC, aj int32
	var bD, bE, bF, bG, bH, bI, bJ, i, bK, bL, bM, ak, al, bN, c, bO int32
	var am, G, bP, bQ, bR, an, bS, H, I, J, bT, bU, bV, bW, bX, bY int32
	var K, bZ, b0, b1 int32
	j = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	L = j
	N = j
	O = j
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	k = j
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	d = L
	e = N
	l = O
i:
	aG = m.G1
	if e != 0 {
		goto j
	}
	P = 1
k:
	if P != 0 {
		goto l
	}
	o = d
m:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	c = o
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	G = e
q:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	an = G
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = at
	N = av
	O = au
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = J
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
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
	k = aC
	goto g
h:
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	d = aE
	e = 0
	l = aF
	goto i
j:
	P = aG
	goto k
l:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(k == Q) != 0 {
		goto u
	}
	y = d
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	o = y
	goto m
u:
	R = 0
	aI = m.G1
	if aI == 2 {
		goto x
	}
	r = l
	s = d
	t = 8199
	u = 8
	S = R
y:
	aS = m.G1
	if aS == 2 {
		goto z
	}
	T = R
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	w = r
	x = S
C:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(T == X) != 0 {
		goto D
	}
	Z = w
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G1
	if be == 1 {
		H = d
		I = e
		J = 0
		goto a
	}
	y = aa
	goto v
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = aN
	s = aO
	t = aP
	u = aQ
	S = aR
	goto y
G:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = n
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	aa = 0
	goto b
z:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto A
B:
	v = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if v != 0 {
		goto H
	}
	V = v
	W = 0
I:
	w = V
	x = W
	goto C
H:
	U = v + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = U
	W = a0
	goto I
D:
	n = 0
	Y = 1
	m.StepsLeft = b - 1
	a2 = Fn2660(m, x, s, t, n, n, n, Y, u)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == Y {
		goto G
	}
	Z = a2
	goto E
F:
	aa = Z
	goto b
w:
	m.StepsLeft = b
	return y
n:
	ab = 0
	bh = m.G1
	if bh == 2 {
		goto J
	}
	z = l
	A = o
	B = 7
	C = 20
	ac = ab
K:
	br = m.G1
	if br == 2 {
		goto L
	}
	ad = ab
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	E = z
	F = ac
O:
	bA = m.G1
	ah = 0
	if base.B2i32(bA == ah)|base.B2i32(ad == ah) != 0 {
		goto P
	}
	aj = E
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bN = m.G1
	if bN == al {
		H = o
		I = e
		J = al
		goto a
	}
	c = ak
	goto o
J:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	z = bm
	A = bn
	B = bo
	C = bp
	ac = bq
	goto K
S:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	ak = 0
	goto c
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ad = bx
	goto M
N:
	D = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if D != 0 {
		goto T
	}
	af = D
	ag = 0
U:
	E = af
	F = ag
	goto O
T:
	ae = D + 12
	bz = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = bz
	goto U
P:
	p = 0
	ai = 1
	m.StepsLeft = b - 1
	bB = Fn2660(m, F, A, B, p, p, p, ai, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ai {
		goto S
	}
	aj = bB
	goto Q
R:
	ak = aj
	goto c
p:
	am = c + 12
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	G = am
	goto q
r:
	m.StepsLeft = b - 1
	bQ = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		H = c
		I = G
		J = 2
		goto a
	}
	an = bQ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = an
	m.StepsLeft = b
	return c
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, G, H, I, J, i, K, L, N, c, d, j, O, P, Q int32
	var R, S, T, U, f, V, w, W, k, X, x, l, n, o, g, Y int32
	var y, z, A, Z, aa, B, e, h, ab, ac, C, ad, p, ae, q, D int32
	var af, E, ag, ah, r, s, t, ai, aj, ak, al, am, an, u, ao, ap int32
	var aq int32
	v = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	d = l1
	j = l2
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	f = v
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	w = base.B2i32(2 <= uint32(c))
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	k = c
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	o = k
	g = d
l:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(f == y) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa != 0 {
		goto o
	}
	B = g
p:
	e = B
	h = g
b:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	p = e
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	q = p
	D = h
t:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	ah = m.G1
	if ah == 0 {
		goto w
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
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = K
	d = L
	j = N
	goto d
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = t
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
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
	f = U
	goto f
g:
	w = v
	goto h
i:
	if w != 0 {
		q = c
		D = d
		goto t
	}
	k = base.B2i32(c == 0)
	goto j
k:
	if k == 0 {
		goto x
	}
y:
	l = 2
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if n == l {
		e = l
		h = n
		goto b
	}
	o = l
	g = n
	goto l
x:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 2 {
		e = x
		h = d
		goto b
	}
	goto y
m:
	z = 1
	A = 0
	m.StepsLeft = b - 1
	Fn2322(m, z, 16844024, A)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == z {
		r = o
		s = g
		t = A
		goto a
	}
	goto n
o:
	B = o
	goto p
q:
	m.StepsLeft = b - 1
	ac = Fn1424(m, j, e)
	a = m.M
	b = m.StepsLeft
	C = 1
	ad = m.G1
	if ad == C {
		r = e
		s = h
		t = C
		goto a
	}
	p = ac
	goto r
s:
	m.StepsLeft = b
	return p
u:
	E = 1
	m.StepsLeft = b - 1
	Fn6149(m, q, 0, E)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == E {
		r = q
		s = D
		t = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1504(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, L, N, O, P, p, Q, R, S, g, u, v, T, U, V int32
	var W, X, Y, Z, e, aa, ab, w, ac, ad, ae, f, c, af, x, ag int32
	var y, q, ah, ai, aj, ak, al, z, am, an, h, r, ao, ap, aq, ar int32
	var as, at, au, av, A, B, aw, ax, C, ay, az, aA, aB, aC, aD, aE int32
	var D, aF, aG, aH, E, aI, s, aJ, d, aK, F, aL, G, aM, i, aN int32
	var H, aO, aP, j, aQ, aR, aS, aT, I, J, aU, k, l, n, aV, aW int32
	var aX, aY, aZ, a0, t, a1, a2, a3 int32
	o = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	g = l0
	u = o
	v = o
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	e = o
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	f = u
	c = v
h:
	af = m.G1
	if f != 0 {
		goto i
	}
	x = 1
j:
	if x != 0 {
		goto k
	}
	d = g
l:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	i = f
n:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 2) != 0 {
		goto o
	}
	j = d
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 3) != 0 {
		goto s
	}
	I = j
t:
	J = I
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = Q
	u = S
	v = R
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = n
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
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
	e = Z
	goto f
g:
	ab = m.G0
	w = ab - 16
	m.G0 = w
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	ae = Fn6142(m, ad)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(base.B2i32(ae != 0) == 0)
	c = w
	goto h
i:
	x = af
	goto j
k:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(e == y) != 0 {
		goto w
	}
	s = g
x:
	aJ = m.G1
	if aJ == 0 {
		J = s
		goto u
	}
	d = s
	goto l
w:
	q = 0
	ah = m.G1
	if ah == 2 {
		goto y
	}
	h = q
	r = q
z:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto A
	}
	A = q
B:
	if base.B2i32(ao == 0)|base.B2i32(A == 0) != 0 {
		goto C
	}
	C = h
D:
	ay = m.G1
	if ay == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		k = g
		l = f
		n = 0
		goto a
	}
	s = E
	goto x
y:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = am
	r = an
	goto z
F:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	E = 0
	goto b
A:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	A = av
	goto B
C:
	B = 0
	m.StepsLeft = b - 1
	aw = Fn6281(m, h, r, B)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto F
	}
	C = aw
	goto D
E:
	E = C
	goto b
m:
	F = 0
	m.StepsLeft = b - 1
	aL = Fn1503(m, F, F, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	aM = m.G1
	if aM == G {
		k = d
		l = f
		n = G
		goto a
	}
	i = aL
	goto n
o:
	H = 0
	m.StepsLeft = b - 1
	aO = Fn1502(m, H, H, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		k = d
		l = i
		n = 2
		goto a
	}
	j = aO
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto r
s:
	m.StepsLeft = b - 1
	aS = Fn1388(m, 2, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		k = j
		l = i
		n = 3
		goto a
	}
	I = aS
	goto t
v:
	m.G0 = c + 16
	m.StepsLeft = b
	return J
}
func Fn1577(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, P, Q, R, S, T, j, U, V, W, d, v, w, X, Y, Z int32
	var aa, ab, ac, ad, k, ae, x, af, ag, g, l, ah, y, z, ai, aj int32
	var ak, al, am, e, an, ao, ap, aq, ar, n, o, p, q, A, as, at int32
	var au, av, aw, ax, ay, B, az, r, C, aA, D, E, s, t, aB, F int32
	var h, G, aC, aD, H, aE, aF, aG, aH, aI, aJ, aK, f, aL, aM, aN int32
	var I, aO, b, aP, aQ, aR, J, aS, aT, K, aU, L, N, O, aV, aW int32
	var aX, aY, aZ, a0, u, a1, a2, a3 int32
	i = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	d = l0
	v = i
	w = i
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	k = i
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	g = v
	l = w
h:
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(k == y) != 0 {
		goto i
	}
	b = g
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
l:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aT = m.G1
	if aT == 0 {
		goto o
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
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = U
	v = W
	w = V
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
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
	k = ad
	goto f
g:
	if !(uint32(d) <= 1073741823) {
		af = *(*int32)(unsafe.Add(a, _consts[7]))
		ag = *(*int32)(unsafe.Add(a, _consts[8]))
		g = ag
		l = af
		goto h
	}
	x = 1
	m.StepsLeft = c
	return d<<(uint(x)%32) | x
i:
	z = 0
	ai = m.G1
	if ai == 2 {
		goto p
	}
	n = g
	o = l
	p = 10
	q = 20
	A = z
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	B = z
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	s = n
	t = A
u:
	aB = m.G1
	F = 0
	if base.B2i32(aB == F)|base.B2i32(B == F) != 0 {
		goto v
	}
	H = s
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		N = g
		O = 0
		goto a
	}
	b = I
	goto j
p:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = an
	o = ao
	p = ap
	q = aq
	A = ar
	goto q
y:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = h
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	I = 0
	goto b
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = ay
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
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	D = C
	E = aA
	goto A
v:
	h = 0
	G = 1
	m.StepsLeft = c - 1
	aC = Fn2660(m, t, o, p, h, h, h, G, q)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == G {
		goto y
	}
	H = aC
	goto w
x:
	I = H
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ&-253953 | 57344
	goto l
m:
	m.StepsLeft = c - 1
	Fn6011(m, b)
	a = m.M
	c = m.StepsLeft
	J = 1
	aS = m.G1
	if aS == J {
		N = b
		O = J
		goto a
	}
	goto n
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K&16384 != 0 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = d
	L = 1
C:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = L
	m.StepsLeft = c
	return b
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-229377 | 32768
	L = d
	goto C
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, S, T, U, V, W, j, X, Y, Z, aa, e, f, g, r, ab int32
	var ac, ad, ae, af, ag, ah, k, ai, E, F, aj, ak, al, am, an, G int32
	var ao, ap, d, H, aq, ar, as, at, au, av, aw, l, ax, n, ay, az int32
	var aA, h, aB, I, aC, aD, i, aE, s, t, aF, J, aG, aH, K, L int32
	var aI, aJ, aK, u, v, w, aL, aM, aN, aO, aP, aQ, N, aR, aS, aT int32
	var O, aU, c, aV, aW, aX, aY, o, aZ, a0, P, a1, Q, a2, R, x int32
	var p, a3, a4, y, a5, a6, a7, z, A, B, C, a8, a9, ba, bb, bc int32
	var bd, q, be, bf, bg int32
	var bh int64
	D = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	e = l0
	f = l1
	g = l2
	r = D
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	k = D
h:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(k == E) != 0 {
		goto i
	}
	c = r
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	o = f
l:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	Q = e
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	x = Q
	p = c
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	y = x
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto s
	}
a:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = X
	f = aa
	g = Y
	r = Z
	goto f
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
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
	k = ah
	goto h
i:
	F = 0
	aj = m.G1
	if aj == 2 {
		goto u
	}
	d = 24
	H = F
v:
	aq = m.G1
	if aq == 2 {
		goto w
	}
	l = F
x:
	ax = m.G1
	if ax != 0 {
		goto y
	}
	n = base.B2i32(d < 0)
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	h = n
B:
	aB = m.G1
	I = 0
	if base.B2i32(aB == I)|base.B2i32(l == I) != 0 {
		goto C
	}
	i = d
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	s = i
	t = h
F:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
H:
	aH = m.G1
	if aH == 0 {
		goto I
	}
	K = s
	L = t
J:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
L:
	aK = m.G1
	if aK == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = m.G1
	if aU == 1 {
		z = e
		A = f
		B = r
		C = 0
		goto b
	}
	c = O
	goto j
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = ao
	H = ap
	goto v
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	O = 0
	goto d
w:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = aw
	goto x
y:
	n = H
	goto z
A:
	if n != 0 {
		s = d
		t = n
		goto F
	}
	az = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+552)))
	h = aA
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn2652(m, h, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = d
		v = h
		w = 0
		goto c
	}
	i = aC
	goto D
E:
	if i == 0 {
		K = i
		L = h
		goto J
	}
	O = i
	goto d
G:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	J = 1
	aG = m.G1
	if aG == J {
		u = s
		v = t
		w = J
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		u = K
		v = L
		w = 2
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	bh = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = aY
	goto l
m:
	m.StepsLeft = b - 1
	a0 = Fn5613(m, o, e, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	a1 = m.G1
	if a1 == P {
		z = e
		A = o
		B = c
		C = P
		goto b
	}
	Q = a0
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = base.B2i32(R == 0)
	p = R
	goto p
q:
	if x != 0 {
		goto a
	}
	if p&3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	y = a4
	goto r
s:
	m.StepsLeft = b - 1
	Fn2721(m, y, p)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		z = y
		A = o
		B = p
		C = 2
		goto b
	}
	goto a
t:
	m.StepsLeft = b
	return 0
}
func Fn1680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, D, E, F, G, c, H, I, J, K, L, d, k, r, s int32
	var t, N, O, P, Q, R, S, T, l, U, V, u, W, X, i, e int32
	var n, Y, v, o, Z, w, aa, ab, f, ac, j, ad, x, p, ae, q int32
	var af, ag, y, ah, z, A, B, ai, aj, ak, al, am, an, g, ao, ap int32
	var aq int32
	h = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
	k = l1
	r = h
	s = h
	t = h
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	l = h
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	i = r
	e = s
	n = t
g:
	Y = m.G1
	if i != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
	j = i
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	p = d
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	y = j
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = H
	k = L
	r = I
	s = J
	t = K
	goto c
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
	m.StepsLeft = b
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto e
f:
	V = m.G0
	u = V - 16
	m.G0 = u
	W = *(*int32)(unsafe.Add(a, _consts[22]))
	X = *(*int32)(unsafe.Add(a, _consts[23]))
	i = X
	e = u
	n = W
	goto g
h:
	v = Y
	goto i
j:
	o = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(l == w) != 0 {
		goto r
	}
	f = o
s:
	ac = m.G1
	if ac == 0 {
		goto t
	}
u:
	j = f
	goto k
r:
	m.StepsLeft = b - 1
	aa = Fn5582(m, 16867213, 9)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		z = d
		A = o
		B = 0
		goto a
	}
	f = aa
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[23])) = f
	if f == 0 {
		o = f
		goto q
	}
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if d != 0 {
		goto v
	}
	x = n
w:
	p = x
	goto m
v:
	x = d
	goto w
n:
	q = 1
	m.StepsLeft = b - 1
	af = Fn6295(m, p, j, q, e)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == q {
		z = p
		A = j
		B = q
		goto a
	}
	y = af
	goto o
p:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, c, p, q, F int32
	var t, ag, ah, ai, aj, ak, al, am, e, an, ao, d, ap, G, u, aq int32
	var ar, as, at, au, v, av, aw, ax, h, H, I, ay, az, aA, aB, aC int32
	var aD, aE, J, aF, aG, aH, w, x, aI, K, aJ, aK, L, aL, aM, aN int32
	var aO, aP, aQ, aR, y, aS, aT, aU, N, aV, f, aW, O, aX, aY, aZ int32
	var a0, r, a1, z, a2, a3, a4, a5, a6, A, a7, a8, a9, i, P, Q int32
	var ba, bb, bc, bd, be, bf, bg, R, bh, bi, bj, B, C, bk, S, bl int32
	var bm, T, bn, bo, bp, bq, br, bs, bt, D, bu, bv, bw, U, bx, E int32
	var by, V, bz, j, k, l, n, bA, bB, bC, bD, bE, bF, o, bG, bH int32
	var bI int32
	s = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	p = l1
	q = l2
	F = s
	t = s
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	e = s
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	d = F
j:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(e == G) != 0 {
		goto k
	}
	f = t
l:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto o
	}
	r = d
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 3) != 0 {
		goto q
	}
	E = c
r:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto s
	}
b:
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ab
	p = af
	q = ac
	F = ad
	t = ae
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = n
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
	m.StepsLeft = b
	return
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	e = am
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, _consts[24]))
	d = ao
	goto j
k:
	u = 0
	aq = m.G1
	if aq == 2 {
		goto t
	}
	h = c
	H = u
	I = u
u:
	ay = m.G1
	if ay == 2 {
		goto v
	}
	J = u
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	w = H
	x = I
y:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(J == K) != 0 {
		goto z
	}
	L = h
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
		j = c
		k = d
		l = t
		n = 0
		goto a
	}
	f = N
	goto l
t:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h = av
	H = ax
	I = aw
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
	y = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	N = 0
	goto c
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = aE
	goto w
x:
	m.StepsLeft = b - 1
	aG = Fn7293(m, h)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[25]))
	w = aG
	x = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn5581(m, h, w, x)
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
	goto c
m:
	m.StepsLeft = b - 1
	Fn6218(m, d, f, p, q, 2)
	a = m.M
	b = m.StepsLeft
	O = 1
	aX = m.G1
	if aX == O {
		j = c
		k = d
		l = f
		n = O
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	aZ = Fn1717(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = d
		l = f
		n = 2
		goto a
	}
	r = aZ
	goto p
q:
	z = 0
	a2 = m.G1
	if a2 == 2 {
		goto D
	}
	i = c
	P = z
	Q = z
E:
	ba = m.G1
	if ba == 2 {
		goto F
	}
	R = z
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	B = P
	C = Q
I:
	bk = m.G1
	S = 0
	if base.B2i32(bk == S)|base.B2i32(R == S) != 0 {
		goto J
	}
	T = i
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		j = c
		k = r
		l = f
		n = 3
		goto a
	}
	E = U
	goto r
D:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	i = a7
	P = a9
	Q = a8
	goto E
M:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	U = 0
	goto d
F:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	R = bg
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn7293(m, i)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, _consts[25]))
	B = bi
	C = bj
	goto I
J:
	m.StepsLeft = b - 1
	bl = Fn5581(m, i, B, C)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto M
	}
	T = bl
	goto K
L:
	U = T
	goto d
s:
	V = 1
	m.StepsLeft = b - 1
	Fn6218(m, r, E, p, q, V)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == V {
		j = E
		k = r
		l = f
		n = 4
		goto a
	}
	goto b
	goto b
}
func Fn1734(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aG, aH, aI, aJ, aK, w, aL, aM, aN, aO, d, e, W, X, aP int32
	var aQ, aR, aS, aT, aU, aV, H, aW, aX, Y, x, n, aY, Z, aa, ab int32
	var I, y, aZ, ac, J, a0, a1, a2, a3, a4, K, a5, a6, a7, z, A int32
	var o, a8, a9, ba, bb, bc, bd, be, f, bf, ad, L, bg, bh, B, bi int32
	var bj, ae, bk, c, bl, bm, p, bn, af, bo, bp, bq, ag, l, br, bs int32
	var N, bt, ah, ai, C, bu, bv, bw, D, bx, q, O, by, bz, bA, r int32
	var bB, bC, P, bD, bE, bF, Q, bG, aj, ak, al, bH, bI, bJ, am, E int32
	var bK, g, h, i, j, bL, bM, bN, bO, bP, bQ, R, bR, bS, bT, an int32
	var bU, S, bV, k, ao, bW, ap, s, aq, t, ar, as, at, au, T, av int32
	var bX, bY, aw, u, ax, v, ay, az, U, aA, V, bZ, aB, b0, b1, aC int32
	var aD, aE, aF, b2, b3, b4, b5, b6, b7, F, b8, b9, ca int32
	G = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	d = l0
	e = l1
	W = G
	X = G
k:
	aP = m.G1
	if aP == 2 {
		goto l
	}
	H = G
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	x = W
	n = X
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	y = x
q:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(H == ac) != 0 {
		goto r
	}
	S = e
s:
	bV = m.G1
	if bV == 0 {
		T = S
		av = y
		goto t
	}
	k = S
	ao = y
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	au = k
w:
	T = au
	av = ao
t:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	aA = d
	V = av
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(H == 1) != 0 {
		goto z
	}
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aL
	e = aO
	W = aM
	X = aN
	goto k
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aF
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	m.StepsLeft = b
	return
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	H = aV
	goto m
n:
	aX = m.G0
	Y = aX - 16
	m.G0 = Y
	x = base.B2i32(e == 0)
	n = Y
	goto o
p:
	if x != 0 {
		I = x
		goto f
	}
	Z = e & 3
	if Z != 0 {
		I = Z
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = base.B2i32(aa&31 != 4)
	if aa&31 != 4 {
		k = e
		ao = ab
		goto u
	}
	I = ab
f:
	y = I
	goto q
r:
	J = 0
	a0 = m.G1
	if a0 == 2 {
		goto C
	}
	z = e
	A = J
	o = J
D:
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	f = J
F:
	bf = m.G1
	ad = 0
	if base.B2i32(bf == ad)|base.B2i32(f == ad) != 0 {
		goto G
	}
	B = z
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	c = B
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	p = A
L:
	bn = m.G1
	if p != 0 {
		goto M
	}
	af = 1
N:
	if af != 0 {
		goto O
	}
	l = p
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
	N = o
R:
	bt = m.G1
	if bt|N == 0 {
		goto S
	}
	C = N
T:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	D = l
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	q = D
	O = C
X:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	r = O
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	P = q
ab:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	Q = P
ad:
	bG = m.G1
	if Q != 0 {
		goto ae
	}
	aj = 1
af:
	if aj == 0 {
		E = c
		goto d
	}
	ak = Q
	al = r
ag:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	am = c
ai:
	E = am
d:
	bK = m.G1
	if bK == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G1
	if bU == 1 {
		aC = d
		aD = e
		aE = y
		aF = 0
		goto e
	}
	S = an
	goto s
C:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = a5
	A = a7
	o = a6
	goto D
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = j
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	an = 0
	goto g
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = be
	goto F
G:
	L = 0
	m.StepsLeft = b - 1
	bg = Fn6250(m, z, 2801, L, L)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		g = z
		h = A
		i = o
		j = L
		goto a
	}
	B = bg
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn5275(m, B)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bk = m.G1
	if bk == ae {
		g = B
		h = A
		i = o
		j = ae
		goto a
	}
	c = bj
	goto J
K:
	m.StepsLeft = b - 1
	bm = Fn1995(m)
	a = m.M
	b = m.StepsLeft
	p = bm
	goto L
M:
	af = bn
	goto N
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
	ag = p
al:
	l = ag
	goto P
ak:
	m.StepsLeft = b - 1
	bp = Fn1991(m)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = c
		h = p
		i = o
		j = 2
		goto a
	}
	ag = bp
	goto al
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l+12)))
	N = base.B2i32(bs != 1)
	goto R
S:
	m.StepsLeft = b - 1
	ah = Fn1941(m, l)
	a = m.M
	b = m.StepsLeft
	ai = base.B2i32(ah == 0)
	if ah == 0 {
		q = l
		O = ai
		goto X
	}
	C = ai
	goto T
U:
	m.StepsLeft = b - 1
	bv = Fn5233(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = c
		h = l
		i = C
		j = 3
		goto a
	}
	D = bv
	goto V
W:
	if D == 0 {
		ak = D
		al = C
		goto ag
	}
	E = c
	goto d
Y:
	m.StepsLeft = b - 1
	bz = Fn1946(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = q
		i = O
		j = 4
		goto a
	}
	r = bz
	goto Z
aa:
	bC = base.B2i32(q == r)
	if q == r {
		E = c
		goto d
	}
	P = bC
	goto ab
ac:
	m.StepsLeft = b - 1
	bE = Fn5233(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = c
		h = P
		i = r
		j = 5
		goto a
	}
	Q = bE
	goto ad
ae:
	aj = bG
	goto af
ah:
	m.StepsLeft = b - 1
	bI = Fn5343(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = c
		h = ak
		i = al
		j = 6
		goto a
	}
	am = bI
	goto ai
aj:
	an = E
	goto g
v:
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	s = k + 4
b:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq != 0 {
		goto am
	}
an:
	at = 0
ao:
	au = at
	goto w
h:
	switch k {
	case 0:
		s = 18598476
		goto b
	default:
	case 2:
		goto ap
	case 6:
		goto aq
	}
	if k&1 != 0 {
		goto ar
	}
	ap = 18599684
as:
	s = ap
	goto b
aq:
	s = 18598472
	goto b
ap:
	s = 18598468
	goto b
ar:
	ap = 18598396
	goto as
am:
	t = aq
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(t&3 == 0)&base.B2i32(ar&8223 == 8194) != 0 {
		goto au
	}
	if ar&31 != 28 {
		at = t
		goto ao
	}
au:
	as = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if as != 0 {
		t = as
		goto at
	}
	goto an
x:
	bY = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	u = d + 4
c:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax != 0 {
		goto av
	}
aw:
	U = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	aA = U
	V = bY
	goto y
i:
	switch d {
	case 0:
		u = 18598476
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if d&1 != 0 {
		goto aA
	}
	aw = 18599684
aB:
	u = aw
	goto c
az:
	u = 18598472
	goto c
ay:
	u = 18598468
	goto c
aA:
	aw = 18598396
	goto aB
av:
	v = ax
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(v&3 == 0)&base.B2i32(ay&8223 == 8194) != 0 {
		goto aD
	}
	if ay&31 != 28 {
		U = v
		goto ax
	}
aD:
	az = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if az != 0 {
		v = az
		goto aC
	}
	goto aw
z:
	m.StepsLeft = b - 1
	Fn2311(m, V, 16870355, n)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b0 = m.G1
	if b0 == aB {
		aC = aA
		aD = T
		aE = V
		aF = aB
		goto e
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1825(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, Q, R, S, T, U, l, V, W, X, x, y, z, Y, Z, aa int32
	var ab, ac, ad, ae, A, af, B, C, ag, ah, f, n, o, ai, aj, ak int32
	var d, g, al, D, p, am, an, ao, ap, aq, q, ar, as, at, r, s int32
	var h, au, av, aw, ax, ay, az, aA, t, aB, aC, E, aD, aE, i, aF int32
	var F, G, aG, aH, j, aI, aJ, H, aK, I, aL, J, K, aM, aN, aO int32
	var aP, aQ, aR, u, aS, aT, aU, L, aV, v, aW, N, aX, b, k, aY int32
	var aZ, a0, O, P, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, ba int32
	e = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	x = e
	y = e
	z = e
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	A = e
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	f = x
	n = y
	o = z
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	d = f
	g = n
j:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(A == D) != 0 {
		goto k
	}
	v = g
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	O = d
n:
	P = O
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	x = V
	y = X
	z = W
	goto d
q:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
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
	A = ae
	goto f
g:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = B + 24
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	f = ah
	n = B
	o = C
	goto h
i:
	if f != 0 {
		P = f
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	d = aj
	g = ak
	goto j
k:
	p = 0
	am = m.G1
	if am == 2 {
		goto r
	}
	r = g
	s = p
	h = 17836944
s:
	au = m.G1
	if au == 2 {
		goto t
	}
	t = p
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
	E = p
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	i = r
y:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(t == F) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = i
C:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
	I = j
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		goto q
	}
	v = L
	goto l
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = ar
	s = as
	h = at
	goto s
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	L = 0
	goto a
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	t = aA
	goto u
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	E = base.B2i32(aC&2 == 0)
	goto w
x:
	if E != 0 {
		j = r
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aE
	goto y
z:
	G = 0
	m.StepsLeft = c - 1
	Fn2311(m, i, 16876992, G)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		J = i
		K = G
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = c - 1
	aJ = Fn2668(m, j, 0, s, h, 20)
	a = m.M
	c = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		J = j
		K = H
		goto b
	}
	I = aJ
	goto E
F:
	L = I
	goto a
m:
	N = 24
	aX = *(*int32)(unsafe.Add(a, uint32(d+N)))
	b = *(*int32)(unsafe.Add(a, uint32(aX+N)))
	*(*int32)(unsafe.Add(a, uint32(d+132))) = b
	*(*int32)(unsafe.Add(a, uint32(v+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b + 114908
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b + 49372
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = k
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	O = a0
	goto n
p:
	m.StepsLeft = c
	return P
}
func Fn1840(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, Q, R, S, T, U, l, V, W, X, x, y, z, Y, Z, aa int32
	var ab, ac, ad, ae, A, af, B, C, ag, ah, e, n, o, ai, aj, ak int32
	var d, f, al, D, p, am, an, ao, ap, aq, q, ar, as, at, r, s int32
	var g, au, av, aw, ax, ay, az, aA, t, aB, aC, E, aD, aE, h, aF int32
	var F, G, aG, aH, i, aI, aJ, H, aK, I, aL, J, K, aM, aN, aO int32
	var aP, aQ, aR, u, aS, aT, aU, L, aV, v, aW, N, aX, b, j, aY int32
	var aZ, a0, O, P, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, ba int32
	k = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	x = l0
	y = k
	z = k
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	A = k
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	e = x
	n = y
	o = z
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	d = e
	f = n
j:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(A == D) != 0 {
		goto k
	}
	v = f
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	O = d
n:
	P = O
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = V
	y = W
	z = X
	goto d
q:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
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
	A = ae
	goto f
g:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = B + 24
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	e = ah
	n = B
	o = C
	goto h
i:
	if e != 0 {
		P = e
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	d = aj
	f = ak
	goto j
k:
	p = 0
	am = m.G1
	if am == 2 {
		goto r
	}
	r = f
	s = p
	g = 17836944
s:
	au = m.G1
	if au == 2 {
		goto t
	}
	t = p
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
	E = p
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	h = r
y:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(t == F) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	i = h
C:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
	I = i
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		goto q
	}
	v = L
	goto l
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = ar
	s = as
	g = at
	goto s
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	L = 0
	goto a
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	t = aA
	goto u
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g+32))))
	E = base.B2i32(aC&2 == 0)
	goto w
x:
	if E != 0 {
		i = r
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aE
	goto y
z:
	G = 0
	m.StepsLeft = c - 1
	Fn2311(m, h, 16876992, G)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		J = h
		K = G
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = c - 1
	aJ = Fn2668(m, i, 0, s, g, 20)
	a = m.M
	c = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		J = i
		K = H
		goto b
	}
	I = aJ
	goto E
F:
	L = I
	goto a
m:
	N = 24
	aX = *(*int32)(unsafe.Add(a, uint32(d+N)))
	b = *(*int32)(unsafe.Add(a, uint32(aX+N)))
	*(*int32)(unsafe.Add(a, uint32(d+132))) = b
	*(*int32)(unsafe.Add(a, uint32(v+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b + 114908
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b + 49372
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = j
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	O = a0
	goto n
p:
	m.StepsLeft = c
	return P
}
func Fn1844(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, E, F, G, H, I, r, J, K, L, c, g, d, N, O, P int32
	var Q, R, S, T, e, U, v, V, W, X, w, Y, f, Z, h, aa int32
	var x, y, i, j, k, ab, z, ac, ad, ae, A, s, af, B, C, D int32
	var ag, ah, t, ai, aj, ak, l, n, o, p, al, am, an, ao, ap, aq int32
	var u, ar, as, at int32
	q = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	c = l0
	g = q
	d = q
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	e = q
e:
	U = m.G1
	v = 0
	if base.B2i32(U == v)|base.B2i32(e == v) != 0 {
		goto f
	}
g:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(e == 1) != 0 {
		goto h
	}
	f = g
i:
	Z = m.G1
	if Z != 0 {
		goto j
	}
	h = base.B2i32(f == 0)
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	i = h
	j = f
	k = d
m:
	ab = m.G1
	z = 0
	if k&base.B2i32(ab == z) == z {
		goto n
	}
	s = i
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	B = s
	C = j
	D = k
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	t = B
s:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = J
	g = L
	d = K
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
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto e
f:
	m.StepsLeft = b - 1
	Fn1858(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		l = c
		n = g
		o = d
		p = 0
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	X = Fn2338(m, c, 17836944)
	a = m.M
	b = m.StepsLeft
	w = 1
	Y = m.G1
	if Y == w {
		l = c
		n = g
		o = d
		p = w
		goto a
	}
	f = X
	goto i
j:
	h = c
	goto k
l:
	if h != 0 {
		B = h
		C = f
		D = d
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+88)))
	y = 2
	i = y
	j = x
	k = base.B2i32(x == y)
	goto m
n:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	A = i
x:
	s = A
	goto o
w:
	m.StepsLeft = b - 1
	ad = Fn4043(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		l = i
		n = j
		o = k
		p = 2
		goto a
	}
	A = ad
	goto x
p:
	m.StepsLeft = b
	return s
r:
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	t = ah
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, t, 16816278, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		l = t
		n = C
		o = D
		p = 3
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1861(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, w, x, y, z, A, g, B, C, D, b, o, p, E, F, G int32
	var H, I, J, K, q, L, r, h, e, s, N, O, P, Q, R, i int32
	var f, S, t, T, U, j, V, u, k, W, X, Y, Z, l, aa, ab int32
	var v, ac, ad, ae, af, ag, ah, n, ai, aj, ak int32
	d = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	b = l0
	o = d
	p = d
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	q = d
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	h = o
	e = p
	s = d
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	i = h
	f = e
i:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(q == t) != 0 {
		goto j
	}
	j = f
k:
	V = m.G1
	if V != 0 {
		goto l
	}
	u = i + j + 114956
m:
	k = u
a:
	W = m.G1
	if W == 0 {
		goto n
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
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = B
	o = D
	p = C
	goto c
o:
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
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = K
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(b+76)))
	h = r
	e = 114956
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		k = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+72)))
	P = *(*int32)(unsafe.Add(a, uint32(O+132)))
	if P == b {
		k = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(b+88)))
	i = Q<<3 + 16
	f = R
	goto i
j:
	m.StepsLeft = c - 1
	T = Fn2684(m, f)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto o
	}
	j = T
	goto k
l:
	u = j
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if X != 0 {
		goto p
	}
	l = 49336
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aa != 0 {
		goto r
	}
	v = l
s:
	m.StepsLeft = c
	return v + k
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+24)))
	l = (Y+Z)<<2 + 49336
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b+40)))
	v = l + ab<<2
	goto s
}
func Fn1887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ai, aj, ak, al, am, an, ao, c, ap, aq, ar, as, at, au, av int32
	var h, aw, y, ax, z, O, P, Q, ay, az, R, i, aA, aB, aC, aD int32
	var aE, j, aF, aG, aH, aI, aJ, d, S, T, A, B, aK, aL, aM, aN int32
	var aO, aP, aQ, l, aR, U, n, o, aS, V, aT, W, aU, aV, e, aW int32
	var p, C, q, r, aX, X, Y, s, t, aY, Z, aZ, a0, aa, a1, ab int32
	var D, a2, a3, ac, a4, ad, ae, E, F, a5, a6, a7, a8, af, f, a9 int32
	var G, H, I, J, K, ba, bb, bc, bd, be, bf, k, bg, bh, bi, bj int32
	var bk, bl, ag, bm, L, bn, bo, u, bp, bq, br, N, bs, g, bt, bu int32
	var bv, v, w, bw, bx, by, bz, bA, ah, bB, bC, bD, bE, bF int32
	x = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	c = l0
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	h = x
j:
	aw = m.G1
	if aw != 0 {
		goto k
	}
	y = base.B2i32(c == 0)
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	P = y
	Q = x
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
p:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(h == R) != 0 {
		goto q
	}
d:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	L = c
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	u = L
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	N = u
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	g = N
b:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
z:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	c = ao
	goto h
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ah
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ah
	m.StepsLeft = b
	return 0
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto j
k:
	y = x
	goto l
m:
	if y != 0 {
		g = c
		goto b
	}
	if c&3 != 0 {
		g = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	O = z & 31
	if O == 27 {
		g = c
		goto b
	}
	if z&2048 != 0 {
		g = c
		goto b
	}
	P = z
	Q = base.B2i32(O != 5)
	goto n
o:
	if Q != 0 {
		goto d
	}
	if P&49152 == 0 {
		goto d
	}
	goto p
q:
	i = 0
	aA = m.G1
	if aA == 2 {
		goto B
	}
	d = c
	S = i
	T = i
	A = i
	B = i
C:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	l = i
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	n = S
	o = T
G:
	aS = m.G1
	if o != 0 {
		goto H
	}
	V = 1
I:
	if V == 0 {
		f = n
		goto a
	}
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(l == W) != 0 {
		goto J
	}
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
	p = n
	C = o
	q = A
	r = B
M:
	aX = m.G1
	if aX == 0 {
		goto N
	}
	s = p
	t = C
O:
	aY = m.G1
	if t != 0 {
		goto P
	}
	Z = 1
Q:
	if Z != 0 {
		goto R
	}
	D = s
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	ad = D
	ae = t
U:
	E = ad
	F = ae
V:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 2) != 0 {
		goto W
	}
X:
	a7 = m.G1
	if a7 == 0 {
		goto Y
	}
	af = E
Z:
	f = af
a:
	a9 = m.G1
	if a9 == 0 {
		goto aa
	}
f:
	bj = m.G1
	if bj == 1 {
		v = c
		w = 0
		goto c
	}
	goto d
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = aF
	S = aJ
	T = aG
	A = aI
	B = aH
	goto C
e:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = K
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	goto f
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	l = aQ
	goto E
F:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	n = U
	o = base.B2i32(U&1074321408 == 0)
	goto G
H:
	V = aS
	goto I
J:
	m.StepsLeft = b - 1
	Fn5221(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		G = n
		H = o
		I = A
		J = B
		K = 0
		goto e
	}
	goto K
L:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		f = e
		goto a
	}
	if e&1073745920 == 0 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	if d&3 != 0 {
		f = e
		goto a
	}
	if e&31 == 27 {
		f = e
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = e
	C = 1
	q = base.B2i32(uint32(e&532676608) < 12582912)
	r = aW
	goto M
N:
	if q != 0 {
		E = p
		F = C
		goto V
	}
	X = 127
	Y = int32(uint32(p)>>22) & X
	s = Y
	t = base.B2i32(Y != X)
	goto O
P:
	Z = aY
	goto Q
R:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto ab
	}
	ab = s
ac:
	D = ab
	goto S
ab:
	m.StepsLeft = b - 1
	a0 = Fn1944(m, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a1 = m.G1
	if a1 == aa {
		G = s
		H = t
		I = q
		J = r
		K = aa
		goto e
	}
	ab = a0
	goto ac
T:
	m.StepsLeft = b - 1
	a3 = Fn1951(m, D)
	a = m.M
	b = m.StepsLeft
	ac = a3 + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ac
	ae = a4
	goto U
W:
	m.StepsLeft = b - 1
	Fn5213(m, d, r, 0, F)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		G = E
		H = F
		I = q
		J = r
		K = 2
		goto e
	}
	goto X
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	af = a8
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = f & -3145729
	goto f
r:
	m.StepsLeft = b - 1
	bl = Fn2338(m, c, 17837120)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bm = m.G1
	if bm == ag {
		v = c
		w = ag
		goto c
	}
	L = bl
	goto s
t:
	bo = *(*int32)(unsafe.Add(a, uint32(L+4)))
	u = bo
	goto u
v:
	m.StepsLeft = b - 1
	bq = Fn1902(m, u, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		v = u
		w = 2
		goto c
	}
	N = bq
	goto w
x:
	m.StepsLeft = b
	return N
y:
	m.StepsLeft = b - 1
	Fn2415(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = g
		w = 3
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1933(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, t, O, P, c, u, Q, R, S, T, U int32
	var V, W, f, X, Y, g, Z, aa, ab, v, h, w, ac, ad, x, d int32
	var i, ae, y, z, af, ag, j, ah, ai, k, aj, ak, al, am, an, ao int32
	var l, ap, aq, ar, e, n, o, as, at, au, av, aw, ax, ay, p, az int32
	var A, aA, aB, q, aC, B, aD, aE, C, D, aF, aG, aH, aI, aJ, aK int32
	var r, aL, aM, aN, E, aO, aP, aQ, F, G, aR, aS, aT, aU, aV, aW int32
	var H, aX, aY, aZ int32
	_ = aa
	s = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	c = l0
	u = s
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	f = s
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	g = u
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	d = c
	i = g
k:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(f == y) != 0 {
		goto l
	}
	j = d
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	k = j
o:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
a:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = O
	u = P
	goto e
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = G
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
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
	f = W
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = base.B2i32(Y == 0)
	goto i
j:
	if g != 0 {
		goto a
	}
	aa = 18569864
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	v = ab - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = v
	if v == 0 {
		goto t
	}
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	w = h + 12
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ac&32 != 0 {
		goto v
	}
	x = w
w:
	d = x
	i = h
	goto k
t:
	*(*int64)(unsafe.Add(a, _consts[36])) = 8589934594
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	goto u
v:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad
	goto w
l:
	z = 0
	m.StepsLeft = b - 1
	af = Fn5659(m, 1280, d, -1, z, 4)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		F = d
		G = z
		goto b
	}
	j = af
	goto m
n:
	if 0 <= j {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	k = ai
	goto o
p:
	ak = m.G1
	if ak == 2 {
		goto x
	}
	e = 16908909
	n = k
	o = i
y:
	as = m.G1
	if as == 2 {
		goto z
	}
	p = 0
A:
	az = m.G1
	A = 0
	if base.B2i32(az == A)|base.B2i32(p == A) != 0 {
		goto B
	}
	q = e
C:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	aE = m.G1
	if aE == 0 {
		goto F
	}
G:
	E = 1
	aO = m.G1
	if aO == E {
		F = k
		G = E
		goto b
	}
	goto q
x:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = ap
	n = aq
	o = ar
	goto y
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	goto G
z:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto A
B:
	m.StepsLeft = b - 1
	aA = Fn2411(m, e, n, o)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		C = e
		D = 0
		goto c
	}
	q = aA
	goto C
D:
	m.StepsLeft = b - 1
	Fn2434(m, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	aD = m.G1
	if aD == B {
		C = q
		D = B
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return 2
}
func Fn1951(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, e, f, b int32
	a = 0
	if l0 < a {
		b = a
	} else {
		c = l0 & 16777215
		e = *(*int32)(unsafe.Add(d, _consts[38]))
		if e <= c {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(d, uint32(c*12)+uint32(_consts[39])))
			b = f
		}
	}
	return b
}
func Fn1990(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, D, E, F, G, H, e, I, J, K, L, p, q, r, s, N int32
	var O, P, Q, R, S, T, t, U, V, i, f, u, j, k, d, l int32
	var v, W, g, X, w, Y, Z, n, aa, x, y, z, A, B, o, ab int32
	var ac, ad, C, ae, af, ag, ah, ai, aj, h, ak, al, am int32
	c = 0
	D = m.G1
	if D == 2 {
		goto a
	}
	p = c
	q = c
	r = c
	s = c
b:
	N = m.G1
	if N == 2 {
		goto c
	}
	t = c
d:
	U = m.G1
	if U == 0 {
		goto e
	}
	j = p
	k = q
	d = r
	l = s
	v = c
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	g = j
h:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(t == w) != 0 {
		goto i
	}
	n = g
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	B = n
l:
	o = B
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	p = I
	q = L
	r = J
	s = K
	goto b
o:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = b
	return 0
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	t = T
	goto d
e:
	V = m.G0
	i = V - 16
	m.G0 = i
	f = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	u = *(*int32)(unsafe.Add(a, _consts[40]))
	j = f
	k = u
	d = i
	l = f
	v = base.B2i32(u == f)
	goto f
g:
	if v != 0 {
		o = j
		goto m
	}
	g = d + 12
	goto h
i:
	m.StepsLeft = b - 1
	Y = Fn5182(m, k, 16828772, g)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto o
	}
	n = Y
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = 0
	if y < x {
		goto p
	}
	z = y
q:
	if n != 0 {
		goto r
	}
	A = 0
s:
	B = A
	goto l
p:
	z = x
	goto q
r:
	A = z & 16777215
	goto s
n:
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	if o < ac {
		goto t
	}
	C = l
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return C
t:
	ad = *(*int32)(unsafe.Add(a, uint32(o*12)+uint32(_consts[39])))
	C = ad
	goto u
}
func Fn2012(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, F, G, H, I, J, q, K, L, r, s, N, O, P, Q, R int32
	var S, T, t, U, V, u, i, v, w, W, X, j, k, f, e, Y int32
	var Z, c, x, g, y, aa, ab, z, h, l, A, B, ac, d, C, n int32
	var ad, D, ae, af, o, ag, ah, ai, aj, ak, al, am, E, an, ao, ap int32
	p = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	r = l0
	s = p
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	t = p
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	f = r
	e = s
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	n = f
k:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(t == D) != 0 {
		goto l
	}
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	o = n
b:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = K
	s = L
	goto e
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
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
	t = T
	goto g
h:
	V = m.G0
	u = V - 16
	m.G0 = u
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	if i != 0 {
		k = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	if v < 0 {
		k = i
		goto c
	}
	w = v & 16777215
	W = *(*int32)(unsafe.Add(a, _consts[38]))
	if w < W {
		goto q
	}
	j = 0
r:
	*(*int32)(unsafe.Add(a, _consts[41])) = j
	k = j
c:
	f = k
	e = u
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(w*12)+uint32(_consts[39])))
	j = X
	goto r
j:
	if f == 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+68)))
	c = Z & 16777215
	x = base.B2i32(255 < uint32(c))
	if x == 0 {
		goto t
	}
	C = x
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	n = C
	goto k
s:
	o = 2
	goto b
t:
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&8192 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(g+8)))
	z = aa
	h = ab
w:
	l = 2
	if h == 0 {
		d = l
		goto a
	}
	if c < 0 {
		goto x
	}
	if h <= c {
		d = l
		goto a
	}
	B = c
y:
	ac = *(*int32)(unsafe.Add(a, uint32(z+B<<2)))
	d = ac
a:
	if d != 2 {
		o = d
		goto b
	}
	C = d
	goto u
v:
	z = g + 8
	h = int32(uint32(y)>>15) & 127
	goto w
x:
	A = h + c
	if 0 <= A {
		B = A
		goto y
	}
	d = l
	goto a
l:
	m.StepsLeft = b - 1
	Fn2330(m, 16790660, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto p
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
}
func Fn2060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, as, at, au, av, aw, i, ax, ay, az, aA, j, k, V, W, aB int32
	var aC, aD, aE, aF, aG, aH, l, aI, aJ, A, aK, aL, aM, h, n, aN int32
	var aO, aP, X, aQ, aR, Y, o, aS, Z, aT, aU, p, aV, q, aW, aa int32
	var aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, r, B, C, D int32
	var E, ab, a8, a9, ba, bb, bc, bd, be, ac, bf, bg, F, bh, ad, bi int32
	var bj, ae, bk, bl, bm, bn, bo, bp, bq, e, br, bs, bt, af, ag, bu int32
	var G, bv, s, ah, bw, t, bx, by, bz, bA, bB, f, bC, bD, bE, bF int32
	var bG, bH, H, u, I, v, J, ai, bI, bJ, bK, bL, bM, bN, bO, K int32
	var bP, bQ, c, L, w, N, x, bR, aj, O, bS, ak, al, bT, bU, P int32
	var bV, bW, Q, R, bX, bY, am, bZ, b0, an, ao, ap, aq, b1, b2, b3 int32
	var b4, b5, b6, g, b7, b8, b9, ca, ar, cb, S, T, U, cc, cd, ce int32
	var cf, cg, ch, y, ci, cj, ck int32
	_ = bY
	z = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	j = l0
	k = l1
	V = z
	W = z
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	l = z
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	h = V
	n = W
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	o = k
l:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(l == Z) != 0 {
		goto m
	}
	p = o
n:
	aV = m.G1
	if aV != 0 {
		goto o
	}
	q = n + 12
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	G = p
r:
	bv = m.G1
	if bv == 0 {
		ar = G
		goto s
	}
	s = G
	ah = q
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	ar = s
s:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = ax
	k = aA
	V = ay
	W = az
	goto f
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = U
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	l = aH
	goto h
i:
	aJ = m.G0
	A = aJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aM = Fn6142(m, aL)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(aM != 0)
	n = A
	goto j
k:
	if h != 0 {
		s = k
		ah = h
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	X = Fn6153(m, aP)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto x
	}
	Y = 0
y:
	o = Y
	goto l
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(X+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	Y = aR
	goto y
m:
	m.StepsLeft = b - 1
	aT = Fn5587(m, o)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		S = o
		T = h
		U = 0
		goto a
	}
	p = aT
	goto n
o:
	q = h
	goto p
q:
	aa = 0
	aX = m.G1
	if aX == 2 {
		goto z
	}
	r = j
	B = p
	C = 1
	D = q
	E = 1375
	ab = aa
A:
	a8 = m.G1
	if a8 == 2 {
		goto B
	}
	ac = aa
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	F = ab
E:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto F
	}
	ae = r
G:
	bk = m.G1
	if bk == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bu = m.G1
	if bu == ag {
		S = p
		T = q
		U = ag
		goto a
	}
	G = af
	goto r
z:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = a2
	B = a3
	C = a4
	D = a5
	E = a6
	ab = a7
	goto A
I:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	af = 0
	goto b
B:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ac = be
	goto C
D:
	m.StepsLeft = b - 1
	bg = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	F = bg
	goto E
F:
	m.StepsLeft = b - 1
	bi = Fn2166(m, r, B, C, D, E, F)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto I
	}
	ae = bi
	goto G
H:
	af = ae
	goto b
u:
	t = 0
	bx = m.G1
	if bx == 2 {
		goto J
	}
	H = j
	u = 3073
	I = t
	v = 1424
	J = s
	ai = t
K:
	bI = m.G1
	if bI == 2 {
		goto L
	}
	K = t
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	w = H
	N = I
	x = ai
O:
	bR = m.G1
	if w != 0 {
		goto P
	}
	aj = 1
Q:
	O = 0
	bS = m.G1
	if base.B2i32(bS == O)|base.B2i32(K == O) != 0 {
		goto R
	}
	ak = O
S:
	if ak != 0 {
		goto T
	}
	P = N
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	Q = w
	R = u
W:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(K == 1) != 0 {
		goto X
	}
Y:
	b0 = m.G1
	if b0 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		S = s
		T = ah
		U = 2
		goto a
	}
	goto v
J:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = bC
	u = bD
	I = bE
	v = bF
	J = bG
	ai = bH
	goto K
d:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aq
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	goto c
L:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	K = bO
	goto M
N:
	bQ = m.G0
	c = bQ - 32
	m.G0 = c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	w = base.B2i32(v == L)
	N = L
	x = c
	goto O
P:
	aj = bR
	goto Q
R:
	ak = aj
	goto S
T:
	al = 0
	m.StepsLeft = b - 1
	bT = Fn4356(m, v, J, al, -1)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		an = w
		ao = u
		ap = N
		aq = al
		goto d
	}
	P = bT
	goto U
V:
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = x + 12
	R = bW
	goto W
X:
	m.StepsLeft = b - 1
	bY = Fn6306(m, 3737, Q, P, R)
	a = m.M
	b = m.StepsLeft
	am = 1
	bZ = m.G1
	if bZ == am {
		an = Q
		ao = R
		ap = P
		aq = am
		goto d
	}
	goto Y
Z:
	m.G0 = x + 32
	goto c
w:
	m.G0 = n + 16
	m.StepsLeft = b
	return ar
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, aq, ar, as, k, at, au, av, aw, K, l, c, n, ax, ay int32
	var az, aA, aB, aC, aD, o, aE, p, aF, aG, aH, L, N, aI, aJ, aK int32
	var aL, aM, w, aN, aO, aP, q, x, O, aQ, aR, aS, aT, aU, aV, aW int32
	var P, aX, aY, y, aZ, Q, a0, a1, R, a2, a3, a4, a5, a6, a7, a8 int32
	var z, a9, ba, bb, S, bc, T, d, bd, be, r, bf, s, bg, bh, bi int32
	var bj, bk, e, bl, bm, bn, bo, bp, f, g, U, V, W, bq, br, bs int32
	var bt, bu, bv, bw, A, bx, by, X, t, u, h, bz, Y, bA, Z, bB int32
	var bC, i, bD, B, bE, bF, C, bG, bH, aa, D, bI, ab, ac, ad, bJ int32
	var ae, af, ag, bK, bL, bM, bN, bO, bP, j, bQ, bR, bS, ah, ai, bT int32
	var E, bU, F, bV, bW, aj, bX, bY, bZ, b0, b1, b2, b3, ak, b4, b5 int32
	var b6, b7, b8, b9, ca, al, cb, cc, G, cd, am, ce, cf, cg, ch, ci int32
	var cj, ck, an, cl, cm, cn, co, cp, cq, cr, cs, H, I, J, ct, cu int32
	var cv, cw, cx, cy, v, cz, cA, cB int32
	ao = m.G1
	if ao == 2 {
		goto f
	}
	K = l0
	l = l1
	c = l2
	n = l3
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	o = 0
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	p = 2
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
m:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(o == L) != 0 {
		goto n
	}
	T = p
o:
	d = T
b:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	r = c
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	E = d
s:
	bU = m.G1
	if bU != 0 {
		goto t
	}
	F = base.B2i32(E == 0)
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	K = at
	l = au
	c = av
	n = aw
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = J
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	m.StepsLeft = b
	return 0
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto i
j:
	p = K
	goto k
l:
	switch c {
	case 0:
		d = p
		goto b
	case 1:
		goto C
	default:
	}
	goto m
C:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	d = aG
	goto b
n:
	N = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	q = c
	x = n
	O = N
E:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	P = N
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	y = O
I:
	aZ = m.G1
	Q = 0
	if base.B2i32(aZ == Q)|base.B2i32(P == Q) != 0 {
		goto J
	}
	R = q
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		H = p
		I = c
		J = 0
		goto a
	}
	T = S
	goto o
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	q = aN
	x = aO
	O = aP
	goto E
M:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	S = 0
	goto c
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	P = aW
	goto G
H:
	aY = *(*int32)(unsafe.Add(a, _consts[20]))
	y = aY
	goto I
J:
	m.StepsLeft = b - 1
	a0 = Fn1389(m, y, q, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto M
	}
	R = a0
	goto K
L:
	S = R
	goto c
p:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	r = be
	goto q
r:
	s = 0
	bg = m.G1
	if bg == 2 {
		goto N
	}
	f = d
	g = r
	U = s
	V = s
	W = s
O:
	bq = m.G1
	if bq == 2 {
		goto P
	}
	A = s
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	t = U
	u = V
	h = W
S:
	bz = m.G1
	if u != 0 {
		goto T
	}
	Y = 1
U:
	if Y != 0 {
		goto V
	}
	ad = t
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	bT = m.G1
	if bT == ai {
		H = d
		I = r
		J = ai
		goto a
	}
	E = ah
	goto s
N:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bl
	g = bp
	U = bm
	V = bn
	W = bo
	goto O
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ag
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	ah = 0
	goto d
P:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	A = bw
	goto Q
R:
	by = m.G0
	X = by - 16
	m.G0 = X
	t = 6
	u = base.B2i32(f == g)
	h = X
	goto S
T:
	Y = bz
	goto U
V:
	bA = m.G1
	Z = 0
	if base.B2i32(bA == Z)|base.B2i32(A == Z) != 0 {
		goto Y
	}
	i = t
Z:
	bD = m.G1
	if bD != 0 {
		goto aa
	}
	B = base.B2i32(i != 10)
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
ad:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(A == 1) != 0 {
		goto ae
	}
	aa = i
af:
	D = aa
ag:
	bI = m.G1
	if bI != 0 {
		goto ah
	}
	if D&-3 != 0 {
		goto ai
	}
	ab = 0
aj:
	ac = ab
ak:
	ad = ac
	goto W
Y:
	m.StepsLeft = b - 1
	bB = Fn6163(m, f, g)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ae = t
		af = u
		ag = 0
		goto e
	}
	i = bB
	goto Z
aa:
	B = u
	goto ab
ac:
	if B != 0 {
		D = i
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	goto ad
ae:
	C = 1
	m.StepsLeft = b - 1
	bG = Fn6295(m, f, 140, C, h)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == C {
		ae = i
		af = B
		ag = C
		goto e
	}
	aa = bG
	goto af
ah:
	ac = D
	goto ak
ai:
	ab = 6
	goto aj
X:
	m.G0 = h + 16
	ah = ad
	goto d
t:
	F = E
	goto u
v:
	if F != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 6
	goto w
x:
	aj = 0
	bX = m.G1
	if bX == 2 {
		goto al
	}
	ak = aj
am:
	b4 = m.G1
	if b4 == 2 {
		goto an
	}
	al = aj
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	G = ak
aq:
	cd = m.G1
	am = 0
	if base.B2i32(cd == am)|base.B2i32(al == am) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 1 {
		H = F
		I = r
		J = 2
		goto a
	}
	goto y
al:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ak = b3
	goto am
av:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + an
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = G
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + an
	goto au
an:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	al = ca
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	G = cc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn6379(m, G, 2)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return 2
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, aL, aM, aN, aO, z, aP, aQ, aR, e, c, d, aS, aT, aU, aV int32
	var aW, aX, aY, f, aZ, a0, Y, Z, a1, a2, a3, a4, a5, A, a6, a7 int32
	var a8, j, B, aa, a9, ba, bb, bc, bd, be, bf, ab, bg, bh, C, bi int32
	var ac, bj, bk, ad, bl, bm, bn, bo, bp, bq, br, D, bs, bt, bu, ae int32
	var bv, g, bw, af, E, bx, k, by, bz, bA, bB, bC, l, bD, bE, bF int32
	var bG, F, ag, ah, ai, bH, bI, bJ, bK, bL, bM, bN, G, bO, bP, aj int32
	var H, ak, bQ, I, bR, al, am, bS, J, an, bT, ao, ap, bU, h, K int32
	var L, n, bV, aq, bW, ar, as, bX, bY, bZ, N, b0, o, O, b1, b2 int32
	var at, b3, au, av, b4, b5, b6, b7, b8, b9, p, ca, cb, cc, aw, ax int32
	var cd, ay, ce, az, q, cf, cg, r, ch, ci, cj, ck, P, Q, cl, i int32
	var cm, cn, co, cp, cq, s, cr, cs, ct, cu, R, S, aA, aB, cv, cw int32
	var cx, cy, cz, cA, cB, T, cC, aC, cD, U, cE, aD, cF, V, cG, aE int32
	var cH, W, t, cI, aF, cJ, aG, aH, cK, cL, cM, u, cN, aI, cO, cP int32
	var aJ, cQ, cR, cS, cT, cU, cV, v, cW, cX, cY, cZ, c0, w, x, y int32
	var c1, c2, c3, c4, c5, c6, X, c7, c8, c9 int32
	_, _ = ci, cN
	aK = m.G1
	if aK == 2 {
		goto h
	}
	e = l0
	c = l2
	d = l3
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	f = 0
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
m:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(f == Y) != 0 {
		goto n
	}
	g = d
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	E = e
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	ay = E
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	az = ay
	q = g
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	r = az
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	P = r
	Q = q
b:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = aP
	c = aR
	d = aQ
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = y
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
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
	f = aY
	goto k
l:
	switch c {
	case 0:
		P = e
		Q = d
		goto b
	case 1:
		az = e
		q = d
		goto u
	default:
	}
	goto m
n:
	Z = 0
	a1 = m.G1
	if a1 == 2 {
		goto D
	}
	j = c
	B = d
	aa = Z
E:
	a9 = m.G1
	if a9 == 2 {
		goto F
	}
	ab = Z
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	C = aa
I:
	bi = m.G1
	ac = 0
	if base.B2i32(bi == ac)|base.B2i32(ab == ac) != 0 {
		goto J
	}
	ad = j
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		w = e
		x = d
		y = 0
		goto a
	}
	g = ae
	goto o
D:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	j = a6
	B = a7
	aa = a8
	goto E
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	ae = 0
	goto c
F:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ab = bf
	goto G
H:
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	C = bh
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn1389(m, C, j, B)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	ad = bj
	goto K
L:
	ae = ad
	goto c
p:
	af = base.B2i32(c < 2)
	if c < 2 {
		P = af
		Q = g
		goto b
	}
	E = af
	goto q
r:
	k = 0
	by = m.G1
	if by == 2 {
		goto N
	}
	F = g
	ag = k
	ah = k
	ai = k
O:
	bH = m.G1
	if bH == 2 {
		goto P
	}
	G = k
Q:
	bO = m.G1
	if bO == 0 {
		goto R
	}
	h = F
	K = ag
	L = ah
	n = ai
S:
	bV = m.G1
	if h != 0 {
		goto T
	}
	aq = 1
U:
	if aq != 0 {
		goto V
	}
W:
	bZ = m.G1
	if bZ != 0 {
		goto X
	}
	N = n + 12
Y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(G == 1) != 0 {
		goto Z
	}
	at = h
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	cd = m.G1
	if cd == ax {
		w = E
		x = g
		y = ax
		goto a
	}
	ay = aw
	goto s
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = bD
	ag = bG
	ah = bE
	ai = bF
	goto O
e:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = av
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aw = 0
	goto d
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	G = bN
	goto Q
R:
	bP = m.G0
	aj = 16
	H = bP - aj
	m.G0 = H
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bQ = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	I = *(*int32)(unsafe.Add(a, uint32(bQ+aj)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = bR & 2
	if al == 0 {
		goto ac
	}
	ao = I
	ap = al
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	h = bU
	K = ak
	L = ap
	n = H
	goto S
ac:
	am = I
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(am-4)))
	J = bS & -4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bT = base.B2i32(an&2 == 0)
	if an&2 == 0 {
		am = J
		goto ae
	}
	ao = J
	ap = bT
	goto ad
T:
	aq = bV
	goto U
V:
	bW = m.G1
	ar = 0
	if base.B2i32(bW == ar)|base.B2i32(G == ar) != 0 {
		goto af
	}
ag:
	bY = m.G1
	if bY == 0 {
		goto ah
	}
	goto W
af:
	as = 0
	m.StepsLeft = b - 1
	Fn6159(m, 16826544, 2, as)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		au = L
		av = as
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	N = L
	goto Y
Z:
	o = 1
	O = 0
	m.StepsLeft = b - 1
	b1 = Fn6301(m, K, h, o, N, O, O, O, o)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == o {
		au = N
		av = o
		goto e
	}
	at = b1
	goto aa
ab:
	m.G0 = n + 16
	aw = at
	goto d
t:
	m.StepsLeft = b
	return 2
v:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	r = cg
	goto w
x:
	m.StepsLeft = b - 1
	ci = Fn6302(m, r)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		w = r
		x = q
		y = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return 2
A:
	i = 0
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	R = i
	S = i
	aA = i
	aB = i
aj:
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	T = i
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
	W = aA
	t = aB
an:
	cI = m.G1
	if t != 0 {
		goto ao
	}
	aF = 1
ap:
	if aF != 0 {
		goto aq
	}
ar:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(T == 1) != 0 {
		goto as
	}
at:
	cP = m.G1
	if cP == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		w = P
		x = Q
		y = 3
		goto a
	}
	goto B
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	R = cr
	S = cs
	aA = cu
	aB = ct
	goto aj
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aJ
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	goto f
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	T = cB
	goto al
am:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	cD = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	U = *(*int32)(unsafe.Add(a, uint32(cD+16)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cE&2 == 0 {
		goto au
	}
	aE = U
av:
	cH = *(*int32)(unsafe.Add(a, uint32(aE-4)))
	W = aC
	t = cH
	goto an
au:
	aD = U
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD-4)))
	V = cF & -4
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cG&2 == 0 {
		aD = V
		goto aw
	}
	aE = V
	goto av
ao:
	aF = cI
	goto ap
aq:
	cJ = m.G1
	aG = 0
	if base.B2i32(cJ == aG)|base.B2i32(T == aG) != 0 {
		goto ax
	}
ay:
	cL = m.G1
	if cL == 0 {
		goto az
	}
	goto ar
ax:
	aH = 0
	m.StepsLeft = b - 1
	Fn6159(m, 16826544, 2, aH)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aJ = aH
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	u = 0
	m.StepsLeft = b - 1
	cN = Fn6301(m, W, t, R, S, u, u, u, u)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cO = m.G1
	if cO == aI {
		aJ = aI
		goto g
	}
	goto at
C:
	m.StepsLeft = b
	return 2
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, j, x, y, z, g, k, l, A, B, C, D int32
	var E, F, G, h, H, c, I, i, J, q, K, L, d, N, O, r int32
	var P, e, Q, f, R, S, T, n, o, U, V, W, X, Y, Z, p int32
	var aa, ab, ac int32
	s = m.G1
	if s == 2 {
		goto e
	}
	g = l1
	k = l2
	l = l3
f:
	A = m.G1
	if A == 2 {
		goto g
	}
	h = 0
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	i = l
j:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(h == q) != 0 {
		goto k
	}
	d = i
l:
	N = m.G1
	if N == 0 {
		goto m
	}
n:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	e = d
a:
	Q = m.G1
	if Q == 0 {
		goto q
	}
	f = e
b:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	T = m.G1
	if T == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = x
	k = z
	l = y
	goto f
c:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 12
	m.StepsLeft = b
	return 0
g:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	h = G
	goto h
i:
	if l == 0 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2147483646 < uint32(c) {
		goto d
	}
	if c&1 == 0 {
		goto d
	}
	e = c + 2
	goto a
u:
	e = 3
	goto a
d:
	if c == 0 {
		f = c
		goto b
	}
	if c&3 != 0 {
		f = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&31 != 10 {
		f = c
		goto b
	}
	i = c
	goto j
k:
	m.StepsLeft = b - 1
	K = Fn1616(m, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		n = i
		o = 0
		goto c
	}
	d = K
	goto l
m:
	if d == 0 {
		e = d
		goto a
	}
	if d&3 != 0 {
		e = d
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2721(m, k, d)
	a = m.M
	b = m.StepsLeft
	r = 1
	P = m.G1
	if P == r {
		n = d
		o = r
		goto c
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn2314(m, f, 10)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		n = f
		o = 2
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2184(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, D, E, F, e, G, H, I, J, f, i, j, k, K int32
	var L, N, O, P, Q, R, l, S, q, T, U, c, V, n, r, W int32
	var s, g, o, p, X, Y, Z, aa, ab, ac, t, ad, u, v, ae, w int32
	var x, y, z, A, af, ag, ah, ai, aj, ak, h, al, am, an int32
	d = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	i = d
	j = d
	k = d
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	l = d
e:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(l == q) != 0 {
		goto f
	}
	c = f
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	g = i
	o = j
	p = k
i:
	X = m.G1
	if X == 0 {
		goto j
	}
k:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	u = g
m:
	v = u
n:
	ae = m.G1
	if ae == 0 {
		goto o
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
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = G
	i = J
	j = H
	k = I
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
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
	l = R
	goto e
f:
	m.StepsLeft = b - 1
	T = Fn2253(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		w = f
		x = i
		y = j
		z = k
		A = 0
		goto a
	}
	c = T
	goto g
h:
	if c == 0 {
		goto p
	}
	if c&3 != 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&31 != 7 {
		goto r
	}
	r = n & 8192
	if r != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = W
t:
	g = 2
	o = s
	p = r
	goto i
p:
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b
	return c
s:
	s = int32(uint32(n)>>15) & 127
	goto t
j:
	switch o {
	case 0:
		v = g
		goto n
	case 1:
		goto u
	default:
	}
	goto k
u:
	if p == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
		aa = *(*int32)(unsafe.Add(a, uint32(Z)))
		m.StepsLeft = b
		return aa
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b
	return Y
l:
	m.StepsLeft = b - 1
	ac = Fn1422(m, c)
	a = m.M
	b = m.StepsLeft
	t = 1
	ad = m.G1
	if ad == t {
		w = c
		x = g
		y = o
		z = p
		A = t
		goto a
	}
	u = ac
	goto m
o:
	m.StepsLeft = b
	return v
}
func Fn2234(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, N, O, P, Q, R, r, S, T, U, c, x, f, V, W, X int32
	var Y, Z, aa, ab, d, ac, ad, ae, af, g, ag, ah, ai, y, aj, ak int32
	var z, h, al, A, am, an, i, ao, ap, aq, ar, j, as, B, at, C int32
	var au, s, av, e, t, u, aw, D, ax, ay, az, aA, aB, aC, aD, E int32
	var aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, k, aN, G, H, aO, aP int32
	var I, aQ, aR, aS, aT, aU, aV, J, aW, aX, aY, aZ, a0, K, a1, v int32
	var a2, a3, a4, L, a5, l, n, o, p, a6, a7, a8, a9, ba, bb, w int32
	var bc, bd, be int32
	q = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	x = q
	f = q
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	d = q
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	g = x
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	h = g
j:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(d == A) != 0 {
		goto k
	}
	i = h
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	j = f
n:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	s = c
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	e = s
	t = i
	u = j
r:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	v = t
t:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
	L = e
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	U = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = S
	x = U
	f = T
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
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
	d = ab
	goto f
g:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	af = Fn6142(m, ae)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(af != 0)
	goto h
i:
	if g != 0 {
		e = c
		t = g
		u = f
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	y = Fn6153(m, ai)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto x
	}
	z = 0
y:
	h = z
	goto j
x:
	aj = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	z = ak
	goto y
k:
	m.StepsLeft = b - 1
	am = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		l = c
		n = h
		o = f
		p = 0
		goto a
	}
	i = am
	goto l
m:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	ar = Fn6141(m, aq)
	a = m.M
	b = m.StepsLeft
	j = ar
	goto n
o:
	B = 0
	m.StepsLeft = b - 1
	at = Fn2166(m, c, i, B, B, 1544, j)
	a = m.M
	b = m.StepsLeft
	C = 1
	au = m.G1
	if au == C {
		l = c
		n = i
		o = j
		p = C
		goto a
	}
	s = at
	goto p
q:
	m.StepsLeft = b
	return s
s:
	D = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	E = D
A:
	aE = m.G1
	if aE == 2 {
		goto B
	}
	F = D
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	k = E
E:
	aN = m.G1
	G = 0
	if base.B2i32(aN == G)|base.B2i32(F == G) != 0 {
		goto F
	}
	I = k
G:
	aQ = m.G1
	if aQ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		l = e
		n = t
		o = u
		p = 2
		goto a
	}
	v = K
	goto t
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	E = aD
	goto A
I:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = H
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + J
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = k
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + J
	K = 0
	goto b
B:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	F = aK
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, _consts[44]))
	k = aM
	goto E
F:
	H = 0
	m.StepsLeft = b - 1
	aO = Fn4359(m, k, H)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto I
	}
	I = aO
	goto G
H:
	K = I
	goto b
u:
	m.StepsLeft = b - 1
	a3 = Fn2266(m, e, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		l = e
		n = v
		o = u
		p = 3
		goto a
	}
	L = a3
	goto v
w:
	m.StepsLeft = b
	return L
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, w, x, y, z, e, A, B, C, D, c, j, k, n, E int32
	var F, G, H, I, J, K, l, L, N, o, d, p, O, P, Q, f int32
	var R, q, r, S, T, g, U, V, W, s, X, Y, t, u, Z, aa int32
	var ab, ac, ad, ae, h, af, ag, ah int32
	_ = W
	i = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	c = l0
	j = l1
	k = l2
	n = i
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	l = i
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	d = n
	p = i
i:
	O = m.G1
	if O == 0 {
		goto j
	}
	f = c
k:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(l == q) != 0 {
		goto l
	}
m:
	T = m.G1
	if T == 0 {
		goto n
	}
	g = f
a:
	U = m.G1
	if U == 0 {
		goto o
	}
p:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
r:
	Y = m.G1
	if Y == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = A
	j = B
	k = C
	n = D
	goto e
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = u
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 16
	m.StepsLeft = b
	return 0
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto g
h:
	N = m.G0
	o = N - 16
	m.G0 = o
	d = o
	p = base.B2i32(c&255 == 14)
	goto i
j:
	if p != 0 {
		g = c
		goto a
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&31 == 20 {
		g = c
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Q
	goto k
l:
	r = 0
	m.StepsLeft = b - 1
	Fn2311(m, f, 16867034, r)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		t = f
		u = r
		goto b
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto p
q:
	m.StepsLeft = b - 1
	W = Fn5159(m, k, 16940002, d)
	a = m.M
	b = m.StepsLeft
	s = 1
	X = m.G1
	if X == s {
		t = g
		u = s
		goto b
	}
	goto r
s:
	m.G0 = d + 16
	m.StepsLeft = b
	return 0
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	if z != 0 {
		o = z
		goto c
	}
	A = 0
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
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
	C = base.B2i32(aj&-3 == 0)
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
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn2321(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, i, e, D, E int32
	var F, am, an, ao, ap, aq, ar, as, p, at, au, G, H, I, av, J int32
	var aw, q, ax, c, r, ay, K, j, L, s, az, aA, N, O, f, aB int32
	var aC, P, Q, aD, aE, t, R, aF, aG, k, S, aH, l, u, aI, T int32
	var U, aJ, aK, v, aL, aM, aN, w, x, y, aO, aP, aQ, aR, aS, aT int32
	var n, aU, aV, aW, aX, z, A, B, C, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, V, W, a6, a7, a8, a9, ba, bb, bc, bd, be, o, bf, bg, bh int32
	var X, bi, bj, Y, Z, aa, ab, bk, bl, bm, bn, bo, bp, g, bq, br int32
	var bs int32
	_ = a6
	h = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	i = l0
	e = l1
	D = h
	E = h
	F = h
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	p = h
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	c = D
	r = E
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	l = r
	u = F
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(p == T) != 0 {
		goto n
	}
	v = e
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	w = i
	x = v
	y = l
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
b:
	bj = m.G1
	if bj == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ah
	e = al
	D = ai
	E = aj
	F = ak
	goto g
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ab
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	m.StepsLeft = b
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto i
j:
	au = m.G0
	G = au - 16
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	if H != 0 {
		q = H
		goto d
	}
	I = 0
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if J == I {
		q = I
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J+12)))
	q = aw
d:
	ax = *(*int32)(unsafe.Add(a, uint32(q+196)))
	c = G
	r = base.B2i32(ax == 2)
	goto k
l:
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	K = 8
	j = c + K
	L = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = *(*int32)(unsafe.Add(a, uint32(s+4)))
	N = az + aA<<2
	O = *(*int32)(unsafe.Add(a, uint32(s+K)))
	if uint32(O) < uint32(N) {
		goto u
	}
v:
	if j == 0 {
		k = L
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	S = Q
w:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = S
	u = aH
	goto m
a:
	S = k
	goto w
x:
	if j != 0 {
		goto y
	}
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	t = Fn3669(m, aE)
	a = m.M
	b = m.StepsLeft
	if t == 2 {
		k = L
		goto a
	}
	R = t + 12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if aF&32 == 0 {
		k = R
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	k = aG
	goto a
u:
	f = O
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC&128 == 0 {
		goto x
	}
	P = f + 28
	if uint32(P) < uint32(N) {
		f = P
		goto A
	}
	goto v
y:
	m.StepsLeft = b - 1
	aD = Fn6551(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	goto z
n:
	U = 0
	m.StepsLeft = b - 1
	aJ = Fn2318(m, U, l, u, i, e)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		Y = i
		Z = e
		aa = l
		ab = U
		goto c
	}
	v = aJ
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	aN = *(*int32)(unsafe.Add(a, _consts[14]))
	w = aM
	x = aN
	y = c + 12
	goto q
r:
	aP = m.G1
	if aP == 2 {
		goto B
	}
	z = w
	A = x
	B = 1
	C = y
C:
	aY = m.G1
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	V = 0
E:
	if base.B2i32(aY == 0)|base.B2i32(V == 0) != 0 {
		goto F
	}
G:
	a8 = m.G1
	if a8 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bi = m.G1
	if bi == X {
		Y = w
		Z = x
		aa = y
		ab = X
		goto c
	}
	goto b
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = aU
	A = aV
	B = aW
	C = aX
	goto C
H:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	goto e
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	V = a5
	goto E
F:
	W = 1
	m.StepsLeft = b - 1
	a6 = Fn6194(m, z, A, B, C, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == W {
		goto H
	}
	goto G
s:
	m.G0 = c + 16
	goto t
}
func Fn2324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, i, e, D, E int32
	var F, am, an, ao, ap, aq, ar, as, p, at, au, G, H, I, av, J int32
	var aw, q, ax, c, r, ay, K, j, L, s, az, aA, N, O, f, aB int32
	var aC, P, Q, aD, aE, t, R, aF, aG, k, S, aH, l, u, aI, T int32
	var U, aJ, aK, v, aL, aM, aN, w, x, y, aO, aP, aQ, aR, aS, aT int32
	var n, aU, aV, aW, aX, z, A, B, C, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, V, W, a6, a7, a8, a9, ba, bb, bc, bd, be, o, bf, bg, bh int32
	var X, bi, bj, Y, Z, aa, ab, bk, bl, bm, bn, bo, bp, g, bq, br int32
	var bs int32
	_ = a6
	h = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	i = l0
	e = l1
	D = h
	E = h
	F = h
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	p = h
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	c = D
	r = E
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	l = r
	u = F
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(p == T) != 0 {
		goto n
	}
	v = e
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	w = i
	x = v
	y = l
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
b:
	bj = m.G1
	if bj == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ah
	e = al
	D = ai
	E = aj
	F = ak
	goto g
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ab
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	m.StepsLeft = b
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto i
j:
	au = m.G0
	G = au - 16
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	if H != 0 {
		q = H
		goto d
	}
	I = 0
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	J = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if J == I {
		q = I
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J+12)))
	q = aw
d:
	ax = *(*int32)(unsafe.Add(a, uint32(q+196)))
	c = G
	r = base.B2i32(ax&-3 == 0)
	goto k
l:
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	K = 8
	j = c + K
	L = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = *(*int32)(unsafe.Add(a, uint32(s+4)))
	N = az + aA<<2
	O = *(*int32)(unsafe.Add(a, uint32(s+K)))
	if uint32(O) < uint32(N) {
		goto u
	}
v:
	if j == 0 {
		k = L
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	S = Q
w:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = S
	u = aH
	goto m
a:
	S = k
	goto w
x:
	if j != 0 {
		goto y
	}
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	t = Fn3669(m, aE)
	a = m.M
	b = m.StepsLeft
	if t == 2 {
		k = L
		goto a
	}
	R = t + 12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if aF&32 == 0 {
		k = R
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	k = aG
	goto a
u:
	f = O
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC&128 == 0 {
		goto x
	}
	P = f + 28
	if uint32(P) < uint32(N) {
		f = P
		goto A
	}
	goto v
y:
	m.StepsLeft = b - 1
	aD = Fn6551(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	goto z
n:
	U = 0
	m.StepsLeft = b - 1
	aJ = Fn2318(m, U, l, u, i, e)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		Y = i
		Z = e
		aa = l
		ab = U
		goto c
	}
	v = aJ
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	aN = *(*int32)(unsafe.Add(a, _consts[14]))
	w = aM
	x = aN
	y = c + 12
	goto q
r:
	aP = m.G1
	if aP == 2 {
		goto B
	}
	z = w
	A = x
	B = 1
	C = y
C:
	aY = m.G1
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	V = 0
E:
	if base.B2i32(aY == 0)|base.B2i32(V == 0) != 0 {
		goto F
	}
G:
	a8 = m.G1
	if a8 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bi = m.G1
	if bi == X {
		Y = w
		Z = x
		aa = y
		ab = X
		goto c
	}
	goto b
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = aU
	A = aV
	B = aW
	C = aX
	goto C
H:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	goto e
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	V = a5
	goto E
F:
	W = 1
	m.StepsLeft = b - 1
	a6 = Fn6194(m, z, A, B, C, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == W {
		goto H
	}
	goto G
s:
	m.G0 = c + 16
	goto t
}
func Fn2326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, c, U, V, W, X, Y, Z, h, l, i int32
	var v, w, x, aa, ab, ac, ad, ae, af, ag, n, ah, ai, y, z, A int32
	var aj, B, ak, o, al, d, p, am, an, j, C, q, ao, ap, D, E int32
	var f, aq, ar, F, G, as, at, r, H, au, av, k, I, aw, s, t int32
	var ax, J, K, ay, az, u, aA, L, aB, aC, N, O, aD, aE, aF, aG int32
	var aH, aI, e, aJ, aK, aL int32
	g = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	h = l0
	l = l1
	i = l2
	v = g
	w = g
	x = g
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	n = g
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	d = v
	p = w
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	s = p
	t = x
l:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(n == J) != 0 {
		goto m
	}
	u = h
n:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
b:
	aC = m.G1
	if aC == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = U
	l = Z
	i = V
	v = W
	w = X
	x = Y
	goto f
c:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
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
	n = ag
	goto h
i:
	ai = m.G0
	y = ai - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	if z != 0 {
		o = z
		goto d
	}
	A = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if B == A {
		o = A
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B+12)))
	o = ak
d:
	al = *(*int32)(unsafe.Add(a, uint32(o+196)))
	d = y
	p = base.B2i32(al == 2)
	goto j
k:
	if p != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	if an&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = d + 12
	C = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	D = ao + ap<<2
	E = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if uint32(E) < uint32(D) {
		goto r
	}
s:
	if j == 0 {
		k = C
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	I = G
t:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = I
	t = aw
	goto l
a:
	I = k
	goto t
u:
	if j != 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	r = Fn3669(m, at)
	a = m.M
	b = m.StepsLeft
	if r == 2 {
		k = C
		goto a
	}
	H = r + 12
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if au&32 == 0 {
		k = H
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	k = av
	goto a
r:
	f = E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar&128 == 0 {
		goto u
	}
	F = f + 28
	if uint32(F) < uint32(D) {
		f = F
		goto x
	}
	goto s
v:
	m.StepsLeft = b - 1
	as = Fn6551(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	goto w
m:
	K = 0
	m.StepsLeft = b - 1
	ay = Fn2318(m, K, s, t, h, i)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		N = h
		O = K
		goto c
	}
	u = ay
	goto n
o:
	m.StepsLeft = b - 1
	Fn2327(m, u, 0, l)
	a = m.M
	b = m.StepsLeft
	L = 1
	aB = m.G1
	if aB == L {
		N = u
		O = L
		goto c
	}
	goto b
p:
	m.G0 = d + 16
	goto q
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, l, h int32
	var n, w, x, i, y, ac, ad, ae, af, ag, ah, ai, o, aj, ak, z int32
	var A, B, al, C, am, p, an, e, q, ao, ap, j, D, r, aq, ar int32
	var E, F, g, as, at, G, H, au, av, s, I, aw, ax, k, J, ay int32
	var t, u, az, K, L, aA, aB, v, aC, N, aD, aE, O, P, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, aN int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	l = l0
	h = l1
	n = l2
	w = f
	x = f
	i = f
	y = f
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	o = f
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	e = w
	q = x
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	t = q
	u = y
l:
	az = m.G1
	K = 0
	if base.B2i32(az == K)|base.B2i32(o == K) != 0 {
		goto m
	}
	v = h
n:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
b:
	aE = m.G1
	if aE == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 28
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = V
	h = ab
	n = W
	w = Y
	x = Z
	i = X
	y = aa
	goto f
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = P
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 28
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
	o = ai
	goto h
i:
	ak = m.G0
	z = ak - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	if A != 0 {
		p = A
		goto d
	}
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if C == B {
		p = B
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(C+12)))
	p = am
d:
	an = *(*int32)(unsafe.Add(a, uint32(p+196)))
	e = z
	q = base.B2i32(an == 2)
	goto j
k:
	if q != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[46]))
	if ap&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	j = e + 12
	D = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(r+4)))
	E = aq + ar<<2
	F = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if uint32(F) < uint32(E) {
		goto r
	}
s:
	if j == 0 {
		k = D
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	J = H
t:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = J
	u = ay
	goto l
a:
	J = k
	goto t
u:
	if j != 0 {
		goto v
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	s = Fn3669(m, av)
	a = m.M
	b = m.StepsLeft
	if s == 2 {
		k = D
		goto a
	}
	I = s + 12
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if aw&32 == 0 {
		k = I
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	k = ax
	goto a
r:
	g = F
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at&128 == 0 {
		goto u
	}
	G = g + 28
	if uint32(G) < uint32(E) {
		g = G
		goto x
	}
	goto s
v:
	m.StepsLeft = b - 1
	au = Fn6551(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	goto w
m:
	L = 0
	m.StepsLeft = b - 1
	aA = Fn2318(m, L, t, u, h, i)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		O = h
		P = L
		goto c
	}
	v = aA
	goto n
o:
	m.StepsLeft = b - 1
	Fn2327(m, v, l, n)
	a = m.M
	b = m.StepsLeft
	N = 1
	aD = m.G1
	if aD == N {
		O = v
		P = N
		goto c
	}
	goto b
p:
	m.G0 = e + 16
	goto q
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, U, V, W, X, Y, g, Z, aa, ab, ac, d, h, i, F, ad int32
	var ae, af, ag, ah, ai, aj, e, ak, al, t, f, am, G, u, an, ao int32
	var ap, aq, ar, j, as, at, au, av, v, w, x, y, aw, ax, ay, az int32
	var aA, aB, aC, z, aD, H, aE, aF, c, aG, I, aH, aI, J, A, aJ int32
	var K, aK, aL, L, N, O, aM, aN, aO, aP, aQ, aR, k, aS, aT, aU int32
	var P, aV, l, aW, aX, aY, Q, aZ, B, a0, a1, n, o, a2, R, a3 int32
	var a4, C, a5, a6, a7, a8, a9, ba, bb, bc, D, bd, be, bf, bg, bh int32
	var bi, bj, bk, S, bl, bm, bn, bo, bp, bq, br, T, bs, bt, bu, bv int32
	var bw, bx, by, p, q, r, bz, bA, bB, bC, bD, bE, s, bF, bG, bH int32
	E = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	d = l0
	h = l1
	i = l2
	F = E
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	e = E
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	f = F
i:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(e == G) != 0 {
		goto j
	}
	l = h
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
m:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	B = d
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	n = B
	o = l
q:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	C = n
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = Z
	h = ac
	i = aa
	F = ab
	goto e
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = r
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = aj
	goto g
h:
	al = m.G0
	t = al - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	f = t
	goto i
j:
	u = 0
	an = m.G1
	if an == 2 {
		goto w
	}
	v = h
	w = i
	x = u
	y = u
x:
	aw = m.G1
	if aw == 2 {
		goto y
	}
	z = u
z:
	aD = m.G1
	H = 0
	if base.B2i32(aD == H)|base.B2i32(z == H) != 0 {
		goto A
	}
	c = y
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	A = x
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(z == 1) != 0 {
		goto E
	}
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		p = d
		q = h
		r = 0
		goto a
	}
	l = P
	goto k
w:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = as
	w = av
	x = at
	y = au
	goto x
c:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	P = 0
	goto b
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = aC
	goto z
A:
	m.StepsLeft = b - 1
	aE = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		L = x
		N = y
		O = 0
		goto c
	}
	c = aE
	goto B
C:
	I = c + 12
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aH&32 != 0 {
		goto H
	}
	J = I
I:
	A = J
	goto D
H:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aI
	goto I
E:
	m.StepsLeft = b - 1
	Fn5161(m, c, A, v, w)
	a = m.M
	b = m.StepsLeft
	K = 1
	aK = m.G1
	if aK == K {
		L = A
		N = c
		O = K
		goto c
	}
	goto F
G:
	P = c
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	goto m
n:
	m.StepsLeft = b - 1
	aY = Fn5587(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aZ = m.G1
	if aZ == Q {
		p = d
		q = l
		r = Q
		goto a
	}
	B = aY
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	a1 = *(*int32)(unsafe.Add(a, _consts[47]))
	n = f + 8
	o = a1
	goto q
r:
	R = 2
	m.StepsLeft = b - 1
	a3 = Fn4062(m, R, n, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		p = n
		q = o
		r = R
		goto a
	}
	C = a3
	goto s
t:
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	D = C
K:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto L
	}
	S = 0
M:
	if base.B2i32(bd == 0)|base.B2i32(S == 0) != 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
Q:
	bx = m.G1
	if bx == 1 {
		p = C
		q = o
		r = 3
		goto a
	}
	goto u
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	D = bc
	goto K
R:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + T
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + T
	goto Q
L:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	S = bk
	goto M
N:
	m.StepsLeft = b - 1
	Fn2445(m, D, 6, 10)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2432(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, af, ag, ah, ai, aj, g, ak, al, am, an, d, e, t, K, ao int32
	var ap, aq, ar, as, at, au, h, av, u, aw, i, j, L, ax, N, ay int32
	var k, v, az, O, P, aA, aB, aC, aD, aE, w, aF, aG, aH, l, f int32
	var Q, aI, aJ, aK, aL, aM, aN, aO, x, aP, aQ, R, c, aR, S, y int32
	var aS, T, aT, aU, n, aV, aW, o, aX, U, aY, V, aZ, W, a0, X int32
	var Y, a1, a2, a3, a4, a5, a6, z, a7, a8, a9, Z, ba, p, bb, bc int32
	var aa, bd, A, be, bf, bg, bh, bi, bj, B, bk, bl, bm, q, C, D int32
	var bn, bo, bp, bq, br, bs, bt, E, bu, ab, bv, bw, F, bx, ac, by int32
	var bz, ad, ae, bA, bB, bC, bD, bE, bF, G, bG, bH, bI, bJ, bK, H int32
	var I, J, bL, bM, bN, bO, bP, bQ, r, bR, bS, bT int32
	s = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	d = l0
	e = l1
	t = s
	K = s
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	h = s
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	k = t
	v = K
l:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(h == O) != 0 {
		goto m
	}
	p = k
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	A = e
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ak
	e = an
	t = al
	K = am
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = v
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	h = au
	goto j
k:
	u = 0
	if d == u {
		i = u
		goto b
	}
	if d&3 != 0 {
		i = u
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	i = base.B2i32(aw&31 == 3)
b:
	j = t << 2 & 12
	if i != 0 {
		goto t
	}
	L = j + 17838340
u:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if i != 0 {
		goto v
	}
	N = j + 17838308
w:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	k = ay
	v = ax
	goto l
t:
	L = j + 17838356
	goto u
v:
	N = j + 17838324
	goto w
m:
	P = 0
	aA = m.G1
	if aA == 2 {
		goto x
	}
	l = v
	f = k
	Q = P
y:
	aI = m.G1
	if aI == 2 {
		goto z
	}
	x = P
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	c = Q
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	y = l
E:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(x == T) != 0 {
		goto F
	}
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	n = y
c:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	o = n
J:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(x == 1) != 0 {
		goto K
	}
	W = o
L:
	a0 = m.G1
	if a0 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		H = e
		I = k
		J = 0
		goto a
	}
	p = Z
	goto n
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l = aF
	f = aG
	Q = aH
	goto y
e:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	Z = 0
	goto d
z:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto A
B:
	aQ = m.G0
	R = aQ - 32
	m.G0 = R
	c = R
	goto C
D:
	if l != 0 {
		n = l
		goto c
	}
	S = 16957783
	if f == 0 {
		n = S
		goto c
	}
	y = S
	goto E
F:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		X = y
		Y = 0
		goto e
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aW = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	o = c + 12
	goto J
K:
	U = 0
	m.StepsLeft = b - 1
	aY = Fn5219(m, o, U, U)
	a = m.M
	b = m.StepsLeft
	V = 1
	aZ = m.G1
	if aZ == V {
		X = o
		Y = V
		goto e
	}
	W = aY
	goto L
M:
	m.G0 = c + 32
	Z = W
	goto d
o:
	m.StepsLeft = b - 1
	bc = Fn5587(m, e)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bd = m.G1
	if bd == aa {
		H = e
		I = p
		J = aa
		goto a
	}
	A = bc
	goto p
q:
	bf = m.G1
	if bf == 2 {
		goto N
	}
	q = p
	C = d
	D = A
O:
	bn = m.G1
	if bn == 2 {
		goto P
	}
	E = 0
Q:
	bu = m.G1
	ab = 0
	if base.B2i32(bu == ab)|base.B2i32(E == ab) != 0 {
		goto R
	}
	F = q
S:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(E == 1) != 0 {
		goto T
	}
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
W:
	bJ = m.G1
	if bJ == 1 {
		H = A
		I = p
		J = 2
		goto a
	}
	goto r
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	q = bk
	C = bl
	D = bm
	goto O
f:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ae
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	goto W
P:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	E = bt
	goto Q
R:
	m.StepsLeft = b - 1
	bv = Fn2348(m, q, C, D)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ad = q
		ae = 0
		goto f
	}
	F = bv
	goto S
T:
	m.StepsLeft = b - 1
	Fn2434(m, F)
	a = m.M
	b = m.StepsLeft
	ac = 1
	by = m.G1
	if by == ac {
		ad = F
		ae = ac
		goto f
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2438(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ac, ad, ae, af, ag, C, ah, ai, D, g, aj, ak, al, am, an int32
	var ao, ap, h, aq, ar, as, q, at, E, au, r, av, F, aw, i, ax int32
	var ay, j, az, G, H, aA, aB, k, aC, I, aD, aE, aF, aG, aH, aI int32
	var aJ, J, aK, aL, aM, aN, aO, aP, aQ, K, aR, aS, l, aT, L, N int32
	var aU, aV, O, aW, aX, aY, aZ, a0, a1, P, a2, a3, a4, a5, a6, Q int32
	var R, a7, n, a8, S, a9, ba, bb, bc, bd, T, be, bf, c, U, bg int32
	var bh, bi, bj, bk, bl, bm, o, bn, p, bo, bp, bq, d, br, V, bs int32
	var bt, e, bu, s, t, bv, W, bw, bx, X, Y, by, bz, bA, u, v int32
	var w, bB, bC, bD, bE, bF, bG, Z, bH, bI, bJ, aa, bK, f, bL, bM int32
	var bN, bO, x, bP, y, z, A, bQ, bR, bS, bT, bU, bV, ab, bW, bX int32
	var bY int32
	B = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	D = l0
	g = B
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	h = B
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	i = D
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	j = i
l:
	az = m.G1
	G = 0
	if base.B2i32(az == G)|base.B2i32(h == G) != 0 {
		goto m
	}
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	k = j
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	n = g
r:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	f = k
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = ah
	g = ai
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = A
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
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
	h = ap
	goto h
i:
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	q = *(*int32)(unsafe.Add(a, uint32(as+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if at&2 == 0 {
		goto v
	}
	F = q
w:
	aw = *(*int32)(unsafe.Add(a, uint32(F-4)))
	i = aw
	goto j
v:
	E = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(E-4)))
	r = au & -4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av&2 == 0 {
		E = r
		goto x
	}
	F = r
	goto w
k:
	if i != 0 {
		k = i
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	j = ay
	goto l
m:
	H = 0
	m.StepsLeft = b - 1
	Fn2311(m, j, 16834251, H)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		y = j
		z = g
		A = H
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = 0
	aD = m.G1
	if aD == 2 {
		goto y
	}
	J = I
z:
	aK = m.G1
	if aK == 2 {
		goto A
	}
	K = I
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	l = J
D:
	aT = m.G1
	L = 0
	if base.B2i32(aT == L)|base.B2i32(K == L) != 0 {
		goto E
	}
	O = l
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = 1
	a7 = m.G1
	if a7 == R {
		y = k
		z = g
		A = R
		goto a
	}
	n = Q
	goto r
y:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	J = aJ
	goto z
H:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + P
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + P
	Q = 0
	goto c
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	K = aQ
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[44]))
	l = aS
	goto D
E:
	N = 0
	m.StepsLeft = b - 1
	aU = Fn4359(m, l, N)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto H
	}
	O = aU
	goto F
G:
	Q = O
	goto c
s:
	S = 0
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	c = 12
	U = S
J:
	bg = m.G1
	if bg == 2 {
		goto K
	}
	o = S
L:
	bn = m.G1
	if bn != 0 {
		goto M
	}
	p = base.B2i32(c < 0)
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	d = p
P:
	br = m.G1
	V = 0
	if base.B2i32(br == V)|base.B2i32(o == V) != 0 {
		goto Q
	}
	e = c
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	s = e
	t = d
T:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 1) != 0 {
		goto U
	}
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	X = s
	Y = t
X:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 2) != 0 {
		goto Y
	}
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		y = k
		z = n
		A = 2
		goto a
	}
	f = aa
	goto t
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	bf = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c = be
	U = bf
	goto J
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = w
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	aa = 0
	goto d
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = bm
	goto L
M:
	p = U
	goto N
O:
	if p != 0 {
		s = c
		t = p
		goto T
	}
	bp = *(*int32)(unsafe.Add(a, _consts[15]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+552)))
	d = bq
	goto P
Q:
	m.StepsLeft = b - 1
	bs = Fn2652(m, d, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		u = c
		v = d
		w = 0
		goto b
	}
	e = bs
	goto R
S:
	if e == 0 {
		X = e
		Y = d
		goto X
	}
	aa = e
	goto d
U:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	W = 1
	bw = m.G1
	if bw == W {
		u = s
		v = t
		w = W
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
	bz = m.G1
	if bz == 1 {
		u = X
		v = Y
		w = 2
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 1655
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+48)))
	if bO != 0 {
		goto ab
	}
	x = 18594304
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	m.StepsLeft = b
	return n
ab:
	x = 18594300
	goto ac
}
func Fn2482(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ae, af, ag, ah, ai, I, aj, ak, d, J, al, am, an, ao, ap int32
	var aq, ar, e, as, at, k, au, K, v, av, L, aw, ax, f, ay, l int32
	var az, aA, aB, aC, aD, aE, N, aF, aG, n, w, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, O, aP, aQ, P, aR, aS, aT, aU, aV, aW, aX, Q, aY int32
	var aZ, a0, R, S, a1, g, a2, a3, h, T, a4, o, a5, a6, a7, a8 int32
	var a9, x, ba, bb, bc, U, V, W, bd, be, bf, bg, bh, bi, bj, p int32
	var bk, bl, bm, bn, i, j, q, bo, X, bp, Y, bq, br, y, bs, r int32
	var bt, bu, Z, bv, c, bw, aa, z, bx, by, bz, ab, bA, A, B, C int32
	var bB, bC, bD, bE, bF, bG, D, bH, bI, bJ, E, bK, F, bL, G, bM int32
	var bN, bO, ac, bP, s, t, u, bQ, bR, bS, bT, bU, bV, ad, bW, bX int32
	var bY int32
	H = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	d = l0
	J = H
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	e = H
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	k = J
j:
	au = m.G1
	if k != 0 {
		goto k
	}
	K = 1
l:
	if K != 0 {
		goto m
	}
	l = k
n:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	g = l
p:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto q
	}
	h = base.B2i32(g != 2)
r:
	if h != 0 {
		goto s
	}
	T = 1
t:
	if T != 0 {
		goto u
	}
	G = h
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
	ac = G
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = aj
	J = ak
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = u
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = t
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
	goto h
i:
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	k = at
	goto j
k:
	K = au
	goto l
m:
	v = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(e == L) != 0 {
		goto A
	}
	f = v
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
D:
	l = f
	goto n
A:
	m.StepsLeft = b - 1
	aw = Fn5582(m, 16879064, 15)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = d
		t = v
		u = 0
		goto a
	}
	f = aw
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[49])) = f
	if f == 0 {
		v = f
		goto z
	}
	goto D
o:
	aA = m.G1
	if aA == 2 {
		goto E
	}
	n = d
	w = l
F:
	aH = m.G1
	aI = m.G1
	if aI == 2 {
		goto G
	}
	O = 0
H:
	if base.B2i32(aH == 0)|base.B2i32(O == 0) != 0 {
		goto I
	}
	P = n
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = 1
	a1 = m.G1
	if a1 == S {
		s = d
		t = l
		u = S
		goto a
	}
	g = R
	goto p
E:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = aF
	w = aG
	goto F
L:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = w
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	R = 0
	goto d
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto H
I:
	m.StepsLeft = b - 1
	aP = Fn6053(m, n, w, 2)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto L
	}
	P = aP
	goto J
K:
	R = P
	goto d
q:
	h = d
	goto r
s:
	T = a2
	goto t
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	F = h
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	G = F
	goto v
M:
	o = 0
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	U = o
	V = o
	W = o
Q:
	bd = m.G1
	if bd == 2 {
		goto R
	}
	p = o
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	i = U
	j = V
	q = W
U:
	bo = m.G1
	if j != 0 {
		goto V
	}
	X = 1
W:
	if X != 0 {
		goto X
	}
	r = i
Y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(p == 1) != 0 {
		goto Z
	}
	c = r
aa:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
	z = j
ac:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 2) != 0 {
		goto ad
	}
	ab = z
ae:
	bA = m.G1
	if bA == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		s = h
		t = g
		u = 2
		goto a
	}
	F = E
	goto N
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = ba
	V = bc
	W = bb
	goto Q
c:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = C
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	E = 0
	goto b
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = bj
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	bm = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	i = bl
	j = base.B2i32(bm == 0)
	q = bn
	goto U
V:
	X = bo
	goto W
X:
	bp = m.G1
	Y = 0
	if base.B2i32(bp == Y)|base.B2i32(p == Y) != 0 {
		goto ag
	}
	y = i
ah:
	bs = m.G1
	if bs == 0 {
		goto ai
	}
	r = y
	goto Y
ag:
	m.StepsLeft = b - 1
	bq = Fn2662(m, q, i, 8199, 8)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		A = i
		B = j
		C = 0
		goto c
	}
	y = bq
	goto ah
ai:
	E = y
	goto b
Z:
	m.StepsLeft = b - 1
	bu = Fn2662(m, q, r, 7, 20)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bv = m.G1
	if bv == Z {
		A = r
		B = j
		C = Z
		goto c
	}
	c = bu
	goto aa
ab:
	aa = c + 12
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	z = aa
	goto ac
ad:
	m.StepsLeft = b - 1
	by = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		A = c
		B = z
		C = 2
		goto c
	}
	ab = by
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ab
	E = c
	goto b
O:
	m.StepsLeft = b
	return F
w:
	m.StepsLeft = b - 1
	bN = Fn2895(m, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		s = G
		t = g
		u = 3
		goto a
	}
	ac = bN
	goto x
y:
	m.StepsLeft = b
	return ac
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, D, E, F, G, d, H, I, J, K, L, r, g, l, s int32
	var t, N, O, P, Q, R, S, T, n, U, V, o, c, h, p, W int32
	var u, X, Y, q, Z, i, aa, e, ab, ac, v, ad, w, ae, x, y int32
	var j, af, z, A, B, ag, ah, ai, aj, ak, al, f, am, an, ao int32
	var ap, aq, ar, as int64
	k = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	r = l0
	g = l1
	l = l2
	s = k
	t = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = k
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	c = r
	h = s
	p = t
h:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(n == u) != 0 {
		goto i
	}
	q = g
j:
	Z = m.G1
	if Z != 0 {
		goto k
	}
	i = base.B2i32(q < 0)
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	e = h
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	w = i
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	y = e
r:
	j = y
a:
	af = m.G1
	if af == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = H
	g = L
	l = I
	s = J
	t = K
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
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	n = T
	goto f
g:
	V = m.G0
	o = V - 288
	m.G0 = o
	c = o
	h = 0
	p = o + 144
	goto h
i:
	m.StepsLeft = b - 1
	X = Fn2504(m, g, p)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	q = X
	goto j
k:
	i = q
	goto l
m:
	if i != 0 {
		j = h
		goto a
	}
	e = 0
	goto n
o:
	m.StepsLeft = b - 1
	ac = Fn2504(m, l, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ad = m.G1
	if ad == v {
		z = i
		A = e
		B = v
		goto b
	}
	w = ac
	goto p
q:
	if w < 0 {
		j = e
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)+144))
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	if ap != aq {
		j = e
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+152))
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ar == as {
		goto t
	}
	x = 0
u:
	y = x
	goto r
t:
	x = 6
	goto u
s:
	m.G0 = c + 288
	m.StepsLeft = b
	return j
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, l, K, L, N, c, e, w, O, P, Q, R int32
	var S, T, U, f, V, g, W, h, n, X, i, x, y, j, o, Y int32
	var z, Z, aa, A, p, d, ab, ac, k, ad, ae, B, af, q, ag, r int32
	var C, ah, D, E, ai, aj, s, t, u, ak, al, am, an, ao, ap, v int32
	var aq, ar, as int32
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = l1
	w = l2
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	f = 0
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	g = base.B2i32(uint32(c-3) <= 4294967293)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	h = c
	n = g
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	j = h
	o = n
l:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(f == z) != 0 {
		goto m
	}
	A = o
n:
	p = j
	d = A
b:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	k = p
p:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	q = k
r:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	r = q
	C = d
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	aj = m.G1
	if aj == 0 {
		goto w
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
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = K
	e = L
	w = N
	goto d
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	f = U
	goto f
g:
	g = w
	goto h
i:
	if g != 0 {
		r = c
		C = g
		goto t
	}
	h = base.B2i32(uint32(c) < 2)
	n = 1
	goto j
k:
	if h != 0 {
		p = h
		d = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = 0
	y = base.B2i32(i&1 == x)
	if y != x {
		j = i
		o = y
		goto l
	}
	p = i
	d = i >> 1
	goto b
m:
	m.StepsLeft = b - 1
	Z = Fn3881(m, j)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		s = j
		t = o
		u = 0
		goto a
	}
	A = Z
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	k = ac
	goto p
q:
	m.StepsLeft = b - 1
	ae = Fn2522(m, k, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	af = m.G1
	if af == B {
		s = k
		t = d
		u = B
		goto a
	}
	q = ae
	goto r
s:
	m.StepsLeft = b
	return q
u:
	D = 1
	E = 2
	m.StepsLeft = b - 1
	Fn6149(m, r, D, E)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == D {
		s = r
		t = C
		u = E
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2596(m *base.Module, l0 int32) int32 {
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
	s = *(*int64)(unsafe.Add(a, uint32(c+8)))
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn2598(m *base.Module, l0 int32) int32 {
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
	s = *(*int64)(unsafe.Add(a, uint32(c+16)))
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn2601(m *base.Module, l0 int32) int32 {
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
	s = *(*int64)(unsafe.Add(a, uint32(c+40)))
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn2602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, Y, Z, aa, ab, ac, n, ad, ae, g, o, af, ag, ah, ai, aj int32
	var ak, al, h, am, F, an, ao, f, ap, aq, i, ar, G, H, p, as int32
	var q, at, au, av, aw, ax, r, ay, az, I, J, aA, aB, aC, aD, aE int32
	var aF, aG, s, aH, K, aI, aJ, j, t, aK, L, aL, aM, c, aN, aO int32
	var aP, N, aQ, aR, O, P, Q, aS, R, aT, S, T, aU, aV, aW, aX int32
	var aY, aZ, u, a0, a1, a2, v, U, a3, w, a4, V, a5, a6, x, a7 int32
	var a8, a9, y, z, A, ba, bb, bc, bd, be, bf, B, bg, bh, bi int32
	var bj, k, C, l, bk, d, W, e, X, D int64
	E = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	g = l0
	o = E
	k = 0
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = E
g:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(h == F) != 0 {
		goto h
	}
	f = g
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	i = o
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	p = f
	l = k
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	w = p
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	V = w
	X = l
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	x = V
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int64)(unsafe.Add(a, uint32(n)+8))
	g = ad
	o = ae
	k = bj
	goto e
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = A
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = al
	goto g
h:
	m.StepsLeft = b - 1
	an = Fn2338(m, g, 17838448)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = g
		z = o
		D = k
		A = 0
		goto a
	}
	f = an
	goto i
j:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+144))))
	i = base.B2i32(aq == 0)
	goto k
l:
	if i != 0 {
		V = f
		X = k
		goto q
	}
	C = *(*int64)(unsafe.Add(a, uint32(f+48)))
	G = base.B2i32(2147483647 < uint64(C+1073741824))
	if G != 0 {
		p = G
		l = C
		goto m
	}
	H = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(C)<<(uint(H)%32) | H
n:
	q = 0
	at = m.G1
	if at == 2 {
		goto w
	}
	d = l
	I = q
	J = q
x:
	aA = m.G1
	if aA == 2 {
		goto y
	}
	s = q
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	j = I
	t = J
B:
	aK = m.G1
	L = 0
	if base.B2i32(aK == L)|base.B2i32(s == L) != 0 {
		goto C
	}
	c = j
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = 1
	a3 = m.G1
	if a3 == U {
		y = p
		z = i
		D = l
		A = U
		goto a
	}
	w = v
	goto o
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	bk = *(*int64)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = bk
	I = az
	J = ay
	goto x
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	v = 0
	goto b
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	s = aG
	goto z
A:
	if !(uint64(d+1073741824) <= 2147483647) {
		aI = *(*int32)(unsafe.Add(a, _consts[7]))
		aJ = *(*int32)(unsafe.Add(a, _consts[8]))
		j = aJ
		t = aI
		goto B
	}
	K = 1
	v = base.I32_wrap_i64(d)<<(uint(K)%32) | K
	goto b
C:
	m.StepsLeft = b - 1
	aL = Fn2662(m, j, t, 10, 20)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = j
		T = 0
		goto c
	}
	c = aL
	goto D
E:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO&-253953 | 90112
	goto F
G:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aQ = m.G1
	if aQ == N {
		S = c
		T = N
		goto c
	}
	goto H
I:
	W = d >> 63
	e = W ^ d - W
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&16384 != 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = e
	if 4294967296 <= uint64(e) {
		goto K
	}
	R = base.B2i32(base.I32_wrap_i64(e) != 0)
L:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
M:
	if d < 0 {
		goto N
	}
O:
	v = c
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto P
	}
	P = 0
Q:
	if 4294967296 <= uint64(e) {
		goto R
	}
	Q = P
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = O&-229377 | Q
	goto M
P:
	P = 32768
	goto Q
R:
	Q = 65536
	goto S
K:
	R = 2
	goto L
N:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT & -8193
	goto O
p:
	m.StepsLeft = b
	return w
r:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = a6
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, x, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		y = x
		z = i
		D = X
		A = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2604(m *base.Module, l0 int32) int32 {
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
	s = *(*int64)(unsafe.Add(a, uint32(c - -64)))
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn2609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, X, Y, Z, aa, ab, D, ac, ad, e, o, ae, af, ag, ah, ai int32
	var aj, ak, f, al, E, am, an, c, ao, ap, g, aq, ar, p, as, F int32
	var h, q, at, i, au, av, aw, ax, ay, j, az, aA, aB, aC, r, G int32
	var H, s, aD, aE, aF, aG, aH, aI, aJ, t, aK, I, aL, u, k, aM int32
	var aN, l, aO, J, K, aP, aQ, d, aR, aS, aT, v, w, aU, aV, L int32
	var aW, N, aX, O, P, Q, R, aY, aZ, a0, a1, a2, a3, n, a4, a5 int32
	var a6, S, T, a7, x, a8, U, V, a9, ba, y, bb, bc, bd, z, A int32
	var B, be, bf, bg, bh, bi, bj, W, bk, bl, bm int32
	C = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	e = l0
	o = C
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	f = C
g:
	al = m.G1
	E = 0
	if base.B2i32(al == E)|base.B2i32(f == E) != 0 {
		goto h
	}
	c = o
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	g = e
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	h = g
	q = c
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	x = h
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	U = x
	V = q
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	y = U
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = ac
	o = ad
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = B
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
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
	f = ak
	goto g
h:
	m.StepsLeft = b - 1
	am = Fn2338(m, e, 17838448)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		z = e
		A = o
		B = 0
		goto a
	}
	c = am
	goto i
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+144))))
	g = base.B2i32(ap == 0)
	goto k
l:
	if g != 0 {
		U = g
		V = c
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = ar&61440 - 4096
	if uint32(p) <= 49151 {
		goto w
	}
	F = 16820851
x:
	h = F
	q = p
	goto m
w:
	as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>10))+uint32(_consts[50])))
	F = as
	goto x
n:
	i = 0
	au = m.G1
	if au == 2 {
		goto y
	}
	r = h
	G = i
	H = i
	s = i
z:
	aD = m.G1
	if aD == 2 {
		goto A
	}
	t = i
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	u = G
	k = H
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	l = r
F:
	aO = m.G1
	J = 0
	if base.B2i32(aO == J)|base.B2i32(t == J) != 0 {
		goto G
	}
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	d = l
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	v = k
	w = s
L:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(t == 1) != 0 {
		goto M
	}
	N = d
N:
	aX = m.G1
	if aX == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 1
	a7 = m.G1
	if a7 == T {
		z = h
		A = q
		B = T
		goto a
	}
	x = S
	goto o
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = az
	G = aC
	H = aA
	s = aB
	goto z
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = R
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	S = 0
	goto b
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	t = aJ
	goto B
C:
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	aL = *(*int32)(unsafe.Add(a, uint32(I+12)))
	u = I
	k = base.B2i32(aL == 1)
	goto D
E:
	if k != 0 {
		d = r
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	l = aN
	goto F
G:
	K = 0
	m.StepsLeft = b - 1
	Fn2311(m, l, 16826640, K)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		O = l
		P = k
		Q = s
		R = K
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	aT = Fn7293(m, d)
	a = m.M
	b = m.StepsLeft
	v = aS
	w = aT
	goto L
M:
	m.StepsLeft = b - 1
	aV = Fn5236(m, v, d, w, u)
	a = m.M
	b = m.StepsLeft
	L = 1
	aW = m.G1
	if aW == L {
		O = d
		P = v
		Q = w
		R = L
		goto c
	}
	N = aV
	goto N
O:
	S = N
	goto b
p:
	m.StepsLeft = b
	return x
r:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ba
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, y, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		z = y
		A = V
		B = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2618(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, Y, Z, aa, ab, ac, o, ad, ae, g, p, af, ag, ah, ai, aj int32
	var ak, al, h, am, F, an, ao, f, ap, aq, i, ar, G, H, q, as int32
	var r, at, au, av, aw, ax, s, ay, az, I, J, aA, aB, aC, aD, aE int32
	var aF, aG, t, aH, K, aI, aJ, j, u, aK, L, aL, aM, c, aN, aO int32
	var aP, N, aQ, aR, O, P, Q, aS, R, aT, S, T, aU, aV, aW, aX int32
	var aY, aZ, v, a0, a1, a2, w, U, a3, x, a4, V, a5, a6, y, a7 int32
	var a8, a9, z, A, B, ba, bb, bc, bd, be, bf, C, bg, bh, bi int32
	var bj, k, l, n, bk, d, W, e, X, D int64
	E = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	g = l0
	p = E
	k = 0
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = E
g:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(h == F) != 0 {
		goto h
	}
	f = g
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	i = p
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	q = f
	n = k
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	x = q
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	V = x
	X = n
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	y = V
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(o)+4))
	g = ad
	p = ae
	k = bj
	goto e
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = al
	goto g
h:
	m.StepsLeft = b - 1
	an = Fn2338(m, g, 17838448)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = g
		A = p
		D = k
		B = 0
		goto a
	}
	f = an
	goto i
j:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+144))))
	i = base.B2i32(aq == 0)
	goto k
l:
	if i != 0 {
		V = f
		X = k
		goto q
	}
	l = *(*int64)(unsafe.Add(a, uint32(f+48)))
	if l == 0 {
		goto w
	}
	G = base.B2i32(2147483647 < uint64(l+1073741824))
	if G == 0 {
		goto x
	}
	q = G
	n = l
	goto m
w:
	m.StepsLeft = b
	return 2
x:
	H = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(l)<<(uint(H)%32) | H
n:
	r = 0
	at = m.G1
	if at == 2 {
		goto y
	}
	d = n
	I = r
	J = r
z:
	aA = m.G1
	if aA == 2 {
		goto A
	}
	t = r
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	j = I
	u = J
D:
	aK = m.G1
	L = 0
	if base.B2i32(aK == L)|base.B2i32(t == L) != 0 {
		goto E
	}
	c = j
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
H:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = 1
	a3 = m.G1
	if a3 == U {
		z = q
		A = i
		D = n
		B = U
		goto a
	}
	x = w
	goto o
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	bk = *(*int64)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = bk
	I = az
	J = ay
	goto z
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	w = 0
	goto b
A:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	t = aG
	goto B
C:
	if !(uint64(d+1073741824) <= 2147483647) {
		aI = *(*int32)(unsafe.Add(a, _consts[7]))
		aJ = *(*int32)(unsafe.Add(a, _consts[8]))
		j = aJ
		u = aI
		goto D
	}
	K = 1
	w = base.I32_wrap_i64(d)<<(uint(K)%32) | K
	goto b
E:
	m.StepsLeft = b - 1
	aL = Fn2662(m, j, u, 10, 20)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = j
		T = 0
		goto c
	}
	c = aL
	goto F
G:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO&-253953 | 90112
	goto H
I:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aQ = m.G1
	if aQ == N {
		S = c
		T = N
		goto c
	}
	goto J
K:
	W = d >> 63
	e = W ^ d - W
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&16384 != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = e
	if 4294967296 <= uint64(e) {
		goto M
	}
	R = base.B2i32(base.I32_wrap_i64(e) != 0)
N:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
O:
	if d < 0 {
		goto P
	}
Q:
	w = c
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto R
	}
	P = 0
S:
	if 4294967296 <= uint64(e) {
		goto T
	}
	Q = P
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = O&-229377 | Q
	goto O
R:
	P = 32768
	goto S
T:
	Q = 65536
	goto U
M:
	R = 2
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT & -8193
	goto Q
p:
	m.StepsLeft = b
	return x
r:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	y = a6
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, y, 16793491, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		z = y
		A = i
		D = X
		B = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2688(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, D, E, F, e, G, H, I, J, K, c, l, q, r int32
	var s, L, N, O, P, Q, R, S, n, T, t, u, U, h, i, j int32
	var V, W, k, X, v, Y, Z, f, aa, ab, ac, o, p, ad, w, ae int32
	var af, x, y, z, A, ag, ah, ai, aj, ak, al, g, am, an, ao int32
	d = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	l = d
	q = d
	r = d
	s = d
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	n = d
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	h = q
	i = r
	j = s
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	k = h
j:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(n == v) != 0 {
		goto k
	}
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	f = k
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	o = l
	p = i
p:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	af = m.G1
	if af == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
c:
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
	c = G
	l = K
	q = H
	r = I
	s = J
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = A
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	n = S
	goto f
g:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = t + 556
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	h = U
	i = t
	j = u
	goto h
i:
	if h != 0 {
		f = h
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(i+552)))
	k = W
	goto j
k:
	m.StepsLeft = b - 1
	Fn2689(m, k, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		x = l
		y = k
		z = i
		A = 0
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	o = ac
	p = ab
	goto p
q:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, c, p)
	a = m.M
	b = m.StepsLeft
	w = 1
	ae = m.G1
	if ae == w {
		x = o
		y = f
		z = p
		A = w
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	goto a
}
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, d, N, O, P, Q, R, S, f, k, l int32
	var x, y, n, T, U, V, W, X, Y, Z, o, aa, ab, p, c, q int32
	var ac, z, ad, ae, r, af, ag, s, ah, A, ai, aj, ak, al, am, g int32
	var an, ao, ap, aq, t, u, h, B, ar, as, at, au, av, aw, ax, C int32
	var ay, az, v, w, aA, D, aB, aC, aD, aE, aF, aG, aH, aI, aJ, i int32
	var aK, aL, aM, E, aN, aO, F, G, aP, aQ, aR, aS, aT, aU, e, aV int32
	var aW, aX int32
	_ = aB
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	f = l0
	k = l1
	l = l2
	x = j
	y = j
	n = 16875560
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = j
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	c = x
	q = y
h:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(o == z) != 0 {
		goto i
	}
	r = f
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	s = r
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = N
	k = S
	l = O
	x = P
	y = Q
	n = R
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return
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
	p = ab - 272
	m.G0 = p
	c = p
	q = p + 16
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn2763(m, q, 256, f)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		F = f
		G = 0
		goto a
	}
	r = ad
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	s = ag
	goto l
m:
	A = 0
	ai = m.G1
	if ai == 2 {
		goto q
	}
	t = s
	u = 16945137
	h = c
	B = A
r:
	ar = m.G1
	if ar == 2 {
		goto s
	}
	C = A
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	w = B
v:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(C == D) != 0 {
		goto w
	}
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = 1
	aN = m.G1
	if aN == E {
		F = s
		G = E
		goto a
	}
	goto n
q:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = an
	u = ao
	h = ap
	B = aq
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
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	goto b
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = ax
	goto t
u:
	az = m.G0
	v = az - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	w = v
	goto v
w:
	m.StepsLeft = b - 1
	aB = Fn7123(m, t, u, h)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto z
	}
	goto x
y:
	m.G0 = w + 16
	goto b
o:
	m.G0 = c + 272
	goto p
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, y, z, A, B, C, d, D, E, F, G, e, l, f, n, H int32
	var I, J, K, L, N, O, g, P, t, Q, R, h, S, T, i, U int32
	var u, o, V, W, v, X, c, Y, j, Z, aa, w, x, ab, ac, ad int32
	var ae, p, q, r, af, ag, ah, ai, aj, ak, k, al, am, an int32
	s = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	l = l1
	f = l2
	n = s
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	g = s
e:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(g == t) != 0 {
		goto f
	}
	h = n
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	i = e
i:
	U = m.G1
	if i != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
	j = i
m:
	Z = m.G1
	aa = m.G1
	if aa != 0 {
		goto n
	}
	w = base.B2i32(j != h)
o:
	if w != 0 {
		goto p
	}
	x = 1
q:
	if x != 0 {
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
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = D
	l = G
	f = E
	n = F
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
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
	g = O
	goto e
f:
	m.StepsLeft = b - 1
	Q = Fn5575(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		p = e
		q = n
		r = 0
		goto a
	}
	h = Q
	goto g
h:
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	i = T
	goto i
j:
	u = U
	goto k
l:
	o = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	c = o
w:
	Y = m.G1
	if Y == 0 {
		goto x
	}
y:
	j = c
	goto m
v:
	m.StepsLeft = b - 1
	W = Fn5582(m, 16832479, 22)
	a = m.M
	b = m.StepsLeft
	v = 1
	X = m.G1
	if X == v {
		p = o
		q = h
		r = v
		goto a
	}
	c = W
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	if c == 0 {
		o = c
		goto u
	}
	goto y
n:
	w = j
	goto o
p:
	x = Z
	goto q
r:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	ad = m.G1
	if ad == 0 {
		goto B
	}
C:
	goto s
z:
	m.StepsLeft = b - 1
	Fn2733(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = j
		q = h
		r = 2
		goto a
	}
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(f+8))) = uint8(base.B2i32(l&-3 != 0))
	goto C
t:
	m.StepsLeft = b
	return 0
}
func Fn2811(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, n, o, G, H int32
	var t, aq, ar, as, at, au, av, aw, p, ax, ay, I, az, c, q, aA int32
	var r, aB, J, d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM int32
	var u, K, L, N, O, P, aN, aO, aP, aQ, aR, aS, aT, Q, aU, R int32
	var S, aV, aW, h, T, i, j, aX, aY, U, V, aZ, a0, v, W, a1 int32
	var w, x, y, a2, a3, X, a4, Y, z, A, a5, Z, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, aa, be, ab, bf, bg, bh, bi, bj, bk, f, bl, bm int32
	var bn, bo, bp, bq, ac, s, B, br, ad, bs, bt, bu, bv, bw, ae, C int32
	var bx, af, by, D, E, F, bz, bA, bB, bC, bD, bE, k, bF, bG, bH int32
	_ = a6
	l = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	n = l0
	o = l
	G = l
	H = l
	t = 256
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	p = l
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	c = G
	q = H
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	r = q
m:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(p == J) != 0 {
		goto n
	}
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	ac = o
q:
	s = ac
	B = r
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = al
	o = ap
	G = an
	H = ao
	t = am
	goto g
b:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = F
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	p = aw
	goto i
j:
	ay = m.G0
	I = ay - 16
	m.G0 = I
	az = *(*int32)(unsafe.Add(a, _consts[45]))
	c = I
	q = az
	goto k
l:
	if q != 0 {
		s = o
		B = q
		goto r
	}
	r = c + 8
	goto m
n:
	d = 0
	aC = m.G1
	if aC == 2 {
		goto y
	}
	u = r
	K = d
	L = d
	N = d
	O = d
	P = d
z:
	aN = m.G1
	if aN == 2 {
		goto A
	}
	Q = d
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	h = K
	T = L
	i = O
	j = P
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	w = h
	x = T
	y = j
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	z = x
	A = N
H:
	a5 = m.G1
	Z = 0
	if base.B2i32(a5 == Z)|base.B2i32(Q == Z) != 0 {
		goto I
	}
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
d:
	bc = m.G1
	if bc == 0 {
		goto L
	}
a:
	bd = m.G1
	if bd == 0 {
		goto M
	}
e:
	bo = m.G1
	if bo == 1 {
		D = o
		E = r
		F = 0
		goto b
	}
	goto o
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	u = aH
	K = aI
	L = aJ
	N = aM
	O = aK
	P = aL
	goto z
N:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	goto e
A:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = aT
	goto B
C:
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	S = R + 32
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	aW = *(*int32)(unsafe.Add(a, _consts[45]))
	h = aW
	T = S
	i = R
	j = aV
	goto D
E:
	if h == 0 {
		goto O
	}
	if h != j {
		v = h
		goto c
	}
	goto a
c:
	W = i + 45
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	w = v
	x = base.B2i32(a1 != 1)
	y = W
	goto F
P:
	V = U + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if j == aZ {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	v = a0
	goto c
O:
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	U = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if U != 0 {
		goto P
	}
	if j != 0 {
		v = 0
		goto c
	}
	goto a
G:
	if x != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	X = a3 + 28
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53]))) = 0
	z = Y + 88
	A = X
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn7107(m, z)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto N
	}
	goto J
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	m.StepsLeft = b - 1
	Fn5658(m, ba+80)
	a = m.M
	b = m.StepsLeft
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bb != 0 {
		goto Q
	}
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(i+32))) = w
	goto a
M:
	aa = i + 36
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = be + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	goto e
p:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = bq
	goto q
s:
	m.StepsLeft = b - 1
	Fn2733(m, n)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bs = m.G1
	if bs == ad {
		D = s
		E = B
		F = ad
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn2752(m, n, t)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		D = s
		E = B
		F = 2
		goto b
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	bw = *(*int32)(unsafe.Add(a, _consts[45]))
	if bw == 0 {
		goto R
	}
S:
	m.G0 = c + 16
	goto x
R:
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	C = ae + 36
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	af = bx - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	*(*int32)(unsafe.Add(a, uint32(c+12))) = af
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if by == 0 {
		goto T
	}
U:
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(ae+32))) = 0
	goto U
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, z, A, B, C, D, d, E, F, G, H, I, c, h, i, j int32
	var s, J, K, L, N, O, P, Q, k, R, S, e, T, t, U, u int32
	var V, W, f, X, Y, Z, v, aa, w, l, ab, n, ac, ad, ae, x int32
	var y, af, o, p, q, ag, ah, ai, aj, ak, al, g, am, an, ao int32
	r = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	h = l1
	i = l2
	j = l3
	s = r
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = r
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	e = s
g:
	T = m.G1
	if e != 0 {
		goto h
	}
	t = 1
i:
	if t != 0 {
		goto j
	}
	l = e
k:
	ab = m.G1
	if ab != 0 {
		goto l
	}
	n = c + 12
m:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
	x = l
o:
	y = x
p:
	af = m.G1
	if af == 0 {
		goto q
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
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = E
	h = I
	i = F
	j = G
	s = H
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = q
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = S & 128
	goto g
h:
	t = T
	goto i
j:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(k == u) != 0 {
		goto r
	}
	f = e
s:
	X = m.G1
	if base.B2i32(X == 0)&base.B2i32(f != -1) != 0 {
		y = f
		goto p
	}
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	w = f
u:
	l = w
	goto k
r:
	m.StepsLeft = b - 1
	V = Fn2862(m, c, h, i, j)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		o = c
		p = e
		q = 0
		goto a
	}
	f = V
	goto s
t:
	m.StepsLeft = b - 1
	Z = Fn2860(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	aa = m.G1
	if aa == v {
		o = c
		p = f
		q = v
		goto a
	}
	w = Z
	goto u
l:
	n = c
	goto m
n:
	m.StepsLeft = b - 1
	ad = Fn5194(m, n, h, i, j)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		o = n
		p = l
		q = 2
		goto a
	}
	x = ad
	goto o
q:
	m.StepsLeft = b
	return y
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, f, Q, R, S, T, g, j, k, l, U int32
	var V, W, X, Y, Z, aa, n, ab, h, o, c, t, ac, ad, ae, af int32
	var u, ag, ah, p, ai, e, aj, v, ak, al, am, an, ao, w, ap, aq int32
	var d, x, ar, as, at, au, av, aw, ax, y, ay, az, q, aA, aB, r int32
	var aC, z, A, aD, aE, B, C, aF, aG, aH, aI, aJ, aK, aL, D, aM int32
	var aN, aO, E, F, aP, G, H, aQ, aR, aS, I, J, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	g = l0
	j = l1
	k = l2
	l = l3
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	n = s
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	c = l
	t = s
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
l:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(n == u) != 0 {
		goto m
	}
	p = c
n:
	ai = m.G1
	if ai == 0 {
		H = p
		goto o
	}
	e = p
b:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	G = e
q:
	H = G
o:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
a:
	aR = m.G1
	if aR == 0 {
		goto s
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
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = Q
	j = R
	k = S
	l = T
	goto f
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = J
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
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
	n = aa
	goto h
i:
	if l != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o&31 == 27 {
		goto a
	}
	if o&2048 != 0 {
		goto a
	}
	c = h
	t = o & 1024
	goto j
k:
	if t != 0 {
		e = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = *(*int32)(unsafe.Add(a, _consts[48]))
	if ad != ae {
		e = c
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	ag = Fn5217(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = c
		J = 0
		goto c
	}
	p = ag
	goto n
p:
	v = 0
	ak = m.G1
	if ak == 2 {
		goto t
	}
	d = e
	x = v
u:
	ar = m.G1
	if ar == 2 {
		goto v
	}
	y = v
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	q = x
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	r = q
A:
	aC = m.G1
	z = 0
	if base.B2i32(aC == z)|base.B2i32(y == z) != 0 {
		goto B
	}
	B = d
C:
	C = B
D:
	aF = m.G1
	if aF == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 1
	aP = m.G1
	if aP == F {
		I = e
		J = F
		goto c
	}
	G = E
	goto q
t:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = ap
	x = aq
	goto u
F:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	E = 0
	goto d
v:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	y = ax
	goto w
x:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	q = base.B2i32(az&51200 == 2048)
	goto y
z:
	if q != 0 {
		C = d
		goto D
	}
	m.StepsLeft = b - 1
	aB = Fn4032(m, d)
	a = m.M
	b = m.StepsLeft
	r = aB
	goto A
B:
	A = 1
	m.StepsLeft = b - 1
	aD = Fn5223(m, r, d, A)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == A {
		goto F
	}
	B = aD
	goto C
E:
	E = C
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto a
s:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	m.StepsLeft = b
	return 0
}
func Fn2922(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, f, J, K, L, N, c, p, q, r, O int32
	var P, Q, R, S, T, U, s, V, W, i, t, X, j, Y, u, v int32
	var w, x, k, g, d, Z, l, aa, y, ab, ac, ad, z, n, ae, A int32
	var B, C, D, o, af, ag, ah, ai, aj, ak, h, al, am, an int32
	e = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	c = l0
	p = e
	q = e
	r = e
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	s = e
d:
	V = m.G1
	if V == 0 {
		goto e
	}
	k = p
	g = q
	d = r
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	l = k
h:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(s == y) != 0 {
		goto i
	}
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	z = g
l:
	n = z
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = J
	p = K
	q = N
	r = L
	goto b
o:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = b
	return 0
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = U
	goto d
e:
	W = m.G0
	i = W - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&32768 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = X
q:
	Y = *(*int32)(unsafe.Add(a, _consts[54]))
	u = Y + j
	v = u + 1923
	w = int32(uint32(v*-862048943)>>15) | v*1520566272 ^ u
	x = int32(uint32(w*461845907)>>21) | w*967612416
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	k = base.B2i32(j == 0)
	g = x
	d = i
	goto f
p:
	j = int32(uint32(t)>>16) & 15
	goto q
g:
	if k != 0 {
		n = g
		goto m
	}
	l = d + 12
	goto h
i:
	m.StepsLeft = b - 1
	Fn2848(m, c, 2020, l)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto o
	}
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = ad
	goto l
n:
	A = 16
	B = (int32(uint32(n)>>(uint(A)%32)) ^ n) * -2048144789
	C = (int32(uint32(B)>>13) ^ B) * -1028477387
	D = int32(uint32(C)>>(uint(A)%32)) ^ C
	m.G0 = d + 16
	o = 1
	m.StepsLeft = b
	return (D&1073741823|int32(uint32(D)>>(uint(o)%32))&1073741824)<<(uint(o)%32) | o
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, J, K, L, N, c, O, P, Q, R, S, T, g, l, t int32
	var n, o, p, U, V, W, X, Y, Z, aa, q, ab, ac, u, d, ad int32
	var v, ae, af, h, ag, ah, r, w, s, i, x, y, ai, aj, j, k int32
	var ak, al, z, am, A, an, B, ao, C, D, E, F, G, H, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	f = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	g = l0
	l = l1
	t = l2
	n = f
	o = f
	p = f
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	q = f
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	d = t
g:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(q == v) != 0 {
		goto h
	}
	h = o
i:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto j
	}
	r = base.B2i32(g <= 0)
k:
	if r != 0 {
		goto l
	}
	w = 1
m:
	if w != 0 {
		goto n
	}
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = O
	l = T
	t = P
	n = Q
	o = R
	p = S
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = H
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = b
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = aa
	goto e
f:
	ac = m.G0
	u = ac - 16
	m.G0 = u
	d = u
	goto g
h:
	m.StepsLeft = b - 1
	ae = Fn2912(m)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		C = g
		D = l
		E = n
		F = o
		G = p
		H = 0
		goto a
	}
	h = ae
	goto i
j:
	r = n
	goto k
l:
	w = ag
	goto m
n:
	s = g
	i = l
	x = r
	y = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = m.G1
	if ai == 0 {
		goto r
	}
	j = x
	k = y
s:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = j
u:
	an = m.G1
	if an == 0 {
		goto v
	}
w:
	goto o
r:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	j = d + 12
	k = d + 8
	goto s
t:
	m.StepsLeft = b - 1
	al = Fn2875(m, h, j, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	am = m.G1
	if am == z {
		C = s
		D = i
		E = j
		F = h
		G = k
		H = z
		goto a
	}
	A = al
	goto u
v:
	B = s - 1
	if B != 0 {
		s = B
		i = i + 4
		x = A
		y = k
		goto q
	}
	goto w
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, B, ar, as, at, v, R, c, au, av, aw, ax int32
	var ay, az, aA, d, aB, aC, g, S, aD, T, U, aE, aF, aG, aH, aI int32
	var C, aJ, aK, aL, w, D, V, aM, aN, aO, aP, aQ, aR, aS, W, aT int32
	var aU, E, aV, X, aW, aX, Y, aY, aZ, a0, a1, a2, a3, a4, F, a5 int32
	var a6, a7, Z, a8, G, a9, e, ba, h, bb, bc, bd, be, bf, i, bg int32
	var bh, bi, bj, bk, j, aa, ab, ac, ad, bl, bm, bn, bo, bp, bq, br int32
	var x, bs, ae, bt, bu, bv, k, l, y, z, bw, af, bx, ag, by, bz int32
	var H, bA, n, bB, bC, ah, bD, o, bE, A, I, bF, ai, bG, bH, J int32
	var bI, bJ, K, L, N, O, bK, bL, bM, bN, bO, bP, p, bQ, bR, bS int32
	var P, aj, bT, q, bU, ak, bV, bW, f, bX, bY, bZ, al, b0, b1, b2 int32
	var r, s, t, u, b3, b4, b5, b6, b7, b8, Q, b9, ca, cb int32
	_ = b0
	am = m.G1
	if am == 2 {
		goto e
	}
	v = l0
	R = l1
	c = l2
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	d = 0
h:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto i
	}
	g = base.B2i32(c == 0)
j:
	if g != 0 {
		goto k
	}
	S = 1
l:
	if S != 0 {
		goto m
	}
	e = v
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	q = g
p:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
	f = c
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 3) != 0 {
		goto s
	}
t:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 4) != 0 {
		goto u
	}
v:
	b2 = m.G1
	if b2 == 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	v = ar
	R = as
	c = at
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = u
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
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
	d = aA
	goto h
i:
	g = R
	goto j
k:
	S = aB
	goto l
m:
	aD = m.G1
	T = 0
	if base.B2i32(aD == T)|base.B2i32(d == T) != 0 {
		goto x
	}
	G = v
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	e = G
	goto n
x:
	U = 0
	aE = m.G1
	if aE == 2 {
		goto A
	}
	w = 16777330
	D = 5
	V = U
B:
	aM = m.G1
	if aM == 2 {
		goto C
	}
	W = U
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	E = V
F:
	aV = m.G1
	X = 0
	if base.B2i32(aV == X)|base.B2i32(W == X) != 0 {
		goto G
	}
	Y = w
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		r = v
		s = g
		t = c
		u = 0
		goto a
	}
	G = Z
	goto y
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	w = aJ
	D = aK
	V = aL
	goto B
J:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = w
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	Z = 0
	goto d
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	W = aS
	goto D
E:
	aU = *(*int32)(unsafe.Add(a, _consts[48]))
	E = aU
	goto F
G:
	m.StepsLeft = b - 1
	aW = Fn5245(m, E, w, D, 2)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto J
	}
	Y = aW
	goto H
I:
	Z = Y
	goto d
z:
	m.StepsLeft = b
	return G
o:
	h = 0
	bb = m.G1
	if bb == 2 {
		goto K
	}
	j = 1
	aa = h
	ab = h
	ac = h
	ad = h
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	x = h
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	k = aa
	l = ab
	y = ac
	z = ad
P:
	bw = m.G1
	if k != 0 {
		goto Q
	}
	af = 1
R:
	if af != 0 {
		goto S
	}
	n = j
T:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
	o = k
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	A = n
	I = l
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(x == 2) != 0 {
		goto Y
	}
	J = A
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = 1
	bT = m.G1
	if bT == aj {
		r = e
		s = g
		t = c
		u = aj
		goto a
	}
	q = P
	goto p
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bg
	aa = bk
	ab = bh
	ac = bi
	ad = bj
	goto L
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = O
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	P = 0
	goto b
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	x = br
	goto N
O:
	ae = j + 13
	m.StepsLeft = b - 1
	bt = Fn2670(m, ae)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	bv = *(*int32)(unsafe.Add(a, _consts[48]))
	k = base.B2i32(bt == 0)
	l = ae
	y = bu
	z = bv
	goto P
Q:
	af = bw
	goto R
S:
	bx = m.G1
	ag = 0
	if base.B2i32(bx == ag)|base.B2i32(x == ag) != 0 {
		goto ab
	}
	H = j
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	n = H
	goto T
ab:
	m.StepsLeft = b - 1
	by = Fn2662(m, y, z, 5, l)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		K = j
		L = k
		N = l
		O = 0
		goto c
	}
	H = by
	goto ac
ad:
	P = H
	goto b
U:
	m.StepsLeft = b - 1
	bC = Fn2662(m, y, z, 8197, 20)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bD = m.G1
	if bD == ah {
		K = n
		L = k
		N = l
		O = ah
		goto c
	}
	o = bC
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = n
	A = n + 1
	I = o + 12
	goto X
Y:
	ai = 1
	m.StepsLeft = b - 1
	bG = Fn2766(m, A, ai)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ai {
		K = A
		L = o
		N = I
		O = 2
		goto c
	}
	J = bG
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bJ)
	P = o
	goto b
q:
	ak = 1
	m.StepsLeft = b - 1
	bV = Fn5258(m, q, 16777338, ak)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == ak {
		r = e
		s = q
		t = c
		u = 2
		goto a
	}
	f = bV
	goto r
s:
	m.StepsLeft = b - 1
	Fn2848(m, e, 2048, f)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		r = e
		s = q
		t = f
		u = 3
		goto a
	}
	goto t
u:
	al = 1
	m.StepsLeft = b - 1
	b0 = Fn5258(m, f, 16777334, al)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == al {
		r = e
		s = q
		t = f
		u = 4
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return f
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, c, D, E, F, G, H, I, e, n, f int32
	var t, o, u, J, K, L, N, O, P, Q, i, R, S, T, j, p int32
	var U, v, V, W, g, X, k, Y, Z, aa, ab, w, ac, x, l, ad int32
	var ae, af, ag, q, r, s, ah, ai, aj, ak, al, am, d, an, ao, ap int32
	_ = ae
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	e = l0
	n = l1
	f = l2
	t = h
	o = h
	u = h
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	i = h
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	j = t
	p = u
h:
	U = m.G1
	v = 0
	if base.B2i32(U == v)|base.B2i32(i == v) != 0 {
		goto i
	}
	g = j
j:
	X = m.G1
	if X != 0 {
		goto k
	}
	k = base.B2i32(g != 10)
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
n:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	x = g
p:
	l = x
b:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
r:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 24
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = D
	n = I
	f = E
	t = F
	o = G
	u = H
	goto d
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 24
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
	i = Q
	goto f
g:
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	j = T
	p = S
	goto h
i:
	m.StepsLeft = b - 1
	V = Fn2870(m, j, e, 10)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		q = j
		r = o
		s = 0
		goto a
	}
	g = V
	goto j
k:
	k = o
	goto l
m:
	if k != 0 {
		l = g
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Z != 0 {
		goto n
	}
	l = e
	goto b
o:
	m.StepsLeft = b - 1
	ab = Fn6302(m, e)
	a = m.M
	b = m.StepsLeft
	w = 1
	ac = m.G1
	if ac == w {
		q = g
		r = k
		s = w
		goto a
	}
	x = ab
	goto p
q:
	m.StepsLeft = b - 1
	ae = Fn2883(m, p, l, n)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		q = l
		r = k
		s = 2
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return 0
}
func Fn3111(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, R, S, T, U, V, e, W, X, Y, Z, aa, ab, b, x, y int32
	var z, A, B, ac, ad, ae, af, ag, ah, ai, C, aj, ak, D, al, E int32
	var am, an, p, i, q, r, s, ao, F, G, ap, aq, ar, as, at, j int32
	var au, av, aw, ax, t, u, v, H, ay, az, aA, aB, aC, aD, aE, I int32
	var aF, aG, f, w, k, l, aH, J, K, aI, aJ, n, aK, L, aL, N int32
	var aM, aN, aO, aP, aQ, aR, o, aS, aT, aU, O, aV, h, aW, P, Q int32
	var aX, aY, aZ, a0, a1, a2, a3, g, a4, a5, a6 int32
	d = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	b = l0
	x = d
	y = d
	z = d
	A = d
	B = d
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	C = d
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	p = x
	i = y
	q = z
	r = A
	s = B
g:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(C == F) != 0 {
		goto h
	}
	h = i
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = W
	x = ab
	y = X
	z = Y
	A = Z
	B = aa
	goto c
k:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = c
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	C = ai
	goto e
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b+32)))
	D = b + 36
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = b + 40
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = am
	i = an
	q = E
	r = D
	s = ak + al
	goto g
h:
	G = 0
	ap = m.G1
	if ap == 2 {
		goto l
	}
	t = i
	u = s
	v = p
	H = G
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	I = G
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	w = u
	k = v
	l = H
q:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(I == J) != 0 {
		goto r
	}
	n = k
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		goto k
	}
	h = O
	goto i
l:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = au
	u = av
	v = aw
	H = ax
	goto m
u:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	O = 0
	goto a
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = aE
	goto o
p:
	aG = m.G0
	f = aG - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	w = f + 8
	k = f + 4
	l = f
	goto q
r:
	K = 1
	m.StepsLeft = c - 1
	aI = Fn7158(m, t, w, K, k)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == K {
		goto u
	}
	n = aI
	goto s
t:
	if n != 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = aL
w:
	m.G0 = l + 16
	O = N
	goto a
v:
	if n == 76 {
		goto x
	}
	L = n
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = L
	N = -1
	goto w
x:
	L = 8
	goto y
j:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P <= h {
		goto z
	}
	if 0 <= h {
		goto A
	}
B:
	m.StepsLeft = c
	return -1
z:
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	m.StepsLeft = c
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = P - h
	Q = b + 36
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h + aX
	*(*int32)(unsafe.Add(a, _consts[5])) = 6
	goto B
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, am, an, ao, ap, aq, g, ar, as, at, au, c, d, J, K, av int32
	var aw, ax, ay, az, aA, aB, s, aC, aD, L, t, e, aE, h, aF, aG int32
	var aH, N, O, aI, aJ, P, Q, aK, R, S, T, i, j, u, aL, U int32
	var V, aM, aN, aO, aP, aQ, v, aR, aS, aT, k, f, W, aU, aV, aW int32
	var aX, aY, aZ, a0, w, a1, l, a2, a3, n, a4, X, Y, a5, a6, x int32
	var a7, a8, o, y, z, a9, ba, Z, bb, aa, bc, ab, ac, ad, ae, bd int32
	var be, bf, bg, bh, bi, A, bj, bk, bl, af, bm, B, bn, bo, C, D int32
	var bp, bq, br, bs, bt, bu, p, bv, bw, bx, by, E, F, G, H, bz int32
	var bA, bB, bC, bD, bE, bF, bG, ag, ah, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, q, bQ, bR, bS, ai, bT, bU, aj, ak, al, bV, bW, bX, bY int32
	var bZ, b0, r, b1, b2, b3 int32
	_ = bH
	I = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	c = l0
	d = l1
	J = l2
	K = I
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	s = I
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	t = J
	e = K
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	i = c
	j = d
	u = t
n:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(s == U) != 0 {
		goto o
	}
	B = i
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	C = B
	D = j
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
b:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ar
	d = au
	J = as
	K = at
	goto h
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = al
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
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
	s = aB
	goto j
k:
	aD = m.G0
	L = aD - 16
	m.G0 = L
	t = base.B2i32(c == 0)
	e = L
	goto l
m:
	if t != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if aF&31 != 5 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
	if aG != 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(N+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	if O == aJ {
		goto v
	}
	P = O + 188
w:
	Q = P
x:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = c
	S = d
	T = aK
y:
	i = R
	j = S
	u = T
	goto n
a:
	R = c - 1
	S = d + 4
	T = h
	goto y
u:
	Q = 18595076
	goto x
v:
	P = 18595076
	goto w
o:
	V = 0
	aM = m.G1
	if aM == 2 {
		goto z
	}
	k = i
	f = j
	W = V
A:
	aU = m.G1
	if aU == 2 {
		goto B
	}
	w = V
C:
	a1 = m.G1
	if a1 != 0 {
		goto D
	}
	l = base.B2i32(0 < k)
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	n = k
G:
	a4 = m.G1
	X = 0
	if base.B2i32(a4 == X)|base.B2i32(w == X) != 0 {
		goto H
	}
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	x = n
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	o = x
	y = f
	z = l
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
	aa = o
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		aj = i
		ak = j
		al = 0
		goto c
	}
	B = af
	goto p
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = aR
	f = aS
	W = aT
	goto A
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ae
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	af = 0
	goto d
B:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = a0
	goto C
D:
	l = W
	goto E
F:
	if l != 0 {
		x = k
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	n = a3
	goto G
H:
	Y = 0
	m.StepsLeft = b - 1
	Fn2311(m, n, 16794759, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ab = n
		ac = f
		ad = l
		ae = Y
		goto e
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	o = x - 1
	y = a8
	z = f + 4
	goto M
N:
	m.StepsLeft = b - 1
	ba = Fn5158(m, o, z, y)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		ab = o
		ac = y
		ad = z
		ae = Z
		goto e
	}
	aa = ba
	goto O
P:
	af = aa
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	bo = *(*int32)(unsafe.Add(a, _consts[55]))
	C = bo
	D = e + 12
	goto r
s:
	bq = m.G1
	if bq == 2 {
		goto Q
	}
	E = u
	F = C
	G = 1
	H = D
R:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto S
	}
	ag = 0
T:
	if base.B2i32(bz == 0)|base.B2i32(ag == 0) != 0 {
		goto U
	}
V:
	bJ = m.G1
	if bJ == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = 1
	bT = m.G1
	if bT == ai {
		aj = C
		ak = D
		al = ai
		goto c
	}
	goto b
Q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = bv
	F = bw
	G = bx
	H = by
	goto R
W:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto f
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = bG
	goto T
U:
	ah = 1
	m.StepsLeft = b - 1
	bH = Fn6194(m, E, F, G, H, ah)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ah {
		goto W
	}
	goto V
t:
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
}
func Fn3278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, i, D, E, F, c, d, j, G, H, I int32
	var J, K, L, N, k, O, P, q, r, Q, s, R, S, T, l, n int32
	var e, f, U, V, W, g, o, X, Y, t, Z, u, aa, ab, ac, v int32
	var w, x, ad, ae, af, ag, ah, ai, p, aj, ak, al int32
	var am, an, ao, ap, aq int64
	_ = R
	h = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	d = l1
	j = h
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	k = h
e:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto f
	}
	q = base.B2i32(c == d)
g:
	if q != 0 {
		goto h
	}
	r = 1
i:
	if r != 0 {
		goto j
	}
k:
	ac = m.G1
	if ac == 0 {
		goto l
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
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = D
	d = E
	j = F
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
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
	k = N
	goto e
f:
	q = h
	goto g
h:
	r = O
	goto i
j:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(k == s) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
	g = d
	o = j
p:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	u = g
r:
	aa = m.G1
	if aa == 0 {
		goto s
	}
t:
	goto k
m:
	m.StepsLeft = b - 1
	R = Fn4046(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		v = d
		w = j
		x = 0
		goto a
	}
	goto n
o:
	l = 16
	n = c + l
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(d+l)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	am = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aq
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(V+l)))
	g = W
	o = n
	goto p
q:
	m.StepsLeft = b - 1
	Y = Fn4043(m, g)
	a = m.M
	b = m.StepsLeft
	t = 1
	Z = m.G1
	if Z == t {
		v = g
		w = o
		x = t
		goto a
	}
	u = Y
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = u
	goto t
l:
	m.StepsLeft = b
	return c
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, J, K, L, N, O, h, P, Q, R, S, o, i, p, q, T int32
	var U, V, W, X, Y, Z, r, aa, u, ab, ac, ad, ae, af, v, ag int32
	var ah, j, s, ai, aj, ak, al, am, an, ao, ap, w, aq, ar, x, as int32
	var at, au, av, aw, ax, ay, y, az, aA, aB, z, aC, b, aD, d, aE int32
	var e, aF, A, aG, k, f, g, B, C, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, t, aP, aQ, aR, aS, aT, aU, aV, aW, D, aX, aY, aZ, a0, a1 int32
	var a2, a3, E, a4, a5, a6, a7, a8, F, a9, ba, bb, G, H, I, bc int32
	var bd, be, bf, bg, bh, l, bi, bj, bk int32
	var bl, bm int64
	n = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	o = l0
	i = l1
	p = n
	q = n
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	r = n
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(r == u) != 0 {
		goto h
	}
	b = p
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	d = base.B2i32(b == 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	B = b
	C = d
m:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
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
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = P
	i = S
	p = Q
	q = R
	goto e
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = I
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = c
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = Z
	goto g
h:
	ab = m.G1
	if ab == 2 {
		goto s
	}
	j = i
	s = 3473
t:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto u
	}
	w = 0
v:
	if base.B2i32(ai == 0)|base.B2i32(w == 0) != 0 {
		goto w
	}
	x = j
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = m.G1
	if aC == 1 {
		G = p
		H = q
		I = 0
		goto b
	}
	b = z
	goto i
s:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = ag
	s = ah
	goto t
z:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	z = 0
	goto c
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = ap
	goto v
w:
	m.StepsLeft = c - 1
	aq = Fn6053(m, j, s, 2)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto z
	}
	x = aq
	goto x
y:
	z = x
	goto c
j:
	d = q
	goto k
l:
	if d != 0 {
		f = b
		g = d
		goto a
	}
	if b&3 != 0 {
		f = b
		g = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 5 {
		f = b
		g = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aF != 13 {
		f = b
		g = e
		goto a
	}
	A = b + 12
	if e&8192 != 0 {
		goto A
	}
	k = A
B:
	bl = *(*int64)(unsafe.Add(a, uint32(k)))
	bm = *(*int64)(unsafe.Add(a, uint32(k+5)))
	if bl^8295740900507610211|(bm^7881692365129457764) == 0 {
		goto q
	}
	f = k
	g = e
a:
	B = f
	C = g
	goto m
A:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	k = aG
	goto B
n:
	aI = m.G1
	if aI == 2 {
		goto C
	}
	t = i
D:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto E
	}
	D = 0
F:
	if base.B2i32(aP == 0)|base.B2i32(D == 0) != 0 {
		goto G
	}
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
J:
	F = 1
	a9 = m.G1
	if a9 == F {
		G = B
		H = C
		I = F
		goto b
	}
	goto o
C:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	t = aO
	goto D
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + E
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + E
	goto J
E:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	D = aW
	goto F
G:
	m.StepsLeft = c - 1
	Fn2445(m, t, 6, 10)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = c
	return o
}
func Fn3394(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, L, N, O, P, f, Q, R, S, T, U, d, v, w, x int32
	var y, V, W, X, Y, Z, aa, ab, h, ac, ad, z, ae, af, i, j int32
	var o, p, q, ag, A, ah, ai, r, aj, ak, k, al, am, an, ao, ap int32
	var aq, ar, as, c, at, au, av, aw, ax, ay, az, B, aA, l, aB, C int32
	var aC, s, aD, D, E, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN int32
	var aO, aP, G, H, aQ, I, aR, aS, n, aT, aU, aV, J, aW, t, u int32
	var aX, aY, aZ, a0, a1, a2, g, a3, a4, a5 int32
	e = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	d = l0
	v = e
	w = e
	x = e
	y = e
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	h = e
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	i = d
	j = v
	o = w
	p = x
	q = y
i:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(h == A) != 0 {
		goto j
	}
	r = i
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	k = r
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	I = k
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	n = I
q:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	J = n
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = Q
	v = U
	w = R
	x = S
	y = T
	goto e
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = u
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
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
	h = ab
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	z = d + 4
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = af
	j = d + 8
	o = ad
	p = z
	q = ae
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn3396(m, o, q, i)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		t = i
		u = 0
		goto a
	}
	r = ah
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	k = ak
	goto m
n:
	am = m.G1
	if am == 2 {
		goto u
	}
	c = k
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	B = 0
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	s = c
z:
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(B == D) != 0 {
		goto A
	}
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = 1
	aQ = m.G1
	if aQ == H {
		t = k
		u = H
		goto a
	}
	I = G
	goto o
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	c = as
	goto v
D:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + F
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = s
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + F
	G = 0
	goto c
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = az
	goto x
y:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = base.B2i32(l&31 == 27)
	if l&524288 != 0 {
		goto E
	}
	C = 1
F:
	if C == 0 {
		goto G
	}
	if l&31 == 27 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l | 524288
b:
	G = c
	goto c
G:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	s = aC
	goto z
E:
	C = aB
	goto F
A:
	E = 0
	m.StepsLeft = b - 1
	Fn2311(m, s, 16838734, E)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aS
	goto q
r:
	m.StepsLeft = b - 1
	aU = Fn6302(m, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = n
		u = 2
		goto a
	}
	J = aU
	goto s
t:
	m.StepsLeft = b
	return J
}
func Fn3408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, C, D, E, F, f, G, H, I, J, d, n, o, p, K int32
	var L, N, O, P, Q, R, g, S, w, T, U, q, V, x, y, c int32
	var h, i, W, X, j, Y, z, Z, aa, k, ab, ac, ad, ae, A, af int32
	var ag, r, s, t, u, v, ah, ai, aj, ak, al, am, l, an, ao, ap int32
	e = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	d = l0
	n = e
	o = e
	p = e
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	g = e
e:
	S = m.G1
	w = 0
	if base.B2i32(S == w)|base.B2i32(g == w) != 0 {
		goto f
	}
	q = n
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	c = q
	h = o
	i = p
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	j = d
k:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	k = j
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
q:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	A = k
s:
	af = m.G1
	if af == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = G
	n = J
	o = H
	p = I
	goto c
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	g = R
	goto e
f:
	m.StepsLeft = b - 1
	T = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		r = d
		s = n
		t = o
		u = p
		v = 0
		goto a
	}
	q = T
	goto g
h:
	x = q + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	c = x
	h = base.B2i32(y&32 == 0)
	i = y
	goto i
j:
	if h != 0 {
		k = d
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	j = X
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, j, 16934257, 0)
	a = m.M
	b = m.StepsLeft
	z = 1
	Z = m.G1
	if Z == z {
		r = j
		s = c
		t = h
		u = i
		v = z
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = i | 32
	goto q
r:
	m.StepsLeft = b - 1
	ad = Fn6302(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		r = k
		s = c
		t = h
		u = i
		v = 2
		goto a
	}
	A = ad
	goto s
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag & -33
	m.StepsLeft = b
	return A
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, f, W, X, Y, j, y, k, Z, aa, ab int32
	var ac, ad, ae, af, l, ag, ah, z, A, B, ai, n, c, d, C, aj int32
	var ak, g, al, D, am, an, o, ao, ap, aq, p, ar, as, at, au, av int32
	var q, aw, ax, E, F, ay, az, aA, aB, aC, aD, aE, r, aF, aG, aH int32
	var h, s, aI, G, aJ, aK, e, aL, aM, H, aN, aO, I, J, aP, aQ int32
	var aR, aS, aT, aU, t, aV, aW, aX, K, L, aY, N, aZ, O, P, a0 int32
	var a1, a2, a3, a4, a5, i, a6, a7, a8 int32
	var a9, u, ba, v, bb, w, Q float64
	x = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	j = l0
	y = l1
	k = l2
	u = float64(0)
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	l = x
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	n = j
	c = y
	d = k
	C = x
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	g = n
k:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(l == D) != 0 {
		goto l
	}
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	o = g
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	v = u
q:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	N = d
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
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
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*float64)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = W
	y = Y
	k = X
	u = a9
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(i)+12)) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	z = ah - 16
	m.G0 = z
	A = (k-1)&-8 + 8
	B = *(*int32)(unsafe.Add(a, uint32(j+40)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+4)))
	n = B
	c = z
	d = A
	C = base.B2i32(uint32(A) < uint32(ai))
	goto i
j:
	if C != 0 {
		o = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ak = *(*int32)(unsafe.Add(a, _consts[58]))
	g = ak
	goto k
l:
	m.StepsLeft = b - 1
	Fn2311(m, g, 16862535, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		O = g
		Q = u
		P = 0
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*float64)(unsafe.Add(a, uint32(d+ap)))
	v = ba
	goto q
r:
	p = 0
	ar = m.G1
	if ar == 2 {
		goto u
	}
	w = v
	E = p
	F = p
v:
	ay = m.G1
	if ay == 2 {
		goto w
	}
	r = p
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	h = E
	s = F
z:
	aI = m.G1
	G = 0
	if base.B2i32(aI == G)|base.B2i32(r == G) != 0 {
		goto A
	}
	e = h
B:
	aL = m.G1
	if aL == 0 {
		goto C
	}
D:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	aO = m.G1
	if aO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = 1
	aY = m.G1
	if aY == L {
		O = o
		Q = v
		P = L
		goto a
	}
	N = K
	goto s
u:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	bb = *(*float64)(unsafe.Add(a, uint32(q)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	w = bb
	E = ax
	F = aw
	goto v
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(t))) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	K = 0
	goto b
w:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = aE
	goto x
y:
	aG = *(*int32)(unsafe.Add(a, _consts[57]))
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	h = aH
	s = aG
	goto z
A:
	m.StepsLeft = b - 1
	aJ = Fn2662(m, h, s, 4, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = h
		J = 0
		goto c
	}
	e = aJ
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(e+8))) = w
	goto D
E:
	m.StepsLeft = b - 1
	Fn6011(m, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	aN = m.G1
	if aN == H {
		I = e
		J = H
		goto c
	}
	goto F
G:
	K = e
	goto b
t:
	m.G0 = c + 16
	m.StepsLeft = b
	return N
}
func Fn3696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, d, l, n, K, L, N int32
	var O, P, Q, R, e, S, v, T, U, o, V, w, x, W, c, f int32
	var g, X, y, Y, z, Z, aa, ab, A, p, ac, ad, h, ae, af, i int32
	var ag, ah, ai, B, aj, q, r, s, t, ak, al, am, an, ao, ap, u int32
	var aq, ar, as int32
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
	l = j
	n = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	e = j
e:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(e == v) != 0 {
		goto f
	}
	o = d
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	c = o
	f = l
	g = n
i:
	X = m.G1
	if c != 0 {
		goto j
	}
	y = 1
k:
	if y != 0 {
		goto l
	}
	p = c
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	h = p
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	i = h
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	B = i
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = H
	l = J
	n = I
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	e = R
	goto e
f:
	m.StepsLeft = b - 1
	T = Fn2338(m, d, 17845684)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		q = d
		r = l
		s = n
		t = 0
		goto a
	}
	o = T
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = w + 8
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	c = W
	f = x
	g = w
	goto i
j:
	y = X
	goto k
l:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa != 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	A = ab
z:
	p = A
	goto m
w:
	m.StepsLeft = b - 1
	Fn3486(m, g)
	a = m.M
	b = m.StepsLeft
	z = 1
	Z = m.G1
	if Z == z {
		q = c
		r = f
		s = g
		t = z
		goto a
	}
	goto x
y:
	A = c
	goto z
n:
	ad = *(*int32)(unsafe.Add(a, uint32(p+60)))
	h = ad
	goto o
p:
	if h != 0 {
		B = h
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	i = af
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, i, 16861121, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = i
		r = f
		s = g
		t = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b
	return B
}
func Fn3697(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, d, l, n, K, L, N int32
	var O, P, Q, R, e, S, v, T, U, o, V, w, x, W, c, f int32
	var g, X, y, Y, z, Z, aa, ab, A, h, ac, ad, p, ae, af, i int32
	var ag, ah, ai, B, aj, ak, q, r, s, t, al, am, an, ao, ap, aq int32
	var u, ar, as, at int32
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
	l = j
	n = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	e = j
e:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(e == v) != 0 {
		goto f
	}
	o = d
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	c = o
	f = l
	g = n
i:
	X = m.G1
	if c != 0 {
		goto j
	}
	y = 1
k:
	if y != 0 {
		goto l
	}
	h = c
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	p = f
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	i = h
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	B = i
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = H
	l = J
	n = I
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	e = R
	goto e
f:
	m.StepsLeft = b - 1
	T = Fn2338(m, d, 17845684)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		q = d
		r = l
		s = n
		t = 0
		goto a
	}
	o = T
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = w + 8
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	c = W
	f = w
	g = x
	goto i
j:
	y = X
	goto k
l:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa != 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	A = ab
z:
	h = A
	goto m
w:
	m.StepsLeft = b - 1
	Fn3486(m, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	Z = m.G1
	if Z == z {
		q = c
		r = f
		s = g
		t = z
		goto a
	}
	goto x
y:
	A = c
	goto z
n:
	ad = *(*int32)(unsafe.Add(a, uint32(h+60)))
	p = ad
	goto o
p:
	if p != 0 {
		B = h
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	i = af
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, i, 16861121, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = i
		r = p
		s = g
		t = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = *(*int32)(unsafe.Add(a, uint32(B+56)))
	m.StepsLeft = b
	return ak
}
func Fn3710(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, d, l, n, K, L, N int32
	var O, P, Q, R, e, S, v, T, U, o, V, w, x, W, c, f int32
	var g, X, y, Y, z, Z, aa, ab, A, h, ac, ad, p, ae, af, i int32
	var ag, ah, ai, B, aj, ak, q, r, s, t, al, am, an, ao, ap, aq int32
	var u, ar, as, at int32
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
	l = j
	n = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	e = j
e:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(e == v) != 0 {
		goto f
	}
	o = d
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	c = o
	f = l
	g = n
i:
	X = m.G1
	if c != 0 {
		goto j
	}
	y = 1
k:
	if y != 0 {
		goto l
	}
	h = c
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	p = f
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	i = h
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	B = i
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = H
	l = J
	n = I
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	e = R
	goto e
f:
	m.StepsLeft = b - 1
	T = Fn2338(m, d, 17845684)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		q = d
		r = l
		s = n
		t = 0
		goto a
	}
	o = T
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = w + 8
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	c = W
	f = w
	g = x
	goto i
j:
	y = X
	goto k
l:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa != 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	A = ab
z:
	h = A
	goto m
w:
	m.StepsLeft = b - 1
	Fn3486(m, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	Z = m.G1
	if Z == z {
		q = c
		r = f
		s = g
		t = z
		goto a
	}
	goto x
y:
	A = c
	goto z
n:
	ad = *(*int32)(unsafe.Add(a, uint32(h+60)))
	p = ad
	goto o
p:
	if p != 0 {
		B = h
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	i = af
	goto q
r:
	m.StepsLeft = b - 1
	Fn2311(m, i, 16861121, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = i
		r = p
		s = g
		t = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = *(*int32)(unsafe.Add(a, uint32(B+132)))
	m.StepsLeft = b
	return ak
}
func Fn3773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, e, T, U, V, W, q, d, B, C, X int32
	var Y, Z, aa, ab, ac, ad, f, ae, af, g, ag, c, h, r, ah, D int32
	var E, ai, aj, F, ak, G, i, j, al, am, an, s, ao, ap, aq, ar int32
	var as, k, at, au, av, aw, t, u, H, I, ax, ay, az, aA, aB, aC int32
	var aD, J, aE, aF, l, aG, v, w, x, aH, K, L, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, n, aR, aS, aT, N, aU, aV, aW, aX, aY, y int32
	var z, A, aZ, a0, a1, a2, a3, a4, o, a5, a6, a7 int32
	_, _ = aI, aW
	p = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	q = l0
	d = l1
	B = p
	C = p
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	f = p
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	c = q
	h = B
	r = C
i:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(f == D) != 0 {
		goto j
	}
	F = h
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	i = d
	j = F
m:
	al = m.G1
	if al == 0 {
		goto n
	}
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
a:
	aY = m.G1
	if aY == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = T
	d = W
	B = U
	C = V
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	m.StepsLeft = b
	return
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
	af = m.G0
	g = af - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(q)
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ag
	h = g + 15
	r = g
	goto i
j:
	E = 1
	m.StepsLeft = b - 1
	ai = Fn5258(m, c, h, E)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == E {
		y = d
		z = h
		A = 0
		goto b
	}
	F = ai
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = G
	j = base.B2i32(G == 0)
	goto m
n:
	if j != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am < 1024 {
		goto a
	}
	goto o
p:
	s = 0
	ao = m.G1
	if ao == 2 {
		goto u
	}
	t = i
	u = c
	H = s
	I = s
v:
	ax = m.G1
	if ax == 2 {
		goto w
	}
	J = s
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	v = u
	w = H
	x = I
z:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(J == K) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 1
	aU = m.G1
	if aU == N {
		y = i
		z = j
		A = N
		goto b
	}
	goto q
u:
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
	t = at
	u = au
	H = aw
	I = av
	goto v
D:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	goto c
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	J = aD
	goto x
y:
	aF = m.G0
	l = aF - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	v = aG
	w = l + 12
	x = l
	goto z
A:
	L = 1
	m.StepsLeft = b - 1
	aI = Fn6250(m, t, v, L, w)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == L {
		goto D
	}
	goto B
C:
	m.G0 = x + 16
	goto c
r:
	m.StepsLeft = b - 1
	aW = Fn5218(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		y = i
		z = j
		A = 2
		goto b
	}
	goto a
s:
	m.G0 = r + 16
	goto t
}
func Fn3787(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Z, aa, ab, ac, ad, v, ae, af, c, w, ag, ah, ai, aj, ak int32
	var al, am, d, an, x, h, ao, y, z, ap, aq, ar, as, at, A, au int32
	var av, i, B, aw, ax, ay, az, aA, aB, aC, C, aD, aE, aF, q, aG int32
	var D, aH, aI, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT, aU int32
	var j, aV, F, aW, aX, aY, aZ, a0, G, a1, a2, k, H, a3, a4, a5 int32
	var a6, a7, a8, a9, I, ba, bb, bc, r, bd, J, be, bf, bg, bh, bi int32
	var bj, bk, bl, K, bm, bn, bo, L, bp, bq, br, l, bs, bt, bu, bv int32
	var bw, bx, by, bz, n, bA, N, bB, bC, bD, bE, bF, bG, bH, bI, O int32
	var P, Q, bJ, bK, bL, bM, bN, bO, bP, R, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, o, bY, S, bZ, b0, b1, b2, b3, T, b4, b5, p, U, b6 int32
	var b7, b8, b9, ca, cb, cc, V, cd, ce, cf, s, cg, W, ch, ci, cj int32
	var ck, cl, cm, cn, co, X, cp, cq, cr, cs, ct, cu, t, cv, cw, e int32
	var f, g, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF int32
	_, _, _, _ = aH, be, bJ, ch
	u = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	c = l0
	w = u
h:
	ag = m.G1
	if ag == 2 {
		goto i
	}
	d = u
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	h = w
l:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(d == y) != 0 {
		goto m
	}
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	j = h
p:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	l = j
t:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	o = l
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	t = c
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = ae
	w = af
	goto h
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = g
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = e
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	m.StepsLeft = b
	return
i:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	d = am
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x == 0 {
		goto b
	}
	h = x
	goto l
m:
	z = 0
	ap = m.G1
	if ap == 2 {
		goto D
	}
	i = h
	B = z
E:
	aw = m.G1
	if aw == 2 {
		goto F
	}
	C = z
G:
	aD = m.G1
	if aD == 0 {
		goto H
	}
	q = B
I:
	aG = m.G1
	D = 0
	if base.B2i32(aG == D)|base.B2i32(C == D) != 0 {
		goto J
	}
c:
	aS = m.G1
	if aS == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto n
D:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = au
	B = av
	goto E
K:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto c
F:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	C = aC
	goto G
H:
	if i == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+552)))
	q = aF
	goto I
J:
	m.StepsLeft = b - 1
	aH = Fn5197(m, i, 1825, q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto K
	}
	goto c
o:
	aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = aU
	goto p
q:
	F = 0
	aW = m.G1
	if aW == 2 {
		goto L
	}
	k = j
	H = F
M:
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	I = F
O:
	ba = m.G1
	if ba == 0 {
		goto P
	}
	r = H
Q:
	bd = m.G1
	J = 0
	if base.B2i32(bd == J)|base.B2i32(I == J) != 0 {
		goto R
	}
d:
	L = 1
	bp = m.G1
	if bp == L {
		e = c
		f = j
		g = L
		goto a
	}
	goto r
L:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = a1
	H = a2
	goto M
S:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	goto d
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	I = a9
	goto O
P:
	if k == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+552)))
	r = bc
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn5197(m, k, 1825, r)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto S
	}
	goto d
s:
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = br
	goto t
u:
	bt = m.G1
	if bt == 2 {
		goto T
	}
	n = l
U:
	bA = m.G1
	N = 0
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto V
	}
	O = 0
W:
	if base.B2i32(bB == N)|base.B2i32(O == 0) != 0 {
		goto X
	}
	P = N
Y:
	if P != 0 {
		goto Z
	}
f:
	bV = m.G1
	if bV == 1 {
		e = c
		f = l
		g = 2
		goto a
	}
	goto v
aa:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + R
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + R
	goto f
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto U
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	O = bI
	goto W
X:
	P = bA | n
	goto Y
Z:
	Q = 0
	m.StepsLeft = b - 1
	bJ = Fn5197(m, n, 1826, Q)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aa
	}
	goto f
w:
	bX = *(*int32)(unsafe.Add(a, uint32(c+24)))
	o = bX
	goto x
y:
	S = 0
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	p = o
	U = S
ac:
	b6 = m.G1
	if b6 == 2 {
		goto ad
	}
	V = S
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	s = U
ag:
	cg = m.G1
	W = 0
	if base.B2i32(cg == W)|base.B2i32(V == W) != 0 {
		goto ah
	}
e:
	cs = m.G1
	if cs == 1 {
		e = c
		f = o
		g = 3
		goto a
	}
	goto z
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = b4
	U = b5
	goto ac
ai:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = s
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto e
ad:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	V = cc
	goto ae
af:
	if p == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, _consts[15]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+552)))
	s = cf
	goto ag
ah:
	m.StepsLeft = b - 1
	ch = Fn5197(m, p, 1825, s)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ai
	}
	goto e
A:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	t = cu
	goto B
C:
	m.StepsLeft = b - 1
	Fn2691(m, t)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = t
		f = o
		g = 4
		goto a
	}
	goto b
	goto b
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, k, V, W, X, c, v, f, Y, Z, aa, ab int32
	var ac, ad, ae, g, af, ag, l, ah, w, ai, n, aj, x, y, ak, al int32
	var am, an, ao, ap, aq, z, ar, as, at, au, av, aw, ax, A, ay, az int32
	var h, aA, B, o, aB, C, aC, aD, d, aE, D, aF, aG, aH, aI, aJ int32
	var aK, E, aL, aM, aN, aO, aP, F, aQ, i, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, e, a0, a1, a2, a3, a4, a5, a6, G, a7, H, j, a8 int32
	var I, J, a9, ba, K, bb, bc, bd, be, bf, bg, L, bh, bi, bj, bk int32
	var bl, N, O, bm, p, bn, bo, P, bp, q, bq, br, bs, bt, r, s int32
	var t, bu, bv, bw, bx, by, bz, u, bA, bB, bC int32
	Q = m.G1
	if Q == 2 {
		goto e
	}
	c = l0
	v = l1
	f = l2
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	g = 0
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	l = v
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
	n = l
l:
	aj = m.G1
	x = 0
	if base.B2i32(aj == x)|base.B2i32(g == x) != 0 {
		goto m
	}
	i = n
n:
	aR = m.G1
	if base.B2i32(aR == 0)&base.B2i32(c == i) != 0 {
		goto a
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	p = c
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	q = p
r:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
a:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = V
	v = W
	f = X
	goto f
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = t
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	m.StepsLeft = b
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = ae
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
	l = base.B2i32(ag == c)
	goto j
k:
	if l != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	ai = base.B2i32(w == c)
	if w == c {
		goto a
	}
	n = ai
	goto l
m:
	y = 0
	ak = m.G1
	if ak == 2 {
		goto w
	}
	z = y
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	A = y
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	h = z
B:
	aA = m.G1
	if h != 0 {
		goto C
	}
	B = 1
D:
	if B != 0 {
		goto E
	}
	D = h
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = m.G1
	if aQ == 1 {
		r = c
		s = n
		t = 0
		goto b
	}
	i = F
	goto n
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	z = aq
	goto x
H:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + E
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + E
	F = 0
	goto c
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	A = ax
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	h = az
	goto B
C:
	B = aA
	goto D
E:
	o = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	C = 0
	if base.B2i32(aB == C)|base.B2i32(A == C) != 0 {
		goto J
	}
	d = o
K:
	aE = m.G1
	if aE == 0 {
		goto L
	}
M:
	D = d
	goto F
J:
	m.StepsLeft = b - 1
	aC = Fn5582(m, 16840164, 8)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto H
	}
	d = aC
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	if d == 0 {
		o = d
		goto I
	}
	goto M
G:
	F = D
	goto c
o:
	aT = m.G1
	if aT == 2 {
		goto N
	}
	e = c
O:
	a0 = m.G1
	if a0 == 2 {
		goto P
	}
	G = 0
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	j = e
S:
	a8 = m.G1
	I = 0
	if base.B2i32(a8 == I)|base.B2i32(G == I) != 0 {
		goto T
	}
	K = j
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = 1
	bm = m.G1
	if bm == O {
		r = c
		s = i
		t = O
		goto b
	}
	p = N
	goto p
N:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	e = aZ
	goto O
W:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + L
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = j
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + L
	N = 0
	goto d
P:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto Q
R:
	if 170 < uint32(e) {
		goto X
	}
	H = e
Y:
	j = H
	goto S
X:
	H = int32(uint32(e) >> 4)
	goto Y
T:
	J = 0
	m.StepsLeft = b - 1
	a9 = Fn5573(m, j, J)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto W
	}
	K = a9
	goto U
V:
	N = K
	goto d
q:
	if p == 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	P = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	q = bp
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, q, 16801388, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		r = q
		s = i
		t = 2
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b
	return 0
}
func Fn3824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, aC, aD, aE, aF, q, aG, aH, r, s, aI, aJ, aK, aL, aM, aN int32
	var aO, t, aP, O, aQ, aR, aS, i, u, P, Q, aT, R, aU, S, T int32
	var U, aV, V, W, aW, v, aX, aY, aZ, a0, a1, w, a2, a3, X, Y int32
	var a4, a5, a6, a7, a8, a9, ba, x, bb, bc, bd, n, y, be, Z, bf int32
	var bg, j, bh, bi, aa, bj, bk, ab, ac, bl, bm, bn, bo, bp, bq, z int32
	var br, bs, bt, ad, ae, bu, af, bv, ag, bw, bx, by, bz, bA, bB, A int32
	var bC, bD, bE int32
	var bF, B, bG, c, C, ah, g, D, k, ai, d, aj, o, ak, al, am float64
	var an, ao, E, F, ap, f, G, l, aq, e, H, h, ar, as, at, au float64
	var av, I, aw, ax, ay, p, J, bH, K, az float64
	var L, N, aA int64
	aB = m.G1
	if aB == 2 {
		goto e
	}
	r = l0
	s = l1
	B = float64(0)
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	t = 0
h:
	aP = m.G1
	O = 0
	if base.B2i32(aP == O)|base.B2i32(t == O) != 0 {
		goto i
	}
	c = B
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	J = c
l:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(t == 1) != 0 {
		goto m
	}
	af = r
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aG
	s = aH
	B = bF
	goto f
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ag
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = az
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = b
	return 0
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	t = aO
	goto h
i:
	m.StepsLeft = b - 1
	bG = Fn4094(m, s)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		az = B
		ag = 0
		goto b
	}
	c = bG
	goto j
k:
	aS = m.G0
	i = aS - 16
	m.G0 = i
	u = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(u) <= 1072243195 {
		goto p
	}
	if 2146435072 <= uint32(u) {
		goto q
	}
	m.StepsLeft = b - 1
	aU = Fn7216(m, c, i)
	a = m.M
	b = m.StepsLeft
	E = *(*float64)(unsafe.Add(a, uint32(i)))
	F = *(*float64)(unsafe.Add(a, uint32(i)+8))
	S = aU & 1
	T = 0
	N = base.I64_reinterpret_f64(E)
	U = base.B2i32(uint64(N&9223372002495037440) < 4604249089280835585)
	if U == T {
		goto r
	}
	f = E
	G = F
	V = T
s:
	l = base.F64_mul(f, f)
	aq = base.F64_mul(f, l)
	e = base.F64_mul(l, l)
	H = base.F64_add(base.F64_mul(aq, float64(0.3333333333333341)), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(aq, base.F64_add(base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(l, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), G)), G))
	h = base.F64_add(f, H)
	if U == 0 {
		goto t
	}
	if S != 0 {
		goto u
	}
	ax = h
v:
	ay = ax
w:
	p = ay
a:
	m.G0 = i + 16
	J = p
	goto l
p:
	if uint32(u) < 1044381696 {
		p = c
		goto a
	}
	C = float64(0)
	P = 0
	L = base.I64_reinterpret_f64(c)
	Q = base.B2i32(uint64(L&9223372002495037440) < 4604249089280835585)
	if Q == P {
		goto x
	}
	g = c
	D = C
	R = P
y:
	k = base.F64_mul(g, g)
	ai = base.F64_mul(g, k)
	d = base.F64_mul(k, k)
	aj = base.F64_add(base.F64_mul(ai, float64(0.3333333333333341)), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(ai, base.F64_add(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), D)), D))
	o = base.F64_add(g, aj)
	if Q == 0 {
		goto z
	}
	ao = o
A:
	p = ao
	goto a
x:
	aT = base.B2i32(0 <= L)
	if 0 <= L {
		goto B
	}
	ah = base.F64_neg(C)
C:
	g = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(c)), base.F64_sub(float64(3.061616997868383e-17), ah))
	D = float64(0)
	R = aT
	goto y
B:
	ah = C
	goto C
z:
	ak = base.F64_convert_i32_s(int32(1))
	al = base.F64_add(g, base.F64_sub(aj, base.F64_div(base.F64_mul(o, o), base.F64_add(o, ak))))
	am = base.F64_sub(ak, base.F64_add(al, al))
	if R != 0 {
		goto D
	}
	an = base.F64_neg(am)
E:
	ao = an
	goto A
D:
	an = am
	goto E
q:
	p = base.F64_sub(c, c)
	goto a
r:
	aV = base.B2i32(0 <= N)
	if 0 <= N {
		goto F
	}
	ap = base.F64_neg(F)
G:
	f = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(E)), base.F64_sub(float64(3.061616997868383e-17), ap))
	G = float64(0)
	V = aV
	goto s
F:
	ap = F
	goto G
t:
	W = 1
	ar = base.F64_convert_i32_s(W - S<<(uint(W)%32))
	as = base.F64_add(f, base.F64_sub(H, base.F64_div(base.F64_mul(h, h), base.F64_add(h, ar))))
	at = base.F64_sub(ar, base.F64_add(as, as))
	if V != 0 {
		goto H
	}
	au = base.F64_neg(at)
I:
	ay = au
	goto w
H:
	au = at
	goto I
u:
	av = base.F64_div(float64(-1), h)
	aA = -4294967296
	I = base.F64_reinterpret_i64(base.I64_reinterpret_f64(av) & aA)
	aw = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h) & aA)
	ax = base.F64_add(base.F64_mul(av, base.F64_add(base.F64_mul(I, base.F64_sub(H, base.F64_sub(aw, f))), base.F64_add(base.F64_mul(I, aw), float64(1)))), I)
	goto v
m:
	v = 0
	aX = m.G1
	if aX == 2 {
		goto J
	}
	K = J
	X = v
	Y = v
K:
	a4 = m.G1
	if a4 == 2 {
		goto L
	}
	x = v
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	n = X
	y = Y
O:
	be = m.G1
	Z = 0
	if base.B2i32(be == Z)|base.B2i32(x == Z) != 0 {
		goto P
	}
	j = n
Q:
	bh = m.G1
	if bh == 0 {
		goto R
	}
S:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bu = m.G1
	if bu == ae {
		az = J
		ag = ae
		goto b
	}
	af = ad
	goto n
J:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	bH = *(*float64)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	K = bH
	X = a3
	Y = a2
	goto K
d:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*float64)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	ad = 0
	goto c
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	x = ba
	goto M
N:
	bc = *(*int32)(unsafe.Add(a, _consts[57]))
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	n = bd
	y = bc
	goto O
P:
	m.StepsLeft = b - 1
	bf = Fn2662(m, n, y, 4, 16)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ab = n
		ac = 0
		goto d
	}
	j = bf
	goto Q
R:
	*(*float64)(unsafe.Add(a, uint32(j+8))) = K
	goto S
T:
	m.StepsLeft = b - 1
	Fn6011(m, j)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bj = m.G1
	if bj == aa {
		ab = j
		ac = aa
		goto d
	}
	goto U
V:
	ad = j
	goto c
o:
	m.StepsLeft = b
	return af
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, as, at, au, av, aw, p, ax, ay, az, c, q, I, aA, aB, aC int32
	var aD, aE, aF, aG, r, aH, J, g, K, aI, s, aJ, L, N, t, aK int32
	var O, u, aL, aM, aN, aO, aP, v, aQ, aR, aS, k, e, P, aT, aU int32
	var aV, aW, aX, aY, aZ, Q, a0, a1, R, f, a2, S, a3, a4, d, a5 int32
	var T, U, a6, a7, w, V, l, x, h, y, W, X, a8, z, a9, Y int32
	var A, ba, bb, bc, bd, be, bf, B, bg, bh, bi, Z, bj, C, bk, aa int32
	var D, bl, ab, bm, bn, bo, bp, bq, ac, br, bs, i, E, bt, bu, bv int32
	var bw, bx, by, bz, F, bA, ad, bB, bC, j, bD, bE, ae, bF, G, bG int32
	var af, bH, bI, ag, ah, ai, bJ, bK, bL, bM, bN, bO, aj, bP, bQ, bR int32
	var ak, al, bS, am, an, ao, bT, ap, n, bU, aq, ar, bV, bW, bX, bY int32
	var bZ, b0, H, b1, b2, b3 int32
	o = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	c = l0
	q = l1
	I = o
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	r = o
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	g = I
	K = o
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	t = g
n:
	aK = m.G1
	O = 0
	if base.B2i32(aK == O)|base.B2i32(r == O) != 0 {
		goto o
	}
	C = t
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	D = C
r:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	am = c
t:
	an = am
	ao = D
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	ap = ao
w:
	n = ap
a:
	bU = m.G1
	if bU == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = ax
	q = ay
	I = az
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ar
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aq
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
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
	r = aG
	goto j
k:
	J = 1
	g = J
	K = base.B2i32(c&J == 0)
	goto l
m:
	if K == 0 {
		goto y
	}
	if c == 0 {
		n = g
		goto a
	}
	if c&2 != 0 {
		n = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&31 != 10 {
		n = g
		goto a
	}
	N = L & 8192
	if N == 0 {
		goto z
	}
	t = N
	goto n
y:
	s = c >> 1
	aJ = base.B2i32(0 <= s)
	if 0 <= s {
		an = s
		ao = aJ
		goto u
	}
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b
	return 2
o:
	u = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	k = c
	e = u
	P = u
B:
	aT = m.G1
	if aT == 2 {
		goto C
	}
	Q = u
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	f = P
F:
	a2 = m.G1
	S = 0
	if base.B2i32(a2 == S)|base.B2i32(Q == S) != 0 {
		goto G
	}
	d = k
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		aq = t
		ar = 0
		goto b
	}
	C = Z
	goto p
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = aQ
	e = aS
	P = aR
	goto B
J:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto c
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Q = aZ
	goto D
E:
	a1 = m.G0
	R = a1 - 16
	m.G0 = R
	f = R
	goto F
G:
	m.StepsLeft = b - 1
	a3 = Fn4075(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto J
	}
	d = a3
	goto H
I:
	if d&1 != 0 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&16384 == 0 {
		goto L
	}
	w = d + 8
	V = int32(uint32(U)>>15) & 7
M:
	l = w
	x = V<<2 + w
N:
	h = x
	y = l - x
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(l) {
		goto P
	}
	W = 4
	X = h - W
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if a8 == 0 {
		h = X
		y = y + W
		goto O
	}
P:
	if h == l {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h-4)))
	Y = base.I32_clz(a9)
	if e != 0 {
		goto R
	}
S:
	A = 0 - (y + int32(uint32(Y)>>3))
d:
	m.G0 = f + 16
	Z = A
	goto c
K:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d>>1 ^ T - T
	l = f + 12
	x = f + 16
	goto N
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	w = a6
	V = a7
	goto M
Q:
	z = 0
	if e == z {
		A = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = z
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y & 7
	goto S
q:
	aa = base.B2i32(uint32(C) <= 4)
	if aa != 0 {
		D = aa
		goto r
	}
	m.StepsLeft = b
	return 3
s:
	ab = 0
	bm = m.G1
	if bm == 2 {
		goto T
	}
	i = c
	E = ab
U:
	bt = m.G1
	if bt == 2 {
		goto V
	}
	F = ab
W:
	bA = m.G1
	ad = 0
	if base.B2i32(bA == ad)|base.B2i32(F == ad) != 0 {
		goto X
	}
	j = E
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	G = i
aa:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ab
	}
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bS = m.G1
	if bS == al {
		aq = D
		ar = al
		goto b
	}
	am = ak
	goto t
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	i = br
	E = bs
	goto U
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ai
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ak = 0
	goto e
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = bz
	goto W
X:
	m.StepsLeft = b - 1
	bB = Fn1602(m, i, 16837470)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ag = i
		ah = E
		ai = 0
		goto f
	}
	j = bB
	goto Y
Z:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bE&32 != 0 {
		goto ae
	}
	if 2147483648 < uint32(j) {
		goto af
	}
	ae = 0 - j
ag:
	ak = ae
	goto e
af:
	bF = *(*int32)(unsafe.Add(a, _consts[62]))
	G = bF
	goto aa
ae:
	ae = j
	goto ag
ab:
	m.StepsLeft = b - 1
	Fn2311(m, G, 16837447, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bH = m.G1
	if bH == af {
		ag = G
		ah = j
		ai = af
		goto f
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	ap = 0
	goto w
x:
	m.StepsLeft = b
	return n
}
func Fn3873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, h, V, W, i, j, X, Y, Z, aa, ab, ac int32
	var ad, k, ae, z, af, ag, l, f, ah, A, B, ai, aj, ak, al, am int32
	var c, an, ao, ap, aq, ar, n, o, p, q, C, as, at, au, av, aw int32
	var ax, ay, D, az, r, E, aA, F, G, s, t, aB, H, g, I, aC int32
	var aD, J, aE, aF, aG, aH, aI, aJ, aK, d, aL, aM, aN, K, aO, e int32
	var aP, aQ, L, aR, aS, N, O, aT, aU, aV, aW, aX, aY, u, aZ, a0 int32
	var a1 int32
	var a2, P, v, w, x, y float64
	Q = m.G1
	if Q == 2 {
		goto d
	}
	i = l0
	j = l1
	P = float64(0)
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	k = 0
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	l = i
	f = j
	y = P
i:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(k == A) != 0 {
		goto j
	}
	e = f
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
m:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	aS = m.G1
	if aS == 0 {
		goto p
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = V
	j = W
	P = a2
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = y
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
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
	k = ad
	goto g
h:
	z = 8
	v = *(*float64)(unsafe.Add(a, uint32(i+z)))
	w = *(*float64)(unsafe.Add(a, uint32(j+z)))
	if base.F64_ne(w, float64(0)) != 0 {
		goto q
	}
	if base.F64_eq(v, float64(0)) != 0 {
		x = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	x = base.F64_mul(base.F64_mul(v, base.F64_copysign(float64(1), w)), math.Float64frombits(uint64(0x7ff0000000000000)))
b:
	af = *(*int32)(unsafe.Add(a, _consts[57]))
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	l = ag
	f = af
	y = x
	goto i
q:
	x = base.F64_div(v, w)
	goto b
j:
	B = 0
	ai = m.G1
	if ai == 2 {
		goto r
	}
	n = l
	o = f
	p = 4
	q = 16
	C = B
s:
	as = m.G1
	if as == 2 {
		goto t
	}
	D = B
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	s = n
	t = C
w:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(D == H) != 0 {
		goto x
	}
	J = s
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = m.G1
	if aO == 1 {
		N = f
		O = 0
		goto a
	}
	e = K
	goto k
r:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = an
	o = ao
	p = ap
	q = aq
	C = ar
	goto s
A:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	K = 0
	goto c
t:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto u
v:
	r = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if r != 0 {
		goto B
	}
	F = r
	G = 0
C:
	s = F
	t = G
	goto w
B:
	E = r + 12
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	G = aA
	goto C
x:
	g = 0
	I = 1
	m.StepsLeft = b - 1
	aC = Fn2660(m, t, o, p, g, g, g, I, q)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == I {
		goto A
	}
	J = aC
	goto y
z:
	K = J
	goto c
l:
	*(*float64)(unsafe.Add(a, uint32(e+8))) = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn6011(m, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	aR = m.G1
	if aR == L {
		N = e
		O = L
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return e
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, an, ao, ap, aq, ar, t, as, at, au, f, c, E, av, aw, ax int32
	var ay, az, aA, aB, u, aC, v, aD, aE, F, G, aF, p, aG, H, I int32
	var aH, aI, aJ, aK, aL, g, aM, aN, aO, h, w, J, aP, aQ, aR, aS int32
	var aT, aU, aV, x, aW, aX, K, y, i, aY, L, N, O, P, Q, R int32
	var z, aZ, S, a0, a1, q, a2, a3, T, a4, j, a5, U, V, e, a6 int32
	var W, X, a7, a8, a9, ba, bb, bc, k, bd, be, bf, Y, bg, r, bh int32
	var l, Z, bi, aa, bj, ab, ac, n, o, bk, bl, ad, bm, ae, af, bn int32
	var ag, ah, ai, bo, bp, bq, br, bs, bt, A, bu, bv, bw int32
	var aj, bx, by, ak, al, B, d, bz, am, bA, C, s, bB, bC float64
	D = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	f = l0
	c = l1
	E = D
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	u = D
i:
	aC = m.G1
	if aC != 0 {
		goto j
	}
	v = c & 1
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	p = v
m:
	aG = m.G1
	H = 0
	if base.B2i32(aG == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	r = c
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	l = r
	Z = p
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	n = l
	o = Z
b:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	ae = o
t:
	af = ae
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = as
	c = au
	E = at
	goto g
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ah
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	u = aB
	goto i
j:
	v = E
	goto k
l:
	if v == 0 {
		goto w
	}
x:
	p = 0
	goto m
w:
	aE = base.B2i32(c == 0)
	if c == 0 {
		n = c
		o = aE
		goto b
	}
	F = c & 2
	if F != 0 {
		n = c
		o = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(G&31 != 10)
	if G&31 != 10 {
		l = c
		Z = aF
		goto q
	}
	goto x
n:
	I = 0
	aj = float64(0)
	aH = m.G1
	if aH == 2 {
		goto y
	}
	h = c
	w = f
	J = I
	ak = aj
	al = aj
z:
	aP = m.G1
	if aP == 2 {
		goto A
	}
	x = I
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	y = w
	i = J
	d = ak
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	z = y
	C = d
	s = al
F:
	aZ = m.G1
	S = 0
	if base.B2i32(aZ == S)|base.B2i32(x == S) != 0 {
		goto G
	}
	q = z
H:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(x == 1) != 0 {
		goto I
	}
	j = q
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	V = j
L:
	e = V
a:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		ag = c
		ah = p
		ai = 0
		goto c
	}
	r = Y
	goto o
y:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+8))
	by = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aM
	w = aO
	J = aN
	ak = bx
	al = by
	goto z
e:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 28
	Y = 0
	goto d
A:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = aV
	goto B
C:
	aX = m.G0
	K = aX - 16
	m.G0 = K
	B = *(*float64)(unsafe.Add(a, uint32(w+8)))
	y = base.F64_eq(B, B)
	i = K
	d = B
	goto D
E:
	if y == 0 {
		goto N
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bz = Fn7237(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = base.B2i32(h&1 == N)
	if O == N {
		goto P
	}
	bA = *(*float64)(unsafe.Add(a, uint32(i)+8))
	z = O
	C = bA
	s = bz
	goto F
N:
	e = 2
	goto a
O:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	L = 3
R:
	e = L
	goto a
Q:
	L = -1
	goto R
P:
	P = 1
	am = base.F64_convert_i32_s(h >> (uint(P) % 32))
	if base.F64_gt(am, d) != 0 {
		goto S
	}
	Q = P
T:
	if base.F64_gt(d, am) != 0 {
		goto U
	}
	R = Q
V:
	e = R
	goto a
S:
	Q = 3
	goto T
U:
	R = -1
	goto V
G:
	m.StepsLeft = b - 1
	a0 = Fn1604(m, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		W = z
		X = 0
		goto e
	}
	q = a0
	goto H
I:
	m.StepsLeft = b - 1
	a3 = Fn1609(m, h, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	a4 = m.G1
	if a4 == T {
		W = q
		X = T
		goto e
	}
	j = a3
	goto J
K:
	if base.F64_eq(s, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto W
	}
	U = -1
X:
	V = U
	goto L
W:
	U = 3
	goto X
M:
	m.G0 = i + 16
	Y = e
	goto d
p:
	if r&1 == 0 {
		af = p
		goto u
	}
	m.StepsLeft = b
	return r >> 31 & 6
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	bj = base.B2i32(aa&31 != 4)
	if aa&31 != 4 {
		n = l
		o = bj
		goto b
	}
	ab = 8
	bB = *(*float64)(unsafe.Add(a, uint32(f+ab)))
	bC = *(*float64)(unsafe.Add(a, uint32(l+ab)))
	if base.F64_gt(bB, bC) != 0 {
		goto Y
	}
	ac = 0
Z:
	m.StepsLeft = b
	return ac
Y:
	ac = 6
	goto Z
s:
	m.StepsLeft = b - 1
	bl = Fn3866(m, f, n, 62)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		ag = n
		ah = o
		ai = ad
		goto c
	}
	ae = bl
	goto t
v:
	m.StepsLeft = b
	return af
}
func Fn3900(m *base.Module, l0 float64, l1 float64, l2 float64, l3 int32) float64 {
	var i, j, k, l, f, b, n, c, g, o, p, q, r, d, h, s float64
	var t, u, a, e float64
	var v int32
	if base.F64_eq(l2, float64(0)) != 0 {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	i = base.F64_abs(l2)
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	j = float64(0.5)
	k = base.F64_sub(l1, l0)
	l = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(l0), base.F64_abs(l1)), base.F64_abs(k)), i), float64(2.220446049250313e-16))
	if base.F64_gt(l, j) != 0 {
		goto d
	}
	f = l
e:
	b = base.F64_div(k, l2)
	if l3 != 0 {
		goto f
	}
	r = float64(0)
	if base.F64_lt(b, r) != 0 {
		e = r
		goto b
	}
	d = base.F64_floor(base.F64_add(b, f))
	h = base.F64_add(d, float64(1))
	s = base.F64_add(base.F64_mul(h, l2), l0)
	if base.F64_lt(l0, l1) != 0 {
		goto g
	}
	if base.F64_le(l1, s) != 0 {
		goto h
	}
	t = d
i:
	if base.F64_gt(l0, l1) != 0 {
		goto j
	}
	u = d
k:
	a = u
a:
	e = base.F64_add(a, float64(1))
b:
	return e
c:
	if base.F64_gt(l2, float64(0)) != 0 {
		goto l
	}
	v = base.F64_ge(l0, l1)
m:
	return base.F64_convert_i32_u(v)
l:
	v = base.F64_le(l0, l1)
	goto m
d:
	f = j
	goto e
f:
	n = float64(0)
	if base.F64_le(b, n) != 0 {
		e = n
		goto b
	}
	if base.F64_lt(b, float64(1)) != 0 {
		goto n
	}
	c = base.F64_floor(base.F64_sub(b, f))
o:
	g = base.F64_add(c, float64(1))
	o = base.F64_add(base.F64_mul(g, l2), l0)
	if base.F64_lt(l0, l1) != 0 {
		goto p
	}
	if base.F64_lt(l1, o) != 0 {
		goto q
	}
	p = c
r:
	if base.F64_gt(l0, l1) != 0 {
		goto s
	}
	q = c
t:
	a = q
	goto a
n:
	c = float64(0)
	goto o
p:
	if base.F64_gt(l1, o) == 0 {
		a = c
		goto a
	}
	a = g
	goto a
q:
	p = g
	goto r
s:
	q = p
	goto t
g:
	if base.F64_ge(l1, s) == 0 {
		a = d
		goto a
	}
	a = h
	goto a
h:
	t = h
	goto i
j:
	u = t
	goto k
}
func Fn3918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, V, W, X, Y, Z, g, aa, ab, ac, c, h, H, ad, ae, af int32
	var ag, ah, ai, aj, i, ak, s, al, j, am, k, an, I, ao, ap, aq int32
	var ar, l, n, as, J, at, au, av, aw, ax, d, ay, az, aA, aB, aC int32
	var t, u, v, w, K, aD, aE, aF, aG, aH, aI, aJ, L, aK, x, N int32
	var aL, O, P, y, z, aM, Q, o, R, aN, aO, S, aP, aQ, aR, aS int32
	var aT, aU, aV, e, aW, aX, aY, T, U, aZ, f, a0, a1, a2, p, a3 int32
	var A, B, C, D, a4, a5, a6, a7, a8, a9, q, ba, bb, bc int32
	var bd, E, be, r, F float64
	G = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	h = l1
	H = G
	E = float64(0)
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	i = G
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	s = c & 1
i:
	al = m.G1
	if s|al == 0 {
		goto j
	}
	k = s
k:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(i == I) != 0 {
		goto l
	}
	r = E
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	l = c
	n = h
o:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	f = k
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	p = f
a:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*float64)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aa
	h = ac
	H = ab
	E = bd
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = D
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = F
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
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
	i = aj
	goto g
h:
	s = H
	goto i
j:
	j = 2
	if c == 0 {
		p = j
		goto a
	}
	if c&2 != 0 {
		p = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 10 {
		p = j
		goto a
	}
	k = j
	goto k
l:
	m.StepsLeft = b - 1
	be = Fn3916(m, c, h)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		A = c
		B = h
		C = k
		F = E
		D = 0
		goto b
	}
	r = be
	goto m
n:
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	l = ar
	n = aq
	goto o
p:
	J = 0
	at = m.G1
	if at == 2 {
		goto w
	}
	t = l
	u = n
	v = 4
	w = 16
	K = J
x:
	aD = m.G1
	if aD == 2 {
		goto y
	}
	L = J
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	y = t
	z = K
B:
	aM = m.G1
	Q = 0
	if base.B2i32(aM == Q)|base.B2i32(L == Q) != 0 {
		goto C
	}
	S = y
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aZ = m.G1
	if aZ == U {
		A = l
		B = n
		C = k
		F = r
		D = U
		goto b
	}
	f = T
	goto q
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = ay
	u = az
	v = aA
	w = aB
	K = aC
	goto x
F:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	T = 0
	goto c
y:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	L = aJ
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if x != 0 {
		goto G
	}
	O = x
	P = 0
H:
	y = O
	z = P
	goto B
G:
	N = x + 12
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	P = aL
	goto H
C:
	o = 0
	R = 1
	m.StepsLeft = b - 1
	aN = Fn2660(m, z, u, v, o, o, o, R, w)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == R {
		goto F
	}
	S = aN
	goto D
E:
	T = S
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(f+8))) = r
	goto s
t:
	m.StepsLeft = b - 1
	Fn6011(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = l
		B = n
		C = f
		F = r
		D = 2
		goto b
	}
	goto u
v:
	m.StepsLeft = b
	return p
}
func Fn3921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, R, S, T, U, V, i, W, X, Y, Z, d, e, D, E, aa int32
	var ab, ac, ad, ae, af, ag, j, ah, ai, f, c, k, aj, F, G, ak int32
	var al, am, an, ao, g, ap, aq, ar, as, at, l, r, n, s, t, au int32
	var av, aw, ax, ay, az, aA, u, aB, H, aC, aD, v, aE, aF, w, aG int32
	var aH, I, aI, J, aJ, K, L, N, aK, aL, aM, aN, aO, aP, h, aQ int32
	var aR, aS, O, aT, x, aU, o, aV, y, aW, aX, z, aY, aZ, P, a0 int32
	var a1, Q, a2, A, B, C, a3, a4, a5, a6, a7, a8, p, a9, ba, bb int32
	q = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	d = l0
	e = l1
	D = q
	E = q
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	j = q
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	c = D
	k = E
i:
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(j == F) != 0 {
		goto j
	}
	x = k
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	o = x
m:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	z = e
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
	Q = d
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = W
	e = Z
	D = X
	E = Y
	goto e
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = C
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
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
	ai = m.G0
	f = ai - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3569
	c = f
	k = f + 24
	goto i
j:
	G = 0
	ak = m.G1
	if ak == 2 {
		goto u
	}
	l = 2511
	r = e
	n = d
	s = k
	t = G
v:
	au = m.G1
	if au == 2 {
		goto w
	}
	u = G
x:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(u == H) != 0 {
		goto y
	}
	v = n
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	w = t
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(u == 1) != 0 {
		goto C
	}
	J = l
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		A = e
		B = k
		C = 0
		goto a
	}
	x = O
	goto k
u:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = ap
	r = at
	n = aq
	s = ar
	t = as
	goto v
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = N
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	O = 0
	goto b
w:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	u = aA
	goto x
y:
	m.StepsLeft = b - 1
	aC = Fn2681(m, n)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		K = n
		L = t
		N = 0
		goto c
	}
	v = aC
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn2460(m)
	a = m.M
	b = m.StepsLeft
	w = aF
	goto B
C:
	m.StepsLeft = b - 1
	aH = Fn5687(m, l, r, v, s, 0, w)
	a = m.M
	b = m.StepsLeft
	I = 1
	aI = m.G1
	if aI == I {
		K = v
		L = w
		N = I
		goto c
	}
	J = aH
	goto D
E:
	O = J
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	o = c + 16
	goto m
n:
	y = 1
	m.StepsLeft = b - 1
	aW = Fn6295(m, e, 42, y, o)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == y {
		A = e
		B = o
		C = y
		goto a
	}
	z = aW
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto q
r:
	P = 1
	m.StepsLeft = b - 1
	a0 = Fn6295(m, d, 45, P, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == P {
		A = z
		B = o
		C = 2
		goto a
	}
	Q = a0
	goto s
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return Q
}
func Fn3937(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ak, al, am, an, ao, o, ap, aq, ar, d, D, p, as, at, au int32
	var av, aw, ax, ay, q, az, i, aA, E, r, F, G, s, t, aB, H int32
	var u, aC, aD, aE, aF, aG, v, aH, aI, aJ, h, I, J, aK, aL, aM int32
	var aN, aO, aP, aQ, w, aR, aS, aT, j, x, aU, K, aV, aW, c, aX int32
	var aY, aZ, L, a0, a1, N, O, y, P, a2, Q, R, S, T, a3, a4 int32
	var a5, a6, a7, a8, z, a9, ba, bb, U, bc, A, bd, e, V, be, f int32
	var B, bf, bg, bh, W, bi, bj, bk, bl, bm, bn, bo, g, bp, bq, br int32
	var bs, bt, bu, bv, X, bw, bx, by, Y, Z, bz, aa, bA, bB, k, bC int32
	var bD, ab, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, bO, ad, ae int32
	var bP, af, l, bQ, ag, ah, ai, aj, bR, bS, bT, bU, bV, bW, C, bX int32
	var bY, bZ int32
	n = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = l0
	D = n
	p = n
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	q = n
i:
	az = m.G1
	if az != 0 {
		goto j
	}
	i = base.B2i32(d&1 == 0)
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	s = d
	t = i
m:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(q == H) != 0 {
		goto n
	}
	A = s
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	e = A
	V = t
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	f = V
	B = p
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	af = f
w:
	l = af
a:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ap
	D = ar
	p = aq
	goto g
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aj
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ai
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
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
	q = ay
	goto i
j:
	i = D
	goto k
l:
	if i != 0 {
		e = d
		V = i
		goto q
	}
	E = d >> 31
	r = d>>1 ^ E - E
	F = base.B2i32(1073741823 < uint32(r))
	if F != 0 {
		s = r
		t = F
		goto m
	}
	G = 1
	m.StepsLeft = b
	return r<<(uint(G)%32) | G
n:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto y
	}
	h = 1073741824
	I = u
	J = u
z:
	aK = m.G1
	if aK == 2 {
		goto A
	}
	w = u
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	j = I
	x = J
D:
	aU = m.G1
	K = 0
	if base.B2i32(aU == K)|base.B2i32(w == K) != 0 {
		goto E
	}
	c = j
F:
	aX = m.G1
	if aX == 0 {
		goto G
	}
H:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(w == 1) != 0 {
		goto I
	}
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		ag = s
		ah = t
		ai = p
		aj = 0
		goto b
	}
	A = U
	goto o
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = aH
	I = aJ
	J = aI
	goto z
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	U = 0
	goto c
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	w = aQ
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aT
	x = aS
	goto D
E:
	m.StepsLeft = b - 1
	aV = Fn2662(m, j, x, 10, 20)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		S = j
		T = 0
		goto d
	}
	c = aV
	goto F
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY&-253953 | 57344
	goto H
I:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	a0 = m.G1
	if a0 == L {
		S = c
		T = L
		goto d
	}
	goto J
K:
	N = h >> 31
	O = N ^ h - N
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&16384 != 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	Q = y
	R = 1
M:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	if h < 0 {
		goto N
	}
O:
	U = c
	goto c
L:
	P = y&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	R = O
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q & -8193
	goto O
p:
	m.StepsLeft = b
	return A
r:
	f = 2
	B = base.B2i32(e == 0)
	goto s
t:
	if B != 0 {
		l = f
		goto a
	}
	if e&2 != 0 {
		l = f
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg&31 != 10 {
		l = f
		goto a
	}
	goto u
v:
	W = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	g = e
Q:
	bp = m.G1
	if bp == 2 {
		goto R
	}
	X = W
S:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto T
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Y = by & 32
U:
	if Y != 0 {
		goto V
	}
	Z = 1
W:
	if Z != 0 {
		goto X
	}
	ab = g
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = 1
	bP = m.G1
	if bP == ae {
		ag = e
		ah = f
		ai = B
		aj = ae
		goto b
	}
	af = ad
	goto w
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	g = bo
	goto Q
aa:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + ac
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = g
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ac
	ad = 0
	goto e
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	X = bv
	goto S
T:
	Y = W
	goto U
V:
	Z = bw
	goto W
X:
	bz = m.G1
	aa = 0
	if base.B2i32(bz == aa)|base.B2i32(X == aa) != 0 {
		goto ab
	}
	k = g
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
ae:
	ab = k
	goto Y
ab:
	m.StepsLeft = b - 1
	bA = Fn1572(m, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto aa
	}
	k = bA
	goto ac
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bD | 8192
	goto ae
Z:
	ad = ab
	goto e
x:
	m.StepsLeft = b
	return l
}
func Fn3984(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, an, ao, ap, aq, ar, s, as, at, au, f, c, F, av, aw, ax int32
	var ay, az, aA, aB, t, aC, u, aD, aE, G, aF, v, o, aG, H, I int32
	var aH, aI, aJ, aK, aL, g, aM, aN, aO, h, w, J, aP, aQ, aR, aS int32
	var aT, aU, aV, x, aW, aX, K, y, i, aY, L, N, O, P, Q, R int32
	var z, aZ, S, a0, a1, p, a2, a3, T, a4, j, a5, U, V, e, a6 int32
	var W, X, a7, a8, a9, ba, bb, bc, k, bd, be, bf, Y, bg, q, bh int32
	var Z, A, aa, bi, ab, ac, l, n, bj, bk, ad, bl, ae, af, bm, ag int32
	var ah, ai, bn, bo, bp, bq, br, bs, B, bt, bu, bv int32
	var aj, bw, bx, ak, al, C, d, by, am, bz, D, r, bA, bB float64
	E = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	f = l0
	c = l1
	F = E
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	t = E
i:
	aC = m.G1
	if aC != 0 {
		goto j
	}
	u = c & 1
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	o = u
m:
	aG = m.G1
	H = 0
	if base.B2i32(aG == H)|base.B2i32(t == H) != 0 {
		goto n
	}
	q = c
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	A = q
	aa = o
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	l = A
	n = aa
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	ae = n
t:
	af = ae
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = as
	c = au
	F = at
	goto g
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ah
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = aB
	goto i
j:
	u = F
	goto k
l:
	if u != 0 {
		goto w
	}
	aE = base.B2i32(c == 0)
	if c == 0 {
		l = c
		n = aE
		goto b
	}
	G = c & 2
	if G != 0 {
		l = c
		n = G
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aF&31 - 4
	switch v {
	case 0:
		A = c
		aa = v
		goto q
	default:
		l = c
		n = v
		goto b
	case 6:
	}
w:
	o = 0
	goto m
n:
	I = 0
	aj = float64(0)
	aH = m.G1
	if aH == 2 {
		goto x
	}
	h = c
	w = f
	J = I
	ak = aj
	al = aj
y:
	aP = m.G1
	if aP == 2 {
		goto z
	}
	x = I
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	y = w
	i = J
	d = ak
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	z = y
	D = d
	r = al
E:
	aZ = m.G1
	S = 0
	if base.B2i32(aZ == S)|base.B2i32(x == S) != 0 {
		goto F
	}
	p = z
G:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(x == 1) != 0 {
		goto H
	}
	j = p
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	V = j
K:
	e = V
a:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		ag = c
		ah = o
		ai = 0
		goto c
	}
	q = Y
	goto o
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aM
	w = aO
	J = aN
	ak = bw
	al = bx
	goto y
e:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 28
	Y = 0
	goto d
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	x = aV
	goto A
B:
	aX = m.G0
	K = aX - 16
	m.G0 = K
	C = *(*float64)(unsafe.Add(a, uint32(w+8)))
	y = base.F64_eq(C, C)
	i = K
	d = C
	goto C
D:
	if y == 0 {
		goto M
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	by = Fn7237(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = base.B2i32(h&1 == N)
	if O == N {
		goto O
	}
	bz = *(*float64)(unsafe.Add(a, uint32(i)+8))
	z = O
	D = bz
	r = by
	goto E
M:
	e = 2
	goto a
N:
	if base.F64_gt(d, float64(0)) != 0 {
		goto P
	}
	L = 3
Q:
	e = L
	goto a
P:
	L = -1
	goto Q
O:
	P = 1
	am = base.F64_convert_i32_s(h >> (uint(P) % 32))
	if base.F64_gt(am, d) != 0 {
		goto R
	}
	Q = P
S:
	if base.F64_gt(d, am) != 0 {
		goto T
	}
	R = Q
U:
	e = R
	goto a
R:
	Q = 3
	goto S
T:
	R = -1
	goto U
F:
	m.StepsLeft = b - 1
	a0 = Fn1604(m, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		W = z
		X = 0
		goto e
	}
	p = a0
	goto G
H:
	m.StepsLeft = b - 1
	a3 = Fn1609(m, h, p)
	a = m.M
	b = m.StepsLeft
	T = 1
	a4 = m.G1
	if a4 == T {
		W = p
		X = T
		goto e
	}
	j = a3
	goto I
J:
	if base.F64_eq(r, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(r, float64(0)) != 0 {
		goto V
	}
	U = -1
W:
	V = U
	goto K
V:
	U = 3
	goto W
L:
	m.G0 = i + 16
	Y = e
	goto d
p:
	if q&1 == 0 {
		af = o
		goto u
	}
	if q <= 1 {
		goto X
	}
	Z = 0
Y:
	m.StepsLeft = b
	return Z
X:
	Z = 6
	goto Y
r:
	ab = 8
	bA = *(*float64)(unsafe.Add(a, uint32(f+ab)))
	bB = *(*float64)(unsafe.Add(a, uint32(A+ab)))
	if base.F64_ge(bA, bB) != 0 {
		goto Z
	}
	ac = 0
aa:
	m.StepsLeft = b
	return ac
Z:
	ac = 6
	goto aa
s:
	m.StepsLeft = b - 1
	bk = Fn3866(m, f, l, 139)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bl = m.G1
	if bl == ad {
		ag = l
		ah = n
		ai = ad
		goto c
	}
	ae = bk
	goto t
v:
	m.StepsLeft = b
	return af
}
func Fn3985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ao, ap, aq, ar, as, t, at, au, av, f, c, E, aw, ax, ay int32
	var az, aA, aB, aC, u, aD, v, aE, aF, F, G, aG, p, aH, H, I int32
	var aI, aJ, aK, aL, aM, g, aN, aO, aP, h, w, J, aQ, aR, aS, aT int32
	var aU, aV, aW, x, aX, aY, K, y, i, aZ, L, N, O, P, Q, R int32
	var z, a0, S, a1, a2, q, a3, a4, T, a5, j, a6, U, V, e, a7 int32
	var W, X, a8, a9, ba, bb, bc, bd, k, be, bf, bg, Y, bh, r, bi int32
	var Z, l, aa, bj, ab, bk, ac, ad, n, o, bl, bm, ae, bn, af, ag int32
	var bo, ah, ai, aj, bp, bq, br, bs, bt, bu, A, bv, bw, bx int32
	var ak, by, bz, al, am, B, d, bA, an, bB, C, s, bC, bD float64
	D = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	f = l0
	c = l1
	E = D
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	u = D
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	v = c & 1
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	p = v
m:
	aH = m.G1
	H = 0
	if base.B2i32(aH == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	r = c
o:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	l = r
	aa = p
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	n = l
	o = aa
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	af = o
t:
	ag = af
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = at
	c = av
	E = au
	goto g
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ai
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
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
	u = aC
	goto i
j:
	v = E
	goto k
l:
	if v == 0 {
		goto w
	}
x:
	p = 0
	goto m
w:
	aF = base.B2i32(c == 0)
	if c == 0 {
		n = c
		o = aF
		goto b
	}
	F = c & 2
	if F != 0 {
		n = c
		o = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = base.B2i32(G&31 != 10)
	if G&31 != 10 {
		l = c
		aa = aG
		goto q
	}
	goto x
n:
	I = 0
	ak = float64(0)
	aI = m.G1
	if aI == 2 {
		goto y
	}
	h = c
	w = f
	J = I
	al = ak
	am = ak
z:
	aQ = m.G1
	if aQ == 2 {
		goto A
	}
	x = I
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	y = w
	i = J
	d = al
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	z = y
	C = d
	s = am
F:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(x == S) != 0 {
		goto G
	}
	q = z
H:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(x == 1) != 0 {
		goto I
	}
	j = q
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	V = j
L:
	e = V
a:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		ah = c
		ai = p
		aj = 0
		goto c
	}
	r = Y
	goto o
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bz = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aN
	w = aP
	J = aO
	al = by
	am = bz
	goto z
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = X
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 28
	Y = 0
	goto d
A:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	x = aW
	goto B
C:
	aY = m.G0
	K = aY - 16
	m.G0 = K
	B = *(*float64)(unsafe.Add(a, uint32(w+8)))
	y = base.F64_eq(B, B)
	i = K
	d = B
	goto D
E:
	if y == 0 {
		goto N
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bA = Fn7237(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = base.B2i32(h&1 == N)
	if O == N {
		goto P
	}
	bB = *(*float64)(unsafe.Add(a, uint32(i)+8))
	z = O
	C = bB
	s = bA
	goto F
N:
	e = 2
	goto a
O:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	L = 3
R:
	e = L
	goto a
Q:
	L = -1
	goto R
P:
	P = 1
	an = base.F64_convert_i32_s(h >> (uint(P) % 32))
	if base.F64_gt(an, d) != 0 {
		goto S
	}
	Q = P
T:
	if base.F64_gt(d, an) != 0 {
		goto U
	}
	R = Q
V:
	e = R
	goto a
S:
	Q = 3
	goto T
U:
	R = -1
	goto V
G:
	m.StepsLeft = b - 1
	a1 = Fn1604(m, C)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		W = z
		X = 0
		goto e
	}
	q = a1
	goto H
I:
	m.StepsLeft = b - 1
	a4 = Fn1609(m, h, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	a5 = m.G1
	if a5 == T {
		W = q
		X = T
		goto e
	}
	j = a4
	goto J
K:
	if base.F64_eq(s, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto W
	}
	U = -1
X:
	V = U
	goto L
W:
	U = 3
	goto X
M:
	m.G0 = i + 16
	Y = e
	goto d
p:
	if r&1 == 0 {
		ag = p
		goto u
	}
	if 1 < r {
		goto Y
	}
	Z = 0
Z:
	m.StepsLeft = b
	return Z
Y:
	Z = 6
	goto Z
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = base.B2i32(ab&31 != 4)
	if ab&31 != 4 {
		n = l
		o = bk
		goto b
	}
	ac = 8
	bC = *(*float64)(unsafe.Add(a, uint32(f+ac)))
	bD = *(*float64)(unsafe.Add(a, uint32(l+ac)))
	if base.F64_lt(bC, bD) != 0 {
		goto aa
	}
	ad = 0
ab:
	m.StepsLeft = b
	return ad
aa:
	ad = 6
	goto ab
s:
	m.StepsLeft = b - 1
	bm = Fn3866(m, f, n, 60)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bn = m.G1
	if bn == ae {
		ah = n
		ai = o
		aj = ae
		goto c
	}
	af = bm
	goto t
v:
	m.StepsLeft = b
	return ag
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ap, aq, ar, as, at, t, au, av, aw, f, c, E, ax, ay, az int32
	var aA, aB, aC, aD, u, aE, v, aF, aG, F, G, aH, p, aI, H, I int32
	var aJ, aK, aL, aM, aN, g, aO, aP, aQ, h, w, J, aR, aS, aT, aU int32
	var aV, aW, aX, x, aY, aZ, K, y, i, a0, L, N, O, P, Q, R int32
	var z, a1, S, a2, a3, q, a4, a5, T, a6, j, a7, U, V, e, a8 int32
	var W, X, a9, ba, bb, bc, bd, be, k, bf, bg, bh, Y, bi, r, bj int32
	var Z, aa, l, ab, bk, ac, bl, ad, ae, n, o, bm, bn, af, bo, ag int32
	var ah, bp, ai, aj, ak, bq, br, bs, bt, bu, bv, A, bw, bx, by int32
	var al, bz, bA, am, an, B, d, bB, ao, bC, C, s, bD, bE float64
	D = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	f = l0
	c = l1
	E = D
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	u = D
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	v = c & 1
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	p = v
m:
	aI = m.G1
	H = 0
	if base.B2i32(aI == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	r = c
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	l = r
	ab = p
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	n = l
	o = ab
b:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	ag = o
t:
	ah = ag
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = au
	c = aw
	E = av
	goto g
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aj
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	m.StepsLeft = b
	return 0
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aD
	goto i
j:
	v = E
	goto k
l:
	if v == 0 {
		goto w
	}
x:
	p = 0
	goto m
w:
	aG = base.B2i32(c == 0)
	if c == 0 {
		n = c
		o = aG
		goto b
	}
	F = c & 2
	if F != 0 {
		n = c
		o = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(G&31 != 10)
	if G&31 != 10 {
		l = c
		ab = aH
		goto q
	}
	goto x
n:
	I = 0
	al = float64(0)
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	h = c
	w = f
	J = I
	am = al
	an = al
z:
	aR = m.G1
	if aR == 2 {
		goto A
	}
	x = I
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	y = w
	i = J
	d = am
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	z = y
	C = d
	s = an
F:
	a1 = m.G1
	S = 0
	if base.B2i32(a1 == S)|base.B2i32(x == S) != 0 {
		goto G
	}
	q = z
H:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(x == 1) != 0 {
		goto I
	}
	j = q
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	V = j
L:
	e = V
a:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		ai = c
		aj = p
		ak = 0
		goto c
	}
	r = Y
	goto o
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aO
	w = aQ
	J = aP
	am = bz
	an = bA
	goto z
e:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = X
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 28
	Y = 0
	goto d
A:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	x = aX
	goto B
C:
	aZ = m.G0
	K = aZ - 16
	m.G0 = K
	B = *(*float64)(unsafe.Add(a, uint32(w+8)))
	y = base.F64_eq(B, B)
	i = K
	d = B
	goto D
E:
	if y == 0 {
		goto N
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bB = Fn7237(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = base.B2i32(h&1 == N)
	if O == N {
		goto P
	}
	bC = *(*float64)(unsafe.Add(a, uint32(i)+8))
	z = O
	C = bC
	s = bB
	goto F
N:
	e = 2
	goto a
O:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Q
	}
	L = 3
R:
	e = L
	goto a
Q:
	L = -1
	goto R
P:
	P = 1
	ao = base.F64_convert_i32_s(h >> (uint(P) % 32))
	if base.F64_gt(ao, d) != 0 {
		goto S
	}
	Q = P
T:
	if base.F64_gt(d, ao) != 0 {
		goto U
	}
	R = Q
V:
	e = R
	goto a
S:
	Q = 3
	goto T
U:
	R = -1
	goto V
G:
	m.StepsLeft = b - 1
	a2 = Fn1604(m, C)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		W = z
		X = 0
		goto e
	}
	q = a2
	goto H
I:
	m.StepsLeft = b - 1
	a5 = Fn1609(m, h, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	a6 = m.G1
	if a6 == T {
		W = q
		X = T
		goto e
	}
	j = a5
	goto J
K:
	if base.F64_eq(s, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto W
	}
	U = -1
X:
	V = U
	goto L
W:
	U = 3
	goto X
M:
	m.G0 = i + 16
	Y = e
	goto d
p:
	if r&1 == 0 {
		ah = p
		goto u
	}
	Z = 0
	if Z <= r {
		goto Y
	}
	aa = Z
Z:
	m.StepsLeft = b
	return aa
Y:
	aa = 6
	goto Z
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = base.B2i32(ac&31 != 4)
	if ac&31 != 4 {
		n = l
		o = bl
		goto b
	}
	ad = 8
	bD = *(*float64)(unsafe.Add(a, uint32(f+ad)))
	bE = *(*float64)(unsafe.Add(a, uint32(l+ad)))
	if base.F64_le(bD, bE) != 0 {
		goto aa
	}
	ae = 0
ab:
	m.StepsLeft = b
	return ae
aa:
	ae = 6
	goto ab
s:
	m.StepsLeft = b - 1
	bn = Fn3866(m, f, n, 138)
	a = m.M
	b = m.StepsLeft
	af = 1
	bo = m.G1
	if bo == af {
		ai = n
		aj = o
		ak = af
		goto c
	}
	ag = bn
	goto t
v:
	m.StepsLeft = b
	return ah
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ak, al, am, an, ao, n, ap, aq, ar, D, d, o, as, at, au int32
	var av, aw, ax, ay, p, az, i, aA, E, q, F, G, r, s, aB, H int32
	var t, aC, aD, aE, aF, aG, u, aH, aI, aJ, h, I, J, aK, aL, aM int32
	var aN, aO, aP, aQ, v, aR, aS, aT, j, w, aU, K, aV, aW, c, aX int32
	var aY, aZ, L, a0, a1, N, O, x, P, a2, Q, R, S, T, a3, a4 int32
	var a5, a6, a7, a8, y, a9, ba, bb, U, bc, z, bd, V, e, be, f int32
	var A, bf, bg, bh, W, bi, bj, bk, bl, bm, bn, bo, g, bp, bq, br int32
	var bs, bt, bu, bv, X, bw, bx, by, Y, Z, bz, aa, bA, bB, k, bC int32
	var bD, ab, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, bO, ad, ae int32
	var bP, af, l, bQ, ag, ah, ai, aj, bR, bS, bT, bU, bV, bW, B, bX int32
	var bY, bZ int32
	C = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	D = l0
	d = l1
	o = C
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	p = C
i:
	az = m.G1
	if az != 0 {
		goto j
	}
	i = base.B2i32(d&1 == 0)
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	r = i
	s = d
m:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(p == H) != 0 {
		goto n
	}
	z = r
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	V = z
	e = s
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	f = V
	A = o
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	af = f
w:
	l = af
a:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = ap
	d = ar
	o = aq
	goto g
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aj
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ai
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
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
	p = ay
	goto i
j:
	i = D
	goto k
l:
	if i != 0 {
		V = i
		e = d
		goto q
	}
	E = d >> 31
	q = d>>1 ^ E - E
	F = base.B2i32(1073741823 < uint32(q))
	if F != 0 {
		r = F
		s = q
		goto m
	}
	G = 1
	m.StepsLeft = b
	return q<<(uint(G)%32) | G
n:
	t = 0
	aC = m.G1
	if aC == 2 {
		goto y
	}
	h = 1073741824
	I = t
	J = t
z:
	aK = m.G1
	if aK == 2 {
		goto A
	}
	v = t
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	j = I
	w = J
D:
	aU = m.G1
	K = 0
	if base.B2i32(aU == K)|base.B2i32(v == K) != 0 {
		goto E
	}
	c = j
F:
	aX = m.G1
	if aX == 0 {
		goto G
	}
H:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(v == 1) != 0 {
		goto I
	}
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		ag = r
		ah = s
		ai = o
		aj = 0
		goto b
	}
	z = U
	goto o
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = aH
	I = aJ
	J = aI
	goto z
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	U = 0
	goto c
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	v = aQ
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aT
	w = aS
	goto D
E:
	m.StepsLeft = b - 1
	aV = Fn2662(m, j, w, 10, 20)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		S = j
		T = 0
		goto d
	}
	c = aV
	goto F
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aY&-253953 | 57344
	goto H
I:
	m.StepsLeft = b - 1
	Fn6011(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	a0 = m.G1
	if a0 == L {
		S = c
		T = L
		goto d
	}
	goto J
K:
	N = h >> 31
	O = N ^ h - N
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&16384 != 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	Q = x
	R = 1
M:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	if h < 0 {
		goto N
	}
O:
	U = c
	goto c
L:
	P = x&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	R = O
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q & -8193
	goto O
p:
	m.StepsLeft = b
	return z
r:
	f = 2
	A = base.B2i32(e == 0)
	goto s
t:
	if A != 0 {
		l = f
		goto a
	}
	if e&2 != 0 {
		l = f
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg&31 != 10 {
		l = f
		goto a
	}
	goto u
v:
	W = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	g = e
Q:
	bp = m.G1
	if bp == 2 {
		goto R
	}
	X = W
S:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto T
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Y = by & 32
U:
	if Y != 0 {
		goto V
	}
	Z = 1
W:
	if Z != 0 {
		goto X
	}
	ab = g
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = 1
	bP = m.G1
	if bP == ae {
		ag = f
		ah = e
		ai = A
		aj = ae
		goto b
	}
	af = ad
	goto w
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	g = bo
	goto Q
aa:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + ac
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = g
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ac
	ad = 0
	goto e
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	X = bv
	goto S
T:
	Y = W
	goto U
V:
	Z = bw
	goto W
X:
	bz = m.G1
	aa = 0
	if base.B2i32(bz == aa)|base.B2i32(X == aa) != 0 {
		goto ab
	}
	k = g
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
ae:
	ab = k
	goto Y
ab:
	m.StepsLeft = b - 1
	bA = Fn1572(m, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto aa
	}
	k = bA
	goto ac
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bD | 8192
	goto ae
Z:
	ad = ab
	goto e
x:
	m.StepsLeft = b
	return l
}
func Fn4026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, c, ab, ac, ad, ae, af, d, e, z, A int32
	var B, ag, ah, ai, aj, ak, al, am, r, an, ao, C, k, l, f, ap int32
	var D, aq, E, s, ar, as, at, au, av, n, aw, ax, ay, az, o, p int32
	var t, u, aA, aB, aC, aD, aE, aF, aG, v, aH, F, aI, aJ, g, aK int32
	var aL, G, H, aM, aN, I, aO, J, K, aP, L, N, aQ, aR, aS, aT int32
	var aU, aV, q, aW, aX, aY, O, aZ, h, a0, w, a1, a2, x, a3, a4 int32
	var P, y, a5, Q, R, S, a6, T, U, V, a7, a8, a9, ba, bb, bc int32
	var i, bd, be, bf int32
	j = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	e = l1
	z = j
	A = j
	B = j
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	r = j
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	k = z
	l = A
	f = B
i:
	ap = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
	S = k
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ab
	e = af
	z = ac
	A = ad
	B = ae
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = b
	return 0
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = am
	goto g
h:
	ao = m.G0
	C = ao - 16
	m.G0 = C
	k = 6
	l = base.B2i32(d == e)
	f = C
	goto i
j:
	D = ap
	goto k
l:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(r == E) != 0 {
		goto o
	}
	h = k
p:
	a0 = m.G1
	if a0 != 0 {
		goto q
	}
	w = base.B2i32(h != 10)
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
t:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	P = h
v:
	y = P
w:
	a5 = m.G1
	if a5 != 0 {
		goto x
	}
	if y&-3 != 0 {
		goto y
	}
	Q = 0
z:
	R = Q
A:
	S = R
	goto m
o:
	s = 0
	ar = m.G1
	if ar == 2 {
		goto B
	}
	o = d
	p = e
	t = s
	u = s
C:
	aA = m.G1
	if aA == 2 {
		goto D
	}
	v = s
E:
	aH = m.G1
	F = 0
	if base.B2i32(aH == F)|base.B2i32(v == F) != 0 {
		goto F
	}
	g = t
G:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto H
	}
	G = base.B2i32(g != 10)
I:
	if G != 0 {
		goto J
	}
	H = 1
K:
	if H != 0 {
		goto L
	}
	K = g
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		T = k
		U = l
		V = 0
		goto a
	}
	h = O
	goto p
B:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aw
	p = az
	t = ax
	u = ay
	goto C
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = N
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	O = 0
	goto b
D:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = aG
	goto E
F:
	m.StepsLeft = b - 1
	aI = Fn6164(m, o, p)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		L = t
		N = 0
		goto c
	}
	g = aI
	goto G
H:
	G = u
	goto I
J:
	H = aK
	goto K
L:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(v == 1) != 0 {
		goto O
	}
	J = g
P:
	K = J
	goto M
O:
	m.StepsLeft = b - 1
	aN = Fn6165(m, o, p, 140)
	a = m.M
	b = m.StepsLeft
	I = 1
	aO = m.G1
	if aO == I {
		L = g
		N = I
		goto c
	}
	J = aN
	goto P
N:
	O = K
	goto b
q:
	w = l
	goto r
s:
	if w != 0 {
		y = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto t
u:
	x = 1
	m.StepsLeft = b - 1
	a3 = Fn6295(m, d, 140, x, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == x {
		T = h
		U = w
		V = x
		goto a
	}
	P = a3
	goto v
x:
	R = y
	goto A
y:
	Q = 6
	goto z
n:
	m.G0 = f + 16
	m.StepsLeft = b
	return S
}
func Fn4068(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, a1, a2, bf, ae, c, f, af, g, ag, ah, ai, h, a3, i, j int32
	var aj, k, ak, al, am, l, a4, n, o, an, p, ao, ap, aq, q, a5 int32
	var r, s, ar, t, as, at, au, u, a6, v, w, av, x, aw, ax, ay int32
	var y, a7, z, A, az, B, aA, aB, aC, C, a8, D, E, aD, F, aE int32
	var aF, aG, G, a9, H, I, aH, J, aI, aJ, aK, K, ba, L, N, aL int32
	var O, aM, aN, aO, P, bb, Q, R, aP, S, aQ, aR, aS, T, bc, U int32
	var V, aT, W, aU, aV, aW, X, bd, Y, Z, aX, aa, aY, aZ, a0, ab int32
	var be, ac, ad, d int32
	e = 12
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a1 != 116 {
		goto r
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if a2 != 111 {
		goto s
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	ae = 95 - bf
o:
	if ae != 0 {
		d = e
		goto a
	}
	c = l0 + 3
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f == 105 {
		goto t
	}
	switch f - 97 {
	case 0:
		goto u
	default:
		d = e
	case 5:
		goto p
	case 7:
		goto v
	case 15:
		goto w
	case 17:
		goto q
	case 18:
		goto x
	}
a:
	m.StepsLeft = a
	return d
r:
	ae = 116 - a1
	goto o
s:
	ae = 111 - a2
	goto o
q:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if aa == 0 {
		ac = aX
		ad = aa
		goto b
	}
	if aX != aa {
		ac = aX
		ad = aa
		goto b
	}
	aY = 17847465
	aZ = l0 + 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if ab == 0 {
		ac = a0
		ad = ab
		goto b
	}
	be = 1
	if a0 == ab {
		aY = aY + be
		aZ = aZ + be
		goto y
	}
	ac = a0
	ad = ab
b:
	if ad-ac != 0 {
		d = e
		goto a
	}
	d = 11
	goto a
p:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	W = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	if W == 0 {
		Y = aT
		Z = W
		goto c
	}
	if aT != W {
		Y = aT
		Z = W
		goto c
	}
	aU = 17847457
	aV = l0 + 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if X == 0 {
		Y = aW
		Z = X
		goto c
	}
	bd = 1
	if aW == X {
		aU = aU + bd
		aV = aV + bd
		goto z
	}
	Y = aW
	Z = X
c:
	if Z-Y != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 10
d:
	if f == 105 {
		goto A
	}
	switch f - 102 {
	case 0:
		goto p
	default:
		d = e
		goto a
	case 12:
		goto q
	}
B:
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
	if O == 0 {
		Q = aL
		R = O
		goto e
	}
	if aL != O {
		Q = aL
		R = O
		goto e
	}
	aM = 17847441
	aN = l0 + 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if P == 0 {
		Q = aO
		R = P
		goto e
	}
	bb = 1
	if aO == P {
		aM = aM + bb
		aN = aN + bb
		goto C
	}
	Q = aO
	R = P
e:
	if R-Q != 0 {
		goto d
	}
	m.StepsLeft = a
	return 8
D:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	J = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if J == 0 {
		L = aH
		N = J
		goto f
	}
	if aH != J {
		L = aH
		N = J
		goto f
	}
	aI = 17847433
	aJ = l0 + 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if K == 0 {
		L = aK
		N = K
		goto f
	}
	ba = 1
	if aK == K {
		aI = aI + ba
		aJ = aJ + ba
		goto E
	}
	L = aK
	N = K
f:
	if N-L != 0 {
		goto d
	}
	m.StepsLeft = a
	return 7
F:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	F = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if F == 0 {
		H = aD
		I = F
		goto g
	}
	if aD != F {
		H = aD
		I = F
		goto g
	}
	aE = 17847425
	aF = l0 + 4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if G == 0 {
		H = aG
		I = G
		goto g
	}
	a9 = 1
	if aG == G {
		aE = aE + a9
		aF = aF + a9
		goto G
	}
	H = aG
	I = G
g:
	if I-H != 0 {
		goto d
	}
	m.StepsLeft = a
	return 6
t:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	if g == 0 {
		i = af
		j = g
		goto h
	}
	if af != g {
		i = af
		j = g
		goto h
	}
	ag = 17847377
	ah = l0 + 4
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if h == 0 {
		i = ai
		j = h
		goto h
	}
	a3 = 1
	if ai == h {
		ag = ag + a3
		ah = ah + a3
		goto H
	}
	i = ai
	j = h
h:
	if j-i != 0 {
		goto F
	}
	m.StepsLeft = a
	return 0
w:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	if B == 0 {
		D = az
		E = B
		goto i
	}
	if az != B {
		D = az
		E = B
		goto i
	}
	aA = 17847417
	aB = l0 + 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if C == 0 {
		D = aC
		E = C
		goto i
	}
	a8 = 1
	if aC == C {
		aA = aA + a8
		aB = aB + a8
		goto I
	}
	D = aC
	E = C
i:
	if E-D != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 5
v:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if x == 0 {
		z = av
		A = x
		goto j
	}
	if av != x {
		z = av
		A = x
		goto j
	}
	aw = 17847409
	ax = l0 + 4
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if y == 0 {
		z = ay
		A = y
		goto j
	}
	a7 = 1
	if ay == y {
		aw = aw + a7
		ax = ax + a7
		goto J
	}
	z = ay
	A = y
j:
	if A-z != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 4
x:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	if p == 0 {
		r = an
		s = p
		goto k
	}
	if an != p {
		r = an
		s = p
		goto k
	}
	ao = 17847393
	ap = l0 + 4
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if q == 0 {
		r = aq
		s = q
		goto k
	}
	a5 = 1
	if aq == q {
		ao = ao + a5
		ap = ap + a5
		goto K
	}
	r = aq
	s = q
k:
	if s-r == 0 {
		goto L
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	if t == 0 {
		v = ar
		w = t
		goto l
	}
	if ar != t {
		v = ar
		w = t
		goto l
	}
	as = 17847401
	at = l0 + 4
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if u == 0 {
		v = au
		w = u
		goto l
	}
	a6 = 1
	if au == u {
		as = as + a6
		at = at + a6
		goto M
	}
	v = au
	w = u
l:
	if w-v != 0 {
		goto B
	}
	m.StepsLeft = a
	return 3
u:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[73])))
	if k == 0 {
		n = aj
		o = k
		goto m
	}
	if aj != k {
		n = aj
		o = k
		goto m
	}
	ak = 17847385
	al = l0 + 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if l == 0 {
		n = am
		o = l
		goto m
	}
	a4 = 1
	if am == l {
		ak = ak + a4
		al = al + a4
		goto N
	}
	n = am
	o = l
m:
	if o-n != 0 {
		goto D
	}
	m.StepsLeft = a
	return 1
L:
	m.StepsLeft = a
	return 2
A:
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = int32(*(*uint8)(unsafe.Add(b, _consts[74])))
	if S == 0 {
		U = aP
		V = S
		goto n
	}
	if aP != S {
		U = aP
		V = S
		goto n
	}
	aQ = 17847449
	aR = l0 + 4
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if T == 0 {
		U = aS
		V = T
		goto n
	}
	bc = 1
	if aS == T {
		aQ = aQ + bc
		aR = aR + bc
		goto O
	}
	U = aS
	V = T
n:
	if V-U != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 9
}
func Fn4075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, g, I, J, K, c, p, q, L, N, O int32
	var P, Q, R, S, h, T, U, V, r, W, i, j, X, s, Y, Z int32
	var d, aa, ab, ac, ad, k, ae, af, ag, ah, ai, t, aj, ak, u, v int32
	var al, am, an, ao, ap, aq, ar, w, as, at, e, x, au, av, l, n int32
	var aw, y, ax, ay, az, aA, aB, aC, aD, aE, z, aF, aG, aH, A, aI int32
	var aJ, B, C, aK, aL, aM, aN, aO, aP, o, aQ, aR, aS int32
	f = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	c = l0
	p = f
	q = f
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	h = f
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	i = p
	j = q
i:
	X = m.G1
	s = 0
	if base.B2i32(X == s)|base.B2i32(h == s) != 0 {
		goto j
	}
	d = i
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
m:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = I
	p = K
	q = J
	goto e
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = C
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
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
	h = S
	goto g
h:
	if c&1 != 0 {
		goto q
	}
	if c == 0 {
		goto a
	}
	if c&2 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 10 {
		goto a
	}
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b
	return c
a:
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	r = V + 8
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r
	j = W
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn4069(m, c, 16815153, 3233, -1)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = i
		C = 0
		goto c
	}
	d = Y
	goto k
l:
	if d&1 == 0 {
		goto r
	}
s:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = j
	m.StepsLeft = b
	return d
b:
	goto m
r:
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab&31 != 10 {
		goto b
	}
	goto s
n:
	k = 0
	ae = m.G1
	if ae == 2 {
		goto t
	}
	u = k
	v = k
u:
	al = m.G1
	if al == 2 {
		goto v
	}
	w = k
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	l = u
	n = v
y:
	aw = m.G1
	y = 0
	if base.B2i32(aw == y)|base.B2i32(w == y) != 0 {
		goto z
	}
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
C:
	A = 1
	aI = m.G1
	if aI == A {
		B = d
		C = A
		goto c
	}
	goto o
t:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = aj
	v = ak
	goto u
D:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	goto C
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	w = ar
	goto w
x:
	at = m.G0
	e = at - 32
	m.G0 = e
	m.StepsLeft = b - 1
	x = Fn4032(m, c)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	av = Fn4032(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+16))) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16786030
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16815153
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	l = e
	n = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn2311(m, n, 16927323, l)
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
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, U, V, W, X, Y, d, Z, aa, ab, ac, ad, e, c, y, z int32
	var q, ae, af, ag, ah, ai, aj, ak, r, al, am, A, k, f, an, B int32
	var ao, C, s, ap, aq, ar, as, at, l, au, av, aw, ax, n, o, t int32
	var u, ay, az, aA, aB, aC, aD, aE, v, aF, D, aG, aH, g, aI, aJ int32
	var E, F, aK, aL, G, aM, H, I, aN, J, K, aO, aP, aQ, aR, aS int32
	var aT, p, aU, aV, aW, L, aX, h, aY, w, aZ, a0, x, a1, a2, N int32
	var O, a3, a4, P, Q, a5, R, S, T, a6, a7, a8, a9, ba, bb, i int32
	var bc, bd, be int32
	j = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	e = l0
	c = l1
	y = j
	z = j
	q = j
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = j
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	k = y
	f = z
j:
	an = m.G1
	if k != 0 {
		goto k
	}
	B = 1
l:
	if B == 0 {
		goto a
	}
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(r == C) != 0 {
		goto m
	}
	h = k
n:
	aY = m.G1
	if aY != 0 {
		goto o
	}
	w = base.B2i32(h != 10)
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	N = h
t:
	O = N
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
a:
	a4 = m.G1
	if a4 != 0 {
		goto w
	}
	P = 1
x:
	Q = P
y:
	a5 = m.G1
	if a5 == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = Z
	c = ad
	y = aa
	z = ab
	q = ac
	goto f
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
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
	r = ak
	goto h
i:
	am = m.G0
	A = am - 16
	m.G0 = A
	k = base.B2i32(e == c)
	f = A
	goto j
k:
	B = an
	goto l
m:
	s = 0
	ap = m.G1
	if ap == 2 {
		goto A
	}
	n = e
	o = c
	t = s
	u = s
B:
	ay = m.G1
	if ay == 2 {
		goto C
	}
	v = s
D:
	aF = m.G1
	D = 0
	if base.B2i32(aF == D)|base.B2i32(v == D) != 0 {
		goto E
	}
	g = t
F:
	aI = m.G1
	aJ = m.G1
	if aJ != 0 {
		goto G
	}
	E = base.B2i32(g != 10)
H:
	if E != 0 {
		goto I
	}
	F = 1
J:
	if F != 0 {
		goto K
	}
	I = g
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		R = k
		S = q
		T = 0
		goto b
	}
	h = L
	goto n
A:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = au
	o = ax
	t = av
	u = aw
	goto B
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = K
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	L = 0
	goto c
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	v = aE
	goto D
E:
	m.StepsLeft = b - 1
	aG = Fn6164(m, n, o)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		J = t
		K = 0
		goto d
	}
	g = aG
	goto F
G:
	E = u
	goto H
I:
	F = aI
	goto J
K:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(v == 1) != 0 {
		goto N
	}
	H = g
O:
	I = H
	goto L
N:
	m.StepsLeft = b - 1
	aL = Fn6165(m, n, o, 140)
	a = m.M
	b = m.StepsLeft
	G = 1
	aM = m.G1
	if aM == G {
		J = g
		K = G
		goto d
	}
	H = aL
	goto O
M:
	L = I
	goto c
o:
	w = q
	goto p
q:
	if w != 0 {
		O = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto r
s:
	x = 1
	m.StepsLeft = b - 1
	a1 = Fn6295(m, e, 140, x, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == x {
		R = h
		S = w
		T = x
		goto b
	}
	N = a1
	goto t
v:
	if O&-3 != 0 {
		goto a
	}
	Q = 2
	goto y
w:
	P = c
	goto x
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return Q
}
func Fn4176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, f, j, n int32
	var t, u, K, av, aw, ax, ay, az, aA, aB, v, aC, aD, w, o, aE int32
	var L, h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, b, k, x, p, y, N, O, P, z, aT, aU, aV, aW, aX, aY int32
	var aZ, A, a0, a1, Q, a2, a3, a4, R, S, a5, a6, q, r, B, C int32
	var a7, T, a8, a9, U, ba, V, bb, W, bc, bd, be, s, D, E, F int32
	var bf, bg, X, bh, Y, bi, Z, aa, ab, ac, ad, bj, bk, bl, bm, bn int32
	var bo, e, bp, bq, br, bs, bt, ae, bu, G, H, bv, bw, bx, I, J int32
	var by, af, bz, bA, ag, ah, ai, aj, bB, bC, bD, bE, bF, bG, i, bH int32
	var bI, bJ int32
	l = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	f = l0
	j = l1
	n = l2
	t = l
	u = l
	K = l
f:
	av = m.G1
	if av == 2 {
		goto g
	}
	v = l
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	o = K
j:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(v == L) != 0 {
		goto k
	}
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	G = n
	H = u
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	I = t
	J = H
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
a:
	bA = m.G1
	if bA == 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	f = ap
	j = aq
	n = ar
	t = au
	u = as
	K = at
	goto f
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	m.StepsLeft = c
	return
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = aB
	goto h
i:
	aD = m.G0
	w = aD - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	o = w
	goto j
k:
	h = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	b = f
	k = j
	x = 16807276
	p = o
	y = h
	N = h
	O = h
	P = h
	z = h
u:
	aT = m.G1
	if aT == 2 {
		goto v
	}
	A = h
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	q = k
	r = N
	B = O
	C = P
y:
	a7 = m.G1
	T = 0
	if base.B2i32(a7 == T)|base.B2i32(A == T) != 0 {
		goto z
	}
	U = q
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	s = b
	D = U
	E = y
	F = z
C:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(A == 1) != 0 {
		goto D
	}
	Y = s
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
c:
	bs = m.G1
	if bs == 1 {
		ag = n
		ah = t
		ai = u
		aj = 0
		goto b
	}
	goto l
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 36
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aK
	k = aS
	x = aL
	p = aM
	y = aN
	N = aO
	O = aP
	P = aQ
	z = aR
	goto u
d:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 36
	goto c
v:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	A = aZ
	goto w
x:
	a1 = m.G0
	Q = a1 - 16
	m.G0 = Q
	if k != 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	R = a3 - a4
	S = b + 116
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	q = a6
	r = Q
	B = R
	C = a5
	goto y
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	R = a2
	S = k + 8
	goto H
z:
	m.StepsLeft = c - 1
	a8 = Fn3124(m, q)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		Z = b
		aa = q
		ab = y
		ac = z
		ad = 0
		goto d
	}
	U = a8
	goto A
B:
	V = b + 208
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bb | 512
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	W = b + 212
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+124)))
	be = *(*int32)(unsafe.Add(a, uint32(b+128)))
	s = be
	D = W
	E = bc
	F = bd
	goto C
D:
	m.StepsLeft = c - 1
	bg = Fn2310(m, E, F, C, B, s, x, p)
	a = m.M
	c = m.StepsLeft
	X = 1
	bh = m.G1
	if bh == X {
		Z = s
		aa = D
		ab = E
		ac = F
		ad = X
		goto d
	}
	Y = bg
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	m.G0 = r + 16
	goto c
m:
	ae = *(*int32)(unsafe.Add(a, uint32(f+116)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	G = ae
	H = base.B2i32(ae != bu)
	goto n
o:
	if H != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+212)))
	bx = *(*int32)(unsafe.Add(a, uint32(f+28)))
	I = bx
	J = bw
	goto p
q:
	m.StepsLeft = c - 1
	Fn4284(m, f, J, j, G, I)
	a = m.M
	c = m.StepsLeft
	af = 1
	bz = m.G1
	if bz == af {
		ag = G
		ah = I
		ai = J
		aj = af
		goto b
	}
	goto a
r:
	m.G0 = o + 16
	goto s
}
func Fn4212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, j, e, h int32
	var l, C, D, E, F, G, H, I, n, J, K, i, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac, ad, ae int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	j = l1
	e = l2
	h = l3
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
	i = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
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
	e = z
	h = A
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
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
	i = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, i, 46, 44)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 11776
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = ae
	m.StepsLeft = c
	return b
}
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, t, u, v, w, x, d, y, z, A, B, C, g, i, e, j int32
	var l, D, E, F, G, H, I, J, n, K, L, k, N, o, O, P int32
	var b, Q, p, q, r, R, S, T, U, V, W, X, Y, f, Z, aa int32
	var ab int32
	var s, ac, ad int64
	h = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	i = l1
	e = l2
	j = h
	l = h
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	n = h
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	k = l
f:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = j
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 20
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = y
	i = z
	e = A
	j = B
	l = C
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
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 20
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
	n = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(g+172)))
	k = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn3848(m, k, 43, 36)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ad
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q + r
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	m.StepsLeft = c
	return b
}
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = Fn3848(m, h, 24, 36)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 6144
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+32))) = j
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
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
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aj, ak, al, am, an, i, ao, ap, aq, ar, as, f, j, t, u int32
	var I, at, au, av, aw, ax, ay, az, v, aA, aB, J, n, g, aC, aD int32
	var K, h, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, b, k, w, o, x, L, N, O, y, aS, aT, aU, aV, aW, aX int32
	var aY, z, aZ, a0, P, a1, a2, a3, Q, R, a4, a5, p, q, A, B int32
	var a6, S, a7, a8, T, a9, U, ba, V, bb, bc, bd, r, C, D, E int32
	var be, bf, W, bg, X, bh, Y, Z, aa, ab, ac, bi, bj, bk, bl, bm int32
	var bn, e, bo, bp, bq, br, bs, ad, bt, bu, bv, F, G, H, bw, ae int32
	var bx, by, af, ag, ah, ai, bz, bA, bB, bC, bD, bE, l, bF, bG, bH int32
	s = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	f = l0
	j = l1
	t = l2
	u = s
	I = s
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	v = s
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	n = t
	g = I
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
l:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(v == K) != 0 {
		goto m
	}
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	F = f
	G = n
	H = u
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
a:
	by = m.G1
	if by == 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = ao
	j = ap
	t = aq
	u = as
	I = ar
	goto f
b:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ai
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	m.StepsLeft = c
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = az
	goto h
i:
	aB = m.G0
	J = aB - 16
	m.G0 = J
	n = base.B2i32(t != 150)
	g = J
	goto j
k:
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16823888
	goto l
m:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto t
	}
	b = f
	k = j
	w = 16807276
	o = g
	x = h
	L = h
	N = h
	O = h
	y = h
u:
	aS = m.G1
	if aS == 2 {
		goto v
	}
	z = h
w:
	aZ = m.G1
	if aZ == 0 {
		goto x
	}
	p = k
	q = L
	A = N
	B = O
y:
	a6 = m.G1
	S = 0
	if base.B2i32(a6 == S)|base.B2i32(z == S) != 0 {
		goto z
	}
	T = p
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	r = b
	C = T
	D = x
	E = y
C:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
	X = r
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
c:
	br = m.G1
	if br == 1 {
		af = f
		ag = n
		ah = u
		ai = 0
		goto b
	}
	goto n
t:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 36
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aJ
	k = aR
	w = aK
	o = aL
	x = aM
	L = aN
	N = aO
	O = aP
	y = aQ
	goto u
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ac
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 36
	goto c
v:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = aY
	goto w
x:
	a0 = m.G0
	P = a0 - 16
	m.G0 = P
	if k != 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Q = a2 - a3
	R = b + 116
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	p = a5
	q = P
	A = Q
	B = a4
	goto y
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Q = a1
	R = k + 8
	goto H
z:
	m.StepsLeft = c - 1
	a7 = Fn3124(m, p)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		Y = b
		Z = p
		aa = x
		ab = y
		ac = 0
		goto d
	}
	T = a7
	goto A
B:
	U = b + 208
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ba | 512
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	V = b + 212
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+124)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+128)))
	r = bd
	C = V
	D = bb
	E = bc
	goto C
D:
	m.StepsLeft = c - 1
	bf = Fn2310(m, D, E, B, A, r, w, o)
	a = m.M
	c = m.StepsLeft
	W = 1
	bg = m.G1
	if bg == W {
		Y = r
		Z = C
		aa = D
		ab = E
		ac = W
		goto d
	}
	X = bf
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	m.G0 = q + 16
	goto c
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f+116)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad != bt {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+212)))
	bv = *(*int32)(unsafe.Add(a, uint32(f+28)))
	F = bv
	G = ad
	H = bu
	goto p
q:
	m.StepsLeft = c - 1
	Fn4284(m, g, H, j, G, F)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bx = m.G1
	if bx == ae {
		af = F
		ag = G
		ah = H
		ai = ae
		goto b
	}
	goto a
r:
	m.G0 = g + 16
	goto s
}
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, j, e, h int32
	var l, C, D, E, F, G, H, I, n, J, K, i, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac, ad, ae int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	j = l1
	e = l2
	h = l3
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
	i = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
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
	e = z
	h = A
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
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
	i = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn3848(m, i, 78, 44)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 19968
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	p = g + 176
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = ae
	m.StepsLeft = c
	return b
}
func Fn4434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aG, aH, aI, aJ, aK, U, aL, aM, c, V, aN, aO, aP, aQ, aR int32
	var aS, aT, e, aU, aV, aW, W, z, X, Y, A, aX, aY, aZ, Z, B int32
	var aa, C, D, a0, ab, ac, a1, a2, a3, a4, a5, g, a6, a7, a8, a9 int32
	var h, E, F, ad, ba, bb, bc, bd, be, bf, bg, ae, bh, bi, G, bj int32
	var af, bk, bl, ag, bm, bn, bo, bp, bq, br, bs, i, bt, bu, bv, ah int32
	var bw, j, bx, ai, by, aj, bz, bA, bB, bC, bD, H, bE, bF, bG, k int32
	var f, ak, bH, bI, bJ, bK, bL, bM, bN, I, bO, bP, al, d, bQ, am int32
	var J, bR, an, bS, bT, l, bU, bV, n, bW, ao, bX, ap, bY, aq, bZ int32
	var ar, as, b0, b1, b2, b3, b4, b5, K, b6, b7, b8, at, au, b9, o int32
	var ca, cb, p, cc, av, cd, ce, cf, cg, ch, L, ci, cj, ck, N, O int32
	var aw, cl, cm, cn, co, cp, cq, cr, P, cs, ct, q, r, s, cu, ax int32
	var cv, cw, ay, cx, t, cy, Q, cz, cA, az, cB, aA, aB, cC, cD, cE int32
	var cF, cG, cH, R, cI, cJ, cK, aC, cL, u, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, S, cU, cV, cW, cX, cY, cZ, c0, c1, aD, c2, c3, c4, c5 int32
	var c6, c7, c8, aE, c9, da, db, dc, dd, de, df, v, dg, w, x, y int32
	var dh, di, dj, dk, dl, dm, aF, dn, do, dp int32
	T = 0
	aG = m.G1
	if aG == 2 {
		goto k
	}
	c = l0
	V = T
l:
	aN = m.G1
	if aN == 2 {
		goto m
	}
	e = T
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	A = V
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	D = A
r:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(e == ab) != 0 {
		goto s
	}
	j = D
t:
	bx = m.G1
	if j != 0 {
		goto u
	}
	ai = 1
v:
	if ai == 0 {
		v = c
		goto d
	}
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	o = c
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	p = j
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	u = o
B:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	df = m.G1
	if df == 0 {
		goto E
	}
	v = u
d:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c = aL
	V = aM
	goto l
c:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = y
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = w
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = x
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	m.StepsLeft = b
	return 0
m:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	e = aT
	goto n
o:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 2 < uint32(aW-1) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if W == 0 {
		goto a
	}
	z = W
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17928832 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+24)))
	if X != 0 {
		z = X
		goto G
	}
a:
	Y = 0
I:
	A = Y
	goto p
H:
	Y = 1
	goto I
q:
	if A != 0 {
		v = c
		goto d
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 2 < uint32(aZ-1) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Z == 0 {
		goto b
	}
	B = Z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17928904 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if aa != 0 {
		B = aa
		goto J
	}
b:
	C = 0
L:
	if C != 0 {
		v = c
		goto d
	}
	D = C
	goto r
K:
	C = 1
	goto L
s:
	ac = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	h = c
	E = 3457
	F = 1
	ad = ac
N:
	ba = m.G1
	if ba == 2 {
		goto O
	}
	ae = ac
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	G = ad
R:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(ae == af) != 0 {
		goto S
	}
	ag = h
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G1
	if bw == 1 {
		w = c
		x = D
		y = 0
		goto c
	}
	j = ah
	goto t
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = a6
	E = a7
	F = a8
	ad = a9
	goto N
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ah = 0
	goto e
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ae = bg
	goto P
Q:
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	G = bi
	goto R
S:
	m.StepsLeft = b - 1
	bk = Fn6172(m, G, h, E, F)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto V
	}
	ag = bk
	goto T
U:
	ah = ag
	goto e
u:
	ai = bx
	goto v
w:
	aj = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	k = 16867620
	f = 27
	ak = aj
X:
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	I = aj
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	d = ak
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	J = k
ad:
	bR = m.G1
	an = 0
	if base.B2i32(bR == an)|base.B2i32(I == an) != 0 {
		goto ae
	}
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	l = J
f:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	n = l
ai:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(I == 1) != 0 {
		goto aj
	}
	aq = n
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = 1
	b9 = m.G1
	if b9 == au {
		w = c
		x = j
		y = au
		goto c
	}
	o = at
	goto x
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	k = bE
	f = bF
	ak = bG
	goto X
h:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = as
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	at = 0
	goto g
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	I = bN
	goto Z
aa:
	bP = m.G0
	al = bP - 32
	m.G0 = al
	d = al
	goto ab
ac:
	if k != 0 {
		l = k
		goto f
	}
	am = 16957783
	if f == 0 {
		l = am
		goto f
	}
	J = am
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ar = J
		as = 0
		goto h
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	bV = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bV
	n = d + 12
	goto ai
aj:
	ao = 0
	m.StepsLeft = b - 1
	bX = Fn5219(m, n, ao, ao)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bY = m.G1
	if bY == ap {
		ar = n
		as = ap
		goto h
	}
	aq = bX
	goto ak
al:
	m.G0 = d + 32
	at = aq
	goto g
y:
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	p = cb
	goto z
A:
	av = 0
	cd = m.G1
	if cd == 2 {
		goto am
	}
	N = p
	O = o
	aw = av
an:
	cl = m.G1
	if cl == 2 {
		goto ao
	}
	P = av
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	r = O
	s = aw
ar:
	cu = m.G1
	ax = 0
	if base.B2i32(cu == ax)|base.B2i32(P == ax) != 0 {
		goto as
	}
	ay = r
at:
	cx = m.G1
	if cx != 0 {
		goto au
	}
	t = s + 12
av:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(P == 1) != 0 {
		goto aw
	}
	az = t
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cL = m.G1
	if cL == 1 {
		w = o
		x = p
		y = 2
		goto c
	}
	u = aC
	goto B
am:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = ci
	O = ck
	aw = cj
	goto an
j:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aB
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	aC = 0
	goto i
ao:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	P = cr
	goto ap
aq:
	ct = m.G0
	q = ct - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	r = q + 12
	s = q
	goto ar
as:
	m.StepsLeft = b - 1
	cv = Fn5289(m, r)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aA = r
		aB = 0
		goto j
	}
	ay = cv
	goto at
au:
	t = ay
	goto av
aw:
	Q = 1
	m.StepsLeft = b - 1
	cz = Fn4062(m, Q, t, N)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == Q {
		aA = t
		aB = Q
		goto j
	}
	az = cz
	goto ax
ay:
	m.G0 = s + 16
	aC = az
	goto i
C:
	cN = m.G1
	if cN == 2 {
		goto az
	}
	S = u
aA:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto aB
	}
	aD = 0
aC:
	if base.B2i32(cU == 0)|base.B2i32(aD == 0) != 0 {
		goto aD
	}
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
aG:
	de = m.G1
	if de == 1 {
		w = u
		x = p
		y = 3
		goto c
	}
	goto D
az:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	S = cT
	goto aA
aH:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + aE
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = S
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + aE
	goto aG
aB:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aD = c1
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2445(m, S, 6, 10)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b
	return v
}
func Fn4459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, z, A, B, C, d, D, E, F, G, e, f, g, o, H int32
	var h, I, J, K, L, N, O, P, n, Q, p, R, S, c, T, U int32
	var i, q, V, W, r, X, j, Y, s, Z, aa, ab, ac, t, u, ad int32
	var v, w, x, ae, af, ag, ah, ai, aj, k, ak, al, am int32
	l = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	f = l1
	g = l
	o = l
c:
	H = m.G1
	if H != 0 {
		goto d
	}
	h = 0
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	n = l
g:
	Q = m.G1
	p = 0
	if base.B2i32(Q == p)|base.B2i32(n == p) != 0 {
		goto h
	}
	c = g
i:
	T = m.G1
	U = m.G1
	if U != 0 {
		goto j
	}
	i = base.B2i32(c == 2)
k:
	if i != 0 {
		goto l
	}
	q = 1
m:
	if q != 0 {
		goto n
	}
	u = h
o:
	ad = m.G1
	if ad == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = D
	f = G
	g = E
	o = F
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
	k = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = b
	return 0
d:
	h = o
	goto e
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = P
	goto g
h:
	m.StepsLeft = b - 1
	R = Fn4457(m, e, g)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		v = e
		w = g
		x = 0
		goto a
	}
	c = R
	goto i
j:
	i = e
	goto k
l:
	q = T
	goto m
n:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	j = i
r:
	Y = m.G1
	if Y == 0 {
		goto s
	}
	t = h
t:
	u = t
	goto o
q:
	m.StepsLeft = b - 1
	W = Fn2338(m, c, 17929068)
	a = m.M
	b = m.StepsLeft
	r = 1
	X = m.G1
	if X == r {
		v = i
		w = c
		x = r
		goto a
	}
	j = W
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if f != 0 {
		goto u
	}
v:
	if s == -1 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	*(*int32)(unsafe.Add(a, uint32(ac+36))) = c
	t = s
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, _consts[5])) = aa
	m.StepsLeft = b
	return -1
p:
	m.StepsLeft = b
	return u
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, O, P, Q, R, S, c, T, U, V, W, X, f, g, d, z int32
	var o, Y, Z, aa, ab, ac, ad, ae, h, af, ag, i, ah, A, ai, aj int32
	var p, ak, q, al, am, B, C, j, k, D, E, an, r, ao, ap, aq int32
	var ar, as, F, at, au, G, H, av, aw, ax, ay, az, aA, aB, I, aC int32
	var aD, aE, l, s, aF, J, aG, aH, t, aI, aJ, aK, aL, aM, aN, aO int32
	var K, aP, aQ, aR, L, N, aS, u, aT, v, aU, aV, aW, aX, w, x int32
	var y, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	_ = aV
	n = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	f = l0
	g = l1
	d = l2
	z = n
	o = n
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	h = n
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	i = z
i:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(h == A) != 0 {
		goto j
	}
	p = i
k:
	ak = m.G1
	if ak != 0 {
		goto l
	}
	q = base.B2i32(p == 0)
m:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto n
	}
	if q != 0 {
		goto b
	}
	B = d + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	k = B
	D = base.B2i32(C != 2)
o:
	if D != 0 {
		goto p
	}
	E = 1
q:
	if E != 0 {
		goto r
	}
	v = j
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
b:
	aX = m.G1
	if aX == 0 {
		goto u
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
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = T
	g = X
	d = U
	z = V
	o = W
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = y
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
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
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	i = ag
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn4463(m, i, f, g)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		w = d
		x = i
		y = 0
		goto a
	}
	p = ai
	goto k
l:
	q = p
	goto m
n:
	j = d
	k = q
	D = o
	goto o
p:
	E = al
	goto q
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	u = j
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	v = u
	goto s
v:
	r = 0
	ao = m.G1
	if ao == 2 {
		goto z
	}
	G = r
	H = r
A:
	av = m.G1
	if av == 2 {
		goto B
	}
	I = r
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	l = G
	s = H
E:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(I == J) != 0 {
		goto F
	}
	t = l
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 1
	aS = m.G1
	if aS == N {
		w = j
		x = k
		y = N
		goto a
	}
	u = L
	goto w
z:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	au = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = at
	H = au
	goto A
I:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = s
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	L = 0
	goto c
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	I = aB
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, _consts[75]))
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	l = aE
	s = aD
	goto E
F:
	m.StepsLeft = b - 1
	aG = Fn2662(m, l, s, 8, 48)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto I
	}
	t = aG
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 2
	L = t
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	goto y
t:
	m.StepsLeft = b - 1
	aV = Fn2883(m, v, f, g)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		w = v
		x = k
		y = 2
		goto a
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn4571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, n, W, X, Y, f, z, A, Z, aa, ab int32
	var ac, ad, ae, af, o, ag, ah, d, c, g, ai, B, aj, ak, p, al int32
	var q, am, C, D, h, r, an, E, ao, ap, aq, ar, as, i, at, au int32
	var av, aw, s, t, j, F, ax, ay, az, aA, aB, aC, aD, G, aE, aF int32
	var e, u, v, aG, H, w, aH, aI, I, aJ, aK, aL, aM, aN, aO, aP int32
	var k, aQ, aR, aS, J, K, aT, L, aU, aV, N, x, aW, O, P, Q int32
	var aX, aY, aZ, a0, a1, a2, y, a3, a4, a5 int32
	l = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	f = l0
	z = l
	A = l
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	o = l
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	c = z
	g = A
i:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(o == B) != 0 {
		goto j
	}
	p = f
k:
	al = m.G1
	if al != 0 {
		goto l
	}
	q = base.B2i32(p == 0)
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	h = q
	r = g
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	L = h
q:
	aU = m.G1
	if aU != 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.B2i32(aV == 0)
s:
	x = N
a:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = W
	z = Y
	A = X
	goto e
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = Q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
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
	o = af
	goto g
h:
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2894
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2895
	c = d
	g = d + 16
	goto i
j:
	m.StepsLeft = b - 1
	aj = Fn4564(m, f, g)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		O = f
		P = g
		Q = 0
		goto b
	}
	p = aj
	goto k
l:
	q = p
	goto m
n:
	C = 0
	if q == C {
		x = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == 0 {
		x = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2896
	h = D
	r = c + 8
	goto o
p:
	E = 0
	ao = m.G1
	if ao == 2 {
		goto u
	}
	s = h
	t = 2897
	j = r
	F = E
v:
	ax = m.G1
	if ax == 2 {
		goto w
	}
	G = E
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	u = t
	v = F
z:
	aG = m.G1
	H = 0
	if base.B2i32(aG == H)|base.B2i32(G == H) != 0 {
		goto A
	}
	I = j
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = 1
	aT = m.G1
	if aT == K {
		O = h
		P = r
		Q = K
		goto b
	}
	L = J
	goto q
u:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = at
	t = au
	j = av
	F = aw
	goto v
D:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = w
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	J = 0
	goto c
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	G = aD
	goto x
y:
	aF = m.G0
	e = aF - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	u = e + 8
	v = e
	goto z
A:
	w = 0
	m.StepsLeft = b - 1
	aH = Fn5196(m, s, 3216, w, u, w)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto D
	}
	I = aH
	goto B
C:
	m.G0 = v + 16
	J = I
	goto c
r:
	N = L
	goto s
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
}
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, h, s, n, t int32
	var o, J, K, L, N, O, P, Q, i, R, u, S, p, d, e, T int32
	var v, U, V, j, W, X, w, k, Y, x, Z, aa, ab, ac, l, ad int32
	var y, ae, q, r, af, ag, ah, ai, aj, ak, f, al, am, an int32
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	h = l0
	s = l1
	n = g
	t = g
	o = g
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	i = g
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	d = s
	e = t
g:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(i == v) != 0 {
		goto h
	}
	j = n
i:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto j
	}
	w = base.B2i32(j != 10)
k:
	if base.B2i32(W == 0)&w == 0 {
		goto l
	}
	y = j
m:
	ae = m.G1
	if ae == 0 {
		goto n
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
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = E
	s = I
	n = G
	t = F
	o = H
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 20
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
	i = Q
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if u != 0 {
		goto o
	}
	p = 0
p:
	d = p
	e = p + 32
	goto g
o:
	S = *(*int32)(unsafe.Add(a, uint32(u+12)))
	p = S
	goto p
h:
	m.StepsLeft = b - 1
	U = Fn4543(m, d, e)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		q = n
		r = 0
		goto a
	}
	j = U
	goto i
j:
	w = o
	goto k
l:
	k = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	l = k
u:
	ad = m.G1
	if base.B2i32(ad == 0)&base.B2i32(l == 10) != 0 {
		k = l
		goto q
	}
	y = l
	goto m
r:
	m.StepsLeft = b - 1
	Fn4544(m, h, d, e)
	a = m.M
	b = m.StepsLeft
	x = 1
	Z = m.G1
	if Z == x {
		q = k
		r = x
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	ab = Fn4543(m, d, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = k
		r = 2
		goto a
	}
	l = ab
	goto u
n:
	m.StepsLeft = b
	return y
}
func Fn4605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, f, S, T, U, V, n, z, A, o, W int32
	var X, Y, Z, aa, ab, ac, p, ad, ae, d, af, B, ag, ah, g, c int32
	var h, ai, C, aj, ak, q, al, D, r, s, am, E, an, ao, ap, aq int32
	var ar, i, as, at, au, av, t, u, v, F, aw, ax, ay, az, aA, aB int32
	var aC, G, aD, aE, e, w, x, aF, H, y, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, j, aP, aQ, aR, I, aS, aT, J, K, L, aU, aV, aW int32
	var aX, aY, aZ, k, a0, a1, a2 int32
	_ = aG
	l = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	n = l0
	z = l1
	A = l
	o = l
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	p = l
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	g = n
	c = z
	h = A
i:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(p == C) != 0 {
		goto j
	}
	q = h
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	r = q
	s = o
m:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
a:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = S
	z = V
	A = T
	o = U
	goto e
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = b
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto g
h:
	ae = m.G0
	d = ae - 32
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, uint32(n+8)))
	B = 16
	ag = *(*int32)(unsafe.Add(a, uint32(af+B)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag-20)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2894
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2908
	g = ah
	c = d
	h = d + B
	goto i
j:
	m.StepsLeft = b - 1
	aj = Fn4564(m, g, h)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		J = h
		K = o
		L = 0
		goto b
	}
	q = aj
	goto k
l:
	if q != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2896
	r = D
	s = c + 8
	goto m
n:
	E = 0
	an = m.G1
	if an == 2 {
		goto p
	}
	t = r
	u = 2897
	v = s
	F = E
q:
	aw = m.G1
	if aw == 2 {
		goto r
	}
	G = E
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	w = u
	x = F
u:
	aF = m.G1
	H = 0
	if base.B2i32(aF == H)|base.B2i32(G == H) != 0 {
		goto v
	}
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = 1
	aS = m.G1
	if aS == I {
		J = r
		K = s
		L = I
		goto b
	}
	goto a
p:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = as
	u = at
	v = au
	F = av
	goto q
y:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	goto c
r:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto s
t:
	aE = m.G0
	e = aE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	w = e + 8
	x = e
	goto u
v:
	y = 0
	m.StepsLeft = b - 1
	aG = Fn5196(m, t, 3216, y, w, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto y
	}
	goto w
x:
	m.G0 = x + 16
	goto c
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
}
func Fn4649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, P, Q, R, S, T, i, U, V, W, X, d, c, e, r, Y int32
	var Z, aa, ab, ac, ad, ae, f, af, E, ag, ah, g, ai, aj, F, ak int32
	var h, al, s, t, u, j, am, an, ao, G, v, w, ap, H, x, aq int32
	var ar, y, as, I, at, au, av, aw, ax, J, ay, az, z, K, aA, aB int32
	var aC, aD, aE, aF, aG, L, aH, aI, A, aJ, B, C, aK, N, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, O, aT, aU, aV, aW, aX, k, l, n, o int32
	var p, aY, aZ, a0, a1, a2, a3, q, a4, a5, a6 int32
	D = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	d = l0
	c = l1
	e = l2
	r = D
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	f = D
f:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(f == E) != 0 {
		goto g
	}
	g = r
h:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto i
	}
	h = e
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	u = d
	j = c
l:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 2) != 0 {
		goto m
	}
	G = u
n:
	v = G
	w = j
b:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	H = v
	x = w
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	y = H
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 3) != 0 {
		goto s
	}
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = U
	c = X
	e = V
	r = W
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = p
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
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
	f = ae
	goto f
g:
	m.StepsLeft = b - 1
	ag = Fn4638(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		k = d
		l = c
		n = e
		o = r
		p = 0
		goto a
	}
	g = ag
	goto h
i:
	m.StepsLeft = b - 1
	aj = Fn4668(m, d, c, e, g)
	a = m.M
	b = m.StepsLeft
	F = 1
	ak = m.G1
	if ak == F {
		k = d
		l = c
		n = e
		o = g
		p = F
		goto a
	}
	h = aj
	goto j
k:
	switch h {
	case 0:
	default:
		v = d
		w = c
		goto b
	case 2:
		H = d
		x = c
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s & 1
	if t != 0 {
		v = t
		w = s
		goto b
	}
	u = t
	j = s
	goto l
m:
	m.StepsLeft = b - 1
	an = Fn3881(m, j)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		k = u
		l = j
		n = h
		o = g
		p = 2
		goto a
	}
	G = an
	goto n
o:
	m.StepsLeft = b
	return h
q:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ar
	goto r
s:
	I = 0
	at = m.G1
	if at == 2 {
		goto v
	}
	z = y
	K = I
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	L = I
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	B = z
	C = K
A:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(L == N) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
E:
	aW = m.G1
	if aW == 1 {
		k = y
		l = x
		n = h
		o = g
		p = 3
		goto a
	}
	goto t
v:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	z = ay
	K = az
	goto w
F:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = C
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	goto E
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	L = aG
	goto y
z:
	aI = m.G0
	A = aI - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	B = aJ
	C = A
	goto A
B:
	m.StepsLeft = b - 1
	Fn2311(m, B, 16942522, C)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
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
}
func Fn4686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, z, A, B, C, D, e, E, F, G, H, c, d, f, l, I int32
	var J, K, L, N, O, P, g, Q, R, u, S, v, n, w, o, T int32
	var x, U, V, h, W, X, Y, i, j, Z, y, aa, ab, ac, ad, p int32
	var q, r, s, ae, af, ag, ah, ai, aj, k, ak, al, am int32
	t = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	d = l1
	f = l2
	l = t
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	g = t
e:
	Q = m.G1
	R = m.G1
	if R != 0 {
		goto f
	}
	u = base.B2i32(c < 2)
g:
	if Q|u == 0 {
		goto h
	}
	o = l
i:
	T = m.G1
	x = 0
	if base.B2i32(T == x)|base.B2i32(g == x) != 0 {
		goto j
	}
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	h = o
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	i = c
	j = d
o:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 2) != 0 {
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
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = E
	d = F
	f = G
	l = H
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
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
	g = P
	goto e
f:
	u = l
	goto g
h:
	if c == 2 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if S&-3 != 0 {
		goto v
	}
	v = 0
w:
	n = v
	w = base.B2i32(c == 3)
x:
	if w != 0 {
		h = n
		goto m
	}
	o = n
	goto i
u:
	n = 0
	w = 1
	goto x
v:
	v = 6
	goto w
j:
	m.StepsLeft = b - 1
	Fn6149(m, c, 2, 3)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		p = c
		q = d
		r = o
		s = 0
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	i = X
	j = Y
	goto o
p:
	m.StepsLeft = b - 1
	Fn4712(m, f)
	a = m.M
	b = m.StepsLeft
	y = 1
	aa = m.G1
	if aa == y {
		p = i
		q = j
		r = h
		s = y
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4679(m, f, j, i, h)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = i
		q = j
		r = h
		s = 2
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return 2
}
func Fn4729(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, W, X, Y, Z, n, aa, ab, ac, c, v, w, ad, ae, af int32
	var ag, ah, ai, aj, o, ak, x, d, al, am, p, f, an, y, z, ao int32
	var ap, aq, ar, as, A, at, au, e, B, av, aw, ax, ay, az, aA, aB int32
	var q, aC, g, aD, C, D, E, F, G, r, h, aE, H, aF, aG, s int32
	var aH, i, I, aI, aJ, J, aK, K, aL, L, N, O, aM, aN, aO, aP int32
	var aQ, aR, P, aS, aT, aU, j, aV, t, aW, aX, k, aY, aZ, Q, a0 int32
	var R, a1, S, T, U, a2, a3, a4, a5, a6, a7, u, a8, a9, ba int32
	l = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	c = l0
	v = l
	w = l
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	o = l
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	p = v
	f = w
k:
	an = m.G1
	y = 0
	if base.B2i32(an == y)|base.B2i32(o == y) != 0 {
		goto l
	}
	t = f
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	k = c
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	R = k
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = aa
	v = ab
	w = ac
	goto g
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = U
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	m.StepsLeft = b
	return 0
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = aj
	goto i
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	d = c + 4
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = al
	f = am
	goto k
d:
	switch c {
	case 0:
		d = 18598476
		goto a
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	if c&1 != 0 {
		goto u
	}
	x = 18599684
v:
	d = x
	goto a
t:
	d = 18598472
	goto a
s:
	d = 18598468
	goto a
u:
	x = 18598396
	goto v
l:
	z = 0
	ao = m.G1
	if ao == 2 {
		goto w
	}
	e = f
	B = z
x:
	av = m.G1
	if av == 2 {
		goto y
	}
	q = z
z:
	aC = m.G1
	if aC != 0 {
		goto A
	}
	g = base.B2i32(e&1 == 0)
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	r = e
	h = g
D:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(q == H) != 0 {
		goto E
	}
	s = r
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
	i = s
	I = h
H:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	K = i
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		S = c
		T = f
		U = 0
		goto c
	}
	t = j
	goto m
w:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = at
	B = au
	goto x
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	j = 0
	goto b
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto z
A:
	g = B
	goto B
C:
	if g != 0 {
		i = e
		I = g
		goto H
	}
	C = 0
	D = e >> 1
	E = C - D
	F = base.B2i32(D == -1073741824)
	if F != C {
		r = F
		h = E
		goto D
	}
	G = 1
	j = E<<(uint(G)%32) | G
	goto b
E:
	m.StepsLeft = b - 1
	aF = Fn1576(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		L = r
		N = h
		O = 0
		goto e
	}
	s = aF
	goto F
G:
	j = s
	goto b
I:
	m.StepsLeft = b - 1
	aJ = Fn1615(m, i)
	a = m.M
	b = m.StepsLeft
	J = 1
	aK = m.G1
	if aK == J {
		L = i
		N = I
		O = J
		goto e
	}
	K = aJ
	goto J
K:
	j = K
	goto b
n:
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = aX
	goto o
p:
	m.StepsLeft = b - 1
	aZ = Fn4730(m, p, t, k)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a0 = m.G1
	if a0 == Q {
		S = k
		T = t
		U = Q
		goto c
	}
	R = aZ
	goto q
r:
	m.StepsLeft = b
	return R
}
func Fn4766(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, T, U, V, W, X, v, Y, Z, b, w, aa, ab, ac, ad, ae int32
	var af, ag, x, ah, q, ai, aj, y, c, z, ak, al, am, an, ao, A int32
	var l, ap, aq, ar, as, at, f, au, av, aw, ax, ay, g, h, B, C int32
	var D, az, aA, aB, aC, aD, aE, aF, r, aG, aH, E, n, o, i, aI int32
	var F, aJ, G, aK, aL, j, aM, s, aN, aO, t, aP, aQ, H, u, aR int32
	var I, J, K, aS, L, N, O, aT, aU, aV, aW, aX, aY, k, aZ, a0 int32
	var a1, P, a2, Q, a3, a4, a5, R, e, a6, a7, a8, a9, ba, bb, bc int32
	var S, bd, be, bf int32
	p = 0
	T = m.G1
	if T == 2 {
		goto g
	}
	b = l0
	w = p
h:
	aa = m.G1
	if aa == 2 {
		goto i
	}
	x = p
j:
	ah = m.G1
	if ah != 0 {
		goto k
	}
	q = base.B2i32(b == 0)
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	c = q
	z = p
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	ao = m.G1
	A = 0
	if base.B2i32(ao == A)|base.B2i32(x == A) != 0 {
		goto q
	}
	Q = c
r:
	a3 = m.G1
	if Q|a3 == 0 {
		e = b
		goto a
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	R = b
t:
	e = R
a:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = Y
	w = Z
	goto h
v:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	m.StepsLeft = d
	return 0
i:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = ag
	goto j
k:
	q = w
	goto l
m:
	if q != 0 {
		e = b
		goto a
	}
	if b&3 != 0 {
		e = b
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj&31 != 15 {
		e = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c = y
	z = y & 1
	goto n
o:
	if z != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	if c&2 != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	switch al&31 - 10 {
	case 0:
		goto c
	default:
	case 5:
		goto w
	}
d:
	goto p
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am != 3 {
		e = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 3 {
		goto b
	}
	e = b
	goto a
c:
	if c == 3 {
		goto b
	}
	e = b
	goto a
q:
	l = 0
	ap = m.G1
	if ap == 2 {
		goto x
	}
	g = c
	h = 3
	B = l
	C = l
	D = l
y:
	az = m.G1
	if az == 2 {
		goto z
	}
	r = l
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	n = B
	o = C
	i = D
C:
	aI = m.G1
	if o != 0 {
		goto D
	}
	F = 1
E:
	if F != 0 {
		goto F
	}
	K = n
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = m.G1
	if a2 == 1 {
		goto v
	}
	Q = P
	goto r
x:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = au
	h = ay
	B = av
	C = aw
	D = ax
	goto y
f:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	P = 0
	goto e
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	r = aF
	goto A
B:
	aH = m.G0
	E = aH - 16
	m.G0 = E
	n = 6
	o = base.B2i32(g == h)
	i = E
	goto C
D:
	F = aI
	goto E
F:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(r == G) != 0 {
		goto I
	}
	j = n
J:
	aM = m.G1
	if aM != 0 {
		goto K
	}
	s = base.B2i32(j != 10)
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
N:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(r == 1) != 0 {
		goto O
	}
	H = j
P:
	u = H
Q:
	aR = m.G1
	if aR != 0 {
		goto R
	}
	if u&-3 != 0 {
		goto S
	}
	I = 0
T:
	J = I
U:
	K = J
	goto G
I:
	m.StepsLeft = d - 1
	aK = Fn6163(m, g, h)
	a = m.M
	d = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		L = n
		N = o
		O = 0
		goto f
	}
	j = aK
	goto J
K:
	s = o
	goto L
M:
	if s != 0 {
		u = j
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	goto N
O:
	t = 1
	m.StepsLeft = d - 1
	aP = Fn6295(m, g, 140, t, i)
	a = m.M
	d = m.StepsLeft
	aQ = m.G1
	if aQ == t {
		L = j
		N = s
		O = t
		goto f
	}
	H = aP
	goto P
R:
	J = u
	goto U
S:
	I = 6
	goto T
H:
	m.G0 = i + 16
	P = K
	goto e
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = a5
	goto t
u:
	m.StepsLeft = d
	return e
}
func Fn4795(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, R, S, T, U, V, I, W, X, d, s, Y, Z, aa, ab, ac int32
	var ad, ae, h, af, J, t, ag, ah, ai, aj, ak, u, al, am, an, i int32
	var K, v, ao, ap, aq, ar, as, at, au, j, av, aw, L, e, ax, N int32
	var ay, az, f, aA, k, aB, l, aC, aD, aE, n, aF, O, aG, aH, o int32
	var aI, aJ, aK, w, aL, aM, aN, x, y, z, aO, aP, aQ, aR, aS, aT int32
	var A, aU, aV, aW, aX, aY, P, aZ, a0, B, a1, p, q, a2, C, a3 int32
	var a4, c, a5, D, a6, a7, a8, r, a9, ba, bb, g, bc, E, F, G int32
	var bd, be, bf, bg, bh, bi, Q, bj, bk, bl int32
	var bm float64
	H = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	d = l0
	s = H
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	h = H
i:
	af = m.G1
	J = 0
	if base.B2i32(af == J)|base.B2i32(h == J) != 0 {
		goto j
	}
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	p = d
	q = s
m:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	c = p
o:
	a5 = m.G1
	if a5 != 0 {
		goto p
	}
	D = base.B2i32(c == 0)
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	r = c
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	g = r
a:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	X = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = W
	s = X
	goto g
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = G
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = F
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto i
j:
	t = 0
	ag = m.G1
	if ag == 2 {
		goto x
	}
	i = d
	K = t
	v = t
y:
	ao = m.G1
	if ao == 2 {
		goto z
	}
	j = t
A:
	av = m.G1
	if av == 0 {
		goto B
	}
	e = K
C:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(j == N) != 0 {
		goto D
	}
	f = i
E:
	aA = m.G1
	if aA != 0 {
		goto F
	}
	k = base.B2i32(f == -1)
G:
	aB = m.G1
	if aB == 0 {
		goto H
	}
	n = f
I:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
K:
	aH = m.G1
	if aH == 0 {
		goto L
	}
	o = n
d:
	aI = m.G1
	if aI == 0 {
		goto M
	}
	w = o
N:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
P:
	aN = m.G1
	if aN == 0 {
		goto Q
	}
e:
	aX = m.G1
	if aX == 1 {
		E = d
		F = s
		G = 0
		goto b
	}
	goto k
x:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = al
	K = an
	v = am
	goto y
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	goto e
z:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto A
B:
	aw = m.G0
	L = aw - 16
	m.G0 = L
	e = L
	goto C
D:
	m.StepsLeft = b - 1
	ay = Fn1944(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = i
		y = v
		z = 0
		goto c
	}
	f = ay
	goto E
F:
	k = v
	goto G
H:
	if k != 0 {
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		n = aE
		goto I
	}
	if 3 <= uint32(f) {
		goto R
	}
S:
	m.G0 = e + 16
	goto e
R:
	m.StepsLeft = b - 1
	l = Fn1951(m, f)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aC != 1 {
		o = l
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn1941(m, l)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		o = l
		goto d
	}
	goto S
J:
	m.StepsLeft = b - 1
	Fn2311(m, n, 16792988, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aG = m.G1
	if aG == O {
		x = n
		y = k
		z = O
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[76]))
	w = aK
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, w, 16805683, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		x = w
		y = k
		z = 2
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = d + 12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aZ&32 != 0 {
		goto T
	}
	B = P
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = B + a1
	q = B
	goto m
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	B = a0
	goto U
n:
	C = 1
	m.StepsLeft = b - 1
	a3 = Fn4770(m, q, p, 0, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == C {
		E = p
		F = q
		G = C
		goto b
	}
	c = a3
	goto o
p:
	D = q
	goto q
r:
	if D != 0 {
		g = c
		goto a
	}
	if c&3 != 0 {
		g = c
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 4 {
		g = c
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(c+8)))
	if base.F64_eq(bm, float64(0)) != 0 {
		g = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[77]))
	r = a8
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, r, 16777833, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		E = r
		F = D
		G = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return g
}
func Fn4827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a2, a3, a4, a5, a6, s, a7, a8, a9, g, E, F, ba, bb, bc int32
	var bd, be, bf, bg, G, bh, H, h, t, bi, f, bj, i, bk, u, j int32
	var bl, k, v, bm, I, J, bn, bo, w, l, bp, K, x, L, c, y int32
	var N, O, P, Q, R, S, T, U, z, bq, br, bs, bt, bu, bv, A int32
	var bw, bx, by int32
	var V, W, X, Y, Z, aa, B, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, C, ar, as, at, d, bz, au, bA, av int64
	var bB, aw, bC, ax, bD, ay, bE, az, bF, D, aA, n, aB, aC, o, aD int64
	var e, aE, aF, p, aG, aH, aI, aJ, q, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	r = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	g = l0
	E = r
	F = r
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	G = r
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	h = E
	t = F
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	k = g
	v = h
p:
	bm = m.G1
	I = 0
	if base.B2i32(bm == I)|base.B2i32(G == I) != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	w = k
	l = v
b:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = a7
	E = a8
	F = a9
	goto j
u:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = J
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = t
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	m.StepsLeft = b
	return 0
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	G = bg
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	h = base.B2i32(H == 0)
	t = H
	goto n
o:
	if h != 0 {
		j = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bj = base.B2i32(f == 0)
	if f == 0 {
		j = bj
		goto a
	}
	i = f + 12
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bk&32 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		w = f
		l = u
		goto b
	}
	j = u
a:
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	k = bl
	v = j
	goto p
v:
	if i == 0 {
		j = i
		goto a
	}
	w = f
	l = i
	goto b
q:
	J = 0
	m.StepsLeft = b - 1
	Fn2311(m, k, 16817506, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto u
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	V = *(*int64)(unsafe.Add(a, _consts[78]))
	W = V ^ 7816392313619706465
	X = V ^ 8317987319222330741
	L = x & -8
	c = l + L
	Y = *(*int64)(unsafe.Add(a, _consts[79]))
	Z = Y ^ 8387220255154660723
	aa = Y ^ 7237128888997146477
	if L != 0 {
		goto w
	}
	C = aa
	ar = W
	as = X
	at = Z
x:
	d = base.I64_extend_i32_u(x) << 56
	switch x&7 - 1 {
	case 0:
		az = d
		goto c
	case 1:
		ay = d
		goto d
	case 2:
		ax = d
		goto e
	case 3:
		aw = d
		goto f
	case 4:
		av = d
		goto g
	case 5:
		au = d
		goto h
	case 6:
		goto y
	default:
		D = d
	}
z:
	aA = D ^ at
	n = 16
	aB = ar + aA
	aC = base.I64_rotl(aA, n) ^ aB
	o = 21
	aD = C + as
	e = 32
	aE = aC + base.I64_rotl(aD, e)
	aF = base.I64_rotl(aC, o) ^ aE
	p = 13
	aG = aD ^ base.I64_rotl(C, p)
	aH = aB + aG
	aI = base.I64_rotl(aH, e) ^ 255 + aF
	aJ = base.I64_rotl(aF, n) ^ aI
	q = 17
	aK = aH ^ base.I64_rotl(aG, q)
	aL = aK + (D ^ aE)
	aM = base.I64_rotl(aL, e) + aJ
	aN = base.I64_rotl(aJ, o) ^ aM
	aO = aL ^ base.I64_rotl(aK, p)
	aP = aO + aI
	aQ = base.I64_rotl(aP, e) + aN
	aR = base.I64_rotl(aN, n) ^ aQ
	aS = base.I64_rotl(aO, q) ^ aP
	aT = aS + aM
	aU = base.I64_rotl(aT, e) + aR
	aV = base.I64_rotl(aR, o) ^ aU
	aW = base.I64_rotl(aS, p) ^ aT
	aX = aW + aQ
	aY = base.I64_rotl(aX, e) + aV
	aZ = base.I64_rotl(aW, q) ^ aX
	a0 = base.I64_rotl(aZ, p) ^ (aZ + aU)
	a1 = a0 + aY
	O = K + base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(aV, n)^aY, o)^base.I64_rotl(a0, q)^base.I64_rotl(a1, e)^a1)
	P = int32(uint32(O*-862048943)>>15) | O*1520566272 ^ K
	Q = int32(uint32(P*461845907)>>21) | P*967612416
	R = 16
	S = (int32(uint32(Q)>>(uint(R)%32)) ^ Q) * -2048144789
	T = (int32(uint32(S)>>13) ^ S) * -1028477387
	U = int32(uint32(T)>>(uint(R)%32)) ^ T
	z = 1
	m.StepsLeft = b
	return (int32(uint32(U)>>(uint(z)%32))&1073741824|U&1073741823)<<(uint(z)%32) | z
w:
	y = l
	B = aa
	ab = W
	ac = X
	ad = Z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(y)))
	af = ae ^ ad
	ag = af + ab
	ah = B + ac
	ai = ah ^ base.I64_rotl(B, int64(13))
	aj = ag + ai
	ak = aj ^ base.I64_rotl(ai, int64(17))
	al = base.I64_rotl(af, int64(16)) ^ ag
	am = 32
	an = al + base.I64_rotl(ah, am)
	ao = base.I64_rotl(al, int64(21)) ^ an
	ap = base.I64_rotl(aj, am)
	aq = ae ^ an
	N = y + 8
	if N != c {
		y = N
		B = ak
		ab = ap
		ac = aq
		ad = ao
		goto A
	}
	C = ak
	ar = ap
	as = aq
	at = ao
	goto x
c:
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = az | bF
	goto z
d:
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	az = bE<<8 | ay
	goto c
e:
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ay = bD<<16 | ax
	goto d
f:
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ax = bC<<24 | aw
	goto e
g:
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aw = bB<<32 | av
	goto f
h:
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	av = bA<<40 | au
	goto g
y:
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	au = bz<<48 | d
	goto h
}
func Fn4836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, K, f, s, t, g, u, v, h, i, d, L, j, w, x int64
	var k, l, N, y, z, A int64
	var B, O, P, Q, R, S, n, T, c, U, V, W, X, Y, Z, aa int32
	var o, ab, C, ac, ad, D, ae, af, ag, e, ah, E, ai, aj, p, ak int32
	var F, G, al, H, I, am, an, ao, ap, aq, ar, q, as, at, au int32
	r = 0
	B = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l1
	f = r
	s = r
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	o = B
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	g = s
	C = B
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	i = f
	d = g
j:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(o == D) != 0 {
		goto k
	}
	j = i
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = j
	l = d
n:
	ag = m.G1
	if ag != 0 {
		goto o
	}
	e = 1
p:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	y = k
r:
	aj = m.G1
	if base.B2i32(aj == 0)&base.B2i32(uint64(l) < uint64(y)) != 0 {
		G = e
		goto s
	}
	p = e
a:
	ak = m.G1
	if ak != 0 {
		goto t
	}
	F = 0
u:
	G = F
s:
	al = m.G1
	if al == 0 {
		goto v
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
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int64)(unsafe.Add(a, uint32(n)+4))
	K = *(*int64)(unsafe.Add(a, uint32(n)+12))
	c = T
	f = K
	s = J
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = z
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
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
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	g = t
	C = base.B2i32(t != 0)
	goto h
i:
	if C != 0 {
		k = f
		l = g
		goto n
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	v = *(*int64)(unsafe.Add(a, _consts[80]))
	if u == 0 {
		goto w
	}
	h = u
x:
	if h == 0 {
		goto y
	}
	i = v
	d = h
	goto j
w:
	h = v
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = -1
	p = c
	goto a
k:
	m.StepsLeft = b - 1
	L = Fn5646(m)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = c
		z = i
		A = d
		I = 0
		goto b
	}
	j = L
	goto l
m:
	w = j + d
	if uint64(w) < uint64(d) {
		goto z
	}
	x = w
A:
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	p = c
	goto a
z:
	x = -1
	goto A
o:
	e = c
	goto p
q:
	m.StepsLeft = b - 1
	N = Fn5646(m)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		H = e
		z = k
		A = l
		I = E
		goto b
	}
	y = N
	goto r
t:
	F = p
	goto u
v:
	m.StepsLeft = b
	return G
}
func Fn4840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ae, af, ag, ah, ai, u, aj, ak, al, G, H, I, am, an, ao int32
	var ap, aq, ar, as, v, at, g, au, d, av, aw, ax, ay, J, az, aA int32
	var w, aB, K, aC, x, aD, aE, L, i, aF, N, O, y, aG, aH, j int32
	var c, e, f, aI, aJ, aK, aL, k, aM, aN, aO, l, n, o, aP, P int32
	var aQ, aR, aS, aT, aU, z, aV, aW, aX, p, A, q, aY, aZ, a0, a1 int32
	var a2, a3, a4, B, a5, Q, a6, a7, r, a8, R, a9, ba, S, T, bb int32
	var bc, bd, be, bf, bg, C, bh, bi, bj, U, bk, V, s, t, h, bl int32
	var W, X, Y, bm, bn, D, bo, Z, bp, bq, aa, ab, ac, ad, br, bs int32
	var bt, bu, bv, bw, E, bx, by, bz int32
	F = 0
	ae = m.G1
	if ae == 2 {
		goto h
	}
	G = l0
	H = l1
	I = F
i:
	am = m.G1
	if am == 2 {
		goto j
	}
	v = F
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	c = G
	e = H
	f = I
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	l = c
	n = e
	o = f
o:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(v == P) != 0 {
		goto p
	}
	V = o
q:
	s = l
	t = n
	h = V
a:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	W = s
	X = t
	Y = h
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	D = W
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+8))
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = aj
	H = al
	I = ak
	goto i
c:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	m.StepsLeft = b
	return 0
j:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = as
	goto k
l:
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	au = *(*int32)(unsafe.Add(a, uint32(g+8)))
	d = au
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto z
	}
A:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay&2147418113 == 1717960705 {
		goto B
	}
	J = d + 28
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if uint32(J) < uint32(az+aA<<2) {
		d = J
		goto y
	}
d:
	N = g + 52
C:
	O = 2
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	if y == 0 {
		j = O
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if aG&61440 != 8192 {
		j = O
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y+12)))
	j = aH
e:
	c = j
	e = base.B2i32(j == 2)
	f = 2
	goto m
b:
	aF = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if aF == i {
		goto d
	}
	N = i - 8
	goto C
B:
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if L == 0 {
		goto d
	}
	i = L
	goto b
D:
	w = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aB&2 != 0 {
		i = w
		goto b
	}
	K = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(K-4)))
	x = aC & -4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aD&2 == 0 {
		K = x
		goto E
	}
	i = x
	goto b
z:
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aw != 0 {
		goto D
	}
	goto A
n:
	if e != 0 {
		s = c
		t = e
		h = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aJ == 0 {
		W = c
		X = e
		Y = f
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aK <= 0 {
		s = c
		t = e
		h = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	k = *(*int32)(unsafe.Add(a, uint32(aL)))
	if k == -1 {
		s = c
		t = k
		h = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	l = aO - k
	n = k
	o = aM
	goto o
p:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	p = o
	A = n
	q = l
G:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	B = 0
I:
	a5 = m.G1
	Q = 0
	if base.B2i32(a5 == Q)|base.B2i32(B == Q) != 0 {
		goto J
	}
	r = q
K:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(B == 1) != 0 {
		goto L
	}
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G1
	if bk == 1 {
		aa = l
		ab = n
		ac = o
		ad = 0
		goto c
	}
	V = U
	goto q
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = aV
	A = aW
	q = aX
	goto G
g:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = T
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	U = 0
	goto f
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	B = a4
	goto I
J:
	m.StepsLeft = b - 1
	a6 = Fn5305(m, p, A, q)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		S = q
		T = 0
		goto g
	}
	r = a6
	goto K
L:
	m.StepsLeft = b - 1
	Fn5291(m, r, p)
	a = m.M
	b = m.StepsLeft
	R = 1
	a9 = m.G1
	if a9 == R {
		S = r
		T = R
		goto g
	}
	goto M
N:
	U = r
	goto f
r:
	m.StepsLeft = b
	return h
t:
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	D = bn
	goto u
v:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bp = m.G1
	if bp == Z {
		aa = D
		ab = X
		ac = Y
		ad = Z
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, u, T, U, v, c, V, W, X, Y, Z, aa int32
	var ab, e, ac, g, ad, ae, w, af, h, x, p, ag, y, ah, ai, aj int32
	var ak, al, am, an, d, ao, ap, aq, ar, as, at, au, z, av, aw, ax int32
	var A, i, ay, B, C, az, aA, D, aB, aC, aD, aE, aF, aG, E, aH int32
	var aI, aJ, aK, aL, q, aM, j, aN, aO, F, aP, r, aQ, f, aR, aS int32
	var aT, aU, aV, aW, aX, aY, k, aZ, a0, a1, a2, a3, a4, a5, a6, G int32
	var a7, a8, H, a9, ba, bb, bc, bd, be, I, bf, bg, bh, bi, bj, J int32
	var bk, K, s, t, bl, bm, bn, L, bo, l, n, o, bp, bq, br, bs int32
	var bt, bu, N, bv, bw, bx int32
	O = m.G1
	if O == 2 {
		goto f
	}
	v = l0
	c = l1
g:
	V = m.G1
	if V == 2 {
		goto h
	}
	e = 0
i:
	ac = m.G1
	if ac != 0 {
		goto j
	}
	g = base.B2i32(c&255 == 14)
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	p = g
m:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(e == y) != 0 {
		goto n
	}
	j = p
o:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	r = j
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	f = r
b:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	K = c
t:
	s = f
	t = K
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	L = s
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = T
	c = U
	goto g
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = o
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	m.StepsLeft = b
	return 0
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto i
j:
	g = v
	goto k
l:
	if g != 0 {
		x = g
		goto y
	}
	ae = base.B2i32(c == 0)
	if c == 0 {
		f = ae
		goto b
	}
	w = c & 3
	if w != 0 {
		f = w
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	h = af&31 - 5
	switch h {
	case 0:
		s = h
		t = c
		goto u
	default:
		f = h
		goto b
	case 15:
		x = h
	}
y:
	p = x
	goto m
n:
	ah = m.G1
	if ah == 2 {
		goto z
	}
	d = c
A:
	ao = m.G1
	if ao == 2 {
		goto B
	}
	z = 0
C:
	av = m.G1
	if av == 0 {
		goto D
	}
	i = d
E:
	ay = m.G1
	B = 0
	if base.B2i32(ay == B)|base.B2i32(z == B) != 0 {
		goto F
	}
	D = i
G:
	aB = m.G1
	if aB == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = m.G1
	if aM == 1 {
		l = p
		n = c
		o = 0
		goto a
	}
	j = q
	goto o
z:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	d = an
	goto A
I:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + E
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + E
	q = 0
	goto c
B:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto C
D:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw&31 == 20 {
		ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
		q = ax
		goto c
	}
d:
	if 43775 < uint32(d) {
		goto J
	}
	A = 8
K:
	i = int32(uint32(d) >> (uint(A) % 32))
	goto E
J:
	A = 12
	goto K
F:
	C = 0
	m.StepsLeft = b - 1
	az = Fn5573(m, i, C)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto I
	}
	D = az
	goto G
H:
	q = D
	goto c
p:
	m.StepsLeft = b - 1
	aO = Fn4833(m, j)
	a = m.M
	b = m.StepsLeft
	F = 1
	aP = m.G1
	if aP == F {
		l = j
		n = c
		o = F
		goto a
	}
	r = aO
	goto q
r:
	m.StepsLeft = b
	return r
s:
	aS = m.G1
	if aS == 2 {
		goto L
	}
	k = c
M:
	aZ = m.G1
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	G = 0
O:
	if base.B2i32(aZ == 0)|base.B2i32(G == 0) != 0 {
		goto P
	}
	H = k
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		l = f
		n = c
		o = 2
		goto a
	}
	K = J
	goto t
L:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	k = aY
	goto M
S:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + I
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = k
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + I
	J = 0
	goto e
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto O
P:
	m.StepsLeft = b - 1
	a7 = Fn4071(m, k, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto S
	}
	H = a7
	goto Q
R:
	J = H
	goto e
v:
	m.StepsLeft = b - 1
	bm = Fn4833(m, t)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		l = s
		n = t
		o = 3
		goto a
	}
	L = bm
	goto w
x:
	m.StepsLeft = b
	return L
}
func Fn4863(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ao, ap, aq, ar, as, H, at, au, h, I, av, aw, ax, ay, az int32
	var aA, aB, i, aC, J, K, j, aD, w, L, N, aE, aF, O, aG, k int32
	var aH, P, Q, aI, aJ, R, aK, S, aL, T, l, aM, n, aN, aO, aP int32
	var aQ, aR, o, aS, aT, aU, aV, e, U, V, W, aW, aX, aY, aZ, a0 int32
	var a1, a2, x, a3, a4, X, a5, p, q, y, a6, Y, a7, a8, d, a9 int32
	var z, ba, A, bb, bc, Z, bd, be, bf, bg, aa, ab, ac, bh, bi, bj int32
	var bk, bl, bm, r, bn, bo, bp, ad, ae, bq, s, br, f, bs, bt, bu int32
	var bv, bw, t, bx, by, bz, bA, g, af, ag, ah, bB, bC, bD, bE, bF int32
	var bG, bH, ai, bI, bJ, B, C, aj, c, D, ak, al, bK, bL, E, bM int32
	var am, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, u, bX, bY, bZ, b0 int32
	var b1, F, G, b2, b3, b4, b5, b6, b7, an, b8, b9, ca int32
	_, _ = bc, bN
	v = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	h = l0
	I = v
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	i = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	K = v
	j = I
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	k = h
n:
	aH = m.G1
	P = 0
	if base.B2i32(aH == P)|base.B2i32(i == P) != 0 {
		goto o
	}
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	R = k
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	l = R
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	s = l
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	au = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = at
	I = au
	goto h
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = G
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(an))) = F
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = j
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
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
	i = aB
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	K = base.B2i32(J == 0)
	j = J
	goto l
m:
	if K != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if w == 0 {
		goto b
	}
	L = w + 12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	aE = base.B2i32(N&32 == 0)
	if N&32 == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	O = aF
A:
	if O != 0 {
		R = aE
		goto r
	}
b:
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aG
	goto n
z:
	O = L
	goto A
o:
	Q = 0
	m.StepsLeft = b - 1
	Fn2311(m, k, 16817506, Q)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		F = k
		G = Q
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(j+68)))
	if S == 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S+12)))
	T = aL
C:
	l = T
	goto t
B:
	T = 0
	goto C
u:
	n = 0
	aN = m.G1
	if aN == 2 {
		goto D
	}
	e = l
	U = n
	V = n
	W = n
E:
	aW = m.G1
	if aW == 2 {
		goto F
	}
	x = n
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
	p = U
	q = V
	y = W
I:
	a6 = m.G1
	Y = 0
	if base.B2i32(a6 == Y)|base.B2i32(x == Y) != 0 {
		goto J
	}
	d = p
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	z = q
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	A = z
O:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(x == 1) != 0 {
		goto P
	}
Q:
	be = m.G1
	if be == 0 {
		goto R
	}
c:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 1
	bq = m.G1
	if bq == ae {
		F = l
		G = ae
		goto a
	}
	s = ad
	goto v
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aS
	U = aV
	V = aT
	W = aU
	goto E
e:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	ad = 0
	goto d
F:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x = a2
	goto G
H:
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	if 4 < uint32(e) {
		goto T
	}
	X = 48
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	p = a5
	q = a4
	y = X
	goto I
T:
	X = 44
	goto U
J:
	m.StepsLeft = b - 1
	a7 = Fn2662(m, p, q, 8, y)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aa = p
		ab = q
		ac = 0
		goto e
	}
	d = a7
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2
	z = base.B2i32(uint32(e) < 5)
	goto M
N:
	if z != 0 {
		goto c
	}
	A = d + 12
	goto O
P:
	m.StepsLeft = b - 1
	bc = Fn5172(m, A, 17839016, e)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bd = m.G1
	if bd == Z {
		aa = d
		ab = A
		ac = Z
		goto e
	}
	goto Q
R:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf | 32768
	goto c
S:
	ad = d
	goto d
w:
	f = 0
	bs = m.G1
	if bs == 2 {
		goto V
	}
	g = j
	af = f
	ag = f
	ah = f
W:
	bB = m.G1
	if bB == 2 {
		goto X
	}
	ai = f
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	c = af
	D = ag
	ak = ah
	al = f
aa:
	bK = m.G1
	if bK == 0 {
		goto ab
	}
	E = g
ac:
	bM = m.G1
	am = 0
	if base.B2i32(bM == am)|base.B2i32(ai == am) != 0 {
		goto ad
	}
ae:
	bP = m.G1
	if bP != 0 {
	}
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b0 = m.G1
	if b0 == 1 {
		F = s
		G = 2
		goto a
	}
	goto x
V:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = bx
	af = by
	ag = bA
	ah = bz
	goto W
ah:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	goto f
X:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ai = bH
	goto Y
Z:
	bJ = m.G0
	B = bJ - 32
	m.G0 = B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(g+68)))
	c = B
	D = aj
	ak = C
	al = base.B2i32(aj == C)
	goto aa
ab:
	if al != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3157
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	bL = *(*int32)(unsafe.Add(a, uint32(g+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bL
	E = c + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	bN = Fn5197(m, D, 3163, E)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ah
	}
	goto ae
ag:
	m.G0 = c + 32
	goto f
y:
	m.StepsLeft = b
	return s
}
func Fn4864(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, U, V, W, X, Y, z, Z, c, aa, ab, ac, ad, ae, af, ag int32
	var l, ah, A, n, B, ai, f, C, aj, ak, o, al, p, D, am, E int32
	var q, an, F, r, ao, ap, aq, ar, as, s, at, au, G, H, av, aw int32
	var ax, ay, az, aA, aB, t, aC, aD, aE, g, u, aF, I, aG, aH, d int32
	var aI, aJ, J, aK, aL, K, L, aM, aN, aO, aP, aQ, aR, v, aS, aT int32
	var aU, N, aV, w, aW, h, aX, aY, x, aZ, O, a0, a1, P, Q, a2 int32
	var a3, a4, a5, a6, a7, R, a8, a9, ba int32
	var bb, e, S, i, bc, y, j, T float64
	var bd int64
	k = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	e = float64(0)
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	l = k
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	n = k
	B = k
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	p = c
	D = n
	i = e
l:
	am = m.G1
	if D != 0 {
		goto m
	}
	E = 1
n:
	q = 0
	an = m.G1
	if base.B2i32(an == q)|base.B2i32(l == q) != 0 {
		goto o
	}
	F = q
p:
	if F != 0 {
		goto q
	}
	w = p
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	h = w
	j = i
a:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	x = h
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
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
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	bb = *(*float64)(unsafe.Add(a, uint32(z)+4))
	c = Z
	e = bb
	goto f
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Q
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	*(*float64)(unsafe.Add(a, uint32(R)+4)) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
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
	l = ag
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = base.B2i32(A == 0)
	B = A
	goto j
k:
	if n != 0 {
		h = c
		j = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		h = f
		j = e
		goto a
	}
	C = f + 12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aj&32 != 0 {
		goto y
	}
	o = C
z:
	al = base.B2i32(o == 0)
	if o == 0 {
		h = al
		j = e
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(B+384)))
	S = base.F64_div(base.F64_convert_i64_u(bd), float64(1e+09))
	p = 2
	D = base.F64_eq(S, float64(0))
	i = S
	goto l
y:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	o = ak
	goto z
m:
	E = am
	goto n
o:
	F = E
	goto p
q:
	r = 0
	ao = m.G1
	if ao == 2 {
		goto A
	}
	y = i
	G = r
	H = r
B:
	av = m.G1
	if av == 2 {
		goto C
	}
	t = r
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	g = G
	u = H
F:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(t == I) != 0 {
		goto G
	}
	d = g
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
J:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto K
	}
L:
	aL = m.G1
	if aL == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		P = p
		T = i
		Q = 0
		goto b
	}
	w = N
	goto r
A:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	bc = *(*float64)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)+8))
	y = bc
	G = au
	H = at
	goto B
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	N = 0
	goto c
C:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = aB
	goto D
E:
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	g = aE
	u = aD
	goto F
G:
	m.StepsLeft = b - 1
	aG = Fn2662(m, g, u, 4, 16)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		K = g
		L = 0
		goto d
	}
	d = aG
	goto H
I:
	*(*float64)(unsafe.Add(a, uint32(d+8))) = y
	goto J
K:
	m.StepsLeft = b - 1
	Fn6011(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aK = m.G1
	if aK == J {
		K = d
		L = J
		goto d
	}
	goto L
M:
	N = d
	goto c
s:
	m.StepsLeft = b
	return w
t:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aY
	goto u
v:
	m.StepsLeft = b - 1
	Fn2311(m, x, 16817506, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a0 = m.G1
	if a0 == O {
		P = x
		T = j
		Q = O
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Q, R, S, T, U, d, V, W, X, Y, Z, aa, j, c, r int32
	var e, w, x, ab, ac, ad, ae, af, ag, ah, s, ai, aj, k, ak, l int32
	var al, y, n, am, t, f, z, A, B, C, u, D, E, F, v, G int32
	var H, an, h, I, ao, ap, o, p, aq, J, ar, as, i, at, K, au int32
	var av, L, aw, N, ax, O, P, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	q = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	j = l0
	c = l1
	r = l2
	e = l3
	w = q
	x = q
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = q
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	o = w
	p = x
i:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(s == J) != 0 {
		goto j
	}
	i = o
k:
	at = m.G1
	K = 0
	if base.B2i32(at == K)&base.B2i32(i < K) != 0 {
		goto l
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
	N = j
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = V
	c = aa
	r = W
	e = X
	w = Y
	x = Z
	goto e
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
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
	s = ah
	goto g
h:
	if c&3 == 0 {
		f = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 0 {
		goto p
	}
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ak == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if al == 0 {
		h = l
		goto b
	}
	y = 3
	n = c + y
	if n&y == 0 {
		f = n
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am == 0 {
		h = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto b
	}
	f = t
a:
	z = f - 5
	A = f - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	u = A + B
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = u
		goto q
	}
	F = C
	v = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if an != 0 {
		F = H
		v = v + G
		goto r
	}
	h = H
b:
	I = h - c
s:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	o = ap
	p = I + c
	goto i
p:
	I = 0
	goto s
j:
	m.StepsLeft = b - 1
	ar = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 17974700, c, p)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = o
		P = 0
		goto c
	}
	i = ar
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = p
	*(*int32)(unsafe.Add(a, uint32(e+40))) = c
	m.StepsLeft = b
	return i
m:
	m.StepsLeft = b - 1
	av = Fn5028(m, j, i, r, 0, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		O = i
		P = L
		goto c
	}
	N = av
	goto n
o:
	m.StepsLeft = b
	return N
}
func Fn5225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ac, ad, ae, af, ag, v, ah, ai, aj, i, f, I, ak, al, am int32
	var an, ao, ap, aq, w, ar, as, J, c, at, K, x, au, L, av, aw int32
	var j, ax, ay, k, az, l, aA, aB, aC, aD, aE, n, aF, aG, aH, aI int32
	var e, y, g, N, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, h, O int32
	var aS, p, d, aT, q, aU, P, aV, aW, z, aX, Q, A, aY, aZ, r int32
	var a0, s, a1, R, a2, S, a3, a4, B, T, a5, t, a6, a7, a8, U int32
	var a9, C, V, ba, bb, bc, W, D, E, F, bd, be, bf, bg, bh, bi int32
	var u, bj, bk, bl, X, Y, bm, Z, bn, aa, ab, bo, bp, bq, br, bs int32
	var bt, G, bu, bv, bw int32
	H = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	i = l0
	f = l1
	I = H
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	w = H
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	c = I
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	x = i
l:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(w == L) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	j = x
b:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	k = j
q:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
	Z = k
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = ah
	f = ai
	I = aj
	goto f
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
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
	w = aq
	goto h
i:
	as = m.G0
	J = as - 32
	m.G0 = J
	c = J
	goto j
k:
	if i != 0 {
		j = i
		goto b
	}
	K = 16957783
	if f == 0 {
		j = K
		goto b
	}
	x = K
	goto l
m:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		aa = x
		ab = 0
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	k = c + 12
	goto q
r:
	l = 0
	aA = m.G1
	if aA == 2 {
		goto u
	}
	e = k
	y = l
	g = l
	N = l
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	o = l
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	p = y
	d = N
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	q = p
B:
	aU = m.G1
	P = 0
	if base.B2i32(aU == P)|base.B2i32(o == P) != 0 {
		goto C
	}
	z = g
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
F:
	Q = q
	A = z
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	r = Q
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	s = r
K:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(o == 1) != 0 {
		goto L
	}
M:
	S = s
N:
	a3 = m.G1
	if a3 == 0 {
		goto O
	}
	B = S
P:
	T = A
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	t = T
S:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(o == 2) != 0 {
		goto T
	}
	U = t
U:
	a9 = m.G1
	if a9 == 0 {
		goto V
	}
	V = U
W:
	ba = m.G1
	if ba == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bm = m.G1
	if bm == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
u:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aF
	y = aI
	g = aG
	N = aH
	goto v
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	X = 0
	goto d
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto x
y:
	aR = m.G0
	h = aR - 16
	m.G0 = h
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(y)
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	p = base.B2i32(O <= aS)
	d = h
	goto z
A:
	if p != 0 {
		Q = p
		A = g
		goto G
	}
	q = e + 16
	goto B
C:
	m.StepsLeft = b - 1
	aV = Fn5216(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		D = q
		E = g
		F = 0
		goto a
	}
	z = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	goto F
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	r = aZ
	goto I
J:
	if r != 0 {
		S = r
		goto N
	}
	s = d + 4
	goto K
L:
	m.StepsLeft = b - 1
	Fn6585(m, s)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		D = s
		E = A
		F = R
		goto a
	}
	goto M
O:
	m.StepsLeft = b - 1
	a4 = Fn6415(m)
	a = m.M
	b = m.StepsLeft
	B = a4
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	t = d + 8
	goto S
T:
	m.StepsLeft = b - 1
	a7 = Fn5194(m, B, e, 3222, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		D = B
		E = t
		F = 2
		goto a
	}
	U = a7
	goto U
V:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 10 {
		T = C
		goto Q
	}
	V = C
	goto W
X:
	bb = *(*int32)(unsafe.Add(a, _consts[45]))
	if bb == 0 {
		goto Y
	}
	W = V
Z:
	m.G0 = d + 16
	X = W
	goto d
Y:
	m.StepsLeft = b - 1
	Fn6588(m, d+4)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = bc
	goto Z
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return Z
}
func Fn5323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, J, K, L, N, e, O, P, Q, R, S, T, c, f, q int32
	var r, s, t, U, V, W, X, Y, Z, aa, u, ab, v, ac, ad, w int32
	var x, y, ae, af, z, ag, i, j, k, h, A, ah, ai, B, aj, ak int32
	var C, al, l, n, D, am, an, E, o, F, G, H, p, ao, ap, aq int32
	var ar, as, at, au, g, av, aw, ax int32
	d = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	f = l1
	q = d
	r = d
	s = d
	t = d
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	u = d
e:
	ab = m.G1
	if ab != 0 {
		goto f
	}
	v = c + 12
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto g
	}
	w = v
h:
	x = f + 12
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ae&32 != 0 {
		goto i
	}
	z = x
j:
	ag = *(*int32)(unsafe.Add(a, uint32(f+8)))
	i = y
	j = w
	k = z
	h = 1
	A = base.B2i32(y != ag)
k:
	ah = m.G1
	if A&base.B2i32(ah == 0) != 0 {
		p = h
		goto a
	}
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(u == B) != 0 {
		goto l
	}
	C = c
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	H = h
o:
	p = H
a:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = O
	f = P
	q = T
	r = Q
	s = R
	t = S
	goto c
q:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = b
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	u = aa
	goto e
f:
	i = q
	j = r
	k = s
	h = t
	A = d
	goto k
g:
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	z = af
	goto j
l:
	m.StepsLeft = b - 1
	aj = Fn5324(m, c, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto q
	}
	C = aj
	goto m
n:
	if C == 0 {
		p = h
		goto a
	}
	if i != 0 {
		goto r
	}
s:
	G = 0
t:
	H = base.B2i32(G != 0)
	goto o
r:
	l = j
	n = k
	D = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = am - an
	if E != 0 {
		G = E
		goto t
	}
	o = 1
	F = D - o
	if F != 0 {
		l = l + o
		n = n + o
		D = F
		goto u
	}
	goto s
p:
	m.StepsLeft = b
	return p
}
func Fn5328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, z, A, B, C, e, D, E, F, G, H, c, p, q, r int32
	var s, I, J, K, L, N, O, P, h, Q, t, R, S, T, U, V int32
	var u, i, j, k, l, W, v, X, Y, f, Z, w, aa, ab, ac, ad int32
	var x, ae, n, o, af, ag, ah, ai, aj, ak, g, al, am, an int32
	d = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	p = d
	q = d
	r = d
	s = d
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	h = d
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	i = p
	j = q
	k = r
	l = s
g:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(h == v) != 0 {
		goto h
	}
	f = i
i:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(h == 1) != 0 {
		goto j
	}
k:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 2) != 0 {
		goto l
	}
	x = c
m:
	ae = m.G1
	if ae == 0 {
		goto n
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
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = D
	p = H
	q = E
	r = F
	s = G
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = o
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 20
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
	h = P
	goto e
f:
	t = c + 12
	R = *(*int32)(unsafe.Add(a, _consts[48]))
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if U&32 != 0 {
		goto o
	}
	u = t
p:
	i = u
	j = T
	k = R
	l = S
	goto g
o:
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V
	goto p
h:
	m.StepsLeft = b - 1
	X = Fn5236(m, k, i, l, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		n = i
		o = 0
		goto a
	}
	f = X
	goto i
j:
	m.StepsLeft = b - 1
	Fn5291(m, f, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	aa = m.G1
	if aa == w {
		n = f
		o = w
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	ac = Fn5329(m, f)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = f
		o = 2
		goto a
	}
	x = ac
	goto m
n:
	m.StepsLeft = b
	return x
}
func Fn5364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ac, ad, ae, af, ag, u, ah, ai, aj, i, f, I, ak, al, am int32
	var an, ao, ap, aq, v, ar, as, J, c, at, K, w, au, L, av, aw int32
	var j, ax, ay, k, az, x, aA, aB, aC, aD, aE, l, aF, aG, aH, aI int32
	var e, y, g, N, aJ, aK, aL, aM, aN, aO, aP, n, aQ, aR, h, O int32
	var aS, o, d, aT, p, aU, P, aV, aW, z, aX, Q, A, aY, aZ, q int32
	var a0, r, a1, R, a2, S, a3, a4, B, T, a5, s, a6, a7, a8, U int32
	var a9, C, V, ba, bb, bc, W, D, E, F, bd, be, bf, bg, bh, bi int32
	var t, bj, bk, bl, X, Y, bm, Z, bn, aa, ab, bo, bp, bq, br, bs int32
	var bt, G, bu, bv, bw int32
	H = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	i = l0
	f = l1
	I = H
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	v = H
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	c = I
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	w = i
l:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(v == L) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	j = w
b:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	k = j
q:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	Z = k
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = ah
	f = ai
	I = aj
	goto f
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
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
	v = aq
	goto h
i:
	as = m.G0
	J = as - 32
	m.G0 = J
	c = J
	goto j
k:
	if i != 0 {
		j = i
		goto b
	}
	K = 16957783
	if f == 0 {
		j = K
		goto b
	}
	w = K
	goto l
m:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		aa = w
		ab = 0
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	k = c + 12
	goto q
r:
	x = 0
	aA = m.G1
	if aA == 2 {
		goto u
	}
	e = k
	y = 1
	g = x
	N = x
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	n = x
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	o = y
	d = N
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	p = o
B:
	aU = m.G1
	P = 0
	if base.B2i32(aU == P)|base.B2i32(n == P) != 0 {
		goto C
	}
	z = g
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
F:
	Q = p
	A = z
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	q = Q
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	r = q
K:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
M:
	S = r
N:
	a3 = m.G1
	if a3 == 0 {
		goto O
	}
	B = S
P:
	T = A
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	s = T
S:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto T
	}
	U = s
U:
	a9 = m.G1
	if a9 == 0 {
		goto V
	}
	V = U
W:
	ba = m.G1
	if ba == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bm = m.G1
	if bm == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
u:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aF
	y = aI
	g = aG
	N = aH
	goto v
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	X = 0
	goto d
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	n = aP
	goto x
y:
	aR = m.G0
	h = aR - 16
	m.G0 = h
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(y)
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	o = base.B2i32(O <= aS)
	d = h
	goto z
A:
	if o != 0 {
		Q = o
		A = g
		goto G
	}
	p = e + 16
	goto B
C:
	m.StepsLeft = b - 1
	aV = Fn5216(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		D = p
		E = g
		F = 0
		goto a
	}
	z = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	goto F
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	q = aZ
	goto I
J:
	if q != 0 {
		S = q
		goto N
	}
	r = d + 4
	goto K
L:
	m.StepsLeft = b - 1
	Fn6585(m, r)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		D = r
		E = A
		F = R
		goto a
	}
	goto M
O:
	m.StepsLeft = b - 1
	a4 = Fn6415(m)
	a = m.M
	b = m.StepsLeft
	B = a4
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	s = d + 8
	goto S
T:
	m.StepsLeft = b - 1
	a7 = Fn5194(m, B, e, 3222, s)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		D = B
		E = s
		F = 2
		goto a
	}
	U = a7
	goto U
V:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 10 {
		T = C
		goto Q
	}
	V = C
	goto W
X:
	bb = *(*int32)(unsafe.Add(a, _consts[45]))
	if bb == 0 {
		goto Y
	}
	W = V
Z:
	m.G0 = d + 16
	X = W
	goto d
Y:
	m.StepsLeft = b - 1
	Fn6588(m, d+4)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = bc
	goto Z
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return Z
}
func Fn5577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, A, B, C, D, d, E, F, G, H, I, e, j, p, q int32
	var r, J, K, L, N, O, P, Q, k, R, S, h, T, i, c, l int32
	var U, s, t, V, W, n, X, o, Y, Z, u, v, aa, w, ab, ac int32
	var ad, x, y, ae, af, ag, ah, ai, aj, f, ak, al, am int32
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	e = l0
	j = l1
	p = g
	q = g
	r = g
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = g
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	i = p
	c = q
	l = r
g:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(k == s) != 0 {
		goto h
	}
	n = i
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	v = n
k:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 20
	D = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = E
	j = I
	p = F
	q = G
	r = H
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 20
	m.StepsLeft = b
	return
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
	h = S - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	i = T
	c = h
	l = h + 12
	goto g
h:
	t = 0
	m.StepsLeft = b - 1
	V = Fn5192(m, i, l, t)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		x = i
		y = t
		goto a
	}
	n = V
	goto i
j:
	if n != 0 {
		goto o
	}
	o = e + 12
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if Y&32 != 0 {
		goto r
	}
	u = o
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	v = o
	goto k
r:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	u = Z
	goto s
l:
	m.StepsLeft = b - 1
	Fn2330(m, 16918748, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	ab = m.G1
	if ab == w {
		x = v
		y = w
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = c + 16
	goto q
}
func Fn5605(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, u, J, v, w, ar int32
	var as, at, au, av, aw, ax, g, ay, az, h, i, d, aA, K, x, aB int32
	var aC, aD, aE, aF, y, aG, aH, aI, j, L, N, aJ, aK, aL, aM, aN int32
	var aO, aP, O, aQ, P, k, c, aR, Q, z, A, B, aS, R, aT, aU int32
	var l, aV, aW, S, T, U, aX, V, aY, W, aZ, a0, a1, a2, a3, a4 int32
	var C, a5, a6, a7, X, a8, n, a9, Y, ba, o, p, bb, Z, bc, bd int32
	var be, bf, bg, aa, bh, bi, q, ab, bj, r, bk, bl, bm, bn, bo, bp int32
	var bq, br, ac, bs, bt, D, bu, ad, bv, bw, E, bx, by, bz, bA, bB int32
	var bC, ae, bD, bE, bF, af, ag, bG, s, bH, bI, bJ, ah, bK, F, G int32
	var H, I, bL, bM, bN, bO, bP, bQ, t, bR, bS, bT int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	u = l0
	J = e
	v = e
	w = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	g = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = u
	d = J
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = v
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	o = i
	p = w
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	s = o
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = s
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = an
	J = ao
	v = aq
	w = ap
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto i
j:
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	i = h + 12
	d = h
	goto k
l:
	x = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	j = i
	L = x
	N = x
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	O = x
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	k = L
	c = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	B = k
B:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	S = B
F:
	T = S
	U = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		F = i
		G = v
		H = w
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = aG
	L = aI
	N = aH
	goto v
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto b
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		A = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		A = Q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 == 5 {
		T = z
		U = c
		goto G
	}
	A = z
c:
	B = A
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn4071(m, c, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	l = aT
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aW
	goto F
H:
	V = U + 12
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	o = Y
	p = ba
	goto o
p:
	Z = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bj = m.G1
	if bj != 0 {
		goto N
	}
	r = 0
O:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bk == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	s = af
	goto q
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	af = 0
	goto d
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bh
	ab = bi
	goto M
N:
	r = ab
	goto O
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ac = br
	goto Q
R:
	m.StepsLeft = b - 1
	bs = Fn1944(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	D = bs
	goto S
T:
	if D < 0 {
		E = r
		goto e
	}
	ad = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if bv <= ad {
		E = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ad*12)+uint32(_consts[39])))
	E = bw
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bI = Fn5580(m, n, p, s, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = s
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == 10)
}
func Fn5606(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, am, an, f, ao, ap, aq, ar, u, J, v, w, as int32
	var at, au, av, aw, ax, ay, g, az, aA, h, i, d, aB, K, x, aC int32
	var aD, aE, aF, aG, y, aH, aI, aJ, j, L, N, aK, aL, aM, aN, aO int32
	var aP, aQ, O, aR, P, k, c, aS, Q, z, A, B, aT, R, aU, aV int32
	var l, aW, aX, S, T, U, aY, V, aZ, W, a0, a1, a2, a3, a4, a5 int32
	var C, a6, a7, a8, X, a9, n, ba, Y, bb, o, p, bc, Z, bd, be int32
	var bf, bg, bh, aa, bi, bj, q, ab, bk, r, bl, bm, bn, bo, bp, bq int32
	var br, bs, ac, bt, bu, D, bv, ad, bw, bx, E, by, bz, bA, bB, bC int32
	var bD, ae, bE, bF, bG, af, ag, bH, s, bI, bJ, bK, ah, bL, ai, F int32
	var G, H, I, bM, bN, bO, bP, bQ, bR, t, bS, bT, bU int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	u = l0
	J = e
	v = e
	w = e
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	g = e
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	i = u
	d = J
k:
	aB = m.G1
	K = 0
	if base.B2i32(aB == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = v
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	o = i
	p = w
o:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	s = o
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = s
s:
	bL = m.G1
	if bL == 0 {
		goto t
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
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = ao
	J = ap
	v = ar
	w = aq
	goto g
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = I
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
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
	g = ay
	goto i
j:
	aA = m.G0
	h = aA - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	i = h + 12
	d = h
	goto k
l:
	x = 0
	aC = m.G1
	if aC == 2 {
		goto u
	}
	j = i
	L = x
	N = x
v:
	aK = m.G1
	if aK == 2 {
		goto w
	}
	O = x
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	k = L
	c = N
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	B = k
B:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	S = B
F:
	T = S
	U = l
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		F = i
		G = v
		H = w
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = aH
	L = aJ
	N = aI
	goto v
I:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	X = 0
	goto b
w:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		A = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		A = Q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 == 5 {
		T = z
		U = c
		goto G
	}
	A = z
c:
	B = A
	goto B
C:
	m.StepsLeft = b - 1
	aU = Fn4071(m, c, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	l = aU
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aX
	goto F
H:
	V = U + 12
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aZ
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	o = Y
	p = bb
	goto o
p:
	Z = 0
	bd = m.G1
	if bd == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bk = m.G1
	if bk != 0 {
		goto N
	}
	r = 0
O:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bl == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bH = m.G1
	if bH == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	s = af
	goto q
U:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	af = 0
	goto d
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bi
	ab = bj
	goto M
N:
	r = ab
	goto O
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ac = bs
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn1944(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto U
	}
	D = bt
	goto S
T:
	if D < 0 {
		E = r
		goto e
	}
	ad = D & 16777215
	bw = *(*int32)(unsafe.Add(a, _consts[38]))
	if bw <= ad {
		E = r
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad*12)+uint32(_consts[39])))
	E = bx
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bJ = Fn5580(m, n, p, s, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = s
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bJ
	goto s
t:
	ai = 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + ai
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == ai)
}
func Fn5607(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, u, J, v, w, ar int32
	var as, at, au, av, aw, ax, g, ay, az, h, i, d, aA, K, x, aB int32
	var aC, aD, aE, aF, y, aG, aH, aI, j, L, N, aJ, aK, aL, aM, aN int32
	var aO, aP, O, aQ, P, k, c, aR, Q, z, A, B, aS, R, aT, aU int32
	var l, aV, aW, S, T, U, aX, V, aY, W, aZ, a0, a1, a2, a3, a4 int32
	var C, a5, a6, a7, X, a8, n, a9, Y, ba, o, p, bb, Z, bc, bd int32
	var be, bf, bg, aa, bh, bi, q, ab, bj, r, bk, bl, bm, bn, bo, bp int32
	var bq, br, ac, bs, bt, D, bu, ad, bv, bw, E, bx, by, bz, bA, bB int32
	var bC, ae, bD, bE, bF, af, ag, bG, s, bH, bI, bJ, ah, bK, F, G int32
	var H, I, bL, bM, bN, bO, bP, bQ, t, bR, bS, bT int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	u = l0
	J = e
	v = e
	w = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	g = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = u
	d = J
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = v
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	o = i
	p = w
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	s = o
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = s
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = an
	J = ao
	v = aq
	w = ap
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto i
j:
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	i = h + 12
	d = h
	goto k
l:
	x = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	j = i
	L = x
	N = x
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	O = x
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	k = L
	c = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	B = k
B:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	S = B
F:
	T = S
	U = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		F = i
		G = v
		H = w
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = aG
	L = aI
	N = aH
	goto v
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto b
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		A = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		A = Q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 == 5 {
		T = z
		U = c
		goto G
	}
	A = z
c:
	B = A
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn4071(m, c, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	l = aT
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aW
	goto F
H:
	V = U + 12
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	o = Y
	p = ba
	goto o
p:
	Z = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bj = m.G1
	if bj != 0 {
		goto N
	}
	r = 0
O:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bk == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	s = af
	goto q
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	af = 0
	goto d
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bh
	ab = bi
	goto M
N:
	r = ab
	goto O
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ac = br
	goto Q
R:
	m.StepsLeft = b - 1
	bs = Fn1944(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	D = bs
	goto S
T:
	if D < 0 {
		E = r
		goto e
	}
	ad = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if bv <= ad {
		E = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ad*12)+uint32(_consts[39])))
	E = bw
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bI = Fn5580(m, n, p, s, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = s
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == 2)
}
func Fn5608(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, u, J, v, w, ar int32
	var as, at, au, av, aw, ax, g, ay, az, h, i, d, aA, K, x, aB int32
	var aC, aD, aE, aF, y, aG, aH, aI, j, L, N, aJ, aK, aL, aM, aN int32
	var aO, aP, O, aQ, P, k, c, aR, Q, z, A, B, aS, R, aT, aU int32
	var l, aV, aW, S, T, U, aX, V, aY, W, aZ, a0, a1, a2, a3, a4 int32
	var C, a5, a6, a7, X, a8, n, a9, Y, ba, o, p, bb, Z, bc, bd int32
	var be, bf, bg, aa, bh, bi, q, ab, bj, r, bk, bl, bm, bn, bo, bp int32
	var bq, br, ac, bs, bt, D, bu, ad, bv, bw, E, bx, by, bz, bA, bB int32
	var bC, ae, bD, bE, bF, af, ag, bG, s, bH, bI, bJ, ah, bK, F, G int32
	var H, I, bL, bM, bN, bO, bP, bQ, t, bR, bS, bT int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	u = l0
	J = e
	v = e
	w = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	g = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = u
	d = J
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = v
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	o = i
	p = w
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	s = o
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = s
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = an
	J = ao
	v = aq
	w = ap
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto i
j:
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	i = h + 12
	d = h
	goto k
l:
	x = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	j = i
	L = x
	N = x
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	O = x
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	k = L
	c = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	B = k
B:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	S = B
F:
	T = S
	U = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		F = i
		G = v
		H = w
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = aG
	L = aI
	N = aH
	goto v
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto b
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		A = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		A = Q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 == 5 {
		T = z
		U = c
		goto G
	}
	A = z
c:
	B = A
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn4071(m, c, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	l = aT
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aW
	goto F
H:
	V = U + 12
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	o = Y
	p = ba
	goto o
p:
	Z = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bj = m.G1
	if bj != 0 {
		goto N
	}
	r = 0
O:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bk == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	s = af
	goto q
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	af = 0
	goto d
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bh
	ab = bi
	goto M
N:
	r = ab
	goto O
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ac = br
	goto Q
R:
	m.StepsLeft = b - 1
	bs = Fn1944(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	D = bs
	goto S
T:
	if D < 0 {
		E = r
		goto e
	}
	ad = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if bv <= ad {
		E = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ad*12)+uint32(_consts[39])))
	E = bw
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bI = Fn5580(m, n, p, s, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = s
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == 0)
}
func Fn5609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, l, ad, ae, af, c, n, o, ag, ah, ai int32
	var aj, ak, al, am, p, an, y, z, ao, ap, aq, ar, as, A, at, au int32
	var e, B, av, aw, ax, ay, az, aA, aB, h, aC, i, aD, aE, aF, f int32
	var aG, C, aH, aI, g, aJ, q, r, aK, D, aL, aM, E, F, aN, aO int32
	var aP, s, t, u, aQ, aR, aS, aT, aU, aV, G, aW, aX, aY, H, aZ int32
	var d, a0, v, a1, w, I, J, K, L, N, O, P, j, Q, a2, a3 int32
	var R, a4, S, a5, a6, T, U, V, W, a7, a8, a9, ba, bb, bc, x int32
	var bd, be, bf int32
	var X int64
	k = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	c = l0
	n = k
	o = k
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	p = k
h:
	an = m.G1
	y = 0
	if base.B2i32(an == y)|base.B2i32(p == y) != 0 {
		goto i
	}
	d = o
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	v = n
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	j = c
	Q = v
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	S = j
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
b:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = ad
	n = ae
	o = af
	goto f
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = W
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return 0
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
i:
	z = 0
	ao = m.G1
	if ao == 2 {
		goto s
	}
	e = 16
	B = z
t:
	av = m.G1
	if av == 2 {
		goto u
	}
	h = z
v:
	aC = m.G1
	if aC != 0 {
		goto w
	}
	i = base.B2i32(e < 0)
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	f = i
z:
	aG = m.G1
	C = 0
	if base.B2i32(aG == C)|base.B2i32(h == C) != 0 {
		goto A
	}
	g = e
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	q = g
	r = f
D:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	E = q
	F = r
H:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G1
	if aZ == 1 {
		T = c
		U = n
		V = o
		W = 0
		goto c
	}
	d = H
	goto j
s:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = at
	B = au
	goto t
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	H = 0
	goto d
u:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = aB
	goto v
w:
	i = B
	goto x
y:
	if i != 0 {
		q = e
		r = i
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+552)))
	f = aF
	goto z
A:
	m.StepsLeft = b - 1
	aH = Fn2652(m, f, e)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = e
		t = f
		u = 0
		goto a
	}
	g = aH
	goto B
C:
	if g == 0 {
		E = g
		F = f
		goto H
	}
	H = g
	goto d
E:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	D = 1
	aL = m.G1
	if aL == D {
		s = q
		t = r
		u = D
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = E
		t = F
		u = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	v = base.B2i32(c <= 0)
	goto l
m:
	if v != 0 {
		goto b
	}
	w = 2
	I = int32(uint32(c) >> 3)
	J = I | int32(uint32(int32(uint32(c)>>(uint(w)%32))|c|I)>>(uint(w)%32))
	K = 4
	L = J | int32(uint32(J)>>(uint(K)%32))
	N = L | int32(uint32(L)>>8)
	O = int32(uint32(N) >> 16)
	P = (N|O)<<(uint(w)%32) + K
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	j = P
	Q = O
	goto n
o:
	m.StepsLeft = b - 1
	a3 = Fn2663(m, j, 8)
	a = m.M
	b = m.StepsLeft
	R = 1
	a4 = m.G1
	if a4 == R {
		T = j
		U = Q
		V = d
		W = R
		goto c
	}
	S = a3
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	goto b
r:
	m.StepsLeft = b
	return d
}
func Fn5713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, O, P, Q, R, S, j, T, U, V, e, k, x, W, X, Y int32
	var Z, aa, ab, ac, l, ad, ae, f, g, d, af, y, ag, ah, c, ai int32
	var aj, ak, z, al, n, am, an, ao, ap, o, p, A, h, q, B, C int32
	var r, D, E, s, F, G, t, H, I, aq, u, ar, J, K, i, as int32
	var L, N, at, au, av, aw, ax, ay, v, az, aA, aB int32
	w = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	e = l0
	k = l1
	x = w
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	l = w
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	g = k
	d = x
i:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(l == y) != 0 {
		goto j
	}
	c = g
k:
	ai = m.G1
	if ai|c == 0 {
		i = 2
		goto a
	}
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	n = e
m:
	am = m.G1
	if am != 0 {
		goto n
	}
	if c == 3153 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+24)))
	o = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	if o == 0 {
		i = 2
		goto a
	}
	p = 0
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A <= p {
		u = p
		goto b
	}
	if 170 < uint32(c) {
		goto p
	}
	h = c
q:
	q = *(*int32)(unsafe.Add(a, uint32(o+12)))
	B = 1
	C = A - B
	r = h & C
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)))
	if h != int32(uint32(D)>>(uint(B)%32)) {
		goto r
	}
	I = r
s:
	aq = *(*int32)(unsafe.Add(a, uint32(q+I<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aq
	u = 1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 0 {
		goto t
	}
	J = 2
u:
	K = J
v:
	i = K
a:
	as = m.G1
	if as == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = T
	k = V
	x = U
	goto e
c:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = N
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto g
h:
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	g = f + 8
	d = f
	goto i
j:
	m.StepsLeft = b - 1
	ag = Fn5599(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		L = g
		N = 0
		goto c
	}
	c = ag
	goto k
l:
	m.StepsLeft = b - 1
	ak = Fn2338(m, e, 17940296)
	a = m.M
	b = m.StepsLeft
	z = 1
	al = m.G1
	if al == z {
		L = c
		N = z
		goto c
	}
	n = ak
	goto m
n:
	K = c
	goto v
o:
	an = *(*int32)(unsafe.Add(a, uint32(n+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+36)))
	i = ao
	goto a
p:
	h = int32(uint32(c) >> 4)
	goto q
r:
	E = r
	s = 1
	F = D
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F&1 == 0 {
		u = p
		goto b
	}
	G = 1
	t = (E + s) & C
	H = *(*int32)(unsafe.Add(a, uint32(q+t<<3)))
	if h != int32(uint32(H)>>(uint(G)%32)) {
		E = t
		s = s + G
		F = H
		goto x
	}
	I = t
	goto s
t:
	J = ar
	goto u
w:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
}
func Fn5762(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, V, W, X, Y, Z, v, aa, ab, f, w, ac, g, ad, ae, af int32
	var ag, ah, ai, aj, j, ak, x, al, am, b, an, ao, y, k, ap, aq int32
	var h, ar, z, A, l, n, as, o, at, au, av, aw, ax, p, ay, az int32
	var aA, e, B, C, aB, aC, aD, aE, aF, aG, aH, q, aI, aJ, aK, i int32
	var r, aL, D, aM, aN, d, aO, aP, aQ, E, aR, aS, F, G, s, H int32
	var aT, I, J, K, L, aU, aV, aW, aX, aY, aZ, t, a0, a1, a2, N int32
	var O, a3, P, a4, Q, R, S, a5, a6, a7, a8, a9, ba, T, bb, bc int32
	var bd int32
	var U, be int64
	u = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	f = l0
	w = u
e:
	ac = m.G1
	if ac != 0 {
		goto f
	}
	g = 0
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	j = u
i:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(j == x) != 0 {
		goto j
	}
	b = f
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	l = b
	n = g
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	P = l
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	m.StepsLeft = c
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = aa
	w = ab
	goto e
f:
	g = w
	goto g
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = aj
	goto i
j:
	m.StepsLeft = c - 1
	al = Fn2338(m, f, 17936824)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		Q = f
		R = g
		S = 0
		goto a
	}
	b = al
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	U = *(*int64)(unsafe.Add(a, uint32(ao+152)))
	y = b + 8
	be = *(*int64)(unsafe.Add(a, uint32(y)))
	if U != be {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	h = ap + aq
	ar = base.B2i32(h+1073741824 < 0)
	if h+1073741824 < 0 {
		goto r
	}
	z = h
s:
	A = 1
	m.StepsLeft = c
	return z<<(uint(A)%32) | A
r:
	l = ar
	n = h
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b
	*(*int64)(unsafe.Add(a, uint32(y))) = U
	k = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+32))) = k
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(k))) = k
	z = g
	goto s
n:
	o = 0
	at = m.G1
	if at == 2 {
		goto t
	}
	e = n
	B = o
	C = o
u:
	aB = m.G1
	if aB == 2 {
		goto v
	}
	q = o
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	i = B
	r = C
y:
	aL = m.G1
	D = 0
	if base.B2i32(aL == D)|base.B2i32(q == D) != 0 {
		goto z
	}
	d = i
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(q == 1) != 0 {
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
	O = 1
	a3 = m.G1
	if a3 == O {
		Q = l
		R = n
		S = O
		goto a
	}
	P = N
	goto o
t:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = ay
	B = aA
	C = az
	goto u
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	N = 0
	goto b
v:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	q = aH
	goto w
x:
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	i = aK
	r = aJ
	goto y
z:
	m.StepsLeft = c - 1
	aM = Fn2662(m, i, r, 10, 20)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		K = i
		L = 0
		goto c
	}
	d = aM
	goto A
B:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP&-253953 | 57344
	goto C
D:
	m.StepsLeft = c - 1
	Fn6011(m, d)
	a = m.M
	c = m.StepsLeft
	E = 1
	aR = m.G1
	if aR == E {
		K = d
		L = E
		goto c
	}
	goto E
F:
	F = e >> 31
	G = F ^ e - F
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&16384 != 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	I = s
	J = 1
H:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = J
	if e < 0 {
		goto I
	}
J:
	N = d
	goto b
G:
	H = s&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = H
	J = G
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = I & -8193
	goto J
p:
	m.StepsLeft = c
	return P
}
func Fn5834(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, at, au, av, aw, ax, E, ay, az, aA, d, U, F, aB, aC, aD int32
	var aE, aF, aG, aH, q, aI, V, h, W, i, X, Y, Z, r, aJ, aa int32
	var G, aK, aL, aM, aN, aO, s, aP, aQ, aR, aS, f, c, e, ab, aT int32
	var aU, aV, aW, aX, aY, aZ, j, a0, ac, ad, k, a1, H, l, a2, ae int32
	var af, a3, a4, n, a5, a6, o, p, a7, ag, a8, ah, a9, t, ba, u int32
	var bb, ai, bc, bd, I, be, aj, ak, J, al, bf, am, an, ao, ap, bg int32
	var bh, K, bi, bj, bk, v, w, x, y, z, bl, bm, bn, bo, bp, bq int32
	var A, br, bs, bt, L, bu, g, bv, aq, bw, bx, B, N, by, bz, O int32
	var bA, bB, ar, bC, C, bD, bE, bF, as, bG, P, Q, R, S, bH, bI int32
	var bJ, bK, bL, bM, T, bN, bO, bP int32
	D = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	d = l0
	U = D
	F = D
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	q = D
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	r = U
l:
	aJ = m.G1
	aa = 0
	if base.B2i32(aJ == aa)|base.B2i32(q == aa) != 0 {
		goto m
	}
	g = F
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	O = r
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
	C = d
r:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
		goto s
	}
	as = C
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d = ay
	U = az
	F = aA
	goto h
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = S
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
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
	q = aH
	goto j
k:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	h = d + 4
a:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W != 0 {
		goto v
	}
w:
	Z = 0
x:
	r = Z
	goto l
e:
	switch d {
	case 0:
		h = 18598476
		goto a
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	if d&1 != 0 {
		goto A
	}
	V = 18599684
B:
	h = V
	goto a
z:
	h = 18598472
	goto a
y:
	h = 18598468
	goto a
A:
	V = 18598396
	goto B
v:
	i = W
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(i&3 == 0)&base.B2i32(X&8223 == 8194) != 0 {
		goto D
	}
	if X&31 != 28 {
		Z = i
		goto x
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if Y != 0 {
		i = Y
		goto C
	}
	goto w
m:
	G = 0
	aK = m.G1
	if aK == 2 {
		goto E
	}
	f = r
	c = 32
	e = 17937184
	ab = G
F:
	aT = m.G1
	if aT == 2 {
		goto G
	}
	j = G
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	ad = G
	k = ab
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	l = k
L:
	a2 = m.G1
	ae = 0
	if base.B2i32(a2 == ae)|base.B2i32(j == ae) != 0 {
		goto M
	}
	n = e
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	o = n
	p = l
f:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 1) != 0 {
		goto P
	}
	t = o
Q:
	ba = m.G1
	if ba != 0 {
		goto R
	}
	u = t + 16
S:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 2) != 0 {
		goto T
	}
	I = c
U:
	be = m.G1
	if be == 0 {
		goto V
	}
W:
	aj = u
	ak = I
	J = t
	al = p
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	am = aj
	an = ak
	ao = J
	ap = al
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	K = am
ab:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 3) != 0 {
		goto ac
	}
ad:
	bk = m.G1
	if bk == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		P = d
		Q = r
		R = F
		S = 0
		goto c
	}
	g = L
	goto n
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = aP
	c = aQ
	e = aR
	ab = aS
	goto F
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	L = 0
	goto d
G:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = aZ
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(e+32)))
	ad = base.B2i32(ac&2 == 0)
	k = ac
	goto J
K:
	if ad != 0 {
		o = e
		p = k
		goto f
	}
	if k&1 == 0 {
		am = f
		an = c
		ao = e
		ap = k
		goto Z
	}
	H = c + 16
	if 320 < uint32(H) {
		o = e
		p = H
		goto f
	}
	l = H
	goto L
M:
	af = 0
	m.StepsLeft = b - 1
	a3 = Fn2668(m, f, 2, af, e, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		v = f
		w = c
		x = e
		y = l
		z = af
		goto b
	}
	n = a3
	goto N
O:
	a6 = base.B2i32(c == 0)
	if c == 0 {
		aj = a6
		ak = c
		J = n
		al = l
		goto X
	}
	base.MemoryFill(m, n+16, int32(0), c)
	L = n
	goto d
P:
	ag = 0
	m.StepsLeft = b - 1
	a8 = Fn2668(m, f, ag, ag, o, 20)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a9 = m.G1
	if a9 == ah {
		v = f
		w = c
		x = o
		y = p
		z = ah
		goto b
	}
	t = a8
	goto Q
R:
	u = f
	goto S
T:
	ai = 1
	m.StepsLeft = b - 1
	bc = Fn2663(m, ai, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == ai {
		v = u
		w = c
		x = t
		y = p
		z = 2
		goto b
	}
	I = bc
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	goto W
Y:
	L = J
	goto d
aa:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bh
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2311(m, K, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = K
		w = an
		x = ao
		y = ap
		z = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aq = g + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if bw&2 == 0 {
		goto af
	}
	B = aq
ag:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	*(*int32)(unsafe.Add(a, uint32(B+20))) = 2
	N = B + 28
	by = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	bz = by&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bz)
	O = N
	goto p
af:
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = bx
	goto ag
q:
	m.StepsLeft = b - 1
	bB = Fn5831(m, g, d)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bC = m.G1
	if bC == ar {
		P = d
		Q = O
		R = g
		S = ar
		goto c
	}
	C = bB
	goto r
s:
	m.StepsLeft = b - 1
	bE = Fn5801(m, C)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		P = C
		Q = O
		R = g
		S = 2
		goto c
	}
	as = bE
	goto t
u:
	m.StepsLeft = b
	return as
}
func Fn5900(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, x, y, z, A, B, q, C, D, c, l, E, F, G, H, I int32
	var J, K, d, L, N, r, h, s, t, n, O, u, P, Q, R, i int32
	var S, v, T, U, V, j, W, X, Y, Z, k, aa, ab, ac, ad, o int32
	var ae, af, e, f, g, ag, ah, ai, aj, ak, al, w, am, an, ao int32
	var ap int64
	p = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
	l = p
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	d = p
f:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	r = base.I32_wrap_i64(ap)
	h = r
	s = r & 1
h:
	if s != 0 {
		goto i
	}
	t = 1
j:
	n = 0
	O = m.G1
	if base.B2i32(O == n)|base.B2i32(d == n) != 0 {
		goto k
	}
	u = n
l:
	if u != 0 {
		goto m
	}
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	i = h
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	j = i
t:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
v:
	Y = m.G1
	if Y == 0 {
		goto w
	}
	k = j
x:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
z:
	ac = m.G1
	if ac == 0 {
		goto A
	}
	o = c
B:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = C
	l = D
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = g
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	m.StepsLeft = b
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto f
g:
	h = l
	s = l
	goto h
i:
	t = L
	goto j
k:
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	Fn2691(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn2691(m, i)
	a = m.M
	b = m.StepsLeft
	v = 1
	T = m.G1
	if T == v {
		e = c
		f = i
		g = v
		goto a
	}
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = V
	goto t
u:
	m.StepsLeft = b - 1
	Fn2691(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = Z
	goto x
y:
	m.StepsLeft = b - 1
	Fn2691(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto z
A:
	ad = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = ad
	goto B
C:
	m.StepsLeft = b - 1
	Fn2691(m, o)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		e = o
		f = k
		g = 4
		goto a
	}
	goto b
	goto b
}
func Fn6001(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var u, v, g, C, j, h, a, D, k, c, E, l, d, F, n, e int32
	var G, o, p, w, b, x, H, y, z, I, i, q, r, A, J, B int32
	var s, t int32
	_, _, _, _ = D, E, F, G
	u = 0
	v = 16
	g = l0 + 20
	C = *(*int32)(unsafe.Add(f, uint32(l0+v)))
	j = g + C<<2
	h = j - 4
	a = *(*int32)(unsafe.Add(f, uint32(h)))
	D = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = v
	} else {
		k = u
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	E = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	F = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	G = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		w = 32
	} else {
		w = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = w
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if uint32(b) <= 10 {
		x = 11 - b
		if uint32(g) < uint32(h) {
			H = *(*int32)(unsafe.Add(f, uint32(j-8)))
			y = H
		} else {
			y = 0
		}
		s = int32(int64(a<<(uint(b+21)%32)) | int64(int32(uint32(y)>>(uint(x)%32))))
		t = int32(uint32(a) >> (uint(x) % 32))
	} else {
		if uint32(g) < uint32(h) {
			z = j - 8
			I = *(*int32)(unsafe.Add(f, uint32(z)))
			i = I
			q = z
		} else {
			i = u
			q = h
		}
		r = b - 11
		if r == 0 {
			s = i
			t = a
		} else {
			A = 43 - b
			if uint32(g) < uint32(q) {
				J = *(*int32)(unsafe.Add(f, uint32(q-4)))
				B = J
			} else {
				B = 0
			}
			s = int32(int64(i<<(uint(r)%32)) | int64(int32(uint32(B)>>(uint(A)%32))))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(i)>>(uint(A)%32))))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(s) | base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn6151(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, F, G, H, I, J, i, K, L, N, j, b, s, O, P, Q int32
	var R, S, T, U, k, V, t, u, d, W, e, X, v, w, l, Y int32
	var x, Z, aa, y, n, f, ab, g, o, ac, ad, p, q, ae, af, z int32
	var ag, A, ah, B, C, D, E, ai, aj, ak, al, am, an, r, ao, ap int32
	var aq int32
	h = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	j = l0
	b = l1
	s = h
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	k = h
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	u = h
	d = s
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	e = j
j:
	X = m.G1
	if X|e == 0 {
		goto k
	}
	l = e
l:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(k == x) != 0 {
		goto m
	}
	y = b
n:
	n = l
	f = y
a:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	g = n
	o = f
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	p = o
	q = d
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	A = g
t:
	ah = m.G1
	if ah == 0 {
		goto u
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
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = K
	b = L
	s = N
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
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = c
	return 0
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
	if b != 0 {
		t = b & 3
		u = t - 1
		d = t
		goto h
	}
	m.StepsLeft = c
	return 2
i:
	switch u {
	case 0, 2:
		g = j
		o = b
		goto p
	default:
	}
	e = base.B2i32(b&255 == 14)
	goto j
k:
	if d != 0 {
		n = e
		f = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = base.B2i32(v&31 != 20)
	if v&31 != 20 {
		n = w
		f = b
		goto a
	}
	l = w
	goto l
m:
	m.StepsLeft = c - 1
	Z = Fn4360(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		B = l
		C = b
		D = d
		E = 0
		goto b
	}
	y = Z
	goto n
o:
	m.StepsLeft = c
	return f
q:
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	p = o & -4
	q = ad
	goto r
s:
	m.StepsLeft = c - 1
	af = Fn6152(m, g, p, q, 0)
	a = m.M
	c = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		B = g
		C = p
		D = q
		E = z
		goto b
	}
	A = af
	goto t
u:
	m.StepsLeft = c
	return A
}
func Fn6289(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, B, C, D, E, F, c, G, H, I, J, K, L, N, O, d int32
	var q, r, s, t, u, v, w, P, Q, R, S, T, U, V, x, W int32
	var y, h, X, Y, Z, aa, ab, ac, g, i, j, k, l, n, o, p int32
	var ad, z, ae, af, A, ag, ah, ai, aj, ak, al, am, e, an, ao, ap int32
	b = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	d = l0
	q = b
	r = b
	s = b
	t = b
	u = b
	v = b
	w = b
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	x = b
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	g = d
	i = q
	j = r
	k = s
	l = t
	n = u
	o = v
	p = w
f:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(x == z) != 0 {
		goto g
	}
	A = g
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 32
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = G
	q = O
	r = H
	s = I
	t = J
	u = K
	v = L
	w = N
	goto b
j:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 32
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
	x = V
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	h = y - -64
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+32)))
	g = ac
	i = ab
	j = h
	k = y
	l = X
	n = Y
	o = Z
	p = aa
	goto f
g:
	m.StepsLeft = f - 1
	ae = Fn6191(m, k, n, 2897, o, p, i, g)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto j
	}
	A = ae
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	m.StepsLeft = f
	return A
}
func Fn6368(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, w, x, y, z, g, A, B, C, h, o, p, D, E, F int32
	var G, H, I, J, q, K, d, L, c, N, O, P, Q, R, S, r int32
	var T, U, i, V, s, W, j, X, e, k, l, Y, t, u, Z, aa int32
	var ab, ac, ad, ae, af, n, ag, ah, ai int32
	f = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	h = l0
	o = f
	p = f
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	q = f
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	k = o
	l = p
h:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(q == t) != 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = A
	o = B
	p = C
	goto d
j:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	m.StepsLeft = b
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = J
	goto f
g:
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&2147418113 == 1717960705 {
		goto n
	}
	r = c + 28
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(r) < uint32(T+U<<2) {
		c = r
		goto k
	}
	e = 0
a:
	k = e
	l = d
	goto h
o:
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V&2 != 0 {
		e = i
		goto a
	}
	s = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(s-4)))
	j = W & -4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		s = j
		goto p
	}
	e = j
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if O != 0 {
		goto o
	}
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	e = S
	goto a
i:
	u = 1
	m.StepsLeft = b - 1
	Fn6197(m, l, k, u, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == u {
		goto j
	}
	goto b
	goto b
}
func Fn6370(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, w, x, y, z, g, A, B, C, h, o, p, D, E, F int32
	var G, H, I, J, q, K, d, L, c, N, O, P, Q, R, S, r int32
	var T, U, i, V, s, W, j, X, e, k, l, Y, t, u, Z, aa int32
	var ab, ac, ad, ae, af, n, ag, ah, ai int32
	f = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	h = l0
	o = f
	p = f
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	q = f
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	k = o
	l = p
h:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(q == t) != 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = A
	o = B
	p = C
	goto d
j:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	m.StepsLeft = b
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = J
	goto f
g:
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&2147418113 == 1717960705 {
		goto n
	}
	r = c + 28
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(r) < uint32(T+U<<2) {
		c = r
		goto k
	}
	e = 0
a:
	k = e
	l = d
	goto h
o:
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V&2 != 0 {
		e = i
		goto a
	}
	s = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(s-4)))
	j = W & -4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		s = j
		goto p
	}
	e = j
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if O != 0 {
		goto o
	}
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = *(*int32)(unsafe.Add(a, uint32(R+4)))
	e = S
	goto a
i:
	u = 0
	m.StepsLeft = b - 1
	Fn6197(m, l, k, u, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	goto b
	goto b
}
func Fn6394(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, am, an, ao, ap, aq, B, ar, as, at, g, p, C, au, av, aw int32
	var ax, ay, az, aA, q, aB, R, D, aC, aD, aE, aF, aG, r, aH, aI int32
	var aJ, aK, e, c, d, S, aL, aM, aN, aO, aP, aQ, aR, h, aS, T int32
	var U, i, aT, E, j, aU, V, W, aV, aW, k, aX, aY, l, n, aZ int32
	var X, a0, Y, a1, s, a2, t, a3, Z, a4, a5, F, a6, aa, ab, G int32
	var ac, a7, ad, ae, af, ag, a8, a9, H, ba, bb, bc, u, v, w, x int32
	var y, bd, be, bf, bg, bh, bi, z, bj, bk, bl, I, bm, f, bn, bo int32
	var ah, bp, o, bq, ai, aj, br, ak, bs, J, al, K, bt, bu, bv, L int32
	var N, O, P, bw, bx, by, bz, bA, bB, Q, bC, bD, bE int32
	A = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	g = l0
	p = A
	C = A
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	q = A
i:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(q == R) != 0 {
		goto j
	}
	f = C
k:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(q == 1) != 0 {
		goto l
	}
	o = g
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	K = p
o:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(q == 2) != 0 {
		goto p
	}
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g = ar
	p = as
	C = at
	goto g
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = P
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	m.StepsLeft = b
	return 0
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	q = aA
	goto i
j:
	D = 0
	aC = m.G1
	if aC == 2 {
		goto s
	}
	e = g
	c = 156
	d = 17940296
	S = D
t:
	aL = m.G1
	if aL == 2 {
		goto u
	}
	h = D
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	U = D
	i = S
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	j = i
z:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(h == V) != 0 {
		goto A
	}
	k = d
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	l = k
	n = j
d:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	s = l
E:
	a2 = m.G1
	if a2 != 0 {
		goto F
	}
	t = s + 16
G:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	F = c
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
K:
	aa = t
	ab = F
	G = s
	ac = n
L:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
	ad = aa
	ae = ab
	af = G
	ag = ac
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	H = ad
P:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		L = g
		N = p
		O = C
		P = 0
		goto b
	}
	f = I
	goto k
s:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = aH
	c = aI
	d = aJ
	S = aK
	goto t
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	I = 0
	goto c
u:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto v
w:
	T = *(*int32)(unsafe.Add(a, uint32(d+32)))
	U = base.B2i32(T&2 == 0)
	i = T
	goto x
y:
	if U != 0 {
		l = d
		n = i
		goto d
	}
	if i&1 == 0 {
		ad = e
		ae = c
		af = d
		ag = i
		goto N
	}
	E = c + 16
	if 320 < uint32(E) {
		l = d
		n = E
		goto d
	}
	j = E
	goto z
A:
	W = 0
	m.StepsLeft = b - 1
	aV = Fn2668(m, e, 2, W, d, j)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		u = e
		v = c
		w = d
		x = j
		y = W
		goto a
	}
	k = aV
	goto B
C:
	aY = base.B2i32(c == 0)
	if c == 0 {
		aa = aY
		ab = c
		G = k
		ac = j
		goto L
	}
	base.MemoryFill(m, k+16, int32(0), c)
	I = k
	goto c
D:
	X = 0
	m.StepsLeft = b - 1
	a0 = Fn2668(m, e, X, X, l, 20)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a1 = m.G1
	if a1 == Y {
		u = e
		v = c
		w = l
		x = n
		y = Y
		goto a
	}
	s = a0
	goto E
F:
	t = e
	goto G
H:
	Z = 1
	m.StepsLeft = b - 1
	a4 = Fn2663(m, Z, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		u = t
		v = c
		w = s
		x = n
		y = 2
		goto a
	}
	F = a4
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	goto K
M:
	I = G
	goto c
O:
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	H = a9
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2311(m, H, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = H
		v = ae
		w = af
		x = ag
		y = 3
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	bo = Fn2338(m, f, 17940296)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bp = m.G1
	if bp == ah {
		L = g
		N = p
		O = f
		P = ah
		goto b
	}
	o = bo
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	if ai != 0 {
		J = ai
		goto e
	}
	aj = 0
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = *(*int32)(unsafe.Add(a, uint32(br+28)))
	if ak == aj {
		J = aj
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	J = bs
e:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = J
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = al
	K = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn6395(m, o, f, K)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		L = o
		N = K
		O = f
		P = 2
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return f
}
func Fn6425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, D, E, F, G, H, e, I, J, K, L, c, f, d, p, N int32
	var O, P, Q, R, S, T, k, U, q, l, V, W, r, X, s, t int32
	var g, u, Y, v, n, Z, w, aa, ab, x, ac, h, o, ad, ae, af int32
	var y, ag, z, ah, A, B, C, ai, aj, ak, al, am, an, i, ao, ap int32
	var aq int32
	j = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	f = l1
	d = l2
	p = j
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	k = j
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	g = p
	u = j
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	n = g
i:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(k == w) != 0 {
		goto j
	}
	x = c
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	h = x
	o = n
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
o:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	z = h
q:
	ah = m.G1
	if ah == 0 {
		goto r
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
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = I
	f = L
	d = J
	p = K
	goto c
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 16
	m.StepsLeft = b
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	k = T
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = 8
	V = *(*int32)(unsafe.Add(a, uint32(q+l)))
	W = *(*int32)(unsafe.Add(a, uint32(V+l)))
	r = W + l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(X+16)))
	t = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if t == 3 {
		r = s
		goto s
	}
	g = q
	u = t
	goto g
h:
	if u != 0 {
		h = c
		o = g
		goto m
	}
	v = g + 12
	*(*int32)(unsafe.Add(a, uint32(v))) = 3786
	n = v
	goto i
j:
	m.StepsLeft = b - 1
	aa = Fn6426(m, c, f, d)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		A = c
		B = n
		C = 0
		goto a
	}
	x = aa
	goto k
l:
	m.StepsLeft = b
	return 10
n:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 3787
	goto o
p:
	m.StepsLeft = b - 1
	af = Fn6427(m, h, f, d)
	a = m.M
	b = m.StepsLeft
	y = 1
	ag = m.G1
	if ag == y {
		A = h
		B = o
		C = y
		goto a
	}
	z = af
	goto q
r:
	m.StepsLeft = b
	return z
}
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, d, D, E, F, G, H, I, i, j, f int32
	var p, q, r, J, K, L, N, O, P, Q, k, R, S, l, s, T int32
	var U, c, h, n, V, t, W, X, o, Y, Z, aa, u, ab, v, ac int32
	var w, x, ad, ae, af, ag, ah, ai, e, aj, ak, al int32
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	i = l0
	j = l1
	f = l2
	p = g
	q = g
	r = g
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = g
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	c = p
	h = q
	n = r
g:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(k == t) != 0 {
		goto h
	}
	o = h
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
k:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	v = f
m:
	ac = m.G1
	if ac == 0 {
		goto n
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
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = D
	j = I
	f = E
	p = F
	q = G
	r = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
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
	l = S - 32
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 42949725210
	s = f + 4
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T+8)))
	c = l
	h = U
	n = s
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn6166(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = h
		x = 0
		goto a
	}
	o = W
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3694
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 12
	goto k
l:
	m.StepsLeft = b - 1
	aa = Fn6416(m, i, j, f)
	a = m.M
	b = m.StepsLeft
	u = 1
	ab = m.G1
	if ab == u {
		w = o
		x = u
		goto a
	}
	v = aa
	goto m
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return v
}
func Fn6436(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, N, O, P, Q, R, k, S, T, U, l, b, v, V, W, X int32
	var Y, Z, aa, ab, n, ac, o, ad, w, f, ae, g, h, af, x, ag int32
	var ah, ai, aj, ak, al, am, i, an, ao, ap, aq, ar, as, at, au, y int32
	var av, aw, z, ax, ay, az, aA, aB, aC, A, aD, aE, aF, aG, aH, B int32
	var aI, p, aJ, e, d, j, aK, aL, C, aM, D, E, q, r, F, aN int32
	var aO, G, aP, H, s, aQ, I, J, K, L, aR, aS, aT, aU, aV, aW int32
	var t, aX, aY, aZ int32
	u = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	l = l0
	b = l1
	v = u
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	n = u
h:
	ac = m.G1
	if ac != 0 {
		goto i
	}
	o = base.B2i32(b == 0)
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	g = l
	h = o
l:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(n == x) != 0 {
		goto m
	}
	p = b
n:
	aJ = m.G1
	if aJ == 0 {
		q = g
		r = p
		F = h
		goto o
	}
	e = g
	d = p
	j = h
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	E = e
r:
	q = E
	r = d
	F = j
o:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	H = q
t:
	s = H
a:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = S
	b = U
	v = T
	goto f
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = L
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = K
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	m.StepsLeft = c
	return 0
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
	o = v
	goto j
k:
	if o != 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w&31 == 8 {
		e = l
		d = b
		j = w
		goto p
	}
c:
	f = 2
	ae = base.B2i32(b == f)
	if b == f {
		s = f
		goto a
	}
	g = f
	h = ae
	goto l
m:
	ag = m.G1
	if ag == 2 {
		goto v
	}
	i = b
w:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto x
	}
	y = 0
y:
	if base.B2i32(an == 0)|base.B2i32(y == 0) != 0 {
		goto z
	}
	z = i
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = m.G1
	if aI == 1 {
		I = g
		J = b
		K = h
		L = 0
		goto b
	}
	p = B
	goto n
v:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am
	goto w
C:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + A
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + A
	B = 0
	goto d
x:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	y = au
	goto y
z:
	m.StepsLeft = c - 1
	av = Fn4071(m, i, 8, 16836545, 3297)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto C
	}
	z = av
	goto A
B:
	B = z
	goto d
q:
	if e&1 != 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	C = aL
E:
	if C&2048 != 0 {
		goto F
	}
	if j&32768 != 0 {
		goto G
	}
	D = int32(uint32(j)>>16) & 15
H:
	if D == 0 {
		s = d
		goto a
	}
	E = d
	goto r
D:
	C = int32(uint32(e) >> 4)
	goto E
F:
	m.StepsLeft = c
	return d
G:
	aM = *(*int32)(unsafe.Add(a, uint32(d+24)))
	D = aM
	goto H
s:
	m.StepsLeft = c - 1
	aO = Fn2856(m, r)
	a = m.M
	c = m.StepsLeft
	G = 1
	aP = m.G1
	if aP == G {
		I = q
		J = r
		K = F
		L = G
		goto b
	}
	H = aO
	goto t
u:
	m.StepsLeft = c
	return s
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, C, D, E, F, G, H, k, I, g, J, e, l, K, n, o int32
	var L, N, p, b, q, d, h, r, O, i, P, f, Q, s, R, t int32
	var S, u, v, T, U, V, W, X, Y, Z, w, aa, ab, ac, ad, ae int32
	var af, ag, x, ah, ai, j, aj, y, z, ak, al, am, an, ao, ap, aq int32
	var A, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	B = m.G1
	if B == 2 {
		goto a
	}
	k = 0
b:
	I = m.G1
	if I == 0 {
		goto c
	}
d:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(k == u) != 0 {
		goto e
	}
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	m.StepsLeft = c
	return 0
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto b
c:
	g = 4
	J = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(J+e)))
	K = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(K+e)))
	o = l1 + g
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = L - N<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - g
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	h = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	O = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(O<<(uint(p)%32)+b+32) < uint32(h)) {
		goto d
	}
	i = 12
	P = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	f = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	s = b + i
	*(*int32)(unsafe.Add(a, uint32(s))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(b+f))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	R = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int64)(unsafe.Add(a, uint32(d-f))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-20))) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(d-i))) = s
	t = 16
	*(*int32)(unsafe.Add(a, uint32(d-24))) = b + t
	*(*int32)(unsafe.Add(a, uint32(d-t))) = P
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = c
	return 10
e:
	v = 0
	T = m.G1
	if T == 2 {
		goto i
	}
	w = v
j:
	aa = m.G1
	if aa == 2 {
		goto k
	}
	x = v
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	j = w
n:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(x == y) != 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
r:
	aw = m.G1
	if aw == 1 {
		goto h
	}
	goto f
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	w = Z
	goto j
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + A
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + A
	goto r
k:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = ag
	goto l
m:
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	j = ai
	goto n
o:
	z = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, z)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == z {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, D, E, F, G, H, I, k, J, g, K, e, l, L, n, o int32
	var N, O, p, b, q, d, h, r, P, i, Q, f, R, s, t, S int32
	var u, T, v, w, U, V, W, X, Y, Z, aa, x, ab, ac, ad, ae int32
	var af, ag, ah, y, ai, aj, j, ak, z, A, al, am, an, ao, ap, aq int32
	var ar, B, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	C = m.G1
	if C == 2 {
		goto a
	}
	k = 0
b:
	J = m.G1
	if J == 0 {
		goto c
	}
d:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(k == v) != 0 {
		goto e
	}
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	m.StepsLeft = c
	return 0
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = I
	goto b
c:
	g = 4
	K = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(K+e)))
	L = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(L+e)))
	o = l1 + g
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = N - O<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - g
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	h = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	P = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(P<<(uint(p)%32)+b+36) < uint32(h)) {
		goto d
	}
	i = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	f = 8
	R = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	s = 16
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(b+i))) = R
	*(*int32)(unsafe.Add(a, uint32(b+f))) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934594
	S = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int64)(unsafe.Add(a, uint32(d-f))) = 0
	u = 20
	*(*int32)(unsafe.Add(a, uint32(d-u))) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(d-i))) = t
	*(*int32)(unsafe.Add(a, uint32(d-24))) = b + u
	*(*int32)(unsafe.Add(a, uint32(d-s))) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = c
	return 10
e:
	w = 0
	U = m.G1
	if U == 2 {
		goto i
	}
	x = w
j:
	ab = m.G1
	if ab == 2 {
		goto k
	}
	y = w
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	j = x
n:
	ak = m.G1
	z = 0
	if base.B2i32(ak == z)|base.B2i32(y == z) != 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 1 {
		goto h
	}
	goto f
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto j
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + B
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + B
	goto r
k:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = ah
	goto l
m:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aj
	goto n
o:
	A = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, A)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == A {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, F, G, H, I, J, k, K, g, L, e, l, N, n, o int32
	var O, P, p, b, q, d, h, r, Q, i, R, f, S, s, t, u int32
	var T, v, U, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, z, aj, ak, j, al, A, B, am, an, ao, ap, aq int32
	var ar, as, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	D = m.G1
	if D == 2 {
		goto a
	}
	k = 0
b:
	K = m.G1
	if K == 0 {
		goto c
	}
d:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(k == w) != 0 {
		goto e
	}
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return 0
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	k = J
	goto b
c:
	g = 4
	L = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(L+e)))
	N = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(N+e)))
	o = l1 + g
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = O - P<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - g
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	h = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	Q = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(Q<<(uint(p)%32)+b+40) < uint32(h)) {
		goto d
	}
	i = 12
	R = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	f = 8
	S = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	s = 20
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b+u))) = S
	*(*int32)(unsafe.Add(a, uint32(b+i))) = l
	*(*int32)(unsafe.Add(a, uint32(b+f))) = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934594
	T = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int64)(unsafe.Add(a, uint32(d-f))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-s))) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(d-i))) = t
	v = 24
	*(*int32)(unsafe.Add(a, uint32(d-v))) = b + v
	*(*int32)(unsafe.Add(a, uint32(d-u))) = R
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = c
	return 10
e:
	x = 0
	V = m.G1
	if V == 2 {
		goto i
	}
	y = x
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	z = x
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	j = y
n:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(z == A) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 1 {
		goto h
	}
	goto f
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto j
s:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + C
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + C
	goto r
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	j = ak
	goto n
o:
	B = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, B)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == B {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, D, E, F, G, H, I, k, J, g, K, e, l, L, n, o int32
	var N, O, p, b, q, d, h, r, P, i, Q, f, R, s, t, S int32
	var u, T, v, w, U, V, W, X, Y, Z, aa, x, ab, ac, ad, ae int32
	var af, ag, ah, y, ai, aj, j, ak, z, A, al, am, an, ao, ap, aq int32
	var ar, B, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	C = m.G1
	if C == 2 {
		goto a
	}
	k = 0
b:
	J = m.G1
	if J == 0 {
		goto c
	}
d:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(k == v) != 0 {
		goto e
	}
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	m.StepsLeft = c
	return 0
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = I
	goto b
c:
	g = 4
	K = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(K+e)))
	L = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(L+e)))
	o = l1 + g
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = N - O<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - g
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	h = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	P = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(P<<(uint(p)%32)+b+36) < uint32(h)) {
		goto d
	}
	i = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	f = 8
	R = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	s = 16
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(b+i))) = R
	*(*int32)(unsafe.Add(a, uint32(b+f))) = l
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 2
	S = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int64)(unsafe.Add(a, uint32(d-f))) = 0
	u = 20
	*(*int32)(unsafe.Add(a, uint32(d-u))) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(d-i))) = t
	*(*int32)(unsafe.Add(a, uint32(d-24))) = b + u
	*(*int32)(unsafe.Add(a, uint32(d-s))) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = c
	return 10
e:
	w = 0
	U = m.G1
	if U == 2 {
		goto i
	}
	x = w
j:
	ab = m.G1
	if ab == 2 {
		goto k
	}
	y = w
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	j = x
n:
	ak = m.G1
	z = 0
	if base.B2i32(ak == z)|base.B2i32(y == z) != 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 1 {
		goto h
	}
	goto f
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto j
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + B
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + B
	goto r
k:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = ah
	goto l
m:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aj
	goto n
o:
	A = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, A)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == A {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, F, G, H, I, J, k, K, f, L, e, l, N, n, o int32
	var O, P, p, b, q, d, g, r, Q, h, R, i, S, s, t, u int32
	var T, v, U, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, z, aj, ak, j, al, A, B, am, an, ao, ap, aq int32
	var ar, as, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	D = m.G1
	if D == 2 {
		goto a
	}
	k = 0
b:
	K = m.G1
	if K == 0 {
		goto c
	}
d:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(k == w) != 0 {
		goto e
	}
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return 0
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	k = J
	goto b
c:
	f = 4
	L = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(L+e)))
	N = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(N+e)))
	o = l1 + f
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = O - P<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - f
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	g = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	Q = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(Q<<(uint(p)%32)+b+40) < uint32(g)) {
		goto d
	}
	h = 12
	R = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	i = 8
	S = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	s = 20
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b+u))) = S
	*(*int32)(unsafe.Add(a, uint32(b+h))) = l
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 8589934594
	T = *(*int32)(unsafe.Add(a, uint32(r+i)))
	*(*int64)(unsafe.Add(a, uint32(d-i))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-s))) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(d-h))) = t
	v = 24
	*(*int32)(unsafe.Add(a, uint32(d-v))) = b + v
	*(*int32)(unsafe.Add(a, uint32(d-u))) = R
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	m.StepsLeft = c
	return 10
e:
	x = 0
	V = m.G1
	if V == 2 {
		goto i
	}
	y = x
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	z = x
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	j = y
n:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(z == A) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 1 {
		goto h
	}
	goto f
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto j
s:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + C
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + C
	goto r
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	j = ak
	goto n
o:
	B = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, B)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == B {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, F, G, H, I, J, k, K, g, L, e, l, N, n, o int32
	var O, P, p, b, q, d, h, r, Q, i, R, f, S, s, t, u int32
	var T, v, U, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, z, aj, ak, j, al, A, B, am, an, ao, ap, aq int32
	var ar, as, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	D = m.G1
	if D == 2 {
		goto a
	}
	k = 0
b:
	K = m.G1
	if K == 0 {
		goto c
	}
d:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(k == w) != 0 {
		goto e
	}
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return 0
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	k = J
	goto b
c:
	g = 4
	L = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(L+e)))
	N = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(N+e)))
	o = l1 + g
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = O - P<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - g
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	h = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	Q = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(Q<<(uint(p)%32)+b+40) < uint32(h)) {
		goto d
	}
	i = 12
	R = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	f = 8
	S = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	s = 20
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b+u))) = S
	*(*int32)(unsafe.Add(a, uint32(b+i))) = l
	*(*int32)(unsafe.Add(a, uint32(b+f))) = 2
	T = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int64)(unsafe.Add(a, uint32(d-f))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-s))) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(d-i))) = t
	v = 24
	*(*int32)(unsafe.Add(a, uint32(d-v))) = b + v
	*(*int32)(unsafe.Add(a, uint32(d-u))) = R
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	m.StepsLeft = c
	return 10
e:
	x = 0
	V = m.G1
	if V == 2 {
		goto i
	}
	y = x
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	z = x
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	j = y
n:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(z == A) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 1 {
		goto h
	}
	goto f
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto j
s:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + C
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + C
	goto r
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	j = ak
	goto n
o:
	B = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, B)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == B {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, F, G, H, I, J, j, K, g, L, e, k, N, l, n int32
	var O, P, o, b, p, d, h, q, Q, r, R, f, S, s, t, u int32
	var v, T, U, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, z, aj, ak, i, al, A, B, am, an, ao, ap, aq int32
	var ar, as, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	D = m.G1
	if D == 2 {
		goto a
	}
	j = 0
b:
	K = m.G1
	if K == 0 {
		goto c
	}
d:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(j == w) != 0 {
		goto e
	}
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return 0
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = J
	goto b
c:
	g = 4
	L = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	e = 8
	k = *(*int32)(unsafe.Add(a, uint32(L+e)))
	N = *(*int32)(unsafe.Add(a, uint32(k+e)))
	l = *(*int32)(unsafe.Add(a, uint32(N+e)))
	n = l1 + g
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	o = 2
	b = O - P<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(n))) = b - g
	p = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	h = d - 28
	q = *(*int32)(unsafe.Add(a, uint32(l+e)))
	Q = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if !(uint32(Q<<(uint(o)%32)+b+44) < uint32(h)) {
		goto d
	}
	r = 12
	R = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	f = 8
	S = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	s = 24
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 20
	*(*int32)(unsafe.Add(a, uint32(b+u))) = S
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	*(*int64)(unsafe.Add(a, uint32(b+f))) = 8589934594
	T = *(*int32)(unsafe.Add(a, uint32(q+f)))
	*(*int64)(unsafe.Add(a, uint32(d-f))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-u))) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(d-r))) = t
	*(*int32)(unsafe.Add(a, uint32(d-s))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(d-v))) = R
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	m.StepsLeft = c
	return 10
e:
	x = 0
	V = m.G1
	if V == 2 {
		goto i
	}
	y = x
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	z = x
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	i = y
n:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(z == A) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 1 {
		goto h
	}
	goto f
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto j
s:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + C
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = i
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + C
	goto r
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	i = ak
	goto n
o:
	B = 1
	m.StepsLeft = c - 1
	Fn6145(m, i, B)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == B {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, F, G, H, I, J, k, K, f, L, e, l, N, n, o int32
	var O, P, p, b, q, d, g, r, Q, h, R, i, S, s, t, u int32
	var v, T, U, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, z, aj, ak, j, al, A, B, am, an, ao, ap, aq int32
	var ar, as, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	D = m.G1
	if D == 2 {
		goto a
	}
	k = 0
b:
	K = m.G1
	if K == 0 {
		goto c
	}
d:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(k == w) != 0 {
		goto e
	}
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	m.StepsLeft = c
	return 0
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	k = J
	goto b
c:
	f = 4
	L = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(L+e)))
	N = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(N+e)))
	o = l1 + f
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = O - P<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - f
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	g = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	Q = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(Q<<(uint(p)%32)+b+44) < uint32(g)) {
		goto d
	}
	h = 12
	R = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	i = 8
	S = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	s = 24
	t = b + s
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 20
	*(*int32)(unsafe.Add(a, uint32(b+u))) = S
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b+v))) = l
	*(*int32)(unsafe.Add(a, uint32(b+h))) = 2
	T = *(*int32)(unsafe.Add(a, uint32(r+i)))
	*(*int64)(unsafe.Add(a, uint32(d-i))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-u))) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(d-h))) = t
	*(*int32)(unsafe.Add(a, uint32(d-s))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(d-v))) = R
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	m.StepsLeft = c
	return 10
e:
	x = 0
	V = m.G1
	if V == 2 {
		goto i
	}
	y = x
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	z = x
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	j = y
n:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(z == A) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 1 {
		goto h
	}
	goto f
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto j
s:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + C
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + C
	goto r
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	j = ak
	goto n
o:
	B = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, B)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == B {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, D, E, F, G, H, I, k, J, f, K, e, l, L, n, o int32
	var N, O, p, b, q, d, g, r, P, h, Q, i, R, s, t, u int32
	var S, T, v, w, U, V, W, X, Y, Z, aa, x, ab, ac, ad, ae int32
	var af, ag, ah, y, ai, aj, j, ak, z, A, al, am, an, ao, ap, aq int32
	var ar, B, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	C = m.G1
	if C == 2 {
		goto a
	}
	k = 0
b:
	J = m.G1
	if J == 0 {
		goto c
	}
d:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(k == v) != 0 {
		goto e
	}
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	m.StepsLeft = c
	return 0
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = I
	goto b
c:
	f = 4
	K = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	e = 8
	l = *(*int32)(unsafe.Add(a, uint32(K+e)))
	L = *(*int32)(unsafe.Add(a, uint32(l+e)))
	n = *(*int32)(unsafe.Add(a, uint32(L+e)))
	o = l1 + f
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	p = 2
	b = N - O<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = b - f
	q = l0 + e
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	g = d - 28
	r = *(*int32)(unsafe.Add(a, uint32(n+e)))
	P = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if !(uint32(P<<(uint(p)%32)+b+48) < uint32(g)) {
		goto d
	}
	h = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	i = 8
	R = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	s = b + 28
	*(*int32)(unsafe.Add(a, uint32(s))) = 286326787
	t = 24
	*(*int32)(unsafe.Add(a, uint32(b+t))) = R
	u = 20
	*(*int32)(unsafe.Add(a, uint32(b+u))) = l
	*(*int64)(unsafe.Add(a, uint32(b+h))) = 8589934594
	S = *(*int32)(unsafe.Add(a, uint32(r+i)))
	*(*int64)(unsafe.Add(a, uint32(d-i))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-u))) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(d-h))) = s
	*(*int32)(unsafe.Add(a, uint32(d-t))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(d-16))) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	m.StepsLeft = c
	return 10
e:
	w = 0
	U = m.G1
	if U == 2 {
		goto i
	}
	x = w
j:
	ab = m.G1
	if ab == 2 {
		goto k
	}
	y = w
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	j = x
n:
	ak = m.G1
	z = 0
	if base.B2i32(ak == z)|base.B2i32(y == z) != 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 1 {
		goto h
	}
	goto f
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto j
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + B
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + B
	goto r
k:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = ah
	goto l
m:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aj
	goto n
o:
	A = 1
	m.StepsLeft = c - 1
	Fn6145(m, j, A)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == A {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, y, z, A, B, C, b, D, E, F, G, H, I, J, K, L int32
	var g, h, d, i, q, r, s, t, u, N, O, P, Q, R, S, T int32
	var v, U, V, W, X, Y, Z, aa, j, k, l, n, o, p, ab, w int32
	var ac, ad, x, ae, af, ag, ah, ai, aj, ak, c, al, am, an int32
	f = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	q = f
	r = f
	s = f
	t = f
	u = f
b:
	N = m.G1
	if N == 2 {
		goto c
	}
	v = f
d:
	U = m.G1
	if U == 0 {
		goto e
	}
	j = d
	k = q
	l = r
	n = s
	o = t
	p = u
f:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(v == w) != 0 {
		goto g
	}
	x = g
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 36
	C = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = D
	h = E
	d = F
	i = G
	q = L
	r = H
	s = I
	t = J
	u = K
	goto b
j:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 36
	m.StepsLeft = e
	return 0
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = T
	goto d
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+20)))
	j = aa
	k = Z
	l = V
	n = W
	o = X
	p = Y
	goto f
g:
	m.StepsLeft = e - 1
	ac = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, k, j)
	a = m.M
	e = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto j
	}
	x = ac
	goto h
i:
	m.StepsLeft = e
	return x
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, z, A, B, C, D, b, E, F, G, H, I, J, K, L, N int32
	var g, q, c, h, r, s, t, u, v, O, P, Q, R, S, T, U int32
	var w, V, W, X, Y, Z, aa, ab, ac, i, j, k, l, n, o, p int32
	var ad, x, ae, af, y, ag, ah, ai, aj, ak, al, am, d, an, ao, ap int32
	f = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	g = l0
	q = l1
	c = l2
	h = l3
	r = f
	s = f
	t = f
	u = f
	v = f
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	w = f
d:
	V = m.G1
	if V == 0 {
		goto e
	}
	i = q
	j = c
	k = r
	l = s
	n = t
	o = u
	p = v
f:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(w == x) != 0 {
		goto g
	}
	y = g
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 36
	D = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = E
	q = F
	c = G
	h = H
	r = N
	s = I
	t = J
	u = K
	v = L
	goto b
j:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 36
	m.StepsLeft = e
	return 0
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = U
	goto d
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+24)))
	i = W
	j = ac
	k = ab
	l = X
	n = Y
	o = Z
	p = aa
	goto f
g:
	m.StepsLeft = e - 1
	ae = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, k, j)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto j
	}
	y = ae
	goto h
i:
	m.StepsLeft = e
	return y
}
func Fn6571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, N, O, P, Q, R, l, S, T, U, e, n, o, V, W, X int32
	var Y, Z, aa, ab, p, ac, v, ad, ae, q, af, w, x, c, r, s int32
	var ag, f, ah, t, ai, aj, ak, al, g, y, am, an, ao, ap, aq, ar int32
	var as, at, d, au, av, aw, ax, ay, az, aA, z, aB, A, h, aC, B int32
	var C, aD, aE, D, aF, aG, aH, aI, aJ, aK, E, aL, aM, aN, aO, aP int32
	var F, G, aQ, i, aR, H, j, aS, aT, aU, aV, I, J, K, L, aW int32
	var aX, aY, aZ, a0, a1, u, a2, a3, a4 int32
	k = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	n = k
	o = k
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	p = k
g:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(p == v) != 0 {
		goto h
	}
	q = e
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	c = q
	r = n
	s = o
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	g = c
	y = r
m:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	i = g
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	j = i
a:
	aS = m.G1
	if aS == 0 {
		goto q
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
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = S
	n = U
	o = T
	goto e
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = L
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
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
	p = ab
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn2338(m, e, 17941972)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		I = e
		J = n
		K = o
		L = 0
		goto b
	}
	q = ad
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	c = w
	r = x
	s = base.B2i32(x == 0)
	goto k
l:
	if s != 0 {
		j = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ah & 15 {
	case 0:
		goto r
	case 1:
	default:
		j = c
		goto a
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(f+20)))
	g = al
	y = f
	goto m
r:
	t = 8
	ai = *(*int32)(unsafe.Add(a, uint32(f+t)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+t)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+176))))
	if ak&t == 0 {
		j = c
		goto a
	}
	goto s
n:
	an = m.G1
	if an == 2 {
		goto t
	}
	d = g
u:
	au = m.G1
	if au == 2 {
		goto v
	}
	z = 0
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	h = d
y:
	aC = m.G1
	B = 0
	if base.B2i32(aC == B)|base.B2i32(z == B) != 0 {
		goto z
	}
	D = h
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
	aQ = m.G1
	if aQ == G {
		I = g
		J = y
		K = s
		L = G
		goto b
	}
	i = F
	goto o
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	d = at
	goto u
C:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = C
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + E
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + E
	F = 0
	goto c
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	z = aA
	goto w
x:
	if 170 < uint32(d) {
		goto D
	}
	A = d
E:
	h = A
	goto y
D:
	A = int32(uint32(d) >> 4)
	goto E
z:
	C = 0
	m.StepsLeft = b - 1
	aD = Fn5573(m, h, C)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto C
	}
	D = aD
	goto A
B:
	F = D
	goto c
p:
	if i != 0 {
		goto F
	}
	H = 2
G:
	m.StepsLeft = b
	return H
F:
	H = i
	goto G
q:
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	m.StepsLeft = b
	return aV
}
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, I, J, K, L, N, O, f, P, Q, n, R, S, T, o int32
	var p, g, U, V, q, r, W, X, Y, Z, aa, ab, ac, s, ad, ae int32
	var af, ag, ah, ai, aj, t, ak, al, c, h, am, u, an, ao, ap, aq int32
	var ar, as, at, au, v, av, aw, ax, ay, az, aA, aB, aC, w, aD, aE int32
	var aF, aG, aH, aI, aJ, x, aK, aL, aM, aN, aO, aP, aQ, y, aR, aS int32
	var d, i, aT, z, aU, aV, aW, aX, aY, aZ, a0, a1, A, a2, a3, a4 int32
	var a5, a6, B, a7, a8, a9, C, ba, bb, bc, bd, be, bf, bg, D, bh int32
	var bi, bj, bk, bl, bm, bn, E, bo, bp, e, j, bq, F, br, bs, bt int32
	var bu, bv, bw, bx, by, G, bz, bA, bB, bC, bD, bE, bF, k, bG, bH int32
	var bI, bJ, bK int32
	_, _, _ = an, aU, br
	l = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	f = l
c:
	P = m.G1
	if P == 0 {
		goto d
	}
	n = l
e:
	R = m.G1
	if R == 0 {
		goto f
	}
g:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(f == q) != 0 {
		goto h
	}
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
k:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	m.StepsLeft = b
	return
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = k
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	m.StepsLeft = b
	return
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	f = O
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	n = Q
	goto e
f:
	switch n {
	case 0, 2:
		goto s
	case 1:
		goto t
	default:
	}
u:
	m.StepsLeft = b
	return
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == -1 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn6793(m, l2, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6794(m, l2, g)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6792(m, l2, U, g)
	a = m.M
	b = m.StepsLeft
	goto u
t:
	m.StepsLeft = b - 1
	Fn6793(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	o = S - T
	if o < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6794(m, l2, o)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == -1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6794(m, l2, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
h:
	r = 0
	W = m.G1
	if W == 2 {
		goto v
	}
	s = r
w:
	ad = m.G1
	if ad == 2 {
		goto x
	}
	t = r
y:
	ak = m.G1
	if ak == 0 {
		goto z
	}
	h = s
A:
	am = m.G1
	u = 0
	if base.B2i32(am == u)|base.B2i32(t == u) != 0 {
		goto B
	}
C:
	ap = m.G1
	if ap == 0 {
		goto D
	}
E:
	aA = m.G1
	if aA == 1 {
		k = 0
		goto a
	}
	goto i
v:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	s = ac
	goto w
F:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + v
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = h
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + v
	goto E
x:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	t = aj
	goto y
z:
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 22
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16908255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16875860
	*(*int32)(unsafe.Add(a, uint32(c))) = 16881315
	h = c
	goto A
B:
	m.StepsLeft = b - 1
	an = Fn7259(m, 18572104, 16955816, h)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = 0
	aD = m.G1
	if aD == 2 {
		goto G
	}
	x = w
H:
	aK = m.G1
	if aK == 2 {
		goto I
	}
	y = w
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	i = x
L:
	aT = m.G1
	z = 0
	if base.B2i32(aT == z)|base.B2i32(y == z) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
P:
	B = 1
	a7 = m.G1
	if a7 == B {
		k = B
		goto a
	}
	goto m
G:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	x = aJ
	goto H
Q:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + A
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = i
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + A
	goto P
I:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	y = aQ
	goto J
K:
	aS = m.G0
	d = aS - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 28
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16908274
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875860
	*(*int32)(unsafe.Add(a, uint32(d))) = 16881296
	i = d
	goto L
M:
	m.StepsLeft = b - 1
	aU = Fn7259(m, 18572104, 16955816, i)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	C = 0
	ba = m.G1
	if ba == 2 {
		goto R
	}
	D = C
S:
	bh = m.G1
	if bh == 2 {
		goto T
	}
	E = C
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	j = D
W:
	bq = m.G1
	F = 0
	if base.B2i32(bq == F)|base.B2i32(E == F) != 0 {
		goto X
	}
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 1 {
		k = 2
		goto a
	}
	goto q
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	D = bg
	goto S
ab:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + G
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = j
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + G
	goto aa
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	E = bn
	goto U
V:
	bp = m.G0
	e = bp - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 28
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16908274
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16875860
	*(*int32)(unsafe.Add(a, uint32(e))) = 16881296
	j = e
	goto W
X:
	m.StepsLeft = b - 1
	br = Fn7259(m, 18572104, 16955816, j)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6861(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, C, D, E, F, G, b, H, I, J, K, L, N, O, c, i int32
	var r, s, t, u, v, P, Q, R, S, T, U, V, w, W, x, y int32
	var g, j, h, k, X, Y, Z, l, n, o, aa, z, ab, ac, p, ad int32
	var A, B, q, ae, af, ag, ah, ai, aj, ak, d, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	c = l0
	i = l1
	r = f
	s = f
	t = f
	u = f
	v = f
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	w = f
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	g = s
	j = t
	h = u
	k = v
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	l = r
	n = j
	o = k
i:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(w == z) != 0 {
		goto j
	}
	p = g
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	B = h
m:
	q = B
a:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 28
	G = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = H
	i = I
	r = O
	s = J
	t = L
	u = N
	v = K
	goto c
o:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 28
	m.StepsLeft = e
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = V
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = x
	j = base.B2i32(uint32(y) <= uint32(x))
	h = 0
	k = y
	goto g
h:
	if j != 0 {
		q = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	l = Y
	n = Z
	o = k - g
	goto i
j:
	m.StepsLeft = e - 1
	ab = Fn6845(m, g, i, o, n, l)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto o
	}
	p = ab
	goto k
l:
	if p == 0 {
		q = h
		goto a
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p + A
	B = A
	goto m
n:
	m.StepsLeft = e
	return q
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, h, i, t, u, b, v, w, f, o, x, p, j, y, k, l int32
	var q, c, r, s, e, z int32
	var g, A, B, C, D, E, F, G, H int64
	n = l1
	h = l2
	i = l3
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(n)
	v = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+27)) = w
	if i != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(i)
		f = 4
	} else {
		f = 3
	}
	o = b + 24
	if n != 0 {
		x = 35
		*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(x)
		p = f + 1
	} else {
		p = f
	}
	if h != 0 {
		*(*uint8)(unsafe.Add(a, uint32(p+o))) = uint8(h)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0+368))) = 0
	j = l0 + 176
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	l = l0 + 28
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4 <= uint32(k) {
		m.StepsLeft = d - 1
		c = Fn7300(m, 36)
		a = m.M
		d = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l))) = c
		if c == 0 {
		} else {
			A = *(*int64)(unsafe.Add(a, uint32(b)+36))
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
			B = *(*int64)(unsafe.Add(a, uint32(b)+28))
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
			C = *(*int64)(unsafe.Add(a, uint32(b)+20))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
			D = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(c))) = D
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
		}
	} else {
		r = l0 + 32
		s = 36
		e = r + k*s
		E = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = H
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(l))) = r + z*s
	}
	m.G0 = b + 48
	m.StepsLeft = d
	return
}
func Fn6940(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, K, L, N, O, P, f, Q, R, S, T, o, g, w, x, U int32
	var V, W, X, Y, Z, aa, y, ab, ac, z, p, h, ad, b, d, ae int32
	var af, i, ag, A, B, ah, ai, aj, ak, al, j, am, an, ao, ap, q int32
	var r, e, C, aq, ar, as, at, au, av, aw, D, ax, ay, s, t, az int32
	var E, aA, aB, F, aC, aD, aE, aF, aG, aH, aI, k, aJ, aK, aL, G int32
	var aM, H, aN, u, aO, aP, I, J, v, aQ, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY int32
	n = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	o = l0
	g = l1
	w = n
	x = n
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	y = n
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	b = w
	d = x
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	i = o
j:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(y == A) != 0 {
		goto k
	}
	H = i
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	u = H
n:
	aO = m.G1
	if aO == 0 {
		goto o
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
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = Q
	g = R
	w = S
	x = T
	goto d
p:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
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
	y = aa
	goto f
g:
	ac = m.G0
	z = ac - 16
	m.G0 = z
	p = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(44)))
	m.StepsLeft = c - 1
	h = Fn7300(m, p)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if ad&3 == 0 {
		goto a
	}
	if p == 0 {
		goto a
	}
	base.MemoryFill(m, h, int32(0), p)
a:
	b = h
	d = z
	goto h
i:
	if b != 0 {
		u = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 44
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	i = af
	goto j
k:
	B = 0
	ah = m.G1
	if ah == 2 {
		goto q
	}
	q = i
	r = 16944681
	e = d
	C = B
r:
	aq = m.G1
	if aq == 2 {
		goto s
	}
	D = B
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	t = C
v:
	az = m.G1
	E = 0
	if base.B2i32(az == E)|base.B2i32(D == E) != 0 {
		goto w
	}
	F = e
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		goto p
	}
	H = G
	goto l
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = am
	r = an
	e = ao
	C = ap
	goto r
z:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	G = 0
	goto b
s:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	D = aw
	goto t
u:
	ay = m.G0
	s = ay - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	t = s
	goto v
w:
	m.StepsLeft = c - 1
	aA = Fn7123(m, q, r, e)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto z
	}
	F = aA
	goto x
y:
	m.G0 = t + 16
	G = F
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 131156
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	I = aP + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	m.G0 = d + 16
	m.StepsLeft = c
	return b
}
func Fn6948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, e, u, U, V, W, X, Y int32
	var Z, aa, j, ab, ac, v, ad, f, w, ae, k, c, af, ag, x, ah int32
	var y, z, ai, aj, ak, al, am, an, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, d, l, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var D, aH, aI, aJ, aK, aL, aM, aN, aO, aP, n, aQ, E, aR, aS, aT int32
	var aU, aV, g, aW, aX, aY, aZ, o, p, h, F, a0, a1, a2, a3, a4 int32
	var a5, a6, G, a7, a8, q, r, a9, H, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, bl, I, bm, bn, J, K, bo, bp, bq, br, bs int32
	var bt, L, bu, bv, bw int32
	var bx int64
	_, _ = az, ba
	s = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	u = s
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = s
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	ac = m.G0
	v = ac - 16
	m.G0 = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	w = base.B2i32(ad != 98)
i:
	ae = m.G1
	if w|ae == 0 {
		goto j
	}
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(j == y) != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	n = e
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = S
	u = T
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = K
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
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
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	c = Fn7300(m, k)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if af&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), k)
a:
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 131216
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bx = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	z = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	A = z
u:
	ap = m.G1
	if ap == 2 {
		goto v
	}
	B = z
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	l = A
y:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(B == C) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 1 {
		J = e
		K = 0
		goto b
	}
	goto l
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto u
D:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + D
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + D
	goto C
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	B = av
	goto w
x:
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7554
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16846133
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(d))) = 16892845
	l = d
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn7259(m, 18572104, 16955816, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aP
	goto p
q:
	E = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	o = n
	p = 16944681
	h = f
	F = E
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	G = E
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = F
J:
	a9 = m.G1
	H = 0
	if base.B2i32(a9 == H)|base.B2i32(G == H) != 0 {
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
c:
	I = 1
	bm = m.G1
	if bm == I {
		J = n
		K = I
		goto b
	}
	goto r
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aW
	p = aX
	h = aY
	F = aZ
	goto F
N:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto H
I:
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn7123(m, o, p, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto N
	}
	goto L
M:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, e, u, U, V, W, X, Y int32
	var Z, aa, j, ab, ac, v, ad, f, w, ae, k, c, af, ag, x, ah int32
	var ai, y, z, aj, ak, al, am, an, ao, ap, A, aq, ar, as, at, au int32
	var av, aw, B, ax, ay, d, l, az, C, aA, aB, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, n, aR, E, aS, aT int32
	var aU, aV, aW, g, aX, aY, aZ, a0, o, p, h, F, a1, a2, a3, a4 int32
	var a5, a6, a7, G, a8, a9, q, r, ba, H, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, i, bk, bl, bm, I, bn, bo, J, K, bp, bq, br, bs int32
	var bt, bu, L, bv, bw, bx int32
	var by int64
	_, _ = aA, bb
	s = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	u = s
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = s
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	ac = m.G0
	v = ac - 16
	m.G0 = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	w = base.B2i32(ad != 96)
i:
	ae = m.G1
	if w|ae == 0 {
		goto j
	}
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(j == y) != 0 {
		goto k
	}
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	n = e
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = S
	u = T
	goto e
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = K
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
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
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	c = Fn7300(m, k)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if af&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), k)
a:
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	ah = 133
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	by = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	z = 0
	aj = m.G1
	if aj == 2 {
		goto t
	}
	A = z
u:
	aq = m.G1
	if aq == 2 {
		goto v
	}
	B = z
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	l = A
y:
	az = m.G1
	C = 0
	if base.B2i32(az == C)|base.B2i32(B == C) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 1 {
		J = e
		K = 0
		goto b
	}
	goto l
t:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	A = ap
	goto u
D:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + D
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = l
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
	goto C
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	B = aw
	goto w
x:
	ay = m.G0
	d = ay - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6817
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16846092
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(d))) = 16892142
	l = d
	goto y
z:
	m.StepsLeft = b - 1
	aA = Fn7259(m, 18572104, 16955816, l)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aQ
	goto p
q:
	E = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	o = n
	p = 16944681
	h = f
	F = E
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	G = E
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	r = F
J:
	ba = m.G1
	H = 0
	if base.B2i32(ba == H)|base.B2i32(G == H) != 0 {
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
	I = 1
	bn = m.G1
	if bn == I {
		J = n
		K = I
		goto b
	}
	goto r
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aX
	p = aY
	h = aZ
	F = a0
	goto F
N:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = a7
	goto H
I:
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto J
K:
	m.StepsLeft = b - 1
	bb = Fn7123(m, o, p, h)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto N
	}
	goto L
M:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, e, u, U, V, W, X, Y int32
	var Z, aa, j, ab, ac, v, ad, f, w, ae, k, c, af, ag, x, ah int32
	var y, z, ai, aj, ak, al, am, an, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, d, l, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var D, aH, aI, aJ, aK, aL, aM, aN, aO, aP, n, aQ, E, aR, aS, aT int32
	var aU, aV, g, aW, aX, aY, aZ, o, p, h, F, a0, a1, a2, a3, a4 int32
	var a5, a6, G, a7, a8, q, r, a9, H, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, bl, I, bm, bn, J, K, bo, bp, bq, br, bs int32
	var bt, L, bu, bv, bw int32
	var bx int64
	_, _ = az, ba
	s = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	u = s
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = s
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	ac = m.G0
	v = ac - 16
	m.G0 = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	w = base.B2i32(ad != 89)
i:
	ae = m.G1
	if w|ae == 0 {
		goto j
	}
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(j == y) != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	n = e
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = S
	u = T
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = K
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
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
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	c = Fn7300(m, k)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if af&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), k)
a:
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 131180
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bx = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	z = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	A = z
u:
	ap = m.G1
	if ap == 2 {
		goto v
	}
	B = z
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	l = A
y:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(B == C) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 1 {
		J = e
		K = 0
		goto b
	}
	goto l
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto u
D:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + D
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + D
	goto C
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	B = av
	goto w
x:
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6110
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16846001
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(d))) = 16889610
	l = d
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn7259(m, 18572104, 16955816, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aP
	goto p
q:
	E = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	o = n
	p = 16944681
	h = f
	F = E
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	G = E
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = F
J:
	a9 = m.G1
	H = 0
	if base.B2i32(a9 == H)|base.B2i32(G == H) != 0 {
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
c:
	I = 1
	bm = m.G1
	if bm == I {
		J = n
		K = I
		goto b
	}
	goto r
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aW
	p = aX
	h = aY
	F = aZ
	goto F
N:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto H
I:
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn7123(m, o, p, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto N
	}
	goto L
M:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, e, u, U, V, W, X, Y int32
	var Z, aa, j, ab, ac, v, ad, f, w, ae, k, c, af, ag, x, ah int32
	var y, z, ai, aj, ak, al, am, an, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, d, l, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var D, aH, aI, aJ, aK, aL, aM, aN, aO, aP, n, aQ, E, aR, aS, aT int32
	var aU, aV, g, aW, aX, aY, aZ, o, p, h, F, a0, a1, a2, a3, a4 int32
	var a5, a6, G, a7, a8, q, r, a9, H, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, bl, I, bm, bn, J, K, bo, bp, bq, br, bs int32
	var bt, L, bu, bv, bw int32
	var bx int64
	_, _ = az, ba
	s = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	u = s
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = s
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	ac = m.G0
	v = ac - 16
	m.G0 = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	w = base.B2i32(ad != 83)
i:
	ae = m.G1
	if w|ae == 0 {
		goto j
	}
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(j == y) != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	n = e
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = S
	u = T
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = K
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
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
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	c = Fn7300(m, k)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if af&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), k)
a:
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 131123
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bx = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	z = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	A = z
u:
	ap = m.G1
	if ap == 2 {
		goto v
	}
	B = z
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	l = A
y:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(B == C) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 1 {
		J = e
		K = 0
		goto b
	}
	goto l
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto u
D:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + D
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + D
	goto C
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	B = av
	goto w
x:
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4036
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16846812
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(d))) = 16893142
	l = d
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn7259(m, 18572104, 16955816, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aP
	goto p
q:
	E = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	o = n
	p = 16944681
	h = f
	F = E
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	G = E
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = F
J:
	a9 = m.G1
	H = 0
	if base.B2i32(a9 == H)|base.B2i32(G == H) != 0 {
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
c:
	I = 1
	bm = m.G1
	if bm == I {
		J = n
		K = I
		goto b
	}
	goto r
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aW
	p = aX
	h = aY
	F = aZ
	goto F
N:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto H
I:
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn7123(m, o, p, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto N
	}
	goto L
M:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, e, u, U, V, W, X, Y int32
	var Z, aa, j, ab, ac, v, ad, f, w, ae, k, c, af, ag, x, ah int32
	var y, z, ai, aj, ak, al, am, an, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, d, l, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var D, aH, aI, aJ, aK, aL, aM, aN, aO, aP, n, aQ, E, aR, aS, aT int32
	var aU, aV, g, aW, aX, aY, aZ, o, p, h, F, a0, a1, a2, a3, a4 int32
	var a5, a6, G, a7, a8, q, r, a9, H, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, bl, I, bm, bn, J, K, bo, bp, bq, br, bs int32
	var bt, L, bu, bv, bw int32
	var bx int64
	_, _ = az, ba
	s = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	u = s
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = s
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	ac = m.G0
	v = ac - 16
	m.G0 = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	w = base.B2i32(ad != 109)
i:
	ae = m.G1
	if w|ae == 0 {
		goto j
	}
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(j == y) != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	n = e
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = S
	u = T
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = K
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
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
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	c = Fn7300(m, k)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if af&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), k)
a:
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 131210
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bx = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	z = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	A = z
u:
	ap = m.G1
	if ap == 2 {
		goto v
	}
	B = z
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	l = A
y:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(B == C) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 1 {
		J = e
		K = 0
		goto b
	}
	goto l
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto u
D:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + D
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + D
	goto C
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	B = av
	goto w
x:
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6931
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16846833
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(d))) = 16879354
	l = d
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn7259(m, 18572104, 16955816, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aP
	goto p
q:
	E = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	o = n
	p = 16944681
	h = f
	F = E
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	G = E
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = F
J:
	a9 = m.G1
	H = 0
	if base.B2i32(a9 == H)|base.B2i32(G == H) != 0 {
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
c:
	I = 1
	bm = m.G1
	if bm == I {
		J = n
		K = I
		goto b
	}
	goto r
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aW
	p = aX
	h = aY
	F = aZ
	goto F
N:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto H
I:
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn7123(m, o, p, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto N
	}
	goto L
M:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6967(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, e, u, U, V, W, X, Y int32
	var Z, aa, j, ab, ac, v, ad, f, w, ae, k, c, af, ag, x, ah int32
	var y, z, ai, aj, ak, al, am, an, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, d, l, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var D, aH, aI, aJ, aK, aL, aM, aN, aO, aP, n, aQ, E, aR, aS, aT int32
	var aU, aV, g, aW, aX, aY, aZ, o, p, h, F, a0, a1, a2, a3, a4 int32
	var a5, a6, G, a7, a8, q, r, a9, H, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, bl, I, bm, bn, J, K, bo, bp, bq, br, bs int32
	var bt, L, bu, bv, bw int32
	var bx int64
	_, _ = az, ba
	s = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	e = l0
	u = s
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = s
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	ac = m.G0
	v = ac - 16
	m.G0 = v
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = v
	w = base.B2i32(ad != 107)
i:
	ae = m.G1
	if w|ae == 0 {
		goto j
	}
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(j == y) != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	n = e
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = S
	u = T
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = K
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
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
	f = u
	w = 0
	goto i
j:
	k = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	c = Fn7300(m, k)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if af&3 == 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), k)
a:
	if c == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 131208
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	bx = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	m.G0 = f + 16
	m.StepsLeft = b
	return c
k:
	z = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	A = z
u:
	ap = m.G1
	if ap == 2 {
		goto v
	}
	B = z
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	l = A
y:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(B == C) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 1 {
		J = e
		K = 0
		goto b
	}
	goto l
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto u
D:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + D
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + D
	goto C
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	B = av
	goto w
x:
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6881
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16846061
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(d))) = 16879264
	l = d
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn7259(m, 18572104, 16955816, l)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	n = aP
	goto p
q:
	E = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	o = n
	p = 16944681
	h = f
	F = E
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	G = E
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	r = F
J:
	a9 = m.G1
	H = 0
	if base.B2i32(a9 == H)|base.B2i32(G == H) != 0 {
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
c:
	I = 1
	bm = m.G1
	if bm == I {
		J = n
		K = I
		goto b
	}
	goto r
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aW
	p = aX
	h = aY
	F = aZ
	goto F
N:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto c
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	G = a6
	goto H
I:
	a8 = m.G0
	q = a8 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	r = q
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn7123(m, o, p, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto N
	}
	goto L
M:
	m.G0 = r + 16
	goto c
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7001(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, r, i, s int32
	var t, E, u, ap, aq, ar, as, at, au, av, v, aw, ax, j, k, ay int32
	var F, G, az, aA, aB, aC, aD, H, aE, aF, l, g, aG, aH, aI, aJ int32
	var aK, aL, aM, I, aN, aO, J, aP, aQ, K, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, L, a1, a2, a3, N, a4, n, a5, o, w, p, O int32
	var P, Q, h, c, a6, a7, R, a8, x, y, z, a9, ba, bb, bc, bd int32
	var be, A, bf, bg, bh, q, B, C, bi, bj, bk, bl, bm, bn, bo, bp int32
	var S, T, bq, br, U, bs, bt, bu, bv, bw, bx, by, D, bz, bA, bB int32
	var V, W, bC, X, bD, Y, Z, aa, ab, ac, bE, bF, bG, bH, bI, bJ int32
	var e, bK, bL, bM int32
	var ad int64
	f = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = l0
	i = l1
	s = f
	t = f
	E = f
	u = f
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	v = f
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	j = r
	k = E
l:
	ay = m.G1
	F = 0
	if base.B2i32(ay == F)|base.B2i32(v == F) != 0 {
		goto m
	}
	n = t
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	x = j
	y = s
	z = u
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
	X = x
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
b:
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = aj
	i = ao
	s = ak
	t = am
	E = al
	u = an
	goto h
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ac
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	m.StepsLeft = b
	return
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto j
k:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ax
	k = r + 316
	goto l
m:
	G = 0
	az = m.G1
	if az == 2 {
		goto t
	}
	l = k
	g = j
u:
	aG = m.G1
	if aG == 2 {
		goto v
	}
	I = G
w:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto x
	}
	J = base.B2i32(g == 0)
y:
	if aN|J == 0 {
		goto z
	}
A:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(I == K) != 0 {
		goto B
	}
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		Y = j
		Z = s
		aa = t
		ab = u
		ac = 0
		goto c
	}
	n = N
	goto n
t:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = aE
	g = aF
	goto u
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	N = 0
	goto d
v:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	I = aM
	goto w
x:
	J = G
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(g) <= uint32(aP) {
		goto E
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn7188(m, 16841929, 16875730, 200, 16789280)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto G
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = aU + g<<3 - 8
	goto d
o:
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	w = 1
	p = o + w
	O = 0
	if p == O {
		h = O
		goto e
	}
	ad = base.I64_extend_i32_u(p) * base.I64_extend_i32_u(w)
	P = base.I32_wrap_i64(ad)
	if uint32(p|w) < 65536 {
		h = P
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(ad)>>32)) != 0 {
		goto H
	}
	Q = P
I:
	h = Q
e:
	m.StepsLeft = b - 1
	c = Fn7300(m, h)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if a6&3 == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), h)
a:
	if c == 0 {
		goto b
	}
	if o != 0 {
		goto J
	}
K:
	R = o + c
	a8 = 61
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a8)
	x = R
	y = c
	z = p
	goto p
H:
	Q = -1
	goto I
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, c, a7, o)
	goto K
q:
	ba = m.G1
	if ba == 2 {
		goto L
	}
	q = k
	B = y
	C = z
M:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto N
	}
	S = 0
O:
	if base.B2i32(bi == 0)|base.B2i32(S == 0) != 0 {
		goto P
	}
	U = q
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = 1
	bC = m.G1
	if bC == W {
		Y = x
		Z = y
		aa = n
		ab = z
		ac = W
		goto c
	}
	X = V
	goto r
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	q = bf
	B = bg
	C = bh
	goto M
S:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	V = 0
	goto f
N:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	S = bp
	goto O
P:
	T = 1
	m.StepsLeft = b - 1
	bq = Fn6815(m, q, B, C, T)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == T {
		goto S
	}
	U = bq
	goto Q
R:
	V = U
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	goto b
}
func Fn7132(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, y, z, A, B, e, C, D, E, F, f, o, p, q, G int32
	var H, I, J, K, L, N, r, O, s, t, j, c, k, P, l, g int32
	var n, Q, u, R, S, h, T, U, v, w, V, W, X, Y, Z, aa int32
	var ab, i, ac, ad, ae int32
	d = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	f = l0
	o = d
	p = d
	q = d
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	r = d
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	j = o
	c = p
	k = q
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	g = j
	n = k
h:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(r == u) != 0 {
		goto i
	}
	h = g
j:
	T = m.G1
	if T == 0 {
		goto k
	}
	v = h
l:
	w = v
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = C
	o = E
	p = D
	q = F
	goto b
o:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
	m.StepsLeft = b
	return 0
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	r = N
	goto d
e:
	m.StepsLeft = b - 1
	s = Fn7300(m, 40)
	a = m.M
	b = m.StepsLeft
	t = 0
	j = t
	c = s
	k = base.B2i32(s == t)
	goto f
g:
	if k != 0 {
		w = j
		goto m
	}
	m.StepsLeft = b - 1
	l = Fn7300(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if l != 0 {
		g = l
		n = c + 28
		goto h
	}
	m.StepsLeft = b - 1
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	R = Fn7157(m, f, g, 4096, 0, n)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	h = R
	goto j
k:
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		v = c
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn7301(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = h
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return w
}
func Fn7152(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, c, w, x, y, z, A, B, C, e int32
	var D, g, E, F, G, H, I, J, K, L, N, d, O, P, Q, R int32
	var S, T, U, V, h, W, X, i, Y, Z, aa, ab, ac, ad, j, ae int32
	var af, ag, ah, ai, k, l, aj, f, ak, n, al, am, an, ao, ap, o int32
	var aq, ar, as, at, au int32
	p = m.G1
	if p == 2 {
		goto c
	}
	c = l0
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	e = 0
f:
	D = m.G1
	g = 0
	if base.B2i32(D == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	F = m.G1
	if base.B2i32(F == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
	f = c
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto d
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = n
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + o
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + o
	m.StepsLeft = b
	return 0
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = C
	goto f
g:
	m.StepsLeft = b - 1
	Fn7182(m)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		n = 0
		goto a
	}
	goto h
i:
	G = m.G1
	if G == 2 {
		goto l
	}
	d = c
m:
	O = m.G1
	P = m.G1
	if P == 2 {
		goto n
	}
	h = 0
o:
	if base.B2i32(O == 0)|base.B2i32(h == 0) != 0 {
		goto p
	}
	i = d
q:
	Y = m.G1
	if Y == 0 {
		k = i & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = 1
	aj = m.G1
	if aj == l {
		n = l
		goto a
	}
	f = k
	goto j
l:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto m
r:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + j
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + j
	k = 0
	goto b
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto o
p:
	m.StepsLeft = b - 1
	W = m.Wasi_snapshot_preview1.Fd_close(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto r
	}
	i = W
	goto q
k:
	if f != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = f
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, I, J, K, L, N, c, O, P, Q, R, S, T, U, V, l int32
	var t, n, h, o, u, p, v, W, X, Y, Z, aa, ab, ac, w, ad int32
	var ae, q, x, i, j, r, y, z, af, A, e, f, ag, B, ah, ai int32
	var k, aj, C, D, E, s, F, ak, G, H, al, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	g = 0
	I = m.G1
	if I == 2 {
		goto a
	}
	l = l0
	t = l1
	n = l2
	h = l3
	o = l4
	u = g
	p = g
	v = g
b:
	W = m.G1
	if W == 2 {
		goto c
	}
	w = g
d:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto e
	}
	q = base.B2i32(n == 0)
f:
	if q != 0 {
		goto g
	}
	x = 1
h:
	if x != 0 {
		goto i
	}
	F = p
j:
	ak = m.G1
	if ak != 0 {
		goto k
	}
	G = 0
l:
	H = G
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 32
	N = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = O
	t = P
	n = Q
	h = R
	o = S
	u = V
	p = T
	v = U
	goto b
o:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 32
	m.StepsLeft = b
	return 0
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = ac
	goto d
e:
	q = v
	goto f
g:
	x = ad
	goto h
i:
	i = t
	j = n
	r = u
	y = p
	z = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = m.G1
	if af == 0 {
		goto q
	}
	e = y
	f = z
r:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(w == B) != 0 {
		goto s
	}
	k = r
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
v:
	F = e
	goto j
q:
	A = int32(uint32(j) >> 1)
	e = A*h + i
	f = A
	goto r
s:
	m.StepsLeft = b - 1
	ah = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto o
	}
	k = ah
	goto t
u:
	if k < 0 {
		goto w
	}
	if k == 0 {
		H = e
		goto m
	}
	C = f ^ -1
	D = h + e
	E = C
	s = C + j
x:
	if s != 0 {
		i = D
		j = s
		r = k
		y = e
		z = E
		goto p
	}
	goto v
w:
	D = i
	E = f
	s = f
	goto x
k:
	G = F
	goto l
n:
	m.StepsLeft = b
	return H
}
func Fn7287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var w, x, V, j, W, k, X, y, l, Y, o, e, z, A, B, C int32
	var p, D, E, F, q, G, H, Z, f, I, g, J, h, K, L, i int32
	var N, d, r, O, s, P, Q, R, t, u, S, v, T, n, U, c int32
	w = l1 & 255
	if w != 0 {
		goto f
	}
	if l0&3 == 0 {
		e = l0
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if V == 0 {
		goto g
	}
	j = l0 + 1
	if j&3 == 0 {
		e = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		e = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto d
	}
	y = 3
	l = l0 + y
	if l&y == 0 {
		e = l
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		f = l
		goto d
	}
	o = l0 + 4
	if o&3 != 0 {
		f = o
		goto d
	}
	e = o
c:
	z = e - 5
	A = e - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto h
	}
	F = C
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Z != 0 {
		F = H
		q = q + G
		goto i
	}
	f = H
d:
	I = f - l0
j:
	m.StepsLeft = a
	return I + l0
a:
	m.StepsLeft = a
	return c
b:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	O = -2139062144
	if (16843008-r|r)&O != O {
		v = d
		goto e
	}
	s = d
	P = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P ^ w*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		v = s
		goto e
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	S = -2139062144
	if (16843008-u|u)&S == S {
		s = t
		P = u
		goto k
	}
	v = t
e:
	T = v - 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = T + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		c = n
		goto a
	}
	if U != l1&255 {
		T = n
		goto l
	}
	c = n
	goto a
m:
	g = l0 + 1
	if g&3 == 0 {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if J == 0 {
		c = g
		goto a
	}
	if J == l1&255 {
		c = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 0 {
		c = h
		goto a
	}
	if K == l1&255 {
		c = h
		goto a
	}
	L = 3
	i = l0 + L
	if i&L == 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if N == 0 {
		c = i
		goto a
	}
	if N == l1&255 {
		c = i
		goto a
	}
	d = l0 + 4
	goto b
f:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x == 0 {
		goto q
	}
	if x != l1&255 {
		goto m
	}
	m.StepsLeft = a
	return l0
q:
	m.StepsLeft = a
	return l0
g:
	I = 0
	goto j
n:
	d = g
	goto b
o:
	d = h
	goto b
p:
	d = i
	goto b
}
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, c int32
	var d, e, B, C, D, n, E, F, o, f, G, p, g, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		c = l1
		d = l0
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	c = l1 + A
	d = l0 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		p = c
		g = e
		h = d
		goto c
	}
	C = c
	D = e
	n = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		C = o
		D = f
		n = F
		goto h
	}
	p = o
	g = f
	h = F
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if g&255 == 0 {
		goto a
	}
	q = p + 1
	H = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = l1
	g = L
	h = l0
	goto c
e:
	c = i
	d = t
	goto b
f:
	c = j
	d = w
	goto b
g:
	c = l
	d = y
	goto b
}
