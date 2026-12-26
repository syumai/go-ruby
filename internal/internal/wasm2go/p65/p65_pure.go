package p65

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p55"
	"math"
	"unsafe"
)

func Fn141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a8, a9, ba, bb, bc, e, bd, be, bf, bg, bh, bi, k, B, l int32
	var n, an, U, bj, bk, bl, bm, bn, bo, bp, f, bq, br, ao, c, bs int32
	var ap, bt, bu, d, bv, aq, ar, as, at, au, C, D, E, bw, av, bx int32
	var by, bz, bA, bB, o, bC, bD, bE, bF, bG, V, W, X, F, aw, bH int32
	var bI, bJ, bK, bL, bM, bN, ax, bO, bP, G, bQ, H, bR, ay, bS, bT int32
	var az, bU, bV, bW, bX, bY, bZ, b0, p, b1, b2, b3, aA, aB, b4, aC int32
	var b5, b6, b7, b8, g, h, q, b9, Y, ca, cb, cc, cd, ce, I, cf int32
	var cg, ch, ci, J, Z, aD, aE, cj, ck, cl, cm, cn, co, cp, aF, cq int32
	var cr, cs, aa, ab, ct, aG, cu, cv, aH, cw, cx, cy, cz, cA, cB, cC int32
	var K, cD, cE, cF, aI, cG, r, cH, cI, aJ, aK, cJ, ac, cK, cL, cM int32
	var cN, cO, L, cP, cQ, cR, cS, ad, ae, aL, aM, cT, cU, cV, cW, cX int32
	var cY, cZ, aN, c0, c1, N, c2, O, af, ag, c3, aO, aP, c4, c5, aQ int32
	var c6, c7, c8, c9, da, db, dc, P, dd, de, df, aR, dg, aS, dh, aT int32
	var i, di, aU, aV, s, aW, ah, aX, aY, ai, aZ, dj, aj, ak, dk, dl int32
	var dm, dn, do, dp, dq, dr, Q, ds, dt, du, dv, dw, dx, dy, dz, a0 int32
	var dA, dB, dC, dD, dE, dF, dG, dH, a1, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, R, dQ, t, dR, a2, a3, u, a4, al, a5, a6, am, a7, S, dS int32
	var v, w, x, y, z, A, dT, dU, dV, dW, dX, dY, j, dZ, d0, d1 int32
	_ = dA
	T = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	k = l0
	B = l1
	l = l2
	n = l3
	an = T
	U = T
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	f = T
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	c = an
n:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(f == ap) != 0 {
		goto o
	}
	d = U
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	C = k
	D = B
	E = n
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	aC = C
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	g = aC
	h = D
	q = l
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	r = E
x:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto y
	}
	aJ = base.B2i32(g == 0)
z:
	if aJ != 0 {
		goto A
	}
	aK = 1
B:
	if aK != 0 {
		goto C
	}
	R = r
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
F:
	S = R
c:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = bd
	B = bi
	l = be
	n = bf
	an = bg
	U = bh
	goto j
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = A
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = z
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto l
m:
	br = m.G0
	ao = br - 560
	m.G0 = ao
	c = ao
	goto n
o:
	m.StepsLeft = b - 1
	bt = Fn1043(m, k, 17107704)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = k
		w = B
		x = l
		y = n
		z = U
		A = 0
		goto a
	}
	d = bt
	goto p
q:
	if n&-3 != 0 {
		goto H
	}
	aq = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2199023255552
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar != 0 {
		goto J
	}
	as = 1024
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	at = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	au = c + 4
	C = au
	D = au
	E = at
	goto r
H:
	aq = n
	goto I
J:
	as = ar
	goto K
s:
	av = 0
	bx = m.G1
	if bx == 2 {
		goto L
	}
	V = 84
	W = C
	X = 85
	F = D
	aw = av
M:
	bH = m.G1
	if bH == 2 {
		goto N
	}
	ax = av
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	H = aw
Q:
	bR = m.G1
	ay = 0
	if base.B2i32(bR == ay)|base.B2i32(ax == ay) != 0 {
		goto R
	}
	az = F
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	b4 = m.G1
	if b4 == aB {
		v = C
		w = D
		x = l
		y = E
		z = d
		A = aB
		goto a
	}
	aC = aA
	goto t
L:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	V = bC
	W = bD
	X = bE
	F = bF
	aw = bG
	goto M
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = H
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aA = 0
	goto e
N:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = bN
	goto O
P:
	bP = m.G0
	G = bP - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	H = G
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn1158(m, V, W, X, F, H)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto U
	}
	az = bS
	goto S
T:
	m.G0 = H + 16
	aA = az
	goto e
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = b8
	h = b6
	q = b7
	goto v
w:
	Y = 0
	ca = m.G1
	if ca == 2 {
		goto V
	}
	J = h
	Z = q
	aD = Y
	aE = Y
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	aF = Y
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	aa = aD
	ab = aE
aa:
	ct = m.G1
	aG = 0
	if base.B2i32(ct == aG)|base.B2i32(aF == aG) != 0 {
		goto ab
	}
	aH = J
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		v = g
		w = h
		x = q
		y = E
		z = d
		A = 2
		goto a
	}
	r = aI
	goto x
V:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cf
	Z = cg
	aD = ci
	aE = ch
	goto W
ae:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aa
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aI = 0
	goto f
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aF = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = cs
	ab = cr
	goto aa
ab:
	m.StepsLeft = b - 1
	cu = Fn3998(m, aa, J, Z, ab)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ae
	}
	aH = cu
	goto ac
ad:
	aI = aH
	goto f
y:
	aJ = h
	goto z
A:
	aK = cH
	goto B
C:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
	aS = g
ag:
	dh = m.G1
	if dh == 0 {
		goto ah
	}
	aj = aS
	ak = r
ai:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
ak:
	dO = m.G1
	if dO == 0 {
		goto al
	}
	R = ak
	goto D
af:
	ac = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	ad = g
	ae = r
	aL = ac
	aM = ac
an:
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	aN = ac
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	O = ae
	af = aL
	ag = aM
ar:
	c3 = m.G1
	aO = 0
	if base.B2i32(c3 == aO)|base.B2i32(aN == aO) != 0 {
		goto as
	}
	aQ = O
at:
	c6 = m.G1
	if c6 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		v = g
		w = h
		x = q
		y = r
		z = d
		A = 3
		goto a
	}
	aS = aR
	goto ag
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ad = cP
	ae = cQ
	aL = cS
	aM = cR
	goto an
av:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ad
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = af
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	aR = 0
	goto g
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aN = cZ
	goto ap
aq:
	c1 = m.G0
	N = c1 - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	c2 = *(*int32)(unsafe.Add(a, _consts[3]))
	O = c2
	af = N + 12
	ag = N
	goto ar
as:
	aP = 1
	m.StepsLeft = b - 1
	c4 = Fn5004(m, ad, O, aP, af)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aP {
		goto av
	}
	aQ = c4
	goto at
au:
	m.G0 = ag + 16
	aR = aQ
	goto g
ah:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i == aT {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if di != 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	if aU != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn6053(m, i)
	a = m.M
	b = m.StepsLeft
b:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aj = dj
	ak = i
	goto ai
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(aU+552)))
	m.StepsLeft = b - 1
	s = Fn6057(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, i)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto b
	}
	aW = aV + 4
	ah = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ah) < uint32(s) {
		goto ax
	}
	aX = s
ay:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ah - aX
	aY = aV + 632
	ai = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(ai) < uint32(s) {
		goto az
	}
	aZ = s
aA:
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai - aZ
	goto b
ax:
	aX = ah
	goto ay
az:
	aZ = ai
	goto aA
aj:
	dl = m.G1
	if dl == 2 {
		goto aB
	}
	Q = aj
aC:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aD
	}
	a0 = 0
aE:
	if base.B2i32(ds == 0)|base.B2i32(a0 == 0) != 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		v = aj
		w = h
		x = q
		y = ak
		z = d
		A = 4
		goto a
	}
	goto ak
aB:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Q = dr
	goto aC
aH:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + a1
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Q
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a1
	goto h
aD:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a0 = dz
	goto aE
aF:
	m.StepsLeft = b - 1
	dA = Fn1902(m, Q, Q)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aH
	}
	goto aG
al:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = dP
	goto c
E:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if t == 0 {
		S = R
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dR != 0 {
		S = R
		goto c
	}
	if t == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a2 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn6053(m, t)
	a = m.M
	b = m.StepsLeft
d:
	goto F
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+552)))
	m.StepsLeft = b - 1
	u = Fn6057(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, t)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto d
	}
	a4 = a3 + 4
	al = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(al) < uint32(u) {
		goto aJ
	}
	a5 = u
aK:
	*(*int32)(unsafe.Add(a, uint32(a4))) = al - a5
	a6 = a3 + 632
	am = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(am) < uint32(u) {
		goto aL
	}
	a7 = u
aM:
	*(*int32)(unsafe.Add(a, uint32(a6))) = am - a7
	goto d
aJ:
	a5 = al
	goto aK
aL:
	a7 = am
	goto aM
G:
	m.G0 = c + 560
	m.StepsLeft = b
	return S
}
func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, d, p, g, k, R, S, T, q, r, s, aD, aE, aF, aG, aH int32
	var aI, aJ, l, aK, U, h, K, aL, aM, aN, L, aO, N, t, aP, V int32
	var aQ, aR, aS, aT, aU, W, aV, aW, O, u, aX, aY, aZ, a0, a1, a2 int32
	var a3, P, a4, X, a5, a6, Q, a7, a8, Y, a9, Z, aa, ba, bb, bc int32
	var bd, be, bf, ab, bg, bh, bi, bj, bk, ac, bl, bm, ad, v, bn, w int32
	var n, bo, bp, ae, bq, af, br, x, bs, ag, ah, ai, y, z, aj, i int32
	var o, bt, bu, bv, ak, A, bw, B, bx, al, by, bz, bA, bB, bC, bD int32
	var bE, C, bF, am, bG, an, f, bH, D, E, F, G, H, I, J, bI int32
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	_, _, _ = a8, bz, bC
	j = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	d = l0
	p = l1
	g = l2
	k = l3
	R = j
	S = j
	T = j
	q = j
	r = j
	s = j
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	l = j
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	h = S
	K = T
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	N = R
	t = K
l:
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(l == V) != 0 {
		goto m
	}
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	w = N
	n = t
p:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	af = w
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	ag = af
	ah = h
	ai = q
	y = r
	z = s
t:
	aj = ag
	i = ah
	o = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt == 0 {
		goto v
	}
	B = aj
w:
	bx = m.G1
	al = 0
	if z&base.B2i32(bx == al) == al {
		goto x
	}
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	am = i
C:
	bG = m.G1
	if bG != 0 {
		goto D
	}
	an = g
E:
	f = an
a:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = at
	p = aC
	g = au
	k = av
	R = aw
	S = ax
	T = ay
	q = az
	r = aA
	s = aB
	goto f
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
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
	U = 0
	h = U
	K = base.B2i32(g <= U)
	goto j
k:
	if K != 0 {
		f = h
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aM&32 != 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	L = aN
H:
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	N = L
	t = aO
	goto l
G:
	L = d + 8
	goto H
m:
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	O = k
	u = t
J:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	P = 0
L:
	a4 = m.G1
	X = 0
	if base.B2i32(a4 == X)|base.B2i32(P == X) != 0 {
		goto M
	}
	Q = u
N:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(P == 1) != 0 {
		goto O
	}
c:
	bj = m.G1
	if bj == 1 {
		D = N
		E = h
		F = t
		G = q
		H = r
		I = s
		J = 0
		goto b
	}
	goto n
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	O = aV
	u = aW
	goto J
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = O
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto c
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	P = a3
	goto L
M:
	m.StepsLeft = b - 1
	a5 = Fn604(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		Z = u
		aa = 0
		goto d
	}
	Q = a5
	goto N
O:
	m.StepsLeft = b - 1
	a8 = Fn626(m, O, Q)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a9 = m.G1
	if a9 == Y {
		Z = Q
		aa = Y
		goto d
	}
	goto c
o:
	ac = d + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bl&32 != 0 {
		goto P
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = bm
Q:
	v = *(*int32)(unsafe.Add(a, uint32(ad)))
	if v == 0 {
		f = h
		goto a
	}
	if v&3 != 0 {
		f = h
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn&31 != 5 {
		f = h
		goto a
	}
	w = v
	n = ac
	goto p
P:
	ad = ac
	goto Q
q:
	m.StepsLeft = b - 1
	bp = Fn4079(m, k, w)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		D = w
		E = h
		F = n
		G = q
		H = r
		I = s
		J = ae
		goto b
	}
	af = bp
	goto r
s:
	x = 1
	bs = base.B2i32(g == x)
	if g == x {
		f = x
		goto a
	}
	ag = bs
	ah = x
	ai = 4
	y = d + 16
	z = base.B2i32(p == 2)
	goto t
v:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bu&32 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = bv
S:
	A = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if A == 0 {
		f = i
		goto a
	}
	if A&3 != 0 {
		f = i
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if bw&31 != 5 {
		f = i
		goto a
	}
	B = A
	goto w
R:
	ak = n
	goto S
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	goto y
T:
	m.StepsLeft = b - 1
	bz = Fn4079(m, k, p)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		D = B
		E = i
		F = n
		G = o
		H = y
		I = z
		J = 2
		goto b
	}
	goto U
z:
	m.StepsLeft = b - 1
	bC = Fn4079(m, k, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		D = B
		E = i
		F = n
		G = o
		H = y
		I = z
		J = 3
		goto b
	}
	goto A
B:
	C = i + 1
	bF = base.B2i32(C != g)
	if C != g {
		aj = bF
		i = C
		o = o + 4
		goto u
	}
	am = C
	goto C
D:
	an = am
	goto E
F:
	m.StepsLeft = b
	return f
}
func Fn219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aL, aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, u, k, aa, ab, ac, ad, ae, af, ag, ah, a0, a1, a2, a3, a4 int32
	var a5, a6, l, a7, L, ai, aj, ak, al, v, N, h, am, an, f, i int32
	var w, x, a8, ao, O, P, a9, Q, ba, R, S, n, y, bb, bc, bd int32
	var be, ap, T, bf, aq, bg, bh, U, bi, z, bj, ar, bk, bl, j, A int32
	var B, bm, bn, g, bo, C, bp, bq, br, bs, bt, o, bu, bv, bw, bx int32
	var by, p, q, as, at, au, bz, bA, bB, bC, bD, bE, bF, V, bG, bH int32
	var av, D, E, r, bI, aw, bJ, ax, bK, bL, s, bM, W, bN, bO, X int32
	var bP, bQ, ay, Y, bR, az, aA, aB, bS, aC, aD, aE, bT, bU, bV, bW int32
	var bX, bY, t, bZ, b0, b1, aF, b2, Z, b3, F, b4, G, b5, aG, b6 int32
	var b7, b8, aH, aI, aJ, aK, b9, H, I, J, K, ca, cb, cc, cd, ce int32
	var cf, d, cg, ch, ci int32
	e = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	u = l0
	k = l1
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	l = e
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	ai = ac
	aj = ad
	ak = ae
	al = af
	v = ag
	N = ah
j:
	h = u
	am = aa
	an = ab
	f = ai
	i = aj
	w = ak
	x = al
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	O = am
	P = an
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	n = O
	y = P
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	T = h
q:
	bf = m.G1
	aq = 0
	if base.B2i32(bf == aq)|base.B2i32(l == aq) != 0 {
		goto r
	}
	U = T
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	z = U
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	j = z
	A = n
	B = y
b:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	g = A
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	Z = B
B:
	b3 = m.G1
	if b3 != 0 {
		goto C
	}
	F = base.B2i32(Z == 0)
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	G = F
F:
	b5 = m.G1
	if G != 0 {
		goto G
	}
	aG = 1
H:
	if aG != 0 {
		goto I
	}
J:
	b8 = m.G1
	if b8 != 0 {
		goto K
	}
	aH = f + 1
L:
	aI = G
	aJ = aH
	aK = x
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 40
	aP = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = aQ
	k = aZ
	aa = aR
	ab = aS
	ac = aT
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	goto f
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = K
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 40
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto h
i:
	L = 0
	ai = L
	aj = L
	ak = L
	al = k
	v = u + 8
	N = u + 16
	goto j
l:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	O = ao & 8192
	P = ao
	goto m
n:
	if O == 0 {
		goto O
	}
	R = int32(uint32(P)>>15) & 127
	if uint32(i) < uint32(R) {
		j = h
		A = v
		B = R
		goto b
	}
	S = R
P:
	n = base.B2i32(S != f)
	y = S
	goto o
O:
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if Q <= i {
		S = Q
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	j = h
	A = ba
	B = Q
	goto b
p:
	if n != 0 {
		z = h
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	be = Fn4896(m, bd)
	a = m.M
	b = m.StepsLeft
	ap = base.B2i32(be != 0)
	if ap != 0 {
		T = ap
		goto q
	}
	m.StepsLeft = b
	return 2
r:
	m.StepsLeft = b - 1
	bg = Fn5057(m, k)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		H = T
		I = n
		J = y
		K = 0
		goto a
	}
	U = bg
	goto s
t:
	m.StepsLeft = b
	return U
v:
	m.StepsLeft = b - 1
	Fn220(m, z, f)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bk = m.G1
	if bk == ar {
		H = z
		I = n
		J = y
		K = ar
		goto a
	}
	goto w
x:
	m.StepsLeft = b
	return x
y:
	bn = *(*int32)(unsafe.Add(a, uint32(A+w)))
	g = bn
	goto z
A:
	C = 0
	bp = m.G1
	if bp == 2 {
		goto Q
	}
	p = g
	q = k
	as = C
	at = C
	au = C
R:
	bz = m.G1
	if bz == 2 {
		goto S
	}
	V = C
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	D = as
	E = at
	r = au
V:
	bI = m.G1
	if E != 0 {
		goto W
	}
	aw = 1
X:
	if aw != 0 {
		goto Y
	}
	aB = D
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		H = j
		I = g
		J = B
		K = 2
		goto a
	}
	Z = aF
	goto B
Q:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = bu
	q = by
	as = bv
	at = bw
	au = bx
	goto R
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aE
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	aF = 0
	goto c
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	V = bF
	goto T
U:
	bH = m.G0
	av = bH - 16
	m.G0 = av
	D = 6
	E = base.B2i32(p == q)
	r = av
	goto V
W:
	aw = bI
	goto X
Y:
	bJ = m.G1
	ax = 0
	if base.B2i32(bJ == ax)|base.B2i32(V == ax) != 0 {
		goto ab
	}
	s = D
ac:
	bM = m.G1
	if bM != 0 {
		goto ad
	}
	W = base.B2i32(s != 10)
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
ag:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(V == 1) != 0 {
		goto ah
	}
	ay = s
ai:
	Y = ay
aj:
	bR = m.G1
	if bR != 0 {
		goto ak
	}
	if Y&-3 != 0 {
		goto al
	}
	az = 0
am:
	aA = az
an:
	aB = aA
	goto Z
ab:
	m.StepsLeft = b - 1
	bK = Fn4917(m, p, q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aC = D
		aD = E
		aE = 0
		goto d
	}
	s = bK
	goto ac
ad:
	W = E
	goto ae
af:
	if W != 0 {
		Y = s
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto ag
ah:
	X = 1
	m.StepsLeft = b - 1
	bP = Fn5050(m, p, 140, X, r)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == X {
		aC = s
		aD = W
		aE = X
		goto d
	}
	ay = bP
	goto ai
ak:
	aA = Y
	goto an
al:
	az = 6
	goto am
aa:
	m.G0 = r + 16
	aF = aB
	goto c
C:
	F = Z
	goto D
E:
	if F != 0 {
		G = base.B2i32(f == i)
		goto F
	}
	aI = F
	aJ = f
	aK = g
	goto M
G:
	aG = b5
	goto H
I:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto ao
	}
ap:
	goto J
ao:
	m.StepsLeft = b - 1
	Fn181(m, j, f, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		H = j
		I = g
		J = G
		K = 3
		goto a
	}
	goto ap
K:
	aH = f
	goto L
N:
	h = j
	am = g
	an = aI
	f = aJ
	i = i + 1
	w = w + 4
	x = aK
	goto k
}
func Fn303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, c, ad int32
	var I, J, K, L, N, aJ, aK, aL, aM, aN, aO, aP, i, aQ, aR, aS int32
	var aT, C, aU, O, j, ae, af, ag, k, P, l, f, g, aV, ah, aW int32
	var aX, ai, aY, D, aZ, aj, a0, a1, E, a2, ak, n, a3, al, q, r int32
	var a4, am, a5, Q, a6, a7, R, a8, an, a9, ba, F, bb, bc, bd, s int32
	var ao, S, T, U, V, W, be, bf, bg, ap, bh, bi, aq, G, bj, bk int32
	var bl, X, bm, t, bn, bo, bp, bq, br, o, bs, bt, bu, bv, bw, bx int32
	var H, Y, Z, aa, ab, ar, by, bz, bA, bB, bC, bD, bE, as, bF, bG int32
	var ac, bH, at, bI, bJ, au, bK, bL, bM, bN, bO, bP, bQ, p, bR, bS int32
	var bT, av, bU, aw, bV, u, v, w, x, y, z, A, B, bW, bX, bY int32
	var bZ, b0, b1, h, b2, b3, b4 int32
	d = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	c = l0
	ad = d
	I = d
	J = d
	K = d
	L = d
	N = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	i = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	C = ad
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	j = C
	ae = J
	af = K
	ag = L
	k = N
k:
	P = I
	l = ae
	f = af
	g = ag
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto m
	}
	D = P
n:
	aZ = m.G1
	aj = 0
	if base.B2i32(aZ == aj)|base.B2i32(i == aj) != 0 {
		goto o
	}
	E = D
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	n = E
b:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	q = j
	r = l
s:
	a4 = m.G1
	if q != 0 {
		goto t
	}
	am = 1
u:
	if am != 0 {
		goto v
	}
	an = c
w:
	a9 = m.G1
	if a9 == 0 {
		goto x
	}
	F = an
y:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	s = F
	ao = q
	S = n
	T = r
	U = f
	V = g
	W = k
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	G = ao
E:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	X = G
G:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aw = s
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aC
	ad = aH
	I = aI
	J = aD
	K = aE
	L = aF
	N = aG
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = B
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	i = aP
	goto g
h:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	aT = Fn4896(m, aS)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(base.B2i32(aT != 0) == 0)
	goto i
j:
	if C != 0 {
		s = c
		ao = C
		S = I
		T = J
		U = K
		V = L
		W = N
		goto C
	}
	O = 0
	j = c + 8
	ae = O
	af = O
	ag = O
	k = c + 16
	goto k
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&8192 == 0 {
		goto K
	}
	if uint32(int32(uint32(ah)>>15)&127) <= uint32(l) {
		n = j
		goto b
	}
	ai = j
L:
	aY = *(*int32)(unsafe.Add(a, uint32(ai+f)))
	D = aY
	goto n
K:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if aW <= l {
		n = P
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = aX
	goto L
o:
	m.StepsLeft = b - 1
	a0 = Fn5057(m, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		u = c
		v = j
		w = D
		x = l
		y = f
		z = g
		A = k
		B = 0
		goto a
	}
	E = a0
	goto p
q:
	ak = base.B2i32(E&-3 == 0)
	if E&-3 == 0 {
		n = ak
		goto b
	}
	P = ak
	l = l + 1
	f = f + 4
	g = g + 2
	goto l
r:
	al = g >> 1
	q = base.B2i32(al < 0)
	r = al
	goto s
t:
	am = a4
	goto u
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto M
	}
	R = c
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	an = R
	goto w
M:
	Q = 1
	m.StepsLeft = b - 1
	a6 = Fn194(m, c, 0, r, Q)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == Q {
		u = c
		v = q
		w = n
		x = r
		y = f
		z = g
		A = k
		B = Q
		goto a
	}
	R = a6
	goto N
O:
	m.StepsLeft = b
	return R
x:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	F = ba
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16834206, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		u = F
		v = q
		w = n
		x = r
		y = f
		z = g
		A = k
		B = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	ap = Fn4907(m, bg)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto P
	}
	aq = 0
Q:
	G = aq
	goto E
P:
	bh = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	aq = bi
	goto Q
F:
	m.StepsLeft = b - 1
	bk = Fn4347(m, G)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		u = s
		v = G
		w = S
		x = T
		y = U
		z = V
		A = W
		B = 3
		goto a
	}
	X = bk
	goto G
H:
	t = 0
	bn = m.G1
	if bn == 2 {
		goto R
	}
	H = s
	Y = X
	Z = t
	aa = t
	ab = t
	ar = t
S:
	by = m.G1
	if by == 2 {
		goto T
	}
	as = t
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	ac = ar
W:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(as == at) != 0 {
		goto X
	}
	au = H
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		u = s
		v = X
		w = S
		x = T
		y = U
		z = V
		A = W
		B = 4
		goto a
	}
	aw = av
	goto I
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 24
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+20))
	H = bs
	Y = bt
	Z = bu
	aa = bv
	ab = bw
	ar = bx
	goto S
aa:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	av = 0
	goto c
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	as = bE
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	ac = bG
	goto W
X:
	m.StepsLeft = b - 1
	bI = Fn869(m, H, Y, Z, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto aa
	}
	au = bI
	goto Y
Z:
	av = au
	goto c
J:
	m.StepsLeft = b
	return aw
}
func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, a8, a9, ba, bb, bc, j, bd, be, bf, bg, h, e, al, am, bh int32
	var bi, bj, bk, bl, bm, bn, k, bo, J, an, bp, bq, ao, br, l, ap int32
	var aq, ar, bs, as, u, f, v, bt, at, bu, au, K, bv, bw, bx, by int32
	var bz, L, bA, bB, av, aw, bC, bD, bE, bF, bG, bH, bI, N, bJ, bK int32
	var bL, w, O, bM, ax, bN, bO, n, bP, bQ, ay, bR, bS, az, aA, bT int32
	var bU, bV, bW, bX, bY, P, bZ, b0, b1, aB, b2, Q, b3, o, b4, x int32
	var b5, b6, b7, aC, b8, aD, y, b9, R, z, ca, aE, cb, S, p, A int32
	var q, cc, aF, cd, T, ce, cf, cg, ch, ci, U, cj, ck, cl, r, aG int32
	var aH, cm, cn, co, cp, cq, cr, cs, V, ct, cu, cv, B, W, cw, aI int32
	var cx, cy, d, cz, cA, cB, aJ, cC, cD, aK, aL, X, aM, cE, aN, aO int32
	var aP, aQ, cF, cG, cH, cI, cJ, cK, Y, cL, cM, cN, aR, cO, Z, cP int32
	var aS, aa, cQ, aT, cR, ab, cS, cT, cU, cV, cW, ac, cX, cY, aU, aV int32
	var cZ, c0, c1, c2, c3, c4, c5, ad, c6, aW, c7, c8, C, ae, c9, aX int32
	var da, db, c, dc, dd, de, aY, df, dg, aZ, a0, a1, dh, a2, di, a3 int32
	var a4, dj, dk, dl, dm, dn, do, af, dp, dq, dr, ag, ds, a5, a6, dt int32
	var D, E, F, G, H, du, dv, dw, dx, dy, dz, s, dA, dB, dC int32
	var dD, t, ah, ai, dE, g, a7, i, I int64
	var dF, aj float64
	ak = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	h = l0
	e = l1
	al = l2
	am = ak
	t = 0
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	k = ak
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	u = e
	f = al
	v = am
n:
	bt = m.G1
	if u != 0 {
		goto o
	}
	at = 1
p:
	if at != 0 {
		goto q
	}
	o = h
r:
	b4 = m.G1
	if b4 != 0 {
		goto s
	}
	x = base.B2i32(f&1 == 0)
t:
	b5 = m.G1
	if x|b5 != 0 {
		goto u
	}
	y = f >> 1
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	R = f
	z = v
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	p = o
	A = y
	q = R
z:
	cc = m.G1
	if q != 0 {
		goto A
	}
	aF = 1
B:
	if aF != 0 {
		goto C
	}
	aa = p
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	ai = t
F:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	a5 = q
H:
	a6 = a5
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = bd
	e = bg
	al = be
	am = bf
	t = dD
	goto j
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = H
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = I
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	m.StepsLeft = b
	return 0
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	k = bn
	goto l
m:
	J = 2
	if e == 0 {
		l = J
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an&8192 == 0 {
		goto K
	}
	if an&4161536 == 0 {
		l = J
		goto b
	}
	ao = e + 8
L:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	l = br
b:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = 0
	ar = base.B2i32(ap&8192 == aq)
	if ar == aq {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+8)))
	as = bs
N:
	if as == 0 {
		goto O
	}
	u = base.B2i32(l != 2)
	f = l
	v = ar
	goto n
K:
	bp = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bp <= 0 {
		l = J
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ao = bq
	goto L
M:
	as = int32(uint32(ap)>>15) & 127
	goto N
O:
	m.StepsLeft = b
	return 1
o:
	at = bt
	goto p
q:
	bu = m.G1
	au = 0
	if base.B2i32(bu == au)|base.B2i32(k == au) != 0 {
		goto P
	}
	Q = h
Q:
	b3 = m.G1
	if b3 == 0 {
		goto R
	}
	o = Q
	goto r
P:
	K = 0
	bv = m.G1
	if bv == 2 {
		goto S
	}
	aj = math.Float64frombits(uint64(0x7ff0000000000000))
	av = K
	aw = K
T:
	bC = m.G1
	if bC == 2 {
		goto U
	}
	N = K
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	w = av
	O = aw
X:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(N == ax) != 0 {
		goto Y
	}
	n = w
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
ab:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(N == 1) != 0 {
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
d:
	b2 = m.G1
	if b2 == 1 {
		D = h
		E = u
		F = f
		G = v
		I = t
		H = 0
		goto a
	}
	Q = aB
	goto Q
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bz)))
	dF = *(*float64)(unsafe.Add(a, uint32(L)))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aj = dF
	av = bB
	aw = bA
	goto T
e:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aA
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*float64)(unsafe.Add(a, uint32(P))) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = O
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aB = 0
	goto d
U:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	N = bI
	goto V
W:
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	w = bL
	O = bK
	goto X
Y:
	m.StepsLeft = b - 1
	bN = Fn1440(m, w, O, 4, 16)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		az = w
		aA = 0
		goto e
	}
	n = bN
	goto Z
aa:
	*(*float64)(unsafe.Add(a, uint32(n+8))) = aj
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4765(m, n)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bR = m.G1
	if bR == ay {
		az = n
		aA = ay
		goto e
	}
	goto ad
ae:
	aB = n
	goto d
R:
	m.StepsLeft = b
	return Q
s:
	x = u
	goto t
u:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 1) != 0 {
		goto af
	}
	aD = x
ag:
	y = aD
	goto v
af:
	m.StepsLeft = b - 1
	b7 = Fn2657(m, f)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b8 = m.G1
	if b8 == aC {
		D = o
		E = x
		F = f
		G = v
		I = t
		H = aC
		goto a
	}
	aD = b7
	goto ag
w:
	R = 1
	z = base.B2i32(y <= 0)
	goto x
y:
	if z != 0 {
		a6 = R
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE&8192 != 0 {
		goto ah
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o+8)))
	S = cb
ai:
	p = S
	A = y << 1
	q = base.B2i32(0 <= S+1073741824)
	goto z
ah:
	S = int32(uint32(aE)>>15) & 127
	goto ai
A:
	aF = cc
	goto B
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 2) != 0 {
		goto aj
	}
	Z = p
ak:
	cP = m.G1
	if cP != 0 {
		goto al
	}
	aS = Z >> 1
am:
	aa = aS
	goto D
aj:
	T = 0
	ce = m.G1
	if ce == 2 {
		goto an
	}
	r = p
	aG = T
	aH = T
ao:
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	V = T
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	B = aG
	W = aH
as:
	cw = m.G1
	aI = 0
	if base.B2i32(cw == aI)|base.B2i32(V == aI) != 0 {
		goto at
	}
	d = B
au:
	cz = m.G1
	if cz == 0 {
		goto av
	}
aw:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(V == 1) != 0 {
		goto ax
	}
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		D = p
		E = A
		F = q
		G = z
		I = t
		H = 2
		goto a
	}
	Z = aR
	goto ak
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	r = cj
	aG = cl
	aH = ck
	goto ao
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aQ
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aR = 0
	goto f
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	V = cs
	goto aq
ar:
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	B = cv
	W = cu
	goto as
at:
	m.StepsLeft = b - 1
	cx = Fn1440(m, B, W, 10, 20)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aP = B
		aQ = 0
		goto g
	}
	d = cx
	goto au
av:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cA&-253953 | 57344
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cC = m.G1
	if cC == aJ {
		aP = d
		aQ = aJ
		goto g
	}
	goto ay
az:
	aK = r >> 31
	aL = aK ^ r - aK
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&16384 != 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aL
	aN = X
	aO = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aO
	if r < 0 {
		goto aC
	}
aD:
	aR = d
	goto f
aA:
	aM = X&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	aN = aM
	aO = aL
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = aN & -8193
	goto aD
al:
	aS = Z
	goto am
E:
	ah = base.I64_extend_i32_s(aa) * base.I64_extend_i32_s(A>>1)
	if !(uint64(ah+1073741824) <= 2147483647) {
		ai = ah
		goto F
	}
	aT = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(ah)<<(uint(aT)%32) | aT
G:
	ab = 0
	cS = m.G1
	if cS == 2 {
		goto aE
	}
	g = ai
	aU = ab
	aV = ab
aF:
	cZ = m.G1
	if cZ == 2 {
		goto aG
	}
	ad = ab
aH:
	c6 = m.G1
	if c6 == 0 {
		goto aI
	}
	C = aU
	ae = aV
aJ:
	c9 = m.G1
	aX = 0
	if base.B2i32(c9 == aX)|base.B2i32(ad == aX) != 0 {
		goto aK
	}
	c = C
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
aN:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ad == 1) != 0 {
		goto aO
	}
aP:
	dg = m.G1
	if dg == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ds = m.G1
	if ds == 1 {
		D = aa
		E = A
		F = q
		G = z
		I = ai
		H = 3
		goto a
	}
	a5 = ag
	goto H
aE:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cW)))
	dE = *(*int64)(unsafe.Add(a, uint32(ac)))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	g = dE
	aU = cY
	aV = cX
	goto aF
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = a4
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(af))) = g
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	ag = 0
	goto c
aG:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ad = c5
	goto aH
aI:
	if !(uint64(g+1073741824) <= 2147483647) {
		c7 = *(*int32)(unsafe.Add(a, _consts[8]))
		c8 = *(*int32)(unsafe.Add(a, _consts[5]))
		C = c8
		ae = c7
		goto aJ
	}
	aW = 1
	ag = base.I32_wrap_i64(g)<<(uint(aW)%32) | aW
	goto c
aK:
	m.StepsLeft = b - 1
	da = Fn1440(m, C, ae, 10, 20)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		a3 = C
		a4 = 0
		goto h
	}
	c = da
	goto aL
aM:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dd&-253953 | 90112
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	aY = 1
	df = m.G1
	if df == aY {
		a3 = c
		a4 = aY
		goto h
	}
	goto aP
aQ:
	a7 = g >> 63
	i = a7 ^ g - a7
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&16384 != 0 {
		goto aR
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = i
	if 4294967296 <= uint64(i) {
		goto aS
	}
	a2 = base.B2i32(base.I32_wrap_i64(i) != 0)
aT:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = a2
aU:
	if g < 0 {
		goto aV
	}
aW:
	ag = c
	goto c
aR:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto aX
	}
	a0 = 0
aY:
	if 4294967296 <= uint64(i) {
		goto aZ
	}
	a1 = a0
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ&-229377 | a1
	goto aU
aX:
	a0 = 32768
	goto aY
aZ:
	a1 = 65536
	goto a0
aS:
	a2 = 2
	goto aT
aV:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = di & -8193
	goto aW
J:
	m.StepsLeft = b
	return a6
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, c, q, d, f, h, i, j, K, r, s, t, L, u, N, v int32
	var w, x, O, P, g, Q, R, e, y, z, S, T, A, B, ao, U int32
	var V, C, W, D, X, E, k, l, ap, F, aq, Y, ar, Z, as, aa int32
	var ab, n, ac, ad, o int32
	var G, ae, at, au, af, av, aw, ag, ah, H, ai, ax, ay, aj, p, ak int64
	var az, al, am, I, an int64
	J = 0
	if uint32(l3) <= uint32(l5) {
		goto e
	}
	c = l3
	q = l4
	d = l5
	f = l2
f:
	G = base.I64_extend_i32_u(l6)
	if d == 0 {
		p = G
		goto c
	}
	if d != 1 {
		goto g
	}
	L = J
	ai = G
h:
	u = L << 2
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(u+f))))
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(q+u))))
	aj = ax + (ai + ay)
	*(*uint32)(unsafe.Add(a, uint32(l0+u))) = uint32(aj)
	p = int64(uint64(aj) >> 32)
c:
	if uint32(d) < uint32(c) {
		goto i
	}
	g = d
	I = p
j:
	if uint32(g) < uint32(l1) {
		goto k
	}
	an = I
l:
	o = base.B2i32(an != 0)
a:
	m.StepsLeft = b
	return o
e:
	c = l5
	q = l2
	d = l3
	f = l4
	goto f
g:
	h = q
	i = l0
	j = f
	K = J
	ae = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	af = at + (ae + au)
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(af)
	r = 4
	av = int64(*(*uint32)(unsafe.Add(a, uint32(j+r))))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(h+r))))
	ag = 32
	ah = av + (aw + int64(uint64(af)>>(uint(ag)%64)))
	*(*uint32)(unsafe.Add(a, uint32(i+r))) = uint32(ah)
	H = int64(uint64(ah) >> (uint(ag) % 64))
	s = 8
	t = K + 2
	if d&-2 != t {
		h = h + s
		i = i + s
		j = j + s
		K = t
		ae = H
		goto m
	}
	if d&1 == 0 {
		p = H
		goto c
	}
	L = t
	ai = H
	goto h
b:
	y = 0
	if base.B2i32(l0 == f)&base.B2i32(l1 == c) != 0 {
		o = y
		goto a
	}
	if uint32(e) < uint32(c) {
		goto n
	}
	n = e
o:
	if uint32(l1) <= uint32(n) {
		o = y
		goto a
	}
	ac = (l1 - n) << 2
	if ac == 0 {
		o = y
		goto a
	}
	ad = 0
	base.MemoryFill(m, l0+n<<2, ad, ac)
	m.StepsLeft = b
	return ad
i:
	N = d << 2
	v = f + N
	w = l0 + N
	x = d
	ak = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		e = x
		goto b
	}
	az = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	al = az + 1
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(al)
	O = 4
	am = int64(uint64(al) >> 32)
	P = x + 1
	if c != P {
		v = v + O
		w = w + O
		x = P
		ak = am
		goto p
	}
	g = c
	I = am
	goto j
k:
	if I == 0 {
		e = g
		goto b
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0+g<<2))) = Q
	R = g + Q
	if R != l1 {
		e = R
		goto b
	}
	an = 0
	goto l
n:
	z = (c - e) & 3
	if z != 0 {
		goto q
	}
	C = e
r:
	if uint32(e-c) <= 4294967292 {
		goto s
	}
d:
	n = c
	goto o
q:
	S = e << 2
	T = z
	A = f + S
	B = l0 + S
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	U = 4
	V = T - 1
	if V != 0 {
		T = V
		A = A + U
		B = B + U
		goto t
	}
	C = z + e
	goto r
s:
	W = C << 2
	D = l0
	X = c - C
	E = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = D + W
	l = W + E
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	F = 4
	aq = *(*int32)(unsafe.Add(a, uint32(l+F)))
	*(*int32)(unsafe.Add(a, uint32(k+F))) = aq
	Y = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l+Y)))
	*(*int32)(unsafe.Add(a, uint32(k+Y))) = ar
	Z = 12
	as = *(*int32)(unsafe.Add(a, uint32(l+Z)))
	*(*int32)(unsafe.Add(a, uint32(k+Z))) = as
	aa = 16
	ab = X - F
	if ab != 0 {
		D = D + aa
		X = ab
		E = E + aa
		goto u
	}
	goto d
	goto d
}
func Fn352(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aG, aH, aI, aJ, aK, r, aL, aM, aN, aO, c, d, Y, Z, aP int32
	var aQ, aR, aS, aT, aU, aV, s, aW, aa, G, t, aX, aY, H, aZ, ab int32
	var a0, a1, i, a2, a3, ac, I, a4, ad, J, a5, ae, af, f, ag, ah int32
	var ai, j, aj, K, ak, al, L, am, a6, u, v, a7, w, a8, a9, an int32
	var ba, N, bb, ao, ap, bc, aq, bd, O, x, be, P, bf, bg, bh, bi int32
	var bj, k, bk, bl, bm, bn, Q, g, h, ar, bo, bp, bq, br, bs, bt int32
	var bu, l, bv, bw, as, e, at, bx, au, av, by, bz, y, bA, aw, bB int32
	var bC, n, bD, bE, bF, o, z, bG, bH, ax, bI, p, bJ, R, S, T int32
	var bK, bL, bM, ay, az, aA, bN, bO, bP, A, B, C, D, bQ, bR, bS int32
	var bT, bU, bV, q, bW, bX, bY, aB, bZ, aC, b0, b1, aD, U, V, W int32
	var b2, b3, b4, b5, b6, b7, E, b8, b9, ca int32
	var cb, cc, aE, aF, X int64
	F = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	c = l0
	d = l1
	Y = F
	Z = F
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	s = F
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	G = Y
	t = Z
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	H = G
n:
	aZ = m.G1
	ab = 0
	if base.B2i32(aZ == ab)|base.B2i32(s == ab) != 0 {
		goto o
	}
	i = H
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	J = i
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	u = J
	v = t
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	w = u
v:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	N = v
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	ao = w
	ap = N
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	O = ao
	x = ap
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	aC = x
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aL
	d = aO
	Y = aM
	Z = aN
	goto h
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = W
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = V
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	m.StepsLeft = b
	return
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = aV
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aa
	t = base.B2i32(aa&16384 == 0)
	goto l
m:
	if t != 0 {
		J = G
		goto r
	}
	aY = base.B2i32(uint32(d) < 4)
	if uint32(d) < 4 {
		goto a
	}
	H = aY
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn1544(m, d, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		U = H
		V = t
		W = 0
		goto c
	}
	i = a0
	goto p
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a3
	ac = c + 8
	cb = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cb
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&16384 == 0 {
		goto H
	}
	ad = int32(uint32(I)>>15) & 7
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = I & -16385
	goto a
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a4
	goto I
s:
	ae = c + 8
	af = base.B2i32(3 < uint32(d))
	if af != 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
		u = a6
		v = af
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J&-245761 | d<<15 | 16384
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	ag = d << 2
	if ag == 0 {
		goto e
	}
	base.MemoryCopy(m, ae, f, ag)
e:
	if f == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	if ah != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
d:
	goto a
J:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+552)))
	m.StepsLeft = b - 1
	j = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto d
	}
	aj = ai + 4
	K = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(K) < uint32(j) {
		goto K
	}
	ak = j
L:
	*(*int32)(unsafe.Add(a, uint32(aj))) = K - ak
	al = ai + 632
	L = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(L) < uint32(j) {
		goto M
	}
	am = j
N:
	*(*int32)(unsafe.Add(a, uint32(al))) = L - am
	goto d
K:
	ak = K
	goto L
M:
	am = L
	goto N
u:
	if u != 0 {
		ao = u
		ap = v
		goto z
	}
	w = c + 12
	goto v
w:
	m.StepsLeft = b - 1
	a9 = Fn1544(m, d, 4)
	a = m.M
	b = m.StepsLeft
	an = 1
	ba = m.G1
	if ba == an {
		U = w
		V = v
		W = an
		goto c
	}
	N = a9
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	goto a
A:
	aq = c + 12
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	O = aq
	x = bd
	goto B
C:
	P = 0
	bf = m.G1
	if bf == 2 {
		goto O
	}
	Q = x
	g = d
	h = 4
	ar = P
	aE = 0
P:
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	l = P
R:
	bv = m.G1
	if bv == 0 {
		goto S
	}
	e = ar
	at = P
	X = aE
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	y = Q
V:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(l == aw) != 0 {
		goto W
	}
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	n = y
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	o = g
	z = h
ab:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 1) != 0 {
		goto ac
	}
	p = z
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	R = n
	S = o
	T = p
af:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 2) != 0 {
		goto ag
	}
ah:
	bM = m.G1
	if bM == 0 {
		goto ai
	}
	ay = R
	az = S
	aA = T
aj:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 3) != 0 {
		goto ak
	}
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		U = O
		V = x
		W = 2
		goto c
	}
	aC = aB
	goto D
O:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cc = *(*int64)(unsafe.Add(a, uint32(k)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = bk
	g = bn
	h = bl
	ar = bm
	aE = cc
	goto P
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = D
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = X
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	aB = 0
	goto f
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	l = bu
	goto R
S:
	bw = m.G0
	as = bw - 16
	m.G0 = as
	aF = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(h)
	e = as
	at = base.B2i32(int64(uint64(aF)>>32) == 0)
	X = aF
	goto T
U:
	if at != 0 {
		n = Q
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	if av != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	y = au
	goto V
an:
	by = *(*int32)(unsafe.Add(a, uint32(av+552)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+12))))
	if bz&32 != 0 {
		R = au
		S = g
		T = h
		goto af
	}
	goto ao
W:
	m.StepsLeft = b - 1
	Fn1433(m, y, 16781206, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		A = y
		B = g
		C = h
		D = 0
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+552)))
	o = bF
	z = base.I32_wrap_i64(X)
	goto ab
ac:
	m.StepsLeft = b - 1
	bH = Fn1473(m, o, n, z)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bI = m.G1
	if bI == ax {
		A = n
		B = o
		C = z
		D = ax
		goto b
	}
	p = bH
	goto ad
ae:
	if p == 0 {
		ay = n
		az = o
		aA = p
		goto aj
	}
	m.G0 = e + 16
	aB = p
	goto f
ag:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		A = R
		B = S
		C = T
		D = 2
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		A = ay
		B = az
		C = aA
		D = 3
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(O))) = aC
	goto a
F:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&16384 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+8))) = d
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD&-229377 | d<<15
	m.StepsLeft = b
	return
}
func Fn357(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, T, U, V, W, X, s, Y, Z, c, t, aa, ab, ac, ad, ae int32
	var af, ag, u, ah, l, v, ai, aj, n, w, x, i, f, y, z, ak int32
	var g, o, h, A, B, al, C, D, E, j, F, am, p, q, e, G int32
	var an, k, H, I, ao, J, ap, K, aq, L, N, r, ar, O, as, at int32
	var P, au, av, Q, R, aw, ax, ay, az, aA, aB, S, aC, aD, aE int32
	d = 0
	T = m.G1
	if T == 2 {
		goto b
	}
	c = l0
	t = d
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	u = d
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	x = d
	i = t
	f = d
	y = d
	z = d
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	r = i
i:
	ar = m.G1
	O = 0
	if base.B2i32(ar == O)|base.B2i32(u == O) != 0 {
		goto j
	}
k:
	at = m.G1
	if at == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
b:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = Y
	t = Z
	goto c
m:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = r
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
	m.StepsLeft = b
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	u = ag
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	v = l & 16384
	if v != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = ai
	w = aj
o:
	x = base.B2i32(n == 0)
	i = w
	f = n
	y = l
	z = v
	goto g
n:
	n = int32(uint32(l)>>15) & 7
	w = c + 8
	goto o
h:
	if x == 0 {
		goto p
	}
q:
	if z != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = al
s:
	r = N + 1
	goto i
r:
	N = int32(uint32(y)>>15) & 7
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0 - A
	C = h + 1
	if uint32(f) <= uint32(C) {
		goto a
	}
	D = f - h
	if (D-1)&3 != 0 {
		goto u
	}
	q = C
v:
	if uint32(D-2) < 3 {
		goto a
	}
	e = i + q<<2
	G = f - q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	k = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an ^ k
	H = 4
	I = e + H
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ao ^ k
	J = e + 8
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap ^ k
	K = e + 12
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq ^ k
	L = G - H
	if L != 0 {
		e = e + 16
		G = L
		goto w
	}
	goto a
p:
	g = i
	o = f + 3
	h = d
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != 0 {
		goto t
	}
	B = h + 1
	if f != B {
		g = g + 4
		o = o + 3
		h = B
		goto x
	}
	goto q
u:
	E = 0
	j = g + 4
	F = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am ^ -1
	p = F - 1
	if p != E-o&3 {
		j = j + 4
		F = p
		goto y
	}
	q = h - p + 1
	goto v
j:
	m.StepsLeft = b - 1
	Fn352(m, c, r)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto m
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&16384 == 0 {
		goto z
	}
	Q = c + 8
	R = int32(uint32(P)>>15) & 7
A:
	*(*int32)(unsafe.Add(a, uint32(R<<2+Q-4))) = 1
	goto a
z:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Q = au
	R = av
	goto A
}
func Fn413(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, w, b, Q int32
	var R, S, T, av, aw, ax, ay, az, aA, aB, n, aC, x, U, aD, aE int32
	var V, y, o, k, p, i, W, aF, z, e, aG, aH, l, X, A, B int32
	var q, aI, Y, aJ, aK, aL, Z, C, D, E, j, aM, aN, aO, F, aa int32
	var aP, ab, ac, f, r, s, aQ, G, ad, t, u, v, aR, aS, ae, aT int32
	var af, H, ag, ah, ai, aU, aV, aW, I, J, K, L, N, O, aX, aY int32
	var aZ, a0, a1, a2, g, a3, a4, a5 int32
	var a6, P, a7, aj float64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	w = l0
	b = l1
	Q = h
	R = h
	S = h
	T = h
	P = float64(0)
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	n = h
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	o = Q
	k = R
	p = S
	i = T
	W = h
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	A = o
	B = k
	q = p
j:
	aI = m.G1
	Y = 0
	if base.B2i32(aI == Y)|base.B2i32(n == Y) != 0 {
		goto k
	}
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	Z = i
n:
	C = A
	D = B
	E = q
	j = Z
b:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	f = C
	r = D
	s = E
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	t = r
	u = s
	v = j
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	af = b
t:
	H = af
	ag = t
	ah = u
	ai = v
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	aj = P
w:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 32
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ap
	b = au
	Q = aq
	R = ar
	S = as
	T = at
	P = a6
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = O
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = P
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
	m.StepsLeft = c
	return float64(0)
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	n = aB
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	U = x & 16384
	if U != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	V = aD
	y = aE
z:
	o = V
	k = y
	p = base.B2i32(y == 0)
	i = x
	W = U
	goto h
y:
	V = b + 8
	y = int32(uint32(x)>>15) & 7
	goto z
i:
	if p != 0 {
		C = o
		D = k
		E = p
		j = i
		goto b
	}
	z = k<<2 + o - 4
	e = k
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 1 {
		goto B
	}
C:
	if W == 0 {
		goto D
	}
	l = int32(uint32(i)>>15) & 7
E:
	X = base.B2i32(uint32(l) <= uint32(e))
	if uint32(l) <= uint32(e) {
		C = l
		D = X
		E = e
		j = i
		goto b
	}
	A = l
	B = X
	q = e
	goto j
B:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG == 0 {
		z = z - 4
		e = e - 1
		goto A
	}
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = aH
	goto E
k:
	m.StepsLeft = c - 1
	Fn352(m, b, q)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = b
		J = A
		K = B
		L = q
		N = i
		O = 0
		goto a
	}
	goto l
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aL
	goto n
o:
	if j&16384 != 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = aN
	aa = aO
G:
	aP = *(*int32)(unsafe.Add(a, uint32(F<<2+aa-4)))
	ab = F<<5 - base.I32_clz(aP)
	ac = ab + -64
	f = ac
	r = ab
	s = base.B2i32(ac == 0)
	goto p
F:
	F = int32(uint32(j)>>15) & 7
	aa = b + 8
	goto G
q:
	if s != 0 {
		H = b
		ag = r
		ah = s
		ai = j
		goto u
	}
	if f < 0 {
		goto H
	}
	G = f
I:
	ad = 31
	t = G & ad
	u = int32(uint32(f) >> (uint(ad) % 32))
	v = int32(uint32(G) >> 5)
	goto r
H:
	G = 64 - r
	goto I
s:
	m.StepsLeft = c - 1
	aS = Fn415(m, b, u, v, t)
	a = m.M
	c = m.StepsLeft
	ae = 1
	aT = m.G1
	if aT == ae {
		I = b
		J = f
		K = t
		L = u
		N = v
		O = ae
		goto a
	}
	af = aS
	goto t
v:
	m.StepsLeft = c - 1
	a7 = Fn414(m, w, H, f)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		I = H
		J = f
		K = ag
		L = ah
		N = ai
		O = 2
		goto a
	}
	aj = a7
	goto w
x:
	m.StepsLeft = c
	return aj
}
func Fn443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ae, af, ag, ah, ai, l, aj, ak, al, am, an, c, d, x, y int32
	var z, ao, ap, aq, ar, as, at, au, g, av, N, A, aw, O, ax, ay int32
	var P, az, B, f, C, D, Q, R, n, S, E, T, U, F, V, s int32
	var t, u, aA, W, G, aB, X, aC, aD, H, aE, Y, aF, aG, e, aH int32
	var Z, aI, o, v, aJ, aa, aK, ab, aL, aM, I, aN, p, aO, aP, J int32
	var w, K, L, ac, ad, aQ, aR, aS, aT, aU, h, i, j, k, aV, aW int32
	var aX, aY, aZ, a0, q, a1, a2, a3 int32
	r = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	c = l0
	d = l1
	x = r
	y = r
	z = r
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	g = r
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	A = x
h:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(g == O) != 0 {
		goto i
	}
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	P = A
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	s = P
	t = y
	u = z
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	G = s
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	H = G
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	e = t
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	o = H
	v = u
x:
	aJ = m.G1
	if o != 0 {
		goto y
	}
	aa = 1
z:
	if aa != 0 {
		goto A
	}
	p = o
B:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	J = p + 4
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	if w != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = e
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	K = w
	L = J
	ac = d & 3
F:
	if ac != 0 {
		goto G
	}
	ad = 1
H:
	if ad != 0 {
		goto I
	}
J:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
L:
	aU = m.G1
	if aU == 0 {
		goto M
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
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aj
	d = an
	x = ak
	y = al
	z = am
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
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
	g = au
	goto f
g:
	if d != 0 {
		P = x
		goto l
	}
	N = c + 8
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	A = N
	goto h
i:
	m.StepsLeft = b - 1
	Fn444(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		h = A
		i = y
		j = z
		k = 0
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return d
m:
	B = c + 48
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	if f != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	s = base.B2i32(d != 10)
	t = f
	u = B
	goto n
N:
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if D != 0 {
		goto P
	}
Q:
	if C != 0 {
		goto R
	}
S:
	if f == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if Q != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
b:
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = C
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = D
	goto S
T:
	R = *(*int32)(unsafe.Add(a, uint32(Q+552)))
	m.StepsLeft = b - 1
	n = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto b
	}
	S = R + 4
	E = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(E) < uint32(n) {
		goto U
	}
	T = n
V:
	*(*int32)(unsafe.Add(a, uint32(S))) = E - T
	U = R + 632
	F = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(F) < uint32(n) {
		goto W
	}
	V = n
X:
	*(*int32)(unsafe.Add(a, uint32(U))) = F - V
	goto b
U:
	T = E
	goto V
W:
	V = F
	goto X
o:
	if s != 0 {
		H = s
		goto t
	}
	W = c + 8
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	G = W
	goto p
q:
	m.StepsLeft = b - 1
	Fn444(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aC = m.G1
	if aC == X {
		h = G
		i = t
		j = u
		k = X
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return d
u:
	Y = 1
	m.StepsLeft = b - 1
	aF = Fn1441(m, Y, 12)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == Y {
		h = H
		i = t
		j = u
		k = 2
		goto a
	}
	e = aF
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	Z = d + 44
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = aI
	v = Z
	goto x
y:
	aa = aJ
	goto z
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto Y
	}
	I = o
Z:
	aN = m.G1
	if aN == 0 {
		goto aa
	}
ab:
	p = I
	goto B
Y:
	ab = 1
	m.StepsLeft = b - 1
	aL = Fn1441(m, ab, 12)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == ab {
		h = o
		i = e
		j = v
		k = 3
		goto a
	}
	I = aL
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	goto ab
C:
	K = p
	L = v
	ac = p
	goto F
D:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = e
	goto E
G:
	ad = aO
	goto H
I:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 4) != 0 {
		goto ac
	}
ad:
	goto J
ac:
	m.StepsLeft = b - 1
	Fn1499(m, c, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = K
		i = e
		j = L
		k = 4
		goto a
	}
	goto ad
K:
	m.StepsLeft = b - 1
	Fn444(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		h = K
		i = e
		j = L
		k = 5
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return d
}
func Fn582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a3, a4, a5, a6, a7, D, a8, a9, ba, f, ah, ai, bb, bc, bd int32
	var be, bf, bg, bh, g, bi, bj, aj, L, ak, al, c, am, k, N, bk int32
	var bl, an, bm, bn, bo, ao, ap, aq, bp, ar, E, bq, br, bs, bt, bu int32
	var l, bv, bw, bx, by, bz, n, o, as, at, au, bA, bB, bC, bD, bE int32
	var bF, bG, O, bH, bI, av, F, G, p, bJ, aw, bK, ax, bL, bM, q int32
	var bN, P, bO, bP, Q, bQ, bR, ay, R, bS, az, aA, aB, bT, aC, aD int32
	var aE, bU, bV, bW, bX, bY, bZ, r, b0, b1, b2, aF, b3, H, b4, aG int32
	var aH, S, b5, aI, I, e, b6, aJ, aK, aL, s, b7, b8, b9, ca, cb int32
	var cc, T, cd, ce, U, V, cf, cg, ch, ci, cj, ck, cl, cm, aM, aN int32
	var aO, cn, co, cp, cq, cr, cs, ct, cu, W, cv, cw, cx, aP, cy, cz int32
	var X, cA, cB, cC, cD, cE, Y, cF, cG, aQ, aR, cH, cI, cJ, cK, cL int32
	var cM, cN, Z, cO, cP, cQ, J, aa, cR, aS, cS, cT, t, cU, cV, aT int32
	var cW, cX, aU, aV, cY, cZ, c0, c1, c2, c3, ab, c4, c5, c6, aW, c7 int32
	var ac, c8, u, h, c9, aX, da, db, aY, aZ, ad, dc, i, v, dd, de int32
	var ae, df, dg, dh, w, x, y, di, dj, dk, dl, dm, dn, K, do, dp int32
	var dq int32
	var dr, d, ds, af, dt, a0, a1, z, du, ag, A, a2, B, C float64
	j = 0
	a3 = m.G1
	if a3 == 2 {
		goto m
	}
	f = l0
	ah = j
	ai = j
	d = float64(0)
n:
	bb = m.G1
	if bb == 2 {
		goto o
	}
	g = j
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	c = ah
	am = j
	k = ai
	N = j
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	an = am
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
v:
	bp = m.G1
	ar = 0
	if base.B2i32(bp == ar)|base.B2i32(g == ar) != 0 {
		goto w
	}
	H = c
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	aH = H
z:
	S = aH
d:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	I = f
	e = S
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	s = I
D:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	z = d
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	ac = e
H:
	c8 = m.G1
	if c8 == 0 {
		aZ = s
		ad = ac
		a2 = z
		goto I
	}
	u = s
	h = ac
	A = z
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	aY = h
K:
	aZ = u
	ad = aY
	a2 = A
I:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	i = aZ
	v = ad
	B = a2
b:
	dd = m.G1
	if dd == 0 {
		goto M
	}
	ae = i
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dr = *(*float64)(unsafe.Add(a, uint32(D)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = a8
	ah = ba
	ai = a9
	d = dr
	goto n
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = y
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(K)+12)) = C
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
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
	aj = bj - 16
	m.G0 = aj
	L = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ak = 0
	al = base.B2i32(L&3 != ak)
	c = L
	am = al
	k = aj
	N = base.B2i32(L == ak) | al
	goto r
s:
	if N == 0 {
		goto R
	}
S:
	an = c & 1
	goto t
R:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl&31 == 4 {
		i = f
		v = c
		B = d
		goto b
	}
	goto S
u:
	if an != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 == 10 {
		goto e
	}
f:
	if N != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 15 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ap = base.B2i32(ao != 1)
	if ao != 1 {
		i = f
		v = ap
		B = d
		goto b
	}
	S = ap
	goto d
g:
	goto v
e:
	aq = base.B2i32(c == 1)
	if c == 1 {
		S = aq
		goto d
	}
	i = f
	v = aq
	B = d
	goto b
w:
	E = 0
	bq = m.G1
	if bq == 2 {
		goto T
	}
	n = c
	o = 1
	as = E
	at = E
	au = E
U:
	bA = m.G1
	if bA == 2 {
		goto V
	}
	O = E
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	F = as
	G = at
	p = au
Y:
	bJ = m.G1
	if G != 0 {
		goto Z
	}
	aw = 1
aa:
	if aw != 0 {
		goto ab
	}
	aB = F
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G1
	if b3 == 1 {
		w = f
		x = c
		C = d
		y = 0
		goto a
	}
	H = aF
	goto x
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bv
	o = bz
	as = bw
	at = bx
	au = by
	goto U
i:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aE
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aF = 0
	goto h
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	O = bG
	goto W
X:
	bI = m.G0
	av = bI - 16
	m.G0 = av
	F = 6
	G = base.B2i32(n == o)
	p = av
	goto Y
Z:
	aw = bJ
	goto aa
ab:
	bK = m.G1
	ax = 0
	if base.B2i32(bK == ax)|base.B2i32(O == ax) != 0 {
		goto ae
	}
	q = F
af:
	bN = m.G1
	if bN != 0 {
		goto ag
	}
	P = base.B2i32(q != 10)
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
aj:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(O == 1) != 0 {
		goto ak
	}
	ay = q
al:
	R = ay
am:
	bS = m.G1
	if bS != 0 {
		goto an
	}
	if R&-3 != 0 {
		goto ao
	}
	az = 0
ap:
	aA = az
aq:
	aB = aA
	goto ac
ae:
	m.StepsLeft = b - 1
	bL = Fn4917(m, n, o)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aC = F
		aD = G
		aE = 0
		goto i
	}
	q = bL
	goto af
ag:
	P = G
	goto ah
ai:
	if P != 0 {
		R = q
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	goto aj
ak:
	Q = 1
	m.StepsLeft = b - 1
	bQ = Fn5050(m, n, 140, Q, p)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == Q {
		aC = q
		aD = P
		aE = Q
		goto i
	}
	ay = bQ
	goto al
an:
	aA = R
	goto aq
ao:
	az = 6
	goto ap
ad:
	m.G0 = p + 16
	aF = aB
	goto h
y:
	aG = base.B2i32(H == 0)
	if H == 0 {
		i = f
		v = aG
		B = d
		goto b
	}
	aH = aG
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	I = base.B2i32(aI == 0)
	e = aI
	goto B
C:
	if I != 0 {
		u = I
		h = e
		A = d
		goto c
	}
	aJ = e & 3
	if aJ != 0 {
		u = aJ
		h = e
		A = d
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = base.B2i32(aK&31 != 5)
	if aK&31 != 5 {
		u = aL
		h = e
		A = d
		goto c
	}
	s = aL
	goto D
E:
	b8 = m.G1
	if b8 == 2 {
		goto ar
	}
	U = e
	V = 0
	af = float64(0)
as:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto at
	}
	aM = 0
au:
	if base.B2i32(cf == 0)|base.B2i32(aM == 0) != 0 {
		goto av
	}
	a0 = af
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = 1
	cy = m.G1
	if cy == aP {
		w = s
		x = e
		C = d
		y = aP
		goto a
	}
	z = a1
	goto F
ar:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	ds = *(*float64)(unsafe.Add(a, uint32(T)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cd
	V = ce
	af = ds
	goto as
ay:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aO
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(W))) = U
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = af
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	a1 = float64(0)
	goto j
at:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aM = cm
	goto au
av:
	aN = 1
	aO = 0
	m.StepsLeft = b - 1
	dt = Fn2859(m, U, V, aN, aO)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == aN {
		goto ay
	}
	a0 = dt
	goto aw
ax:
	a1 = a0
	goto j
G:
	X = 0
	cA = m.G1
	if cA == 2 {
		goto az
	}
	ag = z
	aQ = X
	aR = X
aA:
	cH = m.G1
	if cH == 2 {
		goto aB
	}
	Z = X
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	J = aQ
	aa = aR
aE:
	cR = m.G1
	aS = 0
	if base.B2i32(cR == aS)|base.B2i32(Z == aS) != 0 {
		goto aF
	}
	t = J
aG:
	cU = m.G1
	if cU == 0 {
		goto aH
	}
aI:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(Z == 1) != 0 {
		goto aJ
	}
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c7 = m.G1
	if c7 == 1 {
		w = s
		x = e
		C = z
		y = 2
		goto a
	}
	ac = aW
	goto H
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cE)))
	du = *(*float64)(unsafe.Add(a, uint32(Y)))
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ag = du
	aQ = cG
	aR = cF
	goto aA
l:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aV
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = ag
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	aW = 0
	goto k
aB:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Z = cN
	goto aC
aD:
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	J = cQ
	aa = cP
	goto aE
aF:
	m.StepsLeft = b - 1
	cS = Fn1440(m, J, aa, 4, 16)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aU = J
		aV = 0
		goto l
	}
	t = cS
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(t+8))) = ag
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4765(m, t)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cW = m.G1
	if cW == aT {
		aU = t
		aV = aT
		goto l
	}
	goto aK
aL:
	aW = t
	goto k
J:
	aX = 0
	m.StepsLeft = b - 1
	da = Fn5050(m, h, 3393, aX, aX)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		w = u
		x = h
		C = A
		y = 3
		goto a
	}
	aY = da
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return ad
M:
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	de = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = de
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16791301, k)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		w = ae
		x = v
		C = B
		y = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, y, av, aw, ax, ay, c, U, g, h, az int32
	var aA, aB, aC, aD, aE, aF, n, aG, z, aH, V, W, aI, X, aJ, Y int32
	var aK, Z, i, aL, o, aM, aN, H, aO, aa, A, I, J, aP, ab, aQ int32
	var aR, p, aS, aT, ac, f, j, e, aU, d, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, B, a3, a4, a5, a6, a7, a8, a9, ba, ad, bb, bc, ae, bd int32
	var be, bf, bg, bh, bi, af, bj, bk, bl, bm, bn, ag, ah, bo, k, bp int32
	var q, bq, br, bs, r, bt, C, bu, bv, D, K, bw, bx, ai, L, N int32
	var by, O, bz, bA, bB, bC, bD, P, bE, bF, bG, E, aj, ak, bH, bI int32
	var bJ, bK, bL, bM, bN, al, bO, bP, Q, R, S, bQ, am, bR, bS, an int32
	var bT, bU, bV, bW, bX, bY, bZ, T, b0, b1, b2, ao, b3, F, b4, b5 int32
	var b6, b7, ap, l, b8, s, t, u, v, w, b9, ca, cb, cc, cd, ce int32
	var G, cf, cg, ch int32
	x = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	c = l0
	U = x
	g = x
	h = x
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	n = x
j:
	aG = m.G1
	if aG != 0 {
		goto k
	}
	z = base.B2i32(c == 0)
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	A = z
	I = g
	J = h
n:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(n == ab) != 0 {
		goto o
	}
	p = I
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	ac = A
r:
	f = ac
	j = p
	e = J
a:
	aU = m.G1
	if aU != 0 {
		goto s
	}
	d = -1
t:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	k = f
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	q = c
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	r = e
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	L = q
	N = r
B:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
	F = L
D:
	b4 = m.G1
	if b4|F == 0 {
		l = d
		goto b
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
	ap = d
F:
	l = ap
b:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c = av
	U = aw
	g = ay
	h = ax
	goto h
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = u
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	n = aF
	goto j
k:
	z = U
	goto l
m:
	if z != 0 {
		f = z
		j = g
		e = h
		goto a
	}
	V = c & 3
	if V != 0 {
		f = V
		j = g
		e = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = base.B2i32(W&31 != 12)
	if W&31 != 12 {
		f = aI
		j = g
		e = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = base.B2i32(2 < uint32(X-1))
	if 2 < uint32(X-1) {
		f = aJ
		j = g
		e = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aK = base.B2i32(Y != 17109184)
	if Y != 17109184 {
		f = aK
		j = g
		e = h
		goto a
	}
	Z = 0
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if i != 0 {
		goto H
	}
	o = Z
I:
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if o < aM {
		goto J
	}
	H = Z
K:
	aO = base.B2i32(i != H)
	if i != H {
		f = i
		j = o
		e = aO
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aa != 0 {
		l = o
		goto b
	}
	A = i
	I = o
	J = aa
	goto n
H:
	aL = *(*int32)(unsafe.Add(a, uint32(i+68)))
	o = aL & 16777215
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(o*12)+uint32(_consts[11])))
	H = aN
	goto K
o:
	m.StepsLeft = b - 1
	aQ = Fn603(m, A)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = c
		t = A
		u = I
		v = J
		w = 0
		goto c
	}
	p = aQ
	goto p
q:
	aT = base.B2i32(0 <= p)
	if 0 <= p {
		l = p
		goto b
	}
	ac = aT
	goto r
s:
	d = j
	goto t
u:
	aW = m.G1
	if aW == 2 {
		goto L
	}
	B = c
M:
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto N
	}
	ad = 0
O:
	if base.B2i32(a3 == 0)|base.B2i32(ad == 0) != 0 {
		goto P
	}
	ae = B
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = 1
	bo = m.G1
	if bo == ah {
		s = c
		t = f
		u = d
		v = e
		w = ah
		goto c
	}
	k = ag
	goto v
L:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	B = a2
	goto M
S:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + af
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = B
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + af
	ag = 0
	goto d
N:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn2847(m, B, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto S
	}
	ae = bb
	goto Q
R:
	ag = ae
	goto d
w:
	if k == 2 {
		l = d
		goto b
	}
	q = 0
	goto x
y:
	m.StepsLeft = b - 1
	br = Fn604(m, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		s = q
		t = k
		u = d
		v = e
		w = 2
		goto c
	}
	r = br
	goto z
A:
	if r < 0 {
		D = q
		K = r
		goto e
	}
	C = r & 16777215
	bu = *(*int32)(unsafe.Add(a, _consts[10]))
	if bu <= C {
		D = q
		K = C
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C*12)+uint32(_consts[11])))
	D = bv
	K = C
e:
	bw = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bw != 1 {
		l = d
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D+71))))
	ai = bx & 1
	if ai != 0 {
		l = d
		goto b
	}
	L = ai
	N = K
	goto B
C:
	O = 0
	bz = m.G1
	if bz == 2 {
		goto T
	}
	E = k
	aj = O
	ak = O
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	al = O
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	R = aj
	S = ak
Y:
	bQ = m.G1
	am = 0
	if base.B2i32(bQ == am)|base.B2i32(al == am) != 0 {
		goto Z
	}
	an = E
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		s = L
		t = k
		u = d
		v = N
		w = 3
		goto c
	}
	F = ao
	goto D
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	E = bE
	aj = bG
	ak = bF
	goto U
ac:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = E
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	ao = 0
	goto f
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	al = bN
	goto W
X:
	bP = m.G0
	Q = bP - 16
	m.G0 = Q
	R = Q + 12
	S = Q
	goto Y
Z:
	m.StepsLeft = b - 1
	bR = Fn4059(m, E, R)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ac
	}
	an = bR
	goto aa
ab:
	m.G0 = S + 16
	ao = an
	goto f
E:
	m.StepsLeft = b - 1
	b6 = Fn605(m, F)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		s = F
		t = k
		u = d
		v = N
		w = 4
		goto c
	}
	ap = b6
	goto F
G:
	m.StepsLeft = b
	return l
}
func Fn603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, c, J, Y int32
	var K, Z, L, aY, aZ, a0, a1, a2, a3, a4, o, a5, a6, aa, a7, w int32
	var p, a8, x, a9, ab, j, ba, bb, bc, bd, be, k, bf, bg, bh, bi int32
	var bj, bk, N, ac, ad, ae, af, ag, bl, bm, bn, bo, bp, bq, br, ah int32
	var bs, ai, aj, bt, bu, q, ak, r, s, bv, bw, al, am, bx, by, O int32
	var an, bz, P, Q, R, bA, bB, ao, bC, ap, S, T, bD, aq, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, ar, bM, as, bN, bO, bP, bQ, bR, bS, l int32
	var bT, bU, bV, bW, at, bX, au, av, aw, bY, ax, g, d, e, bZ, ay int32
	var az, aA, U, b0, aB, b1, y, b2, z, b3, b4, aC, b5, A, b6, b7 int32
	var aD, aE, aF, aG, t, B, b8, b9, C, ca, cb, cc, aH, cd, aI, f int32
	var u, v, ce, cf, aJ, V, cg, aK, ch, W, ci, cj, X, ck, cl, cm int32
	var aL, aM, cn, D, E, F, G, H, I, co, cp, cq, cr, cs, ct, n int32
	var cu, cv, cw int32
	_ = bE
	h = 0
	aN = m.G1
	if aN == 2 {
		goto g
	}
	c = l0
	J = h
	Y = h
	K = h
	Z = h
	L = h
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	o = h
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	w = Y
	p = Z
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	x = w
n:
	a9 = m.G1
	ab = 0
	if base.B2i32(a9 == ab)|base.B2i32(o == ab) != 0 {
		goto o
	}
p:
	at = x
q:
	bX = m.G1
	if bX == 0 {
		goto r
	}
	ax = J
	g = at
	d = K
	e = L
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	y = ax
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	z = y
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	A = g
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	aE = A
	aF = e
A:
	aG = z
	t = aE
	B = aF
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	C = aG
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
	aH = C
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	aI = aH
H:
	f = aI
	u = t
	v = B
a:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	W = u
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	X = c
L:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	aL = f
N:
	aM = aL
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aS
	J = aX
	Y = aT
	K = aU
	Z = aV
	L = aW
	goto h
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = I
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = H
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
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
	o = a4
	goto j
k:
	a6 = m.G0
	aa = a6 - 16
	m.G0 = aa
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	w = a7
	p = aa
	goto l
m:
	if w != 0 {
		at = w
		goto q
	}
	x = p + 12
	goto n
o:
	j = 0
	ba = m.G1
	if ba == 2 {
		goto Q
	}
	N = x
	ac = j
	ad = j
	ae = j
	af = j
	ag = j
R:
	bl = m.G1
	if bl == 2 {
		goto S
	}
	ah = j
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	q = ac
	ak = ad
	r = af
	s = ag
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	P = q
	Q = ak
	R = s
X:
	bA = m.G1
	if bA == 0 {
		goto Y
	}
	S = Q
	T = ae
Z:
	bD = m.G1
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(ah == aq) != 0 {
		goto aa
	}
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
e:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
c:
	bL = m.G1
	if bL == 0 {
		goto ae
	}
f:
	bW = m.G1
	if bW == 1 {
		D = c
		E = J
		F = x
		G = K
		H = L
		I = 0
		goto b
	}
	goto p
Q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = bf
	ac = bg
	ad = bh
	ae = bk
	af = bi
	ag = bj
	goto R
af:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	goto f
S:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ah = br
	goto T
U:
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = ai + 32
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	q = bu
	ak = aj
	r = ai
	s = bt
	goto V
W:
	if q == 0 {
		goto ag
	}
	if q != s {
		O = q
		goto d
	}
	goto c
d:
	an = r + 45
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	P = O
	Q = base.B2i32(bz != 1)
	R = an
	goto X
ah:
	am = al + 12
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if s == bx {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	O = by
	goto d
ag:
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if al != 0 {
		goto ah
	}
	if s != 0 {
		O = 0
		goto d
	}
	goto c
Y:
	if Q != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = bB + 28
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(bC+24)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13]))) = 0
	S = ap + 88
	T = ao
	goto Z
aa:
	m.StepsLeft = b - 1
	bE = Fn5860(m, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto af
	}
	goto ab
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	m.StepsLeft = b - 1
	Fn4418(m, bI+80)
	a = m.M
	b = m.StepsLeft
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bJ != 0 {
		goto ai
	}
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = P
	goto c
ae:
	ar = r + 36
	bM = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bM + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	goto f
r:
	au = *(*int32)(unsafe.Add(a, uint32(c+68)))
	av = au & 16777215
	aw = av * 12
	bY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	ax = aw + 17854064
	g = av
	d = bY
	e = au
	goto s
t:
	if d == 0 {
		goto aj
	}
	ay = -1
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	if az <= 0 {
		f = ay
		u = g
		v = e
		goto a
	}
	aA = az
	U = 17854060
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b0 != d {
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = b1
	goto u
aj:
	f = -2
	u = g
	v = e
	goto a
al:
	aB = aA - 1
	if aB != 0 {
		aA = aB
		U = U + 12
		goto ak
	}
	f = ay
	u = g
	v = e
	goto a
v:
	if y != 0 {
		aG = y
		t = g
		B = e
		goto B
	}
	z = -1
	goto w
x:
	m.StepsLeft = b - 1
	b4 = Fn603(m, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b5 = m.G1
	if b5 == aC {
		D = c
		E = z
		F = g
		G = d
		H = e
		I = aC
		goto b
	}
	A = b4
	goto y
z:
	b7 = base.B2i32(A < 0)
	if A < 0 {
		f = z
		u = b7
		v = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+68)))
	aE = aD & 16777215
	aF = aD
	goto A
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = b9
	goto D
E:
	m.StepsLeft = b - 1
	cb = Fn612(m, t, C, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		D = c
		E = C
		F = t
		G = d
		H = B
		I = 2
		goto b
	}
	aH = cb
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c+68))) = B
	aI = t
	goto H
I:
	cf = *(*int32)(unsafe.Add(a, _consts[12]))
	if cf == 0 {
		goto am
	}
an:
	W = base.B2i32(f != -2)
	goto J
am:
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	V = aJ + 36
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	aK = cg - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aK
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if ch == 0 {
		goto ao
	}
ap:
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(aJ+32))) = 0
	goto ap
K:
	if W != 0 {
		aM = f
		goto O
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	X = cj
	goto L
M:
	m.StepsLeft = b - 1
	cl = Fn607(m, X)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		D = X
		E = f
		F = W
		G = d
		H = v
		I = 3
		goto b
	}
	aL = cl
	goto N
P:
	m.G0 = p + 16
	m.StepsLeft = b
	return aM
}
func Fn605(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aE, aF, aG, aH, aI, i, aJ, aK, aL, aM, aN, c, ag, O, ah int32
	var A, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, P, ai, B, d, aX int32
	var C, aY, D, j, aZ, aj, a0, a1, E, a2, a3, F, ak, al, am, k int32
	var l, a4, a5, an, a6, Q, a7, g, ao, a8, ap, a9, R, G, ba, aq int32
	var S, ar, H, bb, bc, I, T, U, V, bd, be, bf, J, n, as, o int32
	var bg, bh, p, bi, bj, bk, W, bl, X, bm, K, bn, bo, bp, bq, br int32
	var q, bs, bt, bu, bv, bw, L, r, at, au, av, bx, by, bz, bA, bB int32
	var bC, bD, Y, bE, bF, aw, bG, bH, e, Z, bI, bJ, bK, N, aa, bL int32
	var ax, ay, bM, bN, ab, bO, bP, bQ, ac, ad, ae, bR, af, bS, bT, bU int32
	var az, aA, aB, aC, bV, bW, bX, bY, bZ, b0, s, b1, b2, b3, b4, b5 int32
	var aD, t, b6, u, v, w, x, y, b7, b8, b9, ca, cb, cc, z, cd int32
	var ce, cf int32
	_ = bS
	h = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	c = l0
	ag = h
	O = h
	ah = h
	A = h
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	f = h
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	B = ag
	d = ah
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	D = B
	j = O
n:
	aZ = m.G1
	aj = 0
	if base.B2i32(aZ == aj)|base.B2i32(f == aj) != 0 {
		goto o
	}
	E = D
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	al = E
	am = j
r:
	k = al
	l = am
c:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	Q = l
t:
	a7 = m.G1
	if a7 == 0 {
		t = Q
		goto b
	}
	g = k
	ao = Q
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	R = ao
	G = A
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	I = c
	T = g
	U = R
	V = G
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	J = I
	n = T
	as = U
	o = V
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	p = as
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	W = n
G:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	X = J
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	b5 = m.G1
	if b5 != 0 {
		goto L
	}
	aD = 0
M:
	t = aD
b:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aJ
	ag = aN
	O = aK
	ah = aL
	A = aM
	goto h
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = y
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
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
	f = aU
	goto j
k:
	aW = m.G0
	P = aW - 32
	m.G0 = P
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = ai
	B = base.B2i32(c == ai)
	d = P
	goto l
m:
	if B != 0 {
		k = B
		l = O
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = base.B2i32(C == 0)
	if C == 0 {
		k = aY
		l = C
		goto c
	}
	D = d + 28
	j = C
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn3944(m, j, c, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		u = c
		v = D
		w = j
		x = A
		y = 0
		goto a
	}
	E = a0
	goto p
q:
	a3 = base.B2i32(E == 0)
	if E == 0 {
		k = a3
		l = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = base.B2i32(0 <= F)
	if 0 <= F {
		g = F
		ao = ak
		goto u
	}
	al = F
	am = ak
	goto r
s:
	m.StepsLeft = b - 1
	a5 = Fn607(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	a6 = m.G1
	if a6 == an {
		u = c
		v = k
		w = l
		x = A
		y = an
		goto a
	}
	Q = a5
	goto t
v:
	ap = g & 16777215
	a9 = *(*int32)(unsafe.Add(a, _consts[10]))
	R = ap
	G = base.B2i32(a9 <= ap)
	goto w
x:
	if G == 0 {
		goto O
	}
	ar = G
P:
	H = 2147483647
	bb = base.B2i32(g == H)
	if g == H {
		t = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	I = bc
	T = bb
	U = H
	V = ar
	goto y
O:
	aq = R * 12
	S = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	if S != 0 {
		J = c
		n = g
		as = aq + 17854060
		o = S
		goto C
	}
	ar = S
	goto P
z:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16858584, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		u = I
		v = T
		w = U
		x = V
		y = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		p = n
		goto E
	}
	t = n
	goto b
F:
	m.StepsLeft = b - 1
	bj = Fn603(m, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		u = J
		v = n
		w = p
		x = o
		y = 3
		goto a
	}
	W = bj
	goto G
H:
	if 0 <= W {
		t = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	X = d + 16
	goto I
J:
	K = 0
	bn = m.G1
	if bn == 2 {
		goto Q
	}
	L = 16860801
	r = X
	at = K
	au = K
	av = K
R:
	bx = m.G1
	if bx == 2 {
		goto S
	}
	Y = K
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	e = at
	Z = au
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	N = Z
	aa = av
X:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(Y == ax) != 0 {
		goto Y
	}
	ab = r
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	ac = L
	ad = ab
	ae = N
ab:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(Y == 1) != 0 {
		goto ac
	}
d:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
e:
	b4 = m.G1
	if b4 == 1 {
		u = X
		v = W
		w = p
		x = o
		y = 4
		goto a
	}
	goto K
Q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = bs
	r = bw
	at = bt
	au = bu
	av = bv
	goto R
f:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aC
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	goto e
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Y = bD
	goto T
U:
	bF = m.G0
	aw = bF - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bG = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = aw
	Z = base.B2i32(bH == 2)
	goto V
W:
	if Z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	m.StepsLeft = b - 1
	bJ = Fn5106(m, e+8)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = bJ
	aa = bK
	goto X
Y:
	ay = 0
	m.StepsLeft = b - 1
	bM = Fn1023(m, ay, N, aa, L, r)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		az = L
		aA = r
		aB = N
		aC = ay
		goto f
	}
	ab = bM
	goto Z
aa:
	bP = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	bQ = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = bP
	ad = bQ
	ae = e + 12
	goto ab
ac:
	af = 1
	m.StepsLeft = b - 1
	bS = Fn5004(m, ac, ad, af, ae)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == af {
		az = ac
		aA = ad
		aB = ae
		aC = af
		goto f
	}
	goto d
ad:
	m.G0 = e + 16
	goto e
L:
	aD = p
	goto M
N:
	m.G0 = d + 32
	m.StepsLeft = b
	return t
}
func Fn631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, ag, d, c, G int32
	var w, H, r, ah, ai, aj, ak, al, am, an, e, ao, I, J, D, g int32
	var ap, K, aq, ar, s, as, at, L, au, t, av, aw, ax, x, ay, az int32
	var y, u, aA, aB, aC, z, aD, N, aE, aF, v, aG, aH, O, A, E int32
	var B, aI, aJ, aK, C, aL, P, aM, aN, h, Q, R, aO, aP, S, T int32
	var U, F, aQ, aR, aS, V, aT, i, j, k, l, n, o, aU, aV, aW int32
	var aX, aY, aZ, p, a0, a1, a2 int32
	q = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	c = l1
	G = q
	w = q
	H = q
	r = q
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = q
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	D = G
	g = H
i:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(e == K) != 0 {
		goto j
	}
	s = D
k:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	t = w
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto n
	}
	x = s
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	y = x
	u = r
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
	z = d
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	A = z
	E = y
	B = t
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
	C = c
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	T = A
	U = C
	F = E
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	V = F
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	d = ab
	c = ag
	G = ac
	w = ad
	H = ae
	r = af
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 24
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
	e = an
	goto g
h:
	I = m.G0
	J = I - 16
	m.G0 = J
	D = I
	g = J
	goto i
j:
	m.StepsLeft = b - 1
	aq = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = d
		j = c
		k = D
		l = w
		n = r
		o = 0
		goto a
	}
	s = aq
	goto k
l:
	m.StepsLeft = b - 1
	at = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		i = d
		j = c
		k = s
		l = w
		n = r
		o = L
		goto a
	}
	t = at
	goto m
n:
	m.StepsLeft = b - 1
	aw = Fn630(m, d, c, s, t)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = d
		j = c
		k = s
		l = t
		n = r
		o = 2
		goto a
	}
	x = aw
	goto o
p:
	if x != 0 {
		V = x
		goto C
	}
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	y = 0
	u = az
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = d
		j = c
		k = y
		l = t
		n = u
		o = 3
		goto a
	}
	z = aB
	goto s
t:
	if z < 0 {
		v = y
		goto b
	}
	N = z & 16777215
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	if aE <= N {
		v = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N*12)+uint32(_consts[11])))
	v = aF
b:
	aG = *(*int32)(unsafe.Add(a, _consts[19]))
	if aG != v {
		goto E
	}
	O = 16907015
F:
	A = 0
	E = v
	B = O
	goto u
E:
	aH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	O = aH
	goto F
v:
	m.StepsLeft = b - 1
	aJ = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = A
		j = c
		k = E
		l = B
		n = u
		o = 4
		goto a
	}
	C = aJ
	goto w
x:
	if C < 0 {
		h = A
		goto c
	}
	P = C & 16777215
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if aM <= P {
		h = 0
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P*12)+uint32(_consts[11])))
	h = aN
c:
	Q = 16907015
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = base.B2i32(R == h)
	if R == h {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = aP
H:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	T = h
	U = Q
	F = aO
	goto y
G:
	S = Q
	goto H
z:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16801837, g)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = T
		j = U
		k = F
		l = B
		n = u
		o = 5
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return V
}
func Fn642(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aD, aE, aF, aG, aH, p, aI, aJ, aK, aL, C, D, R, E, aM int32
	var aN, aO, aP, aQ, aR, aS, i, aT, aU, S, c, aV, T, aW, aX, aY int32
	var aZ, a0, a1, a2, U, a3, a4, a5, a6, a7, a8, a9, V, ba, W, X int32
	var Y, bb, Z, q, bc, aa, bd, be, ab, bf, bg, bh, bi, bj, bk, ac int32
	var bl, bm, bn, bo, bp, ad, bq, r, br, F, ae, af, j, e, s, bs int32
	var k, bt, bu, ag, bv, t, bw, bx, ah, by, ai, G, u, bz, bA, v int32
	var bB, w, bC, f, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN int32
	var H, aj, ak, al, am, an, bO, bP, bQ, bR, bS, bT, bU, ao, bV, ap int32
	var aq, bW, bX, l, ar, n, o, bY, bZ, as, at, b0, b1, I, au, b2 int32
	var J, K, L, b3, b4, av, b5, aw, N, O, b6, ax, b7, b8, b9, ca int32
	var cb, cc, cd, ce, ay, cf, az, cg, ch, ci, cj, ck, cl, h, cm, cn int32
	var co, cp, aA, cq, cr, P, cs, ct, cu, cv, cw, aB, Q, cx, aC, cy int32
	var cz, x, y, z, A, cA, cB, cC, cD, cE, cF, B, cG, cH, cI int32
	_, _ = b7, ct
	d = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	C = d
	D = d
	R = d
	E = d
j:
	aM = m.G1
	if aM == 2 {
		goto k
	}
	i = d
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	c = R
n:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(i == T) != 0 {
		goto o
	}
	r = D
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	j = C
	e = r
	s = E
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	k = s
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	t = j
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	ai = t
x:
	G = ai
	u = k
e:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	v = G
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	w = v
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
D:
	aA = w
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	P = aA
G:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
c:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	C = aI
	D = aL
	R = aJ
	E = aK
	goto j
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = A
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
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
	aU = m.G0
	S = aU - 16
	m.G0 = S
	c = S
	goto n
o:
	aW = m.G1
	if aW == 2 {
		goto L
	}
	U = 0
M:
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	V = d
O:
	ba = m.G1
	if ba == 0 {
		goto P
	}
	q = U
Q:
	bc = m.G1
	aa = 0
	if base.B2i32(bc == aa)|base.B2i32(V == aa) != 0 {
		goto R
	}
	ab = q
S:
	bf = m.G1
	if bf == 0 {
		ad = ab
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bq = m.G1
	if bq == 1 {
		x = C
		y = D
		z = E
		A = 0
		goto a
	}
	r = ad
	goto p
L:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = a2
	goto M
T:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ac
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = q
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ac
	ad = 0
	goto f
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	V = a9
	goto O
P:
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	if W != 0 {
		goto U
	}
	X = 17882212
	*(*int32)(unsafe.Add(a, _consts[20])) = X
	Y = X
V:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bb != 0 {
		goto W
	}
	Z = 16875424
X:
	q = Z
	goto Q
U:
	Y = W
	goto V
W:
	Z = 16889551
	goto X
R:
	m.StepsLeft = b - 1
	bd = Fn605(m, q)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto T
	}
	ab = bd
	goto S
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	if r < F {
		goto Y
	}
	af = r
Z:
	j = ae
	e = af
	s = base.B2i32(ae == F)
	goto r
Y:
	af = 1
	goto Z
s:
	if s != 0 {
		G = j
		u = s
		goto e
	}
	k = c + 12
	goto t
u:
	m.StepsLeft = b - 1
	bu = Fn3944(m, j, 16846375, k)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bv = m.G1
	if bv == ag {
		x = j
		y = e
		z = k
		A = ag
		goto a
	}
	t = bu
	goto v
w:
	bx = base.B2i32(t == 0)
	if t == 0 {
		G = bx
		u = k
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = base.B2i32(0 <= ah)
	if 0 <= ah {
		goto c
	}
	ai = by
	goto x
y:
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	v = bA
	goto z
A:
	if v != 0 {
		aA = v
		goto E
	}
	w = c + 8
	goto B
C:
	f = 0
	bD = m.G1
	if bD == 2 {
		goto aa
	}
	H = w
	aj = f
	ak = f
	al = f
	am = f
	an = f
ab:
	bO = m.G1
	if bO == 2 {
		goto ac
	}
	ao = f
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	l = aj
	ar = ak
	n = am
	o = an
af:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
	J = l
	K = ar
	L = o
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	N = K
	O = al
aj:
	b6 = m.G1
	ax = 0
	if base.B2i32(b6 == ax)|base.B2i32(ao == ax) != 0 {
		goto ak
	}
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
g:
	cd = m.G1
	if cd == 0 {
		goto an
	}
b:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
h:
	cp = m.G1
	if cp == 1 {
		x = w
		y = e
		z = u
		A = 2
		goto a
	}
	goto D
aa:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = bI
	aj = bJ
	ak = bK
	al = bN
	am = bL
	an = bM
	goto ab
ap:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	goto h
ac:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ao = bU
	goto ad
ae:
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = ap + 32
	bW = *(*int32)(unsafe.Add(a, uint32(aq)))
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	l = bX
	ar = aq
	n = ap
	o = bW
	goto af
ag:
	if l == 0 {
		goto aq
	}
	if l != o {
		I = l
		goto d
	}
	goto b
d:
	au = n + 45
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	J = I
	K = base.B2i32(b2 != 1)
	L = au
	goto ah
ar:
	at = as + 12
	b0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if o == b0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(at)))
	I = b1
	goto d
aq:
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if as != 0 {
		goto ar
	}
	if o != 0 {
		I = 0
		goto d
	}
	goto b
ai:
	if K != 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	av = b4 + 28
	b5 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[13]))) = 0
	N = aw + 88
	O = av
	goto aj
ak:
	m.StepsLeft = b - 1
	b7 = Fn5860(m, N)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ap
	}
	goto al
am:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+24)))
	m.StepsLeft = b - 1
	Fn4418(m, cb+80)
	a = m.M
	b = m.StepsLeft
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cc != 0 {
		goto as
	}
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(n+32))) = J
	goto b
ao:
	ay = n + 36
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	*(*int32)(unsafe.Add(a, uint32(H))) = az
	goto h
F:
	cr = *(*int32)(unsafe.Add(a, _consts[15]))
	P = cr
	goto G
H:
	m.StepsLeft = b - 1
	ct = Fn3952(m, P, 16846375, e)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		x = P
		y = e
		z = u
		A = 3
		goto a
	}
	goto I
J:
	cw = *(*int32)(unsafe.Add(a, _consts[12]))
	if cw != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = aB + 36
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = cx - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aC
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cy == 0 {
		goto at
	}
au:
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(aB+32))) = 0
	goto au
K:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, K, b, d, C int32
	var L, al, am, an, ao, ap, aq, ar, j, as, at, N, D, k, au, p int32
	var av, q, aw, O, ax, ay, E, g, az, r, aA, P, aB, Q, F, G int32
	var H, s, aC, R, aD, aE, l, aF, aG, S, aH, t, aI, aJ, aK, n int32
	var aL, aM, aN, f, T, u, U, aO, aP, V, v, I, W, X, aQ, h int32
	var Y, J, Z, aR, aS, aT, w, aU, aa, e, aV, x, y, z, A, aW int32
	var aX, aY, aZ, a0, a1, o, a2, a3, a4 int32
	B = 0
	ab = m.G1
	if ab == 2 {
		goto i
	}
	K = l0
	b = l1
	d = l2
	C = B
	L = B
j:
	al = m.G1
	if al == 2 {
		goto k
	}
	j = B
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	D = K
	k = L
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	H = D
	s = C
p:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(j == R) != 0 {
		goto q
	}
	l = H
r:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	t = s
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	n = b
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	J = l
	Z = n
x:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	w = J
c:
	aU = m.G1
	if aU != 0 {
		goto B
	}
	aa = 2
C:
	e = aa
a:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = ag
	b = ak
	d = ah
	C = ai
	L = aj
	goto j
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = A
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	m.StepsLeft = c
	return 0
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	j = ar
	goto l
m:
	at = m.G0
	N = at - 16
	m.G0 = N
	D = base.B2i32(b == 0)
	k = N
	goto n
o:
	if D != 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	p = 2
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	q = av & 31
	if 20 < uint32(q) {
		e = p
		goto a
	}
	if int32(1)<<(uint(q)%32)&1050720 != 0 {
		E = q
		goto f
	}
	if q != 12 {
		e = p
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(aw-1) {
		e = p
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ax = base.B2i32(O != 17109184)
	if O != 17109184 {
		e = p
		goto a
	}
	E = ax
f:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	g = 2
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	r = az & 31
	if 20 < uint32(r) {
		e = g
		goto a
	}
	if int32(1)<<(uint(r)%32)&1050720 != 0 {
		F = g
		G = r
		goto h
	}
	if r != 12 {
		e = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 < uint32(aA-1) {
		e = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aB = base.B2i32(P != 17109184)
	if P != 17109184 {
		e = g
		goto a
	}
	F = g
	G = aB
h:
	H = F
	s = G
	goto p
e:
	ay = base.B2i32(b&255 != 14)
	if b&255 != 14 {
		w = ay
		goto c
	}
	E = C
	goto f
g:
	Q = base.B2i32(d&255 != 14)
	if d&255 != 14 {
		w = Q
		goto c
	}
	F = Q
	G = E
	goto h
q:
	m.StepsLeft = c - 1
	aD = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		x = H
		y = b
		z = s
		A = 0
		goto b
	}
	l = aD
	goto r
s:
	m.StepsLeft = c - 1
	aG = Fn604(m, d)
	a = m.M
	c = m.StepsLeft
	S = 1
	aH = m.G1
	if aH == S {
		x = l
		y = b
		z = s
		A = S
		goto b
	}
	t = aG
	goto t
u:
	m.StepsLeft = c - 1
	aJ = Fn630(m, b, d, l, t)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		x = l
		y = b
		z = t
		A = 2
		goto b
	}
	n = aJ
	goto v
w:
	aM = base.B2i32(n == 0)
	if n == 0 {
		w = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+68)))
	f = aN & 16777215
	T = base.B2i32(255 < uint32(f))
	if T == 0 {
		goto E
	}
	Y = T
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	J = Y
	Z = f
	goto x
E:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if U&8192 != 0 {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(u+8)))
	V = aO
	v = aP
H:
	I = 2
	if v == 0 {
		h = I
		goto d
	}
	if f < 0 {
		goto I
	}
	if v <= f {
		h = I
		goto d
	}
	X = f
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(V+X<<2)))
	h = aQ
d:
	if h != 2 {
		e = h
		goto a
	}
	Y = h
	goto F
G:
	V = u + 8
	v = int32(uint32(U)>>15) & 127
	goto H
I:
	W = v + f
	if 0 <= W {
		X = W
		goto J
	}
	h = I
	goto d
y:
	m.StepsLeft = c - 1
	Fn1035(m, 16788682, k)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		x = J
		y = Z
		z = t
		A = 3
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aa = w
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = c
	return e
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bG, bH, bI, bJ, bK, A, bL, bM, bN, bO, bP, B, F, d, aQ int32
	var r, bQ, bR, bS, bT, bU, bV, bW, e, bX, bY, bZ, b0, u, b1, aR int32
	var G, H, b2, aS, aT, b3, b4, b5, b6, b7, b8, b9, aU, ca, cb, cc int32
	var cd, ce, cf, cg, aV, ch, ci, I, cj, aW, aX, ck, cl, aY, cm, cn int32
	var co, cp, cq, cr, aZ, cs, ct, cu, cv, cw, a0, cx, Z, cy, v, C int32
	var J, cz, cA, a1, a2, a3, w, f, cB, cC, K, cD, a4, cE, cF, cG int32
	var cH, cI, cJ, cK, g, cL, cM, cN, cO, cP, cQ, cR, aa, cS, a5, cT int32
	var cU, cV, a6, cW, cX, cY, cZ, a7, c0, a8, c1, a9, c2, c3, c4, c5 int32
	var c6, ba, c7, c8, c9, da, db, bb, bc, dc, c, dd, de, s, df, ab int32
	var dg, dh, di, dj, dk, ac, dl, dm, dn, h, ad, L, do, dp, dq, dr int32
	var ds, dt, du, N, dv, ae, dw, af, bd, be, bf, dx, dy, bg, dz, dA int32
	var bh, dB, dC, dD, dE, dF, ag, dG, dH, dI, dJ, dK, dL, ah, dM, dN int32
	var dO, bi, dP, bj, dQ, dR, x, dS, ai, dT, dU, dV, dW, dX, aj, dY int32
	var dZ, d0, i, ak, O, d1, d2, d3, d4, d5, d6, d7, P, d8, al, d9 int32
	var am, bk, bl, bm, ea, eb, bn, ec, ed, bo, ee, ef, eg, eh, ei, an int32
	var ej, ek, el, em, en, eo, ao, ep, eq, er, bp, es, bq, et, eu, D int32
	var ev, ap, ew, ex, ey, ez, eA, aq, eB, eC, eD, j, ar, as, eE, eF int32
	var eG, eH, eI, eJ, eK, Q, eL, at, eM, au, br, bs, bt, eN, eO, bu int32
	var eP, eQ, bv, eR, eS, eT, eU, eV, av, eW, eX, eY, eZ, e0, e1, aw int32
	var e2, e3, e4, e5, e6, R, e7, e8, e9, fa, fb, y, fc, fd, fe, ff int32
	var fg, fh, ax, S, ay, T, az, bw, fi, fj, fk, fl, fm, fn, fo, aA int32
	var fp, fq, t, aB, U, aC, V, fr, bx, aD, fs, by, bz, ft, fu, aE int32
	var fv, fw, aF, aG, fx, fy, bA, fz, fA, bB, bC, bD, bE, fB, fC, fD int32
	var fE, fF, fG, z, fH, fI, fJ, fK, fL, bF, aH, aI, aJ, aK, fM, fN int32
	var W, fO, fP, fQ, X, aL, aM, aN, aO, fR, aP, fS, fT, k, l, n int32
	var o, p, q, fU, fV, fW, fX, fY, fZ, E, f0, f1, f2 int32
	_ = fy
	Y = 0
	bG = m.G1
	if bG == 2 {
		goto u
	}
	B = l0
	F = l1
	d = l2
	aQ = Y
	r = Y
v:
	bQ = m.G1
	if bQ == 2 {
		goto w
	}
	e = Y
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	u = aQ
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	G = B
	H = F
B:
	b2 = m.G1
	aS = 0
	if base.B2i32(b2 == aS)|base.B2i32(e == aS) != 0 {
		goto C
	}
	Z = u
D:
	cy = m.G1
	if cy == 0 {
		a3 = G
		w = H
		f = Z
		goto E
	}
	v = G
	C = H
	J = Z
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	a1 = C
	a2 = J
H:
	a3 = v
	w = a1
	f = a2
E:
	cB = m.G1
	if cB == 0 {
		goto I
	}
	K = a3
J:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
	c = K
L:
	dd = m.G1
	if dd == 0 {
		goto M
	}
	s = r
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	bj = d
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	x = bj
R:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bq = w
T:
	et = m.G1
	if et == 0 {
		goto U
	}
	D = bq
V:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
X:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	bF = c
	aH = D
	aI = x
	aJ = f
	aK = s
ab:
	fM = m.G1
	if fM == 0 {
		goto ac
	}
	W = bF
ad:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
af:
	fQ = m.G1
	if fQ == 0 {
		goto ag
	}
	X = W
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
k:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
ai:
	fT = m.G1
	if fT == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bL
	F = bP
	d = bM
	aQ = bN
	r = bO
	goto v
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = q
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 20
	m.StepsLeft = b
	return 0
w:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	e = bW
	goto x
y:
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	m.StepsLeft = b - 1
	b0 = Fn4896(m, bZ)
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(base.B2i32(b0 != 0) == 0)
	goto z
A:
	if u != 0 {
		v = B
		C = F
		J = u
		goto F
	}
	aR = base.B2i32(0 < B)
	if 0 < B {
		bF = aR
		aH = F
		aI = d
		aJ = u
		aK = r
		goto ab
	}
	G = aR
	H = 2
	goto B
C:
	aT = 0
	b3 = m.G1
	if b3 == 2 {
		goto ak
	}
	aU = aT
al:
	ca = m.G1
	if ca == 2 {
		goto am
	}
	aV = aT
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
	I = aU
ap:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(aV == aW) != 0 {
		goto aq
	}
	aY = I
ar:
	cm = m.G1
	if cm == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cx = m.G1
	if cx == 1 {
		k = G
		l = H
		n = d
		o = u
		p = r
		q = 0
		goto a
	}
	Z = a0
	goto D
ak:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aU = b9
	goto al
at:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aX
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aZ
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = I
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aZ
	a0 = 0
	goto l
am:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aV = cg
	goto an
ao:
	ci = *(*int32)(unsafe.Add(a, _consts[22]))
	I = ci
	goto ap
aq:
	aX = 0
	m.StepsLeft = b - 1
	ck = Fn2943(m, I, aX)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto at
	}
	aY = ck
	goto ar
as:
	a0 = aY
	goto l
G:
	if v <= 0 {
		X = v
		aL = C
		aM = d
		aN = J
		aO = r
		goto k
	}
	if v != 1 {
		X = v
		aL = C
		aM = d
		aN = J
		aO = r
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = cA
	a2 = 2
	goto H
I:
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	K = cC
	goto J
K:
	a4 = 0
	cE = m.G1
	if cE == 2 {
		goto au
	}
	g = K
av:
	cL = m.G1
	if cL == 2 {
		goto aw
	}
	aa = a4
ax:
	cS = m.G1
	if cS != 0 {
		goto ay
	}
	a5 = base.B2i32(g == 0)
az:
	cT = m.G1
	if cT == 0 {
		goto aA
	}
aB:
	cV = m.G1
	a6 = 0
	if base.B2i32(cV == a6)|base.B2i32(aa == a6) != 0 {
		goto aC
	}
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
aF:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(aa == 1) != 0 {
		goto aG
	}
	a8 = g
aH:
	c1 = m.G1
	if c1 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = 1
	dc = m.G1
	if dc == bc {
		k = K
		l = w
		n = d
		o = f
		p = r
		q = bc
		goto a
	}
	c = bb
	goto L
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	g = cK
	goto av
n:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a9
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + ba
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = g
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + ba
	bb = 0
	goto m
aw:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aa = cR
	goto ax
ay:
	a5 = a4
	goto az
aA:
	if a5 != 0 {
		goto o
	}
	if g&3 != 0 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if cU&31 == 2 {
		goto aF
	}
o:
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1019(m, g, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a9 = 0
		goto n
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	cZ = Fn2815(m, g)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c0 = m.G1
	if c0 == a7 {
		a9 = a7
		goto n
	}
	a8 = cZ
	goto aH
aI:
	bb = a8
	goto m
M:
	de = *(*int32)(unsafe.Add(a, _consts[24]))
	s = de
	goto N
O:
	ab = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	h = c
	ad = s
	L = d
aK:
	do = m.G1
	if do == 2 {
		goto aL
	}
	N = ab
aM:
	dv = m.G1
	if dv != 0 {
		goto aN
	}
	ae = base.B2i32(h == 0)
aO:
	dw = m.G1
	if dw == 0 {
		goto aP
	}
	be = ae
	bf = ab
aQ:
	dx = m.G1
	if dx == 0 {
		goto aR
	}
aS:
	dy = m.G1
	bg = 0
	if base.B2i32(dy == bg)|base.B2i32(N == bg) != 0 {
		goto aT
	}
e:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(N == 1) != 0 {
		goto aU
	}
aV:
	dC = m.G1
	if dC == 0 {
		goto aW
	}
b:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(N == 2) != 0 {
		goto aX
	}
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dP = m.G1
	if dP == 1 {
		k = c
		l = w
		n = d
		o = f
		p = s
		q = 2
		goto a
	}
	bj = bi
	goto P
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	dm = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	h = dl
	ad = dm
	L = dn
	goto aK
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ag
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = L
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bi = 0
	goto p
aL:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	N = du
	goto aM
aN:
	ae = ab
	goto aO
aP:
	if ae != 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = af & 31
	if bd == 27 {
		goto b
	}
	if af&2048 != 0 {
		goto b
	}
	be = af
	bf = base.B2i32(bd != 5)
	goto aQ
aR:
	if bf != 0 {
		goto e
	}
	if be&49152 == 0 {
		goto e
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4019(m, h)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		ag = 0
		goto f
	}
	goto e
aU:
	m.StepsLeft = b - 1
	Fn4817(m, h, ad, L)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dB = m.G1
	if dB == bh {
		ag = bh
		goto f
	}
	goto aV
aW:
	bi = L
	goto p
aX:
	m.StepsLeft = b - 1
	Fn1119(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ag = 2
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dR = *(*int32)(unsafe.Add(a, _consts[25]))
	x = dR
	goto R
S:
	ai = 0
	dT = m.G1
	if dT == 2 {
		goto a0
	}
	i = c
	ak = x
	O = w
a1:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	P = ai
a3:
	d8 = m.G1
	if d8 != 0 {
		goto a4
	}
	al = base.B2i32(i == 0)
a5:
	d9 = m.G1
	if d9 == 0 {
		goto a6
	}
	bl = al
	bm = ai
a7:
	ea = m.G1
	if ea == 0 {
		goto a8
	}
a9:
	eb = m.G1
	bn = 0
	if base.B2i32(eb == bn)|base.B2i32(P == bn) != 0 {
		goto ba
	}
g:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(P == 1) != 0 {
		goto bb
	}
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
c:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(P == 2) != 0 {
		goto be
	}
bf:
	ei = m.G1
	if ei == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	es = m.G1
	if es == 1 {
		k = c
		l = w
		n = x
		o = f
		p = s
		q = 3
		goto a
	}
	bq = bp
	goto T
a0:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	i = dY
	ak = dZ
	O = d0
	goto a1
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = an
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = O
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bp = 0
	goto q
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = d7
	goto a3
a4:
	al = ai
	goto a5
a6:
	if al != 0 {
		goto c
	}
	if i&3 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = am & 31
	if bk == 27 {
		goto c
	}
	if am&2048 != 0 {
		goto c
	}
	bl = am
	bm = base.B2i32(bk != 5)
	goto a7
a8:
	if bm != 0 {
		goto g
	}
	if bl&49152 == 0 {
		goto g
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4019(m, i)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		an = 0
		goto h
	}
	goto g
bb:
	m.StepsLeft = b - 1
	Fn4817(m, i, ak, O)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ee = m.G1
	if ee == bo {
		an = bo
		goto h
	}
	goto bc
bd:
	bp = O
	goto q
be:
	m.StepsLeft = b - 1
	Fn1119(m, i)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		an = 2
		goto h
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	eu = *(*int32)(unsafe.Add(a, _consts[26]))
	D = eu
	goto V
W:
	ap = 0
	ew = m.G1
	if ew == 2 {
		goto bh
	}
	j = c
	ar = D
	as = f
bi:
	eE = m.G1
	if eE == 2 {
		goto bj
	}
	Q = ap
bk:
	eL = m.G1
	if eL != 0 {
		goto bl
	}
	at = base.B2i32(j == 0)
bm:
	eM = m.G1
	if eM == 0 {
		goto bn
	}
	bs = at
	bt = ap
bo:
	eN = m.G1
	if eN == 0 {
		goto bp
	}
bq:
	eO = m.G1
	bu = 0
	if base.B2i32(eO == bu)|base.B2i32(Q == bu) != 0 {
		goto br
	}
i:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 1) != 0 {
		goto bs
	}
bt:
	eS = m.G1
	if eS == 0 {
		goto r
	}
d:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(Q == 2) != 0 {
		goto bu
	}
bv:
	eV = m.G1
	if eV == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e5 = m.G1
	if e5 == 1 {
		k = c
		l = D
		n = x
		o = f
		p = s
		q = 4
		goto a
	}
	goto X
bh:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	eC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	j = eB
	ar = eC
	as = eD
	goto bi
j:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = av
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = as
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	goto r
bj:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	Q = eK
	goto bk
bl:
	at = ap
	goto bm
bn:
	if at != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	br = au & 31
	if br == 27 {
		goto d
	}
	if au&2048 != 0 {
		goto d
	}
	bs = au
	bt = base.B2i32(br != 5)
	goto bo
bp:
	if bt != 0 {
		goto i
	}
	if bs&49152 == 0 {
		goto i
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4019(m, j)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		av = 0
		goto j
	}
	goto i
bs:
	m.StepsLeft = b - 1
	Fn4817(m, j, ar, as)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eR = m.G1
	if eR == bv {
		av = bv
		goto j
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1119(m, j)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		av = 2
		goto j
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	R = 0
	e7 = m.G1
	if e7 == 2 {
		goto bx
	}
	ax = c
	S = 3169
	ay = R
	T = 458
	az = c
	bw = R
by:
	fi = m.G1
	if fi == 2 {
		goto bz
	}
	aA = R
bA:
	fp = m.G1
	if fp == 0 {
		goto bB
	}
	U = ax
	aC = ay
	V = bw
bC:
	fr = m.G1
	if U != 0 {
		goto bD
	}
	bx = 1
bE:
	aD = 0
	fs = m.G1
	if base.B2i32(fs == aD)|base.B2i32(aA == aD) != 0 {
		goto bF
	}
	by = aD
bG:
	if by != 0 {
		goto bH
	}
	aE = aC
bI:
	fv = m.G1
	if fv == 0 {
		goto bJ
	}
	aF = U
	aG = S
bK:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aA == 1) != 0 {
		goto bL
	}
bM:
	fA = m.G1
	if fA == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fK = m.G1
	if fK == 1 {
		k = c
		l = D
		n = x
		o = f
		p = s
		q = 5
		goto a
	}
	goto Z
bx:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 24
	fb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ax = fc
	S = fd
	ay = fe
	T = ff
	az = fg
	bw = fh
	goto by
t:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bE
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = V
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 24
	goto s
bz:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aA = fo
	goto bA
bB:
	fq = m.G0
	t = fq - 32
	m.G0 = t
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	U = base.B2i32(T == aB)
	aC = aB
	V = t
	goto bC
bD:
	bx = fr
	goto bE
bF:
	by = bx
	goto bG
bH:
	bz = 0
	m.StepsLeft = b - 1
	ft = Fn2940(m, T, az, bz, -1)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		bB = U
		bC = S
		bD = aC
		bE = bz
		goto t
	}
	aE = ft
	goto bI
bJ:
	fw = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = V + 12
	aG = fw
	goto bK
bL:
	m.StepsLeft = b - 1
	fy = Fn5061(m, 2859, aF, aE, aG)
	a = m.M
	b = m.StepsLeft
	bA = 1
	fz = m.G1
	if fz == bA {
		bB = aF
		bC = aG
		bD = aE
		bE = bA
		goto t
	}
	goto bM
bN:
	m.G0 = V + 32
	goto s
aa:
	m.StepsLeft = b
	return c
ac:
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	W = fN
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1016(m, W, 16820971, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		k = W
		l = aH
		n = aI
		o = aJ
		p = aK
		q = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aP = 1
	m.StepsLeft = b - 1
	Fn4903(m, X, aP, aP)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == aP {
		k = X
		l = aL
		n = aM
		o = aN
		p = aO
		q = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bu, bv, bw, bx, by, g, bz, bA, bB, bC, bD, bE, bF, l, h int32
	var az, V, aA, W, D, bG, bH, bI, bJ, bK, bL, bM, i, bN, aB, aC int32
	var X, z, bO, aD, aE, bP, bQ, bR, bS, bT, aF, bU, bV, d, Y, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, aG, aH, b4, b5, e, b6, aI, b7, Z int32
	var aJ, aa, aK, aL, aM, aN, aO, aP, n, aQ, aR, b8, ab, b9, ca, cb int32
	var cc, cd, ce, aS, cf, cg, ch, ac, ci, c, cj, ck, cl, cm, cn, co int32
	var aT, f, E, cp, cq, cr, cs, ct, cu, aU, cv, cw, F, ad, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aV, cF, cG, aW, cH, cI, cJ, cK, cL, cM int32
	var cN, aX, cO, cP, cQ, aY, aZ, cR, o, cS, cT, p, cU, cV, cW, cX int32
	var cY, cZ, a0, c0, c1, G, ae, c2, c3, c4, c5, c6, c7, c8, c9, a1 int32
	var da, db, a2, dc, dd, de, df, dg, dh, di, a3, dj, dk, dl, a4, dm int32
	var A, dn, a5, af, do, H, dp, dq, dr, ds, dt, q, du, dv, dw, dx int32
	var dy, dz, ag, I, ah, B, ai, a6, dA, dB, dC, dD, dE, dF, dG, aj int32
	var dH, dI, j, ak, J, al, K, dJ, a7, am, dK, a8, a9, dL, dM, an int32
	var dN, dO, ao, ap, dP, dQ, ba, dR, bb, dS, bc, bd, be, bf, dT, dU int32
	var dV, dW, dX, dY, r, dZ, d0, d1, bg, d2, bh, d3, d4, d5, d6, d7 int32
	var aq, bi, ar, C, L, d8, d9, N, ea, bj, eb, ec, ed, ee, ef, bk int32
	var eg, eh, O, bl, ei, ej, ek, el, em, en, eo, bm, ep, eq, P, Q int32
	var er, bn, es, et, bo, eu, ev, ew, ex, ey, ez, eA, bp, eB, eC, eD int32
	var bq, eE, as, eF, br, eG, at, au, eH, eI, eJ, eK, eL, eM, R, eN int32
	var eO, eP, eQ, av, aw, ax, ay, eR, eS, eT, eU, eV, eW, eX, eY, bs int32
	var bt, eZ, e0, e1, e2, e3, e4, e5, e6, e7, S, e8, e9, fa, fb, fc int32
	var s, t, u, v, w, x, y, fd, fe, ff, fg, fh, fi, k, fj, fk int32
	var fl int32
	var T int64
	_ = eZ
	U = 0
	bu = m.G1
	if bu == 2 {
		goto j
	}
	l = l0
	h = l1
	az = l2
	V = l3
	aA = l4
	W = U
	D = U
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	i = U
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	X = az
	z = aA
o:
	bO = m.G1
	aD = 0
	if base.B2i32(bO == aD)|base.B2i32(i == aD) != 0 {
		goto p
	}
	c = X
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	f = V
	E = W
s:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	o = E
u:
	cS = m.G1
	if cS == 0 {
		goto v
	}
	p = D
w:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	A = h
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	af = l
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	bh = af
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	ar = bh
	C = c
	L = f
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	N = ar
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	as = N
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	at = as
	au = A
K:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
c:
	fc = m.G1
	if fc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bz
	h = bF
	az = bA
	V = bB
	aA = bC
	W = bD
	D = bE
	goto k
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = y
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 28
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
	i = bM
	goto m
n:
	aB = m.G0
	aC = aB - 16
	m.G0 = aC
	X = aB
	z = aC
	goto o
p:
	aE = 0
	bP = m.G1
	if bP == 2 {
		goto N
	}
	d = 4
	Y = aE
O:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto P
	}
	aG = aE
Q:
	if base.B2i32(bW == 0)|base.B2i32(aG == 0) != 0 {
		goto R
	}
	e = Y
S:
	b6 = m.G1
	if b6 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ci = m.G1
	if ci == 1 {
		s = l
		t = h
		u = X
		v = V
		w = W
		x = D
		y = 0
		goto a
	}
	c = ac
	goto q
N:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	bV = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d = bU
	Y = bV
	goto O
U:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aH
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = Y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	ac = 0
	goto b
P:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aG = b3
	goto Q
R:
	aH = 0
	m.StepsLeft = b - 1
	b4 = Fn169(m, aH, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto U
	}
	e = b4
	goto S
T:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&8192 != 0 {
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Z = b7
W:
	if d != 0 {
		goto X
	}
	ab = aI
Y:
	if ab&8192 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	ac = e
	goto b
V:
	Z = e + 8
	goto W
X:
	aJ = d & 7
	if aJ == 0 {
		goto aa
	}
	aa = Z
	aK = aJ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
	aL = aa + 4
	aM = aK - 1
	if aM != 0 {
		aa = aL
		aK = aM
		goto ab
	}
	aN = d & -8
	aO = aL
ac:
	if 8 <= uint32(d) {
		goto ad
	}
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = b8
	goto Y
aa:
	aN = d
	aO = Z
	goto ac
ad:
	aP = aN
	n = aO
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 8589934594
	*(*int64)(unsafe.Add(a, uint32(n))) = T
	*(*int64)(unsafe.Add(a, uint32(n+24))) = T
	*(*int64)(unsafe.Add(a, uint32(n+16))) = T
	aQ = 8
	*(*int64)(unsafe.Add(a, uint32(n+aQ))) = T
	aR = aP - aQ
	if aR != 0 {
		aP = aR
		n = n + 32
		goto af
	}
	goto ae
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = ab&-4161537 | d<<15
	ac = e
	goto b
r:
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+552)))
	m.StepsLeft = b - 1
	Fn1501(m, cl, c)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, _consts[27]))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn&32 != 0 {
		goto ag
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aT = co
ah:
	f = aT
	E = cm
	goto s
ag:
	aT = c + 8
	goto ah
t:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	F = h
	ad = E
aj:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	aV = 0
al:
	if base.B2i32(cx == 0)|base.B2i32(aV == 0) != 0 {
		goto am
	}
	aW = F
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cR = m.G1
	if cR == aZ {
		s = l
		t = h
		u = c
		v = f
		w = E
		x = D
		y = aZ
		goto a
	}
	o = aY
	goto u
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aU)))
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	F = cv
	ad = cw
	goto aj
ap:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = F
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	aY = 0
	goto d
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aV = cE
	goto al
am:
	m.StepsLeft = b - 1
	cF = Fn4807(m, F, ad, 2)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ap
	}
	aW = cF
	goto an
ao:
	aY = aW
	goto d
v:
	cT = *(*int32)(unsafe.Add(a, _consts[28]))
	p = cT
	goto w
x:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	G = h
	ae = p
ar:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto as
	}
	a1 = 0
at:
	if base.B2i32(c2 == 0)|base.B2i32(a1 == 0) != 0 {
		goto au
	}
	a2 = G
av:
	dc = m.G1
	if dc == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dm = m.G1
	if dm == 1 {
		s = l
		t = h
		u = c
		v = f
		w = o
		x = p
		y = 2
		goto a
	}
	A = a4
	goto y
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	G = c0
	ae = c1
	goto ar
ax:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = G
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ae
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	a4 = 0
	goto e
as:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a1 = c9
	goto at
au:
	m.StepsLeft = b - 1
	da = Fn4807(m, G, ae, 2)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto ax
	}
	a2 = da
	goto av
aw:
	a4 = a2
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l
	a5 = f + 4
	*(*int64)(unsafe.Add(a, uint32(a5))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	af = a5
	goto A
B:
	H = 0
	dp = m.G1
	if dp == 2 {
		goto ay
	}
	ag = o
	I = 3073
	ah = H
	B = 471
	ai = c
	a6 = H
az:
	dA = m.G1
	if dA == 2 {
		goto aA
	}
	aj = H
aB:
	dH = m.G1
	if dH == 0 {
		goto aC
	}
	J = ag
	al = ah
	K = a6
aD:
	dJ = m.G1
	if J != 0 {
		goto aE
	}
	a7 = 1
aF:
	am = 0
	dK = m.G1
	if base.B2i32(dK == am)|base.B2i32(aj == am) != 0 {
		goto aG
	}
	a8 = am
aH:
	if a8 != 0 {
		goto aI
	}
	an = al
aJ:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
	ao = J
	ap = I
aL:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aj == 1) != 0 {
		goto aM
	}
	bb = B
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d2 = m.G1
	if d2 == 1 {
		s = af
		t = A
		u = c
		v = f
		w = o
		x = p
		y = 3
		goto a
	}
	bh = bg
	goto C
ay:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ag = du
	I = dv
	ah = dw
	B = dx
	ai = dy
	a6 = dz
	goto az
g:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bf
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = K
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	bg = 0
	goto f
aA:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aj = dG
	goto aB
aC:
	dI = m.G0
	j = dI - 32
	m.G0 = j
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	J = base.B2i32(B == ak)
	al = ak
	K = j
	goto aD
aE:
	a7 = dJ
	goto aF
aG:
	a8 = a7
	goto aH
aI:
	a9 = 0
	m.StepsLeft = b - 1
	dL = Fn2940(m, B, ai, a9, -1)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bc = J
		bd = I
		be = al
		bf = a9
		goto g
	}
	an = dL
	goto aJ
aK:
	dO = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = K + 12
	ap = dO
	goto aL
aM:
	m.StepsLeft = b - 1
	dQ = Fn5061(m, 2859, ao, an, ap)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dR = m.G1
	if dR == ba {
		bc = ao
		bd = ap
		be = an
		bf = ba
		goto g
	}
	bb = dQ
	goto aN
aO:
	m.G0 = K + 32
	bg = bb
	goto f
D:
	d4 = *(*int32)(unsafe.Add(a, _consts[4]))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+552)))
	m.StepsLeft = b - 1
	Fn1501(m, d5, c)
	a = m.M
	b = m.StepsLeft
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d6&32 != 0 {
		goto aP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aq = d7
aQ:
	bi = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	ar = base.B2i32(bi == 2)
	C = aq
	L = bi
	goto E
aP:
	aq = c + 8
	goto aQ
F:
	if ar != 0 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	N = d9
	goto G
H:
	bj = 0
	eb = m.G1
	if eb == 2 {
		goto aR
	}
	O = L
	bl = bj
aS:
	ei = m.G1
	if ei == 2 {
		goto aT
	}
	bm = bj
aU:
	ep = m.G1
	if ep == 0 {
		goto aV
	}
	Q = bl
aW:
	er = m.G1
	bn = 0
	if base.B2i32(er == bn)|base.B2i32(bm == bn) != 0 {
		goto aX
	}
	bo = O
aY:
	eu = m.G1
	if eu == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eE = m.G1
	if eE == 1 {
		s = N
		t = A
		u = C
		v = L
		w = o
		x = p
		y = 4
		goto a
	}
	as = bq
	goto I
aR:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bk)))
	eh = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	O = eg
	bl = eh
	goto aS
a0:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = O
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = Q
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	bq = 0
	goto h
aT:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bm = eo
	goto aU
aV:
	eq = m.G0
	P = eq - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	Q = P
	goto aW
aX:
	m.StepsLeft = b - 1
	es = Fn171(m, 2, Q)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto a0
	}
	bo = es
	goto aY
aZ:
	m.G0 = Q + 16
	bq = bo
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = as
	br = 12
	eG = *(*int32)(unsafe.Add(a, uint32(C+br)))
	at = eG
	au = z + br
	goto K
L:
	eI = m.G1
	if eI == 2 {
		goto a1
	}
	av = at
	aw = 136
	ax = 1
	ay = au
a2:
	eR = m.G1
	eS = m.G1
	if eS == 2 {
		goto a3
	}
	bs = 0
a4:
	if base.B2i32(eR == 0)|base.B2i32(bs == 0) != 0 {
		goto a5
	}
a6:
	e1 = m.G1
	if e1 == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fb = m.G1
	if fb == 1 {
		s = at
		t = au
		u = C
		v = L
		w = o
		x = p
		y = 5
		goto a
	}
	goto c
a1:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	eO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	av = eN
	aw = eO
	ax = eP
	ay = eQ
	goto a2
a7:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ay
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	goto i
a3:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bs = eY
	goto a4
a5:
	bt = 1
	m.StepsLeft = b - 1
	eZ = Fn4948(m, av, aw, ax, ay, bt)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == bt {
		goto a7
	}
	goto a6
M:
	m.G0 = z + 16
	m.StepsLeft = b
	return 2
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bp, bq, br, bs, bt, g, bu, bv, bw, bx, by, bz, bA, h, x int32
	var U, V, W, y, A, bB, bC, bD, bE, bF, bG, bH, i, bI, aA, aB int32
	var bJ, bK, bL, bM, bN, aC, bO, bP, d, X, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, aD, aE, bY, bZ, f, b0, aF, b1, Y, aG, Z, aH, aI, aJ int32
	var aK, aL, aM, l, aN, aO, b2, aa, b3, b4, b5, b6, b7, b8, aP, b9 int32
	var ca, cb, ab, cc, c, cd, ce, cf, cg, ch, ci, aQ, e, B, cj, ck int32
	var cl, cm, cn, co, aR, cp, cq, C, ac, cr, cs, ct, cu, cv, cw, cx int32
	var cy, aS, cz, cA, aT, cB, cC, cD, cE, cF, cG, cH, aU, cI, cJ, cK int32
	var aV, aW, cL, n, cM, cN, D, cO, cP, cQ, cR, cS, cT, aX, cU, cV int32
	var E, ad, cW, cX, cY, cZ, c0, c1, c2, c3, aY, c4, c5, aZ, c6, c7 int32
	var c8, c9, da, db, dc, a0, dd, de, df, a1, dg, F, dh, a2, G, H int32
	var di, dj, I, dk, dl, dm, dn, do, dp, a3, dq, dr, J, ae, ds, dt int32
	var du, dv, dw, dx, dy, dz, a4, dA, dB, a5, dC, dD, dE, dF, dG, dH int32
	var dI, a6, dJ, dK, dL, a7, dM, a8, af, K, dN, a9, ag, dO, L, dP int32
	var dQ, dR, dS, dT, o, dU, dV, dW, dX, dY, dZ, ah, N, ai, z, aj int32
	var ba, d0, d1, d2, d3, d4, d5, d6, ak, d7, d8, j, al, O, am, P int32
	var d9, bb, an, ea, bc, bd, eb, ec, ao, ed, ee, ap, aq, ef, eg, be int32
	var eh, bf, ei, bg, bh, bi, bj, ej, ek, el, em, en, eo, p, ep, eq int32
	var er, bk, es, bl, et, eu, ev, ew, ex, ar, bm, ey, as, at, au, ez int32
	var eA, av, eB, eC, eD, eE, eF, eG, Q, eH, eI, eJ, eK, aw, ax, ay int32
	var az, eL, eM, eN, eO, eP, eQ, eR, eS, bn, bo, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, R, e2, e3, e4, e5, e6, q, r, s, t, u, v int32
	var w, e7, e8, e9, fa, fb, fc, k, fd, fe, ff int32
	var S int64
	_ = eT
	T = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	h = l0
	x = l1
	U = l2
	V = l3
	W = l4
	y = T
	A = T
k:
	bB = m.G1
	if bB == 2 {
		goto l
	}
	i = T
m:
	bI = m.G1
	aA = 0
	if base.B2i32(bI == aA)|base.B2i32(i == aA) != 0 {
		goto n
	}
	c = U
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	e = V
	B = W
q:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	n = A
s:
	cM = m.G1
	if cM == 0 {
		goto t
	}
	D = B
u:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	F = D
w:
	dh = m.G1
	if dh == 0 {
		goto x
	}
	G = F
	H = y
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	I = G
A:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	a8 = H
C:
	af = I
	K = a8
D:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	ag = h
F:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	bl = ag
H:
	et = m.G1
	if et == 0 {
		goto I
	}
	as = bl
	at = c
	au = e
J:
	ez = m.G1
	if ez == 0 {
		goto K
	}
	av = as
L:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
c:
	e6 = m.G1
	if e6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bu
	x = bA
	U = bv
	V = bw
	W = bx
	y = by
	A = bz
	goto k
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = w
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 28
	m.StepsLeft = b
	return 0
l:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto m
n:
	aB = 0
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	d = 4
	X = aB
P:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto Q
	}
	aD = aB
R:
	if base.B2i32(bQ == 0)|base.B2i32(aD == 0) != 0 {
		goto S
	}
	f = X
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cc = m.G1
	if cc == 1 {
		q = h
		r = U
		s = V
		t = W
		u = y
		v = A
		w = 0
		goto a
	}
	c = ab
	goto o
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d = bO
	X = bP
	goto P
V:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aE
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = X
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	ab = 0
	goto b
Q:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aD = bX
	goto R
S:
	aE = 0
	m.StepsLeft = b - 1
	bY = Fn169(m, aE, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	f = bY
	goto T
U:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF&8192 != 0 {
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Y = b1
X:
	if d != 0 {
		goto Y
	}
	aa = aF
Z:
	if aa&8192 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	ab = f
	goto b
W:
	Y = f + 8
	goto X
Y:
	aG = d & 7
	if aG == 0 {
		goto ab
	}
	Z = Y
	aH = aG
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aI = Z + 4
	aJ = aH - 1
	if aJ != 0 {
		Z = aI
		aH = aJ
		goto ac
	}
	aK = d & -8
	aL = aI
ad:
	if 8 <= uint32(d) {
		goto ae
	}
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = b2
	goto Z
ab:
	aK = d
	aL = Y
	goto ad
ae:
	aM = aK
	l = aL
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = S
	*(*int64)(unsafe.Add(a, uint32(l+24))) = S
	*(*int64)(unsafe.Add(a, uint32(l+16))) = S
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(l+aN))) = S
	aO = aM - aN
	if aO != 0 {
		aM = aO
		l = l + 32
		goto ag
	}
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = aa&-4161537 | d<<15
	ab = f
	goto b
p:
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+552)))
	m.StepsLeft = b - 1
	Fn1501(m, cf, c)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, _consts[29]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ch&32 != 0 {
		goto ah
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aQ = ci
ai:
	e = aQ
	B = cg
	goto q
ah:
	aQ = c + 8
	goto ai
r:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	C = x
	ac = B
ak:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto al
	}
	aS = 0
am:
	if base.B2i32(cr == 0)|base.B2i32(aS == 0) != 0 {
		goto an
	}
	aT = C
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = 1
	cL = m.G1
	if cL == aW {
		q = h
		r = c
		s = e
		t = B
		u = y
		v = A
		w = aW
		goto a
	}
	n = aV
	goto s
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	C = cp
	ac = cq
	goto ak
aq:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = C
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ac
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aV = 0
	goto d
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aS = cy
	goto am
an:
	m.StepsLeft = b - 1
	cz = Fn4807(m, C, ac, 2)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aq
	}
	aT = cz
	goto ao
ap:
	aV = aT
	goto d
t:
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	D = cN
	goto u
v:
	cP = m.G1
	if cP == 2 {
		goto ar
	}
	E = x
	ad = D
as:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto at
	}
	aY = 0
au:
	if base.B2i32(cW == 0)|base.B2i32(aY == 0) != 0 {
		goto av
	}
	aZ = E
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		q = h
		r = c
		s = e
		t = D
		u = y
		v = n
		w = 2
		goto a
	}
	F = a1
	goto w
ar:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aX)))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	E = cU
	ad = cV
	goto as
ay:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = E
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	a1 = 0
	goto e
at:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aY = c3
	goto au
av:
	m.StepsLeft = b - 1
	c4 = Fn4807(m, E, ad, 2)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ay
	}
	aZ = c4
	goto aw
ax:
	a1 = aZ
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	a2 = 2
	G = base.B2i32(F != a2)
	H = a2
	goto y
z:
	if G != 0 {
		af = G
		K = H
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, _consts[31]))
	I = dj
	goto A
B:
	dl = m.G1
	if dl == 2 {
		goto az
	}
	J = x
	ae = I
aA:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aB
	}
	a4 = 0
aC:
	if base.B2i32(ds == 0)|base.B2i32(a4 == 0) != 0 {
		goto aD
	}
	a5 = J
aE:
	dC = m.G1
	if dC == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dM = m.G1
	if dM == 1 {
		q = h
		r = c
		s = e
		t = I
		u = H
		v = n
		w = 3
		goto a
	}
	a8 = a7
	goto C
az:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(a3)))
	dr = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	J = dq
	ae = dr
	goto aA
aG:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = J
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ae
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	a7 = 0
	goto f
aB:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a4 = dz
	goto aC
aD:
	m.StepsLeft = b - 1
	dA = Fn4807(m, J, ae, 2)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aG
	}
	a5 = dA
	goto aE
aF:
	a7 = a5
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	a9 = e + 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = K
	ag = a9
	goto F
G:
	L = 0
	dP = m.G1
	if dP == 2 {
		goto aH
	}
	ah = n
	N = 3073
	ai = L
	z = 472
	aj = c
	ba = L
aI:
	d0 = m.G1
	if d0 == 2 {
		goto aJ
	}
	ak = L
aK:
	d7 = m.G1
	if d7 == 0 {
		goto aL
	}
	O = ah
	am = ai
	P = ba
aM:
	d9 = m.G1
	if O != 0 {
		goto aN
	}
	bb = 1
aO:
	an = 0
	ea = m.G1
	if base.B2i32(ea == an)|base.B2i32(ak == an) != 0 {
		goto aP
	}
	bc = an
aQ:
	if bc != 0 {
		goto aR
	}
	ao = am
aS:
	ed = m.G1
	if ed == 0 {
		goto aT
	}
	ap = O
	aq = N
aU:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ak == 1) != 0 {
		goto aV
	}
	bf = z
aW:
	ei = m.G1
	if ei == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	es = m.G1
	if es == 1 {
		q = ag
		r = c
		s = e
		t = af
		u = K
		v = n
		w = 4
		goto a
	}
	bl = bk
	goto H
aH:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ah = dU
	N = dV
	ai = dW
	z = dX
	aj = dY
	ba = dZ
	goto aI
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bj
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = P
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	bk = 0
	goto g
aJ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	ak = d6
	goto aK
aL:
	d8 = m.G0
	j = d8 - 32
	m.G0 = j
	al = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	O = base.B2i32(z == al)
	am = al
	P = j
	goto aM
aN:
	bb = d9
	goto aO
aP:
	bc = bb
	goto aQ
aR:
	bd = 0
	m.StepsLeft = b - 1
	eb = Fn2940(m, z, aj, bd, -1)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bg = O
		bh = N
		bi = am
		bj = bd
		goto h
	}
	ao = eb
	goto aS
aT:
	ee = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = P + 12
	aq = ee
	goto aU
aV:
	m.StepsLeft = b - 1
	eg = Fn5061(m, 2859, ap, ao, aq)
	a = m.M
	b = m.StepsLeft
	be = 1
	eh = m.G1
	if eh == be {
		bg = ap
		bh = aq
		bi = ao
		bj = be
		goto h
	}
	bf = eg
	goto aW
aX:
	m.G0 = P + 32
	bk = bf
	goto g
I:
	eu = *(*int32)(unsafe.Add(a, _consts[4]))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+552)))
	m.StepsLeft = b - 1
	Fn1501(m, ev, c)
	a = m.M
	b = m.StepsLeft
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ew&32 != 0 {
		goto aY
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = ex
aZ:
	bm = ar + 8
	ey = *(*int32)(unsafe.Add(a, uint32(bm)))
	as = base.B2i32(ey == 2)
	at = ar
	au = bm
	goto J
aY:
	ar = c + 8
	goto aZ
K:
	if as != 0 {
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = eA
	goto L
M:
	eC = m.G1
	if eC == 2 {
		goto a0
	}
	aw = av
	ax = 136
	ay = 1
	az = au
a1:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	bn = 0
a3:
	if base.B2i32(eL == 0)|base.B2i32(bn == 0) != 0 {
		goto a4
	}
a5:
	eV = m.G1
	if eV == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e5 = m.G1
	if e5 == 1 {
		q = av
		r = at
		s = au
		t = af
		u = K
		v = n
		w = 5
		goto a
	}
	goto c
a0:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 16
	eG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(Q)))
	eI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aw = eH
	ax = eI
	ay = eJ
	az = eK
	goto a1
a6:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = az
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	goto i
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bn = eS
	goto a3
a4:
	bo = 1
	m.StepsLeft = b - 1
	eT = Fn4948(m, aw, ax, ay, az, bo)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == bo {
		goto a6
	}
	goto a5
N:
	m.StepsLeft = b
	return 2
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, br, bs, i, d, T int32
	var D, E, y, bt, bu, bv, bw, bx, by, bz, g, bA, aw, ax, bB, bC int32
	var bD, bE, bF, ay, bG, bH, e, U, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var az, aA, bQ, bR, f, bS, aB, bT, V, aC, W, aD, aE, aF, aG, aH int32
	var aI, t, aJ, aK, bU, X, bV, bW, bX, bY, bZ, b0, aL, b1, b2, b3 int32
	var Y, b4, c, b5, aM, b6, b7, b8, b9, ca, cb, cc, aN, h, F, cd int32
	var ce, cf, cg, ch, ci, aO, cj, ck, G, Z, cl, cm, cn, co, cp, cq int32
	var cr, cs, aP, ct, cu, aQ, cv, cw, cx, cy, cz, cA, cB, aR, cC, cD int32
	var cE, aS, cF, u, cG, cH, H, cI, cJ, cK, cL, cM, cN, aT, cO, cP int32
	var I, aa, cQ, cR, cS, cT, cU, cV, cW, cX, aU, cY, cZ, aV, c0, c1 int32
	var c2, c3, c4, c5, c6, aW, c7, c8, c9, aX, da, z, db, dc, A, B int32
	var dd, de, df, dg, dh, di, aY, dj, dk, J, ab, dl, dm, dn, do, dp int32
	var dq, dr, ds, aZ, dt, du, a0, dv, dw, dx, dy, dz, dA, dB, a1, dC int32
	var dD, dE, a2, dF, K, dG, dH, L, dI, dJ, dK, dL, dM, v, dN, dO int32
	var dP, dQ, dR, dS, ac, N, ad, C, ae, a3, dT, dU, dV, dW, dX, dY int32
	var dZ, af, d0, d1, j, ag, O, ah, P, d2, a4, ai, d3, a5, a6, d4 int32
	var d5, aj, d6, d7, ak, al, d8, d9, a7, ea, a8, eb, a9, ba, bb, bc int32
	var ec, ed, ee, ef, eg, eh, w, ei, ej, ek, bd, el, be, em, en, eo int32
	var ep, eq, am, bf, er, an, ao, ap, es, et, aq, eu, ev, ew, ex, ey int32
	var ez, Q, eA, eB, eC, eD, ar, as, at, au, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, bg, bh, eM, eN, eO, eP, eQ, eR, eS, eT, eU, R, eV, eW int32
	var eX, eY, eZ, k, l, n, o, p, q, r, e0, e1, e2, e3, e4, e5 int32
	var x, e6, e7, e8 int32
	var S int64
	_ = eM
	av = 0
	bi = m.G1
	if bi == 2 {
		goto j
	}
	i = l0
	d = l1
	T = l2
	D = l3
	E = l4
	y = av
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	g = av
m:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(g == aw) != 0 {
		goto n
	}
	c = T
o:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
	h = D
	F = E
s:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	u = F
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	H = y
w:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
	z = H
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	A = i
	B = h
A:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
	K = d
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
E:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 5) != 0 {
		goto F
	}
	be = A
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	an = be
	ao = c
	ap = B
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	aq = an
K:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 6) != 0 {
		goto L
	}
c:
	eZ = m.G1
	if eZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	br = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = bn
	d = bs
	T = bo
	D = bp
	E = bq
	y = br
	goto k
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = r
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 24
	m.StepsLeft = b
	return 0
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto m
n:
	ax = 0
	bB = m.G1
	if bB == 2 {
		goto N
	}
	e = 5
	U = ax
O:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto P
	}
	az = ax
Q:
	if base.B2i32(bI == 0)|base.B2i32(az == 0) != 0 {
		goto R
	}
	f = U
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b4 = m.G1
	if b4 == 1 {
		k = i
		l = d
		n = T
		o = D
		p = E
		q = y
		r = 0
		goto a
	}
	c = Y
	goto o
N:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e = bG
	U = bH
	goto O
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aA
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = e
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = U
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	Y = 0
	goto b
P:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	az = bP
	goto Q
R:
	aA = 0
	m.StepsLeft = b - 1
	bQ = Fn169(m, aA, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto U
	}
	f = bQ
	goto S
T:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&8192 != 0 {
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+16)))
	V = bT
W:
	if e != 0 {
		goto X
	}
	X = aB
Y:
	if X&8192 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	Y = f
	goto b
V:
	V = f + 8
	goto W
X:
	aC = e & 7
	if aC == 0 {
		goto aa
	}
	W = V
	aD = aC
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	aE = W + 4
	aF = aD - 1
	if aF != 0 {
		W = aE
		aD = aF
		goto ab
	}
	aG = e & -8
	aH = aE
ac:
	if 8 <= uint32(e) {
		goto ad
	}
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	X = bU
	goto Y
aa:
	aG = e
	aH = V
	goto ac
ad:
	aI = aG
	t = aH
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 8589934594
	*(*int64)(unsafe.Add(a, uint32(t))) = S
	*(*int64)(unsafe.Add(a, uint32(t+24))) = S
	*(*int64)(unsafe.Add(a, uint32(t+16))) = S
	aJ = 8
	*(*int64)(unsafe.Add(a, uint32(t+aJ))) = S
	aK = aI - aJ
	if aK != 0 {
		aI = aK
		t = t + 32
		goto af
	}
	goto ae
Z:
	*(*int32)(unsafe.Add(a, uint32(f))) = X&-4161537 | e<<15
	Y = f
	goto b
p:
	m.StepsLeft = b - 1
	Fn201(m, c, 4)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b6 = m.G1
	if b6 == aM {
		k = i
		l = d
		n = c
		o = D
		p = E
		q = y
		r = aM
		goto a
	}
	goto q
r:
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+552)))
	m.StepsLeft = b - 1
	Fn1501(m, b9, c)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, _consts[32]))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cb&32 != 0 {
		goto ag
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = cc
ah:
	h = aN
	F = ca
	goto s
ag:
	aN = c + 8
	goto ah
t:
	ce = m.G1
	if ce == 2 {
		goto ai
	}
	G = d
	Z = F
aj:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	aP = 0
al:
	if base.B2i32(cl == 0)|base.B2i32(aP == 0) != 0 {
		goto am
	}
	aQ = G
an:
	cv = m.G1
	if cv == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		k = i
		l = d
		n = c
		o = h
		p = F
		q = y
		r = 2
		goto a
	}
	u = aS
	goto u
ai:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aO)))
	ck = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	G = cj
	Z = ck
	goto aj
ap:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = G
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Z
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	aS = 0
	goto d
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aP = cs
	goto al
am:
	m.StepsLeft = b - 1
	ct = Fn4807(m, G, Z, 2)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ap
	}
	aQ = ct
	goto an
ao:
	aS = aQ
	goto d
v:
	cH = *(*int32)(unsafe.Add(a, _consts[33]))
	H = cH
	goto w
x:
	cJ = m.G1
	if cJ == 2 {
		goto aq
	}
	I = d
	aa = H
ar:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto as
	}
	aU = 0
at:
	if base.B2i32(cQ == 0)|base.B2i32(aU == 0) != 0 {
		goto au
	}
	aV = I
av:
	c0 = m.G1
	if c0 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	da = m.G1
	if da == 1 {
		k = i
		l = d
		n = c
		o = h
		p = u
		q = H
		r = 3
		goto a
	}
	z = aX
	goto y
aq:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aT)))
	cP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	I = cO
	aa = cP
	goto ar
ax:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = I
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aX = 0
	goto e
as:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aU = cX
	goto at
au:
	m.StepsLeft = b - 1
	cY = Fn4807(m, I, aa, 2)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ax
	}
	aV = cY
	goto av
aw:
	aX = aV
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 8589934602
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	A = h + 16
	B = dc
	goto A
B:
	de = m.G1
	if de == 2 {
		goto ay
	}
	J = d
	ab = B
az:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	aZ = 0
aB:
	if base.B2i32(dl == 0)|base.B2i32(aZ == 0) != 0 {
		goto aC
	}
	a0 = J
aD:
	dv = m.G1
	if dv == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dF = m.G1
	if dF == 1 {
		k = A
		l = d
		n = c
		o = B
		p = u
		q = z
		r = 4
		goto a
	}
	K = a2
	goto C
ay:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aY)))
	dk = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	J = dj
	ab = dk
	goto az
aF:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = J
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ab
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	a2 = 0
	goto f
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aZ = ds
	goto aB
aC:
	m.StepsLeft = b - 1
	dt = Fn4807(m, J, ab, 2)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aF
	}
	a0 = dt
	goto aD
aE:
	a2 = a0
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(A))) = base.B2i32(K&-3 != 0)
	goto E
F:
	L = 0
	dI = m.G1
	if dI == 2 {
		goto aG
	}
	ac = u
	N = 3073
	ad = L
	C = 474
	ae = c
	a3 = L
aH:
	dT = m.G1
	if dT == 2 {
		goto aI
	}
	af = L
aJ:
	d0 = m.G1
	if d0 == 0 {
		goto aK
	}
	O = ac
	ah = ad
	P = a3
aL:
	d2 = m.G1
	if O != 0 {
		goto aM
	}
	a4 = 1
aN:
	ai = 0
	d3 = m.G1
	if base.B2i32(d3 == ai)|base.B2i32(af == ai) != 0 {
		goto aO
	}
	a5 = ai
aP:
	if a5 != 0 {
		goto aQ
	}
	aj = ah
aR:
	d6 = m.G1
	if d6 == 0 {
		goto aS
	}
	ak = O
	al = N
aT:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(af == 1) != 0 {
		goto aU
	}
	a8 = C
aV:
	eb = m.G1
	if eb == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	el = m.G1
	if el == 1 {
		k = A
		l = K
		n = c
		o = B
		p = u
		q = z
		r = 5
		goto a
	}
	be = bd
	goto G
aG:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 24
	dM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ac = dN
	N = dO
	ad = dP
	C = dQ
	ae = dR
	a3 = dS
	goto aH
h:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bc
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = P
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 24
	bd = 0
	goto g
aI:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	af = dZ
	goto aJ
aK:
	d1 = m.G0
	j = d1 - 32
	m.G0 = j
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	O = base.B2i32(C == ag)
	ah = ag
	P = j
	goto aL
aM:
	a4 = d2
	goto aN
aO:
	a5 = a4
	goto aP
aQ:
	a6 = 0
	m.StepsLeft = b - 1
	d4 = Fn2940(m, C, ae, a6, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		a9 = O
		ba = N
		bb = ah
		bc = a6
		goto h
	}
	aj = d4
	goto aR
aS:
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = P + 12
	al = d7
	goto aT
aU:
	m.StepsLeft = b - 1
	d9 = Fn5061(m, 2859, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	ea = m.G1
	if ea == a7 {
		a9 = ak
		ba = al
		bb = aj
		bc = a7
		goto h
	}
	a8 = d9
	goto aV
aW:
	m.G0 = P + 32
	bd = a8
	goto g
H:
	en = *(*int32)(unsafe.Add(a, _consts[4]))
	eo = *(*int32)(unsafe.Add(a, uint32(en+552)))
	m.StepsLeft = b - 1
	Fn1501(m, eo, c)
	a = m.M
	b = m.StepsLeft
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ep&32 != 0 {
		goto aX
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = eq
aY:
	bf = am + 8
	er = *(*int32)(unsafe.Add(a, uint32(bf)))
	an = base.B2i32(er == 2)
	ao = am
	ap = bf
	goto I
aX:
	am = c + 8
	goto aY
J:
	if an != 0 {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	aq = et
	goto K
L:
	ev = m.G1
	if ev == 2 {
		goto aZ
	}
	ar = aq
	as = 136
	at = 1
	au = ap
a0:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto a1
	}
	bg = 0
a2:
	if base.B2i32(eE == 0)|base.B2i32(bg == 0) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eY = m.G1
	if eY == 1 {
		k = aq
		l = K
		n = ao
		o = ap
		p = u
		q = z
		r = 6
		goto a
	}
	goto c
aZ:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 16
	ez = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	eB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ar = eA
	as = eB
	at = eC
	au = eD
	goto a0
a5:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = au
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	goto i
a1:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bg = eL
	goto a2
a3:
	bh = 1
	m.StepsLeft = b - 1
	eM = Fn4948(m, ar, as, at, au, bh)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == bh {
		goto a5
	}
	goto a4
M:
	m.StepsLeft = b
	return 2
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bs, bt, bu, bv, bw, g, bx, by, bz, bA, bB, bC, X, B, n int32
	var Y, Z, aa, bD, bE, bF, bG, bH, bI, bJ, h, bK, aG, ab, bL, bM int32
	var bN, bO, bP, ac, bQ, bR, bS, c, aH, aI, bT, bU, bV, bW, bX, bY int32
	var bZ, C, b0, b1, aJ, D, o, b2, E, b3, ad, b4, aK, b5, ae, af int32
	var b6, aL, b7, b8, F, b9, G, ca, cb, aM, cc, aN, H, ag, cd, ah int32
	var aO, ce, cf, ai, cg, ch, ci, aj, ak, al, cj, ck, cl, cm, cn, co int32
	var am, cp, cq, cr, aP, cs, e, ct, aQ, aR, aS, cu, an, I, p, J int32
	var cv, cw, cx, K, q, cy, ao, cz, cA, cB, cC, cD, ap, cE, cF, cG int32
	var aq, ar, L, cH, cI, cJ, cK, cL, cM, cN, as, cO, cP, aT, cQ, cR int32
	var N, cS, aU, aV, cT, cU, O, cV, cW, aW, cX, aX, cY, aY, aZ, cZ int32
	var c0, c1, c2, c3, c4, at, c5, c6, c7, a0, a1, c8, P, c9, a2, da int32
	var d, a3, Q, db, dc, a4, a5, a6, i, a7, a8, dd, a9, de, j, r int32
	var k, df, R, dg, au, dh, di, dj, dk, dl, ba, dm, dn, bb, bc, do int32
	var dp, dq, dr, ds, dt, du, bd, dv, dw, dx, S, av, dy, be, dz, dA int32
	var aw, dB, dC, dD, dE, dF, dG, dH, bf, dI, dJ, dK, bg, dL, ax, dM int32
	var ay, f, dN, az, dO, s, dP, bh, dQ, aA, dR, dS, dT, dU, dV, T int32
	var dW, dX, dY, dZ, aB, aC, bi, bj, d0, d1, d2, d3, d4, d5, d6, bk int32
	var d7, d8, t, U, V, aD, d9, bl, ea, eb, bm, ec, ed, aE, bn, ee int32
	var ef, eg, eh, ei, ej, W, ek, el, em, bo, en, aF, eo, bp, ep, eq int32
	var er, bq, br, es, u, v, w, x, y, z, et, eu, ev, ew, ex, ey int32
	var l, ez, eA, eB int32
	A = 0
	bs = m.G1
	if bs == 2 {
		goto k
	}
	X = l0
	B = l1
	n = l2
	Y = A
	Z = A
	aa = A
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	h = A
n:
	bK = m.G1
	aG = 0
	if base.B2i32(bK == aG)|base.B2i32(h == aG) != 0 {
		goto o
	}
	e = aa
p:
	ct = m.G1
	if ct == 0 {
		goto q
	}
	an = X
	I = B
	p = Y
	J = Z
r:
	cv = m.G1
	if cv == 0 {
		goto s
	}
	K = an
	q = I
t:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	P = K
v:
	c9 = m.G1
	if c9 == 0 {
		goto w
	}
	a4 = P
	a5 = q
	a6 = p
x:
	i = a4
	a7 = a5
	a8 = a6
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	j = a7
	r = a8
	k = J
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	R = i
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	ax = j
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
G:
	ay = R
	f = ax
d:
	dN = m.G1
	if dN != 0 {
		goto H
	}
	az = base.B2i32(f == 2)
I:
	dO = m.G1
	if dO == 0 {
		goto J
	}
	s = az
K:
	dP = m.G1
	if s != 0 {
		goto L
	}
	bh = 1
M:
	if bh != 0 {
		goto N
	}
	bp = s
O:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	bq = k
Q:
	br = bq
R:
	es = m.G1
	if es == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = bx
	B = bC
	n = by
	Y = bz
	Z = bA
	aa = bB
	goto l
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	m.StepsLeft = b
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = bJ
	goto n
o:
	ab = 0
	bL = m.G1
	if bL == 2 {
		goto T
	}
	c = B
	aH = ab
	aI = ab
U:
	bT = m.G1
	if bT == 2 {
		goto V
	}
	C = ab
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	D = aH
	o = aI
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	E = D
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	af = E
ac:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(C == aL) != 0 {
		goto ad
	}
	F = af
ae:
	b9 = m.G1
	if base.B2i32(b9 == 0)&base.B2i32(F == 2) != 0 {
		ah = c
		aO = F
		goto af
	}
	G = F
ag:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 1) != 0 {
		goto ah
	}
	aN = c
ai:
	H = aN
	ag = G
e:
	cd = m.G1
	if cd == 0 {
		goto aj
	}
	ah = H
	aO = ag
af:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	ai = ah
al:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(C == 2) != 0 {
		goto am
	}
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		u = X
		v = B
		w = Y
		x = Z
		y = aa
		z = 0
		goto a
	}
	e = aP
	goto p
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = bQ
	aH = bS
	aI = bR
	goto U
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = al
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aP = 0
	goto f
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	C = bZ
	goto W
X:
	b1 = m.G0
	aJ = b1 - 16
	m.G0 = aJ
	D = base.B2i32(c&255 == 14)
	o = aJ
	goto Y
Z:
	if D != 0 {
		H = c
		ag = D
		goto e
	}
	E = base.B2i32(c == 0)
	goto aa
ab:
	if E != 0 {
		ae = E
		goto c
	}
	ad = c & 3
	if ad != 0 {
		ae = ad
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 == 20 {
		H = c
		ag = ad
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = base.B2i32(aK&31 != 5)
	if aK&31 != 5 {
		ae = b5
		goto c
	}
	G = c
	goto ag
c:
	af = ae
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn2847(m, c, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aj = c
		ak = af
		al = 0
		goto b
	}
	F = b7
	goto ae
ah:
	m.StepsLeft = b - 1
	cb = Fn4345(m, G)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cc = m.G1
	if cc == aM {
		aj = c
		ak = G
		al = aM
		goto b
	}
	aN = cb
	goto ai
aj:
	m.G0 = o + 16
	aP = H
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	cf = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = cf
	goto al
am:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16831385, o)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aj = ai
		ak = aO
		al = 2
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = aQ + 24
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	cu = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	an = aS
	I = aQ
	p = cu
	J = aR
	goto r
s:
	if p != 0 {
		i = an
		a7 = I
		a8 = p
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(I+28)))
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	K = cx
	q = cw
	goto t
u:
	ao = 0
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	aq = K
	ar = ao
	L = 17109224
aq:
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	as = ao
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	aT = ao
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
	N = aq
aw:
	cS = m.G1
	aU = 0
	if base.B2i32(cS == aU)|base.B2i32(as == aU) != 0 {
		goto ax
	}
ay:
	cU = m.G1
	if cU == 0 {
		goto az
	}
	O = N
aA:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(as == 1) != 0 {
		goto aB
	}
	aX = O
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		u = K
		v = q
		w = p
		x = J
		y = e
		z = a1
		goto a
	}
	P = a0
	goto v
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	cF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = cE
	ar = cF
	L = cG
	goto aq
h:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aZ
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aY
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = L
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	a0 = 0
	goto g
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	as = cN
	goto as
at:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(L+32))))
	aT = base.B2i32(cP&2 == 0)
	goto au
av:
	if aT != 0 {
		O = aq
		goto aA
	}
	cR = *(*int32)(unsafe.Add(a, _consts[35]))
	N = cR
	goto aw
ax:
	aV = 0
	m.StepsLeft = b - 1
	Fn1016(m, N, 16865465, aV)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aY = N
		aZ = aV
		goto h
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cW = Fn1446(m, O, 0, ar, L, 20)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cX = m.G1
	if cX == aW {
		aY = O
		aZ = aW
		goto h
	}
	aX = cW
	goto aC
aD:
	a0 = aX
	goto g
w:
	a2 = 24
	da = *(*int32)(unsafe.Add(a, uint32(q+a2)))
	d = *(*int32)(unsafe.Add(a, uint32(da+a2)))
	*(*int32)(unsafe.Add(a, uint32(q+132))) = d
	*(*int32)(unsafe.Add(a, uint32(P+16))) = d
	a3 = d + 12
	*(*int32)(unsafe.Add(a, uint32(a3))) = P
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = Q
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = d + 18652
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = d + 12508
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = Q
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(J)))
	a4 = dc
	a5 = d
	a6 = a3
	goto x
z:
	a9 = 2
	de = *(*int32)(unsafe.Add(a, uint32(i+88)))
	j = de
	r = base.B2i32(n == a9)
	k = a9
	goto A
B:
	if r != 0 {
		ay = i
		f = j
		goto d
	}
	if j != 2 {
		ay = i
		f = j
		goto d
	}
	R = i + 88
	goto C
D:
	au = 0
	dh = m.G1
	if dh == 2 {
		goto aE
	}
	bb = au
	bc = au
aF:
	do = m.G1
	if do == 2 {
		goto aG
	}
	bd = au
aH:
	dv = m.G1
	if dv == 0 {
		goto aI
	}
	S = bb
	av = bc
aJ:
	dy = m.G1
	be = 0
	if base.B2i32(dy == be)|base.B2i32(bd == be) != 0 {
		goto aK
	}
	aw = S
aL:
	dB = m.G1
	if dB == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		u = R
		v = j
		w = r
		x = k
		y = e
		z = 2
		goto a
	}
	ax = bg
	goto E
aE:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(ba)))
	dn = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = dm
	bc = dn
	goto aF
aN:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = S
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = av
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bg = 0
	goto i
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bd = du
	goto aH
aI:
	dw = *(*int32)(unsafe.Add(a, _consts[44]))
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	S = dx
	av = dw
	goto aJ
aK:
	m.StepsLeft = b - 1
	dz = Fn1440(m, S, av, 8, 48)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aN
	}
	aw = dz
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = 2
	bg = aw
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(R))) = ax
	goto G
H:
	az = ay
	goto I
J:
	if az != 0 {
		br = k
		goto R
	}
	s = base.B2i32(n != 2)
	goto K
L:
	bh = dP
	goto M
N:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 3) != 0 {
		goto aO
	}
	aF = s
aP:
	eo = m.G1
	if eo == 0 {
		goto aQ
	}
	bp = aF
	goto O
aO:
	aA = 0
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	aB = f
	aC = e
	bi = aA
	bj = aA
aS:
	d0 = m.G1
	if d0 == 2 {
		goto aT
	}
	bk = aA
aU:
	d7 = m.G1
	if d7 == 0 {
		goto aV
	}
	U = aC
	V = bi
	aD = bj
aW:
	d9 = m.G1
	bl = 0
	if base.B2i32(d9 == bl)|base.B2i32(bk == bl) != 0 {
		goto aX
	}
	bm = U
aY:
	ec = m.G1
	if ec == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	en = m.G1
	if en == 1 {
		u = s
		v = f
		w = r
		x = k
		y = e
		z = 3
		goto a
	}
	aF = bo
	goto aP
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(T)))
	dX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aB = dW
	aC = dX
	bi = dY
	bj = dZ
	goto aS
a0:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bo = 0
	goto j
aT:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bk = d6
	goto aU
aV:
	d8 = m.G0
	t = d8 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aC
	U = t + 12
	V = t
	aD = t + 8
	goto aW
aX:
	m.StepsLeft = b - 1
	ea = Fn1653(m, aB, U, aD)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a0
	}
	bm = ea
	goto aY
aZ:
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.G0 = V + 16
	if bm != 0 {
		goto a1
	}
	aE = 10
a2:
	if aE == 10 {
		goto a3
	}
	bn = aE
a4:
	bo = bn
	goto j
a1:
	aE = ed
	goto a2
a3:
	bn = 2
	goto a4
aQ:
	m.StepsLeft = b
	return aF
P:
	m.StepsLeft = b - 1
	eq = Fn1661(m, f, e, n)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		u = bp
		v = f
		w = r
		x = k
		y = e
		z = 4
		goto a
	}
	bq = eq
	goto Q
S:
	m.StepsLeft = b
	return br
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, w, g, Z, aa, ab, ac, ad, ae, af, aS, ag, bT, bU, bV int32
	var bW, bX, bY, bZ, n, b0, b1, D, b2, aT, ah, b3, b4, b5, b6, b7 int32
	var E, b8, b9, ca, cb, o, c, h, aU, cc, cd, ce, cf, cg, ch, ci int32
	var x, cj, aV, aW, y, ck, ai, z, cl, aX, aY, cm, cn, A, co, cp int32
	var B, C, cq, aZ, cr, a0, cs, F, ct, G, cu, a1, cv, cw, aj, cx int32
	var a2, a3, ak, a4, cy, a5, a6, a7, a8, cz, cA, al, cB, cC, cD, H int32
	var I, J, K, L, cE, cF, cG, cH, cI, cJ, N, cK, cL, cM, am, cN int32
	var q, cO, a9, cP, cQ, ba, cR, cS, cT, p, cU, cV, bb, cW, f, cX int32
	var cY, O, cZ, an, c0, c1, c2, c3, c4, ao, c5, c6, c7, i, ap, P int32
	var c8, c9, da, db, dc, dd, de, Q, df, aq, dg, ar, bc, bd, be, dh int32
	var di, bf, dj, dk, bg, dl, dm, dn, do, dp, as, dq, dr, ds, dt, du int32
	var dv, at, dw, dx, dy, bh, dz, bi, dA, dB, R, dC, au, dD, dE, dF int32
	var dG, dH, av, dI, dJ, dK, j, aw, S, dL, dM, dN, dO, dP, dQ, dR int32
	var T, dS, ax, dT, ay, bj, bk, bl, dU, dV, bm, dW, dX, bn, dY, dZ int32
	var d0, d1, d2, az, d3, d4, d5, d6, d7, d8, aA, d9, ea, eb, bo, ec int32
	var bp, ed, ee, U, ef, aB, eg, eh, ei, ej, ek, aC, el, em, en, k int32
	var aD, V, eo, ep, eq, er, es, et, eu, W, ev, aE, ew, aF, bq, br int32
	var bs, ex, ey, bt, ez, eA, bu, eB, eC, eD, eE, eF, aG, eG, eH, eI int32
	var eJ, eK, eL, aH, eM, eN, eO, bv, eP, bw, eQ, bx, eR, aI, aJ, eS int32
	var aK, eT, eU, eV, eW, eX, aL, eY, eZ, e0, l, aM, aN, e1, e2, e3 int32
	var e4, e5, e6, e7, X, e8, aO, e9, aP, by, bz, bA, fa, fb, bB, fc int32
	var fd, bC, fe, ff, fg, fh, fi, aQ, fj, fk, fl, fm, fn, fo, aR, fp int32
	var fq, fr, fs, ft, r, s, t, u, v, fu, fv, fw, fx, fy, fz, e int32
	var fA, fB, fC int32
	Y = 0
	bD = m.G1
	if bD == 2 {
		goto u
	}
	w = l0
	g = l1
	Z = l2
	aa = l3
	ab = l4
	ac = l5
	ad = l6
	ae = l7
	af = l8
	aS = Y
	ag = Y
v:
	bT = m.G1
	if bT == 2 {
		goto w
	}
	n = Y
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	D = aS
z:
	b2 = m.G1
	aT = 0
	if base.B2i32(b2 == aT)|base.B2i32(n == aT) != 0 {
		goto A
	}
	q = D
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	p = ag
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	f = q
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	O = w
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 2) != 0 {
		goto I
	}
	bi = O
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	R = bi
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	bp = R
N:
	ed = m.G1
	if ed == 0 {
		goto O
	}
	U = bp
P:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(n == 4) != 0 {
		goto Q
	}
	bw = U
R:
	eQ = m.G1
	if eQ == 0 {
		goto S
	}
	aI = bw
	aJ = g
T:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(n == 5) != 0 {
		goto U
	}
V:
	ft = m.G1
	if ft == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 44
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = bI
	g = bS
	Z = bJ
	aa = bK
	ab = bL
	ac = bM
	ad = bN
	ae = bO
	af = bP
	aS = bQ
	ag = bR
	goto v
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = v
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = u
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 44
	m.StepsLeft = b
	return 0
w:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = bZ
	goto x
y:
	b1 = *(*int32)(unsafe.Add(a, _consts[45]))
	D = b1
	goto z
A:
	ah = 0
	b3 = m.G1
	if b3 == 2 {
		goto X
	}
	o = D
	c = 48
	h = 17109288
	aU = ah
Y:
	cc = m.G1
	if cc == 2 {
		goto Z
	}
	x = ah
aa:
	cj = m.G1
	if cj == 0 {
		goto ab
	}
	aW = ah
	y = aU
ac:
	ck = m.G1
	if ck == 0 {
		goto ad
	}
	z = y
ae:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(x == aX) != 0 {
		goto af
	}
	A = h
ag:
	co = m.G1
	if co == 0 {
		goto ah
	}
	B = A
	C = z
p:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(x == 1) != 0 {
		goto ai
	}
	F = B
aj:
	ct = m.G1
	if ct != 0 {
		goto ak
	}
	G = F + 16
al:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(x == 2) != 0 {
		goto am
	}
	aj = c
an:
	cx = m.G1
	if cx == 0 {
		goto ao
	}
ap:
	a2 = G
	a3 = aj
	ak = F
	a4 = C
aq:
	cy = m.G1
	if cy == 0 {
		goto ar
	}
	a5 = a2
	a6 = a3
	a7 = ak
	a8 = a4
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	al = a5
au:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(x == 3) != 0 {
		goto av
	}
aw:
	cD = m.G1
	if cD == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		r = w
		s = g
		t = D
		u = ag
		v = 0
		goto a
	}
	q = am
	goto B
X:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = b8
	c = b9
	h = ca
	aU = cb
	goto Y
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = L
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	am = 0
	goto g
Z:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	x = ci
	goto aa
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(h+32)))
	aW = base.B2i32(aV&2 == 0)
	y = aV
	goto ac
ad:
	if aW != 0 {
		B = h
		C = y
		goto p
	}
	if y&1 == 0 {
		a5 = o
		a6 = c
		a7 = h
		a8 = y
		goto as
	}
	ai = c + 16
	if 320 < uint32(ai) {
		B = h
		C = ai
		goto p
	}
	z = ai
	goto ae
af:
	aY = 0
	m.StepsLeft = b - 1
	cm = Fn1446(m, o, 2, aY, h, z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		H = o
		I = c
		J = h
		K = z
		L = aY
		goto b
	}
	A = cm
	goto ag
ah:
	cp = base.B2i32(c == 0)
	if c == 0 {
		a2 = cp
		a3 = c
		ak = A
		a4 = z
		goto aq
	}
	base.MemoryFill(m, A+16, int32(0), c)
	am = A
	goto g
ai:
	aZ = 0
	m.StepsLeft = b - 1
	cr = Fn1446(m, o, aZ, aZ, B, 20)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cs = m.G1
	if cs == a0 {
		H = o
		I = c
		J = B
		K = C
		L = a0
		goto b
	}
	F = cr
	goto aj
ak:
	G = o
	goto al
am:
	a1 = 1
	m.StepsLeft = b - 1
	cv = Fn1441(m, a1, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a1 {
		H = G
		I = c
		J = F
		K = C
		L = 2
		goto b
	}
	aj = cv
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	goto ap
ar:
	am = ak
	goto g
at:
	cA = *(*int32)(unsafe.Add(a, _consts[35]))
	al = cA
	goto au
av:
	m.StepsLeft = b - 1
	Fn1016(m, al, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		H = al
		I = a6
		J = a7
		K = a8
		L = 3
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a9 = q + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	if cP&2 != 0 {
		goto ay
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cQ
az:
	*(*int32)(unsafe.Add(a, uint32(ba))) = 10
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	m.StepsLeft = b - 1
	cT = Fn4895(m, cS)
	a = m.M
	b = m.StepsLeft
	p = cT
	goto D
ay:
	ba = a9
	goto az
E:
	m.StepsLeft = b - 1
	cV = Fn871(m, q, w, g, Z, aa, ab, 2, p)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cW = m.G1
	if cW == bb {
		r = w
		s = g
		t = q
		u = p
		v = bb
		goto a
	}
	f = cV
	goto F
G:
	cY = *(*int32)(unsafe.Add(a, _consts[46]))
	O = cY
	goto H
I:
	an = 0
	c0 = m.G1
	if c0 == 2 {
		goto aA
	}
	i = f
	ap = O
	P = ac
aB:
	c8 = m.G1
	if c8 == 2 {
		goto aC
	}
	Q = an
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	aq = base.B2i32(i == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	bd = aq
	be = an
aH:
	dh = m.G1
	if dh == 0 {
		goto aI
	}
aJ:
	di = m.G1
	bf = 0
	if base.B2i32(di == bf)|base.B2i32(Q == bf) != 0 {
		goto aK
	}
h:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(Q == 1) != 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(Q == 2) != 0 {
		goto aO
	}
aP:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dz = m.G1
	if dz == 1 {
		r = O
		s = g
		t = f
		u = p
		v = 2
		goto a
	}
	bi = bh
	goto J
aA:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	i = c5
	ap = c6
	P = c7
	goto aB
i:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = as
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(at))) = i
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = P
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bh = 0
	goto q
aC:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	Q = de
	goto aD
aE:
	aq = an
	goto aF
aG:
	if aq != 0 {
		goto c
	}
	if i&3 != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = ar & 31
	if bc == 27 {
		goto c
	}
	if ar&2048 != 0 {
		goto c
	}
	bd = ar
	be = base.B2i32(bc != 5)
	goto aH
aI:
	if be != 0 {
		goto h
	}
	if bd&49152 == 0 {
		goto h
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4019(m, i)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		as = 0
		goto i
	}
	goto h
aL:
	m.StepsLeft = b - 1
	Fn4817(m, i, ap, P)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dl = m.G1
	if dl == bg {
		as = bg
		goto i
	}
	goto aM
aN:
	bh = P
	goto q
aO:
	m.StepsLeft = b - 1
	Fn1119(m, i)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		as = 2
		goto i
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dB = *(*int32)(unsafe.Add(a, _consts[47]))
	R = dB
	goto L
M:
	au = 0
	dD = m.G1
	if dD == 2 {
		goto aR
	}
	j = f
	aw = R
	S = ad
aS:
	dL = m.G1
	if dL == 2 {
		goto aT
	}
	T = au
aU:
	dS = m.G1
	if dS != 0 {
		goto aV
	}
	ax = base.B2i32(j == 0)
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
	bk = ax
	bl = au
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
a0:
	dV = m.G1
	bm = 0
	if base.B2i32(dV == bm)|base.B2i32(T == bm) != 0 {
		goto a1
	}
j:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(T == 1) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
d:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(T == 2) != 0 {
		goto a5
	}
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ec = m.G1
	if ec == 1 {
		r = R
		s = g
		t = f
		u = p
		v = 3
		goto a
	}
	bp = bo
	goto N
aR:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	dJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(av)+8))
	j = dI
	aw = dJ
	S = dK
	goto aS
k:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = az
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = j
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = S
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	bo = 0
	goto r
aT:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	T = dR
	goto aU
aV:
	ax = au
	goto aW
aX:
	if ax != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = ay & 31
	if bj == 27 {
		goto d
	}
	if ay&2048 != 0 {
		goto d
	}
	bk = ay
	bl = base.B2i32(bj != 5)
	goto aY
aZ:
	if bl != 0 {
		goto j
	}
	if bk&49152 == 0 {
		goto j
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4019(m, j)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		az = 0
		goto k
	}
	goto j
a2:
	m.StepsLeft = b - 1
	Fn4817(m, j, aw, S)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dY = m.G1
	if dY == bn {
		az = bn
		goto k
	}
	goto a3
a4:
	bo = S
	goto r
a5:
	m.StepsLeft = b - 1
	Fn1119(m, j)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		az = 2
		goto k
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ee = *(*int32)(unsafe.Add(a, _consts[48]))
	U = ee
	goto P
Q:
	aB = 0
	eg = m.G1
	if eg == 2 {
		goto a8
	}
	k = f
	aD = U
	V = ae
a9:
	eo = m.G1
	if eo == 2 {
		goto ba
	}
	W = aB
bb:
	ev = m.G1
	if ev != 0 {
		goto bc
	}
	aE = base.B2i32(k == 0)
bd:
	ew = m.G1
	if ew == 0 {
		goto be
	}
	br = aE
	bs = aB
bf:
	ex = m.G1
	if ex == 0 {
		goto bg
	}
bh:
	ey = m.G1
	bt = 0
	if base.B2i32(ey == bt)|base.B2i32(W == bt) != 0 {
		goto bi
	}
l:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
bk:
	eC = m.G1
	if eC == 0 {
		goto bl
	}
e:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(W == 2) != 0 {
		goto bm
	}
bn:
	eF = m.G1
	if eF == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eP = m.G1
	if eP == 1 {
		r = U
		s = g
		t = f
		u = p
		v = 4
		goto a
	}
	bw = bv
	goto R
a8:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aC)))
	em = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	k = el
	aD = em
	V = en
	goto a9
m:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = aG
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = k
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = V
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	bv = 0
	goto s
ba:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	W = eu
	goto bb
bc:
	aE = aB
	goto bd
be:
	if aE != 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = aF & 31
	if bq == 27 {
		goto e
	}
	if aF&2048 != 0 {
		goto e
	}
	br = aF
	bs = base.B2i32(bq != 5)
	goto bf
bg:
	if bs != 0 {
		goto l
	}
	if br&49152 == 0 {
		goto l
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4019(m, k)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aG = 0
		goto m
	}
	goto l
bj:
	m.StepsLeft = b - 1
	Fn4817(m, k, aD, V)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eB = m.G1
	if eB == bu {
		aG = bu
		goto m
	}
	goto bk
bl:
	bv = V
	goto s
bm:
	m.StepsLeft = b - 1
	Fn1119(m, k)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		aG = 2
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if af != 0 {
		goto bp
	}
	bx = 0
bq:
	eR = *(*int32)(unsafe.Add(a, _consts[49]))
	aI = eR
	aJ = bx
	goto T
bp:
	bx = 6
	goto bq
U:
	aK = 0
	eT = m.G1
	if eT == 2 {
		goto br
	}
	l = f
	aM = aI
	aN = aJ
bs:
	e1 = m.G1
	if e1 == 2 {
		goto bt
	}
	X = aK
bu:
	e8 = m.G1
	if e8 != 0 {
		goto bv
	}
	aO = base.B2i32(l == 0)
bw:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	bz = aO
	bA = aK
by:
	fa = m.G1
	if fa == 0 {
		goto bz
	}
bA:
	fb = m.G1
	bB = 0
	if base.B2i32(fb == bB)|base.B2i32(X == bB) != 0 {
		goto bB
	}
n:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(X == 1) != 0 {
		goto bC
	}
bD:
	ff = m.G1
	if ff == 0 {
		goto t
	}
f:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(X == 2) != 0 {
		goto bE
	}
bF:
	fi = m.G1
	if fi == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fs = m.G1
	if fs == 1 {
		r = aI
		s = aJ
		t = f
		u = p
		v = 5
		goto a
	}
	goto V
br:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aL)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	l = eY
	aM = eZ
	aN = e0
	goto bs
o:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = aQ
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = l
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aN
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	goto t
bt:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	X = e7
	goto bu
bv:
	aO = aK
	goto bw
bx:
	if aO != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	by = aP & 31
	if by == 27 {
		goto f
	}
	if aP&2048 != 0 {
		goto f
	}
	bz = aP
	bA = base.B2i32(by != 5)
	goto by
bz:
	if bA != 0 {
		goto n
	}
	if bz&49152 == 0 {
		goto n
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4019(m, l)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		aQ = 0
		goto o
	}
	goto n
bC:
	m.StepsLeft = b - 1
	Fn4817(m, l, aM, aN)
	a = m.M
	b = m.StepsLeft
	bC = 1
	fe = m.G1
	if fe == bC {
		aQ = bC
		goto o
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn1119(m, l)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		aQ = 2
		goto o
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b
	return f
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bQ, bR, bS, bT, bU, v, bV, bW, bX, bY, bZ, b0, g, h, aq int32
	var ar, V, as, b1, b2, b3, b4, b5, b6, b7, i, b8, aV, aW, b9, ca int32
	var cb, cc, cd, ce, cf, aX, cg, ch, ci, cj, ck, cl, cm, aY, cn, co int32
	var W, cp, aZ, a0, cq, cr, a1, cs, ct, cu, cv, cw, cx, a2, cy, cz int32
	var cA, cB, cC, a3, cD, j, cE, cF, X, cG, at, cH, cI, cJ, cK, cL int32
	var Y, cM, cN, cO, cP, n, e, k, a4, cQ, cR, cS, cT, cU, cV, cW int32
	var E, cX, a5, a6, F, cY, au, G, cZ, a7, a8, c0, c1, H, c2, c3 int32
	var I, J, c4, a9, c5, ba, c6, Z, c7, aa, c8, bb, c9, da, av, db int32
	var bc, bd, aw, be, dc, bf, bg, bh, bi, dd, de, ax, df, dg, dh, ab int32
	var ac, ad, ae, af, di, dj, dk, dl, dm, dn, ag, do, dp, dq, ay, bj int32
	var dr, w, ds, bk, dt, du, az, aA, dv, aB, dw, dx, dy, dz, dA, aC int32
	var dB, dC, dD, d, x, bl, dE, dF, dG, dH, dI, dJ, dK, y, dL, K int32
	var dM, L, bm, N, bn, dN, bo, aD, dO, bp, dP, ah, dQ, dR, bq, dS int32
	var O, dT, ai, dU, dV, dW, dX, z, dY, dZ, d0, br, d1, d2, aE, d3 int32
	var d4, d5, P, Q, R, d6, d7, d8, d9, ea, eb, aF, ec, ed, ee, bs int32
	var ef, A, eg, eh, S, bt, ei, aj, ak, bu, aG, B, c, ej, bv, ek int32
	var el, em, en, eo, aH, ep, eq, er, al, aI, bw, es, et, eu, ev, ew int32
	var ex, ey, bx, ez, eA, aJ, eB, by, bz, eC, eD, bA, eE, eF, eG, eH int32
	var eI, eJ, eK, aK, eL, eM, eN, bB, eO, aL, eP, eQ, bC, bD, eR, bE int32
	var am, aM, eS, aN, eT, eU, eV, eW, eX, aO, eY, eZ, e0, f, bF, bG int32
	var e1, e2, e3, e4, e5, e6, e7, aP, e8, e9, fa, bH, fb, aQ, aR, fc int32
	var bI, fd, fe, l, ff, fg, fh, fi, bJ, fj, fk, bK, bL, fl, fm, fn int32
	var fo, fp, fq, aS, fr, fs, ft, an, fu, bM, T, C, o, fv, fw, ao int32
	var fx, ap, fy, fz, aT, fA, aU, bN, bO, fB, bP, fC, fD, p, q, r int32
	var s, t, u, fE, fF, fG, fH, fI, fJ, D, fK, fL, fM int32
	var fN float64
	U = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	g = l0
	h = l1
	aq = l2
	ar = U
	V = U
	as = U
s:
	b1 = m.G1
	if b1 == 2 {
		goto t
	}
	i = U
u:
	b8 = m.G1
	aV = 0
	if base.B2i32(b8 == aV)|base.B2i32(i == aV) != 0 {
		goto v
	}
	j = as
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	X = ar
y:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	w = V
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	aA = X
C:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	A = w
E:
	eg = m.G1
	eh = m.G1
	if eh != 0 {
		goto F
	}
	S = base.B2i32(2 <= uint32(g))
G:
	if S != 0 {
		goto H
	}
	bt = 1
I:
	if bt != 0 {
		goto J
	}
	aU = g
	bN = h
	bO = S
K:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(i == 6) != 0 {
		goto L
	}
M:
	fD = m.G1
	if fD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = bV
	h = b0
	aq = bW
	ar = bX
	V = bY
	as = bZ
	goto s
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = u
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = t
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 24
	m.StepsLeft = b
	return 0
t:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	i = b7
	goto u
v:
	aW = 0
	b9 = m.G1
	if b9 == 2 {
		goto O
	}
	aX = aW
P:
	cg = m.G1
	if cg == 2 {
		goto Q
	}
	aY = aW
R:
	cn = m.G1
	if cn == 0 {
		goto S
	}
	W = aX
T:
	cp = m.G1
	aZ = 0
	if base.B2i32(cp == aZ)|base.B2i32(aY == aZ) != 0 {
		goto U
	}
	a1 = W
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cD = m.G1
	if cD == 1 {
		p = g
		q = h
		r = ar
		s = V
		t = as
		u = 0
		goto a
	}
	j = a3
	goto w
O:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = cf
	goto P
X:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = a0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + a2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = W
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + a2
	a3 = 0
	goto l
Q:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aY = cm
	goto R
S:
	co = *(*int32)(unsafe.Add(a, _consts[22]))
	W = co
	goto T
U:
	a0 = 0
	m.StepsLeft = b - 1
	cq = Fn2943(m, W, a0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto X
	}
	a1 = cq
	goto V
W:
	a3 = a1
	goto l
x:
	cF = *(*int32)(unsafe.Add(a, _consts[50]))
	X = cF
	goto y
z:
	at = 0
	cH = m.G1
	if cH == 2 {
		goto Y
	}
	n = X
	e = 8
	k = 17109368
	a4 = at
Z:
	cQ = m.G1
	if cQ == 2 {
		goto aa
	}
	E = at
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	a6 = at
	F = a4
ad:
	cY = m.G1
	if cY == 0 {
		goto ae
	}
	G = F
af:
	cZ = m.G1
	a7 = 0
	if base.B2i32(cZ == a7)|base.B2i32(E == a7) != 0 {
		goto ag
	}
	H = k
ah:
	c2 = m.G1
	if c2 == 0 {
		goto ai
	}
	I = H
	J = G
m:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(E == 1) != 0 {
		goto aj
	}
	Z = I
ak:
	c7 = m.G1
	if c7 != 0 {
		goto al
	}
	aa = Z + 16
am:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(E == 2) != 0 {
		goto an
	}
	av = e
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
aq:
	bc = aa
	bd = av
	aw = Z
	be = J
ar:
	dc = m.G1
	if dc == 0 {
		goto as
	}
	bf = bc
	bg = bd
	bh = aw
	bi = be
at:
	dd = m.G1
	if dd == 0 {
		goto au
	}
	ax = bf
av:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(E == 3) != 0 {
		goto aw
	}
ax:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = 1
	dr = m.G1
	if dr == bj {
		p = g
		q = h
		r = X
		s = V
		t = j
		u = bj
		goto a
	}
	w = ay
	goto A
Y:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	n = cM
	e = cN
	k = cO
	a4 = cP
	goto Z
c:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = af
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ab
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	ay = 0
	goto h
aa:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	E = cW
	goto ab
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(k+32)))
	a6 = base.B2i32(a5&2 == 0)
	F = a5
	goto ad
ae:
	if a6 != 0 {
		I = k
		J = F
		goto m
	}
	if F&1 == 0 {
		bf = n
		bg = e
		bh = k
		bi = F
		goto at
	}
	au = e + 16
	if 320 < uint32(au) {
		I = k
		J = au
		goto m
	}
	G = au
	goto af
ag:
	a8 = 0
	m.StepsLeft = b - 1
	c0 = Fn1446(m, n, 2, a8, k, G)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ab = n
		ac = e
		ad = k
		ae = G
		af = a8
		goto c
	}
	H = c0
	goto ah
ai:
	c3 = base.B2i32(e == 0)
	if e == 0 {
		bc = c3
		bd = e
		aw = H
		be = G
		goto ar
	}
	base.MemoryFill(m, H+16, int32(0), e)
	ay = H
	goto h
aj:
	a9 = 0
	m.StepsLeft = b - 1
	c5 = Fn1446(m, n, a9, a9, I, 20)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c6 = m.G1
	if c6 == ba {
		ab = n
		ac = e
		ad = I
		ae = J
		af = ba
		goto c
	}
	Z = c5
	goto ak
al:
	aa = n
	goto am
an:
	bb = 1
	m.StepsLeft = b - 1
	c9 = Fn1441(m, bb, e)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == bb {
		ab = aa
		ac = e
		ad = Z
		ae = J
		af = 2
		goto c
	}
	av = c9
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(aa))) = av
	goto aq
as:
	ay = aw
	goto h
au:
	de = *(*int32)(unsafe.Add(a, _consts[35]))
	ax = de
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1016(m, ax, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ab = ax
		ac = bg
		ad = bh
		ae = bi
		af = 3
		goto c
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bk = w + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(w+12))))
	if dt&2 == 0 {
		goto az
	}
	az = bk
aA:
	*(*int32)(unsafe.Add(a, uint32(az))) = 10
	aA = az
	goto C
az:
	du = *(*int32)(unsafe.Add(a, uint32(bk)))
	az = du
	goto aA
D:
	aB = 0
	dw = m.G1
	if dw == 2 {
		goto aB
	}
	d = w
	x = j
	bl = aB
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	y = aB
aE:
	dL = m.G1
	if dL != 0 {
		goto aF
	}
	K = base.B2i32(d == 0)
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	N = K
	bn = aB
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
	aD = N
aK:
	dO = m.G1
	bp = 0
	if base.B2i32(dO == bp)|base.B2i32(y == bp) != 0 {
		goto aL
	}
aM:
	ah = aD
n:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(y == 1) != 0 {
		goto aN
	}
	O = ah
aO:
	dT = m.G1
	if dT == 0 {
		goto aP
	}
	ai = O
aQ:
	dU = m.G1
	if dU == 0 {
		goto aR
	}
aS:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(y == 2) != 0 {
		goto aT
	}
i:
	dX = m.G1
	if dX == 0 {
		goto aU
	}
	z = ai
d:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(y == 3) != 0 {
		goto aV
	}
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	br = z
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
	aE = d
a0:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(y == 4) != 0 {
		goto a1
	}
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ef = m.G1
	if ef == 1 {
		p = g
		q = h
		r = aA
		s = w
		t = j
		u = 2
		goto a
	}
	A = bs
	goto E
aB:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	dC = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d = dB
	x = dD
	bl = dC
	goto aC
b:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = R
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = P
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = Q
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	bs = 0
	goto o
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	y = dK
	goto aE
aF:
	K = bl
	goto aG
aH:
	if K != 0 {
		z = K
		goto d
	}
	if d&3 != 0 {
		z = K
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = L & 31
	if bm == 27 {
		z = L
		goto d
	}
	if L&2048 != 0 {
		z = L
		goto d
	}
	N = L
	bn = base.B2i32(bm != 5)
	goto aI
aJ:
	if bn != 0 {
		ah = N
		goto n
	}
	bo = base.B2i32(N&49152 == 0)
	if N&49152 == 0 {
		ah = bo
		goto n
	}
	aD = bo
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		P = d
		Q = aD
		R = 0
		goto b
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dR = Fn1043(m, d, 17109368)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dS = m.G1
	if dS == bq {
		P = d
		Q = ah
		R = bq
		goto b
	}
	O = dR
	goto aO
aP:
	if O == 0 {
		br = O
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	ai = base.B2i32(x == 0)
	goto aQ
aR:
	if ai != 0 {
		goto i
	}
	if x&3 != 0 {
		goto i
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1499(m, d, x)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		P = d
		Q = ai
		R = 2
		goto b
	}
	goto i
aU:
	bs = d
	goto o
aV:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		P = d
		Q = z
		R = 3
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = d2
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1016(m, aE, 16807125, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		P = aE
		Q = br
		R = 4
		goto b
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	S = aA
	goto G
H:
	bt = eg
	goto I
J:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	aG = g
	B = h
	c = S
a5:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 3) != 0 {
		goto a6
	}
	aL = aG
a7:
	eP = m.G1
	if eP == 0 {
		goto a8
	}
	aM = aL
a9:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(i == 4) != 0 {
		goto ba
	}
	bM = aM
bb:
	T = B
	C = c
	o = bM
e:
	fv = m.G1
	if fv == 0 {
		goto bc
	}
	ao = T
bd:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 5) != 0 {
		goto be
	}
	aT = o
bf:
	fA = m.G1
	if fA == 0 {
		goto bg
	}
	aU = aT
	bN = ao
	bO = C
	goto K
a4:
	if g == 0 {
		T = h
		C = S
		o = 2
		goto e
	}
	aj = 2
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = base.B2i32(ak == aj)
	if ak == aj {
		T = bu
		C = ak
		o = aj
		goto e
	}
	aG = aj
	B = bu
	c = ak
	goto a5
a6:
	bv = 0
	ek = m.G1
	if ek == 2 {
		goto bh
	}
	al = c
	aI = 3457
	bw = bv
bi:
	es = m.G1
	if es == 2 {
		goto bj
	}
	bx = bv
bk:
	ez = m.G1
	if ez == 0 {
		goto bl
	}
	aJ = bw
bm:
	eB = m.G1
	by = 0
	if base.B2i32(eB == by)|base.B2i32(bx == by) != 0 {
		goto bn
	}
	bA = al
bo:
	eE = m.G1
	if eE == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eO = m.G1
	if eO == 1 {
		p = aG
		q = B
		r = c
		s = A
		t = j
		u = 3
		goto a
	}
	aL = bB
	goto a7
bh:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aH)))
	eq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	al = ep
	aI = eq
	bw = er
	goto bi
bq:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bz
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = al
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	bB = 0
	goto p
bj:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bx = ey
	goto bk
bl:
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = eA
	goto bm
bn:
	bz = 0
	m.StepsLeft = b - 1
	eC = Fn4926(m, aJ, al, aI, bz)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bq
	}
	bA = eC
	goto bo
bp:
	bB = bA
	goto p
a8:
	if aL != 0 {
		T = B
		C = c
		o = c
		goto e
	}
	eQ = base.B2i32(c == 0)
	if c == 0 {
		am = eQ
		goto f
	}
	bC = c & 3
	if bC != 0 {
		am = bC
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	eR = base.B2i32(bD&31 != 4)
	if bD&31 != 4 {
		am = eR
		goto f
	}
	fN = *(*float64)(unsafe.Add(a, uint32(c+8)))
	bE = base.F64_ne(fN, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bE != 0 {
		am = bE
		goto f
	}
	T = B
	C = c
	o = c
	goto e
f:
	aM = am
	goto a9
ba:
	aN = 0
	eT = m.G1
	if eT == 2 {
		goto br
	}
	f = c
	bF = aN
	bG = aN
bs:
	e1 = m.G1
	if e1 == 2 {
		goto bt
	}
	aP = aN
bu:
	e8 = m.G1
	if e8 == 0 {
		goto bv
	}
	aQ = bF
	aR = bG
bw:
	fc = m.G1
	bI = 0
	if base.B2i32(fc == bI)|base.B2i32(aP == bI) != 0 {
		goto bx
	}
	l = aQ
by:
	ff = m.G1
	if ff == 0 {
		goto bz
	}
bA:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aP == 1) != 0 {
		goto bB
	}
bC:
	fk = m.G1
	if fk == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fu = m.G1
	if fu == 1 {
		p = aM
		q = B
		r = c
		s = A
		t = j
		u = 4
		goto a
	}
	bM = an
	goto bb
br:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	f = eY
	bF = e0
	bG = eZ
	goto bs
q:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bL
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = f
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	an = 0
	goto g
bt:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aP = e7
	goto bu
bv:
	if f&1 != 0 {
		goto bE
	}
	if f == 0 {
		goto j
	}
	if f&2 != 0 {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e9&31 != 10 {
		goto j
	}
	an = f
	goto g
bE:
	an = f
	goto g
j:
	fa = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = fa + 8
	fb = *(*int32)(unsafe.Add(a, uint32(bH)))
	aQ = bH
	aR = fb
	goto bw
bx:
	m.StepsLeft = b - 1
	fd = Fn2843(m, f, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bK = aQ
		bL = 0
		goto q
	}
	l = fd
	goto by
bz:
	if l&1 == 0 {
		goto bF
	}
bG:
	fh = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(fh+8))) = aR
	an = l
	goto g
k:
	goto bA
bF:
	if l == 0 {
		goto k
	}
	if l&2 != 0 {
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)))
	if fg&31 != 10 {
		goto k
	}
	goto bG
bB:
	m.StepsLeft = b - 1
	Fn2844(m, f, 16811085, 16784433, l)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	fj = m.G1
	if fj == bJ {
		bK = l
		bL = bJ
		goto q
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	fw = *(*int32)(unsafe.Add(a, _consts[51]))
	ao = fw
	goto bd
be:
	ap = 0
	m.StepsLeft = b - 1
	fy = Fn871(m, aq, A, ao, ap, ap, ap, o, ap)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		p = o
		q = ao
		r = C
		s = A
		t = j
		u = 5
		goto a
	}
	aT = fy
	goto bf
bg:
	m.StepsLeft = b
	return aT
L:
	bP = 1
	m.StepsLeft = b - 1
	Fn4903(m, aU, 0, bP)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == bP {
		p = aU
		q = bN
		r = bO
		s = A
		t = j
		u = 6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, a6, a7, a8, a9, ba, q, bb, bc, bd, be, bf, bg, ax, c, ay int32
	var R, r, s, bh, bi, bj, bk, bl, bm, bn, f, bo, az, aA, S, x int32
	var bp, aB, bq, br, d, bs, C, bt, aC, aD, T, bu, D, bv, bw, bx int32
	var by, bz, t, bA, bB, bC, bD, bE, bF, U, E, V, y, W, aE, bG int32
	var bH, bI, bJ, bK, bL, bM, X, bN, bO, h, Y, F, Z, G, bP, aF int32
	var aa, bQ, aG, aH, bR, bS, ab, bT, bU, ac, ad, bV, bW, aI, bX, aJ int32
	var bY, aK, aL, aM, aN, bZ, b0, b1, b2, b3, b4, u, b5, b6, b7, aO int32
	var aP, b8, i, b9, ca, H, I, cb, aQ, cc, cd, ce, cf, cg, J, ch int32
	var ci, cj, ck, ae, K, L, aR, cl, cm, cn, co, cp, cq, cr, af, cs int32
	var ct, aS, z, cu, aT, cv, cw, ag, cx, ah, cy, ai, cz, cA, aU, cB int32
	var aV, aW, cC, cD, cE, cF, cG, cH, N, cI, cJ, cK, aX, cL, e, cM int32
	var v, cN, cO, cP, cQ, cR, aY, A, cS, cT, B, cU, aj, cV, cW, cX int32
	var cY, cZ, ak, c0, c1, c2, g, al, O, c3, c4, c5, c6, c7, c8, c9 int32
	var P, da, am, db, an, aZ, a0, a1, dc, dd, a2, de, df, a3, dg, dh int32
	var di, dj, dk, ao, dl, dm, dn, do, dp, dq, ap, dr, ds, dt, a4, du int32
	var a5, dv, Q, dw, dx, dy, aq, dz, ar, as, at, au, dA, dB, av, dC int32
	var dD, dE, j, k, l, n, o, p, dF, dG, dH, dI, dJ, dK, w, dL int32
	var dM, dN int32
	aw = 0
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	ax = l0
	c = l1
	ay = l2
	R = l3
	r = l4
	s = aw
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	f = aw
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	S = ax
	x = ay
q:
	bp = m.G1
	aB = 0
	if base.B2i32(bp == aB)|base.B2i32(f == aB) != 0 {
		goto r
	}
	d = R
s:
	bs = m.G1
	if bs != 0 {
		goto t
	}
	C = base.B2i32(d == 0)
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	T = C
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	i = r
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	H = T
	I = s
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	e = H
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	v = I
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	aY = e
K:
	A = aY
e:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	B = c
M:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	a5 = A
O:
	dv = m.G1
	if dv != 0 {
		goto P
	}
	Q = x + 12
Q:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	aq = Q
S:
	dz = m.G1
	if dz == 0 {
		goto T
	}
	ar = aq
	as = B
	at = i
	au = v
f:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	av = ar
V:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	dE = m.G1
	if dE == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = bb
	c = bg
	ay = bc
	R = bd
	r = be
	s = bf
	goto m
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = p
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 24
	m.StepsLeft = b
	return 0
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	f = bn
	goto o
p:
	az = m.G0
	aA = az - 16
	m.G0 = aA
	S = az
	x = aA
	goto q
r:
	m.StepsLeft = b - 1
	bq = Fn1043(m, c, 17109288)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = S
		k = c
		l = R
		n = r
		o = s
		p = 0
		goto a
	}
	d = bq
	goto s
t:
	C = S
	goto u
v:
	if C != 0 {
		ar = C
		as = c
		at = r
		au = s
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = base.B2i32(aC == 10)
	if aC == 10 {
		ar = aD
		as = c
		at = r
		au = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 2
	T = aD
	goto w
x:
	D = 0
	bv = m.G1
	if bv == 2 {
		goto Z
	}
	U = c
	E = 3073
	V = D
	y = 606
	W = c
	aE = D
aa:
	bG = m.G1
	if bG == 2 {
		goto ab
	}
	X = D
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	F = U
	Z = V
	G = aE
ae:
	bP = m.G1
	if F != 0 {
		goto af
	}
	aF = 1
ag:
	aa = 0
	bQ = m.G1
	if base.B2i32(bQ == aa)|base.B2i32(X == aa) != 0 {
		goto ah
	}
	aG = aa
ai:
	if aG != 0 {
		goto aj
	}
	ab = Z
ak:
	bT = m.G1
	if bT == 0 {
		goto al
	}
	ac = F
	ad = E
am:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(X == 1) != 0 {
		goto an
	}
	aJ = y
ao:
	bY = m.G1
	if bY == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = 1
	b8 = m.G1
	if b8 == aP {
		j = T
		k = c
		l = d
		n = r
		o = s
		p = aP
		goto a
	}
	i = aO
	goto y
Z:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+20))
	U = bA
	E = bB
	V = bC
	y = bD
	W = bE
	aE = bF
	goto aa
h:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aN
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = G
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	aO = 0
	goto g
ab:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	X = bM
	goto ac
ad:
	bO = m.G0
	h = bO - 32
	m.G0 = h
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	F = base.B2i32(y == Y)
	Z = Y
	G = h
	goto ae
af:
	aF = bP
	goto ag
ah:
	aG = aF
	goto ai
aj:
	aH = 0
	m.StepsLeft = b - 1
	bR = Fn2940(m, y, W, aH, -1)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aK = F
		aL = E
		aM = Z
		aN = aH
		goto h
	}
	ab = bR
	goto ak
al:
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = G + 12
	ad = bU
	goto am
an:
	m.StepsLeft = b - 1
	bW = Fn5061(m, 2859, ac, ab, ad)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bX = m.G1
	if bX == aI {
		aK = ac
		aL = ad
		aM = ab
		aN = aI
		goto h
	}
	aJ = bW
	goto ao
ap:
	m.G0 = G + 32
	aO = aJ
	goto g
z:
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	H = ca
	I = d + 28
	goto A
B:
	aQ = 0
	cc = m.G1
	if cc == 2 {
		goto aq
	}
	ae = H
	K = 16854257
	L = 24
	aR = aQ
ar:
	cl = m.G1
	if cl == 2 {
		goto as
	}
	af = aQ
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	z = aR
av:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(af == aT) != 0 {
		goto aw
	}
	ag = K
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	ah = ag
az:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(af == 1) != 0 {
		goto aA
	}
	aU = L
aB:
	cB = m.G1
	if cB == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cL = m.G1
	if cL == 1 {
		j = H
		k = c
		l = d
		n = i
		o = I
		p = 2
		goto a
	}
	e = aX
	goto C
aq:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ae = ch
	K = ck
	L = ci
	aR = cj
	goto ar
j:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aW
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aX = 0
	goto i
as:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	af = cr
	goto at
au:
	ct = m.G0
	aS = ct - 16
	m.G0 = aS
	z = aS
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn3997(m, K, L)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aV = K
		aW = 0
		goto j
	}
	ag = cv
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ag
	ah = z + 12
	goto az
aA:
	ai = 1
	m.StepsLeft = b - 1
	cz = Fn2836(m, ai, ah, ae)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == ai {
		aV = ah
		aW = ai
		goto j
	}
	aU = cz
	goto aB
aC:
	m.G0 = z + 16
	aX = aU
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	v = base.B2i32(e == 0)
	goto E
F:
	if v != 0 {
		A = e
		goto e
	}
	if e&3 != 0 {
		A = e
		goto e
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn1499(m, c, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = e
		k = c
		l = d
		n = i
		o = v
		p = 3
		goto a
	}
	goto I
J:
	cR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aY = cR
	goto K
L:
	cT = *(*int32)(unsafe.Add(a, _consts[53]))
	B = cT
	goto M
N:
	aj = 0
	cV = m.G1
	if cV == 2 {
		goto aD
	}
	g = A
	al = B
	O = i
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	P = aj
aG:
	da = m.G1
	if da != 0 {
		goto aH
	}
	am = base.B2i32(g == 0)
aI:
	db = m.G1
	if db == 0 {
		goto aJ
	}
	a0 = am
	a1 = aj
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
aM:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(P == a2) != 0 {
		goto aN
	}
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(P == 1) != 0 {
		goto aO
	}
aP:
	dh = m.G1
	if dh == 0 {
		goto aQ
	}
b:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(P == 2) != 0 {
		goto aR
	}
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	du = m.G1
	if du == 1 {
		j = A
		k = B
		l = d
		n = i
		o = v
		p = 4
		goto a
	}
	a5 = a4
	goto O
aD:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	g = c0
	al = c1
	O = c2
	goto aE
d:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ao
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = O
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	a4 = 0
	goto k
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	P = c9
	goto aG
aH:
	am = aj
	goto aI
aJ:
	if am != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = an & 31
	if aZ == 27 {
		goto b
	}
	if an&2048 != 0 {
		goto b
	}
	a0 = an
	a1 = base.B2i32(aZ != 5)
	goto aK
aL:
	if a1 != 0 {
		goto c
	}
	if a0&49152 == 0 {
		goto c
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4019(m, g)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ao = 0
		goto d
	}
	goto c
aO:
	m.StepsLeft = b - 1
	Fn4817(m, g, al, O)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dg = m.G1
	if dg == a3 {
		ao = a3
		goto d
	}
	goto aP
aQ:
	a4 = O
	goto k
aR:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ao = 2
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Q = a5
	goto Q
R:
	m.StepsLeft = b - 1
	dx = Fn842(m, Q)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = Q
		k = B
		l = d
		n = i
		o = v
		p = 5
		goto a
	}
	aq = dx
	goto S
T:
	m.G0 = x + 16
	m.StepsLeft = b
	return aq
U:
	dB = *(*int32)(unsafe.Add(a, _consts[6]))
	av = dB
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, av, 16807157, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = av
		k = as
		l = d
		n = at
		o = au
		p = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, x, j int32
	var k, X, aG, aH, aI, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, Y int32
	var d, l, i, b0, n, b1, aJ, aK, Z, b2, b3, b4, b5, b6, y, b7 int32
	var b8, b9, ca, z, aa, aL, aM, cb, cc, cd, ce, cf, cg, ch, ab, ci int32
	var aN, cj, ac, ck, aO, cl, ad, cm, aP, cn, ae, A, co, aQ, cp, aR int32
	var aS, cq, cr, cs, B, ct, aT, cu, aU, cv, aV, cw, cx, cy, cz, cA int32
	var cB, C, cC, cD, cE, aW, cF, af, cG, aX, e, cH, aY, c, o, cI int32
	var D, p, cJ, aZ, cK, cL, cM, cN, cO, E, cP, cQ, cR, cS, F, ag int32
	var ah, ai, cT, cU, cV, cW, cX, cY, cZ, aj, c0, a0, a1, c1, c2, q int32
	var c3, c4, c5, a2, c6, ak, c7, a3, a4, c8, c9, da, db, dc, dd, G int32
	var de, df, dg, a5, a6, dh, H, di, al, am, dj, a7, I, a8, J, an int32
	var dk, K, a9, L, r, N, dl, ao, dm, dn, do, dp, dq, O, dr, ds int32
	var dt, du, P, ap, ba, bb, dv, dw, dx, dy, dz, dA, dB, aq, dC, bc int32
	var dD, ar, dE, bd, dF, as, dG, be, dH, at, Q, dI, bf, dJ, bg, bh int32
	var dK, dL, dM, R, dN, bi, dO, bj, dP, bk, dQ, dR, dS, dT, dU, dV int32
	var S, dW, dX, dY, bl, dZ, bm, d0, au, av, bn, bo, d1, bp, aw, T int32
	var ax, ay, d2, U, az, aA, aB, d3, bq, d4, d5, d6, d7, d8, br, d9 int32
	var ea, aC, bs, eb, ec, ed, ee, ef, eg, eh, bt, ei, ej, V, ek, aD int32
	var aE, el, bu, em, en, eo, ep, eq, er, es, et, bv, eu, ev, ew, ex int32
	var ey, bw, bx, by, bz, ez, bA, eA, eB, eC, eD, eE, eF, eG, bB, eH int32
	var eI, eJ, eK, eL, eM, eN, bC, eO, eP, aF, eQ, bD, eR, eS, eT, eU int32
	var eV, eW, eX, bE, eY, eZ, e0, e1, e2, e3, e4, s, t, u, v, w int32
	var e5, e6, e7, e8, e9, fa, g, fb, fc, fd int32
	W = 0
	bF = m.G1
	if bF == 2 {
		goto i
	}
	x = l0
	j = l1
	k = l2
	X = l3
	aG = l4
	aH = W
	aI = W
j:
	bR = m.G1
	if bR == 2 {
		goto k
	}
	h = W
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	d = aG
	l = aH
	i = aI
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	n = x
p:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(h == aJ) != 0 {
		goto q
	}
	af = k
r:
	cG = m.G1
	if cG == 0 {
		aw = n
		T = af
		ax = d
		ay = l
		goto s
	}
	aX = n
	e = af
t:
	cH = m.G1
	if cH == 0 {
		goto u
	}
	c = aX
	o = l
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	D = d
	p = o
x:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	H = D
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	al = H
	am = p
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	a8 = al
D:
	J = a8
	an = am
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	a9 = e
G:
	L = a9
	r = J
	N = an
b:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	bm = L
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	bp = c
K:
	aw = bp
	T = bm
	ax = r
	ay = N
s:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	U = aw
	az = T
	aA = ax
	aB = ay
M:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	bw = U
	bx = az
	by = aA
	bz = aB
Q:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	e4 = m.G1
	if e4 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = bK
	j = bQ
	k = bL
	X = bM
	aG = bN
	aH = bO
	aI = bP
	goto j
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = w
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 28
	m.StepsLeft = b
	return 0
k:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto l
m:
	bZ = m.G0
	Y = bZ - 16
	m.G0 = Y
	d = Y
	l = base.B2i32(k != 1)
	i = Y
	goto n
o:
	if l != 0 {
		aX = x
		e = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	n = d + 8
	goto p
q:
	aK = 2
	Z = 0
	b2 = m.G1
	if b2 == aK {
		goto U
	}
	z = aK
	aa = n
	aL = Z
	aM = Z
V:
	cb = m.G1
	if cb == 2 {
		goto W
	}
	ab = Z
X:
	ci = m.G1
	if ci == 0 {
		goto Y
	}
	ae = aL
	A = aM
Z:
	co = m.G1
	if A != 0 {
		goto aa
	}
	aQ = 1
ab:
	if aQ != 0 {
		goto ac
	}
ad:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ab == 1) != 0 {
		goto ae
	}
	aU = z
af:
	cv = m.G1
	if cv == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = m.G1
	if cF == 1 {
		s = n
		t = k
		u = d
		v = l
		w = 0
		goto a
	}
	af = aW
	goto r
U:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = b7
	aa = b8
	aL = ca
	aM = b9
	goto V
d:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aV
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ae
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aW = 0
	goto c
W:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ab = ch
	goto X
Y:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(cj+16)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ck&2 == 0 {
		goto ah
	}
	aP = ac
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	ae = aN
	A = cn
	goto Z
ah:
	aO = ac
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	ad = cl & -4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cm&2 == 0 {
		aO = ad
		goto aj
	}
	aP = ad
	goto ai
aa:
	aQ = co
	goto ab
ac:
	cp = m.G1
	aR = 0
	if base.B2i32(cp == aR)|base.B2i32(ab == aR) != 0 {
		goto ak
	}
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	goto ad
ak:
	aS = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, aS)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aV = aS
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	B = 0
	m.StepsLeft = b - 1
	ct = Fn5056(m, ae, A, z, aa, B, B, B, B)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cu = m.G1
	if cu == aT {
		aV = aT
		goto d
	}
	aU = ct
	goto af
ag:
	aW = aU
	goto c
u:
	aY = e + 1
	c = aY
	o = base.B2i32(uint32(aY) < 256)
	goto v
w:
	if o != 0 {
		al = d
		am = o
		goto B
	}
	if 1073741824 <= uint32(c) {
		U = c
		az = e
		aA = d
		aB = o
		goto M
	}
	D = i + 4
	p = c << 2
	goto x
y:
	aZ = 0
	cK = m.G1
	if cK == 2 {
		goto an
	}
	F = D
	ag = p
	ah = c
	ai = aZ
ao:
	cT = m.G1
	if cT == 2 {
		goto ap
	}
	aj = aZ
aq:
	c0 = m.G1
	a0 = 0
	if base.B2i32(c0 == a0)|base.B2i32(aj == a0) != 0 {
		goto ar
	}
	q = ai
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
au:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aj == 1) != 0 {
		goto av
	}
	ak = F
aw:
	c7 = m.G1
	if c7 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = 1
	dh = m.G1
	if dh == a6 {
		s = c
		t = e
		u = D
		v = p
		w = a6
		goto a
	}
	H = a5
	goto z
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = cP
	ag = cS
	ah = cQ
	ai = cR
	goto ao
f:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a3
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	a5 = 0
	goto e
ap:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aj = cZ
	goto aq
ar:
	a1 = 0
	m.StepsLeft = b - 1
	c1 = Fn1437(m, a1, 32794, 20)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a3 = ai
		a4 = a1
		goto f
	}
	q = c1
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	goto au
av:
	m.StepsLeft = b - 1
	c5 = Fn1509(m, ag)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c6 = m.G1
	if c6 == a2 {
		a3 = q
		a4 = a2
		goto f
	}
	ak = c5
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ak
	a5 = ak
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	J = H
	an = p
	goto E
C:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a7
	I = al - (c<<2+15)&-16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	if e <= a7 {
		L = e
		r = I
		N = am
		goto b
	}
	a8 = I
	goto D
F:
	K = e << 2
	if K == 0 {
		L = K
		r = J
		N = an
		goto b
	}
	base.MemoryCopy(m, J+4, X, K)
	a9 = K
	goto G
H:
	ao = 0
	dm = m.G1
	if dm == 2 {
		goto ay
	}
	P = c
	ap = r
	ba = ao
	bb = ao
az:
	dv = m.G1
	if dv == 2 {
		goto aA
	}
	aq = ao
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	at = ba
	Q = bb
aD:
	dI = m.G1
	if Q != 0 {
		goto aE
	}
	bf = 1
aF:
	if bf != 0 {
		goto aG
	}
aH:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aq == 1) != 0 {
		goto aI
	}
	bj = P
aJ:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		s = c
		t = L
		u = r
		v = N
		w = 2
		goto a
	}
	bm = bl
	goto I
ay:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(O)))
	ds = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(O)+8))
	du = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = dr
	ap = ds
	ba = du
	bb = dt
	goto az
h:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = at
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	bl = 0
	goto g
aA:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aq = dB
	goto aB
aC:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	dD = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(dD+16)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dE&2 == 0 {
		goto aL
	}
	be = ar
aM:
	dH = *(*int32)(unsafe.Add(a, uint32(be-4)))
	at = bc
	Q = dH
	goto aD
aL:
	bd = ar
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bd-4)))
	as = dF & -4
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dG&2 == 0 {
		bd = as
		goto aN
	}
	be = as
	goto aM
aE:
	bf = dI
	goto aF
aG:
	dJ = m.G1
	bg = 0
	if base.B2i32(dJ == bg)|base.B2i32(aq == bg) != 0 {
		goto aO
	}
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
	goto aH
aO:
	bh = 0
	m.StepsLeft = b - 1
	Fn4913(m, 16820854, 2, bh)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bk = bh
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	R = 0
	m.StepsLeft = b - 1
	dN = Fn5056(m, at, Q, P, ap, R, R, R, R)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dO = m.G1
	if dO == bi {
		bk = bi
		goto h
	}
	bj = dN
	goto aJ
aK:
	bl = bj
	goto g
J:
	au = i + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	if av != 0 {
		goto aR
	}
aS:
	bp = au
	goto K
aR:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(av+16))) = bn
	bo = av + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	m.StepsLeft = b - 1
	Fn1451(m, d1)
	a = m.M
	b = m.StepsLeft
	goto aS
L:
	if T == 10 {
		bw = aw
		bx = T
		by = ax
		bz = ay
		goto Q
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
N:
	bq = 0
	d4 = m.G1
	if d4 == 2 {
		goto aT
	}
	aC = U
	bs = bq
aU:
	eb = m.G1
	if eb == 2 {
		goto aV
	}
	bt = bq
aW:
	ei = m.G1
	if ei == 0 {
		goto aX
	}
	aD = aC
	aE = bs
aY:
	el = m.G1
	bu = 0
	if base.B2i32(el == bu)|base.B2i32(bt == bu) != 0 {
		goto aZ
	}
a0:
	en = m.G1
	if en == 0 {
		goto a1
	}
a2:
	ex = m.G1
	if ex == 1 {
		s = U
		t = az
		u = aA
		v = aB
		w = 3
		goto a
	}
	goto O
aT:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(br)))
	ea = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aC = d9
	bs = ea
	goto aU
a3:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aD
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aE
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	goto a2
aV:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bt = eh
	goto aW
aX:
	ej = m.G0
	V = ej - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V))) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 4
	ek = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = ek
	aE = V
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1016(m, aD, 16898163, aE)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bA = 0
	eA = m.G1
	if eA == 2 {
		goto a4
	}
	bB = bA
a5:
	eH = m.G1
	if eH == 2 {
		goto a6
	}
	bC = bA
a7:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
	aF = bB
a9:
	eQ = m.G1
	bD = 0
	if base.B2i32(eQ == bD)|base.B2i32(bC == bD) != 0 {
		goto ba
	}
bb:
	eS = m.G1
	if eS == 0 {
		goto bc
	}
bd:
	e3 = m.G1
	if e3 == 1 {
		s = bw
		t = bx
		u = by
		v = bz
		w = 4
		goto a
	}
	goto S
a4:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bB = eG
	goto a5
be:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + bE
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = aF
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + bE
	goto bd
a6:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bC = eN
	goto a7
a8:
	eP = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = eP
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5134(m, aF, 2)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto be
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aU, aV, aW, aX, aY, h, aZ, a0, a1, a2, a3, a4, f, g, q int32
	var am, L, N, a5, a6, a7, a8, a9, ba, bb, i, bc, z, bd, be, bf int32
	var bg, bh, A, B, r, bi, O, bj, an, bk, bl, ao, c, C, bm, bn int32
	var bo, ap, j, aq, ar, as, bp, s, at, P, Q, R, bq, au, br, bs int32
	var D, S, av, aw, bt, ax, ay, az, aA, aB, aC, E, aD, bu, bv, aE int32
	var aF, k, F, T, U, bw, aG, V, l, n, o, bx, by, bz, bA, G int32
	var bB, bC, bD, aH, bE, bF, H, bG, W, bH, bI, bJ, bK, bL, X, bM int32
	var bN, bO, d, Y, I, bP, bQ, bR, bS, bT, bU, bV, J, bW, Z, bX int32
	var aa, aI, aJ, aK, bY, bZ, aL, b0, b1, aM, b2, b3, b4, b5, b6, ab int32
	var b7, b8, b9, ca, cb, cc, ac, cd, ce, cf, aN, cg, aO, ch, ci, ad int32
	var cj, ae, ck, cl, cm, cn, co, af, cp, cq, cr, e, ag, ah, cs, ct int32
	var cu, cv, cw, cx, cy, K, cz, ai, cA, aj, aP, aQ, aR, cB, cC, aS int32
	var cD, cE, aT, cF, cG, cH, cI, cJ, ak, cK, cL, cM, cN, cO, cP, al int32
	var cQ, cR, cS, cT, cU, t, u, v, w, x, cV, cW, cX, cY, cZ, c0 int32
	var p, c1, c2, c3 int32
	y = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	f = l0
	g = l1
	q = l2
	am = y
	L = y
	N = y
l:
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	i = y
n:
	bc = m.G1
	if bc != 0 {
		goto o
	}
	z = base.B2i32(f <= 0)
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	A = z
	B = L
	r = N
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	O = f
t:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(i == an) != 0 {
		goto u
	}
	ao = A
v:
	c = O
	C = ao
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	j = c
	aq = C
	ar = B
	as = r
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	P = aq
	Q = ar
	R = as
A:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
C:
	bs = m.G1
	if bs == 0 {
		goto D
	}
	D = j
	S = P
	av = Q
	aw = R
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	az = av
	aA = aw
G:
	aB = D
	aC = S
	E = az
	aD = aA
H:
	bu = m.G1
	if bu != 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E<<2+g)))
	aE = E
	aF = bv
J:
	k = aE
	F = aC
	T = aD
	U = aF
K:
	bw = m.G1
	if bw != 0 {
		goto L
	}
	if F == 2 {
		V = k
		l = U
		n = T
		o = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k<<2+g))) = F
	aG = k + 1
M:
	V = k
	l = U
	n = T
	o = aG
h:
	bx = m.G1
	if bx == 0 {
		goto N
	}
	G = V
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	aH = G
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	H = aH
S:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	aO = H
U:
	ch = m.G1
	if ch == 0 {
		goto V
	}
	ad = aO
W:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto X
	}
Y:
	cU = m.G1
	if cU == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aZ
	g = a4
	q = a0
	am = a1
	L = a2
	N = a3
	goto l
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = x
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = w
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	m.StepsLeft = b
	return 0
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	i = bb
	goto n
o:
	z = am
	goto p
q:
	if z != 0 {
		j = f
		aq = z
		ar = L
		as = N
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(f<<2+g-4)))
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	bh = Fn4895(m, bg)
	a = m.M
	b = m.StepsLeft
	A = 2
	B = be
	r = base.B2i32(bh == 0)
	goto r
s:
	if r != 0 {
		c = f
		C = A
		goto w
	}
	O = f - 1
	goto t
u:
	m.StepsLeft = b - 1
	bk = Fn1634(m, B)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		t = O
		u = A
		v = B
		w = r
		x = 0
		goto a
	}
	ao = bk
	goto v
x:
	bn = base.B2i32(uint32(c) < 4)
	if uint32(c) < 4 {
		D = c
		S = C
		av = bn
		aw = r
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c<<2+g-4)))
	if bo&-3 != 0 {
		goto aa
	}
	ap = 0
ab:
	aB = c
	aC = C
	E = c - 2
	aD = ap
	goto H
aa:
	ap = 6
	goto ab
z:
	s = 0
	at = 2
	if s <= j {
		V = j
		l = at
		n = s
		o = s
		goto h
	}
	P = s
	Q = at
	R = s
	goto A
B:
	m.StepsLeft = b - 1
	Fn4903(m, j, 0, -1)
	a = m.M
	b = m.StepsLeft
	au = 1
	br = m.G1
	if br == au {
		t = j
		u = P
		v = Q
		w = R
		x = au
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ax = 0
	ay = 2
	if D != 3 {
		k = D
		F = S
		T = ax
		U = ay
		goto K
	}
	az = ay
	aA = ax
	goto G
I:
	aE = aB
	aF = E
	goto J
L:
	aG = F
	goto M
N:
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	bA = Fn4895(m, bz)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(bA != 0)
	goto O
P:
	m.StepsLeft = b - 1
	bC = Fn5036(m, o, g, G)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		t = G
		u = o
		v = l
		w = n
		x = 2
		goto a
	}
	aH = bC
	goto Q
R:
	bF = *(*int32)(unsafe.Add(a, _consts[54]))
	H = bF
	goto S
T:
	W = 0
	bH = m.G1
	if bH == 2 {
		goto ac
	}
	d = q
	Y = H
	I = l
ad:
	bP = m.G1
	if bP == 2 {
		goto ae
	}
	J = W
af:
	bW = m.G1
	if bW != 0 {
		goto ag
	}
	Z = base.B2i32(d == 0)
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	aJ = Z
	aK = W
aj:
	bY = m.G1
	if bY == 0 {
		goto ak
	}
al:
	bZ = m.G1
	aL = 0
	if base.B2i32(bZ == aL)|base.B2i32(J == aL) != 0 {
		goto am
	}
d:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(J == 1) != 0 {
		goto an
	}
ao:
	b3 = m.G1
	if b3 == 0 {
		goto ap
	}
b:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(J == 2) != 0 {
		goto aq
	}
ar:
	b6 = m.G1
	if b6 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cg = m.G1
	if cg == 1 {
		t = H
		u = o
		v = l
		w = n
		x = 3
		goto a
	}
	aO = aN
	goto U
ac:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d = bM
	Y = bN
	I = bO
	goto ad
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ab
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aN = 0
	goto i
ae:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	J = bV
	goto af
ag:
	Z = W
	goto ah
ai:
	if Z != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = aa & 31
	if aI == 27 {
		goto b
	}
	if aa&2048 != 0 {
		goto b
	}
	aJ = aa
	aK = base.B2i32(aI != 5)
	goto aj
ak:
	if aK != 0 {
		goto d
	}
	if aJ&49152 == 0 {
		goto d
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		ab = 0
		goto e
	}
	goto d
an:
	m.StepsLeft = b - 1
	Fn4817(m, d, Y, I)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b2 = m.G1
	if b2 == aM {
		ab = aM
		goto e
	}
	goto ao
ap:
	aN = I
	goto i
aq:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ab = 2
		goto e
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ci = *(*int32)(unsafe.Add(a, _consts[55]))
	ad = ci
	goto W
X:
	ae = 0
	ck = m.G1
	if ck == 2 {
		goto at
	}
	e = q
	ag = ad
	ah = n
au:
	cs = m.G1
	if cs == 2 {
		goto av
	}
	K = ae
aw:
	cz = m.G1
	if cz != 0 {
		goto ax
	}
	ai = base.B2i32(e == 0)
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	aQ = ai
	aR = ae
aA:
	cB = m.G1
	if cB == 0 {
		goto aB
	}
aC:
	cC = m.G1
	aS = 0
	if base.B2i32(cC == aS)|base.B2i32(K == aS) != 0 {
		goto aD
	}
f:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(K == 1) != 0 {
		goto aE
	}
aF:
	cG = m.G1
	if cG == 0 {
		goto j
	}
c:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(K == 2) != 0 {
		goto aG
	}
aH:
	cJ = m.G1
	if cJ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cT = m.G1
	if cT == 1 {
		t = ad
		u = o
		v = l
		w = n
		x = 4
		goto a
	}
	goto Y
at:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e = cp
	ag = cq
	ah = cr
	goto au
g:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ak
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	goto j
av:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	K = cy
	goto aw
ax:
	ai = ae
	goto ay
az:
	if ai != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = aj & 31
	if aP == 27 {
		goto c
	}
	if aj&2048 != 0 {
		goto c
	}
	aQ = aj
	aR = base.B2i32(aP != 5)
	goto aA
aB:
	if aR != 0 {
		goto f
	}
	if aQ&49152 == 0 {
		goto f
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4019(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ak = 0
		goto g
	}
	goto f
aE:
	m.StepsLeft = b - 1
	Fn4817(m, e, ag, ah)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cF = m.G1
	if cF == aT {
		ak = aT
		goto g
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ak = 2
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b
	return q
}
func Fn1133(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, K, a1, a2, a3 int32
	var L, cl, cm, cn, co, cp, cq, cr, d, cs, ct, aj, N, a4, ak, cu int32
	var cv, a5, a6, t, cw, cx, a7, cy, cz, cA, a8, al, u, c, am, cB int32
	var cC, v, cD, cE, a9, O, cF, cG, cH, cI, cJ, w, cK, cL, cM, cN int32
	var cO, an, P, ba, ao, bb, cP, cQ, cR, cS, cT, cU, cV, ap, cW, bc int32
	var aq, ar, as, cX, bd, cY, cZ, h, c0, be, c1, c2, bf, at, c3, bg int32
	var c4, c5, bh, bi, bj, c6, c7, c8, c9, da, db, x, dc, dd, de, bk int32
	var df, au, dg, i, dh, di, dj, av, dk, aw, ax, dl, dm, ay, dn, bl int32
	var Q, R, do, az, dp, bm, y, aA, S, z, dq, aB, dr, T, j, ds int32
	var dt, du, dv, dw, dx, dy, dz, A, dA, dB, dC, dD, dE, dF, dG, bn int32
	var dH, bo, U, dI, bp, bq, dJ, dK, br, dL, dM, dN, dO, dP, dQ, bs int32
	var dR, dS, dT, dU, dV, bt, bu, dW, B, dX, V, dY, W, dZ, d0, d1 int32
	var d2, d3, C, d4, d5, d6, d7, d8, aC, X, bv, aD, bw, d9, ea, eb int32
	var ec, ed, ee, ef, aE, eg, bx, aF, aG, aH, eh, by, ei, ej, k, ek int32
	var bz, el, em, bA, aI, en, bB, eo, ep, bC, bD, bE, eq, er, es, et int32
	var eu, ev, D, ew, ex, ey, bF, ez, aJ, eA, Y, Z, aa, eB, eC, ab int32
	var eD, ac, eE, eF, eG, eH, eI, E, eJ, eK, eL, eM, eN, aK, ad, bG int32
	var aL, bH, eO, eP, eQ, eR, eS, eT, eU, aM, eV, bI, aN, aO, aP, eW int32
	var bJ, eX, eY, l, eZ, bK, e0, e1, bL, aQ, e2, bM, e3, e4, bN, bO int32
	var bP, e5, e6, e7, e8, e9, fa, F, fb, fc, fd, bQ, fe, bR, e, G int32
	var ae, ff, fg, bS, bT, fh, H, fi, fj, fk, fl, fm, af, fn, fo, fp int32
	var fq, f, bU, bV, bW, fr, fs, ft, fu, fv, fw, fx, aR, fy, fz, aS int32
	var bX, bY, aT, bZ, g, aU, fA, b0, fB, b1, fC, b2, fD, fE, fF, b3 int32
	var fG, ag, I, ah, fH, b4, b5, fI, fJ, aV, fK, aW, b6, aX, fL, fM int32
	var aY, aZ, fN, a0, fO, fP, fQ, b7, b8, b9, ca, fR, fS, fT, fU, fV int32
	var fW, ai, fX, fY, fZ, f0, f1, f2, f3, f4, f5, n, o, p, q, f6 int32
	var f7, f8, f9, ga, gb, J, gc, gd, ge int32
	_, _ = fO, f3
	r = 0
	cb = m.G1
	if cb == 2 {
		goto q
	}
	K = l0
	a1 = r
	a2 = r
	a3 = r
	L = r
r:
	cl = m.G1
	if cl == 2 {
		goto s
	}
	d = r
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	u = a1
	c = a2
	am = a3
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	v = am
x:
	cD = m.G1
	if cD == 0 {
		goto y
	}
z:
	cE = m.G1
	a9 = 0
	if base.B2i32(cE == a9)|base.B2i32(d == a9) != 0 {
		goto A
	}
	au = u
B:
	dg = m.G1
	if dg == 0 {
		e = au
		G = v
		ae = L
		goto e
	}
	i = au
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	S = v
	z = L
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	T = S
	j = z
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	B = T
I:
	dX = m.G1
	if dX == 0 {
		goto J
	}
	V = i
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	aJ = V
M:
	eA = m.G1
	if eA == 0 {
		e = aJ
		G = B
		ae = j
		goto e
	}
	Y = aJ
	Z = B
	aa = j
f:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	ab = Y
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	bR = ab
Q:
	e = bR
	G = Z
	ae = aa
e:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto R
	}
	if e == 2 {
		goto b
	}
	bS = base.B2i32(K != 2)
S:
	if bS != 0 {
		goto T
	}
	bT = 1
U:
	if bT != 0 {
		goto V
	}
W:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
b:
	f5 = m.G1
	if f5 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
q:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = cg
	a1 = ck
	a2 = ch
	a3 = ci
	L = cj
	goto r
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = q
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 20
	m.StepsLeft = b
	return
s:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	d = cr
	goto t
u:
	ct = m.G0
	aj = ct - 48
	m.G0 = aj
	N = aj + 44
	a4 = 2
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	cu = *(*int32)(unsafe.Add(a, uint32(ak)))
	cv = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	a5 = cu + cv<<(uint(a4)%32)
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if uint32(a6) < uint32(a5) {
		goto aa
	}
ab:
	if N == 0 {
		a8 = a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	al = 2
ac:
	u = al
	c = aj
	am = base.B2i32(al == 2)
	goto v
g:
	al = a8
	goto ac
ad:
	if N != 0 {
		goto ae
	}
af:
	cz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	m.StepsLeft = b - 1
	cA = Fn2448(m, cz)
	a = m.M
	b = m.StepsLeft
	a8 = cA
	goto g
aa:
	t = a6
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t+16)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx&128 == 0 {
		goto ad
	}
	a7 = t + 28
	if uint32(a7) < uint32(a5) {
		t = a7
		goto ag
	}
	goto ab
ae:
	m.StepsLeft = b - 1
	cy = Fn5306(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	goto af
w:
	if am != 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = cC
	goto x
y:
	if v != 0 {
		i = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto z
A:
	O = 0
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	an = 16920826
	P = c
	ba = O
	ao = O
	bb = O
ai:
	cP = m.G1
	if cP == 2 {
		goto aj
	}
	ap = O
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	ar = ba
	as = bb
am:
	cX = m.G1
	bd = 0
	if base.B2i32(cX == bd)|base.B2i32(ap == bd) != 0 {
		goto an
	}
	h = ar
ao:
	c0 = m.G1
	if c0 == 0 {
		goto ap
	}
	at = ao
aq:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ap == 1) != 0 {
		goto ar
	}
as:
	c5 = m.G1
	if c5 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	df = m.G1
	if df == 1 {
		n = u
		o = v
		p = L
		q = 0
		goto a
	}
	au = bk
	goto B
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = cK
	P = cO
	ba = cL
	ao = cM
	bb = cN
	goto ai
i:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bj
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = as
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	bk = 0
	goto h
aj:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ap = cV
	goto ak
al:
	bc = m.G0
	aq = bc - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = P
	ar = bc
	as = aq
	goto am
an:
	m.StepsLeft = b - 1
	cY = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bh = ar
		bi = ao
		bj = 0
		goto i
	}
	h = cY
	goto ao
ap:
	be = h + 12
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if c1&32 != 0 {
		goto au
	}
	bf = be
av:
	at = bf
	goto aq
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c2
	goto av
ar:
	m.StepsLeft = b - 1
	Fn3923(m, h, at, an, P)
	a = m.M
	b = m.StepsLeft
	bg = 1
	c4 = m.G1
	if c4 == bg {
		bh = h
		bi = at
		bj = bg
		goto i
	}
	goto as
at:
	m.G0 = as + 16
	bk = h
	goto h
D:
	di = *(*int32)(unsafe.Add(a, _consts[5]))
	dj = *(*int32)(unsafe.Add(a, uint32(di+8)))
	av = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dk&2 == 0 {
		goto aw
	}
	bl = av
ax:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(bl-8)))
	if R == Q {
		y = Q
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	switch int32(uint32(do)>>12)&15 - 2 {
	case 0:
		goto ay
	default:
		y = Q
	case 4:
		goto az
	}
c:
	aA = y
aA:
	S = aA
	z = base.B2i32(aA == 0)
	goto E
aw:
	aw = av
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	if ax != 0 {
		goto aC
	}
aD:
	dm = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	ay = dm & -4
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dn&2 == 0 {
		aw = ay
		goto aB
	}
	bl = ay
	goto ax
aC:
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dl&61440 == 24576 {
		y = ax
		goto c
	}
	goto aD
ay:
	az = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if az == 0 {
		y = Q
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(az)))
	if dp&61440 == 24576 {
		goto aE
	}
	bm = 0
aF:
	y = bm
	goto c
az:
	aA = R
	goto aA
aE:
	bm = az
	goto aF
F:
	if z != 0 {
		Y = i
		Z = S
		aa = z
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if aB == 0 {
		Y = i
		Z = aB
		aa = z
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = aB
	j = dr
	goto G
H:
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	A = T
aH:
	dA = m.G1
	if dA == 2 {
		goto aI
	}
	bn = 0
aJ:
	dH = m.G1
	if dH == 0 {
		goto aK
	}
	U = A
aL:
	dI = m.G1
	bp = 0
	if base.B2i32(dI == bp)|base.B2i32(bn == bp) != 0 {
		goto aM
	}
	br = U
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = 1
	dW = m.G1
	if dW == bu {
		n = i
		o = T
		p = j
		q = bu
		goto a
	}
	B = bt
	goto I
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	A = dz
	goto aH
aP:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bq
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + bs
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = U
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bs
	bt = 0
	goto j
aI:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bn = dG
	goto aJ
aK:
	if 170 < uint32(A) {
		goto aQ
	}
	bo = A
aR:
	U = bo
	goto aL
aQ:
	bo = int32(uint32(A) >> 4)
	goto aR
aM:
	bq = 0
	m.StepsLeft = b - 1
	dJ = Fn4333(m, U, bq)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aP
	}
	br = dJ
	goto aN
aO:
	bt = br
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	V = c + 32
	goto K
L:
	W = 0
	dZ = m.G1
	if dZ == 2 {
		goto aS
	}
	aC = 16920786
	X = V
	bv = W
	aD = W
	bw = W
aT:
	d9 = m.G1
	if d9 == 2 {
		goto aU
	}
	aE = W
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	aG = bv
	aH = bw
aX:
	eh = m.G1
	by = 0
	if base.B2i32(eh == by)|base.B2i32(aE == by) != 0 {
		goto aY
	}
	k = aG
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	aI = aD
a1:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aE == 1) != 0 {
		goto a2
	}
a3:
	ep = m.G1
	if ep == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ez = m.G1
	if ez == 1 {
		n = V
		o = B
		p = j
		q = 2
		goto a
	}
	aJ = bF
	goto M
aS:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 20
	d3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(C)))
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aC = d4
	X = d8
	bv = d5
	aD = d6
	bw = d7
	goto aT
l:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bE
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aH
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bF = 0
	goto k
aU:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aE = ef
	goto aV
aW:
	bx = m.G0
	aF = bx - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = X
	aG = bx
	aH = aF
	goto aX
aY:
	m.StepsLeft = b - 1
	ei = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bC = aG
		bD = aD
		bE = 0
		goto l
	}
	k = ei
	goto aZ
a0:
	bz = k + 12
	el = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if el&32 != 0 {
		goto a5
	}
	bA = bz
a6:
	aI = bA
	goto a1
a5:
	em = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = em
	goto a6
a2:
	m.StepsLeft = b - 1
	Fn3923(m, k, aI, aC, X)
	a = m.M
	b = m.StepsLeft
	bB = 1
	eo = m.G1
	if eo == bB {
		bC = k
		bD = aI
		bE = bB
		goto l
	}
	goto a3
a4:
	m.G0 = aH + 16
	bF = k
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eC
	ab = c + 16
	goto O
P:
	ac = 0
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aK = 16920776
	ad = ab
	bG = ac
	aL = ac
	bH = ac
a8:
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	aM = ac
ba:
	eV = m.G1
	if eV == 0 {
		goto bb
	}
	aO = bG
	aP = bH
bc:
	eW = m.G1
	bJ = 0
	if base.B2i32(eW == bJ)|base.B2i32(aM == bJ) != 0 {
		goto bd
	}
	l = aO
be:
	eZ = m.G1
	if eZ == 0 {
		goto bf
	}
	aQ = aL
bg:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aM == 1) != 0 {
		goto bh
	}
bi:
	e4 = m.G1
	if e4 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fe = m.G1
	if fe == 1 {
		n = ab
		o = Z
		p = aa
		q = 3
		goto a
	}
	bR = bQ
	goto Q
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	eK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aK = eJ
	ad = eN
	bG = eK
	aL = eL
	bH = eM
	goto a8
n:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bP
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aP
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 20
	bQ = 0
	goto m
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aM = eU
	goto ba
bb:
	bI = m.G0
	aN = bI - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ad
	aO = bI
	aP = aN
	goto bc
bd:
	m.StepsLeft = b - 1
	eX = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		bN = aO
		bO = aL
		bP = 0
		goto n
	}
	l = eX
	goto be
bf:
	bK = l + 12
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if e0&32 != 0 {
		goto bk
	}
	bL = bK
bl:
	aQ = bL
	goto bg
bk:
	e1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = e1
	goto bl
bh:
	m.StepsLeft = b - 1
	Fn3923(m, l, aQ, aK, ad)
	a = m.M
	b = m.StepsLeft
	bM = 1
	e3 = m.G1
	if e3 == bM {
		bN = l
		bO = aQ
		bP = bM
		goto n
	}
	goto bi
bj:
	m.G0 = aP + 16
	bQ = l
	goto m
R:
	bS = G
	goto S
T:
	bT = ff
	goto U
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 4) != 0 {
		goto bm
	}
bn:
	f1 = m.G1
	if f1 == 0 {
		goto b
	}
	goto W
bm:
	H = 0
	fi = m.G1
	if fi == 2 {
		goto bo
	}
	f = e
	bU = H
	bV = H
	bW = H
bp:
	fr = m.G1
	if fr == 2 {
		goto bq
	}
	aR = H
br:
	fy = m.G1
	if fy == 0 {
		goto bs
	}
	aT = bU
	bZ = H
	g = bV
	aU = bW
bt:
	fA = m.G1
	if fA == 0 {
		goto bu
	}
	ag = f
	I = aT
	ah = aU
bv:
	fH = m.G1
	b4 = 0
	if base.B2i32(fH == b4)|base.B2i32(aR == b4) != 0 {
		goto bw
	}
	aV = ag
bx:
	fK = m.G1
	if fK == 0 {
		goto by
	}
	aW = aV
	b6 = I
	aX = ah
bz:
	fL = m.G1
	if fL == 0 {
		goto bA
	}
	aY = aW
	aZ = b6
bB:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aR == 1) != 0 {
		goto bC
	}
d:
	fQ = m.G1
	if fQ == 0 {
		goto bD
	}
o:
	f0 = m.G1
	if f0 == 1 {
		n = e
		o = G
		p = ae
		q = 4
		goto a
	}
	goto bn
bo:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 16
	fm = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(af)))
	fo = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	f = fn
	bU = fq
	bV = fo
	bW = fp
	goto bp
p:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = ca
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b8
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	goto o
bq:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aR = fx
	goto br
bs:
	fz = m.G0
	aS = fz - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = f
	m.StepsLeft = b - 1
	bX = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[56]))
	aT = bY
	bZ = base.B2i32(bX == bY)
	g = aS
	aU = bX
	goto bt
bu:
	if bZ == 0 {
		goto bE
	}
bF:
	b2 = f + 12
	fD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fE&32 != 0 {
		goto bG
	}
	b3 = b2
bH:
	fG = *(*int32)(unsafe.Add(a, _consts[57]))
	ag = fG
	I = fD
	ah = b3
	goto bv
bE:
	b0 = 8
	fB = *(*int32)(unsafe.Add(a, uint32(aT+b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(fB+b0)))
	fC = base.B2i32(0 <= b1)
	if 0 <= b1 {
		aW = f
		b6 = fC
		aX = aU
		goto bz
	}
	goto bF
bG:
	fF = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fF
	goto bH
bw:
	b5 = 1
	m.StepsLeft = b - 1
	fI = Fn6017(m, ah, b5, I, ag)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == b5 {
		b7 = ag
		b8 = I
		b9 = ah
		ca = 0
		goto p
	}
	aV = fI
	goto bx
by:
	if uint32(I) <= uint32(aV) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 8
	goto d
bA:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aW
	fM = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = fM
	aZ = g + 12
	goto bB
bC:
	a0 = 1
	m.StepsLeft = b - 1
	fO = Fn5004(m, aX, aY, a0, aZ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == a0 {
		b7 = aY
		b8 = aZ
		b9 = aX
		ca = a0
		goto p
	}
	goto d
bD:
	m.G0 = g + 16
	goto o
X:
	m.StepsLeft = b - 1
	f3 = Fn4082(m, K, e)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		n = e
		o = G
		p = ae
		q = 5
		goto a
	}
	goto b
Y:
	m.G0 = c + 48
	goto Z
}
func Fn1285(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aN, aO, aP, aQ, aR, q, aS, aT, aU, aV, c, ab, ac, C, aW int32
	var aX, aY, aZ, a0, a1, a2, g, a3, a4, ad, u, d, a5, ae, af, ag int32
	var D, a6, ah, E, a7, a8, a9, ba, bb, bc, bd, h, be, bf, bg, bh int32
	var bi, bj, bk, F, bl, G, bm, H, ai, aj, ak, bn, bo, al, bp, bq int32
	var br, am, bs, bt, an, bu, bv, bw, bx, by, ao, bz, bA, bB, bC, bD int32
	var ap, bE, I, bF, bG, e, bH, aq, bI, bJ, bK, bL, bM, bN, bO, v int32
	var bP, bQ, bR, bS, bT, bU, bV, w, bW, ar, bX, as, bY, bZ, x, b0 int32
	var at, au, b1, b2, J, b3, av, b4, b5, b6, K, b7, b8, b9, L, N int32
	var ca, cb, cc, cd, ce, aw, cf, cg, ch, ci, cj, ax, ck, cl, cm, cn int32
	var ay, az, co, cp, cq, aA, aB, cr, cs, y, ct, cu, cv, z, cw, aC int32
	var o, r, cx, aD, cy, cz, p, cA, aE, O, aF, P, cB, cC, Q, R int32
	var cD, aG, S, cE, cF, cG, T, U, cH, cI, cJ, cK, cL, cM, V, cN int32
	var cO, cP, A, W, X, cQ, cR, cS, cT, cU, cV, cW, Y, cX, aH, cY int32
	var cZ, Z, c0, aI, c1, c2, aJ, aK, c3, c4, c5, c6, c7, c8, aa, c9 int32
	var da, db, dc, dd, i, j, k, l, de, df, dg, dh, di, dj, s, dk int32
	var dl, dm int32
	var dn, f, do, dp, aL, B, aM, n int64
	t = 0
	aN = m.G1
	if aN == 2 {
		goto k
	}
	c = l0
	ab = t
	ac = t
	C = t
	f = 0
l:
	aW = m.G1
	if aW == 2 {
		goto m
	}
	g = t
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	u = ab
	d = ac
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	D = u
r:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(g == ah) != 0 {
		goto s
	}
	I = D
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	e = I
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto y
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	ay = base.B2i32(cn&2 == 0)
z:
	if ay != 0 {
		goto A
	}
	az = 1
B:
	if az != 0 {
		goto C
	}
	aB = c
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	y = aB
F:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	z = y
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	o = z
	r = e
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	p = o
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	P = r
M:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aL = f
O:
	Q = p
	R = P
	B = aL
f:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aG = Q
	S = R
	aM = B
Q:
	cE = m.G1
	if cE == 0 {
		goto R
	}
	T = aG
	U = d
S:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
U:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dn = *(*int64)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aS
	ab = aV
	ac = aT
	C = aU
	f = dn
	goto l
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = l
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
m:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = a2
	goto n
o:
	a4 = m.G0
	ad = a4 - 144
	m.G0 = ad
	u = base.B2i32(c == 0)
	d = ad
	goto p
q:
	if u != 0 {
		o = c
		r = u
		goto c
	}
	ae = c & 3
	if ae != 0 {
		o = c
		r = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(af&31 != 11)
	if af&31 != 11 {
		o = c
		r = ag
		goto c
	}
	D = ag
	goto r
s:
	E = 0
	a7 = m.G1
	if a7 == 2 {
		goto W
	}
	h = c
X:
	be = m.G1
	if be == 2 {
		goto Y
	}
	F = E
Z:
	bl = m.G1
	if bl != 0 {
		goto aa
	}
	G = base.B2i32(h == 0)
ab:
	bm = m.G1
	if bm == 0 {
		goto ac
	}
	aj = G
	ak = E
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
af:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(F == al) != 0 {
		goto ag
	}
d:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(F == 1) != 0 {
		goto ai
	}
aj:
	bt = m.G1
	if bt == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = m.G1
	if bE == 1 {
		i = c
		j = D
		k = d
		n = f
		l = 0
		goto a
	}
	I = ap
	goto t
W:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = bd
	goto X
h:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ao
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = h
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + ao
	ap = 0
	goto g
Y:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	F = bk
	goto Z
aa:
	G = E
	goto ab
ac:
	if G != 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = H & 31
	if ai == 27 {
		goto b
	}
	if H&2048 != 0 {
		goto b
	}
	aj = H
	ak = base.B2i32(ai != 5)
	goto ad
ae:
	if ak != 0 {
		goto d
	}
	if aj&49152 == 0 {
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = 0
		goto h
	}
	goto d
ah:
	ap = h
	goto g
ai:
	m.StepsLeft = b - 1
	Fn1119(m, h)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		an = am
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bG = *(*int32)(unsafe.Add(a, uint32(I+8)))
	e = bG
	goto v
w:
	aq = 0
	bI = m.G1
	if bI == 2 {
		goto al
	}
	v = e
am:
	bP = m.G1
	if bP == 2 {
		goto an
	}
	w = aq
ao:
	bW = m.G1
	if bW != 0 {
		goto ap
	}
	ar = base.B2i32(v == 0)
aq:
	bX = m.G1
	if bX == 0 {
		goto ar
	}
	x = v
as:
	b0 = m.G1
	at = 0
	if base.B2i32(b0 == at)|base.B2i32(w == at) != 0 {
		goto at
	}
au:
	b2 = m.G1
	if b2 == 0 {
		goto av
	}
	J = x
aw:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(w == 1) != 0 {
		goto ax
	}
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	K = J
aA:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(w == 2) != 0 {
		goto aB
	}
aC:
	b9 = m.G1
	if b9 == 0 {
		goto aD
	}
i:
	ax = 1
	ck = m.G1
	if ck == ax {
		i = c
		j = e
		k = d
		n = f
		l = ax
		goto a
	}
	goto x
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	v = bO
	goto am
e:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = N
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aw
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aw
	goto i
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	w = bV
	goto ao
ap:
	ar = aq
	goto aq
ar:
	if ar != 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[59]))
		x = bZ
		goto as
	}
	as = *(*int32)(unsafe.Add(a, uint32(v+8)))
	bY = base.B2i32(as < 0)
	if as < 0 {
		J = bY
		goto aw
	}
	goto i
at:
	au = 0
	m.StepsLeft = b - 1
	Fn1016(m, x, 16822976, au)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		L = x
		N = au
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	av = 1
	b4 = m.G1
	if b4 == av {
		L = J
		N = av
		goto e
	}
	goto ay
az:
	b6 = *(*int32)(unsafe.Add(a, _consts[59]))
	K = b6
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1016(m, K, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		L = K
		N = 2
		goto e
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ay = C
	goto z
A:
	az = cl
	goto B
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto aE
	}
	aA = c
aF:
	aB = aA
	goto D
aE:
	m.StepsLeft = b - 1
	cp = Fn1902(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = c
		j = e
		k = d
		n = f
		l = 2
		goto a
	}
	aA = cp
	goto aF
E:
	cs = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = cs
	goto F
G:
	m.StepsLeft = b - 1
	cu = Fn5893(m, y, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = y
		j = e
		k = d
		n = f
		l = 3
		goto a
	}
	z = cu
	goto H
I:
	aC = base.B2i32(z == -1)
	if z == -1 {
		aG = aC
		S = e
		aM = f
		goto Q
	}
	do = *(*int64)(unsafe.Add(a, uint32(d)+48))
	Q = aC
	R = e
	B = do
	goto f
J:
	aD = 0
	m.StepsLeft = b - 1
	cy = Fn5050(m, o, 3025, aD, aD)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = o
		j = r
		k = d
		n = f
		l = 4
		goto a
	}
	p = cy
	goto K
L:
	aE = 0
	O = base.B2i32(p&1 == aE)
	if O != aE {
		P = O
		goto M
	}
	aF = p >> 1
	Q = aF
	R = O
	B = base.I64_extend_i32_s(aF)
	goto f
N:
	m.StepsLeft = b - 1
	dp = Fn2681(m, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = p
		j = P
		k = d
		n = f
		l = 5
		goto a
	}
	aL = dp
	goto O
P:
	m.G0 = d + 144
	m.StepsLeft = b
	return B
R:
	cF = *(*int32)(unsafe.Add(a, uint32(S+24)))
	cG = *(*int32)(unsafe.Add(a, _consts[58]))
	T = cG
	U = cF
	goto S
T:
	cI = m.G1
	if cI == 2 {
		goto aG
	}
	A = 16833991
	W = T
	X = U
aH:
	cQ = m.G1
	if cQ == 2 {
		goto aI
	}
	Y = 0
aJ:
	cX = m.G1
	aH = 0
	if base.B2i32(cX == aH)|base.B2i32(Y == aH) != 0 {
		goto aK
	}
	Z = A
aL:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(Y == 1) != 0 {
		goto aM
	}
aN:
	c2 = m.G1
	if c2 == 0 {
		goto aO
	}
aP:
	dc = m.G1
	if dc == 1 {
		i = T
		j = S
		k = U
		n = aM
		l = 6
		goto a
	}
	goto U
aG:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	cO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	A = cN
	W = cO
	X = cP
	goto aH
j:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aK
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	goto aP
aI:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Y = cW
	goto aJ
aK:
	m.StepsLeft = b - 1
	cY = Fn1115(m, A, W, X)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aJ = A
		aK = 0
		goto j
	}
	Z = cY
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1138(m, Z)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c1 = m.G1
	if c1 == aI {
		aJ = Z
		aK = aI
		goto j
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aH, aI, aJ, aK, aL, s, aM, aN, aO, aP, n, o, Z, aa, aQ int32
	var aR, aS, aT, aU, aV, aW, f, aX, aY, ab, c, t, aZ, ac, a0, ad int32
	var E, F, d, e, a1, ae, a2, a3, u, a4, af, G, a5, ag, a6, a7 int32
	var p, a8, v, a9, H, ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj int32
	var w, I, J, K, L, bk, bl, bm, bn, bo, bp, bq, br, ah, ai, bs int32
	var bt, aj, bu, bv, bw, bx, by, bz, bA, r, bB, bC, bD, ak, al, bE int32
	var N, bF, x, bG, O, bH, bI, bJ, bK, bL, am, bM, bN, y, an, bO int32
	var bP, bQ, bR, bS, bT, bU, ao, bV, ap, g, aq, bW, bX, bY, ar, bZ int32
	var b0, P, b1, as, b2, b3, b4, b5, b6, b7, b8, at, b9, ca, cb, au int32
	var cc, av, cd, ce, aw, Q, z, cf, cg, ch, R, ci, S, cj, l, T int32
	var ck, ax, cl, cm, cn, co, cp, ay, cq, cr, A, az, cs, B, ct, cu int32
	var cv, cw, cx, cy, cz, cA, aA, cB, cC, U, cD, aB, cE, cF, V, cG int32
	var cH, cI, cJ, cK, cL, aC, cM, cN, cO, aD, cP, C, cQ, cR, cS, W int32
	var cT, X, aE, aF, cU, aG, cV, cW, h, i, j, k, cX, cY, cZ, c0 int32
	var c1, c2, D, c3, c4, c5 int32
	Y = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	n = l0
	o = l1
	Z = l2
	aa = Y
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	f = Y
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	c = Z
	t = aa
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	F = n
	d = o
	e = t
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	u = F
q:
	a4 = m.G1
	if u != 0 {
		goto r
	}
	af = 1
s:
	if af != 0 {
		goto t
	}
	v = u
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	N = v
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	x = N
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	av = x
A:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	aw = d
C:
	Q = av
	z = aw
D:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	R = Q
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	l = R
	T = z
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	C = T
J:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	W = l
L:
	cT = m.G1
	if cT == 0 {
		goto M
	}
	X = W
	aE = C
	aF = e
N:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n = aM
	o = aP
	Z = aN
	aa = aO
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = k
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	m.StepsLeft = b
	return 0
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	f = aW
	goto k
l:
	aY = m.G0
	ab = aY - 16
	m.G0 = ab
	c = ab
	t = base.B2i32(uint32(n-3) <= 4294967293)
	goto m
n:
	if t != 0 {
		X = n
		aE = o
		aF = t
		goto N
	}
	ac = 2
	if uint32(ac) <= uint32(n) {
		goto R
	}
	ad = ac
S:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = base.B2i32(E == 0)
	d = E
	e = ad
	goto o
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ad = a0
	goto S
p:
	if F != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = base.B2i32(ae&31 == 5)
	if ae&31 == 5 {
		Q = a2
		z = d
		goto D
	}
b:
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	u = a3
	goto q
r:
	af = a4
	goto s
t:
	G = u
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	ag = 0
	if base.B2i32(a5 == ag)|base.B2i32(f == ag) != 0 {
		goto U
	}
	p = G
V:
	a8 = m.G1
	if a8 == 0 {
		goto W
	}
X:
	v = p
	goto u
U:
	m.StepsLeft = b - 1
	a6 = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		h = G
		i = d
		j = e
		k = 0
		goto a
	}
	p = a6
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[60])) = p
	if p == 0 {
		G = p
		goto T
	}
	goto X
v:
	H = 0
	ba = m.G1
	if ba == 2 {
		goto Y
	}
	w = d
	I = v
	J = H
	K = H
	L = d
Z:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto aa
	}
	ah = H
ab:
	if base.B2i32(bk == 0)|base.B2i32(ah == 0) != 0 {
		goto ac
	}
	aj = w
ad:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bE = m.G1
	if bE == al {
		h = v
		i = d
		j = e
		k = al
		goto a
	}
	N = ak
	goto w
Y:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	w = bf
	I = bg
	J = bh
	K = bi
	L = bj
	goto Z
af:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	ak = 0
	goto c
aa:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ah = br
	goto ab
ac:
	ai = 0
	m.StepsLeft = b - 1
	bs = Fn4928(m, w, I, J, K, L, ai)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto af
	}
	aj = bs
	goto ad
ae:
	ak = aj
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	x = c + 12
	goto y
z:
	O = 0
	bH = m.G1
	if bH == 2 {
		goto ag
	}
	y = x
	an = O
ah:
	bO = m.G1
	if bO == 2 {
		goto ai
	}
	ao = O
aj:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	g = an
	aq = O
al:
	bW = m.G1
	if bW == 0 {
		goto am
	}
an:
	bY = m.G1
	ar = 0
	if base.B2i32(bY == ar)|base.B2i32(ao == ar) != 0 {
		goto ao
	}
	P = g
ap:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
ar:
	as = P
as:
	b2 = m.G1
	if b2 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		h = x
		i = d
		j = e
		k = 2
		goto a
	}
	av = au
	goto A
ag:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	bN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	y = bM
	an = bN
	goto ah
au:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = g
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	au = 0
	goto d
ai:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ao = bU
	goto aj
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	g = ap
	aq = base.B2i32(ap == 0)
	goto al
am:
	if aq != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if bX&31 == 5 {
		as = g
		goto as
	}
e:
	goto an
ao:
	m.StepsLeft = b - 1
	bZ = Fn2845(m, g, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto au
	}
	P = bZ
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	goto ar
at:
	au = as
	goto d
B:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = ce
	goto C
E:
	m.StepsLeft = b - 1
	cg = Fn1278(m, z)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = Q
		i = z
		j = e
		k = 3
		goto a
	}
	R = cg
	goto F
G:
	S = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = cj
	T = S
	goto H
I:
	ax = 0
	cl = m.G1
	if cl == 2 {
		goto av
	}
	A = l
	az = ax
aw:
	cs = m.G1
	if cs != 0 {
		goto ax
	}
	B = 0
ay:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto az
	}
	aA = ax
aA:
	if base.B2i32(ct == 0)|base.B2i32(aA == 0) != 0 {
		goto aB
	}
	U = A
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		h = l
		i = T
		j = e
		k = 4
		goto a
	}
	C = aD
	goto J
aE:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = A
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = B
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aD = 0
	goto f
av:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(ay)))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A = cq
	az = cr
	goto aw
ax:
	B = az
	goto ay
az:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aA = cA
	goto aA
aB:
	m.StepsLeft = b - 1
	cB = Fn604(m, A)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aE
	}
	U = cB
	goto aC
aD:
	if U < 0 {
		V = B
		goto g
	}
	aB = U & 16777215
	cE = *(*int32)(unsafe.Add(a, _consts[10]))
	if cE <= aB {
		V = B
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aB*12)+uint32(_consts[11])))
	V = cF
g:
	aD = V
	goto f
K:
	m.StepsLeft = b - 1
	cR = Fn1295(m, e, l, C, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		h = l
		i = C
		j = e
		k = 5
		goto a
	}
	W = cR
	goto L
M:
	m.G0 = c + 16
	m.StepsLeft = b
	return W
O:
	aG = 1
	m.StepsLeft = b - 1
	Fn4903(m, X, aG, 2)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aG {
		h = X
		i = aE
		j = aF
		k = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aI, aJ, aK, aL, aM, s, aN, aO, aP, aQ, n, o, Z, aa, aR int32
	var aS, aT, aU, aV, aW, aX, f, aY, aZ, ab, c, t, a0, ac, a1, ad int32
	var E, F, d, e, a2, ae, a3, a4, u, a5, af, G, a6, ag, a7, a8 int32
	var p, a9, v, ba, H, bb, bc, bd, be, bf, q, bg, bh, bi, bj, bk int32
	var w, I, J, K, L, bl, bm, bn, bo, bp, bq, br, bs, ah, ai, bt int32
	var bu, aj, bv, bw, bx, by, bz, bA, bB, r, bC, bD, bE, ak, al, bF int32
	var N, bG, x, bH, O, bI, bJ, bK, bL, bM, am, bN, bO, y, an, bP int32
	var bQ, bR, bS, bT, bU, bV, ao, bW, ap, g, aq, bX, bY, bZ, ar, b0 int32
	var b1, P, b2, as, b3, b4, b5, b6, b7, b8, b9, at, ca, cb, cc, au int32
	var cd, av, ce, cf, aw, Q, z, cg, ch, ci, R, cj, S, ck, l, T int32
	var cl, ax, cm, cn, co, cp, cq, ay, cr, cs, A, az, ct, B, cu, cv int32
	var cw, cx, cy, cz, cA, cB, aA, cC, cD, U, cE, aB, cF, cG, V, cH int32
	var cI, cJ, cK, cL, cM, aC, cN, cO, cP, aD, cQ, C, cR, aE, cS, cT int32
	var W, cU, X, aF, aG, cV, aH, cW, cX, h, i, j, k, cY, cZ, c0 int32
	var c1, c2, c3, D, c4, c5, c6 int32
	Y = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	n = l0
	o = l1
	Z = l2
	aa = Y
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	f = Y
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	c = Z
	t = aa
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	F = n
	d = o
	e = t
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	u = F
q:
	a5 = m.G1
	if u != 0 {
		goto r
	}
	af = 1
s:
	if af != 0 {
		goto t
	}
	v = u
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	N = v
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	x = N
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	av = x
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	aw = d
C:
	Q = av
	z = aw
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	R = Q
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	l = R
	T = z
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	C = T
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	W = l
L:
	cU = m.G1
	if cU == 0 {
		goto M
	}
	X = W
	aF = C
	aG = e
N:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n = aN
	o = aQ
	Z = aO
	aa = aP
	goto i
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = k
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
	goto k
l:
	aZ = m.G0
	ab = aZ - 16
	m.G0 = ab
	c = ab
	t = base.B2i32(uint32(n-3) <= 4294967293)
	goto m
n:
	if t != 0 {
		X = n
		aF = o
		aG = t
		goto N
	}
	ac = 2
	if uint32(ac) <= uint32(n) {
		goto R
	}
	ad = ac
S:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = base.B2i32(E == 0)
	d = E
	e = ad
	goto o
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ad = a1
	goto S
p:
	if F != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = base.B2i32(ae&31 == 5)
	if ae&31 == 5 {
		Q = a3
		z = d
		goto D
	}
b:
	a4 = *(*int32)(unsafe.Add(a, _consts[60]))
	u = a4
	goto q
r:
	af = a5
	goto s
t:
	G = u
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(f == ag) != 0 {
		goto U
	}
	p = G
V:
	a9 = m.G1
	if a9 == 0 {
		goto W
	}
X:
	v = p
	goto u
U:
	m.StepsLeft = b - 1
	a7 = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = G
		i = d
		j = e
		k = 0
		goto a
	}
	p = a7
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[60])) = p
	if p == 0 {
		G = p
		goto T
	}
	goto X
v:
	H = 0
	bb = m.G1
	if bb == 2 {
		goto Y
	}
	w = d
	I = v
	J = H
	K = H
	L = d
Z:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto aa
	}
	ah = H
ab:
	if base.B2i32(bl == 0)|base.B2i32(ah == 0) != 0 {
		goto ac
	}
	aj = w
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bF = m.G1
	if bF == al {
		h = v
		i = d
		j = e
		k = al
		goto a
	}
	N = ak
	goto w
Y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	w = bg
	I = bh
	J = bi
	K = bj
	L = bk
	goto Z
af:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ai
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	ak = 0
	goto c
aa:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ah = bs
	goto ab
ac:
	ai = 0
	m.StepsLeft = b - 1
	bt = Fn4928(m, w, I, J, K, L, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto af
	}
	aj = bt
	goto ad
ae:
	ak = aj
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	x = c + 12
	goto y
z:
	O = 0
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	y = x
	an = O
ah:
	bP = m.G1
	if bP == 2 {
		goto ai
	}
	ao = O
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	g = an
	aq = O
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
an:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(ao == ar) != 0 {
		goto ao
	}
	P = g
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
ar:
	as = P
as:
	b3 = m.G1
	if b3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		h = x
		i = d
		j = e
		k = 2
		goto a
	}
	av = au
	goto A
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(am)))
	bO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	y = bN
	an = bO
	goto ah
au:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = g
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	au = 0
	goto d
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ao = bV
	goto aj
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	g = ap
	aq = base.B2i32(ap == 0)
	goto al
am:
	if aq != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if bY&31 == 5 {
		as = g
		goto as
	}
e:
	goto an
ao:
	m.StepsLeft = b - 1
	b0 = Fn2845(m, g, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto au
	}
	P = b0
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	goto ar
at:
	au = as
	goto d
B:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = cf
	goto C
E:
	m.StepsLeft = b - 1
	ch = Fn1278(m, z)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = Q
		i = z
		j = e
		k = 3
		goto a
	}
	R = ch
	goto F
G:
	S = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = ck
	T = S
	goto H
I:
	ax = 0
	cm = m.G1
	if cm == 2 {
		goto av
	}
	A = l
	az = ax
aw:
	ct = m.G1
	if ct != 0 {
		goto ax
	}
	B = 0
ay:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto az
	}
	aA = ax
aA:
	if base.B2i32(cu == 0)|base.B2i32(aA == 0) != 0 {
		goto aB
	}
	U = A
aC:
	cE = m.G1
	if cE == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		h = l
		i = T
		j = e
		k = 4
		goto a
	}
	C = aD
	goto J
aE:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = A
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = B
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aD = 0
	goto f
av:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)))
	cs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A = cr
	az = cs
	goto aw
ax:
	B = az
	goto ay
az:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aA = cB
	goto aA
aB:
	m.StepsLeft = b - 1
	cC = Fn604(m, A)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aE
	}
	U = cC
	goto aC
aD:
	if U < 0 {
		V = B
		goto g
	}
	aB = U & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[10]))
	if cF <= aB {
		V = B
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aB*12)+uint32(_consts[11])))
	V = cG
g:
	aD = V
	goto f
K:
	aE = 1
	m.StepsLeft = b - 1
	cS = Fn1296(m, e, l, C, aE)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == aE {
		h = l
		i = C
		j = e
		k = 5
		goto a
	}
	W = cS
	goto L
M:
	m.G0 = c + 16
	m.StepsLeft = b
	return W
O:
	aH = 1
	m.StepsLeft = b - 1
	Fn4903(m, X, aH, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aH {
		h = X
		i = aF
		j = aG
		k = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, av, aw, ax, ay, az, Q, aA, aB, k, R, aC, aD, aE, aF, aG int32
	var aH, aI, S, aJ, aK, aL, l, B, aM, T, aN, aO, aP, aQ, aR, d int32
	var aS, aT, aU, aV, aW, e, U, V, n, C, aX, aY, aZ, a0, a1, a2 int32
	var a3, o, a4, a5, W, p, f, a6, g, a7, X, Y, a8, a9, D, ba int32
	var q, Z, bb, bc, r, s, bd, aa, be, bf, bg, bh, bi, h, bj, bk int32
	var bl, bm, bn, t, u, v, E, ab, bo, bp, bq, br, bs, bt, bu, F int32
	var bv, bw, G, w, x, bx, y, by, ac, ad, bz, bA, H, bB, I, bC int32
	var bD, ae, bE, af, ag, bF, ah, ai, bG, bH, bI, bJ, bK, bL, i, bM int32
	var bN, bO, aj, ak, bP, al, z, am, an, bQ, ao, J, K, bR, bS, A int32
	var bT, ap, bU, bV, aq, ar, bW, L, N, O, P, bX, bY, bZ, b0, b1 int32
	var b2, j, b3, b4, b5, as, b6, at, b7, b8, b9, ca, cb, cc, cd, au int32
	var ce, cf, cg int32
	c = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	k = l0
	R = c
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	S = c
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	l = k
	B = R
j:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(S == T) != 0 {
		goto k
	}
	at = l
l:
	b7 = m.G1
	if b7 == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k = aA
	R = aB
	goto f
n:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(au))) = l
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	m.StepsLeft = b
	return 0
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	S = aI
	goto h
i:
	aK = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	l = aL
	B = aK
	goto j
k:
	aN = m.G1
	if aN == 2 {
		goto o
	}
	e = B
	U = c
	V = c
	n = c
	C = l
p:
	aX = m.G1
	if aX == 2 {
		goto q
	}
	o = c
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	p = U
	f = V
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	g = p
v:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(o == X) != 0 {
		goto w
	}
	D = e
x:
	ba = m.G1
	if ba == 0 {
		z = D
		am = g
		an = n
		goto y
	}
	q = D
	Z = g
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	r = Z
	s = n
B:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	al = q
D:
	z = al
	am = r
	an = s
y:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	J = am
	K = an
F:
	bR = m.G1
	if bR == 0 {
		goto G
	}
	A = J
H:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	aq = A
J:
	ar = aq
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		goto n
	}
	at = as
	goto l
o:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aS
	U = aT
	V = aU
	n = aV
	C = aW
	goto p
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	as = 0
	goto b
q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	o = a3
	goto r
s:
	a5 = m.G0
	W = a5 - 16
	m.G0 = W
	p = 0
	f = W
	goto t
u:
	if p != 0 {
		q = e
		Z = p
		goto z
	}
	g = f + 12
	goto v
w:
	Y = 1
	m.StepsLeft = b - 1
	a8 = Fn5921(m, e, g, 17882164, 17882168, Y)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == Y {
		L = e
		N = g
		O = n
		P = 0
		goto a
	}
	D = a8
	goto x
A:
	bc = *(*int32)(unsafe.Add(a, _consts[61]))
	r = f + 12
	s = bc
	goto B
C:
	aa = 0
	be = m.G1
	if be == 2 {
		goto M
	}
	t = q
	u = r
	v = 17882164
	E = s
	ab = aa
N:
	bo = m.G1
	if bo == 2 {
		goto O
	}
	F = aa
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
	w = E
	x = ab
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	y = w
T:
	by = m.G1
	ac = 0
	if base.B2i32(by == ac)|base.B2i32(F == ac) != 0 {
		goto U
	}
	H = y
V:
	bB = m.G1
	if bB == 0 {
		ag = H
		goto W
	}
	I = H
X:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(F == 1) != 0 {
		goto Y
	}
	af = I
Z:
	ag = af
W:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bP = m.G1
	if bP == ak {
		L = q
		N = r
		O = s
		P = ak
		goto a
	}
	al = aj
	goto D
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = bj
	u = bn
	v = bk
	E = bl
	ab = bm
	goto N
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ai
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	aj = 0
	goto c
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	goto P
Q:
	bw = m.G0
	G = bw - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	w = 0
	x = G
	goto R
S:
	if w != 0 {
		I = w
		goto X
	}
	y = x + 12
	goto T
U:
	ad = 0
	m.StepsLeft = b - 1
	bz = Fn5921(m, t, u, v, y, ad)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ah = y
		ai = ad
		goto d
	}
	H = bz
	goto V
Y:
	m.StepsLeft = b - 1
	bD = Fn5937(m, t, u, v)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bE = m.G1
	if bE == ae {
		ah = I
		ai = ae
		goto d
	}
	af = bD
	goto Z
aa:
	m.G0 = x + 16
	aj = ag
	goto c
E:
	ao = -1
	J = ao
	K = base.B2i32(z != ao)
	goto F
G:
	if K != 0 {
		bS = *(*int32)(unsafe.Add(a, _consts[62]))
		A = bS
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 44
	ar = J
	goto K
I:
	ap = 1
	m.StepsLeft = b - 1
	bU = Fn5916(m, z, A, C, ap)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ap {
		L = z
		N = A
		O = K
		P = 2
		goto a
	}
	aq = bU
	goto J
L:
	m.G0 = f + 16
	as = ar
	goto b
m:
	m.StepsLeft = b
	return at
}
func Fn1422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, j, k int32
	var I, Z, aa, ab, z, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1, ac int32
	var o, p, g, a2, ad, ae, af, d, ag, a3, ah, ai, J, c, e, a4 int32
	var a5, A, a6, a7, B, a8, aj, K, a9, ak, ba, bb, q, bc, C, bd int32
	var L, be, bf, bg, bh, bi, r, bj, bk, bl, bm, bn, D, N, O, P int32
	var Q, bo, bp, bq, br, bs, bt, bu, bv, al, am, bw, bx, an, by, bz int32
	var bA, bB, bC, bD, bE, s, bF, bG, bH, ao, ap, bI, R, bJ, E, bK int32
	var S, bL, bM, bN, bO, bP, aq, bQ, bR, F, ar, bS, bT, bU, bV, bW int32
	var bX, bY, as, bZ, at, h, au, b0, b1, b2, av, b3, b4, T, b5, aw int32
	var b6, b7, b8, b9, ca, cb, cc, ax, cd, ce, cf, ay, cg, az, ch, ci int32
	var aA, U, G, cj, ck, cl, V, cm, aB, aC, W, cn, aD, aE, aF, aG int32
	var co, H, t, X, Y, cp, cq, cr, u, v, w, x, y, cs, ct, cu int32
	var cv, cw, cx, i, cy, cz, cA int32
	n = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	j = l0
	k = l1
	I = l2
	Z = n
	aa = n
	ab = n
	z = n
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	l = n
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	o = Z
	p = aa
	g = ab
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	ad = p
n:
	ae = k
	af = o
	d = ad
	ag = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	J = ae
	c = af
	e = ag
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	B = J
s:
	a8 = m.G1
	if B != 0 {
		goto t
	}
	aj = 1
u:
	if aj != 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	R = C
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	E = R
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	az = E
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aA = c
E:
	U = az
	G = aA
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	V = U
H:
	cm = m.G1
	if cm == 0 {
		goto I
	}
	aB = G
J:
	aC = V
	W = aB
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	aF = aC
	aG = d
M:
	co = m.G1
	if co == 0 {
		goto N
	}
	H = aF
	t = W
	X = aG
	Y = e
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr == 0 {
		goto Q
	}
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aM
	k = aS
	I = aN
	Z = aO
	aa = aP
	ab = aQ
	z = aR
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = y
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 28
	m.StepsLeft = b
	return
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	l = aZ
	goto j
k:
	a1 = m.G0
	ac = a1 - 16
	m.G0 = ac
	o = j + 1
	p = base.B2i32(k <= j)
	g = ac
	goto l
m:
	if p != 0 {
		H = k
		t = o
		X = p
		Y = z
		goto b
	}
	if uint32(o) < uint32(k) {
		H = k
		t = o
		X = p
		Y = z
		goto b
	}
	ad = 1
	goto n
p:
	ah = I + d<<2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	J = base.B2i32(ai == 0)
	c = ai
	e = ah
	goto q
r:
	if J != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	A = a5 & 31
	if A == 11 {
		aC = A
		W = c
		goto K
	}
	a6 = base.B2i32(A == 5)
	if A == 5 {
		U = a6
		G = c
		goto F
	}
c:
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	B = a7
	goto s
t:
	aj = a8
	goto u
v:
	K = B
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(l == ak) != 0 {
		goto S
	}
	q = K
T:
	bc = m.G1
	if bc == 0 {
		goto U
	}
V:
	C = q
	goto w
S:
	m.StepsLeft = b - 1
	ba = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = K
		v = c
		w = d
		x = e
		y = 0
		goto a
	}
	q = ba
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[60])) = q
	if q == 0 {
		K = q
		goto R
	}
	goto V
x:
	L = 0
	be = m.G1
	if be == 2 {
		goto W
	}
	D = c
	N = C
	O = L
	P = L
	Q = c
X:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto Y
	}
	al = L
Z:
	if base.B2i32(bo == 0)|base.B2i32(al == 0) != 0 {
		goto aa
	}
	an = D
ab:
	by = m.G1
	if by == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	bI = m.G1
	if bI == ap {
		u = C
		v = c
		w = d
		x = e
		y = ap
		goto a
	}
	R = ao
	goto y
W:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	D = bj
	N = bk
	O = bl
	P = bm
	Q = bn
	goto X
ad:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = am
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	ao = 0
	goto d
Y:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	al = bv
	goto Z
aa:
	am = 0
	m.StepsLeft = b - 1
	bw = Fn4928(m, D, N, O, P, Q, am)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ad
	}
	an = bw
	goto ab
ac:
	ao = an
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	E = g + 12
	goto A
B:
	S = 0
	bL = m.G1
	if bL == 2 {
		goto ae
	}
	F = E
	ar = S
af:
	bS = m.G1
	if bS == 2 {
		goto ag
	}
	as = S
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	h = ar
	au = S
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
al:
	b2 = m.G1
	av = 0
	if base.B2i32(b2 == av)|base.B2i32(as == av) != 0 {
		goto am
	}
	T = h
an:
	b5 = m.G1
	if b5 == 0 {
		goto ao
	}
ap:
	aw = T
aq:
	b6 = m.G1
	if b6 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = m.G1
	if cg == 1 {
		u = E
		v = c
		w = d
		x = e
		y = 2
		goto a
	}
	az = ay
	goto C
ae:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	F = bQ
	ar = bR
	goto af
as:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = h
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	ay = 0
	goto e
ag:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	as = bY
	goto ah
ai:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	h = at
	au = base.B2i32(at == 0)
	goto aj
ak:
	if au != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b1&31 == 5 {
		aw = h
		goto aq
	}
f:
	goto al
am:
	m.StepsLeft = b - 1
	b3 = Fn2845(m, h, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto as
	}
	T = b3
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	goto ap
ar:
	ay = aw
	goto e
D:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = ci
	goto E
G:
	m.StepsLeft = b - 1
	ck = Fn1278(m, G)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		u = U
		v = G
		w = d
		x = e
		y = 3
		goto a
	}
	V = ck
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	aB = e
	goto J
L:
	aD = base.B2i32(j != d)
	aE = d + 1
	if j != d {
		ae = aD
		af = W
		d = aE
		ag = e
		goto o
	}
	aF = aD
	aG = aE
	goto M
N:
	m.G0 = g + 16
	m.StepsLeft = b
	return
O:
	m.StepsLeft = b - 1
	Fn4903(m, H, t, t)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		u = H
		v = t
		w = X
		x = Y
		y = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, Z, aa, t, ab, ac, ad, ae, af, ag, ah int32
	var z, ai, aj, ak, al, j, am, A, an, ao, ap, aq, ar, u, as, at int32
	var au, c, B, C, av, aw, ax, ay, az, aA, aB, e, aC, aD, D, v int32
	var f, aE, aF, E, aG, F, aH, aI, aJ, k, aK, G, H, aL, aM, g int32
	var aN, h, aO, aP, l, aQ, I, aR, aS, n, J, aT, aU, o, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, d, a3, a4, a5, a6, a7, a8, a9, K, ba int32
	var bb, bc, L, p, bd, N, O, be, bf, P, bg, bh, bi, bj, bk, bl int32
	var Q, bm, bn, bo, bp, bq, w, br, x, bs, bt, bu, bv, q, r, s int32
	var bw, bx, by, bz, bA, bB, y, bC, bD, bE, R, bF, S, bG, bH, bI int32
	var bJ, bK, bL, T, bM, bN, bO, bP, bQ int32
	i = 0
	U = m.G1
	if U == 2 {
		goto g
	}
	t = l0
h:
	ab = m.G1
	if ab == 2 {
		goto i
	}
	z = i
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	j = t
l:
	am = m.G1
	A = 0
	if base.B2i32(am == A)|base.B2i32(z == A) != 0 {
		goto m
	}
	S = j
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aa
	goto h
p:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + T
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = j
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + T
	m.StepsLeft = b
	return 0
i:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	z = ah
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	al = *(*int32)(unsafe.Add(a, uint32(ak-12)))
	j = al
	goto l
m:
	an = m.G1
	if an == 2 {
		goto q
	}
	c = j
	B = i
	C = i
r:
	av = m.G1
	if av == 2 {
		goto s
	}
	e = i
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	v = B
	f = C
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	k = v
x:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(e == G) != 0 {
		goto y
	}
	g = k
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	h = g
b:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	l = c
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	n = l
	J = h
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	o = J
I:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	x = n
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
M:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		goto p
	}
	S = R
	goto n
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+8))
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = as
	B = au
	C = at
	goto r
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = s
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	R = 0
	goto d
s:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aB
	goto t
u:
	aD = m.G0
	D = aD - 16
	m.G0 = D
	v = base.B2i32(c&255 == 14)
	f = D
	goto v
w:
	if v != 0 {
		goto e
	}
	aF = base.B2i32(c == 0)
	if c == 0 {
		h = aF
		goto b
	}
	E = c & 3
	if E != 0 {
		h = E
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 == 20 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(F&31 != 8)
	if F&31 != 8 {
		h = aH
		goto b
	}
e:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+552)))
	k = aJ
	goto x
y:
	H = 0
	m.StepsLeft = b - 1
	aL = Fn1533(m, k, c, H)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		q = c
		r = k
		s = H
		goto a
	}
	g = aL
	goto z
A:
	if g == 10 {
		n = c
		J = g
		goto G
	}
	m.G0 = f + 16
	R = g
	goto d
B:
	aP = *(*int32)(unsafe.Add(a, _consts[35]))
	l = aP
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16820829, 0)
	a = m.M
	b = m.StepsLeft
	I = 1
	aR = m.G1
	if aR == I {
		q = l
		r = h
		s = I
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	o = aU
	goto I
J:
	aW = m.G1
	if aW == 2 {
		goto Q
	}
	d = n
R:
	a3 = m.G1
	if a3 == 2 {
		goto S
	}
	K = 0
T:
	ba = m.G1
	if ba == 0 {
		goto U
	}
	p = d
V:
	bd = m.G1
	N = 0
	if base.B2i32(bd == N)|base.B2i32(K == N) != 0 {
		goto W
	}
	P = p
X:
	bg = m.G1
	if bg == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	br = m.G1
	if br == 1 {
		q = n
		r = o
		s = 2
		goto a
	}
	x = w
	goto K
Q:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d = a2
	goto R
Z:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = O
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + Q
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = p
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + Q
	w = 0
	goto c
S:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto T
U:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if bb&31 == 20 {
		bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
		w = bc
		goto c
	}
f:
	if 43775 < uint32(d) {
		goto aa
	}
	L = 8
ab:
	p = int32(uint32(d) >> (uint(L) % 32))
	goto V
aa:
	L = 12
	goto ab
W:
	O = 0
	m.StepsLeft = b - 1
	be = Fn4333(m, p, O)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto Z
	}
	P = be
	goto X
Y:
	w = P
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, o, 16922537, f)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		q = x
		r = o
		s = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return S
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aY, aZ, a0, a1, a2, d, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var b, A, B, at, au, o, p, N, C, bc, bd, be, bf, bg, bh, bi int32
	var D, bj, av, E, g, bk, q, O, P, aw, ax, ay, k, az, aA, e int32
	var aB, h, l, bl, bm, bn, j, Q, bo, bp, bq, F, br, aC, bs, bt int32
	var G, bu, bv, H, R, bw, S, aD, T, U, aE, aF, r, s, bx, aG int32
	var aH, aI, V, W, X, Y, by, Z, aa, ab, ac, ad, ae, bz, I, bA int32
	var aJ, bB, bC, bD, bE, bF, J, bG, bH, bI, bJ, af, ag, K, aK, bK int32
	var bL, bM, bN, bO, bP, bQ, aL, bR, bS, t, ah, ai, bT, aM, aj, bU int32
	var bV, aN, bW, bX, bY, bZ, b0, b1, b2, L, b3, b4, b5, aO, aP, b6 int32
	var aQ, u, v, w, x, y, n, z, b7, aR, aS, aT, aU, aV, aW, aX int32
	var b8, b9, ak, ca, cb, cc, al, am, an, ao, ap, aq, ar, as, cd, ce int32
	var cf, cg, ch, ci, f, cj, ck, cl int32
	i = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	b = l0
	A = l1
	B = l2
	at = i
	au = i
	o = i
	p = i
	N = i
	C = i
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	D = i
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	E = at
	g = au
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	aw = E
	ax = g
	ay = p
	k = N
	az = C
l:
	aA = aw
	e = ax
	aB = o
	h = ay
	l = az
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = m.G1
	if bl == 0 {
		goto n
	}
	j = aA
	Q = aB
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	F = Q
q:
	br = m.G1
	aC = 0
	if base.B2i32(br == aC)|base.B2i32(D == aC) != 0 {
		goto r
	}
	G = j
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = G
	aF = F
u:
	r = aE
	s = aF
c:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	W = e
	X = h
	Y = l
w:
	by = m.G1
	if by == 0 {
		u = b
		v = r
		w = W
		x = s
		y = X
		n = k
		z = Y
		goto a
	}
	Z = r
	aa = W
	ab = s
	ac = X
	ad = k
	ae = Y
x:
	bz = m.G1
	if bz != 0 {
		goto y
	}
	I = b + 12
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	aQ = ad
B:
	u = I
	v = Z
	w = aa
	x = ab
	y = ac
	n = aQ
	z = ae
a:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	aR = u
	aS = v
	aT = w
	aU = x
	aV = y
	aW = n
	aX = z
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	ak = aR
F:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(D == 2) != 0 {
		goto G
	}
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = a3
	A = bb
	B = a4
	at = a5
	au = a6
	o = a7
	p = a8
	N = a9
	C = ba
	goto f
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = as
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ar
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 36
	m.StepsLeft = c
	return 0
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	D = bi
	goto h
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	E = av & 32768
	g = av
	goto j
k:
	if E != 0 {
		Z = E
		aa = g
		ab = o
		ac = p
		ad = N
		ae = C
		goto x
	}
	q = 0
	O = base.B2i32(g&983040 == q)
	if g&983040 == q {
		u = b
		v = O
		w = g
		x = o
		y = p
		n = q
		z = C
		goto a
	}
	P = int32(uint32(g)>>20) & 15
	if P == 0 {
		u = b
		v = O
		w = g
		x = o
		y = p
		n = q
		z = P
		goto a
	}
	aw = O
	ax = b + 16
	ay = b + 12
	k = q
	az = P
	goto l
n:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	j = bn
	Q = base.B2i32(bm != 255)
	goto o
p:
	if Q == 0 {
		goto J
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = bq
	goto q
J:
	bp = base.B2i32(j == 10)
	if j == 10 {
		r = j
		s = bp
		goto c
	}
	goto K
r:
	m.StepsLeft = c - 1
	bs = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, j, F, B)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		al = b
		am = j
		an = e
		ao = F
		ap = h
		aq = k
		ar = l
		as = 0
		goto b
	}
	G = bs
	goto s
t:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	H = bv & 128
	if H != 0 {
		aR = b
		aS = G
		aT = e
		aU = H
		aV = h
		aW = k
		aX = l
		goto D
	}
	R = G - 1
	switch R {
	case 0, 2:
		u = b
		v = R
		w = e
		x = H
		y = h
		n = k
		z = l
		goto a
	case 1:
	default:
		r = R
		s = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 10
	bw = 255
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bw)
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = 16
	T = int32(uint32(S)>>(uint(aD)%32))&15 - 1
	if T != 0 {
		goto L
	}
	U = S & -16711681
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	aE = U
	aF = T
	goto u
L:
	U = T<<(uint(aD)%32) | S&-983041
	goto M
v:
	aG = 1
	aH = h + aG
	aI = e + 8
	V = l - aG
	if V != 0 {
		aA = r
		e = aI
		aB = s
		h = aH
		l = V
		goto m
	}
	W = aI
	X = aH
	Y = V
	goto w
y:
	I = b
	goto z
A:
	aJ = 0
	bB = m.G1
	if bB == 2 {
		goto N
	}
	af = I
	ag = A
	K = B
	aK = aJ
O:
	bK = m.G1
	if bK == 2 {
		goto P
	}
	aL = aJ
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	ah = ag
	ai = aK
S:
	bT = m.G1
	aM = 0
	if base.B2i32(bT == aM)|base.B2i32(aL == aM) != 0 {
		goto T
	}
	aN = K
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 1
	b6 = m.G1
	if b6 == aP {
		al = I
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = aP
		goto b
	}
	aQ = aO
	goto B
N:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	af = bG
	ag = bH
	K = bI
	aK = bJ
	goto O
W:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aj
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ai
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aO = 0
	goto d
P:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aL = bQ
	goto Q
R:
	bS = m.G0
	t = bS - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ag
	ah = t + 8
	ai = t
	goto S
T:
	aj = 0
	m.StepsLeft = c - 1
	bU = Fn3958(m, af, 2338, aj, ah, aj)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto W
	}
	aN = bU
	goto U
V:
	m.G0 = ai + 16
	aO = aN
	goto d
C:
	m.StepsLeft = c
	return n
E:
	b9 = *(*int32)(unsafe.Add(a, _consts[63]))
	ak = b9
	goto F
G:
	m.StepsLeft = c - 1
	Fn1016(m, ak, 16818388, 0)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		al = ak
		am = aS
		an = aT
		ao = aU
		ap = aV
		aq = aW
		ar = aX
		as = 2
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, aL, d int32
	var g, h, X, Y, k, q, r, aM, aN, aO, aP, aQ, aR, aS, l, aT int32
	var Z, n, s, aU, t, aV, P, o, aW, aa, aX, aY, u, aZ, ab, v int32
	var w, a0, x, a1, a2, ac, a3, Q, a4, y, a5, ad, ae, af, z, p int32
	var A, i, j, ag, a6, a7, B, a8, a9, C, ba, bb, bc, bd, be, bf int32
	var ah, bg, bh, D, R, bi, bj, bk, bl, bm, bn, bo, bp, ai, bq, br int32
	var aj, bs, bt, bu, bv, bw, bx, by, ak, bz, bA, bB, al, bC, E, bD int32
	var am, an, bE, ao, F, ap, aq, ar, as, bF, S, T, at, bG, bH, U int32
	var au, V, av, aw, ax, bI, W, bJ, bK, bL, ay, G, bM, H, I, J int32
	var K, L, N, O, bN, bO, bP, bQ, bR, bS, e, bT, bU, bV int32
	f = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	g = l1
	h = l2
	X = f
	Y = f
	k = f
	q = f
	r = f
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	l = f
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	n = X
	s = Y
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	P = n
	o = s
k:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(l == aa) != 0 {
		goto l
	}
	u = r
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	v = P
	w = q
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	x = d
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	Q = x
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	y = Q
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	ae = y
	af = v
	z = o
	p = w
	A = u
w:
	i = ae
	j = af
	ag = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto y
	}
	B = ag
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	C = B
B:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	E = C
D:
	bD = m.G1
	if E != 0 {
		goto E
	}
	am = 1
F:
	if am == 0 {
		S = i
		T = j
		at = E
		goto G
	}
	an = E
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	aq = i
	ar = j
	as = an
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	S = aq
	T = ar
	at = as
G:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	U = S
	au = T
	V = z
	av = at
	aw = p
	ax = A
M:
	bI = m.G1
	if bI != 0 {
		goto N
	}
	W = U + 12
O:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
	ay = V
Q:
	G = ay
b:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aE
	g = aL
	h = aF
	X = aG
	Y = aH
	k = aI
	q = aJ
	r = aK
	goto e
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = O
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = aS
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Z
	s = Z & 32768
	goto i
j:
	if s != 0 {
		U = d
		au = n
		V = s
		av = k
		aw = q
		ax = r
		goto M
	}
	t = 0
	aV = base.B2i32(n&983040 == t)
	if n&983040 == t {
		G = t
		goto b
	}
	P = aV
	o = t
	goto k
l:
	m.StepsLeft = b - 1
	aX = Fn1616(m, g, 1005)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		H = d
		I = P
		J = o
		K = k
		L = q
		N = r
		O = 0
		goto a
	}
	u = aX
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	v = ab
	w = base.B2i32(ab&32768 == 0)
	goto o
p:
	if w != 0 {
		y = d
		goto u
	}
	x = d + 12
	goto q
r:
	m.StepsLeft = b - 1
	a2 = Fn3944(m, x, g, h)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a3 = m.G1
	if a3 == ac {
		H = x
		I = v
		J = o
		K = k
		L = w
		N = u
		O = ac
		goto a
	}
	Q = a2
	goto s
t:
	m.StepsLeft = b
	return Q
v:
	ad = int32(uint32(v)>>20) & 15
	if ad == 0 {
		G = o
		goto b
	}
	ae = 0
	af = y + 20
	z = y + 12
	p = ad
	A = u & 255
	goto w
y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	B = base.B2i32(A != a7)
	goto z
A:
	if B != 0 {
		an = B
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j-4)))
	C = a9
	goto B
C:
	bb = m.G1
	if bb == 2 {
		goto S
	}
	D = g
	R = C
T:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto U
	}
	ai = 0
V:
	if base.B2i32(bi == 0)|base.B2i32(ai == 0) != 0 {
		goto W
	}
	aj = D
X:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		H = i
		I = j
		J = z
		K = C
		L = p
		N = A
		O = 2
		goto a
	}
	E = al
	goto D
S:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	D = bg
	R = bh
	goto T
Z:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = R
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	al = 0
	goto c
U:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ai = bp
	goto V
W:
	m.StepsLeft = b - 1
	bq = Fn1612(m, D, R)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Z
	}
	aj = bq
	goto X
Y:
	al = base.B2i32(aj == 0)
	goto c
E:
	am = bD
	goto F
I:
	ao = j + 8
	F = i + 1
	ap = base.B2i32(p != F)
	if p != F {
		i = F
		j = ao
		ag = ap
		goto x
	}
	aq = F
	ar = ao
	as = ap
	goto J
K:
	m.StepsLeft = b
	return 0
L:
	if S == 4 {
		goto aa
	}
	if h == 0 {
		G = 1
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	m.StepsLeft = b
	return 1
aa:
	m.StepsLeft = b
	return 0
N:
	W = U
	goto O
P:
	m.StepsLeft = b - 1
	bK = Fn3944(m, W, g, h)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		H = W
		I = au
		J = V
		K = av
		L = aw
		N = ax
		O = 3
		goto a
	}
	ay = bK
	goto Q
R:
	m.StepsLeft = b
	return G
}
func Fn1834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar, as, h int32
	var p, q, z, A, B, r, s, at, au, av, aw, ax, ay, az, t, aA int32
	var P, aB, aC, i, aD, Q, aE, u, v, aF, aG, w, aH, aI, R, aJ int32
	var j, aK, S, T, k, U, C, V, W, f, x, aL, X, Y, aM, aN int32
	var Z, g, aa, l, aO, aP, n, o, aQ, ab, aR, aS, aT, y, aU, ac int32
	var ad, D, ae, aV, E, aW, af, F, aX, G, H, I, J, K, L, N int32
	var O, aY, aZ, a0, a1, a2, a3, d, a4, a5, a6 int32
	e = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	h = l0
	p = l1
	q = e
	z = e
	A = e
	B = e
	r = e
	s = e
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	t = e
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(t == P) != 0 {
		goto j
	}
	i = z
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	u = A
	v = B
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	w = h
o:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	j = r
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	T = i
	k = u
	U = v
	C = s
s:
	V = w
	W = q
	f = T
	x = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto u
	}
	n = V
	o = W
v:
	aQ = m.G1
	if o != 0 {
		goto w
	}
	ab = 1
x:
	if ab != 0 {
		goto y
	}
	D = n
	ae = o
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	E = D
c:
	aW = m.G1
	if aW != 0 {
		goto B
	}
	af = 2
C:
	F = af
d:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 32
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = al
	p = as
	q = am
	z = an
	A = ao
	B = ap
	r = aq
	s = ar
	goto g
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 32
	m.StepsLeft = b
	return 0
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto i
j:
	m.StepsLeft = b - 1
	aB = Fn1043(m, h, 17111664)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		G = h
		H = q
		I = z
		J = A
		K = B
		L = r
		N = s
		O = 0
		goto b
	}
	i = aB
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	u = base.B2i32(aE == p)
	v = Q
	goto m
n:
	if u != 0 {
		F = h
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	w = aG
	goto o
p:
	m.StepsLeft = b - 1
	aI = Fn1843(m, w, v)
	a = m.M
	b = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		G = w
		H = q
		I = i
		J = u
		K = v
		L = r
		N = s
		O = R
		goto b
	}
	j = aI
	goto q
r:
	S = 0
	T = S
	k = j + 8
	U = S
	C = j + 16
	goto s
u:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X&8192 == 0 {
		goto E
	}
	if uint32(int32(uint32(X)>>15)&127) <= uint32(f) {
		E = k
		goto c
	}
	Z = k
F:
	g = *(*int32)(unsafe.Add(a, uint32(Z+x)))
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	l = g + 4
a:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, _consts[64]))
	n = g
	o = base.B2i32(aO != aP)
	goto v
G:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	Z = aN
	goto F
E:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = base.B2i32(f < Y)
	if f < Y {
		goto G
	}
	E = aM
	goto c
e:
	switch g {
	case 0:
		l = 17863916
		goto a
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if g&1 != 0 {
		goto J
	}
	aa = 17865128
K:
	l = aa
	goto a
I:
	l = 17863912
	goto a
H:
	l = 17863908
	goto a
J:
	aa = 17863836
	goto K
w:
	ab = aQ
	goto x
y:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(t == 2) != 0 {
		goto L
	}
	y = n
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
	ad = o
O:
	D = y
	ae = ad
	goto z
L:
	m.StepsLeft = b - 1
	aS = Fn1834(m, n, p)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		G = n
		H = o
		I = f
		J = k
		K = x
		L = j
		N = C
		O = 2
		goto b
	}
	y = aS
	goto M
N:
	ac = y & -3
	if ac != 0 {
		F = y
		goto d
	}
	ad = ac
	goto O
A:
	V = D
	W = ae
	f = f + 1
	x = x + 4
	goto t
B:
	af = E
	goto C
D:
	m.StepsLeft = b
	return F
}
func Fn1927(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a4, a5, a6, a7, a8, D, a9, ba, bb, bc, c, as, E, u, bd int32
	var be, bf, bg, bh, bi, bj, f, bk, v, bl, w, F, W, x, o, y int32
	var bm, at, X, bn, au, z, bo, bp, bq, br, bs, A, bt, bu, bv, bw int32
	var bx, d, av, aw, Y, Z, by, bz, bA, bB, bC, bD, bE, G, bF, ax int32
	var H, I, bG, ay, bH, az, bI, bJ, e, bK, J, aa, K, L, bL, aA int32
	var aB, N, O, bM, aC, bN, bO, aD, bP, aE, ab, bQ, bR, aF, bS, aG int32
	var aH, ac, ad, bT, bU, bV, bW, aI, g, bX, ae, af, ag, ah, ai, bY int32
	var bZ, b0, b1, b2, b3, B, b4, b5, b6, b7, aj, b8, p, b9, aJ, h int32
	var P, q, ca, aK, cb, aL, cc, cd, ce, aM, Q, aN, aO, cf, cg, ch int32
	var aP, ci, aQ, cj, r, s, t, ck, cl, cm, ak, al, am, cn, co, R int32
	var cp, cq, cr, an, ao, ap, aq, cs, S, ct, cu, cv, cw, cx, cy, cz int32
	var aR, cA, cB, cC, cD, cE, cF, cG, aS, cH, aT, aU, aV, aW, cI, aX int32
	var aY, T, U, cJ, cK, cL, aZ, cM, cN, a0, cO, cP, a1, a2, cQ, cR int32
	var cS, cT, cU, cV, cW, a3, cX, cY, cZ, c0, c1, c2, c3, c4, ar, c5 int32
	var c6, c7, i, j, k, l, n, c8, c9, da, db, dc, dd, V, de, df int32
	var dg int32
	_ = cQ
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	c = l0
	as = C
	E = C
	u = C
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	f = C
k:
	bk = m.G1
	if bk != 0 {
		goto l
	}
	v = base.B2i32(c == 0)
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	x = v
	o = E
	y = u
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	X = x
q:
	bn = m.G1
	au = 0
	if base.B2i32(bn == au)|base.B2i32(f == au) != 0 {
		goto r
	}
s:
	aj = X
f:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
	h = aj
	P = o
	q = y
u:
	ca = m.G1
	if q != 0 {
		goto v
	}
	aK = 1
w:
	if aK != 0 {
		goto x
	}
y:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+104)))
	Q = aM
	aN = base.B2i32(aM == 0)
A:
	if aN != 0 {
		goto B
	}
	aO = 1
C:
	if aO != 0 {
		goto D
	}
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	r = h
	s = Q
	t = q
c:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	cm = m.G1
	if cm == 0 {
		goto I
	}
	ak = r
	al = s
	am = t
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	R = c
L:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	an = R
	ao = ak
	ap = al
	aq = am
P:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	c3 = m.G1
	if c3 == 0 {
		goto S
	}
	ar = an
T:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	c7 = m.G1
	if c7 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c = a9
	as = ba
	E = bb
	u = bc
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = n
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(V))) = i
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = l
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto k
l:
	v = as
	goto m
n:
	if v != 0 {
		r = v
		s = E
		t = u
		goto c
	}
	if c&3 != 0 {
		r = v
		s = E
		t = u
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	F = w & 31
	if F == 27 {
		r = w
		s = F
		t = u
		goto c
	}
	W = w & 2048
	if W != 0 {
		r = w
		s = F
		t = W
		goto c
	}
	x = w
	o = base.B2i32(F != 5)
	y = W
	goto o
p:
	if o != 0 {
		aj = x
		goto f
	}
	at = base.B2i32(x&49152 == 0)
	if x&49152 == 0 {
		aj = at
		goto f
	}
	X = at
	goto q
r:
	z = 0
	bo = m.G1
	if bo == 2 {
		goto X
	}
	d = c
	av = z
	aw = z
	Y = z
	Z = z
Y:
	by = m.G1
	if by == 2 {
		goto Z
	}
	G = z
aa:
	bF = m.G1
	if bF == 0 {
		goto ab
	}
	H = av
	I = aw
ac:
	bG = m.G1
	if I != 0 {
		goto ad
	}
	ay = 1
ae:
	if ay == 0 {
		g = H
		goto b
	}
	bH = m.G1
	az = 0
	if base.B2i32(bH == az)|base.B2i32(G == az) != 0 {
		goto af
	}
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	J = H
	aa = I
	K = Y
	L = Z
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	N = J
	O = aa
ak:
	bM = m.G1
	if O != 0 {
		goto al
	}
	aC = 1
am:
	if aC != 0 {
		goto an
	}
	ab = N
ao:
	bQ = m.G1
	if bQ == 0 {
		goto ap
	}
	aG = ab
	aH = O
aq:
	ac = aG
	ad = aH
ar:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(G == 2) != 0 {
		goto as
	}
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	aI = ac
av:
	g = aI
b:
	bX = m.G1
	if bX == 0 {
		goto aw
	}
g:
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = X
		k = o
		l = y
		n = 0
		goto a
	}
	goto s
X:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = bt
	av = bx
	aw = bu
	Y = bw
	Z = bv
	goto Y
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ai
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ag
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	goto g
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	G = bE
	goto aa
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ax
	I = base.B2i32(ax&1074321408 == 0)
	goto ac
ad:
	ay = bG
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ae = H
		af = I
		ag = Y
		ah = Z
		ai = 0
		goto d
	}
	goto ag
ah:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		g = e
		goto b
	}
	if e&1073745920 == 0 {
		g = e
		goto b
	}
	if d == 0 {
		g = e
		goto b
	}
	if d&3 != 0 {
		g = e
		goto b
	}
	if e&31 == 27 {
		g = e
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = e
	aa = 1
	K = base.B2i32(uint32(e&532676608) < 12582912)
	L = bK
	goto ai
aj:
	if K != 0 {
		ac = J
		ad = aa
		goto ar
	}
	aA = 127
	aB = int32(uint32(J)>>22) & aA
	N = aB
	O = base.B2i32(aB != aA)
	goto ak
al:
	aC = bM
	goto am
an:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(G == 1) != 0 {
		goto ax
	}
	aE = N
ay:
	ab = aE
	goto ao
ax:
	m.StepsLeft = b - 1
	bO = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bP = m.G1
	if bP == aD {
		ae = N
		af = O
		ag = K
		ah = L
		ai = aD
		goto d
	}
	aE = bO
	goto ay
ap:
	m.StepsLeft = b - 1
	bR = Fn611(m, ab)
	a = m.M
	b = m.StepsLeft
	aF = bR + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aF
	aH = bS
	goto aq
as:
	m.StepsLeft = b - 1
	Fn3975(m, d, L, 0, ad)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		ae = ac
		af = ad
		ag = K
		ah = L
		ai = 2
		goto d
	}
	goto at
au:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = bW
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -3145729
	goto g
t:
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == 0 {
		ak = p
		al = o
		am = y
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b9 < 0 {
		an = c
		ao = p
		ap = o
		aq = y
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p+84)))
	h = p
	P = aJ
	q = base.B2i32(aJ == 0)
	goto u
v:
	aK = ca
	goto w
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 1) != 0 {
		goto az
	}
aA:
	goto y
az:
	m.StepsLeft = b - 1
	Fn4690(m, P)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cc = m.G1
	if cc == aL {
		i = c
		j = h
		k = P
		l = q
		n = aL
		goto a
	}
	goto aA
z:
	Q = P
	aN = q
	goto A
B:
	aO = cd
	goto C
D:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
aC:
	goto E
aB:
	m.StepsLeft = b - 1
	Fn4690(m, Q)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = h
		k = Q
		l = q
		n = 2
		goto a
	}
	goto aC
F:
	aP = h + 116
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ci & -32513
	aQ = h + 12
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj&-4101 | 4
	m.StepsLeft = b
	return c
G:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = c
		j = r
		k = s
		l = t
		n = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	co = *(*int32)(unsafe.Add(a, _consts[59]))
	R = co
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, R, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = R
		j = ak
		k = al
		l = am
		n = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	S = 0
	ct = m.G1
	if ct == 2 {
		goto aD
	}
	aR = S
aE:
	cA = m.G1
	if cA == 2 {
		goto aF
	}
	aS = S
aG:
	cH = m.G1
	if cH == 0 {
		goto aH
	}
	aY = S
	T = aR
	U = S
aI:
	cJ = m.G1
	if cJ == 0 {
		goto aJ
	}
aK:
	cP = m.G1
	a1 = 0
	if base.B2i32(cP == a1)|base.B2i32(aS == a1) != 0 {
		goto aL
	}
e:
	c2 = m.G1
	if c2 == 1 {
		i = an
		j = ao
		k = ap
		l = aq
		n = 5
		goto a
	}
	goto R
aD:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aR = cz
	goto aE
aM:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + a3
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = T
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + a3
	goto e
aF:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aS = cG
	goto aG
aH:
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+72)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW&8192 != 0 {
		goto aN
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	aX = cI
aO:
	aY = aX
	T = aU
	U = aT
	goto aI
aN:
	aX = int32(uint32(aW)>>15) & 127
	goto aO
aJ:
	if aY == 0 {
		goto aP
	}
	aZ = T + 52
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cN = cM & 191
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cN)
	a0 = U + 16
	cO = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cO | 2
aQ:
	goto aK
aP:
	cK = *(*int32)(unsafe.Add(a, uint32(U+16)))
	cL = *(*int32)(unsafe.Add(a, uint32(U+20)))
	if cK&(cL^-1) != 0 {
		goto aQ
	}
	goto e
aL:
	a2 = 1
	m.StepsLeft = b - 1
	cQ = Fn4380(m, T, a2)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a2 {
		goto aM
	}
	goto e
S:
	c4 = *(*int32)(unsafe.Add(a, _consts[59]))
	ar = c4
	goto T
U:
	m.StepsLeft = b - 1
	Fn1016(m, ar, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = ar
		j = ao
		k = ap
		l = aq
		n = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aI, aJ, aK, aL, aM, G, aN, aO, aP, f, Y, Z, aQ, aR, aS int32
	var aT, aU, aV, aW, aa, aX, ab, aY, ac, aZ, H, I, a0, ad, a1, a2 int32
	var a3, a4, a5, s, a6, a7, a8, a9, J, K, ae, L, ba, bb, bc, bd int32
	var be, bf, bg, N, bh, bi, t, bj, af, O, bk, bl, bm, bn, bo, u int32
	var bp, bq, br, bs, e, c, d, ag, bt, bu, bv, bw, bx, by, bz, j int32
	var bA, ah, ai, k, bB, P, l, bC, aj, ak, bD, bE, n, bF, bG, o int32
	var p, bH, al, bI, am, bJ, v, bK, w, bL, an, bM, bN, Q, bO, ao int32
	var ap, R, aq, bP, ar, as, at, au, bQ, bR, S, bS, bT, bU, x, y int32
	var z, A, B, bV, bW, bX, bY, bZ, b0, C, b1, b2, b3, T, b4, g int32
	var b5, av, b6, b7, q, aw, b8, b9, ax, ca, cb, cc, cd, ay, az, aA int32
	var ce, cf, cg, ch, ci, cj, D, ck, cl, cm, cn, co, E, cp, U, F int32
	var cq, h, aB, cr, aC, aD, r, aE, V, aF, aG, W, aH, cs, ct, cu int32
	var cv, cw, cx, X, cy, cz, cA int32
	_ = b9
	i = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	f = l0
	Y = l1
	Z = i
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	aa = i
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	H = Y
	I = Z
l:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(aa == ad) != 0 {
		goto m
	}
n:
	co = m.G1
	if co == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f = aN
	Y = aO
	Z = aP
	goto h
q:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = I
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 12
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
	aa = aW
	goto j
k:
	ab = f + 4
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aY != 0 {
		goto r
	}
	ac = 0
s:
	*(*int64)(unsafe.Add(a, uint32(ab))) = -4294967296
	aZ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	H = ac
	I = aZ
	goto l
r:
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	ac = -1
	goto s
m:
	a1 = m.G1
	if a1 == 2 {
		goto t
	}
	J = i
	K = I
	ae = i
	L = H
u:
	ba = m.G1
	if ba == 2 {
		goto v
	}
	N = i
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	t = ae
y:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(N == af) != 0 {
		goto z
	}
	g = J
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	aw = t
C:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(N == 1) != 0 {
		goto D
	}
E:
	cb = m.G1
	if cb == 0 {
		goto F
	}
d:
	cn = m.G1
	if cn == 1 {
		goto q
	}
	goto n
t:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	J = a9
	K = a7
	ae = a8
	L = a6
	goto u
e:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = L
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	goto d
v:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	N = bg
	goto w
x:
	bi = *(*int32)(unsafe.Add(a, _consts[65]))
	t = bi
	goto y
z:
	O = 0
	bk = m.G1
	if bk == 2 {
		goto G
	}
	e = t
	c = 12
	d = 17120428
	ag = O
H:
	bt = m.G1
	if bt == 2 {
		goto I
	}
	j = O
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	ai = O
	k = ag
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	l = k
N:
	bC = m.G1
	aj = 0
	if base.B2i32(bC == aj)|base.B2i32(j == aj) != 0 {
		goto O
	}
	n = d
P:
	bF = m.G1
	if bF == 0 {
		goto Q
	}
	o = n
	p = l
f:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 1) != 0 {
		goto R
	}
	v = o
S:
	bK = m.G1
	if bK != 0 {
		goto T
	}
	w = v + 16
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 2) != 0 {
		goto V
	}
	Q = c
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
Y:
	ao = w
	ap = Q
	R = v
	aq = p
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	ar = ao
	as = ap
	at = R
	au = aq
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	S = ar
ad:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 3) != 0 {
		goto ae
	}
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		ay = J
		az = t
		aA = 0
		goto e
	}
	g = T
	goto A
G:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e = bp
	c = bq
	d = br
	ag = bs
	goto H
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	T = 0
	goto c
I:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	j = bz
	goto J
K:
	ah = *(*int32)(unsafe.Add(a, uint32(d+32)))
	ai = base.B2i32(ah&2 == 0)
	k = ah
	goto L
M:
	if ai != 0 {
		o = d
		p = k
		goto f
	}
	if k&1 == 0 {
		ar = e
		as = c
		at = d
		au = k
		goto ab
	}
	P = c + 16
	if 320 < uint32(P) {
		o = d
		p = P
		goto f
	}
	l = P
	goto N
O:
	ak = 0
	m.StepsLeft = b - 1
	bD = Fn1446(m, e, 2, ak, d, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		x = e
		y = c
		z = d
		A = l
		B = ak
		goto b
	}
	n = bD
	goto P
Q:
	bG = base.B2i32(c == 0)
	if c == 0 {
		ao = bG
		ap = c
		R = n
		aq = l
		goto Z
	}
	base.MemoryFill(m, n+16, int32(0), c)
	T = n
	goto c
R:
	al = 0
	m.StepsLeft = b - 1
	bI = Fn1446(m, e, al, al, o, 20)
	a = m.M
	b = m.StepsLeft
	am = 1
	bJ = m.G1
	if bJ == am {
		x = e
		y = c
		z = o
		A = p
		B = am
		goto b
	}
	v = bI
	goto S
T:
	w = e
	goto U
V:
	an = 1
	m.StepsLeft = b - 1
	bM = Fn1441(m, an, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == an {
		x = w
		y = c
		z = v
		A = p
		B = 2
		goto b
	}
	Q = bM
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	goto Y
aa:
	T = R
	goto c
ac:
	bR = *(*int32)(unsafe.Add(a, _consts[35]))
	S = bR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		x = S
		y = as
		z = at
		A = au
		B = 3
		goto b
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	av = g + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if b6&2 == 0 {
		goto ah
	}
	q = av
ai:
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+4))) = L
	aw = q
	goto C
ah:
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	q = b7
	goto ai
D:
	m.StepsLeft = b - 1
	b9 = Fn2812(m, g)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ca = m.G1
	if ca == ax {
		ay = g
		az = aw
		aA = ax
		goto e
	}
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	*(*int32)(unsafe.Add(a, uint32(cd+36))) = g
	goto d
o:
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	if E == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == cp {
		goto aj
	}
	U = E
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if F == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if cq != f {
		U = F
		goto ak
	}
	h = F
	aB = U + 4
al:
	cr = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	if aC != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn6053(m, h)
	a = m.M
	b = m.StepsLeft
a:
	goto p
aj:
	h = E
	aB = 17860628
	goto al
am:
	aD = *(*int32)(unsafe.Add(a, uint32(aC+552)))
	m.StepsLeft = b - 1
	r = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, h)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	aE = aD + 4
	V = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(V) < uint32(r) {
		goto an
	}
	aF = r
ao:
	*(*int32)(unsafe.Add(a, uint32(aE))) = V - aF
	aG = aD + 632
	W = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(W) < uint32(r) {
		goto ap
	}
	aH = r
aq:
	*(*int32)(unsafe.Add(a, uint32(aG))) = W - aH
	goto a
an:
	aF = V
	goto ao
ap:
	aH = W
	goto aq
}
func Fn2072(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aw, ax, ay, az, aA, q, aB, aC, aD, aE, aF, h, E, F, G int32
	var H, aG, aH, aI, aJ, aK, aL, aM, e, aN, Z, aO, aP, I, aQ, d int32
	var aa, ab, r, aR, aS, ac, aT, w, c, aU, ad, aV, aW, x, aX, ae int32
	var J, K, aY, aZ, af, a0, i, a1, ag, ah, y, ai, a2, a3, a4, a5 int32
	var s, a6, t, a7, a8, a9, ba, bb, f, bc, bd, be, bf, bg, bh, bi int32
	var z, L, N, O, P, aj, ak, bj, bk, bl, bm, bn, bo, bp, al, bq int32
	var am, br, bs, an, Q, R, S, bt, ao, bu, bv, ap, bw, bx, by, bz int32
	var bA, bB, bC, g, bD, bE, bF, aq, bG, T, bH, A, B, bI, bJ, bK int32
	var ar, C, D, bL, U, bM, as, bN, at, bO, u, V, bP, bQ, bR, bS int32
	var au, bT, W, bU, bV, bW, X, bX, av, Y, bY, j, k, l, n, o int32
	var bZ, b0, b1, b2, b3, b4, v, b5, b6, b7 int32
	p = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	h = l0
	E = p
	F = p
	G = p
	H = p
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	e = p
i:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(e == Z) != 0 {
		goto j
	}
	I = E
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	d = G
m:
	aa = I
	ab = F
	r = H
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	if aR == 0 {
		goto o
	}
	w = aa
	c = ab
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	x = w
r:
	aX = m.G1
	if x != 0 {
		goto s
	}
	ae = 1
t:
	if ae != 0 {
		goto u
	}
	y = x
	ai = r
v:
	a2 = m.G1
	if a2 == 0 {
		goto w
	}
	s = ai
x:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	T = y
z:
	bH = m.G1
	if bH == 0 {
		C = T
		D = s
		goto A
	}
	A = T
	B = s
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	ar = A
C:
	C = ar
	D = B
A:
	bL = m.G1
	if bL != 0 {
		goto D
	}
	U = base.B2i32(C != 2)
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
	u = C
	V = U
G:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	W = V
K:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	X = W
M:
	bX = m.G1
	if X != 0 {
		goto N
	}
	av = 1
O:
	if av == 0 {
		aa = u
		ab = X
		r = D
		goto n
	}
	Y = u
c:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = aB
	E = aF
	F = aC
	G = aD
	H = aE
	goto g
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = o
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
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
	e = aM
	goto i
j:
	m.StepsLeft = b - 1
	aO = Fn1958(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = E
		k = F
		l = G
		n = H
		o = 0
		goto a
	}
	I = aO
	goto k
l:
	if I != 0 {
		d = h + 16
		goto m
	}
	m.StepsLeft = b
	return 2
o:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	w = base.B2i32(ac != aT)
	c = ac
	goto p
q:
	if w != 0 {
		A = w
		B = r
		goto b
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = base.B2i32(ad&31 == 11)
	if ad&31 == 11 {
		A = aV
		B = r
		goto b
	}
d:
	aW = *(*int32)(unsafe.Add(a, _consts[68]))
	x = aW
	goto r
s:
	ae = aX
	goto t
u:
	J = x
	K = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	i = J
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	ah = K
U:
	y = i
	ai = ah
	goto v
R:
	m.StepsLeft = b - 1
	aZ = Fn4342(m, 16863284, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a0 = m.G1
	if a0 == af {
		j = J
		k = c
		l = d
		n = K
		o = af
		goto a
	}
	i = aZ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[68])) = i
	ag = base.B2i32(i == 0)
	if i == 0 {
		J = i
		K = ag
		goto Q
	}
	ah = ag
	goto U
w:
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	a5 = Fn4895(m, a4)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(a5 != 0)
	goto x
y:
	t = 0
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	z = c
	L = y
	N = t
	O = t
	P = s
	aj = t
	ak = t
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	al = t
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	Q = P
	R = aj
	S = ak
aa:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(al == ao) != 0 {
		goto ab
	}
	ap = z
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G1
	if bG == 1 {
		j = y
		k = c
		l = d
		n = s
		o = 2
		goto a
	}
	T = aq
	goto z
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 28
	bb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	z = bc
	L = bd
	N = be
	O = bf
	P = bg
	aj = bi
	ak = bh
	goto W
ae:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	aq = 0
	goto e
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	al = bp
	goto Y
Z:
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	br = *(*int32)(unsafe.Add(a, uint32(am+8)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	if P != 0 {
		goto af
	}
	an = 0
ag:
	Q = an
	R = bs
	S = am
	goto aa
af:
	an = 3
	goto ag
ab:
	m.StepsLeft = b - 1
	bu = Fn5048(m, S, z, L, N, O, Q, R)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto ae
	}
	ap = bu
	goto ac
ad:
	aq = ap
	goto e
B:
	m.StepsLeft = b - 1
	bJ = Fn2019(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		j = A
		k = c
		l = d
		n = B
		o = 3
		goto a
	}
	ar = bJ
	goto C
D:
	U = c
	goto E
F:
	if U != 0 {
		Y = C
		goto c
	}
	as = 2
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bN+41))))
	bO = base.B2i32(at == 255)
	if at == 255 {
		Y = as
		goto c
	}
	u = as
	V = bO
	goto G
H:
	m.StepsLeft = b - 1
	Fn1961(m, h)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = u
		k = V
		l = d
		n = D
		o = 4
		goto a
	}
	goto I
J:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	au = bS + 41
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bT)
	W = au
	goto K
L:
	m.StepsLeft = b - 1
	bV = Fn1958(m, h)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = u
		k = W
		l = d
		n = D
		o = 5
		goto a
	}
	X = bV
	goto M
N:
	av = bX
	goto O
P:
	m.StepsLeft = b
	return Y
}
func Fn2074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, n, G, x, y int32
	var z, aP, aQ, aR, aS, aT, aU, aV, e, aW, aa, aX, aY, H, aZ, A int32
	var a0, c, ab, ac, B, a1, a2, ad, I, d, a3, ae, a4, a5, C, a6 int32
	var af, J, K, a7, a8, ag, a9, o, ba, ah, ai, D, aj, bb, bc, bd int32
	var be, s, bf, t, bg, bh, bi, bj, bk, f, bl, bm, bn, bo, bp, bq int32
	var br, E, L, N, O, P, ak, al, bs, bt, bu, bv, bw, bx, by, am int32
	var bz, an, bA, bB, ao, Q, R, S, bC, ap, bD, bE, aq, bF, bG, bH int32
	var bI, bJ, bK, bL, g, bM, bN, bO, ar, bP, T, bQ, U, V, bR, bS int32
	var bT, as, p, u, bU, bV, at, bW, v, bX, bY, bZ, b0, au, b1, W int32
	var b2, b3, b4, F, b5, av, X, aw, ax, ay, b6, az, b7, b8, b9, ca int32
	var cb, cc, cd, aA, ce, cf, cg, ch, ci, cj, ck, aB, cl, cm, Y, cn int32
	var aC, aD, co, cp, cq, cr, cs, ct, cu, aE, cv, cw, cx, cy, cz, cA int32
	var cB, Z, cC, h, i, j, k, l, cD, cE, cF, cG, cH, cI, w, cJ int32
	var cK, cL int32
	q = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	n = l0
	G = q
	x = q
	y = q
	z = q
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	e = q
h:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(e == aa) != 0 {
		goto i
	}
	H = G
j:
	aZ = m.G1
	if aZ != 0 {
		goto k
	}
	A = base.B2i32(H == 0)
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	c = y
n:
	ab = A
	ac = x
	B = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	I = ab
	d = ac
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	C = I
s:
	a6 = m.G1
	if C != 0 {
		goto t
	}
	af = 1
u:
	if af != 0 {
		goto v
	}
	D = C
	aj = B
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	s = aj
y:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	T = D
A:
	bQ = m.G1
	if bQ == 0 {
		p = T
		u = s
		goto B
	}
	U = T
	V = s
C:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	as = U
E:
	p = as
	u = V
B:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	v = d
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	W = p
K:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	F = W
M:
	b5 = m.G1
	if F != 0 {
		goto N
	}
	av = 1
O:
	if av == 0 {
		ab = F
		ac = v
		B = u
		goto o
	}
	X = F
	aw = v
	ax = c
	ay = u
P:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	cB = m.G1
	if cB == 0 {
		goto S
	}
	Z = X
b:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aK
	G = aO
	x = aL
	y = aM
	z = aN
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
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
	e = aV
	goto h
i:
	m.StepsLeft = b - 1
	aX = Fn1958(m, n)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		h = G
		i = x
		j = y
		k = z
		l = 0
		goto a
	}
	H = aX
	goto j
k:
	A = H
	goto l
m:
	if A != 0 {
		X = A
		aw = x
		ax = y
		ay = z
		goto P
	}
	c = n + 16
	goto n
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	I = base.B2i32(ad == 0)
	d = ad
	goto q
r:
	if I != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = base.B2i32(ae&31 == 11)
	if ae&31 == 11 {
		U = a4
		V = B
		goto C
	}
c:
	a5 = *(*int32)(unsafe.Add(a, _consts[69]))
	C = a5
	goto s
t:
	af = a6
	goto u
v:
	J = C
	K = B
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
	o = J
W:
	ba = m.G1
	if ba == 0 {
		goto X
	}
	ai = K
Y:
	D = o
	aj = ai
	goto w
V:
	m.StepsLeft = b - 1
	a8 = Fn4342(m, 16863284, 4)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a9 = m.G1
	if a9 == ag {
		h = J
		i = d
		j = c
		k = K
		l = ag
		goto a
	}
	o = a8
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[69])) = o
	ah = base.B2i32(o == 0)
	if o == 0 {
		J = o
		K = ah
		goto U
	}
	ai = ah
	goto Y
x:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	be = Fn4895(m, bd)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(be != 0)
	goto y
z:
	t = 0
	bg = m.G1
	if bg == 2 {
		goto Z
	}
	E = d
	L = D
	N = t
	O = t
	P = s
	ak = t
	al = t
aa:
	bs = m.G1
	if bs == 2 {
		goto ab
	}
	am = t
ac:
	bz = m.G1
	if bz == 0 {
		goto ad
	}
	Q = P
	R = ak
	S = al
ae:
	bC = m.G1
	ap = 0
	if base.B2i32(bC == ap)|base.B2i32(am == ap) != 0 {
		goto af
	}
	aq = E
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		h = D
		i = d
		j = c
		k = s
		l = 2
		goto a
	}
	T = ar
	goto A
Z:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 28
	bk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = bl
	L = bm
	N = bn
	O = bo
	P = bp
	ak = br
	al = bq
	goto aa
ai:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	ar = 0
	goto d
ab:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	am = by
	goto ac
ad:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	if P != 0 {
		goto aj
	}
	ao = 0
ak:
	Q = ao
	R = bB
	S = an
	goto ae
aj:
	ao = 3
	goto ak
af:
	m.StepsLeft = b - 1
	bD = Fn5048(m, S, E, L, N, O, Q, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ai
	}
	aq = bD
	goto ag
ah:
	ar = aq
	goto d
D:
	m.StepsLeft = b - 1
	bS = Fn2019(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		h = U
		i = d
		j = c
		k = V
		l = 3
		goto a
	}
	as = bS
	goto E
F:
	if p != 2 {
		Z = p
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bV+41))))
	bW = base.B2i32(at == 255)
	if at == 255 {
		Z = p
		goto b
	}
	v = bW
	goto G
H:
	m.StepsLeft = b - 1
	Fn1961(m, n)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = p
		i = v
		j = c
		k = u
		l = 4
		goto a
	}
	goto I
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = b0 + 41
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(b1)
	W = au
	goto K
L:
	m.StepsLeft = b - 1
	b3 = Fn1958(m, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		h = W
		i = v
		j = c
		k = u
		l = 5
		goto a
	}
	F = b3
	goto M
N:
	av = b5
	goto O
Q:
	az = 0
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	aA = az
am:
	ce = m.G1
	if ce == 2 {
		goto an
	}
	aB = az
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	Y = aA
aq:
	cn = m.G1
	aC = 0
	if base.B2i32(cn == aC)|base.B2i32(aB == aC) != 0 {
		goto ar
	}
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
au:
	cA = m.G1
	if cA == 1 {
		h = X
		i = aw
		j = ax
		k = ay
		l = 6
		goto a
	}
	goto R
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aA = cd
	goto am
av:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aD
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aE
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = Y
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aE
	goto au
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aB = ck
	goto ao
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[70]))
	Y = cm
	goto aq
ar:
	aD = 0
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16860395, aD)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b
	return Z
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aA, aB, aC, aD, aE, x, aF, aG, aH, aI, aJ, f, d, n, K int32
	var o, aK, aL, aM, aN, aO, aP, aQ, i, aR, af, aS, aT, L, aU, z int32
	var aV, aW, ag, aX, c, A, aY, ah, aZ, a0, a1, ai, a2, a3, aj, a4 int32
	var a5, a6, B, C, a7, N, a8, a9, ba, bb, bc, j, bd, be, bf, bg int32
	var bh, bi, bj, D, O, P, Q, R, ak, al, bk, bl, bm, bn, bo, bp int32
	var bq, am, br, an, bs, bt, ao, S, T, U, bu, ap, bv, bw, aq, bx int32
	var by, bz, bA, bB, bC, bD, k, bE, bF, bG, ar, as, bH, V, bI, g int32
	var E, F, bJ, bK, p, q, bL, at, e, bM, bN, bO, au, av, aw, W int32
	var G, bP, bQ, bR, ax, l, h, bS, bT, bU, ay, X, Y, Z, aa, bV int32
	var bW, H, bX, bY, bZ, I, ab, ac, ad, ae, b0, az, b1, b2, r, s int32
	var t, u, v, w, b3, b4, b5, b6, b7, b8, y, b9, ca, cb int32
	J = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	f = l0
	d = l1
	n = l2
	K = J
	o = J
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	i = J
j:
	aR = m.G1
	af = 0
	if base.B2i32(aR == af)|base.B2i32(i == af) != 0 {
		goto k
	}
	L = K
l:
	aU = m.G1
	if aU != 0 {
		goto m
	}
	z = base.B2i32(L == 0)
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	c = n
	A = z
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	B = A
	C = o
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	V = f
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	g = V
	E = B
	F = C
c:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	p = E
	q = F
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	W = g
	G = d
y:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	ax = W
A:
	l = G
	h = ax
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	ay = h
	X = l
	Y = c
	Z = p
	aa = q
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	H = ay
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	I = H
	ab = X
	ac = Y
	ad = Z
	ae = aa
d:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = aF
	d = aJ
	n = aG
	K = aH
	o = aI
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = w
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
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
	i = aQ
	goto j
k:
	m.StepsLeft = b - 1
	aS = Fn1958(m, n)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		r = f
		s = d
		t = n
		u = K
		v = o
		w = 0
		goto a
	}
	L = aS
	goto l
m:
	z = L
	goto n
o:
	if z != 0 {
		ay = f
		X = d
		Y = n
		Z = z
		aa = o
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = *(*int32)(unsafe.Add(a, _consts[67]))
	c = ag
	A = base.B2i32(ag != aX)
	goto p
q:
	if A != 0 {
		g = f
		E = A
		F = o
		goto c
	}
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = base.B2i32(ah&31 == 11)
	if ah&31 == 11 {
		g = f
		E = aZ
		F = o
		goto c
	}
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	m.StepsLeft = b - 1
	ai = Fn4907(m, a1)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto N
	}
	aj = 0
O:
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a6 = Fn4895(m, a5)
	a = m.M
	b = m.StepsLeft
	B = aj
	C = base.B2i32(a6 != 0)
	goto r
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	aj = a3
	goto O
s:
	N = 0
	a8 = m.G1
	if a8 == 2 {
		goto P
	}
	D = c
	O = B
	P = f
	Q = d
	R = C
	ak = N
	al = N
Q:
	bk = m.G1
	if bk == 2 {
		goto R
	}
	am = N
S:
	br = m.G1
	if br == 0 {
		goto T
	}
	S = R
	T = ak
	U = al
U:
	bu = m.G1
	ap = 0
	if base.B2i32(bu == ap)|base.B2i32(am == ap) != 0 {
		goto V
	}
	aq = D
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = 1
	bH = m.G1
	if bH == as {
		r = f
		s = d
		t = c
		u = B
		v = C
		w = as
		goto a
	}
	V = ar
	goto t
P:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	D = bd
	O = be
	P = bf
	Q = bg
	R = bh
	ak = bj
	al = bi
	goto Q
Y:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = T
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
	ar = 0
	goto f
R:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	am = bq
	goto S
T:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	if R != 0 {
		goto Z
	}
	ao = 0
aa:
	S = ao
	T = bt
	U = an
	goto U
Z:
	ao = 3
	goto aa
V:
	m.StepsLeft = b - 1
	bv = Fn5048(m, U, D, O, P, Q, S, T)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto Y
	}
	aq = bv
	goto W
X:
	ar = aq
	goto f
u:
	m.StepsLeft = b
	return V
v:
	if g <= 0 {
		I = g
		ab = d
		ac = c
		ad = E
		ae = F
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	p = bK
	q = base.B2i32(g != 1)
	goto w
x:
	at = 0
	if q == at {
		l = d
		h = at
		goto b
	}
	if g != 2 {
		I = g
		ab = d
		ac = c
		ad = p
		ae = q
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bM = *(*int32)(unsafe.Add(a, _consts[71]))
	if e == bM {
		l = e
		h = 0
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, _consts[72]))
	if bN == e {
		l = e
		h = 1
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, _consts[73]))
	if bO == e {
		l = e
		h = 2
		goto b
	}
	au = 1
	av = 0
	aw = base.B2i32(e&au == av)
	if aw == av {
		l = e
		h = e >> (uint(au) % 32)
		goto b
	}
	W = aw
	G = e
	goto y
z:
	m.StepsLeft = b - 1
	bQ = Fn2657(m, G)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		r = W
		s = G
		t = c
		u = p
		v = q
		w = 2
		goto a
	}
	ax = bQ
	goto A
B:
	m.StepsLeft = b - 1
	Fn2134(m, c, p, h)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		r = h
		s = l
		t = c
		u = p
		v = q
		w = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 1
F:
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	H = bW
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, H, 16826208, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		r = H
		s = X
		t = Y
		u = Z
		v = aa
		w = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	az = 1
	m.StepsLeft = b - 1
	Fn4903(m, I, az, 2)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == az {
		r = I
		s = ab
		t = ac
		u = ad
		v = ae
		w = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, k int32
	var h, l, ap, aq, ar, ab, ac, a7, a8, a9, ba, bb, bc, bd, v, be int32
	var bf, as, c, bg, bh, at, bi, bj, ad, w, z, bk, bl, bm, bn, n int32
	var o, p, bo, au, ae, bp, bq, br, bs, bt, q, bu, bv, bw, bx, by int32
	var bz, af, A, ag, B, i, av, bA, bB, bC, bD, bE, bF, bG, x, bH int32
	var bI, aw, f, bJ, ax, bK, bL, r, bM, C, bN, ay, az, bO, bP, aA int32
	var bQ, aB, aC, D, bR, bS, E, bT, bU, bV, ah, bW, bX, bY, F, G int32
	var H, I, bZ, b0, b1, b2, b3, b4, s, b5, b6, b7, aD, b8, d, b9 int32
	var aE, aF, ai, ca, cb, aG, cc, aj, cd, t, ak, J, K, L, ce, cf int32
	var cg, ch, aH, aI, aJ, aK, N, O, P, Q, ci, aL, cj, aM, ck, cl int32
	var cm, cn, co, al, cp, cq, cr, R, am, aN, cs, ct, cu, cv, cw, cx int32
	var cy, aO, cz, cA, aP, u, cB, aQ, aR, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, an, cM, cN, cO, cP, cQ, cR, aS, ao, cS, S, cT, cU int32
	var cV, aT, y, cW, T, U, V, W, X, Y, Z, aa, cX, cY, cZ, c0 int32
	var c1, c2, g, c3, c4, c5 int32
	var c6 int64
	j = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	k = l0
	h = l1
	l = l2
	ap = j
	aq = j
	ar = j
	ab = j
	ac = j
h:
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	v = j
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	c = aq
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	w = ap
	z = ar
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	n = z
	o = ab
	p = ac
p:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(v == au) != 0 {
		goto q
	}
	d = w
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	ai = k
t:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(v == 1) != 0 {
		goto u
	}
	aj = ai
v:
	cd = m.G1
	if cd == 0 {
		y = aj
		goto a
	}
	t = aj
	ak = d
	J = n
	K = o
	L = p
d:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	N = t
	O = h
	P = l
	Q = ak
x:
	ci = m.G1
	if Q != 0 {
		goto y
	}
	aL = 1
z:
	if aL != 0 {
		goto A
	}
	ao = P
B:
	cS = m.G1
	if cS != 0 {
		goto C
	}
	S = c + 20
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(v == 3) != 0 {
		goto E
	}
	aT = S
F:
	y = aT
a:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 32
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = aZ
	h = a6
	l = a0
	ap = a1
	aq = a2
	ar = a3
	ab = a4
	ac = a5
	goto h
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aa
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Z
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 32
	m.StepsLeft = b
	return 0
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	v = bd
	goto j
k:
	bf = m.G0
	as = bf - 48
	m.G0 = as
	c = as
	goto l
m:
	if l == 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	at = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	bi = *(*int32)(unsafe.Add(a, uint32(at+140)))
	if bi != 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(at+136)))
	ad = bj
J:
	w = ad
	z = base.B2i32(ad == 2)
	goto n
H:
	y = 0
	goto a
I:
	ad = 2
	goto J
o:
	if z != 0 {
		t = k
		ak = w
		J = z
		K = ab
		L = ac
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	n = bn
	o = bl
	p = bm
	goto p
q:
	ae = 0
	bp = m.G1
	if bp == 2 {
		goto K
	}
	af = w
	A = n
	ag = o
	B = p
	i = ae
	av = ae
L:
	bA = m.G1
	if bA == 2 {
		goto M
	}
	x = ae
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	f = av
P:
	bJ = m.G1
	ax = 0
	if base.B2i32(bJ == ax)|base.B2i32(x == ax) != 0 {
		goto Q
	}
	r = B
R:
	bM = m.G1
	if bM == 0 {
		goto S
	}
	C = A
T:
	bN = m.G1
	if bN|C == 0 {
		goto U
	}
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(x == 1) != 0 {
		goto V
	}
	aB = i
W:
	aC = C
	D = aB
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	E = aC
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(x == 2) != 0 {
		goto aa
	}
	ah = D
ab:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(x == 3) != 0 {
		goto ac
	}
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		T = k
		U = h
		V = l
		W = w
		X = n
		Y = o
		Z = p
		aa = 0
		goto b
	}
	d = aD
	goto r
K:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = bu
	A = bz
	ag = bv
	B = bw
	i = bx
	av = by
	goto L
c:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = I
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = f
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	aD = 0
	goto e
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	x = bG
	goto N
O:
	bI = m.G0
	aw = bI - 16
	m.G0 = aw
	f = aw
	goto P
Q:
	m.StepsLeft = b - 1
	bK = Fn2179(m, ag, B, 160)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		F = A
		G = B
		H = i
		I = 0
		goto c
	}
	r = bK
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	C = base.B2i32(1073741823 < uint32(i))
	goto T
U:
	ay = 1
	az = i << (uint(ay) % 32)
	aC = az
	D = az | ay
	goto X
V:
	m.StepsLeft = b - 1
	bP = Fn359(m, i)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bQ = m.G1
	if bQ == aA {
		F = C
		G = r
		H = i
		I = aA
		goto c
	}
	aB = bP
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	bS = *(*int32)(unsafe.Add(a, _consts[74]))
	E = bS
	goto Z
aa:
	m.StepsLeft = b - 1
	bU = Fn5042(m, af, E, 4, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		F = E
		G = r
		H = D
		I = 2
		goto c
	}
	ah = bU
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2188(m, r)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		F = E
		G = r
		H = ah
		I = 3
		goto c
	}
	goto ad
ae:
	m.G0 = f + 16
	aD = ah
	goto e
s:
	if d == 10 {
		t = k
		ak = d
		J = n
		K = o
		L = p
		goto d
	}
	aE = 0
	aF = base.B2i32(d&1 == aE)
	if aF != aE {
		ai = aF
		goto t
	}
	if !(d < 0) {
		y = int32(uint32(d) >> 1)
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0 - d>>1
	y = -1
	goto a
u:
	m.StepsLeft = b - 1
	cb = Fn2680(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cc = m.G1
	if cc == aG {
		T = ai
		U = h
		V = l
		W = d
		X = n
		Y = o
		Z = p
		aa = aG
		goto b
	}
	aj = cb
	goto v
w:
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	aI = t + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t+128)))
	N = aK
	O = aI
	P = aJ
	Q = base.B2i32(aK == 2)
	goto x
y:
	aL = ci
	goto z
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(v == 2) != 0 {
		goto af
	}
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
	aS = P
ai:
	ao = aS
	goto B
af:
	aM = 0
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	R = c
	am = N
	aN = aM
ak:
	cs = m.G1
	if cs == 2 {
		goto al
	}
	aO = aM
am:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	u = aN
ao:
	cB = m.G1
	aQ = 0
	if base.B2i32(cB == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ap
	}
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
f:
	cP = m.G1
	if cP == 1 {
		T = N
		U = O
		V = P
		W = Q
		X = J
		Y = K
		Z = L
		aa = 2
		goto b
	}
	goto ag
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	cq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(al)+8))
	R = cp
	am = cq
	aN = cr
	goto ak
as:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = R
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = u
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	goto f
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aO = cy
	goto am
an:
	cA = m.G0
	aP = cA - 16
	m.G0 = aP
	u = aP
	goto ao
ap:
	aR = 1
	m.StepsLeft = b - 1
	Fn4573(m, u, am, aR)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aR {
		goto as
	}
	goto aq
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(R))) = c6
	cF = base.I32_div_s(cE, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_s(cF)
	m.G0 = u + 16
	goto f
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	aS = cR
	goto ai
C:
	S = N
	goto D
E:
	m.StepsLeft = b - 1
	cU = Fn4423(m, 1408, S, ao, 2)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		T = S
		U = O
		V = ao
		W = Q
		X = J
		Y = K
		Z = L
		aa = 3
		goto b
	}
	aT = cU
	goto F
G:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var o, g, y, e, p, h, J, K, L, aA, aB, aC, aD, aE, aF, aG int32
	var q, aH, aI, N, O, f, z, i, aJ, P, Q, r, aK, R, S, T int32
	var s, A, aL, U, aM, aN, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, V, a1, a2, W, a3, a4, a5, a6, a7, a8, X, a9 int32
	var ba, bb, bc, bd, Y, be, j, bf, Z, aa, ab, bg, bh, ac, ad, k int32
	var l, bi, ae, bj, af, bk, B, bl, ag, bm, ah, u, bn, v, ai, w int32
	var C, bo, aj, bp, bq, x, br, ak, al, D, E, F, G, H, I, bs int32
	var bt, bu, bv, bw, bx, d, by, bz, bA int32
	n = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	o = l0
	g = l1
	y = l2
	e = l3
	p = l4
	h = l5
	J = n
	K = n
	L = n
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	q = n
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	f = J
	z = K
	i = L
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	r = z
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	s = f
	A = r
m:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(q == U) != 0 {
		goto n
	}
	j = s
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	Z = A
q:
	aa = j
	ab = Z
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ac = aa
	ad = ab
t:
	k = ac
	l = ad
a:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	B = k
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	ai = g
	w = e
	C = h
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
	x = w
z:
	br = m.G1
	if br == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
d:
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
	o = ar
	g = az
	y = as
	e = at
	p = au
	h = av
	J = aw
	K = ax
	L = ay
	goto e
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = I
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	m.StepsLeft = b
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = aG
	goto g
h:
	aI = m.G0
	N = aI - 16
	m.G0 = N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	f = O
	z = base.B2i32(O&2176 == 0)
	i = N
	goto i
j:
	if z == 0 {
		goto C
	}
	if f&512 != 0 {
		goto D
	}
	r = base.B2i32(f&64 == 0)
	goto k
C:
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	k = P
	l = P
	goto a
D:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Q
	l = Q
	goto a
l:
	if r != 0 {
		goto E
	}
	S = r
	T = 10
F:
	s = T
	A = S
	goto m
E:
	R = base.B2i32(f&256 == 0)
	if f&256 == 0 {
		aa = f
		ab = R
		goto r
	}
	S = R
	T = 11
	goto F
n:
	aM = m.G1
	if aM == 2 {
		goto G
	}
	t = s
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = t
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
		D = g
		E = e
		F = h
		G = s
		H = A
		I = 0
		goto b
	}
	j = Y
	goto o
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	t = aS
	goto H
N:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + X
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = t
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + X
	Y = 0
	goto c
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn620(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	Y = W
	goto c
p:
	if j != 0 {
		k = j
		l = j
		goto a
	}
	Z = j
	goto q
s:
	bh = *(*int32)(unsafe.Add(a, uint32(h+48)))
	ac = 0
	ad = bh
	goto t
u:
	ae = 0
	m.StepsLeft = b - 1
	bj = Fn2302(m, o, y, e, p, h, l, k, ae, ae)
	a = m.M
	b = m.StepsLeft
	af = 1
	bk = m.G1
	if bk == af {
		D = g
		E = e
		F = h
		G = k
		H = l
		I = af
		goto b
	}
	B = bj
	goto v
w:
	ag = 4
	bm = *(*int32)(unsafe.Add(a, uint32(e+ag)))
	ah = 2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g+ah))))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B<<(uint(v)%32) | v
	*(*int32)(unsafe.Add(a, uint32(i))) = ((int32(uint32(u)>>5)|int32(uint32(u)>>(uint(ag)%32)))&16|int32(uint32(u)>>(uint(ah)%32))&55)<<(uint(v)%32) | v
	ai = u
	w = bn
	C = bm
	goto x
y:
	aj = 2
	m.StepsLeft = b - 1
	bp = Fn2247(m, o, w, C, 25, aj, i)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		D = ai
		E = w
		F = C
		G = B
		H = l
		I = aj
		goto b
	}
	x = bp
	goto z
A:
	ak = p + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = al
	*(*int32)(unsafe.Add(a, uint32(ak))) = x
	*(*int32)(unsafe.Add(a, uint32(al+4))) = x
	m.G0 = i + 16
	goto B
}
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, g, h, d int32
	var V, W, v, az, aA, aB, aC, aD, aE, aF, i, aG, aH, X, Y, aI int32
	var n, c, aJ, Z, aK, aa, E, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var G, ab, ac, aT, aU, aV, aW, aX, aY, aZ, H, a0, w, a1, a2, a3 int32
	var x, I, J, a4, ad, a5, a6, y, a7, a8, ae, a9, ba, af, ag, bb int32
	var bc, bd, be, bf, bg, K, bh, bi, bj, L, bk, e, bl, bm, bn, z int32
	var A, bo, N, bp, bq, j, br, ah, O, ai, P, Q, bs, bt, bu, o int32
	var k, aj, R, bv, B, bw, bx, by, S, bz, bA, bB, bC, ak, C, T int32
	var U, bD, al, bE, bF, D, bG, am, an, bH, p, q, r, s, t, bI int32
	var bJ, bK, bL, bM, bN, l, bO, bP, bQ int32
	_ = a8
	u = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	g = l0
	h = l1
	d = l2
	V = u
	W = u
	v = u
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	i = u
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	n = V
	c = W
j:
	aJ = m.G1
	if n != 0 {
		goto k
	}
	Z = 1
l:
	if Z != 0 {
		goto m
	}
	o = h
	k = d
	aj = n
	R = v
n:
	bv = m.G1
	if bv != 0 {
		goto o
	}
	B = c + 28
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto q
	}
	S = B
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	C = k
	T = S
	U = R
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 4) != 0 {
		goto u
	}
	D = C
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
a:
	bH = m.G1
	if bH == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = at
	h = ay
	d = au
	V = av
	W = aw
	v = ax
	goto f
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = t
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	i = aF
	goto h
i:
	aH = m.G0
	X = 32
	Y = aH - X
	m.G0 = Y
	aI = *(*int32)(unsafe.Add(a, uint32(d+X)))
	n = aI
	c = Y
	goto j
k:
	Z = aJ
	goto l
m:
	aK = m.G1
	aa = 0
	if base.B2i32(aK == aa)|base.B2i32(i == aa) != 0 {
		goto z
	}
	e = n
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	z = d
	A = v
C:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	j = z
E:
	br = m.G1
	if br == 0 {
		goto F
	}
	P = h
	Q = A
G:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
I:
	bu = m.G1
	if bu == 0 {
		goto a
	}
	o = P
	k = j
	aj = e
	R = Q
	goto n
z:
	E = 0
	aL = m.G1
	if aL == 2 {
		goto J
	}
	G = d
	ab = E
	ac = E
K:
	aT = m.G1
	if aT == 2 {
		goto L
	}
	H = E
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	x = G
	I = ab
	J = ac
O:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(H == ad) != 0 {
		goto P
	}
	y = x
Q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(H == 1) != 0 {
		goto R
	}
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bk = m.G1
	if bk == 1 {
		p = h
		q = d
		r = n
		s = v
		t = 0
		goto b
	}
	e = L
	goto A
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = aQ
	ab = aS
	ac = aR
	goto K
d:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ag
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	L = 0
	goto c
L:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	H = aZ
	goto M
N:
	w = *(*int32)(unsafe.Add(a, uint32(G+24)))
	if w != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(w+12)))
		a2 = *(*int32)(unsafe.Add(a, uint32(w+8)))
		a3 = *(*int32)(unsafe.Add(a, uint32(w+4)))
		x = a3
		I = a2
		J = a1
		goto O
	}
	L = 2
	goto c
P:
	m.StepsLeft = b - 1
	a5 = Fn4128(m, J, I, x)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		af = x
		ag = 0
		goto d
	}
	y = a5
	goto Q
R:
	m.StepsLeft = b - 1
	a8 = Fn3993(m, y)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a9 = m.G1
	if a9 == ae {
		af = y
		ag = ae
		goto d
	}
	goto S
T:
	L = y
	goto c
B:
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	z = bn >> 15
	A = bm
	goto C
D:
	N = 1
	m.StepsLeft = b - 1
	bp = Fn2247(m, g, z, A, 21, N, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == N {
		p = h
		q = z
		r = e
		s = A
		t = N
		goto b
	}
	j = bp
	goto E
F:
	ah = h + 12
	O = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = O
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	*(*int32)(unsafe.Add(a, uint32(O+4))) = j
	if e == 0 {
		goto a
	}
	ai = e & 3
	if ai != 0 {
		goto a
	}
	P = ai
	Q = O
	goto G
H:
	m.StepsLeft = b - 1
	Fn1499(m, g, e)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = P
		q = j
		r = e
		s = Q
		t = 2
		goto b
	}
	goto I
o:
	B = aj
	goto p
q:
	m.StepsLeft = b - 1
	bx = Fn2355(m, g, o, k, B)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = o
		q = k
		r = B
		s = R
		t = 3
		goto b
	}
	S = bx
	goto r
s:
	if S == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC<<(uint(ak)%32) | ak
	C = bB >> 15
	T = bA
	U = c + 16
	goto t
u:
	al = 1
	m.StepsLeft = b - 1
	bE = Fn2247(m, g, C, T, 23, al, U)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == al {
		p = o
		q = C
		r = T
		s = U
		t = 4
		goto b
	}
	D = bE
	goto v
w:
	am = o + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = an
	*(*int32)(unsafe.Add(a, uint32(am))) = D
	*(*int32)(unsafe.Add(a, uint32(an+4))) = D
	goto a
x:
	m.G0 = c + 32
	goto y
}
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var h, g, d, E, o, K, L, N, O, am, an, ao, ap, aq, ar, as int32
	var k, at, au, p, av, P, aw, ax, q, r, s, l, t, ay, Q, R int32
	var az, aA, n, aB, F, S, aC, aD, f, u, v, aE, G, aF, aG, i int32
	var aH, H, I, aI, T, aJ, aK, U, aL, aM, aN, J, w, aO, V, W int32
	var aP, aQ, x, aR, X, y, z, A, B, C, D, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	j = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	h = l0
	g = l1
	d = l2
	E = l3
	o = l4
	K = j
	L = j
	N = j
	O = j
c:
	am = m.G1
	if am == 2 {
		goto d
	}
	k = j
e:
	at = m.G1
	if at == 0 {
		goto f
	}
	q = o
	r = K
	s = L
	l = N
	t = O
g:
	ay = m.G1
	Q = 0
	if base.B2i32(ay == Q)|base.B2i32(k == Q) != 0 {
		goto h
	}
	n = r
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	f = q
	u = n
	v = s
k:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	i = u
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	I = v
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	U = g
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	J = U
	w = d
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 3) != 0 {
		goto t
	}
	x = w
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 36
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
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ad
	g = al
	d = ae
	E = af
	o = ag
	K = ah
	L = ai
	N = aj
	O = ak
	goto c
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 36
	m.StepsLeft = b
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	k = as
	goto e
f:
	au = m.G0
	p = au - 32
	m.G0 = p
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = av | 2048
	P = d + 20
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 3
	q = aw
	r = ax >> 15
	s = p + 16
	l = p
	t = P
	goto g
h:
	R = 1
	m.StepsLeft = b - 1
	az = Fn2247(m, h, r, q, 20, R, s)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == R {
		y = g
		z = d
		A = q
		B = r
		C = s
		D = 0
		goto a
	}
	n = az
	goto i
j:
	F = g + 12
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = S
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(S+4))) = n
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	f = F
	u = aC
	v = aD >> 15
	goto k
l:
	G = 1
	m.StepsLeft = b - 1
	aF = Fn2247(m, h, v, u, 37, G, l)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == G {
		y = g
		z = d
		A = f
		B = u
		C = v
		D = G
		goto a
	}
	i = aF
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(H+4))) = i
	I = H
	goto o
p:
	T = 1
	m.StepsLeft = b - 1
	aJ = Fn2328(m, h, g, E, T, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == T {
		y = g
		z = d
		A = f
		B = i
		C = I
		D = 2
		goto a
	}
	U = aJ
	goto q
r:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	J = aM >> 15
	w = aN
	goto s
t:
	V = 0
	W = 1
	m.StepsLeft = b - 1
	aP = Fn2281(m, h, J, w, 167, 5, V, W, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == W {
		y = J
		z = w
		A = f
		B = i
		C = I
		D = 3
		goto a
	}
	x = aP
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = X
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(X+4))) = x
	m.G0 = l + 32
	goto w
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aV, aW, aX, aY, aZ, c, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var O, P, u, v, al, am, an, ao, ap, a9, ba, bb, bc, bd, be, bf int32
	var f, bg, bh, aq, bi, bj, ar, as, bk, bl, w, j, x, y, Q, R int32
	var bm, at, bn, bo, bp, bq, br, bs, bt, au, bu, av, z, bv, bw, A int32
	var S, B, C, bx, D, T, by, aw, bz, bA, bB, bC, bD, bE, bF, U int32
	var bG, e, bH, ax, E, V, ay, W, X, az, bI, bJ, F, g, k, bK int32
	var bL, aA, bM, G, bN, l, bO, bP, bQ, H, bR, bS, bT, bU, bV, bW int32
	var aB, bX, bY, I, Y, bZ, b0, b1, b2, b3, b4, b5, b6, aC, b7, b8 int32
	var aD, b9, ca, cb, cc, cd, ce, cf, aE, cg, ch, ci, aF, cj, n, ck int32
	var aG, cl, cm, cn, co, cp, aH, cq, cr, h, aI, cs, ct, cu, cv, cw int32
	var cx, cy, Z, cz, aa, cA, cB, J, cC, aJ, cD, cE, ab, cF, cG, K int32
	var cH, aK, cI, cJ, ac, cK, cL, aL, aM, aN, cM, cN, cO, cP, cQ, cR int32
	var aO, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ad, c3, c4, c5 int32
	var ae, af, aP, c6, c7, c8, c9, da, db, dc, ag, dd, de, ah, df, dg int32
	var L, ai, dh, aQ, aR, di, dj, aj, dk, aS, dl, dm, aT, aU, dn, do int32
	var dp, dq, dr, ds, ak, dt, du, dv, dw, dx, N, dy, dz, dA, dB, o int32
	var p, q, r, s, t, dC, dD, dE, dF, dG, dH, d, dI, dJ, dK int32
	_, _ = bx, dz
	i = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	O = l0
	P = l1
	u = l2
	v = l3
	al = i
	am = i
	an = i
	ao = i
	ap = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	f = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	w = P
	j = al
	x = am
	y = an
	Q = ao
	R = ap
m:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(f == at) != 0 {
		goto n
	}
	e = w
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	F = u
	g = j
	k = y
q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	G = F
s:
	bN = m.G1
	if bN != 0 {
		goto t
	}
	l = base.B2i32(G != 2)
u:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	H = G
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	n = H
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	dx = m.G1
	if dx == 0 {
		goto F
	}
	N = n
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = a0
	P = a8
	u = a1
	v = a2
	al = a3
	am = a4
	an = a5
	ao = a6
	ap = a7
	goto i
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = t
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 36
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto k
l:
	bh = m.G0
	aq = bh - 16
	m.G0 = aq
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+60)))
	ar = P + 44
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(as+364)))
	w = bl
	j = as + 332
	x = aq
	y = bk
	Q = bj
	R = ar
	goto m
n:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	au = 0
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
N:
	by = m.G1
	aw = 0
	if base.B2i32(by == aw)|base.B2i32(au == aw) != 0 {
		goto O
	}
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bG = m.G1
	if bG == 1 {
		o = w
		p = u
		q = v
		r = j
		s = y
		t = 0
		goto a
	}
	e = U
	goto o
R:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	U = 0
	goto b
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	au = bt
	goto L
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(uint32(av) <= uint32(y)) {
		goto N
	}
	z = y - av
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	A = 0
	S = bv - 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(uint32(S-A)>>1) + A
	C = *(*int32)(unsafe.Add(a, uint32(bw+B<<2)))
	if C == z {
		goto T
	}
	bx = base.B2i32(uint32(C) < uint32(z))
	if uint32(C) < uint32(z) {
		goto U
	}
	D = A
V:
	if uint32(C) < uint32(z) {
		goto W
	}
	T = B - 1
X:
	if uint32(D) <= uint32(T) {
		A = D
		S = T
		goto S
	}
	U = D + w - 1
	goto b
T:
	U = w + B
	goto b
U:
	D = B + 1
	goto V
W:
	T = S
	goto X
O:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto R
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u+ax))))
	V = int32(uint32(E) >> (uint(ax) % 32))
	ay = V & 32
	if E&64 != 0 {
		goto Y
	}
	W = ay
Z:
	if E&256 != 0 {
		goto aa
	}
	X = W
ab:
	if E&512 != 0 {
		goto ac
	}
	az = X
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+304)))
	F = az | V&7
	g = bJ
	k = V
	goto q
Y:
	W = ay | 528
	goto Z
aa:
	X = W | 784
	goto ab
ac:
	az = X | 1040
	goto ad
r:
	m.StepsLeft = b - 1
	bL = Fn3407(m, v, F, g, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bM = m.G1
	if bM == aA {
		o = e
		p = F
		q = v
		r = g
		s = k
		t = aA
		goto a
	}
	G = bL
	goto s
t:
	l = v
	goto u
v:
	if l != 0 {
		N = G
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+60)))
	H = bQ
	goto w
x:
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	I = H
	Y = 3473
af:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	aC = 0
ah:
	if base.B2i32(bZ == 0)|base.B2i32(aC == 0) != 0 {
		goto ai
	}
	aD = I
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		o = e
		p = H
		q = l
		r = g
		s = k
		t = 2
		goto a
	}
	n = aF
	goto y
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	bY = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	I = bX
	Y = bY
	goto af
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = I
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	aF = 0
	goto c
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aC = b6
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn4807(m, I, Y, 2)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto al
	}
	aD = b7
	goto aj
ak:
	aF = aD
	goto c
z:
	aG = 0
	cl = m.G1
	if cl == 2 {
		goto am
	}
	h = Q
	aI = aG
an:
	cs = m.G1
	if cs == 2 {
		goto ao
	}
	Z = aG
ap:
	cz = m.G1
	if cz != 0 {
		goto aq
	}
	aa = base.B2i32(h == 2)
ar:
	cA = m.G1
	if cA == 0 {
		goto as
	}
	J = aa
at:
	cC = m.G1
	aJ = 0
	if base.B2i32(cC == aJ)|base.B2i32(Z == aJ) != 0 {
		goto au
	}
	ab = J
av:
	cF = m.G1
	if cF == 0 {
		goto aw
	}
	K = h
ax:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(Z == 1) != 0 {
		goto ay
	}
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	ac = K
d:
	cK = m.G1
	if cK == 0 {
		goto aB
	}
e:
	cV = m.G1
	if cV == 1 {
		o = e
		p = n
		q = l
		r = g
		s = k
		t = 3
		goto a
	}
	goto A
am:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	cr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	h = cq
	aI = cr
	goto an
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto e
ao:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	Z = cy
	goto ap
aq:
	aa = aI
	goto ar
as:
	if aa != 0 {
		ac = h
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, _consts[75]))
	J = cB
	goto at
au:
	m.StepsLeft = b - 1
	cD = Fn2825(m, h, J)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aL = h
		aM = J
		aN = 0
		goto f
	}
	ab = cD
	goto av
aw:
	if ab != 0 {
		ac = h
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, _consts[35]))
	K = cG
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16915236, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cI = m.G1
	if cI == aK {
		aL = K
		aM = ab
		aN = aK
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cL+60))) = ac
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	goto C
D:
	cY = m.G1
	if cY == 2 {
		goto aC
	}
	ae = O
	af = e
	aP = n
aD:
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	ag = 0
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	L = ae
	ai = aP
aH:
	dh = m.G1
	aQ = 0
	if base.B2i32(dh == aQ)|base.B2i32(ag == aQ) != 0 {
		goto aI
	}
	aj = L
aJ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ag == 1) != 0 {
		goto aK
	}
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
aN:
	dw = m.G1
	if dw == 1 {
		o = e
		p = n
		q = l
		r = g
		s = k
		t = 4
		goto a
	}
	goto E
aC:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = c3
	af = c4
	aP = c5
	goto aD
g:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aU
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	goto aN
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ag = dc
	goto aF
aG:
	de = m.G0
	ah = de - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = x
	m.StepsLeft = b - 1
	df = Fn2448(m, ae)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	L = df
	ai = dg
	goto aH
aI:
	aR = 0
	m.StepsLeft = b - 1
	di = Fn1015(m, 2, L, af, -1, aR, 16923467, ai)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aT = L
		aU = aR
		goto g
	}
	aj = di
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1138(m, aj)
	a = m.M
	b = m.StepsLeft
	aS = 1
	dl = m.G1
	if dl == aS {
		aT = aj
		aU = aS
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	dz = Fn2812(m, N)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = e
		p = N
		q = l
		r = g
		s = k
		t = 5
		goto a
	}
	goto I
J:
	m.G0 = x + 16
	m.StepsLeft = b
	return N
}
func Fn2432(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, ab, ac, v, ad, ae, af, ag, ah, ai, aj int32
	var w, ak, al, f, x, c, y, z, am, an, A, B, i, C, ao, j int32
	var ap, aq, D, E, F, G, k, l, H, n, g, o, I, p, ar, q int32
	var J, as, K, L, r, N, s, at, d, O, P, Q, R, t, au, S int32
	var T, h, u, av, U, aw, ax, ay, az, aA, aB, aC, V, aD, aE, aF int32
	var aG, aH int32
	e = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	v = e
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	w = e
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	u = v
i:
	av = m.G1
	U = 0
	if base.B2i32(av == U)|base.B2i32(w == U) != 0 {
		goto j
	}
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = ac
	goto e
m:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + V
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + V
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
	w = aj
	goto g
h:
	al = m.G0
	f = al - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&393216 != 0 {
		d = e
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		d = e
		goto b
	}
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(c+y)))
	am = *(*int32)(unsafe.Add(a, uint32(c+96)))
	an = *(*int32)(unsafe.Add(a, uint32(c+148)))
	A = int32(uint32(z+31)>>3)&536870908 + am<<(uint(y)%32) + (an+z)<<2 + 196
	B = *(*int32)(unsafe.Add(a, uint32(c+108)))
	if B != 0 {
		goto n
	}
	C = A
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if j != 0 {
		goto p
	}
	D = 0
q:
	E = *(*int32)(unsafe.Add(a, uint32(c+164)))
	F = *(*int32)(unsafe.Add(a, uint32(c+156)))
	G = *(*int32)(unsafe.Add(a, uint32(c+160)))
	k = *(*int32)(unsafe.Add(a, uint32(c+152)))
	l = D + (C + ao<<2) + (E+(F+(G+k)))<<3 + 4
	H = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if H == 0 {
		s = l
		goto c
	}
	if k == 0 {
		s = l
		goto c
	}
	n = 3
	g = l
	o = H + (G<<(uint(n)%32) + E<<(uint(n)%32) + F<<(uint(n)%32)) + 4
	I = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto s
	}
	r = g
t:
	N = I - 1
	if N != 0 {
		g = r
		o = o + 8
		I = N
		goto r
	}
	s = r
c:
	at = *(*int32)(unsafe.Add(a, uint32(c+168)))
	d = at<<3 + s
b:
	if x&262144 == 0 {
		h = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O == 0 {
		h = d
		goto a
	}
	P = d + 96
	Q = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if Q == 0 {
		h = P
		goto a
	}
	R = P
	t = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(t+8)))
	S = R + au + 12
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T != 0 {
		R = S
		t = T
		goto u
	}
	h = S
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	u = f
	goto i
n:
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if 89478486 <= i {
		goto v
	}
	C = A + i*24 + 4
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	D = (ap-aq)<<2 + 24
	goto q
s:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if ar != 0 {
		goto w
	}
	L = g
x:
	r = L + 4
	goto t
w:
	q = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = q + 4
	as = *(*int32)(unsafe.Add(a, uint32(q+(p+4))))
	if as != 0 {
		q = J
		goto y
	}
	K = 4
	L = g + (J-K)&-4 + K
	goto x
j:
	m.StepsLeft = b - 1
	Fn1107(m, 16863225, u)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto m
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aB, aC, aD, aE, aF, s, aG, aH, aI, aJ, i, f, K, L, aK int32
	var aL, aM, aN, aO, aP, aQ, g, aR, aS, N, O, P, Q, c, aT, d int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, y, R int32
	var S, T, U, a8, V, W, z, X, Y, a9, Z, ba, h, A, j, B int32
	var bb, aa, bc, bd, be, bf, bg, bh, bi, k, bj, bk, bl, bm, bn, bo int32
	var bp, ab, bq, ac, t, br, ad, ae, bs, bt, af, bu, bv, bw, bx, by int32
	var bz, ag, bA, bB, bC, bD, bE, ah, bF, e, bG, ai, bH, aj, bI, bJ int32
	var bK, bL, bM, C, bN, bO, bP, u, D, ak, bQ, bR, bS, bT, bU, bV int32
	var bW, al, bX, bY, E, bZ, am, an, b0, b1, ao, b2, b3, b4, b5, b6 int32
	var b7, b8, F, b9, ca, cb, ap, aq, cc, G, cd, v, ce, l, cf, ar int32
	var cg, ch, ci, H, cj, I, ck, as, cl, cm, cn, co, cp, at, cq, cr int32
	var n, au, cs, ct, cu, cv, cw, cx, cy, av, cz, cA, J, cB, aw, cC int32
	var cD, ax, cE, cF, cG, cH, cI, cJ, cK, ay, cL, cM, cN, az, cO, aA int32
	var o, cP, cQ, cR, cS, cT, p, q, r, cU, cV, cW, cX, cY, cZ, w int32
	var c0, c1, c2 int32
	_ = cR
	x = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	i = l0
	f = l1
	K = x
	L = x
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	g = x
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	h = i
	A = f
	j = K
	B = L
l:
	bb = m.G1
	aa = 0
	if base.B2i32(bb == aa)|base.B2i32(g == aa) != 0 {
		goto m
	}
	e = A
n:
	bG = m.G1
	if e != 0 {
		goto o
	}
	ai = 1
p:
	if ai != 0 {
		goto q
	}
	v = h
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	l = v
t:
	cf = m.G1
	if l != 0 {
		goto u
	}
	ar = 1
v:
	if ar != 0 {
		goto w
	}
	I = l
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	aA = I
z:
	o = aA
b:
	cP = m.G1
	if cP == 0 {
		goto A
	}
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
D:
	cT = m.G1
	if cT == 0 {
		goto E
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
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = aG
	f = aH
	K = aJ
	L = aI
	goto h
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = r
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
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
	g = aQ
	goto j
k:
	aS = m.G0
	N = aS - 16
	m.G0 = N
	if f == 0 {
		z = i
		goto c
	}
	O = f & 7
	if 8 <= uint32(f) {
		goto F
	}
	S = i
G:
	T = S
	U = O
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	V = *(*int32)(unsafe.Add(a, uint32(a8+112)))
	W = U - 1
	if W != 0 {
		T = V
		U = W
		goto H
	}
	z = V
c:
	X = *(*int32)(unsafe.Add(a, uint32(z+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+104)))
	a9 = *(*int32)(unsafe.Add(a, uint32(X+148)))
	Z = a9 + (l2 ^ -1)
	ba = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	h = ba
	A = Y
	j = N
	B = Z
	goto l
F:
	P = i
	Q = f & -8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 8
	aT = *(*int32)(unsafe.Add(a, uint32(P+c)))
	d = 112
	aU = *(*int32)(unsafe.Add(a, uint32(aT+d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+d)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+c)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+c)))
	y = *(*int32)(unsafe.Add(a, uint32(a7+d)))
	R = Q - c
	if R != 0 {
		P = y
		Q = R
		goto I
	}
	if O == 0 {
		z = y
		goto c
	}
	S = y
	goto G
m:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	k = h
K:
	bj = m.G1
	if bj == 2 {
		goto L
	}
	ab = 0
M:
	bq = m.G1
	if bq == 0 {
		goto N
	}
	t = k
O:
	br = m.G1
	ad = 0
	if base.B2i32(br == ad)|base.B2i32(ab == ad) != 0 {
		goto P
	}
	af = t
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		p = h
		q = A
		r = 0
		goto a
	}
	e = ah
	goto n
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = bi
	goto K
S:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ae
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + ag
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = t
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + ag
	ah = 0
	goto d
L:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ab = bp
	goto M
N:
	if 170 < uint32(k) {
		goto T
	}
	ac = k
U:
	t = ac
	goto O
T:
	ac = int32(uint32(k) >> 4)
	goto U
P:
	ae = 0
	m.StepsLeft = b - 1
	bs = Fn4333(m, t, ae)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto S
	}
	af = bs
	goto Q
R:
	ah = af
	goto d
o:
	ai = bG
	goto p
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
	G = h
W:
	cd = m.G1
	if cd == 0 {
		o = G
		goto b
	}
	v = G
	goto r
V:
	aj = 0
	bI = m.G1
	if bI == 2 {
		goto X
	}
	u = 16885977
	D = 1
	ak = aj
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	al = aj
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	E = ak
ac:
	bZ = m.G1
	am = 0
	if base.B2i32(bZ == am)|base.B2i32(al == am) != 0 {
		goto ad
	}
	ao = u
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = 1
	cc = m.G1
	if cc == aq {
		p = h
		q = e
		r = aq
		goto a
	}
	G = ap
	goto W
X:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	u = bN
	D = bO
	ak = bP
	goto Y
ag:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = an
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(F))) = u
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ap = 0
	goto e
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	al = bW
	goto aa
ab:
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	E = bY
	goto ac
ad:
	an = 0
	m.StepsLeft = b - 1
	b0 = Fn4007(m, E, u, D, an)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ag
	}
	ao = b0
	goto ae
af:
	ap = ao
	goto e
s:
	l = base.B2i32(v&14 == 0) & base.B2i32(170 < uint32(v))
	goto t
u:
	ar = cf
	goto v
w:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 2) != 0 {
		goto ah
	}
	H = l
ai:
	cj = m.G1
	if cj == 0 {
		o = H
		goto b
	}
	I = H
	goto x
ah:
	m.StepsLeft = b - 1
	ch = Fn4105(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		p = l
		q = e
		r = 2
		goto a
	}
	H = ch
	goto ai
y:
	as = 0
	cl = m.G1
	if cl == 2 {
		goto aj
	}
	n = e
	au = as
ak:
	cs = m.G1
	if cs == 2 {
		goto al
	}
	av = as
am:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	J = au
ao:
	cB = m.G1
	aw = 0
	if base.B2i32(cB == aw)|base.B2i32(av == aw) != 0 {
		goto ap
	}
	ax = n
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		p = I
		q = e
		r = 3
		goto a
	}
	aA = az
	goto z
aj:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	cr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	n = cq
	au = cr
	goto ak
as:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = n
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = J
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	az = 0
	goto f
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	av = cy
	goto am
an:
	m.StepsLeft = b - 1
	cA = Fn2806(m, n)
	a = m.M
	b = m.StepsLeft
	J = cA
	goto ao
ap:
	m.StepsLeft = b - 1
	cC = Fn4012(m, J, n)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto as
	}
	ax = cC
	goto aq
ar:
	az = ax
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	goto B
C:
	m.StepsLeft = b - 1
	cR = Fn3921(m, o, 16861661, j)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		p = o
		q = e
		r = 4
		goto a
	}
	goto D
E:
	m.G0 = j + 16
	m.StepsLeft = b
	return o
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, aM, e, g, af int32
	var ag, Q, A, aN, aO, aP, aQ, aR, aS, aT, i, aU, B, C, aV, ah int32
	var aW, j, R, aX, S, ai, aY, aj, l, D, n, b, d, f, aZ, E int32
	var F, a0, ak, T, U, a1, al, a2, a3, am, V, o, a4, an, ao, G int32
	var a5, H, a6, I, a7, a8, ap, a9, W, ba, aq, bb, ar, as, at, J int32
	var p, q, bc, bd, be, X, bf, r, K, L, N, O, P, bg, au, av int32
	var bh, bi, Y, Z, aa, ab, ac, ad, bj, aw, bk, bl, bm, bn, bo, bp int32
	var bq, ax, br, bs, bt, bu, bv, bw, bx, ay, by, bz, ae, bA, az, aA int32
	var bB, bC, bD, bE, bF, bG, bH, aB, bI, bJ, bK, bL, bM, bN, bO, s int32
	var t, u, v, w, x, y, bP, bQ, bR, bS, bT, bU, k, bV, bW, bX int32
	z = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = l0
	g = l1
	af = l2
	ag = z
	Q = z
	A = z
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	i = z
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	B = af
	C = ag
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	l = e
	D = g
	n = B
	b = C
	d = Q
	f = A
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	E = l
	F = D
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	U = E
q:
	a1 = m.G1
	al = 0
	if base.B2i32(a1 == al)|base.B2i32(i == al) != 0 {
		goto r
	}
	am = F
s:
	V = U
	o = am
b:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	ao = V
	G = o
u:
	a5 = m.G1
	if a5 != 0 {
		goto v
	}
	H = base.B2i32(b&1 == 0)
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	I = H
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	W = I
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	aq = W
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	as = aq
	at = n
E:
	J = as
	p = G
	q = at
c:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	X = J
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	r = X
	K = p
	L = q
	N = b
	O = d
	P = f
d:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	Y = r
	Z = K
	aa = L
	ab = N
	ac = O
	ad = P
e:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	bO = m.G1
	if bO == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aH
	g = aM
	af = aI
	ag = aJ
	Q = aK
	A = aL
	goto g
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = y
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	m.StepsLeft = c
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto i
j:
	B = 1
	C = base.B2i32(e <= 0)
	goto k
l:
	if C != 0 {
		r = e
		K = g
		L = B
		N = C
		O = Q
		P = A
		goto d
	}
	ah = 2
	if e != 1 {
		goto O
	}
	j = B
	R = ah
P:
	if uint32(e) <= uint32(j) {
		S = ah
		ai = j
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j<<2+g)))
	S = aX
	ai = j + 1
Q:
	if ai != e {
		r = e
		K = g
		L = j
		N = R
		O = S
		P = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = 2
	l = e - aj
	D = -1
	n = aj
	b = R
	d = S
	f = aY
	goto m
O:
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	j = 2
	R = aW
	goto P
n:
	switch l {
	case 0:
		ao = l
		G = D
		goto u
	case 1:
	default:
		J = l
		p = D
		q = n
		goto c
	}
	E = base.B2i32(d == 2)
	F = -1
	goto o
p:
	if E != 0 {
		V = E
		o = F
		goto b
	}
	ak = 0
	T = base.B2i32(d&1 == ak)
	if T != ak {
		U = T
		goto q
	}
	V = T
	o = d >> 1
	goto b
r:
	m.StepsLeft = c - 1
	a2 = Fn2657(m, d)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		s = U
		t = F
		u = n
		v = b
		w = d
		x = f
		y = 0
		goto a
	}
	am = a2
	goto s
t:
	an = base.B2i32(b != 2)
	if b != 2 {
		J = an
		p = o
		q = b
		goto c
	}
	Y = an
	Z = o
	aa = b
	ab = b
	ac = d
	ad = f
	goto e
v:
	H = ao
	goto w
x:
	if H != 0 {
		aq = H
		goto C
	}
	I = b >> 1
	goto y
z:
	m.StepsLeft = c - 1
	a8 = Fn2536(m, f, 2, I)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a9 = m.G1
	if a9 == ap {
		s = I
		t = G
		u = n
		v = b
		w = d
		x = f
		y = ap
		goto a
	}
	W = a8
	goto A
B:
	m.StepsLeft = c
	return W
D:
	ar = base.B2i32(b == 2)
	if b == 2 {
		Y = ar
		Z = G
		aa = b
		ab = b
		ac = d
		ad = f
		goto e
	}
	as = ar
	at = b
	goto E
F:
	m.StepsLeft = c - 1
	bd = Fn2536(m, f, q, p)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		s = J
		t = p
		u = q
		v = b
		w = d
		x = f
		y = 2
		goto a
	}
	X = bd
	goto G
H:
	m.StepsLeft = c
	return X
I:
	au = 1
	av = 3
	m.StepsLeft = c - 1
	Fn4903(m, r, au, av)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == au {
		s = r
		t = K
		u = L
		v = N
		w = O
		x = P
		y = av
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aw = 0
	bk = m.G1
	if bk == 2 {
		goto R
	}
	ax = aw
S:
	br = m.G1
	if br == 2 {
		goto T
	}
	ay = aw
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	ae = ax
W:
	bA = m.G1
	az = 0
	if base.B2i32(bA == az)|base.B2i32(ay == az) != 0 {
		goto X
	}
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
aa:
	bN = m.G1
	if bN == 1 {
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = 4
		goto a
	}
	goto M
R:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ax = bq
	goto S
ab:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + aB
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + aB
	goto aa
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ay = bx
	goto U
V:
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = bz
	goto W
X:
	aA = 0
	m.StepsLeft = c - 1
	Fn1016(m, ae, 16860618, aA)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, c, l int32
	var n, o, w, p, L, al, am, an, ao, ap, aq, ar, q, as, at, N int32
	var e, au, O, av, aw, ax, ay, az, r, aA, aB, aC, aD, s, x, y int32
	var z, aE, aF, aG, aH, aI, aJ, aK, aL, P, Q, aM, aN, R, aO, aP int32
	var aQ, aR, aS, aT, aU, t, aV, aW, aX, S, aY, d, aZ, a0, A, h int32
	var T, i, j, U, V, k, a1, B, C, u, a2, W, a3, a4, v, a5 int32
	var X, a6, a7, Y, a8, a9, D, E, ba, bb, bc, F, G, H, I, J int32
	var bd, be, bf, bg, bh, bi, g, bj, bk, bl int32
	K = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	c = l0
	l = l1
	n = l2
	o = l3
	w = l4
	p = l5
	L = K
h:
	al = m.G1
	if al == 2 {
		goto i
	}
	q = K
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	e = L
l:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(q == O) != 0 {
		goto m
	}
	d = o
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	B = c
	C = l
	u = n
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	v = B
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	Y = v
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	D = Y
	E = C
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ae
	l = ak
	n = af
	o = ag
	w = ah
	p = ai
	L = aj
	goto h
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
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
	q = ar
	goto j
k:
	at = m.G0
	N = at - 32
	m.G0 = N
	e = N
	goto l
m:
	av = m.G1
	if av == 2 {
		goto B
	}
	s = c
	x = l
	y = n
	z = o
C:
	aE = m.G1
	aF = m.G1
	if aF == 2 {
		goto D
	}
	P = 0
E:
	if base.B2i32(aE == 0)|base.B2i32(P == 0) != 0 {
		goto F
	}
	R = s
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G1
	if aY == 1 {
		F = c
		G = l
		H = n
		I = o
		J = 0
		goto c
	}
	d = S
	goto n
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aA
	x = aB
	y = aC
	z = aD
	goto C
I:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	S = 0
	goto d
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto E
F:
	Q = 1
	m.StepsLeft = b - 1
	aM = Fn4948(m, s, x, y, z, Q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == Q {
		goto I
	}
	R = aM
	goto G
H:
	S = R
	goto d
o:
	a0 = base.B2i32(c == 0)
	if c == 0 {
		h = a0
		goto e
	}
	A = c & 3
	if A != 0 {
		h = A
		goto e
	}
	i = A
	j = c + 4
a:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	k = d + 4
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(U == a1)
	C = i
	u = U
	goto p
e:
	switch c {
	case 0:
		i = h
		j = 17863916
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
	T = 17865128
M:
	i = h
	j = T
	goto a
K:
	i = h
	j = 17863912
	goto a
J:
	i = h
	j = 17863908
	goto a
L:
	T = 17863836
	goto M
f:
	switch d {
	case 0:
		k = 17863916
		goto b
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if d&1 != 0 {
		goto P
	}
	V = 17865128
Q:
	k = V
	goto b
O:
	k = 17863912
	goto b
N:
	k = 17863908
	goto b
P:
	V = 17863836
	goto Q
q:
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = u
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
		a4 = *(*int32)(unsafe.Add(a, _consts[63]))
		v = a4
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(w+8)))
	a3 = base.B2i32(W == 0)
	if W == 0 {
		Y = a3
		goto v
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b - 1
	Fn1016(m, v, 16851483, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		F = v
		G = C
		H = u
		I = d
		J = X
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	a9 = *(*int32)(unsafe.Add(a, _consts[63]))
	D = a9
	E = e + 16
	goto x
y:
	m.StepsLeft = b - 1
	Fn1016(m, D, 16800649, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = D
		G = E
		H = u
		I = d
		J = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, ay, az, x, f, s int32
	var X, y, z, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, Y, d, aJ int32
	var Z, aK, aL, c, aM, aN, A, h, e, aO, aP, aa, aQ, ab, aR, aS int32
	var B, aT, C, aU, ac, aV, D, E, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var F, a4, a5, a6, a7, a8, a9, ba, bb, ad, bc, bd, ae, be, bf, bg int32
	var bh, bi, bj, af, bk, bl, bm, bn, bo, ag, bp, N, bq, j, t, br int32
	var bs, k, G, bt, O, bu, H, u, v, bv, bw, bx, by, bz, bA, I int32
	var bB, bC, bD, bE, J, P, Q, R, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var ah, ai, bN, bO, aj, bP, bQ, bR, bS, bT, bU, bV, K, bW, bX, bY int32
	var ak, bZ, S, b0, b1, L, T, U, V, b2, al, am, an, ao, b3, b4 int32
	var W, b5, b6, b7, l, n, o, p, q, b8, b9, ca, cb, cc, cd, r int32
	var ce, cf, cg int32
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	x = l0
	f = l1
	s = l2
	X = w
	y = w
	z = w
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	g = w
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	d = X
l:
	aJ = m.G1
	Z = 0
	if base.B2i32(aJ == Z)|base.B2i32(g == Z) != 0 {
		goto m
	}
	c = x
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	A = s
	h = y
	e = z
p:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	ab = A
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	B = ab
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	C = B
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	E = C
x:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	N = c
z:
	bq = m.G1
	if bq == 0 {
		k = N
		G = E
		goto b
	}
	j = N
	t = E
c:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	k = j
	G = t
b:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	H = k
	u = G
	v = h
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	S = H
F:
	b0 = m.G1
	if b0 == 0 {
		goto G
	}
H:
	L = S
	T = u
	U = v
	V = e
d:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
	al = L
	am = T
	an = U
	ao = V
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	W = al
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+20))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = au
	f = az
	s = av
	X = aw
	y = ax
	z = ay
	goto h
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = q
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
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
	g = aG
	goto j
k:
	aI = m.G0
	Y = aI - 16
	m.G0 = Y
	d = Y
	goto l
m:
	m.StepsLeft = b - 1
	aK = Fn2581(m, x, f)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		l = x
		n = s
		o = y
		p = z
		q = 0
		goto a
	}
	c = aK
	goto n
o:
	if s != 0 {
		L = c
		T = s
		U = y
		V = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(f+28)))
	A = aN
	h = d + 4
	e = d + 8
	goto p
q:
	m.StepsLeft = b - 1
	aP = Fn3954(m, A, h, e)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aQ = m.G1
	if aQ == aa {
		l = c
		n = A
		o = h
		p = e
		q = aa
		goto a
	}
	ab = aP
	goto r
s:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	B = base.B2i32(aS != 1)
	goto t
u:
	if B != 0 {
		k = c
		G = B
		goto b
	}
	C = base.B2i32(c == 0)
	goto v
w:
	if C != 0 {
		j = c
		t = C
		goto c
	}
	ac = c & 3
	if ac != 0 {
		j = c
		t = ac
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	D = aV&31 - 2
	switch D {
	case 0, 1:
		k = c
		G = D
		goto b
	default:
		j = c
		t = D
		goto c
	case 3:
	}
	E = D
	goto x
y:
	aX = m.G1
	if aX == 2 {
		goto P
	}
	F = c
Q:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto R
	}
	ad = 0
S:
	if base.B2i32(a4 == 0)|base.B2i32(ad == 0) != 0 {
		goto T
	}
	ae = F
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		l = c
		n = E
		o = h
		p = e
		q = 2
		goto a
	}
	N = ag
	goto z
P:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	F = a3
	goto Q
W:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + af
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = F
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + af
	ag = 0
	goto e
R:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto S
T:
	m.StepsLeft = b - 1
	bc = Fn3979(m, F)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto W
	}
	ae = bc
	goto U
V:
	ag = ae
	goto e
A:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		l = j
		n = t
		o = h
		p = e
		q = 3
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	O = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if O == 0 {
		L = k
		T = O
		U = h
		V = e
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, _consts[76]))
	H = bu
	u = O
	v = d + 12
	goto D
E:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	J = u
	P = H
	Q = 1
	R = v
Y:
	bF = m.G1
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	ah = 0
aa:
	if base.B2i32(bF == 0)|base.B2i32(ah == 0) != 0 {
		goto ab
	}
	aj = J
ac:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		l = H
		n = u
		o = v
		p = e
		q = 4
		goto a
	}
	S = ak
	goto F
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	bC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bB
	P = bC
	Q = bD
	R = bE
	goto Y
ae:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = R
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	ak = 0
	goto f
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ah = bM
	goto aa
ab:
	ai = 1
	m.StepsLeft = b - 1
	bN = Fn4948(m, J, P, Q, R, ai)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ai {
		goto ae
	}
	aj = bN
	goto ac
ad:
	ak = aj
	goto f
G:
	b1 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if b1 == 0 {
		al = S
		am = u
		an = v
		ao = e
		goto J
	}
	goto H
I:
	m.G0 = d + 16
	m.StepsLeft = b
	return L
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16823905
	b4 = *(*int32)(unsafe.Add(a, _consts[63]))
	W = b4
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, W, 16800678, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = W
		n = am
		o = an
		p = ao
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, e, O, B, l int32
	var n, aO, aP, aQ, aR, aS, aT, aU, d, aV, ah, aW, aX, r, aY, ai int32
	var aZ, a0, aj, a1, P, a2, c, a3, ak, s, t, a4, al, am, an, u int32
	var C, Q, D, a5, a6, a7, R, a8, S, ao, ap, T, U, V, W, X int32
	var a9, aq, v, E, Y, ba, w, bb, F, bc, bd, be, Z, bf, x, G int32
	var bg, ar, as, at, o, H, aa, I, bh, bi, bj, ab, bk, ac, au, av int32
	var ad, aw, ax, ay, az, y, J, K, L, z, bl, bm, bn, ae, bo, N int32
	var aA, af, aB, aC, bp, ag, bq, br, bs, aD, bt, f, g, h, i, j int32
	var k, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	p = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	e = l0
	O = p
	B = p
	l = p
	n = p
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	d = p
f:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(d == ah) != 0 {
		goto g
	}
	r = O
h:
	aY = m.G1
	if r != 0 {
		goto i
	}
	ai = 1
j:
	if ai != 0 {
		goto k
	}
	c = e
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	s = r
	t = B
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	am = s
	an = n
p:
	u = am
	C = t
	Q = l
	D = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	R = Q
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	U = u
	V = C
	W = R
	X = D
u:
	a9 = m.G1
	if a9 == 0 {
		y = c
		J = U
		K = V
		L = W
		z = X
		goto b
	}
	aq = U
	v = V
	E = W
	Y = X
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	w = base.B2i32(-5 < v)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = v
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	Z = c
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	x = Z
	G = F
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	as = w
	at = Y
F:
	o = as
	H = G
	aa = E
	I = at
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	ab = aa
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	aw = o
	ax = H
	ay = ab
	az = I
K:
	y = x
	J = aw
	K = ax
	L = ay
	z = az
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	ae = y
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	N = ae
	aA = J
	af = K
	aB = L
	aC = z
O:
	bp = m.G1
	if bp != 0 {
		goto P
	}
	ag = af - 5
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	aD = N
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e = aJ
	O = aK
	B = aL
	l = aN
	n = aM
	goto d
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = k
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	d = aU
	goto f
g:
	m.StepsLeft = b - 1
	aW = Fn2533(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = e
		g = O
		h = B
		i = l
		j = n
		k = 0
		goto a
	}
	r = aW
	goto h
i:
	ai = aY
	goto j
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	P = e
V:
	a2 = m.G1
	if a2 == 0 {
		goto W
	}
	c = P
	goto l
U:
	m.StepsLeft = b - 1
	a0 = Fn2585(m, 0, e)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		f = e
		g = r
		h = B
		i = l
		j = n
		k = aj
		goto a
	}
	P = a0
	goto V
W:
	m.StepsLeft = b
	return P
m:
	ak = base.I32_extend8_s(r)
	s = base.B2i32(ak <= 0)
	t = ak
	goto n
o:
	if s != 0 {
		aq = s
		v = t
		E = l
		Y = n
		goto v
	}
	if 4 < uint32(t) {
		N = c
		aA = s
		af = t
		aB = l
		aC = n
		goto O
	}
	al = 0
	am = al
	an = al
	goto p
r:
	m.StepsLeft = b - 1
	a6 = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = c
		g = u
		h = C
		i = Q
		j = D
		k = 2
		goto a
	}
	R = a6
	goto s
t:
	S = R << (uint(u) % 32)
	ao = int32(int64(S) | int64(D))
	ap = u + 8
	T = C - 1
	if T != 0 {
		u = ap
		C = T
		Q = S
		D = ao
		goto q
	}
	U = ap
	V = T
	W = S
	X = ao
	goto u
w:
	w = aq
	goto x
y:
	if w != 0 {
		x = c
		G = v
		goto D
	}
	F = v + 5
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn2585(m, F, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		f = c
		g = w
		h = F
		i = E
		j = Y
		k = 3
		goto a
	}
	Z = bd
	goto B
C:
	m.StepsLeft = b
	return Z
E:
	ar = -1
	if 0 <= G {
		y = x
		J = w
		K = G
		L = E
		z = ar
		goto b
	}
	as = 0
	at = ar
	goto F
H:
	m.StepsLeft = b - 1
	bi = Fn2533(m, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = x
		g = o
		h = H
		i = aa
		j = I
		k = 4
		goto a
	}
	ab = bi
	goto I
J:
	ac = ab << (uint(o) % 32)
	au = int32(int64(ac) | int64(int32(int64(int32(255)<<(uint(o)%32))^int64(int32(-1)))&I))
	av = o + 8
	ad = H + 1
	if ad != 0 {
		o = av
		H = ad
		aa = ac
		I = au
		goto G
	}
	aw = av
	ax = ad
	ay = ac
	az = au
	goto K
L:
	m.StepsLeft = b - 1
	bm = Fn2585(m, z, y)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = y
		g = J
		h = K
		i = L
		j = z
		k = 5
		goto a
	}
	ae = bm
	goto M
N:
	m.StepsLeft = b
	return ae
P:
	ag = af
	goto Q
R:
	m.StepsLeft = b - 1
	br = Fn2585(m, ag, N)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = N
		g = aA
		h = ag
		i = aB
		j = aC
		k = 6
		goto a
	}
	aD = br
	goto S
T:
	m.StepsLeft = b
	return aD
}
func Fn2584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, aL, aM, c, ae, q int32
	var A, j, af, aN, aO, aP, aQ, aR, aS, aT, k, aU, ag, ah, J, r int32
	var aV, ai, aW, aX, s, aY, aj, B, l, aZ, a0, ak, al, am, t, C int32
	var D, K, a1, a2, an, a3, L, a4, N, ao, ap, O, P, Q, R, S int32
	var a5, aq, ar, d, E, a6, as, at, a7, au, av, n, F, G, T, a8 int32
	var a9, ba, U, bb, V, aw, ax, W, X, Y, Z, aa, bc, ay, az, ab int32
	var aA, bd, aB, o, e, f, g, be, bf, H, I, bg, bh, bi, ac, bj int32
	var bk, bl, ad, bm, bn, bo, u, v, w, x, y, z, bp, bq, br, bs int32
	var bt, bu, p, bv, bw, bx int32
	h = 0
	aC = m.G1
	if aC == 2 {
		goto c
	}
	c = l0
	ae = h
	q = h
	A = h
	j = h
	af = h
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	k = h
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	J = ae
	r = af
h:
	aV = m.G1
	ai = 0
	if base.B2i32(aV == ai)|base.B2i32(k == ai) != 0 {
		goto i
	}
	s = J
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	B = s
	l = A
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	al = B
	am = q
n:
	t = al
	C = am
	D = l
	K = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	L = K
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	P = t
	Q = C
	R = D
	S = L
s:
	a5 = m.G1
	if a5 == 0 {
		o = P
		e = Q
		f = R
		g = S
		goto a
	}
	aq = P
	ar = Q
	d = R
	E = S
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	au = aq
	av = ar
v:
	n = au
	F = av
	G = d
	T = E
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	U = T
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	X = n
	Y = F
	Z = G
	aa = U
A:
	bc = m.G1
	if bc == 0 {
		o = X
		e = Y
		f = Z
		g = aa
		goto a
	}
	ay = X
	az = Y
	ab = Z
	aA = aa
B:
	bd = m.G1
	if bd != 0 {
		goto C
	}
	aB = ab - 5
D:
	o = ay
	e = aB
	f = ab
	g = aA
a:
	be = m.G1
	if be == 0 {
		goto E
	}
	H = c
	I = o
F:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	ac = H
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	ad = ac
J:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aH
	ae = aI
	q = aJ
	A = aK
	j = aM
	af = aL
	goto d
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = z
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	m.StepsLeft = b
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	k = aT
	goto f
g:
	ag = m.G0
	ah = ag - 16
	m.G0 = ah
	J = ag
	r = ah
	goto h
i:
	m.StepsLeft = b - 1
	aW = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = c
		v = J
		w = q
		x = A
		y = j
		z = 0
		goto b
	}
	s = aW
	goto j
k:
	if s != 0 {
		aj = base.I32_extend8_s(s)
		B = base.B2i32(aj <= 0)
		l = aj
		goto l
	}
	o = s
	e = 0
	f = A
	g = j
	goto a
m:
	if B != 0 {
		aq = B
		ar = q
		d = l
		E = j
		goto t
	}
	a0 = base.B2i32(4 < uint32(l))
	if 4 < uint32(l) {
		ay = a0
		az = q
		ab = l
		aA = j
		goto B
	}
	ak = 0
	al = ak
	am = ak
	goto n
p:
	m.StepsLeft = b - 1
	a2 = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	a3 = m.G1
	if a3 == an {
		u = c
		v = t
		w = C
		x = D
		y = K
		z = an
		goto b
	}
	L = a2
	goto q
r:
	N = L << (uint(t) % 32)
	ao = int32(int64(N) | int64(C))
	ap = t + 8
	O = D - 1
	if O != 0 {
		t = ap
		C = ao
		D = O
		K = N
		goto o
	}
	P = ap
	Q = ao
	R = O
	S = N
	goto s
u:
	as = base.B2i32(-5 < d)
	if as == 0 {
		goto N
	}
	at = -1
	a7 = base.B2i32(0 <= d)
	if 0 <= d {
		o = a7
		e = at
		f = d
		g = E
		goto a
	}
	au = 0
	av = at
	goto v
N:
	o = as
	e = d + 5
	f = d
	g = E
	goto a
x:
	m.StepsLeft = b - 1
	a9 = Fn2533(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		u = c
		v = n
		w = F
		x = G
		y = T
		z = 2
		goto b
	}
	U = a9
	goto y
z:
	V = U << (uint(n) % 32)
	aw = int32(int64(V) | int64(int32(int64(int32(255)<<(uint(n)%32))^int64(int32(-1)))&F))
	ax = n + 8
	W = G + 1
	if W != 0 {
		n = ax
		F = aw
		G = W
		T = V
		goto w
	}
	X = ax
	Y = aw
	Z = W
	aa = V
	goto A
C:
	aB = az
	goto D
E:
	bf = *(*int32)(unsafe.Add(a, uint32(c+20)))
	H = bf
	I = r + 12
	goto F
G:
	m.StepsLeft = b - 1
	bh = Fn3944(m, H, e, I)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		u = H
		v = I
		w = e
		x = f
		y = g
		z = 3
		goto b
	}
	ac = bh
	goto H
I:
	if ac == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[6]))
		ad = bl
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.G0 = r + 16
	m.StepsLeft = b
	return bk
K:
	m.StepsLeft = b - 1
	Fn1016(m, ad, 16823474, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		u = ad
		v = I
		w = e
		x = f
		y = g
		z = 4
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aW, aX, aY, aZ, a0, i, a1, a2, a3, a4, a5, a6, g, e, al int32
	var j, am, B, a7, a8, a9, ba, bb, bc, bd, k, be, bf, an, C, h int32
	var bg, ao, D, c, bh, ap, bi, aq, ar, bj, bk, bl, bm, bn, R, bo int32
	var bp, bq, E, S, as, br, bs, bt, bu, bv, bw, bx, at, by, bz, T int32
	var bA, au, bB, bC, av, bD, bE, bF, bG, bH, bI, bJ, U, bK, bL, bM int32
	var aw, bN, V, bO, ax, bP, ay, F, W, X, bQ, G, bR, Y, H, I int32
	var r, bS, Z, bT, bU, bV, bW, bX, J, bY, bZ, b0, b1, K, aa, az int32
	var aA, b2, b3, b4, b5, b6, b7, b8, aB, b9, ca, cb, ab, ac, cc, aC int32
	var cd, ce, aD, cf, cg, ch, ci, cj, ck, cl, L, cm, cn, co, aE, aF int32
	var cp, ad, cq, d, aG, s, t, cr, l, cs, ct, cu, cv, cw, ae, cx int32
	var n, cy, af, cz, cA, cB, cC, cD, ag, cE, cF, cG, f, aH, aI, cH int32
	var cI, cJ, cK, cL, cM, cN, ah, cO, cP, aJ, aK, u, cQ, N, o, cR int32
	var aL, cS, cT, ai, cU, cV, cW, aM, cX, aN, cY, aO, aP, cZ, c0, c1 int32
	var c2, c3, c4, aj, c5, c6, c7, aQ, c8, aR, v, O, P, Q, c9, aS int32
	var aT, aU, aV, da, db, ak, dc, dd, de, w, x, y, z, A, df, dg int32
	var dh, di, dj, dk, p, dl, dm, dn int32
	q = 0
	aW = m.G1
	if aW == 2 {
		goto j
	}
	g = l0
	e = l1
	al = q
	j = q
	am = q
	B = q
k:
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	k = q
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = al
	h = am
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	D = C
	c = B
q:
	bh = m.G1
	if c != 0 {
		goto r
	}
	ap = 1
s:
	if ap != 0 {
		goto t
	}
	ax = g
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	H = ax
	I = D
	r = j
w:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	ad = H
y:
	cq = m.G1
	if cq == 0 {
		v = ad
		O = I
		P = r
		Q = c
		goto c
	}
	d = ad
	aG = I
	s = r
	t = c
z:
	cr = m.G1
	if cr != 0 {
		goto A
	}
	l = base.B2i32(d == 0)
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
D:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	ae = d
F:
	cx = m.G1
	if cx == 0 {
		v = ae
		O = l
		P = s
		Q = t
		goto c
	}
	n = ae
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	aR = n
H:
	v = aR
	O = l
	P = s
	Q = t
c:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	aS = v
	aT = O
	aU = P
	aV = Q
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	ak = aS
L:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	de = m.G1
	if de == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = a1
	e = a6
	al = a2
	j = a3
	am = a4
	B = a5
	goto k
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = A
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return 0
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	k = bd
	goto m
n:
	bf = m.G0
	an = bf + -64
	m.G0 = an
	C = base.B2i32(g&1 == 0)
	h = an
	goto o
p:
	if C != 0 {
		d = g
		aG = C
		s = j
		t = B
		goto z
	}
	ao = base.B2i32(uint32(e-37) <= 4294967260)
	if uint32(e-37) <= 4294967260 {
		aS = g
		aT = ao
		aU = j
		aV = B
		goto J
	}
	D = ao
	c = g >> 1
	goto q
r:
	ap = bh
	goto s
t:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(k == aq) != 0 {
		goto P
	}
	V = g
Q:
	bO = m.G1
	if bO == 0 {
		v = V
		O = D
		P = j
		Q = c
		goto c
	}
	ax = V
	goto u
P:
	ar = 0
	bj = m.G1
	if bj == 2 {
		goto R
	}
	E = 16892115
	S = 1
	as = ar
S:
	br = m.G1
	if br == 2 {
		goto T
	}
	at = ar
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	T = as
W:
	bA = m.G1
	au = 0
	if base.B2i32(bA == au)|base.B2i32(at == au) != 0 {
		goto X
	}
	av = E
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		w = g
		x = D
		y = j
		z = c
		A = 0
		goto a
	}
	V = aw
	goto Q
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	E = bo
	S = bp
	as = bq
	goto S
aa:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	aw = 0
	goto e
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	at = bx
	goto U
V:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	T = bz
	goto W
X:
	m.StepsLeft = b - 1
	bB = Fn4007(m, T, E, S, 2)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto aa
	}
	av = bB
	goto Y
Z:
	aw = av
	goto e
v:
	ay = c >> 31
	F = c ^ ay - ay
	W = h + 48
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = base.I32_div_u_s(F, e)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F-X*e)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bQ)
	G = W - 1
	if uint32(e) <= uint32(F) {
		F = X
		W = G
		goto ab
	}
	if 0 <= c {
		goto ac
	}
	bR = 45
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bR)
	Y = G
ad:
	H = h + 49 - Y
	I = X
	r = Y
	goto w
ac:
	Y = G + 1
	goto ad
x:
	Z = 0
	bT = m.G1
	if bT == 2 {
		goto ae
	}
	K = r
	aa = H
	az = Z
	aA = Z
af:
	b2 = m.G1
	if b2 == 2 {
		goto ag
	}
	aB = Z
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	ab = az
	ac = aA
aj:
	cc = m.G1
	aC = 0
	if base.B2i32(cc == aC)|base.B2i32(aB == aC) != 0 {
		goto ak
	}
	aD = K
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	cp = m.G1
	if cp == aF {
		w = H
		x = I
		y = r
		z = c
		A = aF
		goto a
	}
	ad = aE
	goto y
ae:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bY
	aa = bZ
	az = b1
	aA = b0
	goto af
an:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ab
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aE = 0
	goto f
ag:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aB = b8
	goto ah
ai:
	ca = *(*int32)(unsafe.Add(a, _consts[78]))
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = cb
	ac = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cd = Fn3998(m, ab, K, aa, ac)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto an
	}
	aD = cd
	goto al
am:
	aE = aD
	goto f
A:
	l = aG
	goto B
C:
	if l != 0 {
		n = d
		goto d
	}
	if d&2 != 0 {
		n = d
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if ct&31 != 10 {
		n = d
		goto d
	}
	goto D
E:
	m.StepsLeft = b - 1
	cv = Fn381(m, d, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = d
		x = l
		y = s
		z = t
		A = 2
		goto a
	}
	ae = cv
	goto F
G:
	af = 0
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	f = n
	aH = af
	aI = af
ap:
	cH = m.G1
	if cH == 2 {
		goto aq
	}
	ah = af
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	N = aH
	o = aI
at:
	cR = m.G1
	aL = 0
	if base.B2i32(cR == aL)|base.B2i32(ah == aL) != 0 {
		goto au
	}
	ai = N
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
ax:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ah == 1) != 0 {
		goto ay
	}
	aN = f
az:
	cY = m.G1
	if cY == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c8 = m.G1
	if c8 == 1 {
		w = n
		x = l
		y = s
		z = t
		A = 3
		goto a
	}
	aR = aQ
	goto H
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f = cE
	aH = cG
	aI = cF
	goto ap
h:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aP
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = o
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	aQ = 0
	goto g
aq:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ah = cN
	goto ar
as:
	cP = m.G0
	aJ = cP - 16
	m.G0 = aJ
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	u = f + 4
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	N = cQ
	o = aJ
	goto at
i:
	switch f {
	case 0:
		u = 17863916
		goto b
	default:
	case 2:
		goto aB
	case 6:
		goto aC
	}
	if f&1 != 0 {
		goto aD
	}
	aK = 17865128
aE:
	u = aK
	goto b
aC:
	u = 17863912
	goto b
aB:
	u = 17863908
	goto b
aD:
	aK = 17863836
	goto aE
au:
	m.StepsLeft = b - 1
	cS = Fn4776(m, N)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aO = N
		aP = 0
		goto h
	}
	ai = cS
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	goto ax
ay:
	m.StepsLeft = b - 1
	cW = Fn3932(m, 16886116, o)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cX = m.G1
	if cX == aM {
		aO = ai
		aP = aM
		goto h
	}
	aN = cW
	goto az
aA:
	m.G0 = o + 16
	aQ = aN
	goto g
I:
	m.G0 = h - -64
	m.StepsLeft = b
	return v
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = db
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, ak, 16861966, h)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		w = ak
		x = aT
		y = aU
		z = aV
		A = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, am, an, ao, ap, aq, s, ar, as, at, au, d, h, P, Q, av int32
	var aw, ax, ay, az, aA, aB, g, aC, aD, F, aE, t, f, aF, aG, u int32
	var aH, R, G, aI, S, aJ, aK, i, aL, H, aM, T, aN, v, aO, U int32
	var aP, aQ, V, W, I, j, aR, aS, X, aT, c, aU, Y, w, aV, x int32
	var J, aW, Z, aX, aY, aa, aZ, e, ab, ac, a0, ad, k, ae, l, af int32
	var ag, ah, y, K, a1, a2, a3, z, L, ai, a4, aj, ak, N, O, A int32
	var a5, n, B, C, a6, al, a7, a8, o, p, q, r, a9, ba, bb, bc int32
	var bd, be, D, bf, bg, bh int32
	E = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	d = l0
	h = l1
	P = E
	Q = E
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	g = E
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	t = P
	f = Q
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	u = t
m:
	aH = m.G1
	if u != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	H = u
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
s:
	T = H
t:
	aN = m.G1
	if aN != 0 {
		goto u
	}
	v = base.B2i32(d <= 0)
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	I = h
	j = v
x:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	c = I
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	x = d
	J = j
B:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aa = x
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	y = aa
	K = J
F:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	z = y
	L = c
	ai = K
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	ak = ai
L:
	N = z
	O = L
	A = ak
d:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	n = N
	B = O
	C = A
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = ar
	h = au
	P = as
	Q = at
	goto g
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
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
	g = aB
	goto i
j:
	aD = m.G0
	F = aD - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 2
	aE = *(*int32)(unsafe.Add(a, _consts[79]))
	t = aE
	f = F
	goto k
l:
	if t != 0 {
		T = t
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, _consts[80]))
	u = aG
	goto m
n:
	R = aH
	goto o
p:
	G = u
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(g == S) != 0 {
		goto R
	}
	i = G
S:
	aL = m.G1
	if aL == 0 {
		goto T
	}
U:
	H = i
	goto q
R:
	m.StepsLeft = b - 1
	aJ = Fn4342(m, 16834387, 6)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		o = d
		p = h
		q = G
		r = 0
		goto a
	}
	i = aJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[80])) = i
	if i == 0 {
		G = i
		goto Q
	}
	goto U
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = H
	goto s
u:
	v = T
	goto v
w:
	if v != 0 {
		z = d
		L = h
		ai = v
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(d<<2+h-4)))
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	V = Fn4895(m, aQ)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(V == 0)
	if V == 0 {
		n = d
		B = W
		C = U
		goto c
	}
	I = W
	j = U
	goto x
y:
	m.StepsLeft = b - 1
	aS = Fn1634(m, j)
	a = m.M
	b = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		o = d
		p = I
		q = j
		r = X
		goto a
	}
	c = aS
	goto z
A:
	Y = d - 1
	if Y != 0 {
		n = Y
		B = c
		C = j
		goto c
	}
	w = 2
	aV = base.B2i32(c == w)
	if c == w {
		N = aV
		O = c
		A = w
		goto d
	}
	x = f + 12
	J = w
	goto B
C:
	Z = 1
	m.StepsLeft = b - 1
	aX = Fn513(m, c, 17863852, Z, x)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == Z {
		o = x
		p = c
		q = J
		r = 2
		goto a
	}
	aa = aX
	goto D
E:
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = base.I32_rotl(e, int32(31))
	if uint32(ab) <= 5 {
		goto V
	}
W:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	k = e + 4
b:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae != 0 {
		goto X
	}
Y:
	ah = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	y = a0
	K = e
	goto F
V:
	ac = int32(1) << (uint(ab) % 32) & 43
	if ac != 0 {
		N = ac
		O = c
		A = e
		goto d
	}
	goto W
e:
	switch e {
	case 0:
		k = 17863916
		goto b
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if e&1 != 0 {
		goto ac
	}
	ad = 17865128
ad:
	k = ad
	goto b
ab:
	k = 17863912
	goto b
aa:
	k = 17863908
	goto b
ac:
	ad = 17863836
	goto ad
X:
	l = ae
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(l&3 == 0)&base.B2i32(af&8223 == 8194) != 0 {
		goto af
	}
	if af&31 != 28 {
		ah = l
		goto Z
	}
af:
	ag = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ag != 0 {
		l = ag
		goto ae
	}
	goto Y
G:
	m.StepsLeft = b - 1
	Fn1016(m, y, 16923022, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = y
		p = c
		q = K
		r = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aj = 2
	if z < 0 {
		n = z
		B = L
		C = aj
		goto c
	}
	ak = aj
	goto L
M:
	m.G0 = f + 16
	m.StepsLeft = b
	return A
N:
	al = 0
	m.StepsLeft = b - 1
	Fn4903(m, n, al, al)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = n
		p = B
		q = C
		r = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aS, aT, aU, aV, aW, p, aX, aY, aZ, a0, a1, c, x, y, ad int32
	var ae, a2, a3, a4, a5, a6, a7, a8, f, a9, af, J, ag, q, ah, r int32
	var ai, aj, ak, d, z, ba, al, A, bb, bc, bd, be, bf, s, bg, bh int32
	var bi, bj, bk, K, B, am, L, an, bl, bm, bn, bo, bp, bq, br, N int32
	var bs, ao, O, P, Q, bt, ap, bu, bv, h, bw, aq, bx, by, ar, R int32
	var bz, as, bA, bB, at, au, av, bC, bD, bE, bF, bG, bH, t, bI, bJ int32
	var bK, aw, bL, e, bM, g, ax, bN, bO, ay, az, bP, i, aA, bQ, aB int32
	var bR, aC, bS, aD, C, bT, bU, aE, bV, S, bW, T, U, bX, aF, D int32
	var E, bY, bZ, b0, V, b1, aG, F, b2, b3, G, b4, b5, b6, aH, j int32
	var u, b7, b8, aI, aJ, b9, aK, ca, cb, cc, cd, ce, W, cf, cg, ch int32
	var X, v, Y, ci, cj, ck, cl, cm, cn, co, Z, cp, cq, H, cr, aL int32
	var aM, cs, ct, aa, cu, cv, ab, cw, cx, aN, cy, cz, aO, aP, aQ, cA int32
	var cB, cC, cD, cE, cF, ac, cG, cH, cI, cJ, cK, aR, cL, cM, cN, k int32
	var l, n, o, cO, cP, cQ, cR, cS, cT, w, cU, cV, cW int32
	_, _ = cx, cL
	I = 0
	aS = m.G1
	if aS == 2 {
		goto j
	}
	c = l0
	x = l1
	y = l2
	ad = I
	ae = I
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	f = I
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	d = ad
	z = ae
o:
	ba = m.G1
	al = 0
	if base.B2i32(ba == al)|base.B2i32(f == al) != 0 {
		goto p
	}
	e = z
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	C = x
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	S = c
u:
	bW = m.G1
	if bW == 0 {
		j = S
		u = C
		goto c
	}
	T = S
	U = C
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	D = T
	E = U
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	V = D
z:
	b1 = m.G1
	if b1 == 0 {
		j = V
		u = E
		goto c
	}
	aG = V
	F = E
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	G = aG
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	aH = G
E:
	j = aH
	u = F
c:
	b7 = m.G1
	b8 = m.G1
	if b8 != 0 {
		goto F
	}
	aI = base.B2i32(y == 0)
G:
	if aI != 0 {
		goto H
	}
	aJ = 1
I:
	if aJ != 0 {
		goto J
	}
K:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	cN = m.G1
	if cN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aX
	x = a1
	y = aY
	ad = aZ
	ae = a0
	goto k
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = o
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	m.StepsLeft = b
	return 0
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	f = a8
	goto m
n:
	af = m.G0
	J = af + -64
	m.G0 = J
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	q = c + 4
b:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah != 0 {
		goto O
	}
P:
	ak = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = ak
	d = J
	z = af + -16
	goto o
d:
	switch c {
	case 0:
		q = 17863916
		goto b
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if c&1 != 0 {
		goto T
	}
	ag = 17865128
U:
	q = ag
	goto b
S:
	q = 17863912
	goto b
R:
	q = 17863908
	goto b
T:
	ag = 17863836
	goto U
O:
	r = ah
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(r&3 == 0)&base.B2i32(ai&8223 == 8194) != 0 {
		goto W
	}
	if ai&31 != 28 {
		ak = r
		goto Q
	}
W:
	aj = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aj != 0 {
		r = aj
		goto V
	}
	goto P
p:
	A = 0
	bb = m.G1
	if bb == 2 {
		goto X
	}
	K = 16889219
	B = z
	am = A
	L = A
	an = A
Y:
	bl = m.G1
	if bl == 2 {
		goto Z
	}
	N = A
aa:
	bs = m.G1
	if bs == 0 {
		goto ab
	}
	P = am
	Q = an
ac:
	bt = m.G1
	ap = 0
	if base.B2i32(bt == ap)|base.B2i32(N == ap) != 0 {
		goto ad
	}
	h = P
ae:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	R = L
ag:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(N == 1) != 0 {
		goto ah
	}
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		k = c
		l = x
		n = z
		o = 0
		goto a
	}
	e = aw
	goto q
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = bg
	B = bk
	am = bh
	L = bi
	an = bj
	goto Y
f:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = av
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	aw = 0
	goto e
Z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	N = br
	goto aa
ab:
	ao = m.G0
	O = ao - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = B
	P = ao
	Q = O
	goto ac
ad:
	m.StepsLeft = b - 1
	bu = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		at = P
		au = L
		av = 0
		goto f
	}
	h = bu
	goto ae
af:
	aq = h + 12
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bx&32 != 0 {
		goto ak
	}
	ar = aq
al:
	R = ar
	goto ag
ak:
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = by
	goto al
ah:
	m.StepsLeft = b - 1
	Fn3923(m, h, R, K, B)
	a = m.M
	b = m.StepsLeft
	as = 1
	bA = m.G1
	if bA == as {
		at = h
		au = R
		av = as
		goto f
	}
	goto ai
aj:
	m.G0 = Q + 16
	aw = h
	goto e
r:
	g = x
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ax != 3 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+16)))
	g = bO
	goto am
ao:
	ay = 8
	az = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	bP = *(*int32)(unsafe.Add(a, uint32(az+ay)))
	i = *(*int32)(unsafe.Add(a, uint32(bP+52)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	if aA&31 == 5 {
		aC = i
		goto ap
	}
g:
	if aA&8192 != 0 {
		goto aq
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aB = bQ
ar:
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bR
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(az+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(bS - -64)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	C = aD
	goto s
an:
	switch ax {
	case 0:
	case 1:
		aG = c
		F = g
		goto A
	case 2:
		T = c
		U = g
		goto v
	default:
		j = c
		u = g
		goto c
	}
	goto ao
aq:
	aB = i + 8
	goto ar
t:
	m.StepsLeft = b - 1
	bU = Fn3921(m, e, 16861879, d)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bV = m.G1
	if bV == aE {
		k = c
		l = C
		n = e
		o = aE
		goto a
	}
	S = bU
	goto u
w:
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	D = d + 16
	E = aF
	goto x
y:
	m.StepsLeft = b - 1
	bZ = Fn3921(m, e, 16908449, D)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		k = D
		l = E
		n = e
		o = 2
		goto a
	}
	V = bZ
	goto z
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b3
	G = d + 32
	goto C
D:
	m.StepsLeft = b - 1
	b5 = Fn3921(m, e, 16814717, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = G
		l = F
		n = e
		o = 3
		goto a
	}
	aH = b5
	goto E
F:
	aI = j
	goto G
H:
	aJ = b7
	goto I
J:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto as
	}
at:
	goto K
as:
	aK = 0
	ca = m.G1
	if ca == 2 {
		goto au
	}
	X = e
	v = y
	Y = aK
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	Z = aK
ax:
	cp = m.G1
	if cp == 0 {
		goto ay
	}
	H = X
az:
	cr = m.G1
	aL = 0
	if base.B2i32(cr == aL)|base.B2i32(Z == aL) != 0 {
		goto aA
	}
aB:
	ct = m.G1
	if ct == 0 {
		goto aC
	}
	aa = H
aD:
	cu = m.G1
	if cu == 0 {
		goto aE
	}
	ab = Y
aF:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(Z == 1) != 0 {
		goto aG
	}
aH:
	cz = m.G1
	if cz == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cJ = m.G1
	if cJ == 1 {
		k = j
		l = u
		n = e
		o = 4
		goto a
	}
	goto at
au:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = cf
	v = cg
	Y = ch
	goto av
i:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aQ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aP
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	Z = co
	goto ax
ay:
	if v != 0 {
		aa = X
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	H = cq
	goto az
aA:
	aM = 0
	m.StepsLeft = b - 1
	Fn1016(m, H, 16820794, aM)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aO = H
		aP = Y
		aQ = aM
		goto i
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	cv = Fn6046(m, v)
	a = m.M
	b = m.StepsLeft
	ab = cv
	goto aF
aG:
	m.StepsLeft = b - 1
	cx = Fn4020(m, aa, v, ab)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cy = m.G1
	if cy == aN {
		aO = aa
		aP = ab
		aQ = aN
		goto i
	}
	goto aH
L:
	aR = 1
	m.StepsLeft = b - 1
	cL = Fn4020(m, e, 16886834, aR)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aR {
		k = j
		l = u
		n = e
		o = 5
		goto a
	}
	goto M
N:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bi, bj, bk, bl, bm, r, bn, bo, bp, bq, br, s, h, aA, aB int32
	var ac, bs, bt, bu, bv, bw, bx, by, e, bz, bA, ad, aC, f, ae, bB int32
	var aD, E, bC, bD, bE, bF, bG, F, bH, bI, bJ, bK, i, c, g, aE int32
	var bL, bM, bN, bO, bP, bQ, bR, t, bS, aF, aG, u, bT, af, v, bU int32
	var aH, aI, bV, bW, w, bX, bY, x, y, bZ, aJ, b0, aK, b1, G, b2 int32
	var H, b3, aL, b4, b5, ag, b6, aM, aN, ah, aO, b7, aP, aQ, aR, aS int32
	var b8, b9, ai, ca, cb, cc, I, J, K, L, N, cd, ce, cf, cg, ch int32
	var ci, O, cj, ck, cl, aj, cm, d, cn, aT, co, cp, aU, p, cq, ak int32
	var cr, cs, ct, z, cu, cv, cw, cx, A, cy, cz, P, Q, cA, aV, cB int32
	var cC, cD, cE, cF, al, cG, cH, cI, B, am, aW, cJ, cK, cL, cM, cN int32
	var cO, cP, aX, cQ, cR, q, an, ao, cS, aY, cT, cU, aZ, cV, cW, cX int32
	var cY, cZ, c0, c1, ap, c2, c3, c4, a0, c5, R, c6, c7, a1, aq, ar int32
	var c8, c9, S, da, db, dc, a2, T, U, dd, de, V, W, df, a3, dg int32
	var dh, di, dj, dk, as, dl, dm, dn, X, C, a4, do, dp, dq, dr, ds int32
	var dt, du, at, dv, dw, Y, dx, dy, a5, Z, dz, a6, dA, dB, a7, dC int32
	var au, dD, dE, av, dF, a8, dG, dH, a9, ba, bb, dI, dJ, dK, dL, dM int32
	var dN, aw, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, bc, dZ, d0 int32
	var aa, ax, d1, d2, d3, d4, d5, d6, d7, ay, d8, bd, d9, ea, az, eb int32
	var be, ec, ed, bf, bg, ee, ef, eg, eh, ei, ej, bh, ek, el, em, en int32
	var eo, j, k, l, n, o, ep, eq, er, es, et, eu, D, ev, ew, ex int32
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto i
	}
	s = l0
	h = l1
	aA = l2
	aB = ab
	ac = ab
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	e = ab
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	f = aA
	ae = aB
n:
	bB = m.G1
	aD = 0
	if base.B2i32(bB == aD)|base.B2i32(e == aD) != 0 {
		goto o
	}
	d = ae
p:
	cn = m.G1
	if cn == 0 {
		goto q
	}
	p = ac
r:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	z = s
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	A = p
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	P = z
	Q = h
B:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	R = P
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	a1 = R
	aq = Q
	ar = A
F:
	c8 = m.G1
	if c8 == 0 {
		goto G
	}
	S = a1
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	dc = m.G1
	if dc == 0 {
		goto K
	}
	a2 = S
	T = aq
	U = ar
L:
	dd = m.G1
	if dd == 0 {
		goto M
	}
	V = a2
	W = d
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	dS = m.G1
	if dS == 0 {
		goto Q
	}
R:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	eo = m.G1
	if eo == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bn
	h = br
	aA = bo
	aB = bp
	ac = bq
	goto j
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = o
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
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
	e = by
	goto l
m:
	bA = m.G0
	ad = bA - 96
	m.G0 = ad
	aC = ad + 16
	base.MemoryFill(m, aC, int32(0), int32(80))
	f = ad
	ae = aC
	goto n
o:
	E = 0
	bC = m.G1
	if bC == 2 {
		goto V
	}
	i = E
	c = 96
	g = 17120464
	aE = E
W:
	bL = m.G1
	if bL == 2 {
		goto X
	}
	t = E
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	aG = E
	u = aE
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	v = u
ac:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(t == aH) != 0 {
		goto ad
	}
	w = g
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	x = w
	y = v
d:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(t == 1) != 0 {
		goto ag
	}
	G = x
ah:
	b2 = m.G1
	if b2 != 0 {
		goto ai
	}
	H = G + 16
aj:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 2) != 0 {
		goto ak
	}
	ag = c
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
an:
	aM = H
	aN = ag
	ah = G
	aO = y
ao:
	b7 = m.G1
	if b7 == 0 {
		goto ap
	}
	aP = aM
	aQ = aN
	aR = ah
	aS = aO
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	ai = aP
as:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(t == 3) != 0 {
		goto at
	}
au:
	cc = m.G1
	if cc == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = m.G1
	if cm == 1 {
		j = s
		k = h
		l = ae
		n = ac
		o = 0
		goto a
	}
	d = aj
	goto p
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = bH
	c = bI
	g = bJ
	aE = bK
	goto W
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = N
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(O))) = I
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	aj = 0
	goto c
X:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	t = bR
	goto Y
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aG = base.B2i32(aF&2 == 0)
	u = aF
	goto aa
ab:
	if aG != 0 {
		x = g
		y = u
		goto d
	}
	if u&1 == 0 {
		aP = i
		aQ = c
		aR = g
		aS = u
		goto aq
	}
	af = c + 16
	if 320 < uint32(af) {
		x = g
		y = af
		goto d
	}
	v = af
	goto ac
ad:
	aI = 0
	m.StepsLeft = b - 1
	bV = Fn1446(m, i, 2, aI, g, v)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		I = i
		J = c
		K = g
		L = v
		N = aI
		goto b
	}
	w = bV
	goto ae
af:
	bY = base.B2i32(c == 0)
	if c == 0 {
		aM = bY
		aN = c
		ah = w
		aO = v
		goto ao
	}
	base.MemoryFill(m, w+16, int32(0), c)
	aj = w
	goto c
ag:
	aJ = 0
	m.StepsLeft = b - 1
	b0 = Fn1446(m, i, aJ, aJ, x, 20)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b1 = m.G1
	if b1 == aK {
		I = i
		J = c
		K = x
		L = y
		N = aK
		goto b
	}
	G = b0
	goto ah
ai:
	H = i
	goto aj
ak:
	aL = 1
	m.StepsLeft = b - 1
	b4 = Fn1441(m, aL, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aL {
		I = H
		J = c
		K = G
		L = y
		N = 2
		goto b
	}
	ag = b4
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(H))) = ag
	goto an
ap:
	aj = ah
	goto c
ar:
	b9 = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = b9
	goto as
at:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		I = ai
		J = aQ
		K = aR
		L = aS
		N = 3
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aT = d + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if co&2 != 0 {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cp
ax:
	p = aU
	goto r
aw:
	aU = aT
	goto ax
s:
	ak = 1
	m.StepsLeft = b - 1
	Fn3052(m, s, h, ak, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == ak {
		j = s
		k = h
		l = d
		n = p
		o = ak
		goto a
	}
	goto t
u:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p+33))))
	z = ct & 32
	goto v
w:
	if z != 0 {
		a1 = z
		aq = h
		ar = p
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	goto x
y:
	m.StepsLeft = b - 1
	cw = Fn1043(m, d, 17120464)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = z
		k = h
		l = d
		n = p
		o = 2
		goto a
	}
	A = cw
	goto z
A:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	P = f + 16
	Q = cz
	goto B
C:
	aV = 0
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	B = d
	am = P
	aW = aV
az:
	cJ = m.G1
	if cJ == 2 {
		goto aA
	}
	aX = aV
aB:
	cQ = m.G1
	if cQ == 0 {
		goto aC
	}
	an = am
	ao = aW
aD:
	cS = m.G1
	aY = 0
	if base.B2i32(cS == aY)|base.B2i32(aX == aY) != 0 {
		goto aE
	}
	aZ = B
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c5 = m.G1
	if c5 == 1 {
		j = P
		k = Q
		l = d
		n = A
		o = 3
		goto a
	}
	R = a0
	goto D
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	B = cG
	am = cH
	aW = cI
	goto az
aH:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	a0 = 0
	goto e
aA:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aX = cP
	goto aB
aC:
	cR = m.G0
	q = cR - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 80
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	an = q + 4
	ao = q
	goto aD
aE:
	m.StepsLeft = b - 1
	cT = Fn1161(m, 1943, an, 1944, B)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aH
	}
	aZ = cT
	goto aF
aG:
	m.G0 = ao + 16
	a0 = aZ
	goto e
E:
	c7 = base.B2i32(R == -1)
	if R == -1 {
		a2 = c7
		T = Q
		U = A
		goto L
	}
	m.G0 = f + 96
	m.StepsLeft = b
	return 2
G:
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	S = c9
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16855935, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = S
		k = aq
		l = d
		n = ar
		o = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	de = *(*int32)(unsafe.Add(a, _consts[58]))
	V = f + 16
	W = de
	goto N
O:
	a3 = 0
	dg = m.G1
	if dg == 2 {
		goto aI
	}
	X = U
	C = V
	a4 = a3
aJ:
	do = m.G1
	if do == 2 {
		goto aK
	}
	at = a3
aL:
	dv = m.G1
	if dv == 0 {
		goto aM
	}
	Y = a4
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	Z = Y
aP:
	dz = m.G1
	a6 = 0
	if base.B2i32(dz == a6)|base.B2i32(at == a6) != 0 {
		goto aQ
	}
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	a7 = Z
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
	au = a7
aV:
	dD = m.G1
	if dD == 0 {
		goto aW
	}
	av = X
aX:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(at == 1) != 0 {
		goto aY
	}
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
f:
	dR = m.G1
	if dR == 1 {
		j = V
		k = T
		l = W
		n = U
		o = 5
		goto a
	}
	goto P
aI:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(as)+8))
	X = dl
	C = dm
	a4 = dn
	goto aJ
g:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bb
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a9
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ba
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	goto f
aK:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = du
	goto aL
aM:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Y = base.B2i32(dw == 0)
	goto aN
aO:
	if Y != 0 {
		a7 = Y
		goto aT
	}
	m.StepsLeft = b - 1
	dy = Fn6041(m, C, 16808511)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if dy == 0 {
		au = a5
		goto aV
	}
	Z = a5
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1111(m, Z, C)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		a9 = X
		ba = Z
		bb = 0
		goto g
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	goto f
aW:
	dE = *(*int32)(unsafe.Add(a, uint32(X+92)))
	av = dE
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1112(m, au, av)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dG = m.G1
	if dG == a8 {
		a9 = av
		ba = au
		bb = a8
		goto g
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto R
S:
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	aa = W
	ax = T
a2:
	d1 = m.G1
	if d1 == 2 {
		goto a3
	}
	ay = 0
a4:
	d8 = m.G1
	bd = 0
	if base.B2i32(d8 == bd)|base.B2i32(ay == bd) != 0 {
		goto a5
	}
	az = aa
a6:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ay == 1) != 0 {
		goto a7
	}
a8:
	ed = m.G1
	if ed == 0 {
		goto a9
	}
ba:
	en = m.G1
	if en == 1 {
		j = V
		k = T
		l = W
		n = U
		o = 6
		goto a
	}
	goto T
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aa = dZ
	ax = d0
	goto a2
h:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bg
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ax
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	goto ba
a3:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ay = d7
	goto a4
a5:
	m.StepsLeft = b - 1
	d9 = Fn1110(m, aa, ax)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bf = aa
		bg = 0
		goto h
	}
	az = d9
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1138(m, az)
	a = m.M
	b = m.StepsLeft
	be = 1
	ec = m.G1
	if ec == be {
		bf = az
		bg = be
		goto h
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bo, bp, bq, br, bs, p, bt, bu, bv, bw, bx, S, T, U, V int32
	var W, by, bz, bA, bB, bC, bD, bE, e, bF, aB, B, bG, bH, bI, bJ int32
	var bK, X, bL, bM, bN, aC, aD, aE, bO, bP, bQ, bR, bS, bT, bU, C int32
	var bV, bW, bX, bY, q, r, D, bZ, aF, b0, aG, b1, b2, Y, b3, E int32
	var b4, b5, aH, b6, n, b7, aI, Z, b8, b9, ca, aJ, cb, aa, ab, ac int32
	var cc, cd, ce, cf, cg, ch, ad, ci, cj, ck, ae, cl, d, cm, cn, co int32
	var aK, aL, aM, af, ag, s, cp, t, cq, cr, aN, cs, f, ct, cu, u int32
	var aO, cv, cw, cx, v, cy, aP, ah, w, cz, F, cA, G, ai, cB, aQ int32
	var cC, cD, cE, cF, cG, aR, cH, cI, H, aj, cJ, cK, cL, cM, cN, cO int32
	var cP, ak, cQ, aS, cR, cS, al, cT, aT, cU, cV, aU, aV, cW, cX, cY int32
	var cZ, c0, c1, aW, c2, c3, c4, c5, c6, x, am, c7, c8, c9, an, aX int32
	var aY, aZ, ao, ap, aq, ar, a0, da, I, as, at, au, db, av, dc, dd int32
	var de, df, dg, aw, dh, di, dj, y, a1, a2, dk, dl, dm, dn, do, dp int32
	var dq, ax, dr, ds, dt, J, ay, du, a3, dv, dw, c, dx, dy, dz, a4 int32
	var dA, dB, a5, a6, az, a7, dC, a8, a9, ba, bb, dD, dE, dF, dG, dH int32
	var dI, aA, dJ, dK, dL, bc, dM, bd, be, K, L, N, dN, dO, dP, dQ int32
	var z, dR, bf, dS, dT, dU, dV, dW, bg, dX, dY, O, bh, dZ, d0, d1 int32
	var d2, d3, d4, d5, bi, d6, d7, P, Q, d8, bj, d9, ea, bk, eb, ec int32
	var ed, ee, ef, eg, eh, bl, ei, ej, ek, bm, el, R, em, en, eo, bn int32
	var ep, eq, g, h, i, j, k, l, er, es, et, eu, ev, ew, A, ex int32
	var ey, ez int32
	o = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	S = l0
	T = o
	U = o
	V = o
	W = o
i:
	by = m.G1
	if by == 2 {
		goto j
	}
	e = o
k:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(e == aB) != 0 {
		goto l
	}
	d = V
m:
	cm = m.G1
	if cm == 0 {
		goto n
	}
	aL = S
o:
	aM = aL
	af = T
	ag = U
	s = W
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp != 0 {
		goto q
	}
	t = 0
r:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	f = af
t:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto u
	}
	u = base.B2i32(f == 2)
v:
	if u != 0 {
		goto w
	}
	aO = 1
x:
	if aO != 0 {
		goto y
	}
	ao = t
	ap = f
	aq = u
	ar = s
z:
	a0 = 1
	da = m.G1
	if da == 0 {
		be = ap
		K = aq
		L = ar
		N = ao<<(uint(a0)%32) | a0
		goto A
	}
	I = ao
	as = ap
	at = aq
	au = ar
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	bd = I
D:
	be = as
	K = at
	L = au
	N = bd
A:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	z = be
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
	R = N
H:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 6) != 0 {
		goto I
	}
	bn = R
J:
	ep = m.G1
	if ep == 0 {
		aM = bn
		af = z
		ag = K
		s = L
		goto p
	}
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = bt
	T = bx
	U = bu
	V = bv
	W = bw
	goto i
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = l
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 20
	m.StepsLeft = b
	return 0
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	e = bE
	goto k
l:
	B = 0
	bG = m.G1
	if bG == 2 {
		goto M
	}
	aC = B
	aD = B
	aE = B
N:
	bO = m.G1
	if bO == 2 {
		goto O
	}
	C = B
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	q = aC
	r = aD
	D = aE
R:
	bZ = m.G1
	if r != 0 {
		goto S
	}
	aF = 1
T:
	if aF != 0 {
		goto U
	}
	E = q
V:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(C == 1) != 0 {
		goto W
	}
	n = E
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	Z = r
Z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(C == 2) != 0 {
		goto aa
	}
	aJ = Z
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cl = m.G1
	if cl == 1 {
		g = S
		h = T
		i = U
		j = V
		k = W
		l = 0
		goto a
	}
	d = ae
	goto m
M:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	bM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aC = bL
	aD = bN
	aE = bM
	goto N
c:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ac
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = D
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	ae = 0
	goto b
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	C = bU
	goto P
Q:
	bW = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	bX = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	q = bW
	r = base.B2i32(bX == 0)
	D = bY
	goto R
S:
	aF = bZ
	goto T
U:
	b0 = m.G1
	aG = 0
	if base.B2i32(b0 == aG)|base.B2i32(C == aG) != 0 {
		goto ad
	}
	Y = q
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	E = Y
	goto V
ad:
	m.StepsLeft = b - 1
	b1 = Fn1440(m, D, q, 8199, 8)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aa = q
		ab = r
		ac = 0
		goto c
	}
	Y = b1
	goto ae
af:
	ae = Y
	goto b
W:
	m.StepsLeft = b - 1
	b5 = Fn1440(m, D, E, 7, 20)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b6 = m.G1
	if b6 == aH {
		aa = E
		ab = r
		ac = aH
		goto c
	}
	n = b5
	goto X
Y:
	aI = n + 12
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	Z = aI
	goto Z
aa:
	m.StepsLeft = b - 1
	b9 = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aa = n
		ab = Z
		ac = 2
		goto c
	}
	aJ = b9
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+16))) = aJ
	ae = n
	goto b
n:
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+28)))
	aK = co + 36
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	aL = aK
	goto o
q:
	t = aM
	goto r
s:
	m.StepsLeft = b - 1
	cr = Fn3041(m, -1, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cs = m.G1
	if cs == aN {
		g = t
		h = af
		i = ag
		j = d
		k = s
		l = aN
		goto a
	}
	f = cr
	goto t
u:
	u = ag
	goto v
w:
	aO = ct
	goto x
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto ag
	}
	v = u
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	ah = t
	w = s
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
	G = ah
	ai = f
al:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
	x = G
	am = ai
ap:
	c7 = m.G1
	if c7 == 0 {
		goto aq
	}
	aY = am
	aZ = v
ar:
	ao = x
	ap = aY
	aq = aZ
	ar = w
	goto z
ag:
	m.StepsLeft = b - 1
	cw = Fn1043(m, f, 17120428)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = t
		h = f
		i = u
		j = d
		k = s
		l = 2
		goto a
	}
	v = cw
	goto ah
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = aP
	w = base.B2i32(aP != -1)
	goto aj
ak:
	if w != 0 {
		x = ah
		am = f
		goto ap
	}
	F = *(*int32)(unsafe.Add(a, uint32(v+8)))
	*(*int32)(unsafe.Add(a, _consts[58])) = F
	cA = base.B2i32(F == 12)
	if F == 12 {
		goto K
	}
	G = F
	ai = cA
	goto al
am:
	aQ = 0
	cC = m.G1
	if cC == 2 {
		goto as
	}
	H = G
	aj = aQ
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	ak = aQ
av:
	cQ = m.G1
	aS = 0
	if base.B2i32(cQ == aS)|base.B2i32(ak == aS) != 0 {
		goto aw
	}
	al = H
ax:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ak == 1) != 0 {
		goto ay
	}
az:
	cV = m.G1
	if cV == 0 {
		goto aA
	}
aB:
	c5 = m.G1
	if c5 == 1 {
		g = G
		h = ai
		i = v
		j = d
		k = w
		l = 3
		goto a
	}
	goto an
as:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aR)))
	cI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	H = cH
	aj = cI
	goto at
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aV
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aj
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto aB
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ak = cP
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn1108(m, H, aj)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aU = H
		aV = 0
		goto d
	}
	al = cR
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1138(m, al)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cU = m.G1
	if cU == aT {
		aU = al
		aV = aT
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c8 = *(*int32)(unsafe.Add(a, _consts[5]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	an = c9 + 36
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	aX = base.B2i32(x+1073741824 < 0)
	if x+1073741824 < 0 {
		I = x
		as = aX
		at = an
		au = w
		goto B
	}
	aY = aX
	aZ = an
	goto ar
C:
	av = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	y = I
	a1 = av
	a2 = av
aD:
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	ax = av
aF:
	dr = m.G1
	if dr == 0 {
		goto aG
	}
	J = a1
	ay = a2
aH:
	du = m.G1
	a3 = 0
	if base.B2i32(du == a3)|base.B2i32(ax == a3) != 0 {
		goto aI
	}
	c = J
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
aL:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ax == 1) != 0 {
		goto aM
	}
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dM = m.G1
	if dM == 1 {
		g = I
		h = as
		i = at
		j = d
		k = au
		l = 4
		goto a
	}
	bd = bc
	goto D
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	di = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	y = dh
	a1 = dj
	a2 = di
	goto aD
f:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bb
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = y
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	bc = 0
	goto e
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ax = dq
	goto aF
aG:
	ds = *(*int32)(unsafe.Add(a, _consts[8]))
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	J = dt
	ay = ds
	goto aH
aI:
	m.StepsLeft = b - 1
	dv = Fn1440(m, J, ay, 10, 20)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		ba = J
		bb = 0
		goto f
	}
	c = dv
	goto aJ
aK:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dy&-253953 | 57344
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dA = m.G1
	if dA == a4 {
		ba = c
		bb = a4
		goto f
	}
	goto aN
aO:
	a5 = y >> 31
	a6 = a5 ^ y - a5
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&16384 != 0 {
		goto aP
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a6
	a8 = az
	a9 = 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = a9
	if y < 0 {
		goto aR
	}
aS:
	bc = c
	goto e
aP:
	a7 = az&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	a8 = a7
	a9 = a6
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 & -8193
	goto aS
E:
	dO = *(*int32)(unsafe.Add(a, _consts[5]))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+28)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+36)))
	z = dQ
	goto F
G:
	bf = 0
	dS = m.G1
	if dS == 2 {
		goto aT
	}
	O = z
	bh = bf
aU:
	dZ = m.G1
	if dZ == 2 {
		goto aV
	}
	bi = bf
aW:
	d6 = m.G1
	if d6 == 0 {
		goto aX
	}
	Q = bh
aY:
	d8 = m.G1
	bj = 0
	if base.B2i32(d8 == bj)|base.B2i32(bi == bj) != 0 {
		goto aZ
	}
	bk = O
a0:
	eb = m.G1
	if eb == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	el = m.G1
	if el == 1 {
		g = N
		h = z
		i = K
		j = d
		k = L
		l = 5
		goto a
	}
	R = bm
	goto H
aT:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bg)))
	dY = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	O = dX
	bh = dY
	goto aU
a2:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = O
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = Q
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	bm = 0
	goto g
aV:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bi = d5
	goto aW
aX:
	d7 = m.G0
	P = d7 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	Q = P
	goto aY
aZ:
	m.StepsLeft = b - 1
	d9 = Fn171(m, 2, Q)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a2
	}
	bk = d9
	goto a0
a1:
	m.G0 = Q + 16
	bm = bk
	goto g
I:
	m.StepsLeft = b - 1
	en = Fn183(m, d, R)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		g = R
		h = z
		i = K
		j = d
		k = L
		l = 6
		goto a
	}
	bn = en
	goto J
L:
	m.StepsLeft = b
	return d
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, al, d, i int32
	var R, S, B, C, T, am, an, ao, ap, aq, ar, as, j, at, au, U int32
	var V, t, b, D, av, E, aw, F, u, k, l, ax, v, ay, W, az int32
	var aA, G, aB, H, aC, w, aD, aE, X, aF, Y, I, J, x, aG, Z int32
	var f, y, aH, aI, K, n, o, aJ, z, aK, aL, aM, L, aN, N, aO int32
	var A, aP, aQ, aR, O, P, Q, aS, aT, aU, aV, aW, p, q, r, s int32
	var aX, aY, aZ, a0, a1, a2, g, a3, a4, a5 int32
	_, _ = aQ, aU
	h = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = l0
	i = l1
	R = h
	S = h
	B = h
	C = h
	T = h
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	j = h
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	t = R
	b = S
	D = T
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	u = t
	k = B
	l = C
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	v = u
n:
	ay = m.G1
	W = 0
	if base.B2i32(ay == W)|base.B2i32(j == W) != 0 {
		goto o
	}
	G = v
p:
	aB = m.G1
	if aB == 0 {
		I = G
		J = k
		x = l
		goto b
	}
	H = G
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	w = H
s:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	Y = w
u:
	I = Y
	J = k
	x = l
b:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	f = I
	y = J
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	n = y
	o = x
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	z = f
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	L = z
C:
	aN = m.G1
	if aN == 0 {
		O = L
		P = n
		Q = o
		goto c
	}
	N = L
D:
	aO = m.G1
	if aO == 0 {
		goto E
	}
	A = N
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
H:
	O = A
	P = n
	Q = o
c:
	aS = m.G1
	if aS == 0 {
		goto I
	}
J:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
d:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = af
	i = al
	R = ag
	S = ah
	B = ai
	C = aj
	T = ak
	goto f
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = s
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = c
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = as
	goto h
i:
	au = m.G0
	U = au - 80
	m.G0 = U
	V = i & 255
	t = base.B2i32(V != 127)
	b = U
	D = V
	goto j
k:
	if t != 0 {
		I = t
		J = B
		x = C
		goto b
	}
	E = int32(uint32(i)>>8) & 255
	if uint32(E) <= 31 {
		goto M
	}
	F = 0
N:
	u = E
	k = F
	l = base.B2i32(F == 0)
	goto l
M:
	aw = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[82])))
	F = aw
	goto N
m:
	if l != 0 {
		H = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	v = b - -64
	goto n
o:
	m.StepsLeft = c - 1
	az = Fn3921(m, d, 16906360, v)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		p = v
		q = k
		r = l
		s = 0
		goto a
	}
	G = az
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	w = b + 48
	goto s
t:
	m.StepsLeft = c - 1
	aE = Fn3921(m, d, 16862185, w)
	a = m.M
	c = m.StepsLeft
	X = 1
	aF = m.G1
	if aF == X {
		p = w
		q = k
		r = l
		s = X
		goto a
	}
	Y = aE
	goto u
v:
	Z = i & 127
	f = Z
	y = base.B2i32(125 < uint32(Z-1))
	goto w
x:
	if y != 0 {
		O = f
		P = y
		Q = x
		goto c
	}
	if uint32(f) <= 31 {
		goto O
	}
	K = 0
P:
	n = K
	o = base.B2i32(K == 0)
	goto y
O:
	aI = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[82])))
	K = aI
	goto P
z:
	if o != 0 {
		N = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	z = b + 32
	goto A
B:
	m.StepsLeft = c - 1
	aL = Fn3921(m, d, 16906368, z)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		p = z
		q = n
		r = o
		s = 2
		goto a
	}
	L = aL
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	A = b + 16
	goto F
G:
	m.StepsLeft = c - 1
	aQ = Fn3921(m, d, 16862193, A)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		p = A
		q = n
		r = o
		s = 3
		goto a
	}
	goto H
I:
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(i)>>8) & 255
	goto J
K:
	m.StepsLeft = c - 1
	aU = Fn3921(m, d, 16862026, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		p = O
		q = P
		r = Q
		s = 4
		goto a
	}
	goto d
L:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aD, aE, aF, aG, aH, c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, i, g, f, Y, l, n, o, p, q, r, aS, aT, aU, aV, aW int32
	var aX, aY, s, aZ, a0, Z, j, aa, ab, a1, ac, ad, a2, a3, a4, a5 int32
	var a6, ae, a7, a8, t, af, a9, ba, bb, bc, bd, be, bf, ag, bg, bh int32
	var bi, B, bj, ah, bk, bl, ai, bm, bn, aj, bo, bp, bq, br, bs, bt int32
	var ak, bu, bv, bw, al, bx, u, by, am, an, bz, h, k, C, v, w int32
	var x, ao, bA, D, E, ap, aq, ar, F, G, bB, as, bC, bD, H, at int32
	var bE, bF, bG, y, I, J, bH, bI, au, K, z, bJ, A, bK, L, av int32
	var bL, bM, N, bN, aw, ax, ay, az, aA, aB, aC, bO, bP, O, bQ, bR int32
	var bS, P, Q, R, S, T, U, V, W, X, bT, bU, bV, bW, bX, bY int32
	var d, bZ, b0, b1 int32
	e = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	i = l0
	g = l1
	f = l2
	Y = e
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	s = e
h:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+112)))
	j = Z
	aa = Z
j:
	if aa != 0 {
		goto k
	}
	ab = aZ
l:
	if ab != 0 {
		goto m
	}
	an = j
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	h = l
	k = n
	C = o
	v = p
	w = q
	x = r
p:
	ao = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto r
	}
	A = ao
s:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		ao = A
		goto q
	}
	N = A
b:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	aw = N
	ax = h
	ay = k
	az = C
	aA = v
	aB = w
	aC = x
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	O = i
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 40
	aH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aI
	g = aR
	f = aJ
	Y = aK
	l = aL
	n = aM
	o = aN
	p = aO
	q = aP
	r = aQ
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 40
	m.StepsLeft = b
	return
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	s = aY
	goto h
i:
	j = Y
	aa = 1
	goto j
k:
	ab = 1
	goto l
m:
	a1 = m.G1
	ac = 0
	if base.B2i32(a1 == ac)|base.B2i32(s == ac) != 0 {
		goto C
	}
	u = j
D:
	by = m.G1
	if u != 0 {
		goto E
	}
	am = 1
F:
	if am == 0 {
		aw = u
		ax = l
		ay = n
		az = o
		aA = p
		aB = q
		aC = r
		goto w
	}
	an = u
	goto n
C:
	ad = 0
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	t = j
	af = ad
H:
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	ag = ad
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	B = af
L:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(ag == ah) != 0 {
		goto M
	}
	ai = t
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		P = i
		Q = j
		R = l
		S = n
		T = o
		U = p
		V = q
		W = r
		X = 0
		goto a
	}
	u = al
	goto D
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = a7
	af = a8
	goto H
P:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	al = 0
	goto c
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = bf
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	B = bi
	goto L
M:
	m.StepsLeft = b - 1
	bk = Fn1043(m, t, 17208608)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto P
	}
	ai = bk
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if B == bn {
		goto Q
	}
	aj = 0
R:
	al = aj
	goto c
Q:
	aj = 6
	goto R
E:
	am = by
	goto F
o:
	h = f + 8
	k = f + 16
	C = g + 24
	v = f + 12
	w = f + 20
	x = g + 28
	goto p
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D <= 0 {
		z = D
		goto d
	}
	E = D
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = 4
	ar = f + aq
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	bB = base.I32_rem_s(F, G)
	as = ap + bB<<(uint(aq)%32)
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	if bC != 5 {
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if bD == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 5
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	y = bG
V:
	if 0 < y {
		E = y
		goto S
	}
	z = y
d:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ != 0 {
		N = z
		goto b
	}
	A = z
	goto s
T:
	I = E
	J = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = base.I32_rem_s(J, G)
	bI = *(*int32)(unsafe.Add(a, uint32(ap+bH<<4)))
	if 2 <= uint32(bI-5) {
		N = I
		goto b
	}
	au = 1
	K = I - au
	if K != 0 {
		I = K
		J = J + au
		goto W
	}
	z = K
	goto d
U:
	H = 1
	at = E - H
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	bE = base.I32_rem_s(F+H, G)
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bF + H
	y = at
	goto V
t:
	L = 1
	av = 0
	m.StepsLeft = b - 1
	Fn3141(m, i, g, L, av, av)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == L {
		P = i
		Q = A
		R = h
		S = k
		T = C
		U = v
		V = w
		W = x
		X = L
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return
x:
	bP = *(*int32)(unsafe.Add(a, _consts[83]))
	O = bP
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, O, 16778536, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		P = O
		Q = aw
		R = ax
		S = ay
		T = az
		U = aA
		V = aB
		W = aC
		X = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, Y, Z, i, aa, ab, ac, ad, ae, af, ag int32
	var o, ah, ai, p, aj, c, q, d, r, ak, al, am, s, t, u, j int32
	var k, v, w, x, y, an, z, A, e, B, C, D, E, ao, F, G int32
	var H, ap, aq, I, J, K, L, N, l, O, ar, as, f, at, au, P int32
	var av, aw, g, ax, Q, R, ay, az, n, aA, aB, aC, aD, aE, aF, S int32
	var aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO int64
	h = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	i = l0
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	o = h
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	c = i
	q = l3
	d = h
	r = h
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	g = c
k:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(o == Q) != 0 {
		goto l
	}
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	n = g
b:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = Z
	goto e
p:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + S
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + S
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
	o = ag
	goto g
h:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	p = l1 + 80
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	c = aj
	q = base.B2i32(l3 == 0)
	d = p
	r = ai
	goto i
j:
	if q == 0 {
		goto q
	}
	if c != 4 {
		goto c
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(al)
a:
	n = 1
	goto b
r:
	if l5 != 0 {
		n = 0
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	g = aw
	goto k
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
	if am != 0 {
		goto r
	}
	s = l1 + 56
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = l1 + 68
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	k = l1 - -64
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if j <= v {
		goto s
	}
	N = j
	l = v
	O = t
t:
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	as = base.I32_rem_s(ar+l, N)
	f = O + as<<4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+96))))
	if au&4 == 0 {
		goto a
	}
	P = l1 + 100
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 3
	goto a
q:
	if c != 4 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
s:
	m.StepsLeft = b - 1
	w = Fn6055(m, t, j<<5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	y = l1 + 60
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	z = x - an
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if z < A {
		goto u
	}
	I = A
	J = w
	K = x
v:
	L = K << 1
	*(*int32)(unsafe.Add(a, uint32(l1+68))) = L
	N = L
	l = I
	O = J
	goto t
u:
	e = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	D = 4
	E = B + (C+e)<<(uint(D)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	F = (C-ao+e)<<(uint(D)%32) + B
	aN = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aO
	G = e + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	if G < H {
		e = G
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	I = H
	J = ap
	K = aq
	goto v
l:
	R = 0
	m.StepsLeft = b - 1
	Fn1016(m, g, 16857785, R)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto p
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return n
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, n, g, e int32
	var Z, aa, F, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, ab, v, f int32
	var aV, aW, ac, G, aX, aY, aZ, a0, a1, H, a2, a3, a4, o, ad, ae int32
	var a5, a6, a7, a8, a9, ba, bb, I, bc, bd, be, w, J, bf, af, bg int32
	var bh, c, bi, bj, bk, ag, bl, bm, ah, ai, K, aj, bn, ak, al, am int32
	var an, bo, bp, bq, br, bs, bt, L, bu, bv, bw, ao, bx, ap, aq, N int32
	var by, bz, x, j, bA, bB, bC, bD, bE, bF, y, bG, bH, bI, bJ, z int32
	var O, P, Q, bK, bL, bM, bN, bO, bP, bQ, bR, ar, as, bS, bT, at int32
	var bU, bV, bW, bX, bY, bZ, b0, A, b1, b2, b3, au, av, b4, d, b5 int32
	var B, b6, aw, k, b7, C, ax, b8, ay, R, S, T, U, b9, ca, cb int32
	var D, V, cc, cd, E, ce, cf, cg, az, W, aA, ch, ci, X, Y, cj int32
	var ck, cl, p, q, r, s, t, cm, cn, co, cp, cq, cr, l, cs, ct int32
	var cu int32
	u = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	n = l0
	g = l1
	e = l2
	Z = u
	aa = u
	F = u
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	i = u
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	v = Z
	f = aa
l:
	aV = m.G1
	if aV|v != 0 {
		goto m
	}
	aq = 1
	N = e<<(uint(aq)%32) | aq
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	x = N
	j = F
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	d = n
r:
	b5 = m.G1
	if b5 != 0 {
		goto s
	}
	B = base.B2i32(d == 0)
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	T = B
	U = j
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	D = T
	V = U
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	E = d
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	az = E
	W = D
	aA = V
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	X = az
	Y = g
H:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	cl = m.G1
	if cl == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = aG
	g = aL
	e = aH
	Z = aI
	aa = aJ
	F = aK
	goto h
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = t
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	m.StepsLeft = b
	return 0
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto j
k:
	aU = m.G0
	ab = aU - 32
	m.G0 = ab
	v = base.B2i32(e+1073741824 < 0)
	f = ab
	goto l
m:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(i == ac) != 0 {
		goto L
	}
	ap = v
M:
	N = ap
	goto n
L:
	G = 0
	aX = m.G1
	if aX == 2 {
		goto N
	}
	o = e
	ad = G
	ae = G
O:
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	I = G
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	w = ad
	J = ae
S:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(I == af) != 0 {
		goto T
	}
	c = w
U:
	bi = m.G1
	if bi == 0 {
		goto V
	}
W:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(I == 1) != 0 {
		goto X
	}
Y:
	bm = m.G1
	if bm == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		p = n
		q = g
		r = v
		s = F
		t = 0
		goto a
	}
	ap = ao
	goto M
N:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o = a2
	ad = a4
	ae = a3
	goto O
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = an
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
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
	I = bb
	goto Q
R:
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	w = be
	J = bd
	goto S
T:
	m.StepsLeft = b - 1
	bg = Fn1440(m, w, J, 10, 20)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		am = w
		an = 0
		goto e
	}
	c = bg
	goto U
V:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bj&-253953 | 57344
	goto W
X:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bl = m.G1
	if bl == ag {
		am = c
		an = ag
		goto e
	}
	goto Y
Z:
	ah = o >> 31
	ai = ah ^ o - ah
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&16384 != 0 {
		goto aa
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ai
	ak = K
	al = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = al
	if o < 0 {
		goto ac
	}
ad:
	ao = c
	goto d
aa:
	aj = K&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = aj
	al = ai
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak & -8193
	goto ad
o:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bz = *(*int32)(unsafe.Add(a, _consts[85]))
	x = bz
	j = f + 28
	goto p
q:
	bB = m.G1
	if bB == 2 {
		goto ae
	}
	z = n
	O = x
	P = j
	Q = 1
af:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto ag
	}
	ar = 0
ah:
	if base.B2i32(bK == 0)|base.B2i32(ar == 0) != 0 {
		goto ai
	}
	at = z
aj:
	bU = m.G1
	if bU == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	b4 = m.G1
	if b4 == av {
		p = n
		q = g
		r = x
		s = j
		t = av
		goto a
	}
	d = au
	goto r
ae:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bG
	O = bH
	P = bJ
	Q = bI
	goto af
al:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = as
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = P
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	au = 0
	goto f
ag:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ar = bR
	goto ah
ai:
	as = 0
	m.StepsLeft = b - 1
	bS = Fn4948(m, z, O, Q, P, as)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto al
	}
	at = bS
	goto aj
ak:
	au = at
	goto f
s:
	B = x
	goto t
u:
	if B != 0 {
		R = B
		S = j
		goto b
	}
	aw = d & 3
	if aw != 0 {
		R = aw
		S = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	b7 = base.B2i32(k&31 != 5)
	if k&31 != 5 {
		R = b7
		S = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C < e {
		D = C
		V = k
		goto z
	}
	if e < C {
		az = d
		W = C
		aA = k
		goto F
	}
	if g == 0 {
		goto c
	}
	ax = d + 12
	if k&8192 != 0 {
		goto am
	}
	ay = ax
an:
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, g, ay, e)
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return d
b:
	T = R
	U = S
	goto v
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b8
	goto an
w:
	m.StepsLeft = b - 1
	Fn1019(m, d, 5)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		p = d
		q = g
		r = T
		s = U
		t = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	cd = *(*int32)(unsafe.Add(a, _consts[9]))
	E = cd
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16854814, f)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		p = E
		q = g
		r = D
		s = V
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	X = ci
	Y = f + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, X, 16854926, Y)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		p = X
		q = Y
		r = W
		s = aA
		t = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3297(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aY, aZ, a0, a1, a2, ai, a3, a4, d, aj, a5, a6, a7, a8, a9 int32
	var ba, bb, j, bc, q, bd, ak, k, al, h, am, be, bf, an, l, bg int32
	var bh, bi, bj, bk, n, bl, bm, bn, bo, bp, c, ao, ap, F, G, bq int32
	var br, bs, bt, bu, bv, bw, r, bx, aq, s, t, by, ar, bz, as, bA int32
	var bB, e, bC, u, H, v, w, bD, at, au, x, y, bE, av, bF, bG int32
	var aw, bH, ax, I, bI, bJ, ay, bK, az, aA, J, K, bL, bM, bN, bO int32
	var aB, g, bP, L, N, O, P, Q, bQ, bR, bS, bT, bU, bV, o, bW int32
	var bX, bY, bZ, b0, b1, aC, z, b2, b3, aD, aE, b4, i, b5, aF, b6 int32
	var b7, R, b8, b9, ca, S, cb, cc, cd, ce, cf, cg, T, ch, ci, cj int32
	var U, V, W, ck, cl, cm, cn, co, cp, cq, X, cr, aG, aH, cs, ct int32
	var cu, cv, cw, aI, cx, cy, A, aJ, cz, cA, cB, cC, cD, cE, cF, aK int32
	var cG, cH, f, aL, cI, B, Y, cJ, aM, Z, cK, cL, aN, cM, cN, cO int32
	var cP, cQ, cR, cS, aO, cT, cU, cV, aP, cW, aa, cX, cY, cZ, c0, c1 int32
	var c2, ab, c3, c4, c5, C, ac, ad, c6, c7, c8, c9, da, db, dc, ae int32
	var dd, aQ, de, df, af, dg, aR, dh, di, aS, aT, dj, dk, dl, dm, dn int32
	var do, ag, dp, dq, dr, aU, ds, dt, aV, aW, du, dv, dw, dx, dy, dz int32
	var ah, dA, dB, dC, dD, dE, D, E, dF, dG, dH, dI, dJ, dK, aX, dL int32
	var dM, dN int32
	p = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	d = l0
	aj = p
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	j = p
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	q = base.B2i32(d == 0)
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	h = q
	am = p
q:
	be = m.G1
	if be == 0 {
		goto r
	}
s:
	bf = m.G1
	an = 0
	if base.B2i32(bf == an)|base.B2i32(j == an) != 0 {
		goto t
	}
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	aC = h
w:
	z = aC
e:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	i = z
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	R = i
B:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	S = R
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = a3
	aj = a4
	goto k
c:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = E
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = d
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = D
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	m.StepsLeft = b
	return
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	j = bb
	goto m
n:
	q = aj
	goto o
p:
	if q != 0 {
		i = q
		goto b
	}
	ak = d & 3
	if ak != 0 {
		i = ak
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	al = k & 31
	if al == 27 {
		i = k
		goto b
	}
	if k&2048 != 0 {
		i = k
		goto b
	}
	h = k
	am = base.B2i32(al != 5)
	goto q
r:
	if am != 0 {
		z = h
		goto e
	}
	if h&49152 == 0 {
		z = h
		goto e
	}
	goto s
t:
	l = 0
	bg = m.G1
	if bg == 2 {
		goto H
	}
	c = d
	ao = l
	ap = l
	F = l
	G = l
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	r = l
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	s = ao
	t = ap
M:
	by = m.G1
	if t != 0 {
		goto N
	}
	ar = 1
O:
	if ar == 0 {
		g = s
		goto a
	}
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(r == as) != 0 {
		goto P
	}
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	u = s
	H = t
	v = F
	w = G
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	x = u
	y = H
U:
	bE = m.G1
	if y != 0 {
		goto V
	}
	av = 1
W:
	if av != 0 {
		goto X
	}
	I = x
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	az = I
	aA = y
aa:
	J = az
	K = aA
ab:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(r == 2) != 0 {
		goto ac
	}
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	aB = J
af:
	g = aB
a:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
f:
	bZ = m.G1
	if bZ == 1 {
		D = h
		E = 0
		goto c
	}
	goto u
H:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bl
	ao = bp
	ap = bm
	F = bo
	G = bn
	goto I
d:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = Q
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = O
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	goto f
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	r = bw
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	s = aq
	t = base.B2i32(aq&1074321408 == 0)
	goto M
N:
	ar = by
	goto O
P:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		L = s
		N = t
		O = F
		P = G
		Q = 0
		goto d
	}
	goto Q
R:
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
	bC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = e
	H = 1
	v = base.B2i32(uint32(e&532676608) < 12582912)
	w = bC
	goto S
T:
	if v != 0 {
		J = u
		K = H
		goto ab
	}
	at = 127
	au = int32(uint32(u)>>22) & at
	x = au
	y = base.B2i32(au != at)
	goto U
V:
	av = bE
	goto W
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(r == 1) != 0 {
		goto ah
	}
	ax = x
ai:
	I = ax
	goto Y
ah:
	m.StepsLeft = b - 1
	bG = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bH = m.G1
	if bH == aw {
		L = x
		N = y
		O = v
		P = w
		Q = aw
		goto d
	}
	ax = bG
	goto ai
Z:
	m.StepsLeft = b - 1
	bJ = Fn611(m, I)
	a = m.M
	b = m.StepsLeft
	ay = bJ + 12
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = ay
	aA = bK
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn3975(m, c, w, 0, K)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		L = J
		N = K
		O = v
		P = w
		Q = 2
		goto d
	}
	goto ad
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = bO
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = g & -3145729
	goto f
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = b1
	goto w
x:
	if z&1040384 != 0 {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aD = b3
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	b4 = base.B2i32(aE != 2)
	if aE != 2 {
		R = b4
		goto B
	}
	m.StepsLeft = b
	return
aj:
	aD = d + 8
	goto ak
y:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b6 = m.G1
	if b6 == aF {
		D = i
		E = aF
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	b9 = Fn4347(m, 3169)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		D = R
		E = 2
		goto c
	}
	S = b9
	goto D
E:
	cc = m.G1
	if cc == 2 {
		goto al
	}
	U = S
	V = 0
	W = d
am:
	ck = m.G1
	if ck == 2 {
		goto an
	}
	X = p
ao:
	cr = m.G1
	aG = 0
	if base.B2i32(cr == aG)|base.B2i32(X == aG) != 0 {
		goto ap
	}
	aa = V
aq:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(X == 1) != 0 {
		goto ar
	}
as:
	dt = m.G1
	if dt == 0 {
		goto at
	}
au:
	dD = m.G1
	if dD == 1 {
		D = S
		E = 3
		goto c
	}
	goto F
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	ci = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cj
	V = ci
	W = ch
	goto am
g:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aW
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = W
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aV
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	goto au
an:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	X = cq
	goto ao
ap:
	aH = 0
	cs = m.G1
	if cs == 2 {
		goto av
	}
	A = 16851772
	aJ = aH
aw:
	cz = m.G1
	if cz == 2 {
		goto ax
	}
	aK = aH
ay:
	cG = m.G1
	if cG == 0 {
		goto az
	}
	B = A
	Y = aJ
aA:
	cJ = m.G1
	aM = 0
	if base.B2i32(cJ == aM)|base.B2i32(aK == aM) != 0 {
		goto aB
	}
	aN = B
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		aV = V
		aW = 0
		goto g
	}
	aa = aP
	goto aq
av:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aI)))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	A = cx
	aJ = cy
	goto aw
aE:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = Z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = B
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = Y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aP = 0
	goto h
ax:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aK = cF
	goto ay
az:
	cH = m.G0
	f = cH - 32
	m.G0 = f
	m.StepsLeft = b - 1
	aL = Fn6046(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cI
	B = f + 12
	Y = f
	goto aA
aB:
	Z = 0
	m.StepsLeft = b - 1
	cK = Fn3981(m, B, Z, Z)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aE
	}
	aN = cK
	goto aC
aD:
	m.G0 = Y + 32
	aP = aN
	goto h
ar:
	cY = m.G1
	if cY == 2 {
		goto aF
	}
	C = aa
	ac = W
	ad = U
aG:
	c6 = m.G1
	if c6 == 2 {
		goto aH
	}
	ae = 0
aI:
	dd = m.G1
	aQ = 0
	if base.B2i32(dd == aQ)|base.B2i32(ae == aQ) != 0 {
		goto aJ
	}
	af = C
aK:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(ae == 1) != 0 {
		goto aL
	}
aM:
	di = m.G1
	if di == 0 {
		goto aN
	}
aO:
	aU = 1
	ds = m.G1
	if ds == aU {
		aV = aa
		aW = aU
		goto g
	}
	goto as
aF:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	C = c3
	ac = c4
	ad = c5
	goto aG
i:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aT
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto aO
aH:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ae = dc
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn1052(m, C, ac, ad)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		aS = C
		aT = 0
		goto i
	}
	af = de
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1138(m, af)
	a = m.M
	b = m.StepsLeft
	aR = 1
	dh = m.G1
	if dh == aR {
		aS = af
		aT = aR
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, A, c, p, q, ab, B, C, g, r, D, E, F, G, d int32
	var h, H, e, I, i, ac, s, J, ad, K, L, N, O, f, t, ae int32
	var P, u, j, Q, k, af, v, ag, ah, R, S, T, U, ai, w, V int32
	var W, x, l, X, n, aj, y, ak, al, Y, Z, aa, am int32
	o = 4
	z = l1 + o
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = (c + p) & 3
	ab = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(B) < uint32(c) {
		goto e
	}
	E = A
	F = p
f:
	*(*int32)(unsafe.Add(a, uint32(E+F))) = ab + 3
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(c) <= uint32(G) {
		d = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
	d = c
c:
	h = 4 - q
	if q == 0 {
		f = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = d + h
	if uint32(H) < uint32(e) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ad
	L = d
h:
	if h != 0 {
		goto i
	}
j:
	N = l1 + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(e) <= uint32(O) {
		f = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	f = e
a:
	if q != 0 {
		goto k
	}
	t = 0
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = f + u
	if uint32(P) < uint32(j) {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = ah
	S = f
n:
	if u != 0 {
		goto o
	}
p:
	T = 0
	U = l1 + 4
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(j) <= uint32(ai) {
		w = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	w = T
d:
	if t == 3 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = 3 - t
	l = W + x
	if uint32(V) < uint32(l) {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = al
	Z = W
r:
	if x != 0 {
		goto s
	}
t:
	aa = l1 + 4
	am = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(l) <= uint32(am) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = l
b:
	m.StepsLeft = b
	return w
e:
	C = B
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = C << 1
	if uint32(g) < uint32(c) {
		C = g
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = g
	m.StepsLeft = b - 1
	r = Fn6055(m, p, g)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 0 {
		d = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	E = D
	F = r
	goto f
g:
	I = H
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = I << 1
	if uint32(i) < uint32(e) {
		I = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = i
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn6055(m, ac, i)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 0 {
		f = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	K = s
	L = J
	goto h
i:
	base.MemoryCopy(m, K+L, int32(17122160), h)
	goto j
k:
	t = h
	goto l
m:
	Q = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = Q << 1
	if uint32(k) < uint32(j) {
		Q = k
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = k
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn6055(m, af, k)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		R = v
		S = ag
		goto n
	}
	w = -5
	goto d
o:
	base.MemoryCopy(m, R+S, ae, u)
	goto p
q:
	X = V
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = X << 1
	if uint32(n) < uint32(l) {
		X = n
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = n
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn6055(m, aj, n)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	ak = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = y
	Z = ak
	goto r
s:
	base.MemoryCopy(m, Y+Z, int32(17122160), x)
	goto t
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, l, h, f, J, K, L, N, O, P, Q, R, S, ay int32
	var az, aA, aB, aC, aD, aE, n, aF, T, u, v, w, aG, U, o, x int32
	var y, z, V, A, i, g, B, aH, aI, C, aJ, aK, aL, p, aM, W int32
	var aN, aO, X, aP, aQ, Y, j, k, aR, aS, q, aT, Z, aU, aV, aa int32
	var aW, ab, r, aX, aY, s, aZ, a0, a1, ac, a2, a3, ad, ae, t, a4 int32
	var af, ag, D, E, a5, F, G, H, I, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	l = l0
	h = l1
	f = l2
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	R = e
	S = e
d:
	ay = m.G1
	if ay == 2 {
		goto e
	}
	n = e
f:
	aF = m.G1
	if aF == 0 {
		goto g
	}
	u = J
	v = L
	w = N
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	U = v
	o = P
	x = Q
	y = R
	z = S
j:
	V = u
	A = K
	i = U
	g = w
	B = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = m.G1
	if aH == 0 {
		goto l
	}
	C = V
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	p = C
o:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(n == W) != 0 {
		goto p
	}
	X = p
q:
	aP = m.G1
	if aP != 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aQ
s:
	j = X
	k = Y
t:
	aR = m.G1
	if aR == 0 {
		goto u
	}
	q = A
v:
	aT = m.G1
	if q != 0 {
		goto w
	}
	Z = 1
x:
	if Z != 0 {
		goto y
	}
	r = k
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	s = q
B:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	ac = s
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	af = i
	ag = g
F:
	D = af
	E = ag
b:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 48
	al = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = am
	h = ax
	f = an
	J = ao
	K = ap
	L = aq
	N = ar
	O = as
	P = at
	Q = au
	R = av
	S = aw
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 48
	m.StepsLeft = b
	return 0
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(uint32(h) <= uint32(T))
	v = 0
	w = T
	goto h
i:
	if u != 0 {
		D = v
		E = w
		goto b
	}
	U = 0
	o = f + 8
	x = f + 12
	y = f + 48
	z = f + 20
	goto j
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	C = base.B2i32(aI != 1)
	goto m
n:
	if C != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(z)))
		p = aL
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = aK
	k = 1
	goto t
p:
	m.StepsLeft = b - 1
	aN = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		F = p
		G = A
		H = B
		I = 0
		goto a
	}
	X = aN
	goto q
r:
	Y = B
	goto s
u:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	q = base.B2i32(k == aS)
	goto v
w:
	Z = aT
	goto x
y:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	ab = k
I:
	r = ab
	goto z
H:
	m.StepsLeft = b - 1
	aV = Fn3529(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aW = m.G1
	if aW == aa {
		F = j
		G = q
		H = k
		I = aa
		goto a
	}
	ab = aV
	goto I
A:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	s = aY
	goto B
C:
	m.StepsLeft = b - 1
	a0 = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, j, 4, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		F = j
		G = s
		H = r
		I = 2
		goto a
	}
	ac = a0
	goto D
E:
	if ac == 0 {
		D = i
		E = g
		goto b
	}
	a3 = base.I32_div_u_s(-2147483601-j, int32(10))
	ad = base.B2i32(uint32(i) <= uint32(a3))
	if ad == 0 {
		goto J
	}
	ae = i*10 + j - 48
	t = g + r
	a4 = base.B2i32(uint32(t) < uint32(h))
	if uint32(t) < uint32(h) {
		V = a4
		A = ad
		i = ae
		g = t
		B = r
		goto k
	}
	af = ae
	ag = t
	goto F
J:
	m.StepsLeft = b
	return -1
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	m.StepsLeft = b
	return D
}
func Fn3605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, aE, i int32
	var j, c, q, J, K, L, x, aF, aG, aH, aI, aJ, aK, aL, y, aM int32
	var e, aN, r, aO, s, aP, N, t, aQ, z, k, O, P, Q, R, A int32
	var S, T, U, B, V, W, aR, o, X, aS, aT, C, u, v, aU, Y int32
	var aV, aW, l, aX, D, aY, Z, w, aZ, aa, a0, ab, a1, E, a2, ac int32
	var ad, ae, a3, af, d, ag, a4, F, a5, ah, G, a6, a7, a8, a9, ba int32
	var ai, aj, bb, ak, al, H, I, f, bc, am, an, ao, ap, aq, bd, be int32
	var bf, bg, bh, bi, h, bj, bk, bl int32
	var p, ar int64
	n = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	i = l0
	j = l1
	c = l2
	q = l3
	J = n
	K = n
	L = n
	x = n
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	y = n
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	C = J
	u = K
	v = L
l:
	aU = m.G1
	Y = 0
	if base.B2i32(aU == Y)|base.B2i32(y == Y) != 0 {
		goto m
	}
	l = u
n:
	aX = m.G1
	if aX != 0 {
		goto o
	}
	D = base.B2i32(0 <= l)
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	w = c
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(y == 1) != 0 {
		goto s
	}
	E = l
t:
	a2 = m.G1
	if a2|E == 0 {
		ai = w
		aj = q
		goto u
	}
	ac = w
	ad = q
	ae = E
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	ai = ac
	aj = ad
u:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 32
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = ax
	j = aE
	c = ay
	q = az
	J = aA
	K = aB
	L = aC
	x = aD
	goto h
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aq
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ap
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 32
	m.StepsLeft = b
	return 0
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto j
k:
	m.StepsLeft = b - 1
	e = Fn6052(m, 44)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = p
	*(*int64)(unsafe.Add(a, uint32(e+12))) = p
	*(*int64)(unsafe.Add(a, uint32(e+20))) = p
	*(*int64)(unsafe.Add(a, uint32(e+28))) = p
	*(*int64)(unsafe.Add(a, uint32(e+36))) = p
	if c&3 == 0 {
		k = c
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 0 {
		goto z
	}
	r = c + 1
	if r&3 == 0 {
		k = r
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		o = r
		goto c
	}
	s = c + 2
	if s&3 == 0 {
		k = s
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP == 0 {
		o = s
		goto c
	}
	N = 3
	t = c + N
	if t&N == 0 {
		k = t
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aQ == 0 {
		o = t
		goto c
	}
	z = c + 4
	if z&3 != 0 {
		o = z
		goto c
	}
	k = z
b:
	O = k - 5
	P = k - 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	A = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = A
		goto A
	}
	U = R
	B = A
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aR != 0 {
		U = W
		B = B + V
		goto B
	}
	o = W
c:
	X = o - c
C:
	aS = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	C = e
	u = aT
	v = X + c
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return -5
z:
	X = 0
	goto C
m:
	m.StepsLeft = b - 1
	aV = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, 17246668, c, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		an = c
		ao = u
		ap = x
		aq = 0
		goto e
	}
	l = aV
	goto n
o:
	D = x
	goto p
q:
	if D != 0 {
		w = 0
		goto r
	}
	Z = j + 44
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	*(*int32)(unsafe.Add(a, uint32(j+40))) = c
	ac = c
	ad = Z
	ae = l
	goto v
s:
	aa = 0
	m.StepsLeft = b - 1
	a0 = Fn3602(m, C, l, aa, aa, j)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a1 = m.G1
	if a1 == ab {
		an = w
		ao = l
		ap = D
		aq = ab
		goto e
	}
	E = a0
	goto t
w:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 0 {
		goto f
	}
	d = af
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(ag-8) {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn3575(m, a5)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		d = ah
		goto D
	}
f:
	m.StepsLeft = b
	return ae
a:
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
F:
	ba = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn3575(m, ba)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn6053(m, a9)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn3575(m, a8)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn3575(m, a7)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	G = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if G == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn6053(m, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	switch ag {
	case 0:
	case 1:
		goto J
	default:
		goto a
	case 4:
		goto G
	case 5:
		goto I
	case 6:
		goto H
	case 7:
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a4 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F == 0 {
		goto a
	}
	if F == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6053(m, F)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	ak = -1
	switch aj - 42 {
	case 0:
		H = ak
		I = ai
		goto d
	case 1:
		goto K
	default:
		am = -11
	case 8:
		goto L
	}
M:
	m.StepsLeft = b
	return am
d:
	m.StepsLeft = b - 1
	f = Fn6052(m, 44)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 5
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = ar
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = H
	*(*int32)(unsafe.Add(a, uint32(f+12))) = I
	*(*int64)(unsafe.Add(a, uint32(f+32))) = ar
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bc
	am = 0
	goto M
L:
	al = 2
	H = al
	I = al
	goto d
K:
	H = ak
	I = 1
	goto d
N:
	m.StepsLeft = b
	return -5
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, g, u, J, K, v, ac, L, ad, l, n, aR, aS, aT, aU, aV int32
	var aW, aX, p, aY, ae, af, N, q, aZ, ag, a0, a1, r, a2, s, a3 int32
	var h, a4, o, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, d, t, O, w, P, ah, ai, aj, Q, bj, bk, bl, bm, bn int32
	var bo, bp, R, bq, br, ak, bs, bt, bu, al, am, bv, bw, x, y, S int32
	var T, bx, an, by, bz, ao, bA, ap, bB, aq, bC, bD, bE, z, U, V int32
	var W, bF, bG, ar, bH, as, bI, at, au, av, aw, ax, bJ, bK, bL, bM int32
	var bN, bO, j, bP, bQ, bR, ay, bS, bT, X, bU, bV, bW, A, B, C int32
	var bX, bY, Y, Z, aa, ab, bZ, b0, D, b1, b2, b3, c, b4, az, aA int32
	var b5, b6, E, F, G, H, I, b7, b8, b9, ca, cb, cc, f, cd, ce int32
	var cf int32
	var aB, cg, ch int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	g = l0
	u = l1
	J = l2
	K = l3
	v = l4
	ac = k
	L = k
	ad = k
	l = k
	n = k
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	p = k
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	N = ac
	q = ad
j:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(p == ag) != 0 {
		goto k
	}
	r = N
l:
	a2 = m.G1
	if a2 != 0 {
		goto m
	}
	s = base.B2i32(r == 0)
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	h = r
p:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	A = s
	B = l
	C = n
t:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	Y = h
	Z = A
	aa = B
	ab = C
b:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	D = Y
x:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(p == 3) != 0 {
		goto y
	}
	c = D
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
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
	aP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aH
	u = aQ
	J = aI
	K = aJ
	v = aK
	ac = aL
	L = aM
	ad = aN
	l = aP
	n = aO
	goto f
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = I
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 40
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
	p = aX
	goto h
i:
	ae = m.G0
	af = ae - 16
	m.G0 = af
	N = ae
	q = af
	goto j
k:
	m.StepsLeft = b - 1
	a0 = Fn3782(m, g, u)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		E = N
		F = L
		G = l
		H = n
		I = 0
		goto a
	}
	r = a0
	goto l
m:
	s = L
	goto n
o:
	if s != 0 {
		Y = r
		Z = s
		aa = l
		ab = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16819606
	h = r + 4
	goto p
q:
	o = 0
	a5 = m.G1
	if a5 == 2 {
		goto B
	}
	d = g
	t = h
	O = 16804314
	w = q
	P = o
	ah = o
	ai = o
	aj = o
	Q = o
C:
	bj = m.G1
	if bj == 2 {
		goto D
	}
	R = o
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	x = t
	y = ah
	S = ai
	T = aj
G:
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(R == an) != 0 {
		goto H
	}
	ao = x
I:
	bA = m.G1
	if bA == 0 {
		goto J
	}
	z = d
	U = ao
	V = P
	W = Q
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(R == 1) != 0 {
		goto L
	}
	as = z
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
c:
	ay = 1
	bS = m.G1
	if bS == ay {
		E = h
		F = s
		G = l
		H = n
		I = ay
		goto a
	}
	goto r
B:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 36
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ba
	t = bi
	O = bb
	w = bc
	P = bd
	ah = be
	ai = bf
	aj = bg
	Q = bh
	goto C
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ax
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aw
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 36
	goto c
D:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	R = bp
	goto E
F:
	br = m.G0
	ak = br - 16
	m.G0 = ak
	if t != 0 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+40)))
	bu = *(*int32)(unsafe.Add(a, uint32(d+36)))
	al = bt - bu
	am = d + 116
P:
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	bw = *(*int32)(unsafe.Add(a, uint32(d+148)))
	x = bw
	y = ak
	S = al
	T = bv
	goto G
O:
	bs = *(*int32)(unsafe.Add(a, uint32(t+12)))
	al = bs
	am = t + 8
	goto P
H:
	m.StepsLeft = b - 1
	by = Fn1903(m, x)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		at = d
		au = x
		av = P
		aw = Q
		ax = 0
		goto d
	}
	ao = by
	goto I
J:
	ap = d + 208
	bB = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB | 512
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	aq = d + 212
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	bD = *(*int32)(unsafe.Add(a, uint32(d+124)))
	bE = *(*int32)(unsafe.Add(a, uint32(d+128)))
	z = bE
	U = aq
	V = bC
	W = bD
	goto K
L:
	m.StepsLeft = b - 1
	bG = Fn1015(m, V, W, T, S, z, O, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bH = m.G1
	if bH == ar {
		at = z
		au = U
		av = V
		aw = W
		ax = ar
		goto d
	}
	as = bG
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(U))) = as
	m.G0 = y + 16
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(g+116)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if X != bU {
		Y = h
		Z = X
		aa = l
		ab = n
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g+212)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+28)))
	A = X
	B = bW
	C = bV
	goto t
u:
	m.StepsLeft = b - 1
	Fn3778(m, h, C, h, A, B)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		E = h
		F = A
		G = B
		H = C
		I = 2
		goto a
	}
	goto v
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(g+172)))
	D = b0
	goto x
y:
	m.StepsLeft = b - 1
	b2 = Fn2626(m, D, 37, 36)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		E = D
		F = Z
		G = aa
		H = ab
		I = 3
		goto a
	}
	c = b2
	goto z
A:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aB
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9472
	cg = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ch
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = J
	*(*int32)(unsafe.Add(a, uint32(c+24))) = u
	az = g + 176
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aA
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b5&32767 | b6<<15
	m.G0 = q + 16
	m.StepsLeft = b
	return c
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, a3, q, am, an, S, a4, a5, v, ao, ap, aq, T, ar, as, y int32
	var r, D, a6, a7, o, at, c, f, a8, E, a9, F, ba, au, G, bb int32
	var U, w, av, aw, ax, ay, V, az, aA, aB, W, aC, aD, bc, z, aE int32
	var aF, aG, X, Y, aH, aI, bd, Z, be, x, A, i, j, g, k, aa int32
	var ab, ac, H, bf, aJ, ad, aK, bg, aL, aM, bh, aN, bi, ae, bj, aO int32
	var af, aP, I, bk, aQ, aR, bl, s, d, J, ag, aS, K, bm, aT, bn int32
	var L, aU, bo, p, B, e, l, h, n, t, N, ah, u, bp, aV, ai int32
	var aW, bq, aX, aY, br, aZ, bs, bt, a0, bu, aj, bv, O, a1, a2, bw int32
	var ak, P, Q, R, C int32
	al = 0
	a3 = m.G0
	q = a3 - 32
	m.G0 = q
	am = 16807457
	an = *(*int32)(unsafe.Add(b, uint32(l2+4)))
	if an == -2 {
		c = am
		f = al
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = an
	S = 1
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)))
	a5 = int32(*(*int16)(unsafe.Add(b, uint32(a4))))
	v = int32(*(*int16)(unsafe.Add(b, uint32(a5<<(uint(S)%32))+uint32(_consts[86]))))
	if v == -1131 {
		goto i
	}
	ao = (0 - v) & (v >> 31)
	ap = 163
	aq = 15977 - v
	if ap <= aq {
		goto r
	}
	T = aq
s:
	if T <= ao {
		goto i
	}
	ar = 0
	if ar < v {
		goto t
	}
	as = ar
u:
	y = ao
	r = al
	D = as << 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 1 {
		o = r
		goto j
	}
	a6 = int32(*(*int16)(unsafe.Add(b, uint32(D)+uint32(_consts[87]))))
	if y != a6 {
		o = r
		goto j
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(D)+uint32(_consts[88]))))
	if a7 == 64746 {
		o = r
		goto j
	}
	if r == 4 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(q|4+r<<2))) = y
	o = r + 1
j:
	at = y + 1
	if at < T {
		y = at
		r = o
		D = D + 2
		goto v
	}
	switch o + 2 {
	case 0:
		C = o
		goto d
	default:
	case 2:
		goto i
	}
	switch o + 3 {
	case 0:
		C = -2
		goto d
	default:
		c = am
		f = o + 1
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	}
a:
	if c&3 == 0 {
		w = c
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == 0 {
		goto B
	}
	E = c + 1
	if E&3 == 0 {
		w = E
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a9 == 0 {
		z = E
		goto f
	}
	F = c + 2
	if F&3 == 0 {
		w = F
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ba == 0 {
		z = F
		goto f
	}
	au = 3
	G = c + au
	if G&au == 0 {
		w = G
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		z = G
		goto f
	}
	U = c + 4
	if U&3 != 0 {
		z = U
		goto f
	}
	w = U
e:
	av = w - 5
	aw = w - 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 4
	ay = av + ax
	V = aw + ax
	az = *(*int32)(unsafe.Add(b, uint32(V)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = V
		goto C
	}
	aB = ay
	W = V
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1
	aD = aB + aC
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bc != 0 {
		aB = aD
		W = W + aC
		goto D
	}
	z = aD
f:
	aE = z - c
E:
	aF = 1
	aG = aE - f<<(uint(aF)%32) + aF
	if f <= 0 {
		goto F
	}
	X = aG
	Y = q
	aH = f
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = 0
	bd = *(*int32)(unsafe.Add(b, uint32(Y)))
	Z = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[89])))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if be != 34 {
		goto b
	}
	A = aI
	j = aI
	k = Z
	x = A
	i = j
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = g + 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	switch ab - 34 {
	case 0:
		goto H
	case 1, 2, 3, 4, 6, 7, 8, 9:
		ae = aa
		goto k
	case 5:
		goto I
	case 10:
		goto b
	default:
	}
	if ab == 92 {
		goto J
	}
	if ab != 0 {
		ae = aa
		goto k
	}
b:
	m.StepsLeft = a - 1
	bj = Fn6046(m, Z)
	b = m.M
	a = m.StepsLeft
	aO = bj
K:
	af = aO + X
	if X <= af {
		goto L
	}
	C = -2
d:
	m.G0 = q + 32
	m.StepsLeft = a
	return C
i:
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = -2
	c = 16801974
	f = S
	goto a
r:
	T = ap
	goto s
t:
	as = v
	goto u
w:
	c = 16801974
	f = S
	goto a
A:
	c = 16800963
	f = 5
	goto a
z:
	c = 16801023
	f = 4
	goto a
y:
	c = 16801077
	f = 3
	goto a
x:
	c = 16801547
	f = 2
	goto a
B:
	aE = 0
	goto E
o:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bk < I {
		goto M
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = 0
	d = bl
	J = c
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	if ag != 37 {
		goto O
	}
	K = 1
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(J+K))))
	if bm != 115 {
		P = s
		Q = K
		R = K
		goto l
	}
	if f <= s {
		P = s
		Q = K
		R = 1
		goto l
	}
	aT = 2
	bn = *(*int32)(unsafe.Add(b, uint32(q+s<<(uint(aT)%32))))
	L = *(*int32)(unsafe.Add(b, uint32(bn<<(uint(aT)%32))+uint32(_consts[89])))
	aU = 0
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bo != 34 {
		goto c
	}
	B = aU
	l = aU
	n = L
	p = B
	e = l
	h = n
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = h + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch N - 34 {
	case 0:
		goto P
	case 1, 2, 3, 4, 6, 7, 8, 9:
		aj = t
		goto m
	case 5:
		goto Q
	case 10:
		goto c
	default:
	}
	if N == 92 {
		goto R
	}
	if N != 0 {
		aj = t
		goto m
	}
c:
	if d != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	bw = Fn6046(m, L)
	b = m.M
	a = m.StepsLeft
	ak = bw
p:
	P = s + 1
	Q = ak
	R = 2
l:
	s = P
	d = d + Q
	J = R + J
	goto N
F:
	I = aG
	goto o
H:
	aO = i
	goto K
k:
	j = i + 1
	k = ae
	i = j
	g = k
	goto g
J:
	aN = g + 2
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if bi != 92 {
		goto b
	}
	ae = aN
	goto k
I:
	if x == 0 {
		goto T
	}
	aJ = g + 2
	ad = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = ad + 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(ad+aJ))))
	if bg == 39 {
		ad = aK
		goto U
	}
	if aK == x {
		goto V
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if aL == 0 {
		goto b
	}
	if aL == 39 {
		goto b
	}
	aM = g + 3
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if bh != 39 {
		goto b
	}
	j = i + 3
	k = aM
	i = j
	g = k
	goto g
T:
	ac = 0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = ac + 1
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(ac+g+2))))
	if bf == 39 {
		ac = H
		goto W
	}
	A = H
	j = H + i
	k = H + g
	x = A
	i = j
	g = k
	goto g
V:
	A = 0
	j = x + i
	k = x + g
	x = A
	i = j
	g = k
	goto g
L:
	aP = aH - 1
	if aP != 0 {
		X = af
		Y = Y + 4
		aH = aP
		goto G
	}
	I = af
	goto o
M:
	aQ = I << 1
	if aQ < I {
		goto X
	}
	aR = aQ
Y:
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = -1
	goto d
X:
	aR = 2147483647
	goto Y
O:
	aS = 1
	if ag != 0 {
		P = s
		Q = aS
		R = aS
		goto l
	}
	C = 0
	goto d
P:
	if d != 0 {
		goto Z
	}
aa:
	ak = e
	goto p
m:
	if d != 0 {
		goto ab
	}
ac:
	l = e + 1
	n = aj
	e = l
	h = n
	goto h
R:
	a0 = h + 2
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if bu != 92 {
		goto c
	}
	aj = a0
	goto m
Q:
	if p == 0 {
		goto ad
	}
	aV = h + 2
	ai = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = ai + 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ai+aV))))
	if bq == 39 {
		ai = aW
		goto ae
	}
	if aW == p {
		goto af
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if aX == 0 {
		goto c
	}
	if aX == 39 {
		goto c
	}
	aY = h + 3
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if br != 39 {
		goto c
	}
	if d != 0 {
		goto ag
	}
ah:
	l = e + 3
	n = aY
	e = l
	h = n
	goto h
ad:
	ah = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = ah + 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ah+h+2))))
	if bp == 39 {
		ah = u
		goto ai
	}
	if d == 0 {
		goto n
	}
	if u == 0 {
		goto n
	}
	if u == 0 {
		goto n
	}
	base.MemoryCopy(m, d+e, t, u)
n:
	B = u
	l = u + e
	n = u + h
	p = B
	e = l
	h = n
	goto h
af:
	if d == 0 {
		goto q
	}
	if p == 0 {
		goto q
	}
	base.MemoryCopy(m, d+e, t, p)
q:
	B = 0
	l = p + e
	n = p + h
	p = B
	e = l
	h = n
	goto h
ag:
	aZ = d + e
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(t)+2)))
	*(*uint8)(unsafe.Add(b, uint32(aZ)+2)) = uint8(bs)
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	*(*uint16)(unsafe.Add(b, uint32(aZ))) = uint16(bt)
	goto ah
ab:
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(N)
	goto ac
Z:
	bv = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(bv)
	goto aa
S:
	O = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(L+O))))
	*(*uint8)(unsafe.Add(b, uint32(d+O))) = uint8(a1)
	a2 = O + 1
	if a1 != 0 {
		O = a2
		goto aj
	}
	ak = a2 - 1
	goto p
}
func Fn3779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, B, C, D, E, F, i, G, H, I, J, K, L, n, j, l int32
	var o, d, s, N, O, P, Q, R, S, T, e, U, V, t, W, c int32
	var u, X, v, p, Y, w, Z, aa, ab, x, f, ac, y, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, z, A, q, aq, ar, g int32
	var h, as, at, au, av, aw, ax, k, ay, az, aA int32
	var aB, aC int64
	r = 0
	B = m.G1
	if B == 2 {
		goto e
	}
	n = l0
	j = l1
	l = l2
	o = l3
	d = l4
	s = r
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	e = r
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	c = s
	u = r
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	p = n
l:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(e == w) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	f = p
p:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
t:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 4) != 0 {
		goto y
	}
z:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 5) != 0 {
		goto A
	}
B:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
c:
	ap = m.G1
	if ap == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 24
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	n = G
	j = H
	l = I
	o = J
	d = K
	s = L
	goto f
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = h
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 24
	m.StepsLeft = b
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto h
i:
	V = m.G0
	t = V - 48
	m.G0 = t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+208))))
	c = t
	u = base.B2i32(W&32 == 0)
	goto j
k:
	if u != 0 {
		goto c
	}
	if n != 0 {
		goto F
	}
	v = 16830434
G:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	p = c + 32
	goto l
F:
	v = n
	goto G
m:
	m.StepsLeft = b - 1
	Fn3655(m, d, 16915485, p)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		g = p
		h = 0
		goto a
	}
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	if j < 163 {
		goto H
	}
	x = 16822307
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	f = c + 16
	goto p
H:
	x = 16821731
	goto I
q:
	m.StepsLeft = b - 1
	Fn3655(m, d, 16909088, f)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		g = f
		h = y
		goto a
	}
	goto r
s:
	aB = *(*int64)(unsafe.Add(a, uint32(o)))
	aC = *(*int64)(unsafe.Add(a, uint32(o+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	goto t
u:
	m.StepsLeft = b - 1
	Fn3655(m, d, 16861890, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		g = f
		h = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn3655(m, d, 16920840, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		g = f
		h = 3
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn3658(m, j, l, d)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		g = f
		h = 4
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn3655(m, d, 16909086, 0)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		g = f
		h = 5
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn3655(m, d, 16938471, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		g = f
		h = 6
		goto a
	}
	goto c
D:
	switch j - 245 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
b:
	m.G0 = c + 48
	goto E
d:
	aq = *(*int32)(unsafe.Add(a, uint32(q+16)))
	m.StepsLeft = b - 1
	Fn1451(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(q+28)))
	m.StepsLeft = b - 1
	Fn1451(m, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, q)
	a = m.M
	b = m.StepsLeft
	goto b
K:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(A) < 2 {
		goto b
	}
	q = A
	goto d
J:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(z) {
		q = z
		goto d
	}
	goto b
	goto b
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, at, a4, a5, a6, a7, a8, f, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, d, h, D, i, o, au, av, Y, Z, bi, bj, bk, bl, bm, bn int32
	var bo, l, bp, bq, aw, ax, ay, y, p, br, az, E, j, bs, F, bt int32
	var aA, G, H, bu, aB, aC, bv, bw, aa, bx, k, q, r, by, z, bz int32
	var bA, bB, bC, bD, A, bE, bF, bG, bH, bI, c, aD, aE, ab, ac, bJ int32
	var bK, bL, bM, bN, bO, bP, I, bQ, aF, J, K, bR, aG, bS, aH, bT int32
	var bU, e, bV, L, ad, N, O, bW, aI, aJ, P, Q, bX, aK, bY, bZ int32
	var aL, b0, aM, ae, b1, b2, aN, b3, aO, aP, af, ag, b4, b5, b6, b7 int32
	var aQ, n, b8, ah, ai, aj, ak, al, b9, ca, cb, cc, cd, ce, B, cf int32
	var cg, ch, aR, ci, cj, aS, ck, cl, cm, cn, co, aT, cp, cq, R, aU int32
	var cr, S, cs, ct, cu, cv, cw, cx, cy, cz, aV, cA, cB, am, cC, aW int32
	var cD, cE, an, cF, cG, cH, cI, cJ, cK, aX, cL, cM, cN, aY, cO, T int32
	var cP, cQ, cR, aZ, U, ao, ap, aq, cS, ar, C, V, W, cT, cU, X int32
	var cV, cW, cX, a0, a1, a2, a3, cY, cZ, as, c0, c1, c2, s, t, u int32
	var v, w, c3, c4, c5, c6, c7, c8, g, c9, da, db int32
	x = 0
	at = 2
	a4 = m.G1
	if a4 == at {
		goto i
	}
	d = l0
	h = l1
	D = l2
	i = l3
	o = l4
	au = x
	av = x
	Y = at
	Z = x
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	l = x
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	ay = x
	y = au
	p = av
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	E = h
	j = p
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	G = E
	H = o
r:
	bu = m.G1
	aB = 0
	if base.B2i32(bu == aB)|base.B2i32(l == aB) != 0 {
		goto s
	}
	aa = d
t:
	bx = m.G1
	if bx == 0 {
		U = aa
		ao = G
		ap = H
		aq = j
		goto d
	}
	k = aa
	q = G
	r = H
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	T = j
y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
	aZ = k
A:
	U = aZ
	ao = q
	ap = r
	aq = T
d:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	ar = U
	C = ao
	V = ap
	W = aq
e:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	X = ar
D:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	a0 = X
	a1 = C
	a2 = V
	a3 = W
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	as = a0
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 5) != 0 {
		goto K
	}
L:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
	a8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d = a9
	h = ba
	D = bb
	i = bc
	o = bd
	au = bh
	av = bg
	Y = bf
	Z = be
	goto j
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = w
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 36
	m.StepsLeft = b
	return 0
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = bo
	goto l
m:
	bq = m.G0
	aw = bq - 16
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ay = base.B2i32(h < 0-ax)
	y = aw
	p = ax
	goto n
o:
	if ay != 0 {
		ar = d
		C = h
		V = o
		W = p
		goto e
	}
	if p < h {
		ar = d
		C = h
		V = o
		W = p
		goto e
	}
	az = h >> 31 & p
	E = az + h
	j = az
	goto p
q:
	if o != 0 {
		k = d
		q = E
		r = o
		goto u
	}
	F = d + 8
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	bt = base.B2i32(i == 0)
	if i == 0 {
		U = d
		ao = bt
		ap = F
		aq = j
		goto d
	}
	aA = base.B2i32(i < 0)
	if i < 0 {
		a0 = d
		a1 = aA
		a2 = F
		a3 = j
		goto H
	}
	G = aA
	H = F
	goto r
s:
	aC = 0
	m.StepsLeft = b - 1
	bv = Fn4018(m, d, D, i, aC)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		s = d
		t = G
		u = H
		v = j
		w = aC
		goto a
	}
	aa = bv
	goto t
v:
	z = 0
	bz = m.G1
	if bz == 2 {
		goto N
	}
	c = k
	aD = z
	aE = z
	ab = z
	ac = z
O:
	bJ = m.G1
	if bJ == 2 {
		goto P
	}
	I = z
Q:
	bQ = m.G1
	if bQ == 0 {
		goto R
	}
	J = aD
	K = aE
S:
	bR = m.G1
	if K != 0 {
		goto T
	}
	aG = 1
U:
	if aG == 0 {
		n = J
		goto b
	}
	bS = m.G1
	aH = 0
	if base.B2i32(bS == aH)|base.B2i32(I == aH) != 0 {
		goto V
	}
W:
	bU = m.G1
	if bU == 0 {
		goto X
	}
	L = J
	ad = K
	N = ab
	O = ac
Y:
	bW = m.G1
	if bW == 0 {
		goto Z
	}
	P = L
	Q = ad
aa:
	bX = m.G1
	if Q != 0 {
		goto ab
	}
	aK = 1
ac:
	if aK != 0 {
		goto ad
	}
	ae = P
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	aO = ae
	aP = Q
ag:
	af = aO
	ag = aP
ah:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(I == 2) != 0 {
		goto ai
	}
aj:
	b6 = m.G1
	if b6 == 0 {
		goto ak
	}
	aQ = af
al:
	n = aQ
b:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
f:
	aR = 1
	ci = m.G1
	if ci == aR {
		s = k
		t = q
		u = r
		v = j
		w = aR
		goto a
	}
	goto w
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = bE
	aD = bI
	aE = bF
	ab = bH
	ac = bG
	goto O
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = al
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aj
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	goto f
P:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	I = bP
	goto Q
R:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aF
	K = base.B2i32(aF&1074321408 == 0)
	goto S
T:
	aG = bR
	goto U
V:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ah = J
		ai = K
		aj = ab
		ak = ac
		al = 0
		goto c
	}
	goto W
X:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		n = e
		goto b
	}
	if e&1073745920 == 0 {
		n = e
		goto b
	}
	if c == 0 {
		n = e
		goto b
	}
	if c&3 != 0 {
		n = e
		goto b
	}
	if e&31 == 27 {
		n = e
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	L = e
	ad = 1
	N = base.B2i32(uint32(e&532676608) < 12582912)
	O = bV
	goto Y
Z:
	if N != 0 {
		af = L
		ag = ad
		goto ah
	}
	aI = 127
	aJ = int32(uint32(L)>>22) & aI
	P = aJ
	Q = base.B2i32(aJ != aI)
	goto aa
ab:
	aK = bX
	goto ac
ad:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(I == 1) != 0 {
		goto an
	}
	aM = P
ao:
	ae = aM
	goto ae
an:
	m.StepsLeft = b - 1
	bZ = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b0 = m.G1
	if b0 == aL {
		ah = P
		ai = Q
		aj = N
		ak = O
		al = aL
		goto c
	}
	aM = bZ
	goto ao
af:
	m.StepsLeft = b - 1
	b2 = Fn611(m, ae)
	a = m.M
	b = m.StepsLeft
	aN = b2 + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = aN
	aP = b3
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn3975(m, c, O, 0, ag)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ah = af
		ai = ag
		aj = N
		ak = O
		al = 2
		goto c
	}
	goto aj
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = b7
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = n & -3145729
	goto f
x:
	aS = 0
	ck = m.G1
	if ck == 2 {
		goto ap
	}
	R = k
	aU = aS
aq:
	cr = m.G1
	if cr != 0 {
		goto ar
	}
	S = 0
as:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto at
	}
	aV = aS
au:
	if base.B2i32(cs == 0)|base.B2i32(aV == 0) != 0 {
		goto av
	}
	am = R
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		s = k
		t = q
		u = r
		v = j
		w = 2
		goto a
	}
	T = aY
	goto y
ay:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = R
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = S
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aY = 0
	goto g
ap:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	cq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	R = cp
	aU = cq
	goto aq
ar:
	S = aU
	goto as
at:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aV = cz
	goto au
av:
	m.StepsLeft = b - 1
	cA = Fn604(m, R)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ay
	}
	am = cA
	goto aw
ax:
	if am < 0 {
		an = S
		goto h
	}
	aW = am & 16777215
	cD = *(*int32)(unsafe.Add(a, _consts[10]))
	if cD <= aW {
		an = S
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aW*12)+uint32(_consts[11])))
	an = cE
h:
	aY = an
	goto g
z:
	m.StepsLeft = b - 1
	cQ = Fn4013(m, k, q, D, i, r, T, Z, Y)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		s = k
		t = q
		u = r
		v = T
		w = 3
		goto a
	}
	aZ = cQ
	goto A
B:
	m.G0 = y + 16
	m.StepsLeft = b
	return U
C:
	*(*int32)(unsafe.Add(a, uint32(y))) = C
	cU = *(*int32)(unsafe.Add(a, _consts[90]))
	X = cU
	goto D
E:
	m.StepsLeft = b - 1
	Fn1016(m, X, 16830992, y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		s = X
		t = C
		u = V
		v = W
		w = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	as = cZ
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, as, 16903506, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		s = as
		t = a1
		u = a2
		v = a3
		w = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, Y, Z, aa, ab, ac, i, ad, ae, af, ag, ah, o, e, b, E int32
	var F, ai, aj, ak, al, am, an, ao, j, ap, G, p, h, aq, ar, q int32
	var as, H, at, I, J, au, av, z, aw, ax, K, A, L, ay, N, f int32
	var O, g, d, az, P, Q, aA, R, k, aB, B, r, aC, S, aD, aE int32
	var C, aF, D, aG, T, aH, U, V, aI, l, aJ, aK, aL, s, aM, aN int32
	var aO, W, X, aP, aQ, aR, aS, t, u, v, w, x, aT, aU, aV, aW int32
	var aX, aY, n, aZ, a0, a1 int32
	_ = aQ
	y = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	o = l0
	e = l1
	b = l2
	E = y
	F = y
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	j = y
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	p = E
	h = F
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	q = p
j:
	as = m.G1
	if q != 0 {
		goto k
	}
	H = 1
l:
	if H != 0 {
		goto m
	}
	A = e
	L = h
n:
	ay = m.G1
	if ay != 0 {
		goto o
	}
	N = A
p:
	f = A
	O = q
	g = L
	d = N
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	k = O
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	r = k
u:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	aE = m.G1
	if aE == 0 {
		D = r
		goto x
	}
	C = r
b:
	aF = m.G1
	if aF == 0 {
		goto y
	}
z:
	D = C
x:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	l = d
B:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	s = f
D:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO | l&3158016
	W = base.B2i32(s == 0)
F:
	if W != 0 {
		goto G
	}
	X = 1
H:
	if X != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = ad
	e = ah
	b = ae
	E = af
	F = ag
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = x
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = c
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	j = ao
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	p = base.B2i32(G&4096 == 0)
	h = G
	goto h
i:
	if p != 0 {
		q = h & 2048
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = e
	O = p
	g = h
	d = ar
	goto q
k:
	H = as
	goto l
m:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(j == I) != 0 {
		goto L
	}
	z = e
M:
	aw = m.G1
	if aw != 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	K = ax
O:
	A = z
	L = K
	goto n
L:
	J = 1
	m.StepsLeft = c - 1
	au = Fn3985(m, o, e, J)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == J {
		t = o
		u = e
		v = q
		w = h
		x = 0
		goto a
	}
	z = au
	goto M
N:
	K = h
	goto O
o:
	N = o
	goto p
r:
	P = 12
	Q = f + P
	if g&8192 != 0 {
		goto P
	}
	R = Q
Q:
	*(*int32)(unsafe.Add(a, uint32(b+P))) = R
	k = base.B2i32(d == 0)
	goto s
P:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aA
	goto Q
t:
	if k != 0 {
		C = k
		goto b
	}
	if d&3 != 0 {
		C = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&31 != 27 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	r = B
	goto u
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = B | 131072
	goto S
v:
	m.StepsLeft = c - 1
	Fn1499(m, b, d)
	a = m.M
	c = m.StepsLeft
	S = 1
	aD = m.G1
	if aD == S {
		t = d
		u = f
		v = r
		w = g
		x = S
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	goto z
A:
	T = 8
	aH = *(*int32)(unsafe.Add(a, uint32(f+T)))
	*(*int32)(unsafe.Add(a, uint32(b+T))) = aH
	U = g | 12288
	V = 532676608
	if g&V == V {
		l = U
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI | U&535834624
	m.StepsLeft = c
	return b
C:
	m.StepsLeft = c - 1
	aK = Fn604(m, f)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		t = l
		u = f
		v = D
		w = g
		x = 2
		goto a
	}
	s = aK
	goto D
E:
	W = l
	goto F
G:
	X = aM
	goto H
I:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	goto J
T:
	m.StepsLeft = c - 1
	aQ = Fn626(m, b, s)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		t = l
		u = s
		v = D
		w = g
		x = 3
		goto a
	}
	goto U
K:
	m.StepsLeft = c
	return b
}
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aN, aO, aP, aQ, aR, s, aS, aT, aU, aV, aW, l, d, c, ab int32
	var ac, aX, aY, aZ, a0, a1, a2, a3, e, a4, ad, f, y, a5, z, a6 int32
	var a7, A, ae, K, L, a8, af, N, a9, ba, bb, bc, bd, be, bf, q int32
	var bg, bh, bi, bj, bk, bl, bm, B, bn, ag, ah, O, ai, bo, bp, aj int32
	var ak, bq, al, br, bs, bt, am, bu, bv, bw, bx, P, by, bz, bA, bB int32
	var bC, an, bD, bE, bF, bG, bH, bI, n, o, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, t, bR, bS, bT, bU, bV, bW, bX, ao, bY, ap, bZ, Q, b0 int32
	var aq, ar, b1, b2, b3, b4, b5, b6, b7, as, b8, b9, ca, cb, cc, at int32
	var cd, ce, R, cf, cg, ch, ci, cj, ck, cl, p, cm, cn, co, cp, cq int32
	var cr, cs, S, ct, T, cu, U, au, av, aw, cv, cw, ax, cx, cy, cz int32
	var ay, cA, cB, az, cC, cD, cE, cF, cG, aA, cH, cI, cJ, cK, cL, cM int32
	var aB, u, cN, C, cO, cP, D, cQ, cR, cS, aC, cT, v, cU, V, cV int32
	var cW, E, cX, W, cY, cZ, r, c0, c1, c2, c3, c4, c5, aD, c6, c7 int32
	var X, F, c8, c9, da, db, dc, dd, de, Y, df, aE, dg, dh, Z, di int32
	var dj, aF, dk, aG, aH, dl, dm, dn, do, dp, dq, aI, dr, ds, dt, du int32
	var G, w, aJ, dv, dw, H, dx, dy, dz, I, dA, aK, aa, aL, aM, dB int32
	var dC, dD, dE, g, h, i, j, k, dF, dG, dH, dI, dJ, dK, x, dL int32
	var dM, dN int32
	_, _ = dj, dC
	J = 0
	aN = m.G1
	if aN == 2 {
		goto m
	}
	l = l0
	d = l1
	c = l2
	ab = J
	ac = J
n:
	aX = m.G1
	if aX == 2 {
		goto o
	}
	e = J
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	f = ab
	y = ac
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	z = y
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	K = f
	L = z
v:
	a8 = m.G1
	af = 0
	if base.B2i32(a8 == af)|base.B2i32(e == af) != 0 {
		goto w
	}
x:
	n = K
	o = L
c:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	aB = n
	u = o
C:
	cN = m.G1
	if cN != 0 {
		goto D
	}
	C = base.B2i32(l != 1)
E:
	cO = m.G1
	if cO == 0 {
		goto F
	}
	D = l
G:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	aC = D
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	v = aC
K:
	cU = m.G1
	if cU != 0 {
		goto L
	}
	V = base.B2i32(v < 2)
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	E = V
O:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	r = E
Q:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	G = v
	w = d
	aJ = u
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto U
	}
	H = aJ
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	I = H
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	aL = G
	aM = w
Z:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
h:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = aS
	d = aW
	c = aT
	ab = aU
	ac = aV
	goto n
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = k
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	m.StepsLeft = b
	return 0
o:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = a3
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ad
	y = base.B2i32(ad&575488 == 0)
	goto r
s:
	if y != 0 {
		aB = f
		u = y
		goto C
	}
	z = base.B2i32(f&49152 == 0)
	goto t
u:
	if z != 0 {
		n = f
		o = z
		goto c
	}
	a7 = base.B2i32(c == 0)
	if c == 0 {
		n = f
		o = a7
		goto c
	}
	A = c & 3
	if A != 0 {
		n = f
		o = A
		goto c
	}
	ae = base.B2i32(f&31 != 5)
	if f&31 != 5 {
		n = ae
		o = A
		goto c
	}
	K = ae
	L = A
	goto v
w:
	N = 0
	a9 = m.G1
	if a9 == 2 {
		goto ac
	}
	q = c
ad:
	bg = m.G1
	if bg == 2 {
		goto ae
	}
	B = N
af:
	bn = m.G1
	if bn == 0 {
		goto ag
	}
	O = N
	ai = N
ah:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto ai
	}
	if ai != 0 {
		goto aj
	}
	aj = base.B2i32(O != 32768)
ak:
	if aj != 0 {
		goto al
	}
	ak = 1
am:
	if ak != 0 {
		goto an
	}
ao:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(B == 1) != 0 {
		goto ap
	}
aq:
	bv = m.G1
	if bv == 0 {
		goto ar
	}
aj:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(B == 2) != 0 {
		goto as
	}
e:
	bI = m.G1
	if bI == 1 {
		g = l
		h = d
		i = K
		j = L
		k = 0
		goto a
	}
	goto x
ac:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	q = bf
	goto ad
f:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + an
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = q
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + an
	goto e
ae:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	B = bm
	goto af
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ag & -49153
	ah = ag & 49152
	O = ah
	ai = base.B2i32(ah == 16384)
	goto ah
ai:
	aj = O
	goto ak
al:
	ak = bo
	goto am
an:
	bq = m.G1
	al = 0
	if base.B2i32(bq == al)|base.B2i32(B == al) != 0 {
		goto at
	}
au:
	bs = m.G1
	if bs == 0 {
		goto e
	}
	goto ao
at:
	m.StepsLeft = b - 1
	Fn1122(m, q)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		P = 0
		goto f
	}
	goto au
ap:
	m.StepsLeft = b - 1
	Fn1035(m, 16795906, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bu = m.G1
	if bu == am {
		P = am
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn1121(m, q)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		P = 2
		goto f
	}
	goto e
y:
	bK = m.G1
	if bK == 2 {
		goto av
	}
	t = c
aw:
	bR = m.G1
	if bR == 2 {
		goto ax
	}
	ao = 0
ay:
	bY = m.G1
	if bY == 0 {
		goto az
	}
	Q = t
aA:
	b0 = m.G1
	aq = 0
	if base.B2i32(b0 == aq)|base.B2i32(ao == aq) != 0 {
		goto aB
	}
aC:
	b2 = m.G1
	if b2 == 0 {
		goto aD
	}
b:
	at = 1
	cd = m.G1
	if cd == at {
		g = l
		h = d
		i = n
		j = o
		k = at
		goto a
	}
	goto z
av:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	t = bQ
	goto aw
aE:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + as
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = Q
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + as
	goto b
ax:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ao = bX
	goto ay
az:
	if t == 0 {
		goto b
	}
	if t&3 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap&31 == 27 {
		goto b
	}
	if ap&524288 == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[63]))
	Q = bZ
	goto aA
aB:
	ar = 0
	m.StepsLeft = b - 1
	Fn1016(m, Q, 16859702, ar)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto aE
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	R = 0
	cf = m.G1
	if cf == 2 {
		goto aF
	}
	p = c
aG:
	cm = m.G1
	if cm == 2 {
		goto aH
	}
	S = R
aI:
	ct = m.G1
	if ct != 0 {
		goto aJ
	}
	T = base.B2i32(p == 0)
aK:
	cu = m.G1
	if cu == 0 {
		goto aL
	}
	av = T
	aw = R
aM:
	cv = m.G1
	if cv == 0 {
		goto aN
	}
aO:
	cw = m.G1
	ax = 0
	if base.B2i32(cw == ax)|base.B2i32(S == ax) != 0 {
		goto aP
	}
g:
	cy = m.G1
	if cy == 0 {
		goto i
	}
d:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(S == 1) != 0 {
		goto aQ
	}
aR:
	cB = m.G1
	if cB == 0 {
		goto aS
	}
i:
	cM = m.G1
	if cM == 1 {
		g = l
		h = d
		i = n
		j = o
		k = 2
		goto a
	}
	goto B
aF:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	p = cl
	goto aG
j:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = az
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aA
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = p
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aA
	goto i
aH:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	S = cs
	goto aI
aJ:
	T = R
	goto aK
aL:
	if T != 0 {
		goto d
	}
	if p&3 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	au = U & 31
	if au == 27 {
		goto d
	}
	if U&2048 != 0 {
		goto d
	}
	av = U
	aw = base.B2i32(au != 5)
	goto aM
aN:
	if aw != 0 {
		goto g
	}
	if av&49152 == 0 {
		goto g
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4019(m, p)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		az = 0
		goto j
	}
	goto g
aQ:
	m.StepsLeft = b - 1
	Fn1119(m, p)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cA = m.G1
	if cA == ay {
		az = ay
		goto j
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	C = aB
	goto E
F:
	if C != 0 {
		v = l
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	D = cP
	goto G
H:
	m.StepsLeft = b - 1
	cR = Fn4082(m, c, D)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = D
		h = d
		i = C
		j = u
		k = 3
		goto a
	}
	aC = cR
	goto I
J:
	m.StepsLeft = b
	return c
L:
	V = C
	goto M
N:
	if V != 0 {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, _consts[19]))
	E = cW
	goto O
P:
	W = 0
	m.StepsLeft = b - 1
	cY = Fn3998(m, W, W, W, E)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = v
		h = d
		i = E
		j = u
		k = 4
		goto a
	}
	r = cY
	goto Q
R:
	c1 = m.G1
	if c1 == 2 {
		goto aT
	}
	X = r
	F = c
aU:
	c8 = m.G1
	if c8 == 2 {
		goto aV
	}
	Y = 0
aW:
	df = m.G1
	aE = 0
	if base.B2i32(df == aE)|base.B2i32(Y == aE) != 0 {
		goto aX
	}
	Z = F
aY:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(Y == 1) != 0 {
		goto aZ
	}
k:
	du = m.G1
	if du == 1 {
		g = v
		h = d
		i = r
		j = u
		k = 5
		goto a
	}
	goto S
aT:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	X = c6
	F = c7
	goto aU
l:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aH
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = X
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto k
aV:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	Y = de
	goto aW
aX:
	m.StepsLeft = b - 1
	dg = Fn604(m, F)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		aG = F
		aH = 0
		goto l
	}
	Z = dg
	goto aY
aZ:
	m.StepsLeft = b - 1
	dj = Fn626(m, X, Z)
	a = m.M
	b = m.StepsLeft
	aF = 1
	dk = m.G1
	if dk == aF {
		aG = Z
		aH = aF
		goto l
	}
	goto k
U:
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	H = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn4082(m, r, H)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = G
		h = w
		i = r
		j = H
		k = 6
		goto a
	}
	I = dy
	goto X
Y:
	aK = w + 4
	aa = G - 1
	if aa != 0 {
		G = aa
		w = aK
		aJ = I
		goto T
	}
	aL = aa
	aM = aK
	goto Z
aa:
	m.StepsLeft = b - 1
	dC = Fn4079(m, c, I)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = aL
		h = aM
		i = r
		j = I
		k = 7
		goto a
	}
	goto h
ab:
	m.StepsLeft = b
	return c
}
func Fn4208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bl, bm, bn, bo, bp, y, bq, br, bs, bt, c, h, av, aw, bu int32
	var bv, bw, bx, by, bz, bA, i, bB, ax, f, z, bC, A, bD, bE, B int32
	var ay, S, T, bF, az, U, bG, bH, bI, bJ, bK, bL, bM, n, bN, bO int32
	var bP, bQ, bR, bS, bT, C, bU, aA, aB, V, aC, bV, bW, aD, aE, bX int32
	var aF, bY, bZ, b0, aG, b1, b2, b3, b4, W, b5, b6, b7, b8, b9, aH int32
	var ca, cb, cc, cd, ce, cf, j, k, cg, ch, ci, cj, ck, cl, cm, cn int32
	var s, co, cp, cq, cr, cs, ct, cu, aI, cv, aJ, cw, X, cx, aK, aL int32
	var cy, cz, cA, cB, cC, cD, cE, aM, cF, cG, cH, cI, cJ, aN, cK, cL int32
	var Y, cM, cN, cO, cP, cQ, cR, cS, l, cT, cU, cV, cW, cX, cY, cZ int32
	var Z, c0, aa, c1, ab, aO, aP, aQ, c2, c3, aR, c4, c5, c6, aS, c7 int32
	var c8, aT, c9, da, db, dc, dd, aU, de, df, dg, dh, di, dj, ac, ad int32
	var dk, dl, dm, t, dn, aV, do, D, E, dp, u, dq, dr, ds, dt, du int32
	var v, dv, dw, dx, dy, dz, d, aW, aX, ae, af, dA, dB, dC, dD, dE int32
	var dF, dG, F, dH, aY, G, H, dI, aZ, dJ, a0, dK, dL, e, dM, I int32
	var ag, J, K, dN, a1, a2, L, N, dO, a3, dP, dQ, a4, dR, a5, ah int32
	var dS, dT, a6, dU, a7, a8, ai, aj, dV, dW, dX, dY, a9, g, dZ, ba int32
	var ak, al, am, an, ao, d0, d1, d2, d3, d4, d5, w, d6, d7, d8, d9 int32
	var ea, bb, bc, ap, eb, bd, x, aq, O, ec, ed, ee, be, bf, P, bg int32
	var bh, ef, eg, eh, bi, ar, ei, as, bj, ej, ek, at, au, el, em, bk int32
	var o, p, q, r, en, eo, ep, eq, er, es, Q, et, eu, ev int32
	R = 0
	bl = m.G1
	if bl == 2 {
		goto o
	}
	c = l0
	h = l1
	av = R
	aw = R
p:
	bu = m.G1
	if bu == 2 {
		goto q
	}
	i = R
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	f = av
	z = aw
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	A = z
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	S = f
	T = A
x:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(i == az) != 0 {
		goto y
	}
z:
	j = S
	k = T
d:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
D:
	ac = j
	ad = k
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	t = h
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	D = ac
	E = ad
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	ea = m.G1
	if ea == 0 {
		goto L
	}
	x = t
	aq = D
	O = E
M:
	ec = m.G1
	ed = m.G1
	if ed != 0 {
		goto N
	}
	if O == 0 {
		goto O
	}
	be = 127
	bf = int32(uint32(aq)>>22) & be
	P = bf
	bg = base.B2i32(bf != be)
P:
	if bg != 0 {
		goto Q
	}
	bh = 1
R:
	if bh != 0 {
		goto S
	}
	ar = P
T:
	ei = m.G1
	if ei == 0 {
		goto U
	}
e:
	em = m.G1
	if em == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bq
	h = bt
	av = bs
	aw = br
	goto p
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = r
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = p
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	m.StepsLeft = b
	return 0
q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	i = bA
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ax
	z = base.B2i32(ax&575488 == 0)
	goto t
u:
	if z != 0 {
		ac = f
		ad = z
		goto E
	}
	A = base.B2i32(f&49152 == 0)
	goto v
w:
	if A != 0 {
		j = f
		k = A
		goto d
	}
	bE = base.B2i32(c == 0)
	if c == 0 {
		j = f
		k = bE
		goto d
	}
	B = c & 3
	if B != 0 {
		j = f
		k = B
		goto d
	}
	ay = base.B2i32(f&31 != 5)
	if f&31 != 5 {
		j = ay
		k = B
		goto d
	}
	S = ay
	T = B
	goto x
y:
	U = 0
	bG = m.G1
	if bG == 2 {
		goto W
	}
	n = c
X:
	bN = m.G1
	if bN == 2 {
		goto Y
	}
	C = U
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	V = U
	aC = U
ab:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto ac
	}
	if aC != 0 {
		goto ad
	}
	aD = base.B2i32(V != 32768)
ae:
	if aD != 0 {
		goto af
	}
	aE = 1
ag:
	if aE != 0 {
		goto ah
	}
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(C == 1) != 0 {
		goto aj
	}
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
ad:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(C == 2) != 0 {
		goto am
	}
g:
	cf = m.G1
	if cf == 1 {
		o = h
		p = S
		q = T
		r = 0
		goto a
	}
	goto z
W:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto X
h:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = W
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + aH
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = n
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aH
	goto g
Y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	C = bT
	goto Z
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aA & -49153
	aB = aA & 49152
	V = aB
	aC = base.B2i32(aB == 16384)
	goto ab
ac:
	aD = V
	goto ae
af:
	aE = bV
	goto ag
ah:
	bX = m.G1
	aF = 0
	if base.B2i32(bX == aF)|base.B2i32(C == aF) != 0 {
		goto an
	}
ao:
	bZ = m.G1
	if bZ == 0 {
		goto g
	}
	goto ai
an:
	m.StepsLeft = b - 1
	Fn1122(m, n)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		W = 0
		goto h
	}
	goto ao
aj:
	m.StepsLeft = b - 1
	Fn1035(m, 16795906, 0)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b1 = m.G1
	if b1 == aG {
		W = aG
		goto h
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn1121(m, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		W = 2
		goto h
	}
	goto g
A:
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	s = c
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aI = 0
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	X = s
au:
	cx = m.G1
	aK = 0
	if base.B2i32(cx == aK)|base.B2i32(aI == aK) != 0 {
		goto av
	}
aw:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
c:
	aN = 1
	cK = m.G1
	if cK == aN {
		o = h
		p = j
		q = k
		r = aN
		goto a
	}
	goto B
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	s = cn
	goto aq
ay:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aL
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + aM
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = X
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aM
	goto c
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aI = cu
	goto as
at:
	if s == 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ&31 == 27 {
		goto c
	}
	if aJ&524288 == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, _consts[63]))
	X = cw
	goto au
av:
	aL = 0
	m.StepsLeft = b - 1
	Fn1016(m, X, 16859702, aL)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ay
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Y = 0
	cM = m.G1
	if cM == 2 {
		goto az
	}
	l = c
aA:
	cT = m.G1
	if cT == 2 {
		goto aB
	}
	Z = Y
aC:
	c0 = m.G1
	if c0 != 0 {
		goto aD
	}
	aa = base.B2i32(l == 0)
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
	aP = aa
	aQ = Y
aG:
	c2 = m.G1
	if c2 == 0 {
		goto aH
	}
aI:
	c3 = m.G1
	aR = 0
	if base.B2i32(c3 == aR)|base.B2i32(Z == aR) != 0 {
		goto aJ
	}
i:
	c5 = m.G1
	if c5 == 0 {
		goto k
	}
f:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(Z == 1) != 0 {
		goto aK
	}
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
k:
	dj = m.G1
	if dj == 1 {
		o = h
		p = j
		q = k
		r = 2
		goto a
	}
	goto D
az:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	l = cS
	goto aA
l:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aT
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + aU
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = l
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aU
	goto k
aB:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	Z = cZ
	goto aC
aD:
	aa = Y
	goto aE
aF:
	if aa != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = ab & 31
	if aO == 27 {
		goto f
	}
	if ab&2048 != 0 {
		goto f
	}
	aP = ab
	aQ = base.B2i32(aO != 5)
	goto aG
aH:
	if aQ != 0 {
		goto i
	}
	if aP&49152 == 0 {
		goto i
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4019(m, l)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aT = 0
		goto l
	}
	goto i
aK:
	m.StepsLeft = b - 1
	Fn1119(m, l)
	a = m.M
	b = m.StepsLeft
	aS = 1
	c7 = m.G1
	if c7 == aS {
		aT = aS
		goto l
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	dl = Fn4276(m, c, h)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		o = h
		p = ac
		q = ad
		r = 3
		goto a
	}
	t = dl
	goto G
H:
	if t != 0 {
		aV = c + 8
		do = *(*int32)(unsafe.Add(a, uint32(aV)))
		D = aV
		E = do
		goto I
	}
	m.StepsLeft = b
	return 2
J:
	u = 0
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	d = c
	aW = u
	aX = u
	ae = u
	af = u
aO:
	dA = m.G1
	if dA == 2 {
		goto aP
	}
	F = u
aQ:
	dH = m.G1
	if dH == 0 {
		goto aR
	}
	G = aW
	H = aX
aS:
	dI = m.G1
	if H != 0 {
		goto aT
	}
	aZ = 1
aU:
	if aZ == 0 {
		g = G
		goto b
	}
	dJ = m.G1
	a0 = 0
	if base.B2i32(dJ == a0)|base.B2i32(F == a0) != 0 {
		goto aV
	}
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	I = G
	ag = H
	J = ae
	K = af
aY:
	dN = m.G1
	if dN == 0 {
		goto aZ
	}
	L = I
	N = ag
a0:
	dO = m.G1
	if N != 0 {
		goto a1
	}
	a3 = 1
a2:
	if a3 != 0 {
		goto a3
	}
	ah = L
a4:
	dS = m.G1
	if dS == 0 {
		goto a5
	}
	a7 = ah
	a8 = N
a6:
	ai = a7
	aj = a8
a7:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(F == 2) != 0 {
		goto a8
	}
a9:
	dX = m.G1
	if dX == 0 {
		goto ba
	}
	a9 = ai
bb:
	g = a9
b:
	dZ = m.G1
	ba = 3145728
	if base.B2i32(dZ == 0)&base.B2i32(g&ba == ba) != 0 {
		goto bc
	}
m:
	d9 = m.G1
	if d9 == 1 {
		o = t
		p = D
		q = E
		r = 4
		goto a
	}
	goto K
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = dv
	aW = dz
	aX = dw
	ae = dy
	af = dx
	goto aO
j:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ao
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = am
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 20
	goto m
aP:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	F = dG
	goto aQ
aR:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aY
	H = base.B2i32(aY&1074321408 == 0)
	goto aS
aT:
	aZ = dI
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		ak = G
		al = H
		am = ae
		an = af
		ao = 0
		goto j
	}
	goto aW
aX:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		g = e
		goto b
	}
	if e&1073745920 == 0 {
		g = e
		goto b
	}
	if d == 0 {
		g = e
		goto b
	}
	if d&3 != 0 {
		g = e
		goto b
	}
	if e&31 == 27 {
		g = e
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	I = e
	ag = 1
	J = base.B2i32(uint32(e&532676608) < 12582912)
	K = dM
	goto aY
aZ:
	if J != 0 {
		ai = I
		aj = ag
		goto a7
	}
	a1 = 127
	a2 = int32(uint32(I)>>22) & a1
	L = a2
	N = base.B2i32(a2 != a1)
	goto a0
a1:
	a3 = dO
	goto a2
a3:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(F == 1) != 0 {
		goto bd
	}
	a5 = L
be:
	ah = a5
	goto a4
bd:
	m.StepsLeft = b - 1
	dQ = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dR = m.G1
	if dR == a4 {
		ak = L
		al = N
		am = J
		an = K
		ao = a4
		goto j
	}
	a5 = dQ
	goto be
a5:
	m.StepsLeft = b - 1
	dT = Fn611(m, ah)
	a = m.M
	b = m.StepsLeft
	a6 = dT + 12
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = a6
	a8 = dU
	goto a6
a8:
	m.StepsLeft = b - 1
	Fn3975(m, d, K, 0, aj)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		ak = ai
		al = aj
		am = J
		an = K
		ao = 2
		goto j
	}
	goto a9
ba:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = dY
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -3145729
	goto m
L:
	bb = E - t
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	bc = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 != 0 {
		goto bf
	}
	bd = bc
bg:
	x = bd + bb
	aq = ap
	O = base.B2i32(12582911 < uint32(ap&532676608))
	goto M
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = eb
	goto bg
N:
	P = aq
	bg = O
	goto P
O:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ee)
	goto e
Q:
	bh = ec
	goto R
S:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 5) != 0 {
		goto bh
	}
	bi = P
bi:
	ar = bi
	goto T
bh:
	m.StepsLeft = b - 1
	eg = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		o = x
		p = P
		q = O
		r = 5
		goto a
	}
	bi = eg
	goto bi
U:
	as = 0
	if ar < as {
		at = as
		goto n
	}
	bj = ar & 16777215
	ej = *(*int32)(unsafe.Add(a, _consts[10]))
	if ej <= bj {
		at = as
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bj*12)+uint32(_consts[11])))
	at = ek
n:
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(el)
	if au < 2 {
		goto e
	}
	if au == 0 {
		goto e
	}
	base.MemoryFill(m, x, int32(0), au)
	goto e
V:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&3145728 != 1048576 {
		goto bj
	}
bk:
	m.StepsLeft = b
	return c
bj:
	*(*int32)(unsafe.Add(a, uint32(c))) = bk & -3145729
	goto bk
}
func Fn4298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var c, e, Z, p, q, r, h, i, j, aO, aP, aQ, aR, aS, aT, aU int32
	var s, aV, aW, n, aa, aX, ab, aY, aZ, ac, a0, t, u, a1, v, C int32
	var a2, ad, ae, a3, o, af, ag, ah, ai, aj, ak, w, x, y, al, am int32
	var k, z, a4, a5, a6, an, D, a7, a8, ao, l, A, a9, E, F, ba int32
	var ap, bb, B, bc, aq, G, ar, as, H, I, J, K, L, N, O, bd int32
	var at, au, av, aw, ax, ay, az, be, bf, P, bg, bh, bi, Q, R, S int32
	var T, U, V, W, X, Y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	g = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	e = l1
	Z = g
	p = g
	q = g
	r = g
	h = g
	i = g
	j = g
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	s = g
g:
	aV = m.G1
	aW = m.G1
	if aW != 0 {
		goto h
	}
	n = base.B2i32(c == e)
i:
	if n != 0 {
		goto j
	}
	aa = 1
k:
	if aa == 0 {
		H = n
		I = p
		J = q
		K = r
		L = h
		N = i
		O = j
		goto b
	}
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(s == ab) != 0 {
		goto l
	}
	ac = n
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	ah = ac
	ai = p
	aj = q
	ak = r
	w = h
	x = i
	y = j
o:
	al = ah
	am = ai
	k = aj
	z = ak
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	l = al
	A = am
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	F = A
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	B = F
c:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	ar = k
	as = z
x:
	H = l
	I = B
	J = ar
	K = as
	L = w
	N = x
	O = y
b:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	at = H
	au = I
	av = J
	aw = K
	ax = L
	ay = N
	az = O
z:
	be = m.G1
	if be == 0 {
		goto A
	}
	P = c
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aF
	e = aN
	Z = aG
	p = aH
	q = aI
	r = aJ
	h = aL
	i = aK
	j = aM
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 36
	m.StepsLeft = b
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	s = aU
	goto g
h:
	n = Z
	goto i
j:
	aa = aV
	goto k
l:
	m.StepsLeft = b - 1
	aY = Fn2820(m, c, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = c
		R = n
		S = p
		T = q
		U = r
		V = h
		W = i
		X = j
		Y = 0
		goto a
	}
	ac = aY
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t & 1040384
	if u != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = a1
G:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&1040384 != 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ad = a2
I:
	if ad != v {
		at = t
		au = C
		av = v
		aw = u
		ax = h
		ay = i
		az = j
		goto z
	}
	ae = base.B2i32(u == 0)
	if u == 0 {
		goto J
	}
	o = int32(uint32(t)>>13) & 127
K:
	af = base.B2i32(o <= 0)
	if o <= 0 {
		H = af
		I = ae
		J = v
		K = o
		L = h
		N = i
		O = j
		goto b
	}
	ag = 8
	ah = af
	ai = ae
	aj = 0
	ak = o
	w = e + ag
	x = c + ag
	y = e + 12
	goto o
F:
	v = int32(uint32(t)>>13) & 127
	goto G
H:
	ad = int32(uint32(C)>>13) & 127
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = a3
	goto K
q:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if a5&4064 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a6
M:
	D = *(*int32)(unsafe.Add(a, uint32(an+k)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if a7&4064 != 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ao = a8
O:
	*(*int32)(unsafe.Add(a, uint32(ao+k))) = D
	l = D
	A = base.B2i32(D == 0)
	goto r
L:
	an = w
	goto M
N:
	ao = x
	goto O
s:
	if A != 0 {
		B = A
		goto c
	}
	E = l & 3
	if E != 0 {
		B = E
		goto c
	}
	F = E
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, c, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bb = m.G1
	if bb == ap {
		Q = c
		R = l
		S = F
		T = k
		U = z
		V = w
		W = x
		X = y
		Y = ap
		goto a
	}
	goto v
w:
	aq = k + 4
	G = z - 1
	if G != 0 {
		al = l
		am = B
		k = aq
		z = G
		goto p
	}
	ar = aq
	as = G
	goto x
y:
	m.StepsLeft = b
	return c
A:
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	P = bf
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16829617, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = P
		R = at
		S = au
		T = av
		U = aw
		V = ax
		W = ay
		X = az
		Y = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, E, k int32
	var e, l, n, B, o, a2, a3, a4, a5, a6, a7, a8, f, a9, ba, bb int32
	var bc, F, bd, be, bf, an, bg, bh, ao, G, bi, ap, bj, bk, H, bl int32
	var I, bm, bn, bo, bp, bq, p, br, bs, bt, bu, bv, bw, J, T, U int32
	var V, W, aq, bx, by, bz, bA, bB, bC, bD, ar, bE, bF, X, bG, as int32
	var bH, bI, at, bJ, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS, au, av int32
	var bT, Y, bU, aw, Z, bV, aa, c, bW, K, bX, bY, bZ, b0, b1, ab int32
	var b2, b3, b4, ax, ay, az, b5, b6, b7, b8, b9, ca, cb, L, cc, cd int32
	var ce, cf, C, D, N, cg, aA, ch, aB, ci, cj, ac, ck, O, cl, cm int32
	var aC, cn, r, co, aD, ad, cp, cq, cr, aE, cs, ae, af, ag, ct, cu int32
	var cv, cw, cx, cy, ah, cz, cA, cB, ai, cC, g, cD, aF, s, h, aG int32
	var i, cE, aH, cF, cG, aI, cH, P, cI, cJ, cK, aj, cL, Q, cM, cN int32
	var cO, aJ, cP, R, cQ, cR, cS, aK, ak, cT, al, aL, aM, am, aN, aO int32
	var cU, aP, cV, cW, S, cX, t, u, v, w, x, y, z, cY, cZ, c0 int32
	var c1, c2, c3, j, c4, c5, c6 int32
	A = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	E = l0
	k = l1
	e = l2
	l = A
	n = A
	B = A
	o = A
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	f = A
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	F = E
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	G = F
m:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(f == ap) != 0 {
		goto n
	}
	H = G
o:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	Y = n
q:
	bU = m.G1
	if bU == 0 {
		S = Y
		goto b
	}
	aw = H
	Z = Y
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	aa = aw
	c = B
t:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	g = Z
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	aF = l
	s = o
x:
	h = aa
	aG = k
	i = aF
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto z
	}
	P = aG
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	aj = P
C:
	cL = m.G1
	if cL != 0 {
		goto D
	}
	Q = base.B2i32(aj&-3 == 0)
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	R = Q
G:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	aK = R
I:
	ak = aK
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	al = h
	aL = ak
	aM = i
	am = g
	aN = c
	aO = s
L:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	S = am
b:
	cX = m.G1
	if cX == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = aV
	k = a1
	e = aW
	l = aX
	n = aY
	B = aZ
	o = a0
	goto g
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 28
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
	f = a8
	goto i
j:
	if E != 0 {
		al = E
		aL = k
		aM = l
		am = n
		aN = B
		aO = o
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	m.StepsLeft = b - 1
	bc = Fn4896(m, bb)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(bc != 0)
	goto k
l:
	if F != 0 {
		aw = F
		Z = n
		goto r
	}
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	an = Fn4907(m, bf)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto Q
	}
	ao = 0
R:
	G = ao
	goto m
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+20)))
	ao = bh
	goto R
n:
	m.StepsLeft = b - 1
	bj = Fn4347(m, G)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		t = G
		u = k
		v = l
		w = n
		x = B
		y = o
		z = 0
		goto a
	}
	H = bj
	goto o
p:
	I = 0
	bm = m.G1
	if bm == 2 {
		goto S
	}
	J = e
	T = H
	U = I
	V = I
	W = 2531
	aq = I
T:
	bx = m.G1
	if bx == 2 {
		goto U
	}
	ar = I
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	X = aq
X:
	bG = m.G1
	as = 0
	if base.B2i32(bG == as)|base.B2i32(ar == as) != 0 {
		goto Y
	}
	at = J
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	bT = m.G1
	if bT == av {
		t = H
		u = k
		v = l
		w = n
		x = B
		y = o
		z = av
		goto a
	}
	Y = au
	goto q
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	J = br
	T = bs
	U = bt
	V = bu
	W = bv
	aq = bw
	goto T
ab:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	au = 0
	goto e
U:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ar = bD
	goto V
W:
	m.StepsLeft = b - 1
	bF = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	X = bF
	goto X
Y:
	m.StepsLeft = b - 1
	bH = Fn869(m, J, T, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ab
	}
	at = bH
	goto Z
aa:
	au = at
	goto e
s:
	aa = 0
	c = e + 8
	goto t
u:
	K = 0
	bX = m.G1
	if bX == 2 {
		goto ac
	}
	ax = K
	ay = K
	az = K
ad:
	b5 = m.G1
	if b5 == 2 {
		goto ae
	}
	L = K
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	C = ax
	D = ay
	N = az
ah:
	cg = m.G1
	if D != 0 {
		goto ai
	}
	aA = 1
aj:
	if aA != 0 {
		goto ak
	}
	O = C
al:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(L == 1) != 0 {
		goto am
	}
	r = O
an:
	co = m.G1
	if co == 0 {
		goto ao
	}
	ad = D
ap:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(L == 2) != 0 {
		goto aq
	}
	aE = ad
ar:
	cs = m.G1
	if cs == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cC = m.G1
	if cC == 1 {
		t = aa
		u = k
		v = l
		w = Z
		x = c
		y = o
		z = 2
		goto a
	}
	g = ai
	goto v
ac:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ax = b2
	ay = b4
	az = b3
	goto ad
d:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ag
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = N
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	ai = 0
	goto c
ae:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	L = cb
	goto af
ag:
	cd = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	ce = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	C = cd
	D = base.B2i32(ce == 0)
	N = cf
	goto ah
ai:
	aA = cg
	goto aj
ak:
	ch = m.G1
	aB = 0
	if base.B2i32(ch == aB)|base.B2i32(L == aB) != 0 {
		goto at
	}
	ac = C
au:
	ck = m.G1
	if ck == 0 {
		goto av
	}
	O = ac
	goto al
at:
	m.StepsLeft = b - 1
	ci = Fn1440(m, N, C, 8199, 8)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		ae = C
		af = D
		ag = 0
		goto d
	}
	ac = ci
	goto au
av:
	ai = ac
	goto c
am:
	m.StepsLeft = b - 1
	cm = Fn1440(m, N, O, 7, 20)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cn = m.G1
	if cn == aC {
		ae = O
		af = D
		ag = aC
		goto d
	}
	r = cm
	goto an
ao:
	aD = r + 12
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	ad = aD
	goto ap
aq:
	m.StepsLeft = b - 1
	cq = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ae = r
		af = ad
		ag = 2
		goto d
	}
	aE = cq
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+16))) = aE
	ai = r
	goto c
w:
	aF = 0
	s = e + 12
	goto x
z:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&1040384 == 0 {
		goto aw
	}
	if uint32(int32(uint32(aH)>>13)&127) <= uint32(i) {
		S = g
		goto b
	}
	aI = c
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	P = cH
	goto A
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if cF <= i {
		S = g
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = cG
	goto ax
B:
	m.StepsLeft = b - 1
	cJ = Fn5057(m, P)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		t = h
		u = P
		v = i
		w = g
		x = c
		y = s
		z = 3
		goto a
	}
	aj = cJ
	goto C
D:
	Q = aj
	goto E
F:
	if Q != 0 {
		ak = Q
		goto J
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if cN&4064 != 0 {
		goto ay
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = cO
az:
	cP = *(*int32)(unsafe.Add(a, uint32(aJ+h)))
	R = cP
	goto G
ay:
	aJ = c
	goto az
H:
	m.StepsLeft = b - 1
	cR = Fn183(m, g, R)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		t = h
		u = R
		v = i
		w = g
		x = c
		y = s
		z = 4
		goto a
	}
	aK = cR
	goto I
K:
	h = h + 4
	aG = ak
	i = i + 1
	goto y
M:
	aP = 0
	m.StepsLeft = b - 1
	Fn4903(m, al, aP, aP)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		t = al
		u = aL
		v = aM
		w = am
		x = aN
		y = aO
		z = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return S
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aO, aP, aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, g, B, C, Y, Z, aa, ab, ac, ad, ae, a3, a4, a5, a6, a7 int32
	var a8, a9, v, ba, D, bb, af, ag, k, ah, w, ai, aj, h, l, E int32
	var bc, bd, ak, n, x, be, o, f, bf, al, bg, am, y, bh, bi, bj int32
	var bk, bl, p, bm, bn, bo, bp, bq, q, F, an, ao, ap, br, bs, bt int32
	var bu, bv, bw, bx, aq, by, bz, ar, bA, G, r, H, bB, I, bC, as int32
	var bD, bE, bF, at, J, au, bG, av, aw, ax, ay, az, z, bH, bI, bJ int32
	var bK, bL, bM, bN, s, bO, bP, bQ, aA, bR, i, bS, bT, t, aB, bU int32
	var bV, aC, bW, K, bX, L, bY, aD, aE, aF, N, j, u, bZ, b0, b1 int32
	var A, b2, b3, b4, O, b5, aG, b6, aH, aI, b7, P, b8, Q, b9, aJ int32
	var aK, aL, aM, R, S, T, ca, aN, U, V, W, X, cb, cc, cd, ce int32
	var cf, cg, d, ch, ci, cj int32
	e = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	g = l0
	B = l1
	C = l2
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	v = e
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	af = Y
	ag = aa
	k = ab
	ah = ad
	w = ae
m:
	ai = af
	aj = Z
	h = ag
	l = ac
	E = ah
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto o
	}
	n = ai
	x = aj
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	o = n
	f = x
r:
	bf = m.G1
	if o != 0 {
		goto s
	}
	al = 1
t:
	if al == 0 {
		N = o
		j = f
		u = l
		goto d
	}
	bg = m.G1
	am = 0
	if base.B2i32(bg == am)|base.B2i32(v == am) != 0 {
		goto u
	}
	i = o
v:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto w
	}
	t = base.B2i32(i == 0)
x:
	if t != 0 {
		goto y
	}
	aB = 1
z:
	if aB != 0 {
		goto A
	}
	L = f
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aE = i
	aF = L
D:
	N = aE
	j = aF
	u = t
d:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
	A = N
F:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(v == 2) != 0 {
		goto G
	}
	O = A
H:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	aK = O
	aL = j
	aM = u
J:
	R = aK
	S = aL
	T = aM
e:
	ca = m.G1
	if ca == 0 {
		goto K
	}
a:
	m.StepsLeft = b
	return
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 40
	aS = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aT
	B = a2
	C = aU
	Y = aV
	Z = aW
	aa = aX
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	goto i
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = X
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 40
	m.StepsLeft = b
	return
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	v = a9
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = base.B2i32(D <= 0)
	if D <= 0 {
		goto a
	}
	af = bb
	ag = 4
	k = g + 12
	ah = D
	w = g + 8
	goto m
o:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(h+bd-4)))
	n = ak
	x = base.B2i32(uint32(ak) < 2)
	goto p
q:
	if x != 0 {
		R = n
		S = x
		T = l
		goto e
	}
	o = base.B2i32(uint32(n) < 342)
	f = int32(uint32(n) >> 1)
	goto r
s:
	al = bf
	goto t
u:
	y = 0
	bh = m.G1
	if bh == 2 {
		goto L
	}
	q = f
	F = 1
	an = y
	ao = y
	ap = y
M:
	br = m.G1
	if br == 2 {
		goto N
	}
	aq = y
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	G = an
	r = ao
	H = ap
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	I = G
S:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(aq == as) != 0 {
		goto T
	}
f:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		U = o
		V = f
		W = l
		X = 0
		goto b
	}
	i = aA
	goto v
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = bm
	F = bn
	an = bo
	ao = bq
	ap = bp
	goto M
V:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aA = 0
	goto g
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aq = bx
	goto O
P:
	bz = m.G0
	ar = bz - 16
	m.G0 = ar
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	G = bA
	r = ar
	H = 0
	goto Q
R:
	if G != 0 {
		goto f
	}
	I = r + 12
	goto S
T:
	m.StepsLeft = b - 1
	Fn5339(m, I)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto V
	}
	goto f
U:
	bF = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(bF) <= uint32(q-1) {
		z = H
		goto c
	}
	at = int32(uint32(q) >> 9)
	J = *(*int32)(unsafe.Add(a, _consts[92]))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au&8192 != 0 {
		goto W
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J+8)))
	av = bG
X:
	aw = 0
	if uint32(av) <= uint32(at) {
		z = aw
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn193(m, J, at)
	a = m.M
	b = m.StepsLeft
	if ax == 2 {
		z = aw
		goto c
	}
	m.StepsLeft = b - 1
	ay = Fn193(m, ax, F|q<<1&1022)
	a = m.M
	b = m.StepsLeft
	if ay == 2 {
		goto Y
	}
	az = ay
Z:
	z = az
c:
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	if bH == 0 {
		goto aa
	}
ab:
	m.G0 = r + 16
	aA = z
	goto g
W:
	av = int32(uint32(au)>>15) & 127
	goto X
Y:
	az = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5342(m, r+12)
	a = m.M
	b = m.StepsLeft
	goto ab
w:
	t = l
	goto x
y:
	aB = bS
	goto z
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(v == 1) != 0 {
		goto ac
	}
	K = f
ad:
	bX = m.G1
	if bX == 0 {
		N = i
		j = K
		u = t
		goto d
	}
	L = K
	goto B
ac:
	m.StepsLeft = b - 1
	bV = Fn4335(m, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bW = m.G1
	if bW == aC {
		U = i
		V = f
		W = t
		X = aC
		goto b
	}
	K = bV
	goto ad
C:
	aD = L << 4
	aE = aD
	aF = aD | 15
	goto D
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	b1 = *(*int32)(unsafe.Add(a, uint32(h+b0)))
	A = b1
	goto F
G:
	m.StepsLeft = b - 1
	b3 = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, j, A, C)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		U = A
		V = j
		W = u
		X = 2
		goto b
	}
	O = b3
	goto H
I:
	aG = O - 1
	switch aG {
	case 0:
		goto a
	case 1:
	default:
		R = aG
		S = j
		T = u
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = h + b6
	aI = aH - 4
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = b7 & 1
	if P == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = P
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	Q = g + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	aJ = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	aK = Q
	aL = aJ
	aM = P
	goto J
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b8 - 1
	goto af
K:
	aN = E - 1
	if aN != 0 {
		ai = R
		aj = S
		h = h + 8
		l = T
		E = aN
		goto n
	}
	goto a
	goto a
}
func Fn4468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ad, ae, af, ag, ah, p, ai, aj, ak, al, am, h, i, D, L int32
	var E, an, ao, ap, aq, ar, as, at, e, au, av, N, c, aw, O, ax int32
	var ay, d, az, aA, aB, aC, t, aD, aE, f, aF, aG, u, aH, aI, P int32
	var aJ, g, aK, aL, aM, Q, aN, aO, F, G, H, v, aP, aQ, aR, I int32
	var w, x, aS, aT, y, aU, aV, aW, q, z, J, aX, aY, R, aZ, a0 int32
	var a1, a2, a3, a4, a5, S, a6, a7, a8, a9, ba, bb, bc, T, bd, be int32
	var A, bf, U, V, bg, bh, W, bi, bj, bk, bl, bm, bn, X, bo, bp int32
	var bq, br, bs, Y, bt, B, bu, C, bv, bw, bx, Z, aa, ab, ac, by int32
	var bz, K, bA, bB, bC, j, k, l, n, o, bD, bE, bF, bG, bH, bI int32
	var r, bJ, bK, bL int32
	var bM int64
	s = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	i = l1
	D = s
	L = s
	E = s
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	e = s
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	c = L
i:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(e == O) != 0 {
		goto j
	}
	d = D
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	t = E
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	f = t
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	u = h
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	g = u
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	G = g
	H = i
	v = d
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	I = G
	w = H
	x = v
b:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	y = I
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	q = y
	z = w
	J = x
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
F:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	B = J
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	C = z
J:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	bx = m.G1
	if bx == 0 {
		goto M
	}
	Z = q
	aa = C
	ab = B
	ac = f
N:
	by = m.G1
	if by == 0 {
		goto O
	}
	K = Z
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	al = *(*int32)(unsafe.Add(a, uint32(p)+16))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = ai
	i = am
	D = ak
	L = aj
	E = al
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = o
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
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
	e = at
	goto g
h:
	av = m.G0
	N = av - 32
	m.G0 = N
	c = N
	goto i
j:
	m.StepsLeft = b - 1
	ax = Fn1043(m, h, 17212264)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		j = h
		k = i
		l = D
		n = E
		o = 0
		goto a
	}
	d = ax
	goto k
l:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	aC = Fn4896(m, aB)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(base.B2i32(aC != 0) == 0)
	goto m
n:
	if t != 0 {
		Z = h
		aa = i
		ab = d
		ac = t
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+124)))
	f = aE
	goto o
p:
	switch f {
	case 0:
		q = h
		z = i
		J = d
		goto D
	case 1:
	default:
		I = h
		w = i
		x = d
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+112)))
	u = aG
	goto q
r:
	m.StepsLeft = b - 1
	aI = Fn2956(m, u)
	a = m.M
	b = m.StepsLeft
	P = 1
	aJ = m.G1
	if aJ == P {
		j = u
		k = i
		l = d
		n = f
		o = P
		goto a
	}
	g = aI
	goto s
t:
	aL = base.B2i32(g == 2)
	if g == 2 {
		I = g
		w = aL
		x = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[93]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aN = base.B2i32(Q&32 == 0)
	if Q&32 == 0 {
		goto T
	}
	F = g + 8
U:
	bM = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bM
	G = F
	H = aN
	v = aM
	goto u
T:
	aO = *(*int32)(unsafe.Add(a, uint32(g+16)))
	F = aO
	goto U
v:
	m.StepsLeft = b - 1
	Fn1016(m, v, 16921532, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		j = G
		k = H
		l = v
		n = f
		o = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aT = *(*int32)(unsafe.Add(a, _consts[93]))
	y = aT
	goto z
A:
	m.StepsLeft = b - 1
	Fn1016(m, y, 16861257, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		j = y
		k = w
		l = x
		n = f
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto F
G:
	R = 0
	aZ = m.G1
	if aZ == 2 {
		goto V
	}
	S = R
W:
	a6 = m.G1
	if a6 == 2 {
		goto X
	}
	T = R
Y:
	bd = m.G1
	if bd == 0 {
		goto Z
	}
	A = S
aa:
	bf = m.G1
	U = 0
	if base.B2i32(bf == U)|base.B2i32(T == U) != 0 {
		goto ab
	}
	W = A
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		j = q
		k = z
		l = J
		n = f
		o = 4
		goto a
	}
	B = Y
	goto H
V:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = a5
	goto W
ae:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = V
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + X
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + X
	Y = 0
	goto c
X:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	T = bc
	goto Y
Z:
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	A = be
	goto aa
ab:
	V = 0
	m.StepsLeft = b - 1
	bg = Fn2943(m, A, V)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto ae
	}
	W = bg
	goto ac
ad:
	Y = W
	goto c
I:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	C = c + 12
	goto J
K:
	m.StepsLeft = b - 1
	Fn4411(m, q, C)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = q
		k = C
		l = B
		n = f
		o = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bz = *(*int32)(unsafe.Add(a, _consts[93]))
	K = bz
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16827716, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = K
		k = aa
		l = ab
		n = ac
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, L, N, O, P, Q, w, R, S, T, c, p, x, U, V, W int32
	var X, Y, Z, aa, e, ab, F, ac, ad, d, ae, n, af, y, z, A int32
	var ag, ah, G, ai, q, aj, ak, f, H, r, al, am, an, s, ao, ap int32
	var k, aq, ar, t, as, at, au, I, B, av, aw, u, ax, ay, az, o int32
	var l, aA, aB, v, aC, aD, aE, J, K, aF, aG, C, aH, aI, aJ, g int32
	var h, i, j, aK, aL, aM, aN, aO, aP, D, aQ, aR, aS int32
	E = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	c = l0
	p = l1
	x = E
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	e = E
g:
	ab = m.G1
	F = 0
	if base.B2i32(ab == F)|base.B2i32(e == F) != 0 {
		goto h
	}
	d = x
i:
	ae = m.G1
	if ae != 0 {
		goto j
	}
	n = base.B2i32(c == 0)
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	A = n
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	q = A
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	r = q
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	s = r
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	k = s
b:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	t = c
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	I = t
	B = k
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	u = I
B:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	az = m.G1
	if az == 0 {
		goto E
	}
	o = u
	l = B
c:
	aA = m.G1
	if aA == 0 {
		goto F
	}
	v = o
G:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	aE = m.G1
	if aE == 0 {
		goto J
	}
	J = v
	K = l
K:
	aF = m.G1
	if aF == 0 {
		goto L
	}
	C = J
M:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
O:
	aJ = m.G1
	if aJ == 0 {
		goto P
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
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+8))
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = R
	p = T
	x = S
	goto e
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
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
	e = aa
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn1043(m, p, 17212264)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		g = c
		h = p
		i = x
		j = 0
		goto a
	}
	d = ac
	goto i
j:
	n = p
	goto k
l:
	if n != 0 {
		k = n
		goto b
	}
	if c&3 != 0 {
		k = n
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 27 {
		k = y
		goto b
	}
	z = y & 2048
	if z != 0 {
		k = z
		goto b
	}
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	ah = Fn1043(m, c, 17208828)
	a = m.M
	b = m.StepsLeft
	G = 1
	ai = m.G1
	if ai == G {
		g = c
		h = A
		i = d
		j = G
		goto a
	}
	q = ah
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak != 0 {
		I = c
		B = q
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if f == 0 {
		o = c
		l = f
		goto c
	}
	if f&3 != 0 {
		o = c
		l = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&31 == 27 {
		o = c
		l = f
		goto c
	}
	if H&2048 != 0 {
		o = c
		l = f
		goto c
	}
	r = f
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn1043(m, r, 17208828)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		g = c
		h = r
		i = d
		j = 2
		goto a
	}
	s = am
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap != 0 {
		J = c
		K = s
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = c
	m.StepsLeft = b
	return c
u:
	ar = *(*int32)(unsafe.Add(a, _consts[93]))
	t = ar
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, t, 16812994, 0)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		g = t
		h = k
		i = d
		j = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = *(*int32)(unsafe.Add(a, _consts[93]))
	u = aw
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16813072, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		g = u
		h = B
		i = d
		j = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aB = *(*int32)(unsafe.Add(a, _consts[93]))
	v = aB
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, v, 16813032, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = v
		h = l
		i = d
		j = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aG = *(*int32)(unsafe.Add(a, _consts[93]))
	C = aG
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16813112, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = C
		h = K
		i = d
		j = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4574(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, d, W, l, X, aJ int32
	var aK, aL, aM, aN, aO, aP, f, aQ, Y, Z, J, g, aR, aa, aS, aT int32
	var z, aU, A, aV, ab, aW, aX, B, aY, ac, ad, K, aZ, L, a0, a1 int32
	var a2, a3, a4, N, a5, a6, ae, af, a7, a8, a9, ba, bb, bc, bd, O int32
	var be, ag, bf, bg, C, P, bh, ah, bi, bj, c, bk, bl, bm, ai, bn int32
	var bo, aj, ak, al, bp, am, bq, an, ao, br, bs, bt, bu, bv, bw, Q int32
	var bx, by, bz, R, bA, S, bB, ap, bC, aq, e, bD, D, bE, E, bF int32
	var bG, F, bH, ar, bI, bJ, bK, bL, as, T, bM, at, au, bN, bO, U int32
	var bP, bQ, bR, n, o, p, q, bS, bT, bU, bV, bW, bX, r, bY, bZ int32
	var b0 int32
	var b1, b2, h, v, av, b3, i, G, H, w, b4, j, aw, s, V, x int64
	var b5, ax, I, ay, az, t, u int64
	y = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	d = l0
	h = l1
	W = y
	l = y
	X = y
	v = 0
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	f = y
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	J = W
	g = X
j:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(f == aa) != 0 {
		goto k
	}
	z = J
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	A = z
n:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	i = h
	B = A
	G = v
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	K = B
	w = G
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	S = K
v:
	bB = m.G1
	if bB == 0 {
		e = S
		x = w
		goto c
	}
	ap = S
	V = w
w:
	bC = m.G1
	if bC != 0 {
		goto x
	}
	aq = base.I32_wrap_i64(V)
y:
	e = aq
	x = V
c:
	bD = m.G1
	if bD != 0 {
		goto z
	}
	D = base.B2i32(i&1 == 0)
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	E = D
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	ax = i
E:
	F = E
	I = ax
F:
	bH = m.G1
	if bH != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	ar = base.B2i32(e&1 == 0)
H:
	bI = m.G1
	if ar|bI != 0 {
		goto I
	}
	T = e >> 1
J:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	ay = I
	at = T
	au = F
	az = x
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	U = d
N:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	bR = m.G1
	if bR == 0 {
		goto Q
	}
	m.StepsLeft = b
	return
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 32
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b1 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	b2 = *(*int64)(unsafe.Add(a, uint32(k)+4))
	d = aF
	h = b2
	W = aG
	l = aH
	X = aI
	v = b1
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = u
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 32
	m.StepsLeft = b
	return
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aP
	goto h
i:
	Y = m.G0
	Z = Y - 16
	m.G0 = Z
	J = Y
	g = Z
	goto j
k:
	m.StepsLeft = b - 1
	aS = Fn4575(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		n = d
		t = h
		o = J
		p = l
		u = v
		q = 0
		goto a
	}
	z = aS
	goto l
m:
	if z != 0 {
		ay = h
		at = z
		au = l
		az = v
		goto L
	}
	A = g + 8
	goto n
o:
	m.StepsLeft = b - 1
	Fn4567(m, h, 2000000001, A, g)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		n = d
		t = h
		o = A
		p = l
		u = v
		q = ab
		goto a
	}
	goto p
q:
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	b3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	i = b3
	B = base.B2i32(av&1 == 0)
	G = av
	goto r
s:
	if B != 0 {
		ap = B
		V = G
		goto w
	}
	H = G >> 1
	ac = base.B2i32(2147483647 < uint64(H+1073741824))
	if ac != 0 {
		K = ac
		w = H
		goto t
	}
	ad = 1
	e = base.I32_wrap_i64(H)<<(uint(ad)%32) | ad
	x = H
	goto c
u:
	L = 0
	a0 = m.G1
	if a0 == 2 {
		goto R
	}
	j = w
	ae = L
	af = L
S:
	a7 = m.G1
	if a7 == 2 {
		goto T
	}
	O = L
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	C = ae
	P = af
W:
	bh = m.G1
	ah = 0
	if base.B2i32(bh == ah)|base.B2i32(O == ah) != 0 {
		goto X
	}
	c = C
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
aa:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(O == 1) != 0 {
		goto ab
	}
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		n = d
		t = i
		o = K
		p = l
		u = w
		q = 2
		goto a
	}
	S = R
	goto v
R:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a4)))
	b4 = *(*int64)(unsafe.Add(a, uint32(N)))
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	j = b4
	ae = a6
	af = a5
	goto S
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ao
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = P
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	R = 0
	goto b
T:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	O = bd
	goto U
V:
	if !(uint64(j+1073741824) <= 2147483647) {
		bf = *(*int32)(unsafe.Add(a, _consts[8]))
		bg = *(*int32)(unsafe.Add(a, _consts[5]))
		C = bg
		P = bf
		goto W
	}
	ag = 1
	R = base.I32_wrap_i64(j)<<(uint(ag)%32) | ag
	goto b
X:
	m.StepsLeft = b - 1
	bi = Fn1440(m, C, P, 10, 20)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		an = C
		ao = 0
		goto d
	}
	c = bi
	goto Y
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl&-253953 | 90112
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		an = c
		ao = ai
		goto d
	}
	goto ac
ad:
	aw = j >> 63
	s = aw ^ j - aw
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&16384 != 0 {
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = s
	if 4294967296 <= uint64(s) {
		goto af
	}
	am = base.B2i32(base.I32_wrap_i64(s) != 0)
ag:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = am
ah:
	if j < 0 {
		goto ai
	}
aj:
	R = c
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto ak
	}
	ak = 0
al:
	if 4294967296 <= uint64(s) {
		goto am
	}
	al = ak
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj&-229377 | al
	goto ah
ak:
	ak = 32768
	goto al
am:
	al = 65536
	goto an
af:
	am = 2
	goto ag
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq & -8193
	goto aj
x:
	aq = ap
	goto y
z:
	D = l
	goto A
B:
	if D == 0 {
		F = D
		I = i >> 1
		goto F
	}
	E = base.I32_wrap_i64(i)
	goto C
D:
	m.StepsLeft = b - 1
	b5 = Fn2681(m, E)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = d
		t = i
		o = e
		p = E
		u = x
		q = 3
		goto a
	}
	ax = b5
	goto E
G:
	ar = F
	goto H
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 4) != 0 {
		goto ao
	}
	as = e
ap:
	T = as
	goto J
ao:
	m.StepsLeft = b - 1
	bK = Fn2657(m, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		n = d
		t = I
		o = e
		p = F
		u = x
		q = 4
		goto a
	}
	as = bK
	goto ap
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	m.G0 = g + 16
	m.StepsLeft = b
	return
M:
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	U = bO
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16847020, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = U
		t = ay
		o = at
		p = au
		u = az
		q = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, i, N, ag, O, aY int32
	var aZ, a0, a1, a2, a3, a4, e, a5, a6, ah, f, a7, ai, a8, a9, j int32
	var ba, bb, g, bc, bd, aj, be, bf, bg, bh, B, s, bi, bj, bk, C int32
	var bl, ak, al, P, bm, Q, bn, bo, bp, bq, br, R, bs, bt, am, an int32
	var bu, bv, bw, bx, by, bz, bA, S, bB, ao, bC, bD, D, T, bE, ap int32
	var bF, bG, c, bH, bI, bJ, aq, bK, bL, ar, as, at, bM, au, bN, av int32
	var aw, bO, bP, bQ, bR, bS, bT, U, bU, bV, bW, V, bX, W, bY, ax int32
	var bZ, ay, v, b0, X, b1, b2, b3, b4, b5, Y, b6, b7, b8, d, az int32
	var aA, b9, ca, cb, cc, cd, ce, cf, Z, cg, ch, ci, aB, cj, aa, ab int32
	var ck, aC, cl, cm, h, cn, co, cp, cq, aD, cr, cs, aE, aF, ct, cu int32
	var cv, cw, cx, cy, ac, cz, cA, cB, E, cC, ad, cD, k, aG, cE, cF int32
	var aH, w, aI, x, aJ, aK, aL, ae, cG, cH, cI, l, n, o, p, cJ int32
	var cK, cL, cM, cN, cO, y, cP, cQ, cR int32
	var cS, F, cT, G, cU, H, cV, I, aM, J, K, z, cW, q, aN, t int64
	var af, L, aO, r int64
	A = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	i = l0
	N = A
	ag = A
	O = A
	F = 0
l:
	aY = m.G1
	if aY == 2 {
		goto m
	}
	e = A
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	f = ag
p:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(e == ai) != 0 {
		goto q
	}
	j = N
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	g = O
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	G = F
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	H = G
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	I = H
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	B = i
	s = j
B:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	C = B
	J = I
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	P = C
	z = J
H:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	W = P
J:
	bY = m.G1
	if bY == 0 {
		v = W
		L = z
		goto g
	}
	ax = W
	af = z
K:
	bZ = m.G1
	if bZ != 0 {
		goto L
	}
	ay = base.I32_wrap_i64(af)
M:
	v = ay
	L = af
g:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	ad = v
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	k = ad
	aG = s
	aO = L
Q:
	cE = m.G1
	if cE == 0 {
		goto R
	}
	ae = aG
S:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	cI = m.G1
	if cI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cS = *(*int64)(unsafe.Add(a, uint32(u)+4))
	i = aU
	N = aW
	ag = aV
	O = aX
	F = cS
	goto l
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = p
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	m.StepsLeft = b
	return 0
m:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	e = a4
	goto n
o:
	a6 = m.G0
	ah = a6 - 32
	m.G0 = ah
	f = ah
	goto p
q:
	m.StepsLeft = b - 1
	a8 = Fn1043(m, i, 17209152)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		l = i
		n = N
		o = O
		r = F
		p = 0
		goto a
	}
	j = a8
	goto r
s:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	g = base.B2i32(bb&14336 == 6144)
	goto t
u:
	if g != 0 {
		k = i
		aG = j
		aO = F
		goto Q
	}
	cT = *(*int64)(unsafe.Add(a, uint32(j)))
	G = cT
	goto v
w:
	m.StepsLeft = b - 1
	cU = Fn4641(m, G)
	a = m.M
	b = m.StepsLeft
	aj = 1
	be = m.G1
	if be == aj {
		l = i
		n = j
		o = g
		r = G
		p = aj
		goto a
	}
	H = cU
	goto x
y:
	m.StepsLeft = b - 1
	cV = Fn4557(m, H, 2000001)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = i
		n = j
		o = g
		r = H
		p = 2
		goto a
	}
	I = cV
	goto z
A:
	B = f + 24
	s = f + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn4567(m, I, 2000000001, B, s)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = B
		n = s
		o = g
		r = I
		p = 3
		goto a
	}
	goto D
E:
	aM = *(*int64)(unsafe.Add(a, uint32(f)+24))
	C = base.B2i32(aM&1 == 0)
	J = aM
	goto F
G:
	if C != 0 {
		ax = C
		af = J
		goto K
	}
	K = J >> 1
	ak = base.B2i32(2147483647 < uint64(K+1073741824))
	if ak != 0 {
		P = ak
		z = K
		goto H
	}
	al = 1
	v = base.I32_wrap_i64(K)<<(uint(al)%32) | al
	L = K
	goto g
I:
	Q = 0
	bn = m.G1
	if bn == 2 {
		goto W
	}
	q = z
	am = Q
	an = Q
X:
	bu = m.G1
	if bu == 2 {
		goto Y
	}
	S = Q
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	D = am
	T = an
ab:
	bE = m.G1
	ap = 0
	if base.B2i32(bE == ap)|base.B2i32(S == ap) != 0 {
		goto ac
	}
	c = D
ad:
	bH = m.G1
	if bH == 0 {
		goto ae
	}
af:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
ah:
	bL = m.G1
	if bL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		l = P
		n = s
		o = g
		r = z
		p = 4
		goto a
	}
	W = V
	goto J
W:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(br)))
	cW = *(*int64)(unsafe.Add(a, uint32(R)))
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	q = cW
	am = bt
	an = bs
	goto X
h:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(U))) = q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = T
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	V = 0
	goto d
Y:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	S = bA
	goto Z
aa:
	if !(uint64(q+1073741824) <= 2147483647) {
		bC = *(*int32)(unsafe.Add(a, _consts[8]))
		bD = *(*int32)(unsafe.Add(a, _consts[5]))
		D = bD
		T = bC
		goto ab
	}
	ao = 1
	V = base.I32_wrap_i64(q)<<(uint(ao)%32) | ao
	goto d
ac:
	m.StepsLeft = b - 1
	bF = Fn1440(m, D, T, 10, 20)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		av = D
		aw = 0
		goto h
	}
	c = bF
	goto ad
ae:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI&-253953 | 90112
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bK = m.G1
	if bK == aq {
		av = c
		aw = aq
		goto h
	}
	goto ah
ai:
	aN = q >> 63
	t = aN ^ q - aN
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&16384 != 0 {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(bM))) = t
	if 4294967296 <= uint64(t) {
		goto ak
	}
	au = base.B2i32(base.I32_wrap_i64(t) != 0)
al:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = au
am:
	if q < 0 {
		goto an
	}
ao:
	V = c
	goto d
aj:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto ap
	}
	as = 0
aq:
	if 4294967296 <= uint64(t) {
		goto ar
	}
	at = as
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = ar&-229377 | at
	goto am
ap:
	as = 32768
	goto aq
ar:
	at = 65536
	goto as
ak:
	au = 2
	goto al
an:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bN & -8193
	goto ao
L:
	ay = ax
	goto M
N:
	X = 0
	b1 = m.G1
	if b1 == 2 {
		goto at
	}
	d = v
	az = X
	aA = X
au:
	b9 = m.G1
	if b9 == 2 {
		goto av
	}
	Z = X
aw:
	cg = m.G1
	if cg == 0 {
		goto ax
	}
	aa = az
	ab = aA
ay:
	ck = m.G1
	aC = 0
	if base.B2i32(ck == aC)|base.B2i32(Z == aC) != 0 {
		goto az
	}
	h = aa
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
aC:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(Z == 1) != 0 {
		goto aD
	}
aE:
	cs = m.G1
	if cs == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cC = m.G1
	if cC == 1 {
		l = v
		n = s
		o = g
		r = L
		p = 5
		goto a
	}
	ad = E
	goto O
at:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = b6
	az = b8
	aA = b7
	goto au
i:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aF
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	E = 0
	goto b
av:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	Z = cf
	goto aw
ax:
	if d&1 != 0 {
		goto aG
	}
	if d == 0 {
		goto e
	}
	if d&2 != 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch&31 != 10 {
		goto e
	}
	E = d
	goto b
aG:
	E = d
	goto b
e:
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = ci + 8
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	aa = aB
	ab = cj
	goto ay
az:
	m.StepsLeft = b - 1
	cl = Fn2843(m, d, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aE = aa
		aF = 0
		goto i
	}
	h = cl
	goto aA
aB:
	if h&1 == 0 {
		goto aH
	}
aI:
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cp+8))) = ab
	E = h
	goto b
f:
	goto aC
aH:
	if h == 0 {
		goto f
	}
	if h&2 != 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 10 {
		goto f
	}
	goto aI
aD:
	m.StepsLeft = b - 1
	Fn2844(m, d, 16811085, 16784433, h)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cr = m.G1
	if cr == aD {
		aE = h
		aF = aD
		goto i
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = f + 32
	m.StepsLeft = b
	return ad
R:
	cF = *(*int32)(unsafe.Add(a, _consts[35]))
	if k == 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	w = k + 4
c:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI != 0 {
		goto aJ
	}
aK:
	aL = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	ae = cF
	goto S
j:
	switch k {
	case 0:
		w = 17863916
		goto c
	default:
	case 2:
		goto aM
	case 6:
		goto aN
	}
	if k&1 != 0 {
		goto aO
	}
	aH = 17865128
aP:
	w = aH
	goto c
aN:
	w = 17863912
	goto c
aM:
	w = 17863908
	goto c
aO:
	aH = 17863836
	goto aP
aJ:
	x = aI
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(x&3 == 0)&base.B2i32(aJ&8223 == 8194) != 0 {
		goto aR
	}
	if aJ&31 != 28 {
		aL = x
		goto aL
	}
aR:
	aK = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if aK != 0 {
		x = aK
		goto aQ
	}
	goto aK
T:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16922462, f)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		l = k
		n = ae
		o = g
		r = aO
		p = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, c, N, u int32
	var v, af, ag, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, ah, ai, k int32
	var d, w, a9, aj, ba, ak, bb, al, bc, x, y, O, bd, am, z, be int32
	var bf, bg, bh, bi, l, bj, bk, bl, bm, bn, P, A, an, Q, ao, bo int32
	var bp, bq, br, bs, bt, bu, R, bv, ap, S, T, U, bw, aq, bx, by int32
	var h, bz, ar, bA, bB, as, V, bC, at, bD, bE, au, av, aw, bF, bG int32
	var bH, bI, bJ, bK, n, bL, bM, bN, ax, bO, e, bP, ay, az, B, C int32
	var i, bQ, D, bR, bS, aA, bT, E, bU, aB, aC, aD, W, bV, bW, bX int32
	var aE, bY, bZ, F, b0, aF, b1, b2, b3, b4, b5, X, b6, b7, b8, Y int32
	var Z, aG, b9, ca, cb, cc, cd, ce, cf, aa, cg, ch, G, H, I, ci int32
	var aH, cj, ck, aI, cl, J, cm, ab, cn, co, aJ, cp, aK, aL, cq, cr int32
	var cs, ct, cu, cv, ac, cw, cx, cy, aM, cz, K, cA, cB, cC, cD, cE int32
	var cF, cG, cH, ad, cI, cJ, cK, cL, cM, cN, cO, cP, aN, cQ, cR, cS int32
	var cT, cU, cV, cW, aO, cX, cY, cZ, c0, c1, c2, c3, o, ae, c4, c5 int32
	var c6, p, q, r, s, t, c7, c8, c9, da, db, dc, j, dd, de, df int32
	_ = bS
	L = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	c = l0
	N = l1
	u = l2
	v = l3
	af = L
	ag = L
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	g = L
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	k = N
	d = af
	w = ag
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	y = u
	O = w
o:
	bd = m.G1
	am = 0
	if base.B2i32(bd == am)|base.B2i32(g == am) != 0 {
		goto p
	}
	e = y
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	B = c
	C = v
	i = O
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	D = C
u:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	E = D
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	W = B
z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	aE = W
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	F = aE
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	K = F
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		goto I
	}
	o = K
	ae = e
c:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aU
	N = aZ
	u = aV
	v = aW
	af = aX
	ag = aY
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = t
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 24
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto k
l:
	a8 = m.G0
	ah = a8 - 48
	m.G0 = ah
	ai = N - c
	k = ai
	d = ah
	w = base.B2i32(ai < 2)
	goto m
n:
	if w != 0 {
		x = w
		goto b
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ba = base.B2i32(uint32(aj-58) < 4294967286)
	if uint32(aj-58) < 4294967286 {
		x = ba
		goto b
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	bb = base.B2i32(uint32(ak-58) < 4294967286)
	if uint32(ak-58) < 4294967286 {
		x = bb
		goto b
	}
	if k == 2 {
		o = c
		ae = u
		goto c
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	bc = base.B2i32(uint32(al-58) < 4294967286)
	if uint32(al-58) < 4294967286 {
		o = c
		ae = u
		goto c
	}
	x = bc
b:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	y = d + 32
	O = x
	goto o
p:
	z = 0
	be = m.G1
	if be == 2 {
		goto K
	}
	P = 16857125
	A = y
	an = z
	Q = z
	ao = z
L:
	bo = m.G1
	if bo == 2 {
		goto M
	}
	R = z
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	T = an
	U = ao
P:
	bw = m.G1
	aq = 0
	if base.B2i32(bw == aq)|base.B2i32(R == aq) != 0 {
		goto Q
	}
	h = T
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	V = Q
T:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(R == 1) != 0 {
		goto U
	}
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		p = c
		q = y
		r = v
		s = O
		t = 0
		goto a
	}
	e = ax
	goto q
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = bj
	A = bn
	an = bk
	Q = bl
	ao = bm
	goto L
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aw
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	ax = 0
	goto d
M:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	R = bu
	goto N
O:
	ap = m.G0
	S = ap - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = A
	T = ap
	U = S
	goto P
Q:
	m.StepsLeft = b - 1
	bx = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		au = T
		av = Q
		aw = 0
		goto e
	}
	h = bx
	goto R
S:
	ar = h + 12
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bA&32 != 0 {
		goto X
	}
	as = ar
Y:
	V = as
	goto T
X:
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bB
	goto Y
U:
	m.StepsLeft = b - 1
	Fn3923(m, h, V, P, A)
	a = m.M
	b = m.StepsLeft
	at = 1
	bD = m.G1
	if bD == at {
		au = h
		av = V
		aw = at
		goto e
	}
	goto V
W:
	m.G0 = U + 16
	ax = h
	goto d
r:
	ay = c - 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	B = ay
	C = az
	i = az - 45
	goto s
t:
	switch i {
	case 0, 13:
	default:
		E = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	D = d + 16
	goto u
v:
	m.StepsLeft = b - 1
	bS = Fn3921(m, e, 16910741, D)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bT = m.G1
	if bT == aA {
		p = B
		q = e
		r = D
		s = i
		t = aA
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	aB = 10
	if aB <= k {
		goto Z
	}
	aC = k
aa:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	W = aD
	goto z
Z:
	aC = aB
	goto aa
A:
	m.StepsLeft = b - 1
	bW = Fn3921(m, e, 16799967, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		p = W
		q = e
		r = E
		s = i
		t = 2
		goto a
	}
	aE = bW
	goto B
C:
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	F = bZ
	goto D
E:
	aF = 0
	b1 = m.G1
	if b1 == 2 {
		goto ab
	}
	Y = F
	Z = e
	aG = aF
ac:
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	aa = aF
ae:
	cg = m.G1
	if cg == 0 {
		goto af
	}
	H = Z
	I = aG
ag:
	ci = m.G1
	aH = 0
	if base.B2i32(ci == aH)|base.B2i32(aa == aH) != 0 {
		goto ah
	}
	aI = H
ai:
	cl = m.G1
	if cl != 0 {
		goto aj
	}
	J = I + 12
ak:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(aa == 1) != 0 {
		goto al
	}
	aJ = J
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G1
	if cz == 1 {
		p = F
		q = e
		r = E
		s = i
		t = 3
		goto a
	}
	K = aM
	goto F
ab:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = b6
	Z = b8
	aG = b7
	goto ac
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aL
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	aM = 0
	goto f
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aa = cf
	goto ae
af:
	ch = m.G0
	G = ch - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Z
	H = G + 12
	I = G
	goto ag
ah:
	m.StepsLeft = b - 1
	cj = Fn4050(m, H)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aK = H
		aL = 0
		goto g
	}
	aI = cj
	goto ai
aj:
	J = aI
	goto ak
al:
	ab = 1
	m.StepsLeft = b - 1
	cn = Fn2836(m, ab, J, Y)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == ab {
		aK = J
		aL = ab
		goto g
	}
	aJ = cn
	goto am
an:
	m.G0 = I + 16
	aM = aJ
	goto f
G:
	cB = m.G1
	if cB == 2 {
		goto ao
	}
	ad = K
ap:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto aq
	}
	aN = 0
ar:
	if base.B2i32(cI == 0)|base.B2i32(aN == 0) != 0 {
		goto as
	}
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
av:
	c2 = m.G1
	if c2 == 1 {
		p = K
		q = e
		r = E
		s = i
		t = 4
		goto a
	}
	goto H
ao:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ad = cH
	goto ap
aw:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aO
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ad
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aO
	goto av
aq:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aN = cP
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1149(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(ae))) = o + 2
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	m.G0 = d + 48
	m.StepsLeft = b
	return c5*10 + c6 - 528
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, aM, y, e, d, V int32
	var W, aN, aO, aP, aQ, aR, aS, aT, f, aU, aV, X, z, h, aW, Y int32
	var aX, Z, aa, aY, aZ, a0, a1, a2, ab, a3, a4, r, ac, a5, a6, a7 int32
	var a8, a9, ba, bb, ad, bc, bd, H, be, ae, bf, bg, af, bh, bi, bj int32
	var bk, bl, bm, bn, ag, bo, bp, bq, ah, br, I, bs, i, bt, bu, s int32
	var ai, bv, aj, bw, bx, by, bz, bA, ak, bB, bC, t, al, bD, bE, bF int32
	var bG, bH, bI, bJ, am, bK, bL, J, bM, an, bN, bO, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, ap, bW, bX, bY, aq, ar, bZ, u, b0, b1, b2, as int32
	var b3, c, g, b4, at, v, au, w, av, aw, A, j, B, b5, K, L int32
	var b6, b7, C, b8, b9, ca, cb, ax, cc, N, ay, cd, ce, D, cf, E int32
	var O, P, cg, ch, az, aA, ci, cj, Q, ck, F, R, S, cl, cm, cn int32
	var aB, co, cp, aC, T, cq, cr, U, cs, k, l, n, o, p, ct, cu int32
	var cv, cw, cx, cy, x, cz, cA, cB int32
	G = 0
	aD = m.G1
	if aD == 2 {
		goto j
	}
	y = l0
	e = l1
	d = l2
	V = G
	W = G
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	f = G
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	z = V
	h = W
o:
	aW = m.G1
	if z != 0 {
		goto p
	}
	Y = 1
q:
	if Y != 0 {
		goto r
	}
	i = y
s:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto t
	}
	s = base.B2i32(i != e)
u:
	if s != 0 {
		goto v
	}
	ai = 1
w:
	if ai != 0 {
		goto x
	}
	c = i
	g = e
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	j = g
	B = s
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	L = B
C:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	C = L
c:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	ax = j
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	E = ax
	O = d
	P = C
K:
	cg = m.G1
	if cg == 0 {
		goto L
	}
	F = E
	R = O
	S = P
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aB = F
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	aC = aB
Q:
	T = aC
d:
	cq = m.G1
	if cq == 0 {
		goto R
	}
S:
	U = c
e:
	cs = m.G1
	if cs == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	y = aI
	e = aM
	d = aJ
	V = aK
	W = aL
	goto k
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = p
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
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
	X = aV - 16
	m.G0 = X
	z = base.B2i32(0 <= d)
	h = X
	goto o
p:
	Y = aW
	goto q
r:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(f == Z) != 0 {
		goto U
	}
	I = y
V:
	bs = m.G1
	if bs == 0 {
		U = I
		goto e
	}
	i = I
	goto s
U:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto W
	}
	r = e
	ac = aa
X:
	a5 = m.G1
	if a5 == 2 {
		goto Y
	}
	ad = aa
Z:
	bc = m.G1
	if bc == 0 {
		goto aa
	}
	H = ac
ab:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(ad == ae) != 0 {
		goto ac
	}
	af = r
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = m.G1
	if br == 1 {
		k = y
		l = e
		n = d
		o = z
		p = 0
		goto a
	}
	I = ah
	goto V
W:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = a3
	ac = a4
	goto X
af:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	ah = 0
	goto f
Y:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	bd = Fn2806(m, r)
	a = m.M
	b = m.StepsLeft
	H = bd
	goto ab
ac:
	m.StepsLeft = b - 1
	bf = Fn4012(m, H, r)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto af
	}
	af = bf
	goto ad
ae:
	ah = af
	goto f
t:
	s = z
	goto u
v:
	ai = bt
	goto w
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	u = i
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto ai
	}
	as = e
aj:
	b3 = m.G1
	if b3 == 0 {
		U = u
		goto e
	}
	c = u
	g = as
	goto y
ag:
	aj = 0
	bw = m.G1
	if bw == 2 {
		goto ak
	}
	t = i
	al = aj
al:
	bD = m.G1
	if bD == 2 {
		goto am
	}
	am = aj
an:
	bK = m.G1
	if bK == 0 {
		goto ao
	}
	J = al
ap:
	bM = m.G1
	an = 0
	if base.B2i32(bM == an)|base.B2i32(am == an) != 0 {
		goto aq
	}
	ao = t
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bZ = m.G1
	if bZ == ar {
		k = i
		l = e
		n = d
		o = s
		p = ar
		goto a
	}
	u = aq
	goto ah
ak:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = bB
	al = bC
	goto al
at:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = J
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	aq = 0
	goto g
am:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	am = bJ
	goto an
ao:
	m.StepsLeft = b - 1
	bL = Fn2806(m, t)
	a = m.M
	b = m.StepsLeft
	J = bL
	goto ap
aq:
	m.StepsLeft = b - 1
	bN = Fn4012(m, J, t)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto at
	}
	ao = bN
	goto ar
as:
	aq = ao
	goto g
ai:
	m.StepsLeft = b - 1
	b1 = Fn626(m, u, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = u
		l = e
		n = d
		o = s
		p = 2
		goto a
	}
	as = b1
	goto aj
z:
	if g == 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	v = g + 4
b:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au != 0 {
		goto au
	}
av:
	A = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	j = A
	B = base.B2i32(A == 0)
	goto A
h:
	switch g {
	case 0:
		v = 17863916
		goto b
	default:
	case 2:
		goto ax
	case 6:
		goto ay
	}
	if g&1 != 0 {
		goto az
	}
	at = 17865128
aA:
	v = at
	goto b
ay:
	v = 17863912
	goto b
ax:
	v = 17863908
	goto b
az:
	at = 17863836
	goto aA
au:
	w = au
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(w&3 == 0)&base.B2i32(av&8223 == 8194) != 0 {
		goto aC
	}
	if av&31 != 28 {
		A = w
		goto aw
	}
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if aw != 0 {
		w = aw
		goto aB
	}
	goto av
B:
	if B != 0 {
		C = B
		goto c
	}
	K = j & 3
	if K != 0 {
		C = K
		goto c
	}
	L = K
	goto C
D:
	m.StepsLeft = b - 1
	Fn1499(m, c, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = c
		l = j
		n = d
		o = L
		p = 3
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto G
H:
	m.StepsLeft = b - 1
	ca = Fn626(m, c, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = c
		l = j
		n = d
		o = C
		p = 4
		goto a
	}
	ax = ca
	goto I
J:
	N = 0
	if d < N {
		D = N
		goto i
	}
	ay = d & 16777215
	cd = *(*int32)(unsafe.Add(a, _consts[10]))
	if cd <= ay {
		D = N
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay*12)+uint32(_consts[11])))
	D = ce
i:
	cf = *(*int32)(unsafe.Add(a, uint32(D+12)))
	E = 2097152
	O = D
	P = base.B2i32(cf != 1)
	goto K
L:
	if P != 0 {
		T = E
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(O+71))))
	if ch&1 != 0 {
		T = E
		goto d
	}
	az = 12
	aA = c + az
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ci&32 != 0 {
		goto aD
	}
	Q = aA
aE:
	ck = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = Q + ck
	R = Q
	S = h + az
	goto M
aD:
	cj = *(*int32)(unsafe.Add(a, uint32(aA)))
	Q = cj
	goto aE
N:
	m.StepsLeft = b - 1
	cm = Fn3990(m, R, F, 0, S)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = c
		l = F
		n = R
		o = S
		p = 5
		goto a
	}
	aB = cm
	goto O
P:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = cp
	goto Q
R:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cr&-3145729 | T
	goto S
T:
	m.G0 = h + 16
	m.StepsLeft = b
	return U
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bZ, b0, b1, b2, b3, o, b4, b5, b6, b7, b8, k, c, W, p int32
	var aH, b9, ca, cb, cc, cd, ce, cf, d, cg, ch, q, ci, aI, cj, aJ int32
	var z, ck, cl, cm, cn, co, X, cp, cq, cr, aK, aL, aM, cs, ct, cu int32
	var cv, cw, cx, cy, A, cz, cA, cB, cC, r, s, B, cD, aN, cE, aO int32
	var cF, cG, Y, cH, C, cI, cJ, aP, cK, l, cL, aQ, Z, cM, cN, cO int32
	var aR, cP, aa, ab, ac, cQ, cR, cS, cT, cU, cV, ad, cW, cX, cY, ae int32
	var cZ, af, c0, aS, c1, c2, n, c3, aT, c4, D, c5, c6, c7, c8, c9 int32
	var E, da, db, dc, dd, F, ag, ah, ai, de, df, dg, dh, di, dj, dk int32
	var aj, dl, dm, G, dn, aU, aV, do, dp, t, dq, dr, ds, dt, ak, al int32
	var am, du, dv, aW, dw, aX, dx, aY, aZ, a0, a1, a2, dy, dz, dA, dB int32
	var dC, dD, H, dE, dF, dG, a3, a4, dH, an, dI, i, dJ, a5, dK, dL int32
	var dM, dN, dO, a6, dP, dQ, I, a7, dR, ao, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, a8, d0, d1, ap, d2, a9, ba, bb, d3, d4, bc, d5, d6, d7 int32
	var d8, d9, ea, bd, eb, ec, ed, be, ee, u, ef, bf, eg, eh, ei, J int32
	var ej, aq, bg, ek, el, ar, bh, K, L, em, bi, en, eo, ep, eq, er int32
	var bj, es, et, N, bk, eu, ev, ew, ex, ey, ez, eA, bl, eB, eC, bm int32
	var v, eD, eE, as, bn, eF, at, bo, au, eG, bp, eH, eI, av, eJ, eK int32
	var eL, eM, eN, eO, eP, bq, eQ, eR, eS, br, eT, j, eU, bs, eV, eW int32
	var eX, eY, eZ, bt, e0, e1, O, bu, e2, aw, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, bv, fb, fc, ax, fd, bw, bx, by, fe, ff, bz, fg, fh, fi int32
	var fj, fk, fl, bA, fm, fn, fo, bB, fp, w, fq, bC, fr, fs, ft, P int32
	var fu, ay, bD, fv, fw, az, bE, Q, fx, bF, fy, fz, fA, fB, fC, bG int32
	var fD, fE, R, bH, fF, fG, fH, fI, fJ, fK, fL, bI, fM, fN, bJ, x int32
	var fO, fP, aA, bK, fQ, aB, bL, aC, fR, bM, fS, fT, aD, fU, fV, fW int32
	var fX, fY, fZ, f0, bN, f1, f2, f3, bO, f4, S, f5, bP, f6, f7, f8 int32
	var f9, ga, bQ, gb, gc, T, bR, gd, ge, gf, gg, gh, gi, gj, bS, gk int32
	var gl, U, V, gm, bT, gn, gp, bU, gq, gr, gs, gt, gu, gv, gw, bV int32
	var gx, gy, gz, bW, gA, bX, aE, bY, gB, gC, aF, gD, gE, e, f, g int32
	var h, gF, gG, gH, gI, gJ, gK, y, gL, gM, gN int32
	aG = 0
	bZ = m.G1
	if bZ == 2 {
		goto p
	}
	k = l0
	c = l1
	W = l2
	p = l3
	aH = aG
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	d = aG
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	q = aH
u:
	ci = m.G1
	if q != 0 {
		goto v
	}
	aI = 1
w:
	if aI != 0 {
		goto x
	}
	aS = q
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
	n = aS
A:
	c3 = m.G1
	if n != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
	i = k
E:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	u = n
G:
	ef = m.G1
	if u != 0 {
		goto H
	}
	bf = 1
I:
	if bf != 0 {
		goto J
	}
	K = i
	L = u
K:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	j = L
M:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
	w = K
O:
	fq = m.G1
	if w != 0 {
		goto P
	}
	bC = 1
Q:
	if bC != 0 {
		goto R
	}
	Q = w
S:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
	S = Q
U:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 8) != 0 {
		goto V
	}
	bX = S
W:
	aE = bX
	bY = j
X:
	gB = m.G1
	if gB == 0 {
		goto Y
	}
	aF = c
Z:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
d:
	m.StepsLeft = b
	return
p:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k = b4
	c = b8
	W = b5
	p = b6
	aH = b7
	goto q
a:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = h
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 20
	m.StepsLeft = b
	return
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	d = cf
	goto s
t:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	q = base.B2i32(ch != 2)
	goto u
v:
	aI = ci
	goto w
x:
	cj = m.G1
	aJ = 0
	if base.B2i32(cj == aJ)|base.B2i32(d == aJ) != 0 {
		goto ab
	}
	af = q
ac:
	c0 = m.G1
	if c0 == 0 {
		goto ad
	}
ae:
	aS = af
	goto y
ab:
	z = 0
	ck = m.G1
	if ck == 2 {
		goto af
	}
	aK = z
	aL = z
	aM = z
ag:
	cs = m.G1
	if cs == 2 {
		goto ah
	}
	A = z
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
	r = aK
	s = aL
	B = aM
ak:
	cD = m.G1
	if s != 0 {
		goto al
	}
	aN = 1
am:
	if aN != 0 {
		goto an
	}
	C = r
ao:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(A == 1) != 0 {
		goto ap
	}
	l = C
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	Z = s
as:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(A == 2) != 0 {
		goto at
	}
	aR = Z
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cZ = m.G1
	if cZ == 1 {
		e = k
		f = c
		g = q
		h = 0
		goto a
	}
	af = ae
	goto ac
af:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aK = cp
	aL = cr
	aM = cq
	goto ag
c:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ac
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = B
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	ae = 0
	goto b
ah:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	A = cy
	goto ai
aj:
	cA = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	cB = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, _consts[5]))
	r = cA
	s = base.B2i32(cB == 0)
	B = cC
	goto ak
al:
	aN = cD
	goto am
an:
	cE = m.G1
	aO = 0
	if base.B2i32(cE == aO)|base.B2i32(A == aO) != 0 {
		goto aw
	}
	Y = r
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
	C = Y
	goto ao
aw:
	m.StepsLeft = b - 1
	cF = Fn1440(m, B, r, 8199, 8)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aa = r
		ab = s
		ac = 0
		goto c
	}
	Y = cF
	goto ax
ay:
	ae = Y
	goto b
ap:
	m.StepsLeft = b - 1
	cJ = Fn1440(m, B, C, 7, 20)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cK = m.G1
	if cK == aP {
		aa = C
		ab = s
		ac = aP
		goto c
	}
	l = cJ
	goto aq
ar:
	aQ = l + 12
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	Z = aQ
	goto as
at:
	m.StepsLeft = b - 1
	cN = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		aa = l
		ab = Z
		ac = 2
		goto c
	}
	aR = cN
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+16))) = aR
	ae = l
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	goto ae
z:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = c2
	goto A
B:
	aT = c3
	goto C
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 1) != 0 {
		goto az
	}
	an = k
aA:
	dI = m.G1
	if dI == 0 {
		aE = an
		bY = n
		goto X
	}
	i = an
	goto E
az:
	D = 0
	c5 = m.G1
	if c5 == 2 {
		goto aB
	}
	F = c
	ag = D
	ah = D
	ai = D
aC:
	de = m.G1
	if de == 2 {
		goto aD
	}
	aj = D
aE:
	dl = m.G1
	if dl == 0 {
		goto aF
	}
	G = F
aG:
	dn = m.G1
	aU = 0
	if base.B2i32(dn == aU)|base.B2i32(aj == aU) != 0 {
		goto aH
	}
aI:
	dp = m.G1
	if dp == 0 {
		goto aJ
	}
	t = G
aK:
	dq = m.G1
	if dq == 0 {
		goto aL
	}
	ak = ag
	al = ah
	am = ai
aM:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aj == 1) != 0 {
		goto aN
	}
	aX = t
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	dH = m.G1
	if dH == a4 {
		e = k
		f = c
		g = n
		h = a4
		goto a
	}
	an = a3
	goto aA
aB:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	db = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = da
	ag = dd
	ah = db
	ai = dc
	goto aC
f:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = a2
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aZ
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	a3 = 0
	goto e
aD:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aj = dk
	goto aE
aF:
	if F != 0 {
		t = F
		goto aK
	}
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	G = dm
	goto aG
aH:
	aV = 0
	m.StepsLeft = b - 1
	Fn1016(m, G, 16820794, aV)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		aY = G
		aZ = ag
		a0 = ah
		a1 = ai
		a2 = aV
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dr = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ds = Fn6046(m, t)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = ds
	al = dt
	am = dr
	goto aM
aN:
	m.StepsLeft = b - 1
	dv = Fn3998(m, am, t, ak, al)
	a = m.M
	b = m.StepsLeft
	aW = 1
	dw = m.G1
	if dw == aW {
		aY = t
		aZ = ak
		a0 = al
		a1 = am
		a2 = aW
		goto f
	}
	aX = dv
	goto aO
aP:
	a3 = aX
	goto e
F:
	a5 = 0
	dK = m.G1
	if dK == 2 {
		goto aQ
	}
	I = i
	a7 = a5
aR:
	dR = m.G1
	if dR != 0 {
		goto aS
	}
	ao = 0
aT:
	dS = m.G1
	dT = m.G1
	if dT == 2 {
		goto aU
	}
	a8 = a5
aV:
	if base.B2i32(dS == 0)|base.B2i32(a8 == 0) != 0 {
		goto aW
	}
	ap = I
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ee = m.G1
	if ee == 1 {
		e = i
		f = c
		g = n
		h = 2
		goto a
	}
	u = be
	goto G
aZ:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = I
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ao
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	be = 0
	goto g
aQ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(a6)))
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	I = dP
	a7 = dQ
	goto aR
aS:
	ao = a7
	goto aT
aU:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	a8 = dZ
	goto aV
aW:
	m.StepsLeft = b - 1
	d0 = Fn605(m, I)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aZ
	}
	ap = d0
	goto aX
aY:
	a9 = 0
	if a9 < ap {
		goto a0
	}
	ba = a9
a1:
	bb = ba & 16777215
	d3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if bb < d3 {
		goto a2
	}
	bc = ao
a3:
	be = bc
	goto g
a0:
	ba = ap
	goto a1
a2:
	d4 = *(*int32)(unsafe.Add(a, uint32(bb*12)+uint32(_consts[11])))
	bc = d4
	goto a3
H:
	bf = ef
	goto I
J:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 3) != 0 {
		goto a4
	}
	J = i
a5:
	ej = m.G1
	if ej != 0 {
		goto a6
	}
	aq = 0
	if J < aq {
		ar = aq
		goto h
	}
	bg = J & 16777215
	ek = *(*int32)(unsafe.Add(a, _consts[10]))
	if ek <= bg {
		ar = aq
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(bg*12)+uint32(_consts[11])))
	ar = el
h:
	bh = ar
a7:
	K = J
	L = bh
	goto K
a4:
	m.StepsLeft = b - 1
	eh = Fn615(m, i)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = i
		f = c
		g = u
		h = 3
		goto a
	}
	J = eh
	goto a5
a6:
	bh = u
	goto a7
L:
	bi = 0
	en = m.G1
	if en == 2 {
		goto a8
	}
	N = L
	bk = bi
a9:
	eu = m.G1
	if eu == 2 {
		goto ba
	}
	bl = bi
bb:
	eB = m.G1
	if eB == 0 {
		goto bc
	}
	v = bk
bd:
	eD = m.G1
	if eD == 0 {
		goto be
	}
	au = N
bf:
	eG = m.G1
	bp = 0
	if base.B2i32(eG == bp)|base.B2i32(bl == bp) != 0 {
		goto bg
	}
bh:
	eI = m.G1
	if eI == 0 {
		goto bi
	}
	av = au
i:
	eJ = m.G1
	if eJ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eT = m.G1
	if eT == 1 {
		e = K
		f = c
		g = L
		h = 4
		goto a
	}
	j = br
	goto M
a8:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bj)))
	et = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	N = es
	bk = et
	goto a9
bk:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = v
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	br = 0
	goto j
ba:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bl = eA
	goto bb
bc:
	eC = m.G0
	bm = eC - 16
	m.G0 = bm
	v = bm
	goto bd
be:
	if N == 0 {
		goto bl
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N+68)))
	as = eE & 16777215
	bn = base.B2i32(255 < uint32(as))
	if bn == 0 {
		goto bm
	}
	bo = bn
bn:
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	au = bo
	goto bf
bl:
	av = 2
	goto i
bm:
	eF = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	at = Fn193(m, eF, as)
	a = m.M
	b = m.StepsLeft
	if at != 2 {
		av = at
		goto i
	}
	bo = at
	goto bn
bg:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, v)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bk
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.G0 = v + 16
	br = av
	goto j
N:
	bs = 0
	eV = m.G1
	if eV == 2 {
		goto bo
	}
	O = c
	bu = bs
bp:
	e2 = m.G1
	if e2 != 0 {
		goto bq
	}
	aw = 0
br:
	e3 = m.G1
	e4 = m.G1
	if e4 == 2 {
		goto bs
	}
	bv = bs
bt:
	if base.B2i32(e3 == 0)|base.B2i32(bv == 0) != 0 {
		goto bu
	}
	ax = O
bv:
	fd = m.G1
	if fd == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fp = m.G1
	if fp == 1 {
		e = K
		f = c
		g = j
		h = 5
		goto a
	}
	w = bB
	goto O
bx:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = O
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aw
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	bB = 0
	goto k
bo:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 8
	eZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	O = e0
	bu = e1
	goto bp
bq:
	aw = bu
	goto br
bs:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bv = fa
	goto bt
bu:
	m.StepsLeft = b - 1
	fb = Fn605(m, O)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bx
	}
	ax = fb
	goto bv
bw:
	bw = 0
	if bw < ax {
		goto by
	}
	bx = bw
bz:
	by = bx & 16777215
	fe = *(*int32)(unsafe.Add(a, _consts[10]))
	if by < fe {
		goto bA
	}
	bz = aw
bB:
	bB = bz
	goto k
by:
	bx = ax
	goto bz
bA:
	ff = *(*int32)(unsafe.Add(a, uint32(by*12)+uint32(_consts[11])))
	bz = ff
	goto bB
P:
	bC = fq
	goto Q
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 6) != 0 {
		goto bC
	}
	P = w
bD:
	fu = m.G1
	if fu != 0 {
		goto bE
	}
	ay = 0
	if P < ay {
		az = ay
		goto l
	}
	bD = P & 16777215
	fv = *(*int32)(unsafe.Add(a, _consts[10]))
	if fv <= bD {
		az = ay
		goto l
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bD*12)+uint32(_consts[11])))
	az = fw
l:
	bE = az
bF:
	Q = bE
	goto S
bC:
	m.StepsLeft = b - 1
	fs = Fn615(m, c)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = w
		f = c
		g = j
		h = 6
		goto a
	}
	P = fs
	goto bD
bE:
	bE = P
	goto bF
T:
	bF = 0
	fy = m.G1
	if fy == 2 {
		goto bG
	}
	R = Q
	bH = bF
bH:
	fF = m.G1
	if fF == 2 {
		goto bI
	}
	bI = bF
bJ:
	fM = m.G1
	if fM == 0 {
		goto bK
	}
	x = bH
bL:
	fO = m.G1
	if fO == 0 {
		goto bM
	}
	aC = R
bN:
	fR = m.G1
	bM = 0
	if base.B2i32(fR == bM)|base.B2i32(bI == bM) != 0 {
		goto bO
	}
bP:
	fT = m.G1
	if fT == 0 {
		goto bQ
	}
	aD = aC
m:
	fU = m.G1
	if fU == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f4 = m.G1
	if f4 == 1 {
		e = Q
		f = c
		g = j
		h = 7
		goto a
	}
	S = bO
	goto U
bG:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bG)))
	fE = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	R = fD
	bH = fE
	goto bH
bS:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aC
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = x
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	bO = 0
	goto n
bI:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	bI = fL
	goto bJ
bK:
	fN = m.G0
	bJ = fN - 16
	m.G0 = bJ
	x = bJ
	goto bL
bM:
	if R == 0 {
		goto bT
	}
	fP = *(*int32)(unsafe.Add(a, uint32(R+68)))
	aA = fP & 16777215
	bK = base.B2i32(255 < uint32(aA))
	if bK == 0 {
		goto bU
	}
	bL = bK
bV:
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	aC = bL
	goto bN
bT:
	aD = 2
	goto m
bU:
	fQ = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	aB = Fn193(m, fQ, aA)
	a = m.M
	b = m.StepsLeft
	if aB != 2 {
		aD = aB
		goto m
	}
	bL = aB
	goto bV
bO:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, x)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bS
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = x + 16
	bO = aD
	goto n
V:
	bP = 0
	f6 = m.G1
	if f6 == 2 {
		goto bW
	}
	T = S
	bR = bP
bX:
	gd = m.G1
	if gd == 2 {
		goto bY
	}
	bS = bP
bZ:
	gk = m.G1
	if gk == 0 {
		goto b0
	}
	V = bR
b1:
	gm = m.G1
	bT = 0
	if base.B2i32(gm == bT)|base.B2i32(bS == bT) != 0 {
		goto b2
	}
	bU = T
b3:
	gq = m.G1
	if gq == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gA = m.G1
	if gA == 1 {
		e = S
		f = c
		g = j
		h = 8
		goto a
	}
	bX = bW
	goto W
bW:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 8
	ga = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gc = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	T = gb
	bR = gc
	goto bX
b5:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = T
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = V
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	bW = 0
	goto o
bY:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bS = gj
	goto bZ
b0:
	gl = m.G0
	U = gl - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	V = U
	goto b1
b2:
	m.StepsLeft = b - 1
	gn = Fn171(m, 2, V)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto b5
	}
	bU = gn
	goto b3
b4:
	m.G0 = V + 16
	bW = bU
	goto o
Y:
	gC = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = gC
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn181(m, aF, W, aE)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		e = aE
		f = aF
		g = bY
		h = 9
		goto a
	}
	goto d
	goto d
}
func Fn4708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bh, bi, bj, bk, bl, y, bm, bn, bo, bp, aw, l, T, z, bq int32
	var br, bs, bt, bu, bv, bw, d, bx, by, U, c, bz, ax, bA, bB, n int32
	var bC, A, bD, V, ay, bE, bF, o, W, bG, B, bH, bI, bJ, bK, bL int32
	var X, bM, bN, bO, p, az, aA, bP, bQ, bR, bS, bT, bU, bV, q, bW int32
	var bX, aB, aC, e, aD, r, bY, bZ, b0, aE, b1, b2, Y, b3, C, b4 int32
	var s, b5, b6, aF, b7, D, b8, aG, b9, E, ca, cb, cc, Z, cd, aa int32
	var ce, cf, cg, F, G, H, ch, ci, cj, ck, cl, cm, ab, cn, co, cp int32
	var aH, aI, cq, ac, cr, ad, cs, ct, aJ, t, cu, cv, I, f, cw, cx int32
	var cy, ae, cz, af, cA, aK, cB, J, u, cC, aL, cD, cE, cF, cG, cH int32
	var K, cI, cJ, cK, cL, ag, ah, L, aM, cM, cN, cO, cP, cQ, cR, cS int32
	var aN, cT, cU, v, ai, aj, cV, aO, ak, cW, cX, aP, cY, cZ, c0, c1 int32
	var c2, c3, c4, N, c5, c6, c7, aQ, c8, aR, c9, aS, g, da, aT, db int32
	var dc, dd, de, df, aU, dg, dh, O, aV, di, al, dj, dk, dl, dm, dn int32
	var do, dp, dq, aW, dr, ds, am, dt, aX, aY, aZ, du, dv, a0, dw, dx int32
	var dy, dz, dA, dB, a1, dC, dD, dE, a2, dF, w, dG, a3, dH, dI, dJ int32
	var P, dK, an, a4, dL, dM, ao, a5, ap, aq, dN, a6, dO, dP, dQ, dR int32
	var dS, a7, dT, dU, Q, a8, dV, dW, dX, dY, dZ, d0, d1, a9, d2, d3 int32
	var ba, x, d4, d5, ar, bb, d6, as, bc, at, d7, bd, d8, d9, au, ea int32
	var eb, ec, ed, ee, ef, eg, be, eh, ei, ej, bf, ek, bg, av, el, h int32
	var i, j, k, em, en, eo, ep, eq, er, R, es, et, eu int32
	S = 0
	bh = m.G1
	if bh == 2 {
		goto l
	}
	aw = l0
	l = l1
	T = S
	z = S
m:
	bq = m.G1
	if bq == 2 {
		goto n
	}
	d = S
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	c = aw
q:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(d == ax) != 0 {
		goto r
	}
	n = l
s:
	bC = m.G1
	if bC != 0 {
		goto t
	}
	A = base.B2i32(n < 0)
u:
	bD = m.G1
	if A|bD == 0 {
		goto v
	}
	W = n
w:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	ac = W
y:
	cr = m.G1
	if cr == 0 {
		t = ac
		goto z
	}
	ad = ac
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	aJ = ad
C:
	t = aJ
z:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	I = A
	f = z
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	ae = I
G:
	cz = m.G1
	if cz != 0 {
		goto H
	}
	af = base.B2i32(ae == 0)
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	J = t
	u = af
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	aR = J
M:
	c9 = m.G1
	if c9 == 0 {
		goto N
	}
	g = aR
O:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	w = u
Q:
	dG = m.G1
	if w != 0 {
		goto R
	}
	a3 = 1
S:
	if a3 != 0 {
		goto T
	}
	ap = g
	aq = w
U:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
	bg = ap
W:
	av = bg
c:
	el = m.G1
	if el == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = bm
	l = bp
	T = bn
	z = bo
	goto m
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = k
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 16
	m.StepsLeft = b
	return 0
n:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	d = bw
	goto o
p:
	by = m.G0
	U = by - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	c = U
	goto q
r:
	m.StepsLeft = b - 1
	bA = Fn602(m, l)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		h = l
		i = T
		j = z
		k = 0
		goto a
	}
	n = bA
	goto s
t:
	A = T
	goto u
v:
	V = 0
	if n < V {
		o = V
		goto d
	}
	ay = n & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	if bE <= ay {
		o = V
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ay*12)+uint32(_consts[11])))
	o = bF
d:
	if o != 0 {
		ad = o
		goto A
	}
	W = o
	goto w
x:
	B = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	p = c
	az = B
	aA = B
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	q = B
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	e = az
	aD = B
	r = aA
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
af:
	b0 = m.G1
	aE = 0
	if base.B2i32(b0 == aE)|base.B2i32(q == aE) != 0 {
		goto ag
	}
	Y = e
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
aj:
	C = Y
ak:
	b4 = m.G1
	if b4 != 0 {
		goto al
	}
	s = r + 12
am:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(q == 1) != 0 {
		goto an
	}
	D = C
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	E = D
aq:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
as:
	cc = m.G1
	if cc == 0 {
		goto at
	}
	Z = E
au:
	cd = m.G1
	if cd == 0 {
		goto av
	}
	aa = Z
aw:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	cg = m.G1
	if cg == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = 1
	cq = m.G1
	if cq == aI {
		h = W
		i = A
		j = z
		k = aI
		goto a
	}
	ac = aH
	goto y
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+8))
	p = bM
	az = bN
	aA = bO
	goto Z
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = H
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = F
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = r
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	aH = 0
	goto e
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	q = bV
	goto ab
ac:
	bX = m.G0
	aB = bX - 16
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	e = aC
	aD = base.B2i32(aC == 0)
	r = aB
	goto ad
ae:
	if aD != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ&31 == 5 {
		C = e
		goto ak
	}
f:
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		F = p
		G = e
		H = 0
		goto b
	}
	Y = b1
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	goto aj
al:
	s = p
	goto am
an:
	m.StepsLeft = b - 1
	b6 = Fn4059(m, C, s)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		F = s
		G = C
		H = aF
		goto b
	}
	D = b6
	goto ao
ap:
	if D != 0 {
		Z = D
		goto au
	}
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if b9 != 0 {
		aa = aG
		goto aw
	}
	E = aG
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		F = s
		G = E
		H = 2
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = r + 16
	aH = Z
	goto e
ax:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		F = s
		G = aa
		H = 3
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ct = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	aJ = ct
	goto C
D:
	cv = *(*int32)(unsafe.Add(a, _consts[94]))
	I = cv
	f = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	cx = Fn3944(m, I, t, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = t
		i = I
		j = f
		k = 2
		goto a
	}
	ae = cx
	goto G
H:
	af = ae
	goto I
J:
	if af == 0 {
		goto aA
	}
aB:
	av = 2
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	J = c + 4
	u = aK
	goto K
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if cB == 1 {
		goto aC
	}
	goto aB
L:
	aL = 0
	cD = m.G1
	if cD == 2 {
		goto aD
	}
	ag = u
	ah = 2729
	L = J
	aM = aL
aE:
	cM = m.G1
	if cM == 2 {
		goto aF
	}
	aN = aL
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	ai = ah
	aj = aM
aI:
	cV = m.G1
	aO = 0
	if base.B2i32(cV == aO)|base.B2i32(aN == aO) != 0 {
		goto aJ
	}
	aP = L
aK:
	cY = m.G1
	if cY == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c8 = m.G1
	if c8 == 1 {
		h = J
		i = u
		j = f
		k = 3
		goto a
	}
	aR = aQ
	goto M
aD:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ag = cI
	ah = cJ
	L = cK
	aM = cL
	goto aE
aM:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ak
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	aQ = 0
	goto g
aF:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aN = cS
	goto aG
aH:
	cU = m.G0
	v = cU - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ah
	ai = v + 8
	aj = v
	goto aI
aJ:
	ak = 0
	m.StepsLeft = b - 1
	cW = Fn3958(m, ag, 2338, ak, ai, ak)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aM
	}
	aP = cW
	goto aK
aL:
	m.G0 = aj + 16
	aQ = aP
	goto g
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS == 0 {
		av = 2
		goto c
	}
	g = aS
	goto O
P:
	aT = 0
	db = m.G1
	if db == 2 {
		goto aN
	}
	O = g
	aV = aT
aO:
	di = m.G1
	if di != 0 {
		goto aP
	}
	al = 0
aQ:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	aW = aT
aS:
	if base.B2i32(dj == 0)|base.B2i32(aW == 0) != 0 {
		goto aT
	}
	am = O
aU:
	dt = m.G1
	if dt == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		h = g
		i = u
		j = f
		k = 4
		goto a
	}
	w = a2
	goto Q
aW:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = al
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	a2 = 0
	goto h
aN:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aU)))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	O = dg
	aV = dh
	goto aO
aP:
	al = aV
	goto aQ
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aW = dq
	goto aS
aT:
	m.StepsLeft = b - 1
	dr = Fn605(m, O)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aW
	}
	am = dr
	goto aU
aV:
	aX = 0
	if aX < am {
		goto aX
	}
	aY = aX
aY:
	aZ = aY & 16777215
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	if aZ < du {
		goto aZ
	}
	a0 = al
a0:
	a2 = a0
	goto h
aX:
	aY = am
	goto aY
aZ:
	dv = *(*int32)(unsafe.Add(a, uint32(aZ*12)+uint32(_consts[11])))
	a0 = dv
	goto a0
R:
	a3 = dG
	goto S
T:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 5) != 0 {
		goto a1
	}
	P = g
a2:
	dK = m.G1
	if dK != 0 {
		goto a3
	}
	an = 0
	if P < an {
		ao = an
		goto i
	}
	a4 = P & 16777215
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	if dL <= a4 {
		ao = an
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a4*12)+uint32(_consts[11])))
	ao = dM
i:
	a5 = ao
a4:
	ap = P
	aq = a5
	goto U
a1:
	m.StepsLeft = b - 1
	dI = Fn615(m, g)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = g
		i = w
		j = f
		k = 5
		goto a
	}
	P = dI
	goto a2
a3:
	a5 = w
	goto a4
V:
	a6 = 0
	dO = m.G1
	if dO == 2 {
		goto a5
	}
	Q = aq
	a8 = a6
a6:
	dV = m.G1
	if dV == 2 {
		goto a7
	}
	a9 = a6
a8:
	d2 = m.G1
	if d2 == 0 {
		goto a9
	}
	x = a8
ba:
	d4 = m.G1
	if d4 == 0 {
		goto bb
	}
	at = Q
bc:
	d7 = m.G1
	bd = 0
	if base.B2i32(d7 == bd)|base.B2i32(a9 == bd) != 0 {
		goto bd
	}
be:
	d9 = m.G1
	if d9 == 0 {
		goto bf
	}
	au = at
j:
	ea = m.G1
	if ea == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ek = m.G1
	if ek == 1 {
		h = ap
		i = aq
		j = f
		k = 6
		goto a
	}
	bg = bf
	goto W
a5:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(a7)))
	dU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = dT
	a8 = dU
	goto a6
bh:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(be))) = at
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = x
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bf = 0
	goto k
a7:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	a9 = d1
	goto a8
a9:
	d3 = m.G0
	ba = d3 - 16
	m.G0 = ba
	x = ba
	goto ba
bb:
	if Q == 0 {
		goto bi
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Q+68)))
	ar = d5 & 16777215
	bb = base.B2i32(255 < uint32(ar))
	if bb == 0 {
		goto bj
	}
	bc = bb
bk:
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	at = bc
	goto bc
bi:
	au = 2
	goto j
bj:
	d6 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	as = Fn193(m, d6, ar)
	a = m.M
	b = m.StepsLeft
	if as != 2 {
		au = as
		goto j
	}
	bc = as
	goto bk
bd:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, x)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = x + 16
	bf = au
	goto k
X:
	m.G0 = c + 16
	m.StepsLeft = b
	return av
}
func Fn4752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, r, s, ad, h, ae, t, u, G, H, f, af, e, i, ag, j int32
	var d, I, ah, J, K, v, w, L, ai, k, aj, g, N, x, y, ak int32
	var l, O, c, n, P, Q, R, S, T, z, U, A, o, B, V, p int32
	var W, C, X, Y, D, q, al, Z, E int32
	var aa, am, an, ab, ac int64
	_, _ = ad, aj
	F = 16
	r = *(*int32)(unsafe.Add(b, uint32(l0+F)))
	s = *(*int32)(unsafe.Add(b, uint32(l1+F)))
	ad = base.B2i32(r < s)
	if r < s {
		goto f
	}
	h = l0
g:
	ae = *(*int32)(unsafe.Add(b, uint32(h+4)))
	if r < s {
		goto h
	}
	t = l1
i:
	u = 16
	G = *(*int32)(unsafe.Add(b, uint32(t+u)))
	H = *(*int32)(unsafe.Add(b, uint32(h+u)))
	f = G + H
	af = *(*int32)(unsafe.Add(b, uint32(h+8)))
	e = ae + base.B2i32(af < f)
	if u <= e {
		goto j
	}
	i = e << 2
	ag = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[95])))
	j = ag
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[95])))
	if d == j {
		goto l
	}
	I = d
m:
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[95]))) = I
	if d == -1 {
		j = d
		goto b
	}
	if d != j {
		j = d
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(d)))
	J = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[95])))
	if J == -1 {
		goto n
	}
	K = J
o:
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[95]))) = K
	c = d
p:
	*(*int64)(unsafe.Add(b, uint32(c+12))) = 0
	n = c + 20
	P = f << 2
	if uint32(n+P) <= uint32(n) {
		goto c
	}
	Q = P + c + 20
	R = c + 24
	if uint32(R) < uint32(Q) {
		goto q
	}
	S = R
r:
	T = (S-c-21)&-4 + 4
	if T == 0 {
		goto c
	}
	base.MemoryFill(m, n, int32(0), T)
c:
	z = t + 20
	U = z + G<<2
	if uint32(z) < uint32(U) {
		goto s
	}
t:
	if f <= 0 {
		E = f
		goto d
	}
	D = f<<2 + c + 16
	q = f
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = *(*int32)(unsafe.Add(b, uint32(D)))
	if al != 0 {
		E = q
		goto d
	}
	Z = 1
	if Z < q {
		D = D - 4
		q = q - Z
		goto u
	}
	E = 0
d:
	*(*int32)(unsafe.Add(b, uint32(c+16))) = E
	m.StepsLeft = a
	return c
e:
	*(*int32)(unsafe.Add(b, uint32(l+8))) = O
	*(*int32)(unsafe.Add(b, uint32(l+4))) = e
	c = l
	goto p
a:
	m.StepsLeft = a - 1
	ak = Fn6052(m, y&-8)
	b = m.M
	a = m.StepsLeft
	l = ak
	O = x
	goto e
f:
	h = l1
	goto g
h:
	t = l0
	goto i
j:
	x = int32(1) << (uint(e) % 32)
	y = int32(int64(int32(4)<<(uint(e)%32)) + int64(int32(27)))
	goto a
k:
	v = int32(1) << (uint(e) % 32)
	w = int32(int64(int32(4)<<(uint(e)%32)) + int64(int32(27)))
	L = int32(uint32(w) >> 3)
	ai = *(*int32)(unsafe.Add(b, _consts[96]))
	k = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 288 < uint32((k-17865696)>>3+L) {
		x = v
		y = w
		goto a
	}
	aj = 17841844
	g = *(*int32)(unsafe.Add(b, _consts[96]))
	if k == g {
		goto w
	}
	N = g
x:
	*(*int32)(unsafe.Add(b, _consts[96])) = N
	if k != g {
		k = g
		goto v
	}
	if g != 0 {
		l = g
		O = v
		goto e
	}
	x = v
	y = w
	goto a
l:
	I = -1
	goto m
n:
	K = ah
	goto o
w:
	N = k + L<<3
	goto x
q:
	S = Q
	goto r
s:
	A = h + 20
	o = n
	B = z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(B)))
	if V != 0 {
		goto z
	}
A:
	X = 4
	Y = B + X
	if uint32(Y) < uint32(U) {
		o = o + X
		B = Y
		goto y
	}
	goto t
z:
	p = 0
	aa = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = p + o
	am = int64(*(*uint32)(unsafe.Add(b, uint32(W))))
	an = int64(*(*uint32)(unsafe.Add(b, uint32(A+p))))
	ab = aa + am + an*base.I64_extend_i32_u(V)
	*(*uint32)(unsafe.Add(b, uint32(W))) = uint32(ab)
	ac = int64(uint64(ab) >> 32)
	C = p + 4
	if uint32(A+C) < uint32(A+H<<2) {
		p = C
		aa = ac
		goto B
	}
	*(*uint32)(unsafe.Add(b, uint32(C+o))) = uint32(ac)
	goto A
}
func Fn4753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, n, af, o, p, F, G, H, I, J, K, c, g, ag, h, d int32
	var L, ah, N, O, q, r, P, ai, i, aj, f, Q, s, t, ak, k int32
	var R, e, S, u, v, w, al, T, x, y, z, am, U, V, W, l int32
	var A, an, X, Y, ao, B, Z, aa, ab, C, ap, aq, ac, j, ar, ad int32
	var D, ae int32
	_ = aj
	E = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	n = int32(uint32(l1) >> 5)
	af = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	o = n + af
	p = o + 1
	F = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if F < p {
		goto e
	}
	c = E
f:
	if 16 <= c {
		goto g
	}
	g = c << 2
	ag = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[95])))
	h = ag
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[95])))
	if d == h {
		goto i
	}
	L = d
j:
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[95]))) = L
	if d == -1 {
		h = d
		goto c
	}
	if d != h {
		h = d
		goto c
	}
	ah = *(*int32)(unsafe.Add(b, uint32(d)))
	N = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[95])))
	if N == -1 {
		goto k
	}
	O = N
l:
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[95]))) = O
	e = d
m:
	*(*int64)(unsafe.Add(b, uint32(e+12))) = 0
	S = e + 20
	if n != 0 {
		goto n
	}
	v = S
o:
	w = l0 + 20
	al = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	T = w + al<<2
	x = l1 & 31
	if x == 0 {
		goto p
	}
	W = 0
	l = w
	A = v
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(A))) = int32(int64(an<<(uint(x)%32)) | int64(W))
	X = 4
	Y = A + X
	ao = *(*int32)(unsafe.Add(b, uint32(l)))
	B = int32(uint32(ao) >> (uint(32-x) % 32))
	Z = l + X
	if uint32(Z) < uint32(T) {
		W = B
		l = Z
		A = Y
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(Y))) = B
	if B != 0 {
		goto r
	}
	aa = o
s:
	ab = aa
t:
	*(*int32)(unsafe.Add(b, uint32(e+16))) = ab
	C = l0 + 4
	ap = *(*int32)(unsafe.Add(b, uint32(C)))
	if ap <= 15 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6053(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
e:
	G = E
	H = F
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = G + I
	K = H << (uint(I) % 32)
	if K < p {
		G = J
		H = K
		goto u
	}
	c = J
	goto f
d:
	*(*int32)(unsafe.Add(b, uint32(k+8))) = R
	*(*int32)(unsafe.Add(b, uint32(k+4))) = c
	e = k
	goto m
b:
	m.StepsLeft = a - 1
	ak = Fn6052(m, t&-8)
	b = m.M
	a = m.StepsLeft
	k = ak
	R = s
	goto d
g:
	s = int32(1) << (uint(c) % 32)
	t = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(27)))
	goto b
h:
	q = int32(1) << (uint(c) % 32)
	r = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(27)))
	P = int32(uint32(r) >> 3)
	ai = *(*int32)(unsafe.Add(b, _consts[96]))
	i = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 288 < uint32((i-17865696)>>3+P) {
		s = q
		t = r
		goto b
	}
	aj = 17841844
	f = *(*int32)(unsafe.Add(b, _consts[96]))
	if i == f {
		goto w
	}
	Q = f
x:
	*(*int32)(unsafe.Add(b, _consts[96])) = Q
	if i != f {
		i = f
		goto v
	}
	if f != 0 {
		k = f
		R = q
		goto d
	}
	s = q
	t = r
	goto b
i:
	L = -1
	goto j
k:
	O = ah
	goto l
w:
	Q = i + P<<3
	goto x
n:
	u = n << 2
	if u != 0 {
		goto y
	}
z:
	v = u + e + 20
	goto o
y:
	base.MemoryFill(m, S, int32(0), u)
	goto z
p:
	y = w
	z = v
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(z))) = am
	U = 4
	V = y + U
	if uint32(V) < uint32(T) {
		y = V
		z = z + U
		goto A
	}
	ab = o
	goto t
r:
	aa = p
	goto s
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(C)))
	ac = aq << 2
	j = *(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(b, uint32(ac)+uint32(_consts[95]))) = j
	if j == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	ar = *(*int32)(unsafe.Add(b, uint32(C)))
	ad = ar << 2
	D = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[95])))
	if D == j {
		goto B
	}
	ae = D
C:
	*(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[95]))) = ae
	if D != j {
		goto a
	}
	m.StepsLeft = a
	return e
B:
	ae = l0
	goto C
}
func Fn4802(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, e, q, an int32
	var ao, h, ap, by, bz, bA, bB, bC, bD, bE, i, bF, bG, aq, bH, bI int32
	var K, c, r, bJ, bK, ar, as, bL, at, au, L, bM, av, bN, bO, f int32
	var bP, N, aw, D, O, ax, ay, P, az, aA, Q, aB, aC, R, aD, aE int32
	var bQ, S, j, bR, aF, bS, aG, bT, bU, bV, bW, bX, aH, bY, bZ, k int32
	var aI, b0, b1, b2, b3, b4, b5, b6, E, b7, F, b8, b9, ca, s, cb int32
	var aJ, cc, cd, t, ce, T, U, cf, aK, cg, ch, aL, aM, ci, cj, ck int32
	var V, W, X, cl, cm, cn, co, cp, cq, aN, cr, cs, ct, aO, aP, cu int32
	var l, cv, cw, cx, cy, Y, cz, aQ, aR, cA, u, d, aS, cB, aT, cC int32
	var Z, aa, n, G, aU, aV, v, aW, ab, aX, aY, ac, aZ, a0, a1, a2 int32
	var a3, w, a4, ad, a5, a6, ae, a7, a8, a9, ba, bb, af, ag, ah, H int32
	var cD, I, cE, bc, bd, be, bf, bg, cF, bh, ai, aj, ak, al, cG, cH int32
	var J, cI, cJ, cK, bi, bj, bk, bl, bm, cL, cM, am, cN, cO, cP, x int32
	var y, z, A, B, C, cQ, cR, cS, cT, cU, cV, o, cW, cX, cY int32
	p = 0
	bn = m.G1
	if bn == 2 {
		goto h
	}
	e = l0
	q = l1
	an = p
	ao = p
	h = p
	ap = p
i:
	by = m.G1
	if by == 2 {
		goto j
	}
	i = p
k:
	bF = m.G1
	if bF == 0 {
		goto l
	}
	K = an
	c = ao
	r = ap
m:
	bJ = m.G1
	if bJ|K == 0 {
		goto n
	}
	L = K
o:
	bM = m.G1
	av = 0
	if base.B2i32(bM == av)|base.B2i32(i == av) != 0 {
		goto p
	}
	f = q
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	j = L
s:
	bR = m.G1
	if j != 0 {
		goto t
	}
	aF = 1
u:
	if aF != 0 {
		goto v
	}
	aQ = e
	aR = h
w:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	a8 = aQ
	a9 = j
	ba = c
	bb = aR
y:
	af = a8
	ag = a9
	ah = ba
	H = bb
e:
	cD = m.G1
	if cD == 0 {
		goto z
	}
	bc = af
A:
	bd = bc
	be = ag
	bf = ah
	bg = H
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	bh = bd
	ai = f
	aj = be
	ak = bf
	al = bg
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	J = bh
F:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	cK = m.G1
	if cK == 0 {
		goto I
	}
	bi = J
	bj = ai
	bk = aj
	bl = ak
	bm = al
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	am = bi
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	m.StepsLeft = b
	return
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 24
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bs
	q = bx
	an = bt
	ao = bu
	h = bv
	ap = bw
	goto i
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = C
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	m.StepsLeft = b
	return
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	i = bE
	goto k
l:
	bG = m.G0
	aq = bG - 16
	m.G0 = aq
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	bI = *(*int32)(unsafe.Add(a, _consts[97]))
	K = bH
	c = bI
	r = aq
	goto m
n:
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	at = *(*int32)(unsafe.Add(a, uint32(bL+20)))
	au = base.B2i32(base.B2i32(as == at) == 0)
	if base.B2i32(as == at) == 0 {
		bh = e
		ai = q
		aj = au
		ak = c
		al = h
		goto D
	}
	L = au
	goto o
p:
	m.StepsLeft = b - 1
	bN = Fn4784(m, q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		x = e
		y = q
		z = L
		A = c
		B = h
		C = 0
		goto a
	}
	f = bN
	goto q
r:
	N = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= N {
		S = N
		goto f
	}
	if 170 < uint32(e) {
		goto P
	}
	D = e
Q:
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ax = 1
	ay = aw - ax
	P = D & ay
	az = *(*int32)(unsafe.Add(a, uint32(O+P<<3)))
	if D != int32(uint32(az)>>(uint(ax)%32)) {
		goto R
	}
	aE = P
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(O+aE<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bQ
	S = 1
f:
	j = S
	goto s
P:
	D = int32(uint32(e) >> 4)
	goto Q
R:
	aA = P
	Q = 1
	aB = az
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB&1 == 0 {
		S = N
		goto f
	}
	aC = 1
	R = (aA + Q) & ay
	aD = *(*int32)(unsafe.Add(a, uint32(O+R<<3)))
	if D != int32(uint32(aD)>>(uint(aC)%32)) {
		aA = R
		Q = Q + aC
		aB = aD
		goto T
	}
	aE = R
	goto S
t:
	aF = bR
	goto u
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto U
	}
	l = h
V:
	cv = m.G1
	if cv == 0 {
		goto W
	}
X:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 2) != 0 {
		goto Y
	}
	Y = e
Z:
	cz = m.G1
	if cz == 0 {
		af = Y
		ag = j
		ah = c
		H = l
		goto e
	}
	aQ = Y
	aR = l
	goto w
U:
	aG = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	k = 12
	aI = aG
ab:
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	E = aG
ad:
	b7 = m.G1
	if b7 != 0 {
		goto ae
	}
	F = base.B2i32(k < 0)
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	s = F
ah:
	cb = m.G1
	aJ = 0
	if base.B2i32(cb == aJ)|base.B2i32(E == aJ) != 0 {
		goto ai
	}
	t = k
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	T = t
	U = s
al:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(E == 1) != 0 {
		goto am
	}
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
	aL = T
	aM = U
ap:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(E == 2) != 0 {
		goto aq
	}
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = 1
	cu = m.G1
	if cu == aP {
		x = e
		y = f
		z = j
		A = c
		B = h
		C = aP
		goto a
	}
	l = aO
	goto V
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	k = bY
	aI = bZ
	goto ab
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = X
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = W
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aO = 0
	goto g
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	E = b6
	goto ad
ae:
	F = aI
	goto af
ag:
	if F != 0 {
		T = k
		U = F
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+552)))
	s = ca
	goto ah
ai:
	m.StepsLeft = b - 1
	cc = Fn1430(m, s, k)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		V = k
		W = s
		X = 0
		goto b
	}
	t = cc
	goto aj
ak:
	if t == 0 {
		aL = t
		aM = s
		goto ap
	}
	aO = t
	goto g
am:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cg = m.G1
	if cg == aK {
		V = T
		W = U
		X = aK
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		V = aL
		W = aM
		X = 2
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	goto X
Y:
	m.StepsLeft = b - 1
	cx = Fn4373(m, c, e, l)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		x = e
		y = f
		z = j
		A = c
		B = l
		C = 2
		goto a
	}
	Y = cx
	goto Z
x:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = base.B2i32(d == aS)
	if d == aS {
		bd = cB
		be = d
		bf = c
		bg = u
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT != 0 {
		bi = aT
		bj = f
		bk = d
		bl = c
		bm = u
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = cC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		af = Z
		ag = d
		ah = c
		H = u
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aa != 0 {
		goto at
	}
	a0 = aa
	a1 = c
au:
	if d == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a2 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
c:
	a8 = a0
	a9 = d
	ba = a1
	bb = u
	goto y
at:
	n = aa
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if n == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	if aU != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
d:
	if G != 0 {
		n = G
		goto aw
	}
	a0 = G
	a1 = G
	goto au
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(aU+552)))
	m.StepsLeft = b - 1
	v = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto d
	}
	aW = aV + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ab) < uint32(v) {
		goto ay
	}
	aX = v
az:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ab - aX
	aY = aV + 632
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(ac) < uint32(v) {
		goto aA
	}
	aZ = v
aB:
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac - aZ
	goto d
ay:
	aX = ab
	goto az
aA:
	aZ = ac
	goto aB
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+552)))
	m.StepsLeft = b - 1
	w = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto c
	}
	a4 = a3 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(ad) < uint32(w) {
		goto aC
	}
	a5 = w
aD:
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad - a5
	a6 = a3 + 632
	ae = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(ae) < uint32(w) {
		goto aE
	}
	a7 = w
aF:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ae - a7
	goto c
aC:
	a5 = ad
	goto aD
aE:
	a7 = ae
	goto aF
z:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cE + 1
	bc = I
	goto A
C:
	m.G0 = r + 16
	m.StepsLeft = b
	return
E:
	cH = *(*int32)(unsafe.Add(a, _consts[98]))
	J = cH
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, J, 16794950, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		x = J
		y = ai
		z = aj
		A = ak
		B = al
		C = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cM = *(*int32)(unsafe.Add(a, _consts[63]))
	am = cM
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, am, 16811396, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		x = am
		y = bj
		z = bk
		A = bl
		B = bm
		C = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ba, bb, bc, bd, be, k, bf, bg, bh, bi, bj, e, h, an, ao int32
	var ap, bk, bl, bm, bn, bo, bp, bq, s, br, f, F, bs, aq, bt, t int32
	var u, bu, bv, G, v, w, bw, H, ar, as, at, x, I, bx, au, J int32
	var by, bz, bA, bB, bC, K, bD, bE, bF, l, av, aw, bG, bH, bI, bJ int32
	var bK, bL, bM, L, bN, bO, bP, y, N, bQ, ax, bR, bS, c, bT, bU int32
	var bV, ay, bW, bX, az, aA, O, aB, bY, aC, aD, aE, aF, bZ, b0, b1 int32
	var b2, b3, b4, P, b5, b6, b7, aG, b8, Q, b9, z, R, ca, cb, cc int32
	var cd, ce, cf, cg, ch, A, ci, cj, ck, cl, cm, cn, co, S, cp, aH int32
	var aI, cq, cr, i, cs, aJ, aK, ct, cu, aL, cv, aM, cw, aN, aO, cx int32
	var cy, cz, cA, cB, aP, cC, cD, cE, cF, cG, T, aQ, cH, U, cI, g int32
	var j, V, cJ, cK, W, cL, cM, X, cN, B, aR, aS, aT, C, Y, Z int32
	var cO, aa, cP, cQ, cR, cS, cT, ab, cU, cV, cW, n, aU, aV, cX, cY int32
	var cZ, c0, c1, c2, c3, ac, c4, c5, c6, D, ad, c7, aW, c8, c9, d int32
	var da, db, dc, aX, dd, de, aY, aZ, ae, a0, df, a1, a2, a3, a4, dg int32
	var dh, di, dj, dk, dl, af, dm, dn, do, a5, dp, ag, dq, E, ah, o int32
	var dr, ds, dt, a6, du, a7, a8, a9, p, dv, ai, aj, ak, al, am, dw int32
	var dx, dy, dz, dA, dB, q, dC, dD, dE int32
	r = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	e = l0
	h = l1
	an = r
	ao = r
	ap = r
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	s = r
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	f = an
	F = ap
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	t = ao
	u = F
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	v = h
	w = t
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	x = e
	I = v
v:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(s == au) != 0 {
		goto w
	}
	Q = x
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	z = Q
	R = I
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	U = z
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	g = U
	j = R
	V = w
d:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	W = V
E:
	cL = m.G1
	if cL == 0 {
		goto F
	}
	C = g
	Y = j
	Z = f
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	ag = C
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	E = ag
	ah = Y
	o = Z
e:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	a9 = o
L:
	p = a9
a:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = bf
	h = bj
	an = bg
	ao = bh
	ap = bi
	goto l
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = am
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = u
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	m.StepsLeft = b
	return 0
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	s = bq
	goto n
o:
	f = 10
	F = base.B2i32(e == 0)
	goto p
q:
	if F != 0 {
		p = f
		goto a
	}
	if e&3 != 0 {
		p = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.B2i32(aq != bt)
	u = aq
	goto r
s:
	if t != 0 {
		g = e
		j = h
		V = t
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[99]))))
	G = bv & 4
	if G != 0 {
		g = e
		j = h
		V = G
		goto d
	}
	v = base.B2i32(h != 14)
	w = G
	goto t
u:
	if v != 0 {
		z = e
		R = v
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ar = 0
	as = base.B2i32(H+1073741824 < ar)
	if as != ar {
		x = H
		I = as
		goto v
	}
	at = 1
	m.StepsLeft = b
	return H<<(uint(at)%32) | at
w:
	J = 0
	by = m.G1
	if by == 2 {
		goto N
	}
	l = x
	av = J
	aw = J
O:
	bG = m.G1
	if bG == 2 {
		goto P
	}
	L = J
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	y = av
	N = aw
S:
	bQ = m.G1
	ax = 0
	if base.B2i32(bQ == ax)|base.B2i32(L == ax) != 0 {
		goto T
	}
	c = y
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(L == 1) != 0 {
		goto X
	}
Y:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		ai = x
		aj = I
		ak = f
		al = w
		am = 0
		goto b
	}
	Q = aG
	goto x
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	l = bD
	av = bF
	aw = bE
	goto O
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aG = 0
	goto f
P:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	L = bM
	goto Q
R:
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	y = bP
	N = bO
	goto S
T:
	m.StepsLeft = b - 1
	bR = Fn1440(m, y, N, 10, 20)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aE = y
		aF = 0
		goto g
	}
	c = bR
	goto U
V:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bU&-253953 | 57344
	goto W
X:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bW = m.G1
	if bW == ay {
		aE = c
		aF = ay
		goto g
	}
	goto Y
Z:
	az = l >> 31
	aA = az ^ l - az
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&16384 != 0 {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	aC = O
	aD = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aD
	if l < 0 {
		goto ac
	}
ad:
	aG = c
	goto f
aa:
	aB = O&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = aB
	aD = aA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC & -8193
	goto ad
y:
	m.StepsLeft = b
	return Q
A:
	cb = m.G1
	if cb == 2 {
		goto ae
	}
	A = z
af:
	ci = m.G1
	if ci == 2 {
		goto ag
	}
	S = 0
ah:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(S == aH) != 0 {
		goto ai
	}
	i = A
aj:
	cs = m.G1
	aJ = 0
	if base.B2i32(cs == aJ)&base.B2i32(aJ <= i+1073741824) != 0 {
		goto ak
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(S == 1) != 0 {
		goto al
	}
	aM = i
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = 1
	cH = m.G1
	if cH == aQ {
		ai = z
		aj = R
		ak = f
		al = w
		am = aQ
		goto b
	}
	U = T
	goto B
ae:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	A = ch
	goto af
h:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aO
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aP
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aN
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aP
	T = 0
	goto c
ag:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	S = co
	goto ah
ai:
	aI = 0
	m.StepsLeft = b - 1
	cq = Fn4045(m, A, aI)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aN = A
		aO = aI
		goto h
	}
	i = cq
	goto aj
ak:
	aK = 1
	T = i<<(uint(aK)%32) | aK
	goto c
al:
	m.StepsLeft = b - 1
	cu = Fn360(m, i)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cv = m.G1
	if cv == aL {
		aN = i
		aO = aL
		goto h
	}
	aM = cu
	goto am
an:
	T = aM
	goto c
C:
	m.StepsLeft = b
	return U
D:
	cK = *(*int32)(unsafe.Add(a, _consts[81]))
	W = base.B2i32(u != cK)
	goto E
F:
	if W != 0 {
		E = g
		ah = j
		o = f
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[99]))))
	if cM&8 != 0 {
		E = g
		ah = j
		o = f
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&8192 != 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	B = cN
ap:
	aR = 0
	aS = base.B2i32(B+1073741824 < aR)
	if aS == aR {
		goto aq
	}
	C = B
	Y = aS
	Z = X
	goto G
ao:
	B = int32(uint32(X)>>15) & 127
	goto ap
aq:
	aT = 1
	m.StepsLeft = b
	return B<<(uint(aT)%32) | aT
H:
	aa = 0
	cP = m.G1
	if cP == 2 {
		goto ar
	}
	n = C
	aU = aa
	aV = aa
as:
	cX = m.G1
	if cX == 2 {
		goto at
	}
	ac = aa
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	D = aU
	ad = aV
aw:
	c7 = m.G1
	aW = 0
	if base.B2i32(c7 == aW)|base.B2i32(ac == aW) != 0 {
		goto ax
	}
	d = D
ay:
	da = m.G1
	if da == 0 {
		goto az
	}
aA:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(ac == 1) != 0 {
		goto aB
	}
aC:
	de = m.G1
	if de == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dp = m.G1
	if dp == 1 {
		ai = C
		aj = Y
		ak = Z
		al = W
		am = 2
		goto b
	}
	ag = a5
	goto I
ar:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	n = cU
	aU = cW
	aV = cV
	goto as
j:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a4
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(af))) = n
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	a5 = 0
	goto i
at:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ac = c3
	goto au
av:
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	D = c6
	ad = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	c8 = Fn1440(m, D, ad, 10, 20)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		a3 = D
		a4 = 0
		goto j
	}
	d = c8
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = db&-253953 | 57344
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dd = m.G1
	if dd == aX {
		a3 = d
		a4 = aX
		goto j
	}
	goto aC
aD:
	aY = n >> 31
	aZ = aY ^ n - aY
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&16384 != 0 {
		goto aE
	}
	df = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aZ
	a1 = ae
	a2 = 1
aF:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a2
	if n < 0 {
		goto aG
	}
aH:
	a5 = d
	goto i
aE:
	a0 = ae&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	a1 = a0
	a2 = aZ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 & -8193
	goto aH
J:
	m.StepsLeft = b
	return ag
K:
	ds = *(*int32)(unsafe.Add(a, _consts[44]))
	if u != ds {
		p = o
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[99]))))
	if dt&16 != 0 {
		p = o
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a6&32768 == 0 {
		goto aI
	}
	du = *(*int32)(unsafe.Add(a, uint32(E+24)))
	a7 = du
aJ:
	a8 = 1
	a9 = a7<<(uint(a8)%32) | a8
	goto L
aI:
	a7 = int32(uint32(a6)>>16) & 15
	goto aJ
M:
	m.StepsLeft = b
	return p
}
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, as, at, au, av, aw, t, ax, ay, az, aA, f, g, U, V, aB int32
	var aC, aD, aE, aF, aG, aH, u, aI, W, j, d, aJ, k, X, i, Y int32
	var aK, aL, Z, l, aM, aN, aO, aP, aQ, n, aR, aS, aT, aU, aV, c int32
	var aa, ab, F, G, aW, aX, aY, aZ, a0, a1, a2, v, a3, ac, w, x int32
	var a4, ad, a5, ae, a6, a7, e, a8, y, H, z, A, a9, af, ag, B int32
	var C, ba, ah, bb, bc, ai, bd, aj, I, be, bf, ak, bg, al, am, J int32
	var K, bh, bi, bj, bk, an, h, bl, L, N, O, P, Q, bm, bn, bo int32
	var bp, bq, br, o, bs, bt, bu, bv, bw, bx, ao, p, by, bz, ap, bA int32
	var aq, bB, bC, bD, D, bE, bF, ar, bG, bH, q, r, bI, bJ, bK, R int32
	var S, T, bL, bM, bN, bO, bP, bQ, E, bR, bS, bT int32
	s = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	f = l0
	g = l1
	U = s
	V = s
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	u = s
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	j = U
	d = V
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	i = j
	Y = s
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
q:
	aL = m.G1
	Z = 0
	if base.B2i32(aL == Z)|base.B2i32(u == Z) != 0 {
		goto r
	}
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	ao = i
u:
	p = ao
f:
	by = m.G1
	if by == 0 {
		goto v
	}
	D = f
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
y:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
c:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	q = D
	r = p
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(u == 2) != 0 {
		goto B
	}
C:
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
	t = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+4))
	az = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = ax
	g = ay
	U = aA
	V = az
	goto i
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = T
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = S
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
	u = aH
	goto k
l:
	W = *(*int32)(unsafe.Add(a, uint32(f+12)))
	j = base.B2i32(W == 0)
	d = W
	goto m
n:
	if j != 0 {
		q = f
		r = j
		goto b
	}
	if d&3 != 0 {
		q = f
		r = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	X = k & 31
	if X == 27 {
		q = f
		r = k
		goto b
	}
	if k&2048 != 0 {
		q = f
		r = k
		goto b
	}
	i = k
	Y = base.B2i32(X != 5)
	goto o
p:
	if Y != 0 {
		p = i
		goto f
	}
	if i&49152 == 0 {
		p = i
		goto f
	}
	goto q
r:
	l = 0
	aM = m.G1
	if aM == 2 {
		goto E
	}
	c = d
	aa = l
	ab = l
	F = l
	G = l
F:
	aW = m.G1
	if aW == 2 {
		goto G
	}
	v = l
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	w = aa
	x = ab
J:
	a4 = m.G1
	if x != 0 {
		goto K
	}
	ad = 1
L:
	if ad == 0 {
		h = w
		goto a
	}
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(v == ae) != 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	y = w
	H = x
	z = F
	A = G
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	B = y
	C = H
R:
	ba = m.G1
	if C != 0 {
		goto S
	}
	ah = 1
T:
	if ah != 0 {
		goto U
	}
	I = B
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	al = I
	am = C
X:
	J = al
	K = am
Y:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(v == 2) != 0 {
		goto Z
	}
aa:
	bj = m.G1
	if bj == 0 {
		goto ab
	}
	an = J
ac:
	h = an
a:
	bl = m.G1
	if bl == 0 {
		goto ad
	}
g:
	bv = m.G1
	if bv == 1 {
		R = f
		S = i
		T = 0
		goto d
	}
	goto s
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aR
	aa = aV
	ab = aS
	F = aU
	G = aT
	goto F
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = O
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	goto g
G:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	v = a2
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ac
	x = base.B2i32(ac&1074321408 == 0)
	goto J
K:
	ad = a4
	goto L
M:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		L = w
		N = x
		O = F
		P = G
		Q = 0
		goto e
	}
	goto N
O:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		h = e
		goto a
	}
	if e&1073745920 == 0 {
		h = e
		goto a
	}
	if c == 0 {
		h = e
		goto a
	}
	if c&3 != 0 {
		h = e
		goto a
	}
	if e&31 == 27 {
		h = e
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = e
	H = 1
	z = base.B2i32(uint32(e&532676608) < 12582912)
	A = a8
	goto P
Q:
	if z != 0 {
		J = y
		K = H
		goto Y
	}
	af = 127
	ag = int32(uint32(y)>>22) & af
	B = ag
	C = base.B2i32(ag != af)
	goto R
S:
	ah = ba
	goto T
U:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(v == 1) != 0 {
		goto ae
	}
	aj = B
af:
	I = aj
	goto V
ae:
	m.StepsLeft = b - 1
	bc = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bd = m.G1
	if bd == ai {
		L = B
		N = C
		O = z
		P = A
		Q = ai
		goto e
	}
	aj = bc
	goto af
W:
	m.StepsLeft = b - 1
	bf = Fn611(m, I)
	a = m.M
	b = m.StepsLeft
	ak = bf + 12
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ak
	am = bg
	goto X
Z:
	m.StepsLeft = b - 1
	Fn3975(m, c, A, 0, K)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		L = J
		N = K
		O = z
		P = A
		Q = 2
		goto e
	}
	goto aa
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bk
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -3145729
	goto g
t:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = bx
	goto u
v:
	if p&1040384 != 0 {
		goto ag
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = bz
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aq = 8
	bB = *(*int32)(unsafe.Add(a, uint32(bA+aq)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+aq)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+bD<<2))) = g
	D = base.B2i32(g == 0)
	goto w
ag:
	ap = d + 8
	goto ah
x:
	if D != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn1499(m, d, g)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bG = m.G1
	if bG == ar {
		R = D
		S = p
		T = ar
		goto d
	}
	goto c
A:
	m.StepsLeft = b
	return g
B:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		R = q
		S = r
		T = 2
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, h, Q, b, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, aK, aL, aM, aN, aO, aP, aQ, y, aR int32
	var aS, i, aT, aU, R, S, aV, T, U, aW, j, z, aX, V, W, aY int32
	var aZ, g, A, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var bf, bg, X, bh, Y, bi, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, bj, bk, bl, bm, bn, bo, d, bp, bq, br int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	Q = l1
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
	u = e
	v = e
	w = e
	x = e
d:
	aK = m.G1
	if aK == 2 {
		goto e
	}
	y = e
f:
	aR = m.G1
	if aR == 0 {
		goto g
	}
	i = Q
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	j = h
	z = i
j:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(y == V) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	g = j
	A = z
a:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	B = A
	C = b
	D = l
	E = n
	F = o
	G = p
	H = q
	I = r
	J = s
	K = t
	L = u
	N = v
	O = w
	P = x
o:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(y == 1) != 0 {
		goto p
	}
	Y = g
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + -64
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = au
	Q = av
	b = aw
	k = ax
	l = aJ
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aD
	t = aE
	u = aF
	v = aG
	w = aH
	x = aI
	goto d
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ao
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ac
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - -64
	m.StepsLeft = f
	return 0
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	y = aQ
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	i = aS
	goto h
i:
	if i != 0 {
		g = h
		A = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	R = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(R+16)))
	T = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	U = base.B2i32(S == T)
	if S == T {
		g = h
		A = U
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[100]))
	j = aW
	z = U
	goto j
k:
	W = 0
	m.StepsLeft = f - 1
	Fn1016(m, j, 16805131, W)
	a = m.M
	f = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		Z = j
		aa = z
		ab = b
		ac = l
		ad = n
		ae = o
		af = p
		ag = q
		ah = r
		ai = s
		aj = t
		ak = u
		al = v
		am = w
		an = x
		ao = W
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+48)))
	be = *(*int32)(unsafe.Add(a, uint32(b+52)))
	B = a1
	C = be
	D = bd
	E = a2
	F = a3
	G = a4
	H = a5
	I = a6
	J = a7
	K = a8
	L = a9
	N = ba
	O = bb
	P = bc
	goto o
p:
	m.StepsLeft = f - 1
	bg = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, B, E, F, G, H, I, J, K, L, N, O, P, D, C)
	a = m.M
	f = m.StepsLeft
	X = 1
	bh = m.G1
	if bh == X {
		Z = g
		aa = B
		ab = C
		ac = D
		ad = E
		ae = F
		af = G
		ag = H
		ah = I
		ai = J
		aj = K
		ak = L
		al = N
		am = O
		an = P
		ao = X
		goto b
	}
	Y = bg
	goto q
r:
	m.StepsLeft = f
	return Y
}
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, as, at, au, av, aw, c, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, h, S, b, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, aO, aP, aQ, aR, aS, aT, aU int32
	var z, aV, aW, i, aX, aY, T, U, aZ, V, W, a0, j, A, a1, X int32
	var Y, a2, a3, g, B, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, bk, bl, Z, bm, aa, bn, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, bo, bp, bq, br, bs int32
	var bt, d, bu, bv, bw int32
	e = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	h = l0
	S = l1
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
	u = e
	v = e
	w = e
	x = e
	y = e
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	z = e
f:
	aV = m.G1
	if aV == 0 {
		goto g
	}
	i = S
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	j = h
	A = i
j:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(z == X) != 0 {
		goto k
	}
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	g = j
	B = A
a:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	C = B
	D = b
	E = l
	F = n
	G = o
	H = p
	I = q
	J = r
	K = s
	L = t
	N = u
	O = v
	P = w
	Q = x
	R = y
o:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	aa = g
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 68
	aw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = ax
	S = ay
	b = az
	k = aA
	l = aN
	n = aB
	o = aC
	p = aD
	q = aE
	r = aF
	s = aG
	t = aH
	u = aI
	v = aJ
	w = aK
	x = aL
	y = aM
	goto d
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ae
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 68
	m.StepsLeft = f
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	z = aU
	goto f
g:
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	i = aW
	goto h
i:
	if i != 0 {
		g = h
		B = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	V = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	W = base.B2i32(U == V)
	if U == V {
		g = h
		B = W
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[100]))
	j = a0
	A = W
	goto j
k:
	Y = 0
	m.StepsLeft = f - 1
	Fn1016(m, j, 16805131, Y)
	a = m.M
	f = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		ab = j
		ac = A
		ad = b
		ae = l
		af = n
		ag = o
		ah = p
		ai = q
		aj = r
		ak = s
		al = t
		am = u
		an = v
		ao = w
		ap = x
		aq = y
		ar = Y
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+32)))
	be = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+56)))
	C = a5
	D = bj
	E = bi
	F = a6
	G = a7
	H = a8
	I = a9
	J = ba
	K = bb
	L = bc
	N = bd
	O = be
	P = bf
	Q = bg
	R = bh
	goto o
p:
	m.StepsLeft = f - 1
	bl = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, C, F, G, H, I, J, K, L, N, O, P, Q, R, E, D)
	a = m.M
	f = m.StepsLeft
	Z = 1
	bm = m.G1
	if bm == Z {
		ab = g
		ac = C
		ad = D
		ae = E
		af = F
		ag = G
		ah = H
		ai = I
		aj = J
		ak = K
		al = L
		am = N
		an = O
		ao = P
		ap = Q
		aq = R
		ar = Z
		goto b
	}
	aa = bl
	goto q
r:
	m.StepsLeft = f
	return aa
}
func Fn5314(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, al, am, an, ao, ap, g, aq, ar, as, at, au, av, aw, ax, j int32
	var K, w, L, z, G, k, l, ay, az, aA, aB, aC, aD, aE, i, aF int32
	var N, O, H, n, aG, P, aH, aI, d, aJ, aK, x, aL, aM, aN, Q int32
	var aO, e, aP, aQ, A, aR, R, aS, aT, aU, aV, aW, S, aX, aY, B int32
	var T, aZ, a0, a1, a2, a3, a4, a5, U, a6, a7, I, a8, V, a9, ba int32
	var W, bb, bc, bd, be, bf, bg, bh, X, bi, bj, bk, Y, bl, c, bm int32
	var bn, C, bo, Z, aa, o, J, y, bp, bq, br, D, bs, bt, bu, bv int32
	var ab, E, ac, ad, ae, af, ag, ah, ai, aj, bw, bx, by, bz, bA, ak int32
	var F, bB, p, q, r, s, t, u, v, bC, bD, bE, bF, bG, bH, h int32
	var bI, bJ, bK int32
	_ = bt
	f = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	j = l0
	K = f
	w = f
	L = f
	z = f
	G = f
	k = f
	l = f
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	i = f
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	H = K
	n = L
i:
	aG = m.G1
	P = 0
	if base.B2i32(aG == P)|base.B2i32(i == P) != 0 {
		goto j
	}
	d = G
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = H
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	e = z
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	A = x
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	c = A
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	C = w
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	Z = C
	aa = l
y:
	o = Z
	J = k
	y = aa
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	D = J
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	ae = o
	af = D
	ag = y
F:
	ah = ae
	ai = af
	aj = ag
G:
	bw = m.G1
	if bw == 0 {
		goto H
	}
I:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 5) != 0 {
		goto J
	}
K:
	bz = m.G1
	if bz == 0 {
		goto L
	}
	ak = c
M:
	F = ak
b:
	bB = m.G1
	if bB == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aq
	K = ax
	w = ar
	L = as
	z = at
	G = au
	k = aw
	l = av
	goto e
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
	m.StepsLeft = b
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	i = aE
	goto g
h:
	N = m.G0
	O = N - 16
	m.G0 = O
	H = N
	n = O
	goto i
j:
	m.StepsLeft = b - 1
	aH = Fn1043(m, j, 17213976)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		p = H
		q = w
		r = z
		s = G
		t = k
		u = l
		v = 0
		goto a
	}
	d = aH
	goto k
l:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = aK
	goto m
n:
	if x != 0 {
		F = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	goto o
p:
	m.StepsLeft = b - 1
	aN = Fn1043(m, j, 17213976)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aO = m.G1
	if aO == Q {
		p = x
		q = w
		r = z
		s = d
		t = k
		u = l
		v = Q
		goto a
	}
	e = aN
	goto q
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	A = aQ
	goto s
t:
	R = 0
	aS = m.G1
	if aS == 2 {
		goto O
	}
	B = A
	T = R
P:
	aZ = m.G1
	if aZ == 2 {
		goto Q
	}
	U = R
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	I = T
T:
	a8 = m.G1
	V = 0
	if base.B2i32(a8 == V)|base.B2i32(U == V) != 0 {
		goto U
	}
	W = B
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		p = A
		q = w
		r = e
		s = d
		t = k
		u = l
		v = 2
		goto a
	}
	c = Y
	goto u
O:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	B = aX
	T = aY
	goto P
X:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	Y = 0
	goto c
Q:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	U = a5
	goto R
S:
	a7 = *(*int32)(unsafe.Add(a, _consts[81]))
	I = a7
	goto T
U:
	m.StepsLeft = b - 1
	a9 = Fn169(m, I, B)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto X
	}
	W = a9
	goto V
W:
	Y = W
	goto c
v:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	C = base.B2i32(bn <= 0)
	goto w
x:
	if C != 0 {
		ah = C
		ai = k
		aj = l
		goto G
	}
	Z = e + 12
	aa = 0
	goto y
A:
	m.StepsLeft = b - 1
	bq = Fn5315(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		p = c
		q = o
		r = e
		s = d
		t = J
		u = y
		v = 3
		goto a
	}
	D = bq
	goto B
C:
	m.StepsLeft = b - 1
	bt = Fn183(m, c, D)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = c
		q = o
		r = e
		s = d
		t = D
		u = y
		v = 4
		goto a
	}
	goto D
E:
	ab = o + 12
	E = y + 1
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = base.B2i32(E < ac)
	if E < ac {
		o = ab
		J = ad
		y = E
		goto z
	}
	ae = ab
	af = ad
	ag = E
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	if c == 0 {
		F = c
		goto b
	}
	if c&3 != 0 {
		F = c
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1499(m, j, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = c
		q = ah
		r = e
		s = d
		t = ai
		u = aj
		v = 5
		goto a
	}
	goto K
L:
	bA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ak = bA
	goto M
N:
	m.G0 = n + 16
	m.StepsLeft = b
	return F
}
func Fn5316(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var h, Z, G, ao, aa, H, I, J, K, bc, bd, be, bf, bg, bh, bi int32
	var l, bj, bk, ab, p, bl, ap, bm, bn, f, bo, bp, L, bq, aq, br int32
	var bs, bt, bu, bv, ar, bw, bx, N, as, by, bz, bA, bB, bC, bD, bE int32
	var at, bF, bG, ac, bH, au, bI, bJ, av, bK, bL, bM, bN, bO, bP, bQ int32
	var aw, bR, bS, bT, ax, ay, bU, n, bV, bW, ad, bX, ae, az, aA, aB int32
	var aC, aD, aE, q, aF, af, o, r, bY, bZ, O, b0, ag, b1, b2, b3 int32
	var b4, b5, P, b6, b7, b8, b9, k, c, i, aG, ca, cb, cc, cd, ce int32
	var cf, cg, s, ch, aH, aI, t, ci, ah, u, cj, aJ, aK, ck, cl, v int32
	var cm, cn, w, x, co, aL, cp, aM, cq, Q, cr, R, cs, aN, ct, cu int32
	var ai, cv, aO, aP, aj, aQ, cw, aR, aS, aT, aU, cx, cy, ak, cz, cA int32
	var cB, S, T, U, V, W, cC, cD, cE, cF, cG, cH, X, cI, cJ, cK int32
	var al, cL, j, cM, aV, cN, cO, Y, am, cP, aW, cQ, cR, cS, cT, cU int32
	var cV, an, aX, cW, cX, y, z, A, B, C, D, E, F, cY, cZ, c0 int32
	var c1, c2, c3, g, c4, c5, c6 int32
	_ = cT
	d = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	h = l0
	Z = d
	G = d
	ao = d
	aa = d
	H = d
	I = d
	J = d
	K = d
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	l = d
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	p = ao
l:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(l == ap) != 0 {
		goto m
	}
	f = aa
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	L = Z
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	n = I
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ad = L
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	aB = ad
	aC = G
	aD = H
	aE = J
	q = K
v:
	aF = aB
	af = aC
	o = aD
	r = aE
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = m.G1
	if bY == 0 {
		goto x
	}
	O = aF
y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	j = af
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	am = O
C:
	cP = m.G1
	aW = 0
	if q&base.B2i32(cP == aW) == aW {
		goto D
	}
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
d:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a3
	Z = a4
	G = bb
	ao = a5
	aa = a6
	H = a7
	I = a8
	J = a9
	K = ba
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 36
	m.StepsLeft = b
	return 0
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	l = bi
	goto j
k:
	bk = m.G0
	ab = bk - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = h
	p = ab
	goto l
m:
	m.StepsLeft = b - 1
	bm = Fn1043(m, h, 17213976)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		y = Z
		z = G
		A = aa
		B = H
		C = I
		D = J
		E = K
		F = 0
		goto a
	}
	f = bm
	goto n
o:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	L = bp
	goto p
q:
	aq = 0
	br = m.G1
	if br == 2 {
		goto J
	}
	N = L
	as = aq
K:
	by = m.G1
	if by == 2 {
		goto L
	}
	at = aq
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	ac = as
O:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(at == au) != 0 {
		goto P
	}
	av = N
Q:
	bK = m.G1
	if bK == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = 1
	bU = m.G1
	if bU == ay {
		y = L
		z = G
		A = f
		B = H
		C = I
		D = J
		E = K
		F = ay
		goto a
	}
	n = ax
	goto r
J:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	bx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	N = bw
	as = bx
	goto K
S:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ax = 0
	goto e
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	at = bE
	goto M
N:
	bG = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = bG
	goto O
P:
	m.StepsLeft = b - 1
	bI = Fn169(m, ac, N)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto S
	}
	av = bI
	goto Q
R:
	ax = av
	goto e
s:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = base.B2i32(bW <= 0)
	goto t
u:
	if ad != 0 {
		goto d
	}
	ae = 0
	az = base.B2i32(h == ae)
	aA = base.B2i32(h&3 != ae)
	aB = az
	aC = aA
	aD = f + 12
	aE = ae
	q = az | aA
	goto v
x:
	bZ = *(*int32)(unsafe.Add(a, _consts[101]))
	O = bZ
	goto y
z:
	ag = 0
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	k = O
	c = 8
	i = 17213940
	aG = ag
U:
	ca = m.G1
	if ca == 2 {
		goto V
	}
	s = ag
W:
	ch = m.G1
	if ch == 0 {
		goto X
	}
	aI = ag
	t = aG
Y:
	ci = m.G1
	if ci == 0 {
		goto Z
	}
	u = t
aa:
	cj = m.G1
	aJ = 0
	if base.B2i32(cj == aJ)|base.B2i32(s == aJ) != 0 {
		goto ab
	}
	v = i
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	w = v
	x = u
f:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(s == 1) != 0 {
		goto ae
	}
	Q = w
af:
	cr = m.G1
	if cr != 0 {
		goto ag
	}
	R = Q + 16
ah:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 2) != 0 {
		goto ai
	}
	ai = c
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
al:
	aO = R
	aP = ai
	aj = Q
	aQ = x
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	aR = aO
	aS = aP
	aT = aj
	aU = aQ
ao:
	cx = m.G1
	if cx == 0 {
		goto ap
	}
	ak = aR
aq:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(s == 3) != 0 {
		goto ar
	}
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cL = m.G1
	if cL == 1 {
		y = O
		z = af
		A = f
		B = o
		C = n
		D = r
		E = q
		F = 2
		goto a
	}
	j = al
	goto A
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	k = b6
	c = b7
	i = b8
	aG = b9
	goto U
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = W
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	al = 0
	goto c
V:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	s = cg
	goto W
X:
	aH = *(*int32)(unsafe.Add(a, uint32(i+32)))
	aI = base.B2i32(aH&2 == 0)
	t = aH
	goto Y
Z:
	if aI != 0 {
		w = i
		x = t
		goto f
	}
	if t&1 == 0 {
		aR = k
		aS = c
		aT = i
		aU = t
		goto ao
	}
	ah = c + 16
	if 320 < uint32(ah) {
		w = i
		x = ah
		goto f
	}
	u = ah
	goto aa
ab:
	aK = 0
	m.StepsLeft = b - 1
	ck = Fn1446(m, k, 2, aK, i, u)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		S = k
		T = c
		U = i
		V = u
		W = aK
		goto b
	}
	v = ck
	goto ac
ad:
	cn = base.B2i32(c == 0)
	if c == 0 {
		aO = cn
		aP = c
		aj = v
		aQ = u
		goto am
	}
	base.MemoryFill(m, v+16, int32(0), c)
	al = v
	goto c
ae:
	aL = 0
	m.StepsLeft = b - 1
	cp = Fn1446(m, k, aL, aL, w, 20)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cq = m.G1
	if cq == aM {
		S = k
		T = c
		U = w
		V = x
		W = aM
		goto b
	}
	Q = cp
	goto af
ag:
	R = k
	goto ah
ai:
	aN = 1
	m.StepsLeft = b - 1
	ct = Fn1441(m, aN, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aN {
		S = R
		T = c
		U = Q
		V = x
		W = 2
		goto b
	}
	ai = ct
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	goto al
an:
	al = aj
	goto c
ap:
	cy = *(*int32)(unsafe.Add(a, _consts[35]))
	ak = cy
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, ak, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		S = ak
		T = aS
		U = aT
		V = aU
		W = 3
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aV = j + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j+12))))
	if cN&2 == 0 {
		goto au
	}
	Y = aV
av:
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = h
	am = Y
	goto C
au:
	cO = *(*int32)(unsafe.Add(a, uint32(aV)))
	Y = cO
	goto av
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 3) != 0 {
		goto aw
	}
ax:
	goto E
aw:
	m.StepsLeft = b - 1
	Fn1499(m, j, h)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		y = am
		z = j
		A = f
		B = o
		C = n
		D = r
		E = q
		F = 3
		goto a
	}
	goto ax
F:
	m.StepsLeft = b - 1
	cT = Fn183(m, n, j)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		y = am
		z = j
		A = f
		B = o
		C = n
		D = r
		E = q
		F = 4
		goto a
	}
	goto G
H:
	an = r + 1
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = base.B2i32(an < aX)
	if an < aX {
		aF = cW
		af = j
		o = o + 12
		r = an
		goto w
	}
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	m.G0 = p + 16
	m.StepsLeft = b
	return n
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aE, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, e, f int32
	var z, k, A, X, Y, aQ, aR, aS, aT, aU, aV, aW, p, aX, Z, aa int32
	var B, h, aY, ab, ac, aZ, a0, C, l, a1, q, d, a2, D, c, a3 int32
	var a4, a5, ad, ae, af, a6, ag, E, ah, r, s, a7, F, j, ai, a8 int32
	var G, aj, ak, al, am, an, a9, ao, ba, bb, ap, bc, bd, be, t, bf int32
	var aq, bg, bh, bi, bj, bk, u, bl, bm, bn, bo, H, I, n, ar, bp int32
	var bq, br, bs, bt, bu, bv, as, bw, bx, J, K, by, at, bz, bA, au int32
	var bB, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK, av, aw, bL, ax, bM int32
	var ay, az, bN, bO, L, N, bP, aA, bQ, bR, bS, bT, bU, w, bV, bW int32
	var bX, bY, O, P, x, aB, bZ, b0, b1, b2, b3, b4, b5, aC, b6, b7 int32
	var Q, R, b8, aD, b9, ca, cb, cc, cd, ce, cf, cg, ch, y, ci, cj int32
	var ck, cl, cm, S, T, U, V, W, cn, co, cp, cq, cr, cs, i, ct int32
	var cu, cv int32
	var cw int64
	_ = b9
	o = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	e = l0
	f = l1
	z = l2
	k = l3
	A = o
	X = o
	Y = o
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	p = o
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	B = X
	h = Y
l:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(p == ab) != 0 {
		goto m
	}
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	q = A
	d = B
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	t = e
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	ax = t
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	ay = ax
	az = q
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	L = ay
	N = f
x:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aJ
	f = aP
	z = aK
	k = aL
	A = aM
	X = aN
	Y = aO
	goto h
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = W
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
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
	p = aW
	goto j
k:
	Z = m.G0
	aa = Z - 32
	m.G0 = aa
	B = Z
	h = aa
	goto l
m:
	ac = 0
	m.StepsLeft = b - 1
	Fn5684(m, e, k, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		S = e
		T = f
		U = A
		V = B
		W = ac
		goto b
	}
	goto n
o:
	C = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = b - 1
	l = Fn6052(m, C)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	if a1&3 == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	base.MemoryFill(m, l, int32(0), C)
c:
	q = base.B2i32(l == 0)
	d = l
	goto p
q:
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 52
		be = *(*int32)(unsafe.Add(a, _consts[57]))
		t = be
		goto r
	}
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	c = Fn6052(m, D)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if a3&3 == 0 {
		goto d
	}
	if D == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), D)
d:
	if c == 0 {
		ay = e
		az = c
		goto v
	}
	a4 = 140
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e+180)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	af = f + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if uint32(ae) < uint32(ag) {
		goto B
	}
C:
	E = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	r = ah + 1
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if uint32(r) < uint32(s) {
		goto D
	}
	if s != 0 {
		goto E
	}
	F = 4
F:
	if uint32(F) < uint32(s) {
		goto a
	}
	j = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(r) {
		goto H
	}
	ai = c + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	G = Fn6055(m, a8, j<<2)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = j
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = aj
	al = G
	am = aj + 1
I:
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(al+ak<<2))) = f
a:
	an = f + 2
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = 1
	ba = a9 | ao
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = bb + ao
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 65603
	bc = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	cw = *(*int64)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cw
	m.G0 = h + 32
	m.StepsLeft = b
	return d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	goto C
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ak = ah
	al = a7
	am = r
	goto I
E:
	F = s << 1
	goto F
H:
	if 0 <= j {
		j = j << 1
		goto G
	}
	goto a
s:
	aq = 0
	bg = m.G1
	if bg == 2 {
		goto J
	}
	H = t
	I = 16925499
	n = h
	ar = aq
K:
	bp = m.G1
	if bp == 2 {
		goto L
	}
	as = aq
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	K = ar
O:
	by = m.G1
	at = 0
	if base.B2i32(by == at)|base.B2i32(as == at) != 0 {
		goto P
	}
	au = n
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	bL = m.G1
	if bL == aw {
		S = t
		T = f
		U = q
		V = d
		W = aw
		goto b
	}
	ax = av
	goto t
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = bl
	I = bm
	n = bn
	ar = bo
	goto K
S:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	av = 0
	goto e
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
	bx = m.G0
	J = bx - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
	K = J
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn5876(m, H, I, n)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto S
	}
	au = bz
	goto Q
R:
	m.G0 = K + 16
	av = au
	goto e
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 28
	bO = *(*int32)(unsafe.Add(a, _consts[57]))
	L = bO
	N = h + 16
	goto x
y:
	aA = 0
	bQ = m.G1
	if bQ == 2 {
		goto T
	}
	O = L
	P = 16925499
	x = N
	aB = aA
U:
	bZ = m.G1
	if bZ == 2 {
		goto V
	}
	aC = aA
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	R = aB
Y:
	b8 = m.G1
	aD = 0
	if base.B2i32(b8 == aD)|base.B2i32(aC == aD) != 0 {
		goto Z
	}
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		S = L
		T = N
		U = az
		V = d
		W = 2
		goto b
	}
	goto z
T:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = bV
	P = bW
	x = bX
	aB = bY
	goto U
ac:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	goto f
V:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aC = b5
	goto W
X:
	b7 = m.G0
	Q = b7 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	R = Q
	goto Y
Z:
	m.StepsLeft = b - 1
	b9 = Fn5876(m, O, P, x)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = R + 16
	goto f
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aE, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, e, f int32
	var z, k, A, X, Y, aQ, aR, aS, aT, aU, aV, aW, p, aX, Z, aa int32
	var B, h, aY, ab, ac, aZ, a0, C, l, a1, q, d, a2, D, c, a3 int32
	var a4, a5, ad, ae, af, a6, ag, E, ah, r, s, a7, F, j, ai, a8 int32
	var G, aj, ak, al, am, an, a9, ao, ba, bb, ap, bc, bd, be, t, bf int32
	var aq, bg, bh, bi, bj, bk, u, bl, bm, bn, bo, H, I, n, ar, bp int32
	var bq, br, bs, bt, bu, bv, as, bw, bx, J, K, by, at, bz, bA, au int32
	var bB, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK, av, aw, bL, ax, bM int32
	var ay, az, bN, bO, L, N, bP, aA, bQ, bR, bS, bT, bU, w, bV, bW int32
	var bX, bY, O, P, x, aB, bZ, b0, b1, b2, b3, b4, b5, aC, b6, b7 int32
	var Q, R, b8, aD, b9, ca, cb, cc, cd, ce, cf, cg, ch, y, ci, cj int32
	var ck, cl, cm, S, T, U, V, W, cn, co, cp, cq, cr, cs, i, ct int32
	var cu, cv int32
	var cw int64
	_ = b9
	o = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	e = l0
	f = l1
	z = l2
	k = l3
	A = o
	X = o
	Y = o
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	p = o
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	B = X
	h = Y
l:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(p == ab) != 0 {
		goto m
	}
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	q = A
	d = B
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	t = e
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	ax = t
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	ay = ax
	az = q
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	L = ay
	N = f
x:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aJ
	f = aP
	z = aK
	k = aL
	A = aM
	X = aN
	Y = aO
	goto h
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = W
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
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
	p = aW
	goto j
k:
	Z = m.G0
	aa = Z - 32
	m.G0 = aa
	B = Z
	h = aa
	goto l
m:
	ac = 0
	m.StepsLeft = b - 1
	Fn5684(m, e, k, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		S = e
		T = f
		U = A
		V = B
		W = ac
		goto b
	}
	goto n
o:
	C = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = b - 1
	l = Fn6052(m, C)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	if a1&3 == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	base.MemoryFill(m, l, int32(0), C)
c:
	q = base.B2i32(l == 0)
	d = l
	goto p
q:
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 52
		be = *(*int32)(unsafe.Add(a, _consts[57]))
		t = be
		goto r
	}
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	c = Fn6052(m, D)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if a3&3 == 0 {
		goto d
	}
	if D == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), D)
d:
	if c == 0 {
		ay = e
		az = c
		goto v
	}
	a4 = 140
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e+180)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	af = f + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if uint32(ae) < uint32(ag) {
		goto B
	}
C:
	E = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	r = ah + 1
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if uint32(r) < uint32(s) {
		goto D
	}
	if s != 0 {
		goto E
	}
	F = 4
F:
	if uint32(F) < uint32(s) {
		goto a
	}
	j = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(r) {
		goto H
	}
	ai = c + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	G = Fn6055(m, a8, j<<2)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = j
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = aj
	al = G
	am = aj + 1
I:
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(al+ak<<2))) = f
a:
	an = f + 2
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = 1
	ba = a9 | ao
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = bb + ao
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 65682
	bc = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	cw = *(*int64)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cw
	m.G0 = h + 32
	m.StepsLeft = b
	return d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	goto C
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ak = ah
	al = a7
	am = r
	goto I
E:
	F = s << 1
	goto F
H:
	if 0 <= j {
		j = j << 1
		goto G
	}
	goto a
s:
	aq = 0
	bg = m.G1
	if bg == 2 {
		goto J
	}
	H = t
	I = 16925499
	n = h
	ar = aq
K:
	bp = m.G1
	if bp == 2 {
		goto L
	}
	as = aq
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	K = ar
O:
	by = m.G1
	at = 0
	if base.B2i32(by == at)|base.B2i32(as == at) != 0 {
		goto P
	}
	au = n
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	bL = m.G1
	if bL == aw {
		S = t
		T = f
		U = q
		V = d
		W = aw
		goto b
	}
	ax = av
	goto t
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = bl
	I = bm
	n = bn
	ar = bo
	goto K
S:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	av = 0
	goto e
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
	bx = m.G0
	J = bx - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
	K = J
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn5876(m, H, I, n)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto S
	}
	au = bz
	goto Q
R:
	m.G0 = K + 16
	av = au
	goto e
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 28
	bO = *(*int32)(unsafe.Add(a, _consts[57]))
	L = bO
	N = h + 16
	goto x
y:
	aA = 0
	bQ = m.G1
	if bQ == 2 {
		goto T
	}
	O = L
	P = 16925499
	x = N
	aB = aA
U:
	bZ = m.G1
	if bZ == 2 {
		goto V
	}
	aC = aA
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	R = aB
Y:
	b8 = m.G1
	aD = 0
	if base.B2i32(b8 == aD)|base.B2i32(aC == aD) != 0 {
		goto Z
	}
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		S = L
		T = N
		U = az
		V = d
		W = 2
		goto b
	}
	goto z
T:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = bV
	P = bW
	x = bX
	aB = bY
	goto U
ac:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	goto f
V:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aC = b5
	goto W
X:
	b7 = m.G0
	Q = b7 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	R = Q
	goto Y
Z:
	m.StepsLeft = b - 1
	b9 = Fn5876(m, O, P, x)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = R + 16
	goto f
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, h, i int32
	var j, e, P, D, Q, aR, aS, aT, aU, aV, aW, aX, E, aY, aZ, R int32
	var F, l, a0, c, n, S, a1, a2, T, U, V, W, X, Y, a3, a4 int32
	var Z, aa, ab, G, a5, ac, a6, ad, H, ae, a7, q, r, s, t, a8 int32
	var af, a9, ag, ah, ai, o, k, aj, p, ba, bb, I, u, bc, ak, bd int32
	var be, al, v, am, an, ao, ap, aq, w, x, y, z, bf, ar, as, at int32
	var au, bg, bh, J, bi, av, bj, bk, bl, bm, bn, A, bo, bp, bq, br int32
	var K, L, B, aw, bs, bt, bu, bv, bw, bx, by, ax, bz, bA, N, O int32
	var bB, ay, bC, bD, bE, bF, bG, bH, bI, bJ, bK, C, bL, bM, bN, az int32
	var bO, bP, aA, aB, aC, aD, aE, bQ, bR, bS, bT, bU, bV, f, bW, bX int32
	var bY int32
	_ = bC
	g = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	h = l0
	i = l1
	j = l2
	e = l3
	P = g
	D = g
	Q = g
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	E = g
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	c = P
	n = Q
	S = g
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	q = h
	r = i
	s = e
	t = D
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	ah = q
	ai = s
	o = t
n:
	k = ah
	aj = r
	p = ai
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = m.G1
	if ba == 0 {
		goto p
	}
	u = aj
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(E == ak) != 0 {
		goto r
	}
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	ao = k
	ap = u
	aq = p
u:
	w = ao
	x = ap
	y = aq
	z = o
a:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	ar = w
	as = x
	at = y
	au = z
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	J = ar
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(E == 1) != 0 {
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
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aK
	i = aQ
	j = aL
	e = aM
	P = aN
	D = aO
	Q = aP
	goto f
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aE
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 28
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
	E = aX
	goto h
i:
	aZ = m.G0
	R = aZ - 16
	m.G0 = R
	F = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(44)))
	m.StepsLeft = b - 1
	l = Fn6052(m, F)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	if a0&3 == 0 {
		goto b
	}
	if F == 0 {
		goto b
	}
	base.MemoryFill(m, l, int32(0), F)
b:
	c = l
	n = R
	S = base.B2i32(l == 0)
	goto j
k:
	if S != 0 {
		ar = h
		as = i
		at = e
		au = D
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	T = 1
	U = a2 + T
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+381))))
	if V == T {
		goto C
	}
	W = 2
D:
	X = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Y = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a3 != 164 {
		goto E
	}
	Z = Y
	aa = g
F:
	if V == 255 {
		goto G
	}
	ab = W
H:
	G = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 != 164 {
		goto I
	}
	ad = e
	H = Y
	ae = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ab)
	a7 = 85
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a7)
	q = base.B2i32(j == 0)
	r = G
	s = ad
	t = H
	goto l
C:
	W = 6
	goto D
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Z = X
	aa = a4
	goto F
G:
	ab = 10
	goto H
I:
	ac = e + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ac
	H = a6
	ae = G
	goto J
m:
	if q != 0 {
		w = q
		x = r
		y = s
		z = t
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = base.B2i32(af == 0)
	if af == 0 {
		w = a9
		x = r
		y = s
		z = t
		goto a
	}
	ag = 0
	ah = ag
	ai = ag
	o = j + 8
	goto n
p:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(bb+k)))
	if I == 0 {
		w = k
		x = I
		y = p
		z = o
		goto a
	}
	u = I
	goto q
r:
	m.StepsLeft = b - 1
	Fn5697(m, c, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		aA = k
		aB = u
		aC = p
		aD = o
		aE = 0
		goto c
	}
	goto s
t:
	al = k + 4
	v = p + 1
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = base.B2i32(uint32(v) < uint32(am))
	if uint32(v) < uint32(am) {
		k = al
		aj = an
		p = v
		goto o
	}
	ao = al
	ap = an
	aq = v
	goto u
v:
	m.G0 = n + 16
	m.StepsLeft = b
	return c
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = 44
	bh = *(*int32)(unsafe.Add(a, _consts[57]))
	J = bh
	goto y
z:
	av = 0
	bj = m.G1
	if bj == 2 {
		goto K
	}
	K = J
	L = 16925499
	B = n
	aw = av
L:
	bs = m.G1
	if bs == 2 {
		goto M
	}
	ax = av
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	O = aw
P:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(ax == ay) != 0 {
		goto Q
	}
R:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = 1
	bO = m.G1
	if bO == az {
		aA = J
		aB = as
		aC = at
		aD = au
		aE = az
		goto c
	}
	goto A
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	K = bo
	L = bp
	B = bq
	aw = br
	goto L
T:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = K
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	goto d
M:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = by
	goto N
O:
	bA = m.G0
	N = bA - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = B
	O = N
	goto P
Q:
	m.StepsLeft = b - 1
	bC = Fn5876(m, K, L, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto T
	}
	goto R
S:
	m.G0 = O + 16
	goto d
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, f, g, c int32
	var N, O, w, aE, aF, aG, aH, aI, aJ, aK, x, aL, aM, P, y, j int32
	var aN, Q, b, k, aO, aP, R, n, z, S, A, aQ, T, U, aR, aS int32
	var V, aT, aU, l, W, aV, X, B, aW, Y, Z, o, p, q, r, aX int32
	var aa, aY, aZ, a0, a1, a2, C, a3, a4, a5, s, D, E, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, ab, ac, be, bf, ad, bg, bh, bi, bj, bk, bl int32
	var bm, F, bn, bo, bp, ae, bq, G, br, af, ag, ah, ai, bs, bt, H int32
	var bu, aj, bv, bw, bx, by, bz, t, bA, bB, bC, bD, I, J, u, ak int32
	var bE, bF, bG, bH, bI, bJ, bK, al, bL, bM, K, L, bN, am, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, v, bX, bY, bZ, an, b0, b1, ao, ap int32
	var aq, ar, as, b2, b3, b4, b5, b6, b7, h, b8, b9, ca int32
	var cb, cc int64
	_, _ = aW, bO
	i = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	f = l0
	g = l1
	c = l2
	N = i
	O = i
	w = i
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	x = i
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	Q = i
	b = N
	k = O
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	o = f
	p = g
	q = c
	r = w
m:
	aX = m.G1
	aa = 0
	if base.B2i32(aX == aa)|base.B2i32(x == aa) != 0 {
		goto n
	}
	G = o
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = G
	ag = p
	ah = q
	ai = r
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	H = af
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ay
	g = az
	c = aA
	N = aB
	O = aD
	w = aC
	goto g
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = as
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	m.StepsLeft = d
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	x = aK
	goto i
j:
	aM = m.G0
	P = aM - 16
	m.G0 = P
	y = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = d - 1
	j = Fn6052(m, y)
	a = m.M
	d = m.StepsLeft
	if j == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if aN&3 == 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	base.MemoryFill(m, j, int32(0), y)
b:
	Q = base.B2i32(j == 0)
	b = j
	k = P
	goto k
l:
	if Q != 0 {
		af = f
		ag = g
		ah = c
		ai = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2097171
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z != 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aR != 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if V != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = aU
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	cb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = cb
	*(*int32)(unsafe.Add(a, uint32(b+60))) = z
	W = 8
	aV = *(*int32)(unsafe.Add(a, uint32(c+W)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	cc = *(*int64)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = cc
	X = *(*int32)(unsafe.Add(a, uint32(g+W)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = base.B2i32(B == 164)
	if B == 164 {
		goto z
	}
	Y = X
A:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = Y
	if B == 164 {
		goto B
	}
	Z = n
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Z
	o = f + 316
	p = b + 28
	q = X - n
	r = n
	goto m
w:
	S = 12
	A = *(*int32)(unsafe.Add(a, uint32(z+S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+S)))
	if aQ == 0 {
		l = A
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(A) < uint32(T) {
		goto D
	}
	U = A
E:
	l = U
	goto a
D:
	U = T
	goto E
x:
	aS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = aS
	goto a
y:
	aT = *(*int32)(unsafe.Add(a, uint32(V+12)))
	l = aT
	goto a
z:
	Y = 0
	goto A
B:
	Z = 0
	goto C
n:
	aY = m.G1
	if aY == 2 {
		goto F
	}
	s = o
	D = r
	E = q
G:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto H
	}
	ab = 0
I:
	if base.B2i32(a6 == 0)|base.B2i32(ab == 0) != 0 {
		goto J
	}
	ad = s
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G1
	if bq == 1 {
		ao = o
		ap = p
		aq = q
		ar = r
		as = 0
		goto c
	}
	G = ae
	goto o
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	s = a3
	D = a4
	E = a5
	goto G
M:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	ae = 0
	goto d
H:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ab = bd
	goto I
J:
	ac = 0
	m.StepsLeft = d - 1
	be = Fn5569(m, s, D, E, ac)
	a = m.M
	d = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto M
	}
	ad = be
	goto K
L:
	ae = ad
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	m.G0 = k + 16
	m.StepsLeft = d
	return b
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = 64
	bt = *(*int32)(unsafe.Add(a, _consts[57]))
	H = bt
	goto s
t:
	aj = 0
	bv = m.G1
	if bv == 2 {
		goto N
	}
	I = H
	J = 16925499
	u = k
	ak = aj
O:
	bE = m.G1
	if bE == 2 {
		goto P
	}
	al = aj
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	L = ak
S:
	bN = m.G1
	am = 0
	if base.B2i32(bN == am)|base.B2i32(al == am) != 0 {
		goto T
	}
U:
	bQ = m.G1
	if bQ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b0 = m.G1
	if b0 == an {
		ao = H
		ap = ag
		aq = ah
		ar = ai
		as = an
		goto c
	}
	goto u
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	I = bA
	J = bB
	u = bC
	ak = bD
	goto O
W:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	goto e
P:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	al = bK
	goto Q
R:
	bM = m.G0
	K = bM - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = u
	L = K
	goto S
T:
	m.StepsLeft = d - 1
	bO = Fn5876(m, I, J, u)
	a = m.M
	d = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto W
	}
	goto U
V:
	m.G0 = L + 16
	goto e
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, c, l, H, n, o, p, q, I, r, s, t, u, v, J, w int32
	var x, K, y, L, z, A, B, N, C, O, e, D, P, i int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, E int64
	var j, b, k, F, af, ag, f, g, h, ah, ai, aj, ak int64
	var al float64
	G = m.G0
	c = G - 16
	m.G0 = c
	switch l1 - 9 {
	case 0:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
	case 1:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		Q = int64(*(*int32)(unsafe.Add(a, uint32(n))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 2:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 3:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
		U = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*int32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 5:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 6:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		V = int64(*(*int16)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 7:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 8:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		X = int64(*(*int8)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 9:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Y = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 10:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		w = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 8
		Z = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 11:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 12:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ab = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 13:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ac = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 14:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ad = int64(*(*int32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 15:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 16:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		al = *(*float64)(unsafe.Add(a, uint32(C)))
		E = 0
		O = m.G0
		e = O - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(al)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if k != E {
			if k != 2047 {
				f = k + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				F = 0
				f = F
				g = E
				h = F
			} else {
				D = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn6068(m, e, b, 0, D+49)
				a = m.M
				d = m.StepsLeft
				af = *(*int64)(unsafe.Add(a, uint32(e)+8))
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				f = base.I64_extend_i32_u(15372 - D)
				g = af ^ 281474976710656
				h = ag
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&int64(-9223372036854775807-1) | f<<48 | g
		m.G0 = e + 16
		ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 17:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (P + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		aj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn5956(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	a := m.M
	var o, b, d, p, N, q, O, r, s, P, t, Q, u, v, R, w int32
	var x, S, y, T, z, U, A, e, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, B, j, C, n, c, ah, k, D, f, l, ai, E int32
	var h, aj, F, ak, G, al, H, am, I, an, J, ao, K, ap, g, aq int32
	var ar, as, at, au, av, aw, ax, L int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	b = 2
	d = 60
	p = int32(uint32(o)>>(uint(b)%32)) & d
	N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	O = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(b)%32))&d)+uint32(_consts[103])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	s = int32(uint32(r)>>(uint(b)%32)) & d
	P = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(b)%32))&d)+uint32(_consts[105])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	v = int32(uint32(u)>>(uint(b)%32)) & d
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = int32(uint32(w)>>(uint(b)%32)) & d
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(b)%32))&d)+uint32(_consts[108])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	U = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(b)%32))&d)+uint32(_consts[109])))
	A = N | (O | (P | (Q | (R | (S | T))))) | U
	e = 15
	V = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(b)%32))+uint32(_consts[110])))
	W = *(*int32)(unsafe.Add(a, uint32(o&e<<(uint(b)%32))+uint32(_consts[111])))
	X = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	Y = *(*int32)(unsafe.Add(a, uint32(q&e<<(uint(b)%32))+uint32(_consts[113])))
	Z = *(*int32)(unsafe.Add(a, uint32(r&e<<(uint(b)%32))+uint32(_consts[114])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	ab = *(*int32)(unsafe.Add(a, uint32(t&e<<(uint(b)%32))+uint32(_consts[116])))
	ac = *(*int32)(unsafe.Add(a, uint32(u&e<<(uint(b)%32))+uint32(_consts[117])))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	ae = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(b)%32))+uint32(_consts[119])))
	af = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	ag = *(*int32)(unsafe.Add(a, uint32(w&e<<(uint(b)%32))+uint32(_consts[121])))
	B = V | (W | (X | (Y | (Z | (aa | (ab | (ac | (ad | (ae | (af | ag))))))))))
	j = l1
	C = 0
	n = -16
	for {
		i--
		if i < 0 {
			i = base.StepsOut(m, i)
		}
		c = 28
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))))
		k = C + ah
		D = c - k
		f = int32(int64(int32(uint32(B)>>(uint(D)%32))) | int64(B<<(uint(k)%32)))
		l = 2
		ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(l)%32))&c)+uint32(_consts[123])))
		E = 5
		h = 60
		aj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(E)%32))&h)+uint32(_consts[124])))
		F = 9
		ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(F)%32))&c)+uint32(_consts[125])))
		G = 12
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(G)%32))&h)+uint32(_consts[126])))
		H = 16
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(H)%32))&c)+uint32(_consts[127])))
		I = 23
		an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(I)%32))&c)+uint32(_consts[128])))
		J = 19
		ao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(J)%32))&h)+uint32(_consts[129])))
		K = 15
		ap = *(*int32)(unsafe.Add(a, uint32(f&K<<(uint(l)%32))+uint32(_consts[130])))
		*(*int32)(unsafe.Add(a, uint32(j - -64))) = ai | (aj | (ak | (al | (am | (an | ao))))) | ap
		g = int32(int64(A<<(uint(k)%32)) | int64(int32(uint32(A)>>(uint(D)%32))))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(l)%32))&c)+uint32(_consts[131])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(E)%32))&h)+uint32(_consts[132])))
		as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(F)%32))&c)+uint32(_consts[133])))
		at = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(G)%32))&h)+uint32(_consts[134])))
		au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(H)%32))&c)+uint32(_consts[135])))
		av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(I)%32))&c)+uint32(_consts[122])))
		aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(J)%32))&h)+uint32(_consts[136])))
		ax = *(*int32)(unsafe.Add(a, uint32(g&K<<(uint(l)%32))+uint32(_consts[137])))
		*(*int32)(unsafe.Add(a, uint32(j))) = aq | (ar | (as | (at | (au | (av | aw))))) | ax
		L = n + 1
		if L != 0 {
			j = j + 4
			C = k
			n = L
			continue
		}
		break
		break
	}
	m.StepsLeft = i
	return
}
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, f, l, p, b, L, C, N, D, O, E, aA, aB, aC, aD, aE int32
	var aF, aG, F, aH, aI, q, d, aJ, P, Q, R, G, aK, S, aL, T int32
	var U, V, r, s, j, aM, aN, t, aO, W, aP, aQ, H, aR, X, u int32
	var aS, v, aT, Y, aU, I, n, aV, Z, aW, w, J, k, K, aX, aY int32
	var aa, aZ, x, a0, a1, ab, ac, ad, y, i, z, A, B, a2, a3, ae int32
	var o, a4, af, a5, ag, ah, ai, aj, ak, a6, a7, a8, a9, ba, bb, g int32
	var bc, bd, be int32
	h = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	f = l0
	l = l1
	p = l2
	b = l3
	L = h
	C = h
	N = h
	D = h
	O = h
	E = h
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	F = h
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	q = L
	d = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	r = q
	s = C
	j = O
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	t = r
m:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(F == W) != 0 {
		goto n
	}
	H = s
o:
	aR = m.G1
	if aR == 0 {
		o = H
		goto a
	}
	X = t
	u = H
p:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	v = 0
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	w = X
	J = u
	k = v
	K = E
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(F == 1) != 0 {
		goto u
	}
	x = J
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	ab = f
	ac = w
	ad = j
x:
	y = ab
	i = ac
	z = x
	A = k
	B = ad
b:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ae = z
z:
	o = ae
a:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 40
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aq
	l = az
	p = ar
	b = as
	L = at
	C = av
	N = au
	D = aw
	O = ax
	E = ay
	goto e
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ak
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aj
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 40
	m.StepsLeft = c
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto g
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = aI
	d = l * p
	goto i
j:
	if q != 0 {
		goto B
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q - 1 | Q
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R&8 != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + aK
	S = 0
D:
	if S != 0 {
		o = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = P
	U = aL
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = base.B2i32(uint32(d) <= uint32(U-V))
	s = T
	j = V
	goto k
B:
	T = C
	U = q
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = R | 32
	S = -1
	goto D
l:
	if r != 0 {
		X = r
		u = s
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = aN
	goto m
n:
	m.StepsLeft = c - 1
	aP = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, f, d)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		ag = t
		ah = s
		ai = D
		aj = E
		ak = 0
		goto c
	}
	H = aP
	goto o
q:
	v = D
	goto r
s:
	if d == 0 {
		goto F
	}
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU < Y {
		goto G
	}
	I = f + d
	n = Y
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n+I-1))))
	if aV == 10 {
		goto I
	}
	Z = n - 1
	if d+Z != 0 {
		n = Z
		goto H
	}
	y = f
	i = d
	z = I
	A = 0
	B = j
	goto b
F:
	y = f
	i = d
	z = u
	A = v
	B = j
	goto b
G:
	y = f
	i = d
	z = u
	A = v
	B = j
	goto b
I:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = n
	J = I
	k = n + d
	K = aW
	goto t
u:
	m.StepsLeft = c - 1
	aY = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, b, f, k)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aZ = m.G1
	if aZ == aa {
		ag = w
		ah = J
		ai = k
		aj = K
		ak = aa
		goto c
	}
	x = aY
	goto v
w:
	if uint32(x) < uint32(k) {
		o = x
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = f + k
	ac = 0 - w
	ad = a1
	goto x
y:
	if i != 0 {
		goto J
	}
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + a3
	ae = i + A
	goto z
J:
	base.MemoryCopy(m, B, y, i)
	goto K
A:
	if o != d {
		a5 = base.I32_div_u_s(o, l)
		m.StepsLeft = c
		return a5
	}
	if l != 0 {
		goto L
	}
	af = 0
M:
	m.StepsLeft = c
	return af
L:
	af = p
	goto M
}
