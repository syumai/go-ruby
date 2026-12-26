package p70

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p60"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, e, v, w, c, f, x, y, g, z int32
	var A, B, C, D, E, F, d, G, h, H, I, J, K, L, N, O int32
	var P, i, j, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, k, ah, ai, aj, ak, al, am, l, an, ao, ap, n int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	_ = Q
	o = m.G1
	if o == 2 {
		goto e
	}
	e = 0
f:
	v = m.G1
	if v == 0 {
		goto g
	}
h:
	y = m.G1
	g = 0
	if base.B2i32(y == g)|base.B2i32(e == g) != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
k:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	e = u
	goto f
g:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 1
		c = 17882240
		*(*int32)(unsafe.Add(a, _consts[1])) = c
		*(*int32)(unsafe.Add(a, _consts[2])) = 0
		f = 16777216
		*(*int32)(unsafe.Add(a, _consts[3])) = f
		*(*int32)(unsafe.Add(a, _consts[4])) = f
		*(*int32)(unsafe.Add(a, _consts[5])) = c
		*(*int32)(unsafe.Add(a, _consts[6])) = c
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*int32)(unsafe.Add(a, _consts[8])) = x
		*(*int32)(unsafe.Add(a, _consts[9])) = 8388608
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = m.G1
	if z == 2 {
		goto l
	}
	d = 0
m:
	G = m.G1
	h = 0
	if base.B2i32(G == h)|base.B2i32(d == h) != 0 {
		goto n
	}
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	goto j
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	goto a
l:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	d = F
	goto m
n:
	H = m.G1
	I = m.G1
	if I == 2 {
		goto s
	}
	i = 0
t:
	if base.B2i32(H == 0)|base.B2i32(i == 0) != 0 {
		goto u
	}
c:
	X = m.G1
	if X == 1 {
		n = 0
		goto b
	}
	goto o
v:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	goto c
s:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto t
u:
	j = 1
	m.StepsLeft = b - 1
	Q = Fn5906(m, j, 0, 17882120)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == j {
		goto v
	}
	goto c
p:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto w
	}
	k = 0
x:
	if base.B2i32(Z == 0)|base.B2i32(k == 0) != 0 {
		goto y
	}
d:
	l = 1
	an = m.G1
	if an == l {
		n = l
		goto b
	}
	goto q
z:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	goto d
w:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	k = ag
	goto x
y:
	m.StepsLeft = b - 1
	Fn5923(m)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto z
	}
	goto d
r:
	ap = m.G0
	*(*int32)(unsafe.Add(a, _consts[10])) = ap
	goto a
}
func Fn169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aB, aC, aD, aE, aF, u, aG, aH, aI, aJ, d, c, v, W, aK int32
	var aL, aM, aN, aO, aP, aQ, g, aR, i, aS, X, aT, Y, e, h, aU int32
	var Z, aV, aa, ab, aW, aX, aY, aZ, a0, j, a1, a2, a3, a4, a5, B int32
	var C, D, E, ac, a6, a7, a8, a9, ba, bb, bc, ad, bd, F, ae, be int32
	var af, ag, G, H, bf, ah, w, ai, bg, bh, aj, bi, bj, bk, bl, bm int32
	var bn, bo, k, bp, bq, br, ak, bs, I, bt, x, bu, al, bv, bw, bx int32
	var by, bz, l, bA, bB, bC, bD, bE, J, K, L, N, am, bF, bG, bH int32
	var bI, bJ, bK, bL, an, bM, O, ao, bN, ap, aq, P, Q, bO, ar, y int32
	var as, bP, bQ, at, bR, bS, bT, bU, bV, bW, bX, n, bY, bZ, b0, au int32
	var av, b1, f, b2, b3, b4, b5, R, b6, aw, S, T, U, b7, b8, z int32
	var b9, ca, cb, ax, ay, az, aA, cc, cd, V, ce, cf, cg, o, p, q int32
	var r, s, ch, ci, cj, ck, cl, cm, A, cn, co, cp int32
	t = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	d = l0
	c = l1
	v = t
	W = t
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	g = t
g:
	aR = m.G1
	if aR != 0 {
		goto h
	}
	i = base.B2i32(c < 0)
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	Y = t
	e = v
	h = i
k:
	aU = m.G1
	if Y != 0 {
		goto l
	}
	Z = 1
m:
	if Z != 0 {
		goto n
	}
	x = d
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	f = x
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	R = c
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	aw = f
	S = R
	T = e
	U = h
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	z = aw
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ax = z
	ay = S
	az = T
	aA = U
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	V = ax
E:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = aG
	c = aH
	v = aJ
	W = aI
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = s
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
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
	g = aQ
	goto g
h:
	i = W
	goto i
j:
	if i != 0 {
		aw = d
		S = c
		T = v
		U = i
		goto w
	}
	if 536870912 <= uint32(c) {
		ax = d
		ay = c
		az = v
		aA = i
		goto C
	}
	X = c<<2 + 8
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = base.B2i32(base.B2i32(uint32(X) < 321) == 0)
	e = aT
	h = X
	goto k
l:
	Z = aU
	goto m
n:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(g == aa) != 0 {
		goto I
	}
	I = d
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	x = I
	goto o
I:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto L
	}
	B = e
	C = d
	D = 8199
	E = h
	ac = ab
M:
	a6 = m.G1
	if a6 == 2 {
		goto N
	}
	ad = ab
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	G = B
	H = ac
Q:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(ad == ah) != 0 {
		goto R
	}
	aj = G
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		o = d
		p = c
		q = e
		r = h
		s = 0
		goto a
	}
	I = ak
	goto J
L:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	B = a1
	C = a2
	D = a3
	E = a4
	ac = a5
	goto M
U:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = w
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	ak = 0
	goto b
N:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = bc
	goto O
P:
	F = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if F != 0 {
		goto V
	}
	af = F
	ag = 0
W:
	G = af
	H = ag
	goto Q
V:
	ae = F + 12
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = be
	goto W
R:
	w = 0
	ai = 1
	m.StepsLeft = b - 1
	bg = Fn1438(m, H, C, D, w, w, w, ai, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == ai {
		goto U
	}
	aj = bg
	goto S
T:
	ak = aj
	goto b
K:
	m.StepsLeft = b
	return I
p:
	al = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	J = e
	K = x
	L = 7
	N = 20
	am = al
Y:
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	an = al
aa:
	bM = m.G1
	if bM == 0 {
		goto ab
	}
	P = J
	Q = am
ac:
	bO = m.G1
	ar = 0
	if base.B2i32(bO == ar)|base.B2i32(an == ar) != 0 {
		goto ad
	}
	at = P
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 1
	b1 = m.G1
	if b1 == av {
		o = x
		p = c
		q = e
		r = h
		s = av
		goto a
	}
	f = au
	goto q
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	J = bA
	K = bB
	L = bC
	N = bD
	am = bE
	goto Y
ag:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = y
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	au = 0
	goto c
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	an = bL
	goto aa
ab:
	O = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if O != 0 {
		goto ah
	}
	ap = O
	aq = 0
ai:
	P = ap
	Q = aq
	goto ac
ah:
	ao = O + 12
	bN = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = ao
	aq = bN
	goto ai
ad:
	y = 0
	as = 1
	m.StepsLeft = b - 1
	bP = Fn1438(m, Q, K, L, y, y, y, as, N)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == as {
		goto ag
	}
	at = bP
	goto ae
af:
	au = at
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = c
	goto s
t:
	m.StepsLeft = b - 1
	b4 = Fn1544(m, c, 4)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		o = f
		p = c
		q = e
		r = h
		s = 2
		goto a
	}
	R = b4
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+16))) = R
	m.StepsLeft = b
	return f
x:
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	z = b8
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16903429, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = z
		p = S
		q = T
		r = U
		s = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	V = cd
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, V, 16833089, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = V
		p = ay
		q = az
		r = aA
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, c, e, d int32
	var g, k, U, aW, aX, aY, aZ, a0, a1, a2, o, a3, a4, p, V, a5 int32
	var W, w, a6, a7, a8, a9, ba, X, bb, bc, f, Y, bd, be, bf, bg int32
	var bh, bi, bj, Z, bk, bl, aa, bm, ab, x, bn, bo, ac, bp, ad, bq int32
	var br, ae, bs, bt, af, bu, bv, bw, bx, ag, ah, by, ai, aj, bz, ak int32
	var al, bA, bB, bC, bD, bE, bF, bG, bH, am, bI, bJ, bK, bL, bM, bN int32
	var bO, q, y, bP, bQ, bR, z, an, ao, ap, aq, ar, as, r, l, at int32
	var n, bS, A, i, s, bT, B, C, bU, au, bV, t, bW, av, aw, ax int32
	var D, ay, az, aA, E, F, G, H, I, bX, aB, J, aC, aD, aE, bY int32
	var aF, bZ, b0, b1, b2, b3, aG, b4, b5, K, aH, b6, b7, b8, b9, ca int32
	var cb, cc, aI, cd, ce, u, cf, L, N, cg, aJ, ch, ci, cj, ck, cl int32
	var cm, cn, co, aK, cp, cq, cr, cs, ct, O, P, Q, R, S, T, cu int32
	var cv, cw, cx, cy, cz, j, cA, cB, cC int32
	v = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	c = l0
	e = l1
	d = l2
	g = l3
	k = v
	U = v
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	o = v
h:
	a3 = m.G1
	a4 = m.G1
	if a4 != 0 {
		goto i
	}
	p = base.B2i32(d < 33)
j:
	if p != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	ap = e
	aq = k
	ar = p
p:
	as = ap
	r = d
	l = g
	at = aq
	n = ar
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto r
	}
	i = as
	s = at
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	C = s
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	t = C
c:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	ay = r
	az = l
	aA = n
y:
	E = i
	F = ay
	G = az
	H = t
	I = aA
d:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	aB = E
	J = F
	aC = G
	aD = H
	aE = I
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	m.StepsLeft = b
	return
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = aQ
	e = aR
	d = aS
	g = aT
	k = aV
	U = aU
	goto f
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = T
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	o = a2
	goto h
i:
	p = U
	goto j
k:
	V = a3
	goto l
m:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(o == W) != 0 {
		goto E
	}
F:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	goto n
E:
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	f = c
	Y = w
I:
	bd = m.G1
	if bd == 2 {
		goto J
	}
	Z = w
K:
	bk = m.G1
	if bk == 0 {
		goto L
	}
	ab = w
	x = Y
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
O:
	bt = m.G1
	af = 0
	if base.B2i32(bt == af)|base.B2i32(Z == af) != 0 {
		goto P
	}
Q:
	bv = m.G1
	if bv == 0 {
		goto a
	}
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
a:
	bL = m.G1
	if bL == 1 {
		O = e
		P = d
		Q = g
		R = k
		S = p
		T = 0
		goto b
	}
	goto F
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = bb
	Y = bc
	goto I
T:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(am))) = f
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = x
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	goto a
J:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = bj
	goto K
L:
	bl = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = *(*int32)(unsafe.Add(a, uint32(bl+552)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aa+13))))
	ab = base.B2i32(bm&8 == 0)
	x = aa
	goto M
N:
	if ab != 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ac = f & 65535
	bp = base.I32_div_u_s(ac, int32(640))
	ad = bo + bp<<2
	bq = *(*int32)(unsafe.Add(a, uint32(ad+456)))
	br = base.I32_div_u_s(ac, int32(20))
	ae = int32(1) << (uint(br) % 32)
	if bq&ae == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad+1280)))
	if bs&ae != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn1503(m, x, f)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto T
	}
	goto Q
S:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bx&32 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ah = f & 65535
	by = base.I32_div_u_s(ah, int32(640))
	ai = ag + by<<2 + 1692
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bz = base.I32_div_u_s(ah, int32(20))
	ak = int32(1) << (uint(bz) % 32)
	if aj&ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(int64(ak) | int64(aj))
	al = ag + 12
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bB = bA | 2
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bB)
	goto a
G:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bN&32 != 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	q = bO
V:
	if 1073741824 <= uint32(d) {
		aB = e
		J = d
		aC = g
		aD = k
		aE = q
		goto A
	}
	y = d << 2
	if y == 0 {
		E = e
		F = y
		G = g
		H = k
		I = q
		goto d
	}
	base.MemoryCopy(m, q+e<<2, g, y)
	m.StepsLeft = b
	return
U:
	q = c + 8
	goto V
o:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bQ&32 != 0 {
		goto W
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = bR
X:
	an = base.B2i32(d <= 0)
	if d <= 0 {
		E = e
		F = d
		G = g
		H = an
		I = z
		goto d
	}
	ao = e << 2
	ap = ao
	aq = an
	ar = z + ao
	goto p
W:
	z = c + 8
	goto X
r:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	i = A
	s = base.B2i32(A == 0)
	goto s
t:
	if s != 0 {
		t = s
		goto c
	}
	B = i & 3
	if B != 0 {
		t = B
		goto c
	}
	C = B
	goto u
v:
	m.StepsLeft = b - 1
	Fn1499(m, c, i)
	a = m.M
	b = m.StepsLeft
	au = 1
	bV = m.G1
	if bV == au {
		O = i
		P = r
		Q = l
		R = C
		S = n
		T = au
		goto b
	}
	goto w
x:
	av = 4
	aw = n + av
	ax = l + av
	D = r - 1
	if D != 0 {
		as = i
		r = D
		l = ax
		at = t
		n = aw
		goto q
	}
	ay = D
	az = ax
	aA = aw
	goto y
z:
	m.StepsLeft = b
	return
B:
	aF = 0
	bZ = m.G1
	if bZ == 2 {
		goto Y
	}
	K = 4
	aH = aF
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	aI = aF
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	L = K
	N = aH
ad:
	cg = m.G1
	aJ = 0
	if base.B2i32(cg == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ae
	}
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
ah:
	cs = m.G1
	if cs == 1 {
		O = aB
		P = J
		Q = aC
		R = aD
		S = aE
		T = 2
		goto b
	}
	goto C
Y:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	K = b4
	aH = b5
	goto Z
ai:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = L
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = N
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto ah
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aI = cc
	goto ab
ac:
	ce = m.G0
	u = ce - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	cf = *(*int32)(unsafe.Add(a, _consts[11]))
	L = cf
	N = u
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1016(m, L, 16898163, N)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, U, V, W, X, Y, o, Z, aa, ab, ac, i, e, f, F, ad int32
	var ae, af, ag, ah, ai, aj, g, ak, p, al, am, q, c, an, ao, r int32
	var d, ap, aq, G, ar, as, H, h, at, s, au, av, aw, I, ax, J int32
	var t, ay, K, L, N, az, x, O, P, u, y, aA, Q, aB, aC, z int32
	var aD, A, B, v, aE, aF, aG, C, aH, D, R, S, aI, T, aJ, aK int32
	var j, k, l, n, aL, aM, aN, aO, aP, aQ, w, aR, aS, aT int32
	E = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	i = l0
	e = l1
	f = l2
	F = E
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	g = E
e:
	ak = m.G1
	if ak != 0 {
		goto f
	}
	p = base.B2i32(uint32(i-3) <= 4294967293)
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	q = i
	c = p
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	r = q
	d = e
k:
	ap = m.G1
	if ap|r != 0 {
		goto l
	}
	h = c >> 1
m:
	at = m.G1
	if at != 0 {
		goto n
	}
	s = base.B2i32(d&1 == 0)
o:
	au = m.G1
	if s|au != 0 {
		goto p
	}
	t = d >> 1
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	u = h
	y = s
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	z = u
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	A = z
	B = t
	v = y
w:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
	C = A
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	D = C
	R = B
	S = v
A:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
C:
	aK = m.G1
	if aK == 0 {
		goto D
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
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = Z
	e = ac
	f = aa
	F = ab
	goto c
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = n
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = b
	return 0
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = aj
	goto e
f:
	p = F
	goto g
h:
	if p != 0 {
		D = i
		R = e
		S = p
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(i != 2)
	c = am
	goto i
j:
	if q != 0 {
		A = q
		B = e
		v = c
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = base.B2i32(c&1 == 0)
	d = ao
	goto k
l:
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(g == G) != 0 {
		goto E
	}
	H = r
F:
	h = H
	goto m
E:
	m.StepsLeft = b - 1
	ar = Fn2657(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		j = r
		k = d
		l = c
		n = 0
		goto a
	}
	H = ar
	goto F
n:
	s = c
	goto o
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	J = d
H:
	t = J
	goto q
G:
	m.StepsLeft = b - 1
	aw = Fn2657(m, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		j = h
		k = d
		l = s
		n = I
		goto a
	}
	J = aw
	goto H
r:
	K = 0
	L = base.B2i32(K <= h)
	if L == K {
		goto I
	}
	O = h
	P = L
J:
	u = O
	y = P
	goto s
I:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&8192 != 0 {
		goto K
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+8)))
	x = az
L:
	O = x + h
	P = x
	goto J
K:
	x = int32(uint32(N)>>15) & 127
	goto L
t:
	Q = 1
	m.StepsLeft = b - 1
	aB = Fn194(m, f, u, t, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == Q {
		j = u
		k = t
		l = y
		n = 2
		goto a
	}
	z = aB
	goto u
v:
	m.StepsLeft = b
	return z
x:
	m.StepsLeft = b - 1
	aF = Fn197(m, f, v)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		j = A
		k = B
		l = v
		n = 3
		goto a
	}
	C = aF
	goto y
z:
	m.StepsLeft = b
	return C
B:
	T = 1
	m.StepsLeft = b - 1
	Fn4903(m, D, T, 2)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == T {
		j = D
		k = R
		l = S
		n = 4
		goto a
	}
	goto C
D:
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
	var d, ak, al, am, an, ao, e, ap, aq, ar, as, at, au, f, U, j int32
	var k, l, n, av, aw, ax, ay, az, aA, aB, o, aC, aD, aE, aF, p int32
	var aG, aH, aI, V, aJ, aK, W, q, aL, X, aM, aN, r, aO, s, aP int32
	var aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ, t, x, y, z, A int32
	var Y, a0, a1, a2, a3, a4, a5, a6, Z, a7, a8, B, a9, aa, ba, bb int32
	var ab, bc, bd, be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, C int32
	var bn, c, ae, bo, D, bp, E, F, af, ag, bq, u, G, ah, H, I int32
	var br, bs, ai, aj, bt, J, v, bu, bv, bw, bx, K, by, w, L, bz int32
	var N, O, P, Q, R, S, T, bA, bB, bC, bD, bE, bF, i, bG, bH int32
	var bI int32
	_ = bv
	d = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	f = l0
	U = d
	j = d
	k = d
	l = d
	n = d
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	o = d
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	p = U
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	q = p
k:
	aL = m.G1
	X = 0
	if base.B2i32(aL == X)|base.B2i32(o == X) != 0 {
		goto l
	}
	r = q
m:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	C = f
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	c = C
	ae = r
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	F = ae
	af = j
	ag = k
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	u = l
	G = n
u:
	ah = F
	H = af
	I = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if br == 0 {
		goto w
	}
	J = ah
	v = H
x:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
b:
	bz = m.G1
	if bz == 0 {
		goto B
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
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ap
	U = au
	j = aq
	k = ar
	l = as
	n = at
	goto e
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = T
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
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
	o = aB
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	aF = Fn4896(m, aE)
	a = m.M
	b = m.StepsLeft
	p = base.B2i32(aF != 0)
	goto i
j:
	if p != 0 {
		c = f
		ae = p
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	V = Fn4907(m, aI)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto C
	}
	W = 0
D:
	q = W
	goto k
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(V+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	W = aK
	goto D
l:
	m.StepsLeft = b - 1
	aM = Fn4347(m, q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		N = f
		O = q
		P = j
		Q = k
		R = l
		S = n
		T = 0
		goto a
	}
	r = aM
	goto m
n:
	s = 0
	aP = m.G1
	if aP == 2 {
		goto E
	}
	t = f
	x = r
	y = s
	z = s
	A = 98
	Y = s
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	Z = s
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	B = Y
J:
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(Z == aa) != 0 {
		goto K
	}
	ab = t
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bm = m.G1
	if bm == ad {
		N = f
		O = r
		P = j
		Q = k
		R = l
		S = n
		T = ad
		goto a
	}
	C = ac
	goto o
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	t = aU
	x = aV
	y = aW
	z = aX
	A = aY
	Y = aZ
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
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	ac = 0
	goto c
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = a6
	goto H
I:
	m.StepsLeft = b - 1
	a8 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	B = a8
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn869(m, t, x, y, z, A, B)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto N
	}
	ab = ba
	goto L
M:
	ac = ab
	goto c
p:
	m.StepsLeft = b
	return C
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&8192 != 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+8)))
	E = bp
P:
	F = base.B2i32(E == 0)
	af = E
	ag = D
	goto s
O:
	E = int32(uint32(D)>>15) & 127
	goto P
t:
	if F != 0 {
		goto b
	}
	u = c + 8
	G = c + 16
	goto u
w:
	if I&8192 != 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = bs
R:
	aj = H - 1
	bt = *(*int32)(unsafe.Add(a, uint32(ai+aj<<2)))
	J = bt
	v = aj
	goto x
Q:
	ai = u
	goto R
y:
	m.StepsLeft = b - 1
	bv = Fn5057(m, J)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		N = c
		O = J
		P = v
		Q = I
		R = u
		S = G
		T = 2
		goto a
	}
	goto z
A:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&8192 != 0 {
		goto S
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	w = by
T:
	if w < v {
		goto U
	}
	L = v
V:
	if L != 0 {
		ah = w
		H = L
		I = K
		goto v
	}
	goto b
S:
	w = int32(uint32(K)>>15) & 127
	goto T
U:
	L = w
	goto V
B:
	m.StepsLeft = b
	return c
}
func Fn319(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am int32
	var h, w, x, y, z, A, B, C, D, an, ao, ap, aq, ar, as, at int32
	var q, au, r, s, E, F, i, G, j, t, H, f, I, g, k, av int32
	var l, aw, ax, ay, J, K, L, az, u, n, aA, N, aB, aC, v, aD int32
	var o, aE, p, aF, O, aG, P, aH, aI, Q, R, S, T, aJ, U, V int32
	var W, X, Y, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	c = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	h = l0
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	q = c
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	E = x
	F = z
	i = A
	G = B
	j = C
	t = D
h:
	H = w
	f = E
	I = y
	g = F
	k = G
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	if av == 0 {
		goto j
	}
	u = H
	n = I
k:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(q == N) != 0 {
		goto l
	}
	v = u
m:
	aD = m.G1
	if aD != 0 {
		goto n
	}
	o = base.B2i32(v&-3 == 0)
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	p = o
q:
	aF = m.G1
	if p != 0 {
		goto r
	}
	O = 1
s:
	if O != 0 {
		goto t
	}
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	R = g
w:
	S = p
	T = R
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ae
	w = am
	x = af
	y = ag
	z = ah
	A = ai
	B = aj
	C = al
	D = ak
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 36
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
	q = at
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	E = s
	F = s
	i = r
	G = s
	j = r + 8
	t = r + 16
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l&8192 == 0 {
		goto z
	}
	ay = base.B2i32(uint32(f) < uint32(int32(uint32(l)>>15)&127))
	if uint32(f) < uint32(int32(uint32(l)>>15)&127) {
		K = ay
		L = j
		goto b
	}
A:
	if f == g {
		goto B
	}
	J = i
C:
	m.StepsLeft = b
	return J
b:
	az = *(*int32)(unsafe.Add(a, uint32(L+k)))
	u = K
	n = az
	goto k
z:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw <= f {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	K = l
	L = ax
	goto b
B:
	J = 2
	goto C
l:
	m.StepsLeft = b - 1
	aB = Fn5057(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		X = u
		Y = 0
		goto a
	}
	v = aB
	goto m
n:
	o = v
	goto o
p:
	if o != 0 {
		S = o
		T = g
		goto x
	}
	p = base.B2i32(f == g)
	goto q
r:
	O = aF
	goto s
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	goto u
D:
	m.StepsLeft = b - 1
	Fn181(m, i, g, n)
	a = m.M
	b = m.StepsLeft
	P = 1
	aH = m.G1
	if aH == P {
		X = p
		Y = P
		goto a
	}
	goto E
v:
	Q = g + 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	R = Q
	goto w
y:
	U = 4
	V = h + U
	W = f + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	H = S
	f = W
	I = V
	g = T
	k = k + U
	goto i
}
func Fn321(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am int32
	var h, w, x, y, z, A, B, C, D, an, ao, ap, aq, ar, as, at int32
	var q, au, r, s, E, F, i, G, j, t, H, I, f, g, k, av int32
	var l, aw, ax, ay, J, K, L, az, u, n, aA, N, aB, aC, v, aD int32
	var o, aE, p, aF, O, aG, P, aH, aI, Q, R, S, T, aJ, U, V int32
	var W, X, Y, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	c = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	h = l0
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	q = c
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	E = y
	F = z
	i = A
	G = B
	j = C
	t = D
h:
	H = w
	I = x
	f = E
	g = F
	k = G
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	if av == 0 {
		goto j
	}
	u = H
	n = I
k:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(q == N) != 0 {
		goto l
	}
	v = u
m:
	aD = m.G1
	if aD != 0 {
		goto n
	}
	o = v & -3
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	p = o
q:
	aF = m.G1
	if p != 0 {
		goto r
	}
	O = 1
s:
	if O != 0 {
		goto t
	}
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	R = g
w:
	S = p
	T = R
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = *(*int32)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ae
	w = am
	x = af
	y = ag
	z = ah
	A = ai
	B = aj
	C = ak
	D = al
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 36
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
	q = at
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 0
	E = s
	F = s
	i = r
	G = s
	j = r + 8
	t = r + 16
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l&8192 == 0 {
		goto z
	}
	ay = base.B2i32(uint32(f) < uint32(int32(uint32(l)>>15)&127))
	if uint32(f) < uint32(int32(uint32(l)>>15)&127) {
		K = ay
		L = j
		goto b
	}
A:
	if f == g {
		goto B
	}
	J = i
C:
	m.StepsLeft = b
	return J
b:
	az = *(*int32)(unsafe.Add(a, uint32(L+k)))
	u = K
	n = az
	goto k
z:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw <= f {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	K = l
	L = ax
	goto b
B:
	J = 2
	goto C
l:
	m.StepsLeft = b - 1
	aB = Fn5057(m, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		X = u
		Y = 0
		goto a
	}
	v = aB
	goto m
n:
	o = v
	goto o
p:
	if o != 0 {
		S = o
		T = g
		goto x
	}
	p = base.B2i32(f == g)
	goto q
r:
	O = aF
	goto s
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	goto u
D:
	m.StepsLeft = b - 1
	Fn181(m, i, g, n)
	a = m.M
	b = m.StepsLeft
	P = 1
	aH = m.G1
	if aH == P {
		X = p
		Y = P
		goto a
	}
	goto E
v:
	Q = g + 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	R = Q
	goto w
y:
	U = 4
	V = h + U
	W = f + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	H = S
	I = V
	f = W
	g = T
	k = k + U
	goto i
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, Z, aa, ab, ac, ad, j, ae, af, ag, ah, k, d, F, G, ai int32
	var aj, ak, al, am, an, ao, l, ap, H, I, J, aq, K, ar, as, L int32
	var N, e, f, n, u, at, au, O, av, aw, P, c, ax, o, v, ay int32
	var w, g, x, Q, R, S, T, U, V, h, i, p, q, az, aA, W int32
	var aB, r, aC, aD, aE, y, aF, X, Y, s, aG, z, A, B, C, D int32
	var aH, aI, aJ, aK, aL, aM, t, aN, aO, aP int32
	E = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	k = l0
	d = l1
	F = l2
	G = E
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	l = E
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	e = k
	f = d
	n = F
	u = G
h:
	at = m.G1
	if at|n == 0 {
		c = f >> 1
		goto i
	}
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(l == O) != 0 {
		goto j
	}
	P = f
k:
	c = P
i:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	o = n
	v = u
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	S = e
	T = c
	U = o
	V = v
o:
	h = S
	i = T
	p = U
	q = V
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	r = p
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
	y = r
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
v:
	s = y
a:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = ae
	d = ah
	F = af
	G = ag
	goto d
b:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	l = ao
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = 0
	J = base.B2i32(H&8192 == I)
	if J == I {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	K = aq
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ar&32 != 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+16)))
	L = as
A:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	e = K
	f = N
	n = base.B2i32(N&1 == 0)
	u = J
	goto h
x:
	K = int32(uint32(H)>>15) & 127
	goto y
z:
	L = d + 8
	goto A
j:
	m.StepsLeft = b - 1
	av = Fn2657(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		z = e
		A = f
		B = n
		C = u
		D = 0
		goto b
	}
	P = av
	goto k
l:
	o = 3
	v = base.B2i32(c == 0)
	goto m
n:
	if v != 0 {
		s = o
		goto a
	}
	w = e - 1
	if c < w {
		goto B
	}
	g = w
C:
	if g < 0 {
		goto D
	}
	if g == 0 {
		s = o
		goto a
	}
	x = 1
	Q = (c+w)<<(uint(x)%32) | x
	if g == x {
		s = Q
		goto a
	}
	R = 1
	S = 5
	T = (e+c)<<(uint(R)%32) - 3
	U = Q
	V = g - R
	goto o
B:
	g = c
	goto C
D:
	m.StepsLeft = b
	return 1
q:
	m.StepsLeft = b - 1
	aA = Fn2669(m, p, i)
	a = m.M
	b = m.StepsLeft
	W = 1
	aB = m.G1
	if aB == W {
		z = h
		A = i
		B = p
		C = q
		D = W
		goto b
	}
	r = aA
	goto r
s:
	m.StepsLeft = b - 1
	aD = Fn2691(m, r, h)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		z = h
		A = i
		B = r
		C = q
		D = 2
		goto b
	}
	y = aD
	goto t
u:
	X = 2
	Y = q - 1
	if Y != 0 {
		h = h + X
		i = i - X
		p = y
		q = Y
		goto p
	}
	goto v
w:
	m.StepsLeft = b
	return s
}
func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, L, g int32
	var N, af, n, o, p, aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, q int32
	var r, d, a1, ag, O, a2, a3, a4, a5, a6, ah, a7, a8, s, ai, a9 int32
	var ba, bb, bc, bd, be, bf, aj, bg, ak, e, al, bh, bi, bj, am, bk int32
	var bl, P, bm, an, bn, bo, bp, bq, br, bs, bt, ao, bu, bv, bw, ap int32
	var bx, aq, by, bz, t, bA, Q, bB, bC, bD, bE, bF, R, bG, bH, bI int32
	var u, ar, S, bJ, bK, bL, bM, bN, bO, bP, v, bQ, bR, as, i, bS int32
	var at, bT, bU, j, bV, w, bW, x, bX, bY, bZ, y, b0, au, b1, b2 int32
	var z, b3, b4, b5, T, b6, b7, b8, U, V, W, b9, ca, cb, cc, cd int32
	var ce, X, cf, cg, ch, av, ci, cj, Y, aw, ck, cl, ax, ay, cm, A int32
	var B, C, cn, co, cp, k, cq, cr, az, D, Z, aa, cs, ct, E, cu int32
	var aA, cv, cw, cx, cy, cz, aB, cA, cB, ab, aC, cC, cD, cE, cF, cG int32
	var cH, cI, aD, cJ, cK, ac, cL, ad, ae, cM, aE, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aF, cV, cW, cX, cY, cZ, F, c0, G, H, I, J, K int32
	var c1, c2, c3, c4, c5, c6, f, c7, c8, c9 int32
	l = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	L = l0
	g = l1
	N = l2
	af = l
	n = l
	o = 1
	p = l
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	h = l
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	r = L
	d = af
m:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(h == ag) != 0 {
		goto n
	}
	aq = r
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	t = aq
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	A = t
	B = n
	C = p
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	k = A
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	D = k
	Z = g
	aa = B
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	E = D
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	F = E
b:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 28
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = aL
	g = aR
	N = aN
	af = aO
	n = aP
	o = aM
	p = aQ
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = K
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 28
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
	a0 = m.G0
	q = a0 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	r = q + 12
	d = q
	goto m
n:
	O = 0
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	s = r
	ai = O
G:
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	aj = O
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	e = ai
	al = O
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
M:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(aj == am) != 0 {
		goto N
	}
	P = e
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
Q:
	an = P
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		G = r
		H = g
		I = n
		J = p
		K = 0
		goto a
	}
	aq = ap
	goto o
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s = a7
	ai = a8
	goto G
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	ap = 0
	goto d
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aj = bf
	goto I
J:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	e = ak
	al = base.B2i32(ak == 0)
	goto K
L:
	if al != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi&31 == 5 {
		an = e
		goto R
	}
e:
	goto M
N:
	m.StepsLeft = b - 1
	bk = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto T
	}
	P = bk
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	goto Q
S:
	ap = an
	goto d
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = bz
	goto q
r:
	Q = 0
	bB = m.G1
	if bB == 2 {
		goto U
	}
	u = t
	ar = Q
	S = Q
V:
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	v = Q
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	i = ar
Z:
	bS = m.G1
	at = 0
	if base.B2i32(bS == at)|base.B2i32(v == at) != 0 {
		goto aa
	}
	j = u
ab:
	bV = m.G1
	if bV != 0 {
		goto ac
	}
	w = base.B2i32(j == -1)
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	y = j
af:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	z = y
f:
	b3 = m.G1
	if b3 == 0 {
		goto aj
	}
	T = z
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
g:
	av = 1
	ci = m.G1
	if ci == av {
		G = t
		H = g
		I = n
		J = p
		K = av
		goto a
	}
	goto s
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = bG
	ar = bI
	S = bH
	goto V
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = W
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto g
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	v = bP
	goto X
Y:
	bR = m.G0
	as = bR - 16
	m.G0 = as
	i = as
	goto Z
aa:
	m.StepsLeft = b - 1
	bT = Fn604(m, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		U = u
		V = S
		W = 0
		goto c
	}
	j = bT
	goto ab
ac:
	w = S
	goto ad
ae:
	if w != 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[14]))
		y = bZ
		goto af
	}
	if 3 <= uint32(j) {
		goto ao
	}
ap:
	m.G0 = i + 16
	goto g
ao:
	m.StepsLeft = b - 1
	x = Fn611(m, j)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bX != 1 {
		z = x
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn601(m, x)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		z = x
		goto f
	}
	goto ap
ag:
	m.StepsLeft = b - 1
	Fn1016(m, y, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	b1 = m.G1
	if b1 == au {
		U = y
		V = w
		W = au
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[15]))
	T = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1016(m, T, 16802747, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		U = T
		V = w
		W = 2
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = Y + 12
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if ck&32 != 0 {
		goto aq
	}
	ax = aw
ar:
	if o != 0 {
		goto as
	}
	ay = d + 8
at:
	cm = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = cm
	B = ax
	C = ay
	goto u
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = cl
	goto ar
as:
	ay = 0
	goto at
v:
	m.StepsLeft = b - 1
	co = Fn371(m, B, A, C, 0, g, 7)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		G = A
		H = g
		I = B
		J = C
		K = 2
		goto a
	}
	k = co
	goto w
x:
	cr = base.B2i32(k != 2)
	if k != 2 {
		goto au
	}
	az = 1
av:
	D = az
	Z = base.B2i32(o == 0)
	aa = cr
	goto y
au:
	az = k
	goto av
z:
	if Z != 0 {
		F = D
		goto b
	}
	if aa != 0 {
		F = D
		goto b
	}
	if N == 0 {
		F = 2
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = ct
	goto A
B:
	aA = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	ab = E
	aC = aA
ax:
	cC = m.G1
	if cC == 2 {
		goto ay
	}
	aD = aA
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	ad = ab
	ae = aC
aB:
	cM = m.G1
	aE = 0
	if base.B2i32(cM == aE)|base.B2i32(aD == aE) != 0 {
		goto aC
	}
aD:
	cO = m.G1
	if cO == 0 {
		goto aE
	}
aF:
	cY = m.G1
	if cY == 1 {
		G = E
		H = Z
		I = aa
		J = C
		K = 3
		goto a
	}
	goto C
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aB)))
	cB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ab = cA
	aC = cB
	goto ax
aG:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ad
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ae
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	goto aF
ay:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aD = cI
	goto az
aA:
	cK = m.G0
	ac = cK - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = cL
	ae = ac
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1016(m, ad, 16921390, ae)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
}
func Fn551(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aa, ab, ac, ad, ae, C, af, ag, b, D, ah, ai, aj, ak, al int32
	var am, an, o, ao, p, ap, q, aq, E, ar, as, g, at, au, F, f int32
	var G, r, H, I, av, s, t, h, aw, J, ax, ay, i, az, u, K int32
	var aA, L, v, j, aB, d, e, aC, aD, aE, k, w, aF, aG, aH, aI int32
	var aJ, aK, N, aL, aM, l, x, aN, aO, aP, aQ, aR, aS, aT, aU, O int32
	var y, P, aV, aW, Q, aX, aY, aZ, a0, a1, a2, a3, R, a4, a5, a6 int32
	var S, T, a7, U, V, a8, W, X, Y, a9, ba, bb, bc, bd, be, Z int32
	var bf, bg, bh int32
	var z, A float64
	var n int64
	B = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	b = l0
	D = B
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	o = B
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	p = D
	A = float64(0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	q = p
	n = 0
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	g = q
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	h = g
q:
	aw = m.G1
	J = 0
	if base.B2i32(aw == J)|base.B2i32(o == J) != 0 {
		goto r
	}
	i = b
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	u = i
	K = h
u:
	aA = m.G1
	if aA != 0 {
		goto v
	}
	L = int32(uint32(u) >> 31)
w:
	v = K
	j = L
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	d = j
	e = v
a:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	k = d
	w = e
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	U = k
C:
	V = U
D:
	a8 = m.G1
	if a8 == 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = af
	D = ag
	goto g
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	m.StepsLeft = c
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto i
j:
	z = *(*float64)(unsafe.Add(a, uint32(b+8)))
	p = base.F64_ne(z, z)
	A = z
	goto k
l:
	if p != 0 {
		V = b
		goto D
	}
	q = base.B2i32(b == 0)
	n = base.I64_reinterpret_f64(A)
	goto m
n:
	if q != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = base.B2i32(E&31 != 4)
	if E&31 != 4 {
		goto b
	}
	as = base.B2i32(n < 0)
	if n < 0 {
		d = as
		e = ar
		goto a
	}
	m.StepsLeft = c
	return 1
b:
	g = b & 1
	goto o
p:
	if g != 0 {
		u = b
		K = g
		goto u
	}
	au = base.B2i32(b == 0)
	if b == 0 {
		t = au
		goto d
	}
	F = b & 2
	if F != 0 {
		t = F
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f&31 - 4 {
	case 0:
		goto F
	default:
		t = f
	case 6:
		goto G
	case 11:
		goto H
	}
d:
	h = t
	goto q
H:
	r = base.I32_wrap_i64(n)
	H = 0
	I = base.B2i32(r&1 == H)
	if I == H {
		goto I
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	s = base.B2i32(av&32 == 0)
J:
	if s != 0 {
		d = s
		e = I
		goto a
	}
	m.StepsLeft = c
	return 1
F:
	G = base.F64_lt(A, float64(0))
	if G != 0 {
		d = G
		e = f
		goto a
	}
	m.StepsLeft = c
	return 1
G:
	v = f
	j = base.B2i32(f&8192 == 0)
	goto x
I:
	s = int32(uint32(r) >> 31)
	goto J
r:
	m.StepsLeft = c - 1
	ax = Fn2637(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		W = b
		X = h
		Y = 0
		goto c
	}
	i = ax
	goto s
t:
	if i != 0 {
		d = i
		e = h
		goto a
	}
	m.StepsLeft = c
	return 1
v:
	L = u
	goto w
y:
	if j != 0 {
		d = j
		e = v
		goto a
	}
	m.StepsLeft = c
	return 1
z:
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	k = aE
	w = aD
	goto A
B:
	aG = m.G1
	if aG == 2 {
		goto K
	}
	l = k
	x = w
L:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto M
	}
	O = 0
N:
	if base.B2i32(aN == 0)|base.B2i32(O == 0) != 0 {
		goto O
	}
	Q = l
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = 1
	a7 = m.G1
	if a7 == T {
		W = k
		X = w
		Y = T
		goto c
	}
	U = S
	goto C
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	aM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = aL
	x = aM
	goto L
R:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = y
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	S = 0
	goto e
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	O = aU
	goto N
O:
	y = 0
	P = 1
	m.StepsLeft = c - 1
	aV = Fn4841(m, l, x, y, P, y)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == P {
		goto R
	}
	Q = aV
	goto P
Q:
	S = Q
	goto e
E:
	m.StepsLeft = c
	return V
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, c, i int32
	var e, f, F, G, y, ac, ad, ae, af, ag, ah, ai, j, aj, ak, H int32
	var p, k, al, am, q, g, an, I, ao, ap, l, aq, n, ar, r, z int32
	var as, at, J, au, A, av, K, B, C, D, aw, ax, s, ay, az, aA int32
	var L, N, O, P, aB, aC, aD, E, aE, aF, aG, t, u, v, w, x int32
	var aH, aI, aJ, aK, aL, aM, h, aN, aO, aP int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	c = l0
	i = l1
	e = l2
	f = l3
	F = o
	G = o
	y = o
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	j = o
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	p = F
	k = G
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	q = p
	g = y
i:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(j == I) != 0 {
		goto j
	}
	l = q
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	r = e
	z = l
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	A = c
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	K = A
	B = r
	C = z
	D = g
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	s = K
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	L = s
	N = B
	O = C
	P = D
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	E = L
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 28
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = V
	i = ab
	e = W
	f = X
	F = Y
	G = Z
	y = aa
	goto c
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = x
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 28
	m.StepsLeft = b
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto e
f:
	ak = m.G0
	H = ak - 16
	m.G0 = H
	p = base.B2i32(uint32(i) <= uint32(c))
	k = H
	goto g
h:
	if p != 0 {
		K = c
		B = e
		C = p
		D = y
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	q = am
	g = i - c
	goto i
j:
	m.StepsLeft = b - 1
	ao = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		t = c
		u = e
		v = q
		w = g
		x = 0
		goto a
	}
	l = ao
	goto k
l:
	if g < l {
		goto C
	}
	n = l
D:
	if n <= 0 {
		L = c
		N = e
		O = n
		P = g
		goto w
	}
	if e != 0 {
		goto E
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(f+20)))
	r = ar
	z = n
	goto m
C:
	n = l ^ -1 + g
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto F
n:
	m.StepsLeft = b - 1
	at = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		t = c
		u = r
		v = z
		w = g
		x = J
		goto a
	}
	A = at
	goto o
p:
	m.G0 = k + 16
	m.StepsLeft = b
	return A
r:
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	s = ax
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, s, 16830599, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		t = s
		u = B
		v = C
		w = D
		x = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	E = aD
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16801387, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = E
		u = N
		v = O
		w = P
		x = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bk, bl, bm, bn, bo, A, bp, bq, br, bs, B, d, C, h, bt int32
	var bu, bv, bw, bx, by, bz, e, bA, bB, bC, bD, aD, aE, bE, bF, aF int32
	var bG, bH, aG, D, bI, aH, bJ, bK, E, bL, t, bM, bN, bO, bP, bQ int32
	var i, bR, bS, bT, bU, bV, bW, F, S, T, U, V, aI, bX, bY, bZ int32
	var b0, b1, b2, b3, aJ, b4, b5, W, b6, aK, b7, b8, aL, b9, ca, cb int32
	var cc, cd, ce, cf, j, cg, ch, ci, aM, aN, cj, X, ck, k, cl, aO int32
	var aP, cm, cn, aQ, aR, Y, Z, aa, co, u, cp, cq, cr, cs, ct, v int32
	var cu, cv, cw, cx, cy, G, w, aS, aT, aU, cz, cA, cB, cC, cD, cE int32
	var cF, ab, cG, cH, aV, cI, cJ, c, ac, cK, cL, cM, H, ad, cN, aW int32
	var aX, cO, cP, ae, cQ, cR, cS, af, ag, ah, cT, ai, cU, cV, cW, aY int32
	var aZ, a0, a1, cX, cY, cZ, c0, c1, c2, x, c3, c4, c5, c6, I, l int32
	var y, c7, aj, c8, c9, da, db, dc, ak, dd, de, df, al, am, a2, dg int32
	var dh, di, dj, dk, dl, dm, a3, dn, do, J, an, dp, a4, dq, dr, a5 int32
	var ds, dt, du, dv, dw, dx, dy, ao, dz, dA, dB, a6, dC, f, dD, a7 int32
	var K, dE, L, dF, dG, dH, dI, dJ, n, dK, dL, dM, dN, dO, dP, ap int32
	var N, aq, z, ar, a8, dQ, dR, dS, dT, dU, dV, dW, as, dX, dY, g int32
	var at, O, au, P, dZ, a9, av, d0, ba, bb, d1, d2, aw, d3, d4, ax int32
	var ay, d5, d6, bc, d7, bd, d8, be, bf, bg, bh, d9, ea, eb, ec, ed int32
	var ee, o, ef, eg, eh, bi, ei, bj, ej, ek, Q, az, aA, el, aB, em int32
	var en, p, q, r, s, eo, ep, eq, er, es, et, R, eu, ev, ew int32
	_ = cU
	aC = 0
	bk = m.G1
	if bk == 2 {
		goto k
	}
	B = l0
	d = l1
	C = l2
	h = aC
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	e = aC
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	D = B
p:
	bI = m.G1
	aH = 0
	if base.B2i32(bI == aH)|base.B2i32(e == aH) != 0 {
		goto q
	}
	E = D
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	X = E
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	k = X
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	Y = k
	Z = d
	aa = h
x:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	I = Y
	l = Z
	y = aa
b:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	f = I
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	K = y
D:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	bj = f
F:
	ej = m.G1
	if ej == 0 {
		goto G
	}
	Q = bj
	az = l
	aA = K
c:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bp
	d = bs
	C = bq
	h = br
	goto l
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = s
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	e = bz
	goto n
o:
	if B != 0 {
		k = B
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	m.StepsLeft = b - 1
	bD = Fn4896(m, bC)
	a = m.M
	b = m.StepsLeft
	aD = 0
	aE = base.B2i32(base.B2i32(bD != 0) == aD)
	if aE == aD {
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	aF = Fn4907(m, bF)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto L
	}
	aG = 0
M:
	D = aG
	goto p
K:
	I = aE
	l = 406
	y = 2
	goto b
L:
	bG = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	aG = bH
	goto M
q:
	m.StepsLeft = b - 1
	bJ = Fn4347(m, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = D
		q = d
		r = h
		s = 0
		goto a
	}
	E = bJ
	goto r
s:
	t = 0
	bM = m.G1
	if bM == 2 {
		goto N
	}
	F = C
	S = E
	T = t
	U = t
	V = t
	aI = t
O:
	bX = m.G1
	if bX == 2 {
		goto P
	}
	aJ = t
Q:
	b4 = m.G1
	if b4 == 0 {
		goto R
	}
	W = aI
S:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(aJ == aK) != 0 {
		goto T
	}
	aL = F
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = 1
	cj = m.G1
	if cj == aN {
		p = E
		q = d
		r = h
		s = aN
		goto a
	}
	X = aM
	goto t
N:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = bR
	S = bS
	T = bT
	U = bU
	V = bV
	aI = bW
	goto O
W:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aM = 0
	goto d
P:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aJ = b3
	goto Q
R:
	m.StepsLeft = b - 1
	b5 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	W = b5
	goto S
T:
	m.StepsLeft = b - 1
	b7 = Fn869(m, F, S, T, U, V, W)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto W
	}
	aL = b7
	goto U
V:
	aM = aL
	goto d
u:
	m.StepsLeft = b
	return X
w:
	if k <= 0 {
		Q = k
		az = d
		aA = h
		goto c
	}
	if k != 1 {
		Q = k
		az = d
		aA = h
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = 407
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	aQ = Fn4896(m, cn)
	a = m.M
	b = m.StepsLeft
	aR = base.B2i32(base.B2i32(aQ != 0) == 0)
	if base.B2i32(aQ != 0) == 0 {
		I = aR
		l = aP
		y = aO
		goto b
	}
	Y = aR
	Z = aP
	aa = aO
	goto x
y:
	u = 0
	cp = m.G1
	if cp == 2 {
		goto X
	}
	G = 16857708
	w = u
	aS = u
	aT = u
	aU = u
Y:
	cz = m.G1
	if cz == 2 {
		goto Z
	}
	ab = u
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	c = aS
	ac = aT
ac:
	cK = m.G1
	if cK == 0 {
		goto ad
	}
	H = ac
	ad = aU
ae:
	cN = m.G1
	aW = 0
	if base.B2i32(cN == aW)|base.B2i32(ab == aW) != 0 {
		goto af
	}
	ae = w
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
	af = G
	ag = ae
	ah = H
ai:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ab == 1) != 0 {
		goto aj
	}
e:
	cW = m.G1
	if cW == 0 {
		goto ak
	}
f:
	c6 = m.G1
	if c6 == 1 {
		p = Y
		q = Z
		r = aa
		s = 2
		goto a
	}
	goto z
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	G = cu
	w = cy
	aS = cv
	aT = cw
	aU = cx
	goto Y
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a1
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ad
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	goto f
Z:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ab = cF
	goto aa
ab:
	cH = m.G0
	aV = cH - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	cI = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	c = aV
	ac = base.B2i32(cJ == 2)
	goto ac
ad:
	if ac != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	m.StepsLeft = b - 1
	cL = Fn5106(m, c+8)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = cL
	ad = cM
	goto ae
af:
	aX = 0
	m.StepsLeft = b - 1
	cO = Fn1023(m, aX, H, ad, G, w)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aY = G
		aZ = w
		a0 = H
		a1 = aX
		goto g
	}
	ae = cO
	goto ag
ah:
	cR = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
	af = cR
	ag = cS
	ah = c + 12
	goto ai
aj:
	ai = 1
	m.StepsLeft = b - 1
	cU = Fn5004(m, af, ag, ai, ah)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == ai {
		aY = af
		aZ = ag
		a0 = ah
		a1 = ai
		goto g
	}
	goto e
ak:
	m.G0 = c + 16
	goto f
A:
	aj = 0
	c8 = m.G1
	if c8 == 2 {
		goto al
	}
	al = 5
	am = aj
	a2 = aj
am:
	dg = m.G1
	if dg == 2 {
		goto an
	}
	a3 = aj
ao:
	dn = m.G1
	if dn == 0 {
		goto ap
	}
	J = al
	an = a2
aq:
	dp = m.G1
	a4 = 0
	if base.B2i32(dp == a4)|base.B2i32(a3 == a4) != 0 {
		goto ar
	}
	a5 = J
as:
	ds = m.G1
	if ds == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dC = m.G1
	if dC == 1 {
		p = I
		q = l
		r = y
		s = 3
		goto a
	}
	f = a6
	goto B
al:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	de = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = dd
	am = de
	a2 = df
	goto am
au:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	a6 = 0
	goto h
an:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a3 = dm
	goto ao
ap:
	do = *(*int32)(unsafe.Add(a, _consts[12]))
	J = al<<12 | 26
	an = do
	goto aq
ar:
	m.StepsLeft = b - 1
	dq = Fn1440(m, an, am, J, 20)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto au
	}
	a5 = dq
	goto as
at:
	a6 = a5
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = y
	a7 = f + 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	K = a7
	goto D
E:
	L = 0
	dF = m.G1
	if dF == 2 {
		goto av
	}
	ap = C
	N = 3073
	aq = L
	z = l
	ar = f
	a8 = L
aw:
	dQ = m.G1
	if dQ == 2 {
		goto ax
	}
	as = L
ay:
	dX = m.G1
	if dX == 0 {
		goto az
	}
	O = ap
	au = aq
	P = a8
aA:
	dZ = m.G1
	if O != 0 {
		goto aB
	}
	a9 = 1
aC:
	av = 0
	d0 = m.G1
	if base.B2i32(d0 == av)|base.B2i32(as == av) != 0 {
		goto aD
	}
	ba = av
aE:
	if ba != 0 {
		goto aF
	}
	aw = au
aG:
	d3 = m.G1
	if d3 == 0 {
		goto aH
	}
	ax = O
	ay = N
aI:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(as == 1) != 0 {
		goto aJ
	}
	bd = z
aK:
	d8 = m.G1
	if d8 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ei = m.G1
	if ei == 1 {
		p = f
		q = l
		r = K
		s = 4
		goto a
	}
	bj = bi
	goto F
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 24
	dJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ap = dK
	N = dL
	aq = dM
	z = dN
	ar = dO
	a8 = dP
	goto aw
j:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bh
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = P
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 24
	bi = 0
	goto i
ax:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	as = dW
	goto ay
az:
	dY = m.G0
	g = dY - 32
	m.G0 = g
	at = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	O = base.B2i32(z == at)
	au = at
	P = g
	goto aA
aB:
	a9 = dZ
	goto aC
aD:
	ba = a9
	goto aE
aF:
	bb = 0
	m.StepsLeft = b - 1
	d1 = Fn2940(m, z, ar, bb, -1)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		be = O
		bf = N
		bg = au
		bh = bb
		goto j
	}
	aw = d1
	goto aG
aH:
	d4 = *(*int32)(unsafe.Add(a, _consts[12]))
	ax = P + 12
	ay = d4
	goto aI
aJ:
	m.StepsLeft = b - 1
	d6 = Fn5061(m, 2859, ax, aw, ay)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d7 = m.G1
	if d7 == bc {
		be = ax
		bf = ay
		bg = aw
		bh = bc
		goto j
	}
	bd = d6
	goto aK
aL:
	m.G0 = P + 32
	bi = bd
	goto i
G:
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b
	return ek
H:
	aB = 1
	m.StepsLeft = b - 1
	Fn4903(m, Q, aB, aB)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aB {
		p = Q
		q = az
		r = aA
		s = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn695(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bM, bN, bO, bP, bQ, y, bR, bS, bT, bU, bV, p, aU, d, z int32
	var e, bW, bX, bY, bZ, b0, b1, b2, c, b3, b4, b5, b6, G, b7, b8 int32
	var b9, aV, ca, cb, aW, H, cc, aX, cd, ce, I, cf, J, cg, ch, ci int32
	var cj, ck, q, cl, cm, cn, co, cp, cq, K, ah, ai, aj, ak, aY, cr int32
	var cs, ct, cu, cv, cw, cx, aZ, cy, cz, al, cA, a0, cB, cC, a1, cD int32
	var cE, cF, cG, cH, cI, cJ, r, cK, cL, cM, a2, a3, cN, am, cO, f int32
	var L, cP, N, cQ, cR, cS, cT, cU, an, cV, cW, cX, a4, a5, a6, cY int32
	var cZ, c0, c1, c2, c3, c4, O, c5, c6, c7, c8, A, B, P, c9, a7 int32
	var da, a8, db, dc, ao, dd, Q, de, df, a9, dg, s, dh, ba, ap, di int32
	var dj, dk, bb, dl, aq, ar, as, dm, dn, do, dp, dq, dr, at, ds, dt int32
	var du, au, dv, t, dw, R, dx, dy, dz, dA, dB, av, dC, dD, dE, bc int32
	var bd, be, dF, dG, dH, dI, dJ, dK, dL, S, dM, dN, dO, dP, C, D int32
	var T, dQ, bf, dR, bg, dS, dT, aw, dU, U, dV, dW, bh, dX, u, dY int32
	var bi, ax, dZ, d0, d1, bj, d2, ay, az, aA, d3, d4, d5, d6, d7, d8 int32
	var aB, d9, ea, eb, aC, ec, V, ed, aD, ee, ef, eg, eh, ei, aE, ej int32
	var ek, el, aF, aG, bk, em, en, eo, ep, eq, er, es, bl, et, eu, W int32
	var aH, ev, bm, ew, ex, bn, ey, ez, eA, eB, eC, eD, eE, aI, eF, eG int32
	var eH, bo, eI, g, eJ, bp, bq, X, Y, eK, Z, eL, eM, eN, eO, eP int32
	var v, eQ, eR, eS, eT, eU, eV, aJ, aa, aK, E, aL, br, eW, eX, eY int32
	var eZ, e0, e1, e2, aM, e3, e4, h, aN, ab, aO, ac, e5, bs, aP, e6 int32
	var bt, bu, e7, e8, aQ, e9, fa, aR, aS, fb, fc, bv, fd, bw, fe, bx int32
	var by, bz, bA, ff, fg, fh, fi, fj, fk, w, fl, fm, fn, bB, fo, bC int32
	var fp, fq, fr, ad, aT, fs, bD, ft, fu, fv, fw, fx, bE, fy, fz, ae int32
	var bF, fA, fB, fC, fD, fE, fF, fG, bG, fH, fI, af, ag, fJ, bH, fK int32
	var fL, bI, fM, fN, fO, fP, fQ, fR, fS, bJ, fT, fU, fV, bK, fW, bL int32
	var fX, i, j, k, l, n, o, fY, fZ, f0, f1, f2, f3, F, f4, f5 int32
	var f6 int32
	x = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	p = l0
	aU = x
	d = x
	z = x
	e = x
l:
	bW = m.G1
	if bW == 2 {
		goto m
	}
	c = x
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	G = aU
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	H = G
r:
	cc = m.G1
	aX = 0
	if base.B2i32(cc == aX)|base.B2i32(c == aX) != 0 {
		goto s
	}
	I = H
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 1) != 0 {
		goto u
	}
	am = p
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	f = am
	L = I
x:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	t = z
z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	V = L
B:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	g = d
D:
	eJ = m.G1
	if eJ == 0 {
		goto E
	}
	X = V
	Y = e
F:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 5) != 0 {
		goto G
	}
	bC = f
H:
	fp = m.G1
	if fp == 0 {
		goto I
	}
	ad = bC
	aT = X
J:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 6) != 0 {
		goto K
	}
	bL = ad
L:
	fX = m.G1
	if fX == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = bR
	aU = bV
	d = bS
	z = bT
	e = bU
	goto l
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = o
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	m.StepsLeft = b
	return 0
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	c = b2
	goto n
o:
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	m.StepsLeft = b - 1
	b6 = Fn4896(m, b5)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(b6 != 0)
	goto p
q:
	if G != 0 {
		f = p
		L = G
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[12]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	m.StepsLeft = b - 1
	aV = Fn4907(m, b9)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto N
	}
	aW = 0
O:
	H = aW
	goto r
N:
	ca = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+20)))
	aW = cb
	goto O
s:
	m.StepsLeft = b - 1
	cd = Fn4347(m, H)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = p
		j = H
		k = d
		l = z
		n = e
		o = 0
		goto a
	}
	I = cd
	goto t
u:
	J = 0
	cg = m.G1
	if cg == 2 {
		goto P
	}
	K = p
	ah = I
	ai = J
	aj = J
	ak = 398
	aY = J
Q:
	cr = m.G1
	if cr == 2 {
		goto R
	}
	aZ = J
S:
	cy = m.G1
	if cy == 0 {
		goto T
	}
	al = aY
U:
	cA = m.G1
	a0 = 0
	if base.B2i32(cA == a0)|base.B2i32(aZ == a0) != 0 {
		goto V
	}
	a1 = K
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	cN = m.G1
	if cN == a3 {
		i = p
		j = I
		k = d
		l = z
		n = e
		o = a3
		goto a
	}
	am = a2
	goto v
P:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = cl
	ah = cm
	ai = cn
	aj = co
	ak = cp
	aY = cq
	goto Q
Y:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = al
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	a2 = 0
	goto f
R:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = cx
	goto S
T:
	m.StepsLeft = b - 1
	cz = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	al = cz
	goto U
V:
	m.StepsLeft = b - 1
	cB = Fn869(m, K, ah, ai, aj, ak, al)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto Y
	}
	a1 = cB
	goto W
X:
	a2 = a1
	goto f
w:
	m.StepsLeft = b
	return am
y:
	N = 0
	cQ = m.G1
	if cQ == 2 {
		goto Z
	}
	a4 = N
	a5 = N
	a6 = N
aa:
	cY = m.G1
	if cY == 2 {
		goto ab
	}
	O = N
ac:
	c5 = m.G1
	if c5 == 0 {
		goto ad
	}
	A = a4
	B = a5
	P = a6
ae:
	c9 = m.G1
	if B != 0 {
		goto af
	}
	a7 = 1
ag:
	if a7 != 0 {
		goto ah
	}
	Q = A
ai:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(O == 1) != 0 {
		goto aj
	}
	s = Q
ak:
	dh = m.G1
	if dh == 0 {
		goto al
	}
	ap = B
am:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(O == 2) != 0 {
		goto an
	}
	bb = ap
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dv = m.G1
	if dv == 1 {
		i = f
		j = L
		k = d
		l = z
		n = e
		o = 2
		goto a
	}
	t = au
	goto z
Z:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(an)))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a4 = cV
	a5 = cX
	a6 = cW
	goto aa
c:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = as
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = P
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	au = 0
	goto b
ab:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	O = c4
	goto ac
ad:
	c6 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c7 = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	A = c6
	B = base.B2i32(c7 == 0)
	P = c8
	goto ae
af:
	a7 = c9
	goto ag
ah:
	da = m.G1
	a8 = 0
	if base.B2i32(da == a8)|base.B2i32(O == a8) != 0 {
		goto aq
	}
	ao = A
ar:
	dd = m.G1
	if dd == 0 {
		goto as
	}
	Q = ao
	goto ai
aq:
	m.StepsLeft = b - 1
	db = Fn1440(m, P, A, 8199, 8)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aq = A
		ar = B
		as = 0
		goto c
	}
	ao = db
	goto ar
as:
	au = ao
	goto b
aj:
	m.StepsLeft = b - 1
	df = Fn1440(m, P, Q, 7, 20)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dg = m.G1
	if dg == a9 {
		aq = Q
		ar = B
		as = a9
		goto c
	}
	s = df
	goto ak
al:
	ba = s + 12
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	ap = ba
	goto am
an:
	m.StepsLeft = b - 1
	dj = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		aq = s
		ar = ap
		as = 2
		goto c
	}
	bb = dj
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+16))) = bb
	au = s
	goto b
A:
	R = 0
	dx = m.G1
	if dx == 2 {
		goto at
	}
	bc = R
	bd = R
	be = R
au:
	dF = m.G1
	if dF == 2 {
		goto av
	}
	S = R
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	C = bc
	D = bd
	T = be
ay:
	dQ = m.G1
	if D != 0 {
		goto az
	}
	bf = 1
aA:
	if bf != 0 {
		goto aB
	}
	U = C
aC:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(S == 1) != 0 {
		goto aD
	}
	u = U
aE:
	dY = m.G1
	if dY == 0 {
		goto aF
	}
	ax = D
aG:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(S == 2) != 0 {
		goto aH
	}
	bj = ax
aI:
	d2 = m.G1
	if d2 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ec = m.G1
	if ec == 1 {
		i = f
		j = L
		k = d
		l = t
		n = e
		o = 3
		goto a
	}
	V = aC
	goto B
at:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bc = dC
	bd = dE
	be = dD
	goto au
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aA
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = T
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	aC = 0
	goto d
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	S = dL
	goto aw
ax:
	dN = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	dO = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, _consts[12]))
	C = dN
	D = base.B2i32(dO == 0)
	T = dP
	goto ay
az:
	bf = dQ
	goto aA
aB:
	dR = m.G1
	bg = 0
	if base.B2i32(dR == bg)|base.B2i32(S == bg) != 0 {
		goto aK
	}
	aw = C
aL:
	dU = m.G1
	if dU == 0 {
		goto aM
	}
	U = aw
	goto aC
aK:
	m.StepsLeft = b - 1
	dS = Fn1440(m, T, C, 8199, 8)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ay = C
		az = D
		aA = 0
		goto e
	}
	aw = dS
	goto aL
aM:
	aC = aw
	goto d
aD:
	m.StepsLeft = b - 1
	dW = Fn1440(m, T, U, 7, 20)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dX = m.G1
	if dX == bh {
		ay = U
		az = D
		aA = bh
		goto e
	}
	u = dW
	goto aE
aF:
	bi = u + 12
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	ax = bi
	goto aG
aH:
	m.StepsLeft = b - 1
	d0 = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		ay = u
		az = ax
		aA = 2
		goto e
	}
	bj = d0
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+16))) = bj
	aC = u
	goto d
C:
	aD = 0
	ee = m.G1
	if ee == 2 {
		goto aN
	}
	aF = 5
	aG = aD
	bk = aD
aO:
	em = m.G1
	if em == 2 {
		goto aP
	}
	bl = aD
aQ:
	et = m.G1
	if et == 0 {
		goto aR
	}
	W = aF
	aH = bk
aS:
	ev = m.G1
	bm = 0
	if base.B2i32(ev == bm)|base.B2i32(bl == bm) != 0 {
		goto aT
	}
	bn = W
aU:
	ey = m.G1
	if ey == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eI = m.G1
	if eI == 1 {
		i = f
		j = V
		k = d
		l = t
		n = e
		o = 4
		goto a
	}
	g = bo
	goto D
aN:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	ek = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = ej
	aG = ek
	bk = el
	goto aO
aW:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bo = 0
	goto g
aP:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bl = es
	goto aQ
aR:
	eu = *(*int32)(unsafe.Add(a, _consts[12]))
	W = aF<<12 | 26
	aH = eu
	goto aS
aT:
	m.StepsLeft = b - 1
	ew = Fn1440(m, aH, aG, W, 20)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto aW
	}
	bn = ew
	goto aU
aV:
	bo = bn
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	bp = g + 12
	*(*int32)(unsafe.Add(a, uint32(bp))) = V
	bq = g + 8
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	X = bq
	Y = bp
	goto F
G:
	Z = 0
	eL = m.G1
	if eL == 2 {
		goto aX
	}
	aJ = f
	aa = 3073
	aK = Z
	E = 415
	aL = g
	br = Z
aY:
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	aM = Z
a0:
	e3 = m.G1
	if e3 == 0 {
		goto a1
	}
	ab = aJ
	aO = aK
	ac = br
a2:
	e5 = m.G1
	if ab != 0 {
		goto a3
	}
	bs = 1
a4:
	aP = 0
	e6 = m.G1
	if base.B2i32(e6 == aP)|base.B2i32(aM == aP) != 0 {
		goto a5
	}
	bt = aP
a6:
	if bt != 0 {
		goto a7
	}
	aQ = aO
a8:
	e9 = m.G1
	if e9 == 0 {
		goto a9
	}
	aR = ab
	aS = aa
ba:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(aM == 1) != 0 {
		goto bb
	}
	bw = E
bc:
	fe = m.G1
	if fe == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fo = m.G1
	if fo == 1 {
		i = f
		j = X
		k = g
		l = t
		n = Y
		o = 5
		goto a
	}
	bC = bB
	goto H
aX:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	eR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aJ = eQ
	aa = eR
	aK = eS
	E = eT
	aL = eU
	br = eV
	goto aY
i:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bA
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ac
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 24
	bB = 0
	goto h
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aM = e2
	goto a0
a1:
	e4 = m.G0
	h = e4 - 32
	m.G0 = h
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	ab = base.B2i32(E == aN)
	aO = aN
	ac = h
	goto a2
a3:
	bs = e5
	goto a4
a5:
	bt = bs
	goto a6
a7:
	bu = 0
	m.StepsLeft = b - 1
	e7 = Fn2940(m, E, aL, bu, -1)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		bx = ab
		by = aa
		bz = aO
		bA = bu
		goto i
	}
	aQ = e7
	goto a8
a9:
	fa = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = ac + 12
	aS = fa
	goto ba
bb:
	m.StepsLeft = b - 1
	fc = Fn5061(m, 2859, aR, aQ, aS)
	a = m.M
	b = m.StepsLeft
	bv = 1
	fd = m.G1
	if fd == bv {
		bx = aR
		by = aS
		bz = aQ
		bA = bv
		goto i
	}
	bw = fc
	goto bc
bd:
	m.G0 = ac + 32
	bB = bw
	goto h
I:
	fq = *(*int32)(unsafe.Add(a, uint32(X)))
	fr = *(*int32)(unsafe.Add(a, uint32(Y)))
	ad = fq
	aT = fr
	goto J
K:
	bD = 0
	ft = m.G1
	if ft == 2 {
		goto be
	}
	ae = aT
	bF = bD
bf:
	fA = m.G1
	if fA == 2 {
		goto bg
	}
	bG = bD
bh:
	fH = m.G1
	if fH == 0 {
		goto bi
	}
	ag = bF
bj:
	fJ = m.G1
	bH = 0
	if base.B2i32(fJ == bH)|base.B2i32(bG == bH) != 0 {
		goto bk
	}
	bI = ae
bl:
	fM = m.G1
	if fM == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fW = m.G1
	if fW == 1 {
		i = ad
		j = aT
		k = g
		l = t
		n = Y
		o = 6
		goto a
	}
	bL = bK
	goto L
be:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 8
	fx = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bE)))
	fz = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ae = fy
	bF = fz
	goto bf
bn:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = ag
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	bK = 0
	goto j
bg:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bG = fG
	goto bh
bi:
	fI = m.G0
	af = fI - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bj
bk:
	m.StepsLeft = b - 1
	fK = Fn171(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bn
	}
	bI = fK
	goto bl
bm:
	m.G0 = ag + 16
	bK = bI
	goto j
M:
	m.StepsLeft = b
	return bL
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, c, r, o, aj, aV int32
	var aW, aX, aY, aZ, a0, a1, d, a2, s, a3, a4, a5, a6, t, a7, a8 int32
	var a9, ak, ba, bb, al, u, bc, am, bd, be, v, bf, an, bg, bh, bi int32
	var bj, bk, g, bl, bm, bn, bo, bp, bq, w, H, I, J, K, ao, br int32
	var bs, bt, bu, bv, bw, bx, ap, by, bz, L, bA, aq, bB, bC, ar, bD int32
	var bE, bF, bG, bH, bI, bJ, h, bK, bL, bM, as, at, bN, N, bO, O int32
	var p, bP, x, bQ, P, y, bR, au, av, bS, bT, Q, bU, z, bV, R int32
	var bW, bX, bY, bZ, b0, S, b1, b2, b3, T, U, aw, b4, b5, b6, b7 int32
	var b8, b9, ca, ax, cb, cc, A, V, cd, ay, ce, cf, az, cg, ch, ci int32
	var cj, ck, cl, cm, W, cn, co, cp, aA, cq, e, cr, cs, B, ct, cu int32
	var cv, cw, cx, i, cy, cz, cA, cB, cC, cD, X, C, Y, D, Z, aB int32
	var cE, cF, cG, cH, cI, cJ, cK, aa, cL, cM, f, ab, E, ac, F, cN int32
	var aC, ad, cO, aD, aE, cP, cQ, ae, cR, cS, af, ag, cT, cU, aF, cV int32
	var cW, aG, aH, aI, aJ, cX, cY, cZ, c0, c1, c2, j, c3, c4, c5, c6 int32
	var c7, c8, ah, aK, c9, aL, da, db, k, l, n, dc, dd, de, df, dg int32
	var dh, G, di, dj, dk int32
	_ = cU
	ai = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	c = l0
	r = l1
	o = l2
	aj = ai
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	d = ai
j:
	a2 = m.G1
	if a2 != 0 {
		goto k
	}
	s = base.B2i32(2 <= uint32(c))
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	t = s
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	u = t
p:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(d == am) != 0 {
		goto q
	}
	v = u
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	N = c
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	O = N
	p = v
v:
	bP = m.G1
	if bP != 0 {
		goto w
	}
	x = base.B2i32(O == 0)
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	y = x
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	Q = y
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	z = Q
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	e = z
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
G:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ah = e
	aK = p
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aR
	r = aU
	o = aS
	aj = aT
	goto h
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = n
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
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
	d = a1
	goto j
k:
	s = aj
	goto l
m:
	if s != 0 {
		ah = c
		aK = s
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a6 = Fn4896(m, a5)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(a6 != 0)
	goto n
o:
	if t != 0 {
		O = c
		p = t
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	ak = Fn4907(m, a9)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto O
	}
	al = 0
P:
	u = al
	goto p
O:
	ba = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	al = bb
	goto P
q:
	m.StepsLeft = b - 1
	bd = Fn4347(m, u)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = c
		l = u
		n = 0
		goto a
	}
	v = bd
	goto r
s:
	an = 0
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	w = o
	H = v
	I = c
	J = r
	K = 398
	ao = an
R:
	br = m.G1
	if br == 2 {
		goto S
	}
	ap = an
T:
	by = m.G1
	if by == 0 {
		goto U
	}
	L = ao
V:
	bA = m.G1
	aq = 0
	if base.B2i32(bA == aq)|base.B2i32(ap == aq) != 0 {
		goto W
	}
	ar = w
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	bN = m.G1
	if bN == at {
		k = c
		l = v
		n = at
		goto a
	}
	N = as
	goto t
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w = bl
	H = bm
	I = bn
	J = bo
	K = bp
	ao = bq
	goto R
Z:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	as = 0
	goto c
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ap = bx
	goto T
U:
	m.StepsLeft = b - 1
	bz = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	L = bz
	goto V
W:
	m.StepsLeft = b - 1
	bB = Fn869(m, w, H, I, J, K, L)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto Z
	}
	ar = bB
	goto X
Y:
	as = ar
	goto c
u:
	m.StepsLeft = b
	return N
w:
	x = O
	goto x
y:
	if x != 0 {
		z = x
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P == 2 {
		z = P
		goto b
	}
	y = P
	goto z
A:
	au = 1
	av = 0
	m.StepsLeft = b - 1
	bS = Fn675(m, o, y, au, av, av)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == au {
		k = y
		l = p
		n = 2
		goto a
	}
	Q = bS
	goto B
C:
	m.StepsLeft = b
	return Q
D:
	R = 0
	bW = m.G1
	if bW == 2 {
		goto aa
	}
	T = 5
	U = R
	aw = R
ab:
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	ax = R
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	A = T
	V = aw
af:
	cd = m.G1
	ay = 0
	if base.B2i32(cd == ay)|base.B2i32(ax == ay) != 0 {
		goto ag
	}
	az = A
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		k = z
		l = p
		n = 3
		goto a
	}
	e = aA
	goto E
aa:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = b1
	U = b2
	aw = b3
	goto ab
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	aA = 0
	goto d
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ax = ca
	goto ad
ae:
	cc = *(*int32)(unsafe.Add(a, _consts[12]))
	A = T<<12 | 26
	V = cc
	goto af
ag:
	m.StepsLeft = b - 1
	ce = Fn1440(m, V, U, A, 20)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aj
	}
	az = ce
	goto ah
ai:
	aA = az
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934602
	goto G
H:
	B = 0
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	X = o
	C = 3073
	Y = B
	D = 437
	Z = e
	aB = B
al:
	cE = m.G1
	if cE == 2 {
		goto am
	}
	aa = B
an:
	cL = m.G1
	if cL == 0 {
		goto ao
	}
	E = X
	ac = Y
	F = aB
ap:
	cN = m.G1
	if E != 0 {
		goto aq
	}
	aC = 1
ar:
	ad = 0
	cO = m.G1
	if base.B2i32(cO == ad)|base.B2i32(aa == ad) != 0 {
		goto as
	}
	aD = ad
at:
	if aD != 0 {
		goto au
	}
	ae = ac
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
	af = E
	ag = C
ax:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(aa == 1) != 0 {
		goto ay
	}
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		k = e
		l = p
		n = 4
		goto a
	}
	goto I
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	X = cy
	C = cz
	Y = cA
	D = cB
	Z = cC
	aB = cD
	goto al
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aJ
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	goto e
am:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aa = cK
	goto an
ao:
	cM = m.G0
	f = cM - 32
	m.G0 = f
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	E = base.B2i32(D == ab)
	ac = ab
	F = f
	goto ap
aq:
	aC = cN
	goto ar
as:
	aD = aC
	goto at
au:
	aE = 0
	m.StepsLeft = b - 1
	cP = Fn2940(m, D, Z, aE, -1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aG = E
		aH = C
		aI = ac
		aJ = aE
		goto f
	}
	ae = cP
	goto av
aw:
	cS = *(*int32)(unsafe.Add(a, _consts[12]))
	af = F + 12
	ag = cS
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn5061(m, 2859, af, ae, ag)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cV = m.G1
	if cV == aF {
		aG = af
		aH = ag
		aI = ae
		aJ = aF
		goto f
	}
	goto az
aA:
	m.G0 = F + 32
	goto e
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return c8
L:
	aL = 1
	m.StepsLeft = b - 1
	Fn4903(m, ah, 0, aL)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aL {
		k = ah
		l = aK
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, aL, aM, aN, aO, aP, q, aQ, aR, aS, aT, c, r, o, ak, aU int32
	var aV, aW, aX, aY, aZ, a0, d, a1, s, a2, a3, a4, a5, t, a6, a7 int32
	var a8, al, a9, ba, am, u, bb, an, bc, bd, v, be, ao, bf, bg, bh int32
	var bi, bj, g, bk, bl, bm, bn, bo, bp, w, H, I, J, K, ap, bq int32
	var br, bs, bt, bu, bv, bw, aq, bx, by, L, bz, ar, bA, bB, as, bC int32
	var bD, bE, bF, bG, bH, bI, h, bJ, bK, bL, at, au, bM, N, bN, O int32
	var p, bO, x, bP, P, y, bQ, Q, bR, bS, R, bT, z, bU, S, bV int32
	var bW, bX, bY, bZ, T, b0, b1, b2, U, V, av, b3, b4, b5, b6, b7 int32
	var b8, b9, aw, ca, cb, A, W, cc, ax, cd, ce, ay, cf, cg, ch, ci int32
	var cj, ck, cl, X, cm, cn, co, az, cp, e, cq, cr, B, cs, ct, cu int32
	var cv, cw, i, cx, cy, cz, cA, cB, cC, Y, C, Z, D, aa, aA, cD int32
	var cE, cF, cG, cH, cI, cJ, ab, cK, cL, f, ac, E, ad, F, cM, aB int32
	var ae, cN, aC, aD, cO, cP, af, cQ, cR, ag, ah, cS, cT, aE, cU, cV int32
	var aF, aG, aH, aI, cW, cX, cY, cZ, c0, c1, j, c2, c3, c4, c5, c6 int32
	var c7, ai, aJ, c8, aK, c9, da, k, l, n, db, dc, dd, de, df, dg int32
	var G, dh, di, dj int32
	_ = cT
	aj = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	c = l0
	r = l1
	o = l2
	ak = aj
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	d = aj
j:
	a1 = m.G1
	if a1 != 0 {
		goto k
	}
	s = base.B2i32(2 <= uint32(c))
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	t = s
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	u = t
p:
	bb = m.G1
	an = 0
	if base.B2i32(bb == an)|base.B2i32(d == an) != 0 {
		goto q
	}
	v = u
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	N = c
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	O = N
	p = v
v:
	bO = m.G1
	if bO != 0 {
		goto w
	}
	x = base.B2i32(O == 0)
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	y = x
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	R = y
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	z = R
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	e = z
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
G:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	ai = e
	aJ = p
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	da = m.G1
	if da == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aQ
	r = aT
	o = aR
	ak = aS
	goto h
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = n
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d = a0
	goto j
k:
	s = ak
	goto l
m:
	if s != 0 {
		ai = c
		aJ = s
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	a5 = Fn4896(m, a4)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(a5 != 0)
	goto n
o:
	if t != 0 {
		O = c
		p = t
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	al = Fn4907(m, a8)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto O
	}
	am = 0
P:
	u = am
	goto p
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	am = ba
	goto P
q:
	m.StepsLeft = b - 1
	bc = Fn4347(m, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = c
		l = u
		n = 0
		goto a
	}
	v = bc
	goto r
s:
	ao = 0
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	w = o
	H = v
	I = c
	J = r
	K = 398
	ap = ao
R:
	bq = m.G1
	if bq == 2 {
		goto S
	}
	aq = ao
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	L = ap
V:
	bz = m.G1
	ar = 0
	if base.B2i32(bz == ar)|base.B2i32(aq == ar) != 0 {
		goto W
	}
	as = w
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bM = m.G1
	if bM == au {
		k = c
		l = v
		n = au
		goto a
	}
	N = at
	goto t
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w = bk
	H = bl
	I = bm
	J = bn
	K = bo
	ap = bp
	goto R
Z:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	at = 0
	goto c
S:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aq = bw
	goto T
U:
	m.StepsLeft = b - 1
	by = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	L = by
	goto V
W:
	m.StepsLeft = b - 1
	bA = Fn869(m, w, H, I, J, K, L)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto Z
	}
	as = bA
	goto X
Y:
	at = as
	goto c
u:
	m.StepsLeft = b
	return N
w:
	x = O
	goto x
y:
	if x != 0 {
		z = x
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P == 2 {
		z = P
		goto b
	}
	y = P
	goto z
A:
	Q = 1
	m.StepsLeft = b - 1
	bR = Fn675(m, o, y, Q, Q, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == Q {
		k = y
		l = p
		n = 2
		goto a
	}
	R = bR
	goto B
C:
	m.StepsLeft = b
	return R
D:
	S = 0
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	U = 5
	V = S
	av = S
ab:
	b3 = m.G1
	if b3 == 2 {
		goto ac
	}
	aw = S
ad:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	A = U
	W = av
af:
	cc = m.G1
	ax = 0
	if base.B2i32(cc == ax)|base.B2i32(aw == ax) != 0 {
		goto ag
	}
	ay = A
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cp = m.G1
	if cp == 1 {
		k = z
		l = p
		n = 3
		goto a
	}
	e = az
	goto E
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	b1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = b0
	V = b1
	av = b2
	goto ab
aj:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	az = 0
	goto d
ac:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aw = b9
	goto ad
ae:
	cb = *(*int32)(unsafe.Add(a, _consts[12]))
	A = U<<12 | 26
	W = cb
	goto af
ag:
	m.StepsLeft = b - 1
	cd = Fn1440(m, W, V, A, 20)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aj
	}
	ay = cd
	goto ah
ai:
	az = ay
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934602
	goto G
H:
	B = 0
	cs = m.G1
	if cs == 2 {
		goto ak
	}
	Y = o
	C = 3073
	Z = B
	D = 438
	aa = e
	aA = B
al:
	cD = m.G1
	if cD == 2 {
		goto am
	}
	ab = B
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	E = Y
	ad = Z
	F = aA
ap:
	cM = m.G1
	if E != 0 {
		goto aq
	}
	aB = 1
ar:
	ae = 0
	cN = m.G1
	if base.B2i32(cN == ae)|base.B2i32(ab == ae) != 0 {
		goto as
	}
	aC = ae
at:
	if aC != 0 {
		goto au
	}
	af = ad
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ag = E
	ah = C
ax:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ab == 1) != 0 {
		goto ay
	}
az:
	cV = m.G1
	if cV == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		k = e
		l = p
		n = 4
		goto a
	}
	goto I
ak:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Y = cx
	C = cy
	Z = cz
	D = cA
	aa = cB
	aA = cC
	goto al
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aI
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto e
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ab = cJ
	goto an
ao:
	cL = m.G0
	f = cL - 32
	m.G0 = f
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	E = base.B2i32(D == ac)
	ad = ac
	F = f
	goto ap
aq:
	aB = cM
	goto ar
as:
	aC = aB
	goto at
au:
	aD = 0
	m.StepsLeft = b - 1
	cO = Fn2940(m, D, aa, aD, -1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aF = E
		aG = C
		aH = ad
		aI = aD
		goto f
	}
	af = cO
	goto av
aw:
	cR = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = F + 12
	ah = cR
	goto ax
ay:
	m.StepsLeft = b - 1
	cT = Fn5061(m, 2859, ag, af, ah)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cU = m.G1
	if cU == aE {
		aF = ag
		aG = ah
		aH = af
		aI = aE
		goto f
	}
	goto az
aA:
	m.G0 = F + 32
	goto e
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return c7
L:
	aK = 1
	m.StepsLeft = b - 1
	Fn4903(m, ai, 0, aK)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == aK {
		k = ai
		l = aJ
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn842(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, aj, ak, al, am, an, f, ao, ap, aq, ar, as, w, J, K, i int32
	var L, at, au, av, aw, ax, ay, az, j, aA, N, O, P, aB, x, k int32
	var Q, y, aC, aD, aE, g, l, aF, R, z, aG, aH, aI, aJ, aK, A int32
	var aL, aM, aN, B, C, n, aO, aP, aQ, aR, aS, aT, aU, D, aV, aW int32
	var S, aX, aY, o, aZ, T, U, a0, a1, p, a2, a3, V, a4, W, a5 int32
	var X, Y, a6, a7, a8, a9, ba, bb, E, bc, bd, be, Z, bf, q, bg int32
	var aa, bh, b, r, bi, bj, ab, ac, s, ad, bk, bl, d, t, bm, bn int32
	var u, bo, ae, bp, bq, v, br, af, bs, ag, ah, bt, bu, ai, bv, F int32
	var G, H, I, bw, bx, by, bz, bA, bB, h, bC, bD, bE int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	w = l0
	J = e
	K = e
	i = 1
	L = e
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	j = e
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	x = J
	k = K
	Q = e
	y = L
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	g = x
	l = k
k:
	aF = m.G1
	R = 0
	if base.B2i32(aF == R)|base.B2i32(j == R) != 0 {
		goto l
	}
	q = l
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	ab = g
	ac = q
o:
	s = ab
	ad = ac
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	d = s
	t = ad
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	u = i
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	v = u
x:
	br = m.G1
	if br == 0 {
		goto y
	}
z:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	ai = v
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = ap
	J = aq
	K = ar
	i = ao
	L = as
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = c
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
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = N + 24
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = *(*int32)(unsafe.Add(a, uint32(P+12)))
	x = P
	k = N
	Q = aB
	y = O
	goto i
j:
	if Q != 0 {
		s = x
		ad = k
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	g = aD
	l = aE
	goto k
l:
	z = 0
	aG = m.G1
	if aG == 2 {
		goto D
	}
	B = l
	C = z
	n = 17109224
E:
	aO = m.G1
	if aO == 2 {
		goto F
	}
	D = z
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	S = z
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	o = B
K:
	aZ = m.G1
	T = 0
	if base.B2i32(aZ == T)|base.B2i32(D == T) != 0 {
		goto L
	}
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	p = o
O:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(D == 1) != 0 {
		goto P
	}
	W = p
Q:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bf = m.G1
	if bf == 1 {
		F = g
		G = l
		H = i
		I = 0
		goto a
	}
	q = Z
	goto m
D:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = aL
	C = aM
	n = aN
	goto E
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Y
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	Z = 0
	goto b
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = aU
	goto G
H:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	S = base.B2i32(aW&2 == 0)
	goto I
J:
	if S != 0 {
		p = B
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	o = aY
	goto K
L:
	U = 0
	m.StepsLeft = c - 1
	Fn1016(m, o, 16865465, U)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		X = o
		Y = U
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = c - 1
	a3 = Fn1446(m, p, 0, C, n, 20)
	a = m.M
	c = m.StepsLeft
	V = 1
	a4 = m.G1
	if a4 == V {
		X = p
		Y = V
		goto c
	}
	W = a3
	goto Q
R:
	Z = W
	goto b
n:
	aa = 24
	bh = *(*int32)(unsafe.Add(a, uint32(g+aa)))
	b = *(*int32)(unsafe.Add(a, uint32(bh+aa)))
	*(*int32)(unsafe.Add(a, uint32(g+132))) = b
	*(*int32)(unsafe.Add(a, uint32(q+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b + 18652
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b + 12508
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = r
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = bj
	ac = b + 12488
	goto o
q:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	d = bl
	t = s + 12476
	goto r
s:
	if d != 0 {
		v = i
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	u = bn
	goto t
u:
	m.StepsLeft = c - 1
	Fn1016(m, u, 16812010, 0)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bp = m.G1
	if bp == ae {
		F = d
		G = t
		H = u
		I = ae
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = af
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	goto z
A:
	ag = 0
	ah = 1
	m.StepsLeft = c - 1
	bt = Fn828(m, d, v, w, ag, ag, ah)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == ah {
		F = d
		G = t
		H = v
		I = 2
		goto a
	}
	ai = bt
	goto B
C:
	m.StepsLeft = c
	return ai
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, V, W, X, Y, j, Z, aa, ab, ac, ad, h, r, d, D int32
	var E, ae, af, ag, ah, ai, aj, ak, i, al, am, F, an, G, ao, ap int32
	var aq, s, t, y, z, ar, H, I, as, at, e, au, av, aw, ax, k int32
	var ay, J, az, aA, K, aB, f, aC, aD, g, aE, L, aF, aG, aH, aI int32
	var aJ, aK, aL, N, aM, aN, aO, aP, aQ, aR, aS, O, aT, aU, u, aV int32
	var P, Q, aW, aX, R, aY, aZ, a0, a1, a2, a3, S, a4, a5, a6, a7 int32
	var a8, T, a9, c, ba, bb, bc, v, w, bd, A, B, be, bf, C, bg int32
	var bh, bi, l, n, o, p, bj, bk, bl, bm, bn, bo, q, bp, bq, br int32
	x = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	h = l0
	r = l1
	d = l2
	D = x
	E = x
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	i = x
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	s = h
	t = r
	y = D
	z = E
j:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(i == H) != 0 {
		goto k
	}
	e = s
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	k = t
n:
	ay = m.G1
	if k != 0 {
		goto o
	}
	J = 1
p:
	if J == 0 {
		v = k
		w = d
		goto b
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	f = k
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	g = d
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	c = f
v:
	ba = m.G1
	if ba == 0 {
		goto w
	}
x:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	v = c
	w = g
b:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	A = v
	B = w
c:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = e
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	bi = m.G1
	if bi == 0 {
		goto F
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
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = Z
	r = ad
	d = aa
	D = ab
	E = ac
	goto f
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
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
	i = ak
	goto h
i:
	am = base.B2i32(0 < h)
	if 0 < h {
		goto G
	}
	F = 17857320
H:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < h {
		goto I
	}
	G = 0
J:
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	aq = Fn4895(m, ap)
	a = m.M
	b = m.StepsLeft
	s = h - am
	t = G + r
	y = aq
	z = an
	goto j
G:
	F = r
	goto H
I:
	G = 4
	goto J
k:
	I = 0
	m.StepsLeft = b - 1
	as = Fn869(m, d, z, s, t, I, y)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		l = s
		n = t
		o = d
		p = I
		goto a
	}
	e = as
	goto l
m:
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	ax = Fn4896(m, aw)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(base.B2i32(ax != 0) == 0)
	goto n
o:
	J = ay
	goto p
q:
	m.StepsLeft = b - 1
	aA = Fn1043(m, e, 17109288)
	a = m.M
	b = m.StepsLeft
	K = 1
	aB = m.G1
	if aB == K {
		l = e
		n = k
		o = d
		p = K
		goto a
	}
	f = aA
	goto r
s:
	if f == 0 {
		A = f
		B = d
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 10 {
		A = f
		B = d
		goto c
	}
	g = f + 32
	goto t
u:
	L = 0
	aF = m.G1
	if aF == 2 {
		goto K
	}
	N = L
L:
	aM = m.G1
	if aM == 2 {
		goto M
	}
	O = L
N:
	aT = m.G1
	if aT == 0 {
		goto O
	}
	u = N
P:
	aV = m.G1
	P = 0
	if base.B2i32(aV == P)|base.B2i32(O == P) != 0 {
		goto Q
	}
	R = u
R:
	aY = m.G1
	if aY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G1
	if a9 == 1 {
		l = e
		n = f
		o = g
		p = 2
		goto a
	}
	c = T
	goto v
K:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	N = aL
	goto L
T:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + S
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = u
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + S
	T = 0
	goto d
M:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	O = aS
	goto N
O:
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	u = aU
	goto P
Q:
	Q = 0
	m.StepsLeft = b - 1
	aW = Fn2943(m, u, Q)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto T
	}
	R = aW
	goto R
S:
	T = R
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	if c == 0 {
		v = c
		w = g
		goto b
	}
	if c&3 != 0 {
		v = c
		w = g
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn1499(m, e, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = e
		n = c
		o = g
		p = 3
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return e
B:
	bf = *(*int32)(unsafe.Add(a, _consts[11]))
	C = bf
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16807157, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		l = C
		n = A
		o = B
		p = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn939(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, ax, ay, f int32
	var i, A, B, s, j, k, l, az, aA, aB, aC, aD, aE, aF, t, aG int32
	var Z, aH, aI, g, aJ, n, aK, o, aa, ab, p, u, ac, v, ad, h int32
	var q, ae, aL, af, aM, aN, ag, aO, aP, w, r, aQ, C, aR, aS, aT int32
	var aU, aV, x, aW, aX, aY, aZ, y, D, E, F, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, ah, ai, a8, a9, aj, ba, bb, bc, bd, be, bf, bg, z int32
	var bh, bi, bj, ak, al, bk, G, bl, H, I, J, K, L, N, O, bm int32
	var bn, P, bo, bp, bq, Q, R, S, T, U, V, W, X, Y, br, bs int32
	var bt, bu, bv, bw, e, bx, by, bz int32
	c = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	f = l0
	i = c
	A = c
	B = c
	s = c
	j = c
	k = c
	l = c
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	t = c
h:
	aG = m.G1
	Z = 0
	if base.B2i32(aG == Z)|base.B2i32(t == Z) != 0 {
		goto i
	}
	g = A
j:
	aJ = m.G1
	if aJ != 0 {
		goto k
	}
	n = base.B2i32(g == 0)
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	ab = g
	p = n
	u = s
	ac = j
	v = l
n:
	ad = i
	h = ab
	q = ac
	ae = k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto p
	}
	w = ad
	r = ae
q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	G = w
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	H = G
	I = h
	J = p
	K = u
	L = q
	N = r
	O = v
b:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	P = f
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 2) != 0 {
		goto w
	}
x:
	bq = m.G1
	if bq == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 32
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = ar
	i = ay
	A = as
	B = at
	s = au
	j = av
	k = aw
	l = ax
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = Y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 32
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = aF
	goto h
i:
	m.StepsLeft = b - 1
	aH = Fn1043(m, f, 17109780)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		Q = f
		R = i
		S = A
		T = B
		U = s
		V = j
		W = k
		X = l
		Y = 0
		goto a
	}
	g = aH
	goto j
k:
	n = B
	goto l
m:
	if n != 0 {
		H = i
		I = g
		J = n
		K = s
		L = j
		N = k
		O = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 10 {
		H = i
		I = g
		J = n
		K = o
		L = j
		N = k
		O = l
		goto b
	}
	aa = 0
	ab = aa
	p = o + 8
	u = o
	ac = aa
	v = o + 16
	goto n
p:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af&8192 == 0 {
		goto z
	}
	if uint32(h) < uint32(int32(uint32(af)>>15)&127) {
		ag = p
		goto c
	}
A:
	m.StepsLeft = b
	return f
c:
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	aP = *(*int32)(unsafe.Add(a, uint32(ag+q)))
	w = aP
	r = aO
	goto q
z:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM <= h {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = aN
	goto c
r:
	C = 0
	aR = m.G1
	if aR == 2 {
		goto B
	}
	y = w
	D = r
	E = C
	F = C
C:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto D
	}
	ah = C
E:
	if base.B2i32(a0 == 0)|base.B2i32(ah == 0) != 0 {
		goto F
	}
	aj = y
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bk = m.G1
	if bk == al {
		Q = f
		R = w
		S = h
		T = p
		U = u
		V = q
		W = r
		X = v
		Y = al
		goto a
	}
	G = ak
	goto s
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aW
	D = aX
	E = aY
	F = aZ
	goto C
I:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ai
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = F
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	ak = 0
	goto d
D:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ah = a7
	goto E
F:
	ai = 0
	m.StepsLeft = b - 1
	a8 = Fn4928(m, y, D, E, F, 10, ai)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto I
	}
	aj = a8
	goto G
H:
	ak = aj
	goto d
t:
	ad = G
	h = h + 1
	q = q + 4
	ae = r
	goto o
u:
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	P = bn
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16790029, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		Q = P
		R = H
		S = I
		T = J
		U = K
		V = L
		W = N
		X = O
		Y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, at, au, av, aw, ax, f, ay, az, aA, aB, aC, o, e, K, L int32
	var p, aD, aE, aF, aG, aH, aI, aJ, g, aK, aL, N, aM, q, h, aN int32
	var O, aO, aP, aQ, aR, aS, P, aT, aU, r, B, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, Q, a3, a4, R, a5, a6, a7, a8, a9, ba, bb, S, bc int32
	var bd, be, T, bf, i, bg, bh, bi, U, V, j, s, bj, bk, bl, W int32
	var bm, X, d, bn, Y, C, t, bo, Z, aa, ab, ac, u, bp, bq, D int32
	var br, bs, bt, bu, bv, E, bw, bx, by, k, ad, ae, bz, bA, bB, bC int32
	var bD, bE, bF, F, bG, bH, bI, v, G, bJ, af, bK, bL, c, bM, bN int32
	var bO, ag, bP, bQ, ah, ai, H, aj, bR, ak, al, am, an, bS, bT, bU int32
	var bV, bW, bX, I, bY, bZ, b0, ao, b1, ap, aq, w, b2, b3, ar, b4 int32
	var b5, as, J, b6, x, y, z, A, b7, b8, b9, ca, cb, cc, l, cd int32
	var ce, cf int32
	n = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	o = l0
	e = l1
	K = n
	L = n
	p = n
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = n
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	q = K
	h = L
k:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(g == O) != 0 {
		goto l
	}
	i = o
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	j = i
	s = q
o:
	bj = m.G1
	if bj|s == 0 {
		d = j >> 1
		goto p
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	X = s
r:
	d = X
p:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	C = j
	t = p
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	u = C
v:
	bp = m.G1
	if bp|u != 0 {
		goto w
	}
	aq = 1
	w = d<<(uint(aq)%32) | aq
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	as = w
B:
	J = as
b:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = ay
	e = aC
	K = az
	L = aA
	p = aB
	goto g
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = A
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto i
j:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	aM = *(*int32)(unsafe.Add(a, _consts[34]))
	q = aM
	h = N
	goto k
l:
	aO = m.G1
	if aO == 2 {
		goto D
	}
	r = o
	B = q
E:
	aV = m.G1
	aW = m.G1
	if aW == 2 {
		goto F
	}
	Q = 0
G:
	if base.B2i32(aV == 0)|base.B2i32(Q == 0) != 0 {
		goto H
	}
	R = r
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		x = o
		y = q
		z = p
		A = 0
		goto a
	}
	i = T
	goto m
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	aU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = aT
	B = aU
	goto E
K:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	T = 0
	goto c
F:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Q = a2
	goto G
H:
	m.StepsLeft = b - 1
	a3 = Fn4807(m, r, B, 2)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto K
	}
	R = a3
	goto I
J:
	T = R
	goto c
n:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bh&32 != 0 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+16)))
	U = bi
M:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
	s = base.B2i32(V&1 == 0)
	goto o
L:
	U = i + 8
	goto M
q:
	m.StepsLeft = b - 1
	bl = Fn2657(m, j)
	a = m.M
	b = m.StepsLeft
	W = 1
	bm = m.G1
	if bm == W {
		x = j
		y = s
		z = p
		A = W
		goto a
	}
	X = bl
	goto r
s:
	Y = 2
	C = Y
	t = base.B2i32(e == Y)
	goto t
u:
	if t != 0 {
		J = C
		goto b
	}
	if e&1 == 0 {
		u = base.B2i32(d+1073741824 < 0)
		goto v
	}
	Z = e>>1 - d
	aa = 0
	if aa < Z {
		goto N
	}
	ab = aa
O:
	ac = 1
	J = ab<<(uint(ac)%32) | ac
	goto b
N:
	ab = Z
	goto O
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	ap = u
Q:
	w = ap
	goto x
P:
	D = 0
	br = m.G1
	if br == 2 {
		goto R
	}
	k = d
	ad = D
	ae = D
S:
	bz = m.G1
	if bz == 2 {
		goto T
	}
	F = D
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	v = ad
	G = ae
W:
	bJ = m.G1
	af = 0
	if base.B2i32(bJ == af)|base.B2i32(F == af) != 0 {
		goto X
	}
	c = v
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
aa:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(F == 1) != 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = m.G1
	if b1 == 1 {
		x = u
		y = d
		z = t
		A = 2
		goto a
	}
	ap = ao
	goto Q
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	by = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = bw
	ad = by
	ae = bx
	goto S
e:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	ao = 0
	goto d
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	F = bF
	goto U
V:
	bH = *(*int32)(unsafe.Add(a, _consts[35]))
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	v = bI
	G = bH
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn1440(m, v, G, 10, 20)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		am = v
		an = 0
		goto e
	}
	c = bK
	goto Y
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bN&-253953 | 57344
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bP = m.G1
	if bP == ag {
		am = c
		an = ag
		goto e
	}
	goto ac
ad:
	ah = k >> 31
	ai = ah ^ k - ah
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&16384 != 0 {
		goto ae
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ai
	ak = H
	al = 1
af:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = al
	if k < 0 {
		goto ag
	}
ah:
	ao = c
	goto d
ae:
	aj = H&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = aj
	al = ai
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak & -8193
	goto ah
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	goto z
A:
	ar = 1
	m.StepsLeft = b - 1
	b4 = Fn5050(m, e, 45, ar, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ar {
		x = w
		y = d
		z = t
		A = 3
		goto a
	}
	as = b4
	goto B
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return J
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB, aC, g, k int32
	var d, e, F, G, H, aD, aE, aF, aG, aH, aI, aJ, l, aK, W, aL int32
	var aM, I, aN, X, aO, aP, Y, s, J, Z, aa, aQ, h, aR, aS, ab int32
	var n, K, aT, o, aU, aV, ac, aW, L, aX, aY, t, ad, aZ, a0, N int32
	var O, a1, u, p, v, w, a2, P, ae, a3, a4, a5, a6, a7, i, a8 int32
	var a9, ba, bb, bc, bd, x, Q, R, af, y, ag, be, bf, bg, bh, bi int32
	var bj, bk, ah, bl, bm, S, bn, ai, bo, T, U, z, q, bp, aj, ak int32
	var bq, br, al, bs, bt, bu, bv, bw, bx, by, j, bz, bA, bB, am, bC int32
	var V, bD, an, bE, bF, ao, bG, ap, aq, bH, A, B, C, D, E, bI int32
	var bJ, bK, bL, bM, bN, f, bO, bP, bQ int32
	r = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	g = l0
	k = l1
	d = l2
	e = l3
	F = r
	G = r
	H = r
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	l = r
h:
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(l == W) != 0 {
		goto i
	}
	I = G
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	n = F
	K = H
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	o = I
n:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	L = K
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	u = g
	p = n
	v = o
	w = L
r:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
	V = u
t:
	bD = m.G1
	if V&-3 != 0 {
		goto u
	}
	an = 1
v:
	if an == 0 {
		aq = p
		goto w
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
y:
	ao = p
z:
	bG = m.G1
	if bG != 0 {
		goto A
	}
	ap = k
B:
	aq = ap
w:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aw
	k = aC
	d = ax
	e = ay
	F = az
	G = aA
	H = aB
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = E
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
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
	l = aJ
	goto h
i:
	m.StepsLeft = b - 1
	aL = Fn1043(m, g, 17109404)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		A = g
		B = F
		C = G
		D = H
		E = 0
		goto a
	}
	I = aL
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&8192 != 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = aO
	s = aP
E:
	J = 2
	if s == 0 {
		h = J
		goto b
	}
	if e < 0 {
		goto F
	}
	if s <= e {
		h = J
		goto b
	}
	aa = e
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+aa<<2)))
	h = aQ
b:
	aR = base.B2i32(h != 2)
	if h != 2 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ab = aS
I:
	n = ab & -3
	K = aR
	goto l
D:
	Y = d + 8
	s = int32(uint32(X)>>15) & 127
	goto E
F:
	Z = s + e
	if 0 <= Z {
		aa = Z
		goto G
	}
	h = J
	goto b
H:
	ab = h
	goto I
m:
	if n != 0 {
		ao = n
		goto z
	}
	o = k + 12
	goto n
o:
	m.StepsLeft = b - 1
	aV = Fn1043(m, g, 17109404)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aW = m.G1
	if aW == ac {
		A = g
		B = n
		C = o
		D = K
		E = ac
		goto a
	}
	L = aV
	goto p
q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if aY&2 == 0 {
		N = o
		O = 1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad&8192 != 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	N = aZ
	O = a0
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	u = O
	p = 0
	v = N
	w = a1
	goto r
J:
	N = t + 8
	O = int32(uint32(ad)>>15) & 127
	goto c
s:
	P = 0
	ae = 2
	a3 = m.G1
	if a3 == ae {
		goto K
	}
	x = w
	Q = u
	R = v
	af = P
	y = ae
	ag = P
L:
	be = m.G1
	if be == 2 {
		goto M
	}
	ah = P
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	T = x
	U = af
	z = y
	q = ag
P:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	al = z
R:
	bs = m.G1
	if bs == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		A = u
		B = p
		C = v
		D = w
		E = 2
		goto a
	}
	V = am
	goto t
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = a8
	Q = a9
	R = ba
	af = bd
	y = bb
	ag = bc
	goto L
T:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ak
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = U
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	am = 0
	goto d
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ah = bk
	goto N
O:
	bm = m.G0
	S = bm - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = x
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	if y != 2 {
		goto U
	}
	ai = 0
V:
	bo = *(*int32)(unsafe.Add(a, uint32(x+16)))
	T = bo
	U = bn
	z = ai
	q = S
	goto P
U:
	ai = y
	goto V
Q:
	ak = 0
	m.StepsLeft = b - 1
	bq = Fn5116(m, U, T, Q, R, ak, z)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto T
	}
	al = bq
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	m.G0 = q + 16
	am = al
	goto d
u:
	an = bD
	goto v
x:
	m.StepsLeft = b - 1
	Fn181(m, d, e, 6)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		A = V
		B = p
		C = v
		D = w
		E = 3
		goto a
	}
	goto y
A:
	ap = ao
	goto B
C:
	m.StepsLeft = b
	return aq
}
func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, s, f int32
	var t, J, K, an, L, a9, ba, bb, bc, bd, be, bf, d, bg, bh, ao int32
	var k, bi, ap, u, bj, bk, bl, bm, bn, v, bo, bp, bq, br, N, O int32
	var aq, w, bs, bt, bu, bv, bw, bx, by, ar, bz, bA, bB, P, Q, bC int32
	var as, bD, bE, at, bF, bG, bH, bI, bJ, bK, bL, x, bM, bN, bO, au int32
	var bP, c, bQ, bR, av, aw, bS, ax, bT, bU, bV, bW, bX, R, bY, bZ int32
	var b0, S, l, T, b1, b2, b3, b4, b5, b6, b7, U, b8, b9, y, ca int32
	var ay, az, cb, cc, z, cd, ce, V, cf, cg, aA, ch, aB, ci, aC, aD int32
	var aE, cj, ck, cl, cm, cn, co, W, cp, cq, cr, aF, aG, cs, aH, ct int32
	var n, cu, cv, cw, cx, cy, cz, cA, A, cB, aI, cC, cD, cE, cF, cG int32
	var X, cH, cI, cJ, Y, o, Z, cK, cL, cM, cN, cO, cP, cQ, aa, cR int32
	var cS, B, cT, aJ, aK, cU, cV, ab, cW, cX, ac, cY, cZ, aL, c0, c1 int32
	var aM, aN, aO, c2, c3, c4, c5, c6, c7, ad, c8, c9, da, db, dc, ae int32
	var dd, de, df, dg, dh, p, di, dj, dk, dl, dm, af, ag, ah, aP, C int32
	var dn, do, dp, dq, dr, ds, dt, D, du, dv, E, F, q, dw, aQ, dx int32
	var dy, aR, dz, dA, G, dB, aS, dC, dD, H, aT, dE, dF, aU, dG, ai int32
	var aj, dH, dI, dJ, ak, al, am, dK, dL, dM, dN, dO, dP, r, dQ, dR int32
	var dS, dT, dU, aV, dV, dW, aW, dX, g, h, i, dY, dZ, d0, d1, d2 int32
	var d3, j, d4, d5, d6 int32
	_, _, _ = cw, cz, cZ
	I = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	s = l0
	f = l1
	t = l2
	J = l3
	K = l4
	an = I
	L = I
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	d = I
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	k = an
o:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(d == ap) != 0 {
		goto p
	}
	c = s
q:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto r
	}
	av = base.B2i32(f == 0)
s:
	if av != 0 {
		goto t
	}
	aw = 1
u:
	if aw != 0 {
		goto v
	}
	A = f
w:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 4) != 0 {
		goto x
	}
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 5) != 0 {
		goto z
	}
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 6) != 0 {
		goto B
	}
	aW = c
C:
	dX = m.G1
	if dX == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = a2
	f = a8
	t = a3
	J = a4
	K = a5
	an = a6
	L = a7
	goto k
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = i
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 28
	m.StepsLeft = b
	return 0
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	d = bf
	goto m
n:
	bh = m.G0
	ao = bh - 16
	m.G0 = ao
	k = ao
	goto o
p:
	u = 0
	bj = m.G1
	if bj == 2 {
		goto E
	}
	N = u
	O = s
	aq = u
	w = u
F:
	bs = m.G1
	if bs == 2 {
		goto G
	}
	ar = u
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	P = O
	Q = aq
J:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(ar == as) != 0 {
		goto K
	}
	at = w
L:
	bF = m.G1
	if bF == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		g = s
		h = f
		i = 0
		goto a
	}
	c = au
	goto q
E:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	N = bp
	O = bq
	aq = br
	w = bo
	goto F
N:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	au = 0
	goto c
G:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ar = by
	goto H
I:
	bA = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	bB = Fn600(m, O)
	a = m.M
	b = m.StepsLeft
	P = bB
	Q = bA
	goto J
K:
	m.StepsLeft = b - 1
	bD = Fn4007(m, Q, w, N, P)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto N
	}
	at = bD
	goto L
M:
	au = at
	goto c
r:
	av = L
	goto s
t:
	aw = bQ
	goto u
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
	aH = f
P:
	ct = m.G1
	if ct != 0 {
		goto Q
	}
	n = base.B2i32(t == 0)
R:
	cu = m.G1
	if cu == 0 {
		goto S
	}
T:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
W:
	A = n
	goto w
O:
	ax = 0
	bT = m.G1
	if bT == 2 {
		goto X
	}
	S = c
	l = f
	T = ax
Y:
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	U = ax
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	y = S
ac:
	ca = m.G1
	ay = 0
	if base.B2i32(ca == ay)|base.B2i32(U == ay) != 0 {
		goto ad
	}
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	z = y
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	V = T
ai:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(U == 1) != 0 {
		goto aj
	}
	aB = z
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	cs = m.G1
	if cs == aG {
		g = c
		h = f
		i = aG
		goto a
	}
	aH = aF
	goto P
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bY
	l = bZ
	T = b0
	goto Y
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aE
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aC
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aF = 0
	goto e
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	U = b7
	goto aa
ab:
	if l != 0 {
		z = S
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[11]))
	y = b9
	goto ac
ad:
	az = 0
	m.StepsLeft = b - 1
	Fn1016(m, y, 16820794, az)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aC = y
		aD = T
		aE = az
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	ce = Fn6046(m, l)
	a = m.M
	b = m.StepsLeft
	V = ce
	goto ai
aj:
	m.StepsLeft = b - 1
	cg = Fn4020(m, z, l, V)
	a = m.M
	b = m.StepsLeft
	aA = 1
	ch = m.G1
	if ch == aA {
		aC = z
		aD = V
		aE = aA
		goto f
	}
	aB = cg
	goto ak
al:
	aF = aB
	goto e
Q:
	n = aH
	goto R
S:
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	goto T
U:
	m.StepsLeft = b - 1
	cw = Fn3921(m, c, 16861886, k)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = c
		h = n
		i = 2
		goto a
	}
	goto d
V:
	m.StepsLeft = b - 1
	cz = Fn4020(m, c, 16920840, 2)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = c
		h = n
		i = 3
		goto a
	}
	goto W
x:
	aI = 0
	cC = m.G1
	if cC == 2 {
		goto am
	}
	Y = c
	o = 16920720
	Z = aI
an:
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	aa = aI
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	B = Y
ar:
	cT = m.G1
	aJ = 0
	if base.B2i32(cT == aJ)|base.B2i32(aa == aJ) != 0 {
		goto as
	}
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
	ab = B
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	ac = Z
ax:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(aa == 1) != 0 {
		goto ay
	}
az:
	c1 = m.G1
	if c1 == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		g = c
		h = A
		i = 4
		goto a
	}
	goto y
am:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	cI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = cH
	o = cI
	Z = cJ
	goto an
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aO
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	goto g
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aa = cQ
	goto ap
aq:
	if o != 0 {
		ab = Y
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	B = cS
	goto ar
as:
	aK = 0
	m.StepsLeft = b - 1
	Fn1016(m, B, 16820794, aK)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aM = B
		aN = Z
		aO = aK
		goto h
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cX = Fn6046(m, o)
	a = m.M
	b = m.StepsLeft
	ac = cX
	goto ax
ay:
	m.StepsLeft = b - 1
	cZ = Fn4020(m, ab, o, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	c0 = m.G1
	if c0 == aL {
		aM = ab
		aN = ac
		aO = aL
		goto h
	}
	goto az
z:
	ae = 0
	dd = m.G1
	if dd == 2 {
		goto aA
	}
	af = c
	ag = J
	ah = K
	aP = ae
	C = ae
aB:
	dn = m.G1
	if dn == 2 {
		goto aC
	}
	D = ae
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
	F = af
	q = aP
aF:
	dw = m.G1
	aQ = 0
	if base.B2i32(dw == aQ)|base.B2i32(D == aQ) != 0 {
		goto aG
	}
	aR = F
aH:
	dz = m.G1
	if dz == 0 {
		goto aI
	}
	G = aR
aJ:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(D == 1) != 0 {
		goto aK
	}
aL:
	dD = m.G1
	if dD == 0 {
		goto aM
	}
	ai = G
	aj = C
aN:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(D == 2) != 0 {
		goto aO
	}
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dT = m.G1
	if dT == 1 {
		g = c
		h = A
		i = 5
		goto a
	}
	goto A
aA:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 20
	dh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	af = di
	ag = dm
	ah = dj
	aP = dk
	C = dl
	goto aB
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = am
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = al
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	goto i
aC:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	D = dt
	goto aD
aE:
	dv = m.G0
	E = dv - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = af
	F = E + 12
	q = E
	goto aF
aG:
	m.StepsLeft = b - 1
	dx = Fn4050(m, F)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		ak = F
		al = C
		am = 0
		goto b
	}
	aR = dx
	goto aH
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = dA
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4019(m, G)
	a = m.M
	b = m.StepsLeft
	aS = 1
	dC = m.G1
	if dC == aS {
		ak = G
		al = C
		am = aS
		goto b
	}
	goto aL
aM:
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = H + 12
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if dE&32 != 0 {
		goto aR
	}
	aU = aT
aS:
	dG = *(*int32)(unsafe.Add(a, uint32(H+8)))
	ai = H
	aj = aU + dG
	goto aN
aR:
	dF = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = dF
	goto aS
aO:
	m.StepsLeft = b - 1
	Fn3923(m, ai, aj, ag, ah)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		ak = ai
		al = aj
		am = 2
		goto b
	}
	goto aP
aQ:
	m.G0 = q + 16
	goto i
B:
	aV = 1
	m.StepsLeft = b - 1
	dV = Fn4020(m, c, 16938471, aV)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == aV {
		g = c
		h = A
		i = 6
		goto a
	}
	aW = dV
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return aW
}
func Fn1043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, c, f, q int32
	var al, am, k, a1, a2, a3, a4, a5, a6, a7, r, a8, a9, an, s, g int32
	var ba, ao, ap, bb, t, aq, u, v, w, x, bc, ar, bd, be, bf, bg int32
	var bh, bi, bj, d, bk, bl, bm, bn, bo, bp, bq, y, br, bs, as, bt int32
	var bu, H, bv, I, bw, bx, at, by, J, bz, K, bA, bB, bC, L, bD int32
	var au, bE, bF, N, O, bG, bH, bI, bJ, bK, av, bL, bM, bN, bO, bP int32
	var l, bQ, P, bR, aw, ax, n, bS, ay, z, h, bT, A, Q, az, bU int32
	var o, R, bV, B, bW, bX, bY, bZ, b0, C, b1, b2, b3, b4, D, S int32
	var T, U, b5, b6, b7, b8, b9, ca, cb, V, cc, cd, E, ce, aA, aB int32
	var cf, cg, p, ch, ci, cj, ck, W, X, Y, cl, cm, aC, cn, aD, co int32
	var aE, aF, aG, aH, aI, cp, cq, cr, cs, ct, cu, F, cv, cw, cx, aJ int32
	var aK, cy, Z, cz, aa, aL, cA, aM, cB, aN, ab, G, ac, ad, cC, aO int32
	var cD, ae, aP, cE, cF, cG, af, ag, ah, ai, aj, ak, cH, cI, cJ, cK int32
	var cL, cM, i, cN, cO, cP int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	c = l0
	f = l1
	q = j
	al = j
	am = j
	k = j
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	r = j
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	s = al
	g = am
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	w = s
	x = k
o:
	bc = m.G1
	ar = 0
	if base.B2i32(bc == ar)|base.B2i32(r == ar) != 0 {
		goto p
	}
	P = q
q:
	bR = m.G1
	if bR == 0 {
		ab = c
		G = P
		ac = w
		ad = x
		goto e
	}
	aw = P
	ax = w
	n = x
r:
	bS = m.G1
	if bS == 0 {
		goto s
	}
	z = aw
	h = ax
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	o = c
	R = z
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	Z = R
x:
	cz = m.G1
	if cz == 0 {
		ab = o
		G = Z
		ac = h
		ad = n
		goto e
	}
	aa = o
	aL = Z
y:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	ab = aa
	G = aL
	ac = h
	ad = n
e:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	ae = ab
	aP = f
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(r == 2) != 0 {
		goto C
	}
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aV
	f = a0
	q = aW
	al = aX
	am = aY
	k = aZ
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ak
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aj
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	r = a7
	goto k
l:
	a9 = m.G0
	an = a9 - 16
	m.G0 = an
	s = base.B2i32(c == 0)
	g = an
	goto m
n:
	if s != 0 {
		u = s
		v = k
		goto c
	}
	ao = c & 3
	if ao != 0 {
		u = ao
		v = k
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = base.B2i32(ap&31 != 12)
	if ap&31 != 12 {
		u = bb
		v = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = base.B2i32(uint32(t-1) < 3)
	if uint32(t-1) < 3 {
		aw = q
		ax = aq
		n = t
		goto r
	}
	u = aq
	v = t
c:
	w = u
	x = v
	goto o
p:
	bd = m.G1
	if bd == 2 {
		goto F
	}
	d = c
G:
	bk = m.G1
	if bk == 2 {
		goto H
	}
	y = 0
I:
	br = m.G1
	if br == 0 {
		goto J
	}
K:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(y == as) != 0 {
		goto L
	}
	H = d
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	I = H
O:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto P
	}
	J = I
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	K = J
S:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(y == 2) != 0 {
		goto T
	}
	L = K
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	au = L
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bQ = m.G1
	if bQ == 1 {
		af = c
		ag = f
		ah = q
		ai = w
		aj = x
		ak = 0
		goto b
	}
	P = l
	goto q
F:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	d = bj
	goto G
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = O
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + av
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = N
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + av
	l = 0
	goto a
H:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	y = bq
	goto I
J:
	switch d {
	case 0:
	default:
		au = d
		goto W
	case 2:
		I = d
		goto O
	case 6:
		K = d
		goto S
	}
	goto K
L:
	m.StepsLeft = b - 1
	bt = Fn3987(m, 16839630, 5)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		N = d
		O = 0
		goto d
	}
	H = bt
	goto M
N:
	l = H
	goto a
P:
	m.StepsLeft = b - 1
	bx = Fn3987(m, 16824280, 3)
	a = m.M
	b = m.StepsLeft
	at = 1
	by = m.G1
	if by == at {
		N = I
		O = at
		goto d
	}
	J = bx
	goto Q
R:
	l = J
	goto a
T:
	m.StepsLeft = b - 1
	bB = Fn3987(m, 16834881, 4)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		N = K
		O = 2
		goto d
	}
	L = bB
	goto U
V:
	l = L
	goto a
X:
	m.StepsLeft = b - 1
	bF = Fn2806(m, au)
	a = m.M
	b = m.StepsLeft
	l = bF
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = base.B2i32(ay == 0)
	h = ay
	goto t
u:
	if z == 0 {
		goto Y
	}
	az = z
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	o = bU
	R = az
	goto v
Y:
	A = h
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == A {
		aa = c
		aL = A
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if Q != 0 {
		A = Q
		goto aa
	}
	az = Q
	goto Z
w:
	B = 0
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	D = o
	S = B
	T = B
	U = B
ac:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	V = B
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	E = D
ag:
	ce = m.G1
	aA = 0
	if base.B2i32(ce == aA)|base.B2i32(V == aA) != 0 {
		goto ah
	}
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
	p = E
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	W = S
	X = T
	Y = U
am:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(V == 1) != 0 {
		goto an
	}
	aD = p
ao:
	co = m.G1
	if co == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = 1
	cy = m.G1
	if cy == aK {
		af = o
		ag = f
		ah = R
		ai = h
		aj = n
		ak = aK
		goto b
	}
	Z = aJ
	goto x
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b1
	S = b4
	T = b2
	U = b3
	goto ac
g:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aF
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aJ = 0
	goto f
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	V = cb
	goto ae
af:
	if D != 0 {
		p = D
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	E = cd
	goto ag
ah:
	aB = 0
	m.StepsLeft = b - 1
	Fn1016(m, E, 16820794, aB)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aE = E
		aF = S
		aG = T
		aH = U
		aI = aB
		goto g
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ci = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cj = Fn6046(m, p)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, _consts[37]))
	W = cj
	X = ck
	Y = ci
	goto am
an:
	m.StepsLeft = b - 1
	cm = Fn3998(m, Y, p, W, X)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cn = m.G1
	if cn == aC {
		aE = p
		aF = W
		aG = X
		aH = Y
		aI = aC
		goto g
	}
	aD = cm
	goto ao
ap:
	aJ = aD
	goto f
z:
	aM = aa + 16
	if uint32(n) <= 1 {
		goto aq
	}
	aN = aM
ar:
	m.G0 = g + 16
	m.StepsLeft = b
	return aN
aq:
	cB = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cB
	goto ar
A:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aO
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = cD
	aP = aO
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16900825, g)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		af = ae
		ag = aP
		ah = G
		ai = ac
		aj = ad
		ak = 2
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, N, O, P, Q, n, R, S, T, U, V, c, d, F, o int32
	var p, W, X, Y, Z, aa, ab, ac, f, ad, ae, u, G, af, H, ag int32
	var ah, y, ai, aj, I, ak, e, al, am, an, g, ao, z, q, v, ap int32
	var A, B, aq, ar, C, as, J, D, r, w, at, au, av, aw, K, x int32
	var E, ax, ay, az, h, i, j, k, l, aA, aB, aC, aD, aE, aF, s int32
	var aG, aH, aI int32
	t = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	c = l0
	d = l1
	F = t
	o = t
	p = t
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	f = t
h:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto i
	}
	u = base.B2i32(c == d)
j:
	if u != 0 {
		goto k
	}
	G = 1
l:
	if G == 0 {
		goto b
	}
	af = m.G1
	H = 0
	if base.B2i32(af == H)|base.B2i32(f == H) != 0 {
		goto m
	}
	y = u
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	e = y
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
	g = p
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	q = d
	v = o
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	B = v
v:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
x:
	C = B
d:
	as = m.G1
	if as == 0 {
		goto y
	}
	r = q
	w = C
z:
	at = m.G1
	if at == 0 {
		goto A
	}
B:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
c:
	aw = m.G1
	if aw == 0 {
		goto D
	}
	E = r
E:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
b:
	az = m.G1
	if az == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	U = *(*int32)(unsafe.Add(a, uint32(n)+16))
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = R
	d = V
	F = S
	o = T
	p = U
	goto f
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = l
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	f = ac
	goto h
i:
	u = F
	goto j
k:
	G = ad
	goto l
m:
	m.StepsLeft = b - 1
	ag = Fn2820(m, c, d)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		h = d
		i = u
		j = o
		k = p
		l = 0
		goto a
	}
	y = ag
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn1043(m, c, 17110272)
	a = m.M
	b = m.StepsLeft
	I = 1
	ak = m.G1
	if ak == I {
		h = d
		i = y
		j = o
		k = p
		l = I
		goto a
	}
	e = aj
	goto p
q:
	m.StepsLeft = b - 1
	am = Fn1043(m, d, 17110272)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		h = d
		i = e
		j = o
		k = p
		l = 2
		goto a
	}
	g = am
	goto r
s:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	q = z
	v = base.B2i32(z == 0)
	goto t
u:
	if v != 0 {
		C = v
		goto d
	}
	A = q & 3
	if A != 0 {
		C = A
		goto d
	}
	B = A
	goto v
w:
	m.StepsLeft = b - 1
	Fn1499(m, c, q)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = q
		i = e
		j = B
		k = g
		l = 3
		goto a
	}
	goto x
y:
	J = 4
	D = *(*int32)(unsafe.Add(a, uint32(g+J)))
	*(*int32)(unsafe.Add(a, uint32(e+J))) = D
	r = D
	w = base.B2i32(D == 0)
	goto z
A:
	if w != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1499(m, c, r)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = r
		i = e
		j = w
		k = g
		l = 4
		goto a
	}
	goto c
D:
	K = 8
	x = *(*int32)(unsafe.Add(a, uint32(g+K)))
	*(*int32)(unsafe.Add(a, uint32(e+K))) = x
	if x == 0 {
		goto b
	}
	if x&3 != 0 {
		goto b
	}
	E = x
	goto E
F:
	m.StepsLeft = b - 1
	Fn1499(m, c, E)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		h = E
		i = e
		j = w
		k = g
		l = 5
		goto a
	}
	goto b
G:
	m.StepsLeft = b
	return c
}
func Fn1083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bs, bt, bu, bv, bw, g, bx, by, bz, bA, bB, h, c, ax, ay int32
	var az, bC, bD, bE, bF, bG, bH, bI, f, bJ, ad, ae, bK, af, aA, i int32
	var aB, j, aC, aD, ag, ah, bL, N, k, O, bM, aE, bN, bO, d, bP int32
	var bQ, aF, bR, e, bS, bT, bU, P, Q, bV, R, bW, bX, bY, bZ, b0 int32
	var l, b1, b2, b3, b4, b5, n, o, aG, aH, aI, b6, b7, b8, b9, ca int32
	var cb, cc, ai, cd, ce, aJ, S, T, p, cf, aK, cg, aL, ch, ci, q int32
	var cj, aj, ck, cl, ak, cm, cn, aM, al, co, aN, aO, aP, cp, aQ, aR int32
	var aS, cq, cr, cs, ct, cu, cv, r, cw, cx, cy, aT, cz, am, cA, aU int32
	var cB, cC, U, V, cD, W, cE, cF, cG, cH, cI, s, cJ, cK, cL, cM int32
	var cN, t, u, aV, aW, aX, cO, cP, cQ, cR, cS, cT, cU, an, cV, cW int32
	var aY, X, Y, v, cX, aZ, cY, a0, cZ, c0, w, c1, ao, c2, c3, ap int32
	var c4, c5, a1, aq, c6, a2, a3, a4, c7, a5, a6, a7, c8, c9, da, db int32
	var dc, dd, x, de, df, dg, a8, dh, ar, di, a9, dj, dk, Z, as, ba int32
	var dl, aa, dm, dn, do, dp, dq, y, dr, ds, dt, du, dv, z, A, bb int32
	var bc, bd, dw, dx, dy, dz, dA, dB, dC, at, dD, dE, be, ab, ac, B int32
	var dF, bf, dG, bg, dH, dI, C, dJ, au, dK, dL, av, dM, dN, bh, aw int32
	var dO, bi, bj, bk, dP, bl, bm, bn, dQ, dR, dS, dT, dU, dV, D, dW int32
	var dX, dY, bo, dZ, bp, bq, d0, br, E, d1, F, G, H, I, J, d2 int32
	var d3, d4, d5, d6, d7, K, d8, d9, ea int32
	L = 0
	bs = m.G1
	if bs == 2 {
		goto k
	}
	h = l0
	c = l1
	ax = L
	ay = L
	az = L
l:
	bC = m.G1
	if bC == 2 {
		goto m
	}
	f = L
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	ad = ax
	ae = ay
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	N = ad
	k = ae
	O = az
r:
	bM = m.G1
	aE = 0
	if base.B2i32(bM == aE)|base.B2i32(f == aE) != 0 {
		goto s
	}
	d = h
t:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	e = c
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	P = N
	Q = O
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	am = P
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	U = am
	V = Q
B:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	ar = U
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	Z = d
	as = e
F:
	ba = 0
	dl = m.G1
	if base.B2i32(dl == ba)|base.B2i32(f == 4) != 0 {
		goto G
	}
	bp = Z
H:
	if bp != 0 {
		goto I
	}
	bq = ba
J:
	d0 = m.G1
	if d0 != 0 {
		goto K
	}
	br = bq
L:
	E = br
b:
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bx
	c = bB
	ax = by
	ay = bz
	az = bA
	goto l
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = J
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = I
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	m.StepsLeft = b
	return 0
m:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	f = bI
	goto n
o:
	ad = base.B2i32(h == c)
	ae = 6
	goto p
q:
	if ad != 0 {
		E = ae
		goto b
	}
	af = 0
	if c == af {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	i = c + 4
c:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB != 0 {
		goto N
	}
O:
	ag = 0
P:
	ah = *(*int32)(unsafe.Add(a, _consts[38]))
	bL = base.B2i32(ag != ah)
	if ag != ah {
		E = af
		goto b
	}
	N = bL
	k = af
	O = ah
	goto r
d:
	switch c {
	case 0:
		i = 17863916
		goto c
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if c&1 != 0 {
		goto S
	}
	aA = 17865128
T:
	i = aA
	goto c
R:
	i = 17863912
	goto c
Q:
	i = 17863908
	goto c
S:
	aA = 17863836
	goto T
N:
	j = aB
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(j&3 == 0)&base.B2i32(aC&8223 == 8194) != 0 {
		goto V
	}
	if aC&31 != 28 {
		ag = j
		goto P
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aD != 0 {
		j = aD
		goto U
	}
	goto O
s:
	m.StepsLeft = b - 1
	bN = Fn1043(m, h, 17110272)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		F = h
		G = c
		H = N
		I = O
		J = 0
		goto a
	}
	d = bN
	goto t
u:
	m.StepsLeft = b - 1
	bQ = Fn1043(m, c, 17110272)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bR = m.G1
	if bR == aF {
		F = d
		G = c
		H = N
		I = O
		J = aF
		goto a
	}
	e = bQ
	goto v
w:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bU
	Q = bT
	goto x
y:
	R = 0
	bW = m.G1
	if bW == 2 {
		goto W
	}
	n = P
	o = Q
	aG = R
	aH = R
	aI = R
X:
	b6 = m.G1
	if b6 == 2 {
		goto Y
	}
	ai = R
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	S = aG
	T = aH
	p = aI
ab:
	cf = m.G1
	if T != 0 {
		goto ac
	}
	aK = 1
ad:
	if aK != 0 {
		goto ae
	}
	aP = S
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		F = d
		G = e
		H = P
		I = Q
		J = 2
		goto a
	}
	am = aT
	goto z
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = b1
	o = b5
	aG = b2
	aH = b3
	aI = b4
	goto X
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aT = 0
	goto e
Y:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ai = cc
	goto Z
aa:
	ce = m.G0
	aJ = ce - 16
	m.G0 = aJ
	S = 6
	T = base.B2i32(n == o)
	p = aJ
	goto ab
ac:
	aK = cf
	goto ad
ae:
	cg = m.G1
	aL = 0
	if base.B2i32(cg == aL)|base.B2i32(ai == aL) != 0 {
		goto ah
	}
	q = S
ai:
	cj = m.G1
	if cj != 0 {
		goto aj
	}
	aj = base.B2i32(q != 10)
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
am:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ai == 1) != 0 {
		goto an
	}
	aM = q
ao:
	al = aM
ap:
	co = m.G1
	if co != 0 {
		goto aq
	}
	if al&-3 != 0 {
		goto ar
	}
	aN = 0
as:
	aO = aN
at:
	aP = aO
	goto af
ah:
	m.StepsLeft = b - 1
	ch = Fn4917(m, n, o)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aQ = S
		aR = T
		aS = 0
		goto f
	}
	q = ch
	goto ai
aj:
	aj = T
	goto ak
al:
	if aj != 0 {
		al = q
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	goto am
an:
	ak = 1
	m.StepsLeft = b - 1
	cm = Fn5050(m, n, 140, ak, p)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == ak {
		aQ = q
		aR = aj
		aS = ak
		goto f
	}
	aM = cm
	goto ao
aq:
	aO = al
	goto at
ar:
	aN = 6
	goto as
ag:
	m.G0 = p + 16
	aT = aP
	goto e
A:
	if am == 0 {
		E = k
		goto b
	}
	aU = 4
	cB = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	cC = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	U = cC
	V = cB
	goto B
C:
	W = 0
	cE = m.G1
	if cE == 2 {
		goto au
	}
	t = U
	u = V
	aV = W
	aW = W
	aX = W
av:
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	an = W
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	X = aV
	Y = aW
	v = aX
az:
	cX = m.G1
	if Y != 0 {
		goto aA
	}
	aZ = 1
aB:
	if aZ != 0 {
		goto aC
	}
	a4 = X
aD:
	c7 = m.G1
	if c7 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		F = d
		G = e
		H = U
		I = V
		J = 3
		goto a
	}
	ar = a8
	goto D
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = cJ
	u = cN
	aV = cK
	aW = cL
	aX = cM
	goto av
h:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a7
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	a8 = 0
	goto g
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	an = cU
	goto ax
ay:
	cW = m.G0
	aY = cW - 16
	m.G0 = aY
	X = 6
	Y = base.B2i32(t == u)
	v = aY
	goto az
aA:
	aZ = cX
	goto aB
aC:
	cY = m.G1
	a0 = 0
	if base.B2i32(cY == a0)|base.B2i32(an == a0) != 0 {
		goto aF
	}
	w = X
aG:
	c1 = m.G1
	if c1 != 0 {
		goto aH
	}
	ao = base.B2i32(w != 10)
aI:
	c2 = m.G1
	if c2 == 0 {
		goto aJ
	}
aK:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(an == 1) != 0 {
		goto aL
	}
	a1 = w
aM:
	aq = a1
aN:
	c6 = m.G1
	if c6 != 0 {
		goto aO
	}
	if aq&-3 != 0 {
		goto aP
	}
	a2 = 0
aQ:
	a3 = a2
aR:
	a4 = a3
	goto aD
aF:
	m.StepsLeft = b - 1
	cZ = Fn4917(m, t, u)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		a5 = X
		a6 = Y
		a7 = 0
		goto h
	}
	w = cZ
	goto aG
aH:
	ao = Y
	goto aI
aJ:
	if ao != 0 {
		aq = w
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	goto aK
aL:
	ap = 1
	m.StepsLeft = b - 1
	c4 = Fn5050(m, t, 140, ap, v)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == ap {
		a5 = w
		a6 = ao
		a7 = ap
		goto h
	}
	a1 = c4
	goto aM
aO:
	a3 = aq
	goto aR
aP:
	a2 = 6
	goto aQ
aE:
	m.G0 = v + 16
	a8 = a4
	goto g
E:
	if ar == 0 {
		E = k
		goto b
	}
	a9 = 8
	dj = *(*int32)(unsafe.Add(a, uint32(e+a9)))
	dk = *(*int32)(unsafe.Add(a, uint32(d+a9)))
	Z = dk
	as = dj
	goto F
G:
	aa = 0
	dm = m.G1
	if dm == 2 {
		goto aS
	}
	z = Z
	A = as
	bb = aa
	bc = aa
	bd = aa
aT:
	dw = m.G1
	if dw == 2 {
		goto aU
	}
	at = aa
aV:
	dD = m.G1
	if dD == 0 {
		goto aW
	}
	ab = bb
	ac = bc
	B = bd
aX:
	dF = m.G1
	if ac != 0 {
		goto aY
	}
	bf = 1
aZ:
	if bf != 0 {
		goto a0
	}
	bk = ab
a1:
	dP = m.G1
	if dP == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		F = Z
		G = as
		H = ar
		I = V
		J = 4
		goto a
	}
	bp = bo
	goto H
aS:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	du = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = dr
	A = dv
	bb = ds
	bc = dt
	bd = du
	goto aT
j:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bn
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = B
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	bo = 0
	goto i
aU:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	at = dC
	goto aV
aW:
	dE = m.G0
	be = dE - 16
	m.G0 = be
	ab = 6
	ac = base.B2i32(z == A)
	B = be
	goto aX
aY:
	bf = dF
	goto aZ
a0:
	dG = m.G1
	bg = 0
	if base.B2i32(dG == bg)|base.B2i32(at == bg) != 0 {
		goto a3
	}
	C = ab
a4:
	dJ = m.G1
	if dJ != 0 {
		goto a5
	}
	au = base.B2i32(C != 10)
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
a8:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(at == 1) != 0 {
		goto a9
	}
	bh = C
ba:
	aw = bh
bb:
	dO = m.G1
	if dO != 0 {
		goto bc
	}
	if aw&-3 != 0 {
		goto bd
	}
	bi = 0
be:
	bj = bi
bf:
	bk = bj
	goto a1
a3:
	m.StepsLeft = b - 1
	dH = Fn4917(m, z, A)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bl = ab
		bm = ac
		bn = 0
		goto j
	}
	C = dH
	goto a4
a5:
	au = ac
	goto a6
a7:
	if au != 0 {
		aw = C
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	goto a8
a9:
	av = 1
	m.StepsLeft = b - 1
	dM = Fn5050(m, z, 140, av, B)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == av {
		bl = C
		bm = au
		bn = av
		goto j
	}
	bh = dM
	goto ba
bc:
	bj = aw
	goto bf
bd:
	bi = 6
	goto be
a2:
	m.G0 = B + 16
	bo = bk
	goto i
I:
	bq = 6
	goto J
K:
	br = k
	goto L
M:
	m.StepsLeft = b
	return E
}
func Fn1107(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, v, aw, ax, ay, f, w, R, az, aA, aB int32
	var aC, aD, aE, aF, d, aG, aH, S, x, T, aI, y, U, z, aJ, aK int32
	var g, aL, V, W, aM, aN, X, aO, h, e, aP, aQ, A, aR, aS, aT int32
	var aU, aV, i, aW, aX, aY, aZ, B, C, D, E, a0, a1, a2, a3, a4 int32
	var a5, a6, F, a7, Y, a8, a9, c, ba, Z, bb, bc, aa, G, bd, ab int32
	var be, bf, ac, ad, ae, bg, bh, bi, bj, bk, bl, j, bm, bn, bo, af int32
	var ag, bp, k, bq, br, l, bs, ah, bt, bu, bv, bw, bx, H, by, bz int32
	var bA, I, J, ai, bB, bC, bD, bE, bF, bG, bH, K, bI, bJ, n, o int32
	var p, bK, aj, bL, bM, ak, bN, q, bO, L, bP, bQ, al, bR, am, an int32
	var bS, bT, bU, bV, bW, bX, N, bY, bZ, b0, ao, b1, O, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, P, ca, cb, cc, cd, ce, cf, cg, ch, ap, ci int32
	var cj, ck, cl, cm, cn, co, aq, cp, cq, cr, cs, ct, cu, cv, r, s int32
	var t, cw, cx, cy, cz, cA, cB, Q, cC, cD, cE int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	f = l0
	w = l1
	R = u
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	d = u
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	U = u
	z = R
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	g = w
n:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(d == V) != 0 {
		goto o
	}
	X = f
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	h = X
	e = g
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
t:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	k = e
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	l = h
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	O = l
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f = aw
	w = ax
	R = ay
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	m.StepsLeft = b
	return
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = aF
	goto j
k:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	x = 0
	T = *(*int32)(unsafe.Add(a, _consts[39]))
	if T == x {
		y = x
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T+60)))
	if aI != 0 {
		y = x
		goto b
	}
	y = 1
b:
	U = y
	z = S
	goto l
m:
	if U != 0 {
		h = f
		e = w
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, _consts[41]))
	g = aK
	goto n
o:
	W = 1
	m.StepsLeft = b - 1
	aM = Fn6017(m, 16933697, 34, W, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == W {
		r = f
		s = g
		t = 0
		goto a
	}
	X = aM
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	goto t
u:
	A = 0
	aR = m.G1
	if aR == 2 {
		goto D
	}
	B = h
	C = e
	D = A
	E = A
E:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	F = A
G:
	a7 = m.G1
	Y = 0
	if base.B2i32(a7 == Y)|base.B2i32(F == Y) != 0 {
		goto H
	}
	c = E
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	G = D
K:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(F == 1) != 0 {
		goto L
	}
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bp = m.G1
	if bp == ag {
		r = h
		s = e
		t = ag
		goto a
	}
	k = af
	goto v
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = aW
	C = aZ
	D = aX
	E = aY
	goto E
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	af = 0
	goto c
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	F = a6
	goto G
H:
	m.StepsLeft = b - 1
	a8 = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ac = D
		ad = E
		ae = 0
		goto d
	}
	c = a8
	goto I
J:
	Z = c + 12
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb&32 != 0 {
		goto O
	}
	aa = Z
P:
	G = aa
	goto K
O:
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bc
	goto P
L:
	m.StepsLeft = b - 1
	Fn3923(m, c, G, B, C)
	a = m.M
	b = m.StepsLeft
	ab = 1
	be = m.G1
	if be == ab {
		ac = G
		ad = c
		ae = ab
		goto d
	}
	goto M
N:
	af = c
	goto c
w:
	br = *(*int32)(unsafe.Add(a, _consts[40]))
	l = br
	goto x
y:
	ah = 0
	bt = m.G1
	if bt == 2 {
		goto Q
	}
	I = l
	J = k
	ai = ah
R:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	K = ah
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	o = J
	p = ai
V:
	bK = m.G1
	aj = 0
	if base.B2i32(bK == aj)|base.B2i32(K == aj) != 0 {
		goto W
	}
	ak = o
X:
	bN = m.G1
	if bN != 0 {
		goto Y
	}
	q = p + 12
Z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(K == 1) != 0 {
		goto aa
	}
	al = q
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		r = l
		s = k
		t = 2
		goto a
	}
	O = ao
	goto z
Q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = by
	J = bA
	ai = bz
	goto R
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	ao = 0
	goto e
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	K = bH
	goto T
U:
	bJ = m.G0
	n = bJ - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	o = n + 12
	p = n
	goto V
W:
	m.StepsLeft = b - 1
	bL = Fn4050(m, o)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		am = o
		an = 0
		goto f
	}
	ak = bL
	goto X
Y:
	q = ak
	goto Z
aa:
	L = 1
	m.StepsLeft = b - 1
	bP = Fn2836(m, L, q, I)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == L {
		am = q
		an = L
		goto f
	}
	al = bP
	goto ab
ac:
	m.G0 = p + 16
	ao = al
	goto e
A:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	P = O
ae:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto af
	}
	ap = 0
ag:
	if base.B2i32(ca == 0)|base.B2i32(ap == 0) != 0 {
		goto ah
	}
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
ak:
	cu = m.G1
	if cu == 1 {
		r = O
		s = k
		t = 3
		goto a
	}
	goto B
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	P = b9
	goto ae
al:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aq
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = P
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aq
	goto ak
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ap = ch
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1149(m, P, 8, 2)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, d, w, x, F int32
	var G, ah, ai, aj, ak, al, am, an, e, ao, ap, y, H, I, l, z int32
	var aq, n, ar, J, K, as, at, au, av, aw, o, ax, ay, az, aA, p int32
	var A, B, C, aB, aC, aD, aE, aF, aG, aH, aI, L, N, aJ, aK, O int32
	var aL, aM, aN, aO, aP, aQ, aR, q, aS, aT, aU, P, aV, c, aW, aX int32
	var aY, r, aZ, a0, Q, a1, s, a2, R, S, T, t, a3, a4, u, a5 int32
	var a6, a7, U, D, a8, a9, v, ba, bb, bc, V, W, bd, be, E, bf int32
	var bg, bh, g, h, i, bi, bj, bk, bl, bm, bn, j, bo, bp, bq int32
	k = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	d = l0
	w = l1
	x = l2
	F = k
	G = k
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	e = k
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	I = k
	l = F
	z = G
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	n = z
j:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(e == J) != 0 {
		goto k
	}
	c = n
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	r = d
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	s = r
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	S = s
r:
	T = S
	t = c
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	u = T
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	U = u
	D = t
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	v = U
A:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	V = v
	W = D
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	E = V
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
	m.StepsLeft = b
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = ac
	w = ad
	x = ae
	F = ag
	G = af
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = i
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto f
g:
	ap = m.G0
	y = ap - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	H = 2
	I = base.B2i32(d == H)
	l = y
	z = H
	goto h
i:
	if I != 0 {
		T = d
		t = z
		goto s
	}
	n = l + 16
	goto j
k:
	K = 0
	as = m.G1
	if as == 2 {
		goto K
	}
	p = d
	A = 3489
	B = K
	C = n
L:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto M
	}
	L = K
N:
	if base.B2i32(aB == 0)|base.B2i32(L == 0) != 0 {
		goto O
	}
	O = p
P:
	aL = m.G1
	if aL == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		g = d
		h = n
		i = 0
		goto a
	}
	c = P
	goto l
K:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ax
	A = ay
	B = az
	C = aA
	goto L
R:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = N
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	P = 0
	goto b
M:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = aI
	goto N
O:
	N = 0
	m.StepsLeft = b - 1
	aJ = Fn4928(m, p, A, B, C, 10, N)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto R
	}
	O = aJ
	goto P
Q:
	P = O
	goto b
m:
	aX = base.B2i32(c == 10)
	if c == 10 {
		U = aX
		D = c
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, _consts[42]))
	r = aY
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn2825(m, c, r)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a1 = m.G1
	if a1 == Q {
		g = r
		h = c
		i = Q
		goto a
	}
	s = a0
	goto p
q:
	R = base.B2i32(s == 0)
	if s == 0 {
		V = R
		W = c
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	S = R
	goto r
t:
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	u = a4
	goto u
v:
	m.StepsLeft = b - 1
	Fn1150(m, u, w, t, x)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = u
		h = t
		i = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	v = a9
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, v, 16856995, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = v
		h = D
		i = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	E = be
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16857027, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = E
		h = W
		i = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1190(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, p, q, r, F int32
	var s, a0, a1, a2, a3, a4, a5, a6, t, a7, ag, u, a8, a9, ba, bb int32
	var bc, G, bd, be, bf, ah, ai, aj, bg, bh, bi, bj, bk, bl, bm, v int32
	var bn, bo, bp, bq, h, i, w, br, ak, bs, al, bt, bu, H, bv, x int32
	var bw, bx, am, by, c, bz, an, I, bA, bB, bC, ao, bD, J, K, L int32
	var bE, bF, bG, bH, bI, bJ, N, bK, bL, bM, O, bN, j, bO, k, bP int32
	var bQ, bR, bS, bT, bU, bV, ap, bW, bX, bY, bZ, b0, b1, b2, aq, b3 int32
	var P, b4, b5, ar, as, at, y, au, av, b6, Q, aw, b7, ax, R, S int32
	var b8, ay, az, b9, ca, z, cb, cc, cd, ce, cf, cg, aA, ch, ci, cj int32
	var ck, cl, aB, aC, cm, T, cn, co, U, aD, l, aE, aF, aG, cp, aH int32
	var aI, aJ, aK, n, aL, d, V, A, e, B, cq, C, aM, W, D, X int32
	var cr, cs, ct, aN, cu, cv, aO, E, Y, Z, cw, aP, cx, aa, ab, ac int32
	var ad, ae, af, cy, cz, cA, cB, cC, cD, o, cE, cF, cG int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	p = l0
	q = f
	r = f
	F = f
	s = f
k:
	a0 = m.G1
	if a0 == 2 {
		goto l
	}
	t = f
m:
	a7 = m.G1
	ag = 0
	if base.B2i32(a7 == ag)|base.B2i32(t == ag) != 0 {
		goto n
	}
	j = F
o:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	T = p
q:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto r
	}
	U = base.B2i32(T == 0)
s:
	if U != 0 {
		goto t
	}
	aD = 1
u:
	if aD == 0 {
		goto f
	}
	l = T
	aE = q
	aF = U
	aG = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto w
	}
	V = l
	A = aE
	e = aF
	B = aG
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	W = V
	D = A
	X = e
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
	aN = W
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	aO = aN
D:
	E = aO
	Y = D
	Z = X
g:
	cw = m.G1
	if E != 0 {
		goto E
	}
	aP = 1
F:
	if aP == 0 {
		l = E
		aE = Y
		aF = Z
		aG = B
		goto v
	}
f:
	cx = m.G1
	if cx == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = aV
	q = aW
	r = aZ
	F = aX
	s = aY
	goto k
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = af
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return 0
l:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto m
n:
	u = 0
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	ah = u
	ai = u
	aj = u
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	v = u
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	h = ah
	i = ai
	w = aj
M:
	br = m.G1
	if i != 0 {
		goto N
	}
	ak = 1
O:
	if ak != 0 {
		goto P
	}
	x = h
Q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(v == 1) != 0 {
		goto R
	}
	c = x
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	I = i
U:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(v == 2) != 0 {
		goto V
	}
	ao = I
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		aa = p
		ab = q
		ac = r
		ad = F
		ae = s
		af = 0
		goto b
	}
	j = O
	goto o
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	be = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = bd
	ai = bf
	aj = be
	goto I
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = L
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = w
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	O = 0
	goto c
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	v = bm
	goto K
L:
	bo = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	bp = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	h = bo
	i = base.B2i32(bp == 0)
	w = bq
	goto M
N:
	ak = br
	goto O
P:
	bs = m.G1
	al = 0
	if base.B2i32(bs == al)|base.B2i32(v == al) != 0 {
		goto Y
	}
	H = h
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	x = H
	goto Q
Y:
	m.StepsLeft = b - 1
	bt = Fn1440(m, w, h, 8199, 8)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		J = h
		K = i
		L = 0
		goto d
	}
	H = bt
	goto Z
aa:
	O = H
	goto c
R:
	m.StepsLeft = b - 1
	bx = Fn1440(m, w, x, 7, 20)
	a = m.M
	b = m.StepsLeft
	am = 1
	by = m.G1
	if by == am {
		J = x
		K = i
		L = am
		goto d
	}
	c = bx
	goto S
T:
	an = c + 12
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	I = an
	goto U
V:
	m.StepsLeft = b - 1
	bB = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = c
		K = I
		L = 2
		goto d
	}
	ao = bB
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ao
	O = c
	goto c
p:
	k = 0
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	ap = k
ac:
	bW = m.G1
	if bW == 2 {
		goto ad
	}
	aq = k
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	at = k
	y = ap
	au = k
	av = k
ag:
	b6 = m.G1
	if b6 == 0 {
		goto ah
	}
	S = y
ai:
	b8 = m.G1
	ay = 0
	if base.B2i32(b8 == ay)|base.B2i32(aq == ay) != 0 {
		goto aj
	}
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	z = S
e:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = 1
	cm = m.G1
	if cm == aC {
		aa = p
		ab = q
		ac = r
		ad = j
		ae = s
		af = aC
		goto b
	}
	T = aB
	goto q
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ap = bV
	goto ac
an:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = az
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aA
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = S
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aA
	aB = 0
	goto h
ad:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aq = b2
	goto ae
af:
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	b5 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ar = b4 + b5<<2
	as = *(*int32)(unsafe.Add(a, uint32(P+8)))
	at = as
	y = 0
	au = ar
	av = base.B2i32(uint32(ar) <= uint32(as))
	goto ag
ah:
	if av != 0 {
		z = y
		goto e
	}
	Q = at
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if b7&128 == 0 {
		goto ap
	}
	ax = Q + 28
	if uint32(ax) < uint32(au) {
		Q = ax
		goto ao
	}
	z = y
	goto e
ap:
	m.StepsLeft = b - 1
	R = Fn4908(m, aw)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		z = R
		goto e
	}
	S = R
	goto ai
aj:
	az = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, az)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aB = z
	goto h
r:
	U = r
	goto s
t:
	aD = cn
	goto u
w:
	aH = l + 12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto f
	}
	aJ = l + 8
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if aK&524288 == 0 {
		d = aJ
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	d = n + 4
a:
	V = base.B2i32(aK&131072 == 0)
	A = d
	e = aI
	B = aH
	goto x
i:
	switch n {
	case 0:
		d = 17863916
		goto a
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if n&1 != 0 {
		goto as
	}
	aL = 17865128
at:
	d = aL
	goto a
ar:
	d = 17863912
	goto a
aq:
	d = 17863908
	goto a
as:
	aL = 17863836
	goto at
y:
	if V == 0 {
		goto au
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = base.B2i32(C == 2)
	if C == 2 {
		E = e
		Y = C
		Z = aM
		goto g
	}
	W = e
	D = C
	X = aM
	goto z
au:
	E = e
	Y = A
	Z = e
	goto g
A:
	m.StepsLeft = b - 1
	cs = Fn183(m, j, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aa = W
		ab = D
		ac = X
		ad = j
		ae = B
		af = 2
		goto b
	}
	aN = cs
	goto B
C:
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = cv
	goto D
E:
	aP = cw
	goto F
G:
	m.StepsLeft = b
	return j
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, r, s, t int32
	var H, u, v, an, ao, ap, aq, ar, as, at, j, au, av, k, aw, I int32
	var w, x, ax, J, ay, az, e, aA, K, L, N, l, O, c, P, Q int32
	var aB, R, h, S, T, f, y, n, aC, U, aD, o, p, aE, aF, aG int32
	var aH, aI, aJ, V, aK, aL, q, z, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var W, aU, aV, X, aW, aX, aY, aZ, a0, a1, a2, Y, a3, a4, a5, Z int32
	var aa, a6, A, a7, a8, a9, ba, ab, bb, bc, B, C, D, E, F, G int32
	var bd, be, bf, bg, bh, bi, g, bj, bk, bl int32
	_ = a8
	i = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	r = l0
	s = l1
	t = l2
	H = i
	u = i
	v = i
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	j = i
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	k = H
k:
	aw = m.G1
	if k != 0 {
		goto l
	}
	I = 1
m:
	if I != 0 {
		goto n
	}
	N = r
	l = k
o:
	O = N
	c = s
	P = u
	Q = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto q
	}
	f = O
	y = P
	n = Q
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	o = y
	p = n
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	A = f
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
a:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = ah
	s = am
	t = ai
	H = aj
	u = ak
	v = al
	goto g
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = G
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = b
	return 0
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	goto i
j:
	av = *(*int32)(unsafe.Add(a, _consts[43]))
	k = av
	goto k
l:
	I = aw
	goto m
n:
	w = r
	x = k
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(j == J) != 0 {
		goto B
	}
	e = x
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	L = w
E:
	N = L
	l = e
	goto o
B:
	m.StepsLeft = b - 1
	ay = Fn4342(m, 16867439, 14)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		B = w
		C = s
		D = x
		E = u
		F = v
		G = 0
		goto c
	}
	e = ay
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[43])) = e
	K = base.B2i32(e == 0)
	if e == 0 {
		w = K
		x = e
		goto A
	}
	L = K
	goto E
q:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	h = c + 4
b:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	f = S
	y = base.B2i32(T&31 != 3)
	n = T
	goto r
d:
	switch c {
	case 0:
		h = 17863916
		goto b
	default:
	case 2:
		goto F
	case 6:
		goto G
	}
	if c&1 != 0 {
		goto H
	}
	R = 17865128
I:
	h = R
	goto b
G:
	h = 17863912
	goto b
F:
	h = 17863908
	goto b
H:
	R = 17863836
	goto I
s:
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	U = f & 3
	if U != 0 {
		goto a
	}
	aD = base.B2i32(n&32768 == 0)
	if n&32768 == 0 {
		goto a
	}
	o = U
	p = aD
	goto t
u:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	q = f
	z = l
K:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto L
	}
	W = 0
M:
	if base.B2i32(aM == 0)|base.B2i32(W == 0) != 0 {
		goto N
	}
	X = q
O:
	aW = m.G1
	if aW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	a6 = m.G1
	if a6 == aa {
		B = f
		C = c
		D = l
		E = o
		F = p
		G = aa
		goto c
	}
	A = Z
	goto v
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q = aK
	z = aL
	goto K
Q:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = z
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Z = 0
	goto e
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto M
N:
	m.StepsLeft = b - 1
	aU = Fn4807(m, q, z, 2)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto Q
	}
	X = aU
	goto O
P:
	Z = X
	goto e
w:
	m.StepsLeft = b - 1
	a8 = Fn183(m, t, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = A
		C = c
		D = l
		E = o
		F = p
		G = 2
		goto c
	}
	goto x
y:
	ab = c + 8
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	O = ab
	c = bb
	P = o
	Q = p
	goto p
z:
	m.StepsLeft = b
	return 0
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, av, aw, ax, ay, az, s, aA, aB, aC, aD, aE, f, x, t, Y int32
	var u, aF, aG, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, y, aQ, aR int32
	var aS, Z, aT, aU, aa, z, aV, ab, aW, aX, A, aY, G, aZ, a0, a1 int32
	var a2, a3, g, a4, a5, a6, a7, a8, a9, B, H, I, J, K, ac, ba int32
	var bb, bc, bd, be, bf, bg, ad, bh, bi, L, bj, ae, bk, bl, af, bm int32
	var bn, bo, bp, bq, br, bs, h, bt, bu, bv, ag, ah, bw, N, bx, i int32
	var ai, by, bz, bA, C, j, bB, aj, O, P, bC, bD, bE, k, bF, ak int32
	var al, D, am, bG, bH, bI, bJ, v, bK, Q, bL, bM, bN, bO, bP, d int32
	var bQ, bR, bS, bT, bU, bV, bW, E, R, S, T, U, an, ao, bX, bY int32
	var bZ, b0, b1, b2, b3, ap, b4, aq, b5, b6, ar, V, W, X, b7, as int32
	var b8, b9, at, ca, cb, cc, cd, ce, cf, cg, e, ch, ci, cj, au, ck int32
	var l, cl, cm, cn, co, cp, cq, cr, n, o, p, q, r, cs, ct, cu int32
	var cv, cw, cx, w, cy, cz, cA int32
	_, _ = cm, cp
	F = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	f = l0
	x = l1
	t = l2
	Y = F
	u = F
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = F
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	y = Y
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	z = y
k:
	aV = m.G1
	ab = 0
	if base.B2i32(aV == ab)|base.B2i32(c == ab) != 0 {
		goto l
	}
	A = z
m:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(c == 1) != 0 {
		goto n
	}
	N = f
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	i = N
	ai = A
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	C = t
	j = ai
s:
	bB = m.G1
	if C != 0 {
		goto t
	}
	aj = 1
u:
	if aj != 0 {
		goto v
	}
	D = C
	am = u
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	v = am
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	l = D
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(c == 4) != 0 {
		goto B
	}
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = aA
	x = aE
	t = aB
	Y = aC
	u = aD
	goto e
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = r
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = q
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	c = aL
	goto g
h:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	aP = Fn4896(m, aO)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(aP != 0)
	goto i
j:
	if y != 0 {
		i = f
		ai = y
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	Z = Fn4907(m, aS)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto G
	}
	aa = 0
H:
	z = aa
	goto k
G:
	aT = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	aa = aU
	goto H
l:
	m.StepsLeft = b - 1
	aW = Fn4347(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = f
		o = t
		p = z
		q = u
		r = 0
		goto a
	}
	A = aW
	goto m
n:
	G = 0
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	B = t
	H = A
	I = f
	J = x
	K = G
	ac = G
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	ad = G
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	L = ac
N:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(ad == ae) != 0 {
		goto O
	}
	af = B
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = 1
	bw = m.G1
	if bw == ah {
		n = f
		o = t
		p = A
		q = u
		r = ah
		goto a
	}
	N = ag
	goto o
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = a4
	H = a5
	I = a6
	J = a7
	K = a8
	ac = a9
	goto J
R:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	ag = 0
	goto b
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ad = bg
	goto L
M:
	m.StepsLeft = b - 1
	bi = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	L = bi
	goto N
O:
	m.StepsLeft = b - 1
	bk = Fn869(m, B, H, I, J, K, L)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto R
	}
	af = bk
	goto P
Q:
	ag = af
	goto b
p:
	m.StepsLeft = b
	return N
r:
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	C = bA
	j = bz
	goto s
t:
	aj = bB
	goto u
v:
	O = C
	P = u
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(c == 2) != 0 {
		goto T
	}
	k = O
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	al = P
W:
	D = k
	am = al
	goto w
T:
	m.StepsLeft = b - 1
	bD = Fn4342(m, 16821699, 4)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		n = i
		o = O
		p = j
		q = P
		r = 2
		goto a
	}
	k = bD
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[45])) = k
	ak = base.B2i32(k == 0)
	if k == 0 {
		O = k
		P = ak
		goto S
	}
	al = ak
	goto W
x:
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	m.StepsLeft = b - 1
	bJ = Fn4895(m, bI)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(bJ != 0)
	goto y
z:
	Q = 0
	bL = m.G1
	if bL == 2 {
		goto X
	}
	E = j
	R = D
	S = i
	T = x
	U = v
	an = Q
	ao = Q
Y:
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	ap = Q
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	V = U
	W = an
	X = ao
ac:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(ap == as) != 0 {
		goto ad
	}
	at = E
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		n = i
		o = D
		p = j
		q = v
		r = 3
		goto a
	}
	l = au
	goto A
X:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = bQ
	R = bR
	S = bS
	T = bT
	U = bU
	an = bW
	ao = bV
	goto Y
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	au = 0
	goto c
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ap = b3
	goto aa
ab:
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	if U != 0 {
		goto ah
	}
	ar = 1
ai:
	V = ar
	W = b6
	X = aq
	goto ac
ah:
	ar = 4
	goto ai
ad:
	m.StepsLeft = b - 1
	b8 = Fn5048(m, X, E, R, S, T, V, W)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ag
	}
	at = b8
	goto ae
af:
	au = at
	goto c
B:
	m.StepsLeft = b - 1
	cm = Fn1043(m, l, 17110624)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = i
		o = l
		p = j
		q = v
		r = 4
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	cp = Fn1161(m, 760, l, 767, l)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		n = i
		o = l
		p = j
		q = v
		r = 5
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 2
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, av, aw, ax, ay, az, s, aA, aB, aC, aD, aE, f, x, t, Y int32
	var u, aF, aG, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, y, aQ, aR int32
	var aS, Z, aT, aU, aa, z, aV, ab, aW, aX, A, aY, G, aZ, a0, a1 int32
	var a2, a3, g, a4, a5, a6, a7, a8, a9, B, H, I, J, K, ac, ba int32
	var bb, bc, bd, be, bf, bg, ad, bh, bi, L, bj, ae, bk, bl, af, bm int32
	var bn, bo, bp, bq, br, bs, h, bt, bu, bv, ag, ah, bw, N, bx, i int32
	var ai, by, bz, bA, C, j, bB, aj, O, P, bC, bD, bE, k, bF, ak int32
	var al, D, am, bG, bH, bI, bJ, v, bK, Q, bL, bM, bN, bO, bP, d int32
	var bQ, bR, bS, bT, bU, bV, bW, E, R, S, T, U, an, ao, bX, bY int32
	var bZ, b0, b1, b2, b3, ap, b4, aq, b5, b6, ar, V, W, X, b7, as int32
	var b8, b9, at, ca, cb, cc, cd, ce, cf, cg, e, ch, ci, cj, au, ck int32
	var l, cl, cm, cn, co, cp, cq, cr, n, o, p, q, r, cs, ct, cu int32
	var cv, cw, cx, w, cy, cz, cA int32
	_, _ = cm, cp
	F = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	f = l0
	x = l1
	t = l2
	Y = F
	u = F
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = F
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	y = Y
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	z = y
k:
	aV = m.G1
	ab = 0
	if base.B2i32(aV == ab)|base.B2i32(c == ab) != 0 {
		goto l
	}
	A = z
m:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(c == 1) != 0 {
		goto n
	}
	N = f
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	i = N
	ai = A
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	C = t
	j = ai
s:
	bB = m.G1
	if C != 0 {
		goto t
	}
	aj = 1
u:
	if aj != 0 {
		goto v
	}
	D = C
	am = u
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	v = am
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	l = D
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(c == 4) != 0 {
		goto B
	}
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = aA
	x = aE
	t = aB
	Y = aC
	u = aD
	goto e
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = r
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = q
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	c = aL
	goto g
h:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	aP = Fn4896(m, aO)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(aP != 0)
	goto i
j:
	if y != 0 {
		i = f
		ai = y
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	Z = Fn4907(m, aS)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto G
	}
	aa = 0
H:
	z = aa
	goto k
G:
	aT = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	aa = aU
	goto H
l:
	m.StepsLeft = b - 1
	aW = Fn4347(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = f
		o = t
		p = z
		q = u
		r = 0
		goto a
	}
	A = aW
	goto m
n:
	G = 0
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	B = t
	H = A
	I = f
	J = x
	K = G
	ac = G
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	ad = G
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	L = ac
N:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(ad == ae) != 0 {
		goto O
	}
	af = B
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = 1
	bw = m.G1
	if bw == ah {
		n = f
		o = t
		p = A
		q = u
		r = ah
		goto a
	}
	N = ag
	goto o
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = a4
	H = a5
	I = a6
	J = a7
	K = a8
	ac = a9
	goto J
R:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	ag = 0
	goto b
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ad = bg
	goto L
M:
	m.StepsLeft = b - 1
	bi = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	L = bi
	goto N
O:
	m.StepsLeft = b - 1
	bk = Fn869(m, B, H, I, J, K, L)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto R
	}
	af = bk
	goto P
Q:
	ag = af
	goto b
p:
	m.StepsLeft = b
	return N
r:
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	C = bA
	j = bz
	goto s
t:
	aj = bB
	goto u
v:
	O = C
	P = u
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(c == 2) != 0 {
		goto T
	}
	k = O
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	al = P
W:
	D = k
	am = al
	goto w
T:
	m.StepsLeft = b - 1
	bD = Fn4342(m, 16821699, 4)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		n = i
		o = O
		p = j
		q = P
		r = 2
		goto a
	}
	k = bD
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[45])) = k
	ak = base.B2i32(k == 0)
	if k == 0 {
		O = k
		P = ak
		goto S
	}
	al = ak
	goto W
x:
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	m.StepsLeft = b - 1
	bJ = Fn4895(m, bI)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(bJ != 0)
	goto y
z:
	Q = 0
	bL = m.G1
	if bL == 2 {
		goto X
	}
	E = j
	R = D
	S = i
	T = x
	U = v
	an = Q
	ao = Q
Y:
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	ap = Q
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	V = U
	W = an
	X = ao
ac:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(ap == as) != 0 {
		goto ad
	}
	at = E
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		n = i
		o = D
		p = j
		q = v
		r = 3
		goto a
	}
	l = au
	goto A
X:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = bQ
	R = bR
	S = bS
	T = bT
	U = bU
	an = bW
	ao = bV
	goto Y
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	au = 0
	goto c
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ap = b3
	goto aa
ab:
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	if U != 0 {
		goto ah
	}
	ar = 1
ai:
	V = ar
	W = b6
	X = aq
	goto ac
ah:
	ar = 4
	goto ai
ad:
	m.StepsLeft = b - 1
	b8 = Fn5048(m, X, E, R, S, T, V, W)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ag
	}
	at = b8
	goto ae
af:
	au = at
	goto c
B:
	m.StepsLeft = b - 1
	cm = Fn1043(m, l, 17110624)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = i
		o = l
		p = j
		q = v
		r = 4
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	cp = Fn1161(m, 780, l, 767, l)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		n = i
		o = l
		p = j
		q = v
		r = 5
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 2
}
func Fn1272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aw, ax, ay, az, aA, v, aB, aC, aD, c, R, S, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, w, T, aM, aN, U, h, x, aO, V, W int32
	var aP, aQ, y, aR, i, aS, aT, X, aU, z, aV, aW, Y, Z, e, aX int32
	var aY, aa, aZ, a0, a1, ab, a2, ac, a3, a4, a5, a6, a7, f, a8, a9 int32
	var j, ba, bb, ad, bc, A, bd, B, be, g, bf, bg, bh, bi, bj, k int32
	var bk, bl, bm, bn, l, C, ae, af, bo, bp, bq, br, bs, bt, bu, D int32
	var bv, ag, bw, E, bx, ah, by, F, bz, ai, bA, G, n, bB, aj, bC int32
	var ak, al, bD, bE, bF, o, bG, am, bH, an, bI, ao, bJ, bK, bL, bM int32
	var bN, bO, p, bP, bQ, bR, ap, bS, H, bT, aq, ar, bU, bV, I, bW int32
	var bX, bY, bZ, b0, b1, J, b2, b3, b4, q, K, L, b5, b6, b7, b8 int32
	var b9, ca, cb, N, cc, as, cd, ce, O, cf, at, cg, ch, au, av, ci int32
	var cj, ck, cl, cm, cn, P, co, cp, cq, cr, cs, r, s, t, ct, cu int32
	var cv, cw, cx, cy, Q, cz, cA, cB int32
	_, _ = aT, aU
	u = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	R = u
	S = u
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	d = u
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	h = R
	x = S
j:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(d == V) != 0 {
		goto k
	}
	y = h
l:
	aR = m.G1
	if aR != 0 {
		goto m
	}
	i = base.B2i32(y < 0)
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	f = i
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	j = c
r:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	A = j
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	B = A
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	H = B
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aq = H
	ar = f
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	I = aq
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	R = aD
	S = aC
	goto f
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = t
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = x
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = w + 12
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if aM&32 != 0 {
		goto F
	}
	U = T
G:
	h = U
	x = w
	goto j
F:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aN
	goto G
k:
	W = 0
	m.StepsLeft = b - 1
	aP = Fn4419(m, 789, h, -1, W, 4)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		r = c
		s = h
		t = W
		goto a
	}
	y = aP
	goto l
m:
	i = y
	goto n
o:
	if i != 0 {
		aq = c
		ar = i
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	aT = 17841652
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	if X != 0 {
		goto H
	}
	aU = 17841648
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(z+4)))
	Y = aV + aW<<2
	Z = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if uint32(Z) < uint32(Y) {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	ab = 2
K:
	*(*int32)(unsafe.Add(a, _consts[48])) = ab
	a2 = *(*int32)(unsafe.Add(a, _consts[46]))
	ac = a2
L:
	*(*int32)(unsafe.Add(a, _consts[46])) = ac + 1
	a3 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a3 == 2 {
		goto M
	}
N:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	f = base.B2i32(a7 != 1)
	goto p
H:
	ac = X
	goto L
O:
	ab = a1
	goto K
P:
	m.StepsLeft = b - 1
	aZ = Fn5306(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	a1 = Fn2448(m, a0)
	a = m.M
	b = m.StepsLeft
	goto O
I:
	e = Z
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if aY&128 == 0 {
		goto P
	}
	aa = e + 28
	if uint32(aa) < uint32(Y) {
		e = aa
		goto Q
	}
	goto J
M:
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	*(*int32)(unsafe.Add(a, _consts[49])) = a6
	goto N
q:
	if f != 0 {
		B = c
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = a9
	goto r
s:
	m.StepsLeft = b - 1
	bb = Fn5057(m, j)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bc = m.G1
	if bc == ad {
		r = j
		s = f
		t = ad
		goto a
	}
	A = bb
	goto t
u:
	m.StepsLeft = b
	return A
w:
	g = 0
	bf = m.G1
	if bf == 2 {
		goto R
	}
	l = g
	C = g
	ae = g
	af = g
S:
	bo = m.G1
	if bo == 2 {
		goto T
	}
	D = g
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	G = ae
	n = af
W:
	bB = m.G1
	if n != 0 {
		goto X
	}
	aj = 1
Y:
	if aj != 0 {
		goto Z
	}
aa:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
	an = l
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		r = B
		s = f
		t = 2
		goto a
	}
	H = ap
	goto x
R:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = bk
	C = bl
	ae = bn
	af = bm
	goto S
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ao
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ap = 0
	goto b
T:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	D = bu
	goto U
V:
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	bw = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	E = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bx&2 == 0 {
		goto ae
	}
	ai = E
af:
	bA = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	G = ag
	n = bA
	goto W
ae:
	ah = E
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	F = by & -4
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz&2 == 0 {
		ah = F
		goto ag
	}
	ai = F
	goto af
X:
	aj = bB
	goto Y
Z:
	bC = m.G1
	ak = 0
	if base.B2i32(bC == ak)|base.B2i32(D == ak) != 0 {
		goto ah
	}
ai:
	bE = m.G1
	if bE == 0 {
		goto aj
	}
	goto aa
ah:
	al = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, al)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ao = al
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	o = 0
	m.StepsLeft = b - 1
	bG = Fn5056(m, G, n, l, C, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	am = 1
	bH = m.G1
	if bH == am {
		ao = am
		goto c
	}
	an = bG
	goto ac
ad:
	ap = an
	goto b
y:
	m.StepsLeft = b
	return H
A:
	bV = *(*int32)(unsafe.Add(a, _consts[50]))
	I = bV
	goto B
C:
	bX = m.G1
	if bX == 2 {
		goto ak
	}
	q = 16891392
	K = I
	L = x
al:
	b5 = m.G1
	if b5 == 2 {
		goto am
	}
	N = 0
an:
	cc = m.G1
	as = 0
	if base.B2i32(cc == as)|base.B2i32(N == as) != 0 {
		goto ao
	}
	O = q
ap:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(N == 1) != 0 {
		goto aq
	}
ar:
	ch = m.G1
	if ch == 0 {
		goto as
	}
at:
	cr = m.G1
	if cr == 1 {
		r = I
		s = ar
		t = 3
		goto a
	}
	goto D
ak:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	q = b2
	K = b3
	L = b4
	goto al
d:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = av
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	goto at
am:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	N = cb
	goto an
ao:
	m.StepsLeft = b - 1
	cd = Fn1115(m, q, K, L)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		au = q
		av = 0
		goto d
	}
	O = cd
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1138(m, O)
	a = m.M
	b = m.StepsLeft
	at = 1
	cg = m.G1
	if cg == at {
		au = O
		av = at
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, d, c, G int32
	var A, B, H, ak, al, am, an, ao, ap, aq, k, ar, as, I, p, f int32
	var at, J, K, C, L, l, g, au, N, O, D, av, P, aw, ax, Q int32
	var q, ay, R, h, n, az, aA, aB, S, aC, T, o, aD, U, r, s int32
	var t, aE, aF, aG, E, aH, F, V, W, X, Y, aI, aJ, aK, u, v int32
	var w, x, y, z, aL, aM, aN, aO, aP, aQ, i, aR, aS, aT int32
	j = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	d = l0
	c = l1
	G = l2
	A = j
	B = j
	H = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	p = G
	f = H
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	C = p
	L = j
	l = A
	g = B
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	D = C
m:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(k == P) != 0 {
		goto n
	}
	Q = D
o:
	q = Q
b:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	h = q
	n = g
q:
	az = m.G1
	if az == 0 {
		goto r
	}
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	T = l
u:
	o = T
c:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	r = d
	s = c
	t = h
w:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	E = s
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	F = r
	V = E
	W = t
	X = o
	Y = n
A:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	aK = m.G1
	if aK == 0 {
		goto D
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
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ae
	c = af
	G = ag
	A = aj
	B = ah
	H = ai
	goto e
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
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
	as = m.G0
	I = as - 16
	m.G0 = I
	p = base.B2i32(d <= 1)
	f = I
	goto i
j:
	if p != 0 {
		F = d
		V = c
		W = p
		X = A
		Y = B
		goto A
	}
	J = -1
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	C = J
	L = base.B2i32(K == 2)
	l = J
	g = K
	goto k
l:
	if L != 0 {
		q = C
		goto b
	}
	N = 0
	O = base.B2i32(g&1 == N)
	if O != N {
		D = O
		goto m
	}
	q = g >> 1
	goto b
n:
	m.StepsLeft = b - 1
	aw = Fn2680(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		u = d
		v = c
		w = D
		x = l
		y = g
		z = 0
		goto a
	}
	Q = aw
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = R
	n = base.B2i32(R == 2)
	goto q
r:
	if n != 0 {
		o = l
		goto c
	}
	if h&1 == 0 {
		goto s
	}
	o = h >> 1
	goto c
t:
	m.StepsLeft = b - 1
	aB = Fn2680(m, h)
	a = m.M
	b = m.StepsLeft
	S = 1
	aC = m.G1
	if aC == S {
		u = d
		v = c
		w = h
		x = l
		y = n
		z = S
		goto a
	}
	T = aB
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	U = 8
	r = d - 2
	s = c + U
	t = f + U
	goto w
x:
	m.StepsLeft = b - 1
	aF = Fn1412(m, 918, r, s, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = r
		v = s
		w = t
		x = o
		y = n
		z = 2
		goto a
	}
	E = aF
	goto y
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return E
B:
	m.StepsLeft = b - 1
	Fn4903(m, F, 2, -1)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		u = F
		v = V
		w = W
		x = X
		y = Y
		z = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1442(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, as, at, au, av, aw, j, ax, ay, az, aA, aB, d, O, P, Q int32
	var k, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, R, aL, c, B, aM int32
	var aN, aO, aP, aQ, C, S, aR, D, T, U, r, s, aS, t, aT, V int32
	var aU, aV, W, aW, e, aX, aY, u, aZ, v, a0, f, a1, a2, a3, a4 int32
	var a5, g, a6, a7, a8, a9, ba, bb, E, X, Y, Z, aa, ab, bc, bd int32
	var be, bf, bg, bh, bi, ac, bj, ad, ae, bk, bl, n, af, o, p, bm int32
	var bn, ag, ah, bo, bp, F, ai, bq, G, H, I, br, bs, aj, bt, ak int32
	var J, K, bu, al, bv, bw, bx, by, bz, bA, bB, bC, am, bD, an, bE int32
	var bF, bG, bH, bI, bJ, h, bK, bL, bM, ao, bN, bO, bP, ap, L, w int32
	var bQ, bR, bS, bT, bU, bV, aq, N, bW, ar, bX, bY, x, y, z, A int32
	var bZ, b0, b1, b2, b3, b4, q, b5, b6, b7 int32
	_ = bv
	i = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	d = l0
	O = i
	P = i
	Q = i
	k = i
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	l = i
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	c = O
	B = P
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	r = B
	s = Q
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	t = d
q:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(l == V) != 0 {
		goto r
	}
	W = t
s:
	aW = m.G1
	if aW == 0 {
		goto a
	}
	e = W
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	u = s
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	v = u
x:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	ap = k
B:
	L = v
	w = ap
C:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
a:
	bY = m.G1
	if bY == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = ax
	O = aB
	P = ay
	Q = az
	k = aA
	goto i
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = A
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = z
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	m.StepsLeft = b
	return
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto k
l:
	aK = m.G0
	R = aK - 16
	m.G0 = R
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	c = R
	B = base.B2i32(aL&1 == 0)
	goto m
n:
	if B != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	if base.B2i32(aN != 0) == 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if aO&8 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+600)))
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	if base.B2i32(aQ != 0) == 0 {
		goto a
	}
	C = 0
	S = *(*int32)(unsafe.Add(a, _consts[39]))
	if S == C {
		D = C
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S+60)))
	if aR != 0 {
		D = C
		goto e
	}
	D = 1
e:
	T = 9
	if aP&T == T {
		goto K
	}
	U = 45568
L:
	r = U
	s = D
	goto o
K:
	U = 111104
	goto L
p:
	if s != 0 {
		e = d
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	t = c + 8
	goto q
r:
	m.StepsLeft = b - 1
	aU = Fn4425(m, 933, t)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		x = t
		y = s
		z = k
		A = 0
		goto b
	}
	W = aU
	goto s
u:
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	u = aY
	goto v
w:
	if u != 0 {
		L = u
		w = k
		goto C
	}
	v = c + 8
	goto x
y:
	f = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	E = v
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
N:
	bc = m.G1
	if bc == 2 {
		goto O
	}
	ac = f
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	n = X
	af = Y
	o = aa
	p = ab
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	G = n
	H = af
	I = p
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	J = H
	K = Z
V:
	bu = m.G1
	al = 0
	if base.B2i32(bu == al)|base.B2i32(ac == al) != 0 {
		goto W
	}
X:
	bx = m.G1
	if bx == 0 {
		goto Y
	}
f:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
c:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
g:
	ao = 1
	bN = m.G1
	if bN == ao {
		x = e
		y = v
		z = k
		A = ao
		goto b
	}
	goto z
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 24
	a5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = a6
	X = a7
	Y = a8
	Z = bb
	aa = a9
	ab = ba
	goto N
ab:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	goto g
O:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ac = bi
	goto P
Q:
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = ad + 32
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	bl = *(*int32)(unsafe.Add(a, _consts[51]))
	n = bl
	af = ae
	o = ad
	p = bk
	goto R
S:
	if n == 0 {
		goto ac
	}
	if n != p {
		F = n
		goto d
	}
	goto c
d:
	ai = o + 45
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	G = F
	H = base.B2i32(bq != 1)
	I = ai
	goto T
ad:
	ah = ag + 12
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if p == bo {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = bp
	goto d
ac:
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if ag != 0 {
		goto ad
	}
	if p != 0 {
		F = 0
		goto d
	}
	goto c
U:
	if H != 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = bs + 28
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(bt+24)))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[52]))) = 0
	J = ak + 88
	K = aj
	goto V
W:
	m.StepsLeft = b - 1
	bv = Fn5860(m, J)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ab
	}
	goto X
Y:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+24)))
	m.StepsLeft = b - 1
	Fn4418(m, bz+80)
	a = m.M
	b = m.StepsLeft
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bA != 0 {
		goto ae
	}
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(o+32))) = G
	goto c
aa:
	am = o + 36
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bD + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	goto g
A:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = bP
	goto B
D:
	m.StepsLeft = b - 1
	Fn1511(m, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		x = e
		y = L
		z = w
		A = 2
		goto b
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn1530(m, e, r)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		x = e
		y = L
		z = w
		A = 3
		goto b
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bV = *(*int32)(unsafe.Add(a, _consts[51]))
	if bV != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	N = aq + 36
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = bW - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ar
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if bX == 0 {
		goto af
	}
ag:
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(aq+32))) = 0
	goto ag
I:
	m.G0 = c + 16
	goto J
}
func Fn1467(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, am, an, ao, ap, aq, B, ar, as, d, b, at, au, av, aw, ax int32
	var ay, az, i, aA, C, p, D, aB, aC, aD, E, j, aE, aF, k, aG int32
	var F, G, aH, H, I, aI, J, K, aJ, aK, f, l, aL, L, N, O int32
	var P, Q, R, aM, aN, aO, q, S, T, aP, U, V, aQ, aR, W, X int32
	var Y, r, g, n, aS, aT, Z, aU, aa, aV, ab, aW, ac, aX, aY, ad int32
	var aZ, a0, a1, s, a2, a3, a4, a5, a6, t, a7, a8, a9, o, ae, af int32
	var ba, bb, bc, bd, be, bf, bg, u, bh, bi, v, h, w, bj, ag, bk int32
	var bl, x, bm, bn, y, bo, bp, ah, bq, br, ai, aj, bs, bt, bu, bv int32
	var bw, bx, z, by, bz, bA, ak, bB, bC, bD, bE, A, bF, bG, bH, bI int32
	var bJ, bK, al, bL, bM, bN int32
	_, _ = aT, bp
	e = 0
	am = m.G1
	if am == 2 {
		goto h
	}
	d = l0
	b = l1
i:
	at = m.G1
	if at == 2 {
		goto j
	}
	i = e
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	O = e
	P = e
	Q = e
	R = e
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
o:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(i == ad) != 0 {
		goto p
	}
d:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
r:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	m.StepsLeft = c
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = ar
	b = as
	goto i
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = A
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = b
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	m.StepsLeft = c
	return
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	i = az
	goto k
l:
	C = b & -65536
	p = *(*int32)(unsafe.Add(a, uint32(d+604)))
	if p == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b & 65535
	j = base.I32_div_u_s(E, int32(640))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+j<<2+44)))
	aF = base.I32_div_u_s(E, int32(20))
	k = int32(1) << (uint(aF) % 32)
	if aE&k == 0 {
		goto y
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(p&-65536)))
	G = p & 65535
	aH = base.I32_div_u_s(G, int32(640))
	H = F + aH<<2 + 1692
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = base.I32_div_u_s(G, int32(20))
	J = int32(1) << (uint(aI) % 32)
	if I&J != 0 {
		f = k
		l = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(J) | int64(I))
	K = F + 12
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = aJ | 2
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aK)
	f = k
	l = j
b:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	L = aL + l<<2 + 456
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = N
	P = f
	Q = f & N
	R = L
	goto m
x:
	D = b & 65535
	aB = base.I32_div_u_s(D, int32(640))
	aC = base.I32_div_u_s(D, int32(20))
	f = int32(1) << (uint(aC) % 32)
	l = aB
	goto b
y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aG&32 != 0 {
		f = k
		l = j
		goto b
	}
	goto z
n:
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = O | P
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN&31 == 0 {
		goto r
	}
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if aO == 1 {
		goto A
	}
B:
	goto o
A:
	q = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	S = b & 65535
	T = base.I32_div_u_s(S, int32(640))
	aP = *(*int32)(unsafe.Add(a, uint32(q+T<<2+44)))
	U = base.I32_div_u_s(S, int32(20))
	V = int32(1) << (uint(U) % 32)
	if aP&V != 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aQ&32 == 0 {
		goto C
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if aU&4 != 0 {
		goto c
	}
D:
	aa = q + T<<2 + 868
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = int32(int64(aV) | int64(V))
	ab = d + 624
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
c:
	ac = d + 428
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
	goto B
C:
	aR = base.I32_div_u_s(b&65535, int32(320))
	W = q + aR<<2 + 2516
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = 1
	r = U << (uint(Y) % 32)
	g = 3
	n = int32(uint32(X)>>(uint(r)%32))&g + Y
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(int64(n<<(uint(r)%32)) | int64(X&int32(int64(g<<(uint(r)%32))^int64(int32(-1)))))
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = base.B2i32(n == g)
	if n == g {
		goto E
	}
	Z = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = aS&-33 | Z
	if n == g {
		goto D
	}
	goto c
E:
	Z = 32
	goto F
p:
	m.StepsLeft = c - 1
	Fn1503(m, d, b)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		A = 0
		goto a
	}
	goto d
q:
	m.StepsLeft = c
	return
s:
	s = 0
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	o = b
	ae = s
	af = s
H:
	ba = m.G1
	if ba == 2 {
		goto I
	}
	u = s
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	h = ae
	w = af
L:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(u == ag) != 0 {
		goto M
	}
	x = o
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	y = x
P:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 1) != 0 {
		goto Q
	}
R:
	br = m.G1
	if br == 0 {
		goto S
	}
f:
	ak = 1
	bB = m.G1
	if bB == ak {
		A = ak
		goto a
	}
	goto t
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = a7
	ae = a9
	af = a8
	goto H
g:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	goto f
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	u = bg
	goto J
K:
	bi = m.G0
	v = bi - 272
	m.G0 = v
	h = v
	w = v + 16
	goto L
M:
	m.StepsLeft = c - 1
	bk = Fn1541(m, w, 256, o)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ai = o
		aj = 0
		goto g
	}
	x = bk
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	bn = *(*int32)(unsafe.Add(a, _consts[41]))
	y = bn
	goto P
Q:
	m.StepsLeft = c - 1
	bp = Fn6012(m, y, 16926325, h)
	a = m.M
	c = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = y
		aj = ah
		goto g
	}
	goto R
S:
	m.G0 = h + 272
	goto f
u:
	m.StepsLeft = c - 1
	Fn1035(m, 16790845, 0)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		A = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, af, B, c, e int32
	var C, F, G, ag, ah, ai, aj, ak, al, am, g, an, ao, H, v, ap int32
	var D, j, I, w, aq, ar, k, as, J, K, at, au, L, E, N, O int32
	var P, l, Q, n, av, aw, R, d, S, h, ax, ay, x, az, T, aA int32
	var aB, aC, y, aD, aE, aF, aG, z, aH, aI, aJ, aK, A, aL, aM, aN int32
	var U, o, p, q, r, s, t, aO, aP, aQ, aR, aS, aT, i, aU, aV int32
	var aW int32
	u = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	B = l0
	c = l1
	e = l2
	C = u
	F = u
	G = u
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	g = u
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	H = F
	v = G
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	D = H
j:
	j = B
	I = C
	w = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq == 0 {
		goto l
	}
	k = I
m:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(g == J) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	N = j
	O = w
q:
	P = N
	l = k
	Q = D
	n = O
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	R = c
t:
	d = P
	S = R
	h = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto v
	}
	x = S
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	y = x
A:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	z = y
E:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	A = z
I:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
b:
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = aa
	c = ab
	e = ac
	C = af
	F = ad
	G = ae
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
	m.StepsLeft = b
	return
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto f
g:
	ao = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	H = ao
	v = c & 3
	goto h
i:
	if v != 0 {
		D = c & -4
		goto j
	}
	P = B
	l = C
	Q = c
	n = v
	goto r
l:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	k = ar
	goto m
n:
	K = 0
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, k, K)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		o = j
		p = c
		q = k
		r = D
		s = w
		t = K
		goto a
	}
	goto o
p:
	L = j + 4
	E = w - 1
	if E != 0 {
		j = L
		I = k
		w = E
		goto k
	}
	N = L
	O = E
	goto q
s:
	aw = base.B2i32(uint32(c) < 4)
	if uint32(c) < 4 {
		goto b
	}
	R = aw
	goto t
v:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	x = ay
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, x, 0)
	a = m.M
	b = m.StepsLeft
	T = 1
	aA = m.G1
	if aA == T {
		o = d
		p = x
		q = l
		r = h
		s = n
		t = T
		goto a
	}
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = aC
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, y, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = d
		p = y
		q = l
		r = h
		s = n
		t = 2
		goto a
	}
	goto C
D:
	aG = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = aG
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, z, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		o = d
		p = z
		q = l
		r = h
		s = n
		t = 3
		goto a
	}
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = aK
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, A, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = d
		p = A
		q = l
		r = h
		s = n
		t = 4
		goto a
	}
	goto K
L:
	U = h - 4
	if U != 0 {
		d = d + 16
		S = A
		h = U
		goto u
	}
	goto b
	goto b
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, y int32
	var l, z, P, Q, R, S, T, aT, aU, aV, aW, aX, aY, aZ, U, a0 int32
	var a1, A, V, c, W, X, Y, Z, aa, a2, B, a3, a4, a5, ab, n int32
	var f, h, i, j, a6, a7, ac, o, a8, a9, ba, bb, bc, p, bd, be int32
	var bf, bg, d, ad, ae, C, bh, bi, bj, bk, bl, bm, bn, D, bo, af int32
	var q, E, bp, ag, ah, r, F, bq, ai, G, br, aj, bs, bt, H, bu int32
	var ak, bv, bw, bx, by, al, s, I, J, bz, bA, am, bB, K, bC, bD int32
	var an, bE, ao, ap, aq, ar, bF, bG, bH, bI, bJ, bK, t, bL, bM, bN int32
	var as, bO, at, bP, bQ, au, av, bR, L, aw, bS, ax, ay, N, az, aA int32
	var aB, bT, aC, aD, aE, aF, u, v, w, x, bU, O, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, g, b3, b4, b5 int32
	k = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	y = l0
	l = l1
	z = l2
	P = l3
	Q = k
	R = k
	S = k
	T = k
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	U = k
g:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto h
	}
	A = base.B2i32(y == l)
i:
	if A != 0 {
		goto j
	}
	V = 1
k:
	if V != 0 {
		goto l
	}
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aL
	l = aS
	z = aM
	P = aN
	Q = aO
	R = aP
	S = aQ
	T = aR
	goto e
o:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	m.StepsLeft = b
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	U = aZ
	goto g
h:
	A = P
	goto i
j:
	V = a0
	goto k
l:
	c = y
	W = A
	X = Q
	Y = R
	Z = S
	aa = T
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	n = W
	f = X
	h = Y
	i = Z
	j = aa
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
t:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(U == ac) != 0 {
		goto u
	}
	at = n
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	au = at
x:
	av = au
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	aC = f
	aD = h
	aE = i
	aF = j
A:
	u = aC
	v = aD
	w = aE
	x = aF
a:
	bU = m.G1
	if bU == 0 {
		goto B
	}
C:
	goto m
q:
	B = c & 65535
	a3 = base.I32_div_u_s(B, int32(320))
	a4 = base.I32_div_u_s(B, int32(640))
	a5 = base.I32_div_u_s(B, int32(20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	n = ab
	f = a5
	h = a3
	i = a4
	j = ab & 31
	goto r
s:
	switch j {
	case 0, 29:
		u = f
		v = h
		w = i
		x = j
		goto a
	default:
		av = n
		goto y
	case 5:
	}
	goto t
u:
	o = 0
	a8 = m.G1
	if a8 == 2 {
		goto D
	}
	d = c
	ad = o
	ae = o
	C = o
E:
	bh = m.G1
	if bh == 2 {
		goto F
	}
	D = o
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	q = ad
	E = ae
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	r = q
	F = E
K:
	bq = m.G1
	if r != 0 {
		goto L
	}
	ai = 1
M:
	G = 0
	br = m.G1
	if base.B2i32(br == G)|base.B2i32(D == G) != 0 {
		goto N
	}
	aj = G
O:
	if aj != 0 {
		goto P
	}
	H = F
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	s = r
	I = H
	J = C
S:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(D == 1) != 0 {
		goto T
	}
	K = s
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
W:
	an = K
X:
	bE = m.G1
	if bE == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bO = m.G1
	if bO == 1 {
		goto o
	}
	at = as
	goto v
D:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = bd
	ad = bg
	ae = be
	C = bf
	goto E
c:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ar
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aq
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	as = 0
	goto b
F:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	D = bn
	goto G
H:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	q = af & 3145728
	E = af
	goto I
J:
	if q != 0 {
		an = q
		goto X
	}
	ag = 127
	ah = int32(uint32(E)>>22) & ag
	r = base.B2i32(ah != ag)
	F = ah
	goto K
L:
	ai = bq
	goto M
N:
	aj = ai
	goto O
P:
	m.StepsLeft = b - 1
	bs = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ao = r
		ap = F
		aq = C
		ar = 0
		goto c
	}
	H = bs
	goto Q
R:
	ak = d + 12
	m.StepsLeft = b - 1
	bv = Fn611(m, H)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bx&32 != 0 {
		goto Z
	}
	al = ak
aa:
	s = al
	I = bv
	J = bw
	goto S
Z:
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = by
	goto aa
T:
	m.StepsLeft = b - 1
	bA = Fn3992(m, s, J, I)
	a = m.M
	b = m.StepsLeft
	am = 1
	bB = m.G1
	if bB == am {
		ao = s
		ap = I
		aq = J
		ar = am
		goto c
	}
	K = bA
	goto U
V:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K | bD&-3145729
	goto W
Y:
	as = an
	goto b
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bQ
	goto x
z:
	if av&32 != 0 {
		u = f
		v = h
		w = i
		x = j
		goto a
	}
	L = int32(1) << (uint(f) % 32)
	aw = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bS = *(*int32)(unsafe.Add(a, uint32(aw+i<<2+44)))
	ax = L & bS
	if ax != 0 {
		u = f
		v = h
		w = ax
		x = L
		goto a
	}
	ay = 2
	N = h<<(uint(ay)%32) + aw + 2516
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = f << 1
	aB = az & int32(int64(int32(3)<<(uint(aA)%32))^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(aB) | int64(ay<<(uint(aA)%32)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bT & -33
	aC = aB
	aD = N
	aE = az
	aF = L
	goto A
B:
	O = c + z
	bV = base.B2i32(l != O)
	if l != O {
		c = O
		W = bV
		X = u
		Y = v
		Z = w
		aa = x
		goto p
	}
	goto C
n:
	m.StepsLeft = b
	return 0
}
func Fn1547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aO, aP, aQ, aR, aS, u, aT, aU, aV, aW, d, ae, af, ag, aX int32
	var aY, aZ, a0, a1, a2, a3, f, a4, a5, ah, a6, I, J, c, a7, ai int32
	var aj, K, a8, a9, L, ak, N, ba, al, am, bb, bc, bd, be, bf, v int32
	var bg, bh, bi, bj, O, w, i, an, bk, bl, bm, bn, bo, bp, bq, j int32
	var br, bs, e, bt, x, k, bu, P, bv, Q, g, bw, ao, ap, bx, by int32
	var aq, bz, bA, y, bB, bC, ar, bD, bE, R, S, bF, bG, bH, bI, as int32
	var at, bJ, bK, bL, bM, z, A, B, bN, bO, bP, bQ, bR, bS, C, bT int32
	var bU, bV, bW, bX, h, bY, bZ, b0, l, b1, b2, au, b3, n, b4, T int32
	var U, b5, b6, b7, V, W, b8, X, b9, ca, cb, cc, cd, av, ce, cf int32
	var aw, ax, cg, ch, ci, cj, ck, cl, cm, ay, cn, co, Y, cp, Z, aa int32
	var cq, az, cr, cs, ct, cu, cv, cw, cx, cy, aA, cz, cA, cB, cC, cD int32
	var aB, aC, cE, aD, cF, cG, cH, cI, cJ, cK, cL, aE, cM, cN, cO, cP int32
	var cQ, cR, cS, o, cT, cU, D, cV, cW, p, cX, aF, cY, aG, aH, cZ int32
	var c0, ab, c1, aI, c2, c3, E, c4, ac, c5, c6, ad, c7, aJ, c8, c9 int32
	var aK, da, db, dc, F, G, dd, de, df, dg, dh, aL, di, dj, dk, dl int32
	var dm, dn, do, q, r, s, dp, dq, dr, ds, dt, du, H, dv, dw, dx int32
	var aM, aN int64
	_, _, _, _ = bC, bG, bK, c5
	t = 0
	aO = m.G1
	if aO == 2 {
		goto d
	}
	d = l0
	ae = t
	af = t
	ag = t
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	f = t
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	I = ae
	J = af
	c = ag
	aN = 0
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	N = I
k:
	ba = m.G1
	al = 0
	if base.B2i32(ba == al)|base.B2i32(f == al) != 0 {
		goto l
	}
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	h = N
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	l = d
q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	n = h
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	T = l
	U = n
u:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	V = T
	W = U
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	cD = m.G1
	if cD == 0 {
		goto B
	}
	aB = V
	aC = W
C:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = aT
	ae = aU
	af = aW
	ag = aV
	goto e
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = s
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = J
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	m.StepsLeft = b
	return 0
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f = a3
	goto g
h:
	a5 = m.G0
	ah = a5 - 16
	m.G0 = ah
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = base.I64_extend_i32_u(d) << 2
	I = base.I32_wrap_i64(int64(uint64(aM) >> 32))
	J = a6
	c = ah
	aN = aM
	goto i
j:
	if I == 0 {
		goto G
	}
H:
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	if K != 0 {
		goto I
	}
	ak = K
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	N = ak
	goto k
G:
	ai = base.I32_wrap_i64(aN)
	aj = ai + l1
	if uint32(ai) <= uint32(aj) {
		h = aj
		goto o
	}
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(K+552)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+12))))
	L = a9 & 32
	if L != 0 {
		T = d
		U = L
		goto u
	}
	ak = L
	goto J
l:
	am = 0
	bb = m.G1
	if bb == 2 {
		goto K
	}
	O = J
	w = 16781166
	i = c
	an = am
L:
	bk = m.G1
	if bk == 2 {
		goto M
	}
	j = am
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	x = O
	k = an
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
	Q = x
	g = i
R:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(j == ao) != 0 {
		goto S
	}
	aq = Q
T:
	bz = m.G1
	if bz == 0 {
		goto U
	}
	y = aq
V:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto W
	}
X:
	bE = m.G1
	if bE == 0 {
		goto Y
	}
	R = y
	S = g
Z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 2) != 0 {
		goto aa
	}
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	as = R
	at = S
ad:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 3) != 0 {
		goto ae
	}
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
ah:
	bW = m.G1
	if bW == 1 {
		q = d
		r = N
		s = 0
		goto a
	}
	goto m
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	O = bg
	w = bj
	i = bh
	an = bi
	goto L
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = B
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	goto ah
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	j = bq
	goto N
O:
	bs = m.G0
	e = bs - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	bt = Fn4426(m)
	a = m.M
	b = m.StepsLeft
	x = bt
	k = e
	goto P
Q:
	if x != 0 {
		R = x
		S = i
		goto Z
	}
	m.StepsLeft = b - 1
	P = Fn4532(m)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		as = P
		at = i
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, _consts[41]))
	Q = P
	g = bv
	goto R
S:
	ap = 1
	m.StepsLeft = b - 1
	bx = Fn6017(m, 16915769, 8, ap, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == ap {
		z = Q
		A = g
		B = 0
		goto b
	}
	aq = bx
	goto T
U:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	y = bA
	goto V
W:
	m.StepsLeft = b - 1
	bC = Fn5876(m, g, w, y)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bD = m.G1
	if bD == ar {
		z = y
		A = g
		B = ar
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	bG = Fn1585(m, k)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		z = R
		A = S
		B = 2
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	bK = Fn4425(m, 931, k)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		z = as
		A = at
		B = 3
		goto b
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if h < 0 {
		V = d
		W = h
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+552)))
	l = b0
	goto q
r:
	m.StepsLeft = b - 1
	b2 = Fn1430(m, l, h)
	a = m.M
	b = m.StepsLeft
	au = 1
	b3 = m.G1
	if b3 == au {
		q = l
		r = h
		s = au
		goto a
	}
	n = b2
	goto s
t:
	if n == 0 {
		aB = l
		aC = n
		goto C
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return n
v:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		q = T
		r = U
		s = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	X = 0
	b9 = m.G1
	if b9 == 2 {
		goto ai
	}
	aw = X
	ax = X
aj:
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	ay = X
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
	Z = aw
	aa = ax
an:
	cq = m.G1
	az = 0
	if base.B2i32(cq == az)|base.B2i32(ay == az) != 0 {
		goto ao
	}
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
ar:
	cC = m.G1
	if cC == 1 {
		q = V
		r = W
		s = 3
		goto a
	}
	goto A
ai:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(av)))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = cf
	ax = ce
	goto aj
as:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aa
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	goto ar
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ay = cm
	goto al
am:
	co = m.G0
	Y = co - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = 16834106
	cp = *(*int32)(unsafe.Add(a, _consts[53]))
	Z = cp
	aa = Y
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1433(m, Z, 16804314, aa)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aD = 0
	cF = m.G1
	if cF == 2 {
		goto at
	}
	aE = aD
au:
	cM = m.G1
	if cM == 2 {
		goto av
	}
	o = aD
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	D = aE
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
	p = D
aA:
	cX = m.G1
	if p != 0 {
		goto aB
	}
	aF = 1
aC:
	if aF != 0 {
		goto aD
	}
	aI = p
aE:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	E = aI
aG:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
aI:
	ad = E
aJ:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 2) != 0 {
		goto aK
	}
aL:
	c9 = m.G1
	if c9 == 0 {
		goto aM
	}
	aK = ad
aN:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 3) != 0 {
		goto aO
	}
aP:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
aR:
	dn = m.G1
	if dn == 1 {
		q = aB
		r = aC
		s = 4
		goto a
	}
	goto E
at:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aE = cL
	goto au
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = G
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + aL
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = F
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aL
	goto aR
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	o = cS
	goto aw
ax:
	m.StepsLeft = b - 1
	cU = Fn4426(m)
	a = m.M
	b = m.StepsLeft
	D = cU
	goto ay
az:
	if D != 0 {
		aK = D
		goto aN
	}
	m.StepsLeft = b - 1
	cW = Fn4532(m)
	a = m.M
	b = m.StepsLeft
	p = base.B2i32(cW == 0)
	goto aA
aB:
	aF = cX
	goto aC
aD:
	cY = m.G1
	aG = 0
	if base.B2i32(cY == aG)|base.B2i32(o == aG) != 0 {
		goto aS
	}
	ab = p
aT:
	c1 = m.G1
	if c1 == 0 {
		ad = ab
		goto aJ
	}
	aI = ab
	goto aE
aS:
	aH = 0
	m.StepsLeft = b - 1
	cZ = Fn4425(m, 930, aH)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		F = p
		G = aH
		goto c
	}
	ab = cZ
	goto aT
aF:
	c3 = *(*int32)(unsafe.Add(a, _consts[41]))
	E = c3
	goto aG
aH:
	ac = 1
	m.StepsLeft = b - 1
	c5 = Fn6017(m, 16924180, 34, ac, E)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == ac {
		F = E
		G = ac
		goto c
	}
	goto aI
aK:
	aJ = 1
	m.StepsLeft = b - 1
	Fn5942(m, aJ)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aJ {
		F = ad
		G = 2
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		F = aK
		G = 3
		goto c
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, n, aI, aJ, aK, aL, aM, d, f, j, ab int32
	var y, aN, aO, aP, aQ, aR, aS, aT, o, aU, g, aV, k, ac, l, h int32
	var ad, aW, aX, ae, p, aY, aZ, a0, a1, a2, q, a3, a4, a5, a6, a7 int32
	var c, af, ag, O, P, a8, a9, ba, bb, bc, bd, be, z, bf, ah, A int32
	var B, bg, ai, bh, aj, bi, bj, e, bk, C, Q, D, E, bl, ak, al int32
	var F, G, bm, am, bn, bo, an, bp, ao, R, bq, br, ap, bs, aq, ar int32
	var S, T, bt, bu, bv, bw, as, i, bx, U, V, W, X, Y, by, bz int32
	var bA, bB, bC, bD, r, bE, bF, bG, bH, bI, bJ, at, H, bK, Z, bL int32
	var bM, au, s, av, t, aw, ax, aa, ay, bN, az, I, bO, aA, bP, bQ int32
	var aB, bR, aC, J, bS, bT, bU, u, v, bV, bW, bX, K, L, N, bY int32
	var bZ, b0, b1, b2, b3, w, b4, b5, b6 int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	d = l0
	f = l1
	j = l2
	ab = x
	y = x
j:
	aN = m.G1
	if aN == 2 {
		goto k
	}
	o = x
l:
	aU = m.G1
	if aU != 0 {
		goto m
	}
	g = base.B2i32(d == 0)
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	l = g
	h = y
	ad = x
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
r:
	aX = m.G1
	ae = 0
	if base.B2i32(aX == ae)|base.B2i32(o == ae) != 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	at = l
v:
	H = at
f:
	bK = m.G1
	if bK != 0 {
		goto w
	}
	Z = base.B2i32(H&32768 == 0)
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	I = Z
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	aB = I
D:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	J = aB
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	u = J
	v = h
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
K:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = aI
	f = aJ
	j = aK
	ab = aL
	y = aM
	goto j
c:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = N
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	m.StepsLeft = b
	return 0
k:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = aT
	goto l
m:
	g = ab
	goto n
o:
	if g != 0 {
		u = g
		v = y
		goto b
	}
	if d&3 != 0 {
		u = g
		v = y
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = k & 31
	if ac == 27 {
		u = g
		v = k
		goto b
	}
	if k&2048 != 0 {
		u = g
		v = k
		goto b
	}
	l = k
	h = k
	ad = base.B2i32(ac != 5)
	goto p
q:
	if ad != 0 {
		H = l
		goto f
	}
	if l&49152 == 0 {
		H = l
		goto f
	}
	goto r
s:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto M
	}
	c = d
	af = p
	ag = p
	O = p
	P = p
N:
	a8 = m.G1
	if a8 == 2 {
		goto O
	}
	z = p
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	A = af
	B = ag
R:
	bg = m.G1
	if B != 0 {
		goto S
	}
	ai = 1
T:
	if ai == 0 {
		i = A
		goto a
	}
	bh = m.G1
	aj = 0
	if base.B2i32(bh == aj)|base.B2i32(z == aj) != 0 {
		goto U
	}
V:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	C = A
	Q = B
	D = O
	E = P
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	F = C
	G = Q
Z:
	bm = m.G1
	if G != 0 {
		goto aa
	}
	am = 1
ab:
	if am != 0 {
		goto ac
	}
	R = F
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	aq = R
	ar = G
af:
	S = aq
	T = ar
ag:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(z == 2) != 0 {
		goto ah
	}
ai:
	bv = m.G1
	if bv == 0 {
		goto aj
	}
	as = S
ak:
	i = as
a:
	bx = m.G1
	if bx == 0 {
		goto al
	}
g:
	bH = m.G1
	if bH == 1 {
		K = l
		L = h
		N = 0
		goto c
	}
	goto t
M:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = a3
	af = a7
	ag = a4
	O = a6
	P = a5
	goto N
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = W
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	goto g
O:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	z = be
	goto P
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah
	B = base.B2i32(ah&1074321408 == 0)
	goto R
S:
	ai = bg
	goto T
U:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		U = A
		V = B
		W = O
		X = P
		Y = 0
		goto e
	}
	goto V
W:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		i = e
		goto a
	}
	if e&1073745920 == 0 {
		i = e
		goto a
	}
	if c == 0 {
		i = e
		goto a
	}
	if c&3 != 0 {
		i = e
		goto a
	}
	if e&31 == 27 {
		i = e
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = e
	Q = 1
	D = base.B2i32(uint32(e&532676608) < 12582912)
	E = bk
	goto X
Y:
	if D != 0 {
		S = C
		T = Q
		goto ag
	}
	ak = 127
	al = int32(uint32(C)>>22) & ak
	F = al
	G = base.B2i32(al != ak)
	goto Z
aa:
	am = bm
	goto ab
ac:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 1) != 0 {
		goto am
	}
	ao = F
an:
	R = ao
	goto ad
am:
	m.StepsLeft = b - 1
	bo = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bp = m.G1
	if bp == an {
		U = F
		V = G
		W = D
		X = E
		Y = an
		goto e
	}
	ao = bo
	goto an
ae:
	m.StepsLeft = b - 1
	br = Fn611(m, R)
	a = m.M
	b = m.StepsLeft
	ap = br + 12
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	ar = bs
	goto af
ah:
	m.StepsLeft = b - 1
	Fn3975(m, c, E, 0, T)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		U = S
		V = T
		W = D
		X = E
		Y = 2
		goto e
	}
	goto ai
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bw
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = i & -3145729
	goto g
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	at = bJ
	goto v
w:
	Z = H
	goto x
y:
	if Z == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	s = f + 4
d:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if av != 0 {
		goto aq
	}
ar:
	aa = 0
as:
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
	bN = base.B2i32(aa == ay)
	if aa == ay {
		aB = bN
		goto D
	}
at:
	if 33554431 < uint32(h) {
		goto au
	}
	az = 1018
av:
	I = az
	goto z
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bM == 17111232 {
		goto at
	}
	goto ap
h:
	switch f {
	case 0:
		s = 17863916
		goto d
	default:
	case 2:
		goto aw
	case 6:
		goto ax
	}
	if f&1 != 0 {
		goto ay
	}
	au = 17865128
az:
	s = au
	goto d
ax:
	s = 17863912
	goto d
aw:
	s = 17863908
	goto d
ay:
	au = 17863836
	goto az
aq:
	t = av
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(t&3 == 0)&base.B2i32(aw&8223 == 8194) != 0 {
		goto aB
	}
	if aw&31 != 28 {
		aa = t
		goto as
	}
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ax != 0 {
		t = ax
		goto aA
	}
	goto ar
au:
	az = 1017
	goto av
A:
	m.StepsLeft = b - 1
	Fn1664(m, d, f, I, j)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bP = m.G1
	if bP == aA {
		K = I
		L = h
		N = aA
		goto c
	}
	goto B
C:
	m.StepsLeft = b
	return j
E:
	if 33554431 < uint32(h) {
		goto aC
	}
	aC = 1020
aD:
	J = aC
	goto F
aC:
	aC = 1019
	goto aD
G:
	m.StepsLeft = b - 1
	Fn1664(m, d, f, J, j)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		K = J
		L = h
		N = 2
		goto c
	}
	goto H
I:
	m.StepsLeft = b
	return j
J:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		K = u
		L = v
		N = 3
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1746(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ai, aj, ak, al, am, d, an, ao, ap, aq, ar, as, at, f, T int32
	var j, r, k, l, n, au, av, aw, ax, ay, az, aA, o, aB, aC, aD int32
	var aE, s, aF, aG, aH, U, aI, aJ, V, t, aK, W, aL, aM, u, aN int32
	var v, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, aY, w, J, K int32
	var L, N, X, aZ, a0, a1, a2, a3, a4, a5, Y, a6, a7, O, a8, Z int32
	var a9, ba, aa, bb, bc, bd, be, bf, bg, bh, h, bi, bj, bk, ab, ac int32
	var bl, P, bm, i, Q, bn, R, bo, bp, bq, p, br, x, ad, S, ae int32
	var y, q, bs, af, bt, bu, ag, bv, z, bw, bx, by, ah, bz, A, bA int32
	var B, C, D, E, F, G, H, I, bB, bC, bD, bE, bF, bG, e, bH int32
	var bI, bJ int32
	c = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	f = l0
	T = c
	j = c
	r = c
	k = c
	l = c
	n = c
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	o = c
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	s = T
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	t = s
k:
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	u = t
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	P = f
o:
	bm = m.G1
	if bm == 0 {
		A = P
		goto b
	}
	i = P
	Q = u
p:
	bn = m.G1
	if bn != 0 {
		goto q
	}
	R = 0
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
	p = l
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	x = Q
	ad = k
	S = n
v:
	ae = j
	y = R
	q = ad
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto x
	}
	z = ae
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
	ah = z
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	A = i
b:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = an
	T = as
	j = at
	r = ao
	k = ap
	l = aq
	n = ar
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = I
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 28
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
	o = aA
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	aE = Fn4896(m, aD)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(aE != 0)
	goto i
j:
	if s != 0 {
		i = f
		Q = s
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	m.StepsLeft = b - 1
	U = Fn4907(m, aH)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto D
	}
	V = 0
E:
	t = V
	goto k
D:
	aI = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	V = aJ
	goto E
l:
	m.StepsLeft = b - 1
	aL = Fn4347(m, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = f
		C = t
		D = j
		E = r
		F = k
		G = l
		H = n
		I = 0
		goto a
	}
	u = aL
	goto m
n:
	v = 0
	aO = m.G1
	if aO == 2 {
		goto F
	}
	w = f
	J = u
	K = v
	L = v
	N = 1161
	X = v
G:
	aZ = m.G1
	if aZ == 2 {
		goto H
	}
	Y = v
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	O = X
K:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(Y == Z) != 0 {
		goto L
	}
	aa = w
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bl = m.G1
	if bl == ac {
		B = f
		C = u
		D = j
		E = r
		F = k
		G = l
		H = n
		I = ac
		goto a
	}
	P = ab
	goto o
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w = aT
	J = aU
	K = aV
	L = aW
	N = aX
	X = aY
	goto G
O:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	ab = 0
	goto c
H:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Y = a5
	goto I
J:
	m.StepsLeft = b - 1
	a7 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	O = a7
	goto K
L:
	m.StepsLeft = b - 1
	a9 = Fn869(m, w, J, K, L, N, O)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto O
	}
	aa = a9
	goto M
N:
	ab = aa
	goto c
q:
	R = r
	goto r
s:
	m.StepsLeft = b - 1
	bp = Fn1689(m, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		B = i
		C = Q
		D = j
		E = R
		F = k
		G = l
		H = n
		I = 2
		goto a
	}
	p = bp
	goto t
u:
	x = p + 8
	ad = 0
	S = p + 16
	goto v
x:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if af&8192 == 0 {
		goto P
	}
	if uint32(int32(uint32(af)>>15)&127) <= uint32(q) {
		A = i
		goto b
	}
	ag = x
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(ag+y)))
	z = bv
	goto y
P:
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if bt <= q {
		A = i
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	ag = bu
	goto Q
z:
	m.StepsLeft = b - 1
	bx = Fn5057(m, z)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = i
		C = x
		D = z
		E = y
		F = q
		G = p
		H = S
		I = 3
		goto a
	}
	ah = bx
	goto A
B:
	ae = ah
	y = y + 4
	q = q + 1
	goto w
C:
	m.StepsLeft = b
	return A
}
func Fn1747(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au, f, S int32
	var j, k, l, n, o, av, aw, ax, ay, az, aA, aB, p, aC, aD, aE int32
	var aF, s, aG, aH, aI, T, aJ, aK, U, t, aL, V, aM, aN, u, aO int32
	var v, aP, aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ, w, J, K int32
	var L, N, W, a0, a1, a2, a3, a4, a5, a6, X, a7, a8, O, a9, Y int32
	var ba, bb, Z, bc, bd, be, bf, bg, bh, bi, h, bj, bk, bl, aa, ab int32
	var bm, P, bn, i, Q, bo, bp, bq, q, br, ac, x, ad, ae, R, af int32
	var r, y, bs, ag, bt, bu, ah, bv, z, bw, bx, by, ai, bz, A, bA int32
	var B, C, D, E, F, G, H, I, bB, bC, bD, bE, bF, bG, e, bH int32
	var bI, bJ int32
	c = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	S = c
	j = c
	k = c
	l = c
	n = c
	o = c
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	p = c
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	s = S
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	t = s
k:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(p == V) != 0 {
		goto l
	}
	u = t
m:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	P = f
o:
	bn = m.G1
	if bn == 0 {
		A = P
		goto b
	}
	i = P
	Q = u
p:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(p == 2) != 0 {
		goto q
	}
	q = l
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	x = Q
	ad = k
	ae = n
	R = o
t:
	af = j
	r = ad
	y = ae
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto v
	}
	z = af
w:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 3) != 0 {
		goto x
	}
	ai = z
y:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	A = i
b:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 28
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = ao
	S = at
	j = au
	k = ap
	l = aq
	n = ar
	o = as
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = I
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 28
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
	p = aB
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	aF = Fn4896(m, aE)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(aF != 0)
	goto i
j:
	if s != 0 {
		i = f
		Q = s
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	T = Fn4907(m, aI)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto B
	}
	U = 0
C:
	t = U
	goto k
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	U = aK
	goto C
l:
	m.StepsLeft = b - 1
	aM = Fn4347(m, t)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		B = f
		C = t
		D = j
		E = k
		F = l
		G = n
		H = o
		I = 0
		goto a
	}
	u = aM
	goto m
n:
	v = 0
	aP = m.G1
	if aP == 2 {
		goto D
	}
	w = f
	J = u
	K = v
	L = v
	N = 1161
	W = v
E:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	X = v
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	O = W
I:
	a9 = m.G1
	Y = 0
	if base.B2i32(a9 == Y)|base.B2i32(X == Y) != 0 {
		goto J
	}
	Z = w
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = 1
	bm = m.G1
	if bm == ab {
		B = f
		C = u
		D = j
		E = k
		F = l
		G = n
		H = o
		I = ab
		goto a
	}
	P = aa
	goto o
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w = aU
	J = aV
	K = aW
	L = aX
	N = aY
	W = aZ
	goto E
M:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	aa = 0
	goto c
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	X = a6
	goto G
H:
	m.StepsLeft = b - 1
	a8 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	O = a8
	goto I
J:
	m.StepsLeft = b - 1
	ba = Fn869(m, w, J, K, L, N, O)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto M
	}
	Z = ba
	goto K
L:
	aa = Z
	goto c
q:
	m.StepsLeft = b - 1
	bp = Fn1814(m)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		B = i
		C = Q
		D = j
		E = k
		F = l
		G = n
		H = o
		I = 2
		goto a
	}
	q = bp
	goto r
s:
	ac = 0
	x = q + 8
	ad = ac
	ae = ac
	R = q + 16
	goto t
v:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag&8192 == 0 {
		goto N
	}
	if uint32(int32(uint32(ag)>>15)&127) <= uint32(r) {
		A = i
		goto b
	}
	ah = x
O:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+y)))
	z = bv
	goto w
N:
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if bt <= r {
		A = i
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	ah = bu
	goto O
x:
	m.StepsLeft = b - 1
	bx = Fn5057(m, z)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = i
		C = x
		D = z
		E = r
		F = q
		G = y
		H = R
		I = 3
		goto a
	}
	ai = bx
	goto y
z:
	af = ai
	r = r + 1
	y = y + 4
	goto u
A:
	m.StepsLeft = b
	return A
}
func Fn1930(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ap, aq, ar, as, at, E, au, av, d, F, aw, ax, ay, az, aA int32
	var aB, aC, G, aD, aE, k, H, l, I, J, g, c, K, r, L, N int32
	var O, aF, s, aG, n, aH, o, aI, P, p, aJ, t, e, Q, R, S int32
	var T, u, U, V, W, v, X, Y, aK, h, Z, aa, w, x, ab, i int32
	var j, ac, ad, ae, y, z, A, af, ag, ah, ai, q, aj, ak, al, f int32
	var am, aL, B, C, aM, an, aN, aO, aP, aQ, aR, aS, aT, aU, ao, aV int32
	var aW, aX int32
	D = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	F = D
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	G = D
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	B = d
	C = F
l:
	aM = m.G1
	an = 0
	if base.B2i32(aM == an)|base.B2i32(G == an) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = au
	F = av
	goto h
p:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = C
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	m.StepsLeft = b
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto j
k:
	aE = m.G0
	k = aE - 16
	m.G0 = k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch H - 97 {
	case 0:
		goto q
	default:
	case 17:
		l = 1
		goto f
	case 22:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	B = aL
	C = k
	goto l
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if I == 0 {
		f = l
		goto a
	}
	J = d + 2
	g = l
	c = J
	K = I
	r = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K & 255
	switch L - 98 {
	case 0:
		q = 4
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21:
		goto b
	case 18:
		goto t
	case 22:
		goto u
	default:
	}
	switch L - 43 {
	case 0:
		goto v
	default:
		goto b
	case 15:
		goto w
	}
q:
	l = 194
	goto f
r:
	l = 2178
	goto f
a:
	am = 4100
	if f&am == am {
		goto b
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return f
x:
	f = ak
	goto a
c:
	aj = 1
	ak = g | q
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		g = ak
		c = c + aj
		K = al
		r = r + aj
		goto s
	}
	goto x
t:
	q = 4096
	goto c
w:
	N = 58
	m.StepsLeft = b - 1
	O = Fn6040(m, c, N)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aF == N {
		goto y
	}
	s = 0
z:
	if s != 0 {
		goto A
	}
	if c&3 == 0 {
		e = c
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG == 0 {
		goto B
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aH == 0 {
		h = n
		goto e
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aI == 0 {
		h = o
		goto e
	}
	P = 3
	p = c + P
	if p&P == 0 {
		e = p
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aJ == 0 {
		h = p
		goto e
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto e
	}
	e = t
d:
	Q = e - 5
	R = e - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	T = Q + S
	u = R + S
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = u
		goto C
	}
	W = T
	v = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = W + X
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aK != 0 {
		W = Y
		v = v + X
		goto D
	}
	h = Y
e:
	Z = h - c
E:
	aa = Z
F:
	if aa < 5 {
		f = g
		goto a
	}
	w = c
	x = 17111902
	ab = 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if j != 0 {
		goto H
	}
	ac = 0
I:
	if ac == 0 {
		goto J
	}
	if uint32((i-65)&255) < 26 {
		goto K
	}
	y = i
L:
	if uint32((j-65)&255) < 26 {
		goto M
	}
	z = j
N:
	if y == z&255 {
		goto O
	}
	if base.I32_extend8_s(z) < base.I32_extend8_s(y) {
		goto P
	}
	ag = -1
Q:
	ah = ag
R:
	ai = ah
S:
	if ai != 0 {
		f = g
		goto a
	}
	f = g | 1048576
	goto a
u:
	if base.B2i32(H == 119) == 0 {
		goto b
	}
	q = 1024
	goto c
v:
	q = 3
	goto c
y:
	s = O
	goto z
A:
	aa = s - r
	goto F
B:
	Z = 0
	goto E
H:
	ac = i
	goto I
J:
	if j&255 != 0 {
		goto T
	}
	ad = 0
U:
	if i != 0 {
		goto V
	}
	ae = ad
W:
	ai = ae
	goto S
T:
	ad = -1
	goto U
V:
	ae = 1
	goto W
K:
	y = i | 32
	goto L
M:
	z = j | 32
	goto N
O:
	A = 1
	af = ab - A
	if af == 0 {
		ah = 0
		goto R
	}
	w = w + A
	x = x + A
	ab = af
	goto G
P:
	ag = 1
	goto Q
m:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16801814, C)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto p
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aZ, a0, a1, a2, a3, a4, a5, c, a6, a7, a8, a9, ba, bb, bc int32
	var g, bd, H, be, I, ae, af, ag, bf, bg, ah, l, bh, bi, bj, bk int32
	var bl, n, bm, bn, bo, bp, bq, d, ai, aj, J, K, br, bs, bt, bu int32
	var bv, bw, bx, r, by, ak, s, t, bz, al, bA, am, bB, bC, f, bD int32
	var u, L, v, w, bE, an, ao, x, y, bF, ap, bG, bH, aq, bI, ar int32
	var N, bJ, bK, as, bL, at, au, O, P, bM, bN, bO, bP, av, h, bQ int32
	var Q, R, S, T, U, bR, bS, bT, bU, bV, bW, o, bX, bY, bZ, b0 int32
	var b1, p, b2, z, aw, A, b3, V, b4, b5, b6, b7, b8, W, b9, ca int32
	var cb, q, ax, ay, cc, cd, ce, cf, cg, ch, ci, X, cj, ck, cl, B int32
	var Y, cm, az, cn, co, e, cp, cq, cr, aA, cs, ct, aB, aC, Z, aD int32
	var cu, aE, aF, aG, aH, cv, cw, cx, cy, cz, cA, aa, cB, cC, cD, aI int32
	var aJ, cE, ab, cF, i, cG, cH, cI, aK, cJ, cK, C, cL, cM, cN, ac int32
	var cO, D, cP, cQ, cR, cS, cT, cU, cV, aL, cW, cX, cY, cZ, c0, c1 int32
	var c2, aM, c3, aN, aO, aP, aQ, c4, aR, aS, E, F, c5, c6, c7, aT int32
	var c8, c9, aU, da, db, aV, aW, dc, dd, de, df, dg, dh, di, aX, dj int32
	var dk, dl, dm, dn, do, dp, dq, ad, dr, ds, dt, j, k, du, dv, dw int32
	var dx, dy, aY, dz, dA, dB, dC, dD int32
	_ = dc
	G = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	c = l0
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	g = G
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	H = base.B2i32(c == 0)
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	af = H
	ag = G
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
s:
	bg = m.G1
	ah = 0
	if base.B2i32(bg == ah)|base.B2i32(g == ah) != 0 {
		goto t
	}
d:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	A = c
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ab = A
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	i = ab
c:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	aK = i
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	C = aK
E:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	ac = C
I:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	ad = ac
M:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c = a5
	goto k
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = k
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + aY
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + aY
	m.StepsLeft = b
	return 0
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto m
n:
	H = G
	goto o
p:
	if H != 0 {
		i = c
		goto c
	}
	if c&3 != 0 {
		i = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = I & 31
	if ae == 27 {
		i = c
		goto c
	}
	if I&2048 != 0 {
		i = c
		goto c
	}
	af = I
	ag = base.B2i32(ae != 5)
	goto q
r:
	if ag != 0 {
		goto d
	}
	if af&49152 == 0 {
		goto d
	}
	goto s
t:
	l = 0
	bh = m.G1
	if bh == 2 {
		goto Q
	}
	d = c
	ai = l
	aj = l
	J = l
	K = l
R:
	br = m.G1
	if br == 2 {
		goto S
	}
	r = l
T:
	by = m.G1
	if by == 0 {
		goto U
	}
	s = ai
	t = aj
V:
	bz = m.G1
	if t != 0 {
		goto W
	}
	al = 1
X:
	if al == 0 {
		h = s
		goto b
	}
	bA = m.G1
	am = 0
	if base.B2i32(bA == am)|base.B2i32(r == am) != 0 {
		goto Y
	}
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	u = s
	L = t
	v = J
	w = K
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	x = u
	y = L
ad:
	bF = m.G1
	if y != 0 {
		goto ae
	}
	ap = 1
af:
	if ap != 0 {
		goto ag
	}
	N = x
ah:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	at = N
	au = y
aj:
	O = at
	P = au
ak:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(r == 2) != 0 {
		goto al
	}
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
	av = O
ao:
	h = av
b:
	bQ = m.G1
	if bQ == 0 {
		goto ap
	}
g:
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = 0
		goto a
	}
	goto d
Q:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = bm
	ai = bq
	aj = bn
	J = bp
	K = bo
	goto R
e:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	goto g
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	r = bx
	goto T
U:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ak
	t = base.B2i32(ak&1074321408 == 0)
	goto V
W:
	al = bz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		Q = s
		R = t
		S = J
		T = K
		U = 0
		goto e
	}
	goto Z
aa:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		h = f
		goto b
	}
	if f&1073745920 == 0 {
		h = f
		goto b
	}
	if d == 0 {
		h = f
		goto b
	}
	if d&3 != 0 {
		h = f
		goto b
	}
	if f&31 == 27 {
		h = f
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = f
	L = 1
	v = base.B2i32(uint32(f&532676608) < 12582912)
	w = bD
	goto ab
ac:
	if v != 0 {
		O = u
		P = L
		goto ak
	}
	an = 127
	ao = int32(uint32(u)>>22) & an
	x = ao
	y = base.B2i32(ao != an)
	goto ad
ae:
	ap = bF
	goto af
ag:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 1) != 0 {
		goto aq
	}
	ar = x
ar:
	N = ar
	goto ah
aq:
	m.StepsLeft = b - 1
	bH = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bI = m.G1
	if bI == aq {
		Q = x
		R = y
		S = v
		T = w
		U = aq
		goto e
	}
	ar = bH
	goto ar
ai:
	m.StepsLeft = b - 1
	bK = Fn611(m, N)
	a = m.M
	b = m.StepsLeft
	as = bK + 12
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	at = as
	au = bL
	goto aj
al:
	m.StepsLeft = b - 1
	Fn3975(m, d, w, 0, P)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Q = O
		R = P
		S = v
		T = w
		U = 2
		goto e
	}
	goto am
an:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bP
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -3145729
	goto g
u:
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == 0 {
		aK = p
		goto C
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b2 < 0 {
		ac = p
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if z == 0 {
		goto as
	}
	if 0 <= z+1073741824 {
		goto at
	}
	A = z
	goto v
as:
	m.StepsLeft = b
	return 2
at:
	aw = 1
	m.StepsLeft = b
	return z<<(uint(aw)%32) | aw
w:
	V = 0
	b4 = m.G1
	if b4 == 2 {
		goto au
	}
	q = A
	ax = V
	ay = V
av:
	cc = m.G1
	if cc == 2 {
		goto aw
	}
	X = V
ax:
	cj = m.G1
	if cj == 0 {
		goto ay
	}
	B = ax
	Y = ay
az:
	cm = m.G1
	az = 0
	if base.B2i32(cm == az)|base.B2i32(X == az) != 0 {
		goto aA
	}
	e = B
aB:
	cp = m.G1
	if cp == 0 {
		goto aC
	}
aD:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
aF:
	ct = m.G1
	if ct == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = 1
	cE = m.G1
	if cE == aJ {
		j = A
		k = aJ
		goto a
	}
	ab = aI
	goto x
au:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	ca = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	q = b9
	ax = cb
	ay = ca
	goto av
i:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aH
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = q
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aI = 0
	goto h
aw:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	X = ci
	goto ax
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	cl = *(*int32)(unsafe.Add(a, _consts[12]))
	B = cl
	Y = ck
	goto az
aA:
	m.StepsLeft = b - 1
	cn = Fn1440(m, B, Y, 10, 20)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aG = B
		aH = 0
		goto i
	}
	e = cn
	goto aB
aC:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cq&-253953 | 57344
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cs = m.G1
	if cs == aA {
		aG = e
		aH = aA
		goto i
	}
	goto aF
aG:
	aB = q >> 31
	aC = aB ^ q - aB
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z&16384 != 0 {
		goto aH
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aC
	aE = Z
	aF = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aF
	if q < 0 {
		goto aJ
	}
aK:
	aI = e
	goto h
aH:
	aD = Z&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = aD
	aF = aC
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = aE & -8193
	goto aK
y:
	m.StepsLeft = b
	return ab
z:
	m.StepsLeft = b - 1
	Fn1119(m, i)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = i
		k = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cK = *(*int32)(unsafe.Add(a, _consts[54]))
	C = cK
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = C
		k = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	D = 0
	cP = m.G1
	if cP == 2 {
		goto aL
	}
	aL = D
aM:
	cW = m.G1
	if cW == 2 {
		goto aN
	}
	aM = D
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aS = D
	E = aL
	F = D
aQ:
	c5 = m.G1
	if c5 == 0 {
		goto aR
	}
aS:
	db = m.G1
	aV = 0
	if base.B2i32(db == aV)|base.B2i32(aM == aV) != 0 {
		goto aT
	}
f:
	do = m.G1
	if do == 1 {
		j = ac
		k = 4
		goto a
	}
	goto K
aL:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aL = cV
	goto aM
aU:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aX
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = E
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + aX
	goto f
aN:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aM = c2
	goto aO
aP:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+72)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ&8192 != 0 {
		goto aV
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	aR = c4
aW:
	aS = aR
	E = aO
	F = aN
	goto aQ
aV:
	aR = int32(uint32(aQ)>>15) & 127
	goto aW
aR:
	if aS == 0 {
		goto aX
	}
	aT = E + 52
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c9 = c8 & 191
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(c9)
	aU = F + 16
	da = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = da | 2
aY:
	goto aS
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	c7 = *(*int32)(unsafe.Add(a, uint32(F+20)))
	if c6&(c7^-1) != 0 {
		goto aY
	}
	goto f
aT:
	aW = 1
	m.StepsLeft = b - 1
	dc = Fn4380(m, E, aW)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aW {
		goto aU
	}
	goto f
L:
	dq = *(*int32)(unsafe.Add(a, _consts[54]))
	ad = dq
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, ad, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		j = ad
		k = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2078(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ah, ai, aj, ak, al, n, am, an, ao, ap, d, B, o, h, aq int32
	var ar, as, at, au, av, aw, i, ax, N, ay, az, C, aA, p, aB, aC int32
	var O, aD, j, c, aE, aF, aG, aH, P, aI, aJ, Q, aK, aL, aM, q int32
	var r, aN, k, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ int32
	var s, D, E, F, G, R, S, a0, a1, a2, a3, a4, a5, a6, T, a7 int32
	var U, a8, a9, V, H, I, J, ba, W, bb, bc, X, bd, be, bf, bg int32
	var bh, bi, bj, f, bk, bl, bm, Y, Z, bn, K, bo, g, t, bp, bq int32
	var br, u, bs, bt, bu, bv, bw, aa, ab, bx, ac, ad, ae, af, ag, by int32
	var bz, L, bA, bB, bC, v, w, x, y, z, bD, bE, bF, bG, bH, bI int32
	var A, bJ, bK, bL int32
	_ = bt
	l = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	d = l0
	B = l
	o = l
	h = l
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	i = l
h:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(i == N) != 0 {
		goto i
	}
	C = B
j:
	aA = m.G1
	if aA != 0 {
		goto k
	}
	p = base.B2i32(C == 0)
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	j = p
	c = o
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	q = d
	r = j
p:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	K = q
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	g = K
	t = r
b:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	u = h
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ad = g
	ae = t
	af = c
	ag = u
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	L = ad
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = am
	B = ap
	o = an
	h = ao
	goto f
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = z
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	m.StepsLeft = b
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	i = aw
	goto h
i:
	m.StepsLeft = b - 1
	ay = Fn1958(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		v = d
		w = B
		x = o
		y = h
		z = 0
		goto a
	}
	C = ay
	goto j
k:
	p = C
	goto l
m:
	if p != 0 {
		ad = d
		ae = p
		af = o
		ag = h
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	O = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[55]))
	j = base.B2i32(O != aD)
	c = O
	goto n
o:
	if j != 0 {
		g = d
		t = j
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 == 11 {
		g = d
		t = j
		goto b
	}
c:
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	m.StepsLeft = b - 1
	P = Fn4907(m, aH)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto E
	}
	Q = 0
F:
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aM = Fn4895(m, aL)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(aM != 0)
	r = Q
	goto p
E:
	aI = *(*int32)(unsafe.Add(a, uint32(P+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	Q = aJ
	goto F
q:
	k = 0
	aO = m.G1
	if aO == 2 {
		goto G
	}
	s = c
	D = r
	E = k
	F = k
	G = q
	R = k
	S = k
H:
	a0 = m.G1
	if a0 == 2 {
		goto I
	}
	T = k
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	H = G
	I = R
	J = S
L:
	ba = m.G1
	W = 0
	if base.B2i32(ba == W)|base.B2i32(T == W) != 0 {
		goto M
	}
	X = s
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	bn = m.G1
	if bn == Z {
		v = q
		w = r
		x = c
		y = h
		z = Z
		goto a
	}
	K = Y
	goto r
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	s = aT
	D = aU
	E = aV
	F = aW
	G = aX
	R = aZ
	S = aY
	goto H
P:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 28
	Y = 0
	goto d
I:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	T = a6
	goto J
K:
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	a8 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	if G != 0 {
		goto Q
	}
	V = 0
R:
	H = V
	I = a9
	J = U
	goto L
Q:
	V = 3
	goto R
M:
	m.StepsLeft = b - 1
	bb = Fn5048(m, J, s, D, E, F, H, I)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto P
	}
	X = bb
	goto N
O:
	Y = X
	goto d
s:
	m.StepsLeft = b
	return K
t:
	bq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	u = br
	goto u
v:
	m.StepsLeft = b - 1
	bt = Fn2024(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = g
		w = t
		x = c
		y = u
		z = 2
		goto a
	}
	goto w
x:
	bw = *(*int32)(unsafe.Add(a, _consts[56]))
	if g != bw {
		goto S
	}
T:
	m.StepsLeft = b
	return 1
S:
	aa = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ab = aa + 12
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bx - u
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = ac
	goto T
z:
	bz = *(*int32)(unsafe.Add(a, _consts[11]))
	L = bz
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, L, 16853669, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		v = L
		w = ae
		x = af
		y = ag
		z = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ay, az, aA, aB, aC, o, aD, aE, aF, aG, aH, d, ad, ae, Q int32
	var R, aI, aJ, aK, aL, aM, aN, aO, p, aP, aQ, af, aR, aS, S, q int32
	var u, aT, aU, aV, aW, aX, v, h, i, aY, ag, T, aZ, a0, a1, a2 int32
	var a3, j, a4, a5, a6, a7, a8, a9, U, w, V, x, g, ah, ba, bb int32
	var bc, bd, be, bf, bg, r, bh, bi, ai, e, bj, aj, bk, bl, k, bm int32
	var y, bn, ak, al, bo, bp, am, bq, an, ao, z, br, bs, A, bt, bu int32
	var bv, W, bw, bx, by, B, C, D, E, bz, bA, bB, bC, bD, bE, l int32
	var bF, bG, bH, ap, bI, c, bJ, aq, ar, as, X, Y, bK, bL, at, bM int32
	var Z, bN, f, aa, ab, F, G, bO, au, bP, bQ, bR, s, H, bS, av int32
	var bT, bU, bV, ac, bW, I, bX, aw, bY, bZ, ax, b0, J, K, L, N int32
	var O, P, b1, b2, b3, b4, b5, b6, t, b7, b8, b9 int32
	n = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	d = l0
	ad = n
	ae = n
	Q = n
	R = n
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	p = n
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	q = ad
	u = ae
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	v = u
	h = Q
	i = R
l:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(p == ag) != 0 {
		goto m
	}
	c = q
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	X = d
	Y = v
p:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	Z = X
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	f = Z
	aa = c
	ab = Y
	F = h
	G = i
c:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	s = aa
	H = ab
u:
	bS = m.G1
	if H != 0 {
		goto v
	}
	av = 1
w:
	if av != 0 {
		goto x
	}
	I = f
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 3) != 0 {
		goto z
	}
	ax = I
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aD
	ad = aH
	ae = aE
	Q = aF
	R = aG
	goto f
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = P
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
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
	p = aO
	goto h
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	af = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(af+140)))
	if aR != 0 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(af+136)))
	S = aS
D:
	q = S
	u = base.B2i32(S == 2)
	goto j
C:
	S = 2
	goto D
k:
	if u != 0 {
		f = d
		aa = q
		ab = u
		F = Q
		G = R
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	v = aX
	h = aU
	i = aV
	goto l
m:
	T = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	U = q
	w = v
	V = h
	x = i
	g = T
	ah = T
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	r = T
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	e = ah
J:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(r == aj) != 0 {
		goto K
	}
	k = x
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	y = w
N:
	bn = m.G1
	if bn|y == 0 {
		goto O
	}
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(r == 1) != 0 {
		goto P
	}
	an = g
Q:
	ao = y
	z = an
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	A = ao
T:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(r == 2) != 0 {
		goto U
	}
	W = z
V:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(r == 3) != 0 {
		goto W
	}
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		J = d
		K = q
		L = v
		N = h
		O = i
		P = 0
		goto a
	}
	c = ap
	goto n
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = a4
	w = a9
	V = a5
	x = a6
	g = a7
	ah = a8
	goto F
b:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = E
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	ap = 0
	goto d
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	r = bg
	goto H
I:
	bi = m.G0
	ai = bi - 16
	m.G0 = ai
	e = ai
	goto J
K:
	m.StepsLeft = b - 1
	bk = Fn2179(m, V, x, 32)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		B = w
		C = x
		D = g
		E = 0
		goto b
	}
	k = bk
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	y = base.B2i32(1073741823 < uint32(g))
	goto N
O:
	ak = 1
	al = g << (uint(ak) % 32)
	ao = al
	z = al | ak
	goto R
P:
	m.StepsLeft = b - 1
	bp = Fn359(m, g)
	a = m.M
	b = m.StepsLeft
	am = 1
	bq = m.G1
	if bq == am {
		B = y
		C = k
		D = g
		E = am
		goto b
	}
	an = bp
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bs = *(*int32)(unsafe.Add(a, _consts[57]))
	A = bs
	goto T
U:
	m.StepsLeft = b - 1
	bu = Fn5042(m, U, A, 4, e)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		B = A
		C = k
		D = z
		E = 2
		goto b
	}
	W = bu
	goto V
W:
	m.StepsLeft = b - 1
	Fn2188(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		B = A
		C = k
		D = W
		E = 3
		goto b
	}
	goto X
Y:
	m.G0 = e + 16
	ap = W
	goto d
o:
	aq = base.B2i32(c == 10)
	if c == 10 {
		f = d
		aa = c
		ab = aq
		F = h
		G = i
		goto c
	}
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as != ar {
		X = as
		Y = aq
		goto p
	}
	if !(c < 0) {
		m.StepsLeft = b
		return int32(uint32(c) >> 1)
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0 - c>>1
	m.StepsLeft = b
	return -1
q:
	m.StepsLeft = b - 1
	bL = Fn2680(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bM = m.G1
	if bM == at {
		J = X
		K = c
		L = Y
		N = h
		O = i
		P = at
		goto a
	}
	Z = bL
	goto r
s:
	m.StepsLeft = b
	return Z
t:
	au = 8
	bP = *(*int32)(unsafe.Add(a, uint32(f+au)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+au)))
	s = bR
	H = base.B2i32(bP == 0)
	goto u
v:
	av = bS
	goto w
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(p == 2) != 0 {
		goto Z
	}
	ac = f
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	I = ac
	goto y
Z:
	m.StepsLeft = b - 1
	bU = Fn4423(m, 1209, f, s, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		J = f
		K = s
		L = H
		N = F
		O = G
		P = 2
		goto a
	}
	ac = bU
	goto aa
ab:
	m.StepsLeft = b
	return ac
z:
	aw = 1
	m.StepsLeft = b - 1
	bY = Fn4423(m, 1209, I, s, aw)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == aw {
		J = I
		K = s
		L = H
		N = F
		O = G
		P = 3
		goto a
	}
	ax = bY
	goto A
B:
	m.StepsLeft = b
	return ax
}
func Fn2128(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, g, C, D, E, F, G, H, I, i int32
	var J, K, c, L, j, N, O, P, Q, R, S, T, d, U, V, W int32
	var X, Y, Z, aa, ab, k, ac, ad, ae, af, ag, ah, ai, e, aj, ak int32
	var al, am, an, ao, ap, aq, l, ar, as, n, at, au, av, aw, ax, ay int32
	var o, az, aA, aB, aC, aD, p, aE, f, aF, q, r, aG, aH, aI, aJ int32
	var aK, s, aL, aM, aN, aO, aP, h, aQ, t, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ, a0, a1 int32
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	i = 0
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	c = g
h:
	L = m.G1
	j = 0
	if base.B2i32(L == j)|base.B2i32(i == j) != 0 {
		goto i
	}
	t = c
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
l:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + u
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + u
	m.StepsLeft = b
	return 0
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = K
	goto h
i:
	N = m.G1
	if N == 2 {
		goto m
	}
	d = c
n:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto o
	}
	k = 0
p:
	if base.B2i32(U == 0)|base.B2i32(k == 0) != 0 {
		goto q
	}
	f = d
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = m.G1
	if aQ == 1 {
		goto l
	}
	t = h
	goto j
m:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto n
t:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + s
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + s
	h = 0
	goto a
o:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto p
q:
	ac = m.G1
	if ac == 2 {
		goto u
	}
	e = d
v:
	aj = m.G1
	ak = m.G1
	if ak == 2 {
		goto w
	}
	l = 0
x:
	if base.B2i32(aj == 0)|base.B2i32(l == 0) != 0 {
		goto y
	}
	n = e
z:
	at = m.G1
	if at == 0 {
		p = n & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = m.G1
	if aE == 1 {
		goto t
	}
	f = p
	goto r
u:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto v
A:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + o
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + o
	p = 0
	goto b
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto x
y:
	m.StepsLeft = b - 1
	ar = m.Wasi_snapshot_preview1.Fd_sync(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto A
	}
	n = ar
	goto z
s:
	q = 0
	if f == q {
		h = q
		goto a
	}
	if f == 76 {
		goto B
	}
	r = f
C:
	*(*int32)(unsafe.Add(a, _consts[50])) = r
	h = -1
	goto a
B:
	r = 28
	goto C
k:
	m.StepsLeft = b
	return t
}
func Fn2129(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, g, C, D, E, F, G, H, I, i int32
	var J, K, c, L, j, N, O, P, Q, R, S, T, d, U, V, W int32
	var X, Y, Z, aa, ab, k, ac, ad, ae, af, ag, ah, ai, e, aj, ak int32
	var al, am, an, ao, ap, aq, l, ar, as, n, at, au, av, aw, ax, ay int32
	var o, az, aA, aB, aC, aD, p, aE, f, aF, q, r, aG, aH, aI, aJ int32
	var aK, s, aL, aM, aN, aO, aP, h, aQ, t, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ, a0, a1 int32
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	i = 0
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	c = g
h:
	L = m.G1
	j = 0
	if base.B2i32(L == j)|base.B2i32(i == j) != 0 {
		goto i
	}
	t = c
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
l:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + u
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + u
	m.StepsLeft = b
	return 0
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = K
	goto h
i:
	N = m.G1
	if N == 2 {
		goto m
	}
	d = c
n:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto o
	}
	k = 0
p:
	if base.B2i32(U == 0)|base.B2i32(k == 0) != 0 {
		goto q
	}
	f = d
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = m.G1
	if aQ == 1 {
		goto l
	}
	t = h
	goto j
m:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto n
t:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + s
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + s
	h = 0
	goto a
o:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto p
q:
	ac = m.G1
	if ac == 2 {
		goto u
	}
	e = d
v:
	aj = m.G1
	ak = m.G1
	if ak == 2 {
		goto w
	}
	l = 0
x:
	if base.B2i32(aj == 0)|base.B2i32(l == 0) != 0 {
		goto y
	}
	n = e
z:
	at = m.G1
	if at == 0 {
		p = n & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = m.G1
	if aE == 1 {
		goto t
	}
	f = p
	goto r
u:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto v
A:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + o
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + o
	p = 0
	goto b
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto x
y:
	m.StepsLeft = b - 1
	ar = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto A
	}
	n = ar
	goto z
s:
	q = 0
	if f == q {
		h = q
		goto a
	}
	if f == 76 {
		goto B
	}
	r = f
C:
	*(*int32)(unsafe.Add(a, _consts[50])) = r
	h = -1
	goto a
B:
	r = 8
	goto C
k:
	m.StepsLeft = b
	return t
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bh, bi, bj, bk, bl, k, bm, bn, bo, bp, bq, br, A, e, o int32
	var ag, ah, B, bs, bt, bu, bv, bw, bx, by, p, bz, aE, ai, bA, bB int32
	var bC, bD, bE, C, bF, bG, bH, bI, i, c, h, aF, bJ, bK, bL, bM int32
	var bN, bO, bP, q, bQ, aG, aH, r, bR, aj, s, bS, aI, aJ, bT, bU int32
	var t, bV, bW, u, v, bX, aK, bY, aL, bZ, D, b0, E, b1, aM, b2 int32
	var b3, ak, b4, aN, aO, al, aP, b5, aQ, aR, aS, aT, b6, b7, am, b8 int32
	var b9, ca, F, G, H, I, J, cb, cc, cd, ce, cf, cg, K, ch, ci int32
	var cj, an, ck, g, cl, aU, cm, aV, cn, ao, l, ap, co, cp, aW, cq int32
	var L, cr, cs, aX, N, aY, O, P, aZ, Q, R, aq, ct, a0, cu, w int32
	var cv, cw, cx, cy, cz, x, cA, cB, cC, cD, cE, d, a1, a2, ar, as int32
	var cF, cG, cH, cI, cJ, cK, cL, S, cM, a3, T, U, cN, a4, cO, a5 int32
	var cP, cQ, f, cR, V, at, W, X, cS, a6, a7, Y, Z, cT, a8, cU int32
	var cV, a9, cW, ba, au, cX, cY, bb, cZ, bc, bd, av, aw, c0, c1, c2 int32
	var c3, be, j, c4, ax, ay, az, aA, aB, c5, c6, c7, c8, c9, da, y int32
	var db, dc, dd, de, df, bf, dg, dh, di, bg, aC, aD, dj, dk, dl, aa int32
	var ab, ac, ad, ae, af, dm, dn, do, dp, dq, dr, n, ds, dt, du int32
	z = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	A = l0
	e = l1
	o = l2
	ag = z
	ah = z
	B = z
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	p = z
l:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(p == aE) != 0 {
		goto m
	}
	g = A
n:
	cl = m.G1
	if cl == 0 {
		goto o
	}
	l = ag
	ap = ah
p:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	L = B
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	Q = o
	R = l
	aq = ap
t:
	ct = m.G1
	if R != 0 {
		goto u
	}
	a0 = 1
v:
	if a0 != 0 {
		goto w
	}
x:
	df = m.G1
	if df == 0 {
		goto y
	}
	aC = R
	aD = aq
z:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(p == 3) != 0 {
		goto A
	}
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = bm
	e = br
	o = bn
	ag = bo
	ah = bp
	B = bq
	goto j
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = af
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	p = by
	goto l
m:
	ai = 0
	bA = m.G1
	if bA == 2 {
		goto D
	}
	i = A
	c = 16
	h = 17112008
	aF = ai
E:
	bJ = m.G1
	if bJ == 2 {
		goto F
	}
	q = ai
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	aH = ai
	r = aF
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	s = r
K:
	bS = m.G1
	aI = 0
	if base.B2i32(bS == aI)|base.B2i32(q == aI) != 0 {
		goto L
	}
	t = h
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	u = t
	v = s
g:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
	D = u
P:
	b0 = m.G1
	if b0 != 0 {
		goto Q
	}
	E = D + 16
R:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	ak = c
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	aN = E
	aO = ak
	al = D
	aP = v
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	aQ = aN
	aR = aO
	aS = al
	aT = aP
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	am = aQ
aa:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(q == 3) != 0 {
		goto ab
	}
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ck = m.G1
	if ck == 1 {
		aa = A
		ab = o
		ac = ag
		ad = ah
		ae = B
		af = 0
		goto b
	}
	g = an
	goto n
D:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = bF
	c = bG
	h = bH
	aF = bI
	goto E
c:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = J
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	an = 0
	goto d
F:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	q = bP
	goto G
H:
	aG = *(*int32)(unsafe.Add(a, uint32(h+32)))
	aH = base.B2i32(aG&2 == 0)
	r = aG
	goto I
J:
	if aH != 0 {
		u = h
		v = r
		goto g
	}
	if r&1 == 0 {
		aQ = i
		aR = c
		aS = h
		aT = r
		goto Y
	}
	aj = c + 16
	if 320 < uint32(aj) {
		u = h
		v = aj
		goto g
	}
	s = aj
	goto K
L:
	aJ = 0
	m.StepsLeft = b - 1
	bT = Fn1446(m, i, 2, aJ, h, s)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		F = i
		G = c
		H = h
		I = s
		J = aJ
		goto c
	}
	t = bT
	goto M
N:
	bW = base.B2i32(c == 0)
	if c == 0 {
		aN = bW
		aO = c
		al = t
		aP = s
		goto W
	}
	base.MemoryFill(m, t+16, int32(0), c)
	an = t
	goto d
O:
	aK = 0
	m.StepsLeft = b - 1
	bY = Fn1446(m, i, aK, aK, u, 20)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bZ = m.G1
	if bZ == aL {
		F = i
		G = c
		H = u
		I = v
		J = aL
		goto c
	}
	D = bY
	goto P
Q:
	E = i
	goto R
S:
	aM = 1
	m.StepsLeft = b - 1
	b2 = Fn1441(m, aM, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aM {
		F = E
		G = c
		H = D
		I = v
		J = 2
		goto c
	}
	ak = b2
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	goto V
X:
	an = al
	goto d
Z:
	b7 = *(*int32)(unsafe.Add(a, _consts[14]))
	am = b7
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, am, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		F = am
		G = aR
		H = aS
		I = aT
		J = 3
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aU = g + 16
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	aV = cm & 2
	if aV == 0 {
		goto ae
	}
	ao = aU
af:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = 2
	l = 129
	ap = aV
	goto p
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	ao = cn
	goto af
q:
	m.StepsLeft = b - 1
	cp = Fn1043(m, g, 17112008)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cq = m.G1
	if cq == aW {
		aa = g
		ab = o
		ac = l
		ad = ap
		ae = B
		af = aW
		goto b
	}
	L = cp
	goto r
s:
	cs = base.B2i32(e == 0)
	if e == 0 {
		O = l
		P = cs
		goto e
	}
	aX = e & 3
	if aX != 0 {
		O = l
		P = aX
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N&31 == 27 {
		O = l
		P = N
		goto e
	}
	if N&2048 != 0 {
		goto ag
	}
	aY = 1
ah:
	O = aY
	P = N
e:
	aZ = o | O
	Q = aZ
	R = aZ & 128
	aq = P
	goto t
ag:
	aY = 129
	goto ah
u:
	a0 = ct
	goto v
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 2) != 0 {
		goto ai
	}
aj:
	goto x
ai:
	w = 0
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	d = e
	a1 = w
	a2 = w
	ar = w
	as = w
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	S = w
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	T = a1
	U = a2
ap:
	cN = m.G1
	if U != 0 {
		goto aq
	}
	a4 = 1
ar:
	if a4 == 0 {
		j = T
		goto a
	}
	cO = m.G1
	a5 = 0
	if base.B2i32(cO == a5)|base.B2i32(S == a5) != 0 {
		goto as
	}
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	V = T
	at = U
	W = ar
	X = as
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	Y = V
	Z = at
ax:
	cT = m.G1
	if Z != 0 {
		goto ay
	}
	a8 = 1
az:
	if a8 != 0 {
		goto aA
	}
	au = Y
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	bc = au
	bd = Z
aD:
	av = bc
	aw = bd
aE:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(S == 2) != 0 {
		goto aF
	}
aG:
	c2 = m.G1
	if c2 == 0 {
		goto aH
	}
	be = av
aI:
	j = be
a:
	c4 = m.G1
	if c4 == 0 {
		goto aJ
	}
h:
	de = m.G1
	if de == 1 {
		aa = g
		ab = Q
		ac = R
		ad = aq
		ae = L
		af = 2
		goto b
	}
	goto aj
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = cA
	a1 = cE
	a2 = cB
	ar = cD
	as = cC
	goto al
f:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aB
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = az
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	goto h
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	S = cL
	goto an
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	T = a3
	U = base.B2i32(a3&1074321408 == 0)
	goto ap
aq:
	a4 = cN
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ax = T
		ay = U
		az = ar
		aA = as
		aB = 0
		goto f
	}
	goto at
au:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		j = f
		goto a
	}
	if f&1073745920 == 0 {
		j = f
		goto a
	}
	if d == 0 {
		j = f
		goto a
	}
	if d&3 != 0 {
		j = f
		goto a
	}
	if f&31 == 27 {
		j = f
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = f
	at = 1
	W = base.B2i32(uint32(f&532676608) < 12582912)
	X = cR
	goto av
aw:
	if W != 0 {
		av = V
		aw = at
		goto aE
	}
	a6 = 127
	a7 = int32(uint32(V)>>22) & a6
	Y = a7
	Z = base.B2i32(a7 != a6)
	goto ax
ay:
	a8 = cT
	goto az
aA:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(S == 1) != 0 {
		goto aK
	}
	ba = Y
aL:
	au = ba
	goto aB
aK:
	m.StepsLeft = b - 1
	cV = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cW = m.G1
	if cW == a9 {
		ax = Y
		ay = Z
		az = W
		aA = X
		aB = a9
		goto f
	}
	ba = cV
	goto aL
aC:
	m.StepsLeft = b - 1
	cY = Fn611(m, au)
	a = m.M
	b = m.StepsLeft
	bb = cY + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = bb
	bd = cZ
	goto aD
aF:
	m.StepsLeft = b - 1
	Fn3975(m, d, X, 0, aw)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ax = av
		ay = aw
		az = W
		aA = X
		aB = 2
		goto f
	}
	goto aG
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	be = c3
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = j & -3145729
	goto h
y:
	bf = e + 12
	dg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dh&32 != 0 {
		goto aM
	}
	bg = bf
aN:
	aC = bg
	aD = dg
	goto z
aM:
	di = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = di
	goto aN
A:
	m.StepsLeft = b - 1
	Fn2177(m, g, L, aC, aD, Q, e)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		aa = g
		ab = Q
		ac = aC
		ad = aD
		ae = L
		af = 3
		goto b
	}
	goto B
C:
	m.StepsLeft = b
	return g
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, e, aa, ab, ac, ad, ae, af, d, f, k, c int32
	var g, h, ag, ah, ai, aj, ak, al, am, l, an, o, ao, G, H, I int32
	var J, n, p, ap, K, q, aq, L, ar, as, r, at, s, au, i, av int32
	var aw, N, ax, t, ay, z, az, aA, u, aB, aC, aD, aE, aF, aG, O int32
	var aH, aI, v, A, aJ, aK, aL, aM, aN, aO, aP, B, aQ, P, aR, aS int32
	var C, aT, Q, aU, aV, R, S, aW, aX, aY, aZ, a0, a1, T, a2, a3 int32
	var a4, a5, a6, D, E, a7, a8, F, a9, ba, bb, w, x, y, bc, bd int32
	var be, bf, bg, bh, j, bi, bj, bk int32
	var U int64
	V = m.G1
	if V == 2 {
		goto g
	}
	d = l0
	f = l1
	k = l2
	c = l3
	g = l4
	h = l5
h:
	ag = m.G1
	if ag == 2 {
		goto i
	}
	l = 0
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	o = k
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	q = o
n:
	aq = m.G1
	L = 0
	if base.B2i32(aq == L)|base.B2i32(l == L) != 0 {
		goto o
	}
	r = q
p:
	at = m.G1
	if base.B2i32(at == 0)&base.B2i32(r == -1) != 0 {
		z = r
		goto q
	}
	s = r
r:
	au = m.G1
	if au|s == 0 {
		D = d
		E = s
		goto d
	}
	i = s
s:
	av = m.G1
	if av == 0 {
		goto t
	}
u:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	t = i
b:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	z = t
q:
	az = m.G1
	if az == 0 {
		goto y
	}
	u = d
z:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	D = u
	E = z
d:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	F = D
E:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
	m.StepsLeft = b
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = aa
	f = ab
	k = ac
	c = ad
	g = ae
	h = af
	goto h
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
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
	l = am
	goto j
k:
	if k != 0 {
		i = k
		goto s
	}
	if c == 0 {
		t = k
		goto b
	}
	o = base.B2i32(g&2 == 0)
	goto l
m:
	if o == 0 {
		goto I
	}
	if g&4 == 0 {
		D = d
		E = o
		goto d
	}
	if g&8 != 0 {
		goto J
	}
	K = 34
K:
	q = K
	goto n
I:
	G = 1
	H = 0
	if c == H {
		n = H
		goto e
	}
	U = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(G)
	I = base.I32_wrap_i64(U)
	if uint32(c|G) < 65536 {
		n = I
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != 0 {
		goto L
	}
	J = I
M:
	n = J
e:
	m.StepsLeft = b - 1
	p = Fn6052(m, n)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if ap&3 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, p, int32(0), n)
c:
	s = p
	goto r
L:
	J = -1
	goto M
J:
	K = 33
	goto K
o:
	m.StepsLeft = b - 1
	ar = Fn5864(m, c, 3, q, -1, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		w = d
		x = q
		y = 0
		goto a
	}
	r = ar
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f+12))) = h
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	*(*int32)(unsafe.Add(a, uint32(f+4))) = c
	if h == 0 {
		t = i
		goto b
	}
	if h&3 != 0 {
		t = i
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1499(m, d, h)
	a = m.M
	b = m.StepsLeft
	N = 1
	ax = m.G1
	if ax == N {
		w = d
		x = i
		y = N
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return
y:
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	u = aA
	goto z
A:
	aC = m.G1
	if aC == 2 {
		goto N
	}
	v = u
	A = 16813997
O:
	aJ = m.G1
	if aJ == 2 {
		goto P
	}
	B = 0
Q:
	aQ = m.G1
	P = 0
	if base.B2i32(aQ == P)|base.B2i32(B == P) != 0 {
		goto R
	}
	C = v
S:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
U:
	aV = m.G1
	if aV == 0 {
		goto V
	}
W:
	a5 = m.G1
	if a5 == 1 {
		w = u
		x = z
		y = 2
		goto a
	}
	goto B
N:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	v = aH
	A = aI
	goto O
f:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = S
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = A
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	goto W
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	B = aP
	goto Q
R:
	m.StepsLeft = b - 1
	aR = Fn1108(m, v, A)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		R = v
		S = 0
		goto f
	}
	C = aR
	goto S
T:
	m.StepsLeft = b - 1
	Fn1138(m, C)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aU = m.G1
	if aU == Q {
		R = C
		S = Q
		goto f
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a8 = *(*int32)(unsafe.Add(a, _consts[58]))
	F = a8
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16913930, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		w = F
		x = E
		y = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a9, ba, bb, bc, bd, h, be, bf, bg, bh, bi, bj, f, i, j int32
	var v, at, au, bk, bl, bm, bn, bo, bp, bq, o, br, av, bs, bt, bu int32
	var U, bv, bw, w, p, V, bx, aw, W, by, bz, bA, bB, bC, x, bD int32
	var bE, bF, bG, q, r, g, ax, bH, bI, bJ, bK, bL, bM, bN, y, bO int32
	var bP, ay, c, az, bQ, bR, bS, aA, bT, bU, bV, bW, s, bX, aB, X int32
	var bY, aC, bZ, b0, z, b1, b2, Y, b3, Z, b4, b5, aD, b6, aa, ab int32
	var ac, b7, b8, b9, ca, cb, cc, A, cd, ce, cf, aE, cg, e, ch, B int32
	var ci, cj, ck, cl, cm, C, cn, co, cp, cq, d, aF, aG, ad, cr, cs int32
	var ct, cu, cv, cw, cx, ae, cy, aH, D, af, cz, aI, aJ, E, ag, cA int32
	var aK, ah, cB, aL, cC, cD, ai, cE, aM, cF, cG, cH, cI, aN, F, aj int32
	var ak, cJ, cK, aO, cL, al, cM, cN, aP, cO, aQ, aR, aS, aT, cP, cQ int32
	var cR, cS, cT, cU, G, cV, cW, cX, aU, aV, cY, aW, cZ, c0, c1, c2 int32
	var am, c3, aX, aY, c4, aZ, c5, an, c6, a0, c7, c8, t, u, k, c9 int32
	var da, db, dc, dd, de, df, dg, a1, dh, a2, H, di, dj, I, ao, J int32
	var K, dk, L, ap, dl, a3, dm, dn, do, dp, dq, dr, ds, aq, dt, ar int32
	var du, dv, l, a4, dw, a5, dx, a6, as, dy, dz, dA, a7, a8, dB, N int32
	var O, P, Q, R, S, dC, dD, dE, dF, dG, dH, n, dI, dJ, dK int32
	_, _ = bT, dk
	T = 0
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	f = l0
	i = l1
	j = l2
	v = l3
	at = T
	au = T
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	o = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	w = v
	p = at
	V = au
q:
	bx = m.G1
	aw = 0
	if base.B2i32(bx == aw)|base.B2i32(o == aw) != 0 {
		goto r
	}
	e = w
s:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	aW = p
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	am = aW
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	t = i
	u = j
	k = am
y:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	ar = u
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	as = f
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	a7 = e
E:
	a8 = a7
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = be
	i = bj
	j = bf
	v = bg
	at = bh
	au = bi
	goto m
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = S
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = V
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return 0
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = bq
	goto o
p:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	if av&8 != 0 {
		goto H
	}
	if av&4 != 0 {
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i+48)))
	U = bu
e:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	bw = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = bw
	p = U
	V = bv
	goto q
H:
	bs = *(*int32)(unsafe.Add(a, _consts[37]))
	U = bs
	goto e
I:
	bt = *(*int32)(unsafe.Add(a, _consts[59]))
	U = bt
	goto e
r:
	W = 0
	by = m.G1
	if by == 2 {
		goto J
	}
	q = V
	r = w
	g = p
	ax = W
K:
	bH = m.G1
	if bH == 2 {
		goto L
	}
	y = W
M:
	bO = m.G1
	if bO == 0 {
		goto N
	}
	c = ax
	az = W
O:
	bQ = m.G1
	if bQ == 0 {
		goto P
	}
Q:
	bS = m.G1
	aA = 0
	if base.B2i32(bS == aA)|base.B2i32(y == aA) != 0 {
		goto R
	}
b:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	s = g
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	X = q
V:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(y == 1) != 0 {
		goto W
	}
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	z = X
f:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	Y = z
aa:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(y == 2) != 0 {
		goto ab
	}
	aD = s
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		N = f
		O = i
		P = j
		Q = w
		R = p
		S = 0
		goto a
	}
	e = aE
	goto s
J:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = bD
	r = bE
	g = bF
	ax = bG
	goto K
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aE = 0
	goto g
L:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	y = bN
	goto M
N:
	bP = m.G0
	ay = bP - 32
	m.G0 = ay
	c = ay
	az = base.B2i32(g == 0)
	goto O
P:
	if az != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bR != 0 {
		goto b
	}
	goto Q
R:
	m.StepsLeft = b - 1
	bT = Fn603(m, g)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aa = q
		ab = g
		ac = 0
		goto c
	}
	goto b
S:
	m.StepsLeft = b - 1
	bW = Fn600(m, g)
	a = m.M
	b = m.StepsLeft
	s = bW
	goto T
U:
	if q != 0 {
		z = q
		goto f
	}
	aB = 16938476
	if r == 0 {
		z = aB
		goto f
	}
	X = aB
	goto V
W:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bZ = m.G1
	if bZ == aC {
		aa = X
		ab = s
		ac = aC
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	b2 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s<<22 | -1073733627
	Y = c + 12
	goto aa
ab:
	Z = 1
	m.StepsLeft = b - 1
	b4 = Fn3981(m, Y, Z, Z)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == Z {
		aa = Y
		ab = s
		ac = 2
		goto c
	}
	aD = b4
	goto ac
ad:
	m.G0 = c + 32
	aE = aD
	goto g
t:
	B = 0
	ci = m.G1
	if ci == 2 {
		goto ae
	}
	d = e
	aF = B
	aG = B
	ad = B
af:
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	ae = B
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	D = aF
	af = aG
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
	E = D
	ag = af
al:
	cA = m.G1
	if E != 0 {
		goto am
	}
	aK = 1
an:
	ah = 0
	cB = m.G1
	if base.B2i32(cB == ah)|base.B2i32(ae == ah) != 0 {
		goto ao
	}
	aL = ah
ap:
	if aL != 0 {
		goto aq
	}
	ai = ag
ar:
	cE = m.G1
	if cE == 0 {
		goto as
	}
	F = E
	aj = ai
	ak = ad
at:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
	al = F
av:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
ax:
	aP = al
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = 1
	cY = m.G1
	if cY == aV {
		N = f
		O = i
		P = j
		Q = e
		R = p
		S = aV
		goto a
	}
	aW = aU
	goto u
ae:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	co = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = cn
	aF = cq
	aG = co
	ad = cp
	goto af
i:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aT
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aS
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aU = 0
	goto h
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ae = cx
	goto ah
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aH & 3145728
	af = aH
	goto aj
ak:
	if D != 0 {
		aP = D
		goto ay
	}
	aI = 127
	aJ = int32(uint32(af)>>22) & aI
	E = base.B2i32(aJ != aI)
	ag = aJ
	goto al
am:
	aK = cA
	goto an
ao:
	aL = aK
	goto ap
aq:
	m.StepsLeft = b - 1
	cC = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aQ = E
		aR = ag
		aS = ad
		aT = 0
		goto i
	}
	ai = cC
	goto ar
as:
	aM = d + 12
	m.StepsLeft = b - 1
	cF = Fn611(m, ai)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cH&32 != 0 {
		goto aA
	}
	aN = aM
aB:
	F = aN
	aj = cF
	ak = cG
	goto at
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cI
	goto aB
au:
	m.StepsLeft = b - 1
	cK = Fn3992(m, F, ak, aj)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cL = m.G1
	if cL == aO {
		aQ = F
		aR = aj
		aS = ak
		aT = aO
		goto i
	}
	al = cK
	goto av
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al | cN&-3145729
	goto ax
az:
	aU = aP
	goto h
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+76)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+1)))
	am = c2 & 1
	goto w
x:
	if am == 0 {
		goto aC
	}
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	c7 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(a0+364)))
	t = c8
	u = c7
	k = a0 + 332
	goto y
aC:
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	if aX != 0 {
		an = aX
		goto j
	}
	aY = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4+28)))
	if aZ == aY {
		an = aY
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	an = c5
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(an+200)))
	if c6&-3 == 0 {
		a8 = e
		goto F
	}
	goto aD
z:
	da = m.G1
	if da == 2 {
		goto aE
	}
	a1 = 0
aF:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
aH:
	dl = m.G1
	a3 = 0
	if base.B2i32(dl == a3)|base.B2i32(a1 == a3) != 0 {
		goto aI
	}
aJ:
	dn = m.G1
	if dn == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dt = m.G1
	if dt == 1 {
		N = f
		O = t
		P = u
		Q = e
		R = k
		S = 2
		goto a
	}
	ar = aq
	goto A
aL:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	aq = 0
	goto d
aE:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	a1 = dg
	goto aF
aG:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(uint32(a2) <= uint32(u)) {
		goto aH
	}
	H = u - a2
	di = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	I = 0
	ao = di - 1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(uint32(ao-I)>>1) + I
	K = *(*int32)(unsafe.Add(a, uint32(dj+J<<2)))
	if K == H {
		goto aN
	}
	dk = base.B2i32(uint32(K) < uint32(H))
	if uint32(K) < uint32(H) {
		goto aO
	}
	L = I
aP:
	if uint32(K) < uint32(H) {
		goto aQ
	}
	ap = J - 1
aR:
	if uint32(L) <= uint32(ap) {
		I = L
		ao = ap
		goto aM
	}
	aq = L + t - 1
	goto d
aN:
	aq = t + J
	goto d
aO:
	L = J + 1
	goto aP
aQ:
	ap = ao
	goto aR
aI:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aL
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dv = *(*int32)(unsafe.Add(a, uint32(f+8)))
	l = *(*int32)(unsafe.Add(a, uint32(dv+52)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if l == 0 {
		goto k
	}
	if l&3 != 0 {
		goto k
	}
	if a4&31 == 5 {
		a6 = l
		goto aS
	}
k:
	if a4&8192 != 0 {
		goto aT
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l+16)))
	a5 = dw
aU:
	dx = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = dx
aS:
	as = a6
	goto C
aT:
	a5 = l + 8
	goto aU
D:
	m.StepsLeft = b - 1
	dz = Fn4041(m, e, as, ar)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		N = as
		O = t
		P = ar
		Q = e
		R = k
		S = 3
		goto a
	}
	a7 = dz
	goto E
G:
	m.StepsLeft = b
	return a8
}
func Fn2384(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, V, l, i int32
	var v, w, x, y, z, W, X, Y, Z, aa, ab, ac, o, ad, ae, d int32
	var A, b, p, B, C, D, j, k, e, q, af, ag, ah, n, r, s int32
	var t, u, ai, E, aj, ak, al, am, F, G, an, H, ao, ap, I, aq int32
	var ar, as, at, au, av, g, aw, ax, ay int32
	_ = aj
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	l = l0
	i = l1
	v = h
	w = h
	x = h
	y = h
	z = h
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = h
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = v
	r = w
	s = x
	t = y
	u = z
h:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(o == E) != 0 {
		goto i
	}
j:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto k
	}
	F = base.B2i32(n <= 0)
l:
	if F != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = P
	i = Q
	v = R
	w = S
	x = V
	y = T
	z = U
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
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 28
	m.StepsLeft = c
	return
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
	d = ae - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A&32768 == 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if 128 <= uint32(b) {
		goto t
	}
	p = b
u:
	j = p
	k = p
	e = 0
a:
	q = 1
	af = (k<<(uint(q)%32) | q) << (uint(e) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-e+15))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = j
	r = ah
	s = d + (e ^ -1) + 16
	t = d
	u = e + q
	goto h
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(b)
	B = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		j = b
		k = B
		e = 1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(B)
	C = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		j = b
		k = C
		e = 2
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(C)
	D = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		j = b
		k = D
		e = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(D)
	j = b
	k = 0
	e = 4
	goto a
s:
	p = int32(uint32(A)>>16) & 15
	goto u
i:
	m.StepsLeft = c - 1
	aj = Fn4020(m, r, s, u)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		I = 0
		goto b
	}
	goto j
k:
	F = n
	goto l
m:
	G = al
	goto n
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	goto p
v:
	m.StepsLeft = c - 1
	Fn1626(m, i, 1490, l)
	a = m.M
	c = m.StepsLeft
	H = 1
	ao = m.G1
	if ao == H {
		I = H
		goto b
	}
	goto w
q:
	m.G0 = t + 16
	goto r
}
func Fn2387(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, q, e, C int32
	var D, E, F, ah, ai, aj, ak, al, am, an, i, ao, ap, j, r, G int32
	var s, H, t, I, aq, J, K, L, ar, N, as, O, f, h, P, u int32
	var k, v, l, at, n, au, Q, av, aw, R, ax, ay, az, S, o, T int32
	var aA, p, aB, aC, U, aD, V, aE, aF, aG, w, x, aH, aI, aJ, aK int32
	var y, z, A, B, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT int32
	_ = aI
	c = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	q = l0
	e = l1
	C = c
	D = c
	E = c
	F = c
c:
	ah = m.G1
	if ah == 2 {
		goto d
	}
	i = c
e:
	ao = m.G1
	if ao == 0 {
		goto f
	}
	f = q
	h = e
	P = c
	u = C
	k = D
	v = E
	l = F
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	n = k
i:
	au = m.G1
	Q = 0
	if base.B2i32(au == Q)|base.B2i32(i == Q) != 0 {
		goto j
	}
	R = h
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	S = R
m:
	o = S
	T = n
n:
	aA = m.G1
	if aA != 0 {
		goto o
	}
	p = l + 12
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	V = o
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	w = f
	x = V
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
b:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = ab
	e = ac
	C = ag
	D = ad
	E = ae
	F = af
	goto c
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = B
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = b
	return
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto e
f:
	ap = m.G0
	j = ap - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = r & 8192
	if r&16384 != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if G != 0 {
		goto z
	}
	I = 0 - t
A:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	J = t
	K = aq
B:
	L = q + 12
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(N+8)))
	O = as & 3
	f = L
	h = N
	P = base.B2i32(O == 0)
	u = K
	k = O
	v = J
	l = j
	goto g
y:
	s = int32(uint32(r)>>15) & 7
	if G != 0 {
		goto C
	}
	H = 0 - s
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	J = s
	K = e + 8
	goto B
C:
	H = s
	goto D
z:
	I = t
	goto A
h:
	if P != 0 {
		o = h
		T = k
		goto n
	}
	n = 4 - k
	goto i
j:
	m.StepsLeft = b - 1
	av = Fn4020(m, h, 17112367, n)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		y = f
		z = h
		A = n
		B = 0
		goto a
	}
	R = av
	goto k
l:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	S = az
	goto m
o:
	p = T
	goto p
q:
	m.StepsLeft = b - 1
	aC = Fn4020(m, o, p, 4)
	a = m.M
	b = m.StepsLeft
	U = 1
	aD = m.G1
	if aD == U {
		y = f
		z = o
		A = p
		B = U
		goto a
	}
	V = aC
	goto r
s:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = aG
	x = v << 2
	goto t
u:
	m.StepsLeft = b - 1
	aI = Fn4020(m, w, u, x)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = w
		z = x
		A = p
		B = 2
		goto a
	}
	goto v
w:
	m.G0 = l + 16
	goto x
}
func Fn2487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ad, ae, af, ag, ah, u, ai, aj, ak, H, p, v, al, j, am int32
	var an, ao, ap, aq, ar, as, c, at, I, au, av, k, aw, ax, l, J int32
	var ay, az, K, aA, w, aB, L, N, aC, n, d, e, aD, O, aE, aF int32
	var aG, aH, P, x, aI, Q, R, y, aJ, q, aK, aL, aM, aN, aO, z int32
	var aP, aQ, aR, r, A, S, aS, aT, aU, aV, aW, aX, aY, T, aZ, a0 int32
	var B, a1, U, V, a2, a3, W, a4, a5, a6, a7, a8, a9, ba, C, bb int32
	var bc, bd, X, be, s, bf, bg, bh, o, bi, bj, t, bk, bl, bm, D int32
	var Y, Z, bn, aa, ab, ac, bo, bp, E, bq, br, bs, f, g, h, i int32
	var bt, bu, bv, bw, bx, by, F, bz, bA, bB int32
	_ = bl
	G = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	H = l0
	p = l1
	v = G
d:
	al = m.G1
	if al != 0 {
		goto e
	}
	j = 2
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	c = G
h:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(c == I) != 0 {
		goto i
	}
	k = p
j:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto k
	}
	l = base.B2i32(k == 2)
l:
	if l != 0 {
		goto m
	}
	J = 1
n:
	if J != 0 {
		goto o
	}
	D = j
	Y = k
	Z = l
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	aa = D
	ab = Y
	ac = Z
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	E = aa
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(c == 6) != 0 {
		goto u
	}
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = ai
	p = ak
	v = aj
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = i
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	m.StepsLeft = b
	return 0
e:
	j = H
	goto f
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	c = as
	goto h
i:
	m.StepsLeft = b - 1
	au = Fn2488(m, j, p)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		f = j
		g = p
		h = v
		i = 0
		goto a
	}
	k = au
	goto j
k:
	l = v
	goto l
m:
	J = aw
	goto n
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(c == 1) != 0 {
		goto x
	}
	w = j
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	n = w
	d = k
	e = l
A:
	aD = m.G1
	if n != 0 {
		goto B
	}
	O = 1
C:
	if O != 0 {
		goto D
	}
	x = n
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	y = x
G:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
	s = y
I:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
	o = s
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	t = d
M:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
O:
	D = o
	Y = t
	Z = e
	goto p
x:
	m.StepsLeft = b - 1
	az = Fn1043(m, k, 17117908)
	a = m.M
	b = m.StepsLeft
	K = 1
	aA = m.G1
	if aA == K {
		f = j
		g = k
		h = l
		i = K
		goto a
	}
	w = az
	goto y
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	N = L + 8
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	n = aC
	d = L
	e = N
	goto A
B:
	O = aD
	goto C
D:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(c == 2) != 0 {
		goto P
	}
Q:
	aG = m.G1
	if aG != 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aH
S:
	x = P
	goto E
P:
	m.StepsLeft = b - 1
	Fn2265(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = n
		g = d
		h = e
		i = 2
		goto a
	}
	goto Q
R:
	P = n
	goto S
F:
	Q = *(*int32)(unsafe.Add(a, uint32(x+60)))
	R = base.B2i32(Q == 0)
	if Q == 0 {
		aa = R
		ab = d
		ac = e
		goto r
	}
	y = R
	goto G
H:
	q = 0
	aK = m.G1
	if aK == 2 {
		goto T
	}
	r = q
	A = q
	S = q
U:
	aS = m.G1
	if aS == 2 {
		goto V
	}
	T = q
W:
	aZ = m.G1
	if aZ == 0 {
		goto X
	}
	B = S
Y:
	a1 = m.G1
	U = 0
	if base.B2i32(a1 == U)|base.B2i32(T == U) != 0 {
		goto Z
	}
	W = r
aa:
	a4 = m.G1
	if a4 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G1
	if be == 1 {
		f = y
		g = d
		h = e
		i = 3
		goto a
	}
	s = X
	goto I
T:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	r = aP
	A = aQ
	S = aR
	goto U
ac:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	X = 0
	goto b
V:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto W
X:
	a0 = *(*int32)(unsafe.Add(a, _consts[36]))
	B = a0
	goto Y
Z:
	V = 0
	m.StepsLeft = b - 1
	a2 = Fn4007(m, B, r, A, V)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto ac
	}
	W = a2
	goto aa
ab:
	X = W
	goto b
J:
	m.StepsLeft = b - 1
	bg = Fn2456(m, d, s)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		f = s
		g = d
		h = e
		i = 4
		goto a
	}
	o = bg
	goto K
L:
	bj = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = bj
	goto M
N:
	m.StepsLeft = b - 1
	bl = Fn3980(m, o, t)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = o
		g = t
		h = e
		i = 5
		goto a
	}
	goto O
q:
	m.StepsLeft = b
	return D
s:
	bp = *(*int32)(unsafe.Add(a, _consts[14]))
	E = bp
	goto t
u:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16851226, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		f = E
		g = ab
		h = ac
		i = 6
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, B, an, ao, C, h, ap, aq, ar, as, at, au int32
	var av, p, aw, ax, i, ay, D, az, E, aA, aB, aC, aD, aE, aF, aG int32
	var q, aH, aI, aJ, aK, aL, aM, aN, aO, F, aP, aQ, G, aR, aS, aT int32
	var aU, aV, aW, aX, aY, H, aZ, a0, a1, a2, a3, I, a4, k, a5, f int32
	var a6, a7, J, r, u, a8, g, a9, K, L, N, ba, O, j, bb, P int32
	var bc, bd, be, bf, bg, bh, bi, bj, s, bk, bl, bm, bn, bo, bp, bq int32
	var v, br, Q, bs, bt, w, bu, bv, bw, t, bx, by, R, bz, S, bA int32
	var T, U, bB, bC, bD, bE, bF, V, bG, bH, bI, bJ, bK, W, X, bL int32
	var l, bM, c, bN, bO, Y, Z, bP, aa, bQ, ab, ac, ad, d, e, bR int32
	var ae, af, x, bS, n, o, bT, bU, bV, ag, bW, y, z, A, bX, bY int32
	var bZ, b0, b1, b2, ah, b3, b4, b5 int32
	ai = m.G1
	if ai == 2 {
		goto g
	}
	C = l0
	h = l1
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	p = 0
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	i = C
l:
	ay = m.G1
	if i != 0 {
		goto m
	}
	D = 1
n:
	if D != 0 {
		goto o
	}
	f = h
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	j = i
r:
	bb = m.G1
	if j != 0 {
		goto s
	}
	P = 1
t:
	if P != 0 {
		goto u
	}
	c = f
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	ad = j
x:
	d = ad
	e = c
a:
	bR = m.G1
	if bR != 0 {
		goto y
	}
	ae = 2
z:
	af = d
	x = ae
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	n = af
	o = x
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	ag = n
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = an
	h = ao
	goto h
c:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = A
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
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
	p = av
	goto j
k:
	m.StepsLeft = b - 1
	ax = Fn1042(m, h, 17213940)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(ax == 0)
	goto l
m:
	D = ay
	goto n
o:
	az = m.G1
	E = 0
	if base.B2i32(az == E)|base.B2i32(p == E) != 0 {
		goto F
	}
	k = h
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	f = k
	goto p
F:
	aA = m.G1
	if aA == 2 {
		goto I
	}
	q = h
J:
	aH = m.G1
	aI = m.G1
	if aI == 2 {
		goto K
	}
	F = 0
L:
	if base.B2i32(aH == 0)|base.B2i32(F == 0) != 0 {
		goto M
	}
	G = q
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		y = i
		z = h
		A = 0
		goto c
	}
	k = I
	goto G
I:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = aG
	goto J
P:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + H
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = q
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + H
	I = 0
	goto d
K:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	F = aO
	goto L
M:
	m.StepsLeft = b - 1
	aP = Fn1043(m, q, 17213940)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto P
	}
	G = aP
	goto N
O:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	I = aT
	goto d
H:
	if k != 0 {
		n = i
		o = k
		goto b
	}
	d = i
	e = k
	goto a
q:
	m.StepsLeft = b - 1
	a7 = Fn1042(m, f, 17120188)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn1042(m, f, 17120260)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto R
	}
	O = 0
S:
	j = base.B2i32(O == 0)
	goto r
Q:
	J = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(J+16)))
	u = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if u != 3 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	J = a8
	goto T
V:
	g = *(*int32)(unsafe.Add(a, uint32(r+8)))
	a9 = base.B2i32(g == 0)
	if g == 0 {
		d = a9
		e = g
		goto a
	}
	K = g & 3
	if K != 0 {
		d = K
		e = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = base.B2i32(L&61471 != 28698)
	if L&61471 != 28698 {
		d = N
		e = g
		goto a
	}
	n = N
	o = g
	goto b
U:
	switch u - 1 {
	case 0, 1:
		d = u
		e = r
		goto a
	default:
	}
	goto V
R:
	O = 6
	goto S
s:
	P = bb
	goto t
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	l = f
X:
	bM = m.G1
	if bM == 0 {
		goto Y
	}
	c = l
	goto v
W:
	bd = m.G1
	if bd == 2 {
		goto Z
	}
	s = f
aa:
	bk = m.G1
	if bk == 2 {
		goto ab
	}
	v = 0
ac:
	br = m.G1
	Q = 0
	if base.B2i32(br == Q)|base.B2i32(v == Q) != 0 {
		goto ad
	}
	w = s
ae:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	t = w
ag:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(v == 1) != 0 {
		goto ah
	}
	S = t
ai:
	bA = m.G1
	if bA == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bL = m.G1
	if bL == X {
		y = j
		z = f
		A = X
		goto c
	}
	l = W
	goto X
Z:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto aa
f:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = U
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + V
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = T
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + V
	W = 0
	goto e
ab:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto ac
ad:
	m.StepsLeft = b - 1
	bs = Fn1043(m, s, 17120260)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		T = s
		U = 0
		goto f
	}
	w = bs
	goto ae
af:
	bv = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	t = bw
	goto ag
ah:
	m.StepsLeft = b - 1
	by = Fn2955(m, t)
	a = m.M
	b = m.StepsLeft
	R = 1
	bz = m.G1
	if bz == R {
		T = t
		U = R
		goto f
	}
	S = by
	goto ai
aj:
	W = S
	goto e
Y:
	if l != 0 {
		n = j
		o = l
		goto b
	}
	d = j
	e = l
	goto a
w:
	bO = base.B2i32(c == 0)
	if c == 0 {
		d = bO
		e = c
		goto a
	}
	Y = c & 3
	if Y != 0 {
		d = Y
		e = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = base.B2i32(Z&31 != 12)
	if Z&31 != 12 {
		d = bP
		e = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bQ = base.B2i32(2 < uint32(aa-1))
	if 2 < uint32(aa-1) {
		d = bQ
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = base.B2i32(ab == 17117908)
	if ab == 17117908 {
		af = ac
		x = c
		goto A
	}
	ad = ac
	goto x
y:
	ae = e
	goto z
B:
	m.StepsLeft = b
	return x
C:
	m.StepsLeft = b - 1
	bU = Fn2445(m, o)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		y = n
		z = o
		A = 2
		goto c
	}
	ag = bU
	goto D
E:
	m.StepsLeft = b
	return ag
}
func Fn2672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ag, ah, ai, aj, ak, p, al, am, an, ao, g, c, L, N, ap int32
	var aq, ar, as, at, au, av, h, aw, ax, O, q, d, ay, P, az, Q int32
	var aA, aB, z, aC, e, aD, r, aE, R, S, T, A, aF, aG, U, aH int32
	var B, aI, f, s, aJ, t, aK, V, aL, aM, aN, aO, aP, i, aQ, aR int32
	var aS, aT, aU, u, C, v, D, E, aV, aW, aX, aY, aZ, a0, a1, F int32
	var a2, W, a3, a4, G, a5, a6, H, a7, a8, X, a9, Y, ba, Z, aa int32
	var ab, bb, bc, bd, be, bf, bg, j, bh, bi, bj, ac, bk, I, bl, w int32
	var bm, ad, bn, bo, J, bp, bq, ae, br, bs, af, K, bt, k, l, n int32
	var o, bu, bv, bw, bx, by, bz, x, bA, bB, bC int32
	y = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	g = l0
	c = l1
	L = y
	N = y
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	h = y
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	q = L
	d = N
k:
	ay = m.G1
	if q != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
	e = g
o:
	aD = m.G1
	if aD != 0 {
		goto p
	}
	r = base.B2i32(e == 0)
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	A = r
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	B = e
u:
	aI = m.G1
	if aI == 0 {
		K = B
		goto c
	}
	f = B
	s = A
b:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	t = s
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	I = t
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	w = I
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	J = c
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	af = f
G:
	K = af
c:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = al
	c = ao
	L = am
	N = an
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = o
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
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
	h = av
	goto i
j:
	ax = m.G0
	O = ax - 32
	m.G0 = O
	q = base.B2i32(g&1 == 0)
	d = O
	goto k
l:
	P = ay
	goto m
n:
	az = m.G1
	Q = 0
	if base.B2i32(az == Q)|base.B2i32(h == Q) != 0 {
		goto I
	}
	z = g
J:
	aC = m.G1
	if aC == 0 {
		K = z
		goto c
	}
	e = z
	goto o
I:
	m.StepsLeft = b - 1
	aA = Fn2673(m, g, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		k = g
		l = c
		n = q
		o = 0
		goto a
	}
	z = aA
	goto J
p:
	r = q
	goto q
r:
	if r != 0 {
		f = e
		s = r
		goto b
	}
	R = e & 2
	if R != 0 {
		f = e
		s = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = base.B2i32(S&31 != 10)
	if S&31 != 10 {
		f = e
		s = T
		goto b
	}
	A = T
	goto s
t:
	m.StepsLeft = b - 1
	aG = Fn409(m, e, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		k = e
		l = c
		n = A
		o = U
		goto a
	}
	B = aG
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3569
	t = d + 24
	goto w
x:
	V = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	u = 1633
	C = c
	v = f
	D = t
	E = V
L:
	aV = m.G1
	if aV == 2 {
		goto M
	}
	F = V
N:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(F == W) != 0 {
		goto O
	}
	G = v
P:
	a5 = m.G1
	if a5 == 0 {
		goto Q
	}
	H = E
R:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(F == 1) != 0 {
		goto S
	}
	Y = u
T:
	ba = m.G1
	if ba == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G1
	if bk == 1 {
		k = f
		l = c
		n = t
		o = 2
		goto a
	}
	I = ac
	goto y
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = aQ
	C = aU
	v = aR
	D = aS
	E = aT
	goto L
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ac = 0
	goto d
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	F = a1
	goto N
O:
	m.StepsLeft = b - 1
	a3 = Fn1459(m, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Z = v
		aa = E
		ab = 0
		goto e
	}
	G = a3
	goto P
Q:
	m.StepsLeft = b - 1
	a6 = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	H = a6
	goto R
S:
	m.StepsLeft = b - 1
	a8 = Fn4446(m, u, C, G, D, 0, H)
	a = m.M
	b = m.StepsLeft
	X = 1
	a9 = m.G1
	if a9 == X {
		Z = G
		aa = H
		ab = X
		goto e
	}
	Y = a8
	goto T
U:
	ac = Y
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	w = d + 16
	goto A
B:
	ad = 1
	m.StepsLeft = b - 1
	bn = Fn5050(m, c, 42, ad, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ad {
		k = f
		l = c
		n = w
		o = 3
		goto a
	}
	J = bn
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	goto E
F:
	ae = 1
	m.StepsLeft = b - 1
	br = Fn5050(m, f, 45, ae, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == ae {
		k = f
		l = J
		n = w
		o = 4
		goto a
	}
	af = br
	goto G
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return K
}
func Fn2697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn2665(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn2731(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, a4, a5, a6, a7, a8, N, a9, ba, bb, c, ak, al, bc, bd, be int32
	var bf, bg, bh, bi, g, bj, bk, am, o, d, bl, bm, p, bn, an, ao int32
	var bo, bp, bq, br, bs, O, bt, bu, bv, h, P, ap, bw, bx, by, bz int32
	var bA, bB, bC, aq, bD, i, bE, ar, as, bF, bG, q, bH, at, bI, bJ int32
	var r, bK, bL, bM, bN, bO, bP, Q, bQ, bR, bS, R, bT, s, bU, au int32
	var av, bV, bW, aw, ax, bX, bY, t, bZ, ay, b0, b1, b2, b3, b4, S int32
	var b5, b6, b7, j, T, az, b8, b9, ca, cb, cc, cd, ce, aA, cf, k int32
	var cg, aB, aC, ch, ci, u, cj, aD, ck, cl, v, cm, cn, co, cp, cq int32
	var cr, U, cs, ct, cu, V, aE, cv, w, cw, aF, cx, f, cy, x, cz int32
	var cA, cB, cC, cD, cE, y, cF, cG, cH, cI, z, W, X, Y, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, aG, aH, cR, cS, aI, cT, cU, cV, cW, cX int32
	var cY, cZ, A, c0, c1, c2, aJ, c3, l, c4, aK, Z, B, c5, aL, aa int32
	var aM, c6, c7, ab, c8, ac, c9, da, db, dc, dd, C, de, df, dg, dh int32
	var D, e, aN, aO, di, dj, dk, dl, dm, dn, do, ad, dp, dq, aP, E int32
	var n, dr, aQ, aR, aS, ae, F, ds, aT, dt, du, af, dv, ag, aU, dw int32
	var dx, aV, ah, aW, dy, dz, aX, aY, ai, dA, aZ, dB, dC, a0, a1, a2 int32
	var a3, dD, dE, dF, dG, dH, dI, G, dJ, dK, dL, dM, dN, H, I, J int32
	var K, dO, dP, dQ, dR, dS, dT, aj, dU, dV, dW int32
	L = 0
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	c = l0
	ak = L
	al = L
l:
	bc = m.G1
	if bc == 2 {
		goto m
	}
	g = L
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	o = ak
	d = al
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	p = o
r:
	bn = m.G1
	an = 0
	if base.B2i32(bn == an)|base.B2i32(g == an) != 0 {
		goto s
	}
	s = p
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	av = s
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	t = av
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	w = t
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	f = w
a:
	cy = m.G1
	if cy == 0 {
		goto B
	}
	x = f
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	l = x
E:
	c4 = m.G1
	if c4 != 0 {
		goto F
	}
	if l == 10 {
		aa = c
		aM = l
		goto G
	}
	aK = base.B2i32(l&-3 != 0)
H:
	Z = l
	B = aK
g:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	aa = B
	aM = Z
G:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	ab = d
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = a9
	ak = bb
	al = ba
	goto l
b:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = K
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = J
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	m.StepsLeft = b
	return 0
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto n
o:
	bk = m.G0
	am = bk - 16
	m.G0 = am
	o = base.B2i32(c&1 == 0)
	d = am
	goto p
q:
	if o != 0 {
		av = o
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	p = bm
	goto r
s:
	ao = 0
	bo = m.G1
	if bo == 2 {
		goto O
	}
	h = p
	P = 60
	ap = ao
P:
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	aq = ao
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	i = ap
T:
	bE = m.G1
	ar = 0
	if base.B2i32(bE == ar)|base.B2i32(aq == ar) != 0 {
		goto U
	}
	q = h
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		H = c
		I = p
		J = d
		K = 0
		goto b
	}
	s = R
	goto t
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h = bt
	P = bu
	ap = bv
	goto P
X:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = as
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	R = 0
	goto c
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aq = bC
	goto R
S:
	if h != 0 {
		i = 0
		goto T
	}
	R = 1
	goto c
U:
	as = 0
	m.StepsLeft = b - 1
	bF = Fn4915(m, h, P, as)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto X
	}
	q = bF
	goto V
W:
	if q == 0 {
		r = i
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if at == 0 {
		r = i
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bI&15 == 7 {
		r = i
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(bJ)>>18) & 1
d:
	R = r
	goto c
u:
	au = base.B2i32(s == 0)
	if s == 0 {
		f = au
		goto a
	}
	Z = au
	B = int32(uint32(c) >> 31)
	goto g
w:
	bW = base.B2i32(c == 0)
	if c == 0 {
		f = bW
		goto a
	}
	aw = c & 2
	if aw != 0 {
		f = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = base.B2i32(ax&31 != 10)
	if ax&31 != 10 {
		f = bX
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[35]))
	t = bY
	goto x
y:
	ay = 0
	b0 = m.G1
	if b0 == 2 {
		goto Y
	}
	j = t
	T = 60
	az = ay
Z:
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	aA = ay
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	k = az
ad:
	cg = m.G1
	aB = 0
	if base.B2i32(cg == aB)|base.B2i32(aA == aB) != 0 {
		goto ae
	}
	u = j
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = 1
	cv = m.G1
	if cv == aE {
		H = c
		I = t
		J = d
		K = aE
		goto b
	}
	w = V
	goto z
Y:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	j = b5
	T = b6
	az = b7
	goto Z
ah:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aC
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	V = 0
	goto e
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aA = ce
	goto ab
ac:
	if j != 0 {
		k = 0
		goto ad
	}
	V = 1
	goto e
ae:
	aC = 0
	m.StepsLeft = b - 1
	ch = Fn4915(m, j, T, aC)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ah
	}
	u = ch
	goto af
ag:
	if u == 0 {
		v = k
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if aD == 0 {
		v = k
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ck&15 == 7 {
		v = k
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	v = int32(uint32(cl)>>18) & 1
f:
	V = v
	goto e
A:
	aF = base.B2i32(w == 0)
	if w == 0 {
		f = aF
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Z = aF
	B = base.B2i32(cx&32 == 0)
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	x = d + 12
	goto C
D:
	cA = m.G1
	if cA == 2 {
		goto ai
	}
	z = c
	W = 60
	X = 1
	Y = x
aj:
	cJ = m.G1
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	aG = 0
al:
	if base.B2i32(cJ == 0)|base.B2i32(aG == 0) != 0 {
		goto am
	}
	aI = z
an:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		H = c
		I = x
		J = d
		K = 2
		goto b
	}
	l = aJ
	goto E
ai:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cF
	W = cG
	X = cH
	Y = cI
	goto aj
ap:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aH
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	aJ = 0
	goto h
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aG = cQ
	goto al
am:
	aH = 0
	m.StepsLeft = b - 1
	cR = Fn4928(m, z, W, X, Y, 10, aH)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto ap
	}
	aI = cR
	goto an
ao:
	aJ = aI
	goto h
F:
	aK = c
	goto H
I:
	m.G0 = d + 16
	if B != 0 {
		goto aq
	}
	aL = 0
ar:
	m.StepsLeft = b
	return aL
aq:
	aL = 6
	goto ar
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = c7
	goto K
L:
	ac = 0
	c9 = m.G1
	if c9 == 2 {
		goto as
	}
	D = aa
	e = ab
	aN = ac
	aO = ac
at:
	di = m.G1
	if di == 2 {
		goto au
	}
	ad = ac
av:
	dp = m.G1
	if dp == 0 {
		goto aw
	}
	E = aN
	n = aO
ax:
	dr = m.G1
	if dr == 0 {
		goto ay
	}
	F = E
az:
	ds = m.G1
	aT = 0
	if base.B2i32(ds == aT)|base.B2i32(ad == aT) != 0 {
		goto aA
	}
	af = e
aB:
	dv = m.G1
	if dv == 0 {
		ah = af
		aW = F
		goto aC
	}
	ag = af
	aU = F
aD:
	dw = m.G1
	if dw == 0 {
		goto aE
	}
	aV = ag
aF:
	ah = aV
	aW = aU
aC:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	aY = D
	ai = aW
aH:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ad == 1) != 0 {
		goto aI
	}
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
aL:
	dM = m.G1
	if dM == 1 {
		H = aa
		I = aM
		J = ab
		K = 3
		goto b
	}
	goto M
as:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	df = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = de
	e = dh
	aN = df
	aO = dg
	goto at
i:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a3
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	goto aL
au:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ad = do
	goto av
aw:
	dq = m.G0
	aP = dq - 16
	m.G0 = aP
	E = base.B2i32(e == 0)
	n = aP
	goto ax
ay:
	if E != 0 {
		ae = E
		goto j
	}
	aQ = e & 3
	if aQ != 0 {
		ae = aQ
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = base.B2i32(aR&31 != 4)
	if aR&31 != 4 {
		ag = e
		aU = aS
		goto aD
	}
	ae = aS
j:
	F = ae
	goto az
aA:
	m.StepsLeft = b - 1
	dt = Fn2823(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		a0 = D
		a1 = e
		a2 = F
		a3 = 0
		goto i
	}
	af = dt
	goto aB
aE:
	m.StepsLeft = b - 1
	dx = Fn2806(m, ag)
	a = m.M
	b = m.StepsLeft
	aV = dx
	goto aF
aG:
	dz = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	aX = Fn2806(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	aY = aX
	ai = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16859640, n)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dB = m.G1
	if dB == aZ {
		a0 = aY
		a1 = ah
		a2 = ai
		a3 = aZ
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aC, aD, aE, aF, aG, t, aH, aI, aJ, aK, c, d, T, k, aL int32
	var aM, aN, aO, aP, aQ, aR, l, aS, u, aT, U, V, v, aU, W, aV int32
	var f, aW, aX, X, aY, aZ, H, a0, Y, w, a1, Z, a2, a3, a4, a5 int32
	var a6, n, a7, a8, a9, o, I, aa, ba, bb, bc, bd, be, bf, bg, J int32
	var bh, bi, ab, K, p, bj, ac, ad, ae, af, ag, ah, L, bk, ai, bl int32
	var bm, x, bn, bo, aj, bp, q, bq, ak, al, g, br, am, an, bs, bt int32
	var bu, bv, bw, bx, r, by, bz, bA, ao, ap, bB, N, bC, aq, h, s int32
	var bD, bE, bF, O, bG, i, ar, bH, j, P, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, as, bQ, bR, y, Q, bS, bT, bU, bV, bW, bX, bY, bZ, at int32
	var b0, b1, au, b2, b3, b4, b5, b6, b7, b8, av, b9, ca, cb, aw, cc int32
	var ax, z, cd, A, B, C, D, ce, cf, cg, ch, ci, cj, E, ck, cl int32
	var cm int32
	var ay, cn, co, az, aA, R, e, cp, aB, cq, S, F float64
	G = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	c = l0
	d = l1
	T = G
	k = G
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	l = G
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	v = u
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	f = v
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
s:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(l == X) != 0 {
		goto t
	}
	H = c
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	w = H
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	N = w
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	h = N
	s = f
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	O = h
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	i = O
	ar = s
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	j = ar
	P = k
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	ax = j
J:
	z = ax
d:
	cd = m.G1
	if cd == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aH
	d = aK
	T = aI
	k = aJ
	goto i
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = D
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto k
l:
	u = T
	goto m
n:
	if u != 0 {
		i = c
		ar = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	U = 1
	if c>>(uint(U)%32) < d>>(uint(U)%32) {
		goto L
	}
	V = 0
M:
	m.StepsLeft = b
	return V
L:
	V = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	W = d & 2
	if W != 0 {
		h = c
		s = W
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aV&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	aY = Fn390(m, d, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		A = c
		B = f
		C = k
		D = 0
		goto b
	}
	H = aY
	goto u
v:
	if H == 3 {
		goto N
	}
	Y = 0
O:
	m.StepsLeft = b
	return Y
N:
	Y = 6
	goto O
x:
	Z = 0
	ay = float64(0)
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	o = w
	I = d
	aa = Z
	az = ay
	aA = ay
Q:
	ba = m.G1
	if ba == 2 {
		goto R
	}
	J = Z
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
	K = I
	p = aa
	e = az
U:
	bj = m.G1
	if bj == 0 {
		goto V
	}
	L = K
	S = e
	F = aA
W:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(J == ai) != 0 {
		goto X
	}
	x = L
Y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(J == 1) != 0 {
		goto Z
	}
	q = x
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	al = q
ac:
	g = al
a:
	br = m.G1
	if br == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = 1
	bB = m.G1
	if bB == ap {
		A = w
		B = f
		C = k
		D = ap
		goto b
	}
	N = ao
	goto y
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = *(*float64)(unsafe.Add(a, uint32(n)+8))
	co = *(*float64)(unsafe.Add(a, uint32(n)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a7
	I = a9
	aa = a8
	az = cn
	aA = co
	goto Q
f:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	ao = 0
	goto e
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	J = bg
	goto S
T:
	bi = m.G0
	ab = bi - 16
	m.G0 = ab
	R = *(*float64)(unsafe.Add(a, uint32(I+8)))
	K = base.F64_eq(R, R)
	p = ab
	e = R
	goto U
V:
	if K == 0 {
		goto ae
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cp = Fn5990(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = base.B2i32(o&1 == ad)
	if ae == ad {
		goto ag
	}
	cq = *(*float64)(unsafe.Add(a, uint32(p)+8))
	L = ae
	S = cq
	F = cp
	goto W
ae:
	g = 2
	goto a
af:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ah
	}
	ac = 3
ai:
	g = ac
	goto a
ah:
	ac = -1
	goto ai
ag:
	af = 1
	aB = base.F64_convert_i32_s(o >> (uint(af) % 32))
	if base.F64_gt(aB, e) != 0 {
		goto aj
	}
	ag = af
ak:
	if base.F64_gt(e, aB) != 0 {
		goto al
	}
	ah = ag
am:
	g = ah
	goto a
aj:
	ag = 3
	goto ak
al:
	ah = -1
	goto am
X:
	m.StepsLeft = b - 1
	bl = Fn385(m, S)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		am = L
		an = 0
		goto f
	}
	x = bl
	goto Y
Z:
	m.StepsLeft = b - 1
	bo = Fn390(m, o, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bp = m.G1
	if bp == aj {
		am = x
		an = aj
		goto f
	}
	q = bo
	goto aa
ab:
	if base.F64_eq(F, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(F, float64(0)) != 0 {
		goto an
	}
	ak = -1
ao:
	al = ak
	goto ac
an:
	ak = 3
	goto ao
ad:
	m.G0 = p + 16
	ao = g
	goto e
z:
	if N == -1 {
		goto ap
	}
	aq = 0
aq:
	m.StepsLeft = b
	return aq
ap:
	aq = 6
	goto aq
A:
	m.StepsLeft = b - 1
	bE = Fn2642(m, h, d, 60)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		A = h
		B = s
		C = k
		D = 2
		goto b
	}
	O = bE
	goto B
C:
	m.StepsLeft = b
	return O
E:
	j = 2
	P = base.B2i32(i == 0)
	goto F
G:
	if P != 0 {
		z = j
		goto d
	}
	if i&2 != 0 {
		z = j
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ&31 != 10 {
		z = j
		goto d
	}
	goto H
I:
	bL = m.G1
	if bL == 2 {
		goto ar
	}
	y = i
	Q = d
as:
	bS = m.G1
	bT = m.G1
	if bT == 2 {
		goto at
	}
	at = 0
au:
	if base.B2i32(bS == 0)|base.B2i32(at == 0) != 0 {
		goto av
	}
	au = y
aw:
	b2 = m.G1
	if b2 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cc = m.G1
	if cc == 1 {
		A = i
		B = j
		C = P
		D = 3
		goto b
	}
	ax = aw
	goto J
ar:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, uint32(as)+4))
	y = bQ
	Q = bR
	goto as
ay:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aw = 0
	goto g
at:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	at = bZ
	goto au
av:
	m.StepsLeft = b - 1
	b0 = Fn393(m, y, Q, 2)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ay
	}
	au = b0
	goto aw
ax:
	aw = au
	goto g
K:
	m.StepsLeft = b
	return z
}
func Fn2817(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, as, at, au, av, aw, q, ax, ay, az, aA, d, O, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, j, aI, R, S, T, k, aJ, aK, U, V int32
	var W, r, X, l, aL, e, Y, Z, aa, ab, D, E, F, G, s, aM int32
	var ac, aN, aO, t, u, aP, ad, aQ, aR, aS, aT, aU, ae, aV, aW, c int32
	var af, aX, aY, aZ, a0, a1, a2, a3, f, a4, a5, v, a6, a7, a8, ag int32
	var ah, ai, H, I, a9, aj, ba, bb, g, bc, bd, be, ak, bf, J, bg int32
	var al, K, bh, bi, w, bj, bk, bl, am, L, bm, bn, x, bo, bp, bq int32
	var N, an, br, bs, bt, n, o, p, bu, bv, bw, bx, by, bz, ao, bA int32
	var bB, bC, ap, aq, bD, h, bE, bF, bG, bH, ar, bI, bJ, y, bK, z int32
	var A, B, bL, bM, bN, bO, bP, bQ, C, bR, bS, bT int32
	_ = bI
	i = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	d = l0
	O = i
	P = i
	Q = i
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	j = i
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	T = O
	k = Q
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	r = T
	X = i
	l = P
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	G = r
	s = l
q:
	aM = m.G1
	ac = 0
	if base.B2i32(aM == ac)|base.B2i32(j == ac) != 0 {
		goto r
	}
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	t = G
	u = s
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	h = t
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
A:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	y = h
c:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = ax
	O = ay
	P = aA
	Q = az
	goto i
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = B
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto k
l:
	R = m.G0
	S = R - 16
	m.G0 = S
	T = R
	k = S
	goto m
n:
	if d == 0 {
		goto E
	}
	if d&3 != 0 {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aK & 31
	if 20 < uint32(U) {
		goto d
	}
	if int32(1)<<(uint(U)%32)&1098768 == 0 {
		goto d
	}
	y = d
	goto c
E:
	y = d
	goto c
F:
	y = d
	goto c
d:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = W
	X = base.B2i32(W == V)
	l = V
	goto o
p:
	if X != 0 {
		E = r
		F = l
		goto e
	}
	e = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = e & 3
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(Y == Z)&base.B2i32(aa&8223 == 8194) == Z {
		goto H
	}
I:
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if D != 0 {
		e = D
		goto G
	}
	E = D
	F = l
e:
	G = E
	s = F
	goto q
J:
	if base.B2i32(Y == 0)&base.B2i32(ab == 2) != 0 {
		t = e
		u = l
		goto u
	}
	E = e
	F = e
	goto e
H:
	ab = aa & 31
	if ab != 28 {
		goto J
	}
	goto I
r:
	m.StepsLeft = b - 1
	Fn1019(m, s, 2)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		z = G
		A = s
		B = 0
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = 0
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	c = t
	af = ad
L:
	aX = m.G1
	if aX == 2 {
		goto M
	}
	f = ad
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
	v = af
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	I = v
R:
	a9 = m.G1
	aj = 0
	if base.B2i32(a9 == aj)|base.B2i32(f == aj) != 0 {
		goto S
	}
	g = I
T:
	bc = m.G1
	if bc|g == 0 {
		N = c
		an = g
		goto U
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
	J = c
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	al = J
	K = g
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	w = al
aa:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
ac:
	bl = m.G1
	if bl == 0 {
		goto ad
	}
	am = w
	L = K
ae:
	bm = m.G1
	if bm == 0 {
		goto af
	}
	x = am
ag:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 3) != 0 {
		goto ah
	}
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
	N = x
	an = L
U:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 4) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bD = m.G1
	if bD == aq {
		z = t
		A = u
		B = aq
		goto b
	}
	h = ap
	goto w
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = aV
	af = aW
	goto L
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = p
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = n
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = o
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	ap = 0
	goto f
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f = a3
	goto N
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = a5
	goto P
Q:
	if v == 0 {
		goto an
	}
ao:
	a8 = base.B2i32(c == 0)
	if c == 0 {
		H = a8
		goto g
	}
	ag = c & 3
	if ag != 0 {
		H = ag
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = base.B2i32(ah&8223 == 8194)
	if ah&8223 == 8194 {
		am = c
		L = ai
		goto ae
	}
	H = ai
g:
	I = H
	goto R
an:
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a7 != c {
		al = c
		K = v
		goto Y
	}
	goto ao
S:
	m.StepsLeft = b - 1
	ba = Fn4989(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		n = c
		o = I
		p = 0
		goto a
	}
	g = ba
	goto T
V:
	m.StepsLeft = b - 1
	be = Fn2833(m, g, c)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bf = m.G1
	if bf == ak {
		n = c
		o = g
		p = ak
		goto a
	}
	J = be
	goto W
X:
	ap = J
	goto f
Z:
	bi = *(*int32)(unsafe.Add(a, _consts[14]))
	w = bi
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, w, 16794364, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		n = w
		o = K
		p = 2
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bn = *(*int32)(unsafe.Add(a, _consts[14]))
	x = bn
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16794140, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = x
		o = L
		p = 3
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn2832(m, N)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = N
		o = an
		p = 4
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn2811(m, h, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		z = h
		A = u
		B = 2
		goto b
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	goto A
B:
	ar = 1
	m.StepsLeft = b - 1
	bI = Fn5050(m, h, 3217, ar, k)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == ar {
		z = h
		A = u
		B = 3
		goto b
	}
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn2839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bE, bF, bG, bH, bI, r, bJ, bK, bL, bM, bN, d, aq, aX, ar int32
	var as, bO, bP, bQ, bR, bS, bT, bU, g, bV, bW, A, B, s, bX, aY int32
	var bY, bZ, c, b0, b1, e, h, b2, b3, C, b4, b5, b6, b7, b8, D int32
	var b9, ca, cb, cc, at, aZ, au, av, cd, ce, cf, cg, ch, ci, cj, E int32
	var ck, cl, F, G, i, cm, a0, cn, co, H, cp, a1, cq, I, J, cr int32
	var cs, a2, ct, K, cu, cv, cw, a3, cx, aw, ax, ay, az, cy, cz, cA int32
	var cB, cC, cD, L, cE, cF, cG, a4, a5, cH, t, cI, a6, cJ, N, cK int32
	var cL, cM, cN, cO, O, cP, cQ, cR, cS, aA, a7, aB, aC, cT, cU, cV int32
	var cW, cX, cY, cZ, P, c0, c1, Q, R, j, c2, a8, c3, c4, S, c5 int32
	var a9, c6, T, U, c7, c8, ba, c9, V, da, db, dc, bb, dd, aD, aE int32
	var aF, aG, de, df, dg, dh, di, dj, W, dk, dl, dm, bc, dn, X, do int32
	var bd, be, aH, dp, dq, Y, dr, Z, ds, dt, du, dv, dw, aa, dx, dy int32
	var dz, dA, ab, bf, bg, ac, dB, dC, dD, dE, dF, dG, dH, u, dI, dJ int32
	var bh, dK, ad, v, dL, ae, dM, bi, dN, aI, dO, dP, bj, dQ, k, dR int32
	var dS, af, dT, bk, dU, dV, dW, aJ, dX, aK, dY, dZ, d0, bl, bm, d1 int32
	var ag, ah, ai, d2, d3, d4, d5, d6, d7, aj, d8, d9, ea, bn, eb, bo int32
	var aL, ak, ec, w, al, ed, bp, ee, ef, eg, eh, ei, aM, ej, ek, el int32
	var am, x, bq, em, en, eo, ep, eq, er, es, aN, et, eu, br, f, ev int32
	var bs, aO, ew, bt, ex, ey, an, ez, eA, ao, eB, bu, eC, bv, eD, bw int32
	var eE, bx, by, eF, eG, eH, eI, eJ, eK, aP, eL, eM, eN, bz, eO, aQ int32
	var eP, eQ, eR, eS, eT, eU, aR, eV, eW, eX, ap, aS, aT, eY, eZ, e0 int32
	var e1, e2, e3, e4, aU, e5, bA, e6, e7, aV, e8, bB, e9, fa, bC, bD int32
	var fb, fc, fd, fe, ff, fg, aW, fh, fi, fj, fk, fl, l, n, o, p int32
	var q, fm, fn, fo, fp, fq, fr, y, fs, ft, fu int32
	z = 0
	bE = m.G1
	if bE == 2 {
		goto n
	}
	d = l0
	aq = l1
	aX = z
	ar = z
	as = z
o:
	bO = m.G1
	if bO == 2 {
		goto p
	}
	g = z
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	B = aq
	s = aX
s:
	bX = m.G1
	aY = 0
	if base.B2i32(bX == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	c = B
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	e = ar
	h = as
w:
	b2 = m.G1
	if b2|h == 0 {
		goto x
	}
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	t = c
z:
	cI = m.G1
	if t != 0 {
		goto A
	}
	a6 = 1
B:
	if a6 != 0 {
		goto C
	}
	aH = t
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	Y = d
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	bo = aH
H:
	aL = Y
	ak = bo
e:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	w = aL
	al = ak
f:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	aQ = al
K:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	fl = m.G1
	if fl == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bJ
	aq = bN
	aX = bK
	ar = bL
	as = bM
	goto o
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	m.StepsLeft = b
	return 0
p:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto q
r:
	bW = m.G0
	A = bW - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq
	B = A + 12
	s = A
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn4359(m, B)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = d
		n = B
		o = ar
		p = as
		q = 0
		goto a
	}
	c = bY
	goto u
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = b1
	h = base.B2i32(c == 0)
	goto w
x:
	if base.B2i32(c&14 == 0)&base.B2i32(170 < uint32(c)) != 0 {
		aL = d
		ak = c
		goto e
	}
	if base.B2i32(c&14 == 10)&base.B2i32(170 < uint32(c)) != 0 {
		aL = d
		ak = c
		goto e
	}
	w = d
	al = c
	goto f
y:
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto O
	}
	at = e
	aZ = C
	au = C
	av = C
P:
	cd = m.G1
	if cd == 2 {
		goto Q
	}
	E = C
R:
	ck = m.G1
	if ck == 0 {
		goto S
	}
	G = at
	i = aZ
T:
	cm = m.G1
	a0 = 0
	if base.B2i32(cm == a0)|base.B2i32(E == a0) != 0 {
		goto U
	}
	H = au
V:
	cp = m.G1
	if cp == 0 {
		goto W
	}
	I = G
	J = av
X:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(E == 1) != 0 {
		goto Y
	}
	K = I
Z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(E == 2) != 0 {
		goto aa
	}
	a3 = K
ab:
	cx = m.G1
	if cx == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	cH = m.G1
	if cH == a5 {
		l = d
		n = c
		o = e
		p = h
		q = a5
		goto a
	}
	t = a4
	goto z
O:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	ca = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	at = b9
	aZ = ca
	au = cc
	av = cb
	goto P
c:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ax
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	a4 = 0
	goto g
Q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	E = cj
	goto R
S:
	cl = m.G0
	F = cl - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = at
	G = F + 12
	i = F
	goto T
U:
	m.StepsLeft = b - 1
	cn = Fn4055(m, G)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aw = G
		ax = au
		ay = av
		az = 0
		goto c
	}
	H = cn
	goto V
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	I = a1
	J = cq
	goto X
Y:
	m.StepsLeft = b - 1
	cs = Fn606(m, I)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	ct = m.G1
	if ct == a2 {
		aw = I
		ax = H
		ay = J
		az = a2
		goto c
	}
	K = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	cv = Fn4340(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aw = K
		ax = H
		ay = J
		az = 2
		goto c
	}
	a3 = cv
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.G0 = i + 16
	a4 = base.B2i32(a3 == 0)
	goto g
A:
	a6 = cI
	goto B
C:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 2) != 0 {
		goto ad
	}
	X = t
ae:
	do = m.G1
	if do == 0 {
		goto af
	}
	be = X
ag:
	aH = be
	goto D
ad:
	N = 0
	cK = m.G1
	if cK == 2 {
		goto ah
	}
	aA = e
	a7 = N
	aB = N
	aC = N
ai:
	cT = m.G1
	if cT == 2 {
		goto aj
	}
	P = N
ak:
	c0 = m.G1
	if c0 == 0 {
		goto al
	}
	R = aA
	j = a7
am:
	c2 = m.G1
	a8 = 0
	if base.B2i32(c2 == a8)|base.B2i32(P == a8) != 0 {
		goto an
	}
	S = aB
ao:
	c5 = m.G1
	if c5 == 0 {
		goto ap
	}
	T = R
	U = aC
aq:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(P == 1) != 0 {
		goto ar
	}
	V = T
as:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(P == 2) != 0 {
		goto at
	}
	bb = V
au:
	dd = m.G1
	if dd == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = m.G1
	if dn == 1 {
		l = d
		n = t
		o = e
		p = h
		q = 2
		goto a
	}
	X = bc
	goto ae
ah:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(O)))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aA = cP
	a7 = cQ
	aB = cS
	aC = cR
	goto ai
d:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bc = 0
	goto h
aj:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	P = cZ
	goto ak
al:
	c1 = m.G0
	Q = c1 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aA
	R = Q + 12
	j = Q
	goto am
an:
	m.StepsLeft = b - 1
	c3 = Fn4055(m, R)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aD = R
		aE = aB
		aF = aC
		aG = 0
		goto d
	}
	S = c3
	goto ao
ap:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	T = a9
	U = c6
	goto aq
ar:
	m.StepsLeft = b - 1
	c8 = Fn606(m, T)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c9 = m.G1
	if c9 == ba {
		aD = T
		aE = S
		aF = U
		aG = ba
		goto d
	}
	V = c8
	goto as
at:
	m.StepsLeft = b - 1
	db = Fn4340(m, S, U, V, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aD = V
		aE = S
		aF = U
		aG = 2
		goto d
	}
	bb = db
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	bc = base.B2i32(bb == 10)
	goto h
af:
	bd = base.B2i32(X == 0)
	if X == 0 {
		w = d
		al = bd
		goto f
	}
	be = bd
	goto ag
E:
	dq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Y = dq
	goto F
G:
	Z = 0
	ds = m.G1
	if ds == 2 {
		goto aw
	}
	ab = Y
	bf = Z
	bg = Z
	ac = Z
ax:
	dB = m.G1
	if dB == 2 {
		goto ay
	}
	u = Z
az:
	dI = m.G1
	if dI == 0 {
		goto aA
	}
	ad = bf
	v = bg
aB:
	dL = m.G1
	if dL == 0 {
		goto aC
	}
	ae = ad
aD:
	dM = m.G1
	bi = 0
	if base.B2i32(dM == bi)|base.B2i32(u == bi) != 0 {
		goto aE
	}
aF:
	aI = ae
aG:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(u == 1) != 0 {
		goto aH
	}
	k = aI
aI:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
	af = ac
aK:
	dT = m.G1
	bk = 0
	if af&base.B2i32(dT == bk) == bk {
		goto aL
	}
	aK = k
aM:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(u == 3) != 0 {
		goto aN
	}
	bl = aK
aO:
	bm = bl
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		l = Y
		n = aH
		o = e
		p = h
		q = 3
		goto a
	}
	bo = bn
	goto H
aw:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = dx
	bf = dA
	bg = dy
	ac = dz
	goto ax
b:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ai
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ab
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	bn = 0
	goto i
ay:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	u = dH
	goto az
aA:
	dJ = m.G0
	bh = dJ - 16
	m.G0 = bh
	dK = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = dK
	v = bh
	goto aB
aC:
	if ad != 0 {
		aI = ad
		goto aG
	}
	ae = v + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5339(m, ae)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ag = ae
		ah = ac
		ai = 0
		goto b
	}
	goto aF
aH:
	m.StepsLeft = b - 1
	dP = Fn4334(m, ab)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dQ = m.G1
	if dQ == bj {
		ag = aI
		ah = ac
		ai = bj
		goto b
	}
	k = dP
	goto aI
aJ:
	dS = *(*int32)(unsafe.Add(a, _consts[51]))
	if dS == 0 {
		goto aR
	}
aS:
	af = base.B2i32(k == 0)
	goto aK
aR:
	m.StepsLeft = b - 1
	Fn5342(m, v+12)
	a = m.M
	b = m.StepsLeft
	goto aS
aL:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(u == 2) != 0 {
		goto aT
	}
	aJ = k
aU:
	dX = m.G1
	if dX == 0 {
		bm = aJ
		goto aP
	}
	aK = aJ
	goto aM
aT:
	m.StepsLeft = b - 1
	dV = Fn4335(m, k)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		ag = k
		ah = af
		ai = 2
		goto b
	}
	aJ = dV
	goto aU
aN:
	m.StepsLeft = b - 1
	dZ = Fn4336(m, ab, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		ag = aK
		ah = af
		ai = 3
		goto b
	}
	bl = dZ
	goto aO
aQ:
	m.G0 = v + 16
	bn = bm
	goto i
I:
	m.G0 = s + 16
	m.StepsLeft = b
	return ak
J:
	bp = 0
	ee = m.G1
	if ee == 2 {
		goto aV
	}
	am = 17119568
	x = 29
	bq = bp
aW:
	em = m.G1
	if em == 2 {
		goto aX
	}
	aN = bp
aY:
	et = m.G1
	if et == 0 {
		goto aZ
	}
	f = bq
a0:
	ev = m.G1
	if ev == 0 {
		goto a1
	}
	aO = am
a2:
	ew = m.G1
	bt = 0
	if base.B2i32(ew == bt)|base.B2i32(aN == bt) != 0 {
		goto a3
	}
a4:
	ey = m.G1
	if ey == 0 {
		goto a5
	}
	an = aO
j:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	ao = an
a7:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aN == 1) != 0 {
		goto a8
	}
	bw = ao
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eO = m.G1
	if eO == 1 {
		l = w
		n = al
		o = e
		p = h
		q = 4
		goto a
	}
	aQ = bz
	goto K
aV:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	ek = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	am = ej
	x = ek
	bq = el
	goto aW
l:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = by
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bx
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = f
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	bz = 0
	goto k
aX:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aN = es
	goto aY
aZ:
	eu = m.G0
	br = eu - 32
	m.G0 = br
	f = br
	goto a0
a1:
	if am != 0 {
		an = am
		goto j
	}
	bs = 16938476
	if x == 0 {
		an = bs
		goto j
	}
	aO = bs
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bx = aO
		by = 0
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	eA = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eA
	ao = f + 12
	goto a7
a8:
	bu = 0
	m.StepsLeft = b - 1
	eC = Fn3981(m, ao, bu, bu)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eD = m.G1
	if eD == bv {
		bx = ao
		by = bv
		goto l
	}
	bw = eC
	goto a9
ba:
	m.G0 = f + 32
	bz = bw
	goto k
L:
	eQ = m.G1
	if eQ == 2 {
		goto bb
	}
	ap = aQ
	aS = w
	aT = e
bc:
	eY = m.G1
	if eY == 2 {
		goto bd
	}
	aU = 0
be:
	e5 = m.G1
	bA = 0
	if base.B2i32(e5 == bA)|base.B2i32(aU == bA) != 0 {
		goto bf
	}
	aV = ap
bg:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aU == 1) != 0 {
		goto bh
	}
bi:
	fa = m.G1
	if fa == 0 {
		goto bj
	}
bk:
	fk = m.G1
	if fk == 1 {
		l = w
		n = aQ
		o = e
		p = h
		q = 5
		goto a
	}
	goto M
bb:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ap = eV
	aS = eW
	aT = eX
	goto bc
m:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bD
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bC
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	goto bk
bd:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aU = e4
	goto be
bf:
	m.StepsLeft = b - 1
	e6 = Fn1052(m, ap, aS, aT)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bC = ap
		bD = 0
		goto m
	}
	aV = e6
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1138(m, aV)
	a = m.M
	b = m.StepsLeft
	bB = 1
	e9 = m.G1
	if e9 == bB {
		bC = aV
		bD = bB
		goto m
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ak, al, am, an, ao, h, ap, aq, ar, as, at, c, e, l, g int32
	var I, au, av, aw, ax, ay, az, aA, n, aB, aC, J, t, aD, u, i int32
	var aE, K, aF, L, aG, aH, d, aI, aJ, N, v, aK, o, O, P, Q int32
	var w, R, S, aL, p, x, q, aM, aN, aO, aP, aQ, aR, aS, aT, j int32
	var aU, aV, aW, aX, aY, aZ, a0, T, a1, U, r, a2, V, W, a3, a4 int32
	var X, a5, a6, a7, a8, a9, ba, Y, bb, bc, bd, be, bf, Z, aa, bg int32
	var s, bh, ab, bi, bj, ac, y, bk, z, bl, bm, bn, bo, bp, ad, bq int32
	var br, ae, af, bs, bt, bu, bv, bw, bx, by, ag, bz, bA, f, ah, bB int32
	var bC, A, B, bD, ai, bE, bF, bG, bH, bI, bJ, bK, bL, aj, bM, bN int32
	var bO, bP, bQ, C, D, E, F, G, bR, bS, bT, bU, bV, bW, k, bX int32
	var bY, bZ int32
	H = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	e = l1
	l = l2
	g = l3
	I = H
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	n = H
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	i = I
l:
	aE = m.G1
	if i != 0 {
		goto m
	}
	K = 1
n:
	if K != 0 {
		goto o
	}
	w = c
	R = e
	S = i
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	p = w
	x = R
	q = S
r:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	s = g
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	y = x
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ap
	e = at
	l = aq
	g = ar
	I = as
	goto h
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = G
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	m.StepsLeft = b
	return 0
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	n = aA
	goto j
k:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aC & 31
c:
	i = base.B2i32(u == e)
	goto l
b:
	J = 1
	t = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(t) <= 5)&(int32(base.Ui32(int32(43))>>(uint(t)%32))&J) == 0 {
		u = c&J | 20
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[61])))
	u = aD
	goto c
m:
	K = aE
	goto n
o:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(n == L) != 0 {
		goto z
	}
	d = i
A:
	aI = m.G1
	if aI != 0 {
		goto B
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	o = aJ & 31
e:
	O = base.B2i32(e != o)
	if e != o {
		p = c
		x = O
		q = d
		goto r
	}
	P = O
	Q = d
C:
	w = Q
	R = P
	S = d
	goto p
z:
	m.StepsLeft = b - 1
	aG = Fn2843(m, c, l, g, -1)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		C = c
		D = e
		E = g
		F = i
		G = 0
		goto a
	}
	d = aG
	goto A
B:
	P = e
	Q = c
	goto C
d:
	N = 1
	v = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(v) <= 5)&(int32(base.Ui32(int32(43))>>(uint(v)%32))&N) == 0 {
		o = d&N | 20
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[61])))
	o = aK
	goto e
q:
	m.StepsLeft = b
	return w
s:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	j = g
E:
	aU = m.G1
	if aU == 2 {
		goto F
	}
	T = 0
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	r = j
I:
	a2 = m.G1
	V = 0
	if base.B2i32(a2 == V)|base.B2i32(T == V) != 0 {
		goto J
	}
	X = r
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = 1
	bg = m.G1
	if bg == aa {
		C = p
		D = x
		E = g
		F = q
		G = aa
		goto a
	}
	s = Z
	goto t
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	j = aT
	goto E
M:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = W
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Y
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Y
	Z = 0
	goto f
F:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	T = a0
	goto G
H:
	if 170 < uint32(j) {
		goto N
	}
	U = j
O:
	r = U
	goto I
N:
	U = int32(uint32(j) >> 4)
	goto O
J:
	W = 0
	m.StepsLeft = b - 1
	a3 = Fn4333(m, r, W)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto M
	}
	X = a3
	goto K
L:
	Z = X
	goto f
u:
	ab = s + 12
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if bi&32 != 0 {
		goto P
	}
	ac = ab
Q:
	y = ac
	goto v
P:
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bj
	goto Q
w:
	z = 0
	bl = m.G1
	if bl == 2 {
		goto R
	}
	ae = z
	af = z
S:
	bs = m.G1
	if bs == 2 {
		goto T
	}
	ag = z
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
	A = ae
	B = af
W:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(ag == ai) != 0 {
		goto X
	}
Y:
	bF = m.G1
	if bF == 0 {
		goto Z
	}
aa:
	bP = m.G1
	if bP == 1 {
		C = p
		D = y
		E = s
		F = q
		G = 2
		goto a
	}
	goto x
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ad)))
	br = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bq
	af = br
	goto S
ab:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = B
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	goto aa
T:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ag = by
	goto U
V:
	bA = m.G0
	f = bA - 32
	m.G0 = f
	m.StepsLeft = b - 1
	ah = Fn2806(m, p)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	bC = Fn2806(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	A = f
	B = bB
	goto W
X:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16908764, A)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, c, d, G int32
	var T, H, I, av, aw, ax, ay, az, aA, aB, g, aC, aD, w, U, aE int32
	var V, J, aF, aG, aH, aI, aJ, aK, aL, x, h, i, aM, aN, aO, W int32
	var aP, X, aQ, Y, k, aR, aS, e, aT, aU, aV, l, aW, n, aX, o int32
	var y, K, aY, z, aZ, a0, a1, a2, a3, A, a4, a5, a6, a7, L, Z int32
	var aa, ab, a8, a9, ba, bb, bc, bd, be, N, bf, bg, O, bh, B, ac int32
	var P, C, bi, ad, bj, bk, D, bl, bm, ae, af, bn, bo, ag, bp, bq int32
	var ah, ai, br, bs, bt, bu, bv, bw, E, bx, by, bz, bA, aj, bB, Q int32
	var R, F, bC, S, bD, bE, p, q, r, s, t, u, bF, bG, bH, bI int32
	var bJ, bK, j, bL, bM, bN int32
	_ = bo
	v = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	d = l1
	G = l2
	T = v
	H = v
	I = v
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	g = v
j:
	aC = m.G1
	aD = m.G1
	if aD != 0 {
		goto k
	}
	w = base.B2i32(0 < c)
l:
	if w != 0 {
		goto m
	}
	U = 1
n:
	if U != 0 {
		goto o
	}
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	x = w
	h = H
	i = I
r:
	aM = m.G1
	if i&base.B2i32(aM == 0) != 0 {
		k = x
		goto c
	}
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	X = x
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	k = X
c:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	e = k
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	l = c
y:
	aW = m.G1
	if aW != 0 {
		goto z
	}
	n = base.B2i32(e == 0)
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
	K = n
C:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aj = K
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
	Q = l
	R = aj
	F = e
d:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ap
	d = au
	G = aq
	T = ar
	H = as
	I = at
	goto h
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = u
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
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
	g = aB
	goto j
k:
	w = T
	goto l
m:
	U = aC
	goto n
o:
	aE = m.G1
	V = 0
	if base.B2i32(aE == V)|base.B2i32(g == V) != 0 {
		goto K
	}
L:
	aG = m.G1
	if aG == 0 {
		goto M
	}
	goto p
K:
	J = 1
	m.StepsLeft = b - 1
	Fn4903(m, c, J, J)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == J {
		p = c
		q = d
		r = w
		s = H
		t = I
		u = 0
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	aL = Fn4895(m, aK)
	a = m.M
	b = m.StepsLeft
	x = c
	h = aI
	i = base.B2i32(aL == 0)
	goto r
s:
	m.StepsLeft = b - 1
	aO = Fn1634(m, h)
	a = m.M
	b = m.StepsLeft
	W = 1
	aP = m.G1
	if aP == W {
		p = c
		q = d
		r = x
		s = h
		t = i
		u = W
		goto a
	}
	X = aO
	goto t
u:
	Y = c - 1
	if Y != 0 {
		k = Y
		goto c
	}
	Q = c
	R = d
	F = 0
	goto d
v:
	if k != 1 {
		Q = c
		R = d
		F = k
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aS
	goto w
x:
	m.StepsLeft = b - 1
	aU = Fn2876(m, c, d, G)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		p = c
		q = d
		r = e
		s = h
		t = i
		u = 2
		goto a
	}
	l = aU
	goto y
z:
	n = d
	goto A
B:
	if n != 0 {
		y = n
		goto b
	}
	if e&3 != 0 {
		y = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&31 == 27 {
		y = o
		goto b
	}
	if o&2048 == 0 {
		aj = o
		goto F
	}
	y = o
b:
	K = y
	goto C
D:
	z = 0
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	L = l
	Z = z
	aa = z
	ab = z
O:
	a8 = m.G1
	if a8 == 2 {
		goto P
	}
	N = z
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	B = L
	ac = Z
	P = aa
	C = ab
S:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(N == ad) != 0 {
		goto T
	}
	D = B
U:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto V
	}
	ae = base.B2i32(D == 2)
W:
	if ae != 0 {
		goto X
	}
	af = 1
Y:
	if af != 0 {
		goto Z
	}
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		p = l
		q = K
		r = e
		s = h
		t = i
		u = 3
		goto a
	}
	goto E
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	L = a4
	Z = a7
	aa = a5
	ab = a6
	goto O
f:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	goto e
P:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	N = be
	goto Q
R:
	bg = m.G0
	O = bg - 16
	m.G0 = O
	m.StepsLeft = b - 1
	bh = Fn2805(m, L)
	a = m.M
	b = m.StepsLeft
	B = bh
	ac = 2
	P = O
	C = O + 15
	goto S
T:
	m.StepsLeft = b - 1
	bj = Fn4764(m, B, C, 2766)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		ah = B
		ai = 0
		goto f
	}
	D = bj
	goto U
V:
	ae = C
	goto W
X:
	af = bl
	goto Y
Z:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(N == 1) != 0 {
		goto ac
	}
ad:
	goto aa
ac:
	m.StepsLeft = b - 1
	bo = Fn4014(m, D)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bp = m.G1
	if bp == ag {
		ah = D
		ai = ag
		goto f
	}
	goto ad
ab:
	m.G0 = P + 16
	goto e
G:
	m.StepsLeft = b
	return l
H:
	S = 1
	m.StepsLeft = b - 1
	Fn4903(m, F, S, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == S {
		p = Q
		q = R
		r = F
		s = h
		t = i
		u = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, U, V, W, X, Y, c, Z, aa, ab, ac, ad, ae, af, ag, I int32
	var n, A, B, f, J, C, D, ah, ai, aj, ak, al, am, an, i, ao int32
	var ap, aq, ar, as, d, g, at, K, au, av, h, aw, L, j, k, ax int32
	var N, o, ay, az, p, q, r, aA, aB, O, aC, E, aD, P, F, G int32
	var H, aE, aF, s, aG, aH, aI, Q, R, S, T, aJ, aK, aL, t, u int32
	var v, w, x, y, z, aM, aN, aO, aP, aQ, aR, e, aS, aT, aU int32
	l = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	I = l0
	n = l1
	A = l2
	B = l3
	f = l4
	J = l
	C = l
	D = l
c:
	ah = m.G1
	if ah == 2 {
		goto d
	}
	i = l
e:
	ao = m.G1
	if ao == 0 {
		goto f
	}
	d = I
	g = J
g:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(i == K) != 0 {
		goto h
	}
	h = n
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	j = C
	k = D
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	p = h
	q = f
	r = g
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	E = d
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	P = E
	F = p
	G = q
	H = r
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	s = P
s:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	Q = s
	R = F
	S = G
	T = H
w:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = Z
	n = ag
	A = aa
	B = ab
	f = ac
	J = ad
	C = ae
	D = af
	goto c
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 32
	m.StepsLeft = b
	return 0
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	ar = Fn4895(m, aq)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	d = as
	g = ar
	goto g
h:
	m.StepsLeft = b - 1
	au = Fn1043(m, n, 17120260)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		t = d
		u = n
		v = f
		w = g
		x = C
		y = D
		z = 0
		goto a
	}
	h = au
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	j = base.B2i32(L == 10)
	k = L
	goto k
l:
	if j != 0 {
		P = d
		F = h
		G = f
		H = g
		goto q
	}
	if f != 2 {
		goto A
	}
	N = 0
B:
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = N
	o = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ay == 0 {
		Q = d
		R = h
		S = o
		T = g
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = az
	q = o
	r = base.B2i32(g != 0)
	goto m
A:
	N = f
	goto B
n:
	m.StepsLeft = b - 1
	aB = Fn4945(m, d, k, p, A, B, q, r)
	a = m.M
	b = m.StepsLeft
	O = 1
	aC = m.G1
	if aC == O {
		t = d
		u = p
		v = q
		w = r
		x = j
		y = k
		z = O
		goto a
	}
	E = aB
	goto o
p:
	m.StepsLeft = b
	return E
r:
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	s = aF
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, s, 16782371, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		t = s
		u = F
		v = G
		w = H
		x = j
		y = k
		z = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn1035(m, 16894889, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		t = Q
		u = R
		v = S
		w = T
		x = j
		y = k
		z = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bx, by, bz, bA, bB, z, bC, bD, bE, bF, n, A, ag, aJ, bG int32
	var bH, bI, bJ, bK, bL, bM, g, bN, bO, aK, h, bP, aL, aM, bQ, bR int32
	var bS, bT, bU, aN, bV, bW, c, aO, bX, bY, bZ, b0, b1, b2, b3, o int32
	var b4, b5, ah, b6, aP, ai, b7, aQ, aR, b8, b9, B, ca, aS, cb, cc int32
	var aT, cd, C, ce, cf, D, cg, ch, ci, E, cj, ck, cl, F, cm, G int32
	var H, I, cn, co, cp, cq, cr, cs, aU, ct, cu, cv, aV, cw, p, cx int32
	var cy, J, cz, K, cA, cB, cC, cD, cE, i, cF, cG, cH, cI, cJ, cK int32
	var aj, L, ak, q, al, aW, cL, cM, cN, cO, cP, cQ, cR, am, cS, cT int32
	var e, an, N, ao, O, cU, aX, ap, cV, aY, aZ, cW, cX, aq, cY, cZ int32
	var ar, as, c0, c1, a0, c2, a1, c3, a2, a3, a4, a5, c4, c5, c6, c7 int32
	var c8, c9, j, da, db, dc, a6, a7, dd, r, de, a8, a9, df, ba, dg int32
	var dh, s, di, bb, dj, dk, dl, dm, dn, bc, do, dp, d, bd, dq, dr int32
	var ds, dt, du, dv, dw, t, dx, dy, at, dz, be, au, dA, bf, bg, dB int32
	var dC, P, dD, bh, dE, dF, bi, dG, Q, dH, dI, R, dJ, dK, dL, S int32
	var dM, dN, dO, T, dP, U, V, W, dQ, dR, dS, dT, dU, dV, bj, dW int32
	var dX, dY, bk, dZ, X, d0, Y, d1, d2, d3, Z, d4, d5, d6, d7, av int32
	var aw, d8, aa, d9, ea, eb, ec, ed, k, ee, ef, eg, eh, ei, ej, ax int32
	var ab, ay, u, az, bl, ek, el, em, en, eo, ep, eq, aA, er, es, f int32
	var aB, ac, aC, ad, et, bm, aD, eu, bn, bo, ev, ew, aE, ex, ey, aF int32
	var aG, ez, eA, bp, eB, bq, eC, br, bs, bt, bu, eD, eE, eF, eG, eH int32
	var eI, l, eJ, eK, eL, bv, eM, aH, eN, aI, eO, bw, eP, eQ, v, w int32
	var x, y, eR, eS, eT, eU, eV, eW, ae, eX, eY, eZ int32
	af = 0
	bx = m.G1
	if bx == 2 {
		goto l
	}
	n = l0
	A = l1
	ag = af
	aJ = af
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	g = af
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	h = aJ
q:
	bP = m.G1
	aL = 0
	if base.B2i32(bP == aL)|base.B2i32(g == aL) != 0 {
		goto r
	}
	p = A
s:
	cx = m.G1
	if cx == 0 {
		goto t
	}
	J = ag
u:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	r = n
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	s = J
y:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	X = p
A:
	d0 = m.G1
	if d0 == 0 {
		goto B
	}
	Y = r
C:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	Z = X
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	av = Y
	aw = s
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	aH = Z
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = bC
	A = bF
	ag = bD
	aJ = bE
	goto m
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = y
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = h
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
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
	g = bM
	goto o
p:
	bO = m.G0
	aK = bO - 16
	m.G0 = aK
	h = aK
	goto q
r:
	aM = 0
	bQ = m.G1
	if bQ == 2 {
		goto K
	}
	c = A
	aO = aM
L:
	bX = m.G1
	if bX == 2 {
		goto M
	}
	o = aM
N:
	b4 = m.G1
	if b4 == 0 {
		goto O
	}
	ah = aO
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
	ai = ah
R:
	b7 = m.G1
	aQ = 0
	if base.B2i32(b7 == aQ)|base.B2i32(o == aQ) != 0 {
		goto S
	}
	B = ai
T:
	ca = m.G1
	if B != 0 {
		goto U
	}
	aS = 1
V:
	if aS == 0 {
		F = c
		goto d
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(o == 1) != 0 {
		goto W
	}
	C = c
X:
	ce = m.G1
	if ce == 0 {
		goto Y
	}
	D = B
Z:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 2) != 0 {
		goto aa
	}
	E = C
ab:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 3) != 0 {
		goto ac
	}
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	F = E
d:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		v = n
		w = A
		x = ag
		y = 0
		goto a
	}
	p = aV
	goto s
K:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	bW = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c = bV
	aO = bW
	goto L
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = I
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = G
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aV = 0
	goto f
M:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	o = b3
	goto N
O:
	m.StepsLeft = b - 1
	b5 = Fn1042(m, c, 17120188)
	a = m.M
	b = m.StepsLeft
	ah = b5
	goto P
Q:
	if ah != 0 {
		F = c
		goto d
	}
	m.StepsLeft = b - 1
	aP = Fn1042(m, c, 17120260)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		F = c
		goto d
	}
	ai = aP
	goto R
S:
	aR = 1
	m.StepsLeft = b - 1
	b8 = Fn5007(m, c, 3457, aR)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aR {
		G = c
		H = ai
		I = 0
		goto b
	}
	B = b8
	goto T
U:
	aS = ca
	goto V
W:
	m.StepsLeft = b - 1
	cc = Fn3987(m, 16857097, 27)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cd = m.G1
	if cd == aT {
		G = c
		H = B
		I = aT
		goto b
	}
	C = cc
	goto X
Y:
	cf = *(*int32)(unsafe.Add(a, _consts[14]))
	D = cf
	goto Z
aa:
	m.StepsLeft = b - 1
	ch = Fn1020(m, D, C)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		G = C
		H = D
		I = 2
		goto b
	}
	E = ch
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1138(m, E)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = E
		H = D
		I = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aV = F
	goto f
t:
	cy = *(*int32)(unsafe.Add(a, _consts[62]))
	J = cy
	goto u
v:
	K = 0
	cA = m.G1
	if cA == 2 {
		goto ag
	}
	aj = J
	L = 3105
	ak = K
	q = 1862
	al = n
	aW = K
ah:
	cL = m.G1
	if cL == 2 {
		goto ai
	}
	am = K
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	N = aj
	ao = ak
	O = aW
al:
	cU = m.G1
	if N != 0 {
		goto am
	}
	aX = 1
an:
	ap = 0
	cV = m.G1
	if base.B2i32(cV == ap)|base.B2i32(am == ap) != 0 {
		goto ao
	}
	aY = ap
ap:
	if aY != 0 {
		goto aq
	}
	aq = ao
ar:
	cY = m.G1
	if cY == 0 {
		goto as
	}
	ar = N
	as = L
at:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(am == 1) != 0 {
		goto au
	}
	a1 = q
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	dd = m.G1
	if dd == a7 {
		v = n
		w = p
		x = J
		y = a7
		goto a
	}
	r = a6
	goto w
ag:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aj = cF
	L = cG
	ak = cH
	q = cI
	al = cJ
	aW = cK
	goto ah
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a5
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = O
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	a6 = 0
	goto g
ai:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	am = cR
	goto aj
ak:
	cT = m.G0
	e = cT - 32
	m.G0 = e
	an = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	N = base.B2i32(q == an)
	ao = an
	O = e
	goto al
am:
	aX = cU
	goto an
ao:
	aY = aX
	goto ap
aq:
	aZ = 0
	m.StepsLeft = b - 1
	cW = Fn2940(m, q, al, aZ, -1)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		a2 = N
		a3 = L
		a4 = ao
		a5 = aZ
		goto h
	}
	aq = cW
	goto ar
as:
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = O + 12
	as = cZ
	goto at
au:
	m.StepsLeft = b - 1
	c1 = Fn5061(m, 2859, ar, aq, as)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c2 = m.G1
	if c2 == a0 {
		a2 = ar
		a3 = as
		a4 = aq
		a5 = a0
		goto h
	}
	a1 = c1
	goto av
aw:
	m.G0 = O + 32
	a6 = a1
	goto g
x:
	a8 = 16
	a9 = r + a8
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = df + a8
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	dh = dg | 1
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(dh)
	s = a9
	goto y
z:
	bb = 0
	dj = m.G1
	if dj == 2 {
		goto ax
	}
	d = p
	bd = bb
ay:
	dq = m.G1
	if dq == 2 {
		goto az
	}
	t = bb
aA:
	dx = m.G1
	if dx == 0 {
		goto aB
	}
	at = bd
aC:
	dz = m.G1
	if dz == 0 {
		goto aD
	}
	au = at
aE:
	dA = m.G1
	bf = 0
	if base.B2i32(dA == bf)|base.B2i32(t == bf) != 0 {
		goto aF
	}
	P = au
aG:
	dD = m.G1
	if P != 0 {
		goto aH
	}
	bh = 1
aI:
	if bh == 0 {
		T = d
		goto e
	}
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(t == 1) != 0 {
		goto aJ
	}
	Q = d
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	R = P
aM:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(t == 2) != 0 {
		goto aN
	}
	S = Q
aO:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(t == 3) != 0 {
		goto aP
	}
aQ:
	dO = m.G1
	if dO == 0 {
		goto aR
	}
	T = S
e:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		v = r
		w = p
		x = s
		y = 2
		goto a
	}
	X = bk
	goto A
ax:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	d = do
	bd = dp
	goto ay
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = W
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = U
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = V
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bk = 0
	goto i
az:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	t = dw
	goto aA
aB:
	m.StepsLeft = b - 1
	dy = Fn1042(m, d, 17120188)
	a = m.M
	b = m.StepsLeft
	at = dy
	goto aC
aD:
	if at != 0 {
		T = d
		goto e
	}
	m.StepsLeft = b - 1
	be = Fn1042(m, d, 17120260)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		T = d
		goto e
	}
	au = be
	goto aE
aF:
	bg = 1
	m.StepsLeft = b - 1
	dB = Fn5007(m, d, 3457, bg)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bg {
		U = d
		V = au
		W = 0
		goto c
	}
	P = dB
	goto aG
aH:
	bh = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn3987(m, 16857097, 27)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dG = m.G1
	if dG == bi {
		U = d
		V = P
		W = bi
		goto c
	}
	Q = dF
	goto aK
aL:
	dI = *(*int32)(unsafe.Add(a, _consts[14]))
	R = dI
	goto aM
aN:
	m.StepsLeft = b - 1
	dK = Fn1020(m, R, Q)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		U = Q
		V = R
		W = 2
		goto c
	}
	S = dK
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1138(m, S)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		U = S
		V = R
		W = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bk = T
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	Y = h + 8
	goto C
D:
	m.StepsLeft = b - 1
	d2 = Fn172(m, 0, 2, Y)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		v = Y
		w = X
		x = s
		y = 3
		goto a
	}
	Z = d2
	goto E
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+16))))
	d7 = *(*int32)(unsafe.Add(a, _consts[62]))
	av = d6
	aw = d7
	goto G
H:
	aa = 0
	d9 = m.G1
	if d9 == 2 {
		goto aT
	}
	ax = aw
	ab = 3089
	ay = aa
	u = 1915
	az = Z
	bl = aa
aU:
	ek = m.G1
	if ek == 2 {
		goto aV
	}
	aA = aa
aW:
	er = m.G1
	if er == 0 {
		goto aX
	}
	ac = ax
	aC = ay
	ad = bl
aY:
	et = m.G1
	if ac != 0 {
		goto aZ
	}
	bm = 1
a0:
	aD = 0
	eu = m.G1
	if base.B2i32(eu == aD)|base.B2i32(aA == aD) != 0 {
		goto a1
	}
	bn = aD
a2:
	if bn != 0 {
		goto a3
	}
	aE = aC
a4:
	ex = m.G1
	if ex == 0 {
		goto a5
	}
	aF = ac
	aG = ab
a6:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aA == 1) != 0 {
		goto a7
	}
	bq = u
a8:
	eC = m.G1
	if eC == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eM = m.G1
	if eM == 1 {
		v = av
		w = Z
		x = aw
		y = 4
		goto a
	}
	aH = bv
	goto I
aT:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 24
	ed = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ax = ee
	ab = ef
	ay = eg
	u = eh
	az = ei
	bl = ej
	goto aU
k:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bu
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ad
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	bv = 0
	goto j
aV:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aA = eq
	goto aW
aX:
	es = m.G0
	f = es - 32
	m.G0 = f
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	ac = base.B2i32(u == aB)
	aC = aB
	ad = f
	goto aY
aZ:
	bm = et
	goto a0
a1:
	bn = bm
	goto a2
a3:
	bo = 0
	m.StepsLeft = b - 1
	ev = Fn2940(m, u, az, bo, -1)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		br = ac
		bs = ab
		bt = aC
		bu = bo
		goto k
	}
	aE = ev
	goto a4
a5:
	ey = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = ad + 12
	aG = ey
	goto a6
a7:
	m.StepsLeft = b - 1
	eA = Fn5061(m, 2859, aF, aE, aG)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eB = m.G1
	if eB == bp {
		br = aF
		bs = aG
		bt = aE
		bu = bp
		goto k
	}
	bq = eA
	goto a8
a9:
	m.G0 = ad + 32
	bv = bq
	goto j
J:
	aI = 16
	eO = *(*int32)(unsafe.Add(a, uint32(aH+aI)))
	bw = eO + aI
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	eQ = av&2 | eP&253
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(eQ)
	m.G0 = h + aI
	m.StepsLeft = b
	return aH
}
func Fn3090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, r, e int32
	var C, s, J, t, D, an, u, ao, ap, aq, ar, as, at, au, j, av int32
	var K, aw, ax, f, ay, az, v, aA, aB, aC, aD, aE, aF, L, aG, aH int32
	var w, E, aI, aJ, aK, aL, aM, aN, aO, aP, N, aQ, aR, O, aS, aT int32
	var aU, aV, aW, aX, aY, P, aZ, a0, a1, Q, R, a2, c, a3, a4, x int32
	var y, a5, a6, a7, a8, a9, ba, S, bb, bc, z, F, bd, be, bf, bg int32
	var bh, bi, bj, bk, T, bl, bm, U, bn, bo, bp, bq, br, bs, bt, V int32
	var bu, bv, bw, W, bx, g, by, A, bz, X, Y, G, bA, bB, bC, Z int32
	var B, bD, H, bE, bF, bG, bH, aa, I, bI, k, l, n, o, p, q int32
	var bJ, bK, bL, bM, bN, bO, h, bP, bQ, bR int32
	i = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	r = l0
	e = l1
	C = i
	s = i
	J = i
	t = i
	D = i
g:
	an = m.G1
	if an != 0 {
		goto h
	}
	u = 0
i:
	ao = m.G1
	if ao == 2 {
		goto j
	}
	j = i
k:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(j == K) != 0 {
		goto l
	}
	f = D
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	v = C
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	c = v
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	x = s
	y = t
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	g = e
u:
	by = m.G1
	if by != 0 {
		goto v
	}
	A = base.B2i32(g == 2)
w:
	bz = m.G1
	if bz == 0 {
		goto x
	}
	G = x
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	Z = G
A:
	B = Z
b:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	H = g
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
E:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
	aa = u
G:
	I = aa
c:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = ag
	e = am
	C = ah
	s = ai
	J = aj
	t = ak
	D = al
	goto g
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 28
	m.StepsLeft = b
	return 0
h:
	u = J
	goto i
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto k
l:
	m.StepsLeft = b - 1
	aw = Fn1043(m, r, 17120428)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		k = e
		l = C
		n = s
		o = t
		p = D
		q = 0
		goto a
	}
	f = aw
	goto m
n:
	az = *(*int32)(unsafe.Add(a, _consts[63]))
	v = az
	goto o
p:
	aB = m.G1
	if aB == 2 {
		goto I
	}
	w = e
	E = v
J:
	aI = m.G1
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	N = 0
L:
	if base.B2i32(aI == 0)|base.B2i32(N == 0) != 0 {
		goto M
	}
	O = w
N:
	aS = m.G1
	if aS == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = 1
	a2 = m.G1
	if a2 == R {
		k = e
		l = v
		n = s
		o = t
		p = f
		q = R
		goto a
	}
	c = Q
	goto q
I:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	w = aG
	E = aH
	goto J
P:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = w
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	Q = 0
	goto d
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	N = aP
	goto L
M:
	m.StepsLeft = b - 1
	aQ = Fn4807(m, w, E, 2)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto P
	}
	O = aQ
	goto N
O:
	Q = O
	goto d
r:
	a4 = *(*int32)(unsafe.Add(a, _consts[64]))
	x = 0
	y = a4
	goto s
t:
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	z = e
	F = y
R:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto S
	}
	T = 0
T:
	if base.B2i32(bd == 0)|base.B2i32(T == 0) != 0 {
		goto U
	}
	U = z
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = m.G1
	if bx == 1 {
		k = e
		l = c
		n = x
		o = y
		p = f
		q = 2
		goto a
	}
	g = W
	goto u
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	bc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	z = bb
	F = bc
	goto R
X:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	W = 0
	goto e
S:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	T = bk
	goto T
U:
	m.StepsLeft = b - 1
	bl = Fn4807(m, z, F, 2)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto X
	}
	U = bl
	goto V
W:
	W = U
	goto e
v:
	A = y
	goto w
x:
	if A != 0 {
		B = x
		goto b
	}
	X = 0
	Y = base.B2i32(g&1 == X)
	if Y != X {
		G = Y
		goto y
	}
	B = g >> 1
	goto b
z:
	m.StepsLeft = b - 1
	bB = Fn2657(m, g)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = g
		l = c
		n = G
		o = A
		p = f
		q = 3
		goto a
	}
	Z = bB
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	H = base.B2i32(c == 2)
	goto C
D:
	if H != 0 {
		I = u
		goto c
	}
	if c&1 == 0 {
		goto E
	}
	I = c >> 1
	goto c
F:
	m.StepsLeft = b - 1
	bG = Fn2657(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = H
		l = c
		n = B
		o = A
		p = f
		q = 4
		goto a
	}
	aa = bG
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = I
	m.StepsLeft = b
	return r
}
func Fn3135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, n, d, O int32
	var P, A, B, aI, aJ, aK, aL, aM, aN, aO, i, aP, aQ, Q, aR, aS int32
	var R, C, S, T, o, e, aT, U, V, W, X, aU, j, c, p, k int32
	var aV, Y, Z, aW, aX, l, aY, aa, aZ, ab, ac, D, ad, ae, a0, a1 int32
	var a2, q, a3, E, a4, a5, af, ag, ah, F, G, ai, aj, ak, al, a6 int32
	var am, an, a7, ao, a8, a9, H, ap, ba, bb, bc, I, bd, r, s, t int32
	var be, bf, aq, bg, ar, bh, bi, as, J, K, L, bj, bk, u, bl, bm int32
	var bn, at, au, av, aw, bo, bp, N, bq, br, bs, v, w, x, y, z int32
	var bt, bu, bv, bw, bx, by, g, bz, bA, bB int32
	h = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	n = l0
	d = l1
	O = h
	P = h
	A = h
	B = h
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	i = h
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	o = O
	e = P
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	j = n
	c = o
	p = A
	k = B
l:
	aV = m.G1
	Y = 0
	if base.B2i32(aV == Y)|base.B2i32(i == Y) != 0 {
		goto m
	}
	l = p
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	r = j
	s = c
	t = k
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	ar = r
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	as = ar
	J = s
	K = l
	L = t
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	u = as
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	at = u
	au = J
	av = K
	aw = L
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	N = at
B:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = aC
	d = aH
	O = aD
	P = aE
	A = aF
	B = aG
	goto f
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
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
	i = aO
	goto h
i:
	aQ = m.G0
	Q = aQ - 16
	m.G0 = Q
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 < uint32(aS-1) {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if R == 0 {
		goto a
	}
	C = R
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17120776 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if S != 0 {
		C = S
		goto F
	}
a:
	T = 0
H:
	o = base.B2i32(T == 0)
	e = Q
	goto j
G:
	T = 1
	goto H
k:
	if o != 0 {
		as = n
		J = o
		K = A
		L = B
		goto t
	}
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(d+U)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(n+U)))
	X = W + 20
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	j = W
	c = V
	p = aU
	k = X
	goto l
m:
	Z = 0
	m.StepsLeft = b - 1
	aW = Fn3944(m, p, c, Z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		v = j
		w = c
		x = p
		y = k
		z = Z
		goto c
	}
	l = aW
	goto n
o:
	if l == 0 {
		at = j
		au = c
		av = l
		aw = k
		goto z
	}
	aa = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+29))))
	if aZ != 0 {
		goto b
	}
	ab = c - -64
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac <= 0 {
		goto b
	}
	D = ac
	ad = aa
	ae = aa
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+60)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	q = ad
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = base.I32_rem_s(q+a1, a0)
	E = a2 + a3<<4
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a4 == 7 {
		goto K
	}
L:
	af = q + 1
	if af < D {
		q = af
		goto J
	}
	if ae != 0 {
		G = D
		goto d
	}
b:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	r = bd
	s = e + 12
	t = e + 8
	goto p
M:
	if G <= 0 {
		goto b
	}
	ai = c + 60
	aj = c - -64
	ak = c + 72
	al = G
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	am = *(*int32)(unsafe.Add(a, uint32(ai)))
	an = *(*int32)(unsafe.Add(a, uint32(c+68)))
	a7 = base.I32_rem_s(am, an)
	ao = a6 + a7<<4
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a8 != 5 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if a9 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 5
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	I = bc
P:
	if 0 < I {
		al = I
		goto N
	}
	goto b
d:
	goto M
Q:
	*(*int32)(unsafe.Add(a, uint32(E))) = 5
	ag = 1
	ah = q + ag
	F = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ah < F {
		D = F
		ad = ah
		ae = ag
		goto I
	}
	G = F
	goto d
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if a5 == j+4 {
		goto Q
	}
	goto L
O:
	H = 1
	ap = al - H
	*(*int32)(unsafe.Add(a, uint32(aj))) = ap
	ba = base.I32_rem_s(am+H, an)
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb + H
	I = ap
	goto P
q:
	m.StepsLeft = b - 1
	bf = Fn3954(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bg = m.G1
	if bg == aq {
		v = r
		w = s
		x = l
		y = t
		z = aq
		goto c
	}
	ar = bf
	goto r
s:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn6053(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return d
u:
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	u = bk
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16790436, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = u
		w = J
		x = K
		y = L
		z = 2
		goto c
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	N = bp
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16788730, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		v = N
		w = au
		x = av
		y = aw
		z = 3
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, K, L, N, O, P, f, Q, R, S, T, U, V, e, d, g int32
	var C, D, x, W, X, Y, Z, aa, ab, ac, k, ad, ae, af, n, h int32
	var ag, E, ah, ai, y, aj, F, ak, c, l, al, am, G, an, o, ao int32
	var H, ap, p, aq, ar, q, as, at, au, z, av, I, aw, i, A, ax int32
	var ay, B, az, aA, aB, aC, J, r, s, t, u, v, aD, aE, aF, aG int32
	var aH, aI, j, aJ, aK, aL int32
	w = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	e = l0
	d = l1
	g = l2
	C = l3
	D = w
	x = w
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	k = w
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	n = C
	h = D
j:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(k == E) != 0 {
		goto k
	}
	y = n
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	c = y
	l = x
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	o = e
p:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	p = o
c:
	aq = m.G1
	if aq == 0 {
		goto s
	}
	q = p
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
	z = q
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	i = z
	A = c
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	B = d
z:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
a:
	aB = m.G1
	if aB == 0 {
		goto B
	}
d:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 24
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = Q
	d = V
	g = R
	C = S
	D = T
	x = U
	goto f
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	k = ac
	goto h
i:
	ae = *(*int32)(unsafe.Add(a, uint32(g+8)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	n = af
	h = ae
	goto j
k:
	m.StepsLeft = b - 1
	ah = Fn3155(m, n, h)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = e
		s = d
		t = n
		u = x
		v = 0
		goto b
	}
	y = ah
	goto l
m:
	if y != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	c = F
	l = base.B2i32(F == ak)
	goto n
o:
	if l != 0 {
		p = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	am = base.B2i32(c == 0)
	if c == 0 {
		p = am
		goto c
	}
	G = c & 3
	if G != 0 {
		p = G
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = an
	goto p
q:
	m.StepsLeft = b - 1
	Fn1499(m, o, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	ap = m.G1
	if ap == H {
		r = o
		s = d
		t = c
		u = l
		v = H
		goto b
	}
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	q = ar
	goto t
u:
	m.StepsLeft = b - 1
	at = Fn3155(m, q, h)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		r = q
		s = d
		t = c
		u = l
		v = 2
		goto b
	}
	z = at
	goto v
w:
	if z != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	i = I
	A = base.B2i32(I == aw)
	goto x
y:
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = ay
	goto z
A:
	m.StepsLeft = b - 1
	Fn1499(m, B, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		r = i
		s = B
		t = A
		u = l
		v = 3
		goto b
	}
	goto a
B:
	m.StepsLeft = b
	return 0
C:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(J)
	m.StepsLeft = b
	return J
}
func Fn3245(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, C, aG, aH, aI, R, i, S, aJ, aK, aL int32
	var aM, aN, aO, aP, e, aQ, aR, T, aS, o, d, aT, U, p, aU, aV int32
	var aW, aX, aY, q, aZ, a0, a1, a2, j, V, W, X, a3, a4, a5, a6 int32
	var a7, a8, a9, Y, ba, bb, Z, bc, k, D, bd, be, aa, ab, bf, bg int32
	var ac, ad, ae, af, E, F, bh, ag, bi, bj, G, bk, bl, ah, ai, H int32
	var bm, bn, bo, bp, bq, br, bs, r, bt, bu, bv, aj, bw, l, bx, ak int32
	var by, I, bz, bA, s, bB, bC, t, bD, J, bE, bF, bG, bH, bI, u int32
	var bJ, bK, bL, bM, v, w, al, am, bN, bO, bP, bQ, bR, bS, bT, K int32
	var bU, an, bV, bW, bX, ao, ap, bY, n, L, bZ, aq, b0, ar, b1, b2 int32
	var N, b3, O, b4, b5, as, b6, b7, b8, b9, at, ca, cb, cc, au, av int32
	var cd, ce, cf, cg, ch, ci, x, cj, ck, cl, cm, c, aw, cn, co, y int32
	var cp, cq, cr, cs, ct, ax, cu, cv, ay, z, cw, az, cx, cy, A, cz int32
	var cA, cB, cC, P, cD, aA, cE, f, g, h, cF, cG, cH, cI, cJ, cK int32
	var Q, cL, cM, cN int32
	_ = b5
	B = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	R = l0
	i = B
	S = B
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	e = B
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	o = R
	d = S
k:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(e == U) != 0 {
		goto l
	}
	l = o
m:
	bx = m.G1
	if l != 0 {
		goto n
	}
	ak = 1
o:
	if ak != 0 {
		goto p
	}
	c = l
	aw = i
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	y = aw
s:
	cp = m.G1
	if cp|y == 0 {
		goto t
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
	ax = y
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	z = ax
x:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 4) != 0 {
		goto y
	}
	A = z
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
B:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
	P = A
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
F:
	aA = P
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	R = aG
	i = aI
	S = aH
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = h
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	m.StepsLeft = b
	return 0
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = aP
	goto i
j:
	aR = m.G0
	T = aR - 32
	m.G0 = T
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
	o = aS
	d = T
	goto k
l:
	p = 0
	aU = m.G1
	if aU == 2 {
		goto I
	}
	j = o
	V = p
	W = p
	X = p
J:
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	Y = p
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	k = V
	D = W
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	E = D
	F = X
P:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(Y == ag) != 0 {
		goto Q
	}
	G = j
R:
	bk = m.G1
	if bk != 0 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if G != 0 {
		goto T
	}
	ah = 0
U:
	ai = ah
V:
	H = ai
b:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		f = o
		g = i
		h = 0
		goto a
	}
	l = aj
	goto m
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = aZ
	V = a2
	W = a0
	X = a1
	goto J
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	aj = 0
	goto c
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Y = a9
	goto L
M:
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	k = Z
	D = bc
	goto N
O:
	if D == 0 {
		goto Y
	}
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ac == 10 {
		goto aa
	}
	ad = ac
ab:
	H = ad
	goto b
ac:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if af == ae {
		H = ae
		goto b
	}
	E = af
	F = k + 12
	goto P
Y:
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = *(*int32)(unsafe.Add(a, uint32(be+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	if ab != bg {
		goto ac
	}
	goto Z
aa:
	ad = 0
	goto ab
Q:
	m.StepsLeft = b - 1
	bi = Fn3944(m, E, j, F)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto X
	}
	G = bi
	goto R
S:
	ai = G
	goto V
T:
	ah = bl
	goto U
W:
	m.G0 = k + 16
	aj = H
	goto c
n:
	ak = bx
	goto o
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto ad
	}
	s = l
ae:
	bB = m.G1
	if bB == 0 {
		goto af
	}
	t = i
ag:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 2) != 0 {
		goto ah
	}
ai:
	c = s
	aw = t
	goto q
ad:
	I = 1
	m.StepsLeft = b - 1
	bz = Fn1441(m, I, 2508)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == I {
		f = l
		g = i
		h = I
		goto a
	}
	s = bz
	goto ae
af:
	bC = *(*int32)(unsafe.Add(a, _consts[65]))
	t = bC
	goto ag
ah:
	J = 0
	bE = m.G1
	if bE == 2 {
		goto aj
	}
	v = t
	w = s
	al = J
	am = J
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	K = J
am:
	bU = m.G1
	if bU == 0 {
		goto an
	}
	n = al
	L = am
ao:
	bZ = m.G1
	if n != 0 {
		goto ap
	}
	aq = 1
aq:
	if aq != 0 {
		goto ar
	}
	O = n
as:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(K == 1) != 0 {
		goto at
	}
au:
	b7 = m.G1
	if b7 == 0 {
		goto av
	}
d:
	cm = m.G1
	if cm == 1 {
		f = s
		g = t
		h = 2
		goto a
	}
	goto ai
aj:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = bJ
	w = bM
	al = bK
	am = bL
	goto ak
e:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = av
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	K = bT
	goto am
an:
	an = *(*int32)(unsafe.Add(a, _consts[51]))
	if an != 0 {
		goto aw
	}
	bV = *(*int32)(unsafe.Add(a, _consts[12]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	ao = bX
ax:
	ap = ao + 172
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	n = bY
	L = ap
	goto ao
aw:
	ao = an
	goto ax
ap:
	aq = bZ
	goto aq
ar:
	b0 = m.G1
	ar = 0
	if base.B2i32(b0 == ar)|base.B2i32(K == ar) != 0 {
		goto ay
	}
	N = n
az:
	b3 = m.G1
	if b3 == 0 {
		goto aA
	}
aB:
	O = N
	goto as
ay:
	m.StepsLeft = b - 1
	b1 = Fn3937(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		au = n
		av = 0
		goto e
	}
	N = b1
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto aB
at:
	m.StepsLeft = b - 1
	b5 = Fn3947(m, O, v, w)
	a = m.M
	b = m.StepsLeft
	as = 1
	b6 = m.G1
	if b6 == as {
		au = O
		av = as
		goto e
	}
	goto au
av:
	b8 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b8 == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = w
aE:
	goto d
aC:
	b9 = *(*int32)(unsafe.Add(a, _consts[12]))
	at = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(at+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(at+16)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+20)))
	if ca != cc {
		goto aE
	}
	goto aD
r:
	co = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	y = base.B2i32(co == 0)
	goto s
t:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = cq
	goto G
u:
	m.StepsLeft = b - 1
	cs = Fn3221(m, d, 16, c)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		f = c
		g = y
		h = 3
		goto a
	}
	ax = cs
	goto v
w:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cv) <= 1 {
		goto aF
	}
	ay = 4
aG:
	z = ay
	goto x
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	ay = 5
	goto aG
y:
	az = 4
	m.StepsLeft = b - 1
	cx = Fn364(m, d, z, az, 0, 66)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = c
		g = z
		h = az
		goto a
	}
	A = cx
	goto z
A:
	base.MemoryFill(m, d, int32(0), int32(16))
	goto B
C:
	m.StepsLeft = b - 1
	cB = Fn3222(m, 17121368, c, A)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		f = c
		g = A
		h = 5
		goto a
	}
	P = cB
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto F
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return aA
}
func Fn3283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aD, aE, aF, aG, aH, r, aI, aJ, aK, aL, c, s, W, X, aM int32
	var aN, aO, aP, aQ, aR, aS, f, aT, aU, Y, Z, i, d, D, aV, aa int32
	var aW, ab, E, j, k, ac, aX, aY, ad, aZ, a0, ae, t, a1, af, a2 int32
	var a3, a4, a5, a6, ag, a7, a8, u, ah, a9, ba, bb, bc, bd, be, bf int32
	var ai, bg, bh, F, bi, aj, bj, bk, ak, bl, bm, bn, bo, bp, bq, br int32
	var al, bs, bt, bu, am, an, bv, G, bw, v, bx, w, by, bz, bA, bB int32
	var bC, g, bD, bE, bF, bG, bH, bI, H, x, I, l, J, ao, bJ, bK int32
	var bL, bM, bN, bO, bP, K, bQ, bR, e, L, y, N, z, bS, ap, O int32
	var bT, aq, ar, bU, bV, P, bW, bX, Q, R, bY, bZ, as, b0, at, b1 int32
	var au, av, aw, ax, b2, b3, b4, b5, b6, b7, h, b8, b9, ca, ay, cb int32
	var az, cc, cd, aA, aB, S, ce, aC, T, cf, cg, A, ch, ci, cj, B int32
	var U, ck, V, cl, cm, n, o, p, cn, co, cp, cq, cr, cs, C, ct int32
	var cu, cv int32
	q = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	c = l0
	s = l2
	W = q
	X = q
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = q
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	i = W
	d = X
	D = q
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	aa = D
m:
	aW = m.G1
	if aW != 0 {
		goto n
	}
	if aa != 0 {
		aB = c
		S = i
		goto o
	}
	if c <= 0 {
		B = c
		U = i
		goto b
	}
	ab = base.B2i32(c != 1)
	if c != 1 {
		B = c
		U = ab
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	j = E
	k = ab
	ac = base.B2i32(E&1 == 0)
p:
	aX = m.G1
	if ac|aX == 0 {
		goto q
	}
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(f == ad) != 0 {
		goto r
	}
	ae = j
s:
	t = ae
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	G = t
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	v = G
x:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	az = v
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	aA = k
B:
	aB = az
	S = aA
o:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	aC = aB
	T = S
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	A = aC
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	B = A
	U = T
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cm = m.G1
	if cm == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aI
	s = aJ
	W = aL
	X = aK
	goto g
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = p
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	m.StepsLeft = b
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto i
j:
	aU = m.G0
	Y = aU - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(s+8)))
	i = Z
	d = Y
	D = base.B2i32(Z == 2)
	goto k
l:
	if D != 0 {
		aC = c
		T = i
		goto D
	}
	aa = base.B2i32(c == 0)
	goto m
n:
	j = c
	k = i
	ac = l1
	goto p
q:
	t = j >> 1
	goto t
r:
	m.StepsLeft = b - 1
	aZ = Fn2657(m, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		n = j
		o = k
		p = 0
		goto a
	}
	ae = aZ
	goto s
u:
	af = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	u = t
	ah = af
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ai = af
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	F = ah
R:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ai == aj) != 0 {
		goto S
	}
	ak = u
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = 1
	bv = m.G1
	if bv == an {
		n = t
		o = k
		p = an
		goto a
	}
	G = am
	goto v
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	u = a7
	ah = a8
	goto N
V:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = F
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	am = 0
	goto c
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto P
Q:
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	F = bh
	goto R
S:
	m.StepsLeft = b - 1
	bj = Fn169(m, F, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto V
	}
	ak = bj
	goto T
U:
	am = ak
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	v = d + 8
	goto x
y:
	w = 0
	by = m.G1
	if by == 2 {
		goto W
	}
	H = s
	x = 3073
	I = w
	l = 2148
	J = v
	ao = w
X:
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	K = w
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	y = H
	N = I
	z = ao
ab:
	bS = m.G1
	if y != 0 {
		goto ac
	}
	ap = 1
ad:
	O = 0
	bT = m.G1
	if base.B2i32(bT == O)|base.B2i32(K == O) != 0 {
		goto ae
	}
	aq = O
af:
	if aq != 0 {
		goto ag
	}
	P = N
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	Q = y
	R = x
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(K == 1) != 0 {
		goto ak
	}
	at = l
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		n = v
		o = k
		p = 2
		goto a
	}
	az = ay
	goto z
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = bD
	x = bE
	I = bF
	l = bG
	J = bH
	ao = bI
	goto X
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	ay = 0
	goto d
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	K = bP
	goto Z
aa:
	bR = m.G0
	e = bR - 32
	m.G0 = e
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	y = base.B2i32(l == L)
	N = L
	z = e
	goto ab
ac:
	ap = bS
	goto ad
ae:
	aq = ap
	goto af
ag:
	ar = 0
	m.StepsLeft = b - 1
	bU = Fn2940(m, l, J, ar, -1)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		au = y
		av = x
		aw = N
		ax = ar
		goto e
	}
	P = bU
	goto ah
ai:
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = z + 12
	R = bX
	goto aj
ak:
	m.StepsLeft = b - 1
	bZ = Fn5061(m, 2859, Q, P, R)
	a = m.M
	b = m.StepsLeft
	as = 1
	b0 = m.G1
	if b0 == as {
		au = Q
		av = R
		aw = P
		ax = as
		goto e
	}
	at = bZ
	goto al
am:
	m.G0 = z + 32
	ay = at
	goto d
A:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = cd
	goto B
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return S
E:
	cg = *(*int32)(unsafe.Add(a, _consts[66]))
	A = cg
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16846706, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = A
		o = T
		p = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	V = 1
	m.StepsLeft = b - 1
	Fn4903(m, B, V, V)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == V {
		n = B
		o = U
		p = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3341(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aw, ax, ay, az, aA, ab, aB, aC, c, ac, aD, aE, aF, aG, aH int32
	var aI, aJ, e, aK, r, aL, aM, ad, ae, P, af, aN, aO, s, aP, ag int32
	var aQ, aR, t, aS, Q, ah, R, aT, f, aU, aV, j, aW, aX, aY, aZ int32
	var a0, g, a1, a2, a3, a4, a5, a6, S, h, u, ai, v, w, a7, a8 int32
	var a9, ba, bb, bc, bd, k, be, bf, x, y, d, bg, aj, bh, bi, ak int32
	var bj, bk, z, bl, al, bm, bn, T, am, bo, bp, an, ao, bq, A, B int32
	var C, br, bs, bt, l, bu, U, bv, bw, D, bx, by, bz, E, bA, ap int32
	var F, G, H, I, J, bB, bC, bD, bE, bF, bG, i, bH, bI, bJ, aq int32
	var ar, bK, V, bL, K, bM, as, bN, bO, at, L, W, bP, n, X, bQ int32
	var bR, N, bS, bT, bU, au, Y, Z, bV, bW, aa, bX, bY, bZ, o, p int32
	var q, b0, b1, b2, b3, b4, b5, av, b6, b7, b8 int32
	O = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	ac = O
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	e = O
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	r = c & 1
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	P = r
	af = O
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	s = P
q:
	aP = m.G1
	ag = 0
	if base.B2i32(aP == ag)|base.B2i32(e == ag) != 0 {
		goto r
	}
	t = s
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	ah = t
u:
	R = ah
v:
	aT = m.G1
	if aT != 0 {
		goto w
	}
	f = R&31 - 5
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
z:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	V = c
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	K = V
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	at = K
F:
	L = at
	W = f
c:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	n = L
	X = W
d:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	N = X
I:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	au = n
K:
	Y = au
	Z = N
e:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	aa = Y
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = aB
	ac = aC
	goto i
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(av))) = o
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = p
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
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
	e = aJ
	goto k
l:
	r = ac
	goto m
n:
	if r != 0 {
		L = c
		W = r
		goto c
	}
	aM = base.B2i32(c == 0)
	if c == 0 {
		n = c
		X = aM
		goto d
	}
	ad = c & 2
	if ad != 0 {
		n = c
		X = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	P = ae
	af = base.B2i32(ae&31 == 10)
	goto o
p:
	if af != 0 {
		R = P
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, _consts[67]))
	s = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = Fn2825(m, c, s)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = c
		p = s
		q = 0
		goto a
	}
	t = aQ
	goto s
t:
	if t == 0 {
		Y = c
		Z = t
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 10 {
		Y = c
		Z = Q
		goto e
	}
	ah = Q
	goto u
w:
	f = R
	goto x
y:
	switch f {
	case 0:
	default:
		K = c
		goto D
	case 5:
		L = c
		W = f
		goto c
	}
	goto z
A:
	j = 0
	aW = m.G1
	if aW == 2 {
		goto Q
	}
	S = c
	h = 10
	u = j
	ai = j
	v = j
	w = j
R:
	a7 = m.G1
	if a7 == 2 {
		goto S
	}
	k = j
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	y = S
	d = ai
V:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(k == aj) != 0 {
		goto W
	}
	ak = y
X:
	bj = m.G1
	if bj == 0 {
		goto Y
	}
	z = ak
Z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 1) != 0 {
		goto aa
	}
ab:
	bn = m.G1
	if bn == 0 {
		goto ac
	}
	A = z
	B = v
	C = w
ad:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto ae
	}
	l = A
af:
	bu = m.G1
	if bu != 0 {
		goto ag
	}
	U = base.B2i32(u == 0)
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
	D = l
aj:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 3) != 0 {
		goto ak
	}
al:
	bz = m.G1
	if bz == 0 {
		goto am
	}
	E = D
f:
	bA = m.G1
	if bA == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bK = m.G1
	if bK == ar {
		o = c
		p = f
		q = ar
		goto a
	}
	V = aq
	goto B
Q:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = a1
	h = a6
	u = a2
	ai = a3
	v = a4
	w = a5
	goto R
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = J
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	aq = 0
	goto g
S:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	k = bd
	goto T
U:
	bf = m.G0
	x = bf - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	y = x + 12
	d = x
	goto V
W:
	m.StepsLeft = b - 1
	bh = Fn4050(m, y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		F = y
		G = h
		H = v
		I = w
		J = 0
		goto b
	}
	ak = bh
	goto X
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = bk
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4054(m, z)
	a = m.M
	b = m.StepsLeft
	al = 1
	bm = m.G1
	if bm == al {
		F = z
		G = h
		H = v
		I = w
		J = al
		goto b
	}
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = T + 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if bo&32 != 0 {
		goto ao
	}
	an = am
ap:
	if u != 0 {
		goto aq
	}
	ao = d + 8
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(T+8)))
	A = bq
	B = an
	C = ao
	goto ad
ao:
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bp
	goto ap
aq:
	ao = 0
	goto ar
ae:
	m.StepsLeft = b - 1
	bs = Fn371(m, B, A, C, 0, h, 7)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		F = A
		G = h
		H = B
		I = C
		J = 2
		goto b
	}
	l = bs
	goto af
ag:
	U = h
	goto ah
ai:
	if U != 0 {
		E = l
		goto f
	}
	if l != 2 {
		E = l
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = bw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn376(m, D)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		F = D
		G = U
		H = B
		I = C
		J = 3
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = d + 16
	if E == 2 {
		goto as
	}
	ap = E
at:
	aq = ap
	goto g
as:
	ap = 1
	goto at
C:
	m.StepsLeft = b
	return V
E:
	as = 0
	m.StepsLeft = b - 1
	bN = Fn5050(m, K, 3377, as, as)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = K
		p = f
		q = 2
		goto a
	}
	at = bN
	goto F
G:
	m.StepsLeft = b
	return L
H:
	bR = *(*int32)(unsafe.Add(a, _consts[67]))
	N = bR
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn2825(m, n, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = n
		p = N
		q = 3
		goto a
	}
	au = bT
	goto K
L:
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16810856, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = aa
		p = Z
		q = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, X, Y, Z, aa, ab, k, ac, ad, ae, g, l, n, af, ag, ah int32
	var ai, aj, ak, al, o, am, z, an, ao, ap, aq, ar, d, as, at, au int32
	var av, aw, c, A, p, B, q, ax, ay, az, aA, aB, aC, aD, r, aE int32
	var C, aF, aG, aH, D, s, t, aI, E, F, aJ, aK, aL, aM, aN, G int32
	var aO, aP, h, H, aQ, i, aR, aS, aT, aU, aV, aW, aX, aY, I, aZ int32
	var a0, u, a1, J, a2, a3, v, a4, a5, a6, a7, a8, a9, K, ba, bb int32
	var bc, L, bd, j, be, bf, N, bg, O, bh, P, Q, bi, bj, bk, bl int32
	var bm, bn, e, bo, bp, bq, R, br, w, bs, bt, bu, bv, bw, bx, by int32
	var bz, x, bA, bB, bC, bD, bE, bF, bG, bH, S, bI, bJ, bK, bL, bM int32
	var bN, bO, T, bP, bQ, bR, bS, bT, U, bU, bV, V, W, bW, bX, bY int32
	var bZ, b0, b1, y, b2, b3, b4 int32
	f = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	g = l0
	l = l1
	n = l2
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	o = f
i:
	am = m.G1
	z = 0
	if base.B2i32(am == z)|base.B2i32(o == z) != 0 {
		goto j
	}
	w = g
k:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 1) != 0 {
		goto l
	}
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	m.StepsLeft = b
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = ac
	l = ad
	n = ae
	goto g
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = W
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	m.StepsLeft = b
	return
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
	an = m.G1
	if an == 2 {
		goto o
	}
	c = g
	A = f
	p = l
	B = f
	q = n
p:
	ax = m.G1
	if ax == 2 {
		goto q
	}
	r = f
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	s = A
	t = B
t:
	aI = m.G1
	E = 0
	if base.B2i32(aI == E)|base.B2i32(r == E) != 0 {
		goto u
	}
	j = c
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	O = j
x:
	bh = m.G1
	if bh == 0 {
		R = O
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		V = g
		W = 0
		goto a
	}
	w = R
	goto k
o:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = as
	A = au
	p = aw
	B = av
	q = at
	goto p
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	R = 0
	goto b
q:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = aD
	goto r
s:
	C = c + 12
	aF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&32 != 0 {
		goto y
	}
	D = C
z:
	s = D
	t = aF
	goto t
y:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aH
	goto z
u:
	F = 0
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	h = c
	H = F
B:
	aQ = m.G1
	if aQ != 0 {
		goto C
	}
	i = 0
D:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto E
	}
	I = F
F:
	if base.B2i32(aR == 0)|base.B2i32(I == 0) != 0 {
		goto G
	}
	u = h
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		P = c
		Q = 0
		goto c
	}
	j = L
	goto v
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	L = 0
	goto d
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = aO
	H = aP
	goto B
C:
	i = H
	goto D
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto F
G:
	m.StepsLeft = b - 1
	aZ = Fn604(m, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto J
	}
	u = aZ
	goto H
I:
	if u < 0 {
		v = i
		goto e
	}
	J = u & 16777215
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if a2 <= J {
		v = i
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J*12)+uint32(_consts[69])))
	v = a3
e:
	L = v
	goto d
w:
	m.StepsLeft = b - 1
	bf = Fn3402(m, s, t, j, p, q)
	a = m.M
	b = m.StepsLeft
	N = 1
	bg = m.G1
	if bg == N {
		P = j
		Q = N
		goto c
	}
	O = bf
	goto x
l:
	bt = m.G1
	if bt == 2 {
		goto K
	}
	x = w
L:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto M
	}
	S = 0
N:
	if base.B2i32(bA == 0)|base.B2i32(S == 0) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
R:
	U = 1
	bU = m.G1
	if bU == U {
		V = w
		W = U
		goto a
	}
	goto m
K:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	x = bz
	goto L
S:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + T
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = x
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + T
	goto R
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	S = bH
	goto N
O:
	m.StepsLeft = b - 1
	Fn1149(m, x, 6, 10)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Z, aa, ab, ac, ad, s, ae, af, ag, ah, t, N, H, e, ai int32
	var aj, ak, al, am, an, ao, f, ap, aq, i, ar, as, u, at, O, P int32
	var au, av, c, aw, Q, j, v, ax, R, ay, az, w, aA, aB, aC, x int32
	var y, z, aD, aE, aF, aG, aH, aI, I, aJ, aK, aL, A, J, B, aM int32
	var aN, aO, aP, aQ, aR, aS, K, aT, S, aU, aV, C, aW, T, aX, aY int32
	var U, V, aZ, a0, a1, a2, a3, a4, L, a5, a6, a7, W, X, a8, Y int32
	var g, D, h, a9, k, ba, bb, bc, E, bd, be, bf, d, bg, bh, bi int32
	var F, bj, l, n, o, p, q, bk, bl, bm, bn, bo, bp, G, bq, br int32
	var bs int32
	r = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	t = l0
	N = r
	H = r
	e = r
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	f = r
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	i = N
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	u = t
m:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(f == O) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	c = u
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	j = i
	v = H
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	x = j
	y = v
	z = e
u:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	Y = x
w:
	g = Y
	D = y
	h = z
b:
	a9 = m.G1
	if a9 != 0 {
		goto x
	}
	k = c + 12
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	E = g
A:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	d = E
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	F = d
c:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ae
	N = ah
	H = af
	e = ag
	goto g
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = q
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = p
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	f = ao
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(t+12)))
	i = aq
	goto k
l:
	switch i {
	case 0:
	default:
		F = i
		goto c
	case 2:
		c = t
		goto q
	}
	as = *(*int32)(unsafe.Add(a, _consts[14]))
	u = as
	goto m
n:
	P = 0
	m.StepsLeft = b - 1
	Fn1016(m, u, 16865441, P)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		l = u
		n = i
		o = H
		p = e
		q = P
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Q = 2
	j = Q
	v = base.B2i32(c == Q)
	goto s
t:
	if v != 0 {
		g = j
		D = v
		h = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ay = base.B2i32(R <= 0)
	if R <= 0 {
		g = j
		D = ay
		h = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+24)))
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	if w == -1 {
		g = j
		D = w
		h = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = aC
	y = w
	z = aB - w
	goto u
v:
	aE = m.G1
	if aE == 2 {
		goto I
	}
	A = x
	J = y
	B = z
J:
	aM = m.G1
	if aM == 2 {
		goto K
	}
	K = 0
L:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(K == S) != 0 {
		goto M
	}
	C = B
N:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(K == 1) != 0 {
		goto O
	}
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a8 = m.G1
	if a8 == X {
		l = c
		n = x
		o = y
		p = z
		q = X
		goto a
	}
	Y = W
	goto w
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	A = aJ
	J = aK
	B = aL
	goto J
e:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = V
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = A
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = U
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	W = 0
	goto d
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	K = aS
	goto L
M:
	m.StepsLeft = b - 1
	aU = Fn4066(m, A, J, B)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = B
		V = 0
		goto e
	}
	C = aU
	goto N
O:
	m.StepsLeft = b - 1
	Fn4052(m, C, A)
	a = m.M
	b = m.StepsLeft
	T = 1
	aX = m.G1
	if aX == T {
		U = C
		V = T
		goto e
	}
	goto P
Q:
	W = C
	goto d
x:
	k = D
	goto y
z:
	m.StepsLeft = b - 1
	bb = Fn3415(m, g)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = c
		n = g
		o = k
		p = h
		q = 2
		goto a
	}
	E = bb
	goto A
B:
	m.StepsLeft = b - 1
	be = Fn3408(m, E)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		l = c
		n = E
		o = k
		p = h
		q = 3
		goto a
	}
	d = be
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		F = d
		goto c
	}
	if d&3 != 0 {
		F = d
		goto c
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn1499(m, c, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = c
		n = d
		o = k
		p = h
		q = 4
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return F
}
func Fn3451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aA, aB, aC, aD, aE, E, aF, aG, aH, F, q, r, aI, aJ, aK int32
	var aL, aM, aN, aO, e, aP, aQ, f, aR, aS, s, aT, S, T, aU, aV int32
	var G, aW, H, aX, aY, aZ, a0, a1, U, a2, a3, t, V, a4, a5, a6 int32
	var a7, a8, a9, ba, W, bb, bc, I, bd, X, be, bf, Y, bg, bh, bi int32
	var bj, bk, bl, bm, Z, bn, bo, bp, aa, ab, bq, J, br, c, bs, ac int32
	var u, g, bt, h, ad, bu, bv, ae, af, bw, ag, v, bx, ah, by, bz int32
	var bA, bB, bC, ai, bD, bE, w, aj, bF, bG, bH, bI, bJ, bK, bL, ak int32
	var bM, bN, K, bO, al, bP, bQ, am, bR, bS, bT, bU, bV, bW, bX, an int32
	var bY, bZ, b0, ao, b1, i, b2, b3, x, b4, j, b5, b6, b7, b8, b9 int32
	var y, ca, cb, cc, cd, k, ap, aq, ar, ce, cf, cg, ch, ci, cj, ck int32
	var as, cl, cm, L, N, at, d, O, z, au, cn, co, P, cp, av, cq int32
	var cr, cs, ct, aw, ax, cu, cv, cw, cx, cy, cz, cA, A, cB, cC, cD int32
	var ay, cE, az, cF, B, C, cG, cH, Q, cI, cJ, cK, l, n, o, p int32
	var cL, cM, cN, cO, cP, cQ, R, cR, cS, cT int32
	_ = cq
	D = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	F = l0
	q = D
	r = D
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	e = D
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	f = F
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	s = f
m:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(e == S) != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	G = s
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	J = G
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	c = J
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	u = q
	g = r
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	v = u
y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	i = v
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	x = c
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	az = x
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	B = az
	C = i
b:
	cG = m.G1
	if cG == 0 {
		goto G
	}
	Q = B
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aF
	q = aH
	r = aG
	goto g
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = p
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = o
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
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
	e = aO
	goto i
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(F+12)))
	f = aQ
	goto k
l:
	switch f {
	case 0:
	default:
		c = f
		goto u
	case 2:
		G = f
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	s = aS
	goto m
n:
	T = 0
	m.StepsLeft = b - 1
	Fn1016(m, s, 16865441, T)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		l = s
		n = q
		o = r
		p = T
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = 0
	aX = m.G1
	if aX == 2 {
		goto L
	}
	t = H
	V = H
M:
	a4 = m.G1
	if a4 == 2 {
		goto N
	}
	W = H
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	I = V
Q:
	bd = m.G1
	X = 0
	if base.B2i32(bd == X)|base.B2i32(W == X) != 0 {
		goto R
	}
	Y = t
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = 1
	bq = m.G1
	if bq == ab {
		l = G
		n = q
		o = r
		p = ab
		goto a
	}
	J = aa
	goto s
L:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = a2
	V = a3
	goto M
U:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = I
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	aa = 0
	goto c
N:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	W = ba
	goto O
P:
	bc = *(*int32)(unsafe.Add(a, _consts[20]))
	I = bc
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn169(m, I, t)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto U
	}
	Y = be
	goto S
T:
	aa = Y
	goto c
t:
	m.StepsLeft = b
	return J
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = base.B2i32(ac == 0)
	g = ac
	goto w
x:
	if u != 0 {
		B = c
		C = u
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		B = c
		C = h
		goto b
	}
	ad = h + 12
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bu&32 != 0 {
		goto V
	}
	ae = ad
W:
	if ae == 0 {
		B = c
		C = h
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+68)))
	if af == 0 {
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = bw
Y:
	v = ag
	goto y
V:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bv
	goto W
X:
	ag = 0
	goto Y
z:
	ah = 0
	by = m.G1
	if by == 2 {
		goto Z
	}
	w = v
	aj = ah
aa:
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	ak = ah
ac:
	bM = m.G1
	if bM == 0 {
		goto ad
	}
	K = aj
ae:
	bO = m.G1
	al = 0
	if base.B2i32(bO == al)|base.B2i32(ak == al) != 0 {
		goto af
	}
	am = w
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = v
		o = g
		p = 2
		goto a
	}
	i = ao
	goto A
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ai)))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	w = bD
	aj = bE
	goto aa
ai:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = K
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	ao = 0
	goto d
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ak = bL
	goto ac
ad:
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
	K = bN
	goto ae
af:
	m.StepsLeft = b - 1
	bP = Fn169(m, K, w)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ai
	}
	am = bP
	goto ag
ah:
	ao = am
	goto d
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = b3
	goto C
D:
	j = 0
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	k = x
	ap = j
	aq = j
	ar = j
ak:
	ce = m.G1
	if ce == 2 {
		goto al
	}
	as = j
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	d = ap
	O = aq
	z = ar
	au = j
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
	P = k
aq:
	cp = m.G1
	av = 0
	if base.B2i32(cp == av)|base.B2i32(as == av) != 0 {
		goto ar
	}
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	aw = z
au:
	ax = aw
av:
	cu = m.G1
	if cu == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cE = m.G1
	if cE == 1 {
		l = x
		n = i
		o = g
		p = 3
		goto a
	}
	az = ay
	goto E
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = ca
	ap = cb
	aq = cd
	ar = cc
	goto ak
ax:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = O
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	ay = 0
	goto e
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	as = ck
	goto am
an:
	cm = m.G0
	L = cm - 32
	m.G0 = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = N
	at = *(*int32)(unsafe.Add(a, uint32(k+68)))
	d = L
	O = at
	z = N
	au = base.B2i32(at == N)
	goto ao
ap:
	if au != 0 {
		ax = z
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2268
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	co = *(*int32)(unsafe.Add(a, uint32(k+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = co
	P = d + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	cq = Fn3959(m, O, 2275, P)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ax
	}
	goto as
at:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aw = ct
	goto au
aw:
	m.G0 = d + 32
	ay = ax
	goto e
F:
	m.StepsLeft = b
	return i
G:
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = cH
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, Q, 16812938, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		l = Q
		n = C
		o = g
		p = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, as, at, au, av, h, aw, ax, ay, az, aA, c, o, B, V int32
	var f, aB, aC, aD, aE, aF, aG, aH, i, aI, aJ, W, j, aK, X, aL int32
	var aM, e, aN, aO, g, aP, aQ, aR, Y, aS, p, q, aT, aU, C, Z int32
	var D, aa, ab, r, E, aV, F, aW, aX, aY, aZ, a0, G, a1, a2, a3 int32
	var k, ac, ad, a4, a5, a6, a7, a8, a9, ba, H, bb, bc, bd, s, I int32
	var be, ae, bf, bg, d, bh, bi, bj, af, bk, bl, ag, ah, J, ai, bm int32
	var aj, ak, al, am, bn, bo, bp, bq, br, bs, K, bt, bu, bv, an, ao int32
	var bw, ap, L, N, t, bx, aq, O, P, Q, by, bz, u, bA, bB, bC int32
	var R, v, S, T, bD, bE, U, bF, bG, bH, w, x, y, z, A, bI int32
	var bJ, bK, bL, bM, bN, l, bO, bP, bQ int32
	n = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	o = l1
	B = n
	V = n
	f = n
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	i = n
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	j = V
k:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(i == X) != 0 {
		goto l
	}
	e = o
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	g = B
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	p = g
	q = f
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	r = c
	E = e
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ap = p
u:
	L = r
	N = E
	t = ap
b:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	aq = L
	O = N
	P = t
	Q = q
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	u = aq
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	R = u
	v = O
	S = P
	T = Q
c:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	U = R
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bH = m.G1
	if bH == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aw
	o = aA
	B = ax
	V = ay
	f = az
	goto g
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = A
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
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
	i = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 16
	m.G0 = W
	j = W
	goto k
l:
	m.StepsLeft = b - 1
	aL = Fn3384(m, c, o)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		w = c
		x = o
		y = B
		z = f
		A = 0
		goto a
	}
	e = aL
	goto m
n:
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = base.B2i32(aO == 0)
	goto o
p:
	if g != 0 {
		aq = c
		O = e
		P = g
		Q = f
		goto w
	}
	if e < 0 {
		R = c
		v = e
		S = g
		T = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aQ <= e {
		R = c
		v = e
		S = g
		T = f
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Y = 2
	aS = *(*int32)(unsafe.Add(a, uint32(aR+e<<(uint(Y)%32))))
	p = Y
	q = base.B2i32(aS < 0)
	goto q
r:
	if q != 0 {
		L = c
		N = e
		t = p
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+28)))
	C = *(*int32)(unsafe.Add(a, uint32(aU+e<<2)))
	Z = 0
	D = base.B2i32(C+1073741824 < Z)
	if D != Z {
		r = C
		E = D
		goto s
	}
	aa = 1
	ab = C << (uint(aa) % 32)
	L = ab
	N = D
	t = ab | aa
	goto b
t:
	F = 0
	aW = m.G1
	if aW == 2 {
		goto H
	}
	k = r
	ac = F
	ad = F
I:
	a4 = m.G1
	if a4 == 2 {
		goto J
	}
	H = F
K:
	bb = m.G1
	if bb == 0 {
		goto L
	}
	s = ac
	I = ad
M:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(H == ae) != 0 {
		goto N
	}
	d = s
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
Q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(H == 1) != 0 {
		goto R
	}
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	bw = m.G1
	if bw == ao {
		w = r
		x = E
		y = p
		z = q
		A = ao
		goto a
	}
	ap = an
	goto u
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = a1
	ac = a3
	ad = a2
	goto I
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = am
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	an = 0
	goto d
J:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	H = ba
	goto K
L:
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	s = bd
	I = bc
	goto M
N:
	m.StepsLeft = b - 1
	bf = Fn1440(m, s, I, 10, 20)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		al = s
		am = 0
		goto e
	}
	d = bf
	goto O
P:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi&-253953 | 57344
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	af = 1
	bk = m.G1
	if bk == af {
		al = d
		am = af
		goto e
	}
	goto S
T:
	ag = k >> 31
	ah = ag ^ k - ag
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&16384 != 0 {
		goto U
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	aj = J
	ak = 1
V:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ak
	if k < 0 {
		goto W
	}
X:
	an = d
	goto d
U:
	ai = J&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = ai
	ak = ah
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = aj & -8193
	goto X
v:
	m.G0 = j + 16
	m.StepsLeft = b
	return t
x:
	bz = *(*int32)(unsafe.Add(a, _consts[14]))
	u = bz
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		w = u
		x = O
		y = P
		z = Q
		A = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bE = *(*int32)(unsafe.Add(a, _consts[70]))
	U = bE
	goto D
E:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16798610, j)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		w = U
		x = v
		y = S
		z = T
		A = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aS, aT, aU, aV, aW, l, aX, aY, aZ, a0, a1, f, c, ah, ai int32
	var aj, a2, a3, a4, a5, a6, a7, a8, n, a9, I, J, ba, g, bb, bc int32
	var bd, ak, be, bf, v, h, j, bg, al, w, bh, bi, bj, bk, bl, o int32
	var bm, bn, bo, bp, bq, i, d, am, an, x, br, bs, bt, bu, bv, bw int32
	var bx, y, by, K, p, bz, z, bA, ao, ap, aq, L, N, bB, ar, bC int32
	var bD, A, bE, bF, bG, as, bH, O, bI, k, at, bJ, au, av, P, aw int32
	var bK, B, Q, R, bL, bM, bN, ax, bO, ay, bP, bQ, S, az, bR, bS int32
	var T, bT, aA, aB, q, bU, U, V, W, X, Y, bV, bW, bX, bY, bZ int32
	var b0, r, b1, b2, b3, C, b4, D, b5, b6, Z, b7, b8, aC, b9, s int32
	var ca, cb, cc, aa, cd, ce, cf, aD, cg, aE, aF, ch, aG, ci, cj, E int32
	var ab, ac, aH, ck, cl, aI, ad, aJ, aK, aL, cm, cn, ae, af, aM, co int32
	var cp, aN, ag, aO, aP, aQ, aR, e, cq, F, G, H, cr, cs, ct, cu int32
	var cv, cw, t, cx, cy, cz int32
	u = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	f = l0
	c = l1
	ah = u
	ai = u
	aj = u
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	n = u
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	I = ah
	J = ai
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	v = I
	h = J
	j = aj
n:
	bg = m.G1
	al = 0
	if base.B2i32(bg == al)|base.B2i32(n == al) != 0 {
		goto o
	}
	D = v
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	Z = D
r:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	s = Z
t:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	aa = j
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	aD = s
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	aR = h
z:
	e = aR
a:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aX
	c = a1
	ah = aY
	ai = aZ
	aj = a0
	goto h
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = H
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	m.StepsLeft = b
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	n = a8
	goto j
k:
	I = base.B2i32(f == c)
	J = 6
	goto l
m:
	if I != 0 {
		e = J
		goto a
	}
	g = 0
	if c == g {
		e = g
		goto a
	}
	if c&3 != 0 {
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 13 {
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bc == 0 {
		e = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bd == 0 {
		e = g
		goto a
	}
	ak = 8
	be = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	bf = *(*int32)(unsafe.Add(a, uint32(f+ak)))
	v = bf
	h = g
	j = be
	goto n
o:
	w = 0
	bh = m.G1
	if bh == 2 {
		goto B
	}
	i = v
	d = j
	am = w
	an = w
	x = w
C:
	br = m.G1
	if br == 2 {
		goto D
	}
	y = w
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	K = am
	p = an
G:
	bz = m.G1
	if bz == 0 {
		goto H
	}
	z = K
I:
	bA = m.G1
	if bA == 0 {
		goto J
	}
	N = z
K:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(y == ar) != 0 {
		goto L
	}
	A = N
M:
	bE = m.G1
	if bE|A == 0 {
		goto N
	}
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	O = i
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	k = O
	at = A
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	B = at
	Q = p
	R = x
T:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(y == 2) != 0 {
		goto U
	}
	ax = Q
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	aB = B
X:
	q = aB
c:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		F = v
		G = j
		H = 0
		goto b
	}
	D = C
	goto p
B:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = bm
	d = bq
	am = bn
	an = bo
	x = bp
	goto C
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = Y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = X
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	C = 0
	goto d
D:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	y = bx
	goto E
F:
	K = 6
	p = base.B2i32(i == d)
	goto G
H:
	if p != 0 {
		q = K
		goto c
	}
	z = base.B2i32(d == 0)
	goto I
J:
	if z != 0 {
		L = z
		goto f
	}
	ao = d & 3
	if ao != 0 {
		L = ao
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = base.B2i32(ap&31 == 5)
	if ap&31 == 5 {
		k = i
		at = aq
		goto R
	}
	L = aq
f:
	N = L
	goto K
L:
	m.StepsLeft = b - 1
	bC = Fn5010(m, d, 3265)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		U = i
		V = N
		W = p
		X = x
		Y = 0
		goto e
	}
	A = bC
	goto M
N:
	C = 0
	goto d
O:
	m.StepsLeft = b - 1
	bG = Fn2800(m, d, i)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		U = i
		V = A
		W = p
		X = x
		Y = as
		goto e
	}
	O = bG
	goto P
Q:
	C = O
	goto d
S:
	au = 0
	av = 8
	P = *(*int32)(unsafe.Add(a, uint32(k+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+av)))
	bK = base.B2i32(P != aw)
	if P != aw {
		q = au
		goto c
	}
	B = au
	Q = bK
	R = P
	goto T
U:
	m.StepsLeft = b - 1
	bM = Fn4085(m, k, d)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		U = k
		V = B
		W = Q
		X = R
		Y = 2
		goto e
	}
	ax = bM
	goto V
W:
	if ax == 0 {
		q = B
		goto c
	}
	ay = k + 12
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bP&32 != 0 {
		goto Z
	}
	S = ay
aa:
	az = d + 12
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bR&32 != 0 {
		goto ab
	}
	T = az
ac:
	if T == S {
		q = 6
		goto c
	}
	m.StepsLeft = b - 1
	bT = Fn5854(m, S, T, R)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto ad
	}
	aA = 6
ae:
	aB = aA
	goto X
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	S = bQ
	goto aa
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	T = bS
	goto ac
ad:
	aA = 0
	goto ae
Y:
	C = q
	goto d
q:
	b6 = base.B2i32(D == 0)
	if D == 0 {
		e = h
		goto a
	}
	Z = b6
	goto r
s:
	m.StepsLeft = b - 1
	b8 = Fn3450(m, f)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b9 = m.G1
	if b9 == aC {
		F = Z
		G = j
		H = aC
		goto b
	}
	s = b8
	goto t
u:
	m.StepsLeft = b - 1
	cb = Fn3450(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		F = s
		G = j
		H = 2
		goto b
	}
	aa = cb
	goto v
w:
	m.StepsLeft = b - 1
	ce = Fn3410(m, s, aa)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		F = s
		G = aa
		H = 3
		goto b
	}
	aD = ce
	goto x
y:
	if aD == 0 {
		e = h
		goto a
	}
	aE = 20
	aF = *(*int32)(unsafe.Add(a, uint32(f+aE)))
	ch = *(*int32)(unsafe.Add(a, uint32(c+aE)))
	if aF != ch {
		e = h
		goto a
	}
	aG = 24
	ci = *(*int32)(unsafe.Add(a, uint32(f+aG)))
	cj = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	E = aF << 2
	if E != 0 {
		goto af
	}
ag:
	aK = 0
ah:
	if aK != 0 {
		e = h
		goto a
	}
	aL = 28
	cm = *(*int32)(unsafe.Add(a, uint32(f+aL)))
	cn = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	if E != 0 {
		goto ai
	}
aj:
	aP = 0
ak:
	if aP != 0 {
		goto al
	}
	aQ = 6
am:
	aR = aQ
	goto z
af:
	ab = ci
	ac = cj
	aH = E
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aI = ck - cl
	if aI != 0 {
		aK = aI
		goto ah
	}
	ad = 1
	aJ = aH - ad
	if aJ != 0 {
		ab = ab + ad
		ac = ac + ad
		aH = aJ
		goto an
	}
	goto ag
ai:
	ae = cm
	af = cn
	aM = E
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aN = co - cp
	if aN != 0 {
		aP = aN
		goto ak
	}
	ag = 1
	aO = aM - ag
	if aO != 0 {
		ae = ae + ag
		af = af + ag
		aM = aO
		goto ao
	}
	goto aj
al:
	aQ = 0
	goto am
A:
	m.StepsLeft = b
	return e
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var f, h, i, z, L, N, A, O, B, a6, a7, a8, a9, ba, bb, bc int32
	var j, bd, af, ag, be, bf, bg, bh, bi, ah, bj, bk, C, ai, bl, bm int32
	var bn, bo, bp, bq, br, aj, bs, bt, P, bu, ak, bv, bw, al, bx, by int32
	var bz, bA, bB, bC, bD, am, bE, bF, bG, an, bH, g, bI, D, bJ, ao int32
	var k, ap, l, aq, bK, ar, o, n, as, bL, bM, Q, bN, bO, bP, bQ int32
	var bR, R, bS, bT, bU, p, at, au, bV, bW, bX, bY, bZ, b0, b1, S int32
	var b2, b3, b4, E, T, b5, av, b6, b7, c, b8, b9, ca, aw, cb, cc int32
	var ax, ay, U, az, cd, aA, aB, aC, aD, ce, cf, cg, ch, ci, cj, V int32
	var ck, cl, cm, aE, aF, cn, aG, F, co, cp, cq, aH, G, aI, aJ, aK int32
	var aL, W, X, Y, Z, cr, H, cs, aa, ct, cu, cv, cw, cx, I, cy int32
	var cz, cA, cB, J, ab, aM, aN, cC, cD, cE, cF, cG, cH, cI, aO, cJ int32
	var cK, cL, ac, ad, cM, aP, cN, cO, aQ, cP, cQ, cR, cS, cT, cU, cV int32
	var K, cW, cX, cY, aR, cZ, ae, c0, c1, c2, c3, q, r, s, t, u int32
	var v, w, x, c4, c5, c6, c7, c8, c9, e, da, db, dc int32
	_ = c1
	y = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	f = l0
	h = l1
	i = l2
	z = l3
	L = l4
	N = l5
	A = y
	O = y
	B = y
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	j = y
i:
	bd = m.G1
	af = 0
	if base.B2i32(bd == af)|base.B2i32(j == af) != 0 {
		goto j
	}
	g = O
k:
	bI = m.G1
	if bI != 0 {
		goto l
	}
	D = base.B2i32(i <= 0)
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	ao = A
o:
	k = z
	ap = D
	l = ao
	aq = B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto q
	}
	o = ap
	n = aq
r:
	as = 1
	bL = m.G1
	if bL|n == 0 {
		F = o<<(uint(as)%32) | as
		goto s
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	aG = o
u:
	F = aG
s:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aJ = k
	aK = F
	aL = l
y:
	W = aJ
	X = aK
	Y = aL
	Z = n
z:
	cr = m.G1
	if cr != 0 {
		goto A
	}
	H = h - f
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	ae = f
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aX
	h = a5
	i = aY
	z = aZ
	L = a0
	N = a1
	A = a2
	O = a3
	B = a4
	goto g
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = x
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 36
	m.StepsLeft = b
	return 0
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	j = bc
	goto i
j:
	ag = 0
	be = m.G1
	if be == 2 {
		goto H
	}
	C = i
	ai = ag
I:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	aj = ag
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	P = ai
M:
	bu = m.G1
	ak = 0
	if base.B2i32(bu == ak)|base.B2i32(aj == ak) != 0 {
		goto N
	}
	al = C
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bH = m.G1
	if bH == 1 {
		q = f
		r = h
		s = z
		t = L
		u = A
		v = O
		w = B
		x = 0
		goto a
	}
	g = an
	goto k
H:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = bj
	ai = bk
	goto I
Q:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = P
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	an = 0
	goto b
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aj = br
	goto K
L:
	bt = *(*int32)(unsafe.Add(a, _consts[20]))
	P = bt
	goto M
N:
	m.StepsLeft = b - 1
	bv = Fn169(m, P, C)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto Q
	}
	al = bv
	goto O
P:
	an = al
	goto b
l:
	D = L
	goto m
n:
	if D != 0 {
		W = z
		X = D
		Y = A
		Z = B
		goto z
	}
	ao = 0
	goto o
q:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	o = ar
	n = base.B2i32(ar+1073741824 < 0)
	goto r
t:
	Q = 0
	bN = m.G1
	if bN == 2 {
		goto R
	}
	p = o
	at = Q
	au = Q
S:
	bV = m.G1
	if bV == 2 {
		goto T
	}
	S = Q
U:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
	E = at
	T = au
W:
	b5 = m.G1
	av = 0
	if base.B2i32(b5 == av)|base.B2i32(S == av) != 0 {
		goto X
	}
	c = E
Y:
	b8 = m.G1
	if b8 == 0 {
		goto Z
	}
aa:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(S == 1) != 0 {
		goto ab
	}
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = 1
	cn = m.G1
	if cn == aF {
		q = f
		r = h
		s = k
		t = o
		u = l
		v = g
		w = n
		x = aF
		goto a
	}
	aG = aE
	goto u
R:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	bT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = bS
	at = bU
	au = bT
	goto S
d:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aD
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	aE = 0
	goto c
T:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	S = b1
	goto U
V:
	b3 = *(*int32)(unsafe.Add(a, _consts[35]))
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	E = b4
	T = b3
	goto W
X:
	m.StepsLeft = b - 1
	b6 = Fn1440(m, E, T, 10, 20)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aC = E
		aD = 0
		goto d
	}
	c = b6
	goto Y
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b9&-253953 | 57344
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cb = m.G1
	if cb == aw {
		aC = c
		aD = aw
		goto d
	}
	goto ac
ad:
	ax = p >> 31
	ay = ax ^ p - ax
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&16384 != 0 {
		goto ae
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ay
	aA = U
	aB = 1
af:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	if p < 0 {
		goto ag
	}
ah:
	aE = c
	goto c
ae:
	az = U&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = az
	aB = ay
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = aA & -8193
	goto ah
v:
	m.StepsLeft = b - 1
	Fn181(m, g, l, F)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = f
		r = h
		s = k
		t = F
		u = l
		v = g
		w = n
		x = 2
		goto a
	}
	goto w
x:
	aH = k + 4
	G = l + 1
	aI = base.B2i32(G != i)
	if G != i {
		k = aH
		ap = aI
		l = G
		aq = n
		goto p
	}
	aJ = aH
	aK = aI
	aL = G
	goto y
A:
	H = h
	goto B
C:
	aa = 0
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	J = f
	ab = H
	aM = aa
	aN = aa
aj:
	cC = m.G1
	if cC == 2 {
		goto ak
	}
	aO = aa
al:
	cJ = m.G1
	if cJ == 0 {
		goto am
	}
	ac = aM
	ad = aN
an:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(aO == aP) != 0 {
		goto ao
	}
	aQ = J
ap:
	cP = m.G1
	if cP == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		q = f
		r = H
		s = W
		t = X
		u = Y
		v = g
		w = Z
		x = 3
		goto a
	}
	ae = aR
	goto D
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cy
	ab = cz
	aM = cB
	aN = cA
	goto aj
ar:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aR = 0
	goto e
ak:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aO = cI
	goto al
am:
	cK = *(*int32)(unsafe.Add(a, _consts[37]))
	cL = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = cL
	ad = cK
	goto an
ao:
	m.StepsLeft = b - 1
	cN = Fn3998(m, ac, J, ab, ad)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto ar
	}
	aQ = cN
	goto ap
aq:
	aR = aQ
	goto e
E:
	m.StepsLeft = b - 1
	c1 = Fn1661(m, N, ae, g)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		q = ae
		r = H
		s = W
		t = X
		u = Y
		v = g
		w = Z
		x = 4
		goto a
	}
	goto F
G:
	m.StepsLeft = b
	return 0
}
func Fn3480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a8, a9, ba, bb, bc, j, bd, be, bf, bg, bh, U, c, d, au int32
	var av, bi, bj, bk, bl, bm, bn, bo, k, bp, V, bq, t, aw, ax, u int32
	var v, br, ay, bs, bt, bu, bv, bw, bx, by, f, bz, bA, bB, bC, bD int32
	var bE, bF, az, bG, bH, bI, aA, w, bJ, aB, aC, bK, bL, aD, bM, bN int32
	var bO, bP, bQ, bR, aE, bS, bT, bU, bV, bW, W, bX, X, bY, Y, Z int32
	var aF, bZ, aG, b0, aH, e, aI, l, b1, x, b2, b3, y, b4, aa, b5 int32
	var b6, b7, b8, b9, z, ca, cb, cc, cd, n, A, ab, B, ce, cf, cg int32
	var ch, ci, cj, ck, C, cl, aJ, cm, cn, D, co, cp, aK, cq, ac, cr int32
	var cs, ct, aL, cu, ad, ae, af, cv, cw, cx, cy, cz, cA, E, cB, cC int32
	var cD, aM, aN, cE, F, cF, cG, aO, cH, cI, ag, aP, cJ, cK, G, H int32
	var I, cL, aQ, cM, cN, cO, cP, cQ, o, cR, cS, cT, cU, cV, ah, ai int32
	var aj, J, aR, cW, cX, cY, cZ, c0, c1, c2, aS, c3, c4, ak, c5, p int32
	var g, c6, al, am, c7, aT, c8, c9, aU, da, K, i, db, aV, aW, an int32
	var aX, aY, dc, dd, de, aZ, h, df, dg, dh, di, dj, dk, dl, q, dm int32
	var dn, do, a0, dp, L, dq, a1, ao, N, ap, dr, a2, ds, dt, du, dv int32
	var dw, a3, dx, dy, aq, a4, dz, dA, dB, dC, dD, dE, dF, a5, dG, dH int32
	var ar, dI, as, at, dJ, a6, dK, dL, dM, dN, dO, dP, dQ, dR, a7, dS int32
	var dT, dU, dV, dW, r, dX, O, P, Q, R, S, dY, dZ, d0, d1, d2 int32
	var d3, s, d4, d5, d6 int32
	T = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	U = l0
	c = l1
	d = l2
	au = T
	av = T
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	k = T
n:
	bp = m.G1
	if bp != 0 {
		goto o
	}
	V = base.B2i32(d&255 == 14)
p:
	bq = m.G1
	if V|bq == 0 {
		goto q
	}
	u = V
	v = av
r:
	br = m.G1
	ay = 0
	if base.B2i32(br == ay)|base.B2i32(k == ay) != 0 {
		goto s
	}
	X = d
t:
	bY = m.G1
	if bY == 0 {
		e = X
		aI = u
		l = v
		goto u
	}
	Y = X
	Z = u
	aF = v
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	aH = aF
x:
	e = Y
	aI = Z
	l = aH
u:
	b1 = m.G1
	if b1 != 0 {
		goto y
	}
	x = base.B2i32(c == 2)
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	y = x
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	F = y
D:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	G = c
	H = F
	I = l
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	L = H
H:
	dq = m.G1
	a1 = 0
	if base.B2i32(dq == a1)&base.B2i32(a1 < L) != 0 {
		r = L
		goto b
	}
	ao = G
	N = L
	ap = I
f:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	r = N
b:
	dX = m.G1
	if dX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = bd
	c = bh
	d = be
	au = bf
	av = bg
	goto l
c:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = S
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = R
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	m.StepsLeft = b
	return 0
m:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	k = bo
	goto n
o:
	V = au
	goto p
q:
	t = -1
	if d == 0 {
		r = t
		goto b
	}
	if d&3 != 0 {
		r = t
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = base.B2i32(aw&31 != 20)
	if aw&31 != 20 {
		Y = d
		Z = t
		aF = ax
		goto v
	}
	u = t
	v = ax
	goto r
s:
	bs = m.G1
	if bs == 2 {
		goto M
	}
	f = d
N:
	bz = m.G1
	if bz == 2 {
		goto O
	}
	az = 0
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
	w = f
R:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(az == aB) != 0 {
		goto S
	}
	aD = w
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		O = c
		P = d
		Q = u
		R = v
		S = 0
		goto c
	}
	X = W
	goto t
M:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto N
V:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + aE
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = w
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + aE
	W = 0
	goto d
O:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	az = bF
	goto P
Q:
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if bH&31 == 20 {
		bI = *(*int32)(unsafe.Add(a, uint32(f+12)))
		W = bI
		goto d
	}
g:
	if 43775 < uint32(f) {
		goto W
	}
	aA = 8
X:
	w = int32(uint32(f) >> (uint(aA) % 32))
	goto R
W:
	aA = 12
	goto X
S:
	aC = 0
	m.StepsLeft = b - 1
	bK = Fn4333(m, w, aC)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto V
	}
	aD = bK
	goto T
U:
	W = aD
	goto d
w:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	b0 = base.B2i32(aG&31 != 5)
	if aG&31 != 5 {
		r = Z
		goto b
	}
	aH = b0
	goto x
y:
	x = aI
	goto z
A:
	if x != 0 {
		ao = c
		N = x
		ap = l
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = b3
	goto B
C:
	aa = 0
	b5 = m.G1
	if b5 == 2 {
		goto Y
	}
	n = y
	A = e
	ab = aa
	B = aa
Z:
	ce = m.G1
	if ce == 2 {
		goto aa
	}
	C = aa
ab:
	cl = m.G1
	aJ = 0
	if base.B2i32(cl == aJ)|base.B2i32(C == aJ) != 0 {
		goto ac
	}
	D = ab
ad:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(C == 1) != 0 {
		goto ae
	}
	ac = B
af:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(C == 2) != 0 {
		goto ag
	}
	aL = n
ah:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = 1
	cE = m.G1
	if cE == aN {
		O = c
		P = e
		Q = y
		R = l
		S = aN
		goto c
	}
	F = aM
	goto D
Y:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	cb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = ca
	A = cd
	ab = cb
	B = cc
	goto Z
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = af
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	aM = 0
	goto h
aa:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	C = ck
	goto ab
ac:
	m.StepsLeft = b - 1
	cm = Fn604(m, n)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ad = ab
		ae = B
		af = 0
		goto e
	}
	D = cm
	goto ad
ae:
	m.StepsLeft = b - 1
	cp = Fn604(m, A)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cq = m.G1
	if cq == aK {
		ad = D
		ae = B
		af = aK
		goto e
	}
	ac = cp
	goto af
ag:
	m.StepsLeft = b - 1
	cs = Fn630(m, n, A, D, ac)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ad = D
		ae = ac
		af = 2
		goto e
	}
	aL = cs
	goto ah
ai:
	aM = aL
	goto h
E:
	cG = base.B2i32(F == 0)
	if F == 0 {
		ao = c
		N = cG
		ap = l
		goto f
	}
	aO = e + 12
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cH&32 != 0 {
		goto aj
	}
	ag = aO
ak:
	aP = 8
	cJ = *(*int32)(unsafe.Add(a, uint32(e+aP)))
	cK = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	G = cK
	H = ag
	I = ag + cJ
	goto F
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	ag = cI
	goto ak
G:
	aQ = 0
	cM = m.G1
	if cM == 2 {
		goto al
	}
	ah = G
	ai = H
	aj = I
	J = U
	aR = aQ
am:
	cW = m.G1
	if cW == 2 {
		goto an
	}
	aS = aQ
ao:
	c3 = m.G1
	if c3 == 0 {
		goto ap
	}
	p = ah
	g = aR
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	al = ai
	am = aj
as:
	c7 = m.G1
	aT = 0
	if base.B2i32(c7 == aT)|base.B2i32(aS == aT) != 0 {
		goto at
	}
	aU = p
au:
	da = m.G1
	if da == 0 {
		goto av
	}
	aZ = aU
aw:
	h = aZ
a:
	df = m.G1
	if df == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dp = m.G1
	if dp == 1 {
		O = G
		P = e
		Q = H
		R = I
		S = 2
		goto c
	}
	L = a0
	goto H
al:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = cR
	ai = cV
	aj = cS
	J = cT
	aR = cU
	goto am
ay:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	a0 = 0
	goto i
an:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aS = c2
	goto ao
ap:
	c4 = m.G0
	ak = c4 - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(ah+68)))
	p = c5
	g = ak
	goto aq
ar:
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
		al = g + 8
		am = g + 4
		goto as
	}
	h = -217
	goto a
at:
	m.StepsLeft = b - 1
	c8 = Fn3944(m, p, al, am)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ay
	}
	aU = c8
	goto au
av:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 0 {
		goto az
	}
	i = *(*int32)(unsafe.Add(a, uint32(K+8)))
	switch i {
	case 0:
		h = -11
		goto a
	case 1:
		goto aA
	default:
	}
	if i < 0 {
		goto aB
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K+20)))
	if J == 0 {
		goto j
	}
	aW = i + 1
	an = aV + i<<2 - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aW - 1
	if aX <= 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	dc = *(*int32)(unsafe.Add(a, uint32(J+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+aY<<2)))
	if dd == -1 {
		aW = aX
		an = an - 4
		goto aC
	}
	h = aY
	goto a
az:
	h = -217
	goto a
aA:
	db = *(*int32)(unsafe.Add(a, uint32(K+16)))
	h = db
	goto a
aB:
	h = i
	goto a
j:
	de = *(*int32)(unsafe.Add(a, uint32(aV+i<<2-4)))
	aZ = de
	goto aw
ax:
	m.G0 = g + 16
	a0 = h
	goto i
I:
	a2 = 0
	ds = m.G1
	if ds == 2 {
		goto aD
	}
	aq = e
	a4 = a2
aE:
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	a5 = a2
aG:
	dG = m.G1
	if dG == 0 {
		goto aH
	}
	as = aq
	at = a4
aI:
	dJ = m.G1
	a6 = 0
	if base.B2i32(dJ == a6)|base.B2i32(a5 == a6) != 0 {
		goto aJ
	}
aK:
	dL = m.G1
	if dL == 0 {
		goto aL
	}
aM:
	dV = m.G1
	if dV == 1 {
		O = ao
		P = e
		Q = N
		R = ap
		S = 3
		goto c
	}
	goto J
aD:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	dy = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aq = dx
	a4 = dy
	goto aE
aN:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = as
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = at
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto aM
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a5 = dF
	goto aG
aH:
	dH = m.G0
	ar = dH - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	dI = *(*int32)(unsafe.Add(a, _consts[70]))
	as = dI
	at = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1016(m, as, 16923740, at)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return r
}
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, I, J, K, L, N, i, O, P, Q, R, j, f, p, u, S int32
	var T, U, V, W, X, Y, v, Z, w, c, q, aa, x, ab, y, r int32
	var d, k, l, z, ac, ad, A, B, e, n, C, ae, s, D, t, g int32
	var af, E, ag, ah, F, ai, aj, ak, G, H, al, am, an, ao, ap, aq int32
	var ar, as, at, o, au, av, aw int32
	h = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	j = l0
	f = l2
	p = l5
	u = h
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	v = h
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	c = u
	q = h
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	d = l1
	k = f
	l = q
	z = h
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	e = l3
	n = l4
	C = l
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	t = j
	g = k
o:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(v == E) != 0 {
		goto p
	}
	F = t
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	G = g
s:
	H = G
t:
	al = m.G1
	if al == 0 {
		goto u
	}
a:
	am = m.G1
	if am == 0 {
		goto v
	}
b:
	an = m.G1
	if an == 0 {
		goto w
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
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = O
	f = P
	p = Q
	u = R
	goto e
x:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 16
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
	v = Y
	goto g
h:
	m.StepsLeft = b - 1
	w = Fn6052(m, 24)
	a = m.M
	b = m.StepsLeft
	c = w
	q = base.B2i32(w == 0)
	goto i
j:
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	x = l1 - j
	*(*int32)(unsafe.Add(a, uint32(c+4))) = x
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ab
	y = f << 2
	m.StepsLeft = b - 1
	r = Fn6052(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = r
	d = x
	k = r
	l = y
	z = base.B2i32(r == 0)
	goto k
l:
	if z != 0 {
		goto a
	}
	if l != 0 {
		goto y
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l4+60)))
	A = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	m.StepsLeft = b - 1
	B = Fn6052(m, A+d)
	a = m.M
	b = m.StepsLeft
	e = B
	n = A
	C = base.B2i32(B == 0)
	goto m
y:
	base.MemoryCopy(m, k, l3, l)
	goto z
n:
	if C != 0 {
		H = k
		goto t
	}
	if d != 0 {
		goto A
	}
B:
	if n <= 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, d+e, int32(0), n)
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	s = Fn6052(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	D = s + 4
	*(*int32)(unsafe.Add(a, uint32(D))) = d + e
	t = D
	g = s
	goto o
A:
	base.MemoryCopy(m, e, j, d)
	goto B
p:
	m.StepsLeft = b - 1
	ag = Fn3947(m, p, g, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto x
	}
	F = ag
	goto q
r:
	if F != 0 {
		m.StepsLeft = b - 1
		Fn6053(m, g)
		a = m.M
		b = m.StepsLeft
		aj = *(*int32)(unsafe.Add(a, uint32(c)))
		m.StepsLeft = b - 1
		Fn6053(m, aj)
		a = m.M
		b = m.StepsLeft
		ak = *(*int32)(unsafe.Add(a, uint32(c+20)))
		G = ak
		goto s
	}
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn6053(m, H)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	m.StepsLeft = b
	return -1
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a1, a2, a3, a4, a5, h, a6, a7, a8, a9, ba, P, Q, ap, aq int32
	var ar, bb, bc, bd, be, bf, bg, bh, g, bi, bj, as, i, bk, c, bl int32
	var bm, bn, bo, at, bp, bq, R, br, au, bs, S, bt, bu, av, x, bv int32
	var aw, ax, T, bw, bx, y, U, d, j, by, ay, bz, bA, k, l, V int32
	var bB, az, W, bC, aA, z, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var e, aB, aC, aD, bM, bN, bO, bP, bQ, bR, bS, aE, bT, bU, X, aF int32
	var n, bV, bW, Y, B, Z, aa, bX, aG, bY, bZ, C, b0, aH, b1, b2 int32
	var ab, b3, b4, b5, b6, b7, b8, D, b9, ca, cb, aI, cc, E, cd, ce int32
	var aJ, cf, cg, o, p, aK, ch, ci, F, cj, aL, ac, ck, cl, cm, q int32
	var cn, G, co, cp, cq, cr, cs, ct, H, cu, cv, cw, cx, I, ad, ae int32
	var af, cy, cz, cA, cB, cC, cD, cE, aM, cF, aN, cG, r, cH, aO, cI int32
	var ag, cJ, aP, cK, cL, cM, aQ, aR, cN, cO, aS, cP, cQ, cR, cS, cT int32
	var cU, cV, J, cW, cX, cY, aT, cZ, K, c0, ah, c1, c2, c3, c4, c5 int32
	var ai, c6, c7, c8, aj, aU, aV, c9, da, db, dc, dd, de, df, aW, dg int32
	var L, dh, f, di, dj, dk, dl, dm, dn, aX, do, dp, ak, dq, aY, dr int32
	var al, ds, N, am, an, dt, aZ, a0, du, dv, dw, dx, dy, dz, dA, ao int32
	var dB, dC, dD, dE, dF, s, t, u, v, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	O = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	P = l0
	Q = l1
	ap = l2
	aq = O
	ar = O
n:
	bb = m.G1
	if bb == 2 {
		goto o
	}
	g = O
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	U = ap
	d = aq
	j = ar
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	k = P
	l = Q
	V = U
t:
	bB = m.G1
	if k != 0 {
		goto u
	}
	az = 1
v:
	W = 0
	bC = m.G1
	if base.B2i32(bC == W)|base.B2i32(g == W) != 0 {
		goto w
	}
	aA = W
x:
	if aA != 0 {
		goto y
	}
	E = V
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	o = k
	p = l
	aK = E
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	F = aK
H:
	cj = m.G1
	if F != 0 {
		goto I
	}
	aL = 1
J:
	if aL != 0 {
		goto K
	}
	G = F
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	K = G
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = a6
	Q = ba
	ap = a7
	aq = a8
	ar = a9
	goto n
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	m.StepsLeft = b
	return 0
o:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto p
q:
	bj = m.G0
	as = bj - 16
	m.G0 = as
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	c = bk
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl != 0 {
		goto S
	}
T:
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo&2147418113 == 1717960705 {
		goto U
	}
	at = c + 28
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(at) < uint32(bp+bq<<2) {
		c = at
		goto R
	}
e:
	aw = i + 52
V:
	ax = 2
	T = *(*int32)(unsafe.Add(a, uint32(aw)))
	if T == 0 {
		y = ax
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if bw&61440 != 8192 {
		y = ax
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T+8)))
	y = bx
f:
	U = base.B2i32(y == 0)
	d = y
	j = as
	goto r
c:
	bv = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if bv == x {
		goto e
	}
	aw = x - 8
	goto V
U:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if av == 0 {
		goto e
	}
	x = av
	goto c
W:
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br&2 != 0 {
		x = R
		goto c
	}
	au = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(au-4)))
	S = bs & -4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bt&2 == 0 {
		au = S
		goto X
	}
	x = S
	goto c
S:
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bm != 0 {
		goto W
	}
	goto T
s:
	if U != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = base.B2i32(ay&31 == 5)
	if ay&31 == 5 {
		o = P
		p = Q
		aK = bz
		goto F
	}
g:
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	k = base.B2i32(d == 2)
	l = bA
	V = 16824280
	goto t
u:
	az = bB
	goto v
w:
	aA = az
	goto x
y:
	z = 0
	bD = m.G1
	if bD == 2 {
		goto Y
	}
	e = d
	aB = z
	aC = z
	aD = z
Z:
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	aE = z
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	Y = e
	B = aB
	Z = aC
	aa = aD
ad:
	bX = m.G1
	aG = 0
	if base.B2i32(bX == aG)|base.B2i32(aE == aG) != 0 {
		goto ae
	}
	C = B
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cc = m.G1
	if cc == 1 {
		s = k
		t = l
		u = V
		v = 0
		goto a
	}
	E = aI
	goto z
Y:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = bI
	aB = bJ
	aC = bL
	aD = bK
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
	D = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aI = 0
	goto h
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = bS
	goto ab
ac:
	bU = m.G0
	X = bU - 16
	m.G0 = X
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	n = e + 4
b:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bW = Fn2805(m, bV)
	a = m.M
	b = m.StepsLeft
	Y = 0
	B = bW
	Z = X + 15
	aa = X
	goto ad
i:
	switch e {
	case 0:
		n = 17863916
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if e&1 != 0 {
		goto ak
	}
	aF = 17865128
al:
	n = aF
	goto b
aj:
	n = 17863912
	goto b
ai:
	n = 17863908
	goto b
ak:
	aF = 17863836
	goto al
ae:
	m.StepsLeft = b - 1
	bY = Fn4764(m, B, Z, 2766)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ah
	}
	C = bY
	goto af
ag:
	if C == 2 {
		ab = Y
		goto j
	}
	aH = C + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if b1&32 == 0 {
		ab = aH
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ab = b2
j:
	m.G0 = aa + 16
	aI = ab
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16902246, j)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cf = m.G1
	if cf == aJ {
		s = k
		t = l
		u = E
		v = aJ
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ci = *(*int32)(unsafe.Add(a, _consts[71]))
	F = ci
	goto H
I:
	aL = cj
	goto J
K:
	ac = F
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 2) != 0 {
		goto an
	}
	q = ac
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
aq:
	G = q
	goto L
an:
	m.StepsLeft = b - 1
	cl = Fn4342(m, 16864861, 3)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		s = o
		t = p
		u = ac
		v = 2
		goto a
	}
	q = cl
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[71])) = q
	if q == 0 {
		ac = q
		goto am
	}
	goto aq
M:
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	I = d
	ad = G
	ae = o
	af = p
as:
	cy = m.G1
	if cy == 2 {
		goto at
	}
	aM = 0
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
aw:
	cM = m.G1
	aQ = 0
	if base.B2i32(cM == aQ)|base.B2i32(aM == aQ) != 0 {
		goto ax
	}
	aS = I
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cZ = m.G1
	if cZ == 1 {
		s = o
		t = p
		u = G
		v = 3
		goto a
	}
	K = aT
	goto N
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cu
	ad = cv
	ae = cw
	af = cx
	goto as
aA:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aR
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aT = 0
	goto k
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aM = cE
	goto au
av:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	cG = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	r = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cH&2 == 0 {
		goto aB
	}
	aP = r
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	*(*int32)(unsafe.Add(a, uint32(aN - -64))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cL | 2048
	goto aw
aB:
	aO = r
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	ag = cI & -4
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cJ&2 == 0 {
		aO = ag
		goto aD
	}
	aP = ag
	goto aC
ax:
	aR = 0
	m.StepsLeft = b - 1
	cN = Fn4948(m, I, ad, ae, af, aR)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aA
	}
	aS = cN
	goto ay
az:
	aT = aS
	goto k
O:
	ah = 0
	c1 = m.G1
	if c1 == 2 {
		goto aE
	}
	aj = K
	aU = ah
	aV = ah
aF:
	c9 = m.G1
	if c9 == 2 {
		goto aG
	}
	aW = ah
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
	am = aU
	an = aV
aJ:
	dt = m.G1
	aZ = 0
	if base.B2i32(dt == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aK
	}
l:
	dE = m.G1
	if dE == 1 {
		s = o
		t = p
		u = K
		v = 4
		goto a
	}
	goto P
aE:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = c6
	aU = c7
	aV = c8
	goto aF
aL:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aj
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto l
aG:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aW = df
	goto aH
aI:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	dh = *(*int32)(unsafe.Add(a, uint32(L+8)))
	f = dh
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di != 0 {
		goto aN
	}
aO:
	dk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl&2147418113 == 1717960705 {
		goto aP
	}
	aX = f + 28
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	dp = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(aX) < uint32(do+dp<<2) {
		f = aX
		goto aM
	}
	N = 0
d:
	am = N
	an = L
	goto aJ
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dq&2 != 0 {
		N = ak
		goto d
	}
	aY = ak
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	al = dr & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ds&2 == 0 {
		aY = al
		goto aR
	}
	N = al
	goto d
aN:
	dj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dj != 0 {
		goto aQ
	}
	goto aO
aP:
	dm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	N = dn
	goto d
aK:
	a0 = 0
	m.StepsLeft = b - 1
	Fn4951(m, an, am, a0, aj)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aL
	}
	goto l
Q:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a1, a2, a3, a4, a5, h, a6, a7, a8, a9, ba, P, Q, ap, aq int32
	var ar, bb, bc, bd, be, bf, bg, bh, g, bi, bj, as, i, bk, c, bl int32
	var bm, bn, bo, at, bp, bq, R, br, au, bs, S, bt, bu, av, x, bv int32
	var aw, ax, T, bw, bx, y, U, d, j, by, ay, bz, bA, k, l, V int32
	var bB, az, W, bC, aA, z, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var e, aB, aC, aD, bM, bN, bO, bP, bQ, bR, bS, aE, bT, bU, X, aF int32
	var n, bV, bW, Y, B, Z, aa, bX, aG, bY, bZ, C, b0, aH, b1, b2 int32
	var ab, b3, b4, b5, b6, b7, b8, D, b9, ca, cb, aI, cc, E, cd, ce int32
	var aJ, cf, cg, o, p, aK, ch, ci, F, cj, aL, ac, ck, cl, cm, q int32
	var cn, G, co, cp, cq, cr, cs, ct, H, cu, cv, cw, cx, I, ad, ae int32
	var af, cy, cz, cA, cB, cC, cD, cE, aM, cF, aN, cG, r, cH, aO, cI int32
	var ag, cJ, aP, cK, cL, cM, aQ, aR, cN, cO, aS, cP, cQ, cR, cS, cT int32
	var cU, cV, J, cW, cX, cY, aT, cZ, K, c0, ah, c1, c2, c3, c4, c5 int32
	var ai, c6, c7, c8, aj, aU, aV, c9, da, db, dc, dd, de, df, aW, dg int32
	var L, dh, f, di, dj, dk, dl, dm, dn, aX, do, dp, ak, dq, aY, dr int32
	var al, ds, N, am, an, dt, aZ, a0, du, dv, dw, dx, dy, dz, dA, ao int32
	var dB, dC, dD, dE, dF, s, t, u, v, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	O = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	P = l0
	Q = l1
	ap = l2
	aq = O
	ar = O
n:
	bb = m.G1
	if bb == 2 {
		goto o
	}
	g = O
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	U = ap
	d = aq
	j = ar
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	k = P
	l = Q
	V = U
t:
	bB = m.G1
	if k != 0 {
		goto u
	}
	az = 1
v:
	W = 0
	bC = m.G1
	if base.B2i32(bC == W)|base.B2i32(g == W) != 0 {
		goto w
	}
	aA = W
x:
	if aA != 0 {
		goto y
	}
	E = V
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	o = k
	p = l
	aK = E
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	F = aK
H:
	cj = m.G1
	if F != 0 {
		goto I
	}
	aL = 1
J:
	if aL != 0 {
		goto K
	}
	G = F
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	K = G
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = a6
	Q = ba
	ap = a7
	aq = a8
	ar = a9
	goto n
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	m.StepsLeft = b
	return 0
o:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto p
q:
	bj = m.G0
	as = bj - 16
	m.G0 = as
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	c = bk
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl != 0 {
		goto S
	}
T:
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo&2147418113 == 1717960705 {
		goto U
	}
	at = c + 28
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(at) < uint32(bp+bq<<2) {
		c = at
		goto R
	}
e:
	aw = i + 52
V:
	ax = 2
	T = *(*int32)(unsafe.Add(a, uint32(aw)))
	if T == 0 {
		y = ax
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if bw&61440 != 8192 {
		y = ax
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T+8)))
	y = bx
f:
	U = base.B2i32(y == 0)
	d = y
	j = as
	goto r
c:
	bv = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if bv == x {
		goto e
	}
	aw = x - 8
	goto V
U:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if av == 0 {
		goto e
	}
	x = av
	goto c
W:
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br&2 != 0 {
		x = R
		goto c
	}
	au = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(au-4)))
	S = bs & -4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bt&2 == 0 {
		au = S
		goto X
	}
	x = S
	goto c
S:
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bm != 0 {
		goto W
	}
	goto T
s:
	if U != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = base.B2i32(ay&31 == 5)
	if ay&31 == 5 {
		o = P
		p = Q
		aK = bz
		goto F
	}
g:
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	k = base.B2i32(d == 2)
	l = bA
	V = 16824280
	goto t
u:
	az = bB
	goto v
w:
	aA = az
	goto x
y:
	z = 0
	bD = m.G1
	if bD == 2 {
		goto Y
	}
	e = d
	aB = z
	aC = z
	aD = z
Z:
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	aE = z
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	Y = e
	B = aB
	Z = aC
	aa = aD
ad:
	bX = m.G1
	aG = 0
	if base.B2i32(bX == aG)|base.B2i32(aE == aG) != 0 {
		goto ae
	}
	C = B
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cc = m.G1
	if cc == 1 {
		s = k
		t = l
		u = V
		v = 0
		goto a
	}
	E = aI
	goto z
Y:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = bI
	aB = bJ
	aC = bL
	aD = bK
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
	D = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aI = 0
	goto h
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = bS
	goto ab
ac:
	bU = m.G0
	X = bU - 16
	m.G0 = X
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	n = e + 4
b:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bW = Fn2805(m, bV)
	a = m.M
	b = m.StepsLeft
	Y = 0
	B = bW
	Z = X + 15
	aa = X
	goto ad
i:
	switch e {
	case 0:
		n = 17863916
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if e&1 != 0 {
		goto ak
	}
	aF = 17865128
al:
	n = aF
	goto b
aj:
	n = 17863912
	goto b
ai:
	n = 17863908
	goto b
ak:
	aF = 17863836
	goto al
ae:
	m.StepsLeft = b - 1
	bY = Fn4764(m, B, Z, 2766)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ah
	}
	C = bY
	goto af
ag:
	if C == 2 {
		ab = Y
		goto j
	}
	aH = C + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if b1&32 == 0 {
		ab = aH
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ab = b2
j:
	m.G0 = aa + 16
	aI = ab
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16902246, j)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cf = m.G1
	if cf == aJ {
		s = k
		t = l
		u = E
		v = aJ
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ci = *(*int32)(unsafe.Add(a, _consts[72]))
	F = ci
	goto H
I:
	aL = cj
	goto J
K:
	ac = F
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 2) != 0 {
		goto an
	}
	q = ac
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
aq:
	G = q
	goto L
an:
	m.StepsLeft = b - 1
	cl = Fn4342(m, 16864860, 4)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		s = o
		t = p
		u = ac
		v = 2
		goto a
	}
	q = cl
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[72])) = q
	if q == 0 {
		ac = q
		goto am
	}
	goto aq
M:
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	I = d
	ad = G
	ae = o
	af = p
as:
	cy = m.G1
	if cy == 2 {
		goto at
	}
	aM = 0
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
aw:
	cM = m.G1
	aQ = 0
	if base.B2i32(cM == aQ)|base.B2i32(aM == aQ) != 0 {
		goto ax
	}
	aS = I
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cZ = m.G1
	if cZ == 1 {
		s = o
		t = p
		u = G
		v = 3
		goto a
	}
	K = aT
	goto N
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cu
	ad = cv
	ae = cw
	af = cx
	goto as
aA:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aR
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aT = 0
	goto k
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aM = cE
	goto au
av:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	cG = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	r = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cH&2 == 0 {
		goto aB
	}
	aP = r
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	*(*int32)(unsafe.Add(a, uint32(aN - -64))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cL | 2048
	goto aw
aB:
	aO = r
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	ag = cI & -4
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cJ&2 == 0 {
		aO = ag
		goto aD
	}
	aP = ag
	goto aC
ax:
	aR = 0
	m.StepsLeft = b - 1
	cN = Fn4948(m, I, ad, ae, af, aR)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aA
	}
	aS = cN
	goto ay
az:
	aT = aS
	goto k
O:
	ah = 0
	c1 = m.G1
	if c1 == 2 {
		goto aE
	}
	aj = K
	aU = ah
	aV = ah
aF:
	c9 = m.G1
	if c9 == 2 {
		goto aG
	}
	aW = ah
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
	am = aU
	an = aV
aJ:
	dt = m.G1
	aZ = 0
	if base.B2i32(dt == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aK
	}
l:
	dE = m.G1
	if dE == 1 {
		s = o
		t = p
		u = K
		v = 4
		goto a
	}
	goto P
aE:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = c6
	aU = c7
	aV = c8
	goto aF
aL:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aj
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto l
aG:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aW = df
	goto aH
aI:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	dh = *(*int32)(unsafe.Add(a, uint32(L+8)))
	f = dh
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di != 0 {
		goto aN
	}
aO:
	dk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl&2147418113 == 1717960705 {
		goto aP
	}
	aX = f + 28
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	dp = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(aX) < uint32(do+dp<<2) {
		f = aX
		goto aM
	}
	N = 0
d:
	am = N
	an = L
	goto aJ
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dq&2 != 0 {
		N = ak
		goto d
	}
	aY = ak
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	al = dr & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ds&2 == 0 {
		aY = al
		goto aR
	}
	N = al
	goto d
aN:
	dj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dj != 0 {
		goto aQ
	}
	goto aO
aP:
	dm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	N = dn
	goto d
aK:
	a0 = 0
	m.StepsLeft = b - 1
	Fn4951(m, an, am, a0, aj)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aL
	}
	goto l
Q:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a1, a2, a3, a4, a5, h, a6, a7, a8, a9, ba, P, Q, ap, aq int32
	var ar, bb, bc, bd, be, bf, bg, bh, g, bi, bj, as, i, bk, c, bl int32
	var bm, bn, bo, at, bp, bq, R, br, au, bs, S, bt, bu, av, x, bv int32
	var aw, ax, T, bw, bx, y, U, d, j, by, ay, bz, bA, k, l, V int32
	var bB, az, W, bC, aA, z, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var e, aB, aC, aD, bM, bN, bO, bP, bQ, bR, bS, aE, bT, bU, X, aF int32
	var n, bV, bW, Y, B, Z, aa, bX, aG, bY, bZ, C, b0, aH, b1, b2 int32
	var ab, b3, b4, b5, b6, b7, b8, D, b9, ca, cb, aI, cc, E, cd, ce int32
	var aJ, cf, cg, o, p, aK, ch, ci, F, cj, aL, ac, ck, cl, cm, q int32
	var cn, G, co, cp, cq, cr, cs, ct, H, cu, cv, cw, cx, I, ad, ae int32
	var af, cy, cz, cA, cB, cC, cD, cE, aM, cF, aN, cG, r, cH, aO, cI int32
	var ag, cJ, aP, cK, cL, cM, aQ, aR, cN, cO, aS, cP, cQ, cR, cS, cT int32
	var cU, cV, J, cW, cX, cY, aT, cZ, K, c0, ah, c1, c2, c3, c4, c5 int32
	var ai, c6, c7, c8, aj, aU, aV, c9, da, db, dc, dd, de, df, aW, dg int32
	var L, dh, f, di, dj, dk, dl, dm, dn, aX, do, dp, ak, dq, aY, dr int32
	var al, ds, N, am, an, dt, aZ, a0, du, dv, dw, dx, dy, dz, dA, ao int32
	var dB, dC, dD, dE, dF, s, t, u, v, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	O = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	P = l0
	Q = l1
	ap = l2
	aq = O
	ar = O
n:
	bb = m.G1
	if bb == 2 {
		goto o
	}
	g = O
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	U = ap
	d = aq
	j = ar
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	k = P
	l = Q
	V = U
t:
	bB = m.G1
	if k != 0 {
		goto u
	}
	az = 1
v:
	W = 0
	bC = m.G1
	if base.B2i32(bC == W)|base.B2i32(g == W) != 0 {
		goto w
	}
	aA = W
x:
	if aA != 0 {
		goto y
	}
	E = V
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	o = k
	p = l
	aK = E
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	F = aK
H:
	cj = m.G1
	if F != 0 {
		goto I
	}
	aL = 1
J:
	if aL != 0 {
		goto K
	}
	G = F
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	K = G
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = a6
	Q = ba
	ap = a7
	aq = a8
	ar = a9
	goto n
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	m.StepsLeft = b
	return 0
o:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto p
q:
	bj = m.G0
	as = bj - 16
	m.G0 = as
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	c = bk
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl != 0 {
		goto S
	}
T:
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo&2147418113 == 1717960705 {
		goto U
	}
	at = c + 28
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(at) < uint32(bp+bq<<2) {
		c = at
		goto R
	}
e:
	aw = i + 52
V:
	ax = 2
	T = *(*int32)(unsafe.Add(a, uint32(aw)))
	if T == 0 {
		y = ax
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if bw&61440 != 8192 {
		y = ax
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T+8)))
	y = bx
f:
	U = base.B2i32(y == 0)
	d = y
	j = as
	goto r
c:
	bv = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if bv == x {
		goto e
	}
	aw = x - 8
	goto V
U:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if av == 0 {
		goto e
	}
	x = av
	goto c
W:
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br&2 != 0 {
		x = R
		goto c
	}
	au = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(au-4)))
	S = bs & -4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bt&2 == 0 {
		au = S
		goto X
	}
	x = S
	goto c
S:
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bm != 0 {
		goto W
	}
	goto T
s:
	if U != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = base.B2i32(ay&31 == 5)
	if ay&31 == 5 {
		o = P
		p = Q
		aK = bz
		goto F
	}
g:
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	k = base.B2i32(d == 2)
	l = bA
	V = 16824280
	goto t
u:
	az = bB
	goto v
w:
	aA = az
	goto x
y:
	z = 0
	bD = m.G1
	if bD == 2 {
		goto Y
	}
	e = d
	aB = z
	aC = z
	aD = z
Z:
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	aE = z
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	Y = e
	B = aB
	Z = aC
	aa = aD
ad:
	bX = m.G1
	aG = 0
	if base.B2i32(bX == aG)|base.B2i32(aE == aG) != 0 {
		goto ae
	}
	C = B
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cc = m.G1
	if cc == 1 {
		s = k
		t = l
		u = V
		v = 0
		goto a
	}
	E = aI
	goto z
Y:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = bI
	aB = bJ
	aC = bL
	aD = bK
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
	D = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aI = 0
	goto h
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = bS
	goto ab
ac:
	bU = m.G0
	X = bU - 16
	m.G0 = X
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	n = e + 4
b:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	bW = Fn2805(m, bV)
	a = m.M
	b = m.StepsLeft
	Y = 0
	B = bW
	Z = X + 15
	aa = X
	goto ad
i:
	switch e {
	case 0:
		n = 17863916
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if e&1 != 0 {
		goto ak
	}
	aF = 17865128
al:
	n = aF
	goto b
aj:
	n = 17863912
	goto b
ai:
	n = 17863908
	goto b
ak:
	aF = 17863836
	goto al
ae:
	m.StepsLeft = b - 1
	bY = Fn4764(m, B, Z, 2766)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ah
	}
	C = bY
	goto af
ag:
	if C == 2 {
		ab = Y
		goto j
	}
	aH = C + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if b1&32 == 0 {
		ab = aH
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ab = b2
j:
	m.G0 = aa + 16
	aI = ab
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16902246, j)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cf = m.G1
	if cf == aJ {
		s = k
		t = l
		u = E
		v = aJ
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ci = *(*int32)(unsafe.Add(a, _consts[73]))
	F = ci
	goto H
I:
	aL = cj
	goto J
K:
	ac = F
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 2) != 0 {
		goto an
	}
	q = ac
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
aq:
	G = q
	goto L
an:
	m.StepsLeft = b - 1
	cl = Fn4342(m, 16813682, 5)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		s = o
		t = p
		u = ac
		v = 2
		goto a
	}
	q = cl
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[73])) = q
	if q == 0 {
		ac = q
		goto am
	}
	goto aq
M:
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	I = d
	ad = G
	ae = o
	af = p
as:
	cy = m.G1
	if cy == 2 {
		goto at
	}
	aM = 0
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
aw:
	cM = m.G1
	aQ = 0
	if base.B2i32(cM == aQ)|base.B2i32(aM == aQ) != 0 {
		goto ax
	}
	aS = I
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cZ = m.G1
	if cZ == 1 {
		s = o
		t = p
		u = G
		v = 3
		goto a
	}
	K = aT
	goto N
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cu
	ad = cv
	ae = cw
	af = cx
	goto as
aA:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aR
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aT = 0
	goto k
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aM = cE
	goto au
av:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	cG = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	r = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cH&2 == 0 {
		goto aB
	}
	aP = r
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	*(*int32)(unsafe.Add(a, uint32(aN - -64))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cL | 2048
	goto aw
aB:
	aO = r
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	ag = cI & -4
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cJ&2 == 0 {
		aO = ag
		goto aD
	}
	aP = ag
	goto aC
ax:
	aR = 0
	m.StepsLeft = b - 1
	cN = Fn4948(m, I, ad, ae, af, aR)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aA
	}
	aS = cN
	goto ay
az:
	aT = aS
	goto k
O:
	ah = 0
	c1 = m.G1
	if c1 == 2 {
		goto aE
	}
	aj = K
	aU = ah
	aV = ah
aF:
	c9 = m.G1
	if c9 == 2 {
		goto aG
	}
	aW = ah
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
	am = aU
	an = aV
aJ:
	dt = m.G1
	aZ = 0
	if base.B2i32(dt == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aK
	}
l:
	dE = m.G1
	if dE == 1 {
		s = o
		t = p
		u = K
		v = 4
		goto a
	}
	goto P
aE:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = c6
	aU = c7
	aV = c8
	goto aF
aL:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aj
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto l
aG:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aW = df
	goto aH
aI:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	dh = *(*int32)(unsafe.Add(a, uint32(L+8)))
	f = dh
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di != 0 {
		goto aN
	}
aO:
	dk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl&2147418113 == 1717960705 {
		goto aP
	}
	aX = f + 28
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	dp = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(aX) < uint32(do+dp<<2) {
		f = aX
		goto aM
	}
	N = 0
d:
	am = N
	an = L
	goto aJ
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dq&2 != 0 {
		N = ak
		goto d
	}
	aY = ak
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	al = dr & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ds&2 == 0 {
		aY = al
		goto aR
	}
	N = al
	goto d
aN:
	dj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dj != 0 {
		goto aQ
	}
	goto aO
aP:
	dm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	N = dn
	goto d
aK:
	a0 = 0
	m.StepsLeft = b - 1
	Fn4951(m, an, am, a0, aj)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aL
	}
	goto l
Q:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
}
func Fn3653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, C, d, D int32
	var j, E, x, ag, ah, ai, aj, ak, al, am, k, an, ao, y, F, ap int32
	var aq, G, ar, f, c, p, as, H, I, at, au, av, aw, ax, J, ay int32
	var az, q, K, aA, r, aB, aC, aD, aE, aF, aG, aH, aI, L, aJ, aK int32
	var z, aL, N, aM, aN, A, aO, aP, aQ, aR, aS, aT, O, aU, aV, aW int32
	var P, aX, l, aY, aZ, n, Q, a0, B, a1, a2, e, a3, s, a4, R int32
	var a5, a6, o, a7, S, T, U, a8, a9, ba, bb, t, u, v, w, bc int32
	var bd, be, bf, bg, bh, h, bi, bj, bk int32
	i = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	C = l0
	d = l1
	D = i
	j = i
	E = i
	x = i
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	k = i
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	f = C
	c = D
	p = E
j:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(k == H) != 0 {
		goto k
	}
	l = x
l:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto m
	}
	n = base.B2i32(c < 0)
n:
	if n != 0 {
		goto o
	}
	Q = 1
p:
	if Q != 0 {
		goto q
	}
	T = n
	U = j
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 3) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	C = aa
	d = af
	D = ab
	j = ac
	E = ad
	x = ae
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = w
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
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
	k = am
	goto h
i:
	ao = m.G0
	y = ao - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	F = d + 12
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ap&32 != 0 {
		goto x
	}
	G = F
y:
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	f = y
	c = ar
	p = G
	goto j
x:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aq
	goto y
k:
	I = 0
	at = m.G1
	if at == 2 {
		goto z
	}
	q = d
	K = I
A:
	aA = m.G1
	if aA != 0 {
		goto B
	}
	r = 0
C:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto D
	}
	L = I
E:
	if base.B2i32(aB == 0)|base.B2i32(L == 0) != 0 {
		goto F
	}
	z = q
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		t = d
		u = j
		v = x
		w = 0
		goto a
	}
	l = P
	goto l
I:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = r
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	P = 0
	goto c
z:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = ay
	K = az
	goto A
B:
	r = K
	goto C
D:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = aI
	goto E
F:
	m.StepsLeft = b - 1
	aJ = Fn604(m, q)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto I
	}
	z = aJ
	goto G
H:
	if z < 0 {
		A = r
		goto d
	}
	N = z & 16777215
	aM = *(*int32)(unsafe.Add(a, _consts[68]))
	if aM <= N {
		A = r
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(N*12)+uint32(_consts[69])))
	A = aN
d:
	P = A
	goto c
m:
	n = d
	goto n
o:
	Q = aY
	goto p
q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	e = n
K:
	a3 = m.G1
	if a3 != 0 {
		goto L
	}
	s = c + 1
M:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	o = s
O:
	a7 = m.G1
	if a7 == 0 {
		goto P
	}
	T = e
	U = o
	goto r
J:
	B = 1
	m.StepsLeft = b - 1
	a1 = Fn1441(m, B, 16)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == B {
		t = n
		u = j
		v = l
		w = B
		goto a
	}
	e = a1
	goto K
L:
	s = j
	goto M
N:
	R = 1
	m.StepsLeft = b - 1
	a5 = Fn1441(m, s, R)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == R {
		t = e
		u = s
		v = l
		w = 2
		goto a
	}
	o = a5
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	if p == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, o, p, c)
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return e
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto t
u:
	m.StepsLeft = b - 1
	Fn1035(m, 16855107, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		t = T
		u = U
		v = l
		w = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, i, aD, aE, aF, aG, aH, x, K, L, N int32
	var O, aI, aJ, aK, aL, aM, aN, aO, y, aP, aQ, P, aR, Q, p, j int32
	var q, k, R, aS, aT, aU, aV, aW, aX, aY, S, z, aZ, a0, a1, a2 int32
	var a3, T, a4, a5, U, V, a6, a7, a8, a9, ba, bb, bc, W, bd, be int32
	var X, bf, Y, r, l, bg, bh, Z, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, aa, br, bs, bt, ab, bu, ac, s, bv, A, bw, f, bx, by, bz int32
	var bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK, b, n, B, t int32
	var C, ad, ae, af, D, bL, bM, bN, bO, bP, bQ, bR, E, bS, bT, ag int32
	var bU, bV, bW, ah, ai, bX, bY, u, v, F, G, bZ, aj, b0, b1, ak int32
	var b2, al, b3, am, b4, b5, b6, w, H, I, J, b7, b8, an, b9, ao int32
	var ca, ap, aq, ar, as, at, cb, cc, cd, ce, cf, cg, e, ch, ci, cj int32
	var au, ck, g, cl, av, aw, ax, cm, cn, co, cp, cq, cr, o, cs, ct int32
	var cu int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	x = l0
	K = h
	L = h
	N = h
	O = h
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	y = h
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	p = K
	j = L
	q = N
	k = O
	R = h
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
n:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(y == S) != 0 {
		goto o
	}
	ac = q
p:
	s = ac
b:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	A = p
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto s
	}
t:
	g = A
a:
	cl = m.G1
	if cl == 0 {
		goto u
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
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = aD
	K = aE
	L = aH
	N = aG
	O = aF
	goto h
c:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = c
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	y = aO
	goto j
k:
	aQ = m.G0
	P = aQ - 16
	m.G0 = P
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(uint32(aR)>>8) & 127
	p = 0
	j = Q
	q = 16872628
	k = P
	R = Q - 14
	goto l
m:
	switch R {
	case 0, 1, 25, 28, 32, 33:
		g = p
		goto a
	default:
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 26:
		goto y
	case 27:
		goto z
	case 99:
		s = q
		goto b
	case 100:
		goto A
	}
	goto n
A:
	s = 16870681
	goto b
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	g = aX
	goto a
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aW
	goto a
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = aV
	goto a
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aU
	goto a
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aT
	goto a
o:
	z = 0
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	U = z
	V = z
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	W = z
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	r = U
	l = V
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
I:
	bh = m.G1
	Z = 0
	if base.B2i32(bh == Z)|base.B2i32(W == Z) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		av = p
		aw = q
		ax = 0
		goto c
	}
	ac = ab
	goto p
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = a5
	V = a4
	goto C
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = r
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	ab = 0
	goto d
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = bc
	goto E
F:
	be = m.G0
	X = be - 16
	m.G0 = X
	if uint32(j) <= 111 {
		goto P
	}
	Y = 0
Q:
	r = Y
	l = X
	goto G
P:
	bf = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[74])))
	Y = bf
	goto Q
H:
	if r != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	goto I
J:
	m.StepsLeft = c - 1
	Fn1035(m, 16863176, l)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto O
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = l + 16
	ab = r
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	A = 0
	goto r
s:
	f = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	b = x
	n = f
	B = 16803331
	t = k
	C = f
	ad = f
	ae = f
	af = f
	D = f
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	E = f
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
	u = n
	v = ad
	F = ae
	G = af
W:
	bZ = m.G1
	aj = 0
	if base.B2i32(bZ == aj)|base.B2i32(E == aj) != 0 {
		goto X
	}
	ak = u
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	w = b
	H = ak
	I = C
	J = D
aa:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	ao = w
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
e:
	au = 1
	ck = m.G1
	if ck == au {
		av = A
		aw = s
		ax = au
		goto c
	}
	goto t
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = bC
	n = bK
	B = bD
	t = bE
	C = bF
	ad = bG
	ae = bH
	af = bI
	D = bJ
	goto S
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = at
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 36
	goto e
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	E = bR
	goto U
V:
	bT = m.G0
	ag = bT - 16
	m.G0 = ag
	if n != 0 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ah = bV - bW
	ai = b + 116
af:
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	bY = *(*int32)(unsafe.Add(a, uint32(b+148)))
	u = bY
	v = ag
	F = ah
	G = bX
	goto W
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ah = bU
	ai = n + 8
	goto af
X:
	m.StepsLeft = c - 1
	b0 = Fn1903(m, u)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ap = b
		aq = u
		ar = C
		as = D
		at = 0
		goto f
	}
	ak = b0
	goto Y
Z:
	al = b + 208
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 | 512
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	am = b + 212
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b+124)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	w = b6
	H = am
	I = b4
	J = b5
	goto aa
ab:
	m.StepsLeft = c - 1
	b8 = Fn1015(m, I, J, G, F, w, B, t)
	a = m.M
	c = m.StepsLeft
	an = 1
	b9 = m.G1
	if b9 == an {
		ap = w
		aq = H
		ar = I
		as = J
		at = an
		goto f
	}
	ao = b8
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(H))) = ao
	m.G0 = v + 16
	goto e
u:
	m.G0 = k + 16
	m.StepsLeft = c
	return g
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, e, J, K, L int32
	var N, aF, aG, aH, aI, aJ, aK, aL, O, aM, aN, P, Q, r, c, f int32
	var aO, R, aP, s, S, aQ, T, aR, t, u, U, v, V, aS, W, w int32
	var x, X, Y, Z, aa, ab, ac, aT, ad, aU, aV, aW, y, z, aX, ae int32
	var A, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, o, p, q, j int32
	var af, a8, a9, ba, bb, bc, bd, be, B, bf, bg, ag, bh, bi, g, ah int32
	var bj, bk, ai, aj, bl, bm, C, bn, bo, bp, D, E, F, bq, G, br int32
	var bs, bt, ak, al, am, an, ao, bu, bv, bw, bx, by, bz, k, bA, bB int32
	var bC, bD, bE, bF, ap, aq, l, ar, H, as, at, I, au, bG, bH, bI int32
	var bJ, bK, bL, bM, n, bN, bO, bP int32
	_ = br
	d = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	e = l0
	J = d
	K = d
	L = d
	N = d
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	O = d
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	r = d
	c = L
	f = N
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	s = J
	S = r
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	y = s
	z = K
p:
	aX = m.G1
	ae = 0
	if base.B2i32(aX == ae)|base.B2i32(O == ae) != 0 {
		goto q
	}
a:
	bE = m.G1
	if bE == 0 {
		goto r
	}
c:
	bG = m.G1
	if bG == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
g:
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
	e = aA
	J = aB
	K = aE
	L = aC
	N = aD
	goto h
u:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto j
k:
	aN = m.G0
	P = aN - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(e+132)))
	r = base.B2i32(Q == 0)
	c = Q
	f = P
	goto l
m:
	if r != 0 {
		goto c
	}
	R = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e+209))))
	s = base.B2i32(aP&R == 0)
	S = R
	goto n
o:
	if s != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if T <= 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+36)))
	t = aR
	u = 1
	U = T
	v = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if V == 9 {
		goto x
	}
	if V != 32 {
		goto y
	}
	W = v
z:
	w = W
	x = u + 1
A:
	X = 1
	Y = U - X
	if Y != 0 {
		t = t + X
		u = x
		U = Y
		v = w
		goto w
	}
	Z = x
	aa = base.B2i32(w == 0)
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == ac {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = 0
	if aa&base.B2i32(aT == ad) == ad {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if Z == aU {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+120)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	y = aV
	z = ac
	goto p
v:
	Z = S
	aa = 1
	goto B
x:
	aS = base.I32_div_s(u-1, int32(8))
	w = v
	x = aS<<3 + 9
	goto A
y:
	W = 1
	goto z
q:
	A = 0
	aY = m.G1
	if aY == 2 {
		goto C
	}
	o = y
	p = z
	q = 16862035
	j = f
	af = A
D:
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	B = A
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	g = af
	ah = A
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
J:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(B == ai) != 0 {
		goto K
	}
	C = j
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	D = o
	E = p
	F = q
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
d:
	bt = m.G1
	if bt == 0 {
		goto P
	}
e:
	bD = m.G1
	if bD == 1 {
		goto u
	}
	goto a
C:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	o = a3
	p = a4
	q = a5
	j = a6
	af = a7
	goto D
f:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	goto e
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto F
G:
	bg = m.G0
	ag = bg - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	bh = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = ag
	ah = base.B2i32(bi == 2)
	goto H
I:
	if ah != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	goto J
K:
	aj = 0
	m.StepsLeft = b - 1
	bl = Fn1023(m, aj, o, p, q, j)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ak = o
		al = p
		am = q
		an = j
		ao = aj
		goto f
	}
	C = bl
	goto L
M:
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	D = bp
	E = g + 12
	F = bo
	goto N
O:
	G = 1
	m.StepsLeft = b - 1
	br = Fn5004(m, F, D, G, E)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == G {
		ak = D
		al = E
		am = F
		an = C
		ao = G
		goto f
	}
	goto d
P:
	m.G0 = g + 16
	goto e
r:
	bF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(e+132))) = bF
	if c == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	if ap != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
b:
	goto c
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+552)))
	m.StepsLeft = b - 1
	l = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto b
	}
	ar = aq + 4
	H = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(H) < uint32(l) {
		goto R
	}
	as = l
S:
	*(*int32)(unsafe.Add(a, uint32(ar))) = H - as
	at = aq + 632
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(I) < uint32(l) {
		goto T
	}
	au = l
U:
	*(*int32)(unsafe.Add(a, uint32(at))) = I - au
	goto b
R:
	as = H
	goto S
T:
	au = I
	goto U
s:
	m.G0 = f + 16
	goto t
}
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aM, aN, aO, aP, aQ, j, aR, aS, aT, aU, aV, aW, p, g, q int32
	var aa, ab, ac, aX, aY, aZ, a0, a1, a2, a3, k, a4, a5, ad, ae, a6 int32
	var l, h, r, a7, af, a8, ag, H, a9, ba, bb, bc, bd, ah, be, bf int32
	var I, J, bg, bh, bi, bj, bk, bl, bm, K, bn, ai, bo, bp, c, bq int32
	var aj, br, bs, bt, ak, bu, al, bv, am, an, ao, bw, bx, by, bz, bA int32
	var bB, ap, bC, bD, bE, aq, bF, A, bG, s, bH, bI, ar, bJ, B, bK int32
	var bL, as, C, L, bM, bN, bO, at, bP, i, N, bQ, bR, n, bS, bT int32
	var bU, bV, bW, e, bX, bY, bZ, b0, b1, b2, b3, b4, b5, d, t, O int32
	var D, P, au, av, aw, Q, b6, b7, b8, b9, ca, cb, cc, R, cd, ce int32
	var ax, cf, cg, ch, ay, az, ci, cj, E, F, S, T, ck, aA, cl, cm int32
	var aB, cn, aC, co, aD, cp, cq, cr, G, U, V, W, cs, ct, aE, cu int32
	var aF, cv, aG, aH, aI, aJ, aK, cw, cx, cy, cz, cA, cB, f, cC, cD int32
	var cE, cF, cG, aL, cH, cI, cJ, X, Y, Z, cK, cL, cM, u, v, w int32
	var x, y, cN, cO, cP, cQ, cR, cS, o, cT, cU, cV int32
	z = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	p = l0
	g = l1
	q = l2
	aa = z
	ab = z
	ac = z
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	k = z
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	l = aa
	h = ab
	r = ac
l:
	a7 = m.G1
	if h != 0 {
		goto m
	}
	af = 1
n:
	if af != 0 {
		goto o
	}
	s = p
p:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	B = l
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	as = s
t:
	C = as
	L = B
u:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	at = C
w:
	bP = m.G1
	if bP == 0 {
		goto b
	}
	i = at
	N = L
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	X = g
	Y = N
	Z = h
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
b:
	cM = m.G1
	if cM == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = aR
	g = aW
	q = aS
	aa = aT
	ab = aU
	ac = aV
	goto h
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = y
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = b
	return
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	k = a3
	goto j
k:
	a5 = m.G0
	ad = a5 - 16
	m.G0 = ad
	ae = p + 108
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = ae
	h = a6
	r = ad
	goto l
m:
	af = a7
	goto n
o:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(k == ag) != 0 {
		goto H
	}
	A = p
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	s = A
	goto p
H:
	H = 0
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	I = H
	J = H
L:
	bg = m.G1
	if bg == 2 {
		goto M
	}
	K = H
N:
	bn = m.G1
	ai = 0
	if base.B2i32(bn == ai)|base.B2i32(K == ai) != 0 {
		goto O
	}
	c = I
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
R:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(K == 1) != 0 {
		goto S
	}
	al = J
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		u = p
		v = g
		w = l
		x = h
		y = 0
		goto a
	}
	A = aq
	goto I
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	I = be
	J = bf
	goto L
d:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = J
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	aq = 0
	goto c
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	K = bm
	goto N
O:
	m.StepsLeft = b - 1
	bo = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = I
		ao = 0
		goto d
	}
	c = bo
	goto P
Q:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aj)
	br = 770
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17207584
	goto R
S:
	m.StepsLeft = b - 1
	bt = Fn1509(m, 48)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		an = c
		ao = ak
		goto d
	}
	al = bt
	goto T
U:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	aq = c
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	C = A
	L = l
	goto u
q:
	m.StepsLeft = b - 1
	bI = Fn3944(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bJ = m.G1
	if bJ == ar {
		u = s
		v = g
		w = l
		x = h
		y = ar
		goto a
	}
	B = bI
	goto r
s:
	if B != 0 {
		i = s
		N = B
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+108)))
	as = bL
	goto t
v:
	m.StepsLeft = b - 1
	bN = Fn3947(m, C, g, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		u = C
		v = g
		w = L
		x = h
		y = 2
		goto a
	}
	at = bN
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = 16842575
	goto z
A:
	n = 0
	bS = m.G1
	if bS == 2 {
		goto V
	}
	d = i
	t = q
	O = 16804314
	D = r
	P = n
	au = n
	av = n
	aw = n
	Q = n
W:
	b6 = m.G1
	if b6 == 2 {
		goto X
	}
	R = n
Y:
	cd = m.G1
	if cd == 0 {
		goto Z
	}
	E = t
	F = au
	S = av
	T = aw
aa:
	ck = m.G1
	aA = 0
	if base.B2i32(ck == aA)|base.B2i32(R == aA) != 0 {
		goto ab
	}
	aB = E
ac:
	cn = m.G1
	if cn == 0 {
		goto ad
	}
	G = d
	U = aB
	V = P
	W = Q
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(R == 1) != 0 {
		goto af
	}
	aF = G
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
e:
	cF = m.G1
	if cF == 1 {
		u = i
		v = g
		w = N
		x = h
		y = 3
		goto a
	}
	goto B
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 36
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bX
	t = b5
	O = bY
	D = bZ
	P = b0
	au = b1
	av = b2
	aw = b3
	Q = b4
	goto W
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aK
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aJ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	goto e
X:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	R = cc
	goto Y
Z:
	ce = m.G0
	ax = ce - 16
	m.G0 = ax
	if t != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ch = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ay = cg - ch
	az = d + 116
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	cj = *(*int32)(unsafe.Add(a, uint32(d+148)))
	E = cj
	F = ax
	S = ay
	T = ci
	goto aa
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ay = cf
	az = t + 8
	goto aj
ab:
	m.StepsLeft = b - 1
	cl = Fn1903(m, E)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aG = d
		aH = E
		aI = P
		aJ = Q
		aK = 0
		goto f
	}
	aB = cl
	goto ac
ad:
	aC = d + 208
	co = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = co | 512
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	aD = d + 212
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+124)))
	cr = *(*int32)(unsafe.Add(a, uint32(d+128)))
	G = cr
	U = aD
	V = cp
	W = cq
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn1015(m, V, W, T, S, G, O, D)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cu = m.G1
	if cu == aE {
		aG = G
		aH = U
		aI = V
		aJ = W
		aK = aE
		goto f
	}
	aF = ct
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	m.G0 = F + 16
	goto e
C:
	aL = *(*int32)(unsafe.Add(a, uint32(i+116)))
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if aL != cH {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i+28)))
	cJ = *(*int32)(unsafe.Add(a, uint32(i+212)))
	X = aL
	Y = cJ
	Z = cI
	goto D
E:
	m.StepsLeft = b - 1
	Fn3778(m, i, Y, q, X, Z)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = i
		v = X
		w = Y
		x = Z
		y = 4
		goto a
	}
	goto b
F:
	m.G0 = r + 16
	goto G
}
func Fn3979(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ap, aq, ar, as, at, I, au, av, aw, c, Y, i, ax, ay, az int32
	var aA, aB, aC, aD, g, aE, j, aF, s, d, t, aG, k, aH, aI, aJ int32
	var Z, u, h, aK, aL, v, aM, aa, aN, aO, ab, J, aP, w, aQ, aR int32
	var aS, aT, aU, x, aV, aW, aX, aY, f, K, l, ac, aZ, a0, a1, a2 int32
	var a3, a4, a5, y, a6, a7, n, ad, a8, z, e, a9, A, ba, ae, bb int32
	var bc, L, bd, af, N, be, bf, B, bg, C, bh, ag, bi, ah, bj, bk int32
	var O, ai, bl, D, bm, bn, bo, aj, bp, P, ak, bq, br, bs, al, Q int32
	var R, S, bt, bu, bv, bw, bx, by, E, bz, bA, bB, am, an, bC, o int32
	var bD, ao, bE, bF, bG, T, U, bH, bI, V, W, bJ, F, G, bK, bL int32
	var bM, p, q, r, bN, bO, bP, bQ, bR, bS, X, bT, bU, bV int32
	_ = bF
	H = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	c = l0
	Y = H
	i = H
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	g = H
j:
	aE = m.G1
	if aE != 0 {
		goto k
	}
	j = base.B2i32(c == 0)
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	d = j
	t = i
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	k = t
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	u = d
	h = k
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	v = u
t:
	aM = m.G1
	aa = 0
	if base.B2i32(aM == aa)|base.B2i32(g == aa) != 0 {
		goto u
	}
	ab = v
v:
	J = ab
w:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	o = J
y:
	bD = m.G1
	if h != 0 {
		goto z
	}
	ao = 1
A:
	if ao == 0 {
		goto B
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	T = o
	U = h
E:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	V = T
	W = U
d:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	F = V
	G = W
b:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = au
	Y = aw
	i = av
	goto h
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = r
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = q
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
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
	g = aD
	goto j
k:
	j = Y
	goto l
m:
	if j != 0 {
		F = j
		G = i
		goto b
	}
	if c&3 != 0 {
		F = j
		G = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&31 != 5 {
		F = s
		G = i
		goto b
	}
	d = s
	t = s & 536870912
	goto n
o:
	if t != 0 {
		V = d
		W = t
		goto d
	}
	k = d & 1024
	goto p
q:
	if k != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if aI != aJ {
		goto e
	}
	Z = 1
L:
	u = d & 1073793024
	h = Z
	goto r
e:
	if d&8192 == 0 {
		T = d
		U = k
		goto E
	}
	if d&135168 == 131072 {
		V = d
		W = k
		goto d
	}
	Z = 0
	goto L
s:
	if u != 0 {
		J = u
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = aL
	goto t
u:
	m.StepsLeft = b - 1
	aN = Fn3980(m, c, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = v
		q = h
		r = 0
		goto a
	}
	ab = aN
	goto v
x:
	w = 0
	aQ = m.G1
	if aQ == 2 {
		goto M
	}
	f = c
	K = w
	l = w
	ac = w
N:
	aZ = m.G1
	if aZ == 2 {
		goto O
	}
	y = w
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	z = K
	e = ac
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	A = z
T:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(y == ae) != 0 {
		goto U
	}
	L = l
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
X:
	af = A
	N = L
Y:
	be = m.G1
	if be == 0 {
		goto Z
	}
	B = af
aa:
	bg = m.G1
	if bg == 0 {
		goto ab
	}
	C = B
ac:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(y == 1) != 0 {
		goto ad
	}
ae:
	ah = C
af:
	bj = m.G1
	if bj == 0 {
		goto ag
	}
	O = ah
ah:
	ai = N
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = m.G1
	if bl == 0 {
		goto aj
	}
	D = ai
ak:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(y == 2) != 0 {
		goto al
	}
	aj = D
am:
	bp = m.G1
	if bp == 0 {
		goto an
	}
	ak = aj
ao:
	bq = m.G1
	if bq == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 1
	bC = m.G1
	if bC == an {
		p = J
		q = h
		r = an
		goto a
	}
	o = am
	goto y
M:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = aV
	K = aY
	l = aW
	ac = aX
	goto N
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = e
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	am = 0
	goto f
O:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	y = a5
	goto P
Q:
	a7 = m.G0
	n = a7 - 16
	m.G0 = n
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(K)
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	z = base.B2i32(ad <= a8)
	e = n
	goto R
S:
	if z != 0 {
		af = z
		N = l
		goto Y
	}
	A = f + 16
	goto T
U:
	m.StepsLeft = b - 1
	bb = Fn3978(m, f)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		Q = A
		R = l
		S = 0
		goto c
	}
	L = bb
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	goto X
Z:
	bf = *(*int32)(unsafe.Add(a, _consts[51]))
	B = bf
	goto aa
ab:
	if B != 0 {
		ah = B
		goto af
	}
	C = e + 4
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5339(m, C)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bi = m.G1
	if bi == ag {
		Q = C
		R = N
		S = ag
		goto c
	}
	goto ae
ag:
	m.StepsLeft = b - 1
	bk = Fn5170(m)
	a = m.M
	b = m.StepsLeft
	O = bk
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	D = e + 8
	goto ak
al:
	m.StepsLeft = b - 1
	bn = Fn3956(m, O, f, 2344, D)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		Q = O
		R = D
		S = 2
		goto c
	}
	aj = bn
	goto am
an:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 10 {
		ai = P
		goto ai
	}
	ak = P
	goto ao
ap:
	br = *(*int32)(unsafe.Add(a, _consts[51]))
	if br == 0 {
		goto aq
	}
	al = ak
ar:
	m.G0 = e + 16
	am = al
	goto f
aq:
	m.StepsLeft = b - 1
	Fn5342(m, e+4)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = bs
	goto ar
z:
	ao = bD
	goto A
B:
	m.StepsLeft = b
	return o
C:
	m.StepsLeft = b - 1
	bF = Fn3982(m, c, o)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = o
		q = h
		r = 2
		goto a
	}
	goto D
F:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		p = T
		q = U
		r = 3
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn1019(m, c, 5)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		p = F
		q = G
		r = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4035(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, c, R, S, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, T, d, r, aV, s, aW, aX, t int32
	var U, C, D, aY, V, E, aZ, a0, a1, a2, a3, a4, a5, i, a6, a7 int32
	var a8, a9, ba, bb, bc, u, bd, W, X, F, Y, be, bf, Z, aa, bg int32
	var ab, bh, bi, bj, ac, bk, bl, bm, bn, G, bo, bp, bq, br, bs, ad int32
	var bt, bu, bv, bw, bx, by, e, f, bz, bA, bB, bC, bD, bE, bF, bG int32
	var n, bH, bI, bJ, bK, bL, bM, bN, ae, bO, af, bP, H, bQ, ag, ah int32
	var bR, bS, bT, bU, bV, bW, bX, ai, bY, bZ, b0, b1, b2, aj, b3, b4 int32
	var I, b5, b6, b7, b8, b9, ca, cb, g, cc, cd, ce, cf, cg, ch, ci int32
	var J, cj, K, ck, L, ak, al, am, cl, cm, an, cn, co, cp, ao, cq int32
	var cr, ap, cs, ct, cu, cv, cw, aq, cx, cy, cz, cA, cB, cC, cD, cE int32
	var ar, h, as, cF, N, cG, cH, j, v, cI, cJ, at, au, w, av, aw int32
	var cK, cL, cM, ax, O, cN, cO, cP, ay, az, o, aA, P, aB, aC, Q int32
	var aD, x, y, z, A, cQ, cR, cS, cT, cU, cV, B, cW, cX, cY int32
	p = 0
	aE = m.G1
	if aE == 2 {
		goto n
	}
	c = l0
	R = p
	S = p
	k = p
o:
	aN = m.G1
	if aN == 2 {
		goto p
	}
	l = p
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	d = R
	r = S
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	s = r
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	C = d
	D = s
w:
	aY = m.G1
	V = 0
	if base.B2i32(aY == V)|base.B2i32(l == V) != 0 {
		goto x
	}
y:
	e = C
	f = D
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	ar = e
E:
	h = ar
	as = f
F:
	cF = m.G1
	if cF != 0 {
		goto G
	}
	N = base.B2i32(h&8192 == 0)
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	j = N
	v = k
J:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto K
	}
	if v != 0 {
		goto k
	}
	at = 127
	au = int32(uint32(h)>>22) & at
	w = au
	av = base.B2i32(au != at)
L:
	if av != 0 {
		goto M
	}
	aw = 1
N:
	if aw != 0 {
		goto O
	}
	O = w
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
k:
	cP = m.G1
	if cP == 0 {
		goto R
	}
e:
	m.StepsLeft = b
	return
n:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aJ
	R = aM
	S = aK
	k = aL
	goto o
c:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = A
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	m.StepsLeft = b
	return
p:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto q
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	d = T
	r = base.B2i32(T&575488 == 0)
	goto s
t:
	if r != 0 {
		h = d
		as = r
		goto F
	}
	s = base.B2i32(d&49152 == 0)
	goto u
v:
	if s != 0 {
		e = d
		f = s
		goto b
	}
	aX = base.B2i32(c == 0)
	if c == 0 {
		e = d
		f = aX
		goto b
	}
	t = c & 3
	if t != 0 {
		e = d
		f = t
		goto b
	}
	U = base.B2i32(d&31 != 5)
	if d&31 != 5 {
		e = U
		f = t
		goto b
	}
	C = U
	D = t
	goto w
x:
	E = 0
	aZ = m.G1
	if aZ == 2 {
		goto S
	}
	i = c
T:
	a6 = m.G1
	if a6 == 2 {
		goto U
	}
	u = E
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
	F = E
	Y = E
X:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto Y
	}
	if Y != 0 {
		goto Z
	}
	Z = base.B2i32(F != 32768)
aa:
	if Z != 0 {
		goto ab
	}
	aa = 1
ac:
	if aa != 0 {
		goto ad
	}
ae:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(u == 1) != 0 {
		goto af
	}
ag:
	bl = m.G1
	if bl == 0 {
		goto ah
	}
Z:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 2) != 0 {
		goto ai
	}
f:
	by = m.G1
	if by == 1 {
		x = C
		y = D
		z = k
		A = 0
		goto c
	}
	goto y
S:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	i = a5
	goto T
g:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ad
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = i
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + ad
	goto f
U:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	u = bc
	goto V
W:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W & -49153
	X = W & 49152
	F = X
	Y = base.B2i32(X == 16384)
	goto X
Y:
	Z = F
	goto aa
ab:
	aa = be
	goto ac
ad:
	bg = m.G1
	ab = 0
	if base.B2i32(bg == ab)|base.B2i32(u == ab) != 0 {
		goto aj
	}
ak:
	bi = m.G1
	if bi == 0 {
		goto f
	}
	goto ae
aj:
	m.StepsLeft = b - 1
	Fn1122(m, i)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		G = 0
		goto g
	}
	goto ak
af:
	m.StepsLeft = b - 1
	Fn1035(m, 16795906, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bk = m.G1
	if bk == ac {
		G = ac
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn1121(m, i)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		G = 2
		goto g
	}
	goto f
z:
	bA = m.G1
	if bA == 2 {
		goto al
	}
	n = c
am:
	bH = m.G1
	if bH == 2 {
		goto an
	}
	ae = 0
ao:
	bO = m.G1
	if bO == 0 {
		goto ap
	}
	H = n
aq:
	bQ = m.G1
	ag = 0
	if base.B2i32(bQ == ag)|base.B2i32(ae == ag) != 0 {
		goto ar
	}
as:
	bS = m.G1
	if bS == 0 {
		goto at
	}
a:
	aj = 1
	b3 = m.G1
	if b3 == aj {
		x = e
		y = f
		z = k
		A = aj
		goto c
	}
	goto A
al:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	n = bG
	goto am
au:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ah
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ai
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = H
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ai
	goto a
an:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ae = bN
	goto ao
ap:
	if n == 0 {
		goto a
	}
	if n&3 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if af&31 == 27 {
		goto a
	}
	if af&524288 == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[75]))
	H = bP
	goto aq
ar:
	ah = 0
	m.StepsLeft = b - 1
	Fn1016(m, H, 16859702, ah)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto au
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	I = 0
	b5 = m.G1
	if b5 == 2 {
		goto av
	}
	g = c
aw:
	cc = m.G1
	if cc == 2 {
		goto ax
	}
	J = I
ay:
	cj = m.G1
	if cj != 0 {
		goto az
	}
	K = base.B2i32(g == 0)
aA:
	ck = m.G1
	if ck == 0 {
		goto aB
	}
	al = K
	am = I
aC:
	cl = m.G1
	if cl == 0 {
		goto aD
	}
aE:
	cm = m.G1
	an = 0
	if base.B2i32(cm == an)|base.B2i32(J == an) != 0 {
		goto aF
	}
h:
	co = m.G1
	if co == 0 {
		goto l
	}
d:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(J == 1) != 0 {
		goto aG
	}
aH:
	cr = m.G1
	if cr == 0 {
		goto aI
	}
l:
	cC = m.G1
	if cC == 1 {
		x = e
		y = f
		z = k
		A = 2
		goto c
	}
	goto C
av:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	g = cb
	goto aw
m:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ap
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aq
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = g
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aq
	goto l
ax:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	J = ci
	goto ay
az:
	K = I
	goto aA
aB:
	if K != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = L & 31
	if ak == 27 {
		goto d
	}
	if L&2048 != 0 {
		goto d
	}
	al = L
	am = base.B2i32(ak != 5)
	goto aC
aD:
	if am != 0 {
		goto h
	}
	if al&49152 == 0 {
		goto h
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, g)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ap = 0
		goto m
	}
	goto h
aG:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cq = m.G1
	if cq == ao {
		ap = ao
		goto m
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = cE
	goto E
G:
	N = as
	goto H
I:
	if N != 0 {
		goto e
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	if h&31 == 27 {
		goto i
	}
	if h&1073745920 != 0 {
		goto e
	}
i:
	cH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = cH
	v = base.B2i32(uint32(h&532676608) < 12582912)
	goto J
K:
	w = h
	av = v
	goto L
M:
	aw = cI
	goto N
O:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 3) != 0 {
		goto aJ
	}
	ax = w
aK:
	O = ax
	goto P
aJ:
	m.StepsLeft = b - 1
	cL = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		x = w
		y = j
		z = v
		A = 3
		goto c
	}
	ax = cL
	goto aK
Q:
	if O < 0 {
		goto aL
	}
	cO = *(*int32)(unsafe.Add(a, _consts[68]))
	if !(cO <= O&16777215) {
	}
aL:
	goto k
R:
	if j == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if ay != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn6053(m, j)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	goto e
aM:
	az = *(*int32)(unsafe.Add(a, uint32(ay+552)))
	m.StepsLeft = b - 1
	o = Fn6057(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, j)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto j
	}
	aA = az + 4
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(P) < uint32(o) {
		goto aN
	}
	aB = o
aO:
	*(*int32)(unsafe.Add(a, uint32(aA))) = P - aB
	aC = az + 632
	Q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(Q) < uint32(o) {
		goto aP
	}
	aD = o
aQ:
	*(*int32)(unsafe.Add(a, uint32(aC))) = Q - aD
	goto j
aN:
	aB = P
	goto aO
aP:
	aD = Q
	goto aQ
}
func Fn4046(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, e, aj, ak, al, am, b, J, K, f, an int32
	var ao, ap, aq, ar, as, at, g, au, av, L, N, t, h, aw, O, u int32
	var ax, P, ay, az, i, aA, j, aB, Q, k, l, aC, R, S, n, o int32
	var aD, T, aE, aF, U, aG, V, p, aH, W, v, X, aI, aJ, w, aK int32
	var aL, aM, Y, q, r, x, aN, aO, aP, y, aQ, aR, Z, aa, z, ab int32
	var aS, A, B, aT, aU, C, ac, aV, aW, D, aX, ad, E, aY, F, G int32
	var H, I, aZ, a0, a1, a2, a3, a4, s, a5, a6, a7 int32
	d = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	b = l0
	J = d
	K = d
	f = d
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	g = d
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	t = J
	h = K
j:
	aw = m.G1
	if h != 0 {
		goto k
	}
	O = 1
l:
	u = 0
	ax = m.G1
	if base.B2i32(ax == u)|base.B2i32(g == u) != 0 {
		goto m
	}
	P = u
n:
	if P != 0 {
		goto o
	}
	i = t
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	j = 1
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	k = i
	l = j
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	n = k
	o = l
v:
	aD = m.G1
	if n != 0 {
		goto w
	}
	T = 1
x:
	if T != 0 {
		goto y
	}
	p = o
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	q = n
	r = p
	x = f
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	y = q
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	aa = r
F:
	z = y
	ab = aa
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	A = z
	B = ab
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	ad = B
K:
	E = ad
b:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aj
	J = am
	K = ak
	f = al
	goto f
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = I
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	g = at
	goto h
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	L = 127
	N = int32(uint32(av)>>22) & L
	t = N
	h = base.B2i32(N != L)
	goto j
k:
	O = aw
	goto l
m:
	P = O
	goto n
o:
	m.StepsLeft = c - 1
	ay = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = t
		G = h
		H = f
		I = 0
		goto a
	}
	i = ay
	goto p
q:
	j = h
	goto r
s:
	switch i {
	case 0, 2:
		E = j
		goto b
	case 1:
	default:
		A = i
		B = j
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Q & 3145728
	l = Q
	goto t
u:
	if k != 0 {
		z = k
		ab = l
		goto G
	}
	R = 127
	S = int32(uint32(l)>>22) & R
	n = base.B2i32(S != R)
	o = S
	goto v
w:
	T = aD
	goto x
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	V = o
N:
	p = V
	goto z
M:
	m.StepsLeft = c - 1
	aF = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	U = 1
	aG = m.G1
	if aG == U {
		F = n
		G = o
		H = f
		I = U
		goto a
	}
	V = aF
	goto N
A:
	W = b + 12
	v = 0
	if p < v {
		w = v
		goto c
	}
	X = p & 16777215
	aI = *(*int32)(unsafe.Add(a, _consts[68]))
	if aI <= X {
		w = v
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(X*12)+uint32(_consts[69])))
	w = aJ
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aL&32 != 0 {
		goto O
	}
	Y = W
P:
	q = Y
	r = w
	x = aK
	goto B
O:
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = aM
	goto P
C:
	m.StepsLeft = c - 1
	aO = Fn3992(m, q, x, r)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		F = q
		G = r
		H = x
		I = 2
		goto a
	}
	y = aO
	goto D
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aR&-3145729 | y
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = Z
	goto F
H:
	m.StepsLeft = c
	return base.B2i32(z == 1048576)
J:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU&3145728 == 1048576 {
		E = B
		goto b
	}
	C = 0
	if A < C {
		D = C
		goto d
	}
	ac = A & 16777215
	aV = *(*int32)(unsafe.Add(a, _consts[68]))
	if aV <= ac {
		D = C
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac*12)+uint32(_consts[69])))
	D = aW
d:
	aX = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ad = base.B2i32(aX == 1)
	goto K
L:
	m.StepsLeft = c
	return E
}
func Fn4109(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ak, al, am, an, ao, e, ap, aq, ar, as, at, c, L, N, O int32
	var i, au, av, aw, ax, ay, az, aA, f, aB, aC, P, Q, j, k, g int32
	var aD, R, S, l, y, aE, T, z, aF, U, aG, aH, n, aI, V, A int32
	var W, aJ, aK, B, aL, aM, aN, X, o, p, q, aO, aP, Y, aQ, C int32
	var aR, aS, D, E, F, aT, G, aU, aV, r, aW, Z, aX, aY, aZ, a0 int32
	var a1, aa, a2, a3, s, H, a4, a5, a6, a7, a8, a9, ba, ab, bb, bc int32
	var bd, ac, ad, I, ae, af, J, be, ag, bf, bg, ah, bh, bi, bj, bk int32
	var bl, bm, bn, bo, ai, bp, bq, br, aj, bs, K, bt, bu, bv, bw, bx int32
	var by, t, u, v, w, x, bz, bA, bB, bC, bD, bE, h, bF, bG, bH int32
	d = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	c = l0
	L = d
	N = d
	O = d
	i = d
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	f = d
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	j = L
	k = N
	g = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	l = j
	y = k
k:
	aE = m.G1
	if l != 0 {
		goto l
	}
	T = 1
m:
	z = 0
	aF = m.G1
	if base.B2i32(aF == z)|base.B2i32(f == z) != 0 {
		goto n
	}
	U = z
o:
	if U != 0 {
		goto p
	}
	n = y
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	o = l
	p = n
	q = i
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = o
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	D = C
	E = p
	F = q
x:
	aT = m.G1
	if aT != 0 {
		goto y
	}
	G = base.B2i32(D != 3145728)
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	r = G
B:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	K = c
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
F:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
J:
	by = m.G1
	if by == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ap
	L = at
	N = aq
	O = ar
	i = as
	goto e
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = x
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	m.StepsLeft = b
	return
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
	aC = m.G0
	P = aC - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Q & 3145728
	k = Q
	g = P
	goto i
j:
	if j != 0 {
		D = j
		E = k
		F = i
		goto x
	}
	R = 127
	S = int32(uint32(k)>>22) & R
	l = base.B2i32(S != R)
	y = S
	goto k
l:
	T = aE
	goto m
n:
	U = T
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		t = c
		u = l
		v = y
		w = i
		x = 0
		goto a
	}
	n = aG
	goto q
r:
	V = c + 12
	A = 0
	if n < A {
		B = A
		goto b
	}
	W = n & 16777215
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	if aJ <= W {
		B = A
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(W*12)+uint32(_consts[69])))
	B = aK
b:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aM&32 != 0 {
		goto M
	}
	X = V
N:
	o = X
	p = B
	q = aL
	goto s
M:
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	X = aN
	goto N
t:
	m.StepsLeft = b - 1
	aP = Fn3992(m, o, q, p)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aQ = m.G1
	if aQ == Y {
		t = c
		u = o
		v = p
		w = q
		x = Y
		goto a
	}
	C = aP
	goto u
v:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS&-3145729 | C
	goto w
y:
	G = D
	goto z
A:
	if G != 0 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	r = aV
	goto B
C:
	Z = 0
	aX = m.G1
	if aX == 2 {
		goto O
	}
	s = c
	H = Z
P:
	a4 = m.G1
	if a4 == 2 {
		goto Q
	}
	ab = Z
R:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto S
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = 127
	ad = int32(uint32(bd)>>22) & ac
	I = ad
	ae = base.B2i32(ad != ac)
T:
	if ae != 0 {
		goto U
	}
	af = 1
V:
	J = 0
	be = m.G1
	if base.B2i32(be == J)|base.B2i32(ab == J) != 0 {
		goto W
	}
	ag = J
X:
	if ag != 0 {
		goto Y
	}
	ah = I
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		t = c
		u = r
		v = E
		w = F
		x = 2
		goto a
	}
	K = aj
	goto D
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = a2
	H = a3
	goto P
ab:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = I
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	aj = 0
	goto c
Q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = ba
	goto R
S:
	I = H
	ae = H
	goto T
U:
	af = bb
	goto V
W:
	ag = af
	goto X
Y:
	m.StepsLeft = b - 1
	bf = Fn604(m, s)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ab
	}
	ah = bf
	goto Z
aa:
	m.StepsLeft = b - 1
	bi = Fn611(m, ah)
	a = m.M
	b = m.StepsLeft
	aj = bi
	goto c
E:
	bu = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, r, 16801387, g)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		t = K
		u = r
		v = E
		w = F
		x = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = g + 16
	goto L
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var i, g, j, r, L, N, O, P, Q, aA, aB, aC, aD, aE, aF, aG int32
	var R, aH, s, aI, S, T, U, V, t, k, W, aJ, aK, aL, l, aM int32
	var u, v, X, aN, aO, Y, w, Z, aa, x, y, e, z, n, o, A int32
	var aP, ab, B, C, ac, ad, aQ, ae, D, af, ag, aR, p, aS, h, E int32
	var q, aT, ah, aU, aV, F, aW, G, H, ai, aX, aY, aj, I, ak, al int32
	var J, aZ, K, a0, a1, a2, a3, a4, a5, a6, d, a7, a8, a9 int32
	f = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	i = l0
	g = l1
	j = l2
	r = l3
	L = f
	N = f
	O = f
	P = f
	Q = f
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	R = f
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	x = i
	y = g
	e = L
	z = N
	n = O
	o = P
	A = Q
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	ab = x
	B = j
j:
	C = ab
	ac = y
	ad = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	h = C
	E = ac
	q = ad
m:
	aT = m.G1
	ah = 0
	if base.B2i32(aT == ah)|base.B2i32(R == ah) != 0 {
		goto n
	}
	F = E
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
q:
	K = q
a:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 36
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ar
	g = az
	j = as
	r = at
	L = au
	N = av
	O = aw
	P = ax
	Q = ay
	goto d
s:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 36
	m.StepsLeft = b
	return 0
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	R = aG
	goto f
g:
	s = i + 12
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aI&32 == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if U != 0 {
		t = T
		k = U
		goto b
	}
	V = T
u:
	m.StepsLeft = b
	return j - V
b:
	W = g + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aK&32 != 0 {
		goto v
	}
	l = W
w:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if k != 0 {
		goto x
	}
y:
	aa = 0
z:
	x = aJ
	y = base.B2i32(aa == 0)
	e = t
	z = l
	n = k
	o = j - t
	A = aM
	goto h
t:
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if S == 0 {
		V = s
		goto u
	}
	t = s
	k = S
	goto b
v:
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	l = aL
	goto w
x:
	u = j
	v = l
	X = k
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = aN - aO
	if Y != 0 {
		aa = Y
		goto z
	}
	w = 1
	Z = X - w
	if Z != 0 {
		u = u + w
		v = v + w
		X = Z
		goto A
	}
	goto y
i:
	if y != 0 {
		K = o
		goto a
	}
	ab = o + 1
	B = x + e
	goto j
l:
	ae = -1
	D = C
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto C
	}
	af = D - 1
	ag = af + e
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aR != A&255 {
		D = af
		goto B
	}
	p = ag
D:
	aS = base.B2i32(p == 0)
	if p == 0 {
		K = ae
		goto a
	}
	h = p
	E = aS
	q = ae
	goto m
C:
	p = 0
	goto D
n:
	m.StepsLeft = b - 1
	aU = Fn3536(m, r, e, h, B)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto s
	}
	F = aU
	goto o
p:
	if h != F {
		goto E
	}
	if n != 0 {
		goto F
	}
G:
	al = 0
H:
	if al == 0 {
		m.StepsLeft = b
		return h - e
	}
E:
	J = F - e
	aZ = base.B2i32(0 < J)
	if 0 < J {
		C = J
		ac = aZ
		ad = q
		goto k
	}
	goto q
F:
	G = h
	H = z
	ai = n
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aj = aX - aY
	if aj != 0 {
		al = aj
		goto H
	}
	I = 1
	ak = ai - I
	if ak != 0 {
		G = G + I
		H = H + I
		ai = ak
		goto I
	}
	goto G
r:
	m.StepsLeft = b
	return K
}
func Fn4360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aD, aE, aF, aG, aH, p, aI, aJ, aK, aL, q, U, V, C, aM int32
	var aN, aO, aP, aQ, aR, aS, i, aT, aU, W, aV, r, c, aW, s, aX int32
	var X, f, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8, D, Y int32
	var Z, aa, ab, ac, a9, ba, bb, bc, bd, be, bf, ad, bg, ae, af, bh int32
	var bi, j, ag, k, l, bj, bk, ah, ai, bl, bm, E, aj, bn, F, G int32
	var H, bo, bp, ak, bq, al, I, J, br, am, bs, bt, bu, bv, bw, bx int32
	var by, bz, an, bA, ao, bB, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK int32
	var ap, bL, bM, t, u, bN, bO, aq, bP, K, bQ, bR, ar, L, bS, as int32
	var bT, e, bU, at, au, bV, av, N, O, n, P, bW, Q, bX, bY, bZ int32
	var b0, b1, aw, b2, b3, d, ax, b4, b5, b6, b7, b8, b9, ca, ay, cb int32
	var v, az, cc, cd, R, S, ce, aA, cf, cg, aB, w, ch, ci, cj, ck int32
	var cl, cm, cn, aC, co, cp, cq, x, cr, T, cs, ct, cu, cv, y, z int32
	var A, cw, cx, cy, cz, cA, cB, B, cC, cD, cE int32
	_ = bs
	o = 0
	aD = m.G1
	if aD == 2 {
		goto k
	}
	q = l0
	U = o
	V = o
	C = o
l:
	aM = m.G1
	if aM == 2 {
		goto m
	}
	i = o
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	r = U
	c = V
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	s = r
r:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(i == X) != 0 {
		goto s
	}
t:
	ap = s
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	t = ap
	u = C
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	K = t
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	n = K
	P = u
A:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	T = P
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aI
	U = aL
	V = aJ
	C = aK
	goto l
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = A
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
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
	i = aS
	goto n
o:
	aU = m.G0
	W = aU - 32
	m.G0 = W
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
	r = aV
	c = W
	goto p
q:
	if r != 0 {
		ap = r
		goto u
	}
	s = c + 24
	goto r
s:
	f = 0
	aY = m.G1
	if aY == 2 {
		goto I
	}
	D = s
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
J:
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	ad = f
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	j = Y
	ag = Z
	k = ab
	l = ac
N:
	bj = m.G1
	if bj == 0 {
		goto O
	}
	F = j
	G = ag
	H = l
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	I = G
	J = aa
R:
	br = m.G1
	am = 0
	if base.B2i32(br == am)|base.B2i32(ad == am) != 0 {
		goto S
	}
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
g:
	by = m.G1
	if by == 0 {
		goto V
	}
b:
	bz = m.G1
	if bz == 0 {
		goto W
	}
h:
	bK = m.G1
	if bK == 1 {
		y = s
		z = C
		A = 0
		goto a
	}
	goto t
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = a3
	Y = a4
	Z = a5
	aa = a8
	ab = a6
	ac = a7
	goto J
X:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	goto h
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ad = bf
	goto L
M:
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	af = ae + 32
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	j = bi
	ag = af
	k = ae
	l = bh
	goto N
O:
	if j == 0 {
		goto Y
	}
	if j != l {
		E = j
		goto d
	}
	goto b
d:
	aj = k + 45
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	F = E
	G = base.B2i32(bn != 1)
	H = aj
	goto P
Z:
	ai = ah + 12
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if l == bl {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	E = bm
	goto d
Y:
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if ah != 0 {
		goto Z
	}
	if l != 0 {
		E = 0
		goto d
	}
	goto b
Q:
	if G != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = bp + 28
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(bq+24)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52]))) = 0
	I = al + 88
	J = ak
	goto R
S:
	m.StepsLeft = b - 1
	bs = Fn5860(m, I)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto X
	}
	goto T
U:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+24)))
	m.StepsLeft = b - 1
	Fn4418(m, bw+80)
	a = m.M
	b = m.StepsLeft
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bx != 0 {
		goto aa
	}
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(k+32))) = F
	goto b
W:
	an = k + 36
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bA + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	goto h
v:
	bM = *(*int32)(unsafe.Add(a, _consts[76]))
	t = bM
	u = c + 28
	goto w
x:
	m.StepsLeft = b - 1
	bO = Fn3944(m, t, q, u)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bP = m.G1
	if bP == aq {
		y = t
		z = u
		A = aq
		goto a
	}
	K = bO
	goto y
z:
	bR = *(*int32)(unsafe.Add(a, _consts[51]))
	if bR == 0 {
		goto ab
	}
ac:
	if K != 0 {
		goto ad
	}
ae:
	N = 0
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return N
ab:
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	L = ar + 36
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	as = bS - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	*(*int32)(unsafe.Add(a, uint32(c+24))) = as
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if bT == 0 {
		goto af
	}
ag:
	goto ac
af:
	*(*int32)(unsafe.Add(a, uint32(ar+32))) = 0
	goto ag
e:
	n = e
	P = O
	goto A
ad:
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e&255 == 14 {
		goto ah
	}
	bU = base.B2i32(e == 0)
	if e == 0 {
		O = bU
		goto e
	}
	at = e & 3
	if at != 0 {
		O = at
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = base.B2i32(au&31 != 20)
	if au&31 != 20 {
		O = bV
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if av&-15 != 0 {
		N = av
		goto i
	}
	goto ae
ah:
	N = int32(uint32(e) >> 8)
	goto i
B:
	Q = 0
	bX = m.G1
	if bX == 2 {
		goto ai
	}
	d = n
	ax = Q
aj:
	b4 = m.G1
	if b4 == 2 {
		goto ak
	}
	ay = Q
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	v = ax
	az = Q
an:
	cc = m.G1
	if cc == 0 {
		goto ao
	}
	S = v
ap:
	ce = m.G1
	aA = 0
	if base.B2i32(ce == aA)|base.B2i32(ay == aA) != 0 {
		goto aq
	}
	aB = S
ar:
	w = aB
f:
	ch = m.G1
	if ch == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cr = m.G1
	if cr == 1 {
		y = n
		z = P
		A = 2
		goto a
	}
	T = x
	goto C
ai:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d = b2
	ax = b3
	goto aj
at:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = d
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = S
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	x = 0
	goto c
ak:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ay = ca
	goto al
am:
	if d == 2 {
		goto au
	}
	if d&1 != 0 {
		goto av
	}
	v = 16823582
	az = base.B2i32(d&254 == 14)
	goto an
au:
	x = 16824280
	goto c
av:
	x = 16811085
	goto c
ao:
	if az != 0 {
		w = v
		goto f
	}
	if d == 0 {
		goto j
	}
	if d&2 != 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if cd&31 == 20 {
		w = v
		goto f
	}
j:
	if d == 6 {
		goto aw
	}
	R = 16839630
ax:
	switch d {
	case 0, 6:
		w = R
		goto f
	default:
	}
	S = R
	goto ap
aw:
	R = 16834881
	goto ax
aq:
	m.StepsLeft = b - 1
	cf = Fn4778(m, d)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto at
	}
	aB = cf
	goto ar
as:
	x = w
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto E
F:
	m.StepsLeft = b - 1
	Fn1035(m, 16844948, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		y = n
		z = T
		A = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4406(m *base.Module) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aG, aH, aI, aJ, aK, N, aL, aM, O, P, aN, aO, aP, aQ, aR int32
	var aS, aT, t, aU, aV, u, h, c, aW, Q, v, aX, aY, aZ, a0, a1 int32
	var i, a2, a3, a4, a5, w, d, R, S, a6, a7, a8, a9, ba, bb, bc int32
	var T, bd, be, x, bf, j, y, k, bg, U, bh, bi, z, bj, V, W int32
	var bk, bl, bm, bn, bo, bp, l, bq, br, bs, X, bt, A, bu, B, bv int32
	var C, bw, bx, by, bz, bA, bB, bC, bD, n, bE, bF, bG, bH, bI, bJ int32
	var bK, D, bL, Y, E, bM, bN, bO, bP, bQ, o, bR, bS, bT, bU, F int32
	var e, Z, aa, bV, bW, bX, bY, bZ, b0, b1, ab, b2, b3, G, b4, p int32
	var H, q, b5, ac, b6, b7, I, b8, ad, ae, b9, ca, cb, cc, cd, ce int32
	var r, cf, cg, ch, af, ci, J, cj, ag, ck, ah, cl, cm, ai, aj, cn int32
	var co, cp, cq, cr, ak, cs, ct, cu, cv, cw, al, cx, cy, am, an, cz int32
	var cA, cB, cC, cD, cE, ao, cF, cG, cH int32
	var ap, aq, ar, cI, as, at, au, cJ, K, s, av, f, aw, L, ax, ay int64
	var az, aA, cK, aB, cL, aC, aD, aE, aF int64
	g = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	O = g
	P = g
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	t = g
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	h = O
	c = P
l:
	aW = m.G1
	Q = 0
	if base.B2i32(aW == Q)|base.B2i32(t == Q) != 0 {
		goto m
	}
	A = h
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	B = base.B2i32(A == 0)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	C = B
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
a:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	aM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = aM
	P = aL
	goto h
b:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = an
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	m.StepsLeft = b
	return 0
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = aT
	goto j
k:
	aV = m.G0
	u = aV - 32
	m.G0 = u
	h = u + 16
	c = u
	goto l
m:
	v = 0
	aX = m.G1
	if aX == 2 {
		goto u
	}
	w = 17809328
	d = h
	R = v
	S = v
v:
	a6 = m.G1
	if a6 == 2 {
		goto w
	}
	T = v
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	j = w
	y = R
	k = S
z:
	bg = m.G1
	U = 0
	if base.B2i32(bg == U)|base.B2i32(T == U) != 0 {
		goto A
	}
	z = j
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		am = h
		an = 0
		goto b
	}
	A = X
	goto n
u:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = a2
	d = a3
	R = a5
	S = a4
	goto v
D:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	X = 0
	goto c
w:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	T = bc
	goto x
y:
	be = m.G0
	x = be - 16
	m.G0 = x
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	j = bf
	y = x + 8
	k = x
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn5906(m, j, 1, y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto D
	}
	z = bh
	goto B
C:
	if z != 0 {
		goto E
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	ap = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aq = 1000000000
	ar = base.I64_div_u_s(ap, aq)
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	cI = ap - ar*aq
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(cI)
	W = V
F:
	m.G0 = k + 16
	X = W
	goto c
E:
	*(*int32)(unsafe.Add(a, _consts[50])) = z
	W = -1
	goto F
o:
	B = A
	goto p
q:
	if B != 0 {
		goto a
	}
	C = c + 16
	goto r
s:
	bx = m.G1
	if bx == 2 {
		goto G
	}
	n = C
H:
	bE = m.G1
	if bE == 2 {
		goto I
	}
	D = g
J:
	bL = m.G1
	Y = 0
	if base.B2i32(bL == Y)|base.B2i32(D == Y) != 0 {
		goto K
	}
	J = n
L:
	cj = m.G1
	ag = 0
	if base.B2i32(cj == ag)&base.B2i32(J != -1) == ag {
		goto M
	}
d:
	al = 1
	cx = m.G1
	if cx == al {
		am = C
		an = al
		goto b
	}
	goto a
G:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	n = bD
	goto H
e:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aj
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + ak
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ai
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + ak
	goto d
I:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	D = bK
	goto J
K:
	E = 0
	bM = m.G1
	if bM == 2 {
		goto N
	}
	F = 17809332
	e = n
	Z = E
	aa = E
O:
	bV = m.G1
	if bV == 2 {
		goto P
	}
	ab = E
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	p = F
	H = Z
	q = aa
S:
	b5 = m.G1
	ac = 0
	if base.B2i32(b5 == ac)|base.B2i32(ab == ac) != 0 {
		goto T
	}
	I = p
U:
	b8 = m.G1
	if b8 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		ai = n
		aj = 0
		goto e
	}
	J = af
	goto L
N:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = bR
	e = bS
	Z = bU
	aa = bT
	goto O
W:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	af = 0
	goto f
P:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ab = b1
	goto Q
R:
	b3 = m.G0
	G = b3 - 16
	m.G0 = G
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	p = b4
	H = G + 8
	q = G
	goto S
T:
	m.StepsLeft = b - 1
	b6 = Fn5906(m, p, 1, H)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto W
	}
	I = b6
	goto U
V:
	if I != 0 {
		goto X
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	as = *(*int64)(unsafe.Add(a, uint32(q)+8))
	at = 1000000000
	au = base.I64_div_u_s(as, at)
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	cJ = as - au*at
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(cJ)
	ae = ad
Y:
	m.G0 = q + 16
	af = ae
	goto f
X:
	*(*int32)(unsafe.Add(a, _consts[50])) = I
	ae = -1
	goto Y
M:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(D == 1) != 0 {
		goto Z
	}
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
	goto d
Z:
	m.StepsLeft = b - 1
	Fn1113(m)
	a = m.M
	b = m.StepsLeft
	ah = 1
	cl = m.G1
	if cl == ah {
		ai = J
		aj = ah
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	s = 0
	av = 1000000000
	f = 32
	aw = int64(uint64(K) >> (uint(f) % 64))
	L = 4294967295
	ax = K & L
	ay = av * ax
	az = int64(uint64(ay)>>(uint(f)%64)) + av*aw
	aA = ax*s + az&L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K*s + s + s*aw + int64(uint64(az)>>(uint(f)%64)) + int64(uint64(aA)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay&L | aA<<(uint(f)%64)
	cK = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	cL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 32
	aC = cK + aB
	aD = -1
	if uint64(aC) < uint64(aB) {
		goto ac
	}
	aE = aC
ad:
	if cL != 0 {
		goto ae
	}
	aF = aE
af:
	m.StepsLeft = b
	return aF
ac:
	aE = aD
	goto ad
ae:
	aF = aD
	goto af
}
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, j, R, S, T, g, k, l, U, V, W int32
	var X, Y, Z, aa, ab, y, ac, ad, ae, af, ag, c, ah, ai, aj, ak int32
	var al, am, h, z, n, o, p, q, an, e, ao, ap, aq, ar, as, at int32
	var au, r, av, A, aw, ax, i, ay, B, s, t, az, C, aA, u, aB int32
	var D, v, aC, aD, E, w, aE, F, G, H, I, aF, aG, aH, aI, aJ int32
	var aK, d, aL, aM, aN, J, aO, K, aP, aQ, aR, aS, aT, aU, aV, x int32
	var aW, aX, aY int32
	f = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	g = l0
	k = l1
	l = l2
e:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto f
	}
	y = 0
g:
	if base.B2i32(U == 0)|base.B2i32(y == 0) != 0 {
		goto h
	}
	K = g
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = R
	k = S
	l = T
	goto e
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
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
	y = ab
	goto g
h:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	h = l
	z = f
	n = f
	o = f
	p = g
	q = k
m:
	an = m.G1
	if an != 0 {
		goto n
	}
	e = 2
o:
	ao = m.G1
	if ao == 2 {
		goto p
	}
	r = f
q:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(r == A) != 0 {
		goto r
	}
	i = n
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	s = h
	t = o
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	u = s
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	E = e
y:
	w = E
a:
	aE = m.G1
	if aE == 0 {
		J = w
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	K = J
	goto i
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = am
	z = ai
	n = aj
	o = ak
	p = ah
	q = al
	goto m
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	J = 0
	goto b
n:
	e = z
	goto o
p:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	r = au
	goto q
r:
	m.StepsLeft = b - 1
	aw = Fn1043(m, h, 17212264)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		F = h
		G = n
		H = o
		I = 0
		goto c
	}
	i = aw
	goto s
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+52))))
	s = B
	t = B & 8
	goto u
v:
	if t != 0 {
		w = e
		goto a
	}
	C = 3
	if s&C == C {
		w = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i+24)))
	u = aA
	goto w
x:
	D = 0
	v = 1
	m.StepsLeft = b - 1
	aC = Fn5317(m, u, p, q, D, D, v)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == v {
		F = u
		G = i
		H = t
		I = v
		goto c
	}
	E = aC
	goto y
j:
	m.StepsLeft = b
	return K
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, j, R, S, T, g, k, l, U, V, W int32
	var X, Y, Z, aa, ab, y, ac, ad, ae, af, ag, c, ah, ai, aj, ak int32
	var al, am, h, z, n, o, p, q, an, e, ao, ap, aq, ar, as, at int32
	var au, r, av, A, aw, ax, i, ay, B, s, t, az, C, aA, u, aB int32
	var v, aC, D, aD, E, w, aE, F, G, H, I, aF, aG, aH, aI, aJ int32
	var aK, d, aL, aM, aN, J, aO, K, aP, aQ, aR, aS, aT, aU, aV, x int32
	var aW, aX, aY int32
	f = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	g = l0
	k = l1
	l = l2
e:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto f
	}
	y = 0
g:
	if base.B2i32(U == 0)|base.B2i32(y == 0) != 0 {
		goto h
	}
	K = g
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = R
	k = S
	l = T
	goto e
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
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
	y = ab
	goto g
h:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	h = l
	z = f
	n = f
	o = f
	p = g
	q = k
m:
	an = m.G1
	if an != 0 {
		goto n
	}
	e = 2
o:
	ao = m.G1
	if ao == 2 {
		goto p
	}
	r = f
q:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(r == A) != 0 {
		goto r
	}
	i = n
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	s = h
	t = o
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	u = s
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	E = e
y:
	w = E
a:
	aE = m.G1
	if aE == 0 {
		J = w
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	K = J
	goto i
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = am
	z = ai
	n = aj
	o = ak
	p = ah
	q = al
	goto m
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	J = 0
	goto b
n:
	e = z
	goto o
p:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	r = au
	goto q
r:
	m.StepsLeft = b - 1
	aw = Fn1043(m, h, 17212264)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		F = h
		G = n
		H = o
		I = 0
		goto c
	}
	i = aw
	goto s
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+52))))
	s = B
	t = B & 8
	goto u
v:
	if t != 0 {
		w = e
		goto a
	}
	C = 3
	if s&C == C {
		w = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i+24)))
	u = aA
	goto w
x:
	v = 0
	m.StepsLeft = b - 1
	aC = Fn5317(m, u, p, q, v, v, v)
	a = m.M
	b = m.StepsLeft
	D = 1
	aD = m.G1
	if aD == D {
		F = u
		G = i
		H = t
		I = D
		goto c
	}
	E = aC
	goto y
j:
	m.StepsLeft = b
	return K
}
func Fn4507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, g, T, U, V, W, X, d, s, y, t int32
	var z, Y, Z, aa, ab, ac, ad, ae, f, af, A, B, u, h, ag, C int32
	var ah, ai, c, aj, ak, D, al, q, am, e, an, i, ao, ap, E, aq int32
	var ar, F, as, at, v, au, G, av, aw, ax, ay, az, aA, aB, H, aC int32
	var aD, aE, aF, aG, aH, aI, I, aJ, aK, w, aL, J, K, aM, aN, aO int32
	var aP, aQ, aR, aS, L, aT, aU, aV, aW, aX, aY, aZ, r, a0, a1, x int32
	var a2, a3, a4, j, k, l, n, a5, a6, a7, a8, a9, ba, o, bb, bc int32
	var bd int32
	var N, be int64
	_ = ap
	p = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	d = l0
	s = l1
	y = p
	t = p
	z = p
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	f = p
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	u = y
	h = z
h:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(f == C) != 0 {
		goto i
	}
	c = u
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	q = t
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = q
n:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	v = i
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	r = v
b:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	x = d
y:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 4) != 0 {
		goto z
	}
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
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
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = T
	s = X
	y = U
	t = V
	z = W
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = n
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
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
	A = m.G0
	B = A - 16
	m.G0 = B
	u = A
	h = B
	goto h
i:
	m.StepsLeft = b - 1
	ah = Fn1043(m, d, 17208756)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		j = d
		k = u
		l = t
		n = 0
		goto a
	}
	c = ah
	goto j
k:
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	N = *(*int64)(unsafe.Add(a, uint32(ak+152)))
	D = c + 8
	be = *(*int64)(unsafe.Add(a, uint32(D)))
	if N != be {
		goto C
	}
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	q = al & 2
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(D))) = N
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	goto D
m:
	if q != 0 {
		v = q
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if e == 0 {
		r = e
		goto b
	}
	if e&3 != 0 {
		r = e
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an&31 != 7 {
		r = e
		goto b
	}
	i = e
	goto n
o:
	m.StepsLeft = b - 1
	ap = Fn183(m, i, s)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		j = d
		k = c
		l = i
		n = E
		goto a
	}
	goto p
q:
	F = 1
	m.StepsLeft = b - 1
	Fn4404(m, c, F)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == F {
		j = d
		k = c
		l = i
		n = 2
		goto a
	}
	goto r
s:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
u:
	G = 0
	av = m.G1
	if av == 2 {
		goto E
	}
	H = G
F:
	aC = m.G1
	if aC == 2 {
		goto G
	}
	I = G
H:
	aJ = m.G1
	if aJ == 0 {
		goto I
	}
	w = H
J:
	aL = m.G1
	J = 0
	if base.B2i32(aL == J)|base.B2i32(I == J) != 0 {
		goto K
	}
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
N:
	aY = m.G1
	if aY == 1 {
		j = d
		k = c
		l = v
		n = 3
		goto a
	}
	goto v
E:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = aB
	goto F
O:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = K
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + L
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = w
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + L
	goto N
G:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	I = aI
	goto H
I:
	aK = *(*int32)(unsafe.Add(a, _consts[77]))
	w = aK
	goto J
K:
	K = 0
	m.StepsLeft = b - 1
	Fn1016(m, w, 16857893, K)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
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
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	a1 = *(*int32)(unsafe.Add(a, _consts[14]))
	x = a1
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16855760, h)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = x
		k = c
		l = r
		n = 4
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4510(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, al, am, an, ao, ap, o, aq, ar, as, at, f, L, v, N, au int32
	var av, aw, ax, ay, az, aA, p, aB, O, P, w, g, aC, Q, aD, aE int32
	var d, aF, aG, R, S, e, h, aH, i, aI, x, q, j, y, aJ, T int32
	var U, aK, z, aL, aM, aN, aO, aP, A, aQ, aR, aS, k, V, W, aT int32
	var aU, aV, aW, aX, aY, aZ, B, a0, a1, a2, r, C, a3, X, a4, a5 int32
	var c, a6, a7, a8, Y, a9, ba, Z, aa, D, ab, bb, ac, ad, ae, af int32
	var bc, bd, be, bf, bg, bh, E, bi, bj, bk, ag, ah, bl, ai, aj, F int32
	var bm, l, s, t, bn, bo, G, bp, bq, br, H, I, J, K, bs, bt int32
	var bu, bv, bw, bx, u, by, bz, bA int32
	var ak, bB int64
	n = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	f = l0
	L = n
	v = n
	N = n
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	p = n
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	w = L
	g = N
j:
	aC = m.G1
	Q = 0
	if base.B2i32(aC == Q)|base.B2i32(p == Q) != 0 {
		goto k
	}
	d = w
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	e = d
	h = v
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	q = f
	j = e
	y = h
p:
	aJ = m.G1
	if aJ|q == 0 {
		goto q
	}
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
	ai = j
s:
	aj = q
	F = ai
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	l = aj
	s = F
	t = y
a:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	G = l
w:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	br = m.G1
	if br == 0 {
		goto z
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
	o = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = aq
	L = at
	v = ar
	N = as
	goto f
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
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
	p = aA
	goto h
i:
	O = m.G0
	P = O - 16
	m.G0 = P
	w = O
	g = P
	goto j
k:
	m.StepsLeft = b - 1
	aD = Fn1043(m, f, 17208756)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = f
		I = w
		J = v
		K = 0
		goto b
	}
	d = aD
	goto l
m:
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = *(*int64)(unsafe.Add(a, uint32(aG+152)))
	R = d + 8
	bB = *(*int64)(unsafe.Add(a, uint32(R)))
	if ak != bB {
		goto A
	}
B:
	S = *(*int32)(unsafe.Add(a, uint32(d+16)))
	e = S
	h = base.B2i32(S == 0)
	goto n
A:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto B
o:
	if h != 0 {
		l = f
		s = e
		t = h
		goto a
	}
	if e&3 != 0 {
		l = f
		s = e
		t = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&31 != 7 {
		l = f
		s = e
		t = i
		goto a
	}
	if i&8192 != 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aI
D:
	q = base.B2i32(x+1073741824 < 0)
	j = x
	y = i
	goto p
C:
	x = int32(uint32(i)>>15) & 127
	goto D
q:
	T = 1
	U = j << (uint(T) % 32)
	aj = U
	F = U | T
	goto t
r:
	z = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	k = j
	V = z
	W = z
F:
	aT = m.G1
	if aT == 2 {
		goto G
	}
	B = z
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	r = V
	C = W
J:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(B == X) != 0 {
		goto K
	}
	c = r
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
N:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bl = m.G1
	if bl == ah {
		H = q
		I = j
		J = y
		K = ah
		goto b
	}
	ai = ag
	goto s
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = aQ
	V = aS
	W = aR
	goto F
d:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = af
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	ag = 0
	goto c
G:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	B = aZ
	goto H
I:
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	r = a2
	C = a1
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn1440(m, r, C, 10, 20)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ae = r
		af = 0
		goto d
	}
	c = a4
	goto L
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a7&-253953 | 57344
	goto N
O:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		ae = c
		af = Y
		goto d
	}
	goto P
Q:
	Z = k >> 31
	aa = Z ^ k - Z
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&16384 != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	ac = D
	ad = 1
S:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ad
	if k < 0 {
		goto T
	}
U:
	ag = c
	goto c
R:
	ab = D&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = ab
	ad = aa
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac & -8193
	goto U
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return F
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bo = *(*int32)(unsafe.Add(a, _consts[14]))
	G = bo
	goto w
x:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16855760, g)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		H = G
		I = s
		J = t
		K = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4519(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, I, J, K, L, N, g, O, P, Q, R, S, e, y, t, z int32
	var u, T, U, V, W, X, Y, Z, h, aa, A, B, v, i, ab, C int32
	var ac, ad, b, ae, af, D, w, E, d, j, ag, ah, ai, l, aj, F int32
	var ak, al, n, am, an, ao, G, ap, x, aq, ar, as, o, p, q, r int32
	var s, at, au, av, aw, ax, ay, k, az, aA, aB int32
	var H, aC int64
	f = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	e = l0
	y = f
	t = f
	z = f
	u = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	h = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	v = y
	i = z
h:
	ab = m.G1
	C = 0
	if base.B2i32(ab == C)|base.B2i32(h == C) != 0 {
		goto i
	}
	b = t
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	d = v
	j = u
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	l = e
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	n = l
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	G = d
t:
	ap = m.G1
	if ap != 0 {
		goto u
	}
	x = b + 28
v:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = O
	y = R
	t = S
	z = P
	u = Q
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	h = Z
	goto f
g:
	A = m.G0
	B = A - 16
	m.G0 = B
	v = A
	i = B
	goto h
i:
	m.StepsLeft = c - 1
	ac = Fn1043(m, e, 17208792)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		o = e
		p = v
		q = t
		r = u
		s = 0
		goto a
	}
	b = ac
	goto j
k:
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	H = *(*int64)(unsafe.Add(a, uint32(af+152)))
	D = b + 8
	aC = *(*int64)(unsafe.Add(a, uint32(D)))
	if H != aC {
		goto z
	}
A:
	E = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = E
	j = base.B2i32(E == 0)
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b
	*(*int64)(unsafe.Add(a, uint32(D))) = H
	w = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+32))) = w
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b
	*(*int32)(unsafe.Add(a, uint32(w))) = w
	goto A
m:
	if j != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&31 == 7 {
		n = e
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	l = ai
	goto n
o:
	m.StepsLeft = c - 1
	Fn1016(m, l, 16855760, i)
	a = m.M
	c = m.StepsLeft
	F = 1
	ak = m.G1
	if ak == F {
		o = l
		p = d
		q = b
		r = j
		s = F
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = c - 1
	an = Fn224(m, d)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		o = n
		p = d
		q = b
		r = j
		s = 2
		goto a
	}
	G = an
	goto t
u:
	x = G
	goto v
w:
	m.StepsLeft = c - 1
	Fn4404(m, x, 2147483647)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		o = n
		p = x
		q = b
		r = j
		s = 3
		goto a
	}
	goto x
y:
	m.G0 = i + 16
	m.StepsLeft = c
	return n
}
func Fn4535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Z, aa, ab, ac, ad, j, ae, af, ag, ah, ai, aj, c, d, y int32
	var z, A, B, ak, al, am, an, ao, ap, aq, g, ar, N, C, as, at int32
	var au, av, aw, O, ax, ay, P, Q, az, aA, aB, aC, aD, aE, aF, D int32
	var aG, aH, aI, v, w, aJ, R, aK, aL, h, aM, E, aN, aO, S, aP int32
	var aQ, aR, T, U, V, aS, aT, aU, aV, aW, aX, W, aY, aZ, a0, X int32
	var a1, e, a2, a3, a4, a5, a6, x, f, i, a7, a8, Y, a9, F, ba int32
	var bb, bc, bd, u, be, bf, bg, G, bh, bi, bj, H, bk, I, bl, bm int32
	var J, K, bn, bo, L, bp, bq, br, bs, k, l, n, o, p, q, r int32
	var bt, bu, bv, bw, bx, by, s, bz, bA, bB int32
	_, _ = aO, bq
	t = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	c = l0
	d = l1
	y = t
	z = t
	A = t
	B = t
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	g = t
h:
	ar = m.G1
	N = 0
	if base.B2i32(ar == N)|base.B2i32(g == N) != 0 {
		goto i
	}
	e = y
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	x = z
	f = A
	i = B
l:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
	F = x
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto o
	}
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	u = F
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 3) != 0 {
		goto s
	}
	G = e
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 4) != 0 {
		goto u
	}
	H = d
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	J = c
	K = G
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	L = J
z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 5) != 0 {
		goto A
	}
b:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = ae
	d = aj
	y = af
	z = ag
	A = ah
	B = ai
	goto f
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = r
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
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
	g = aq
	goto h
i:
	C = 0
	as = m.G1
	if as == 2 {
		goto C
	}
	P = C
	Q = C
D:
	az = m.G1
	if az == 2 {
		goto E
	}
	D = C
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	v = P
	w = Q
H:
	aJ = m.G1
	R = 0
	if base.B2i32(aJ == R)|base.B2i32(D == R) != 0 {
		goto I
	}
	h = v
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	E = w
L:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(D == 1) != 0 {
		goto M
	}
N:
	aQ = m.G1
	if aQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		k = c
		l = d
		n = y
		o = z
		p = A
		q = B
		r = 0
		goto a
	}
	e = X
	goto j
C:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = ax
	Q = ay
	goto D
d:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = V
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	X = 0
	goto c
E:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	D = aF
	goto F
G:
	aH = *(*int32)(unsafe.Add(a, _consts[78]))
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	v = aI
	w = aH
	goto H
I:
	m.StepsLeft = b - 1
	aK = Fn1440(m, v, w, 8, 48)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		T = v
		U = w
		V = 0
		goto d
	}
	h = aK
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 2
	E = h + 12
	goto L
M:
	m.StepsLeft = b - 1
	aO = Fn3934(m, E, 17111232, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	aP = m.G1
	if aP == S {
		T = h
		U = E
		V = S
		goto d
	}
	goto N
O:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR | 32768
	X = h
	goto c
k:
	a3 = *(*int32)(unsafe.Add(a, _consts[79]))
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	a6 = *(*int32)(unsafe.Add(a, _consts[80]))
	x = a6
	f = a5
	i = a3
	goto l
m:
	m.StepsLeft = b - 1
	a8 = Fn1661(m, e, x, i)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		k = c
		l = d
		n = e
		o = x
		p = f
		q = i
		r = Y
		goto a
	}
	F = a8
	goto n
o:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		k = c
		l = d
		n = e
		o = F
		p = f
		q = i
		r = 2
		goto a
	}
	goto p
q:
	bd = *(*int32)(unsafe.Add(a, uint32(f+76)))
	u = bd
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn183(m, u, e)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		k = c
		l = d
		n = e
		o = u
		p = f
		q = i
		r = 3
		goto a
	}
	G = bf
	goto t
u:
	m.StepsLeft = b - 1
	bi = Fn1161(m, c, d, 2644, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		k = c
		l = d
		n = G
		o = u
		p = f
		q = i
		r = 4
		goto a
	}
	H = bi
	goto v
w:
	I = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bl = *(*int32)(unsafe.Add(a, uint32(I+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = base.B2i32(bl&(bm^-1) == 0)
	K = I
	goto x
y:
	if J != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K+28)))
	L = bo
	goto z
A:
	m.StepsLeft = b - 1
	bq = Fn4380(m, L, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		k = L
		l = H
		n = K
		o = u
		p = f
		q = i
		r = 5
		goto a
	}
	goto b
B:
	m.StepsLeft = b
	return H
}
func Fn4609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, c, G, A, B int32
	var H, ag, ah, ai, aj, ak, al, am, g, an, I, J, C, l, ao, K int32
	var ap, aq, e, ar, L, h, v, as, i, at, d, au, av, aw, N, ax int32
	var D, ay, w, az, aA, aB, E, aC, x, aD, aE, aF, O, y, z, aG int32
	var aH, f, P, Q, aI, aJ, R, n, S, o, T, U, V, F, aK, aL int32
	var aM, p, q, r, s, t, aN, aO, aP, aQ, aR, aS, u, aT, aU, aV int32
	j = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	G = j
	A = j
	B = j
	H = j
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	g = j
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	C = G
	l = H
j:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(g == K) != 0 {
		goto k
	}
	e = B
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	h = C
	v = A
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	i = v
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	d = h
r:
	au = m.G1
	if au == 0 {
		goto s
	}
t:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	D = c
v:
	ay = m.G1
	if ay == 0 {
		y = D
		z = d
		goto c
	}
	w = D
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	E = w
y:
	aC = m.G1
	if aC == 0 {
		y = E
		z = d
		goto c
	}
	x = E
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	O = x
B:
	y = O
	z = d
c:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	f = y
	P = z
	Q = i
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	F = P
F:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 4) != 0 {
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
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = ab
	G = ac
	A = ad
	B = af
	H = ae
	goto f
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = t
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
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
	g = am
	goto h
i:
	I = m.G0
	J = I - 16
	m.G0 = J
	C = I
	l = J
	goto j
k:
	m.StepsLeft = b - 1
	ap = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		p = c
		q = C
		r = A
		s = B
		t = 0
		goto a
	}
	e = ap
	goto l
m:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e+28))))
	h = L
	v = base.B2i32(L&14336 == 6144)
	goto n
o:
	if v != 0 {
		f = c
		P = h
		Q = v
		goto D
	}
	i = h & 16384
	goto p
q:
	if i != 0 {
		y = c
		z = h
		goto c
	}
	d = int32(uint32(h)>>11)&7 - 1
	goto r
s:
	switch d {
	case 0:
	case 1:
		w = c
		goto w
	default:
		x = c
		goto z
	}
	goto t
u:
	m.StepsLeft = b - 1
	aw = Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	ax = m.G1
	if ax == N {
		p = c
		q = d
		r = i
		s = e
		t = N
		goto a
	}
	D = aw
	goto v
x:
	m.StepsLeft = b - 1
	aA = Fn4578(m, w)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = w
		q = d
		r = i
		s = e
		t = 2
		goto a
	}
	E = aA
	goto y
A:
	m.StepsLeft = b - 1
	aE = Fn4579(m, x)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		p = x
		q = d
		r = i
		s = e
		t = 3
		goto a
	}
	O = aE
	goto B
C:
	aH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.G0 = l + 16
	m.StepsLeft = b
	return aH
E:
	aJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	n = f + 4
b:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != 0 {
		goto J
	}
K:
	V = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	F = aJ
	goto F
d:
	switch f {
	case 0:
		n = 17863916
		goto b
	default:
	case 2:
		goto M
	case 6:
		goto N
	}
	if f&1 != 0 {
		goto O
	}
	R = 17865128
P:
	n = R
	goto b
N:
	n = 17863912
	goto b
M:
	n = 17863908
	goto b
O:
	R = 17863836
	goto P
J:
	o = S
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(o&3 == 0)&base.B2i32(T&8223 == 8194) != 0 {
		goto R
	}
	if T&31 != 28 {
		V = o
		goto L
	}
R:
	U = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if U != 0 {
		o = U
		goto Q
	}
	goto K
G:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16922462, l)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		p = f
		q = F
		r = Q
		s = e
		t = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aX, aY, aZ, a0, a1, j, a2, a3, a4, a5, a6, a7, c, E, am int32
	var R, v, w, a8, a9, ba, bb, bc, bd, be, f, bf, bg, an, g, bh int32
	var ao, F, bi, bj, bk, bl, bm, G, bn, bo, bp, bq, h, ap, aq, ar int32
	var br, bs, bt, bu, bv, bw, bx, as, by, bz, S, at, x, bA, bB, T int32
	var H, U, V, bC, au, bD, bE, I, bF, av, bG, bH, W, bI, bJ, bK int32
	var bL, bM, bN, J, bO, bP, bQ, aw, bR, d, bS, bT, ax, bU, e, bV int32
	var bW, K, bX, bY, bZ, b0, b1, y, b2, b3, b4, b5, b6, X, L, ay int32
	var Y, az, b7, b8, b9, ca, cb, cc, cd, Z, ce, aA, aa, ab, ac, cf int32
	var aB, cg, ch, k, ci, aC, cj, ck, aD, ad, cl, aE, cm, cn, aF, aG int32
	var aH, co, cp, cq, cr, cs, ct, z, cu, cv, cw, aI, cx, ae, cy, aJ int32
	var cz, cA, cB, N, A, B, cC, O, cD, cE, cF, cG, cH, C, cI, cJ int32
	var cK, cL, cM, af, P, aK, ag, aL, cN, cO, cP, cQ, cR, cS, cT, ah int32
	var cU, aM, ai, aj, ak, cV, aN, cW, cX, l, cY, aO, cZ, c0, aP, al int32
	var c1, aQ, c2, c3, aR, aS, aT, c4, c5, c6, c7, c8, c9, D, da, db int32
	var dc, aU, dd, n, de, df, Q, dg, dh, di, aV, dj, dk, aW, dl, o int32
	var p, q, r, s, t, dm, dn, do, dp, dq, dr, u, ds, dt, du int32
	_ = dj
	i = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	c = l0
	E = i
	am = i
	R = i
	v = i
	w = i
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	f = i
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	g = am
o:
	bh = m.G1
	ao = 0
	if base.B2i32(bh == ao)|base.B2i32(f == ao) != 0 {
		goto p
	}
	d = R
q:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	e = E
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	ae = c
w:
	cy = m.G1
	if cy == 0 {
		aW = ae
		goto x
	}
	aJ = ae
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	N = aJ
	A = v
	B = w
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	n = N
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	Q = e
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	aW = n
x:
	dl = m.G1
	if dl == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a2
	E = a7
	am = a3
	R = a4
	v = a5
	w = a6
	goto k
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = t
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = be
	goto m
n:
	bg = m.G0
	an = bg - 32
	m.G0 = an
	g = an
	goto o
p:
	F = 0
	bi = m.G1
	if bi == 2 {
		goto K
	}
	h = c
	ap = F
	aq = F
	ar = F
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	as = F
N:
	by = m.G1
	if by == 0 {
		goto O
	}
	T = h
	H = ap
	U = aq
	V = ar
P:
	bC = m.G1
	au = 0
	if base.B2i32(bC == au)|base.B2i32(as == au) != 0 {
		goto Q
	}
	I = H
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		o = c
		p = E
		q = R
		r = v
		s = w
		t = 0
		goto a
	}
	d = aw
	goto q
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	h = bn
	ap = bo
	aq = bq
	ar = bp
	goto L
T:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(J))) = T
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = U
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	aw = 0
	goto c
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	as = bx
	goto N
O:
	bz = m.G0
	S = bz - 16
	m.G0 = S
	if h == 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	x = h + 4
b:
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	bB = Fn2805(m, bA)
	a = m.M
	b = m.StepsLeft
	T = 0
	H = bB
	U = S + 15
	V = S
	goto P
d:
	switch h {
	case 0:
		x = 17863916
		goto b
	default:
	case 2:
		goto U
	case 6:
		goto V
	}
	if h&1 != 0 {
		goto W
	}
	at = 17865128
X:
	x = at
	goto b
V:
	x = 17863912
	goto b
U:
	x = 17863908
	goto b
W:
	at = 17863836
	goto X
Q:
	m.StepsLeft = b - 1
	bD = Fn4764(m, H, U, 2766)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto T
	}
	I = bD
	goto R
S:
	if I == 2 {
		W = T
		goto e
	}
	av = I + 12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if bG&32 == 0 {
		W = av
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(av)))
	W = bH
e:
	m.G0 = V + 16
	aw = W
	goto c
r:
	m.StepsLeft = b - 1
	bT = Fn1043(m, c, 17211280)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bU = m.G1
	if bU == ax {
		o = c
		p = E
		q = d
		r = v
		s = w
		t = ax
		goto a
	}
	e = bT
	goto s
t:
	if e != 0 {
		aJ = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto u
v:
	K = 0
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	X = 16886250
	L = g
	ay = K
	Y = K
	az = K
Z:
	b7 = m.G1
	if b7 == 2 {
		goto aa
	}
	Z = K
ab:
	ce = m.G1
	if ce == 0 {
		goto ac
	}
	ab = ay
	ac = az
ad:
	cf = m.G1
	aB = 0
	if base.B2i32(cf == aB)|base.B2i32(Z == aB) != 0 {
		goto ae
	}
	k = ab
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	ad = Y
ah:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Z == 1) != 0 {
		goto ai
	}
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cx = m.G1
	if cx == 1 {
		o = c
		p = e
		q = d
		r = v
		s = w
		t = 2
		goto a
	}
	ae = aI
	goto w
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	X = b2
	L = b6
	ay = b3
	Y = b4
	az = b5
	goto Z
g:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ac
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aI = 0
	goto f
aa:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto ab
ac:
	aA = m.G0
	aa = aA - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = L
	ab = aA
	ac = aa
	goto ad
ae:
	m.StepsLeft = b - 1
	cg = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aF = ab
		aG = Y
		aH = 0
		goto g
	}
	k = cg
	goto af
ag:
	aC = k + 12
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cj&32 != 0 {
		goto al
	}
	aD = aC
am:
	ad = aD
	goto ah
al:
	ck = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = ck
	goto am
ai:
	m.StepsLeft = b - 1
	Fn3923(m, k, ad, X, L)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cm = m.G1
	if cm == aE {
		aF = k
		aG = ad
		aH = aE
		goto g
	}
	goto aj
ak:
	m.G0 = ac + 16
	aI = k
	goto f
z:
	cA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	N = g + 16
	A = cA
	B = cB
	goto A
B:
	O = 0
	cD = m.G1
	if cD == 2 {
		goto an
	}
	af = 16915847
	P = N
	aK = O
	ag = O
	aL = O
ao:
	cN = m.G1
	if cN == 2 {
		goto ap
	}
	ah = O
aq:
	cU = m.G1
	if cU == 0 {
		goto ar
	}
	aj = aK
	ak = aL
as:
	cV = m.G1
	aN = 0
	if base.B2i32(cV == aN)|base.B2i32(ah == aN) != 0 {
		goto at
	}
	l = aj
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	al = ag
aw:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		o = N
		p = e
		q = d
		r = A
		s = B
		t = 3
		goto a
	}
	n = aU
	goto C
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	af = cI
	P = cM
	aK = cJ
	ag = cK
	aL = cL
	goto ao
i:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aT
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = af
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ak
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	aU = 0
	goto h
ap:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ah = cT
	goto aq
ar:
	aM = m.G0
	ai = aM - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = P
	aj = aM
	ak = ai
	goto as
at:
	m.StepsLeft = b - 1
	cW = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aR = aj
		aS = ag
		aT = 0
		goto i
	}
	l = cW
	goto au
av:
	aO = l + 12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cZ&32 != 0 {
		goto aA
	}
	aP = aO
aB:
	al = aP
	goto aw
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = c0
	goto aB
ax:
	m.StepsLeft = b - 1
	Fn3923(m, l, al, af, P)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c2 = m.G1
	if c2 == aQ {
		aR = l
		aS = al
		aT = aQ
		goto i
	}
	goto ay
az:
	m.G0 = ak + 16
	aU = l
	goto h
D:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = df
	goto E
F:
	m.StepsLeft = b - 1
	Fn4692(m, B, A, Q, n)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		o = n
		p = Q
		q = d
		r = A
		s = B
		t = 4
		goto a
	}
	goto G
H:
	aV = 1
	m.StepsLeft = b - 1
	dj = Fn4020(m, n, 16886834, aV)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == aV {
		o = n
		p = Q
		q = d
		r = A
		s = B
		t = 5
		goto a
	}
	goto I
J:
	m.G0 = g + 32
	m.StepsLeft = b
	return aW
}
func Fn4724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, aC, aD, aE, aF, W, aG, aH, f, e, aI, aJ, aK, aL, aM, aN int32
	var aO, t, aP, X, aQ, aR, c, aS, aT, aU, Y, u, Z, aa, d, ab int32
	var v, w, x, g, ac, y, z, A, h, ad, i, j, ae, B, C, D int32
	var k, af, E, F, G, l, ag, n, o, aV, aW, ah, H, I, J, p int32
	var ai, K, L, N, q, aj, r, s, ak, O, aX, al, am, an, P, Q int32
	var ao, aY, aZ, ap, R, aq, ar, as, S, a0, at, a1, a2, T, au, U int32
	var a3, a4, a5, a6, av, aw, a7, V, a8, ax, a9, ba, ay, az, bb, bc int32
	var bd, be, bf, bg, aA, bh, bi, bj int32
	aB = m.G1
	if aB == 2 {
		goto g
	}
	f = l0
	e = l1
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	t = 0
j:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(t == X) != 0 {
		goto k
	}
	c = f
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	V = c
n:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = aG
	e = aH
	goto h
f:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = az
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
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
	t = aO
	goto j
k:
	m.StepsLeft = b - 1
	aQ = Fn1043(m, f, 17211280)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ay = f
		az = 0
		goto f
	}
	c = aQ
	goto l
m:
	if c == 0 {
		a7 = *(*int32)(unsafe.Add(a, _consts[14]))
		V = a7
		goto n
	}
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 != 12 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if 2 < uint32(aU-1) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if Y == 0 {
		goto b
	}
	u = Y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17211280 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u+24)))
	if Z != 0 {
		u = Z
		goto r
	}
b:
	aa = 0
t:
	if aa == 0 {
		goto u
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if d == 0 {
		goto a
	}
	ab = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	w = *(*int32)(unsafe.Add(a, uint32(c+ab)))
	if v != w {
		goto v
	}
w:
	ae = 12
	B = *(*int32)(unsafe.Add(a, uint32(d+ae)))
	C = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	if B != C {
		goto x
	}
y:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != aW {
		goto a
	}
	ah = 24
	H = *(*int32)(unsafe.Add(a, uint32(d+ah)))
	I = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	if H != I {
		goto z
	}
A:
	ak = 20
	O = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	aX = *(*int32)(unsafe.Add(a, uint32(d+ak)))
	if O != aX {
		goto a
	}
	al = 16
	am = *(*int32)(unsafe.Add(a, uint32(c+al)))
	an = *(*int32)(unsafe.Add(a, uint32(d+al)))
	if am != an {
		goto B
	}
C:
	as = 56
	S = *(*int32)(unsafe.Add(a, uint32(c+as)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d+as)))
	if S != a0 {
		goto a
	}
	if S <= 0 {
		goto D
	}
	at = 44
	a1 = *(*int32)(unsafe.Add(a, uint32(d+at)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+at)))
	T = a2
	au = S
	U = a1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a4 != a6 {
		goto a
	}
	av = 24
	aw = au - 1
	if aw != 0 {
		T = T + av
		au = aw
		U = U + av
		goto E
	}
	m.StepsLeft = b
	return 6
s:
	aa = 1
	goto t
u:
	m.StepsLeft = b
	return 2
a:
	m.StepsLeft = b
	return 0
v:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g == 0 {
		i = x
		j = g
		goto c
	}
	if x != g {
		i = x
		j = g
		goto c
	}
	ac = 1
	y = w + ac
	z = v + ac
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h == 0 {
		i = A
		j = h
		goto c
	}
	ad = 1
	if A == h {
		y = y + ad
		z = z + ad
		goto F
	}
	i = A
	j = h
c:
	if j-i != 0 {
		goto a
	}
	goto w
x:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if k == 0 {
		n = D
		o = k
		goto d
	}
	if D != k {
		n = D
		o = k
		goto d
	}
	af = 1
	E = C + af
	F = B + af
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l == 0 {
		n = G
		o = l
		goto d
	}
	ag = 1
	if G == l {
		E = E + ag
		F = F + ag
		goto G
	}
	n = G
	o = l
d:
	if o-n != 0 {
		goto a
	}
	goto y
z:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if p == 0 {
		r = J
		s = p
		goto e
	}
	if J != p {
		r = J
		s = p
		goto e
	}
	ai = 1
	K = I + ai
	L = H + ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if q == 0 {
		r = N
		s = q
		goto e
	}
	aj = 1
	if N == q {
		K = K + aj
		L = L + aj
		goto H
	}
	r = N
	s = q
e:
	if s-r != 0 {
		goto a
	}
	goto A
B:
	if O != 0 {
		goto I
	}
J:
	ar = 0
K:
	if ar != 0 {
		goto a
	}
	goto C
I:
	P = am
	Q = an
	ao = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ap = aY - aZ
	if ap != 0 {
		ar = ap
		goto K
	}
	R = 1
	aq = ao - R
	if aq != 0 {
		P = P + R
		Q = Q + R
		ao = aq
		goto L
	}
	goto J
D:
	m.StepsLeft = b
	return 6
o:
	m.StepsLeft = b - 1
	Fn1016(m, V, 16808850, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	a9 = m.G1
	if a9 == ax {
		ay = V
		az = ax
		goto f
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4796(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, g, aj, ak int32
	var F, al, G, a6, a7, a8, a9, ba, bb, bc, q, bd, be, H, bf, r int32
	var s, h, bg, am, bh, an, I, bi, bj, bk, bl, bm, J, bn, bo, bp int32
	var l, ao, ap, bq, br, bs, bt, bu, bv, bw, aq, bx, by, bz, K, L int32
	var bA, ar, bB, bC, as, bD, bE, bF, bG, bH, bI, bJ, N, bK, bL, bM int32
	var at, bN, O, bO, c, bP, bQ, t, bR, u, bS, au, v, bT, P, i int32
	var av, aw, ax, ay, Q, az, aA, aB, R, aC, aD, bU, n, S, aE, w int32
	var d, j, bV, x, o, bW, aF, bX, bY, bZ, b0, b1, y, b2, b3, b4 int32
	var b5, z, T, U, V, b6, b7, b8, b9, ca, cb, cc, W, cd, aG, aH int32
	var ce, cf, p, cg, ch, ci, aI, cj, X, ck, aJ, aK, cl, cm, cn, co int32
	var cp, cq, A, cr, cs, ct, aL, aM, cu, B, cv, cw, Y, Z, cx, C int32
	var cy, aN, D, aO, cz, aa, aP, E, ab, cA, cB, cC, aQ, cD, aR, ac int32
	var aS, aT, cE, aU, cF, ad, ae, af, ag, ah, ai, cG, cH, cI, cJ, cK int32
	var cL, k, cM, cN, cO int32
	e = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	g = l0
	aj = e
	ak = e
	F = e
	al = e
	G = e
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	q = e
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	r = aj
	s = ak
	h = al
m:
	bg = m.G1
	if s != 0 {
		goto n
	}
	am = 1
o:
	if am != 0 {
		goto p
	}
	c = g
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	w = s
	d = F
	j = G
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	x = r
	o = w
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	B = x
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	Y = B
	Z = o
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	aN = Y
A:
	D = aN
	aO = Z
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	aP = aO
D:
	E = D
	ab = aP
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
	aQ = c
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
H:
	aU = aQ
I:
	cF = m.G1
	if cF == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a0
	aj = a5
	ak = a1
	F = a2
	al = a3
	G = a4
	goto i
c:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ai
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	m.StepsLeft = b
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto k
l:
	be = m.G0
	H = be - 16
	m.G0 = H
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = H
	s = base.B2i32(bf != 36)
	h = H
	goto m
n:
	am = bg
	goto o
p:
	bh = m.G1
	an = 0
	if base.B2i32(bh == an)|base.B2i32(q == an) != 0 {
		goto K
	}
	O = g
L:
	bO = m.G1
	if bO == 0 {
		aU = O
		goto I
	}
	c = O
	goto q
K:
	I = 0
	bi = m.G1
	if bi == 2 {
		goto M
	}
	l = g
	ao = I
	ap = I
N:
	bq = m.G1
	if bq == 2 {
		goto O
	}
	aq = I
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
	K = ao
	L = ap
R:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(aq == ar) != 0 {
		goto S
	}
	as = l
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		ad = g
		ae = r
		af = s
		ag = F
		ah = G
		ai = 0
		goto c
	}
	O = at
	goto L
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	l = bn
	ao = bp
	ap = bo
	goto N
V:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	at = 0
	goto e
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aq = bw
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn6046(m, l)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, _consts[81]))
	K = by
	L = bz
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4341(m, l, K, L)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	as = bB
	goto T
U:
	at = as
	goto e
r:
	if c&3 == 0 {
		i = c
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bQ == 0 {
		goto W
	}
	t = c + 1
	if t&3 == 0 {
		i = t
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bR == 0 {
		n = t
		goto b
	}
	u = c + 2
	if u&3 == 0 {
		i = u
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bS == 0 {
		n = u
		goto b
	}
	au = 3
	v = c + au
	if v&au == 0 {
		i = v
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bT == 0 {
		n = v
		goto b
	}
	P = c + 4
	if P&3 != 0 {
		n = P
		goto b
	}
	i = P
a:
	av = i - 5
	aw = i - 4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	Q = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = Q
		goto X
	}
	aB = ay
	R = Q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bU != 0 {
		aB = aD
		R = R + aC
		goto Y
	}
	n = aD
b:
	S = n - c
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aE = S + 1
	w = base.B2i32(uint32(aE) < 1024)
	d = S
	j = aE
	goto s
W:
	S = 0
	goto Z
t:
	if w != 0 {
		Y = r
		Z = w
		goto y
	}
	x = int32(uint32(d+4) >> 2)
	o = h + 12
	goto u
v:
	aF = 0
	bX = m.G1
	if bX == 2 {
		goto aa
	}
	z = o
	T = j
	U = x
	V = aF
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ac
	}
	W = aF
ad:
	cd = m.G1
	aG = 0
	if base.B2i32(cd == aG)|base.B2i32(W == aG) != 0 {
		goto ae
	}
	p = V
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(W == 1) != 0 {
		goto ai
	}
	X = z
aj:
	ck = m.G1
	if ck == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = 1
	cu = m.G1
	if cu == aM {
		ad = c
		ae = x
		af = o
		ag = d
		ah = j
		ai = aM
		goto c
	}
	B = aL
	goto w
aa:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = b2
	T = b5
	U = b3
	V = b4
	goto ab
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aK
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aJ
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aL = 0
	goto f
ac:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	W = cc
	goto ad
ae:
	aH = 0
	m.StepsLeft = b - 1
	ce = Fn1437(m, aH, 32794, 20)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aJ = V
		aK = aH
		goto g
	}
	p = ce
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	goto ah
ai:
	m.StepsLeft = b - 1
	ci = Fn1509(m, T)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		aJ = p
		aK = aI
		goto g
	}
	X = ci
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(p+16))) = U
	*(*int32)(unsafe.Add(a, uint32(p+8))) = X
	aL = X
	goto f
x:
	cw = 36
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cw)
	D = B
	aO = o
	goto B
z:
	C = Y - (j+15)&-16
	m.G0 = C
	cy = 36
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cy)
	if d == 0 {
		E = C
		ab = Z
		goto d
	}
	aN = C
	goto A
C:
	aa = D + 1
	if d == 0 {
		E = D
		ab = aa
		goto d
	}
	base.MemoryCopy(m, aa, c, d)
	aP = aa
	goto D
E:
	m.StepsLeft = b - 1
	cB = Fn4342(m, E, j)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ad = c
		ae = E
		af = ab
		ag = d
		ah = j
		ai = 2
		goto c
	}
	aQ = cB
	goto F
G:
	aR = h + 12
	ac = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	if ac != 0 {
		goto al
	}
am:
	goto H
al:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = aS
	aT = ac + 8
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	m.StepsLeft = b - 1
	Fn1451(m, cE)
	a = m.M
	b = m.StepsLeft
	goto am
J:
	m.G0 = h + 16
	m.StepsLeft = b
	return aU
}
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, aJ, v, i, j int32
	var ac, E, F, aK, aL, aM, aN, aO, aP, aQ, e, aR, aS, ad, f, aT int32
	var ae, G, aU, aV, aW, aX, aY, H, aZ, a0, a1, q, af, ag, a2, a3 int32
	var a4, a5, a6, a7, a8, ah, a9, ba, bb, I, J, bc, ai, bd, be, aj int32
	var bf, bg, bh, bi, bj, bk, bl, K, bm, bn, bo, ak, bp, c, bq, g int32
	var br, bs, w, bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, x, s int32
	var al, am, an, bD, bE, bF, bG, bH, bI, bJ, L, bK, bL, ao, bM, bN int32
	var d, N, bO, bP, bQ, y, O, bR, ap, aq, bS, bT, P, bU, bV, bW int32
	var Q, R, S, bX, T, bY, bZ, b0, ar, as, at, au, b1, b2, b3, b4 int32
	var b5, b6, t, b7, b8, b9, av, ca, cb, z, cc, U, V, cd, ce, A int32
	var cf, cg, ch, ci, cj, B, ck, aw, cl, cm, cn, W, co, X, cp, cq int32
	var cr, cs, ct, cu, C, cv, cw, cx, cy, Y, Z, aa, ab, cz, cA, cB int32
	var cC, cD, cE, cF, cG, ax, ay, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var D, cQ, cR, cS, cT, cU, k, l, n, o, cV, cW, cX, cY, cZ, c0 int32
	var p, c1, c2, c3 int32
	_, _ = bY, cH
	u = 0
	az = m.G1
	if az == 2 {
		goto i
	}
	v = l0
	i = l1
	j = l2
	ac = u
	E = u
	F = u
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	e = u
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	f = ac
n:
	aT = m.G1
	ae = 0
	if base.B2i32(aT == ae)|base.B2i32(e == ae) != 0 {
		goto o
	}
	c = E
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	g = F
r:
	br = m.G1
	if br == 0 {
		goto s
	}
t:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
b:
	cb = m.G1
	if cb != 0 {
		goto v
	}
	z = base.B2i32(j == 0)
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	V = z
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	A = V
c:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	B = A
E:
	ck = m.G1
	if B != 0 {
		goto F
	}
	aw = 1
G:
	if aw != 0 {
		goto H
	}
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = aE
	i = aJ
	j = aF
	ac = aG
	E = aH
	F = aI
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = o
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	m.StepsLeft = b
	return
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = aQ
	goto l
m:
	aS = m.G0
	ad = aS - 16
	m.G0 = ad
	f = ad
	goto n
o:
	G = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	q = i
	af = G
	ag = G
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	ah = G
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	I = af
	J = ag
Q:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(ah == ai) != 0 {
		goto R
	}
	aj = q
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		k = i
		l = E
		n = F
		o = 0
		goto a
	}
	c = ak
	goto p
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	q = aZ
	af = a1
	ag = a0
	goto M
U:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	ak = 0
	goto d
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ah = a8
	goto O
P:
	m.StepsLeft = b - 1
	ba = Fn6046(m, q)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, _consts[81]))
	I = ba
	J = bb
	goto Q
R:
	m.StepsLeft = b - 1
	bd = Fn4341(m, q, I, J)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto U
	}
	aj = bd
	goto S
T:
	ak = aj
	goto d
q:
	g = base.B2i32(c&14 == 10) & base.B2i32(170 < uint32(c))
	goto r
s:
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	goto t
u:
	w = 0
	bt = m.G1
	if bt == 2 {
		goto V
	}
	x = 16787548
	s = f
	al = w
	am = w
	an = w
W:
	bD = m.G1
	if bD == 2 {
		goto X
	}
	L = w
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	d = al
	N = am
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	y = N
	O = an
ac:
	bR = m.G1
	ap = 0
	if base.B2i32(bR == ap)|base.B2i32(L == ap) != 0 {
		goto ad
	}
	P = s
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
	Q = x
	R = P
	S = y
ag:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(L == 1) != 0 {
		goto ah
	}
e:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
f:
	av = 1
	ca = m.G1
	if ca == av {
		k = i
		l = c
		n = g
		o = av
		goto a
	}
	goto b
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	x = by
	s = bC
	al = bz
	am = bA
	an = bB
	goto W
g:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = au
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	goto f
X:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	L = bJ
	goto Y
Z:
	bL = m.G0
	ao = bL - 16
	m.G0 = ao
	m.StepsLeft = b - 1
	bM = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	d = ao
	N = base.B2i32(bN == 2)
	goto aa
ab:
	if N != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	m.StepsLeft = b - 1
	bP = Fn5106(m, d+8)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bP
	O = bQ
	goto ac
ad:
	aq = 0
	m.StepsLeft = b - 1
	bS = Fn1023(m, aq, y, O, x, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ar = x
		as = s
		at = y
		au = aq
		goto g
	}
	P = bS
	goto ae
af:
	bV = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bW = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = bV
	R = bW
	S = d + 12
	goto ag
ah:
	T = 1
	m.StepsLeft = b - 1
	bY = Fn5004(m, Q, R, T, S)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == T {
		ar = Q
		as = R
		at = S
		au = T
		goto g
	}
	goto e
ai:
	m.G0 = d + 16
	goto f
v:
	z = i
	goto w
x:
	if z != 0 {
		A = z
		goto c
	}
	U = j & 3
	if U != 0 {
		A = U
		goto c
	}
	V = U
	goto y
z:
	m.StepsLeft = b - 1
	Fn5141(m, j)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = V
		l = c
		n = g
		o = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4829(m, v, c, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = A
		l = c
		n = g
		o = 3
		goto a
	}
	goto C
D:
	ci = *(*int32)(unsafe.Add(a, _consts[13]))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+172))))
	B = base.B2i32(cj&1 == 0)
	goto E
F:
	aw = ck
	goto G
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	W = B
ak:
	co = m.G1
	if co == 0 {
		goto al
	}
	X = W
am:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
ao:
	goto I
aj:
	m.StepsLeft = b - 1
	cm = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = B
		l = c
		n = g
		o = 4
		goto a
	}
	W = cm
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	X = f + 12
	goto am
an:
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	Y = v
	Z = 2865
	aa = 1
	ab = X
aq:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	ax = 0
as:
	if base.B2i32(cz == 0)|base.B2i32(ax == 0) != 0 {
		goto at
	}
au:
	cJ = m.G1
	if cJ == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		k = X
		l = c
		n = g
		o = 5
		goto a
	}
	goto ao
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Y = cv
	Z = cw
	aa = cx
	ab = cy
	goto aq
av:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ab
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	goto h
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ax = cG
	goto as
at:
	ay = 1
	m.StepsLeft = b - 1
	cH = Fn4948(m, Y, Z, aa, ab, ay)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == ay {
		goto av
	}
	goto au
J:
	m.G0 = f + 16
	goto K
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, ar, i, c int32
	var j, k, v, w, x, as, at, au, av, aw, ax, ay, y, az, H, aA int32
	var aB, l, aC, z, aD, I, g, J, K, L, aE, n, A, N, aF, B int32
	var aG, C, aH, O, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, p, q int32
	var r, P, aR, aS, aT, aU, aV, aW, aX, D, aY, aZ, s, E, a0, Q int32
	var a1, a2, d, a3, F, a4, a5, R, a6, a7, S, T, U, a8, a9, ba int32
	var bb, bc, bd, t, be, bf, bg, V, W, bh, X, bi, Y, G, bj, Z int32
	var aa, bk, bl, ab, ac, u, bm, ad, ae, af, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv int32
	h = 0
	ag = m.G1
	if ag == 2 {
		goto i
	}
	i = l0
	c = l1
	j = l2
	k = l3
	v = h
	w = h
	x = h
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	y = h
l:
	az = m.G1
	H = 0
	if base.B2i32(az == H)|base.B2i32(y == H) != 0 {
		goto m
	}
	l = v
n:
	aC = m.G1
	if aC != 0 {
		goto o
	}
	z = base.B2i32(l != 10)
p:
	aD = m.G1
	if aD != 0 {
		goto q
	}
	if z != 0 {
		u = l
		goto c
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(k+K)))
	aE = *(*int32)(unsafe.Add(a, uint32(L+K)))
	n = J
	A = L
	N = base.B2i32(J != aE)
r:
	aF = m.G1
	if N|aF == 0 {
		goto s
	}
	C = A
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(y == 1) != 0 {
		goto u
	}
	X = i
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	G = C
e:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	ac = n
y:
	u = ac
c:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 28
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = al
	c = ar
	j = am
	k = an
	v = ao
	w = ap
	x = aq
	goto j
f:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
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
	y = ay
	goto l
m:
	m.StepsLeft = b - 1
	aA = Fn4918(m, c, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ad = v
		ae = w
		af = 0
		goto f
	}
	l = aA
	goto n
o:
	z = w
	goto p
q:
	n = l
	A = z
	N = x
	goto r
d:
	switch c {
	case 0:
		g = 17863916
		goto b
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if c&1 != 0 {
		goto C
	}
	I = 17865128
D:
	g = I
	goto b
B:
	g = 17863912
	goto b
A:
	g = 17863908
	goto b
C:
	I = 17863836
	goto D
s:
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if aG&32 == 0 {
		G = B
		goto e
	}
	C = B
	goto t
u:
	O = 0
	aI = m.G1
	if aI == 2 {
		goto E
	}
	p = i
	q = k
	r = n
	P = O
F:
	aR = m.G1
	if aR == 2 {
		goto G
	}
	D = O
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	s = q
	E = P
J:
	a0 = m.G1
	Q = 0
	if base.B2i32(a0 == Q)|base.B2i32(D == Q) != 0 {
		goto K
	}
	d = s
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	F = r
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
P:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(D == 1) != 0 {
		goto Q
	}
a:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 1
	bh = m.G1
	if bh == W {
		ad = n
		ae = C
		af = W
		goto f
	}
	X = V
	goto v
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aN
	q = aQ
	r = aO
	P = aP
	goto F
h:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	V = 0
	goto g
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	D = aX
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	s = aZ
	E = q + 4
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn4914(m, s, r)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		S = s
		T = r
		U = 0
		goto h
	}
	d = a1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	F = base.B2i32(p == 0)
	goto N
O:
	if F != 0 {
		goto a
	}
	if d == 17213584 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1499(m, p, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	a6 = m.G1
	if a6 == R {
		S = d
		T = F
		U = R
		goto h
	}
	goto a
R:
	V = d
	goto g
w:
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if Y != 0 {
		G = Y
		goto e
	}
	m.StepsLeft = b
	return 10
x:
	Z = 10
	aa = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bk&15 != 1 {
		u = Z
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if bl != 1752 {
		u = Z
		goto c
	}
	if c == j {
		goto S
	}
	ab = 0
T:
	ac = ab
	goto y
S:
	ab = 6
	goto T
z:
	m.StepsLeft = b
	return u
}
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, k, l int32
	var f, S, T, p, U, aO, aP, aQ, aR, aS, aT, aU, q, aV, aW, V int32
	var W, r, g, C, aX, aY, X, Y, n, aZ, D, Z, u, E, aa, ab int32
	var F, ac, ad, G, ae, af, H, ag, ah, a0, I, a1, v, a2, ai, w int32
	var a3, a4, a5, a6, a7, J, a8, a9, ba, h, K, L, bb, bc, bd, be int32
	var bf, bg, bh, N, bi, aj, bj, bk, i, bl, O, bm, P, ak, al, am int32
	var an, ao, ap, aq, x, ar, bn, bo, as, bp, at, bq, br, au, av, aw int32
	var ax, bs, bt, bu, bv, bw, bx, Q, by, bz, bA, ay, bB, R, bC, az int32
	var s, bD, bE, t, bF, bG, aA, bH, c, bI, bJ, bK, bL, bM, bN, d int32
	var bO, y, z, A, B, bP, bQ, bR, bS, bT, bU, j, bV, bW, bX int32
	var aB int64
	_ = bJ
	o = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	k = l0
	l = l1
	f = l2
	S = o
	T = o
	p = 1
	U = o
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	q = o
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	r = S
	g = T
	C = U
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	Y = o
	n = C
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	v = p
p:
	a2 = m.G1
	ai = 0
	if base.B2i32(a2 == ai)|base.B2i32(q == ai) != 0 {
		goto q
	}
	R = n
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
t:
	az = v
	s = R
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	t = az
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	c = g
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	d = c
a:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	k = aH
	l = aI
	f = aJ
	S = aN
	T = aL
	p = aK
	U = aM
	goto h
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
	m.StepsLeft = b
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	q = aU
	goto j
k:
	aW = m.G0
	V = aW - 16
	m.G0 = V
	W = 0
	r = V
	g = W
	C = base.B2i32(f == W)
	goto l
m:
	if C != 0 {
		d = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aY == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(k+24)))
		Y = base.B2i32(X == 0)
		n = X
		goto n
	}
	d = f
	goto a
o:
	if Y == 0 {
		goto G
	}
	if p == 0 {
		d = g
		goto a
	}
	v = k + 24
	goto p
G:
	D = 0
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z <= D {
		I = D
		goto c
	}
	if 170 < uint32(l) {
		goto H
	}
	u = l
I:
	E = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aa = 1
	ab = Z - aa
	F = u & ab
	ac = *(*int32)(unsafe.Add(a, uint32(E+F<<3)))
	if u != int32(uint32(ac)>>(uint(aa)%32)) {
		goto J
	}
	ah = F
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(E+ah<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = a0
	I = 1
c:
	if I != 0 {
		goto L
	}
	if p != 0 {
		az = p
		s = n
		goto u
	}
	d = g
	goto a
H:
	u = int32(uint32(l) >> 4)
	goto I
J:
	ad = F
	G = 1
	ae = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae&1 == 0 {
		I = D
		goto c
	}
	af = 1
	H = (ad + G) & ab
	ag = *(*int32)(unsafe.Add(a, uint32(E+H<<3)))
	if u != int32(uint32(ag)>>(uint(af)%32)) {
		ad = H
		G = G + af
		ae = ag
		goto M
	}
	ah = H
	goto K
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d = a1
	goto a
q:
	w = 0
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	h = w
	K = w
	L = w
O:
	bb = m.G1
	if bb == 2 {
		goto P
	}
	N = w
Q:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(N == aj) != 0 {
		goto R
	}
	i = L
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	O = K
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	x = h
	ar = O
W:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(N == 1) != 0 {
		goto X
	}
	at = x
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
d:
	br = m.G1
	if br == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = m.G1
	if bB == 1 {
		y = g
		z = v
		A = n
		B = 0
		goto b
	}
	R = ay
	goto r
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h = a8
	K = a9
	L = ba
	goto O
f:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ax
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = au
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aw
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	ay = 0
	goto e
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn1509(m, 16)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		au = h
		av = K
		aw = L
		ax = 0
		goto f
	}
	i = bj
	goto S
T:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	O = base.B2i32(h <= 0)
	goto U
V:
	if O != 0 {
		goto d
	}
	P = 2
	ak = int32(uint32(h) >> 3)
	al = ak | int32(uint32(int32(uint32(h)>>(uint(P)%32))|h|ak)>>(uint(P)%32))
	am = 4
	an = al | int32(uint32(al)>>(uint(am)%32))
	ao = an | int32(uint32(an)>>8)
	ap = int32(uint32(ao) >> 16)
	aq = (ao|ap)<<(uint(P)%32) + am
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	x = aq
	ar = ap
	goto W
X:
	m.StepsLeft = b - 1
	bo = Fn1441(m, x, 8)
	a = m.M
	b = m.StepsLeft
	as = 1
	bp = m.G1
	if bp == as {
		au = x
		av = ar
		aw = i
		ax = as
		goto f
	}
	at = bo
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	goto d
aa:
	ay = i
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	goto t
v:
	bE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	t = bE
	goto w
x:
	m.StepsLeft = b - 1
	bG = Fn4921(m, f, t, k)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bH = m.G1
	if bH == aA {
		y = g
		z = t
		A = s
		B = aA
		goto b
	}
	c = bG
	goto y
z:
	m.StepsLeft = b - 1
	bJ = Fn4373(m, s, l, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = c
		z = t
		A = s
		B = 2
		goto b
	}
	goto A
B:
	if c == 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn1499(m, k, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		y = c
		z = t
		A = s
		B = 3
		goto b
	}
	goto E
F:
	m.G0 = r + 16
	m.StepsLeft = b
	return d
}
func Fn5000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Q, R, S, T, U, V, W, x, X, q, Y, Z, y, z, l int32
	var h, A, B, aa, r, s, ab, ac, t, ad, C, n, D, u, ae, af int32
	var v, o, ag, E, ah, F, ai, w, aj, G, f, j, ak, H, al, am int32
	var p, an, I, ao, ap, e, g, J, K, aq, k, L, i, ar, N, d int32
	var as, O, P, at, au, av, aw, ax, ay, az int32
	c = 0
	Q = m.G1
	if Q == 2 {
		goto i
	}
	x = c
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(x == O) != 0 {
		goto m
	}
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = P
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	m.StepsLeft = b
	return 0
i:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	x = W
	goto j
k:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	y = Y + Z<<2
	z = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if uint32(y) <= uint32(z) {
		d = c
		goto a
	}
	l = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l+16)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A&128 == 0 {
		goto r
	}
	B = l + 28
	if uint32(B) < uint32(y) {
		l = B
		goto q
	}
	d = c
a:
	m.StepsLeft = b
	return d
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aa != l0 {
		d = c
		goto a
	}
	if A&2 == 0 {
		goto s
	}
	C = h
t:
	n = *(*int32)(unsafe.Add(a, uint32(C-8)))
	if n == 0 {
		d = c
		goto a
	}
	if n&3 != 0 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D&31 != 26 {
		d = c
		goto a
	}
	switch int32(uint32(D)>>12)&15 - 1 {
	case 0:
	case 1:
		goto u
	default:
		d = c
		goto a
	}
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af&2 == 0 {
		goto v
	}
	G = h
w:
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if j == f {
		e = f
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	switch int32(uint32(ak)>>12)&15 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = f
	case 5:
		goto z
	}
b:
	g = e
d:
	if g == 0 {
		goto l
	}
	J = 8
	K = g + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aq&J == 0 {
		i = K
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	i = k + 4
c:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == ar {
		goto A
	}
	N = 0
B:
	d = N
	goto a
s:
	r = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if s == 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab&61471 == 4122 {
		goto f
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(r-4)))
	t = ac & -4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad&2 == 0 {
		r = t
		goto C
	}
	C = t
	goto t
u:
	u = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if u == 0 {
		d = c
		goto a
	}
	if u&3 != 0 {
		d = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae&61471 != 4122 {
		d = c
		goto a
	}
	goto f
v:
	v = h
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if o == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	switch int32(uint32(ag)>>12)&15 - 1 {
	case 0:
		e = o
		goto b
	default:
	case 5:
		goto E
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(v-4)))
	w = ai & -4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aj&2 == 0 {
		v = w
		goto D
	}
	G = w
	goto w
E:
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ah&15 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if F != 0 {
		e = F
		goto b
	}
	goto e
y:
	p = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if p == 0 {
		e = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	switch int32(uint32(an)>>12)&15 - 1 {
	case 0:
		goto F
	default:
		e = f
		goto b
	case 5:
		goto G
	}
x:
	g = j
	goto d
z:
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if al&15 != 0 {
		e = f
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(H+12)))
	g = am
	goto d
F:
	e = p
	goto b
G:
	I = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao&15 != 0 {
		e = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+12)))
	g = ap
	goto d
g:
	switch k {
	case 0:
		i = 17863916
		goto c
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if k&1 != 0 {
		goto J
	}
	L = 17865128
K:
	i = L
	goto c
I:
	i = 17863912
	goto c
H:
	i = 17863908
	goto c
J:
	L = 17863836
	goto K
A:
	N = g
	goto B
m:
	P = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, P)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto p
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, l, d, n int32
	var J, K, L, aj, ak, al, am, an, ao, ap, t, aq, ar, N, u, o int32
	var v, as, at, O, au, p, z, P, w, A, x, g, av, Q, aw, ax int32
	var h, ay, az, R, i, e, aA, S, aB, T, aC, c, aD, U, aE, aF int32
	var aG, aH, V, j, q, r, aI, y, B, C, D, aJ, W, X, aK, aL int32
	var E, F, G, H, I, aM, aN, aO, aP, aQ, aR, k, aS, aT, aU int32
	s = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	l = l0
	d = l1
	n = l2
	J = s
	K = s
	L = s
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	t = s
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	u = J
	o = K
	v = L
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	w = d
	A = n
	x = u
	g = v
k:
	av = m.G1
	Q = 0
	if base.B2i32(av == Q)|base.B2i32(t == Q) != 0 {
		goto l
	}
	h = A
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	i = w
	e = x
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	c = h
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	V = i
s:
	j = V
	q = c
	r = e
a:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	y = j
	B = q
	C = r
	D = g
c:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 2) != 0 {
		goto u
	}
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ad
	d = ai
	n = ae
	J = af
	K = ag
	L = ah
	goto e
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = I
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 24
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
	t = ap
	goto g
h:
	ar = m.G0
	N = ar - 16
	m.G0 = N
	u = base.B2i32(d <= 0)
	o = N
	v = 1
	goto i
j:
	if u != 0 {
		y = d
		B = n
		C = u
		D = v
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	O = 1
	if d != O {
		goto x
	}
	p = O
	z = v
y:
	P = base.B2i32(p == 0)
	if p == 0 {
		y = d
		B = P
		C = p
		D = z
		goto c
	}
	w = o + 12
	A = P
	x = p
	g = z
	goto k
x:
	au = *(*int32)(unsafe.Add(a, uint32(n+4)))
	p = base.B2i32(d == 2)
	z = base.B2i32(au&-3 != 0)
	goto y
l:
	m.StepsLeft = b - 1
	aw = Fn4359(m, w)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		E = w
		F = A
		G = x
		H = g
		I = 0
		goto b
	}
	h = aw
	goto m
n:
	if h == 0 {
		goto z
	}
	if g == 0 {
		goto A
	}
	R = l
B:
	i = 0
	e = R
	goto o
z:
	j = 0
	q = h
	r = x
	goto a
A:
	az = *(*int32)(unsafe.Add(a, uint32(l+56)))
	R = az
	goto B
p:
	S = 0
	m.StepsLeft = b - 1
	aB = Fn4927(m, e, h, S, S)
	a = m.M
	b = m.StepsLeft
	T = 1
	aC = m.G1
	if aC == T {
		E = i
		F = h
		G = e
		H = g
		I = T
		goto b
	}
	c = aB
	goto q
r:
	if c == 0 {
		j = i
		q = c
		r = e
		goto a
	}
	U = 8
	aE = *(*int32)(unsafe.Add(a, uint32(c+U)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF&15 == U {
		j = i
		q = c
		r = e
		goto a
	}
	if g == 0 {
		goto C
	}
D:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	V = aH & 3
	goto s
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aG != l {
		j = i
		q = c
		r = e
		goto a
	}
	goto D
t:
	m.G0 = o + 16
	m.StepsLeft = b
	return j
u:
	W = 1
	X = 2
	m.StepsLeft = b - 1
	Fn4903(m, y, W, X)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == W {
		E = y
		F = B
		G = C
		H = D
		I = X
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5101(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aU, aV, aW, aX, aY, d, aZ, a0, a1, a2, a3, a4, a5, a6, aa int32
	var I, ab, ac, ad, ae, af, ag, a7, a8, a9, ba, bb, bc, bd, J, o int32
	var ah, ai, aj, p, ak, K, be, al, am, an, ao, L, q, r, s, t int32
	var bf, N, O, bg, ap, aq, ar, as, u, v, at, h, w, au, bh, bi int32
	var av, c, x, bj, aw, bk, y, P, bl, ax, bm, bn, z, bo, Q, bp int32
	var bq, br, bs, bt, i, bu, bv, bw, bx, by, e, A, B, C, ay, bz int32
	var bA, bB, bC, bD, bE, bF, D, bG, bH, j, bI, az, bJ, aA, bK, bL int32
	var k, bM, bN, bO, aB, bP, aC, R, bQ, S, bR, bS, bT, aD, aE, bU int32
	var T, U, V, bV, bW, bX, bY, bZ, b0, l, b1, b2, b3, aF, aG, b4 int32
	var aH, b5, b6, aI, W, n, E, b7, F, aJ, aK, aL, aM, b8, aN, b9 int32
	var aO, aP, G, X, H, Y, Z, ca, aQ, cb, aR, aS, aT, cc, cd, ce int32
	var cf, cg, ch, f, ci, cj, ck int32
	g = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	aa = l0
	I = l1
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
	ag = g
h:
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	J = g
j:
	o = aa
	ah = ab
	ai = ac
	aj = ad
	p = ae
	ak = af
	K = ag
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be == 0 {
		goto l
	}
	L = o
	q = ah
	r = ai
	s = aj
	t = ak
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	aq = L
	ar = r
	as = s
	u = K
o:
	v = aq
	at = q
	h = ar
	w = as
	au = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto q
	}
	c = at
	x = au
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	y = h
	P = x
t:
	bl = m.G1
	ax = 0
	if base.B2i32(bl == ax)|base.B2i32(J == ax) != 0 {
		goto u
	}
	z = c
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(J == 1) != 0 {
		goto w
	}
	aH = z
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	aI = y
z:
	W = aH
	n = aI
	E = P
c:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	aL = W
	aM = w
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aO = aL
	aP = aM
D:
	G = aO
	X = n
	H = aP
	Y = E
	Z = u
d:
	ca = m.G1
	if ca == 0 {
		goto E
	}
a:
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 32
	aY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = aZ
	I = a6
	ab = a1
	ac = a0
	ad = a2
	ae = a3
	af = a4
	ag = a5
	goto h
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aT
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 32
	m.StepsLeft = b
	return
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	J = bd
	goto j
l:
	al = o + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an&16 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+4)))
	L = ao
	q = am
	r = base.B2i32(ao == 0)
	s = an
	t = al
	goto m
n:
	if r != 0 {
		G = q
		X = r
		H = s
		Y = p
		Z = K
		goto d
	}
	N = L + 8
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(O+148)))
	if bg == 0 {
		G = q
		X = O
		H = s
		Y = p
		Z = N
		goto d
	}
	ap = 0
	aq = ap
	ar = O
	as = ap
	u = N
	goto o
q:
	bi = *(*int32)(unsafe.Add(a, uint32(h+104)))
	av = *(*int32)(unsafe.Add(a, uint32(bi+v)))
	c = av
	x = base.B2i32(av == 0)
	goto r
s:
	if x != 0 {
		W = c
		n = h
		E = x
		goto c
	}
	aw = base.B2i32(base.B2i32(c&14 == 0)&base.B2i32(170 < uint32(c)) == 0)
	if base.B2i32(c&14 == 0)&base.B2i32(170 < uint32(c)) == 0 {
		W = c
		n = h
		E = aw
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	y = bk
	P = aw
	goto t
u:
	m.StepsLeft = b - 1
	bm = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aS = c
		aT = 0
		goto e
	}
	z = bm
	goto v
w:
	Q = 0
	bp = m.G1
	if bp == 2 {
		goto F
	}
	e = y
	A = z
	B = 2878
	C = Q
	ay = Q
G:
	bz = m.G1
	if bz == 2 {
		goto H
	}
	D = Q
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	j = ay
K:
	bI = m.G1
	if j != 0 {
		goto L
	}
	az = 1
M:
	if az != 0 {
		goto N
	}
	R = j
O:
	bQ = m.G1
	if bQ != 0 {
		goto P
	}
	S = e + 12
Q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(D == 2) != 0 {
		goto R
	}
	aD = R
S:
	aE = aD
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	b4 = m.G1
	if b4 == aG {
		aS = z
		aT = aG
		goto e
	}
	aH = aF
	goto x
F:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = bu
	A = by
	B = bv
	C = bw
	ay = bx
	goto G
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = V
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aF = 0
	goto f
H:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	D = bF
	goto I
J:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	j = bH & 128
	goto K
L:
	az = bI
	goto M
N:
	bJ = m.G1
	aA = 0
	if base.B2i32(bJ == aA)|base.B2i32(D == aA) != 0 {
		goto V
	}
	k = j
W:
	bM = m.G1
	if base.B2i32(bM == 0)&base.B2i32(k != -1) != 0 {
		aE = k
		goto T
	}
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(D == 1) != 0 {
		goto X
	}
	aC = k
Y:
	R = aC
	goto O
V:
	m.StepsLeft = b - 1
	bK = Fn1640(m, e, A, B, C)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		T = e
		U = j
		V = 0
		goto b
	}
	k = bK
	goto W
X:
	m.StepsLeft = b - 1
	bO = Fn1638(m, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bP = m.G1
	if bP == aB {
		T = e
		U = k
		V = aB
		goto b
	}
	aC = bO
	goto Y
P:
	S = e
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn3956(m, S, A, B, C)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		T = S
		U = R
		V = 2
		goto b
	}
	aD = bS
	goto S
U:
	aF = aE
	goto f
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = b6
	goto z
A:
	F = w + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(n+148)))
	aK = base.B2i32(uint32(F) < uint32(aJ))
	if uint32(F) < uint32(aJ) {
		v = v + 4
		at = aK
		h = n
		w = F
		au = E
		goto p
	}
	aL = aK
	aM = F
	goto B
C:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = aN
	aP = b9
	goto D
E:
	if H&2 != 0 {
		goto a
	}
	aQ = 4
	cb = *(*int32)(unsafe.Add(a, uint32(G-aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(cb&-4+aQ)))
	if aR != 0 {
		o = aR
		ah = G
		ai = X
		aj = H
		p = Y
		ak = t
		K = Z
		goto k
	}
	goto a
	goto a
}
func Fn5175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, G, H, I, J, K, i, L, N, O, P, d, h, e, x, Q int32
	var R, S, T, U, V, W, j, X, Y, y, b, z, Z, A, aa, ab int32
	var ac, B, ad, C, p, ae, D, af, ag, q, ah, r, k, ai, l, s int32
	var aj, ak, al, am, E, an, t, ao, f, g, ap, aq, ar, as, at, F int32
	var au, u, v, w, av, aw, ax, ay, az, aA, n, aB, aC, aD int32
	o = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	h = l1
	e = l2
	x = o
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	j = o
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	b = x
	z = o
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	p = b
j:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(j == D) != 0 {
		goto k
	}
	q = d
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	r = q
	k = p
n:
	ai = m.G1
	if base.B2i32(ai == 0)&base.B2i32(k&14 != 2) != 0 {
		f = r
		g = k
		goto a
	}
	l = r
	s = k
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	t = l
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	f = t
	g = s
a:
	ap = m.G1
	if ap == 0 {
		goto u
	}
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = L
	h = N
	e = O
	x = P
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = w
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	j = W
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	b = y
	z = y & 1
	goto h
i:
	if z == 0 {
		goto z
	}
	if b&16 == 0 {
		f = d
		g = b
		goto a
	}
	if b&1024 == 0 {
		r = d
		k = b
		goto n
	}
	B = int32(uint32(b)>>1) & 7
A:
	if B != 2 {
		f = d
		g = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = ad + 12
	*(*int32)(unsafe.Add(a, uint32(C))) = 2912
	p = C
	goto j
z:
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A&8193 != 1 {
		f = d
		g = b
		goto a
	}
	if A&64 == 0 {
		goto B
	}
C:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if ab&64 == 0 {
		f = d
		g = b
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	B = ac
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa == 1 {
		l = d
		s = b
		goto o
	}
	goto C
k:
	m.StepsLeft = c - 1
	af = Fn5188(m, d, h, e)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		u = d
		v = p
		w = 0
		goto b
	}
	q = af
	goto l
m:
	m.StepsLeft = c
	return q
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 2913
	goto q
r:
	m.StepsLeft = c - 1
	am = Fn5189(m, l, h, e)
	a = m.M
	c = m.StepsLeft
	E = 1
	an = m.G1
	if an == E {
		u = l
		v = s
		w = E
		goto b
	}
	t = am
	goto s
t:
	m.StepsLeft = c
	return t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 2914
	goto v
w:
	m.StepsLeft = c - 1
	as = Fn5190(m, f, h, e)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		u = f
		v = g
		w = 2
		goto b
	}
	F = as
	goto x
y:
	m.StepsLeft = c
	return F
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, Y, Z, v, aa, i, ab, f, w, ac, x, y int32
	var ad, ae, j, k, c, z, l, g, n, af, A, ag, ah, ai, o, p int32
	var q, B, d, C, D, r, E, F, G, s, H, I, e, t, J, K int32
	var aj, L, N, ak, al, am, an, ao, ap, aq, O, ar, as, at, au, av int32
	var aw, ax, P, ay, az, u, aA, Q, R, aB, aC, aD, aE, aF, aG, aH int32
	var S, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var h int64
	T = m.G1
	if T == 2 {
		goto b
	}
	v = 0
c:
	aa = m.G1
	if aa == 0 {
		goto d
	}
e:
	aj = m.G1
	L = 0
	if base.B2i32(aj == L)|base.B2i32(v == L) != 0 {
		goto f
	}
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	m.StepsLeft = b
	return 0
b:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto c
d:
	i = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	f = 8
	w = *(*int32)(unsafe.Add(a, uint32(ab+f)))
	ac = *(*int32)(unsafe.Add(a, uint32(w+f)))
	x = *(*int32)(unsafe.Add(a, uint32(ac+f)))
	y = l1 + i
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	j = 2
	k = ad - ae<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(y))) = k - i
	c = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	z = 28
	l = c - z
	g = *(*int32)(unsafe.Add(a, uint32(x+f)))
	n = *(*int32)(unsafe.Add(a, uint32(g+148)))
	af = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if !(uint32(n<<(uint(j)%32)+k+af<<(uint(j)%32)+z) < uint32(l)) {
		goto e
	}
	A = 8
	ag = *(*int32)(unsafe.Add(a, uint32(l2+A)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(g+A)))
	o = *(*int32)(unsafe.Add(a, uint32(g+16)))
	p = k + o<<2
	q = n - o
	if q <= 0 {
		e = p
		goto a
	}
	B = q & 7
	if uint32(o-n) <= 4294967288 {
		goto j
	}
	F = p
k:
	G = B
	s = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	H = s + 4
	I = G - 1
	if I != 0 {
		G = I
		s = H
		goto l
	}
	e = H
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	t = 8
	J = e + t
	*(*int32)(unsafe.Add(a, uint32(J))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ag
	*(*int64)(unsafe.Add(a, uint32(c-t))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	K = 12
	*(*int32)(unsafe.Add(a, uint32(c-K))) = J
	*(*int32)(unsafe.Add(a, uint32(c-20))) = x
	*(*int32)(unsafe.Add(a, uint32(c-24))) = e + K
	*(*int32)(unsafe.Add(a, uint32(c-16))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = l
	m.StepsLeft = b
	return 10
j:
	d = p
	C = q & 2147483640
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	D = 8
	*(*int64)(unsafe.Add(a, uint32(d+D))) = h
	r = d + 32
	E = C - D
	if E != 0 {
		d = r
		C = E
		goto m
	}
	if B == 0 {
		e = r
		goto a
	}
	F = r
	goto k
f:
	N = 0
	ak = m.G1
	if ak == 2 {
		goto n
	}
	O = N
o:
	ar = m.G1
	if ar == 2 {
		goto p
	}
	P = N
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	u = O
s:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(P == Q) != 0 {
		goto t
	}
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
w:
	aN = m.G1
	if aN == 1 {
		goto i
	}
	goto g
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	O = aq
	goto o
x:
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
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + S
	goto w
p:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	P = ax
	goto q
r:
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	u = az
	goto s
t:
	R = 1
	m.StepsLeft = b - 1
	Fn4899(m, u, R)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == R {
		goto x
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, N, O, P, Q, R, b, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, g, h, d, i, x, y, z, A, B int32
	var C, D, E, F, G, H, I, ai, aj, ak, al, am, an, ao, J, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, aD, K, aE, aF, L, aG int32
	var aH, aI, aJ, aK, aL, aM, c, aN, aO, aP int32
	e = 0
	N = m.G1
	if N == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	x = e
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
b:
	ai = m.G1
	if ai == 2 {
		goto c
	}
	J = e
d:
	ap = m.G1
	if ap == 0 {
		goto e
	}
	j = d
	k = x
	l = y
	n = z
	o = A
	p = B
	q = C
	r = D
	s = E
	t = F
	u = G
	v = H
	w = I
f:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(J == K) != 0 {
		goto g
	}
	L = g
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + -64
	R = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = S
	h = T
	d = U
	i = V
	x = ah
	y = W
	z = X
	A = Y
	B = Z
	C = aa
	D = ab
	E = ac
	F = ad
	G = ae
	H = af
	I = ag
	goto b
j:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - -64
	m.StepsLeft = f
	return 0
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	J = ao
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	au = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+32)))
	az = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+48)))
	j = aC
	k = aB
	l = aq
	n = ar
	o = as
	p = at
	q = au
	r = av
	s = aw
	t = ax
	u = ay
	v = az
	w = aA
	goto f
g:
	m.StepsLeft = f - 1
	aE = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, k, j)
	a = m.M
	f = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto j
	}
	L = aE
	goto h
i:
	m.StepsLeft = f
	return L
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, h, H, b, k, l, n, o, p, q, r, s, t, au int32
	var av, aw, ax, ay, az, aA, u, aB, aC, i, aD, aE, I, J, aF, K int32
	var L, aG, j, v, aH, N, O, aI, aJ, g, w, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, x, y, z, A, B, C, D, E, F, G int32
	var aV, aW, P, aX, Q, aY, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7 int32
	e = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	h = l0
	H = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	u = e
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	i = H
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	j = h
	v = i
j:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(u == N) != 0 {
		goto k
	}
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	g = j
	w = v
a:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	x = w
	y = b
	z = l
	A = n
	B = o
	C = p
	D = q
	E = r
	F = s
	G = t
o:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	Q = g
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 48
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h = ai
	H = aj
	b = ak
	k = al
	l = at
	n = am
	o = an
	p = ao
	q = ap
	r = aq
	s = ar
	t = as
	goto d
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 48
	m.StepsLeft = f
	return 0
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	u = aA
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	i = aC
	goto h
i:
	if i != 0 {
		g = h
		w = i
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	J = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(I+16)))
	K = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	L = base.B2i32(J == K)
	if J == K {
		g = h
		w = L
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[82]))
	j = aG
	v = L
	goto j
k:
	O = 0
	m.StepsLeft = f - 1
	Fn1016(m, j, 16805131, O)
	a = m.M
	f = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		R = j
		S = v
		T = b
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		aa = s
		ab = t
		ac = O
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+36)))
	x = aL
	y = aU
	z = aT
	A = aM
	B = aN
	C = aO
	D = aP
	E = aQ
	F = aR
	G = aS
	goto o
p:
	m.StepsLeft = f - 1
	aW = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, x, A, B, C, D, E, F, G, z, y)
	a = m.M
	f = m.StepsLeft
	P = 1
	aX = m.G1
	if aX == P {
		R = g
		S = x
		T = y
		U = z
		V = A
		W = B
		X = C
		Y = D
		Z = E
		aa = F
		ab = G
		ac = P
		goto b
	}
	Q = aW
	goto q
r:
	m.StepsLeft = f
	return Q
}
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, L, N, O, P, Q, b, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, g, w, c, h, x, y, z, A, B, C int32
	var D, E, F, G, H, ag, ah, ai, aj, ak, al, am, I, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, aB, J, aC, aD, K, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, aN int32
	e = 0
	L = m.G1
	if L == 2 {
		goto a
	}
	g = l0
	w = l1
	c = l2
	h = l3
	x = e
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
b:
	ag = m.G1
	if ag == 2 {
		goto c
	}
	I = e
d:
	an = m.G1
	if an == 0 {
		goto e
	}
	i = w
	j = c
	k = x
	l = y
	n = z
	o = A
	p = B
	q = C
	r = D
	s = E
	t = F
	u = G
	v = H
f:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(I == J) != 0 {
		goto g
	}
	K = g
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 60
	Q = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = R
	w = S
	c = T
	h = U
	x = af
	y = V
	z = W
	A = X
	B = Y
	C = Z
	D = aa
	E = ab
	F = ac
	G = ad
	H = ae
	goto b
j:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 60
	m.StepsLeft = f
	return 0
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = am
	goto d
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = *(*int32)(unsafe.Add(a, uint32(c+20)))
	au = *(*int32)(unsafe.Add(a, uint32(c+24)))
	av = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+40)))
	az = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+48)))
	i = ao
	j = aA
	k = az
	l = ap
	n = aq
	o = ar
	p = as
	q = at
	r = au
	s = av
	t = aw
	u = ax
	v = ay
	goto f
g:
	m.StepsLeft = f - 1
	aC = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, k, j)
	a = m.M
	f = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto j
	}
	K = aC
	goto h
i:
	m.StepsLeft = f
	return K
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, g, d, e int32
	var h, A, p, at, au, av, aw, ax, ay, az, l, aA, P, aB, aC, B int32
	var aD, Q, R, C, i, S, aE, D, E, aF, T, aG, aH, aI, aJ, aK int32
	var U, aL, aM, j, V, aN, aO, aP, aQ, aR, aS, aT, q, aU, r, aV int32
	var aW, aX, n, aY, W, aZ, a0, o, a1, F, G, a2, X, a3, a4, Y int32
	var Z, a5, a6, a7, H, I, J, a8, a9, ba, bb, bc, bd, aa, be, bf int32
	var bg, ab, ac, bh, c, bi, ad, ae, K, bj, s, L, N, bk, bl, bm int32
	var bn, af, ag, ah, bo, bp, O, bq, br, bs, t, u, v, w, x, y int32
	var bt, bu, bv, bw, bx, by, k, bz, bA, bB int32
	z = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	g = l0
	d = l1
	e = l2
	h = l3
	A = z
	p = z
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	l = z
h:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(l == P) != 0 {
		goto i
	}
	B = A
j:
	aD = m.G1
	if aD != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	R = Q & 213887
	C = Q
	i = R
	S = base.B2i32(uint32(R) < 65536)
l:
	aE = m.G1
	if S|aE == 0 {
		goto m
	}
	E = C
n:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	c = E
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	s = d
	L = h
	N = c
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
t:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
b:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	af = s
	ag = L
	ah = N
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	O = g
y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = an
	d = as
	e = ao
	h = ap
	A = aq
	p = ar
	goto f
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = az
	goto h
i:
	m.StepsLeft = b - 1
	aB = Fn1043(m, e, 17214384)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		t = g
		u = d
		v = h
		w = A
		x = p
		y = 0
		goto a
	}
	B = aB
	goto j
k:
	C = B
	i = p
	S = p
	goto l
m:
	D = C & 17279
	if D != 0 {
		af = d
		ag = h
		ah = D
		goto w
	}
	E = D
	goto n
o:
	T = 0
	aG = m.G1
	if aG == 2 {
		goto C
	}
	j = 28
	V = T
D:
	aN = m.G1
	if aN == 2 {
		goto E
	}
	q = T
F:
	aU = m.G1
	if aU != 0 {
		goto G
	}
	r = base.B2i32(j < 0)
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	n = r
J:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(q == W) != 0 {
		goto K
	}
	o = j
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	F = o
	G = n
N:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
	Y = F
	Z = G
R:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
T:
	a7 = m.G1
	if a7 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	bh = m.G1
	if bh == ac {
		t = g
		u = d
		v = h
		w = E
		x = i
		y = ac
		goto a
	}
	c = ab
	goto p
C:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j = aL
	V = aM
	goto D
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = J
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = I
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	ab = 0
	goto d
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	q = aT
	goto F
G:
	r = V
	goto H
I:
	if r != 0 {
		F = j
		G = r
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+552)))
	n = aX
	goto J
K:
	m.StepsLeft = b - 1
	aZ = Fn1430(m, n, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		H = j
		I = n
		J = 0
		goto c
	}
	o = aZ
	goto L
M:
	if o == 0 {
		Y = o
		Z = n
		goto R
	}
	ab = o
	goto d
O:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	X = 1
	a3 = m.G1
	if a3 == X {
		H = F
		I = G
		J = X
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		H = Y
		I = Z
		J = 2
		goto c
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3035
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	K = d + 4
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i | bj
	s = base.B2i32(e == ad)
	L = ae
	N = K
	goto r
s:
	if s != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, g, e)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = g
		u = s
		v = L
		w = N
		x = i
		y = 2
		goto a
	}
	goto b
v:
	m.StepsLeft = b
	return
x:
	bp = *(*int32)(unsafe.Add(a, _consts[14]))
	O = bp
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, O, 16892576, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		t = O
		u = af
		v = ag
		w = ah
		x = i
		y = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, t, f, u, v, w, b, x, y, z, g, A, h, B, i int32
	var C, j, D, E, F, c, k, G, l, H, I, n, o, p, q, J int32
	var K, r, L, N, s int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = base.I32_extend8_s(d)
	if 0 <= e {
		goto e
	}
	if l1 < 2 {
		goto c
	}
	if 29 < uint32((e+62)&255) {
		goto c
	}
	f = l0 + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -65 < u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return v&63 | w&31<<6
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return t
c:
	if 6 <= l1 {
		goto f
	}
	if l1 < 3 {
		goto b
	}
	switch d - 224 {
	case 0:
		goto d
	default:
	case 13:
		goto g
	}
h:
	if 14 < uint32((e+31)&255) {
		goto b
	}
i:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if 0 <= n {
		goto b
	}
	p = n
j:
	if 191 < uint32(p&255) {
		goto b
	}
	q = l0 + 2
	J = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if !(-65 < J) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 3
		K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		r = 63
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return K&r | (L&r<<6 | N&15<<12)
	}
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	return s
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if uint32(o) <= 159 {
		goto b
	}
	p = o
	goto j
a:
	if c&224 != 160 {
		goto i
	}
	k = 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	l = 63
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	return G&l | H&k<<16 | I&l<<10 + 65536
f:
	switch d - 224 {
	case 0:
		goto d
	default:
		goto h
	case 13:
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if b&240 != 160 {
		c = b
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -65 < x {
		c = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if y != 237 {
		c = b
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if z&240 != 176 {
		c = b
		goto a
	}
	g = l0 + 5
	A = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -65 < A {
		c = b
		goto a
	}
	h = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = 63
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	j = 15
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	return B&i | (C&j<<16 | D&i<<10) | E&j<<(uint(h)%32) + 65536
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	c = F
	goto a
}
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, h, X, Y, Z, aa, g, e, p, y, ab int32
	var ac, ad, ae, af, ag, ah, q, ai, aj, c, ak, z, al, A, r, B int32
	var d, am, C, D, s, t, an, i, ao, E, F, ap, aq, j, ar, as int32
	var G, H, I, J, at, u, K, L, v, k, f, au, l, av, aw, N int32
	var ax, w, ay, az, n, aA, aB, O, P, Q, R, aC, aD, aE, aF, aG int32
	var aH, o, aI, aJ, aK int32
	x = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	g = l0
	e = l1
	p = l3
	y = x
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	q = x
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	r = g
	B = p
	d = y
h:
	am = m.G1
	if r != 0 {
		goto i
	}
	C = 1
j:
	if C == 0 {
		goto a
	}
	D = r
	s = e
	t = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an != 0 {
		goto l
	}
	i = d + 8
m:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(q == E) != 0 {
		goto n
	}
	j = i
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	G = j
q:
	H = G
	I = s
	J = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = m.G1
	if at == 0 {
		goto s
	}
	v = H
	k = I
	f = J
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	l = v
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	w = l
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
a:
	aB = m.G1
	if aB == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = X
	e = Y
	p = Z
	y = aa
	goto d
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = R
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = ah
	goto f
g:
	aj = m.G0
	c = aj - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3320
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+387))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(z)
	al = *(*int32)(unsafe.Add(a, uint32(g+288)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	A = e + l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	r = base.B2i32(uint32(A) <= uint32(e))
	B = z
	d = c
	goto h
i:
	C = am
	goto j
l:
	i = D
	goto m
n:
	F = 0
	m.StepsLeft = b - 1
	ap = Fn5613(m, i, F)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		O = i
		P = s
		Q = t
		R = F
		goto b
	}
	j = ap
	goto o
p:
	as = base.B2i32(j == 0)
	if j == 0 {
		goto a
	}
	G = as
	goto q
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(K) <= uint32(u) {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L == 41 {
		goto a
	}
	v = base.B2i32(L == 124)
	k = u
	f = K
	goto t
u:
	if v != 0 {
		goto z
	}
	l = d + 8
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn5613(m, l, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	ax = m.G1
	if ax == N {
		O = l
		P = k
		Q = f
		R = N
		goto b
	}
	w = aw
	goto x
y:
	if w != 0 {
		H = w
		I = k
		J = f
		goto r
	}
	goto a
A:
	n = k + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	aA = base.B2i32(uint32(n) < uint32(f))
	if uint32(n) < uint32(f) {
		D = aA
		s = n
		t = f
		goto k
	}
	goto a
B:
	m.G0 = d + 48
	goto C
}
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, P, Q, R, S, T, r, U, V, d, s, W, X, Y, Z, aa int32
	var ab, ac, t, ad, ae, f, j, b, af, ag, u, v, ah, w, x, ai int32
	var y, z, aj, ak, A, B, al, am, an, ao, ap, C, aq, ar, D, E int32
	var as, at, F, G, H, au, k, l, av, I, J, aw, ax, ay, az, aA int32
	var g, aB, aC, aD, aE, n, o, h, K, aF, aG, aH, aI, aJ, aK, aL int32
	var L, aM, aN, p, q, aO, N, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var i, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, O, a9, ba, bb int32
	var bc int64
	_ = aP
	e = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	d = l0
	s = e
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	t = e
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	k = d
	l = s
h:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(t == I) != 0 {
		goto i
	}
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = U
	s = V
	goto d
l:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	t = ac
	goto f
g:
	ae = m.G0
	f = ae - 16
	m.G0 = f
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = c - 1
	b = Fn6052(m, j)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if af&3 == 0 {
		goto a
	}
	if j == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), j)
a:
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 52
		au = *(*int32)(unsafe.Add(a, _consts[41]))
		k = au
		l = f
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	u = ag + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = base.B2i32(v == 164)
	if v == 164 {
		goto m
	}
	w = l3
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = base.B2i32(x == 164)
	if x == 164 {
		goto o
	}
	y = l1
p:
	z = 0
	if ai == z {
		goto q
	}
	A = e
	B = e
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+381))))
	am = *(*int32)(unsafe.Add(a, uint32(w+8)))
	an = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = 0
	if ah == C {
		goto s
	}
	D = z
	E = C
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	as = 141
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(as)
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	at = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	F = al & 255
	if F == 1 {
		goto u
	}
	G = 0
v:
	if F == 255 {
		goto w
	}
	H = G
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(H)
	m.G0 = f + 16
	m.StepsLeft = c
	return b
m:
	w = l2
	goto n
o:
	y = l2
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	A = ak
	B = aj
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	D = ar
	E = aq
	goto t
u:
	G = 18
	goto v
w:
	H = 32
	goto x
i:
	J = 0
	aw = m.G1
	if aw == 2 {
		goto y
	}
	n = k
	o = 16925499
	h = l
	K = J
z:
	aF = m.G1
	if aF == 2 {
		goto A
	}
	L = J
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	q = K
D:
	aO = m.G1
	N = 0
	if base.B2i32(aO == N)|base.B2i32(L == N) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		goto l
	}
	goto j
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = aB
	o = aC
	h = aD
	K = aE
	goto z
H:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	goto b
A:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	L = aL
	goto B
C:
	aN = m.G0
	p = aN - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	q = p
	goto D
E:
	m.StepsLeft = c - 1
	aP = Fn5876(m, n, o, h)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto H
	}
	goto F
G:
	m.G0 = q + 16
	goto b
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, r int32
	var k, s, f, l, E, F, t, am, an, ao, ap, aq, ar, as, u, at int32
	var au, G, v, n, av, b, g, aw, ax, o, ay, H, I, az, aA, aB int32
	var aC, aD, p, aE, aF, aG, aH, w, x, h, J, aI, aJ, aK, aL, aM int32
	var aN, aO, K, aP, aQ, y, z, aR, L, aS, aT, N, aU, aV, aW, aX int32
	var aY, aZ, a0, q, a1, a2, a3, O, a4, P, a5, i, a6, a7, Q, a8 int32
	var R, a9, ba, S, bb, T, A, U, B, C, D, bc, V, W, bd, X int32
	var Y, be, bf, bg, bh, bi, bj, e, bk, bl, bm int32
	var bn, bo int64
	j = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	r = l0
	k = l1
	s = l2
	f = l3
	l = l4
	E = j
	F = j
	t = j
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	u = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	b = E
	g = F
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	o = r
k:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(u == H) != 0 {
		goto l
	}
	P = o
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	i = P
o:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	R = t
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = ae
	k = al
	s = af
	f = ag
	l = ah
	E = ai
	F = aj
	t = ak
	goto e
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Y
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 32
	m.StepsLeft = c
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
	au = m.G0
	G = au - 16
	m.G0 = G
	v = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = c - 1
	n = Fn6052(m, v)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if av&3 == 0 {
		goto a
	}
	if v == 0 {
		goto a
	}
	base.MemoryFill(m, n, int32(0), v)
a:
	b = n
	g = G
	goto i
j:
	if b != 0 {
		i = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 52
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	o = ax
	goto k
l:
	I = 0
	az = m.G1
	if az == 2 {
		goto s
	}
	w = o
	x = 16925499
	h = g
	J = I
t:
	aI = m.G1
	if aI == 2 {
		goto u
	}
	K = I
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	z = J
x:
	aR = m.G1
	L = 0
	if base.B2i32(aR == L)|base.B2i32(K == L) != 0 {
		goto y
	}
	N = h
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		X = o
		Y = 0
		goto b
	}
	P = O
	goto m
s:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = aE
	x = aF
	h = aG
	J = aH
	goto t
B:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	O = 0
	goto c
u:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	K = aO
	goto v
w:
	aQ = m.G0
	y = aQ - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	z = y
	goto x
y:
	m.StepsLeft = c - 1
	aS = Fn5876(m, w, x, h)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto B
	}
	N = aS
	goto z
A:
	m.G0 = z + 16
	O = N
	goto c
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = c - 1
	a7 = Fn5695(m, i, f)
	a = m.M
	c = m.StepsLeft
	Q = 1
	a8 = m.G1
	if a8 == Q {
		X = i
		Y = Q
		goto b
	}
	R = a7
	goto q
r:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	S = ba + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	bb = 125
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bb)
	T = 8
	A = *(*int32)(unsafe.Add(a, uint32(f+T)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	U = 4
	B = *(*int32)(unsafe.Add(a, uint32(f+U)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(k+T)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	bc = R | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if uint32(A) < uint32(C) {
		goto C
	}
	V = A
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	if uint32(D) < uint32(B) {
		goto E
	}
	W = B
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	bn = *(*int64)(unsafe.Add(a, uint32(s+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	m.G0 = g + 16
	m.StepsLeft = c
	return b
C:
	V = C
	goto D
E:
	W = D
	goto F
}
func Fn5715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aD, aE, aF, aG, aH, d, aI, aJ, aK, aL, aM, aN, aO, e, f int32
	var aa, ab, o, ac, p, aP, aQ, aR, aS, aT, aU, aV, q, aW, aX, ad int32
	var ae, r, k, l, aY, A, i, aZ, a0, af, ag, ah, n, s, c, t int32
	var u, v, a1, ai, a2, a3, a4, a5, a6, B, a7, a8, a9, w, C, D int32
	var ba, bb, bc, bd, be, bf, bg, bh, aj, ak, bi, bj, al, bk, bl, bm int32
	var bn, bo, bp, bq, E, br, bs, bt, am, bu, F, bv, bw, G, H, I int32
	var J, K, L, bx, an, by, bz, bA, bB, bC, bD, bE, ao, bF, bG, bH int32
	var bI, bJ, bK, bL, ap, bM, bN, j, N, bO, aq, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, ar, bX, bY, bZ, b0, b1, as, b2, b3, at, au, av, aw int32
	var ax, ay, b4, b5, O, b6, az, b7, b8, b9, ca, cb, x, cc, cd, ce int32
	var cf, P, Q, y, aA, cg, ch, ci, cj, ck, cl, cm, aB, cn, co, R int32
	var S, cp, aC, cq, cr, cs, ct, cu, cv, cw, cx, cy, z, cz, cA, cB int32
	var cC, cD, T, U, V, W, X, Y, Z, cE, cF, cG, cH, cI, cJ, g int32
	var cK, cL, cM int32
	_, _ = bP, cq
	h = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	e = l0
	f = l1
	aa = h
	ab = h
	o = h
	ac = h
	p = h
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	q = h
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	r = aa
	k = ab
	l = ac
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	n = e
	s = f
	c = r
	t = k
	u = o
	v = p
l:
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(q == ai) != 0 {
		goto m
	}
	F = u
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	G = n
	H = s
	I = c
	J = t
	K = F
	L = v
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	at = G
	au = H
	av = I
	aw = J
	ax = K
	ay = L
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	O = at
v:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
x:
	cD = m.G1
	if cD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aI
	f = aO
	aa = aJ
	ab = aK
	o = aM
	ac = aL
	p = aN
	goto f
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = Z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Y
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 28
	m.StepsLeft = b
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = aV
	goto h
i:
	aX = m.G0
	ad = aX - 16
	m.G0 = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	r = ae
	k = base.B2i32(ae == 40)
	l = ad
	goto j
k:
	if base.B2i32(k == 0)&base.B2i32(r != 163) != 0 {
		G = e
		H = f
		I = r
		J = k
		K = o
		L = p
		goto p
	}
	A = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	m.StepsLeft = b - 1
	i = Fn6052(m, A)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	if aZ&3 == 0 {
		goto b
	}
	if A == 0 {
		goto b
	}
	base.MemoryFill(m, i, int32(0), A)
b:
	if i == 0 {
		at = e
		au = f
		av = i
		aw = k
		ax = o
		ay = p
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+8)))
	n = ag
	s = ah
	c = i
	t = af
	u = e + 316
	v = ah - ag
	goto l
m:
	a2 = m.G1
	if a2 == 2 {
		goto z
	}
	w = u
	C = n
	D = v
A:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto B
	}
	aj = 0
C:
	if base.B2i32(ba == 0)|base.B2i32(aj == 0) != 0 {
		goto D
	}
	al = w
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		T = n
		U = s
		V = c
		W = t
		X = u
		Y = v
		Z = 0
		goto a
	}
	F = am
	goto n
z:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	w = a7
	C = a8
	D = a9
	goto A
G:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = w
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	am = 0
	goto c
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto C
D:
	ak = 0
	m.StepsLeft = b - 1
	bi = Fn5569(m, w, C, D, ak)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto G
	}
	al = bi
	goto E
F:
	am = al
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	bw = 42
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bw)
	m.G0 = l + 16
	m.StepsLeft = b
	return c
q:
	an = 0
	by = m.G1
	if by == 2 {
		goto H
	}
	ao = an
I:
	bF = m.G1
	if bF == 2 {
		goto J
	}
	ap = an
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	N = ao
M:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(ap == aq) != 0 {
		goto N
	}
O:
	bR = m.G1
	if bR == 0 {
		goto P
	}
Q:
	as = 1
	b2 = m.G1
	if b2 == as {
		T = G
		U = H
		V = I
		W = J
		X = K
		Y = L
		Z = as
		goto a
	}
	goto r
H:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ao = bE
	goto I
R:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ar
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ar
	goto Q
J:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ap = bL
	goto K
L:
	bN = m.G0
	j = bN - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 3765
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16838123
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(j))) = 16875983
	N = j
	goto M
N:
	m.StepsLeft = b - 1
	bP = Fn6012(m, 17843864, 16936608, N)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 20
	b5 = *(*int32)(unsafe.Add(a, _consts[41]))
	O = b5
	goto v
w:
	az = 0
	b7 = m.G1
	if b7 == 2 {
		goto S
	}
	P = O
	Q = 16925499
	y = l
	aA = az
T:
	cg = m.G1
	if cg == 2 {
		goto U
	}
	aB = az
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	S = aA
X:
	cp = m.G1
	aC = 0
	if base.B2i32(cp == aC)|base.B2i32(aB == aC) != 0 {
		goto Y
	}
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		T = O
		U = au
		V = av
		W = aw
		X = ax
		Y = ay
		Z = 2
		goto a
	}
	goto x
S:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = cc
	Q = cd
	y = ce
	aA = cf
	goto T
ab:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	goto d
U:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aB = cm
	goto V
W:
	co = m.G0
	R = co - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = y
	S = R
	goto X
Y:
	m.StepsLeft = b - 1
	cq = Fn5876(m, P, Q, y)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ab
	}
	goto Z
aa:
	m.G0 = S + 16
	goto d
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, g, v, d int32
	var n, o, R, aV, aW, aX, aY, aZ, a0, a1, p, a2, S, T, j, U int32
	var a3, w, V, a4, W, X, q, Y, x, a5, Z, aa, a6, a7, a8, a9 int32
	var ba, bb, bc, ab, bd, be, bf, bg, bh, bi, bj, ac, bk, bl, h, y int32
	var bm, ad, bn, bo, bp, bq, br, bs, bt, bu, ae, bv, bw, bx, by, bz int32
	var bA, bB, z, bC, e, bD, A, bE, bF, bG, bH, bI, bJ, bK, B, bL int32
	var af, ag, ah, bM, ai, aj, C, D, bN, ak, al, am, E, an, ao, ap int32
	var aq, F, ar, as, at, G, au, av, aw, bO, ax, bP, bQ, bR, ay, bS int32
	var bT, az, bU, bV, bW, bX, bY, aA, bZ, aB, b0, H, r, b1, c, b2 int32
	var b3, s, b4, aC, b5, b6, b7, b8, b9, t, ca, cb, cc, cd, I, J int32
	var k, aD, ce, cf, cg, ch, ci, cj, ck, aE, cl, cm, K, L, cn, aF int32
	var co, cp, aG, cq, cr, cs, ct, cu, cv, cw, u, cx, cy, cz, aH, cA int32
	var aI, cB, N, cC, cD, aJ, cE, O, P, Q, cF, cG, cH, cI, cJ, cK int32
	var i, cL, cM, cN int32
	var cO int64
	_ = bn
	l = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	g = l0
	v = l1
	d = l2
	n = l3
	o = l
	R = l
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	p = l
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	j = R
	U = l
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	w = o
	V = U
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	x = w
q:
	a5 = m.G1
	Z = 0
	if base.B2i32(a5 == Z)|base.B2i32(p == Z) != 0 {
		goto r
	}
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	z = x
u:
	bC = m.G1
	if bC != 0 {
		goto v
	}
	e = z + 4
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	aB = e
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	c = aB
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	s = g
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	aI = s
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	N = aI
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = aP
	v = aQ
	d = aR
	n = aS
	o = aT
	R = aU
	goto i
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = Q
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = j
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = a1
	goto k
l:
	S = m.G0
	T = S - 16
	m.G0 = T
	j = T
	U = S
	goto m
n:
	if o != 0 {
		aB = o
		goto z
	}
	w = g + 276
	V = n + 1
	goto o
p:
	W = w
	X = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = X - 1
	if Y == 0 {
		z = q
		goto u
	}
	if q != 0 {
		W = q
		X = Y
		goto J
	}
	x = q
	goto q
r:
	aa = 0
	a6 = m.G1
	if a6 == 2 {
		goto K
	}
	ab = aa
L:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	ac = aa
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	y = ab
P:
	bm = m.G1
	ad = 0
	if base.B2i32(bm == ad)|base.B2i32(ac == ad) != 0 {
		goto Q
	}
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
T:
	bA = m.G1
	if bA == 1 {
		O = g
		P = x
		Q = 0
		goto b
	}
	goto s
K:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = bc
	goto L
U:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + ae
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + ae
	goto T
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ac = bj
	goto N
O:
	bl = m.G0
	h = bl - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 608
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16853749
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(h))) = 16874275
	y = h
	goto P
Q:
	m.StepsLeft = b - 1
	bn = Fn6012(m, 17843864, 16936608, y)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto U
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
v:
	e = z
	goto w
x:
	A = 0
	bE = m.G1
	if bE == 2 {
		goto V
	}
	B = A
W:
	bL = m.G1
	if bL == 0 {
		goto X
	}
	ag = A
	ah = A
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
aa:
	bO = m.G1
	ax = 0
	if base.B2i32(bO == ax)|base.B2i32(B == ax) != 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
a:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(B == 1) != 0 {
		goto ae
	}
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
d:
	aA = 1
	bZ = m.G1
	if bZ == aA {
		O = g
		P = e
		Q = aA
		goto b
	}
	goto y
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = az
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	goto d
V:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	B = bK
	goto W
X:
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ag = af
	ah = base.B2i32(8 < uint32(af))
	goto Y
Z:
	if ah == 0 {
		goto ah
	}
	al = ag - 1
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	E = 16
	an = 73244475
	ao = (d ^ int32(uint32(d)>>(uint(E)%32))) * an
	ap = (int32(uint32(ao)>>(uint(E)%32)) ^ ao) * an
	aq = int32(uint32(ap)>>(uint(E)%32)) ^ ap
	F = aq
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = F & al
	as = *(*int32)(unsafe.Add(a, uint32(ar*24+am)))
	if as == 0 {
		goto a
	}
	if d == as {
		G = ar
		au = am
		goto f
	}
	at = F + 1
	if al&(aq^at) != 0 {
		F = at
		goto ai
	}
	goto a
f:
	if G == -1 {
		goto a
	}
	av = au + G*24 + 16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != -1 {
		goto aj
	}
	goto aa
ah:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	C = aj
	D = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if bN == d {
		G = D
		au = aj
		goto f
	}
	ak = D + 1
	if ai != ak {
		C = C + 24
		D = ak
		goto ak
	}
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	goto d
ab:
	m.StepsLeft = b - 1
	Fn5941(m, 16868825, 16864238, 906, 16861400)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		az = 0
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5941(m, 16868805, 16864238, 903, 16861400)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bS = m.G1
	if bS == ay {
		az = ay
		goto e
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	H = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(24)))
	m.StepsLeft = b - 1
	r = Fn6052(m, H)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(r-4))))
	if b1&3 == 0 {
		goto c
	}
	if H == 0 {
		goto c
	}
	base.MemoryFill(m, r, int32(0), H)
c:
	c = r
	goto B
C:
	if c != 0 {
		N = g
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 24
	b3 = *(*int32)(unsafe.Add(a, _consts[41]))
	s = b3
	goto D
E:
	aC = 0
	b5 = m.G1
	if b5 == 2 {
		goto al
	}
	I = s
	J = 16925499
	k = j
	aD = aC
am:
	ce = m.G1
	if ce == 2 {
		goto an
	}
	aE = aC
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	L = aD
aq:
	cn = m.G1
	aF = 0
	if base.B2i32(cn == aF)|base.B2i32(aE == aF) != 0 {
		goto ar
	}
	aG = k
as:
	cq = m.G1
	if cq == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cA = m.G1
	if cA == 1 {
		O = s
		P = c
		Q = 2
		goto b
	}
	aI = aH
	goto F
al:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	I = ca
	J = cb
	k = cc
	aD = cd
	goto am
au:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aH = 0
	goto g
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = ck
	goto ao
ap:
	cm = m.G0
	K = cm - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	L = K
	goto aq
ar:
	m.StepsLeft = b - 1
	co = Fn5876(m, I, J, k)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto au
	}
	aG = co
	goto as
at:
	m.G0 = L + 16
	aH = aG
	goto g
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	aJ = cD + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	cE = 96
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	cO = *(*int64)(unsafe.Add(a, uint32(v+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cO
	m.G0 = j + 16
	m.StepsLeft = b
	return c
}
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, aK, d, h int32
	var k, R, S, T, U, aL, aM, aN, aO, aP, aQ, aR, r, aS, aT, e int32
	var V, i, x, f, l, aU, W, s, aV, aW, aX, aY, aZ, X, a0, a1 int32
	var t, Y, a2, a3, a4, a5, a6, a7, a8, Z, a9, ba, u, b, bb, aa int32
	var ab, bc, ac, ad, bd, ae, af, be, bf, ag, ah, bg, bh, bi, bj, ai int32
	var bk, bl, aj, ak, bm, bn, bo, bp, y, z, bq, al, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, am, bA, bB, bC, an, bD, n, bE, A, B, C int32
	var ao, bF, ap, aq, ar, as, v, D, E, bG, at, bH, bI, bJ, F, G int32
	var bK, au, bL, bM, bN, bO, bP, H, bQ, bR, bS, p, q, w, bT, bU int32
	var bV, bW, bX, bY, bZ, av, b0, b1, aw, b2, ax, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, I, cc, cd, ce, cf, cg, ay, ch, ci, J, K, L int32
	var N, O, P, Q, cj, ck, cl, cm, cn, co, j, cp, cq, cr int32
	var cs int64
	_ = br
	o = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	h = l1
	k = l2
	R = o
	S = o
	T = o
	U = o
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	r = o
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	i = R
	x = S
	f = T
	l = U
i:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(r == W) != 0 {
		goto j
	}
	n = h
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	v = i
	D = f
	E = l
m:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	F = d
	G = k
q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(r == 2) != 0 {
		goto r
	}
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aE
	h = aK
	k = aF
	R = aH
	S = aG
	T = aI
	U = aJ
	goto e
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = Q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 28
	m.StepsLeft = c
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	r = aR
	goto g
h:
	aT = m.G0
	e = aT - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 164
	V = *(*int32)(unsafe.Add(a, uint32(d+180)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	i = e + 8
	x = e
	f = d + 200
	l = e + 20
	goto i
j:
	s = 0
	aV = m.G1
	if aV == 2 {
		goto u
	}
	t = d
	Y = s
v:
	a2 = m.G1
	if a2 == 2 {
		goto w
	}
	Z = s
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	y = t
	z = Y
z:
	bq = m.G1
	al = 0
	if base.B2i32(bq == al)|base.B2i32(Z == al) != 0 {
		goto A
	}
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = m.G1
	if bD == 1 {
		J = d
		K = h
		L = k
		N = i
		O = f
		P = l
		Q = 0
		goto a
	}
	n = an
	goto k
u:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	t = a0
	Y = a1
	goto v
D:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = z
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	an = 0
	goto b
w:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = a8
	goto x
y:
	ba = m.G0
	u = ba - 16
	m.G0 = u
	m.StepsLeft = c - 1
	b = Fn6054(m, 1, 52)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(u))) = 52
		bp = *(*int32)(unsafe.Add(a, _consts[41]))
		y = bp
		z = u
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = bb + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = base.B2i32(ab == 164)
	if ab == 164 {
		goto E
	}
	ac = i
F:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = base.B2i32(ad == 164)
	if ad == 164 {
		goto G
	}
	ae = h
H:
	af = 0
	if bd == af {
		goto I
	}
	ag = s
	ah = s
J:
	bg = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ai = 0
	if bc == ai {
		goto K
	}
	aj = af
	ak = ai
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	bm = 143
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bm)
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bn)
	cs = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	m.G0 = u + 16
	an = b
	goto b
E:
	ac = f
	goto F
G:
	ae = f
	goto H
I:
	be = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ag = bf
	ah = be
	goto J
K:
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aj = bl
	ak = bk
	goto L
A:
	m.StepsLeft = c - 1
	br = Fn6012(m, y, 16925499, z)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto D
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(d+208)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(B != 151)&base.B2i32(B != 24) == 0 {
		goto M
	}
	aq = A
	ar = B
	as = l
N:
	if k != 0 {
		goto O
	}
P:
	v = aq
	D = ar
	E = as
	goto m
M:
	C = A - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bF = base.B2i32(ao == 64)
	if ao == 64 {
		goto Q
	}
	ap = A
R:
	aq = ap
	ar = C
	as = bF
	goto N
Q:
	ap = C
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	goto P
n:
	m.StepsLeft = c - 1
	Fn5627(m, d)
	a = m.M
	c = m.StepsLeft
	at = 1
	bH = m.G1
	if bH == at {
		J = d
		K = n
		L = k
		N = v
		O = D
		P = E
		Q = at
		goto a
	}
	goto o
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+192)))
	F = bJ
	G = n + 40
	goto q
r:
	au = 0
	bL = m.G1
	if bL == 2 {
		goto S
	}
	p = G
	q = F
	w = v
T:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	av = au
V:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto W
	}
	aw = base.B2i32(uint32(q) <= uint32(w))
X:
	if base.B2i32(b0 == 0)&aw == 0 {
		goto Y
	}
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
c:
	cf = m.G1
	if cf == 1 {
		J = F
		K = n
		L = G
		N = v
		O = D
		P = E
		Q = 2
		goto a
	}
	goto s
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	bR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	p = bQ
	q = bR
	w = bS
	goto T
ab:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = w
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	goto c
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	av = bZ
	goto V
W:
	aw = au
	goto X
Y:
	b2 = m.G1
	ax = 0
	if base.B2i32(b2 == ax)|base.B2i32(av == ax) != 0 {
		goto ac
	}
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = c - 1
	Fn5941(m, 16854282, 16864318, 19, 16788098)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w - q
	goto c
t:
	ay = n + 2
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	ci = ch | 16
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(ci)
	m.G0 = x + 32
	m.StepsLeft = c
	return n
}
func Fn5806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, at, au, av, aw, ax, f, ay, az, aA, aB, aC, aD, n, o, O int32
	var P, Q, R, aE, aF, aG, aH, aI, aJ, aK, i, aL, aM, d, c, p int32
	var q, C, aN, S, aO, aP, aQ, aR, r, s, j, k, aS, T, aT, aU int32
	var U, t, u, aV, aW, aX, D, aY, aZ, a0, V, W, E, X, Y, F int32
	var Z, aa, ab, ac, G, ad, H, a1, ae, af, a2, a3, a4, v, ag, a5 int32
	var a6, I, ah, g, a7, a8, a9, ai, J, aj, ak, ba, K, al, am, an int32
	var bb, bc, ao, bd, L, be, w, bf, ap, N, aq, bg, ar, bh, bi, as int32
	var bj, bk, x, y, z, A, B, bl, bm, bn, bo, bp, bq, h, br, bs int32
	var bt int32
	var e int64
	l = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	n = l0
	o = l1
	O = l2
	P = l
	Q = l
	R = l
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	i = l
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	c = O
	p = P
	q = Q
	C = R
i:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(i == S) != 0 {
		goto j
	}
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	r = n
	s = o
	j = p
	k = q
m:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	t = r
	u = s
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
	D = u
s:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = ay
	o = aD
	O = az
	P = aA
	Q = aB
	R = aC
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = B
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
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
	i = aK
	goto g
h:
	aM = m.G0
	d = aM - 480
	m.G0 = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	c = d
	p = d + 72
	q = d + 16
	C = d + 12
	goto i
j:
	m.StepsLeft = b - 1
	Fn5823(m, n, o, p, q, C)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		x = n
		y = o
		z = p
		A = q
		B = 0
		goto a
	}
	goto k
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+72)))
	aR = *(*int32)(unsafe.Add(a, uint32(c+76)))
	r = c + 84
	s = aQ
	j = aR
	k = c + 16
	goto m
n:
	m.StepsLeft = b - 1
	Fn5618(m, r, s, j, k)
	a = m.M
	b = m.StepsLeft
	T = 1
	aT = m.G1
	if aT == T {
		x = r
		y = s
		z = j
		A = k
		B = T
		goto a
	}
	goto o
p:
	U = c + 84
	t = U
	u = U
	goto q
r:
	m.StepsLeft = b - 1
	aW = Fn5626(m, u)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		x = t
		y = u
		z = j
		A = k
		B = 2
		goto a
	}
	D = aW
	goto s
t:
	m.StepsLeft = b - 1
	Fn5525(m, t, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		x = t
		y = D
		z = j
		A = k
		B = 3
		goto a
	}
	goto u
v:
	V = 0
	m.StepsLeft = b - 1
	Fn5587(m, c+388)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5593(m, c+348)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5593(m, c+336)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c+308)))
	if W != 0 {
		goto w
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c+320)))
	if Y != 0 {
		goto y
	}
z:
	aa = c + 400
	ab = c + 412
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		goto A
	}
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn6053(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(c+428)))
	m.StepsLeft = b - 1
	Fn6053(m, a6)
	a = m.M
	b = m.StepsLeft
	I = c + 360
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if ah != 0 {
		goto C
	}
D:
	J = c + 260
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 4 <= uint32(aj) {
		goto E
	}
F:
	bb = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if bb == 2 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn5587(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, c+40)
	a = m.M
	b = m.StepsLeft
	ao = c + 52
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bd != 0 {
		goto I
	}
J:
	bk = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn6053(m, bk)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 480
	m.StepsLeft = b
	return 2
w:
	E = W
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn6053(m, E)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		E = X
		goto K
	}
	goto x
y:
	F = Y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn6053(m, F)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		F = Z
		goto L
	}
	goto z
A:
	G = ac
	ad = V
	H = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ae = *(*int32)(unsafe.Add(a, uint32(a1+H)))
	af = ae & 1073741823
	if af == 0 {
		v = G
		goto b
	}
	if ae&-1073741824 != 1073741824 {
		v = G
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+404)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+af<<3-8)))
	m.StepsLeft = b - 1
	Fn6053(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = a4
b:
	ag = ad + 1
	if uint32(ag) < uint32(v) {
		G = v
		ad = ag
		H = H + 8
		goto M
	}
	goto B
C:
	g = ah
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a8 != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn5524(m, g+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, g)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if ai != 0 {
		g = ai
		goto N
	}
	goto D
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	m.StepsLeft = b - 1
	Fn6053(m, a9)
	a = m.M
	b = m.StepsLeft
	goto P
E:
	ak = c + 112
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = ba
	al = aj
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(K+32)))
	m.StepsLeft = b - 1
	Fn6053(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 3 < uint32(an) {
		K = am
		al = an
		goto Q
	}
	goto F
G:
	bc = *(*int32)(unsafe.Add(a, uint32(c+72)))
	m.StepsLeft = b - 1
	Fn6053(m, bc)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	L = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+56)))
	w = be + L*12
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if bf != 0 {
		goto S
	}
c:
	bi = *(*int32)(unsafe.Add(a, uint32(w+4)))
	m.StepsLeft = b - 1
	Fn6053(m, bi)
	a = m.M
	b = m.StepsLeft
	as = L + 1
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(as) < uint32(bj) {
		L = as
		goto R
	}
	goto J
S:
	ap = 0
	N = ap
	aq = ap
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w+4)))
	m.StepsLeft = b - 1
	Fn5587(m, bg+N)
	a = m.M
	b = m.StepsLeft
	ar = aq + 1
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ar) < uint32(bh) {
		N = N + 12
		aq = ar
		goto T
	}
	goto c
	goto c
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, n, o, O int32
	var P, Q, R, aF, aG, aH, aI, aJ, aK, aL, i, aM, aN, d, c, p int32
	var q, C, aO, S, aP, aQ, aR, aS, r, s, j, k, aT, T, aU, aV int32
	var U, t, u, aW, aX, aY, D, aZ, a0, a1, a2, V, W, E, X, Y int32
	var F, Z, aa, ab, ac, G, ad, H, a3, ae, af, a4, a5, a6, v, ag int32
	var a7, a8, I, ah, g, a9, ba, bb, ai, J, aj, ak, bc, K, al, am int32
	var an, bd, be, ao, bf, L, bg, w, bh, ap, N, aq, bi, ar, bj, bk int32
	var as, bl, bm, at, x, y, z, A, B, bn, bo, bp, bq, br, bs, h int32
	var bt, bu, bv int32
	var e int64
	l = 0
	au = m.G1
	if au == 2 {
		goto c
	}
	n = l0
	o = l1
	O = l2
	P = l
	Q = l
	R = l
d:
	aF = m.G1
	if aF == 2 {
		goto e
	}
	i = l
f:
	aM = m.G1
	if aM == 0 {
		goto g
	}
	c = O
	p = P
	q = Q
	C = R
h:
	aO = m.G1
	S = 0
	if base.B2i32(aO == S)|base.B2i32(i == S) != 0 {
		goto i
	}
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	r = n
	s = o
	j = p
	k = q
l:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	t = r
	u = s
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	D = u
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 3) != 0 {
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
c:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = az
	o = aE
	O = aA
	P = aB
	Q = aC
	R = aD
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = b
	return 0
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto f
g:
	aN = m.G0
	d = aN - 480
	m.G0 = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	c = d
	p = d + 72
	q = d + 16
	C = d + 12
	goto h
i:
	m.StepsLeft = b - 1
	Fn5823(m, n, o, p, q, C)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		x = n
		y = o
		z = p
		A = q
		B = 0
		goto a
	}
	goto j
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c+72)))
	aS = *(*int32)(unsafe.Add(a, uint32(c+76)))
	r = c + 84
	s = aR
	j = aS
	k = c + 16
	goto l
m:
	m.StepsLeft = b - 1
	Fn5618(m, r, s, j, k)
	a = m.M
	b = m.StepsLeft
	T = 1
	aU = m.G1
	if aU == T {
		x = r
		y = s
		z = j
		A = k
		B = T
		goto a
	}
	goto n
o:
	U = c + 84
	t = U
	u = U
	goto p
q:
	m.StepsLeft = b - 1
	aX = Fn5626(m, u)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		x = t
		y = u
		z = j
		A = k
		B = 2
		goto a
	}
	D = aX
	goto r
s:
	m.StepsLeft = b - 1
	Fn5525(m, t, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		x = t
		y = D
		z = j
		A = k
		B = 3
		goto a
	}
	goto t
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	V = 0
	m.StepsLeft = b - 1
	Fn5587(m, c+388)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5593(m, c+348)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5593(m, c+336)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c+308)))
	if W != 0 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c+320)))
	if Y != 0 {
		goto x
	}
y:
	aa = c + 400
	ab = c + 412
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		goto z
	}
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn6053(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(c+428)))
	m.StepsLeft = b - 1
	Fn6053(m, a8)
	a = m.M
	b = m.StepsLeft
	I = c + 360
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if ah != 0 {
		goto B
	}
C:
	J = c + 260
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 4 <= uint32(aj) {
		goto D
	}
E:
	bd = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if bd == 2 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn5587(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, c+40)
	a = m.M
	b = m.StepsLeft
	ao = c + 52
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bf != 0 {
		goto H
	}
I:
	bm = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn6053(m, bm)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 480
	if a2 != 0 {
		goto J
	}
	at = 6
K:
	m.StepsLeft = b
	return at
v:
	E = W
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn6053(m, E)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		E = X
		goto L
	}
	goto w
x:
	F = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn6053(m, F)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		F = Z
		goto M
	}
	goto y
z:
	G = ac
	ad = V
	H = V
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ae = *(*int32)(unsafe.Add(a, uint32(a3+H)))
	af = ae & 1073741823
	if af == 0 {
		v = G
		goto b
	}
	if ae&-1073741824 != 1073741824 {
		v = G
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+404)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+af<<3-8)))
	m.StepsLeft = b - 1
	Fn6053(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = a6
b:
	ag = ad + 1
	if uint32(ag) < uint32(v) {
		G = v
		ad = ag
		H = H + 8
		goto N
	}
	goto A
B:
	g = ah
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ba != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn5524(m, g+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, g)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if ai != 0 {
		g = ai
		goto O
	}
	goto C
P:
	bb = *(*int32)(unsafe.Add(a, uint32(g+12)))
	m.StepsLeft = b - 1
	Fn6053(m, bb)
	a = m.M
	b = m.StepsLeft
	goto Q
D:
	ak = c + 112
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = bc
	al = aj
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(K+32)))
	m.StepsLeft = b - 1
	Fn6053(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 3 < uint32(an) {
		K = am
		al = an
		goto R
	}
	goto E
F:
	be = *(*int32)(unsafe.Add(a, uint32(c+72)))
	m.StepsLeft = b - 1
	Fn6053(m, be)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	L = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+56)))
	w = bg + L*12
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if bh != 0 {
		goto T
	}
U:
	bk = *(*int32)(unsafe.Add(a, uint32(w+4)))
	m.StepsLeft = b - 1
	Fn6053(m, bk)
	a = m.M
	b = m.StepsLeft
	as = L + 1
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(as) < uint32(bl) {
		L = as
		goto S
	}
	goto I
T:
	ap = 0
	N = ap
	aq = ap
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w+4)))
	m.StepsLeft = b - 1
	Fn5587(m, bi+N)
	a = m.M
	b = m.StepsLeft
	ar = aq + 1
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ar) < uint32(bj) {
		N = N + 12
		aq = ar
		goto V
	}
	goto U
J:
	at = 0
	goto K
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, F, G, H, I, h, J, K, L, N, i, e, j, s, O int32
	var P, Q, R, S, T, U, q, V, W, t, d, u, X, k, Y, v int32
	var Z, aa, f, ab, l, w, ac, ad, n, ae, af, x, ag, g, ah, y int32
	var ai, r, aj, z, c, ak, A, B, al, am, an, ao, ap, aq, o, ar int32
	var as, at int32
	var C, D int64
	p = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	i = l0
	e = l1
	j = l2
	s = p
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	q = p
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	d = s
	u = p
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	k = e
k:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(q == v) != 0 {
		goto l
	}
	f = k
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	w = f
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	n = w
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	g = n
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	y = g
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
w:
	r = y
b:
	aj = m.G1
	if aj != 0 {
		goto x
	}
	z = -1
y:
	c = z
a:
	ak = m.G1
	if ak == 0 {
		goto z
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
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = J
	e = K
	j = L
	s = N
	goto e
c:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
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
	q = U
	goto g
h:
	W = m.G0
	t = W - 32
	m.G0 = t
	d = t
	u = e - 1
	goto i
j:
	switch u {
	case 0:
		c = e
		goto a
	case 1:
		goto A
	case 2:
	case 3:
		w = e
		goto o
	default:
		y = e
		goto u
	}
	k = d + 8
	goto k
A:
	c = 0
	goto a
l:
	m.StepsLeft = b - 1
	Z = Fn5907(m, i, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = k
		B = 0
		goto c
	}
	f = Z
	goto m
n:
	if f != 0 {
		goto B
	}
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	D = C & 64
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if C&16386 != 0 {
		goto C
	}
	if D != 0 {
		goto D
	}
	c = l | 134217728
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[50])) = f
	r = f
	goto b
C:
	if D == 0 {
		c = l | 67108864
		goto a
	}
	c = l | 335544320
	goto a
D:
	c = l | 268435456
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j + 4
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	n = ad & 4095
	goto q
r:
	m.StepsLeft = b - 1
	af = Fn5908(m, i, n)
	a = m.M
	b = m.StepsLeft
	x = 1
	ag = m.G1
	if ag == x {
		A = n
		B = x
		goto c
	}
	g = af
	goto s
t:
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[50])) = g
		r = g
		goto b
	}
	c = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	goto w
x:
	z = r
	goto y
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn5899(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, c, I, J, K, L, l, n, u, v, N int32
	var O, P, Q, R, S, T, w, U, V, o, e, p, f, W, x, X int32
	var Y, Z, aa, ab, g, ac, ad, ae, h, q, r, af, ag, ah, ai, aj int32
	var ak, al, am, y, an, ao, z, ap, aq, ar, as, at, au, av, i, aw int32
	var ax, ay, A, az, j, aA, B, aB, aC, aD, aE, aF, aG, d, aH, aI int32
	var aJ int32
	var aK, s, aL, t, aM, C int64
	k = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	l = l0
	s = l1
	n = l2
	u = k
	v = k
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	w = k
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = n
	p = u
	f = v
g:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(w == x) != 0 {
		goto h
	}
	j = e
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 24
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = I
	s = aK
	n = J
	u = L
	v = K
	goto c
k:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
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
	w = T
	goto e
f:
	V = m.G0
	o = V - 16
	m.G0 = o
	e = n & 255
	p = o + 8
	f = o
	goto g
h:
	X = m.G1
	if X == 2 {
		goto l
	}
	h = l
	q = p
	r = e
	t = s
m:
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto n
	}
	y = 0
o:
	if base.B2i32(af == 0)|base.B2i32(y == 0) != 0 {
		goto p
	}
	z = h
q:
	ap = m.G1
	if ap == 0 {
		A = z & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto k
	}
	j = A
	goto i
l:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int64)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = ac
	q = ae
	r = ad
	t = aL
	goto m
r:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 20
	A = 0
	goto a
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	y = am
	goto o
p:
	m.StepsLeft = b - 1
	an = m.Wasi_snapshot_preview1.Fd_seek(m, h, t, r, q)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto r
	}
	z = an
	goto q
j:
	if j != 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	C = aM
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
s:
	if j == 76 {
		goto u
	}
	B = j
v:
	*(*int32)(unsafe.Add(a, _consts[50])) = B
	C = -1
	goto t
u:
	B = 70
	goto v
}
func Fn5963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var Z, f, j, A, o, g, B, C, k, p, D int32
	var c, E, F, G, H, I, J, K, aa, ab, q, r, L, N, O, P int64
	var Q, R, S, T, h, s, e, t, U, u, l, v, i, w, d, x int64
	var n, y, V, z, ac, ad, W, X, Y int64
	Z = m.G0
	f = Z - 640
	m.G0 = f
	j = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		c = *(*int64)(unsafe.Add(a, uint32(l1+j)))
		E = 56
		F = 65280
		G = 40
		H = 16711680
		I = 24
		J = 4278190080
		K = 8
		*(*int64)(unsafe.Add(a, uint32(j+f))) = c<<(uint(E)%64) | c&F<<(uint(G)%64) | (c&H<<(uint(I)%64) | c&J<<(uint(K)%64)) | (int64(uint64(c)>>(uint(K)%64))&J | int64(uint64(c)>>(uint(I)%64))&H | (int64(uint64(c)>>(uint(G)%64))&F | int64(uint64(c)>>(uint(E)%64))))
		A = j + 8
		if A != 128 {
			j = A
			continue
		}
		break
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = o + f
		aa = *(*int64)(unsafe.Add(a, uint32(g)))
		ab = *(*int64)(unsafe.Add(a, uint32(g+72)))
		q = *(*int64)(unsafe.Add(a, uint32(g+112)))
		B = 8
		r = *(*int64)(unsafe.Add(a, uint32(g+B)))
		*(*int64)(unsafe.Add(a, uint32(g+128))) = aa + (ab + (base.I64_rotl(q, int64(45)) ^ base.I64_rotl(q, int64(3)) ^ int64(uint64(q)>>6))) + (base.I64_rotl(r, int64(63)) ^ base.I64_rotl(r, int64(56)) ^ int64(uint64(r)>>7))
		C = o + B
		if C != 512 {
			o = C
			continue
		}
		break
		break
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = S
	t = P
	u = L
	v = R
	w = N
	x = T
	y = O
	z = Q
	p = 0
	h = s
	e = t
	U = u
	l = v
	i = w
	d = x
	n = y
	V = z
	k = p
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ac = *(*int64)(unsafe.Add(a, uint32(k+f)))
		ad = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
		W = ac + (ad + (U + (base.I64_rotl(e, int64(50)) ^ base.I64_rotl(e, int64(46)) ^ base.I64_rotl(e, int64(23))) + ((i^n)&e ^ i)))
		X = W + (l&(h|d) | d&h + (base.I64_rotl(d, int64(36)) ^ base.I64_rotl(d, int64(30)) ^ base.I64_rotl(d, int64(25))))
		Y = W + V
		D = k + 8
		if D != 640 {
			s = d
			t = Y
			u = i
			v = h
			w = n
			x = X
			y = e
			z = l
			p = D
			h = s
			e = t
			U = u
			l = v
			i = w
			d = x
			n = y
			V = z
			k = p
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i + L
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = n + N
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e + O
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Y + P
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l + Q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h + R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d + S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X + T
	m.G0 = f + 640
	m.StepsLeft = b
	return
}
