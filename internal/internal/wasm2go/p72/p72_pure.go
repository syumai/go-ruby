package p72

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p62"
	"math"
	"unsafe"
)

func Fn353(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bR, bS, bT, bU, bV, v, bW, bX, bY, bZ, b0, b1, w, aP, ah int32
	var q, aQ, r, b2, b3, b4, b5, b6, b7, b8, d, b9, ca, aR, cb, K int32
	var c, cc, aS, cd, ce, n, cf, s, cg, L, ch, ci, aT, N, cj, aU int32
	var ck, cl, cm, cn, co, ai, cp, cq, cr, O, aj, aV, cs, ct, cu, cv int32
	var cw, cx, cy, aW, cz, cA, ak, cB, aX, cC, cD, aY, cE, cF, cG, cH int32
	var cI, cJ, cK, al, cL, cM, cN, aZ, a0, cO, am, cP, an, E, cQ, F int32
	var cR, a1, cS, cT, G, cU, cV, a2, cW, cX, P, cY, a3, cZ, c0, c1 int32
	var c2, c3, ao, c4, c5, c6, Q, ap, a4, c7, c8, c9, da, db, dc, dd int32
	var a5, de, df, aq, dg, a6, dh, di, a7, dj, dk, dl, dm, dn, do, dp int32
	var ar, dq, dr, ds, a8, dt, as, du, e, x, dv, a9, at, y, H, dw int32
	var dx, ba, au, bb, dy, bc, I, bd, be, av, bf, aw, ax, ay, bg, bh int32
	var bi, bj, R, S, T, dz, bk, dA, dB, dC, dD, dE, az, dF, dG, dH int32
	var U, aA, bl, dI, dJ, dK, dL, dM, dN, dO, bm, dP, dQ, aB, dR, bn int32
	var dS, dT, bo, dU, dV, dW, dX, dY, dZ, d0, aC, d1, d2, d3, bp, d4 int32
	var aD, d5, V, d6, bq, d7, d8, br, d9, ea, bs, bt, l, aE, z, eb int32
	var aF, W, ec, A, ed, B, bu, bv, bw, bx, p, X, by, bz, ee, bA int32
	var ef, bB, eg, Y, Z, aa, eh, bC, ei, ej, aG, ek, bD, ab, o, t int32
	var el, ac, em, en, ad, eo, bE, ep, eq, er, es, et, aH, eu, ev, ew int32
	var ae, aI, bF, ex, ey, ez, eA, eB, eC, eD, bG, eE, eF, aJ, eG, bH int32
	var eH, eI, bI, eJ, eK, eL, eM, eN, eO, eP, aK, eQ, eR, eS, bJ, eT int32
	var aL, eU, bK, eV, eW, J, eX, bL, eY, eZ, e0, aM, e1, af, e2, e3 int32
	var ag, e4, bM, e5, e6, bN, aN, bO, e7, aO, e8, bP, e9, fa, bQ, C int32
	var fb, f, g, h, i, j, k, fc, fd, fe, ff, fg, fh, D, fi, fj int32
	var fk int32
	u = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	w = l0
	aP = u
	ah = u
	q = u
	aQ = u
	r = u
k:
	b2 = m.G1
	if b2 == 2 {
		goto l
	}
	d = u
m:
	b9 = m.G1
	if b9 == 0 {
		goto n
	}
	K = aP
	c = aQ
o:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(d == aS) != 0 {
		goto p
	}
	n = ah
q:
	cf = m.G1
	if cf != 0 {
		goto r
	}
	s = K & 128
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	L = w
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	N = L
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	am = n
y:
	cP = m.G1
	if cP == 0 {
		C = am
		goto b
	}
	an = N
	E = am
e:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	F = an
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	G = E
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	P = F
G:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	as = G
I:
	du = m.G1
	if du == 0 {
		C = as
		goto b
	}
	e = P
	x = as
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	at = s
	y = q
	H = r
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	R = at
	S = y
	T = H
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	aD = R
P:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	V = aD
R:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	br = x
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	bs = S
V:
	bt = V
	l = br
	aE = bs
	z = T
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	aF = bt
	W = aE
Y:
	ec = m.G1
	if ec == 0 {
		goto Z
	}
	Y = e
	Z = aF
	aa = W
aa:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
	aG = Y
ac:
	ek = m.G1
	if aG != 0 {
		goto ad
	}
	bD = 1
ae:
	if bD == 0 {
		C = l
		goto b
	}
	ab = aG
	o = Z
	t = aa
c:
	el = m.G1
	if el != 0 {
		goto af
	}
	ac = base.B2i32(o&1 == 0)
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	ad = ac
ai:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
	aL = ad
ak:
	eU = m.G1
	if eU == 0 {
		aN = aL
		bO = t
		goto al
	}
	bK = aL
am:
	eV = m.G1
	if eV == 0 {
		goto an
	}
	J = bK
ao:
	eX = m.G1
	if J != 0 {
		goto ap
	}
	bL = 1
aq:
	if bL != 0 {
		goto ar
	}
	af = J
as:
	e2 = m.G1
	if e2 == 0 {
		goto at
	}
	ag = t
au:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	bN = af
aw:
	aN = bN
	bO = ag
al:
	e7 = m.G1
	if e7 == 0 {
		goto ax
	}
	aO = aN
ay:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 11) != 0 {
		goto az
	}
	bQ = l
aA:
	C = bQ
b:
	fb = m.G1
	if fb == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 24
	bV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = bW
	aP = bX
	ah = b1
	q = bY
	aQ = bZ
	r = b0
	goto k
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = k
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	m.StepsLeft = b
	return 0
l:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	d = b8
	goto m
n:
	ca = m.G0
	aR = ca - 96
	m.G0 = aR
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	K = cb
	c = aR
	goto o
p:
	m.StepsLeft = b - 1
	cd = Fn354(m, w)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = w
		g = K
		h = ah
		i = q
		j = r
		k = 0
		goto a
	}
	n = cd
	goto q
r:
	s = K
	goto s
t:
	if s != 0 {
		e = w
		x = n
		goto J
	}
	L = base.B2i32(n&1 == 0)
	goto u
v:
	if L != 0 {
		an = L
		E = n
		goto e
	}
	ci = base.B2i32(1073741822 < uint32(n>>1+536870911))
	if 1073741822 < uint32(n>>1+536870911) {
		an = ci
		E = n
		goto e
	}
	aT = 1
	N = n<<(uint(aT)%32)&-4 - aT
	goto w
x:
	aU = 0
	ck = m.G1
	if ck == 2 {
		goto aC
	}
	O = N
	aj = 5
	aV = aU
aD:
	cs = m.G1
	if cs == 2 {
		goto aE
	}
	aW = aU
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
	ak = aV
aH:
	cB = m.G1
	aX = 0
	if base.B2i32(cB == aX)|base.B2i32(aW == aX) != 0 {
		goto aI
	}
	aY = O
aJ:
	cE = m.G1
	if cE == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cO = m.G1
	if cO == a0 {
		f = N
		g = s
		h = n
		i = q
		j = r
		k = a0
		goto a
	}
	am = aZ
	goto y
aC:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	O = cp
	aj = cq
	aV = cr
	goto aD
aL:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(al))) = O
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aZ = 0
	goto f
aE:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aW = cy
	goto aF
aG:
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = cA
	goto aH
aI:
	m.StepsLeft = b - 1
	cC = Fn5145(m, ak, O, aj)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aL
	}
	aY = cC
	goto aJ
aK:
	aZ = aY
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	F = c + 16
	goto A
B:
	a1 = 1
	m.StepsLeft = b - 1
	cS = Fn6899(m, E, 42, a1, F)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a1 {
		f = F
		g = s
		h = E
		i = q
		j = r
		k = 2
		goto a
	}
	G = cS
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto E
F:
	a2 = 1
	m.StepsLeft = b - 1
	cW = Fn6899(m, G, 45, a2, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a2 {
		f = F
		g = s
		h = G
		i = q
		j = r
		k = 3
		goto a
	}
	P = cW
	goto G
H:
	a3 = 0
	cZ = m.G1
	if cZ == 2 {
		goto aM
	}
	Q = P
	ap = 5
	a4 = a3
aN:
	c7 = m.G1
	if c7 == 2 {
		goto aO
	}
	a5 = a3
aP:
	de = m.G1
	if de == 0 {
		goto aQ
	}
	aq = a4
aR:
	dg = m.G1
	a6 = 0
	if base.B2i32(dg == a6)|base.B2i32(a5 == a6) != 0 {
		goto aS
	}
	a7 = Q
aT:
	dj = m.G1
	if dj == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G1
	if dt == 1 {
		f = P
		g = s
		h = G
		i = q
		j = r
		k = 4
		goto a
	}
	as = a8
	goto I
aM:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = c4
	ap = c5
	a4 = c6
	goto aN
aV:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	a8 = 0
	goto g
aO:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a5 = dd
	goto aP
aQ:
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = df
	goto aR
aS:
	m.StepsLeft = b - 1
	dh = Fn5145(m, aq, Q, ap)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aV
	}
	a7 = dh
	goto aT
aU:
	a8 = a7
	goto g
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	at = -43200
	y = a9
	H = base.B2i32(a9&128 == 0)
	goto L
M:
	if H == 0 {
		goto aW
	}
	bg = at
	bh = y
	bi = H
aX:
	bj = 1
	R = bg<<(uint(bj)%32) | bj
	S = bh
	T = bi
	goto N
aW:
	if y&2 != 0 {
		goto aY
	}
	ba = y | 2
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = 63
	dy = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bc = au&bb - dy + int32(uint32(au)>>12)&31*3600
	I = bc + int32(uint32(au)>>6)&bb*60
	bd = 86400
	if 86399 < uint32(I) {
		goto aZ
	}
	be = I
a0:
	if I < 0 {
		goto a1
	}
	av = be
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = av
	bf = av
	aw = ba
	ax = bc
a3:
	ay = bf - 43200
	if ay == 0 {
		bt = ay
		l = x
		aE = aw
		z = ax
		goto W
	}
	bg = ay
	bh = aw
	bi = ax
	goto aX
aY:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = dx
	aw = y
	ax = H
	goto a3
aZ:
	be = I - bd
	goto a0
a1:
	av = I + bd
	goto a2
O:
	bk = 0
	dA = m.G1
	if dA == 2 {
		goto a4
	}
	U = R
	aA = 172801
	bl = bk
a5:
	dI = m.G1
	if dI == 2 {
		goto a6
	}
	bm = bk
a7:
	dP = m.G1
	if dP == 0 {
		goto a8
	}
	aB = bl
a9:
	dR = m.G1
	bn = 0
	if base.B2i32(dR == bn)|base.B2i32(bm == bn) != 0 {
		goto ba
	}
	bo = U
bb:
	dU = m.G1
	if dU == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		f = e
		g = R
		h = x
		i = S
		j = T
		k = 5
		goto a
	}
	aD = bp
	goto P
a4:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	U = dF
	aA = dG
	bl = dH
	goto a5
bd:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = U
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bp = 0
	goto h
a6:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bm = dO
	goto a7
a8:
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dQ
	goto a9
ba:
	m.StepsLeft = b - 1
	dS = Fn5145(m, aB, U, aA)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto bd
	}
	bo = dS
	goto bb
bc:
	bp = bo
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aD
	V = c + 80
	goto R
S:
	bq = 1
	m.StepsLeft = b - 1
	d7 = Fn6899(m, x, 43, bq, V)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bq {
		f = e
		g = V
		h = x
		i = S
		j = T
		k = 6
		goto a
	}
	br = d7
	goto T
U:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = ea
	goto V
X:
	aF = 1
	W = base.B2i32(aE&128 == 0)
	goto Y
Z:
	if W != 0 {
		B = aF
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if A == 0 {
		B = A
		goto d
	}
	if A&3 != 0 {
		B = A
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	p = A
	X = W
	by = ed & 31
be:
	bz = by - 10
	switch bz {
	case 0:
		ab = bz
		o = p
		t = X
		goto c
	default:
		bB = p
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = eg
	Z = bB
	aa = c - -64
	goto aa
bf:
	bA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ef = base.B2i32(bA != 1)
	if bA != 1 {
		ab = ef
		o = p
		t = X
		goto c
	}
	C = l
	goto b
bg:
	ee = base.B2i32(2 <= uint32(p))
	if 2 <= uint32(p) {
		ab = ee
		o = p
		t = X
		goto c
	}
	C = l
	goto b
d:
	bu = base.I32_rotl(B, int32(31))
	bv = base.B2i32(5 < uint32(bu))
	bw = 1
	if bw<<(uint(bu)%32)&43 != 0 {
		goto bi
	}
	bx = bw
bj:
	if bx == 0 {
		bB = B
		goto bh
	}
	p = B
	X = bv
	by = B&1 | 20
	goto be
bi:
	bx = bv
	goto bj
ab:
	bC = 1
	m.StepsLeft = b - 1
	ei = Fn6899(m, Z, Y, bC, aa)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bC {
		f = Y
		g = Z
		h = l
		i = aa
		j = z
		k = 7
		goto a
	}
	aG = ei
	goto ac
ad:
	bD = ek
	goto ae
af:
	ac = ab
	goto ag
ah:
	if ac != 0 {
		bK = ac
		goto am
	}
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = en
	goto ai
aj:
	bE = 0
	ep = m.G1
	if ep == 2 {
		goto bk
	}
	ae = o
	aI = ad
	bF = bE
bl:
	ex = m.G1
	if ex == 2 {
		goto bm
	}
	bG = bE
bn:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aJ = bF
bp:
	eG = m.G1
	bH = 0
	if base.B2i32(eG == bH)|base.B2i32(bG == bH) != 0 {
		goto bq
	}
	bI = ae
br:
	eJ = m.G1
	if eJ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		f = ad
		g = o
		h = l
		i = t
		j = z
		k = 8
		goto a
	}
	aL = bJ
	goto ak
bk:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aH)))
	ev = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ae = eu
	aI = ev
	bF = ew
	goto bl
bt:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ae
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bJ = 0
	goto i
bm:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bG = eD
	goto bn
bo:
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = eF
	goto bp
bq:
	m.StepsLeft = b - 1
	eH = Fn5145(m, aJ, ae, aI)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bt
	}
	bI = eH
	goto br
bs:
	bJ = bI
	goto i
an:
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	J = eW
	goto ao
ap:
	bL = eX
	goto aq
ar:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 9) != 0 {
		goto bu
	}
	aM = J
bv:
	e1 = m.G1
	if e1 == 0 {
		goto bw
	}
bx:
	af = aM
	goto as
bu:
	m.StepsLeft = b - 1
	eZ = Fn6212(m, 16823766, 3)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = J
		g = o
		h = l
		i = t
		j = z
		k = 9
		goto a
	}
	aM = eZ
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[3])) = aM
	goto bx
at:
	e3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e3
	ag = c + 48
	goto au
av:
	bM = 1
	m.StepsLeft = b - 1
	e5 = Fn6899(m, o, af, bM, ag)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == bM {
		f = af
		g = o
		h = l
		i = ag
		j = z
		k = 10
		goto a
	}
	bN = e5
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	aO = c + 32
	goto ay
az:
	bP = 1
	m.StepsLeft = b - 1
	e9 = Fn6899(m, l, 43, bP, aO)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == bP {
		f = aO
		g = o
		h = l
		i = bO
		j = z
		k = 11
		goto a
	}
	bQ = e9
	goto aA
aB:
	m.G0 = c + 96
	m.StepsLeft = b
	return C
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, bE, bF, bG, bH, bI, t, bJ, bK, bL, bM, bN, bO, bP, d, G int32
	var C, w, D, aP, aQ, bQ, bR, bS, bT, bU, bV, bW, g, bX, bY, aR int32
	var c, af, bZ, b0, aS, b1, b2, aT, x, b3, ag, b4, b5, b6, aU, b7 int32
	var aV, y, b8, z, b9, ca, cb, cc, aW, E, cd, aX, ce, cf, cg, ch int32
	var ci, aB, cj, ck, f, aY, cl, cm, cn, co, cp, cq, cr, H, cs, aC int32
	var ct, cu, aZ, a0, aD, cv, a1, cw, cx, a2, cy, cz, I, cA, cB, a3 int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, a4, cL, cM, a5, cN, Q, R int32
	var cO, cP, cQ, cR, cS, cT, aE, cU, cV, cW, cX, cY, ah, cZ, ai, c0 int32
	var aj, c1, a6, c2, c3, aF, c4, aG, a7, c5, J, a8, a9, ba, bb, ak int32
	var S, c6, bc, bd, h, be, c7, bf, c8, al, u, c9, da, bg, am, an int32
	var ao, db, dc, dd, bh, e, aH, de, df, aI, bi, A, bj, bk, bl, bm int32
	var bn, dg, ap, aq, dh, bo, di, dj, ar, dk, bp, as, at, dl, dm, T int32
	var U, dn, do, dp, bq, br, bs, dq, au, av, aw, bt, bu, dr, ax, ay int32
	var ds, dt, du, dv, bv, dw, bw, bx, V, K, W, X, Y, Z, dx, dy int32
	var az, aJ, dz, dA, dB, dC, by, aK, dD, i, j, k, l, n, o, p int32
	var dE, dF, dG, dH, dI, dJ, v, dK, dL, dM int32
	var bz, dN, dO, L, N, dP, F, dQ, dR, aL, aM, dS, aN, aO, bA, dT float64
	var aa, O, q, ab, dU, dV, dW, bB, P, B, bC, ac, bD, ad, ae, r float64
	var s float64
	aA = 0
	bz = float64(0)
	bE = m.G1
	if bE == 2 {
		goto i
	}
	d = l0
	G = l1
	C = l2
	w = l3
	D = l4
	aP = aA
	aQ = aA
	L = bz
	N = bz
j:
	bQ = m.G1
	if bQ == 2 {
		goto k
	}
	g = aA
l:
	bX = m.G1
	if bX == 0 {
		goto m
	}
	c = aP
	af = aQ
n:
	bZ = m.G1
	if bZ|af != 0 {
		goto o
	}
	x = G >> 1
p:
	b3 = m.G1
	if b3 != 0 {
		goto q
	}
	ag = base.B2i32(C&1 == 0)
r:
	b4 = m.G1
	if ag|b4 != 0 {
		goto s
	}
	y = C >> 1
t:
	b8 = m.G1
	if b8 != 0 {
		goto u
	}
	z = base.B2i32(w&1 == 0)
v:
	b9 = m.G1
	if z|b9 != 0 {
		goto w
	}
	E = int32(uint32(w) >> 1)
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	q = N
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	ah = D
	ab = L
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	ai = ah
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aj = ai
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	aF = aj
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
	a7 = aF
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	ba = a7
	bb = z
	bB = ab
L:
	ak = ba
	S = bb
	P = bB
e:
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	bd = ak
N:
	h = bd
	be = S
	B = P
O:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	al = x
	u = be
Q:
	c9 = m.G1
	if c9 == 0 {
		goto R
	}
	am = al
	an = y
	ao = E
S:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	e = am
	aH = an
W:
	de = m.G1
	if de == 0 {
		goto X
	}
	ap = aH
	aq = ao
Y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	ar = ap
aa:
	dk = m.G1
	if ar != 0 {
		goto ab
	}
	bp = 1
ac:
	if bp == 0 {
		V = d
		K = e
		W = ar
		X = aq
		Y = h
		Z = u
		ae = B
		goto d
	}
	as = ar
	at = aq
f:
	dl = m.G1
	if dl == 0 {
		goto ad
	}
	T = as
	U = at
	ac = B
ae:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
ag:
	dp = m.G1
	if dp == 0 {
		V = d
		K = e
		W = T
		X = U
		Y = h
		Z = u
		ae = ac
		goto d
	}
	bq = e
	br = T
	bs = U
	bD = ac
ah:
	dq = m.G1
	if dq == 0 {
		aK = 2
		goto g
	}
	au = bq
	av = br
	aw = bs
	bt = h
	bu = u
	ad = bD
ai:
	dr = m.G1
	if dr == 0 {
		goto aj
	}
	ax = bt
	ay = bu
ak:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	du = m.G1
	if du == 0 {
		goto an
	}
	bw = d
	bx = au
ao:
	V = bw
	K = bx
	W = av
	X = aw
	Y = ax
	Z = ay
	ae = ad
d:
	dx = m.G1
	if dx == 0 {
		goto ap
	}
	az = V
	aJ = W
aq:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
as:
	dB = m.G1
	if dB != 0 {
		goto at
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	by = dC
au:
	aK = by
g:
	dD = m.G1
	if dD == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 44
	bI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dN = *(*float64)(unsafe.Add(a, uint32(t)+28))
	dO = *(*float64)(unsafe.Add(a, uint32(t)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bJ
	G = bP
	C = bK
	w = bL
	D = bM
	aP = bN
	aQ = bO
	L = dN
	N = dO
	goto j
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = p
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(v)+28)) = r
	*(*float64)(unsafe.Add(a, uint32(v)+36)) = s
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 44
	m.StepsLeft = b
	return 0
k:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto l
m:
	bY = m.G0
	aR = bY + -64
	m.G0 = aR
	c = aR
	af = base.B2i32(G&1 == 0)
	goto n
o:
	b0 = m.G1
	aS = 0
	if base.B2i32(b0 == aS)|base.B2i32(g == aS) != 0 {
		goto aw
	}
	aT = G
ax:
	x = aT
	goto p
aw:
	m.StepsLeft = b - 1
	b1 = Fn4175(m, G)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		i = d
		j = G
		k = C
		l = w
		n = D
		o = af
		r = L
		s = N
		p = 0
		goto a
	}
	aT = b1
	goto ax
q:
	ag = af
	goto r
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 1) != 0 {
		goto ay
	}
	aV = C
az:
	y = aV
	goto t
ay:
	m.StepsLeft = b - 1
	b6 = Fn4175(m, C)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b7 = m.G1
	if b7 == aU {
		i = d
		j = x
		k = C
		l = w
		n = D
		o = ag
		r = L
		s = N
		p = aU
		goto a
	}
	aV = b6
	goto az
u:
	z = ag
	goto v
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	aW = w
aB:
	E = aW
	goto x
aA:
	m.StepsLeft = b - 1
	cb = Fn4175(m, w)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = d
		j = x
		k = y
		l = w
		n = D
		o = z
		r = L
		s = N
		p = 2
		goto a
	}
	aW = cb
	goto aB
y:
	aX = 0
	ce = m.G1
	if ce == 2 {
		goto aC
	}
	f = D
	aY = aX
	F = float64(0)
aD:
	cl = m.G1
	if cl == 2 {
		goto aE
	}
	H = aX
aF:
	cs = m.G1
	if cs != 0 {
		goto aG
	}
	aC = base.B2i32(f == 0)
aH:
	ct = m.G1
	if ct == 0 {
		goto aI
	}
	aD = aC
aJ:
	cv = m.G1
	a1 = 0
	if base.B2i32(cv == a1)|base.B2i32(H == a1) != 0 {
		goto aK
	}
aL:
	cx = m.G1
	if cx == 0 {
		goto aM
	}
	a2 = aD
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	I = a2
aP:
	cA = m.G1
	if cA == 0 {
		goto aQ
	}
aR:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(H == 1) != 0 {
		goto aS
	}
	aL = F
aT:
	cD = m.G1
	if cD == 0 {
		goto aU
	}
	aM = aL
aV:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(H == 2) != 0 {
		goto aW
	}
	aN = aM
aX:
	cG = m.G1
	if cG == 0 {
		goto aY
	}
	aO = aN
aZ:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(H == 3) != 0 {
		goto a0
	}
a1:
	cJ = m.G1
	if cJ == 0 {
		goto a2
	}
	bA = aO
a3:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(H == 4) != 0 {
		goto a4
	}
	a5 = f
a5:
	cN = m.G1
	if cN == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cX = m.G1
	if cX == 1 {
		i = d
		j = x
		k = y
		l = E
		n = D
		o = z
		r = L
		s = N
		p = 3
		goto a
	}
	q = O
	goto z
aC:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	ck = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dP = *(*float64)(unsafe.Add(a, uint32(aB)+8))
	f = cj
	aY = ck
	F = dP
	goto aD
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = R
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = f
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	*(*float64)(unsafe.Add(a, uint32(aE)+8)) = aa
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	O = float64(0)
	goto b
aE:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	H = cr
	goto aF
aG:
	aC = aY
	goto aH
aI:
	if aC == 0 {
		goto a7
	}
a8:
	aZ = 0
	a0 = base.B2i32(f&1 == aZ)
	if a0 == aZ {
		goto a9
	}
	aD = a0
	goto aJ
a7:
	cu = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		a2 = cu
		goto aN
	}
	goto a8
a9:
	O = base.F64_convert_i32_s(f >> 1)
	goto b
aK:
	m.StepsLeft = b - 1
	Fn2312(m, f, 16795536)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		Q = aD
		aa = F
		R = 0
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	I = cz&31 - 4
	goto aP
aQ:
	switch I {
	case 0:
		goto ba
	case 1:
		aO = F
		goto aZ
	default:
		bA = F
		goto a3
	case 6:
	case 11:
		aM = F
		goto aV
	}
	goto aR
ba:
	dQ = *(*float64)(unsafe.Add(a, uint32(f+12)))
	O = dQ
	goto b
aS:
	m.StepsLeft = b - 1
	dR = Fn1575(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cC = m.G1
	if cC == a3 {
		Q = I
		aa = F
		R = a3
		goto c
	}
	aL = dR
	goto aT
aU:
	O = aL
	goto b
aW:
	m.StepsLeft = b - 1
	dS = Fn4389(m, f)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		Q = I
		aa = aM
		R = 2
		goto c
	}
	aN = dS
	goto aX
aY:
	O = aN
	goto b
a0:
	m.StepsLeft = b - 1
	Fn2312(m, f, 16795536)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		Q = I
		aa = aO
		R = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	a4 = 4
	m.StepsLeft = b - 1
	cL = Fn4368(m, f, a4, 16795536, 3505)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		Q = I
		aa = bA
		R = a4
		goto c
	}
	a5 = cL
	goto a5
a6:
	dT = *(*float64)(unsafe.Add(a, uint32(a5+12)))
	O = dT
	goto b
A:
	ah = base.F64_eq(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000)))
	ab = q
	goto B
C:
	if ah != 0 {
		ak = ah
		S = z
		P = ab
		goto e
	}
	ai = d & 1
	goto D
E:
	if ai != 0 {
		a7 = ai
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	aj = c + 16
	goto F
G:
	a6 = 1
	m.StepsLeft = b - 1
	c2 = Fn6899(m, d, 60, a6, aj)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a6 {
		i = d
		j = x
		k = y
		l = E
		n = aj
		o = z
		r = ab
		s = q
		p = 4
		goto a
	}
	aF = c2
	goto H
I:
	if aF != 0 {
		goto bb
	}
	aG = 18621608
bc:
	dU = *(*float64)(unsafe.Add(a, uint32(aG)))
	ak = aG
	S = z
	P = dU
	goto e
bb:
	aG = 18621600
	goto bc
K:
	J = d >> 1
	a8 = base.B2i32(1581 < J)
	if a8 == 0 {
		goto bd
	}
	a9 = base.B2i32(uint32(J) < 1931)
	if uint32(J) < 1931 {
		h = J
		be = a9
		B = ab
		goto O
	}
	dW = *(*float64)(unsafe.Add(a, _consts[4]))
	ba = J
	bb = a9
	bB = dW
	goto L
bd:
	dV = *(*float64)(unsafe.Add(a, _consts[5]))
	ak = J
	S = a8
	P = dV
	goto e
M:
	bc = base.F64_ne(P, float64(0))
	if bc != 0 {
		au = x
		av = y
		aw = E
		bt = bc
		bu = S
		ad = P
		goto ai
	}
	bd = d >> 1
	goto N
P:
	bf = c + 44
	m.StepsLeft = b - 1
	c8 = Fn391(m, h, x, y, E, q, bf, c+40, c+60, c+32)
	a = m.M
	b = m.StepsLeft
	al = base.B2i32(c8 == 0)
	u = bf
	goto Q
R:
	if al != 0 {
		bq = al
		br = y
		bs = E
		bD = B
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = 1
	am = da<<(uint(bg)%32) | bg
	an = c + 52
	ao = c + 36
	goto S
T:
	m.StepsLeft = b - 1
	Fn348(m, am, an, ao)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = d
		j = am
		k = an
		l = ao
		n = h
		o = u
		r = B
		s = q
		p = 5
		goto a
	}
	goto U
V:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = bh
	aH = base.B2i32(bh == 0)
	goto W
X:
	if aH != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	A = df & 31
be:
	bj = A - 10
	switch bj {
	case 0:
		as = bj
		at = A
		goto f
	default:
		bn = A
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = dg
	aq = bn
	goto Y
bf:
	bl = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bm = base.B2i32(bl != 1)
	if bl != 1 {
		as = bm
		at = A
		goto f
	}
	V = d
	K = e
	W = bm
	X = A
	Y = h
	Z = u
	ae = B
	goto d
bg:
	bk = base.B2i32(2 <= uint32(e))
	if 2 <= uint32(e) {
		as = bk
		at = A
		goto f
	}
	V = d
	K = e
	W = bk
	X = A
	Y = h
	Z = u
	ae = B
	goto d
h:
	aI = base.I32_rotl(e, int32(31))
	if int32(1)<<(uint(aI)%32)&43 != 0 {
		goto bi
	}
	bi = 0
bj:
	if bi != 0 {
		bn = aI
		goto bh
	}
	A = e&1 | 20
	goto be
bi:
	bi = base.B2i32(uint32(aI) <= 5)
	goto bj
Z:
	bo = 1
	m.StepsLeft = b - 1
	di = Fn6899(m, e, ap, bo, c)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == bo {
		i = d
		j = e
		k = ap
		l = aq
		n = h
		o = u
		r = B
		s = q
		p = 6
		goto a
	}
	ar = di
	goto aa
ab:
	bp = dk
	goto ac
ad:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dm != 0 {
		goto bk
	}
	bC = float64(1)
bl:
	T = c + 56
	U = c + 48
	ac = bC
	goto ae
bk:
	bC = float64(-1)
	goto bl
af:
	m.StepsLeft = b - 1
	Fn344(m, d, ac, T, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = d
		j = e
		k = T
		l = U
		n = h
		o = u
		r = ac
		s = q
		p = 7
		goto a
	}
	goto ag
aj:
	ax = c + 52
	ay = c + 48
	goto ak
al:
	m.StepsLeft = b - 1
	Fn344(m, d, ad, ax, ay)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = d
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		r = ad
		s = q
		p = 8
		goto a
	}
	goto am
an:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	bv = Fn391(m, dv, au, av, aw, ad, c+44, c+40, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		aK = 2
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bw = bv
	bx = dw
	goto ao
ap:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = dy
	aJ = c + 60
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn357(m, K, az, aJ)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = az
		j = K
		k = aJ
		l = X
		n = Y
		o = Z
		r = ae
		s = q
		p = 9
		goto a
	}
	goto as
at:
	by = az
	goto au
av:
	m.G0 = c - -64
	m.StepsLeft = b
	return aK
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, bJ, bK, bL, bM, g, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, c, q, n, x, ay, az, aA, P, Q, R, bX, bY, bZ, b0, b1 int32
	var b2, b3, S, b4, b5, aB, y, T, z, d, l, b6, b7, r, b8, aC int32
	var b9, aD, ca, cb, A, cc, aE, aF, aG, cd, B, ce, aH, aI, C, s int32
	var e, f, aJ, cf, aK, cg, aL, aM, aN, aO, U, ch, ci, aP, V, cj int32
	var W, X, aQ, ck, cl, cm, D, aR, aS, aT, cn, Y, aU, aV, aW, Z int32
	var co, cp, aX, aa, cq, ab, ac, aY, cr, cs, ct, E, aZ, a0, o, cu int32
	var ad, a1, ae, cv, cw, cx, cy, a2, t, cz, cA, cB, a3, a4, a5, a6 int32
	var af, cC, cD, a7, cE, ag, cF, ah, ai, a8, cG, cH, cI, F, aj, cJ int32
	var a9, cK, G, ba, cL, ak, bb, al, bc, am, cM, cN, u, cO, cP, bd int32
	var cQ, cR, H, cS, cT, an, be, cU, bf, bg, cV, bh, ao, p, ap, cW int32
	var cX, bi, cY, I, cZ, c0, aq, ar, as, c1, J, K, at, c2, L, bj int32
	var bk, c3, au, av, N, c4, bl, bm, bn, bo, c5, v, w, c6, bp, j int32
	var h, c7, bq, br, bs, aw, bt, bu, bv, bw, bx, by, bz, ax, O, c8 int32
	var bA, c9, bB, bC, bD, bE, bF, bG, da, db, dc, dd, de, df, i, dg int32
	var dh, di int32
	var dj, dk, dl, dm, dn, do, bH, dp, dq, dr int64
	k = 0
	bI = m.G1
	if bI == 2 {
		goto m
	}
	c = l0
	q = l1
	n = l2
	x = l3
	ay = k
	az = k
	aA = k
	P = k
	Q = k
	R = k
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	S = k
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	z = ay
	d = az
	l = aA
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	r = z
t:
	b8 = m.G1
	if r != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
	aG = r
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	aH = aG
	aI = l
	C = Q
	s = R
z:
	e = aH
	f = aI
	aJ = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto B
	}
	ae = aJ
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	ao = e
	p = f
	ap = ae
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(S == 1) != 0 {
		goto F
	}
	I = ao
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	ar = I
	as = p
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	J = c
	K = ar
	at = as
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	L = J
	bj = K
	bk = at
M:
	c3 = m.G1
	if c3 == 0 {
		goto N
	}
O:
	au = L
	av = bj
	N = bk
f:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
	bm = au
	bn = av
	bo = N
Q:
	c5 = m.G1
	if c5 == 0 {
		goto R
	}
S:
	v = bn
	w = bo
b:
	c6 = m.G1
	if c6 != 0 {
		goto T
	}
	bp = 0
U:
	j = v
	h = bp
a:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	by = j
	bz = h
W:
	ax = by
	O = bz
g:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
Y:
	bA = ax
Z:
	c9 = m.G1
	if c9 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bN
	q = bW
	n = bO
	x = bP
	ay = bQ
	az = bR
	aA = bS
	P = bT
	Q = bV
	R = bU
	goto n
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bG
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bE
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 40
	m.StepsLeft = b
	return 0
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	S = b3
	goto p
q:
	b5 = m.G0
	aB = 128
	y = b5 - aB
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+88)) = 0
	m.StepsLeft = b - 1
	T = Fn8127(m, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = T
	z = base.B2i32(T == 0)
	d = y
	l = T
	goto r
s:
	if z != 0 {
		bm = c
		bn = z
		bo = l
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l + 128
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = b7
	goto t
u:
	aC = b8
	goto v
w:
	b9 = m.G1
	aD = 0
	if base.B2i32(b9 == aD)|base.B2i32(S == aD) != 0 {
		goto ab
	}
	A = r
ac:
	cc = m.G1
	if cc == 0 {
		goto ad
	}
	aF = A
ae:
	aG = aF
	goto x
ab:
	m.StepsLeft = b - 1
	ca = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		bB = r
		bC = l
		bD = P
		bE = Q
		bF = R
		bG = 0
		goto h
	}
	A = ca
	goto ac
ad:
	aE = base.B2i32(A == 0)
	if A == 0 {
		v = aE
		w = l
		goto b
	}
	aF = aE
	goto ae
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ce = base.B2i32(B == 0)
	if B == 0 {
		v = B
		w = ce
		goto b
	}
	aH = B
	aI = 0
	C = d + 92
	s = d + 88
	goto z
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(2 <= uint32(aK-3)) {
		ae = base.B2i32(aK != 3)
		goto C
	}
	dj = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dk
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cg
	aL = d - -64
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if aN == aO {
		goto i
	}
	U = aN
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	ci = Fn8115(m, aM, ch)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto ag
	}
	aR = 1
ah:
	aS = aR
ai:
	if aS == 0 {
		j = e
		h = f
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dl
	aT = e + 16
	dm = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dm
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cn
	Y = d + 40
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if aV == aW {
		goto j
	}
	Z = aV
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	cp = Fn8115(m, aU, co)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto ak
	}
	aZ = 1
al:
	a0 = aZ
am:
	if a0 == 0 {
		j = Y
		h = f
		goto a
	}
	if q != 0 {
		goto an
	}
ao:
	o = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cu = base.B2i32(n == 0)
	if n == 0 {
		L = o
		bj = cu
		bk = f
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if ad != o {
		J = o
		K = ad
		at = f
		goto K
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if o != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 0
	au = o
	av = ad
	N = f
	goto f
ar:
	aR = 0
	goto ah
i:
	m.StepsLeft = b - 1
	V = Fn202(m, aM)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	W = Fn202(m, cj)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	if W == 0 {
		goto c
	}
	X = c + 228
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aQ == ck {
		goto as
	}
	D = aQ
at:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(X))) = D + 8
	aS = 1
	goto ai
ag:
	aP = U + 8
	if aO != aP {
		U = aP
		goto af
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn201(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn201(m, W)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	cl = Fn205(m, c+220, X, c+224)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	D = cm
	goto at
au:
	aZ = 0
	goto al
j:
	m.StepsLeft = b - 1
	aa = Fn202(m, aU)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	ab = Fn202(m, cq)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto d
	}
	if ab == 0 {
		goto d
	}
	ac = c + 228
	aY = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aY == cr {
		goto av
	}
	E = aY
aw:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(ac))) = E + 8
	a0 = 1
	goto am
ak:
	aX = Z + 8
	if aW != aX {
		Z = aX
		goto aj
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn201(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn201(m, ab)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn205(m, c+220, ac, c+224)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = ct
	goto aw
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8128(m, o)
	a = m.M
	b = m.StepsLeft
	goto aq
D:
	if ae == 0 {
		goto ax
	}
	bH = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bH
	cB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cB
	dp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dp
	a3 = d + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if a5 == a6 {
		goto k
	}
	af = a5
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	cD = Fn8115(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16849404
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	dq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dq
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cE
aA:
	aj = 0
aB:
	cJ = base.B2i32(aj == 0)
	if aj == 0 {
		j = cJ
		h = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if a9 == cK {
		goto aC
	}
	an = a9
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = an + 8
	dr = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(an))) = dr
	be = f
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cU + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bg = bf + 40
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bg
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = base.B2i32(cV == 2)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bh
	ao = bh
	p = be
	ap = bg
	goto E
ax:
	if f != 0 {
		goto aF
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cx == 1 {
		goto aG
	}
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16788839
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	v = e
	w = a2
	goto b
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16849310
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	j = e
	h = f
	goto a
aI:
	m.StepsLeft = b - 1
	t = Fn8127(m, 8)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto aJ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cA
	be = t
	goto aE
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(cy-1) < 2 {
		goto aI
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	v = e
	w = t
	goto b
k:
	m.StepsLeft = b - 1
	ag = Fn202(m, a4)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	ah = Fn202(m, cF)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	ai = c + 228
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if a8 == cG {
		goto aK
	}
	F = a8
aL:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai))) = F + 8
	aj = 1
	goto aB
az:
	a7 = af + 8
	if a6 != a7 {
		af = a7
		goto ay
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	m.StepsLeft = b - 1
	Fn201(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn201(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aA
aK:
	m.StepsLeft = b - 1
	cH = Fn205(m, c+220, ai, c+224)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	F = cI
	goto aL
aC:
	G = d + 84
	ba = 0
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	bb = cL - ak
	if 1073741822 < bb {
		H = ba
		goto l
	}
	al = 1
	bc = bb << (uint(al) % 32)
	if uint32(bc) <= uint32(al) {
		goto aM
	}
	am = bc
aN:
	if ak != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	cN = Fn8127(m, am)
	a = m.M
	b = m.StepsLeft
	u = cN
aP:
	if u == 0 {
		H = ba
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(C))) = u + (cO - cP)
	bd = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + (cQ-cR)<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	H = bd
l:
	cS = base.B2i32(H == 0)
	if H == 0 {
		ar = cS
		as = f
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+92))
	an = cT
	goto aD
aM:
	am = al
	goto aN
aO:
	m.StepsLeft = b - 1
	cM = Fn8130(m, ak, am)
	a = m.M
	b = m.StepsLeft
	u = cM
	goto aP
F:
	m.StepsLeft = b - 1
	cX = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cY = m.G1
	if cY == bi {
		bB = ao
		bC = p
		bD = ap
		bE = C
		bF = s
		bG = bi
		goto h
	}
	I = cX
	goto G
H:
	c0 = base.B2i32(I == 0)
	if I == 0 {
		j = c0
		h = p
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aq != 0 {
		e = aq
		f = p
		aJ = ap
		goto A
	}
	j = aq
	h = p
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	j = ar
	h = as
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	au = J
	av = K
	N = at
	goto f
N:
	if L != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 0
	goto O
aQ:
	m.StepsLeft = b - 1
	Fn8128(m, L)
	a = m.M
	b = m.StepsLeft
	goto aR
P:
	bl = 1
	if q == 0 {
		ax = bl
		O = N
		goto g
	}
	bA = bl
	goto Z
R:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	goto S
T:
	bp = w
	goto U
V:
	if h != 0 {
		goto aS
	}
aT:
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if br == bs {
		ax = bq
		O = bs
		goto g
	}
	aw = br
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	bu = aw - 8
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		goto aV
	}
aW:
	if bt != 0 {
		goto aX
	}
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if bw != bx {
		aw = bw
		goto aU
	}
	by = bq
	bz = bx
	goto W
aS:
	m.StepsLeft = b - 1
	Fn8128(m, h)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn8128(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8128(m, bt)
	a = m.M
	b = m.StepsLeft
	goto aY
X:
	if O != 0 {
		goto aZ
	}
a0:
	goto Y
aZ:
	m.StepsLeft = b - 1
	Fn8128(m, O)
	a = m.M
	b = m.StepsLeft
	goto a0
aa:
	m.G0 = d + 128
	m.StepsLeft = b
	return bA
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dm, dn, do, dp, dq, z, dr, ds, dt, du, dv, dw, i, j, k int32
	var bO, bP, ab, dx, dy, dz, dA, dB, dC, dD, c, dE, dF, bQ, L, q int32
	var dG, aW, aX, N, s, dH, bR, aY, dI, bS, dJ, dK, ac, dL, dM, dN int32
	var dO, dP, ad, dQ, dR, dS, dT, t, A, O, bT, dU, dV, dW, dX, dY int32
	var dZ, d0, aZ, d1, B, d2, d3, bU, bV, bW, ae, af, d4, a0, bX, d5 int32
	var bY, d6, d7, d8, bZ, d9, b0, ag, ah, ea, eb, a1, ec, b1, ed, ee int32
	var b2, b3, b4, b5, ef, eg, eh, ei, ej, ek, ai, el, em, en, b6, b7 int32
	var eo, w, ep, eq, er, es, et, eu, b8, a2, b9, ev, ew, P, l, ex int32
	var ca, ey, a3, ez, eA, eB, eC, eD, cb, eE, eF, C, cc, eG, eH, eI int32
	var eJ, eK, eL, eM, a4, eN, cd, aj, ce, eO, ak, eP, cf, eQ, eR, a5 int32
	var eS, Q, cg, eT, eU, a6, eV, eW, ch, eX, ci, eY, cj, ck, cl, eZ int32
	var e0, e1, e2, e3, e4, cm, e5, e6, e7, a7, e8, al, e9, cn, x, a8 int32
	var fa, co, a9, cp, cq, o, R, u, fb, cr, fc, ba, fd, fe, ff, fg int32
	var fh, cs, fi, fj, ct, cu, fk, fl, fm, fn, fo, fp, fq, cv, fr, fs int32
	var am, ft, bb, cw, fu, fv, bc, bd, an, fw, cx, fx, fy, be, fz, cy int32
	var fA, fB, cz, ao, fC, fD, fE, fF, fG, fH, fI, cA, fJ, fK, fL, bf int32
	var fM, bg, fN, bh, fO, fP, fQ, S, fR, cB, fS, cC, cD, fT, fU, fV int32
	var fW, fX, bi, fY, fZ, f0, ap, bj, cE, f1, f2, f3, f4, f5, f6, f7 int32
	var cF, f8, f9, bk, ga, cG, cH, gb, gc, cI, gd, ge, gf, gg, gh, gi int32
	var gj, bl, gk, gl, gm, cJ, gn, aq, gp, bm, gq, gr, gs, gt, gu, bn int32
	var gv, gw, gx, bo, r, cK, gy, gz, gA, gB, gC, gD, gE, bp, gF, gG int32
	var bq, cL, ar, gH, gI, gJ, cM, gK, gL, br, gM, as, gN, gO, cN, gP int32
	var cO, gQ, cP, cQ, gR, gS, gT, gU, gV, gW, bs, gX, gY, gZ, cR, g0 int32
	var bt, g1, at, au, av, aw, g2, g3, g4, g5, cS, bu, n, bv, y, g6 int32
	var bw, bx, T, D, g7, cT, g8, g9, ha, ax, hb, hc, hd, he, hf, ay int32
	var hg, hh, hi, hj, v, E, U, cU, hk, hl, hm, hn, ho, hp, hq, by int32
	var hr, F, hs, ht, cV, cW, cX, az, aA, hu, bz, cY, hv, cZ, hw, hx int32
	var hy, c0, hz, c1, aB, aC, hA, hB, bA, hC, c2, hD, hE, c3, c4, c5 int32
	var c6, hF, hG, hH, hI, hJ, hK, aD, hL, hM, hN, c7, hO, p, hP, aE int32
	var hQ, bB, aF, aG, hR, V, hS, aH, hT, hU, hV, hW, hX, hY, c8, hZ int32
	var h0, W, X, h1, h2, h3, h4, h5, h6, h7, bC, h8, c9, h9, da, db int32
	var ia, ib, bD, ic, aI, id, ie, bE, ig, ih, dc, ii, dd, ij, de, df int32
	var dg, ik, il, im, in, io, ip, dh, iq, ir, is, bF, it, di, Y, iu int32
	var G, H, I, J, iv, iw, ix, dj, bG, bH, bI, iy, iz, aJ, iA, iB int32
	var iC, bJ, aK, aL, aM, iD, iE, aN, iF, iG, iH, dk, bK, bL, bM, iI int32
	var iJ, aO, iK, iL, iM, bN, aP, aQ, aR, iN, iO, aS, iP, iQ, iR, Z int32
	var aT, aU, aV, iS, dl, iT, iU, d, e, f, g, h, iV, iW, iX, iY int32
	var iZ, i0, K, i1, i2, i3 int32
	aa = 0
	dm = m.G1
	if dm == 2 {
		goto y
	}
	i = l0
	j = l1
	k = l2
	bO = aa
	bP = aa
	ab = aa
z:
	dx = m.G1
	if dx == 2 {
		goto A
	}
	c = aa
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	L = bO
	q = bP
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	N = L
	s = ab
F:
	dH = m.G1
	if N != 0 {
		goto G
	}
	bR = 1
H:
	aY = 0
	dI = m.G1
	if base.B2i32(dI == aY)|base.B2i32(c == aY) != 0 {
		goto I
	}
	bS = aY
J:
	if bS != 0 {
		goto K
	}
L:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(c == 1) != 0 {
		goto M
	}
	w = N
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	P = w
	l = s
P:
	ex = m.G1
	if l != 0 {
		goto Q
	}
	ca = 1
R:
	if ca == 0 {
		x = i
		a8 = P
		goto k
	}
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 2) != 0 {
		goto S
	}
	al = P
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
	x = i
	a8 = al
k:
	fa = m.G1
	if fa == 0 {
		goto V
	}
	o = x
	R = j
	u = a8
W:
	fb = m.G1
	if R != 0 {
		goto X
	}
	cr = 1
Y:
	if cr != 0 {
		goto Z
	}
	bh = R
aa:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(c == 4) != 0 {
		goto ab
	}
	S = bh
ac:
	fR = m.G1
	if S != 0 {
		goto ad
	}
	cB = 1
ae:
	if cB == 0 {
		bu = o
		n = S
		bv = u
		y = l
		goto l
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 5) != 0 {
		goto af
	}
	aq = S
ag:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	bt = o
ai:
	g1 = m.G1
	if g1 == 0 {
		goto aj
	}
	at = bt
	au = aq
	av = u
	aw = l
ak:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 7) != 0 {
		goto al
	}
am:
	g4 = m.G1
	if g4 == 0 {
		goto an
	}
	cS = au
ao:
	bu = at
	n = cS
	bv = av
	y = aw
l:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	T = bu
	D = bv
aq:
	g7 = m.G1
	if T != 0 {
		goto ar
	}
	cT = 1
as:
	if cT != 0 {
		goto at
	}
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(c == 9) != 0 {
		goto av
	}
	p = T
aw:
	hP = m.G1
	if hP == 0 {
		goto ax
	}
	aF = D
	aG = y
ay:
	hR = m.G1
	if hR == 0 {
		goto az
	}
	aH = p
aA:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(c == 10) != 0 {
		goto aB
	}
	di = aH
aC:
	Y = di
b:
	iu = m.G1
	if iu == 0 {
		goto aD
	}
	G = Y
	H = n
	I = aF
	J = aG
c:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 11) != 0 {
		goto aE
	}
aF:
	ix = m.G1
	if ix == 0 {
		goto aG
	}
	dj = G
	bG = H
	bH = I
	bI = J
aH:
	iy = m.G1
	if iy == 0 {
		goto aI
	}
	aJ = dj
aJ:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(c == 12) != 0 {
		goto aK
	}
aL:
	iC = m.G1
	if iC == 0 {
		goto aM
	}
	bJ = aJ
	aK = bG
	aL = bH
	aM = bI
m:
	iD = m.G1
	if iD == 0 {
		goto aN
	}
	aN = bJ
aO:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
aQ:
	iH = m.G1
	if iH == 0 {
		goto aR
	}
	dk = aN
	bK = aK
	bL = aL
	bM = aM
aS:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	aO = dk
aU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(c == 14) != 0 {
		goto aV
	}
aW:
	iM = m.G1
	if iM == 0 {
		goto aX
	}
	bN = aO
	aP = bK
	aQ = bL
	aR = bM
n:
	iN = m.G1
	if iN == 0 {
		goto aY
	}
	aS = bN
aZ:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(c == 15) != 0 {
		goto a0
	}
a1:
	iR = m.G1
	if iR == 0 {
		goto a2
	}
	Z = aS
	aT = aP
	aU = aQ
	aV = aR
d:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(c == 16) != 0 {
		goto a3
	}
a4:
	iU = m.G1
	if iU == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	du = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = dr
	j = dw
	k = ds
	bO = dt
	bP = du
	ab = dv
	goto z
a:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = h
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = g
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 24
	m.StepsLeft = b
	return 0
A:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	c = dD
	goto B
C:
	dF = m.G0
	bQ = dF - 32
	m.G0 = bQ
	L = base.B2i32(k == 0)
	q = bQ
	goto D
E:
	if L != 0 {
		G = i
		H = j
		I = L
		J = ab
		goto c
	}
	if k&3 != 0 {
		G = i
		H = j
		I = L
		J = ab
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = aW & 2048
	if aX != 0 {
		G = i
		H = j
		I = aW
		J = aX
		goto c
	}
	N = base.B2i32(aW&16415 != 16389)
	s = aX
	goto F
G:
	bR = dH
	goto H
I:
	bS = bR
	goto J
K:
	m.StepsLeft = b - 1
	Fn5838(m, k)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		d = i
		e = j
		f = N
		g = s
		h = 0
		goto a
	}
	goto L
M:
	ac = 0
	dL = m.G1
	if dL == 2 {
		goto a6
	}
	t = k
	A = 17277756
	O = ac
	bT = ac
a7:
	dU = m.G1
	if dU == 2 {
		goto a8
	}
	aZ = ac
a9:
	d1 = m.G1
	if d1 != 0 {
		goto ba
	}
	B = base.B2i32(t == 0)
bb:
	d2 = m.G1
	if d2 == 0 {
		goto bc
	}
	bW = ac
	ae = O
	af = B
bd:
	d4 = m.G1
	if d4 == 0 {
		goto be
	}
bf:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aZ == bY) != 0 {
		goto bg
	}
bh:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
bj:
	d8 = m.G1
	if d8 == 0 {
		goto bk
	}
	ag = ae
	ah = af
e:
	ea = m.G1
	if ea == 0 {
		goto bl
	}
	a1 = A
bm:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aZ == 1) != 0 {
		goto bn
	}
bo:
	ee = m.G1
	if ee == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b7 = 1
	eo = m.G1
	if eo == b7 {
		d = i
		e = j
		f = N
		g = s
		h = b7
		goto a
	}
	w = b6
	goto N
a6:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	t = dQ
	A = dR
	O = dT
	bT = dS
	goto a7
p:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = b5
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b3
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	b6 = 0
	goto o
a8:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aZ = d0
	goto a9
ba:
	B = bT
	goto bb
bc:
	if B != 0 {
		ag = O
		ah = B
		goto e
	}
	if t&3 != 0 {
		ag = O
		ah = B
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if d3&31 != 12 {
		ag = O
		ah = B
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bV = bU & -2
	bW = bV
	ae = bU
	af = bV
	goto bd
be:
	a0 = bW
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == a0 {
		goto bj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(a0+52)))
	if bX != 0 {
		a0 = bX
		goto bq
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2295(m, af, A)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b2 = A
		b3 = ae
		b4 = af
		b5 = 0
		goto p
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bZ = t + 20
	if ae&1 != 0 {
		goto br
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = d9
bs:
	b6 = b0
	goto o
br:
	b0 = bZ
	goto bs
bl:
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = eb
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2296(m, t, a1)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	ed = m.G1
	if ed == b1 {
		b2 = a1
		b3 = ag
		b4 = ah
		b5 = b1
		goto p
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if w == 0 {
		dj = i
		bG = j
		bH = w
		bI = s
		goto aH
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if eq&3 == 0 {
		bJ = i
		aK = j
		aL = w
		aM = s
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+20))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er)+16)))
	if es&3 == 0 {
		bJ = i
		aK = j
		aL = w
		aM = s
		goto m
	}
	if i <= 0 {
		Z = i
		aT = j
		aU = w
		aV = s
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(i<<2+j-4)))
	eu = m.G0
	b8 = 16
	a2 = eu - b8
	m.G0 = a2
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b9
	ev = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	m.StepsLeft = b - 1
	ew = Fn6861(m, ev)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + b8
	P = et
	l = base.B2i32(ew == 0)
	goto P
Q:
	ca = ex
	goto R
S:
	a3 = 0
	ez = m.G1
	if ez == 2 {
		goto bt
	}
	C = P
	cc = a3
bu:
	eG = m.G1
	if eG == 2 {
		goto bv
	}
	a4 = a3
bw:
	eN = m.G1
	if eN == 0 {
		goto bx
	}
	aj = cc
	ce = a3
by:
	eO = m.G1
	if eO == 0 {
		goto bz
	}
	ak = aj
bA:
	eP = m.G1
	cf = 0
	if base.B2i32(eP == cf)|base.B2i32(a4 == cf) != 0 {
		goto bB
	}
	a5 = C
bC:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
	Q = a5
	cg = ak
bE:
	eT = m.G1
	if eT == 0 {
		goto bF
	}
	a6 = cg
bG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a4 == 1) != 0 {
		goto bH
	}
	ci = Q
bI:
	eY = m.G1
	if eY == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G1
	if e8 == 1 {
		d = i
		e = j
		f = P
		g = l
		h = 2
		goto a
	}
	al = a7
	goto T
bt:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(cb)))
	eF = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	C = eE
	cc = eF
	goto bu
q:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = cl
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cj
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	a7 = 0
	goto f
bv:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a4 = eM
	goto bw
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = cd
	ce = cd & 32768
	goto by
bz:
	if ce != 0 {
		Q = C
		cg = aj
		goto bE
	}
	ak = int32(uint32(aj)>>16) & 15
	goto bA
bB:
	m.StepsLeft = b - 1
	eQ = Fn3019(m, C, ak)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		cj = C
		ck = ak
		cl = 0
		goto q
	}
	a5 = eQ
	goto bC
bD:
	a7 = a5
	goto f
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	a6 = eU
	goto bG
bH:
	m.StepsLeft = b - 1
	eW = Fn3019(m, Q, a6)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eX = m.G1
	if eX == ch {
		cj = Q
		ck = a6
		cl = ch
		goto q
	}
	ci = eW
	goto bI
bJ:
	a7 = ci
	goto f
U:
	cn = i - 1
	if cn != 0 {
		x = cn
		a8 = al
		goto k
	}
	Z = 0
	aT = j
	aU = al
	aV = l
	goto d
V:
	co = 1
	if uint32(co) < uint32(x) {
		goto bK
	}
	a9 = co
bL:
	cp = base.B2i32(a9 != x)
	if a9 != x {
		Z = x
		aT = j
		aU = cp
		aV = l
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	o = cq
	R = base.B2i32(cq != 2)
	u = cp
	goto W
bK:
	a9 = 2
	goto bL
X:
	cr = fb
	goto Y
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 3) != 0 {
		goto bM
	}
	bg = R
bN:
	fN = m.G1
	if fN == 0 {
		bu = o
		n = bg
		bv = u
		y = l
		goto l
	}
	bh = bg
	goto aa
bM:
	ba = 0
	fd = m.G1
	if fd == 2 {
		goto bO
	}
	ct = ba
	cu = ba
bP:
	fk = m.G1
	if fk == 2 {
		goto bQ
	}
	cv = ba
bR:
	fr = m.G1
	if fr == 0 {
		goto bS
	}
	am = cu
bT:
	ft = m.G1
	if ft == 0 {
		goto bU
	}
	bd = ct
	an = am
bV:
	fw = m.G1
	cx = 0
	if base.B2i32(fw == cx)|base.B2i32(cv == cx) != 0 {
		goto bW
	}
	be = bd
bX:
	fz = m.G1
	if fz == 0 {
		goto bY
	}
	cz = an
bZ:
	ao = cz
g:
	fC = m.G1
	if fC == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fM = m.G1
	if fM == 1 {
		d = o
		e = R
		f = u
		g = l
		h = 3
		goto a
	}
	bg = bf
	goto bN
bO:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 8
	fh = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(cs)))
	fj = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = fj
	cu = fi
	goto bP
b1:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = an
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bd
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	bf = 0
	goto h
bQ:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cv = fq
	goto bR
bS:
	fs = *(*int32)(unsafe.Add(a, _consts[9]))
	am = fs
	goto bT
bU:
	if am != 0 {
		ao = am
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	if !(0 <= bb) {
		bd = bb
		an = 0
		goto bV
	}
	cw = bb & 16777215
	fu = *(*int32)(unsafe.Add(a, _consts[11]))
	if cw < fu {
		goto b2
	}
	bc = 0
b3:
	*(*int32)(unsafe.Add(a, _consts[9])) = bc
	bf = bc
	goto h
b2:
	fv = *(*int32)(unsafe.Add(a, uint32(cw<<4)+uint32(_consts[12])))
	bc = fv
	goto b3
bW:
	m.StepsLeft = b - 1
	fx = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto b1
	}
	be = fx
	goto bX
bY:
	if be < 0 {
		ao = an
		goto g
	}
	cy = be & 16777215
	fA = *(*int32)(unsafe.Add(a, _consts[11]))
	if fA <= cy {
		ao = 0
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cy<<4)+uint32(_consts[12])))
	cz = fB
	goto bZ
b0:
	bf = ao
	goto h
ab:
	m.StepsLeft = b - 1
	fP = Fn1849(m, o)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		d = o
		e = bh
		f = u
		g = l
		h = 4
		goto a
	}
	S = fP
	goto ac
ad:
	cB = fR
	goto ae
af:
	cC = 2
	cD = 0
	fT = m.G1
	if fT == cC {
		goto b4
	}
	ap = 16915373
	bj = cC
	cE = cD
b5:
	f1 = m.G1
	if f1 == 2 {
		goto b6
	}
	cF = cD
b7:
	f8 = m.G1
	if f8 == 0 {
		goto b8
	}
	bk = cE
b9:
	ga = m.G1
	cG = 0
	if base.B2i32(ga == cG)|base.B2i32(cF == cG) != 0 {
		goto ca
	}
	cI = ap
cb:
	gd = m.G1
	if gd == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gn = m.G1
	if gn == 1 {
		d = o
		e = S
		f = u
		g = l
		h = 5
		goto a
	}
	aq = cJ
	goto ag
b4:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bi)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ap = fY
	bj = fZ
	cE = f0
	goto b5
cd:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cH
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ap
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cJ = 0
	goto r
b6:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cF = f7
	goto b7
b8:
	f9 = *(*int32)(unsafe.Add(a, _consts[13]))
	bk = f9
	goto b9
ca:
	cH = 0
	m.StepsLeft = b - 1
	gb = Fn5826(m, bk, ap, bj, cH)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto cd
	}
	cI = gb
	goto cb
cc:
	cJ = cI
	goto r
ah:
	bm = 0
	gq = m.G1
	if gq == 2 {
		goto ce
	}
	bo = aq
	r = o
	cK = bm
cf:
	gy = m.G1
	if gy == 2 {
		goto cg
	}
	bp = bm
ch:
	gF = m.G1
	if gF == 0 {
		goto ci
	}
	cL = bm
	ar = cK
cj:
	gH = m.G1
	if gH == 0 {
		goto ck
	}
cl:
	gJ = m.G1
	cM = 0
	if base.B2i32(gJ == cM)|base.B2i32(bp == cM) != 0 {
		goto cm
	}
	br = r
cn:
	gM = m.G1
	if gM == 0 {
		goto co
	}
cp:
	as = br
cq:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(bp == 1) != 0 {
		goto cr
	}
	cO = as
cs:
	gQ = m.G1
	if gQ == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g0 = m.G1
	if g0 == 1 {
		d = o
		e = aq
		f = u
		g = l
		h = 6
		goto a
	}
	bt = cR
	goto ai
ce:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	gw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = gv
	r = gw
	cK = gx
	goto cf
t:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = cQ
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = ar
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cR = 0
	goto s
cg:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	bp = gE
	goto ch
ci:
	gG = m.G0
	bq = gG - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = r
	cL = base.B2i32(r == 0)
	ar = bq
	goto cj
ck:
	if cL != 0 {
		goto u
	}
	if r&3 != 0 {
		goto u
	}
	gI = *(*int32)(unsafe.Add(a, uint32(r)))
	if gI&31 == 5 {
		as = r
		goto cq
	}
u:
	goto cl
cm:
	m.StepsLeft = b - 1
	gK = Fn4368(m, r, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cP = r
		cQ = 0
		goto t
	}
	br = gK
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = br
	goto cp
cr:
	m.StepsLeft = b - 1
	gO = Fn5907(m, bo, as)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gP = m.G1
	if gP == cN {
		cP = as
		cQ = cN
		goto t
	}
	cO = gO
	goto cs
ct:
	m.G0 = ar + 16
	cR = cO
	goto s
aj:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bt
	at = q + 4
	au = q + 12
	av = q + 8
	aw = q + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3340(m, at, 0, 2, au, av, aw)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		d = at
		e = au
		f = av
		g = aw
		h = 7
		goto a
	}
	goto am
an:
	g5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cS = g5
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = bw & 2048
	if bx != 0 {
		G = bw
		H = n
		I = bx
		J = y
		goto c
	}
	T = base.B2i32(bw&16415 != 16389)
	D = bx
	goto aq
ar:
	cT = g7
	goto as
at:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(c == 8) != 0 {
		goto cu
	}
cv:
	goto au
cu:
	m.StepsLeft = b - 1
	Fn5838(m, k)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		d = T
		e = n
		f = D
		g = y
		h = 8
		goto a
	}
	goto cv
av:
	ax = 0
	hb = m.G1
	if hb == 2 {
		goto cw
	}
	v = k
	E = 17277756
	U = ax
	cU = ax
cx:
	hk = m.G1
	if hk == 2 {
		goto cy
	}
	by = ax
cz:
	hr = m.G1
	if hr != 0 {
		goto cA
	}
	F = base.B2i32(v == 0)
cB:
	hs = m.G1
	if hs == 0 {
		goto cC
	}
	cX = ax
	az = U
	aA = F
cD:
	hu = m.G1
	if hu == 0 {
		goto cE
	}
cF:
	hv = m.G1
	cZ = 0
	if base.B2i32(hv == cZ)|base.B2i32(by == cZ) != 0 {
		goto cG
	}
cH:
	hx = m.G1
	if hx == 0 {
		goto cI
	}
cJ:
	hy = m.G1
	if hy == 0 {
		goto cK
	}
	aB = az
	aC = aA
i:
	hA = m.G1
	if hA == 0 {
		goto cL
	}
	bA = E
cM:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(by == 1) != 0 {
		goto cN
	}
cO:
	hE = m.G1
	if hE == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hO = m.G1
	if hO == 1 {
		d = T
		e = n
		f = D
		g = y
		h = 9
		goto a
	}
	p = c7
	goto aw
cw:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(ay)))
	hh = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	v = hg
	E = hh
	U = hj
	cU = hi
	goto cx
w:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = c6
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c4
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 16
	c7 = 0
	goto v
cy:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	by = hq
	goto cz
cA:
	F = cU
	goto cB
cC:
	if F != 0 {
		aB = U
		aC = F
		goto i
	}
	if v&3 != 0 {
		aB = U
		aC = F
		goto i
	}
	ht = *(*int32)(unsafe.Add(a, uint32(v)))
	if ht&31 != 12 {
		aB = U
		aC = F
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cW = cV & -2
	cX = cW
	az = cV
	aA = cW
	goto cD
cE:
	bz = cX
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == bz {
		goto cJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bz+52)))
	if cY != 0 {
		bz = cY
		goto cQ
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn2295(m, aA, E)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		c3 = E
		c4 = az
		c5 = aA
		c6 = 0
		goto w
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	c0 = v + 20
	if az&1 != 0 {
		goto cR
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = hz
cS:
	c7 = c1
	goto v
cR:
	c1 = c0
	goto cS
cL:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = hB
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn2296(m, v, bA)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hD = m.G1
	if hD == c2 {
		c3 = bA
		c4 = aB
		c5 = aC
		c6 = c2
		goto w
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if p == 0 {
		dk = p
		bK = n
		bL = D
		bM = y
		goto aS
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if aE&196608 == 0 {
		bN = p
		aP = n
		aQ = D
		aR = aE
		goto n
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(hQ)+16))
	if bB&3 == 0 {
		bN = p
		aP = n
		aQ = bB
		aR = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	aF = base.B2i32(bB&2 == 0)
	aG = aE
	goto ay
az:
	if aF != 0 {
		Y = p
		goto b
	}
	if aG&131072 == 0 {
		Y = p
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if V == 2 {
		Y = V
		goto b
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if hS&64 != 0 {
		Y = V
		goto b
	}
	aH = V
	goto aA
aB:
	hU = m.G1
	if hU == 2 {
		goto cT
	}
	W = aH
	X = n
cU:
	h1 = m.G1
	if h1 == 2 {
		goto cV
	}
	bC = 0
cW:
	h8 = m.G1
	if X != 0 {
		goto cX
	}
	c9 = 1
cY:
	if c9 != 0 {
		goto cZ
	}
	aI = W
c0:
	id = m.G1
	if id == 0 {
		goto c1
	}
	bE = X
c2:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(bC == 1) != 0 {
		goto c3
	}
	dd = aI
c4:
	ij = m.G1
	if ij == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	it = m.G1
	if it == 1 {
		d = aH
		e = n
		f = aF
		g = aG
		h = 10
		goto a
	}
	di = bF
	goto aC
cT:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 8
	hY = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	h0 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	W = hZ
	X = h0
	goto cU
x:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = dg
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = de
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = df
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	bF = 0
	goto j
cV:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	bC = h7
	goto cW
cX:
	c9 = h8
	goto cY
cZ:
	h9 = m.G1
	da = 0
	if base.B2i32(h9 == da)|base.B2i32(bC == da) != 0 {
		goto c6
	}
	bD = W
c7:
	ic = m.G1
	if ic == 0 {
		goto c8
	}
	aI = bD
	goto c0
c6:
	db = 0
	m.StepsLeft = b - 1
	ia = Fn1872(m, W, db)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		de = W
		df = X
		dg = db
		goto x
	}
	bD = ia
	goto c7
c8:
	bF = bD
	goto j
c1:
	ie = *(*int32)(unsafe.Add(a, uint32(X+68)))
	bE = ie & 16777215
	goto c2
c3:
	m.StepsLeft = b - 1
	ih = Fn1872(m, aI, bE)
	a = m.M
	b = m.StepsLeft
	dc = 1
	ii = m.G1
	if ii == dc {
		de = aI
		df = bE
		dg = dc
		goto x
	}
	dd = ih
	goto c4
c5:
	bF = dd
	goto j
aD:
	m.G0 = q + 32
	m.StepsLeft = b
	return k
aE:
	m.StepsLeft = b - 1
	Fn2379(m, k)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		d = G
		e = H
		f = I
		g = J
		h = 11
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	iz = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = iz
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2269(m, aJ, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		d = aJ
		e = bG
		f = bH
		g = bI
		h = 12
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	iE = *(*int32)(unsafe.Add(a, _consts[14]))
	aN = iE
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2269(m, aN, 16834159, 0)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		d = aN
		e = aK
		f = aL
		g = aM
		h = 13
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	iJ = *(*int32)(unsafe.Add(a, _consts[14]))
	aO = iJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2269(m, aO, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		d = aO
		e = bK
		f = bL
		g = bM
		h = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	iO = *(*int32)(unsafe.Add(a, _consts[14]))
	aS = iO
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2269(m, aS, 16834159, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		d = aS
		e = aP
		f = aQ
		g = aR
		h = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dl = 1
	m.StepsLeft = b - 1
	Fn6875(m, Z, dl, 2)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == dl {
		d = Z
		e = aT
		f = aU
		g = aV
		h = 16
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bU, bV, bW, bX, bY, t, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, y, f, i, a0, a1, V, a2, aF, W, X, b9, ca, cb, cc, cd int32
	var ce, cf, g, cg, ch, a3, a4, F, aG, u, ci, a5, cj, a6, a7, a8 int32
	var ck, Y, Z, cl, a9, cm, cn, aa, co, ba, bb, aH, cp, bc, bd, be int32
	var bf, bg, D, A, aI, d, v, e, cq, bh, cr, G, B, E, cs, bi int32
	var bj, ct, bk, bl, aJ, ab, ac, bm, h, cu, H, bn, aK, aL, aM, cv int32
	var bo, cw, cx, bp, bq, cy, br, cz, ad, aN, bs, bt, c, I, ae, J int32
	var w, cA, cB, cC, C, cD, cE, af, cF, ag, ah, cG, cH, cI, bu, bv int32
	var ai, cJ, cK, aj, cL, ak, cM, cN, cO, cP, cQ, cR, bw, cS, cT, al int32
	var aO, cU, cV, cW, cX, cY, cZ, c0, c1, bx, by, c2, c3, bz, c4, c5 int32
	var c6, c7, c8, c9, da, bA, db, dc, dd, bB, de, K, df, dg, dh, di int32
	var dj, dk, am, an, ao, dl, dm, dn, aP, do, dp, ap, aq, ar, as, dq int32
	var dr, at, ds, aQ, dt, du, dv, dw, dx, au, dy, dz, dA, dB, aR, av int32
	var bC, bD, dC, dD, dE, dF, dG, dH, dI, bE, dJ, dK, aS, bF, aT, aU int32
	var dL, bG, bH, dM, dN, bI, dO, dP, dQ, dR, dS, dT, dU, aw, dV, dW int32
	var dX, bJ, dY, aV, dZ, ax, d0, bK, aW, d1, d2, d3, bL, bM, d4, L int32
	var ay, az, aA, aB, aC, aD, aE, d5, bN, d6, d7, N, O, P, Q, R int32
	var S, T, U, d8, d9, ea, aX, bO, aY, bP, bQ, bR, bS, bT, eb, ec int32
	var aZ, ed, ee, ef, j, k, l, n, o, p, q, r, s, eg, eh, ei int32
	var ej, ek, el, x, em, en, eo int32
	z = 0
	bU = m.G1
	if bU == 2 {
		goto g
	}
	y = l0
	f = l1
	i = l2
	a0 = z
	a1 = z
	V = z
	a2 = z
	aF = z
	W = z
	X = z
h:
	b9 = m.G1
	if b9 == 2 {
		goto i
	}
	g = z
j:
	cg = m.G1
	if cg == 0 {
		goto k
	}
	F = a0
	aG = a1
	u = a2
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	Y = aG
	Z = aF
n:
	cl = m.G1
	a9 = 0
	if base.B2i32(cl == a9)|base.B2i32(g == a9) != 0 {
		goto o
	}
	aa = V
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	bc = y
	bd = F
	be = Y
	bf = Z
	bg = W
r:
	D = bc
	A = bd
	aI = be
	d = aa
	v = bf
	e = bg
c:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	aJ = D
	ab = f
	ac = A
	bm = aI
	h = X
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	aL = aJ
	aM = bm
v:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	bp = aL
	bq = aM
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	c = bp
	I = ab
	ae = ac
	J = bq
	w = v
B:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	C = ae
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	af = I
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	ag = af
	ah = J
H:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	bu = ag
J:
	bv = bu
	ai = ah
K:
	cJ = m.G1
	if cJ == 0 {
		goto L
	}
	aj = bv
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	ak = aj
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	K = d
Q:
	df = m.G1
	if df == 0 {
		goto R
	}
	am = ak
	an = C
	ao = ai
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	aP = am
U:
	do = m.G1
	if do == 0 {
		goto V
	}
W:
	ap = aP
	aq = an
	ar = ao
	as = K
X:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
	at = c
Z:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	aV = at
ab:
	dZ = m.G1
	if dZ != 0 {
		goto ac
	}
	ax = base.B2i32(aV == 0)
ad:
	d0 = m.G1
	if d0 == 0 {
		goto ae
	}
	aW = ax
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	bL = aW
ah:
	bM = bL
ai:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
	L = bM
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = w
	aD = e
	aE = h
d:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
	N = L
	O = ay
	P = az
	Q = aA
	R = aB
	S = aC
	T = aD
	U = aE
b:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	ea = m.G1
	if ea == 0 {
		goto ap
	}
	aX = N
	bO = O
	aY = P
	bP = Q
	bQ = R
	bR = S
	bS = T
	bT = U
aq:
	eb = m.G1
	if eb == 0 {
		goto ar
	}
	aZ = aX
as:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 10) != 0 {
		goto at
	}
au:
	ef = m.G1
	if ef == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 40
	bY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	y = bZ
	f = b8
	i = b0
	a0 = b1
	a1 = b2
	V = b3
	a2 = b4
	aF = b5
	W = b6
	X = b7
	goto h
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = s
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 40
	m.StepsLeft = b
	return 0
i:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto j
k:
	ch = m.G0
	a3 = ch - 16
	m.G0 = a3
	a4 = 1
	F = a4
	aG = base.B2i32(a4 < y)
	u = a3
	goto l
m:
	if aG != 0 {
		a8 = 2
		ck = *(*int32)(unsafe.Add(a, uint32(y<<(uint(a8)%32)+f-4)))
		Y = ck
		Z = a8
		goto n
	}
	a5 = base.B2i32(y != 1)
	if y != 1 {
		L = y
		ay = f
		az = F
		aA = a5
		aB = V
		aC = aF
		aD = W
		aE = X
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = 1
	a7 = 2
	D = a6
	A = a6
	aI = a5
	d = a7
	v = a7
	e = cj
	goto c
o:
	m.StepsLeft = b - 1
	cm = Fn4369(m, Y, 8, 16842449, 16841985)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		j = y
		k = f
		l = F
		n = Y
		o = V
		p = Z
		q = W
		r = X
		s = 0
		goto a
	}
	aa = cm
	goto p
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = y - base.B2i32(aa != 2)
	aH = base.B2i32(bb != 1)
	if aH != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
		bc = bb
		bd = 2
		be = aH
		bf = cp
		bg = ba
		goto r
	}
	D = 1
	A = F
	aI = aH
	d = aa
	v = Z
	e = ba
	goto c
s:
	if uint32(D) <= uint32(A) {
		goto aw
	}
	bh = A << 2
	cr = *(*int32)(unsafe.Add(a, uint32(bh+f)))
	G = bh
	B = A + 1
	E = cr
ax:
	if D != B {
		L = D
		ay = f
		az = G
		aA = B
		aB = d
		aC = v
		aD = e
		aE = E
		goto d
	}
	cs = base.B2i32(i == 0)
	if i == 0 {
		N = cs
		O = f
		P = G
		Q = B
		R = d
		S = v
		T = e
		U = E
		goto b
	}
	bi = i & 3
	if bi != 0 {
		N = bi
		O = f
		P = G
		Q = B
		R = d
		S = v
		T = e
		U = E
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = base.B2i32(bj&31 != 12)
	if bj&31 != 12 {
		N = ct
		O = f
		P = G
		Q = B
		R = d
		S = v
		T = e
		U = E
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bl = bk & -2
	aJ = bl
	ab = bl
	ac = bk
	bm = B
	h = E
	goto t
aw:
	G = A
	B = A
	E = 2
	goto ax
u:
	H = aJ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = base.B2i32(H == 17885072)
	if H == 17885072 {
		bp = H
		bq = bn
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if aK != 0 {
		H = aK
		goto ay
	}
	aL = aK
	aM = bn
	goto v
w:
	m.StepsLeft = b - 1
	Fn2295(m, ab, 17885072)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cw = m.G1
	if cw == bo {
		j = aL
		k = ab
		l = ac
		n = aM
		o = d
		p = v
		q = e
		r = h
		s = bo
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	br = i + 20
	if ac&1 == 0 {
		goto az
	}
	ad = br
aA:
	if v == 2 {
		goto aB
	}
	aN = v >> 1
aC:
	*(*int32)(unsafe.Add(a, uint32(ad)+84)) = aN
	bs = h >> 1
	if h != 2 {
		goto aD
	}
	bt = 0
aE:
	c = ad
	I = bt
	ae = aN
	J = bs
	w = ad + 20
	goto B
az:
	cz = *(*int32)(unsafe.Add(a, uint32(br)))
	ad = cz
	goto aA
aB:
	aN = -1
	goto aC
aD:
	bt = bs
	goto aE
C:
	m.StepsLeft = b - 1
	cB = Fn1149(m, w, ae, -15, 8, I, 16919718, 56)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		j = c
		k = I
		l = ae
		n = J
		o = d
		p = w
		q = e
		r = h
		s = 2
		goto a
	}
	C = cB
	goto D
E:
	if C != 0 {
		aX = c
		bO = I
		aY = C
		bP = J
		bQ = d
		bR = w
		bS = e
		bT = h
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cE | 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	af = base.B2i32(d == 2)
	goto F
G:
	if af != 0 {
		bv = af
		ai = J
		goto K
	}
	ag = c + 136
	ah = c + 132
	goto H
I:
	m.StepsLeft = b - 1
	cH = Fn3338(m, d, ah, ag, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = c
		k = ag
		l = C
		n = ah
		o = d
		p = w
		q = e
		r = h
		s = 3
		goto a
	}
	bu = cH
	goto J
L:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aj = base.B2i32(cK == 0)
	goto M
N:
	if aj != 0 {
		ap = aj
		aq = C
		ar = ai
		as = d
		goto X
	}
	ak = u + 12
	goto O
P:
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	al = d
	aO = ak
aG:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto aH
	}
	bx = 0
aI:
	if base.B2i32(cU == 0)|base.B2i32(bx == 0) != 0 {
		goto aJ
	}
	bz = al
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	de = m.G1
	if de == 1 {
		j = c
		k = ak
		l = C
		n = ai
		o = d
		p = w
		q = e
		r = h
		s = 4
		goto a
	}
	K = bB
	goto Q
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bw)))
	cT = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	al = cS
	aO = cT
	goto aG
aM:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = by
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = al
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aO
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bB = 0
	goto e
aH:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bx = c1
	goto aI
aJ:
	by = 0
	m.StepsLeft = b - 1
	c2 = Fn6632(m, al, aO, by)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aM
	}
	bz = c2
	goto aK
aL:
	bB = bz
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = K
	dg = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	di = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	am = dk
	an = dh
	ao = dj
	goto S
T:
	m.StepsLeft = b - 1
	dm = Fn6634(m, an, ao, K, am)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = c
		k = am
		l = an
		n = ao
		o = K
		p = w
		q = e
		r = h
		s = 5
		goto a
	}
	aP = dm
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aP
	dp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dp
	goto W
Y:
	dr = *(*int32)(unsafe.Add(a, _consts[15]))
	at = dr
	goto Z
aa:
	aQ = 0
	dt = m.G1
	if dt == 2 {
		goto aN
	}
	aR = e
	av = at
	bC = aQ
	bD = aQ
aO:
	dC = m.G1
	if dC == 2 {
		goto aP
	}
	bE = aQ
aQ:
	dJ = m.G1
	if dJ == 0 {
		goto aR
	}
	aT = bC
	aU = bD
aS:
	dL = m.G1
	bG = 0
	if base.B2i32(dL == bG)|base.B2i32(bE == bG) != 0 {
		goto aT
	}
	bI = av
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dY = m.G1
	if dY == 1 {
		j = at
		k = ap
		l = aq
		n = ar
		o = as
		p = w
		q = e
		r = h
		s = 6
		goto a
	}
	aV = bJ
	goto ab
aN:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aR = dy
	av = dz
	bC = dB
	bD = dA
	goto aO
aW:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = aT
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bJ = 0
	goto f
aP:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bE = dI
	goto aQ
aR:
	dK = m.G0
	aS = dK - 16
	m.G0 = aS
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bF
	aT = bF
	aU = aS
	goto aS
aT:
	bH = 0
	m.StepsLeft = b - 1
	dM = Fn6909(m, aT, aR, av, bH)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aW
	}
	bI = dM
	goto aU
aV:
	m.G0 = aU + 16
	bJ = bI
	goto f
ac:
	ax = aV
	goto ad
ae:
	if ax != 0 {
		bM = ax
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	aW = bK
	goto af
ag:
	m.StepsLeft = b - 1
	d2 = Fn2422(m, 857, i, 0, 2, u)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		j = aW
		k = ap
		l = aq
		n = ar
		o = as
		p = w
		q = e
		r = h
		s = 7
		goto a
	}
	bL = d2
	goto ah
aj:
	m.G0 = u + 16
	m.StepsLeft = b
	return i
ak:
	bN = 1
	m.StepsLeft = b - 1
	Fn6875(m, L, bN, 3)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bN {
		j = L
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2296(m, i, 16860675)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		j = N
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ec = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = ec
	goto as
at:
	m.StepsLeft = b - 1
	Fn1268(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aZ
		k = bO
		l = aY
		n = bP
		o = bQ
		p = bR
		q = bS
		r = bT
		s = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dk, dl, dm, dn, do, k, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, e, l, c, b2, a3, a4, a5, b3, b4, aw, h, dA, dB, dC int32
	var dD, dE, dF, dG, n, dH, dI, b5, ax, ae, V, dJ, a6, b6, dK, b7 int32
	var a7, b8, dL, b9, ca, ay, a8, af, ag, dM, cb, a9, dN, dO, dP, dQ int32
	var dR, cc, dS, dT, W, cd, dU, dV, dW, dX, dY, dZ, d0, ba, d1, ce int32
	var az, cf, d2, aA, d3, cg, d4, d5, bb, d6, ah, ch, d7, d8, bc, d9 int32
	var ea, ci, eb, cj, ec, ck, cl, cm, ed, ee, ef, eg, eh, ei, cn, ej int32
	var ek, el, bd, em, aB, en, co, cp, be, bf, cq, eo, bg, bh, cr, aC int32
	var bi, bj, bk, ep, eq, cs, ct, cu, aD, X, aE, f, g, i, er, cv int32
	var es, cw, bl, cx, et, eu, ai, q, ev, ew, bm, cy, ex, cz, ey, ez int32
	var aF, cA, cB, cC, eA, cD, cE, aG, aj, eB, bn, eC, eD, eE, eF, eG int32
	var Y, eH, eI, eJ, eK, eL, eM, aH, bo, bp, bq, br, cF, eN, eO, eP int32
	var eQ, eR, eS, eT, cG, eU, eV, bs, eW, cH, eX, eY, cI, eZ, e0, e1 int32
	var e2, e3, e4, e5, Z, e6, e7, e8, cJ, cK, e9, bt, fa, aI, aa, aJ int32
	var fb, cL, bu, fc, ak, fd, fe, ff, fg, fh, al, fi, fj, fk, fl, fm int32
	var am, ab, cM, cN, bv, fn, fo, fp, fq, fr, fs, ft, aK, fu, fv, cO int32
	var fw, fx, bw, G, fy, aL, fz, cP, fA, fB, aM, fC, fD, aN, fE, fF int32
	var cQ, fG, bx, fH, fI, fJ, by, bz, bA, fK, cR, fL, fM, fN, bB, bC int32
	var bD, bE, bF, fO, fP, fQ, fR, fS, fT, an, fU, fV, fW, fX, bG, bH int32
	var K, H, fY, bI, aO, fZ, f0, ao, ap, f1, cS, f2, f3, f4, bJ, f5 int32
	var cT, f6, aP, f7, cU, f8, f9, cV, ga, aq, cW, aQ, bK, ac, gb, gc int32
	var gd, ge, cX, ad, gf, gg, cY, gh, aR, aS, gi, L, ar, as, gj, cZ int32
	var c0, c1, j, r, d, I, E, c2, o, c3, gk, aT, c4, gl, gm, c5 int32
	var gn, at, F, gp, c6, gq, gr, gs, bL, gt, bM, aU, gu, gv, gw, aV int32
	var gx, c7, c8, au, gy, c9, aW, gz, bN, gA, gB, gC, gD, gE, bO, gF int32
	var gG, gH, av, da, db, gI, gJ, gK, gL, gM, gN, gO, dc, gP, dd, gQ int32
	var aX, aY, gR, de, bP, gS, gT, N, gU, bQ, df, gV, dg, dh, gW, gX int32
	var gY, gZ, g0, g1, bR, g2, g3, g4, di, g5, bS, g6, aZ, a0, a1, g7 int32
	var O, J, P, Q, R, S, T, U, g8, bT, bU, bV, a2, bW, bX, bY int32
	var bZ, b0, b1, g9, dj, ha, hb, s, t, u, v, w, x, y, z, A int32
	var B, C, hc, hd, he, hf, hg, hh, p, hi, hj, hk int32
	_ = fL
	D = 0
	dk = m.G1
	if dk == 2 {
		goto q
	}
	e = l0
	l = l1
	c = l2
	b2 = D
	a3 = D
	a4 = D
	a5 = D
	b3 = D
	b4 = D
	aw = D
	h = D
r:
	dA = m.G1
	if dA == 2 {
		goto s
	}
	n = D
t:
	dH = m.G1
	if dH == 0 {
		goto u
	}
	ax = b2
	ae = b3
	V = b4
v:
	dJ = m.G1
	if dJ == 0 {
		goto w
	}
	ay = ax
	a8 = a3
	af = a4
	ag = a5
x:
	dM = m.G1
	cb = 0
	if base.B2i32(dM == cb)|base.B2i32(n == cb) != 0 {
		goto y
	}
	aB = a8
z:
	en = m.G1
	if en == 0 {
		goto A
	}
	cp = ay
	be = aB
	bf = af
	cq = ag
B:
	eo = m.G1
	if eo == 0 {
		goto C
	}
	aC = cp
	bi = be
	bj = bf
	bk = cq
f:
	ep = m.G1
	if ep != 0 {
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = 0
	ct = eq
	cu = base.B2i32(aC == 1)
E:
	aD = aC
	X = bi
	aE = bk
	f = cs
	g = ct
	i = cu
g:
	er = m.G1
	if er == 0 {
		goto F
	}
	ai = aD
	q = aE
G:
	ev = m.G1
	if ev == 0 {
		goto H
	}
	aG = ai
	aj = X
I:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	bt = l
K:
	fa = m.G1
	if fa == 0 {
		O = e
		J = bt
		P = c
		Q = aG
		R = aj
		S = i
		T = q
		U = h
		goto b
	}
	aI = bt
	aa = aG
	aJ = aj
L:
	fb = m.G1
	if fb == 0 {
		goto M
	}
	bu = e
N:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
P:
	bG = bu
	bH = aI
	K = aa
	H = aJ
h:
	fY = m.G1
	if fY == 0 {
		goto Q
	}
	bI = bG
	aO = bH
R:
	fZ = m.G1
	if fZ == 0 {
		goto S
	}
	ao = bI
	ap = aO
T:
	f1 = m.G1
	if ap != 0 {
		goto U
	}
	cS = 1
V:
	if cS != 0 {
		goto W
	}
	cT = ap
X:
	f6 = m.G1
	if f6 != 0 {
		goto Y
	}
	aP = ae + 12
Z:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(n == 4) != 0 {
		goto aa
	}
	cV = aP
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	aQ = ao
	bK = cV
	ac = H
ad:
	gb = m.G1
	if gb|aQ == 0 {
		ad = ac >> 1
		goto ae
	}
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(n == 5) != 0 {
		goto af
	}
	cX = aQ
ag:
	ad = cX
ae:
	gf = m.G1
	if gf == 0 {
		goto ah
	}
	L = ad
	ar = bK
	as = ac
c:
	gj = m.G1
	if gj == 0 {
		goto ai
	}
	c0 = ar
	c1 = as
	j = q
	r = h
aj:
	d = L
	I = c0
	E = c
	c2 = K
	o = c1
	c3 = i
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = m.G1
	if gk == 0 {
		goto al
	}
	at = c2
	F = c3
am:
	gp = m.G1
	if F != 0 {
		goto an
	}
	c6 = 1
ao:
	if c6 != 0 {
		goto ap
	}
	aU = at
aq:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(n == 7) != 0 {
		goto ar
	}
	aV = aU
as:
	gx = m.G1
	if gx == 0 {
		goto at
	}
	c8 = aV
au:
	au = c8
av:
	gy = m.G1
	if gy == 0 {
		goto aw
	}
	aW = E
ax:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(n == 8) != 0 {
		goto ay
	}
	bS = I
az:
	g6 = m.G1
	if g6 == 0 {
		O = d
		J = bS
		P = aW
		Q = au
		R = o
		S = F
		T = j
		U = r
		goto b
	}
	aZ = bS
	a0 = aW
	a1 = au
i:
	g7 = m.G1
	if g7 == 0 {
		goto aA
	}
	O = d
	J = aZ
	P = a0
	Q = a1
	R = o
	S = F
	T = j
	U = r
b:
	g8 = m.G1
	if g8 == 0 {
		goto aB
	}
	bT = O
	bU = J
	bV = P
	a2 = Q
	bW = R
	bX = S
	bY = T
	bZ = f
	b0 = g
	b1 = U
j:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(n == 9) != 0 {
		goto aC
	}
aD:
	hb = m.G1
	if hb == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 44
	do = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+20))
	du = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = dp
	l = dz
	c = dq
	b2 = dr
	a3 = ds
	a4 = dt
	a5 = du
	b3 = dv
	b4 = dw
	aw = dx
	h = dy
	goto r
a:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = C
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = B
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 44
	m.StepsLeft = b
	return 0
s:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	n = dG
	goto t
u:
	dI = m.G0
	b5 = dI - 16
	m.G0 = b5
	ax = base.B2i32(e <= 0)
	ae = b5
	V = 1
	goto v
w:
	if ax != 0 {
		cp = ax
		be = a3
		bf = a4
		cq = a5
		goto B
	}
	a6 = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(e<<(uint(a6)%32)+l-4)))
	dK = m.G0
	b7 = 16
	a7 = dK - b7
	m.G0 = a7
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b8
	dL = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	m.StepsLeft = b - 1
	b9 = Fn6861(m, dL)
	a = m.M
	b = m.StepsLeft
	m.G0 = a7 + b7
	ca = base.B2i32(b9 == 0)
	if b9 == 0 {
		aC = e
		bi = a6
		bj = b6
		bk = ca
		goto f
	}
	ay = e
	a8 = a6
	af = b6
	ag = ca
	goto x
y:
	a9 = 0
	dN = m.G1
	if dN == 2 {
		goto aF
	}
	W = af
	cd = a9
aG:
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	ba = a9
aI:
	d1 = m.G1
	if d1 == 0 {
		goto aJ
	}
	az = cd
	cf = a9
aK:
	d2 = m.G1
	if d2 == 0 {
		goto aL
	}
	aA = az
aM:
	d3 = m.G1
	cg = 0
	if base.B2i32(d3 == cg)|base.B2i32(ba == cg) != 0 {
		goto aN
	}
	bb = W
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	ah = bb
	ch = aA
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	bc = ch
aS:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ba == 1) != 0 {
		goto aT
	}
	cj = ah
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		s = e
		t = l
		u = c
		v = ay
		w = a8
		x = af
		y = ag
		z = V
		A = aw
		B = h
		C = 0
		goto a
	}
	aB = bd
	goto z
aF:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(cc)))
	dT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	W = dS
	cd = dT
	goto aG
k:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cm
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ck
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bd = 0
	goto d
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ba = d0
	goto aI
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	az = ce
	cf = ce & 32768
	goto aK
aL:
	if cf != 0 {
		ah = W
		ch = az
		goto aQ
	}
	aA = int32(uint32(az)>>16) & 15
	goto aM
aN:
	m.StepsLeft = b - 1
	d4 = Fn3019(m, W, aA)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		ck = W
		cl = aA
		cm = 0
		goto k
	}
	bb = d4
	goto aO
aP:
	bd = bb
	goto d
aR:
	d8 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	bc = d8
	goto aS
aT:
	m.StepsLeft = b - 1
	ea = Fn3019(m, ah, bc)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eb = m.G1
	if eb == ci {
		ck = ah
		cl = bc
		cm = ci
		goto k
	}
	cj = ea
	goto aU
aV:
	bd = cj
	goto d
A:
	co = ay - 1
	if co != 0 {
		aC = co
		bi = aB
		bj = af
		bk = ag
		goto f
	}
	aD = 0
	X = aB
	aE = ag
	f = V
	g = 2
	i = 1
	goto g
C:
	bg = 0
	bh = base.B2i32(bg <= e)
	if bh != bg {
		cr = 2
		aD = bg
		X = cr
		aE = bh
		f = V
		g = cr
		i = 1
		goto g
	}
	bT = e
	bU = l
	bV = c
	a2 = e
	bW = be
	bX = bf
	bY = bh
	bZ = V
	b0 = aw
	b1 = h
	goto j
D:
	cs = V
	ct = aw
	cu = bj
	goto E
F:
	if i == 0 {
		bT = e
		bU = l
		bV = c
		a2 = aD
		bW = X
		bX = i
		bY = aE
		bZ = f
		b0 = g
		b1 = h
		goto j
	}
	cv = 0
	es = m.G0
	cw = 16
	bl = es - cw
	m.G0 = bl
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cx
	et = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	m.StepsLeft = b - 1
	eu = Fn6862(m, et)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + cw
	ai = base.B2i32(eu != cv)
	q = base.B2i32(f == cv)
	goto G
H:
	if q != 0 {
		aI = l
		aa = ai
		aJ = X
		goto L
	}
	if ai != 0 {
		bG = e
		bH = l
		K = ai
		H = X
		goto h
	}
	ew = m.G0
	bm = ew - 16
	m.G0 = bm
	cy = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cy
	ex = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	m.StepsLeft = b - 1
	cz = Fn6879(m, ex)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		goto aW
	}
	aF = 0
aX:
	m.G0 = bm + 16
	cA = 0
	cB = base.B2i32(aF&1 == cA)
	if cB == cA {
		goto aY
	}
	m.StepsLeft = b - 1
	eA = Fn6218(m, aF)
	a = m.M
	b = m.StepsLeft
	cD = cB
	cE = eA
aZ:
	aG = cD
	aj = cE
	goto I
aW:
	ey = *(*int32)(unsafe.Add(a, uint32(cz+8)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+32)))
	aF = ez
	goto aX
aY:
	cC = aF << 8
	cD = cC
	cE = cC | 14
	goto aZ
J:
	bn = 0
	eC = m.G1
	if eC == 2 {
		goto a0
	}
	aH = c
	bo = aj
	bp = e
	bq = l
	br = bn
	cF = bn
a1:
	eN = m.G1
	if eN == 2 {
		goto a2
	}
	cG = bn
a3:
	eU = m.G1
	if eU == 0 {
		goto a4
	}
	bs = cF
a5:
	eW = m.G1
	cH = 0
	if base.B2i32(eW == cH)|base.B2i32(cG == cH) != 0 {
		goto a6
	}
	cI = aH
a7:
	eZ = m.G1
	if eZ == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cK = 1
	e9 = m.G1
	if e9 == cK {
		s = e
		t = l
		u = c
		v = aG
		w = aj
		x = i
		y = q
		z = f
		A = g
		B = h
		C = cK
		goto a
	}
	bt = cJ
	goto K
a0:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 24
	eG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aH = eH
	bo = eI
	bp = eJ
	bq = eK
	br = eL
	cF = eM
	goto a1
a9:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bs
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 24
	cJ = 0
	goto l
a2:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cG = eT
	goto a3
a4:
	m.StepsLeft = b - 1
	eV = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	bs = eV
	goto a5
a6:
	m.StepsLeft = b - 1
	eX = Fn2118(m, aH, bo, bp, bq, br, bs)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto a9
	}
	cI = eX
	goto a7
a8:
	cJ = cI
	goto l
M:
	cL = base.B2i32(aa == 0)
	if aa == 0 {
		bG = cL
		bH = aI
		K = aa
		H = aJ
		goto h
	}
	bu = cL
	goto N
O:
	ak = 0
	fd = m.G1
	if fd == 2 {
		goto ba
	}
	am = 16877429
	ab = ak
	cM = ak
	cN = ak
	bv = ak
bb:
	fn = m.G1
	if fn == 2 {
		goto bc
	}
	aK = ak
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	bw = cM
	G = cN
bf:
	fy = m.G1
	if fy == 0 {
		goto bg
	}
	aL = bw
bh:
	fz = m.G1
	cP = 0
	if base.B2i32(fz == cP)|base.B2i32(aK == cP) != 0 {
		goto bi
	}
	aM = aL
bj:
	fC = m.G1
	if fC == 0 {
		goto bk
	}
	aN = bv
bl:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aK == 1) != 0 {
		goto bm
	}
	bx = ab
bn:
	fH = m.G1
	if fH == 0 {
		goto bo
	}
	by = am
	bz = bx
	bA = aM
bp:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aK == 2) != 0 {
		goto bq
	}
m:
	fN = m.G1
	if fN == 0 {
		goto br
	}
n:
	fX = m.G1
	if fX == 1 {
		s = bu
		t = aI
		u = c
		v = aa
		w = aJ
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 2
		goto a
	}
	goto P
ba:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 20
	fh = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(al)))
	fj = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = fi
	ab = fm
	cM = fj
	cN = fk
	bv = fl
	goto bb
e:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bF
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bE
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	goto n
bc:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aK = ft
	goto bd
be:
	fv = m.G0
	cO = fv - 16
	m.G0 = cO
	m.StepsLeft = b - 1
	fw = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bw = base.B2i32(fx == 2)
	G = cO
	goto bf
bg:
	if bw != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	aL = G + 8
	goto bh
bi:
	m.StepsLeft = b - 1
	fA = Fn7102(m, aL)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bB = am
		bC = ab
		bD = aL
		bE = bv
		bF = 0
		goto e
	}
	aM = fA
	goto bj
bk:
	fD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = fD
	goto bl
bm:
	m.StepsLeft = b - 1
	fF = Fn2276(m, 0, aM, aN, am, ab)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fG = m.G1
	if fG == cQ {
		bB = am
		bC = ab
		bD = aM
		bE = aN
		bF = cQ
		goto e
	}
	bx = fF
	goto bn
bo:
	fI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bx
	fJ = *(*int32)(unsafe.Add(a, _consts[17]))
	by = fI
	bz = fJ
	bA = G + 12
	goto bp
bq:
	cR = 1
	m.StepsLeft = b - 1
	fL = Fn6986(m, by, bz, cR, bA)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == cR {
		bB = by
		bC = bz
		bD = bA
		bE = aN
		bF = 2
		goto e
	}
	goto m
br:
	m.G0 = G + 16
	goto n
Q:
	bI = 0
	aO = base.B2i32(H == 2)
	goto R
S:
	if aO != 0 {
		L = bI
		ar = aO
		as = H
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[18]))
	ao = 0
	ap = f0
	goto T
U:
	cS = f1
	goto V
W:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(n == 3) != 0 {
		goto bs
	}
	bJ = ap
bt:
	f5 = m.G1
	if f5 == 0 {
		goto bu
	}
bv:
	cT = bJ
	goto X
bs:
	m.StepsLeft = b - 1
	f3 = Fn6212(m, 16792768, 6)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		s = ao
		t = ap
		u = c
		v = K
		w = H
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 3
		goto a
	}
	bJ = f3
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[18])) = bJ
	goto bv
Y:
	aP = cT
	goto Z
aa:
	cU = 1
	m.StepsLeft = b - 1
	f8 = Fn1752(m, H, 18625200, cU, aP)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cU {
		s = ao
		t = aP
		u = c
		v = K
		w = H
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 4
		goto a
	}
	cV = f8
	goto ab
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	cW = base.B2i32(aq == 10)
	if aq == 10 {
		L = ao
		ar = cW
		as = aq
		goto c
	}
	aQ = base.B2i32(aq&1 == 0)
	bK = cW
	ac = aq
	goto ad
af:
	m.StepsLeft = b - 1
	gd = Fn4175(m, ac)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		s = aQ
		t = bK
		u = c
		v = K
		w = ac
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 5
		goto a
	}
	cX = gd
	goto ag
ah:
	gg = base.B2i32(0 <= ad)
	if 0 <= ad {
		L = ad
		ar = gg
		as = ac
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY&8192 != 0 {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = gh
bx:
	aS = aR + ad
	gi = base.B2i32(0 <= aS)
	if 0 <= aS {
		L = aS
		ar = gi
		as = aR
		goto c
	}
	O = aS
	J = 2
	P = c
	Q = K
	R = aR
	S = i
	T = q
	U = h
	goto b
bw:
	aR = int32(uint32(cY)>>15) & 127
	goto bx
ai:
	cZ = 1
	c0 = L<<(uint(cZ)%32) | cZ
	c1 = L << 2
	j = c + 12
	r = c + 20
	goto aj
al:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT&8192 == 0 {
		goto by
	}
	if d < int32(uint32(aT)>>15)&127 {
		c5 = j
		goto o
	}
	O = d
	J = 2
	P = E
	Q = j
	R = o
	S = aT
	T = j
	U = r
	goto b
o:
	gn = *(*int32)(unsafe.Add(a, uint32(c5+o)))
	at = gn
	F = base.B2i32(f == 0)
	goto am
bz:
	gm = *(*int32)(unsafe.Add(a, uint32(r)))
	c5 = gm
	goto o
by:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	gl = base.B2i32(d < c4)
	if d < c4 {
		goto bz
	}
	O = d
	J = 2
	P = E
	Q = gl
	R = o
	S = aT
	T = j
	U = r
	goto b
an:
	c6 = gp
	goto ao
ap:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(n == 6) != 0 {
		goto bA
	}
	bL = at
bB:
	gt = m.G1
	if gt == 0 {
		goto bC
	}
	aU = bL
	goto aq
bA:
	m.StepsLeft = b - 1
	gr = Fn7050(m, at)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		s = d
		t = I
		u = E
		v = at
		w = o
		x = F
		y = j
		z = f
		A = g
		B = r
		C = 6
		goto a
	}
	bL = gr
	goto bB
bC:
	bM = bL & -3
	if bM != 0 {
		au = bM
		goto av
	}
	aZ = I
	a0 = E
	a1 = bM
	goto i
ar:
	m.StepsLeft = b - 1
	gv = Fn1399(m, aU, g)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		s = d
		t = I
		u = E
		v = aU
		w = o
		x = F
		y = j
		z = f
		A = g
		B = r
		C = 7
		goto a
	}
	aV = gv
	goto as
at:
	c7 = base.B2i32(aV == 0)
	if aV == 0 {
		aZ = I
		a0 = E
		a1 = c7
		goto i
	}
	c8 = c7
	goto au
aw:
	c9 = base.B2i32(0 <= d+1073741824)
	if 0 <= d+1073741824 {
		O = d
		J = I
		P = c9
		Q = au
		R = o
		S = F
		T = j
		U = r
		goto b
	}
	aW = c9
	goto ax
ay:
	bN = 0
	gA = m.G1
	if gA == 2 {
		goto bD
	}
	av = d
	da = bN
	db = bN
bE:
	gI = m.G1
	if gI == 2 {
		goto bF
	}
	dc = bN
bG:
	gP = m.G1
	if gP == 0 {
		goto bH
	}
	aX = da
	aY = db
bI:
	gR = m.G1
	de = 0
	if base.B2i32(gR == de)|base.B2i32(dc == de) != 0 {
		goto bJ
	}
	N = aX
bK:
	gU = m.G1
	if gU == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g5 = m.G1
	if g5 == 1 {
		s = d
		t = I
		u = aW
		v = au
		w = o
		x = F
		y = j
		z = f
		A = g
		B = r
		C = 8
		goto a
	}
	bS = di
	goto az
bD:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 12
	gE = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(bO)))
	gG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	av = gF
	da = gG
	db = gH
	goto bE
bM:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = av
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aY
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 12
	di = 0
	goto p
bF:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	dc = gO
	goto bG
bH:
	dd = av >> 31
	gQ = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = gQ
	aY = dd ^ av - dd
	goto bI
bJ:
	bP = 1
	m.StepsLeft = b - 1
	gS = Fn1529(m, aX, bP, bP)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == bP {
		goto bM
	}
	N = gS
	goto bK
bL:
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if bQ&16384 != 0 {
		goto bN
	}
	gV = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = aY
	dg = bQ
	dh = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = dh
	if av < 0 {
		goto bP
	}
bQ:
	di = N
	goto p
bN:
	df = bQ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(N))) = df
	dg = df
	dh = aY
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(N))) = dg & -8193
	goto bQ
aA:
	d = d + 1
	I = aZ + 2
	E = a0
	c2 = a1
	o = o + 4
	c3 = F
	goto ak
aB:
	m.G0 = ae + 16
	m.StepsLeft = b
	return J
aC:
	dj = 1
	m.StepsLeft = b - 1
	Fn6875(m, a2, 0, dj)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == dj {
		s = bT
		t = bU
		u = bV
		v = a2
		w = bW
		x = bX
		y = bY
		z = bZ
		A = b0
		B = b1
		C = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a8, a9, ba, bb, bc, i, bd, be, bf, bg, bh, c, d, D, Y int32
	var as, bi, bj, bk, bl, bm, bn, bo, t, bp, bq, at, Z, u, br, aa int32
	var ab, bs, bt, ac, E, F, ad, bu, au, h, av, aw, j, v, G, ax int32
	var ay, bv, k, ae, az, af, bw, bx, H, I, by, bz, J, K, L, ag int32
	var ah, bA, aA, g, ai, aj, bB, aB, p, w, aC, aD, ak, al, am, bC int32
	var bD, aE, aF, an, aG, ao, aH, bE, bF, aI, q, aJ, aK, aL, N, ap int32
	var aM, aN, aO, aP, aQ, aR, aq, x, bG, aS, bH, bI, O, bJ, bK, aT int32
	var bL, P, bM, bN, bO, y, bP, aU, z, A, bQ, bR, bS, ar, bT, aV int32
	var aW, aX, bU, bV, aY, aZ, a0, a1, bW, a2, f, bX, Q, R, S, bY int32
	var bZ, b0, b1, b2, b3, l, b4, b5, b6 int32
	var a3, b7, b8, B, C, e, a4, T, a5, b9, r, n, U, V, W, X float64
	var o, a6, a7 int64
	s = 0
	a3 = float64(0)
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	c = l0
	d = l1
	D = s
	Y = s
	as = s
	B = a3
	C = a3
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	t = s
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = s
	u = as
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	ay = Z
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	aq = d
	x = D
	r = B
	n = C
t:
	bG = m.G1
	aS = 0
	if base.B2i32(bG == aS)|base.B2i32(t == aS) != 0 {
		goto u
	}
	O = aq
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
	P = O
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	y = x
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	z = P
	A = y
	U = r
	V = n
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(t == 3) != 0 {
		goto B
	}
	ar = A
C:
	bT = m.G1
	if bT == 0 {
		f = ar
		goto a
	}
	aV = c
	aW = ar
	aX = Y
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	aY = aX
F:
	aZ = aW
	a0 = aY
G:
	if a0 != 0 {
		goto H
	}
	a1 = -1
I:
	bW = m.G1
	if bW != 0 {
		goto J
	}
	a2 = a1
K:
	f = a2
a:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*float64)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b8 = *(*float64)(unsafe.Add(a, uint32(i)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bd
	d = bh
	D = be
	Y = bf
	as = bg
	B = b7
	C = b8
	goto l
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = S
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 36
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
	t = bo
	goto n
o:
	bq = m.G0
	at = bq - 16
	m.G0 = at
	Z = base.B2i32(d&1 == 0)
	u = at
	goto p
q:
	if Z != 0 {
		ay = base.B2i32(d == 0)
		goto r
	}
	aa = 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&16384 != 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ac = bs
	E = bt
N:
	if E == 0 {
		G = aa
		goto g
	}
	F = ac + E<<2 - 4
	ad = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if bu != 0 {
		goto P
	}
	au = ad - 1
	if au != 0 {
		F = F - 4
		ad = au
		goto O
	}
	G = aa
g:
	if G < d {
		goto Q
	}
	if d < G {
		goto R
	}
	ax = 1
S:
	f = ax
	goto a
M:
	ac = c + 12
	E = int32(uint32(ab)>>15) & 511
	goto N
P:
	if ad != 1 {
		j = c
		v = F
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ab&8192 != 0 {
		goto T
	}
	if 1073741824 < uint32(h) {
		j = c
		v = h
		goto c
	}
	aw = 1
	j = aw - h<<(uint(aw)%32)
	v = h
c:
	if j&1 == 0 {
		aV = j
		aW = v
		aX = aa
		goto D
	}
	G = j
	goto g
T:
	if 1073741823 < uint32(h) {
		j = c
		v = h
		goto c
	}
	av = 1
	j = h<<(uint(av)%32) | av
	v = h
	goto c
Q:
	f = -1
	goto a
R:
	ax = 3
	goto S
s:
	if ay != 0 {
		z = d
		A = D
		U = B
		V = C
		goto e
	}
	if d&2 != 0 {
		z = d
		A = D
		U = B
		V = C
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	switch k&31 - 4 {
	case 0:
	default:
		z = d
		A = k
		U = B
		V = C
		goto e
	case 6:
		goto U
	}
	e = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if base.F64_ne(e, e) != 0 {
		goto V
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto W
	}
	N = u + 8
	o = base.I64_reinterpret_f64(e)
	ap = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	aM = ap - 1023
	if 1075 <= uint32(ap) {
		goto X
	}
	if uint32(ap) <= 1022 {
		goto Y
	}
	a6 = base.I64_extend_i32_u(aM)
	if o<<(uint(a6)%64)&4503599627370495 == 0 {
		goto Z
	}
	a7 = int64(-4503599627370496) >> (uint(a6) % 64) & o
	*(*int64)(unsafe.Add(a, uint32(N))) = a7
	a4 = base.F64_sub(e, base.F64_reinterpret_i64(a7))
aa:
	T = a4
f:
	aN = 0
	aO = base.B2i32(c&1 == aN)
	if aO == aN {
		goto ab
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	aq = aO
	x = k
	r = b9
	n = T
	goto t
U:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 8192
	af = ae & az
	if int32(uint32(af^k&az)>>13) != 0 {
		aZ = k
		a0 = af
		goto G
	}
	if ae&16384 == 0 {
		goto ac
	}
	H = c + 12
	I = int32(uint32(ae)>>15) & 511
ad:
	if k&16384 == 0 {
		goto ae
	}
	J = d + 12
	K = int32(uint32(k)>>15) & 511
af:
	L = 0
	if I == L {
		g = L
		goto h
	}
	ag = H + I<<2 - 4
	ah = I
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bA != 0 {
		g = ah
		goto h
	}
	aA = ah - 1
	if aA != 0 {
		ag = ag - 4
		ah = aA
		goto ag
	}
	g = 0
h:
	if K == 0 {
		p = L
		goto i
	}
	ai = K
	aj = J + K<<2 - 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB != 0 {
		goto ai
	}
	aB = ai - 1
	if aB != 0 {
		ai = aB
		aj = aj - 4
		goto ah
	}
	p = L
i:
	if uint32(g) < uint32(p) {
		goto aj
	}
	if uint32(p) < uint32(g) {
		goto ak
	}
	w = 0
	if g == w {
		an = w
		goto j
	}
	aC = 2
	aD = 4
	ak = w
	al = H + g<<(uint(aC)%32) - aD
	am = J + p<<(uint(aC)%32) - aD
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if bC != bD {
		an = ak
		goto j
	}
	aE = 4
	aF = ak + 1
	if g != aF {
		ak = aF
		al = al - aE
		am = am - aE
		goto al
	}
	q = w
d:
	if af != 0 {
		goto am
	}
	aJ = 0 - q
an:
	aK = 1
	f = aJ<<(uint(aK)%32) | aK
	goto a
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bw
	I = bx
	goto ad
ae:
	by = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = by
	K = bz
	goto af
ai:
	p = ai
	goto i
aj:
	q = -1
	goto d
ak:
	q = 1
	goto d
j:
	if an == g {
		q = w
		goto d
	}
	aG = -1
	ao = 2
	aH = (an ^ aG) << (uint(ao) % 32)
	bE = *(*int32)(unsafe.Add(a, uint32(aH+(H+g<<(uint(ao)%32)))))
	bF = *(*int32)(unsafe.Add(a, uint32(aH+(J+p<<(uint(ao)%32)))))
	if uint32(bE) < uint32(bF) {
		goto ao
	}
	aI = 1
ap:
	q = aI
	goto d
ao:
	aI = aG
	goto ap
am:
	aJ = q
	goto an
V:
	f = 2
	goto a
W:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aq
	}
	aL = 3
ar:
	f = aL
	goto a
aq:
	aL = -1
	goto ar
X:
	*(*float64)(unsafe.Add(a, uint32(N))) = e
	if base.B2i32(aM == 1024)&base.B2i32(o&4503599627370495 != 0) != 0 {
		a4 = e
		goto aa
	}
	T = base.F64_reinterpret_i64(o & int64(-9223372036854775807-1))
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(N))) = o & int64(-9223372036854775807-1)
	T = e
	goto f
Z:
	*(*float64)(unsafe.Add(a, uint32(N))) = e
	T = base.F64_reinterpret_i64(o & int64(-9223372036854775807-1))
	goto f
ab:
	aP = 1
	a5 = base.F64_convert_i32_s(c >> (uint(aP) % 32))
	if base.F64_gt(a5, e) != 0 {
		goto as
	}
	aQ = aP
at:
	if base.F64_gt(e, a5) != 0 {
		goto au
	}
	aR = aQ
av:
	f = aR
	goto a
as:
	aQ = 3
	goto at
au:
	aR = -1
	goto av
u:
	m.StepsLeft = b - 1
	bH = Fn1574(m, r)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		Q = aq
		R = x
		W = r
		X = n
		S = 0
		goto b
	}
	O = bH
	goto v
w:
	m.StepsLeft = b - 1
	bK = Fn1544(m, O)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bL = m.G1
	if bL == aT {
		Q = O
		R = x
		W = r
		X = n
		S = aT
		goto b
	}
	P = bK
	goto x
y:
	m.StepsLeft = b - 1
	bN = Fn1578(m, c, P)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		Q = P
		R = x
		W = r
		X = n
		S = 2
		goto b
	}
	y = bN
	goto z
A:
	if base.F64_eq(n, float64(0)) != 0 {
		f = y
		goto a
	}
	if y != 1 {
		f = y
		goto a
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto aw
	}
	aU = -1
ax:
	f = aU
	goto a
aw:
	aU = 3
	goto ax
B:
	m.StepsLeft = b - 1
	bR = Fn4159(m, c, z, 135)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Q = z
		R = A
		W = U
		X = V
		S = 3
		goto b
	}
	ar = bR
	goto C
E:
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = bV & 8192
	goto F
H:
	a1 = 3
	goto I
J:
	a2 = aZ
	goto K
L:
	m.G0 = u + 16
	m.StepsLeft = b
	return f
}
func Fn1580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cs, ct, cu, cv, cw, i, cx, cy, cz, cA, cB, cC, cD, cE, ac int32
	var ad, bi, aC, aD, aE, aF, bj, cF, cG, cH, cI, cJ, cK, cL, u, cM int32
	var cN, bk, ae, C, cO, bl, g, c, bm, bn, bo, o, af, cP, ag, ah int32
	var bp, bq, ai, aj, ak, h, cQ, cR, br, aG, aH, cS, aI, al, aJ, bs int32
	var cT, bt, bu, bv, cU, aK, cV, aL, am, cW, cX, bw, bx, by, aM, aN int32
	var bz, cY, cZ, bA, aO, bB, bC, bD, aP, an, aQ, aR, aS, c0, bE, bF int32
	var c1, c2, c3, c4, c5, bG, c6, c7, aT, bH, c8, c9, da, db, dc, dd int32
	var de, bI, df, dg, ao, dh, aU, aV, di, bJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, bK, dr, ds, dt, du, dv, D, aW, ap, E, F, G, dw, dx int32
	var dy, bL, dz, aq, dA, dB, dC, H, dD, bM, bN, j, aX, bO, bP, bQ int32
	var bR, bS, dE, aY, dF, dG, aZ, ar, a0, a1, dH, bT, as, bU, bV, q int32
	var bW, e, f, v, at, w, I, J, dI, dJ, au, dK, a2, bX, dL, x int32
	var k, r, dM, dN, bY, a3, bZ, dO, K, a4, dP, dQ, dR, a5, dS, b0 int32
	var dT, dU, a6, b1, dV, dW, a7, a8, a9, b2, dX, dY, b3, ba, b4, b5 int32
	var b6, bb, b7, dZ, d0, L, y, N, d1, av, d2, d3, d4, d5, d6, O int32
	var d7, d8, d9, ea, eb, z, aw, b8, b9, ca, ec, ed, ee, ef, eg, eh int32
	var ei, bc, ej, ek, s, cb, P, ax, ay, el, cc, em, en, Q, eo, bd int32
	var ep, be, az, eq, er, cd, aA, ce, es, bf, et, eu, bg, ev, cf, cg int32
	var ch, ew, ci, cj, ck, ex, ey, ez, eA, eB, eC, R, eD, eE, eF, cl int32
	var eG, cm, d, eH, S, T, U, V, W, X, Y, Z, eI, eJ, eK, eL int32
	var eM, eN, l, eO, eP, eQ int32
	var eR, bh, A, n, cn, aB, co, eS, B, cp, aa, ab float64
	var t, cq, cr int64
	p = 0
	cs = m.G1
	if cs == 2 {
		goto k
	}
	ac = l0
	ad = l1
	bi = p
	aC = p
	aD = p
	aE = p
	aF = p
	bj = p
	bh = float64(0)
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	u = p
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	ae = bi
	C = bj
p:
	cO = m.G1
	if cO == 0 {
		goto q
	}
	bl = aE
r:
	g = ac
	c = ad
	bm = ae
	bn = aC
	bo = aD
	o = bl
	af = aF
	A = bh
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto t
	}
	ai = bm
	aj = bn
	ak = bo
	h = af
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	aP = g
	an = ai
	aQ = aj
	aR = ak
	aS = o
w:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(u == bE) != 0 {
		goto x
	}
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	D = aP
	aW = c
	ap = an
	E = aQ
	F = aR
	G = aS
	co = A
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
	B = co
C:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(u == 1) != 0 {
		goto D
	}
	aq = aW
E:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	H = aq
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	bN = ap
I:
	j = D
	aX = H
	bO = bN
	bP = E
	bQ = F
	bR = G
	bS = h
	cp = B
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	e = j
	f = aX
	v = bO
	at = bP
	w = bQ
	I = bR
	J = bS
	aa = cp
f:
	dI = m.G1
	if dI == 0 {
		goto L
	}
	au = at
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	x = v
	k = au
	r = w
O:
	dM = m.G1
	if dM == 0 {
		goto P
	}
	K = x
	a4 = r
Q:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(u == 3) != 0 {
		goto R
	}
	a5 = a4
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	bb = K
	b7 = a5
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
W:
	L = bb
	y = k
	N = b7
d:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
	cm = y
Y:
	d = cm
a:
	eH = m.G1
	if eH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 40
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eR = *(*float64)(unsafe.Add(a, uint32(i)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = cx
	ad = cE
	bi = cy
	aC = cz
	aD = cA
	aE = cB
	aF = cC
	bj = cD
	bh = eR
	goto l
c:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Z
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = C
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 40
	m.StepsLeft = b
	return 0
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	u = cL
	goto n
o:
	cN = m.G0
	bk = cN - 16
	m.G0 = bk
	ae = ad & 1
	C = bk
	goto p
q:
	if ae != 0 {
		j = ac
		aX = ad
		bO = ae
		bP = aC
		bQ = aD
		bR = aE
		bS = aF
		cp = bh
		goto J
	}
	bl = ac & 1
	goto r
t:
	ag = c & 2
	ah = base.B2i32(c == 0)
	if c == 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		J = af
		aa = A
		goto f
	}
	if ag != 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		J = af
		aa = A
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = bp & 31
	ai = ag
	aj = bq
	ak = base.B2i32(bq == 4)
	h = bp
	goto u
v:
	if ak == 0 {
		goto aa
	}
	aI = 0
	n = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		d = aI
		goto a
	}
	al = C + 8
	t = base.I64_reinterpret_f64(n)
	aJ = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	bs = aJ - 1023
	if 1075 <= uint32(aJ) {
		goto ab
	}
	if uint32(aJ) <= 1022 {
		goto ac
	}
	cq = base.I64_extend_i32_u(bs)
	if t<<(uint(cq)%64)&4503599627370495 == 0 {
		goto ad
	}
	cr = int64(-4503599627370496) >> (uint(cq) % 64) & t
	*(*int64)(unsafe.Add(a, uint32(al))) = cr
	cn = base.F64_sub(n, base.F64_reinterpret_i64(cr))
ae:
	aB = cn
g:
	if base.F64_ne(aB, float64(0)) != 0 {
		d = aI
		goto a
	}
	cT = base.B2i32(o == 0)
	if o == 0 {
		D = g
		aW = cT
		ap = ai
		E = aI
		F = ak
		G = o
		co = n
		goto A
	}
	if base.F64_eq(base.F64_convert_i32_s(g>>1), n) != 0 {
		goto af
	}
	bt = 0
ag:
	d = bt
	goto a
h:
	bv = h & 16384
	if bv == 0 {
		goto ah
	}
	aK = int32(uint32(h)>>15) & 511
ai:
	if bu != aK {
		d = br
		goto a
	}
	if aH != 0 {
		goto aj
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aL = cV
ak:
	if bv != 0 {
		goto al
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cW = base.B2i32(1073741824 <= uint32(am))
	if 1073741824 <= uint32(am) {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bw = am
	bx = cX
an:
	by = bw << 2
	if by != 0 {
		goto ao
	}
ap:
	bC = 0
aq:
	if bC != 0 {
		goto ar
	}
	bD = 6
as:
	d = bD
	goto a
at:
	bu = int32(uint32(aG)>>15) & 511
	goto h
aa:
	cR = base.B2i32(aj != 10)
	if aj != 10 {
		e = g
		f = c
		v = ai
		at = cR
		w = 0
		I = o
		J = h
		aa = A
		goto f
	}
	br = 0
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if (h^aG)&8192 != 0 {
		d = br
		goto a
	}
	aH = aG & 16384
	if aH != 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bu = cS
	goto h
ab:
	*(*float64)(unsafe.Add(a, uint32(al))) = n
	if base.B2i32(bs == 1024)&base.B2i32(t&4503599627370495 != 0) != 0 {
		cn = n
		goto ae
	}
	aB = base.F64_reinterpret_i64(t & int64(-9223372036854775807-1))
	goto g
ac:
	*(*int64)(unsafe.Add(a, uint32(al))) = t & int64(-9223372036854775807-1)
	aB = n
	goto g
ad:
	*(*float64)(unsafe.Add(a, uint32(al))) = n
	aB = base.F64_reinterpret_i64(t & int64(-9223372036854775807-1))
	goto g
af:
	bt = 6
	goto ag
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cU
	goto ai
am:
	aP = cW
	an = am
	aQ = aL
	aR = aK
	aS = aH
	goto w
aj:
	aL = g + 12
	goto ak
al:
	bw = int32(uint32(h)>>15) & 511
	bx = c + 12
	goto an
ao:
	aM = aL
	aN = bx
	bz = by
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bA = cY - cZ
	if bA != 0 {
		bC = bA
		goto aq
	}
	aO = 1
	bB = bz - aO
	if bB != 0 {
		aM = aM + aO
		aN = aN + aO
		bz = bB
		goto au
	}
	goto ap
ar:
	bD = 0
	goto as
x:
	bF = 0
	c1 = m.G1
	if c1 == 2 {
		goto av
	}
	aT = 4
	bH = bF
aw:
	c8 = m.G1
	if c8 == 2 {
		goto ax
	}
	bI = bF
ay:
	df = m.G1
	if df == 0 {
		goto az
	}
	aU = aT
	aV = bH
aA:
	di = m.G1
	bJ = 0
	if base.B2i32(di == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aB
	}
aC:
	dk = m.G1
	if dk == 0 {
		goto aD
	}
aE:
	du = m.G1
	if du == 1 {
		S = aP
		T = c
		U = an
		V = aQ
		W = aR
		X = aS
		Y = h
		ab = A
		Z = 0
		goto c
	}
	goto y
av:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aT = c6
	bH = c7
	goto aw
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aU
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aV
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto aE
ax:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bI = de
	goto ay
az:
	dg = m.G0
	ao = dg - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	dh = *(*int32)(unsafe.Add(a, _consts[20]))
	aU = dh
	aV = ao
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2269(m, aU, 16928276, aV)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	eS = *(*float64)(unsafe.Add(a, uint32(C)+8))
	B = eS
	goto C
D:
	m.StepsLeft = b - 1
	dy = Fn1574(m, B)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dz = m.G1
	if dz == bL {
		S = D
		T = aW
		U = ap
		V = E
		W = F
		X = G
		Y = h
		ab = B
		Z = bL
		goto c
	}
	aq = dy
	goto E
F:
	m.StepsLeft = b - 1
	dB = Fn1544(m, aq)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		S = D
		T = aq
		U = ap
		V = E
		W = F
		X = G
		Y = h
		ab = B
		Z = 2
		goto c
	}
	H = dB
	goto G
H:
	bM = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		g = D
		c = H
		bm = bM
		bn = E
		bo = F
		o = G
		af = h
		A = B
		goto s
	}
	bN = bM
	goto I
K:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aY&16384 != 0 {
		goto aG
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aZ = dF
	ar = dG
aH:
	if ar == 0 {
		goto aI
	}
	a0 = aZ + ar<<2 - 4
	a1 = ar
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dH != 0 {
		goto aK
	}
	bT = a1 - 1
	if bT != 0 {
		a0 = a0 - 4
		a1 = bT
		goto aJ
	}
	q = 1
b:
	if q == aX {
		goto aL
	}
	bW = 0
aM:
	d = bW
	goto a
aG:
	aZ = j + 12
	ar = int32(uint32(aY)>>15) & 511
	goto aH
aI:
	q = 1
	goto b
aK:
	if a1 != 1 {
		q = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY&8192 != 0 {
		goto aN
	}
	if 1073741824 < uint32(as) {
		q = j
		goto b
	}
	bV = 1
	q = bV - as<<(uint(bV)%32)
	goto b
aN:
	if 1073741823 < uint32(as) {
		q = j
		goto b
	}
	bU = 1
	q = as<<(uint(bU)%32) | bU
	goto b
aL:
	bW = 6
	goto aM
L:
	if e == f {
		d = 6
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	au = dJ & 32
	goto M
N:
	if au != 0 {
		L = v
		y = au
		N = w
		goto d
	}
	a2 = 0
	if w == base.B2i32(v == a2) {
		d = a2
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = *(*int32)(unsafe.Add(a, _consts[13]))
	x = bX
	k = a2
	r = base.B2i32(bX != dL)
	goto O
P:
	if r != 0 {
		bb = x
		b7 = r
		goto U
	}
	if e == 0 {
		L = x
		y = k
		N = r
		goto d
	}
	if e&3 != 0 {
		L = x
		y = k
		N = r
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if dN&31 != 5 {
		L = x
		y = k
		N = r
		goto d
	}
	bY = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(f+bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e+bY)))
	dO = base.B2i32(a3 != bZ)
	if a3 != bZ {
		d = k
		goto a
	}
	K = a3
	a4 = dO
	goto Q
R:
	m.StepsLeft = b - 1
	dQ = Fn5913(m, f, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		S = e
		T = f
		U = K
		V = k
		W = a4
		X = I
		Y = J
		ab = aa
		Z = 3
		goto c
	}
	a5 = dQ
	goto S
T:
	if a5 == 0 {
		d = k
		goto a
	}
	b0 = f + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dT&32 != 0 {
		goto aO
	}
	a6 = b0
aP:
	b1 = e + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dV&32 != 0 {
		goto aQ
	}
	a7 = b1
aR:
	if a7 == a6 {
		d = 6
		goto a
	}
	if K != 0 {
		goto aS
	}
aT:
	b5 = 0
aU:
	if b5 != 0 {
		goto aV
	}
	b6 = 6
aW:
	d = b6
	goto a
aO:
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	a6 = dU
	goto aP
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	a7 = dW
	goto aR
aS:
	a8 = a6
	a9 = a7
	b2 = K
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	b3 = dX - dY
	if b3 != 0 {
		b5 = b3
		goto aU
	}
	ba = 1
	b4 = b2 - ba
	if b4 != 0 {
		a8 = a8 + ba
		a9 = a9 + ba
		b2 = b4
		goto aX
	}
	goto aT
aV:
	b6 = 0
	goto aW
V:
	d0 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d0 == bb {
		d = k
		goto a
	}
	goto W
X:
	av = 0
	d2 = m.G1
	if d2 == 2 {
		goto aY
	}
	z = f
	aw = e
	b8 = av
	b9 = av
	ca = av
aZ:
	ec = m.G1
	if ec == 2 {
		goto a0
	}
	bc = av
a1:
	ej = m.G1
	if ej == 0 {
		goto a2
	}
	P = b8
	ax = b9
	ay = ca
a3:
	el = m.G1
	cc = 0
	if base.B2i32(el == cc)|base.B2i32(bc == cc) != 0 {
		goto a4
	}
	Q = ax
a5:
	eo = m.G1
	if eo != 0 {
		goto a6
	}
	bd = base.B2i32(Q == 0)
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	ce = Q
a9:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bc == 1) != 0 {
		goto ba
	}
	bg = z
bb:
	ev = m.G1
	if ev != 0 {
		goto bc
	}
	if bg&-3 != 0 {
		goto bd
	}
	cf = 0
be:
	cg = cf
bf:
	ch = cg
bg:
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = m.G1
	if eG == 1 {
		S = e
		T = f
		U = L
		V = y
		W = N
		X = I
		Y = J
		ab = aa
		Z = 4
		goto c
	}
	cm = cl
	goto Y
aY:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = d7
	aw = eb
	b8 = d8
	b9 = d9
	ca = ea
	goto aZ
j:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ck
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = z
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cj
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 20
	cl = 0
	goto i
a0:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bc = ei
	goto a1
a2:
	ek = m.G0
	s = ek - 32
	m.G0 = s
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cb
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 303130
	P = s
	ax = cb
	ay = s + 8
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn6898(m, ax, z, 140, ay)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		ci = ax
		cj = ay
		ck = 0
		goto j
	}
	Q = em
	goto a5
a6:
	bd = ay
	goto a7
a8:
	if bd != 0 {
		aA = Q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if be == 0 {
		aA = be
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(be+8)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eq&15 != 1 {
		aA = az
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if er != 2658 {
		aA = az
		goto e
	}
	if z == aw {
		goto bi
	}
	cd = 0
bj:
	ch = cd
	goto bg
e:
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	ce = aA
	goto a9
bi:
	cd = 6
	goto bj
ba:
	bf = 1
	m.StepsLeft = b - 1
	et = Fn6899(m, z, 140, bf, P)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bf {
		ci = ce
		cj = bd
		ck = bf
		goto j
	}
	bg = et
	goto bb
bc:
	cg = bg
	goto bf
bd:
	cf = 6
	goto be
bh:
	m.G0 = P + 32
	cl = ch
	goto i
Z:
	m.G0 = C + 16
	m.StepsLeft = b
	return d
}
func Fn1638(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cq, cr, cs, ct, cu, u, cv, cw, cx, cy, cz, cA, cB, cC, c int32
	var be, q, r, x, bf, bg, s, cD, cE, cF, cG, cH, cI, cJ, f, cK int32
	var bh, bi, cL, au, E, y, cM, bj, cN, bk, cO, cP, av, cQ, e, cR int32
	var cS, F, cT, bl, cU, cV, cW, cX, cY, cZ, bm, c0, c1, O, aw, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, bn, da, db, bo, dc, dd, de, df, dg int32
	var dh, di, bp, dj, dk, dl, bq, br, dm, P, dn, do, dp, z, dq, bs int32
	var dr, ds, d, dt, du, bt, bu, ax, A, B, dv, G, bv, ay, az, aA int32
	var dw, dx, dy, bw, bx, dz, by, dA, aB, dB, aC, p, dC, dD, dE, bz int32
	var Q, dF, H, dG, dH, dI, dJ, dK, R, dL, dM, dN, dO, S, bA, bB int32
	var bC, dP, dQ, dR, dS, dT, dU, dV, bD, dW, dX, aD, bE, bF, bG, bH int32
	var bI, dY, T, dZ, bJ, U, bK, V, d0, bL, d1, bM, bN, bO, bP, bQ int32
	var d2, aE, aF, d3, bR, d4, d5, d6, d7, d8, d9, ea, eb, W, ec, ed int32
	var ee, ef, eg, eh, ei, aG, bS, bT, X, ej, ek, aH, el, bU, em, bV int32
	var bW, Y, aI, en, bX, eo, Z, aJ, ep, eq, er, es, et, eu, aa, ev int32
	var ew, ex, ey, ab, I, aK, aL, ez, eA, eB, eC, eD, eE, eF, ac, eG int32
	var bY, bZ, eH, eI, ad, eJ, eK, b0, eL, aM, eM, b1, eN, aN, aO, aP int32
	var eO, eP, eQ, eR, eS, eT, ae, eU, eV, eW, eX, eY, eZ, C, aQ, J int32
	var b2, e0, b3, e1, af, ag, D, e2, e3, e4, aR, e5, e6, aS, e7, b4 int32
	var aT, K, e8, e9, fa, fb, fc, fd, aU, fe, ff, fg, ah, aV, ai, fh int32
	var fi, fj, fk, fl, fm, fn, aW, fo, b5, fp, fq, fr, b6, fs, ft, b7 int32
	var fu, fv, fw, fx, fy, fz, aX, fA, fB, fC, b8, fD, b9, fE, fF, aj int32
	var fG, ca, cb, aY, fH, cc, fI, fJ, fK, fL, fM, aZ, fN, fO, fP, ak int32
	var a0, cd, fQ, fR, fS, fT, fU, fV, fW, ce, fX, fY, a1, fZ, cf, cg int32
	var f0, f1, ch, f2, f3, f4, f5, f6, f7, f8, a2, f9, ga, gb, ci, gc int32
	var al, gd, cj, ge, gf, ck, a3, gg, a4, a5, a6, a7, a8, gh, gi, am int32
	var gj, gk, gl, v, cl, a9, ba, bb, bc, gm, gn, cm, L, an, gp, cn int32
	var bd, gq, co, cp, ao, gr, gs, gt, ap, aq, ar, as, N, at, gu, gv int32
	var gw, g, h, i, j, k, l, n, o, gx, gy, gz, gA, gB, gC, w int32
	var gD, gE, gF int32
	_, _, _ = dD, eh, fr
	t = 0
	cq = m.G1
	if cq == 2 {
		goto q
	}
	c = l0
	be = t
	q = t
	r = t
	x = t
	bf = t
	bg = t
	s = t
r:
	cD = m.G1
	if cD == 2 {
		goto s
	}
	f = t
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	au = be
	E = bf
	y = bg
v:
	cM = m.G1
	if E != 0 {
		goto w
	}
	bj = 1
x:
	if bj != 0 {
		goto y
	}
	e = E
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	F = au
B:
	cT = m.G1
	if F != 0 {
		goto C
	}
	bl = 1
D:
	if bl != 0 {
		goto E
	}
	a4 = F
	a5 = q
	a6 = r
	a7 = x
	a8 = s
F:
	gh = m.G1
	if gh == 0 {
		goto G
	}
	am = c
H:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 10) != 0 {
		goto I
	}
J:
	gl = m.G1
	if gl == 0 {
		goto K
	}
	v = am
	cl = a4
	a9 = a5
	ba = a6
	bb = a7
	bc = a8
L:
	gm = m.G1
	if gm == 0 {
		goto M
	}
	ao = cl
N:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 11) != 0 {
		goto O
	}
P:
	gt = m.G1
	if gt == 0 {
		goto Q
	}
	ap = v
	aq = ao
	ar = a9
	as = ba
	N = bb
	at = bc
c:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 12) != 0 {
		goto R
	}
S:
	gw = m.G1
	if gw == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 32
	cu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cv
	be = cC
	q = cw
	r = cx
	x = cy
	bf = cA
	bg = cz
	s = cB
	goto r
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = o
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 32
	m.StepsLeft = b
	return 0
s:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto t
u:
	bh = m.G0
	bi = bh - 16
	m.G0 = bi
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	au = bh
	E = cL
	y = bi
	goto v
w:
	bj = cM
	goto x
y:
	cN = m.G1
	bk = 0
	if base.B2i32(cN == bk)|base.B2i32(f == bk) != 0 {
		goto U
	}
	av = E
V:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
X:
	e = av
	goto z
U:
	m.StepsLeft = b - 1
	cO = Fn6212(m, 16888614, 13)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = c
		h = au
		i = q
		j = r
		k = x
		l = E
		n = s
		o = 0
		goto a
	}
	av = cO
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[23])) = av
	goto X
A:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	F = base.B2i32(cS == 0)
	goto B
C:
	bl = cT
	goto D
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 1) != 0 {
		goto Y
	}
	P = F
Z:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
	z = P
ab:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	d = x
ad:
	dt = m.G1
	if dt == 0 {
		goto ae
	}
	ax = z
	A = q
	B = s
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	az = ax
	aA = r
ah:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto ai
	}
aj:
	dy = m.G1
	if dy == 0 {
		goto ak
	}
	bw = az
	bx = aA
al:
	dz = m.G1
	if dz == 0 {
		goto am
	}
	aC = bw
	p = bx
an:
	dC = m.G1
	if dC == 0 {
		goto ao
	}
	Q = aC
ap:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 4) != 0 {
		goto aq
	}
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	bV = Q
	bW = A
at:
	Y = bV
	aI = bW
e:
	en = m.G1
	if en == 0 {
		goto au
	}
	Z = Y
	aJ = aI
av:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 5) != 0 {
		goto aw
	}
ax:
	eY = m.G1
	if eY == 0 {
		goto ay
	}
	af = Z
	ag = aJ
	D = B
az:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 6) != 0 {
		goto aA
	}
	aR = ag
aB:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	aT = af
	K = aR
aD:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 7) != 0 {
		goto aE
	}
	b9 = aT
aF:
	fE = m.G1
	if fE == 0 {
		goto aG
	}
	aj = b9
aH:
	fG = m.G1
	if fG == 0 {
		goto aI
	}
	aY = aj
aJ:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 8) != 0 {
		goto aK
	}
	al = aY
aL:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 9) != 0 {
		goto aM
	}
	ck = al
aN:
	a3 = ck
f:
	gg = m.G1
	if gg == 0 {
		goto aO
	}
	a4 = a3
	a5 = K
	a6 = p
	a7 = d
	a8 = D
	goto F
Y:
	cV = m.G1
	if cV == 2 {
		goto aP
	}
	O = c
	aw = e
aQ:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto aR
	}
	bn = 0
aS:
	if base.B2i32(c2 == 0)|base.B2i32(bn == 0) != 0 {
		goto aT
	}
	bo = O
aU:
	dc = m.G1
	if dc == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	dm = m.G1
	if dm == br {
		g = c
		h = F
		i = q
		j = r
		k = x
		l = e
		n = s
		o = br
		goto a
	}
	P = bq
	goto Z
aP:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	O = c0
	aw = c1
	goto aQ
aW:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = O
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aw
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bq = 0
	goto g
aR:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bn = c9
	goto aS
aT:
	m.StepsLeft = b - 1
	da = Fn6759(m, O, aw, 2)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aW
	}
	bo = da
	goto aU
aV:
	bq = bo
	goto g
aa:
	do = base.B2i32(P != 2)
	if P != 2 {
		v = c
		cl = do
		a9 = q
		ba = r
		bb = x
		bc = s
		goto L
	}
	dp = *(*int32)(unsafe.Add(a, _consts[25]))
	z = dp
	goto ab
ac:
	bs = 0
	m.StepsLeft = b - 1
	dr = Fn4359(m, bs, bs, z)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = c
		h = z
		i = q
		j = r
		k = x
		l = e
		n = s
		o = 2
		goto a
	}
	d = dr
	goto ad
ae:
	if d == 0 {
		ap = c
		aq = z
		ar = q
		as = r
		N = d
		at = s
		goto c
	}
	if d&3 != 0 {
		ap = c
		aq = z
		ar = q
		as = r
		N = d
		at = s
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if du&31 != 12 {
		ap = c
		aq = z
		ar = q
		as = r
		N = d
		at = s
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bu = bt & -2
	ax = bu
	A = bt
	B = bu
	goto af
ag:
	G = ax
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = base.B2i32(G == 17886332)
	if G == 17886332 {
		bw = G
		bx = bv
		goto al
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ay != 0 {
		G = ay
		goto aX
	}
	az = ay
	aA = bv
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2295(m, B, 17886332)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = c
		h = az
		i = A
		j = aA
		k = d
		l = e
		n = B
		o = 3
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	by = d + 20
	if A&1 == 0 {
		goto aY
	}
	aB = by
aZ:
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	dB = *(*int32)(unsafe.Add(a, _consts[26]))
	aC = base.B2i32(dB == 0)
	p = aB
	goto an
aY:
	dA = *(*int32)(unsafe.Add(a, uint32(by)))
	aB = dA
	goto aZ
ao:
	if aC != 0 {
		Q = y + 12
		goto ap
	}
	dD = 18638704
	dE = *(*int32)(unsafe.Add(a, _consts[27]))
	bz = dE + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = bz
	Y = bz
	aI = A
	goto e
aq:
	H = 0
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	S = Q
	bA = H
	bB = H
	bC = H
a1:
	dP = m.G1
	if dP == 2 {
		goto a2
	}
	bD = H
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	bJ = H
	U = bA
	bK = bB
	V = bC
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	aF = bK
a7:
	d3 = m.G1
	bR = 0
	if base.B2i32(d3 == bR)|base.B2i32(bD == bR) != 0 {
		goto a8
	}
h:
	d5 = m.G1
	if d5 == 0 {
		goto a9
	}
i:
	ef = m.G1
	if ef == 1 {
		g = c
		h = Q
		i = A
		j = p
		k = d
		l = e
		n = B
		o = 4
		goto a
	}
	goto ar
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	dM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dL
	bA = dO
	bB = dM
	bC = dN
	goto a1
ba:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 16
	goto i
a2:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bD = dV
	goto a3
a4:
	dX = m.G0
	aD = dX - 16
	m.G0 = aD
	bE = *(*int32)(unsafe.Add(a, _consts[28]))
	bF = *(*int32)(unsafe.Add(a, _consts[26]))
	if bF != 0 {
		T = bF
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bG
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if bI == bH {
		T = bH
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	T = dY
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(bE+44)))
	bJ = base.B2i32(T != dZ)
	U = aD
	bK = T
	V = bE
	goto a5
a6:
	if bJ == 0 {
		goto bb
	}
	bN = *(*int32)(unsafe.Add(a, _consts[26]))
	if bN != 0 {
		aE = bN
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bO
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if bQ == bP {
		aE = bP
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	aE = d2
k:
	aF = aE
	goto a7
bb:
	bL = V + 48
	d1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	goto h
a8:
	m.StepsLeft = b - 1
	Fn7358(m, aF, V, S)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto ba
	}
	goto h
a9:
	m.G0 = U + 16
	goto i
as:
	eh = 18638704
	ei = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = ei + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aG
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	if bS != 0 {
		Y = aG
		aI = bS
		goto e
	}
	bT = y + 12
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	ej = *(*int32)(unsafe.Add(a, uint32(X+184)))
	ek = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if ej == ek {
	}
	aH = X + 48
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	bU = el - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	em = *(*int32)(unsafe.Add(a, uint32(aH)))
	if em == 0 {
		goto bc
	}
bd:
	bV = aG
	bW = bT
	goto at
bc:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto bd
au:
	bX = p + 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = Y
	eo = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Z = eo
	aJ = bX
	goto av
aw:
	eq = m.G1
	if eq == 2 {
		goto be
	}
	ab = Z
	I = 16841472
	aK = 1041
	aL = 1
bf:
	ez = m.G1
	if ez == 2 {
		goto bg
	}
	ac = 0
bh:
	eG = m.G1
	bY = 0
	if base.B2i32(eG == bY)|base.B2i32(ac == bY) != 0 {
		goto bi
	}
	ad = ab
bj:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ac == 1) != 0 {
		goto bk
	}
	aM = I
bl:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ac == 2) != 0 {
		goto bm
	}
l:
	eX = m.G1
	if eX == 1 {
		g = c
		h = Z
		i = aJ
		j = p
		k = d
		l = e
		n = B
		o = 5
		goto a
	}
	goto ax
be:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	ew = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ev
	I = ew
	aK = ex
	aL = ey
	goto bf
d:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aP
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aL
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	goto l
bg:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	ac = eF
	goto bh
bi:
	bZ = 0
	m.StepsLeft = b - 1
	eH = Fn1708(m, ab, bZ, 10)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aN = ab
		aO = I
		aP = bZ
		goto d
	}
	ad = eH
	goto bj
bk:
	m.StepsLeft = b - 1
	eK = Fn6213(m, I)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eL = m.G1
	if eL == b0 {
		aN = ad
		aO = I
		aP = b0
		goto d
	}
	aM = eK
	goto bl
bm:
	b1 = 1
	m.StepsLeft = b - 1
	Fn6956(m, ad, aM, aK, aL, b1)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == b1 {
		aN = ad
		aO = aM
		aP = 2
		goto d
	}
	goto l
ay:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	C = eZ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = C | 16384
	if C != aQ {
		goto bo
	}
	b3 = aQ
bp:
	e1 = *(*int32)(unsafe.Add(a, _consts[29]))
	af = c + 36
	ag = e1
	D = b3
	goto az
bo:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == J {
		goto bq
	}
	b2 = J
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	e0 = base.B2i32(C != J)
	if C != J {
		C = J
		goto bn
	}
	b3 = e0
	goto bp
bq:
	b2 = aQ
	goto br
aA:
	m.StepsLeft = b - 1
	e3 = Fn1637(m, ag, p)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = c
		h = af
		i = ag
		j = p
		k = d
		l = e
		n = D
		o = 6
		goto a
	}
	aR = e3
	goto aB
aC:
	e6 = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	aS = c + 94
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	b4 = e7 | 2
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(b4)
	aT = aS
	K = b4
	goto aD
aE:
	e9 = m.G1
	if e9 == 2 {
		goto bs
	}
	ah = c
	aV = e
	ai = d
bt:
	fh = m.G1
	if fh == 2 {
		goto bu
	}
	aW = 0
bv:
	fo = m.G1
	b5 = 0
	if base.B2i32(fo == b5)|base.B2i32(aW == b5) != 0 {
		goto bw
	}
bx:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aW == 1) != 0 {
		goto by
	}
bz:
	ft = m.G1
	if ft == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		g = c
		h = aT
		i = K
		j = p
		k = d
		l = e
		n = D
		o = 7
		goto a
	}
	b9 = b8
	goto aF
bs:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 12
	fd = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(aU)))
	ff = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ah = fe
	aV = ff
	ai = fg
	goto bt
n:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = b7
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ai
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	b8 = 0
	goto m
bu:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aW = fn
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn6772(m, ah)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		b7 = 0
		goto n
	}
	goto bx
by:
	m.StepsLeft = b - 1
	fr = Fn6775(m, ah, aV, ai)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fs = m.G1
	if fs == b6 {
		b7 = b6
		goto n
	}
	goto bz
bA:
	b8 = ai
	goto m
aG:
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aj = base.B2i32(fF != 1)
	goto aH
aI:
	if aj != 0 {
		a3 = aj
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	cb = base.B2i32(ca&1 == 0)
	if ca&1 == 0 {
		a3 = cb
		goto f
	}
	aY = cb
	goto aJ
aK:
	cc = 0
	fI = m.G1
	if fI == 2 {
		goto bB
	}
	ak = 16779341
	a0 = 25
	cd = cc
bC:
	fQ = m.G1
	if fQ == 2 {
		goto bD
	}
	ce = cc
bE:
	fX = m.G1
	if fX == 0 {
		goto bF
	}
	a1 = cd
bG:
	fZ = m.G1
	cf = 0
	if base.B2i32(fZ == cf)|base.B2i32(ce == cf) != 0 {
		goto bH
	}
	ch = ak
bI:
	f2 = m.G1
	if f2 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		g = c
		h = aY
		i = K
		j = p
		k = d
		l = e
		n = D
		o = 8
		goto a
	}
	al = ci
	goto aL
bB:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fO = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ak = fN
	a0 = fO
	cd = fP
	goto bC
bK:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cg
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ak
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	ci = 0
	goto o
bD:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	ce = fW
	goto bE
bF:
	fY = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = fY
	goto bG
bH:
	cg = 0
	m.StepsLeft = b - 1
	f0 = Fn5826(m, a1, ak, a0, cg)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bK
	}
	ch = f0
	goto bI
bJ:
	ci = ch
	goto o
aM:
	cj = 2
	m.StepsLeft = b - 1
	ge = Fn7135(m, cj, 1057, 18634475, cj, al, p)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		g = c
		h = al
		i = K
		j = p
		k = d
		l = e
		n = D
		o = 9
		goto a
	}
	ck = ge
	goto aN
aO:
	m.G0 = y + 16
	m.StepsLeft = b
	return c
G:
	gi = *(*int32)(unsafe.Add(a, _consts[32]))
	am = gi
	goto H
I:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16922017, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = am
		h = a4
		i = a5
		j = a6
		k = a7
		l = e
		n = a8
		o = 10
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gn = *(*int32)(unsafe.Add(a, _consts[33]))
	if v == 0 {
		goto p
	}
	if v&3 != 0 {
		goto p
	}
	L = v + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if an == 0 {
		goto bL
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if gp&8220 != 0 {
		goto bM
	}
	co = an
bN:
	cp = co
bO:
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	ao = gn
	goto N
p:
	switch v {
	case 0:
		L = 18650180
		goto b
	default:
	case 2:
		goto bP
	case 6:
		goto bQ
	}
	if v&1 != 0 {
		goto bR
	}
	cm = 18651740
bS:
	L = cm
	goto b
bQ:
	L = 18650176
	goto b
bP:
	L = 18650172
	goto b
bR:
	cm = 18650108
	goto bS
bL:
	cp = 0
	goto bO
bM:
	cn = an
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if gq&8220 != 0 {
		cn = bd
		goto bT
	}
	co = bd
	goto bN
O:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16957098, y)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		g = v
		h = ao
		i = a9
		j = ba
		k = bb
		l = e
		n = bc
		o = 11
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2296(m, N, 16778341)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		g = ap
		h = aq
		i = ar
		j = as
		k = N
		l = e
		n = at
		o = 12
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1679(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ci, cj, ck, cl, cm, k, cn, co, cp, cq, cr, cs, ct, c, B int32
	var a3, L, t, a4, N, cu, cv, cw, cx, cy, cz, cA, i, cB, cC, a5 int32
	var cD, aE, f, cE, a6, aF, cF, a7, aG, cG, cH, cI, cJ, cK, a8, cL int32
	var cM, a9, ba, cN, cO, cP, cQ, cR, cS, cT, bb, cU, cV, bc, cW, O int32
	var P, cX, cY, bd, Q, cZ, be, c0, c1, bf, aH, c2, c3, c4, c5, c6 int32
	var c7, c8, bg, c9, da, db, bh, dc, g, dd, de, df, bi, dg, R, u int32
	var dh, S, di, dj, C, T, D, dk, dl, bj, dm, U, dn, bk, do, bl int32
	var bm, V, v, W, X, dp, bn, bo, bp, bq, aI, aJ, aK, Y, dq, aL int32
	var dr, ds, Z, dt, du, br, bs, E, e, bt, aa, w, dv, bu, dw, dx int32
	var ab, dy, aM, aN, bv, bw, aO, x, dz, aP, dA, dB, dC, dD, dE, bx int32
	var dF, dG, by, bz, dH, dI, dJ, dK, dL, dM, dN, bA, dO, dP, bB, dQ int32
	var ac, ad, dR, dS, bC, ae, dT, bD, dU, dV, bE, aQ, dW, dX, dY, dZ int32
	var d0, d1, d2, bF, d3, d4, d5, bG, d6, h, d7, d8, bH, d9, bI, y int32
	var af, ea, ag, eb, ec, ah, F, G, ed, ee, ef, ai, eg, bJ, eh, bK int32
	var bL, aj, z, ak, al, bM, ei, bN, am, an, ao, ap, aq, ej, aR, bO int32
	var ek, bP, d, bQ, ar, as, el, em, en, at, A, eo, aS, aT, ep, eq int32
	var er, aU, es, bR, bS, aV, H, et, eu, au, ev, av, ew, I, ex, ey int32
	var ez, eA, eB, aw, eC, eD, eE, eF, ax, bT, bU, bV, eG, eH, eI, eJ int32
	var eK, eL, eM, bW, eN, eO, aW, bX, bY, bZ, b0, b1, eP, ay, eQ, b2 int32
	var az, b3, aA, eR, b4, eS, b5, b6, b7, b8, b9, eT, aX, aY, eU, ca int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, aB, e3, e4, e5, e6, cb, e7, e8 int32
	var aZ, e9, fa, cc, cd, aC, J, a0, fb, fc, fd, K, fe, ff, fg, ce int32
	var fh, fi, aD, fj, fk, a1, fl, cf, fm, fn, a2, cg, ch, fo, l, n int32
	var o, p, q, r, fp, fq, fr, fs, ft, fu, s, fv, fw, fx int32
	j = 0
	ci = m.G1
	if ci == 2 {
		goto s
	}
	c = l0
	B = j
	a3 = j
	L = j
	t = j
	a4 = j
	N = j
t:
	cu = m.G1
	if cu == 2 {
		goto u
	}
	i = j
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	aE = a3
	f = a4
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	aF = aE
z:
	cF = m.G1
	a7 = 0
	if base.B2i32(cF == a7)|base.B2i32(i == a7) != 0 {
		goto A
	}
	g = L
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	R = B
	u = aF
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	C = R
	T = g
	D = t
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	U = T
H:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	bl = u
	bm = U
J:
	V = C
	v = bl
	W = bm
	X = D
c:
	dp = m.G1
	if dp != 0 {
		goto K
	}
	bn = c + 16
	if v != 0 {
		goto L
	}
	bo = bn
M:
	bp = bn
	bq = bo
N:
	aI = V
	aJ = bp
	aK = X
	Y = bq
e:
	dq = m.G1
	if dq != 0 {
		goto O
	}
	aL = base.B2i32(c == 0)
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	br = Y
	bs = aL
R:
	E = aI
	e = br
	bt = bs
	aa = aK
	w = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto T
	}
	ab = bt
U:
	dy = m.G1
	if dy == 0 {
		goto V
	}
	aO = ab
	x = aa
W:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
	h = E
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	y = aO
	af = w
aa:
	ea = m.G1
	if ea == 0 {
		goto ab
	}
	ah = h
	F = x
	G = af
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto ad
	}
	ai = ah
ae:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	bK = ai
	bL = y
ag:
	aj = bK
	z = bL
	ak = F
	al = G
d:
	if z != 0 {
		goto ah
	}
	bM = e + 16
ai:
	ei = m.G1
	if ei != 0 {
		goto aj
	}
	bN = bM
ak:
	am = aj
	an = z
	ao = ak
	ap = al
	aq = bN
f:
	ej = m.G1
	if ej == 0 {
		goto al
	}
	bO = aq
am:
	ek = m.G1
	if ek == 0 {
		goto a
	}
	bP = am
	d = bO
	bQ = an
	ar = ao
	as = ap
an:
	el = m.G1
	if el == 0 {
		goto ao
	}
	at = bP
	A = bQ
ap:
	eo = m.G1
	if eo == 0 {
		goto aq
	}
	aT = at
ar:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 4) != 0 {
		goto as
	}
at:
	er = m.G1
	if er == 0 {
		goto au
	}
	bR = aT
	bS = A
av:
	aV = bR
	H = bS
g:
	et = m.G1
	if et == 0 {
		goto aw
	}
	au = aV
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	av = au
az:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 5) != 0 {
		goto aA
	}
aB:
	cb = av
aC:
	e7 = m.G1
	if e7 == 0 {
		goto aD
	}
	aZ = cb
aE:
	e9 = m.G1
	if e9 == 0 {
		goto aF
	}
	aC = aZ
	J = ar
	a0 = as
aG:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 6) != 0 {
		goto aH
	}
	K = aC
aI:
	fe = m.G1
	if fe == 0 {
		goto aJ
	}
aK:
	ce = K
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
a:
	fo = m.G1
	if fo == 0 {
		goto aN
	}
aO:
	m.StepsLeft = b
	return
s:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 28
	cm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = cn
	B = ct
	a3 = co
	L = cp
	t = cq
	a4 = cr
	N = cs
	goto t
b:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = r
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 28
	m.StepsLeft = b
	return
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	i = cA
	goto v
w:
	cC = m.G0
	a5 = cC - 16
	m.G0 = a5
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = base.B2i32(cD&1 == 0)
	f = a5
	goto x
y:
	if aE == 0 {
		goto aP
	}
aQ:
	aI = B
	aJ = L
	aK = t
	Y = c + 16
	goto e
aR:
	aF = a6
	goto z
aP:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a6 != 0 {
		goto aR
	}
	goto aQ
A:
	aG = 0
	cG = m.G1
	if cG == 2 {
		goto aS
	}
	a9 = aG
	ba = aG
aT:
	cN = m.G1
	if cN == 2 {
		goto aU
	}
	bb = aG
aV:
	cU = m.G1
	if cU == 0 {
		goto aW
	}
	O = a9
	P = ba
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	Q = O
aZ:
	cZ = m.G1
	be = 0
	if base.B2i32(cZ == be)|base.B2i32(bb == be) != 0 {
		goto a0
	}
	bf = Q
a1:
	aH = bf
h:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dc = m.G1
	if dc == 1 {
		l = B
		n = aF
		o = L
		p = t
		q = N
		r = 0
		goto b
	}
	g = bh
	goto B
aS:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = cL
	ba = cM
	goto aT
a3:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = P
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	bh = 0
	goto i
aU:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bb = cT
	goto aV
aW:
	cV = m.G0
	bc = cV - 16
	m.G0 = bc
	cW = *(*int32)(unsafe.Add(a, _consts[34]))
	O = cW
	P = bc
	goto aX
aY:
	if O == 0 {
		goto a4
	}
	cY = *(*int32)(unsafe.Add(a, _consts[35]))
	if cY == 0 {
		aH = O
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bd
	Q = bd
	goto aZ
a4:
	aH = 18634480
	goto h
a0:
	m.StepsLeft = b - 1
	c0 = Fn7137(m, Q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a3
	}
	bf = c0
	goto a1
a2:
	m.G0 = P + 16
	bh = aH
	goto i
C:
	if g == 0 {
		goto j
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if de != 0 {
		goto j
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if df == 0 {
		aI = B
		aJ = g
		aK = t
		Y = c + 16
		goto e
	}
j:
	bi = 0
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = base.B2i32(dg&1 == bi)
	u = bi
	goto D
E:
	if R != 0 {
		V = R
		v = u
		W = g
		X = t
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
	di = base.B2i32(S == 0)
	if S == 0 {
		V = S
		v = u
		W = g
		X = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	C = S
	T = dj
	D = f + 8
	goto F
G:
	m.StepsLeft = b - 1
	dl = Fn5738(m, C, T, D)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dm = m.G1
	if dm == bj {
		l = C
		n = u
		o = T
		p = D
		q = N
		r = bj
		goto b
	}
	U = dl
	goto H
I:
	bk = base.B2i32(U == 0)
	if U == 0 {
		V = C
		v = u
		W = bk
		X = D
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = do
	bm = bk
	goto J
K:
	bp = W
	bq = v
	goto N
L:
	bo = v
	goto M
O:
	aL = aJ
	goto P
Q:
	if aL != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds&31 != 2 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if Z == 10 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if dt != 0 {
		goto a
	}
	du = base.B2i32(Z == 0)
	if Z == 0 {
		goto a
	}
	br = Z
	bs = du
	goto R
T:
	if e&3 == 0 {
		goto a5
	}
a6:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ab = base.B2i32(dx&1 == 0)
	goto U
a5:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	dw = base.B2i32(bu&31 == 2)
	if bu&31 == 2 {
		bP = E
		d = e
		bQ = dw
		ar = aa
		as = w
		goto an
	}
	goto a6
V:
	if ab == 0 {
		goto a7
	}
	bv = ab
	bw = aa
a8:
	am = E
	an = bv
	ao = bw
	ap = w
	aq = e + 16
	goto f
a9:
	aO = aN
	x = aM
	goto W
a7:
	aM = e + 96
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto a9
	}
	bv = aN
	bw = aM
	goto a8
X:
	aP = 0
	dA = m.G1
	if dA == 2 {
		goto ba
	}
	by = aP
	bz = aP
bb:
	dH = m.G1
	if dH == 2 {
		goto bc
	}
	bA = aP
bd:
	dO = m.G1
	if dO == 0 {
		goto be
	}
	ac = by
	ad = bz
bf:
	dR = m.G1
	if dR == 0 {
		goto bg
	}
	ae = ac
bh:
	dT = m.G1
	bD = 0
	if base.B2i32(dT == bD)|base.B2i32(bA == bD) != 0 {
		goto bi
	}
	bE = ae
bj:
	aQ = bE
k:
	dW = m.G1
	if dW == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		l = E
		n = e
		o = aO
		p = x
		q = w
		r = 2
		goto b
	}
	h = bG
	goto Y
ba:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bx)))
	dG = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dF
	bz = dG
	goto bb
bl:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ae
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ad
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bG = 0
	goto l
bc:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bA = dN
	goto bd
be:
	dP = m.G0
	bB = dP - 16
	m.G0 = bB
	dQ = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = dQ
	ad = bB
	goto bf
bg:
	if ac == 0 {
		goto bm
	}
	dS = *(*int32)(unsafe.Add(a, _consts[35]))
	if dS == 0 {
		aQ = ac
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bC
	ae = bC
	goto bh
bm:
	aQ = 18634480
	goto k
bi:
	m.StepsLeft = b - 1
	dU = Fn7137(m, ae)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto bl
	}
	bE = dU
	goto bj
bk:
	m.G0 = ad + 16
	bG = aQ
	goto l
Z:
	if h == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if d8 != 0 {
		goto m
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bH == 0 {
		am = h
		an = bH
		ao = x
		ap = w
		aq = e + 16
		goto f
	}
m:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bI = 0
	y = bI
	af = base.B2i32(d9&1 == bI)
	goto aa
ab:
	if af != 0 {
		aj = h
		z = y
		ak = x
		al = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	eb = base.B2i32(ag == 0)
	if ag == 0 {
		aj = h
		z = y
		ak = ag
		al = eb
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = ec
	F = ag
	G = f + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	ee = Fn5738(m, F, ah, G)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		l = ah
		n = e
		o = y
		p = F
		q = G
		r = 3
		goto b
	}
	ai = ee
	goto ae
af:
	bJ = base.B2i32(ai == 0)
	if ai == 0 {
		aj = bJ
		z = y
		ak = F
		al = G
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = bJ
	bL = eh
	goto ag
ah:
	bM = z
	goto ai
aj:
	bN = e
	goto ak
al:
	aR = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if aR != 0 {
		E = am
		e = aR
		bt = an
		aa = ao
		w = ap
		goto S
	}
	bO = aR
	goto am
ao:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	en = *(*int32)(unsafe.Add(a, _consts[36]))
	at = base.B2i32(en == d)
	A = em
	goto ap
aq:
	if at != 0 {
		aV = at
		H = A
		goto g
	}
	aS = A & 65535
	if aS != 0 {
		aV = aS
		H = A
		goto g
	}
	aT = aS
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1679(m, d)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		l = aT
		n = d
		o = A
		p = ar
		q = as
		r = 4
		goto b
	}
	goto at
au:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	es = base.B2i32(aU == 0)
	if aU == 0 {
		goto a
	}
	bR = es
	bS = aU
	goto av
aw:
	eu = *(*int32)(unsafe.Add(a, _consts[26]))
	au = eu
	goto ax
ay:
	if au != 0 {
		cb = au
		goto aC
	}
	av = f + 4
	goto az
aA:
	I = 0
	ex = m.G1
	if ex == 2 {
		goto bn
	}
	ax = av
	bT = I
	bU = I
	bV = I
bo:
	eG = m.G1
	if eG == 2 {
		goto bp
	}
	bW = I
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	b2 = I
	az = bT
	b3 = bU
	aA = bV
bs:
	eR = m.G1
	if eR == 0 {
		goto bt
	}
	aY = b3
bu:
	eU = m.G1
	ca = 0
	if base.B2i32(eU == ca)|base.B2i32(bW == ca) != 0 {
		goto bv
	}
n:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
o:
	e6 = m.G1
	if e6 == 1 {
		l = av
		n = d
		o = H
		p = ar
		q = as
		r = 5
		goto b
	}
	goto aB
bn:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 16
	eB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aw)))
	eD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = eC
	bT = eF
	bU = eD
	bV = eE
	goto bo
bx:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	goto o
bp:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bW = eM
	goto bq
br:
	eO = m.G0
	aW = eO - 16
	m.G0 = aW
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = *(*int32)(unsafe.Add(a, _consts[26]))
	if bY != 0 {
		ay = bY
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		ay = b0
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	ay = eP
p:
	eQ = *(*int32)(unsafe.Add(a, uint32(bX+44)))
	b2 = base.B2i32(ay != eQ)
	az = aW
	b3 = ay
	aA = bX
	goto bs
bt:
	if b2 == 0 {
		goto by
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b6 != 0 {
		aX = b6
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b7
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if b9 == b8 {
		aX = b8
		goto q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	aX = eT
q:
	aY = aX
	goto bu
by:
	b4 = aA + 48
	eS = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eS + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5
	goto n
bv:
	m.StepsLeft = b - 1
	Fn7358(m, aY, aA, ax)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bx
	}
	goto n
bw:
	m.G0 = az + 16
	goto o
aD:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+93))))
	aZ = base.B2i32(e8 != 1)
	goto aE
aF:
	if aZ != 0 {
		cc = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
		cd = cc << 2
		aC = cd + 4
		J = cd
		a0 = cc
		goto aG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d+52)))
	ce = fa
	goto aL
aH:
	m.StepsLeft = b - 1
	fc = Fn2867(m, aC)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		l = aC
		n = d
		o = H
		p = J
		q = a0
		r = 6
		goto b
	}
	K = fc
	goto aI
aJ:
	if a0 == 0 {
		goto r
	}
	if J == 0 {
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d+52)))
	base.MemoryCopy(m, K, ff, J)
r:
	*(*int32)(unsafe.Add(a, uint32(K+J))) = d
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(d+93))) = uint8(fg)
	*(*int32)(unsafe.Add(a, uint32(d+52))) = K
	goto aK
aM:
	fi = *(*int32)(unsafe.Add(a, _consts[26]))
	if fi == 0 {
		goto bz
	}
bA:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(c+93))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ce
	a2 = 65535
	cg = H&a2 + 1
	if uint32(cg) < uint32(a2) {
		goto bB
	}
	ch = a2
bC:
	*(*uint16)(unsafe.Add(a, uint32(c+88))) = uint16(ch)
	goto a
bz:
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	fj = *(*int32)(unsafe.Add(a, uint32(aD+184)))
	fk = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	if fj == fk {
	}
	a1 = aD + 48
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	cf = fl - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cf
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cf
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fm == 0 {
		goto bD
	}
bE:
	goto bA
bD:
	*(*int32)(unsafe.Add(a, uint32(aD+44))) = 0
	goto bE
bB:
	ch = cg
	goto bC
aN:
	m.G0 = f + 16
	goto aO
}
func Fn1722(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b4, b5, b6, b7, b8, i, b9, ca, cb, cc, cd, ce, cf, c, f int32
	var aW, t, u, v, w, cg, ch, ci, cj, ck, cl, cm, x, cn, y, co int32
	var as, aX, at, aY, cp, H, cq, au, cr, cs, I, J, ct, cu, cv, cw int32
	var cx, K, cy, cz, aZ, cA, o, L, cB, a0, a1, cC, a2, e, cD, z int32
	var cE, av, a3, aw, a4, cF, N, cG, ax, cH, cI, O, P, cJ, cK, cL int32
	var cM, cN, Q, cO, cP, a5, cQ, p, a6, cR, q, ay, cS, a7, cT, cU int32
	var cV, cW, cX, j, cY, cZ, c0, c1, c2, c3, c4, az, a8, a9, ba, bb int32
	var bc, A, c5, c6, c7, c8, c9, da, db, aA, dc, dd, bd, aB, aC, B int32
	var de, be, g, bf, bg, R, C, df, dg, S, dh, bh, aD, bi, aE, T int32
	var di, bj, aF, dj, dk, dl, dm, dn, bk, do, dp, bl, bm, dq, dr, ds int32
	var dt, du, dv, dw, bn, dx, dy, bo, dz, U, V, dA, dB, bp, W, dC int32
	var bq, dD, dE, br, aG, dF, dG, dH, dI, dJ, dK, dL, bs, dM, dN, dO int32
	var bt, dP, h, dQ, dR, bu, dS, bv, r, X, dT, aH, dU, dV, Y, D int32
	var E, dW, dX, bw, dY, bx, dZ, d0, by, s, Z, aa, bz, d1, bA, aI int32
	var aJ, aK, aL, d2, F, aM, d3, bB, aN, d4, bC, bD, bE, bF, bG, d5 int32
	var d6, d7, d8, d9, ea, k, eb, ec, ed, bH, ee, ab, ef, ac, ad, eg int32
	var bI, eh, bJ, l, bK, aO, ei, ej, bL, ek, bM, el, ae, aP, em, aQ int32
	var en, eo, aR, ep, bN, G, af, eq, bO, er, es, et, bP, bQ, eu, bR int32
	var ev, ag, bS, ew, ex, bT, bU, bV, bW, bX, bY, aS, aT, ah, ai, bZ int32
	var b0, ey, b1, aU, aj, ez, b2, eA, eB, eC, eD, b3, ak, eE, aV, eF int32
	var al, am, an, ao, ap, aq, ar, eG, eH, eI, eJ, eK, eL, n, eM, eN int32
	var eO int32
	var eP, eQ int64
	d = 0
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	c = l0
	f = l1
	aW = d
	t = d
	u = d
	v = d
	w = d
s:
	cg = m.G1
	if cg == 2 {
		goto t
	}
	x = d
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	L = aW
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	q = L
	ay = t
y:
	cS = m.G1
	a7 = 0
	if base.B2i32(cS == a7)|base.B2i32(x == a7) != 0 {
		goto z
	}
	ab = ay
A:
	ef = m.G1
	if ef == 0 {
		goto B
	}
	ac = q
	ad = ab
e:
	eg = m.G1
	if eg == 0 {
		goto C
	}
	bJ = ac
D:
	l = c
	bK = bJ
	aO = ad
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	ae = bK
	aP = aO
G:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(x == 1) != 0 {
		goto H
	}
	aR = ae
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	G = aR
	af = aP
K:
	eq = m.G1
	if af != 0 {
		goto L
	}
	bO = 1
M:
	if bO != 0 {
		goto N
	}
	bQ = G
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	bW = l
	bX = bQ
	bY = af
	aS = v
Q:
	aT = bW
	ah = bX
	ai = bY
	bZ = u
	b0 = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto S
	}
	aU = bZ
	aj = b0
T:
	ez = m.G1
	b2 = 0
	if aj&base.B2i32(ez == b2) == b2 {
		goto U
	}
	ak = ai
V:
	eE = m.G1
	if eE == 0 {
		goto W
	}
a:
	m.StepsLeft = b
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b9
	f = cf
	aW = ca
	t = cb
	u = cc
	v = cd
	w = ce
	goto s
d:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ar
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aq
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 28
	m.StepsLeft = b
	return
t:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = cm
	goto u
v:
	y = 0
	co = m.G0
	as = co - 16
	m.G0 = as
	if c == y {
		o = y
		goto b
	}
	if c&3 != 0 {
		o = y
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[26]))
	if aX == 0 {
		goto X
	}
	H = aX
Y:
	if H != 0 {
		goto Z
	}
aa:
	au = H
g:
	m.StepsLeft = b - 1
	cr = Fn2724(m, au)
	a = m.M
	b = m.StepsLeft
	I = cr
ab:
	J = 0
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ct == J {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+36)))
	if cv == I {
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if cw&128 == 0 {
		o = J
		goto b
	}
h:
	cx = *(*int32)(unsafe.Add(a, uint32(I+1340)))
	if cx == 0 {
		o = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(K+28))))
	if cy&1 == 0 {
		o = J
		goto b
	}
	eP = *(*int64)(unsafe.Add(a, uint32(K+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aZ = base.I32_wrap_i64(int64(uint64(eP*base.I64_extend_i32_u(c-cz)) >> 48))
	cA = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(aZ)>>3)&8188+316)))
	o = int32(uint32(cA^-1)>>(uint(aZ)%32)) & 1
b:
	m.G0 = as + 16
	if o != 0 {
		goto a
	}
	L = base.B2i32(c == 0)
	goto w
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(H+328)))
	I = cs
	goto ab
X:
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = y
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if aY == 0 {
		au = y
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	H = cp
	goto Y
Z:
	cq = *(*int32)(unsafe.Add(a, _consts[38]))
	if cq == 0 {
		goto ac
	}
	goto aa
x:
	if L != 0 {
		ac = L
		ad = t
		goto e
	}
	a0 = c & 3
	if a0 != 0 {
		ac = a0
		ad = t
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = base.B2i32(a1&31 != 28)
	if a1&31 != 28 {
		ac = cC
		ad = t
		goto e
	}
	a2 = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(a2+68)))
	if e == 0 {
		goto a
	}
	if e&3 == 0 {
		goto ae
	}
af:
	if e == 10 {
		goto a
	}
	z = 0
	cE = m.G0
	av = cE - 16
	m.G0 = av
	if e == z {
		p = z
		goto c
	}
	if e&3 != 0 {
		p = z
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a3 == 0 {
		goto ag
	}
	N = a3
ah:
	if N != 0 {
		goto ai
	}
aj:
	ax = N
i:
	m.StepsLeft = b - 1
	cH = Fn2724(m, ax)
	a = m.M
	b = m.StepsLeft
	O = cH
ak:
	P = 0
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if cJ == P {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+36)))
	if cL == O {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if cM&128 == 0 {
		p = P
		goto c
	}
j:
	cN = *(*int32)(unsafe.Add(a, uint32(O+1340)))
	if cN == 0 {
		p = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q+28))))
	if cO&1 == 0 {
		p = P
		goto c
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(Q+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	a5 = base.I32_wrap_i64(int64(uint64(eQ*base.I64_extend_i32_u(e-cP)) >> 48))
	cQ = *(*int32)(unsafe.Add(a, uint32(Q+int32(uint32(a5)>>3)&8188+316)))
	p = int32(uint32(cQ^-1)>>(uint(a5)%32)) & 1
c:
	m.G0 = av + 16
	if p != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	cR = base.B2i32(a6&8223 == 8194)
	if a6&8223 == 8194 {
		goto a
	}
	q = e
	ay = cR
	goto y
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD&31 == 28 {
		a2 = e
		goto ad
	}
	goto af
al:
	cI = *(*int32)(unsafe.Add(a, uint32(N+328)))
	O = cI
	goto ak
ag:
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = aw
	if aw == 0 {
		ax = z
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if a4 == 0 {
		ax = z
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	N = cF
	goto ah
ai:
	cG = *(*int32)(unsafe.Add(a, _consts[38]))
	if cG == 0 {
		goto al
	}
	goto aj
z:
	cT = m.G1
	if cT == 2 {
		goto am
	}
	az = q
	a8 = d
	a9 = d
	ba = d
	bb = d
	bc = d
	A = c
an:
	c5 = m.G1
	if c5 == 2 {
		goto ao
	}
	aA = d
ap:
	dc = m.G1
	if dc == 0 {
		goto aq
	}
	aB = a8
	aC = a9
	B = bc
ar:
	de = m.G1
	if aC != 0 {
		goto as
	}
	be = 1
at:
	if be == 0 {
		aN = aB
		goto k
	}
	g = az
	bf = aB
	bg = aC
	R = ba
	C = bb
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto av
	}
	S = bf
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	aE = S
	T = bg
ay:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(aA == bj) != 0 {
		goto az
	}
	h = R
aA:
	dQ = m.G1
	if dQ == 0 {
		goto aB
	}
	r = aE
	X = C
aC:
	dT = m.G1
	if dT == 0 {
		goto aD
	}
	Y = T
	D = h
	E = X
aE:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aA == 1) != 0 {
		goto aF
	}
	bx = Y
aG:
	dZ = m.G1
	if dZ == 0 {
		goto aH
	}
	by = r
aI:
	s = by
	Z = D
	aa = E
f:
	if s != 0 {
		goto aJ
	}
	bz = g + 16
aK:
	d1 = m.G1
	if d1 != 0 {
		goto aL
	}
	bA = bz
aM:
	aI = s
	aJ = Z
	aK = aa
	aL = bA
l:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
	bB = aI
aO:
	aN = bB
k:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ee = m.G1
	if ee == 1 {
		al = c
		am = q
		an = ay
		ao = u
		ap = v
		aq = w
		ar = 0
		goto d
	}
	ab = bH
	goto A
am:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = c4
	a8 = cZ
	a9 = c0
	ba = c1
	bb = c2
	bc = c3
	A = cY
	goto an
n:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bG
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = B
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 28
	bH = 0
	goto m
ao:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aA = db
	goto ap
aq:
	dd = m.G0
	bd = dd - 16
	m.G0 = bd
	aB = 1
	aC = base.B2i32(az == A)
	B = bd
	goto ar
as:
	be = de
	goto at
av:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	S = base.B2i32(dg&1 == 0)
	goto aw
ax:
	if S == 0 {
		goto aQ
	}
	bi = S
aR:
	aI = bi
	aJ = R
	aK = C
	aL = g + 16
	goto l
aS:
	aE = aD
	T = bh
	goto ay
aQ:
	bh = g + 96
	aD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if aD != 0 {
		goto aS
	}
	bi = aD
	goto aR
az:
	aF = 0
	dj = m.G1
	if dj == 2 {
		goto aT
	}
	bl = aF
	bm = aF
aU:
	dq = m.G1
	if dq == 2 {
		goto aV
	}
	bn = aF
aW:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	U = bl
	V = bm
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	W = U
a0:
	dC = m.G1
	bq = 0
	if base.B2i32(dC == bq)|base.B2i32(bn == bq) != 0 {
		goto a1
	}
	br = W
a2:
	aG = br
o:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dP = m.G1
	if dP == 1 {
		bC = aE
		bD = T
		bE = R
		bF = C
		bG = 0
		goto n
	}
	h = bt
	goto aA
aT:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = do
	bm = dp
	goto aU
a4:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = W
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = V
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bt = 0
	goto p
aV:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bn = dw
	goto aW
aX:
	dy = m.G0
	bo = dy - 16
	m.G0 = bo
	dz = *(*int32)(unsafe.Add(a, _consts[34]))
	U = dz
	V = bo
	goto aY
aZ:
	if U == 0 {
		goto a5
	}
	dB = *(*int32)(unsafe.Add(a, _consts[35]))
	if dB == 0 {
		aG = U
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bp
	W = bp
	goto a0
a5:
	aG = 18634480
	goto o
a1:
	m.StepsLeft = b - 1
	dD = Fn7137(m, W)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a4
	}
	br = dD
	goto a2
a3:
	m.G0 = V + 16
	bt = aG
	goto p
aB:
	if h == 0 {
		goto q
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dR != 0 {
		goto q
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bu == 0 {
		aI = bu
		aJ = h
		aK = C
		aL = g + 16
		goto l
	}
q:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bv = 0
	r = bv
	X = base.B2i32(dS&1 == bv)
	goto aC
aD:
	if X != 0 {
		s = r
		Z = h
		aa = X
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	dU = base.B2i32(aH == 0)
	if aH == 0 {
		s = r
		Z = h
		aa = dU
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = aH
	D = dV
	E = B + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	dX = Fn5738(m, Y, D, E)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dY = m.G1
	if dY == bw {
		bC = r
		bD = Y
		bE = D
		bF = E
		bG = bw
		goto n
	}
	bx = dX
	goto aG
aH:
	if bx == 0 {
		s = r
		Z = D
		aa = E
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	by = d0
	goto aI
aJ:
	bz = s
	goto aK
aL:
	bA = g
	goto aM
aN:
	F = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = base.B2i32(F != 0)
	d3 = base.B2i32(F == A)
	if F == A {
		aN = aM
		goto k
	}
	if F != 0 {
		g = F
		bf = aM
		bg = d3
		R = aJ
		C = aK
		goto au
	}
	bB = aM
	goto aO
aP:
	m.G0 = B + 16
	bH = aN
	goto m
B:
	if ab != 0 {
		l = q
		bK = q
		aO = ab
		goto E
	}
	goto a
C:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = base.B2i32(bI&8223 == 8194)
	if bI&8223 == 8194 {
		goto a
	}
	bJ = eh
	goto D
F:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if ej != 0 {
		goto a6
	}
	bM = aO
a7:
	el = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = el
	aP = bM
	goto G
a6:
	bL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bL <= ek {
		goto a
	}
	bM = bL
	goto a7
H:
	aQ = 1
	m.StepsLeft = b - 1
	en = Fn5741(m, ae, l, aQ)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == aQ {
		al = l
		am = ae
		an = aP
		ao = u
		ap = v
		aq = w
		ar = aQ
		goto d
	}
	aR = en
	goto I
J:
	if aR != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bN
	af = base.B2i32(bN == 0)
	goto K
L:
	bO = eq
	goto M
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(x == 2) != 0 {
		goto a8
	}
	bP = G
a9:
	bQ = bP
	goto O
a8:
	m.StepsLeft = b - 1
	es = Fn1353(m, G, l)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		al = l
		am = G
		an = af
		ao = u
		ap = v
		aq = w
		ar = 2
		goto d
	}
	bP = es
	goto a9
P:
	bR = f + 4
	ev = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ev + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l+56)))
	switch ag {
	case 0, 6:
		goto a
	default:
	}
	bS = ag + 12
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if ew&4 != 0 {
		goto ba
	}
	bT = bS
bb:
	bU = ag + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 0 {
		goto a
	}
	bW = 0
	bX = bT
	bY = bV
	aS = bU
	goto Q
ba:
	ex = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = ex
	goto bb
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aU = b1
	aj = base.B2i32(b1 == 0)
	goto T
U:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(x == 3) != 0 {
		goto bc
	}
bd:
	eC = m.G1
	if eC != 0 {
		goto be
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	b3 = eD
bf:
	ak = b3
	goto V
bc:
	m.StepsLeft = b - 1
	Fn1722(m, aU, f)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		al = aT
		am = ah
		an = ai
		ao = aU
		ap = aS
		aq = aj
		ar = 3
		goto d
	}
	goto bd
be:
	b3 = ai
	goto bf
W:
	aV = aT + 1
	eF = base.B2i32(uint32(aV) < uint32(ak))
	if uint32(aV) < uint32(ak) {
		aT = aV
		ah = ah + 4
		ai = ak
		bZ = eF
		b0 = aj
		goto R
	}
	goto a
	goto a
}
func Fn2081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, c, n, o, y, ak, al, am, an, ao, ap, bx, by, bz, bA, bB int32
	var bC, bD, aq, bE, ar, as, at, g, bF, Q, au, av, z, aw, ax, R int32
	var ay, az, aA, aB, aC, aD, d, j, k, p, aE, S, bG, A, bH, aF int32
	var bI, bJ, q, bK, T, U, bL, V, bM, aG, aH, bN, aI, aJ, aK, B int32
	var bO, aL, bP, bQ, W, i, X, aM, Y, t, bR, C, bS, aN, aO, D int32
	var aP, aQ, aR, bT, E, bU, Z, aS, aT, aa, ab, aU, bV, F, bW, ac int32
	var bX, bY, r, ad, G, l, aV, ae, H, u, aW, aX, aY, aZ, a0, a1 int32
	var bZ, I, b0, af, ag, J, a2, K, a3, a4, ah, a5, b1, L, b2, a6 int32
	var ai, a7, b3, N, b4, aj, b5, O, P, s, v, w, b6, b7, a8, a9 int32
	var ba, bb, bc, bd, b8, be, b9, bf, bg, bh, x, ca, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	h = 0
	bi = m.G1
	if bi == 2 {
		goto d
	}
	c = l0
	n = l1
	o = l2
	y = l3
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
e:
	bx = m.G1
	if bx == 2 {
		goto f
	}
	aq = h
g:
	bE = m.G1
	if bE == 0 {
		goto h
	}
	at = ak
	g = an
i:
	bF = m.G1
	if bF == 0 {
		goto j
	}
	aB = n
	aC = at
	aD = al
	d = am
	j = ao
	k = ap
k:
	p = aB
	aE = aC
	S = aD
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if bG == 0 {
		goto m
	}
	A = aE
n:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(aq == aF) != 0 {
		goto o
	}
	q = S
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	U = p
r:
	bL = m.G1
	if bL == 0 {
		aH = U
		goto s
	}
	V = U
t:
	bM = m.G1
	if q != 0 {
		goto u
	}
	aG = 1
v:
	if aG == 0 {
		B = V
		goto w
	}
	aH = V
s:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	B = aH
w:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	bh = q
z:
	x = bh
a:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bn
	n = bw
	o = bo
	y = bp
	ak = bq
	al = br
	am = bs
	an = bt
	ao = bu
	ap = bv
	goto e
B:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 40
	m.StepsLeft = b
	return 0
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = bD
	goto g
h:
	ar = m.G0
	as = ar - 16
	m.G0 = as
	at = ar
	g = as
	goto i
j:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn8127(m, 24)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto D
	}
	if o != 0 {
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z != 0 {
		goto E
	}
	az = n
	aA = z
F:
	aB = az
	aC = av
	aD = aA
	d = Q
	j = au
	k = av + au
	goto k
C:
	*(*int32)(unsafe.Add(a, _consts[40])) = 6
	x = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[40])) = 48
	x = 0
	goto a
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(z) <= uint32(aw) {
		goto G
	}
	R = z - aw
	if uint32(n) < uint32(R) {
		goto H
	}
	ay = R
I:
	az = ay
	aA = R
	goto F
G:
	ax = 0
	if o != ax {
	}
	m.StepsLeft = b - 1
	Fn8128(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = 6
	x = ax
	goto a
H:
	ay = n
	goto I
m:
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	A = p * k
	goto n
o:
	m.StepsLeft = b - 1
	bI = Fn7936(m, A, 3, 131106, -1, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto B
	}
	q = bI
	goto p
q:
	if q != -1 {
		V = p
		goto t
	}
	T = int32(uint32(p) >> 1)
	if T != 0 {
		p = T
		aE = A
		S = q
		goto l
	}
	U = T
	goto r
u:
	aG = bM
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[40]))
	if aI != 0 {
		goto J
	}
	aJ = 48
K:
	aK = 0
	if o != aK {
	}
	m.StepsLeft = b - 1
	Fn8128(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = aJ
	x = aK
	goto a
J:
	aJ = aI
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(d+aL))) = j
	bP = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	bQ = *(*int32)(unsafe.Add(a, _consts[41]))
	W = bQ
	i = 0
	X = bP
	aM = B
	Y = h
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		goto M
	}
	D = W
N:
	aP = *(*int32)(unsafe.Add(a, _consts[39]))
	aQ = 0
	if D <= aQ {
		goto O
	}
	aR = aQ
P:
	r = D
	ad = D
	G = aP
	l = aR
c:
	aV = 0
	if ad <= aV {
		goto Q
	}
	ae = aV
R:
	H = ae + l + t
	u = H + i
	*(*int32)(unsafe.Add(a, uint32(u))) = t + l + i
	aW = u + 8
	*(*int32)(unsafe.Add(a, uint32(aW))) = j
	if r != 0 {
		goto S
	}
	a1 = 12
	bZ = m.G0
	I = bZ - 16
	m.G0 = I
	m.StepsLeft = b - 1
	Fn6364(m, I+a1)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(g+a1) < uint32(b0) {
		goto T
	}
	af = -1
U:
	*(*int32)(unsafe.Add(a, _consts[41])) = af
	m.G0 = I + 16
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	J = u + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	K = u + 4
	a3 = 0
	if af <= a3 {
		goto V
	}
	a4 = a3
W:
	*(*int32)(unsafe.Add(a, uint32(K))) = i + (t + (l + a4))
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	if ah != 0 {
		goto X
	}
	a5 = 12
	b1 = m.G0
	L = b1 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	Fn6364(m, L+a5)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(g+a5) < uint32(b2) {
		goto Y
	}
	a6 = -1
Z:
	*(*int32)(unsafe.Add(a, _consts[41])) = a6
	m.G0 = L + 16
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	if ai != 0 {
		goto aa
	}
	a7 = 12
	b3 = m.G0
	N = b3 - 16
	m.G0 = N
	m.StepsLeft = b - 1
	Fn6364(m, N+a7)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(g+a7) < uint32(b4) {
		goto ab
	}
	aj = -1
ac:
	*(*int32)(unsafe.Add(a, _consts[41])) = aj
	m.G0 = N + 16
	b5 = *(*int32)(unsafe.Add(a, _consts[41]))
	O = aj
	P = b5
	s = ag
	v = K
	w = J
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 - s
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = 0
	if a8 < O {
		goto ad
	}
	a9 = a8 - s
ae:
	*(*int32)(unsafe.Add(a, uint32(v))) = b7 + a9
	ba = i + H
	*(*int32)(unsafe.Add(a, uint32(ba+24))) = X
	*(*int32)(unsafe.Add(a, uint32(ba+16))) = c
	bb = i + k
	bc = 1
	bd = aM - bc
	if bd != 0 {
		W = P
		i = bb
		X = u
		aM = bd
		Y = Y + bc
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b8
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	be = c + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = b9 + B
	bf = c + 4
	bg = bb + (H - k)
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if y != 0 {
		goto af
	}
ag:
	if o != 0 {
	}
	bh = d
	goto z
ah:
	bT = m.G0
	E = bT - 16
	m.G0 = E
	m.StepsLeft = b - 1
	Fn6364(m, E+12)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g+8) < uint32(bU) {
		goto ai
	}
	Z = -1
aj:
	*(*int32)(unsafe.Add(a, _consts[41])) = Z
	m.G0 = E + 16
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	aT = 0
	if Z <= aT {
		goto ak
	}
	aa = aT
al:
	ab = *(*int32)(unsafe.Add(a, _consts[41]))
	if ab != 0 {
		goto am
	}
	aU = 12
	bV = m.G0
	F = bV - 16
	m.G0 = F
	m.StepsLeft = b - 1
	Fn6364(m, F+aU)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(g+aU) < uint32(bW) {
		goto an
	}
	ac = -1
ao:
	*(*int32)(unsafe.Add(a, _consts[41])) = ac
	m.G0 = F + 16
	bX = *(*int32)(unsafe.Add(a, _consts[39]))
	bY = *(*int32)(unsafe.Add(a, _consts[41]))
	r = bY
	ad = ac
	G = bX
	l = aa
	goto c
M:
	bR = m.G0
	C = bR - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Fn6364(m, C+12)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(g+8) < uint32(bS) {
		goto ap
	}
	aN = -1
aq:
	*(*int32)(unsafe.Add(a, _consts[41])) = aN
	m.G0 = C + 16
	aO = *(*int32)(unsafe.Add(a, _consts[41]))
	if aO == 0 {
		goto ah
	}
	D = aO
	goto N
ap:
	aN = 1
	goto aq
O:
	aR = aP
	goto P
ai:
	Z = 1
	goto aj
ak:
	aa = aS
	goto al
am:
	r = ab
	ad = ab
	G = aS
	l = aa
	goto c
an:
	ac = 1
	goto ao
Q:
	ae = j - G
	goto R
S:
	aX = i + H
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = j
	aY = 0
	if r <= aY {
		goto ar
	}
	aZ = aY
as:
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = l + aZ + t + i
	a0 = ae + (l + (k*Y + t))
	O = r
	P = r
	s = G
	v = a0 + 4
	w = a0 + 12
	goto b
ar:
	aZ = j
	goto as
T:
	af = 1
	goto U
V:
	a4 = a2
	goto W
X:
	O = ah
	P = ah
	s = ag
	v = K
	w = J
	goto b
Y:
	a6 = 1
	goto Z
aa:
	O = ai
	P = ai
	s = ag
	v = K
	w = J
	goto b
ab:
	aj = 1
	goto ac
ad:
	a9 = s
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	goto ag
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn2198(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bU, bV, bW, bX, bY, r, bZ, b0, b1, b2, b3, b4, b5, c, aQ int32
	var G, H, s, t, I, b6, b7, b8, b9, ca, cb, cc, e, cd, z, ce int32
	var cf, aR, aS, W, aj, X, cg, J, aT, ak, al, am, ch, aU, ci, cj int32
	var aV, aW, ck, K, an, cl, aX, cm, cn, aY, co, aZ, a0, ao, a1, d int32
	var u, A, f, cp, L, a2, ap, aq, ar, cq, a3, cr, cs, a4, a5, ct int32
	var a6, cu, a7, cv, Y, as, cw, cx, cy, cz, cA, cB, cC, cD, Z, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, a8, cM, cN, a9, cO, ba, cP, cQ, cR int32
	var cS, cT, bb, cU, cV, cW, cX, cY, bc, cZ, v, bd, c0, N, c1, c2 int32
	var c3, c4, be, p, c5, c6, bf, bg, at, aa, w, c7, ab, au, av, c8 int32
	var c9, da, bh, db, bi, dc, bj, dd, ac, aw, de, df, dg, dh, di, dj int32
	var dk, dl, ad, dm, dn, do, dp, dq, dr, ds, dt, bk, du, dv, bl, dw int32
	var bm, dx, dy, dz, dA, dB, bn, dC, dD, dE, dF, dG, bo, dH, B, bp int32
	var dI, O, dJ, dK, dL, dM, bq, x, dN, dO, br, bs, ax, C, D, dP int32
	var ae, ay, az, dQ, dR, dS, bt, dT, dU, aA, dV, af, P, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, ag, d4, d5, d6, d7, d8, d9, ea, eb, bu, ec int32
	var ed, bv, ee, bw, ef, eg, eh, ei, ej, bx, ek, el, em, en, eo, by int32
	var ep, E, eq, er, bz, es, et, eu, bA, aB, ev, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, aC, F, Q, R, S, T, U, V int32
	var ew, ex, ey, ah, aD, aE, aF, aG, aH, aI, ez, eA, eB, ai, aJ, aK int32
	var aL, aM, aN, aO, eC, eD, eE, aP, bO, bP, bQ, bR, bS, bT, eF, eG int32
	var eH, g, h, i, j, k, l, n, o, eI, eJ, eK, eL, eM, eN, y int32
	var eO, eP, eQ int32
	q = 0
	bU = m.G1
	if bU == 2 {
		goto f
	}
	c = l0
	aQ = q
	G = q
	H = q
	s = q
	t = q
	I = q
g:
	b6 = m.G1
	if b6 == 2 {
		goto h
	}
	e = q
i:
	cd = m.G1
	if cd != 0 {
		goto j
	}
	z = base.B2i32(c == 0)
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	W = z
	aj = H
	X = I
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	al = G
	am = aj
o:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(e == aU) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	aV = al
	aW = am
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	ao = W
	a1 = aV
	d = aW
	u = s
	A = t
	f = X
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aq = ao
	ar = a1
w:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	a4 = aq
	a5 = ar
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	Y = a4
	as = a5
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	v = Y
E:
	bd = 1
	c0 = m.G1
	if c0 != 0 {
		goto F
	}
	N = base.B2i32(v&bd == 0)
G:
	c1 = m.G1
	if N|c1 == 0 {
		p = v >> (uint(bd) % 32)
		goto H
	}
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	be = A
J:
	p = be
H:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	at = v
	aa = N
	w = u
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	av = at
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	bh = av
R:
	db = m.G1
	if db == 0 {
		goto S
	}
	ac = bh
	aw = aa
T:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	B = ac
V:
	bp = 1
	dI = m.G1
	if dI != 0 {
		goto W
	}
	O = base.B2i32(B&bp == 0)
X:
	dJ = m.G1
	if O|dJ == 0 {
		x = B >> (uint(bp) % 32)
		goto Y
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	bq = B
aa:
	x = bq
Y:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	ax = c
	C = O
	D = w
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	az = ax
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	dS = m.G1
	if dS == 0 {
		goto ah
	}
	bt = az
ai:
	dT = m.G1
	if dT == 0 {
		goto aj
	}
	af = bt
	P = d
ak:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
	E = af
am:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto an
	}
	bz = base.B2i32(E&1 == 0)
ao:
	if eq|bz != 0 {
		goto ap
	}
	aB = E >> 1
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	F = aB
	Q = x
	R = C
	S = P
	T = D
	U = p
	V = f
b:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	ey = m.G1
	if ey == 0 {
		goto au
	}
	ah = F
	aD = Q
	aE = R
	aF = S
	aG = T
	aH = U
	aI = V
av:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
ax:
	eB = m.G1
	if eB == 0 {
		goto ay
	}
	ai = ah
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	aO = aI
az:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
aB:
	eE = m.G1
	if eE == 0 {
		goto aC
	}
	aP = ai
	bO = aJ
	bP = aK
	bQ = aL
	bR = aM
	bS = aN
	bT = aO
aD:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	eH = m.G1
	if eH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bZ
	aQ = b5
	G = b0
	H = b1
	s = b2
	t = b3
	I = b4
	goto g
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = o
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return 0
h:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e = cc
	goto i
j:
	z = aQ
	goto k
l:
	if z != 0 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	if c&3 != 0 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aS = aR & -2
	W = aS
	aj = aS
	X = aR
	goto m
n:
	J = aj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = base.B2i32(J == 17886768)
	if J == 17886768 {
		aV = aT
		aW = J
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ak != 0 {
		J = ak
		goto aH
	}
	al = aT
	am = ak
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, W, 17886768)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = W
		i = al
		j = am
		k = s
		l = t
		n = X
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	K = c + 20
	an = X & 1
	if an != 0 {
		goto aI
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	aX = cl
aJ:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aX+60))))
	cn = *(*int32)(unsafe.Add(a, _consts[42]))
	aY = cn + cm
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if co&31 != 12 {
		ah = c
		aD = K
		aE = an
		aF = K
		aG = s
		aH = t
		aI = aY
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	ao = a0
	a1 = an
	d = K
	u = a0
	A = aZ
	f = aY
	goto u
aI:
	aX = K
	goto aJ
v:
	L = ao
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.B2i32(L == 17886768)
	if L == 17886768 {
		a4 = L
		a5 = a2
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ap != 0 {
		L = ap
		goto aK
	}
	aq = ap
	ar = a2
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, u, 17886768)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cr = m.G1
	if cr == a3 {
		g = c
		h = aq
		i = ar
		j = d
		k = u
		l = A
		n = f
		o = a3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a6 = A & 1
	if a6 != 0 {
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = cu
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(a7+48)))
	Y = cv
	as = a6
	goto C
aL:
	a7 = d
	goto aM
D:
	cx = m.G1
	if cx == 2 {
		goto aN
	}
	Z = Y
aO:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto aP
	}
	a8 = 0
aQ:
	if base.B2i32(cE == 0)|base.B2i32(a8 == 0) != 0 {
		goto aR
	}
	a9 = Z
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		g = c
		h = Y
		i = as
		j = d
		k = u
		l = A
		n = f
		o = 2
		goto a
	}
	v = bc
	goto E
aN:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	Z = cD
	goto aO
aU:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + bb
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = Z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + bb
	bc = 0
	goto c
aP:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a8 = cL
	goto aQ
aR:
	m.StepsLeft = b - 1
	cM = Fn2999(m, Z, 1864)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aU
	}
	a9 = cM
	goto aS
aT:
	ba = 1
	bc = a9<<(uint(ba)%32) | ba
	goto c
F:
	N = as
	goto G
I:
	m.StepsLeft = b - 1
	c3 = Fn4175(m, v)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = c
		h = v
		i = N
		j = d
		k = u
		l = A
		n = f
		o = 3
		goto a
	}
	be = c3
	goto J
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c6&31 != 12 {
		ai = c
		aJ = v
		aK = N
		aL = d
		aM = u
		aN = p
		aO = f
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	at = bg
	aa = bg
	w = bf
	goto L
M:
	ab = at
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17886768 {
		bh = ab
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if au != 0 {
		ab = au
		goto aV
	}
	av = au
	goto N
O:
	m.StepsLeft = b - 1
	Fn2295(m, aa, 17886768)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = c
		h = av
		i = aa
		j = d
		k = w
		l = p
		n = f
		o = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bi = w & 1
	if bi != 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = dc
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(bj+52)))
	ac = dd
	aw = bi
	goto T
aW:
	bj = d
	goto aX
U:
	df = m.G1
	if df == 2 {
		goto aY
	}
	ad = ac
aZ:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto a0
	}
	bk = 0
a1:
	if base.B2i32(dm == 0)|base.B2i32(bk == 0) != 0 {
		goto a2
	}
	bl = ad
a3:
	dw = m.G1
	if dw == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dH = m.G1
	if dH == 1 {
		g = c
		h = ac
		i = aw
		j = d
		k = w
		l = p
		n = f
		o = 5
		goto a
	}
	B = bo
	goto V
aY:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ad = dl
	goto aZ
a5:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bn
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ad
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bn
	bo = 0
	goto d
a0:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bk = dt
	goto a1
a2:
	m.StepsLeft = b - 1
	du = Fn2999(m, ad, 1864)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a5
	}
	bl = du
	goto a3
a4:
	bm = 1
	bo = bl<<(uint(bm)%32) | bm
	goto d
W:
	O = aw
	goto X
Z:
	m.StepsLeft = b - 1
	dL = Fn4175(m, B)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = c
		h = B
		i = O
		j = d
		k = w
		l = p
		n = f
		o = 6
		goto a
	}
	bq = dL
	goto aa
ab:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO&31 != 12 {
		aP = c
		bO = x
		bP = O
		bQ = d
		bR = w
		bS = p
		bT = f
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	ax = bs
	C = bs
	D = br
	goto ac
ad:
	ae = ax
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17886768 {
		bt = ae
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto a6
	}
	az = ay
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2295(m, C, 17886768)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = az
		h = x
		i = C
		j = d
		k = D
		l = p
		n = f
		o = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if D&1 == 0 {
		goto a7
	}
	aA = d
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(aA+56)))
	af = dV
	P = aA
	goto ak
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = dU
	goto a8
al:
	dX = m.G1
	if dX == 2 {
		goto a9
	}
	ag = af
ba:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto bb
	}
	bu = 0
bc:
	if base.B2i32(d4 == 0)|base.B2i32(bu == 0) != 0 {
		goto bd
	}
	bv = ag
be:
	ee = m.G1
	if ee == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ep = m.G1
	if ep == 1 {
		g = af
		h = x
		i = C
		j = P
		k = D
		l = p
		n = f
		o = 8
		goto a
	}
	E = by
	goto am
a9:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ag = d3
	goto ba
bg:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bx
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ag
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bx
	by = 0
	goto e
bb:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bu = eb
	goto bc
bd:
	m.StepsLeft = b - 1
	ec = Fn2999(m, ag, 1864)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bg
	}
	bv = ec
	goto be
bf:
	bw = 1
	by = bv<<(uint(bw)%32) | bw
	goto e
an:
	bz = P
	goto ao
ap:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 9) != 0 {
		goto bh
	}
	bA = E
bi:
	aB = bA
	goto aq
bh:
	m.StepsLeft = b - 1
	et = Fn4175(m, E)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = E
		h = x
		i = C
		j = P
		k = D
		l = p
		n = f
		o = 9
		goto a
	}
	bA = et
	goto bi
ar:
	bB = f + p
	bC = int32(uint32(bB*-862048943)>>15) | bB*1520566272 ^ f
	bD = int32(uint32(bC*461845907)>>21) | bC*967612416
	bE = bD + x
	bF = int32(uint32(bE*-862048943)>>15) | bE*1520566272 ^ bD
	bG = int32(uint32(bF*461845907)>>21) | bF*967612416
	bH = bG + aB
	bI = int32(uint32(bH*-862048943)>>15) | bH*1520566272 ^ bG
	bJ = int32(uint32(bI*461845907)>>21) | bI*967612416
	bK = 16
	bL = (int32(uint32(bJ)>>(uint(bK)%32)) ^ bJ) * -2048144789
	bM = (int32(uint32(bL)>>13) ^ bL) * -1028477387
	bN = int32(uint32(bM)>>(uint(bK)%32)) ^ bM
	aC = 1
	m.StepsLeft = b
	return (int32(uint32(bN)>>(uint(aC)%32))&1073741824|bN&1073741823)<<(uint(aC)%32) | aC
as:
	m.StepsLeft = b - 1
	Fn2296(m, F, 16813714)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = F
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn2296(m, ah, 16813714)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = ah
		h = aD
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn2296(m, ai, 16813714)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = ai
		h = aJ
		i = aK
		j = aL
		k = aM
		l = aN
		n = aO
		o = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn2296(m, aP, 16813714)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aP
		h = bO
		i = bP
		j = bQ
		k = bR
		l = bS
		n = bT
		o = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b4, b5, b6, b7, b8, d, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, h, J, c, D, a2, Q, E, R, S, y, a3, z, cl int32
	var cm, cn, co, cp, cq, cr, e, cs, ct, a4, aj, K, cu, a5, a6, cv int32
	var a7, a8, ak, aE, al, cw, T, cx, a9, aF, aG, aH, cy, ba, cz, cA int32
	var am, aI, cB, bb, cC, aJ, bc, cD, cE, bd, an, aK, be, bf, cF, F int32
	var cG, ao, bg, bh, bi, cH, bj, ap, aL, x, aM, v, cI, bk, cJ, cK int32
	var cL, cM, cN, bl, cO, cP, aq, bm, cQ, cR, cS, cT, cU, cV, cW, bn int32
	var cX, cY, aN, cZ, bo, c0, c1, bp, c2, c3, c4, c5, c6, c7, c8, bq int32
	var c9, da, db, br, bs, dc, A, dd, bt, bu, bv, G, i, bw, B, bx int32
	var de, by, aO, L, df, bz, dg, dh, bA, bB, bC, ar, as, di, dj, dk int32
	var at, aP, dl, dm, dn, au, N, do, bD, dp, dq, av, dr, ds, dt, aQ int32
	var du, O, U, V, W, X, Y, Z, aa, dv, dw, dx, aR, ab, ac, aw int32
	var f, ad, ae, af, dy, bE, bF, bG, dz, bH, ax, ay, dA, bI, dB, dC int32
	var dD, dE, dF, bJ, dG, dH, az, bK, dI, dJ, dK, dL, dM, dN, dO, bL int32
	var dP, dQ, aS, dR, bM, dS, dT, bN, dU, dV, dW, dX, dY, dZ, d0, bO int32
	var d1, d2, d3, bP, d4, j, d5, d6, aA, d7, d8, d9, bQ, ea, bR, bS int32
	var bT, H, ag, C, bU, aT, P, bV, eb, bW, aU, I, ec, bX, bY, ed int32
	var bZ, b0, b1, aB, aV, aW, ee, aX, aY, ef, eg, aZ, eh, ah, a0, aC int32
	var ei, ej, b2, a1, ai, ek, el, em, aD, en, eo, ep, b3, eq, k, l int32
	var n, o, p, q, r, s, t, u, er, es, et, eu, ev, ew, g, ex int32
	var ey, ez int32
	w = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	h = l0
	J = l1
	c = l2
	D = l3
	a2 = w
	Q = w
	E = w
	R = w
	S = w
	y = w
	a3 = w
	z = w
k:
	cl = m.G1
	if cl == 2 {
		goto l
	}
	e = w
m:
	cs = m.G1
	if cs == 0 {
		goto n
	}
	aj = a2
	K = a3
o:
	cu = m.G1
	if cu == 0 {
		goto p
	}
	ak = aj
	aE = Q
	al = R
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	aG = aE
	aH = S
s:
	cy = m.G1
	ba = 0
	if base.B2i32(cy == ba)|base.B2i32(e == ba) != 0 {
		goto t
	}
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	am = aG
	aI = aH
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	ap = h
	aL = ak
	x = E
	aM = al
	v = aI
y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	A = aM
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	bu = ap
	bv = am
	G = z
C:
	i = bu
	bw = aL
	B = bv
	bx = y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto E
	}
	aO = bw
	L = bx
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	ar = aO
	as = L
H:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
J:
	dk = m.G1
	if dk == 0 {
		aR = i
		ab = ar
		ac = B
		aw = x
		f = A
		ad = v
		ae = as
		af = G
		goto d
	}
	at = ar
	aP = as
e:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	au = at
	N = aP
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	av = au
N:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	aQ = av
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	O = i
	U = aQ
	V = B
	W = x
	X = A
	Y = v
	Z = N
	aa = G
b:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	dx = m.G1
	if dx == 0 {
		goto T
	}
	aR = O
	ab = U
	ac = V
	aw = W
	f = X
	ad = Y
	ae = Z
	af = aa
d:
	dy = m.G1
	if dy == 0 {
		goto U
	}
	ax = aR
	ay = c
V:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	j = aw
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
	aA = ax
Z:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	bQ = aA
ab:
	ea = m.G1
	if ea == 0 {
		goto ac
	}
	bS = bQ
	bT = ac
	H = ad
	ag = af
ad:
	C = bS
	bU = ay
	aT = ab
	P = bT
	bV = ae
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto af
	}
	aU = bU
	I = bV
ag:
	ec = m.G1
	if ec == 0 {
		goto ah
	}
	aB = C
	aV = aU
	aW = aT
ai:
	ee = m.G1
	if ee == 0 {
		goto aj
	}
	aY = aB
ak:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	aZ = aY
f:
	eh = m.G1
	if eh == 0 {
		goto an
	}
	ah = aZ
	a0 = aV
	aC = aW
g:
	ei = m.G1
	if ei == 0 {
		goto ao
	}
	a1 = a0
	ai = aC
ap:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
	aD = a1
ar:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
	b3 = aD
at:
	eq = m.G1
	if eq == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 48
	b8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = b9
	J = ck
	c = ca
	D = cb
	a2 = cc
	Q = cd
	E = ce
	R = cf
	S = cg
	y = ch
	a3 = ci
	z = cj
	goto k
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = u
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = t
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 48
	m.StepsLeft = b
	return 0
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	e = cr
	goto m
n:
	ct = m.G0
	a4 = ct - 16
	m.G0 = a4
	aj = base.B2i32(h == 0)
	K = a4
	goto o
p:
	if aj != 0 {
		O = h
		U = aj
		V = Q
		W = E
		X = R
		Y = S
		Z = y
		aa = z
		goto b
	}
	a5 = h & 3
	if a5 != 0 {
		O = h
		U = a5
		V = Q
		W = E
		X = R
		Y = S
		Z = y
		aa = z
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = base.B2i32(a6&31 != 12)
	if a6&31 != 12 {
		O = h
		U = cv
		V = Q
		W = E
		X = R
		Y = S
		Z = y
		aa = z
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	a8 = a7 & -2
	ak = a7
	aE = a8
	al = a8
	goto q
r:
	T = aE
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = base.B2i32(T == 17887064)
	if T == 17887064 {
		am = T
		aI = cx
		goto w
	}
	a9 = T + 52
	aF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if aF != 0 {
		T = aF
		goto av
	}
	aG = aF
	aH = a9
	goto s
t:
	m.StepsLeft = b - 1
	Fn2295(m, al, 17887064)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		k = h
		l = c
		n = ak
		o = aG
		p = E
		q = al
		r = aH
		s = y
		t = z
		u = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bb = h + 20
	if ak&1 == 0 {
		goto aw
	}
	aJ = bb
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&8192 != 0 {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bd = cD
	an = cE
az:
	aK = 2
	if an == 0 {
		F = aK
		goto c
	}
	if D < 0 {
		goto aA
	}
	if an <= D {
		F = aK
		goto c
	}
	bf = D
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(bd+bf<<2)))
	F = cF
c:
	cG = base.B2i32(F != 2)
	if F != 2 {
		aR = aJ
		ab = cG
		ac = am
		aw = E
		f = F
		ad = aI
		ae = y
		af = z
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	bh = 0
	bi = base.B2i32(bg&8192 == bh)
	if bi == bh {
		goto aC
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	bj = cH
aD:
	ap = bj
	aL = bi
	x = ao
	aM = F
	v = ao + 12
	goto y
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	aJ = cC
	goto ax
ay:
	bd = c + 12
	an = int32(uint32(bc)>>15) & 127
	goto az
aA:
	be = an + D
	if 0 <= be {
		bf = be
		goto aB
	}
	F = aK
	goto c
aC:
	bj = int32(uint32(bg)>>15) & 127
	goto aD
z:
	bk = 0
	cJ = m.G1
	if cJ == 2 {
		goto aE
	}
	aq = ap
	bm = bk
aF:
	cQ = m.G1
	if cQ == 2 {
		goto aG
	}
	bn = bk
aH:
	cX = m.G1
	if cX == 0 {
		goto aI
	}
	aN = bm
aJ:
	cZ = m.G1
	bo = 0
	if base.B2i32(cZ == bo)|base.B2i32(bn == bo) != 0 {
		goto aK
	}
	bp = aq
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = 1
	dc = m.G1
	if dc == bs {
		k = ap
		l = c
		n = aL
		o = am
		p = x
		q = aM
		r = v
		s = y
		t = z
		u = bs
		goto a
	}
	A = br
	goto A
aE:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bl)))
	cP = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aq = cO
	bm = cP
	goto aF
aN:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aN
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	br = 0
	goto h
aG:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bn = cW
	goto aH
aI:
	cY = *(*int32)(unsafe.Add(a, _consts[43]))
	aN = cY
	goto aJ
aK:
	m.StepsLeft = b - 1
	c0 = Fn1339(m, aN, aq)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aN
	}
	bp = c0
	goto aL
aM:
	br = bp
	goto h
B:
	bt = 0
	bu = bt
	bv = bt
	G = x + 20
	goto C
E:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = by & 8192
	L = by
	goto F
G:
	if aO == 0 {
		goto aO
	}
	bA = base.B2i32(uint32(i) < uint32(int32(uint32(L)>>15)&127))
	if uint32(i) < uint32(int32(uint32(L)>>15)&127) {
		at = v
		aP = bA
		goto e
	}
	bB = v
	bC = bA
aP:
	ar = bB
	as = bC
	goto H
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	dg = base.B2i32(bz <= i)
	if bz <= i {
		bB = dg
		bC = L
		goto aP
	}
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	at = dh
	aP = L
	goto e
I:
	m.StepsLeft = b - 1
	Fn1351(m, c, D, A)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		k = i
		l = c
		n = ar
		o = B
		p = x
		q = A
		r = v
		s = as
		t = G
		u = 2
		goto a
	}
	goto J
K:
	dm = *(*int32)(unsafe.Add(a, _consts[44]))
	dn = *(*int32)(unsafe.Add(a, uint32(at+B)))
	au = dn
	N = dm
	goto L
M:
	bD = 0
	m.StepsLeft = b - 1
	dp = Fn6899(m, au, N, bD, bD)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		k = i
		l = c
		n = au
		o = B
		p = x
		q = A
		r = v
		s = N
		t = G
		u = 3
		goto a
	}
	av = dp
	goto N
O:
	m.StepsLeft = b - 1
	ds = Fn1353(m, A, av)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		k = i
		l = c
		n = av
		o = B
		p = x
		q = A
		r = v
		s = N
		t = G
		u = 4
		goto a
	}
	aQ = ds
	goto P
Q:
	i = i + 1
	bw = aQ
	B = B + 4
	bx = N
	goto D
R:
	m.StepsLeft = b - 1
	Fn2296(m, O, 16778210)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = O
		l = c
		n = U
		o = V
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = 0
	bG = base.B2i32(bE&8192 == bF)
	if bG == bF {
		goto aQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bH = dz
aR:
	ax = bH + 1
	ay = bG
	goto V
aQ:
	bH = int32(uint32(bE)>>15) & 127
	goto aR
W:
	bI = 0
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	az = ax
	bK = bI
aT:
	dI = m.G1
	if dI == 2 {
		goto aU
	}
	bL = bI
aV:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
	aS = bK
aX:
	dR = m.G1
	bM = 0
	if base.B2i32(dR == bM)|base.B2i32(bL == bM) != 0 {
		goto aY
	}
	bN = az
aZ:
	dU = m.G1
	if dU == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		k = ax
		l = ay
		n = ab
		o = ac
		p = aw
		q = f
		r = ad
		s = ae
		t = af
		u = 6
		goto a
	}
	j = bP
	goto X
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	az = dG
	bK = dH
	goto aT
a1:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = az
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aS
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bP = 0
	goto i
aU:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bL = dO
	goto aV
aW:
	dQ = *(*int32)(unsafe.Add(a, _consts[43]))
	aS = dQ
	goto aX
aY:
	m.StepsLeft = b - 1
	dS = Fn1339(m, aS, az)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto a1
	}
	bN = dS
	goto aZ
a0:
	bP = bN
	goto i
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	aA = d6
	goto Z
aa:
	m.StepsLeft = b - 1
	d8 = Fn1353(m, j, aA)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		k = aA
		l = ay
		n = ab
		o = ac
		p = j
		q = f
		r = ad
		s = ae
		t = af
		u = 7
		goto a
	}
	bQ = d8
	goto ab
ac:
	bR = 0
	bS = bR
	bT = bR
	H = f + 12
	ag = f + 20
	goto ad
af:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = bW & 8192
	I = bW
	goto ag
ah:
	if aU == 0 {
		goto a2
	}
	bZ = base.B2i32(uint32(C) < uint32(int32(uint32(I)>>15)&127))
	if uint32(C) < uint32(int32(uint32(I)>>15)&127) {
		ah = C
		a0 = bZ
		aC = H
		goto g
	}
	b0 = bZ
	b1 = H
a3:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = j
	aB = base.B2i32(j == 0)
	aV = b0
	aW = b1
	goto ai
a2:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	bY = base.B2i32(bX <= C)
	if bX <= C {
		b0 = bY
		b1 = aT
		goto a3
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = C
	a0 = bY
	aC = ed
	goto g
aj:
	if aB != 0 {
		aZ = aB
		goto f
	}
	aX = j & 3
	if aX != 0 {
		aZ = aX
		goto f
	}
	aY = aX
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2743(m, J, j)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = aY
		l = aV
		n = aW
		o = P
		p = j
		q = f
		r = H
		s = I
		t = ag
		u = 8
		goto a
	}
	goto am
an:
	m.G0 = K + 16
	m.StepsLeft = b
	return J
ao:
	ej = *(*int32)(unsafe.Add(a, uint32(aC+P)))
	b2 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	a1 = b2
	ai = ej
	goto ap
aq:
	m.StepsLeft = b - 1
	el = Fn2422(m, 1443, ai, 1444, 0, K)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = ah
		l = a1
		n = ai
		o = P
		p = j
		q = f
		r = H
		s = I
		t = ag
		u = 9
		goto a
	}
	aD = el
	goto ar
as:
	m.StepsLeft = b - 1
	eo = Fn1353(m, j, aD)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		k = ah
		l = aD
		n = ai
		o = P
		p = j
		q = f
		r = H
		s = I
		t = ag
		u = 10
		goto a
	}
	b3 = eo
	goto at
au:
	C = ah + 1
	bU = b3
	aT = ai
	P = P + 4
	bV = I
	goto ae
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ch, ci, cj, ck, cl, h, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, l, i, F, bl, bm, bn, bo, O, P, Q, R, cx, cy, cz int32
	var cA, cB, cC, cD, j, cE, cF, bp, bq, br, c, ac, am, ad, cG, cH int32
	var bs, ae, cI, cJ, cK, cL, cM, cN, cO, G, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, bt, cX, cY, bu, aN, cZ, aO, bv, aP, aQ, c0, bw, c1, bx int32
	var af, c2, c3, c4, c5, c6, by, c7, c8, c9, da, db, aR, dc, S, dd int32
	var bz, bA, T, aS, de, aT, aU, an, df, bB, bC, bD, bE, U, bF, bG int32
	var H, V, bH, bI, dg, dh, ao, aV, ap, W, I, J, di, aW, dj, dk int32
	var ag, dl, bJ, aq, bK, aX, aY, aZ, dm, bL, ar, bM, as, at, au, av int32
	var dn, aw, ah, ai, do, dp, dq, bN, dr, ax, ds, dt, du, bO, n, K int32
	var d, o, p, q, r, s, dv, dw, aj, dx, a0, dy, dz, dA, dB, dC int32
	var X, dD, dE, dF, dG, dH, dI, L, ay, a1, az, bP, bQ, dJ, dK, dL int32
	var dM, dN, dO, dP, bR, dQ, dR, bS, aA, e, dS, bT, bU, dT, bV, a2 int32
	var a3, a4, dU, bW, dV, dW, a5, dX, dY, dZ, a6, d0, d1, d2, d3, d4 int32
	var d5, d6, Y, d7, d8, d9, bX, ea, a7, eb, a8, a9, ec, aB, aC, ed int32
	var ba, ee, ef, eg, eh, ei, Z, ej, ek, el, em, en, eo, N, aD, bb int32
	var aE, bY, bZ, ep, eq, er, es, et, eu, ev, b0, ew, ex, b1, aF, f int32
	var ey, b2, b3, ez, b4, bc, bd, be, eA, b5, eB, eC, bf, eD, eE, eF int32
	var bg, eG, eH, eI, eJ, eK, eL, eM, aa, eN, eO, eP, b6, eQ, b7, bh int32
	var ab, g, eR, aG, eS, eT, aH, eU, b8, eV, eW, aI, eX, eY, bi, eZ int32
	var e0, e1, b9, ca, e2, e3, aJ, ak, e4, cb, e5, e6, bj, e7, e8, aK int32
	var al, cc, e9, cd, fa, fb, ce, cf, fc, cg, bk, fd, t, u, v, w int32
	var x, y, z, A, B, C, D, fe, ff, fg, fh, fi, fj, k, fk, fl int32
	var fm int32
	var aL, aM int64
	E = 0
	ch = m.G1
	if ch == 2 {
		goto l
	}
	l = l0
	i = l1
	F = l2
	bl = E
	bm = E
	bn = E
	bo = E
	O = E
	P = E
	Q = E
	R = E
m:
	cx = m.G1
	if cx == 2 {
		goto n
	}
	j = E
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	c = bl
	ac = bm
	am = bn
	ad = bo
q:
	cG = m.G1
	if cG|ad == 0 {
		goto r
	}
	cH = m.G1
	bs = 0
	if base.B2i32(cH == bs)|base.B2i32(j == bs) != 0 {
		goto s
	}
	S = ac
t:
	dd = m.G1
	if dd == 0 {
		goto u
	}
	bA = ad
v:
	T = S
	aS = bA
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	aU = am
	an = aS
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	bC = T
	bD = an
	bE = O
	U = P
A:
	bF = bC
	bG = aU
	H = bD
	V = bE
	bH = Q
	bI = R
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto C
	}
	ap = bF
	W = bG
	I = bH
	J = bI
D:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	ag = ap
F:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	aX = ag
	aY = H
	aZ = V
H:
	dm = m.G1
	if dm == 0 {
		goto I
	}
	bL = aX
	ar = W
	bM = aY
	as = aZ
	at = U
	au = I
	av = J
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	aw = F
	ah = bL
	ai = bM
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	bN = aw
N:
	dr = m.G1
	if dr != 0 {
		goto O
	}
	ax = c + 32
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	bO = ar
R:
	n = ax
	K = ah
	d = bO
	o = ai
	p = as
	q = at
	r = au
	s = av
b:
	dv = m.G1
	if dv|l == 0 {
		goto S
	}
	dw = m.G1
	if dw == 0 {
		goto T
	}
	aj = l
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	a7 = K
W:
	eb = m.G1
	if eb == 0 {
		bh = aj
		ab = i
		g = a7
		goto e
	}
	a8 = aj
	a9 = a7
X:
	ec = m.G1
	if ec == 0 {
		goto Y
	}
	aB = a8
	aC = i
Z:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
	b7 = a9
ab:
	bh = aB
	ab = aC
	g = b7
e:
	eR = m.G1
	if eR != 0 {
		goto ac
	}
	aG = base.B2i32(d == 0)
ad:
	eS = m.G1
	if eS == 0 {
		goto ae
	}
	aH = aG
af:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
	aI = aH
ah:
	eX = m.G1
	if eX == 0 {
		goto ai
	}
	bi = aI
aj:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
	b9 = bi
al:
	ca = b9
am:
	e2 = m.G1
	if e2 == 0 {
		goto an
	}
	aJ = ca
	ak = d
ao:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(j == 8) != 0 {
		goto ap
	}
	bj = aJ
aq:
	e7 = m.G1
	if e7 == 0 {
		goto ar
	}
	aK = bj
	al = ak
as:
	cc = 0
	e9 = m.G1
	if base.B2i32(e9 == cc)|base.B2i32(j == 9) != 0 {
		goto at
	}
	ce = aK
au:
	if ce == g {
		goto av
	}
	cf = cc
aw:
	fc = m.G1
	if fc != 0 {
		goto ax
	}
	cg = cf
ay:
	bk = cg
f:
	fd = m.G1
	if fd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 44
	cl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cm
	i = cw
	F = cn
	bl = co
	bm = cp
	bn = cq
	bo = cr
	O = cs
	P = ct
	Q = cu
	R = cv
	goto m
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = D
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 44
	m.StepsLeft = b
	return 0
n:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	j = cD
	goto o
p:
	cF = m.G0
	bp = cF - 400
	m.G0 = bp
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	c = bp
	ac = br
	am = bq
	ad = base.B2i32(br == bq)
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ac
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aL
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aL
	T = ac
	aS = ad
	goto w
s:
	ae = 0
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	G = 16891534
aB:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aC
	}
	bt = ae
aD:
	if base.B2i32(cP == 0)|base.B2i32(bt == 0) != 0 {
		goto aE
	}
aF:
	cY = m.G1
	if cY == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		t = l
		u = i
		v = F
		w = ac
		x = am
		y = ad
		z = O
		A = P
		B = Q
		C = R
		D = 0
		goto a
	}
	S = aR
	goto t
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	G = cO
	goto aB
aH:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + by
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = G
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + by
	aR = 0
	goto d
aC:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bt = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn7998(m)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aH
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	bu = Fn8114(m, G, 61)
	a = m.M
	b = m.StepsLeft
	if G == bu {
		goto aI
	}
	aN = bu - G
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+G))))
	if cZ != 0 {
		af = ae
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[47]))
	if aO == 0 {
		af = ae
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bv == 0 {
		af = ae
		goto c
	}
	aP = bv
	aQ = aO + 4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c0 = Fn8122(m, G, aP, aN)
	a = m.M
	b = m.StepsLeft
	if c0 == 0 {
		goto aK
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bx != 0 {
		aP = bx
		aQ = aQ + 4
		goto aJ
	}
	af = ae
c:
	aR = af
	goto d
aI:
	aR = 0
	goto d
aM:
	af = bw + 1
	goto c
aK:
	bw = aP + aN
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if c1 == 61 {
		goto aM
	}
	goto aL
u:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = S
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aM
	bz = base.B2i32(S == 0)
	if S == 0 {
		n = F
		K = S
		d = am
		o = bz
		p = O
		q = P
		r = Q
		s = R
		goto b
	}
	bA = bz
	goto v
x:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aT != 0 {
		aU = aT
		an = base.B2i32(aT != 124)
		goto y
	}
	n = F
	K = T
	d = 0
	o = aS
	p = O
	q = P
	r = Q
	s = R
	goto b
z:
	if an != 0 {
		bL = T
		ar = aU
		bM = an
		as = O
		at = P
		au = Q
		av = R
		goto J
	}
	bB = T + 1
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bB
	bC = bB
	bD = c + 32
	bE = 0
	U = c + 288
	goto A
C:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ao = dh
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aV == 0 {
		goto g
	}
	if aV&255 != 32 {
		goto aO
	}
aP:
	ao = ao + 1
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ao
	ap = c + 396
	W = c + 288 + V<<2
	I = c + 360
	J = U - H
	goto D
g:
	goto aQ
aO:
	if uint32(base.I32_extend8_s(aV)-14) < 4294967291 {
		goto g
	}
	goto aP
E:
	aW = 1
	m.StepsLeft = b - 1
	dj = Fn2292(m, ap, I, H, J, aW)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == aW {
		t = l
		u = i
		v = F
		w = ap
		x = W
		y = H
		z = V
		A = U
		B = I
		C = J
		D = aW
		goto a
	}
	ag = dj
	goto F
G:
	if ag == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	aq = V + 1
	bK = base.B2i32(aq != 15)
	if aq != 15 {
		bF = bK
		bG = W
		H = ag
		V = aq
		bH = I
		bI = J
		goto B
	}
	aX = bK
	aY = ag
	aZ = aq
	goto H
aR:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	n = F
	K = c + 288
	d = bJ
	o = H
	p = V
	q = U
	r = I
	s = J
	goto b
I:
	n = F
	K = aX
	d = 0
	o = aY
	p = aZ
	q = U
	r = I
	s = J
	goto b
K:
	aw = c + 396
	ah = c + 360
	ai = c + 32
	goto L
M:
	m.StepsLeft = b - 1
	dp = Fn2292(m, aw, ah, ai, 256, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		t = l
		u = i
		v = aw
		w = ah
		x = ar
		y = ai
		z = as
		A = at
		B = au
		C = av
		D = 2
		goto a
	}
	bN = dp
	goto N
O:
	ax = bN
	goto P
Q:
	m.StepsLeft = b - 1
	dt = Fn8086(m, ax, 16782989)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		t = l
		u = i
		v = ax
		w = ah
		x = ar
		y = ai
		z = as
		A = at
		B = au
		C = av
		D = 3
		goto a
	}
	bO = dt
	goto R
S:
	bh = l
	ab = i
	g = 0
	goto e
T:
	if i != 0 {
		a8 = l
		a9 = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	aj = c + 32
	goto U
V:
	a0 = 0
	dy = m.G1
	if dy == 2 {
		goto aS
	}
	L = aj
	ay = 256
	a1 = 16949834
	az = c
	bP = a0
	bQ = a0
aT:
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	bR = a0
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
	aA = bP
	e = bQ
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	a3 = ay
	a4 = aA
aZ:
	dU = m.G1
	bW = 0
	if base.B2i32(dU == bW)|base.B2i32(bR == bW) != 0 {
		goto a0
	}
	a5 = a4
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
a3:
	a6 = a5
h:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		t = aj
		u = i
		v = n
		w = K
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 4
		goto a
	}
	a7 = bX
	goto W
aS:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 24
	dC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(X)))
	dE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+20))
	L = dD
	ay = dE
	a1 = dF
	az = dG
	bP = dI
	bQ = dH
	goto aT
a5:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = L
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = a4
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	bX = 0
	goto i
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bR = dP
	goto aV
aW:
	dR = m.G0
	bS = dR - 32
	m.G0 = bS
	aA = base.B2i32(L == 0)
	e = bS
	goto aX
aY:
	if aA == 0 {
		goto a6
	}
	bU = aA
a7:
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	dT = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3407
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bV
	if L != 0 {
		goto a8
	}
	a2 = bV
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a2
	a3 = e + 4
	a4 = bU
	goto aZ
a6:
	bT = -1
	if ay <= 0 {
		a6 = bT
		goto h
	}
	bU = bT
	goto a7
a8:
	a2 = ay - 1
	goto a9
a0:
	m.StepsLeft = b - 1
	dV = Fn5717(m, a3, a1, az)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a5
	}
	a5 = dV
	goto a1
a2:
	if L == 0 {
		a6 = a5
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(dZ)
	goto a3
a4:
	m.G0 = e + 32
	bX = a6
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	aB = c + 32
	aC = c + 16
	goto Z
aa:
	ba = 0
	ee = m.G1
	if ee == 2 {
		goto ba
	}
	N = aB
	aD = 256
	bb = 16954833
	aE = aC
	bY = ba
	bZ = ba
bb:
	ep = m.G1
	if ep == 2 {
		goto bc
	}
	b0 = ba
bd:
	ew = m.G1
	if ew == 0 {
		goto be
	}
	aF = bY
	f = bZ
bf:
	ey = m.G1
	if ey == 0 {
		goto bg
	}
	bd = aD
	be = aF
bh:
	eA = m.G1
	b5 = 0
	if base.B2i32(eA == b5)|base.B2i32(b0 == b5) != 0 {
		goto bi
	}
	bf = be
bj:
	eD = m.G1
	if eD == 0 {
		goto bk
	}
bl:
	bg = bf
j:
	eG = m.G1
	if eG == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		t = aB
		u = aC
		v = n
		w = a9
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 5
		goto a
	}
	b7 = b6
	goto ab
ba:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 24
	ei = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(Z)))
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	em = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	N = ej
	aD = ek
	bb = el
	aE = em
	bY = eo
	bZ = en
	goto bb
bn:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = be
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
	b6 = 0
	goto k
bc:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b0 = ev
	goto bd
be:
	ex = m.G0
	b1 = ex - 32
	m.G0 = b1
	aF = base.B2i32(N == 0)
	f = b1
	goto bf
bg:
	if aF == 0 {
		goto bo
	}
	b3 = aF
bp:
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	ez = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ez)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3407
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b4
	if N != 0 {
		goto bq
	}
	bc = b4
br:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc
	bd = f + 4
	be = b3
	goto bh
bo:
	b2 = -1
	if aD <= 0 {
		bg = b2
		goto j
	}
	b3 = b2
	goto bp
bq:
	bc = aD - 1
	goto br
bi:
	m.StepsLeft = b - 1
	eB = Fn5717(m, bd, bb, aE)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bn
	}
	bf = eB
	goto bj
bk:
	if N == 0 {
		bg = bf
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eF)
	goto bl
bm:
	m.G0 = f + 32
	b6 = bg
	goto k
ac:
	aG = bh
	goto ad
ae:
	if aG != 0 {
		ca = aG
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eT | 64
	aH = c + 32
	goto af
ag:
	b8 = 1
	m.StepsLeft = b - 1
	eV = Fn8092(m, aH, b8, g, d)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == b8 {
		t = aH
		u = ab
		v = n
		w = g
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 6
		goto a
	}
	aI = eV
	goto ah
ai:
	eY = base.B2i32(aI == g)
	if aI == g {
		bk = d
		goto f
	}
	bi = eY
	goto aj
ak:
	m.StepsLeft = b - 1
	e0 = Fn8082(m, d)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		t = bi
		u = ab
		v = n
		w = g
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 7
		goto a
	}
	b9 = e0
	goto al
an:
	e3 = *(*int32)(unsafe.Add(a, _consts[48]))
	aJ = c + 32
	ak = e3
	goto ao
ap:
	cb = 1
	m.StepsLeft = b - 1
	e5 = Fn8092(m, aJ, cb, g, ak)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == cb {
		t = aJ
		u = ab
		v = n
		w = g
		x = ak
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 8
		goto a
	}
	bj = e5
	goto aq
ar:
	if bj == g {
		bk = ak
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[49]))
	aK = c + 32
	al = e8
	goto as
at:
	cd = 1
	m.StepsLeft = b - 1
	fa = Fn8092(m, aK, cd, g, al)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == cd {
		t = aK
		u = ab
		v = n
		w = g
		x = al
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 9
		goto a
	}
	ce = fa
	goto au
av:
	cf = al
	goto aw
ax:
	cg = al
	goto ay
az:
	m.G0 = c + 400
	m.StepsLeft = b
	return bk
}
func Fn2289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cN, cO, cP, cQ, cR, bg, cS, cT, az, U, cU, cV, cW, cX, cY int32
	var cZ, c0, bh, c1, c2, bi, c3, bj, c4, c5, c6, c7, c8, v, c9, da int32
	var db, dc, dd, de, J, bk, bl, aA, bm, e, df, dg, dh, di, dj, dk int32
	var dl, g, dm, dn, V, aB, bn, W, d, X, do, Y, dp, bo, C, dq int32
	var dr, ds, dt, du, K, dv, dw, dx, dy, dz, D, bp, bq, br, bs, dA int32
	var dB, dC, dD, dE, dF, dG, bt, dH, dI, aC, Z, dJ, dK, bu, bv, aD int32
	var aE, L, aF, bw, dL, aa, dM, dN, bx, by, ab, ac, dO, bz, dP, bA int32
	var dQ, dR, bB, dS, dT, dU, aG, bC, dV, dW, bD, N, dX, dY, dZ, d0 int32
	var d1, d2, d3, O, d4, d5, d6, bE, d7, bF, bG, h, d8, bH, d9, aH int32
	var bI, w, ad, ea, aI, bJ, bK, aJ, bL, bM, ae, eb, af, ec, ed, ee int32
	var ef, eg, eh, aK, ei, ej, ek, aL, ag, bN, el, aM, em, en, eo, ep int32
	var eq, er, es, et, bO, eu, ev, aN, ew, bP, ex, ey, ez, eA, eB, eC int32
	var aO, eD, eE, eF, bQ, bR, eG, aP, eH, aQ, bS, eI, y, aR, aS, eJ int32
	var eK, ah, ai, eL, eM, eN, c, eO, eP, aT, eQ, bT, eR, eS, bU, eT int32
	var u, eU, aU, eV, eW, eX, eY, eZ, E, e0, e1, e2, e3, e4, e5, z int32
	var aj, aV, aW, bV, bW, e6, e7, e8, e9, fa, fb, fc, bX, fd, fe, bY int32
	var ak, i, ff, bZ, b0, fg, b1, aX, aY, aZ, fh, b2, fi, fj, a0, fk int32
	var fl, fm, a1, fn, fo, fp, fq, fr, fs, ft, F, fu, fv, fw, b3, fx int32
	var b4, fy, al, fz, b5, fA, fB, fC, fD, fE, a2, fF, fG, fH, P, a3 int32
	var b6, fI, fJ, fK, fL, fM, fN, fO, b7, fP, fQ, am, fR, b8, b9, fS int32
	var fT, ca, fU, cb, fV, fW, fX, fY, fZ, f0, a4, f1, f2, f3, cc, f4 int32
	var cd, f5, f6, an, f7, a5, f8, f9, ga, gb, gc, G, gd, ge, gf, gg int32
	var gh, gi, A, ao, a6, ap, ce, cf, gj, gk, gl, gm, gn, gp, gq, cg int32
	var gr, gs, ch, aq, f, gt, ci, cj, gu, ck, a7, a8, a9, gv, cl, gw int32
	var gx, ba, gy, gz, gA, bb, gB, gC, gD, gE, gF, gG, gH, H, gI, gJ int32
	var gK, cm, gL, cn, gM, ar, gN, co, gO, gP, gQ, gR, gS, bc, gT, gU int32
	var gV, Q, bd, cp, gW, gX, gY, gZ, g0, g1, g2, cq, g3, g4, as, g5 int32
	var cr, cs, g6, g7, ct, g8, cu, g9, ha, hb, hc, hd, he, be, hf, hg int32
	var hh, cv, hi, bf, hj, hk, hl, cw, hm, hn, at, ho, cx, cy, cz, I int32
	var au, cA, hp, hq, hr, av, R, hs, ht, hu, cB, aw, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, hv, hw, hx, hy, hz, hA, hB, j, k, l, n int32
	var o, p, hC, hD, hE, hF, hG, hH, x, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, cL, hU, hV, hW int32
	var cM, hX, hY, S, T, hZ, h0, ax, ay, q, r, s, t int64
	_, _, _ = d9, hz, hN
	B = 0
	cM = 0
	cN = m.G1
	if cN == 2 {
		goto n
	}
	az = l0
	U = l1
o:
	cU = m.G1
	if cU == 2 {
		goto p
	}
	bh = B
q:
	c1 = m.G1
	if c1 == 0 {
		goto r
	}
s:
	c3 = m.G1
	bj = 0
	if base.B2i32(c3 == bj)|base.B2i32(bh == bj) != 0 {
		goto t
	}
u:
	hM = m.G1
	if hM == 0 {
		goto v
	}
	m.StepsLeft = b
	return
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	cT = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	az = cS
	U = cT
	goto o
w:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = az
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = U
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	m.StepsLeft = b
	return
p:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bh = c0
	goto q
r:
	c2 = m.G0
	bi = c2 - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = U
	goto s
t:
	c4 = m.G1
	if c4 == 2 {
		goto x
	}
	J = az
	bk = B
	bl = B
	aA = B
	bm = B
	e = U
	S = cM
	T = cM
y:
	df = m.G1
	if df == 2 {
		goto z
	}
	g = B
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	W = bk
	d = bl
	X = bm
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	Y = W
E:
	dp = m.G1
	bo = 0
	if base.B2i32(dp == bo)|base.B2i32(g == bo) != 0 {
		goto F
	}
	bF = X
G:
	bG = Y
	h = bF
H:
	d8 = m.G1
	if d8 == 0 {
		goto I
	}
	w = bG
	ad = aA
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	aJ = w
	bL = ad
	ax = S
	ay = T
L:
	bM = J
	ae = bL
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto N
	}
	af = bM
O:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 1) != 0 {
		goto P
	}
	aP = af
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	bS = ae
S:
	eI = m.G1
	if eI == 0 {
		goto b
	}
	y = aP
	aR = aJ
	aS = bS
	q = ax
	r = ay
d:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	ah = aR
	ai = aS
U:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 2) != 0 {
		goto V
	}
	c = ah
W:
	eO = m.G1
	if eO == 0 {
		goto X
	}
	aT = ai
Y:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 3) != 0 {
		goto Z
	}
	bU = aT
aa:
	eT = m.G1
	if eT != 0 {
		goto ab
	}
	u = d + 16
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	b4 = y
ae:
	fy = m.G1
	if fy != 0 {
		goto af
	}
	al = d + 16
ag:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
	cd = al
ai:
	f5 = m.G1
	if f5 == 0 {
		goto aj
	}
	an = cd
ak:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
	cn = an
am:
	gM = m.G1
	if gM != 0 {
		goto an
	}
	ar = d + 16
ao:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
	bf = ar
aq:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
	cw = bf
as:
	hm = m.G1
	if hm == 0 {
		goto at
	}
	at = cw
au:
	ho = m.G1
	if ho == 0 {
		goto av
	}
	cx = u
	cy = h
aw:
	cz = at
	I = cx
	au = cy
	cA = e
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = m.G1
	if hp == 0 {
		goto ay
	}
	av = cz
	R = cA
az:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
aB:
	hu = m.G1
	if hu == 0 {
		goto aC
	}
	cE = av
	cF = I
	cG = au
aD:
	cH = cE
	cI = cF
	cJ = cG
	cK = R
aE:
	hv = m.G1
	if hv == 0 {
		goto aF
	}
aG:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(g == 10) != 0 {
		goto aH
	}
b:
	hB = m.G1
	if hB == 0 {
		goto aI
	}
e:
	hL = m.G1
	if hL == 1 {
		goto w
	}
	goto u
x:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 40
	c8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	da = *(*int32)(unsafe.Add(a, uint32(v)+12))
	db = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	hX = *(*int64)(unsafe.Add(a, uint32(v)+24))
	hY = *(*int64)(unsafe.Add(a, uint32(v)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	J = c9
	bk = de
	bl = db
	aA = da
	bm = dc
	e = dd
	S = hX
	T = hY
	goto y
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = p
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = t
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 40
	goto e
z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	g = dl
	goto A
B:
	dn = m.G0
	V = dn - 272
	m.G0 = V
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aB
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bn
	W = base.B2i32(bn == aB)
	d = V
	X = aB
	goto C
D:
	if W != 0 {
		bG = W
		h = X
		goto H
	}
	Y = d + 12
	goto E
F:
	C = 0
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	D = Y
	bp = C
	bq = C
	br = C
	bs = C
aK:
	dA = m.G1
	if dA == 2 {
		goto aL
	}
	bt = C
aM:
	dH = m.G1
	if dH == 0 {
		goto aN
	}
	aD = bp
	aE = bq
	L = br
	aF = bs
	bw = C
aO:
	dL = m.G1
	if dL == 0 {
		goto aP
	}
	ab = aD
	ac = aE
aQ:
	dO = m.G1
	if ac != 0 {
		goto aR
	}
	bz = 1
aS:
	if bz != 0 {
		goto aT
	}
aU:
	dT = m.G1
	if dT == 0 {
		goto aV
	}
	bD = L
aW:
	N = bD
c:
	dX = m.G1
	if dX == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d7 = m.G1
	if d7 == 1 {
		j = J
		k = Y
		l = aA
		n = X
		o = e
		s = S
		t = T
		p = 0
		goto a
	}
	bF = bE
	goto G
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	D = dv
	bp = dw
	bq = dz
	br = dx
	bs = dy
	goto aK
aY:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = D
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aF
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bE = 0
	goto f
aL:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bt = dG
	goto aM
aN:
	dI = m.G0
	aC = dI - 16
	m.G0 = aC
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = Z
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	dK = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bu = dJ + dK<<2
	bv = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	aD = bv
	aE = bu
	L = 0
	aF = aC
	bw = base.B2i32(uint32(bu) <= uint32(bv))
	goto aO
aP:
	if bw == 0 {
		goto aZ
	}
a0:
	if D == 0 {
		N = L
		goto c
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	N = by
	goto c
a1:
	ab = aa
	ac = base.B2i32(D == 0)
	goto aQ
aZ:
	aa = aD
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if dN&128 == 0 {
		goto a1
	}
	bx = aa + 28
	if uint32(bx) < uint32(aE) {
		aa = bx
		goto a2
	}
	goto a0
aR:
	bz = dO
	goto aS
aT:
	dP = m.G1
	bA = 0
	if base.B2i32(dP == bA)|base.B2i32(bt == bA) != 0 {
		goto a3
	}
	bB = ac
a4:
	dS = m.G1
	if dS == 0 {
		goto a5
	}
a6:
	goto aU
a3:
	m.StepsLeft = b - 1
	dQ = Fn7317(m, ab)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aY
	}
	bB = dQ
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	goto a6
aV:
	dU = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	aG = Fn3941(m, dU)
	a = m.M
	b = m.StepsLeft
	if aG == 2 {
		N = L
		goto c
	}
	bC = aG + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if dV&32 == 0 {
		N = bC
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dW
	goto aW
aX:
	m.G0 = aF + 16
	bE = N
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	d9 = 18645484
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	if aH != 0 {
		goto a7
	}
	bI = 1
a8:
	*(*int32)(unsafe.Add(a, _consts[50])) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bH
	w = bH
	ad = aH
	goto J
a7:
	bI = aH
	goto a8
K:
	if ad == 0 {
		goto a9
	}
	if w != 0 {
		goto ba
	}
	bK = w
bb:
	hZ = *(*int64)(unsafe.Add(a, _consts[51]))
	h0 = *(*int64)(unsafe.Add(a, _consts[52]))
	aJ = bK
	bL = 100
	ax = hZ
	ay = h0
	goto L
a9:
	*(*int32)(unsafe.Add(a, _consts[53])) = w
	y = J
	aR = w
	aS = ad
	q = S
	r = T
	goto d
ba:
	aI = *(*int32)(unsafe.Add(a, _consts[53]))
	bJ = base.B2i32(aI == w)
	if aI == w {
		y = J
		aR = bJ
		aS = aI
		q = S
		r = T
		goto d
	}
	bK = bJ
	goto bb
N:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	af = d + 16
	goto O
P:
	ed = m.G1
	if ed == 2 {
		goto bc
	}
	aL = af
	ag = 0
	bN = 0
bd:
	el = m.G1
	if el != 0 {
		goto be
	}
	aM = 0
bf:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto bg
	}
	bO = 0
bh:
	if base.B2i32(em == 0)|base.B2i32(bO == 0) != 0 {
		goto bi
	}
	aN = ag
bj:
	ew = m.G1
	if ew == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = 1
	eG = m.G1
	if eG == bR {
		j = af
		k = aJ
		l = ae
		n = h
		o = e
		s = ax
		t = ay
		p = bR
		goto a
	}
	aP = bQ
	goto Q
bl:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aM
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	bQ = 0
	goto g
bc:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aK)))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = ei
	ag = ej
	bN = ek
	goto bd
be:
	aM = bN
	goto bf
bg:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bO = et
	goto bh
bi:
	m.StepsLeft = b - 1
	eu = Fn7965(m, aL, ag)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bl
	}
	aN = eu
	goto bj
bk:
	if aN != 0 {
		goto bm
	}
	bP = aM
bn:
	bQ = bP
	goto g
bm:
	*(*int32)(unsafe.Add(a, _consts[40])) = aN
	bP = -1
	goto bn
R:
	aQ = ae - 1
	if aQ != 0 {
		bM = aP
		ae = aQ
		goto M
	}
	bS = aQ
	goto S
T:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = eK
	ai = d + 8
	goto U
V:
	m.StepsLeft = b - 1
	eM = Fn2288(m, h, ah, ai)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = y
		k = ah
		l = ai
		n = h
		o = e
		s = q
		t = r
		p = 2
		goto a
	}
	c = eM
	goto W
X:
	eP = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	aT = eP
	goto Y
Z:
	bT = 1
	m.StepsLeft = b - 1
	eR = Fn8092(m, 16949730, 6, bT, c)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bT {
		j = y
		k = c
		l = aT
		n = h
		o = e
		s = q
		t = r
		p = 3
		goto a
	}
	bU = eR
	goto aa
ab:
	u = bU
	goto ac
ad:
	aU = 0
	eV = m.G1
	if eV == 2 {
		goto bo
	}
	z = u
	aj = 256
	aV = y
	aW = e
	bV = aU
	bW = aU
bp:
	e6 = m.G1
	if e6 == 2 {
		goto bq
	}
	bX = aU
br:
	fd = m.G1
	if fd == 0 {
		goto bs
	}
	ak = bV
	i = bW
bt:
	ff = m.G1
	if ff == 0 {
		goto bu
	}
	aY = aj
	aZ = ak
bv:
	fh = m.G1
	b2 = 0
	if base.B2i32(fh == b2)|base.B2i32(bX == b2) != 0 {
		goto bw
	}
	a0 = aZ
bx:
	fk = m.G1
	if fk == 0 {
		goto by
	}
bz:
	a1 = a0
h:
	fn = m.G1
	if fn == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fx = m.G1
	if fx == 1 {
		j = y
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 4
		goto a
	}
	b4 = b3
	goto ae
bo:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 24
	eZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	z = e0
	aj = e1
	aV = e2
	aW = e3
	bV = e5
	bW = e4
	goto bp
bB:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(F))) = z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aZ
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 24
	b3 = 0
	goto i
bq:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bX = fc
	goto br
bs:
	fe = m.G0
	bY = fe - 32
	m.G0 = bY
	ak = base.B2i32(z == 0)
	i = bY
	goto bt
bu:
	if ak == 0 {
		goto bC
	}
	b0 = ak
bD:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	fg = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(fg)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 3407
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = b1
	if z != 0 {
		goto bE
	}
	aX = b1
bF:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aX
	aY = i + 4
	aZ = b0
	goto bv
bC:
	bZ = -1
	if aj <= 0 {
		a1 = bZ
		goto h
	}
	b0 = bZ
	goto bD
bE:
	aX = aj - 1
	goto bF
bw:
	m.StepsLeft = b - 1
	fi = Fn5717(m, aY, aV, aW)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bB
	}
	a0 = fi
	goto bx
by:
	if z == 0 {
		a1 = a0
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(fm)
	goto bz
bA:
	m.G0 = i + 32
	b3 = a1
	goto i
af:
	al = b4
	goto ag
ah:
	b5 = 0
	fA = m.G1
	if fA == 2 {
		goto bG
	}
	P = al
	a3 = c
	b6 = b5
bH:
	fI = m.G1
	if fI == 2 {
		goto bI
	}
	b7 = b5
bJ:
	fP = m.G1
	if fP == 0 {
		goto bK
	}
	am = b6
bL:
	fR = m.G1
	b8 = 0
	if base.B2i32(fR == b8)|base.B2i32(b7 == b8) != 0 {
		goto bM
	}
	ca = P
bN:
	fU = m.G1
	if fU == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 5
		goto a
	}
	cd = cc
	goto ai
bG:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(a2)))
	fG = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = fF
	a3 = fG
	b6 = fH
	goto bH
bP:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = am
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	cc = 0
	goto j
bI:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	b7 = fO
	goto bJ
bK:
	m.StepsLeft = b - 1
	fQ = Fn8120(m, P)
	a = m.M
	b = m.StepsLeft
	am = fQ
	goto bL
bM:
	b9 = 1
	m.StepsLeft = b - 1
	fS = Fn8092(m, P, b9, am, a3)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == b9 {
		goto bP
	}
	ca = fS
	goto bN
bO:
	if ca != am {
		goto bQ
	}
	cb = 0
bR:
	cc = cb
	goto j
bQ:
	cb = -1
	goto bR
aj:
	f6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(d))) = f6
	an = d + 16
	goto ak
al:
	a5 = 0
	f8 = m.G1
	if f8 == 2 {
		goto bS
	}
	A = an
	ao = 256
	a6 = 16974323
	ap = d
	ce = a5
	cf = a5
bT:
	gj = m.G1
	if gj == 2 {
		goto bU
	}
	cg = a5
bV:
	gr = m.G1
	if gr == 0 {
		goto bW
	}
	aq = ce
	f = cf
bX:
	gt = m.G1
	if gt == 0 {
		goto bY
	}
	a8 = ao
	a9 = aq
bZ:
	gv = m.G1
	cl = 0
	if base.B2i32(gv == cl)|base.B2i32(cg == cl) != 0 {
		goto b0
	}
	ba = a9
b1:
	gy = m.G1
	if gy == 0 {
		goto b2
	}
b3:
	bb = ba
k:
	gB = m.G1
	if gB == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		j = an
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 6
		goto a
	}
	cn = cm
	goto am
bS:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 24
	gc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(G)))
	ge = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(G)+20))
	A = gd
	ao = ge
	a6 = gf
	ap = gg
	ce = gi
	cf = gh
	goto bT
b5:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(H))) = A
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a9
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 24
	cm = 0
	goto l
bU:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cg = gq
	goto bV
bW:
	gs = m.G0
	ch = gs - 32
	m.G0 = ch
	aq = base.B2i32(A == 0)
	f = ch
	goto bX
bY:
	if aq == 0 {
		goto b6
	}
	cj = aq
b7:
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	gu = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(gu)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3407
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ck
	if A != 0 {
		goto b8
	}
	a7 = ck
b9:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	a8 = f + 4
	a9 = cj
	goto bZ
b6:
	ci = -1
	if ao <= 0 {
		bb = ci
		goto k
	}
	cj = ci
	goto b7
b8:
	a7 = ao - 1
	goto b9
b0:
	m.StepsLeft = b - 1
	gw = Fn5717(m, a8, a6, ap)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto b5
	}
	ba = gw
	goto b1
b2:
	if A == 0 {
		bb = ba
		goto k
	}
	gz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(gA)
	goto b3
b4:
	m.G0 = f + 32
	cm = bb
	goto l
an:
	ar = cn
	goto ao
ap:
	co = 0
	gO = m.G1
	if gO == 2 {
		goto ca
	}
	Q = ar
	bd = c
	cp = co
cb:
	gW = m.G1
	if gW == 2 {
		goto cc
	}
	cq = co
cd:
	g3 = m.G1
	if g3 == 0 {
		goto ce
	}
	as = cp
cf:
	g5 = m.G1
	cr = 0
	if base.B2i32(g5 == cr)|base.B2i32(cq == cr) != 0 {
		goto cg
	}
	ct = Q
ch:
	g8 = m.G1
	if g8 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hi = m.G1
	if hi == 1 {
		j = ar
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 7
		goto a
	}
	bf = cv
	goto aq
ca:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(bc)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	Q = gT
	bd = gU
	cp = gV
	goto cb
cj:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Q
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = as
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cv = 0
	goto m
cc:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cq = g2
	goto cd
ce:
	m.StepsLeft = b - 1
	g4 = Fn8120(m, Q)
	a = m.M
	b = m.StepsLeft
	as = g4
	goto cf
cg:
	cs = 1
	m.StepsLeft = b - 1
	g6 = Fn8092(m, Q, cs, as, bd)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == cs {
		goto cj
	}
	ct = g6
	goto ch
ci:
	if ct != as {
		goto ck
	}
	cu = 0
cl:
	cv = cu
	goto m
ck:
	cu = -1
	goto cl
ar:
	m.StepsLeft = b - 1
	hk = Fn7355(m, 0, c)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = bf
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 8
		goto a
	}
	cw = hk
	goto as
at:
	hn = *(*int32)(unsafe.Add(a, _consts[55]))
	at = base.B2i32(hn <= 0)
	goto au
av:
	if at != 0 {
		cH = at
		cI = u
		cJ = h
		cK = e
		goto aE
	}
	cx = 18643200
	cy = 0
	goto aw
ay:
	hq = *(*int32)(unsafe.Add(a, uint32(I)))
	hr = *(*int32)(unsafe.Add(a, uint32(I+4)))
	av = hr
	R = hq
	goto az
aA:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, c, av)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = av
		k = c
		l = I
		n = au
		o = R
		s = q
		t = r
		p = 9
		goto a
	}
	goto aB
aC:
	cB = I + 8
	aw = au + 1
	cC = *(*int32)(unsafe.Add(a, _consts[55]))
	cD = base.B2i32(aw < cC)
	if aw < cC {
		cz = cD
		I = cB
		au = aw
		cA = R
		goto ax
	}
	cE = cD
	cF = cB
	cG = aw
	goto aD
aF:
	hw = *(*int32)(unsafe.Add(a, _consts[49]))
	if c == hw {
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, _consts[48]))
	if c == hx {
		goto b
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	hz = Fn8082(m, c)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		j = cH
		k = c
		l = cI
		n = cJ
		o = cK
		s = q
		t = r
		p = 10
		goto a
	}
	goto b
aI:
	m.G0 = d + 272
	goto e
v:
	m.StepsLeft = b - 1
	hN = Fn7939(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ec, ed, ee, ef, eg, d, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ai, aj, U, b1, aX, aY, b2, aZ, a0, a1 int32
	var a2, b3, a3, a4, a5, ew, ex, ey, ez, eA, eB, eC, p, eD, eE, b4 int32
	var a6, q, eF, b5, V, b6, b7, b8, b9, ca, eG, ak, al, eH, am, eI int32
	var cb, W, eJ, eK, eL, eM, eN, an, eO, eP, eQ, eR, ao, cc, cd, ce int32
	var eS, eT, eU, eV, eW, eX, eY, cf, eZ, e0, a7, cg, ch, ci, cj, ck int32
	var e1, ap, e2, cl, aq, cm, ar, e3, cn, e4, co, cp, cq, cr, cs, e5 int32
	var a8, a9, e6, ct, e7, e8, e9, fa, fb, fc, fd, fe, as, ff, fg, fh int32
	var fi, cu, fj, ba, fk, cv, n, r, cw, cx, at, cy, cz, cA, bb, y int32
	var cB, X, cC, fl, z, cD, cE, cF, cG, cH, cI, cJ, k, au, bc, g int32
	var h, c, i, l, fm, cK, cL, cM, fn, bd, be, av, cN, cO, cP, cQ int32
	var cR, bf, cS, cT, bg, cU, cV, bh, cW, cX, fo, bi, fp, cY, cZ, aw int32
	var bj, Y, fq, c0, c1, bk, A, fr, ax, fs, ft, fu, fv, fw, ay, fx int32
	var fy, fz, fA, az, c2, bl, bm, fB, fC, fD, fE, fF, fG, fH, Z, fI int32
	var fJ, aa, fK, c3, fL, fM, ab, fN, fO, c4, fP, s, fQ, fR, c5, fS int32
	var fT, fU, fV, fW, fX, fY, ac, fZ, f0, aA, aB, aC, f1, f2, f3, f4 int32
	var f5, f6, aD, f7, f8, f9, c6, c7, ga, B, gb, c8, gc, gd, ge, gf int32
	var c9, t, aE, ad, gg, da, db, aF, gh, gi, gj, gk, gl, bn, gm, gn int32
	var gp, bo, dc, bp, gq, gr, gs, gt, gu, gv, gw, bq, gx, gy, dd, o int32
	var de, gz, df, br, bs, gA, bt, gB, dg, gC, gD, bu, gE, dh, gF, di int32
	var gG, gH, dj, dk, gI, gJ, gK, gL, gM, gN, bv, gO, gP, gQ, dl, gR int32
	var u, gS, gT, dm, bw, dn, gU, do, dp, dq, aG, j, dr, ds, C, D int32
	var gV, dt, bx, by, bz, du, dv, dw, dx, dy, aH, v, aI, gW, dz, aJ int32
	var E, gX, bA, gY, gZ, g0, g1, g2, bB, g3, g4, g5, w, bC, bD, g6 int32
	var g7, g8, g9, ha, hb, hc, bE, hd, dA, he, hf, x, hg, bF, hh, bG int32
	var dB, dC, dD, dE, dF, dG, dH, dI, aK, dJ, hi, bH, hj, hk, dK, hl int32
	var hm, dL, dM, dN, dO, hn, ho, hp, hq, hr, hs, bI, ht, hu, hv, dP int32
	var hw, ae, hx, bJ, dQ, aL, bK, bL, hy, hz, hA, hB, hC, hD, bM, hE int32
	var hF, hG, bN, af, bO, hH, hI, hJ, hK, hL, hM, hN, dR, hO, dS, bP int32
	var hP, dT, hQ, hR, hS, hT, hU, hV, hW, hX, bQ, hY, hZ, h0, dU, h1 int32
	var dV, h2, dW, dX, bR, bS, aM, bT, bU, h3, h4, h5, h6, h7, h8, bV int32
	var h9, ia, ib, bW, ag, bX, ic, id, ie, ig, ih, ii, ij, dY, ik, dZ int32
	var bY, il, d0, im, in, io, ip, iq, ir, is, it, bZ, iu, iv, iw, d1 int32
	var ix, d2, aN, aO, ah, aP, aQ, aR, aS, aT, aU, iy, d3, iz, d4, aV int32
	var iA, iB, aW, iC, iD, b0, iE, d5, iF, d6, d7, d8, iG, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, iH, iI, iJ, iK, iL int32
	var iM, e, iN, iO, iP int32
	var d9, ea, eb int64
	f = 0
	ec = m.G1
	if ec == 2 {
		goto s
	}
	ai = l0
	aj = l1
	U = l2
	b1 = f
	aX = f
	aY = f
	b2 = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	b3 = f
	a3 = f
	a4 = f
	a5 = f
t:
	ew = m.G1
	if ew == 2 {
		goto u
	}
	p = f
v:
	eD = m.G1
	if eD == 0 {
		goto w
	}
	a6 = b1
	q = b3
x:
	eF = m.G1
	if eF == 0 {
		goto y
	}
	ak = a6
	al = b2
z:
	eH = m.G1
	if eH == 0 {
		goto A
	}
	am = ak
B:
	eI = m.G1
	cb = 0
	if base.B2i32(eI == cb)|base.B2i32(p == cb) != 0 {
		goto C
	}
D:
	cu = am
E:
	fj = m.G1
	if fj != 0 {
		goto F
	}
	ba = base.B2i32(U == 0)
G:
	fk = m.G1
	if fk == 0 {
		goto H
	}
	cv = aY
I:
	n = aj
	r = U
	cw = ba
	cx = aX
	at = cv
	cy = al
	cz = aZ
	cA = a0
	bb = a1
	y = a2
	cB = a3
	X = a4
	cC = a5
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto K
	}
	k = cw
	au = cx
	bc = at
	g = cy
	h = cz
	c = cA
	i = cB
	l = cC
L:
	fm = m.G1
	if fm == 0 {
		goto M
	}
	aw = au
	bj = bc
	Y = bb
N:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	bk = bj
	A = X
P:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(p == 1) != 0 {
		goto Q
	}
	B = bk
R:
	gb = m.G1
	if gb == 0 {
		goto S
	}
	t = aw
	aE = Y
	ad = y
T:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
	u = ad
V:
	gS = m.G1
	if gS == 0 {
		goto W
	}
	do = B
	dp = h
	dq = aE
X:
	aG = t
	j = do
	dr = dp
	ds = dq
	C = u
	D = A
Y:
	gV = m.G1
	if gV == 0 {
		goto Z
	}
	aH = aG
	v = dr
	aI = ds
aa:
	gW = m.G1
	if gW == 0 {
		goto ab
	}
	aJ = k
	E = aH
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(p == 3) != 0 {
		goto ad
	}
	ae = c
ae:
	hx = m.G1
	if hx == 0 {
		goto af
	}
	aL = aJ
	bK = aI
	bL = i
ag:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(p == 4) != 0 {
		goto ah
	}
	dV = aL
ai:
	h2 = m.G1
	if h2 == 0 {
		goto aj
	}
	dX = dV
ak:
	bR = dX
	bS = E
	aM = ae
	bT = bK
	bU = bL
al:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(p == 5) != 0 {
		goto am
	}
	d2 = bR
an:
	aN = d2
	aO = bS
	ah = j
	aP = v
	aQ = aM
	aR = bT
	aS = C
	aT = bU
	aU = D
c:
	iy = m.G1
	if iy == 0 {
		goto ao
	}
ap:
	iz = m.G1
	if iz != 0 {
		goto aq
	}
	d4 = ah << 2
ar:
	aV = d4
as:
	iA = m.G1
	if iA != 0 {
		goto at
	}
	iB = *(*int32)(unsafe.Add(a, _consts[26]))
	if iB == 0 {
		goto au
	}
av:
	if ai != 0 {
		goto aw
	}
	d6 = aV
ax:
	d7 = d6
ay:
	d8 = d7
az:
	iG = m.G1
	if iG == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 60
	eg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+16))
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	em = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	er = *(*int32)(unsafe.Add(a, uint32(d)+44))
	es = *(*int32)(unsafe.Add(a, uint32(d)+48))
	et = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = eh
	aj = ev
	U = ei
	b1 = ej
	aX = ek
	aY = el
	b2 = em
	aZ = en
	a0 = eo
	a1 = ep
	a2 = er
	b3 = eq
	a3 = es
	a4 = et
	a5 = eu
	goto t
a:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = T
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 60
	m.StepsLeft = b
	return 0
u:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	p = eC
	goto v
w:
	eE = m.G0
	b4 = eE - 16
	m.G0 = b4
	a6 = base.B2i32(U != 1)
	q = b4
	goto x
y:
	if a6 != 0 {
		eG = *(*int32)(unsafe.Add(a, _consts[26]))
		ak = eG
		al = 0
		goto z
	}
	b5 = 4
	V = *(*int32)(unsafe.Add(a, uint32(aj)))
	if V&1 != 0 {
		goto aB
	}
	b6 = 0
aC:
	if uint32(V) < 175 {
		goto aD
	}
	b7 = b6
aE:
	if 174 < uint32(V) {
		goto aF
	}
	b8 = V
aG:
	b9 = 3
	if ai != 0 {
		goto aH
	}
	ca = 1
aI:
	d8 = b7 | b8<<(uint(b9)%32) | ca
	goto az
aB:
	b6 = b5
	goto aC
aD:
	b7 = b5
	goto aE
aF:
	b8 = int32(uint32(V) >> 4)
	goto aG
aH:
	ca = b9
	goto aI
A:
	if ak != 0 {
		cu = ak
		goto E
	}
	am = q + 8
	goto B
C:
	W = 0
	eJ = m.G1
	if eJ == 2 {
		goto aJ
	}
	ao = am
	cc = W
	cd = W
	ce = W
aK:
	eS = m.G1
	if eS == 2 {
		goto aL
	}
	cf = W
aM:
	eZ = m.G1
	if eZ == 0 {
		goto aN
	}
	cl = W
	aq = cc
	cm = cd
	ar = ce
aO:
	e3 = m.G1
	if e3 == 0 {
		goto aP
	}
	a9 = cm
aQ:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(cf == ct) != 0 {
		goto aR
	}
d:
	e8 = m.G1
	if e8 == 0 {
		goto aS
	}
e:
	fi = m.G1
	if fi == 1 {
		F = aj
		G = U
		H = am
		I = aX
		J = aY
		K = al
		L = aZ
		N = a0
		O = a1
		P = a2
		Q = a3
		R = a4
		S = a5
		T = 0
		goto a
	}
	goto D
aJ:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	eP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = eO
	cc = eR
	cd = eP
	ce = eQ
	goto aK
aT:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto e
aL:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cf = eY
	goto aM
aN:
	e0 = m.G0
	a7 = e0 - 16
	m.G0 = a7
	cg = *(*int32)(unsafe.Add(a, _consts[28]))
	ch = *(*int32)(unsafe.Add(a, _consts[26]))
	if ch != 0 {
		ap = ch
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ci
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	if ck == cj {
		ap = cj
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ap = e1
f:
	e2 = *(*int32)(unsafe.Add(a, uint32(cg+44)))
	cl = base.B2i32(ap != e2)
	aq = a7
	cm = ap
	ar = cg
	goto aO
aP:
	if cl == 0 {
		goto aU
	}
	cp = *(*int32)(unsafe.Add(a, _consts[26]))
	if cp != 0 {
		a8 = cp
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	if cs == cr {
		a8 = cr
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	a8 = e5
g:
	a9 = a8
	goto aQ
aU:
	cn = ar + 48
	e4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	*(*int32)(unsafe.Add(a, uint32(ao))) = co
	goto d
aR:
	m.StepsLeft = b - 1
	Fn7358(m, a9, ar, ao)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aT
	}
	goto d
aS:
	m.G0 = aq + 16
	goto e
F:
	ba = cu
	goto G
H:
	if ba != 0 {
		aV = al
		goto as
	}
	cv = 0
	goto I
K:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 174 < uint32(z) {
		goto aV
	}
	cD = z
aW:
	cE = 1
	cF = *(*int32)(unsafe.Add(a, _consts[56]))
	cG = 8
	cH = cF + cG
	cI = at * 12
	cJ = *(*int32)(unsafe.Add(a, uint32(cH+cI+cG)))
	k = at
	au = cH
	bc = base.B2i32(cJ == 0)
	g = z
	h = cF
	c = cJ
	i = cD<<(uint(cE)%32) | (z|base.B2i32(uint32(z) < 175))&cE
	l = cI
	goto L
aV:
	cD = int32(uint32(z) >> 4)
	goto aW
M:
	if bc != 0 {
		goto h
	}
	if c&1 != 0 {
		goto aX
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= bd {
		bi = bd
		goto i
	}
	if 174 < uint32(g) {
		goto aY
	}
	av = g
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cO = 2
	cP = cN + be<<(uint(cO)%32)
	cQ = 1
	cR = be - cQ
	bf = av & cR
	cS = *(*int32)(unsafe.Add(a, uint32(cP+bf<<(uint(cO)%32))))
	if av != int32(uint32(cS)>>(uint(cQ)%32)) {
		goto a0
	}
	cX = bf
a1:
	fo = *(*int32)(unsafe.Add(a, uint32(cN+cX<<2)))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = fo
	bi = 1
i:
	if bi != 0 {
		fp = *(*int32)(unsafe.Add(a, uint32(q)+12))
		aN = k
		aO = au
		ah = fp
		aP = h
		aQ = c
		aR = bb
		aS = y
		aT = i
		aU = X
		goto c
	}
h:
	cY = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = cY
	bj = cZ
	Y = base.B2i32(uint32(cY) <= uint32(cZ))
	goto N
aX:
	cK = int32(uint32(c) >> 1)
	cL = cK * 12
	cM = *(*int32)(unsafe.Add(a, uint32(cL+au+4)))
	fn = base.B2i32(i != cM)
	if i != cM {
		goto h
	}
	aN = k
	aO = fn
	ah = cK
	aP = h
	aQ = c
	aR = cL
	aS = y
	aT = i
	aU = X
	goto c
aY:
	av = int32(uint32(g) >> 4)
	goto aZ
a0:
	cT = bf
	bg = 1
	cU = cS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cU&1 == 0 {
		bi = bd
		goto i
	}
	cV = 1
	bh = (cT + bg) & cR
	cW = *(*int32)(unsafe.Add(a, uint32(cP+bh<<2)))
	if av != int32(uint32(cW)>>(uint(cV)%32)) {
		cT = bh
		bg = bg + cV
		cU = cW
		goto a2
	}
	cX = bh
	goto a1
O:
	if Y != 0 {
		c0 = 1
		c1 = aw << (uint(c0) % 32)
		bk = c1
		A = c1 | c0
		goto P
	}
	aG = h
	j = bj
	dr = h
	ds = Y
	C = y
	D = X
	goto Y
Q:
	ax = 0
	fs = m.G1
	if fs == 2 {
		goto a3
	}
	az = A
	c2 = ax
	bl = ax
	bm = ax
a4:
	fB = m.G1
	if fB == 2 {
		goto a5
	}
	Z = ax
a6:
	fI = m.G1
	if fI == 0 {
		goto a7
	}
	aa = c2
a8:
	fK = m.G1
	c3 = 0
	if base.B2i32(fK == c3)|base.B2i32(Z == c3) != 0 {
		goto a9
	}
	ab = bl
ba:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(Z == 1) != 0 {
		goto bb
	}
	s = aa
bc:
	fQ = m.G1
	fR = m.G1
	if fR != 0 {
		goto bd
	}
	c5 = base.B2i32(s != -1)
be:
	if base.B2i32(fQ == 0)&c5 == 0 {
		goto bf
	}
bg:
	fV = m.G1
	if fV == 0 {
		goto bh
	}
bi:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(Z == 3) != 0 {
		goto bj
	}
	ac = s
bk:
	fZ = m.G1
	if fZ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c7 = 1
	ga = m.G1
	if ga == c7 {
		F = n
		G = r
		H = k
		I = aw
		J = bk
		K = g
		L = h
		N = c
		O = Y
		P = y
		Q = i
		R = A
		S = l
		T = c7
		goto a
	}
	B = c6
	goto R
a3:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ay)))
	fy = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = fx
	c2 = fA
	bl = fy
	bm = fz
	goto a4
b:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = aC
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bm
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 16
	c6 = 0
	goto j
a5:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	Z = fH
	goto a6
a7:
	fJ = *(*int32)(unsafe.Add(a, _consts[32]))
	aa = fJ
	goto a8
a9:
	m.StepsLeft = b - 1
	fL = Fn2729(m, 12, az, 8, aa)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aA = aa
		aB = bl
		aC = 0
		goto b
	}
	ab = fL
	goto ba
bb:
	m.StepsLeft = b - 1
	fO = Fn7936(m, ab, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fP = m.G1
	if fP == c4 {
		aA = aa
		aB = ab
		aC = c4
		goto b
	}
	s = fO
	goto bc
bd:
	c5 = bm
	goto be
bf:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(Z == 2) != 0 {
		goto bm
	}
bn:
	fU = m.G1
	if fU == 0 {
		goto bo
	}
	goto bg
bm:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		aA = s
		aB = ab
		aC = 2
		goto b
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = az
	goto bi
bj:
	m.StepsLeft = b - 1
	fX = Fn2746(m, 0, s, 17888200)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aA = s
		aB = ab
		aC = 3
		goto b
	}
	ac = fX
	goto bk
bl:
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f0 | 256
	m.StepsLeft = b - 1
	Fn2823(m, ac)
	a = m.M
	b = m.StepsLeft
	c6 = ac
	goto j
S:
	c8 = B + 20
	gc = *(*int32)(unsafe.Add(a, uint32(h)))
	gd = *(*int32)(unsafe.Add(a, _consts[32]))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if ge&1 != 0 {
		goto bp
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = gf
bq:
	t = c9
	aE = gd
	ad = gc
	goto T
bp:
	c9 = c8
	goto bq
U:
	da = 12
	db = 8
	aF = 0
	gh = m.G1
	if gh == 2 {
		goto br
	}
	bo = aE
	dc = aF
	bp = aF
bs:
	gq = m.G1
	if gq == 2 {
		goto bt
	}
	bq = aF
bu:
	gx = m.G1
	if gx == 0 {
		goto bv
	}
	o = dc
	de = aF
	ea = 0
bw:
	gz = m.G1
	if gz == 0 {
		goto bx
	}
	bt = bp
by:
	gB = m.G1
	dg = 0
	if base.B2i32(gB == dg)|base.B2i32(bq == dg) != 0 {
		goto bz
	}
bA:
	gD = m.G1
	if gD == 0 {
		goto bB
	}
	bu = bt
bC:
	gE = m.G1
	if gE == 0 {
		goto bD
	}
	dh = bu
bE:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bq == 1) != 0 {
		goto bF
	}
bG:
	gH = m.G1
	if gH == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		F = n
		G = r
		H = k
		I = t
		J = B
		K = g
		L = h
		N = c
		O = aE
		P = ad
		Q = i
		R = A
		S = l
		T = 2
		goto a
	}
	u = dl
	goto V
br:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	gn = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = gm
	dc = gn
	bp = gp
	goto bs
l:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dk
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bo
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dj
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 12
	dl = 0
	goto k
bt:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bq = gw
	goto bu
bv:
	gy = m.G0
	dd = gy - 16
	m.G0 = dd
	d9 = base.I64_extend_i32_u(da) * base.I64_extend_i32_u(ad)
	o = dd
	de = base.I32_wrap_i64(int64(uint64(d9) >> 32))
	ea = d9
	goto bw
bx:
	if de == 0 {
		goto bI
	}
	bs = bp
bJ:
	m.StepsLeft = b - 1
	gA = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	if gA != 0 {
		dh = bs
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	bt = bs
	goto by
bI:
	df = base.I32_wrap_i64(ea)
	br = df + db
	if uint32(df) <= uint32(br) {
		bu = br
		goto bC
	}
	bs = br
	goto bJ
bz:
	m.StepsLeft = b - 1
	Fn2727(m, bo, 16783195, o)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		dj = bt
		dk = 0
		goto l
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.G0 = o + 16
	dl = bu
	goto k
bF:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	di = 1
	gG = m.G1
	if gG == di {
		dj = dh
		dk = di
		goto l
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gT = base.B2i32(u == 0)
	if u == 0 {
		bw = gT
		goto m
	}
	dm = base.B2i32(u == 0)
	if u == 0 {
		bw = dm
		goto m
	}
	base.MemoryCopy(m, t, h, u)
	bw = dm
m:
	dn = t + 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = A
	*(*int32)(unsafe.Add(a, _consts[57])) = B
	*(*int32)(unsafe.Add(a, _consts[56])) = t
	gU = *(*int32)(unsafe.Add(a, uint32(t)))
	do = gU
	dp = dn
	dq = bw
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = j + 1
	dt = 8
	bx = aG + dt
	by = bx + j*12
	*(*int32)(unsafe.Add(a, uint32(by))) = k
	bz = by + dt
	du = 0
	*(*int32)(unsafe.Add(a, uint32(bz))) = du
	dv = by + 4
	*(*int32)(unsafe.Add(a, uint32(dv))) = i
	if c != du {
		aH = base.B2i32(c&1 == 0)
		v = bx
		aI = bz
		goto aa
	}
	dw = bx + l + 8
	dx = 1
	dy = j<<(uint(dx)%32) | dx
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy
	aN = dy
	aO = dv
	ah = j
	aP = dw
	aQ = c
	aR = bz
	aS = C
	aT = i
	aU = D
	goto c
ab:
	if aH != 0 {
		bR = k
		bS = aH
		aM = c
		bT = aI
		bU = i
		goto al
	}
	if k != 0 {
		goto bK
	}
	dz = 128
bL:
	aJ = dz
	E = int32(uint32(c) >> 1)
	goto ac
bK:
	dz = 2
	goto bL
ad:
	bA = 0
	gY = m.G1
	if gY == 2 {
		goto bM
	}
	w = aJ
	bC = bA
	bD = bA
bN:
	g6 = m.G1
	if g6 == 2 {
		goto bO
	}
	bE = bA
bP:
	hd = m.G1
	dA = 0
	if base.B2i32(hd == dA)|base.B2i32(bE == dA) != 0 {
		goto bQ
	}
	x = bD
bR:
	hg = m.G1
	if hg == 0 {
		goto bS
	}
	bF = bC
bT:
	hh = m.G1
	if hh == 0 {
		goto bU
	}
	aK = w
	dJ = bF
bV:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(bE == 1) != 0 {
		goto bW
	}
	dK = aK
bX:
	hl = m.G1
	if hl == 0 {
		goto bY
	}
n:
	hm = m.G1
	if hm == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hw = m.G1
	if hw == 1 {
		F = n
		G = r
		H = aJ
		I = E
		J = j
		K = g
		L = v
		N = c
		O = aI
		P = C
		Q = i
		R = D
		S = l
		T = 3
		goto a
	}
	ae = dP
	goto ae
bM:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 12
	g2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	w = g3
	bC = g4
	bD = g5
	goto bN
p:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dO
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dN
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 12
	dP = 0
	goto o
bO:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	bE = hc
	goto bP
bQ:
	m.StepsLeft = b - 1
	he = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		dL = w
		dM = bC
		dN = bD
		dO = 0
		goto p
	}
	x = he
	goto bR
bS:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(x))) = eb
	bF = base.B2i32(w <= 0)
	goto bT
bU:
	if bF != 0 {
		goto n
	}
	bG = 2
	dB = 3
	dC = int32(uint32(w) >> (uint(dB) % 32))
	dD = dC | int32(uint32(int32(uint32(w)>>(uint(bG)%32))|w|dC)>>(uint(bG)%32))
	dE = 4
	dF = dD | int32(uint32(dD)>>(uint(dE)%32))
	dG = dF | int32(uint32(dF)>>8)
	dH = int32(uint32(dG) >> 16)
	dI = (dG|dH)<<(uint(bG)%32) + dE
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	aK = dI << (uint(dB) % 32)
	dJ = dH
	goto bV
bW:
	bH = 1
	m.StepsLeft = b - 1
	hj = Fn2751(m, bH, aK)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == bH {
		dL = aK
		dM = dJ
		dN = x
		dO = bH
		goto p
	}
	dK = hj
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dK
	goto n
bZ:
	dP = x
	goto o
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(v+E*12+4)))
	dQ = bJ & 1
	aL = dQ | bJ<<3 | 10
	bK = dQ
	bL = bJ
	goto ag
ah:
	hz = m.G1
	if hz == 2 {
		goto b0
	}
	bN = ae
	af = aL
	bO = E
b1:
	hH = m.G1
	if hH == 2 {
		goto b2
	}
	dR = 0
b3:
	hO = m.G1
	if hO == 0 {
		goto b4
	}
	bP = af
b5:
	hP = m.G1
	dT = 0
	if base.B2i32(hP == dT)|base.B2i32(dR == dT) != 0 {
		goto b6
	}
b7:
	hR = m.G1
	if hR == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h1 = m.G1
	if h1 == 1 {
		F = n
		G = r
		H = aL
		I = E
		J = j
		K = g
		L = v
		N = ae
		O = bK
		P = C
		Q = bL
		R = D
		S = l
		T = 4
		goto a
	}
	dV = dU
	goto ai
b0:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bM)))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bN = hE
	af = hF
	bO = hG
	goto b1
b9:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bO
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 12
	dU = 0
	goto q
b2:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dR = hN
	goto b3
b4:
	if 174 < uint32(af) {
		goto ca
	}
	dS = af
cb:
	bP = dS
	goto b5
ca:
	dS = int32(uint32(af) >> 4)
	goto cb
b6:
	m.StepsLeft = b - 1
	Fn6249(m, bN, bP, bO)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto b9
	}
	goto b7
b8:
	dU = 1
	goto q
aj:
	dW = v + l + 8
	*(*int32)(unsafe.Add(a, uint32(dW))) = ae
	dX = dW
	goto ak
am:
	h4 = m.G1
	if h4 == 2 {
		goto cc
	}
	bW = aM
	ag = g
	bX = j
cd:
	ic = m.G1
	if ic == 2 {
		goto ce
	}
	dY = 0
cf:
	ik = m.G1
	if ik == 0 {
		goto cg
	}
	bY = ag
ch:
	il = m.G1
	d0 = 0
	if base.B2i32(il == d0)|base.B2i32(dY == d0) != 0 {
		goto ci
	}
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ix = m.G1
	if ix == 1 {
		F = n
		G = r
		H = bR
		I = bS
		J = j
		K = g
		L = v
		N = aM
		O = bT
		P = C
		Q = bU
		R = D
		S = l
		T = 5
		goto a
	}
	d2 = d1
	goto an
cc:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 12
	h8 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	ia = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	bW = h9
	ag = ia
	bX = ib
	goto cd
cl:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = 0
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bX
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 12
	d1 = 0
	goto r
ce:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	dY = ij
	goto cf
cg:
	if 174 < uint32(ag) {
		goto cm
	}
	dZ = ag
cn:
	bY = dZ
	goto ch
cm:
	dZ = int32(uint32(ag) >> 4)
	goto cn
ci:
	m.StepsLeft = b - 1
	Fn6249(m, bW, bY, bX)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		goto cl
	}
	goto cj
ck:
	d1 = 1
	goto r
ao:
	d3 = r - 1
	if d3 != 0 {
		n = n + 4
		r = d3
		cw = aN
		cx = aO
		at = ah
		cy = g
		cz = aP
		cA = aQ
		bb = aR
		y = aS
		cB = aT
		X = aU
		cC = l
		goto J
	}
	goto ap
aq:
	d4 = g
	goto ar
at:
	d7 = aV
	goto ay
au:
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	iC = *(*int32)(unsafe.Add(a, uint32(aW+184)))
	iD = *(*int32)(unsafe.Add(a, uint32(aW+44)))
	if iC == iD {
	}
	b0 = aW + 48
	iE = *(*int32)(unsafe.Add(a, uint32(b0)))
	d5 = iE - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = d5
	*(*int32)(unsafe.Add(a, uint32(q+8))) = d5
	iF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if iF == 0 {
		goto co
	}
cp:
	goto av
co:
	*(*int32)(unsafe.Add(a, uint32(aW+44))) = 0
	goto cp
aw:
	d6 = aV | 2
	goto ax
aA:
	m.G0 = q + 16
	m.StepsLeft = b
	return d8
}
func Fn2645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dz, dA, dB, dC, dD, t, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var bX, e, a6, K, L, bY, A, u, v, dN, dO, dP, dQ, dR, dS, dT int32
	var f, dU, dV, a7, ar, w, dW, bZ, b0, b1, a8, dX, as, U, dY, b2 int32
	var dZ, b3, d0, d1, a9, d2, V, d3, ba, d4, d5, d6, d7, d8, W, d9 int32
	var ea, eb, ec, ed, at, bb, bc, bd, be, ee, ef, eg, eh, ei, ej, ek int32
	var el, b4, b5, em, en, b6, eo, ep, eq, er, es, et, eu, X, ev, ew int32
	var ex, b7, b8, ey, bf, ez, au, eA, bg, eB, eC, eD, eE, eF, b9, eG int32
	var eH, av, ca, eI, eJ, eK, eL, eM, eN, eO, cb, eP, cc, D, cd, eQ int32
	var eR, eS, ce, eT, eU, bh, eV, cf, eW, eX, eY, eZ, e0, e1, e2, cg int32
	var e3, e4, e5, ch, e6, ci, e7, e8, cj, bi, aw, bj, e9, ax, fa, fb int32
	var fc, fd, fe, ay, ff, fg, fh, fi, d, ck, cl, Y, fj, fk, fl, fm int32
	var fn, fo, fp, N, fq, fr, cm, cn, az, bk, fs, co, bl, ft, cp, fu int32
	var fv, h, fw, aA, fx, aB, cq, cr, Z, bm, fy, fz, cs, fA, aa, fB int32
	var fC, fD, aC, aD, fE, fF, fG, ct, E, O, P, Q, fH, fI, fJ, aE int32
	var fK, fL, fM, cu, fN, ab, ac, ad, ae, af, fO, fP, fQ, fR, fS, fT int32
	var aF, fU, fV, fW, cv, fX, ag, fY, cw, fZ, f0, cx, cy, bn, f1, cz int32
	var bo, aG, i, c, ah, f2, cA, cB, aH, aI, f3, cC, f4, f5, f6, cD int32
	var ai, f7, cE, cF, f8, f9, bp, aJ, ga, aK, gb, gc, gd, ge, gf, aL int32
	var gg, gh, gi, gj, aM, bq, br, cG, gk, gl, gm, gn, gp, gq, gr, cH int32
	var gs, gt, gu, bs, bt, gv, cI, gw, gx, cJ, gy, gz, gA, gB, gC, gD int32
	var gE, aN, gF, gG, gH, cK, gI, bu, gJ, aO, aP, gK, cL, cM, aQ, aj int32
	var R, gL, cN, gM, gN, gO, cO, ak, gP, cP, cQ, gQ, gR, bv, aR, F int32
	var G, gS, S, cR, gT, gU, aS, cS, T, gV, cT, al, bw, bx, by, cU int32
	var gW, gX, aT, gY, gZ, g0, g1, g2, H, g3, g4, g5, g6, g7, g8, g9 int32
	var bz, I, bA, cV, cW, cX, bB, ha, hb, hc, hd, he, hf, hg, cY, hh int32
	var bC, bD, hi, cZ, B, c0, aU, c1, hj, hk, bE, hl, aV, c2, c3, hm int32
	var bF, aW, hn, c4, bG, ho, c5, hp, hq, c6, hr, c7, bH, c8, aX, hs int32
	var ht, bI, hu, hv, hw, hx, hy, hz, hA, J, hB, hC, hD, c9, hE, am int32
	var hF, da, db, bJ, aY, bK, hG, dc, bL, dd, hH, de, df, an, ao, ap int32
	var C, hI, dg, bM, bN, hJ, dh, di, dj, dk, aZ, dl, g, bO, x, hK int32
	var a0, dm, aq, a1, hL, dn, hM, hN, hO, do, bP, hP, dp, hQ, bQ, bR int32
	var hR, bS, dq, a2, bT, hS, dr, hT, hU, hV, hW, hX, a3, hY, hZ, h0 int32
	var h1, a4, bU, bV, ds, h2, h3, h4, h5, h6, h7, h8, dt, h9, ia, bW int32
	var ib, du, ic, id, dv, ie, ig, ih, ii, ij, ik, il, a5, im, in, io int32
	var dw, ip, dx, dy, iq, j, k, l, n, o, p, q, r, s, ir, is int32
	var it, iu, iv, iw, y, ix, iy, iz int32
	z = 0
	dz = m.G1
	if dz == 2 {
		goto s
	}
	bX = l0
	e = l1
	a6 = z
	K = z
	L = z
	bY = z
	A = z
	u = z
	v = z
t:
	dN = m.G1
	if dN == 2 {
		goto u
	}
	f = z
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	ar = bX
	w = bY
x:
	dW = m.G1
	if dW == 0 {
		goto y
	}
	as = ar
	U = a6
z:
	dY = m.G1
	if U != 0 {
		goto A
	}
	b2 = 1
B:
	if b2 != 0 {
		goto C
	}
	V = U
D:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	bf = as
F:
	ez = m.G1
	if ez == 0 {
		goto G
	}
	au = bf
H:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ci = au
J:
	e7 = m.G1
	if e7 == 0 {
		goto K
	}
	cj = e
L:
	bi = ci
	aw = cj
	bj = V
M:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	ag = aw
O:
	fY = m.G1
	if fY == 0 {
		goto P
	}
	bo = bi
	aG = ag
	i = bj
	c = K
	ah = L
Q:
	f2 = m.G1
	if f2 == 0 {
		goto R
	}
	aH = bo
	aI = aG
S:
	f3 = m.G1
	if aH != 0 {
		goto T
	}
	cC = 1
U:
	if cC != 0 {
		goto V
	}
	ai = aI
W:
	f7 = m.G1
	if f7 == 0 {
		goto X
	}
	aJ = aH
Y:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	bu = ai
aa:
	gJ = m.G1
	if gJ == 0 {
		dy = bu
		goto ab
	}
	aO = aJ
	aP = bu
ac:
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aQ = aP
	aj = ah
	R = A
ae:
	gL = m.G1
	if aj != 0 {
		goto af
	}
	cN = 1
ag:
	if cN != 0 {
		goto ah
	}
	ak = aQ
ai:
	gP = m.G1
	if gP == 0 {
		goto aj
	}
	aR = aO
	F = u
	G = v
ak:
	gS = m.G1
	if gS|aR == 0 {
		goto al
	}
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	am = ak
an:
	hF = m.G1
	if hF == 0 {
		goto ao
	}
	db = aR
ap:
	bJ = db
	aY = am
	bK = i
f:
	hG = m.G1
	if hG == 0 {
		goto aq
	}
	de = bJ
	df = c
ar:
	an = de
	ao = aY
	ap = bK
	C = df
c:
	hI = m.G1
	if hI == 0 {
		goto as
	}
	dh = an
	di = ao
	dj = ap
	dk = aj
	aZ = R
at:
	dl = dh
	g = di
	bO = dj
	x = dk
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = m.G1
	if hK == 0 {
		goto av
	}
	aq = dl
	a1 = bO
aw:
	hL = m.G1
	if aZ != 0 {
		goto ax
	}
	dn = 1
ay:
	if dn != 0 {
		goto az
	}
	bP = a1
aA:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
	bQ = aq
	bR = bP
g:
	hR = m.G1
	if hR == 0 {
		goto aC
	}
	bT = bR
aD:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
	dx = g
aF:
	dy = dx
ab:
	iq = m.G1
	if iq == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 36
	dD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = dE
	e = dM
	a6 = dF
	K = dG
	L = dH
	bY = dI
	A = dJ
	u = dK
	v = dL
	goto t
a:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = s
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = r
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 36
	m.StepsLeft = b
	return 0
u:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	f = dT
	goto v
w:
	dV = m.G0
	a7 = dV - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	ar = base.B2i32(e == 0)
	w = a7
	goto x
y:
	if ar != 0 {
		a8 = ar
		goto h
	}
	bZ = e & 3
	if bZ != 0 {
		a8 = bZ
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = base.B2i32(b0&31 == 5)
	if b0&31 == 5 {
		bi = b1
		aw = e
		bj = a6
		goto M
	}
	a8 = b1
h:
	dX = *(*int32)(unsafe.Add(a, _consts[58]))
	as = a8
	U = dX
	goto z
A:
	b2 = dY
	goto B
C:
	dZ = m.G1
	b3 = 0
	if base.B2i32(dZ == b3)|base.B2i32(f == b3) != 0 {
		goto aH
	}
	a9 = U
aI:
	d2 = m.G1
	if d2 == 0 {
		goto aJ
	}
aK:
	V = a9
	goto D
aH:
	m.StepsLeft = b - 1
	d0 = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		j = as
		k = e
		l = U
		n = K
		o = L
		p = A
		q = u
		r = v
		s = 0
		goto a
	}
	a9 = d0
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[58])) = a9
	goto aK
E:
	ba = 0
	d4 = m.G1
	if d4 == 2 {
		goto aL
	}
	at = e
	bb = V
	bc = ba
	bd = ba
	be = e
aM:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto aN
	}
	b4 = ba
aO:
	if base.B2i32(ee == 0)|base.B2i32(b4 == 0) != 0 {
		goto aP
	}
	b6 = at
aQ:
	eo = m.G1
	if eo == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b8 = 1
	ey = m.G1
	if ey == b8 {
		j = as
		k = e
		l = V
		n = K
		o = L
		p = A
		q = u
		r = v
		s = b8
		goto a
	}
	bf = b7
	goto F
aL:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(W)+16))
	at = d9
	bb = ea
	bc = eb
	bd = ec
	be = ed
	goto aM
aS:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b5
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = be
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	b7 = 0
	goto i
aN:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	b4 = el
	goto aO
aP:
	b5 = 0
	m.StepsLeft = b - 1
	em = Fn6911(m, at, bb, bc, bd, be, b5)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aS
	}
	b6 = em
	goto aQ
aR:
	b7 = b6
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	au = w + 12
	goto H
I:
	bg = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	av = au
	ca = bg
aU:
	eI = m.G1
	if eI == 2 {
		goto aV
	}
	cb = bg
aW:
	eP = m.G1
	if eP == 0 {
		goto aX
	}
	D = ca
	cd = bg
aY:
	eQ = m.G1
	if eQ == 0 {
		goto aZ
	}
a0:
	eS = m.G1
	ce = 0
	if base.B2i32(eS == ce)|base.B2i32(cb == ce) != 0 {
		goto a1
	}
	bh = D
a2:
	eV = m.G1
	if eV == 0 {
		goto a3
	}
a4:
	cf = bh
a5:
	eW = m.G1
	if eW == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e6 = m.G1
	if e6 == 1 {
		j = au
		k = e
		l = V
		n = K
		o = L
		p = A
		q = u
		r = v
		s = 2
		goto a
	}
	ci = ch
	goto J
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(b9)))
	eH = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	av = eG
	ca = eH
	goto aU
a7:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = av
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = D
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	ch = 0
	goto j
aV:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	cb = eO
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(av)))
	D = cc
	cd = base.B2i32(cc == 0)
	goto aY
aZ:
	if cd != 0 {
		goto k
	}
	if D&3 != 0 {
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if eR&31 == 5 {
		cf = D
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	eT = Fn4368(m, D, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a7
	}
	bh = eT
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(av))) = bh
	goto a4
a6:
	ch = cf
	goto j
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cj = e8
	goto L
N:
	ax = 0
	fa = m.G1
	if fa == 2 {
		goto a8
	}
	d = aw
	ck = ax
	cl = ax
	Y = ax
a9:
	fj = m.G1
	if fj == 2 {
		goto ba
	}
	N = ax
bb:
	fq = m.G1
	if fq == 0 {
		goto bc
	}
	az = ck
	bk = cl
bd:
	fs = m.G1
	if az != 0 {
		goto be
	}
	co = 1
bf:
	bl = 0
	ft = m.G1
	if base.B2i32(ft == bl)|base.B2i32(N == bl) != 0 {
		goto bg
	}
	cp = bl
bh:
	if cp != 0 {
		goto bi
	}
	h = bk
bj:
	fw = m.G1
	if fw != 0 {
		goto bk
	}
	aA = base.B2i32(h&-3 == 0)
bl:
	fx = m.G1
	if fx == 0 {
		goto bm
	}
	Z = aA
	bm = Y
bn:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(N == 1) != 0 {
		goto bo
	}
	aa = bm
bp:
	fB = m.G1
	if fB == 0 {
		goto bq
	}
	aC = Z
	aD = h
br:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(N == 2) != 0 {
		goto bs
	}
	ct = d
bt:
	E = ct
	O = aC
	P = aD
	Q = aa
d:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(N == 3) != 0 {
		goto bu
	}
	aE = E
bv:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(N == 4) != 0 {
		goto bw
	}
	cu = aE
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fX = m.G1
	if fX == 1 {
		j = bi
		k = aw
		l = bj
		n = K
		o = L
		p = A
		q = u
		r = v
		s = 3
		goto a
	}
	ag = cv
	goto O
a8:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	fg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	d = ff
	ck = fg
	cl = fi
	Y = fh
	goto a9
b:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = af
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ab
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ae
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	cv = 0
	goto l
ba:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	N = fp
	goto bb
bc:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = 127
	cn = int32(uint32(fr)>>22) & cm
	az = base.B2i32(cn != cm)
	bk = cn
	goto bd
be:
	co = fs
	goto bf
bg:
	cp = co
	goto bh
bi:
	m.StepsLeft = b - 1
	fu = Fn1843(m, d)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		ab = d
		ac = az
		ad = bk
		ae = Y
		af = 0
		goto b
	}
	h = fu
	goto bj
bk:
	aA = az
	goto bl
bm:
	if aA != 0 {
		E = d
		O = aA
		P = h
		Q = Y
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, _consts[59]))
	if aB == h {
		E = d
		O = aB
		P = h
		Q = Y
		goto d
	}
	m.StepsLeft = b - 1
	cq = Fn1896(m)
	a = m.M
	b = m.StepsLeft
	cr = base.B2i32(cq == 0)
	if cq == 0 {
		E = d
		O = aB
		P = h
		Q = cr
		goto d
	}
	Z = aB
	bm = cr
	goto bn
bo:
	m.StepsLeft = b - 1
	fz = Fn5816(m, d)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fA = m.G1
	if fA == cs {
		ab = d
		ac = Z
		ad = h
		ae = bm
		af = cs
		goto b
	}
	aa = fz
	goto bp
bq:
	if aa != 0 {
		E = d
		O = Z
		P = h
		Q = aa
		goto d
	}
	m.StepsLeft = b - 1
	fC = Fn1850(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn1850(m, Z)
	a = m.M
	b = m.StepsLeft
	aC = fD
	aD = fC
	goto br
bs:
	m.StepsLeft = b - 1
	fF = Fn5840(m, d, aD, aC)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ab = d
		ac = aC
		ad = aD
		ae = aa
		af = 2
		goto b
	}
	ct = fF
	goto bt
bu:
	m.StepsLeft = b - 1
	fI = Fn2560(m, E)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ab = E
		ac = O
		ad = P
		ae = Q
		af = 3
		goto b
	}
	aE = fI
	goto bv
bw:
	m.StepsLeft = b - 1
	fL = Fn5846(m, aE)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		ab = aE
		ac = O
		ad = P
		ae = Q
		af = 4
		goto b
	}
	cu = fL
	goto bx
by:
	cv = cu
	goto l
P:
	cw = ag + 16
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if fZ&32 != 0 {
		goto bz
	}
	cx = cw
bA:
	cy = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = ag
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	cz = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	bo = cz
	aG = f1
	i = bn
	c = cx
	ah = base.B2i32(0 < cz)
	goto Q
bz:
	f0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = f0
	goto bA
R:
	if ah != 0 {
		aO = bo
		aP = aG
		goto ac
	}
	cA = 127
	cB = int32(uint32(aG)>>22) & cA
	aH = base.B2i32(cB != cA)
	aI = cB
	goto S
T:
	cC = f3
	goto U
V:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 4) != 0 {
		goto bB
	}
	cD = aI
bC:
	ai = cD
	goto W
bB:
	m.StepsLeft = b - 1
	f5 = Fn1843(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		j = aH
		k = aI
		l = i
		n = c
		o = ah
		p = A
		q = u
		r = v
		s = 4
		goto a
	}
	cD = f5
	goto bC
X:
	cE = 0
	if ai < cE {
		bp = cE
		goto m
	}
	cF = ai & 16777215
	f8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if f8 <= cF {
		bp = 0
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cF<<4)+uint32(_consts[12])))
	bp = f9
m:
	aJ = bp
	goto Y
Z:
	aK = 0
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aM = aK
	bq = aK
	br = aJ
	cG = aK
bE:
	gk = m.G1
	if gk == 2 {
		goto bF
	}
	cH = aK
bG:
	gs = m.G1
	if gs == 0 {
		goto bH
	}
	bs = br
	bt = cG
bI:
	gv = m.G1
	cI = 0
	if base.B2i32(gv == cI)|base.B2i32(cH == cI) != 0 {
		goto bJ
	}
	cJ = aM
bK:
	gy = m.G1
	if gy == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gI = m.G1
	if gI == 1 {
		j = aJ
		k = ai
		l = i
		n = c
		o = ah
		p = A
		q = u
		r = v
		s = 5
		goto a
	}
	bu = cK
	goto aa
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = gg
	bq = gh
	br = gi
	cG = gj
	goto bE
bM:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bt
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	cK = 0
	goto n
bF:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cH = gr
	goto bG
bH:
	gt = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	gu = Fn1839(m, br)
	a = m.M
	b = m.StepsLeft
	bs = gu
	bt = gt
	goto bI
bJ:
	m.StepsLeft = b - 1
	gw = Fn5826(m, bt, aM, bq, bs)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bM
	}
	cJ = gw
	goto bK
bL:
	cK = cJ
	goto n
ad:
	cL = 127
	cM = int32(uint32(aP)>>22) & cL
	aQ = cM
	aj = base.B2i32(cM != cL)
	R = aP & 532676608
	goto ae
af:
	cN = gL
	goto ag
ah:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 6) != 0 {
		goto bN
	}
	cO = aQ
bO:
	ak = cO
	goto ai
bN:
	m.StepsLeft = b - 1
	gN = Fn1843(m, i)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = aO
		k = aQ
		l = i
		n = c
		o = aj
		p = R
		q = u
		r = v
		s = 6
		goto a
	}
	cO = gN
	goto bO
aj:
	cP = 0
	if ak < cP {
		bv = cP
		goto o
	}
	cQ = ak & 16777215
	gQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if gQ <= cQ {
		bv = 0
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cQ<<4)+uint32(_consts[12])))
	bv = gR
o:
	aR = base.B2i32(12582911 < uint32(R))
	F = aO + c
	G = bv
	goto ak
al:
	S = F - 1
	cR = i
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = base.B2i32(uint32(S) < uint32(c))
	if uint32(S) < uint32(c) {
		an = gT
		ao = S
		ap = cR
		C = c
		goto c
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aS = S - 1
	if gU == 47 {
		S = aS
		cR = aS
		goto bP
	}
	cS = aS
	T = aS
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = base.B2i32(uint32(T) < uint32(c))
	if uint32(T) < uint32(c) {
		an = gV
		ao = cS
		ap = T
		C = c
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	al = T - 1
	if cT != 47 {
		cS = cT
		T = al
		goto bQ
	}
	bw = al + 1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = base.B2i32(uint32(c) < uint32(bw))
	if bx == 0 {
		goto bS
	}
	by = bw - 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gW = base.B2i32(cU == 47)
	if cU == 47 {
		bw = by
		goto bR
	}
	bJ = gW
	aY = by + 1
	bK = al
	goto f
bS:
	if c != 0 {
		bJ = bx
		aY = c
		bK = al
		goto f
	}
	an = bx
	ao = c
	ap = al
	C = c
	goto c
am:
	aT = 0
	gY = m.G1
	if gY == 2 {
		goto bT
	}
	bz = c
	I = F
	bA = G
	cV = aT
	cW = aT
	cX = aT
	bB = 1
bU:
	ha = m.G1
	if ha == 2 {
		goto bV
	}
	cY = aT
bW:
	hh = m.G1
	if hh == 0 {
		goto bX
	}
	bC = cV
	bD = cW
bY:
	hi = m.G1
	if hi == 0 {
		goto bZ
	}
	cZ = bD
b0:
	B = bz
	c0 = bC
	aU = cZ
	c1 = cX
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj == 0 {
		goto b2
	}
	bE = c0
b3:
	hl = m.G1
	if hl == 0 {
		goto b4
	}
	bF = bE
	aW = c1
b5:
	hn = m.G1
	if aW != 0 {
		goto b6
	}
	c4 = 1
b7:
	bG = 0
	ho = m.G1
	if base.B2i32(ho == bG)|base.B2i32(cY == bG) != 0 {
		goto b8
	}
	c5 = bG
b9:
	if c5 != 0 {
		goto ca
	}
	c6 = bF
cb:
	hr = m.G1
	if hr != 0 {
		goto cc
	}
	c7 = c6 + B
cd:
	bH = aU
	c8 = aW
	aX = c7
ce:
	hs = m.G1
	if hs == 0 {
		goto cf
	}
cg:
	bI = bH
p:
	hu = m.G1
	if hu == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		j = aR
		k = ak
		l = i
		n = c
		o = aj
		p = R
		q = F
		r = G
		s = 7
		goto a
	}
	am = c9
	goto an
bT:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 28
	g2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bz = g3
	I = g9
	bA = g5
	cV = g6
	cW = g7
	cX = g8
	bB = g4
	goto bU
ci:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(J))) = B
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = aW
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 28
	c9 = 0
	goto q
bV:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cY = hg
	goto bW
bX:
	bC = base.B2i32(uint32(I) <= uint32(bz))
	bD = 0
	goto bY
bZ:
	if bC != 0 {
		bI = bD
		goto p
	}
	cZ = 0
	goto b0
b2:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bE = base.B2i32(hk != 47)
	goto b3
b4:
	if bE != 0 {
		bF = 1
		aW = base.B2i32(bB == 0)
		goto b5
	}
	aV = B + 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(aV) {
		bI = aU
		goto p
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c3 = aV + 1
	hm = base.B2i32(c2 == 47)
	if c2 == 47 {
		aV = c3
		goto cj
	}
	bH = B
	c8 = hm
	aX = c3 - 1
	goto ce
b6:
	c4 = hn
	goto b7
b8:
	c5 = c4
	goto b9
ca:
	m.StepsLeft = b - 1
	hp = Fn1883(m, B, I, bA)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto ci
	}
	c6 = hp
	goto cb
cc:
	c7 = B
	goto cd
cf:
	ht = base.B2i32(uint32(aX) < uint32(I))
	if uint32(aX) < uint32(I) {
		B = aX
		c0 = ht
		aU = bH
		c1 = c8
		goto b1
	}
	goto cg
ch:
	c9 = bI
	goto q
ao:
	da = base.B2i32(am == 0)
	if am == 0 {
		an = da
		ao = am
		ap = i
		C = c
		goto c
	}
	db = da
	goto ap
aq:
	dc = aY
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = dc + 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	hH = base.B2i32(dd == 47)
	if dd == 47 {
		dc = bL
		goto ck
	}
	de = hH
	df = bL
	goto ar
as:
	dg = C - 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = dg + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hJ = base.B2i32(bN == 46)
	if bN == 46 {
		dg = bM
		goto cl
	}
	dh = hJ
	di = bM
	dj = bN
	dk = 0
	aZ = base.B2i32(uint32(R) < 12582912)
	goto at
av:
	a0 = bO & 255
	switch a0 - 46 {
	case 0:
		dm = g
		goto cm
	case 1:
		bQ = g
		bR = a0
		goto g
	default:
	}
	if a0 == 0 {
		bQ = g
		bR = a0
		goto g
	}
	dm = x
cm:
	aq = dm
	a1 = 1
	goto aw
ax:
	dn = hL
	goto ay
az:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 8) != 0 {
		goto cn
	}
	do = a1
co:
	bP = do
	goto aA
cn:
	m.StepsLeft = b - 1
	hN = Fn1883(m, g, F, G)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		j = aq
		k = g
		l = a1
		n = C
		o = x
		p = aZ
		q = F
		r = G
		s = 8
		goto a
	}
	do = hN
	goto co
aB:
	dp = g + bP
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	dl = aq
	g = dp
	bO = hQ
	x = aq
	goto au
aC:
	bS = 0
	if x == bS {
		a2 = bS
		goto e
	}
	if C == x {
		a2 = bS
		goto e
	}
	dq = 1
	if g == x+dq {
		a2 = dq
		goto e
	}
	a2 = g - x
e:
	bT = a2
	goto aD
aE:
	dr = 0
	hT = m.G1
	if hT == 2 {
		goto cp
	}
	a4 = x
	bU = bT
	bV = G
	ds = dr
cq:
	h2 = m.G1
	if h2 == 2 {
		goto cr
	}
	dt = dr
cs:
	h9 = m.G1
	if h9 == 0 {
		goto ct
	}
	bW = ds
cu:
	ib = m.G1
	du = 0
	if base.B2i32(ib == du)|base.B2i32(dt == du) != 0 {
		goto cv
	}
	dv = a4
cw:
	ie = m.G1
	if ie == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ip = m.G1
	if ip == 1 {
		j = bQ
		k = g
		l = bT
		n = C
		o = x
		p = aZ
		q = F
		r = G
		s = 9
		goto a
	}
	dx = dw
	goto aF
cp:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(a3)))
	hZ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = hY
	bU = hZ
	bV = h0
	ds = h1
	goto cq
cy:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bW
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	dw = 0
	goto r
cr:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dt = h8
	goto cs
ct:
	ia = *(*int32)(unsafe.Add(a, _consts[13]))
	bW = ia
	goto cu
cv:
	m.StepsLeft = b - 1
	ic = Fn5801(m, bW, a4, bU, bV)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cy
	}
	dv = ic
	goto cw
cx:
	dw = dv
	goto r
aG:
	m.G0 = w + 16
	m.StepsLeft = b
	return dy
}
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, L, q, d, aj, ak, bM, aR, bN, bO, C, dB, dC, dD, dE, dF int32
	var dG, dH, e, dI, dJ, aS, dK, D, al, o, dL, bP, bQ, bR, am, dM int32
	var dN, dO, dP, dQ, aT, dR, dS, dT, aU, bS, aV, dU, dV, dW, dX, dY int32
	var dZ, d0, aW, d1, d2, bT, v, bU, d3, bV, aX, aY, d4, aZ, d5, bW int32
	var d6, d7, a0, d8, bX, d9, bY, ea, eb, bZ, b0, ec, ed, ee, ef, eg int32
	var eh, a1, ei, ej, ek, b1, el, E, em, an, en, b2, b3, ao, eo, N int32
	var ep, eq, er, es, et, w, eu, ev, ew, ex, ey, ez, eA, a2, O, a3 int32
	var b4, b5, ap, aq, eB, eC, eD, eE, eF, eG, eH, ar, eI, eJ, b6, as int32
	var at, eK, eL, au, eM, b7, b8, eN, eO, P, eP, b9, av, eQ, ca, eR int32
	var cb, eS, F, eT, cc, eU, cd, a4, a5, eV, eW, eX, a6, eY, a7, a8 int32
	var a9, ba, bb, eZ, e0, e1, e2, e3, e4, x, e5, e6, e7, ce, cf, e8 int32
	var cg, ch, c, aw, e9, bc, ci, Q, ax, fa, cj, fb, fc, fd, bd, fe int32
	var ck, ff, cl, r, cm, be, y, fg, cn, bf, s, fh, co, fi, fj, R int32
	var fk, cp, fl, fm, fn, bg, fo, ay, fp, bh, fq, fr, fs, ft, fu, S int32
	var fv, fw, fx, fy, fz, az, bi, bj, bk, bl, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cq, cr, fI, fJ, cs, fK, fL, fM, fN, fO, fP, fQ, T, fR int32
	var fS, fT, ct, fU, bm, fV, aA, fW, bn, fX, fY, fZ, f0, f1, cu, f2 int32
	var f3, aB, cv, f4, f5, f6, f7, f8, f9, ga, cw, gb, cx, z, cy, gc int32
	var gd, ge, cz, gf, gg, bo, gh, cA, gi, gj, gk, gl, gm, gn, gp, cB int32
	var gq, gr, gs, cC, gt, cD, gu, gv, cE, bp, aC, gw, aD, gx, gy, gz int32
	var gA, gB, aE, gC, gD, gE, gF, f, cF, cG, U, gG, gH, gI, gJ, gK int32
	var gL, gM, G, gN, gO, cH, cI, aF, bq, gP, cJ, br, gQ, cK, gR, gS int32
	var t, gT, aG, gU, aH, cL, cM, V, bs, gV, gW, cN, gX, W, gY, gZ int32
	var g0, aI, aJ, g1, g2, g3, cO, A, H, I, J, g4, g5, g6, aK, g7 int32
	var g8, g9, cP, ha, X, Y, Z, aa, ab, hb, hc, hd, he, hf, hg, aL int32
	var hh, hi, hj, cQ, hk, ac, hl, hm, cR, bt, hn, ho, hp, ad, hq, cS int32
	var aM, cT, hr, hs, cU, ae, cV, bu, cW, bv, ht, bw, hu, hv, hw, bx int32
	var hx, cX, aN, cY, K, cZ, hy, hz, hA, af, ag, hB, hC, hD, hE, hF int32
	var hG, c0, hH, hI, by, bz, hJ, hK, hL, hM, hN, hO, hP, hQ, c1, hR int32
	var hS, hT, hU, hV, hW, hX, c2, hY, hZ, h0, h1, h2, c3, bA, c4, c5 int32
	var c6, bB, c7, bC, aO, h3, bD, h4, h5, h6, h7, h8, bE, h9, c8, c9 int32
	var da, ia, aP, ah, ai, ib, db, ic, id, ie, ig, ih, ii, ij, ik, bF int32
	var il, im, in, aQ, bG, bH, io, ip, iq, ir, is, it, iu, bI, iv, dc int32
	var iw, ix, bJ, iy, dd, iz, iA, de, df, iB, iC, iD, iE, iF, iG, bK int32
	var iH, iI, iJ, iK, iL, iM, iN, bL, iO, dg, dh, di, iP, dj, g, h int32
	var i, j, k, l, n, iQ, iR, iS, iT, iU, iV, u, iW, iX, iY int32
	var dk, dl int64
	B = 0
	dm = m.G1
	if dm == 2 {
		goto r
	}
	L = l0
	q = l1
	d = l2
	aj = l3
	ak = l4
	bM = B
	aR = B
	bN = B
	bO = B
	C = B
s:
	dB = m.G1
	if dB == 2 {
		goto t
	}
	e = B
u:
	dI = m.G1
	if dI == 0 {
		goto v
	}
	D = bM
	al = bN
	o = bO
w:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(e == bP) != 0 {
		goto x
	}
	E = aR
y:
	em = m.G1
	if em != 0 {
		goto z
	}
	an = base.B2i32(1023 < E)
A:
	en = m.G1
	if en == 0 {
		goto B
	}
	ao = D
C:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	cg = E
E:
	ch = ao
	c = cg
	aw = an
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	Q = L
	ax = ch
H:
	fa = m.G1
	if Q != 0 {
		goto I
	}
	cj = 1
J:
	if cj != 0 {
		goto K
	}
	ck = C
L:
	ff = m.G1
	if ff == 0 {
		goto M
	}
	cl = ax
	r = ck
N:
	cm = Q
	be = cl
	y = aw
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto P
	}
	bf = cm
	s = be
Q:
	fh = m.G1
	if fh == 0 {
		goto R
	}
	R = bf
S:
	fk = m.G1
	if R != 0 {
		goto T
	}
	cp = 1
U:
	if cp != 0 {
		goto V
	}
	ay = R
W:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	bm = ay
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	aA = bm
aa:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	cD = aA
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	cE = s
ae:
	bp = cD
	aC = cE
af:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	ac = aC
ah:
	hl = m.G1
	if hl == 0 {
		goto ai
	}
	bt = bp
aj:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	ad = ac
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	bu = bt
	cW = ad
	bv = y
an:
	ht = m.G1
	if ht != 0 {
		goto ao
	}
	bw = c + 28
ap:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	bx = r
ar:
	hx = m.G1
	if hx != 0 {
		goto as
	}
	cX = q
at:
	aN = cX
	cY = d
	K = bw
	cZ = bv
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto av
	}
	af = cY
	ag = cZ
aw:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	h2 = m.G1
	if h2 == 0 {
		goto az
	}
	c4 = aN
	c5 = K
aA:
	c6 = c4
	bB = af
	c7 = c5
	bC = ag
	aO = bx
aB:
	h3 = m.G1
	if h3 != 0 {
		goto aC
	}
	bD = base.B2i32(0 <= aO)
aD:
	h4 = m.G1
	if h4 == 0 {
		goto aE
	}
	aP = bD
	ah = c7
	ai = c
aF:
	ib = m.G1
	if aP != 0 {
		goto aG
	}
	db = 1
aH:
	if db != 0 {
		goto aI
	}
aJ:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	iL = m.G1
	if iL == 0 {
		goto aM
	}
aN:
	iM = m.G1
	if iM == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 40
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	du = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = dr
	q = dA
	d = ds
	aj = dt
	ak = du
	bM = dv
	aR = dw
	bN = dx
	bO = dy
	C = dz
	goto s
a:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = n
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = l
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 40
	m.StepsLeft = b
	return 0
t:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	e = dH
	goto u
v:
	dJ = m.G0
	aS = dJ - 16
	m.G0 = aS
	dK = *(*int32)(unsafe.Add(a, _consts[20]))
	D = aS
	al = dK
	o = aS
	goto w
x:
	bQ = 12
	bR = 20
	am = 0
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	aU = al
	bS = am
	aV = am
aQ:
	dU = m.G1
	if dU == 2 {
		goto aR
	}
	aW = am
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	v = bS
	bU = am
	dl = 0
aU:
	d3 = m.G1
	if d3 == 0 {
		goto aV
	}
	aZ = aV
aW:
	d5 = m.G1
	bW = 0
	if base.B2i32(d5 == bW)|base.B2i32(aW == bW) != 0 {
		goto aX
	}
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	a0 = aZ
a0:
	d8 = m.G1
	if d8 == 0 {
		goto a1
	}
	bX = a0
a2:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aW == 1) != 0 {
		goto a3
	}
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	el = m.G1
	if el == 1 {
		g = L
		h = d
		i = D
		j = aR
		k = al
		l = C
		n = 0
		goto a
	}
	E = b1
	goto y
aP:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	dS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = dR
	bS = dS
	aV = dT
	goto aQ
f:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = b0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aU
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bZ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	b1 = 0
	goto e
aR:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aW = d0
	goto aS
aT:
	d2 = m.G0
	bT = d2 - 16
	m.G0 = bT
	dk = base.I64_extend_i32_u(q) * base.I64_extend_i32_u(bQ)
	v = bT
	bU = base.I32_wrap_i64(int64(uint64(dk) >> 32))
	dl = dk
	goto aU
aV:
	if bU == 0 {
		goto a6
	}
	aY = aV
a7:
	m.StepsLeft = b - 1
	d4 = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		bX = aY
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	aZ = aY
	goto aW
a6:
	bV = base.I32_wrap_i64(dl)
	aX = bV + bR
	if uint32(bV) <= uint32(aX) {
		a0 = aX
		goto a0
	}
	aY = aX
	goto a7
aX:
	m.StepsLeft = b - 1
	Fn2727(m, aU, 16783195, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bZ = aZ
		b0 = 0
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = v + 16
	b1 = a0
	goto e
a3:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	bY = 1
	ea = m.G1
	if ea == bY {
		bZ = bX
		b0 = bY
		goto f
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	an = al
	goto A
B:
	if an != 0 {
		ao = o + 8
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	b2 = (E + 15) & -16
	b3 = D - b2
	m.G0 = b3
	ch = D
	c = b3
	aw = b2
	goto F
D:
	N = 0
	ep = m.G1
	if ep == 2 {
		goto a8
	}
	a2 = ao
	O = E
	a3 = 1
	b4 = N
	b5 = N
	ap = N
	aq = N
a9:
	eB = m.G1
	if eB == 2 {
		goto ba
	}
	ar = N
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	as = b4
	at = b5
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	au = a2
bf:
	eM = m.G1
	b7 = 0
	if base.B2i32(eM == b7)|base.B2i32(ar == b7) != 0 {
		goto bg
	}
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
	P = au
bj:
	eP = m.G1
	if eP == 0 {
		goto bk
	}
	av = as
bl:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
	F = av
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	a4 = ap
	a5 = aq
bp:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ar == 2) != 0 {
		goto bq
	}
	a6 = P
br:
	eY = m.G1
	if eY == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = 1
	e8 = m.G1
	if e8 == cf {
		g = L
		h = d
		i = ao
		j = E
		k = an
		l = C
		n = cf
		goto a
	}
	cg = ce
	goto E
a8:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 28
	et = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = eu
	O = eA
	a3 = ev
	b4 = ew
	b5 = ex
	ap = ey
	aq = ez
	goto a9
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bb
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ba
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 28
	ce = 0
	goto g
ba:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	ar = eH
	goto bb
bc:
	eJ = m.G0
	b6 = eJ - 16
	m.G0 = b6
	as = base.B2i32(0 <= O)
	at = b6
	goto bd
be:
	if as != 0 {
		P = a2
		goto bj
	}
	eL = *(*int32)(unsafe.Add(a, _consts[20]))
	au = eL
	goto bf
bg:
	b8 = 0
	m.StepsLeft = b - 1
	Fn2269(m, au, 16934528, b8)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		a7 = au
		a8 = as
		a9 = ap
		ba = aq
		bb = b8
		goto d
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = b9
	av = b9
	goto bl
bm:
	ca = 0
	m.StepsLeft = b - 1
	eR = Fn2735(m, av, ca, 32794, 1610612736, ca, 16)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eS = m.G1
	if eS == cb {
		a7 = P
		a8 = av
		a9 = ap
		ba = aq
		bb = cb
		goto d
	}
	F = eR
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2745(m)
	a = m.M
	b = m.StepsLeft
	cc = F + 12
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(eU)
	cd = F + 4
	*(*int64)(unsafe.Add(a, uint32(cd))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	a4 = cc
	a5 = cd
	goto bp
bq:
	m.StepsLeft = b - 1
	eW = Fn2867(m, O)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		a7 = P
		a8 = F
		a9 = a4
		ba = a5
		bb = 2
		goto d
	}
	a6 = eW
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = O
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a3)
	m.G0 = at + 16
	ce = a6
	goto g
G:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bc
	ci = c + 12
	*(*int32)(unsafe.Add(a, uint32(ci))) = L
	Q = base.B2i32(bc < q)
	ax = ci
	goto H
I:
	cj = fa
	goto J
K:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 2) != 0 {
		goto bt
	}
	bd = C
bu:
	fe = m.G1
	if fe == 0 {
		c6 = Q
		bB = d
		c7 = ax
		bC = aw
		aO = bd
		goto aB
	}
	ck = bd
	goto L
bt:
	m.StepsLeft = b - 1
	fc = Fn6365(m, 1771, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = Q
		h = d
		i = ax
		j = c
		k = aw
		l = C
		n = 2
		goto a
	}
	bd = fc
	goto bu
M:
	cl = 0
	r = c + 20
	goto N
P:
	cn = *(*int32)(unsafe.Add(a, uint32(d+be<<2)))
	bf = base.B2i32(cn == 0)
	s = cn
	goto Q
R:
	if bf != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	fi = base.B2i32(co&31 == 5)
	if co&31 == 5 {
		bp = fi
		aC = s
		goto af
	}
h:
	fj = *(*int32)(unsafe.Add(a, _consts[58]))
	R = fj
	goto S
T:
	cp = fk
	goto U
V:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 3) != 0 {
		goto bv
	}
	bg = R
bw:
	fo = m.G1
	if fo == 0 {
		goto bx
	}
by:
	ay = bg
	goto W
bv:
	m.StepsLeft = b - 1
	fm = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = R
		h = d
		i = s
		j = c
		k = y
		l = r
		n = 3
		goto a
	}
	bg = fm
	goto bw
bx:
	*(*int32)(unsafe.Add(a, _consts[58])) = bg
	goto by
X:
	bh = 0
	fq = m.G1
	if fq == 2 {
		goto bz
	}
	az = s
	bi = ay
	bj = bh
	bk = bh
	bl = s
bA:
	fA = m.G1
	fB = m.G1
	if fB == 2 {
		goto bB
	}
	cq = bh
bC:
	if base.B2i32(fA == 0)|base.B2i32(cq == 0) != 0 {
		goto bD
	}
	cs = az
bE:
	fK = m.G1
	if fK == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fU = m.G1
	if fU == 1 {
		g = ay
		h = d
		i = s
		j = c
		k = y
		l = r
		n = 4
		goto a
	}
	bm = ct
	goto Y
bz:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	fw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	az = fv
	bi = fw
	bj = fx
	bk = fy
	bl = fz
	goto bA
bG:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cr
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bl
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 20
	ct = 0
	goto i
bB:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cq = fH
	goto bC
bD:
	cr = 0
	m.StepsLeft = b - 1
	fI = Fn6911(m, az, bi, bj, bk, bl, cr)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bG
	}
	cs = fI
	goto bE
bF:
	ct = cs
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bm
	aA = o + 12
	goto aa
ab:
	bn = 0
	fX = m.G1
	if fX == 2 {
		goto bH
	}
	aB = aA
	cv = bn
bI:
	f4 = m.G1
	if f4 == 2 {
		goto bJ
	}
	cw = bn
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
	z = cv
	cy = bn
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
bO:
	ge = m.G1
	cz = 0
	if base.B2i32(ge == cz)|base.B2i32(cw == cz) != 0 {
		goto bP
	}
	bo = z
bQ:
	gh = m.G1
	if gh == 0 {
		goto bR
	}
bS:
	cA = bo
bT:
	gi = m.G1
	if gi == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		g = aA
		h = d
		i = s
		j = c
		k = y
		l = r
		n = 5
		goto a
	}
	cD = cC
	goto ac
bH:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aB = f2
	cv = f3
	goto bI
bV:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aB
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = z
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cC = 0
	goto j
bJ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cw = ga
	goto bK
bL:
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = cx
	cy = base.B2i32(cx == 0)
	goto bM
bN:
	if cy != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(z)))
	if gd&31 == 5 {
		cA = z
		goto bT
	}
k:
	goto bO
bP:
	m.StepsLeft = b - 1
	gf = Fn4368(m, z, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bV
	}
	bo = gf
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	goto bS
bU:
	cC = cA
	goto j
ad:
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = gv
	goto ae
ag:
	aD = 0
	gx = m.G1
	if gx == 2 {
		goto bW
	}
	f = aC
	cF = aD
	cG = aD
	U = aD
bX:
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	G = aD
bZ:
	gN = m.G1
	if gN == 0 {
		goto b0
	}
	aF = cF
	bq = cG
b1:
	gP = m.G1
	if aF != 0 {
		goto b2
	}
	cJ = 1
b3:
	br = 0
	gQ = m.G1
	if base.B2i32(gQ == br)|base.B2i32(G == br) != 0 {
		goto b4
	}
	cK = br
b5:
	if cK != 0 {
		goto b6
	}
	t = bq
b7:
	gT = m.G1
	if gT != 0 {
		goto b8
	}
	aG = base.B2i32(t&-3 == 0)
b9:
	gU = m.G1
	if gU == 0 {
		goto ca
	}
	V = aG
	bs = U
cb:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(G == 1) != 0 {
		goto cc
	}
	W = bs
cd:
	gY = m.G1
	if gY == 0 {
		goto ce
	}
	aI = V
	aJ = t
cf:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(G == 2) != 0 {
		goto cg
	}
	cO = f
ch:
	A = cO
	H = aI
	I = aJ
	J = W
c:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(G == 3) != 0 {
		goto ci
	}
	aK = A
cj:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(G == 4) != 0 {
		goto ck
	}
	cP = aK
cl:
	ha = m.G1
	if ha == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hk = m.G1
	if hk == 1 {
		g = bp
		h = d
		i = aC
		j = c
		k = y
		l = r
		n = 6
		goto a
	}
	ac = cQ
	goto ah
bW:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 16
	gB = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	gD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	f = gC
	cF = gD
	cG = gF
	U = gE
	goto bX
b:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = ab
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aa
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cQ = 0
	goto l
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	G = gM
	goto bZ
b0:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = 127
	cI = int32(uint32(gO)>>22) & cH
	aF = base.B2i32(cI != cH)
	bq = cI
	goto b1
b2:
	cJ = gP
	goto b3
b4:
	cK = cJ
	goto b5
b6:
	m.StepsLeft = b - 1
	gR = Fn1843(m, f)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		X = f
		Y = aF
		Z = bq
		aa = U
		ab = 0
		goto b
	}
	t = gR
	goto b7
b8:
	aG = aF
	goto b9
ca:
	if aG != 0 {
		A = f
		H = aG
		I = t
		J = U
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	if aH == t {
		A = f
		H = aH
		I = t
		J = U
		goto c
	}
	m.StepsLeft = b - 1
	cL = Fn1896(m)
	a = m.M
	b = m.StepsLeft
	cM = base.B2i32(cL == 0)
	if cL == 0 {
		A = f
		H = aH
		I = t
		J = cM
		goto c
	}
	V = aH
	bs = cM
	goto cb
cc:
	m.StepsLeft = b - 1
	gW = Fn5816(m, f)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gX = m.G1
	if gX == cN {
		X = f
		Y = V
		Z = t
		aa = bs
		ab = cN
		goto b
	}
	W = gW
	goto cd
ce:
	if W != 0 {
		A = f
		H = V
		I = t
		J = W
		goto c
	}
	m.StepsLeft = b - 1
	gZ = Fn1850(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g0 = Fn1850(m, V)
	a = m.M
	b = m.StepsLeft
	aI = g0
	aJ = gZ
	goto cf
cg:
	m.StepsLeft = b - 1
	g2 = Fn5840(m, f, aJ, aI)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		X = f
		Y = aI
		Z = aJ
		aa = W
		ab = 2
		goto b
	}
	cO = g2
	goto ch
ci:
	m.StepsLeft = b - 1
	g5 = Fn2560(m, A)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		X = A
		Y = H
		Z = I
		aa = J
		ab = 3
		goto b
	}
	aK = g5
	goto cj
ck:
	m.StepsLeft = b - 1
	g8 = Fn5846(m, aK)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		X = aK
		Y = H
		Z = I
		aa = J
		ab = 4
		goto b
	}
	cP = g8
	goto cl
cm:
	cQ = cP
	goto l
ai:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = r + hm*12 + 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = ac
	bt = cR
	goto aj
ak:
	m.StepsLeft = b - 1
	ho = Fn5850(m, ac)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		g = bt
		h = d
		i = ac
		j = c
		k = y
		l = r
		n = 7
		goto a
	}
	ad = ho
	goto al
am:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = r + cS*12
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = ad
	cT = ad + 16
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hr&32 != 0 {
		goto cn
	}
	cU = cT
co:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cU
	ae = cS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	cV = base.B2i32(ae < q)
	if ae < q {
		cm = cV
		be = ae
		y = aM
		goto O
	}
	bu = cV
	cW = ae
	bv = aM
	goto an
cn:
	hs = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = hs
	goto co
ao:
	bw = cW
	goto ap
aq:
	m.StepsLeft = b - 1
	hv = Fn6365(m, 1771, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = bu
		h = d
		i = bw
		j = c
		k = bv
		l = r
		n = 8
		goto a
	}
	bx = hv
	goto ar
as:
	cX = bu
	goto at
av:
	hz = *(*int32)(unsafe.Add(a, uint32(K-4)))
	hA = *(*int32)(unsafe.Add(a, uint32(K)))
	af = hA
	ag = hz
	goto aw
ax:
	hC = m.G1
	if hC == 2 {
		goto cp
	}
	by = ag
	bz = af
cq:
	hJ = m.G1
	hK = m.G1
	if hK == 2 {
		goto cr
	}
	c1 = 0
cs:
	if base.B2i32(hJ == 0)|base.B2i32(c1 == 0) != 0 {
		goto ct
	}
m:
	h1 = m.G1
	if h1 == 1 {
		g = aN
		h = af
		i = K
		j = c
		k = ag
		l = bx
		n = 9
		goto a
	}
	goto ay
cp:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 8
	hG = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(c0)))
	hI = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	by = hH
	bz = hI
	goto cq
cu:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = by
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = bz
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	goto m
cr:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	c1 = hQ
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5852(m, by, bz)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cu
	}
	goto m
az:
	c3 = K + 12
	bA = aN - 1
	if bA != 0 {
		aN = bA
		cY = af
		K = c3
		cZ = ag
		goto au
	}
	c4 = bA
	c5 = c3
	goto aA
aC:
	bD = c6
	goto aD
aE:
	if bD != 0 {
		goto aN
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	h7 = *(*int32)(unsafe.Add(a, uint32(c+h6*12+24)))
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h8 != 0 {
		goto cv
	}
cw:
	aP = base.B2i32(ak == 0)
	ah = h5
	ai = h7
	goto aF
cv:
	bE = o + 8
	h9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h9 == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = c9
	if c8 == c9 {
		goto n
	}
	da = c8 + 4
	ia = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(da))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, ia)
	a = m.M
	b = m.StepsLeft
n:
	goto cw
aG:
	db = ib
	goto aH
aI:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 10) != 0 {
		goto cx
	}
cy:
	goto aJ
cx:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = aP
		h = bB
		i = ah
		j = ai
		k = bC
		l = aO
		n = 10
		goto a
	}
	goto cy
aK:
	ig = m.G1
	if ig == 2 {
		goto cz
	}
	aQ = 16803372
	bG = ah
	bH = ai
cA:
	io = m.G1
	if io == 2 {
		goto cB
	}
	bI = 0
cC:
	iv = m.G1
	dc = 0
	if base.B2i32(iv == dc)|base.B2i32(bI == dc) != 0 {
		goto cD
	}
	bJ = aQ
cE:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bI == 1) != 0 {
		goto cF
	}
cG:
	iA = m.G1
	if iA == 0 {
		goto cH
	}
cI:
	iK = m.G1
	if iK == 1 {
		g = aP
		h = bB
		i = ah
		j = ai
		k = bC
		l = aO
		n = 11
		goto a
	}
	goto aL
cz:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(bF)))
	im = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	in = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	aQ = il
	bG = im
	bH = in
	goto cA
o:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = df
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = de
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bH
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 12
	goto cI
cB:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bI = iu
	goto cC
cD:
	m.StepsLeft = b - 1
	iw = Fn2375(m, aQ, bG, bH)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		de = aQ
		df = 0
		goto o
	}
	bJ = iw
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2398(m, bJ)
	a = m.M
	b = m.StepsLeft
	dd = 1
	iz = m.G1
	if iz == dd {
		de = bJ
		df = dd
		goto o
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iN != 0 {
		goto cJ
	}
p:
	m.G0 = o + 16
	dj = 1
	m.StepsLeft = b
	return q<<(uint(dj)%32) | dj
cJ:
	bL = o + 8
	iO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if iO == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	if dg == dh {
		goto q
	}
	di = dg + 4
	iP = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(di))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, iP)
	a = m.M
	b = m.StepsLeft
q:
	goto p
	goto p
}
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c2, c3, c4, c5, c6, z, c7, c8, c9, da, db, dc, v, A, c int32
	var bG, bH, bI, dd, de, df, dg, dh, di, dj, f, dk, dl, bJ, Y, Z int32
	var r, dm, dn, aF, aG, bK, bL, H, aa, d, aH, do, dp, bM, dq, dr int32
	var ds, dt, du, dv, dw, ab, dx, dy, dz, dA, dB, dC, dD, dE, bN, bO int32
	var dF, dG, bP, dH, dI, dJ, dK, dL, dM, bQ, dN, dO, dP, dQ, dR, bR int32
	var dS, bS, q, dT, aI, dU, aJ, aK, aL, aM, dV, bT, dW, dX, dY, dZ int32
	var d0, d1, d2, u, d3, d4, d5, d6, d7, d8, d9, bU, ea, bV, eb, ec int32
	var ed, bW, ee, ef, bX, bY, eg, eh, ei, ej, ek, el, bZ, em, en, eo int32
	var ep, eq, b0, b1, er, g, es, et, I, b2, eu, ev, ew, aN, ex, aO int32
	var ey, ez, eA, b3, B, J, eB, b4, eC, eD, eE, b5, eF, b6, eG, eH int32
	var aP, b7, b8, b9, ac, aQ, eI, ad, eJ, eK, eL, eM, eN, ae, eO, eP int32
	var eQ, eR, w, ca, cb, cc, eS, eT, eU, eV, eW, eX, eY, af, eZ, aR int32
	var ag, K, aS, e0, cd, ce, aT, ah, e1, cf, aU, e2, cg, e3, e4, aV int32
	var e5, e6, ch, e7, ci, cj, ck, ai, e8, e9, L, fa, fb, cl, fc, aW int32
	var fd, aX, fe, ff, aY, aZ, a0, a1, fg, fh, fi, fj, fk, fl, aj, fm int32
	var fn, fo, fp, fq, cm, fr, fs, a2, cn, ft, co, cp, e, x, h, fu int32
	var a3, N, fv, cq, fw, fx, fy, C, ak, a4, y, al, fz, cr, fA, O int32
	var fB, fC, fD, a5, fE, cs, a6, fF, am, fG, a7, fH, fI, fJ, fK, fL int32
	var an, fM, fN, fO, fP, i, a8, a9, ct, fQ, fR, fS, fT, fU, fV, fW int32
	var P, fX, Q, fY, fZ, ao, ap, cu, cv, f0, cw, f1, f2, f3, cx, D int32
	var f4, f5, f6, cy, f7, ba, f8, E, R, f9, ga, gb, cz, cA, gc, gd int32
	var bb, ge, gf, gg, aq, ar, as, gh, gi, gj, gk, gl, gm, at, gn, gp int32
	var gq, cB, gr, cC, bc, au, gs, gt, gu, gv, gw, gx, bd, gy, gz, gA int32
	var s, t, be, gB, gC, gD, gE, gF, gG, gH, av, cD, gI, cE, gJ, gK int32
	var cF, bf, cG, gL, cH, gM, bg, cI, cJ, gN, aw, cK, cL, bh, bi, gO int32
	var cM, gP, gQ, bj, gR, cN, cO, ax, gS, gT, gU, ay, az, gV, cP, gW int32
	var gX, cQ, cR, cS, gY, gZ, bk, g0, g1, g2, bl, bm, bn, bo, g3, g4 int32
	var g5, g6, g7, g8, bp, g9, ha, hb, bq, hc, br, hd, S, aA, aB, aC int32
	var aD, he, cT, hf, hg, T, U, F, V, W, hh, hi, hj, cU, bs, bt int32
	var bu, bv, hk, hl, aE, hm, hn, ho, bw, bx, by, bz, bA, hp, bB, hq int32
	var hr, hs, ht, hu, cV, hv, hw, cW, cX, hx, hy, hz, hA, hB, hC, hD int32
	var cY, hE, hF, bC, cZ, bD, bE, hG, c0, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, c1, hP, hQ, hR, hS, hT, hU, bF, hV, hW, hX, j, k, l, n int32
	var o, p, hY, hZ, h0, h1, h2, h3, G, h4, h5, h6 int32
	X = 0
	c2 = m.G1
	if c2 == 2 {
		goto r
	}
	v = l0
	A = l1
	c = l2
	bG = X
	bH = X
	bI = X
s:
	dd = m.G1
	if dd == 2 {
		goto t
	}
	f = X
u:
	dk = m.G1
	if dk == 0 {
		goto v
	}
	Y = bG
	Z = bH
	r = bI
w:
	dm = m.G1
	if dm == 0 {
		goto x
	}
	H = v
	aa = A
	d = Y
	aH = Z
y:
	do = m.G1
	if do|aa == 0 {
		q = H >> 1
		goto z
	}
	dp = m.G1
	bM = 0
	if base.B2i32(dp == bM)|base.B2i32(f == bM) != 0 {
		goto A
	}
	bS = aa
B:
	q = bS
z:
	dT = m.G1
	if dT != 0 {
		goto C
	}
	aI = d & -3
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	aL = aI
	aM = aH
F:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	g = aL
H:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto I
	}
	I = base.B2i32(g != 2)
J:
	if I != 0 {
		goto K
	}
	b2 = 1
L:
	if b2 != 0 {
		goto M
	}
	aO = I
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	eA = m.G1
	if eA == 0 {
		goto Q
	}
	B = d
	J = aO
R:
	eB = m.G1
	if J != 0 {
		goto S
	}
	b4 = 1
T:
	if b4 != 0 {
		goto U
	}
	ac = B
	aQ = J
V:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	fq = m.G1
	if fq == 0 {
		goto Y
	}
	co = ac
	cp = aQ
Z:
	e = g
	x = co
	h = cp
b:
	fu = m.G1
	if fu == 0 {
		goto aa
	}
	N = x
ab:
	fv = m.G1
	if N != 0 {
		goto ac
	}
	cq = 1
ad:
	if cq != 0 {
		goto ae
	}
af:
	fy = m.G1
	if fy == 0 {
		goto ag
	}
	a4 = q
	y = c
	al = N
ah:
	fz = m.G1
	if fz == 0 {
		goto ai
	}
	O = a4
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	a5 = al
al:
	fE = m.G1
	if fE == 0 {
		bc = O
		au = a5
		goto am
	}
	cs = O
	a6 = a5
an:
	fF = m.G1
	if fF != 0 {
		goto ao
	}
	am = r + 20
ap:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	cC = a6
ar:
	bc = am
	au = cC
am:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
	br = e
at:
	hd = m.G1
	if hd == 0 {
		goto au
	}
	S = br
	aA = bc
	aB = y
	aC = au
	aD = h
k:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 10) != 0 {
		goto av
	}
aw:
	hg = m.G1
	if hg == 0 {
		goto ax
	}
	T = S
	U = aA
	F = aB
	V = aC
	W = aD
d:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 11) != 0 {
		goto ay
	}
az:
	hj = m.G1
	if hj == 0 {
		goto aA
	}
	cU = T
	bs = U
	bt = F
	bu = V
	bv = W
aB:
	hk = m.G1
	if hk == 0 {
		goto aC
	}
	aE = cU
aD:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 12) != 0 {
		goto aE
	}
aF:
	ho = m.G1
	if ho == 0 {
		goto aG
	}
	bw = aE
	bx = bs
	by = bt
	bz = bu
	bA = bv
aH:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 13) != 0 {
		goto aI
	}
aJ:
	hT = m.G1
	if hT == 0 {
		goto aK
	}
	bF = bw
aL:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aM
	}
aN:
	hX = m.G1
	if hX == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 24
	c6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	da = *(*int32)(unsafe.Add(a, uint32(z)+16))
	db = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = c7
	A = dc
	c = c8
	bG = c9
	bH = da
	bI = db
	goto s
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = p
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 24
	m.StepsLeft = b
	return 0
t:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	f = dj
	goto u
v:
	dl = m.G0
	bJ = dl - 32
	m.G0 = bJ
	Y = base.B2i32(v <= 0)
	Z = 1
	r = bJ
	goto w
x:
	if Y != 0 {
		S = v
		aA = A
		aB = c
		aC = Y
		aD = Z
		goto k
	}
	if v != 1 {
		goto aP
	}
	aF = 2
	aG = Z
aQ:
	bK = base.B2i32(aG == 0)
	if aG == 0 {
		S = v
		aA = A
		aB = c
		aC = aF
		aD = bK
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	H = bL
	aa = base.B2i32(bL&1 == 0)
	d = aF
	aH = bK
	goto y
aP:
	dn = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aF = dn
	aG = base.B2i32(v == 2)
	goto aQ
A:
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	ab = H
aS:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto aT
	}
	bN = 0
aU:
	if base.B2i32(dx == 0)|base.B2i32(bN == 0) != 0 {
		goto aV
	}
	bP = ab
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dS = m.G1
	if dS == 1 {
		j = H
		k = aa
		l = c
		n = d
		o = aH
		p = 0
		goto a
	}
	bS = bR
	goto B
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ab = dw
	goto aS
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bO
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bQ
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ab
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bQ
	bR = 0
	goto l
aT:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bN = dE
	goto aU
aV:
	bO = 0
	m.StepsLeft = b - 1
	dF = Fn4200(m, ab, bO)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aY
	}
	bP = dF
	goto aW
aX:
	bR = bP
	goto l
C:
	aI = H
	goto D
E:
	if aI == 0 {
		goto aZ
	}
	aJ = 1
	if d&aJ != 0 {
		goto a0
	}
	aK = 6
	if d == aK {
		e = aK
		x = d
		h = aJ
		goto b
	}
	aL = aK
	aM = aJ
	goto F
aZ:
	e = d
	x = d
	h = 0
	goto b
a0:
	e = d
	x = d
	h = d >> 1
	goto b
G:
	bT = 0
	dW = m.G1
	if dW == 2 {
		goto a1
	}
	u = d
a2:
	d3 = m.G1
	if d3 == 2 {
		goto a3
	}
	bU = bT
a4:
	ea = m.G1
	if ea != 0 {
		goto a5
	}
	bV = base.B2i32(u == 0)
a6:
	eb = m.G1
	if eb == 0 {
		goto a7
	}
a8:
	ed = m.G1
	bW = 0
	if base.B2i32(ed == bW)|base.B2i32(bU == bW) != 0 {
		goto a9
	}
	bX = u
ba:
	bY = bX
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b1 = 1
	er = m.G1
	if er == b1 {
		j = aL
		k = q
		l = c
		n = d
		o = aM
		p = b1
		goto a
	}
	g = b0
	goto H
a1:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	u = d2
	goto a2
bd:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bZ
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = u
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bZ
	b0 = 0
	goto m
a3:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bU = d9
	goto a4
a5:
	bV = bT
	goto a6
a7:
	if bV != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if ec&31 == 5 {
		bY = u
		goto bb
	}
n:
	goto a8
a9:
	m.StepsLeft = b - 1
	ee = Fn4370(m, u, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bd
	}
	bX = ee
	goto ba
bc:
	b0 = bY
	goto m
I:
	I = aM
	goto J
K:
	b2 = es
	goto L
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 2) != 0 {
		goto be
	}
	aN = I
bf:
	ex = m.G1
	if ex == 0 {
		goto bg
	}
	aO = aN
	goto N
be:
	m.StepsLeft = b - 1
	ev = Fn4175(m, d)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = g
		k = q
		l = c
		n = d
		o = I
		p = 2
		goto a
	}
	aN = ev
	goto bf
bg:
	e = d
	x = d
	h = aN
	goto b
O:
	m.StepsLeft = b - 1
	Fn5838(m, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = g
		k = q
		l = c
		n = d
		o = aO
		p = 3
		goto a
	}
	goto P
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = b3
	J = base.B2i32(256 < b3)
	goto R
S:
	b4 = eB
	goto T
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 4) != 0 {
		goto bh
	}
	b5 = J
bi:
	eF = m.G1
	if eF != 0 {
		goto bj
	}
	b6 = g + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eG&32 != 0 {
		goto bk
	}
	aP = b6
bl:
	b7 = 256 - B
	if b7 != 0 {
		goto bm
	}
bn:
	b8 = aP
	b9 = 257
bo:
	ac = b9
	aQ = b8
	goto V
bh:
	m.StepsLeft = b - 1
	eD = Fn5802(m, g, 257)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = g
		k = q
		l = c
		n = B
		o = J
		p = 4
		goto a
	}
	b5 = eD
	goto bi
bj:
	b8 = b5
	b9 = B
	goto bo
bk:
	eH = *(*int32)(unsafe.Add(a, uint32(b6)))
	aP = eH
	goto bl
bm:
	base.MemoryFill(m, B+aP, int32(0), b7)
	goto bn
W:
	ad = 0
	eJ = m.G1
	if eJ == 2 {
		goto bp
	}
	w = g
	ca = ad
	cb = ad
	cc = ad
bq:
	eS = m.G1
	if eS == 2 {
		goto br
	}
	af = ad
bs:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
	ag = ca
	K = cb
	aS = cc
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
	aT = ag
	ah = aS
bw:
	e1 = m.G1
	if ah != 0 {
		goto bx
	}
	cf = 1
by:
	aU = 0
	e2 = m.G1
	if base.B2i32(e2 == aU)|base.B2i32(af == aU) != 0 {
		goto bz
	}
	cg = aU
bA:
	if cg != 0 {
		goto bB
	}
	aV = aT
bC:
	e5 = m.G1
	if e5 == 0 {
		goto bD
	}
	ci = aV
	cj = ah
bE:
	ck = ci
	ai = cj
bF:
	e8 = m.G1
	if e8 == 0 {
		goto bG
	}
	L = ck
bH:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(af == 1) != 0 {
		goto bI
	}
	aW = K
bJ:
	fd = m.G1
	if fd != 0 {
		goto bK
	}
	aX = aW - L
bL:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(af == 2) != 0 {
		goto bM
	}
e:
	fp = m.G1
	if fp == 1 {
		j = g
		k = q
		l = c
		n = ac
		o = aQ
		p = 5
		goto a
	}
	goto X
bp:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(ae)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = eO
	ca = eR
	cb = eP
	cc = eQ
	goto bq
f:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = a1
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto e
br:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	af = eY
	goto bs
bt:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if aR&8192 != 0 {
		goto e
	}
	ag = aR
	K = base.B2i32(uint32(aR&532676608) < 12582912)
	aS = 1
	goto bu
bv:
	if K != 0 {
		ck = ag
		ai = aS
		goto bF
	}
	cd = 127
	ce = int32(uint32(ag)>>22) & cd
	aT = ce
	ah = base.B2i32(ce != cd)
	goto bw
bx:
	cf = e1
	goto by
bz:
	cg = cf
	goto bA
bB:
	m.StepsLeft = b - 1
	e3 = Fn1843(m, w)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aY = aT
		aZ = K
		a0 = ah
		a1 = 0
		goto f
	}
	aV = e3
	goto bC
bD:
	m.StepsLeft = b - 1
	e6 = Fn1850(m, aV)
	a = m.M
	b = m.StepsLeft
	ch = e6 + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = ch
	cj = e7
	goto bE
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	L = e9
	goto bH
bI:
	m.StepsLeft = b - 1
	fb = Fn5797(m, w)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fc = m.G1
	if fc == cl {
		aY = L
		aZ = K
		a0 = ai
		a1 = cl
		goto f
	}
	aW = fb
	goto bJ
bK:
	aX = aW
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5795(m, w, L, aX, ai)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		aY = L
		aZ = aX
		a0 = ai
		a1 = 2
		goto f
	}
	goto e
Y:
	cm = g + 16
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fr&32 != 0 {
		goto bN
	}
	a2 = cm
bO:
	cn = ac + a2 - 1
	ft = 17
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(ft)
	co = cn
	cp = a2
	goto Z
bN:
	fs = *(*int32)(unsafe.Add(a, uint32(cm)))
	a2 = fs
	goto bO
aa:
	if c == 0 {
		T = e
		U = q
		F = c
		V = x
		W = h
		goto d
	}
	if c&3 != 0 {
		T = e
		U = q
		F = c
		V = x
		W = h
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&2048 != 0 {
		T = e
		U = q
		F = c
		V = a3
		W = h
		goto d
	}
	N = base.B2i32(a3&16415 != 16389)
	goto ab
ac:
	cq = fv
	goto ad
ae:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 6) != 0 {
		goto bP
	}
bQ:
	goto af
bP:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		j = e
		k = q
		l = c
		n = N
		o = h
		p = 6
		goto a
	}
	goto bQ
ag:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if C == 0 {
		cU = e
		bs = q
		bt = C
		bu = N
		bv = h
		goto aB
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ak < 0 {
		bw = e
		bx = q
		by = C
		bz = ak
		bA = h
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 2260
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = r + 8
	a4 = base.B2i32(e == 0)
	y = C
	al = ak
	goto ah
ai:
	if a4 != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	fA = base.B2i32(cr&31 == 5)
	if cr&31 == 5 {
		cs = fA
		a6 = al
		goto an
	}
o:
	O = r + 8
	goto aj
ak:
	m.StepsLeft = b - 1
	fC = Fn6375(m, y, 2260, O, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		j = e
		k = O
		l = y
		n = al
		o = h
		p = 7
		goto a
	}
	a5 = fC
	goto al
ao:
	am = cs
	goto ap
aq:
	a7 = 0
	fH = m.G1
	if fH == 2 {
		goto bR
	}
	i = e
	a8 = 2261
	a9 = am
	ct = a7
bS:
	fQ = m.G1
	if fQ == 2 {
		goto bT
	}
	P = a7
bU:
	fX = m.G1
	if fX != 0 {
		goto bV
	}
	Q = base.B2i32(i == 0)
bW:
	fY = m.G1
	fZ = m.G1
	if fZ != 0 {
		goto bX
	}
	if Q != 0 {
		E = i
		R = Q
		goto g
	}
	if i&3 != 0 {
		E = i
		R = Q
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&2048 != 0 {
		E = i
		R = ao
		goto g
	}
	ap = ao
	cu = base.B2i32(ao&16415 != 16389)
bY:
	if cu != 0 {
		goto bZ
	}
	cv = 1
b0:
	if cv != 0 {
		goto b1
	}
	D = ap
b2:
	f4 = m.G1
	if f4 == 0 {
		goto b3
	}
b4:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(P == 1) != 0 {
		goto b5
	}
	ba = i
b6:
	f8 = m.G1
	if f8 == 0 {
		goto b7
	}
	E = ba
	R = D
g:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(P == 2) != 0 {
		goto b8
	}
b9:
	gb = m.G1
	if gb == 0 {
		goto ca
	}
	cz = E
	cA = R
cb:
	gc = m.G1
	if gc == 0 {
		goto cc
	}
	bb = cz
cd:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(P == 3) != 0 {
		goto ce
	}
cf:
	gg = m.G1
	if gg == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gr = m.G1
	if gr == 1 {
		j = e
		k = am
		l = y
		n = a6
		o = h
		p = 8
		goto a
	}
	cC = cB
	goto ar
bR:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 16
	fL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	fN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i = fM
	a8 = fN
	a9 = fO
	ct = fP
	goto bS
c:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = as
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cB = 0
	goto p
bT:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	P = fW
	goto bU
bV:
	Q = ct
	goto bW
bX:
	ap = Q
	cu = a7
	goto bY
bZ:
	cv = fY
	goto b0
b1:
	f0 = m.G1
	cw = 0
	if base.B2i32(f0 == cw)|base.B2i32(P == cw) != 0 {
		goto ch
	}
ci:
	f2 = m.G1
	if f2 != 0 {
		goto cj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = f3
ck:
	D = cx
	goto b2
ch:
	m.StepsLeft = b - 1
	Fn5838(m, i)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		aq = i
		ar = ap
		as = 0
		goto c
	}
	goto ci
cj:
	cx = ap
	goto ck
b3:
	if D&524288 != 0 {
		cz = i
		cA = D
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D | 524288
	goto b4
b5:
	m.StepsLeft = b - 1
	f6 = Fn2426(m, a8, a9, 2255, i)
	a = m.M
	b = m.StepsLeft
	cy = 1
	f7 = m.G1
	if f7 == cy {
		aq = i
		ar = D
		as = cy
		goto c
	}
	ba = f6
	goto b6
b7:
	cB = ba
	goto p
b8:
	m.StepsLeft = b - 1
	Fn2379(m, E)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		aq = E
		ar = R
		as = 2
		goto c
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	gd = *(*int32)(unsafe.Add(a, _consts[32]))
	bb = gd
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn2269(m, bb, 16845132, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		aq = bb
		ar = cA
		as = 3
		goto c
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gt = m.G1
	if gt == 2 {
		goto cl
	}
	s = au
	t = e
	be = y
cm:
	gB = m.G1
	if gB == 2 {
		goto cn
	}
	av = 0
co:
	cD = 0
	gI = m.G1
	if gI != 0 {
		goto cp
	}
	cE = base.B2i32(s < cD)
cq:
	gJ = m.G1
	if gJ == 0 {
		goto cr
	}
	bh = t
	bi = be
cs:
	gO = m.G1
	cM = 0
	if base.B2i32(gO == cM)|base.B2i32(av == cM) != 0 {
		goto ct
	}
	bj = s
cu:
	gR = m.G1
	if gR == 0 {
		goto cv
	}
	cN = bj
	cO = bh
	ax = bi
cw:
	gS = m.G1
	if gS == 0 {
		goto cx
	}
	ay = cN
	az = cO
cy:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(av == 1) != 0 {
		goto cz
	}
cA:
	gX = m.G1
	if gX == 0 {
		goto cB
	}
	cQ = ay
	cR = az
	cS = ax
cC:
	gY = m.G1
	if gY == 0 {
		goto cD
	}
	bk = cQ
cE:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(av == 2) != 0 {
		goto cF
	}
cG:
	g2 = m.G1
	if g2 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hc = m.G1
	if hc == 1 {
		j = e
		k = bc
		l = y
		n = au
		o = h
		p = 9
		goto a
	}
	br = bq
	goto at
cl:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bd)))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	s = gy
	t = gz
	be = gA
	goto cm
i:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bo
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bn
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	bq = 0
	goto h
cn:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	av = gH
	goto co
cp:
	cE = cD
	goto cq
cr:
	if cE != 0 {
		cN = s
		cO = t
		ax = be
		goto cw
	}
	gK = base.B2i32(t == 0)
	if t == 0 {
		aw = gK
		goto j
	}
	cF = t & 3
	if cF != 0 {
		aw = cF
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if bf&31 != 5 {
		aw = bf
		goto j
	}
	cG = t + 16
	if bf&8192 != 0 {
		goto cI
	}
	cH = cG
cJ:
	gM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bg = cH + gM - 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cJ = base.B2i32(cI != 17)
	if cI != 17 {
		cQ = s
		cR = bg
		cS = cJ
		goto cC
	}
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gN)
	aw = cJ
j:
	cK = base.B2i32(1073741823 < uint32(s))
	if cK == 0 {
		goto cK
	}
	bh = cK
	bi = aw
	goto cs
cI:
	gL = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = gL
	goto cJ
cK:
	cL = 1
	bq = s<<(uint(cL)%32) | cL
	goto h
ct:
	m.StepsLeft = b - 1
	gP = Fn1546(m, s)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		bl = s
		bm = bh
		bn = bi
		bo = 0
		goto i
	}
	bj = gP
	goto cu
cv:
	bq = bj
	goto h
cx:
	gT = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	gU = *(*int32)(unsafe.Add(a, _consts[40]))
	ay = gU
	az = gT
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn2374(m, 16843019, ay, az)
	a = m.M
	b = m.StepsLeft
	cP = 1
	gW = m.G1
	if gW == cP {
		bl = ay
		bm = az
		bn = ax
		bo = cP
		goto i
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	gZ = *(*int32)(unsafe.Add(a, _consts[20]))
	bk = gZ
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2269(m, bk, 16844864, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bl = bk
		bm = cR
		bn = cS
		bo = 2
		goto i
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = r + 32
	m.StepsLeft = b
	return br
av:
	cT = 1
	m.StepsLeft = b - 1
	Fn6875(m, S, cT, 2)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == cT {
		j = S
		k = aA
		l = aB
		n = aC
		o = aD
		p = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn2379(m, F)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		j = T
		k = U
		l = F
		n = V
		o = W
		p = 11
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	hl = *(*int32)(unsafe.Add(a, _consts[14]))
	aE = hl
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, aE, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		j = aE
		k = bs
		l = bt
		n = bu
		o = bv
		p = 12
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bB = 0
	hq = m.G1
	if hq == 2 {
		goto cL
	}
	cW = bB
	cX = bB
cM:
	hx = m.G1
	if hx == 2 {
		goto cN
	}
	cY = bB
cO:
	hE = m.G1
	if hE == 0 {
		goto cP
	}
	bD = cW
	bE = cX
cQ:
	hG = m.G1
	c0 = 0
	if base.B2i32(hG == c0)|base.B2i32(cY == c0) != 0 {
		goto cR
	}
cS:
	hI = m.G1
	if hI == 0 {
		goto cT
	}
q:
	hS = m.G1
	if hS == 1 {
		j = bw
		k = bx
		l = by
		n = bz
		o = bA
		p = 13
		goto a
	}
	goto aJ
cL:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(cV)))
	hw = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	cW = hw
	cX = hv
	goto cM
cU:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bE
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bD
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	goto q
cN:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cY = hD
	goto cO
cP:
	hF = m.G0
	bC = hF - 16
	m.G0 = bC
	cZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cZ
	bD = cZ
	bE = bC
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn6360(m, bD)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cU
	}
	goto cS
cT:
	m.G0 = bE + 16
	goto q
aK:
	hU = *(*int32)(unsafe.Add(a, _consts[14]))
	bF = hU
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2269(m, bF, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		j = bF
		k = bx
		l = by
		n = bz
		o = bA
		p = 14
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bV, bW, bX, bY, bZ, A, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, t, u, c, bs, aa, E, bt, F, s, x, ca, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, bu, H, d, cj, ab, I, O, ck, bv, az, cl int32
	var bw, cm, cn, co, bx, by, ac, aA, J, cp, P, bz, aB, aC, aD, cq int32
	var bA, cr, cs, bB, aE, ct, Q, cu, bC, cv, cw, bD, ad, ae, f, y int32
	var af, cx, cy, cz, C, cA, cB, cC, v, ag, w, z, cD, cE, cF, G int32
	var cG, R, cH, cI, bE, bF, aF, K, L, cJ, ah, aG, aH, cK, cL, cM int32
	var bG, cN, cO, N, ai, cP, aj, aI, aJ, cQ, aK, aL, cR, cS, aM, cT int32
	var S, T, U, V, W, X, Y, Z, cU, cV, cW, ak, aN, aO, aP, aQ int32
	var aR, aS, aT, cX, bH, cY, cZ, aU, aV, aW, aX, aY, aZ, a0, a1, c0 int32
	var c1, c2, bI, a2, a3, a4, a5, a6, a7, a8, c3, c4, al, c5, c6, c7 int32
	var bJ, a9, ba, bb, bc, bd, be, bf, c8, c9, am, da, db, dc, bg, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, dd, de, ax, df, dg, dh, bh int32
	var bi, ay, bj, bk, bl, bm, bn, bo, bp, bq, di, dj, dk, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, dl, dm, br, dn, do, dp, g, h int32
	var i, j, k, l, n, o, p, q, r, dq, dr, ds, dt, du, dv, B int32
	var dw, dx, dy int32
	D = 0
	bV = m.G1
	if bV == 2 {
		goto e
	}
	t = l0
	u = l1
	c = l2
	bs = D
	aa = D
	E = D
	bt = D
	F = D
	s = D
	x = D
f:
	ca = m.G1
	if ca == 2 {
		goto g
	}
	e = D
h:
	ch = m.G1
	if ch == 0 {
		goto i
	}
	H = bs
	d = bt
j:
	cj = m.G1
	if cj == 0 {
		goto k
	}
	I = H
	O = aa
l:
	ck = m.G1
	if I != 0 {
		goto m
	}
	bv = 1
n:
	az = 0
	cl = m.G1
	if base.B2i32(cl == az)|base.B2i32(e == az) != 0 {
		goto o
	}
	bw = az
p:
	if bw != 0 {
		goto q
	}
r:
	cn = m.G1
	if cn == 0 {
		goto s
	}
	ac = I
	aA = O
	J = F
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	aC = aA
	aD = E
v:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	bB = aC
	aE = aD
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	ad = t
	ae = u
	f = ac
	y = bB
	af = aE
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	C = ae
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	v = ad
	ag = af
	w = J
	z = x
F:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	G = ag
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	aF = C
	K = G
	L = s
J:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	aH = aF
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	bG = aH
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	aj = v
	aI = bG
	aJ = y
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	aL = aj
T:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	aM = aL
c:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	S = aM
	T = aI
	U = f
	V = aJ
	W = K
	X = w
	Y = L
	Z = z
b:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	cW = m.G1
	if cW == 0 {
		goto Z
	}
	ak = S
	aN = T
	aO = U
	aP = V
	aQ = W
	aR = X
	aS = Y
	aT = Z
aa:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	aU = ak
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aT
ae:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	c2 = m.G1
	if c2 == 0 {
		goto ah
	}
	bI = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	al = bI
ak:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
	bJ = al
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	bd = a6
	be = a7
	bf = a8
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	am = bJ
aq:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 10) != 0 {
		goto ar
	}
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	bg = am
	an = a9
	ao = c
	ap = ba
	aq = e
	ar = bb
	as = bc
	at = d
	au = bd
	av = be
	aw = bf
d:
	dd = m.G1
	if dd == 0 {
		goto au
	}
	ax = bg
av:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aq == 11) != 0 {
		goto aw
	}
ax:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
	bh = ax
	bi = an
	ay = ao
	bj = ap
	bk = aq
	bl = ar
	bm = as
	bn = at
	bo = au
	bp = av
	bq = aw
az:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(bk == 12) != 0 {
		goto aA
	}
aB:
	dk = m.G1
	if dk == 0 {
		goto aC
	}
	bK = bh
	bL = bi
	bM = ay
	bN = bj
	bO = bk
	bP = bl
	bQ = bm
	bR = bn
	bS = bo
	bT = bp
	bU = bq
aD:
	dl = m.G1
	if dl == 0 {
		goto aE
	}
	br = bK
aF:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(bO == 13) != 0 {
		goto aG
	}
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 40
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = b0
	u = b9
	c = b1
	bs = b2
	aa = b3
	E = b4
	bt = b5
	F = b6
	s = b7
	x = b8
	goto f
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = q
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 40
	m.StepsLeft = b
	return 0
g:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	e = cg
	goto h
i:
	ci = m.G0
	bu = ci - 16
	m.G0 = bu
	H = base.B2i32(c == 0)
	d = bu
	goto j
k:
	if H != 0 {
		S = t
		T = u
		U = H
		V = aa
		W = E
		X = F
		Y = s
		Z = x
		goto b
	}
	if c&3 != 0 {
		S = t
		T = u
		U = H
		V = aa
		W = E
		X = F
		Y = s
		Z = x
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&2048 != 0 {
		S = t
		T = u
		U = H
		V = ab
		W = E
		X = F
		Y = s
		Z = x
		goto b
	}
	I = base.B2i32(ab&16415 != 16389)
	O = ab
	goto l
m:
	bv = ck
	goto n
o:
	bw = bv
	goto p
q:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = t
		h = u
		i = c
		j = I
		k = O
		l = E
		n = d
		o = F
		p = s
		q = x
		r = 0
		goto a
	}
	goto r
s:
	if uint32(t-4) <= 4294967292 {
		ak = t
		aN = u
		aO = I
		aP = O
		aQ = E
		aR = F
		aS = s
		aT = x
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if co&31 != 12 {
		aU = t
		aV = u
		aW = I
		aX = O
		aY = E
		aZ = F
		a0 = s
		a1 = x
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	by = bx & -2
	ac = by
	aA = by
	J = bx
	goto t
u:
	P = aA
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(P == 17890288)
	if P == 17890288 {
		bB = P
		aE = bz
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aB != 0 {
		P = aB
		goto aJ
	}
	aC = aB
	aD = bz
	goto v
w:
	m.StepsLeft = b - 1
	Fn2295(m, ac, 17890288)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cr = m.G1
	if cr == bA {
		g = t
		h = u
		i = c
		j = ac
		k = aC
		l = aD
		n = d
		o = J
		p = s
		q = x
		r = bA
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = c + 20
	if J&1 != 0 {
		goto aK
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = cu
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	if cv != 2 {
		bI = t
		a2 = u
		a3 = Q
		a4 = Q
		a5 = aE
		a6 = J
		a7 = s
		a8 = x
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = 4
	ad = d + bD
	ae = u + bD
	f = cw
	y = Q
	af = t - 1
	goto B
aK:
	bC = Q
	goto aL
C:
	m.StepsLeft = b - 1
	cy = Fn3669(m, f, af, ae, ad, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = ad
		h = ae
		i = c
		j = f
		k = y
		l = af
		n = d
		o = J
		p = s
		q = x
		r = 2
		goto a
	}
	C = cy
	goto D
E:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = cC
	ag = d + 8
	w = cB
	z = d + 12
	goto F
G:
	m.StepsLeft = b - 1
	cE = Fn3598(m, C, z, ag)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = v
		h = C
		i = c
		j = f
		k = y
		l = ag
		n = d
		o = w
		p = s
		q = z
		r = 3
		goto a
	}
	G = cE
	goto H
I:
	if G == 0 {
		bJ = v
		a9 = C
		ba = f
		bb = y
		bc = G
		bd = w
		be = s
		bf = z
		goto ao
	}
	R = v + w
	if uint32(R) < uint32(v) {
		bg = v
		an = C
		ao = c
		ap = f
		aq = e
		ar = y
		as = G
		at = d
		au = w
		av = R
		aw = z
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if uint32(cH) < uint32(R) {
		bg = v
		an = C
		ao = c
		ap = f
		aq = e
		ar = y
		as = G
		at = d
		au = w
		av = R
		aw = z
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if cI&31 != 12 {
		bh = v
		bi = C
		ay = c
		bj = f
		bk = e
		bl = y
		bm = G
		bn = d
		bo = w
		bp = R
		bq = z
		goto az
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bF = bE & -2
	aF = bF
	K = bF
	L = bE
	goto J
K:
	ah = aF
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17890288 {
		bG = ah
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aG != 0 {
		ah = aG
		goto aM
	}
	aH = aG
	goto L
M:
	m.StepsLeft = b - 1
	Fn2295(m, K, 17890288)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = v
		h = aH
		i = c
		j = f
		k = y
		l = K
		n = d
		o = w
		p = L
		q = z
		r = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if L&1 == 0 {
		goto aN
	}
	N = y
aO:
	ai = N + 12
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cP != 2 {
		bK = v
		bL = ai
		bM = c
		bN = f
		bO = e
		bP = N
		bQ = K
		bR = d
		bS = w
		bT = L
		bU = z
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(N+4))) = w
	aj = base.B2i32(f == 0)
	aI = ai
	aJ = N
	goto R
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	N = cO
	goto aO
S:
	if aj != 0 {
		aM = aj
		goto c
	}
	aK = f & 3
	if aK != 0 {
		aM = aK
		goto c
	}
	aL = aK
	goto T
U:
	m.StepsLeft = b - 1
	Fn2743(m, c, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = aL
		h = aI
		i = c
		j = f
		k = aJ
		l = K
		n = d
		o = w
		p = L
		q = z
		r = 5
		goto a
	}
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
X:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = S
		h = T
		i = c
		j = U
		k = V
		l = W
		n = d
		o = X
		p = Y
		q = Z
		r = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bH = 1
	m.StepsLeft = b - 1
	Fn6875(m, ak, bH, 3)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bH {
		g = ak
		h = aN
		i = c
		j = aO
		k = aP
		l = aQ
		n = d
		o = aR
		p = aS
		q = aT
		r = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16819091)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		g = aU
		h = aV
		i = c
		j = aW
		k = aX
		l = aY
		n = d
		o = aZ
		p = a0
		q = a1
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c4 = *(*int32)(unsafe.Add(a, _consts[32]))
	al = c4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2269(m, al, 16948294, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = al
		h = a2
		i = c
		j = a3
		k = a4
		l = a5
		n = d
		o = a6
		p = a7
		q = a8
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c9 = *(*int32)(unsafe.Add(a, _consts[60]))
	am = c9
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = am
		h = a9
		i = c
		j = ba
		k = bb
		l = bc
		n = d
		o = bd
		p = be
		q = bf
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	de = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = de
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16947453, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = ax
		h = an
		i = ao
		j = ap
		k = ar
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn2296(m, ay, 16819091)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = bh
		h = bi
		i = ay
		j = bj
		k = bl
		l = bm
		n = bn
		o = bo
		p = bp
		q = bq
		r = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dm = *(*int32)(unsafe.Add(a, _consts[32]))
	br = dm
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2269(m, br, 16948294, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = br
		h = bL
		i = bM
		j = bN
		k = bP
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 13
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bf, bg, bh, bi, bj, ae, bk, bl, bm, c, e, aA, bn, bo, bp int32
	var bq, br, bs, bt, d, bu, H, bv, af, I, bw, aB, ag, bx, aC, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, j, bH, bI, bJ, bK, bL, bM, bN int32
	var aD, bO, aE, bP, ah, bQ, aF, aG, bR, bS, bT, bU, bV, bW, bX, aH int32
	var bY, bZ, b0, b1, b2, ai, aI, b3, T, b4, J, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, U, ce, cf, cg, ch, ci, cj, ck, cl, aJ, aK, cm int32
	var cn, aL, co, cp, cq, cr, cs, ct, aM, cu, cv, cw, cx, cy, aN, cz int32
	var aO, h, cA, cB, V, s, aP, aQ, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var t, cK, cL, cM, cN, cO, cP, f, u, K, aR, aS, L, cQ, cR, cS int32
	var cT, cU, cV, cW, k, cX, cY, aT, v, N, cZ, c0, aU, aV, aj, O int32
	var l, c1, W, ak, al, c2, aW, c3, c4, aX, c5, aY, c6, X, am, aZ int32
	var g, w, Y, c7, c8, a0, c9, P, da, an, ao, db, a1, x, Q, R int32
	var S, dc, dd, de, a2, ap, aq, ar, df, dg, Z, dh, di, dj, a3, as int32
	var at, au, dk, dl, aa, dm, dn, do, a4, a5, a6, a7, dp, dq, av, dr int32
	var ds, dt, y, z, A, B, C, du, dv, dw, dx, dy, dz, D, dA, dB int32
	var dC, ab, ac, ad, aw, dD, ax, a8, a9, ba, dE, n, E, F, G, dF int32
	var dG, dH, bb, bc, bd, be, dI, dJ, ay, dK, dL, dM, o, p, q, r int32
	var dN, dO, dP, dQ, dR, dS, az, dT, dU, dV int32
	i = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	c = l0
	e = l1
	aA = i
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	d = i
l:
	bu = m.G1
	if bu != 0 {
		goto m
	}
	H = base.B2i32(c == 0)
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	I = H
p:
	bw = m.G1
	if I != 0 {
		goto q
	}
	aB = 1
r:
	ag = 0
	bx = m.G1
	if base.B2i32(bx == ag)|base.B2i32(d == ag) != 0 {
		goto s
	}
	aC = ag
t:
	if aC != 0 {
		goto u
	}
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	T = I
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	J = T
z:
	b5 = m.G1
	if b5|J != 0 {
		goto A
	}
	h = e >> 1
B:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&2048 != 0 {
		n = c
		E = h
		F = V
		G = d
		goto c
	}
	s = V
	aP = base.B2i32(V&16415 != 16389)
D:
	if aP != 0 {
		goto E
	}
	aQ = 1
F:
	if aQ != 0 {
		goto G
	}
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	ax = c
	a8 = h
	a9 = s
	ba = d
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	n = ax
	E = a8
	F = a9
	G = ba
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(G == 5) != 0 {
		goto L
	}
M:
	dH = m.G1
	if dH == 0 {
		goto N
	}
	bb = n
	bc = E
	bd = F
	be = G
O:
	dI = m.G1
	if dI == 0 {
		goto P
	}
	ay = bb
Q:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(be == 6) != 0 {
		goto R
	}
S:
	dM = m.G1
	if dM == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = bk
	e = bm
	aA = bl
	goto j
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = r
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(az))) = o
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = q
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 12
	m.StepsLeft = b
	return 0
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	d = bt
	goto l
m:
	H = aA
	goto n
o:
	if H != 0 {
		n = c
		E = e
		F = H
		G = d
		goto c
	}
	if c&3 != 0 {
		n = c
		E = e
		F = H
		G = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&2048 != 0 {
		n = c
		E = e
		F = af
		G = d
		goto c
	}
	I = base.B2i32(af&16415 != 16389)
	goto p
q:
	aB = bw
	goto r
s:
	aC = aB
	goto t
u:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		o = c
		p = e
		q = I
		r = 0
		goto a
	}
	goto v
w:
	bA = m.G1
	if bA == 2 {
		goto U
	}
	j = e
V:
	bH = m.G1
	if bH == 2 {
		goto W
	}
	aD = 0
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	ah = j
Z:
	bQ = m.G1
	aF = 0
	if base.B2i32(bQ == aF)|base.B2i32(aD == aF) != 0 {
		goto aa
	}
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	b3 = m.G1
	if b3 == aI {
		o = c
		p = e
		q = I
		r = aI
		goto a
	}
	T = ai
	goto x
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = bG
	goto V
ad:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aG
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aH
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ah
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aH
	ai = 0
	goto d
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aD = bN
	goto X
Y:
	if j&1 != 0 {
		goto ae
	}
	if j == 0 {
		goto e
	}
	if j&2 != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE&31 != 10 {
		goto e
	}
	ai = base.B2i32(aE&8192 == 0)
	goto d
ae:
	ai = int32(uint32(j) >> 31)
	goto d
e:
	bP = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = bP
	goto Z
aa:
	aG = 0
	m.StepsLeft = b - 1
	Fn2269(m, ah, 16818956, aG)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ad
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if T != 0 {
		bb = c
		bc = e
		bd = T
		be = d
		goto O
	}
	J = base.B2i32(e&1 == 0)
	goto z
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(d == 2) != 0 {
		goto af
	}
	aO = e
ag:
	h = aO
	goto B
af:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	U = e
ai:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto aj
	}
	aJ = 0
ak:
	if base.B2i32(ce == 0)|base.B2i32(aJ == 0) != 0 {
		goto al
	}
	aL = U
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		o = c
		p = e
		q = J
		r = 2
		goto a
	}
	aO = aN
	goto ag
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	U = cd
	goto ai
ao:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aK
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aM
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = U
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aM
	aN = 0
	goto g
aj:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aJ = cl
	goto ak
al:
	aK = 0
	m.StepsLeft = b - 1
	cm = Fn4200(m, U, aK)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ao
	}
	aL = cm
	goto am
an:
	aN = aL
	goto g
C:
	s = J
	aP = J
	goto D
E:
	aQ = cA
	goto F
G:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto ap
	}
aq:
	goto H
ap:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		o = c
		p = h
		q = s
		r = 3
		goto a
	}
	goto aq
I:
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	f = c
	u = h
	K = i
	aR = i
	aS = i
	L = i
as:
	cQ = m.G1
	if cQ == 2 {
		goto at
	}
	k = i
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	v = aR
	N = aS
aw:
	cZ = m.G1
	if cZ == 0 {
		goto ax
	}
	aj = K
	O = v
	l = L
ay:
	c1 = m.G1
	if c1 == 0 {
		goto az
	}
	al = aj
aA:
	c2 = m.G1
	aW = 0
	if base.B2i32(c2 == aW)|base.B2i32(k == aW) != 0 {
		goto aB
	}
aC:
	c4 = m.G1
	if c4 == 0 {
		goto aD
	}
	aX = al
aE:
	c5 = m.G1
	if c5 == 0 {
		goto aF
	}
	g = f
	w = aX
	Y = O
aG:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 1) != 0 {
		goto aH
	}
	P = Y
aI:
	da = m.G1
	if da == 0 {
		goto aJ
	}
	x = g
	Q = w
	R = P
	S = l
f:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(k == 2) != 0 {
		goto aK
	}
aL:
	de = m.G1
	if de == 0 {
		goto aM
	}
	a2 = x
	ap = Q
	aq = R
	ar = S
aN:
	df = m.G1
	if df == 0 {
		goto aO
	}
	Z = a2
aP:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto aQ
	}
aR:
	dj = m.G1
	if dj == 0 {
		goto aS
	}
	a3 = Z
	as = ap
	at = aq
	au = ar
aT:
	dk = m.G1
	if dk == 0 {
		goto aU
	}
	aa = a3
aV:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 4) != 0 {
		goto aW
	}
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	a4 = aa
	a5 = as
	a6 = at
	a7 = au
aZ:
	dp = m.G1
	if dp == 0 {
		goto a0
	}
	av = a4
a1:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(k == 5) != 0 {
		goto a2
	}
a3:
	dt = m.G1
	if dt == 0 {
		goto a4
	}
	ab = c
	ac = h
	ad = s
	aw = d
h:
	dD = m.G1
	if dD == 1 {
		o = ab
		p = ac
		q = ad
		r = 4
		goto a
	}
	ax = ab
	a8 = ac
	a9 = ad
	ba = aw
	goto J
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = cK
	u = cP
	K = cL
	aR = cM
	aS = cN
	L = cO
	goto as
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = C
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = B
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	ab = c
	ac = h
	ad = s
	aw = d
	goto h
at:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	k = cW
	goto au
av:
	cY = m.G0
	aT = cY - 16
	m.G0 = aT
	v = base.B2i32(f == 0)
	N = aT
	goto aw
ax:
	if v != 0 {
		x = f
		Q = K
		R = v
		S = L
		goto f
	}
	if f&3 != 0 {
		x = f
		Q = K
		R = v
		S = L
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c0&31 != 12 {
		x = f
		Q = K
		R = v
		S = L
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aV = aU & -2
	aj = aV
	O = aV
	l = aU
	goto ay
az:
	W = aj
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17890288 {
		aX = W
		goto aE
	}
	ak = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ak != 0 {
		W = ak
		goto a5
	}
	al = ak
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2295(m, O, 17890288)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		y = f
		z = al
		A = O
		B = l
		C = 0
		goto b
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aY = f + 20
	if l&1 == 0 {
		goto a6
	}
	X = aY
a7:
	am = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if am&6 != 0 {
		goto a8
	}
	aZ = 1
a9:
	if aZ == 0 {
		a2 = X
		ap = am
		aq = O
		ar = l
		goto aN
	}
	g = X
	w = N + 12
	Y = N + 8
	goto aG
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	X = c6
	goto a7
a8:
	aZ = am & 512
	goto a9
aH:
	m.StepsLeft = b - 1
	c8 = Fn3598(m, g, w, Y)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c9 = m.G1
	if c9 == a0 {
		y = g
		z = w
		A = Y
		B = l
		C = a0
		goto b
	}
	P = c8
	goto aI
aJ:
	if P == 0 {
		a3 = g
		as = w
		at = P
		au = l
		goto aT
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if uint32(an) < uint32(u) {
		a4 = g
		a5 = w
		a6 = P
		a7 = an
		goto aZ
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	db = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if db != 2 {
		goto ba
	}
	if ao == 0 {
		goto bb
	}
	a1 = u + ao
bc:
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
bb:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = an - u
	m.G0 = N + 16
	ab = c
	ac = h
	ad = s
	aw = d
	goto h
ba:
	a1 = u + ao
	goto bc
aK:
	m.StepsLeft = b - 1
	Fn2296(m, x, 16819091)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		y = x
		z = Q
		A = R
		B = S
		C = 2
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dg = *(*int32)(unsafe.Add(a, _consts[61]))
	Z = dg
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16946621, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		y = Z
		z = ap
		A = aq
		B = ar
		C = 3
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	dl = *(*int32)(unsafe.Add(a, _consts[60]))
	aa = dl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		y = aa
		z = as
		A = at
		B = au
		C = 4
		goto b
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	dq = *(*int32)(unsafe.Add(a, _consts[20]))
	av = dq
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16947313, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		y = av
		z = a5
		A = a6
		B = a7
		C = 5
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b
	return ax
L:
	m.StepsLeft = b - 1
	Fn2379(m, n)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		o = n
		p = E
		q = F
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dJ = *(*int32)(unsafe.Add(a, _consts[20]))
	ay = dJ
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, ay, 16947585, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = ay
		p = bc
		q = bd
		r = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, O, i, P, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bI, bJ, bK, bL, bM, bN, bO, s, bP, bQ, n, av, bR, aw, bS int32
	var ax, ay, Q, c, j, k, bT, az, R, aA, w, S, x, l, t, bU int32
	var bV, T, bW, u, aB, bX, bY, aC, y, z, U, bZ, aD, b0, b1, d int32
	var b2, b3, aE, aF, aG, V, aH, b4, aI, aJ, b5, b6, aK, W, A, X int32
	var Y, b7, b8, aL, b9, e, ca, cb, aM, Z, aN, cc, cd, aO, aP, aQ int32
	var aR, aS, aT, o, B, ce, aU, C, v, cf, cg, ch, aV, D, ci, cj int32
	var ck, p, cl, aa, aW, aX, aY, ab, aZ, a0, a1, ac, a2, q, cm, a3 int32
	var a4, cn, a5, co, cp, a6, a7, a8, cq, a9, E, ad, F, cr, ba, cs int32
	var bb, ct, cu, cv, cw, bc, r, cx, ae, cy, af, bd, cz, be, bf, bg int32
	var bh, bi, cA, ag, ah, ai, aj, ak, cB, bj, bk, cC, cD, bl, bm, bn int32
	var cE, cF, cG, G, H, I, J, K, L, N, cH, cI, cJ, cK, cL, cM int32
	var g, cN, cO, cP int32
	var bo, bp int64
	_ = ct
	h = 0
	bq = m.G1
	if bq == 2 {
		goto e
	}
	O = l0
	i = l1
	P = l2
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
	ar = h
	as = h
	at = h
	au = h
f:
	bI = m.G1
	if bI == 2 {
		goto g
	}
	s = h
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	ay = al
	Q = am
	c = an
	j = as
	k = at
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	az = ar
l:
	R = ay
	aA = Q
	w = ao
	S = ap
	x = aq
	l = az
	t = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto n
	}
	T = aA
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	y = R
	z = T
	U = S
q:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(s == aD) != 0 {
		goto r
	}
	d = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	W = y
	A = z
	X = U
	Y = x
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	e = Y
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aP = W
	aQ = A
	aR = X
y:
	aS = aP
	aT = aQ
	o = aR
	B = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto A
	}
	C = aS
	v = aT
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	D = C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
	p = B
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	a0 = D
	a1 = v
H:
	ac = a0
	a2 = a1
	q = p
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	a5 = a2
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	E = ac
	ad = a5
	F = o
M:
	cr = m.G1
	if E != 0 {
		goto N
	}
	ba = 1
O:
	if ba != 0 {
		goto P
	}
	r = d
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
	be = E
	bf = r
	bg = F
	bh = e
	bi = q
S:
	cA = m.G1
	if cA|P == 0 {
		goto c
	}
	ag = be
	ah = bf
	ai = bg
	aj = bh
	ak = bi
d:
	cB = m.G1
	if cB == 0 {
		goto T
	}
c:
	cC = m.G1
	if cC == 0 {
		goto U
	}
b:
	cG = m.G1
	if cG == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
e:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 52
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = bv
	i = bH
	P = bw
	al = bx
	am = by
	an = bz
	ao = bA
	ap = bB
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = N
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 52
	m.StepsLeft = b
	return
g:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	s = bO
	goto h
i:
	bQ = m.G0
	n = bQ - 32
	m.G0 = n
	av = i + 8
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR + 36
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	ax = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ax
	ay = ax
	Q = aw
	c = n
	j = av
	k = bS
	goto j
k:
	if k != 0 {
		az = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	goto b
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	T = base.B2i32(bV == 0)
	goto o
p:
	if T != 0 {
		be = R
		bf = w
		bg = S
		bh = x
		bi = t
		goto S
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	bX = base.B2i32(aB&16 == u)
	if aB&16 == u {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bY
Y:
	y = aC + 44
	z = u
	U = bX
	goto q
X:
	aC = u
	goto Y
r:
	m.StepsLeft = b - 1
	b0 = Fn3692(m, y, 36)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = y
		H = z
		I = w
		J = U
		K = x
		L = t
		N = 0
		goto a
	}
	d = b0
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = b3 + 68
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	bo = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bo
	V = 16
	*(*int64)(unsafe.Add(a, uint32(d+V))) = bo
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	aH = d + 32
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = b4 & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b5 = base.B2i32(aJ&V == 0)
	if aJ&V == 0 {
		goto Z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = b6
aa:
	W = b5
	A = aK + 44
	X = aI
	Y = aG
	goto u
Z:
	aK = z
	goto aa
v:
	m.StepsLeft = b - 1
	b8 = Fn3692(m, A, 36)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		G = W
		H = A
		I = d
		J = X
		K = Y
		L = t
		N = aL
		goto a
	}
	e = b8
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = cb + 68
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Z + 1
	aN = e + 32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cd = cc & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cd)
	bp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bp
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bp
	aO = e + 12
	*(*int32)(unsafe.Add(a, uint32(aO))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	aP = aO
	aQ = Z
	aR = k
	goto y
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	C = base.B2i32(aU == 0)
	v = aU
	goto B
C:
	if C != 0 {
		ac = C
		a2 = v
		q = B
		goto I
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cg&16 != 0 {
		goto ab
	}
	aV = 0
ac:
	D = aV + 44
	goto D
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = ch
	goto ac
E:
	m.StepsLeft = b - 1
	cj = Fn3692(m, D, 12)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = D
		H = v
		I = d
		J = o
		K = e
		L = B
		N = 2
		goto a
	}
	p = cj
	goto F
G:
	aa = v
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aa + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		aa = aX
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	aY = 4
	ab = aa + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(p+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	a0 = aZ
	a1 = ab
	goto H
J:
	a3 = base.B2i32(o == l)
	if a3 != 0 {
		a5 = a3
		goto K
	}
	a4 = o + 4
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	aS = ac
	aT = a4
	o = cn
	B = q
	goto z
L:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = d
	cq = *(*int32)(unsafe.Add(a, uint32(l+a8)))
	*(*int32)(unsafe.Add(a, uint32(cp+36))) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	E = base.B2i32(a9 == 0)
	ad = a9
	F = a6
	goto M
N:
	ba = cr
	goto O
P:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 3) != 0 {
		goto ae
	}
af:
	cv = m.G1
	if cv != 0 {
		goto ag
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = cw
ah:
	r = bc
	goto Q
ae:
	bb = 1
	m.StepsLeft = b - 1
	ct = Fn3695(m, i, c, ad, bb)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == bb {
		G = E
		H = ad
		I = d
		J = F
		K = e
		L = q
		N = 3
		goto a
	}
	goto af
ag:
	bc = d
	goto ah
R:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = r
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = base.B2i32(ae == 0)
	if ae == 0 {
		ag = cy
		ah = r
		ai = F
		aj = e
		ak = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = af + 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = ae
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ag = af
	ah = r
	ai = bd
	aj = e
	ak = q
	goto d
T:
	bj = l + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		R = ag
		aA = bj
		w = ah
		S = ai
		x = aj
		l = bk
		t = ak
		goto m
	}
	goto c
U:
	cD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(cD+36))) = k
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bl == 0 {
		goto b
	}
	bm = O + 12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = bl
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = bn
	goto b
V:
	m.G0 = c + 32
	goto W
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, L, i, N, O, al, am, an, ao, ap, aq, ar int32
	var as, at, au, bI, bJ, bK, bL, bM, bN, bO, r, bP, bQ, n, av, bR int32
	var aw, bS, ax, P, ay, c, j, k, bT, az, aA, Q, v, R, w, l int32
	var s, bU, bV, S, bW, t, aB, bX, bY, aC, x, y, T, bZ, aD, b0 int32
	var b1, d, b2, b3, aE, aF, aG, U, aH, b4, aI, aJ, b5, b6, aK, z int32
	var V, W, X, b7, b8, aL, b9, e, ca, cb, aM, aN, Y, cc, aO, aP int32
	var aQ, aR, aS, aT, o, A, cd, aU, u, B, ce, cf, cg, aV, C, ch int32
	var ci, cj, p, ck, Z, aW, aX, aY, aa, aZ, a0, a1, a2, ab, q, cl int32
	var a3, a4, cm, a5, cn, co, a6, a7, a8, a9, cp, ac, ad, D, cq, ba int32
	var cr, cs, bb, ae, ct, af, bc, cu, bd, be, bf, bg, bh, cv, ag, ah int32
	var ai, aj, ak, cw, bi, bj, cx, cy, bk, bl, bm, cz, cA, cB, E, F int32
	var G, H, I, J, K, cC, cD, cE, cF, cG, cH, g, cI, cJ, cK int32
	var bn, bo int64
	h = 0
	bp = m.G1
	if bp == 2 {
		goto e
	}
	L = l0
	i = l1
	N = l2
	O = l3
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
	ar = h
	as = h
	at = h
	au = h
f:
	bI = m.G1
	if bI == 2 {
		goto g
	}
	r = h
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	P = al
	ay = am
	c = an
	j = as
	k = at
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	az = ar
l:
	aA = P
	Q = ay
	v = ao
	R = ap
	w = aq
	l = az
	s = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto n
	}
	S = aA
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	x = S
	y = Q
	T = R
q:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(r == aD) != 0 {
		goto r
	}
	d = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	z = x
	V = y
	W = v
	X = T
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	e = W
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aP = z
	aQ = V
	aR = X
y:
	aS = aP
	aT = aQ
	o = aR
	A = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto A
	}
	u = aS
	B = aT
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	C = B
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	p = A
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	a0 = u
	a1 = C
H:
	a2 = a0
	ab = a1
	q = p
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	a5 = a2
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	ac = a5
	ad = ab
	D = o
M:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 3) != 0 {
		goto N
	}
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	bd = ad
	be = e
	bf = D
	bg = d
	bh = q
Q:
	cv = m.G1
	if cv|N == 0 {
		goto c
	}
	ag = bd
	ah = be
	ai = bf
	aj = bg
	ak = bh
d:
	cw = m.G1
	if cw == 0 {
		goto R
	}
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
b:
	cB = m.G1
	if cB == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
e:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = bu
	i = bH
	N = bv
	O = bw
	al = bx
	am = by
	an = bz
	ao = bB
	ap = bA
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	goto f
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = J
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 56
	m.StepsLeft = b
	return
g:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto h
i:
	bQ = m.G0
	n = bQ - 32
	m.G0 = n
	av = i + 8
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR + 36
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	ax = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ax
	P = aw
	ay = ax
	c = n
	j = av
	k = bS
	goto j
k:
	if k != 0 {
		az = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	goto b
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	S = base.B2i32(bV == 0)
	goto o
p:
	if S != 0 {
		bd = Q
		be = v
		bf = R
		bg = w
		bh = s
		goto Q
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	bX = base.B2i32(aB&16 == t)
	if aB&16 == t {
		goto V
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bY
W:
	x = t
	y = aC + 44
	T = bX
	goto q
V:
	aC = t
	goto W
r:
	m.StepsLeft = b - 1
	b0 = Fn3692(m, y, 36)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		E = x
		F = y
		G = v
		H = T
		I = w
		J = s
		K = 0
		goto a
	}
	d = b0
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = b3 + 68
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	bn = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bn
	U = 16
	*(*int64)(unsafe.Add(a, uint32(d+U))) = bn
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	aH = d + 32
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = b4 & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b5 = base.B2i32(aJ&U == 0)
	if aJ&U == 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = b6
Y:
	z = aK + 44
	V = b5
	W = aG
	X = aI
	goto u
X:
	aK = x
	goto Y
v:
	m.StepsLeft = b - 1
	b8 = Fn3692(m, z, 36)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		E = z
		F = V
		G = W
		H = X
		I = d
		J = s
		K = aL
		goto a
	}
	e = b8
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = cb + 68
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	bo = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bo
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bo
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aN
	Y = e + 32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aO = cc & 192
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aO)
	aP = Y
	aQ = aO
	aR = k
	goto y
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	u = aU
	B = base.B2i32(aU == 0)
	goto B
C:
	if B != 0 {
		a2 = u
		ab = B
		q = A
		goto I
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cf&16 != 0 {
		goto Z
	}
	aV = 0
aa:
	C = aV + 44
	goto D
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = cg
	goto aa
E:
	m.StepsLeft = b - 1
	ci = Fn3692(m, C, 12)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		E = u
		F = C
		G = e
		H = o
		I = d
		J = A
		K = 2
		goto a
	}
	p = ci
	goto F
G:
	Z = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = Z + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		Z = aX
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	aY = 4
	aa = Z + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(p+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	a0 = aa
	a1 = aZ
	goto H
J:
	a3 = base.B2i32(o == l)
	if a3 != 0 {
		a5 = a3
		goto K
	}
	a4 = o + 4
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	aS = a4
	aT = ab
	o = cm
	A = q
	goto z
L:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l+a8)))
	*(*int32)(unsafe.Add(a, uint32(co+36))) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = cp
	ad = a9
	D = a6
	goto M
N:
	ba = 1
	m.StepsLeft = b - 1
	Fn3718(m, i, ac, c, ba, O)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == ba {
		E = ac
		F = ad
		G = e
		H = D
		I = d
		J = q
		K = 3
		goto a
	}
	goto O
P:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bb
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = base.B2i32(ae == 0)
	if ae == 0 {
		ag = ct
		ah = e
		ai = D
		aj = d
		ak = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = af + 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ag = af
	ah = e
	ai = bc
	aj = d
	ak = q
	goto d
R:
	bi = l + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		aA = bi
		Q = ag
		v = ah
		R = ai
		w = aj
		l = bj
		s = ak
		goto m
	}
	goto c
S:
	cy = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(cy+36))) = k
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bk == 0 {
		goto b
	}
	bl = L + 12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = bk
	cz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = bm
	goto b
T:
	m.G0 = c + 32
	goto U
}
func Fn4005(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, dt, du, dv, dw, dx, B, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, c, bS, bT, bU, N, O, bV, ba, bb, aq, P, Q, dK int32
	var dL, dM, dN, dO, dP, dQ, g, dR, dS, bW, dT, dU, R, H, ar, I int32
	var dV, bX, bc, dW, dX, dY, dZ, d0, as, d1, d2, d3, d4, bd, be, at int32
	var bY, d5, d6, d7, d8, d9, ea, eb, bZ, ec, ed, ab, bf, bg, ee, b0 int32
	var bh, ef, eg, b1, eh, ei, ej, ek, el, em, en, au, eo, ep, eq, b2 int32
	var er, b3, es, et, b4, eu, av, d, f, ev, bi, ew, ex, ey, ez, eA int32
	var b5, eB, eC, V, b6, eD, eE, eF, eG, eH, eI, eJ, bj, eK, b7, aw int32
	var b8, eL, ax, eM, b9, eN, eO, bk, eP, ac, ca, eQ, eR, bl, eS, eT int32
	var cb, eU, cc, eV, cd, ce, cf, eW, eX, eY, eZ, e0, e1, cg, e2, e3 int32
	var e4, bm, ch, e5, h, e6, bn, e7, e8, e9, fa, fb, bo, fc, fd, fe int32
	var v, ci, ad, ff, fg, fh, fi, fj, fk, fl, ae, fm, af, fn, ay, az int32
	var aA, fo, cj, fp, ck, fq, fr, fs, cl, W, ft, fu, aB, cm, fv, cn int32
	var fw, fx, fy, co, fz, aC, aD, fA, cp, fB, fC, fD, aE, aF, fE, fF int32
	var fG, aG, aH, aI, fH, fI, fJ, fK, fL, fM, bp, fN, fO, fP, aJ, fQ int32
	var bq, fR, br, fS, fT, fU, fV, fW, bs, fX, fY, fZ, w, cq, ag, f0 int32
	var f1, f2, f3, f4, f5, f6, ah, f7, ai, f8, aK, aL, aM, f9, cr, ga int32
	var cs, gb, gc, gd, ct, X, ge, gf, aN, cu, gg, cv, gh, gi, gj, cw int32
	var gk, aO, aP, gl, cx, gm, gn, gp, aQ, aR, gq, gr, gs, aS, aT, aU int32
	var gt, gu, gv, gw, gx, gy, bt, gz, gA, gB, aV, gC, bu, gD, bv, gE int32
	var gF, gG, gH, gI, bw, gJ, gK, gL, Y, cy, cz, gM, gN, gO, gP, gQ int32
	var gR, gS, cA, gT, gU, cB, gV, cC, bx, by, gW, cD, cE, gX, gY, cF int32
	var gZ, g0, g1, g2, g3, g4, g5, bz, g6, g7, g8, cG, g9, e, ha, cH int32
	var x, y, cI, cJ, F, aj, hb, cK, cL, cM, hc, cN, aW, bA, hd, cO int32
	var he, hf, cP, aX, bB, cQ, cR, hg, ak, S, aY, hh, bC, hi, hj, hk int32
	var hl, hm, cS, hn, ho, aZ, cT, hp, hq, hr, hs, ht, hu, hv, cU, hw int32
	var cV, T, cW, hx, hy, hz, cX, hA, hB, bD, hC, cY, hD, hE, hF, hG int32
	var hH, hI, hJ, cZ, hK, hL, hM, c0, hN, c1, hO, hP, a0, hQ, hR, hS int32
	var J, hT, Z, hU, c2, hV, hW, hX, hY, c3, al, hZ, h0, h1, c4, a1 int32
	var K, h2, c5, z, a2, h3, c6, h4, c7, h5, h6, c8, h7, h8, c9, h9 int32
	var ia, a3, bE, ib, ic, id, da, ie, ig, db, U, am, ih, dc, ii, a4 int32
	var a5, ij, ik, il, dd, im, bF, bG, in, bH, bI, de, L, G, io, df int32
	var bJ, bK, D, dg, ip, dh, iq, ir, di, a6, bL, dj, dk, is, a7, E int32
	var it, iu, iv, an, iw, ix, ao, dl, iy, dm, iz, iA, iB, iC, iD, bM int32
	var iE, iF, iG, bN, bO, a8, iH, iI, iJ, iK, iL, iM, iN, iO, dn, do int32
	var iP, iQ, dp, iR, iS, iT, iU, iV, iW, iX, bP, iY, iZ, i0, dq, i1 int32
	var ap, dr, i2, a9, i3, i4, i5, ds, bQ, aa, i6, i7, i8, i9, ja, jb int32
	var jc, bR, jd, je, i, j, k, l, n, o, p, q, r, s, t, u int32
	var jf, jg, jh, ji, jj, jk, C, jl, jm, jn int32
	_, _ = i7, ja
	A = 0
	dt = m.G1
	if dt == 2 {
		goto t
	}
	c = l0
	bS = A
	bT = A
	bU = A
	N = A
	O = A
	bV = A
	ba = A
	bb = A
	aq = A
	P = A
	Q = A
u:
	dK = m.G1
	if dK == 2 {
		goto v
	}
	g = A
w:
	dR = m.G1
	if dR == 0 {
		goto x
	}
	R = bS
	H = bT
	ar = bU
	I = bV
y:
	dV = m.G1
	bX = 0
	if base.B2i32(dV == bX)|base.B2i32(g == bX) != 0 {
		goto z
	}
	b3 = ar
A:
	es = m.G1
	if es == 0 {
		goto B
	}
	av = b3
	d = ba
	f = bb
C:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	h = aq
E:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	bq = av
G:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	bu = bq
I:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	e = bu
K:
	ha = m.G1
	if ha == 0 {
		goto L
	}
	cH = O
	x = P
M:
	y = R
	cI = H
	cJ = N
	F = cH
	aj = Q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = m.G1
	if hb == 0 {
		goto O
	}
	aW = cI
	bA = cJ
P:
	hd = m.G1
	if hd == 0 {
		goto Q
	}
	S = aW
	aY = bA
R:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
	c1 = aY
T:
	hO = m.G1
	if hO == 0 {
		goto U
	}
	a0 = c1
V:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	J = a0
X:
	hT = m.G1
	if hT == 0 {
		goto Y
	}
	Z = aj
Z:
	hU = m.G1
	c2 = 0
	if Z&base.B2i32(hU == c2) == c2 {
		goto aa
	}
	al = S
ab:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 8) != 0 {
		goto ac
	}
ad:
	h1 = m.G1
	if h1 == 0 {
		goto ae
	}
	c4 = al
	a1 = J
	K = Z
af:
	h2 = m.G1
	if h2 == 0 {
		goto ag
	}
	z = y
	a2 = c4
ah:
	h3 = m.G1
	if h3 == 0 {
		goto ai
	}
	bE = a2
aj:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 9) != 0 {
		goto ak
	}
	da = z
al:
	ie = m.G1
	if ie == 0 {
		goto am
	}
	db = da
an:
	U = db
	am = bE
b:
	ih = m.G1
	if ih == 0 {
		goto ao
	}
	a4 = c
	a5 = am
ap:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(g == 10) != 0 {
		goto aq
	}
	dd = a4
ar:
	im = m.G1
	if im == 0 {
		goto as
	}
	bI = dd
	de = U
	L = e
	G = a1
at:
	io = m.G1
	if io == 0 {
		goto au
	}
	df = a5
av:
	bJ = bI
	bK = de
	D = df
	dg = F
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip == 0 {
		goto ax
	}
	E = dg
ay:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(g == 11) != 0 {
		goto az
	}
	an = bK
aA:
	iw = m.G1
	ix = m.G1
	if ix != 0 {
		goto aB
	}
	ao = base.B2i32(an != 2)
aC:
	if ao != 0 {
		goto aD
	}
	dl = 1
aE:
	if dl != 0 {
		goto aF
	}
	bQ = ao
	aa = an
aG:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 14) != 0 {
		goto aH
	}
aI:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 15) != 0 {
		goto aJ
	}
aK:
	jc = m.G1
	if jc == 0 {
		goto aL
	}
m:
	je = m.G1
	if je == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 48
	dx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(B)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(B)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c = dy
	bS = dI
	bT = dz
	bU = dJ
	N = dA
	O = dB
	bV = dC
	ba = dD
	bb = dE
	aq = dF
	P = dG
	Q = dH
	goto u
a:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = u
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = t
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 48
	m.StepsLeft = b
	return 0
v:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	g = dQ
	goto w
x:
	dS = m.G0
	bW = dS - 16
	m.G0 = bW
	dT = *(*int32)(unsafe.Add(a, uint32(c+32)))
	dU = *(*int32)(unsafe.Add(a, uint32(c+48)))
	R = 0
	H = dT
	ar = dU
	I = bW
	goto y
z:
	bc = 0
	dW = m.G1
	if dW == 2 {
		goto aN
	}
	bd = ar
	be = 2464
	at = bc
	bY = bc
aO:
	d5 = m.G1
	if d5 == 2 {
		goto aP
	}
	bZ = bc
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
	bf = be
	bg = bY
aS:
	ee = m.G1
	b0 = 0
	if base.B2i32(ee == b0)|base.B2i32(bZ == b0) != 0 {
		goto aT
	}
	b1 = at
aU:
	eh = m.G1
	if eh == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	er = m.G1
	if er == 1 {
		i = c
		j = R
		k = H
		l = ar
		n = N
		o = O
		p = ba
		q = bb
		r = aq
		s = P
		t = Q
		u = 0
		goto a
	}
	b3 = b2
	goto A
aN:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bd = d1
	be = d2
	at = d3
	bY = d4
	goto aO
aW:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bh
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bg
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	b2 = 0
	goto n
aP:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bZ = eb
	goto aQ
aR:
	ed = m.G0
	ab = ed - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = be
	bf = ab + 8
	bg = ab
	goto aS
aT:
	bh = 0
	m.StepsLeft = b - 1
	ef = Fn5753(m, bd, 3410, bh, bf, bh)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aW
	}
	b1 = ef
	goto aU
aV:
	m.G0 = bg + 16
	b2 = b1
	goto n
B:
	et = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b4 = c + 44
	eu = *(*int32)(unsafe.Add(a, uint32(b4)))
	av = b4
	d = eu
	f = et
	goto C
D:
	bi = 0
	ew = m.G1
	if ew == 2 {
		goto aX
	}
	V = d
	b6 = bi
aY:
	eD = m.G1
	if eD == 2 {
		goto aZ
	}
	bj = bi
a0:
	eK = m.G1
	if eK == 0 {
		goto a1
	}
	aw = b6
	b8 = bi
a2:
	eL = m.G1
	if eL == 0 {
		goto a3
	}
	ax = aw
a4:
	eM = m.G1
	b9 = 0
	if base.B2i32(eM == b9)|base.B2i32(bj == b9) != 0 {
		goto a5
	}
	bk = V
a6:
	eP = m.G1
	if eP == 0 {
		goto a7
	}
	ac = bk
	ca = ax
a8:
	eQ = m.G1
	if eQ == 0 {
		goto a9
	}
	bl = ca
ba:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(bj == 1) != 0 {
		goto bb
	}
	cc = ac
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = 1
	e5 = m.G1
	if e5 == ch {
		i = c
		j = R
		k = H
		l = av
		n = N
		o = O
		p = d
		q = f
		r = aq
		s = P
		t = Q
		u = ch
		goto a
	}
	h = bm
	goto E
aX:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b5)))
	eC = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	V = eB
	b6 = eC
	goto aY
o:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cf
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cd
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ce
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 8
	bm = 0
	goto g
aZ:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bj = eJ
	goto a0
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	aw = b7
	b8 = b7 & 32768
	goto a2
a3:
	if b8 != 0 {
		ac = V
		ca = aw
		goto a8
	}
	ax = int32(uint32(aw)>>16) & 15
	goto a4
a5:
	m.StepsLeft = b - 1
	eN = Fn3019(m, V, ax)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		cd = V
		ce = ax
		cf = 0
		goto o
	}
	bk = eN
	goto a6
a7:
	bm = bk
	goto g
a9:
	eR = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	bl = eR
	goto ba
bb:
	m.StepsLeft = b - 1
	eT = Fn3019(m, ac, bl)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eU = m.G1
	if eU == cb {
		cd = ac
		ce = bl
		cf = cb
		goto o
	}
	cc = eT
	goto bc
bd:
	bm = cc
	goto g
F:
	bn = 0
	e7 = m.G1
	if e7 == 2 {
		goto be
	}
	v = f
	ci = bn
	ad = bn
bf:
	ff = m.G1
	if ff == 2 {
		goto bg
	}
	ae = bn
bh:
	fm = m.G1
	if fm != 0 {
		goto bi
	}
	af = base.B2i32(v == 0)
bj:
	fn = m.G1
	if fn == 0 {
		goto bk
	}
	az = af
	aA = ad
bl:
	fo = m.G1
	if aA != 0 {
		goto bm
	}
	cj = 1
bn:
	if cj != 0 {
		goto bo
	}
	W = az
bp:
	ft = m.G1
	fu = m.G1
	if fu != 0 {
		goto bq
	}
	aB = base.B2i32(uint32(W) < 33554432)
br:
	if aB != 0 {
		goto bs
	}
	cm = 1
bt:
	if cm != 0 {
		goto bu
	}
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	aC = W
	aD = aB
bx:
	fA = m.G1
	if aD != 0 {
		goto by
	}
	cp = 1
bz:
	if cp != 0 {
		goto bA
	}
bB:
	fD = m.G1
	if fD == 0 {
		goto bC
	}
	aE = aC
	aF = aD
h:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(ae == 3) != 0 {
		goto bD
	}
bE:
	fG = m.G1
	if fG == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fQ = m.G1
	if fQ == 1 {
		i = c
		j = R
		k = H
		l = av
		n = N
		o = O
		p = d
		q = f
		r = h
		s = P
		t = Q
		u = 2
		goto a
	}
	bq = aJ
	goto G
be:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bo)))
	fd = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	v = fc
	ci = fd
	ad = fe
	goto bf
d:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aI
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = v
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aH
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	aJ = 0
	goto c
bg:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	ae = fl
	goto bh
bi:
	af = ci
	goto bj
bk:
	if af != 0 {
		aE = af
		aF = ad
		goto h
	}
	if v&3 != 0 {
		aE = af
		aF = ad
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if ay&2048 != 0 {
		aE = ay
		aF = ad
		goto h
	}
	az = ay
	aA = base.B2i32(ay&16415 != 16389)
	goto bl
bm:
	cj = fo
	goto bn
bo:
	fp = m.G1
	ck = 0
	if base.B2i32(fp == ck)|base.B2i32(ae == ck) != 0 {
		goto bG
	}
bH:
	fr = m.G1
	if fr != 0 {
		goto bI
	}
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	cl = fs
bJ:
	W = cl
	goto bp
bG:
	m.StepsLeft = b - 1
	Fn5838(m, v)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aG = az
		aH = aA
		aI = 0
		goto d
	}
	goto bH
bI:
	cl = az
	goto bJ
bq:
	aB = aA
	goto br
bs:
	cm = ft
	goto bt
bu:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(ae == 1) != 0 {
		goto bK
	}
bL:
	fx = m.G1
	if fx == 0 {
		goto bM
	}
	goto bv
bK:
	m.StepsLeft = b - 1
	Fn3008(m, v, 1876, 0)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fw = m.G1
	if fw == cn {
		aG = W
		aH = aB
		aI = cn
		goto d
	}
	goto bL
bM:
	aJ = v
	goto c
bw:
	if W&32768 != 0 {
		co = v + 16
		m.StepsLeft = b - 1
		Fn5733(m, co)
		a = m.M
		b = m.StepsLeft
		fz = *(*int32)(unsafe.Add(a, uint32(v)))
		aC = co
		aD = base.B2i32(fz&-33521664 != 32768)
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W & 16809983
	aJ = v
	goto c
by:
	cp = fA
	goto bz
bA:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(ae == 2) != 0 {
		goto bN
	}
bO:
	goto bB
bN:
	m.StepsLeft = b - 1
	Fn5765(m, aC)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		aG = aC
		aH = aD
		aI = 2
		goto d
	}
	goto bO
bC:
	aJ = v
	goto c
bD:
	m.StepsLeft = b - 1
	Fn2379(m, v)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		aG = aE
		aH = aF
		aI = 3
		goto d
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	br = 0
	fS = m.G1
	if fS == 2 {
		goto bP
	}
	w = d
	cq = br
	ag = br
bQ:
	f0 = m.G1
	if f0 == 2 {
		goto bR
	}
	ah = br
bS:
	f7 = m.G1
	if f7 != 0 {
		goto bT
	}
	ai = base.B2i32(w == 0)
bU:
	f8 = m.G1
	if f8 == 0 {
		goto bV
	}
	aL = ai
	aM = ag
bW:
	f9 = m.G1
	if aM != 0 {
		goto bX
	}
	cr = 1
bY:
	if cr != 0 {
		goto bZ
	}
	X = aL
b0:
	ge = m.G1
	gf = m.G1
	if gf != 0 {
		goto b1
	}
	aN = base.B2i32(uint32(X) < 33554432)
b2:
	if aN != 0 {
		goto b3
	}
	cu = 1
b4:
	if cu != 0 {
		goto b5
	}
b6:
	gj = m.G1
	if gj == 0 {
		goto b7
	}
	aO = X
	aP = aN
b8:
	gl = m.G1
	if aP != 0 {
		goto b9
	}
	cx = 1
ca:
	if cx != 0 {
		goto cb
	}
cc:
	gp = m.G1
	if gp == 0 {
		goto cd
	}
	aQ = aO
	aR = aP
i:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(ah == 3) != 0 {
		goto ce
	}
cf:
	gs = m.G1
	if gs == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gC = m.G1
	if gC == 1 {
		i = c
		j = R
		k = H
		l = bq
		n = N
		o = O
		p = d
		q = f
		r = h
		s = P
		t = Q
		u = 3
		goto a
	}
	bu = aV
	goto I
bP:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	fY = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	w = fX
	cq = fY
	ag = fZ
	goto bQ
f:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = aU
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = w
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aT
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	aV = 0
	goto e
bR:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	ah = f6
	goto bS
bT:
	ai = cq
	goto bU
bV:
	if ai != 0 {
		aQ = ai
		aR = ag
		goto i
	}
	if w&3 != 0 {
		aQ = ai
		aR = ag
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK&2048 != 0 {
		aQ = aK
		aR = ag
		goto i
	}
	aL = aK
	aM = base.B2i32(aK&16415 != 16389)
	goto bW
bX:
	cr = f9
	goto bY
bZ:
	ga = m.G1
	cs = 0
	if base.B2i32(ga == cs)|base.B2i32(ah == cs) != 0 {
		goto ch
	}
ci:
	gc = m.G1
	if gc != 0 {
		goto cj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(w)))
	ct = gd
ck:
	X = ct
	goto b0
ch:
	m.StepsLeft = b - 1
	Fn5838(m, w)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		aS = aL
		aT = aM
		aU = 0
		goto f
	}
	goto ci
cj:
	ct = aL
	goto ck
b1:
	aN = aM
	goto b2
b3:
	cu = ge
	goto b4
b5:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(ah == 1) != 0 {
		goto cl
	}
cm:
	gi = m.G1
	if gi == 0 {
		goto cn
	}
	goto b6
cl:
	m.StepsLeft = b - 1
	Fn3008(m, w, 1876, 0)
	a = m.M
	b = m.StepsLeft
	cv = 1
	gh = m.G1
	if gh == cv {
		aS = X
		aT = aN
		aU = cv
		goto f
	}
	goto cm
cn:
	aV = w
	goto e
b7:
	if X&32768 != 0 {
		cw = w + 16
		m.StepsLeft = b - 1
		Fn5733(m, cw)
		a = m.M
		b = m.StepsLeft
		gk = *(*int32)(unsafe.Add(a, uint32(w)))
		aO = cw
		aP = base.B2i32(gk&-33521664 != 32768)
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X & 16809983
	aV = w
	goto e
b9:
	cx = gl
	goto ca
cb:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(ah == 2) != 0 {
		goto co
	}
cp:
	goto cc
co:
	m.StepsLeft = b - 1
	Fn5765(m, aO)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		aS = aO
		aT = aP
		aU = 2
		goto f
	}
	goto cp
cd:
	aV = w
	goto e
ce:
	m.StepsLeft = b - 1
	Fn2379(m, w)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		aS = aQ
		aT = aR
		aU = 3
		goto f
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bv = 0
	gE = m.G1
	if gE == 2 {
		goto cq
	}
	Y = H
	cy = bv
	cz = bv
cr:
	gM = m.G1
	if gM == 2 {
		goto cs
	}
	cA = bv
ct:
	gT = m.G1
	if gT == 0 {
		goto cu
	}
	bx = cy
	by = cz
cv:
	gW = m.G1
	cD = 0
	if base.B2i32(gW == cD)|base.B2i32(cA == cD) != 0 {
		goto cw
	}
	cF = Y
cx:
	gZ = m.G1
	if gZ == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g9 = m.G1
	if g9 == 1 {
		i = c
		j = R
		k = H
		l = bu
		n = N
		o = O
		p = d
		q = f
		r = h
		s = P
		t = Q
		u = 4
		goto a
	}
	e = cG
	goto K
cq:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	gK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	Y = gJ
	cy = gL
	cz = gK
	goto cr
cz:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cE
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	cG = 0
	goto p
cs:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	cA = gS
	goto ct
cu:
	gU = *(*int32)(unsafe.Add(a, _consts[43]))
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cB&8192 != 0 {
		goto cA
	}
	gV = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	cC = gV
cB:
	bx = gU
	by = cC
	goto cv
cA:
	cC = int32(uint32(cB)>>15) & 127
	goto cB
cw:
	cE = 0
	m.StepsLeft = b - 1
	gX = Fn1365(m, Y, bx, cE, by)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto cz
	}
	cF = gX
	goto cx
cy:
	cG = cF
	goto p
L:
	cH = 1
	x = e + 12
	goto M
O:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = 0
	cM = base.B2i32(cK&8192 == cL)
	if cM == cL {
		goto cC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	cN = hc
cD:
	aW = base.B2i32(cN <= y)
	bA = cM
	goto P
cC:
	cN = int32(uint32(cK)>>15) & 127
	goto cD
Q:
	if aW != 0 {
		c4 = aW
		a1 = bA
		K = aj
		goto af
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO&8192 != 0 {
		goto cE
	}
	he = *(*int32)(unsafe.Add(a, uint32(e+20)))
	hf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cP = he
	aX = hf
cF:
	bB = 2
	if aX == 0 {
		ak = bB
		goto j
	}
	if y < 0 {
		goto cG
	}
	if aX <= y {
		ak = bB
		goto j
	}
	cR = y
cH:
	hg = *(*int32)(unsafe.Add(a, uint32(cP+cR<<2)))
	ak = hg
j:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	S = ak
	aY = I + 12
	goto R
cE:
	cP = e + 12
	aX = int32(uint32(cO)>>15) & 127
	goto cF
cG:
	cQ = aX + y
	if 0 <= cQ {
		cR = cQ
		goto cH
	}
	ak = bB
	goto j
S:
	bC = 0
	hi = m.G1
	if hi == 2 {
		goto cI
	}
	aZ = aY
	cT = bC
cJ:
	hp = m.G1
	if hp == 2 {
		goto cK
	}
	cU = bC
cL:
	hw = m.G1
	if hw == 0 {
		goto cM
	}
	T = cT
	cW = bC
cN:
	hx = m.G1
	if hx == 0 {
		goto cO
	}
cP:
	hz = m.G1
	cX = 0
	if base.B2i32(hz == cX)|base.B2i32(cU == cX) != 0 {
		goto cQ
	}
	bD = T
cR:
	hC = m.G1
	if hC == 0 {
		goto cS
	}
cT:
	cY = bD
cU:
	hD = m.G1
	if hD == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hN = m.G1
	if hN == 1 {
		i = c
		j = y
		k = S
		l = e
		n = aY
		o = F
		p = d
		q = f
		r = h
		s = x
		t = aj
		u = 5
		goto a
	}
	c1 = c0
	goto T
cI:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(cS)))
	ho = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aZ = hn
	cT = ho
	goto cJ
cW:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = T
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 8
	c0 = 0
	goto q
cK:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cU = hv
	goto cL
cM:
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	T = cV
	cW = base.B2i32(cV == 0)
	goto cN
cO:
	if cW != 0 {
		goto r
	}
	if T&3 != 0 {
		goto r
	}
	hy = *(*int32)(unsafe.Add(a, uint32(T)))
	if hy&31 == 5 {
		cY = T
		goto cU
	}
r:
	goto cP
cQ:
	m.StepsLeft = b - 1
	hA = Fn4368(m, T, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		goto cW
	}
	bD = hA
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bD
	goto cT
cV:
	c0 = cY
	goto q
U:
	hP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	a0 = hP
	goto V
W:
	m.StepsLeft = b - 1
	hR = Fn5800(m, a0)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		i = c
		j = y
		k = S
		l = e
		n = a0
		o = F
		p = d
		q = f
		r = h
		s = x
		t = aj
		u = 6
		goto a
	}
	J = hR
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	Z = base.B2i32(S == J)
	goto Z
aa:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(g == 7) != 0 {
		goto cX
	}
cY:
	hX = m.G1
	if hX != 0 {
		goto cZ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c3 = hY
c0:
	al = c3
	goto ab
cX:
	m.StepsLeft = b - 1
	Fn1351(m, e, y, J)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		i = c
		j = y
		k = S
		l = e
		n = J
		o = F
		p = d
		q = f
		r = h
		s = x
		t = Z
		u = 7
		goto a
	}
	goto cY
cZ:
	c3 = S
	goto c0
ac:
	m.StepsLeft = b - 1
	Fn4040(m, c, al, F)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		i = c
		j = y
		k = al
		l = e
		n = J
		o = F
		p = d
		q = f
		r = h
		s = x
		t = Z
		u = 8
		goto a
	}
	goto ad
ae:
	y = y + 1
	cI = al
	cJ = J
	F = F + 2
	aj = Z
	goto N
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	z = c5
	a2 = base.B2i32(c5 == 0)
	goto ah
ai:
	if a2 != 0 {
		U = z
		am = a2
		goto b
	}
	c6 = z & 3
	if c6 != 0 {
		U = z
		am = c6
		goto b
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	c7 = h4 & 8
	if c7 != 0 {
		U = z
		am = c7
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h5&12288 != 4096 {
		goto k
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if h6&12288 != 4096 {
		goto k
	}
	c8 = 16
	h7 = *(*int32)(unsafe.Add(a, uint32(e+c8)))
	h8 = *(*int32)(unsafe.Add(a, uint32(z+c8)))
	if h7 != h8 {
		goto k
	}
	c9 = 12
	h9 = *(*int32)(unsafe.Add(a, uint32(e+c9)))
	ia = *(*int32)(unsafe.Add(a, uint32(z+c9)))
	if h9 == ia {
		a3 = 6
		goto c1
	}
k:
	a3 = 0
c1:
	if a3 != 0 {
		U = z
		am = a3
		goto b
	}
	bE = a3
	goto aj
ak:
	m.StepsLeft = b - 1
	ic = Fn1401(m, z, e)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		i = c
		j = z
		k = bE
		l = e
		n = a1
		o = F
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 9
		goto a
	}
	da = ic
	goto al
am:
	ig = *(*int32)(unsafe.Add(a, uint32(c+32)))
	db = ig
	goto an
ao:
	dc = c + 36
	ii = *(*int32)(unsafe.Add(a, uint32(dc)))
	a4 = ii
	a5 = dc
	goto ap
aq:
	m.StepsLeft = b - 1
	ik = Fn1401(m, a4, U)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		i = a4
		j = U
		k = a5
		l = e
		n = a1
		o = F
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 10
		goto a
	}
	dd = ik
	goto ar
as:
	bF = *(*int32)(unsafe.Add(a, uint32(a5)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG&8192 != 0 {
		goto c2
	}
	in = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	bH = in
c3:
	bI = base.B2i32(bH <= 0)
	de = bG
	L = bH
	G = bF
	goto at
c2:
	bH = int32(uint32(bG)>>15) & 127
	goto c3
au:
	if bI != 0 {
		goto m
	}
	df = 0
	goto av
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if dh&8192 != 0 {
		goto c4
	}
	iq = *(*int32)(unsafe.Add(a, uint32(G+20)))
	ir = *(*int32)(unsafe.Add(a, uint32(G+12)))
	di = iq
	a6 = ir
c5:
	bL = 2
	if a6 == 0 {
		a7 = bL
		goto l
	}
	if D < 0 {
		goto c6
	}
	if a6 <= D {
		a7 = bL
		goto l
	}
	dk = D
c7:
	is = *(*int32)(unsafe.Add(a, uint32(di+dk<<2)))
	a7 = is
l:
	E = a7
	goto ay
c4:
	di = G + 12
	a6 = int32(uint32(dh)>>15) & 127
	goto c5
c6:
	dj = a6 + D
	if 0 <= dj {
		dk = dj
		goto c7
	}
	a7 = bL
	goto l
az:
	m.StepsLeft = b - 1
	iu = Fn3034(m, h, E)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		i = bJ
		j = bK
		k = D
		l = L
		n = G
		o = E
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 11
		goto a
	}
	an = iu
	goto aA
aB:
	ao = bJ
	goto aC
aD:
	dl = iw
	goto aE
aF:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(g == 12) != 0 {
		goto c8
	}
	ap = an
c9:
	if ap == 2 {
		goto da
	}
	dr = ap
db:
	i2 = m.G1
	if i2 != 0 {
		goto dc
	}
	a9 = dr
dd:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 13) != 0 {
		goto de
	}
	ds = ap
df:
	bQ = a9
	aa = ds
	goto aG
c8:
	dm = 2
	iz = m.G1
	if iz == dm {
		goto dg
	}
	bN = E
	bO = 0
	a8 = dm
dh:
	iH = m.G1
	iI = m.G1
	if iI == 2 {
		goto di
	}
	dn = 0
dj:
	if base.B2i32(iH == 0)|base.B2i32(dn == 0) != 0 {
		goto dk
	}
	dp = a8
dl:
	iR = m.G1
	if iR == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i1 = m.G1
	if i1 == 1 {
		i = ao
		j = an
		k = D
		l = L
		n = G
		o = E
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 12
		goto a
	}
	ap = dq
	goto c9
dg:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bM)))
	iF = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bN = iF
	bO = iG
	a8 = iE
	goto dh
dn:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = do
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = a8
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bO
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	dq = 0
	goto s
di:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	dn = iO
	goto dj
dk:
	do = 0
	m.StepsLeft = b - 1
	iP = Fn2583(m, a8, bN, bO, do)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dn
	}
	dp = iP
	goto dl
dm:
	dq = dp
	goto s
da:
	dr = E
	goto db
dc:
	a9 = ao
	goto dd
de:
	m.StepsLeft = b - 1
	i4 = Fn5800(m, a9)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		i = a9
		j = ap
		k = D
		l = L
		n = G
		o = E
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 13
		goto a
	}
	ds = i4
	goto df
aH:
	m.StepsLeft = b - 1
	i7 = Fn3049(m, f, aa, 6)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = bQ
		j = aa
		k = D
		l = L
		n = G
		o = E
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 14
		goto a
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	ja = Fn3049(m, d, E, aa)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		i = bQ
		j = aa
		k = D
		l = L
		n = G
		o = E
		p = d
		q = f
		r = h
		s = x
		t = K
		u = 15
		goto a
	}
	goto aK
aL:
	bR = D + 1
	jd = base.B2i32(L != bR)
	if L != bR {
		bJ = jd
		bK = aa
		D = bR
		dg = E
		goto aw
	}
	goto m
aM:
	m.G0 = I + 16
	m.StepsLeft = b
	return 2
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dd, de, df, dg, dh, i, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var bO, d, D, ad, ae, aW, af, o, bP, dr, ds, dt, du, dv, dw, dx int32
	var f, dy, dz, ag, e, dA, dB, dC, bQ, ah, ai, n, K, dD, bR, bS int32
	var aX, dE, dF, aY, bT, dG, aZ, a0, E, aj, dH, bU, bV, dI, dJ, L int32
	var dK, bW, bX, bY, dL, dM, bZ, b0, a1, ak, a2, a3, a4, al, b1, am int32
	var an, ao, b2, b3, b4, b5, c, ap, F, N, dN, G, dO, g, a5, p int32
	var dP, q, H, dQ, b6, dR, h, dS, b7, O, b8, b9, ca, dT, cb, cc int32
	var a6, aq, a7, a8, a9, ar, cd, as, at, ce, cf, au, dU, av, aw, ba int32
	var bb, bc, ax, dV, P, bd, Q, I, R, j, ay, az, be, cg, ch, ci int32
	var S, aA, aB, aC, aD, aE, dW, dX, cj, dY, aF, dZ, d0, aG, aH, aI int32
	var bf, aJ, aK, aL, d1, bg, d2, d3, d4, bh, d5, ck, cl, cm, bi, bj int32
	var cn, co, cp, cq, d6, aM, k, cr, T, r, aN, aO, d7, aP, cs, aQ int32
	var d8, d9, bk, ct, bl, cu, cv, cw, cx, cy, cz, cA, cB, ea, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, eb, U, V, W, J, X, Y, Z int32
	var aa, ab, ac, ec, ed, ee, bm, bn, bo, aR, bp, bq, br, bs, bt, bu int32
	var ef, cM, eg, eh, ei, ej, ek, cN, el, em, bv, cO, en, eo, ep, eq int32
	var er, es, et, cP, eu, ev, aS, ew, bw, bx, ex, cQ, ey, ez, eA, eB int32
	var eC, eD, eE, eF, cR, eG, eH, eI, eJ, eK, by, bz, bA, bB, bC, bD int32
	var bE, aT, bF, bG, eL, cS, eM, eN, eO, eP, eQ, cT, eR, eS, bH, cU int32
	var eT, eU, eV, eW, eX, eY, eZ, cV, e0, e1, aU, e2, bI, bJ, e3, cW int32
	var e4, e5, e6, e7, e8, e9, fa, fb, cX, fc, fd, fe, ff, fg, cY, bK int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, fh, c7, fi, fj, fk, fl, fm, c8 int32
	var fn, fo, bL, c9, fp, fq, fr, fs, ft, fu, fv, da, fw, fx, aV, fy int32
	var bM, bN, fz, db, fA, fB, fC, fD, fE, fF, fG, fH, dc, fI, fJ, fK int32
	var fL, fM, s, t, u, v, w, x, y, z, A, B, fN, fO, fP, fQ int32
	var fR, fS, l, fT, fU, fV int32
	C = 0
	dd = m.G1
	if dd == 2 {
		goto i
	}
	bO = l0
	d = l1
	D = l2
	ad = l3
	ae = C
	aW = C
	af = C
	o = C
	bP = C
j:
	dr = m.G1
	if dr == 2 {
		goto k
	}
	f = C
l:
	dy = m.G1
	if dy == 0 {
		goto m
	}
	ag = bO
	e = bP
n:
	dA = m.G1
	if dA == 0 {
		goto o
	}
	ah = ag
	ai = D
	n = ad
	K = aW
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	aZ = ah
	a0 = ai
	E = ae
	aj = af
r:
	dH = m.G1
	bU = 0
	if base.B2i32(dH == bU)|base.B2i32(f == bU) != 0 {
		goto s
	}
	L = K
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	b5 = aZ
	c = a0
	ap = E
	F = L
	N = aj
v:
	dN = m.G1
	if dN != 0 {
		goto w
	}
	G = base.B2i32(n&1 == 0)
x:
	dO = m.G1
	if dO == 0 {
		goto y
	}
	S = G
	aA = n
	aB = ap
	aC = F
	aD = N
	aE = o
z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	aF = c
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	aG = S
	aH = aF
	aI = aA
	bf = aB
	aJ = aC
	aK = aD
	aL = aE
e:
	d1 = m.G1
	if d1 != 0 {
		goto D
	}
	bg = 0
E:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	bh = aH
G:
	d5 = m.G1
	if d5 == 0 {
		goto H
	}
	ck = aI
	cl = aJ
I:
	cm = aG
	bi = bh
	bj = ck
	cn = bg
	co = cl
	cp = aK
	cq = aL
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
L:
	aM = cm
	k = bi
	cr = bj
	T = cn
	r = co
	aN = cp
	aO = cq
M:
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	cv = aM
	cw = k
	cx = cr
	cy = T
	cz = r
	cA = aN
	cB = aO
O:
	ea = m.G1
	if ea == 0 {
		goto P
	}
Q:
	cC = cv
	cD = d
	cE = cw
	cF = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = f
	cL = e
R:
	eb = m.G1
	if eb == 0 {
		goto S
	}
	U = cC
	V = cD
	W = cE
	J = cF
	X = cG
	Y = cH
	Z = cI
	aa = cJ
	ab = cK
	ac = cL
b:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ab == 3) != 0 {
		goto T
	}
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	bm = U
	bn = V
	bo = W
	aR = J
	bp = X
	bq = Y
	br = Z
	bs = aa
	bt = ab
	bu = ac
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(bt == 4) != 0 {
		goto X
	}
Y:
	eK = m.G1
	if eK == 0 {
		goto Z
	}
	by = bm
	bz = bn
	bA = bo
	bB = aR
	bC = bp
	bD = bq
	bE = br
	aT = bs
	bF = bt
	bG = bu
aa:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(bF == 5) != 0 {
		goto ab
	}
ac:
	fg = m.G1
	if fg == 0 {
		goto ad
	}
	cY = by
	bK = bz
	cZ = bA
	c0 = bB
	c1 = bC
	c2 = bD
	c3 = bE
	c4 = aT
	c5 = bF
	c6 = bG
ae:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c5 == 6) != 0 {
		goto af
	}
ag:
	fM = m.G1
	if fM == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 36
	dh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+24))
	do = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bO = di
	d = dq
	D = dj
	ad = dk
	ae = dl
	aW = dm
	af = dn
	o = do
	bP = dp
	goto j
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = B
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 36
	m.StepsLeft = b
	return 0
k:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	f = dx
	goto l
m:
	dz = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ag = base.B2i32(ad == 0)
	e = dz
	goto n
o:
	if ag != 0 {
		cv = ag
		cw = D
		cx = ad
		cy = ae
		cz = aW
		cA = af
		cB = o
		goto O
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	dC = *(*int32)(unsafe.Add(a, uint32(D)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = base.B2i32(bQ&1 == 0)
	ai = bQ
	n = dB
	K = dC
	goto p
q:
	if ah != 0 {
		b5 = ah
		c = ai
		ap = ae
		F = K
		N = af
		goto v
	}
	bR = ai >> 1
	bS = 32
	aX = *(*int32)(unsafe.Add(a, uint32(K+bS)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if dE&bS != 0 {
		goto ai
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	aY = dF
aj:
	bT = bR<<2 + aY
	dG = *(*int32)(unsafe.Add(a, uint32(bT)))
	aZ = bT
	a0 = aY
	E = dG
	aj = bR
	goto r
ai:
	aY = aX + 12
	goto aj
s:
	bV = 1
	m.StepsLeft = b - 1
	dI = Fn2751(m, bV, 16)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bV {
		s = aZ
		t = d
		u = a0
		v = n
		w = E
		x = K
		y = aj
		z = o
		A = e
		B = 0
		goto a
	}
	L = dI
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(L))) = 8589934594
	bW = 0
	if n&1 == bW {
		ao = bW
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if bX < 4 {
		ao = 1
		goto f
	}
	bY = E + 16
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if dL&32 != 0 {
		goto ak
	}
	bZ = bY
al:
	b0 = bZ + bX - 3
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if ak == 0 {
		am = a1
		an = ak
		goto c
	}
	if a1 != ak {
		am = a1
		an = ak
		goto c
	}
	a2 = b0 + 1
	a3 = 16886103
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if al == 0 {
		am = a4
		an = al
		goto c
	}
	b1 = 1
	if a4 == al {
		a2 = a2 + b1
		a3 = a3 + b1
		goto am
	}
	am = a4
	an = al
c:
	ao = base.B2i32(an-am != 0)
f:
	b2 = 2
	b3 = L + 8
	*(*int32)(unsafe.Add(a, uint32(ao<<(uint(b2)%32)+b3))) = aj
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(b3+(ao^b4)<<(uint(b2)%32)))) = e >> (uint(b4) % 32)
	m.StepsLeft = b
	return 0
ak:
	dM = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = dM
	goto al
w:
	G = b5
	goto x
y:
	if G != 0 {
		av = G
		aw = n
		ba = ap
		bb = F
		bc = N
		ax = o
		goto g
	}
	if c == 0 {
		aG = G
		aH = c
		aI = n
		bf = ap
		aJ = F
		aK = N
		aL = o
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		av = G
		aw = n
		ba = g
		bb = F
		bc = N
		ax = o
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	p = a5 + 12
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	q = 0
	H = c + 8
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP&8192 != 0 {
		goto ao
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	b6 = dQ
ap:
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(b6+dR<<2)))
	dS = base.B2i32(h == 0)
	if h == 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = dS
		ab = f
		ac = e
		goto b
	}
	b7 = h & 3
	if b7 != 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = b7
		ab = f
		ac = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O&31 != 5 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = O
		ab = f
		ac = e
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if b8 < 4 {
		P = p
		bd = h
		Q = g
		I = q
		R = O
		goto h
	}
	b9 = h + 16
	ca = base.B2i32(O&8192 == 0)
	if O&8192 == 0 {
		goto aq
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = dT
ar:
	cc = cb + b8 - 3
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if aq == 0 {
		as = a6
		at = aq
		goto d
	}
	if a6 != aq {
		as = a6
		at = aq
		goto d
	}
	a7 = cc + 1
	a8 = 16886103
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ar == 0 {
		as = a9
		at = ar
		goto d
	}
	cd = 1
	if a9 == ar {
		a7 = a7 + cd
		a8 = a8 + cd
		goto as
	}
	as = a9
	at = ar
d:
	ce = at - as
	if ce != 0 {
		P = p
		bd = ce
		Q = g
		I = q
		R = ca
		goto h
	}
	cf = H + 4
	au = q + 1
	dU = base.B2i32(g != au)
	if g != au {
		q = au
		H = cf
		goto an
	}
	av = p
	aw = dU
	ba = g
	bb = au
	bc = cf
	ax = ca
g:
	if c == 0 {
		aG = av
		aH = c
		aI = aw
		bf = ba
		aJ = bb
		aK = bc
		aL = ax
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av
	bd = aw
	Q = dV
	I = -1
	R = ax
h:
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(Q) < uint32(j) {
		aM = P
		k = c
		cr = bd
		T = Q
		r = I
		aN = j
		aO = R
		goto M
	}
	if j == 0 {
		goto at
	}
	ay = j << 1
	if 1073741824 <= uint32(ay) {
		bm = P
		bn = d
		bo = c
		aR = ay
		bp = Q
		bq = I
		br = j
		bs = R
		bt = f
		bu = e
		goto W
	}
	az = j << 3
	be = az + 8
	if uint32(be) < uint32(az) {
		by = P
		bz = d
		bA = c
		bB = ay
		bC = be
		bD = I
		bE = j
		aT = az
		bF = f
		bG = e
		goto aa
	}
	cg = ay
	ch = be
	ci = az
au:
	S = j<<2 + 8
	aA = cg
	aB = ch
	aC = I
	aD = j
	aE = ci
	goto z
ao:
	b6 = p
	goto ap
aq:
	cb = b9
	goto ar
at:
	cg = 1
	ch = 12
	ci = R
	goto au
A:
	m.StepsLeft = b - 1
	dX = Fn2883(m, c, aB, S)
	a = m.M
	b = m.StepsLeft
	cj = 1
	dY = m.G1
	if dY == cj {
		s = S
		t = d
		u = c
		v = aA
		w = aB
		x = aC
		y = aD
		z = aE
		A = e
		B = cj
		goto a
	}
	aF = dX
	goto B
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	cm = S
	bi = aF
	bj = aA
	cn = d0
	co = aC
	cp = aD
	cq = aE
	goto J
D:
	bg = bf
	goto E
F:
	m.StepsLeft = b - 1
	d3 = Fn2883(m, 0, 12, 8)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		s = aG
		t = d
		u = aH
		v = aI
		w = bg
		x = aJ
		y = aK
		z = aL
		A = e
		B = 2
		goto a
	}
	bh = d3
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	ck = 1
	cl = -1
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = bj
	goto L
N:
	aP = k + 8
	cs = 1
	aQ = e >> (uint(cs) % 32)
	*(*int32)(unsafe.Add(a, uint32(aP+T<<2))) = aQ
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d8 + cs
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if r < 0 {
		cC = aM
		cD = d
		cE = k
		cF = aP
		cG = T
		cH = r
		cI = aN
		cJ = aO
		cK = f
		cL = aQ
		goto R
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = d9 + (r ^ -1)
	if 1073741824 <= uint32(bk) {
		cY = aM
		bK = bk
		cZ = k
		c0 = aP
		c1 = T
		c2 = r
		c3 = aN
		c4 = aO
		c5 = f
		c6 = aQ
		goto ae
	}
	ct = 2
	bl = aP + r<<(uint(ct)%32)
	cu = bk << (uint(ct) % 32)
	if cu != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(bl))) = aQ
	m.StepsLeft = b
	return 0
av:
	base.MemoryCopy(m, bl+4, bl, cu)
	goto aw
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto Q
S:
	m.StepsLeft = b
	return 0
T:
	m.StepsLeft = b - 1
	Fn2272(m, J, 5)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		s = U
		t = V
		u = W
		v = J
		w = X
		x = Y
		y = Z
		z = aa
		A = ac
		B = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cM = 0
	eg = m.G1
	if eg == 2 {
		goto ax
	}
	bv = aR
	cO = cM
ay:
	en = m.G1
	if en == 2 {
		goto az
	}
	cP = cM
aA:
	eu = m.G1
	if eu == 0 {
		goto aB
	}
	bw = bv
	bx = cO
aC:
	ex = m.G1
	cQ = 0
	if base.B2i32(ex == cQ)|base.B2i32(cP == cQ) != 0 {
		goto aD
	}
aE:
	ez = m.G1
	if ez == 0 {
		goto aF
	}
aG:
	eJ = m.G1
	if eJ == 1 {
		s = bm
		t = bn
		u = bo
		v = aR
		w = bp
		x = bq
		y = br
		z = bs
		A = bu
		B = 4
		goto a
	}
	goto Y
ax:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(cN)))
	em = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	bv = el
	cO = em
	goto ay
aH:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bw
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bx
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	goto aG
az:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cP = et
	goto aA
aB:
	ev = m.G0
	aS = ev - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = bv
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 4
	ew = *(*int32)(unsafe.Add(a, _consts[20]))
	bw = ew
	bx = aS
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2269(m, bw, 16928276, bx)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cS = 0
	eM = m.G1
	if eM == 2 {
		goto aI
	}
	bH = aT
	cU = cS
aJ:
	eT = m.G1
	if eT == 2 {
		goto aK
	}
	cV = cS
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	bI = bH
	bJ = cU
aN:
	e3 = m.G1
	cW = 0
	if base.B2i32(e3 == cW)|base.B2i32(cV == cW) != 0 {
		goto aO
	}
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
aR:
	ff = m.G1
	if ff == 1 {
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = bE
		z = aT
		A = bG
		B = 5
		goto a
	}
	goto ac
aI:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(cT)))
	eS = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bH = eR
	cU = eS
	goto aJ
aS:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bI
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = bJ
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto aR
aK:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cV = eZ
	goto aL
aM:
	e1 = m.G0
	aU = e1 - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = bH
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 8
	e2 = *(*int32)(unsafe.Add(a, _consts[20]))
	bI = e2
	bJ = aU
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2269(m, bI, 16928232, bJ)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c7 = 0
	fi = m.G1
	if fi == 2 {
		goto aT
	}
	bL = 4
	c9 = c7
aU:
	fp = m.G1
	if fp == 2 {
		goto aV
	}
	da = c7
aW:
	fw = m.G1
	if fw == 0 {
		goto aX
	}
	bM = bL
	bN = c9
aY:
	fz = m.G1
	db = 0
	if base.B2i32(fz == db)|base.B2i32(da == db) != 0 {
		goto aZ
	}
a0:
	fB = m.G1
	if fB == 0 {
		goto a1
	}
a2:
	fL = m.G1
	if fL == 1 {
		s = cY
		t = bK
		u = cZ
		v = c0
		w = c1
		x = c2
		y = c3
		z = c4
		A = c6
		B = 6
		goto a
	}
	goto ag
aT:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(c8)))
	fo = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bL = fn
	c9 = fo
	goto aU
a3:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bM
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bN
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	goto a2
aV:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	da = fv
	goto aW
aX:
	fx = m.G0
	aV = fx - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV))) = bL
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bK
	fy = *(*int32)(unsafe.Add(a, _consts[20]))
	bM = fy
	bN = aV
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2269(m, bM, 16928276, bN)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, dE, dF, dG, dH, dI, z, dJ, dK, dL, dM, dN, dO, Y, Z, I int32
	var c, bP, bQ, dP, dQ, dR, dS, dT, dU, dV, d, dW, dX, aa, q, ab int32
	var dY, bR, dZ, d0, a3, d1, bS, ac, e, d2, J, d3, A, d4, d5, ad int32
	var f, d6, d7, bT, ae, d8, bU, bV, a4, a5, d9, af, ea, eb, ec, ed int32
	var ee, K, ef, eg, eh, ei, ej, B, ag, bW, bX, bY, ek, el, em, en int32
	var eo, ep, eq, a6, er, es, x, bZ, L, ah, ai, et, b0, eu, ev, N int32
	var ew, a7, ex, a8, aj, ey, ez, b1, ak, b2, eA, a9, eB, eC, ba, eD int32
	var b3, b4, b5, eE, b6, b7, b8, eF, eG, eH, eI, eJ, eK, O, eL, eM int32
	var eN, b9, ca, eO, al, eP, eQ, cb, am, r, eR, bb, eS, cc, bc, eT int32
	var cd, eU, an, P, eV, ce, eW, eX, eY, eZ, e0, bd, e1, e2, e3, Q int32
	var be, cf, e4, e5, e6, e7, e8, e9, fa, cg, fb, R, fc, ch, ci, fd int32
	var fe, ao, ff, cj, fg, fh, ap, fi, fj, fk, fl, fm, fn, bf, fo, fp int32
	var fq, bg, fr, aq, fs, ck, cl, g, ft, fu, cm, cn, fv, fw, ar, fx int32
	var co, fy, fz, fA, fB, fC, bh, fD, fE, fF, S, bi, cp, fG, fH, fI int32
	var fJ, fK, fL, fM, cq, fN, T, fO, cr, cs, fP, fQ, as, fR, ct, fS int32
	var fT, at, fU, fV, fW, fX, fY, fZ, bj, f0, f1, f2, bk, f3, au, f4 int32
	var f5, f6, cu, C, s, f7, U, f8, f9, ga, gb, gc, gd, av, ge, gf int32
	var gg, gh, aw, bl, bm, bn, gi, gj, gk, gl, gm, gn, gp, gq, cv, cw int32
	var gr, gs, cx, gt, gu, gv, gw, gx, gy, gz, ax, gA, gB, gC, cy, gD int32
	var V, gE, cz, cA, cB, bo, W, t, gF, gG, ay, gH, az, gI, cC, gJ int32
	var aA, aB, gK, bp, gL, gM, gN, gO, gP, D, gQ, gR, gS, gT, gU, gV int32
	var bq, aC, aD, aE, cD, cE, gW, gX, gY, gZ, g0, g1, g2, br, g3, g4 int32
	var bs, cF, g5, g6, g7, aF, aG, bt, g8, cG, cH, g9, ha, u, hb, hc int32
	var cI, aH, aI, bu, hd, cJ, cK, cL, he, cM, cN, cO, cP, hf, cQ, hg int32
	var hh, cR, cS, cT, cU, hi, hj, hk, hl, hm, hn, E, ho, hp, hq, cV int32
	var hr, h, hs, ht, cW, cX, cY, cZ, c0, hu, c1, hv, aJ, aK, hw, bv int32
	var hx, hy, hz, hA, hB, F, hC, hD, hE, hF, hG, hH, bw, aL, aM, aN int32
	var c2, c3, hI, hJ, hK, hL, hM, hN, hO, bx, hP, hQ, by, c4, hR, hS int32
	var hT, aO, aP, bz, hU, c5, c6, hV, hW, v, hX, hY, c7, aQ, aR, bA int32
	var hZ, c8, c9, da, h0, db, dc, dd, de, h1, df, h2, h3, dg, dh, di int32
	var dj, h4, h5, h6, h7, h8, h9, G, ia, ib, ic, dk, id, o, ie, ig int32
	var dl, ih, bB, dm, bC, aS, ii, ij, y, w, ik, dn, do, il, dp, bD int32
	var bE, im, in, aT, io, ip, iq, bF, aU, aV, ir, is, aW, it, iu, iv int32
	var dq, bG, dr, iw, bH, ix, iy, iz, iA, iB, aX, iC, iD, iE, iF, bI int32
	var p, ds, dt, iG, iH, iI, iJ, iK, iL, iM, bJ, iN, iO, du, aY, X int32
	var iP, iQ, dv, iR, bK, aZ, a0, iS, dw, iT, iU, bL, iV, bM, dx, iW int32
	var iX, dy, bN, dz, iY, iZ, i0, bO, i1, dA, i2, i3, dB, dC, dD, i4 int32
	var i5, i6, i7, i8, i9, a1, ja, jb, jc, jd, je, i, j, k, l, n int32
	var jf, jg, jh, ji, jj, jk, H, jl, jm, jn int32
	a2 = 0
	dE = m.G1
	if dE == 2 {
		goto y
	}
	Y = l0
	Z = l1
	I = l2
	c = l3
	bP = a2
	bQ = a2
z:
	dP = m.G1
	if dP == 2 {
		goto A
	}
	d = a2
B:
	dW = m.G1
	if dW == 0 {
		goto C
	}
	q = bP
	ab = bQ
D:
	dY = m.G1
	bR = 0
	if base.B2i32(dY == bR)|base.B2i32(d == bR) != 0 {
		goto E
	}
	a3 = Y
F:
	d1 = m.G1
	if d1 == 0 {
		goto G
	}
	ac = Z
	e = ab
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	ad = a3
	f = ac
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	a5 = ad
L:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	al = a5
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	cb = f
P:
	am = al
	r = cb
e:
	eR = m.G1
	if eR != 0 {
		goto Q
	}
	bb = base.B2i32(r != 2)
R:
	eS = m.G1
	if eS == 0 {
		goto S
	}
	an = bb
	P = r
T:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
	aq = an
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	cl = aq
	g = P
X:
	ft = m.G1
	if ft == 0 {
		goto Y
	}
	ar = cl
Z:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	au = ar
ab:
	f4 = m.G1
	if f4 == 0 {
		goto ac
	}
	C = au
	s = g
c:
	f7 = m.G1
	if f7 != 0 {
		goto ad
	}
	U = q + 12
ae:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	V = c
ag:
	gE = m.G1
	if gE != 0 {
		goto ah
	}
	if V == 10 {
		dq = U
		bG = s
		dr = V
		goto ai
	}
	cz = V & -3
	cA = cz
	cB = base.B2i32(cz == 0)
aj:
	bo = cA
	W = V
	t = cB
m:
	gF = m.G1
	if gF == 0 {
		goto ak
	}
	ay = bo
al:
	gH = m.G1
	if gH == 0 {
		goto am
	}
	az = ay
an:
	gI = m.G1
	if gI == 0 {
		goto ao
	}
	aA = az
	aB = W
ap:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
	h = aB
ar:
	hs = m.G1
	if hs == 0 {
		goto as
	}
	cZ = aA
	c0 = h
at:
	hu = m.G1
	if hu == 0 {
		goto au
	}
	aJ = cZ
	aK = c0
av:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	o = aK
ax:
	ie = m.G1
	if ie == 0 {
		goto ay
	}
	dm = aJ
az:
	bC = dm
	aS = o
aA:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(d == 7) != 0 {
		goto aB
	}
aC:
	y = bC
	w = aS
b:
	ik = m.G1
	if ik == 0 {
		goto aD
	}
aE:
	dn = y
	do = w
aF:
	il = m.G1
	if il == 0 {
		goto aG
	}
	dp = dn
	bD = t
	bE = do
aH:
	im = m.G1
	if im == 0 {
		goto aI
	}
	aT = dp
aJ:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 8) != 0 {
		goto aK
	}
aL:
	iq = m.G1
	if iq == 0 {
		goto aM
	}
	bF = aT
	aU = bD
	aV = bE
n:
	ir = m.G1
	if ir == 0 {
		goto aN
	}
	aW = bF
aO:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 9) != 0 {
		goto aP
	}
aQ:
	iv = m.G1
	if iv == 0 {
		goto aR
	}
	dq = aW
	bG = aU
	dr = aV
ai:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 10) != 0 {
		goto aS
	}
aT:
	je = m.G1
	if je == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 24
	dI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = dJ
	Z = dO
	I = dK
	c = dL
	bP = dM
	bQ = dN
	goto z
a:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = n
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = l
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 24
	m.StepsLeft = b
	return 0
A:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	d = dV
	goto B
C:
	dX = m.G0
	aa = dX - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 10
	q = aa
	ab = aa + 8
	goto D
E:
	m.StepsLeft = b - 1
	dZ = Fn4296(m, Y, Z, I, c, ab)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		i = Y
		j = Z
		k = c
		l = ab
		n = 0
		goto a
	}
	a3 = dZ
	goto F
G:
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = bS
	e = base.B2i32(bS == 10)
	goto H
I:
	if e == 0 {
		goto aV
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a3) < 2 {
		A = J
		goto o
	}
	d3 = base.B2i32(J == 2)
	if J == 2 {
		dp = d3
		bD = J
		bE = c
		goto aH
	}
	A = J
o:
	d4 = base.B2i32(A == 1)
	if A == 1 {
		bF = d4
		aU = A
		aV = c
		goto n
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ad = d5 & 32
	f = A
	goto J
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	A = ac
	goto o
K:
	if ad != 0 {
		a4 = ad
		goto p
	}
	d7 = base.B2i32(f == 0)
	if f == 0 {
		am = d7
		r = f
		goto e
	}
	bT = f & 3
	if bT != 0 {
		am = bT
		r = f
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d8 = *(*int32)(unsafe.Add(a, _consts[13]))
	if ae == d8 {
		a4 = ae
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	bV = base.B2i32(bU == ae)
	if bU == ae {
		am = bV
		r = f
		goto e
	}
	a4 = bV
p:
	a5 = a4
	goto L
M:
	af = 0
	ea = m.G1
	if ea == 2 {
		goto aW
	}
	B = f
	ag = 1
	bW = af
	bX = af
	bY = af
aX:
	ek = m.G1
	if ek == 2 {
		goto aY
	}
	a6 = af
aZ:
	er = m.G1
	if er == 0 {
		goto a0
	}
	L = bW
	ah = bX
	ai = bY
a1:
	et = m.G1
	b0 = 0
	if base.B2i32(et == b0)|base.B2i32(a6 == b0) != 0 {
		goto a2
	}
	N = ah
a3:
	ew = m.G1
	if ew != 0 {
		goto a4
	}
	a7 = base.B2i32(N == 0)
a5:
	ex = m.G1
	if ex == 0 {
		goto a6
	}
	b2 = N
a7:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(a6 == 1) != 0 {
		goto a8
	}
	ba = B
a9:
	eD = m.G1
	if eD != 0 {
		goto ba
	}
	if ba&-3 != 0 {
		goto bb
	}
	b3 = 0
bc:
	b4 = b3
bd:
	b5 = b4
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ca = 1
	eO = m.G1
	if eO == ca {
		i = a5
		j = f
		k = c
		l = e
		n = ca
		goto a
	}
	al = b9
	goto N
aW:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	eg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(K)+4))
	B = ef
	ag = ej
	bW = eg
	bX = eh
	bY = ei
	goto aX
r:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = b8
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b7
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	b9 = 0
	goto q
aY:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	a6 = eq
	goto aZ
a0:
	es = m.G0
	x = es - 32
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 303130
	L = x
	ah = bZ
	ai = x + 8
	goto a1
a2:
	m.StepsLeft = b - 1
	eu = Fn6898(m, ah, B, 140, ai)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		b6 = ah
		b7 = ai
		b8 = 0
		goto r
	}
	N = eu
	goto a3
a4:
	a7 = ai
	goto a5
a6:
	if a7 != 0 {
		ak = N
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if a8 == 0 {
		ak = a8
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ey&15 != 1 {
		ak = aj
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if ez != 2658 {
		ak = aj
		goto d
	}
	if B == ag {
		goto bg
	}
	b1 = 0
bh:
	b5 = b1
	goto be
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	b2 = ak
	goto a7
bg:
	b1 = 6
	goto bh
a8:
	a9 = 1
	m.StepsLeft = b - 1
	eB = Fn6899(m, B, 140, a9, L)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == a9 {
		b6 = b2
		b7 = a7
		b8 = a9
		goto r
	}
	ba = eB
	goto a9
ba:
	b4 = ba
	goto bd
bb:
	b3 = 6
	goto bc
bf:
	m.G0 = L + 32
	b9 = b5
	goto q
O:
	if al != 0 {
		bF = al
		aU = f
		aV = c
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = eQ
	goto P
Q:
	bb = am
	goto R
S:
	if bb == 0 {
		goto bi
	}
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bc
	eT = base.B2i32(r&bc == 0)
	if r&bc == 0 {
		cl = eT
		g = r
		goto X
	}
	cd = r
bj:
	eU = *(*int32)(unsafe.Add(a, _consts[19]))
	an = eU
	P = cd
	goto T
bi:
	cc = 3
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	cd = cc
	goto bj
U:
	ce = 0
	eW = m.G1
	if eW == 2 {
		goto bk
	}
	Q = an
	be = 60
	cf = ce
bl:
	e4 = m.G1
	if e4 == 2 {
		goto bm
	}
	cg = ce
bn:
	fb = m.G1
	if fb == 0 {
		goto bo
	}
	R = cf
bp:
	fc = m.G1
	ch = 0
	if base.B2i32(fc == ch)|base.B2i32(cg == ch) != 0 {
		goto bq
	}
	ao = Q
br:
	ff = m.G1
	if ff == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fr = m.G1
	if fr == 1 {
		i = an
		j = P
		k = c
		l = e
		n = 2
		goto a
	}
	aq = bg
	goto V
bk:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	Q = e1
	be = e2
	cf = e3
	goto bl
bt:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ci
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Q
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = R
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	bg = 0
	goto f
bm:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cg = fa
	goto bn
bo:
	if Q != 0 {
		R = 0
		goto bp
	}
	bg = 1
	goto f
bq:
	ci = 0
	m.StepsLeft = b - 1
	fd = Fn6892(m, Q, be, ci)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bt
	}
	ao = fd
	goto br
bs:
	if ao == 0 {
		ap = R
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if cj == 0 {
		ap = R
		goto g
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if fg&15 == 7 {
		ap = R
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(uint32(fh)>>20) & 1
g:
	bg = ap
	goto f
W:
	ck = base.B2i32(aq == 0)
	if aq == 0 {
		C = ck
		s = P
		goto c
	}
	bo = ck
	W = c
	t = int32(uint32(P) >> 31)
	goto m
Y:
	fu = base.B2i32(g == 0)
	if g == 0 {
		C = fu
		s = g
		goto c
	}
	cm = g & 2
	if cm != 0 {
		C = cm
		s = g
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	fv = base.B2i32(cn&31 != 10)
	if cn&31 != 10 {
		C = fv
		s = g
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, _consts[19]))
	ar = fw
	goto Z
aa:
	co = 0
	fy = m.G1
	if fy == 2 {
		goto bu
	}
	S = ar
	bi = 60
	cp = co
bv:
	fG = m.G1
	if fG == 2 {
		goto bw
	}
	cq = co
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	T = cp
bz:
	fO = m.G1
	cr = 0
	if base.B2i32(fO == cr)|base.B2i32(cq == cr) != 0 {
		goto bA
	}
	as = S
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f3 = m.G1
	if f3 == 1 {
		i = ar
		j = g
		k = c
		l = e
		n = 3
		goto a
	}
	au = bk
	goto ab
bu:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bh)))
	fE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	S = fD
	bi = fE
	cp = fF
	goto bv
bD:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cs
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = S
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = T
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	bk = 0
	goto h
bw:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cq = fM
	goto bx
by:
	if S != 0 {
		T = 0
		goto bz
	}
	bk = 1
	goto h
bA:
	cs = 0
	m.StepsLeft = b - 1
	fP = Fn6892(m, S, bi, cs)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bD
	}
	as = fP
	goto bB
bC:
	if as == 0 {
		at = T
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if ct == 0 {
		at = T
		goto i
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if fS&15 == 7 {
		at = T
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	at = int32(uint32(fT)>>20) & 1
i:
	bk = at
	goto h
ac:
	f5 = base.B2i32(au == 0)
	if au == 0 {
		C = f5
		s = g
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = int32(uint32(f6^-1) >> 13)
	bo = cu
	W = c
	t = cu & 1
	goto m
ad:
	U = C
	goto ae
af:
	f9 = m.G1
	if f9 == 2 {
		goto bE
	}
	aw = s
	bl = 62
	bm = 1
	bn = U
bF:
	gi = m.G1
	gj = m.G1
	if gj == 2 {
		goto bG
	}
	cv = 0
bH:
	if base.B2i32(gi == 0)|base.B2i32(cv == 0) != 0 {
		goto bI
	}
	cx = aw
bJ:
	gt = m.G1
	if gt == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gD = m.G1
	if gD == 1 {
		i = U
		j = s
		k = c
		l = e
		n = 4
		goto a
	}
	V = cy
	goto ag
bE:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(av)))
	gf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = ge
	bl = gf
	bm = gg
	bn = gh
	goto bF
bL:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = cw
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bn
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	cy = 0
	goto s
bG:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cv = gq
	goto bH
bI:
	cw = 0
	m.StepsLeft = b - 1
	gr = Fn6911(m, aw, bl, bm, bn, 10, cw)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto bL
	}
	cx = gr
	goto bJ
bK:
	cy = cx
	goto s
ah:
	cA = U
	cB = s
	goto aj
ak:
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = base.B2i32(gG != 2)
	goto al
am:
	if ay != 0 {
		dn = ay
		do = W
		goto aF
	}
	az = base.B2i32(t == 0)
	goto an
ao:
	if az != 0 {
		cZ = az
		c0 = W
		goto at
	}
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cC
	gJ = *(*int32)(unsafe.Add(a, _consts[63]))
	aA = cC
	aB = gJ
	goto ap
aq:
	bp = 0
	gL = m.G1
	if gL == 2 {
		goto bM
	}
	bq = aA
	aC = aB
	aD = 4
	aE = 20
	cD = bp
	cE = bp
bN:
	gW = m.G1
	if gW == 2 {
		goto bO
	}
	br = bp
bP:
	g3 = m.G1
	if g3 == 0 {
		goto bQ
	}
	aF = bq
	aG = cD
	bt = cE
bR:
	g8 = m.G1
	cG = 0
	if base.B2i32(g8 == cG)|base.B2i32(br == cG) != 0 {
		goto bS
	}
	u = aF
bT:
	hb = m.G1
	hc = m.G1
	if hc != 0 {
		goto bU
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if u&3 != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if aH&31 != 26 {
		goto j
	}
	if aH&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH & -131078
	cK = aH
	cL = cI
bV:
	he = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	cM = cK
	cN = cL
	cO = base.B2i32(he&64 == 0)
bW:
	if cO != 0 {
		goto bX
	}
	cP = 1
bY:
	if cP != 0 {
		goto bZ
	}
b0:
	hh = m.G1
	if hh == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hr = m.G1
	if hr == 1 {
		i = aA
		j = t
		k = aB
		l = e
		n = 5
		goto a
	}
	h = cV
	goto ar
bM:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 24
	gP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	gR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bq = gQ
	aC = gV
	aD = gR
	aE = gS
	cD = gT
	cE = gU
	goto bN
u:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cU
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bt
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	cV = 0
	goto t
bO:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	br = g2
	goto bP
bQ:
	g4 = m.G0
	bs = g4 - 16
	m.G0 = bs
	cF = 12
	g5 = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+cF)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+328)))
	aF = g7
	aG = bs
	bt = bs + cF
	goto bR
bS:
	cH = 1
	m.StepsLeft = b - 1
	g9 = Fn2736(m, aF, aC, aD, cH, aE, bt)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cH {
		cR = aF
		cS = aD
		cT = aE
		cU = 0
		goto u
	}
	u = g9
	goto bT
bU:
	cM = aD
	cN = aE
	cO = aC
	goto bW
j:
	aI = int32(uint32(cI-12) >> 2)
	bu = 127
	hd = base.B2i32(uint32(aI) < uint32(bu))
	if uint32(aI) < uint32(bu) {
		goto b2
	}
	cJ = bu
b3:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = cJ<<19 | 1610612736
	cK = hd
	cL = aI
	goto bV
b2:
	cJ = aI
	goto b3
bX:
	cP = hb
	goto bY
bZ:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(br == 1) != 0 {
		goto b4
	}
b5:
	goto b0
b4:
	m.StepsLeft = b - 1
	Fn2737(m, u)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hg = m.G1
	if hg == cQ {
		cR = u
		cS = cM
		cT = cN
		cU = cQ
		goto u
	}
	goto b5
b1:
	m.G0 = aG + 16
	cV = u
	goto t
as:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = -4503599627370496
	ht = base.B2i32(h == 0)
	if h == 0 {
		y = ht
		w = h
		goto b
	}
	cW = h & 3
	if cW != 0 {
		y = cW
		w = h
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cY = base.B2i32(cX&8 == 0)
	if cX&8 == 0 {
		bC = cY
		aS = h
		goto aA
	}
	y = cY
	w = h
	goto b
au:
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c1
	hv = *(*int32)(unsafe.Add(a, _consts[63]))
	aJ = c1
	aK = hv
	goto av
aw:
	bv = 0
	hx = m.G1
	if hx == 2 {
		goto b6
	}
	bw = aJ
	aL = aK
	aM = 4
	aN = 20
	c2 = bv
	c3 = bv
b7:
	hI = m.G1
	if hI == 2 {
		goto b8
	}
	bx = bv
b9:
	hP = m.G1
	if hP == 0 {
		goto ca
	}
	aO = bw
	aP = c2
	bz = c3
cb:
	hU = m.G1
	c5 = 0
	if base.B2i32(hU == c5)|base.B2i32(bx == c5) != 0 {
		goto cc
	}
	v = aO
cd:
	hX = m.G1
	hY = m.G1
	if hY != 0 {
		goto ce
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if v&3 != 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ&31 != 26 {
		goto k
	}
	if aQ&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ & -131078
	c9 = aQ
	da = c7
cf:
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	db = c9
	dc = da
	dd = base.B2i32(h0&64 == 0)
cg:
	if dd != 0 {
		goto ch
	}
	de = 1
ci:
	if de != 0 {
		goto cj
	}
ck:
	h3 = m.G1
	if h3 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	id = m.G1
	if id == 1 {
		i = aJ
		j = t
		k = aK
		l = e
		n = 6
		goto a
	}
	o = dk
	goto ax
b6:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 24
	hB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(F)))
	hD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bw = hC
	aL = hH
	aM = hD
	aN = hE
	c2 = hF
	c3 = hG
	goto b7
w:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dj
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bz
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 24
	dk = 0
	goto v
b8:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	bx = hO
	goto b9
ca:
	hQ = m.G0
	by = hQ - 16
	m.G0 = by
	c4 = 12
	hR = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR+c4)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS+328)))
	aO = hT
	aP = by
	bz = by + c4
	goto cb
cc:
	c6 = 1
	m.StepsLeft = b - 1
	hV = Fn2736(m, aO, aL, aM, c6, aN, bz)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == c6 {
		dg = aO
		dh = aM
		di = aN
		dj = 0
		goto w
	}
	v = hV
	goto cd
ce:
	db = aM
	dc = aN
	dd = aL
	goto cg
k:
	aR = int32(uint32(c7-12) >> 2)
	bA = 127
	hZ = base.B2i32(uint32(aR) < uint32(bA))
	if uint32(aR) < uint32(bA) {
		goto cm
	}
	c8 = bA
cn:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = c8<<19 | 1610612736
	c9 = hZ
	da = aR
	goto cf
cm:
	c8 = aR
	goto cn
ch:
	de = hX
	goto ci
cj:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bx == 1) != 0 {
		goto co
	}
cp:
	goto ck
co:
	m.StepsLeft = b - 1
	Fn2737(m, v)
	a = m.M
	b = m.StepsLeft
	df = 1
	h2 = m.G1
	if h2 == df {
		dg = v
		dh = db
		di = dc
		dj = df
		goto w
	}
	goto cp
cl:
	m.G0 = aP + 16
	dk = v
	goto v
ay:
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 9218868437227405312
	ig = base.B2i32(o == 0)
	if o == 0 {
		y = ig
		w = o
		goto b
	}
	dl = o & 3
	if dl != 0 {
		y = dl
		w = o
		goto b
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bB = ih & 8
	if bB != 0 {
		y = bB
		w = o
		goto b
	}
	dm = bB
	goto az
aB:
	m.StepsLeft = b - 1
	Fn6705(m, aS)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		i = bC
		j = t
		k = aS
		l = e
		n = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	goto aE
aG:
	m.G0 = q + 16
	m.StepsLeft = b
	return t
aI:
	in = *(*int32)(unsafe.Add(a, _consts[33]))
	aT = in
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2269(m, aT, 16884639, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		i = aT
		j = bD
		k = bE
		l = e
		n = 8
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	is = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = is
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2269(m, aW, 16920485, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		i = aW
		j = aU
		k = aV
		l = e
		n = 9
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bH = 0
	ix = m.G1
	if ix == 2 {
		goto cq
	}
	bI = bG
	p = 1
	ds = bH
	dt = bH
cr:
	iG = m.G1
	if iG == 2 {
		goto cs
	}
	bJ = bH
ct:
	iN = m.G1
	if iN == 0 {
		goto cu
	}
	aY = ds
	X = dt
cv:
	iP = m.G1
	if iP == 0 {
		goto cw
	}
	a0 = aY
cx:
	iS = m.G1
	dw = 0
	if base.B2i32(iS == dw)|base.B2i32(bJ == dw) != 0 {
		goto cy
	}
	bL = p
cz:
	iV = m.G1
	if iV == 0 {
		bN = bL
		dz = a0
		goto cA
	}
	bM = bL
	dx = a0
cB:
	iW = m.G1
	if iW == 0 {
		goto cC
	}
	dy = bM
cD:
	bN = dy
	dz = dx
cA:
	iY = m.G1
	if iY == 0 {
		goto cE
	}
	bO = dz
cF:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(bJ == 1) != 0 {
		goto cG
	}
cH:
	i3 = m.G1
	if i3 == 0 {
		goto cI
	}
cJ:
	jd = m.G1
	if jd == 1 {
		i = dq
		j = bG
		k = dr
		l = e
		n = 10
		goto a
	}
	goto aT
cq:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(aX)))
	iD = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bI = iC
	p = iF
	ds = iD
	dt = iE
	goto cr
x:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = dD
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = X
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 16
	goto cJ
cs:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	bJ = iM
	goto ct
cu:
	iO = m.G0
	du = iO - 16
	m.G0 = du
	aY = base.B2i32(p&255 == 14)
	X = du
	goto cv
cw:
	if aY != 0 {
		aZ = aY
		goto l
	}
	iQ = base.B2i32(p == 0)
	if p == 0 {
		aZ = iQ
		goto l
	}
	dv = p & 3
	if dv != 0 {
		aZ = dv
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = iR&31 - 4
	switch bK {
	case 0, 16:
		aZ = bK
	default:
		bM = p
		dx = bK
		goto cB
	}
l:
	a0 = aZ
	goto cx
cy:
	m.StepsLeft = b - 1
	iT = Fn4347(m, p)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		dB = p
		dC = a0
		dD = 0
		goto x
	}
	bL = iT
	goto cz
cC:
	m.StepsLeft = b - 1
	iX = Fn4331(m, bM)
	a = m.M
	b = m.StepsLeft
	dy = iX
	goto cD
cE:
	iZ = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	i0 = Fn4331(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	bO = iZ
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn2269(m, bO, 16956588, X)
	a = m.M
	b = m.StepsLeft
	dA = 1
	i2 = m.G1
	if i2 == dA {
		dB = bN
		dC = bO
		dD = dA
		goto x
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cg, ch, ci, cj, ck, j, cl, cm, cn, co, e, d, aN, aO, cp int32
	var cq, cr, cs, ct, cu, cv, k, cw, cx, L, l, cy, aP, aQ, N, cz int32
	var aR, aS, cA, cB, aT, cC, cD, aU, aV, aW, O, n, aX, P, Q, R int32
	var o, aY, p, q, S, T, r, cE, U, s, aZ, cF, cG, a0, V, t int32
	var a1, W, X, Y, u, a2, v, w, Z, a3, cH, cI, a4, cJ, cK, a5 int32
	var cL, cM, a6, a7, a8, aa, x, a9, ab, ac, ad, y, ba, z, A, B int32
	var bb, cN, cO, bc, cP, cQ, bd, cR, cS, be, cT, cU, bf, bg, bh, ae int32
	var C, bi, af, ag, ah, D, bj, E, F, bk, bl, ai, bm, aj, ak, cV int32
	var bn, cW, cX, bo, cY, cZ, al, am, bp, c0, c1, bq, an, br, bs, bt int32
	var bu, ao, bv, ap, aq, c2, bw, c3, c4, bx, c5, c6, ar, as, by, c7 int32
	var c8, bz, at, bA, bB, au, bC, c9, da, bD, av, bE, aw, ax, db, bF int32
	var dc, dd, bG, de, df, ay, az, bH, dg, dh, bI, aA, bJ, bK, bL, di int32
	var dj, bM, bN, aB, bO, aC, aD, dk, bP, dl, dm, bQ, dn, do, aE, aF int32
	var bR, dp, dq, bS, aG, bT, bU, bV, dr, ds, c, f, g, dt, bW, aH int32
	var du, dv, dw, dx, dy, bX, dz, dA, bY, bZ, dB, dC, dD, dE, dF, dG int32
	var dH, b0, dI, dJ, b1, dK, b2, G, h, dL, dM, b3, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, b4, dW, dX, dY, b5, dZ, H, d0, aI, d1, d2 int32
	var d3, d4, d5, b6, d6, d7, b7, b8, d8, d9, ea, eb, ec, ed, ee, b9 int32
	var ef, eg, ca, eh, cb, I, i, ei, ej, cc, ek, el, em, en, eo, ep int32
	var eq, er, es, cd, et, eu, ev, ce, cf, ew, aJ, ex, ey, ez, eA, aK int32
	var aL, aM, eB, eC, eD, eE, eF, eG, J, eH, eI, eJ int32
	K = 0
	cg = m.G1
	if cg == 2 {
		goto j
	}
	e = l0
	d = l1
	aN = K
	aO = K
k:
	cp = m.G1
	if cp == 2 {
		goto l
	}
	k = K
m:
	cw = m.G1
	if cw == 0 {
		goto n
	}
	f = aN
	g = aO
o:
	dt = m.G1
	bW = 0
	if base.B2i32(dt == bW)|base.B2i32(k == bW) != 0 {
		goto p
	}
	H = e
q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aJ = d
s:
	ex = m.G1
	if ex == 0 {
		goto t
	}
u:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	eA = m.G1
	if eA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = cl
	d = co
	aN = cm
	aO = cn
	goto k
b:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aM
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	m.StepsLeft = b
	return 0
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	k = cv
	goto m
n:
	cx = m.G0
	L = cx - 16
	m.G0 = L
	l = 0
	if e == d {
		c = l
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = 8
	aQ = 127
	N = int32(uint32(cy)>>(uint(aP)%32)) & aQ
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != int32(uint32(cz)>>(uint(aP)%32))&aQ {
		goto y
	}
	switch N - 59 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	case 9:
		goto E
	case 42:
		goto F
	case 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	}
	f = N
	g = L
	goto o
a:
	m.G0 = L + 16
	m.StepsLeft = b
	return c
y:
	c = -1
	goto a
I:
	bV = 24
	dr = *(*int32)(unsafe.Add(a, uint32(e+bV)))
	ds = *(*int32)(unsafe.Add(a, uint32(d+bV)))
	c = base.B2i32(dr != ds)
	goto a
H:
	bM = 1
	bN = 24
	aB = *(*int32)(unsafe.Add(a, uint32(e+bN)))
	bO = 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB+bO)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+bN)))
	dk = *(*int32)(unsafe.Add(a, uint32(aD+bO)))
	if aC != dk {
		c = bM
		goto a
	}
	bP = 4
	dl = *(*int32)(unsafe.Add(a, uint32(aB+bP)))
	dm = *(*int32)(unsafe.Add(a, uint32(aD+bP)))
	if dl != dm {
		c = bM
		goto a
	}
	bQ = 12
	dn = *(*int32)(unsafe.Add(a, uint32(aB+bQ)))
	do = *(*int32)(unsafe.Add(a, uint32(aD+bQ)))
	if aC != 0 {
		goto J
	}
K:
	bU = 0
L:
	c = base.B2i32(bU != 0)
	goto a
G:
	bL = 4
	di = *(*int32)(unsafe.Add(a, uint32(e+bL)))
	dj = *(*int32)(unsafe.Add(a, uint32(d+bL)))
	c = base.B2i32(di != dj)
	goto a
E:
	au = 1
	bC = 28
	c9 = *(*int32)(unsafe.Add(a, uint32(e+bC)))
	da = *(*int32)(unsafe.Add(a, uint32(d+bC)))
	if c9 != da {
		c = au
		goto a
	}
	bD = 24
	av = *(*int32)(unsafe.Add(a, uint32(e+bD)))
	bE = 8
	aw = *(*int32)(unsafe.Add(a, uint32(av+bE)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+bD)))
	db = *(*int32)(unsafe.Add(a, uint32(ax+bE)))
	if aw != db {
		c = au
		goto a
	}
	bF = 4
	dc = *(*int32)(unsafe.Add(a, uint32(av+bF)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax+bF)))
	if dc != dd {
		c = au
		goto a
	}
	bG = 12
	de = *(*int32)(unsafe.Add(a, uint32(av+bG)))
	df = *(*int32)(unsafe.Add(a, uint32(ax+bG)))
	if aw != 0 {
		goto M
	}
N:
	bK = 0
O:
	c = base.B2i32(bK != 0)
	goto a
F:
	bt = 1
	bu = 24
	ao = *(*int32)(unsafe.Add(a, uint32(e+bu)))
	bv = 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao+bv)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+bu)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq+bv)))
	if ap != c2 {
		c = bt
		goto a
	}
	bw = 4
	c3 = *(*int32)(unsafe.Add(a, uint32(ao+bw)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aq+bw)))
	if c3 != c4 {
		c = bt
		goto a
	}
	bx = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(ao+bx)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aq+bx)))
	if ap != 0 {
		goto P
	}
Q:
	bB = 0
R:
	c = base.B2i32(bB != 0)
	goto a
D:
	bk = 1
	bl = 24
	ai = *(*int32)(unsafe.Add(a, uint32(e+bl)))
	bm = 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai+bm)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+bl)))
	cV = *(*int32)(unsafe.Add(a, uint32(ak+bm)))
	if aj != cV {
		c = bk
		goto a
	}
	bn = 4
	cW = *(*int32)(unsafe.Add(a, uint32(ai+bn)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak+bn)))
	if cW != cX {
		c = bk
		goto a
	}
	bo = 12
	cY = *(*int32)(unsafe.Add(a, uint32(ai+bo)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak+bo)))
	if aj != 0 {
		goto S
	}
T:
	bs = 0
U:
	c = base.B2i32(bs != 0)
	goto a
C:
	B = 1
	bb = 28
	cN = *(*int32)(unsafe.Add(a, uint32(e+bb)))
	cO = *(*int32)(unsafe.Add(a, uint32(d+bb)))
	if cN != cO {
		c = B
		goto a
	}
	bc = 32
	cP = *(*int32)(unsafe.Add(a, uint32(e+bc)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	if cP != cQ {
		c = B
		goto a
	}
	bd = 36
	cR = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+bd)))
	if cR != cS {
		c = B
		goto a
	}
	be = 40
	cT = *(*int32)(unsafe.Add(a, uint32(e+be)))
	cU = *(*int32)(unsafe.Add(a, uint32(d+be)))
	if cT != cU {
		c = B
		goto a
	}
	bf = 24
	bg = *(*int32)(unsafe.Add(a, uint32(e+bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(d+bf)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if C == 0 {
		E = ae
		F = C
		goto c
	}
	if ae != C {
		E = ae
		F = C
		goto c
	}
	bi = 1
	af = bg + bi
	ag = bh + bi
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if D == 0 {
		E = ah
		F = D
		goto c
	}
	bj = 1
	if ah == D {
		af = af + bj
		ag = ag + bj
		goto V
	}
	E = ah
	F = D
c:
	c = base.B2i32(F-E != 0)
	goto a
B:
	Z = 1
	a3 = 28
	cH = *(*int32)(unsafe.Add(a, uint32(e+a3)))
	cI = *(*int32)(unsafe.Add(a, uint32(d+a3)))
	if cH != cI {
		c = Z
		goto a
	}
	a4 = 32
	cJ = *(*int32)(unsafe.Add(a, uint32(e+a4)))
	cK = *(*int32)(unsafe.Add(a, uint32(d+a4)))
	if cJ != cK {
		c = Z
		goto a
	}
	a5 = 36
	cL = *(*int32)(unsafe.Add(a, uint32(e+a5)))
	cM = *(*int32)(unsafe.Add(a, uint32(d+a5)))
	if cL != cM {
		c = Z
		goto a
	}
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if x == 0 {
		z = aa
		A = x
		goto d
	}
	if aa != x {
		z = aa
		A = x
		goto d
	}
	a9 = 1
	ab = a7 + a9
	ac = a8 + a9
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if y == 0 {
		z = ad
		A = y
		goto d
	}
	ba = 1
	if ad == y {
		ab = ab + ba
		ac = ac + ba
		goto W
	}
	z = ad
	A = y
d:
	c = base.B2i32(A-z != 0)
	goto a
A:
	S = *(*int32)(unsafe.Add(a, uint32(e+24)))
	T = S
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if r == 0 {
		goto e
	}
	if r == 69 {
		goto e
	}
	if r == 101 {
		goto e
	}
	if 9 <= uint32((r-49)&255) {
		T = T + 1
		goto X
	}
Y:
	aZ = 28
	cF = *(*int32)(unsafe.Add(a, uint32(e+aZ)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+aZ)))
	if cF != cG {
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		v = V
		w = t
		goto f
	}
	if V != t {
		v = V
		w = t
		goto f
	}
	a1 = 1
	W = S + a1
	X = a0 + a1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if u == 0 {
		v = Y
		w = u
		goto f
	}
	a2 = 1
	if Y == u {
		W = W + a2
		X = X + a2
		goto aa
	}
	v = Y
	w = u
f:
	c = base.B2i32(w-v != 0)
	goto a
z:
	aR = 1
	aS = 28
	cA = *(*int32)(unsafe.Add(a, uint32(e+aS)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+aS)))
	if cA != cB {
		c = aR
		goto a
	}
	aT = 32
	cC = *(*int32)(unsafe.Add(a, uint32(e+aT)))
	cD = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	if cC != cD {
		c = aR
		goto a
	}
	aU = 24
	aV = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if n == 0 {
		p = O
		q = n
		goto g
	}
	if O != n {
		p = O
		q = n
		goto g
	}
	aX = 1
	P = aV + aX
	Q = aW + aX
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o == 0 {
		p = R
		q = o
		goto g
	}
	aY = 1
	if R == o {
		P = P + aY
		Q = Q + aY
		goto ab
	}
	p = R
	q = o
g:
	c = base.B2i32(q-p != 0)
	goto a
e:
	cE = *(*int32)(unsafe.Add(a, uint32(d+24)))
	U = cE
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if s == 0 {
		c = l
		goto a
	}
	if s == 69 {
		c = l
		goto a
	}
	if s == 101 {
		c = l
		goto a
	}
	if 8 < uint32((s-49)&255) {
		U = U + 1
		goto ac
	}
	goto Y
Z:
	c = 1
	goto a
S:
	al = cY
	am = cZ
	bp = aj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bq = c0 - c1
	if bq != 0 {
		bs = bq
		goto U
	}
	an = 1
	br = bp - an
	if br != 0 {
		al = al + an
		am = am + an
		bp = br
		goto ad
	}
	goto T
P:
	ar = c5
	as = c6
	by = ap
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bz = c7 - c8
	if bz != 0 {
		bB = bz
		goto R
	}
	at = 1
	bA = by - at
	if bA != 0 {
		ar = ar + at
		as = as + at
		by = bA
		goto ae
	}
	goto Q
M:
	ay = de
	az = df
	bH = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bI = dg - dh
	if bI != 0 {
		bK = bI
		goto O
	}
	aA = 1
	bJ = bH - aA
	if bJ != 0 {
		ay = ay + aA
		az = az + aA
		bH = bJ
		goto af
	}
	goto N
J:
	aE = dn
	aF = do
	bR = aC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bS = dp - dq
	if bS != 0 {
		bU = bS
		goto L
	}
	aG = 1
	bT = bR - aG
	if bT != 0 {
		aE = aE + aG
		aF = aF + aG
		bR = bT
		goto ag
	}
	goto K
p:
	aH = 0
	du = m.G1
	if du == 2 {
		goto ah
	}
	bY = aH
	bZ = aH
ai:
	dB = m.G1
	if dB == 2 {
		goto aj
	}
	b0 = aH
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	G = bY
	h = bZ
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
ao:
	dM = m.G1
	b3 = 0
	if base.B2i32(dM == b3)|base.B2i32(b0 == b3) != 0 {
		goto ap
	}
aq:
	dO = m.G1
	if dO == 0 {
		goto ar
	}
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		aK = e
		aL = d
		aM = 0
		goto b
	}
	H = b5
	goto q
ah:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bX)))
	dA = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = dA
	bZ = dz
	goto ai
au:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = h
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = G
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	b5 = 0
	goto h
aj:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	b0 = dH
	goto ak
al:
	dJ = m.G0
	b1 = dJ - 16
	m.G0 = b1
	if uint32(f) <= 111 {
		goto av
	}
	b2 = 0
aw:
	G = b2
	h = b1
	goto am
av:
	dK = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[65])))
	b2 = dK
	goto aw
an:
	if G != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2289(m, 16883617, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto au
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = h + 16
	b5 = G
	goto h
r:
	aI = 0
	d1 = m.G1
	if d1 == 2 {
		goto ax
	}
	b7 = aI
	b8 = aI
ay:
	d8 = m.G1
	if d8 == 2 {
		goto az
	}
	b9 = aI
aA:
	ef = m.G1
	if ef == 0 {
		goto aB
	}
	I = b7
	i = b8
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
aE:
	ej = m.G1
	cc = 0
	if base.B2i32(ej == cc)|base.B2i32(b9 == cc) != 0 {
		goto aF
	}
aG:
	el = m.G1
	if el == 0 {
		goto aH
	}
aI:
	em = m.G1
	if em == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = 1
	ew = m.G1
	if ew == cf {
		aK = H
		aL = d
		aM = cf
		goto b
	}
	aJ = ce
	goto s
ax:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = d7
	b8 = d6
	goto ay
aK:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = i
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = I
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	ce = 0
	goto i
az:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b9 = ee
	goto aA
aB:
	eg = m.G0
	ca = eg - 16
	m.G0 = ca
	if uint32(f) <= 111 {
		goto aL
	}
	cb = 0
aM:
	I = cb
	i = ca
	goto aC
aL:
	eh = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[65])))
	cb = eh
	goto aM
aD:
	if I != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2289(m, 16883617, i)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aK
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = i + 16
	ce = I
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto u
v:
	m.StepsLeft = b - 1
	Fn2289(m, 16809767, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aK = H
		aL = aJ
		aM = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, eN, eO, eP, eQ, eR, d, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, i, bw, j, R, aL, cN int32
	var cO, bx, cP, by, cQ, bz, bA, bB, bC, bD, bE, bF, bG, fb, fc, fd int32
	var fe, ff, fg, fh, E, fi, fj, cR, cS, bH, f, S, fk, fl, aM, fm int32
	var aN, fn, cT, aO, fo, bI, F, cU, cV, cW, cX, bJ, cY, cZ, c0, bK int32
	var c1, c2, fp, T, bL, aP, l, fq, c3, c4, c5, aQ, fr, c6, aR, fs int32
	var ft, fu, fv, fw, U, fx, fy, fz, fA, fB, V, G, c7, c8, bM, fC int32
	var fD, fE, fF, fG, fH, fI, aS, fJ, fK, c9, fL, fM, bN, u, fN, aT int32
	var fO, da, fP, fQ, aU, fR, fS, aV, fT, fU, db, fV, bO, fW, fX, fY int32
	var bP, bQ, bR, fZ, dc, f0, f1, f2, bS, bT, bU, bV, bW, f3, f4, f5 int32
	var f6, f7, f8, W, f9, ga, gb, gc, gd, k, ge, dd, de, gf, df, gg int32
	var dg, dh, di, gh, dj, dk, bX, gi, dl, dm, n, y, H, I, J, K int32
	var c, dn, do, dp, dq, dr, L, gj, ds, dt, gk, bY, gl, aW, gm, aX int32
	var gn, du, aY, gp, bZ, N, dv, dw, dx, dy, b0, dz, dA, dB, b1, dC int32
	var dD, gq, X, dE, b2, dF, v, b3, Y, z, Z, gr, gs, aZ, gt, dG int32
	var gu, aa, a0, gv, ab, gw, gx, gy, gz, gA, gB, gC, A, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, dH, gL, gM, dI, b4, gN, b5, dJ, b6, b7, gO int32
	var dK, gP, dL, ac, gQ, gR, gS, gT, gU, dM, gV, gW, gX, gY, gZ, b8 int32
	var dN, g0, h, g1, g2, a1, g3, a2, g4, dO, a3, g5, b9, O, dP, dQ int32
	var dR, dS, ca, dT, dU, dV, cb, dW, dX, g6, ad, w, g7, cc, cd, a4 int32
	var dY, ce, cf, cg, g8, dZ, d0, a5, ae, P, q, d1, ch, g9, ha, d2 int32
	var d3, d4, d5, d6, d7, af, ci, cj, ck, cl, hb, d8, d9, hc, ea, eb int32
	var a6, o, p, r, s, t, hd, a7, he, a8, hf, hg, hh, hi, hj, ag int32
	var hk, hl, hm, hn, ho, ah, cm, ec, ed, a9, hp, hq, hr, hs, ht, hu int32
	var hv, ba, hw, hx, ee, bb, ai, hy, aj, hz, ef, eg, hA, hB, cn, hC int32
	var bc, eh, hD, hE, bd, be, hF, hG, ei, hH, ej, bf, ek, el, hI, em int32
	var co, cp, hJ, hK, bg, hL, hM, hN, en, eo, hO, cq, cr, cs, ct, hP int32
	var hQ, hR, hS, hT, hU, ak, hV, hW, hX, ep, hY, cu, hZ, eq, h0, cv int32
	var h1, cw, h2, h3, h4, h5, h6, bh, h7, h8, h9, ia, al, bi, er, es int32
	var ib, ic, id, ie, ig, ih, ii, cx, ij, ik, et, bj, B, il, eu, im int32
	var in, C, io, ip, iq, ev, ir, ew, is, it, ex, iu, cy, iv, ey, ez int32
	var am, iw, eA, eB, ix, iy, iz, iA, iB, iC, bk, iD, iE, iF, eC, iG int32
	var cz, iH, bl, an, ao, ap, aq, ar, iI, as, eD, cA, iJ, eE, eF, cB int32
	var iK, bm, iL, iM, iN, iO, iP, at, iQ, iR, iS, iT, iU, au, Q, eG int32
	var eH, cC, iV, iW, iX, iY, iZ, i0, i1, bn, i2, i3, eI, i4, i5, cD int32
	var x, i6, bo, i7, eJ, i8, i9, bp, ja, jb, bq, jc, jd, eK, je, cE int32
	var jf, jg, jh, cF, cG, cH, ji, eL, jj, jk, jl, cI, cJ, cK, cL, cM int32
	var jm, jn, jo, jp, jq, jr, av, js, jt, ju, jv, br, bs, bt, bu, bv int32
	var jw, eM, D, jx, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, jy, jz, jA, jB, jC, jD, e, jE, jF, jG int32
	_, _ = f0, jj
	g = 0
	eN = m.G1
	if eN == 2 {
		goto A
	}
	i = l0
	bw = l1
	j = l2
	R = l3
	aL = l4
	cN = g
	cO = g
	bx = g
	cP = g
	by = g
	cQ = g
	bz = g
	bA = g
	bB = g
	bC = g
	bD = g
	bE = g
	bF = g
	bG = g
B:
	fb = m.G1
	if fb == 2 {
		goto C
	}
	E = g
D:
	fi = m.G1
	if fi == 0 {
		goto E
	}
	bH = cN
	f = cO
	S = cQ
F:
	fk = m.G1
	if fk == 0 {
		goto G
	}
	aP = bH
	l = cP
H:
	fq = m.G1
	if fq == 0 {
		goto I
	}
	aQ = i
J:
	fr = m.G1
	c6 = 0
	if base.B2i32(fr == c6)|base.B2i32(E == c6) != 0 {
		goto K
	}
L:
	gd = m.G1
	if gd == 0 {
		D = S
		goto a
	}
	k = aQ
M:
	ge = m.G1
	if ge == 0 {
		goto N
	}
	dm = aP
	n = bz
	y = bC
	H = bD
	I = bE
	J = bF
	K = bG
O:
	c = bw
	dn = R
	do = dm
	dp = bx
	dq = by
	dr = bA
	L = bB
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	v = dn
	b3 = do
	Y = dp
	z = dq
	Z = dr
R:
	gr = m.G1
	if gr == 0 {
		goto S
	}
	aZ = b3
T:
	gt = m.G1
	if gt == 0 {
		goto U
	}
	aa = aZ
	a0 = Y
V:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(E == 1) != 0 {
		goto W
	}
	h = L
X:
	g1 = m.G1
	if g1 == 0 {
		goto Y
	}
	ce = aa
	cf = a0
	cg = h
q:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	dZ = ce
	d0 = cf
aa:
	a5 = c
	ae = dZ
	P = d0
	q = z
	d1 = Z
	ch = cg
ab:
	g9 = m.G1
	if g9 == 0 {
		goto ac
	}
	d4 = ae
	d5 = P
	d6 = d1
ad:
	d7 = a5
	af = d4
	ci = d5
	cj = q
	ck = d6
	cl = ch
ae:
	hb = m.G1
	if hb == 0 {
		goto af
	}
	ea = d7
	eb = af
ag:
	a6 = ea
	o = eb
	p = ci
	r = cj
	s = ck
	t = cl
r:
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	a7 = a6
ai:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(E == 2) != 0 {
		goto aj
	}
	cu = a7
ak:
	hZ = m.G1
	if hZ == 0 {
		goto al
	}
	cv = cu
am:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(E == 3) != 0 {
		goto an
	}
	cz = cv
ao:
	iH = m.G1
	if iH == 0 {
		goto ap
	}
	bl = cz
	an = o
	ao = p
	ap = r
	aq = s
	ar = t
k:
	iI = m.G1
	if iI == 0 {
		goto aq
	}
	eF = bl
	cB = an
ar:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(E == 4) != 0 {
		goto as
	}
at:
	br = cB
	bs = ao
	bt = ap
	bu = aq
	bv = ar
l:
	jw = m.G1
	if jw == 0 {
		goto au
	}
av:
	D = S
a:
	jx = m.G1
	if jx == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 76
	eR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = eS
	bw = fa
	j = eT
	R = eU
	aL = eV
	cN = eW
	cO = eX
	bx = eY
	cP = eZ
	by = e0
	cQ = e1
	bz = e2
	bA = e3
	bB = e4
	bC = e5
	bD = e6
	bE = e7
	bF = e8
	bG = e9
	goto B
b:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = aK
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aJ
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 76
	m.StepsLeft = b
	return 0
C:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	E = fh
	goto D
E:
	fj = m.G0
	cR = fj - 192
	m.G0 = cR
	cS = 0
	bH = base.B2i32(i == cS)
	f = cR
	S = cS
	goto F
G:
	if bH != 0 {
		D = S
		goto a
	}
	if i&3 == 0 {
		F = i
		goto c
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fl == 0 {
		goto ax
	}
	aM = i + 1
	if aM&3 == 0 {
		F = aM
		goto c
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if fm == 0 {
		T = aM
		goto d
	}
	aN = i + 2
	if aN&3 == 0 {
		F = aN
		goto c
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fn == 0 {
		T = aN
		goto d
	}
	cT = 3
	aO = i + cT
	if aO&cT == 0 {
		F = aO
		goto c
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fo == 0 {
		T = aO
		goto d
	}
	bI = i + 4
	if bI&3 != 0 {
		T = bI
		goto d
	}
	F = bI
c:
	cU = F - 5
	cV = F - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 4
	cX = cU + cW
	bJ = cV + cW
	cY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cZ = -2139062144
	if (16843008-cY|cY)&cZ == cZ {
		cU = cX
		cV = bJ
		goto ay
	}
	c0 = cX
	bK = bJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	c2 = c0 + c1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fp != 0 {
		c0 = c2
		bK = bK + c1
		goto az
	}
	T = c2
d:
	bL = T - i
aA:
	aP = base.B2i32(uint32(bL) < uint32(R))
	l = bL
	goto H
ax:
	bL = 0
	goto aA
I:
	if aP != 0 {
		k = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = i
	if 100 < uint32(l) {
		goto aB
	}
	c3 = 16974672
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = c3
	c4 = 100
	if uint32(c4) <= uint32(l) {
		goto aD
	}
	c5 = l
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c5
	aQ = f + 32
	goto J
aB:
	c3 = 16926345
	goto aC
aD:
	c5 = c4
	goto aE
K:
	aR = 0
	fs = m.G1
	if fs == 2 {
		goto aF
	}
	V = 16961007
	G = aQ
	c7 = aR
	c8 = aR
	bM = aR
aG:
	fC = m.G1
	if fC == 2 {
		goto aH
	}
	aS = aR
aI:
	fJ = m.G1
	if fJ == 0 {
		goto aJ
	}
	bN = c7
	u = c8
aK:
	fN = m.G1
	if fN == 0 {
		goto aL
	}
	aT = bN
aM:
	fO = m.G1
	da = 0
	if base.B2i32(fO == da)|base.B2i32(aS == da) != 0 {
		goto aN
	}
	aU = aT
aO:
	fR = m.G1
	if fR == 0 {
		goto aP
	}
	aV = bM
aQ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aS == 1) != 0 {
		goto aR
	}
	bO = G
aS:
	fW = m.G1
	if fW == 0 {
		goto aT
	}
	bP = V
	bQ = bO
	bR = aU
aU:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aS == 2) != 0 {
		goto aV
	}
s:
	f2 = m.G1
	if f2 == 0 {
		goto aW
	}
t:
	gc = m.G1
	if gc == 1 {
		aw = aQ
		ax = bw
		ay = R
		az = aP
		aA = bx
		aB = by
		aC = bz
		aD = bA
		aE = bB
		aF = bC
		aG = bD
		aH = bE
		aI = bF
		aJ = bG
		aK = 0
		goto b
	}
	goto L
aF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(U)))
	fy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = fx
	G = fB
	c7 = fy
	c8 = fz
	bM = fA
	goto aG
m:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = bW
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bV
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 20
	goto t
aH:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aS = fI
	goto aI
aJ:
	fK = m.G0
	c9 = fK - 16
	m.G0 = c9
	m.StepsLeft = b - 1
	fL = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bN = base.B2i32(fM&-3 == 0)
	u = c9
	goto aK
aL:
	if bN != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	aT = u + 8
	goto aM
aN:
	m.StepsLeft = b - 1
	fP = Fn7102(m, aT)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bS = V
		bT = G
		bU = aT
		bV = bM
		bW = 0
		goto m
	}
	aU = fP
	goto aO
aP:
	fS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aV = fS
	goto aQ
aR:
	m.StepsLeft = b - 1
	fU = Fn2276(m, 0, aU, aV, V, G)
	a = m.M
	b = m.StepsLeft
	db = 1
	fV = m.G1
	if fV == db {
		bS = V
		bT = G
		bU = aU
		bV = aV
		bW = db
		goto m
	}
	bO = fU
	goto aS
aT:
	fX = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bO
	fY = *(*int32)(unsafe.Add(a, _consts[17]))
	bP = fX
	bQ = fY
	bR = u + 12
	goto aU
aV:
	dc = 1
	m.StepsLeft = b - 1
	f0 = Fn6986(m, bP, bQ, dc, bR)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == dc {
		bS = bP
		bT = bQ
		bU = bR
		bV = aV
		bW = 2
		goto m
	}
	goto s
aW:
	m.G0 = u + 16
	goto t
N:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dd == 46 {
		goto aX
	}
	dg = dd
aY:
	if dg&255 == 47 {
		goto aZ
	}
	if aL == 0 {
		goto u
	}
	dh = 47
	m.StepsLeft = b - 1
	di = Fn8114(m, k, dh)
	a = m.M
	b = m.StepsLeft
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if gh == dh {
		goto a0
	}
	dj = 0
a1:
	if dj == 0 {
		goto u
	}
	D = k
	goto a
aX:
	de = 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(k+de))))
	if gf == 46 {
		goto a2
	}
	df = de
a3:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(df+k))))
	dg = gg
	goto aY
a2:
	df = 2
	goto a3
aZ:
	D = k
	goto a
u:
	if 100 < uint32(l) {
		goto a4
	}
	dk = 16974672
a5:
	bX = 100
	gi = base.B2i32(uint32(l) < uint32(bX))
	if uint32(l) < uint32(bX) {
		goto a6
	}
	dl = bX
a7:
	dm = gi
	n = R - 2
	y = l + 1
	H = dk
	I = dl
	J = f + 20
	K = f + 16
	goto O
a0:
	dj = di
	goto a1
a4:
	dk = 16926345
	goto a5
a6:
	dl = l
	goto a7
Q:
	ds = 58
	m.StepsLeft = b - 1
	dt = Fn8114(m, c, ds)
	a = m.M
	b = m.StepsLeft
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gk == ds {
		goto a8
	}
	bY = 0
a9:
	if bY == 0 {
		goto ba
	}
	b2 = bY
bb:
	dF = b2 - c
	v = b2
	b3 = j
	Y = n
	z = dF
	Z = base.B2i32(dF == 0)
	goto R
a8:
	bY = dt
	goto a9
ba:
	if c&3 == 0 {
		N = c
		goto e
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gl == 0 {
		goto bc
	}
	aW = c + 1
	if aW&3 == 0 {
		N = aW
		goto e
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gm == 0 {
		X = aW
		goto f
	}
	aX = c + 2
	if aX&3 == 0 {
		N = aX
		goto e
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gn == 0 {
		X = aX
		goto f
	}
	du = 3
	aY = c + du
	if aY&du == 0 {
		N = aY
		goto e
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gp == 0 {
		X = aY
		goto f
	}
	bZ = c + 4
	if bZ&3 != 0 {
		X = bZ
		goto f
	}
	N = bZ
e:
	dv = N - 5
	dw = N - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 4
	dy = dv + dx
	b0 = dw + dx
	dz = *(*int32)(unsafe.Add(a, uint32(b0)))
	dA = -2139062144
	if (16843008-dz|dz)&dA == dA {
		dv = dy
		dw = b0
		goto bd
	}
	dB = dy
	b1 = b0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 1
	dD = dB + dC
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gq != 0 {
		dB = dD
		b1 = b1 + dC
		goto be
	}
	X = dD
f:
	dE = X - c
bf:
	b2 = dE + c
	goto bb
bc:
	dE = 0
	goto bf
S:
	if Z != 0 {
		a6 = c
		o = b3
		p = Y
		r = z
		s = Z
		t = L
		goto r
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aZ = base.B2i32(gs != 126)
	goto T
U:
	if aZ != 0 {
		ce = aZ
		cf = Y
		cg = L
		goto q
	}
	if z != 1 {
		goto bg
	}
bh:
	aa = j
	a0 = n
	goto V
bg:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	gu = base.B2i32(dG != 47)
	if dG != 47 {
		ce = gu
		cf = Y
		cg = L
		goto q
	}
	goto bh
W:
	ab = 0
	gw = m.G1
	if gw == 2 {
		goto bi
	}
	A = 16902834
bj:
	gD = m.G1
	gE = m.G1
	if gE == 2 {
		goto bk
	}
	dH = ab
bl:
	if base.B2i32(gD == 0)|base.B2i32(dH == 0) != 0 {
		goto bm
	}
bn:
	gM = m.G1
	if gM == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dN = 1
	g0 = m.G1
	if g0 == dN {
		aw = k
		ax = c
		ay = v
		az = aa
		aA = a0
		aB = z
		aC = n
		aD = Z
		aE = L
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = dN
		goto b
	}
	h = b8
	goto X
bi:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	A = gC
	goto bj
bp:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + dM
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = A
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + dM
	b8 = 0
	goto n
bk:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dH = gK
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn7998(m)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto bp
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	dI = Fn8114(m, A, 61)
	a = m.M
	b = m.StepsLeft
	if A == dI {
		goto bq
	}
	b4 = dI - A
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b4+A))))
	if gN != 0 {
		ac = ab
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b5 == 0 {
		ac = ab
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if dJ == 0 {
		ac = ab
		goto g
	}
	b6 = dJ
	b7 = b5 + 4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gO = Fn8122(m, A, b6, b4)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto bs
	}
bt:
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dL != 0 {
		b6 = dL
		b7 = b7 + 4
		goto br
	}
	ac = ab
g:
	b8 = ac
	goto n
bq:
	b8 = 0
	goto n
bu:
	ac = dK + 1
	goto g
bs:
	dK = b6 + b4
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if gP == 61 {
		goto bu
	}
	goto bt
Y:
	if h != 0 {
		goto bv
	}
	cc = aa
	cd = a0
bw:
	a4 = z - 1
	dY = base.B2i32(a4 == 0)
	if a4 == 0 {
		d7 = c
		af = cc
		ci = cd
		cj = a4
		ck = dY
		cl = h
		goto ae
	}
	a5 = c + 1
	ae = cc
	P = cd
	q = a4
	d1 = dY
	ch = h
	goto ab
bv:
	if h&3 == 0 {
		O = h
		goto h
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if g2 == 0 {
		goto bx
	}
	a1 = h + 1
	if a1&3 == 0 {
		O = a1
		goto h
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if g3 == 0 {
		ad = a1
		goto i
	}
	a2 = h + 2
	if a2&3 == 0 {
		O = a2
		goto h
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if g4 == 0 {
		ad = a2
		goto i
	}
	dO = 3
	a3 = h + dO
	if a3&dO == 0 {
		O = a3
		goto h
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if g5 == 0 {
		ad = a3
		goto i
	}
	b9 = h + 4
	if b9&3 != 0 {
		ad = b9
		goto i
	}
	O = b9
h:
	dP = O - 5
	dQ = O - 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = 4
	dS = dP + dR
	ca = dQ + dR
	dT = *(*int32)(unsafe.Add(a, uint32(ca)))
	dU = -2139062144
	if (16843008-dT|dT)&dU == dU {
		dP = dS
		dQ = ca
		goto by
	}
	dV = dS
	cb = ca
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = 1
	dX = dV + dW
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if g6 != 0 {
		dV = dX
		cb = cb + dW
		goto bz
	}
	ad = dX
i:
	w = ad - h
bA:
	g7 = base.B2i32(uint32(n) < uint32(w))
	if uint32(n) < uint32(w) {
		bl = c
		an = aa
		ao = w
		ap = z
		aq = g7
		ar = h
		goto k
	}
	if w != 0 {
		goto bB
	}
bC:
	cc = j + w
	cd = n - w
	goto bw
bx:
	w = 0
	goto bA
bB:
	base.MemoryCopy(m, j, h, w)
	goto bC
Z:
	dZ = j
	d0 = n
	goto aa
ac:
	ha = base.B2i32(uint32(P) < uint32(q))
	if uint32(P) < uint32(q) {
		bl = a5
		an = ae
		ao = P
		ap = q
		aq = ha
		ar = ch
		goto k
	}
	d2 = 0
	d3 = base.B2i32(q == d2)
	if d3 == d2 {
		goto bD
	}
bE:
	d4 = ae + q
	d5 = P - q
	d6 = d3
	goto ad
bD:
	base.MemoryCopy(m, ae, a5, q)
	goto bE
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	d9 = base.B2i32(d8 == 47)
	if d8 == 47 {
		a6 = d9
		o = af
		p = ci
		r = cj
		s = ck
		t = cl
		goto r
	}
	hc = 47
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(hc)
	ea = d9
	eb = af + 1
	goto ag
ah:
	if uint32(p) < uint32(l) {
		bl = a6
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		goto k
	}
	if y != 0 {
		goto bF
	}
bG:
	a7 = f + 48
	goto ai
bF:
	base.MemoryCopy(m, o, k, y)
	goto bG
aj:
	a8 = 0
	hf = m.G1
	if hf == 2 {
		goto bH
	}
	ah = j
	cm = a7
	ec = a8
	ed = a8
	a9 = a8
bI:
	hp = m.G1
	if hp == 2 {
		goto bJ
	}
	ba = a8
bK:
	hw = m.G1
	if hw == 0 {
		goto bL
	}
	bb = ec
	ai = ed
bM:
	hy = m.G1
	if hy == 0 {
		goto bN
	}
	aj = bb
bO:
	hz = m.G1
	ef = 0
	if base.B2i32(hz == ef)|base.B2i32(ba == ef) != 0 {
		goto bP
	}
	cn = ah
bQ:
	hC = m.G1
	if hC == 0 {
		bf = cn
		ek = aj
		el = a9
		goto bR
	}
	bc = cn
	eh = aj
bS:
	hD = m.G1
	if hD == 0 {
		goto bT
	}
	bd = eh
	be = a9
bU:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(ba == 1) != 0 {
		goto bV
	}
	ej = bc
bW:
	bf = ej
	ek = bd
	el = be
bR:
	hI = m.G1
	if hI == 0 {
		goto bX
	}
	co = ek
	cp = el
bY:
	hJ = m.G1
	if hJ == 0 {
		goto bZ
	}
	bg = co
b0:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ba == 2) != 0 {
		goto b1
	}
	en = bg
b2:
	eo = en
b3:
	hO = m.G1
	if hO == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hY = m.G1
	if hY == 1 {
		aw = k
		ax = a7
		ay = v
		az = o
		aA = p
		aB = r
		aC = n
		aD = s
		aE = t
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = 2
		goto b
	}
	cu = ep
	goto ak
bH:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 20
	hj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(ag)))
	hl = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = hk
	cm = ho
	ec = hl
	ed = hm
	a9 = hn
	goto bI
o:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ct
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cs
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	ep = 0
	goto v
bJ:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	ba = hv
	goto bK
bL:
	hx = m.G0
	ee = hx - 16
	m.G0 = ee
	bb = 0
	ai = ee
	goto bM
bN:
	if bb != 0 {
		bc = ah
		eh = bb
		goto bS
	}
	aj = ai + 12
	goto bO
bP:
	eg = 1
	m.StepsLeft = b - 1
	hA = Fn7997(m, ah, aj, 18815636, 18815640, eg)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == eg {
		cq = ah
		cr = aj
		cs = a9
		ct = 0
		goto o
	}
	cn = hA
	goto bQ
bT:
	hE = *(*int32)(unsafe.Add(a, _consts[66]))
	bd = ai + 12
	be = hE
	goto bU
bV:
	m.StepsLeft = b - 1
	hG = Fn8014(m, bc, bd, 18815636, be)
	a = m.M
	b = m.StepsLeft
	ei = 1
	hH = m.G1
	if hH == ei {
		cq = bc
		cr = bd
		cs = be
		ct = ei
		goto o
	}
	ej = hG
	goto bW
bX:
	em = -1
	co = em
	cp = base.B2i32(bf != em)
	goto bY
bZ:
	if cp != 0 {
		hK = *(*int32)(unsafe.Add(a, _consts[67]))
		bg = hK
		goto b0
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 44
	eo = co
	goto b3
b1:
	m.StepsLeft = b - 1
	hM = Fn7989(m, bf, bg, cm, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		cq = bf
		cr = bg
		cs = cp
		ct = 2
		goto o
	}
	en = hM
	goto b2
b4:
	m.G0 = ai + 16
	ep = eo
	goto v
al:
	if cu != 0 {
		br = o
		bs = p
		bt = r
		bu = s
		bv = t
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+72))
	h0 = base.B2i32(eq&61440 != 32768)
	if eq&61440 != 32768 {
		br = o
		bs = p
		bt = r
		bu = s
		bv = t
		goto l
	}
	if aL != 0 {
		cv = h0
		goto am
	}
	D = j
	goto a
an:
	cw = 0
	h2 = m.G1
	if h2 == 2 {
		goto b5
	}
	al = j
	bi = 1
	er = cw
	es = cw
b6:
	ib = m.G1
	if ib == 2 {
		goto b7
	}
	cx = cw
b8:
	ij = m.G1
	if ij == 0 {
		goto b9
	}
	bj = er
	B = es
ca:
	il = m.G1
	eu = 0
	if base.B2i32(il == eu)|base.B2i32(cx == eu) != 0 {
		goto cb
	}
	C = bi
cc:
	io = m.G1
	if io == 0 {
		am = C
		goto j
	}
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(cx == 1) != 0 {
		goto cd
	}
	ew = al
ce:
	is = m.G1
	if is == 0 {
		goto cf
	}
	ez = C
cg:
	am = ez
j:
	iw = m.G1
	if iw == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iG = m.G1
	if iG == 1 {
		aw = k
		ax = cv
		ay = v
		az = o
		aA = p
		aB = r
		aC = n
		aD = s
		aE = t
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = 3
		goto b
	}
	cz = eC
	goto ao
b5:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	al = h7
	bi = h8
	er = ia
	es = h9
	goto b6
x:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = eB
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = al
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	eC = 0
	goto w
b7:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	cx = ii
	goto b8
b9:
	ik = m.G0
	et = ik - 144
	m.G0 = et
	bj = 0
	B = et
	goto ca
cb:
	m.StepsLeft = b - 1
	im = Fn8004(m, al, bi)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		eA = bi
		eB = 0
		goto x
	}
	C = im
	goto cc
cd:
	m.StepsLeft = b - 1
	iq = Fn8006(m, al, B)
	a = m.M
	b = m.StepsLeft
	ev = 1
	ir = m.G1
	if ir == ev {
		eA = C
		eB = ev
		goto x
	}
	ew = iq
	goto ce
cf:
	if ew < 0 {
		goto ci
	}
	if bj == 0 {
		goto cj
	}
	iu = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if bj == iu {
		goto ck
	}
	cy = C
cl:
	iv = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if cy&iv != cy {
		goto cm
	}
	ey = 0
cn:
	ez = ey
	goto cg
ci:
	am = -1
	goto j
cj:
	if C&1 == 0 {
		goto co
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if it&73 != 0 {
		goto cp
	}
	ex = -1
cq:
	am = ex
	goto j
co:
	am = 0
	goto j
cp:
	ex = 0
	goto cq
ck:
	cy = C << 6
	goto cl
cm:
	ey = -1
	goto cn
ch:
	m.G0 = B + 144
	eC = am
	goto w
ap:
	if cz != 0 {
		br = o
		bs = p
		bt = r
		bu = s
		bv = t
		goto l
	}
	D = j
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	as = an - j
	if 100 < as {
		goto cr
	}
	eD = 16974672
cs:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eD
	cA = 100
	iJ = base.B2i32(as < cA)
	if as < cA {
		goto ct
	}
	eE = cA
cu:
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	eF = as
	cB = iJ
	goto ar
cr:
	eD = 16926345
	goto cs
ct:
	eE = as
	goto cu
as:
	bm = 0
	iL = m.G1
	if iL == 2 {
		goto cv
	}
	au = 17995488
	Q = f
	eG = bm
	eH = bm
	cC = bm
cw:
	iV = m.G1
	if iV == 2 {
		goto cx
	}
	bn = bm
cy:
	i2 = m.G1
	if i2 == 0 {
		goto cz
	}
	cD = eG
	x = eH
cA:
	i6 = m.G1
	if i6 == 0 {
		goto cB
	}
	bo = cD
cC:
	i7 = m.G1
	eJ = 0
	if base.B2i32(i7 == eJ)|base.B2i32(bn == eJ) != 0 {
		goto cD
	}
	bp = bo
cE:
	ja = m.G1
	if ja == 0 {
		goto cF
	}
	bq = cC
cG:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(bn == 1) != 0 {
		goto cH
	}
	cE = Q
cI:
	jf = m.G1
	if jf == 0 {
		goto cJ
	}
	cF = au
	cG = cE
	cH = bp
cK:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(bn == 2) != 0 {
		goto cL
	}
y:
	jl = m.G1
	if jl == 0 {
		goto cM
	}
z:
	jv = m.G1
	if jv == 1 {
		aw = k
		ax = eF
		ay = v
		az = cB
		aA = ao
		aB = ap
		aC = n
		aD = aq
		aE = ar
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = 4
		goto b
	}
	goto at
cv:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 20
	iP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(at)))
	iR = *(*int32)(unsafe.Add(a, uint32(at)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(at)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(at)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = iQ
	Q = iU
	eG = iR
	eH = iS
	cC = iT
	goto cw
p:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = cM
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cI
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cL
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 20
	goto z
cx:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	bn = i1
	goto cy
cz:
	i3 = m.G0
	eI = i3 - 16
	m.G0 = eI
	m.StepsLeft = b - 1
	i4 = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	cD = base.B2i32(i5&-3 == 0)
	x = eI
	goto cA
cB:
	if cD != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	bo = x + 8
	goto cC
cD:
	m.StepsLeft = b - 1
	i8 = Fn7102(m, bo)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		cI = au
		cJ = Q
		cK = bo
		cL = cC
		cM = 0
		goto p
	}
	bp = i8
	goto cE
cF:
	jb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bq = jb
	goto cG
cH:
	m.StepsLeft = b - 1
	jd = Fn2276(m, 0, bp, bq, au, Q)
	a = m.M
	b = m.StepsLeft
	eK = 1
	je = m.G1
	if je == eK {
		cI = au
		cJ = Q
		cK = bp
		cL = bq
		cM = eK
		goto p
	}
	cE = jd
	goto cI
cJ:
	jg = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cE
	jh = *(*int32)(unsafe.Add(a, _consts[17]))
	cF = jg
	cG = jh
	cH = x + 12
	goto cK
cL:
	eL = 1
	m.StepsLeft = b - 1
	jj = Fn6986(m, cF, cG, eL, cH)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == eL {
		cI = cF
		cJ = cG
		cK = cH
		cL = bq
		cM = 2
		goto p
	}
	goto y
cM:
	m.G0 = x + 16
	goto z
au:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eM != 0 {
		c = v + 1
		dn = eM
		do = br
		dp = bs
		dq = bt
		dr = bu
		L = bv
		goto P
	}
	goto av
aw:
	m.G0 = f + 192
	m.StepsLeft = b
	return D
}
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c7, c8, c9, da, db, z, dc, dd, de, df, dg, dh, di, P, v int32
	var bE, aK, bF, bG, A, dj, dk, dl, dm, dn, do, dp, c, dq, dr, aL int32
	var bH, bI, ds, B, p, q, dt, bJ, ad, du, dv, dw, dx, dy, Q, dz int32
	var dA, dB, dC, dD, aM, aN, ae, bK, bL, dE, dF, dG, dH, dI, dJ, dK int32
	var bM, dL, dM, aO, bN, dN, dO, dP, aP, aQ, dQ, bO, dR, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, R, d0, d1, d2, bQ, d3, e, d4, aR, d5 int32
	var d6, af, d7, bR, bS, d8, bT, bU, aS, S, ag, ah, d9, ai, aT, aU int32
	var ea, eb, ec, bV, ed, ee, aV, bW, bX, bY, bZ, r, o, aW, E, n int32
	var ef, aj, eg, eh, ei, ej, ek, aX, el, em, en, T, aY, b0, eo, ep int32
	var eq, er, es, et, eu, b1, ev, ew, F, aZ, a0, ex, b2, ey, ez, b3 int32
	var eA, eB, eC, eD, eE, eF, eG, a1, eH, eI, eJ, b4, eK, G, eL, eM int32
	var C, b5, eN, eO, eP, w, eQ, ak, eR, eS, eT, eU, eV, al, eW, eX int32
	var eY, eZ, x, H, U, b6, e0, e1, e2, e3, e4, e5, e6, a2, e7, I int32
	var e8, e9, b7, b8, b9, am, an, fa, a3, ca, fb, cb, fc, fd, fe, cc int32
	var ff, cd, ao, ap, fg, fh, a4, fi, ce, fj, fk, cf, cg, ch, ci, fl int32
	var fm, fn, fo, fp, fq, aq, fr, fs, ft, cj, fu, d, fv, fw, fx, a5 int32
	var fy, fz, fA, fB, ar, J, fC, ck, fD, fE, as, a6, at, fF, fG, fH int32
	var fI, fJ, fK, cl, fL, fM, au, a7, fN, fO, fP, fQ, fR, fS, fT, a8 int32
	var fU, cm, fV, fW, a9, fX, cn, fY, fZ, co, cp, f0, f1, f2, f3, f4 int32
	var f5, cq, f6, f7, f8, f9, ga, ba, av, K, gb, gc, s, gd, cr, ge int32
	var gf, gg, gh, gi, cs, gj, gk, V, ct, gl, gm, gn, gp, gq, gr, gs int32
	var cu, gt, gu, bb, gv, cv, gw, gx, cw, gy, gz, gA, gB, gC, gD, gE int32
	var cx, gF, gG, gH, cy, gI, L, gJ, gK, y, gL, gM, gN, t, gO, cz int32
	var gP, gQ, gR, gS, gT, bc, gU, gV, gW, bd, aw, cA, gX, gY, gZ, g0 int32
	var g1, g2, g3, cB, g4, g5, be, g6, cC, g7, g8, g9, ha, hb, hc, hd int32
	var he, bf, hf, hg, hh, hi, hj, bg, hk, hl, hm, hn, ho, bh, hp, hq int32
	var hr, bi, u, cD, hs, ht, hu, hv, hw, hx, hy, bj, hz, hA, bk, cE int32
	var ax, hB, hC, hD, cF, hE, hF, bl, hG, ay, hH, hI, cG, hJ, cH, hK int32
	var cI, cJ, hL, hM, hN, hO, hP, hQ, bm, hR, hS, hT, cK, hU, cL, hV int32
	var hW, az, hX, cM, hY, hZ, h0, h1, h2, bn, h3, h4, h5, bo, bp, cN int32
	var h6, h7, h8, h9, ia, ib, ic, bq, id, ie, W, ig, aA, aB, ih, cO int32
	var ii, ij, cP, ik, aC, il, br, im, in, cQ, io, cR, cS, ip, iq, ir int32
	var is, it, iu, bs, iv, iw, ix, cT, iy, aD, iz, iA, iB, iC, iD, iE int32
	var iF, iG, bt, iH, iI, iJ, iK, iL, iM, iN, iO, cU, iP, iQ, iR, iS int32
	var iT, iU, iV, cV, iW, iX, iY, iZ, i0, i1, i2, bu, aE, bv, bw, bx int32
	var i3, i4, X, aF, aG, aH, aI, i5, Y, Z, aa, N, ab, ac, i6, i7 int32
	var i8, cW, by, cX, cY, cZ, c0, i9, ja, jb, bz, bA, jc, jd, je, jf int32
	var jg, jh, c1, ji, jj, aJ, bB, jk, jl, jm, jn, jo, jp, jq, bC, jr int32
	var c2, js, jt, bD, ju, c3, jv, jw, c4, c5, jx, jy, jz, jA, jB, jC int32
	var c6, jD, jE, jF, jG, jH, f, g, h, i, j, k, l, jI, jJ, jK int32
	var jL, jM, jN, D, jO, jP, jQ int32
	_ = g7
	O = 0
	c7 = m.G1
	if c7 == 2 {
		goto r
	}
	P = l0
	v = l1
	bE = l2
	aK = O
	bF = O
	bG = O
	A = O
s:
	dj = m.G1
	if dj == 2 {
		goto t
	}
	c = O
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	B = bE
	p = bF
	q = bG
w:
	dt = m.G1
	bJ = 0
	if base.B2i32(dt == bJ)|base.B2i32(c == bJ) != 0 {
		goto x
	}
	e = aK
y:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	af = P
C:
	d7 = m.G1
	if d7 == 0 {
		goto D
	}
	aS = af
	S = v
	ag = B
	ah = A
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aU = aS
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	bV = aU
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	r = bV
	o = S
	aW = ag
	E = q
	n = ah
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 3) != 0 {
		goto N
	}
	G = e
O:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto P
	}
	C = base.B2i32(G <= 0)
Q:
	if C != 0 {
		goto R
	}
	b5 = 1
S:
	if b5 != 0 {
		goto T
	}
	bu = r
	aE = o
	bv = C
	bw = G
	bx = E
U:
	i3 = m.G1
	if i3 == 0 {
		goto V
	}
W:
	X = bu
	aF = aE
	aG = bv
	aH = bw
	aI = bx
b:
	i5 = m.G1
	if i5 == 0 {
		goto X
	}
	Y = X
	Z = aF
	aa = aG
	N = aH
	ab = aI
	ac = n
c:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(c == 14) != 0 {
		goto Y
	}
Z:
	i8 = m.G1
	if i8 == 0 {
		goto aa
	}
	cW = Y
	by = Z
	cX = aa
	cY = N
	cZ = ab
	c0 = ac
ab:
	i9 = m.G1
	if i9 == 0 {
		goto ac
	}
	bz = cW
	bA = cY
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 15) != 0 {
		goto ae
	}
af:
	jH = m.G1
	if jH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+24))
	di = *(*int32)(unsafe.Add(a, uint32(z)+4))
	P = dc
	v = di
	bE = dd
	aK = de
	bF = df
	bG = dg
	A = dh
	goto s
a:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = l
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = k
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 28
	m.StepsLeft = b
	return 0
t:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	c = dp
	goto u
v:
	dr = m.G0
	aL = dr - 32
	m.G0 = aL
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bH
	bI = bH + 28
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	B = bI
	p = aL
	q = ds
	goto w
x:
	ad = 0
	du = m.G1
	if du == 2 {
		goto ah
	}
	aM = ad
	aN = 96
	ae = 17995628
	bK = ad
	bL = ad
ai:
	dE = m.G1
	if dE == 2 {
		goto aj
	}
	bM = ad
ak:
	dL = m.G1
	if dL == 0 {
		goto al
	}
	aP = bK
	aQ = bL
am:
	dQ = m.G1
	bO = 0
	if base.B2i32(dQ == bO)|base.B2i32(bM == bO) != 0 {
		goto an
	}
	bP = ae
ao:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		f = P
		g = v
		h = B
		i = aK
		j = q
		k = A
		l = 0
		goto a
	}
	e = bQ
	goto y
ah:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aM = dz
	aN = dA
	ae = dB
	bK = dD
	bL = dC
	goto ai
aq:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aP
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bQ = 0
	goto e
aj:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bM = dK
	goto ak
al:
	dM = m.G0
	aO = dM - 16
	m.G0 = aO
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bN
	dN = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	aP = dP
	aQ = aO
	goto am
an:
	m.StepsLeft = b - 1
	dR = Fn2750(m, aP, aM, aN, ae)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aq
	}
	bP = dR
	goto ao
ap:
	m.G0 = aQ + 16
	bQ = bP
	goto e
z:
	aR = 1
	m.StepsLeft = b - 1
	Fn4819(m, P, v, aR, e)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aR {
		f = P
		g = v
		h = B
		i = e
		j = q
		k = A
		l = aR
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = e
	af = base.B2i32(e == 0)
	goto C
D:
	if af != 0 {
		Y = af
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bR = e & 3
	if bR != 0 {
		Y = bR
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = base.B2i32(bS&31 != 12)
	if bS&31 != 12 {
		Y = d8
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bU = bT & -2
	aS = bU
	S = e + 20
	ag = bU
	ah = bT
	goto E
F:
	ai = aS
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 17995628 {
		bV = ai
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aT != 0 {
		ai = aT
		goto ar
	}
	aU = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn2295(m, ag, 17995628)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = aU
		g = S
		h = ag
		i = e
		j = q
		k = ah
		l = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ah&1 == 0 {
		goto as
	}
	aV = S
at:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	bW = q + 144
	bX = 2
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = aV + 36
	bZ = p + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	r = bX
	o = aV
	aW = bY
	E = bZ
	n = bW
	goto M
as:
	ee = *(*int32)(unsafe.Add(a, uint32(S)))
	aV = ee
	goto at
N:
	aj = 0
	eg = m.G1
	if eg == 2 {
		goto au
	}
	T = e
	aY = aj
	b0 = aj
av:
	eo = m.G1
	if eo == 2 {
		goto aw
	}
	b1 = aj
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	aZ = aY
	a0 = b0
az:
	ex = m.G1
	b2 = 0
	if base.B2i32(ex == b2)|base.B2i32(b1 == b2) != 0 {
		goto aA
	}
	b3 = T
aB:
	eA = m.G1
	if eA == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		f = r
		g = o
		h = aW
		i = e
		j = E
		k = n
		l = 3
		goto a
	}
	G = b4
	goto O
au:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aX)))
	em = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	T = el
	aY = em
	b0 = en
	goto av
aD:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b4 = 0
	goto f
aw:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = eu
	goto ax
ay:
	ew = m.G0
	F = ew - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	aZ = F + 4
	a0 = F
	goto az
aA:
	m.StepsLeft = b - 1
	ey = Fn2426(m, 2894, aZ, 2895, T)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aD
	}
	b3 = ey
	goto aB
aC:
	m.G0 = a0 + 16
	b4 = b3
	goto f
P:
	C = aW
	goto Q
R:
	b5 = eL
	goto S
T:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 4) != 0 {
		goto aE
	}
	w = G
aF:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 5) != 0 {
		goto aG
	}
	d = E
aH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 6) != 0 {
		goto aI
	}
	a5 = C
aJ:
	fy = m.G1
	if fy == 0 {
		goto aK
	}
	ar = a5
	J = w
aL:
	fC = m.G1
	if fC == 0 {
		goto aM
	}
	as = r
	a6 = ar
	at = J
aN:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 7) != 0 {
		goto aO
	}
aP:
	ga = m.G1
	if ga == 0 {
		goto aQ
	}
	ba = as
	av = a6
	K = at
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	s = o
aT:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 8) != 0 {
		goto aU
	}
	L = ba
aV:
	gJ = m.G1
	if gJ == 0 {
		goto aW
	}
	y = av
aX:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 9) != 0 {
		goto aY
	}
	t = K
aZ:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 10) != 0 {
		goto a0
	}
a1:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 11) != 0 {
		goto a2
	}
	cL = L
a3:
	hV = m.G1
	if hV == 0 {
		goto a4
	}
	az = cL
a5:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(c == 12) != 0 {
		goto a6
	}
	aD = az
a7:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
a9:
	i2 = m.G1
	if i2 == 0 {
		goto ba
	}
	bu = aD
	aE = s
	bv = y
	bw = t
	bx = d
	goto U
aE:
	m.StepsLeft = b - 1
	eO = Fn4808(m, G, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = r
		g = o
		h = C
		i = G
		j = E
		k = n
		l = 4
		goto a
	}
	w = eO
	goto aF
aG:
	ak = 0
	eR = m.G1
	if eR == 2 {
		goto bb
	}
	x = w
	H = 17995564
	U = ak
	b6 = ak
bc:
	e0 = m.G1
	if e0 == 2 {
		goto bd
	}
	a2 = ak
be:
	e7 = m.G1
	if e7 != 0 {
		goto bf
	}
	I = base.B2i32(x == 0)
bg:
	e8 = m.G1
	if e8 == 0 {
		goto bh
	}
	b9 = ak
	am = U
	an = I
bi:
	fa = m.G1
	if fa == 0 {
		goto bj
	}
bk:
	fb = m.G1
	cb = 0
	if base.B2i32(fb == cb)|base.B2i32(a2 == cb) != 0 {
		goto bl
	}
bm:
	fd = m.G1
	if fd == 0 {
		goto bn
	}
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	ao = am
	ap = an
d:
	fg = m.G1
	if fg == 0 {
		goto bq
	}
	a4 = H
br:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a2 == 1) != 0 {
		goto bs
	}
bt:
	fk = m.G1
	if fk == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fu = m.G1
	if fu == 1 {
		f = r
		g = o
		h = C
		i = w
		j = E
		k = n
		l = 5
		goto a
	}
	d = cj
	goto aH
bb:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	eX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = eW
	H = eX
	U = eZ
	b6 = eY
	goto bc
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ci
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cg
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cj = 0
	goto g
bd:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	a2 = e6
	goto be
bf:
	I = b6
	goto bg
bh:
	if I != 0 {
		ao = U
		ap = I
		goto d
	}
	if x&3 != 0 {
		ao = U
		ap = I
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e9&31 != 12 {
		ao = U
		ap = I
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	b8 = b7 & -2
	b9 = b8
	am = b7
	an = b8
	goto bi
bj:
	a3 = b9
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == a3 {
		goto bo
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if ca != 0 {
		a3 = ca
		goto bv
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn2295(m, an, H)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		cf = H
		cg = am
		ch = an
		ci = 0
		goto h
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cc = x + 20
	if am&1 != 0 {
		goto bw
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ff
bx:
	cj = cd
	goto g
bw:
	cd = cc
	goto bx
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = fh
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2296(m, x, a4)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fj = m.G1
	if fj == ce {
		cf = a4
		cg = ao
		ch = ap
		ci = ce
		goto h
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	fw = Fn4351(m, w)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = r
		g = o
		h = C
		i = w
		j = d
		k = n
		l = 6
		goto a
	}
	a5 = fw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	fz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fz != 0 {
		fA = int32(*(*uint16)(unsafe.Add(a, uint32(o+32))))
		fB = *(*int32)(unsafe.Add(a, uint32(d+8)))
		ar = base.B2i32(fB == 0)
		J = fA & 4096
		goto aL
	}
	X = 6
	aF = o
	aG = a5
	aH = w
	aI = d
	goto b
aM:
	if ar != 0 {
		ba = r
		av = ar
		K = J
		goto aR
	}
	ck = base.B2i32(J == 0)
	if J == 0 {
		X = r
		aF = o
		aG = ck
		aH = J
		aI = d
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	fE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = fE
	a6 = ck
	at = fD
	goto aN
aO:
	fG = m.G1
	if fG == 2 {
		goto by
	}
	au = as
	a7 = at
bz:
	fN = m.G1
	if fN == 2 {
		goto bA
	}
	a8 = 0
bB:
	fU = m.G1
	cm = 0
	if base.B2i32(fU == cm)|base.B2i32(a8 == cm) != 0 {
		goto bC
	}
	a9 = au
bD:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(a8 == 1) != 0 {
		goto bE
	}
bF:
	fZ = m.G1
	if fZ == 0 {
		goto bG
	}
bH:
	f9 = m.G1
	if f9 == 1 {
		f = as
		g = o
		h = a6
		i = at
		j = d
		k = n
		l = 7
		goto a
	}
	goto aP
by:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	au = fL
	a7 = fM
	goto bz
i:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cp
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a7
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto bH
bA:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	a8 = fT
	goto bB
bC:
	m.StepsLeft = b - 1
	fV = Fn2370(m, au, a7)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		co = au
		cp = 0
		goto i
	}
	a9 = fV
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn2398(m, a9)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fY = m.G1
	if fY == cn {
		co = a9
		cp = cn
		goto i
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if K != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(o)))
		s = gc
		goto aT
	}
	X = 0
	aF = o
	aG = av
	aH = K
	aI = d
	goto b
aU:
	cr = 0
	ge = m.G1
	if ge == 2 {
		goto bI
	}
	V = 16840989
	ct = cr
bJ:
	gl = m.G1
	if gl == 2 {
		goto bK
	}
	cu = cr
bL:
	gt = m.G1
	if gt == 0 {
		goto bM
	}
	bb = ct
bN:
	gv = m.G1
	cv = 0
	if base.B2i32(gv == cv)|base.B2i32(cu == cv) != 0 {
		goto bO
	}
	cw = V
bP:
	gy = m.G1
	if gy == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gI = m.G1
	if gI == 1 {
		f = ba
		g = s
		h = av
		i = K
		j = d
		k = n
		l = 8
		goto a
	}
	L = cy
	goto aV
bI:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cs)))
	gk = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	V = gj
	ct = gk
	goto bJ
bR:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = V
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bb
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cy = 0
	goto j
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cu = gs
	goto bL
bM:
	m.StepsLeft = b - 1
	gu = Fn8120(m, V)
	a = m.M
	b = m.StepsLeft
	bb = gu
	goto bN
bO:
	m.StepsLeft = b - 1
	gw = Fn5825(m, V, bb)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bR
	}
	cw = gw
	goto bP
bQ:
	cy = cw
	goto j
aW:
	gK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = gK
	goto aX
aY:
	m.StepsLeft = b - 1
	gM = Fn4883(m, L, y)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = L
		g = s
		h = y
		i = K
		j = d
		k = n
		l = 9
		goto a
	}
	t = gM
	goto aZ
a0:
	cz = 0
	gP = m.G1
	if gP == 2 {
		goto bS
	}
	bd = t
	aw = 16954926
	cA = cz
bT:
	gX = m.G1
	if gX == 2 {
		goto bU
	}
	cB = cz
bV:
	g4 = m.G1
	if g4 == 0 {
		goto bW
	}
	be = cA
bX:
	g6 = m.G1
	cC = 0
	if base.B2i32(g6 == cC)|base.B2i32(cB == cC) != 0 {
		goto bY
	}
k:
	hi = m.G1
	if hi == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 10
		goto a
	}
	goto a1
bS:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)))
	gV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = gU
	aw = gV
	cA = gW
	goto bT
bZ:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	goto k
bU:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cB = g3
	goto bV
bW:
	m.StepsLeft = b - 1
	g5 = Fn8120(m, aw)
	a = m.M
	b = m.StepsLeft
	be = g5
	goto bX
bY:
	m.StepsLeft = b - 1
	g7 = Fn5839(m, bd, aw, be)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bZ
	}
	goto k
a2:
	bg = 0
	hk = m.G1
	if hk == 2 {
		goto b0
	}
	bi = t
	u = s
	cD = bg
b1:
	hs = m.G1
	if hs == 2 {
		goto b2
	}
	bj = bg
b3:
	hz = m.G1
	if hz == 0 {
		goto b4
	}
	cE = bg
	ax = cD
b5:
	hB = m.G1
	if hB == 0 {
		goto b6
	}
b7:
	hD = m.G1
	cF = 0
	if base.B2i32(hD == cF)|base.B2i32(bj == cF) != 0 {
		goto b8
	}
	bl = u
b9:
	hG = m.G1
	if hG == 0 {
		goto ca
	}
cb:
	ay = bl
cc:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(bj == 1) != 0 {
		goto cd
	}
	cH = ay
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hU = m.G1
	if hU == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 11
		goto a
	}
	cL = cK
	goto a3
b0:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bh)))
	hq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = hp
	u = hq
	cD = hr
	goto b1
m:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cJ
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = ax
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	cK = 0
	goto l
b2:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bj = hy
	goto b3
b4:
	hA = m.G0
	bk = hA - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = u
	cE = base.B2i32(u == 0)
	ax = bk
	goto b5
b6:
	if cE != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if hC&31 == 5 {
		ay = u
		goto cc
	}
n:
	goto b7
b8:
	m.StepsLeft = b - 1
	hE = Fn4368(m, u, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cI = u
		cJ = 0
		goto m
	}
	bl = hE
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bl
	goto cb
cd:
	m.StepsLeft = b - 1
	hI = Fn5907(m, bi, ay)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hJ = m.G1
	if hJ == cG {
		cI = ay
		cJ = cG
		goto m
	}
	cH = hI
	goto ce
cf:
	m.G0 = ax + 16
	cK = cH
	goto l
a4:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	hW = *(*int32)(unsafe.Add(a, _consts[32]))
	az = hW
	goto a5
a6:
	cM = 0
	hY = m.G1
	if hY == 2 {
		goto cg
	}
	bo = az
	bp = t
	cN = cM
ch:
	h6 = m.G1
	if h6 == 2 {
		goto ci
	}
	bq = cM
cj:
	id = m.G1
	if id == 0 {
		goto ck
	}
	aA = bp
	aB = cN
cl:
	ih = m.G1
	cO = 0
	if base.B2i32(ih == cO)|base.B2i32(bq == cO) != 0 {
		goto cm
	}
	cP = aA
cn:
	ik = m.G1
	if ik != 0 {
		goto co
	}
	aC = aB + 8
cp:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(bq == 1) != 0 {
		goto cq
	}
	cQ = aC
cr:
	io = m.G1
	if io == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iy = m.G1
	if iy == 1 {
		f = az
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 12
		goto a
	}
	aD = cT
	goto a7
cg:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = h3
	bp = h5
	cN = h4
	goto ch
p:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = cS
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aB
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	cT = 0
	goto o
ci:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bq = ic
	goto cj
ck:
	ie = m.G0
	W = ie - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bp
	ig = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ig
	aA = W + 8
	aB = W
	goto cl
cm:
	m.StepsLeft = b - 1
	ii = Fn5880(m, aA)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cR = aA
		cS = 0
		goto p
	}
	cP = ii
	goto cn
co:
	aC = cP
	goto cp
cq:
	br = 1
	m.StepsLeft = b - 1
	im = Fn4361(m, br, aC, bo)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == br {
		cR = aC
		cS = br
		goto p
	}
	cQ = im
	goto cr
cs:
	m.G0 = aB + 16
	cT = cQ
	goto o
a8:
	iA = m.G1
	if iA == 2 {
		goto ct
	}
	bt = aD
cu:
	iH = m.G1
	iI = m.G1
	if iI == 2 {
		goto cv
	}
	cU = 0
cw:
	if base.B2i32(iH == 0)|base.B2i32(cU == 0) != 0 {
		goto cx
	}
cy:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
cA:
	i1 = m.G1
	if i1 == 1 {
		f = aD
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 13
		goto a
	}
	goto a9
ct:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bt = iG
	goto cu
cB:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + cV
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = bt
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + cV
	goto cA
cv:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	cU = iO
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn2410(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cB
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+33))))
	if i4&16 != 0 {
		cW = bu
		by = aE
		cX = bv
		cY = bw
		cZ = bx
		c0 = n
		goto ab
	}
	goto W
X:
	m.G0 = p + 32
	m.StepsLeft = b
	return X
Y:
	m.StepsLeft = b - 1
	Fn2296(m, N, 16843307)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = Y
		g = Z
		h = aa
		i = N
		j = ab
		k = ac
		l = 14
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	jb = *(*int32)(unsafe.Add(a, _consts[40]))
	bz = jb
	bA = ja
	goto ad
ae:
	jd = m.G1
	if jd == 2 {
		goto cC
	}
	aJ = bz
	bB = bA
cD:
	jk = m.G1
	if jk == 2 {
		goto cE
	}
	bC = 0
cF:
	jr = m.G1
	c2 = 0
	if base.B2i32(jr == c2)|base.B2i32(bC == c2) != 0 {
		goto cG
	}
	bD = aJ
cH:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bC == 1) != 0 {
		goto cI
	}
cJ:
	jw = m.G1
	if jw == 0 {
		goto cK
	}
cL:
	jG = m.G1
	if jG == 1 {
		f = bz
		g = by
		h = cX
		i = bA
		j = cZ
		k = c0
		l = 15
		goto a
	}
	goto af
cC:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 8
	jh = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c1)))
	jj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = ji
	bB = jj
	goto cD
q:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = c5
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c4
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bB
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 8
	goto cL
cE:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	bC = jq
	goto cF
cG:
	m.StepsLeft = b - 1
	js = Fn2370(m, aJ, bB)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		c4 = aJ
		c5 = 0
		goto q
	}
	bD = js
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn2398(m, bD)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	jv = m.G1
	if jv == c3 {
		c4 = bD
		c5 = c3
		goto q
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dH, dI, dJ, dK, dL, v, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, g, d, B, C, a9, D, b1, b2, b3, b4, dW, dX, dY, dZ, d0 int32
	var d1, d2, h, d3, d4, ba, x, e, bb, d5, aq, b5, ar, as, d6, b6 int32
	var b7, at, d7, d8, d9, ea, eb, au, ec, ed, ee, ef, bc, b8, b9, ca int32
	var eg, eh, ei, ej, ek, el, em, cb, en, eo, bd, Y, ep, E, eq, er int32
	var es, et, eu, ev, cc, ew, ex, be, ey, cd, ez, bf, eA, av, bg, bh int32
	var bi, eB, ce, cf, eC, eD, eE, eF, eG, eH, eI, eJ, aw, eK, eL, eM int32
	var eN, eO, Z, t, eP, cg, ch, eQ, ax, bj, eR, eS, bk, eT, eU, ay int32
	var ci, cj, A, az, y, eV, ck, cl, aA, aB, eW, aa, eX, eY, eZ, e0 int32
	var e1, F, e2, e3, e4, e5, e6, e7, e8, bl, ab, bm, cm, cn, aC, aD int32
	var e9, fa, fb, fc, fd, fe, ff, aE, fg, fh, co, aF, aG, fi, fj, aH int32
	var fk, cp, cq, fl, fm, ac, fn, cr, aI, fo, cs, fp, ct, fq, P, fr int32
	var cu, fs, cv, bn, bo, ft, fu, fv, bp, fw, bq, br, bs, bt, bu, fx int32
	var fy, fz, fA, fB, fC, G, fD, fE, fF, cw, cx, fG, cy, cz, H, fH int32
	var aJ, aK, fI, fJ, fK, i, fL, ad, fM, aL, fN, cA, cB, cC, fO, aM int32
	var fP, cD, aN, fQ, fR, fS, fT, fU, aO, fV, fW, fX, fY, bv, cE, cF int32
	var cG, fZ, f0, f1, f2, f3, f4, f5, cH, f6, f7, bw, ae, f8, I, f9 int32
	var ga, gb, gc, gd, ge, cI, gf, gg, bx, gh, cJ, gi, by, gj, aP, bz int32
	var bA, bB, gk, cK, cL, gl, gm, gn, gp, gq, gr, gs, gt, aQ, gu, gv int32
	var gw, gx, gy, j, gz, cM, gA, Q, gB, J, gC, gD, gE, gF, cN, gG int32
	var gH, bC, gI, cO, gJ, bD, gK, gL, cP, R, gM, gN, cQ, gO, gP, cR int32
	var cS, bE, gQ, gR, bF, cT, gS, aR, aS, gT, gU, gV, c, gW, gX, gY int32
	var gZ, S, u, f, g0, g1, g2, g3, g4, g5, g6, g7, cU, g8, g9, z int32
	var ha, hb, af, bG, hc, hd, he, hf, ag, cV, bH, hg, hh, ah, bI, hi int32
	var hj, hk, hl, hm, cW, hn, ho, hp, hq, hr, hs, ht, hu, hv, bJ, hw int32
	var cX, cY, cZ, hx, aT, hy, aU, hz, c0, hA, hB, hC, hD, hE, c1, hF int32
	var hG, K, c2, hH, hI, hJ, hK, hL, hM, hN, c3, hO, hP, bK, hQ, hR int32
	var bL, hS, c4, c5, hT, hU, c6, c7, hV, hW, hX, hY, hZ, h0, h1, c8 int32
	var h2, h3, h4, c9, h5, L, h6, T, h7, h8, h9, ia, ib, aV, ic, da int32
	var id, ie, ig, ih, ii, db, ij, ik, N, U, il, im, in, io, ip, iq int32
	var ir, dc, is, dd, it, iu, de, iv, iw, ix, iy, iz, iA, iB, iC, df int32
	var iD, iE, iF, dg, iG, bM, iH, dh, bN, iI, di, dj, bO, V, iJ, W int32
	var iK, iL, iM, iN, aW, iO, iP, iQ, iR, iS, aX, iT, iU, iV, iW, bP int32
	var dk, dl, dm, iX, iY, iZ, i0, i1, i2, i3, dn, i4, i5, bQ, ai, i6 int32
	var O, i7, i8, i9, ja, jb, jc, do, jd, je, bR, jf, dp, jg, bS, jh int32
	var aY, bT, bU, bV, ji, dq, dr, jj, jk, jl, jm, jn, jo, jp, jq, aZ int32
	var jr, js, jt, ju, jv, ds, dt, a0, a1, aj, a2, a3, a4, a5, jw, a6 int32
	var ak, al, am, an, ao, ap, jx, jy, a7, jz, jA, jB, du, dv, bW, dw int32
	var dx, dy, dz, jC, bX, jD, dA, jE, jF, jG, jH, jI, dB, jJ, jK, bY int32
	var dC, jL, jM, jN, jO, jP, jQ, jR, dD, jS, jT, a8, jU, bZ, b0, jV int32
	var dE, jW, jX, jY, jZ, j0, j1, j2, j3, dF, j4, j5, j6, j7, j8, k int32
	var l, n, o, p, q, r, s, j9, ka, kb, kc, kd, ke, w, kf, kg int32
	var kh int32
	var dG, ki, kj int64
	X = 0
	dH = m.G1
	if dH == 2 {
		goto C
	}
	g = l0
	d = l1
	B = l2
	C = l3
	a9 = l4
	D = l5
	b1 = X
	b2 = X
	b3 = X
	b4 = X
D:
	dW = m.G1
	if dW == 2 {
		goto E
	}
	h = X
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	x = b1
	e = b2
	bb = b3
H:
	d5 = m.G1
	if d5|bb == 0 {
		goto I
	}
	ar = bb
	as = b4
J:
	d6 = m.G1
	b6 = 0
	if base.B2i32(d6 == b6)|base.B2i32(h == b6) != 0 {
		goto K
	}
L:
	eO = m.G1
	if eO == 0 {
		goto M
	}
	Z = ar
	t = as
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	A = B
	az = C
	y = Z
P:
	eV = m.G1
	if eV == 0 {
		goto Q
	}
	aA = az
	aB = x
R:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	cy = aB
T:
	cz = aA
	H = cy
U:
	fH = m.G1
	if fH == 0 {
		goto V
	}
	aJ = A
	aK = cz
W:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
	i = aJ
Y:
	fL = m.G1
	if fL != 0 {
		goto Z
	}
	ad = base.B2i32(i != -1)
aa:
	fM = m.G1
	if fM == 0 {
		goto ab
	}
	aM = g
ac:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
ae:
	gy = m.G1
	if gy == 0 {
		a0 = aM
		a1 = d
		aj = i
		a2 = ad
		a3 = H
		a4 = y
		a5 = t
		goto d
	}
	j = aM
af:
	gz = m.G1
	if gz == 0 {
		goto ag
	}
	aR = ad
	aS = H
ah:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(h == 4) != 0 {
		goto ai
	}
	c = aS
aj:
	gW = m.G1
	if gW == 0 {
		goto ak
	}
	S = aR
	u = y
	f = t
al:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 5) != 0 {
		goto am
	}
an:
	hv = m.G1
	if hv == 0 {
		goto ao
	}
	aT = S
ap:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	aU = aT
ar:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	L = d
at:
	h6 = m.G1
	if h6 == 0 {
		goto au
	}
	T = aU
av:
	h7 = m.G1
	if h7 == 0 {
		goto aw
	}
ax:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 7) != 0 {
		goto ay
	}
e:
	ia = m.G1
	if ia == 0 {
		goto az
	}
	aV = L
aA:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(h == 8) != 0 {
		goto aB
	}
	bM = aV
aC:
	iH = m.G1
	if iH == 0 {
		bO = bM
		V = T
		goto n
	}
	dh = bM
	bN = T
aD:
	iI = m.G1
	if iI == 0 {
		goto aE
	}
	dj = dh
aF:
	bO = dj
	V = bN
n:
	iJ = m.G1
	if iJ == 0 {
		goto aG
	}
	W = bO
aH:
	iK = m.G1
	if iK == 0 {
		goto aI
	}
aJ:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
f:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 10) != 0 {
		goto aL
	}
aM:
	jv = m.G1
	if jv == 0 {
		goto aN
	}
	dt = j
aO:
	a0 = dt
	a1 = W
	aj = i
	a2 = V
	a3 = c
	a4 = u
	a5 = f
d:
	jw = m.G1
	if jw == 0 {
		goto aP
	}
	a6 = a0
	ak = a1
	al = aj
	am = a2
	an = a3
	ao = a4
	ap = a5
g:
	jx = m.G1
	if jx == 0 {
		goto aQ
	}
	a7 = a6
aR:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
aT:
	jB = m.G1
	if jB == 0 {
		goto aU
	}
	du = a7
	dv = ak
	bW = al
	dw = am
	dx = an
	dy = ao
	dz = ap
aV:
	jC = m.G1
	if jC != 0 {
		goto aW
	}
	bX = bW << 1
aX:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
aZ:
	j8 = m.G1
	if j8 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 40
	dL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = dM
	d = dV
	B = dN
	C = dO
	a9 = dP
	D = dQ
	b1 = dR
	b2 = dS
	b3 = dT
	b4 = dU
	goto D
a:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = s
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 40
	m.StepsLeft = b
	return 0
E:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	h = d2
	goto F
G:
	d4 = m.G0
	ba = d4 - 32
	m.G0 = ba
	x = ba
	e = ba
	bb = base.B2i32(B < 0)
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b5 = base.B2i32(B <= aq)
	if B <= aq {
		Z = b5
		t = aq
		goto N
	}
	ar = b5
	as = aq
	goto J
K:
	b7 = 2
	at = 0
	d7 = m.G1
	if d7 == b7 {
		goto a1
	}
	bc = b7
	b8 = at
	b9 = at
	ca = at
a2:
	eg = m.G1
	if eg == 2 {
		goto a3
	}
	cb = at
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	bg = b8
	bh = b9
	bi = ca
a6:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(cb == ce) != 0 {
		goto a7
	}
a8:
	eD = m.G1
	if eD == 0 {
		goto a9
	}
o:
	eN = m.G1
	if eN == 1 {
		k = g
		l = d
		n = B
		o = C
		p = x
		q = ar
		r = as
		s = 0
		goto a
	}
	goto L
a1:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	ed = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bc = ec
	b8 = ed
	b9 = ef
	ca = ee
	goto a2
ba:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bc
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bh
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto o
a3:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cb = em
	goto a4
a5:
	eo = m.G0
	bd = eo - 16
	m.G0 = bd
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = Y
	ep = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	E = ep
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if eq != 0 {
		goto bc
	}
bd:
	es = *(*int32)(unsafe.Add(a, uint32(E+16)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et&2147418113 == 1717960705 {
		goto be
	}
	cc = E + 28
	ew = *(*int32)(unsafe.Add(a, uint32(Y)))
	ex = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if uint32(cc) < uint32(ew+ex<<2) {
		E = cc
		goto bb
	}
	av = 0
h:
	bg = av
	bh = Y
	bi = bd
	goto a6
bf:
	be = *(*int32)(unsafe.Add(a, uint32(E+16)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ey&2 != 0 {
		av = be
		goto h
	}
	cd = be
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cd-4)))
	bf = ez & -4
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if eA&2 == 0 {
		cd = bf
		goto bg
	}
	av = bf
	goto h
bc:
	er = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if er != 0 {
		goto bf
	}
	goto bd
be:
	eu = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+4)))
	av = ev
	goto h
a7:
	cf = 1
	m.StepsLeft = b - 1
	Fn6927(m, bh, bg, cf, bc)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == cf {
		goto ba
	}
	goto a8
a9:
	m.G0 = bi + 16
	goto o
M:
	a0 = g
	a1 = d
	aj = -1
	a2 = C
	a3 = x
	a4 = ar
	a5 = as
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	if C != 0 {
		goto bh
	}
	cg = t
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	eQ = base.B2i32(ch&2 == 0)
	if ch&2 == 0 {
		a6 = g
		ak = d
		al = eQ
		am = C
		an = x
		ao = Z
		ap = t
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ax == 0 {
		a6 = g
		ak = d
		al = ax
		am = C
		an = x
		ao = Z
		ap = t
		goto g
	}
	bj = ax + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if eR&32 != 0 {
		goto bj
	}
	bk = bj
bk:
	eT = base.B2i32(bk == 0)
	if bk == 0 {
		a6 = g
		ak = d
		al = eT
		am = bj
		an = x
		ao = Z
		ap = t
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ay = eU + 1
	ci = 4
	if ci < ay {
		goto bl
	}
	cj = ci
bm:
	A = cj
	az = ay
	y = base.B2i32(127 < ay)
	goto P
bh:
	cg = 0
	goto bi
bj:
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = eS
	goto bk
bl:
	cj = ay
	goto bm
Q:
	if y == 0 {
		goto bn
	}
	if 536870912 <= uint32(az) {
		du = g
		dv = d
		bW = A
		dw = az
		dx = x
		dy = y
		dz = t
		goto aV
	}
	aA = A << 3
	aB = e + 20
	goto R
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	ck = (A<<3 + 15) & -16
	cl = x - ck
	m.G0 = cl
	cz = ck
	H = cl
	goto U
S:
	aa = 0
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	bl = aB
	ab = aA
	bm = 1
	cm = aa
	cn = aa
	aC = aa
	aD = aa
bp:
	e9 = m.G1
	if e9 == 2 {
		goto bq
	}
	aE = aa
br:
	fg = m.G1
	if fg == 0 {
		goto bs
	}
	aF = cm
	aG = cn
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
	aH = bl
bv:
	fk = m.G1
	cp = 0
	if base.B2i32(fk == cp)|base.B2i32(aE == cp) != 0 {
		goto bw
	}
bx:
	fm = m.G1
	if fm == 0 {
		goto by
	}
	ac = aH
bz:
	fn = m.G1
	if fn == 0 {
		goto bA
	}
	aI = aF
bB:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aE == 1) != 0 {
		goto bC
	}
	P = aI
bD:
	fr = m.G1
	if fr == 0 {
		goto bE
	}
	bn = aC
	bo = aD
bF:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aE == 2) != 0 {
		goto bG
	}
	bp = ac
bH:
	fw = m.G1
	if fw == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cx = 1
	fG = m.G1
	if fG == cx {
		k = g
		l = d
		n = A
		o = aA
		p = aB
		q = y
		r = t
		s = cx
		goto a
	}
	cy = cw
	goto T
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 28
	e1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bl = e2
	ab = e8
	bm = e3
	cm = e4
	cn = e5
	aC = e6
	aD = e7
	goto bp
i:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bu
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bt
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 28
	cw = 0
	goto p
bq:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aE = ff
	goto br
bs:
	fh = m.G0
	co = fh - 16
	m.G0 = co
	aF = base.B2i32(0 <= ab)
	aG = co
	goto bt
bu:
	if aF != 0 {
		ac = bl
		goto bz
	}
	fj = *(*int32)(unsafe.Add(a, _consts[20]))
	aH = fj
	goto bv
bw:
	cq = 0
	m.StepsLeft = b - 1
	Fn2269(m, aH, 16934528, cq)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bq = aH
		br = aF
		bs = aC
		bt = aD
		bu = cq
		goto i
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cr
	aI = cr
	goto bB
bC:
	cs = 0
	m.StepsLeft = b - 1
	fp = Fn2735(m, aI, cs, 32794, 1610612736, cs, 16)
	a = m.M
	b = m.StepsLeft
	ct = 1
	fq = m.G1
	if fq == ct {
		bq = ac
		br = aI
		bs = aC
		bt = aD
		bu = ct
		goto i
	}
	P = fp
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn2745(m)
	a = m.M
	b = m.StepsLeft
	cu = P + 12
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(fs)
	cv = P + 4
	*(*int64)(unsafe.Add(a, uint32(cv))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = P
	bn = cu
	bo = cv
	goto bF
bG:
	m.StepsLeft = b - 1
	fu = Fn2867(m, ab)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bq = ac
		br = P
		bs = bn
		bt = bo
		bu = 2
		goto i
	}
	bp = fu
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(bm)
	m.G0 = aG + 16
	cw = bp
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H + A<<2
	aJ = e + 4
	aK = e + 24
	goto W
X:
	m.StepsLeft = b - 1
	fJ = Fn5227(m, g, d, 3177, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		k = g
		l = d
		n = aJ
		o = aK
		p = H
		q = y
		r = t
		s = 2
		goto a
	}
	i = fJ
	goto Y
Z:
	ad = aK
	goto aa
ab:
	if ad != 0 {
		j = g
		goto af
	}
	aL = e + 20
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fN == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = cB
	if cA == cB {
		goto q
	}
	cC = cA + 4
	fO = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(cC))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, fO)
	a = m.M
	b = m.StepsLeft
q:
	aM = aL
	goto ac
ad:
	cD = 2
	aN = 0
	fQ = m.G1
	if fQ == cD {
		goto bJ
	}
	bv = cD
	cE = aN
	cF = aN
	cG = aN
bK:
	fZ = m.G1
	if fZ == 2 {
		goto bL
	}
	cH = aN
bM:
	f6 = m.G1
	if f6 == 0 {
		goto bN
	}
	bz = cE
	bA = cF
	bB = cG
bO:
	gk = m.G1
	cK = 0
	if base.B2i32(gk == cK)|base.B2i32(cH == cK) != 0 {
		goto bP
	}
bQ:
	gm = m.G1
	if gm == 0 {
		goto bR
	}
r:
	gx = m.G1
	if gx == 1 {
		k = aM
		l = d
		n = i
		o = ad
		p = H
		q = y
		r = t
		s = 3
		goto a
	}
	goto ae
bJ:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	fW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bv = fV
	cE = fW
	cF = fY
	cG = fX
	goto bK
bS:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bA
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 16
	goto r
bL:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cH = f5
	goto bM
bN:
	f7 = m.G0
	bw = f7 - 16
	m.G0 = bw
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ae
	f8 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	I = f8
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f9 != 0 {
		goto bU
	}
bV:
	gb = *(*int32)(unsafe.Add(a, uint32(I+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gc&2147418113 == 1717960705 {
		goto bW
	}
	cI = I + 28
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	gg = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(cI) < uint32(gf+gg<<2) {
		I = cI
		goto bT
	}
	aP = 0
j:
	bz = aP
	bA = ae
	bB = bw
	goto bO
bX:
	bx = *(*int32)(unsafe.Add(a, uint32(I+16)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gh&2 != 0 {
		aP = bx
		goto j
	}
	cJ = bx
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cJ-4)))
	by = gi & -4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gj&2 == 0 {
		cJ = by
		goto bY
	}
	aP = by
	goto j
bU:
	ga = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ga != 0 {
		goto bX
	}
	goto bV
bW:
	gd = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+4)))
	aP = ge
	goto j
bP:
	cL = 1
	m.StepsLeft = b - 1
	Fn6927(m, bA, bz, cL, bv)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cL {
		goto bS
	}
	goto bQ
bR:
	m.G0 = bB + 16
	goto r
ag:
	if D != 0 {
		goto bZ
	}
b0:
	gA = m.G0
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(gA-16)+12)) = Q
	gB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	J = gB
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(J)))
	if gC != 0 {
		goto b2
	}
b3:
	gE = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF&2147418113 == 1717960705 {
		goto b4
	}
	cN = J + 28
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	gH = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(cN) < uint32(gG+gH<<2) {
		J = cN
		goto b1
	}
k:
	cR = Q + 68
b5:
	cS = 2
	bE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if bE == 0 {
		bF = cS
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if gQ&126976 != 8192 {
		bF = cS
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = gR
s:
	cT = bF
b6:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = gS
	aS = cT
	goto ah
bZ:
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if cM != 2 {
		cT = cM
		goto b6
	}
	goto b0
t:
	cR = R - 8
	goto b5
l:
	gM = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	if gM == R {
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	cQ = 5
	if gN&cQ != cQ {
		goto t
	}
	gO = *(*int32)(unsafe.Add(a, uint32(R+4)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+1)))
	if gP&1 == 0 {
		goto t
	}
	goto k
b4:
	gL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(gL+4)))
	if cP == 0 {
		goto k
	}
	R = cP
	goto l
b7:
	bC = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if gI&2 != 0 {
		R = bC
		goto l
	}
	cO = bC
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cO-4)))
	bD = gJ & -4
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if gK&2 == 0 {
		cO = bD
		goto b8
	}
	R = bD
	goto l
b2:
	gD = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if gD != 0 {
		goto b7
	}
	goto b3
ai:
	m.StepsLeft = b - 1
	gU = Fn5223(m, aS, aR)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		k = j
		l = d
		n = i
		o = aR
		p = aS
		q = y
		r = t
		s = 4
		goto a
	}
	c = gU
	goto aj
ak:
	gX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = gZ
	u = gY
	f = gX
	goto al
am:
	g1 = m.G1
	if g1 == 2 {
		goto b9
	}
	cU = 0
ca:
	g8 = m.G1
	if g8 == 0 {
		goto cb
	}
cc:
	hm = m.G1
	cW = 0
	if base.B2i32(hm == cW)|base.B2i32(cU == cW) != 0 {
		goto cd
	}
ce:
	ho = m.G1
	if ho == 0 {
		goto cf
	}
u:
	hu = m.G1
	if hu == 1 {
		k = j
		l = d
		n = i
		o = S
		p = c
		q = u
		r = f
		s = 5
		goto a
	}
	goto an
cg:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	goto u
b9:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cU = g7
	goto ca
cb:
	g9 = m.G0
	z = g9 - 16
	m.G0 = z
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ha&32 != 0 {
		goto ch
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if f<<1 <= hf {
		goto ci
	}
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(z))) = dG
	m.StepsLeft = b - 1
	hh = Fn5407(m, z, f)
	a = m.M
	b = m.StepsLeft
	if hh != 0 {
		goto v
	}
	ah = f << 2
	if ah == 0 {
		goto w
	}
	bI = 0
	hi = base.B2i32(ah == bI)
	if hi == bI {
		goto cj
	}
ck:
	if ah == bI {
		goto w
	}
	hk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, hk, S, ah)
w:
	ki = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = kj
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hl | 8192
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	m.G0 = z + 16
	goto u
v:
	goto cc
ch:
	m.StepsLeft = b - 1
	hb = Fn5407(m, c+36, f)
	a = m.M
	b = m.StepsLeft
	if hb != 0 {
		goto v
	}
	af = f << 2
	if af == 0 {
		goto b
	}
	bG = 0
	hc = base.B2i32(af == bG)
	if hc == bG {
		goto cl
	}
cm:
	if af == bG {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, he, S, af)
	goto b
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, hd, u, af)
	goto cm
ci:
	ag = f << 2
	if ag == 0 {
		goto b
	}
	cV = c + 36
	bH = 0
	hg = base.B2i32(ag == bH)
	if hg == bH {
		goto cn
	}
co:
	if ag == bH {
		goto b
	}
	base.MemoryCopy(m, cV+f<<2, S, ag)
	goto b
cn:
	base.MemoryCopy(m, cV, u, ag)
	goto co
cj:
	hj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	base.MemoryCopy(m, hj, u, ah)
	goto ck
cd:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto cg
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bJ = e + 20
	hw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if hw == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cY
	if cX == cY {
		goto x
	}
	cZ = cX + 4
	hx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, hx)
	a = m.M
	b = m.StepsLeft
x:
	aT = base.B2i32(a9 == 0)
	goto ap
aq:
	if aT != 0 {
		dh = d
		bN = aT
		goto aD
	}
	aU = c + 12
	goto ar
as:
	c0 = 0
	hA = m.G1
	if hA == 2 {
		goto cp
	}
	K = d
	c2 = c0
cq:
	hH = m.G1
	if hH == 2 {
		goto cr
	}
	c3 = c0
cs:
	hO = m.G1
	if hO == 0 {
		goto ct
	}
	bK = c2
cu:
	hQ = m.G1
	if hQ == 0 {
		goto cv
	}
	bL = bK
cw:
	hS = m.G1
	c4 = 0
	if base.B2i32(hS == c4)|base.B2i32(c3 == c4) != 0 {
		goto cx
	}
	c6 = K
cy:
	c7 = c6
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h5 = m.G1
	if h5 == 1 {
		k = j
		l = d
		n = i
		o = aU
		p = c
		q = u
		r = f
		s = 6
		goto a
	}
	L = c9
	goto at
cp:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(c1)))
	hG = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	K = hF
	c2 = hG
	goto cq
cB:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = K
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bL
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 8
	c9 = 0
	goto y
cr:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	c3 = hN
	goto cs
ct:
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	bK = base.B2i32(hP&18432 == 2048)
	goto cu
cv:
	if bK != 0 {
		c7 = K
		goto cz
	}
	m.StepsLeft = b - 1
	hR = Fn4331(m, K)
	a = m.M
	b = m.StepsLeft
	bL = hR
	goto cw
cx:
	c5 = 1
	m.StepsLeft = b - 1
	hT = Fn5806(m, bL, K, c5)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == c5 {
		goto cB
	}
	c6 = hT
	goto cy
cA:
	c9 = c7
	goto y
au:
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	T = base.B2i32(L == 0)
	goto av
aw:
	if T != 0 {
		goto e
	}
	if L&3 != 0 {
		goto e
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2743(m, c, L)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		k = j
		l = L
		n = i
		o = T
		p = c
		q = u
		r = f
		s = 7
		goto a
	}
	goto e
az:
	ib = *(*int32)(unsafe.Add(a, _consts[68]))
	aV = ib
	goto aA
aB:
	da = 0
	id = m.G1
	if id == 2 {
		goto cC
	}
	N = c
	U = aV
cD:
	il = m.G1
	if il == 2 {
		goto cE
	}
	dc = da
cF:
	is = m.G1
	if is != 0 {
		goto cG
	}
	dd = base.B2i32(N == 0)
cH:
	it = m.G1
	if it == 0 {
		goto cI
	}
cJ:
	iu = m.G1
	de = 0
	if base.B2i32(iu == de)|base.B2i32(dc == de) != 0 {
		goto cK
	}
c:
	iw = m.G1
	if iw == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iG = m.G1
	if iG == 1 {
		k = j
		l = aV
		n = i
		o = T
		p = c
		q = u
		r = f
		s = 8
		goto a
	}
	bM = dg
	goto aC
cC:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 8
	ii = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(db)))
	ik = *(*int32)(unsafe.Add(a, uint32(db)+4))
	N = ij
	U = ik
	goto cD
cM:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(df))) = N
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = U
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 8
	dg = 0
	goto z
cE:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	dc = ir
	goto cF
cG:
	dd = da
	goto cH
cI:
	if dd != 0 {
		goto c
	}
	if N&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = U
	if U == 0 {
		goto c
	}
	if U&3 != 0 {
		goto c
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn2743(m, N, U)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto cM
	}
	goto c
cL:
	dg = N
	goto z
aE:
	di = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if di != 0 {
		bO = di
		V = bN
		goto n
	}
	if c == 0 {
		goto A
	}
	if c&3 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
A:
	dj = c
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	W = base.B2i32(j == 0)
	goto aH
aI:
	if W != 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2743(m, c, j)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		k = j
		l = W
		n = i
		o = V
		p = c
		q = u
		r = f
		s = 9
		goto a
	}
	goto f
aL:
	aW = 0
	iO = m.G1
	if iO == 2 {
		goto cN
	}
	bP = c
	dk = aW
	dl = aW
	dm = aW
cO:
	iX = m.G1
	if iX == 2 {
		goto cP
	}
	dn = aW
cQ:
	i4 = m.G1
	if i4 == 0 {
		goto cR
	}
	bT = dk
	bU = dl
	bV = dm
cS:
	ji = m.G1
	dq = 0
	if base.B2i32(ji == dq)|base.B2i32(dn == dq) != 0 {
		goto cT
	}
cU:
	jk = m.G1
	if jk == 0 {
		goto cV
	}
B:
	ju = m.G1
	if ju == 1 {
		k = j
		l = W
		n = i
		o = V
		p = c
		q = u
		r = f
		s = 10
		goto a
	}
	goto aM
cN:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 16
	iS = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(aX)))
	iU = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	bP = iT
	dk = iU
	dl = iW
	dm = iV
	goto cO
cW:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bP
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bU
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	goto B
cP:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dn = i3
	goto cQ
cR:
	i5 = m.G0
	bQ = i5 - 16
	m.G0 = bQ
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = ai
	i6 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	O = i6
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if i7 != 0 {
		goto cY
	}
cZ:
	i9 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ja&2147418113 == 1717960705 {
		goto c0
	}
	do = O + 28
	jd = *(*int32)(unsafe.Add(a, uint32(ai)))
	je = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if uint32(do) < uint32(jd+je<<2) {
		O = do
		goto cX
	}
	aY = 0
m:
	bT = aY
	bU = ai
	bV = bQ
	goto cS
c1:
	bR = *(*int32)(unsafe.Add(a, uint32(O+16)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if jf&2 != 0 {
		aY = bR
		goto m
	}
	dp = bR
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dp-4)))
	bS = jg & -4
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if jh&2 == 0 {
		dp = bS
		goto c2
	}
	aY = bS
	goto m
cY:
	i8 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if i8 != 0 {
		goto c1
	}
	goto cZ
c0:
	jb = *(*int32)(unsafe.Add(a, uint32(O+8)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+4)))
	aY = jc
	goto m
cT:
	dr = 1
	m.StepsLeft = b - 1
	Fn6927(m, bU, bT, dr, bP)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == dr {
		goto cW
	}
	goto cU
cV:
	m.G0 = bV + 16
	goto B
aN:
	ds = base.B2i32(D == 0)
	if D == 0 {
		a0 = ds
		a1 = W
		aj = i
		a2 = V
		a3 = c
		a4 = u
		a5 = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	dt = ds
	goto aO
aP:
	m.G0 = e + 32
	m.StepsLeft = b
	return aj
aQ:
	jy = *(*int32)(unsafe.Add(a, _consts[33]))
	a7 = jy
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2269(m, a7, 16821399, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		k = a7
		l = ak
		n = al
		o = am
		p = an
		q = ao
		r = ap
		s = 11
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bX = du
	goto aX
aY:
	dA = 0
	jE = m.G1
	if jE == 2 {
		goto c3
	}
	bY = bX
	dC = dA
c4:
	jL = m.G1
	if jL == 2 {
		goto c5
	}
	dD = dA
c6:
	jS = m.G1
	if jS == 0 {
		goto c7
	}
	bZ = bY
	b0 = dC
c8:
	jV = m.G1
	dE = 0
	if base.B2i32(jV == dE)|base.B2i32(dD == dE) != 0 {
		goto c9
	}
da:
	jX = m.G1
	if jX == 0 {
		goto db
	}
dc:
	j7 = m.G1
	if j7 == 1 {
		k = bX
		l = dv
		n = bW
		o = dw
		p = dx
		q = dy
		r = dz
		s = 12
		goto a
	}
	goto aZ
c3:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 8
	jI = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	jK = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bY = jJ
	dC = jK
	goto c4
dd:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bZ
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = b0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 8
	goto dc
c5:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	dD = jR
	goto c6
c7:
	jT = m.G0
	a8 = jT - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = bY
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 4
	jU = *(*int32)(unsafe.Add(a, _consts[20]))
	bZ = jU
	b0 = a8
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn2269(m, bZ, 16928276, b0)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto dd
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, r, l, ab, s, a4, a5, a6, a7, a8, aK, v, w, cf int32
	var cg, ch, ci, cj, ck, cl, x, cm, cn, a9, co, ba, cp, cq, d, bb int32
	var t, e, G, cr, cs, aL, ct, am, an, cu, bc, cv, cw, ao, cx, bd int32
	var be, bf, bg, o, ap, y, cy, H, cz, cA, aq, cB, cC, bh, cD, z int32
	var cE, cF, A, ar, cG, cH, cI, ac, bi, bj, cJ, cK, cL, bk, cM, bl int32
	var cN, cO, as, aM, ad, cP, cQ, cR, ae, cS, cT, bm, af, ag, ah, ai int32
	var cU, at, I, J, K, u, cV, cW, L, cX, cY, cZ, aN, c0, aO, c1 int32
	var c2, aP, c3, c4, bn, c5, au, aj, av, aw, ax, c6, c7, c8, aQ, c9 int32
	var c, bo, ay, bp, B, h, da, C, p, az, bq, br, bs, bt, db, ak int32
	var dc, bu, dd, de, aR, bv, df, aA, bw, dg, dh, aS, di, bx, by, i int32
	var bz, aT, bA, bB, aB, bC, aU, bD, bE, bF, bG, bH, dj, aV, dk, bI int32
	var dl, N, aC, aD, aE, aF, aG, dm, dn, do, aW, dp, j, dq, D, q int32
	var aH, bJ, bK, bL, bM, dr, al, ds, bN, dt, du, aX, bO, dv, aI, bP int32
	var dw, dx, E, dy, bQ, bR, bS, aY, dz, O, dA, bT, bU, dB, bV, aZ int32
	var a0, dC, a1, aJ, dD, f, bW, dE, a2, dF, bX, a3, dG, dH, dI, dJ int32
	var dK, F, dL, P, Q, R, S, T, U, V, W, X, Y, Z, aa, dM int32
	var dN, dO, dP, dQ, dR, k, dS, dT, dU int32
	n = 0
	bY = m.G1
	if bY == 2 {
		goto p
	}
	r = l0
	l = l1
	ab = l2
	s = l3
	a4 = n
	a5 = n
	a6 = n
	a7 = n
	a8 = n
	aK = n
	v = n
	w = n
q:
	cf = m.G1
	if cf == 2 {
		goto r
	}
	x = n
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	d = a4
	bb = a5
	t = a6
	e = a7
	G = a8
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	am = bb
	an = aK
w:
	cu = m.G1
	bc = 0
	if base.B2i32(cu == bc)|base.B2i32(x == bc) != 0 {
		goto x
	}
	ao = am
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	bf = ao
	bg = t
A:
	o = bf
	ap = bg
	y = an
e:
	cy = m.G1
	if cy != 0 {
		goto B
	}
	H = base.B2i32(ab != 1)
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	aq = ab
E:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(x == 1) != 0 {
		goto F
	}
	z = s
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	A = r
	ar = aq
I:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	as = A
	aM = l
	ad = z
K:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(x == 2) != 0 {
		goto L
	}
	ae = d
M:
	cS = m.G1
	if cS == 0 {
		goto N
	}
	bm = as
O:
	af = bm
	ag = aM
	ah = ad
	ai = ae
d:
	cU = m.G1
	if cU == 0 {
		goto P
	}
	at = af
	I = ag
	J = ar
	K = ah
	u = ai
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	L = o
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(x == 3) != 0 {
		goto T
	}
	aN = at
U:
	c0 = m.G1
	if c0 != 0 {
		goto V
	}
	aO = base.B2i32(aN == 0)
W:
	c1 = m.G1
	if c1 == 0 {
		goto X
	}
	aP = aO
Y:
	c3 = m.G1
	if c3 == 0 {
		goto Z
	}
	au = aP
	aj = u
	av = L
	aw = H
	ax = y
aa:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(x == 4) != 0 {
		goto ab
	}
	aQ = au
ac:
	c9 = m.G1
	if c9 == 0 {
		goto ad
	}
	bx = aQ
	by = J
	i = av
	bz = aw
	aT = e
	bA = ax
	bB = v
ae:
	aB = bx
	bC = I
	aU = by
	bD = aj
	bE = bz
	bF = bA
	bG = bB
	bH = w
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto ag
	}
	N = bC
	aC = bD
	aD = bE
	aE = bF
	aF = bG
	aG = bH
ah:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(x == 5) != 0 {
		goto ai
	}
	aW = aC
aj:
	dp = m.G1
	if dp == 0 {
		goto ak
	}
	bR = aW
al:
	bS = bR
	aY = i
am:
	dz = m.G1
	if dz == 0 {
		goto an
	}
	bV = bS
ao:
	aZ = bV
	a0 = aY
h:
	dC = m.G1
	if dC == 0 {
		goto ap
	}
	a1 = aZ
	aJ = a0
i:
	dD = m.G1
	if dD == 0 {
		goto aq
	}
ar:
	F = a1
b:
	dL = m.G1
	if dL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = b3
	l = ce
	ab = b4
	s = b5
	a4 = b6
	a5 = b7
	a6 = b8
	a7 = b9
	a8 = ca
	aK = cb
	v = cc
	w = cd
	goto q
c:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aa
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = Z
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 48
	m.StepsLeft = b
	return 0
r:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	x = cl
	goto s
t:
	cn = m.G0
	a9 = cn - 16
	m.G0 = a9
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = s + 8
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	cq = *(*int32)(unsafe.Add(a, uint32(s+4)))
	d = cq
	bb = ba
	t = cp
	e = co
	G = a9
	goto u
v:
	if t == 0 {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = base.B2i32(127 < uint32(cs))
	if aL^base.B2i32(uint32(r) < 128) != 0 {
		goto au
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+8)))
	am = ct
	an = aL
	goto w
at:
	o = 0
	ap = t
	y = aK
	goto e
au:
	o = 1
	ap = t
	y = aL
	goto e
x:
	m.StepsLeft = b - 1
	cv = Fn5373(m, am, r, t)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		P = r
		Q = l
		R = ab
		S = s
		T = d
		U = am
		V = t
		W = e
		X = an
		Y = v
		Z = w
		aa = 0
		goto c
	}
	ao = cv
	goto y
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	be = base.B2i32(bd&1 == 0)
	if bd&1 == 0 {
		o = ao
		ap = be
		y = an
		goto e
	}
	bf = base.B2i32(ao == 0)
	bg = be
	goto A
B:
	H = ap
	goto C
D:
	if H != 0 {
		at = r
		I = l
		J = ab
		K = s
		u = d
		goto Q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = cA
	goto E
F:
	m.StepsLeft = b - 1
	cC = Fn5373(m, aq, r, d)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cD = m.G1
	if cD == bh {
		P = r
		Q = l
		R = aq
		S = s
		T = d
		U = o
		V = H
		W = e
		X = y
		Y = v
		Z = w
		aa = bh
		goto c
	}
	z = cC
	goto G
H:
	cF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = cF & 1
	ar = base.B2i32(z == 0)
	goto I
J:
	if ar == 0 {
		goto av
	}
	cH = base.B2i32(A == 0)
	if A == 0 {
		af = cH
		ag = l
		ah = z
		ai = d
		goto d
	}
	cI = base.B2i32(o == 0)
	if o == 0 {
		af = cI
		ag = l
		ah = z
		ai = d
		goto d
	}
aw:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = 8
	bj = *(*int32)(unsafe.Add(a, uint32(e+bi)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bj+bi)))
	if cJ != 1 {
		goto ax
	}
ay:
	bk = 8
	cM = base.I32_div_s(ac, bk)
	bl = d + bk + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cO = int32(int64(int32(1)<<(uint(ac&7)%32)) | int64(cN))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(cO)
	F = 0
	goto b
av:
	if A != 0 {
		af = A
		ag = l
		ah = z
		ai = d
		goto d
	}
	if o != 0 {
		goto aw
	}
	af = A
	ag = l
	ah = z
	ai = d
	goto d
j:
	as = d + 40
	aM = cK
	ad = ac
	goto K
ax:
	cK = base.B2i32(127 < uint32(ac))
	if 127 < uint32(ac) {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	if 1 < cL {
		goto j
	}
	goto ay
L:
	m.StepsLeft = b - 1
	cQ = Fn5462(m, as, e, ad, ad, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		P = as
		Q = aM
		R = ar
		S = ad
		T = d
		U = o
		V = H
		W = e
		X = y
		Y = v
		Z = w
		aa = 2
		goto c
	}
	ae = cQ
	goto M
N:
	cT = base.B2i32(ae < 0)
	if ae < 0 {
		F = ae
		goto b
	}
	bm = cT
	goto O
P:
	F = 0
	goto b
R:
	cW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	L = cW
	goto S
T:
	m.StepsLeft = b - 1
	cY = Fn5373(m, L, at, u)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		P = at
		Q = I
		R = J
		S = K
		T = u
		U = L
		V = H
		W = e
		X = y
		Y = v
		Z = w
		aa = 3
		goto c
	}
	aN = cY
	goto U
V:
	aO = aN
	goto W
X:
	if aO != 0 {
		aZ = u
		a0 = L
		goto h
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if c2&1 != 0 {
		aZ = u
		a0 = L
		goto h
	}
	aP = base.B2i32(0 < J)
	goto Y
Z:
	if aP != 0 {
		c4 = *(*int32)(unsafe.Add(a, uint32(I)))
		bn = *(*int32)(unsafe.Add(a, uint32(e+8)))
		c5 = *(*int32)(unsafe.Add(a, uint32(bn+28)))
		au = bn
		aj = -5
		av = c4
		aw = G + 9
		ax = c5
		goto aa
	}
	bS = u
	aY = 0
	goto am
ab:
	m.StepsLeft = b - 1
	c7 = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, aw, au)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		P = au
		Q = I
		R = J
		S = K
		T = aj
		U = av
		V = aw
		W = e
		X = ax
		Y = v
		Z = w
		aa = 4
		goto c
	}
	aQ = c7
	goto ac
ad:
	m.StepsLeft = b - 1
	c = Fn8127(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		F = aj
		goto b
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	ay = c + 12
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	bp = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bp
	B = G + 9
	h = B + aQ - B
	if bo < h {
		goto az
	}
aA:
	aS = 0
k:
	if aS != 0 {
		a1 = aj
		aJ = c
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = di | 2
	bx = I + 4
	by = J - 1
	i = c
	bz = B
	aT = e + 8
	bA = ay
	bB = B
	goto ae
az:
	da = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = da - C
	az = p + h
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = 0
	if base.B2i32(az < 24)&base.B2i32(bq <= br) == br {
		goto aB
	}
	bv = C + p
	if h != 0 {
		goto aC
	}
aD:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bv))) = uint8(df)
l:
	dh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = dh + p + h
	goto aA
f:
	bw = aA + p
	if h != 0 {
		goto aE
	}
aF:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bw))) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aA
	goto l
aB:
	bs = az + 16
	if bs <= bq {
		goto aG
	}
	if c+20 == C {
		goto aH
	}
	bu = az + 17
	if C != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	de = Fn8127(m, bu)
	a = m.M
	b = m.StepsLeft
	aR = de
aJ:
	if aR != 0 {
		aA = aR
		goto f
	}
	aS = -5
	goto k
aG:
	bt = C + p
	if h != 0 {
		goto aK
	}
aL:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bt))) = uint8(db)
	goto l
aK:
	base.MemoryCopy(m, bt, B, h)
	goto aL
aH:
	m.StepsLeft = b - 1
	ak = Fn8127(m, az+17)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto aM
	}
	if p <= 0 {
		aA = ak
		goto f
	}
	if p != 0 {
		goto aN
	}
aO:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+p))) = uint8(dc)
	aA = ak
	goto f
aM:
	aS = -5
	goto k
aN:
	base.MemoryCopy(m, ak, C, p)
	goto aO
aI:
	m.StepsLeft = b - 1
	dd = Fn8130(m, C, bu)
	a = m.M
	b = m.StepsLeft
	aR = dd
	goto aJ
aC:
	base.MemoryCopy(m, bv, B, h)
	goto aD
aE:
	base.MemoryCopy(m, bw, B, h)
	goto aF
ag:
	aV = G + 9
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	dl = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	N = aV
	aC = bI
	aD = aV
	aE = dk
	aF = aV
	aG = dl
	goto ah
ai:
	m.StepsLeft = b - 1
	dn = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, aF, aC)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		P = aB
		Q = N
		R = aU
		S = K
		T = aC
		U = i
		V = aD
		W = aT
		X = aE
		Y = aF
		Z = aG
		aa = 5
		goto c
	}
	aW = dn
	goto aj
ak:
	j = aW + aD - N
	if 0 < j {
		goto aP
	}
aQ:
	E = 0
m:
	dy = base.B2i32(E < 0)
	if E < 0 {
		a1 = E
		aJ = i
		goto i
	}
	bQ = aU - 1
	if bQ != 0 {
		aB = aB + 4
		bC = dy
		aU = bQ
		bD = E
		bE = aD
		bF = aE
		bG = aF
		bH = aG
		goto af
	}
	bR = E
	goto al
aP:
	dq = *(*int32)(unsafe.Add(a, uint32(i+8)))
	D = *(*int32)(unsafe.Add(a, uint32(i+4)))
	q = dq - D
	aH = q + j
	bJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bK = 0
	if base.B2i32(aH < 24)&base.B2i32(bJ <= bK) == bK {
		goto aR
	}
	bO = D + q
	if j != 0 {
		goto aS
	}
aT:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(j+bO))) = uint8(dv)
n:
	dx = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = dx + q + j
	goto aQ
g:
	bP = aI + q
	if j != 0 {
		goto aU
	}
aV:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+bP))) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bL
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aI
	goto n
aR:
	bL = aH + 16
	if bL <= bJ {
		goto aW
	}
	if i+20 == D {
		goto aX
	}
	bN = aH + 17
	if D != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	du = Fn8127(m, bN)
	a = m.M
	b = m.StepsLeft
	aX = du
aZ:
	if aX != 0 {
		aI = aX
		goto g
	}
	E = -5
	goto m
aW:
	bM = D + q
	if j != 0 {
		goto a0
	}
a1:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(j+bM))) = uint8(dr)
	goto n
a0:
	base.MemoryCopy(m, bM, N, j)
	goto a1
aX:
	m.StepsLeft = b - 1
	al = Fn8127(m, aH+17)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto a2
	}
	if q <= 0 {
		aI = al
		goto g
	}
	if q != 0 {
		goto a3
	}
a4:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(al+q))) = uint8(ds)
	aI = al
	goto g
a2:
	E = -5
	goto m
a3:
	base.MemoryCopy(m, al, D, q)
	goto a4
aY:
	m.StepsLeft = b - 1
	dt = Fn8130(m, D, bN)
	a = m.M
	b = m.StepsLeft
	aX = dt
	goto aZ
aS:
	base.MemoryCopy(m, bO, N, j)
	goto aT
aU:
	base.MemoryCopy(m, bP, N, j)
	goto aV
an:
	m.StepsLeft = b - 1
	O = Fn8127(m, 44)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = 9
		bT = O + 8
		*(*int32)(unsafe.Add(a, uint32(bT))) = 0
		*(*int32)(unsafe.Add(a, uint32(O+4))) = aY
		bU = K + 16
		dB = *(*int32)(unsafe.Add(a, uint32(bU)))
		*(*int32)(unsafe.Add(a, uint32(bU))) = bT
		*(*int32)(unsafe.Add(a, uint32(dB))) = O
		bV = O
		goto ao
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	F = -5
	goto b
ap:
	F = 0
	goto b
aq:
	if aJ == 0 {
		goto o
	}
	f = aJ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(bW-8) {
		goto a6
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn5433(m, dF)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8128(m, f)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		f = bX
		goto a5
	}
o:
	goto ar
a:
	m.StepsLeft = b - 1
	Fn8128(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn5433(m, dK)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn8128(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto a
a9:
	dI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn5433(m, dI)
	a = m.M
	b = m.StepsLeft
	goto a
ba:
	dH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn5433(m, dH)
	a = m.M
	b = m.StepsLeft
	goto a
bb:
	a3 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if a3 == 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn8128(m, dG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8128(m, a3)
	a = m.M
	b = m.StepsLeft
	goto a
a6:
	switch bW {
	case 0:
	case 1:
		goto bb
	default:
		goto a
	case 4:
		goto a8
	case 5:
		goto ba
	case 6:
		goto a9
	case 7:
		goto a7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if dE == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a2 == 0 {
		goto a
	}
	if a2 == f+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8128(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
as:
	m.G0 = G + 16
	m.StepsLeft = b
	return F
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b9, ca, cb, cc, cd, c, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, e, x, ak, a7, aF int32
	var aG, aH, aI, a8, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, a9, aS, cy int32
	var cz, cA, cB, cC, cD, cE, G, cF, cG, ba, bb, cH, cI, al, A, aT int32
	var cJ, bc, cK, cL, J, cM, cN, aU, bd, y, B, C, D, E, v, n int32
	var o, s, t, p, u, q, r, cO, be, cP, cQ, cR, am, cS, bf, bg int32
	var cT, aV, an, g, h, cU, cV, bh, bi, bj, i, j, aW, k, bk, l int32
	var bl, cW, cX, aX, w, cY, ao, bm, bn, cZ, c0, ap, aq, c1, c2, c3 int32
	var K, c4, bo, c5, bp, c6, bq, ar, br, bs, bt, bu, L, as, bv, c7 int32
	var bw, aY, bx, at, by, au, c8, bz, av, aw, c9, aZ, da, bA, N, a0 int32
	var ax, ay, az, aA, aB, db, bB, a1, O, P, bC, Q, R, S, T, dc int32
	var aC, H, dd, de, df, z, dg, bD, a2, dh, bE, bF, bG, bH, a3, bI int32
	var bJ, bK, bL, bM, di, dj, bN, bO, bP, bQ, bR, bS, bT, bU, bV, dk int32
	var dl, bW, bX, a4, bY, bZ, b0, b1, b2, b3, F, dm, dn, do, b4, dp int32
	var b5, a5, b6, a6, U, b7, aD, dq, aE, dr, b8, I, ds, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, dt, du, dv, dw int32
	var dx, dy, d, dz, dA, dB int32
	f = 0
	b9 = m.G1
	if b9 == 2 {
		goto f
	}
	e = l0
	x = l1
	ak = l2
	a7 = f
	aF = f
	aG = f
	aH = f
	aI = f
	a8 = f
	aJ = f
	aK = f
	aL = 1150
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
	a9 = f
	aS = f
g:
	cy = m.G1
	if cy == 2 {
		goto h
	}
	G = f
i:
	cF = m.G1
	if cF == 0 {
		goto j
	}
	al = a7
	A = a8
	aT = a9
k:
	cJ = m.G1
	bc = 0
	if base.B2i32(cJ == bc)|base.B2i32(G == bc) != 0 {
		goto l
	}
	J = aF
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	bd = al
	y = aJ
	B = aM
	C = aN
	D = aO
	E = aP
o:
	v = bd
	n = J
	o = aG
	s = aH
	t = aI
	p = aK
	u = aQ
	q = aR
	r = aS
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(G == 1) != 0 {
		goto p
	}
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	am = v
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	aV = am
	an = s
	g = t
	h = u
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
	bi = aV
	bj = n
	i = q
	j = r
w:
	aW = bi
	k = bj
	bk = o
	l = an
	bl = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto y
	}
	aX = bk
	w = bl
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	ap = aW
	aq = aX
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(G == 2) != 0 {
		goto C
	}
	K = aq
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = ap
	bt = K
	bu = w
F:
	L = bs
	as = bt
	bv = bu
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	au = bv
I:
	c8 = m.G1
	if au&base.B2i32(c8 == 0) != 0 {
		v = L
		n = k
		o = as
		s = l
		t = g
		p = au
		u = h
		q = i
		r = j
		goto a
	}
	bz = L
	av = as
	aw = au
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	bA = bz
L:
	N = bA
	a0 = k
	ax = av
	ay = l
	az = aw
	aA = i
	aB = j
d:
	db = m.G1
	if db == 0 {
		goto M
	}
	bB = N
	a1 = a0
	O = ax
	P = ay
	bC = g
	Q = az
	R = h
	S = aA
	T = aB
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	aC = bB
	H = bC
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(G == 3) != 0 {
		goto Q
	}
	z = a1
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	a2 = aC
T:
	dh = m.G1
	if dh == 0 {
		goto U
	}
	bE = P
V:
	bF = a2
	bG = z
	bH = O
	a3 = bE
	bI = H
	bJ = Q
	bK = R
	bL = S
	bM = T
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	bN = bF
	bO = bG
	bP = bH
	bQ = a3
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
Y:
	dk = m.G1
	if dk != 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bW = dl
aa:
	bX = bN
	a4 = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bU
	b3 = bV
	F = bW
ab:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(G == 4) != 0 {
		goto ac
	}
	b4 = a4
ad:
	dp = m.G1
	if dp == 0 {
		goto ae
	}
	b8 = x
af:
	I = b8
b:
	ds = m.G1
	if ds == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 80
	cd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ce
	x = cx
	ak = cf
	a7 = ch
	aF = ci
	aG = ck
	aH = cj
	aI = cl
	a8 = cm
	aJ = cn
	aK = co
	aL = cg
	aM = cs
	aN = cp
	aO = cq
	aP = cr
	aQ = ct
	aR = cu
	a9 = cv
	aS = cw
	goto g
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aj
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ai
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 80
	m.StepsLeft = b
	return 0
h:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	G = cE
	goto i
j:
	cG = m.G0
	ba = cG - 16
	m.G0 = ba
	bb = e + 8
	cH = *(*int32)(unsafe.Add(a, uint32(bb)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	al = cI
	A = ba
	aT = bb
	goto k
l:
	m.StepsLeft = b - 1
	cK = m.T0[al].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		V = al
		W = aF
		X = aG
		Y = aH
		Z = aI
		aa = aJ
		ab = aK
		ac = aM
		ad = aN
		ae = aO
		af = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = 0
		goto c
	}
	J = cK
	goto m
n:
	cN = base.B2i32(J == -1)
	if J == -1 {
		goto ah
	}
	aU = J
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU
	bd = cN
	y = e + 20
	B = e + 12
	C = e + 3
	D = aU
	E = e + 16
	goto o
ah:
	aU = 0
	goto ai
p:
	m.StepsLeft = b - 1
	Fn5742(m, e)
	a = m.M
	b = m.StepsLeft
	be = 1
	cP = m.G1
	if cP == be {
		V = v
		W = n
		X = o
		Y = s
		Z = t
		aa = y
		ab = p
		ac = B
		ad = C
		ae = D
		af = E
		ag = u
		ah = q
		ai = r
		aj = be
		goto c
	}
	goto q
r:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = base.B2i32(4 < uint32(cR))
	goto s
t:
	if am != 0 {
		bB = am
		a1 = n
		O = o
		P = s
		bC = t
		Q = p
		R = u
		S = q
		T = r
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	aV = base.B2i32(uint32(bf) < uint32(bg))
	an = bf
	g = cT
	h = bg
	goto u
v:
	if aV != 0 {
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
		bh = *(*int32)(unsafe.Add(a, uint32(y)))
		bi = g
		bj = bh + an*12
		i = bh
		j = cV
		goto w
	}
	N = g
	a0 = n
	ax = o
	ay = an
	az = p
	aA = q
	aB = r
	goto d
y:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = 0
	w = base.B2i32(D != cX)
	goto z
A:
	if w != 0 {
		L = aW
		as = aX
		bv = w
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x != ao {
		cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
		ap = c0
		aq = ao
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = base.B2i32(i != bm)
	if i != bm {
		v = bn
		n = k
		o = ao
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bz = bn
	av = ao
	aw = w
	goto J
C:
	m.StepsLeft = b - 1
	c2 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, x, aq)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		V = ap
		W = k
		X = aq
		Y = l
		Z = g
		aa = y
		ab = w
		ac = B
		ad = C
		ae = D
		af = E
		ag = h
		ah = i
		ai = j
		aj = 2
		goto c
	}
	K = c2
	goto D
E:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	c5 = base.B2i32(j != bo)
	if j != bo {
		v = c5
		n = k
		o = K
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	c6 = base.B2i32(h != bp)
	if h != bp {
		v = c6
		n = k
		o = K
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bq = base.B2i32(K == 0)
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	br = base.B2i32(g != ar)
	if g != ar {
		v = ar
		n = k
		o = bq
		s = l
		t = g
		p = br
		u = h
		q = i
		r = j
		goto a
	}
	bs = ar
	bt = bq
	bu = br
	goto F
H:
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = base.B2i32(i != bw)
	if i != bw {
		goto e
	}
	if as != 0 {
		goto e
	}
	bx = k + 12
	at = l + 1
	by = base.B2i32(h != at)
	if h != at {
		aW = L
		k = bx
		bk = by
		l = at
		bl = aY
		goto x
	}
	N = L
	a0 = bx
	ax = by
	ay = at
	az = aY
	aA = i
	aB = j
	goto d
e:
	au = aY
	goto I
K:
	aZ = l + 2
	switch aZ {
	case 0:
		v = aZ
		n = k
		o = av
		s = l
		t = g
		p = aw
		u = h
		q = i
		r = j
		goto a
	case 1:
	default:
		bF = aZ
		bG = k
		bH = av
		a3 = l
		bI = g
		bJ = aw
		bK = h
		bL = i
		bM = j
		goto W
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bA = da
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = N + 1
	bX = N
	a4 = ax
	bY = ay
	bZ = g
	b0 = az
	b1 = h
	b2 = aA
	b3 = aB
	F = -1
	goto ab
O:
	aC = A + 12
	H = A + 8
	goto P
Q:
	m.StepsLeft = b - 1
	de = Fn5743(m, e, aC, x, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		V = aC
		W = a1
		X = O
		Y = P
		Z = H
		aa = y
		ab = Q
		ac = B
		ad = C
		ae = D
		af = E
		ag = R
		ah = S
		ai = T
		aj = 3
		goto c
	}
	z = de
	goto R
S:
	bD = base.B2i32(z == -2)
	if z == -2 {
		v = bD
		n = z
		o = O
		s = P
		t = H
		p = Q
		u = R
		q = S
		r = T
		goto a
	}
	a2 = bD
	goto T
U:
	if z == -1 {
		bN = a2
		bO = z
		bP = O
		bQ = P
		bR = H
		bS = Q
		bT = R
		bU = S
		bV = T
		goto Y
	}
	bE = z - 2
	goto V
X:
	dj = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(dj+a3*12+8))) = ak
	I = 1
	goto b
Z:
	bW = bO
	goto aa
ac:
	m.StepsLeft = b - 1
	dn = m.T0[aL].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		V = bX
		W = F
		X = a4
		Y = bY
		Z = bZ
		aa = y
		ab = b0
		ac = B
		ad = C
		ae = D
		af = E
		ag = b1
		ah = b2
		ai = b3
		aj = 4
		goto c
	}
	b4 = dn
	goto ad
ae:
	b5 = e + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a5 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a6 = b6 + a5*12
	*(*int32)(unsafe.Add(a, uint32(a6))) = D
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = b4
	U = 0
	if F == -1 {
		I = U
		goto b
	}
	b7 = 2
	aD = a5 + b7
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = int32(int64(b6) + int64(int32(12)<<(uint(dq)%32)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e+b7))))
	switch dr {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+F<<2))) = aD
	b8 = U
	goto af
al:
	*(*int32)(unsafe.Add(a, uint32(aE+F<<2))) = aD
	I = U
	goto b
ak:
	*(*uint16)(unsafe.Add(a, uint32(aE+F<<1))) = uint16(aD)
	I = U
	goto b
aj:
	*(*uint8)(unsafe.Add(a, uint32(F+aE))) = uint8(aD)
	I = U
	goto b
ag:
	m.G0 = A + 16
	m.StepsLeft = b
	return I
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bd, be, bf, bg, bh, j, bi, bj, bk, bl, bm, bn, bo, bp, d int32
	var B, k, ar, as, f, g, W, bq, br, bs, bt, bu, bv, bw, X, bx int32
	var o, by, at, bz, Y, L, bA, bB, bC, N, au, O, bD, av, aw, Z int32
	var aa, bE, bF, bG, bH, c, P, bI, bJ, ax, bK, ay, az, aA, ab, p int32
	var aB, aC, bL, aD, aE, bM, aF, aG, bN, C, Q, bO, D, bP, ac, aH int32
	var ad, R, bQ, ae, E, F, G, aI, aJ, bR, aK, aL, bS, aM, aN, bT int32
	var q, l, r, s, t, aO, af, x, aP, bU, aQ, ag, bV, aR, bW, bX int32
	var H, bY, aS, aT, aU, aV, bZ, ah, ai, aj, ak, al, b0, y, S, T int32
	var I, z, J, b1, b2, aW, b3, U, b4, b5, h, e, b6, am, u, aX int32
	var b7, aY, b8, aZ, b9, V, K, ca, a0, a1, an, ao, a2, cb, a3, cc int32
	var a4, cd, A, v, ap, ce, aq, cf, a5, i, cg, a6, a7, a8, a9, ba int32
	var bb, bc, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	w = 0
	bd = m.G1
	if bd == 2 {
		goto w
	}
	d = l0
	B = l1
	k = l2
	ar = w
	as = w
	f = w
	g = w
	W = w
x:
	bq = m.G1
	if bq == 2 {
		goto y
	}
	X = w
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	c = ar
	P = as
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	af = P
D:
	x = d
	aP = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto F
	}
	ag = aP
G:
	bV = m.G1
	aR = 0
	if base.B2i32(bV == aR)|base.B2i32(X == aR) != 0 {
		goto H
	}
	H = ag
I:
	bY = m.G1
	if bY == 0 {
		goto J
	}
	aU = x
	aV = H
K:
	bZ = m.G1
	if bZ == 0 {
		aq = f
		goto f
	}
	ah = aU
	ai = aV
	aj = af
	ak = f
	al = g
g:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	y = aj
	S = al
	T = W
M:
	I = ah
	z = ai
	J = ak
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(X == 1) != 0 {
		goto N
	}
	U = I
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	ap = J
Q:
	ce = m.G1
	if ce == 0 {
		i = ap
		goto a
	}
	aq = ap
f:
	cf = m.G1
	if cf != 0 {
		goto R
	}
	a5 = 3145728
S:
	i = a5
a:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bi
	B = bp
	k = bj
	ar = bk
	as = bl
	f = bm
	g = bn
	W = bo
	goto x
h:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bc
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bb
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 32
	m.StepsLeft = b
	return 0
y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	X = bw
	goto z
A:
	o = d + B
	if k == 0 {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+68)))
	at = by & 16777215
V:
	if at == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = o
	P = base.B2i32(bH != 1)
	goto B
U:
	at = 0
	goto V
W:
	if uint32(o) <= uint32(d) {
		goto X
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if !(0 <= bz) {
		m.StepsLeft = b
		return 2097152
	}
X:
	if B < 4 {
		aa = d
		goto e
	}
	Y = d & 3
	if Y == 0 {
		N = d
		goto i
	}
	L = d - Y + 4
	switch Y - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(L-3))))
	if 0 <= bA {
		goto j
	}
	m.StepsLeft = b
	return 2097152
e:
	switch o - aa - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto Y
	default:
	}
Z:
	m.StepsLeft = b
	return 1048576
i:
	au = o - 3
	if uint32(au) <= uint32(N) {
		aa = N
		goto e
	}
	O = N
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	av = bD & -2139062144
	if av != 0 {
		goto ab
	}
	Z = O + 4
	if uint32(Z) < uint32(au) {
		O = Z
		goto aa
	}
	aa = Z
	goto e
k:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(L-1))))
	if 0 <= bC {
		N = L
		goto i
	}
	m.StepsLeft = b
	return 2097152
j:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(L-2))))
	if 0 <= bB {
		goto k
	}
	m.StepsLeft = b
	return 2097152
ab:
	if int32(uint32(base.I32_ctz(av))>>3)+O != 0 {
		goto ac
	}
	aw = 1048576
ad:
	m.StepsLeft = b
	return aw
ac:
	aw = 2097152
	goto ad
l:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(o-1))))
	if 0 <= bG {
		goto Z
	}
	m.StepsLeft = b
	return 2097152
m:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(o-2))))
	if 0 <= bF {
		goto l
	}
	m.StepsLeft = b
	return 2097152
Y:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(o-3))))
	if 0 <= bE {
		goto m
	}
	m.StepsLeft = b
	return 2097152
C:
	if P != 0 {
		aO = P
		goto n
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	ax = bJ & 1
	if ax != 0 {
		aO = ax
		goto n
	}
	bK = base.B2i32(uint32(c) <= uint32(d))
	if uint32(c) <= uint32(d) {
		aA = bK
		goto o
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	az = base.B2i32(0 <= ay)
	if 0 <= ay {
		aA = az
		goto o
	}
	ah = d
	ai = d
	aj = az
	ak = f
	al = g
	goto g
n:
	af = aO
	goto D
o:
	if B < 4 {
		ae = d
		E = aA
		F = g
		goto p
	}
	ab = d & 3
	if ab != 0 {
		goto ae
	}
	C = d
af:
	Q = c - 3
	bO = base.B2i32(uint32(Q) <= uint32(C))
	if uint32(Q) <= uint32(C) {
		ae = C
		E = bO
		F = g
		goto p
	}
	D = C
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = bP & -2139062144
	aH = 0
	ad = base.B2i32(ac == aH)
	if ad == aH {
		goto ah
	}
	R = D + 4
	bQ = base.B2i32(uint32(R) < uint32(Q))
	if uint32(R) < uint32(Q) {
		D = R
		goto ag
	}
	ae = R
	E = bQ
	F = ad
p:
	G = 1048576
	switch c - ae - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto ai
	default:
		i = G
		goto a
	}
b:
	if l != 0 {
		ah = q
		ai = l
		aj = r
		ak = s
		al = t
		goto g
	}
	m.StepsLeft = b
	return 1048576
ae:
	p = d - ab + 4
	switch ab - 2 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	aB = p - 3
	aC = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bL = base.B2i32(aC < 0)
	if aC < 0 {
		q = p
		l = aB
		r = bL
		s = f
		t = g
		goto b
	}
aj:
	aD = p - 2
	aE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bM = base.B2i32(aE < 0)
	if aE < 0 {
		q = p
		l = aD
		r = bM
		s = f
		t = g
		goto b
	}
ak:
	aF = p - 1
	aG = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	bN = base.B2i32(aG < 0)
	if aG < 0 {
		q = p
		l = aF
		r = bN
		s = f
		t = g
		goto b
	}
	C = p
	goto af
ah:
	q = D
	l = int32(uint32(base.I32_ctz(ac))>>3) + D
	r = ac
	s = f
	t = ad
	goto b
q:
	aM = c - 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	bT = base.B2i32(0 <= aN)
	if 0 <= aN {
		i = G
		goto a
	}
	q = bT
	l = aM
	r = E
	s = G
	t = F
	goto b
r:
	aK = c - 2
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	bS = base.B2i32(aL < 0)
	if aL < 0 {
		q = bS
		l = aK
		r = E
		s = G
		t = F
		goto b
	}
	goto q
ai:
	aI = c - 3
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	bR = base.B2i32(aJ < 0)
	if aJ < 0 {
		q = bR
		l = aI
		r = E
		s = G
		t = F
		goto b
	}
	goto r
F:
	aQ = base.B2i32(uint32(x) < uint32(c))
	if aQ != 0 {
		ag = aQ
		goto G
	}
	m.StepsLeft = b
	return 2097152
H:
	m.StepsLeft = b - 1
	bW = Fn1884(m, x, c, k)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		a6 = x
		a7 = ag
		a8 = af
		a9 = f
		ba = g
		bb = W
		bc = 0
		goto h
	}
	H = bW
	goto I
J:
	aS = x + H
	aT = base.B2i32(0 < H)
	if 0 < H {
		x = aS
		aP = aT
		goto E
	}
	aU = aS
	aV = aT
	goto K
L:
	y = c - 3
	S = c - 1
	T = c - 2
	goto M
N:
	m.StepsLeft = b - 1
	b2 = Fn1884(m, z, c, k)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b3 = m.G1
	if b3 == aW {
		a6 = I
		a7 = z
		a8 = y
		a9 = J
		ba = S
		bb = T
		bc = aW
		goto h
	}
	U = b2
	goto O
P:
	b5 = base.B2i32(U <= 0)
	if U <= 0 {
		aq = b5
		goto f
	}
	h = 2097152
	e = U + z
	if c == e {
		i = h
		goto a
	}
	if uint32(c) <= uint32(e) {
		goto s
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= b6 {
		goto s
	}
	if e != 0 {
		I = e
		z = e
		J = h
		goto d
	}
	i = h
	goto a
s:
	if c-e < 4 {
		ao = e
		goto t
	}
	am = e & 3
	if am != 0 {
		goto al
	}
	V = e
am:
	if uint32(y) <= uint32(V) {
		ao = V
		goto t
	}
	K = V
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = ca & -2139062144
	if a0 != 0 {
		goto ao
	}
	an = K + 4
	if uint32(an) < uint32(y) {
		K = an
		goto an
	}
	ao = an
t:
	switch c - ao - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto ap
	default:
		i = h
		goto a
	}
c:
	if v != 0 {
		I = A
		z = v
		J = h
		goto d
	}
	ap = h
	goto Q
al:
	u = e - am + 4
	switch am - 2 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	aX = u - 3
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if b7 < 0 {
		A = u
		v = aX
		goto c
	}
aq:
	aY = u - 2
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if b8 < 0 {
		A = u
		v = aY
		goto c
	}
ar:
	aZ = u - 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if b9 < 0 {
		A = u
		v = aZ
		goto c
	}
	V = u
	goto am
ao:
	a1 = int32(uint32(base.I32_ctz(a0))>>3) + K
	if a1 != 0 {
		I = K
		z = a1
		J = h
		goto d
	}
	i = h
	goto a
u:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	cd = base.B2i32(0 <= a4)
	if 0 <= a4 {
		i = h
		goto a
	}
	A = cd
	v = S
	goto c
v:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cc = base.B2i32(a3 < 0)
	if a3 < 0 {
		A = cc
		v = T
		goto c
	}
	goto u
ap:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	cb = base.B2i32(a2 < 0)
	if a2 < 0 {
		A = cb
		v = y
		goto c
	}
	goto v
R:
	a5 = aq
	goto S
T:
	m.StepsLeft = b
	return i
}
func Fn5858(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, bU, bV, bW, bX, bY, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var c, b, a1, a2, W, X, Y, ax, ay, b8, b9, ca, cb, cc, cd, ce int32
	var u, cf, cg, a3, a4, az, A, ch, a5, aA, ci, a6, cj, ck, B, cl int32
	var a7, a8, cm, cn, aB, co, o, v, cp, a9, cq, cr, aC, ba, bb, bc int32
	var aD, bd, cs, aE, be, ct, cu, cv, aF, bf, bg, p, C, f, h, w int32
	var cw, aG, bh, aH, bi, cx, D, bj, cy, cz, E, cA, Z, cB, q, cC int32
	var aa, cD, cE, cF, cG, cH, ab, cI, cJ, cK, cL, r, bk, bl, bm, cM int32
	var cN, cO, cP, cQ, cR, cS, ac, cT, cU, bn, cV, aI, i, cW, bo, ad int32
	var cX, bp, aJ, cY, bq, cZ, c0, ae, c1, c2, br, c3, aK, c4, bs, bt int32
	var c5, c6, c7, aL, aM, aN, c8, c9, da, db, dc, dd, af, de, df, dg int32
	var bu, dh, x, di, ag, dj, bv, dk, bw, bx, by, ah, ai, aj, n, dl int32
	var bz, bA, dm, bB, aO, bC, dn, do, bD, y, F, j, ak, dp, dq, dr int32
	var e, G, ds, dt, z, H, du, dv, dw, dx, dy, dz, aP, dA, dB, I int32
	var bE, s, dC, bF, J, K, L, dD, dE, al, am, an, ao, dF, bG, dG int32
	var dH, dI, bH, ap, aQ, aR, aS, aT, dJ, bI, aq, ar, as, at, au, dK int32
	var bJ, dL, dM, dN, dO, dP, aU, dQ, dR, dS, t, av, bK, dT, dU, dV int32
	var dW, dX, dY, dZ, aV, d0, d1, aW, bL, d2, d3, d4, aw, N, d5, bM int32
	var d6, bN, d7, d8, aX, d9, aY, bO, ea, aZ, eb, ec, bP, ed, bQ, bR int32
	var bS, ee, ef, eg, eh, ei, ej, a0, ek, el, em, en, eo, ep, O, P int32
	var Q, R, S, T, U, V, eq, er, es, et, eu, ev, k, ew, ex, ey int32
	var bT int64
	_ = ec
	l = 0
	bU = m.G1
	if bU == 2 {
		goto q
	}
	c = l0
	b = l1
	a1 = l
	a2 = l
	W = l
	X = l
	Y = l
	ax = l
	ay = l
r:
	b8 = m.G1
	if b8 == 2 {
		goto s
	}
	u = l
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	az = a1
	A = a2
v:
	ch = m.G1
	if A != 0 {
		goto w
	}
	a5 = 1
x:
	aA = 0
	ci = m.G1
	if base.B2i32(ci == aA)|base.B2i32(u == aA) != 0 {
		goto y
	}
	a6 = aA
z:
	if a6 != 0 {
		goto A
	}
	B = az
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	o = ax
	v = ay
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	p = B
	C = A
	f = W
	h = X
	w = Y
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	Z = w
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	q = Z
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
	x = h
N:
	di = m.G1
	if di == 0 {
		goto O
	}
	bx = p
	by = f
P:
	ah = bx
	ai = by
	aj = x
	n = q
c:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	y = ah
	F = C
	j = ai
	ak = aj
R:
	dp = m.G1
	if dp == 0 {
		goto S
	}
	e = F
	G = ak
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	z = G
	H = n
V:
	du = m.G1
	if du == 0 {
		goto W
	}
X:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(u == 3) != 0 {
		goto Y
	}
d:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	bF = j
aa:
	J = bF
	K = z
	L = H
e:
	dD = m.G1
	if dD == 0 {
		goto ab
	}
	al = e
	am = J
	an = K
	ao = L
j:
	dF = m.G1
	if dF == 0 {
		goto ac
	}
	bH = y
ad:
	ap = bH
	aQ = al
	aR = am
	aS = an
	aT = ao
k:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
af:
	aq = ap
	ar = aQ
	as = aR
	at = aS
	au = aT
f:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(u == 4) != 0 {
		goto ag
	}
ah:
	eo = m.G1
	if eo == 0 {
		goto ai
	}
aj:
	m.StepsLeft = d
	return
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bZ
	b = b7
	a1 = b1
	a2 = b0
	W = b2
	X = b4
	Y = b3
	ax = b5
	ay = b6
	goto r
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = V
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = U
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 36
	m.StepsLeft = d
	return
s:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	u = ce
	goto t
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = 127
	a4 = int32(uint32(cg)>>22) & a3
	az = a4
	A = base.B2i32(a4 != a3)
	goto v
w:
	a5 = ch
	goto x
y:
	a6 = a5
	goto z
A:
	m.StepsLeft = d - 1
	cj = Fn1843(m, b)
	a = m.M
	d = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		O = az
		P = A
		Q = W
		R = X
		S = Y
		T = ax
		U = ay
		V = 0
		goto a
	}
	B = cj
	goto B
C:
	a7 = 0
	if B < a7 {
		aB = a7
		goto l
	}
	a8 = B & 16777215
	cm = *(*int32)(unsafe.Add(a, _consts[11]))
	if cm <= a8 {
		aB = 0
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[12])))
	aB = cn
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	o = aB
	v = co
	goto D
E:
	m.StepsLeft = d - 1
	Fn5859(m, c)
	a = m.M
	d = m.StepsLeft
	a9 = 1
	cq = m.G1
	if cq == a9 {
		O = B
		P = A
		Q = W
		R = X
		S = Y
		T = o
		U = v
		V = a9
		goto a
	}
	goto F
G:
	aC = 12
	ba = *(*int32)(unsafe.Add(a, uint32(b+aC)))
	*(*int32)(unsafe.Add(a, uint32(c+aC))) = ba
	bb = c & 3
	bc = *(*int32)(unsafe.Add(a, uint32(o+aC)))
	if c == 0 {
		goto b
	}
	if bb != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 26 {
		goto b
	}
	if aD&127002 == 53274 {
		goto b
	}
	if aD&131072 != 0 {
		goto ak
	}
	bd = 1610612736
al:
	aE = bd
am:
	be = 66584576
	if aE&be != be {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct+16))))
	cv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aF = cv
	bf = cu
ao:
	bg = aF + bc
	p = aF
	C = bb
	f = bg
	h = bc
	w = base.B2i32(bf-16 < bg)
	goto H
b:
	cs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aE = cs
	goto am
ak:
	bd = 1879048193
	goto al
an:
	aF = ba
	bf = int32(uint32(aE)>>17)&508 + 12
	goto ao
I:
	if w != 0 {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		Z = cA & 32
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		aH = aG
		goto m
	}
	if C != 0 {
		aH = aG
		goto m
	}
	bh = aG & -1073754113
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	aH = bh
m:
	bi = c + 16
	if aH&8192 != 0 {
		goto ap
	}
	D = bi
aq:
	bj = b + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cy&32 != 0 {
		goto ar
	}
	E = bj
as:
	if f == 0 {
		aq = E
		ar = D
		as = f
		at = h
		au = w
		goto f
	}
	if f == 0 {
		aq = E
		ar = D
		as = f
		at = h
		au = w
		goto f
	}
	base.MemoryCopy(m, D, E, f)
	aq = E
	ar = D
	as = f
	at = h
	au = w
	goto f
ap:
	cx = *(*int32)(unsafe.Add(a, uint32(bi)))
	D = cx
	goto aq
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	E = cz
	goto as
K:
	if Z != 0 {
		ah = p
		ai = f
		aj = h
		n = Z
		goto c
	}
	q = b + 16
	goto L
M:
	aa = 0
	cD = m.G1
	if cD == 2 {
		goto at
	}
	r = p
	bk = aa
	bl = aa
	bm = aa
au:
	cM = m.G1
	if cM == 2 {
		goto av
	}
	ac = aa
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	aI = bk
	i = bl
	bT = 0
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	aJ = bm
aA:
	cY = m.G1
	bq = 0
	if base.B2i32(cY == bq)|base.B2i32(ac == bq) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	ae = aJ
aE:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ac == 1) != 0 {
		goto aF
	}
	aK = r
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	bs = aK
	bt = ae
aI:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ac == 2) != 0 {
		goto aJ
	}
aK:
	c7 = m.G1
	if c7 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dh = m.G1
	if dh == 1 {
		O = p
		P = C
		Q = f
		R = h
		S = q
		T = o
		U = v
		V = 2
		goto a
	}
	x = bu
	goto N
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = cI
	bk = cL
	bl = cJ
	bm = cK
	goto au
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aI
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	bu = 0
	goto n
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ac = cS
	goto aw
ax:
	cU = m.G0
	bn = cU - 32
	m.G0 = bn
	cV = *(*int32)(unsafe.Add(a, _consts[20]))
	aI = cV
	i = bn
	bT = base.I64_extend_i32_u(r)
	goto ay
az:
	bo = base.I32_wrap_i64(bT)
	ad = h + bo
	if uint32(bo) <= uint32(ad) {
		ae = ad
		goto aE
	}
	m.StepsLeft = d - 1
	cX = Fn2726(m)
	a = m.M
	d = m.StepsLeft
	if cX != 0 {
		bs = r
		bt = ad
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	aJ = ad
	goto aA
aB:
	m.StepsLeft = d - 1
	Fn2727(m, aI, 16870788, i)
	a = m.M
	d = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aL = r
		aM = aJ
		aN = 0
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = d - 1
	c2 = Fn2867(m, ae)
	a = m.M
	d = m.StepsLeft
	br = 1
	c3 = m.G1
	if c3 == br {
		aL = r
		aM = ae
		aN = br
		goto g
	}
	aK = c2
	goto aG
aH:
	m.G0 = i + 32
	bu = aK
	goto n
aJ:
	m.StepsLeft = d - 1
	Fn2728(m)
	a = m.M
	d = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aL = bs
		aM = bt
		aN = 2
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if f == 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	base.MemoryCopy(m, x, q, f)
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	ag = b + 12
	*(*int32)(unsafe.Add(a, uint32(ag))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	dj = base.B2i32(b == 0)
	if b == 0 {
		ah = dj
		ai = ag
		aj = x
		n = q
		goto c
	}
	bv = b & 3
	if bv != 0 {
		ah = bv
		ai = ag
		aj = x
		n = q
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	bw = dk&-405505 | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = bw
	by = ag
	goto P
Q:
	bz = 0
	bA = base.B2i32(C == bz) & base.B2i32(c != bz)
	if bA != 0 {
		goto aM
	}
aN:
	bB = 16
	aO = b + bB
	bC = c + bB
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dn&32 != 0 {
		goto aO
	}
	bD = aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	y = aO
	F = base.B2i32(b == 0)
	j = bA
	ak = bC
	goto R
aM:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dm&-405505 | 8192
	goto aN
aO:
	do = *(*int32)(unsafe.Add(a, uint32(aO)))
	bD = do
	goto aP
S:
	if F != 0 {
		al = F
		am = j
		an = ak
		ao = n
		goto j
	}
	if b&3 != 0 {
		al = F
		am = j
		an = ak
		ao = n
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+20)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	e = dq
	G = dr & 16
	goto T
U:
	if G == 0 {
		goto aQ
	}
	if j != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	z = e & 3
	H = base.B2i32(e == 0)
	goto V
aQ:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	J = j
	K = G
	L = n
	goto e
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if dt < 0 {
		J = j
		K = G
		L = n
		goto e
	}
	goto aS
W:
	if H != 0 {
		goto d
	}
	if z != 0 {
		goto d
	}
	goto X
Y:
	m.StepsLeft = d - 1
	Fn2743(m, c, e)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		O = y
		P = e
		Q = j
		R = z
		S = H
		T = o
		U = v
		V = 3
		goto a
	}
	goto d
Z:
	if j != 0 {
		goto aT
	}
aU:
	dz = m.G0
	aP = dz - 16
	m.G0 = aP
	dA = *(*int32)(unsafe.Add(a, _consts[26]))
	if dA == 0 {
		goto aV
	}
aW:
	m.G0 = aP + 16
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I&131072 != 0 {
		s = I
		goto h
	}
	if e == 0 {
		s = I
		goto h
	}
	if z != 0 {
		s = I
		goto h
	}
	bE = I | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	s = bE
h:
	dC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dC|s&262144 != 0 {
		J = s
		K = z
		L = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s | 262144
	bF = s
	goto aa
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dy | 4096
	goto aU
aV:
	dB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dB
	goto aW
ab:
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dE & -1073754113
	ap = y
	aQ = e
	aR = J
	aS = K
	aT = L
	goto k
ac:
	bG = 20
	dG = *(*int32)(unsafe.Add(a, uint32(b+bG)))
	*(*int32)(unsafe.Add(a, uint32(c+bG))) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dH&32 == 0 {
		ap = y
		aQ = al
		aR = am
		aS = an
		aT = ao
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	bH = dI
	goto ad
ae:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bI
	goto af
ag:
	bJ = 0
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	t = c
	av = o
	bK = bJ
aY:
	dT = m.G1
	if dT == 2 {
		goto aZ
	}
	aV = bJ
a0:
	d0 = m.G1
	if d0 == 0 {
		goto a1
	}
	aw = av
	N = bK
a2:
	d5 = m.G1
	if N != 0 {
		goto a3
	}
	bM = 1
a4:
	if bM != 0 {
		goto a5
	}
	aY = N
a6:
	bO = 1
	ea = m.G1
	if ea != 0 {
		goto a7
	}
	aZ = aw<<(uint(bO)%32) | bO
a8:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aV == 1) != 0 {
		goto a9
	}
i:
	en = m.G1
	if en == 1 {
		O = aq
		P = ar
		Q = as
		R = at
		S = au
		T = o
		U = v
		V = 4
		goto a
	}
	goto ah
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	dR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	t = dQ
	av = dS
	bK = dR
	goto aY
p:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bS
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	goto i
aZ:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aV = dZ
	goto a0
a1:
	if av == 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(av+68)))
	aW = d1 & 16777215
	if 126 < uint32(aW) {
		goto bb
	}
	bL = aW
bc:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d2&-532676609 | bL<<22
	goto i
bb:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d3 | 532676608
	d4 = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = aW
	N = d4
	goto a2
ba:
	bL = 0
	goto bc
a3:
	bM = d5
	goto a4
a5:
	d6 = m.G1
	bN = 0
	if base.B2i32(d6 == bN)|base.B2i32(aV == bN) != 0 {
		goto bd
	}
	aX = N
be:
	d9 = m.G1
	if d9 == 0 {
		goto bf
	}
bg:
	aY = aX
	goto a6
bd:
	m.StepsLeft = d - 1
	d7 = Fn6212(m, 16846499, 8)
	a = m.M
	d = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bQ = aw
		bR = N
		bS = 0
		goto p
	}
	aX = d7
	goto be
bf:
	*(*int32)(unsafe.Add(a, _consts[69])) = aX
	goto bg
a7:
	aZ = aw
	goto a8
a9:
	m.StepsLeft = d - 1
	ec = Fn6774(m, t, aY, aZ)
	a = m.M
	d = m.StepsLeft
	bP = 1
	ed = m.G1
	if ed == bP {
		bQ = aZ
		bR = aY
		bS = bP
		goto p
	}
	goto i
ai:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ep&-3145729 | v&3145728
	goto aj
}
func Fn6030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cL, cM, cN, cO, cP, t, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c, ab, by, bz, bA, bB, aN, J, bC, e, c0, c1, c2, c3, c4 int32
	var c5, c6, f, c7, c8, bD, aO, aP, bE, c9, da, db, bF, aQ, q, y int32
	var r, aR, dc, bG, dd, de, d, df, bH, ac, ad, dg, bI, bJ, ae, af int32
	var dh, bK, di, dj, bL, dk, bM, ag, dl, bN, bO, dm, dn, aS, do, dp int32
	var dq, bP, ah, ai, aj, dr, ds, dt, aT, du, dv, bQ, bR, aU, F, z int32
	var dw, ak, dx, dy, bS, aV, bT, dz, dA, al, dB, am, dC, bU, dD, dE int32
	var K, dF, aW, dG, I, dH, dI, dJ, dK, dL, L, dM, dN, dO, dP, dQ int32
	var bV, bW, bX, aX, an, dR, dS, dT, dU, dV, dW, dX, ao, dY, dZ, bY int32
	var d0, d1, N, ap, aq, d2, bZ, d3, b0, d4, d5, aY, d6, ar, d7, b1 int32
	var as, d8, d9, b2, ea, O, eb, b3, b4, aZ, a0, ec, ed, ee, b5, ef int32
	var b6, eg, a1, a2, a3, a4, eh, ei, ej, ek, el, em, P, en, eo, ep int32
	var b7, eq, u, er, at, es, b8, et, eu, au, ev, av, ew, b9, aw, a5 int32
	var ca, ax, ex, ey, B, s, ez, eA, eB, cb, eC, ay, eD, eE, eF, Q int32
	var eG, cc, R, eH, cd, az, eI, ce, eJ, eK, a6, eL, S, T, U, V int32
	var W, eM, cf, aA, eN, eO, eP, eQ, eR, aB, eS, eT, eU, eV, a7, cg int32
	var ch, ci, eW, eX, eY, eZ, e0, e1, e2, cj, e3, e4, a8, X, e5, G int32
	var e6, e7, e8, e9, fa, fb, ck, fc, fd, a9, fe, cl, ff, ba, fg, aC int32
	var bb, bc, bd, fh, cm, cn, fi, fj, fk, fl, fm, fn, fo, fp, aD, fq int32
	var fr, fs, ft, fu, H, co, cp, A, C, cq, D, aE, be, cr, fv, fw int32
	var E, v, fx, fy, fz, cs, fA, fB, fC, ct, Y, fD, fE, aF, fF, cu int32
	var fG, fH, Z, fI, aG, fJ, fK, aH, fL, fM, fN, aa, aI, fO, cv, fP int32
	var cw, fQ, fR, aJ, bf, bg, bh, bi, bj, bk, fS, cx, bl, bm, bn, aK int32
	var bo, bp, bq, fT, br, cy, cz, cA, cB, cC, cD, fU, bs, fV, fW, fX int32
	var fY, fZ, bt, f0, f1, f2, aL, cE, cF, f3, f4, f5, f6, f7, f8, f9 int32
	var bu, ga, gb, cG, gc, aM, bv, gd, cH, ge, gf, bw, gg, gh, gi, cI int32
	var gj, gk, cJ, cK, gl, gm, gn, gp, gq, gr, bx, gs, gt, gu, gv, gw int32
	var g, h, i, j, k, l, n, o, p, gx, gy, gz, gA, gB, gC, w int32
	var gD, gE, gF int32
	_ = fQ
	x = 0
	cL = m.G1
	if cL == 2 {
		goto l
	}
	c = l0
	ab = l1
	by = x
	bz = x
	bA = x
	bB = x
	aN = x
	J = x
	bC = x
	e = x
m:
	c0 = m.G1
	if c0 == 2 {
		goto n
	}
	f = x
o:
	c7 = m.G1
	if c7 == 0 {
		goto p
	}
	aQ = by
	q = bz
	y = bA
	r = bB
	aR = bC
q:
	dc = m.G1
	bG = 0
	if base.B2i32(dc == bG)|base.B2i32(f == bG) != 0 {
		goto r
	}
	d = aN
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	ac = ab
	ad = aQ
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	ae = ac
	af = ad
w:
	dh = m.G1
	if af != 0 {
		goto x
	}
	bK = 1
y:
	if bK != 0 {
		goto z
	}
	ag = ae
A:
	dl = m.G1
	if dl == 0 {
		goto B
	}
	ah = ag
	ai = af
	aj = J
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	aT = ah
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	bR = ai
G:
	aU = aT
	F = bR
	z = aj
H:
	dw = m.G1
	if dw != 0 {
		goto I
	}
	ak = base.B2i32(aU == 3145728)
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	al = ak
L:
	dB = m.G1
	if dB == 0 {
		goto M
	}
	am = al
N:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	K = am
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	aW = K
R:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	u = q
T:
	er = m.G1
	if er != 0 {
		goto U
	}
	at = y + 12
V:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	au = at
X:
	ev = m.G1
	if ev != 0 {
		goto Y
	}
	av = base.B2i32(au == 2)
Z:
	ew = m.G1
	if ew == 0 {
		goto aa
	}
	b9 = av
ab:
	aw = au
	a5 = b9
	ca = r
	ax = z
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	B = a5
	s = ca
ae:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	cb = aw
ag:
	eC = m.G1
	if eC != 0 {
		goto ah
	}
	ay = y + 12
ai:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	Q = ay
ak:
	eG = m.G1
	if eG == 0 {
		goto al
	}
	R = ax
am:
	eH = m.G1
	if eH == 0 {
		goto an
	}
	az = Q
ao:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	a6 = c
aq:
	eL = m.G1
	if eL == 0 {
		bl = a6
		bm = az
		bn = B
		aK = u
		bo = s
		bp = R
		bq = e
		goto d
	}
	S = a6
	T = az
	U = B
	V = s
	W = R
e:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
as:
	fu = m.G1
	if fu == 0 {
		bl = S
		bm = T
		bn = U
		aK = u
		bo = V
		bp = W
		bq = e
		goto d
	}
	H = S
	co = T
	cp = U
	A = u
	C = V
	cq = W
	D = e
at:
	aE = co
	be = cp
	cr = cq
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto av
	}
	E = be
	v = cr
aw:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
	cs = aE
ay:
	fA = m.G1
	if fA == 0 {
		goto az
	}
	Y = cs
aA:
	fD = m.G1
	if fD == 0 {
		goto aB
	}
	aF = Y
aC:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
	Z = aF
aE:
	fI = m.G1
	if fI == 0 {
		goto aF
	}
	aG = Z
f:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	aH = H
aH:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	fN = m.G1
	if fN == 0 {
		goto aK
	}
	aa = aH
	aI = aG
aL:
	fO = m.G1
	cv = 0
	if base.B2i32(fO == cv)&base.B2i32(v < cv) != 0 {
		aJ = aa
		bf = aI
		bg = E
		bh = A
		bi = C
		bj = v
		bk = D
		goto g
	}
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
aN:
	aJ = aa
	bf = aI
	bg = E
	bh = A
	bi = C
	bj = v
	bk = D
g:
	fS = m.G1
	if fS != 0 {
		goto aO
	}
	cx = aJ
aP:
	bl = aJ
	bm = bf
	bn = bg
	aK = cx
	bo = bi
	bp = bj
	bq = bk
d:
	fT = m.G1
	if fT == 0 {
		goto aQ
	}
	br = bl
	cy = bm
	cz = bn
	cA = aK
	cB = bo
	cC = bp
	cD = bq
aR:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 14) != 0 {
		goto aS
	}
aT:
	gw = m.G1
	if gw == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 40
	cP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cQ
	ab = cZ
	by = cR
	bz = cT
	bA = cS
	bB = cU
	aN = cV
	J = cW
	bC = cX
	e = cY
	goto m
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = p
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 40
	m.StepsLeft = b
	return 0
n:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	f = c6
	goto o
p:
	c8 = m.G0
	bD = 16
	aO = c8 - bD
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 0
	aP = c + bD
	bE = c + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aV
	}
	bF = aP
aW:
	aQ = bE
	q = aP
	y = aO
	r = bF
	aR = c9
	goto q
aV:
	db = *(*int32)(unsafe.Add(a, uint32(aP)))
	bF = db
	goto aW
r:
	m.StepsLeft = b - 1
	dd = Fn6111(m, ab)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = c
		h = ab
		i = aQ
		j = q
		k = r
		l = aN
		n = J
		o = e
		p = 0
		goto a
	}
	d = dd
	goto s
t:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = bH & 3145728
	ad = bH
	goto u
v:
	if ac != 0 {
		aU = ac
		F = ad
		z = J
		goto H
	}
	bI = 127
	bJ = int32(uint32(ad)>>22) & bI
	ae = bJ
	af = base.B2i32(bJ != bI)
	goto w
x:
	bK = dh
	goto y
z:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 1) != 0 {
		goto aX
	}
	bM = ae
aY:
	ag = bM
	goto A
aX:
	m.StepsLeft = b - 1
	dj = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dk = m.G1
	if dk == bL {
		g = c
		h = ae
		i = af
		j = q
		k = r
		l = d
		n = J
		o = e
		p = bL
		goto a
	}
	bM = dj
	goto aY
B:
	bN = 0
	if ag < bN {
		aS = bN
		goto h
	}
	bO = ag & 16777215
	dm = *(*int32)(unsafe.Add(a, _consts[11]))
	if dm <= bO {
		aS = 0
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[12])))
	aS = dn
h:
	do = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dp&32 != 0 {
		goto aZ
	}
	bP = q
a0:
	ah = bP
	ai = aS
	aj = do
	goto C
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = dq
	goto a0
D:
	m.StepsLeft = b - 1
	ds = Fn5814(m, ah, aj, ai)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = ah
		i = ai
		j = q
		k = r
		l = d
		n = aj
		o = e
		p = 2
		goto a
	}
	aT = ds
	goto E
F:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = dv&-3145729 | aT
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	bR = bQ
	goto G
I:
	ak = aU
	goto J
K:
	if ak != 0 {
		br = c
		cy = ak
		cz = F
		cA = q
		cB = r
		cC = z
		cD = e
		goto aR
	}
	dy = m.G0
	bS = 16
	aV = dy - bS
	m.G0 = aV
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bT
	dz = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	dA = Fn6862(m, dz)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bS
	al = base.B2i32(base.B2i32(dA != 0) == 0)
	goto L
M:
	if al != 0 {
		aW = al
		goto R
	}
	am = y + 12
	goto N
O:
	bU = 1
	m.StepsLeft = b - 1
	dD = Fn6112(m, c, d, am, bU)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bU {
		g = c
		h = am
		i = F
		j = q
		k = r
		l = d
		n = z
		o = e
		p = 3
		goto a
	}
	K = dD
	goto P
Q:
	if K == 2 {
		aJ = c
		bf = K
		bg = F
		bh = q
		bi = r
		bj = z
		bk = e
		goto g
	}
	H = c
	co = K
	cp = 0
	A = q
	C = r
	cq = z
	D = c + 12
	goto at
S:
	I = 0
	dH = m.G1
	if dH == 2 {
		goto a1
	}
	bV = I
	bW = I
	bX = I
	aX = I
	an = I
a2:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ao = I
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	N = bV
	ap = bW
	aq = bX
a6:
	d2 = m.G1
	if ap != 0 {
		goto a7
	}
	bZ = 1
a8:
	if bZ != 0 {
		goto a9
	}
	ar = N
ba:
	d7 = m.G1
	if d7 == 0 {
		goto bb
	}
	as = ap
bc:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ao == 1) != 0 {
		goto bd
	}
	O = ar
be:
	eb = m.G1
	if eb == 0 {
		goto bf
	}
	aZ = as
	a0 = an
bg:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ao == 2) != 0 {
		goto bh
	}
	b5 = aX
bi:
	ef = m.G1
	if ef == 0 {
		goto bj
	}
bk:
	b6 = O
bl:
	eg = m.G1
	if eg == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		g = c
		h = aW
		i = F
		j = q
		k = r
		l = d
		n = z
		o = e
		p = 4
		goto a
	}
	u = b7
	goto T
a1:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bV = dM
	bW = dN
	bX = dO
	aX = dQ
	an = dP
	goto a2
b:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = a4
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aX
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	b7 = 0
	goto i
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ao = dX
	goto a4
a5:
	dZ = m.G0
	bY = dZ - 16
	m.G0 = bY
	d0 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	d1 = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	N = d0
	ap = base.B2i32(d1 == 0)
	aq = bY
	goto a6
a7:
	bZ = d2
	goto a8
a9:
	d3 = m.G1
	b0 = 0
	if base.B2i32(d3 == b0)|base.B2i32(ao == b0) != 0 {
		goto bn
	}
	aY = N
bo:
	d6 = m.G1
	if d6 == 0 {
		b6 = aY
		goto bl
	}
	ar = aY
	goto ba
bn:
	m.StepsLeft = b - 1
	d4 = Fn2739(m, N, 8199, 24)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		a1 = N
		a2 = ap
		a3 = an
		a4 = 0
		goto b
	}
	aY = d4
	goto bo
bb:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b1
	as = b1
	goto bc
bd:
	m.StepsLeft = b - 1
	d9 = Fn2738(m, as, ar, 7, 24)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	ea = m.G1
	if ea == b2 {
		a1 = ar
		a2 = as
		a3 = an
		a4 = b2
		goto b
	}
	O = d9
	goto be
bf:
	b3 = O + 20
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = O + 12
	*(*int64)(unsafe.Add(a, uint32(b4))) = 0
	aZ = b3
	a0 = b4
	goto bg
bh:
	m.StepsLeft = b - 1
	ed = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		a1 = O
		a2 = aZ
		a3 = a0
		a4 = 2
		goto b
	}
	b5 = ed
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b5
	goto bk
bm:
	m.G0 = aq + 16
	b7 = b6
	goto i
U:
	at = aW
	goto V
W:
	b8 = 1
	m.StepsLeft = b - 1
	et = Fn6112(m, c, d, at, b8)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == b8 {
		g = c
		h = at
		i = F
		j = u
		k = r
		l = d
		n = z
		o = e
		p = 5
		goto a
	}
	au = et
	goto X
Y:
	av = F
	goto Z
aa:
	if av != 0 {
		S = c
		T = au
		U = av
		V = r
		W = z
		goto e
	}
	b9 = 0
	goto ab
ad:
	ey = *(*int32)(unsafe.Add(a, uint32(y)+12))
	B = ey
	s = a5
	goto ae
af:
	m.StepsLeft = b - 1
	eA = Fn1353(m, u, aw)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = c
		h = aw
		i = B
		j = u
		k = s
		l = d
		n = ax
		o = e
		p = 6
		goto a
	}
	cb = eA
	goto ag
ah:
	ay = cb
	goto ai
aj:
	m.StepsLeft = b - 1
	eE = Fn6112(m, c, d, ay, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		g = c
		h = ay
		i = B
		j = u
		k = s
		l = d
		n = ax
		o = e
		p = 7
		goto a
	}
	Q = eE
	goto ak
al:
	cc = base.B2i32(Q != 2)
	if Q != 2 {
		aw = Q
		a5 = B
		ca = s
		ax = cc
		goto ac
	}
	R = cc
	goto am
an:
	cd = base.B2i32(s < 0)
	if s < 0 {
		S = c
		T = cd
		U = B
		V = s
		W = R
		goto e
	}
	az = cd
	goto ao
ap:
	ce = 1
	m.StepsLeft = b - 1
	eJ = Fn6113(m, d, c, s, ce, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == ce {
		g = c
		h = az
		i = B
		j = u
		k = s
		l = d
		n = R
		o = e
		p = 8
		goto a
	}
	a6 = eJ
	goto aq
ar:
	cf = 2
	aA = 0
	eN = m.G1
	if eN == cf {
		goto bp
	}
	a7 = cf
	cg = aA
	ch = aA
	ci = aA
bq:
	eW = m.G1
	if eW == 2 {
		goto br
	}
	cj = aA
bs:
	e3 = m.G1
	if e3 == 0 {
		goto bt
	}
	bb = cg
	bc = ch
	bd = ci
bu:
	fh = m.G1
	cm = 0
	if base.B2i32(fh == cm)|base.B2i32(cj == cm) != 0 {
		goto bv
	}
bw:
	fj = m.G1
	if fj == 0 {
		goto bx
	}
j:
	ft = m.G1
	if ft == 1 {
		g = S
		h = T
		i = U
		j = u
		k = V
		l = d
		n = W
		o = e
		p = 9
		goto a
	}
	goto as
bp:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	a7 = eS
	cg = eT
	ch = eV
	ci = eU
	goto bq
by:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a7
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bc
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	goto j
br:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cj = e2
	goto bs
bt:
	e4 = m.G0
	a8 = e4 - 16
	m.G0 = a8
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = X
	e5 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	G = e5
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if e6 != 0 {
		goto bA
	}
bB:
	e8 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if e9&2147418113 == 1717960705 {
		goto bC
	}
	ck = G + 28
	fc = *(*int32)(unsafe.Add(a, uint32(X)))
	fd = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if uint32(ck) < uint32(fc+fd<<2) {
		G = ck
		goto bz
	}
	aC = 0
c:
	bb = aC
	bc = X
	bd = a8
	goto bu
bD:
	a9 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if fe&2 != 0 {
		aC = a9
		goto c
	}
	cl = a9
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cl-4)))
	ba = ff & -4
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if fg&2 == 0 {
		cl = ba
		goto bE
	}
	aC = ba
	goto c
bA:
	e7 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if e7 != 0 {
		goto bD
	}
	goto bB
bC:
	fa = *(*int32)(unsafe.Add(a, uint32(G+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	aC = fb
	goto c
bv:
	cn = 1
	m.StepsLeft = b - 1
	Fn6927(m, bc, bb, cn, a7)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cn {
		goto by
	}
	goto bw
bx:
	m.G0 = bd + 16
	goto j
av:
	fw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	E = fw
	v = be
	goto aw
ax:
	m.StepsLeft = b - 1
	fy = Fn7050(m, aE)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = H
		h = aE
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 10
		goto a
	}
	cs = fy
	goto ay
az:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if fB&32 != 0 {
		goto bF
	}
	ct = A
bG:
	Y = base.B2i32(ct != C)
	goto aA
bF:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = fC
	goto bG
aB:
	if Y != 0 {
		aG = Y
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR != fE {
		aG = Y
		goto f
	}
	aF = y + 12
	goto aC
aD:
	cu = 1
	m.StepsLeft = b - 1
	fG = Fn6112(m, H, d, aF, cu)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == cu {
		g = H
		h = aF
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 11
		goto a
	}
	Z = fG
	goto aE
aF:
	if Z == 2 {
		aa = H
		aI = Z
		goto aL
	}
	aE = Z
	be = E
	cr = v
	goto au
aG:
	fK = *(*int32)(unsafe.Add(a, _consts[32]))
	aH = fK
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2269(m, aH, 16879649, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = aH
		h = aG
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cw = 1
	m.StepsLeft = b - 1
	fQ = Fn6113(m, d, aa, v, cw, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cw {
		g = aa
		h = aI
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 13
		goto a
	}
	goto aN
aO:
	cx = bh
	goto aP
aQ:
	m.G0 = y + 16
	m.StepsLeft = b
	return aK
aS:
	bs = 0
	fV = m.G1
	if fV == 2 {
		goto bH
	}
	aL = br
	cE = bs
	cF = bs
bI:
	f3 = m.G1
	if f3 == 2 {
		goto bJ
	}
	bu = bs
bK:
	ga = m.G1
	if ga == 0 {
		goto bL
	}
	aM = cE
	bv = cF
bM:
	gd = m.G1
	cH = 0
	if base.B2i32(gd == cH)|base.B2i32(bu == cH) != 0 {
		goto bN
	}
	bw = aL
bO:
	gg = m.G1
	if gg == 0 {
		goto bP
	}
bQ:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bu == 1) != 0 {
		goto bR
	}
bS:
	gk = m.G1
	if gk == 0 {
		goto bT
	}
bU:
	gv = m.G1
	if gv == 1 {
		g = br
		h = cy
		i = cz
		j = cA
		k = cB
		l = d
		n = cC
		o = cD
		p = 14
		goto a
	}
	goto aT
bH:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	aL = f0
	cE = f2
	cF = f1
	goto bI
k:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = cK
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bv
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	goto bU
bJ:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bu = f9
	goto bK
bL:
	gb = m.G0
	cG = gb - 16
	m.G0 = cG
	gc = *(*int32)(unsafe.Add(a, _consts[20]))
	aM = cG
	bv = gc
	goto bM
bN:
	m.StepsLeft = b - 1
	ge = Fn2561(m, aL)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cJ = aL
		cK = 0
		goto k
	}
	bw = ge
	goto bO
bP:
	gh = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = gh
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn2269(m, bv, 16806548, aM)
	a = m.M
	b = m.StepsLeft
	cI = 1
	gj = m.G1
	if gj == cI {
		cJ = bw
		cK = cI
		goto k
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ds, dt, du, dv, dw, e, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, O, X, c, a7, b1, an, b2, ao, Y, Z, aa, ab, dJ int32
	var dK, dL, dM, dN, dO, dP, f, dQ, b3, b4, a8, d, dR, b5, ac, dS int32
	var dT, dU, dV, dW, ad, dX, dY, dZ, d0, d1, g, b6, b7, a9, ba, d2 int32
	var d3, d4, d5, d6, d7, d8, ap, d9, b8, aq, ar, ea, b9, eb, ca, ec int32
	var ed, y, ee, as, bb, at, au, ef, cb, cc, av, aw, eg, cd, eh, ei int32
	var ce, ej, cf, bc, ek, el, cg, em, ch, ci, bd, be, en, eo, ep, eq int32
	var cj, D, er, ck, bf, bg, bh, bi, bj, es, et, eu, ev, ew, ex, ae int32
	var ey, ez, eA, eB, eC, eD, cl, cm, ax, ay, eE, cn, eF, eG, co, eH int32
	var cp, az, eI, cq, cr, eJ, eK, bk, bl, eL, eM, cs, bm, v, aA, bn int32
	var eN, bo, ct, E, cu, cv, F, bp, bq, br, bs, eO, bt, G, aB, eP int32
	var cw, cx, cy, bu, bv, eQ, eR, eS, bw, eT, P, bx, eU, z, A, w int32
	var x, eV, eW, eX, H, eY, eZ, e0, cz, aC, cA, by, bz, aD, e1, af int32
	var e2, e3, e4, e5, e6, ag, e7, e8, e9, fa, fb, h, cB, cC, bA, bB int32
	var fc, fd, fe, ff, fg, fh, fi, aE, fj, cD, aF, aG, fk, cE, fl, cF int32
	var fm, fn, B, fo, aH, bC, aI, aJ, fp, cG, cH, aK, aL, fq, cI, fr int32
	var fs, cJ, ft, cK, bD, fu, fv, cL, fw, cM, cN, bE, bF, fx, fy, fz int32
	var fA, cO, I, fB, cP, bG, bH, bI, bJ, bK, fC, fD, fE, fF, fG, fH int32
	var ah, fI, fJ, fK, fL, fM, fN, cQ, cR, aM, aN, fO, cS, fP, fQ, fR int32
	var cT, aO, fS, cU, cV, fT, fU, bL, fV, fW, bM, cW, fX, fY, aP, J int32
	var Q, aQ, K, aR, ai, fZ, f0, f1, aj, f2, f3, f4, aS, aT, aU, aV int32
	var f5, f6, f7, bN, f8, cX, L, cY, bO, R, bP, cZ, bQ, bR, f9, c0 int32
	var c1, bS, S, aW, ga, aX, gb, gc, gd, ge, gf, T, gg, gh, gi, gj int32
	var gk, gl, aY, N, C, bT, c2, c3, gm, gn, gp, gq, gr, gs, gt, bU int32
	var gu, gv, c4, c5, U, c6, ak, gw, gx, c7, gy, gz, bV, gA, c8, c9 int32
	var V, gB, aZ, gC, gD, da, gE, a0, gF, gG, a1, gH, bW, gI, db, gJ int32
	var a2, dc, gK, dd, de, al, gL, df, bX, gM, dg, dh, di, gN, gO, gP int32
	var gQ, gR, gS, W, gT, gU, gV, dj, gW, a3, gX, bY, gY, gZ, g0, dk int32
	var am, a4, bZ, dl, dm, g1, dn, a5, a6, do, b0, dp, g2, dq, dr, j int32
	var k, l, n, o, p, q, r, s, t, g3, g4, g5, g6, g7, g8, i int32
	var g9, ha, hb int32
	u = 0
	ds = m.G1
	if ds == 2 {
		goto t
	}
	O = l0
	X = l1
	c = l2
	a7 = u
	b1 = u
	an = u
	b2 = u
	ao = u
	Y = u
	Z = u
	aa = u
	ab = u
u:
	dJ = m.G1
	if dJ == 2 {
		goto v
	}
	f = u
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	a8 = b1
	d = b2
y:
	dR = m.G1
	b5 = 0
	if base.B2i32(dR == b5)|base.B2i32(f == b5) != 0 {
		goto z
	}
A:
	eC = m.G1
	if eC == 0 {
		goto B
	}
	ax = a7
	ay = a8
C:
	eE = m.G1
	if ay != 0 {
		goto D
	}
	cn = 1
E:
	if cn != 0 {
		goto F
	}
	az = ax
G:
	eI = m.G1
	if eI == 0 {
		goto H
	}
	bm = az
	v = ay
	aA = an
	bn = ao
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	ct = bn
K:
	E = X
	cu = bm
	cv = aA
	F = ct
	bp = Y
	bq = Z
	br = aa
	bs = ab
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if eO == 0 {
		goto M
	}
	G = cu
	aB = cv
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	bv = aB
P:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	bw = G
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
T:
	P = bw
	bx = bv
U:
	eU = m.G1
	if eU == 0 {
		goto V
	}
	z = bp
	A = bq
	w = br
	x = bs
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 3) != 0 {
		goto X
	}
	H = bx
Y:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 4) != 0 {
		goto Z
	}
aa:
	e0 = m.G1
	if e0 == 0 {
		goto ab
	}
	by = E
	bz = P
	aD = F
ac:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	fM = m.G1
	if fM == 0 {
		goto af
	}
	aM = by
	aN = bz
ag:
	fO = m.G1
	if aM != 0 {
		goto ah
	}
	cS = 1
ai:
	if cS != 0 {
		goto aj
	}
	aO = aN
ak:
	fS = m.G1
	if fS == 0 {
		goto al
	}
	aP = aM
	J = aO
	Q = v
	aQ = H
	K = aD
	aR = z
	ai = A
am:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aj = aP
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	aS = aQ
	aT = aR
	aU = w
	aV = x
aq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	bN = Q
as:
	f8 = m.G1
	if f8 == 0 {
		am = aj
		a4 = J
		bZ = bN
		dl = K
		dm = ai
		goto at
	}
	cX = aj
	L = J
	cY = bN
	bO = aS
	R = K
	bP = aT
	cZ = ai
	bQ = aU
	bR = aV
au:
	f9 = m.G1
	if f9 == 0 {
		goto av
	}
	bS = cX
	S = cY
	aW = cZ
aw:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	a3 = bS
ay:
	gX = m.G1
	if gX != 0 {
		goto az
	}
	bY = a3 + L
aA:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
	dk = S
aC:
	am = a3
	a4 = L
	bZ = dk
	dl = R
	dm = aW
at:
	g1 = m.G1
	if g1 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 48
	dw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = dx
	X = dI
	c = dy
	a7 = dz
	b1 = dA
	an = dB
	b2 = dC
	ao = dD
	Y = dE
	Z = dF
	aa = dG
	ab = dH
	goto u
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = t
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 48
	m.StepsLeft = b
	return 0
v:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	f = dP
	goto w
x:
	b3 = m.G0
	b4 = b3 - 288
	m.G0 = b4
	a8 = b3
	d = b4
	goto y
z:
	ac = 0
	dS = m.G1
	if dS == 2 {
		goto aE
	}
	g = c
	b6 = ac
	b7 = ac
	a9 = ac
	ba = ac
aF:
	d2 = m.G1
	if d2 == 2 {
		goto aG
	}
	ap = ac
aH:
	d9 = m.G1
	if d9 == 0 {
		goto aI
	}
	aq = b6
	ar = b7
aJ:
	ea = m.G1
	if ar != 0 {
		goto aK
	}
	b9 = 1
aL:
	if b9 == 0 {
		D = aq
		goto b
	}
	eb = m.G1
	ca = 0
	if base.B2i32(eb == ca)|base.B2i32(ap == ca) != 0 {
		goto aM
	}
aN:
	ed = m.G1
	if ed == 0 {
		goto aO
	}
	as = aq
	bb = ar
	at = a9
	au = ba
aP:
	ef = m.G1
	if ef == 0 {
		goto aQ
	}
	av = as
	aw = bb
aR:
	eg = m.G1
	if aw != 0 {
		goto aS
	}
	cd = 1
aT:
	if cd != 0 {
		goto aU
	}
	bc = av
aV:
	ek = m.G1
	if ek == 0 {
		goto aW
	}
	ch = bc
	ci = aw
aX:
	bd = ch
	be = ci
aY:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ap == 2) != 0 {
		goto aZ
	}
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	cj = bd
a2:
	D = cj
b:
	er = m.G1
	ck = 3145728
	if base.B2i32(er == 0)&base.B2i32(D&ck == ck) != 0 {
		goto a3
	}
g:
	eB = m.G1
	if eB == 1 {
		j = X
		k = a7
		l = a8
		n = an
		o = ao
		p = Y
		q = Z
		r = aa
		s = ab
		t = 0
		goto a
	}
	goto A
aE:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 20
	dW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = dX
	b6 = d1
	b7 = dY
	a9 = d0
	ba = dZ
	goto aF
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bj
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bh
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	goto g
aG:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	ap = d8
	goto aH
aI:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = b8
	ar = base.B2i32(b8&1074288640 == 0)
	goto aJ
aK:
	b9 = ea
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5805(m, g)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bf = aq
		bg = ar
		bh = a9
		bi = ba
		bj = 0
		goto d
	}
	goto aN
aO:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if g == 0 {
		D = y
		goto b
	}
	if g&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g+12)))
	as = y
	bb = 1
	at = base.B2i32(uint32(y&532676608) < 12582912)
	au = ee
	goto aP
aQ:
	if at != 0 {
		bd = as
		be = bb
		goto aY
	}
	cb = 127
	cc = int32(uint32(as)>>22) & cb
	av = cc
	aw = base.B2i32(cc != cb)
	goto aR
aS:
	cd = eg
	goto aT
aU:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ap == 1) != 0 {
		goto a4
	}
	cf = av
a5:
	bc = cf
	goto aV
a4:
	m.StepsLeft = b - 1
	ei = Fn1843(m, g)
	a = m.M
	b = m.StepsLeft
	ce = 1
	ej = m.G1
	if ej == ce {
		bf = av
		bg = aw
		bh = at
		bi = au
		bj = ce
		goto d
	}
	cf = ei
	goto a5
aW:
	m.StepsLeft = b - 1
	el = Fn1850(m, bc)
	a = m.M
	b = m.StepsLeft
	cg = el + 12
	em = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ci = em
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn5795(m, g, au, 0, be)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bf = bd
		bg = be
		bh = at
		bi = au
		bj = 2
		goto d
	}
	goto a0
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = eq
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(g))) = D & -3145729
	goto g
B:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = 127
	cm = int32(uint32(eD)>>22) & cl
	ax = cm
	ay = base.B2i32(cm != cl)
	goto C
D:
	cn = eE
	goto E
F:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 1) != 0 {
		goto a6
	}
	cp = ax
a7:
	az = cp
	goto G
a6:
	m.StepsLeft = b - 1
	eG = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	co = 1
	eH = m.G1
	if eH == co {
		j = X
		k = ax
		l = ay
		n = an
		o = ao
		p = Y
		q = Z
		r = aa
		s = ab
		t = co
		goto a
	}
	cp = eG
	goto a7
H:
	cq = 0
	if az < cq {
		bk = cq
		goto h
	}
	cr = az & 16777215
	eJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if eJ <= cr {
		bk = 0
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cr<<4)+uint32(_consts[12])))
	bk = eK
h:
	bl = c + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eL&32 != 0 {
		goto a8
	}
	cs = bl
a9:
	bm = cs
	v = bl
	aA = base.B2i32(O <= 0)
	bn = bk
	goto I
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(bl)))
	cs = eM
	goto a9
J:
	if aA != 0 {
		cX = X
		L = bm
		cY = v
		bO = aA
		R = bn
		bP = Y
		cZ = Z
		bQ = aa
		bR = ab
		goto au
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	ct = bo
	goto K
M:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bt
	G = bt
	aB = base.B2i32(bt == 0)
	goto N
O:
	if aB != 0 {
		bu = aB
		goto i
	}
	cw = G & 3
	if cw != 0 {
		bu = cw
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	cy = base.B2i32(cx&31 == 5)
	if cx&31 == 5 {
		P = G
		bx = cy
		goto U
	}
	bu = cy
i:
	bv = bu
	goto P
Q:
	m.StepsLeft = b - 1
	eR = Fn4368(m, G, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = E
		k = G
		l = v
		n = bv
		o = F
		p = bp
		q = bq
		r = br
		s = bs
		t = 2
		goto a
	}
	bw = eR
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bw
	goto T
V:
	z = d + 8
	A = d + 16
	w = base.B2i32(F == 0)
	x = d + 12
	goto W
X:
	m.StepsLeft = b - 1
	eW = Fn1877(m, c, P)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		j = E
		k = P
		l = v
		n = bx
		o = F
		p = z
		q = A
		r = w
		s = x
		t = 3
		goto a
	}
	H = eW
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6118(m, P, A, w, x, z, H)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = E
		k = P
		l = v
		n = H
		o = F
		p = z
		q = A
		r = w
		s = x
		t = 4
		goto a
	}
	goto aa
ab:
	cz = E + 4
	aC = F + 1
	cA = base.B2i32(aC != O)
	if aC != O {
		E = cz
		cu = cA
		cv = H
		F = aC
		bp = z
		bq = A
		br = w
		bs = x
		goto L
	}
	by = cz
	bz = cA
	aD = aC
	goto ac
ad:
	af = 0
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	h = c
	cB = af
	cC = af
	bA = af
	bB = af
bb:
	fc = m.G1
	if fc == 2 {
		goto bc
	}
	aE = af
bd:
	fj = m.G1
	if fj == 0 {
		goto be
	}
	aF = cB
	aG = cC
bf:
	fk = m.G1
	if aG != 0 {
		goto bg
	}
	cE = 1
bh:
	if cE == 0 {
		I = aF
		goto c
	}
	fl = m.G1
	cF = 0
	if base.B2i32(fl == cF)|base.B2i32(aE == cF) != 0 {
		goto bi
	}
bj:
	fn = m.G1
	if fn == 0 {
		goto bk
	}
	aH = aF
	bC = aG
	aI = bA
	aJ = bB
bl:
	fp = m.G1
	if fp == 0 {
		goto bm
	}
	aK = aH
	aL = bC
bn:
	fq = m.G1
	if aL != 0 {
		goto bo
	}
	cI = 1
bp:
	if cI != 0 {
		goto bq
	}
	bD = aK
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	cM = bD
	cN = aL
bt:
	bE = cM
	bF = cN
bu:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aE == 2) != 0 {
		goto bv
	}
bw:
	fz = m.G1
	if fz == 0 {
		goto bx
	}
	cO = bE
by:
	I = cO
c:
	fB = m.G1
	cP = 3145728
	if base.B2i32(fB == 0)&base.B2i32(I&cP == cP) != 0 {
		goto bz
	}
j:
	fL = m.G1
	if fL == 1 {
		j = by
		k = bz
		l = v
		n = H
		o = aD
		p = z
		q = A
		r = w
		s = x
		t = 5
		goto a
	}
	goto ae
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = e7
	cB = fb
	cC = e8
	bA = fa
	bB = e9
	goto bb
e:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bI
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	goto j
bc:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aE = fi
	goto bd
be:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = cD
	aG = base.B2i32(cD&1074288640 == 0)
	goto bf
bg:
	cE = fk
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5805(m, h)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bG = aF
		bH = aG
		bI = bA
		bJ = bB
		bK = 0
		goto e
	}
	goto bj
bk:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if h == 0 {
		I = B
		goto c
	}
	if h&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aH = B
	bC = 1
	aI = base.B2i32(uint32(B&532676608) < 12582912)
	aJ = fo
	goto bl
bm:
	if aI != 0 {
		bE = aH
		bF = bC
		goto bu
	}
	cG = 127
	cH = int32(uint32(aH)>>22) & cG
	aK = cH
	aL = base.B2i32(cH != cG)
	goto bn
bo:
	cI = fq
	goto bp
bq:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aE == 1) != 0 {
		goto bA
	}
	cK = aK
bB:
	bD = cK
	goto br
bA:
	m.StepsLeft = b - 1
	fs = Fn1843(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	ft = m.G1
	if ft == cJ {
		bG = aK
		bH = aL
		bI = aI
		bJ = aJ
		bK = cJ
		goto e
	}
	cK = fs
	goto bB
bs:
	m.StepsLeft = b - 1
	fv = Fn1850(m, bD)
	a = m.M
	b = m.StepsLeft
	cL = fv + 12
	fw = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = cL
	cN = fw
	goto bt
bv:
	m.StepsLeft = b - 1
	Fn5795(m, h, aJ, 0, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bG = bE
		bH = bF
		bI = aI
		bJ = aJ
		bK = 2
		goto e
	}
	goto bw
bx:
	fA = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = fA
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = I & -3145729
	goto j
af:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = 127
	cR = int32(uint32(fN)>>22) & cQ
	aM = base.B2i32(cR != cQ)
	aN = cR
	goto ag
ah:
	cS = fO
	goto ai
aj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 6) != 0 {
		goto bC
	}
	cT = aN
bD:
	aO = cT
	goto ak
bC:
	m.StepsLeft = b - 1
	fQ = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = aM
		k = aN
		l = v
		n = H
		o = aD
		p = z
		q = A
		r = w
		s = x
		t = 6
		goto a
	}
	cT = fQ
	goto bD
al:
	cU = 0
	if aO < cU {
		bL = cU
		goto k
	}
	cV = aO & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[11]))
	if fT <= cV {
		bL = 0
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cV<<4)+uint32(_consts[12])))
	bL = fU
k:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fV&32 != 0 {
		goto bE
	}
	bM = v
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = fY
	J = bM
	Q = bM + cW
	aQ = fX
	K = bL
	aR = d + 16
	ai = cW
	goto am
bE:
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = fW
	goto bF
an:
	m.StepsLeft = b - 1
	f0 = Fn6119(m, J, Q, K, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = aP
		k = J
		l = Q
		n = aQ
		o = K
		p = aR
		q = ai
		r = w
		s = x
		t = 7
		goto a
	}
	aj = f0
	goto ao
ap:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = f4
	aT = f3
	aU = aj + J
	aV = d + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	f6 = Fn6120(m, c, aU, Q, K, aV, aT, aS)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = aj
		k = J
		l = Q
		n = aS
		o = K
		p = aT
		q = ai
		r = aU
		s = aV
		t = 8
		goto a
	}
	bN = f6
	goto as
av:
	c0 = c + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bS = c0
	S = c1 + L
	aW = c1
	goto aw
ax:
	aX = 0
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	aY = c
	N = L
	C = S
	bT = R
	c2 = aX
	c3 = aX
bH:
	gm = m.G1
	if gm == 2 {
		goto bI
	}
	bU = aX
bJ:
	gu = m.G1
	if gu == 0 {
		goto bK
	}
	U = c2
	c6 = aX
	ak = c3
bL:
	gw = m.G1
	if gw == 0 {
		goto bM
	}
bN:
	gx = m.G1
	c7 = 0
	if base.B2i32(gx == c7)|base.B2i32(bU == c7) != 0 {
		goto bO
	}
	bV = aY
bP:
	gA = m.G1
	if gA == 0 {
		goto bQ
	}
	c8 = U
bR:
	c9 = bV
	V = c8
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if gB != 0 {
		goto bT
	}
	aZ = ak + 12
bU:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bU == 1) != 0 {
		goto bV
	}
	a0 = aZ
bW:
	gF = m.G1
	if gF == 0 {
		goto bX
	}
	bW = V
bY:
	gI = m.G1
	if gI == 0 {
		al = bW
		goto f
	}
	db = bW
bZ:
	gJ = m.G1
	if gJ == 0 {
		goto b0
	}
	de = db
b1:
	al = de
f:
	gL = m.G1
	if gL != 0 {
		goto b2
	}
	df = al - N
b3:
	bX = df
l:
	gM = m.G1
	if gM == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gW = m.G1
	if gW == 1 {
		j = bS
		k = L
		l = S
		n = bO
		o = R
		p = bP
		q = aW
		r = bQ
		s = bR
		t = 9
		goto a
	}
	a3 = dj
	goto ay
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 24
	gf = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(T)))
	gh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aY = gg
	N = gh
	C = gi
	bT = gj
	c2 = gk
	c3 = gl
	goto bH
n:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = di
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ak
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 24
	dj = 0
	goto m
bI:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bU = gt
	goto bJ
bK:
	gv = m.G0
	c4 = gv - 16
	m.G0 = c4
	c5 = 0
	U = c5
	c6 = base.B2i32(N == c5)
	ak = c4
	goto bL
bM:
	if c6 != 0 {
		bX = U
		goto l
	}
	if uint32(C) <= uint32(N) {
		bX = U
		goto l
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	gy = Fn5876(m, aY)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		dg = aY
		dh = U
		di = 0
		goto n
	}
	bV = gy
	goto bP
bQ:
	if bV != 0 {
		db = U
		goto bZ
	}
	c8 = N
	goto bR
bT:
	aZ = c9
	goto bU
bV:
	m.StepsLeft = b - 1
	gD = Fn1886(m, V, C, aZ, bT)
	a = m.M
	b = m.StepsLeft
	da = 1
	gE = m.G1
	if gE == da {
		dg = aZ
		dh = V
		di = da
		goto n
	}
	a0 = gD
	goto bW
bX:
	if uint32(a0-9) < 5 {
		goto o
	}
	if a0 == 0 {
		goto o
	}
	if a0 != 32 {
		al = V
		goto f
	}
o:
	gG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	a1 = V + gG
	gH = base.B2i32(uint32(a1) < uint32(C))
	if uint32(a1) < uint32(C) {
		c9 = gH
		V = a1
		goto bS
	}
	bW = a1
	goto bY
b0:
	a2 = N
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dc != 0 {
		goto b6
	}
b7:
	dd = a2 + 1
	if dd != C {
		a2 = dd
		goto b5
	}
	de = C
	goto b1
b6:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[70]))))
	if gK == 0 {
		al = a2
		goto f
	}
	goto b7
b2:
	df = al
	goto b3
b4:
	m.G0 = ak + 16
	dj = bX
	goto m
az:
	bY = bO
	goto aA
aB:
	m.StepsLeft = b - 1
	gZ = Fn6122(m, c, bY, S, R)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		j = a3
		k = L
		l = S
		n = bY
		o = R
		p = bP
		q = aW
		r = bQ
		s = bR
		t = 10
		goto a
	}
	dk = gZ
	goto aC
aD:
	if am <= 0 {
		goto b8
	}
p:
	dn = dm - bZ
	if am <= 0 {
		a6 = dn
		goto q
	}
	a5 = dn - am
	if a5 == 0 {
		a6 = a5
		goto q
	}
	base.MemoryCopy(m, a4, am+a4, a5)
	a6 = a5
q:
	do = 12
	*(*int32)(unsafe.Add(a, uint32(c+do))) = a6
	b0 = *(*int32)(unsafe.Add(a, uint32(dl+do)))
	dp = a4 + a6
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(g2)
	if b0 < 2 {
		goto r
	}
	if b0 == 0 {
		goto r
	}
	base.MemoryFill(m, dp, int32(0), b0)
r:
	if O <= 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&3145728 == 1048576 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq & -3145729
s:
	dr = c
b9:
	m.G0 = d + 288
	m.StepsLeft = b
	return dr
b8:
	if bZ <= 0 {
		dr = 2
		goto b9
	}
	goto p
	goto p
}
func Fn6068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cu, cv, cw, cx, cy, E, cz, cA, cB, cC, cD, cE, c, k, bh int32
	var U, bi, o, cF, cG, cH, cI, cJ, cK, cL, d, cM, cN, bj, ai, p int32
	var cO, bk, cP, bl, aD, cQ, bm, aE, cR, cS, cT, cU, cV, F, cW, cX int32
	var cY, cZ, c0, c1, aj, ak, aF, al, aG, bn, c2, V, c3, c4, c5, c6 int32
	var c7, c8, c9, aH, da, bo, aI, db, dc, r, dd, de, bp, W, df, aJ int32
	var aK, bq, dg, aL, br, dh, bs, di, dj, bt, bu, bv, bw, dk, dl, dm int32
	var dn, do, dp, G, dq, dr, ds, bx, dt, X, du, dv, by, bz, bA, am int32
	var dw, aM, dx, dy, dz, dA, dB, H, dC, dD, dE, dF, dG, dH, an, ao int32
	var aN, ap, aO, bB, dI, Y, dJ, dK, dL, dM, dN, dO, dP, aP, dQ, bC int32
	var aQ, dR, dS, s, dT, dU, bD, Z, dV, aR, aS, bE, dW, aT, bF, dX int32
	var bG, dY, dZ, bH, bI, bJ, bK, d0, d1, d2, d3, d4, d5, I, d6, d7 int32
	var d8, bL, bM, d9, aa, ea, bN, bO, l, u, eb, ec, bP, bQ, bR, aU int32
	var ed, aV, ee, ef, eg, eh, ei, aq, ej, ek, el, em, ar, aW, aX, aY int32
	var en, eo, ep, eq, er, es, et, eu, bS, bT, bU, ev, ew, bV, ex, ey int32
	var ez, eA, eB, eC, eD, as, eE, eF, eG, bW, eH, at, eI, eJ, eK, J int32
	var eL, y, eM, eN, eO, eP, bX, eQ, eR, aZ, eS, bY, eT, a0, eU, eV int32
	var bZ, K, eW, eX, b0, eY, eZ, b1, b2, a1, e0, e1, z, e2, e3, e4 int32
	var b3, e5, b4, a2, e6, b5, L, au, ab, e7, e8, e9, ac, fa, fb, fc int32
	var N, v, O, fd, b6, fe, ff, ad, fg, b7, b8, P, q, b9, fh, ca int32
	var fi, a3, a4, fj, A, ae, fk, fl, fm, t, fn, fo, fp, fq, B, fr int32
	var fs, ft, C, fu, fv, fw, av, fx, fy, fz, a5, fA, n, aw, af, ag int32
	var D, fB, fC, ax, fD, fE, fF, w, fG, fH, fI, ay, ah, fJ, cb, fK int32
	var fL, x, fM, fN, fO, fP, fQ, fR, cc, fS, fT, a6, az, fU, fV, fW int32
	var fX, fY, fZ, f0, a7, f1, cd, f2, f3, a8, f4, f5, ce, f6, cf, cg int32
	var f7, f8, f9, ga, gb, gc, ch, gd, ge, gf, gg, gh, gi, gj, aA, Q int32
	var gk, ci, gl, gm, R, gn, gp, gq, gr, gs, gt, cj, gu, gv, a9, aB int32
	var gw, gx, gy, gz, gA, gB, gC, ba, gD, ck, gE, gF, bb, gG, gH, cl int32
	var gI, cm, cn, gJ, gK, gL, gM, gN, gO, co, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cp, bc, cq, cr, cs, ct, gX, bd, aC, be, bf, bg, gY, gZ int32
	var g0, e, f, g, h, i, j, g1, g2, g3, g4, g5, g6, S, g7, g8 int32
	var g9 int32
	_, _ = f5, gH
	T = 0
	cu = m.G1
	if cu == 2 {
		goto x
	}
	c = l0
	k = l1
	bh = T
	U = T
	bi = T
	o = T
y:
	cF = m.G1
	if cF == 2 {
		goto z
	}
	d = T
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	ai = bh
	p = bi
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aD = ai
E:
	cQ = m.G1
	bm = 0
	if base.B2i32(cQ == bm)|base.B2i32(d == bm) != 0 {
		goto F
	}
	X = aD
G:
	du = m.G1
	if du == 0 {
		goto H
	}
	am = X
f:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
	aa = am
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	bO = U
L:
	l = aa
	u = bO
g:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	aU = k
N:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	at = aU
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	L = at
	au = l
	ab = u
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	ac = au
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
V:
	fc = m.G1
	if fc == 0 {
		P = L
		q = ac
		b9 = ab
		goto W
	}
	N = L
	v = ac
	O = ab
b:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
	ad = N
Y:
	fg = m.G1
	if fg == 0 {
		goto Z
	}
	b8 = O
aa:
	P = ad
	q = v
	b9 = b8
W:
	fh = m.G1
	if fh == 0 {
		goto ab
	}
	A = b9
	ae = o
ac:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	t = P
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
ag:
	fp = m.G1
	if fp == 0 {
		goto ah
	}
	B = ae
ai:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
	C = A
ak:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
am:
	fw = m.G1
	if fw == 0 {
		goto an
	}
	av = c
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 10) != 0 {
		goto ap
	}
	a5 = av
aq:
	fA = m.G1
	if fA == 0 {
		bc = a5
		cq = t
		cr = q
		cs = C
		ct = B
		goto ar
	}
	n = a5
	aw = t
	af = q
	ag = C
	D = B
c:
	fB = m.G1
	if fB == 0 {
		goto as
	}
	ax = aw
at:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
	w = af
av:
	fG = m.G1
	if fG == 0 {
		goto aw
	}
	ay = ax
	ah = ag
ax:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
	x = ay
az:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 13) != 0 {
		goto aA
	}
aB:
	gh = m.G1
	if gh == 0 {
		goto aC
	}
	aA = ah
	Q = D
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 14) != 0 {
		goto aE
	}
	R = aA
aF:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 15) != 0 {
		goto aG
	}
aH:
	gT = m.G1
	if gT == 0 {
		goto aI
	}
aJ:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 16) != 0 {
		goto aK
	}
	cp = n
aL:
	bc = cp
	cq = x
	cr = w
	cs = R
	ct = Q
ar:
	gX = m.G1
	if gX == 0 {
		goto aM
	}
	bd = bc
	aC = cq
	be = cr
	bf = cs
	bg = ct
h:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 17) != 0 {
		goto aN
	}
aO:
	g0 = m.G1
	if g0 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cz
	k = cE
	bh = cA
	U = cB
	bi = cC
	o = cD
	goto y
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = j
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = i
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	m.StepsLeft = b
	return 0
z:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto A
B:
	cN = m.G0
	bj = cN - 32
	m.G0 = bj
	ai = base.B2i32(k == 0)
	p = bj
	goto C
D:
	if ai != 0 {
		am = ai
		goto f
	}
	bk = k & 3
	if bk != 0 {
		am = bk
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = base.B2i32(2 <= uint32(cP&31-5))
	if bl != 0 {
		aD = bl
		goto E
	}
	l = k
	u = U
	goto g
F:
	aE = 0
	cR = m.G1
	if cR == 2 {
		goto aQ
	}
	aj = k
	ak = 5
	aF = 16845228
	al = 3377
	aG = aE
	bn = aE
aR:
	c2 = m.G1
	if c2 != 0 {
		goto aS
	}
	V = 2
aT:
	c3 = m.G1
	if c3 == 2 {
		goto aU
	}
	aH = aE
aV:
	da = m.G1
	bo = 0
	if base.B2i32(da == bo)|base.B2i32(aH == bo) != 0 {
		goto aW
	}
	r = aG
aX:
	dd = m.G1
	if dd == 0 {
		goto aY
	}
	aL = ak
	br = V
aZ:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aH == 1) != 0 {
		goto a0
	}
a1:
	dj = m.G1
	if dj == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		e = c
		f = k
		g = aD
		h = U
		i = o
		j = 0
		goto a
	}
	X = bx
	goto G
j:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bw
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bu
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	bx = 0
	goto i
aQ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 24
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aj = cW
	ak = cX
	aF = cY
	al = cZ
	aG = c0
	bn = c1
	goto aR
aS:
	V = bn
	goto aT
aU:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aH = c9
	goto aV
aW:
	aI = 0
	m.StepsLeft = b - 1
	db = Fn7036(m, aj, al, aI, aI)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bt = ak
		bu = V
		bv = aG
		bw = aI
		goto j
	}
	r = db
	goto aX
aY:
	switch r - 2 {
	case 0, 8:
		bq = V
		goto a3
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = V
	aK = de & 31
l:
	if aK != ak {
		goto a4
	}
	bq = r
a3:
	bx = bq
	goto i
a4:
	m.StepsLeft = b - 1
	dg = Fn6220(m, al)
	a = m.M
	b = m.StepsLeft
	aL = dg
	br = aJ
	goto aZ
k:
	bp = 1
	W = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(W) <= 5)&(int32(base.Ui32(int32(43))>>(uint(W)%32))&bp) == 0 {
		aJ = W
		aK = r&bp | 20
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[71])))
	aJ = W
	aK = df
	goto l
a0:
	m.StepsLeft = b - 1
	Fn2316(m, aj, aF, aL, r)
	a = m.M
	b = m.StepsLeft
	bs = 1
	di = m.G1
	if di == bs {
		bt = aL
		bu = br
		bv = r
		bw = bs
		goto j
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dv = base.B2i32(X != 2)
	if X != 2 {
		l = X
		u = dv
		goto g
	}
	by = 2
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = base.B2i32(bz&31 == 6)
	if bz&31 == 6 {
		N = k
		v = by
		O = bA
		goto b
	}
	bd = c
	aC = k
	be = by
	bf = bA
	bg = o
	goto h
I:
	aM = 0
	dx = m.G1
	if dx == 2 {
		goto a5
	}
	an = k
	ao = 5
	aN = 16845228
	ap = 3377
	aO = aM
	bB = aM
a6:
	dI = m.G1
	if dI != 0 {
		goto a7
	}
	Y = 2
a8:
	dJ = m.G1
	if dJ == 2 {
		goto a9
	}
	aP = aM
ba:
	dQ = m.G1
	bC = 0
	if base.B2i32(dQ == bC)|base.B2i32(aP == bC) != 0 {
		goto bb
	}
	s = aO
bc:
	dT = m.G1
	if dT == 0 {
		goto bd
	}
	aT = ao
	bF = Y
be:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aP == 1) != 0 {
		goto bf
	}
bg:
	dZ = m.G1
	if dZ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = 1
	d9 = m.G1
	if d9 == bM {
		e = c
		f = k
		g = am
		h = U
		i = o
		j = bM
		goto a
	}
	aa = bL
	goto J
n:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bI
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bL = 0
	goto m
a5:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 24
	dB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(H)))
	dD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	an = dC
	ao = dD
	aN = dE
	ap = dF
	aO = dG
	bB = dH
	goto a6
a7:
	Y = bB
	goto a8
a9:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aP = dP
	goto ba
bb:
	aQ = 0
	m.StepsLeft = b - 1
	dR = Fn7036(m, an, ap, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bH = ao
		bI = Y
		bJ = aO
		bK = aQ
		goto n
	}
	s = dR
	goto bc
bd:
	switch s - 2 {
	case 0, 8:
		bE = Y
		goto bi
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = Y
	aS = dU & 31
p:
	if aS != ao {
		goto bj
	}
	bE = s
bi:
	bL = bE
	goto m
bj:
	m.StepsLeft = b - 1
	dW = Fn6220(m, ap)
	a = m.M
	b = m.StepsLeft
	aT = dW
	bF = aR
	goto be
o:
	bD = 1
	Z = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(Z) <= 5)&(int32(base.Ui32(int32(43))>>(uint(Z)%32))&bD) == 0 {
		aR = Z
		aS = s&bD | 20
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[71])))
	aR = Z
	aS = dV
	goto p
bf:
	m.StepsLeft = b - 1
	Fn2316(m, an, aN, aT, s)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dY = m.G1
	if dY == bG {
		bH = aT
		bI = bF
		bJ = s
		bK = bG
		goto n
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bN = base.B2i32(aa == 2)
	if aa == 2 {
		bd = c
		aC = k
		be = aa
		bf = bN
		bg = o
		goto h
	}
	bO = bN
	goto L
M:
	ec = base.B2i32(l == 0)
	if l == 0 {
		N = ec
		v = l
		O = u
		goto b
	}
	bP = l & 3
	if bP != 0 {
		N = bP
		v = l
		O = u
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = base.B2i32(bQ&31 != 6)
	if bQ&31 != 6 {
		N = bR
		v = l
		O = u
		goto b
	}
	aU = bR
	goto N
O:
	aV = 0
	ee = m.G1
	if ee == 2 {
		goto bk
	}
	ar = l
	aW = c
	aX = aV
	aY = aV
bl:
	en = m.G1
	eo = m.G1
	if eo == 2 {
		goto bm
	}
	bS = aV
bn:
	if base.B2i32(en == 0)|base.B2i32(bS == 0) != 0 {
		goto bo
	}
	bV = ar
bp:
	ex = m.G1
	if ex == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eH = m.G1
	if eH == 1 {
		e = c
		f = aU
		g = l
		h = u
		i = o
		j = 2
		goto a
	}
	at = bW
	goto P
bk:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	ek = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ej
	aW = ek
	aX = el
	aY = em
	goto bl
br:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bU
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bW = 0
	goto q
bm:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bS = eu
	goto bn
bo:
	bT = 1
	bU = 0
	m.StepsLeft = b - 1
	ev = Fn5231(m, ar, aW, aX, aY, bT, bU)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bT {
		goto br
	}
	bV = ev
	goto bp
bq:
	bW = bV
	goto q
Q:
	eJ = base.B2i32(at < 0)
	if at < 0 {
		n = c
		aw = eJ
		af = l
		ag = u
		D = o
		goto c
	}
	eK = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(eK-16)+12)) = J
	eL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = eL
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(y)))
	if eM != 0 {
		goto bt
	}
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP&2147418113 == 1717960705 {
		goto bv
	}
	bX = y + 28
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	eR = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(bX) < uint32(eQ+eR<<2) {
		y = bX
		goto bs
	}
d:
	b1 = J + 68
bw:
	b2 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if a1 == 0 {
		z = b2
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e0&126976 != 8192 {
		z = b2
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	z = e1
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if e2&32 != 0 {
		goto bx
	}
	b3 = z + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	b4 = b3
	a2 = b3 + e5<<2
by:
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	L = b5
	au = e6 - b5
	ab = a2
	goto R
s:
	b1 = K - 8
	goto bw
e:
	eW = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if eW == K {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = 5
	if eX&b0 != b0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+1)))
	if eZ&1 == 0 {
		goto s
	}
	goto d
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if bZ == 0 {
		goto d
	}
	K = bZ
	goto e
bz:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eS&2 != 0 {
		K = aZ
		goto e
	}
	bY = aZ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bY-4)))
	a0 = eT & -4
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if eU&2 == 0 {
		bY = a0
		goto bA
	}
	K = a0
	goto e
bt:
	eN = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eN != 0 {
		goto bz
	}
	goto bu
bx:
	e3 = *(*int32)(unsafe.Add(a, uint32(z+44)))
	e4 = *(*int32)(unsafe.Add(a, uint32(z+48)))
	b4 = e3
	a2 = e4
	goto by
S:
	m.StepsLeft = b - 1
	e8 = Fn5896(m, c, L, au)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		e = c
		f = L
		g = au
		h = ab
		i = o
		j = 3
		goto a
	}
	ac = e8
	goto T
U:
	m.StepsLeft = b - 1
	Fn5882(m, ac, c)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = L
		g = ac
		h = ab
		i = o
		j = 4
		goto a
	}
	goto V
X:
	b6 = 0
	m.StepsLeft = b - 1
	fe = Fn5932(m, c, v, b6, b6)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = c
		f = N
		g = v
		h = O
		i = o
		j = 5
		goto a
	}
	ad = fe
	goto Y
Z:
	b7 = base.B2i32(ad < 0)
	if ad < 0 {
		n = c
		aw = ad
		af = v
		ag = b7
		D = o
		goto c
	}
	b8 = b7
	goto aa
ab:
	ca = 12
	fi = *(*int32)(unsafe.Add(a, uint32(q+ca)))
	a3 = fi + P
	a4 = c + ca
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fj < a3 {
		n = c
		aw = P
		af = q
		ag = a3
		D = a4
		goto c
	}
	A = a3
	ae = a4
	goto ac
ad:
	m.StepsLeft = b - 1
	fl = Fn5896(m, c, 0, P)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = c
		f = P
		g = q
		h = A
		i = ae
		j = 6
		goto a
	}
	t = fl
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5882(m, t, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = t
		g = q
		h = A
		i = ae
		j = 7
		goto a
	}
	goto ag
ah:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = fq - A
	goto ai
aj:
	m.StepsLeft = b - 1
	fs = Fn5896(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = c
		f = t
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fs
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5882(m, C, c)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = c
		f = t
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	av = p + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	fy = Fn1341(m, 3, av)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = av
		f = t
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a5 = fy
	goto aq
as:
	fC = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = fC
	goto at
au:
	m.StepsLeft = b - 1
	fE = Fn5831(m, ax, n)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = n
		f = ax
		g = af
		h = ag
		i = D
		j = 11
		goto a
	}
	w = fE
	goto av
aw:
	fH = *(*int32)(unsafe.Add(a, _consts[72]))
	fI = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = fI
	ah = fH
	goto ax
ay:
	cb = 0
	m.StepsLeft = b - 1
	fK = Fn5801(m, ay, cb, cb, ah)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		e = n
		f = ay
		g = w
		h = ah
		i = D
		j = 12
		goto a
	}
	x = fK
	goto az
aA:
	fN = m.G1
	if fN == 2 {
		goto bB
	}
	a6 = x
	az = n
bC:
	fU = m.G1
	if fU == 2 {
		goto bD
	}
	a7 = 0
bE:
	f1 = m.G1
	cd = 0
	if base.B2i32(f1 == cd)|base.B2i32(a7 == cd) != 0 {
		goto bF
	}
	a8 = az
bG:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(a7 == 1) != 0 {
		goto bH
	}
t:
	gg = m.G1
	if gg == 1 {
		e = n
		f = x
		g = w
		h = ah
		i = D
		j = 13
		goto a
	}
	goto aB
bB:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cc)))
	fT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	a6 = fS
	az = fT
	goto bC
u:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = cg
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a6
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	goto t
bD:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	a7 = f0
	goto bE
bF:
	m.StepsLeft = b - 1
	f2 = Fn1843(m, az)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		cf = az
		cg = 0
		goto u
	}
	a8 = f2
	goto bG
bH:
	m.StepsLeft = b - 1
	f5 = Fn1872(m, a6, a8)
	a = m.M
	b = m.StepsLeft
	ce = 1
	f6 = m.G1
	if f6 == ce {
		cf = a8
		cg = ce
		goto u
	}
	goto t
aC:
	gi = *(*int32)(unsafe.Add(a, _consts[72]))
	gj = *(*int32)(unsafe.Add(a, _consts[13]))
	aA = gj
	Q = gi
	goto aD
aE:
	ci = 0
	m.StepsLeft = b - 1
	gl = Fn5801(m, aA, ci, ci, Q)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		e = n
		f = x
		g = w
		h = aA
		i = Q
		j = 14
		goto a
	}
	R = gl
	goto aF
aG:
	gp = m.G1
	if gp == 2 {
		goto bI
	}
	a9 = R
	aB = n
bJ:
	gw = m.G1
	if gw == 2 {
		goto bK
	}
	ba = 0
bL:
	gD = m.G1
	ck = 0
	if base.B2i32(gD == ck)|base.B2i32(ba == ck) != 0 {
		goto bM
	}
	bb = aB
bN:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ba == 1) != 0 {
		goto bO
	}
v:
	gS = m.G1
	if gS == 1 {
		e = n
		f = x
		g = w
		h = R
		i = Q
		j = 15
		goto a
	}
	goto aH
bI:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cj)))
	gv = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	a9 = gu
	aB = gv
	goto bJ
w:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cn
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a9
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	goto v
bK:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	ba = gC
	goto bL
bM:
	m.StepsLeft = b - 1
	gE = Fn1843(m, aB)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cm = aB
		cn = 0
		goto w
	}
	bb = gE
	goto bN
bO:
	m.StepsLeft = b - 1
	gH = Fn1872(m, a9, bb)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gI = m.G1
	if gI == cl {
		cm = bb
		cn = cl
		goto w
	}
	goto v
aI:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto aJ
aK:
	m.StepsLeft = b - 1
	gV = Fn1341(m, 3, p)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		e = n
		f = x
		g = w
		h = R
		i = Q
		j = 16
		goto a
	}
	cp = gV
	goto aL
aM:
	m.G0 = p + 32
	m.StepsLeft = b
	return bc
aN:
	m.StepsLeft = b - 1
	Fn2272(m, aC, 6)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		e = bd
		f = aC
		g = be
		h = bf
		i = bg
		j = 17
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cs, ct, cu, cv, cw, E, cx, cy, cz, cA, cB, cC, c, k, bh int32
	var S, bi, n, cD, cE, cF, cG, cH, cI, cJ, d, cK, cL, bj, ah, p int32
	var cM, bk, cN, bl, aF, cO, bm, aG, cP, cQ, cR, cS, cT, F, cU, cV int32
	var cW, cX, cY, cZ, ai, aj, aH, ak, aI, bn, c0, T, c1, c2, c3, c4 int32
	var c5, c6, c7, aJ, c8, bo, aK, c9, da, r, db, dc, bp, U, dd, aL int32
	var aM, bq, de, aN, br, df, bs, dg, dh, bt, bu, bv, bw, di, dj, dk int32
	var dl, dm, dn, G, do, dp, dq, bx, dr, V, ds, dt, by, bz, bA, al int32
	var du, aO, dv, dw, dx, dy, dz, H, dA, dB, dC, dD, dE, dF, am, an int32
	var aP, ao, aQ, bB, dG, W, dH, dI, dJ, dK, dL, dM, dN, aR, dO, bC int32
	var aS, dP, dQ, s, dR, dS, bD, X, dT, aT, aU, bE, dU, aV, bF, dV int32
	var bG, dW, dX, bH, bI, bJ, bK, dY, dZ, d0, d1, d2, d3, I, d4, d5 int32
	var d6, bL, bM, d7, Y, d8, bN, bO, l, w, d9, ea, bP, bQ, eb, ec int32
	var ap, ed, ee, ef, eg, eh, ei, aq, ej, ek, el, em, ar, aW, aX, aY int32
	var en, eo, ep, eq, er, es, et, eu, bR, bS, bT, ev, ew, bU, ex, ey int32
	var ez, eA, eB, eC, eD, as, eE, eF, eG, bV, eH, at, eI, eJ, eK, J int32
	var eL, y, eM, eN, eO, eP, bW, eQ, eR, aZ, eS, bX, eT, a0, eU, eV int32
	var bY, K, eW, eX, bZ, eY, eZ, b0, b1, a1, e0, e1, z, e2, e3, e4 int32
	var b2, e5, b3, a2, e6, b4, L, au, Z, e7, e8, e9, aa, fa, fb, fc int32
	var ab, x, N, fd, fe, av, ff, fg, fh, ac, fi, b5, b6, O, q, b7 int32
	var fj, b8, fk, a3, a4, fl, A, ad, fm, fn, fo, u, fp, fq, fr, fs int32
	var B, ft, fu, fv, C, fw, fx, fy, aw, fz, fA, fB, a5, fC, o, ax int32
	var ay, P, t, fD, fE, fF, ae, az, fG, b9, fH, fI, v, fJ, fK, fL int32
	var fM, fN, fO, ca, fP, fQ, a6, aA, fR, fS, fT, fU, fV, fW, fX, a7 int32
	var fY, cb, fZ, f0, a8, f1, f2, cc, f3, cd, ce, f4, f5, f6, f7, f8 int32
	var f9, cf, ga, gb, gc, gd, ge, gf, gg, aB, af, gh, cg, gi, gj, D int32
	var gk, gl, gm, gn, gp, gq, ch, gr, gs, a9, aC, gt, gu, gv, gw, gx int32
	var gy, gz, ba, gA, ci, gB, gC, bb, gD, gE, cj, gF, ck, cl, gG, gH int32
	var gI, gJ, gK, gL, cm, gM, gN, gO, gP, gQ, gR, ag, gS, gT, gU, aD int32
	var gV, gW, gX, gY, cn, bc, co, cp, cq, cr, gZ, bd, aE, be, bf, bg int32
	var g0, g1, g2, e, f, g, h, i, j, g3, g4, g5, g6, g7, g8, Q int32
	var g9, ha, hb int32
	_, _ = f2, gE
	R = 0
	cs = m.G1
	if cs == 2 {
		goto x
	}
	c = l0
	k = l1
	bh = R
	S = R
	bi = R
	n = R
y:
	cD = m.G1
	if cD == 2 {
		goto z
	}
	d = R
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ah = bh
	p = bi
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	aF = ah
E:
	cO = m.G1
	bm = 0
	if base.B2i32(cO == bm)|base.B2i32(d == bm) != 0 {
		goto F
	}
	V = aF
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	al = V
f:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
	Y = al
J:
	d8 = m.G1
	if d8 == 0 {
		goto K
	}
	bO = S
L:
	l = Y
	w = bO
g:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	ap = k
N:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	at = ap
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	L = at
	au = l
	Z = w
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	aa = au
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
V:
	fc = m.G1
	if fc == 0 {
		O = L
		q = aa
		b7 = Z
		goto W
	}
	ab = L
	x = aa
	N = Z
b:
	fd = m.G1
	if fd == 0 {
		goto X
	}
	av = ab
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 5) != 0 {
		goto Z
	}
	ac = av
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	b6 = N
ac:
	O = ac
	q = x
	b7 = b6
W:
	fj = m.G1
	if fj == 0 {
		goto ad
	}
	A = b7
	ad = n
ae:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	u = O
ag:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
ai:
	fr = m.G1
	if fr == 0 {
		goto aj
	}
	B = ad
ak:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	C = A
am:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
ao:
	fy = m.G1
	if fy == 0 {
		goto ap
	}
	aw = c
aq:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
	a5 = aw
as:
	fC = m.G1
	if fC == 0 {
		bc = a5
		co = u
		cp = q
		cq = C
		cr = B
		goto at
	}
	o = a5
	ax = u
	ay = q
	P = C
	t = B
c:
	fD = m.G1
	if fD == 0 {
		goto au
	}
	ae = ax
	az = ay
av:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(d == 11) != 0 {
		goto aw
	}
	v = az
ax:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
az:
	ge = m.G1
	if ge == 0 {
		goto aA
	}
	aB = ae
	af = P
aB:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
	D = aB
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 14) != 0 {
		goto aE
	}
aF:
	gQ = m.G1
	if gQ == 0 {
		goto aG
	}
	ag = af
aH:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 15) != 0 {
		goto aI
	}
	aD = o
aJ:
	gV = m.G1
	if gV == 0 {
		goto aK
	}
aL:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 16) != 0 {
		goto aM
	}
	cn = aD
aN:
	bc = cn
	co = D
	cp = v
	cq = ag
	cr = t
at:
	gZ = m.G1
	if gZ == 0 {
		goto aO
	}
	bd = bc
	aE = co
	be = cp
	bf = cq
	bg = cr
h:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 17) != 0 {
		goto aP
	}
aQ:
	g2 = m.G1
	if g2 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cx
	k = cC
	bh = cy
	S = cz
	bi = cA
	n = cB
	goto y
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = j
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 24
	m.StepsLeft = b
	return 0
z:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	d = cJ
	goto A
B:
	cL = m.G0
	bj = cL - 32
	m.G0 = bj
	ah = base.B2i32(k == 0)
	p = bj
	goto C
D:
	if ah != 0 {
		al = ah
		goto f
	}
	bk = k & 3
	if bk != 0 {
		al = bk
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = base.B2i32(2 <= uint32(cN&31-5))
	if bl != 0 {
		aF = bl
		goto E
	}
	l = k
	w = S
	goto g
F:
	aG = 0
	cP = m.G1
	if cP == 2 {
		goto aS
	}
	ai = k
	aj = 5
	aH = 16845228
	ak = 3377
	aI = aG
	bn = aG
aT:
	c0 = m.G1
	if c0 != 0 {
		goto aU
	}
	T = 2
aV:
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	aJ = aG
aX:
	c8 = m.G1
	bo = 0
	if base.B2i32(c8 == bo)|base.B2i32(aJ == bo) != 0 {
		goto aY
	}
	r = aI
aZ:
	db = m.G1
	if db == 0 {
		goto a0
	}
	aN = aj
	br = T
a1:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aJ == 1) != 0 {
		goto a2
	}
a3:
	dh = m.G1
	if dh == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G1
	if dr == 1 {
		e = c
		f = k
		g = aF
		h = S
		i = n
		j = 0
		goto a
	}
	V = bx
	goto G
j:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bw
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bu
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	bx = 0
	goto i
aS:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	cV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ai = cU
	aj = cV
	aH = cW
	ak = cX
	aI = cY
	bn = cZ
	goto aT
aU:
	T = bn
	goto aV
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aJ = c7
	goto aX
aY:
	aK = 0
	m.StepsLeft = b - 1
	c9 = Fn7036(m, ai, ak, aK, aK)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bt = aj
		bu = T
		bv = aI
		bw = aK
		goto j
	}
	r = c9
	goto aZ
a0:
	switch r - 2 {
	case 0, 8:
		bq = T
		goto a5
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = T
	aM = dc & 31
l:
	if aM != aj {
		goto a6
	}
	bq = r
a5:
	bx = bq
	goto i
a6:
	m.StepsLeft = b - 1
	de = Fn6220(m, ak)
	a = m.M
	b = m.StepsLeft
	aN = de
	br = aL
	goto a1
k:
	bp = 1
	U = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bp) == 0 {
		aL = U
		aM = r&bp | 20
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[71])))
	aL = U
	aM = dd
	goto l
a2:
	m.StepsLeft = b - 1
	Fn2316(m, ai, aH, aN, r)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dg = m.G1
	if dg == bs {
		bt = aN
		bu = br
		bv = r
		bw = bs
		goto j
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dt = base.B2i32(V != 2)
	if V != 2 {
		l = V
		w = dt
		goto g
	}
	by = 2
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = base.B2i32(bz&31 == 6)
	if bz&31 == 6 {
		ab = k
		x = by
		N = bA
		goto b
	}
	bd = c
	aE = k
	be = by
	bf = bA
	bg = n
	goto h
I:
	aO = 0
	dv = m.G1
	if dv == 2 {
		goto a7
	}
	am = k
	an = 5
	aP = 16845228
	ao = 3377
	aQ = aO
	bB = aO
a8:
	dG = m.G1
	if dG != 0 {
		goto a9
	}
	W = 2
ba:
	dH = m.G1
	if dH == 2 {
		goto bb
	}
	aR = aO
bc:
	dO = m.G1
	bC = 0
	if base.B2i32(dO == bC)|base.B2i32(aR == bC) != 0 {
		goto bd
	}
	s = aQ
be:
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	aV = an
	bF = W
bg:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aR == 1) != 0 {
		goto bh
	}
bi:
	dX = m.G1
	if dX == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = 1
	d7 = m.G1
	if d7 == bM {
		e = c
		f = k
		g = al
		h = S
		i = n
		j = bM
		goto a
	}
	Y = bL
	goto J
n:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bK
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bI
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	bL = 0
	goto m
a7:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	dB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(H)+20))
	am = dA
	an = dB
	aP = dC
	ao = dD
	aQ = dE
	bB = dF
	goto a8
a9:
	W = bB
	goto ba
bb:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aR = dN
	goto bc
bd:
	aS = 0
	m.StepsLeft = b - 1
	dP = Fn7036(m, am, ao, aS, aS)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bH = an
		bI = W
		bJ = aQ
		bK = aS
		goto n
	}
	s = dP
	goto be
bf:
	switch s - 2 {
	case 0, 8:
		bE = W
		goto bk
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = W
	aU = dS & 31
p:
	if aU != an {
		goto bl
	}
	bE = s
bk:
	bL = bE
	goto m
bl:
	m.StepsLeft = b - 1
	dU = Fn6220(m, ao)
	a = m.M
	b = m.StepsLeft
	aV = dU
	bF = aT
	goto bg
o:
	bD = 1
	X = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(X) <= 5)&(int32(base.Ui32(int32(43))>>(uint(X)%32))&bD) == 0 {
		aT = X
		aU = s&bD | 20
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[71])))
	aT = X
	aU = dT
	goto p
bh:
	m.StepsLeft = b - 1
	Fn2316(m, am, aP, aV, s)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dW = m.G1
	if dW == bG {
		bH = aV
		bI = bF
		bJ = s
		bK = bG
		goto n
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bN = base.B2i32(Y == 2)
	if Y == 2 {
		bd = c
		aE = k
		be = Y
		bf = bN
		bg = n
		goto h
	}
	bO = bN
	goto L
M:
	ea = base.B2i32(l == 0)
	if l == 0 {
		ab = ea
		x = l
		N = w
		goto b
	}
	bP = l & 3
	if bP != 0 {
		ab = bP
		x = l
		N = w
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	eb = base.B2i32(bQ&31 != 6)
	if bQ&31 != 6 {
		ab = eb
		x = l
		N = w
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = ec
	goto N
O:
	ee = m.G1
	if ee == 2 {
		goto bm
	}
	ar = l
	aW = c
	aX = ap
	aY = 1
bn:
	en = m.G1
	eo = m.G1
	if eo == 2 {
		goto bo
	}
	bR = 0
bp:
	if base.B2i32(en == 0)|base.B2i32(bR == 0) != 0 {
		goto bq
	}
	bU = ar
br:
	ex = m.G1
	if ex == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eH = m.G1
	if eH == 1 {
		e = c
		f = ap
		g = l
		h = w
		i = n
		j = 2
		goto a
	}
	at = bV
	goto P
bm:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	ek = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ej
	aW = ek
	aX = el
	aY = em
	goto bn
bt:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bT
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bV = 0
	goto q
bo:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bR = eu
	goto bp
bq:
	bS = 1
	bT = 0
	m.StepsLeft = b - 1
	ev = Fn5231(m, ar, aW, aX, aY, bS, bT)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bS {
		goto bt
	}
	bU = ev
	goto br
bs:
	bV = bU
	goto q
Q:
	eJ = base.B2i32(at < 0)
	if at < 0 {
		o = c
		ax = eJ
		ay = l
		P = w
		t = n
		goto c
	}
	eK = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(eK-16)+12)) = J
	eL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = eL
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(y)))
	if eM != 0 {
		goto bv
	}
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP&2147418113 == 1717960705 {
		goto bx
	}
	bW = y + 28
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	eR = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(bW) < uint32(eQ+eR<<2) {
		y = bW
		goto bu
	}
d:
	b0 = J + 68
by:
	b1 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if a1 == 0 {
		z = b1
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e0&126976 != 8192 {
		z = b1
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	z = e1
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if e2&32 != 0 {
		goto bz
	}
	b2 = z + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	b3 = b2
	a2 = b2 + e5<<2
bA:
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	L = b4
	au = e6 - b4
	Z = a2
	goto R
s:
	b0 = K - 8
	goto by
e:
	eW = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if eW == K {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	bZ = 5
	if eX&bZ != bZ {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+1)))
	if eZ&1 == 0 {
		goto s
	}
	goto d
bx:
	eV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if bY == 0 {
		goto d
	}
	K = bY
	goto e
bB:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eS&2 != 0 {
		K = aZ
		goto e
	}
	bX = aZ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bX-4)))
	a0 = eT & -4
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if eU&2 == 0 {
		bX = a0
		goto bC
	}
	K = a0
	goto e
bv:
	eN = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eN != 0 {
		goto bB
	}
	goto bw
bz:
	e3 = *(*int32)(unsafe.Add(a, uint32(z+44)))
	e4 = *(*int32)(unsafe.Add(a, uint32(z+48)))
	b3 = e3
	a2 = e4
	goto bA
S:
	m.StepsLeft = b - 1
	e8 = Fn5896(m, c, L, au)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		e = c
		f = L
		g = au
		h = Z
		i = n
		j = 3
		goto a
	}
	aa = e8
	goto T
U:
	m.StepsLeft = b - 1
	Fn5882(m, aa, c)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = L
		g = aa
		h = Z
		i = n
		j = 4
		goto a
	}
	goto V
X:
	fe = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = fe
	goto Y
Z:
	m.StepsLeft = b - 1
	fg = Fn6097(m, c, x, av)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		e = c
		f = av
		g = x
		h = N
		i = n
		j = 5
		goto a
	}
	ac = fg
	goto aa
ab:
	b5 = base.B2i32(ac < 0)
	if ac < 0 {
		o = c
		ax = ac
		ay = x
		P = b5
		t = n
		goto c
	}
	b6 = b5
	goto ac
ad:
	b8 = 12
	fk = *(*int32)(unsafe.Add(a, uint32(q+b8)))
	a3 = fk + O
	a4 = c + b8
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fl < a3 {
		o = c
		ax = O
		ay = q
		P = a3
		t = a4
		goto c
	}
	A = a3
	ad = a4
	goto ae
af:
	m.StepsLeft = b - 1
	fn = Fn5896(m, c, 0, O)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = O
		g = q
		h = A
		i = ad
		j = 6
		goto a
	}
	u = fn
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5882(m, u, c)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		e = c
		f = u
		g = q
		h = A
		i = ad
		j = 7
		goto a
	}
	goto ai
aj:
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = fs - A
	goto ak
al:
	m.StepsLeft = b - 1
	fu = Fn5896(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = c
		f = u
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fu
	goto am
an:
	m.StepsLeft = b - 1
	Fn5882(m, C, c)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		e = c
		f = u
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = u
	aw = p + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	fA = Fn1341(m, 3, aw)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = aw
		f = u
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a5 = fA
	goto as
au:
	fE = *(*int32)(unsafe.Add(a, _consts[72]))
	fF = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = fF
	az = fE
	goto av
aw:
	b9 = 0
	m.StepsLeft = b - 1
	fH = Fn5801(m, ae, b9, b9, az)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		e = o
		f = ae
		g = az
		h = P
		i = t
		j = 11
		goto a
	}
	v = fH
	goto ax
ay:
	fK = m.G1
	if fK == 2 {
		goto bD
	}
	a6 = v
	aA = o
bE:
	fR = m.G1
	if fR == 2 {
		goto bF
	}
	a7 = 0
bG:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(a7 == cb) != 0 {
		goto bH
	}
	a8 = aA
bI:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(a7 == 1) != 0 {
		goto bJ
	}
t:
	gd = m.G1
	if gd == 1 {
		e = o
		f = ae
		g = v
		h = P
		i = t
		j = 12
		goto a
	}
	goto az
bD:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(ca)))
	fQ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	a6 = fP
	aA = fQ
	goto bE
u:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ce
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = a6
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	goto t
bF:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	a7 = fX
	goto bG
bH:
	m.StepsLeft = b - 1
	fZ = Fn1843(m, aA)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		cd = aA
		ce = 0
		goto u
	}
	a8 = fZ
	goto bI
bJ:
	m.StepsLeft = b - 1
	f2 = Fn1872(m, a6, a8)
	a = m.M
	b = m.StepsLeft
	cc = 1
	f3 = m.G1
	if f3 == cc {
		cd = a8
		ce = cc
		goto u
	}
	goto t
aA:
	gf = *(*int32)(unsafe.Add(a, _consts[72]))
	gg = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = gg
	af = gf
	goto aB
aC:
	cg = 0
	m.StepsLeft = b - 1
	gi = Fn5801(m, aB, cg, cg, af)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = o
		f = aB
		g = v
		h = af
		i = t
		j = 13
		goto a
	}
	D = gi
	goto aD
aE:
	gl = m.G1
	if gl == 2 {
		goto bK
	}
	a9 = D
	aC = o
bL:
	gt = m.G1
	if gt == 2 {
		goto bM
	}
	ba = 0
bN:
	gA = m.G1
	ci = 0
	if base.B2i32(gA == ci)|base.B2i32(ba == ci) != 0 {
		goto bO
	}
	bb = aC
bP:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(ba == 1) != 0 {
		goto bQ
	}
v:
	gP = m.G1
	if gP == 1 {
		e = o
		f = D
		g = v
		h = af
		i = t
		j = 14
		goto a
	}
	goto aF
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(ch)))
	gs = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	a9 = gr
	aC = gs
	goto bL
w:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cl
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a9
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	goto v
bM:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	ba = gz
	goto bN
bO:
	m.StepsLeft = b - 1
	gB = Fn1843(m, aC)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		ck = aC
		cl = 0
		goto w
	}
	bb = gB
	goto bP
bQ:
	m.StepsLeft = b - 1
	gE = Fn1872(m, a9, bb)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gF = m.G1
	if gF == cj {
		ck = bb
		cl = cj
		goto w
	}
	goto v
aG:
	gR = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = gR
	goto aH
aI:
	m.StepsLeft = b - 1
	gT = Fn5831(m, ag, o)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		e = o
		f = D
		g = v
		h = ag
		i = t
		j = 15
		goto a
	}
	aD = gT
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	goto aL
aM:
	m.StepsLeft = b - 1
	gX = Fn1341(m, 3, p)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = aD
		f = D
		g = v
		h = ag
		i = t
		j = 16
		goto a
	}
	cn = gX
	goto aN
aO:
	m.G0 = p + 32
	m.StepsLeft = b
	return bc
aP:
	m.StepsLeft = b - 1
	Fn2272(m, aE, 6)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		e = bd
		f = aE
		g = be
		h = bf
		i = bg
		j = 17
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bP, bQ, bR, bS, bT, h, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, U, f, aV, aW, aw, V, ax, W, aX, X, Y, Z int32
	var aa, b7, b8, b9, ca, cb, cc, cd, g, ce, aY, cf, ay, ah, az, Q int32
	var cg, aZ, ab, a0, R, ai, aA, aj, ch, a1, ci, cj, ck, cl, cm, cn int32
	var co, ak, cp, cq, cr, cs, ct, cu, cv, cw, a2, a3, cx, cy, a4, cz int32
	var cA, cB, cC, cD, cE, a5, cF, cG, cH, cI, cJ, a6, cK, c, a7, cL int32
	var al, cM, a8, cN, cO, a9, D, ba, E, F, G, bb, bc, aB, am, bd int32
	var cP, cQ, cR, be, bf, bg, cS, aC, aD, i, cT, cU, cV, aE, cW, bh int32
	var bi, bj, H, bk, aF, J, cX, cY, bl, bm, cZ, ac, S, c0, bn, c1 int32
	var c2, c3, aG, an, I, c4, c5, c6, K, c7, c8, bo, c9, aH, ao, ap int32
	var da, db, dc, bp, aI, aJ, dd, bq, L, d, N, O, x, y, z, A int32
	var B, C, de, aq, df, dg, dh, di, dj, ad, dk, dl, dm, dn, do, aK int32
	var aL, ar, br, bs, dp, dq, dr, ds, dt, du, dv, bt, dw, dx, aM, bu int32
	var dy, dz, dA, aN, aO, dB, bv, dC, dD, bw, dE, dF, dG, dH, dI, dJ int32
	var dK, ae, dL, dM, dN, bx, dO, e, dP, by, dQ, dR, aP, T, as, dS int32
	var aQ, aR, dT, dU, aS, dV, P, dW, dX, dY, dZ, d0, af, d1, bz, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, at, ea, eb, ec, ed, ee, ef, eg, eh int32
	var bA, ei, ej, ek, el, em, en, eo, bB, ep, eq, er, es, et, bC, eu int32
	var bD, ag, ev, ew, ex, bE, bF, ey, ez, eA, eB, eC, eD, eE, eF, au int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, bG, eO, eP, eQ, eR, eS, eT, eU int32
	var bH, eV, eW, eX, eY, eZ, bI, e0, bJ, aT, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, av, e9, fa, fb, fc, fd, fe, ff, fg, bK, fh, fi, fj, fk int32
	var fl, fm, fn, bL, fo, fp, fq, fr, fs, bM, ft, bN, fu, fv, bO, aU int32
	var fw, fx, fy, fz, j, k, l, n, o, p, q, r, s, t, u, fA int32
	var fB, fC, fD, fE, fF, v, fG, fH, fI int32
	w = 0
	bP = m.G1
	if bP == 2 {
		goto k
	}
	U = l0
	f = l1
	aV = w
	aW = w
	aw = w
	V = w
	ax = w
	W = w
	aX = w
	X = w
	Y = w
	Z = w
	aa = w
l:
	b7 = m.G1
	if b7 == 2 {
		goto m
	}
	g = w
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	ah = aV
	az = aW
	Q = aX
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	R = ah
	ai = az
	aA = aw
	aj = ax
r:
	ch = m.G1
	a1 = 0
	if base.B2i32(ch == a1)|base.B2i32(g == a1) != 0 {
		goto s
	}
	c = ai
t:
	a7 = 1
	cL = m.G1
	if cL != 0 {
		goto u
	}
	al = Q<<(uint(a7)%32) | a7
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	D = V
	ba = W
	E = Y
	F = Z
	G = aa
z:
	bb = R
	bc = al
	aB = aj
	am = ba
	bd = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto B
	}
	aC = bb
	aD = bc
	i = bd
C:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	aE = aC
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	bi = aE
	bj = aD
	H = aB
G:
	bk = bi
	aF = bj
	J = am
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX == 0 {
		goto I
	}
	ac = bk
	S = aF
J:
	c0 = m.G1
	if ac != 0 {
		goto K
	}
	bn = 1
L:
	if bn != 0 {
		goto M
	}
	bp = ac
	aI = S
	aJ = J
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	L = bp
	d = c
	N = aI
	O = D
	x = H
	y = aJ
	z = i
	A = E
	B = F
	C = G
b:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	e = L
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	T = N
	as = O
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	aR = as
U:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
W:
	aS = aR
e:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	P = aS
Y:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
aa:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 8) != 0 {
		goto ab
	}
c:
	dZ = m.G1
	if dZ == 0 {
		goto ac
	}
	af = T
ad:
	d1 = m.G1
	if af != 0 {
		goto ae
	}
	bz = 1
af:
	if bz != 0 {
		goto ag
	}
	ag = af
ah:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto ai
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bE = ex & 1
aj:
	if bE != 0 {
		goto ak
	}
	bF = 1
al:
	if bF != 0 {
		goto am
	}
	aT = d
an:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 11) != 0 {
		goto ao
	}
	bN = aT
ap:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	aU = bN
ar:
	fw = m.G1
	if fw == 0 {
		goto as
	}
at:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 12) != 0 {
		goto au
	}
d:
	fz = m.G1
	if fz == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 52
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = bU
	f = b6
	aV = bV
	aW = bX
	aw = bW
	V = bY
	ax = bZ
	W = b0
	aX = b1
	X = b2
	Y = b3
	Z = b4
	aa = b5
	goto l
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = u
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = t
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 52
	m.StepsLeft = b
	return 0
m:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto n
o:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY&8192 != 0 {
		goto aw
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ay = cf
ax:
	ah = base.B2i32(ay < 11)
	az = f
	Q = ay
	goto p
aw:
	ay = int32(uint32(aY)>>15) & 127
	goto ax
q:
	if ah != 0 {
		L = ah
		d = az
		N = aw
		O = V
		x = ax
		y = W
		z = X
		A = Y
		B = Z
		C = aa
		goto b
	}
	aZ = Q * 5
	ab = 64
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = ab << 1
	if ab < aZ {
		ab = a0
		goto ay
	}
	R = ab
	ai = ab | 1
	aA = a0
	aj = aZ
	goto r
s:
	ci = m.G1
	if ci == 2 {
		goto az
	}
	ak = ai
aA:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(cp == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = ak
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		j = R
		k = ai
		l = aA
		n = V
		o = aj
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = 0
		goto a
	}
	c = a6
	goto t
az:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ak = co
	goto aA
aG:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a3
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + a5
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ak
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + a5
	a6 = 0
	goto f
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a2 = cw
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	cx = Fn1339(m, a3, ak)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aG
	}
	a4 = cx
	goto aE
aF:
	a6 = a4
	goto f
u:
	al = aA
	goto v
w:
	m.StepsLeft = b - 1
	Fn1351(m, c, R, al)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cN = m.G1
	if cN == a8 {
		j = R
		k = c
		l = al
		n = V
		o = aj
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = a8
		goto a
	}
	goto x
y:
	a9 = 12
	D = f + a9
	ba = 0
	E = R - 2
	F = c + a9
	G = f + 20
	goto z
B:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cQ&32 != 0 {
		goto aH
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	be = cR
aI:
	bf = am << 2
	bg = be + bf
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	aC = bg
	aD = bf
	i = cS
	goto C
aH:
	be = D
	goto aI
D:
	m.StepsLeft = b - 1
	cU = Fn6205(m, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = aC
		k = c
		l = aD
		n = D
		o = aB
		p = am
		q = i
		r = E
		s = F
		t = G
		u = 2
		goto a
	}
	aE = cU
	goto E
F:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bh
	bj = int32(uint32(aE) >> 3)
	H = bh & 8192
	goto G
I:
	if H != 0 {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bl = cY
aK:
	bm = aF & E
	cZ = *(*int32)(unsafe.Add(a, uint32(bl+bm<<2)))
	ac = cZ & -3
	S = bm
	goto J
aJ:
	bl = F
	goto aK
K:
	bn = c0
	goto L
M:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 3) != 0 {
		goto aL
	}
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	an = ac
	I = S
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 4) != 0 {
		goto aP
	}
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	ao = an
	ap = J
aS:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 5) != 0 {
		goto aT
	}
aU:
	dc = m.G1
	if dc == 0 {
		L = ao
		d = c
		N = I
		O = D
		x = H
		y = ap
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	bp = ao
	aI = I
	aJ = ap
	goto N
aL:
	m.StepsLeft = b - 1
	Fn1351(m, c, S, i)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = ac
		k = c
		l = S
		n = D
		o = H
		p = J
		q = i
		r = E
		s = F
		t = G
		u = 3
		goto a
	}
	goto aM
aN:
	aG = 1
	an = S | aG
	I = J<<(uint(aG)%32) | aG
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1351(m, c, an, I)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = an
		k = c
		l = I
		n = D
		o = H
		p = J
		q = i
		r = E
		s = F
		t = G
		u = 4
		goto a
	}
	goto aQ
aR:
	K = J + 1
	c7 = base.B2i32(K != Q)
	if K != Q {
		bb = c7
		bc = I
		aB = H
		am = K
		bd = i
		goto A
	}
	c8 = base.B2i32(c == 0)
	if c == 0 {
		L = c8
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	bo = c & 3
	if bo != 0 {
		L = bo
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aH = c9 & 8
	if aH != 0 {
		L = aH
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	ao = aH
	ap = K
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = ao
		k = c
		l = I
		n = D
		o = H
		p = ap
		q = i
		r = E
		s = F
		t = G
		u = 5
		goto a
	}
	goto aU
O:
	bq = aI * 5
	bk = bq
	aF = bq + 2
	J = aJ
	goto H
P:
	aq = 0
	df = m.G1
	if df == 2 {
		goto aV
	}
	aK = aq
	aL = 12
	ar = 18004628
	br = aq
	bs = aq
aW:
	dp = m.G1
	if dp == 2 {
		goto aX
	}
	bt = aq
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	aN = br
	aO = bs
a0:
	dB = m.G1
	bv = 0
	if base.B2i32(dB == bv)|base.B2i32(bt == bv) != 0 {
		goto a1
	}
	bw = ar
a2:
	dE = m.G1
	if dE == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dO = m.G1
	if dO == 1 {
		j = L
		k = d
		l = N
		n = O
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 6
		goto a
	}
	e = bx
	goto Q
aV:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aK = dk
	aL = dl
	ar = dm
	br = do
	bs = dn
	goto aW
a4:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aN
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	bx = 0
	goto g
aX:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bt = dv
	goto aY
aZ:
	dx = m.G0
	aM = dx - 16
	m.G0 = aM
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bu
	dy = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+328)))
	aN = dA
	aO = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	dC = Fn2750(m, aN, aK, aL, ar)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a4
	}
	bw = dC
	goto a2
a3:
	m.G0 = aO + 16
	bx = bw
	goto g
R:
	by = e + 20
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if dQ&1 == 0 {
		goto a5
	}
	aP = by
a6:
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	T = aP
	as = base.B2i32(f == 0)
	goto S
a5:
	dR = *(*int32)(unsafe.Add(a, uint32(by)))
	aP = dR
	goto a6
T:
	if as != 0 {
		aS = as
		goto e
	}
	aQ = f & 3
	if aQ != 0 {
		aS = aQ
		goto e
	}
	aR = aQ
	goto U
V:
	m.StepsLeft = b - 1
	Fn2743(m, e, f)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = e
		k = d
		l = T
		n = aR
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 7
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = d
	P = base.B2i32(d == 0)
	goto Y
Z:
	if P != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2743(m, e, d)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = e
		k = d
		l = T
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 8
		goto a
	}
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	af = d0 & 1
	goto ad
ae:
	bz = d1
	goto af
ag:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 9) != 0 {
		goto a7
	}
	bD = af
a8:
	ag = bD
	goto ah
a7:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	at = f
ba:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto bb
	}
	bA = 0
bc:
	if base.B2i32(ea == 0)|base.B2i32(bA == 0) != 0 {
		goto bd
	}
be:
	ej = m.G1
	if ej == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eu = m.G1
	if eu == 1 {
		j = e
		k = d
		l = af
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 9
		goto a
	}
	bD = bC
	goto a8
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	at = d9
	goto ba
bg:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bB
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = at
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bB
	bC = 0
	goto h
bb:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bA = eh
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4905(m, at)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bg
	}
	goto be
bf:
	bC = at
	goto h
ai:
	bE = ag
	goto aj
ak:
	bF = ev
	goto al
am:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
	bJ = d
bi:
	aT = bJ
	goto an
bh:
	ez = m.G1
	if ez == 2 {
		goto bj
	}
	au = d
bk:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto bl
	}
	bG = 0
bm:
	if base.B2i32(eG == 0)|base.B2i32(bG == 0) != 0 {
		goto bn
	}
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		j = e
		k = d
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 10
		goto a
	}
	bJ = bI
	goto bi
bj:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	au = eF
	goto bk
bq:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bH
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = au
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bH
	bI = 0
	goto i
bl:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bG = eN
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4905(m, au)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bq
	}
	goto bo
bp:
	bI = au
	goto i
ao:
	e2 = m.G1
	if e2 == 2 {
		goto br
	}
	av = e
bs:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto bt
	}
	bK = 0
bu:
	if base.B2i32(e9 == 0)|base.B2i32(bK == 0) != 0 {
		goto bv
	}
bw:
	fi = m.G1
	if fi == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ft = m.G1
	if ft == 1 {
		j = e
		k = aT
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 11
		goto a
	}
	bN = bM
	goto ap
br:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	av = e8
	goto bs
by:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bL
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = av
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + bL
	bM = 0
	goto j
bt:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bK = fg
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4905(m, av)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto by
	}
	goto bw
bx:
	bM = av
	goto j
aq:
	fv = *(*int32)(unsafe.Add(a, uint32(U)))
	if fv&65536 != 0 {
		goto bz
	}
	bO = 96
bA:
	*(*int32)(unsafe.Add(a, uint32(bO+U))) = e
	aU = base.B2i32(e == 0)
	goto ar
bz:
	bO = 104
	goto bA
as:
	if aU != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn2743(m, U, e)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = e
		k = aU
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 12
		goto a
	}
	goto d
av:
	m.StepsLeft = b
	return f
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c7, c8, c9, da, db, f, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, u, q, d, c, aO, aP, aQ, aR, aS, aT, aU int32
	var by, bz, aV, dq, dr, ds, dt, du, dv, dw, e, dx, dy, bA, al, v int32
	var dz, dA, dB, bB, aW, bC, dC, dD, L, am, dE, aX, dF, bD, aY, dG int32
	var dH, dI, dJ, dK, bE, dL, dM, H, bF, dN, dO, dP, dQ, dR, dS, dT int32
	var aZ, dU, bG, an, bH, dV, ao, dW, bI, dX, dY, a0, dZ, N, bJ, d0 int32
	var d1, a1, d2, d3, bK, d4, bL, d5, bM, bN, bO, d6, d7, d8, d9, ea int32
	var eb, bP, ec, ed, ee, a2, ef, bQ, r, t, eg, eh, ei, O, ej, P int32
	var a3, bR, ap, Q, aq, ek, el, bS, em, w, bT, en, R, eo, ep, eq int32
	var er, bU, a4, es, a5, S, T, x, et, ar, eu, U, ev, ew, ex, a6 int32
	var ey, bV, bW, ez, bX, a7, a8, as, p, eA, eB, V, at, eC, eD, eE int32
	var y, eF, W, eG, bY, bZ, eH, eI, a9, eJ, ba, eK, eL, eM, eN, eO int32
	var b0, eP, eQ, au, b1, eR, eS, eT, eU, eV, eW, eX, b2, eY, b3, z int32
	var b4, eZ, e0, e1, b5, e2, e3, bb, e4, b6, e5, e6, e7, e8, e9, fa int32
	var fb, b7, fc, fd, fe, b8, ff, av, fg, b9, fh, fi, fj, fk, fl, ca int32
	var fm, fn, A, cb, fo, fp, fq, fr, fs, ft, fu, cc, fv, fw, bc, fx int32
	var fy, bd, fz, cd, ce, fA, fB, cf, cg, fC, fD, fE, fF, fG, fH, fI int32
	var ch, fJ, fK, fL, ci, fM, be, fN, s, cj, fO, fP, X, aw, fQ, fR int32
	var fS, B, fT, fU, ck, cl, cm, fV, fW, bf, fX, bg, fY, fZ, f0, f1 int32
	var f2, cn, f3, f4, ax, co, f5, f6, f7, f8, f9, ga, gb, cp, gc, cq int32
	var C, cr, gd, ge, gf, cs, gg, gh, bh, gi, ct, gj, gk, gl, gm, gn int32
	var gp, gq, cu, gr, gs, gt, cv, gu, ay, gv, cw, gw, gx, gy, gz, gA int32
	var cx, gB, gC, D, cy, gD, gE, gF, gG, gH, gI, gJ, cz, gK, gL, bi int32
	var gM, gN, bj, gO, cA, cB, gP, gQ, cC, cD, gR, gS, gT, gU, gV, gW int32
	var gX, cE, gY, gZ, g0, cF, g1, bk, g2, E, cG, g3, I, g4, g5, g6 int32
	var az, g7, g8, g9, ha, hb, bl, hc, hd, he, Y, cH, cI, hf, hg, hh int32
	var hi, hj, hk, hl, Z, hm, hn, cJ, cK, F, cL, aa, ho, hp, hq, cM int32
	var hr, hs, bm, ht, aA, hu, ab, hv, hw, cN, hx, aB, hy, cO, hz, aC int32
	var hA, hB, hC, bn, hD, bo, hE, hF, hG, aD, aE, aF, hH, hI, hJ, hK int32
	var hL, hM, bp, hN, hO, hP, cP, hQ, cQ, aG, hR, hS, cR, hT, hU, aH int32
	var hV, hW, hX, hY, hZ, bq, h0, h1, h2, ac, cS, cT, h3, h4, h5, h6 int32
	var h7, h8, h9, ad, ia, ib, cU, cV, G, cW, ae, ic, id, ie, cX, ig int32
	var ih, br, ii, aI, ij, af, ik, il, cY, im, aJ, in, cZ, io, aK, ip int32
	var iq, ir, bs, is, bt, it, iu, iv, aL, aM, aN, iw, ix, iy, iz, iA int32
	var iB, bu, iC, iD, iE, c0, iF, c1, bv, iG, iH, J, ag, ah, ai, aj int32
	var ak, iI, iJ, iK, bw, c2, c3, c4, c5, c6, iL, bx, iM, iN, iO, g int32
	var h, i, j, k, l, n, iP, iQ, iR, iS, iT, iU, o, iV, iW, iX int32
	K = 0
	c7 = m.G1
	if c7 == 2 {
		goto u
	}
	u = l0
	q = l1
	d = l2
	c = l3
	aO = l4
	aP = l5
	aQ = l6
	aR = l7
	aS = l8
	aT = l9
	aU = K
	by = K
	bz = K
	aV = K
v:
	dq = m.G1
	if dq == 2 {
		goto w
	}
	e = K
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	al = by
	v = bz
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	L = aU
	am = al
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	aX = u
D:
	dF = m.G1
	bD = 0
	if base.B2i32(dF == bD)|base.B2i32(e == bD) != 0 {
		goto E
	}
	bQ = am
F:
	r = aX
	t = bQ
G:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	O = L
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	ap = q
	Q = O
	aq = t
K:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	w = r
M:
	bT = 1
	en = m.G1
	if en != 0 {
		goto N
	}
	R = base.B2i32(w&bT == 0)
O:
	eo = m.G1
	if R|eo == 0 {
		a4 = w >> (uint(bT) % 32)
		goto P
	}
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	bU = aq
R:
	a4 = bU
P:
	es = m.G1
	if es == 0 {
		goto S
	}
	a5 = w
	S = R
	T = Q
	x = a4
f:
	et = m.G1
	if et != 0 {
		goto T
	}
	ar = base.B2i32(x == 2)
U:
	eu = m.G1
	if eu == 0 {
		goto V
	}
	U = ar
W:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	a6 = x
Y:
	ey = m.G1
	if ey == 0 {
		a7 = U
		a8 = S
		as = T
		p = a6
		goto g
	}
	bV = U
	bW = a6
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	bX = bW
ab:
	a7 = bV
	a8 = S
	as = T
	p = bX
g:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	V = a7
	at = a8
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
	y = at
af:
	eF = m.G1
	if eF != 0 {
		goto ag
	}
	W = base.B2i32(y < 0)
ah:
	eG = m.G1
	if W|eG == 0 {
		goto ai
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 5) != 0 {
		goto aj
	}
	av = y
ak:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 6) != 0 {
		goto al
	}
	be = av
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
ao:
	s = V
	cj = be
ap:
	fO = m.G1
	if fO == 0 {
		goto aq
	}
	X = cj
	aw = W
ar:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	B = aw
at:
	fT = m.G1
	fU = m.G1
	if fU != 0 {
		goto au
	}
	ck = base.B2i32(B < 0)
av:
	if fT|ck == 0 {
		goto aw
	}
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	ay = B
ay:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
	bk = ay
aA:
	g2 = m.G1
	if g2 == 0 {
		goto aB
	}
aC:
	E = X
	cG = bk
aD:
	g3 = m.G1
	if g3 != 0 {
		goto aE
	}
	I = base.B2i32(s == 0)
aF:
	g4 = m.G1
	if I|g4 == 0 {
		goto aG
	}
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
	cQ = d
aI:
	aG = cQ
aJ:
	hR = m.G1
	hS = m.G1
	if hS != 0 {
		goto aK
	}
	cR = base.B2i32(E == 0)
aL:
	if hR|cR == 0 {
		goto aM
	}
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	c1 = c
aO:
	bv = c1
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	J = s
	ag = E
	ah = aG
	ai = bv
	aj = I
	ak = p
d:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 12) != 0 {
		goto aR
	}
aS:
	iK = m.G1
	if iK == 0 {
		goto aT
	}
	bw = J
	c2 = ag
	c3 = ah
	c4 = ai
	c5 = aj
	c6 = ak
aU:
	iL = m.G1
	if iL != 0 {
		goto aV
	}
	bx = bw + 1
aW:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 13) != 0 {
		goto aX
	}
aY:
	iO = m.G1
	if iO == 0 {
		goto aZ
	}
	m.StepsLeft = b
	return
u:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 56
	db = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	de = *(*int32)(unsafe.Add(a, uint32(f)+12))
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	di = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+48))
	do = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = dc
	q = dp
	d = dd
	c = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	aS = dj
	aT = dk
	aU = dl
	by = dm
	bz = dn
	aV = do
	goto v
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = n
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aV
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 56
	m.StepsLeft = b
	return
w:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	e = dw
	goto x
y:
	dy = m.G0
	bA = dy - 16
	m.G0 = bA
	al = base.B2i32(u <= 0)
	v = bA
	goto z
A:
	if al != 0 {
		J = u
		ag = q
		ah = d
		ai = c
		aj = aU
		ak = al
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(u<<2+q-4)))
	dB = m.G0
	bB = 16
	aW = dB - bB
	m.G0 = aW
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bC
	dC = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dD = Fn6861(m, dC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + bB
	L = dD
	am = dA
	goto B
C:
	if L == 0 {
		r = u
		t = 2
		goto G
	}
	aX = u - 1
	goto D
E:
	aY = 0
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	H = am
	bF = aY
a1:
	dN = m.G1
	if dN == 2 {
		goto a2
	}
	aZ = aY
a3:
	dU = m.G1
	if dU == 0 {
		goto a4
	}
	an = bF
	bH = aY
a5:
	dV = m.G1
	if dV == 0 {
		goto a6
	}
	ao = an
a7:
	dW = m.G1
	bI = 0
	if base.B2i32(dW == bI)|base.B2i32(aZ == bI) != 0 {
		goto a8
	}
	a0 = H
a9:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
	N = a0
	bJ = ao
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	a1 = bJ
bd:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aZ == 1) != 0 {
		goto be
	}
	bL = N
bf:
	d5 = m.G1
	if d5 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ef = m.G1
	if ef == 1 {
		g = aX
		h = q
		i = d
		j = c
		k = L
		l = am
		n = 0
		goto a
	}
	bQ = a2
	goto F
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bE)))
	dM = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	H = dL
	bF = dM
	goto a1
h:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bO
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bN
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	a2 = 0
	goto e
a2:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aZ = dT
	goto a3
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	an = bG
	bH = bG & 32768
	goto a5
a6:
	if bH != 0 {
		N = H
		bJ = an
		goto bb
	}
	ao = int32(uint32(an)>>16) & 15
	goto a7
a8:
	m.StepsLeft = b - 1
	dX = Fn3019(m, H, ao)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bM = H
		bN = ao
		bO = 0
		goto h
	}
	a0 = dX
	goto a9
ba:
	a2 = a0
	goto e
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a1 = d1
	goto bd
be:
	m.StepsLeft = b - 1
	d3 = Fn3019(m, N, a1)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d4 = m.G1
	if d4 == bK {
		bM = N
		bN = a1
		bO = bK
		goto h
	}
	bL = d3
	goto bf
bg:
	a2 = bL
	goto e
H:
	if uint32(r) < 2 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = L
		ak = t
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	O = base.B2i32(r == 2)
	goto I
J:
	if O != 0 {
		a5 = r
		S = q
		T = O
		x = t
		goto f
	}
	if r != 3 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = O
		ak = t
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+8)))
	a3 = base.B2i32(P == 2)
	if P == 2 {
		a5 = r
		S = P
		T = a3
		x = t
		goto f
	}
	bR = base.B2i32(t != 2)
	if t != 2 {
		bw = r
		c2 = P
		c3 = d
		c4 = c
		c5 = a3
		c6 = bR
		goto aU
	}
	ap = P
	Q = a3
	aq = bR
	goto K
L:
	m.StepsLeft = b - 1
	el = Fn4372(m, ap)
	a = m.M
	b = m.StepsLeft
	bS = 1
	em = m.G1
	if em == bS {
		g = r
		h = ap
		i = d
		j = c
		k = Q
		l = aq
		n = bS
		goto a
	}
	w = el
	goto M
N:
	R = ap
	goto O
Q:
	m.StepsLeft = b - 1
	eq = Fn4175(m, w)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = w
		h = R
		i = d
		j = c
		k = Q
		l = aq
		n = 2
		goto a
	}
	bU = eq
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	a7 = w
	a8 = R
	as = Q
	p = a4
	goto g
T:
	ar = a5
	goto U
V:
	if ar != 0 {
		bV = ar
		bW = x
		goto Z
	}
	U = v + 12
	goto W
X:
	m.StepsLeft = b - 1
	ew = Fn6632(m, x, U, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = U
		h = S
		i = d
		j = c
		k = T
		l = x
		n = 3
		goto a
	}
	a6 = ew
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	bX = 0
	goto ab
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	V = 0
	at = eB
	goto ad
ae:
	m.StepsLeft = b - 1
	eD = Fn1841(m, at)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = V
		h = at
		i = d
		j = c
		k = as
		l = p
		n = 4
		goto a
	}
	y = eD
	goto af
ag:
	W = as
	goto ah
ai:
	bY = 0
	if y < bY {
		a9 = bY
		goto i
	}
	bZ = y & 16777215
	eH = *(*int32)(unsafe.Add(a, _consts[11]))
	if eH <= bZ {
		a9 = 0
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bZ<<4)+uint32(_consts[12])))
	a9 = eI
i:
	s = a9
	cj = y
	goto ap
aj:
	ba = 0
	eK = m.G1
	if eK == 2 {
		goto bh
	}
	au = d
	b1 = ba
bi:
	eR = m.G1
	if eR == 2 {
		goto bj
	}
	b2 = ba
bk:
	eY = m.G1
	if eY == 0 {
		goto bl
	}
	z = b1
	b4 = ba
bm:
	eZ = m.G1
	if eZ == 0 {
		goto bn
	}
bo:
	e1 = m.G1
	b5 = 0
	if base.B2i32(e1 == b5)|base.B2i32(b2 == b5) != 0 {
		goto bp
	}
	bb = z
bq:
	e4 = m.G1
	if e4 == 0 {
		goto br
	}
bs:
	b6 = bb
bt:
	e5 = m.G1
	if e5 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ff = m.G1
	if ff == 1 {
		g = V
		h = y
		i = d
		j = c
		k = W
		l = p
		n = 5
		goto a
	}
	av = b8
	goto ak
bh:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(b0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	au = eP
	b1 = eQ
	goto bi
bv:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = au
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = z
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	b8 = 0
	goto j
bj:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	b2 = eX
	goto bk
bl:
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	z = b3
	b4 = base.B2i32(b3 == 0)
	goto bm
bn:
	if b4 != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if e0&31 == 5 {
		b6 = z
		goto bt
	}
k:
	goto bo
bp:
	m.StepsLeft = b - 1
	e2 = Fn4368(m, z, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bv
	}
	bb = e2
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(au))) = bb
	goto bs
bu:
	b8 = b6
	goto j
al:
	b9 = 0
	fh = m.G1
	if fh == 2 {
		goto bw
	}
	A = av
	cb = b9
bx:
	fo = m.G1
	if fo == 2 {
		goto by
	}
	cc = b9
bz:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
	bc = cb
bB:
	fx = m.G1
	if fx == 0 {
		goto bC
	}
	bd = bc
bD:
	fz = m.G1
	cd = 0
	if base.B2i32(fz == cd)|base.B2i32(cc == cd) != 0 {
		goto bE
	}
	cf = A
bF:
	cg = cf
bG:
	fC = m.G1
	if fC == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fM = m.G1
	if fM == 1 {
		g = V
		h = av
		i = d
		j = c
		k = W
		l = p
		n = 6
		goto a
	}
	be = ci
	goto am
bw:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 8
	fl = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(ca)))
	fn = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	A = fm
	cb = fn
	goto bx
bI:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = A
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = bd
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	ci = 0
	goto l
by:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cc = fu
	goto bz
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = base.B2i32(fw&18432 == 2048)
	goto bB
bC:
	if bc != 0 {
		cg = A
		goto bG
	}
	m.StepsLeft = b - 1
	fy = Fn4331(m, A)
	a = m.M
	b = m.StepsLeft
	bd = fy
	goto bD
bE:
	ce = 1
	m.StepsLeft = b - 1
	fA = Fn5806(m, bd, A, ce)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == ce {
		goto bI
	}
	cf = fA
	goto bF
bH:
	ci = cg
	goto l
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	goto ao
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 0
	aw = fP
	goto ar
as:
	m.StepsLeft = b - 1
	fR = Fn1841(m, aw)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		g = s
		h = X
		i = d
		j = c
		k = aw
		l = p
		n = 7
		goto a
	}
	B = fR
	goto at
au:
	ck = aV
	goto av
aw:
	cl = 0
	if B < cl {
		bf = cl
		goto m
	}
	cm = B & 16777215
	fV = *(*int32)(unsafe.Add(a, _consts[11]))
	if fV <= cm {
		bf = 0
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cm<<4)+uint32(_consts[12])))
	bf = fW
m:
	E = bf
	cG = B
	goto aD
ax:
	bg = 0
	fY = m.G1
	if fY == 2 {
		goto bJ
	}
	ax = c
	co = bg
bK:
	f5 = m.G1
	if f5 == 2 {
		goto bL
	}
	cp = bg
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
	C = co
	cr = bg
bO:
	gd = m.G1
	if gd == 0 {
		goto bP
	}
bQ:
	gf = m.G1
	cs = 0
	if base.B2i32(gf == cs)|base.B2i32(cp == cs) != 0 {
		goto bR
	}
	bh = C
bS:
	gi = m.G1
	if gi == 0 {
		goto bT
	}
bU:
	ct = bh
bV:
	gj = m.G1
	if gj == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gu = m.G1
	if gu == 1 {
		g = s
		h = X
		i = d
		j = c
		k = B
		l = p
		n = 8
		goto a
	}
	ay = cv
	goto ay
bJ:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 8
	f2 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ax = f3
	co = f4
	goto bK
bX:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = C
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	cv = 0
	goto n
bL:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cp = gb
	goto bM
bN:
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = cq
	cr = base.B2i32(cq == 0)
	goto bO
bP:
	if cr != 0 {
		goto o
	}
	if C&3 != 0 {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(C)))
	if ge&31 == 5 {
		ct = C
		goto bV
	}
o:
	goto bQ
bR:
	m.StepsLeft = b - 1
	gg = Fn4368(m, C, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bX
	}
	bh = gg
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh
	goto bU
bW:
	cv = ct
	goto n
az:
	cw = 0
	gw = m.G1
	if gw == 2 {
		goto bY
	}
	D = ay
	cy = cw
bZ:
	gD = m.G1
	if gD == 2 {
		goto b0
	}
	cz = cw
b1:
	gK = m.G1
	if gK == 0 {
		goto b2
	}
	bi = cy
b3:
	gM = m.G1
	if gM == 0 {
		goto b4
	}
	bj = bi
b5:
	gO = m.G1
	cA = 0
	if base.B2i32(gO == cA)|base.B2i32(cz == cA) != 0 {
		goto b6
	}
	cC = D
b7:
	cD = cC
b8:
	gR = m.G1
	if gR == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g1 = m.G1
	if g1 == 1 {
		g = s
		h = X
		i = d
		j = c
		k = ay
		l = p
		n = 9
		goto a
	}
	bk = cF
	goto aA
bY:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 8
	gA = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(cx)))
	gC = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	D = gB
	cy = gC
	goto bZ
ca:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = D
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = bj
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 8
	cF = 0
	goto p
b0:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cz = gJ
	goto b1
b2:
	gL = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = base.B2i32(gL&18432 == 2048)
	goto b3
b4:
	if bi != 0 {
		cD = D
		goto b8
	}
	m.StepsLeft = b - 1
	gN = Fn4331(m, D)
	a = m.M
	b = m.StepsLeft
	bj = gN
	goto b5
b6:
	cB = 1
	m.StepsLeft = b - 1
	gP = Fn5806(m, bj, D, cB)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == cB {
		goto ca
	}
	cC = gP
	goto b7
b9:
	cF = cD
	goto p
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	goto aC
aE:
	I = cG
	goto aF
aG:
	g5 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aG = g5
	goto aJ
aH:
	az = 0
	g7 = m.G1
	if g7 == 2 {
		goto cb
	}
	Y = d
	cH = az
	cI = az
cc:
	hf = m.G1
	if hf == 2 {
		goto cd
	}
	Z = az
ce:
	hm = m.G1
	if hm == 0 {
		goto cf
	}
	F = cH
	cL = az
	aa = cI
cg:
	ho = m.G1
	if ho == 0 {
		goto ch
	}
ci:
	hq = m.G1
	cM = 0
	if base.B2i32(hq == cM)|base.B2i32(Z == cM) != 0 {
		goto cj
	}
	bm = F
ck:
	ht = m.G1
	if ht == 0 {
		goto cl
	}
cm:
	aA = bm
cn:
	hu = m.G1
	if hu != 0 {
		goto co
	}
	ab = aa + 12
cp:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(Z == 1) != 0 {
		goto cq
	}
	aB = aA
cr:
	hy = m.G1
	if hy == 0 {
		goto cs
	}
	aC = aB
ct:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(Z == 2) != 0 {
		goto cu
	}
cv:
	hC = m.G1
	if hC == 0 {
		goto cw
	}
	bn = aC
cx:
	hD = m.G1
	if hD == 0 {
		goto cy
	}
	bo = bn
cz:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(Z == 3) != 0 {
		goto cA
	}
cB:
	hG = m.G1
	if hG == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hQ = m.G1
	if hQ == 1 {
		g = s
		h = E
		i = d
		j = c
		k = I
		l = p
		n = 10
		goto a
	}
	cQ = cP
	goto aI
cb:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bl)))
	hd = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	he = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Y = hc
	cH = hd
	cI = he
	goto cc
b:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = aF
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aa
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	cP = 0
	goto q
cd:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	Z = hl
	goto ce
cf:
	hn = m.G0
	cJ = hn - 16
	m.G0 = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	F = cK
	cL = base.B2i32(cK == 0)
	aa = cJ
	goto cg
ch:
	if cL != 0 {
		goto r
	}
	if F&3 != 0 {
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if hp&31 == 5 {
		aA = F
		goto cn
	}
r:
	goto ci
cj:
	m.StepsLeft = b - 1
	hr = Fn4368(m, F, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		aD = Y
		aE = F
		aF = 0
		goto b
	}
	bm = hr
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm
	goto cm
co:
	ab = Y
	goto cp
cq:
	m.StepsLeft = b - 1
	hw = Fn5888(m, aA, ab)
	a = m.M
	b = m.StepsLeft
	cN = 1
	hx = m.G1
	if hx == cN {
		aD = ab
		aE = aA
		aF = cN
		goto b
	}
	aB = hw
	goto cr
cs:
	if aB != 0 {
		bn = aB
		goto cx
	}
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if hz != 0 {
		bo = cO
		goto cz
	}
	aC = cO
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2269(m, aC, 16851166, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aD = ab
		aE = aC
		aF = 2
		goto b
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.G0 = aa + 16
	cP = bn
	goto q
cA:
	m.StepsLeft = b - 1
	Fn2269(m, bo, 16820888, 0)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		aD = ab
		aE = bo
		aF = 3
		goto b
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cR = I
	goto aL
aM:
	hT = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bv = hT
	goto aP
aN:
	aH = 0
	hV = m.G1
	if hV == 2 {
		goto cD
	}
	ac = c
	cS = aH
	cT = aH
cE:
	h3 = m.G1
	if h3 == 2 {
		goto cF
	}
	ad = aH
cG:
	ia = m.G1
	if ia == 0 {
		goto cH
	}
	G = cS
	cW = aH
	ae = cT
cI:
	ic = m.G1
	if ic == 0 {
		goto cJ
	}
cK:
	ie = m.G1
	cX = 0
	if base.B2i32(ie == cX)|base.B2i32(ad == cX) != 0 {
		goto cL
	}
	br = G
cM:
	ii = m.G1
	if ii == 0 {
		goto cN
	}
cO:
	aI = br
cP:
	ij = m.G1
	if ij != 0 {
		goto cQ
	}
	af = ae + 12
cR:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(ad == 1) != 0 {
		goto cS
	}
	aJ = aI
cT:
	in = m.G1
	if in == 0 {
		goto cU
	}
	aK = aJ
cV:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(ad == 2) != 0 {
		goto cW
	}
cX:
	ir = m.G1
	if ir == 0 {
		goto cY
	}
	bs = aK
cZ:
	is = m.G1
	if is == 0 {
		goto c0
	}
	bt = bs
c1:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ad == 3) != 0 {
		goto c2
	}
c3:
	iv = m.G1
	if iv == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iF = m.G1
	if iF == 1 {
		g = s
		h = E
		i = aG
		j = c
		k = I
		l = p
		n = 11
		goto a
	}
	c1 = c0
	goto aO
cD:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 12
	hZ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ac = h0
	cS = h1
	cT = h2
	goto cE
c:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = aN
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aL
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ae
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	c0 = 0
	goto s
cF:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ad = h9
	goto cG
cH:
	ib = m.G0
	cU = ib - 16
	m.G0 = cU
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	G = cV
	cW = base.B2i32(cV == 0)
	ae = cU
	goto cI
cJ:
	if cW != 0 {
		goto t
	}
	if G&3 != 0 {
		goto t
	}
	id = *(*int32)(unsafe.Add(a, uint32(G)))
	if id&31 == 5 {
		aI = G
		goto cP
	}
t:
	goto cK
cL:
	m.StepsLeft = b - 1
	ig = Fn4368(m, G, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		aL = ac
		aM = G
		aN = 0
		goto c
	}
	br = ig
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(ac))) = br
	goto cO
cQ:
	af = ac
	goto cR
cS:
	m.StepsLeft = b - 1
	il = Fn5888(m, aI, af)
	a = m.M
	b = m.StepsLeft
	cY = 1
	im = m.G1
	if im == cY {
		aL = af
		aM = aI
		aN = cY
		goto c
	}
	aJ = il
	goto cT
cU:
	if aJ != 0 {
		bs = aJ
		goto cZ
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[20]))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if io != 0 {
		bt = cZ
		goto c1
	}
	aK = cZ
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2269(m, aK, 16851166, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		aL = af
		aM = aK
		aN = 2
		goto c
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.G0 = ae + 16
	c0 = bs
	goto s
c2:
	m.StepsLeft = b - 1
	Fn2269(m, bt, 16820888, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		aL = af
		aM = bt
		aN = 3
		goto c
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aG
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s
	*(*int32)(unsafe.Add(a, uint32(aS))) = p
	iH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(aT))) = iH
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv
	*(*int32)(unsafe.Add(a, uint32(aR))) = E
	m.G0 = v + 16
	m.StepsLeft = b
	return
aR:
	m.StepsLeft = b - 1
	Fn6875(m, J, 2, 3)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = J
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 12
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bx = bw
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn6875(m, bx, 2, 3)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		g = bx
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = 13
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, e, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, aW, J, W, X, Y, Z, K, aX, aA, aY, L, aa int32
	var aZ, b3, b4, b5, b6, b7, b8, b9, i, ca, cb, a0, cc, cd, aB, ce int32
	var cf, cg, a1, aC, a2, ch, ci, N, O, n, j, aD, cj, ck, c, cl int32
	var a3, cm, cn, h, co, a4, P, a5, a6, aE, aF, ab, cp, a7, aG, d int32
	var aH, ac, k, cq, cr, a8, cs, f, ct, ad, cu, ae, aI, a9, cv, ba int32
	var cw, af, aJ, cx, cy, cz, o, cA, cB, bb, cC, cD, Q, R, cE, cF int32
	var cG, ag, cH, bc, S, A, B, cI, cJ, ah, cK, aK, aL, bd, be, aM int32
	var C, cL, aN, cM, cN, cO, cP, cQ, bf, cR, cS, bg, bh, cT, cU, cV int32
	var cW, cX, cY, cZ, bi, c0, c1, bj, c2, ai, aj, c3, c4, bk, ak, c5 int32
	var bl, c6, c7, bm, aO, c8, c9, da, db, dc, dd, de, bn, df, dg, dh int32
	var bo, di, p, dj, dk, bp, dl, bq, D, al, dm, am, dn, do, an, T int32
	var U, dp, dq, dr, ao, ds, br, dt, bs, bt, ap, E, aq, ar, du, bu int32
	var bv, bw, bx, aP, as, at, au, av, dv, aQ, aR, by, bz, dw, bA, z int32
	var aw, ax, ay, F, dx, aS, V, G, H, I, dy, bB, dz, dA, dB, aT int32
	var dC, az, dD, dE, dF, bC, aU, dG, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var dH, dI, aV, dJ, dK, dL, q, r, s, t, u, v, w, x, y, dM int32
	var dN, dO, dP, dQ, dR, g, dS, dT, dU int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto k
	}
	aW = l0
	J = l1
	W = l2
	X = l3
	Y = l4
	Z = l
	K = l
	aX = l
	aA = l
	aY = l
	L = l
	aa = l
	aZ = l
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	i = l
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	N = aW
	O = J
	n = aX
	j = aY
	aD = aZ
p:
	cj = m.G1
	if cj == 0 {
		goto q
	}
	c = aA
r:
	cl = m.G1
	a3 = 0
	if base.B2i32(cl == a3)|base.B2i32(i == a3) != 0 {
		goto s
	}
	h = aa
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	aE = N
	aF = O
	ab = Z
v:
	cp = m.G1
	if ab != 0 {
		goto w
	}
	a7 = 1
x:
	if a7 == 0 {
		z = aE
		aw = aF
		ax = ab
		ay = K
		F = L
		goto d
	}
	aG = aE
	d = aF
	aH = ab
	ac = K
	k = L
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	f = aH
A:
	ct = m.G1
	if ct != 0 {
		goto B
	}
	ad = base.B2i32(f == 0)
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	af = ad
	aJ = ac
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	o = af
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	Q = f
	R = aJ
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	ag = o
K:
	cH = m.G1
	if ag != 0 {
		goto L
	}
	bc = 1
M:
	if bc == 0 {
		z = ag
		aw = d
		ax = Q
		ay = R
		F = k
		goto d
	}
	S = ag
	A = Q
	B = R
b:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	ah = S
O:
	cK = m.G1
	if cK == 0 {
		goto P
	}
	aM = ah
	C = B
Q:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	p = aM
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	D = A
	al = k
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	an = p
	T = C
	U = al
W:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	ao = an
Y:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	bs = ao
	bt = D
aa:
	ap = bs
	E = bt
	aq = T
	ar = U
e:
	du = m.G1
	if du != 0 {
		goto ab
	}
	bu = d + 16
	if E != 0 {
		goto ac
	}
	bv = bu
ad:
	bw = bu
	bx = bv
ae:
	aP = bw
	as = E
	at = aq
	au = ar
	av = bx
f:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	by = aP
	bz = av
ag:
	dw = m.G1
	if dw != 0 {
		goto ah
	}
	bA = 0
ai:
	z = bA
	aw = bz
	ax = as
	ay = at
	F = au
d:
	dx = m.G1
	if dx == 0 {
		goto aj
	}
	V = aw
	G = ax
	H = ay
	I = j
ak:
	dy = m.G1
	if z != 0 {
		goto al
	}
	bB = 1
am:
	if bB != 0 {
		goto an
	}
	az = V
ao:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
	bC = az
aq:
	aU = bC
ar:
	dG = m.G1
	if dG == 0 {
		goto as
	}
	bD = z
	bE = aU
	bF = G
	bG = H
	bH = c
	bI = I
	bJ = F
	bK = h
at:
	dH = m.G1
	if dH == 0 {
		goto au
	}
	aV = bD
av:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
ax:
	dL = m.G1
	if dL == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 52
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = bQ
	J = b2
	W = bR
	X = bS
	Y = bT
	Z = bU
	K = bV
	aX = bW
	aA = bX
	aY = bY
	L = bZ
	aa = b0
	aZ = b1
	goto l
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = y
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aD
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 52
	m.StepsLeft = b
	return 0
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	i = b9
	goto n
o:
	cb = m.G0
	a0 = cb - 16
	m.G0 = a0
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cc&32 != 0 {
		goto az
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J+20)))
	aB = cd
aA:
	ce = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	cg = m.G0
	a1 = 16
	aC = cg - a1
	m.G0 = aC
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a2
	ch = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	ci = Fn6861(m, ch)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + a1
	N = base.B2i32(W <= 0)
	O = cf
	n = a0
	j = ce
	aD = ci
	goto p
az:
	aB = J + 12
	goto aA
q:
	if N != 0 {
		bD = N
		bE = O
		bF = Z
		bG = K
		bH = aA
		bI = j
		bJ = L
		bK = aa
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	c = ck
	goto r
s:
	m.StepsLeft = b - 1
	cm = Fn6205(m, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		q = N
		r = O
		s = Z
		t = K
		u = c
		v = j
		w = L
		x = aa
		y = 0
		goto a
	}
	h = cm
	goto t
u:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	P = c + 4
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	a6 = 0
	aE = a6
	aF = a5
	ab = base.B2i32(a5 == a6)
	goto v
g:
	switch c {
	case 0:
		P = 18650180
		goto c
	default:
	case 2:
		goto aB
	case 6:
		goto aC
	}
	if c&1 != 0 {
		goto aD
	}
	a4 = 18651740
aE:
	P = a4
	goto c
aC:
	P = 18650176
	goto c
aB:
	P = 18650172
	goto c
aD:
	a4 = 18650108
	goto aE
w:
	a7 = cp
	goto x
z:
	m.StepsLeft = b - 1
	cr = Fn6892(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cs = m.G1
	if cs == a8 {
		q = aG
		r = d
		s = aH
		t = ac
		u = c
		v = j
		w = k
		x = h
		y = a8
		goto a
	}
	f = cr
	goto A
B:
	ad = aG
	goto C
D:
	if ad != 0 {
		S = ad
		A = f
		B = ac
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aI = base.B2i32(ae == 0)
	if ae == 0 {
		S = ae
		A = f
		B = aI
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cv = base.B2i32(a9&15 == 7)
	if a9&15 == 7 {
		S = cv
		A = f
		B = aI
		goto b
	}
	ba = 4
	cw = *(*int32)(unsafe.Add(a, uint32(f+ba)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cw
	af = n + ba
	aJ = aI
	goto E
F:
	m.StepsLeft = b - 1
	cy = Fn6990(m, j, f, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = af
		r = d
		s = f
		t = aJ
		u = c
		v = j
		w = k
		x = h
		y = 2
		goto a
	}
	o = cy
	goto G
H:
	cB = base.B2i32(o == 0)
	if o == 0 {
		S = o
		A = f
		B = cB
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bb != 0 {
		z = o
		aw = d
		ax = f
		ay = bb
		F = k
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Q = cD
	R = cC
	goto I
J:
	m.StepsLeft = b - 1
	cF = Fn6903(m, o, Q, R)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = o
		r = d
		s = Q
		t = R
		u = c
		v = j
		w = k
		x = h
		y = 3
		goto a
	}
	ag = cF
	goto K
L:
	bc = cH
	goto M
N:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ah = base.B2i32(cJ&1 == 0)
	goto O
P:
	if ah == 0 {
		goto aF
	}
	bd = ah
	be = B
aG:
	aP = bd
	as = A
	at = be
	au = k
	av = d + 16
	goto f
aH:
	aM = aL
	C = aK
	goto Q
aF:
	aK = d + 96
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto aH
	}
	bd = aL
	be = aK
	goto aG
R:
	aN = 0
	cM = m.G1
	if cM == 2 {
		goto aI
	}
	bg = aN
	bh = aN
aJ:
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	bi = aN
aL:
	c0 = m.G1
	if c0 == 0 {
		goto aM
	}
	ai = bg
	aj = bh
aN:
	c3 = m.G1
	if c3 == 0 {
		goto aO
	}
	ak = ai
aP:
	c5 = m.G1
	bl = 0
	if base.B2i32(c5 == bl)|base.B2i32(bi == bl) != 0 {
		goto aQ
	}
	bm = ak
aR:
	aO = bm
h:
	c8 = m.G1
	if c8 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		q = aM
		r = d
		s = A
		t = C
		u = c
		v = j
		w = k
		x = h
		y = 4
		goto a
	}
	p = bo
	goto S
aI:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = cR
	bh = cS
	goto aJ
aT:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bo = 0
	goto i
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = cZ
	goto aL
aM:
	c1 = m.G0
	bj = c1 - 16
	m.G0 = bj
	c2 = *(*int32)(unsafe.Add(a, _consts[34]))
	ai = c2
	aj = bj
	goto aN
aO:
	if ai == 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if c4 == 0 {
		aO = ai
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bk
	ak = bk
	goto aP
aU:
	aO = 18634480
	goto h
aQ:
	m.StepsLeft = b - 1
	c6 = Fn7137(m, ak)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aT
	}
	bm = c6
	goto aR
aS:
	m.G0 = aj + 16
	bo = aO
	goto i
T:
	if p == 0 {
		goto j
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if dk != 0 {
		goto j
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if bp == 0 {
		aP = p
		as = bp
		at = C
		au = k
		av = d + 16
		goto f
	}
j:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bq = 0
	D = bq
	al = base.B2i32(dl&1 == bq)
	goto U
V:
	if al != 0 {
		ap = p
		E = D
		aq = C
		ar = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	dn = base.B2i32(am == 0)
	if am == 0 {
		ap = p
		E = D
		aq = am
		ar = dn
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	an = do
	T = am
	U = n + 8
	goto W
X:
	m.StepsLeft = b - 1
	dq = Fn5738(m, T, an, U)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = an
		r = d
		s = D
		t = T
		u = c
		v = j
		w = U
		x = h
		y = 5
		goto a
	}
	ao = dq
	goto Y
Z:
	br = base.B2i32(ao == 0)
	if ao == 0 {
		ap = br
		E = D
		aq = T
		ar = U
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bs = br
	bt = dt
	goto aa
ab:
	bw = ap
	bx = d
	goto ae
ac:
	bv = E
	goto ad
af:
	aQ = av + 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 0 {
		aG = aQ
		d = aR
		aH = as
		ac = at
		k = au
		goto y
	}
	by = aQ
	bz = aR
	goto ag
ah:
	bA = by
	goto ai
aj:
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	if Y != 2 {
		goto aV
	}
aW:
	V = aS
	G = W - 1
	H = base.B2i32(aD != 0)
	I = X + 4
	goto ak
aV:
	*(*int32)(unsafe.Add(a, uint32(aS+80))) = Y
	goto aW
al:
	bB = dy
	goto am
an:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 6) != 0 {
		goto aX
	}
	aT = V
aY:
	dC = m.G1
	if dC == 0 {
		aU = aT
		goto ar
	}
	az = aT
	goto ao
aX:
	m.StepsLeft = b - 1
	dA = Fn6972(m, V, c, h, G, I, 0, H)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		q = z
		r = V
		s = G
		t = H
		u = c
		v = I
		w = F
		x = h
		y = 6
		goto a
	}
	aT = dA
	goto aY
ap:
	m.StepsLeft = b - 1
	dE = Fn6917(m, az, c, h, G, I, z, H)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		q = z
		r = az
		s = G
		t = H
		u = c
		v = I
		w = F
		x = h
		y = 7
		goto a
	}
	bC = dE
	goto aq
as:
	m.G0 = n + 16
	m.StepsLeft = b
	return aU
au:
	dI = *(*int32)(unsafe.Add(a, _consts[20]))
	aV = dI
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2269(m, aV, 16831472, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		q = aV
		r = bE
		s = bF
		t = bG
		u = bH
		v = bI
		w = bJ
		x = bK
		y = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ct, cu, cv, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, q, j, r, e, bf, bg, bh, bi, bj, bk, h, cJ, cK, cL int32
	var cM, cN, cO, cP, l, cQ, cR, i, cS, az, bl, bm, bn, aA, bo, cT int32
	var bp, cU, aB, c, aC, T, ae, J, n, cV, bq, cW, cX, s, cY, cZ int32
	var c0, c1, c2, c3, c4, br, c5, c6, d, bs, c7, c8, aD, c9, da, db int32
	var dc, dd, de, df, dg, bt, dh, bu, di, aE, dj, bv, dk, dl, dm, dn int32
	var do, dp, dq, bw, dr, ds, dt, bx, by, du, U, dv, aF, bz, af, aG int32
	var ag, t, dw, ah, bA, dx, aH, bB, bC, K, aI, bD, dy, u, L, N int32
	var O, dz, bE, ai, aJ, aK, aj, ak, dA, dB, dC, al, dD, dE, dF, aL int32
	var aM, v, w, V, W, dG, dH, o, dI, X, dJ, dK, dL, dM, dN, am int32
	var dO, dP, dQ, dR, an, bF, bG, bH, dS, dT, dU, dV, dW, dX, dY, bI int32
	var dZ, d0, bJ, bK, bL, bM, d1, bN, bO, bP, d2, d3, d4, aN, bQ, aO int32
	var aP, aQ, bR, bS, aR, d5, bT, d6, d7, d8, d9, ea, eb, ec, ed, ao int32
	var ee, ef, eg, bU, eh, Y, ei, bV, ap, ej, aS, bW, ek, bX, bY, bZ int32
	var aq, aT, aU, P, p, Z, el, Q, aa, b0, R, em, en, eo, ar, ep int32
	var eq, er, as, es, et, at, eu, ev, ew, b1, aV, ex, b2, aW, ey, ez int32
	var eA, eB, b3, b4, ab, eC, b5, b6, b7, b8, b9, ca, eD, aX, eE, cb int32
	var cc, cd, ce, cf, cg, aY, S, aZ, ch, ci, cj, ck, eF, eG, a0, eH int32
	var cl, a1, a2, cm, eI, ac, eJ, eK, au, eL, eM, a3, a4, av, aw, x int32
	var ax, a5, a6, a7, a8, eN, eO, a9, eP, cn, ba, bb, co, eQ, ad, eR int32
	var eS, ay, eT, eU, bc, eV, eW, eX, eY, eZ, e0, e1, e2, bd, e3, e4 int32
	var e5, e6, e7, e8, e9, cp, fa, cq, fb, be, fc, cr, fd, fe, ff, fg int32
	var fh, fi, fj, cs, fk, fl, fm, fn, fo, fp, fq, y, z, A, B, C int32
	var D, E, F, G, H, I, fr, fs, ft, fu, fv, fw, g, fx, fy, fz int32
	k = 0
	ct = m.G1
	if ct == 2 {
		goto k
	}
	q = l0
	j = l1
	r = l2
	e = l3
	bf = k
	bg = k
	bh = k
	bi = k
	bj = k
	bk = k
	h = k
l:
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	l = k
n:
	cQ = m.G1
	if cQ == 0 {
		goto o
	}
	c = bf
	aC = bg
	T = bh
	ae = bi
	J = bj
	n = bk
p:
	cV = m.G1
	bq = 0
	if base.B2i32(cV == bq)|base.B2i32(l == bq) != 0 {
		goto q
	}
	s = aC
r:
	cY = m.G1
	if cY == 0 {
		goto s
	}
t:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	U = ae
v:
	dv = m.G1
	if dv == 0 {
		goto w
	}
	ai = r
	aJ = s
	aK = T
	aj = U
	ak = J
x:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	al = q
z:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	aL = al
	aM = ai
	v = aJ
	w = aK
	V = aj
	W = ak
B:
	dG = m.G1
	if dG == 0 {
		goto C
	}
	o = e
D:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	Y = aM
F:
	ei = m.G1
	if ei == 0 {
		goto G
	}
	aq = aL
	aT = j
	aU = Y
	P = V
	p = W
	Z = n
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	Q = aT
	aa = h
J:
	b0 = aq
	R = aU
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = m.G1
	if em == 0 {
		goto L
	}
	ar = b0
M:
	ep = m.G1
	if ep == 0 {
		goto N
	}
	as = ar
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	at = as
Q:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(l == 4) != 0 {
		goto R
	}
	b1 = at
S:
	aV = b1
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	aW = aV
V:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	eA = m.G1
	if eA == 0 {
		goto Y
	}
	b3 = R
Z:
	b4 = aW
	ab = b3
aa:
	eC = m.G1
	if eC == 0 {
		goto ab
	}
	b6 = b4
ac:
	b7 = b6
	b8 = Q
	b9 = ab
	ca = aa
ad:
	eD = m.G1
	if eD == 0 {
		goto ae
	}
	cc = b7
	cd = b9
af:
	ce = cc
	cf = b8
	cg = cd
	aY = o
	S = v
	aZ = w
	ch = P
	ci = p
	cj = Z
	ck = ca
ag:
	eF = m.G1
	if eF == 0 {
		goto ah
	}
	a3 = ce
	a4 = cf
	av = cg
	aw = aY
	x = S
	ax = aZ
	a5 = ch
	a6 = ci
	a7 = cj
	a8 = ck
h:
	eN = m.G1
	if eN == 0 {
		goto ai
	}
	bc = a3
aj:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 6) != 0 {
		goto ak
	}
al:
	fq = m.G1
	if fq == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 44
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = cy
	j = cI
	r = cz
	e = cA
	bf = cB
	bg = cC
	bh = cD
	bi = cE
	bj = cF
	bk = cG
	h = cH
	goto l
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = I
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 44
	m.StepsLeft = b
	return 0
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	l = cP
	goto n
o:
	cR = m.G0
	i = cR - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 10
	az = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = az
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(e+bl)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(aA+44)))
	cT = *(*int32)(unsafe.Add(a, uint32(bn+bl)))
	bp = base.B2i32(bo != cT)
	if bp == az {
		goto an
	}
	aB = az
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aB
	c = i
	aC = aB
	T = bm
	ae = bp
	J = aA
	n = bo
	goto p
an:
	cU = *(*int32)(unsafe.Add(a, uint32(aA+48)))
	aB = cU
	goto ao
q:
	m.StepsLeft = b - 1
	cW = Fn2867(m, 24600)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		y = q
		z = j
		A = r
		B = e
		C = aC
		D = T
		E = ae
		F = J
		G = n
		H = h
		I = 0
		goto a
	}
	s = cW
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	goto t
u:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	d = s
	bs = 0
aq:
	c7 = m.G0
	c8 = m.G1
	if c8 != 0 {
		goto ar
	}
	aD = c7
as:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto at
	}
	bt = 0
au:
	if base.B2i32(c9 == 0)|base.B2i32(bt == 0) != 0 {
		goto av
	}
	bv = d
aw:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = 1
	du = m.G1
	if du == by {
		y = q
		z = j
		A = r
		B = e
		C = s
		D = T
		E = ae
		F = J
		G = n
		H = h
		I = by
		goto a
	}
	U = bx
	goto v
ay:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = d
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aD
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bx = 0
	goto i
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	d = c5
	bs = c6
	goto aq
ar:
	aD = bs
	goto as
at:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bt = dg
	goto au
av:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	switch dh {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	case 3:
		goto aB
	}
	m.StepsLeft = b - 1
	Fn8019(m, 16944970, 16885197, 108, 16836918)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dj = m.G1
	if dj == 1 {
		goto ay
	}
	bv = aE
	goto aw
az:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	m.StepsLeft = b - 1
	Fn8141(m, d)
	a = m.M
	b = m.StepsLeft
	aE = -1
	goto e
aB:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = 2
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	aE = di
	goto e
aA:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = 2
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = bu
	aE = bu
	goto e
ax:
	m.G0 = aD
	bx = bv
	goto i
w:
	if U != 0 {
		aL = q
		aM = r
		v = s
		w = T
		V = U
		W = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c + 8
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r != 0 {
		goto aC
	}
	af = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(aG)))
	t = ag & 2147418113
	dw = base.B2i32(t == 858980353)
	if t == 858980353 {
		u = af
		L = t
		N = ag
		O = dw
		goto b
	}
	ah = base.B2i32(t == 1145307137)
	if t == 1145307137 {
		u = af
		L = t
		N = ag
		O = ah
		goto b
	}
	if ag&2 == 0 {
		goto aD
	}
	bC = aG
	K = t
aE:
	aI = base.B2i32(K == 858980353)
	if K == 858980353 {
		u = af
		L = K
		N = aI
		O = ah
		goto b
	}
	bD = base.B2i32(K == 1145307137)
	if K == 1145307137 {
		u = af
		L = bD
		N = aI
		O = ah
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bC-4)))
	u = dy
	L = bD
	N = aI
	O = ah
b:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = dz + 80
	*(*int32)(unsafe.Add(a, uint32(bE))) = u
	ai = u
	aJ = bE
	aK = L
	aj = N
	ak = O
	goto x
aC:
	bz = aF + 20
	*(*int32)(unsafe.Add(a, uint32(bz))) = r
	u = aF + 12 | 3
	L = bz
	N = U
	O = J
	goto b
aD:
	bA = aG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA-4)))
	aH = dx & -4
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bB&2 == 0 {
		bA = aH
		goto aF
	}
	bC = aH
	K = bB & 2147418113
	goto aE
y:
	m.StepsLeft = b - 1
	dB = m.T0[q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		y = q
		z = j
		A = ai
		B = e
		C = aJ
		D = aK
		E = aj
		F = ak
		G = n
		H = h
		I = 2
		goto a
	}
	al = dB
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = al
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = al
	cf = j
	cg = ai
	aY = e
	S = dE
	aZ = dF
	ch = aj
	ci = ak
	cj = n
	ck = h
	goto ag
C:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = dH
	goto D
E:
	X = 0
	dJ = m.G1
	if dJ == 2 {
		goto aG
	}
	an = o
	bF = X
	bG = X
	bH = X
aH:
	dS = m.G1
	if dS == 2 {
		goto aI
	}
	bI = X
aJ:
	dZ = m.G1
	d0 = m.G1
	if d0 != 0 {
		goto aK
	}
	bJ = 12
	bK = *(*int32)(unsafe.Add(a, uint32(an+bJ)))
	bL = 16
	bM = bK + bL
	d1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(an+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+bL)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bO+bJ)))
	if d2 == d3 {
		goto aL
	}
	aN = bN
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	aO = d1
	aP = bQ
	aQ = aN
	bR = base.B2i32(aN == bQ)
aN:
	if bR != 0 {
		goto aO
	}
	bS = 1
aP:
	aR = 0
	d5 = m.G1
	if base.B2i32(d5 == aR)|base.B2i32(bI == aR) != 0 {
		goto aQ
	}
	bT = aR
aR:
	if bT != 0 {
		goto aS
	}
aT:
	d7 = m.G1
	if d7 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		y = aL
		z = j
		A = aM
		B = o
		C = v
		D = w
		E = V
		F = W
		G = n
		H = h
		I = 3
		goto a
	}
	Y = bU
	goto F
aG:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	dP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = dO
	bF = dR
	bG = dP
	bH = dQ
	goto aH
aV:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aO
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bU = 0
	goto j
aI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bI = dY
	goto aJ
aK:
	aO = bF
	aP = bG
	aQ = bH
	bR = X
	goto aN
aL:
	d4 = *(*int32)(unsafe.Add(a, uint32(bP+48)))
	aN = d4
	goto aM
aO:
	bS = dZ
	goto aP
aQ:
	bT = bS
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn7364(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aV
	}
	goto aT
aU:
	bU = aO
	goto j
G:
	bV = Y - 2
	switch bV {
	case 0, 2:
	default:
		a3 = bV
		a4 = j
		av = Y
		aw = o
		x = v
		ax = w
		a5 = V
		a6 = W
		a7 = n
		a8 = h
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(ej+76)))
	bW = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	ek = base.B2i32(ap != bW)
	if ap != bW {
		a3 = ek
		a4 = ap
		av = Y
		aw = o
		x = v
		ax = w
		a5 = V
		a6 = W
		a7 = aS
		a8 = h
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = base.B2i32(bY == bZ)
	aT = ap
	aU = bY
	P = bZ
	p = bX
	Z = aS
	goto H
I:
	if aq != 0 {
		b7 = aq
		b8 = aT
		b9 = aU
		ca = h
		goto ad
	}
	Q = p + 8
	aa = p + 20
	goto J
L:
	en = *(*int32)(unsafe.Add(a, uint32(R+16)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ar = base.B2i32(eo&2147418113 == 1431633921)
	goto M
N:
	if ar != 0 {
		aW = ar
		goto V
	}
	eq = *(*int32)(unsafe.Add(a, uint32(p+16)))
	er = *(*int32)(unsafe.Add(a, uint32(aa)))
	as = base.B2i32(eq&(er^-1) == 0)
	goto O
P:
	if as != 0 {
		aV = as
		goto T
	}
	et = *(*int32)(unsafe.Add(a, uint32(p+28)))
	at = et
	goto Q
R:
	m.StepsLeft = b - 1
	ev = Fn6286(m, at, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		y = at
		z = Q
		A = R
		B = o
		C = v
		D = w
		E = P
		F = p
		G = Z
		H = aa
		I = 4
		goto a
	}
	b1 = ev
	goto S
U:
	b2 = R + 28
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	b4 = aV
	ab = b2
	goto aa
W:
	m.StepsLeft = b - 1
	Fn7060(m)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		y = aW
		z = Q
		A = R
		B = o
		C = v
		D = w
		E = P
		F = p
		G = Z
		H = aa
		I = 5
		goto a
	}
	goto X
Y:
	eB = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = eB
	goto Z
ab:
	b5 = base.B2i32(ab != P)
	if ab != P {
		b0 = b5
		R = ab
		goto K
	}
	b6 = b5
	goto ac
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aX+76))) = 2
	eE = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(eE+16))) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cb
	cc = cb
	cd = aX
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = aZ
	eG = m.G0
	a0 = eG - 16
	m.G0 = a0
	if S == 0 {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, _consts[28]))
	if eH != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn8128(m, S)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = a0 + 16
	eM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return eM
aW:
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	if cl == 0 {
		goto aX
	}
	ac = cl
aY:
	if ac == 0 {
		au = ac
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[38]))
	if eJ != 0 {
		au = ac
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	m.StepsLeft = b - 1
	Fn2813(m, eK, S)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	eL = Fn2724(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, eL, S)
	a = m.M
	b = m.StepsLeft
	goto f
aX:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	a2 = 0
	if a1 == a2 {
		au = a2
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if cm == 0 {
		au = a2
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	ac = eI
	goto aY
ai:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = ax
	eO = m.G0
	a9 = eO - 16
	m.G0 = a9
	if x == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, _consts[28]))
	if eP != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8128(m, x)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = a9 + 16
	eU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = eU
	goto aj
aZ:
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
	if cn == 0 {
		goto a0
	}
	ad = cn
a1:
	if ad == 0 {
		ay = ad
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, _consts[38]))
	if eR != 0 {
		ay = ad
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn2813(m, eS, x)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	m.StepsLeft = b - 1
	eT = Fn2724(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, eT, x)
	a = m.M
	b = m.StepsLeft
	goto g
a0:
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ba
	bb = 0
	if ba == bb {
		ay = bb
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if co == 0 {
		ay = bb
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(co+12)))
	ad = eQ
	goto a1
ak:
	eW = m.G1
	if eW == 2 {
		goto a2
	}
	bd = bc
a3:
	e3 = m.G1
	if e3 == 2 {
		goto a4
	}
	cp = 0
a5:
	fa = m.G1
	if fa == 0 {
		goto a6
	}
	be = bd
a7:
	fc = m.G1
	cr = 0
	if base.B2i32(fc == cr)|base.B2i32(cp == cr) != 0 {
		goto a8
	}
a9:
	fe = m.G1
	if fe == 0 {
		goto ba
	}
bb:
	fp = m.G1
	if fp == 1 {
		y = bc
		z = a4
		A = av
		B = aw
		C = x
		D = ax
		E = a5
		F = a6
		G = a7
		H = a8
		I = 6
		goto a
	}
	goto al
a2:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bd = e2
	goto a3
bc:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + cs
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = be
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + cs
	goto bb
a4:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	cp = e9
	goto a5
a6:
	cq = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	*(*int32)(unsafe.Add(a, uint32(cq+16))) = av
	fb = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	be = fb
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn7931(m, be)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, T, C, f, as, at, au, av, aw, U, aj, bh, bi, bj, bk, bl int32
	var bm, bn, w, bo, bp, ax, ay, D, az, E, bq, ak, aA, aB, aC, br int32
	var aD, aE, t, V, x, al, j, bs, aF, aG, bt, bu, c, bv, W, bw int32
	var y, aH, aI, X, bx, F, Y, G, by, bz, bA, bB, bC, bD, Z, bE int32
	var bF, bG, bH, aa, ab, ac, aJ, bI, bJ, bK, bL, bM, bN, bO, am, bP int32
	var bQ, ad, an, bR, aK, bS, bT, u, bU, ao, bV, bW, bX, aL, bY, bZ int32
	var aM, aN, aO, b0, b1, b2, b3, b4, b5, ae, b6, b7, b8, aP, aQ, b9 int32
	var H, ca, cb, af, cc, cd, ce, ap, cf, z, aq, A, g, h, ag, cg int32
	var ah, ch, v, ci, cj, ai, ck, cl, I, cm, aR, J, B, cn, co, cp int32
	var k, cq, cr, cs, ct, o, aS, aT, ar, l, aU, aV, cu, aW, aX, aY int32
	var aZ, p, n, q, r, s, cv, cw, cx, cy, a0, a1, cz, K, L, N int32
	var O, P, Q, R, S, cA, cB, cC, cD, cE, cF, i, cG, cH, cI int32
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	T = l0
	C = l1
	f = l2
	as = d
	at = d
	au = d
	av = d
	aw = d
	U = d
	aj = d
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	w = d
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	t = as
	V = at
	x = au
	al = av
	j = aw
n:
	bs = m.G1
	aF = 0
	if base.B2i32(bs == aF)|base.B2i32(w == aF) != 0 {
		goto o
	}
	c = V
p:
	bv = m.G1
	if bv != 0 {
		goto q
	}
	W = base.B2i32(c == 0)
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	F = W
	Y = U
	G = aj
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	H = t
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	af = x
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	ap = f
z:
	cf = m.G1
	if cf == 0 {
		a1 = ap
		goto A
	}
	z = ap
	aq = H
	A = af
	g = F
	h = Y
	ag = G
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	ah = aq
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	J = ah
	B = A
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(w == 3) != 0 {
		goto G
	}
	k = c
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aW = J
	aX = B
	aY = g
	aZ = h
J:
	p = aW
	n = k
	q = aX
	r = aY
	s = aZ
a:
	cv = m.G1
	if cv == 0 {
		goto K
	}
L:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(w == 4) != 0 {
		goto M
	}
	a0 = z
N:
	a1 = a0
A:
	cz = m.G1
	if cz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = a7
	C = bg
	f = a8
	as = a9
	at = ba
	au = bb
	av = bc
	aw = bd
	U = be
	aj = bf
	goto j
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = S
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = R
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 40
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
	w = bn
	goto l
m:
	bp = m.G0
	ax = bp - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	E = D + 4
c:
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	aB = base.B2i32(ak&1 == aA)
	if aB == aA {
		goto P
	}
	aC = ak + 8
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	aE = br
Q:
	t = bq
	V = aE
	x = ay
	al = aD
	j = ax
	goto n
f:
	switch D {
	case 0:
		E = 18650180
		goto c
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if D&1 != 0 {
		goto T
	}
	az = 18651740
U:
	E = az
	goto c
S:
	E = 18650176
	goto c
R:
	E = 18650172
	goto c
T:
	az = 18650108
	goto U
P:
	aD = aB
	aE = int32(uint32(ak) >> 17)
	goto Q
o:
	aG = 0
	m.StepsLeft = b - 1
	bt = Fn6892(m, t, V, aG)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		K = f
		L = t
		N = V
		O = x
		P = al
		Q = U
		R = aj
		S = aG
		goto b
	}
	c = bt
	goto p
q:
	W = al
	goto r
s:
	if W != 0 {
		X = U
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		X = y
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aH&15 == 7 {
		X = y
		goto e
	}
	aI = base.I32_extend8_s(aH)
	if aI < 0 {
		z = f
		aq = t
		A = x
		g = W
		h = y
		ag = aI
		goto B
	}
	X = y
e:
	bx = *(*int32)(unsafe.Add(a, uint32(C+8)))
	F = bx
	Y = X
	G = f + 4
	goto t
u:
	bz = m.G1
	if bz == 2 {
		goto V
	}
	aa = x
	ab = t
	ac = F
	aJ = d
W:
	bI = m.G1
	if bI == 2 {
		goto X
	}
	am = d
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
	ad = aa
	an = aJ
aa:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(am == aK) != 0 {
		goto ab
	}
	u = ad
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	ao = ab
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
ag:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(am == 1) != 0 {
		goto ah
	}
d:
	bZ = m.G1
	if bZ == 0 {
		aP = u
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = 1
	b9 = m.G1
	if b9 == aQ {
		K = f
		L = t
		N = c
		O = x
		P = F
		Q = Y
		R = G
		S = aQ
		goto b
	}
	H = aP
	goto v
V:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = bH
	ab = bF
	ac = bE
	aJ = bG
	goto W
h:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aO
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = an
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aP = 0
	goto g
X:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	am = bO
	goto Y
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = bQ
	an = aa + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	bS = Fn6890(m, ad, ab)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aM = ad
		aN = ab
		aO = 0
		goto h
	}
	u = bS
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = base.B2i32(ac == 0)
	goto ae
af:
	if ao != 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bW&64 != 0 {
		goto d
	}
	if u&3 != 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2743(m, ac, u)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bY = m.G1
	if bY == aL {
		aM = u
		aN = ao
		aO = aL
		goto h
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	cb = *(*int32)(unsafe.Add(a, uint32(H+12)))
	af = cb
	goto x
y:
	m.StepsLeft = b - 1
	cd = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, T, C, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		K = f
		L = H
		N = c
		O = af
		P = F
		Q = Y
		R = G
		S = 2
		goto b
	}
	ap = cd
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 12627994
	ah = base.B2i32(ag&16 == 0)
	goto D
E:
	if ah != 0 {
		p = ah
		n = c
		q = A
		r = g
		s = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if v&1 == 0 {
		goto ai
	}
	if v&256 == 0 {
		p = v
		n = c
		q = A
		r = g
		s = h
		goto a
	}
	ai = int32(uint32(v)>>1) & 7
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	I = *(*int32)(unsafe.Add(a, uint32(cl+16)))
	if I&1 == 0 {
		goto ak
	}
	aR = int32(uint32(I) >> 24)
al:
	if aR != ai {
		p = ai
		n = c
		q = I
		r = g
		s = h
		goto a
	}
	J = ai
	B = I
	goto F
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if ci&8208 != 16 {
		p = v
		n = c
		q = A
		r = g
		s = h
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ai = cj
	goto aj
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aR = cm
	goto al
G:
	m.StepsLeft = b - 1
	co = Fn6894(m, c)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		K = z
		L = J
		N = c
		O = B
		P = g
		Q = h
		R = ag
		S = 3
		goto b
	}
	k = co
	goto H
I:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if cr != 0 {
		p = J
		n = k
		q = B
		r = g
		s = h
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if cs&64 != 0 {
		p = J
		n = k
		q = B
		r = g
		s = h
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	o = ct
	aS = B
	aT = g
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = o | 4194304
	if ar == o {
		p = o
		n = k
		q = aS
		r = aT
		s = ar
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = base.B2i32(o == l)
	if o == l {
		goto an
	}
	aV = l
ao:
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	cu = base.B2i32(o != l)
	if o != l {
		o = l
		aS = l
		aT = aU
		goto am
	}
	aW = l
	aX = l
	aY = aU
	aZ = cu
	goto J
an:
	aV = ar
	goto ao
K:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 3947
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z+4))) = j + 8
	goto L
M:
	m.StepsLeft = b - 1
	cx = Fn6907(m, T, C, z)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		K = z
		L = p
		N = n
		O = q
		P = r
		Q = s
		R = ag
		S = 4
		goto b
	}
	a0 = cx
	goto N
O:
	m.G0 = j + 32
	m.StepsLeft = b
	return a1
}
func Fn7111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bN, bO, bP, bQ, bR, u, bS, bT, bU, bV, bW, bX, bY, h, i int32
	var a5, as, a6, a7, t, bZ, b0, b1, b2, b3, b4, b5, f, b6, b7, a8 int32
	var b8, a9, S, v, at, b9, T, ca, ba, C, D, cb, bb, au, av, cc int32
	var cd, g, U, y, d, ce, cf, cg, aw, V, ch, bc, bd, ci, cj, z int32
	var ck, cl, W, cm, cn, co, cp, cq, cr, cs, ct, X, cu, cv, cw, cx int32
	var cy, cz, cA, cB, be, ax, cC, cD, cE, cF, cG, E, cH, cI, cJ, cK int32
	var cL, ay, az, Y, bf, bg, cM, cN, cO, cP, cQ, cR, cS, bh, cT, cU int32
	var aA, bi, cV, cW, cX, aB, aC, cY, bj, cZ, c0, bk, c1, c2, c3, c4 int32
	var c5, c6, c7, F, c8, c9, da, bl, db, bm, dc, dd, de, df, dg, dh int32
	var bn, di, dj, dk, dl, dm, bo, bp, dn, c, do, bq, dp, dq, aD, aE int32
	var G, e, s, dr, ds, dt, du, br, bs, bt, H, Z, dv, aF, aG, dw int32
	var dx, aH, dy, aI, I, aa, dz, aJ, aK, dA, dB, ab, dC, aL, ac, J int32
	var dD, aM, aN, dE, dF, aO, dG, dH, bu, aP, K, L, N, dI, dJ, dK int32
	var dL, dM, dN, bv, ad, dO, bw, dP, dQ, ae, aQ, dR, af, dS, dT, dU int32
	var dV, dW, aR, dX, dY, dZ, O, bx, by, d0, d1, d2, d3, d4, d5, d6 int32
	var aS, d7, d8, d9, ag, aT, ea, ah, eb, ec, ed, A, B, P, bz, ee int32
	var ef, eg, bA, Q, bB, eh, ai, ei, bC, ej, ek, aU, el, bD, aV, em int32
	var en, bE, eo, bF, R, ep, eq, bG, aW, er, es, bH, aj, et, bI, bJ int32
	var bK, eu, ev, ew, ex, ey, ez, aX, eA, eB, eC, bL, eD, aY, eE, bM int32
	var aZ, a0, a1, a2, a3, eF, eG, ak, eH, eI, eJ, al, am, an, ao, ap int32
	var aq, ar, eK, eL, a4, eM, eN, eO, j, k, l, n, o, p, q, r int32
	var eP, eQ, eR, eS, eT, eU, w, eV, eW, eX int32
	x = 0
	bN = m.G1
	if bN == 2 {
		goto n
	}
	h = l0
	i = l1
	a5 = x
	as = x
	a6 = x
	a7 = x
	t = x
o:
	bZ = m.G1
	if bZ == 2 {
		goto p
	}
	f = x
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	S = a5
	v = a6
	at = a7
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	g = S
	U = as
	y = v
	d = at
u:
	ce = m.G1
	if ce|y == 0 {
		goto v
	}
	V = i
w:
	ch = m.G1
	bc = 0
	if base.B2i32(ch == bc)|base.B2i32(f == bc) != 0 {
		goto x
	}
	z = U
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	W = h
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = V
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	G = W
	e = y
	s = t
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
b:
	du = m.G1
	if du == 0 {
		goto I
	}
	H = G
	Z = z
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	aG = Z
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aH = aG
e:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	I = H
	aa = aH
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	aK = aa
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	ab = aK
f:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	ac = I
	J = g
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	aN = ac
X:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	aO = aN
g:
	dG = m.G1
	if dG == 0 {
		goto aa
	}
	K = aO
	L = J
	N = ab
ab:
	dI = m.G1
	if dI == 0 {
		goto ac
	}
ad:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	dL = m.G1
	if dL == 0 {
		goto ag
	}
	bv = K
ah:
	ad = bv
h:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	ae = ad
	aQ = L
aj:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	aY = aQ
al:
	eE = m.G1
	if eE == 0 {
		goto am
	}
	bM = ae
	aZ = c
	a0 = aY
	a1 = N
	a2 = e
	a3 = s
an:
	eF = m.G1
	if eF == 0 {
		goto ao
	}
	ak = bM
ap:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	eJ = m.G1
	if eJ == 0 {
		goto as
	}
	al = ak
	am = aZ
	an = a0
	ao = a1
	ap = a2
	aq = d
	ar = a3
c:
	eK = m.G1
	if eK == 0 {
		goto at
	}
	a4 = al
au:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 9) != 0 {
		goto av
	}
aw:
	eO = m.G1
	if eO == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 28
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = bS
	i = bY
	a5 = bT
	as = bV
	a6 = bU
	a7 = bW
	t = bX
	goto o
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = r
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 28
	m.StepsLeft = b
	return 0
p:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	f = b5
	goto q
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a8 = b7 << 2
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = a8 + b8
	S = base.B2i32(uint32(a9) <= uint32(i))
	v = a9
	at = a8
	goto s
t:
	if S != 0 {
		al = h
		am = i
		an = S
		ao = as
		ap = v
		aq = at
		ar = t
		goto c
	}
	T = i
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if ca != 0 {
		C = T
		goto az
	}
	ba = T + 28
	if uint32(ba) < uint32(v) {
		T = ba
		goto ay
	}
	C = 0
az:
	D = i
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	au = base.B2i32(bb&128 == 0)
	if bb&128 == 0 {
		goto aB
	}
	av = D + 28
	if uint32(av) < uint32(v) {
		D = av
		goto aA
	}
	al = h
	am = i
	an = C
	ao = au
	ap = v
	aq = av
	ar = t
	goto c
aB:
	if C == 0 {
		al = h
		am = i
		an = C
		ao = au
		ap = v
		aq = D
		ar = t
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	g = C
	U = au
	y = base.B2i32(cd&128 == 0)
	d = D
	goto u
v:
	cf = *(*int32)(unsafe.Add(a, uint32(i+44)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	aw = cg & 128
	if aw != 0 {
		bM = h
		aZ = aw
		a0 = g
		a1 = U
		a2 = y
		a3 = t
		goto an
	}
	V = aw
	goto w
x:
	bd = 0
	m.StepsLeft = b - 1
	ci = Fn7066(m, h, g, bd)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = h
		k = V
		l = g
		n = U
		o = y
		p = d
		q = t
		r = bd
		goto a
	}
	z = ci
	goto y
z:
	cl = *(*int32)(unsafe.Add(a, _consts[79]))
	W = cl
	goto A
B:
	cn = m.G1
	if cn == 2 {
		goto aC
	}
	X = W
aD:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto aE
	}
	be = 0
aF:
	if base.B2i32(cu == 0)|base.B2i32(be == 0) != 0 {
		goto aG
	}
	bm = X
aH:
	dc = m.G1
	if dc == 0 {
		bo = bm
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = 1
	dn = m.G1
	if dn == bp {
		j = W
		k = V
		l = g
		n = z
		o = y
		p = d
		q = t
		r = bp
		goto a
	}
	c = bo
	goto C
aC:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	X = ct
	goto aD
aI:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bn
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = X
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bn
	bo = 0
	goto i
aE:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	be = cB
	goto aF
aG:
	ax = 0
	cC = m.G1
	if cC == 2 {
		goto aJ
	}
	ay = X
	az = 28
	Y = 17995296
	bf = ax
	bg = ax
aK:
	cM = m.G1
	if cM == 2 {
		goto aL
	}
	bh = ax
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
	aB = bf
	aC = bg
aO:
	cY = m.G1
	bj = 0
	if base.B2i32(cY == bj)|base.B2i32(bh == bj) != 0 {
		goto aP
	}
	bk = Y
aQ:
	c1 = m.G1
	if c1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	db = m.G1
	if db == 1 {
		goto aI
	}
	bm = bl
	goto aH
aJ:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ay = cH
	az = cI
	Y = cJ
	bf = cL
	bg = cK
	goto aK
aS:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bl = 0
	goto j
aL:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bh = cS
	goto aM
aN:
	cU = m.G0
	aA = cU - 16
	m.G0 = aA
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	cV = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+328)))
	aB = cX
	aC = aA
	goto aO
aP:
	m.StepsLeft = b - 1
	cZ = Fn2750(m, aB, ay, az, Y)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aS
	}
	bk = cZ
	goto aQ
aR:
	m.G0 = aC + 16
	bl = bk
	goto j
D:
	bq = c + 20
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if dp&1 == 0 {
		goto aT
	}
	aD = bq
aU:
	aE = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = aE
	G = aE
	e = aD
	s = base.B2i32(aE == 0)
	goto E
aT:
	dq = *(*int32)(unsafe.Add(a, uint32(bq)))
	aD = dq
	goto aU
F:
	if s != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, c, G)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = G
		k = c
		l = g
		n = z
		o = e
		p = d
		q = s
		r = 2
		goto a
	}
	goto b
I:
	br = 8
	bs = *(*int32)(unsafe.Add(a, uint32(z+br)))
	*(*int32)(unsafe.Add(a, uint32(e+br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	H = bt
	Z = base.B2i32(bt == 0)
	goto J
K:
	if Z != 0 {
		aH = Z
		goto e
	}
	aF = H & 3
	if aF != 0 {
		aH = aF
		goto e
	}
	aG = aF
	goto L
M:
	m.StepsLeft = b - 1
	Fn2743(m, c, H)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = H
		k = c
		l = g
		n = aG
		o = e
		p = d
		q = s
		r = 3
		goto a
	}
	goto N
O:
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aI
	I = aI
	aa = base.B2i32(aI == 0)
	goto P
Q:
	if aa != 0 {
		ab = aa
		goto f
	}
	aJ = I & 3
	if aJ != 0 {
		ab = aJ
		goto f
	}
	aK = aJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn2743(m, c, I)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = I
		k = c
		l = g
		n = aK
		o = e
		p = d
		q = s
		r = 4
		goto a
	}
	goto T
U:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aL
	ac = base.B2i32(aL == 0)
	J = aL
	goto V
W:
	if ac != 0 {
		aO = ac
		goto g
	}
	aM = J & 3
	if aM != 0 {
		aO = aM
		goto g
	}
	aN = aM
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2743(m, c, J)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = aN
		k = c
		l = J
		n = ab
		o = e
		p = d
		q = s
		r = 5
		goto a
	}
	goto Z
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aP
	K = bu
	L = aP
	N = base.B2i32(aP == 0)
	goto ab
ac:
	if N != 0 {
		ad = K
		goto h
	}
	if L&3 != 0 {
		ad = K
		goto h
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2743(m, c, L)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = K
		k = c
		l = L
		n = N
		o = e
		p = d
		q = s
		r = 6
		goto a
	}
	goto af
ag:
	dM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	bv = dN
	goto ah
ai:
	bw = e + 24
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ad+84))))
	dQ = int32(uint32(dP)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dQ)
	ae = e + 20
	aQ = bw
	goto aj
ak:
	af = 0
	dS = m.G1
	if dS == 2 {
		goto aV
	}
	O = d
	bx = af
	by = af
aW:
	d0 = m.G1
	if d0 == 2 {
		goto aX
	}
	aS = af
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	ag = bx
	aT = by
a0:
	ea = m.G1
	if ea == 0 {
		goto a1
	}
	A = O
	B = ag
	P = aT
	bz = af
a2:
	ee = m.G1
	if ee == 0 {
		goto a3
	}
	Q = B
	bB = bz
a4:
	eh = m.G1
	if eh == 0 {
		goto a5
	}
	ai = A
a6:
	ei = m.G1
	bC = 0
	if base.B2i32(ei == bC)|base.B2i32(aS == bC) != 0 {
		goto a7
	}
	aU = Q
a8:
	el = m.G1
	if el == 0 {
		R = aU
		goto k
	}
	bD = ai
	aV = aU
a9:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aS == 1) != 0 {
		goto ba
	}
	bF = aV
bb:
	R = bF
k:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	bG = R
bd:
	aW = bG
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	bH = aW
bg:
	aj = bH
d:
	et = m.G1
	if et == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		j = ae
		k = c
		l = aQ
		n = N
		o = e
		p = d
		q = s
		r = 7
		goto a
	}
	aY = bL
	goto al
aV:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	O = dX
	bx = dY
	by = dZ
	goto aW
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bK
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = P
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bL = 0
	goto l
aX:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aS = d6
	goto aY
aZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ag = 0
	aT = d9 & 128
	goto a0
a1:
	if aT != 0 {
		aj = ag
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O+8)))
	eb = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ag
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	A = ed
	B = ec
	P = ah
	bz = eb
	goto a2
a3:
	if A != 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(B)))
		Q = bA
		bB = base.B2i32(bA == A)
		goto a4
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(B+84))))
	if ef&31 == 0 {
		aW = B
		goto be
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B+36)))
	R = eg
	goto k
a5:
	if bB != 0 {
		bD = A
		aV = Q
		goto a9
	}
	ai = (A - Q) >> 2
	goto a6
a7:
	m.StepsLeft = b - 1
	ej = Fn3949(m, P, ai)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bI = ai
		bJ = Q
		bK = 0
		goto m
	}
	aU = ej
	goto a8
ba:
	m.StepsLeft = b - 1
	en = Fn3948(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eo = m.G1
	if eo == bE {
		bI = bD
		bJ = aV
		bK = bE
		goto m
	}
	bF = en
	goto bb
bc:
	if R != 0 {
		aj = R
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bG = eq
	goto bd
bf:
	es = *(*int32)(unsafe.Add(a, uint32(aW+36)))
	bH = es
	goto bg
bh:
	bL = aj
	goto l
am:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY
	m.StepsLeft = b
	return c
ao:
	eG = *(*int32)(unsafe.Add(a, _consts[32]))
	ak = eG
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16818221, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = ak
		k = aZ
		l = a0
		n = a1
		o = a2
		p = d
		q = a3
		r = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eL = *(*int32)(unsafe.Add(a, _consts[32]))
	a4 = eL
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, a4, 16923267, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = a4
		k = am
		l = an
		n = ao
		o = ap
		p = aq
		q = ar
		r = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bQ, bR, bS, bT, bU, j, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var s, e, al, f, Q, am, t, aG, aH, b4, b5, b6, b7, b8, b9, ca int32
	var u, cb, cc, g, R, cd, aI, an, aJ, ce, aK, cf, aL, aM, aN, S int32
	var D, v, ao, o, cg, aO, aP, aQ, E, k, T, ch, ci, aR, d, i int32
	var cj, aS, ck, cl, cm, p, l, cn, U, co, cp, cq, V, cr, aT, cs int32
	var ct, cu, cv, cw, cx, cy, q, cz, cA, cB, cC, cD, cE, cF, aU, cG int32
	var aV, cH, cI, cJ, aW, cK, cL, aX, aY, cM, cN, cO, cP, cQ, cR, aZ int32
	var cS, cT, cU, cV, cW, a0, a1, cX, c, cY, a2, a3, cZ, W, c0, ap int32
	var c1, aq, r, a4, a5, X, a6, a7, F, a8, a9, c2, c3, ba, c4, c5 int32
	var c6, bb, c7, bc, Y, c8, ar, c9, da, as, at, bd, be, bf, bg, bh int32
	var bi, bj, bk, w, x, y, h, z, A, db, bl, au, bm, bn, bo, B int32
	var bp, bq, av, br, bs, bt, aw, bu, bv, Z, aa, ab, C, ax, ay, dc int32
	var dd, az, de, df, dg, ac, ad, bw, ae, aA, aB, af, aC, dh, ag, di int32
	var dj, dk, aD, dl, bx, by, bz, bA, aE, bB, bC, bD, dm, bE, dn, do int32
	var dp, dq, dr, ds, dt, bF, du, dv, dw, dx, dy, dz, dA, bG, dB, dC int32
	var bH, bI, aF, dD, bJ, bK, dE, dF, dG, dH, dI, dJ, dK, bL, dL, dM int32
	var dN, dO, dP, dQ, dR, ah, dS, bM, ai, dT, G, H, I, J, K, L int32
	var N, O, P, dU, dV, dW, dX, dY, dZ, n, d0, d1, d2 int32
	var bN, bO, bP, aj int64
	ak = 0
	bQ = m.G1
	if bQ == 2 {
		goto g
	}
	s = l0
	e = l1
	al = l2
	f = l3
	Q = l4
	am = l5
	t = l6
	aG = ak
	aH = ak
h:
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	u = ak
j:
	cb = m.G1
	if cb == 0 {
		goto k
	}
	S = al
	D = Q
	v = am
	ao = aG
	o = aH
l:
	cg = m.G1
	if cg == 0 {
		goto m
	}
	E = S
	k = D
	T = ao
	bP = 0
n:
	ch = m.G1
	if ch == 0 {
		goto o
	}
	d = E
	i = T
p:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(u == aS) != 0 {
		goto q
	}
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
	p = v
	l = t
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	U = s
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	V = U
x:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	c = V
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	bf = c
	bg = e
	bh = k
	bi = p
	bj = l
	bk = i
B:
	w = bf
	x = bg
	y = bh
	h = bi
	z = bj
	A = bk
a:
	db = m.G1
	if db == 0 {
		goto C
	}
	Z = w
	aa = x
	ab = y
	C = h
	ax = z
	ay = A
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	az = f
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(u == 2) != 0 {
		goto G
	}
H:
	dg = m.G1
	if dg == 0 {
		goto I
	}
	ac = Z
	ad = aa
	bw = d
	ae = az
	aA = ab
	aB = C
	af = ax
	aC = ay
J:
	dh = m.G1
	if dh != 0 {
		goto K
	}
	ag = o + 20
L:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(u == 3) != 0 {
		goto M
	}
	aD = aA
N:
	dl = m.G1
	if dl == 0 {
		ai = aD
		goto c
	}
	bx = ac
	by = ad
	bz = ag
	bA = ae
	aE = aD
	bB = aB
	bC = af
	bD = aC
O:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(u == 4) != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	ah = aE
d:
	dS = m.G1
	if dS != 0 {
		goto S
	}
	bM = 0
T:
	ai = bM
c:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 36
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	s = bV
	e = bW
	al = bX
	f = bY
	Q = bZ
	am = b0
	t = b1
	aG = b3
	aH = b2
	goto h
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = P
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = O
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 36
	m.StepsLeft = b
	return 0
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	u = ca
	goto j
k:
	cc = m.G0
	g = cc - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = al
	R = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 10
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	cd = int32(uint32(Q)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = 303130
	aI = 4
	an = *(*int32)(unsafe.Add(a, uint32(e+aI)))
	aJ = 8
	ce = *(*int32)(unsafe.Add(a, uint32(an+aJ)))
	aK = 2
	cf = *(*int32)(unsafe.Add(a, uint32(an+aI)))
	aL = 28
	aM = ce<<(uint(aK)%32) + f + cf<<(uint(aK)%32) + aL
	aN = *(*int32)(unsafe.Add(a, uint32(s+aJ)))
	S = base.B2i32(uint32(aN-aL) <= uint32(aM))
	D = an
	v = aN
	ao = aM
	o = g
	goto l
m:
	if S != 0 {
		bx = s
		by = e
		bz = S
		bA = f
		aE = D
		bB = v
		bC = t
		bD = ao
		goto O
	}
	bN = *(*int64)(unsafe.Add(a, uint32(D+16)))
	aO = base.I32_wrap_i64(bN)
	bO = bN & 1
	if bO == 0 {
		goto V
	}
	aP = D + 17
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	E = aO
	k = aQ
	T = aQ & 24958
	bP = bO
	goto n
V:
	aP = aO
	goto W
o:
	if T != 0 {
		ac = s
		ad = e
		bw = E
		ae = f
		aA = k
		aB = v
		af = t
		aC = T
		goto J
	}
	if base.I32_wrap_i64(bP) == 0 {
		goto X
	}
	aR = int32(uint32(E) >> 24)
Y:
	d = aR
	i = o + 20
	goto p
X:
	ci = *(*int32)(unsafe.Add(a, uint32(E+8)))
	aR = ci
	goto Y
q:
	m.StepsLeft = b - 1
	Fn7180(m, v, i, o, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = s
		H = e
		I = d
		J = f
		K = k
		L = v
		N = t
		O = i
		P = 0
		goto b
	}
	goto r
s:
	cm = *(*int32)(unsafe.Add(a, uint32(o)+36))
	p = cm
	l = base.B2i32(t == 0)
	goto t
u:
	if l != 0 {
		Z = s
		aa = e
		ab = k
		C = p
		ax = l
		ay = i
		goto D
	}
	U = base.B2i32(k&129 != 1)
	goto v
w:
	if U != 0 {
		w = U
		x = e
		y = k
		h = p
		z = l
		A = i
		goto a
	}
	cp = base.B2i32(p != 1)
	if p != 1 {
		w = cp
		x = e
		y = k
		h = p
		z = l
		A = i
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	V = cq
	goto x
y:
	aT = 0
	cs = m.G1
	if cs == 2 {
		goto Z
	}
	q = V
aa:
	cz = m.G1
	if cz == 2 {
		goto ab
	}
	aU = aT
ac:
	cG = m.G1
	if cG != 0 {
		goto ad
	}
	aV = base.B2i32(q == 0)
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
ag:
	cJ = m.G1
	aW = 0
	if base.B2i32(cJ == aW)|base.B2i32(aU == aW) != 0 {
		goto ah
	}
	aX = q
ai:
	aY = aX
aj:
	cM = m.G1
	if cM == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	cX = m.G1
	if cX == a1 {
		G = V
		H = e
		I = d
		J = f
		K = k
		L = p
		N = l
		O = i
		P = a1
		goto b
	}
	c = a0
	goto z
Z:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	q = cy
	goto aa
al:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aZ
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aZ
	a0 = 0
	goto e
ab:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aU = cF
	goto ac
ad:
	aV = aT
	goto ae
af:
	if aV != 0 {
		goto f
	}
	if q&3 != 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if cI&31 == 7 {
		aY = q
		goto aj
	}
f:
	goto ag
ah:
	m.StepsLeft = b - 1
	cK = Fn4370(m, q, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto al
	}
	aX = cK
	goto ai
ak:
	a0 = aY
	goto e
A:
	a2 = base.B2i32(c != 2)
	if a2 == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&8192 != 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = cZ
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	if ap&1 == 0 {
		goto ap
	}
	aq = int32(uint32(ap) >> 24)
aq:
	if W < aq {
		goto ar
	}
	r = aq
as:
	a4 = 0
	a5 = base.B2i32(a4 < r)
	if a5 == a4 {
		goto at
	}
	X = c + 12
	a6 = 0
	if r != 1 {
		goto au
	}
	ar = a6
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c9&32 == 0 {
		goto aw
	}
	as = X
ax:
	at = ar << 2
	bd = at + f
	be = *(*int32)(unsafe.Add(a, uint32(at+as)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = bd
	bg = be
	bh = at
	bi = r
	bj = ar
	bk = as
	goto B
am:
	w = c
	x = e
	y = a2
	h = 1
	z = l
	A = i
	goto a
an:
	W = int32(uint32(a3)>>15) & 127
	goto ao
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	aq = c1
	goto aq
ar:
	r = W
	goto as
at:
	w = c
	x = a5
	y = W
	h = 0
	z = l
	A = i
	goto a
au:
	a7 = c + 20
	F = 4
	a8 = a6
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = f + F
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c2&32 != 0 {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ba = c3
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+F-4)))
	*(*int32)(unsafe.Add(a, uint32(a9-4))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c5&32 != 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	bb = c6
aC:
	c7 = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7
	bc = F + 8
	Y = a8 + 2
	if r&2147483646 != Y {
		F = bc
		a8 = Y
		goto ay
	}
	c8 = base.B2i32(r&1 == 0)
	if r&1 == 0 {
		w = c
		x = c8
		y = bc
		h = r
		z = Y
		A = X
		goto a
	}
	ar = Y
	goto av
az:
	ba = X
	goto aA
aB:
	bb = X
	goto aC
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	as = da
	goto ax
C:
	bl = 0
	if d <= h {
		ai = bl
		goto c
	}
	au = d - h
	if au <= 0 {
		ai = bl
		goto c
	}
	bm = au & 7
	bn = 0
	if uint32(h-d) <= 4294967288 {
		goto aD
	}
	br = bn
aE:
	bs = 2
	bt = bm
	aw = f + (br<<(uint(bs)%32) + h<<(uint(bs)%32))
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2
	bu = aw + 4
	bv = bt - 1
	if bv != 0 {
		bt = bv
		aw = bu
		goto aF
	}
	ah = bu
	goto d
aD:
	bo = bn
	B = f + h<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 8589934594
	*(*int64)(unsafe.Add(a, uint32(B))) = aj
	*(*int64)(unsafe.Add(a, uint32(B+24))) = aj
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aj
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(B+bp))) = aj
	bq = B + 32
	av = bo + bp
	if au&2147483640 != av {
		bo = av
		B = bq
		goto aG
	}
	if bm == 0 {
		ah = bq
		goto d
	}
	br = av
	goto aE
E:
	dd = base.B2i32(d == C)
	if d == C {
		ah = ab
		goto d
	}
	az = dd
	goto F
G:
	m.StepsLeft = b - 1
	Fn7210(m, Z, aa, 0, C, d, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		G = Z
		H = aa
		I = d
		J = az
		K = ab
		L = C
		N = ax
		O = ay
		P = 2
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ag = bw
	goto L
M:
	m.StepsLeft = b - 1
	dj = Fn7214(m, ac, ad, ag, o, ae, af)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		G = ac
		H = ad
		I = ag
		J = ae
		K = aA
		L = aB
		N = af
		O = aC
		P = 3
		goto b
	}
	aD = dj
	goto N
P:
	bE = 0
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	bF = bE
aI:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	bG = bE
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
	aF = bF
aM:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(bG == bJ) != 0 {
		goto aN
	}
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
aQ:
	dQ = m.G1
	if dQ == 1 {
		G = bx
		H = by
		I = bz
		J = bA
		K = aE
		L = bB
		N = bC
		O = bD
		P = 4
		goto b
	}
	goto Q
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bF = dt
	goto aI
aR:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bL
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aF
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bL
	goto aQ
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bG = dA
	goto aK
aL:
	dC = m.G0
	bH = dC - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	aF = bI
	goto aM
aN:
	bK = 1
	m.StepsLeft = b - 1
	Fn6871(m, aF, bK)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bK {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bM = ah
	goto T
U:
	m.G0 = o + 48
	m.StepsLeft = b
	return ai
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var b, k, e, h, T, aj, ak, z, A, ba, bb, bc, bd, be, bf, bg int32
	var p, bh, al, am, U, d, bi, an, ao, bj, bk, q, bl, B, bm, bn int32
	var bo, C, D, E, F, bp, ap, bq, V, W, G, H, br, aq, bs, bt int32
	var r, bu, I, bv, bw, bx, J, K, L, N, by, bz, ar, as, at, au int32
	var bA, av, aw, ax, O, ay, az, X, bB, bC, aA, bD, aB, P, aC, aD int32
	var aE, bE, bF, bG, bH, aF, Y, aG, aH, bI, aI, aJ, bJ, Q, Z, aa int32
	var ab, aK, aL, bK, bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, ac, aM, ad, ae, R, af, ag, ah, bY, bZ, b0, b1, b2, b3 int32
	var b4, aN, b5, aO, o, aP, b6, b7, ai, aQ, aR, S, b8, aS, b9, ca int32
	var aT, i, cb, cc, cd, ce, cf, cg, ch, ci, n, cj, ck, cl, aU, cm int32
	var aV, cn, s, t, u, v, w, x, y, co, cp, cq, cr, cs, ct, j int32
	var cu, cv, cw int32
	var cx, cy, cz, cA int64
	f = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	b = l0
	k = l1
	e = l2
	h = l3
	T = f
	aj = f
	ak = f
	z = f
	A = f
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	p = f
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	U = aj
	d = ak
l:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(p == an) != 0 {
		goto m
	}
	q = T
n:
	bl = m.G1
	if bl != 0 {
		goto o
	}
	B = base.B2i32(q == 0)
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	C = q
	D = B
	E = z
	F = A
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	V = C
	W = D
	G = E
	H = F
u:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	r = V
w:
	bu = m.G1
	if bu != 0 {
		goto x
	}
	I = base.B2i32(r == 0)
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	J = r
	K = I
	L = G
	N = H
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	ar = J
	as = K
	at = L
	au = N
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	Q = b
	Z = e
	aa = ar
	ab = as
	aK = at
	aL = au
F:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
	aV = Q
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = a1
	k = a9
	e = a2
	h = a3
	T = a4
	aj = a5
	ak = a6
	z = a7
	A = a8
	goto h
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = y
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = x
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 36
	m.StepsLeft = c
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto j
k:
	al = m.G0
	am = al - 32
	m.G0 = am
	U = al
	d = am
	goto l
m:
	ao = 1
	m.StepsLeft = c - 1
	bj = Fn7732(m, b, k, ao)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == ao {
		s = b
		t = e
		u = T
		v = U
		w = z
		x = A
		y = 0
		goto a
	}
	q = bj
	goto n
o:
	B = U
	goto p
q:
	if B != 0 {
		V = q
		W = B
		G = z
		H = A
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bo
	D = b + 4
	E = bn
	F = b + 276
	goto r
s:
	m.StepsLeft = c - 1
	Fn7497(m, D, F, E, C, 295)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bq = m.G1
	if bq == ap {
		s = b
		t = e
		u = C
		v = D
		w = E
		x = F
		y = ap
		goto a
	}
	goto t
v:
	aq = 1
	m.StepsLeft = c - 1
	bs = Fn7732(m, b, h, aq)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == aq {
		s = b
		t = e
		u = V
		v = W
		w = G
		x = H
		y = 2
		goto a
	}
	r = bs
	goto w
x:
	I = W
	goto y
z:
	if I != 0 {
		ar = r
		as = I
		at = G
		au = H
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(r+12)))
	J = bx
	K = b + 4
	L = bw
	N = b + 276
	goto A
B:
	m.StepsLeft = c - 1
	Fn7497(m, K, N, L, J, 295)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		s = b
		t = e
		u = J
		v = K
		w = L
		x = N
		y = 3
		goto a
	}
	goto C
E:
	av = 4
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw == 161 {
		goto J
	}
	ax = 0
K:
	if aw == 48 {
		goto L
	}
	O = ax
M:
	if k == 0 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ay == 108 {
		goto b
	}
	if ay != 83 {
		aA = O
		goto c
	}
b:
	if h == 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if az == 108 {
		goto d
	}
	if az != 83 {
		X = O
		goto N
	}
d:
	X = O | 2
N:
	if k != 0 {
		aA = X
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aB = X
	P = bB - bC
O:
	if h == 0 {
		goto P
	}
	aE = 8
	bE = *(*int32)(unsafe.Add(a, uint32(e+aE)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+aE)))
	aF = bF
	Y = bE
	aG = bG + bH
Q:
	aH = b + 28
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bI + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG - P
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y - aJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ - aF
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cy
	Q = bJ
	Z = d + 8
	aa = aB
	ab = aI
	aK = P
	aL = Y
	goto F
J:
	ax = av
	goto K
L:
	O = av
	goto M
c:
	bD = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aB = aA
	P = bD
	goto O
P:
	aC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aF = aD
	Y = aC
	aG = aC - aD
	goto Q
G:
	bL = m.G1
	if bL == 2 {
		goto R
	}
	ac = d
	aM = f
	ad = k
	ae = h
	R = Q
	af = ab
	ag = aa
	ah = Z
S:
	bY = m.G1
	if bY == 2 {
		goto T
	}
	aN = f
U:
	b5 = m.G1
	if b5 == 0 {
		goto V
	}
	o = aM
	aP = f
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
Y:
	b8 = m.G1
	aS = 0
	if base.B2i32(b8 == aS)|base.B2i32(aN == aS) != 0 {
		goto Z
	}
	aT = o
aa:
	i = aT
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		s = Q
		t = Z
		u = aa
		v = ab
		w = aK
		x = aL
		y = 4
		goto a
	}
	aV = aU
	goto H
R:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 32
	bP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ac = bX
	aM = bV
	ad = bT
	ae = bU
	R = bQ
	af = bW
	ag = bR
	ah = bS
	goto S
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
	aU = 0
	goto e
T:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aN = b4
	goto U
V:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	o = aO
	aP = base.B2i32(aO == 0)
	goto W
X:
	if aP != 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aQ = b7 - ai
	aR = o + ai
	S = (-12 - aR) & 3
	if uint32(aQ) < uint32(S) {
		goto f
	}
	if !(uint32(aQ-S) < 32) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = S + ai + 32
		i = S + (aR + 12)
		goto ab
	}
f:
	goto Y
Z:
	m.StepsLeft = c - 1
	b9 = Fn7452(m, R, 32, 4)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ad
	}
	aT = b9
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ag)
	cc = 123
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cc)
	cz = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cA
	aU = i
	goto e
I:
	m.G0 = d + 32
	m.StepsLeft = c
	return aV
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, b int32
	var q, h, r, y, af, ag, ah, a0, a1, a2, a3, a4, a5, a6, f, a7 int32
	var a8, ai, a9, aj, ak, ba, z, d, X, bb, al, bc, am, bd, be, bf int32
	var an, ao, bg, ap, A, p, s, t, bh, bi, aq, bj, B, bk, ar, bl int32
	var bm, bn, bo, bp, C, u, D, E, F, bq, as, br, bs, bt, bu, bv int32
	var at, bw, bx, G, H, by, bz, bA, bB, bC, bD, bE, au, bF, bG, av int32
	var aw, bH, ax, bI, bJ, bK, ay, bL, az, bM, bN, bO, bP, bQ, bR, aA int32
	var bS, bT, bU, bV, bW, I, J, K, L, N, bX, bY, Y, Z, O, P int32
	var Q, bZ, aB, R, v, b0, aC, b1, b2, b3, b4, b5, b6, b7, w, S int32
	var T, U, b8, aD, b9, ca, cb, cc, cd, aE, ce, cf, V, W, cg, ch int32
	var ci, cj, ck, cl, cm, aF, cn, co, aG, aH, cp, aI, cq, cr, cs, aJ int32
	var ct, aK, cu, cv, cw, cx, cy, cz, aL, cA, cB, cC, cD, cE, aa, ab int32
	var ac, ad, ae, cF, cG, cH, cI, cJ, cK, aM, cL, i, j, k, l, n int32
	var o, cM, cN, cO, cP, cQ, cR, g, cS, cT, cU int32
	var cV, cW int64
	x = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	b = l0
	q = l1
	h = l2
	r = l3
	y = l4
	af = x
	ag = x
	ah = x
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	f = x
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	z = af
	d = ag
	X = ah
k:
	bb = m.G1
	if z != 0 {
		goto l
	}
	al = 1
m:
	if al != 0 {
		goto n
	}
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	A = r
	p = y
	s = z
	t = X
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	B = A
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = h
	u = B
	D = p
	E = s
	F = t
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	I = C
	J = u
	K = D
	L = E
	N = F
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	Y = I
	Z = J
	O = K
	P = L
	Q = N
c:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	R = Y
	v = Z
C:
	b0 = m.G1
	if R != 0 {
		goto D
	}
	aC = 1
E:
	if aC != 0 {
		goto F
	}
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	w = R
	S = O
	T = P
	U = Q
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	aa = w
	ab = v
	ac = S
	ad = T
	ae = U
M:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
O:
	cH = m.G1
	if cH == 0 {
		goto P
	}
b:
	cJ = m.G1
	if cJ == 0 {
		goto Q
	}
R:
	m.StepsLeft = c
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aS
	q = aZ
	h = aT
	r = aU
	y = aV
	af = aW
	ag = aX
	ah = aY
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = o
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = c
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto i
j:
	a8 = m.G0
	ai = a8 - 32
	m.G0 = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+188)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a9-aj)<<32 | base.I64_extend_i32_u(aj-ak)
	ba = *(*int32)(unsafe.Add(a, uint32(b+196)))
	z = base.B2i32(ba != 17)
	d = ai
	X = ak
	goto k
l:
	al = bb
	goto m
n:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(f == am) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto b
	}
	goto o
S:
	m.StepsLeft = c - 1
	Fn7641(m, b)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = h
		j = r
		k = y
		l = z
		n = X
		o = 0
		goto a
	}
	goto T
p:
	an = r & 59
	ao = *(*int32)(unsafe.Add(a, uint32(b+472)))
	bg = base.B2i32(uint32(ao) < 2)
	if uint32(ao) < 2 {
		goto U
	}
	ap = r | 4
V:
	A = ap
	p = (y + 1) & 65535
	s = an
	t = bg
	goto q
U:
	ap = an
	goto V
r:
	m.StepsLeft = c - 1
	bi = Fn7707(m, b, q, h, 17, A, p)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bj = m.G1
	if bj == aq {
		i = h
		j = A
		k = p
		l = s
		n = t
		o = aq
		goto a
	}
	B = bi
	goto s
t:
	if h != 0 {
		Y = h
		Z = B
		O = p
		P = s
		Q = t
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bl = base.B2i32(ar != 3)
	if ar != 3 {
		Y = bl
		Z = B
		O = p
		P = s
		Q = t
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+172)))
	C = bp
	u = bn
	D = d + 24
	E = bm
	F = bo
	goto u
v:
	as = 0
	br = m.G1
	if br == 2 {
		goto W
	}
	G = D
	H = F
X:
	by = m.G1
	if by == 2 {
		goto Y
	}
	au = as
Z:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto aa
	}
	av = base.B2i32(4294967125 < uint32(H-171))
ab:
	if av != 0 {
		goto ac
	}
	aw = 1
ad:
	if aw != 0 {
		goto ae
	}
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
d:
	bV = m.G1
	if bV == 1 {
		i = C
		j = u
		k = D
		l = E
		n = F
		o = 2
		goto a
	}
	goto w
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	G = bw
	H = bx
	goto X
ah:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto d
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	au = bE
	goto Z
aa:
	av = as
	goto ab
ac:
	aw = bF
	goto ad
ae:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(au == ax) != 0 {
		goto ai
	}
aj:
	bJ = m.G1
	if bJ == 0 {
		goto ak
	}
	goto af
ai:
	m.StepsLeft = c - 1
	Fn8019(m, 16945077, 16885015, 723, 16843997)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ah
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ay = H << 1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[80]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[81]))))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bL - az
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 18028208
	goto d
x:
	cV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cV
	I = u - C
	J = E - u
	K = b + 4
	L = d + 16
	N = b + 276
	goto y
z:
	m.StepsLeft = c - 1
	Fn7501(m, K, N, I, J, 90, L)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = I
		j = J
		k = K
		l = L
		n = N
		o = 3
		goto a
	}
	goto A
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b+196)))
	R = base.B2i32(aB != 17)
	v = aB
	goto C
D:
	aC = b0
	goto E
F:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	b3 = m.G1
	if b3 == 0 {
		goto b
	}
	goto G
al:
	m.StepsLeft = c - 1
	Fn7641(m, b)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		i = R
		j = v
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto am
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+200)))
	w = b7
	S = b6
	T = b5
	U = d + 24
	goto I
J:
	aD = 0
	b9 = m.G1
	if b9 == 2 {
		goto an
	}
	V = U
	W = v
ao:
	cg = m.G1
	if cg == 2 {
		goto ap
	}
	aF = aD
aq:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto ar
	}
	aG = base.B2i32(4294967125 < uint32(W-171))
as:
	if aG != 0 {
		goto at
	}
	aH = 1
au:
	if aH != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
e:
	cD = m.G1
	if cD == 1 {
		i = w
		j = v
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto K
an:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aE)))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	V = ce
	W = cf
	goto ao
ay:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = V
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = W
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	goto e
ap:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aF = cm
	goto aq
ar:
	aG = aD
	goto as
at:
	aH = cn
	goto au
av:
	cp = m.G1
	aI = 0
	if base.B2i32(cp == aI)|base.B2i32(aF == aI) != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto aB
	}
	goto aw
az:
	m.StepsLeft = c - 1
	Fn8019(m, 16945077, 16885015, 723, 16843997)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ay
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aJ = W << 1
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[81]))))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ct - aK
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 18028208
	goto e
L:
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cW
	aa = S - w
	ab = b + 4
	ac = d + 8
	ad = w - T
	ae = b + 276
	goto M
N:
	m.StepsLeft = c - 1
	Fn7501(m, ab, ae, ad, aa, 23, ac)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		i = aa
		j = ab
		k = ac
		l = ad
		n = ae
		o = 6
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = cI
	goto b
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+188)))
	cL = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int64)(unsafe.Add(a, uint32(q+28))) = base.I64_extend_i32_u(cK-aM)<<32 | base.I64_extend_i32_u(aM-cL)
	m.G0 = d + 32
	goto R
}
func Fn7801(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, cc, cd, ce, cf, cg, f, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, b, k, ax, ay, az, a5, a6, aA, I, J, aB, K, ct int32
	var cu, cv, cw, cx, cy, cz, l, cA, cB, a7, cC, V, d, cD, a8, cE int32
	var a9, cF, cG, Q, W, R, S, g, h, cH, ba, cI, bb, cJ, cK, cL int32
	var bc, bd, cM, L, aC, N, X, cN, cO, be, cP, Y, Z, aa, ab, cQ int32
	var cR, cS, cT, cU, cV, ac, cW, cX, cY, cZ, ad, aD, aE, aF, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, bf, bg, c8, c9, bh, da, db, dc, dd, de int32
	var df, dg, ae, dh, di, dj, bi, bj, dk, aG, dl, bk, bl, e, bm, aH int32
	var af, A, dm, dn, do, dp, aI, bn, dq, aJ, aK, aL, dr, ds, bo, dt int32
	var aM, du, bp, dv, bq, ag, aN, ah, aO, dw, dx, br, B, bs, bt, dy int32
	var dz, bu, bv, dA, bw, ai, C, D, dB, bx, dC, dD, dE, dF, dG, by int32
	var dH, dI, aj, T, dJ, dK, dL, dM, dN, dO, dP, bz, dQ, dR, bA, dS int32
	var dT, bB, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, bC, d4, d5, d6 int32
	var bD, d7, ak, d8, d9, O, ea, eb, bE, ec, U, ed, ee, ef, al, eg int32
	var am, an, eh, ei, aP, ao, ej, ap, ek, el, em, bF, bG, bH, E, bI int32
	var aQ, aR, aS, aT, en, bJ, eo, bK, ep, aq, eq, bL, er, es, aU, bM int32
	var ar, as, at, aV, aW, et, au, eu, ev, ew, ex, ey, F, ez, eA, eB int32
	var eC, eD, eE, eF, av, aX, aY, aZ, a0, bN, a1, eG, eH, eI, eJ, eK int32
	var eL, eM, bO, eN, bP, G, bQ, eO, eP, a2, bR, bS, aw, eQ, bT, eR int32
	var eS, bU, z, eT, eU, eV, eW, eX, eY, eZ, e0, H, e1, e2, e3, bV int32
	var e4, a3, e5, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, e6, b7 int32
	var e7, e8, e9, fa, fb, fc, fd, b8, fe, ff, fg, fh, fi, fj, fk, b9 int32
	var fl, fm, P, a4, fn, ca, fo, fp, fq, fr, fs, ft, fu, fv, cb, fw int32
	var fx, fy, fz, fA, fB, fC, n, o, p, q, r, s, t, u, v, w int32
	var x, y, fD, fE, fF, fG, fH, fI, i, fJ, fK, fL int32
	var fM, fN, fO, fP int64
	_ = fo
	j = 0
	cc = m.G1
	if cc == 2 {
		goto g
	}
	b = l0
	k = l1
	ax = j
	ay = j
	az = j
	a5 = j
	a6 = j
	aA = j
	I = j
	J = j
	aB = j
	K = j
h:
	ct = m.G1
	if ct == 2 {
		goto i
	}
	l = j
j:
	cA = m.G1
	if cA == 0 {
		goto k
	}
	V = a5
	d = a6
l:
	cD = m.G1
	if cD == 0 {
		goto m
	}
	Q = ax
	W = ay
	R = az
	S = V
	g = aA
	h = aB
n:
	cH = m.G1
	if Q != 0 {
		goto o
	}
	ba = 1
p:
	if ba != 0 {
		goto q
	}
	bG = k
	bH = Q
	E = W
	bI = R
	aQ = S
	aR = I
	aS = J
	aT = K
r:
	en = m.G1
	if en == 0 {
		goto s
	}
	ar = b
	as = bG
	at = bH
	aV = bI
	aW = g
t:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 7) != 0 {
		goto u
	}
	a3 = ar
v:
	e5 = m.G1
	if e5 == 0 {
		goto w
	}
	bW = a3
	bX = as
	bY = at
	bZ = E
	b0 = aV
	b1 = aQ
	b2 = aW
	b3 = aR
	b4 = aS
	b5 = h
	b6 = aT
x:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(l == 8) != 0 {
		goto y
	}
z:
	fC = m.G1
	if fC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 48
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	co = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ch
	k = cs
	ax = ci
	ay = cj
	az = ck
	a5 = cl
	a6 = cm
	aA = cn
	I = co
	J = cp
	aB = cq
	K = cr
	goto h
a:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = y
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = x
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 48
	m.StepsLeft = c
	return 0
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	l = cz
	goto j
k:
	cB = m.G0
	a7 = cB - 32
	m.G0 = a7
	cC = *(*int32)(unsafe.Add(a, uint32(b+184)))
	V = base.B2i32(cC != 165)
	d = a7
	goto l
m:
	if V != 0 {
		bW = b
		bX = k
		bY = ax
		bZ = ay
		b0 = az
		b1 = V
		b2 = aA
		b3 = I
		b4 = J
		b5 = aB
		b6 = K
		goto x
	}
	a8 = b + 192
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = b + 188
	cF = *(*int32)(unsafe.Add(a, uint32(a9)))
	cG = *(*int32)(unsafe.Add(a, uint32(b+196)))
	Q = base.B2i32(cG != 69)
	W = 0
	R = a8
	S = a9
	g = cF
	h = cE
	goto n
o:
	ba = cH
	goto p
q:
	cI = m.G1
	bb = 0
	if base.B2i32(cI == bb)|base.B2i32(l == bb) != 0 {
		goto B
	}
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	L = Q
	aC = W
	N = R
	X = S
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	Y = aC
	Z = I
	aa = J
	ab = K
G:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 1) != 0 {
		goto H
	}
	aG = Y
I:
	dl = m.G1
	if dl == 0 {
		goto J
	}
	bl = Z
K:
	e = aG
	bm = X
	aH = bl
	af = aa
	A = ab
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	aJ = L
	aK = N
	aL = bm
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	ag = aJ
	aN = aK
	ah = aL
	aO = aH
P:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 2) != 0 {
		goto Q
	}
R:
	br = ag
	B = aN
	bs = ah
	bt = aO
S:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	ai = br
	C = bs
	D = bt
U:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(l == 3) != 0 {
		goto V
	}
	ak = ai
W:
	d8 = m.G1
	if d8 == 0 {
		goto X
	}
	O = af
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	U = ak
aa:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(l == 4) != 0 {
		goto ab
	}
	al = k
ac:
	eg = m.G1
	if eg == 0 {
		goto ad
	}
	am = al
	an = U
ae:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(l == 5) != 0 {
		goto af
	}
ag:
	aP = am
	ao = an
b:
	ej = m.G1
	if ej != 0 {
		goto ah
	}
	ap = d + 24
ai:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 6) != 0 {
		goto aj
	}
	bF = e
ak:
	bG = ap
	bH = ao
	E = bF
	bI = B
	aQ = C
	aR = D
	aS = O
	aT = A
	goto r
B:
	m.StepsLeft = c - 1
	Fn7641(m, b)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		n = b
		o = k
		p = Q
		q = W
		r = R
		s = S
		t = g
		u = I
		v = J
		w = h
		x = K
		y = 0
		goto a
	}
	goto C
D:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	bd = b + 32
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	L = cL
	aC = base.B2i32(bc != cM)
	N = bc
	X = bd
	goto E
F:
	if aC != 0 {
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cO == L {
		be = b + 40
		cP = *(*int32)(unsafe.Add(a, uint32(be)))
		e = cP
		bm = be
		aH = I
		af = J
		A = K
		goto L
	}
al:
	Y = b + 4
	Z = b + 40
	aa = b + 364
	ab = L - N
	goto G
H:
	cR = m.G1
	if cR == 2 {
		goto am
	}
	ad = Y
	aD = aa
	aE = N
	aF = ab
an:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto ao
	}
	bf = 0
ap:
	if base.B2i32(c0 == 0)|base.B2i32(bf == 0) != 0 {
		goto aq
	}
	bh = ad
ar:
	da = m.G1
	if da == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = 1
	dk = m.G1
	if dk == bj {
		n = b
		o = k
		p = L
		q = Y
		r = N
		s = X
		t = g
		u = Z
		v = aa
		w = h
		x = ab
		y = bj
		goto a
	}
	aG = bi
	goto I
am:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = cW
	aD = cX
	aE = cY
	aF = cZ
	goto an
at:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bg
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aF
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	bi = 0
	goto c
ao:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bf = c7
	goto ap
aq:
	bg = 0
	m.StepsLeft = c - 1
	c8 = Fn7491(m, ad, aD, aE, aF, bg)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto at
	}
	bh = c8
	goto ar
as:
	bi = bh
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG
	bk = b + 36
	*(*int32)(unsafe.Add(a, uint32(bk))) = L
	*(*int32)(unsafe.Add(a, uint32(X))) = N
	bl = bk
	goto K
M:
	dn = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(e) < uint32(dn) {
		goto au
	}
	aI = 0
av:
	bn = *(*int32)(unsafe.Add(a, uint32(b+288)))
	dq = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	aJ = bn
	aK = aI
	aL = base.B2i32(uint32(aI) < uint32(dq))
	goto N
au:
	do = *(*int32)(unsafe.Add(a, uint32(b+304)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+e<<2)))
	aI = dp
	goto av
O:
	if aL == 0 {
		goto aw
	}
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(b+188)))
	dv = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bq = *(*int32)(unsafe.Add(a, uint32(b+192)))
	ag = bq - bp
	aN = 0
	ah = bp - dv
	aO = bq
	goto P
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+292)))
	dt = *(*int32)(unsafe.Add(a, uint32(bo+aK*24+16)))
	aM = ds - dt
	du = base.B2i32(aM != -1)
	if aM != -1 {
		br = bo
		B = aM
		bs = du
		bt = aH
		goto S
	}
	goto ax
Q:
	m.StepsLeft = c - 1
	Fn7634(m, b, e, ah, ag, 0)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		n = b
		o = k
		p = ag
		q = e
		r = aN
		s = ah
		t = g
		u = aO
		v = af
		w = h
		x = A
		y = 2
		goto a
	}
	goto R
T:
	dz = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bv = dz - bu
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bv
	dA = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bw = bu - dA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	ai = b + 364
	C = bv
	D = bw
	goto U
V:
	bx = 0
	dC = m.G1
	if dC == 2 {
		goto ay
	}
	aj = ai
	T = e
az:
	dJ = m.G1
	if dJ == 2 {
		goto aA
	}
	bz = bx
aB:
	dQ = m.G1
	dR = m.G1
	if dR != 0 {
		goto aC
	}
	bA = base.B2i32(T == 0)
aD:
	if dQ|bA == 0 {
		goto aE
	}
aF:
	dT = m.G1
	bB = 0
	if base.B2i32(dT == bB)|base.B2i32(bz == bB) != 0 {
		goto aG
	}
aH:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
aJ:
	dW = m.G1
	if dW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d7 = m.G1
	if d7 == 1 {
		n = b
		o = k
		p = ai
		q = e
		r = B
		s = C
		t = g
		u = D
		v = af
		w = h
		x = A
		y = 3
		goto a
	}
	ak = bD
	goto W
ay:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(by)))
	dI = *(*int32)(unsafe.Add(a, uint32(by)+4))
	aj = dH
	T = dI
	goto az
aL:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = T
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bD = 0
	goto d
aA:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bz = dP
	goto aB
aC:
	bA = bx
	goto aD
aE:
	dS = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if uint32(T) <= uint32(dS) {
		goto aJ
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn8019(m, 16848173, 16885245, 310, 16790878)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aL
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	bD = dX + T<<3 - 8
	goto d
X:
	d9 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	O = base.B2i32(d9 == 0)
	goto Y
Z:
	if O == 0 {
		goto aM
	}
aN:
	U = b + 16
	goto aa
aM:
	eb = *(*int32)(unsafe.Add(a, uint32(ak)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = base.B2i32(bE == 95)
	if bE == 95 {
		aP = k
		ao = ec
		goto b
	}
	goto aN
ab:
	m.StepsLeft = c - 1
	ee = Fn7487(m, U, k, e)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		n = b
		o = k
		p = U
		q = e
		r = B
		s = C
		t = g
		u = D
		v = O
		w = h
		x = A
		y = 4
		goto a
	}
	al = ee
	goto ac
ad:
	if al != 0 {
		aP = al
		ao = U
		goto b
	}
	am = b + 4
	an = b + 276
	goto ae
af:
	m.StepsLeft = c - 1
	Fn7497(m, am, an, D, C, 221)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		n = b
		o = am
		p = an
		q = e
		r = B
		s = C
		t = g
		u = D
		v = O
		w = h
		x = A
		y = 5
		goto a
	}
	goto ag
ah:
	ap = aP
	goto ai
aj:
	m.StepsLeft = c - 1
	el = Fn7742(m, b, ap, e, B)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		n = b
		o = ap
		p = ao
		q = e
		r = B
		s = C
		t = g
		u = D
		v = O
		w = h
		x = A
		y = 6
		goto a
	}
	bF = el
	goto ak
s:
	bJ = b + 28
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = eo + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	ep = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aq = g - ep
	eq = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 0 {
		goto aO
	}
	er = *(*int32)(unsafe.Add(a, uint32(E+12)))
	es = *(*int32)(unsafe.Add(a, uint32(E+8)))
	aU = h - g
	bM = er + (es - aq)
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	fM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fN
	ar = eq
	as = d + 8
	at = bK
	aV = aq
	aW = aU
	goto t
aO:
	bL = h - g
	aU = bL
	bM = bL
	goto aP
u:
	au = 0
	eu = m.G1
	if eu == 2 {
		goto aQ
	}
	av = ar
	aX = at
	aY = as
	aZ = d
	a0 = E
	bN = au
	a1 = au
aR:
	eG = m.G1
	if eG == 2 {
		goto aS
	}
	bO = au
aT:
	eN = m.G1
	if eN == 0 {
		goto aU
	}
	G = bN
	bQ = au
aV:
	eO = m.G1
	if eO == 0 {
		goto aW
	}
aX:
	eQ = m.G1
	bT = 0
	if base.B2i32(eQ == bT)|base.B2i32(bO == bT) != 0 {
		goto aY
	}
	bU = G
aZ:
	z = bU
a0:
	eT = m.G1
	if eT == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e4 = m.G1
	if e4 == 1 {
		n = ar
		o = as
		p = at
		q = E
		r = aV
		s = aQ
		t = aW
		u = aR
		v = aS
		w = h
		x = aT
		y = 7
		goto a
	}
	a3 = bV
	goto v
aQ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 28
	ey = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	av = ez
	aX = eF
	aY = eB
	aZ = eC
	a0 = eD
	bN = eE
	a1 = eA
	goto aR
a2:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = G
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	bV = 0
	goto e
aS:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bO = eM
	goto aT
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	G = bP
	bQ = base.B2i32(bP == 0)
	goto aV
aW:
	if bQ != 0 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bR = eP - a2
	bS = G + a2
	aw = (-12 - bS) & 3
	if uint32(bR) < uint32(aw) {
		goto f
	}
	if !(uint32(bR-aw) < 28) {
		*(*int32)(unsafe.Add(a, uint32(G+8))) = aw + a2 + 28
		z = aw + (bS + 12)
		goto a0
	}
f:
	goto aX
aY:
	m.StepsLeft = c - 1
	eR = Fn7452(m, av, 28, 4)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto a2
	}
	bU = eR
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(a1)
	eU = 140
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eU)
	fO = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fP
	bV = z
	goto e
w:
	m.G0 = d + 32
	m.StepsLeft = c
	return a3
y:
	b7 = 0
	e7 = m.G1
	if e7 == 2 {
		goto a3
	}
	b8 = b7
a4:
	fe = m.G1
	if fe == 2 {
		goto a5
	}
	b9 = b7
a6:
	fl = m.G1
	if fl == 0 {
		goto a7
	}
	a4 = b8
a8:
	fn = m.G1
	ca = 0
	if base.B2i32(fn == ca)|base.B2i32(b9 == ca) != 0 {
		goto a9
	}
ba:
	fq = m.G1
	if fq == 0 {
		goto bb
	}
bc:
	fB = m.G1
	if fB == 1 {
		n = bW
		o = bX
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = b3
		v = b4
		w = b5
		x = b6
		y = 8
		goto a
	}
	goto z
a3:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	b8 = fd
	goto a4
bd:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + cb
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = a4
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cb
	goto bc
a5:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b9 = fk
	goto a6
a7:
	fm = m.G0
	P = fm - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 17555
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16785597
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(P))) = 16896280
	a4 = P
	goto a8
a9:
	m.StepsLeft = c - 1
	fo = Fn8087(m, 18620688, 16972695, a4)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bd
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7903(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cN, cO, cP, cQ, cR, u, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, T, a9, U, ba, V, bb, az, W, bc, X, Y, c3, c4, c5 int32
	var c6, c7, c8, c9, e, da, bd, be, bf, db, dc, Z, aa, x, A, ab int32
	var dd, bg, bh, de, df, dg, dh, di, bi, dj, dk, ac, bj, dl, aA, dm int32
	var dn, do, dp, dq, dr, ds, dt, bk, du, dv, aB, dw, bl, bm, bn, dx int32
	var dy, bo, dz, dA, dB, dC, dD, dE, bp, dF, dG, dH, bq, dI, aC, dJ int32
	var br, dK, aD, c, dL, B, dM, dN, dO, dP, dQ, E, dR, dS, dT, dU int32
	var dV, bs, bt, bu, aE, ad, dW, dX, dY, dZ, d0, d1, d2, ae, d3, d4 int32
	var bv, d5, d6, F, af, ag, d7, bw, d8, bx, d9, ea, aF, eb, ah, ec int32
	var by, ai, ed, ee, bz, ef, G, eg, bA, bB, aG, aH, eh, ei, ej, bC int32
	var ek, bD, el, aI, aJ, aK, aL, em, en, eo, ep, eq, er, H, es, et int32
	var eu, bE, bF, ev, f, ew, bG, g, bH, bI, C, d, z, ex, bJ, bK int32
	var bL, ey, bM, aj, aM, ez, bN, eA, eB, bO, ak, aN, bP, bQ, eC, al int32
	var eD, h, I, eE, bR, eF, eG, eH, aO, eI, am, eJ, eK, eL, eM, eN int32
	var eO, bS, eP, eQ, an, aP, eR, eS, eT, eU, eV, eW, eX, eY, bT, eZ int32
	var e0, bU, e1, e2, e3, e4, e5, e6, e7, bV, e8, e9, fa, bW, fb, ao int32
	var fc, bX, fd, fe, ff, fg, fh, bY, fi, fj, J, bZ, fk, fl, fm, fn int32
	var fo, fp, fq, b0, fr, fs, aQ, ft, b1, fu, fv, b2, fw, fx, fy, fz int32
	var fA, fB, fC, b3, fD, fE, fF, b4, fG, y, fH, fI, ap, fJ, fK, fL int32
	var fM, fN, fO, b5, fP, fQ, K, L, fR, fS, fT, fU, fV, fW, fX, aR int32
	var fY, b6, fZ, b7, b8, f0, f1, aS, f2, aq, f3, f4, aT, f5, f6, b9 int32
	var f7, ca, f8, cb, cc, cd, f9, ga, gb, gc, gd, ge, ce, gf, gg, gh int32
	var aU, gi, cf, gj, cg, gk, N, s, gl, ch, gm, gn, gp, ci, cj, gq int32
	var gr, gs, O, gt, ck, gu, gv, gw, aV, gx, ar, gy, gz, gA, gB, gC int32
	var gD, cl, gE, gF, as, aW, gG, gH, gI, gJ, gK, gL, gM, gN, cm, gO int32
	var gP, cn, gQ, gR, gS, gT, gU, gV, gW, co, gX, gY, gZ, cp, g0, v int32
	var g1, g2, P, g3, cq, g4, cr, g5, g6, aX, g7, at, g8, g9, ha, hb int32
	var hc, hd, cs, he, hf, au, aY, hg, hh, hi, hj, hk, hl, hm, hn, ct int32
	var ho, hp, cu, hq, hr, hs, ht, hu, hv, hw, cv, hx, hy, hz, cw, hA int32
	var aZ, hB, hC, Q, hD, cx, hE, hF, hG, a0, hH, R, hI, hJ, hK, hL int32
	var hM, hN, cy, hO, hP, av, a1, hQ, hR, hS, hT, hU, hV, hW, hX, cz int32
	var hY, hZ, cA, h0, h1, h2, h3, h4, h5, h6, cB, h7, h8, h9, cC, ia int32
	var a2, ib, ic, aw, id, ie, ig, ih, ii, ij, a3, ik, il, im, ax, a4 int32
	var a5, in, io, ip, iq, ir, is, it, iu, cD, cE, iv, iw, cF, ix, iy int32
	var iz, iA, iB, iC, iD, a6, iE, iF, iG, cG, iH, D, iI, iJ, S, iK int32
	var cH, iL, iM, iN, cI, ay, iO, iP, iQ, a7, iR, cJ, cK, cL, cM, iS int32
	var iT, a8, iU, iV, iW, iX, i, j, k, l, n, o, p, q, r, iY int32
	var iZ, i0, i1, i2, i3, w, i4, i5, i6 int32
	_ = iV
	t = 0
	cN = m.G1
	if cN == 2 {
		goto n
	}
	T = l0
	a9 = t
	U = t
	ba = t
	V = t
	bb = t
	az = t
	W = t
	bc = t
	X = t
	Y = t
o:
	c3 = m.G1
	if c3 == 2 {
		goto p
	}
	e = t
q:
	da = m.G1
	if da == 0 {
		goto r
	}
	Z = T
	aa = a9
	x = ba
	A = bb
	ab = bc
s:
	dd = m.G1
	bg = 0
	if base.B2i32(dd == bg)|base.B2i32(e == bg) != 0 {
		goto t
	}
	aC = Z
u:
	dJ = m.G1
	if dJ == 0 {
		goto v
	}
	aD = aC
	c = az
w:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	f = W
y:
	ew = m.G1
	if ew == 0 {
		goto z
	}
	bG = V
	g = X
A:
	bH = aD
	bI = aa
	C = U
	d = bG
	z = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto C
	}
	aj = bH
	aM = bI
D:
	ez = m.G1
	if ez == 0 {
		goto E
	}
	h = aj
	I = aM
F:
	eE = m.G1
	if I != 0 {
		goto G
	}
	bR = 1
H:
	if bR != 0 {
		goto I
	}
	am = I
J:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	ao = am
L:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	y = ao
N:
	fH = m.G1
	if fH == 0 {
		goto O
	}
	ap = C
P:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	cf = ap
R:
	gj = m.G1
	if gj == 0 {
		goto S
	}
	N = cf
	s = z
T:
	gl = m.G1
	if N != 0 {
		goto U
	}
	ch = 1
V:
	if ch != 0 {
		goto W
	}
	cj = N
X:
	gq = m.G1
	if gq == 0 {
		goto Y
	}
	O = cj
Z:
	gt = m.G1
	if O != 0 {
		goto aa
	}
	ck = 1
ab:
	if ck != 0 {
		goto ac
	}
	ar = O
ad:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
	v = ar
af:
	g1 = m.G1
	if g1 == 0 {
		goto ag
	}
	P = y
ah:
	g3 = m.G1
	if P != 0 {
		goto ai
	}
	cq = 1
aj:
	if cq != 0 {
		goto ak
	}
	at = P
al:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 10) != 0 {
		goto am
	}
	aZ = at
an:
	hB = m.G1
	if hB == 0 {
		goto ao
	}
	Q = aZ
ap:
	hD = m.G1
	if Q != 0 {
		goto aq
	}
	cx = 1
ar:
	if cx != 0 {
		goto as
	}
	R = Q
at:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(e == 12) != 0 {
		goto au
	}
	a2 = h
av:
	ib = m.G1
	if ib == 0 {
		goto aw
	}
	aw = a2
ax:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 13) != 0 {
		goto ay
	}
	D = aw
az:
	iI = m.G1
	if iI == 0 {
		goto aA
	}
	S = R
aB:
	iK = m.G1
	if S != 0 {
		goto aC
	}
	cH = 1
aD:
	if cH != 0 {
		goto aE
	}
	ay = S
aF:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 15) != 0 {
		goto aG
	}
	a7 = D
aH:
	iR = m.G1
	if iR == 0 {
		goto aI
	}
	cJ = a7
	cK = ay
	cL = v
	cM = s
aJ:
	iS = m.G1
	if iS == 0 {
		goto aK
	}
	a8 = cJ
aL:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 16) != 0 {
		goto aM
	}
aN:
	iX = m.G1
	if iX == 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 44
	cR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	T = cS
	a9 = c2
	U = cT
	ba = cU
	V = cV
	bb = cW
	az = cX
	W = cZ
	bc = cY
	X = c0
	Y = c1
	goto o
a:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = r
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = q
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 44
	m.StepsLeft = b
	return
p:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	e = c9
	goto q
r:
	bd = m.G0
	be = bd - 32
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(T+352)))
	db = *(*int32)(unsafe.Add(a, uint32(T+336)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	Z = dc
	aa = bd
	x = be
	A = bf
	ab = bf + 8
	goto s
t:
	bh = 0
	de = m.G1
	if de == 2 {
		goto aQ
	}
	ac = Z
	bj = bh
aR:
	dl = m.G1
	if dl != 0 {
		goto aS
	}
	aA = 0
aT:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aU
	}
	bk = bh
aV:
	if base.B2i32(dm == 0)|base.B2i32(bk == 0) != 0 {
		goto aW
	}
	aB = ac
aX:
	dw = m.G1
	if dw == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dI = m.G1
	if dI == 1 {
		i = Z
		j = aa
		k = U
		l = V
		n = az
		o = W
		p = X
		q = Y
		r = 0
		goto a
	}
	aC = bq
	goto u
aZ:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aA
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bq = 0
	goto e
aQ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bi)))
	dk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ac = dj
	bj = dk
	goto aR
aS:
	aA = bj
	goto aT
aU:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bk = dt
	goto aV
aW:
	m.StepsLeft = b - 1
	du = Fn1844(m, ac)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aZ
	}
	aB = du
	goto aX
aY:
	bl = 0
	if bl < aB {
		goto a0
	}
	bm = bl
a1:
	bn = bm & 16777215
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	if bn < dx {
		goto a2
	}
	bo = aA
a3:
	bq = bo
	goto e
a0:
	bm = aB
	goto a1
a2:
	dy = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[12])))
	bo = dy
	goto a3
v:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC
	br = A + 4
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	aD = br
	c = dK
	goto w
x:
	B = 0
	dM = m.G1
	if dM == 2 {
		goto a4
	}
	bs = B
	bt = B
	bu = B
	aE = B
	ad = B
a5:
	dW = m.G1
	if dW == 2 {
		goto a6
	}
	ae = B
a7:
	d3 = m.G1
	if d3 == 0 {
		goto a8
	}
	F = bs
	af = bt
	ag = bu
a9:
	d7 = m.G1
	if af != 0 {
		goto ba
	}
	bw = 1
bb:
	if bw != 0 {
		goto bc
	}
	ah = F
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	ai = af
bf:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ae == 1) != 0 {
		goto bg
	}
	G = ah
bh:
	eg = m.G1
	if eg == 0 {
		goto bi
	}
	aG = ai
	aH = ad
bj:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ae == 2) != 0 {
		goto bk
	}
	bC = aE
bl:
	ek = m.G1
	if ek == 0 {
		goto bm
	}
bn:
	bD = G
bo:
	el = m.G1
	if el == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bF = 1
	ev = m.G1
	if ev == bF {
		i = aD
		j = aa
		k = U
		l = V
		n = c
		o = W
		p = X
		q = Y
		r = bF
		goto a
	}
	f = bE
	goto y
a4:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 20
	dQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(E)))
	dS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bs = dR
	bt = dS
	bu = dT
	aE = dV
	ad = dU
	goto a5
b:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = aL
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aE
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	bE = 0
	goto f
a6:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ae = d2
	goto a7
a8:
	d4 = m.G0
	bv = d4 - 16
	m.G0 = bv
	d5 = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	d6 = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	F = d5
	af = base.B2i32(d6 == 0)
	ag = bv
	goto a9
ba:
	bw = d7
	goto bb
bc:
	d8 = m.G1
	bx = 0
	if base.B2i32(d8 == bx)|base.B2i32(ae == bx) != 0 {
		goto bq
	}
	aF = F
br:
	eb = m.G1
	if eb == 0 {
		bD = aF
		goto bo
	}
	ah = aF
	goto bd
bq:
	m.StepsLeft = b - 1
	d9 = Fn2739(m, F, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aI = F
		aJ = af
		aK = ad
		aL = 0
		goto b
	}
	aF = d9
	goto br
be:
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = by
	ai = by
	goto bf
bg:
	m.StepsLeft = b - 1
	ee = Fn2738(m, ai, ah, 7, 24)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ef = m.G1
	if ef == bz {
		aI = ah
		aJ = ai
		aK = ad
		aL = bz
		goto b
	}
	G = ee
	goto bh
bi:
	bA = G + 20
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = G + 12
	*(*int64)(unsafe.Add(a, uint32(bB))) = 0
	aG = bA
	aH = bB
	goto bj
bk:
	m.StepsLeft = b - 1
	ei = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		aI = G
		aJ = aG
		aK = aH
		aL = 2
		goto b
	}
	bC = ei
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC
	goto bn
bp:
	m.G0 = ag + 16
	bE = bD
	goto f
z:
	bG = 0
	g = c + 12
	goto A
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 0
	bL = base.B2i32(bJ&8192 == bK)
	if bL == bK {
		goto bs
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = ey
bt:
	aj = base.B2i32(bM <= d)
	aM = bL
	goto D
bs:
	bM = int32(uint32(bJ)>>15) & 127
	goto bt
E:
	if aj != 0 {
		cJ = aj
		cK = aM
		cL = C
		cM = z
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&8192 != 0 {
		goto bu
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	eB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bO = eA
	ak = eB
bv:
	aN = 2
	if ak == 0 {
		al = aN
		goto c
	}
	if d < 0 {
		goto bw
	}
	if ak <= d {
		al = aN
		goto c
	}
	bQ = d
bx:
	eC = *(*int32)(unsafe.Add(a, uint32(bO+bQ<<2)))
	al = eC
c:
	eD = *(*int32)(unsafe.Add(a, _consts[82]))
	h = al
	I = eD
	goto F
bu:
	bO = c + 12
	ak = int32(uint32(bN)>>15) & 127
	goto bv
bw:
	bP = ak + d
	if 0 <= bP {
		bQ = bP
		goto bx
	}
	al = aN
	goto c
G:
	bR = eE
	goto H
I:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 2) != 0 {
		goto by
	}
	aO = I
bz:
	eI = m.G1
	if eI == 0 {
		goto bA
	}
bB:
	am = aO
	goto J
by:
	m.StepsLeft = b - 1
	eG = Fn6212(m, 16850384, 6)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = h
		j = I
		k = C
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 2
		goto a
	}
	aO = eG
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[82])) = aO
	goto bB
K:
	eK = m.G1
	if eK == 2 {
		goto bC
	}
	an = h
	aP = am
bD:
	eR = m.G1
	eS = m.G1
	if eS == 2 {
		goto bE
	}
	bT = 0
bF:
	if base.B2i32(eR == 0)|base.B2i32(bT == 0) != 0 {
		goto bG
	}
	bU = an
bH:
	e1 = m.G1
	if e1 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fb = m.G1
	if fb == 1 {
		i = h
		j = am
		k = C
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 3
		goto a
	}
	ao = bW
	goto L
bC:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	an = eP
	aP = eQ
	goto bD
bJ:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = an
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aP
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	bW = 0
	goto g
bE:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bT = eY
	goto bF
bG:
	m.StepsLeft = b - 1
	eZ = Fn6759(m, an, aP, 2)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bJ
	}
	bU = eZ
	goto bH
bI:
	bW = bU
	goto g
M:
	bX = 0
	fd = m.G1
	if fd == 2 {
		goto bK
	}
	J = ao
	bZ = bX
bL:
	fk = m.G1
	if fk == 2 {
		goto bM
	}
	b0 = bX
bN:
	fr = m.G1
	if fr == 0 {
		goto bO
	}
	aQ = bZ
bP:
	ft = m.G1
	b1 = 0
	if base.B2i32(ft == b1)|base.B2i32(b0 == b1) != 0 {
		goto bQ
	}
	b2 = J
bR:
	fw = m.G1
	if fw == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fG = m.G1
	if fG == 1 {
		i = h
		j = ao
		k = C
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 4
		goto a
	}
	y = b4
	goto N
bK:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 8
	fh = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bY)))
	fj = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	J = fi
	bZ = fj
	goto bL
bT:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = J
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aQ
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	b4 = 0
	goto h
bM:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	b0 = fq
	goto bN
bO:
	m.StepsLeft = b - 1
	fs = Fn4331(m, J)
	a = m.M
	b = m.StepsLeft
	aQ = fs
	goto bP
bQ:
	m.StepsLeft = b - 1
	fu = Fn5831(m, aQ, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bT
	}
	b2 = fu
	goto bR
bS:
	b4 = b2
	goto h
O:
	fI = *(*int32)(unsafe.Add(a, uint32(ab)))
	ap = fI
	goto P
Q:
	fK = m.G1
	if fK == 2 {
		goto bU
	}
	K = y
	L = ap
bV:
	fR = m.G1
	if fR == 2 {
		goto bW
	}
	aR = 0
bX:
	fY = m.G1
	if L != 0 {
		goto bY
	}
	b6 = 1
bZ:
	if b6 != 0 {
		goto b0
	}
	aq = K
b1:
	f3 = m.G1
	if f3 == 0 {
		goto b2
	}
	aT = L
b3:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(aR == 1) != 0 {
		goto b4
	}
	ca = aq
b5:
	f8 = m.G1
	if f8 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gi = m.G1
	if gi == 1 {
		i = h
		j = y
		k = ap
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 5
		goto a
	}
	cf = aU
	goto R
bU:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(b5)))
	fQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	K = fP
	L = fQ
	goto bV
i:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cd
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cb
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	aU = 0
	goto d
bW:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aR = fX
	goto bX
bY:
	b6 = fY
	goto bZ
b0:
	fZ = m.G1
	b7 = 0
	if base.B2i32(fZ == b7)|base.B2i32(aR == b7) != 0 {
		goto b7
	}
	aS = K
b8:
	f2 = m.G1
	if f2 == 0 {
		goto b9
	}
	aq = aS
	goto b1
b7:
	b8 = 0
	m.StepsLeft = b - 1
	f0 = Fn1872(m, K, b8)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		cb = K
		cc = L
		cd = b8
		goto i
	}
	aS = f0
	goto b8
b9:
	aU = aS
	goto d
b2:
	f4 = *(*int32)(unsafe.Add(a, uint32(L+68)))
	aT = f4 & 16777215
	goto b3
b4:
	m.StepsLeft = b - 1
	f6 = Fn1872(m, aq, aT)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	f7 = m.G1
	if f7 == b9 {
		cb = aq
		cc = aT
		cd = b9
		goto i
	}
	ca = f6
	goto b5
b6:
	aU = ca
	goto d
S:
	cg = A + 12
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	N = base.B2i32(gk != 1)
	s = cg
	goto T
U:
	ch = gl
	goto V
W:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(e == 6) != 0 {
		goto ca
	}
	ci = N
cb:
	cj = ci
	goto X
ca:
	m.StepsLeft = b - 1
	gn = Fn4351(m, y)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		i = h
		j = y
		k = N
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 6
		goto a
	}
	ci = gn
	goto cb
Y:
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(x))) = gr
	gs = *(*int32)(unsafe.Add(a, _consts[83]))
	O = gs
	goto Z
aa:
	ck = gt
	goto ab
ac:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 7) != 0 {
		goto cc
	}
	aV = O
cd:
	gx = m.G1
	if gx == 0 {
		goto ce
	}
cf:
	ar = aV
	goto ad
cc:
	m.StepsLeft = b - 1
	gv = Fn6212(m, 16856835, 5)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		i = h
		j = y
		k = O
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 7
		goto a
	}
	aV = gv
	goto cd
ce:
	*(*int32)(unsafe.Add(a, _consts[83])) = aV
	goto cf
ae:
	gz = m.G1
	if gz == 2 {
		goto cg
	}
	as = h
	aW = ar
ch:
	gG = m.G1
	gH = m.G1
	if gH == 2 {
		goto ci
	}
	cm = 0
cj:
	if base.B2i32(gG == 0)|base.B2i32(cm == 0) != 0 {
		goto ck
	}
	cn = as
cl:
	gQ = m.G1
	if gQ == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g0 = m.G1
	if g0 == 1 {
		i = h
		j = y
		k = ar
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 8
		goto a
	}
	v = cp
	goto af
cg:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 8
	gD = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(cl)))
	gF = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	as = gE
	aW = gF
	goto ch
cn:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(co))) = as
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aW
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 8
	cp = 0
	goto j
ci:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cm = gN
	goto cj
ck:
	m.StepsLeft = b - 1
	gO = Fn6759(m, as, aW, 2)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto cn
	}
	cn = gO
	goto cl
cm:
	cp = cn
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	g2 = *(*int32)(unsafe.Add(a, _consts[84]))
	P = g2
	goto ah
ai:
	cq = g3
	goto aj
ak:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(e == 9) != 0 {
		goto co
	}
	aX = P
cp:
	g7 = m.G1
	if g7 == 0 {
		goto cq
	}
cr:
	at = aX
	goto al
co:
	cr = 9
	m.StepsLeft = b - 1
	g5 = Fn6212(m, 16829049, cr)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		i = h
		j = P
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = cr
		goto a
	}
	aX = g5
	goto cp
cq:
	*(*int32)(unsafe.Add(a, _consts[84])) = aX
	goto cr
am:
	g9 = m.G1
	if g9 == 2 {
		goto cs
	}
	au = h
	aY = at
ct:
	hg = m.G1
	hh = m.G1
	if hh == 2 {
		goto cu
	}
	ct = 0
cv:
	if base.B2i32(hg == 0)|base.B2i32(ct == 0) != 0 {
		goto cw
	}
	cu = au
cx:
	hq = m.G1
	if hq == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hA = m.G1
	if hA == 1 {
		i = h
		j = at
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 10
		goto a
	}
	aZ = cw
	goto an
cs:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cs)))
	hf = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	au = he
	aY = hf
	goto ct
cz:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = 0
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = au
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = aY
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 8
	cw = 0
	goto k
cu:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ct = hn
	goto cv
cw:
	m.StepsLeft = b - 1
	ho = Fn6759(m, au, aY, 2)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto cz
	}
	cu = ho
	goto cx
cy:
	cw = cu
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aZ
	hC = *(*int32)(unsafe.Add(a, _consts[85]))
	Q = hC
	goto ap
aq:
	cx = hD
	goto ar
as:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 11) != 0 {
		goto cA
	}
	a0 = Q
cB:
	hH = m.G1
	if hH == 0 {
		goto cC
	}
cD:
	R = a0
	goto at
cA:
	m.StepsLeft = b - 1
	hF = Fn6212(m, 16851738, 6)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		i = h
		j = Q
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 11
		goto a
	}
	a0 = hF
	goto cB
cC:
	*(*int32)(unsafe.Add(a, _consts[85])) = a0
	goto cD
au:
	hJ = m.G1
	if hJ == 2 {
		goto cE
	}
	av = h
	a1 = R
cF:
	hQ = m.G1
	hR = m.G1
	if hR == 2 {
		goto cG
	}
	cz = 0
cH:
	if base.B2i32(hQ == 0)|base.B2i32(cz == 0) != 0 {
		goto cI
	}
	cA = av
cJ:
	h0 = m.G1
	if h0 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ia = m.G1
	if ia == 1 {
		i = h
		j = R
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 12
		goto a
	}
	a2 = cC
	goto av
cE:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cy)))
	hP = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	av = hO
	a1 = hP
	goto cF
cL:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = av
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = a1
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 8
	cC = 0
	goto l
cG:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	cz = hX
	goto cH
cI:
	m.StepsLeft = b - 1
	hY = Fn6759(m, av, a1, 2)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto cL
	}
	cA = hY
	goto cJ
cK:
	cC = cA
	goto l
aw:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a2
	ic = *(*int32)(unsafe.Add(a, _consts[86]))
	aw = ic
	goto ax
ay:
	ie = m.G1
	if ie == 2 {
		goto cM
	}
	ax = 5
	a4 = x
	a5 = aw
cN:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto cO
	}
	cD = 0
cP:
	if base.B2i32(in == 0)|base.B2i32(cD == 0) != 0 {
		goto cQ
	}
	cF = ax
cR:
	ix = m.G1
	if ix == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iH = m.G1
	if iH == 1 {
		i = aw
		j = R
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 13
		goto a
	}
	D = cG
	goto az
cM:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(a3)))
	il = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	im = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ax = ik
	a4 = il
	a5 = im
	goto cN
cT:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = cE
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ax
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	cG = 0
	goto m
cO:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	cD = iu
	goto cP
cQ:
	cE = 0
	m.StepsLeft = b - 1
	iv = Fn4360(m, ax, a4, a5, cE)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cT
	}
	cF = iv
	goto cR
cS:
	cG = cF
	goto m
aA:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = base.B2i32(iJ != 1)
	goto aB
aC:
	cH = iK
	goto aD
aE:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 14) != 0 {
		goto cU
	}
	cI = S
cV:
	ay = cI
	goto aF
cU:
	m.StepsLeft = b - 1
	iM = Fn4351(m, D)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = D
		j = S
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 14
		goto a
	}
	cI = iM
	goto cV
aG:
	m.StepsLeft = b - 1
	iP = Fn1353(m, f, D)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		i = D
		j = ay
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 15
		goto a
	}
	a7 = iP
	goto aH
aI:
	bH = a7
	bI = ay
	C = v
	d = d + 1
	z = s
	goto B
aK:
	iT = *(*int32)(unsafe.Add(a, uint32(A+4)))
	a8 = iT
	goto aL
aM:
	m.StepsLeft = b - 1
	iV = Fn1401(m, a8, f)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		i = a8
		j = cK
		k = cL
		l = d
		n = c
		o = f
		p = g
		q = cM
		r = 16
		goto a
	}
	goto aN
aO:
	m.G0 = x + 32
	goto aP
}
