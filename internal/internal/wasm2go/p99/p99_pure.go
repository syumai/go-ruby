package p99

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p89"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, c int32
	var z, A, B, C, D, E, F, G, H int64
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) <= uint32(b) {
		c = 0
		goto a
	}
	e = 1
	f = b + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	z = base.I64_extend_i32_u(g & 127)
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	if 0 <= g {
		c = e
		goto a
	}
	if uint32(d) <= uint32(f) {
		goto b
	}
	h = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	A = base.I64_extend_i32_u(i&127)<<7 | z
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	if 0 <= i {
		c = e
		goto a
	}
	if uint32(d) <= uint32(h) {
		goto c
	}
	j = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	B = base.I64_extend_i32_u(k&127)<<14 | A
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	if 0 <= k {
		c = e
		goto a
	}
	if uint32(d) <= uint32(j) {
		goto d
	}
	l = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	C = base.I64_extend_i32_u(n&127)<<21 | B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	if 0 <= n {
		c = e
		goto a
	}
	if uint32(d) <= uint32(l) {
		goto e
	}
	o = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	D = base.I64_extend_i32_u(p&127)<<28 | C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if 0 <= p {
		c = e
		goto a
	}
	if uint32(d) <= uint32(o) {
		goto f
	}
	q = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	E = base.I64_extend_i32_u(r&127)<<35 | D
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	if 0 <= r {
		c = e
		goto a
	}
	if uint32(d) <= uint32(q) {
		goto g
	}
	s = b + 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	F = base.I64_extend_i32_u(t&127)<<42 | E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	if 0 <= t {
		c = e
		goto a
	}
	if uint32(d) <= uint32(s) {
		goto h
	}
	u = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	G = base.I64_extend_i32_u(v&127)<<49 | F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	if 0 <= v {
		c = e
		goto a
	}
	if uint32(d) <= uint32(u) {
		goto i
	}
	w = b + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	H = base.I64_extend_i32_u(x&127)<<56 | G
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	if 0 <= x {
		c = e
		goto a
	}
	if uint32(d) <= uint32(w) {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 10
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(y)<<63 | H
	c = base.B2i32(0 <= y)
a:
	return c
b:
	return 0
c:
	return 0
d:
	return 0
e:
	return 0
f:
	return 0
g:
	return 0
h:
	return 0
i:
	return 0
}
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, aJ, c, i, j, Y int32
	var s, aK, aL, aM, aN, aO, aP, aQ, k, aR, aS, l, aT, Z, aU, aa int32
	var t, aV, aW, aX, aY, aZ, n, a0, a1, a2, a3, a4, G, H, u, ab int32
	var ac, a5, a6, a7, a8, a9, ba, bb, ad, bc, bd, I, ae, be, bf, bg int32
	var J, K, bh, af, bi, bj, ag, bk, bl, bm, bn, bo, bp, bq, o, br int32
	var bs, bt, ah, bu, d, bv, ai, bw, bx, g, aj, ak, L, v, e, by int32
	var bz, al, bA, f, bB, p, N, bC, am, an, ao, O, bD, P, ap, bE int32
	var w, q, x, bF, bG, bH, Q, bI, aq, R, S, y, T, bJ, ar, U int32
	var as, at, bK, au, bL, bM, bN, bO, bP, av, bQ, bR, V, aw, bS, bT int32
	var bU, bV, bW, bX, bY, ax, bZ, b0, z, b1, W, X, b2, ay, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, az, cb, cc, cd, ce, cf, A, B, C, D int32
	var E, cg, ch, ci, cj, ck, cl, r, cm, cn, co int32
	var cp, cq int64
	F = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	i = l1
	j = l2
	Y = F
	s = F
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	k = F
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	l = Y
i:
	aT = m.G1
	if l != 0 {
		goto j
	}
	Z = 1
k:
	if Z != 0 {
		goto l
	}
	am = i
	an = j
	ao = l
	O = s
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	w = am
	q = an
	x = ao
o:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	Q = x
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	aq = Q
s:
	R = w
	S = q
	y = aq
	T = O
b:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	ar = R
	U = S
	as = y
	at = T
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 3) != 0 {
		goto v
	}
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aF
	i = aJ
	j = aG
	Y = aH
	s = aI
	goto e
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = E
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	m.StepsLeft = b
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	k = aQ
	goto g
h:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(aS != 1)
	goto i
j:
	Z = aT
	goto k
l:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(k == aa) != 0 {
		goto y
	}
	d = s
z:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	L = i
	v = j
	e = l
B:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	f = L
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	am = f
	an = v
	ao = e
	O = d
	goto m
y:
	t = 0
	aV = m.G1
	if aV == 2 {
		goto F
	}
	G = t
	H = 16
	u = 17159088
	ab = t
	ac = t
G:
	a5 = m.G1
	if a5 == 2 {
		goto H
	}
	ad = t
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	J = ab
	K = ac
K:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(ad == af) != 0 {
		goto L
	}
	ag = u
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		A = i
		B = j
		C = l
		D = s
		E = 0
		goto a
	}
	d = ah
	goto z
F:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = a0
	H = a1
	u = a2
	ab = a4
	ac = a3
	goto G
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = J
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	ah = 0
	goto c
H:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto I
J:
	bd = m.G0
	I = bd - 16
	m.G0 = I
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ae
	be = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+328)))
	J = bg
	K = I
	goto K
L:
	m.StepsLeft = b - 1
	bi = Fn2750(m, J, G, H, u)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto O
	}
	ag = bi
	goto M
N:
	m.G0 = K + 16
	ah = ag
	goto c
A:
	ai = d + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bw&1 == 0 {
		goto P
	}
	g = ai
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	cp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cq
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = aj << 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ak
	L = aj
	v = ak
	e = g
	goto B
P:
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = bx
	goto Q
C:
	m.StepsLeft = b - 1
	bz = Fn2812(m, v, 16)
	a = m.M
	b = m.StepsLeft
	al = 1
	bA = m.G1
	if bA == al {
		A = L
		B = v
		C = e
		D = d
		E = al
		goto a
	}
	f = bz
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 268435456 <= uint32(p) {
		ar = f
		U = p
		as = e
		at = d
		goto u
	}
	if p == 0 {
		R = f
		S = p
		y = e
		T = d
		goto b
	}
	N = p << 4
	if N == 0 {
		R = f
		S = N
		y = e
		T = d
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, f, bC, N)
	m.StepsLeft = b
	return e
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		goto R
	}
	ap = 32
S:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = bE
	q = ap
	x = P
	goto o
R:
	ap = P << 1
	goto S
p:
	m.StepsLeft = b - 1
	bG = Fn2886(m, w, q, 16, x)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		A = w
		B = q
		C = x
		D = O
		E = 2
		goto a
	}
	Q = bG
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	aq = c
	goto s
t:
	m.StepsLeft = b
	return y
v:
	au = 0
	bL = m.G1
	if bL == 2 {
		goto T
	}
	V = 16
	aw = au
U:
	bS = m.G1
	if bS == 2 {
		goto V
	}
	ax = au
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	W = V
	X = aw
Y:
	b2 = m.G1
	ay = 0
	if base.B2i32(b2 == ay)|base.B2i32(ax == ay) != 0 {
		goto Z
	}
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
ac:
	ce = m.G1
	if ce == 1 {
		A = ar
		B = U
		C = as
		D = at
		E = 3
		goto a
	}
	goto w
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	bR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	V = bQ
	aw = bR
	goto U
ad:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(az))) = W
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = X
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	goto ac
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ax = bY
	goto W
X:
	b0 = m.G0
	z = b0 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	W = b1
	X = z
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2269(m, W, 16928276, X)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bd, be, bf, bg, bh, r, bi, bj, bk, bl, bm, bn, d, A, h int32
	var e, at, S, bo, bp, bq, br, bs, bt, bu, f, bv, bw, B, bx, au int32
	var av, by, bz, bA, bB, bC, T, bD, bE, bF, U, V, aw, bG, bH, bI int32
	var bJ, bK, bL, bM, W, bN, bO, v, bP, C, D, bQ, ax, bR, bS, ay int32
	var bT, E, bU, X, bV, bW, az, bX, aA, aB, bY, bZ, b0, b1, b2, b3 int32
	var Y, b4, b5, b6, aC, b7, c, b8, b9, w, g, ca, cb, aD, cc, cd int32
	var ce, cf, cg, aE, ch, ci, F, aF, cj, ck, cl, cm, cn, co, cp, aG int32
	var cq, cr, G, cs, aH, Z, ct, cu, s, cv, aI, cw, aJ, cx, cy, cz int32
	var cA, cB, cC, aK, cD, cE, cF, aL, aM, cG, aN, aO, H, cH, cI, cJ int32
	var cK, cL, cM, aa, cN, cO, cP, I, ab, J, cQ, cR, cS, cT, cU, cV int32
	var cW, ac, cX, aP, cY, cZ, c0, aQ, c1, c2, aR, c3, c4, c5, c6, c7 int32
	var c8, ad, c9, da, db, aS, dc, aT, dd, de, x, t, df, dg, ae, dh int32
	var di, dj, dk, dl, af, dm, dn, do, y, aU, aV, dp, dq, dr, ds, dt int32
	var du, dv, aW, dw, aX, dx, K, L, dy, aY, ag, dz, dA, i, dB, ah int32
	var aZ, dC, a0, a1, dD, dE, dF, dG, dH, dI, ai, dJ, dK, dL, a2, dM int32
	var a3, a4, z, dN, dO, dP, dQ, dR, dS, aj, dT, dU, dV, N, ak, O int32
	var dW, dX, dY, dZ, d0, d1, d2, al, d3, a5, d4, d5, d6, a6, d7, d8 int32
	var a7, d9, ea, eb, ec, ed, ee, am, ef, eg, eh, a8, ei, a9, ej, ek int32
	var P, el, em, en, an, eo, ep, eq, er, es, et, ao, eu, ev, ew, Q int32
	var ap, aq, ex, ey, ez, eA, eB, eC, eD, ar, eE, ba, eF, eG, eH, bb int32
	var eI, eJ, bc, eK, eL, eM, eN, eO, eP, as, eQ, eR, eS, eT, eU, j int32
	var k, l, n, o, p, q, eV, eW, eX, eY, eZ, e0, u, e1, e2, e3 int32
	_, _, _ = c0, d6, eH
	R = 0
	bd = m.G1
	if bd == 2 {
		goto l
	}
	d = l0
	A = l1
	h = l2
	e = l3
	at = R
	S = R
m:
	bo = m.G1
	if bo == 2 {
		goto n
	}
	f = R
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	B = at
q:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(f == au) != 0 {
		goto r
	}
	c = A
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
	w = B
	g = S
u:
	ca = m.G1
	if ca|g != 0 {
		goto v
	}
	aO = 1
	H = h<<(uint(aO)%32) | aO
w:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aT = H
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	x = aT
	t = w
A:
	df = m.G1
	if df|t != 0 {
		goto B
	}
	a4 = 1
	z = e<<(uint(a4)%32) | a4
C:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	a9 = x
E:
	ej = m.G1
	if ej == 0 {
		goto F
	}
	P = a9
G:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	an = d
I:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 6) != 0 {
		goto J
	}
K:
	eU = m.G1
	if eU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bi
	A = bn
	h = bj
	e = bk
	at = bl
	S = bm
	goto m
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = q
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 24
	m.StepsLeft = b
	return 0
n:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	f = bu
	goto o
p:
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	B = bw
	goto q
r:
	av = 0
	by = m.G1
	if by == 2 {
		goto M
	}
	U = B
	V = A
	aw = av
N:
	bG = m.G1
	if bG == 2 {
		goto O
	}
	W = av
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	C = V
	D = aw
R:
	bQ = m.G1
	ax = 0
	if base.B2i32(bQ == ax)|base.B2i32(W == ax) != 0 {
		goto S
	}
	ay = C
T:
	bT = m.G1
	if bT != 0 {
		goto U
	}
	E = D + 8
V:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(W == 1) != 0 {
		goto W
	}
	az = E
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b7 = m.G1
	if b7 == 1 {
		j = d
		k = A
		l = h
		n = e
		o = B
		p = S
		q = 0
		goto a
	}
	c = aC
	goto s
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	bE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = bD
	V = bF
	aw = bE
	goto N
c:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aB
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = D
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	aC = 0
	goto b
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	W = bM
	goto P
Q:
	bO = m.G0
	v = bO - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bP
	C = v + 8
	D = v
	goto R
S:
	m.StepsLeft = b - 1
	bR = Fn5880(m, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = C
		aB = 0
		goto c
	}
	ay = bR
	goto T
U:
	E = ay
	goto V
W:
	X = 1
	m.StepsLeft = b - 1
	bV = Fn4361(m, X, E, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == X {
		aA = E
		aB = X
		goto c
	}
	az = bV
	goto X
Y:
	m.G0 = D + 16
	aC = az
	goto b
t:
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	w = b9
	g = base.B2i32(1073741823 < uint32(h))
	goto u
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	aN = h
aa:
	H = aN
	goto w
Z:
	aD = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	F = h
	aF = aD
ac:
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	aG = aD
ae:
	cq = m.G1
	if cq == 0 {
		goto af
	}
	G = aF
ag:
	cs = m.G1
	aH = 0
	if base.B2i32(cs == aH)|base.B2i32(aG == aH) != 0 {
		goto ah
	}
	s = G
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = 1
	cG = m.G1
	if cG == aM {
		j = d
		k = c
		l = h
		n = e
		o = w
		p = g
		q = aM
		goto a
	}
	aN = aL
	goto aa
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	ci = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	F = ch
	aF = ci
	goto ac
ak:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = G
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aL = 0
	goto d
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = cp
	goto ae
af:
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	G = cr
	goto ag
ah:
	Z = 1
	m.StepsLeft = b - 1
	ct = Fn1529(m, G, Z, Z)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == Z {
		goto ak
	}
	s = ct
	goto ai
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if aI&16384 != 0 {
		goto al
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = F
	aJ = 1
am:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aJ
	aL = s
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(s))) = aI&-16744449 | 32768
	aJ = F
	goto am
x:
	cI = m.G1
	if cI == 2 {
		goto an
	}
	I = c
	ab = w
	J = H
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	ac = 0
aq:
	cX = m.G1
	aP = 0
	if base.B2i32(cX == aP)|base.B2i32(ac == aP) != 0 {
		goto ar
	}
as:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ac == 1) != 0 {
		goto at
	}
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dc = m.G1
	if dc == 1 {
		j = d
		k = c
		l = H
		n = e
		o = w
		p = g
		q = 2
		goto a
	}
	aT = aS
	goto y
an:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	I = cN
	ab = cO
	J = cP
	goto ao
f:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = I
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = J
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	aS = 0
	goto e
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ac = cW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn6772(m, I)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aR = 0
		goto f
	}
	goto as
at:
	m.StepsLeft = b - 1
	c0 = Fn6775(m, I, ab, J)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c1 = m.G1
	if c1 == aQ {
		aR = aQ
		goto f
	}
	goto au
av:
	aS = J
	goto e
z:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	x = de
	t = base.B2i32(e+1073741824 < 0)
	goto A
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 3) != 0 {
		goto aw
	}
	a3 = e
ax:
	z = a3
	goto C
aw:
	ae = 0
	dh = m.G1
	if dh == 2 {
		goto ay
	}
	y = e
	aU = ae
	aV = ae
az:
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	aW = ae
aB:
	dw = m.G1
	if dw == 0 {
		goto aC
	}
	K = aU
	L = aV
aD:
	dy = m.G1
	aY = 0
	if base.B2i32(dy == aY)|base.B2i32(aW == aY) != 0 {
		goto aE
	}
	i = K
aF:
	dB = m.G1
	if dB == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		j = d
		k = c
		l = x
		n = e
		o = t
		p = g
		q = 3
		goto a
	}
	a3 = a2
	goto ax
ay:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	dn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	do = *(*int32)(unsafe.Add(a, uint32(af)+8))
	y = dm
	aU = dn
	aV = do
	goto az
aH:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	a2 = 0
	goto g
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aW = dv
	goto aB
aC:
	aX = y >> 31
	dx = *(*int32)(unsafe.Add(a, _consts[4]))
	K = dx
	L = aX ^ y - aX
	goto aD
aE:
	ag = 1
	m.StepsLeft = b - 1
	dz = Fn1529(m, K, ag, ag)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == ag {
		goto aH
	}
	i = dz
	goto aF
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah&16384 != 0 {
		goto aI
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = L
	a0 = ah
	a1 = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = a1
	if y < 0 {
		goto aK
	}
aL:
	a2 = i
	goto g
aI:
	aZ = ah&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	a0 = aZ
	a1 = L
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 & -8193
	goto aL
D:
	dO = m.G1
	if dO == 2 {
		goto aM
	}
	N = c
	ak = x
	O = z
aN:
	dW = m.G1
	if dW == 2 {
		goto aO
	}
	al = 0
aP:
	d3 = m.G1
	a5 = 0
	if base.B2i32(d3 == a5)|base.B2i32(al == a5) != 0 {
		goto aQ
	}
aR:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(al == 1) != 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		j = d
		k = c
		l = x
		n = z
		o = t
		p = g
		q = 4
		goto a
	}
	a9 = a8
	goto E
aM:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	dU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	N = dT
	ak = dU
	O = dV
	goto aN
i:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = a7
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = O
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	a8 = 0
	goto h
aO:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	al = d2
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn6772(m, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a7 = 0
		goto i
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	d6 = Fn6775(m, N, ak, O)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	d7 = m.G1
	if d7 == a6 {
		a7 = a6
		goto i
	}
	goto aT
aU:
	a8 = O
	goto h
F:
	ek = *(*int32)(unsafe.Add(a, _consts[6]))
	P = ek
	goto G
H:
	m.StepsLeft = b - 1
	em = Fn114(m, d, 10)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = d
		k = c
		l = P
		n = z
		o = t
		p = g
		q = 5
		goto a
	}
	an = em
	goto I
J:
	ep = m.G1
	if ep == 2 {
		goto aV
	}
	Q = c
	ap = P
	aq = an
aW:
	ex = m.G1
	if ex == 2 {
		goto aX
	}
	ar = 0
aY:
	eE = m.G1
	ba = 0
	if base.B2i32(eE == ba)|base.B2i32(ar == ba) != 0 {
		goto aZ
	}
a0:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ar == 1) != 0 {
		goto a1
	}
a2:
	eJ = m.G1
	if eJ == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eT = m.G1
	if eT == 1 {
		j = an
		k = c
		l = P
		n = z
		o = t
		p = g
		q = 6
		goto a
	}
	goto K
aV:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(ao)))
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = eu
	ap = ev
	aq = ew
	goto aW
k:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bc
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	goto j
aX:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ar = eD
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6772(m, Q)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bc = 0
		goto k
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	eH = Fn6775(m, Q, ap, aq)
	a = m.M
	b = m.StepsLeft
	bb = 1
	eI = m.G1
	if eI == bb {
		bc = bb
		goto k
	}
	goto a2
L:
	m.StepsLeft = b
	return c
}
func Fn113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bc, bd, be, bf, bg, h, bh, bi, bj, bk, bl, w, c, as, at int32
	var l, bm, bn, bo, bp, bq, br, bs, i, bt, bu, au, x, e, bv, bw int32
	var bx, av, Q, aw, by, n, y, bz, ax, bA, bB, bC, bD, bE, R, bF int32
	var bG, S, T, bH, bI, bJ, bK, bL, bM, bN, bO, ay, U, az, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, V, bX, bY, bZ, b0, b1, z, b2, b3, b4 int32
	var b5, b6, A, b7, b8, b9, aA, aB, aC, ca, cb, cc, cd, ce, cf, cg int32
	var W, ch, ci, X, aD, cj, B, C, Y, ck, aE, cl, cm, f, cn, Z int32
	var co, cp, cq, aF, cr, cs, aG, aH, aI, ct, cu, cv, cw, cx, cy, D int32
	var cz, cA, cB, aJ, aK, cC, aa, cD, o, d, ab, cE, aL, cF, cG, cH int32
	var cI, cJ, aM, cK, cL, E, aN, cM, cN, cO, cP, cQ, cR, cS, aO, cT int32
	var cU, ac, cV, aP, ad, cW, cX, aQ, cY, cZ, c0, c1, c2, c3, c4, aR int32
	var c5, c6, c7, aS, c8, j, c9, aT, da, db, F, dc, G, dd, de, df int32
	var dg, dh, di, ae, dj, dk, af, ag, dl, dm, dn, do, dp, dq, dr, ds int32
	var aU, ah, aV, dt, du, dv, dw, dx, dy, dz, dA, ai, dB, dC, dD, dE int32
	var dF, H, dG, dH, dI, dJ, dK, I, dL, dM, dN, aW, aX, aY, dO, dP int32
	var dQ, dR, dS, dT, dU, aj, dV, dW, ak, aZ, dX, J, K, al, dY, a0 int32
	var dZ, d0, g, d1, am, d2, d3, d4, a1, d5, d6, a2, a3, a4, d7, d8 int32
	var d9, ea, eb, ec, L, ed, ee, ef, a5, eg, a6, eh, a7, ei, p, q int32
	var r, s, t, ej, ek, el, em, en, eo, k, ep, eq, er int32
	var es, N, et, an, eu, a8, a9, O, ev, ao, P, ew, ap, ex, ba, bb float64
	var aq, ey, ar, u float64
	v = 0
	bc = m.G1
	if bc == 2 {
		goto l
	}
	w = l0
	c = l1
	as = v
	at = v
	l = v
	N = float64(0)
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	i = v
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	x = as
	e = at
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	n = w
	y = x
s:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(i == ax) != 0 {
		goto t
	}
	O = N
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aa = c
w:
	cD = m.G1
	if cD == 0 {
		a7 = aa
		goto x
	}
	o = n
	d = aa
	ab = y
	P = O
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	j = l
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	G = ab
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	aq = P
E:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	a6 = d
G:
	eh = m.G1
	if eh == 0 {
		goto H
	}
I:
	a7 = a6
x:
	ei = m.G1
	if ei == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 28
	bg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	es = *(*float64)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = bh
	c = bl
	as = bi
	at = bj
	l = bk
	N = es
	goto m
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = t
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 28
	m.StepsLeft = b
	return 0
n:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto o
p:
	bu = m.G0
	au = bu - 144
	m.G0 = au
	x = base.B2i32(127 < c)
	e = au
	goto q
r:
	if x != 0 {
		o = w
		d = c
		ab = x
		P = N
		goto y
	}
	bw = base.B2i32(c == 0)
	if c == 0 {
		Q = bw
		goto d
	}
	bx = base.B2i32(c == 0)
	if c == 0 {
		Q = bx
		goto d
	}
	av = e + 16
	base.MemoryCopy(m, av, w, c)
	Q = av
d:
	aw = e + 16
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aw))) = uint8(by)
	n = aw
	y = Q
	goto s
t:
	bA = m.G1
	if bA == 2 {
		goto K
	}
	S = n
	T = 1
	an = float64(0)
L:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto M
	}
	ay = 0
N:
	if base.B2i32(bH == 0)|base.B2i32(ay == 0) != 0 {
		goto O
	}
	a8 = an
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b0 = m.G1
	if b0 == 1 {
		p = n
		q = c
		r = y
		s = l
		u = N
		t = 0
		goto a
	}
	O = a9
	goto u
K:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	et = *(*float64)(unsafe.Add(a, uint32(R)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = bF
	T = bG
	an = et
	goto L
R:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*float64)(unsafe.Add(a, uint32(V)+8)) = an
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	a9 = float64(0)
	goto e
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ay = bO
	goto N
O:
	U = 0
	az = 1
	m.StepsLeft = b - 1
	eu = Fn4381(m, S, U, T, az, U)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == az {
		goto R
	}
	a8 = eu
	goto P
Q:
	a9 = a8
	goto e
v:
	z = 0
	b2 = m.G1
	if b2 == 2 {
		goto S
	}
	ao = O
	aA = z
	aB = z
	aC = z
T:
	ca = m.G1
	if ca == 2 {
		goto U
	}
	W = z
V:
	ch = m.G1
	if ch == 0 {
		goto W
	}
	B = aA
	C = aB
	Y = aC
X:
	ck = m.G1
	aE = 0
	if base.B2i32(ck == aE)|base.B2i32(W == aE) != 0 {
		goto Y
	}
	f = B
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	Z = C
ab:
	co = m.G1
	if co == 0 {
		goto ac
	}
ad:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(W == 1) != 0 {
		goto ae
	}
b:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = 1
	cC = m.G1
	if cC == aK {
		p = n
		q = c
		r = y
		s = l
		u = O
		t = aK
		goto a
	}
	aa = aJ
	goto w
S:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b6)))
	ev = *(*float64)(unsafe.Add(a, uint32(A)))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ao = ev
	aA = b9
	aB = b7
	aC = b8
	goto T
g:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aI
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*float64)(unsafe.Add(a, uint32(D))) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Y
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	aJ = 0
	goto f
U:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	W = cg
	goto V
W:
	ci = m.G0
	X = ci - 16
	m.G0 = X
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	B = aD
	C = cj
	Y = X
	goto X
Y:
	m.StepsLeft = b - 1
	cl = Fn2738(m, B, C, 4, 20)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aG = B
		aH = C
		aI = 0
		goto g
	}
	f = cl
	goto Z
aa:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = ao
	Z = base.B2i32(f == 0)
	goto ab
ac:
	if Z != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cp&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6705(m, f)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cr = m.G1
	if cr == aF {
		aG = f
		aH = Z
		aI = aF
		goto g
	}
	goto b
af:
	m.G0 = Y + 16
	aJ = f
	goto f
z:
	aL = 0
	cF = m.G1
	if cF == 2 {
		goto ag
	}
	E = d
	aN = aL
ah:
	cM = m.G1
	if cM == 2 {
		goto ai
	}
	aO = aL
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	ac = aN
al:
	cV = m.G1
	aP = 0
	if base.B2i32(cV == aP)|base.B2i32(aO == aP) != 0 {
		goto am
	}
	aQ = E
an:
	cY = m.G1
	if cY == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c8 = m.G1
	if c8 == 1 {
		p = o
		q = d
		r = ab
		s = l
		u = P
		t = 2
		goto a
	}
	j = aS
	goto A
ag:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	E = cK
	aN = cL
	goto ah
ap:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ad
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = E
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ac
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aS = 0
	goto h
ai:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aO = cS
	goto aj
ak:
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = cU
	goto al
am:
	ad = 0
	m.StepsLeft = b - 1
	cW = Fn5801(m, ad, ad, E, ac)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto ap
	}
	aQ = cW
	goto an
ao:
	aS = aQ
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	aT = j + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if da&32 != 0 {
		goto aq
	}
	F = aT
ar:
	if d != 0 {
		goto as
	}
at:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(dc)
	G = F
	goto C
aq:
	db = *(*int32)(unsafe.Add(a, uint32(aT)))
	F = db
	goto ar
as:
	base.MemoryCopy(m, F, o, d)
	goto at
D:
	de = m.G1
	if de == 2 {
		goto au
	}
	af = G
	ag = 1
	ap = float64(0)
av:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aw
	}
	aU = 0
ax:
	if base.B2i32(dl == 0)|base.B2i32(aU == 0) != 0 {
		goto ay
	}
	ba = ap
az:
	du = m.G1
	if du == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dE = m.G1
	if dE == 1 {
		p = o
		q = d
		r = G
		s = j
		u = P
		t = 3
		goto a
	}
	aq = bb
	goto E
au:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	ew = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = dj
	ag = dk
	ap = ew
	goto av
aB:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ah
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*float64)(unsafe.Add(a, uint32(ai)+8)) = ap
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bb = float64(0)
	goto i
aw:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aU = ds
	goto ax
ay:
	ah = 0
	aV = 1
	m.StepsLeft = b - 1
	ex = Fn4381(m, af, ah, ag, aV, ah)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == aV {
		goto aB
	}
	ba = ex
	goto az
aA:
	bb = ba
	goto i
F:
	H = 0
	dG = m.G1
	if dG == 2 {
		goto aC
	}
	ar = aq
	aW = H
	aX = H
	aY = H
aD:
	dO = m.G1
	if dO == 2 {
		goto aE
	}
	aj = H
aF:
	dV = m.G1
	if dV == 0 {
		goto aG
	}
	J = aW
	K = aX
	al = aY
aH:
	dY = m.G1
	a0 = 0
	if base.B2i32(dY == a0)|base.B2i32(aj == a0) != 0 {
		goto aI
	}
	g = J
aJ:
	d1 = m.G1
	if d1 == 0 {
		goto aK
	}
	am = K
aL:
	d2 = m.G1
	if d2 == 0 {
		goto aM
	}
aN:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aj == 1) != 0 {
		goto aO
	}
c:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eg = m.G1
	if eg == 1 {
		p = o
		q = d
		r = G
		s = j
		u = aq
		t = 4
		goto a
	}
	a6 = a5
	goto G
aC:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dK)))
	ey = *(*float64)(unsafe.Add(a, uint32(I)))
	dL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ar = ey
	aW = dN
	aX = dL
	aY = dM
	goto aD
k:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = a4
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*float64)(unsafe.Add(a, uint32(L))) = ar
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = al
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	a5 = 0
	goto j
aE:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aj = dU
	goto aF
aG:
	dW = m.G0
	ak = dW - 16
	m.G0 = ak
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aZ
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	J = aZ
	K = dX
	al = ak
	goto aH
aI:
	m.StepsLeft = b - 1
	dZ = Fn2738(m, J, K, 4, 20)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a2 = J
		a3 = K
		a4 = 0
		goto k
	}
	g = dZ
	goto aJ
aK:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = ar
	am = base.B2i32(g == 0)
	goto aL
aM:
	if am != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if d3&8 != 0 {
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn6705(m, g)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	d5 = m.G1
	if d5 == a1 {
		a2 = g
		a3 = am
		a4 = a1
		goto k
	}
	goto c
aP:
	m.G0 = al + 16
	a5 = g
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 16
	goto I
J:
	m.G0 = e + 144
	m.StepsLeft = b
	return a7
}
func Fn122(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ah, ai, aj, ak, al, p, am, an, ao, ap, c, I, e, f, aq int32
	var ar, as, at, au, av, aw, d, ax, ay, q, az, J, aA, aB, aC, r int32
	var aD, K, aE, aF, aG, s, aH, L, aI, N, O, P, l, t, Q, aJ int32
	var aK, aL, u, aM, aN, aO, R, v, S, T, U, V, W, E, w, x int32
	var aP, aQ, y, aR, X, Y, n, z, Z, aS, aT, A, aU, aV, aW, aa int32
	var B, ab, ac, ad, ae, af, ag, F, G, aX, aY, C, aZ, a0, a1, a2 int32
	var H, a3, a4, g, h, i, j, k, a5, a6, a7, a8, a9, ba, D, bb int32
	var bc, bd int32
	o = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	I = o
	e = o
	f = o
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = o
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	q = I
i:
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(d == J) != 0 {
		goto j
	}
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	r = q
m:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	s = r
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	O = s
	P = e
s:
	l = O
	t = P
	Q = f
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	u = Q
v:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	U = l
	V = t
	W = u
z:
	E = U
	w = V
	x = W
b:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	y = E
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	X = y
	Y = w
D:
	n = X
	z = Y
	Z = x
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto F
	}
	A = Z
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	ad = n
	ae = z
	af = A
K:
	ag = ad
	F = ae
	G = af
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	C = ag
N:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	H = c
R:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
c:
	m.StepsLeft = b
	return
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = am
	I = an
	e = ap
	f = ao
	goto e
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = k
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	d = aw
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ay
	goto i
j:
	m.StepsLeft = b - 1
	Fn2786(m, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		g = c
		h = q
		i = e
		j = f
		k = 0
		goto a
	}
	goto k
l:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aC
	goto m
n:
	m.StepsLeft = b - 1
	Fn2786(m, r)
	a = m.M
	b = m.StepsLeft
	K = 1
	aE = m.G1
	if aE == K {
		g = c
		h = r
		i = e
		j = f
		k = K
		goto a
	}
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+340))
	s = base.B2i32(aG == 0)
	goto q
r:
	if s != 0 {
		E = s
		w = e
		x = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+336))
	aI = base.B2i32(L == 0)
	if L == 0 {
		E = aI
		w = e
		x = f
		goto b
	}
	N = 0
	O = N
	P = N
	goto s
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+340))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+l)))
	u = aL
	goto v
w:
	m.StepsLeft = b - 1
	Fn2786(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = c
		h = l
		i = t
		j = u
		k = 2
		goto a
	}
	goto x
y:
	R = l + 4
	v = t + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+336))
	T = base.B2i32(uint32(v) < uint32(S))
	if uint32(v) < uint32(S) {
		l = R
		t = v
		Q = T
		goto t
	}
	U = R
	V = v
	W = T
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	y = base.B2i32(aQ <= 0)
	goto B
C:
	if y != 0 {
		ag = y
		F = w
		G = x
		goto L
	}
	X = c + 56
	Y = 0
	goto D
F:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	A = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn2786(m, A)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = c
		h = n
		i = z
		j = A
		k = 3
		goto a
	}
	goto I
J:
	aa = n + 4
	B = z + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = base.B2i32(B < ab)
	if B < ab {
		n = aa
		z = B
		Z = ac
		goto E
	}
	ad = aa
	ae = B
	af = ac
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+360))
	C = aY
	goto N
O:
	m.StepsLeft = b - 1
	Fn2789(m, C)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = c
		h = C
		i = F
		j = G
		k = 4
		goto a
	}
	goto P
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	H = a2
	goto R
S:
	m.StepsLeft = b - 1
	Fn2786(m, H)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		g = H
		h = C
		i = F
		j = G
		k = 5
		goto a
	}
	goto c
	goto c
}
func Fn352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, z, c, K, A int32
	var B, ar, as, at, au, av, aw, ax, h, ay, az, u, v, d, aA, L int32
	var C, aB, aC, aD, aE, aF, N, aG, aH, w, O, aI, aJ, aK, aL, aM int32
	var aN, aO, P, aP, Q, f, R, aQ, aR, aS, S, aT, aU, D, aV, T int32
	var aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V, a6, W, a7, a8 int32
	var a9, E, g, i, ba, bb, k, bc, X, bd, be, Y, bf, F, bg, G int32
	var bh, bi, x, bj, bk, bl, e, bm, Z, aa, H, bn, bo, bp, bq, br int32
	var bs, bt, bu, y, bv, bw, bx, by, bz, bA, bB, bC, ab, ac, bD, bE int32
	var ad, bF, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, af, bQ, ag int32
	var l, I, bR, bS, J, bT, bU, bV, bW, bX, n, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, s, b4, b5, b6 int32
	t = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	z = l0
	c = l1
	K = t
	A = t
	B = t
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	h = t
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	v = z
	d = K
l:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(h == L) != 0 {
		goto m
	}
	W = v
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	E = W
	g = A
	i = B
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	k = E
r:
	bc = m.G1
	if k != 0 {
		goto s
	}
	X = 1
t:
	if X != 0 {
		goto u
	}
	G = k
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	x = G
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	e = c
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	H = x
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	ag = H
D:
	l = ag
	I = e
b:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	J = l
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	bV = m.G1
	if bV == 0 {
		goto I
	}
c:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = am
	c = aq
	K = an
	A = ao
	B = ap
	goto h
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	m.StepsLeft = b
	return 0
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto j
k:
	az = m.G0
	u = az - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	v = u + 12
	d = u
	goto l
m:
	C = 0
	aB = m.G1
	if aB == 2 {
		goto K
	}
	w = v
	O = C
L:
	aI = m.G1
	if aI == 2 {
		goto M
	}
	P = C
N:
	aP = m.G1
	if aP == 0 {
		goto O
	}
	f = O
	R = C
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
R:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(P == S) != 0 {
		goto S
	}
	D = f
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
V:
	T = D
W:
	aW = m.G1
	if aW == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		n = v
		o = c
		p = A
		q = B
		r = 0
		goto a
	}
	W = V
	goto n
K:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	w = aG
	O = aH
	goto L
Y:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	V = 0
	goto d
M:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto N
O:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	f = Q
	R = base.B2i32(Q == 0)
	goto P
Q:
	if R != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR&31 == 5 {
		T = f
		goto W
	}
e:
	goto R
S:
	m.StepsLeft = b - 1
	aT = Fn4368(m, f, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto Y
	}
	D = aT
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	goto V
X:
	V = T
	goto d
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	E = 128
	g = a9
	i = base.B2i32(c == 2)
	goto p
q:
	if i != 0 {
		l = E
		I = c
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	k = bb
	goto r
s:
	X = bc
	goto t
u:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto Z
	}
	F = k
aa:
	bg = m.G1
	if bg == 0 {
		goto ab
	}
ac:
	G = F
	goto v
Z:
	m.StepsLeft = b - 1
	be = Fn6212(m, 16791832, 5)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		n = k
		o = c
		p = g
		q = i
		r = Y
		goto a
	}
	F = be
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[9])) = F
	goto ac
w:
	m.StepsLeft = b - 1
	bi = Fn6218(m, G)
	a = m.M
	b = m.StepsLeft
	x = bi
	goto x
y:
	m.StepsLeft = b - 1
	bk = Fn3034(m, c, x)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		n = x
		o = c
		p = g
		q = i
		r = 2
		goto a
	}
	e = bk
	goto z
A:
	if e == 2 {
		goto c
	}
	Z = 0
	aa = base.B2i32(e&1 == Z)
	if aa != Z {
		H = aa
		goto B
	}
	l = e >> 1
	I = e
	goto b
C:
	bo = m.G1
	if bo == 2 {
		goto ad
	}
	y = e
ae:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto af
	}
	ab = 0
ag:
	if base.B2i32(bv == 0)|base.B2i32(ab == 0) != 0 {
		goto ah
	}
	ad = y
ai:
	bF = m.G1
	if bF == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		n = H
		o = e
		p = g
		q = i
		r = 3
		goto a
	}
	ag = af
	goto D
ad:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	y = bu
	goto ae
ak:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ac
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + ae
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ae
	af = 0
	goto f
af:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ab = bC
	goto ag
ah:
	ac = 0
	m.StepsLeft = b - 1
	bD = Fn4200(m, y, ac)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ak
	}
	ad = bD
	goto ai
aj:
	af = ad
	goto f
E:
	if uint32(g) <= uint32(l) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bS
	goto F
G:
	m.StepsLeft = b - 1
	Fn2269(m, J, 16783153, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = J
		o = I
		p = g
		q = i
		r = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return bX
}
func Fn356(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, as, at, au, av, aw, f, ax, ay, az, aA, aB, b, A, B, C int32
	var r, aC, aD, aE, aF, aG, aH, aI, s, aJ, aK, D, E, n, o, g int32
	var aL, aM, aN, F, h, k, c, aO, G, aP, aQ, H, I, aR, d, J int32
	var aS, K, L, N, O, aT, aU, t, u, aV, P, Q, R, S, aW, aX int32
	var v, T, U, V, W, X, Y, aY, w, Z, aa, aZ, ab, a0, a1, ac int32
	var a2, a3, x, ad, ae, l, af, ag, y, ah, ai, a4, aj, ak, al, z int32
	var a5, am, an, ao, ap, a6, a7, a8, a9, ba, bb, i, bc, bd, be int32
	var bf, p, bg, q, aq, ar float64
	j = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	b = l0
	A = j
	B = j
	C = j
	r = j
	p = float64(0)
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	s = j
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	n = A
	o = B
	g = C
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	h = n
	k = o
	c = r
j:
	aO = m.G1
	G = 0
	if base.B2i32(aO == G)|base.B2i32(s == G) != 0 {
		goto k
	}
	q = p
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	w = h
	Z = k
	aa = c
	aq = q
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	al = w
r:
	z = al
a:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*float64)(unsafe.Add(a, uint32(f)+20))
	b = ax
	A = ay
	B = az
	C = aA
	r = aB
	p = bf
	goto d
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(i)+20)) = ar
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 28
	m.StepsLeft = e
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = aI
	goto f
g:
	aK = m.G0
	D = aK - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	n = E
	o = E & 128
	g = D
	goto h
i:
	if o != 0 {
		w = n
		Z = o
		aa = r
		aq = p
		goto n
	}
	if n&1 == 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
		F = *(*int32)(unsafe.Add(a, uint32(b)+20))
		h = int32(uint32(F)>>17) & 31
		k = aN
		c = int32(uint32(F)>>22) & 15
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = aM
	goto a
k:
	m.StepsLeft = e - 1
	bg = Fn360(m, b)
	a = m.M
	e = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		am = h
		an = k
		ao = c
		ar = p
		ap = 0
		goto b
	}
	q = bg
	goto l
m:
	H = g + 12
	I = g + 8
	aR = base.B2i32(c < 3)
	d = k - aR
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto t
	}
	if c < 3 {
		goto u
	}
	u = c
v:
	aV = base.I32_div_s(u*979-2919, int32(32))
	P = d * 1461
	Q = 2
	if d < 0 {
		goto w
	}
	R = int32(uint32(P) >> (uint(Q) % 32))
x:
	if d < 0 {
		goto y
	}
	aX = base.I32_div_u_s(d, int32(100))
	v = aX
z:
	T = h + aV + R - v + v>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(T), q) != 0 {
		goto A
	}
	W = T
	X = 1
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = X
	*(*int32)(unsafe.Add(a, uint32(H))) = W
C:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY | 1
	z = Y
	goto a
t:
	if c < 3 {
		goto D
	}
	J = c
E:
	aS = base.I32_div_s(J*979-2919, int32(32))
	K = d * 1461
	L = 2
	if d < 0 {
		goto F
	}
	N = int32(uint32(K) >> (uint(L) % 32))
G:
	if d < 0 {
		goto H
	}
	aU = base.I32_div_u_s(d, int32(100))
	t = aU
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = h + aS + N - t + t>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto C
D:
	J = c + 12
	goto E
F:
	N = K >> (uint(L) % 32)
	goto G
H:
	O = -1
	aT = base.I32_div_u_s(d^O, int32(100))
	t = aT ^ O
	goto I
u:
	u = c + 12
	goto v
w:
	R = P >> (uint(Q) % 32)
	goto x
y:
	S = -1
	aW = base.I32_div_u_s(d^S, int32(100))
	v = aW ^ S
	goto z
A:
	U = 0
	if c < 3 {
		goto J
	}
	V = U
K:
	W = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(k+V+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(u+1), float64(30.6001)))), base.F64_convert_i32_s(h)), float64(-1524)))
	X = U
	goto B
J:
	V = -1
	goto K
o:
	m.StepsLeft = e - 1
	Fn365(m, b)
	a = m.M
	e = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		am = w
		an = Z
		ao = aa
		ar = aq
		ap = ab
		goto b
	}
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac&2 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = 63
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = x&ad - ae + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&ad*60
	af = 86400
	if 86399 < uint32(l) {
		goto M
	}
	ag = l
N:
	if l < 0 {
		goto O
	}
	y = ag
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ah = y
	ai = ae
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = ah + ai
	if aj < 0 {
		goto R
	}
	ak = base.B2i32(86399 < uint32(aj))
S:
	al = a4 + ak
	goto r
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = a3
	ai = a2
	goto Q
M:
	ag = l - af
	goto N
O:
	y = l + af
	goto P
R:
	ak = -1
	goto S
s:
	m.G0 = g + 16
	m.StepsLeft = e
	return z
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, b, e, w int32
	var G, H, h, ah, ai, aj, ak, al, am, an, n, ao, ap, I, o, d int32
	var aq, ar, x, J, p, K, as, at, q, i, au, L, N, av, aw, r int32
	var ax, O, P, ay, j, k, az, s, aA, y, aB, aC, t, aD, Q, R int32
	var z, aE, S, aF, aG, A, aH, u, v, T, aI, U, V, aJ, B, C int32
	var D, E, F, aK, aL, aM, aN, aO, aP, g, aQ, aR, aS int32
	l = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	b = l0
	e = l1
	w = l2
	G = l
	H = l
	h = l
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	n = l
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	o = G
	d = H
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	q = o
	i = h
l:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(n == L) != 0 {
		goto m
	}
	r = q
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	O = r
	P = i
p:
	ay = m.G1
	if base.B2i32(ay == 0)&base.B2i32(uint32(b) < 2) != 0 {
		u = b
		v = e
		goto a
	}
	j = O
	k = P
b:
	az = m.G1
	if az == 0 {
		goto q
	}
	s = b
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	t = s
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	z = e
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	A = t
x:
	aH = m.G1
	if aH == 0 {
		V = A
		goto y
	}
	u = A
	v = z
a:
	T = 1
	aI = m.G1
	if aI != 0 {
		goto z
	}
	U = v<<(uint(T)%32) | T
A:
	V = U
y:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
C:
	m.StepsLeft = c
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ab
	e = ag
	w = ac
	G = ad
	H = ae
	h = af
	goto f
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = F
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	m.StepsLeft = c
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	n = an
	goto h
i:
	ap = m.G0
	I = ap - 48
	m.G0 = I
	o = base.B2i32(b == 0)
	d = I
	goto j
k:
	if o != 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	p = o
	K = ar & 31
D:
	switch K - 10 {
	case 0:
		j = p
		k = h
		goto b
	default:
	case 5:
		goto E
	case 11:
		O = p
		P = h
		goto p
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	q = at
	i = d + 32
	goto l
E:
	as = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if as == 1 {
		u = b
		v = e
		goto a
	}
	j = p
	k = h
	goto b
d:
	x = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(x)%32)&43 != 0 {
		goto G
	}
	J = 0
H:
	if J != 0 {
		goto F
	}
	p = x
	K = b&1 | 20
	goto D
G:
	J = base.B2i32(uint32(x) <= 5)
	goto H
m:
	N = 1
	m.StepsLeft = c - 1
	av = Fn6899(m, b, q, N, i)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == N {
		B = b
		C = e
		D = q
		E = i
		F = 0
		goto c
	}
	r = av
	goto n
o:
	if r == 0 {
		j = r
		k = i
		goto b
	}
	u = b
	v = e
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	s = d + 16
	goto r
s:
	y = 1
	m.StepsLeft = c - 1
	aB = Fn6899(m, 426895435, 42, y, s)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == y {
		B = s
		C = e
		D = j
		E = k
		F = y
		goto c
	}
	t = aB
	goto t
u:
	Q = 1
	R = e<<(uint(Q)%32) | Q
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	z = R
	goto v
w:
	S = 1
	m.StepsLeft = c - 1
	aF = Fn6899(m, t, 43, S, d)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == S {
		B = t
		C = z
		D = j
		E = k
		F = 2
		goto c
	}
	A = aF
	goto x
z:
	U = u
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	m.G0 = d + 48
	goto C
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, at, c, P, d, g, t, u, v, l, Q, C, n, au, e, av int32
	var aw, ax, R, S, ay, o, T, az, aA, D, U, V, W, E, aB, X int32
	var aC, aD, aE, aF, F, aG, aH, aI, aJ, h, aK, Y, Z, aa, ab, aL int32
	var aM, G, w, ac, aN, aO, ad, aP, aQ, H, i, x, y, z, p, ae int32
	var I, q, aR, f, aS, aT, aU, af, ag, aV, r, ah, aW, aX, J, ai int32
	var aj, ak, K, aY, al, aZ, a0, a1, a2, L, a3, a4, a5, a6, j, a7 int32
	var A, a8, a9, N, am, an, ao, B, ap, aq, ba, bb, ar, as, O, bc int32
	var bd, be, bf, k int32
	s = 0
	at = m.G0
	c = at - 32
	m.G0 = c
	if l1 < s {
		goto d
	}
	if uint32(l1-54) < 4294967243 {
		k = s
		goto a
	}
	H = l1
e:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	A = l0 - 1
	if A < 0 {
		goto g
	}
	a9 = base.I32_div_u_s(A, int32(100))
	N = a9
h:
	am = A * 1461
	an = 2
	if A < 0 {
		goto i
	}
	ao = int32(uint32(am) >> (uint(an) % 32))
j:
	B = ao - N + N>>2 + 1721426
k:
	ap = B + 3
	aq = l2 + int32(uint32(l2)>>28)&8
	if B <= -4 {
		goto l
	}
	bb = base.I32_rem_u_s(ap, int32(7))
	ar = bb
m:
	as = ap + (aq + H*7) - ar - 8
	*(*int32)(unsafe.Add(a, uint32(l6))) = as
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = base.B2i32(base.F64_gt(l3, base.F64_convert_i32_s(as)) == O)
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	Fn363(m, bc, l3, c+12, l4, l5)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l0 != bd {
		k = O
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H != be {
		k = O
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = base.B2i32(aq == bf)
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
d:
	if uint32(l1) < 4294967243 {
		k = s
		goto a
	}
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto n
	}
	Y = l0 * 1461
	Z = 2
	if l0 < 0 {
		goto o
	}
	aa = int32(uint32(Y) >> (uint(Z) % 32))
p:
	if l0 < 0 {
		goto q
	}
	aM = base.I32_div_u_s(l0, int32(100))
	G = aM
r:
	w = aa - G + G>>2 + 1721426
s:
	ac = w + 3
	if w <= -4 {
		goto t
	}
	aO = base.I32_rem_u_s(ac, int32(7))
	ad = aO
u:
	m.StepsLeft = b - 1
	Fn363(m, ac+l1*7-ad, l3, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP != l0 {
		k = s
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = aQ
	goto e
n:
	P = 1
	d = l0 + P
	g = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	u = c + 28
	v = c + 24
	l = c + 20
	Q = 16
	C = c + Q
	n = 0
	au = m.G0
	e = au - Q
	m.G0 = e
	if g < 0 {
		goto w
	}
	F = g
x:
	m.StepsLeft = b - 1
	Fn367(m, d, t, F, l3, l, C)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn361(m, aG, l3, e+4, u, v)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != d {
		h = n
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != t {
		h = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	h = base.B2i32(aJ == F)
b:
	m.G0 = e + 16
	if h == 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	goto s
A:
	h = n
	goto b
w:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto B
	}
	av = base.I32_rem_s(d, int32(100))
	if d&3 == 0 {
		goto C
	}
D:
	if d < 0 {
		goto E
	}
	ax = base.I32_rem_u_s(d, int32(400))
	R = ax
F:
	S = base.B2i32(R == 0)
G:
	ay = *(*int32)(unsafe.Add(a, uint32(S*52)+uint32(_consts[11])))
	o = d - 1
	if o < 0 {
		goto H
	}
	aA = base.I32_div_u_s(o, int32(100))
	D = aA
I:
	U = o * 1461
	V = 2
	if o < 0 {
		goto J
	}
	W = int32(uint32(U) >> (uint(V) % 32))
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + (306 + W) - D + D>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn361(m, g+aC+1, l3, e+4, u, v)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD != d {
		h = n
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE != t {
		h = n
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	F = aF
	goto x
B:
	E = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aB = Fn382(m, d, t, E^31, l3, e+12, e+8, l, C)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto L
	}
	X = E + 1
	if X != 30 {
		E = X
		goto M
	}
	goto A
C:
	if av != 0 {
		S = 1
		goto G
	}
	goto D
E:
	aw = base.I32_rem_u_s(d^-1, int32(400))
	R = 399 - aw
	goto F
H:
	T = -1
	az = base.I32_div_u_s(o^T, int32(100))
	D = az ^ T
	goto I
J:
	W = U >> (uint(V) % 32)
	goto K
y:
	if g != 30 {
		g = g + 1
		goto v
	}
	goto z
o:
	aa = Y >> (uint(Z) % 32)
	goto p
q:
	ab = -1
	aL = base.I32_div_u_s(l0^ab, int32(100))
	G = aL ^ ab
	goto r
t:
	aN = base.I32_rem_u_s(-4-w, int32(7))
	ad = 6 - aN
	goto u
f:
	i = 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = c + 28
	z = c + 24
	p = c + 20
	ae = 16
	I = c + ae
	q = 0
	aR = m.G0
	f = aR - ae
	m.G0 = f
	if i < 0 {
		goto O
	}
	L = i
P:
	m.StepsLeft = b - 1
	Fn367(m, l0, x, L, l3, p, I)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn361(m, a3, l3, f+4, y, z)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a4 != l0 {
		j = q
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a5 != x {
		j = q
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	j = base.B2i32(a6 == L)
c:
	m.G0 = f + 16
	if j == 0 {
		goto Q
	}
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = a7
	goto k
S:
	j = q
	goto c
O:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto T
	}
	aS = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto U
	}
V:
	if l0 < 0 {
		goto W
	}
	aU = base.I32_rem_u_s(l0, int32(400))
	af = aU
X:
	ag = base.B2i32(af == 0)
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(ag*52)+uint32(_consts[11])))
	r = l0 - 1
	if r < 0 {
		goto Z
	}
	aX = base.I32_div_u_s(r, int32(100))
	J = aX
aa:
	ai = r * 1461
	aj = 2
	if r < 0 {
		goto ab
	}
	ak = int32(uint32(ai) >> (uint(aj) % 32))
ac:
	*(*int32)(unsafe.Add(a, uint32(p))) = aV + (306 + ak) - J + J>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn361(m, i+aZ+1, l3, f+4, y, z)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 != l0 {
		j = q
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a1 != x {
		j = q
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	L = a2
	goto P
T:
	K = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn382(m, l0, x, K^31, l3, f+12, f+8, p, I)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto ad
	}
	al = K + 1
	if al != 30 {
		K = al
		goto ae
	}
	goto S
U:
	if aS != 0 {
		ag = 1
		goto Y
	}
	goto V
W:
	aT = base.I32_rem_u_s(l0^-1, int32(400))
	af = 399 - aT
	goto X
Z:
	ah = -1
	aW = base.I32_div_u_s(r^ah, int32(100))
	J = aW ^ ah
	goto aa
ab:
	ak = ai >> (uint(aj) % 32)
	goto ac
Q:
	if i != 30 {
		i = i + 1
		goto N
	}
	goto R
g:
	a8 = base.I32_div_u_s(0-l0, int32(100))
	N = a8 ^ -1
	goto h
i:
	ao = am >> (uint(an) % 32)
	goto j
l:
	ba = base.I32_rem_u_s(-4-B, int32(7))
	ar = 6 - ba
	goto m
}
func Fn441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, co, cp, cq, cr, cs, W, ct, cu, cv, cw, t, X, aS, Y, cx int32
	var cy, cz, cA, cB, cC, cD, e, cE, bo, aT, cF, cG, cH, cI, cJ, Z int32
	var cK, cL, cM, cN, f, c, bp, bq, cO, cP, cQ, cR, cS, cT, cU, aU int32
	var cV, br, u, n, cW, cX, aV, aW, v, cY, bs, bt, aX, bu, cZ, aY int32
	var c0, aZ, a0, c1, c2, aa, ab, a1, ac, c3, bv, c4, c5, bw, w, x int32
	var o, y, c6, bx, by, bz, bA, c7, c8, a2, c9, bB, da, db, bC, bD int32
	var bE, bF, bG, dc, dd, de, df, dg, dh, ad, di, dj, dk, bH, dl, z int32
	var dm, bI, a3, dn, do, dp, dq, dr, ae, ds, dt, du, dv, g, d, bJ int32
	var bK, dw, dx, dy, dz, dA, dB, dC, a4, dD, bL, A, p, dE, dF, a5 int32
	var a6, B, dG, bM, bN, a7, bO, dH, a8, dI, a9, ba, dJ, dK, af, ag int32
	var bb, ah, dL, bP, dM, dN, bQ, C, D, q, E, dO, bR, bS, bT, bU int32
	var dP, dQ, bc, dR, bV, dS, dT, bW, bX, bY, bZ, b0, dU, dV, dW, dX int32
	var dY, dZ, ai, d0, d1, d2, b1, b2, d3, h, d4, d5, N, d6, b3, d7 int32
	var d8, d9, bd, ea, be, eb, ec, O, ed, P, ee, ef, eg, eh, ei, F int32
	var ej, ek, el, em, en, eo, bf, G, aj, b4, ak, al, ep, eq, er, es int32
	var et, eu, ev, Q, ew, ex, am, an, r, ey, b5, ez, eA, b6, eB, eC int32
	var ao, eD, b7, eE, eF, bg, b8, eG, eH, b9, ca, eI, ap, aq, ar, eJ int32
	var eK, eL, R, eM, bh, eN, eO, as, eP, eQ, eR, at, eS, cb, au, av int32
	var aw, ax, ay, eT, eU, eV, eW, eX, eY, H, eZ, e0, e1, cc, e2, I int32
	var e3, e4, e5, cd, e6, e7, S, e8, ce, e9, fa, fb, bi, fc, bj, fd int32
	var fe, az, ff, T, fg, fh, fi, fj, fk, J, fl, fm, fn, fo, fp, fq int32
	var bk, K, aA, cf, aB, aC, fr, fs, ft, fu, fv, fw, fx, U, fy, fz int32
	var aD, aE, s, fA, cg, fB, fC, ch, fD, fE, aF, fF, ci, fG, fH, bl int32
	var cj, fI, fJ, ck, cl, fK, aG, aH, aI, fL, fM, fN, V, fO, bm, fP int32
	var fQ, aJ, fR, fS, fT, aK, fU, cm, aL, aM, aN, aO, aP, fV, fW, fX int32
	var fY, fZ, f0, L, f1, f2, f3, cn, f4, bn, f5, f6, f7, f8, i, j int32
	var k, l, f9, ga, gb, gc, gd, ge, aQ, gf, gg, gh int32
	_ = f6
	aR = 0
	co = m.G1
	if co == 2 {
		goto n
	}
	t = l0
	X = l1
	aS = aR
	Y = aR
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	e = aR
q:
	cE = m.G1
	bo = 0
	if base.B2i32(cE == bo)|base.B2i32(e == bo) != 0 {
		goto r
	}
	z = aS
s:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = Y
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	N = t
w:
	d6 = m.G1
	if N != 0 {
		goto x
	}
	b3 = 1
y:
	if b3 != 0 {
		goto z
	}
	be = N
A:
	eb = m.G1
	if eb == 0 {
		goto B
	}
	O = be
C:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	I = z
E:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	cd = O
G:
	e6 = m.G1
	if e6 == 0 {
		goto H
	}
	S = cd
I:
	e8 = m.G1
	if S != 0 {
		goto J
	}
	ce = 1
K:
	if ce != 0 {
		goto L
	}
	bj = S
M:
	fd = m.G1
	if fd == 0 {
		goto N
	}
	az = bj
O:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	bn = I
Q:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
S:
	f8 = m.G1
	if f8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = ct
	X = cw
	aS = cu
	Y = cv
	goto o
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = l
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = k
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	m.StepsLeft = b
	return 0
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e = cD
	goto q
r:
	aT = 0
	cF = m.G1
	if cF == 2 {
		goto U
	}
	f = 1
	c = t
	bp = aT
	bq = aT
V:
	cO = m.G1
	if cO == 2 {
		goto W
	}
	aU = aT
X:
	cV = m.G1
	if cV == 0 {
		goto Y
	}
	u = bp
	n = bq
Z:
	cW = m.G1
	if cW == 0 {
		goto aa
	}
	aa = f
	ab = c
	a1 = u
	ac = n
ab:
	c3 = m.G1
	bv = 0
	if base.B2i32(c3 == bv)|base.B2i32(aU == bv) != 0 {
		goto ac
	}
	bw = a1
ad:
	w = aa
	x = ab
	o = bw
	y = ac
b:
	c6 = m.G1
	if c6 == 0 {
		goto ae
	}
	bx = w
	by = x
	bz = o
	bA = y
af:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	a2 = bx
ah:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aU == 1) != 0 {
		goto ai
	}
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		i = t
		j = aS
		k = Y
		l = 0
		goto a
	}
	z = bH
	goto s
U:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = cK
	c = cN
	bp = cL
	bq = cM
	goto V
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bG
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bF
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bH = 0
	goto f
W:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aU = cU
	goto X
Y:
	br = 2
	u = br
	n = base.B2i32(c == br)
	goto Z
aa:
	if n != 0 {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cX == 0 {
		bx = f
		by = c
		bz = u
		bA = n
		goto af
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aV <= f {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	if f < 0 {
		goto al
	}
	v = f
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cY&32 == 0 {
		goto an
	}
	bu = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(cZ+v<<(uint(bu)%32))))
	if aY == -1 {
		w = v
		x = c
		o = bu
		y = aY
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aZ = aY
	a0 = c0
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a0+v<<2)))
	aa = c2 - aZ
	ab = c1
	a1 = a0
	ac = aZ
	goto ab
al:
	aW = f + aV
	if aW <= 0 {
		w = aW
		x = c
		o = u
		y = n
		goto b
	}
	v = aW
	goto am
an:
	bs = 2
	bt = c + 36
	aX = *(*int32)(unsafe.Add(a, uint32(bt+v<<(uint(bs)%32))))
	if aX == -1 {
		w = v
		x = c
		o = bs
		y = aX
		goto b
	}
	aZ = aX
	a0 = bt + aV<<2
	goto ao
ac:
	m.StepsLeft = b - 1
	c4 = Fn5895(m, ab, ac, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bC = aa
		bD = ab
		bE = a1
		bF = ac
		bG = 0
		goto g
	}
	bw = c4
	goto ad
ae:
	bH = o
	goto f
ag:
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = c8
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2269(m, a2, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	da = m.G1
	if da == bB {
		bC = a2
		bD = by
		bE = bz
		bF = bA
		bG = bB
		goto g
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bI = 2
	a3 = 0
	dn = m.G1
	if dn == bI {
		goto ap
	}
	g = bI
	d = t
	bJ = a3
	bK = a3
aq:
	dw = m.G1
	if dw == 2 {
		goto ar
	}
	a4 = a3
as:
	dD = m.G1
	if dD == 0 {
		goto at
	}
	A = bJ
	p = bK
au:
	dE = m.G1
	if dE == 0 {
		goto av
	}
	af = g
	ag = d
	bb = A
	ah = p
aw:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(a4 == bP) != 0 {
		goto ax
	}
	bQ = bb
ay:
	C = af
	D = ag
	q = bQ
	E = ah
c:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	bR = C
	bS = D
	bT = q
	bU = E
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bc = bR
aC:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(a4 == 1) != 0 {
		goto aD
	}
aE:
	dT = m.G1
	if dT == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = 1
	d3 = m.G1
	if d3 == b2 {
		i = t
		j = z
		k = Y
		l = b2
		goto a
	}
	h = b1
	goto u
ap:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g = ds
	d = dv
	bJ = dt
	bK = du
	goto aq
i:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = b0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bW
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bZ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	b1 = 0
	goto h
ar:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a4 = dC
	goto as
at:
	bL = 2
	A = bL
	p = base.B2i32(d == bL)
	goto au
av:
	if p != 0 {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dF == 0 {
		bR = g
		bS = d
		bT = A
		bU = p
		goto aA
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a5 <= g {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	if g < 0 {
		goto aG
	}
	B = g
aH:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dG&32 == 0 {
		goto aI
	}
	bO = 2
	dH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a8 = *(*int32)(unsafe.Add(a, uint32(dH+B<<(uint(bO)%32))))
	if a8 == -1 {
		C = B
		D = d
		q = bO
		E = a8
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a9 = a8
	ba = dI
aJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(ba+B<<2)))
	af = dK - a9
	ag = dJ
	bb = ba
	ah = a9
	goto aw
aG:
	a6 = g + a5
	if a6 <= 0 {
		C = a6
		D = d
		q = A
		E = p
		goto c
	}
	B = a6
	goto aH
aI:
	bM = 2
	bN = d + 36
	a7 = *(*int32)(unsafe.Add(a, uint32(bN+B<<(uint(bM)%32))))
	if a7 == -1 {
		C = B
		D = d
		q = bM
		E = a7
		goto c
	}
	a9 = a7
	ba = bN + a5<<2
	goto aJ
ax:
	m.StepsLeft = b - 1
	dM = Fn5895(m, ag, ah, af)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bW = af
		bX = ag
		bY = bb
		bZ = ah
		b0 = 0
		goto i
	}
	bQ = dM
	goto ay
az:
	b1 = q
	goto h
aB:
	dQ = *(*int32)(unsafe.Add(a, _consts[12]))
	bc = dQ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2269(m, bc, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dS = m.G1
	if dS == bV {
		bW = bc
		bX = bS
		bY = bT
		bZ = bU
		b0 = bV
		goto i
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	d5 = *(*int32)(unsafe.Add(a, _consts[13]))
	N = d5
	goto w
x:
	b3 = d6
	goto y
z:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 2) != 0 {
		goto aK
	}
	bd = N
aL:
	ea = m.G1
	if ea == 0 {
		goto aM
	}
aN:
	be = bd
	goto A
aK:
	m.StepsLeft = b - 1
	d8 = Fn6212(m, 16820936, 4)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = N
		j = z
		k = h
		l = 2
		goto a
	}
	bd = d8
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[13])) = bd
	goto aN
B:
	m.StepsLeft = b - 1
	ec = Fn6218(m, be)
	a = m.M
	b = m.StepsLeft
	O = ec
	goto C
D:
	P = 0
	ee = m.G1
	if ee == 2 {
		goto aO
	}
	bf = z
	G = 10
	aj = P
	b4 = P
	ak = P
	al = P
aP:
	ep = m.G1
	if ep == 2 {
		goto aQ
	}
	Q = P
aR:
	ew = m.G1
	if ew == 0 {
		goto aS
	}
	an = bf
	r = b4
aT:
	ey = m.G1
	b5 = 0
	if base.B2i32(ey == b5)|base.B2i32(Q == b5) != 0 {
		goto aU
	}
	b6 = an
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	ao = b6
aX:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(Q == 1) != 0 {
		goto aY
	}
aZ:
	eF = m.G1
	if eF == 0 {
		goto a0
	}
	ap = ao
	aq = ak
	ar = al
a1:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(Q == 2) != 0 {
		goto a2
	}
	R = ap
a3:
	eM = m.G1
	if eM != 0 {
		goto a4
	}
	bh = base.B2i32(aj == 0)
a5:
	eN = m.G1
	if eN == 0 {
		goto a6
	}
	as = R
a7:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(Q == 3) != 0 {
		goto a8
	}
a9:
	eR = m.G1
	if eR == 0 {
		goto ba
	}
	at = as
j:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		i = O
		j = z
		k = h
		l = 3
		goto a
	}
	I = cc
	goto E
aO:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 24
	ei = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(F)))
	ek = *(*int32)(unsafe.Add(a, uint32(F)+8))
	el = *(*int32)(unsafe.Add(a, uint32(F)+12))
	em = *(*int32)(unsafe.Add(a, uint32(F)+16))
	en = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bf = ej
	G = eo
	aj = ek
	b4 = el
	ak = em
	al = en
	goto aP
d:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = ay
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	cc = 0
	goto k
aQ:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	Q = ev
	goto aR
aS:
	ex = m.G0
	am = ex - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bf
	an = am + 12
	r = am
	goto aT
aU:
	m.StepsLeft = b - 1
	ez = Fn5880(m, an)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b6 = ez
	goto aV
aW:
	eC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = eC
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5884(m, ao)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eE = m.G1
	if eE == b7 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b7
		goto d
	}
	goto aZ
a0:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b8 = bg + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	if eG&32 != 0 {
		goto bc
	}
	b9 = b8
bd:
	if aj != 0 {
		goto be
	}
	ca = r + 8
bf:
	eI = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	ap = eI
	aq = b9
	ar = ca
	goto a1
bc:
	eH = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eH
	goto bd
be:
	ca = 0
	goto bf
a2:
	m.StepsLeft = b - 1
	eK = Fn1558(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	R = eK
	goto a3
a4:
	bh = G
	goto a5
a6:
	if bh != 0 {
		at = R
		goto j
	}
	if R != 2 {
		at = R
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	as = eO
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1563(m, as)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		au = as
		av = bh
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = r + 16
	if at == 2 {
		goto bg
	}
	cb = at
bh:
	cc = cb
	goto k
bg:
	cb = 1
	goto bh
F:
	m.StepsLeft = b - 1
	e4 = Fn3049(m, X, O, I)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		i = O
		j = I
		k = h
		l = 4
		goto a
	}
	cd = e4
	goto G
H:
	e7 = *(*int32)(unsafe.Add(a, _consts[14]))
	S = e7
	goto I
J:
	ce = e8
	goto K
L:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 5) != 0 {
		goto bi
	}
	bi = S
bj:
	fc = m.G1
	if fc == 0 {
		goto bk
	}
bl:
	bj = bi
	goto M
bi:
	m.StepsLeft = b - 1
	fa = Fn6212(m, 16780920, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = S
		j = I
		k = h
		l = 5
		goto a
	}
	bi = fa
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[14])) = bi
	goto bl
N:
	m.StepsLeft = b - 1
	fe = Fn6218(m, bj)
	a = m.M
	b = m.StepsLeft
	az = fe
	goto O
P:
	T = 0
	fg = m.G1
	if fg == 2 {
		goto bm
	}
	bk = h
	K = 10
	aA = T
	cf = T
	aB = T
	aC = T
bn:
	fr = m.G1
	if fr == 2 {
		goto bo
	}
	U = T
bp:
	fy = m.G1
	if fy == 0 {
		goto bq
	}
	aE = bk
	s = cf
br:
	fA = m.G1
	cg = 0
	if base.B2i32(fA == cg)|base.B2i32(U == cg) != 0 {
		goto bs
	}
	ch = aE
bt:
	fD = m.G1
	if fD == 0 {
		goto bu
	}
	aF = ch
bv:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(U == 1) != 0 {
		goto bw
	}
bx:
	fH = m.G1
	if fH == 0 {
		goto by
	}
	aG = aF
	aH = aB
	aI = aC
bz:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(U == 2) != 0 {
		goto bA
	}
	V = aG
bB:
	fO = m.G1
	if fO != 0 {
		goto bC
	}
	bm = base.B2i32(aA == 0)
bD:
	fP = m.G1
	if fP == 0 {
		goto bE
	}
	aJ = V
bF:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(U == 3) != 0 {
		goto bG
	}
bH:
	fT = m.G1
	if fT == 0 {
		goto bI
	}
	aK = aJ
l:
	fU = m.G1
	if fU == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f4 = m.G1
	if f4 == 1 {
		i = az
		j = I
		k = h
		l = 6
		goto a
	}
	bn = cn
	goto Q
bm:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 24
	fk = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(J)))
	fm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bk = fl
	K = fq
	aA = fm
	cf = fn
	aB = fo
	aC = fp
	goto bn
e:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = aP
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aO
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 24
	cn = 0
	goto m
bo:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	U = fx
	goto bp
bq:
	fz = m.G0
	aD = fz - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	aE = aD + 12
	s = aD
	goto br
bs:
	m.StepsLeft = b - 1
	fB = Fn5880(m, aE)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		aL = aE
		aM = K
		aN = aB
		aO = aC
		aP = 0
		goto e
	}
	ch = fB
	goto bt
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aF = fE
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5884(m, aF)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fG = m.G1
	if fG == ci {
		aL = aF
		aM = K
		aN = aB
		aO = aC
		aP = ci
		goto e
	}
	goto bx
by:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = bl + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if fI&32 != 0 {
		goto bK
	}
	ck = cj
bL:
	if aA != 0 {
		goto bM
	}
	cl = s + 8
bN:
	fK = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	aG = fK
	aH = ck
	aI = cl
	goto bz
bK:
	fJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = fJ
	goto bL
bM:
	cl = 0
	goto bN
bA:
	m.StepsLeft = b - 1
	fM = Fn1558(m, aH, aG, aI, 0, K, 7)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		aL = aG
		aM = K
		aN = aH
		aO = aI
		aP = 2
		goto e
	}
	V = fM
	goto bB
bC:
	bm = K
	goto bD
bE:
	if bm != 0 {
		aK = V
		goto l
	}
	if V != 2 {
		aK = V
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = fQ
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1563(m, aJ)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		aL = aJ
		aM = bm
		aN = aH
		aO = aI
		aP = 3
		goto e
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.G0 = s + 16
	if aK == 2 {
		goto bO
	}
	cm = aK
bP:
	cn = cm
	goto m
bO:
	cm = 1
	goto bP
R:
	m.StepsLeft = b - 1
	f6 = Fn3049(m, X, az, bn)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = az
		j = bn
		k = h
		l = 7
		goto a
	}
	goto S
T:
	m.StepsLeft = b
	return 1
}
func Fn495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ak, al, am, an, ao, h, ap, aq, ar, as, at, au, c, d, L int32
	var o, N, p, av, aw, ax, ay, az, aA, aB, i, aC, aD, O, j, e int32
	var aE, aF, P, Q, R, x, f, aG, y, S, T, I, aH, U, aI, aJ int32
	var V, aK, W, aL, X, aM, Y, Z, aa, k, l, aN, J, aO, aP, z int32
	var aQ, aR, aS, A, aT, ab, aU, aV, aW, aX, aY, ac, aZ, a0, B, ad int32
	var a1, a2, a3, a4, a5, a6, a7, ae, a8, a9, C, D, ba, af, bb, bc int32
	var ag, bd, be, bf, bg, bh, bi, bj, ah, bk, bl, bm, ai, bn, K, bo int32
	var q, E, F, G, H, bp, bq, br, r, s, t, u, v, w, bs, bt int32
	var bu, bv, bw, bx, n, by, bz, bA int32
	var aj int64
	g = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	c = l0
	d = l1
	L = g
	o = g
	N = g
	p = g
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	i = g
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	j = L
	e = N
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	R = g
	x = j
	f = o
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	I = p
m:
	aH = m.G1
	U = 0
	if base.B2i32(aH == U)|base.B2i32(i == U) != 0 {
		goto n
	}
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	V = I
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	k = x
	l = V
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	z = d
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	A = z
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	K = c
A:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	q = K
	E = A
	F = k
	G = f
	H = l
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = ap
	d = aq
	L = ar
	o = au
	N = as
	p = at
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = w
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	i = aB
	goto g
h:
	aD = m.G0
	O = aD - 32
	m.G0 = O
	j = base.B2i32(c == 0)
	e = O
	goto i
j:
	if j != 0 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	if c&3 != 0 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		q = c
		E = d
		F = j
		G = o
		H = p
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = P & -2
	R = Q
	x = Q
	f = P
	goto k
l:
	y = R
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = base.B2i32(y == 17173520)
	if y == 17173520 {
		V = S
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if T != 0 {
		y = T
		goto F
	}
	I = S
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, x, 17173520)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = c
		s = d
		t = x
		u = f
		v = I
		w = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = aM * 9
	Z = 32
	if uint32(Z) < uint32(Y) {
		goto I
	}
	aa = Z
J:
	k = aa
	l = e + 24
	goto s
G:
	X = W
	goto H
I:
	aa = Y
	goto J
t:
	J = 1
	m.StepsLeft = b - 1
	Fn514(m, l, d, k, J)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == J {
		r = c
		s = d
		t = k
		u = f
		v = l
		w = J
		goto a
	}
	goto u
v:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	z = e + 8
	goto w
x:
	m.StepsLeft = b - 1
	aR = Fn511(m, z)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		r = c
		s = z
		t = k
		u = f
		v = l
		w = 2
		goto a
	}
	A = aR
	goto y
z:
	ab = 0
	aU = m.G1
	if aU == 2 {
		goto K
	}
	B = c
	ad = ab
L:
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	ae = ab
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	D = ad
P:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(ae == af) != 0 {
		goto Q
	}
	ag = B
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		r = c
		s = A
		t = k
		u = f
		v = l
		w = 3
		goto a
	}
	K = ai
	goto A
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	B = aZ
	ad = a0
	goto L
T:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	ai = 0
	goto c
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = a7
	goto N
O:
	a9 = m.G0
	C = a9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	D = C
	goto P
Q:
	m.StepsLeft = b - 1
	bb = Fn1341(m, 2, D)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto T
	}
	ag = bb
	goto R
S:
	m.G0 = D + 16
	ai = ag
	goto c
B:
	m.G0 = e + 32
	m.StepsLeft = b
	return K
C:
	m.StepsLeft = b - 1
	Fn2296(m, q, 16837345)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		r = q
		s = E
		t = F
		u = G
		v = H
		w = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var e, u, c, O, v, w, P, l, x, y, z, A, Q, B, R, S int32
	var C, h, i, D, E, T, n, b, F, d, U, j, V, k, G, o int32
	var p, q, H, I, W, X, r, J, K, Y, Z, aa, L, f, s, N int32
	var t, ab int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	c = u & 255
	if 0 <= u {
		goto e
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	if v < 0 {
		b = c
		goto a
	}
	w = e + 1
	if l2 == w {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(P|v<<8)+uint32(_consts[15]))))
	if l < 0 {
		goto g
	}
	z = e + 2
	if z != l2 {
		goto h
	}
	A = 1
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
	B = A - Q
	if B != 1 {
		h = B
		goto c
	}
	b = c
a:
	if uint32(b-41921) <= 25 {
		d = b | 32
		goto d
	}
	if uint32(b-42657) <= 23 {
		d = b + 32
		goto d
	}
	if uint32(b-42913) < 33 {
		goto j
	}
	F = b
k:
	d = F
d:
	if d&16711680 != 0 {
		goto l
	}
	j = 0
m:
	if d&65280 != 0 {
		goto n
	}
	k = j
o:
	*(*uint8)(unsafe.Add(a, uint32(k+l3))) = uint8(d)
	G = 1
	o = k + G
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	q = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))))
	if q < 0 {
		goto p
	}
	if k == 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(X|q<<8)+uint32(_consts[15]))))
	if r < 0 {
		goto r
	}
	if o == 2 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z|r<<8)+uint32(_consts[15]))))
	if aa == 255 {
		goto t
	}
	L = -1
u:
	f = L
b:
	if f != o {
		goto v
	}
	s = o
w:
	if s == -400 {
		goto x
	}
	N = s
y:
	t = N
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + ab
	m.StepsLeft = g
	return t
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(O)
	t = 1
	goto z
c:
	if h < 2 {
		b = c
		goto a
	}
	if uint32(l2) <= uint32(w) {
		b = c
		goto a
	}
	i = 0
	D = c
A:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	E = i + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	n = T | D<<8
	if h <= i+2 {
		b = n
		goto a
	}
	if uint32(E+2) < uint32(l2) {
		i = i + 1
		D = n
		goto A
	}
	b = n
	goto a
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R|l<<8)+uint32(_consts[15]))))
	if S == 255 {
		goto B
	}
	C = -1
C:
	h = C
	goto c
f:
	A = 0
	goto i
g:
	x = -1
	if l == x {
		goto D
	}
	y = x
E:
	h = y
	goto c
D:
	y = 2
	goto E
B:
	C = 3
	goto C
j:
	F = b + 48
	goto k
l:
	U = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(U)
	j = 1
	goto m
n:
	V = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j+l3))) = uint8(V)
	k = j + 1
	goto o
p:
	H = -1
	if q == H {
		goto F
	}
	I = H
G:
	f = I
	goto b
F:
	I = 1
	goto G
q:
	W = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[16])))
	f = 0 - W
	goto b
r:
	J = -1
	if r == J {
		goto H
	}
	K = J
I:
	f = K
	goto b
H:
	K = 2
	goto I
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[16])))
	f = 1 - Y
	goto b
t:
	L = 3
	goto u
v:
	s = -400
	goto w
x:
	N = G
	goto y
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, j, c int32
	var e, A, P, s, t, am, an, ao, ap, aq, ar, as, u, at, v, au int32
	var w, av, Q, R, B, S, C, D, aw, T, ax, ay, E, az, k, F int32
	var G, aA, U, x, f, aB, q, aC, aD, aE, g, aF, aG, V, W, H int32
	var aH, l, y, r, aI, aJ, X, aK, z, aL, aM, n, o, h, aN, aO int32
	var aP, Y, aQ, Z, aR, aS, I, J, K, L, N, O, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	j = l0
	c = l1
	e = l2
	A = p
	P = p
	s = p
	t = p
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	u = p
g:
	at = m.G1
	if at != 0 {
		goto h
	}
	v = base.B2i32(uint32(e) <= uint32(c))
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	C = A
	D = v
k:
	aw = m.G1
	T = 0
	if base.B2i32(aw == T)|base.B2i32(u == T) != 0 {
		goto l
	}
	E = j
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	k = E
	F = C
	G = D
c:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	x = F
	f = G
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	l = x
	y = s
	r = t
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	z = y
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	n = l
	o = z
	h = r
a:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(u == 2) != 0 {
		goto w
	}
	Y = k
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	Z = h
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = af
	c = al
	e = ag
	A = ah
	P = ai
	s = aj
	t = ak
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 28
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
	u = as
	goto g
h:
	v = P
	goto i
j:
	if v != 0 {
		k = j
		F = A
		G = v
		goto c
	}
	w = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Q = 0
	R = base.B2i32(av < Q)
	if R != Q {
		C = R
		D = w
		goto k
	}
	B = w + 1
	S = base.B2i32(B == e)
	if S == 0 {
		w = B
		goto B
	}
	k = j
	F = S
	G = B
	goto c
l:
	m.StepsLeft = b - 1
	ax = Fn5398(m, j, c, e)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		I = j
		J = C
		K = D
		L = s
		N = t
		O = 0
		goto b
	}
	E = ax
	goto m
n:
	m.StepsLeft = b
	return E
o:
	U = e - c
	x = base.B2i32(5 < uint32(U-3))
	f = U
	goto p
q:
	if x != 0 {
		n = x
		o = s
		h = t
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[18]))))
	g = aC + (f + aE)
	aF = base.B2i32(12 < uint32(g))
	if 12 < uint32(g) {
		n = g
		o = q
		h = aF
		goto a
	}
	aG = base.B2i32(int32(1)<<(uint(g)%32)&7584 == 0)
	if int32(1)<<(uint(g)%32)&7584 == 0 {
		n = g
		o = q
		h = aG
		goto a
	}
	V = g << 1
	W = V + 17176656
	H = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[19]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[20]))))
	if (aH^q)&223 != 0 {
		n = H
		o = q
		h = W
		goto a
	}
	l = H + 17176682
	y = c + f
	r = W
	goto r
s:
	m.StepsLeft = b - 1
	aJ = Fn5399(m, c, y, l, f)
	a = m.M
	b = m.StepsLeft
	X = 1
	aK = m.G1
	if aK == X {
		I = k
		J = l
		K = f
		L = y
		N = r
		O = X
		goto b
	}
	z = aJ
	goto t
u:
	if z != 0 {
		n = l
		o = z
		h = r
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	if aM == 0 {
		Z = r
		goto z
	}
	goto v
w:
	m.StepsLeft = b - 1
	aO = Fn5398(m, k, c, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		I = k
		J = n
		K = f
		L = o
		N = h
		O = 2
		goto b
	}
	Y = aO
	goto x
y:
	m.StepsLeft = b
	return Y
A:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	m.StepsLeft = b
	return aS
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, g, i, j, C, k, f, D, h, E, S, ay, az, aA, aB, aC int32
	var aD, aE, F, aF, s, aG, aH, T, U, G, aI, V, t, aJ, aK, aL int32
	var aM, aN, l, aO, aP, aQ, aR, aS, n, u, o, W, H, aT, aU, aV int32
	var aW, aX, aY, aZ, v, a0, a1, I, p, a2, X, a3, a4, w, a5, a6 int32
	var a7, q, x, a8, Y, a9, ba, Z, bb, J, bc, K, bd, be, aa, bf int32
	var bg, bh, bi, bj, L, N, O, P, bk, bl, bm, bn, bo, bp, r, bq int32
	var br, bs, bt, y, bu, bv, ab, bw, Q, R, z, bx, by, ac, bz, b int32
	var bA, ad, bB, bC, A, bD, bE, ae, af, ag, ah, bF, bG, bH, bI, bJ int32
	var bK, e, bL, bM, bN int32
	var ai, bO, bP, bQ, bR int64
	_ = bf
	B = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	g = l0
	i = l1
	j = l2
	C = l3
	k = l4
	f = l5
	D = l6
	h = l7
	E = B
	S = B
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	F = B
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	s = base.B2i32(k == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	G = s
l:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(F == V) != 0 {
		goto m
	}
n:
	y = G
a:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	Q = i
	R = E
	z = y
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	b = Q
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 40
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g = ao
	i = ap
	j = aq
	C = ar
	k = as
	f = at
	D = au
	h = av
	E = ax
	S = aw
	goto f
c:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ah
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 40
	m.StepsLeft = c
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	F = aE
	goto h
i:
	s = S
	goto j
k:
	if s != 0 {
		y = s
		goto a
	}
	aH = base.B2i32(f == 0)
	if f == 0 {
		y = aH
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = base.B2i32(T&32512 != 20224)
	if T&32512 != 20224 {
		y = U
		goto a
	}
	G = U
	goto l
m:
	t = 0
	aJ = m.G1
	if aJ == 2 {
		goto t
	}
	n = g
	u = 16831565
	o = t
	W = t
	H = t
u:
	aT = m.G1
	if aT == 2 {
		goto v
	}
	v = t
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	p = W
y:
	a2 = m.G1
	X = 0
	if base.B2i32(a2 == X)|base.B2i32(v == X) != 0 {
		goto z
	}
	w = u
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	q = o
	x = H
C:
	a8 = m.G1
	if q != 0 {
		goto D
	}
	Y = 1
E:
	if Y != 0 {
		goto F
	}
	K = q
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
I:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(v == 2) != 0 {
		goto J
	}
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
d:
	bt = m.G1
	if bt == 1 {
		ae = i
		af = E
		ag = G
		ah = 0
		goto c
	}
	goto n
t:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aO
	u = aS
	o = aP
	W = aQ
	H = aR
	goto u
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = O
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	goto d
v:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	v = aZ
	goto w
x:
	a1 = m.G0
	I = a1 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	p = I
	goto y
z:
	m.StepsLeft = c - 1
	a3 = Fn5722(m, u, o)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		L = u
		N = o
		O = H
		P = 0
		goto b
	}
	w = a3
	goto A
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+256))
	a7 = *(*int32)(unsafe.Add(a, _consts[21]))
	q = a7
	x = a6
	goto C
D:
	Y = a8
	goto E
F:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto M
	}
	J = q
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
P:
	K = J
	goto G
M:
	m.StepsLeft = c - 1
	ba = Fn6212(m, 16814199, 13)
	a = m.M
	c = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		L = w
		N = q
		O = x
		P = Z
		goto b
	}
	J = ba
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[21])) = J
	goto P
H:
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto I
J:
	aa = 1
	m.StepsLeft = c - 1
	bf = Fn6899(m, x, K, aa, p)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == aa {
		L = w
		N = K
		O = x
		P = 2
		goto b
	}
	goto K
L:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(n)+240)))
	bj = bi | 4096
	*(*uint16)(unsafe.Add(a, uint32(n)+240)) = uint16(bj)
	m.G0 = p + 16
	goto d
o:
	bv = base.B2i32(i == 150)
	if i == 150 {
		goto Q
	}
	ab = 36
R:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+204))
	Q = bv
	R = bw
	z = ab
	goto p
Q:
	ab = 40
	goto R
q:
	m.StepsLeft = c - 1
	by = Fn4142(m, R, z, 36)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		ae = Q
		af = R
		ag = z
		ah = ac
		goto c
	}
	b = by
	goto r
s:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z << 8 & 32512
	bO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = ad + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB&32767 | bC<<15
	if f == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	bQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bR
	A = f
T:
	if j != 0 {
		goto U
	}
V:
	m.StepsLeft = c
	return A
S:
	A = b
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bD&32767 | bE&-32768
	goto V
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, C, D, E, F, G, g, H, I, J, K, L, N, O, e, j int32
	var s, f, t, k, l, P, Q, R, S, T, U, V, i, W, v, X int32
	var Y, w, Z, aa, ab, n, ac, ad, ae, b, af, x, y, ag, ah, ai int32
	var o, aj, ak, al, c, am, z, an, ao, p, q, r, ap, aq, ar, as int32
	var at, au, h, av, aw, ax int32
	var A, ay, az, B, aA, aB int64
	u = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	e = l0
	j = l1
	s = l2
	f = l3
	t = l4
	k = l5
	l = u
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	i = u
e:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(i == v) != 0 {
		goto f
	}
g:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(i == 1) != 0 {
		goto h
	}
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	n = l
k:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 2) != 0 {
		goto l
	}
	b = n
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	o = f
o:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 3) != 0 {
		goto p
	}
	c = o
q:
	am = m.G1
	if am == 0 {
		goto r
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
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	N = *(*int32)(unsafe.Add(a, uint32(g)+24))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = H
	j = O
	s = I
	f = J
	t = K
	k = L
	l = N
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 28
	m.StepsLeft = d
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = V
	goto e
f:
	m.StepsLeft = d - 1
	Fn722(m, e, j)
	a = m.M
	d = m.StepsLeft
	X = m.G1
	if X == 1 {
		p = f
		q = l
		r = 0
		goto a
	}
	goto g
h:
	m.StepsLeft = d - 1
	Fn722(m, e, f)
	a = m.M
	d = m.StepsLeft
	w = 1
	Z = m.G1
	if Z == w {
		p = f
		q = l
		r = w
		goto a
	}
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+204))
	n = ab
	goto k
l:
	m.StepsLeft = d - 1
	ad = Fn4142(m, n, 43, 36)
	a = m.M
	d = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		p = f
		q = n
		r = 2
		goto a
	}
	b = ad
	goto m
n:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = A
	*(*int64)(unsafe.Add(a, uint32(b+12))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	ay = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = az
	x = *(*int32)(unsafe.Add(a, uint32(e)+208))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = x + y
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah&32767 | ag<<15
	ai = *(*int32)(unsafe.Add(a, uint32(e)+204))
	o = ai
	goto o
p:
	m.StepsLeft = d - 1
	ak = Fn4142(m, o, 37, 36)
	a = m.M
	d = m.StepsLeft
	al = m.G1
	if al == 1 {
		p = o
		q = b
		r = 3
		goto a
	}
	c = ak
	goto q
r:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = B
	*(*int64)(unsafe.Add(a, uint32(c+12))) = B
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9472
	aA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	z = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = z + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an&32767 | ao<<15
	m.StepsLeft = d
	return c
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aO, aP, aQ, aR, aS, C, aT, aU, aV, e, ae, af, aW, aX, aY int32
	var aZ, a0, a1, a2, ag, a3, a4, ah, ai, a5, aj, D, E, ak, g, a6 int32
	var al, f, q, r, s, F, am, G, an, a7, ao, ap, H, a8, aq, h int32
	var ar, as, at, au, t, I, a9, ba, bb, J, av, bc, K, aw, bd, ax int32
	var u, ay, v, L, be, bf, bg, N, az, bh, O, aA, bi, aB, w, i int32
	var P, x, Q, aC, R, aD, bj, aE, S, bk, aF, aG, aH, d, T, bl int32
	var aI, U, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, k, y, l int32
	var aJ, V, bw, bx, by, bz, bA, bB, bC, z, bD, bE, W, n, bF, aK int32
	var bG, bH, A, bI, bJ, bK, o, B, bL, aL, bM, bN, aM, bO, X, bP int32
	var Y, bQ, bR, aN, bS, bT, bU, bV, bW, Z, aa, ab, ac, bX, bY, bZ int32
	var b0, b1, b2, p, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ad int32
	var ce, cf, cg int32
	_ = bS
	c = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	e = l0
	ae = c
	af = c
k:
	aW = m.G1
	if aW == 2 {
		goto l
	}
	ag = c
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	D = ae
	E = c
	ak = c
	g = af
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	T = D
q:
	bl = m.G1
	aI = 0
	if base.B2i32(bl == aI)|base.B2i32(ag == aI) != 0 {
		goto r
	}
f:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e = aT
	ae = aU
	af = aV
	goto k
u:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = g
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	m.StepsLeft = b
	return
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ag = a2
	goto m
n:
	a4 = m.G0
	ah = a4 - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+128))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = aj
	E = a5
	ak = base.B2i32(aj == 0)
	g = ah
	goto o
p:
	if ak != 0 {
		i = E
		P = c
		goto g
	}
	al = D
	f = E
	q = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(r) < 2 {
		goto w
	}
	s = 0
	if uint32(f) < 2 {
		h = s
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F <= 0 {
		h = s
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	G = am
	an = F
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a7 == l1 {
		goto y
	}
	ao = an - 1
	if ao != 0 {
		G = G + 4
		an = ao
		goto x
	}
	h = s
b:
	ar = h | q&1
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r != 0 {
		al = r
		f = as
		q = ar
		goto v
	}
	i = as
	P = ar
g:
	x = 16816833
	if uint32(i) < 2 {
		d = x
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q <= 0 {
		d = x
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aC
	aD = Q
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if l1 == bj {
		goto A
	}
	aG = aD - 1
	if aG != 0 {
		R = R + 4
		aD = aG
		goto z
	}
	d = x
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	T = d
	goto q
h:
	if aH&1 == 0 {
		goto f
	}
	d = 16839001
	goto a
w:
	if r != 1 {
		i = f
		P = q
		goto g
	}
	at = 16816833
	au = *(*int32)(unsafe.Add(a, uint32(e)+236))
	t = 0
	if au == t {
		u = t
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(au+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I+86))))
	if a9&32 != 0 {
		goto B
	}
	J = I
C:
	av = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if av == 0 {
		u = t
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J+24)))
	K = bc
	aw = av
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if l1 != bd {
		goto E
	}
	u = 1
c:
	if u == 0 {
		d = at
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+236))
	v = 0
	if ay == v {
		w = v
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L+86))))
	if be&32 != 0 {
		goto F
	}
	N = L
G:
	az = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if az == 0 {
		w = v
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N+24)))
	O = bh
	aA = az
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 129 != bi {
		goto I
	}
	w = 1
d:
	if w != 0 {
		d = at
		goto a
	}
	aH = q
	goto h
y:
	ap = F
	H = am
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 == 129 {
		h = s
		goto b
	}
	aq = ap - 1
	if aq != 0 {
		ap = aq
		H = H + 4
		goto J
	}
	h = 1
	goto b
B:
	ba = *(*int32)(unsafe.Add(a, uint32(I+108)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	J = bb
	goto C
E:
	ax = aw - 1
	if ax != 0 {
		K = K + 4
		aw = ax
		goto D
	}
	u = t
	goto c
F:
	bf = *(*int32)(unsafe.Add(a, uint32(L+108)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	N = bg
	goto G
I:
	aB = aA - 1
	if aB != 0 {
		O = O + 4
		aA = aB
		goto H
	}
	w = v
	goto d
A:
	aE = Q
	S = aC
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if bk == 129 {
		d = x
		goto a
	}
	aF = aE - 1
	if aF != 0 {
		aE = aF
		S = S + 4
		goto K
	}
	aH = P
	goto h
r:
	U = 0
	bm = m.G1
	if bm == 2 {
		goto L
	}
	k = e
	y = T
	l = g
	aJ = U
	V = U
M:
	bw = m.G1
	if bw == 2 {
		goto N
	}
	z = U
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	n = aJ
Q:
	bF = m.G1
	aK = 0
	if base.B2i32(bF == aK)|base.B2i32(z == aK) != 0 {
		goto R
	}
	A = y
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	o = l
	B = V
U:
	bL = m.G1
	if o != 0 {
		goto V
	}
	aL = 1
W:
	if aL != 0 {
		goto X
	}
	Y = o
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(z == 2) != 0 {
		goto ab
	}
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
i:
	b6 = m.G1
	if b6 == 1 {
		goto u
	}
	goto f
L:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = br
	y = bv
	l = bs
	aJ = bt
	V = bu
	goto M
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ac
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	goto i
N:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	z = bC
	goto O
P:
	bE = m.G0
	W = bE - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	n = W
	goto Q
R:
	m.StepsLeft = b - 1
	bG = Fn5722(m, y, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Z = y
		aa = l
		ab = V
		ac = 0
		goto e
	}
	A = bG
	goto S
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+256))
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	o = bK
	B = bJ
	goto U
V:
	aL = bL
	goto W
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(z == 1) != 0 {
		goto ae
	}
	X = o
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
ah:
	Y = X
	goto Y
ae:
	m.StepsLeft = b - 1
	bN = Fn6212(m, 16814199, 13)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bO = m.G1
	if bO == aM {
		Z = A
		aa = o
		ab = B
		ac = aM
		goto e
	}
	X = bN
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[21])) = X
	goto ah
Z:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto aa
ab:
	aN = 1
	m.StepsLeft = b - 1
	bS = Fn6899(m, B, Y, aN, n)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aN {
		Z = A
		aa = Y
		ab = B
		ac = 2
		goto e
	}
	goto ac
ad:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+240)))
	bW = bV | 4096
	*(*uint16)(unsafe.Add(a, uint32(k)+240)) = uint16(bW)
	m.G0 = n + 16
	goto i
s:
	m.G0 = g + 16
	goto t
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, P, Q, R, S, T, j, U, V, W, X, Y, e, f, g, n int32
	var v, Z, aa, ab, ac, ad, ae, af, q, ag, w, ah, r, d, ai, x int32
	var aj, y, z, A, s, ak, al, am, an, B, ao, ap, t, aq, h, ar int32
	var C, D, as, b, E, o, at, F, u, au, av, aw, G, ax, ay, az int32
	var H, aA, I, i, p, aB, aC, J, aD, K, aE, L, N, O, aF, aG int32
	var aH, aI, aJ, aK, k, aL, aM, aN int32
	var aO int64
	l = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	e = l0
	f = l1
	g = l2
	n = l3
	v = l
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	q = l
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	r = l
	d = v
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	A = r
	s = l
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
n:
	an = m.G1
	B = 0
	if base.B2i32(an == B)|base.B2i32(q == B) != 0 {
		goto o
	}
	t = e
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	h = t
a:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	i = h
	p = g
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	K = i
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = U
	f = V
	g = W
	n = X
	v = Y
	goto f
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = O
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	m.StepsLeft = c
	return 0
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = af
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	r = base.B2i32(ah&32512 != 11008)
	d = w
	goto j
k:
	if r != 0 {
		i = e
		p = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if x != 0 {
		goto v
	}
	y = d
w:
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	A = base.B2i32(z == 0)
	s = z
	goto l
v:
	aj = *(*int32)(unsafe.Add(a, uint32(x)+28))
	y = aj
	goto w
m:
	if A != 0 {
		h = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&32512 != 11520 {
		h = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if am != 0 {
		h = e
		goto a
	}
	goto n
o:
	m.StepsLeft = c - 1
	ao = Fn815(m, e, f, g, n)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		L = e
		N = g
		O = 0
		goto c
	}
	t = ao
	goto p
q:
	m.StepsLeft = c
	return t
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C&32512 == 19968 {
		goto x
	}
	b = f
	E = C
y:
	if E&32512 != 11008 {
		i = h
		p = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o != 0 {
		goto z
	}
	F = b
A:
	u = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if u == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au&32512 != 11520 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if av == 0 {
		i = h
		p = b
		goto b
	}
d:
	if o != 0 {
		goto B
	}
	G = b
C:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax + ay
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = d
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if H != 0 {
		goto D
	}
	I = d
E:
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aO
	m.StepsLeft = c
	return b
x:
	D = *(*int32)(unsafe.Add(a, uint32(f)+24))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	b = D
	E = as
	goto y
z:
	at = *(*int32)(unsafe.Add(a, uint32(o)+28))
	F = at
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+28))
	G = aw
	goto C
D:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+28))
	I = aA
	goto E
s:
	m.StepsLeft = c - 1
	aC = Fn815(m, i, f, d, n)
	a = m.M
	c = m.StepsLeft
	J = 1
	aD = m.G1
	if aD == J {
		L = i
		N = p
		O = J
		goto c
	}
	K = aC
	goto t
u:
	m.StepsLeft = c
	return K
}
func Fn779(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, K, L, N, O, r, P, Q, R, S, f, w, A, s, T int32
	var U, V, W, X, Y, Z, d, aa, ab, ac, l, ad, B, ae, af, c int32
	var ag, ah, ai, C, aj, n, ak, D, al, o, am, an, ao, e, ap, aq int32
	var ar, as, x, at, y, E, t, p, u, au, F, av, aw, ax, g, ay int32
	var az, aA, aB, z, aC, G, H, I, aD, aE, h, i, j, k, aF, aG int32
	var aH, aI, aJ, aK, v, aL, aM, aN int32
	q = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	f = l0
	w = q
	A = q
	s = q
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	d = q
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	l = A
g:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(d == B) != 0 {
		goto h
	}
	c = w
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
	n = s
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = l
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 2) != 0 {
		goto p
	}
	e = c
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
	x = n
u:
	at = m.G1
	if at == 0 {
		goto v
	}
	t = e
	p = o
	u = x
w:
	au = m.G1
	if t != 0 {
		goto x
	}
	F = 1
y:
	if F != 0 {
		goto z
	}
	I = p
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)+12))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = P
	w = S
	A = Q
	s = R
	goto c
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	m.StepsLeft = b
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = Z
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto g
h:
	m.StepsLeft = b - 1
	ae = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		h = w
		i = l
		j = s
		k = 0
		goto a
	}
	c = ae
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 34359738368
	goto k
l:
	m.StepsLeft = b - 1
	ai = Fn2812(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	C = 1
	aj = m.G1
	if aj == C {
		h = c
		i = l
		j = s
		k = C
		goto a
	}
	n = ai
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	D = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = al
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = c
		i = o
		j = n
		k = 2
		goto a
	}
	e = an
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 34359738368
	goto s
t:
	m.StepsLeft = b - 1
	ar = Fn2812(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		h = e
		i = o
		j = n
		k = 3
		goto a
	}
	x = ar
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	E = *(*int32)(unsafe.Add(a, uint32(y)+8))
	t = base.B2i32(E == 0)
	p = y
	u = E
	goto w
x:
	F = au
	goto y
z:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	g = t
D:
	ay = m.G1
	if ay == 0 {
		goto E
	}
F:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
	z = p
H:
	aC = m.G1
	if aC == 0 {
		goto I
	}
	H = z
J:
	I = H
	goto A
C:
	m.StepsLeft = b - 1
	aw = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		h = t
		i = p
		j = u
		k = 4
		goto a
	}
	g = aw
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 34359738368
	goto F
G:
	m.StepsLeft = b - 1
	aA = Fn2812(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		h = g
		i = p
		j = u
		k = 5
		goto a
	}
	z = aA
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	G = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	H = G
	goto J
B:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b
	return aE
}
func Fn848(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak, b, I, C, J int32
	var p, al, am, an, ao, ap, aq, ar, l, as, at, K, au, q, n, av int32
	var L, N, aw, ax, ay, az, aA, r, aB, aC, aD, aE, s, D, E, O int32
	var aF, aG, aH, aI, aJ, aK, aL, P, aM, aN, F, aO, Q, aP, aQ, R int32
	var aR, aS, aT, aU, aV, aW, aX, t, aY, aZ, a0, S, a1, G, a2, a3 int32
	var a4, u, v, a5, H, a6, a7, T, a8, U, a9, V, ba, f, d, w int32
	var bb, bc, W, bd, be, bf, bg, bh, x, bi, bj, X, e, bk, g, bl int32
	var bm, bn, Y, h, i, bo, Z, bp, bq, aa, br, y, z, A, B, bs int32
	var bt, bu, bv, bw, bx, o, by, bz, bA int32
	j = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	b = l0
	I = j
	C = j
	J = j
	p = j
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	l = j
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	q = I
	n = J
i:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(l == L) != 0 {
		goto j
	}
	G = q
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	u = G
	v = C
m:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	T = u
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	f = T
	d = v
	w = p
q:
	bb = m.G1
	if bb != 0 {
		goto r
	}
	if w != 0 {
		h = f
		i = d
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bc != 95 {
		h = f
		i = d
		goto a
	}
	W = d & 64
s:
	bd = m.G1
	if W|bd == 0 {
		goto t
	}
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	x = f
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	X = x
y:
	e = X
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	Y = d
B:
	h = e
	i = Y
a:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aa = b
D:
	br = m.G1
	if br == 0 {
		goto E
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
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = ag
	I = ak
	C = ah
	J = ai
	p = aj
	goto e
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = A
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	m.StepsLeft = c
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto g
h:
	at = m.G0
	K = at - 16
	m.G0 = K
	au = *(*int32)(unsafe.Add(a, uint32(b)+156))
	q = au
	n = K
	goto i
j:
	N = 0
	aw = m.G1
	if aw == 2 {
		goto F
	}
	s = 16797734
	D = 30
	E = q
	O = N
G:
	aF = m.G1
	if aF == 2 {
		goto H
	}
	P = N
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	F = O
K:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(P == Q) != 0 {
		goto L
	}
	R = s
M:
	aR = m.G1
	if aR == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		y = q
		z = C
		A = p
		B = 0
		goto b
	}
	G = S
	goto k
F:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aB
	D = aC
	E = aD
	O = aE
	goto G
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	S = 0
	goto c
H:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, _consts[22]))
	F = aN
	goto K
L:
	m.StepsLeft = c - 1
	aP = Fn5801(m, F, s, D, E)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto O
	}
	R = aP
	goto M
N:
	S = R
	goto c
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	a4 = *(*int32)(unsafe.Add(a, _consts[23]))
	u = a4
	v = a3
	goto m
n:
	H = 1
	m.StepsLeft = c - 1
	a6 = Fn6899(m, v, u, H, n)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == H {
		y = u
		z = v
		A = p
		B = H
		goto b
	}
	T = a6
	goto o
p:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	a9 = U | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(a9)
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = V
	d = U
	w = base.B2i32(uint32(ba) <= uint32(V))
	goto q
r:
	W = d
	goto s
t:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(be) < 2 {
		e = f
		goto z
	}
	goto u
v:
	m.StepsLeft = c - 1
	bg = Fn824(m, b)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		y = f
		z = d
		A = w
		B = 2
		goto b
	}
	x = bg
	goto w
x:
	if x != 0 {
		h = x
		i = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = bj
	goto y
A:
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bl != 13 {
		h = e
		i = g
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bm) <= uint32(g) {
		h = e
		i = g
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bn != 10 {
		h = e
		i = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 2
	Y = g
	goto B
C:
	Z = 0
	m.StepsLeft = c - 1
	bp = Fn850(m, b, 314, Z, 10, Z)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		y = h
		z = i
		A = w
		B = 3
		goto b
	}
	aa = bp
	goto D
E:
	m.G0 = n + 16
	m.StepsLeft = c
	return aa
}
func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, j, c int32
	var e, A, P, s, t, am, an, ao, ap, aq, ar, as, u, at, v, au int32
	var w, av, Q, R, B, S, C, D, aw, T, ax, ay, E, az, k, F int32
	var G, aA, U, x, f, aB, q, aC, aD, aE, g, aF, aG, V, W, H int32
	var aH, l, y, r, aI, aJ, X, aK, z, aL, aM, n, o, h, aN, aO int32
	var aP, Y, aQ, Z, aR, aS, I, J, K, L, N, O, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	j = l0
	c = l1
	e = l2
	A = p
	P = p
	s = p
	t = p
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	u = p
g:
	at = m.G1
	if at != 0 {
		goto h
	}
	v = base.B2i32(uint32(e) <= uint32(c))
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	C = A
	D = v
k:
	aw = m.G1
	T = 0
	if base.B2i32(aw == T)|base.B2i32(u == T) != 0 {
		goto l
	}
	E = j
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	k = E
	F = C
	G = D
c:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	x = F
	f = G
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	l = x
	y = s
	r = t
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	z = y
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	n = l
	o = z
	h = r
a:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(u == 2) != 0 {
		goto w
	}
	Y = k
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	Z = h
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = af
	c = al
	e = ag
	A = ah
	P = ai
	s = aj
	t = ak
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 28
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
	u = as
	goto g
h:
	v = P
	goto i
j:
	if v != 0 {
		k = j
		F = A
		G = v
		goto c
	}
	w = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Q = 0
	R = base.B2i32(av < Q)
	if R != Q {
		C = R
		D = w
		goto k
	}
	B = w + 1
	S = base.B2i32(B == e)
	if S == 0 {
		w = B
		goto B
	}
	k = j
	F = S
	G = B
	goto c
l:
	m.StepsLeft = b - 1
	ax = Fn5398(m, j, c, e)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		I = j
		J = C
		K = D
		L = s
		N = t
		O = 0
		goto b
	}
	E = ax
	goto m
n:
	m.StepsLeft = b
	return E
o:
	U = e - c
	x = base.B2i32(5 < uint32(U-3))
	f = U
	goto p
q:
	if x != 0 {
		n = x
		o = s
		h = t
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[24]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[24]))))
	g = aC + (f + aE)
	aF = base.B2i32(12 < uint32(g))
	if 12 < uint32(g) {
		n = g
		o = q
		h = aF
		goto a
	}
	aG = base.B2i32(int32(1)<<(uint(g)%32)&7584 == 0)
	if int32(1)<<(uint(g)%32)&7584 == 0 {
		n = g
		o = q
		h = aG
		goto a
	}
	V = g << 1
	W = V + 17277296
	H = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[25]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[26]))))
	if (aH^q)&223 != 0 {
		n = H
		o = q
		h = W
		goto a
	}
	l = H + 17277322
	y = c + f
	r = W
	goto r
s:
	m.StepsLeft = b - 1
	aJ = Fn5399(m, c, y, l, f)
	a = m.M
	b = m.StepsLeft
	X = 1
	aK = m.G1
	if aK == X {
		I = k
		J = l
		K = f
		L = y
		N = r
		O = X
		goto b
	}
	z = aJ
	goto t
u:
	if z != 0 {
		n = l
		o = z
		h = r
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	if aM == 0 {
		Z = r
		goto z
	}
	goto v
w:
	m.StepsLeft = b - 1
	aO = Fn5398(m, k, c, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		I = k
		J = n
		K = f
		L = o
		N = h
		O = 2
		goto b
	}
	Y = aO
	goto x
y:
	m.StepsLeft = b
	return Y
A:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	m.StepsLeft = b
	return aS
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, j, c int32
	var e, A, P, s, t, am, an, ao, ap, aq, ar, as, u, at, v, au int32
	var w, av, Q, R, B, S, C, D, aw, T, ax, ay, E, az, k, F int32
	var G, aA, U, x, f, aB, q, aC, aD, aE, g, aF, aG, V, W, H int32
	var aH, l, y, r, aI, aJ, X, aK, z, aL, aM, n, o, h, aN, aO int32
	var aP, Y, aQ, Z, aR, aS, I, J, K, L, N, O, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	j = l0
	c = l1
	e = l2
	A = p
	P = p
	s = p
	t = p
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	u = p
g:
	at = m.G1
	if at != 0 {
		goto h
	}
	v = base.B2i32(uint32(e) <= uint32(c))
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	C = A
	D = v
k:
	aw = m.G1
	T = 0
	if base.B2i32(aw == T)|base.B2i32(u == T) != 0 {
		goto l
	}
	E = j
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	k = E
	F = C
	G = D
c:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	x = F
	f = G
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	l = x
	y = s
	r = t
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	z = y
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	n = l
	o = z
	h = r
a:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(u == 2) != 0 {
		goto w
	}
	Y = k
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	Z = h
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = af
	c = al
	e = ag
	A = ah
	P = ai
	s = aj
	t = ak
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 28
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
	u = as
	goto g
h:
	v = P
	goto i
j:
	if v != 0 {
		k = j
		F = A
		G = v
		goto c
	}
	w = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Q = 0
	R = base.B2i32(av < Q)
	if R != Q {
		C = R
		D = w
		goto k
	}
	B = w + 1
	S = base.B2i32(B == e)
	if S == 0 {
		w = B
		goto B
	}
	k = j
	F = S
	G = B
	goto c
l:
	m.StepsLeft = b - 1
	ax = Fn5398(m, j, c, e)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		I = j
		J = C
		K = D
		L = s
		N = t
		O = 0
		goto b
	}
	E = ax
	goto m
n:
	m.StepsLeft = b
	return E
o:
	U = e - c
	x = base.B2i32(5 < uint32(U-3))
	f = U
	goto p
q:
	if x != 0 {
		n = x
		o = s
		h = t
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[27]))))
	g = aC + (f + aE)
	aF = base.B2i32(12 < uint32(g))
	if 12 < uint32(g) {
		n = g
		o = q
		h = aF
		goto a
	}
	aG = base.B2i32(int32(1)<<(uint(g)%32)&7584 == 0)
	if int32(1)<<(uint(g)%32)&7584 == 0 {
		n = g
		o = q
		h = aG
		goto a
	}
	V = g << 1
	W = V + 17873872
	H = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[28]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[29]))))
	if (aH^q)&223 != 0 {
		n = H
		o = q
		h = W
		goto a
	}
	l = H + 17873898
	y = c + f
	r = W
	goto r
s:
	m.StepsLeft = b - 1
	aJ = Fn5399(m, c, y, l, f)
	a = m.M
	b = m.StepsLeft
	X = 1
	aK = m.G1
	if aK == X {
		I = k
		J = l
		K = f
		L = y
		N = r
		O = X
		goto b
	}
	z = aJ
	goto t
u:
	if z != 0 {
		n = l
		o = z
		h = r
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	if aM == 0 {
		Z = r
		goto z
	}
	goto v
w:
	m.StepsLeft = b - 1
	aO = Fn5398(m, k, c, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		I = k
		J = n
		K = f
		L = o
		N = h
		O = 2
		goto b
	}
	Y = aO
	goto x
y:
	m.StepsLeft = b
	return Y
A:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	m.StepsLeft = b
	return aS
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, j, k int32
	var d, y, z, A, r, ad, ae, af, ag, ah, ai, aj, B, ak, C, al int32
	var b, l, am, D, an, ao, ap, s, n, t, o, aq, E, F, ar, as int32
	var p, at, u, G, au, H, av, I, g, J, aw, K, v, h, q, ax int32
	var ay, w, az, L, N, O, P, Q, x, aA, aB, aC, aD, aE, aF, aG int32
	var f, aH, aI, aJ int32
	i = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	j = l0
	k = l1
	d = l2
	y = i
	z = i
	A = i
	r = i
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	B = i
e:
	ak = m.G1
	if ak == 0 {
		goto f
	}
	b = y
	l = z
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	s = j
	n = l
	t = A
	o = r
i:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(B == E) != 0 {
		goto j
	}
	p = n
k:
	at = m.G1
	if at == 0 {
		goto l
	}
m:
	u = p
	G = o
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	Q = G
p:
	x = Q
a:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = W
	k = ac
	d = X
	y = Y
	z = Z
	A = aa
	r = ab
	goto c
r:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 28
	m.StepsLeft = c
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	B = aj
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(j)+28))
	al = *(*int32)(unsafe.Add(a, uint32(C)+56))
	b = C
	l = al
	goto g
h:
	if l != 0 {
		u = l
		G = r
		goto n
	}
	D = 1
	an = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+32))
	s = ap
	n = an
	t = D << (uint(ao) % 32)
	o = D
	goto i
j:
	F = 1
	m.StepsLeft = c - 1
	ar = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, n, t, F)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == F {
		goto r
	}
	p = ar
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p == 0 {
		x = o
		goto a
	}
	goto m
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto s
	}
	g = H
t:
	if uint32(g) <= uint32(d) {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = g - K
	if uint32(v) < uint32(d) {
		goto v
	}
	h = d
w:
	if h != 0 {
		goto x
	}
y:
	if uint32(v) < uint32(d) {
		goto z
	}
	w = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = h + az
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L != N {
		goto A
	}
	O = w
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(N) <= uint32(P) {
		x = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + h
	Q = w
	goto p
s:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = int32(1) << (uint(av) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	g = I
	goto t
u:
	if g != 0 {
		goto C
	}
D:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	m.StepsLeft = c
	return J
C:
	base.MemoryCopy(m, u, k-g, g)
	goto D
v:
	h = v
	goto w
x:
	base.MemoryCopy(m, u+K, k-d, h)
	goto y
z:
	q = d - h
	if q != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	m.StepsLeft = c
	return 0
E:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, ax, k-q, q)
	goto F
A:
	O = L
	goto B
q:
	m.StepsLeft = c
	return x
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, av, aw, ax, ay, j, az, aA, aB, aC, H, e, d, c, aD, aE int32
	var aF, aG, aH, aI, aJ, h, aK, k, aL, aM, I, aN, aO, aP, aQ, aR int32
	var aS, aT, l, aU, aV, aW, aX, aY, aZ, a0, a1, J, K, a2, a3, L int32
	var a4, a5, a6, a7, a8, a9, N, ba, bb, bc, bd, be, O, bf, P, f int32
	var bg, n, bh, bi, bj, bk, bl, bm, bn, bo, bp, o, bq, br, bs, bt int32
	var bu, bv, bw, bx, Q, R, by, bz, S, bA, bB, bC, bD, bE, bF, T int32
	var bG, bH, bI, bJ, bK, U, V, bL, W, i, bM, p, bN, bO, bP, bQ int32
	var X, A, bR, Y, Z, aa, B, bS, ab, ac, C, ad, ae, D, af, q int32
	var ag, r, ah, ai, E, F, bT, aj, bU, bV, bW, bX, bY, ak, bZ, b0 int32
	var s, al, b1, b2, b3, b4, b5, b6, b7, am, b8, b9, t, ca, an, G int32
	var cb, cc, g, cd, ao, ce, ap, cf, cg, ch, ci, cj, ck, aq, cl, cm int32
	var cn, ar, co, as, cp, u, v, w, x, y, cq, cr, cs, ct, cu, cv int32
	var z, cw, cx, cy int32
	var at, cz int64
	au = m.G1
	if au == 2 {
		goto e
	}
	H = l0
	e = l1
	d = l2
	c = l3
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	h = 0
h:
	aK = m.G1
	if aK != 0 {
		goto i
	}
	k = base.B2i32(e&1 == 0)
j:
	aL = m.G1
	if k|aL != 0 {
		goto k
	}
	f = e >> 1
l:
	bg = m.G1
	if bg != 0 {
		goto m
	}
	n = base.B2i32(d&1 == 0)
n:
	bh = m.G1
	if n|bh != 0 {
		goto o
	}
	i = d >> 1
p:
	bM = m.G1
	if bM != 0 {
		goto q
	}
	p = base.B2i32(c&1 == 0)
r:
	bN = m.G1
	if p|bN != 0 {
		goto s
	}
	A = c >> 1
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	E = p
	F = f
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	as = E
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	H = az
	e = aA
	d = aB
	c = aC
	goto f
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = y
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h = aJ
	goto h
i:
	k = H
	goto j
k:
	aM = m.G1
	I = 0
	if base.B2i32(aM == I)|base.B2i32(h == I) != 0 {
		goto z
	}
	P = e
A:
	f = P
	goto l
z:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	l = e
C:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto D
	}
	J = 0
E:
	if base.B2i32(aU == 0)|base.B2i32(J == 0) != 0 {
		goto F
	}
	L = l
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bf = m.G1
	if bf == 1 {
		u = k
		v = e
		w = d
		x = c
		y = 0
		goto a
	}
	P = O
	goto A
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto C
I:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = K
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + N
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + N
	O = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	J = a1
	goto E
F:
	K = 0
	m.StepsLeft = b - 1
	a2 = Fn4200(m, l, K)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto I
	}
	L = a2
	goto G
H:
	O = L
	goto b
m:
	n = k
	goto n
o:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 1) != 0 {
		goto J
	}
	W = d
K:
	i = W
	goto p
J:
	bj = m.G1
	if bj == 2 {
		goto L
	}
	o = d
M:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto N
	}
	Q = 0
O:
	if base.B2i32(bq == 0)|base.B2i32(Q == 0) != 0 {
		goto P
	}
	S = o
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	bL = m.G1
	if bL == V {
		u = n
		v = f
		w = d
		x = c
		y = V
		goto a
	}
	W = U
	goto K
L:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	o = bp
	goto M
S:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = R
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + T
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = o
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + T
	U = 0
	goto c
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = bx
	goto O
P:
	R = 0
	m.StepsLeft = b - 1
	by = Fn4200(m, o, R)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto S
	}
	S = by
	goto Q
R:
	U = S
	goto c
q:
	p = n
	goto r
s:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 2) != 0 {
		goto T
	}
	X = c
U:
	A = X
	goto t
T:
	m.StepsLeft = b - 1
	bP = Fn4175(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		u = p
		v = f
		w = i
		x = c
		y = 2
		goto a
	}
	X = bP
	goto U
u:
	at = base.I64_extend_i32_s(A)
	if at < 0 {
		goto V
	}
	Y = 16
	cz = base.I64_rem_u_s(at, int64(65521))
	Z = base.I32_wrap_i64(cz)
	aa = f & 65535
	B = 65521
	bS = base.I32_rem_u_s(aa*Z, B)
	ab = int32(uint32(f)>>(uint(Y)%32)) + int32(uint32(i)>>(uint(Y)%32)) - Z + bS
	ac = ab + B
	if 131041 < uint32(ac) {
		goto W
	}
	C = ac
X:
	ad = C << 16
	if 65520 < uint32(C) {
		goto Y
	}
	ae = ad
Z:
	D = 65520
	af = aa + i&65535
	if uint32(af+D) <= uint32(D) {
		goto aa
	}
	q = af - 1
ab:
	if 65520 < uint32(q) {
		goto ac
	}
	ag = q
ad:
	r = ae | ag
ae:
	ah = base.B2i32(1073741823 < uint32(r))
	if ah == 0 {
		goto af
	}
	E = ah
	F = r
	goto v
V:
	r = -1
	goto ae
W:
	C = ab - B
	goto X
Y:
	ae = ad + 983040
	goto Z
aa:
	q = D
	goto ab
ac:
	ag = q - 65521
	goto ad
af:
	ai = 1
	m.StepsLeft = b
	return r<<(uint(ai)%32) | ai
w:
	aj = 0
	bU = m.G1
	if bU == 2 {
		goto ag
	}
	s = F
	al = aj
ah:
	b1 = m.G1
	if b1 == 2 {
		goto ai
	}
	am = aj
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	t = al
al:
	ca = m.G1
	an = 0
	if base.B2i32(ca == an)|base.B2i32(am == an) != 0 {
		goto am
	}
	g = t
an:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	co = m.G1
	if co == 1 {
		u = E
		v = F
		w = i
		x = A
		y = 3
		goto a
	}
	as = ar
	goto x
ag:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = bZ
	al = b0
	goto ah
ap:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = t
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	ar = 0
	goto d
ai:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	am = b7
	goto aj
ak:
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	t = b9
	goto al
am:
	G = 1
	m.StepsLeft = b - 1
	cb = Fn1529(m, t, G, G)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == G {
		goto ap
	}
	g = cb
	goto an
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao&16384 != 0 {
		goto aq
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = s
	ap = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ap
	ar = g
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(g))) = ao&-16744449 | 32768
	ap = s
	goto ar
y:
	m.StepsLeft = b
	return as
}
func Fn1284(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, t, aq, ar, as, at, c, V, j, k, au int32
	var av, aw, ax, ay, az, aA, h, aB, i, aC, aD, W, X, u, H, f int32
	var aE, v, I, J, aF, Y, aG, aH, K, aI, Z, aJ, L, aK, d, w int32
	var aL, aM, aN, g, e, aO, aa, aP, aQ, aR, x, aS, N, aT, aU, aV int32
	var aW, aX, y, aY, aZ, a0, a1, O, z, ab, ac, a2, a3, a4, a5, a6 int32
	var a7, a8, ad, a9, ba, P, ae, Q, R, bb, af, ag, bc, bd, ah, be int32
	var bf, bg, bh, bi, bj, bk, A, bl, bm, bn, ai, bo, B, bp, bq, br int32
	var C, bs, aj, bt, bu, ak, S, T, U, bv, l, D, E, F, bw, bx int32
	var by, n, o, p, q, r, bz, bA, bB, bC, bD, bE, G, bF, bG, bH int32
	s = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	c = l0
	V = s
	j = s
	k = s
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	h = s
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = i
	H = j
	f = k
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	J = H
n:
	aF = m.G1
	Y = 0
	if base.B2i32(aF == Y)|base.B2i32(h == Y) != 0 {
		goto o
	}
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	K = J
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	d = c
	w = u
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	g = w
	e = K
v:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	x = d
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	B = x
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	C = B
D:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ak = C
F:
	S = ak
	T = g
	U = e
c:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	l = S
	D = T
	E = U
	F = f
b:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aq
	V = at
	j = ar
	k = as
	goto f
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = r
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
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
	i = V
	goto j
k:
	if i != 0 {
		l = c
		D = i
		E = j
		F = k
		goto b
	}
	if c&3 != 0 {
		l = c
		D = i
		E = j
		F = k
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		l = c
		D = i
		E = j
		F = k
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	u = X
	H = X
	f = W
	goto l
m:
	v = H
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 17885072 {
		K = v
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if I != 0 {
		v = I
		goto K
	}
	J = I
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, u, 17885072)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		n = c
		o = u
		p = J
		q = f
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = c + 20
	if f&1 == 0 {
		goto L
	}
	L = Z
M:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d = L
	w = base.B2i32(aK&1 == 0)
	goto t
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	L = aJ
	goto M
u:
	if w != 0 {
		S = d
		T = w
		U = K
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+128))
	g = aN
	e = aM
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		n = d
		o = g
		p = e
		q = f
		r = aa
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 2
	aR = *(*int32)(unsafe.Add(a, _consts[30]))
	x = aR
	goto z
A:
	N = 0
	aT = m.G1
	if aT == 2 {
		goto N
	}
	O = e
	z = x
	ab = N
	ac = N
O:
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	ad = N
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	Q = ab
	R = ac
S:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(ad == af) != 0 {
		goto T
	}
	ah = z
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bo = m.G1
	if bo == 1 {
		n = x
		o = g
		p = e
		q = f
		r = 2
		goto a
	}
	B = ai
	goto B
N:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	O = aY
	z = aZ
	ab = a1
	ac = a0
	goto O
W:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ag
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = O
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	ai = 0
	goto d
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ad = a8
	goto Q
R:
	ba = m.G0
	P = ba - 16
	m.G0 = P
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ae
	Q = ae
	R = P
	goto S
T:
	ag = 0
	m.StepsLeft = b - 1
	bc = Fn6909(m, Q, O, z, ag)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto W
	}
	ah = bc
	goto U
V:
	m.G0 = R + 16
	ai = ah
	goto d
C:
	bq = base.B2i32(B == 0)
	if B == 0 {
		S = bq
		T = g
		U = e
		goto c
	}
	br = *(*int32)(unsafe.Add(a, _consts[30]))
	C = br
	goto D
E:
	aj = 0
	m.StepsLeft = b - 1
	bt = Fn6899(m, e, C, aj, aj)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = C
		o = g
		p = e
		q = f
		r = 3
		goto a
	}
	ak = bt
	goto F
G:
	m.StepsLeft = b
	return 2
H:
	m.StepsLeft = b - 1
	Fn2296(m, l, 16860675)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = l
		o = D
		p = E
		q = F
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, i, d, K int32
	var t, am, an, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ao, c, w int32
	var bh, bi, f, bj, ap, bk, bl, j, bm, x, bn, bo, aq, bp, g, bq int32
	var br, bs, ar, L, as, bt, bu, y, bv, at, bw, N, bx, by, bz, bA int32
	var bB, k, bC, bD, bE, bF, bG, bH, O, P, Q, z, au, av, bI, bJ int32
	var bK, bL, bM, bN, bO, aw, bP, bQ, R, ax, S, T, bR, ay, bS, bT int32
	var az, bU, bV, bW, bX, bY, bZ, b0, l, b1, b2, b3, aA, b4, aB, U int32
	var b5, A, V, W, X, b6, aC, b7, b8, aD, B, Y, Z, b9, ca, C int32
	var cb, D, cc, cd, ce, cf, cg, E, ch, ci, cj, ck, F, aa, aE, ab int32
	var cl, cm, cn, co, cp, cq, cr, ac, cs, ct, aF, G, cu, aG, cv, cw int32
	var H, cx, ad, cy, ae, cz, cA, af, ag, ah, cB, cC, aH, cD, cE, cF int32
	var aI, aJ, aK, aL, cG, cH, cI, cJ, cK, cL, I, cM, cN, cO, aM, cP int32
	var aN, cQ, cR, ai, cS, aj, cT, cU, cV, cW, cX, aO, cY, cZ, u, aP int32
	var c0, c1, c2, c3, c4, c5, c6, ak, c7, c8, aQ, v, aR, c9, da, aS int32
	var db, dc, dd, de, al, df, aT, dg, dh, aU, aV, di, dj, dk, dl, dm int32
	var dn, aW, do, dp, dq, dr, ds, n, o, p, q, r, dt, du, dv, dw int32
	var dx, dy, s, dz, dA, dB int32
	_ = cC
	J = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	i = l0
	d = l1
	K = l2
	t = l3
	am = J
	an = J
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	e = J
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	c = am
	w = an
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	f = w
n:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(e == ap) != 0 {
		goto o
	}
	j = t
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	x = i
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	g = x
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	y = d
v:
	bv = m.G1
	if y != 0 {
		goto w
	}
	at = 1
x:
	if at != 0 {
		goto y
	}
	U = g
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	A = U
	V = y
	W = j
	X = f
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aD = A
	B = V
	Y = W
	Z = X
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	C = aD
H:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	aN = C
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	ai = aN
L:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = a2
	d = a7
	K = a3
	t = a4
	am = a5
	an = a6
	goto h
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto j
k:
	bg = m.G0
	ao = bg - 16
	m.G0 = ao
	c = ao
	w = base.B2i32(i <= 0)
	goto l
m:
	if w != 0 {
		A = i
		V = d
		W = t
		X = w
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	f = bi
	goto n
o:
	m.StepsLeft = b - 1
	bk = Fn3343(m, f, t)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		n = i
		o = d
		p = t
		q = f
		r = 0
		goto a
	}
	j = bk
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	x = c + 12
	goto r
s:
	m.StepsLeft = b - 1
	bo = Fn2424(m, 870, c, x)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bp = m.G1
	if bp == aq {
		n = x
		o = d
		p = j
		q = f
		r = aq
		goto a
	}
	g = bo
	goto t
u:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br != 0 {
		aD = g
		B = d
		Y = j
		Z = f
		goto F
	}
	bs = m.G0
	ar = 16
	L = bs - ar
	m.G0 = L
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = as
	bt = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bu = Fn6862(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + ar
	y = base.B2i32(base.B2i32(bu != 0) == 0)
	goto v
w:
	at = bv
	goto x
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	aB = g
Q:
	U = aB
	goto z
P:
	N = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	O = 368
	P = g
	Q = 855
	z = g
	au = N
	av = N
S:
	bI = m.G1
	if bI == 2 {
		goto T
	}
	aw = N
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	S = au
	T = av
W:
	bR = m.G1
	ay = 0
	if base.B2i32(bR == ay)|base.B2i32(aw == ay) != 0 {
		goto X
	}
	az = z
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		n = g
		o = y
		p = j
		q = f
		r = 2
		goto a
	}
	aB = aA
	goto Q
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = bC
	P = bD
	Q = bE
	z = bF
	au = bH
	av = bG
	goto S
aa:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = S
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 24
	aA = 0
	goto c
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aw = bO
	goto U
V:
	bQ = m.G0
	R = bQ - 16
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	S = ax
	T = R
	goto W
X:
	m.StepsLeft = b - 1
	bS = Fn2425(m, S, O, P, Q, z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aa
	}
	az = bS
	goto Y
Z:
	m.G0 = T + 16
	aA = az
	goto c
A:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
C:
	aC = 1
	m.StepsLeft = b - 1
	Fn6875(m, A, aC, -1)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aC {
		n = A
		o = V
		p = W
		q = X
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ca
	goto H
I:
	D = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	F = C
	aa = D
	aE = D
	ab = D
ac:
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	ac = D
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	G = aE
ag:
	cu = m.G1
	aG = 0
	if base.B2i32(cu == aG)|base.B2i32(ac == aG) != 0 {
		goto ah
	}
	H = F
ai:
	cx = m.G1
	if cx != 0 {
		goto aj
	}
	ad = base.B2i32(H == 0)
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	af = H
	ag = ad
	ah = ab
am:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ac == 1) != 0 {
		goto an
	}
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
b:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		n = C
		o = B
		p = Y
		q = Z
		r = 4
		goto a
	}
	aN = aM
	goto J
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ch
	aa = ck
	aE = ci
	ab = cj
	goto ac
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aL
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aK
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	aM = 0
	goto d
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ac = cr
	goto ae
af:
	ct = m.G0
	aF = ct - 16
	m.G0 = aF
	G = aF
	goto ag
ah:
	m.StepsLeft = b - 1
	cv = Fn3331(m, F)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aI = F
		aJ = aa
		aK = ab
		aL = 0
		goto e
	}
	H = cv
	goto ai
aj:
	ad = aa
	goto ak
al:
	if ad != 0 {
		goto b
	}
	ae = H + 16
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cz == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4807(m)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = cA
	ah = G + 12
	goto am
an:
	m.StepsLeft = b - 1
	cC = Fn4810(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cD = m.G1
	if cD == aH {
		aI = af
		aJ = ag
		aK = ah
		aL = aH
		goto e
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto b
aq:
	m.G0 = G + 16
	aM = 2
	goto d
K:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = cR
	goto L
M:
	aj = 0
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	u = ai
	aP = aj
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	ak = aj
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	v = aP
	aR = aj
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
ay:
	da = m.G1
	aS = 0
	if base.B2i32(da == aS)|base.B2i32(ak == aS) != 0 {
		goto az
	}
aA:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	al = v
aE:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ak == 1) != 0 {
		goto aF
	}
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
aI:
	dr = m.G1
	if dr == 1 {
		n = ai
		o = B
		p = Y
		q = Z
		r = 5
		goto a
	}
	goto N
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	u = cY
	aP = cZ
	goto as
f:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aV
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	goto aI
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ak = c6
	goto au
av:
	c8 = m.G0
	aQ = c8 - 16
	m.G0 = aQ
	v = aQ
	aR = base.B2i32(4294967287 < uint32(u-9))
	goto aw
ax:
	if aR != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, v)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aU = v
		aV = 0
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	de = Fn2403(m)
	a = m.M
	b = m.StepsLeft
	al = de
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2418(m, al, u)
	a = m.M
	b = m.StepsLeft
	aT = 1
	dg = m.G1
	if dg == aT {
		aU = al
		aV = aT
		goto f
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, b, d int32
	var e, k, p, ac, ad, aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, ae int32
	var l, n, a2, af, a3, ag, r, H, a4, ah, I, ai, aj, a5, J, ak int32
	var s, t, al, am, an, ao, u, K, L, a6, ap, a7, a8, v, aq, ar int32
	var as, at, au, g, a9, N, av, O, P, Q, R, aw, w, x, y, ba int32
	var ax, bb, bc, i, z, A, S, bd, B, be, ay, az, aA, aB, C, o int32
	var D, E, F, G, bf, aC, T, aD, aE, aF, aG, bg, bh, U, bi, bj int32
	var bk, V, W, X, Y, Z, aa, ab, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
	j = 0
	aH = m.G1
	if aH == 2 {
		goto d
	}
	b = l0
	d = l1
	e = l2
	k = j
	p = j
	ac = j
	ad = j
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	q = j
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	l = ac
	n = ad
i:
	a2 = m.G1
	if l != 0 {
		goto j
	}
	af = 1
k:
	if af != 0 {
		goto l
	}
	aC = b
	T = d
	aD = e
	aE = k
	aF = p
	aG = l
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	U = aC
o:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 2) != 0 {
		goto p
	}
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = aM
	d = aN
	e = aO
	k = aS
	p = aP
	ac = aQ
	ad = aR
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ab
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 28
	m.StepsLeft = c
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = aZ
	goto g
h:
	a1 = m.G0
	ae = a1 - 16
	m.G0 = ae
	l = base.B2i32(d < 0)
	n = ae
	goto i
j:
	af = a2
	goto k
l:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	r = p
	H = l
t:
	a4 = m.G1
	if r != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	at = k
	au = r
	g = H
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	w = d
	x = at
	y = au
z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
B:
	bc = m.G1
	if bc == 0 {
		C = b
		o = w
		D = e
		E = x
		F = y
		G = g
		goto b
	}
	i = w
	z = x
	A = y
	S = g
c:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	az = b
	aA = i
	aB = e
D:
	C = az
	o = aA
	D = aB
	E = z
	F = A
	G = S
b:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	aC = C
	T = o
	aD = D
	aE = E
	aF = F
	aG = G
	goto m
s:
	if d != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(b)))
		r = ag & 4
		H = ag
		goto t
	}
	C = b
	o = 0
	D = e
	E = k
	F = p
	G = l
	goto b
u:
	ah = a4
	goto v
w:
	I = k
	ai = r
	aj = H
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	u = I
	K = ai
	L = aj
H:
	a6 = m.G1
	ap = 0
	if base.B2i32(a6 == ap)|base.B2i32(q == ap) != 0 {
		goto I
	}
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	ar = K
	as = L
L:
	at = u
	au = ar
	g = as
	goto x
G:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = base.B2i32(J == 2)
	if ak == 0 {
		goto M
	}
	am = I
	an = ak
	ao = J
N:
	u = am
	K = an
	L = ao
	goto H
M:
	s = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = base.B2i32(d <= s-t)
	if d <= s-t {
		i = d
		z = t
		A = s
		S = al
		goto c
	}
	am = t
	an = s
	ao = al
	goto N
I:
	m.StepsLeft = c - 1
	Fn1286(m, b, e)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		V = b
		W = d
		X = e
		Y = u
		Z = K
		aa = L
		ab = 0
		goto a
	}
	goto J
K:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = base.B2i32(v&4 == 0)
	if v&4 == 0 {
		I = u
		ai = aq
		aj = v
		goto F
	}
	ar = aq
	as = v
	goto L
y:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = base.B2i32(N == 2)
	if av == 0 {
		goto O
	}
	Q = av
	R = N
P:
	aw = -1
	if g&512 != 0 {
		C = b
		o = aw
		D = e
		E = Q
		F = R
		G = g
		goto b
	}
	w = aw
	x = Q
	y = R
	goto z
O:
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != P {
		i = d
		z = P
		A = O
		S = g
		goto c
	}
	Q = P
	R = O
	goto P
A:
	m.StepsLeft = c - 1
	Fn1296(m, b, e)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bb = m.G1
	if bb == ax {
		V = b
		W = w
		X = e
		Y = x
		Z = y
		aa = g
		ab = ax
		goto a
	}
	goto B
C:
	B = A - z
	be = base.B2i32(i < B)
	if i < B {
		goto Q
	}
	ay = B
R:
	az = B
	aA = ay
	aB = be
	goto D
Q:
	ay = i
	goto R
E:
	m.G0 = n + 16
	m.StepsLeft = c
	return o
n:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bh
	goto o
p:
	m.StepsLeft = c - 1
	Fn2269(m, U, 16831802, n)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		V = U
		W = T
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, ao, c, d int32
	var F, G, H, I, J, ap, aq, ar, as, at, au, av, o, aw, j, K int32
	var ax, ay, L, N, s, az, aA, O, P, aB, Q, h, k, i, p, t int32
	var aC, R, aD, aE, l, aF, aG, S, q, T, U, aH, aI, V, aJ, n int32
	var aK, u, aL, v, aM, aN, w, r, x, W, aO, X, aP, aQ, y, aR int32
	var Y, z, Z, aa, aS, ab, ac, aT, A, B, C, D, E, aU, aV, aW int32
	var aX, aY, aZ, f, a0, a1, a2 int32
	g = 0
	ad = m.G1
	if ad == 2 {
		goto b
	}
	c = l0
	d = l1
	F = g
	G = g
	H = g
	I = g
	J = g
c:
	ap = m.G1
	if ap == 2 {
		goto d
	}
	o = g
e:
	aw = m.G1
	if aw == 0 {
		goto f
	}
	h = F
	k = G
	i = H
	p = I
	t = J
g:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(o == R) != 0 {
		goto h
	}
	l = p
i:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto j
	}
	S = l - k
	q = S
	T = base.B2i32(d <= S)
k:
	if T != 0 {
		goto l
	}
	U = 1
m:
	if U != 0 {
		goto n
	}
	ac = d
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ai
	d = ao
	F = aj
	G = ak
	H = al
	I = am
	J = an
	goto c
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
	m.StepsLeft = b
	return 0
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	o = av
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = j + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ax&32 != 0 {
		goto q
	}
	L = K
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = L + N
	az = base.B2i32(j == 2)
	if j == 2 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = aA - N
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if P != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Q = aB
v:
	h = Q
	k = s
	i = O + s
	p = d + s - 1
	t = az
	goto g
q:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ay
	goto r
s:
	O = 0
	goto t
u:
	Q = P
	goto v
h:
	m.StepsLeft = b - 1
	aD = Fn5384(m, h, k, p, i)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		A = h
		B = k
		C = i
		D = p
		E = 0
		goto a
	}
	l = aD
	goto i
j:
	q = k
	T = t
	goto k
l:
	U = aF
	goto m
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	n = h
x:
	aK = m.G1
	if aK != 0 {
		goto y
	}
	u = base.B2i32(-2 < n)
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	r = n
	x = q
	W = u
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	y = c
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	z = r
	Z = x
F:
	if 0 < z {
		goto G
	}
	aa = d
H:
	aS = m.G1
	if aS != 0 {
		goto I
	}
	ab = aa
J:
	ac = ab
	goto o
w:
	m.StepsLeft = b - 1
	aI = Fn1884(m, l, i, h)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		A = h
		B = q
		C = i
		D = l
		E = V
		goto a
	}
	n = aI
	goto x
y:
	u = i
	goto z
A:
	if u != 0 {
		z = n
		Z = q
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 2 {
		goto K
	}
	w = 0
L:
	r = w + (n ^ -1)
	x = w
	W = v
	goto B
K:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aM - aN
	goto L
C:
	X = 2
	m.StepsLeft = b - 1
	aP = Fn1328(m, c, r, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		A = r
		B = x
		C = W
		D = l
		E = X
		goto a
	}
	y = aP
	goto D
E:
	if 0 < y {
		goto M
	}
	Y = d
N:
	m.StepsLeft = b
	return Y
M:
	Y = y
	goto N
G:
	aa = z + Z
	goto H
I:
	ab = d
	goto J
p:
	m.StepsLeft = b
	return ac
}
func Fn1414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, d, c, X, Y int32
	var y, aR, aS, aT, aU, aV, aW, aX, G, aY, H, q, aZ, a0, z, a1 int32
	var g, Z, a2, f, k, h, a3, a4, aa, I, ab, a5, r, J, a6, ac int32
	var a7, a8, K, a9, ad, ba, bb, L, ae, bc, bd, N, O, P, af, be int32
	var bf, ag, Q, ah, ai, aj, R, ak, bg, bh, i, l, n, bi, A, bj int32
	var bk, bl, bm, bn, s, bo, bp, bq, br, bs, o, B, al, am, an, bt int32
	var bu, bv, bw, bx, by, bz, S, bA, bB, j, ao, t, C, D, bC, ap int32
	var bD, bE, u, bF, T, bG, U, E, bH, bI, aq, F, ar, bJ, V, bK int32
	var bL, W, bM, as, at, au, bN, av, aw, ax, bO, bP, bQ, bR, bS, bT int32
	var v, bU, bV, bW, ay, az, bX, aA, e, bY, aB, aC, bZ, aD, aE, aF int32
	var aG, b0, b1, b2, b3, b4, b5, w, b6, b7, b8 int32
	x = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	d = l0
	c = l1
	X = x
	Y = x
	y = x
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	G = x
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	H = X
	q = Y
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	z = H
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	f = z
	k = q
	h = y
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	r = k
	J = h
r:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(G == ac) != 0 {
		goto s
	}
	K = J
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	R = r
	ak = K
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	i = f
	l = R
	n = ak
b:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(G == 1) != 0 {
		goto y
	}
	aA = i
z:
	e = aA
a:
	bY = m.G1
	if bY != 0 {
		goto A
	}
	aB = base.B2i32(e&-3 != 0)
B:
	aC = aB
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aM
	c = aQ
	X = aN
	Y = aO
	y = aP
	goto h
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aF
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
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
	G = aX
	goto j
k:
	H = 1
	q = base.B2i32(d == c)
	goto l
m:
	if q != 0 {
		aC = H
		goto C
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	z = a0 & 32
	goto n
o:
	if z != 0 {
		i = z
		l = q
		n = y
		goto b
	}
	g = 0
	if d == g {
		e = g
		goto a
	}
	if d&3 == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
		a2 = *(*int32)(unsafe.Add(a, _consts[22]))
		f = g
		k = Z
		h = base.B2i32(Z != a2)
		goto p
	}
	if d&1 == 0 {
		e = g
		goto a
	}
	if c == 0 {
		e = g
		goto a
	}
	if c&3 == 0 {
		i = g
		l = q
		n = y
		goto b
	}
	e = g
	goto a
q:
	if h != 0 {
		R = k
		ak = h
		goto v
	}
	if c == 0 {
		i = f
		l = k
		n = h
		goto b
	}
	if c&3 != 0 {
		i = f
		l = k
		n = h
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 != 5 {
		i = f
		l = k
		n = h
		goto b
	}
	aa = 12
	I = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	a5 = base.B2i32(I != ab)
	if I != ab {
		e = f
		goto a
	}
	r = I
	J = a5
	goto r
s:
	m.StepsLeft = b - 1
	a7 = Fn5913(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aD = f
		aE = r
		aF = J
		aG = 0
		goto d
	}
	K = a7
	goto t
u:
	if K == 0 {
		e = f
		goto a
	}
	ad = d + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ba&32 != 0 {
		goto E
	}
	L = ad
F:
	ae = c + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bc&32 != 0 {
		goto G
	}
	N = ae
H:
	if N == L {
		goto I
	}
	if r != 0 {
		goto J
	}
K:
	ai = 0
L:
	if ai != 0 {
		goto M
	}
	aj = 6
N:
	e = aj
	goto a
E:
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	L = bb
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = bd
	goto H
I:
	e = 6
	goto a
J:
	O = L
	P = N
	af = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = be - bf
	if ag != 0 {
		ai = ag
		goto L
	}
	Q = 1
	ah = af - Q
	if ah != 0 {
		O = O + Q
		P = P + Q
		af = ah
		goto O
	}
	goto K
M:
	aj = 0
	goto N
w:
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	if bh == R {
		e = f
		goto a
	}
	goto x
y:
	A = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	o = d
	B = c
	al = A
	am = A
	an = A
Q:
	bt = m.G1
	if bt == 2 {
		goto R
	}
	S = A
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	t = al
	C = am
	D = an
U:
	bC = m.G1
	ap = 0
	if base.B2i32(bC == ap)|base.B2i32(S == ap) != 0 {
		goto V
	}
	u = C
W:
	bF = m.G1
	if bF != 0 {
		goto X
	}
	T = base.B2i32(u == 0)
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
	ar = u
aa:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(S == 1) != 0 {
		goto ab
	}
	W = o
ac:
	bM = m.G1
	if bM != 0 {
		goto ad
	}
	if W&-3 != 0 {
		goto ae
	}
	as = 0
af:
	at = as
ag:
	au = at
ah:
	bN = m.G1
	if bN == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	bX = m.G1
	if bX == az {
		aD = i
		aE = l
		aF = n
		aG = az
		goto d
	}
	aA = ay
	goto z
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	br = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bo
	B = bs
	al = bp
	am = bq
	an = br
	goto Q
f:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aw
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	ay = 0
	goto e
R:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	S = bz
	goto S
T:
	bB = m.G0
	j = bB - 32
	m.G0 = j
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 156
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 303130
	t = j
	C = ao
	D = j + 8
	goto U
V:
	m.StepsLeft = b - 1
	bD = Fn6898(m, C, o, 156, D)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		av = C
		aw = D
		ax = 0
		goto f
	}
	u = bD
	goto W
X:
	T = D
	goto Y
Z:
	if T != 0 {
		F = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if U == 0 {
		F = U
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bH&15 != 1 {
		F = E
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if bI != 2658 {
		F = E
		goto c
	}
	if o == B {
		goto aj
	}
	aq = 0
ak:
	au = aq
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	ar = F
	goto aa
aj:
	aq = 6
	goto ak
ab:
	V = 1
	m.StepsLeft = b - 1
	bK = Fn6899(m, o, 156, V, t)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == V {
		av = ar
		aw = T
		ax = V
		goto f
	}
	W = bK
	goto ac
ad:
	at = W
	goto ag
ae:
	as = 6
	goto af
ai:
	m.G0 = t + 32
	ay = au
	goto e
A:
	aB = e
	goto B
D:
	m.StepsLeft = b
	return aC
}
func Fn1415(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, j, ac, ad, ae, af, b, I, k, d, ag int32
	var ah, ai, aj, ak, al, am, f, an, g, ao, z, A, h, l, ap, J int32
	var B, aq, K, ar, as, L, at, au, C, av, aw, N, e, O, D, n int32
	var P, E, Q, ax, F, G, ay, az, R, S, T, U, o, p, q, aA int32
	var V, aB, aC, aD, W, H, aE, r, s, t, aF, aG, aH, u, v, w int32
	var x, aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ int32
	i = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	b = l0
	I = i
	k = i
	d = i
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	f = i
f:
	an = m.G1
	if an != 0 {
		goto g
	}
	g = base.B2i32(b == 0)
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	h = g
	l = k
j:
	ap = m.G1
	if h != 0 {
		goto k
	}
	J = 1
l:
	B = 0
	aq = m.G1
	if base.B2i32(aq == B)|base.B2i32(f == B) != 0 {
		goto m
	}
	K = B
n:
	if K != 0 {
		goto o
	}
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	o = h
	p = l
	q = d
t:
	aA = m.G1
	if q != 0 {
		goto u
	}
	V = 1
v:
	if V != 0 {
		goto w
	}
	H = o
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	r = H
	s = p
	t = q
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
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
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = ac
	I = ad
	k = af
	d = ae
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = x
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = c
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = am
	goto f
g:
	g = I
	goto h
i:
	if g != 0 {
		r = g
		s = k
		t = d
		goto b
	}
	if b&3 != 0 {
		r = g
		s = k
		t = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = z & 2048
	if A != 0 {
		r = z
		s = A
		t = d
		goto b
	}
	h = base.B2i32(z&16415 != 16389)
	l = A
	goto j
k:
	J = ap
	goto l
m:
	K = J
	goto n
o:
	m.StepsLeft = c - 1
	Fn5838(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		u = h
		v = l
		w = d
		x = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = c - 1
	Fn1334(m, b)
	a = m.M
	c = m.StepsLeft
	L = 1
	at = m.G1
	if at == L {
		u = h
		v = l
		w = d
		x = L
		goto a
	}
	goto r
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C&8192 != 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = av
	e = aw
D:
	O = N<<2 + e
	if uint32(e) < uint32(O) {
		goto E
	}
	F = C
	G = e
F:
	if F&8192 != 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+12)))
	az = *(*int32)(unsafe.Add(a, uint32(b+20)))
	R = ay
	S = G - az
H:
	T = 2
	U = S >> (uint(T) % 32)
	o = T
	p = U
	q = base.B2i32(U == R)
	goto t
C:
	N = int32(uint32(C)>>15) & 127
	e = b + 12
	goto D
E:
	D = e
	n = e
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if P != 2 {
		goto J
	}
	E = n
K:
	Q = D + 4
	if uint32(Q) < uint32(O) {
		D = Q
		n = E
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	F = ax
	G = E
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	E = n + 4
	goto K
G:
	R = int32(uint32(F)>>15) & 127
	S = G - b - 12
	goto H
u:
	V = aA
	goto v
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
M:
	aD = m.G1
	if aD != 0 {
		goto N
	}
	W = b
O:
	H = W
	goto x
L:
	m.StepsLeft = c - 1
	Fn1398(m, b, p)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = o
		v = p
		w = q
		x = 2
		goto a
	}
	goto M
N:
	W = o
	goto O
y:
	m.StepsLeft = c
	return H
z:
	m.StepsLeft = c - 1
	Fn2379(m, b)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = r
		v = s
		w = t
		x = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1459(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ay, az, aA, aB, aC, C, aD, aE, aF, o, Y, Z, aG, aH, aI int32
	var aJ, aK, aL, aM, d, aN, aO, D, aa, aP, E, ab, aQ, aR, s, e int32
	var aS, aT, F, ac, aU, ad, aV, aW, t, aX, ae, p, aY, af, u, aZ int32
	var a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9, v, G, H, I, J int32
	var ag, ba, bb, bc, bd, be, bf, bg, ah, bh, bi, K, bj, ai, bk, bl int32
	var aj, bm, bn, bo, bp, bq, br, bs, g, bt, bu, bv, ak, bw, L, bx int32
	var c, w, by, N, q, bz, al, bA, am, bB, bC, bD, bE, O, x, bF int32
	var an, bG, bH, bI, ao, y, z, bJ, P, bK, bL, bM, bN, bO, h, bP int32
	var bQ, bR, bS, bT, bU, Q, R, S, A, ap, aq, bV, bW, bX, bY, bZ int32
	var b0, b1, ar, b2, b3, T, as, U, V, b4, at, b5, b6, au, b7, b8 int32
	var b9, ca, cb, cc, cd, i, ce, cf, cg, av, ch, aw, W, ax, ci, j int32
	var r, cj, ck, cl, k, l, n, cm, cn, co, cp, cq, cr, X, cs, ct int32
	var cu int32
	B = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	o = l0
	Y = B
	Z = B
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	d = B
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	s = Y
	e = Z
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	p = s
l:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(d == af) != 0 {
		goto m
	}
	L = o
n:
	bx = m.G1
	if bx == 0 {
		W = L
		ax = p
		goto o
	}
	c = L
	w = p
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	q = w
r:
	bz = m.G1
	if q != 0 {
		goto s
	}
	al = 1
t:
	if al != 0 {
		goto u
	}
v:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	x = q
z:
	bF = m.G1
	if x != 0 {
		goto A
	}
	an = 1
B:
	if an != 0 {
		goto C
	}
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	y = c
	z = x
F:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
	aw = y
H:
	W = aw
	ax = z
o:
	ci = m.G1
	if ci == 0 {
		goto I
	}
	j = W
	r = ax
b:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = aD
	Y = aF
	Z = aE
	goto f
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = n
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	m.StepsLeft = b
	return 0
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d = aM
	goto h
i:
	aO = m.G0
	D = 16
	aa = aO - D
	m.G0 = aa
	aP = m.G0
	E = aP - D
	m.G0 = E
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	aQ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	aR = Fn6862(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + D
	s = base.B2i32(aR != 0)
	e = aa
	goto j
k:
	if s != 0 {
		c = o
		w = s
		goto p
	}
	aT = m.G0
	F = aT - 16
	m.G0 = F
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	ad = Fn6879(m, aU)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto M
	}
	t = 0
N:
	m.G0 = F + 16
	if t&1 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aX = Fn6218(m, t)
	a = m.M
	b = m.StepsLeft
	ae = aX
P:
	p = ae
	goto l
M:
	aV = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	t = aW
	goto N
O:
	ae = t<<8 | 14
	goto P
m:
	u = 0
	aZ = m.G1
	if aZ == 2 {
		goto Q
	}
	v = o
	G = p
	H = u
	I = u
	J = 889
	ag = u
R:
	ba = m.G1
	if ba == 2 {
		goto S
	}
	ah = u
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
	K = ag
V:
	bj = m.G1
	ai = 0
	if base.B2i32(bj == ai)|base.B2i32(ah == ai) != 0 {
		goto W
	}
	aj = v
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		k = o
		l = p
		n = 0
		goto a
	}
	L = ak
	goto n
Q:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = a4
	G = a5
	H = a6
	I = a7
	J = a8
	ag = a9
	goto R
Z:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	ak = 0
	goto c
S:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto T
U:
	m.StepsLeft = b - 1
	bi = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	K = bi
	goto V
W:
	m.StepsLeft = b - 1
	bk = Fn2118(m, v, G, H, I, J, K)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto Z
	}
	aj = bk
	goto X
Y:
	ak = aj
	goto c
q:
	if c == 0 {
		j = c
		r = w
		goto b
	}
	if c&3 != 0 {
		j = c
		r = w
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&2048 != 0 {
		j = c
		r = N
		goto b
	}
	q = base.B2i32(N&16415 != 16389)
	goto r
s:
	al = bz
	goto t
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
ab:
	goto v
aa:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	am = 1
	bB = m.G1
	if bB == am {
		k = c
		l = q
		n = am
		goto a
	}
	goto ab
w:
	m.StepsLeft = b - 1
	Fn1334(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		k = c
		l = q
		n = 2
		goto a
	}
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		j = c
		r = O
		goto b
	}
	x = base.B2i32(O&16415 != 16389)
	goto z
A:
	an = bF
	goto B
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
ad:
	goto D
ac:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = c
		l = x
		n = 3
		goto a
	}
	goto ad
E:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ao = e + 4
	y = ao
	z = ao
	goto F
G:
	P = 0
	bK = m.G1
	if bK == 2 {
		goto ae
	}
	Q = 1000
	R = y
	S = 999
	A = z
	ap = P
	aq = P
af:
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	ar = P
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	U = ap
	V = aq
aj:
	b4 = m.G1
	at = 0
	if base.B2i32(b4 == at)|base.B2i32(ar == at) != 0 {
		goto ak
	}
	au = A
al:
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		k = y
		l = z
		n = 4
		goto a
	}
	aw = av
	goto H
ae:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Q = bP
	R = bQ
	S = bR
	A = bS
	ap = bU
	aq = bT
	goto af
an:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = U
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	av = 0
	goto d
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ar = b1
	goto ah
ai:
	b3 = m.G0
	T = b3 - 16
	m.G0 = T
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	U = as
	V = T
	goto aj
ak:
	m.StepsLeft = b - 1
	b5 = Fn2425(m, U, Q, R, S, A)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto an
	}
	au = b5
	goto al
am:
	m.G0 = V + 16
	av = au
	goto d
I:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
J:
	m.StepsLeft = b - 1
	Fn2379(m, j)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = j
		l = r
		n = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, bf, bg, bh, bi, bj, j, bk, bl, bm, bn, bo, bp, aq, k, q int32
	var x, ar, as, bq, br, bs, bt, bu, bv, bw, l, bx, by, bz, d, y int32
	var z, bA, bB, bC, at, J, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var i, B, au, K, bM, bN, bO, bP, bQ, bR, bS, L, bT, bU, C, bV int32
	var av, bW, bX, e, bY, N, bZ, b0, aw, b1, b2, ax, b3, ay, az, aA int32
	var b4, b5, b6, b7, b8, b9, D, ca, cb, cc, O, cd, aB, n, ce, aC int32
	var cf, aD, r, cg, aE, ch, P, ci, cj, ck, cl, cm, Q, cn, co, cp int32
	var c, aF, aG, cq, cr, cs, ct, cu, cv, cw, E, cx, aH, R, f, cy int32
	var aI, aJ, cz, S, T, aK, aL, U, V, cA, aM, cB, cC, aN, aO, cD int32
	var aP, aQ, F, cE, cF, W, cG, X, cH, cI, aR, aS, Y, aT, cJ, G int32
	var Z, aa, cK, cL, cM, ab, ac, ad, ae, cN, cO, cP, cQ, cR, cS, af int32
	var cT, cU, cV, ag, aU, cW, aV, ah, cX, cY, cZ, aW, c0, aX, c1, aY int32
	var H, s, c2, c3, c4, aZ, a0, c5, ai, c6, c7, c8, c9, da, aj, db int32
	var dc, dd, h, a1, a2, de, df, dg, dh, di, dj, dk, ak, dl, a3, dm int32
	var a4, dn, I, o, do, a5, dp, dq, g, dr, ds, dt, a6, al, du, a7 int32
	var dv, dw, a8, a9, ba, bb, dx, dy, dz, dA, dB, dC, am, dD, dE, dF int32
	var an, dG, bc, ao, dH, dI, dJ, bd, be, dK, t, u, v, w, dL, dM int32
	var dN, dO, dP, dQ, p, dR, dS, dT int32
	ap = 0
	bf = m.G1
	if bf == 2 {
		goto k
	}
	aq = l0
	k = l1
	q = l2
	x = l3
	ar = l4
	as = ap
l:
	bq = m.G1
	if bq == 2 {
		goto m
	}
	l = ap
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	d = aq
	y = ar
	z = as
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
r:
	bC = m.G1
	at = 0
	if base.B2i32(bC == at)|base.B2i32(l == at) != 0 {
		goto s
	}
	aB = y
t:
	n = aB
g:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	r = q
v:
	cg = m.G1
	if r != 0 {
		goto w
	}
	aE = 1
x:
	if aE != 0 {
		goto y
	}
	ah = r
z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	aW = ah
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	H = aW
	s = n
D:
	c2 = m.G1
	c3 = m.G1
	if c3 != 0 {
		goto E
	}
	if H != 0 {
		be = s
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aZ = base.B2i32(c4 == 0)
G:
	if aZ != 0 {
		goto H
	}
	a0 = 1
I:
	if a0 != 0 {
		goto J
	}
	ao = d
K:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
	bd = s
M:
	be = bd
F:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = bk
	k = bp
	q = bl
	x = bm
	ar = bn
	as = bo
	goto l
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = w
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 24
	m.StepsLeft = b
	return 0
m:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	l = bw
	goto n
o:
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(k+4)))
	d = bz
	y = 2
	z = by
	goto p
q:
	switch q {
	case 0:
		n = y
		goto g
	case 1:
		goto O
	default:
	}
	goto r
O:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	n = bB
	goto g
s:
	J = 0
	bD = m.G1
	if bD == 2 {
		goto P
	}
	i = q
	B = x
	au = J
	K = J
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	L = J
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	C = au
U:
	bV = m.G1
	av = 0
	if base.B2i32(bV == av)|base.B2i32(L == av) != 0 {
		goto V
	}
	e = C
W:
	bY = m.G1
	if bY != 0 {
		goto X
	}
	N = base.B2i32(i <= 0)
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
b:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		t = d
		u = q
		v = y
		w = 0
		goto a
	}
	aB = O
	goto t
P:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = bI
	B = bL
	au = bJ
	K = bK
	goto Q
h:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aA
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = az
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	O = 0
	goto c
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	L = bS
	goto S
T:
	bU = *(*int32)(unsafe.Add(a, _consts[33]))
	C = bU
	goto U
V:
	m.StepsLeft = b - 1
	bW = Fn1339(m, C, i)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ay = C
		az = K
		aA = 0
		goto h
	}
	e = bW
	goto W
X:
	N = K
	goto Y
Z:
	if N != 0 {
		goto b
	}
	if B == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1343(m, e, 0, i, B, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b1 = m.G1
	if b1 == aw {
		ay = e
		az = N
		aA = aw
		goto h
	}
	goto ac
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax&-4161537 | i<<15
	O = e
	goto c
ae:
	O = e
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC&8192 != 0 {
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aD = cf
ag:
	r = base.B2i32(aD != z)
	goto v
af:
	aD = int32(uint32(aC)>>15) & 127
	goto ag
w:
	aE = cg
	goto x
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 1) != 0 {
		goto ah
	}
	aV = r
ai:
	ah = aV
	goto z
ah:
	P = 0
	ci = m.G1
	if ci == 2 {
		goto aj
	}
	c = d
	aF = P
	aG = P
ak:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	E = P
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	R = aF
	f = aG
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	U = R
	V = f
aq:
	cA = m.G1
	aM = 0
	if base.B2i32(cA == aM)|base.B2i32(E == aM) != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	aN = U
	aO = V
au:
	cD = m.G1
	if cD != 0 {
		goto av
	}
	aP = c + 12
aw:
	aQ = aN
	F = aP
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	W = aQ
az:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(E == 1) != 0 {
		goto aA
	}
	aR = c
aB:
	aS = aR
	Y = W
	aT = F
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	G = aS
	Z = Y
	aa = aT
i:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(E == 2) != 0 {
		goto aE
	}
aF:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cW = m.G1
	if cW == aU {
		t = d
		u = r
		v = n
		w = aU
		goto a
	}
	aV = ag
	goto ai
aj:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c = cn
	aF = co
	aG = cp
	goto ak
e:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ae
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	ag = 0
	goto d
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	E = cw
	goto am
an:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aH & 8192
	f = aH
	goto ao
ap:
	if R == 0 {
		goto aH
	}
	S = f & 4161536
	if S != 0 {
		aN = S
		aO = f
		goto au
	}
	T = S
aI:
	if c == 0 {
		G = c
		Z = T
		aa = f
		goto i
	}
	if f&2048|c&3 != 0 {
		G = c
		Z = T
		aa = f
		goto i
	}
	aK = 2
	aL = base.B2i32(f&16415 != 16389)
	if f&16415 != 16389 {
		aS = c
		Y = aK
		aT = aL
		goto aC
	}
	U = aK
	V = aL
	goto aq
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = base.B2i32(aI == 0)
	if aI == 0 {
		T = aJ
		goto aI
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aQ = aJ
	F = cz
	goto ax
ar:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ab = c
		ac = U
		ad = V
		ae = 0
		goto e
	}
	goto as
at:
	ag = 2
	goto d
av:
	aP = aO
	goto aw
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	W = cF
	goto az
aA:
	X = 1
	m.StepsLeft = b - 1
	cH = Fn1358(m, c, X)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == X {
		ab = c
		ac = W
		ad = F
		ae = X
		goto e
	}
	aR = cH
	goto aB
aD:
	ag = Y
	goto d
aE:
	m.StepsLeft = b - 1
	Fn2379(m, G)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ab = G
		ac = Z
		ad = aa
		ae = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	cY = Fn1353(m, d, n)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		t = d
		u = ah
		v = n
		w = 2
		goto a
	}
	aW = cY
	goto B
C:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&8192 != 0 {
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aY = c1
aK:
	H = base.B2i32(aY != z)
	s = 2
	goto D
aJ:
	aY = int32(uint32(aX)>>15) & 127
	goto aK
E:
	aZ = k
	goto G
H:
	a0 = c2
	goto I
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(l == 3) != 0 {
		goto aL
	}
	bc = d
aM:
	ao = bc
	goto K
aL:
	ai = 0
	c6 = m.G1
	if c6 == 2 {
		goto aN
	}
	h = d
	a1 = ai
	a2 = ai
aO:
	de = m.G1
	if de == 2 {
		goto aP
	}
	ak = ai
aQ:
	dl = m.G1
	if dl == 0 {
		goto aR
	}
	I = a1
	o = a2
aS:
	do = m.G1
	a5 = 0
	if base.B2i32(do == a5)|base.B2i32(ak == a5) != 0 {
		goto aT
	}
	g = I
aU:
	dr = m.G1
	if dr == 0 {
		goto aV
	}
	al = h
aW:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ak == 1) != 0 {
		goto aX
	}
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dG = m.G1
	if dG == 1 {
		t = d
		u = H
		v = s
		w = 3
		goto a
	}
	bc = an
	goto aM
aN:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = db
	a1 = dd
	a2 = dc
	goto aO
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bb
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a9
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	an = 0
	goto f
aP:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ak = dk
	goto aQ
aR:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3&8192 != 0 {
		goto a0
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a4 = dm
a1:
	dn = *(*int32)(unsafe.Add(a, _consts[33]))
	I = dn
	o = a4
	goto aS
a0:
	a4 = int32(uint32(a3)>>15) & 127
	goto a1
aT:
	m.StepsLeft = b - 1
	dp = Fn1339(m, I, o)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a9 = h
		ba = I
		bb = 0
		goto j
	}
	g = dp
	goto aU
aV:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ds&32 != 0 {
		goto a2
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a6 = dt
a3:
	al = a6
	goto aW
a2:
	a6 = h + 12
	goto a3
aX:
	m.StepsLeft = b - 1
	Fn1343(m, g, 0, o, al, g)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dv = m.G1
	if dv == a7 {
		a9 = al
		ba = g
		bb = a7
		goto j
	}
	goto aY
aZ:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a8&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = o
		an = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a8&-4161537 | o<<15
	an = g
	goto f
L:
	m.StepsLeft = b - 1
	dI = Fn7050(m, ao)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		t = ao
		u = H
		v = s
		w = 4
		goto a
	}
	bd = dI
	goto M
N:
	m.StepsLeft = b
	return be
}
func Fn2085(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, al, am, an, ao, ap, u, aq, ar, as, at, P, Q, i, j, au int32
	var av, aw, ax, ay, az, aA, f, aB, aC, aD, R, v, c, aE, S, T int32
	var aF, U, V, A, d, e, aG, w, B, C, aH, W, aI, aJ, X, aK int32
	var Y, aL, x, aM, k, aN, Z, aO, aP, aa, aQ, D, aR, E, aS, F int32
	var aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, G, H, I, y int32
	var ab, ac, a4, a5, a6, a7, a8, a9, ba, ad, bb, bc, J, ae, K, L int32
	var bd, af, be, bf, ag, bg, bh, bi, bj, bk, bl, bm, h, bn, bo, bp int32
	var ah, bq, N, br, l, n, o, bs, bt, bu, ai, aj, ak, bv, bw, O int32
	var bx, by, bz, p, q, r, s, bA, bB, bC, bD, bE, bF, z, bG, bH int32
	var bI int32
	t = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	P = l0
	Q = t
	i = t
	j = t
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	f = t
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	v = P
	c = Q
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	A = v
	d = i
	e = j
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	C = A
m:
	aH = m.G1
	W = 0
	if base.B2i32(aH == W)|base.B2i32(f == W) != 0 {
		goto n
	}
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	X = C
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	k = X
s:
	aN = m.G1
	if k != 0 {
		goto t
	}
	Z = 1
u:
	if Z != 0 {
		goto v
	}
	E = k
w:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	N = E
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	l = N
	n = d
	o = e
b:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	ai = l
	aj = n
	ak = o
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	O = ai
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = aq
	Q = at
	i = ar
	j = as
	goto e
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	f = aA
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	R = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	v = base.B2i32(R == 0)
	c = R
	goto i
j:
	if v != 0 {
		l = v
		n = i
		o = j
		goto b
	}
	S = c & 3
	if S != 0 {
		l = S
		n = i
		o = j
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(T&31 != 12)
	if T&31 != 12 {
		l = aF
		n = i
		o = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	A = V
	d = U
	e = V
	goto k
l:
	w = A
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17886676 {
		X = w
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if B != 0 {
		w = B
		goto J
	}
	C = B
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, e, 17886676)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		p = C
		q = d
		r = e
		s = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = c + 20
	if d&1 == 0 {
		goto K
	}
	x = Y
L:
	if x == 0 {
		ai = x
		aj = d
		ak = e
		goto D
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[34]))))
	k = base.B2i32(aM&8 == 0)
	goto s
K:
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	x = aL
	goto L
t:
	Z = aN
	goto u
v:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto M
	}
	D = k
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	E = D
	goto w
M:
	m.StepsLeft = b - 1
	aP = Fn7050(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aQ = m.G1
	if aQ == aa {
		p = k
		q = d
		r = e
		s = aa
		goto a
	}
	D = aP
	goto N
O:
	m.StepsLeft = b
	return D
x:
	F = 0
	aT = m.G1
	if aT == 2 {
		goto P
	}
	G = 1309
	H = c
	I = 1310
	y = c
	ab = F
	ac = F
Q:
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	ad = F
S:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	K = ab
	L = ac
U:
	bd = m.G1
	af = 0
	if base.B2i32(bd == af)|base.B2i32(ad == af) != 0 {
		goto V
	}
	ag = y
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		p = E
		q = d
		r = e
		s = 2
		goto a
	}
	N = ah
	goto y
P:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = aY
	H = aZ
	I = a0
	y = a1
	ab = a3
	ac = a2
	goto Q
Y:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	ah = 0
	goto c
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto S
T:
	bc = m.G0
	J = bc - 16
	m.G0 = J
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	K = ae
	L = J
	goto U
V:
	m.StepsLeft = b - 1
	be = Fn2425(m, K, G, H, I, y)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto Y
	}
	ag = be
	goto W
X:
	m.G0 = L + 16
	ah = ag
	goto c
z:
	m.StepsLeft = b
	return N
A:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16820207)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = l
		q = n
		r = o
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bw = *(*int32)(unsafe.Add(a, _consts[35]))
	O = bw
	goto F
G:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16820116, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = O
		q = aj
		r = ak
		s = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2133(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, af, ag, ah, ai, aj, l, ak, al, am, an, ao, c, n, U, A int32
	var o, ap, aq, ar, as, at, au, av, h, aw, i, ax, I, V, W, J int32
	var d, f, g, ay, B, K, L, az, X, aA, aB, Y, aC, Z, aD, e int32
	var aE, N, O, C, P, Q, aF, aG, aa, aH, R, aI, j, p, q, r int32
	var s, aJ, aK, aL, S, D, E, F, G, aM, aN, H, aO, aP, aQ, T int32
	var ab, ac, ad, ae, aR, aS, aT, t, u, v, w, x, y, aU, aV, aW int32
	var aX, aY, aZ, z, a0, a1, a2 int32
	k = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	c = l0
	n = k
	U = k
	A = k
	o = k
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	h = k
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	i = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	J = n
	d = i
	f = A
	g = o
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	L = J
m:
	az = m.G1
	X = 0
	if base.B2i32(az == X)|base.B2i32(h == X) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	Y = L
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	C = Y
	P = f
	Q = g
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	R = c
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	j = R
	p = C
	q = d
	r = P
	s = Q
b:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	S = j
	D = p
	E = q
	F = r
	G = s
c:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	H = S
A:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	T = H
	ab = D
	ac = E
	ad = F
	ae = G
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = ak
	n = ao
	U = al
	A = am
	o = an
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	m.StepsLeft = b
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto g
h:
	i = U
	goto i
j:
	if i != 0 {
		j = c
		p = n
		q = i
		r = A
		s = o
		goto b
	}
	if c&3 != 0 {
		j = c
		p = n
		q = i
		r = A
		s = o
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&31 != 12 {
		j = c
		p = n
		q = i
		r = I
		s = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	J = W
	d = W
	f = I
	g = V
	goto k
l:
	B = J
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17886768 {
		Y = B
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if K != 0 {
		B = K
		goto I
	}
	L = K
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, d, 17886768)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		t = c
		u = L
		v = d
		w = f
		x = g
		y = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = c + 20
	if g&1 == 0 {
		goto J
	}
	e = Z
K:
	if e == 0 {
		S = c
		D = e
		E = d
		F = f
		G = g
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE == 10 {
		S = c
		D = e
		E = d
		F = f
		G = g
		goto c
	}
	if f&2048 != 0 {
		T = c
		ab = e
		ac = d
		ad = f
		ae = g
		goto E
	}
	N = e + 20
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 10 {
		goto L
	}
	C = e
	P = O
	Q = N
	goto s
J:
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = aD
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(N))) = 10
	m.StepsLeft = b
	return O
t:
	m.StepsLeft = b - 1
	aG = Fn2206(m, c, C)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aH = m.G1
	if aH == aa {
		t = c
		u = C
		v = d
		w = P
		x = Q
		y = aa
		goto a
	}
	R = aG
	goto u
v:
	m.StepsLeft = b
	return R
w:
	m.StepsLeft = b - 1
	Fn2296(m, j, 16813714)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		t = j
		u = p
		v = q
		w = r
		x = s
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aN
	goto A
B:
	m.StepsLeft = b - 1
	Fn2269(m, H, 16813677, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		t = H
		u = D
		v = E
		w = F
		x = G
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2379(m, T)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		t = T
		u = ab
		v = ac
		w = ad
		x = ae
		y = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aq, ar, as, at, au, i, av, aw, ax, ay, az, c, f, j, T int32
	var k, aA, aB, aC, aD, aE, aF, aG, l, aH, g, aI, aJ, U, V, H int32
	var s, h, aK, t, I, J, aL, W, aM, aN, K, aO, X, aP, Y, Z int32
	var n, u, aQ, aR, aS, aa, aT, ab, d, aU, ac, L, v, aV, ad, ae int32
	var af, N, aW, O, aX, aY, aZ, a0, a1, P, a2, a3, a4, o, ag, ah int32
	var a5, a6, a7, a8, a9, ba, bb, ai, bc, aj, bd, w, x, be, ak, Q int32
	var bf, bg, e, bh, R, al, bi, am, an, bj, bk, bl, bm, bn, bo, S int32
	var bp, bq, br, ao, bs, ap, y, bt, p, z, A, B, bu, bv, bw, C int32
	var D, E, F, G, bx, by, bz, bA, bB, bC, q, bD, bE, bF int32
	r = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	f = l1
	j = r
	T = r
	k = r
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	l = r
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	g = base.B2i32(c == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	H = j
	s = g
	h = k
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	J = H
n:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(l == W) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	K = J
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	n = c
	u = s
t:
	aQ = m.G1
	if aQ|u == 0 {
		d = n >> 1
		goto u
	}
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	ab = K
w:
	d = ab
u:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	L = n
	v = u
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	N = L
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	ap = N
C:
	y = ap
c:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	p = y
	z = d
	A = v
	B = h
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = av
	f = az
	j = aw
	T = ax
	k = ay
	goto f
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = G
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = F
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto h
i:
	g = T
	goto j
k:
	if g != 0 {
		p = c
		z = j
		A = g
		B = k
		goto b
	}
	if c&3 != 0 {
		p = c
		z = j
		A = g
		B = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		p = c
		z = j
		A = g
		B = k
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	H = V
	s = V
	h = U
	goto l
m:
	t = H
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17887064 {
		K = t
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if I != 0 {
		t = I
		goto H
	}
	J = I
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, s, 17887064)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = c
		D = J
		E = s
		F = h
		G = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	X = c + 20
	if h&1 != 0 {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aP
J:
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	n = Z
	u = base.B2i32(Z&1 == 0)
	goto t
I:
	Y = X
	goto J
v:
	m.StepsLeft = b - 1
	aS = Fn4175(m, n)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aT = m.G1
	if aT == aa {
		C = n
		D = K
		E = u
		F = h
		G = aa
		goto a
	}
	ab = aS
	goto w
x:
	ac = 2
	L = ac
	v = base.B2i32(f == ac)
	goto y
z:
	if v != 0 {
		y = L
		goto c
	}
	if f&1 != 0 {
		goto K
	}
L:
	ad = 0
	ae = base.B2i32(d+1073741824 < ad)
	if ae == ad {
		goto M
	}
	N = ae
	goto A
K:
	if f>>1 < d {
		y = f
		goto c
	}
	goto L
M:
	af = 1
	m.StepsLeft = b
	return d<<(uint(af)%32) | af
B:
	O = 0
	aX = m.G1
	if aX == 2 {
		goto N
	}
	o = d
	ag = O
	ah = O
O:
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	ai = O
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	w = ag
	x = ah
S:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(ai == ak) != 0 {
		goto T
	}
	e = w
U:
	bh = m.G1
	if bh == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		C = N
		D = d
		E = v
		F = h
		G = 2
		goto a
	}
	ap = ao
	goto C
N:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	o = a2
	ag = a3
	ah = a4
	goto O
W:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	ao = 0
	goto d
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto Q
R:
	aj = o >> 31
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	w = bd
	x = aj ^ o - aj
	goto S
T:
	Q = 1
	m.StepsLeft = b - 1
	bf = Fn1529(m, w, Q, Q)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == Q {
		goto W
	}
	e = bf
	goto U
V:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&16384 != 0 {
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = x
	am = R
	an = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if o < 0 {
		goto Z
	}
aa:
	ao = e
	goto d
X:
	al = R&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = x
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto aa
D:
	m.StepsLeft = b
	return y
E:
	m.StepsLeft = b - 1
	Fn2296(m, p, 16778210)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		C = p
		D = z
		E = A
		F = B
		G = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2266(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a8, a9, ba, bb, bc, u, bd, be, bf, bg, c, d, ap, aq, bh int32
	var bi, bj, bk, bl, bm, bn, o, bo, bp, ar, as, N, bq, O, at, P int32
	var au, br, v, bs, Q, bt, bu, av, bv, aw, bw, R, ax, ay, w, az int32
	var f, x, aA, bx, by, bz, aB, bA, p, bB, aC, aD, aE, bC, bD, bE int32
	var bF, bG, y, bH, bI, bJ, bK, S, T, U, V, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, aF, aG, bT, bU, q, bV, bW, bX, bY, bZ, b0, b1, z int32
	var b2, b3, b4, aH, b5, r, b6, b7, A, b8, B, b9, ca, cb, cc, cd int32
	var j, ce, cf, cg, ch, ci, cj, W, C, X, s, Y, aI, ck, cl, cm int32
	var cn, co, cp, cq, Z, cr, cs, h, aa, D, ab, t, ct, aJ, ac, cu int32
	var aK, aL, cv, cw, ad, cx, aM, ae, af, cy, cz, aN, cA, aO, cB, aP int32
	var aQ, aR, aS, cC, cD, cE, cF, cG, cH, k, cI, cJ, cK, aT, aU, cL int32
	var aV, cM, ag, ah, l, cN, cO, cP, E, F, cQ, ai, cR, cS, cT, cU int32
	var cV, aj, cW, cX, cY, g, aW, aX, cZ, c0, c1, c2, c3, c4, c5, ak int32
	var c6, aY, c7, aZ, c8, G, n, c9, a0, da, db, e, dc, dd, de, a1 int32
	var al, df, a2, dg, dh, a3, a4, a5, a6, di, dj, dk, dl, dm, dn, am int32
	var do, dp, dq, an, dr, ao, ds, dt, a7, du, dv, dw, H, I, J, K int32
	var dx, dy, dz, dA, dB, dC, L, dD, dE, dF int32
	_ = du
	i = 0
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	c = l0
	d = l1
	ap = i
	aq = i
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	o = i
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	w = ap
	az = i
	f = aq
	x = i
	aA = i
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	p = w
q:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(o == aC) != 0 {
		goto r
	}
	r = c
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	A = d
u:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	aV = r
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	ag = aV
	ah = A
	l = p
c:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	E = ag
	F = ah
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ao = F
B:
	ds = m.G1
	if ds == 0 {
		goto C
	}
D:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
d:
	dw = m.G1
	if dw == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = bd
	d = be
	ap = bg
	aq = bf
	goto k
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = K
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	m.StepsLeft = b
	return
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = bn
	goto m
n:
	bp = m.G0
	ar = bp - 16
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&2048 != 0 {
		goto H
	}
	N = 0
	bq = m.G0
	O = bq - 16
	m.G0 = O
	at = *(*int32)(unsafe.Add(a, _consts[36]))
	if at == N {
		goto I
	}
	v = at
J:
	if v != 0 {
		goto K
	}
L:
	Q = v
e:
	m.StepsLeft = b - 1
	bt = Fn2724(m, Q)
	a = m.M
	b = m.StepsLeft
	av = bt
M:
	m.StepsLeft = b - 1
	Fn2818(m, av, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + 16
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bv
N:
	if aw&8192 != 0 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	R = bw
P:
	ax = *(*int32)(unsafe.Add(a, uint32(R+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = R
	az = ay & 8192
	f = ar
	x = ax
	aA = ay
	goto o
H:
	aw = as
	goto N
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(v+328)))
	av = bu
	goto M
I:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	if P == 0 {
		Q = N
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if au == 0 {
		Q = N
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(au+12)))
	v = br
	goto J
K:
	bs = *(*int32)(unsafe.Add(a, _consts[37]))
	if bs == 0 {
		goto Q
	}
	goto L
O:
	R = c + 12
	goto P
p:
	if az == 0 {
		goto R
	}
	if int32(uint32(aA)>>15)&127 <= d {
		ag = c
		ah = d
		l = w
		goto c
	}
	aB = x + 12
S:
	bA = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	p = bA
	goto q
R:
	by = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if by <= d {
		ag = c
		ah = d
		l = w
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x+20)))
	aB = bz
	goto S
r:
	aD = 2
	aE = 0
	bC = m.G1
	if bC == aD {
		goto T
	}
	S = c
	T = aD
	U = d
	V = aE
U:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto V
	}
	aF = aE
W:
	if base.B2i32(bL == 0)|base.B2i32(aF == 0) != 0 {
		goto X
	}
	q = V
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b5 = m.G1
	if b5 == 1 {
		H = c
		I = d
		J = p
		K = 0
		goto a
	}
	r = aH
	goto s
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = bH
	T = bI
	U = bJ
	V = bK
	goto U
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aG
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	aH = 0
	goto f
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aF = bS
	goto W
X:
	aG = 0
	m.StepsLeft = b - 1
	bT = Fn2739(m, aG, 20506, 16)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	q = bT
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = U
	*(*int32)(unsafe.Add(a, uint32(q+8))) = T
	*(*int32)(unsafe.Add(a, uint32(q+4))) = S
	aH = q
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	b7 = *(*int32)(unsafe.Add(a, _consts[38]))
	A = b7
	goto u
v:
	B = 0
	b9 = m.G1
	if b9 == 2 {
		goto ab
	}
	W = p
	C = A
	X = B
	s = 1445
	Y = r
	aI = B
ac:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	Z = B
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	D = W
	ab = X
	t = aI
ag:
	ct = m.G1
	if D != 0 {
		goto ah
	}
	aJ = 1
ai:
	ac = 0
	cu = m.G1
	if base.B2i32(cu == ac)|base.B2i32(Z == ac) != 0 {
		goto aj
	}
	aK = ac
ak:
	if aK != 0 {
		goto al
	}
	ad = ab
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	ae = D
	af = C
ao:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(Z == 1) != 0 {
		goto ap
	}
	aO = s
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cL = m.G1
	if cL == aU {
		H = r
		I = A
		J = p
		K = aU
		goto a
	}
	aV = aT
	goto w
ab:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = ce
	C = cf
	X = cg
	s = ch
	Y = ci
	aI = cj
	goto ac
h:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aT = 0
	goto g
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	Z = cq
	goto ae
af:
	cs = m.G0
	h = cs - 32
	m.G0 = h
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	D = base.B2i32(s == aa)
	ab = aa
	t = h
	goto ag
ah:
	aJ = ct
	goto ai
aj:
	aK = aJ
	goto ak
al:
	aL = 0
	m.StepsLeft = b - 1
	cv = Fn4687(m, s, Y, aL, -1)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aP = D
		aQ = C
		aR = ab
		aS = aL
		goto h
	}
	ad = cv
	goto am
an:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aM
	ae = t + 8
	af = aM
	goto ao
ap:
	m.StepsLeft = b - 1
	cz = Fn7057(m, 3995, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cA = m.G1
	if cA == aN {
		aP = ae
		aQ = af
		aR = ad
		aS = aN
		goto h
	}
	aO = cz
	goto aq
ar:
	m.G0 = t + 32
	aT = aO
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
y:
	cO = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	E = cP
	F = cO
	goto z
A:
	ai = 0
	cR = m.G1
	if cR == 2 {
		goto as
	}
	g = F
	aW = ai
	aX = ai
at:
	cZ = m.G1
	if cZ == 2 {
		goto au
	}
	ak = ai
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	G = aW
	n = aX
ax:
	c9 = m.G1
	a0 = 0
	if base.B2i32(c9 == a0)|base.B2i32(ak == a0) != 0 {
		goto ay
	}
	e = G
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	al = g
aB:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ak == 1) != 0 {
		goto aC
	}
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dr = m.G1
	if dr == 1 {
		H = E
		I = F
		J = l
		K = 2
		goto a
	}
	ao = an
	goto B
as:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g = cW
	aW = cY
	aX = cX
	goto at
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a6
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = n
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	an = 0
	goto b
au:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ak = c5
	goto av
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY&8192 != 0 {
		goto aF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aZ = c7
aG:
	c8 = *(*int32)(unsafe.Add(a, _consts[33]))
	G = c8
	n = aZ
	goto ax
aF:
	aZ = int32(uint32(aY)>>15) & 127
	goto aG
ay:
	m.StepsLeft = b - 1
	da = Fn1339(m, G, n)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		a4 = g
		a5 = G
		a6 = 0
		goto i
	}
	e = da
	goto az
aA:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dd&32 != 0 {
		goto aH
	}
	de = *(*int32)(unsafe.Add(a, uint32(g+20)))
	a1 = de
aI:
	al = a1
	goto aB
aH:
	a1 = g + 12
	goto aI
aC:
	m.StepsLeft = b - 1
	Fn1343(m, e, 0, n, al, e)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dg = m.G1
	if dg == a2 {
		a4 = al
		a5 = e
		a6 = a2
		goto i
	}
	goto aD
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = n
		an = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3&-4161537 | n<<15
	an = e
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	goto D
E:
	a7 = 1
	m.StepsLeft = b - 1
	du = Fn6899(m, E, 3569, a7, f)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == a7 {
		H = E
		I = ao
		J = l
		K = 3
		goto a
	}
	goto d
F:
	m.G0 = f + 16
	goto G
}
func Fn2283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, f, e, c int32
	var ab, ac, p, aQ, aR, aS, aT, aU, aV, aW, i, aX, aY, ad, ae, aZ int32
	var af, ag, ah, ai, a0, N, a1, q, d, a2, a3, D, a4, aj, j, a5 int32
	var a6, a7, a8, a9, r, ba, bb, bc, bd, be, k, ak, al, am, an, bf int32
	var bg, bh, bi, bj, bk, bl, ao, bm, bn, O, E, bo, bp, ap, aq, P int32
	var Q, s, R, ar, bq, F, br, bs, as, at, G, H, bt, au, bu, av int32
	var bv, bw, aw, bx, by, bz, S, ax, bA, bB, ay, t, bC, bD, bE, bF int32
	var bG, bH, bI, u, bJ, bK, bL, az, bM, I, bN, bO, g, bP, bQ, aA int32
	var bR, l, bS, bT, J, n, bU, bV, bW, v, bX, K, bY, T, L, bZ int32
	var b0, U, V, W, X, Y, b1, aB, aC, Z, aD, aE, b2, b3, aa, b4 int32
	var b5, b6, w, x, y, z, A, B, b7, b8, b9, ca, cb, cc, o, cd int32
	var ce, cf int32
	C = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	f = l0
	e = l1
	c = 1
	ab = C
	ac = C
	p = C
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	i = C
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	q = ab
	d = ac
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	D = q
n:
	a4 = m.G1
	aj = 0
	if base.B2i32(a4 == aj)|base.B2i32(i == aj) != 0 {
		goto o
	}
	I = D
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	g = p
r:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	l = e
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	J = f
	n = I
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	v = J
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	L = c
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	U = v
	V = l
	W = L
	X = n
	Y = g
c:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	aB = U
	aC = V
	Z = W
	aD = X
	aE = Y
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	aa = Z
F:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
	}
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aP
	e = aL
	c = aK
	ab = aM
	ac = aN
	p = aO
	goto h
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = B
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	i = aW
	goto j
k:
	aY = m.G0
	ad = 16
	ae = aY - ad
	m.G0 = ae
	aZ = m.G0
	af = *(*int32)(unsafe.Add(a, _consts[36]))
	if af != 0 {
		N = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aZ-ad)+12)) = ag
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	if ai == ah {
		N = ah
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	N = a0
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(N+312)))
	q = base.B2i32(a1&-3 == 0)
	d = ae
	goto l
m:
	if q != 0 {
		U = f
		V = e
		W = c
		X = q
		Y = p
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[39]))
	if int32(uint32(a3)>>(uint(c)%32))&1 != 0 {
		U = f
		V = e
		W = c
		X = q
		Y = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	D = d + 12
	goto n
o:
	j = 0
	a5 = m.G1
	if a5 == 2 {
		goto J
	}
	k = D
	ak = j
	al = j
	am = j
	an = j
K:
	bf = m.G1
	if bf == 2 {
		goto L
	}
	ao = j
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	P = ak
	Q = al
	s = am
	R = an
	ar = j
O:
	bq = m.G1
	if bq == 0 {
		goto P
	}
	G = P
	H = Q
Q:
	bt = m.G1
	if H != 0 {
		goto R
	}
	au = 1
S:
	if au != 0 {
		goto T
	}
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	ay = s
W:
	t = ay
b:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bM = m.G1
	if bM == 1 {
		w = f
		x = e
		y = c
		z = D
		A = p
		B = 0
		goto a
	}
	I = az
	goto p
J:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = ba
	ak = bb
	al = be
	am = bc
	an = bd
	goto K
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = R
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	az = 0
	goto e
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = bl
	goto M
N:
	bn = m.G0
	O = bn - 16
	m.G0 = O
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = E
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	bp = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ap = bo + bp<<2
	aq = *(*int32)(unsafe.Add(a, uint32(E+8)))
	P = aq
	Q = ap
	s = 0
	R = O
	ar = base.B2i32(uint32(ap) <= uint32(aq))
	goto O
P:
	if ar == 0 {
		goto Z
	}
aa:
	if k == 0 {
		t = s
		goto b
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	t = at
	goto b
ab:
	G = F
	H = base.B2i32(k == 0)
	goto Q
Z:
	F = P
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs&128 == 0 {
		goto ab
	}
	as = F + 28
	if uint32(as) < uint32(Q) {
		F = as
		goto ac
	}
	goto aa
R:
	au = bt
	goto S
T:
	bu = m.G1
	av = 0
	if base.B2i32(bu == av)|base.B2i32(ao == av) != 0 {
		goto ad
	}
	aw = H
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
ag:
	goto U
ad:
	m.StepsLeft = b - 1
	bv = Fn7317(m, G)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto Y
	}
	aw = bv
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	goto ag
V:
	bz = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	S = Fn3941(m, bz)
	a = m.M
	b = m.StepsLeft
	if S == 2 {
		t = s
		goto b
	}
	ax = S + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if bA&32 == 0 {
		t = ax
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bB
	goto W
X:
	m.G0 = R + 16
	az = t
	goto e
q:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = bO
	goto r
s:
	m.StepsLeft = b - 1
	bQ = Fn2276(m, 0, I, g, f, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bR = m.G1
	if bR == aA {
		w = f
		x = e
		y = c
		z = I
		A = g
		B = aA
		goto a
	}
	l = bQ
	goto t
u:
	bT = *(*int32)(unsafe.Add(a, _consts[40]))
	J = bT
	n = d + 12
	goto v
w:
	m.StepsLeft = b - 1
	bV = Fn5738(m, J, c, n)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = J
		x = l
		y = c
		z = n
		A = g
		B = 2
		goto a
	}
	v = bV
	goto x
y:
	if v == 0 {
		aB = v
		aC = l
		Z = c
		aD = n
		aE = g
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K == 0 {
		T = 2
		goto f
	}
	if K&1 != 0 {
		T = K<<8 | 14
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn6218(m, K)
	a = m.M
	b = m.StepsLeft
	T = bY
f:
	L = T
	goto z
A:
	m.StepsLeft = b - 1
	Fn2278(m, l, L)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		w = v
		x = l
		y = L
		z = n
		A = g
		B = 3
		goto a
	}
	goto B
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = b3
	goto F
G:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16882936, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		w = aB
		x = aC
		y = aa
		z = aD
		A = aE
		B = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2296(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a6, a7, a8, a9, ba, p, bb, bc, bd, be, q, J, ax, ay, bf int32
	var bg, bh, bi, bj, bk, bl, K, bm, bn, az, bo, k, L, bp, aA, bq int32
	var br, bs, bt, bu, bv, bw, f, bx, by, bz, bA, bB, bC, bD, r, bE int32
	var bF, aB, aC, bG, bH, bI, bJ, bK, N, bL, bM, bN, s, g, aD, bO int32
	var bP, bQ, bR, bS, bT, bU, t, bV, bW, O, c, bX, aE, P, bY, aF int32
	var bZ, b0, u, b1, b2, b3, v, b4, b5, aG, b6, Q, b7, w, R, b8 int32
	var b9, ca, aH, cb, S, T, U, cc, cd, ce, cf, cg, ch, V, ci, cj int32
	var ck, aI, cl, W, cm, X, cn, aJ, co, cp, cq, cr, cs, Y, ct, cu int32
	var cv, x, h, aK, cw, cx, cy, cz, cA, cB, cC, y, cD, cE, Z, d int32
	var cF, aL, aa, cG, aM, cH, cI, z, cJ, cK, cL, A, cM, cN, aN, cO int32
	var ab, cP, B, ac, cQ, cR, cS, aO, cT, ad, ae, af, cU, cV, cW, cX int32
	var cY, cZ, ag, c0, c1, c2, aP, aQ, c3, ah, c4, ai, c5, aR, c6, c7 int32
	var c8, c9, da, aj, db, dc, dd, C, i, aS, de, df, dg, dh, di, dj int32
	var dk, D, dl, dm, ak, e, dn, aT, al, do, aU, dp, dq, E, dr, ds int32
	var dt, F, du, dv, aV, dw, am, dx, G, an, dy, dz, dA, aW, dB, ao int32
	var ap, aq, dC, dD, dE, dF, dG, dH, ar, dI, dJ, dK, aX, dL, as, dM int32
	var j, dN, aY, l, H, dO, aZ, at, dP, a0, a1, au, av, dQ, dR, dS int32
	var dT, dU, a2, dV, dW, dX, dY, dZ, n, d0, aw, d1, d2, a3, d3, d4 int32
	var a4, a5, d5, d6, d7, d8, d9, ea, I, eb, ec, ed int32
	o = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	q = l0
	J = l1
	ax = o
	ay = o
p:
	bf = m.G1
	if bf == 2 {
		goto q
	}
	K = o
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	k = ax
	L = ay
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(K == aA) != 0 {
		goto u
	}
	aw = q
v:
	d1 = m.G1
	if d1 == 0 {
		goto w
	}
x:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 1) != 0 {
		goto y
	}
z:
	d4 = m.G1
	if d4 == 0 {
		goto A
	}
	m.StepsLeft = b
	return
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bb
	J = be
	ax = bc
	ay = bd
	goto p
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = a5
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = L
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto r
s:
	bn = m.G0
	az = bn - 16
	m.G0 = az
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	k = az
	L = bo
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto B
	}
	f = q
C:
	bx = m.G1
	if bx == 2 {
		goto D
	}
	r = o
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(r == aB) != 0 {
		goto H
	}
	W = f
I:
	cm = m.G1
	if cm == 0 {
		n = W
		goto a
	}
	X = W
J:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(r == 1) != 0 {
		goto K
	}
	ah = X
L:
	c4 = m.G1
	if c4 == 0 {
		n = ah
		goto a
	}
	ai = ah
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(r == 2) != 0 {
		goto N
	}
	as = ai
O:
	dM = m.G1
	if dM == 0 {
		n = as
		goto a
	}
	j = as
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d0 = m.G1
	if d0 == 1 {
		a4 = q
		a5 = 0
		goto g
	}
	aw = n
	goto v
B:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto C
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + a2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = au
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + a2
	n = 0
	goto a
D:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	r = bD
	goto E
F:
	switch f {
	case 0:
	default:
		j = f
		goto P
	case 2:
		X = f
		goto J
	case 6:
		ai = f
		goto M
	}
	goto G
H:
	aC = 0
	bG = m.G1
	if bG == 2 {
		goto R
	}
	s = 16855421
	g = 5
	aD = aC
S:
	bO = m.G1
	if bO == 2 {
		goto T
	}
	t = aC
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	c = aD
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	P = s
Y:
	bY = m.G1
	aF = 0
	if base.B2i32(bY == aF)|base.B2i32(t == aF) != 0 {
		goto Z
	}
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	u = P
h:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	v = u
ad:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(t == 1) != 0 {
		goto ae
	}
	Q = v
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	w = Q
	R = g
ah:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 2) != 0 {
		goto ai
	}
	aH = w
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = m.G1
	if cl == 1 {
		au = f
		av = 0
		goto c
	}
	W = aI
	goto I
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = bL
	g = bN
	aD = bM
	goto S
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = U
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aI = 0
	goto i
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	t = bU
	goto U
V:
	bW = m.G0
	O = bW - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1610612736
	c = O
	goto W
X:
	if s != 0 {
		u = s
		goto h
	}
	aE = 16974672
	if g == 0 {
		u = aE
		goto h
	}
	P = aE
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		S = P
		T = g
		U = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(b3)
	v = c + 4
	goto ad
ae:
	m.StepsLeft = b - 1
	b5 = Fn5803(m, v)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b6 = m.G1
	if b6 == aG {
		S = v
		T = g
		U = aG
		goto d
	}
	Q = b5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	w = c + 4
	R = c + 30
	goto ah
ai:
	m.StepsLeft = b - 1
	b9 = Fn5787(m, 18651696, w, R)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		S = w
		T = R
		U = 2
		goto d
	}
	aH = b9
	goto aj
ak:
	m.G0 = c + 32
	aI = aH
	goto i
K:
	aJ = 0
	co = m.G1
	if co == 2 {
		goto al
	}
	x = 16835561
	h = 3
	aK = aJ
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	y = aJ
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	d = aK
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	aa = x
as:
	cG = m.G1
	aM = 0
	if base.B2i32(cG == aM)|base.B2i32(y == aM) != 0 {
		goto at
	}
au:
	cI = m.G1
	if cI == 0 {
		goto av
	}
	z = aa
j:
	cJ = m.G1
	if cJ == 0 {
		goto aw
	}
	A = z
ax:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(y == 1) != 0 {
		goto ay
	}
	ab = A
az:
	cP = m.G1
	if cP == 0 {
		goto aA
	}
	B = ab
	ac = h
aB:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 2) != 0 {
		goto aC
	}
	aO = B
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = 1
	c3 = m.G1
	if c3 == aQ {
		au = X
		av = aQ
		goto c
	}
	ah = aP
	goto L
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = ct
	h = cv
	aK = cu
	goto am
e:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	aP = 0
	goto k
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	y = cC
	goto ao
ap:
	cE = m.G0
	Z = cE - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 1610612736
	d = Z
	goto aq
ar:
	if x != 0 {
		z = x
		goto j
	}
	aL = 16974672
	if h == 0 {
		z = aL
		goto j
	}
	aa = aL
	goto as
at:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		ad = aa
		ae = h
		af = 0
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	cK = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cK
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(cL)
	A = d + 4
	goto ax
ay:
	m.StepsLeft = b - 1
	cN = Fn5803(m, A)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cO = m.G1
	if cO == aN {
		ad = A
		ae = h
		af = aN
		goto e
	}
	ab = cN
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	B = d + 4
	ac = d + 30
	goto aB
aC:
	m.StepsLeft = b - 1
	cR = Fn5787(m, 18651696, B, ac)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ad = B
		ae = ac
		af = 2
		goto e
	}
	aO = cR
	goto aD
aE:
	m.G0 = d + 32
	aP = aO
	goto k
N:
	aR = 0
	c6 = m.G1
	if c6 == 2 {
		goto aF
	}
	C = 16849923
	i = 4
	aS = aR
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	D = aR
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	e = aS
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	al = C
aM:
	do = m.G1
	aU = 0
	if base.B2i32(do == aU)|base.B2i32(D == aU) != 0 {
		goto aN
	}
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	E = al
l:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	F = E
aR:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(D == 1) != 0 {
		goto aS
	}
	am = F
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	G = am
	an = i
aV:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(D == 2) != 0 {
		goto aW
	}
	aW = G
aX:
	dB = m.G1
	if dB == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dL = m.G1
	if dL == 1 {
		au = ai
		av = 2
		goto c
	}
	as = aX
	goto O
aF:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	dc = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = db
	i = dd
	aS = dc
	goto aG
f:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aq
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = e
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	aX = 0
	goto m
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	D = dk
	goto aI
aJ:
	dm = m.G0
	ak = dm - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 1610612736
	e = ak
	goto aK
aL:
	if C != 0 {
		E = C
		goto l
	}
	aT = 16974672
	if i == 0 {
		E = aT
		goto l
	}
	al = aT
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ao = al
		ap = i
		aq = 0
		goto f
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	ds = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ds
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+30)) = uint16(dt)
	F = e + 4
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn5803(m, F)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dw = m.G1
	if dw == aV {
		ao = F
		ap = i
		aq = aV
		goto f
	}
	am = dv
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	G = e + 4
	an = e + 30
	goto aV
aW:
	m.StepsLeft = b - 1
	dz = Fn5787(m, 18651696, G, an)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		ao = G
		ap = an
		aq = 2
		goto f
	}
	aW = dz
	goto aX
aY:
	m.G0 = e + 32
	aX = aW
	goto m
Q:
	if j == 0 {
		goto n
	}
	if j&3 != 0 {
		goto n
	}
	l = j + 4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 0 {
		goto aZ
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if dO&8220 != 0 {
		goto a0
	}
	a0 = H
a1:
	a1 = a0
a2:
	n = a1
	goto a
n:
	switch j {
	case 0:
		l = 18650180
		goto b
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if j&1 != 0 {
		goto a5
	}
	aY = 18651740
a6:
	l = aY
	goto b
a4:
	l = 18650176
	goto b
a3:
	l = 18650172
	goto b
a5:
	aY = 18650108
	goto a6
aZ:
	a1 = 0
	goto a2
a0:
	aZ = H
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if dP&8220 != 0 {
		aZ = at
		goto a7
	}
	a0 = at
	goto a1
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn2269(m, L, 16931392, k)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	d3 = m.G1
	if d3 == a3 {
		a4 = aw
		a5 = a3
		goto g
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, a5, d int32
	var h, q, i, am, an, ao, ap, a6, a7, a8, a9, ba, bb, bc, r, bd int32
	var be, aq, bf, ar, as, at, au, av, aw, c, k, l, s, bg, ax, n int32
	var t, bh, ay, O, bi, az, aA, o, bj, aB, P, bk, aC, u, bl, bm int32
	var bn, bo, bp, v, bq, br, bs, bt, g, aD, aE, aF, bu, bv, bw, bx int32
	var by, bz, bA, aG, bB, bC, Q, aH, p, bD, bE, R, w, S, T, bF int32
	var aI, bG, bH, x, bI, aJ, bJ, bK, U, bL, bM, bN, bO, bP, bQ, y int32
	var bR, bS, bT, aK, bU, z, bV, bW, A, bX, bY, bZ, b0, b1, b2, B int32
	var b3, b4, b5, b6, C, V, W, D, b7, b8, b9, ca, cb, cc, cd, E int32
	var ce, cf, aL, cg, aM, ch, ci, F, cj, ck, aN, cl, X, cm, cn, co int32
	var Y, Z, cp, cq, cr, cs, ct, cu, G, cv, cw, cx, aO, cy, cz, aP int32
	var aa, cA, cB, ab, ac, cC, cD, cE, cF, cG, cH, H, cI, cJ, cK, cL int32
	var I, ad, ae, J, cM, cN, cO, cP, cQ, cR, cS, K, cT, cU, aQ, cV int32
	var aR, cW, cX, L, cY, cZ, aS, c0, af, c1, c2, c3, ag, ah, c4, c5 int32
	var c6, c7, c8, c9, N, da, db, dc, dd, de, ai, aj, ak, al, df, dg int32
	var dh, di, dj, dk, f, dl, dm, dn int32
	j = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	d = l0
	h = l1
	q = l2
	i = l3
	am = j
	an = j
	ao = j
	ap = j
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	r = j
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	c = am
	k = an
	l = ao
	s = ap
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	o = d
q:
	bj = m.G1
	if k != 0 {
		goto r
	}
	aB = 1
s:
	P = 0
	bk = m.G1
	if base.B2i32(bk == P)|base.B2i32(r == P) != 0 {
		goto t
	}
	aC = P
u:
	if aC != 0 {
		goto v
	}
	z = k
w:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	A = o
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	aP = A
	aa = z
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	ab = aP
	ac = h
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	de = m.G1
	if de == 0 {
		goto H
	}
	m.StepsLeft = b
	return
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 32
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aY
	h = a5
	q = aZ
	i = a0
	am = a1
	an = a2
	ao = a3
	ap = a4
	goto k
c:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = al
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 32
	m.StepsLeft = b
	return
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto m
n:
	be = m.G0
	aq = be + -64
	m.G0 = aq
	bf = *(*int32)(unsafe.Add(a, _consts[41]))
	if d != 0 {
		goto I
	}
	ar = 16855421
J:
	if d == 6 {
		goto K
	}
	as = ar
L:
	if d == 2 {
		goto M
	}
	at = as
N:
	if i != 0 {
		goto O
	}
	au = 16855421
P:
	if i == 6 {
		goto Q
	}
	av = au
R:
	if i == 2 {
		goto S
	}
	aw = av
T:
	c = aq
	k = aw
	l = at
	s = bf
	goto o
I:
	ar = 0
	goto J
K:
	as = 16849923
	goto L
M:
	at = 16835561
	goto N
O:
	au = 0
	goto P
Q:
	av = 16849923
	goto R
S:
	aw = 16835561
	goto T
p:
	if l != 0 {
		aP = d
		aa = k
		goto C
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	n = d + 4
a:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t == 0 {
		goto U
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bh&8220 != 0 {
		goto V
	}
	az = t
W:
	aA = az
X:
	o = aA
	goto q
f:
	switch d {
	case 0:
		n = 18650180
		goto a
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	ax = 18651740
ab:
	n = ax
	goto a
Z:
	n = 18650176
	goto a
Y:
	n = 18650172
	goto a
aa:
	ax = 18650108
	goto ab
U:
	aA = 0
	goto X
V:
	ay = t
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bi&8220 != 0 {
		ay = O
		goto ac
	}
	az = O
	goto W
r:
	aB = bj
	goto s
t:
	aC = aB
	goto u
v:
	u = 0
	bl = m.G1
	if bl == 2 {
		goto ad
	}
	g = i
	aD = u
	aE = u
	aF = u
ae:
	bu = m.G1
	if bu == 2 {
		goto af
	}
	aG = u
ag:
	bB = m.G1
	if bB == 0 {
		goto ah
	}
	R = g
	w = aD
	S = aE
	T = aF
ai:
	bF = m.G1
	aI = 0
	if base.B2i32(bF == aI)|base.B2i32(aG == aI) != 0 {
		goto aj
	}
	x = w
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = m.G1
	if bU == 1 {
		ai = o
		aj = h
		ak = k
		al = 0
		goto c
	}
	z = aK
	goto w
ad:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g = bq
	aD = br
	aE = bt
	aF = bs
	goto ae
am:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	aK = 0
	goto g
af:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aG = bA
	goto ag
ah:
	bC = m.G0
	Q = bC - 16
	m.G0 = Q
	if g == 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	p = g + 4
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	bE = Fn4330(m, bD)
	a = m.M
	b = m.StepsLeft
	R = 0
	w = bE
	S = Q + 15
	T = Q
	goto ai
h:
	switch g {
	case 0:
		p = 18650180
		goto b
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if g&1 != 0 {
		goto ap
	}
	aH = 18651740
aq:
	p = aH
	goto b
ao:
	p = 18650176
	goto b
an:
	p = 18650172
	goto b
ap:
	aH = 18650108
	goto aq
aj:
	m.StepsLeft = b - 1
	bG = Fn6704(m, w, S, 3896)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto am
	}
	x = bG
	goto ak
al:
	if x == 2 {
		U = R
		goto i
	}
	aJ = x + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bJ&32 == 0 {
		U = aJ
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	U = bK
i:
	m.G0 = T + 16
	aK = U
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	A = bW
	goto y
z:
	bY = m.G1
	if bY == 2 {
		goto ar
	}
	C = s
	V = A
	W = 16931309
	D = c
as:
	b7 = m.G1
	if b7 == 2 {
		goto at
	}
	E = 0
au:
	ce = m.G1
	if ce == 0 {
		goto av
	}
aw:
	cg = m.G1
	aM = 0
	if base.B2i32(cg == aM)|base.B2i32(E == aM) != 0 {
		goto ax
	}
	F = C
ay:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(E == 1) != 0 {
		goto az
	}
	X = F
aA:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(E == 2) != 0 {
		goto aB
	}
aC:
	co = m.G1
	if co == 0 {
		goto aD
	}
aE:
	aO = 1
	cy = m.G1
	if cy == aO {
		ai = A
		aj = h
		ak = z
		al = aO
		goto c
	}
	goto A
ar:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = b3
	V = b4
	W = b5
	D = b6
	goto as
d:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	goto aE
at:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	E = cd
	goto au
av:
	cf = m.G0
	aL = cf - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = D
	goto aw
ax:
	m.StepsLeft = b - 1
	ch = Fn5713(m, C, W, D)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		Y = C
		Z = 0
		goto d
	}
	F = ch
	goto ay
az:
	m.StepsLeft = b - 1
	ck = Fn2273(m, V, F)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cl = m.G1
	if cl == aN {
		Y = F
		Z = aN
		goto d
	}
	X = ck
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2398(m, X)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		Y = X
		Z = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = cB
	ac = c + 32
	goto E
F:
	cD = m.G1
	if cD == 2 {
		goto aF
	}
	I = s
	ad = ab
	ae = 16931267
	J = ac
aG:
	cM = m.G1
	if cM == 2 {
		goto aH
	}
	K = 0
aI:
	cT = m.G1
	if cT == 0 {
		goto aJ
	}
aK:
	cV = m.G1
	aR = 0
	if base.B2i32(cV == aR)|base.B2i32(K == aR) != 0 {
		goto aL
	}
	L = I
aM:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(K == 1) != 0 {
		goto aN
	}
	af = L
aO:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(K == 2) != 0 {
		goto aP
	}
aQ:
	c3 = m.G1
	if c3 == 0 {
		goto aR
	}
aS:
	dd = m.G1
	if dd == 1 {
		ai = ab
		aj = ac
		ak = aa
		al = 2
		goto c
	}
	goto G
aF:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cI
	ad = cJ
	ae = cK
	J = cL
	goto aG
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ah
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = J
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	goto aS
aH:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	K = cS
	goto aI
aJ:
	cU = m.G0
	aQ = cU - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = J
	goto aK
aL:
	m.StepsLeft = b - 1
	cW = Fn5713(m, I, ae, J)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ag = I
		ah = 0
		goto e
	}
	L = cW
	goto aM
aN:
	m.StepsLeft = b - 1
	cZ = Fn2273(m, ad, L)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c0 = m.G1
	if c0 == aS {
		ag = L
		ah = aS
		goto e
	}
	af = cZ
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2398(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ag = af
		ah = 2
		goto e
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2340(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, j, ap, aq, ar, as, at, g, G, P, e int32
	var f, au, av, aw, ax, ay, az, aA, k, aB, aC, r, aD, Q, aE, aF int32
	var c, aG, aH, s, R, aI, aJ, aK, aL, aM, aN, S, aO, aP, t, H int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, T, aY, aZ, U, a0, a1, a2, a3 int32
	var a4, a5, a6, V, a7, a8, a9, W, X, ba, d, bb, h, bc, bd, Y int32
	var Z, aa, l, u, v, ab, be, w, bf, n, bg, I, J, K, bh, bi int32
	var bj, L, N, bk, O, ac, o, x, y, p, bl, bm, z, bn, bo, bp int32
	var ad, ae, af, bq, ag, br, ah, bs, ai, aj, bt, A, B, C, D, E int32
	var F, bu, bv, bw, bx, by, bz, q, bA, bB, bC int32
	i = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	g = l0
	G = i
	P = i
	e = i
	f = i
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	k = i
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	r = P
i:
	aD = m.G1
	Q = 0
	if base.B2i32(aD == Q)|base.B2i32(k == Q) != 0 {
		goto j
	}
	c = G
k:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto l
	}
	s = base.B2i32(c != 10)
m:
	if s != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	aj = c
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = ap
	G = at
	P = aq
	e = ar
	f = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, _consts[42]))
	r = aC
	goto i
j:
	m.StepsLeft = b - 1
	aE = Fn6759(m, g, r, 10)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		A = g
		B = G
		C = r
		D = e
		E = f
		F = 0
		goto a
	}
	c = aE
	goto k
l:
	s = r
	goto m
n:
	R = aG
	goto o
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	d = g
t:
	bb = m.G1
	if bb != 0 {
		goto u
	}
	h = base.B2i32(d == 0)
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	aa = c
	l = h
	u = f
x:
	v = aa
	ab = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be != 0 {
		goto z
	}
	w = base.B2i32(v != 17888112)
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	J = v
	K = w
C:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	L = J
	N = K
G:
	bk = m.G1
	if bk == 0 {
		goto H
	}
	ac = L
I:
	o = ac
	x = l
	y = N
	p = u
b:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	z = d
K:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	ad = z
	ae = o
	af = p
O:
	bq = m.G1
	if bq != 0 {
		goto P
	}
	ag = ad + 20
	if af&1 != 0 {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = br
R:
	bs = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bs
S:
	aj = ai
	goto q
s:
	aJ = m.G1
	if aJ == 2 {
		goto T
	}
	t = g
	H = 3601
U:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto V
	}
	T = 0
W:
	if base.B2i32(aQ == 0)|base.B2i32(T == 0) != 0 {
		goto X
	}
	U = t
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	ba = m.G1
	if ba == X {
		A = g
		B = c
		C = s
		D = e
		E = f
		F = X
		goto a
	}
	d = W
	goto t
T:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = aO
	H = aP
	goto U
aa:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = H
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	W = 0
	goto c
V:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	T = aX
	goto W
X:
	m.StepsLeft = b - 1
	aY = Fn6759(m, t, H, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto aa
	}
	U = aY
	goto Y
Z:
	W = U
	goto c
u:
	h = s
	goto v
w:
	if h != 0 {
		o = c
		x = h
		y = e
		p = f
		goto b
	}
	if d&3 != 0 {
		o = c
		x = h
		y = e
		p = f
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&31 != 12 {
		o = c
		x = h
		y = e
		p = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Z = Y & -2
	aa = Z
	l = Z
	u = Y
	goto x
z:
	w = ab
	goto A
B:
	if w != 0 {
		L = v
		N = w
		goto G
	}
	n = l
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = base.B2i32(n == 17888112)
	if n == 17888112 {
		ad = d
		ae = n
		af = u
		goto O
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if I != 0 {
		n = I
		goto ab
	}
	J = I
	K = bg
	goto C
D:
	m.StepsLeft = b - 1
	Fn2295(m, l, 17888112)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		A = d
		B = J
		C = l
		D = K
		E = u
		F = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	O = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if O != 0 {
		v = O
		ab = N
		goto y
	}
	ac = O
	goto I
J:
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	z = bm
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, z, 16862093, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		A = z
		B = o
		C = x
		D = y
		E = p
		F = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ai = ae
	goto S
Q:
	ah = ag
	goto R
r:
	m.StepsLeft = b
	return aj
}
func Fn2432(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, b, X, Y int32
	var Z, k, e, aF, aG, aH, aI, aJ, aK, aL, p, aM, aN, aa, E, l int32
	var aO, F, aP, q, r, aQ, G, ab, H, aR, ac, I, aS, aT, aU, aV int32
	var aW, ad, aX, aY, ae, af, aZ, a0, a1, a2, a3, a4, a5, ag, a6, a7 int32
	var ah, a8, s, t, a9, ba, ai, u, bb, aj, bc, bd, ak, J, be, bf int32
	var bg, bh, bi, bj, bk, al, bl, bm, bn, am, bo, d, bp, bq, an, br int32
	var ao, h, v, bs, K, bt, w, n, o, bu, bv, ap, bw, x, bx, by int32
	var aq, i, y, z, A, ar, bz, as, L, N, O, P, B, bA, bB, bC int32
	var C, Q, bD, bE, bF, at, D, bG, R, S, T, U, V, W, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	f = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	b = l0
	X = f
	Y = f
	Z = f
	k = f
	e = f
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	p = f
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	E = X
	l = Z
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	q = E
	r = Y
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	H = q
q:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(p == ac) != 0 {
		goto r
	}
	d = r
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	h = H
	v = k
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	w = d
	n = v
	o = e
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	x = w
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	aq = h
A:
	i = aq
	y = x
	z = n
	A = o
a:
	if i != 0 {
		goto B
	}
	ar = b + 16
C:
	bz = m.G1
	if bz != 0 {
		goto D
	}
	as = ar
E:
	L = i
	N = y
	O = z
	P = A
	B = as
d:
	bA = m.G1
	if bA == 0 {
		goto F
	}
	C = B
	Q = L
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	at = C
I:
	D = at
b:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = az
	X = aA
	Y = aE
	Z = aB
	k = aC
	e = aD
	goto i
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = W
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	m.StepsLeft = c
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = aL
	goto k
l:
	aN = m.G0
	aa = aN - 16
	m.G0 = aa
	E = base.B2i32(b == 0)
	l = aa
	goto m
n:
	if E != 0 {
		D = b
		goto b
	}
	if b&3 != 0 {
		D = b
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = base.B2i32(F&31 != 3)
	if F&31 != 3 {
		D = b
		goto b
	}
	q = base.B2i32(F&65536 == 0)
	r = aP
	goto o
p:
	if q == 0 {
		goto K
	}
	ab = q
L:
	L = ab
	N = r
	O = k
	P = e
	B = b + 16
	goto d
M:
	H = G
	goto q
K:
	G = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if G != 0 {
		goto M
	}
	ab = G
	goto L
r:
	I = 0
	aS = m.G1
	if aS == 2 {
		goto N
	}
	ae = I
	af = I
O:
	aZ = m.G1
	if aZ == 2 {
		goto P
	}
	ag = I
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	s = ae
	t = af
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	u = s
U:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(ag == aj) != 0 {
		goto V
	}
	ak = u
W:
	J = ak
e:
	be = m.G1
	if be == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = m.G1
	if bo == 1 {
		R = b
		S = H
		T = r
		U = k
		V = e
		W = 0
		goto c
	}
	d = am
	goto s
N:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = aX
	af = aY
	goto O
Y:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	am = 0
	goto f
P:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ag = a5
	goto Q
R:
	a7 = m.G0
	ah = a7 - 16
	m.G0 = ah
	a8 = *(*int32)(unsafe.Add(a, _consts[43]))
	s = a8
	t = ah
	goto S
T:
	if s == 0 {
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, _consts[44]))
	if ba == 0 {
		J = s
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	u = ai
	goto U
Z:
	J = 18634480
	goto e
V:
	m.StepsLeft = c - 1
	bc = Fn7137(m, u)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Y
	}
	ak = bc
	goto W
X:
	m.G0 = t + 16
	am = J
	goto f
t:
	if d == 0 {
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bq != 0 {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if an == 0 {
		L = an
		N = d
		O = k
		P = e
		B = b + 16
		goto d
	}
g:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ao = 0
	h = ao
	v = base.B2i32(br&1 == ao)
	goto u
v:
	if v != 0 {
		i = h
		y = d
		z = v
		A = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if K == 0 {
		i = h
		y = d
		z = K
		A = e
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bt
	n = K
	o = l + 12
	goto w
x:
	m.StepsLeft = c - 1
	bv = Fn5738(m, n, w, o)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bw = m.G1
	if bw == ap {
		R = b
		S = h
		T = w
		U = n
		V = o
		W = ap
		goto c
	}
	x = bv
	goto y
z:
	if x == 0 {
		i = h
		y = x
		z = n
		A = o
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = by
	goto A
B:
	ar = i
	goto C
D:
	as = b
	goto E
F:
	bB = *(*int32)(unsafe.Add(a, _consts[45]))
	bC = *(*int32)(unsafe.Add(a, uint32(B+44)))
	C = bC
	Q = bB
	goto G
H:
	m.StepsLeft = c - 1
	bE = Fn1703(m, C, Q)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		R = C
		S = Q
		T = N
		U = O
		V = P
		W = 2
		goto c
	}
	at = bE
	goto I
J:
	m.G0 = l + 16
	m.StepsLeft = c
	return D
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, bD, bE, bF, bG, bH, ae, bI, bJ, bK, o, c, aO, bL, bM, bN int32
	var bO, bP, bQ, bR, e, bS, bT, aP, f, aQ, bU, aR, af, bV, z, bW int32
	var aS, ag, bX, bY, bZ, b0, b1, aT, b2, b3, A, aU, b4, b5, b6, b7 int32
	var b8, b9, ca, aV, cb, aW, j, aX, cc, cd, ce, aY, cf, cg, ah, ch int32
	var aZ, ci, cj, ck, cl, cm, cn, co, a0, cp, cq, cr, a1, cs, a2, ct int32
	var cu, B, cv, ai, cw, cx, cy, cz, cA, aj, cB, cC, cD, C, a3, ak int32
	var cE, cF, cG, cH, cI, cJ, cK, D, cL, cM, a4, p, cN, a5, cO, cP int32
	var q, cQ, E, cR, F, cS, cT, cU, G, cV, a6, cW, cX, H, cY, cZ int32
	var c0, al, c1, c2, c3, am, an, ao, c4, c5, c6, c7, c8, c9, ap, da int32
	var db, dc, a7, dd, de, I, df, J, dg, dh, di, dj, dk, aq, dl, dm int32
	var dn, r, a8, a9, do, dp, dq, dr, ds, dt, du, s, dv, dw, ba, bb int32
	var k, bc, t, dx, dy, dz, bd, dA, dB, ar, dC, K, dD, u, dE, dF int32
	var be, dG, L, dH, bf, dI, N, dJ, dK, dL, as, dM, at, dN, dO, dP int32
	var O, P, Q, dQ, dR, dS, dT, dU, dV, au, dW, dX, dY, bg, dZ, av int32
	var d0, bh, d1, d2, v, d3, R, d4, d5, d6, d7, d8, aw, d9, ea, eb int32
	var S, ax, bi, ec, ed, ee, ef, eg, eh, ei, bj, ej, ek, ay, el, bk int32
	var bl, em, en, bm, eo, ep, eq, er, es, et, eu, az, ev, ew, ex, bn int32
	var ey, T, ez, eA, eB, aA, eC, U, aB, eD, bo, eE, eF, w, x, eG int32
	var V, eH, eI, eJ, eK, eL, aC, eM, eN, eO, W, aD, bp, eP, eQ, eR int32
	var eS, eT, eU, eV, bq, eW, eX, aE, eY, br, bs, eZ, e0, bt, e1, e2 int32
	var e3, e4, e5, e6, e7, aF, e8, e9, fa, bu, fb, X, fc, aG, fd, fe int32
	var ff, fg, fh, aH, fi, fj, fk, d, aI, aJ, fl, fm, fn, fo, fp, fq int32
	var fr, y, fs, bv, ft, fu, l, fv, Y, fw, fx, n, fy, fz, bw, fA int32
	var fB, bx, fC, fD, by, fE, Z, fF, fG, fH, fI, bz, fJ, fK, aK, fL int32
	var fM, fN, aa, ab, ac, ad, fO, fP, fQ, fR, fS, fT, aL, fU, fV, fW int32
	var bA, fX, bB, bC, fY, g, h, i, fZ, f0, f1, f2, f3, f4, aM, f5 int32
	var f6, f7 int32
	_, _ = fz, fG
	aN = 0
	bD = m.G1
	if bD == 2 {
		goto p
	}
	o = l0
	c = l1
	aO = l2
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	e = aN
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	f = aO
	aQ = aN
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	z = o
w:
	bW = m.G1
	aS = 0
	if base.B2i32(bW == aS)|base.B2i32(e == aS) != 0 {
		goto x
	}
	a2 = z
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	B = a2
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	de = m.G1
	if de != 0 {
		goto D
	}
	I = f + 12
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	av = I
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	v = av
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	T = c
K:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	aA = v
M:
	eC = m.G1
	if eC == 0 {
		bC = aA
		goto N
	}
	U = aA
	aB = T
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	w = U
	x = aB
d:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	X = w
T:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	bB = X
V:
	bC = bB
N:
	fY = m.G1
	if fY == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	o = bI
	c = bJ
	aO = bK
	goto q
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = i
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = f
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 12
	m.StepsLeft = b
	return 0
r:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e = bR
	goto s
t:
	bT = m.G0
	aP = bT - 16
	m.G0 = aP
	f = aP
	aQ = base.B2i32(2 <= uint32(o))
	goto u
v:
	if aQ != 0 {
		U = o
		aB = c
		goto O
	}
	aR = base.B2i32(o == 1)
	if aR == 0 {
		goto X
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	bV = base.B2i32(af == 2)
	if af == 2 {
		w = bV
		x = c
		goto d
	}
	z = f + 12
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	w = aR
	x = c
	goto d
x:
	ag = 0
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	A = z
	aU = ag
Z:
	b4 = m.G1
	if b4 == 2 {
		goto aa
	}
	aV = ag
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	j = aU
	aX = ag
ad:
	cc = m.G1
	if cc == 0 {
		goto ae
	}
af:
	ce = m.G1
	aY = 0
	if base.B2i32(ce == aY)|base.B2i32(aV == aY) != 0 {
		goto ag
	}
	ah = j
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
aj:
	aZ = ah
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		g = z
		h = c
		i = 0
		goto a
	}
	a2 = a1
	goto y
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	A = b2
	aU = b3
	goto Z
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = j
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	a1 = 0
	goto f
aa:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aV = ca
	goto ab
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	j = aW
	aX = base.B2i32(aW == 0)
	goto ad
ae:
	if aX != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if cd&31 == 5 {
		aZ = j
		goto ak
	}
g:
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn4368(m, j, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto am
	}
	ah = cf
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	goto aj
al:
	a1 = aZ
	goto f
z:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = cu
	goto A
B:
	ai = 0
	cw = m.G1
	if cw == 2 {
		goto an
	}
	C = B
	a3 = ai
	ak = ai
ao:
	cE = m.G1
	if cE == 2 {
		goto ap
	}
	D = ai
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	p = a3
as:
	cN = m.G1
	a5 = 0
	if base.B2i32(cN == a5)|base.B2i32(D == a5) != 0 {
		goto at
	}
	q = C
au:
	cQ = m.G1
	if cQ != 0 {
		goto av
	}
	E = base.B2i32(q == -1)
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	G = q
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(D == 1) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	H = G
h:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	al = H
aD:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(D == 2) != 0 {
		goto aE
	}
aF:
	c3 = m.G1
	if c3 == 0 {
		goto aG
	}
i:
	a7 = 1
	dd = m.G1
	if dd == a7 {
		g = B
		h = c
		i = a7
		goto a
	}
	goto C
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = cB
	a3 = cD
	ak = cC
	goto ao
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ao
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto i
ap:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	D = cK
	goto aq
ar:
	cM = m.G0
	a4 = cM - 16
	m.G0 = a4
	p = a4
	goto as
at:
	m.StepsLeft = b - 1
	cO = Fn1843(m, C)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = C
		an = ak
		ao = 0
		goto e
	}
	q = cO
	goto au
av:
	E = ak
	goto aw
ax:
	if E != 0 {
		cU = *(*int32)(unsafe.Add(a, _consts[12]))
		G = cU
		goto ay
	}
	if 3 <= uint32(q) {
		goto aH
	}
aI:
	m.G0 = p + 16
	goto i
aH:
	m.StepsLeft = b - 1
	F = Fn1850(m, q)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if cS != 1 {
		H = F
		goto h
	}
	m.StepsLeft = b - 1
	cT = Fn1840(m, F)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		H = F
		goto h
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn2269(m, G, 16794853, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cW = m.G1
	if cW == a6 {
		am = G
		an = E
		ao = a6
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	c0 = *(*int32)(unsafe.Add(a, _consts[46]))
	al = c0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, al, 16808292, p)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		am = al
		an = E
		ao = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = B
	goto E
F:
	J = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	r = I
	a8 = J
	a9 = J
aK:
	do = m.G1
	if do == 2 {
		goto aL
	}
	s = J
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	k = a8
	bc = J
	t = a9
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
aQ:
	dz = m.G1
	bd = 0
	if base.B2i32(dz == bd)|base.B2i32(s == bd) != 0 {
		goto aR
	}
	ar = k
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
aU:
	K = ar
aV:
	dD = m.G1
	if dD != 0 {
		goto aW
	}
	u = t + 12
aX:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 1) != 0 {
		goto aY
	}
	L = K
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	N = L
a1:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(s == 2) != 0 {
		goto a2
	}
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	as = N
a5:
	dM = m.G1
	if dM == 0 {
		goto a6
	}
	at = as
a7:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(s == 3) != 0 {
		goto a8
	}
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		g = I
		h = c
		i = 2
		goto a
	}
	av = bg
	goto G
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	dm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	r = dl
	a8 = dm
	a9 = dn
	goto aK
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = Q
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bg = 0
	goto j
aL:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	s = du
	goto aM
aN:
	dw = m.G0
	ba = dw - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	k = bb
	bc = base.B2i32(bb == 0)
	t = ba
	goto aO
aP:
	if bc != 0 {
		goto k
	}
	if k&3 != 0 {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if dy&31 == 5 {
		K = k
		goto aV
	}
k:
	goto aQ
aR:
	m.StepsLeft = b - 1
	dA = Fn4368(m, k, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		O = r
		P = k
		Q = 0
		goto b
	}
	ar = dA
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	goto aU
aW:
	u = r
	goto aX
aY:
	m.StepsLeft = b - 1
	dF = Fn5888(m, K, u)
	a = m.M
	b = m.StepsLeft
	be = 1
	dG = m.G1
	if dG == be {
		O = u
		P = K
		Q = be
		goto b
	}
	L = dF
	goto aZ
a0:
	if L != 0 {
		as = L
		goto a5
	}
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dI != 0 {
		at = bf
		goto a7
	}
	N = bf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2269(m, N, 16851166, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		O = u
		P = N
		Q = 2
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.G0 = t + 16
	bg = as
	goto j
a8:
	m.StepsLeft = b - 1
	Fn2269(m, at, 16820888, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		O = u
		P = at
		Q = 3
		goto b
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	d1 = base.B2i32(bh == 0)
	if bh == 0 {
		w = d1
		x = c
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = d2
	goto I
J:
	R = 0
	d4 = m.G1
	if d4 == 2 {
		goto bb
	}
	S = R
	ax = R
	bi = R
bc:
	ec = m.G1
	if ec == 2 {
		goto bd
	}
	bj = R
be:
	ej = m.G1
	if ej == 0 {
		goto bf
	}
	ay = bi
bg:
	el = m.G1
	bk = 0
	if base.B2i32(el == bk)|base.B2i32(bj == bk) != 0 {
		goto bh
	}
	bm = S
bi:
	eo = m.G1
	if eo == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ey = m.G1
	if ey == 1 {
		g = v
		h = c
		i = 3
		goto a
	}
	T = bn
	goto K
bb:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	S = d9
	ax = ea
	bi = eb
	goto bc
bk:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bl
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(az))) = S
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bn = 0
	goto l
bd:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bj = ei
	goto be
bf:
	ek = *(*int32)(unsafe.Add(a, _consts[22]))
	ay = ek
	goto bg
bh:
	bl = 0
	m.StepsLeft = b - 1
	em = Fn5826(m, ay, S, ax, bl)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bk
	}
	bm = em
	goto bi
bj:
	bn = bm
	goto l
L:
	m.StepsLeft = b - 1
	eA = Fn2576(m, v, T)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = v
		h = T
		i = 4
		goto a
	}
	aA = eA
	goto M
P:
	bo = 1
	m.StepsLeft = b - 1
	Fn6875(m, U, 0, bo)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bo {
		g = U
		h = aB
		i = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	V = 0
	eH = m.G1
	if eH == 2 {
		goto bl
	}
	W = V
	aD = V
	bp = V
bm:
	eP = m.G1
	if eP == 2 {
		goto bn
	}
	bq = V
bo:
	eW = m.G1
	if eW == 0 {
		goto bp
	}
	aE = bp
bq:
	eY = m.G1
	br = 0
	if base.B2i32(eY == br)|base.B2i32(bq == br) != 0 {
		goto br
	}
	bt = W
bs:
	e1 = m.G1
	if e1 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fb = m.G1
	if fb == 1 {
		g = w
		h = x
		i = 6
		goto a
	}
	X = bu
	goto T
bl:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	eN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	W = eM
	aD = eN
	bp = eO
	goto bm
bu:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bs
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = W
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	bu = 0
	goto m
bn:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bq = eV
	goto bo
bp:
	eX = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = eX
	goto bq
br:
	bs = 0
	m.StepsLeft = b - 1
	eZ = Fn5826(m, aE, W, aD, bs)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bu
	}
	bt = eZ
	goto bs
bt:
	bu = bt
	goto m
U:
	aG = 0
	fd = m.G1
	if fd == 2 {
		goto bv
	}
	d = X
	aI = aG
	aJ = aG
bw:
	fl = m.G1
	if fl == 2 {
		goto bx
	}
	y = aG
by:
	fs = m.G1
	bv = 0
	if base.B2i32(fs == bv)|base.B2i32(y == bv) != 0 {
		goto bz
	}
	l = aJ
bA:
	fv = m.G1
	if fv != 0 {
		goto bB
	}
	Y = base.B2i32(l == 0)
bC:
	fw = m.G1
	if fw == 0 {
		goto bD
	}
	n = Y
bE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(y == 1) != 0 {
		goto bF
	}
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
	Z = n
bI:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(y == 2) != 0 {
		goto bJ
	}
bK:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
	bz = Z
bM:
	fJ = m.G1
	if fJ == 0 {
		goto bN
	}
	aK = d
bO:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(y == 3) != 0 {
		goto bP
	}
bQ:
	fN = m.G1
	if fN == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fX = m.G1
	if fX == 1 {
		g = X
		h = x
		i = 7
		goto a
	}
	bB = bA
	goto V
bv:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(aH)))
	fj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d = fi
	aI = fj
	aJ = fk
	goto bw
c:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = ad
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aa
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ac
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	bA = 0
	goto n
bx:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	y = fr
	goto by
bz:
	m.StepsLeft = b - 1
	ft = Fn8016(m, 16902834)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		aa = d
		ab = aI
		ac = aJ
		ad = 0
		goto c
	}
	l = ft
	goto bA
bB:
	Y = aI
	goto bC
bD:
	if Y != 0 {
		bz = Y
		goto bM
	}
	m.StepsLeft = b - 1
	fx = Fn8120(m, l)
	a = m.M
	b = m.StepsLeft
	n = fx
	goto bE
bF:
	m.StepsLeft = b - 1
	fz = Fn5802(m, d, n)
	a = m.M
	b = m.StepsLeft
	bw = 1
	fA = m.G1
	if fA == bw {
		aa = d
		ab = n
		ac = l
		ad = bw
		goto c
	}
	goto bG
bH:
	bx = d + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fC&32 != 0 {
		goto bS
	}
	by = bx
bT:
	if n == 0 {
		goto o
	}
	if n == 0 {
		goto o
	}
	base.MemoryCopy(m, by, l, n)
o:
	fE = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = fE
	goto bI
bS:
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = fD
	goto bT
bJ:
	m.StepsLeft = b - 1
	fG = Fn1872(m, d, Z)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		aa = d
		ab = Z
		ac = l
		ad = 2
		goto c
	}
	goto bK
bL:
	bA = d
	goto n
bN:
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = fK
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2269(m, aK, 16941399, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aa = aK
		ab = bz
		ac = l
		ad = 3
		goto c
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = f + 16
	m.StepsLeft = b
	return bC
}
func Fn2552(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, c, C, D int32
	var E, F, G, ao, ap, aq, ar, as, at, au, h, av, aw, H, I, J int32
	var K, ax, ay, L, v, N, az, O, P, i, aA, Q, l, j, d, w int32
	var k, x, aB, aC, n, aD, y, z, aE, R, aF, o, aG, aH, aI, A int32
	var aJ, aK, p, aL, S, aM, aN, T, U, aO, aP, q, r, aQ, aR, aS int32
	var V, W, aT, X, aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, a3, a4 int32
	var a5, a6, a7, Z, a8, a9, B, ba, aa, ab, bb, bc, bd, be, bf, bg int32
	var bh, ac, bi, bj, bk, bl, bm, bn, bo, s, t, u, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	e = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	c = l0
	C = e
	D = e
	E = e
	F = e
	G = e
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	h = e
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	l = C
	j = D
	d = E
	w = F
	k = G
	x = e
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	n = l
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	z = n
l:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(h == R) != 0 {
		goto m
	}
n:
	o = z
b:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	A = o
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	p = c
r:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	aN = m.G1
	if aN == 0 {
		goto u
	}
	T = p
	U = A
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	q = T
	r = U
x:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	V = q
	W = r
B:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = ai
	C = aj
	D = an
	E = ak
	F = al
	G = am
	goto d
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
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
	h = au
	goto f
g:
	aw = m.G0
	H = aw - 32
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(c+J)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = m.G0
	L = 16
	v = ay - L
	m.G0 = v
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = N
	az = *(*int32)(unsafe.Add(a, uint32(N+28)))
	O = *(*int32)(unsafe.Add(a, uint32(az+J)))
	m.G0 = v + L
	*(*int32)(unsafe.Add(a, uint32(K+16))) = 0
	P = K + 8
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	aA = base.B2i32(O == i)
	if O == i {
		goto F
	}
	Q = i
G:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	l = base.B2i32(i == 0)
	j = ax
	d = H
	w = i
	k = I
	x = aA
	goto h
F:
	Q = I
	goto G
i:
	if l != 0 {
		A = l
		goto p
	}
	aC = base.B2i32(x == 0)
	if x == 0 {
		T = c
		U = aC
		goto v
	}
	n = base.B2i32(k == 0)
	goto j
k:
	if n != 0 {
		o = n
		goto b
	}
	y = k & 3
	if y != 0 {
		o = y
		goto b
	}
	z = y
	goto l
m:
	m.StepsLeft = b - 1
	Fn2743(m, j, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		s = c
		t = z
		u = 0
		goto a
	}
	goto n
o:
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		V = c
		W = o
		goto B
	}
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	p = aK
	goto r
s:
	m.StepsLeft = b - 1
	Fn2269(m, p, 16854915, d)
	a = m.M
	b = m.StepsLeft
	S = 1
	aM = m.G1
	if aM == S {
		s = p
		t = A
		u = S
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	aP = *(*int32)(unsafe.Add(a, _consts[48]))
	q = d + 16
	r = aP
	goto x
y:
	m.StepsLeft = b - 1
	Fn2269(m, r, 16956013, q)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = q
		t = r
		u = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	X = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	Y = X
I:
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	Z = X
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	B = Y
M:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(Z == aa) != 0 {
		goto N
	}
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
Q:
	bn = m.G1
	if bn == 1 {
		s = V
		t = W
		u = 3
		goto a
	}
	goto D
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = a0
	goto I
R:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ac
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ac
	goto Q
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = a7
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, _consts[48]))
	B = a9
	goto M
N:
	ab = 0
	m.StepsLeft = b - 1
	Fn2269(m, B, 16778446, ab)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bI, bJ, bK, bL, bM, I, bN, bO, bP, bQ, d, aU, ay, aV, bR int32
	var bS, bT, bU, bV, bW, bX, e, bY, aW, aX, az, t, bZ, aY, u, b0 int32
	var b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, J, K, L, aZ, aA int32
	var a0, cb, cc, cd, ce, cf, cg, ch, v, ci, cj, N, O, w, ck, a1 int32
	var cl, cm, P, cn, Q, co, a2, a3, x, cp, aB, cq, aC, cr, cs, a4 int32
	var ct, aD, cu, R, cv, cw, cx, S, cy, h, a5, cz, cA, cB, T, cC int32
	var U, V, W, cD, cE, cF, cG, cH, cI, i, cJ, cK, cL, a6, cM, X int32
	var cN, y, cO, cP, z, cQ, aE, cR, cS, cT, cU, cV, cW, cX, a7, cY int32
	var cZ, c0, c1, c2, c3, c4, a8, c5, a9, ba, A, bb, c6, c7, bc, c8 int32
	var c9, bd, aF, da, db, dc, dd, de, df, be, dg, dh, di, dj, dk, bf int32
	var bg, dl, Y, dm, Z, dn, B, do, dp, dq, dr, ds, j, dt, du, dv int32
	var dw, dx, dy, aa, ab, ac, bh, aG, bi, dz, dA, dB, dC, dD, dE, dF int32
	var C, dG, dH, ad, ae, D, dI, bj, dJ, dK, af, dL, ag, dM, bk, bl int32
	var E, dN, aH, dO, aI, dP, dQ, bm, dR, aJ, dS, ah, dT, dU, dV, ai int32
	var dW, k, bn, dX, dY, dZ, aj, d0, ak, al, am, d1, d2, d3, d4, d5 int32
	var d6, l, d7, d8, d9, bo, ea, an, eb, ec, bp, ao, f, ap, ed, aq int32
	var ee, ef, eg, eh, ei, ar, ej, ek, el, em, c, bq, aK, br, en, eo int32
	var ep, eq, er, es, et, aL, eu, ev, bs, as, F, ew, at, bt, aM, G int32
	var ex, bu, bv, ey, ez, au, eA, eB, bw, eC, n, bx, by, bz, aN, aO int32
	var eD, bA, bB, eE, eF, bC, eG, eH, bD, bE, bF, eI, eJ, eK, eL, eM int32
	var eN, av, eO, eP, eQ, eR, eS, eT, eU, aw, eV, bG, eW, o, aP, aQ int32
	var aR, bH, aS, eX, eY, eZ, aT, e0, p, q, r, s, e1, e2, e3, e4 int32
	var e5, e6, ax, e7, e8, e9 int32
	_, _ = eC, eY
	H = 0
	bI = m.G1
	if bI == 2 {
		goto p
	}
	d = l0
	aU = H
	ay = H
	aV = H
q:
	bR = m.G1
	if bR == 2 {
		goto r
	}
	e = H
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	az = aU
	t = aV
u:
	bZ = m.G1
	aY = 0
	if base.B2i32(bZ == aY)|base.B2i32(e == aY) != 0 {
		goto v
	}
	X = az
w:
	cN = m.G1
	if cN != 0 {
		goto x
	}
	y = base.B2i32(0 <= X)
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	z = X
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	Y = z
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	Z = y
E:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	an = Y
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	bp = d
I:
	ao = bp
	f = an
	ap = Z
J:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	aw = ao
N:
	eV = m.G1
	if eV == 0 {
		goto O
	}
	bH = aw
	aS = ap
P:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	aT = aS
f:
	e0 = m.G1
	if e0 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = bN
	aU = bQ
	ay = bO
	aV = bP
	goto q
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = s
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = p
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = t
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 16
	m.StepsLeft = b
	return 0
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	e = bX
	goto s
t:
	aW = m.G0
	aX = aW - 144
	m.G0 = aX
	az = aW
	t = aX
	goto u
v:
	u = 0
	b0 = m.G1
	if b0 == 2 {
		goto T
	}
	J = d
	K = 67108868
	L = u
	aZ = u
	aA = u
	a0 = u
U:
	cb = m.G1
	if cb == 2 {
		goto V
	}
	v = u
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
	O = aZ
	w = a0
Y:
	ck = m.G1
	a1 = 0
	if base.B2i32(ck == a1)|base.B2i32(v == a1) != 0 {
		goto Z
	}
	P = O
aa:
	cn = m.G1
	if cn != 0 {
		goto ab
	}
	Q = base.B2i32(P != -1)
ac:
	co = m.G1
	if co == 0 {
		goto ad
	}
	a2 = Q
ae:
	a3 = P
	x = a2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	aC = a3
ah:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(v == 1) != 0 {
		goto ai
	}
	aD = aC
aj:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
	R = x
al:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(v == 2) != 0 {
		goto am
	}
	S = aD
an:
	cy = m.G1
	if base.B2i32(cy == 0)&base.B2i32(S == -1) != 0 {
		a3 = S
		x = R
		goto af
	}
	h = S
	a5 = R
ao:
	cz = m.G1
	if base.B2i32(cz == 0)&base.B2i32(2 < uint32(h)) != 0 {
		T = h
		goto d
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(v == 3) != 0 {
		goto ap
	}
aq:
	T = h
d:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cM = m.G1
	if cM == 1 {
		p = d
		q = az
		r = ay
		s = 0
		goto a
	}
	X = a6
	goto w
T:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = b5
	K = ca
	L = b6
	aZ = b7
	aA = b8
	a0 = b9
	goto U
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = W
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	a6 = 0
	goto g
V:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	v = ch
	goto W
X:
	cj = m.G0
	N = cj - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	O = N + 16
	w = N
	goto Y
Z:
	m.StepsLeft = b - 1
	cl = Fn8002(m, J, K, O)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		U = O
		V = aA
		W = 0
		goto b
	}
	P = cl
	goto aa
ab:
	Q = aA
	goto ac
ad:
	if Q != 0 {
		h = P
		a5 = Q
		goto ao
	}
	a2 = 0
	goto ae
ag:
	aB = -1
	cq = *(*int32)(unsafe.Add(a, _consts[49]))
	if cq != 6 {
		T = aB
		goto d
	}
	if 9999 < uint32(x) {
		T = aB
		goto d
	}
	aC = aB
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn7973(m)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ct = m.G1
	if ct == a4 {
		U = aC
		V = x
		W = a4
		goto b
	}
	aD = cs
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	R = x + 1
	goto al
am:
	m.StepsLeft = b - 1
	cw = Fn8002(m, J, K, w)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		U = aD
		V = R
		W = 2
		goto b
	}
	S = cw
	goto an
ap:
	m.StepsLeft = b - 1
	Fn3278(m, h)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		U = h
		V = a5
		W = 3
		goto b
	}
	goto aq
ar:
	m.G0 = w + 32
	a6 = T
	goto g
x:
	y = ay
	goto y
z:
	if y != 0 {
		ao = d
		f = X
		ap = y
		goto J
	}
	cP = *(*int32)(unsafe.Add(a, _consts[49]))
	z = cP
	goto A
B:
	aE = 0
	cR = m.G1
	if cR == 2 {
		goto as
	}
	a7 = aE
at:
	cY = m.G1
	if cY == 2 {
		goto au
	}
	a8 = aE
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
	ba = z
	A = a7
	bb = aE
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
az:
	c7 = m.G1
	bc = 0
	if base.B2i32(c7 == bc)|base.B2i32(a8 == bc) != 0 {
		goto aA
	}
aB:
	c9 = m.G1
	if c9 != 0 {
		goto aC
	}
	bd = 1
aD:
	aF = bd
h:
	da = m.G1
	if da == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = 1
	dl = m.G1
	if dl == bg {
		p = d
		q = z
		r = y
		s = bg
		goto a
	}
	Y = bf
	goto C
as:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a7 = cX
	goto at
aF:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + be
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = A
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + be
	bf = 0
	goto i
au:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a8 = c4
	goto av
aw:
	a9 = z - 33
	ba = a9
	A = 0
	bb = base.B2i32(15 < uint32(a9))
	goto ax
ay:
	if bb != 0 {
		aF = A
		goto h
	}
	if int32(1)<<(uint(ba)%32)&33025 == 0 {
		aF = A
		goto h
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2855(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aF
	}
	goto aB
aC:
	bd = A
	goto aD
aE:
	bf = aF
	goto i
D:
	if Y != 0 {
		Z = 0
		goto E
	}
	aT = 0
	goto f
F:
	B = 0
	do = m.G1
	if do == 2 {
		goto aG
	}
	aa = d
	ab = 67108868
	ac = B
	bh = B
	aG = B
	bi = B
aH:
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	C = B
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	ae = bh
	D = bi
aL:
	dI = m.G1
	bj = 0
	if base.B2i32(dI == bj)|base.B2i32(C == bj) != 0 {
		goto aM
	}
	af = ae
aN:
	dL = m.G1
	if dL != 0 {
		goto aO
	}
	ag = base.B2i32(af != -1)
aP:
	dM = m.G1
	if dM == 0 {
		goto aQ
	}
	bk = ag
aR:
	bl = af
	E = bk
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto aT
	}
	aI = bl
aU:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(C == 1) != 0 {
		goto aV
	}
	aJ = aI
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
	ah = E
aY:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(C == 2) != 0 {
		goto aZ
	}
	ai = aJ
a0:
	dW = m.G1
	if base.B2i32(dW == 0)&base.B2i32(ai == -1) != 0 {
		bl = ai
		E = ah
		goto aS
	}
	k = ai
	bn = ah
a1:
	dX = m.G1
	if base.B2i32(dX == 0)&base.B2i32(2 < uint32(k)) != 0 {
		aj = k
		goto e
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(C == 3) != 0 {
		goto a2
	}
a3:
	aj = k
e:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		p = d
		q = Y
		r = Z
		s = 2
		goto a
	}
	an = bo
	goto G
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 24
	ds = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	du = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = dt
	ab = dy
	ac = du
	bh = dv
	aG = dw
	bi = dx
	goto aH
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = am
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	bo = 0
	goto j
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	C = dF
	goto aJ
aK:
	dH = m.G0
	ad = dH - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	ae = ad + 16
	D = ad
	goto aL
aM:
	m.StepsLeft = b - 1
	dJ = Fn8002(m, aa, ab, ae)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		ak = ae
		al = aG
		am = 0
		goto c
	}
	af = dJ
	goto aN
aO:
	ag = aG
	goto aP
aQ:
	if ag != 0 {
		k = af
		bn = ag
		goto a1
	}
	bk = 0
	goto aR
aT:
	aH = -1
	dO = *(*int32)(unsafe.Add(a, _consts[49]))
	if dO != 6 {
		aj = aH
		goto e
	}
	if 9999 < uint32(E) {
		aj = aH
		goto e
	}
	aI = aH
	goto aU
aV:
	m.StepsLeft = b - 1
	dQ = Fn7973(m)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dR = m.G1
	if dR == bm {
		ak = aI
		al = E
		am = bm
		goto c
	}
	aJ = dQ
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	ah = E + 1
	goto aY
aZ:
	m.StepsLeft = b - 1
	dU = Fn8002(m, aa, ab, D)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		ak = aJ
		al = ah
		am = 2
		goto c
	}
	ai = dU
	goto a0
a2:
	m.StepsLeft = b - 1
	Fn3278(m, k)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		ak = k
		al = bn
		am = 3
		goto c
	}
	goto a3
a4:
	m.G0 = D + 32
	bo = aj
	goto j
H:
	ec = base.B2i32(an < 0)
	if an < 0 {
		aT = Z
		goto f
	}
	bp = ec
	goto I
K:
	aq = 0
	ee = m.G1
	if ee == 2 {
		goto a5
	}
	c = f
	bq = aq
	aK = aq
	br = aq
a6:
	en = m.G1
	if en == 2 {
		goto a7
	}
	aL = aq
a8:
	eu = m.G1
	if eu == 0 {
		goto a9
	}
	as = bq
	F = br
ba:
	ew = m.G1
	if ew == 0 {
		goto bb
	}
	aM = as
	G = aK
bc:
	ex = m.G1
	bu = 0
	if base.B2i32(ex == bu)|base.B2i32(aL == bu) != 0 {
		goto bd
	}
	au = aM
be:
	eA = m.G1
	if eA == 0 {
		goto bf
	}
	by = au
	bz = G
bg:
	aN = by
	aO = bz
k:
	eD = m.G1
	if eD == 0 {
		goto bh
	}
	bA = aN
	bB = aO
bi:
	eE = m.G1
	if eE == 0 {
		goto bj
	}
bk:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(aL == 1) != 0 {
		goto bl
	}
bm:
	eH = m.G1
	if eH == 0 {
		goto bn
	}
l:
	eR = m.G1
	if eR == 1 {
		p = ao
		q = f
		r = ap
		s = 3
		goto a
	}
	goto L
a5:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ar)))
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	el = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c = ej
	bq = em
	aK = ek
	br = el
	goto a6
m:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bF
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = F
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	goto l
a7:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aL = et
	goto a8
a9:
	ev = m.G0
	bs = ev - 16
	m.G0 = bs
	as = base.B2i32(c < 0)
	F = bs
	goto ba
bb:
	if as != 0 {
		aN = as
		aO = aK
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	bt = base.B2i32(uint32(c) <= uint32(at))
	if uint32(c) <= uint32(at) {
		aN = bt
		aO = at
		goto k
	}
	aM = bt
	G = at
	goto bc
bd:
	bv = 0
	m.StepsLeft = b - 1
	ey = Fn7957(m, c, 3, bv)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bD = aM
		bE = G
		bF = bv
		goto m
	}
	au = ey
	goto be
bf:
	if au == -1 {
		goto bo
	}
bp:
	bw = G
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = 18617920
	n = *(*int32)(unsafe.Add(a, _consts[50]))
	if bw == n {
		goto br
	}
	bx = n
bs:
	*(*int32)(unsafe.Add(a, _consts[50])) = bx
	if uint32(n) < uint32(c) {
		bw = n
		goto bq
	}
	by = n
	bz = n
	goto bg
bo:
	eB = *(*int32)(unsafe.Add(a, _consts[49]))
	if eB == 8 {
		bA = au
		bB = G
		goto bi
	}
	goto bp
br:
	bx = c
	goto bs
bh:
	m.G0 = F + 16
	goto l
bj:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn2289(m, 16923611, F)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eG = m.G1
	if eG == bC {
		bD = bA
		bE = bB
		bF = bC
		goto m
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	eT = Fn7962(m, f, t)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		p = ao
		q = f
		r = ap
		s = 4
		goto a
	}
	aw = eT
	goto N
O:
	if aw < 0 {
		aP = aw
		goto n
	}
	bG = 1
	eW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	o = eW & 61440
	if base.I32_popcnt(o) == bG {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 60
	aP = o
n:
	aQ = aP
	aR = 0
o:
	bH = aQ
	aS = aR
	goto P
bt:
	switch base.I32_ctz(o) - 14 {
	case 0:
		goto bu
	case 1:
		aQ = o
		aR = bG
		goto o
	default:
	}
	aQ = o
	aR = -1
	goto o
bu:
	*(*int32)(unsafe.Add(a, _consts[49])) = 31
	aP = o
	goto n
Q:
	m.StepsLeft = b - 1
	eY = Fn7977(m, f)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		p = bH
		q = f
		r = aS
		s = 5
		goto a
	}
	goto R
S:
	m.G0 = t + 144
	m.StepsLeft = b
	return aT
}
func Fn2701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, f, d, o int32
	var J, K, A, ag, ah, ai, aj, ak, al, am, j, an, ao, L, p, b int32
	var ap, B, N, h, C, e, aq, q, ar, O, as, at, D, E, F, k int32
	var au, P, av, aw, Q, G, l, ax, r, s, t, ay, az, aA, H, aB int32
	var I, R, S, T, U, aC, aD, aE, u, v, w, x, y, z, aF, aG int32
	var aH, aI, aJ, aK, i, aL, aM, aN int32
	var aO, aP, aQ, aR int64
	n = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	f = l0
	d = l1
	o = l2
	J = n
	K = n
	A = n
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	j = n
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	p = J
	b = K
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	h = o
	C = p
	e = A
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	q = C
l:
	ar = m.G1
	O = 0
	if base.B2i32(ar == O)|base.B2i32(j == O) != 0 {
		goto m
	}
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	F = h
	k = q
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	aw = m.G1
	if aw != 0 {
		goto s
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aR
	Q = b + 16
t:
	G = F
	l = Q
b:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	r = f
	s = d
	t = G
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	H = s
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	I = r
	R = H
	S = t
	T = l
	U = e
z:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = aa
	d = af
	o = ab
	J = ac
	K = ad
	A = ae
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = z
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	m.StepsLeft = c
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	j = am
	goto f
g:
	ao = m.G0
	L = ao + -64
	m.G0 = L
	p = base.B2i32(f <= 1)
	b = L
	goto h
i:
	if p != 0 {
		I = f
		R = d
		S = o
		T = p
		U = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	h = B
	C = base.B2i32(B != 2)
	e = N
	goto j
k:
	if C == 0 {
		goto D
	}
E:
	q = b + 16
	goto l
D:
	if e == 2 {
		G = h
		l = 0
		goto b
	}
	goto E
m:
	m.StepsLeft = c - 1
	Fn6504(m, q, h)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = f
		v = d
		w = h
		x = q
		y = e
		z = 0
		goto a
	}
	goto n
o:
	D = b + 32
	E = base.B2i32(h != e)
	if E != 0 {
		F = E
		k = D
		goto p
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = aP
	G = E
	l = b + 16
	goto b
q:
	m.StepsLeft = c - 1
	Fn6504(m, b, e)
	a = m.M
	c = m.StepsLeft
	P = 1
	av = m.G1
	if av == P {
		u = f
		v = d
		w = F
		x = k
		y = e
		z = P
		goto a
	}
	goto r
s:
	Q = k
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	r = f - 2
	s = d + 8
	t = b + 48
	goto v
w:
	m.StepsLeft = c - 1
	az = Fn2703(m, 1770, r, s, t, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		u = r
		v = s
		w = t
		x = l
		y = e
		z = 2
		goto a
	}
	H = az
	goto x
y:
	m.G0 = b - -64
	m.StepsLeft = c
	return H
A:
	m.StepsLeft = c - 1
	Fn6875(m, I, 2, -1)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = I
		v = R
		w = S
		x = T
		y = U
		z = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, d, H, k, I int32
	var e, ak, al, am, an, ao, ap, aq, t, ar, u, as, J, at, o, v int32
	var au, w, b, av, aw, K, L, ax, p, x, ay, y, az, aA, aB, f int32
	var aC, N, z, A, O, P, B, aD, Q, g, h, i, C, q, D, E int32
	var aE, R, aF, aG, l, S, r, T, aH, aI, aJ, F, G, aK, U, aL int32
	var aM, aN, V, W, X, Y, Z, aO, aP, aQ, aR, aS, aT, n, aU, aV int32
	var aW int32
	var aX int64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	d = l0
	H = l1
	k = l2
	I = s
	e = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	t = s
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	u = base.B2i32(d == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	o = u
	v = I
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	C = o
	q = k
	D = v
	E = e
m:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(t == R) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	l = C
	S = q
	r = D
	T = E
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	F = S
	G = T
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
b:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = af
	H = ag
	k = ah
	I = ai
	e = aj
	goto e
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	t = aq
	goto g
h:
	u = H
	goto i
j:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	o = at
	v = J
	goto k
l:
	if o != 0 {
		l = o
		S = k
		r = v
		T = e
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(w+16))))
	av = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		g = b
		h = av
		i = e
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	K = 0
	L = base.B2i32(aw == K)
	if L == K {
		goto x
	}
	aA = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = aA
		h = L
		i = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	f = aB
y:
	aX = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = base.I32_wrap_i64(int64(uint64(aX*base.I64_extend_i32_u(d-aC)) >> 48))
	z = int32(1) << (uint(N) % 32)
	A = int32(uint32(N)>>3)&8188 + f + 1852
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if z&O != 0 {
		g = f
		h = A
		i = z
		goto a
	}
	P = int32(int64(z) | int64(O))
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	B = f + 24
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	Q = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(Q)
	g = B
	h = Q
	i = P
a:
	C = g
	q = w
	D = h
	E = i
	goto m
x:
	ax = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = b
		h = ax
		i = e
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(x+36)))
	y = base.B2i32(ay != w)
	az = base.B2i32(base.B2i32(b&128 == p)&y == p)
	if base.B2i32(b&128 == p)&y == p {
		f = x
		goto y
	}
	g = x
	h = az
	i = y
	goto a
n:
	m.StepsLeft = c - 1
	Fn2787(m, q, d)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		V = C
		W = q
		X = D
		Y = E
		Z = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aJ
	G = aI
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, d, F)
	a = m.M
	c = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		V = l
		W = F
		X = r
		Y = G
		Z = U
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	goto b
w:
	m.StepsLeft = c
	return 0
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, H, d, k, I int32
	var e, ak, al, am, an, ao, ap, aq, t, ar, u, as, J, at, o, v int32
	var au, w, b, av, aw, K, L, ax, p, x, ay, y, az, aA, aB, f int32
	var aC, N, z, A, O, P, B, aD, Q, g, h, i, C, q, D, E int32
	var aE, R, aF, aG, l, S, r, T, aH, aI, aJ, F, G, aK, U, aL int32
	var aM, aN, V, W, X, Y, Z, aO, aP, aQ, aR, aS, aT, n, aU, aV int32
	var aW int32
	var aX int64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	H = l0
	d = l1
	k = l2
	I = s
	e = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	t = s
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	u = base.B2i32(d == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	o = u
	v = I
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	C = o
	q = k
	D = v
	E = e
m:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(t == R) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	l = C
	S = q
	r = D
	T = E
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	F = S
	G = T
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
b:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	H = af
	d = ag
	k = ah
	I = ai
	e = aj
	goto e
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	t = aq
	goto g
h:
	u = H
	goto i
j:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	o = at
	v = J
	goto k
l:
	if o != 0 {
		l = o
		S = k
		r = v
		T = e
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(w+16))))
	av = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		g = b
		h = av
		i = e
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	K = 0
	L = base.B2i32(aw == K)
	if L == K {
		goto x
	}
	aA = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = aA
		h = L
		i = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	f = aB
y:
	aX = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = base.I32_wrap_i64(int64(uint64(aX*base.I64_extend_i32_u(d-aC)) >> 48))
	z = int32(1) << (uint(N) % 32)
	A = int32(uint32(N)>>3)&8188 + f + 1852
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if z&O != 0 {
		g = f
		h = A
		i = z
		goto a
	}
	P = int32(int64(z) | int64(O))
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	B = f + 24
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	Q = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(Q)
	g = B
	h = Q
	i = P
a:
	C = g
	q = w
	D = h
	E = i
	goto m
x:
	ax = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = b
		h = ax
		i = e
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(x+36)))
	y = base.B2i32(ay != w)
	az = base.B2i32(base.B2i32(b&128 == p)&y == p)
	if base.B2i32(b&128 == p)&y == p {
		f = x
		goto y
	}
	g = x
	h = az
	i = y
	goto a
n:
	m.StepsLeft = c - 1
	Fn2787(m, q, d)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		V = C
		W = q
		X = D
		Y = E
		Z = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aJ
	G = aI
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, d, F)
	a = m.M
	c = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		V = l
		W = F
		X = r
		Y = G
		Z = U
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	goto b
w:
	m.StepsLeft = c
	return 0
}
func Fn2830(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, I, J, K, L, N, O, P, i, Q, R, j, t, u, k, v int32
	var w, S, f, x, T, c, g, y, d, l, U, V, z, W, n, o int32
	var X, p, A, Y, h, Z, aa, B, ab, q, r, ac, s, C, D, ad int32
	var E, F, ae, af, ag, G, ah, ai, H, aj, ak, al, am, an int32
	e = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	i = e
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	c = e
	g = e
	y = e
	d = e
	l = e
g:
	U = m.G1
	if U == 0 {
		goto h
	}
i:
	ad = m.G1
	E = 0
	if base.B2i32(ad == E)|base.B2i32(i == E) != 0 {
		goto j
	}
k:
	af = m.G1
	if af == 0 {
		goto l
	}
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	m.StepsLeft = b
	return
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	m.StepsLeft = b
	return
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto e
f:
	R = m.G0
	j = R - 16
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	u = *(*int32)(unsafe.Add(a, _consts[36]))
	if u != 0 {
		f = u
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if w != 0 {
		f = w
		goto b
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(t+32)))
	f = S
b:
	x = *(*int32)(unsafe.Add(a, uint32(f+144)))
	T = *(*int32)(unsafe.Add(a, uint32(f+148)))
	c = f
	g = x
	y = base.B2i32(x == T)
	d = t
	l = j
	goto g
h:
	if y == 0 {
		goto q
	}
	z = c + 140
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if g != 0 {
		goto r
	}
	n = 64
s:
	m.StepsLeft = b - 1
	o = Fn8130(m, W, n<<2)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+148))) = n
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	X = *(*int32)(unsafe.Add(a, uint32(c+144)))
	p = X
	A = o
t:
	*(*int32)(unsafe.Add(a, uint32(c+144))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(A+p<<2))) = l0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if Y == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	m.G0 = l + 16
	m.StepsLeft = b
	return
q:
	V = *(*int32)(unsafe.Add(a, uint32(c+140)))
	p = g
	A = V
	goto t
r:
	n = g << 1
	goto s
u:
	h = *(*int32)(unsafe.Add(a, uint32(d+600)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+604)))
	if h != Z {
		goto w
	}
	B = d + 596
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if h != 0 {
		goto x
	}
	q = 16
y:
	m.StepsLeft = b - 1
	r = Fn8130(m, ab, q<<2)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+604))) = q
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	ac = *(*int32)(unsafe.Add(a, uint32(d+600)))
	s = ac
	C = r
z:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d+600))) = s + D
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(C+s<<2))) = c
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(d+596)))
	s = h
	C = aa
	goto z
x:
	q = h << 1
	goto y
j:
	F = 0
	m.StepsLeft = b - 1
	Fn2289(m, 16778616, F)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = F
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn2289(m, 16778848, 0)
	a = m.M
	b = m.StepsLeft
	G = 1
	ah = m.G1
	if ah == G {
		H = G
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2834(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ac, C, D, e, E, F, G, n, f, o, h, p, i, d, ad int32
	var H, I, ae, J, q, r, K, L, N, j, g, af, O, ag, P, ah int32
	var ai, Q, R, aj, s, k, S, T, t, u, v, U, w, ak, x, al int32
	var l, y, z, V, W, am, an, X, Y, A, ao, Z, aa, B, ap, ab int32
	_, _ = al, am
	c = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	if ac == c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+544)))
	if C == 0 {
		goto a
	}
	D = l0 + 464
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto b
	}
	j = c
	g = c
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto d
	}
	Q = c
	R = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0+540))) = R
	*(*int32)(unsafe.Add(a, uint32(l0+536))) = Q
	if g == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	s = g
	k = aj
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	if k != 0 {
		goto h
	}
	z = S
i:
	V = (k + (z ^ -1)) << 2
	if V != 0 {
		goto j
	}
k:
	am = 18645872
	an = *(*int32)(unsafe.Add(a, _consts[53]))
	X = an - 1
	*(*int32)(unsafe.Add(a, _consts[53])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if Y != 0 {
		s = Y
		k = X
		goto g
	}
	A = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A+44)))
	m.StepsLeft = b - 1
	Fn8128(m, ao)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(A+40)))
	if Z != 0 {
		A = Z
		goto l
	}
	aa = l0 + 532
	B = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ap + 1
	ab = *(*int32)(unsafe.Add(a, uint32(B+40)))
	m.StepsLeft = b - 1
	Fn8128(m, B)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		B = ab
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	F = l0 + 468
	G = e + 8
	n = G
	f = c
	o = c
	h = C
	p = c
	i = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+18))))
	if ad == 0 {
		goto o
	}
	J = i
p:
	if f != p {
		goto q
	}
r:
	q = f + 1
	r = o
	K = h
	L = J
s:
	N = p + 1
	if E != N {
		n = n + 4
		f = q
		o = r
		h = K
		p = N
		i = L
		goto n
	}
	j = q
	g = r
	goto c
o:
	if h == 0 {
		I = i + 1
		*(*int32)(unsafe.Add(a, uint32(D))) = I
		ae = *(*int32)(unsafe.Add(a, uint32(F)))
		*(*int32)(unsafe.Add(a, uint32(d+40))) = ae
		*(*int32)(unsafe.Add(a, uint32(F))) = d
		J = I
		goto p
	}
	H = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0+544))) = H
	*(*int32)(unsafe.Add(a, uint32(d+40))) = o
	q = f
	r = d
	K = H
	L = i
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(G+f<<2))) = d
	goto r
d:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	O = 44
	ag = *(*int32)(unsafe.Add(a, uint32(af+O)))
	P = 4
	ah = *(*int32)(unsafe.Add(a, uint32(e+j<<2+P)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+O)))
	Q = ag + P
	R = ai + 65536
	goto e
f:
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(s+44)))
	u = S
	v = k
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	w = int32(uint32(u+v) >> (uint(U) % 32))
	ak = *(*int32)(unsafe.Add(a, uint32(T+w<<2)))
	x = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	al = base.B2i32(uint32(x) < uint32(t))
	if uint32(x) < uint32(t) {
		goto u
	}
	l = u
v:
	if uint32(x) < uint32(t) {
		goto w
	}
	y = w
x:
	if uint32(l) < uint32(y) {
		u = l
		v = y
		goto t
	}
	z = l
	goto i
u:
	l = w + U
	goto v
w:
	y = v
	goto x
j:
	W = T + z<<2
	base.MemoryCopy(m, W, W+4, V)
	goto k
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Q, R, S, T, U, n, V, W, X, Y, c, d, x, y, Z int32
	var aa, ab, ac, ad, ae, af, e, ag, ah, z, ai, q, l, aj, ak, al int32
	var r, am, A, an, B, ao, s, g, ap, C, D, aq, ar, E, as, at int32
	var f, au, av, aw, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, F, aK, aL, aM, aN, aO, aP, G, aQ, aR, aS, aT, aU, H int32
	var aV, aW, I, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, u, a7, a8 int32
	var a9, ba, bb, bc, bd, be, J, bf, bg, bh, bi, bj, bk, K, bl, bm int32
	var bn, bo, bp, bq, br, L, bs, bt, bu, v, bv, N, O, P, bw, bx int32
	var by, w, bz, h, i, j, k, bA, bB, bC, bD, bE, bF, o, bG, bH int32
	var bI int32
	var bJ int64
	_, _ = aX, bs
	p = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	c = l0
	d = l1
	x = p
	y = p
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	e = p
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	q = x
	l = y
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	s = q
	g = l
l:
	ap = m.G1
	C = 0
	if base.B2i32(ap == C)|base.B2i32(e == C) != 0 {
		goto m
	}
	E = s
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	f = E
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 4) != 0 {
		goto w
	}
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	O = c
	P = d
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 5) != 0 {
		goto A
	}
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	w = g
b:
	bz = m.G1
	if bz == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = V
	d = Y
	x = W
	y = X
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = k
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	m.StepsLeft = b
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto h
i:
	ah = m.G0
	z = ah - 16
	m.G0 = z
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = ai & 1
	l = z
	goto j
k:
	if q != 0 {
		w = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[36]))
	if ak == 0 {
		goto F
	}
G:
	r = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bJ = *(*int64)(unsafe.Add(a, uint32(r+8)))
	am = *(*int32)(unsafe.Add(a, uint32(r+4)))
	A = base.I32_wrap_i64(int64(uint64(bJ*base.I64_extend_i32_u(c-am)) >> 48))
	an = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(A)>>3)&8188+1596)))
	B = int32(uint32(an)>>(uint(A)%32)) & 1
	if B != 0 {
		w = l
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	s = B
	g = ao
	goto l
F:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	goto G
m:
	D = 1
	m.StepsLeft = b - 1
	aq = Fn8092(m, 16955105, 4, D, g)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == D {
		h = c
		i = d
		j = s
		k = 0
		goto a
	}
	E = aq
	goto n
o:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	f = at
	goto p
q:
	av = m.G1
	if av == 2 {
		goto H
	}
	t = f
I:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto J
	}
	F = 0
K:
	if base.B2i32(aC == 0)|base.B2i32(F == 0) != 0 {
		goto L
	}
c:
	H = 1
	aV = m.G1
	if aV == H {
		h = c
		i = d
		j = f
		k = H
		goto a
	}
	goto r
H:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = aB
	goto I
M:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + G
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + G
	goto c
J:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	F = aJ
	goto K
L:
	m.StepsLeft = b - 1
	Fn2892(m, t, 16885386, 7091, 16821708)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto M
	}
	goto c
s:
	I = 1
	m.StepsLeft = b - 1
	aX = Fn8092(m, 16955100, 4, I, g)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == I {
		h = c
		i = d
		j = f
		k = 2
		goto a
	}
	goto t
u:
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	u = c
O:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto P
	}
	J = 0
Q:
	if base.B2i32(a7 == 0)|base.B2i32(J == 0) != 0 {
		goto R
	}
d:
	bq = m.G1
	if bq == 1 {
		h = c
		i = d
		j = f
		k = 3
		goto a
	}
	goto v
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	u = a6
	goto O
S:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + K
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = u
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + K
	goto d
P:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = be
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2892(m, u, 16885386, 7091, 16821708)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto S
	}
	goto d
w:
	L = 1
	m.StepsLeft = b - 1
	bs = Fn8092(m, 16964839, 75, L, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == L {
		h = c
		i = d
		j = f
		k = 4
		goto a
	}
	goto x
y:
	v = d + 4
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	N = bv + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	O = v
	P = N
	goto z
A:
	m.StepsLeft = b - 1
	Fn2289(m, 16948771, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = O
		i = P
		j = f
		k = 5
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = w + 16
	goto E
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, d, h int32
	var c, N, i, u, j, af, ag, ah, ai, aj, ak, al, n, am, v, an int32
	var O, P, ao, w, f, ap, aq, o, ar, Q, as, at, k, au, av, aw int32
	var x, y, ax, R, ay, az, z, p, q, r, aA, J, aB, S, aC, A int32
	var s, aD, aE, B, aF, aG, aH, t, aI, aJ, aK, K, L, aL, aM, aN int32
	var aO, C, D, E, F, G, H, I, aP, aQ, aR, aS, aT, aU, g, aV int32
	var aW, aX int32
	l = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	d = l0
	h = l1
	c = l2
	N = l
	i = l
	u = l
	j = l
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	n = l
g:
	am = m.G1
	if am != 0 {
		goto h
	}
	v = base.B2i32(d == 0)
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	w = v
	f = u
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	o = w
m:
	ar = m.G1
	Q = 0
	if base.B2i32(ar == Q)|base.B2i32(n == Q) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		z = o
		p = i
		q = f
		r = j
		goto b
	}
	k = o
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	x = i
	y = j
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	az = m.G1
	if az == 0 {
		goto u
	}
v:
	z = k
	p = x
	q = f
	r = y
b:
	aA = m.G1
	if aA != 0 {
		goto w
	}
	J = base.B2i32(h == 0)
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	A = J
	s = z
z:
	aD = m.G1
	if aD == 0 {
		goto A
	}
	B = A
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	t = B
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	K = c
	L = q
H:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	aN = m.G1
	if aN == 0 {
		goto K
	}
c:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = Y
	h = Z
	c = aa
	N = ab
	i = ae
	u = ac
	j = ad
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = I
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 28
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
	n = al
	goto g
h:
	v = N
	goto i
j:
	if v != 0 {
		z = v
		p = i
		q = u
		r = j
		goto b
	}
	O = d & 3
	if O != 0 {
		z = O
		p = i
		q = u
		r = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	w = ao
	f = P
	goto k
l:
	if w != 0 {
		k = w
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aq
	goto m
n:
	m.StepsLeft = b - 1
	Fn2787(m, o, d)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		C = d
		D = c
		E = o
		F = i
		G = f
		H = j
		I = 0
		goto a
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	x = aw
	y = av
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, d, x)
	a = m.M
	b = m.StepsLeft
	R = 1
	ay = m.G1
	if ay == R {
		C = d
		D = c
		E = k
		F = x
		G = f
		H = y
		I = R
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto v
w:
	J = d
	goto x
y:
	if J != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	A = aC
	s = S
	goto z
A:
	if A != 0 {
		t = A
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aE
	goto B
C:
	m.StepsLeft = b - 1
	Fn2787(m, B, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		C = B
		D = c
		E = s
		F = p
		G = q
		H = r
		I = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	K = aK
	L = aJ
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, h, K)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = t
		D = K
		E = s
		F = p
		G = L
		H = r
		I = 3
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	goto c
L:
	m.StepsLeft = b
	return 0
}
func Fn3058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, an, ao, ap, aq, ar, j, as, at, au, av, aw, e, k, N, O int32
	var C, ax, ay, az, aA, aB, aC, aD, h, aE, P, Q, D, g, aF, R int32
	var S, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, aT int32
	var T, aU, U, aV, aW, aX, V, aY, aZ, W, X, a0, a1, a2, a3, a4 int32
	var a5, Y, a6, a7, a8, a9, ba, Z, bb, d, bc, i, bd, aa, ab, be int32
	var ac, E, bf, bg, v, w, bh, bi, ad, bj, ae, bk, l, af, bl, bm int32
	var n, bn, F, bo, bp, bq, br, bs, ag, bt, bu, c, ah, bv, bw, bx int32
	var by, bz, bA, bB, ai, bC, x, aj, bD, bE, G, H, bF, ak, bG, bH int32
	var al, y, bI, bJ, bK, bL, bM, bN, bO, am, bP, bQ, bR, z, bS, A int32
	var bT, bU, bV, bW, I, B, J, bX, bY, K, L, bZ, b0, b1, o, p int32
	var q, r, s, b2, b3, b4, b5, b6, b7, t, b8, b9, ca int32
	u = 0
	an = m.G1
	if an == 2 {
		goto h
	}
	e = l0
	k = l1
	N = u
	O = u
	C = u
i:
	ax = m.G1
	if ax == 2 {
		goto j
	}
	h = u
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	D = N
	g = O
m:
	aF = m.G1
	R = 0
	if base.B2i32(aF == R)|base.B2i32(h == R) != 0 {
		goto n
	}
	d = D
o:
	bc = m.G1
	if bc != 0 {
		goto p
	}
	i = base.B2i32(d == 2)
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	v = k
	w = d
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	ae = v
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	l = ae
	af = w
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	n = af
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	A = e
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	I = A
	B = l
	J = n
d:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	K = I
	L = B
H:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = as
	k = aw
	N = at
	O = au
	C = av
	goto i
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = s
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = b
	return 0
j:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto k
l:
	P = m.G0
	Q = P - 32
	m.G0 = Q
	D = P
	g = Q
	goto m
n:
	S = 0
	aG = m.G1
	if aG == 2 {
		goto L
	}
	f = k
M:
	aN = m.G1
	if aN == 2 {
		goto N
	}
	T = S
O:
	aU = m.G1
	if aU != 0 {
		goto P
	}
	U = base.B2i32(f == 0)
Q:
	aV = m.G1
	if aV == 0 {
		goto R
	}
S:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(T == V) != 0 {
		goto T
	}
	W = f
U:
	X = W
V:
	a0 = m.G1
	if a0 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G1
	if bb == 1 {
		o = e
		p = k
		q = D
		r = C
		s = 0
		goto a
	}
	d = Z
	goto o
L:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	f = aM
	goto M
X:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + Y
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = f
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Y
	Z = 0
	goto e
N:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	T = aT
	goto O
P:
	U = S
	goto Q
R:
	if U != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&31 == 7 {
		X = f
		goto V
	}
f:
	goto S
T:
	m.StepsLeft = b - 1
	aY = Fn4370(m, f, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto X
	}
	W = aY
	goto U
W:
	Z = X
	goto e
p:
	i = C
	goto q
r:
	if i != 0 {
		l = k
		af = d
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa&8192 == 0 {
		goto Y
	}
	ac = int32(uint32(aa)>>15) & 127
	if ac != 2 {
		I = e
		B = ac
		J = d
		goto d
	}
	E = d + 12
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = *(*int32)(unsafe.Add(a, uint32(E+4)))
	v = bf
	w = bg
	goto s
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ab != 2 {
		I = e
		B = ab
		J = d
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+20)))
	E = be
	goto Z
t:
	m.StepsLeft = b - 1
	bi = Fn3049(m, e, v, w)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bj = m.G1
	if bj == ad {
		o = e
		p = v
		q = w
		r = i
		s = ad
		goto a
	}
	ae = bi
	goto u
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return e
x:
	bm = *(*int32)(unsafe.Add(a, _consts[12]))
	n = bm
	goto y
z:
	F = 0
	bo = m.G1
	if bo == 2 {
		goto aa
	}
	c = l
	ah = F
ab:
	bv = m.G1
	if bv == 2 {
		goto ac
	}
	ai = F
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	x = ah
	aj = F
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
	H = x
ah:
	bF = m.G1
	ak = 0
	if base.B2i32(bF == ak)|base.B2i32(ai == ak) != 0 {
		goto ai
	}
	al = H
aj:
	y = al
c:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		o = e
		p = l
		q = n
		r = i
		s = 2
		goto a
	}
	A = z
	goto A
aa:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c = bt
	ah = bu
	goto ab
al:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	z = 0
	goto b
ac:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto ad
ae:
	if c == 2 {
		goto am
	}
	if c&1 != 0 {
		goto an
	}
	x = 16834725
	aj = base.B2i32(c&254 == 14)
	goto af
am:
	z = 16835561
	goto b
an:
	z = 16818999
	goto b
ag:
	if aj != 0 {
		y = x
		goto c
	}
	if c == 0 {
		goto g
	}
	if c&2 != 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 == 20 {
		y = x
		goto c
	}
g:
	if c == 6 {
		goto ao
	}
	G = 16855421
ap:
	switch c {
	case 0, 6:
		y = G
		goto c
	default:
	}
	H = G
	goto ah
ao:
	G = 16849923
	goto ap
ai:
	m.StepsLeft = b - 1
	bG = Fn6714(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto al
	}
	al = bG
	goto aj
ak:
	z = y
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	goto C
D:
	m.StepsLeft = b - 1
	Fn2269(m, n, 16927711, g)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		o = A
		p = l
		q = n
		r = i
		s = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bY
	L = g + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn2269(m, K, 16936482, L)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = K
		p = L
		q = J
		r = i
		s = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3059(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ap, aq, ar, as, at, i, au, av, aw, ax, ay, c, N, O, A int32
	var P, az, aA, aB, aC, aD, aE, aF, o, aG, aH, Q, R, S, T, aI int32
	var U, V, B, f, g, aJ, W, X, aK, aL, aM, aN, aO, Y, aP, aQ int32
	var p, Z, aR, aS, aT, aU, aV, aW, aX, aa, aY, aZ, C, a0, ab, a1 int32
	var a2, ac, a3, a4, a5, a6, a7, a8, a9, ad, ba, bb, bc, ae, bd, e int32
	var be, q, bf, bg, bh, d, af, r, ag, s, t, u, bi, bj, j, ah int32
	var k, v, ai, D, aj, bk, w, E, x, bl, ak, bm, l, y, al, am int32
	var an, z, F, G, bn, ao, bo, bp, bq, br, H, I, J, K, L, bs int32
	var bt, bu, bv, bw, bx, n, by, bz, bA int32
	h = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	N = h
	O = h
	A = h
	P = h
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	o = h
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	B = N
	f = O
	g = P
k:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	e = A
m:
	be = m.G1
	if be != 0 {
		goto n
	}
	q = base.B2i32(f == 0)
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	z = c
	F = q
	G = f
q:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
d:
	br = m.G1
	if br == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = au
	N = ay
	O = av
	A = aw
	P = ax
	goto g
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = L
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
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
	o = aF
	goto i
j:
	aH = m.G0
	Q = aH - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&32768 == 0 {
		goto v
	}
	T = c + 28
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = aI
w:
	B = U
	f = V
	g = Q
	goto k
v:
	S = int32(uint32(R) >> 16)
	U = S
	V = S & 15
	goto w
l:
	X = 0
	aK = m.G1
	if aK == 2 {
		goto x
	}
	p = f
	Z = X
y:
	aR = m.G1
	if aR == 2 {
		goto z
	}
	aa = X
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	C = Z
C:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(aa == ab) != 0 {
		goto D
	}
	ac = p
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G1
	if bd == 1 {
		H = c
		I = B
		J = f
		K = A
		L = 0
		goto a
	}
	e = ae
	goto m
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = aP
	Z = aQ
	goto y
G:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	ae = 0
	goto e
z:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto A
B:
	aZ = *(*int32)(unsafe.Add(a, _consts[33]))
	C = aZ
	goto C
D:
	m.StepsLeft = b - 1
	a1 = Fn1339(m, C, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto G
	}
	ac = a1
	goto E
F:
	ae = ac
	goto e
n:
	q = B
	goto o
p:
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bg&32 != 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = bh
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&32768 == 0 {
		goto J
	}
	ai = f << 2
	if ai == 0 {
		y = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if uint32(aj) <= uint32(D) {
		y = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	w = bk + D*12
	E = D + 1
	x = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if bl != -1 {
		goto L
	}
	l = x
M:
	if uint32(aj) <= uint32(E) {
		y = l
		goto b
	}
	if l != ai+d {
		w = w + 12
		E = E + 1
		x = l
		goto K
	}
	y = l
b:
	al = q
	am = f
	an = (y - d) >> 2
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	z = an
	F = al
	G = am
	goto q
H:
	d = e + 12
	goto I
J:
	r = f << 2
	if r == 0 {
		k = d
		v = r
		goto c
	}
	ag = int32(uint32(af)>>20) & 15
	if ag == 0 {
		k = d
		v = r
		goto c
	}
	s = 1
	t = d
	u = c + 20
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+(c+16)-1))))
	if bi != 0 {
		goto P
	}
	j = t
Q:
	if uint32(ag) <= uint32(s) {
		k = j
		v = u
		goto c
	}
	ah = u + 8
	if j != d+r {
		s = s + 1
		t = j
		u = ah
		goto O
	}
	k = j
	v = ah
c:
	al = k
	am = v
	an = (k - d) >> 2
	goto N
P:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	j = t + 4
	goto Q
L:
	ak = 4
	bm = *(*int32)(unsafe.Add(a, uint32(w+ak)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	l = x + ak
	goto M
r:
	m.StepsLeft = b - 1
	Fn2819(m, e)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bo = m.G1
	if bo == ao {
		H = z
		I = F
		J = G
		K = e
		L = ao
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn1371(m, e, z)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = z
		I = F
		J = G
		K = e
		L = 2
		goto a
	}
	goto d
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
}
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, p int32
	var g, i, B, E, F, j, k, ah, ai, aj, ak, al, am, an, l, ao int32
	var G, H, C, h, ap, I, J, aq, ar, c, as, n, at, K, au, av int32
	var L, aw, q, ax, ay, az, N, O, r, P, D, o, Q, s, aA, R int32
	var aB, aC, S, aD, t, aE, aF, aG, T, aH, aI, u, v, w, x, y int32
	var z, A, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR int32
	f = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	p = l0
	g = l1
	i = f
	B = f
	E = f
	F = f
	j = f
	k = f
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	l = f
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	C = E
	h = F
i:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(l == I) != 0 {
		goto j
	}
	c = B
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	n = C
m:
	at = m.G1
	if n != 0 {
		goto n
	}
	K = 1
o:
	if K == 0 {
		goto b
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	q = g
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	O = q
	r = n
	P = j
	D = k
u:
	o = O
	Q = i
	s = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto w
	}
	t = Q
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	T = t
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
b:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = Z
	g = ag
	i = aa
	B = ad
	E = ab
	F = ac
	j = ae
	k = af
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = A
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 32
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
	G = m.G0
	H = G - 16
	m.G0 = H
	C = G
	h = H
	goto i
j:
	J = 1
	m.StepsLeft = b - 1
	aq = Fn3079(m, J)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == J {
		u = g
		v = i
		w = B
		x = C
		y = j
		z = k
		A = 0
		goto a
	}
	c = aq
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	n = base.B2i32(p == g)
	goto m
n:
	K = at
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn4368(m, g, 8, 16842449, 3409)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		u = g
		v = i
		w = c
		x = n
		y = j
		z = k
		A = L
		goto a
	}
	q = av
	goto q
r:
	m.StepsLeft = b - 1
	Fn3008(m, q, 2023, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		u = q
		v = i
		w = c
		x = n
		y = j
		z = k
		A = 2
		goto a
	}
	goto s
t:
	N = 0
	O = N
	r = c + 12
	P = N
	D = c + 20
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&8192 == 0 {
		goto C
	}
	if uint32(o) < uint32(int32(uint32(R)>>15)&127) {
		S = r
		goto c
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	goto b
c:
	aD = *(*int32)(unsafe.Add(a, uint32(S+s)))
	t = aD
	goto x
C:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if aB <= o {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	S = aC
	goto c
y:
	m.StepsLeft = b - 1
	aF = Fn3205(m, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = o
		v = t
		w = c
		x = r
		y = s
		z = D
		A = 3
		goto a
	}
	T = aF
	goto z
A:
	o = o + 1
	Q = T
	s = s + 4
	goto v
B:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn3239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a7, a8, a9, ba, bb, k, bc, bd, be, bf, bg, bh, e, Z, aa int32
	var ab, f, g, bi, bj, bk, bl, bm, bn, bo, l, bp, az, F, bq, br int32
	var bs, bt, bu, G, bv, bw, bx, by, c, aA, n, aB, bz, bA, bB, bC int32
	var bD, bE, bF, ac, bG, o, h, bH, bI, aC, aD, ad, r, s, bJ, H int32
	var ae, af, bK, aE, bL, bM, aF, bN, aG, ag, bO, aH, aI, ah, I, ai int32
	var aj, bP, t, J, K, L, bQ, aJ, bR, bS, aK, aL, aM, aN, aO, bT int32
	var bU, bV, bW, bX, bY, N, bZ, b0, b1, aP, b2, u, b3, aQ, O, p int32
	var b4, b5, i, b6, ak, b7, b8, b9, ca, cb, v, cc, cd, ce, cf, cg int32
	var al, am, P, aR, aS, ch, ci, cj, ck, cl, cm, cn, aT, co, cp, an int32
	var aU, cq, cr, cs, ao, ap, ct, aV, cu, cv, aW, cw, cx, cy, cz, cA int32
	var cB, cC, w, cD, cE, cF, aX, aY, cG, d, cH, cI, aZ, a0, aq, Q int32
	var R, cJ, S, ar, as, cK, cL, cM, a1, cN, a2, cO, at, au, T, av int32
	var aw, cP, cQ, a3, ax, a4, cR, U, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var ay, c0, c1, c2, c3, c4, c5, c6, c7, a5, c8, c9, da, db, dc, dd int32
	var de, a6, df, dg, dh, di, dj, dk, dl, V, W, x, X, Y, dm, dn int32
	var do, y, z, A, B, C, D, E, dp, dq, dr, ds, dt, du, q, dv int32
	var dw, dx int32
	j = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	e = l0
	Z = j
	aa = j
	ab = j
	f = j
	g = j
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	l = j
k:
	bp = m.G1
	az = 0
	if base.B2i32(bp == az)|base.B2i32(l == az) != 0 {
		goto l
	}
	u = aa
m:
	b3 = m.G1
	if b3 == 0 {
		goto n
	}
	O = Z
	p = ab
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	i = O
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	d = u
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	aq = i
	Q = f
	R = g
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	as = aq
w:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	a1 = as
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	au = a1
	T = d
	av = Q
	aw = R
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	U = e
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	V = U
	W = au
	x = T
	X = av
	Y = aw
b:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = bc
	Z = bd
	aa = bh
	ab = be
	f = bf
	g = bg
	goto i
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = D
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 24
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = bo
	goto k
l:
	F = 0
	bq = m.G1
	if bq == 2 {
		goto L
	}
	c = e
	aA = F
	n = F
	aB = F
M:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	ac = F
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	o = aA
	h = aB
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	ad = o
	r = n
	s = h
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	af = ad
U:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(ac == aE) != 0 {
		goto V
	}
W:
	bM = m.G1
	if bM == 0 {
		goto X
	}
	aF = af
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
	aH = c
	aI = aF
aa:
	ah = aH
	I = aI
	ai = r
	aj = s
d:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	t = ah
	J = I
	K = ai
	L = aj
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(ac == 1) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		y = e
		z = Z
		A = aa
		B = ab
		C = f
		D = g
		E = 0
		goto a
	}
	u = aP
	goto m
L:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	by = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c = bv
	aA = bw
	n = by
	aB = bx
	goto M
f:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aO
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aM
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aP = 0
	goto e
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto O
P:
	o = 0
	h = base.B2i32(c == 2)
	goto Q
R:
	if h != 0 {
		ah = c
		I = o
		ai = n
		aj = h
		goto d
	}
	if c == 0 {
		t = c
		J = o
		K = n
		L = h
		goto c
	}
	if c&3 != 0 {
		t = c
		J = o
		K = n
		L = h
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&31 != 12 {
		t = c
		J = o
		K = n
		L = h
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	ad = aD
	r = aC
	s = aD
	goto S
T:
	H = ad
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18001724 {
		aF = H
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ae != 0 {
		H = ae
		goto af
	}
	af = ae
	goto U
V:
	m.StepsLeft = b - 1
	Fn2295(m, s, 18001724)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aK = c
		aL = af
		aM = r
		aN = s
		aO = 0
		goto f
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aG = c + 20
	ag = r & 1
	if ag != 0 {
		ah = ag
		I = aG
		ai = r
		aj = s
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ag
	aI = bO
	goto aa
ab:
	aP = I
	goto e
ac:
	m.StepsLeft = b - 1
	Fn2296(m, t, 16891472)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bR = m.G1
	if bR == aJ {
		aK = t
		aL = J
		aM = K
		aN = L
		aO = aJ
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(u+8)))
	O = base.B2i32(aQ == 0)
	p = aQ
	goto o
p:
	if O != 0 {
		au = O
		T = u
		av = f
		aw = g
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	i = b5
	goto q
r:
	ak = 0
	b7 = m.G1
	if b7 == 2 {
		goto ag
	}
	al = i
	am = 8
	P = 17889516
	aR = ak
	aS = ak
ah:
	ch = m.G1
	if ch == 2 {
		goto ai
	}
	aT = ak
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	ao = aR
	ap = aS
al:
	ct = m.G1
	aV = 0
	if base.B2i32(ct == aV)|base.B2i32(aT == aV) != 0 {
		goto am
	}
	aW = P
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = 1
	cG = m.G1
	if cG == aY {
		y = e
		z = i
		A = u
		B = p
		C = f
		D = g
		E = aY
		goto a
	}
	d = aX
	goto s
ag:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	al = cc
	am = cd
	P = ce
	aR = cg
	aS = cf
	goto ah
ap:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ao
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	aX = 0
	goto g
ai:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aT = cn
	goto aj
ak:
	cp = m.G0
	an = cp - 16
	m.G0 = an
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aU
	cq = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	ao = cs
	ap = an
	goto al
am:
	m.StepsLeft = b - 1
	cu = Fn2750(m, ao, al, am, P)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ap
	}
	aW = cu
	goto an
ao:
	m.G0 = ap + 16
	aX = aW
	goto g
t:
	if d == 0 {
		V = e
		W = i
		x = d
		X = f
		Y = g
		goto b
	}
	if d&3 != 0 {
		V = e
		W = i
		x = d
		X = f
		Y = g
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if cI&31 != 12 {
		V = e
		W = i
		x = d
		X = f
		Y = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a0 = aZ & -2
	aq = a0
	Q = aZ
	R = a0
	goto u
v:
	S = aq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17889516 {
		a1 = S
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ar != 0 {
		S = ar
		goto aq
	}
	as = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, R, 17889516)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		y = e
		z = as
		A = d
		B = p
		C = Q
		D = R
		E = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a2 = d + 20
	if Q&1 == 0 {
		goto ar
	}
	at = a2
as:
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	*(*int32)(unsafe.Add(a, uint32(at+4))) = p
	m.StepsLeft = b
	return d
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(a2)))
	at = cO
	goto as
D:
	m.StepsLeft = b - 1
	Fn4147(m, T)
	a = m.M
	b = m.StepsLeft
	cQ = m.G0
	a3 = 16
	ax = cQ - a3
	m.G0 = ax
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a4
	m.G0 = ax + a3
	cR = *(*int32)(unsafe.Add(a, uint32(a4+76)))
	U = cR
	goto E
F:
	cT = m.G1
	if cT == 2 {
		goto at
	}
	ay = U
au:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto av
	}
	a5 = 0
aw:
	if base.B2i32(c0 == 0)|base.B2i32(a5 == 0) != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
aA:
	dk = m.G1
	if dk == 1 {
		y = U
		z = au
		A = T
		B = p
		C = av
		D = aw
		E = 3
		goto a
	}
	goto G
at:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ay = cZ
	goto au
aB:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + a6
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ay
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a6
	goto aA
av:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a5 = c7
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2410(m, ay, 6, 10)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn2296(m, x, 16865324)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		y = V
		z = W
		A = x
		B = p
		C = X
		D = Y
		E = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3328(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aO, aP, aQ, aR, aS, p, aT, aU, aV, aW, c, V, y, z, aX int32
	var aY, aZ, a0, a1, a2, a3, q, a4, a5, r, a6, W, A, a7, X, Y int32
	var a8, a9, Z, aa, ab, ac, ad, ae, af, s, t, u, ba, ag, bb, f int32
	var bc, bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, d, ah, B, ai int32
	var aj, ak, bn, bo, bp, bq, br, bs, bt, al, bu, bv, bw, bx, am, an int32
	var by, C, ao, D, bz, ap, aq, v, l, E, ar, bA, bB, bC, F, bD int32
	var as, bE, bF, bG, bH, G, at, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, h, bS, bT, bU, au, bV, bW, bX, av, aw, ax, ay, az, H, I int32
	var J, bY, aA, bZ, i, b0, b1, b2, b3, b4, j, b5, b6, b7, b8, b9 int32
	var ca, e, aB, K, aC, aD, aE, cb, cc, cd, ce, cf, cg, ch, aF, ci int32
	var cj, ck, cl, aG, aH, cm, L, aI, N, cn, aJ, aK, w, n, O, aL int32
	var co, cp, cq, P, cr, aM, cs, ct, cu, cv, Q, aN, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, k, cG, cH, cI, cJ, cK, cL, R, S, T int32
	var U, cM, cN, cO, cP, cQ, cR, x, cS, cT, cU int32
	o = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	c = l0
	V = o
	y = o
	z = o
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	q = o
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	r = V
k:
	a6 = m.G1
	if r != 0 {
		goto l
	}
	W = 1
m:
	A = 0
	a7 = m.G1
	if base.B2i32(a7 == A)|base.B2i32(q == A) != 0 {
		goto n
	}
	X = A
o:
	if X != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	s = r
	t = y
	u = z
s:
	ba = m.G1
	ag = 0
	if t&base.B2i32(ba == ag) == ag {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	H = s
	I = t
	J = u
w:
	bY = m.G1
	aA = 0
	if I&base.B2i32(bY == aA) == aA {
		goto x
	}
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = aT
	V = aU
	y = aW
	z = aV
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = U
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	q = a3
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = base.B2i32(a5 < 0)
	goto k
l:
	W = a6
	goto m
n:
	X = W
	goto o
p:
	Y = 1
	m.StepsLeft = b - 1
	Fn3329(m, c, Y)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		R = r
		S = y
		T = z
		U = 0
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c+124))) = 2
	Z = c + 48
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	ab = c + 32
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		goto D
	}
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ad
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	ae = c + 84
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = ae
	t = base.B2i32(af == ad)
	u = af
	goto s
B:
	m.StepsLeft = b - 1
	Fn2888(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn2888(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	goto E
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	goto u
F:
	f = 0
	bc = m.G1
	if bc == 2 {
		goto J
	}
	d = u
	ah = f
	B = f
	ai = f
	aj = f
	ak = f
K:
	bn = m.G1
	if bn == 2 {
		goto L
	}
	al = f
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	C = ah
	ao = B
	D = ak
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	ap = C
	aq = ao
	v = aj
Q:
	l = ap
	E = aq
	ar = ai
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto S
	}
	F = ar
T:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(al == as) != 0 {
		goto U
	}
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
b:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
c:
	au = 1
	bV = m.G1
	if bV == au {
		R = s
		S = t
		T = u
		U = au
		goto a
	}
	goto G
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bh
	ah = bm
	B = bi
	ai = bj
	aj = bk
	ak = bl
	goto K
Y:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	goto c
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if bv != 0 {
		goto Z
	}
	am = B
aa:
	an = d + 60
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	C = base.B2i32(by <= 0)
	ao = am
	D = an
	goto O
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn2888(m, bw)
	a = m.M
	b = m.StepsLeft
	am = bx
	goto aa
P:
	if C != 0 {
		goto b
	}
	ap = 16
	aq = 0
	v = d + 48
	goto Q
S:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+l-16)))
	F = bC
	goto T
U:
	m.StepsLeft = b - 1
	Fn6615(m, F)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto Y
	}
	goto V
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+l-12)))
	m.StepsLeft = b - 1
	Fn2888(m, bH)
	a = m.M
	b = m.StepsLeft
	G = E + 1
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = base.B2i32(G < at)
	if G < at {
		l = l + 24
		E = G
		ar = bI
		goto R
	}
	goto b
X:
	bK = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn2888(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn2888(m, bL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto I
v:
	av = c + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ab
	}
ac:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ax
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	ay = c + 104
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = ay
	I = base.B2i32(az == ax)
	J = az
	goto w
ab:
	m.StepsLeft = b - 1
	Fn2888(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto ac
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 2) != 0 {
		goto ad
	}
ae:
	cK = m.G1
	if cK == 0 {
		goto af
	}
ag:
	goto y
ad:
	i = 0
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	e = J
	aB = i
	K = i
	aC = i
	aD = i
	aE = i
ai:
	cb = m.G1
	if cb == 2 {
		goto aj
	}
	aF = i
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	L = aB
	aI = K
	N = aE
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	aJ = L
	aK = aI
	w = aD
ao:
	n = aJ
	O = aK
	aL = aC
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto aq
	}
	P = aL
ar:
	cr = m.G1
	aM = 0
	if base.B2i32(cr == aM)|base.B2i32(aF == aM) != 0 {
		goto as
	}
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
d:
	cx = m.G1
	if cx == 0 {
		goto av
	}
e:
	cJ = m.G1
	if cJ == 1 {
		R = H
		S = I
		T = J
		U = 2
		goto a
	}
	goto ae
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = b5
	aB = ca
	K = b6
	aC = b7
	aD = b8
	aE = b9
	goto ai
aw:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	goto e
aj:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aF = ch
	goto ak
al:
	cj = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cj != 0 {
		goto ax
	}
	aG = K
ay:
	aH = e + 60
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = base.B2i32(cm <= 0)
	aI = aG
	N = aH
	goto am
ax:
	ck = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn2888(m, ck)
	a = m.M
	b = m.StepsLeft
	aG = cl
	goto ay
an:
	if L != 0 {
		goto d
	}
	aJ = 16
	aK = 0
	w = e + 48
	goto ao
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+n-16)))
	P = cq
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6615(m, P)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aw
	}
	goto at
au:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+n-12)))
	m.StepsLeft = b - 1
	Fn2888(m, cv)
	a = m.M
	b = m.StepsLeft
	Q = O + 1
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	cw = base.B2i32(Q < aN)
	if Q < aN {
		n = n + 24
		O = Q
		aL = cw
		goto ap
	}
	goto d
av:
	cy = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn2888(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn2888(m, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto ag
z:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto A
}
func Fn3468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aF, aG, aH, aI, aJ, y, aK, aL, aM, g, z, n, aN, aO, aP int32
	var aQ, aR, aS, aT, e, aU, af, aV, aW, A, aX, o, aY, aZ, ag, f int32
	var p, a0, a1, a2, B, ah, a3, ai, a4, a5, aj, a6, ak, C, al, a7 int32
	var a8, q, r, a9, h, ba, bb, bc, bd, be, c, bf, bg, bh, bi, bj int32
	var bk, bl, bm, D, E, F, G, H, am, an, ao, bn, bo, bp, bq, br int32
	var bs, bt, ap, bu, bv, I, J, bw, bx, aq, s, K, L, N, by, ar int32
	var bz, bA, as, bB, bC, bD, bE, bF, bG, bH, d, bI, bJ, bK, at, au int32
	var bL, O, bM, P, t, u, bN, Q, R, av, aw, S, T, bO, bP, v int32
	var bQ, bR, bS, ax, U, V, bT, bU, w, bV, bW, bX, W, X, Y, bY int32
	var Z, bZ, b0, b1, b2, b3, ay, b4, b5, az, aA, b6, b7, b8, b9, ca int32
	var cb, cc, aB, cd, ce, aa, aC, ab, ac, cf, aD, cg, ch, ci, cj, ck int32
	var cl, cm, cn, aE, co, cp, cq, cr, cs, ct, ad, cu, cv, cw, i, j int32
	var k, l, cx, cy, cz, cA, cB, cC, ae, cD, cE, cF int32
	x = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	g = l0
	z = x
	n = x
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	e = x
h:
	aU = m.G1
	af = 0
	if base.B2i32(aU == af)|base.B2i32(e == af) != 0 {
		goto i
	}
	A = z
j:
	aX = m.G1
	if aX != 0 {
		goto k
	}
	o = base.B2i32(A == 0)
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	f = g
	p = o
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	q = p
	r = n
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	O = f
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	P = O
	t = q
	u = r
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	aw = P
	S = t
	T = u
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	v = aw
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	ax = v
	U = S
	V = T
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	w = ax
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	W = w
	X = U
	Y = V
H:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	cs = m.G1
	if cs == 0 {
		goto K
	}
	ad = W
L:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = aK
	z = aM
	n = aL
	goto f
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = l
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = k
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	m.StepsLeft = b
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	e = aT
	goto h
i:
	m.StepsLeft = b - 1
	aV = Fn3367(m, g)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = g
		j = z
		k = n
		l = 0
		goto a
	}
	A = aV
	goto j
k:
	o = A
	goto l
m:
	if o != 0 {
		aw = g
		S = o
		T = n
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	f = ag
	p = base.B2i32(ag == 0)
	goto n
o:
	if p != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1&31 == 11 {
		P = f
		t = p
		u = n
		goto t
	}
b:
	a2 = m.G0
	B = a2 - 16
	m.G0 = B
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	ai = Fn6879(m, a3)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto P
	}
	aj = 0
Q:
	m.G0 = B + 16
	a6 = m.G0
	ak = 16
	C = a6 - ak
	m.G0 = C
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = al
	a7 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	a8 = Fn6861(m, a7)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + ak
	q = aj
	r = base.B2i32(a8 != 0)
	goto p
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	aj = a5
	goto Q
q:
	h = 0
	ba = m.G1
	if ba == 2 {
		goto R
	}
	D = f
	E = q
	F = h
	G = h
	H = r
	am = h
	an = h
	ao = h
S:
	bn = m.G1
	if bn == 2 {
		goto T
	}
	ap = h
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	s = H
	K = am
	L = an
	N = ao
W:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(ap == ar) != 0 {
		goto X
	}
	as = s
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bL = m.G1
	if bL == au {
		i = f
		j = q
		k = r
		l = au
		goto a
	}
	O = at
	goto r
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = bf
	E = bg
	F = bh
	G = bi
	H = bj
	am = bm
	an = bk
	ao = bl
	goto S
aa:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
	at = 0
	goto c
T:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ap = bt
	goto U
V:
	bv = m.G0
	I = bv - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	bw = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	if H != 0 {
		goto ab
	}
	aq = 0
ac:
	s = aq
	K = bx
	L = I
	N = J
	goto W
ab:
	aq = 3
	goto ac
X:
	m.StepsLeft = b - 1
	bz = Fn7042(m, N, D, E, F, G, s, K)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto aa
	}
	as = bz
	goto Y
Z:
	m.G0 = L + 16
	at = as
	goto c
s:
	m.StepsLeft = b
	return O
u:
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if Q == 0 {
		ax = Q
		U = t
		V = u
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if R < 0 {
		W = R
		X = t
		Y = u
		goto H
	}
	av = 1
	m.StepsLeft = b
	return R<<(uint(av)%32) | av
w:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bP
	goto x
y:
	m.StepsLeft = b - 1
	Fn2269(m, v, 16834097, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = v
		j = S
		k = T
		l = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bU = *(*int32)(unsafe.Add(a, _consts[48]))
	w = bU
	goto D
E:
	m.StepsLeft = b - 1
	Fn2269(m, w, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = w
		j = U
		k = V
		l = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Z = 0
	bZ = m.G1
	if bZ == 2 {
		goto ad
	}
	az = Z
	aA = Z
ae:
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	aB = Z
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	ab = az
	ac = aA
ai:
	cf = m.G1
	aD = 0
	if base.B2i32(cf == aD)|base.B2i32(aB == aD) != 0 {
		goto aj
	}
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
d:
	cr = m.G1
	if cr == 1 {
		i = W
		j = X
		k = Y
		l = 4
		goto a
	}
	goto J
ad:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = b5
	aA = b4
	goto ae
am:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ac
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ab
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto d
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aB = cc
	goto ag
ah:
	ce = m.G0
	aa = ce - 16
	m.G0 = aa
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aC
	ab = aC
	ac = aa
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6360(m, ab)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto am
	}
	goto ak
al:
	m.G0 = ac + 16
	goto d
K:
	ct = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = ct
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, ad, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = ad
		j = X
		k = Y
		l = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3472(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aZ, a0, a1, a2, a3, o, a4, a5, a6, a7, a8, c, ak, A, B int32
	var C, a9, ba, bb, bc, bd, be, bf, f, bg, bh, al, L, am, bi, bj int32
	var p, bk, an, bl, ao, bm, bn, D, bo, bp, ap, d, aq, N, O, bq int32
	var br, q, bs, ar, bt, bu, as, bv, P, bw, E, bx, by, bz, bA, at int32
	var Q, au, bB, bC, g, h, bD, F, bE, bF, bG, bH, bI, i, bJ, bK int32
	var bL, bM, bN, bO, R, G, r, S, T, av, bP, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, e, aw, H, V, s, bY, ax, W, bZ, ay, az, b0 int32
	var b1, X, b2, aA, Y, Z, b3, b4, aB, b5, aC, b6, aD, aE, aF, aG int32
	var b7, b8, b9, ca, cb, cc, j, cd, ce, cf, aH, cg, aa, ch, aI, ci int32
	var aJ, cj, aK, ab, ck, cl, cm, I, cn, aL, co, aM, aN, aO, aP, cp int32
	var cq, ac, aQ, cr, aR, cs, ct, J, cu, aS, ad, cv, t, cw, cx, cy int32
	var cz, cA, k, cB, cC, cD, cE, cF, cG, K, ae, af, ag, ah, aT, cH int32
	var cI, cJ, cK, cL, cM, cN, aU, cO, cP, ai, cQ, aV, cR, cS, aW, cT int32
	var cU, cV, cW, cX, cY, cZ, l, c0, c1, c2, aX, c3, aY, aj, c4, u int32
	var v, w, x, y, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	c = l0
	ak = n
	A = n
	B = n
	C = n
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	f = n
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = ak
k:
	bk = m.G1
	if p != 0 {
		goto l
	}
	an = 1
m:
	if an != 0 {
		goto n
	}
	aM = p
	aN = A
	aO = B
	aP = C
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = aM
q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
	aY = c
s:
	aj = aY
b:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a4
	ak = a8
	A = a5
	B = a6
	C = a7
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto i
j:
	bh = m.G0
	al = 16
	L = bh - al
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn6862(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + al
	p = base.B2i32(base.B2i32(bj != 0) == 0)
	goto k
l:
	an = bk
	goto m
n:
	bl = m.G1
	ao = 0
	if base.B2i32(bl == ao)|base.B2i32(f == ao) != 0 {
		goto u
	}
	D = p
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = D
	d = A
x:
	aq = ap
	N = B
	O = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto z
	}
	q = aq
A:
	bs = m.G1
	if q != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	E = q
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	g = N
	h = O
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aa = E
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	ab = aa
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	I = ab
M:
	cn = m.G1
	if I != 0 {
		goto N
	}
	aL = 1
O:
	if aL == 0 {
		aq = I
		N = g
		O = h
		goto y
	}
	co = m.G1
	if co == 0 {
		aj = c
		goto b
	}
	aM = I
	aN = d
	aO = g
	aP = h
	goto o
u:
	m.StepsLeft = b - 1
	bm = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = p
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	D = bm
	goto v
w:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aj = c
		goto b
	}
	ap = bp
	d = c + 20
	goto x
z:
	br = *(*int32)(unsafe.Add(a, _consts[57]))
	q = br
	goto A
B:
	ar = bs
	goto C
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	P = q
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
S:
	E = P
	goto E
P:
	m.StepsLeft = b - 1
	bu = Fn6212(m, 16851108, 9)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		u = q
		v = d
		w = N
		x = O
		y = as
		goto a
	}
	P = bu
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[57])) = P
	goto S
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bA = m.G0
	at = 16
	Q = bA - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bC = Fn6861(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	g = bC
	h = bz
	goto G
H:
	F = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	R = h
	G = E
	r = 2264
	S = c
	T = g
	av = F
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	U = F
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	H = R
	V = T
	s = av
Y:
	bY = m.G1
	if H != 0 {
		goto Z
	}
	ax = 1
aa:
	W = 0
	bZ = m.G1
	if base.B2i32(bZ == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	ay = W
ac:
	if ay != 0 {
		goto ad
	}
	X = V
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aC = r
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		u = E
		v = d
		w = g
		x = h
		y = 2
		goto a
	}
	aa = aH
	goto I
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = bJ
	G = bK
	r = bL
	S = bM
	T = bN
	av = bO
	goto U
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aG
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aH = 0
	goto c
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	U = bV
	goto W
X:
	bX = m.G0
	e = bX - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	aw = 0
	H = base.B2i32(r == aw)
	V = aw
	s = e
	goto Y
Z:
	ax = bY
	goto aa
ab:
	ay = ax
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn4687(m, r, S, az, -1)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aD = H
		aE = G
		aF = V
		aG = az
		goto d
	}
	X = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	Y = s + 8
	Z = aA
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn7057(m, 3995, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b5 = m.G1
	if b5 == aB {
		aD = Y
		aE = Z
		aF = X
		aG = aB
		goto d
	}
	aC = b4
	goto ai
aj:
	m.G0 = s + 32
	aH = aC
	goto c
J:
	aI = base.B2i32(aa == 10)
	if aI == 0 {
		goto ak
	}
	aK = aI
al:
	ab = aK
	goto K
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = ci + 41
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cj)
	aK = aJ
	goto al
L:
	m.StepsLeft = b - 1
	cl = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		u = ab
		v = d
		w = g
		x = h
		y = 3
		goto a
	}
	I = cl
	goto M
N:
	aL = cn
	goto O
p:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn6879(m, cr)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cu = Fn6218(m, J)
	a = m.M
	b = m.StepsLeft
	aS = cu
ap:
	ad = aS
	goto q
am:
	cs = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	J = ct
	goto an
ao:
	aS = J<<8 | 14
	goto ap
r:
	t = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	K = c
	ae = ad
	af = t
	ag = t
	ah = t
	aT = t
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aU = t
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	ai = aT
av:
	cQ = m.G1
	aV = 0
	if base.B2i32(cQ == aV)|base.B2i32(aU == aV) != 0 {
		goto aw
	}
	aW = K
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		u = ad
		v = aN
		w = aO
		x = aP
		y = 4
		goto a
	}
	aY = aX
	goto s
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = cB
	ae = cC
	af = cD
	ag = cE
	ah = cF
	aT = cG
	goto ar
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	aX = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aU = cN
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn2118(m, K, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aW = cR
	goto ax
ay:
	aX = aW
	goto e
t:
	m.StepsLeft = b
	return aj
}
func Fn3473(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aZ, a0, a1, a2, a3, o, a4, a5, a6, a7, a8, c, ak, A, B int32
	var C, a9, ba, bb, bc, bd, be, bf, f, bg, bh, al, L, am, bi, bj int32
	var p, bk, an, bl, ao, bm, bn, D, bo, bp, ap, d, aq, N, O, bq int32
	var br, q, bs, ar, bt, bu, as, bv, P, bw, E, bx, by, bz, bA, at int32
	var Q, au, bB, bC, g, h, bD, F, bE, bF, bG, bH, bI, i, bJ, bK int32
	var bL, bM, bN, bO, R, G, r, S, T, av, bP, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, e, aw, H, V, s, bY, ax, W, bZ, ay, az, b0 int32
	var b1, X, b2, aA, Y, Z, b3, b4, aB, b5, aC, b6, aD, aE, aF, aG int32
	var b7, b8, b9, ca, cb, cc, j, cd, ce, cf, aH, cg, aa, ch, aI, ci int32
	var aJ, cj, aK, ab, ck, cl, cm, I, cn, aL, co, aM, aN, aO, aP, cp int32
	var cq, ac, aQ, cr, aR, cs, ct, J, cu, aS, ad, cv, t, cw, cx, cy int32
	var cz, cA, k, cB, cC, cD, cE, cF, cG, K, ae, af, ag, ah, aT, cH int32
	var cI, cJ, cK, cL, cM, cN, aU, cO, cP, ai, cQ, aV, cR, cS, aW, cT int32
	var cU, cV, cW, cX, cY, cZ, l, c0, c1, c2, aX, c3, aY, aj, c4, u int32
	var v, w, x, y, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	c = l0
	ak = n
	A = n
	B = n
	C = n
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	f = n
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = ak
k:
	bk = m.G1
	if p != 0 {
		goto l
	}
	an = 1
m:
	if an != 0 {
		goto n
	}
	aM = p
	aN = A
	aO = B
	aP = C
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = aM
q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
	aY = c
s:
	aj = aY
b:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a4
	ak = a8
	A = a5
	B = a6
	C = a7
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto i
j:
	bh = m.G0
	al = 16
	L = bh - al
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn6862(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + al
	p = base.B2i32(base.B2i32(bj != 0) == 0)
	goto k
l:
	an = bk
	goto m
n:
	bl = m.G1
	ao = 0
	if base.B2i32(bl == ao)|base.B2i32(f == ao) != 0 {
		goto u
	}
	D = p
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = D
	d = A
x:
	aq = ap
	N = B
	O = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto z
	}
	q = aq
A:
	bs = m.G1
	if q != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	E = q
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	g = N
	h = O
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aa = E
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	ab = aa
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	I = ab
M:
	cn = m.G1
	if I != 0 {
		goto N
	}
	aL = 1
O:
	if aL == 0 {
		aq = I
		N = g
		O = h
		goto y
	}
	co = m.G1
	if co == 0 {
		aj = c
		goto b
	}
	aM = I
	aN = d
	aO = g
	aP = h
	goto o
u:
	m.StepsLeft = b - 1
	bm = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = p
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	D = bm
	goto v
w:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aj = c
		goto b
	}
	ap = bp
	d = c + 20
	goto x
z:
	br = *(*int32)(unsafe.Add(a, _consts[58]))
	q = br
	goto A
B:
	ar = bs
	goto C
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	P = q
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
S:
	E = P
	goto E
P:
	m.StepsLeft = b - 1
	bu = Fn6212(m, 16820855, 9)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		u = q
		v = d
		w = N
		x = O
		y = as
		goto a
	}
	P = bu
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[58])) = P
	goto S
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bA = m.G0
	at = 16
	Q = bA - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bC = Fn6861(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	g = bC
	h = bz
	goto G
H:
	F = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	R = h
	G = E
	r = 2264
	S = c
	T = g
	av = F
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	U = F
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	H = R
	V = T
	s = av
Y:
	bY = m.G1
	if H != 0 {
		goto Z
	}
	ax = 1
aa:
	W = 0
	bZ = m.G1
	if base.B2i32(bZ == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	ay = W
ac:
	if ay != 0 {
		goto ad
	}
	X = V
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aC = r
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		u = E
		v = d
		w = g
		x = h
		y = 2
		goto a
	}
	aa = aH
	goto I
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = bJ
	G = bK
	r = bL
	S = bM
	T = bN
	av = bO
	goto U
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aG
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aH = 0
	goto c
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	U = bV
	goto W
X:
	bX = m.G0
	e = bX - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	aw = 0
	H = base.B2i32(r == aw)
	V = aw
	s = e
	goto Y
Z:
	ax = bY
	goto aa
ab:
	ay = ax
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn4687(m, r, S, az, -1)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aD = H
		aE = G
		aF = V
		aG = az
		goto d
	}
	X = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	Y = s + 8
	Z = aA
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn7057(m, 3995, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b5 = m.G1
	if b5 == aB {
		aD = Y
		aE = Z
		aF = X
		aG = aB
		goto d
	}
	aC = b4
	goto ai
aj:
	m.G0 = s + 32
	aH = aC
	goto c
J:
	aI = base.B2i32(aa == 10)
	if aI == 0 {
		goto ak
	}
	aK = aI
al:
	ab = aK
	goto K
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = ci + 41
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cj)
	aK = aJ
	goto al
L:
	m.StepsLeft = b - 1
	cl = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		u = ab
		v = d
		w = g
		x = h
		y = 3
		goto a
	}
	I = cl
	goto M
N:
	aL = cn
	goto O
p:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn6879(m, cr)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cu = Fn6218(m, J)
	a = m.M
	b = m.StepsLeft
	aS = cu
ap:
	ad = aS
	goto q
am:
	cs = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	J = ct
	goto an
ao:
	aS = J<<8 | 14
	goto ap
r:
	t = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	K = c
	ae = ad
	af = t
	ag = t
	ah = t
	aT = t
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aU = t
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	ai = aT
av:
	cQ = m.G1
	aV = 0
	if base.B2i32(cQ == aV)|base.B2i32(aU == aV) != 0 {
		goto aw
	}
	aW = K
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		u = ad
		v = aN
		w = aO
		x = aP
		y = 4
		goto a
	}
	aY = aX
	goto s
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = cB
	ae = cC
	af = cD
	ag = cE
	ah = cF
	aT = cG
	goto ar
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	aX = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aU = cN
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn2118(m, K, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aW = cR
	goto ax
ay:
	aX = aW
	goto e
t:
	m.StepsLeft = b
	return aj
}
func Fn3474(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aZ, a0, a1, a2, a3, o, a4, a5, a6, a7, a8, c, ak, A, B int32
	var C, a9, ba, bb, bc, bd, be, bf, f, bg, bh, al, L, am, bi, bj int32
	var p, bk, an, bl, ao, bm, bn, D, bo, bp, ap, d, aq, N, O, bq int32
	var br, q, bs, ar, bt, bu, as, bv, P, bw, E, bx, by, bz, bA, at int32
	var Q, au, bB, bC, g, h, bD, F, bE, bF, bG, bH, bI, i, bJ, bK int32
	var bL, bM, bN, bO, R, G, r, S, T, av, bP, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, e, aw, H, V, s, bY, ax, W, bZ, ay, az, b0 int32
	var b1, X, b2, aA, Y, Z, b3, b4, aB, b5, aC, b6, aD, aE, aF, aG int32
	var b7, b8, b9, ca, cb, cc, j, cd, ce, cf, aH, cg, aa, ch, aI, ci int32
	var aJ, cj, aK, ab, ck, cl, cm, I, cn, aL, co, aM, aN, aO, aP, cp int32
	var cq, ac, aQ, cr, aR, cs, ct, J, cu, aS, ad, cv, t, cw, cx, cy int32
	var cz, cA, k, cB, cC, cD, cE, cF, cG, K, ae, af, ag, ah, aT, cH int32
	var cI, cJ, cK, cL, cM, cN, aU, cO, cP, ai, cQ, aV, cR, cS, aW, cT int32
	var cU, cV, cW, cX, cY, cZ, l, c0, c1, c2, aX, c3, aY, aj, c4, u int32
	var v, w, x, y, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	n = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	c = l0
	ak = n
	A = n
	B = n
	C = n
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	f = n
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = ak
k:
	bk = m.G1
	if p != 0 {
		goto l
	}
	an = 1
m:
	if an != 0 {
		goto n
	}
	aM = p
	aN = A
	aO = B
	aP = C
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = aM
q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
	aY = c
s:
	aj = aY
b:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a4
	ak = a8
	A = a5
	B = a6
	C = a7
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto i
j:
	bh = m.G0
	al = 16
	L = bh - al
	m.G0 = L
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bj = Fn6862(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + al
	p = base.B2i32(base.B2i32(bj != 0) == 0)
	goto k
l:
	an = bk
	goto m
n:
	bl = m.G1
	ao = 0
	if base.B2i32(bl == ao)|base.B2i32(f == ao) != 0 {
		goto u
	}
	D = p
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = D
	d = A
x:
	aq = ap
	N = B
	O = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto z
	}
	q = aq
A:
	bs = m.G1
	if q != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	E = q
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	g = N
	h = O
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aa = E
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	ab = aa
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	I = ab
M:
	cn = m.G1
	if I != 0 {
		goto N
	}
	aL = 1
O:
	if aL == 0 {
		aq = I
		N = g
		O = h
		goto y
	}
	co = m.G1
	if co == 0 {
		aj = c
		goto b
	}
	aM = I
	aN = d
	aO = g
	aP = h
	goto o
u:
	m.StepsLeft = b - 1
	bm = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = p
		v = A
		w = B
		x = C
		y = 0
		goto a
	}
	D = bm
	goto v
w:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aj = c
		goto b
	}
	ap = bp
	d = c + 20
	goto x
z:
	br = *(*int32)(unsafe.Add(a, _consts[59]))
	q = br
	goto A
B:
	ar = bs
	goto C
D:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	P = q
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
S:
	E = P
	goto E
P:
	m.StepsLeft = b - 1
	bu = Fn6212(m, 16787017, 14)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		u = q
		v = d
		w = N
		x = O
		y = as
		goto a
	}
	P = bu
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[59])) = P
	goto S
F:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bA = m.G0
	at = 16
	Q = bA - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	bC = Fn6861(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	g = bC
	h = bz
	goto G
H:
	F = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	R = h
	G = E
	r = 2264
	S = c
	T = g
	av = F
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	U = F
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	H = R
	V = T
	s = av
Y:
	bY = m.G1
	if H != 0 {
		goto Z
	}
	ax = 1
aa:
	W = 0
	bZ = m.G1
	if base.B2i32(bZ == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	ay = W
ac:
	if ay != 0 {
		goto ad
	}
	X = V
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aC = r
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cg = m.G1
	if cg == 1 {
		u = E
		v = d
		w = g
		x = h
		y = 2
		goto a
	}
	aa = aH
	goto I
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = bJ
	G = bK
	r = bL
	S = bM
	T = bN
	av = bO
	goto U
d:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aG
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aH = 0
	goto c
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	U = bV
	goto W
X:
	bX = m.G0
	e = bX - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	aw = 0
	H = base.B2i32(r == aw)
	V = aw
	s = e
	goto Y
Z:
	ax = bY
	goto aa
ab:
	ay = ax
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn4687(m, r, S, az, -1)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aD = H
		aE = G
		aF = V
		aG = az
		goto d
	}
	X = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	Y = s + 8
	Z = aA
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn7057(m, 3995, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b5 = m.G1
	if b5 == aB {
		aD = Y
		aE = Z
		aF = X
		aG = aB
		goto d
	}
	aC = b4
	goto ai
aj:
	m.G0 = s + 32
	aH = aC
	goto c
J:
	aI = base.B2i32(aa == 10)
	if aI == 0 {
		goto ak
	}
	aK = aI
al:
	ab = aK
	goto K
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = ci + 41
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cj)
	aK = aJ
	goto al
L:
	m.StepsLeft = b - 1
	cl = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		u = ab
		v = d
		w = g
		x = h
		y = 3
		goto a
	}
	I = cl
	goto M
N:
	aL = cn
	goto O
p:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cr = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn6879(m, cr)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cu = Fn6218(m, J)
	a = m.M
	b = m.StepsLeft
	aS = cu
ap:
	ad = aS
	goto q
am:
	cs = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	J = ct
	goto an
ao:
	aS = J<<8 | 14
	goto ap
r:
	t = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	K = c
	ae = ad
	af = t
	ag = t
	ah = t
	aT = t
ar:
	cH = m.G1
	if cH == 2 {
		goto as
	}
	aU = t
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	ai = aT
av:
	cQ = m.G1
	aV = 0
	if base.B2i32(cQ == aV)|base.B2i32(aU == aV) != 0 {
		goto aw
	}
	aW = K
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		u = ad
		v = aN
		w = aO
		x = aP
		y = 4
		goto a
	}
	aY = aX
	goto s
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = cB
	ae = cC
	af = cD
	ag = cE
	ah = cF
	aT = cG
	goto ar
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	aX = 0
	goto e
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aU = cN
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	ai = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn2118(m, K, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aW = cR
	goto ax
ay:
	aX = aW
	goto e
t:
	m.StepsLeft = b
	return aj
}
func Fn3537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, aS, aT, aU, aV, d, aW, aX, aY, aZ, a0, a1, a2, a3, c int32
	var E, ai, F, aj, G, H, I, a4, a5, a6, a7, a8, a9, ba, h, bb int32
	var ak, bc, l, n, bd, al, be, am, i, bf, bg, bh, bi, bj, o, bk int32
	var bl, bm, bn, bo, an, ao, ap, X, J, bp, bq, br, bs, bt, bu, bv int32
	var K, bw, bx, aq, by, bz, p, L, N, bA, ar, bB, as, bC, bD, Y int32
	var bE, O, bF, at, P, bG, bH, au, bI, q, bJ, av, aw, Z, aa, bK int32
	var bL, bM, ax, bN, ay, bO, ab, ac, ad, ae, bP, bQ, bR, bS, bT, bU int32
	var r, bV, bW, bX, az, bY, g, bZ, aA, b0, aB, b1, b2, Q, R, s int32
	var j, k, b3, b4, aC, b5, S, b6, T, b7, t, U, af, ag, b8, b9 int32
	var ca, aD, cb, cc, cd, ce, V, W, u, cf, cg, ch, v, ci, aE, aF int32
	var aG, aH, aI, aJ, cj, aK, aL, aM, aN, aO, aP, aQ, ck, cl, ah, cm int32
	var cn, co, w, x, y, z, A, B, C, D, cp, cq, cr, cs, ct, cu int32
	var e, cv, cw, cx int32
	f = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	c = l0
	E = l1
	ai = f
	F = f
	aj = f
	G = f
	H = f
	I = f
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	h = f
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	l = ai
	n = aj
i:
	bd = m.G1
	if n != 0 {
		goto j
	}
	al = 1
k:
	if al != 0 {
		goto l
	}
	aK = c
	aL = l
	aM = F
	aN = n
	aO = G
	aP = H
	aQ = I
m:
	ck = m.G1
	if ck == 0 {
		goto n
	}
	ah = aK
o:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto p
	}
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aW
	E = a3
	ai = aX
	F = aY
	aj = aZ
	G = a0
	H = a1
	I = a2
	goto e
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 32
	m.StepsLeft = b
	return 0
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto g
h:
	ak = c + 8
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	l = ak
	n = base.B2i32(bc == 0)
	goto i
j:
	al = bd
	goto k
l:
	be = m.G1
	am = 0
	if base.B2i32(be == am)|base.B2i32(h == am) != 0 {
		goto s
	}
	g = n
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Q = l
	R = F
	s = G
	j = H
	k = I
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	S = Q
x:
	b6 = m.G1
	if b6 != 0 {
		goto y
	}
	T = base.B2i32(S == 2)
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	t = c
B:
	U = S
	af = T
	ag = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	aD = U
E:
	cb = m.G1
	if cb == 0 {
		goto F
	}
	V = aD
	W = af
	u = ag
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	v = V
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aF = W
K:
	aG = t
	aH = v
	aI = aF
	aJ = u
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	aK = aG
	aL = aH
	aM = aI
	aN = g
	aO = aJ
	aP = j
	aQ = k
	goto m
s:
	i = 0
	bf = m.G1
	if bf == 2 {
		goto N
	}
	an = i
	ao = i
	ap = i
	X = i
	J = i
O:
	bp = m.G1
	if bp == 2 {
		goto P
	}
	K = i
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	p = an
	L = ao
	N = ap
S:
	bA = m.G1
	if L != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
	O = p
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	P = L
Y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(K == 1) != 0 {
		goto Z
	}
	q = O
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	Z = P
	aa = J
ac:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(K == 2) != 0 {
		goto ad
	}
	ax = X
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
ag:
	ay = q
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bY = m.G1
	if bY == 1 {
		w = c
		x = l
		y = F
		z = n
		A = G
		B = H
		C = I
		D = 0
		goto a
	}
	g = az
	goto t
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = bk
	ao = bl
	ap = bm
	X = bo
	J = bn
	goto O
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ae
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	az = 0
	goto c
P:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	K = bv
	goto Q
R:
	bx = m.G0
	aq = bx - 16
	m.G0 = aq
	by = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bz = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	p = by
	L = base.B2i32(bz == 0)
	N = aq
	goto S
T:
	ar = bA
	goto U
V:
	bB = m.G1
	as = 0
	if base.B2i32(bB == as)|base.B2i32(K == as) != 0 {
		goto aj
	}
	Y = p
ak:
	bE = m.G1
	if bE == 0 {
		ay = Y
		goto ah
	}
	O = Y
	goto W
aj:
	m.StepsLeft = b - 1
	bC = Fn2739(m, p, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ab = p
		ac = L
		ad = J
		ae = 0
		goto b
	}
	Y = bC
	goto ak
X:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	P = at
	goto Y
Z:
	m.StepsLeft = b - 1
	bH = Fn2738(m, P, O, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bI = m.G1
	if bI == au {
		ab = O
		ac = P
		ad = J
		ae = au
		goto b
	}
	q = bH
	goto aa
ab:
	av = q + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = q + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	Z = av
	aa = aw
	goto ac
ad:
	m.StepsLeft = b - 1
	bL = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ab = q
		ac = Z
		ad = aa
		ae = 2
		goto b
	}
	ax = bL
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	goto ag
ai:
	m.G0 = N + 16
	az = ay
	goto c
u:
	aA = c + 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = b2
	R = b0
	s = b1 & 1
	j = aA
	k = aB
	goto v
w:
	m.StepsLeft = b - 1
	b4 = Fn3315(m, R, Q, s, E)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b5 = m.G1
	if b5 == aC {
		w = c
		x = Q
		y = R
		z = g
		A = s
		B = j
		C = k
		D = aC
		goto a
	}
	S = b4
	goto x
y:
	T = R
	goto z
A:
	if T != 0 {
		aG = c
		aH = S
		aI = T
		aJ = s
		goto L
	}
	t = c + 8
	goto B
D:
	m.StepsLeft = b - 1
	b9 = Fn1353(m, g, U)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		w = t
		x = U
		y = af
		z = g
		A = ag
		B = j
		C = k
		D = 2
		goto a
	}
	aD = b9
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	V = ce
	W = cc
	u = cd & 1
	goto G
H:
	m.StepsLeft = b - 1
	cg = Fn3315(m, V, W, u, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = t
		x = V
		y = W
		z = g
		A = u
		B = j
		C = k
		D = 3
		goto a
	}
	v = cg
	goto I
J:
	aE = base.B2i32(v != 2)
	if v != 2 {
		U = v
		af = aE
		ag = u
		goto C
	}
	aF = aE
	goto K
M:
	m.StepsLeft = b
	return g
n:
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = cl
	goto o
p:
	m.StepsLeft = b - 1
	Fn2269(m, ah, 16803137, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		w = ah
		x = aL
		y = aM
		z = aN
		A = aO
		B = aP
		C = aQ
		D = 4
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3671(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, A, B, C, D, E, n, F, G, b, o, H, I, J, K, L int32
	var N, O, p, P, Q, f, q, R, S, g, T, U, V, W, X, h int32
	var Y, r, Z, s, aa, t, ab, ac, ad, ae, af, i, ag, ah, ai, aj int32
	var u, ak, al, am, v, an, ao, k, l, ap, w, x, aq, ar, e, as int32
	var y, c, at, au, av, aw, ax, ay, az, z, aA, aB, aC int32
	j = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	b = l0
	o = j
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	p = j
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	f = o
	q = j
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	h = f
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	k = b
	l = h
l:
	ap = m.G1
	w = 0
	if base.B2i32(ap == w)|base.B2i32(p == w) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	e = l
b:
	as = m.G1
	if as != 0 {
		goto p
	}
	y = 4
q:
	c = y
a:
	at = m.G1
	if at == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = F
	o = G
	goto d
s:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	m.StepsLeft = d
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = O
	goto f
g:
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	f = 1
	q = base.B2i32(Q == b)
	goto h
i:
	if q != 0 {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	if S == b {
		c = f
		goto a
	}
	g = 2
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	if T == b {
		c = g
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[63]))
	if U == b {
		c = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	if V == b {
		c = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	if W == b {
		c = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	h = base.B2i32(X == b)
	goto j
k:
	if h != 0 {
		e = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	Z = base.B2i32(r == b)
	if r == b {
		e = Z
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	aa = base.B2i32(s == b)
	if s == b {
		e = aa
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[69]))
	ab = base.B2i32(t == b)
	if t == b {
		e = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[70]))
	if b == ac {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, _consts[71]))
	if b == ad {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	if b == ae {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	if b == af {
		goto w
	}
	i = 16
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	if ag == b {
		c = i
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	if ah == b {
		c = i
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[76]))
	if ai == b {
		c = i
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	if aj == b {
		c = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[78]))
	ak = base.B2i32(u == b)
	if u == b {
		e = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	if al == b {
		c = 4
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[80]))
	if b == am {
		goto x
	}
	v = 8
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	if an == b {
		c = v
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	k = ao
	l = v
	goto l
t:
	m.StepsLeft = d
	return 8
u:
	m.StepsLeft = d
	return 8
v:
	m.StepsLeft = d
	return 8
w:
	m.StepsLeft = d
	return 8
x:
	m.StepsLeft = d
	return 8
m:
	x = 0
	m.StepsLeft = d - 1
	Fn2269(m, k, 16947960, x)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = e
	goto q
r:
	m.StepsLeft = d
	return c
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ai, aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, au, av int32
	var h, o, p, i, A, q, G, H, I, aw, ax, ay, az, aA, aB, aC int32
	var B, aD, r, J, aE, aF, K, C, s, D, aG, L, aH, aI, c, aJ int32
	var N, O, P, Q, R, E, S, T, U, t, V, W, u, aK, X, Y int32
	var v, w, f, aL, aM, aN, g, aO, F, x, j, aP, Z, aQ, aR, y int32
	var z, aS, k, l, aT, aa, ab, ac, ad, ae, af, ag, ah, aU, aV, aW int32
	var aX, aY, aZ, e, a0, a1, a2 int32
	n = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	i = l3
	A = l4
	q = l5
	G = n
	H = n
	I = n
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	B = n
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	C = G
	s = H
	D = I
i:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(B == L) != 0 {
		goto j
	}
	c = C
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	R = o
	E = p
	S = i
	T = s
m:
	U = R
	t = S
	V = q
	W = T
	u = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto o
	}
	v = U
	w = V
	f = W
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	x = v
	j = f
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(B == 1) != 0 {
		goto s
	}
t:
	aR = m.G1
	if aR == 0 {
		k = x
		l = j
		goto a
	}
	y = x
	z = j
b:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	k = y
	l = z
a:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 36
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(d)+28))
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = an
	o = av
	p = ao
	i = ap
	A = aq
	q = ar
	G = at
	H = as
	I = au
	goto e
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 36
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
	B = aC
	goto g
h:
	r = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	aE = base.B2i32(J&16 == r)
	if J&16 == r {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	K = aF
x:
	C = aE
	s = K + 52
	D = r
	goto i
w:
	K = r
	goto x
j:
	m.StepsLeft = b - 1
	aH = Fn3692(m, s, 40)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		aa = o
		ab = p
		ac = i
		ad = q
		ae = C
		af = s
		ag = D
		ah = 0
		goto c
	}
	c = aH
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c+36))) = uint16(N)
	O = c + 32
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	*(*int32)(unsafe.Add(a, uint32(c+28))) = o
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	P = c + 24
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+16))) = A
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[82]))))
	R = Q
	E = P
	S = Q + 17895264
	T = O
	goto m
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = X - 67
	v = base.B2i32(19 < uint32(Y))
	w = X
	f = Y
	goto p
q:
	if v != 0 {
		y = v
		z = f
		goto b
	}
	aM = base.B2i32(int32(1)<<(uint(f)%32)&589857 == 0)
	if int32(1)<<(uint(f)%32)&589857 == 0 {
		y = aM
		z = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	g = *(*int32)(unsafe.Add(a, uint32(u+aN)))
	aO = base.B2i32(g == 0)
	if g == 0 {
		k = aO
		l = g
		goto a
	}
	F = g & 3
	if F != 0 {
		k = F
		l = g
		goto a
	}
	x = F
	j = g
	goto r
s:
	m.StepsLeft = b - 1
	Fn2743(m, h, j)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aQ = m.G1
	if aQ == Z {
		aa = x
		ab = E
		ac = t
		ad = w
		ae = c
		af = j
		ag = u
		ah = Z
		goto c
	}
	goto t
u:
	if w != 0 {
		k = y
		l = z
		goto a
	}
	m.StepsLeft = b
	return c
v:
	U = k
	t = t + 1
	V = w
	W = l
	u = u + 4
	goto n
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ba, bb, bc, bd, be, k, bf, bg, bh, bi, bj, bk, i, A, l int32
	var au, av, aw, bl, bm, bn, bo, bp, bq, br, B, bs, bt, ax, bu, ay int32
	var P, C, q, bv, bw, r, bx, az, by, aA, bz, bA, Q, bB, s, bC int32
	var bD, bE, bF, t, aB, aC, bG, j, bH, bI, bJ, bK, bL, c, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, u, D, R, v, aD, aE, aF, aG, aH int32
	var bV, bW, bX, bY, bZ, b0, b1, E, b2, b3, S, aI, b4, T, b5, aJ int32
	var U, V, F, W, X, b6, aK, aL, b7, b8, g, b9, ca, G, cb, cc int32
	var aM, cd, ce, cf, cg, ch, ci, cj, Y, Z, aa, ck, cl, cm, cn, co int32
	var cp, d, cq, cr, cs, aN, ct, cu, cv, H, cw, ab, w, cx, ac, aO int32
	var cy, cz, ad, aP, cA, cB, ae, aQ, cC, cD, aR, I, af, ag, aS, cE int32
	var cF, n, cG, o, cH, cI, cJ, cK, cL, e, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, x, J, ah, y, aT, aU, aV, aW, aX, cV, cW, cX, cY int32
	var cZ, c0, c1, K, c2, c3, ai, aY, c4, aj, c5, aZ, ak, al, L, am int32
	var an, c6, a0, a1, c7, c8, h, c9, da, N, db, dc, a2, dd, de, df int32
	var dg, dh, di, dj, ao, ap, aq, dk, dl, dm, dn, do, dp, f, dq, dr int32
	var ds, dt, du, O, a3, dv, dw, a4, dx, a5, a6, dy, dz, a7, dA, dB int32
	var a8, a9, ar, as, at, dC, dD, dE, dF, dG, dH, p, dI, dJ, dK int32
	z = 0
	ba = m.G1
	if ba == 2 {
		goto n
	}
	i = l0
	A = l1
	l = l2
	au = z
	av = z
	aw = z
o:
	bl = m.G1
	if bl == 2 {
		goto p
	}
	B = z
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	P = au
	C = av
	q = aw
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	r = P
u:
	bx = m.G1
	if r != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
	s = r
y:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE - -64)))
	t = bF
	aB = base.B2i32(l != s)
A:
	if aB != 0 {
		goto B
	}
	aC = 1
C:
	if aC != 0 {
		goto D
	}
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(B == 2) != 0 {
		goto H
	}
b:
	du = m.G1
	if du == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
n:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = bf
	A = bk
	l = bg
	au = bh
	av = bi
	aw = bj
	goto o
c:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = at
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return
p:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	B = br
	goto q
r:
	bt = m.G0
	ax = bt - 16
	m.G0 = ax
	bu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(bu+76)))
	P = ay
	C = base.B2i32(ay == 0)
	q = ax
	goto s
t:
	if C != 0 {
		goto b
	}
	if A < P {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, _consts[83]))
	r = bw
	goto u
v:
	az = bx
	goto w
x:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(B == aA) != 0 {
		goto K
	}
	Q = r
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
N:
	s = Q
	goto y
K:
	m.StepsLeft = b - 1
	bz = Fn6212(m, 16873155, 5)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ar = r
		as = C
		at = 0
		goto c
	}
	Q = bz
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[83])) = Q
	goto N
z:
	t = C
	aB = s
	goto A
B:
	aC = bC
	goto C
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
P:
	cu = m.G1
	if cu == 0 {
		goto b
	}
	goto E
O:
	j = 0
	bH = m.G1
	if bH == 2 {
		goto Q
	}
	u = i
	D = t
	R = 16884032
	v = j
	aD = j
	aE = j
	aF = j
	aG = j
	aH = j
R:
	bV = m.G1
	if bV == 2 {
		goto S
	}
	E = j
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	U = aD
	V = aE
	F = aF
	W = aG
	X = aH
V:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(E == aK) != 0 {
		goto W
	}
	g = v
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	G = D
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(E == 1) != 0 {
		goto ac
	}
d:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(E == 2) != 0 {
		goto ad
	}
ae:
	cg = m.G1
	if cg == 0 {
		goto e
	}
af:
	ch = m.G1
	if ch == 0 {
		goto ag
	}
e:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
j:
	aN = 1
	ct = m.G1
	if ct == aN {
		ar = s
		as = t
		at = aN
		goto c
	}
	goto P
Q:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 36
	bL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = bM
	D = bU
	R = bN
	v = bO
	aD = bP
	aE = bQ
	aF = bR
	aG = bS
	aH = bT
	goto R
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 36
	goto j
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	E = b1
	goto T
U:
	b3 = m.G0
	S = b3 - 16
	m.G0 = S
	aI = u + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	T = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.StepsLeft = b - 1
	b5 = Fn3941(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	if T != 6 {
		goto ai
	}
	aJ = 0
aj:
	U = T
	V = S
	F = aI
	W = aJ
	X = b5
	goto V
ai:
	aJ = T
	goto aj
W:
	aL = 0
	m.StepsLeft = b - 1
	b7 = Fn2268(m, W, X, D, -1, aL, R, v)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Y = D
		Z = v
		aa = aL
		goto f
	}
	g = b7
	goto X
Y:
	switch U {
	case 0:
		goto af
	default:
		goto e
	case 2:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = g
	G = base.B2i32(g == 0)
	goto Z
aa:
	if G != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2743(m, u, g)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cd = m.G1
	if cd == aM {
		Y = G
		Z = g
		aa = aM
		goto f
	}
	goto d
ad:
	m.StepsLeft = b - 1
	Fn2437(m, g)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		Y = G
		Z = g
		aa = 2
		goto f
	}
	goto ae
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 6
	goto e
ah:
	m.G0 = V + 16
	goto j
F:
	H = 0
	cw = m.G0
	ab = cw - 16
	if 174 < uint32(l) {
		goto ak
	}
	w = l
al:
	if w == 0 {
		n = H
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(cx) <= uint32(w) {
		n = H
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	aO = ac + 20
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if cy&1 == 0 {
		goto am
	}
	ad = aO
an:
	aP = int32(uint32(w) >> 9)
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(cA) <= uint32(aP) {
		I = H
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(cB+aP<<2)))
	if ae == 0 {
		I = H
		goto k
	}
	aQ = ae + 20
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if cC&1 != 0 {
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cD
ap:
	I = aR + w&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	af = 0
	if I == af {
		n = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ag == 0 {
		n = af
		goto a
	}
	aS = ag + 16
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if cE&32 == 0 {
		n = aS
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	n = cF
a:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	goto G
ak:
	w = int32(uint32(l) >> 4)
	goto al
am:
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	ad = cz
	goto an
ao:
	aR = aQ
	goto ap
H:
	o = 0
	cH = m.G1
	if cH == 2 {
		goto aq
	}
	x = i
	J = t
	ah = 16884065
	y = q
	aT = o
	aU = o
	aV = o
	aW = o
	aX = o
ar:
	cV = m.G1
	if cV == 2 {
		goto as
	}
	K = o
at:
	c2 = m.G1
	if c2 == 0 {
		goto au
	}
	ak = aT
	al = aU
	L = aV
	am = aW
	an = aX
av:
	c6 = m.G1
	a0 = 0
	if base.B2i32(c6 == a0)|base.B2i32(K == a0) != 0 {
		goto aw
	}
	h = y
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	N = J
az:
	db = m.G1
	if db == 0 {
		goto aA
	}
aB:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(K == 1) != 0 {
		goto aC
	}
g:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(K == 2) != 0 {
		goto aD
	}
aE:
	dg = m.G1
	if dg == 0 {
		goto h
	}
aF:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
h:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
l:
	dt = m.G1
	if dt == 1 {
		ar = s
		as = t
		at = 2
		goto c
	}
	goto b
aq:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 36
	cL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = cM
	J = cU
	ah = cN
	y = cO
	aT = cP
	aU = cQ
	aV = cR
	aW = cS
	aX = cT
	goto ar
i:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 36
	goto l
as:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	K = c1
	goto at
au:
	c3 = m.G0
	ai = c3 - 16
	m.G0 = ai
	aY = x + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aj = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.StepsLeft = b - 1
	c5 = Fn3941(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = y
	if aj != 6 {
		goto aI
	}
	aZ = 0
aJ:
	ak = aj
	al = ai
	L = aY
	am = aZ
	an = c5
	goto av
aI:
	aZ = aj
	goto aJ
aw:
	a1 = 0
	m.StepsLeft = b - 1
	c7 = Fn2268(m, am, an, J, -1, a1, ah, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		ao = J
		ap = y
		aq = a1
		goto i
	}
	h = c7
	goto ax
ay:
	switch ak {
	case 0:
		goto aF
	default:
		goto h
	case 2:
	}
	da = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(da))) = h
	N = base.B2i32(h == 0)
	goto az
aA:
	if N != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2743(m, x, h)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dd = m.G1
	if dd == a2 {
		ao = N
		ap = h
		aq = a2
		goto i
	}
	goto g
aD:
	m.StepsLeft = b - 1
	Fn2437(m, h)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		ao = N
		ap = h
		aq = 2
		goto i
	}
	goto aE
aG:
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 6
	goto h
aH:
	m.G0 = al + 16
	goto l
I:
	O = i
	a3 = A
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if dv&16 == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if dw == 0 {
		goto m
	}
	a4 = O + 4
	dx = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 86
	a6 = dx + a5
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	dz = dy | 1
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(dz)
	a7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a5))))
	if dA&32 != 0 {
		goto aL
	}
	a8 = 0
aM:
	a9 = a3 - 1
	if a9 != 0 {
		O = a8
		a3 = a9
		goto aK
	}
m:
	m.G0 = q + 16
	goto J
aL:
	dB = *(*int32)(unsafe.Add(a, uint32(a7+104)))
	a8 = dB
	goto aM
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, g, X, Y, Z, aa, ab, ac, c, d, h int32
	var l, H, I, ad, ae, af, ag, ah, ai, aj, n, ak, al, J, i, o int32
	var am, an, K, L, N, e, f, ao, z, O, ap, P, aq, ar, as, Q int32
	var at, A, au, s, av, B, C, aw, R, ax, D, ay, p, q, r, az int32
	var aA, aB, t, E, F, aC, aD, G, aE, aF, aG, u, v, w, x, y int32
	var aH, aI, aJ, aK, aL, aM, j, aN, aO, aP int32
	k = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	c = l0
	d = l1
	h = l2
	l = k
	H = k
	I = k
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	n = k
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	i = H
	o = I
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	N = k
	e = l
	f = i
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ap = m.G1
	P = 0
	if base.B2i32(ap == P)|base.B2i32(n == P) != 0 {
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
	s = d
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	C = s
v:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	D = C
c:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	p = D
	q = e
	r = f
b:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	t = p
	E = q
	F = r
d:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	G = c
D:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	m.StepsLeft = b
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = X
	d = Y
	h = Z
	l = ac
	H = aa
	I = ab
	goto f
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = y
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 24
	m.StepsLeft = b
	return
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = aj
	goto h
i:
	al = m.G0
	J = al - 16
	m.G0 = J
	i = base.B2i32(c == 0)
	o = J
	goto j
k:
	if i != 0 {
		p = d
		q = l
		r = i
		goto b
	}
	if c&3 != 0 {
		p = d
		q = l
		r = i
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		p = d
		q = l
		r = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	N = L
	e = K
	f = L
	goto l
m:
	z = N
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17891008 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if O != 0 {
		z = O
		goto H
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, f, 17891008)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		u = c
		v = d
		w = e
		x = f
		y = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = c + 20
	if e&1 == 0 {
		goto I
	}
	A = Q
J:
	if d < 0 {
		t = d
		E = e
		F = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au <= d {
		t = d
		E = e
		F = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A+d<<2+4))) = h
	s = base.B2i32(h == 0)
	goto t
I:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	A = at
	goto J
u:
	if s != 0 {
		D = s
		goto c
	}
	B = h & 3
	if B != 0 {
		D = B
		goto c
	}
	C = B
	goto v
w:
	m.StepsLeft = b - 1
	Fn2743(m, c, h)
	a = m.M
	b = m.StepsLeft
	R = 1
	ax = m.G1
	if ax == R {
		u = c
		v = C
		w = e
		x = f
		y = R
		goto a
	}
	goto x
y:
	m.G0 = o + 16
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16785230)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		u = c
		v = p
		w = q
		x = r
		y = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	aD = *(*int32)(unsafe.Add(a, _consts[86]))
	G = aD
	goto D
E:
	m.StepsLeft = b - 1
	Fn2269(m, G, 16874064, o)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		u = G
		v = t
		w = E
		x = F
		y = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aP, aQ, aR, aS, aT, o, aU, aV, aW, aX, c, aa, ab, ac, aY int32
	var aZ, a0, a1, a2, a3, a4, p, a5, a6, a7, ad, ae, q, C, a8, a9 int32
	var af, ag, ah, D, ba, ai, bb, bc, r, h, s, bd, t, u, d, aj int32
	var ak, be, al, bf, bg, E, bh, F, bi, bj, am, bk, an, ao, ap, i int32
	var bl, v, bm, bn, w, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx int32
	var G, x, aq, H, ar, by, bz, bA, bB, bC, bD, bE, I, bF, as, J int32
	var K, L, bG, at, bH, bI, e, bJ, au, bK, bL, av, N, bM, aw, bN int32
	var bO, ax, ay, az, bP, bQ, bR, bS, bT, bU, k, bV, bW, bX, aA, aB int32
	var bY, O, bZ, y, b0, P, b1, z, b2, b3, b4, b5, b6, l, b7, b8 int32
	var b9, ca, cb, Q, A, aC, R, aD, cc, cd, ce, cf, cg, ch, ci, S int32
	var cj, aE, T, U, V, ck, aF, cl, cm, f, cn, aG, co, cp, aH, W int32
	var cq, aI, cr, cs, aJ, aK, aL, ct, cu, cv, cw, cx, cy, n, cz, cA int32
	var cB, aM, cC, aN, aO, cD, X, Y, Z, cE, cF, cG, cH, cI, cJ, B int32
	var cK, cL, cM int32
	g = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	c = l0
	aa = g
	ab = g
	ac = g
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	p = g
j:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto k
	}
	a7 = m.G0
	ad = 32
	ae = a7 - ad
	m.G0 = ae
	q = 1
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C+86))))
	if a8&ad == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C+104)))
	if a9 == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(C+108)))
	if c == af {
		h = c
		s = q
		goto a
	}
	ag = c
	ah = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D+84))))
	ai = ah + base.B2i32(ba&31 == 2)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D+86))))
	if bb&32 != 0 {
		goto o
	}
	r = 0
p:
	if r != af {
		ag = r
		ah = ai
		goto n
	}
	h = r
	s = ai
a:
	bd = *(*int32)(unsafe.Add(a, _consts[87]))
	t = h
	u = s
	d = ae
	aj = base.B2i32(bd != h)
q:
	if aj != 0 {
		goto r
	}
	ak = 1
s:
	if ak != 0 {
		goto t
	}
	F = t
u:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	an = c
	ao = F
w:
	ap = an
	i = ao
x:
	bl = m.G1
	if bl != 0 {
		goto y
	}
	v = base.B2i32(u != 1)
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	O = i
D:
	bZ = m.G1
	if bZ == 0 {
		aO = O
		goto E
	}
	y = O
F:
	b0 = m.G1
	if b0 == 0 {
		goto G
	}
	P = v
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(p == 2) != 0 {
		goto I
	}
	aN = y
J:
	aO = aN
E:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aU
	aa = aV
	ab = aX
	ac = aW
	goto h
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = Z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = u
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	p = a4
	goto j
k:
	t = aa
	u = ab
	d = ac
	aj = g
	goto q
l:
	h = c
	s = q
	goto a
m:
	h = c
	s = q
	goto a
o:
	bc = *(*int32)(unsafe.Add(a, uint32(D+104)))
	r = bc
	goto p
r:
	ak = a5
	goto s
t:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(p == al) != 0 {
		goto L
	}
	E = t
M:
	bh = m.G1
	if bh == 0 {
		ap = c
		i = E
		goto x
	}
	F = E
	goto u
L:
	m.StepsLeft = b - 1
	bf = Fn3943(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		X = c
		Y = t
		Z = 0
		goto b
	}
	E = bf
	goto M
v:
	bj = *(*int32)(unsafe.Add(a, uint32(F+4)))
	am = bj + 32
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bk
	goto w
y:
	v = ap
	goto z
A:
	if v != 0 {
		y = i
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto B
C:
	w = 0
	bo = m.G1
	if bo == 2 {
		goto N
	}
	G = 16956767
	x = d
	aq = w
	H = w
	ar = w
O:
	by = m.G1
	if by == 2 {
		goto P
	}
	I = w
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	K = aq
	L = ar
S:
	bG = m.G1
	at = 0
	if base.B2i32(bG == at)|base.B2i32(I == at) != 0 {
		goto T
	}
	e = K
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	N = H
W:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(I == 1) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 1
	bY = m.G1
	if bY == aB {
		X = v
		Y = i
		Z = aB
		goto b
	}
	O = aA
	goto D
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = bt
	x = bx
	aq = bu
	H = bv
	ar = bw
	goto O
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = az
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	aA = 0
	goto c
P:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	I = bE
	goto Q
R:
	as = m.G0
	J = as - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = x
	K = as
	L = J
	goto S
T:
	m.StepsLeft = b - 1
	bH = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ax = K
		ay = H
		az = 0
		goto d
	}
	e = bH
	goto U
V:
	au = e + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bK&32 != 0 {
		goto aa
	}
	av = au
ab:
	N = av
	goto W
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bL
	goto ab
X:
	m.StepsLeft = b - 1
	Fn5719(m, e, N, G, x)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bN = m.G1
	if bN == aw {
		ax = e
		ay = N
		az = aw
		goto d
	}
	goto Y
Z:
	m.G0 = L + 16
	aA = e
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	P = d + 16
	goto H
I:
	z = 0
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	Q = 16956781
	A = P
	aC = z
	R = z
	aD = z
ad:
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	S = z
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	U = aC
	V = aD
ah:
	ck = m.G1
	aF = 0
	if base.B2i32(ck == aF)|base.B2i32(S == aF) != 0 {
		goto ai
	}
	f = U
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
	W = R
al:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		X = P
		Y = y
		Z = 2
		goto b
	}
	aN = aM
	goto J
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = b7
	A = cb
	aC = b8
	R = b9
	aD = ca
	goto ad
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aL
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	aM = 0
	goto e
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	S = ci
	goto af
ag:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	U = aE
	V = T
	goto ah
ai:
	m.StepsLeft = b - 1
	cl = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aJ = U
		aK = R
		aL = 0
		goto f
	}
	f = cl
	goto aj
ak:
	aG = f + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if co&32 != 0 {
		goto ap
	}
	aH = aG
aq:
	W = aH
	goto al
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cp
	goto aq
am:
	m.StepsLeft = b - 1
	Fn5719(m, f, W, Q, A)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cr = m.G1
	if cr == aI {
		aJ = f
		aK = W
		aL = aI
		goto f
	}
	goto an
ao:
	m.G0 = V + 16
	aM = f
	goto e
K:
	m.G0 = d + 32
	m.StepsLeft = b
	return aO
}
func Fn3791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a6, a7, a8, a9, ba, d, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, f, u, I, J, K, L, N, O, o, P, bl, bm, bn, bo, bp int32
	var bq, br, v, bs, ao, ap, bt, bu, bv, bw, bx, aq, by, bz, Q, R int32
	var bA, bB, bC, bD, bE, bF, bG, bH, ar, as, bI, bJ, w, bK, at, bL int32
	var bM, h, bN, bO, bP, bQ, bR, bS, bT, au, bU, bV, bW, av, bX, p int32
	var bY, aw, ax, i, x, q, bZ, ay, b0, y, b1, b2, b3, b4, b5, z int32
	var b6, b7, b8, b9, c, az, j, aA, ca, cb, cc, cd, ce, cf, cg, S int32
	var ch, k, g, ci, cj, aB, aC, T, r, s, ck, A, U, V, cl, aD int32
	var cm, cn, aE, co, aF, W, cp, aG, aH, X, B, Y, Z, cq, t, C int32
	var D, E, cr, aI, cs, ct, aJ, aK, aL, aM, aN, cu, cv, cw, cx, cy int32
	var cz, F, cA, cB, cC, aO, aP, cD, G, cE, cF, aa, cG, aQ, cH, aR int32
	var aS, aT, ab, aU, aV, cI, cJ, aW, cK, aX, aY, cL, l, aZ, cM, a0 int32
	var cN, ac, cO, cP, a1, cQ, a2, cR, a3, H, ad, ae, af, ag, cS, cT int32
	var cU, a4, cV, ah, ai, aj, ak, al, am, an, cW, cX, cY, cZ, c0, c1 int32
	var e, c2, c3, c4 int32
	var a5, c5, c6 int64
	n = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	f = l0
	u = l1
	I = l2
	J = l3
	K = l4
	L = l5
	N = n
	O = n
	o = n
	P = n
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	v = n
l:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(v == ao) != 0 {
		goto m
	}
	p = P
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	i = u
	x = N
	q = O
p:
	bZ = m.G1
	if q != 0 {
		goto q
	}
	ay = 1
r:
	if ay != 0 {
		goto s
	}
	ab = x
	aU = q
	aV = o
t:
	cI = m.G1
	if cI == 0 {
		goto u
	}
	H = f
	ad = i
	ae = ab
	af = aU
	ag = aV
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
	a4 = H
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 40
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bb
	u = bk
	I = bc
	J = bd
	K = be
	L = bf
	N = bg
	O = bh
	o = bi
	P = bj
	goto j
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = an
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = am
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 40
	m.StepsLeft = b
	return 0
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto l
m:
	ap = 0
	bt = m.G1
	if bt == 2 {
		goto z
	}
	Q = u
	R = ap
A:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto B
	}
	ar = ap
C:
	if base.B2i32(bA == 0)|base.B2i32(ar == 0) != 0 {
		goto D
	}
	w = R
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		ah = f
		ai = u
		aj = N
		ak = O
		al = o
		am = P
		an = 0
		goto a
	}
	p = av
	goto n
z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = by
	R = bz
	goto A
G:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = as
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(au))) = Q
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = R
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	av = 0
	goto c
B:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = bH
	goto C
D:
	as = 0
	m.StepsLeft = b - 1
	bI = Fn2749(m, as, 32, 18001724)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto G
	}
	w = bI
	goto E
F:
	at = w + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if bL&1 == 0 {
		goto H
	}
	h = at
I:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(h+21))) = a5
	bN = 15
	*(*uint8)(unsafe.Add(a, uint32(h+20))) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(h+12))) = a5
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 0
	av = w
	goto c
H:
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	h = bM
	goto I
o:
	aw = f + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	c5 = *(*int64)(unsafe.Add(a, uint32(ax+96)))
	i = aw
	x = ax
	q = base.B2i32(c5 == 0)
	goto p
q:
	ay = bZ
	goto r
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(v == 1) != 0 {
		goto J
	}
	G = x
K:
	cE = m.G1
	if cE != 0 {
		goto L
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	c6 = *(*int64)(unsafe.Add(a, uint32(cF+96)))
	aa = G + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aQ = cG | 16
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(G+24))) = c6
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = aa
	aS = aQ
	aT = cH
M:
	ab = aT
	aU = aR
	aV = aS
	goto t
J:
	y = 0
	b1 = m.G1
	if b1 == 2 {
		goto N
	}
	c = p
	az = y
	j = y
	aA = y
O:
	ca = m.G1
	if ca == 2 {
		goto P
	}
	S = y
Q:
	ch = m.G1
	if ch == 0 {
		goto R
	}
	k = az
	g = aA
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	T = k
	r = j
	s = g
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	V = T
W:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(S == aD) != 0 {
		goto X
	}
Y:
	cn = m.G1
	if cn == 0 {
		goto Z
	}
	aE = V
aa:
	co = m.G1
	if co == 0 {
		goto ab
	}
	aG = c
	aH = aE
ac:
	X = aG
	B = aH
	Y = r
	Z = s
d:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	t = X
	C = B
	D = Y
	E = Z
b:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(S == 1) != 0 {
		goto ae
	}
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = 1
	cD = m.G1
	if cD == aP {
		ah = f
		ai = i
		aj = x
		ak = q
		al = o
		am = p
		an = aP
		goto a
	}
	G = aO
	goto K
N:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c = b6
	az = b7
	j = b9
	aA = b8
	goto O
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aN
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aL
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aO = 0
	goto e
P:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	S = cg
	goto Q
R:
	k = 0
	g = base.B2i32(c == 2)
	goto S
T:
	if g != 0 {
		X = c
		B = k
		Y = j
		Z = g
		goto d
	}
	if c == 0 {
		t = c
		C = k
		D = j
		E = g
		goto b
	}
	if c&3 != 0 {
		t = c
		C = k
		D = j
		E = g
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&31 != 12 {
		t = c
		C = k
		D = j
		E = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	T = aC
	r = aB
	s = aC
	goto U
V:
	A = T
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18001724 {
		aE = A
		goto aa
	}
	U = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if U != 0 {
		A = U
		goto ah
	}
	V = U
	goto W
X:
	m.StepsLeft = b - 1
	Fn2295(m, s, 18001724)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aJ = c
		aK = V
		aL = r
		aM = s
		aN = 0
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aF = c + 20
	W = r & 1
	if W != 0 {
		X = W
		B = aF
		Y = r
		Z = s
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = W
	aH = cp
	goto ac
ad:
	aO = B
	goto e
ae:
	m.StepsLeft = b - 1
	Fn2296(m, t, 16891472)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cs = m.G1
	if cs == aI {
		aJ = t
		aK = C
		aL = D
		aM = E
		aN = aI
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aR = q
	aS = o
	aT = G
	goto M
u:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aW = f + 8
	cK = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(cK+76)))
	aY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aY+84))))
	if cL&64 != 0 {
		ac = 2
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if l == 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	if aZ&31 == 5 {
		ac = l
		goto g
	}
h:
	if aZ&8192 != 0 {
		goto ai
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l+20)))
	a0 = cM
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	ac = cN
g:
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+100)))
	if aX != 0 {
		goto ak
	}
	a1 = 0
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ+80)))
	if a2 != 0 {
		goto am
	}
	a3 = 2
an:
	H = ac
	ad = a3
	ae = a1
	af = cJ
	ag = cP
	goto v
ai:
	a0 = l + 12
	goto aj
ak:
	a1 = aX + 1
	goto al
am:
	cR = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = cR
	goto an
w:
	m.StepsLeft = b - 1
	cT = Fn3930(m, p, I, af, H, L, J, ae, K, ag, ad)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ah = H
		ai = ad
		aj = ae
		ak = af
		al = ag
		am = p
		an = 2
		goto a
	}
	a4 = cT
	goto x
y:
	m.StepsLeft = b
	return a4
}
func Fn3818(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a6, a7, a8, a9, ba, s, bb, bc, bd, be, c, ac, ad, ae, bf int32
	var bg, bh, bi, bj, bk, bl, e, bm, bn, af, bo, ag, ah, d, n, o int32
	var bp, bq, ai, E, br, bs, bt, bu, bv, F, bw, bx, by, j, aj, ak int32
	var bz, bA, bB, bC, bD, bE, bF, G, bG, bH, bI, t, H, bJ, al, bK int32
	var bL, p, bM, bN, bO, am, an, bP, bQ, ao, bR, ap, aq, bS, ar, as int32
	var bT, bU, bV, bW, bX, bY, I, bZ, b0, b1, at, b2, J, b3, K, b4 int32
	var b5, b6, b7, b8, b9, au, ca, u, cb, cc, cd, ce, cf, cg, ch, av int32
	var ci, cj, aw, L, ck, ax, cl, cm, ay, cn, co, cp, cq, cr, cs, ct int32
	var az, cu, cv, cw, aA, aB, cx, N, cy, O, cz, v, cA, cB, cC, cD int32
	var cE, w, cF, cG, cH, cI, f, aC, aD, aE, cJ, cK, cL, cM, cN, cO int32
	var cP, P, cQ, cR, cS, cT, x, Q, R, cU, aF, cV, cW, q, cX, cY int32
	var cZ, aG, aH, c0, c1, aI, c2, aJ, aK, c3, aL, aM, c4, c5, c6, c7 int32
	var c8, c9, y, da, db, dc, aN, dd, S, de, T, df, dg, dh, U, di int32
	var z, dj, V, dk, dl, dm, dn, do, aO, dp, dq, aP, aQ, dr, ds, dt int32
	var du, dv, dw, dx, aR, dy, dz, aS, dA, aT, A, r, dB, dC, aU, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, aV, dM, dN, dO, aW, dP, B, dQ int32
	var dR, dS, dT, W, X, dU, dV, dW, dX, dY, dZ, d0, d1, Y, d2, d3 int32
	var d4, d5, d6, d7, d8, aX, d9, Z, aY, C, ea, aZ, eb, ec, a0, ed int32
	var ee, ef, eg, eh, ei, a1, ej, ek, el, em, en, aa, eo, a2, k, ep int32
	var g, h, i, eq, er, es, et, eu, ev, D, ew, ex, ey int32
	var ez, a3, a4, a5, ab float64
	l = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	c = l0
	ac = l
	ad = l
	ae = l
k:
	bf = m.G1
	if bf == 2 {
		goto l
	}
	e = l
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ah = l
	d = ac
	n = ad
	o = ae
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
q:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(e == ai) != 0 {
		goto r
	}
	J = d
s:
	b3 = m.G1
	if b3 == 0 {
		k = J
		goto b
	}
	K = J
t:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	N = K
v:
	cy = m.G1
	if cy == 0 {
		k = N
		goto b
	}
	O = N
w:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	S = O
y:
	de = m.G1
	if de == 0 {
		k = S
		goto b
	}
	T = S
z:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	U = T
B:
	di = m.G1
	if di == 0 {
		k = U
		goto b
	}
	z = U
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	B = c
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
G:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	dT = m.G1
	if dT == 0 {
		goto J
	}
	W = B
	X = z
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
	a2 = X
M:
	k = a2
b:
	ep = m.G1
	if ep == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = bb
	ac = bc
	ad = be
	ae = bd
	goto k
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = i
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	m.StepsLeft = b
	return 0
l:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	e = bl
	goto m
n:
	bn = m.G0
	af = bn - 16
	m.G0 = af
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(uint32(bo)>>8) & 127
	ah = ag - 59
	d = 2
	n = ag
	o = af
	goto o
p:
	switch ah {
	case 0:
	case 1:
		K = d
		goto t
	case 2:
		O = d
		goto w
	case 3:
		T = d
		goto z
	default:
		z = d
		goto C
	case 36:
		k = d
		goto b
	case 50:
		W = c
		X = d
		goto K
	}
	goto q
r:
	E = 0
	br = m.G1
	if br == 2 {
		goto O
	}
	j = c
	aj = E
	ak = E
P:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	G = E
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	t = aj
	H = ak
T:
	bJ = m.G1
	al = 0
	if base.B2i32(bJ == al)|base.B2i32(G == al) != 0 {
		goto U
	}
	p = t
V:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto W
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+28)))
	am = base.B2i32(bO == 0)
X:
	if am != 0 {
		goto Y
	}
	an = 1
Z:
	if an != 0 {
		goto aa
	}
	aq = p
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = d
		i = 0
		goto a
	}
	J = at
	goto s
O:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = bw
	aj = by
	ak = bx
	goto P
e:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = as
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	at = 0
	goto d
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	G = bF
	goto R
S:
	bH = *(*int32)(unsafe.Add(a, uint32(j+32)))
	bI = *(*int32)(unsafe.Add(a, uint32(j+24)))
	t = bI
	H = bH
	goto T
U:
	m.StepsLeft = b - 1
	bK = Fn1557(m, t, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ar = t
		as = 0
		goto e
	}
	p = bK
	goto V
W:
	am = j
	goto X
Y:
	an = bM
	goto Z
aa:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(G == 1) != 0 {
		goto ad
	}
	ap = p
ae:
	aq = ap
	goto ab
ad:
	m.StepsLeft = b - 1
	bQ = Fn5525(m, p)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bR = m.G1
	if bR == ao {
		ar = p
		as = ao
		goto e
	}
	ap = bQ
	goto ae
ac:
	at = aq
	goto d
u:
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	u = c
	a3 = float64(0)
ag:
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	av = 0
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	L = u
	ab = a3
ak:
	ck = m.G1
	ax = 0
	if base.B2i32(ck == ax)|base.B2i32(av == ax) != 0 {
		goto al
	}
	ay = L
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	cx = m.G1
	if cx == aB {
		g = c
		h = K
		i = aB
		goto a
	}
	N = aA
	goto v
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	ez = *(*float64)(unsafe.Add(a, uint32(au)+4))
	u = ca
	a3 = ez
	goto ag
ao:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(az))) = L
	*(*float64)(unsafe.Add(a, uint32(az)+4)) = ab
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	aA = 0
	goto f
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	av = ch
	goto ai
aj:
	cj = *(*int32)(unsafe.Add(a, uint32(u+24)))
	m.StepsLeft = b - 1
	a4 = Fn6687(m, cj, 0)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if aw != 0 {
		goto ap
	}
	a5 = a4
aq:
	L = aw
	ab = a5
	goto ak
ap:
	a5 = base.F64_neg(a4)
	goto aq
al:
	m.StepsLeft = b - 1
	cl = Fn4162(m, ab)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ao
	}
	ay = cl
	goto am
an:
	aA = ay
	goto f
x:
	v = 0
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	f = c
	aC = v
	aD = v
	aE = v
as:
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	P = v
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
	x = aC
	Q = aD
	R = aE
aw:
	cU = m.G1
	aF = 0
	if base.B2i32(cU == aF)|base.B2i32(P == aF) != 0 {
		goto ax
	}
	q = x
ay:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto az
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aG = base.B2i32(cZ == 0)
aA:
	if aG != 0 {
		goto aB
	}
	aH = 1
aC:
	if aH != 0 {
		goto aD
	}
	aK = q
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		g = c
		h = O
		i = 2
		goto a
	}
	S = aN
	goto y
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = cF
	aC = cI
	aD = cG
	aE = cH
	goto as
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aM
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aN = 0
	goto g
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	P = cP
	goto au
av:
	cR = *(*int32)(unsafe.Add(a, uint32(f+32)))
	cS = *(*int32)(unsafe.Add(a, uint32(f+36)))
	cT = *(*int32)(unsafe.Add(a, uint32(f+24)))
	x = cT
	Q = cR
	R = cS
	goto aw
ax:
	m.StepsLeft = b - 1
	cV = Fn5528(m, x, Q, R)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aL = x
		aM = 0
		goto h
	}
	q = cV
	goto ay
az:
	aG = f
	goto aA
aB:
	aH = cX
	goto aC
aD:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(P == 1) != 0 {
		goto aG
	}
	aJ = q
aH:
	aK = aJ
	goto aE
aG:
	m.StepsLeft = b - 1
	c1 = Fn5525(m, q)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c2 = m.G1
	if c2 == aI {
		aL = q
		aM = aI
		goto h
	}
	aJ = c1
	goto aH
aF:
	aN = aK
	goto g
A:
	m.StepsLeft = b - 1
	dg = Fn5529(m, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = c
		h = T
		i = 3
		goto a
	}
	U = dg
	goto B
D:
	V = 0
	dk = m.G1
	if dk == 2 {
		goto aI
	}
	aP = V
	aQ = V
aJ:
	dr = m.G1
	if dr == 2 {
		goto aK
	}
	aR = V
aL:
	dy = m.G1
	if dy == 0 {
		goto aM
	}
	A = aP
	r = aQ
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
aP:
	dC = m.G1
	aU = 0
	if base.B2i32(dC == aU)|base.B2i32(aR == aU) != 0 {
		goto aQ
	}
aR:
	dE = m.G1
	if dE == 0 {
		goto aS
	}
aT:
	dF = m.G1
	if dF == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dP = m.G1
	if dP == 1 {
		g = c
		h = z
		i = 4
		goto a
	}
	B = aW
	goto E
aI:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	dq = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = dq
	aQ = dp
	goto aJ
aV:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = r
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = A
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	aW = 0
	goto i
aK:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aR = dx
	goto aL
aM:
	dz = m.G0
	aS = dz - 16
	m.G0 = aS
	if uint32(n) <= 111 {
		goto aW
	}
	aT = 0
aX:
	A = aT
	r = aS
	goto aN
aW:
	dA = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[88])))
	aT = dA
	goto aX
aO:
	if A != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2289(m, 16883617, r)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aV
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.G0 = r + 16
	aW = A
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	goto G
H:
	m.StepsLeft = b - 1
	Fn2289(m, 16808915, o)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		g = B
		h = z
		i = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dV = m.G1
	if dV == 2 {
		goto aY
	}
	Y = W
aZ:
	d2 = m.G1
	if d2 == 2 {
		goto a0
	}
	aX = 0
a1:
	d9 = m.G1
	if d9 == 0 {
		goto a2
	}
	C = Y
a3:
	ea = m.G1
	aZ = 0
	if base.B2i32(ea == aZ)|base.B2i32(aX == aZ) != 0 {
		goto a4
	}
	a0 = C
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eo = m.G1
	if eo == 1 {
		g = W
		h = X
		i = 6
		goto a
	}
	a2 = aa
	goto M
aY:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	Y = d1
	goto aZ
a7:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + a1
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = C
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + a1
	aa = 0
	goto c
a0:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aX = d8
	goto a1
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if !(0 <= Z+1073741824) {
		C = Z
		goto a3
	}
	aY = 1
	aa = Z<<(uint(aY)%32) | aY
	goto c
a4:
	m.StepsLeft = b - 1
	eb = Fn1546(m, C)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a7
	}
	a0 = eb
	goto a5
a6:
	aa = a0
	goto c
N:
	m.G0 = o + 16
	m.StepsLeft = b
	return k
}
func Fn3849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, p, h int32
	var C, aa, ab, D, E, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, ac int32
	var ad, a9, e, q, ba, ae, bb, af, bc, bd, O, be, c, bf, F, bg int32
	var G, bh, ag, H, bi, P, j, ah, ai, aj, ak, Q, al, am, an, R int32
	var ao, ap, bj, r, aq, ar, as, at, au, bk, av, bl, aw, k, s, I int32
	var l, n, o, bm, J, bn, bo, ax, bp, ay, bq, br, bs, az, K, aA int32
	var bt, t, bu, bv, bw, S, bx, by, bz, L, bA, bB, bC, bD, aB, T int32
	var aC, aD, aE, aF, bE, aG, bF, bG, bH, bI, bJ, U, bK, bL, bM, aH int32
	var N, aI, bN, bO, bP, bQ, bR, bS, bT, V, bU, bV, W, u, X, bW int32
	var aJ, bX, bY, aK, bZ, b0, Y, b1, aL, b2, b3, aM, aN, b4, b5, b6 int32
	var b7, b8, b9, Z, ca, cb, cc, cd, ce, v, w, x, y, z, A, B int32
	var cf, cg, ch, ci, cj, ck, f, cl, cm, cn int32
	_ = bB
	g = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	p = l0
	h = l1
	C = g
	aa = g
	ab = g
	D = g
	E = g
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	i = g
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	e = aa
	q = ab
j:
	ba = m.G1
	if q != 0 {
		goto k
	}
	ae = 1
l:
	if ae != 0 {
		goto m
	}
	aB = p
	T = h
	aC = C
	aD = q
	aE = D
	aF = E
n:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto o
	}
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aT
	h = aZ
	C = aU
	aa = aV
	ab = aW
	D = aX
	E = aY
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = B
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = b
	return
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto h
i:
	a8 = m.G0
	ac = 16
	ad = a8 - ac
	m.G0 = ad
	a9 = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	e = ad
	q = base.B2i32(a9&-2 != 17886608)
	goto j
k:
	ae = ba
	goto l
m:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(i == af) != 0 {
		goto r
	}
	O = h
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	k = p
	s = O
	I = C
	l = q
	n = D
	o = E
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	J = I
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	ay = s
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	az = ay
A:
	K = az
	aA = J
B:
	bt = m.G1
	if bt != 0 {
		goto C
	}
	t = e + 8
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	S = K
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	L = k
H:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	bD = m.G1
	if bD == 0 {
		goto K
	}
	aB = L
	T = S
	aC = t
	aD = l
	aE = n
	aF = o
	goto n
r:
	m.StepsLeft = b - 1
	bc = Fn1847(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		v = p
		w = h
		x = C
		y = q
		z = D
		A = E
		B = 0
		goto a
	}
	O = bc
	goto s
t:
	c = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if c&3 == 0 {
		j = c
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf == 0 {
		goto L
	}
	F = c + 1
	if F&3 == 0 {
		j = F
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bg == 0 {
		r = F
		goto c
	}
	G = c + 2
	if G&3 == 0 {
		j = G
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bh == 0 {
		r = G
		goto c
	}
	ag = 3
	H = c + ag
	if H&ag == 0 {
		j = H
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bi == 0 {
		r = H
		goto c
	}
	P = c + 4
	if P&3 != 0 {
		r = P
		goto c
	}
	j = P
b:
	ah = j - 5
	ai = j - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	Q = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = Q
		goto M
	}
	an = ak
	R = Q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj != 0 {
		an = ap
		R = R + ao
		goto N
	}
	r = ap
c:
	aq = r - c
O:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	at = 12
	au = p + at
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(av+at)))
	aw = bl & 3
	k = au
	s = av
	I = aw
	l = c
	n = base.B2i32(aw == as)
	o = ar
	goto u
L:
	aq = 0
	goto O
v:
	if n != 0 {
		K = s
		aA = I
		goto B
	}
	J = 4 - I
	goto w
x:
	m.StepsLeft = b - 1
	bo = Fn5839(m, s, 17890743, J)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bp = m.G1
	if bp == ax {
		v = k
		w = s
		x = J
		y = l
		z = n
		A = o
		B = ax
		goto a
	}
	ay = bo
	goto y
z:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	az = bs
	goto A
C:
	t = aA
	goto D
E:
	m.StepsLeft = b - 1
	bv = Fn5839(m, K, t, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		v = k
		w = K
		x = t
		y = l
		z = n
		A = o
		B = 2
		goto a
	}
	S = bv
	goto F
G:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	L = bz
	goto H
I:
	m.StepsLeft = b - 1
	bB = Fn5839(m, L, l, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		v = L
		w = S
		x = t
		y = l
		z = n
		A = o
		B = 3
		goto a
	}
	goto J
K:
	m.G0 = e + 16
	m.StepsLeft = b
	return
o:
	aG = 0
	bF = m.G1
	if bF == 2 {
		goto P
	}
	aH = e
	N = T
	aI = aG
Q:
	bN = m.G1
	if bN == 2 {
		goto R
	}
	V = aG
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	u = aH
	X = aI
U:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(V == aJ) != 0 {
		goto V
	}
	aK = N
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	Y = aK
Y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(V == 1) != 0 {
		goto Z
	}
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
ac:
	cd = m.G1
	if cd == 1 {
		v = aB
		w = T
		x = aC
		y = aD
		z = aE
		A = aF
		B = 4
		goto a
	}
	goto p
P:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	bL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aH = bK
	N = bM
	aI = bL
	goto Q
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aN
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	goto ac
R:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	V = bT
	goto S
T:
	bV = m.G0
	W = bV - 272
	m.G0 = W
	u = W
	X = W + 16
	goto U
V:
	m.StepsLeft = b - 1
	bX = Fn2876(m, X, 256, N)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aM = N
		aN = 0
		goto d
	}
	aK = bX
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 16
	b0 = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = b0
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2269(m, Y, 16808997, u)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b2 = m.G1
	if b2 == aL {
		aM = Y
		aN = aL
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, p, aV, aW, aX, aY, aZ, h, q, S, T int32
	var U, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, B, V, a9, v, e int32
	var C, ba, bb, D, E, W, X, Y, bc, Z, aa, i, w, bd, ab, F int32
	var be, ac, ad, bf, bg, bh, bi, bj, ae, bk, bl, x, af, bm, bn, bo int32
	var bp, bq, br, bs, ag, bt, bu, G, bv, ah, bw, bx, ai, by, bz, bA int32
	var bB, bC, bD, bE, aj, bF, bG, bH, ak, bI, r, bJ, bK, al, bL, H int32
	var bM, c, d, I, bN, bO, am, an, ao, ap, bP, J, bQ, y, bR, aq int32
	var bS, bT, f, bU, s, bV, bW, ar, as, bX, at, bY, bZ, b0, b1, b2 int32
	var au, b3, b4, z, av, b5, b6, b7, b8, b9, ca, cb, aw, cc, cd, K int32
	var ce, ax, cf, cg, ay, ch, ci, cj, ck, cl, cm, cn, az, co, cp, cq int32
	var aA, cr, aB, A, cs, ct, cu, cv, cw, cx, cy, cz, L, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aC, cI, cJ, cK, cL, cM, cN, cO, aD, cP, cQ int32
	var cR, cS, cT, cU, cV, aE, aF, cW, aG, aH, aI, N, aJ, cX, aK, aL int32
	var O, P, cY, cZ, c0, c1, c2, c3, c4, c5, Q, c6, c7, c8, c9, da int32
	var db, dc, aM, dd, aN, de, R, df, aO, dg, dh, di, dj, dk, dl, dm int32
	var aP, dn, do, dp, dq, dr, ds, dt, j, k, l, n, o, du, dv, dw int32
	var dx, dy, dz, t, dA, dB, dC int32
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = l0
	q = l1
	S = u
	T = u
	U = u
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = u
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	v = S
	e = T
	C = U
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	i = q
	w = v
m:
	bd = m.G1
	if i != 0 {
		goto n
	}
	ab = 1
o:
	F = 0
	be = m.G1
	if base.B2i32(be == F)|base.B2i32(g == F) != 0 {
		goto p
	}
	ac = F
q:
	if ac != 0 {
		goto r
	}
	r = h
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	H = w
u:
	bM = m.G1
	if bM == 0 {
		aH = r
		aI = i
		N = H
		aJ = e
		goto v
	}
	c = r
	d = i
	I = H
b:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	y = I
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	f = y
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	s = e
B:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto C
	}
	if s != 0 {
		aE = c
		goto D
	}
	ar = base.B2i32(d == 0)
E:
	if ar != 0 {
		goto F
	}
	as = 1
G:
	if as != 0 {
		goto H
	}
	A = c
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	aE = A
D:
	if f != 0 {
		goto M
	}
	aF = 0
N:
	cW = m.G1
	if cW != 0 {
		goto O
	}
	aG = aF
P:
	aH = aE
	aI = d
	N = aG
	aJ = s
v:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	aK = aH
	aL = aI
	O = N
	P = aJ
R:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	dt = m.G1
	if dt == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aV
	q = aZ
	S = aW
	T = aX
	U = aY
	goto g
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = o
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = C
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 20
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto i
j:
	a8 = m.G0
	B = a8 - 16
	m.G0 = B
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	a9 = *(*int32)(unsafe.Add(a, _consts[36]))
	v = a9
	e = V
	C = B
	goto k
l:
	if v != 0 {
		c = h
		d = q
		I = v
		goto b
	}
	bb = m.G0
	D = 16
	E = bb - D
	m.G0 = E
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(X+D)))
	Z = *(*int32)(unsafe.Add(a, uint32(bc+32)))
	m.G0 = E + D
	aa = base.B2i32(Z == Y)
	if Z == Y {
		c = h
		d = q
		I = aa
		goto b
	}
	i = base.B2i32(q == 0)
	w = aa
	goto m
n:
	ab = bd
	goto o
p:
	ac = ab
	goto q
r:
	ad = 0
	bf = m.G1
	if bf == 2 {
		goto V
	}
	x = h
	af = ad
W:
	bm = m.G1
	if bm == 2 {
		goto X
	}
	ag = ad
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
	G = af
aa:
	bv = m.G1
	ah = 0
	if base.B2i32(bv == ah)|base.B2i32(ag == ah) != 0 {
		goto ab
	}
	ai = x
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		j = h
		k = i
		l = w
		n = e
		o = 0
		goto a
	}
	r = ak
	goto s
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	x = bk
	af = bl
	goto W
ae:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = G
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	ak = 0
	goto c
X:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ag = bs
	goto Y
Z:
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	G = bu
	goto aa
ab:
	m.StepsLeft = b - 1
	bw = Fn5831(m, G, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ae
	}
	ai = bw
	goto ac
ad:
	ak = ai
	goto c
t:
	m.StepsLeft = b - 1
	bK = Fn4965(m, r, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	bL = m.G1
	if bL == al {
		j = r
		k = i
		l = w
		n = e
		o = al
		goto a
	}
	H = bK
	goto u
w:
	bO = m.G0
	am = *(*int32)(unsafe.Add(a, _consts[36]))
	if am != 0 {
		J = am
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bO-16)+12)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		J = ao
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	J = bP
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+312)))
	y = base.B2i32(bQ&-3 != 0)
	goto x
y:
	aq = 1
	m.StepsLeft = b - 1
	bS = Fn4014(m, e, c, aq, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aq {
		j = c
		k = d
		l = y
		n = e
		o = 2
		goto a
	}
	f = bS
	goto z
A:
	if 2 <= f {
		aK = c
		aL = d
		O = f
		P = e
		goto R
	}
	s = base.B2i32(0 <= f)
	goto B
C:
	ar = d
	goto E
F:
	as = bV
	goto G
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	aB = c
ag:
	A = aB
	goto I
af:
	at = 0
	bY = m.G1
	if bY == 2 {
		goto ah
	}
	z = c
	av = at
ai:
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	aw = at
ak:
	cc = m.G1
	if cc == 0 {
		goto al
	}
	K = av
am:
	ce = m.G1
	ax = 0
	if base.B2i32(ce == ax)|base.B2i32(aw == ax) != 0 {
		goto an
	}
	ay = z
ao:
	ch = m.G1
	if ch == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cr = m.G1
	if cr == 1 {
		j = c
		k = d
		l = f
		n = s
		o = 3
		goto a
	}
	aB = aA
	goto ag
ah:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = b3
	av = b4
	goto ai
aq:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(az))) = z
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = K
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	aA = 0
	goto e
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aw = cb
	goto ak
al:
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	K = cd
	goto am
an:
	m.StepsLeft = b - 1
	cf = Fn5831(m, K, z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aq
	}
	ay = cf
	goto ao
ap:
	aA = ay
	goto e
J:
	ct = m.G1
	if ct == 2 {
		goto ar
	}
	L = A
as:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto at
	}
	aC = 0
au:
	if base.B2i32(cA == 0)|base.B2i32(aC == 0) != 0 {
		goto av
	}
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
ay:
	cU = m.G1
	if cU == 1 {
		j = A
		k = d
		l = f
		n = s
		o = 4
		goto a
	}
	goto K
ar:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	L = cz
	goto as
az:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aD
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = L
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aD
	goto ay
at:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aC = cH
	goto au
av:
	m.StepsLeft = b - 1
	Fn2377(m, L, 16860787)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aF = 6
	goto N
O:
	aG = f
	goto P
Q:
	m.G0 = C + 16
	m.StepsLeft = b
	return N
S:
	cZ = m.G1
	if cZ == 2 {
		goto aA
	}
	Q = P
aB:
	c6 = m.G1
	if c6 == 2 {
		goto aC
	}
	aM = 0
aD:
	dd = m.G1
	if dd == 0 {
		goto aE
	}
	R = Q
aF:
	df = m.G1
	aO = 0
	if base.B2i32(df == aO)|base.B2i32(aM == aO) != 0 {
		goto aG
	}
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
aJ:
	ds = m.G1
	if ds == 1 {
		j = aK
		k = aL
		l = O
		n = P
		o = 5
		goto a
	}
	goto T
aA:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	Q = c5
	goto aB
aK:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aP
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = R
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aP
	goto aJ
aC:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aM = dc
	goto aD
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(aN+16))) = O
	de = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	R = de
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7931(m, R)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4064(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, b, g, G, H int32
	var I, al, am, an, ao, ap, aq, ar, l, as, at, c, au, av, u, J int32
	var aw, K, L, N, O, P, h, i, Q, R, n, ax, e, o, v, w int32
	var ay, S, az, aA, T, aB, U, p, q, aC, aD, aE, x, aF, aG, aH int32
	var aI, aJ, r, aK, aL, aM, aN, y, z, V, W, aO, aP, aQ, aR, aS int32
	var aT, aU, X, aV, aW, s, aX, A, B, C, aY, Y, Z, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, t, a8, a9, ba, aa, bb, bc, bd, be, bf int32
	var D, E, F, bg, bh, bi, bj, bk, bl, j, bm, bn, bo int32
	_, _ = aZ, bd
	k = 0
	ab = m.G1
	if ab == 2 {
		goto h
	}
	b = l0
	g = l1
	G = k
	H = k
	I = k
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	l = k
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	e = b
	o = G
	v = H
	w = I
m:
	ay = m.G1
	S = 0
	if base.B2i32(ay == S)|base.B2i32(l == S) != 0 {
		goto n
	}
	T = o
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = g
	q = T
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
s:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
c:
	bf = m.G1
	if bf == 0 {
		goto w
	}
x:
	m.StepsLeft = d
	return
h:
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
	b = ag
	g = ak
	G = ah
	H = ai
	I = aj
	goto i
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = F
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = d
	return
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto k
l:
	at = m.G0
	c = at - 16
	m.G0 = c
	if b == 0 {
		goto y
	}
	if uint32(b) <= 122 {
		goto z
	}
	if uint32(b) <= 4294967172 {
		goto A
	}
	aw = b - 5
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aw)
	n = 1
e:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	e = ax
	o = n
	v = c
	w = c + 11
	goto m
y:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(au)
	n = 1
	goto e
z:
	av = b + 5
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(av)
	n = 1
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(R)
	n = Q + 1
	goto e
a:
	Q = i
	R = 0 - i
	goto f
b:
	Q = h
	R = h
	goto f
B:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(J)
	K = 2
	L = b >> 16
	switch L + 1 {
	case 0:
		i = K
		goto a
	case 1:
		h = K
		goto b
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(L)
	N = 3
	O = b >> 24
	switch O + 1 {
	case 0:
		i = N
		goto a
	case 1:
		h = N
		goto b
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(O)
	P = 4
	if b < 0 {
		i = P
		goto a
	}
	h = P
	goto b
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b)
	u = 1
	J = b >> 8
	switch J + u {
	case 0:
		i = u
		goto a
	case 1:
		h = u
		goto b
	default:
		goto B
	}
n:
	m.StepsLeft = d - 1
	az = Fn5839(m, e, w, o)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = g
		E = o
		F = 0
		goto d
	}
	T = az
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(g+4)))
	p = U
	q = base.B2i32(U == 0)
	goto q
r:
	if q != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aD < 1024 {
		goto c
	}
	goto s
t:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto C
	}
	y = p
	z = e
	V = x
	W = x
D:
	aO = m.G1
	if aO == 2 {
		goto E
	}
	X = x
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	A = z
	B = V
	C = W
H:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(X == Y) != 0 {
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
g:
	aa = 1
	bb = m.G1
	if bb == aa {
		D = p
		E = q
		F = aa
		goto d
	}
	goto u
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	y = aK
	z = aL
	V = aN
	W = aM
	goto D
L:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = B
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	goto g
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	X = aU
	goto F
G:
	aW = m.G0
	s = aW - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	aX = *(*int32)(unsafe.Add(a, _consts[90]))
	A = aX
	B = s + 12
	C = s
	goto H
I:
	Z = 1
	m.StepsLeft = d - 1
	aZ = Fn6986(m, y, A, Z, B)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == Z {
		goto L
	}
	goto J
K:
	m.G0 = C + 16
	goto g
v:
	m.StepsLeft = d - 1
	bd = Fn5802(m, e, 0)
	a = m.M
	d = m.StepsLeft
	be = m.G1
	if be == 1 {
		D = p
		E = q
		F = 2
		goto d
	}
	goto c
w:
	m.G0 = v + 16
	goto x
}
func Fn4272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aH, aI, aJ, aK, aL, j, aM, aN, aO, aP, aQ, aR, e, k, c int32
	var af, ag, K, aS, aT, aU, aV, aW, aX, aY, l, aZ, C, n, a0, L int32
	var ah, a1, ai, N, aj, a2, a3, q, O, a4, ak, P, a5, a6, a7, a8 int32
	var a9, al, ba, bb, o, am, bc, bd, be, bf, bg, bh, bi, Q, bj, an int32
	var D, ao, bk, E, bl, ap, bm, bn, R, bo, r, aq, bp, bq, S, br int32
	var bs, ar, bt, as, bu, at, au, av, bv, bw, bx, by, bz, bA, aw, bB int32
	var bC, bD, T, bE, F, bF, ax, U, V, bG, ay, G, W, X, bH, bI int32
	var az, aA, aB, s, f, g, h, d, bJ, bK, H, bL, bM, bN, aC, bO int32
	var aD, i, bP, bQ, bR, t, bS, aE, bT, bU, bV, aF, Y, I, Z, bW int32
	var J, aa, ab, ac, ad, ae, bX, aG, bY, bZ, u, v, w, x, y, z int32
	var A, b0, b1, b2, b3, b4, b5, p, b6, b7, b8 int32
	B = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	e = l0
	k = l1
	c = l2
	af = B
	ag = B
	K = B
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	l = B
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	C = af
	n = ag
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	q = C
	O = K
o:
	a4 = m.G1
	ak = 0
	if base.B2i32(a4 == ak)|base.B2i32(l == ak) != 0 {
		goto p
	}
	F = O
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	U = q
	V = F
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	G = e
	W = U
	X = V
c:
	bH = m.G1
	if bH != 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	az = base.B2i32(G == 1)
	aA = 0
	aB = bI
v:
	s = G
	f = az
	g = aA
	h = X
	d = aB
d:
	bJ = m.G1
	if bJ|f == 0 {
		J = s
		aa = d
		ab = c
		ac = f
		ad = g
		ae = h
		goto e
	}
	bK = m.G1
	if bK == 0 {
		goto w
	}
	H = s
x:
	bL = m.G1
	if bL|H != 0 {
		goto y
	}
	i = d >> 1
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	t = g
B:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)&base.B2i32(aE <= i) != 0 {
		Y = i
		I = c
		Z = t
		goto f
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aF = c
D:
	Y = i
	I = aF
	Z = t
f:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	J = Y
	aa = d
	ab = I
	ac = f
	ad = Z
	ae = h
e:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aM
	k = aR
	c = aN
	af = aO
	ag = aP
	K = aQ
	goto i
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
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
	l = aY
	goto k
l:
	C = base.B2i32(e <= 0)
	n = 1
	goto m
n:
	if C != 0 {
		U = C
		V = K
		goto s
	}
	L = 2
	ah = *(*int32)(unsafe.Add(a, uint32(e<<(uint(L)%32)+k-4)))
	a1 = m.G0
	ai = 16
	N = a1 - ai
	m.G0 = N
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	a3 = Fn6861(m, a2)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ai
	if a3 == 0 {
		G = e
		W = ah
		X = L
		goto c
	}
	q = ah
	O = L
	goto o
p:
	P = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	o = q
	am = P
J:
	bc = m.G1
	if bc == 2 {
		goto K
	}
	Q = P
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	D = am
	ao = P
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	E = D
P:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(Q == ap) != 0 {
		goto Q
	}
	R = o
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	r = R
	aq = E
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	S = aq
V:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(Q == 1) != 0 {
		goto W
	}
	as = r
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		u = e
		v = k
		w = c
		x = q
		y = n
		z = O
		A = 0
		goto a
	}
	F = T
	goto q
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	bb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = ba
	am = bb
	goto J
g:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = av
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	T = 0
	goto b
K:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	Q = bi
	goto L
M:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	D = an
	ao = an & 32768
	goto N
O:
	if ao != 0 {
		r = o
		aq = D
		goto T
	}
	E = int32(uint32(D)>>16) & 15
	goto P
Q:
	m.StepsLeft = b - 1
	bm = Fn3019(m, o, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		at = o
		au = E
		av = 0
		goto g
	}
	R = bm
	goto R
S:
	T = R
	goto b
U:
	bq = *(*int32)(unsafe.Add(a, uint32(r+28)))
	S = bq
	goto V
W:
	m.StepsLeft = b - 1
	bs = Fn3019(m, r, S)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bt = m.G1
	if bt == ar {
		at = r
		au = S
		av = ar
		goto g
	}
	as = bs
	goto X
Y:
	T = as
	goto b
r:
	ax = e - 1
	if ax != 0 {
		G = ax
		W = q
		X = F
		goto c
	}
	s = 0
	f = 1
	g = n
	h = F
	d = 2
	goto d
t:
	if e < 0 {
		J = e
		aa = k
		ab = c
		ac = U
		ad = n
		ae = V
		goto e
	}
	ay = 2
	s = 0
	f = 1
	g = n
	h = ay
	d = ay
	goto d
u:
	az = W
	aA = n
	aB = k
	goto v
w:
	if g != 0 {
		Y = s
		I = c
		Z = g
		goto f
	}
	H = base.B2i32(d&1 == 0)
	goto x
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 1) != 0 {
		goto Z
	}
	aD = H
aa:
	i = aD
	goto z
Z:
	m.StepsLeft = b - 1
	bN = Fn4175(m, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bO = m.G1
	if bO == aC {
		u = H
		v = d
		w = c
		x = f
		y = g
		z = h
		A = aC
		goto a
	}
	aD = bN
	goto aa
A:
	m.StepsLeft = b - 1
	bQ = Fn4151(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = i
		v = d
		w = c
		x = f
		y = g
		z = h
		A = 2
		goto a
	}
	t = bQ
	goto B
C:
	m.StepsLeft = b - 1
	bU = Fn4300(m, c, i, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		u = i
		v = d
		w = c
		x = f
		y = t
		z = h
		A = 3
		goto a
	}
	aF = bU
	goto D
E:
	m.StepsLeft = b
	return I
F:
	aG = 1
	m.StepsLeft = b - 1
	Fn6875(m, J, 0, aG)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aG {
		u = J
		v = aa
		w = ab
		x = ac
		y = ad
		z = ae
		A = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ao, ap, aq, ar, as, j, at, au, av, aw, ax, ay, e, l, z int32
	var h, S, T, az, aA, aB, aC, aD, aE, aF, q, aG, aH, U, A, aI int32
	var B, i, V, W, aJ, C, c, r, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, g, d, s, t, aW, aX, aY, X, D, aZ, a0, a1 int32
	var a2, a3, E, a4, a5, a6, n, Y, Z, a7, a8, a9, ba, bb, bc, bd int32
	var aa, be, bf, bg, F, G, bh, ab, ac, bi, bj, ad, bk, bl, bm, bn int32
	var bo, bp, bq, H, br, bs, bt, ae, bu, af, u, bv, o, bw, I, bx int32
	var by, bz, bA, bB, v, bC, bD, bE, bF, w, J, K, L, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, ag, ah, bO, bP, ai, bQ, bR, bS, bT, bU, bV int32
	var bW, x, bX, bY, bZ, aj, ak, b0, f, b1, b2, al, p, b3, N, O int32
	var am, an, b4, b5, b6, P, Q, R, b7, b8, b9, ca, cb, cc, k, cd int32
	var ce, cf int32
	y = 0
	ao = m.G1
	if ao == 2 {
		goto o
	}
	e = l0
	l = l1
	z = l2
	h = l3
	S = y
	T = y
p:
	az = m.G1
	if az == 2 {
		goto q
	}
	q = y
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	s = S
	t = T
t:
	aW = m.G1
	if aW|s == 0 {
		goto u
	}
	aY = m.G1
	X = 0
	if base.B2i32(aY == X)|base.B2i32(q == X) != 0 {
		goto v
	}
	af = s
w:
	u = af
x:
	bv = m.G1
	if bv != 0 {
		goto y
	}
	o = 2
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	f = u
B:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	an = o
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = at
	l = ay
	z = au
	h = av
	S = aw
	T = ax
	goto p
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Q
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return 0
q:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto r
s:
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aH & 31
f:
	if l == 12 {
		goto g
	}
	if l != B {
		goto g
	}
	m.StepsLeft = b
	return e
e:
	U = 1
	A = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(A) <= 5)&(int32(base.Ui32(int32(43))>>(uint(A)%32))&U) == 0 {
		B = e&U | 20
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[91])))
	B = aI
	goto f
g:
	i = 12
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if V != 116 {
		goto H
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if W != 111 {
		goto I
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	C = 95 - aJ
h:
	if C != 0 {
		g = i
		goto b
	}
	c = h + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r == 105 {
		goto J
	}
	switch r - 97 {
	case 0:
		goto K
	default:
		g = i
	case 5:
		goto i
	case 7:
		goto L
	case 15:
		goto M
	case 17:
		goto j
	case 18:
		goto N
	}
b:
	d = g
a:
	s = base.B2i32(11 < uint32(d))
	t = d
	goto t
H:
	C = 116 - V
	goto h
I:
	C = 111 - W
	goto h
j:
	m.StepsLeft = b - 1
	aV = Fn8115(m, 17898568, c)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		g = i
		goto b
	}
	g = 11
	goto b
i:
	m.StepsLeft = b - 1
	aU = Fn8115(m, 17898560, c)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		g = i
		goto b
	}
	d = 10
	goto a
d:
	if r == 105 {
		goto O
	}
	switch r - 102 {
	case 0:
		goto i
	default:
		g = i
		goto b
	case 12:
		goto j
	}
P:
	m.StepsLeft = b - 1
	aS = Fn8115(m, 17898544, c)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto d
	}
	d = 8
	goto a
Q:
	m.StepsLeft = b - 1
	aR = Fn8115(m, 17898536, c)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto d
	}
	d = 7
	goto a
R:
	m.StepsLeft = b - 1
	aQ = Fn8115(m, 17898528, c)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto d
	}
	d = 6
	goto a
J:
	m.StepsLeft = b - 1
	aK = Fn8115(m, 17898480, c)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto R
	}
	d = 0
	goto a
M:
	m.StepsLeft = b - 1
	aP = Fn8115(m, 17898520, c)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		g = i
		goto b
	}
	d = 5
	goto a
L:
	m.StepsLeft = b - 1
	aO = Fn8115(m, 17898512, c)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		g = i
		goto b
	}
	d = 4
	goto a
N:
	m.StepsLeft = b - 1
	aM = Fn8115(m, 17898496, c)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aN = Fn8115(m, 17898504, c)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto P
	}
	d = 3
	goto a
K:
	m.StepsLeft = b - 1
	aL = Fn8115(m, 17898488, c)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto Q
	}
	d = 1
	goto a
S:
	d = 2
	goto a
O:
	m.StepsLeft = b - 1
	aT = Fn8115(m, 17898552, c)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		g = i
		goto b
	}
	d = 9
	goto a
u:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[92]))))
	u = aX
	goto x
v:
	D = 0
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	n = h
	Y = D
	Z = D
U:
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	aa = D
W:
	be = m.G1
	if be == 0 {
		goto X
	}
	F = Y
	G = Z
Y:
	bh = m.G1
	ab = 0
	if base.B2i32(bh == ab)|base.B2i32(aa == ab) != 0 {
		goto Z
	}
	ad = n
aa:
	bk = m.G1
	if bk == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bu = m.G1
	if bu == 1 {
		P = s
		Q = t
		R = 0
		goto c
	}
	af = ae
	goto w
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	n = a4
	Y = a6
	Z = a5
	goto U
ac:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ae = 0
	goto k
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aa = bd
	goto W
X:
	m.StepsLeft = b - 1
	bf = Fn8120(m, n)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, _consts[93]))
	F = bf
	G = bg
	goto Y
Z:
	ac = 0
	m.StepsLeft = b - 1
	bi = Fn6211(m, n, F, G, ac)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ac
	}
	ad = bi
	goto aa
ab:
	ae = ad
	goto k
y:
	o = t
	goto z
A:
	I = 0
	bx = m.G1
	if bx == 2 {
		goto ad
	}
	w = e
	J = u
	K = I
	L = I
ae:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto af
	}
	ag = I
ag:
	if base.B2i32(bG == 0)|base.B2i32(ag == 0) != 0 {
		goto ah
	}
	ai = w
ai:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ak = 1
	b0 = m.G1
	if b0 == ak {
		P = u
		Q = o
		R = ak
		goto c
	}
	f = aj
	goto B
ad:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bC
	J = bD
	K = bE
	L = bF
	goto ae
ak:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ah
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	aj = 0
	goto l
af:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ag = bN
	goto ag
ah:
	ah = 0
	m.StepsLeft = b - 1
	bO = Fn6911(m, w, J, K, L, 10, ah)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ak
	}
	ai = bO
	goto ai
aj:
	aj = ai
	goto l
C:
	switch f - 2 {
	case 0, 8:
		am = o
		goto al
	default:
	}
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	N = o
	O = b2 & 31
n:
	if O != l {
		goto am
	}
	am = f
al:
	m.StepsLeft = b
	return am
am:
	an = N
	goto D
m:
	al = 1
	p = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(p) <= 5)&(int32(base.Ui32(int32(43))>>(uint(p)%32))&al) == 0 {
		N = p
		O = f&al | 20
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[91])))
	N = p
	O = b3
	goto n
E:
	m.StepsLeft = b - 1
	Fn2316(m, e, z, h, f)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		P = f
		Q = an
		R = 2
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, c int32
	var e, y, Y, Z, I, J, K, aI, aJ, aK, aL, aM, aN, aO, k, aP int32
	var aQ, aa, z, g, aR, ab, aS, ac, L, aT, aU, aV, aW, aX, ad, N int32
	var ae, aY, aZ, A, B, l, n, a0, a1, O, a2, a3, a4, a5, a6, af int32
	var a7, a8, o, ag, a9, ba, bb, bc, bd, be, bf, P, bg, ah, C, ai int32
	var bh, D, bi, aj, bj, bk, Q, bl, p, ak, bm, bn, R, bo, bp, al int32
	var bq, am, br, an, ao, ap, bs, bt, bu, bv, bw, bx, aq, by, bz, bA int32
	var S, ar, bB, E, bC, as, h, i, bD, bE, F, q, bF, G, bG, at int32
	var bH, bI, T, bJ, bK, au, bL, bM, bN, U, V, H, W, bO, X, bP int32
	var bQ, r, s, t, u, v, w, x, bR, bS, bT, bU, bV, bW, f, bX int32
	var bY, bZ int32
	_, _ = bH, bL
	j = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	e = l1
	y = l2
	Y = j
	Z = j
	I = j
	J = j
	K = j
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	k = j
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	z = Y
	g = Z
k:
	aR = m.G1
	if z != 0 {
		goto l
	}
	ab = 1
m:
	if ab != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	A = z
	B = I
	l = J
	n = K
q:
	a0 = m.G1
	if n&base.B2i32(a0 == 0) != 0 {
		h = A
		i = B
		goto c
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	E = B
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	h = A
	i = E
c:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	F = c
	q = e
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	G = F
x:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	T = G
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
C:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	U = T
	V = q
	H = h
	W = i
d:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aA
	e = aH
	y = aB
	Y = aC
	Z = aD
	I = aE
	J = aF
	K = aG
	goto g
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 32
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
	k = aO
	goto i
j:
	aQ = m.G0
	aa = aQ - 16
	m.G0 = aa
	z = base.B2i32(0 < c)
	g = aa
	goto k
l:
	ab = aR
	goto m
n:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(k == ac) != 0 {
		goto J
	}
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	goto o
J:
	L = 1
	m.StepsLeft = b - 1
	Fn6875(m, c, L, L)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == L {
		r = c
		s = e
		t = z
		u = I
		v = J
		w = K
		x = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aW = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	aX = m.G0
	ad = 16
	N = aX - ad
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	aY = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aZ = Fn6861(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ad
	A = c
	B = 2
	l = aW
	n = base.B2i32(aZ == 0)
	goto q
r:
	O = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	o = l
	ag = O
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	P = O
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	C = ag
	ai = O
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	D = C
T:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(P == aj) != 0 {
		goto U
	}
	Q = o
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	p = Q
	ak = D
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	R = ak
Z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
	am = p
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bB = m.G1
	if bB == ar {
		r = c
		s = e
		t = A
		u = B
		v = l
		w = n
		x = ar
		goto a
	}
	E = S
	goto s
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	o = a7
	ag = a8
	goto N
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	S = 0
	goto b
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	P = bf
	goto P
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ah
	ai = ah & 32768
	goto R
S:
	if ai != 0 {
		p = o
		ak = C
		goto X
	}
	D = int32(uint32(C)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bj = Fn3019(m, o, D)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		an = o
		ao = D
		ap = 0
		goto e
	}
	Q = bj
	goto V
W:
	S = Q
	goto b
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(p+28)))
	R = bn
	goto Z
aa:
	m.StepsLeft = b - 1
	bp = Fn3019(m, p, R)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		an = p
		ao = R
		ap = al
		goto e
	}
	am = bp
	goto ab
ac:
	S = am
	goto b
t:
	as = c - 1
	if as != 0 {
		h = as
		i = E
		goto c
	}
	U = c
	V = e
	H = 0
	W = E
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	if h != 1 {
		U = c
		V = e
		H = h
		W = i
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	F = base.B2i32(c == 1)
	q = bE
	goto v
w:
	if F != 0 {
		T = F
		goto A
	}
	G = g + 12
	goto x
y:
	at = 1
	m.StepsLeft = b - 1
	bH = Fn4334(m, at, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == at {
		r = G
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 2
		goto a
	}
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto C
D:
	au = 1
	m.StepsLeft = b - 1
	bL = Fn6899(m, y, 3297, au, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == au {
		r = T
		s = q
		t = h
		u = i
		v = l
		w = n
		x = 3
		goto a
	}
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
G:
	X = 1
	m.StepsLeft = b - 1
	Fn6875(m, H, X, X)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == X {
		r = U
		s = V
		t = H
		u = W
		v = l
		w = n
		x = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4490(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, c, y, D, E, ak int32
	var al, am, an, ao, ap, aq, e, ar, as, F, z, at, au, f, h, g int32
	var G, H, av, I, aw, ax, ay, J, r, az, K, aA, aB, L, s, d int32
	var aC, N, aD, A, O, t, u, aE, aF, aG, P, aH, Q, R, aI, v int32
	var B, S, T, C, i, j, aJ, aK, U, aL, V, w, W, X, aM, aN int32
	var aO, Y, Z, aa, aP, aQ, aR, k, l, n, o, aS, aT, aU, aV, aW int32
	var aX, x, aY, aZ, a0 int32
	p = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	c = l0
	y = p
	D = p
	E = p
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	e = p
f:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto g
	}
	F = c + 128
	z = *(*int32)(unsafe.Add(a, uint32(F)))
	at = *(*int32)(unsafe.Add(a, uint32(z+12)))
	au = *(*int32)(unsafe.Add(a, uint32(z+8)))
	f = F
	h = z
	g = at
	G = base.B2i32(au == 0)
h:
	if G != 0 {
		goto i
	}
	H = 1
j:
	if H != 0 {
		goto k
	}
	r = h
l:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	s = f
	d = r
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	t = s
	u = g
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	Q = t
	R = u
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	S = Q
	T = R
x:
	C = S
	i = d
	j = T
b:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto y
	}
	U = c + 88
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	V = int32(uint32(aL) >> 1)
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	w = V
	W = base.B2i32(i&256 == 0)
z:
	if W != 0 {
		goto A
	}
	X = 1
B:
	if X != 0 {
		goto C
	}
D:
	aO = m.G1
	if aO == 0 {
		goto E
	}
	Y = w
	Z = i
	aa = j
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = ag
	y = ah
	D = ai
	E = aj
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = o
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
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
	e = aq
	goto f
g:
	f = y
	h = D
	g = E
	G = y
	goto h
i:
	H = ar
	goto j
k:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(e == I) != 0 {
		goto J
	}
K:
	ax = m.G1
	if ax != 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	J = ay
M:
	r = J
	goto l
J:
	m.StepsLeft = b - 1
	Fn4606(m, c, h)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = f
		l = h
		n = g
		o = 0
		goto a
	}
	goto K
L:
	J = h
	goto M
m:
	m.StepsLeft = b - 1
	Fn4607(m, c, r)
	a = m.M
	b = m.StepsLeft
	K = 1
	aA = m.G1
	if aA == K {
		k = f
		l = r
		n = g
		o = K
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+240))))
	s = L & 16384
	d = L
	goto p
q:
	if s != 0 {
		Q = s
		R = g
		goto v
	}
	N = c + 92
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	A = int32(uint32(aD) >> 1)
	*(*int32)(unsafe.Add(a, uint32(N))) = A
	O = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		C = A
		i = d
		j = O
		goto b
	}
	t = A
	u = O
	goto r
s:
	m.StepsLeft = b - 1
	Fn4479(m, c, t, 16932225, 697)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		k = t
		l = d
		n = u
		o = 2
		goto a
	}
	goto t
u:
	P = c + 240
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	C = P
	i = aH
	j = u
	goto b
w:
	v = c + 96
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if B != 0 {
		Y = v
		Z = d
		aa = B
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 2
	S = v
	T = B
	goto x
y:
	w = C
	W = j
	goto z
A:
	X = aJ
	goto B
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	goto D
N:
	m.StepsLeft = b - 1
	Fn4479(m, c, w, 16932243, 15478)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		k = w
		l = i
		n = j
		o = 3
		goto a
	}
	goto O
E:
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn2289(m, 16832651, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		k = Y
		l = Z
		n = aa
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, z, A, B, C, D, c, E, F, G, H, I, J, K, L, N int32
	var O, P, h, f, n, o, p, q, g, i, j, k, s, Q, R, S int32
	var T, U, V, W, t, X, Y, l, Z, u, aa, ab, b, ac, v, w int32
	var ad, x, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var y, ap, aq, ar, as, at, au, av, aw int64
	r = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	h = l0
	f = l1
	n = l2
	o = l3
	p = l4
	q = l5
	g = l6
	i = l7
	j = l8
	k = l9
	s = r
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	t = r
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	l = s
f:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(t == u) != 0 {
		goto g
	}
	b = l
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 44
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = E
	f = F
	n = G
	o = H
	p = I
	q = J
	g = K
	i = L
	j = N
	k = O
	s = P
	goto b
j:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 44
	m.StepsLeft = e
	return 0
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	t = W
	goto d
e:
	Y = *(*int32)(unsafe.Add(a, uint32(h+204)))
	l = Y
	goto f
g:
	m.StepsLeft = e - 1
	aa = Fn4142(m, l, 32, 92)
	a = m.M
	e = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto j
	}
	b = aa
	goto h
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = y
	*(*int64)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aq
	*(*uint8)(unsafe.Add(a, uint32(b+40))) = uint8(base.B2i32(n == 150))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = p
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	v = h + 208
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	x = ad & 32767
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x | ae<<15
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+84))) = aw
	if f != 0 {
		goto k
	}
l:
	m.StepsLeft = e
	return b
k:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = af&-32768 | x
	goto l
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, a3, o int32
	var h, n, D, ag, ah, E, F, a4, a5, a6, a7, a8, a9, ba, G, bb int32
	var bc, ai, H, d, bd, I, aj, J, K, be, ak, bf, L, N, bg, al int32
	var am, i, O, P, bh, bi, an, bj, ao, bk, Q, R, p, q, S, bl int32
	var bm, s, T, t, U, V, W, u, ap, v, w, x, y, aq, ar, bn int32
	var k, bo, bp, bq, br, bs, e, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var c, r, X, z, Y, as, at, au, Z, bC, bD, bE, bF, bG, bH, bI int32
	var aa, bJ, bK, av, bL, bM, bN, aw, ax, bO, bP, A, B, ab, ac, bQ int32
	var ay, bR, bS, az, bT, aA, bU, bV, aB, bW, bX, bY, C, ad, ae, af int32
	var bZ, b0, aC, b1, aD, b2, aE, aF, aG, aH, aI, b3, b4, b5, b6, b7 int32
	var b8, f, b9, ca, cb, aJ, cc, cd, ce, aK, aL, aM, aN, aO, aP, aQ int32
	var cf, cg, ch, ci, cj, ck, j, cl, cm, cn int32
	l = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	o = l0
	h = l1
	n = l2
	D = l
	ag = l
	ah = l
	E = l
	F = l
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	G = l
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	H = ag
	d = ah
n:
	bd = m.G1
	if bd|H == 0 {
		goto o
	}
	J = h
	K = H
p:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(G == ak) != 0 {
		goto q
	}
r:
	L = J
	N = K
b:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	i = L
	O = N
	P = E
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	Q = n
	R = D
	p = O
	q = P
	S = F
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	aq = p
	ar = S
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(G == 1) != 0 {
		goto y
	}
c:
	cd = m.G1
	if cd == 0 {
		goto z
	}
d:
	ce = m.G1
	if ce == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	o = aW
	h = aX
	n = aY
	D = a3
	ag = aZ
	ah = a0
	E = a1
	F = a2
	goto j
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aQ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aM
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = b
	return
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = ba
	goto l
m:
	bc = m.G0
	ai = bc - 32
	m.G0 = ai
	H = base.B2i32(h == 146)
	d = ai
	goto n
o:
	I = base.B2i32(uint32(h) < 175)
	if uint32(h) < 175 {
		L = h
		N = I
		goto b
	}
	aj = base.B2i32(h&14 != 8)
	if h&14 != 8 {
		L = aj
		N = I
		goto b
	}
	J = aj
	K = I
	goto p
q:
	m.StepsLeft = b - 1
	Fn4493(m, o, n, 16826950)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aK = J
		aL = n
		aM = D
		aN = K
		aO = E
		aP = F
		aQ = 0
		goto e
	}
	goto r
s:
	al = o + 160
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am
	O = al
	P = base.B2i32(am == 0)
	goto t
u:
	if P != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	ao = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Q = an
	R = ao
	p = bk
	q = bi
	S = base.B2i32(ao == an)
	goto v
w:
	if S == 0 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if p != q {
		x = p
		y = s
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 0 {
		v = T
		w = t
		goto a
	}
	if T != t {
		v = T
		w = t
		goto a
	}
	U = s + 1
	V = 16847886
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if u == 0 {
		v = W
		w = u
		goto a
	}
	ap = 1
	if W == u {
		U = U + ap
		V = V + ap
		goto D
	}
	v = W
	w = u
a:
	if w-v == 0 {
		goto c
	}
	x = q
	y = s
f:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = y
	*(*int32)(unsafe.Add(a, uint32(d+16))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16847885
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aq = x
	ar = y
	goto x
C:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	x = p
	y = bm
	goto f
y:
	k = 0
	bo = m.G1
	if bo == 2 {
		goto E
	}
	c = o
	r = k
	X = 16805242
	z = d
	Y = k
	as = k
	at = k
	au = k
	Z = k
F:
	bC = m.G1
	if bC == 2 {
		goto G
	}
	aa = k
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	A = r
	B = as
	ab = at
	ac = au
J:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(aa == ay) != 0 {
		goto K
	}
	az = A
L:
	bT = m.G1
	if bT == 0 {
		goto M
	}
	C = c
	ad = az
	ae = Y
	af = Z
N:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(aa == 1) != 0 {
		goto O
	}
	aD = C
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
g:
	aJ = 1
	cc = m.G1
	if cc == aJ {
		aK = i
		aL = Q
		aM = R
		aN = aq
		aO = q
		aP = ar
		aQ = aJ
		goto e
	}
	goto c
E:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 36
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bt
	r = bB
	X = bu
	z = bv
	Y = bw
	as = bx
	at = by
	au = bz
	Z = bA
	goto F
h:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aI
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aH
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 36
	goto g
G:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aa = bI
	goto H
I:
	bK = m.G0
	av = bK - 16
	m.G0 = av
	if r != 0 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aw = bM - bN
	ax = c + 144
S:
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+180)))
	A = bP
	B = av
	ab = aw
	ac = bO
	goto J
R:
	bL = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aw = bL
	ax = r + 8
	goto S
K:
	m.StepsLeft = b - 1
	bR = Fn3306(m, A)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aE = c
		aF = A
		aG = Y
		aH = Z
		aI = 0
		goto h
	}
	az = bR
	goto L
M:
	aA = c + 240
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bV = bU | 4096
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	aB = c + 260
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	bX = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bY = *(*int32)(unsafe.Add(a, uint32(c+156)))
	C = bY
	ad = aB
	ae = bW
	af = bX
	goto N
O:
	m.StepsLeft = b - 1
	b0 = Fn2268(m, ae, af, ac, ab, C, X, z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b1 = m.G1
	if b1 == aC {
		aE = C
		aF = ad
		aG = ae
		aH = af
		aI = aC
		goto h
	}
	aD = b0
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD
	m.G0 = B + 16
	goto g
z:
	m.StepsLeft = b - 1
	Fn2888(m, i)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	m.G0 = d + 32
	goto B
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, G, H, I, J, K, c, L, N, O, P, Q, R, S, T, d int32
	var h, k, l, s, t, u, v, U, V, W, X, Y, Z, aa, w, ab int32
	var ac, x, ad, ae, af, ag, ah, ai, n, p, i, o, q, aj, y, ak int32
	var al, b, am, z, A, B, C, an, r, ao, D, E, ap, aq, ar, as int32
	var at, au, av, e, aw, ax, ay int32
	var F, az, aA, j int64
	g = 0
	G = m.G1
	if G == 2 {
		goto a
	}
	d = l0
	h = l1
	k = l2
	l = l3
	s = g
	t = g
	u = g
	v = g
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	w = g
d:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto e
	}
	x = base.B2i32(0 < k)
f:
	if ab|x|l != 0 {
		goto g
	}
	E = h
h:
	ap = m.G1
	if ap == 0 {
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
	d = L
	h = N
	k = O
	l = P
	s = T
	t = Q
	u = R
	v = S
	goto b
j:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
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
	w = aa
	goto d
e:
	x = g
	goto f
g:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	n = h
	p = s
	i = t
	o = u
	q = v
l:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(w == y) != 0 {
		goto m
	}
	b = n
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	r = b
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
s:
	E = r
	goto h
k:
	if h != 0 {
		r = h
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+48)))
	af = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+144)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+204)))
	n = ai
	p = af
	i = ah
	o = ag
	q = ae
	goto l
m:
	m.StepsLeft = f - 1
	ak = Fn4142(m, n, 71, 68)
	a = m.M
	f = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto j
	}
	b = ak
	goto n
o:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int64)(unsafe.Add(a, uint32(b+12))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18176
	z = b + 12
	az = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(z))) = az
	A = b + 4
	aA = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(A))) = aA
	B = d + 208
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an&32767 | i<<15
	*(*int32)(unsafe.Add(a, uint32(b+20))) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = j
	*(*int64)(unsafe.Add(a, uint32(b+32))) = j
	*(*int64)(unsafe.Add(a, uint32(b+40))) = j
	*(*int64)(unsafe.Add(a, uint32(b+48))) = j
	*(*int64)(unsafe.Add(a, uint32(b+56))) = j
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p - o
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q - o
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	goto p
r:
	if l != 0 {
		goto t
	}
	D = k
u:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = D
	goto s
t:
	D = 1
	goto u
i:
	m.StepsLeft = f
	return E
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aj, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, g int32
	var p, k, d, i, q, S, T, aw, ax, ay, az, aA, aB, aC, r, aD int32
	var aE, U, aF, c, s, aG, t, aH, y, l, aI, z, V, aJ, aK, A int32
	var W, aL, aM, B, X, aN, aO, Y, u, C, D, Z, aP, aQ, h, v int32
	var E, aR, aa, aS, ab, F, aT, w, aU, aV, ac, aW, aX, aY, ad, ae int32
	var af, aZ, a0, j, x, n, G, H, a1, ag, I, a2, a3, a4, J, a5 int32
	var a6, ah, K, ai, a7, a8, L, N, O, P, Q, R, a9, ba, bb, bc int32
	var bd, be, f, bf, bg, bh int32
	o = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	g = l0
	p = l1
	k = l2
	d = l3
	i = l4
	q = o
	S = o
	T = o
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	r = o
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	c = S
	s = T
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	v = p
	E = s
l:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(r == aa) != 0 {
		goto m
	}
n:
	ab = v
	F = E
o:
	aT = m.G1
	if aT != 0 {
		goto p
	}
	w = base.B2i32(1 < uint32(d))
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		goto c
	}
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	j = g
	x = w
	n = k
	G = q
	H = F
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	I = G
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	J = n
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	ah = j
D:
	K = ah
	ai = J
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
c:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = ao
	p = ap
	k = aq
	d = ar
	i = as
	q = av
	S = at
	T = au
	goto f
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = R
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto h
i:
	aE = m.G0
	U = aE - 32
	m.G0 = U
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g+241))))
	c = U
	s = base.B2i32(aF&1 == 0)
	goto j
k:
	if s != 0 {
		ab = p
		F = s
		goto o
	}
	t = 0
	aH = m.G0
	y = aH - 16
	if 174 < uint32(i) {
		goto I
	}
	l = i
J:
	if l == 0 {
		h = t
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(aI) <= uint32(l) {
		h = t
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	V = z + 20
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if aJ&1 == 0 {
		goto K
	}
	A = V
L:
	W = int32(uint32(l) >> 9)
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aL) <= uint32(W) {
		u = t
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = *(*int32)(unsafe.Add(a, uint32(aM+W<<2)))
	if B == 0 {
		u = t
		goto d
	}
	X = B + 20
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if aN&1 != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aO
N:
	u = Y + l&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y + 12
	C = 0
	if u == C {
		h = C
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if D == 0 {
		h = C
		goto a
	}
	Z = D + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if aP&32 == 0 {
		h = Z
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aQ
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	v = c + 16
	E = h
	goto l
I:
	l = int32(uint32(i) >> 4)
	goto J
K:
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	A = aK
	goto L
M:
	Y = X
	goto N
m:
	m.StepsLeft = b - 1
	Fn4478(m, g, 16961906, v)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		L = g
		N = v
		O = k
		P = q
		Q = E
		R = 0
		goto b
	}
	goto n
p:
	w = ab
	goto q
r:
	if w != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto s
t:
	m.StepsLeft = b - 1
	Fn4617(m, g, 16932552, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aW = m.G1
	if aW == ac {
		L = g
		N = w
		O = k
		P = q
		Q = F
		R = ac
		goto b
	}
	goto u
w:
	ad = d + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = d + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	j = ae
	x = ad
	n = a0
	G = base.B2i32(ae != aZ)
	H = af
	goto x
y:
	if G != 0 {
		K = j
		ai = n
		goto E
	}
	ag = j << 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ag
	I = ag
	goto z
A:
	m.StepsLeft = b - 1
	a3 = Fn2886(m, n, I, 4, j)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		L = j
		N = x
		O = n
		P = I
		Q = H
		R = 2
		goto b
	}
	J = a3
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = a6
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(ai+K<<2))) = i
	goto c
G:
	m.G0 = c + 32
	goto H
}
func Fn4621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, as, at, au, av, aw, r, ax, ay, az, aA, d, C, e, D, aB int32
	var aC, aD, aE, aF, aG, aH, f, aI, aJ, g, aK, U, aL, aM, E, aN int32
	var aO, h, V, aP, W, aQ, aR, aS, o, aT, s, aU, aV, aW, aX, aY int32
	var t, aZ, a0, a1, a2, u, F, G, X, a3, a4, a5, a6, a7, a8, a9 int32
	var Y, ba, bb, bc, H, I, bd, Z, be, bf, aa, bg, bh, bi, bj, bk int32
	var bl, bm, v, bn, bo, bp, ab, bq, J, br, w, K, bs, L, bt, bu int32
	var bv, bw, bx, N, by, bz, bA, p, ac, ad, bB, bC, bD, bE, bF, bG int32
	var bH, O, bI, bJ, bK, bL, x, y, P, bM, ae, bN, bO, q, bP, bQ int32
	var bR, af, ag, bS, bT, ah, bU, bV, ai, aj, bW, bX, bY, bZ, b0, b1 int32
	var Q, b2, b3, b4, ak, b5, al, am, z, b6, b7, A, b8, b9, ca, c int32
	var cb, an, ao, cc, ap, cd, R, S, ce, cf, cg, aq, ch, i, j, k int32
	var l, n, ci, cj, ck, cl, cm, cn, B, co, cp, cq int32
	var ar, cr, cs int64
	_ = bT
	T = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	d = l0
	C = l1
	e = l2
	D = T
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	f = T
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	g = C
j:
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(f == U) != 0 {
		goto k
	}
	E = D
l:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto m
	}
	h = base.B2i32(E != 3)
n:
	if h != 0 {
		goto o
	}
	V = 1
p:
	if V != 0 {
		goto q
	}
	w = g
	K = h
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 3) != 0 {
		goto s
	}
	al = K
t:
	am = w
	z = al
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	A = am
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 4) != 0 {
		goto x
	}
	c = A
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	R = d
	S = e
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto B
	}
	aq = S
C:
	ch = m.G1
	if ch == 0 {
		goto D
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
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = ax
	C = aA
	e = ay
	D = az
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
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
	f = aH
	goto h
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(C+24)))
	g = aJ
	goto j
k:
	m.StepsLeft = b - 1
	aL = Fn4632(m, g)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = d
		j = g
		k = e
		l = D
		n = 0
		goto a
	}
	E = aL
	goto l
m:
	h = E
	goto n
o:
	V = aN
	goto p
q:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	o = g
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	J = h
J:
	br = m.G1
	if br == 0 {
		am = o
		z = J
		goto u
	}
	w = o
	K = J
	goto r
E:
	m.StepsLeft = b - 1
	Fn4493(m, d, e, 16834524)
	a = m.M
	b = m.StepsLeft
	W = 1
	aQ = m.G1
	if aQ == W {
		i = d
		j = g
		k = e
		l = h
		n = W
		goto a
	}
	goto F
G:
	aS = *(*int32)(unsafe.Add(a, uint32(d+156)))
	o = aS
	goto H
I:
	s = 0
	aU = m.G1
	if aU == 2 {
		goto K
	}
	u = s
	F = s
	G = o
	X = s
L:
	a3 = m.G1
	if a3 == 2 {
		goto M
	}
	Y = s
N:
	ba = m.G1
	if ba == 0 {
		goto O
	}
	H = G
	I = X
P:
	bd = m.G1
	Z = 0
	if base.B2i32(bd == Z)|base.B2i32(Y == Z) != 0 {
		goto Q
	}
	aa = u
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = m.G1
	if bq == 1 {
		i = d
		j = o
		k = e
		l = h
		n = 2
		goto a
	}
	J = ab
	goto J
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aZ
	F = a0
	G = a1
	X = a2
	goto L
T:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	ab = 0
	goto b
M:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Y = a9
	goto N
O:
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	bc = Fn1839(m, G)
	a = m.M
	b = m.StepsLeft
	H = bc
	I = bb
	goto P
Q:
	m.StepsLeft = b - 1
	be = Fn5826(m, I, u, F, H)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto T
	}
	aa = be
	goto R
S:
	ab = aa
	goto b
s:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto U
	}
	p = w
	ac = L
	ad = L
V:
	bB = m.G1
	if bB == 2 {
		goto W
	}
	O = L
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	x = p
	y = ac
	P = ad
Z:
	bM = m.G1
	ae = 0
	if base.B2i32(bM == ae)|base.B2i32(O == ae) != 0 {
		goto aa
	}
	q = x
ab:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto ac
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	af = bR & 48
ad:
	if af != 0 {
		goto ae
	}
	ag = 1
af:
	if ag != 0 {
		goto ag
	}
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		i = d
		j = w
		k = e
		l = K
		n = 3
		goto a
	}
	al = ak
	goto t
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = by
	ac = bA
	ad = bz
	goto V
d:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aj
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	ak = 0
	goto c
W:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	O = bH
	goto X
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bK = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	x = bL
	y = bJ
	P = bK
	goto Z
aa:
	m.StepsLeft = b - 1
	bN = Fn5956(m, y, P, x)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ai = x
		aj = 0
		goto d
	}
	q = bN
	goto ab
ac:
	af = y
	goto ad
ae:
	ag = bP
	goto af
ag:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(O == 1) != 0 {
		goto aj
	}
ak:
	goto ah
aj:
	m.StepsLeft = b - 1
	bT = Fn5815(m, q)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bU = m.G1
	if bU == ah {
		ai = q
		aj = ah
		goto d
	}
	goto ak
ai:
	ak = q
	goto c
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+204)))
	A = b7
	goto w
x:
	m.StepsLeft = b - 1
	b9 = Fn4142(m, A, 101, 28)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		i = d
		j = A
		k = e
		l = z
		n = 4
		goto a
	}
	c = b9
	goto y
z:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ar
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25856
	cr = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = cs
	an = d + 208
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + 1
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = cc << 15
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap | cd&32767
	R = c + 24
	S = ap
	goto A
B:
	m.StepsLeft = b - 1
	cf = Fn4476(m, c, z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = R
		j = c
		k = S
		l = z
		n = 5
		goto a
	}
	aq = cf
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(R))) = aq
	m.StepsLeft = b
	return c
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aD, aE, aF, aG, aH, d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, C, D, o, E, U, V, W, X, aR, aS, aT, aU, aV, aW, aX int32
	var p, aY, aZ, Y, q, Z, aa, ab, a0, a1, F, a2, ac, G, H, j int32
	var k, a3, a4, a5, r, a6, ad, I, a7, ae, a8, a9, ba, s, bb, bc int32
	var bd, be, bf, bg, af, bh, bi, t, J, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ag, br, bs, ah, bt, bu, bv, bw, bx, by, bz, ai, bA, bB, bC int32
	var aj, ak, bD, l, bE, bF, bG, al, am, bH, an, ao, ap, K, aq, bI int32
	var u, bJ, L, bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, n, i, v, w, x, y, N, ar, bX, bY, bZ, b0, b1, b2, b3 int32
	var O, b4, b5, z, as, b6, b7, b8, at, b9, A, au, av, ca, aw, ax int32
	var cb, cc, P, cd, B, ce, cf, ay, cg, az, ch, aA, aB, ci, cj, ck int32
	var cl, cm, cn, g, co, cp, cq, Q, cr, aC, cs, R, S, T, ct, cu int32
	var cv, cw, cx, cy, e, cz, cA, cB int32
	h = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	c = l0
	C = l1
	D = l2
	o = l3
	E = l4
	U = h
	V = h
	W = h
	X = h
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	p = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	ac = h
	G = U
	H = V
	j = W
	k = X
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	r = H
m:
	a6 = m.G1
	if r != 0 {
		goto n
	}
	ad = 1
o:
	I = 0
	a7 = m.G1
	if base.B2i32(a7 == I)|base.B2i32(p == I) != 0 {
		goto p
	}
	ae = I
q:
	if ae != 0 {
		goto r
	}
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	s = r
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	l = c
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	an = l
	ao = s
y:
	ap = an
	K = ao
z:
	if o != 2 {
		goto A
	}
	aq = 0
B:
	bI = m.G1
	if bI != 0 {
		goto C
	}
	u = aq
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	aC = u
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 36
	aH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = aI
	C = aJ
	D = aK
	o = aL
	E = aM
	U = aQ
	V = aN
	W = aO
	X = aP
	goto g
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = T
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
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
	p = aX
	goto i
j:
	aZ = m.G0
	Y = 16
	q = aZ - Y
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	aa = c + 20
	ab = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+Y))))
	if a0&1 == ab {
		goto H
	}
	F = aa
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	ac = base.B2i32(a2&8 == 0)
	G = Z
	H = ab
	j = q
	k = F
	goto k
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = a1
	goto I
l:
	if ac != 0 {
		ap = c
		K = H
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	r = a5 & 64
	goto m
n:
	ad = a6
	goto o
p:
	ae = ad
	goto q
r:
	m.StepsLeft = b - 1
	Fn4681(m, c, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		R = c
		S = r
		T = 0
		goto a
	}
	goto s
t:
	ba = *(*int32)(unsafe.Add(a, _consts[97]))
	s = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	t = c
	J = s
K:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto L
	}
	ag = 0
M:
	if base.B2i32(bj == 0)|base.B2i32(ag == 0) != 0 {
		goto N
	}
	ah = t
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bD = m.G1
	if bD == ak {
		R = c
		S = s
		T = ak
		goto a
	}
	l = aj
	goto w
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = bh
	J = bi
	goto K
Q:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	aj = 0
	goto c
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ag = bq
	goto M
N:
	m.StepsLeft = b - 1
	br = Fn6759(m, t, J, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto Q
	}
	ah = br
	goto O
P:
	aj = ah
	goto c
x:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bF&32 != 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+20)))
	al = bG
S:
	am = al + 4
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bH
	goto y
R:
	al = l + 12
	goto S
A:
	aq = o
	goto B
C:
	u = ap
	goto D
E:
	L = 0
	bK = m.G1
	if bK == 2 {
		goto T
	}
	n = G
	i = k
	v = C
	w = D
	x = E
	y = u
	N = K
	ar = L
U:
	bX = m.G1
	if bX == 2 {
		goto V
	}
	O = L
W:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto X
	}
	z = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 3 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+20)))
	z = b8
	goto Y
b:
	cr = m.G1
	if cr == 1 {
		R = u
		S = K
		T = 2
		goto a
	}
	aC = Q
	goto F
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	n = bP
	i = bQ
	v = bR
	w = bS
	x = bT
	y = bU
	N = bV
	ar = bW
	goto U
d:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	Q = 0
	goto b
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	O = b3
	goto W
X:
	A = ar
	au = L
aa:
	if au != 0 {
		goto ab
	}
	av = 1
ac:
	if av != 0 {
		goto ad
	}
	B = n
ae:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(O == 1) != 0 {
		goto af
	}
	az = B
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	A = at
	au = base.B2i32(b9&1 == 0)
	goto aa
ai:
	at = 10
	goto e
Z:
	if as == 2 {
		goto ai
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	at = b6
	goto e
ab:
	av = b4
	goto ac
ad:
	ca = m.G1
	aw = 0
	if base.B2i32(ca == aw)|base.B2i32(O == aw) != 0 {
		goto aj
	}
	P = n
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	B = P
	goto ae
aj:
	ax = 0
	m.StepsLeft = b - 1
	cb = Fn7113(m, n, i, A, v, w, x, y, ax)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aA = n
		aB = ax
		goto d
	}
	P = cb
	goto ak
al:
	Q = P
	goto b
af:
	m.StepsLeft = b - 1
	cf = Fn7114(m, B, i, A, v, w, x, y, N)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aA = B
		aB = ay
		goto d
	}
	az = cf
	goto ag
ah:
	Q = az
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 8
	m.G0 = j + 16
	m.StepsLeft = b
	return aC
}
func Fn4796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, e, N, aj, O, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, aV, n, o, f, aW, ak, P, aX int32
	var aY, aZ, a0, a1, p, a2, a3, a4, a5, q, h, Q, R, a6, a7, a8 int32
	var a9, ba, bb, bc, i, bd, al, be, bf, d, bg, bh, S, j, bi, bj int32
	var bk, r, bl, am, bm, bn, k, bo, bp, bq, T, br, an, bs, bt, bu int32
	var bv, s, t, u, v, bw, bx, by, bz, bA, bB, w, bC, bD, bE, ao int32
	var bF, x, bG, U, y, c, bH, bI, ap, bJ, bK, z, bL, aq, bM, V int32
	var bN, ar, as, bO, bP, A, bQ, bR, at, bS, B, bT, C, bU, au, D int32
	var bV, bW, bX, bY, bZ, b0, W, b1, b2, b3, E, X, Y, b4, b5, b6 int32
	var b7, b8, b9, ca, Z, cb, av, cc, cd, aa, ce, aw, cf, cg, ax, ay int32
	var ch, ci, cj, ck, cl, cm, ab, cn, co, cp, cq, cr, ac, cs, ct, F int32
	var cu, cv, cw, cx, cy, cz, ad, cA, cB, cC, G, ae, af, cD, cE, cF int32
	var cG, cH, cI, cJ, ag, cK, az, cL, cM, ah, cN, aA, cO, cP, aB, aC int32
	var cQ, cR, cS, cT, cU, cV, ai, cW, cX, cY, cZ, c0, aD, c1, c2, H int32
	var I, J, c3, c4, c5, c6, c7, c8, K, c9, da, db int32
	L = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	e = l0
	N = l1
	aj = L
	O = L
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	g = L
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	o = N
	f = aj
m:
	aW = m.G1
	ak = 0
	if base.B2i32(aW == ak)|base.B2i32(g == ak) != 0 {
		goto n
	}
	x = o
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	y = x
	c = O
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	A = y
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	B = A
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	D = B
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	ac = D
c:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	F = ac
B:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aD = F
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aJ
	N = aM
	aj = aK
	O = aL
	goto i
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto k
l:
	aV = m.G0
	n = aV - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	o = n + 12
	f = n
	goto m
n:
	P = 0
	aX = m.G1
	if aX == 2 {
		goto H
	}
	q = e
	h = o
	Q = P
	R = P
I:
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	i = P
K:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(i == al) != 0 {
		goto L
	}
	d = Q
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	S = h
	j = R
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	r = S
Q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 1) != 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
	k = r
U:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	T = j
W:
	br = m.G1
	if T != 0 {
		goto X
	}
	an = 1
Y:
	if an == 0 {
		goto d
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
d:
	bv = m.G1
	if bv == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		H = o
		I = O
		J = 0
		goto a
	}
	x = ao
	goto o
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = a2
	h = a5
	Q = a3
	R = a4
	goto I
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	ao = 0
	goto e
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	i = bc
	goto K
L:
	m.StepsLeft = b - 1
	be = Fn6230(m, h)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = h
		t = Q
		u = R
		v = 0
		goto b
	}
	d = be
	goto M
N:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	S = bh
	j = base.B2i32(d == 0)
	goto O
P:
	if j != 0 {
		k = S
		goto U
	}
	m.StepsLeft = b - 1
	bj = Fn6227(m, d)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bk = Fn2286(m, d)
	a = m.M
	b = m.StepsLeft
	r = bk
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4437(m, 16810271, q, r)
	a = m.M
	b = m.StepsLeft
	am = 1
	bm = m.G1
	if bm == am {
		s = r
		t = d
		u = j
		v = am
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	bp = Fn6240(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		s = k
		t = d
		u = j
		v = 2
		goto b
	}
	T = bp
	goto W
X:
	an = br
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4437(m, 16810271, q, k)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		s = k
		t = d
		u = T
		v = 3
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ao = d
	goto e
p:
	if x == 4049 {
		goto ad
	}
	U = x
ae:
	y = base.B2i32(U == 0)
	c = U
	goto q
ad:
	U = 153
	goto ae
r:
	if y != 0 {
		ac = y
		goto c
	}
	if c != 153 {
		goto af
	}
ag:
	ap = e + 20
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bJ&1 == 0 {
		goto ah
	}
	z = ap
ai:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL == 3 {
		goto aj
	}
	ar = z
ak:
	as = 8
	bO = *(*int32)(unsafe.Add(a, uint32(ar+as)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bP
	A = f + as
	goto s
af:
	bI = base.B2i32(uint32(c-4048) <= 4294967151)
	if uint32(c-4048) <= 4294967151 {
		ac = bI
		goto c
	}
	goto ag
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	z = bK
	goto ai
aj:
	aq = z
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bM+20)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bN == 3 {
		aq = V
		goto al
	}
	ar = V
	goto ak
t:
	m.StepsLeft = b - 1
	bR = Fn4802(m, A, c, 0)
	a = m.M
	b = m.StepsLeft
	at = 1
	bS = m.G1
	if bS == at {
		H = A
		I = c
		J = at
		goto a
	}
	B = bR
	goto u
v:
	if B != 0 {
		aD = B
		goto F
	}
	if c == 153 {
		goto am
	}
	C = c
an:
	if C&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	bU = Fn6218(m, C)
	a = m.M
	b = m.StepsLeft
	au = bU
ap:
	D = au
	goto w
am:
	C = 4049
	goto an
ao:
	au = C<<8 | 14
	goto ap
x:
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	E = 16810134
	X = e
	Y = D
ar:
	b4 = m.G1
	if b4 == 2 {
		goto as
	}
	Z = 0
at:
	cb = m.G1
	av = 0
	if base.B2i32(cb == av)|base.B2i32(Z == av) != 0 {
		goto au
	}
	aa = E
av:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(Z == 1) != 0 {
		goto aw
	}
ax:
	cg = m.G1
	if cg == 0 {
		goto ay
	}
az:
	cq = m.G1
	if cq == 1 {
		H = D
		I = c
		J = 2
		goto a
	}
	goto y
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	E = b1
	X = b2
	Y = b3
	goto ar
f:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	goto az
as:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	Z = ca
	goto at
au:
	m.StepsLeft = b - 1
	cc = Fn5812(m, E)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ax = E
		ay = 0
		goto f
	}
	aa = cc
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2397(m, aa, X, Y)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cf = m.G1
	if cf == aw {
		ax = aa
		ay = aw
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = ct
	goto B
C:
	cv = m.G1
	if cv == 2 {
		goto aA
	}
	G = 16816797
	ae = e
	af = F
aB:
	cD = m.G1
	if cD == 2 {
		goto aC
	}
	ag = 0
aD:
	cK = m.G1
	az = 0
	if base.B2i32(cK == az)|base.B2i32(ag == az) != 0 {
		goto aE
	}
	ah = G
aF:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ag == 1) != 0 {
		goto aG
	}
aH:
	cP = m.G1
	if cP == 0 {
		goto aI
	}
aJ:
	cZ = m.G1
	if cZ == 1 {
		H = F
		I = c
		J = 3
		goto a
	}
	goto D
aA:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	G = cA
	ae = cB
	af = cC
	goto aB
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aC
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto aJ
aC:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ag = cJ
	goto aD
aE:
	m.StepsLeft = b - 1
	cL = Fn5812(m, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aB = G
		aC = 0
		goto g
	}
	ah = cL
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2397(m, ah, ae, af)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cO = m.G1
	if cO == aA {
		aB = ah
		aC = aA
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.G0 = f + 16
	m.StepsLeft = b
	return c2
}
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bv, bw, bx, by, bz, j, bA, bB, bC, bD, bE, bF, v, ay, e int32
	var L, az, aA, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, w, bP, aB int32
	var aC, aD, g, d, N, O, bQ, aE, P, bR, bS, bT, bU, bV, Q, bW int32
	var bX, bY, c, aF, aG, bZ, b0, b1, b2, b3, b4, b5, x, b6, b7, aH int32
	var y, n, b8, z, b9, R, ca, aI, cb, S, T, cc, aJ, cd, ce, A int32
	var cf, B, cg, ch, aK, ci, aL, C, U, cj, V, aM, ck, cl, W, cm int32
	var cn, co, X, Y, Z, cp, cq, cr, cs, ct, cu, aa, cv, cw, cx, aN int32
	var cy, D, cz, cA, aO, cB, f, cC, cD, aP, cE, aQ, ab, cF, cG, cH int32
	var cI, cJ, ac, cK, cL, cM, h, ad, ae, cN, cO, cP, cQ, cR, cS, cT int32
	var af, cU, aR, cV, cW, i, cX, ag, cY, ah, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, E, a0, cZ, ai, c0, c1, a1, c2, c3, a2, a3, a4, a5, c4 int32
	var c5, c6, c7, c8, c9, aj, da, db, dc, a6, dd, o, de, F, df, a7 int32
	var ak, al, G, a8, a9, ba, bb, bc, am, bd, be, an, bf, bg, ao, bh int32
	var bi, dg, H, dh, di, ap, aq, dj, bj, dk, p, I, dl, bk, dm, ar int32
	var dn, do, dp, dq, dr, bl, ds, dt, bm, as, du, dv, dw, dx, dy, dz int32
	var dA, bn, dB, dC, at, dD, bo, dE, dF, J, dG, bp, dH, dI, au, av int32
	var dJ, dK, dL, dM, dN, dO, bq, dP, dQ, dR, br, dS, aw, dT, K, dU int32
	var ax, dV, dW, dX, bs, bt, dY, q, r, s, t, dZ, d0, d1, d2, d3 int32
	var d4, l, d5, d6, d7 int32
	var bu int64
	u = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	v = l0
	ay = l1
	e = l2
	L = u
	az = u
	aA = u
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	k = u
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	g = v
	d = ay
	N = az
	O = aA
q:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(k == aE) != 0 {
		goto r
	}
	D = L
s:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	f = D
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
w:
	cD = m.G1
	if g != 0 {
		goto x
	}
	aP = 1
y:
	if aP != 0 {
		goto z
	}
	F = g
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	ap = F
	aq = e
d:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	p = ap
	I = aq
D:
	dl = m.G1
	if p != 0 {
		goto E
	}
	bk = 1
F:
	if bk != 0 {
		goto G
	}
	K = p
H:
	dU = m.G1
	if dU != 0 {
		goto I
	}
	ax = d + 16
J:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	bs = K
L:
	bt = bs
M:
	dY = m.G1
	if dY == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bA
	ay = bF
	e = bB
	L = bC
	az = bD
	aA = bE
	goto m
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = t
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	m.StepsLeft = b
	return 0
n:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto o
p:
	bO = m.G0
	w = bO - 32
	m.G0 = w
	bP = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	aC = aB + 292
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	g = aD
	d = w
	N = aB
	O = aC
	goto q
r:
	P = 0
	bR = m.G1
	if bR == 2 {
		goto O
	}
	c = e
	aF = P
	aG = P
P:
	bZ = m.G1
	if bZ == 2 {
		goto Q
	}
	x = P
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	y = aF
	n = aG
T:
	b8 = m.G1
	if b8 == 0 {
		goto U
	}
	z = y
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	T = z
X:
	cc = m.G1
	aJ = 0
	if base.B2i32(cc == aJ)|base.B2i32(x == aJ) != 0 {
		goto Y
	}
	A = T
Z:
	cf = m.G1
	if base.B2i32(cf == 0)&base.B2i32(A == 2) != 0 {
		V = c
		aM = A
		goto aa
	}
	B = A
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(x == 1) != 0 {
		goto ac
	}
	aL = c
ad:
	C = aL
	U = B
e:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	V = C
	aM = U
aa:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	W = V
ag:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(x == 2) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		q = g
		r = e
		s = L
		t = 0
		goto a
	}
	D = aN
	goto s
O:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = bW
	aF = bY
	aG = bX
	goto P
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aN = 0
	goto f
Q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	x = b5
	goto R
S:
	b7 = m.G0
	aH = b7 - 16
	m.G0 = aH
	y = base.B2i32(c&255 == 14)
	n = aH
	goto T
U:
	if y != 0 {
		C = c
		U = y
		goto e
	}
	z = base.B2i32(c == 0)
	goto V
W:
	if z != 0 {
		S = z
		goto c
	}
	R = c & 3
	if R != 0 {
		S = R
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 == 20 {
		C = c
		U = R
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aI&31 != 5)
	if aI&31 != 5 {
		S = cb
		goto c
	}
	B = c
	goto ab
c:
	T = S
	goto X
Y:
	m.StepsLeft = b - 1
	cd = Fn4370(m, c, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		X = c
		Y = T
		Z = 0
		goto b
	}
	A = cd
	goto Z
ac:
	m.StepsLeft = b - 1
	ch = Fn6217(m, B)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ci = m.G1
	if ci == aK {
		X = c
		Y = B
		Z = aK
		goto b
	}
	aL = ch
	goto ad
ae:
	m.G0 = n + 16
	aN = C
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	W = cl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2269(m, W, 16845171, n)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		X = W
		Y = aM
		Z = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	cA = Fn6205(m, D)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cB = m.G1
	if cB == aO {
		q = g
		r = e
		s = D
		t = aO
		goto a
	}
	f = cA
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	goto w
x:
	aP = cD
	goto y
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	o = g
al:
	de = m.G1
	if de == 0 {
		goto am
	}
	F = o
	goto A
ak:
	aQ = 2
	ab = 0
	cF = m.G1
	if cF == aQ {
		goto an
	}
	h = aQ
	ad = ab
	ae = ab
ao:
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	af = ab
aq:
	cU = m.G1
	aR = 0
	if base.B2i32(cU == aR)|base.B2i32(af == aR) != 0 {
		goto ar
	}
	i = ae
as:
	cX = m.G1
	if cX == 0 {
		goto at
	}
	ag = ad
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	E = h
	a0 = ag
aw:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	a1 = E
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
g:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		q = g
		r = e
		s = f
		t = 2
		goto a
	}
	o = a6
	goto al
an:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	h = cK
	ad = cL
	ae = cM
	goto ao
i:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a5
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a4
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	a6 = 0
	goto h
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	af = cT
	goto aq
ar:
	m.StepsLeft = b - 1
	cV = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a2 = h
		a3 = ad
		a4 = ae
		a5 = 0
		goto i
	}
	i = cV
	goto as
at:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(i))) = bu
	ag = base.B2i32(h <= 0)
	goto au
av:
	if ag != 0 {
		goto g
	}
	ah = 2
	aS = 3
	aT = int32(uint32(h) >> (uint(aS) % 32))
	aU = aT | int32(uint32(int32(uint32(h)>>(uint(ah)%32))|h|aT)>>(uint(ah)%32))
	aV = 4
	aW = aU | int32(uint32(aU)>>(uint(aV)%32))
	aX = aW | int32(uint32(aW)>>8)
	aY = int32(uint32(aX) >> 16)
	aZ = (aX|aY)<<(uint(ah)%32) + aV
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	E = aZ << (uint(aS) % 32)
	a0 = aY
	goto aw
ax:
	ai = 1
	m.StepsLeft = b - 1
	c0 = Fn2751(m, ai, E)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == ai {
		a2 = E
		a3 = a0
		a4 = i
		a5 = ai
		goto i
	}
	a1 = c0
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1
	goto g
aA:
	a6 = i
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	ap = o
	aq = e
	goto d
B:
	a7 = d + 12
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if al <= ak {
		H = ak
		goto j
	}
	if 174 < uint32(f) {
		goto aB
	}
	G = f
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a9 = 2
	ba = a8 + al<<(uint(a9)%32)
	bb = 1
	bc = al - bb
	am = G & bc
	bd = *(*int32)(unsafe.Add(a, uint32(ba+am<<(uint(a9)%32))))
	if G != int32(uint32(bd)>>(uint(bb)%32)) {
		goto aD
	}
	bi = am
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(a8+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dg
	H = 1
j:
	dh = base.B2i32(H == 0)
	if H == 0 {
		ap = dh
		aq = a7
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = di
	goto M
aB:
	G = int32(uint32(f) >> 4)
	goto aC
aD:
	be = am
	an = 1
	bf = bd
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf&1 == 0 {
		H = ak
		goto j
	}
	bg = 1
	ao = (be + an) & bc
	bh = *(*int32)(unsafe.Add(a, uint32(ba+ao<<2)))
	if G != int32(uint32(bh)>>(uint(bg)%32)) {
		be = ao
		an = an + bg
		bf = bh
		goto aF
	}
	bi = ao
	goto aE
C:
	bj = N + 296
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	p = dk
	I = bj
	goto D
E:
	bk = dl
	goto F
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 3) != 0 {
		goto aG
	}
	aw = p
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
aJ:
	K = aw
	goto H
aG:
	ar = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	bm = ar
	as = ar
aL:
	du = m.G1
	if du == 2 {
		goto aM
	}
	bn = ar
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	at = bm
aP:
	dD = m.G1
	bo = 0
	if base.B2i32(dD == bo)|base.B2i32(bn == bo) != 0 {
		goto aQ
	}
	J = as
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		q = p
		r = I
		s = f
		t = 3
		goto a
	}
	aw = br
	goto aH
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = ds
	as = dt
	goto aL
aT:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = at
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = as
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	br = 0
	goto k
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bn = dA
	goto aN
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[98]))
	at = dC
	goto aP
aQ:
	m.StepsLeft = b - 1
	dE = Fn2749(m, at, 24, 18005248)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aT
	}
	J = dE
	goto aR
aS:
	bp = J + 20
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if dH&1 == 0 {
		goto aU
	}
	au = bp
aV:
	av = au + 16
	*(*int32)(unsafe.Add(a, uint32(au+20))) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = av
	br = J
	goto k
aU:
	dI = *(*int32)(unsafe.Add(a, uint32(bp)))
	au = dI
	goto aV
aI:
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	goto aJ
I:
	ax = I
	goto J
K:
	m.StepsLeft = b - 1
	dW = Fn6306(m, K, 2998, ax)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		q = K
		r = ax
		s = f
		t = 4
		goto a
	}
	bs = dW
	goto L
N:
	m.G0 = d + 32
	m.StepsLeft = b
	return bt
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ah, ai, aj, ak, al, h, am, an, ao, ap, i, f, k, z, aq int32
	var ar, as, at, au, av, aw, l, ax, ay, c, az, A, B, C, D, n int32
	var e, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, F, G, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, H, I, o, aT, aU, aV, J, K, aW int32
	var p, aX, aY, aZ, a0, a1, q, a2, a3, a4, d, L, N, a5, a6, a7 int32
	var a8, a9, ba, bb, r, bc, O, P, Q, bd, R, s, g, be, bf, bg int32
	var S, T, bh, bi, t, bj, U, u, bk, V, W, bl, bm, v, bn, bo int32
	var bp, X, w, bq, br, Y, bs, Z, aa, ab, bt, bu, bv, bw, bx, by int32
	var x, bz, bA, bB, ac, bC, bD, ad, bE, bF, bG, bH, ae, af, ag, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ int32
	_ = br
	y = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	i = l0
	f = l1
	k = l2
	z = y
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	l = y
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	n = k
	e = z
i:
	aA = m.G1
	E = 0
	if base.B2i32(aA == E)|base.B2i32(l == E) != 0 {
		goto j
	}
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	J = f
	K = n
m:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = am
	f = an
	k = ao
	z = ap
	goto e
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ag
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = aw
	goto g
h:
	ay = m.G0
	c = ay - 32
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + 72
	A = f + 76
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = c + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	n = c + 8
	e = c
	goto i
j:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto q
	}
	F = 0
r:
	if base.B2i32(aB == 0)|base.B2i32(F == 0) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 1 {
		ae = f
		af = n
		ag = 0
		goto b
	}
	goto k
w:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = G
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	goto v
q:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = aI
	goto r
s:
	G = 0
	m.StepsLeft = b - 1
	Fn2289(m, 16863227, G)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto w
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS == 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto z
	}
A:
	J = f - -64
	K = o
	goto m
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(I+4))) = H
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+320))) = uint8(aV)
	goto A
n:
	p = 0
	aX = m.G1
	if aX == 2 {
		goto B
	}
	d = i
	L = p
	N = p
C:
	a5 = m.G1
	if a5 == 2 {
		goto D
	}
	r = p
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	s = L
	g = N
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	u = s
I:
	bk = m.G1
	V = 0
	if base.B2i32(bk == V)|base.B2i32(r == V) != 0 {
		goto J
	}
	v = u
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	w = d
M:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 1) != 0 {
		goto N
	}
a:
	ac = 1
	bC = m.G1
	if bC == ac {
		ae = J
		af = K
		ag = ac
		goto b
	}
	goto o
B:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = a2
	L = a4
	N = a3
	goto C
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ab
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	goto a
D:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = bb
	goto E
F:
	O = *(*int32)(unsafe.Add(a, uint32(d+28)))
	P = *(*int32)(unsafe.Add(a, uint32(O+180)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&8192 != 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P+12)))
	R = bd
P:
	s = R
	g = O
	goto G
O:
	R = int32(uint32(Q)>>15) & 127
	goto P
H:
	if s == 0 {
		goto Q
	}
	T = g + 160
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bi = bh & 127
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bi)
	t = d + 16
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj | 2
	U = t
R:
	u = U
	goto I
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(d+20)))
	S = bf & (bg ^ -1)
	if S != 0 {
		U = S
		goto R
	}
	goto a
J:
	W = 1
	m.StepsLeft = b - 1
	bl = Fn6286(m, g, W)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == W {
		Z = d
		aa = u
		ab = 0
		goto c
	}
	v = bl
	goto K
L:
	if v == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	X = Fn5556(m, g)
	a = m.M
	b = m.StepsLeft
	if X == 2 {
		goto a
	}
	w = X
	goto M
S:
	bo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bo&(bp^-1)&10 == 0 {
		goto a
	}
	goto T
N:
	m.StepsLeft = b - 1
	br = Fn5557(m, w)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bs = m.G1
	if bs == Y {
		Z = w
		aa = v
		ab = Y
		goto c
	}
	goto a
p:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if ad != 0 {
		goto U
	}
V:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 32
	m.StepsLeft = b
	return bH
U:
	bE = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(bF+320))) = uint8(bG)
	goto V
}
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bu, bv, bw, bx, by, l, bz, bA, bB, bC, bD, n, o, B, X int32
	var Y, bE, bF, bG, bH, bI, bJ, bK, h, bL, av, bM, bN, c, bO, i int32
	var bP, C, bQ, D, aw, Z, d, bR, bS, ax, bT, x, bU, ay, bV, bW int32
	var bX, p, bY, bZ, b0, b1, E, b2, F, y, b3, f, az, aa, b4, aA int32
	var b5, b6, G, aB, j, b7, aC, H, aD, aE, ab, z, b8, aF, aG, aH int32
	var ac, I, aI, aJ, aK, b9, J, ad, aL, ca, aM, aN, cb, aO, ae, aP int32
	var af, aQ, aR, aS, aT, aU, ag, cc, aV, cd, ce, K, aW, k, cf, aX int32
	var L, aY, aZ, ah, A, cg, a0, a1, a2, ai, N, a3, a4, a5, ch, O int32
	var aj, a6, ci, a7, a8, cj, a9, ak, ba, al, bb, bc, bd, be, bf, am int32
	var ck, P, cl, cm, cn, co, cp, Q, cq, cr, cs, bg, bh, bi, ct, cu int32
	var cv, cw, cx, cy, cz, an, cA, cB, ao, bj, cC, R, S, ap, cD, bk int32
	var cE, cF, g, cG, aq, cH, cI, cJ, bl, cK, cL, bm, bn, bo, cM, cN int32
	var cO, cP, cQ, cR, T, cS, cT, cU, bp, cV, bq, U, ar, cW, as, br int32
	var cX, bs, cY, cZ, q, r, s, t, u, c0, c1, c2, c3, c4, c5, v int32
	var c6, c7, c8 int32
	var c9, e, V, da, at, au, bt, w float64
	W = 0
	bu = m.G1
	if bu == 2 {
		goto i
	}
	n = l0
	o = l1
	B = l2
	X = W
	Y = W
	e = float64(0)
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	h = W
l:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(h == av) != 0 {
		goto m
	}
	c = X
n:
	bO = m.G1
	if bO != 0 {
		goto o
	}
	i = base.B2i32(2 <= uint32(n))
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	C = n
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	Z = C
	d = o
t:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	x = Z
v:
	bU = m.G1
	if x != 0 {
		goto w
	}
	ay = 1
x:
	if ay == 0 {
		U = x
		ar = d
		au = e
		goto d
	}
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	p = x
z:
	bY = m.G1
	if base.B2i32(bY == 0)&base.B2i32(p == 1) != 0 {
		F = p
		y = d
		goto c
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	E = p
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)&base.B2i32(E != 2) != 0 {
		U = E
		ar = d
		au = e
		goto d
	}
	F = E
	y = d
c:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	am = F
	V = e
D:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
	bq = am
F:
	U = bq
	ar = y
	au = V
d:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	as = U
	br = ar
	bt = au
H:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
J:
	cZ = m.G1
	if cZ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c9 = *(*float64)(unsafe.Add(a, uint32(l)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bz
	o = bD
	B = bA
	X = bB
	Y = bC
	e = c9
	goto j
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = u
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*float64)(unsafe.Add(a, uint32(v)+20)) = w
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 28
	m.StepsLeft = b
	return 0
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto l
m:
	m.StepsLeft = b - 1
	bM = Fn5048(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		q = n
		r = o
		s = X
		t = Y
		w = e
		u = 0
		goto a
	}
	c = bM
	goto n
o:
	i = Y
	goto p
q:
	if i != 0 {
		as = n
		br = o
		bt = e
		goto H
	}
	C = base.B2i32(n == 0)
	goto r
s:
	if C != 0 {
		F = C
		y = o
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = base.B2i32(D == 2)
	if D == 2 {
		F = aw
		y = D
		goto c
	}
	Z = aw
	d = D
	goto t
u:
	m.StepsLeft = b - 1
	bS = Fn5079(m, B, 17996836, c, d)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bT = m.G1
	if bT == ax {
		q = Z
		r = d
		s = c
		t = i
		w = e
		u = ax
		goto a
	}
	x = bS
	goto v
w:
	ay = bU
	goto x
y:
	m.StepsLeft = b - 1
	bW = Fn4372(m, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		q = x
		r = d
		s = c
		t = i
		w = e
		u = 2
		goto a
	}
	p = bW
	goto z
A:
	m.StepsLeft = b - 1
	b0 = Fn5080(m, B, 17996836, c, p, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		q = p
		r = d
		s = c
		t = i
		w = e
		u = 3
		goto a
	}
	E = b0
	goto B
C:
	f = c + 4
	az = 0
	aa = c + 2504
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aA = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA
	if az < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 624
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	G = az
	aB = b6
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + G
	b7 = *(*int32)(unsafe.Add(a, uint32(j+1588)))
	aC = j + 4
	H = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7 ^ (0-H&aD)&-1727483681 ^ int32(uint32(H&2147483646|aB&-2147483648)>>(uint(aD)%32))
	if G == 904 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j+1592)))
	aO = 8
	ae = *(*int32)(unsafe.Add(a, uint32(j+aO)))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cb ^ (0-ae&aP)&-1727483681 ^ int32(uint32(ae&2147483646|H&-2147483648)>>(uint(aP)%32))
	G = G + aO
	aB = ae
	goto M
O:
	aU = 0
	ag = c + 2504
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	aV = cc - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV
	if aU < aV {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 624
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aU
	aW = ce
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = f + K
	cf = *(*int32)(unsafe.Add(a, uint32(k+1588)))
	aX = k + 4
	L = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cf ^ (0-L&aY)&-1727483681 ^ int32(uint32(L&2147483646|aW&-2147483648)>>(uint(aY)%32))
	if K == 904 {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k+1592)))
	a9 = 8
	ak = *(*int32)(unsafe.Add(a, uint32(k+a9)))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cj ^ (0-ak&ba)&-1727483681 ^ int32(uint32(ak&2147483646|L&-2147483648)>>(uint(ba)%32))
	K = K + a9
	aW = ak
	goto Q
e:
	*(*int32)(unsafe.Add(a, uint32(c+2500))) = af + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	aR = int32(uint32(aQ)>>11) ^ aQ
	aS = aR<<7&-1658038656 ^ aR
	aT = aS<<15&-272236544 ^ aS
	goto O
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	af = b5
	goto e
S:
	af = f
	goto e
N:
	aE = H
	ab = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = j + ab
	b8 = *(*int32)(unsafe.Add(a, uint32(z-904)))
	aF = 0
	aG = 8
	aH = z + aG
	ac = *(*int32)(unsafe.Add(a, uint32(aH)))
	I = 1
	aI = -1727483681
	aJ = 2147483646
	aK = -2147483648
	*(*int32)(unsafe.Add(a, uint32(z+4))) = b8 ^ (aF-ac&I)&aI ^ int32(uint32(ac&aJ|aE&aK)>>(uint(I)%32))
	b9 = *(*int32)(unsafe.Add(a, uint32(z-900)))
	J = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b9 ^ (aF-J&I)&aI ^ int32(uint32(J&aJ|ac&aK)>>(uint(I)%32))
	ad = ab + aG
	if ad != 1584 {
		aE = J
		ab = ad
		goto T
	}
	aL = j + ad
	ca = *(*int32)(unsafe.Add(a, uint32(aL-904)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = ca ^ (0-aM&aN)&-1727483681 ^ int32(uint32(aM&2147483646|J&-2147483648)>>(uint(aN)%32))
	goto S
U:
	bf = int32(uint32(int32(uint32(be)>>18)^be) >> 6)
	am = bf
	V = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(int32(uint32(aT)>>18)^aT)>>5)), float64(6.7108864e+07)), base.F64_convert_i32_u(bf)), float64(1.1102230246251565e-16))
	goto D
f:
	*(*int32)(unsafe.Add(a, uint32(c+2500))) = al + 4
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = int32(uint32(bb)>>11) ^ bb
	bd = bc<<7&-1658038656 ^ bc
	be = bd<<15&-272236544 ^ bd
	goto U
P:
	cd = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	al = cd
	goto f
V:
	al = f
	goto f
R:
	aZ = L
	ah = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = k + ah
	cg = *(*int32)(unsafe.Add(a, uint32(A-904)))
	a0 = 0
	a1 = 8
	a2 = A + a1
	ai = *(*int32)(unsafe.Add(a, uint32(a2)))
	N = 1
	a3 = -1727483681
	a4 = 2147483646
	a5 = -2147483648
	*(*int32)(unsafe.Add(a, uint32(A+4))) = cg ^ (a0-ai&N)&a3 ^ int32(uint32(ai&a4|aZ&a5)>>(uint(N)%32))
	ch = *(*int32)(unsafe.Add(a, uint32(A-900)))
	O = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ch ^ (a0-O&N)&a3 ^ int32(uint32(O&a4|ai&a5)>>(uint(N)%32))
	aj = ah + a1
	if aj != 1584 {
		aZ = O
		ah = aj
		goto W
	}
	a6 = k + aj
	ci = *(*int32)(unsafe.Add(a, uint32(a6-904)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = ci ^ (0-a7&a8)&-1727483681 ^ int32(uint32(a7&2147483646|O&-2147483648)>>(uint(a8)%32))
	goto V
E:
	P = 0
	cl = m.G1
	if cl == 2 {
		goto X
	}
	at = V
	bg = P
	bh = P
	bi = P
Y:
	ct = m.G1
	if ct == 2 {
		goto Z
	}
	an = P
aa:
	cA = m.G1
	if cA == 0 {
		goto ab
	}
	R = bg
	S = bh
	ap = bi
ac:
	cD = m.G1
	bk = 0
	if base.B2i32(cD == bk)|base.B2i32(an == bk) != 0 {
		goto ad
	}
	g = R
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	aq = S
ag:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
ai:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(an == 1) != 0 {
		goto aj
	}
b:
	cL = m.G1
	if cL == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		q = am
		r = y
		s = c
		t = i
		w = V
		u = 4
		goto a
	}
	bq = bp
	goto F
X:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cp)))
	da = *(*float64)(unsafe.Add(a, uint32(Q)))
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	at = da
	bg = cs
	bh = cq
	bi = cr
	goto Y
h:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bo
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*float64)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = ap
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	bp = 0
	goto g
Z:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	an = cz
	goto aa
ab:
	cB = m.G0
	ao = cB - 16
	m.G0 = ao
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bj
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	R = bj
	S = cC
	ap = ao
	goto ac
ad:
	m.StepsLeft = b - 1
	cE = Fn2738(m, R, S, 4, 20)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		bm = R
		bn = S
		bo = 0
		goto h
	}
	g = cE
	goto ae
af:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = at
	aq = base.B2i32(g == 0)
	goto ag
ah:
	if aq != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cI&8 != 0 {
		goto b
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6705(m, g)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cK = m.G1
	if cK == bl {
		bm = g
		bn = aq
		bo = bl
		goto h
	}
	goto b
ak:
	m.G0 = ap + 16
	bp = g
	goto g
G:
	m.StepsLeft = b
	return U
I:
	bs = 1
	m.StepsLeft = b - 1
	Fn6875(m, as, 0, bs)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bs {
		q = as
		r = br
		s = c
		t = i
		w = bt
		u = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, c, e, G int32
	var Z, H, aa, ax, ay, az, aA, aB, aC, aD, j, aE, ab, ac, I, k int32
	var aF, ad, J, aG, aH, aI, aJ, aK, K, aL, aM, aN, o, ae, L, aO int32
	var aP, aQ, aR, aS, aT, aU, p, aV, aW, af, l, aX, ag, aY, aZ, n int32
	var a0, q, a1, r, a2, a3, a4, s, a5, ah, a6, a7, t, a8, a9, ba int32
	var N, bb, bc, bd, O, P, Q, be, bf, bg, bh, bi, bj, R, bk, bl int32
	var bm, bn, bo, ai, bp, bq, S, br, u, f, v, bs, T, bt, bu, d int32
	var bv, w, bw, bx, by, x, U, bz, bA, bB, aj, V, bC, W, bD, bE int32
	var ak, bF, X, Y, bG, bH, bI, y, bJ, al, z, bK, A, B, C, D int32
	var E, F, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU float64
	i = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	c = l0
	e = l1
	G = i
	Z = i
	H = i
	aa = i
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	j = i
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	I = Z
	k = aa
l:
	aF = m.G1
	ad = 0
	if base.B2i32(aF == ad)|base.B2i32(j == ad) != 0 {
		goto m
	}
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	u = G
	f = I
	v = H
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = u
r:
	bv = m.G1
	if bv != 0 {
		goto s
	}
	w = base.B2i32(d != 2)
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	x = c
	U = e
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	aj = x
	V = U
z:
	bC = m.G1
	if bC != 0 {
		goto A
	}
	W = base.B2i32(d == 0)
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	X = W
	Y = f
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	y = Y
b:
	bJ = m.G1
	if bJ != 0 {
		goto H
	}
	al = d
I:
	z = al
c:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ar
	e = aw
	G = as
	Z = at
	H = au
	aa = av
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = F
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto j
k:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	I = ab
	k = ac
	goto l
m:
	J = 0
	aG = m.G1
	if aG == 2 {
		goto K
	}
	o = c
	ae = J
	L = J
L:
	aO = m.G1
	if aO == 2 {
		goto M
	}
	p = J
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
	l = ae
P:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(p == ag) != 0 {
		goto Q
	}
	n = o
R:
	a0 = m.G1
	if a0 != 0 {
		goto S
	}
	q = base.B2i32(n == -1)
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	s = n
V:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
X:
	a7 = m.G1
	if a7 == 0 {
		goto Y
	}
	t = s
e:
	a8 = m.G1
	if a8 == 0 {
		goto Z
	}
	N = t
aa:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
f:
	bn = m.G1
	if bn == 1 {
		A = c
		B = e
		C = G
		D = I
		E = H
		F = 0
		goto a
	}
	goto n
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = aL
	ae = aN
	L = aM
	goto L
d:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	goto f
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	p = aU
	goto N
O:
	aW = m.G0
	af = aW - 16
	m.G0 = af
	l = af
	goto P
Q:
	m.StepsLeft = b - 1
	aY = Fn1843(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		O = o
		P = L
		Q = 0
		goto d
	}
	n = aY
	goto R
S:
	q = L
	goto T
U:
	if q != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[12]))
		s = a4
		goto V
	}
	if 3 <= uint32(n) {
		goto ae
	}
af:
	m.G0 = l + 16
	goto f
ae:
	m.StepsLeft = b - 1
	r = Fn1850(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a2 != 1 {
		t = r
		goto e
	}
	m.StepsLeft = b - 1
	a3 = Fn1840(m, r)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		t = r
		goto e
	}
	goto af
W:
	m.StepsLeft = b - 1
	Fn2269(m, s, 16794853, 0)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a6 = m.G1
	if a6 == ah {
		O = s
		P = q
		Q = ah
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[46]))
	N = ba
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2269(m, N, 16808292, l)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		O = N
		P = q
		Q = 2
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ai = c + 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bp&32 != 0 {
		goto ag
	}
	S = ai
ah:
	br = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = S
	f = 2
	v = br + S
	goto p
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	S = bq
	goto ah
q:
	T = 1
	m.StepsLeft = b - 1
	bt = Fn5187(m, u, v, T, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == T {
		A = c
		B = e
		C = u
		D = f
		E = v
		F = T
		goto a
	}
	d = bt
	goto r
s:
	w = v
	goto t
u:
	if w != 0 {
		aj = c
		V = e
		goto z
	}
	bx = base.B2i32(e == 0)
	if e == 0 {
		z = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	x = by
	U = bx
	goto v
w:
	m.StepsLeft = b - 1
	Fn2269(m, x, 16955573, k)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		A = x
		B = U
		C = d
		D = f
		E = w
		F = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	W = aj
	goto B
C:
	if W != 0 {
		y = f
		goto b
	}
	if d&3 != 0 {
		y = f
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 4 {
		y = f
		goto b
	}
	bU = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if base.F64_eq(bU, float64(0)) != 0 {
		z = d
		goto c
	}
	ak = 2
	if V == 0 {
		z = ak
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, _consts[99]))
	X = bF
	Y = ak
	goto D
E:
	m.StepsLeft = b - 1
	Fn2269(m, X, 16777902, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		A = X
		B = V
		C = d
		D = Y
		E = w
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	al = y
	goto I
J:
	m.G0 = k + 16
	m.StepsLeft = b
	return z
}
func Fn5294(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, u, ah, ai, aj, ak, v, P, G, w, al int32
	var am, an, ao, ap, aq, ar, h, as, at, j, au, av, x, aw, Q, R int32
	var ax, ay, c, az, S, i, k, aA, l, aB, T, H, aC, I, aD, J int32
	var U, aE, aF, y, z, A, aG, aH, aI, aJ, aK, aL, K, aM, aN, aO int32
	var B, L, C, aP, aQ, aR, aS, aT, aU, aV, N, aW, V, aX, aY, D int32
	var aZ, W, a0, a1, X, Y, a2, a3, a4, a5, a6, a7, O, a8, a9, ba int32
	var Z, aa, bb, ab, e, f, g, bc, bd, be, E, bf, bg, bh, d, bi int32
	var bj, bk, bl, n, bm, o, p, q, r, s, bn, bo, bp, bq, br, bs int32
	var F, bt, bu, bv int32
	t = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	v = l0
	P = t
	G = t
	w = t
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	h = t
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	j = P
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	x = v
m:
	aw = m.G1
	Q = 0
	if base.B2i32(aw == Q)|base.B2i32(h == Q) != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	c = x
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	i = j
	k = G
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	y = i
	z = k
	A = w
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ab = y
w:
	e = ab
	f = z
	g = A
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	E = e
y:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	d = E
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
C:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
E:
	n = d
c:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = ah
	P = ak
	G = ai
	w = aj
	goto g
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = s
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = r
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	m.StepsLeft = b
	return 0
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	h = ar
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(v+16)))
	j = at
	goto k
l:
	switch j {
	case 0:
	default:
		n = j
		goto c
	case 2:
		c = v
		goto q
	}
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	x = av
	goto m
n:
	R = 0
	m.StepsLeft = b - 1
	Fn2269(m, x, 16886353, R)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		o = x
		p = j
		q = G
		r = w
		s = R
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = 2
	i = S
	k = base.B2i32(c == S)
	goto s
t:
	if k != 0 {
		e = i
		f = k
		g = w
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if l <= 0 {
		e = i
		f = k
		g = l
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aB&32 == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+44)))
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	if I == -1 {
		e = i
		f = I
		g = l
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+48)))
	J = I
	U = aD
H:
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	y = aF - J
	z = J
	A = aE
	goto u
G:
	T = c + 36
	H = *(*int32)(unsafe.Add(a, uint32(T)))
	if H == -1 {
		e = i
		f = H
		g = l
		goto b
	}
	J = H
	U = T + l<<2
	goto H
v:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	B = A
	L = z
	C = y
J:
	aP = m.G1
	if aP == 2 {
		goto K
	}
	N = 0
L:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(N == V) != 0 {
		goto M
	}
	D = C
N:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(N == 1) != 0 {
		goto O
	}
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = 1
	bb = m.G1
	if bb == aa {
		o = c
		p = y
		q = z
		r = A
		s = aa
		goto a
	}
	ab = Z
	goto w
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	B = aM
	L = aN
	C = aO
	goto J
e:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	Z = 0
	goto d
K:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	N = aV
	goto L
M:
	m.StepsLeft = b - 1
	aX = Fn5896(m, B, L, C)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		X = C
		Y = 0
		goto e
	}
	D = aX
	goto N
O:
	m.StepsLeft = b - 1
	Fn5882(m, D, B)
	a = m.M
	b = m.StepsLeft
	W = 1
	a0 = m.G1
	if a0 == W {
		X = D
		Y = W
		goto e
	}
	goto P
Q:
	Z = D
	goto d
x:
	m.StepsLeft = b - 1
	bd = Fn5257(m, e)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		o = c
		p = e
		q = f
		r = g
		s = 2
		goto a
	}
	E = bd
	goto y
z:
	m.StepsLeft = b - 1
	bg = Fn5250(m, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = c
		p = E
		q = f
		r = g
		s = 3
		goto a
	}
	d = bg
	goto A
B:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj&1 != 0 {
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	if d == 0 {
		n = d
		goto c
	}
	if d&3 != 0 {
		n = d
		goto c
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn2743(m, c, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = c
		p = d
		q = f
		r = g
		s = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return n
}
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Y, Z, aa, ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, f, C, g, D, l, E, F, G, H, I, an, ao, ap, aq, ar int32
	var as, at, t, au, u, av, J, v, w, x, e, j, K, y, z, aw int32
	var ax, ay, n, az, L, aA, aB, o, aC, N, O, P, aD, A, k, aE int32
	var aF, p, aG, aH, Q, aI, h, aJ, R, S, T, U, q, r, aK, s int32
	var B, aL, aM, V, W, X, aN, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	i = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	f = l0
	C = l1
	g = l2
	D = l3
	l = l4
	E = i
	F = i
	G = i
	H = i
	I = i
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	t = i
g:
	au = m.G1
	if au != 0 {
		goto h
	}
	u = base.B2i32(l <= 0)
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	J = F
	v = G
	w = H
	x = I
k:
	e = C
	j = D
	K = l
	y = u
	z = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto m
	}
	n = K
n:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(t == L) != 0 {
		goto o
	}
	o = n
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	A = o
	k = y
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	p = A
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	h = k
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	T = p
	U = h
x:
	q = T
	r = U
a:
	aK = m.G1
	if aK == 0 {
		goto y
	}
b:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 40
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ad
	C = am
	g = ae
	D = af
	l = ag
	E = ah
	F = ai
	G = aj
	H = ak
	I = al
	goto e
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = X
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 40
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	t = at
	goto g
h:
	u = E
	goto i
j:
	if u != 0 {
		goto b
	}
	J = l + 1
	v = f + 20
	w = f + 12
	x = f + 8
	goto k
m:
	if !(uint32(g) <= uint32(e)) {
		ay = *(*int32)(unsafe.Add(a, uint32(v)))
		n = ay
		goto n
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b
	return ax
o:
	m.StepsLeft = b - 1
	aA = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		V = n
		W = y
		X = 0
		goto c
	}
	o = aA
	goto p
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o == N {
		P = *(*int32)(unsafe.Add(a, uint32(x)))
		aD = *(*int32)(unsafe.Add(a, uint32(w)))
		A = P
		k = base.B2i32(P == aD)
		goto r
	}
	if uint32(o) < uint32(N) {
		goto A
	}
	O = -1
B:
	m.StepsLeft = b
	return O
A:
	O = 1
	goto B
s:
	if k != 0 {
		q = A
		r = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aF
	goto t
u:
	m.StepsLeft = b - 1
	aH = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		V = p
		W = k
		X = Q
		goto c
	}
	h = aH
	goto v
w:
	if 0 < h {
		goto C
	}
	S = base.B2i32(-2 < h)
	if -2 < h {
		q = 1
		r = S
		goto a
	}
	T = g - e
	U = S
	goto x
C:
	if uint32(g) < uint32(e+h) {
		goto D
	}
	R = h
E:
	q = R
	r = h
	goto a
D:
	R = g - e
	goto E
y:
	s = 1
	B = z - s
	aL = base.B2i32(uint32(s) < uint32(B))
	if uint32(s) < uint32(B) {
		e = e + q
		j = j + s
		K = aL
		y = r
		z = B
		goto l
	}
	goto b
z:
	m.StepsLeft = b
	return 0
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aV, aW, aX, aY, aZ, am, a0, a1, o, an, a2, a3, a4, a5, a6 int32
	var a7, a8, F, a9, ba, ao, ap, c, bb, G, aq, p, H, q, ar, as int32
	var at, I, J, au, K, r, L, bc, av, N, aw, ax, ay, s, t, O int32
	var az, aA, aB, aC, bd, aD, aE, be, P, bf, aF, u, bg, bh, bi, bj int32
	var bk, h, bl, bm, bn, bo, bp, i, f, aG, aH, Q, bq, br, bs, bt int32
	var bu, bv, bw, v, bx, by, aI, bz, bA, R, d, bB, w, bC, aJ, bD int32
	var bE, x, bF, bG, y, bH, bI, aK, bJ, S, bK, bL, bM, T, U, V int32
	var bN, aL, bO, bP, bQ, W, X, Y, Z, aa, bR, bS, bT, bU, bV, bW int32
	var j, bX, bY, bZ, b0, b1, b2, z, b3, b4, b5, b6, b7, k, b8, b9 int32
	var ca, cb, cc, l, g, aM, aN, ab, cd, ce, cf, cg, ch, ci, cj, A int32
	var ck, cl, aO, cm, cn, ac, e, co, B, cp, aP, cq, cr, C, cs, ct int32
	var D, cu, cv, aQ, cw, ad, cx, cy, cz, ae, af, ag, cA, aR, cB, cC int32
	var cD, ah, ai, aj, ak, al, cE, cF, cG, cH, cI, cJ, n, cK, cL, cM int32
	var aS, cN, cO, aT, cP, cQ, cR, cS, cT, cU, aU, cV, cW, cX int32
	_, _ = bO, cB
	E = 0
	aV = m.G1
	if aV == 2 {
		goto l
	}
	o = l0
	an = E
m:
	a2 = m.G1
	if a2 == 2 {
		goto n
	}
	F = E
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	ap = E
	c = an
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	P = o
s:
	bf = m.G1
	aF = 0
	if base.B2i32(bf == aF)|base.B2i32(F == aF) != 0 {
		goto t
	}
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 1) != 0 {
		goto x
	}
d:
	cO = m.G1
	if cO == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	o = a0
	an = a1
	goto m
e:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aT
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	m.StepsLeft = b
	return
n:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	F = a8
	goto o
p:
	ba = m.G0
	ao = ba - 32
	m.G0 = ao
	ap = base.B2i32(21 < l1)
	c = ao
	goto q
r:
	if ap != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	G = 18001136
	aq = 102
	p = o
	H = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q-91) < 4294967270 {
		goto B
	}
	ar = q | 32
C:
	if base.I32_extend8_s(aq) == ar {
		goto D
	}
	N = q
	aw = G
	ax = p
	ay = H
E:
	if base.B2i32(N != 95)&base.B2i32(N&255 != 45) != 0 {
		goto a
	}
	s = aw
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 4294967269 < uint32(O&-33-91) {
		s = t
		goto f
	}
	if 4294967285 < uint32(O-58) {
		s = t
		goto f
	}
	az = O & 255
	if base.B2i32(az != 95)&base.B2i32(az != 45) != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA == 0 {
		goto g
	}
	aB = 1
	aC = ay - aB
	if aC != 0 {
		G = t
		aq = aA
		p = ax + aB
		H = aC
		goto A
	}
g:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = 512
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd | aD
	aE = l2 + 4
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = be | aD
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	P = c + 16
	goto s
B:
	ar = q
	goto C
D:
	as = G
	at = p
	I = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 1 {
		goto g
	}
	J = 1
	au = I - J
	K = at + J
	r = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	L = as + J
	bc = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if uint32(r-91) < 4294967270 {
		goto G
	}
	av = r | 32
H:
	if bc == av {
		as = L
		at = K
		I = au
		goto F
	}
	N = r
	aw = L
	ax = K
	ay = au
	goto E
G:
	av = r
	goto H
t:
	u = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	i = 16941801
	f = P
	aG = u
	aH = u
	Q = u
J:
	bq = m.G1
	if bq == 2 {
		goto K
	}
	v = u
L:
	bx = m.G1
	if bx == 0 {
		goto M
	}
	R = aG
	d = aH
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	w = R
P:
	bC = m.G1
	aJ = 0
	if base.B2i32(bC == aJ)|base.B2i32(v == aJ) != 0 {
		goto Q
	}
	x = w
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	y = Q
T:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	S = f
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	T = i
	U = S
	V = x
X:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(v == 2) != 0 {
		goto Y
	}
h:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
i:
	b0 = m.G1
	if b0 == 1 {
		aT = 0
		goto e
	}
	goto u
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bl
	f = bp
	aG = bm
	aH = bn
	Q = bo
	goto J
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aa
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	goto i
K:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	v = bw
	goto L
M:
	by = m.G0
	aI = by - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bz = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	R = base.B2i32(bA == 2)
	d = aI
	goto N
O:
	if R != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	w = d + 8
	goto P
Q:
	m.StepsLeft = b - 1
	bD = Fn7102(m, w)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		W = i
		X = f
		Y = w
		Z = Q
		aa = 0
		goto b
	}
	x = bD
	goto R
S:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bG
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn2276(m, 0, x, y, i, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bJ = m.G1
	if bJ == aK {
		W = i
		X = f
		Y = x
		Z = y
		aa = aK
		goto b
	}
	S = bI
	goto V
W:
	bL = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	bM = *(*int32)(unsafe.Add(a, _consts[101]))
	T = bL
	U = bM
	V = d + 12
	goto X
Y:
	aL = 1
	m.StepsLeft = b - 1
	bO = Fn6986(m, T, U, aL, V)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aL {
		W = T
		X = U
		Y = V
		Z = y
		aa = 2
		goto b
	}
	goto h
Z:
	m.G0 = d + 16
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18001136
	*(*int32)(unsafe.Add(a, uint32(c))) = 21
	goto w
x:
	z = 0
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	l = 16925934
	g = c
	aM = z
	aN = z
	ab = z
ab:
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	A = z
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	ac = aM
	e = aN
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	B = ac
ah:
	cp = m.G1
	aP = 0
	if base.B2i32(cp == aP)|base.B2i32(A == aP) != 0 {
		goto ai
	}
	C = B
aj:
	cs = m.G1
	if cs == 0 {
		goto ak
	}
	D = ab
al:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(A == 1) != 0 {
		goto am
	}
	ad = g
an:
	cx = m.G1
	if cx == 0 {
		goto ao
	}
	ae = l
	af = ad
	ag = C
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto aq
	}
j:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
k:
	aS = 1
	cN = m.G1
	if cN == aS {
		aT = aS
		goto e
	}
	goto d
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = b8
	g = cc
	aM = b9
	aN = ca
	ab = cb
	goto ab
c:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = al
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ak
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	goto k
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	A = cj
	goto ad
ae:
	cl = m.G0
	aO = cl - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	cm = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ac = base.B2i32(cn == 2)
	e = aO
	goto af
ag:
	if ac != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	B = e + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cq = Fn7102(m, B)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ah = l
		ai = g
		aj = B
		ak = ab
		al = 0
		goto c
	}
	C = cq
	goto aj
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = ct
	goto al
am:
	m.StepsLeft = b - 1
	cv = Fn2276(m, 0, C, D, l, g)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		ah = l
		ai = g
		aj = C
		ak = D
		al = aQ
		goto c
	}
	ad = cv
	goto an
ao:
	cy = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	cz = *(*int32)(unsafe.Add(a, _consts[101]))
	ae = cy
	af = cz
	ag = e + 12
	goto ap
aq:
	aR = 1
	m.StepsLeft = b - 1
	cB = Fn6986(m, ae, af, aR, ag)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aR {
		ah = ae
		ai = af
		aj = ag
		ak = D
		al = 2
		goto c
	}
	goto j
ar:
	m.G0 = e + 16
	goto k
y:
	m.G0 = c + 32
	goto z
}
func Fn5521(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var g, ab, h, ac, ad, t, i, j, k, a6, a7, a8, a9, ba, bb, bc int32
	var q, bd, ae, af, L, r, be, N, ag, ah, bf, u, O, f, bg, ai int32
	var aj, bh, bi, bj, bk, bl, ak, bm, bn, v, al, bo, bp, bq, br, bs int32
	var bt, bu, am, bv, bw, P, bx, an, by, bz, ao, bA, bB, bC, bD, bE int32
	var bF, bG, ap, bH, bI, bJ, aq, bK, l, bL, ar, bM, as, at, au, n int32
	var av, s, aw, ax, bN, ay, bO, Q, bP, bQ, bR, w, o, p, bS, az int32
	var bT, bU, bV, bW, bX, x, bY, bZ, b0, b1, y, R, S, aA, b2, b3 int32
	var b4, b5, b6, b7, b8, aB, b9, ca, T, cb, aC, cc, cd, aD, ce, cf int32
	var cg, ch, ci, cj, ck, z, cl, cm, cn, aE, aF, co, A, cp, cq, cr int32
	var cs, aG, B, aH, aI, aJ, aK, aL, U, V, C, W, X, Y, Z, ct int32
	var aa, aM, aN, aO, aP, aQ, aR, cu, cv, cw, cx, D, E, F, G, H int32
	var I, J, K, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	_ = cq
	c = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	g = l0
	ab = c
	h = c
	ac = c
	ad = c
	t = c
	i = c
	j = c
	k = c
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	q = c
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	L = ab
	r = ad
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	u = L
	O = ac
	f = t
l:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(q == ai) != 0 {
		goto m
	}
	l = O
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	at = u
	au = i
p:
	n = at
	av = h
	s = au
	aw = j
	ax = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto r
	}
	w = av
	o = aw
	p = ax
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = w
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aJ = n
	aK = A
	aL = s
y:
	U = aJ
	V = aK
	C = l
	W = f
	X = aL
	Y = o
	Z = p
b:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	aa = U
	aM = V
	aN = C
	aO = W
	aP = X
	aQ = Y
	aR = Z
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = aX
	ab = aY
	h = a5
	ac = aZ
	ad = a0
	t = a1
	i = a2
	j = a3
	k = a4
	goto f
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = K
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 36
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto h
i:
	ae = m.G0
	af = ae - 16
	m.G0 = af
	L = ae
	r = af
	goto j
k:
	if g == 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = base.B2i32(N != 2)
	if N != 2 {
		aa = N
		aM = h
		aN = ag
		aO = t
		aP = i
		aQ = j
		aR = k
		goto A
	}
	ah = g + 8
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = bf
	O = ag
	f = ah
	goto l
G:
	U = L
	V = h
	C = 2
	W = t
	X = i
	Y = j
	Z = k
	goto b
m:
	aj = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	v = u
	al = aj
I:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	am = aj
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	P = al
M:
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(am == an) != 0 {
		goto N
	}
	ao = v
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		D = u
		E = h
		F = O
		G = f
		H = i
		I = j
		J = k
		K = 0
		goto a
	}
	l = aq
	goto n
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bm
	al = bn
	goto I
Q:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	aq = 0
	goto c
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	am = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	P = bw
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn1339(m, P, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Q
	}
	ao = by
	goto O
P:
	aq = ao
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = base.B2i32(ar <= 0)
	if ar <= 0 {
		U = bM
		V = h
		C = l
		W = f
		X = i
		Y = j
		Z = k
		goto b
	}
	as = 0
	at = as
	au = as
	goto p
r:
	ay = 4
	bO = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(Q+ay)))
	w = bR
	o = bP
	p = bQ
	goto s
t:
	az = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	y = o
	R = p
	S = w
	aA = az
S:
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aB = az
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	T = aA
W:
	cb = m.G1
	aC = 0
	if base.B2i32(cb == aC)|base.B2i32(aB == aC) != 0 {
		goto X
	}
	aD = y
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	co = m.G1
	if co == aF {
		D = n
		E = w
		F = l
		G = f
		H = s
		I = o
		J = p
		K = aF
		goto a
	}
	A = aE
	goto u
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bY
	R = bZ
	S = b0
	aA = b1
	goto S
aa:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aE = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aB = b8
	goto U
V:
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	T = ca
	goto W
X:
	m.StepsLeft = b - 1
	cc = Fn5801(m, T, y, R, S)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aa
	}
	aD = cc
	goto Y
Z:
	aE = aD
	goto d
v:
	m.StepsLeft = b - 1
	cq = Fn1353(m, l, A)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		D = n
		E = A
		F = l
		G = f
		H = s
		I = o
		J = p
		K = 2
		goto a
	}
	goto w
x:
	aG = n + 4
	B = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = base.B2i32(B < aH)
	if B < aH {
		n = aG
		av = aI
		s = B
		aw = o
		ax = p
		goto q
	}
	aJ = aG
	aK = aI
	aL = B
	goto y
z:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	goto C
D:
	m.StepsLeft = b - 1
	Fn2289(m, 16803208, r)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		D = aa
		E = aM
		F = aN
		G = aO
		H = aP
		I = aQ
		J = aR
		K = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, D, c, J, K, d int32
	var aj, ak, al, am, an, ao, ap, e, aq, L, E, h, i, j, ar, x int32
	var y, k, as, N, at, O, au, av, aw, P, z, ax, Q, R, F, l int32
	var n, ay, A, G, H, az, S, aA, aB, T, aC, U, aD, V, B, C int32
	var aE, aF, aG, aH, aI, o, f, p, q, aJ, aK, aL, W, I, X, Y int32
	var aM, aN, aO, r, s, t, u, v, aP, aQ, aR, aS, aT, aU, w, aV int32
	var aW, aX int32
	_ = aF
	Z = m.G1
	if Z == 2 {
		goto c
	}
	D = l0
	c = l1
	J = l2
	K = l3
	d = l4
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	e = 0
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	h = D
	i = J
	j = K
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	y = h
	k = i
j:
	as = m.G1
	if k != 0 {
		goto k
	}
	N = 1
l:
	if N != 0 {
		goto m
	}
	z = y
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	F = z
	l = k
	n = d
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	H = F
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	T = H
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	B = T
	C = c
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	o = B
	f = C
	p = l
	q = n
b:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	W = o
	I = f
	X = p
	Y = q
E:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	aO = m.G1
	if aO == 0 {
		goto H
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
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = ae
	c = af
	J = ag
	K = ah
	d = ai
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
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
	e = ap
	goto f
g:
	L = m.G0
	E = L - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	h = base.B2i32(c == 0)
	i = L
	j = E
	goto h
i:
	if h != 0 {
		o = h
		f = c
		p = i
		q = d
		goto b
	}
	if c&3 != 0 {
		o = h
		f = c
		p = i
		q = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&2048 != 0 {
		o = x
		f = c
		p = i
		q = d
		goto b
	}
	y = x
	k = base.B2i32(x&16415 != 16389)
	goto j
k:
	N = as
	goto l
m:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(e == O) != 0 {
		goto I
	}
J:
	av = m.G1
	if av != 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aw
L:
	z = P
	goto n
I:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		r = y
		s = c
		t = k
		u = d
		v = 0
		goto a
	}
	goto J
K:
	P = y
	goto L
o:
	if z&31 != 12 {
		W = z
		I = c
		X = k
		Y = d
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	F = R
	l = R
	n = Q
	goto p
q:
	A = F
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18001916 {
		T = A
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if G != 0 {
		A = G
		goto M
	}
	H = G
	goto r
s:
	m.StepsLeft = b - 1
	Fn2295(m, l, 18001916)
	a = m.M
	b = m.StepsLeft
	S = 1
	aA = m.G1
	if aA == S {
		r = H
		s = c
		t = l
		u = n
		v = S
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	U = c + 20
	if n&1 == 0 {
		goto N
	}
	V = U
O:
	B = j + 12
	C = V
	goto x
N:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aD
	goto O
y:
	m.StepsLeft = b - 1
	aF = Fn5776(m, C, B)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		r = B
		s = C
		t = l
		u = n
		v = 2
		goto a
	}
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.G0 = j + 16
	m.StepsLeft = b
	return aI
B:
	m.StepsLeft = b - 1
	Fn2379(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		r = o
		s = f
		t = p
		u = q
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2296(m, I, 16793422)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		r = W
		s = I
		t = X
		u = Y
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, c, W, X int32
	var z, Y, Z, bG, bH, bI, bJ, bK, bL, bM, n, bN, A, bO, bP, B int32
	var C, D, aa, d, E, ab, bQ, F, g, ac, j, bR, bS, ad, ae, o int32
	var G, bT, af, H, bU, ag, bV, bW, k, bX, ah, p, I, bY, ai, aj int32
	var q, r, bZ, ak, b0, b1, al, b2, am, s, b3, an, ao, b4, b5, J int32
	var b6, b7, ap, b8, t, K, L, b9, ca, cb, N, cc, cd, aq, ce, ar int32
	var as, at, au, av, aw, u, cf, O, P, Q, R, S, cg, ch, ci, cj int32
	var ck, cl, l, cm, cn, co int32
	var ax, ay, az, aA, aB, aC, T, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, U, aT, aU, aV, e, cp, aW, cq, aX int64
	var cr, aY, cs, aZ, ct, a0, cu, a1, cv, V, a2, v, a3, a4, w, a5 int64
	var f, a6, a7, x, a8, a9, ba, bb, y, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	h = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	c = l0
	W = h
	X = h
	z = h
	Y = h
	Z = h
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	n = h
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	F = W
	g = X
	ac = Y
	j = Z
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	o = F
	G = ac
q:
	bT = m.G1
	if o != 0 {
		goto r
	}
	af = 1
s:
	H = 0
	bU = m.G1
	if base.B2i32(bU == H)|base.B2i32(n == H) != 0 {
		goto t
	}
	ag = H
u:
	if ag != 0 {
		goto v
	}
	k = G
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	p = o
	I = z
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	q = p
	r = I
A:
	bZ = m.G1
	if r != 0 {
		goto B
	}
	ak = 1
C:
	if ak != 0 {
		goto D
	}
	s = q
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	t = s
	K = r
	L = j
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	N = t
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
K:
	aq = N
L:
	ce = m.G1
	if ce == 0 {
		goto M
	}
	aw = g
N:
	u = aw
a:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bA
	W = bF
	X = bB
	z = bC
	Y = bE
	Z = bD
	goto k
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = S
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto m
n:
	A = c + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bO&32 != 0 {
		goto P
	}
	B = A
Q:
	C = c + 12
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int64)(unsafe.Add(a, _consts[102]))
	ay = ax ^ 7816392313619706465
	az = ax ^ 8317987319222330741
	aa = D & -8
	d = B + aa
	aA = *(*int64)(unsafe.Add(a, _consts[103]))
	aB = aA ^ 8387220255154660723
	aC = aA ^ 7237128888997146477
	if aa != 0 {
		goto R
	}
	U = aC
	aT = ay
	aU = az
	aV = aB
S:
	e = base.I64_extend_i32_u(D) << 56
	switch D&7 - 1 {
	case 0:
		a1 = e
		goto c
	case 1:
		a0 = e
		goto d
	case 2:
		aZ = e
		goto e
	case 3:
		aY = e
		goto f
	case 4:
		aX = e
		goto g
	case 5:
		aW = e
		goto h
	case 6:
		goto T
	default:
		V = e
	}
U:
	a2 = V ^ aV
	v = 16
	a3 = aT + a2
	a4 = base.I64_rotl(a2, v) ^ a3
	w = 21
	a5 = U + aU
	f = 32
	a6 = a4 + base.I64_rotl(a5, f)
	a7 = base.I64_rotl(a4, w) ^ a6
	x = 13
	a8 = a5 ^ base.I64_rotl(U, x)
	a9 = a3 + a8
	ba = base.I64_rotl(a9, f) ^ 255 + a7
	bb = base.I64_rotl(a7, v) ^ ba
	y = 17
	bc = a9 ^ base.I64_rotl(a8, y)
	bd = bc + (V ^ a6)
	be = base.I64_rotl(bd, f) + bb
	bf = base.I64_rotl(bb, w) ^ be
	bg = bd ^ base.I64_rotl(bc, x)
	bh = bg + ba
	bi = base.I64_rotl(bh, f) + bf
	bj = base.I64_rotl(bf, v) ^ bi
	bk = base.I64_rotl(bg, y) ^ bh
	bl = bk + be
	bm = base.I64_rotl(bl, f) + bj
	bn = base.I64_rotl(bj, w) ^ bm
	bo = base.I64_rotl(bk, x) ^ bl
	bp = bo + bi
	bq = base.I64_rotl(bp, f) + bn
	br = base.I64_rotl(bo, y) ^ bp
	bs = base.I64_rotl(br, x) ^ (br + bm)
	bt = bs + bq
	bu = base.I64_rotl(base.I64_rotl(bn, v)^bq, w) ^ base.I64_rotl(bs, y) ^ base.I64_rotl(bt, f) ^ bt
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	F = base.B2i32(bQ == 0)
	g = base.I32_wrap_i64(int64(uint64(bu)>>(uint(f)%64))^bu) & 2147483647
	ac = C
	j = A
	goto o
P:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	B = bP
	goto Q
R:
	E = B
	T = aC
	aD = ay
	aE = az
	aF = aB
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int64)(unsafe.Add(a, uint32(E)))
	aH = aG ^ aF
	aI = aH + aD
	aJ = T + aE
	aK = aJ ^ base.I64_rotl(T, int64(13))
	aL = aI + aK
	aM = aL ^ base.I64_rotl(aK, int64(17))
	aN = base.I64_rotl(aH, int64(16)) ^ aI
	aO = 32
	aP = aN + base.I64_rotl(aJ, aO)
	aQ = base.I64_rotl(aN, int64(21)) ^ aP
	aR = base.I64_rotl(aL, aO)
	aS = aG ^ aP
	ab = E + 8
	if ab != d {
		E = ab
		T = aM
		aD = aR
		aE = aS
		aF = aQ
		goto V
	}
	U = aM
	aT = aR
	aU = aS
	aV = aQ
	goto S
c:
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = a1 | cv
	goto U
d:
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	a1 = cu<<8 | a0
	goto c
e:
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	a0 = ct<<16 | aZ
	goto d
f:
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aZ = cs<<24 | aY
	goto e
g:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aY = cr<<32 | aX
	goto f
h:
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aX = cq<<40 | aW
	goto g
T:
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aW = cp<<48 | e
	goto h
p:
	if F != 0 {
		u = g
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = 127
	ae = int32(uint32(bS)>>22) & ad
	o = base.B2i32(ae != ad)
	G = ae
	goto q
r:
	af = bT
	goto s
t:
	ag = af
	goto u
v:
	m.StepsLeft = b - 1
	bV = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		O = o
		P = z
		Q = G
		R = j
		S = 0
		goto b
	}
	k = bV
	goto w
x:
	if k == 0 {
		u = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ah & 3145728
	I = ah
	goto y
z:
	if p != 0 {
		aq = p
		goto L
	}
	ai = 127
	aj = int32(uint32(I)>>22) & ai
	q = aj
	r = base.B2i32(aj != ai)
	goto A
B:
	ak = bZ
	goto C
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 1) != 0 {
		goto W
	}
	am = q
X:
	s = am
	goto E
W:
	m.StepsLeft = b - 1
	b1 = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	b2 = m.G1
	if b2 == al {
		O = q
		P = r
		Q = k
		R = j
		S = al
		goto b
	}
	am = b1
	goto X
F:
	an = 0
	if s < an {
		J = an
		goto i
	}
	ao = s & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[104]))
	if b4 <= ao {
		J = 0
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[105])))
	J = b5
i:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6&32 != 0 {
		goto Y
	}
	ap = j
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = J
	K = b8
	L = ap
	goto G
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = b7
	goto Z
H:
	m.StepsLeft = b - 1
	ca = Fn5814(m, L, K, t)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		O = t
		P = K
		Q = k
		R = L
		S = 2
		goto b
	}
	N = ca
	goto I
J:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd&-3145729 | N
	goto K
M:
	if aq == 1048576 {
		u = g
		goto a
	}
	ar = k*1520566272 | int32(uint32(k*-862048943)>>15) ^ g
	as = int32(uint32(ar*461845907)>>21) | ar*967612416
	at = 16
	au = (int32(uint32(as)>>(uint(at)%32)) ^ as) * -2048144789
	av = (int32(uint32(au)>>13) ^ au) * -1028477387
	aw = int32(uint32(av)>>(uint(at)%32)) ^ av | -2147483648
	goto N
O:
	m.StepsLeft = b
	return u
}
func Fn6116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, g, J, C, K int32
	var D, am, an, ao, ap, aq, ar, as, i, at, au, L, N, E, v, av int32
	var O, F, aw, P, ax, ay, w, az, Q, R, S, aA, aB, G, aC, aD int32
	var x, aE, T, d, l, y, e, f, aF, U, aG, aH, V, aI, c, aJ int32
	var n, aK, W, aL, aM, aN, z, aO, X, H, aP, aQ, aR, h, aS, aT int32
	var aU, aV, Y, Z, aW, aa, A, B, aX, ab, I, aY, o, p, q, r int32
	var s, t, aZ, a0, a1, a2, a3, a4, u, a5, a6, a7 int32
	j = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = l0
	J = j
	C = j
	K = j
	D = j
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	i = j
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	E = J
	v = K
j:
	av = m.G1
	if v != 0 {
		goto k
	}
	O = 1
l:
	F = 0
	aw = m.G1
	if base.B2i32(aw == F)|base.B2i32(i == F) != 0 {
		goto m
	}
	P = F
n:
	if P != 0 {
		goto o
	}
	w = E
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	d = g
	l = w
	y = C
	e = v
	f = D
r:
	aF = m.G1
	if y != 0 {
		goto s
	}
	U = 1
t:
	if U == 0 {
		I = l
		goto c
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	c = y
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	n = l
x:
	aK = m.G1
	if n != 0 {
		goto y
	}
	W = 1
z:
	if W == 0 {
		A = n
		B = c
		goto b
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	z = n
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	H = z
D:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	h = H
F:
	aS = m.G1
	if aS|h == 0 {
		A = h
		B = c
		goto b
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	Y = d
H:
	if Y == 13 {
		goto I
	}
	Z = c
J:
	aW = m.G1
	if aW != 0 {
		goto K
	}
	aa = Z
L:
	A = h
	B = aa
b:
	aX = m.G1
	if aX != 0 {
		goto M
	}
	ab = B - e
N:
	I = ab
c:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+16))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = ah
	J = al
	C = aj
	K = ai
	D = ak
	goto f
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	i = as
	goto h
i:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 127
	N = int32(uint32(au)>>22) & L
	E = N
	v = base.B2i32(N != L)
	goto j
k:
	O = av
	goto l
m:
	P = O
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn1843(m, g)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		o = g
		p = E
		q = C
		r = v
		s = D
		t = 0
		goto a
	}
	w = ax
	goto p
q:
	Q = g + 16
	R = 0
	if w < R {
		G = R
		goto d
	}
	S = w & 16777215
	aA = *(*int32)(unsafe.Add(a, _consts[104]))
	if aA <= S {
		G = 0
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[105])))
	G = aB
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aC&32 != 0 {
		goto P
	}
	x = Q
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(g+12)))
	T = x + aE
	d = T
	l = 0
	y = base.B2i32(uint32(T) <= uint32(x))
	e = x
	f = G
	goto r
P:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = aD
	goto Q
s:
	U = aF
	goto t
u:
	m.StepsLeft = b - 1
	aH = Fn5380(m, f, e, d, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		o = d
		p = l
		q = y
		r = e
		s = f
		t = V
		goto a
	}
	c = aH
	goto v
w:
	if c == 0 {
		I = l
		goto c
	}
	n = base.B2i32(uint32(c) <= uint32(e))
	goto x
y:
	W = aK
	goto z
A:
	m.StepsLeft = b - 1
	aM = Fn1885(m, c, d, 0, f)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = d
		p = n
		q = c
		r = e
		s = f
		t = 2
		goto a
	}
	z = aM
	goto B
C:
	X = base.B2i32(z != 10)
	if z != 10 {
		A = X
		B = c
		goto b
	}
	H = X
	goto D
E:
	m.StepsLeft = b - 1
	aQ = Fn5380(m, f, e, c, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = d
		p = H
		q = c
		r = e
		s = f
		t = 3
		goto a
	}
	h = aQ
	goto F
G:
	m.StepsLeft = b - 1
	aU = Fn1885(m, h, d, 0, f)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		o = d
		p = h
		q = c
		r = e
		s = f
		t = 4
		goto a
	}
	Y = aU
	goto H
I:
	Z = h
	goto J
K:
	aa = c
	goto L
M:
	ab = A
	goto N
O:
	m.StepsLeft = b
	return I
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, N, O, P, Q, R, f, S, T, U, V, W, X, c, w, d int32
	var D, x, y, Y, Z, aa, ab, ac, ad, ae, g, af, ag, o, p, q int32
	var ah, E, F, ai, aj, e, ak, h, al, am, r, s, G, H, an, I int32
	var ao, ap, aq, J, z, ar, as, K, t, at, A, B, au, av, C, aw int32
	var L, ax, ay, u, az, aA, aB, v, aC, aD, aE, j, k, l, aF, aG int32
	var aH, aI, aJ, aK, i, aL, aM, aN int32
	n = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	c = l0
	w = l1
	d = l2
	D = n
	x = n
	y = n
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	g = n
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	p = w
	q = D
i:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(g == E) != 0 {
		goto j
	}
	e = x
k:
	ak = m.G1
	if ak != 0 {
		goto l
	}
	h = base.B2i32(e < 0)
m:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto n
	}
	if h != 0 {
		L = h
		goto o
	}
	if c == 0 {
		v = h
		goto b
	}
	if c&3 != 0 {
		v = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&2048 != 0 {
		v = r
		goto b
	}
	s = r
	G = base.B2i32(r&16415 != 16389)
p:
	if G != 0 {
		goto q
	}
	H = 1
r:
	if H != 0 {
		goto s
	}
	z = s
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	t = z
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	B = t
x:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	C = B
c:
	aw = m.G1
	if aw == 0 {
		goto A
	}
	L = C
o:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	u = L
C:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
	v = u
b:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	aE = m.G1
	if aE == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = S
	w = X
	d = T
	D = U
	x = V
	y = W
	goto e
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = l
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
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
	g = ae
	goto g
h:
	ag = m.G0
	o = ag - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	p = o + 12
	q = o
	goto i
j:
	F = 0
	m.StepsLeft = b - 1
	ai = Fn6165(m, c, p, F)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		j = p
		k = x
		l = F
		goto a
	}
	e = ai
	goto k
l:
	h = p
	goto m
n:
	s = h
	G = y
	goto p
q:
	H = al
	goto r
s:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	ap = m.G1
	if ap != 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aq
M:
	z = J
	goto t
J:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	ao = m.G1
	if ao == I {
		j = s
		k = e
		l = I
		goto a
	}
	goto K
L:
	J = s
	goto M
u:
	if z&1040384 != 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = as
O:
	*(*int32)(unsafe.Add(a, uint32(K+e<<2))) = d
	t = base.B2i32(d == 0)
	goto v
N:
	K = c + 16
	goto O
w:
	if t != 0 {
		C = t
		goto c
	}
	A = d & 3
	if A != 0 {
		C = A
		goto c
	}
	B = A
	goto x
y:
	m.StepsLeft = b - 1
	Fn2743(m, c, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		j = B
		k = e
		l = 2
		goto a
	}
	goto z
A:
	m.G0 = q + 16
	m.StepsLeft = b
	return d
B:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	u = ay
	goto C
D:
	m.StepsLeft = b - 1
	Fn6166(m, c, u)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		j = u
		k = e
		l = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = v
		k = e
		l = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, aP, c int32
	var U, v, w, x, y, z, A, aQ, aR, aS, aT, aU, aV, aW, k, aX int32
	var V, i, l, aY, W, B, aZ, X, Y, n, a0, Z, a1, a2, a3, a4 int32
	var a5, a6, a7, o, a8, a9, ba, bb, bc, bd, be, bf, aa, bg, bh, ab int32
	var bi, ac, bj, bk, bl, bm, bn, ad, bo, bp, bq, br, bs, ae, bt, C int32
	var bu, bv, D, bw, E, F, af, G, ag, bx, ah, p, q, ai, j, g int32
	var r, aj, by, bz, ak, bA, al, bB, s, H, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, t, bK, bL, bM, bN, bO, bP, bQ, bR, am, bS, bT, an, bU int32
	var ao, bV, bW, bX, bY, bZ, ap, b0, b1, b2, b3, b4, aq, ar, b5, h int32
	var as, b6, u, b7, b8, b9, ca, at, I, cb, au, av, aw, ax, ay, J int32
	var cc, az, aA, aB, aC, K, L, N, O, P, Q, R, S, T, cd, ce int32
	var cf, cg, ch, ci, f, cj, ck, cl int32
	d = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	c = l0
	U = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	k = d
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	n = U
k:
	a0 = m.G1
	Z = 0
	if base.B2i32(a0 == Z)|base.B2i32(k == Z) != 0 {
		goto l
	}
	C = n
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	F = C
	af = v
	G = w
	ag = x
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	ah = af
	p = y
	q = A
q:
	ai = F
	j = ah
	g = G
	r = ag
	aj = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto s
	}
	s = ai
	H = aj
t:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	h = s
v:
	as = 1
	b6 = m.G1
	if b6 != 0 {
		goto w
	}
	u = base.B2i32(h&as == 0)
x:
	b7 = m.G1
	if u|b7 == 0 {
		I = h >> (uint(as) % 32)
		goto y
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	at = h
A:
	I = at
y:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ay = g
C:
	J = ay
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 32
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aI
	U = aP
	v = aJ
	w = aK
	x = aL
	y = aM
	z = aN
	A = aO
	goto g
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = T
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
	m.StepsLeft = b
	return 0
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	goto i
j:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	i = c + 4
a:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto F
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aY&8220 != 0 {
		goto G
	}
	X = l
H:
	Y = X
I:
	n = Y
	goto k
c:
	switch c {
	case 0:
		i = 18650180
		goto a
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	V = 18651740
M:
	i = V
	goto a
K:
	i = 18650176
	goto a
J:
	i = 18650172
	goto a
L:
	V = 18650108
	goto M
F:
	Y = 0
	goto I
G:
	W = l
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(W+20)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if aZ&8220 != 0 {
		W = B
		goto N
	}
	X = B
	goto H
l:
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	o = n
P:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto Q
	}
	aa = 0
R:
	if base.B2i32(a8 == 0)|base.B2i32(aa == 0) != 0 {
		goto S
	}
	ab = o
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = m.G1
	if bt == 1 {
		L = n
		N = v
		O = w
		P = x
		Q = y
		R = z
		S = A
		T = 0
		goto b
	}
	C = ae
	goto m
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	o = a7
	goto P
V:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ad
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = o
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ad
	ae = 0
	goto d
Q:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = bf
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn2999(m, o, 1864)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto V
	}
	ab = bg
	goto T
U:
	ac = 1
	ae = ab<<(uint(ac)%32) | ac
	goto d
n:
	bv = *(*int32)(unsafe.Add(a, _consts[106]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&1040384 != 0 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = bw
X:
	F = base.B2i32(E <= 0)
	af = D
	G = bv + C
	ag = E
	goto o
W:
	E = int32(uint32(D)>>13) & 127
	goto X
p:
	if F != 0 {
		J = G
		goto D
	}
	ah = 0
	p = c + 16
	q = c + 20
	goto q
s:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	ak = bz & 4064
	if ak != 0 {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	al = bA
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(al+j)))
	s = bB
	H = ak
	goto t
Y:
	al = p
	goto Z
u:
	bD = m.G1
	if bD == 2 {
		goto aa
	}
	t = s
ab:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto ac
	}
	am = 0
ad:
	if base.B2i32(bK == 0)|base.B2i32(am == 0) != 0 {
		goto ae
	}
	an = t
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 1
	b5 = m.G1
	if b5 == ar {
		L = s
		N = j
		O = g
		P = r
		Q = p
		R = H
		S = q
		T = ar
		goto b
	}
	h = aq
	goto v
aa:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	t = bJ
	goto ab
ah:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ap
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = t
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + ap
	aq = 0
	goto e
ac:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	am = bR
	goto ad
ae:
	m.StepsLeft = b - 1
	bS = Fn2999(m, t, 1864)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ah
	}
	an = bS
	goto af
ag:
	ao = 1
	aq = an<<(uint(ao)%32) | ao
	goto e
w:
	u = H
	goto x
z:
	m.StepsLeft = b - 1
	b9 = Fn4175(m, h)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		L = h
		N = j
		O = g
		P = r
		Q = p
		R = u
		S = q
		T = 2
		goto b
	}
	at = b9
	goto A
B:
	au = g + I
	av = int32(uint32(au*-862048943)>>15) | au*1520566272 ^ g
	aw = int32(uint32(av*461845907)>>21) | av*967612416
	ax = r - 1
	if ax != 0 {
		ai = I
		j = j + 4
		g = aw
		r = ax
		aj = u
		goto r
	}
	ay = aw
	goto C
E:
	az = 16
	aA = (int32(uint32(J)>>(uint(az)%32)) ^ J) * -2048144789
	aB = (int32(uint32(aA)>>13) ^ aA) * -1028477387
	aC = int32(uint32(aB)>>(uint(az)%32)) ^ aB
	K = 1
	m.StepsLeft = b
	return (int32(uint32(aC)>>(uint(K)%32))&1073741824|aC&1073741823)<<(uint(K)%32) | K
}
func Fn6350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, r, ag, ah, ai, aj, O, c, i, j, ak int32
	var al, am, an, ao, ap, aq, k, ar, g, as, at, P, Q, H, e, f int32
	var au, s, I, J, av, R, aw, ax, l, ay, S, az, T, d, aA, U int32
	var V, K, t, u, v, aB, w, L, N, aC, W, aD, aE, X, aF, Y int32
	var aG, Z, aa, n, h, o, p, aH, aI, aJ, x, q, y, z, aK, aL int32
	var aM, A, B, C, D, E, aN, aO, aP, aQ, aR, aS, F, aT, aU, aV int32
	var aW int64
	G = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	O = l0
	c = l1
	i = G
	j = G
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = G
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	H = g
	e = i
	f = j
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	J = H
m:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(k == R) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	l = J
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	K = l
	t = c
	u = e
	v = f
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	N = K
u:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	X = N
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	n = X
	h = t
	o = u
	p = v
b:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	x = n
	q = h
	y = o
	z = p
c:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	O = ag
	c = ah
	i = aj
	j = ai
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	k = aq
	goto g
h:
	g = O
	goto i
j:
	if g != 0 {
		n = g
		h = c
		o = i
		p = j
		goto b
	}
	if c&3 != 0 {
		n = g
		h = c
		o = i
		p = j
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		n = g
		h = c
		o = i
		p = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	H = Q
	e = Q
	f = P
	goto k
l:
	s = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18006144 {
		l = s
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if I != 0 {
		s = I
		goto G
	}
	J = I
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, e, 18006144)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = J
		B = c
		C = e
		D = f
		E = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = c + 20
	if f&1 != 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	T = az
I:
	d = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if d == 0 {
		x = l
		q = d
		y = e
		z = f
		goto c
	}
	if d&3 != 0 {
		x = l
		q = d
		y = e
		z = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&31 != 12 {
		x = l
		q = d
		y = e
		z = f
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	V = U & -2
	K = V
	t = d
	u = V
	v = U
	goto s
H:
	T = S
	goto I
t:
	w = K
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18005248 {
		X = w
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if L != 0 {
		w = L
		goto J
	}
	N = L
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, u, 18005248)
	a = m.M
	b = m.StepsLeft
	W = 1
	aD = m.G1
	if aD == W {
		A = N
		B = t
		C = u
		D = v
		E = W
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = t + 20
	if v&1 != 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aG
L:
	aW = *(*int64)(unsafe.Add(a, uint32(Z)))
	if aW == 0 {
		goto M
	}
	aa = 6
N:
	m.StepsLeft = b
	return aa
K:
	Z = Y
	goto L
M:
	aa = 0
	goto N
A:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16810807)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = n
		B = h
		C = o
		D = p
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn2296(m, q, 16781987)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		A = x
		B = q
		C = y
		D = z
		E = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, d, Z, aa, ab int32
	var ac, aT, aU, aV, aW, aX, aY, aZ, p, a0, a1, ad, a2, D, E, q int32
	var a3, ae, j, a4, af, ag, F, a5, r, G, H, a6, ah, I, a7, a8 int32
	var a9, ba, bb, k, bc, bd, be, bf, bg, J, K, s, ai, aj, bh, bi int32
	var bj, bk, bl, bm, bn, ak, bo, bp, L, al, bq, br, bs, N, O, bt int32
	var am, bu, bv, an, bw, bx, by, bz, bA, bB, bC, l, bD, bE, bF, ao int32
	var bG, c, bH, ap, bI, bJ, P, t, aq, Q, u, bK, v, bL, bM, bN int32
	var bO, bP, w, bQ, bR, bS, bT, e, f, n, ar, bU, bV, bW, bX, bY int32
	var bZ, b0, R, b1, g, b2, b3, as, at, au, x, y, b4, S, av, b5 int32
	var aw, b6, b7, b8, ax, b9, ay, z, A, ca, cb, T, cc, az, cd, ce int32
	var aA, aB, aC, aD, cf, cg, ch, ci, cj, ck, B, cl, cm, cn, aE, aF int32
	var co, aG, cp, cq, cr, U, cs, ct, cu, aH, C, cv, V, W, X, Y int32
	var cw, cx, cy, cz, cA, cB, o, cC, cD, cE int32
	var aI, cF int64
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	d = l0
	Z = h
	aa = h
	ab = h
	ac = h
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	p = h
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	D = Z
	E = aa
	q = ac
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	r = D
	G = E
	H = ab
n:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(p == ah) != 0 {
		goto o
	}
	c = G
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	Q = r
	u = H
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	aG = Q
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	U = aG
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
	aH = c
x:
	C = aH
a:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aO
	Z = aP
	aa = aS
	ab = aQ
	ac = aR
	goto h
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = Y
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	m.StepsLeft = b
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	p = aZ
	goto j
k:
	a1 = m.G0
	ad = a1 - 16
	m.G0 = ad
	a2 = *(*int32)(unsafe.Add(a, uint32(d+140)))
	D = a2
	E = 0
	q = ad
	goto l
m:
	if D != 0 {
		C = E
		goto a
	}
	ae = 0
	j = d + 132
	a4 = *(*int32)(unsafe.Add(a, _consts[52]))
	aI = *(*int64)(unsafe.Add(a, uint32(a4+192)))
	af = d + 152
	cF = *(*int64)(unsafe.Add(a, uint32(af)))
	if aI != cF {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == j {
		C = ae
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d+140))) = F
	a5 = *(*int32)(unsafe.Add(a, _consts[98]))
	r = a5
	G = F
	H = ag
	goto n
z:
	*(*int64)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(d+136))) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = j
	C = ae
	goto a
o:
	I = 0
	a7 = m.G1
	if a7 == 2 {
		goto A
	}
	J = r
	K = 24
	s = 18005248
	ai = I
	aj = I
B:
	bh = m.G1
	if bh == 2 {
		goto C
	}
	ak = I
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	N = ai
	O = aj
F:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(ak == am) != 0 {
		goto G
	}
	an = s
H:
	bw = m.G1
	if bw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		V = r
		W = G
		X = H
		Y = 0
		goto b
	}
	c = ao
	goto p
A:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = bc
	K = bd
	s = be
	ai = bg
	aj = bf
	goto B
J:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	ao = 0
	goto d
C:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto D
E:
	bp = m.G0
	L = bp - 16
	m.G0 = L
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	bq = *(*int32)(unsafe.Add(a, uint32(al+28)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+328)))
	N = bs
	O = L
	goto F
G:
	m.StepsLeft = b - 1
	bu = Fn2750(m, N, J, K, s)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto J
	}
	an = bu
	goto H
I:
	m.G0 = O + 16
	ao = an
	goto d
q:
	ap = c + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bI&1 == 0 {
		goto K
	}
	P = ap
L:
	t = P + 16
	*(*int32)(unsafe.Add(a, uint32(P+20))) = t
	aq = d + 144
	*(*int32)(unsafe.Add(a, uint32(aq))) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = t
	Q = t
	u = aq
	goto r
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	P = bJ
	goto L
s:
	v = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	e = c
	f = 18005248
	n = v
	ar = v
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	R = v
P:
	b1 = m.G1
	if b1 != 0 {
		goto Q
	}
	g = base.B2i32(e == 0)
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	au = v
	x = n
	y = g
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(R == aw) != 0 {
		goto W
	}
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	z = x
	A = y
c:
	ca = m.G1
	if ca == 0 {
		goto ab
	}
	T = f
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(R == 1) != 0 {
		goto ad
	}
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	co = m.G1
	if co == aF {
		V = Q
		W = c
		X = u
		Y = aF
		goto b
	}
	aG = aE
	goto t
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = bQ
	f = bR
	n = bT
	ar = bS
	goto N
f:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aD
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aB
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aE = 0
	goto e
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	R = b0
	goto P
Q:
	g = ar
	goto R
S:
	if g != 0 {
		z = n
		A = g
		goto c
	}
	if e&3 != 0 {
		z = n
		A = g
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3&31 != 12 {
		z = n
		A = g
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	at = as & -2
	au = at
	x = as
	y = at
	goto T
U:
	S = au
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == S {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if av != 0 {
		S = av
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2295(m, y, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aA = f
		aB = x
		aC = y
		aD = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ax = e + 20
	if x&1 != 0 {
		goto ah
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b9
ai:
	aE = ay
	goto e
ah:
	ay = ax
	goto ai
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	T = cb
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2296(m, e, T)
	a = m.M
	b = m.StepsLeft
	az = 1
	cd = m.G1
	if cd == az {
		aA = T
		aB = z
		aC = A
		aD = az
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cq | 8192
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	U = cr
	goto v
w:
	m.StepsLeft = b - 1
	ct = Fn6306(m, U, 3674, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		V = U
		W = c
		X = u
		Y = 2
		goto b
	}
	aH = ct
	goto x
y:
	m.G0 = q + 16
	m.StepsLeft = b
	return C
}
func Fn6495(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aT, aU, aV, aW, aX, p, aY, aZ, a0, a1, f, c, ai, aj, a2 int32
	var a3, a4, a5, a6, a7, a8, z, a9, ba, ak, A, l, bb, bc, bd, be int32
	var j, g, B, bf, al, bg, C, bh, am, D, bi, bj, bk, bl, bm, E int32
	var bn, bo, bp, u, n, an, bq, br, bs, bt, bu, bv, bw, ao, bx, by int32
	var ap, o, bz, aq, bA, bB, h, bC, ar, as, bD, bE, F, at, v, G int32
	var q, H, au, av, bF, I, bG, aw, J, bH, bI, bJ, bK, bL, bM, K int32
	var bN, bO, bP, ax, bQ, L, bR, w, bS, r, bT, bU, bV, bW, bX, d int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, s, N, O, P, Q, R, ay int32
	var S, T, b7, b8, b9, ca, cb, cc, cd, U, ce, cf, V, i, cg, az int32
	var ch, ci, W, cj, aA, aB, k, aC, X, Y, Z, ck, cl, aa, ab, ac int32
	var x, ad, ae, cm, cn, aD, co, aE, cp, aF, aG, aH, aI, cq, cr, cs int32
	var ct, cu, cv, e, cw, cx, cy, aJ, aK, cz, af, cA, cB, cC, aL, aM int32
	var cD, cE, cF, cG, cH, cI, t, cJ, cK, cL int32
	var cM, ag, ah, aN, aO, aP, aQ, aR, aS int64
	y = 0
	aT = m.G1
	if aT == 2 {
		goto l
	}
	f = l0
	c = l1
	ai = y
	aj = y
	ag = 0
m:
	a2 = m.G1
	if a2 == 2 {
		goto n
	}
	z = y
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	A = ai
	l = aj
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	g = c
	B = A
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	C = B
u:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(z == am) != 0 {
		goto v
	}
	L = C
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	w = L
	ah = ag
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(z == 1) != 0 {
		goto z
	}
	af = w
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
b:
	cB = m.G1
	if cB == 0 {
		goto C
	}
a:
	cC = m.G1
	if cC == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aY
	c = a1
	ai = aZ
	aj = a0
	ag = cM
	goto m
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aM
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	m.StepsLeft = b
	return
n:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	z = a8
	goto o
p:
	ba = m.G0
	ak = ba - 16
	m.G0 = ak
	A = base.B2i32(c == 0)
	l = ak
	goto q
r:
	if A != 0 {
		j = c
		goto c
	}
	if c&3 != 0 {
		j = c
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&31 != 15 {
		j = c
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bd != 3 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = be
c:
	if j&1 != 0 {
		goto G
	}
	g = j
	B = base.B2i32(j == 0)
	goto s
F:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(c)
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(j)
	goto a
t:
	if B != 0 {
		goto b
	}
	if g&2 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = base.B2i32(al&31 != 10)
	if al&31 != 10 {
		goto b
	}
	C = bg
	goto u
v:
	D = 0
	bi = m.G1
	if bi == 2 {
		goto H
	}
	u = g
	n = D
	an = D
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	ao = D
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	o = an
M:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(ao == aq) != 0 {
		goto N
	}
	h = u
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		aL = C
		aS = ag
		aM = 0
		goto e
	}
	L = ax
	goto w
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = bn
	n = bp
	an = bo
	goto I
Q:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	ax = 0
	goto f
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ao = bw
	goto K
L:
	by = m.G0
	ap = by - 16
	m.G0 = ap
	o = ap
	goto M
N:
	m.StepsLeft = b - 1
	bA = Fn4372(m, u)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto Q
	}
	h = bA
	goto O
P:
	if h&1 != 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as&16384 == 0 {
		goto S
	}
	F = h + 12
	at = int32(uint32(as)>>15) & 511
T:
	v = F
	G = at<<2 + F
U:
	q = G
	H = v - G
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(v) {
		goto W
	}
	au = 4
	av = q - au
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	if bF == 0 {
		q = av
		H = H + au
		goto V
	}
W:
	if q == v {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q-4)))
	aw = base.I32_clz(bG)
	if n != 0 {
		goto Y
	}
Z:
	J = 0 - (H + int32(uint32(aw)>>3))
g:
	m.G0 = o + 16
	ax = J
	goto f
R:
	ar = h >> 31
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h>>1 ^ ar - ar
	v = o + 12
	G = o + 16
	goto U
S:
	bD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = bD
	at = bE
	goto T
X:
	I = 0
	if n == I {
		J = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	J = I
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = aw & 7
	goto Z
x:
	if 8 < uint32(L) {
		goto b
	}
	w = l + 8
	ah = 1
	goto y
z:
	r = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	s = g
	N = w
	O = 1
	P = 8
	Q = r
	R = 64
	ay = r
	S = r
	T = r
ab:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	U = r
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	i = ay
af:
	cg = m.G1
	az = 0
	if base.B2i32(cg == az)|base.B2i32(U == az) != 0 {
		goto ag
	}
	W = s
ah:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	x = W
	ad = S
	ae = T
aj:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(U == 1) != 0 {
		goto ak
	}
	aE = x
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = 1
	cz = m.G1
	if cz == aK {
		aL = w
		aS = ah
		aM = aK
		goto e
	}
	af = aJ
	goto A
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 36
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bY
	N = b6
	O = bZ
	P = b0
	Q = b1
	R = b2
	ay = b3
	S = b4
	T = b5
	goto ab
i:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aI
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aH
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 36
	aJ = 0
	goto h
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	U = cd
	goto ad
ae:
	cf = m.G0
	V = cf - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = s
	i = V
	goto af
ag:
	m.StepsLeft = b - 1
	ch = Fn4372(m, s)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aF = s
		aG = S
		aH = T
		aI = 0
		goto i
	}
	W = ch
	goto ah
ai:
	aA = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	aB = 1
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k&aB != 0 {
		goto an
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y&8192 != 0 {
		goto ao
	}
	Z = -1
ap:
	if Y&16384 == 0 {
		goto aq
	}
	aa = int32(uint32(Y)>>15) & 511
	ab = Z
	ac = k + 12
j:
	x = ac
	ad = aa
	ae = ab
	goto aj
an:
	aC = 1
	X = k >> 31
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k>>(uint(aC)%32) ^ X - X
	aa = aB
	ab = X | aC
	ac = i + 8
	goto j
ao:
	Z = 1
	goto ap
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cl = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aa = ck
	ab = Z
	ac = cl
	goto j
ak:
	m.StepsLeft = b - 1
	cn = Fn1549(m, ae, x, ad, N, O, P, Q, R)
	a = m.M
	b = m.StepsLeft
	aD = 1
	co = m.G1
	if co == aD {
		aF = x
		aG = ad
		aH = ae
		aI = aD
		goto i
	}
	aE = cn
	goto al
am:
	m.G0 = i + 16
	aJ = aE
	goto h
B:
	switch af + 1 {
	case 0:
		goto ar
	case 1:
		aR = ah
		goto k
	default:
	}
	if af != 1 {
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if 4611686018427387903 < uint64(aP) {
		goto d
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = aP<<(uint(aQ)%64) | aQ
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
	goto a
d:
	aR = base.I64_extend_i32_u(g)
	goto k
ar:
	aN = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if 4611686018427387904 < uint64(aN) {
		goto d
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = aO - aN<<(uint(aO)%64)
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(g)
	goto a
D:
	m.G0 = l + 16
	goto E
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, f, F int32
	var k, g, P, Q, l, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, R int32
	var aL, n, c, aM, o, aN, S, aO, aP, G, aQ, T, aR, aS, p, aT int32
	var q, aU, i, aV, aW, aX, aY, aZ, r, a0, a1, a2, a3, s, U, V int32
	var W, a4, a5, a6, a7, a8, a9, ba, X, bb, bc, H, Y, Z, aa, ab int32
	var ac, bd, t, be, ad, u, ae, v, bf, af, bg, ag, ah, ai, aj, ak int32
	var bh, I, J, bi, al, bj, bk, bl, bm, bn, bo, bp, bq, w, br, bs int32
	var bt, am, bu, an, bv, bw, x, y, bx, by, bz, K, bA, L, bB, bC int32
	var z, N, bD, bE, bF, ao, bG, bH, bI, A, bJ, bK, O, bL, ap, bM int32
	var bN, bO, B, C, D, E, bP, bQ, bR, bS, bT, bU, e, bV, bW, bX int32
	j = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	f = l0
	F = l1
	k = l2
	g = l3
	P = j
	Q = j
	l = j
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = j
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	n = P
	c = Q
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	o = n
n:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(h == S) != 0 {
		goto o
	}
	G = o
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
r:
	T = G
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	p = T
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	q = p
w:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	an = q
z:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	x = an
	y = l
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	K = f
D:
	bA = m.G1
	if bA != 0 {
		goto E
	}
	L = base.B2i32(K == 0)
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
	z = L
	N = x
H:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	ao = z
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
b:
	bH = m.G1
	if bH == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = av
	F = aB
	k = aw
	g = ax
	P = ay
	Q = az
	l = aA
	goto h
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = E
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
	m.StepsLeft = b
	return
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = aI
	goto j
k:
	aK = m.G0
	R = aK - 16
	m.G0 = R
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	n = aL
	c = R
	goto l
m:
	if n != 0 {
		T = n
		goto s
	}
	o = k + 1
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn2812(m, o, 4)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		B = f
		C = o
		D = l
		E = 0
		goto a
	}
	G = aO
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[36]))
	p = aS
	goto u
v:
	if p != 0 {
		an = p
		goto z
	}
	q = c + 8
	goto w
x:
	i = 0
	aV = m.G1
	if aV == 2 {
		goto N
	}
	s = q
	U = i
	V = i
	W = i
O:
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	X = i
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	ad = i
	u = U
	ae = V
	v = W
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	J = ae
U:
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(X == al) != 0 {
		goto V
	}
c:
	bk = m.G1
	if bk == 0 {
		goto W
	}
d:
	am = 1
	bu = m.G1
	if bu == am {
		B = f
		C = q
		D = l
		E = am
		goto a
	}
	goto y
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a0
	U = a3
	V = a1
	W = a2
	goto O
X:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	goto d
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	X = ba
	goto Q
R:
	bc = m.G0
	H = bc - 16
	m.G0 = H
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	Z = *(*int32)(unsafe.Add(a, _consts[36]))
	if Z != 0 {
		t = Z
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if ac == ab {
		t = ab
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	t = bd
e:
	be = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	ad = base.B2i32(t != be)
	u = H
	ae = t
	v = Y
	goto S
T:
	if ad == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, _consts[36]))
	if ah != 0 {
		I = ah
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ai
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if ak == aj {
		I = aj
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	I = bh
f:
	J = I
	goto U
Y:
	af = v + 48
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bg + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	goto c
V:
	m.StepsLeft = b - 1
	Fn7358(m, J, v, s)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto X
	}
	goto c
W:
	m.G0 = u + 16
	goto d
A:
	bw = *(*int32)(unsafe.Add(a, _consts[107]))
	x = bw
	y = c + 12
	goto B
C:
	m.StepsLeft = b - 1
	by = Fn5738(m, x, f, y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		B = f
		C = x
		D = y
		E = 2
		goto a
	}
	K = by
	goto D
E:
	L = K
	goto F
G:
	if L != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = bC
	N = c + 12
	goto H
I:
	m.StepsLeft = b - 1
	bE = Fn5738(m, z, F, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = z
		C = N
		D = y
		E = 3
		goto a
	}
	ao = bE
	goto J
K:
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
L:
	bI = *(*int32)(unsafe.Add(a, _consts[36]))
	if bI == 0 {
		goto Z
	}
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bN+k<<2))) = bO
	m.G0 = c + 16
	goto M
Z:
	A = *(*int32)(unsafe.Add(a, _consts[52]))
	bJ = *(*int32)(unsafe.Add(a, uint32(A+184)))
	bK = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if bJ == bK {
	}
	O = A + 48
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = bL - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ap
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if bM == 0 {
		goto ab
	}
ac:
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(A+44))) = 0
	goto ac
}
func Fn6620(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, d, v, w, x, ad int32
	var ae, af, ag, ah, ai, aj, e, ak, B, al, am, b, an, C, g, q int32
	var ao, D, ap, aq, E, ar, y, as, F, at, G, r, f, au, H, av int32
	var aw, I, s, ax, ay, az, J, K, aA, aB, L, h, N, O, aC, aD int32
	var aE, z, aF, A, aG, aH, P, t, Q, R, aI, aJ, aK, S, aL, aM int32
	var i, j, k, l, n, aN, aO, aP, aQ, aR, aS, u, aT, aU, aV int32
	var T int64
	o = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	d = l0
	v = o
	w = o
	x = o
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	e = o
e:
	ak = m.G1
	B = 0
	if base.B2i32(ak == B)|base.B2i32(e == B) != 0 {
		goto f
	}
	b = w
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	g = v
	q = x
i:
	ao = m.G1
	if q != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
	F = g
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	r = F
	f = q
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	s = r
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	J = s
s:
	K = J
t:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto u
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = T
	L = *(*int32)(unsafe.Add(a, uint32(d+36)))
	h = L
	N = base.B2i32(L < 9)
v:
	if N != 0 {
		goto w
	}
	O = 1
x:
	if O != 0 {
		goto y
	}
	A = h
z:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+40)))
	t = P
	Q = base.B2i32(P < 9)
B:
	if Q != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = Z
	v = ac
	w = aa
	x = ab
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = c
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = aj
	goto e
f:
	m.StepsLeft = c - 1
	al = Fn2867(m, 72)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		i = d
		j = v
		k = w
		l = x
		n = 0
		goto a
	}
	b = al
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = *(*int32)(unsafe.Add(a, uint32(d+48)))
	g = C
	q = base.B2i32(uint32(C) < 9)
	goto i
j:
	D = ao
	goto k
l:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	y = g
I:
	as = m.G1
	if as == 0 {
		goto J
	}
K:
	F = y
	goto m
H:
	m.StepsLeft = c - 1
	aq = Fn2867(m, g)
	a = m.M
	c = m.StepsLeft
	E = 1
	ar = m.G1
	if ar == E {
		i = d
		j = g
		k = b
		l = q
		n = E
		goto a
	}
	y = aq
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto K
n:
	G = *(*int32)(unsafe.Add(a, uint32(d+52)))
	r = base.B2i32(G == 0)
	f = G
	goto o
p:
	if r != 0 {
		K = r
		goto t
	}
	H = b - -64
	av = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if 9 <= uint32(av) {
		goto L
	}
	I = H
M:
	s = I
	goto q
L:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aw
	goto M
r:
	m.StepsLeft = c - 1
	ay = m.T0[f].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		i = d
		j = s
		k = b
		l = f
		n = 2
		goto a
	}
	J = ay
	goto s
u:
	h = K
	N = f
	goto v
w:
	O = aA
	goto x
y:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	z = h
O:
	aF = m.G1
	if aF == 0 {
		goto P
	}
Q:
	A = z
	goto z
N:
	m.StepsLeft = c - 1
	aD = Fn2867(m, h)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		i = d
		j = h
		k = b
		l = f
		n = 3
		goto a
	}
	z = aD
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	goto Q
A:
	t = d
	Q = A
	goto B
C:
	R = aG
	goto D
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	S = t
S:
	aL = m.G1
	if aL == 0 {
		goto T
	}
U:
	goto F
R:
	m.StepsLeft = c - 1
	aJ = Fn2867(m, t)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = t
		j = A
		k = b
		l = f
		n = 4
		goto a
	}
	S = aJ
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto U
G:
	m.StepsLeft = c
	return b
}
func Fn6841(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, aq, ar, as, at, au, e, av, aw, ax, ay, az, aA, b, H, I int32
	var t, J, u, aB, aC, aD, aE, aF, aG, aH, v, aI, aJ, K, L, w int32
	var l, j, aK, k, aL, N, O, aM, n, o, x, aN, y, P, z, aO int32
	var Q, A, aP, aQ, aR, aS, aT, R, aU, aV, S, T, aW, aX, aY, aZ int32
	var a0, a1, a2, U, a3, a4, V, a5, p, q, a6, a7, W, r, a8, X int32
	var a9, ba, Y, B, bb, bc, bd, be, bf, bg, bh, Z, bi, bj, bk, aa int32
	var bl, f, bm, bn, ab, ac, bo, g, C, bp, ad, bq, s, D, E, br int32
	var bs, ae, bt, af, bu, bv, ag, h, ah, bw, ai, F, G, bx, by, aj int32
	var ak, bz, al, am, an, ao, ap, bA, bB, bC, bD, bE, bF, i, bG, bH int32
	var bI int32
	d = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	b = l0
	H = d
	I = d
	t = d
	J = d
	u = d
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	v = d
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	w = H
	l = I
	j = J
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	o = w
	x = t
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	z = o
q:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(v == Q) != 0 {
		goto r
	}
	f = l
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	g = z
	C = x
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	s = f
	D = C
	E = u
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(v == 1) != 0 {
		goto x
	}
	af = s
y:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	ag = g
A:
	h = ag
a:
	if h != 0 {
		goto B
	}
	ah = b + 16
C:
	bw = m.G1
	if bw != 0 {
		goto D
	}
	ai = ah
E:
	F = h
	G = ai
c:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	aj = F
G:
	ak = aj
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = av
	H = aw
	I = aA
	t = ax
	J = ay
	u = az
	goto i
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
	m.StepsLeft = c
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	v = aH
	goto k
l:
	aJ = m.G0
	K = aJ - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	w = base.B2i32(L&8223 != 8194)
	l = L
	j = K
	goto m
n:
	if w != 0 {
		n = t
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+68)))
	aL = base.B2i32(k == 0)
	if k == 0 {
		n = aL
		goto b
	}
	N = k & 3
	if N != 0 {
		n = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = base.B2i32(O&30 == 2)
	if O&30 == 2 {
		ak = k
		goto H
	}
	n = aM
b:
	o = base.B2i32(l&65536 == 0)
	x = n
	goto o
p:
	if o == 0 {
		goto J
	}
	P = o
K:
	F = P
	G = b + 16
	goto c
L:
	z = y
	goto q
J:
	y = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if y != 0 {
		goto L
	}
	P = y
	goto K
r:
	A = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	S = A
	T = A
N:
	aW = m.G1
	if aW == 2 {
		goto O
	}
	U = A
P:
	a3 = m.G1
	if a3 == 0 {
		goto Q
	}
	p = S
	q = T
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	r = p
T:
	a8 = m.G1
	X = 0
	if base.B2i32(a8 == X)|base.B2i32(U == X) != 0 {
		goto U
	}
	Y = r
V:
	B = Y
e:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G1
	if bl == 1 {
		al = z
		am = l
		an = x
		ao = u
		ap = 0
		goto d
	}
	f = aa
	goto s
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = aU
	T = aV
	goto N
X:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = q
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	aa = 0
	goto f
O:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = a2
	goto P
Q:
	a4 = m.G0
	V = a4 - 16
	m.G0 = V
	a5 = *(*int32)(unsafe.Add(a, _consts[43]))
	p = a5
	q = V
	goto R
S:
	if p == 0 {
		goto Y
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a7 == 0 {
		B = p
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	r = W
	goto T
Y:
	B = 18634480
	goto e
U:
	m.StepsLeft = c - 1
	a9 = Fn7137(m, r)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto X
	}
	Y = a9
	goto V
W:
	m.G0 = q + 16
	aa = B
	goto f
t:
	if f == 0 {
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bn != 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if ab == 0 {
		F = ab
		G = b + 16
		goto c
	}
g:
	ac = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	g = ac
	C = base.B2i32(bo&1 == ac)
	goto u
v:
	if C != 0 {
		h = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ad == 0 {
		h = g
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	s = bq
	D = ad
	E = j + 12
	goto w
x:
	m.StepsLeft = c - 1
	bs = Fn5738(m, D, s, E)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bt = m.G1
	if bt == ae {
		al = g
		am = s
		an = D
		ao = E
		ap = ae
		goto d
	}
	af = bs
	goto y
z:
	if af == 0 {
		h = g
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = bv
	goto A
B:
	ah = h
	goto C
D:
	ai = b
	goto E
F:
	by = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aj = by
	goto G
I:
	m.G0 = j + 16
	m.StepsLeft = c
	return ak
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, c, D, g, ag int32
	var ah, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, ai, E, F, a0, a1 int32
	var G, a2, aj, a3, a4, l, a5, ak, f, a6, a7, al, am, an, ao, d int32
	var n, a8, h, Y, o, H, a9, ap, ba, aq, bb, bc, I, bd, be, bf int32
	var ar, as, at, au, av, bg, J, aw, K, Z, bh, bi, L, bj, ax, aa int32
	var bk, bl, bm, bn, bo, q, bp, bq, br, bs, bt, i, j, r, ay, az int32
	var bu, bv, bw, bx, by, bz, bA, s, bB, bC, aA, bD, e, N, bE, aB int32
	var bF, O, bG, aC, bH, bI, aD, bJ, bK, bL, t, u, bM, bN, aE, bO int32
	var ab, bP, P, bQ, bR, bS, ac, ad, ae, bT, aF, af, aG, bU, bV, bW int32
	var Q, R, S, T, bX, bY, bZ, b0, b1, b2, v, b3, b4, b5, b6, b7 int32
	var U, V, w, W, b8, b9, ca, x, y, z, A, B, cb, cc, cd, ce int32
	var cf, cg, C, ch, ci, cj int32
	X = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	c = l0
	D = l1
	g = l2
	ag = X
	ah = X
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	k = X
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	E = ag
	F = ah
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	G = D
l:
	a2 = m.G1
	aj = 0
	if base.B2i32(a2 == aj)|base.B2i32(k == aj) != 0 {
		goto m
	}
	l = G
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	f = l
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	ao = E
r:
	d = f
	n = ao
c:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	o = g
	H = n
t:
	a9 = m.G1
	if H != 0 {
		goto u
	}
	ap = 1
v:
	if ap != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc != 0 {
		goto y
	}
	I = F + 15
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ar = c
B:
	as = ar
	at = d
	au = o
	av = I
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	J = as
	aw = at
	K = au
	Z = av
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	L = aw
G:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	U = J
	V = L
	w = K
	W = Z
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aM
	D = aQ
	g = aN
	ag = aO
	ah = aP
	goto f
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = B
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = F
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto h
i:
	aZ = m.G0
	ai = aZ - 16
	m.G0 = ai
	E = base.B2i32(D != 18)
	F = ai
	goto j
k:
	if E != 0 {
		f = D
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	G = a1
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn6760(m, G, c, 10)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		x = c
		y = G
		z = g
		A = E
		B = 0
		goto a
	}
	l = a3
	goto n
o:
	ak = base.B2i32(l != 10)
	if l != 10 {
		d = l
		n = ak
		goto c
	}
	as = c
	at = l
	au = g
	av = ak
	goto C
q:
	a7 = base.B2i32(f == 0)
	if f == 0 {
		d = f
		n = a7
		goto c
	}
	al = f & 3
	if al != 0 {
		d = f
		n = al
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	an = base.B2i32(am&1 == 0)
	if am&1 == 0 {
		J = c
		aw = f
		K = g
		Z = an
		goto E
	}
	ao = an
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		U = c
		V = d
		w = h
		W = n
		goto d
	}
	if h&3 != 0 {
		U = c
		V = d
		w = h
		W = n
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y&2048 != 0 {
		U = c
		V = d
		w = h
		W = Y
		goto d
	}
	o = h
	H = base.B2i32(Y&16415 != 16389)
	goto t
u:
	ap = a9
	goto v
w:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto N
	}
O:
	goto x
N:
	m.StepsLeft = b - 1
	Fn5838(m, o)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bb = m.G1
	if bb == aq {
		x = c
		y = d
		z = o
		A = H
		B = aq
		goto a
	}
	goto O
y:
	I = H
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn6776(m, o, c, d, I)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		x = c
		y = d
		z = o
		A = I
		B = 2
		goto a
	}
	ar = be
	goto B
D:
	m.G0 = F + 16
	m.StepsLeft = b
	return 0
F:
	bi = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = bi
	goto G
H:
	ax = 2
	aa = 0
	bk = m.G1
	if bk == ax {
		goto P
	}
	i = L
	j = J
	r = ax
	ay = aa
	az = aa
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	s = aa
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	e = ay
	N = az
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	O = N
W:
	bG = m.G1
	aC = 0
	if base.B2i32(bG == aC)|base.B2i32(s == aC) != 0 {
		goto X
	}
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	aD = O
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	t = j
	u = aD
ac:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(s == 1) != 0 {
		goto ad
	}
	ab = i
ae:
	bP = m.G1
	if bP == 0 {
		goto af
	}
	P = ab
ag:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto ah
	}
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	ac = P
	ad = t
	ae = u
ak:
	bT = m.G1
	if bT == 0 {
		goto al
	}
	af = ac
	aG = ad
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(s == 3) != 0 {
		goto an
	}
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
	}
aq:
	b6 = m.G1
	if b6 == 1 {
		x = J
		y = L
		z = K
		A = Z
		B = 3
		goto a
	}
	goto I
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	br = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = bp
	j = bt
	r = bq
	ay = br
	az = bs
	goto Q
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	goto aq
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	s = bA
	goto S
T:
	bC = m.G0
	aA = bC - 48
	m.G0 = aA
	m.StepsLeft = b - 1
	bD = Fn6226(m, j)
	a = m.M
	b = m.StepsLeft
	e = aA
	N = bD
	goto U
V:
	if N != 0 {
		aD = N
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	bF = Fn6225(m, j)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		ac = i
		ad = j
		ae = aB
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	O = aB
	goto W
X:
	m.StepsLeft = b - 1
	Fn4948(m, O, r, 16811340, e)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Q = i
		R = j
		S = O
		T = 0
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bK = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	bL = Fn6203(m, j)
	a = m.M
	b = m.StepsLeft
	t = bL
	u = bK
	goto ac
ad:
	m.StepsLeft = b - 1
	bN = Fn6702(m, i)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bO = m.G1
	if bO == aE {
		Q = i
		R = t
		S = u
		T = aE
		goto b
	}
	ab = bN
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	P = e + 32
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4948(m, u, r, 16940986, P)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Q = P
		R = t
		S = u
		T = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	aF = Fn6203(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aF
	af = e + 16
	aG = aF
	goto am
an:
	m.StepsLeft = b - 1
	Fn4948(m, ae, r, 16811194, af)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		Q = af
		R = aG
		S = ae
		T = 3
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn2379(m, w)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		x = U
		y = V
		z = w
		A = W
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, Y, Z, s, aa, g, t, ab, ac, ad, u, h int32
	var v, ae, af, ag, w, x, c, y, j, k, l, n, e, z, f, ah int32
	var ai, A, B, d, C, D, o, E, p, F, G, q, H, I, aj, J int32
	var K, ak, al, am, an, ao, ap, aq, L, ar, as, at, au, av, aw, ax int32
	var N, ay, az, O, P, r, aA, Q, R, aB, aC, aD, aE, aF, aG, aH int32
	var S, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var i int64
	T = m.G1
	if T == 2 {
		goto d
	}
	s = 0
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
g:
	aj = m.G1
	J = 0
	if base.B2i32(aj == J)|base.B2i32(s == J) != 0 {
		goto h
	}
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	m.StepsLeft = b
	return
k:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = Z
	goto e
f:
	g = l3
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != 3 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	g = ad
	goto l
a:
	h = l3
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v != 3 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+20)))
	h = ag
	goto n
p:
	u = 10
	goto a
m:
	if t == 2 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
	u = ab
	goto a
b:
	x = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	y = 28
	j = c - y
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	e = *(*int32)(unsafe.Add(a, uint32(n+x)))
	z = 2
	f = l + e<<(uint(z)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(n+k)))
	if uint32(f+ah<<(uint(z)%32)+y) < uint32(j) {
		goto q
	}
	goto g
r:
	w = 1
	goto b
o:
	if v == 2 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	w = ae | 1
	goto b
q:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if e <= 0 {
		goto c
	}
	A = e & 7
	B = 0
	if 8 <= uint32(e) {
		goto s
	}
	E = B
t:
	p = l + E<<2
	F = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	G = F - 1
	if G != 0 {
		p = p + 4
		F = G
		goto u
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	q = 8
	H = f + q
	*(*int32)(unsafe.Add(a, uint32(H))) = 2004287521
	*(*int32)(unsafe.Add(a, uint32(f+4))) = w
	*(*int64)(unsafe.Add(a, uint32(c-q))) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	I = 12
	*(*int32)(unsafe.Add(a, uint32(c-I))) = H
	*(*int32)(unsafe.Add(a, uint32(c-20))) = l1
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + I
	*(*int32)(unsafe.Add(a, uint32(c-16))) = u
	*(*int32)(unsafe.Add(a, uint32(l0+q))) = j
	m.StepsLeft = b
	return
s:
	d = l
	C = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d+24))) = i
	*(*int64)(unsafe.Add(a, uint32(d+16))) = i
	D = 8
	*(*int64)(unsafe.Add(a, uint32(d+D))) = i
	o = C + D
	if e&2147483640 != o {
		d = d + 32
		C = o
		goto v
	}
	if A == 0 {
		goto c
	}
	E = o
	goto t
h:
	K = 0
	ak = m.G1
	if ak == 2 {
		goto w
	}
	L = K
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	N = K
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	r = L
B:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(N == Q) != 0 {
		goto C
	}
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
F:
	aN = m.G1
	if aN == 1 {
		goto k
	}
	goto i
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	L = aq
	goto x
G:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + S
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = r
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + S
	goto F
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ax
	goto z
A:
	az = m.G0
	O = az - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	r = P
	goto B
C:
	R = 1
	m.StepsLeft = b - 1
	Fn6871(m, r, R)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == R {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, P, Q, R, S, T, b, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, g, h, d, i, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, al, am, an, ao, ap, aq, ar int32
	var L, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x, aH, N int32
	var aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, c, aR, aS, aT int32
	e = 0
	P = m.G1
	if P == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
b:
	al = m.G1
	if al == 2 {
		goto c
	}
	L = e
d:
	as = m.G1
	if as == 0 {
		goto e
	}
	j = d
	k = y
	l = z
	n = A
	o = B
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	x = K
f:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(L == N) != 0 {
		goto g
	}
	O = g
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 68
	T = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = U
	h = V
	d = W
	i = X
	y = ak
	z = Y
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
	I = ah
	J = ai
	K = aj
	goto b
j:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 68
	m.StepsLeft = f
	return 0
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	L = ar
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+20)))
	az = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+52)))
	j = aG
	k = aF
	l = at
	n = au
	o = av
	p = aw
	q = ax
	r = ay
	s = az
	t = aA
	u = aB
	v = aC
	w = aD
	x = aE
	goto f
g:
	m.StepsLeft = f - 1
	aI = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, x, k, j)
	a = m.M
	f = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto j
	}
	O = aI
	goto h
i:
	m.StepsLeft = f
	return O
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, Q, R, S, T, U, b, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, g, y, c, h, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, am, an, ao, ap, aq, ar, as int32
	var N, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var aJ, O, aK, aL, P, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	e = 0
	Q = m.G1
	if Q == 2 {
		goto a
	}
	g = l0
	y = l1
	c = l2
	h = l3
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	N = e
d:
	at = m.G1
	if at == 0 {
		goto e
	}
	i = y
	j = c
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
f:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(N == O) != 0 {
		goto g
	}
	P = g
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 68
	U = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = V
	y = W
	c = X
	h = Y
	z = al
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
	I = ah
	J = ai
	K = aj
	L = ak
	goto b
j:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 68
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	N = as
	goto d
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	i = au
	j = aI
	k = aH
	l = av
	n = aw
	o = ax
	p = ay
	q = az
	r = aA
	s = aB
	t = aC
	u = aD
	v = aE
	w = aF
	x = aG
	goto f
g:
	m.StepsLeft = f - 1
	aK = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, w, x, k, j)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto j
	}
	P = aK
	goto h
i:
	m.StepsLeft = f
	return P
}
func Fn7412(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, r, aD, aE, aF, aG, aH, E, F, G, H int32
	var d, aI, aJ, aK, aL, aM, aN, aO, f, aP, ad, y, aQ, aR, aS, aT int32
	var aU, s, aV, aW, aX, aY, aZ, I, J, z, ae, af, a0, a1, a2, a3 int32
	var a4, a5, a6, ag, a7, a8, K, ah, a9, ba, bb, L, N, bc, ai, bd int32
	var be, aj, bf, bg, bh, bi, bj, bk, bl, t, bm, bn, bo, ak, bp, c int32
	var bq, O, br, al, bs, am, u, P, e, bt, Q, bu, bv, bw, bx, by int32
	var R, bz, bA, bB, S, T, U, bC, bD, bE, bF, bG, bH, bI, V, bJ int32
	var an, bK, bL, W, bM, bN, ao, bO, i, bP, ap, aq, bQ, bR, bS, bT int32
	var bU, bV, X, bW, bX, bY, ar, as, bZ, g, b0, b1, b2, b3, j, b4 int32
	var b5, at, au, Y, v, w, b6, A, Z, aa, b7, b8, b9, ab, ca, cb int32
	var av, cc, cd, ce, cf, cg, ch, ci, cj, ck, ac, cl, cm, cn, co, cp int32
	var cq, cr, cs, aw, ct, cu, cv, cw, cx, cy, cz, ax, cA, cB, cC, cD int32
	var cE, cF, cG, B, C, D, cH, cI, cJ, k, l, n, o, p, q, cK int32
	var cL, cM, cN, cO, cP, x, cQ, cR, cS int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	E = h
	F = h
	G = h
	H = h
	d = h
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	f = h
j:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(f == ad) != 0 {
		goto k
	}
	c = F
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	u = E
	P = G
	e = H
n:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	g = P
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
t:
	b3 = m.G1
	if b3 != 0 {
		goto u
	}
	j = base.B2i32(c == 0)
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	Y = j
	v = g
	w = d
x:
	b6 = m.G1
	if b6 == 0 {
		goto y
	}
	aa = Y
z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ab = aa
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	B = ab
	C = v
	D = w
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	cJ = m.G1
	if cJ == 0 {
		goto L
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
	r = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = aD
	F = aH
	G = aE
	H = aF
	d = aG
	goto h
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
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
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto M
	}
	I = y
	J = 8
	z = 18012340
	ae = y
	af = y
N:
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	ag = y
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	L = ae
	N = af
R:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(ag == ai) != 0 {
		goto S
	}
	aj = z
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		k = E
		l = F
		n = G
		o = H
		p = d
		q = 0
		goto a
	}
	c = ak
	goto l
M:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	I = aV
	J = aW
	z = aX
	ae = aZ
	af = aY
	goto N
V:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ak = 0
	goto c
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ag = a6
	goto P
Q:
	a8 = m.G0
	K = a8 - 16
	m.G0 = K
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+328)))
	L = bb
	N = K
	goto R
S:
	m.StepsLeft = b - 1
	bd = Fn2750(m, L, I, J, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto V
	}
	aj = bd
	goto T
U:
	m.G0 = N + 16
	ak = aj
	goto c
m:
	O = c + 20
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	al = br & 1
	if al != 0 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	am = bs
X:
	u = am
	P = al
	e = O
	goto n
W:
	am = O
	goto X
o:
	Q = 0
	bu = m.G1
	if bu == 2 {
		goto Y
	}
	S = 18012404
	T = Q
	U = Q
Z:
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	V = Q
ab:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(V == an) != 0 {
		goto ac
	}
	W = U
ad:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(V == 1) != 0 {
		goto ae
	}
	i = T
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bZ = m.G1
	if bZ == as {
		k = u
		l = c
		n = P
		o = e
		p = d
		q = as
		goto a
	}
	g = ar
	goto p
Y:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = bz
	T = bB
	U = bA
	goto Z
e:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aq
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ap
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	ar = 0
	goto d
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	V = bI
	goto ab
ac:
	m.StepsLeft = b - 1
	bK = Fn2867(m, 48)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ap = U
		aq = 0
		goto e
	}
	W = bK
	goto ad
ae:
	m.StepsLeft = b - 1
	bN = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bO = m.G1
	if bO == ao {
		ap = W
		aq = ao
		goto e
	}
	i = bN
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(i))) = 770
	ar = i
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto r
s:
	m.StepsLeft = b - 1
	Fn2753(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = u
		l = c
		n = g
		o = e
		p = d
		q = 2
		goto a
	}
	goto t
u:
	j = u
	goto v
w:
	if j != 0 {
		B = j
		C = g
		D = d
		goto b
	}
	if c&3 != 0 {
		B = j
		C = g
		D = d
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&31 != 12 {
		B = j
		C = g
		D = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	Y = au
	v = au
	w = at
	goto x
y:
	A = Y
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18012340 {
		ab = A
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if Z != 0 {
		A = Z
		goto ah
	}
	aa = Z
	goto z
A:
	m.StepsLeft = b - 1
	Fn2295(m, v, 18012340)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = aa
		l = c
		n = v
		o = e
		p = w
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if w&1 != 0 {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	av = cb
aj:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(av+4))) = uint8(cc)
	goto F
ai:
	av = e
	goto aj
G:
	ce = m.G1
	if ce == 2 {
		goto ak
	}
	ac = c
al:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto am
	}
	aw = 0
an:
	if base.B2i32(cl == 0)|base.B2i32(aw == 0) != 0 {
		goto ao
	}
ap:
	cu = m.G1
	if cu == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		k = ab
		l = c
		n = v
		o = e
		p = w
		q = 4
		goto a
	}
	goto H
ak:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ac = ck
	goto al
aq:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + ax
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ac
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + ax
	goto f
am:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aw = cs
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4905(m, ac)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aq
	}
	goto ap
I:
	m.StepsLeft = b
	return c
J:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16822793)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = B
		l = c
		n = C
		o = e
		p = D
		q = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, q, d, l int32
	var I, J, h, ax, ay, az, aA, aB, aC, aD, C, aE, K, r, c, aF int32
	var L, N, n, e, D, aG, s, t, E, o, O, u, f, P, i, aH int32
	var aI, F, Q, R, v, aJ, S, aK, aL, T, aM, aN, U, w, p, aO int32
	var x, aP, G, V, W, X, Y, Z, aQ, y, z, A, B, aR, aa, aS int32
	var aT, aU, aV, aW, aX, aY, ab, aZ, a0, a1, a2, a3, a4, a5, ac, a6 int32
	var a7, H, a8, ad, ae, a9, ba, bb, bc, bd, be, bf, bg, af, bh, bi int32
	var bj, bk, bl, ag, bm, bn, ah, ai, aj, ak, al, bo, bp, bq, br, bs int32
	var bt, j, bu, bv, bw int32
	_ = a9
	k = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	q = l0
	d = l1
	l = l2
	I = k
	J = k
	h = k
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	C = k
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	r = I
	c = J
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = l
	e = r
	D = k
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	u = n
	f = e
	P = D
	i = h
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
p:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(C == S) != 0 {
		goto q
	}
	T = f
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	U = c
t:
	w = T
	p = U
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	V = p
w:
	W = u
	X = w
	Y = V
	Z = i
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	y = W
	z = X
	A = Y
	B = Z
a:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(C == 1) != 0 {
		goto z
	}
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = ar
	d = aw
	l = as
	I = at
	J = au
	h = av
	goto f
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = al
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	C = aD
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	r = base.B2i32(uint32(K^-1) < uint32(l))
	c = K
	goto j
k:
	if r != 0 {
		y = l
		z = r
		A = c
		B = h
		goto a
	}
	L = l + c
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = N
	e = L
	D = base.B2i32(uint32(L) <= uint32(N))
	goto l
m:
	if D != 0 {
		W = n
		X = e
		Y = c
		Z = h
		goto x
	}
	if n != 0 {
		goto C
	}
	s = 4
D:
	if uint32(s) < uint32(e) {
		goto E
	}
	o = s
F:
	if 1073741824 <= uint32(o) {
		y = o
		z = e
		A = c
		B = h
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	u = o
	f = O
	P = base.B2i32(O == 0)
	i = o << 2
	goto n
C:
	s = n
	goto D
E:
	t = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		y = t
		z = e
		A = c
		B = h
		goto a
	}
	E = t << 1
	if uint32(E) < uint32(e) {
		t = E
		goto G
	}
	o = E
	goto F
o:
	if P != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Q = aI - F
	R = f + F
	v = (-12 - R) & 3
	if uint32(Q) < uint32(v) {
		goto c
	}
	if !(uint32(Q-v) < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = v + (i + F)
		w = v + (R + 12)
		p = c
		goto u
	}
c:
	goto p
q:
	m.StepsLeft = b - 1
	aK = Fn7452(m, q, i, 4)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		ah = u
		ai = f
		aj = c
		ak = i
		al = 0
		goto b
	}
	T = aK
	goto r
s:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aN
	goto t
v:
	if p == 0 {
		G = p
		goto d
	}
	x = p << 2
	if x == 0 {
		G = x
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	base.MemoryCopy(m, w, aP, x)
	G = x
d:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	*(*int32)(unsafe.Add(a, uint32(d+8))) = w
	V = G
	goto w
y:
	m.StepsLeft = b
	return
z:
	aa = 0
	aS = m.G1
	if aS == 2 {
		goto H
	}
	ab = aa
I:
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	ac = aa
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	H = ab
M:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ac == ad) != 0 {
		goto N
	}
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
Q:
	ag = 1
	bm = m.G1
	if bm == ag {
		ah = y
		ai = z
		aj = A
		ak = B
		al = ag
		goto b
	}
	goto A
H:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	ab = aY
	goto I
R:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + af
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = H
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + af
	goto Q
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ac = a5
	goto K
L:
	a7 = *(*int32)(unsafe.Add(a, _consts[55]))
	H = a7
	goto M
N:
	ae = 1
	m.StepsLeft = b - 1
	a9 = Fn8092(m, 16963964, 33, ae, H)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == ae {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var e, F, G, H, I, J, c, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, h, j, k, l, n, o, p, q, r, x, s int32
	var t, u, v, Z, aa, ab, ac, ad, ae, af, y, ag, z, f, A, ah int32
	var ai, w, B, C, i, aj, D, ak, al, E, b, am, an, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	var ax, ay, az, aA, aB, aC int64
	e = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	x = e
	s = e
	t = e
	u = e
	v = e
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	y = e
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	f = x
	A = e
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
i:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(y == D) != 0 {
		goto j
	}
	E = f
k:
	b = E
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 56
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	W = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = K
	j = Y
	k = L
	l = N
	n = P
	o = R
	p = S
	q = U
	r = V
	x = X
	s = W
	t = T
	u = Q
	v = O
	goto c
n:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 56
	m.StepsLeft = g
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	y = af
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	f = z
	A = base.B2i32(z == 0)
	goto g
h:
	if A != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = ai - w
	C = f + w
	i = (-12 - C) & 3
	if uint32(B) < uint32(i) {
		goto a
	}
	if !(uint32(B-i) < 72) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = i + w + 72
		b = i + (C + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = g - 1
	ak = Fn7452(m, h, 72, 4)
	a = m.M
	g = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto n
	}
	E = ak
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	an = 19
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(an)
	ax = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	m.StepsLeft = g
	return b
}
func Fn7631(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, ar, t, b, C int32
	var D, n, j, as, at, au, av, aw, ax, ay, u, az, E, aA, d, k int32
	var aB, aC, l, F, G, e, h, H, o, p, aD, aE, v, I, J, q int32
	var K, aF, L, aG, aH, N, O, r, aI, P, Q, aJ, aK, R, S, s int32
	var w, T, U, aL, x, y, z, A, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, B, a3, Y, Z int32
	var a4, a5, a6, a7, a8, a9, ba, bb, aa, bc, bd, be, bf, bg, ab, bh int32
	var bi, ac, ad, ae, af, ag, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = a4
	f = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	t = l0
	b = l1
	C = f
	D = f
	n = f
	j = f
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	u = f
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	d = C
	k = D
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	e = d
	h = k
	H = f
	o = n
	p = j
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(u == L) != 0 {
		goto n
	}
	N = h
o:
	O = e
	r = N
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	S = O
r:
	s = S
	w = r
	T = o
	U = p
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	x = s
	y = w
	z = T
	A = U
a:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = am
	b = ar
	C = an
	D = ao
	n = ap
	j = aq
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = ay
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	d = E
	k = base.B2i32(E == aA)
	goto i
j:
	if k == 0 {
		goto x
	}
	if d < 0 {
		x = d
		y = k
		z = n
		A = j
		goto a
	}
	if d != 0 {
		goto y
	}
	l = 64
z:
	if 1073741824 <= uint32(l) {
		x = d
		y = k
		z = l
		A = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	h = l << 2
	H = base.B2i32(G == 0)
	o = l
	p = F
	goto k
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	s = d
	w = aC
	T = n
	U = j
	goto s
y:
	l = d << 1
	goto z
l:
	if H != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aE - v
	J = v + e
	q = (-12 - J) & 3
	if uint32(I) < uint32(q) {
		goto c
	}
	if !(uint32(I-q) < uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = q + (v + h)
		K = J + 12
		O = K
		r = q + K
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = c - 1
	aG = Fn7452(m, p, h, 4)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = e
		ad = h
		ae = o
		af = p
		ag = 0
		goto b
	}
	N = aG
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if P != 0 {
		goto A
	}
	R = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	*(*int32)(unsafe.Add(a, uint32(b+32))) = r
	S = R
	goto r
A:
	Q = P << 2
	if Q != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	R = aK
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	base.MemoryCopy(m, r, aJ, Q)
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(w+s<<2))) = t
	m.StepsLeft = c
	return 0
u:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto E
	}
	W = V
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	X = V
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	B = W
J:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
N:
	ab = 1
	bh = m.G1
	if bh == ab {
		ac = x
		ad = y
		ae = z
		af = A
		ag = ab
		goto b
	}
	goto v
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto F
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + aa
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = B
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + aa
	goto N
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[55]))
	B = a2
	goto J
K:
	Z = 1
	m.StepsLeft = c - 1
	a4 = Fn8092(m, 16963964, 33, Z, B)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7699(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, b, l, U, V, W, X, Y, Z, aa, C, D, aY, aZ, a0 int32
	var a1, a2, a3, a4, E, a5, a6, n, ab, a7, ac, ad, o, ae, a8, a9 int32
	var af, ba, p, i, q, r, s, F, G, H, bb, bc, ag, bd, t, u int32
	var v, be, ah, bf, bg, bh, bi, bj, w, bk, bl, bm, bn, x, I, J int32
	var K, bo, bp, bq, br, bs, bt, bu, bv, ai, aj, bw, bx, ak, by, bz int32
	var bA, bB, bC, bD, bE, y, bF, bG, bH, al, bI, L, bJ, am, an, N int32
	var O, ao, ap, aq, bK, bL, z, bM, bN, bO, bP, bQ, j, bR, bS, bT int32
	var bU, bV, bW, A, P, Q, R, ar, S, bX, bY, bZ, b0, b1, b2, b3 int32
	var as, b4, at, g, au, b5, b6, T, av, aw, B, b7, ax, b8, b9, ay int32
	var h, ca, cb, cc, cd, ce, cf, cg, ch, k, ci, cj, ck, az, aA, cl int32
	var aB, cm, aC, aD, aE, aF, aG, aH, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	var cw, cx int64
	e = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	b = l0
	l = l1
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	C = e
	D = e
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	E = e
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	p = l
	i = U
	q = V
	r = W
	s = X
	F = Y
	G = Z
	H = aa
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	t = r
	u = C
	v = D
l:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(E == ah) != 0 {
		goto m
	}
	L = q
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	an = b
p:
	N = an
	O = L
	ao = t
	ap = u
	aq = v
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(E == 1) != 0 {
		goto t
	}
	aB = N
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 44
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = aN
	l = aX
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	Z = aT
	aa = aU
	C = aV
	D = aW
	goto f
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = f
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a4
	goto h
i:
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	ab = b + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = ad - o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	a8 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	af = b + 32
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	p = o
	i = n
	q = ae
	r = base.B2i32(ba != o)
	s = ad
	F = ac
	G = a9
	H = af
	goto j
k:
	if r != 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if s == bc {
		ag = b + 40
		bd = *(*int32)(unsafe.Add(a, uint32(ag)))
		N = ag
		O = bd
		ao = r
		ap = C
		aq = D
		goto q
	}
w:
	t = b + 40
	u = b + 4
	v = b + 364
	goto l
m:
	bf = m.G1
	if bf == 2 {
		goto x
	}
	x = u
	I = v
	J = p
	K = q
y:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto z
	}
	ai = 0
A:
	if base.B2i32(bo == 0)|base.B2i32(ai == 0) != 0 {
		goto B
	}
	ak = x
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		aC = b
		aD = q
		aE = t
		aF = u
		aG = v
		aH = 0
		goto a
	}
	L = al
	goto n
x:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bk
	I = bl
	J = bm
	K = bn
	goto y
E:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aj
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	al = 0
	goto b
z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ai = bv
	goto A
B:
	aj = 0
	m.StepsLeft = f - 1
	bw = Fn7491(m, x, I, J, K, aj)
	a = m.M
	f = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto E
	}
	ak = bw
	goto C
D:
	al = ak
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	am = b + 36
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	an = am
	goto p
r:
	cw = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = cw
	goto s
t:
	z = 0
	bM = m.G1
	if bM == 2 {
		goto F
	}
	A = G
	P = F
	Q = i
	R = O
	ar = z
	S = z
G:
	bX = m.G1
	if bX == 2 {
		goto H
	}
	as = z
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	g = ar
	au = z
K:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
M:
	b7 = m.G1
	ax = 0
	if base.B2i32(b7 == ax)|base.B2i32(as == ax) != 0 {
		goto N
	}
	ay = g
O:
	h = ay
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	cl = m.G1
	if cl == aA {
		aC = N
		aD = O
		aE = ao
		aF = ap
		aG = aq
		aH = aA
		goto a
	}
	aB = az
	goto u
F:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = bR
	P = bW
	Q = bT
	R = bU
	ar = bV
	S = bS
	goto G
R:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	az = 0
	goto c
H:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto I
J:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	g = at
	au = base.B2i32(at == 0)
	goto K
L:
	if au != 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	T = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = b6 - T
	aw = g + T
	B = (-12 - aw) & 3
	if uint32(av) < uint32(B) {
		goto d
	}
	if !(uint32(av-B) < 20) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = B + T + 20
		h = B + (aw + 12)
		goto P
	}
d:
	goto M
N:
	m.StepsLeft = f - 1
	b8 = Fn7452(m, A, 20, 4)
	a = m.M
	f = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto R
	}
	ay = b8
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(S)
	cb = 63
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cb)
	cx = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cx
	az = h
	goto c
v:
	m.G0 = i + 16
	m.StepsLeft = f
	return aB
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, a1, p, s, d int32
	var af, ag, G, a2, a3, a4, a5, a6, a7, a8, t, a9, ah, ai, H, c int32
	var ba, aj, bb, ak, bc, bd, j, q, u, v, be, al, I, bf, bg, bh int32
	var bi, bj, w, bk, bl, bm, bn, x, y, J, am, bo, bp, bq, br, bs int32
	var bt, bu, an, bv, ao, e, ap, bw, bx, K, aq, ar, z, by, as, at int32
	var bz, bA, au, L, bB, bC, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var bM, av, B, C, D, bN, N, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var bW, bX, bY, E, O, P, Q, R, aw, bZ, b0, b1, b2, b3, b4, b5 int32
	var ax, b6, ay, f, az, b7, b8, S, aA, aB, F, b9, aC, ca, cb, aD int32
	var g, cc, cd, ce, cf, cg, ch, ci, cj, l, ck, cl, cm, aE, aF, cn int32
	var T, co, U, h, n, aG, aH, cp, aI, cq, aJ, cr, aK, aL, V, cs int32
	var ct, aM, W, aN, cu, aO, cv, X, Y, aP, cw, cx, aQ, cy, Z, aa int32
	var ab, ac, ad, ae, cz, cA, cB, cC, cD, cE, o, cF, cG, cH int32
	var cI, cJ, cK, cL int64
	r = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	p = l0
	s = l1
	d = l2
	af = r
	ag = r
	G = r
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	t = r
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	H = af
	c = ag
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	j = p
	q = s
	u = H
	v = G
m:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(t == al) != 0 {
		goto n
	}
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	B = d
	C = u
	D = v
q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	T = q
s:
	co = m.G1
	if co == 0 {
		aQ = T
		goto t
	}
	U = j
	h = T
	n = B
	aG = C
	aH = D
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	X = U
	Y = aG
	aP = aH
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(t == 2) != 0 {
		goto x
	}
y:
	aQ = h
t:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = aW
	s = a1
	d = aX
	af = aY
	ag = aZ
	G = a0
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ae
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ad
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	t = a8
	goto i
j:
	ah = m.G0
	ai = ah - 32
	m.G0 = ai
	H = ah
	c = ai
	goto k
l:
	if s != 0 {
		U = p
		h = s
		n = d
		aG = H
		aH = G
		goto u
	}
	aj = p + 28
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bb + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	j = bd
	q = ak
	u = c + 24
	v = bc
	goto m
n:
	I = 0
	bf = m.G1
	if bf == 2 {
		goto A
	}
	x = u
	y = j
	J = d
	am = I
B:
	bo = m.G1
	if bo == 2 {
		goto C
	}
	an = I
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	e = am
	ap = I
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
H:
	by = m.G1
	as = 0
	if base.B2i32(by == as)|base.B2i32(an == as) != 0 {
		goto I
	}
	au = e
J:
	L = au
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
b:
	bL = m.G1
	if bL == 1 {
		Z = j
		aa = q
		ab = d
		ac = u
		ad = v
		ae = 0
		goto a
	}
	goto o
A:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bk
	y = bn
	J = bl
	am = bm
	goto B
M:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	goto b
C:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	an = bu
	goto D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	e = ao
	ap = base.B2i32(ao == 0)
	goto F
G:
	if ap != 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+4)))
	K = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = bx - K
	ar = e + K
	z = (-12 - ar) & 3
	if uint32(aq) < uint32(z) {
		goto c
	}
	if !(uint32(aq-z) < 4) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = z + K + 4
		L = z + (ar + 12)
		goto K
	}
c:
	goto H
I:
	at = 4
	m.StepsLeft = b - 1
	bz = Fn7452(m, y, at, at)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto M
	}
	au = bz
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	goto b
p:
	cI = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cJ
	if v == 140 {
		goto N
	}
	av = 0
O:
	B = c + 8
	C = c + 16
	D = av
	goto q
N:
	av = 32
	goto O
r:
	N = 0
	bO = m.G1
	if bO == 2 {
		goto P
	}
	E = j
	O = q
	P = D
	Q = C
	R = B
	aw = N
Q:
	bZ = m.G1
	if bZ == 2 {
		goto R
	}
	ax = N
S:
	b6 = m.G1
	if b6 == 0 {
		goto T
	}
	f = aw
	az = N
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
W:
	b9 = m.G1
	aC = 0
	if base.B2i32(b9 == aC)|base.B2i32(ax == aC) != 0 {
		goto X
	}
	aD = f
Y:
	g = aD
Z:
	cc = m.G1
	if cc == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cn = m.G1
	if cn == aF {
		Z = j
		aa = q
		ab = B
		ac = C
		ad = D
		ae = aF
		goto a
	}
	T = aE
	goto s
P:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = bT
	O = bY
	P = bU
	Q = bV
	R = bW
	aw = bX
	goto Q
ab:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	aE = 0
	goto d
R:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ax = b5
	goto S
T:
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	f = ay
	az = base.B2i32(ay == 0)
	goto U
V:
	if az != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aA = b8 - S
	aB = f + S
	F = (-12 - aB) & 3
	if uint32(aA) < uint32(F) {
		goto e
	}
	if !(uint32(aA-F) < 24) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = F + S + 24
		g = F + (aB + 12)
		goto Z
	}
e:
	goto W
X:
	m.StepsLeft = b - 1
	ca = Fn7452(m, E, 24, 4)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ab
	}
	aD = ca
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(P)
	cd = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cd)
	cK = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cL
	aE = g
	goto d
v:
	aI = 8
	cq = *(*int32)(unsafe.Add(a, uint32(n+aI)))
	aJ = 12
	cr = *(*int32)(unsafe.Add(a, uint32(n+aJ)))
	aK = cq + cr
	aL = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	V = h + aJ
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aL+cs) < uint32(aK) {
		goto ac
	}
ad:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ct == 140 {
		goto ae
	}
	aO = V
af:
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	X = h + 16
	Y = cv
	aP = aO
	goto w
ac:
	*(*int32)(unsafe.Add(a, uint32(V))) = aK - aL
	goto ad
ae:
	aM = h + 2
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aN = 32
	cu = W&aN + aN | W
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cu)
	aO = W
	goto af
x:
	m.StepsLeft = b - 1
	Fn7524(m, Y, X, n)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		Z = X
		aa = h
		ab = n
		ac = Y
		ad = aP
		ae = 2
		goto a
	}
	goto y
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return aQ
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, c int32
	var h, e, N, O, E, F, G, an, ao, ap, aq, ar, as, at, j, au int32
	var P, av, p, i, aw, Q, R, ax, ay, q, k, l, n, az, S, aA int32
	var aB, aC, r, aD, aE, T, aF, U, aG, V, W, X, H, aH, Y, aI int32
	var o, I, aJ, Z, J, aK, aL, s, t, K, u, v, aM, aN, aO, aP int32
	var L, aQ, aR, aS, aT, w, x, y, z, A, B, C, D, aU, aV, aW int32
	var aX, aY, aZ, f, a0, a1, a2 int32
	_ = aR
	g = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	h = l1
	e = l2
	N = g
	O = g
	E = g
	F = g
	G = g
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	j = g
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	p = N
	i = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	q = p
	k = E
	l = F
	n = G
j:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(j == S) != 0 {
		goto k
	}
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	r = q
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	U = r
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
r:
	V = U
	W = k
	X = l
	H = n
s:
	aH = m.G1
	if aH == 0 {
		goto t
	}
	o = h
	I = i
u:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	s = e
	t = V
	K = I
	u = W
	v = X
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	L = s
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
b:
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = af
	h = am
	e = ag
	N = ah
	O = ai
	E = aj
	F = ak
	G = al
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = D
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 32
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto f
g:
	P = h + 48
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	p = base.B2i32(av == 0)
	i = P
	goto h
i:
	if p != 0 {
		V = p
		W = E
		X = F
		H = G
		goto s
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = ay - R
	k = c + Q
	l = c + 276
	n = R - ax
	goto j
k:
	m.StepsLeft = b - 1
	Fn7497(m, k, l, n, q, 203)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		w = h
		x = e
		y = q
		z = i
		A = k
		B = l
		C = n
		D = 0
		goto a
	}
	goto l
m:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aC
	goto n
o:
	m.StepsLeft = b - 1
	aE = Fn7529(m, r, 4259, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		w = h
		x = e
		y = r
		z = i
		A = k
		B = l
		C = n
		D = T
		goto a
	}
	U = aE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto r
t:
	Y = h + 68
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Y
	I = base.B2i32(aI == 0)
	goto u
v:
	if I != 0 {
		goto b
	}
	Z = 4
	J = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = aL - J
	t = c + Z
	K = J
	u = c + 276
	v = J - aK
	goto w
x:
	m.StepsLeft = b - 1
	Fn7497(m, t, u, v, s, 204)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = o
		x = s
		y = t
		z = K
		A = u
		B = v
		C = H
		D = 2
		goto a
	}
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	L = aP
	goto A
B:
	m.StepsLeft = b - 1
	aR = Fn7529(m, L, 4259, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = o
		x = L
		y = t
		z = K
		A = u
		B = v
		C = H
		D = 3
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto b
}
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bb, bc, bd, be, bf, h, bg, bh, bi, bj, bk, bl, bm, c, d int32
	var v, L, aE, aF, aG, bn, bo, bp, bq, br, bs, bt, N, bu, bv, aH int32
	var bw, O, P, e, bx, by, aI, bz, bA, Q, bB, bC, i, R, S, T int32
	var U, w, V, aJ, W, X, bD, o, Y, aK, bE, bF, x, s, aL, aM int32
	var f, bG, t, Z, y, aa, aN, ab, ac, bH, g, ad, aO, z, bI, ae int32
	var aP, bJ, af, A, aQ, aR, ag, bK, ah, bL, bM, bN, j, ai, aj, ak int32
	var al, B, am, aS, an, ao, bO, p, ap, aT, bP, bQ, C, u, aU, aV int32
	var k, bR, D, aq, E, ar, aW, as, at, bS, l, au, bT, bU, av, F int32
	var aX, aY, aZ, a0, a1, a2, q, G, H, aw, ax, a3, bV, a4, I, J int32
	var K, bW, a5, bX, bY, ay, az, aA, bZ, b0, b1, aB, aC, b2, a6, b3 int32
	var aD, b4, a7, a8, a9, ba, b5, b6, b7, b8, b9, ca, n, cb, cc, cd int32
	var ce int64
	_, _, _, _ = bD, bH, bO, bS
	r = 0
	bb = m.G1
	if bb == 2 {
		goto k
	}
	c = l0
	d = l1
	v = l2
	L = l3
	aE = r
	aF = r
	aG = r
l:
	bn = m.G1
	if bn == 2 {
		goto m
	}
	N = r
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	O = aE
	P = aF
	e = aG
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	q = d
	G = v
	H = L
	aw = O
	ax = P
	a3 = r
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	I = c
	J = H
	K = ax
t:
	bW = m.G1
	a5 = 0
	if base.B2i32(bW == a5)|base.B2i32(N == a5) != 0 {
		goto u
	}
v:
	bY = m.G1
	if bY == 0 {
		aD = G
		goto a
	}
	ay = I
	az = J
	aA = K
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	aB = ay
	aC = az
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(N == 1) != 0 {
		goto z
	}
A:
	aD = G
a:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c = bg
	d = bh
	v = bi
	L = bj
	aE = bm
	aF = bk
	aG = bl
	goto l
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ba
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aw
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 28
	m.StepsLeft = b
	return 0
m:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	N = bt
	goto n
o:
	bv = m.G0
	aH = bv - 16
	m.G0 = aH
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bw
	P = 1
	e = aH
	goto p
q:
	switch O {
	case 0, 3:
		aI = P
		goto c
	default:
	case 2:
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = L
	*(*int32)(unsafe.Add(a, uint32(d+8))) = v
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(bz)
	aD = 1
	goto a
E:
	bA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Q == 0 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = bA - bC
	R = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if R == 0 {
		f = i
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if U == T {
		x = T
		s = i
		goto e
	}
	w = T
	V = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	W = int32(uint32(V-w)>>(uint(aJ)%32)) + w
	X = *(*int32)(unsafe.Add(a, uint32(S+W<<3)))
	bD = base.B2i32(uint32(i) < uint32(X))
	if uint32(i) < uint32(X) {
		goto H
	}
	o = W + aJ
I:
	if uint32(i) < uint32(X) {
		goto J
	}
	Y = V
K:
	if uint32(o) < uint32(Y) {
		w = o
		V = Y
		goto G
	}
	if o == 0 {
		goto L
	}
	aK = S + o<<3
	bE = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	bF = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	x = o
	s = i - bE + bF
e:
	if uint32(U) <= uint32(x) {
		f = s
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S+x<<3+4)))
	if uint32(s) < uint32(aL) {
		goto M
	}
	aM = aL
N:
	f = aM
d:
	bG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	Z = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if Z == 0 {
		goto f
	}
	y = 0
	aa = Z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 1
	ab = int32(uint32(aa-y)>>(uint(aN)%32)) + y
	ac = *(*int32)(unsafe.Add(a, uint32(t+ab<<3)))
	bH = base.B2i32(uint32(f) < uint32(ac))
	if uint32(f) < uint32(ac) {
		goto P
	}
	g = ab + aN
Q:
	if uint32(f) < uint32(ac) {
		goto R
	}
	ad = aa
S:
	if uint32(g) < uint32(ad) {
		y = g
		aa = ad
		goto O
	}
	if g == 0 {
		z = g
		goto T
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t+g<<3-8)))
	if aO != f {
		ae = g
		aP = aO
		goto U
	}
	z = g - 1
T:
	if z == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t+z<<3-8)))
	ae = z
	aP = bI
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(t+ae<<3-4)))
	af = ae
	A = bJ + (f - aP)
V:
	if uint32(Z) <= uint32(af) {
		ag = A
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t+af<<3+4)))
	if uint32(A) < uint32(aQ) {
		goto W
	}
	aR = aQ
X:
	ag = aR
g:
	bK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ah == 0 {
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = bK - bN
	ai = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ai == 0 {
		k = j
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if al == ak {
		C = ak
		u = j
		goto i
	}
	B = ak
	am = al
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	an = int32(uint32(am-B)>>(uint(aS)%32)) + B
	ao = *(*int32)(unsafe.Add(a, uint32(aj+an<<3)))
	bO = base.B2i32(uint32(j) < uint32(ao))
	if uint32(j) < uint32(ao) {
		goto aa
	}
	p = an + aS
ab:
	if uint32(j) < uint32(ao) {
		goto ac
	}
	ap = am
ad:
	if uint32(p) < uint32(ap) {
		B = p
		am = ap
		goto Z
	}
	if p == 0 {
		goto ae
	}
	aT = aj + p<<3
	bP = *(*int32)(unsafe.Add(a, uint32(aT-8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	C = p
	u = j - bP + bQ
i:
	if uint32(al) <= uint32(C) {
		k = u
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj+C<<3+4)))
	if uint32(u) < uint32(aU) {
		goto af
	}
	aV = aU
ag:
	k = aV
h:
	bR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	D = *(*int32)(unsafe.Add(a, uint32(ah)))
	aq = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aq == 0 {
		goto j
	}
	E = 0
	ar = aq
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 1
	as = int32(uint32(ar-E)>>(uint(aW)%32)) + E
	at = *(*int32)(unsafe.Add(a, uint32(D+as<<3)))
	bS = base.B2i32(uint32(k) < uint32(at))
	if uint32(k) < uint32(at) {
		goto ai
	}
	l = as + aW
aj:
	if uint32(k) < uint32(at) {
		goto ak
	}
	au = ar
al:
	if uint32(l) < uint32(au) {
		E = l
		ar = au
		goto ah
	}
	if l == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D+l<<3-8)))
	bU = *(*int32)(unsafe.Add(a, uint32(D+l<<3-4)))
	av = l
	F = bU + (k - bT)
am:
	if uint32(aq) <= uint32(av) {
		aZ = F
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+av<<3+4)))
	if uint32(F) < uint32(aX) {
		goto ao
	}
	aY = aX
ap:
	aZ = aY
an:
	a0 = aZ
aq:
	a1 = c + 62
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	q = ag
	G = 0
	H = a0
	aw = a2
	ax = a1
	a3 = base.B2i32(a2 != 8)
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	goto D
C:
	by = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(v) < uint32(by) {
		goto E
	}
	aI = 3
	goto c
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ag = bB
	goto g
H:
	o = w
	goto I
J:
	Y = W
	goto K
L:
	x = 0
	s = i
	goto e
M:
	aM = s
	goto N
f:
	af = 0
	A = f + bG
	goto V
P:
	g = y
	goto Q
R:
	ad = ab
	goto S
W:
	aR = A
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a0 = bM + bL
	goto aq
aa:
	p = B
	goto ab
ac:
	ap = an
	goto ad
ae:
	C = 0
	u = j
	goto i
af:
	aV = u
	goto ag
j:
	av = 0
	F = k + bR
	goto am
ai:
	l = E
	goto aj
ak:
	au = as
	goto al
ao:
	aY = F
	goto ap
s:
	if a3 != 0 {
		ay = c
		az = H
		aA = ax
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16799030
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ce
	I = a4 + 4
	J = H - q
	K = a4 + 276
	goto t
u:
	m.StepsLeft = b - 1
	Fn7501(m, I, K, q, J, 253, e)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		a7 = I
		a8 = J
		a9 = K
		ba = 0
		goto b
	}
	goto v
x:
	b0 = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	aB = b1
	aC = az - q
	goto y
z:
	m.StepsLeft = b - 1
	Fn7818(m, aB, q, aC, 16799030, 25)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	b3 = m.G1
	if b3 == a6 {
		a7 = aB
		a8 = aC
		a9 = aA
		ba = a6
		goto b
	}
	goto A
B:
	m.G0 = e + 16
	m.StepsLeft = b
	return aD
}
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var j, k, v, B, C, D, E, F, G, ao, ap, aq, ar, as, at, au int32
	var w, av, H, I, aw, x, y, J, n, ax, K, o, L, N, d, g int32
	var ay, az, aA, z, p, aB, aC, aD, q, r, aE, O, aF, aG, l, aH int32
	var aI, s, aJ, aK, P, aL, h, aM, aN, aO, A, Q, aP, aQ, R, S int32
	var T, t, aR, aS, aT, u, U, V, aU, W, i, aV, X, Y, Z, aW int32
	var aX, aY, aZ, a0, a1, e, a2, a3, a4 int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	j = l0
	k = l1
	v = l2
	B = f
	C = f
	D = f
	E = f
	F = f
	G = f
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	w = f
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	x = B
	y = D
	J = E
	n = F
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	K = y
	o = G
j:
	L = x
	N = C
	d = K
	g = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto l
	}
	z = L
	p = N
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	q = z
	r = p
o:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(w == O) != 0 {
		goto p
	}
	l = q
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	s = r
s:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	h = s
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
w:
	T = l
	t = h
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	W = d
z:
	i = W
a:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = af
	k = an
	v = ag
	B = ah
	C = ai
	D = aj
	E = ak
	F = al
	G = am
	goto d
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 36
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
	w = au
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = j + 16
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	x = base.B2i32(uint32(aw) <= uint32(H))
	y = 0
	J = H
	n = I
	goto h
i:
	if x != 0 {
		i = y
		goto a
	}
	K = 0
	o = j + 40
	goto j
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = base.B2i32(base.B2i32(uint32((az-48)&255) < 10) == 0)
	p = aA
	goto m
n:
	if z == 0 {
		goto B
	}
	if 0 <= base.I32_extend8_s(p) {
		i = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aD
	r = aC - g
	goto o
B:
	T = 1
	t = p
	goto x
p:
	m.StepsLeft = b - 1
	aF = Fn7507(m, q, g, r)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		X = q
		Y = r
		Z = 0
		goto b
	}
	l = aF
	goto q
r:
	if l == 0 {
		i = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	s = aI
	goto s
t:
	m.StepsLeft = b - 1
	aK = Fn7506(m, s, g, l)
	a = m.M
	b = m.StepsLeft
	P = 1
	aL = m.G1
	if aL == P {
		X = l
		Y = s
		Z = P
		goto b
	}
	h = aK
	goto u
v:
	if h < 0 {
		i = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+472)))
	if uint32(h) <= 130047 {
		goto C
	}
	S = 0
D:
	if S == 0 {
		i = d
		goto a
	}
	goto w
C:
	A = 3
	Q = 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(Q)%32)))+uint32(_consts[109]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(A)%32))&31|aP<<5)+uint32(_consts[110]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|aQ<<(uint(A)%32))+uint32(_consts[111]))))
	S = base.B2i32(uint32(int32(uint32(R&240)>>4)) <= uint32(aO)) & int32(uint32(R&Q)>>(uint(A)%32))
	goto D
y:
	aS = base.I32_div_u_s(-2147483601-t, int32(10))
	if uint32(aS) < uint32(d) {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	u = T + aT
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	U = d*10 + t - 48
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = base.B2i32(uint32(u) < uint32(V))
	if uint32(u) < uint32(V) {
		L = aU
		N = t
		d = U
		g = u
		goto k
	}
	W = U
	goto z
E:
	m.StepsLeft = b
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	m.StepsLeft = b
	return base.B2i32(uint32(i) < 100001)
}
func Fn7959(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, F, G, H, I, J, f, K, L, N, O, P, Q, l, n, b int32
	var o, s, t, R, S, T, U, V, W, X, u, Y, Z, v, w, j int32
	var c, p, aa, x, ab, ac, q, ad, i, ae, y, af, r, ag, ah, ai int32
	var aj, ak, al, g, am, an, ao int32
	var d, ap, aq, ar, as, z, h, A, B, C, D, E, at, au, av int64
	k = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	l = l0
	n = l1
	b = l2
	o = l3
	s = k
	t = k
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = k
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	j = o
	c = s
	p = t
g:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(u == x) != 0 {
		goto h
	}
	q = j
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = K
	n = L
	b = N
	o = O
	s = P
	t = Q
	goto c
k:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 24
	m.StepsLeft = e
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	Z = m.G0
	v = Z + -64
	m.G0 = v
	w = -1
	j = (o ^ w) & 1
	c = v
	p = w
	goto g
h:
	m.StepsLeft = e - 1
	ab = Fn7984(m, l, j, n, c)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto k
	}
	q = ab
	goto i
j:
	if q != 0 {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	h = 1000000000
	A = base.I64_div_u_s(z, h)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = base.I64_div_u_s(B, h)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = base.I64_div_u_s(D, h)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	at = D - E*h
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(at)
	au = B - C*h
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(au)
	av = z - A*h
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	y = (ae - 2) & 255
	if 5 < uint32(y) {
		r = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = af
	r = i
a:
	m.G0 = c - -64
	m.StepsLeft = e
	return r
l:
	*(*int32)(unsafe.Add(a, _consts[49])) = q
	r = p
	goto a
}
