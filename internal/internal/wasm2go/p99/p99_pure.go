package p99

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p89"
	"unsafe"
)

func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, b, d, u, S, bj, aq, ar, as, bk, at, cs, ct, cu, cv, cw int32
	var cx, cy, i, cz, cA, bl, cB, T, e, cC, bm, au, bn, bo, cD, av int32
	var U, aw, ax, ay, az, aA, cE, bp, cF, bq, br, aB, aC, aD, aE, cG int32
	var aF, cH, bs, j, V, cI, bt, aG, cJ, cK, bu, cL, cM, bv, bw, cN int32
	var bx, aH, aI, aJ, by, W, cO, bz, cP, cQ, bA, bB, aK, v, C, X int32
	var w, cR, aL, cS, cT, cU, cV, cW, aM, cX, cY, cZ, D, bC, bD, c0 int32
	var c1, c2, c3, c4, c5, c6, bE, c7, c8, c9, da, Y, aN, aO, db, bF int32
	var dc, dd, bG, de, df, dg, dh, di, dj, dk, aP, dl, dm, dn, bH, bI int32
	var do, E, dp, Z, dq, aQ, dr, aR, ds, dt, du, dv, dw, aS, dx, dy int32
	var dz, x, bJ, bK, dA, dB, dC, dD, dE, dF, dG, bL, dH, dI, bM, F int32
	var aT, dJ, bN, bO, dK, aU, aV, dL, bP, dM, dN, aW, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, aX, dW, dX, dY, bQ, dZ, aa, d0, d1, ab, d2, bR int32
	var d3, d4, aY, d5, aZ, ac, bS, G, ad, H, d6, I, d7, bT, d8, d9 int32
	var g, ea, a0, eb, ec, ae, ed, bU, bV, ee, ef, eg, bW, J, bX, y int32
	var af, bY, ag, eh, ah, bZ, a1, a2, ei, ai, ej, ek, el, em, en, K int32
	var eo, ep, eq, er, es, L, aj, N, b0, a3, et, eu, ev, ew, ex, ey int32
	var ez, ak, eA, eB, a4, O, eC, b1, eD, eE, al, eF, eG, eH, P, am int32
	var eI, b2, eJ, eK, b3, eL, a5, eM, a6, eN, eO, b4, eP, eQ, eR, eS int32
	var eT, a7, a8, a9, ba, eU, eV, eW, eX, eY, eZ, Q, e0, e1, e2, e3 int32
	var e4, k, bb, z, bc, A, bd, e5, e6, b5, R, an, B, e7, e8, e9 int32
	var fa, fb, fc, be, fd, fe, ff, ao, bf, bg, fg, fh, fi, fj, fk, fl int32
	var fm, fn, b6, b7, fo, fp, b8, fq, fr, fs, ft, fu, fv, fw, bh, fx int32
	var fy, fz, b9, fA, ap, fB, ca, cb, bi, cc, fC, fD, fE, fF, fG, fH int32
	var l, n, o, p, q, r, s, fI, fJ, fK, fL, fM, fN, h, fO, fP int32
	var fQ int32
	_ = eP
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	b = l0
	d = l1
	u = l2
	S = l3
	bj = t
	aq = t
	ar = t
	as = t
	bk = t
	at = t
l:
	cs = m.G1
	if cs == 2 {
		goto m
	}
	i = t
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	T = bj
	e = bk
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	U = S
	aw = T
	ax = aq
	ay = ar
	az = as
	aA = at
r:
	cE = m.G1
	bp = 0
	if base.B2i32(cE == bp)|base.B2i32(i == bp) != 0 {
		goto s
	}
t:
	bq = U
	br = aw
	aB = ax
	aC = ay
	aD = az
	aE = aA
u:
	cG = m.G1
	if cG != 0 {
		goto v
	}
	aF = base.B2i32(uint32(u) <= uint32(d))
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	j = aF
	V = br
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	aK = V
	v = aB
	C = aC
	X = aD
	w = aE
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	E = j
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	aQ = aK
E:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	aa = aQ
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	ab = X
I:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	aY = E
K:
	d5 = m.G1
	if d5 == 0 {
		goto L
	}
M:
	aZ = aY
	ac = aa
	bS = v
	G = C
	ad = ab
	H = w
N:
	d6 = m.G1
	if d6 != 0 {
		goto O
	}
	I = 0
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
	g = aZ
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	ae = ac
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	J = g
	bX = ae
	y = I
	af = G
	bY = ad
	ag = H
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	a1 = bX
	a2 = bY
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	e4 = m.G1
	if e4 == 0 {
		goto c
	}
	k = J
	bb = a1
	z = y
	bc = af
	A = a2
	bd = ag
d:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	R = bb
	an = bc
	B = bd
ab:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	ap = an
ad:
	fB = m.G1
	if fB == 0 {
		goto ae
	}
c:
	fE = m.G1
	if fE == 0 {
		goto af
	}
e:
	fH = m.G1
	if fH == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 40
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ci
	d = cr
	u = cj
	S = ck
	bj = cl
	aq = cm
	ar = co
	as = cn
	bk = cp
	at = cq
	goto l
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = s
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 40
	m.StepsLeft = c
	return
m:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	i = cy
	goto n
o:
	cA = m.G0
	bl = cA - 48
	m.G0 = bl
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	T = base.B2i32(cB&1 == 0)
	e = bl
	goto p
q:
	if T != 0 {
		bq = S
		br = T
		aB = aq
		aC = ar
		aD = as
		aE = at
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bo = e + 32
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cD - av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av - au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au - bm
	U = e + 16
	aw = bm
	ax = au
	ay = av
	az = bn
	aA = bo
	goto r
s:
	m.StepsLeft = c - 1
	Fn6095(m, b, 17007948, U)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = U
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = 0
		goto a
	}
	goto t
v:
	aF = bq
	goto w
x:
	if aF != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j = bs
	V = base.B2i32(bs == 0)
	goto y
z:
	if V != 0 {
		aZ = j
		ac = V
		bS = aB
		G = aC
		ad = aD
		H = aE
		goto N
	}
	bt = 0
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aG <= bt {
		goto ai
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aG+cK-1))))
	cL = base.B2i32(bu == 10)
	cM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bv = cL + cM
	if bu == 10 {
		bx = bv
		aH = bt
		goto aj
	}
	bw = bv
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bx = bw
	aH = cN
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	by = base.B2i32(aJ != bx)
	if by == 0 {
		goto al
	}
	bz = by
am:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bB = bA + aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	aK = bB
	v = cQ
	C = bz
	X = bA
	w = aJ
	goto A
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bw = cJ
	goto ak
al:
	W = d - aI
	cO = base.B2i32(W == aH)
	if W == aH {
		J = j
		bX = aI
		y = aG
		af = W
		bY = cO
		ag = aJ
		goto V
	}
	bz = W
	goto am
B:
	aL = 0
	cS = m.G1
	if cS == 2 {
		goto an
	}
	D = j
	bC = aL
	bD = aL
ao:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	bE = aL
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	Y = D
	aN = bC
	aO = bD
as:
	db = m.G1
	bF = 0
	if base.B2i32(db == bF)|base.B2i32(bE == bF) != 0 {
		goto at
	}
	bG = Y
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = 1
	do = m.G1
	if do == bI {
		l = j
		n = aK
		o = v
		p = C
		q = X
		r = w
		s = bI
		goto a
	}
	E = bH
	goto C
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aM)))
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	D = cX
	bC = cZ
	bD = cY
	goto ao
aw:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aN
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	bH = 0
	goto f
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bE = c6
	goto aq
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	da = *(*int32)(unsafe.Add(a, uint32(D+4)))
	Y = da
	aN = c9
	aO = c8
	goto as
at:
	m.StepsLeft = c - 1
	dc = Fn7436(m, aO, aN, Y)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aw
	}
	bG = dc
	goto au
av:
	bH = bG
	goto f
D:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Z != 0 {
		goto ax
	}
ay:
	aQ = Z
	goto E
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	m.StepsLeft = c - 1
	Fn4434(m, dq)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4434(m, Z)
	a = m.M
	c = m.StepsLeft
	goto ay
F:
	aR = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	x = 321
	bJ = aR
	bK = aR
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bL = aR
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	F = bJ
	aT = bK
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	aU = x
	aV = aT
aG:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(bL == bP) != 0 {
		goto aH
	}
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
	aW = aV
g:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		l = E
		n = aQ
		o = v
		p = C
		q = X
		r = w
		s = 2
		goto a
	}
	aa = bQ
	goto G
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	dy = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	x = dx
	bJ = dz
	bK = dy
	goto aA
aL:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = F
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bQ = 0
	goto h
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bL = dG
	goto aC
aD:
	dI = m.G0
	bM = dI - 16
	m.G0 = bM
	F = bM
	aT = base.B2i32(360 < uint32(x))
	goto aE
aF:
	if aT != 0 {
		goto aM
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[0]))))
	if bN != 0 {
		aW = bN + 18702107
		goto g
	}
aM:
	bO = 18702308
	if x < 128 {
		aW = bO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = dK
	aV = bO
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn3887(m, aU, 16903589, F)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.G0 = F + 16
	bQ = dP
	goto h
H:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	ab = d1
	goto I
J:
	bR = 1
	m.StepsLeft = c - 1
	d3 = Fn8516(m, ab, aa, bR, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == bR {
		l = E
		n = aa
		o = v
		p = C
		q = ab
		r = w
		s = 3
		goto a
	}
	aY = d3
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	goto M
O:
	I = bS
	goto P
Q:
	bT = 1
	m.StepsLeft = c - 1
	d8 = Fn4369(m, bT, 16)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == bT {
		l = aZ
		n = ac
		o = I
		p = G
		q = ad
		r = H
		s = 4
		goto a
	}
	g = d8
	goto R
S:
	a0 = 1
	m.StepsLeft = c - 1
	eb = Fn4369(m, a0, a0)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == a0 {
		l = g
		n = ac
		o = I
		p = G
		q = ad
		r = H
		s = 5
		goto a
	}
	ae = eb
	goto T
U:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bV != ee {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bW = d - eg
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bW
	k = g
	bb = bW
	z = I
	bc = G
	A = u - d
	bd = H
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bV
	goto aO
W:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	ah = u - d
	bZ = base.B2i32(y <= ah^2147483647)
	if y <= ah^2147483647 {
		k = J
		bb = bZ
		z = y
		bc = af
		A = ah
		bd = ag
		goto d
	}
	a1 = bZ
	a2 = ah
	goto X
Y:
	ai = 0
	ej = m.G1
	if ej == 2 {
		goto aP
	}
	L = b
	aj = 16861403
	N = ai
	b0 = ai
	a3 = ai
aQ:
	et = m.G1
	if et == 2 {
		goto aR
	}
	ak = ai
aS:
	eA = m.G1
	if eA == 0 {
		goto aT
	}
	O = b0
aU:
	eC = m.G1
	b1 = 0
	if base.B2i32(eC == b1)|base.B2i32(ak == b1) != 0 {
		goto aV
	}
	al = aj
aW:
	eF = m.G1
	if eF == 0 {
		goto aX
	}
	P = N
	am = a3
aY:
	eI = m.G1
	if P != 0 {
		goto aZ
	}
	b2 = 1
a0:
	if b2 != 0 {
		goto a1
	}
	a6 = P
a2:
	eN = m.G1
	if eN == 0 {
		goto a3
	}
a4:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(ak == 2) != 0 {
		goto a5
	}
a6:
	eR = m.G1
	if eR == 0 {
		goto a7
	}
i:
	e3 = m.G1
	if e3 == 1 {
		l = J
		n = a1
		o = y
		p = af
		q = a2
		r = ag
		s = 6
		goto a
	}
	goto Z
aP:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	ep = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(K)+16))
	es = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = eo
	aj = es
	N = ep
	b0 = eq
	a3 = er
	goto aQ
b:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ba
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a9
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	goto i
aR:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ak = ez
	goto aS
aT:
	eB = m.G0
	a4 = eB - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = N
	O = a4
	goto aU
aV:
	m.StepsLeft = c - 1
	eD = Fn7338(m, aj, N)
	a = m.M
	c = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		a7 = aj
		a8 = N
		a9 = a3
		ba = 0
		goto b
	}
	al = eD
	goto aW
aX:
	eG = *(*int32)(unsafe.Add(a, uint32(L)+256))
	eH = *(*int32)(unsafe.Add(a, _consts[2]))
	P = eH
	am = eG
	goto aY
aZ:
	b2 = eI
	goto a0
a1:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ak == 1) != 0 {
		goto a8
	}
	a5 = P
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
bb:
	a6 = a5
	goto a2
a8:
	m.StepsLeft = c - 1
	eK = Fn7829(m, 16823604, 13)
	a = m.M
	c = m.StepsLeft
	b3 = 1
	eL = m.G1
	if eL == b3 {
		a7 = al
		a8 = P
		a9 = am
		ba = b3
		goto b
	}
	a5 = eK
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[2])) = a5
	goto bb
a3:
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	goto a4
a5:
	b4 = 1
	m.StepsLeft = c - 1
	eP = Fn8516(m, am, a6, b4, O)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == b4 {
		a7 = al
		a8 = a6
		a9 = am
		ba = 2
		goto b
	}
	goto a6
a7:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(L)+240)))
	eT = eS | 4096
	*(*uint16)(unsafe.Add(a, uint32(L)+240)) = uint16(eT)
	m.G0 = O + 16
	goto i
aa:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = z + A
	R = b5
	an = b5 + 1
	B = e6
	goto ab
ac:
	e8 = m.G1
	if e8 == 2 {
		goto bc
	}
	ao = B
	bf = an
	bg = 1
bd:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto be
	}
	b6 = 0
bf:
	if base.B2i32(fg == 0)|base.B2i32(b6 == 0) != 0 {
		goto bg
	}
	b8 = ao
bh:
	fq = m.G1
	if fq == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		l = k
		n = R
		o = z
		p = an
		q = A
		r = B
		s = 7
		goto a
	}
	ap = b9
	goto ad
bc:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ao = fd
	bf = fe
	bg = ff
	goto bd
bj:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = b7
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	b9 = 0
	goto j
be:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b6 = fn
	goto bf
bg:
	b7 = 0
	m.StepsLeft = c - 1
	fo = Fn4504(m, ao, bf, bg, b7)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bj
	}
	b8 = fo
	goto bh
bi:
	b9 = b8
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ap
	if A != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	fC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(R+fC))) = uint8(fD)
	goto c
bk:
	ca = -1
	if uint32(z+B) < uint32(d) {
		goto bm
	}
	cb = d - B
bn:
	if uint32(d) < uint32(B) {
		goto bo
	}
	bi = cb
bp:
	if bi == -1 {
		goto bq
	}
	cc = ap + bi
br:
	base.MemoryCopy(m, z+ap, cc, A)
	goto bl
bm:
	cb = ca
	goto bn
bo:
	bi = ca
	goto bp
bq:
	cc = d
	goto br
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	fF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u - fG
	goto e
ag:
	m.G0 = e + 48
	goto ah
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, eq, er, es, et, eu, n, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, c, R, S, ce, cf, E, cg, ch, ci, cj, eF, eG, eH, eI, eJ int32
	var eK, eL, d, eM, eN, ck, cl, cm, cn, T, U, bf, bg, p, eO, co int32
	var v, w, x, eP, cp, at, au, eQ, cq, bh, eR, eS, eT, eU, eV, V int32
	var eW, eX, eY, eZ, e0, y, av, bi, cr, bj, e1, e2, e3, e4, e5, e6 int32
	var e7, aw, e8, e9, ax, ay, az, fa, cs, fb, fc, aA, fd, ct, fe, ff int32
	var fg, bk, aB, bl, aC, fh, fi, cu, fj, aD, fk, fl, cv, fm, bm, bn int32
	var bo, bp, fn, fo, fp, fq, fr, fs, W, ft, fu, fv, cw, fw, bq, fx int32
	var aE, br, fy, bs, fz, fA, fB, fC, fD, aF, fE, fF, fG, fH, aG, bt int32
	var cx, cy, fI, fJ, fK, fL, fM, fN, fO, cz, fP, fQ, fR, bu, bv, fS int32
	var cA, fT, fU, cB, fV, fW, fX, fY, fZ, f0, f1, aH, f2, f3, f4, cC int32
	var cD, f5, cE, F, cF, f6, aI, f7, cG, f8, f9, bw, ga, gb, aJ, bx int32
	var gc, t, cH, cI, cJ, q, by, gd, cK, cL, ge, cM, aK, bz, bA, gf int32
	var bB, gg, gh, gi, gj, gk, cN, gl, gm, G, cO, gn, gp, gq, gr, gs int32
	var gt, gu, cP, gv, cQ, bC, X, gw, gx, cR, gy, gz, cS, gA, gB, cT int32
	var gC, aL, Y, gD, cU, gE, cV, gF, cW, cX, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, cY, gQ, gR, gS, gT, gU, aM, aN, gV, bD, cZ, aO int32
	var r, z, Z, gW, c0, gX, H, gY, gZ, g0, g1, g2, aa, g3, g4, g5 int32
	var g6, g7, aP, c1, c2, c3, c4, g8, g9, ha, hb, hc, hd, he, aQ, hf int32
	var hg, c5, c6, c7, bE, hh, hi, ab, ac, ad, aR, hj, c8, aS, hk, c9 int32
	var hl, hm, ae, hn, da, I, db, ho, dc, aT, hp, hq, dd, hr, J, hs int32
	var bF, ht, de, hu, hv, bG, hw, hx, df, hy, bH, bI, bJ, bK, hz, hA int32
	var hB, hC, hD, hE, af, hF, hG, hH, dg, hI, bL, hJ, bM, hK, dh, ag int32
	var K, hL, di, hM, dj, hN, hO, hP, hQ, hR, dk, hS, hT, ah, dl, hU int32
	var hV, hW, hX, hY, hZ, h0, dm, h1, h2, bN, h3, dn, h4, h5, do, h6 int32
	var h7, h8, h9, ia, ib, ic, dp, id, ie, ig, dq, ih, bO, ii, bP, ij int32
	var aU, ik, bQ, il, im, in, io, ip, aV, iq, ir, is, it, aW, bR, dr int32
	var ds, iu, iv, iw, ix, iy, iz, iA, dt, iB, iC, iD, bS, bT, iE, du int32
	var iF, iG, dv, iH, iI, iJ, iK, iL, iM, iN, aX, iO, iP, iQ, dw, iR int32
	var dx, A, aY, ai, iS, iT, dy, iU, iV, dz, iW, dA, dB, dC, dD, bU int32
	var dE, dF, iX, bV, bW, iY, dG, dH, B, dI, bX, dJ, C, dK, aZ, iZ int32
	var bY, dL, dM, a0, s, D, aj, i0, dN, i1, L, i2, i3, i4, i5, i6 int32
	var ak, i7, i8, i9, ja, jb, a1, dO, dP, dQ, dR, jc, jd, je, jf, jg int32
	var jh, ji, a2, jj, jk, dS, dT, dU, bZ, jl, jm, al, am, an, a3, jn int32
	var dV, a4, jo, dW, jp, jq, ao, jr, dX, N, dY, js, dZ, a5, jt, ju int32
	var d0, jv, O, jw, b0, jx, d1, jy, jz, b1, jA, jB, d2, jC, b2, b3 int32
	var b4, b5, jD, jE, jF, jG, jH, jI, ap, jJ, jK, jL, d3, jM, b6, jN int32
	var a6, jO, d4, P, Q, jP, d5, jQ, d6, jR, jS, jT, jU, jV, d7, jW int32
	var jX, aq, d8, jY, jZ, j0, j1, j2, j3, j4, d9, j5, j6, b7, j7, ea int32
	var j8, j9, eb, ka, kb, kc, kd, ke, kf, kg, ec, kh, ki, kj, ed, kk int32
	var b8, kl, ar, km, a7, kn, b9, ko, kp, kq, kr, ks, a8, kt, ku, kv int32
	var kw, a9, ca, ee, ef, kx, ky, kz, kA, kB, kC, kD, eg, kE, kF, kG int32
	var cb, cc, kH, eh, kI, kJ, ei, kK, kL, kM, kN, kO, kP, kQ, ba, kR int32
	var kS, kT, ej, kU, ek, as, cd, bb, bc, kV, bd, kW, el, kX, kY, em int32
	var kZ, k0, en, k1, eo, be, k2, e, f, g, h, i, j, k, l, k3 int32
	var k4, k5, k6, k7, k8, o, k9, la, lb int32
	var ep int64
	_ = gA
	u = 0
	eq = m.G1
	if eq == 2 {
		goto r
	}
	c = l0
	R = l1
	S = l2
	ce = u
	cf = u
	E = 1
	cg = u
	ch = u
	ci = u
	cj = u
s:
	eF = m.G1
	if eF == 2 {
		goto t
	}
	d = u
u:
	eM = m.G1
	if eM == 0 {
		goto v
	}
	T = ce
	U = cf
	bf = cg
	bg = ch
	p = ci
w:
	eO = m.G1
	if eO == 0 {
		goto x
	}
	v = bf
	w = bg
	x = cj
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	at = T
	au = U
A:
	eQ = m.G1
	cq = 0
	if base.B2i32(eQ == cq)|base.B2i32(d == cq) != 0 {
		goto B
	}
	bq = at
C:
	fx = m.G1
	if fx == 0 {
		F = bq
		cF = au
		goto D
	}
	aE = bq
	br = au
E:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	cE = aE
G:
	F = cE
	cF = br
D:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	aI = cF
I:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	bw = aI
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	aJ = E
	bx = v
M:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	t = w
O:
	cH = F
	cI = bw
	cJ = aJ
	q = bx
	by = x
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	if gd == 0 {
		goto Q
	}
	aK = cH
	bz = cI
	bA = cJ
R:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	gU = m.G1
	if gU == 0 {
		goto U
	}
	aO = aK
	r = bz
	z = bA
	Z = by
V:
	gW = m.G1
	c0 = 0
	if Z&base.B2i32(gW == c0) == c0 {
		goto W
	}
	bM = aO
X:
	hK = m.G1
	if hK == 0 {
		goto Y
	}
	ag = bM
	K = Z
Z:
	hL = m.G1
	di = 0
	if K&base.B2i32(hL == di) == di {
		goto aa
	}
	bP = ag
ab:
	ij = m.G1
	if ij != 0 {
		goto ac
	}
	aU = z - r
ad:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	dx = bP
af:
	A = dx
	aY = aU
	ai = K
g:
	iS = m.G1
	if iS == 0 {
		goto ag
	}
ah:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	dz = aY
aj:
	iW = m.G1
	if iW == 0 {
		goto ak
	}
	dB = A
	dC = r
	dD = dz
	bU = q
	dE = t
	dF = ai
al:
	iX = m.G1
	if iX == 0 {
		goto am
	}
	dG = c
	dH = dB
	B = dD
an:
	dI = dG
	bX = dH
	dJ = dC
	C = bU
	dK = dE
	aZ = dF
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ == 0 {
		goto ap
	}
	a0 = dI
	s = bX
	D = dJ
	aj = dK
aq:
	i0 = m.G1
	if aj != 0 {
		goto ar
	}
	dN = 1
as:
	if dN != 0 {
		goto at
	}
	a6 = a0
au:
	jO = m.G1
	if jO == 0 {
		goto av
	}
	P = aj
	Q = aZ
aw:
	jP = m.G1
	d5 = 0
	if Q&base.B2i32(jP == d5) == d5 {
		goto ax
	}
	ar = a6
ay:
	km = m.G1
	if km != 0 {
		goto az
	}
	a7 = D - ar
aA:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	ek = ar
aC:
	as = ek
	cd = a7
	bb = P
	bc = Q
h:
	kV = m.G1
	if kV == 0 {
		goto aD
	}
	bd = cd
aE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	em = bd
aG:
	kZ = m.G1
	if kZ == 0 {
		goto aH
	}
	eo = C
aI:
	be = eo
c:
	k2 = m.G1
	if k2 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 40
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	ew = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(n)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(n)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ev
	R = eE
	S = ew
	ce = ey
	cf = ez
	E = ex
	cg = eA
	ch = eB
	ci = eC
	cj = eD
	goto s
a:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = l
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = k
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 40
	m.StepsLeft = b
	return 0
t:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	d = eL
	goto u
v:
	eN = m.G0
	ck = eN - 48
	m.G0 = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	T = cl
	U = cm
	bf = cn
	bg = base.B2i32(cl != cn)
	p = ck
	goto w
x:
	if bg != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(U)+16))
		v = bf - T
		w = co
		x = base.B2i32(co == 0)
		goto y
	}
	be = 0
	goto c
z:
	if x != 0 {
		aE = T
		br = U
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	at = T - cp
	au = cp
	goto A
B:
	bh = 0
	eR = m.G1
	if eR == 2 {
		goto aK
	}
	y = w
	av = at
	bi = v
	cr = bh
	bj = bh
aL:
	e1 = m.G1
	if e1 == 2 {
		goto aM
	}
	aw = bh
aN:
	e8 = m.G1
	if e8 == 0 {
		goto aO
	}
	ay = bi
	az = cr
aP:
	fa = m.G1
	cs = 0
	if base.B2i32(fa == cs)|base.B2i32(aw == cs) != 0 {
		goto aQ
	}
	aA = av
aR:
	fd = m.G1
	if fd == 0 {
		goto aS
	}
	aB = aA
	bl = ay
	aC = bj
aT:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aw == 1) != 0 {
		goto aU
	}
	aD = bl
aV:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aw == 2) != 0 {
		goto aW
	}
aX:
	cv = aD
aY:
	fm = m.G1
	if fm == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fw = m.G1
	if fw == 1 {
		e = c
		f = at
		g = au
		h = E
		i = v
		j = w
		k = x
		l = 0
		goto a
	}
	bq = cw
	goto C
aK:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y = eW
	av = e0
	bi = eX
	cr = eY
	bj = eZ
	goto aL
d:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bp
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bo
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	cw = 0
	goto i
aM:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aw = e7
	goto aN
aO:
	e9 = m.G0
	ax = e9 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bi
	ay = ax + 12
	az = ax
	goto aP
aQ:
	m.StepsLeft = b - 1
	fb = Fn7513(m, y, av, ay)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bm = av
		bn = ay
		bo = bj
		bp = 0
		goto d
	}
	aA = fb
	goto aR
aS:
	if aA == 0 {
		goto a0
	}
	ct = y + 16
	fe = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ff&32 != 0 {
		goto a1
	}
	bk = ct
a2:
	aB = aA - bk
	bl = bk
	aC = fe
	goto aT
a0:
	cv = 2
	goto aY
a1:
	fg = *(*int32)(unsafe.Add(a, uint32(ct)))
	bk = fg
	goto a2
aU:
	m.StepsLeft = b - 1
	fi = Fn7512(m, y, aB, aC)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fj = m.G1
	if fj == cu {
		bm = aB
		bn = bl
		bo = aC
		bp = cu
		goto d
	}
	aD = fi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn7498(m, aD, y)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bm = aB
		bn = aD
		bo = aC
		bp = 2
		goto d
	}
	goto aX
aZ:
	m.G0 = az + 16
	cw = cv
	goto i
F:
	bs = 0
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	aG = aE
	bt = v
	cx = bs
	cy = bs
a4:
	fI = m.G1
	if fI == 2 {
		goto a5
	}
	cz = bs
a6:
	fP = m.G1
	if fP == 0 {
		goto a7
	}
	bu = cx
	bv = cy
a8:
	fS = m.G1
	cA = 0
	if base.B2i32(fS == cA)|base.B2i32(cz == cA) != 0 {
		goto a9
	}
	cB = aG
ba:
	fV = m.G1
	if fV == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = 1
	f5 = m.G1
	if f5 == cD {
		e = c
		f = aE
		g = br
		h = E
		i = v
		j = w
		k = x
		l = cD
		goto a
	}
	cE = cC
	goto G
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	fF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = fE
	bt = fF
	cx = fH
	cy = fG
	goto a4
bc:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bu
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 16
	cC = 0
	goto j
a5:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cz = fO
	goto a6
a7:
	fQ = *(*int32)(unsafe.Add(a, _consts[3]))
	fR = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = fR
	bv = fQ
	goto a8
a9:
	m.StepsLeft = b - 1
	fT = Fn7417(m, bu, aG, bt, bv)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bc
	}
	cB = fT
	goto ba
bb:
	cC = cB
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = F
	aI = p + 32
	goto I
J:
	cG = 1
	m.StepsLeft = b - 1
	f8 = Fn8516(m, R, S, cG, aI)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cG {
		e = c
		f = F
		g = aI
		h = E
		i = v
		j = w
		k = x
		l = 2
		goto a
	}
	bw = f8
	goto K
L:
	gb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aJ = base.B2i32(E == 0)
	bx = gb
	goto M
N:
	if aJ != 0 {
		dB = F
		dC = bw
		dD = aJ
		bU = bx
		dE = w
		dF = x
		goto al
	}
	t = c + 8
	goto O
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cL = cK + 8
	ge = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cM = base.B2i32(cL != ge)
	if cM == 0 {
		goto bd
	}
be:
	aK = cK
	bz = cL
	bA = cM
	goto R
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto be
S:
	bB = 0
	gg = m.G1
	if gg == 2 {
		goto bf
	}
	G = aK
	cO = bB
bg:
	gn = m.G1
	if gn == 2 {
		goto bh
	}
	cP = bB
bi:
	gv = m.G1
	if gv == 0 {
		goto bj
	}
	bC = bB
	X = cO
bk:
	gw = m.G1
	if gw == 0 {
		goto bl
	}
	cR = bC
bm:
	gy = m.G1
	if gy == 0 {
		goto bn
	}
bo:
	gF = m.G1
	cW = 0
	if base.B2i32(gF == cW)|base.B2i32(cP == cW) != 0 {
		goto bp
	}
bq:
	gH = m.G1
	if gH == 0 {
		goto br
	}
bs:
	gI = m.G1
	if gI == 0 {
		goto bt
	}
b:
	gJ = m.G1
	if gJ == 0 {
		goto bu
	}
k:
	gT = m.G1
	if gT == 1 {
		e = c
		f = aK
		g = bz
		h = bA
		i = q
		j = t
		k = by
		l = 3
		goto a
	}
	goto T
bf:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(cN)))
	gm = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	G = gl
	cO = gm
	goto bg
bv:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cX
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = G
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = X
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	goto k
bh:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cP = gu
	goto bi
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bC = base.B2i32(cQ == 0)
	X = cQ
	goto bk
bl:
	if bC != 0 {
		goto b
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	cR = base.B2i32(gx != 1)
	goto bm
bn:
	if cR != 0 {
		goto bs
	}
	gz = *(*int32)(unsafe.Add(a, _consts[5]))
	cS = X - gz
	if uint32(cS) <= 131071 {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	gC = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = gC
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == cT {
		goto bo
	}
	Y = aL - 8
	gD = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	cU = X - gD
	if 131071 < uint32(cU) {
		aL = Y
		goto bx
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cV = int32(int64(gE) | int64(int32(1)<<(uint(int32(uint32(cU)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV
	if Y == cT {
		goto b
	}
	if cV != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1440(m, 18702648, Y)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	gA = 18702648
	gB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(int64(gB) | int64(int32(1)<<(uint(int32(uint32(cS)>>12))%32)))
	goto b
bp:
	cX = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16936489, cX)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bv
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	Fn4434(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	goto k
U:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aM != t {
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
		gV = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(aM)+12)) = gV
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
		bD = *(*int32)(unsafe.Add(a, uint32(aN)))
		*(*int32)(unsafe.Add(a, uint32(c))) = bD
		cZ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
		aO = aN
		r = bD
		z = cZ
		Z = base.B2i32(bD != cZ)
		goto V
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ep
	be = q
	goto c
W:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bL = aO
bz:
	hJ = m.G1
	if hJ == 0 {
		A = bL
		aY = z
		ai = Z
		goto g
	}
	bM = bL
	goto X
by:
	H = 0
	gY = m.G1
	if gY == 2 {
		goto bA
	}
	aP = H
	c1 = H
	c2 = H
	c3 = H
	c4 = H
bB:
	g8 = m.G1
	if g8 == 2 {
		goto bC
	}
	aQ = H
bD:
	hf = m.G1
	if hf == 0 {
		goto bE
	}
	ab = c1
	ac = c2
	ad = c3
	aR = c4
bF:
	hj = m.G1
	if hj == 0 {
		goto bG
	}
	aS = aP
bH:
	hk = m.G1
	c9 = 0
	if base.B2i32(hk == c9)|base.B2i32(aQ == c9) != 0 {
		goto bI
	}
	ae = ab
bJ:
	hn = m.G1
	if hn == 0 {
		goto bK
	}
	I = aS
	db = ae
bL:
	ho = m.G1
	if ho == 0 {
		goto bM
	}
	aT = db
bN:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aQ == 1) != 0 {
		goto bO
	}
	J = aT
bP:
	hs = m.G1
	if hs == 0 {
		goto bQ
	}
	bF = ac
bR:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aQ == 2) != 0 {
		goto bS
	}
	bG = I
bT:
	hw = m.G1
	if hw == 0 {
		goto bU
	}
bV:
	df = J
bW:
	hy = m.G1
	if hy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hI = m.G1
	if hI == 1 {
		e = c
		f = aO
		g = r
		h = z
		i = q
		j = t
		k = Z
		l = 4
		goto a
	}
	bL = dg
	goto bz
bA:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 20
	g2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aP = g3
	c1 = g7
	c2 = g4
	c3 = g5
	c4 = g6
	goto bB
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bK
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bH
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aR
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	dg = 0
	goto l
bC:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	aQ = he
	goto bD
bE:
	hg = m.G0
	c5 = hg - 16
	m.G0 = c5
	c6 = aP + 17
	c7 = 24
	if uint32(c7) < uint32(c6) {
		goto bY
	}
	bE = c7
bZ:
	m.StepsLeft = b - 1
	hh = Fn4472(m, bE)
	a = m.M
	b = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = base.B2i32(hh == 0)
	ac = bE
	ad = c5
	aR = hi
	goto bF
bY:
	bE = c6
	goto bZ
bG:
	if ab != 0 {
		I = aP
		db = ab
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c8
	aS = c8
	goto bH
bI:
	m.StepsLeft = b - 1
	hl = Fn4356(m, aS, aR, 5, ac)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bH = aS
		bI = ab
		bJ = ac
		bK = 0
		goto e
	}
	ae = hl
	goto bJ
bK:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+16))) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = da
	df = ae
	goto bW
bM:
	dc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dc
	aT = dc
	goto bN
bO:
	m.StepsLeft = b - 1
	hq = Fn4356(m, aT, aR, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dd = 1
	hr = m.G1
	if hr == dd {
		bH = I
		bI = aT
		bJ = ac
		bK = dd
		goto e
	}
	J = hq
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	bF = J + 16
	goto bR
bS:
	de = 1
	m.StepsLeft = b - 1
	hu = Fn4508(m, I, de)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == de {
		bH = I
		bI = J
		bJ = bF
		bK = 2
		goto e
	}
	bG = hu
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(hx)
	goto bV
bX:
	m.G0 = ad + 16
	dg = df
	goto l
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	ag = dh
	K = base.B2i32(dh == 0)
	goto Z
aa:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 5) != 0 {
		goto b0
	}
	bO = ag
b1:
	ii = m.G1
	if ii == 0 {
		A = bO
		aY = z
		ai = K
		goto g
	}
	bP = bO
	goto ab
b0:
	dj = 0
	hN = m.G1
	if hN == 2 {
		goto b2
	}
	ah = ag
	dl = dj
b3:
	hU = m.G1
	if hU == 2 {
		goto b4
	}
	dm = dj
b5:
	h1 = m.G1
	if h1 == 0 {
		goto b6
	}
	bN = dl
b7:
	h3 = m.G1
	dn = 0
	if base.B2i32(h3 == dn)|base.B2i32(dm == dn) != 0 {
		goto b8
	}
	do = ah
b9:
	h6 = m.G1
	if h6 == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ih = m.G1
	if ih == 1 {
		e = c
		f = ag
		g = r
		h = z
		i = q
		j = t
		k = K
		l = 5
		goto a
	}
	bO = dq
	goto b1
b2:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(dk)))
	hT = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	ah = hS
	dl = hT
	goto b3
cb:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = ah
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = bN
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 8
	dq = 0
	goto m
b4:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dm = h0
	goto b5
b6:
	m.StepsLeft = b - 1
	h2 = Fn5948(m, ah)
	a = m.M
	b = m.StepsLeft
	bN = h2
	goto b7
b8:
	m.StepsLeft = b - 1
	h4 = Fn7447(m, bN, ah)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cb
	}
	do = h4
	goto b9
ca:
	dq = do
	goto m
ac:
	aU = z
	goto ad
ae:
	bQ = 0
	il = m.G1
	if il == 2 {
		goto cc
	}
	aW = r
	bR = aU
	dr = bQ
	ds = bQ
cd:
	iu = m.G1
	if iu == 2 {
		goto ce
	}
	dt = bQ
cf:
	iB = m.G1
	if iB == 0 {
		goto cg
	}
	bS = dr
	bT = ds
ch:
	iE = m.G1
	du = 0
	if base.B2i32(iE == du)|base.B2i32(dt == du) != 0 {
		goto ci
	}
	dv = aW
cj:
	iH = m.G1
	if iH == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iR = m.G1
	if iR == 1 {
		e = c
		f = bP
		g = r
		h = aU
		i = q
		j = t
		k = K
		l = 6
		goto a
	}
	dx = dw
	goto af
cc:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(aV)))
	ir = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	is = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	it = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = iq
	bR = ir
	dr = it
	ds = is
	goto cd
cl:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bS
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	dw = 0
	goto n
ce:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dt = iA
	goto cf
cg:
	iC = *(*int32)(unsafe.Add(a, _consts[3]))
	iD = *(*int32)(unsafe.Add(a, _consts[4]))
	bS = iD
	bT = iC
	goto ch
ci:
	m.StepsLeft = b - 1
	iF = Fn7417(m, bS, aW, bR, bT)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto cl
	}
	dv = iF
	goto cj
ck:
	dw = dv
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto ah
ai:
	dy = 1
	m.StepsLeft = b - 1
	iU = Fn8516(m, R, S, dy, p)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == dy {
		e = c
		f = A
		g = r
		h = aY
		i = q
		j = t
		k = ai
		l = 7
		goto a
	}
	dz = iU
	goto aj
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cH = A
	cI = r
	cJ = dA
	q = q + dA
	by = ai
	goto P
am:
	bV = c + 8
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iY = base.B2i32(bV == bW)
	if bV == bW {
		be = bU
		goto c
	}
	dG = iY
	dH = bW
	B = bV
	goto an
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bY)))
	a0 = dM
	s = bY
	D = dL
	aj = base.B2i32(dL != dM)
	goto aq
ar:
	dN = i0
	goto as
at:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 8) != 0 {
		goto cm
	}
	b6 = a0
cn:
	jN = m.G1
	if jN == 0 {
		as = b6
		cd = D
		bb = aj
		bc = aZ
		goto h
	}
	a6 = b6
	goto au
cm:
	L = 0
	i2 = m.G1
	if i2 == 2 {
		goto co
	}
	a1 = L
	dO = L
	dP = L
	dQ = L
	dR = L
cp:
	jc = m.G1
	if jc == 2 {
		goto cq
	}
	a2 = L
cr:
	jj = m.G1
	if jj == 0 {
		goto cs
	}
	al = dO
	am = dP
	an = dQ
	a3 = dR
ct:
	jn = m.G1
	if jn == 0 {
		goto cu
	}
	a4 = a1
cv:
	jo = m.G1
	dW = 0
	if base.B2i32(jo == dW)|base.B2i32(a2 == dW) != 0 {
		goto cw
	}
	ao = al
cx:
	jr = m.G1
	if jr == 0 {
		goto cy
	}
	N = a4
	dY = ao
cz:
	js = m.G1
	if js == 0 {
		goto cA
	}
	a5 = dY
cB:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(a2 == 1) != 0 {
		goto cC
	}
	O = a5
cD:
	jw = m.G1
	if jw == 0 {
		goto cE
	}
	b0 = am
cF:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(a2 == 2) != 0 {
		goto cG
	}
	b1 = N
cH:
	jA = m.G1
	if jA == 0 {
		goto cI
	}
cJ:
	d2 = O
cK:
	jC = m.G1
	if jC == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jM = m.G1
	if jM == 1 {
		e = a0
		f = s
		g = D
		h = B
		i = C
		j = aj
		k = aZ
		l = 8
		goto a
	}
	b6 = d3
	goto cn
co:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 20
	i6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a1 = i7
	dO = jb
	dP = i8
	dQ = i9
	dR = ja
	goto cp
f:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = b5
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a3
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 20
	d3 = 0
	goto o
cq:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	a2 = ji
	goto cr
cs:
	jk = m.G0
	dS = jk - 16
	m.G0 = dS
	dT = a1 + 17
	dU = 24
	if uint32(dU) < uint32(dT) {
		goto cM
	}
	bZ = dU
cN:
	m.StepsLeft = b - 1
	jl = Fn4472(m, bZ)
	a = m.M
	b = m.StepsLeft
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	al = base.B2i32(jl == 0)
	am = bZ
	an = dS
	a3 = jm
	goto ct
cM:
	bZ = dT
	goto cN
cu:
	if al != 0 {
		N = a1
		dY = al
		goto cz
	}
	dV = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dV
	a4 = dV
	goto cv
cw:
	m.StepsLeft = b - 1
	jp = Fn4356(m, a4, a3, 5, am)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		b2 = a4
		b3 = al
		b4 = am
		b5 = 0
		goto f
	}
	ao = jp
	goto cx
cy:
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+16))) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = dX
	d2 = ao
	goto cK
cA:
	dZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dZ
	a5 = dZ
	goto cB
cC:
	m.StepsLeft = b - 1
	ju = Fn4356(m, a5, a3, 8197, 24)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	jv = m.G1
	if jv == d0 {
		b2 = N
		b3 = a5
		b4 = am
		b5 = d0
		goto f
	}
	O = ju
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(O+20))) = N
	*(*int64)(unsafe.Add(a, uint32(O+12))) = 0
	b0 = O + 16
	goto cF
cG:
	d1 = 1
	m.StepsLeft = b - 1
	jy = Fn4508(m, N, d1)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == d1 {
		b2 = N
		b3 = O
		b4 = b0
		b5 = 2
		goto f
	}
	b1 = jy
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(jB)
	goto cJ
cL:
	m.G0 = an + 16
	d3 = d2
	goto o
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = d4
	Q = base.B2i32(d4 == 0)
	goto aw
ax:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 9) != 0 {
		goto cO
	}
	b8 = a6
cP:
	kl = m.G1
	if kl == 0 {
		as = b8
		cd = D
		bb = P
		bc = Q
		goto h
	}
	ar = b8
	goto ay
cO:
	d6 = 0
	jR = m.G1
	if jR == 2 {
		goto cQ
	}
	aq = P
	d8 = d6
cR:
	jY = m.G1
	if jY == 2 {
		goto cS
	}
	d9 = d6
cT:
	j5 = m.G1
	if j5 == 0 {
		goto cU
	}
	b7 = d8
cV:
	j7 = m.G1
	ea = 0
	if base.B2i32(j7 == ea)|base.B2i32(d9 == ea) != 0 {
		goto cW
	}
	eb = aq
cX:
	ka = m.G1
	if ka == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kk = m.G1
	if kk == 1 {
		e = a6
		f = s
		g = D
		h = B
		i = C
		j = P
		k = Q
		l = 9
		goto a
	}
	b8 = ed
	goto cP
cQ:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(d7)))
	jX = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	aq = jW
	d8 = jX
	goto cR
cZ:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aq
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = b7
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 8
	ed = 0
	goto p
cS:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	d9 = j4
	goto cT
cU:
	m.StepsLeft = b - 1
	j6 = Fn5948(m, aq)
	a = m.M
	b = m.StepsLeft
	b7 = j6
	goto cV
cW:
	m.StepsLeft = b - 1
	j8 = Fn7447(m, b7, aq)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto cZ
	}
	eb = j8
	goto cX
cY:
	ed = eb
	goto p
az:
	a7 = D
	goto aA
aB:
	b9 = 0
	ko = m.G1
	if ko == 2 {
		goto c0
	}
	a9 = ar
	ca = a7
	ee = b9
	ef = b9
c1:
	kx = m.G1
	if kx == 2 {
		goto c2
	}
	eg = b9
c3:
	kE = m.G1
	if kE == 0 {
		goto c4
	}
	cb = ee
	cc = ef
c5:
	kH = m.G1
	eh = 0
	if base.B2i32(kH == eh)|base.B2i32(eg == eh) != 0 {
		goto c6
	}
	ei = a9
c7:
	kK = m.G1
	if kK == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kU = m.G1
	if kU == 1 {
		e = ar
		f = s
		g = a7
		h = B
		i = C
		j = P
		k = Q
		l = 10
		goto a
	}
	ek = ej
	goto aC
c0:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 16
	ks = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(a8)))
	ku = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = kt
	ca = ku
	ee = kw
	ef = kv
	goto c1
c9:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cb
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	ej = 0
	goto q
c2:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	eg = kD
	goto c3
c4:
	kF = *(*int32)(unsafe.Add(a, _consts[3]))
	kG = *(*int32)(unsafe.Add(a, _consts[4]))
	cb = kG
	cc = kF
	goto c5
c6:
	m.StepsLeft = b - 1
	kI = Fn7417(m, cb, a9, ca, cc)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto c9
	}
	ei = kI
	goto c7
c8:
	ej = ei
	goto q
aD:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
	bd = p + 16
	goto aE
aF:
	el = 1
	m.StepsLeft = b - 1
	kX = Fn8516(m, R, S, el, bd)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == el {
		e = as
		f = s
		g = bd
		h = B
		i = C
		j = bb
		k = bc
		l = 11
		goto a
	}
	em = kX
	goto aG
aH:
	k0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	en = C + k0
	k1 = base.B2i32(s != B)
	if s != B {
		dI = k1
		bX = s
		dJ = em
		C = en
		dK = bb
		aZ = bc
		goto ao
	}
	eo = en
	goto aI
aJ:
	m.G0 = p + 48
	m.StepsLeft = b
	return be
}
func Fn1431(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bR, bS, bT, bU, bV, D, bW, bX, bY, bZ, b0, c, t, ar, aY int32
	var u, b1, b2, b3, b4, b5, b6, b7, f, b8, aZ, E, Y, b9, a0, as int32
	var ca, a1, a2, Z, cb, a3, at, cc, cd, ce, cf, cg, F, ch, ci, cj int32
	var ck, cl, au, av, aa, a4, a5, cm, cn, co, cp, cq, cr, cs, a6, ct int32
	var cu, aw, a7, cv, cw, cx, ax, ay, cy, a8, cz, cA, a9, cB, cC, cD int32
	var cE, cF, cG, cH, G, cI, cJ, cK, ba, cL, d, cM, v, cN, cO, bb int32
	var bc, az, i, j, cP, ab, aA, aB, cQ, bd, cR, cS, w, cT, be, aC int32
	var H, cU, bf, bg, e, aD, x, I, cV, ac, aE, aF, cW, cX, cY, bh int32
	var cZ, bi, aG, s, c0, c1, c2, J, c3, ad, aH, c4, c5, c6, c7, c8 int32
	var c9, ae, da, db, dc, dd, y, aI, g, af, de, df, dg, dh, di, dj int32
	var dk, K, dl, bj, L, bk, dm, dn, bl, aJ, do, dp, dq, dr, ds, bm int32
	var dt, du, z, bn, dv, dw, dx, dy, dz, dA, dB, aK, dC, bo, ag, bp int32
	var dD, ah, dE, bq, dF, dG, aL, dH, N, br, dI, dJ, aM, dK, dL, bs int32
	var dM, bt, dN, bu, bv, bw, dO, dP, dQ, dR, dS, dT, bx, dU, dV, dW int32
	var aN, dX, h, dY, dZ, by, d0, O, d1, bz, ai, d2, aO, d3, d4, d5 int32
	var d6, d7, bA, d8, d9, A, bB, ea, eb, ec, ed, ee, ef, eg, aP, eh int32
	var bC, aj, bD, ei, ak, ej, bE, ek, el, aQ, em, P, bF, en, eo, aR int32
	var ep, eq, bG, er, bH, es, bI, bJ, bK, et, eu, ev, ew, ex, ey, bL int32
	var ez, eA, eB, aS, eC, B, eD, aT, eE, eF, eG, al, am, an, ao, eH int32
	var eI, eJ, eK, eL, eM, ap, eN, eO, eP, eQ, eR, C, Q, R, S, eS int32
	var eT, eU, bM, aU, aV, aW, eV, eW, aq, eX, eY, eZ, T, U, V, W int32
	var e0, e1, e2, bN, bO, bP, bQ, e3, e4, aX, e5, e6, e7, k, l, n int32
	var o, p, q, e8, e9, fa, fb, fc, fd, X, fe, ff, fg int32
	var fh int64
	r = 0
	bR = m.G1
	if bR == 2 {
		goto n
	}
	c = l0
	t = r
	ar = r
	aY = r
	u = r
o:
	b1 = m.G1
	if b1 == 2 {
		goto p
	}
	f = r
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	Z = aY
s:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(f == a3) != 0 {
		goto t
	}
	d = ar
u:
	cM = m.G1
	if cM != 0 {
		goto v
	}
	v = base.B2i32(c == 0)
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	az = t
	i = v
	j = u
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aB = az
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	w = aB
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	e = c
	aD = w
	x = i
	I = j
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	aF = aD
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	cY = m.G1
	if cY == 0 {
		goto L
	}
	bh = aF
M:
	cZ = m.G1
	if cZ == 0 {
		goto N
	}
	ad = bh
	aH = I
O:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
Q:
	eR = m.G1
	if eR == 0 {
		goto R
	}
	C = e
	Q = ad
	R = x
	S = aH
e:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	eU = m.G1
	if eU == 0 {
		goto U
	}
	bM = C
	aU = Q
	aV = R
	aW = S
V:
	eV = m.G1
	if eV == 0 {
		goto W
	}
	aq = bM
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	eZ = m.G1
	if eZ == 0 {
		goto aa
	}
	T = aq
	U = aU
	V = aV
	W = aW
f:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
	bN = T
	bO = U
	bP = V
	bQ = W
ae:
	e3 = m.G1
	if e3 == 0 {
		goto af
	}
	aX = bN
ag:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	e7 = m.G1
	if e7 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c = bW
	t = bX
	ar = b0
	aY = bY
	u = bZ
	goto o
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = p
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	m.StepsLeft = b
	return 0
p:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	f = b7
	goto q
r:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	E = c + 4
c:
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y == 0 {
		goto ak
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b9&8220 != 0 {
		goto al
	}
	a1 = Y
am:
	a2 = a1
an:
	Z = a2
	goto s
j:
	switch c {
	case 0:
		E = 18728596
		goto c
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if c&1 != 0 {
		goto aq
	}
	aZ = 18730076
ar:
	E = aZ
	goto c
ap:
	E = 18728592
	goto c
ao:
	E = 18728588
	goto c
aq:
	aZ = 18728524
	goto ar
ak:
	a2 = 0
	goto an
al:
	a0 = Y
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if ca&8220 != 0 {
		a0 = as
		goto as
	}
	a1 = as
	goto am
t:
	at = 0
	cc = m.G1
	if cc == 2 {
		goto at
	}
	au = Z
	av = 20
	aa = 17920772
	a4 = at
	a5 = at
au:
	cm = m.G1
	if cm == 2 {
		goto av
	}
	a6 = at
aw:
	ct = m.G1
	if ct == 0 {
		goto ax
	}
	ax = a4
	ay = a5
ay:
	cy = m.G1
	a8 = 0
	if base.B2i32(cy == a8)|base.B2i32(a6 == a8) != 0 {
		goto az
	}
	a9 = aa
aA:
	cB = m.G1
	if cB == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cL = m.G1
	if cL == 1 {
		k = c
		l = t
		n = ar
		o = Z
		p = u
		q = 0
		goto a
	}
	d = ba
	goto u
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+16))
	au = ch
	av = ci
	aa = cj
	a4 = cl
	a5 = ck
	goto au
aC:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ax
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	ba = 0
	goto k
av:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a6 = cs
	goto aw
ax:
	cu = m.G0
	aw = cu - 16
	m.G0 = aw
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a7
	cv = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+328)))
	ax = cx
	ay = aw
	goto ay
az:
	m.StepsLeft = b - 1
	cz = Fn4368(m, ax, au, av, aa)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aC
	}
	a9 = cz
	goto aA
aB:
	m.G0 = ay + 16
	ba = a9
	goto k
v:
	v = Z
	goto w
x:
	if v != 0 {
		C = c
		Q = t
		R = v
		S = u
		goto e
	}
	if c&3 != 0 {
		C = c
		Q = t
		R = v
		S = u
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO&31 != 12 {
		C = c
		Q = t
		R = v
		S = u
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = bb & -2
	az = bc
	i = bc
	j = bb
	goto y
z:
	ab = az
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17920772 {
		w = ab
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aA != 0 {
		ab = aA
		goto aD
	}
	aB = aA
	goto A
B:
	m.StepsLeft = b - 1
	Fn3913(m, i, 17920772)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cR = m.G1
	if cR == bd {
		k = c
		l = aB
		n = d
		o = i
		p = j
		q = bd
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	be = c + 20
	if j&1 == 0 {
		goto aE
	}
	H = be
aF:
	if d == 0 {
		T = H
		U = w
		V = i
		W = j
		goto f
	}
	if d&3 != 0 {
		T = H
		U = w
		V = i
		W = j
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if cU&31 != 12 {
		T = H
		U = w
		V = i
		W = j
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = bf & -2
	e = H
	aD = bg
	x = bg
	I = bf
	goto G
aE:
	aC = *(*int32)(unsafe.Add(a, uint32(be)))
	if aC == 0 {
		bM = aC
		aU = w
		aV = i
		aW = j
		goto V
	}
	H = aC
	goto aF
H:
	ac = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 17920772 {
		bh = ac
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if aE != 0 {
		ac = aE
		goto aG
	}
	aF = aE
	goto I
J:
	m.StepsLeft = b - 1
	Fn3913(m, x, 17920772)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = e
		l = aF
		n = d
		o = x
		p = I
		q = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bi = d + 20
	if I&1 == 0 {
		goto aH
	}
	s = bi
aI:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(s)+14)) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c2
	fh = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fh
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != 0 {
		goto aJ
	}
aK:
	ad = s
	aH = J
	goto O
aH:
	aG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if aG == 0 {
		bN = e
		bO = aG
		bP = x
		bQ = I
		goto ae
	}
	s = aG
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c3 + 1
	goto aK
P:
	c5 = m.G1
	if c5 == 2 {
		goto aL
	}
	y = e
	aI = r
	g = ad
	af = d
aM:
	de = m.G1
	if de == 2 {
		goto aN
	}
	K = r
aO:
	dl = m.G1
	if dl != 0 {
		goto aP
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	L = bj
	bk = base.B2i32(bj != 2)
aQ:
	dm = m.G1
	if bk|dm == 0 {
		goto aR
	}
	dn = m.G1
	bl = 0
	if base.B2i32(dn == bl)|base.B2i32(K == bl) != 0 {
		goto aS
	}
	h = L
aT:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
aV:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(K == 1) != 0 {
		goto aW
	}
aX:
	O = h
g:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
	ai = y
aZ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 2) != 0 {
		goto a0
	}
	B = ai
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	aT = g
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
a5:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(K == 3) != 0 {
		goto a6
	}
b:
	eQ = m.G1
	if eQ == 1 {
		k = e
		l = ad
		n = d
		o = x
		p = aH
		q = 3
		goto a
	}
	goto Q
aL:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ae)))
	db = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = dd
	aI = dc
	g = db
	af = da
	goto aM
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ao
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = af
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = am
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	goto b
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	K = dk
	goto aO
aP:
	L = aI
	bk = aI
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	O = L
	goto g
aS:
	aJ = 0
	do = m.G1
	if do == 2 {
		goto a7
	}
	z = L
	bn = aJ
a8:
	dv = m.G1
	if dv == 2 {
		goto a9
	}
	aK = aJ
ba:
	dC = m.G1
	if dC == 0 {
		goto bb
	}
	ag = bn
	bp = aJ
bc:
	dD = m.G1
	if dD == 0 {
		goto bd
	}
	ah = ag
be:
	dE = m.G1
	bq = 0
	if base.B2i32(dE == bq)|base.B2i32(aK == bq) != 0 {
		goto bf
	}
	aL = z
bg:
	dH = m.G1
	if dH == 0 {
		goto bh
	}
	N = aL
	br = ah
bi:
	dI = m.G1
	if dI == 0 {
		goto bj
	}
	aM = br
bk:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(aK == 1) != 0 {
		goto bl
	}
	bt = N
bm:
	dN = m.G1
	if dN == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dX = m.G1
	if dX == 1 {
		al = y
		am = L
		an = g
		ao = 0
		goto d
	}
	h = aN
	goto aT
a7:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	du = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	z = dt
	bn = du
	goto a8
l:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bw
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	aN = 0
	goto h
a9:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aK = dB
	goto ba
bb:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = bo
	bp = bo & 32768
	goto bc
bd:
	if bp != 0 {
		N = z
		br = ag
		goto bi
	}
	ah = int32(uint32(ag)>>16) & 15
	goto be
bf:
	m.StepsLeft = b - 1
	dF = Fn4637(m, z, ah)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bu = z
		bv = ah
		bw = 0
		goto l
	}
	aL = dF
	goto bg
bh:
	aN = aL
	goto h
bj:
	dJ = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aM = dJ
	goto bk
bl:
	m.StepsLeft = b - 1
	dL = Fn4637(m, N, aM)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dM = m.G1
	if dM == bs {
		bu = N
		bv = aM
		bw = bs
		goto l
	}
	bt = dL
	goto bm
bn:
	aN = bt
	goto h
aU:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		O = h
		goto g
	}
	if h&3 != 0 {
		O = h
		goto g
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4361(m, af, h)
	a = m.M
	b = m.StepsLeft
	by = 1
	d0 = m.G1
	if d0 == by {
		al = y
		am = h
		an = g
		ao = by
		goto d
	}
	goto aX
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bz != 2 {
		ai = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	goto b
a0:
	aO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bo
	}
	A = ai
	bB = aO
bp:
	ea = m.G1
	if ea == 2 {
		goto bq
	}
	aP = aO
br:
	eh = m.G1
	if eh == 0 {
		goto bs
	}
	aj = bB
	bD = aO
bt:
	ei = m.G1
	if ei == 0 {
		goto bu
	}
	ak = aj
bv:
	ej = m.G1
	bE = 0
	if base.B2i32(ej == bE)|base.B2i32(aP == bE) != 0 {
		goto bw
	}
	aQ = A
bx:
	em = m.G1
	if em == 0 {
		goto by
	}
	P = aQ
	bF = ak
bz:
	en = m.G1
	if en == 0 {
		goto bA
	}
	aR = bF
bB:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aP == 1) != 0 {
		goto bC
	}
	bH = P
bD:
	es = m.G1
	if es == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		al = ai
		am = O
		an = g
		ao = 2
		goto d
	}
	B = aS
	goto a1
bo:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	A = d8
	bB = d9
	goto bp
m:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bK
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	aS = 0
	goto i
bq:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aP = eg
	goto br
bs:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = bC
	bD = bC & 32768
	goto bt
bu:
	if bD != 0 {
		P = A
		bF = aj
		goto bz
	}
	ak = int32(uint32(aj)>>16) & 15
	goto bv
bw:
	m.StepsLeft = b - 1
	ek = Fn4637(m, A, ak)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bI = A
		bJ = ak
		bK = 0
		goto m
	}
	aQ = ek
	goto bx
by:
	aS = aQ
	goto i
bA:
	eo = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aR = eo
	goto bB
bC:
	m.StepsLeft = b - 1
	eq = Fn4637(m, P, aR)
	a = m.M
	b = m.StepsLeft
	bG = 1
	er = m.G1
	if er == bG {
		bI = P
		bJ = aR
		bK = bG
		goto m
	}
	bH = eq
	goto bD
bE:
	aS = bH
	goto i
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	aT = base.B2i32(B == 0)
	goto a3
a4:
	if aT != 0 {
		goto b
	}
	if B&3 != 0 {
		goto b
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4361(m, af, B)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		al = B
		am = O
		an = aT
		ao = 3
		goto d
	}
	goto b
R:
	m.StepsLeft = b
	return d
S:
	m.StepsLeft = b - 1
	Fn3914(m, C, 16778581)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		k = C
		l = Q
		n = d
		o = R
		p = S
		q = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eW = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = eW
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3887(m, aq, 16797410, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = aq
		l = aU
		n = d
		o = aV
		p = aW
		q = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn3914(m, d, 16778581)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		k = T
		l = U
		n = d
		o = V
		p = W
		q = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = e4
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3887(m, aX, 16797410, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = aX
		l = bO
		n = d
		o = bP
		p = bQ
		q = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1448(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bD, bE, bF, bG, bH, bI, bJ, h, bK, bL, bM, bN, bO, bP, bQ int32
	var A, bR, aH, B, bS, bT, bU, bV, bW, C, bX, bY, bZ, b0, f, aI int32
	var aJ, aK, b1, b2, b3, b4, b5, b6, b7, q, b8, aL, aM, ao, D, E int32
	var b9, aN, r, aO, ca, cb, F, cc, aP, cd, ce, G, aQ, aR, aS, ap int32
	var H, cf, cg, I, ch, aT, ci, cj, ck, J, cl, cm, cn, co, aq, cp int32
	var cq, K, L, N, O, cr, cs, ct, cu, cv, cw, P, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, Q, cH, cI, cJ, cK, aU, s, c, R, cL int32
	var cM, cN, cO, cP, cQ, cR, g, cS, cT, S, cU, aV, cV, cW, cX, T int32
	var cY, aW, cZ, c0, aX, t, U, c1, V, aY, aZ, p, i, a0, c2, c3 int32
	var W, c4, c5, c6, c7, X, c8, c9, da, Y, a1, a2, a3, ar, u, as int32
	var db, a4, dc, Z, v, dd, de, df, dg, dh, di, w, dj, dk, dl, dm int32
	var dn, a5, a6, a7, aa, ab, do, dp, dq, dr, ds, dt, du, a8, dv, dw int32
	var a9, at, d, dx, au, ba, av, bb, bc, dy, x, bd, dz, ac, aw, dA int32
	var dB, be, dC, dD, dE, dF, bf, dG, bg, dH, ax, bh, bi, dI, ay, bj int32
	var bk, bl, bm, bn, bo, bp, az, ad, dJ, dK, ae, af, dL, bq, dM, dN int32
	var br, dO, dP, dQ, dR, dS, dT, dU, y, dV, dW, dX, dY, dZ, d0, ag int32
	var d1, d2, d3, d4, aA, d5, d6, j, k, l, n, o, d7, d8, d9, ea int32
	var eb, ec, ah, ed, ee, ef, bs, eg, eh, ei, aB, ej, ai, ek, el, em int32
	var en, eo, aj, ep, eq, er, es, z, bt, bu, bv, et, eu, ev, ew, ex int32
	var ey, ez, bw, eA, eB, bx, by, aC, ak, bz, bA, eC, bB, al, aD, eD int32
	var am, eE, eF, eG, aE, eH, eI, eJ, eK, eL, eM, eN, an, eO, eP, eQ int32
	var eR, aF, aG, eS, eT, eU, eV, eW, bC, eX, eY, eZ, e0, e1 int32
	e = 0
	bD = m.G1
	if bD == 2 {
		goto k
	}
	h = l0
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	A = e
n:
	bR = m.G1
	aH = 0
	if base.B2i32(bR == aH)|base.B2i32(A == aH) != 0 {
		goto o
	}
p:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 1) != 0 {
		goto q
	}
r:
	eh = m.G1
	if eh == 0 {
		goto s
	}
	aB = h
t:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(A == 2) != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = bJ
	goto l
d:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = aG
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bC
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = aF
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + bC
	m.StepsLeft = b
	return
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	A = bQ
	goto n
o:
	B = 0
	bS = m.G1
	if bS == 2 {
		goto w
	}
	f = h
	aI = B
	aJ = B
	aK = B
x:
	b1 = m.G1
	if b1 == 2 {
		goto y
	}
	q = B
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
	ao = aI
	D = aJ
	E = aK
B:
	b9 = m.G1
	if E != 0 {
		goto C
	}
	aN = 1
D:
	if aN != 0 {
		goto E
	}
	ap = ao
	H = E
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	I = ap
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
J:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	J = I
L:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(q == 2) != 0 {
		goto M
	}
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aq = f
P:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(q == 3) != 0 {
		goto Q
	}
e:
	cA = m.G1
	if cA == 1 {
		aF = h
		aG = 0
		goto d
	}
	goto p
w:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f = bX
	aI = bY
	aJ = b0
	aK = bZ
	goto x
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = D
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	goto e
y:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	q = b7
	goto z
A:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aM = f + 8
	ao = aL
	D = aM
	E = base.B2i32(aL == aM)
	goto B
C:
	aN = b9
	goto D
E:
	r = ao
	aO = E
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto S
	}
	F = aO
T:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(q == aP) != 0 {
		goto U
	}
V:
	ce = m.G1
	if ce == 0 {
		goto W
	}
	aR = r
	aS = F
X:
	ap = aR
	H = aS
	goto F
S:
	cb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	F = cb
	goto T
U:
	m.StepsLeft = b - 1
	Fn4407(m, F)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		K = f
		L = r
		N = F
		O = 0
		goto b
	}
	goto V
W:
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = base.B2i32(D != G)
	if D != G {
		r = G
		aO = aQ
		goto R
	}
	aR = G
	aS = aQ
	goto X
G:
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	I = cg
	goto H
I:
	m.StepsLeft = b - 1
	Fn4407(m, I)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		K = f
		L = I
		N = H
		O = aT
		goto b
	}
	goto J
K:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+52))
	J = ck
	goto L
M:
	m.StepsLeft = b - 1
	Fn4407(m, J)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		K = f
		L = J
		N = H
		O = 2
		goto b
	}
	goto N
O:
	co = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aq = co
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4407(m, aq)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		K = aq
		L = J
		N = H
		O = 3
		goto b
	}
	goto e
q:
	cC = m.G1
	if cC == 2 {
		goto Y
	}
	aU = e
	s = e
	c = h
	R = e
Z:
	cL = m.G1
	if cL == 2 {
		goto aa
	}
	g = e
ab:
	cS = m.G1
	if cS == 0 {
		goto ac
	}
	S = aU
ad:
	cU = m.G1
	aV = 0
	if base.B2i32(cU == aV)|base.B2i32(g == aV) != 0 {
		goto ae
	}
af:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	T = S
ah:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	t = T
	U = R
al:
	c1 = m.G1
	if c1 == 0 {
		goto am
	}
	aZ = s
	p = U
an:
	i = t
	a0 = aZ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto ap
	}
	W = a0
aq:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 2) != 0 {
		goto ar
	}
as:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	X = W
au:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 3) != 0 {
		goto av
	}
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	a2 = i
	a3 = X
ay:
	ar = a2
	u = a3
	as = p
f:
	db = m.G1
	if db == 0 {
		goto az
	}
	Z = ar
	v = as
aA:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto aB
	}
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
	ag = Z
aE:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 5) != 0 {
		goto aF
	}
aG:
	d3 = m.G1
	if d3 == 0 {
		goto aH
	}
	aA = c
aI:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 6) != 0 {
		goto aJ
	}
g:
	bs = 1
	eg = m.G1
	if eg == bs {
		aF = h
		aG = bs
		goto d
	}
	goto r
Y:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aU = cI
	s = cK
	c = cH
	R = cJ
	goto Z
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = l
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = k
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	goto g
aa:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto ab
ac:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+356))
	S = cT
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4407(m, S)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = S
		k = s
		l = c
		n = R
		o = 0
		goto a
	}
	goto af
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+360))
	T = cX
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4407(m, T)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cZ = m.G1
	if cZ == aW {
		j = T
		k = s
		l = c
		n = R
		o = aW
		goto a
	}
	goto aj
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	t = aX
	U = base.B2i32(aX == 0)
	goto al
am:
	if U != 0 {
		ar = t
		u = s
		as = U
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aY = base.B2i32(V == 0)
	if V == 0 {
		ar = t
		u = aY
		as = V
		goto f
	}
	aZ = aY
	p = V<<4 + t
	goto an
ap:
	c3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	W = c3
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4407(m, W)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = i
		k = W
		l = c
		n = p
		o = 2
		goto a
	}
	goto as
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	X = c7
	goto au
av:
	m.StepsLeft = b - 1
	Fn4407(m, X)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = i
		k = X
		l = c
		n = p
		o = 3
		goto a
	}
	goto aw
ax:
	Y = i + 16
	a1 = base.B2i32(uint32(Y) < uint32(p))
	if uint32(Y) < uint32(p) {
		i = Y
		a0 = a1
		goto ao
	}
	a2 = Y
	a3 = a1
	goto ay
az:
	a4 = c + 100
	dc = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Z = a4
	v = a4 + dc<<2
	goto aA
aB:
	de = m.G1
	if de == 2 {
		goto aK
	}
	a5 = e
	a6 = e
	a7 = e
	aa = v
	ab = Z
aL:
	do = m.G1
	if do == 2 {
		goto aM
	}
	a8 = e
aN:
	dv = m.G1
	if dv == 0 {
		goto aO
	}
	at = a6
	d = a7
aP:
	dx = m.G1
	if dx == 0 {
		goto aQ
	}
	bl = a5
	bm = at
	bn = aa
aR:
	bo = bl
	bp = bm
	az = bn
	ad = ab
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto aT
	}
	ae = bo
	af = bp
aU:
	dL = m.G1
	bq = 0
	if base.B2i32(dL == bq)|base.B2i32(a8 == bq) != 0 {
		goto aV
	}
aW:
	dN = m.G1
	if dN == 0 {
		goto aX
	}
h:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
i:
	dY = m.G1
	if dY == 1 {
		j = Z
		k = u
		l = c
		n = v
		o = 4
		goto a
	}
	goto aC
aK:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a5 = dl
	a6 = dn
	a7 = dm
	aa = dk
	ab = dj
	goto aL
aZ:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = af
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	goto i
aM:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	a8 = du
	goto aN
aO:
	dw = m.G0
	a9 = dw - 16
	m.G0 = a9
	at = base.B2i32(uint32(aa) <= uint32(ab))
	d = a9
	goto aP
aQ:
	if at != 0 {
		goto h
	}
	au = 0
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	if ba == au {
		goto a0
	}
	x = ba
a1:
	bd = x + 156
	if x != 0 {
		goto a2
	}
a3:
	ac = x
	aw = bd
j:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if dA == 1 {
		goto a4
	}
a5:
	if ac == 0 {
		goto a6
	}
	bf = ac + 328
a7:
	dG = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dG
a8:
	ax = aw
	bh = bg
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	bi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bi != 0 {
		goto ba
	}
	ay = 0
bb:
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(bj)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bj)
	bk = ay & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bk)
	bl = ay
	bm = bk
	bn = (aa - ab) >> 2
	goto aR
bc:
	dH = *(*int32)(unsafe.Add(a, uint32(x+328)))
	ax = bd
	bh = dH
	goto a9
a0:
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	bb = 156
	if av == 0 {
		ac = au
		aw = bb
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bc == 0 {
		ac = au
		aw = bb
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	x = dy
	goto a1
a2:
	dz = *(*int32)(unsafe.Add(a, _consts[13]))
	if dz == 0 {
		goto bc
	}
	goto a3
a4:
	dB = *(*int32)(unsafe.Add(a, _consts[14]))
	be = dB + 616
	dC = *(*int32)(unsafe.Add(a, uint32(be)))
	if dC != 0 {
		bf = be
		goto a7
	}
	goto a5
a6:
	dD = *(*int32)(unsafe.Add(a, _consts[14]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+32)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+328)))
	bg = dF
	goto a8
ba:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bi+8))))
	ay = dI
	goto bb
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = d + 4
	af = dK
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4410(m, ae, af)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aZ
	}
	goto aW
aX:
	br = az - 1
	if br != 0 {
		bo = ae
		bp = af
		az = br
		ad = ad + 4
		goto aS
	}
	goto h
aY:
	m.G0 = d + 16
	goto i
aD:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	ag = d0
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4407(m, ag)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = ag
		k = u
		l = c
		n = v
		o = 5
		goto a
	}
	goto aG
aH:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	aA = d4
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4407(m, aA)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		j = ag
		k = u
		l = aA
		n = v
		o = 6
		goto a
	}
	goto g
s:
	ei = *(*int32)(unsafe.Add(a, uint32(h)+372))
	aB = ei
	goto t
u:
	ai = 0
	ek = m.G1
	if ek == 2 {
		goto bd
	}
	z = aB
	bt = ai
	bu = ai
	bv = ai
be:
	et = m.G1
	if et == 2 {
		goto bf
	}
	bw = ai
bg:
	eA = m.G1
	if eA == 0 {
		goto bh
	}
	bx = z
	by = bu
	aC = bv
bi:
	ak = bx
	bz = bt
	bA = by
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto bk
	}
	al = bz
	aD = bA
bl:
	eD = m.G1
	am = 0
	eE = m.G1
	if base.B2i32(al&base.B2i32(eD == am) == am)&(base.B2i32(eE == am)|base.B2i32(bw == am)) != 0 {
		goto bm
	}
bn:
	eG = m.G1
	if eG == 0 {
		goto bo
	}
c:
	eR = m.G1
	if eR == 1 {
		aF = aB
		aG = 2
		goto d
	}
	goto v
bd:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	es = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = ep
	bt = es
	bu = eq
	bv = er
	goto be
bp:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	goto c
bf:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bw = ez
	goto bg
bh:
	eB = base.B2i32(z == 0)
	if z == 0 {
		goto c
	}
	bx = 0
	by = eB
	aC = z + 4
	goto bi
bk:
	bB = *(*int32)(unsafe.Add(a, uint32(ak+aC)))
	al = base.B2i32(bB == 2)
	aD = bB
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn4407(m, aD)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bp
	}
	goto bn
bo:
	aE = ak + 4
	eH = base.B2i32(aE != 1024)
	if aE != 1024 {
		ak = aE
		bz = al
		bA = eH
		goto bj
	}
	goto c
	goto c
}
func Fn1569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cJ, cK, cL, cM, cN, S, cO, cP, cQ, cR, e, d, B, bh, cS int32
	var cT, cU, cV, cW, cX, cY, j, cZ, v, c0, c1, bi, bj, bk, k, f int32
	var c2, az, bl, c3, bm, c4, c5, c6, bn, c7, T, c8, c9, aA, C, bo int32
	var da, db, dc, bp, dd, bq, D, de, U, df, dg, dh, di, dj, V, dk int32
	var dl, dm, dn, w, E, br, bs, do, dp, dq, dr, ds, dt, du, bt, dv int32
	var bu, bv, r, dw, dx, bw, bx, by, dy, bz, W, bA, bB, dz, dA, g int32
	var aB, aC, dB, bC, bD, dC, dD, aD, dE, dF, bE, dG, aE, dH, bF, dI int32
	var bG, bH, s, dJ, dK, dL, dM, dN, dO, dP, X, dQ, dR, dS, aF, dT int32
	var F, dU, dV, dW, dX, dY, dZ, d0, G, d1, d2, d3, d4, d5, bI, bJ int32
	var c, bK, Y, d6, d7, d8, d9, ea, eb, ec, aG, ed, ee, aH, ef, Z int32
	var eg, aa, eh, bL, ab, ei, aI, x, bM, bN, bO, bP, aJ, bQ, bR, bS int32
	var aK, bT, bU, ej, H, aL, bV, ac, I, h, ek, J, el, bW, y, em int32
	var en, eo, ep, eq, t, er, es, et, eu, ev, ew, ex, aM, K, aN, bX int32
	var bY, ad, ae, ey, ez, eA, eB, eC, eD, eE, af, eF, eG, bZ, ag, ah int32
	var eH, eI, ai, eJ, b0, b1, eK, eL, L, eM, b2, aj, eN, b3, eO, b4 int32
	var eP, z, eQ, b5, eR, b6, aO, aP, eS, eT, eU, aQ, eV, aR, aS, aT int32
	var aU, aV, eW, eX, eY, eZ, e0, e1, u, e2, e3, e4, b7, e5, aW, e6 int32
	var aX, b8, e7, aY, aZ, b9, ca, cb, cc, N, e8, cd, ak, ce, cf, a0 int32
	var cg, ch, a1, ci, al, a2, am, a3, cj, ck, an, a4, ao, e9, fa, a5 int32
	var fb, fc, cl, fd, cm, fe, a6, ff, cn, co, cp, fg, cq, cr, cs, ct int32
	var fh, fi, fj, fk, fl, fm, O, fn, fo, fp, cu, fq, a7, fr, A, P int32
	var Q, R, fs, ft, fu, a8, ap, aq, ar, as, fv, fw, fx, fy, fz, fA int32
	var fB, fC, at, fD, fE, fF, fG, fH, fI, fJ, a9, fK, cv, fL, fM, au int32
	var fN, fO, cw, fP, cx, fQ, cy, cz, fR, fS, fT, fU, fV, cA, fW, fX int32
	var fY, fZ, f0, cB, f1, av, f2, f3, f4, ba, bb, bc, bd, be, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, aw, gd, ge, gf, gg, gh, gi, gj, bf, gk int32
	var cC, gl, gm, ax, gn, gp, cD, gq, cE, gr, cF, cG, gs, gt, gu, gv int32
	var gw, cH, gx, gy, gz, gA, gB, cI, gC, bg, gD, gE, gF, l, n, o int32
	var p, q, gG, gH, gI, gJ, gK, gL, ay, gM, gN, gO int32
	i = 0
	cJ = m.G1
	if cJ == 2 {
		goto q
	}
	e = l0
	d = l1
	B = i
	bh = i
r:
	cS = m.G1
	if cS == 2 {
		goto s
	}
	j = i
t:
	cZ = m.G1
	if cZ != 0 {
		goto u
	}
	v = base.B2i32(e == 0)
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	bk = i
	k = B
	f = v
x:
	c2 = m.G1
	if c2 == 0 {
		goto y
	}
z:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(j == bm) != 0 {
		goto A
	}
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
D:
	c6 = m.G1
	if c6 != 0 {
		goto E
	}
	bn = e + 20
	if k&1 == 0 {
		goto F
	}
	T = bn
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+52)))
	if c9&2 != 0 {
		a8 = T
		ap = d
		aq = j
		ar = k
		as = f
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if aA == 0 {
		ba = aA
		bb = d
		bc = j
		bd = k
		be = f
		goto I
	}
	C = aA
	bo = base.B2i32(d&1 == 0)
J:
	da = m.G1
	if bo|da != 0 {
		goto K
	}
	D = d >> 1
L:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(j == 2) != 0 {
		goto M
	}
	F = C
N:
	dU = m.G1
	if dU|F == 0 {
		goto O
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	a7 = F
Q:
	fr = m.G1
	if fr == 0 {
		goto R
	}
	A = a7
	P = D
	Q = k
	R = f
e:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
T:
	fu = m.G1
	if fu == 0 {
		goto U
	}
	a8 = A
	ap = P
	aq = j
	ar = Q
	as = R
H:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aq == 5) != 0 {
		goto V
	}
	av = a8
W:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aq == 6) != 0 {
		goto X
	}
Y:
	f4 = m.G1
	if f4 == 0 {
		goto Z
	}
	ba = av
	bb = ap
	bc = aq
	bd = ar
	be = as
I:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(bc == 7) != 0 {
		goto aa
	}
	bg = ba
ab:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(bc == 8) != 0 {
		goto ac
	}
ad:
	gF = m.G1
	if gF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	cP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e = cO
	d = cP
	B = cR
	bh = cQ
	goto r
a:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = q
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = l
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = o
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	m.StepsLeft = b
	return 0
s:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	j = cY
	goto t
u:
	v = bh
	goto v
w:
	if v != 0 {
		A = e
		P = d
		Q = B
		R = v
		goto e
	}
	if e&3 != 0 {
		A = e
		P = d
		Q = B
		R = v
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c1&31 != 12 {
		A = e
		P = d
		Q = B
		R = v
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = bi & -2
	bk = bj
	k = bi
	f = bj
	goto x
y:
	az = bk
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 17921096 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(az)+52))
	if bl != 0 {
		az = bl
		goto af
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn3913(m, f, 17921096)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		l = e
		n = d
		o = k
		p = f
		q = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	C = e
	bo = f
	goto J
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	T = c7
	goto G
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 1) != 0 {
		goto ag
	}
	bq = d
ah:
	D = bq
	goto L
ag:
	m.StepsLeft = b - 1
	dc = Fn5792(m, d)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dd = m.G1
	if dd == bp {
		l = C
		n = d
		o = k
		p = f
		q = bp
		goto a
	}
	bq = dc
	goto ah
M:
	U = 0
	df = m.G1
	if df == 2 {
		goto ai
	}
	w = C
	E = D
	br = U
	bs = U
aj:
	do = m.G1
	if do == 2 {
		goto ak
	}
	bt = U
al:
	dv = m.G1
	if dv == 0 {
		goto am
	}
	bv = U
	r = bs
an:
	dw = m.G1
	if dw == 0 {
		goto ao
	}
	g = w
	aB = E
	aC = br
ap:
	dB = m.G1
	bC = 0
	if base.B2i32(dB == bC)|base.B2i32(bt == bC) != 0 {
		goto aq
	}
	aD = r
ar:
	dE = m.G1
	if dE == 0 {
		goto as
	}
	bH = aD
at:
	s = bH
b:
	dJ = m.G1
	if dJ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		l = C
		n = D
		o = k
		p = f
		q = 2
		goto a
	}
	F = aF
	goto N
ai:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(V)))
	dl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = dk
	E = dl
	br = dn
	bs = dm
	goto aj
av:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aC
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	aF = 0
	goto f
ak:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bt = du
	goto al
am:
	bu = 0
	bv = base.B2i32(E < bu)
	r = bu
	goto an
ao:
	if bv != 0 {
		s = r
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+153)))
	if dx&3 != 0 {
		s = r
		goto b
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(w)+144)))
	if uint32(bw) <= uint32(E) {
		s = r
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+116))
	if bx == 0 {
		s = r
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(by)+83)))
	bz = 40
	W = bx + bw*bz + E*bz
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(W)+16)))
	bB = 514
	if bA&bB != bB {
		goto aw
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	if dz == 1 {
		dA = *(*int32)(unsafe.Add(a, uint32(W)+8))
		aF = dA
		goto f
	}
aw:
	if bA&1 != 0 {
		s = r
		goto b
	}
	g = by
	aB = W
	aC = dy
	goto ap
aq:
	bD = 1
	m.StepsLeft = b - 1
	dC = Fn1596(m, aB, bD)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == bD {
		goto av
	}
	aD = dC
	goto ar
as:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if uint32(dF) <= uint32(aC) {
		s = aD
		goto b
	}
	bE = 0
	dG = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if dG != 0 {
		s = bE
		goto b
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = aE
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(aE)
	dH = *(*int32)(unsafe.Add(a, uint32(g)+328))
	bF = dH - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = bF
	if bF != 0 {
		goto ax
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	bG = dI
ay:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(bG)
	bH = bE
	goto at
ax:
	bG = aE
	goto ay
au:
	aF = s
	goto f
O:
	m.StepsLeft = b
	return 2
P:
	dW = m.G1
	if dW == 2 {
		goto az
	}
	bI = i
	bJ = i
	c = F
	bK = i
	Y = i
aA:
	d6 = m.G1
	if d6 == 2 {
		goto aB
	}
	aG = i
aC:
	ed = m.G1
	if ed == 0 {
		goto aD
	}
	bV = 0
	ac = bI
	I = bJ
	h = bK
aE:
	ek = m.G1
	if ek == 0 {
		goto aF
	}
	J = ac
aG:
	el = m.G1
	bW = 0
	if base.B2i32(el == bW)|base.B2i32(aG == bW) != 0 {
		goto aH
	}
	aW = Y
aI:
	e6 = m.G1
	if e6 == 0 {
		cc = J
		N = aW
		goto aJ
	}
	aX = J
	b8 = aW
aK:
	e7 = m.G1
	if e7 == 0 {
		goto aL
	}
	ca = aX
	cb = b8
aM:
	cc = ca
	N = cb
aJ:
	e8 = m.G1
	if e8 == 0 {
		goto aN
	}
	cj = cc
	ck = c
aO:
	an = cj
	a4 = ck
	ao = N
h:
	e9 = m.G1
	if e9 == 0 {
		goto aP
	}
	a5 = a4
aQ:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(aG == 1) != 0 {
		goto aR
	}
	cm = an
aS:
	fe = m.G1
	if fe == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fq = m.G1
	if fq == 1 {
		l = F
		n = D
		o = k
		p = f
		q = 3
		goto a
	}
	a7 = cu
	goto Q
az:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 20
	d0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bI = d2
	bJ = d5
	c = d1
	bK = d3
	Y = d4
	goto aA
j:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ct
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = I
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 20
	cu = 0
	goto i
aB:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	aG = ec
	goto aC
aD:
	ee = m.G0
	aH = ee - 16
	m.G0 = aH
	if c&3 == 0 {
		x = c
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ef == 0 {
		goto aU
	}
	Z = c + 1
	if Z&3 == 0 {
		x = Z
		goto c
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if eg == 0 {
		H = Z
		goto d
	}
	aa = c + 2
	if aa&3 == 0 {
		x = aa
		goto c
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if eh == 0 {
		H = aa
		goto d
	}
	bL = 3
	ab = c + bL
	if ab&bL == 0 {
		x = ab
		goto c
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ei == 0 {
		H = ab
		goto d
	}
	aI = c + 4
	if aI&3 != 0 {
		H = aI
		goto d
	}
	x = aI
c:
	bM = x - 5
	bN = x - 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 4
	bP = bM + bO
	aJ = bN + bO
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bR = -2139062144
	if (16843008-bQ|bQ)&bR == bR {
		bM = bP
		bN = aJ
		goto aV
	}
	bS = bP
	aK = aJ
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 1
	bU = bS + bT
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ej != 0 {
		bS = bU
		aK = aK + bT
		goto aW
	}
	H = bU
d:
	aL = H - c
aX:
	bV = base.B2i32(uint32(aL) < 1024)
	ac = aH
	I = aH
	h = aL
	goto aE
aU:
	aL = 0
	goto aX
aF:
	if bV != 0 {
		aX = ac
		b8 = Y
		goto aK
	}
	J = ac + 12
	goto aG
aH:
	y = 0
	em = m.G1
	if em == 2 {
		goto aY
	}
	aM = J
	K = h
	aN = y
	bX = y
	bY = y
	ad = y
	ae = y
aZ:
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	af = y
a1:
	eF = m.G1
	if eF == 0 {
		goto a2
	}
	ag = bX
	ah = bY
a3:
	eH = m.G1
	if eH == 0 {
		goto a4
	}
	ai = aM
a5:
	eJ = m.G1
	b0 = 0
	if base.B2i32(eJ == b0)|base.B2i32(af == b0) != 0 {
		goto a6
	}
a7:
	eL = m.G1
	if eL == 0 {
		goto a8
	}
	L = ai
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
	aj = ag
bb:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(af == 1) != 0 {
		goto bc
	}
	z = aj
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	aO = ad
	aP = ae
bf:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(af == 2) != 0 {
		goto bg
	}
	aQ = L
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		cq = J
		cr = c
		cs = Y
		ct = 0
		goto j
	}
	aW = b7
	goto aI
aY:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 28
	eq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(t)))
	es = *(*int32)(unsafe.Add(a, uint32(t)+8))
	et = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aM = er
	K = ex
	aN = es
	bX = et
	bY = eu
	ad = ev
	ae = ew
	goto aZ
g:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aV
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aU
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 28
	b7 = 0
	goto k
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	af = eE
	goto a1
a2:
	eG = m.G0
	bZ = eG - 16
	m.G0 = bZ
	ag = base.B2i32(0 <= K)
	ah = bZ
	goto a3
a4:
	if ag != 0 {
		L = aM
		goto a9
	}
	eI = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = eI
	goto a5
a6:
	b1 = 0
	m.StepsLeft = b - 1
	Fn3887(m, ai, 16963171, b1)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aR = ai
		aS = ag
		aT = ad
		aU = ae
		aV = b1
		goto g
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b2
	aj = b2
	goto bb
bc:
	b3 = 0
	m.StepsLeft = b - 1
	eO = Fn4353(m, aj, b3, 32794, 1610612736, b3, 16)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	eP = m.G1
	if eP == b4 {
		aR = L
		aS = aj
		aT = ad
		aU = ae
		aV = b4
		goto g
	}
	z = eO
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	b5 = z + 12
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(eR)
	b6 = z + 4
	*(*int64)(unsafe.Add(a, uint32(b6))) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	aO = b5
	aP = b6
	goto bf
bg:
	m.StepsLeft = b - 1
	eT = Fn4485(m, K)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aR = L
		aS = z
		aT = aO
		aU = aP
		aV = 2
		goto g
	}
	aQ = eT
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = K
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aN)
	m.G0 = ah + 16
	b7 = aQ
	goto k
aL:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aY
	aZ = aX - (h+15)&-16
	m.G0 = aZ
	b9 = base.B2i32(h == aY)
	if h == aY {
		an = b9
		a4 = c
		ao = aZ
		goto h
	}
	ca = b9
	cb = aZ
	goto aM
aN:
	cd = 0
	if h != 1 {
		goto bj
	}
	a2 = cd
bk:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a2+c))))
	if uint32((am-65)&255) < 26 {
		goto bl
	}
	a3 = am
bm:
	*(*uint8)(unsafe.Add(a, uint32(a2+N))) = uint8(a3)
	cj = am
	ck = a3
	goto aO
bj:
	ak = cd
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = ak + N
	cf = ak + c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if uint32((a0-65)&255) < 26 {
		goto bo
	}
	cg = a0
bp:
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cg)
	ch = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cf+ch))))
	if uint32((a1-65)&255) < 26 {
		goto bq
	}
	ci = a1
br:
	*(*uint8)(unsafe.Add(a, uint32(ce+ch))) = uint8(ci)
	al = ak + 2
	if h&-2 != al {
		ak = al
		goto bn
	}
	if h&1 == 0 {
		an = al
		a4 = c
		ao = N
		goto h
	}
	a2 = al
	goto bk
bo:
	cg = a0 + 32
	goto bp
bq:
	ci = a1 + 32
	goto br
bl:
	a3 = am + 32
	goto bm
aP:
	fa = *(*int32)(unsafe.Add(a, _consts[15]))
	a5 = fa
	goto aQ
aR:
	m.StepsLeft = b - 1
	fc = Fn7571(m, ao, h, a5)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fd = m.G1
	if fd == cl {
		cq = an
		cr = a5
		cs = ao
		ct = cl
		goto j
	}
	cm = fc
	goto aS
aT:
	a6 = I + 12
	ff = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ff == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a6)))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = co
	if cn == co {
		goto l
	}
	cp = cn + 4
	fg = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, fg)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = I + 16
	cu = cm
	goto i
R:
	m.StepsLeft = b
	return a7
S:
	m.StepsLeft = b - 1
	Fn3914(m, A, 16792854)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		l = A
		n = P
		o = Q
		p = R
		q = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fw = m.G1
	if fw == 2 {
		goto bs
	}
	at = 16838476
bt:
	fD = m.G1
	if fD == 2 {
		goto bu
	}
	a9 = 0
bv:
	fK = m.G1
	cv = 0
	if base.B2i32(fK == cv)|base.B2i32(a9 == cv) != 0 {
		goto bw
	}
	au = at
bx:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a9 == 1) != 0 {
		goto by
	}
	cx = au
bz:
	fQ = m.G1
	if fQ == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f1 = m.G1
	if f1 == 1 {
		l = a8
		n = ap
		o = ar
		p = as
		q = 5
		goto a
	}
	av = cB
	goto W
bs:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	at = fC
	goto bt
n:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cz
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + cA
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cy
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cA
	cB = 0
	goto m
bu:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a9 = fJ
	goto bv
bw:
	m.StepsLeft = b - 1
	fL = Fn7437(m, at)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cy = at
		cz = 0
		goto n
	}
	au = fL
	goto bx
by:
	m.StepsLeft = b - 1
	fO = Fn8326(m, au)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fP = m.G1
	if fP == cw {
		cy = au
		cz = cw
		goto n
	}
	cx = fO
	goto bz
bA:
	cB = cx
	goto m
X:
	m.StepsLeft = b - 1
	Fn3887(m, av, 16872283, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		l = av
		n = ap
		o = ar
		p = as
		q = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	f6 = m.G1
	if f6 == 2 {
		goto bB
	}
	aw = 16838476
bC:
	gd = m.G1
	if gd == 2 {
		goto bD
	}
	bf = 0
bE:
	gk = m.G1
	cC = 0
	if base.B2i32(gk == cC)|base.B2i32(bf == cC) != 0 {
		goto bF
	}
	ax = aw
bG:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bf == 1) != 0 {
		goto bH
	}
	cE = ax
bI:
	gr = m.G1
	if gr == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gC = m.G1
	if gC == 1 {
		l = ba
		n = bb
		o = bd
		p = be
		q = 7
		goto a
	}
	bg = cI
	goto ab
bB:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	aw = gc
	goto bC
p:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cG
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + cH
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cF
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + cH
	cI = 0
	goto o
bD:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bf = gj
	goto bE
bF:
	m.StepsLeft = b - 1
	gl = Fn7437(m, aw)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		cF = aw
		cG = 0
		goto p
	}
	ax = gl
	goto bG
bH:
	m.StepsLeft = b - 1
	gp = Fn8326(m, ax)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gq = m.G1
	if gq == cD {
		cF = ax
		cG = cD
		goto p
	}
	cE = gp
	goto bI
bJ:
	cI = cE
	goto o
ac:
	m.StepsLeft = b - 1
	Fn3887(m, bg, 16791908, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		l = bg
		n = bb
		o = bd
		p = be
		q = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bh, bi, bj, bk, bl, l, bm, bn, bo, bp, bq, br, bs, c, E int32
	var ao, ap, aq, ar, as, bt, bu, bv, bw, bx, by, bz, n, bA, bB, F int32
	var at, U, au, V, av, bC, aw, ax, W, ay, bD, bE, az, bF, aA, X int32
	var aB, aC, G, r, e, f, s, t, bG, Y, H, bH, aD, aE, bI, bJ int32
	var bK, bL, bM, I, bN, bO, bP, bQ, Z, aa, A, aF, bR, bS, bT, bU int32
	var bV, bW, bX, aG, bY, bZ, ab, ac, b0, aH, b1, b2, aI, b3, b4, b5 int32
	var b6, b7, b8, b9, J, ca, cb, cc, aJ, cd, d, ce, K, cf, cg, aK int32
	var ch, i, ci, cj, ck, aL, cl, aM, cm, B, cn, aN, co, cp, cq, cr int32
	var cs, L, ct, cu, N, cv, cw, cx, ad, cy, cz, cA, cB, cC, aO, aP int32
	var aQ, ae, cD, cE, O, cF, cG, o, j, g, h, cH, aR, af, aS, aT int32
	var k, cI, aU, aV, aW, C, P, aX, aY, aZ, ag, cJ, a0, Q, a1, ah int32
	var a2, cK, a3, ai, a4, aj, ak, R, cL, cM, al, S, T, a5, a6, a7 int32
	var a8, am, a9, ba, bb, cN, cO, cP, cQ, cR, bc, cS, bd, an, cT, cU int32
	var cV, be, bf, D, cW, bg, cX, u, v, w, x, y, z, cY, cZ, c0 int32
	var c1, c2, c3, p, c4, c5, c6 int32
	_, _ = cz, cB
	q = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	c = l0
	E = l1
	ao = q
	ap = q
	aq = q
	ar = q
	as = q
g:
	bt = m.G1
	if bt == 2 {
		goto h
	}
	n = q
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	G = E
	r = ao
	e = ap
	f = aq
	s = ar
	t = as
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	H = G
m:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(n == aD) != 0 {
		goto n
	}
	d = r
o:
	ce = m.G1
	if ce == 0 {
		goto p
	}
	K = H
q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	i = s
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	B = K
u:
	cn = m.G1
	if B != 0 {
		goto v
	}
	aN = 1
w:
	if aN != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	L = B
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	N = L
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	ad = e
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	aP = N
G:
	aQ = aP
	ae = ad
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	O = aQ
J:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
L:
	o = O
	j = d
	g = ae
	h = i
a:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	am = o
	a9 = j
	ba = g
	bb = f
N:
	cN = m.G1
	if cN == 0 {
		goto O
	}
	an = a9
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
b:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	br = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bm
	E = bs
	ao = bn
	ap = bo
	aq = bp
	ar = br
	as = bq
	goto g
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 28
	m.StepsLeft = b
	return 0
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto i
j:
	bB = m.G0
	F = bB - 16
	m.G0 = F
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(at+E<<4)+12))
	au = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if au != 0 {
		goto U
	}
V:
	ax = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if ax != 0 {
		goto W
	}
	aA = at
X:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	X = *(*int32)(unsafe.Add(a, uint32(aA+E<<4)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	aB = 0
	m.StepsLeft = b - 1
	aC = Fn1771(m, c, 16946209, X)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(aC == aB)
	r = X
	e = aC
	f = U
	s = aB
	t = F
	goto k
U:
	V = au
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+28))
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = bC & -17
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if aw != 0 {
		V = aw
		goto Y
	}
	goto V
W:
	W = ax
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+55)))
	bE = bD & 65407
	*(*uint16)(unsafe.Add(a, uint32(ay)+55)) = uint16(bE)
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if az != 0 {
		W = az
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = bF
	goto X
l:
	if G != 0 {
		o = G
		j = r
		g = e
		h = s
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if Y != 0 {
		o = Y
		j = r
		g = e
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	H = Y
	goto m
n:
	aE = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	Z = c
	aa = 16946181
	A = t
	aF = aE
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aG = aE
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	ac = aF
af:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(aG == aH) != 0 {
		goto ag
	}
	aI = A
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		u = H
		v = r
		w = e
		x = f
		y = s
		z = 0
		goto c
	}
	d = aJ
	goto o
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Z = bN
	aa = bO
	A = bP
	aF = bQ
	goto ab
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aJ = 0
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aG = bX
	goto ad
ae:
	bZ = m.G0
	ab = bZ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	ac = ab
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn1659(m, Z, aa, A)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	aI = b1
	goto ah
ai:
	m.G0 = ac + 16
	aJ = aI
	goto d
p:
	if d != 0 {
		K = t + 8
		goto q
	}
	o = H
	j = d
	g = e
	h = 7
	goto a
r:
	m.StepsLeft = b - 1
	cg = Fn1636(m, c, d, 1107, K, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ch = m.G1
	if ch == aK {
		u = K
		v = d
		w = e
		x = f
		y = s
		z = aK
		goto c
	}
	i = cg
	goto s
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cj) <= uint32(d) {
		goto ak
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ck) <= uint32(d) {
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(cl)) {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		o = aM
		j = d
		g = e
		h = i
		goto a
	}
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+552))
	B = base.B2i32(cm == 0)
	goto u
al:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	o = aL
	j = d
	g = e
	h = i
	goto a
v:
	aN = cn
	goto w
x:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto am
	}
an:
	cq = m.G1
	if cq == 0 {
		o = B
		j = d
		g = e
		h = i
		goto a
	}
	goto y
am:
	m.StepsLeft = b - 1
	Fn1582(m, c, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = B
		v = d
		w = e
		x = f
		y = i
		z = 2
		goto c
	}
	goto an
z:
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	L = base.B2i32(cs == 0)
	goto A
B:
	if L != 0 {
		aQ = L
		ae = e
		goto H
	}
	cu = *(*int32)(unsafe.Add(a, _consts[17]))
	N = cu
	goto C
D:
	m.StepsLeft = b - 1
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = N
		v = d
		w = e
		x = f
		y = i
		z = 3
		goto c
	}
	ad = cw
	goto E
F:
	cz = 18703064
	cA = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cA - ad
	cB = 18703100
	cC = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = cC - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aO
	aP = aO
	goto G
I:
	cE = *(*int32)(unsafe.Add(a, _consts[20]))
	O = cE
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		u = O
		v = d
		w = ae
		x = f
		y = i
		z = 4
		goto c
	}
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aR != 0 {
		goto ao
	}
	a6 = j
	a7 = g
	a8 = f
ap:
	am = base.B2i32(h != 7)
	a9 = a6
	ba = a7
	bb = a8
	goto N
ao:
	af = aR
	aS = g
	aT = f
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+55)))
	aU = cI & 128
	if aU != 0 {
		al = aU
		S = aS
		T = aT
		goto e
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	aW = 5
	if uint32(aV) < uint32(aW) {
		goto ar
	}
	C = aW
as:
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(aX)+38)))
	if aY <= 98 {
		goto at
	}
	ag = aY
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cJ != 0 {
		goto av
	}
	a0 = ag
aw:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(a0)
	Q = C << 1
	if Q != 0 {
		goto ax
	}
ay:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(C) < uint32(a1) {
		goto az
	}
	aj = Q
	ak = C
	R = a1
aA:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+54)))
	if cL == 0 {
		al = aj
		S = ak
		T = R
		goto e
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(P+R<<1))) = uint16(cM)
	al = aj
	S = ak
	T = R
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 != 0 {
		af = a5
		aS = S
		aT = T
		goto aq
	}
	a6 = al
	a7 = S
	a8 = T
	goto ap
ar:
	C = aV
	goto as
at:
	aZ = 99
	*(*uint16)(unsafe.Add(a, uint32(aX)+38)) = uint16(aZ)
	ag = aZ
	goto au
av:
	a0 = ag - 10
	goto aw
ax:
	base.MemoryCopy(m, P+2, int32(17925984), Q)
	goto ay
az:
	ah = Q + P + 2
	a2 = C
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 23
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cK)
	a3 = ah + 2
	ai = a2 + 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+50)))
	if uint32(ai) < uint32(a4) {
		ah = a3
		a2 = ai
		goto aB
	}
	aj = a3
	ak = ai
	R = a4
	goto aA
O:
	if am != 0 {
		goto b
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cO != 0 {
		goto b
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cP != 0 {
		goto b
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < cR {
		goto aC
	}
aD:
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(bc)
	cS = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cS + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if bd == bc {
		goto b
	}
	an = bd
	goto P
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aD
Q:
	m.StepsLeft = b - 1
	Fn1644(m, an, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = am
		v = an
		w = ba
		x = bb
		y = h
		z = 5
		goto c
	}
	goto R
S:
	be = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 7
	bf = *(*int32)(unsafe.Add(a, uint32(be)+164))
	if bf == 0 {
		goto b
	}
	D = bf
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 7
	cW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cW + 1
	bg = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bg != 0 {
		D = bg
		goto aE
	}
	goto b
T:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bd, be, bf, bg, bh, t, bi, bj, bk, bl, bm, bn, bo, D, ak int32
	var z, au, av, al, am, bp, bq, br, bs, bt, bu, bv, h, bw, bx, aw int32
	var by, ax, bz, an, c, N, bA, O, bB, ay, bC, bD, P, bE, az, bF int32
	var bG, aA, aB, ao, aC, e, aD, bH, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var ap, d, E, Q, bI, aM, aq, bJ, aN, bK, R, S, bL, aO, bM, bN int32
	var aP, ar, bO, aQ, T, i, bP, U, V, bQ, bR, bS, F, bT, as, aR int32
	var aS, aT, bU, bV, aU, bW, bX, W, G, X, bY, bZ, b0, g, b1, b2 int32
	var A, Y, b3, b4, f, b5, b6, j, b7, b8, H, k, b9, aV, ca, aW int32
	var aX, aY, aZ, a0, u, a1, v, cb, cc, cd, Z, ce, aa, I, cf, cg int32
	var ch, at, ab, ci, cj, ck, a2, B, a3, cl, w, cm, cn, a4, a5, J int32
	var a6, co, ac, ad, cp, cq, cr, ae, af, ag, ah, cs, ct, cu, a7, ai int32
	var x, aj, cv, cw, a8, cx, a9, K, cy, l, n, o, p, q, r, s int32
	var cz, cA, cB, cC, cD, cE, y, cF, cG, cH int32
	var ba, cI, cJ, bb, cK, L, cL, bc, cM int64
	C = 0
	bd = m.G1
	if bd == 2 {
		goto e
	}
	D = l0
	ak = l1
	z = l2
	au = C
	av = C
	al = C
	am = C
f:
	bp = m.G1
	if bp == 2 {
		goto g
	}
	h = C
h:
	bw = m.G1
	if bw == 0 {
		goto i
	}
	an = ak
	c = au
	N = av
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	O = an
l:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(h == ay) != 0 {
		goto m
	}
n:
	bD = m.G1
	if bD == 0 {
		K = O
		goto b
	}
	P = O
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	ao = D
	aC = z
	e = N
	aD = am
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	aI = ao
	aJ = P
	aK = aC
s:
	aL = aI
	ap = aJ
	d = aK
	E = al
	Q = aD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aq = aL
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	R = aq
	S = ap
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bN = m.G1
	if bN == 0 {
		K = S
		goto b
	}
	aP = R
	ar = S
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	T = aP
	i = Q
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	U = T
	V = ar
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	F = V
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	aR = U
I:
	aS = aR
	aT = F
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	W = aS
	G = aT
	X = E
L:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	g = W
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	aY = g
	aZ = G
	a0 = X
P:
	u = aY
	a1 = aZ
	v = a0
Q:
	cb = m.G1
	if cb == 0 {
		goto R
	}
	Z = a1
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
	aa = Z
	I = d
U:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ch = m.G1
	if ch == 0 {
		B = aa
		a3 = I
		goto X
	}
	at = aa
	ab = I
Y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	a2 = at
aa:
	B = a2
	a3 = ab
X:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	ac = u
	ad = a3
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
ae:
	cr = m.G1
	if cr == 0 {
		ai = ac
		x = B
		aj = v
		goto c
	}
	ae = ac
	af = B
	ag = ad
	ah = v
d:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	a7 = af
ag:
	ai = ae
	x = a7
	aj = ah
c:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	a8 = x
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	a9 = 0
al:
	K = a9
b:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = bi
	ak = bo
	z = bj
	au = bk
	av = bl
	al = bm
	am = bn
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = s
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return 0
g:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	h = bv
	goto h
i:
	bx = m.G0
	aw = bx + -64
	m.G0 = aw
	by = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	ax = by + ak
	bz = *(*int32)(unsafe.Add(a, uint32(D)+60))
	an = ax
	c = aw
	N = base.B2i32(uint32(ax) <= uint32(bz))
	goto j
k:
	if N != 0 {
		P = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81171
	*(*int32)(unsafe.Add(a, uint32(c))) = 16837379
	O = 11
	goto l
m:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		l = D
		n = O
		o = z
		p = N
		q = al
		r = am
		s = 0
		goto a
	}
	goto n
p:
	az = *(*int32)(unsafe.Add(a, uint32(D)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+40))
	ba = base.I64_extend_i32_u(bF - 4)
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	cI = base.I64_div_u_s(ba+base.I64_extend_i32_u(bG-aA)-1, ba)
	aB = base.I32_wrap_i64(cI)
	ao = base.B2i32(aB == 0)
	aC = aA
	e = az
	aD = aB
	goto q
r:
	if ao != 0 {
		a8 = P
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P-4)))
	aF = 16711935
	aG = base.I32_rotr(aE&aF, int32(8))
	aH = base.I32_rotr(aE, int32(24)) & aF
	aI = aG
	aJ = aH
	aK = aG | aH
	goto s
u:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM
	aq = base.B2i32(uint32(d) < 2)
	goto v
w:
	if aq == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81186
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16837379
	R = c + 16
	S = 11
	goto x
an:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bK = base.B2i32(uint32(d) <= uint32(aN))
	if uint32(d) <= uint32(aN) {
		aP = bK
		ar = ap
		goto A
	}
	goto ao
y:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, R)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bM = m.G1
	if bM == aO {
		l = R
		n = S
		o = d
		p = e
		q = E
		r = Q
		s = aO
		goto a
	}
	goto z
B:
	aQ = Q - 1
	T = base.B2i32(aQ == 0)
	i = aQ
	goto C
D:
	if T != 0 {
		aS = T
		aT = ar
		goto J
	}
	U = c + 56
	V = c + 60
	goto E
F:
	m.StepsLeft = b - 1
	bR = Fn1931(m, e, d, U, V)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = U
		n = V
		o = d
		p = e
		q = E
		r = i
		s = 2
		goto a
	}
	F = bR
	goto G
H:
	if F != 0 {
		K = F
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if as != 0 {
		u = as
		a1 = F
		v = E
		goto Q
	}
	aR = as
	goto I
K:
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+228))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	W = bX
	G = aU
	X = bV
	goto L
M:
	m.StepsLeft = b - 1
	bZ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, d, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = W
		n = G
		o = d
		p = e
		q = X
		r = i
		s = 3
		goto a
	}
	g = bZ
	goto N
O:
	b2 = base.B2i32(g == 0)
	if g == 0 {
		ae = g
		af = G
		ag = d
		ah = b2
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(G)+228))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b3 != 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 48
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b5
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7 == 0 {
		f = j
		goto aq
	}
	cL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cL + bc
	cM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cM + bc
	b8 = base.B2i32(j == 0)
	if j == 0 {
		ae = b8
		af = j
		ag = d
		ah = A
		goto d
	}
	H = j
ar:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = base.B2i32(b9 == d)
	if aV == 0 {
		goto as
	}
	aX = H
at:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	aY = k
	aZ = aX
	a0 = aV
	goto P
ap:
	cJ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cJ + bb
	cK = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = cK + bb
	H = Y
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = e
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aW
	aX = aW
	goto at
R:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	Z = base.B2i32(cd == 1)
	goto S
T:
	if Z != 0 {
		at = Z
		ab = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16837379
	aa = 11
	I = c + 32
	goto U
V:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		l = u
		n = aa
		o = I
		p = e
		q = v
		r = i
		s = 4
		goto a
	}
	goto W
Z:
	m.StepsLeft = b - 1
	cj = Fn2025(m, e, u, ab)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = u
		n = at
		o = ab
		p = e
		q = v
		r = i
		s = 5
		goto a
	}
	a2 = cj
	goto aa
ab:
	w = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cm = base.B2i32(w == 0)
	if w == 0 {
		ai = cm
		x = B
		aj = v
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	a4 = 0
	a5 = base.B2i32(cn&32 == a4)
	if a5 != a4 {
		ac = a5
		ad = w
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a6
	co = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = co - 1
	ai = J
	x = B
	aj = a6
	goto c
ad:
	m.StepsLeft = b - 1
	Fn1638(m, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = ac
		n = B
		o = ad
		p = e
		q = v
		r = i
		s = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn2025(m, e, 0, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = ae
		n = af
		o = ag
		p = e
		q = ah
		r = i
		s = 7
		goto a
	}
	a7 = ct
	goto ag
ah:
	if x != 0 {
		K = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i != 0 {
		aL = ai
		ap = x
		d = cw
		E = aj
		Q = i
		goto t
	}
	goto ai
ak:
	a9 = a8
	goto al
am:
	m.G0 = c - -64
	m.StepsLeft = b
	return K
}
func Fn2263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bV, bW, bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var y, c, aW, aX, aY, aZ, a0, S, ap, b9, ca, cb, cc, cd, ce, cf int32
	var p, cg, ch, ci, a1, cj, aq, q, e, l, ck, z, T, a2, U, cl int32
	var a3, ar, as, cm, a4, a5, a6, V, at, cn, a7, co, au, a8, cp, cq int32
	var W, a9, ba, cr, bb, X, Y, A, r, Z, cs, bc, ct, bd, be, s int32
	var B, av, aa, cu, cv, ab, cw, bf, bg, cx, cy, ac, cz, cA, bh, ad int32
	var aw, bi, bj, bk, bl, bm, bn, cB, cC, bo, C, ae, t, u, cD, bp int32
	var cE, bq, cF, f, cG, cH, cI, cJ, af, cK, cL, ag, cM, br, cN, cO int32
	var cP, cQ, cR, ax, cS, cT, cU, ah, D, ay, cV, cW, cX, cY, cZ, c0 int32
	var c1, az, c2, bs, c3, c4, h, c5, c6, bt, c7, c8, c9, da, bu, bv int32
	var db, dc, dd, de, df, dg, aA, dh, di, dj, aB, dk, aC, dl, o, dm int32
	var bw, dn, aD, E, do, dp, F, dq, aE, dr, ds, dt, du, dv, G, dw int32
	var dx, dy, dz, i, d, H, bx, dA, dB, dC, dD, dE, dF, dG, ai, dH int32
	var by, dI, n, bz, dJ, dK, dL, dM, dN, bA, dO, dP, v, dQ, bB, dR int32
	var bC, dS, dT, dU, aj, bD, dV, dW, dX, aF, aG, dY, bE, I, dZ, bF int32
	var aH, aI, aJ, aK, d0, d1, d2, d3, d4, d5, J, d6, d7, d8, aL, d9 int32
	var aM, ea, ak, al, eb, aN, bG, bH, bI, bJ, K, aO, am, ec, bK, bL int32
	var bM, bN, ed, ee, bO, bP, aP, aQ, aR, bQ, ef, aS, eg, bR, eh, ei int32
	var an, aT, aU, ej, ek, el, em, en, eo, bS, ep, eq, er, es, et, eu int32
	var ao, ev, bT, w, ew, L, N, O, P, Q, R, ex, ey, ez, eA, eB int32
	var eC, j, eD, eE, eF int32
	var eG, bU, aV, x int64
	k = 0
	bV = m.G1
	if bV == 2 {
		goto q
	}
	y = l0
	c = l1
	aW = k
	aX = k
	aY = k
	aZ = k
	a0 = k
	S = k
	ap = k
r:
	b9 = m.G1
	if b9 == 2 {
		goto s
	}
	p = k
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	aq = aW
	q = aY
	e = aZ
	l = a0
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	X = y
	Y = aq
	A = aX
	r = S
	Z = ap
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	bd = X
	be = Y
z:
	s = bd
	B = be
	av = A
	aa = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto B
	}
	ab = av
C:
	cw = m.G1
	bf = 0
	if base.B2i32(cw == bf)|base.B2i32(p == bf) != 0 {
		goto D
	}
	ac = ab
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	bk = s
	bl = B
	bm = ac
	bn = aa
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	bo = bk
I:
	C = bo
	ae = bl
	t = bm
	u = bn
j:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
	f = ae
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	af = C
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	ag = af
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	aC = ag
Q:
	dl = m.G1
	if dl == 0 {
		K = aC
		aO = t
		am = u
		goto k
	}
	o = aC
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	aD = t
	E = u
T:
	do = m.G1
	if do == 0 {
		goto U
	}
	F = aD
V:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	aM = o
X:
	ea = m.G1
	if ea == 0 {
		K = aM
		aO = F
		am = E
		goto k
	}
	ak = aM
	al = F
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	bI = al
	bJ = E
aa:
	K = ak
	aO = bI
	am = bJ
k:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	bK = K
	bL = f
	bM = aO
	bN = am
ac:
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	bO = bK
	bP = bM
ae:
	aP = bO
	aQ = bL
	aR = bP
	bQ = bN
af:
	ef = m.G1
	if ef != 0 {
		goto ag
	}
	aS = base.B2i32(aP == 0)
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	an = aS
	aT = bQ
	aU = r
aj:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 4) != 0 {
		goto ak
	}
al:
	el = m.G1
	if el == 0 {
		goto am
	}
c:
	es = m.G1
	if es == 0 {
		goto an
	}
ao:
	ao = Z
d:
	ev = m.G1
	if ev != 0 {
		goto ap
	}
	bT = 0
aq:
	w = bT
a:
	ew = m.G1
	if ew == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = b0
	c = b8
	aW = b1
	aX = b2
	aY = b3
	aZ = b4
	a0 = b5
	S = b6
	ap = b7
	goto r
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = R
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 36
	m.StepsLeft = b
	return 0
s:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	p = cf
	goto t
u:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aq = base.B2i32(cj == 0)
	q = ch
	e = a1
	l = ci
	goto v
w:
	if aq == 0 {
		goto as
	}
	V = S
	at = ap
at:
	switch q - 168 {
	case 0, 1, 11:
		W = V
	default:
		ao = at
		goto d
	case 4:
		goto au
	}
e:
	a9 = 2
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+83)))
	if cr != 0 {
		w = a9
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = ba
	Y = base.B2i32(bb == 0)
	A = bb
	r = W
	Z = a9
	goto x
av:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cp != cq {
		w = z
		goto a
	}
	W = S
	goto e
as:
	z = 0
	switch q - 168 {
	case 0:
	case 1:
		goto av
	default:
		w = z
		goto a
	}
	T = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	cl = base.B2i32(U <= T)
	if U <= T {
		a5 = T
		a6 = cl
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = a2 + 24
	as = T
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm == a3 {
		a5 = as
		a6 = a3
		goto l
	}
	a4 = as + 1
	if U != a4 {
		ar = ar + 48
		as = a4
		goto aw
	}
	ao = z
	goto d
l:
	if a5 == U {
		w = z
		goto a
	}
	V = a6
	at = z
	goto at
au:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if cn&1 == 0 {
		ao = at
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 == 0 {
		W = V
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = a7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == co {
		m.StepsLeft = b
		return 1
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if a8 != 0 {
		au = a8
		goto ax
	}
	W = V
	goto e
y:
	if Y != 0 {
		C = X
		ae = Y
		t = A
		u = q
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = base.B2i32(bc <= 0)
	if bc <= 0 {
		C = X
		ae = ct
		t = A
		u = q
		goto j
	}
	bd = 8
	be = 0
	goto z
B:
	cv = *(*int32)(unsafe.Add(a, uint32(s+av)))
	ab = cv
	goto C
D:
	bg = 0
	m.StepsLeft = b - 1
	cx = Fn2391(m, bg, ab, c, -1)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		L = s
		N = B
		O = ab
		P = aa
		Q = r
		R = bg
		goto b
	}
	ac = cx
	goto E
F:
	cA = base.B2i32(ac == 0)
	if ac == 0 {
		bK = s
		bL = B
		bM = cA
		bN = aa
		goto ac
	}
	bh = s + 16
	ad = B + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	bj = base.B2i32(ad < bi)
	if ad < bi {
		s = bh
		B = ad
		av = aw
		aa = bj
		goto A
	}
	bk = bh
	bl = ad
	bm = aw
	bn = bj
	goto G
H:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = cC
	goto I
J:
	bp = 0
	m.StepsLeft = b - 1
	cE = Fn2230(m, C, c, bp, bp)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cF = m.G1
	if cF == bq {
		L = C
		N = ae
		O = t
		P = u
		Q = r
		R = bq
		goto b
	}
	f = cE
	goto K
L:
	if f == 0 {
		goto m
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cH != 169 {
		goto m
	}
	cI = 172
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cI)
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = cJ
	goto M
N:
	if af != 0 {
		o = af
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = cL
	goto O
P:
	br = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	ah = ag
	D = f
	ay = br
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	az = br
aB:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(az == bs) != 0 {
		goto aC
	}
	h = ay
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(az == 1) != 0 {
		goto aG
	}
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
aJ:
	c9 = m.G1
	if c9 == 0 {
		goto aK
	}
n:
	da = m.G1
	if da == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		L = ag
		N = f
		O = t
		P = u
		Q = r
		R = 2
		goto b
	}
	aC = aB
	goto Q
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ah = cS
	D = cU
	ay = cT
	goto az
o:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bv
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ah
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bu
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aB = 0
	goto f
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	az = c1
	goto aB
aC:
	m.StepsLeft = b - 1
	c3 = Fn1603(m, ah, 72)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bu = ay
		bv = 0
		goto o
	}
	h = c3
	goto aD
aE:
	if h != 0 {
		goto aJ
	}
	if D == 0 {
		goto n
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1583(m, ah, D)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c7 = m.G1
	if c7 == bt {
		bu = h
		bv = bt
		goto o
	}
	goto aH
aI:
	aB = h
	goto f
aK:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	goto n
aL:
	aB = h
	goto f
S:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = bw
	E = base.B2i32(bw < dn)
	goto T
U:
	if E != 0 {
		ak = o
		al = aD
		goto Y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	F = dp
	goto V
W:
	aE = 0
	dr = m.G1
	if dr == 2 {
		goto aM
	}
	i = F
	d = o
	H = f
	bx = aE
	bU = 0
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	ai = aE
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	n = bx
	bz = aE
aR:
	dJ = m.G1
	if dJ == 0 {
		goto aS
	}
	aV = bU
aT:
	dN = m.G1
	bA = 0
	if base.B2i32(dN == bA)|base.B2i32(ai == bA) != 0 {
		goto aU
	}
	v = n
aV:
	dQ = m.G1
	if v != 0 {
		goto aW
	}
	bB = 1
aX:
	if bB == 0 {
		I = v
		goto aY
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ai == 1) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	aj = base.B2i32(H == 0)
a2:
	if aj != 0 {
		goto a3
	}
	bD = 1
a4:
	if bD != 0 {
		goto a5
	}
a6:
	dX = m.G1
	if dX == 0 {
		goto a7
	}
	aF = aj
	aG = v
p:
	dY = m.G1
	if dY != 0 {
		goto a8
	}
	bE = aF
a9:
	I = bE
aY:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		L = o
		N = f
		O = F
		P = E
		Q = r
		R = 3
		goto b
	}
	aM = aL
	goto X
aM:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = dw
	d = dz
	H = dx
	bx = dy
	bU = eG
	goto aN
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aV
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	aL = 0
	goto g
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ai = dG
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by << 1
	dI = *(*int32)(unsafe.Add(a, uint32(i)+380))
	n = by<<5 | 8
	bz = base.B2i32(uint32(dI) <= uint32(d))
	goto aR
aS:
	if bz != 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if uint32(dK) <= uint32(d) {
		goto bb
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+376))
	if uint32(d) < uint32(dL) {
		goto i
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+334)))
	if uint32(n) <= uint32(dM) {
		aF = d
		aG = n
		goto p
	}
i:
	aV = base.I64_extend_i32_u(n)
	goto aT
bb:
	if 129 <= uint32(n) {
		goto i
	}
	aF = d
	aG = n
	goto p
aU:
	m.StepsLeft = b - 1
	dO = Fn1604(m, i, d, aV)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aI = d
		aJ = n
		aK = 0
		goto h
	}
	v = dO
	goto aV
aW:
	bB = dQ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn1783(m, i, d)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dS = m.G1
	if dS == bC {
		aI = d
		aJ = v
		aK = bC
		goto h
	}
	goto a0
a1:
	aj = d
	goto a2
a3:
	bD = dT
	goto a4
a5:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	goto a6
bc:
	m.StepsLeft = b - 1
	Fn1583(m, i, H)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aI = aj
		aJ = v
		aK = 2
		goto h
	}
	goto bd
a7:
	aL = 0
	goto g
a8:
	bE = aG
	goto a9
ba:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	aH = I + bF<<4
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aH+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = H
	aL = I
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	aN = al<<4 + ak
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 0
	bG = aN + 12
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	bH = aN + 8
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = bH
	bJ = bG
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	aP = K
	aQ = -1
	aR = 1
	bQ = am
	goto af
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ee
	bP = 0
	goto ae
ag:
	aS = aP
	goto ah
ai:
	if aS != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 134217728
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = bR
	aT = ei
	aU = eh
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1583(m, aU, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		L = an
		N = aQ
		O = aR
		P = aT
		Q = aU
		R = 4
		goto b
	}
	goto al
am:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	em = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(em)
	if aR != 0 {
		goto be
	}
	bS = aQ
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an & 515
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+48))
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	if an&3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT
	goto c
be:
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bS = eo - 1
	goto bf
an:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+83)))
	if eu != 0 {
		w = Z
		goto a
	}
	goto ao
ap:
	bT = ao
	goto aq
ar:
	m.StepsLeft = b
	return w
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, t, R, C, ae, D, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, bv, bw, bx, by, bz, bA, bB int32
	var A, bC, bD, aC, aD, af, n, aE, bE, aF, bF, aG, bG, aH, S, aI int32
	var aJ, aK, e, aL, B, ag, ah, ai, aj, ak, g, aM, E, aN, al, F int32
	var i, bH, bI, T, U, bJ, G, aO, aP, aQ, bK, V, u, v, H, bL int32
	var aR, bM, aS, aT, bN, bO, aU, bP, W, bQ, aV, w, X, j, am, x int32
	var o, bR, Y, bS, bT, Z, bU, aa, bV, bW, aW, bX, aX, bY, aY, aZ int32
	var a0, a1, bZ, I, b0, b1, b2, a2, b3, J, an, b4, h, b5, b6, b7 int32
	var k, b8, b9, ca, cb, cc, a3, y, cd, ce, ab, cf, cg, ch, a4, ci int32
	var ac, K, cj, a5, ck, cl, cm, a6, cn, ao, co, a7, z, ad, a8, p int32
	var q, r, s, l, cp, ap, cq, cr, L, N, O, P, Q, cs, ct, cu int32
	var cv, cw, cx, d, cy, cz, cA int32
	f = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	t = l0
	R = l1
	C = l2
	ae = l3
	D = l4
	aq = f
	ar = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	A = f
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	af = ar
	n = au
	aE = aw
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	aI = R
	aJ = D
	aK = aq
	e = af
	aL = as
	B = av
	ag = ax
	ah = ay
	ai = az
	aj = aA
	ak = aB
n:
	g = aI
	aM = ae
	E = aJ
	aN = aK
	al = aL
	F = at
	i = aE
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto p
	}
	T = aM
	U = aN
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	V = T
	u = U
	v = al
	H = F
s:
	bL = m.G1
	if H != 0 {
		goto t
	}
	aR = 1
u:
	if aR != 0 {
		goto v
	}
	W = V
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	j = W
	am = u
	x = v
	o = H
d:
	bR = m.G1
	if bR != 0 {
		goto y
	}
	Y = base.B2i32(ah == 0)
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	Z = Y
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	aa = Z
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	aX = aa
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	a0 = aX
H:
	a1 = a0
I:
	bZ = m.G1
	if bZ != 0 {
		goto J
	}
	I = g + C
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto L
	}
	a2 = j
M:
	b3 = m.G1
	if b3 == 0 {
		p = g
		q = I
		r = x
		s = o
		l = i
		goto a
	}
	J = a2
	an = I
e:
	b4 = m.G1
	if b4 != 0 {
		goto N
	}
	h = g + C
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 3) != 0 {
		goto P
	}
	k = x
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ac = J
	K = o
S:
	cj = m.G1
	if K != 0 {
		goto T
	}
	a5 = 1
U:
	if a5 != 0 {
		goto V
	}
	ao = ac
W:
	co = m.G1
	if co == 0 {
		goto X
	}
	a8 = K
Y:
	p = g
	q = h
	r = k
	s = a8
	l = i
a:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
f:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 68
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = be
	R = bu
	C = bf
	ae = bg
	D = bh
	aq = bi
	ar = bj
	as = bk
	at = bl
	au = bm
	av = bn
	aw = bo
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	goto h
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ak
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 68
	m.StepsLeft = b
	return
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	A = bB
	goto j
k:
	bD = m.G0
	aC = bD - 32
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	af = base.B2i32(aD <= 0)
	n = aC
	aE = aD
	goto l
m:
	if af != 0 {
		goto f
	}
	aF = D & 1
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = D & 253
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+27)))
	aH = bG & 128
	if aH != 0 {
		goto ac
	}
	S = aG
ad:
	aI = 0
	aJ = R + 20
	aK = aG
	e = bF
	aL = aH
	B = 82 - aF
	ag = aF
	ah = S & 2
	ai = S & 8
	aj = S & 4
	ak = ae - 1
	goto n
ac:
	S = D
	goto ad
p:
	bI = *(*int32)(unsafe.Add(a, uint32(E-12)))
	T = bI
	U = base.B2i32(aj == 0)
	goto q
r:
	if U != 0 {
		j = T
		am = U
		x = al
		o = F
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aO = base.B2i32(G == 0)
	if G == 0 {
		j = T
		am = G
		x = aO
		o = F
		goto d
	}
	if ai == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)+108))
		bK = *(*int32)(unsafe.Add(a, uint32(e)+112))
		V = aQ
		u = G + ak
		v = g + C
		H = base.B2i32(aQ < bK)
		goto s
	}
	aP = 1
	p = g - aP
	q = G
	r = aO
	s = F
	l = i - aP
	goto a
t:
	aR = bL
	goto u
v:
	bM = m.G1
	aS = 0
	if base.B2i32(bM == aS)|base.B2i32(A == aS) != 0 {
		goto ae
	}
	aU = V
af:
	bP = m.G1
	if bP == 0 {
		p = g
		q = u
		r = v
		s = H
		l = i
		goto a
	}
	W = aU
	goto w
ae:
	aT = 0
	m.StepsLeft = b - 1
	bN = Fn1777(m, e, B, u, v, aT)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		L = V
		N = u
		O = v
		P = H
		Q = aT
		goto b
	}
	aU = bN
	goto af
x:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = W + 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+104))
	w = aV + W*20
	X = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(X)
	p = g
	q = u
	r = v
	s = aV
	l = i
	goto a
y:
	Y = am
	goto z
A:
	if Y != 0 {
		J = j
		an = Y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1092
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1093
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(bT)
	Z = base.B2i32(j == 0)
	goto B
C:
	if Z != 0 {
		a1 = Z
		goto I
	}
	aa = n + 4
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn1763(m, aa, j)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		L = j
		N = aa
		O = x
		P = o
		Q = aW
		goto b
	}
	aX = bW
	goto F
G:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(n)+24)))
	aZ = base.B2i32(aY == 0)
	if aY == 0 {
		J = j
		an = aZ
		goto e
	}
	a0 = aZ
	goto H
J:
	I = a1
	goto K
L:
	m.StepsLeft = b - 1
	b1 = Fn2386(m, t, j, I)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		L = j
		N = I
		O = x
		P = o
		Q = 2
		goto b
	}
	a2 = b1
	goto M
N:
	h = an
	goto O
P:
	m.StepsLeft = b - 1
	b6 = Fn2341(m, t, J, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		L = J
		N = h
		O = x
		P = o
		Q = 3
		goto b
	}
	k = b6
	goto Q
R:
	if h == k {
		p = g
		q = h
		r = k
		s = o
		l = i
		goto a
	}
	if ag == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+83)))
	if ca == 0 {
		goto ag
	}
	y = 18703480
ah:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cd != 81 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab+cf != k {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cg+ab != h {
		goto c
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if ch == 0 {
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = ab
		p = g
		q = h
		r = k
		s = ab
		l = i
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+112))
	ac = a4
	K = base.B2i32(a4 < ci)
	goto S
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	a3 = 20
	y = cb + cc*a3 - a3
	goto ah
T:
	a5 = cj
	goto U
V:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(A == 4) != 0 {
		goto ai
	}
	a6 = ac
aj:
	cn = m.G1
	if cn == 0 {
		p = g
		q = h
		r = k
		s = K
		l = i
		goto a
	}
	ao = a6
	goto W
ai:
	m.StepsLeft = b - 1
	cl = Fn1777(m, e, B, k, h, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		L = ac
		N = h
		O = k
		P = K
		Q = 4
		goto b
	}
	a6 = cl
	goto aj
X:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = ao + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = a7 + ao*20
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(ad)
	a8 = a7
	goto Y
Z:
	ap = p + 1
	cq = base.B2i32(ap < l)
	if ap < l {
		g = ap
		aM = cq
		E = E + 16
		aN = q
		al = r
		F = s
		i = l
		goto o
	}
	goto f
aa:
	m.G0 = n + 32
	goto ab
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, aQ, r, e int32
	var f, g, J, K, L, aR, aS, aT, aU, aV, aW, aX, y, aY, aZ, N int32
	var O, P, a0, Q, z, n, s, a1, u, a2, a3, R, a4, a5, a6, S int32
	var a7, o, A, a8, a9, ba, bb, bc, T, bd, v, be, bf, U, w, B int32
	var bg, i, l, bh, C, V, j, W, p, X, D, Y, b, Z, c, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, bi, at, au, E, av, aw, x, bj, ax, ay, az, bk, bl, bm int32
	var bn, bo, bp, k, bq, br, bs int32
	var aA, bt, bu, F, G, aB, aC, H, t, I, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aD, aE int64
	q = 0
	aA = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	r = l0
	e = l1
	f = l2
	g = l3
	J = q
	K = q
	L = q
	F = aA
	G = aA
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	y = q
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	Q = q
	z = J
	n = K
	s = L
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	u = z
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
n:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(y == R) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	o = r
	A = u
	t = F
	I = G
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	v = e
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	U = n
z:
	w = v
	B = U
c:
	bg = m.G1
	if bg == 0 {
		goto A
	}
B:
	i = w
	l = B
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
E:
	x = i
a:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bu = *(*int64)(unsafe.Add(a, uint32(h)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = aK
	e = aQ
	f = aL
	g = aM
	J = aN
	K = aO
	L = aP
	F = bt
	G = bu
	goto f
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = az
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = aE
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 44
	m.StepsLeft = d
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	y = aX
	goto h
i:
	aZ = m.G0
	N = aZ - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O + f
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = P
	z = base.B2i32(uint32(P) <= uint32(a0))
	n = O
	s = N
	goto j
k:
	if z != 0 {
		i = e
		l = n
		goto C
	}
	u = base.B2i32(Q < 200)
	goto l
m:
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 200
	goto n
o:
	m.StepsLeft = d - 1
	Fn1644(m, r, 16904492, s)
	a = m.M
	d = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		ax = r
		ay = u
		aD = F
		aE = G
		az = 0
		goto d
	}
	goto p
q:
	x = 0
	goto a
s:
	aB = base.I64_extend_i32_s(f) + base.I64_extend_i32_s(n)<<1
	aC = 200
	if aB < aC {
		goto G
	}
	H = aC
H:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+380))
	o = S
	A = base.B2i32(uint32(a7) <= uint32(e))
	t = H*48 | 8
	I = H
	goto t
G:
	H = aB
	goto H
u:
	if A != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(a9) <= uint32(e) {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+376))
	if uint32(e) < uint32(ba) {
		goto b
	}
	bv = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	if uint64(t) <= uint64(bv) {
		w = e
		B = n
		goto c
	}
b:
	goto v
I:
	if 129 <= uint64(t) {
		goto b
	}
	w = e
	B = n
	goto c
w:
	m.StepsLeft = d - 1
	bc = Fn1604(m, o, e, t)
	a = m.M
	d = m.StepsLeft
	T = 1
	bd = m.G1
	if bd == T {
		ax = o
		ay = A
		aD = t
		aE = I
		az = T
		goto d
	}
	v = bc
	goto x
y:
	if v != 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(v)))
		U = bf
		goto z
	}
	x = 0
	goto a
A:
	*(*uint32)(unsafe.Add(a, uint32(w)+4)) = uint32(I)
	goto B
D:
	if g < l {
		goto J
	}
	at = l
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + f
	au = f * 48
	if au != 0 {
		goto L
	}
M:
	if f <= 0 {
		x = i
		goto a
	}
	E = i + g*48 + 24
	av = g
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = -1
	aw = av + 1
	if aw < f+g {
		E = E + 48
		av = aw
		goto N
	}
	goto E
J:
	C = (l - g) & 3
	if C != 0 {
		goto O
	}
	D = l
P:
	if uint32(g-l) <= 4294967292 {
		goto Q
	}
R:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	at = bi
	goto K
O:
	V = 48
	j = i + l*V - 40
	W = C
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = j + f*V
	bw = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bB
	X = W - 1
	if X != 0 {
		j = j - 48
		W = X
		goto S
	}
	D = l - C
	goto P
Q:
	Y = 48
	b = i + D*Y - 184
	Z = D
T:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = b + f*Y
	aa = 184
	bC = *(*int64)(unsafe.Add(a, uint32(b+aa)))
	*(*int64)(unsafe.Add(a, uint32(c+aa))) = bC
	ab = 176
	bD = *(*int64)(unsafe.Add(a, uint32(b+ab)))
	*(*int64)(unsafe.Add(a, uint32(c+ab))) = bD
	ac = 168
	bE = *(*int64)(unsafe.Add(a, uint32(b+ac)))
	*(*int64)(unsafe.Add(a, uint32(c+ac))) = bE
	ad = 160
	bF = *(*int64)(unsafe.Add(a, uint32(b+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bF
	ae = 152
	bG = *(*int64)(unsafe.Add(a, uint32(b+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bG
	af = 144
	bH = *(*int64)(unsafe.Add(a, uint32(b+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bH
	ag = 96
	bI = *(*int64)(unsafe.Add(a, uint32(b+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bI
	ah = 104
	bJ = *(*int64)(unsafe.Add(a, uint32(b+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bJ
	ai = 112
	bK = *(*int64)(unsafe.Add(a, uint32(b+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bK
	aj = 120
	bL = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bL
	ak = 128
	bM = *(*int64)(unsafe.Add(a, uint32(b+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bM
	al = 136
	bN = *(*int64)(unsafe.Add(a, uint32(b+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bN
	am = 88
	bO = *(*int64)(unsafe.Add(a, uint32(b+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bO
	an = 80
	bP = *(*int64)(unsafe.Add(a, uint32(b+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bP
	ao = 72
	bQ = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bQ
	ap = -64
	bR = *(*int64)(unsafe.Add(a, uint32(b-ap)))
	*(*int64)(unsafe.Add(a, uint32(c-ap))) = bR
	aq = 56
	bS = *(*int64)(unsafe.Add(a, uint32(b+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bS
	ar = 48
	bT = *(*int64)(unsafe.Add(a, uint32(b+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	as = Z - 4
	if g < as {
		b = b - 192
		Z = as
		goto T
	}
	goto R
L:
	base.MemoryFill(m, g*48+i+8, int32(0), au)
	goto M
F:
	m.G0 = s + 16
	m.StepsLeft = d
	return x
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, d, e, f, n, as, ac, J, at, B, ad, bl, bm, bn, bo, bp int32
	var bq, br, j, bs, au, bt, bu, K, L, bv, av, bw, aw, ax, bx, by int32
	var bz, bA, bB, bC, ay, N, b, ae, k, bD, az, bE, G, C, O, bF int32
	var aA, bG, bH, aB, bI, af, bJ, P, bK, aC, aD, bL, D, aE, aF, aG int32
	var ag, ah, h, H, bM, aH, Q, ai, bN, bO, A, bP, R, bQ, aI, aJ int32
	var aK, S, T, aj, bR, aL, bS, bT, aM, l, ak, o, bU, bV, p, bW int32
	var aN, bX, bY, bZ, b0, aO, aP, b1, b2, b3, b4, U, b5, aQ, b6, aR int32
	var aS, V, b7, aT, aU, b8, W, al, am, an, b9, aV, ca, cb, aW, cc int32
	var ao, E, F, X, Y, cd, ce, cf, aX, cg, Z, aY, aZ, ch, a0, ci int32
	var cj, ap, ck, aa, cl, cm, I, a1, ab, a2, cn, co, cp, cq, cr, a3 int32
	var aq, ar, cs, a4, ct, cu, cv, cw, cx, cy, a5, cz, cA, cB, q, r int32
	var s, t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, i, cI, cJ int32
	var cK int32
	z = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	d = l0
	e = l1
	f = l2
	n = l3
	as = z
	ac = z
	J = z
	at = z
	B = z
	ad = z
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	j = z
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	K = as
	L = at
l:
	bv = m.G1
	if K != 0 {
		goto m
	}
	av = 1
n:
	if av != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	N = K
	b = ac
	ae = L
	k = ad
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	G = N
	C = J
	O = ae
t:
	bF = m.G1
	if G != 0 {
		goto u
	}
	aA = 1
v:
	if aA != 0 {
		goto w
	}
	P = O
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	aF = G
	aG = B
z:
	ag = aF
	ah = C
	h = P
	H = aG
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Q = ag
	ai = ah
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	S = Q
	T = ai
	aj = H
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aM = S
F:
	l = T
	ak = aj
	o = aM
e:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	p = ak
H:
	bW = m.G1
	if p != 0 {
		goto I
	}
	aN = 1
J:
	if aN != 0 {
		goto K
	}
L:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto M
	}
	aO = base.B2i32(o == 0)
N:
	if aO != 0 {
		goto O
	}
	aP = 1
P:
	if aP != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	U = o
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	W = f
	al = U
	am = l
	an = p
V:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	aW = e
X:
	cc = m.G1
	if cc == 0 {
		goto b
	}
	ao = aW
	E = W
	F = al
	X = am
	Y = an
f:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto Y
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(E)+5)))
	if cf < 66 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = aX
	aY = base.B2i32(aX < cg)
Z:
	if aY != 0 {
		goto aa
	}
	aZ = 1
ab:
	if aZ != 0 {
		goto ac
	}
	aa = Z
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	a1 = F
af:
	ab = aa
	a2 = a1
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	aq = ab
	ar = E
ai:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 7) != 0 {
		goto aj
	}
b:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 40
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bb
	e = bk
	f = bc
	n = bd
	as = be
	ac = bf
	J = bg
	at = bh
	B = bi
	ad = bj
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = c
	return
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+140))
	K = base.B2i32(au < bu)
	L = au
	goto l
m:
	av = bv
	goto n
o:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(j == aw) != 0 {
		goto am
	}
an:
	by = m.G1
	if by == 0 {
		goto ao
	}
	goto p
am:
	ax = 0
	m.StepsLeft = c - 1
	Fn1644(m, d, 16833443, ax)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = e
		r = f
		s = K
		t = ac
		u = J
		v = L
		w = B
		x = ad
		y = ax
		goto a
	}
	goto an
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = -1
	m.StepsLeft = c
	return
q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+56))
	N = base.B2i32(0 < ay)
	b = bC
	ae = ay
	k = bB
	goto r
s:
	if N != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+108))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
		G = base.B2i32(az < bE)
		C = ae - 1
		O = az
		goto t
	}
	ag = N
	ah = J
	h = 0
	H = B
	goto d
u:
	aA = bF
	goto v
w:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 1) != 0 {
		goto ap
	}
	af = O
aq:
	bJ = m.G1
	if bJ == 0 {
		ag = G
		ah = C
		h = af
		H = B
		goto d
	}
	P = af
	goto x
ap:
	m.StepsLeft = c - 1
	bH = Fn1777(m, b, 20, C, 0, n)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		q = e
		r = f
		s = G
		t = b
		u = C
		v = O
		w = B
		x = k
		y = aB
		goto a
	}
	af = bH
	goto aq
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
	aC = 20
	aD = P * aC
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = aD + bL
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	aF = D
	aG = aD
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	Q = aH
	ai = base.B2i32(aH == 0)
	goto B
C:
	if ai != 0 {
		R = H
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if bO != 0 {
		R = H
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if A == 0 {
		R = A
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q <= bP {
		goto ar
	}
	R = A
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bQ
	ak = R
	o = 0
	goto e
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A+Q<<4-8)))
	if aK == aJ {
		l = aI
		ak = A
		o = aJ
		goto e
	}
	S = aK
	T = aI
	aj = A
	goto D
E:
	aL = 0
	m.StepsLeft = c - 1
	bS = Fn2230(m, T, S, aL, aL)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = e
		r = f
		s = S
		t = b
		u = T
		v = h
		w = aj
		x = k
		y = 2
		goto a
	}
	aM = bS
	goto F
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	p = bV
	goto H
I:
	aN = bW
	goto J
K:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 3) != 0 {
		goto as
	}
at:
	goto L
as:
	m.StepsLeft = c - 1
	Fn2210(m, d, o, n)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 3
		goto a
	}
	goto at
M:
	aO = p
	goto N
O:
	aP = bZ
	goto P
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 4) != 0 {
		goto au
	}
av:
	goto R
au:
	m.StepsLeft = c - 1
	Fn1583(m, l, o)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 4
		goto a
	}
	goto av
S:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	U = base.B2i32(b4&32 == 0)
	goto T
U:
	if U != 0 {
		ao = e
		E = f
		F = U
		X = l
		Y = p
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	b6 = base.B2i32(aQ&1 == 0)
	if aQ&1 == 0 {
		ao = e
		E = f
		F = b6
		X = l
		Y = p
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aS != 0 {
		goto aw
	}
	V = d
ax:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+27)))
	aT = 2
	aU = b7 | aT
	*(*uint16)(unsafe.Add(a, uint32(V)+27)) = uint16(aU)
	b8 = base.I32_div_s(f-aR, int32(12))
	W = b8 + aT
	al = aR
	am = V
	an = aU
	goto V
aw:
	V = aS
	goto ax
W:
	aV = 1
	m.StepsLeft = c - 1
	ca = Fn2208(m, b, 96, n, aV, W, e, -5)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == aV {
		q = e
		r = W
		s = al
		t = b
		u = am
		v = h
		w = an
		x = k
		y = 5
		goto a
	}
	aW = ca
	goto X
Y:
	Z = ao
	aY = F
	goto Z
aa:
	aZ = cd
	goto ab
ac:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	ap = Z
az:
	ck = m.G1
	if ck == 0 {
		ab = ap
		a2 = F
		goto ag
	}
	aa = ap
	goto ad
ay:
	a0 = 1
	m.StepsLeft = c - 1
	ci = Fn1777(m, b, 97, n, a0, 0)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a0 {
		q = Z
		r = E
		s = F
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 6
		goto a
	}
	ap = ci
	goto az
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = cm + aa*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = 97
	a1 = I
	goto af
ah:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab < 0 {
		goto aA
	}
	a3 = ab
aB:
	aq = cq + a3*20
	ar = E + 5
	goto ai
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = cr - 1
	goto aB
aj:
	a4 = 1
	m.StepsLeft = c - 1
	Fn1767(m, b, aq, ar, a4)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == a4 {
		q = aq
		r = ar
		s = a2
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 7
		goto a
	}
	goto b
ak:
	if h != 0 {
		goto aC
	}
aD:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if k < cz {
		goto aE
	}
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB - 1
	goto al
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto aG
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = cy + h*20
aH:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cv
	goto aD
aG:
	a5 = 18703480
	goto aH
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cA)+68)) = -1
	goto aF
}
func Fn2593(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, a7, n, ai, aj int32
	var ak, f, o, a8, a9, ba, bb, bc, bd, be, g, bf, bg, al, C, q int32
	var c, bh, bi, D, bj, am, W, bk, an, bl, bm, X, bn, ao, bo, ap int32
	var bp, aq, E, u, bq, ar, br, F, as, Y, bs, bt, Z, at, au, bu int32
	var x, bv, av, G, y, bw, bx, by, aw, aa, bz, bA, H, bB, bC, bD int32
	var ax, I, e, bE, J, bF, bG, bH, ay, bI, az, aA, aB, K, bJ, bK int32
	var bL, ab, bM, bN, L, bO, bP, N, bQ, bR, bS, ac, bT, bU, aC, bV int32
	var bW, aD, aE, aF, aG, ad, bX, bY, O, bZ, b0, z, v, b1, aH, ae int32
	var P, b2, aI, Q, aJ, aK, p, b3, b4, r, d, R, b5, b6, b7, aL int32
	var b8, aM, aN, aO, S, b9, ca, cb, af, cc, cd, T, ce, cf, U, cg int32
	var ch, ci, ag, cj, ck, cl, cm, cn, aP, aQ, aR, ah, co, cp, V, cq int32
	var cr, A, B, cs, aS, aT, aU, aV, aW, ct, cu, h, i, j, k, l int32
	var cv, cw, cx, cy, cz, cA, w, cB, cC, cD int32
	_, _, _, _ = bU, bV, ck, cm
	s = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	n = l0
	ai = s
	aj = s
	ak = s
	f = s
	o = s
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	g = s
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	C = ai
	q = aj
	c = ak
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	D = C
o:
	bj = m.G1
	if D != 0 {
		goto p
	}
	am = 1
q:
	W = 0
	bk = m.G1
	if base.B2i32(bk == W)|base.B2i32(g == W) != 0 {
		goto r
	}
	an = W
s:
	if an != 0 {
		goto t
	}
	X = D
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	ap = X
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	E = ap
	u = q
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	Y = E
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	Z = Y
d:
	at = Z
	au = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto F
	}
	G = at
	y = au
G:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	by = m.G1
	if by == 0 {
		at = G
		au = y
		goto E
	}
	aw = G
	aa = y
J:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	H = aw
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	I = H
	e = aa
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	J = I
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	K = J
T:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	bL = m.G1
	if bL == 0 {
		z = K
		v = f
		goto b
	}
	ab = K
e:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	L = ab
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	N = L
Z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	ac = N
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	aE = ac
	aF = f
ad:
	aG = aE
	ad = aF
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	O = aG
ag:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
ai:
	z = O
	v = ad
b:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	ae = z
	P = e
ak:
	b2 = m.G1
	if P != 0 {
		goto al
	}
	aI = 1
am:
	if aI != 0 {
		goto an
	}
	aT = ae
	aU = P
	aV = v
	aW = o
ao:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 11) != 0 {
		goto ap
	}
f:
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = a2
	ai = a7
	aj = a3
	ak = a4
	f = a5
	o = a6
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = l
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto k
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = base.B2i32(al == 0)
	q = al
	c = bg
	goto m
n:
	if C != 0 {
		ap = C
		goto x
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+151)))
	D = base.B2i32(bi == 0)
	goto o
p:
	am = bj
	goto q
r:
	an = am
	goto s
t:
	m.StepsLeft = b - 1
	bl = Fn1642(m, q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = D
		i = q
		j = f
		k = o
		l = 0
		goto a
	}
	X = bl
	goto u
v:
	m.StepsLeft = b - 1
	Fn1580(m, q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bo = m.G1
	if bo == ao {
		h = X
		i = q
		j = f
		k = o
		l = ao
		goto a
	}
	goto w
y:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+268))
	E = base.B2i32(aq == 0)
	u = aq
	goto z
A:
	if E != 0 {
		Z = E
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if ar == 0 {
		goto aq
	}
	as = ar
ar:
	Y = as
	goto B
aq:
	br = *(*int32)(unsafe.Add(a, uint32(u)+24))
	F = br - 1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = F
	if F != 0 {
		Z = F
		goto d
	}
	as = F
	goto ar
C:
	m.StepsLeft = b - 1
	Fn1579(m, c, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = Y
		i = u
		j = f
		k = o
		l = 2
		goto a
	}
	goto D
F:
	x = *(*int32)(unsafe.Add(a, uint32(n)+272))
	bv = base.B2i32(x == 0)
	if x == 0 {
		aw = bv
		aa = x
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+272)) = av
	G = av
	y = x
	goto G
H:
	m.StepsLeft = b - 1
	Fn1978(m, c, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = G
		i = y
		j = f
		k = o
		l = 3
		goto a
	}
	goto I
K:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+276))
	H = bA
	goto L
M:
	m.StepsLeft = b - 1
	Fn1578(m, c, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = H
		i = aa
		j = f
		k = o
		l = 4
		goto a
	}
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = base.B2i32(ax == 0)
	e = ax
	goto P
Q:
	if I != 0 {
		z = I
		v = f
		goto b
	}
	J = base.B2i32(c == 0)
	goto R
S:
	if J != 0 {
		ab = J
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bG) <= uint32(e) {
		goto as
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bH) <= uint32(e) {
		goto at
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bI)) {
		az = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = az
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		z = az
		v = f
		goto b
	}
as:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aB = base.B2i32(aA == 0)
	if aA == 0 {
		ab = aB
		goto e
	}
	K = aB
	goto T
at:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	z = ay
	v = f
	goto b
U:
	m.StepsLeft = b - 1
	Fn1582(m, c, e)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = K
		i = e
		j = f
		k = o
		l = 5
		goto a
	}
	goto V
W:
	bN = *(*int32)(unsafe.Add(a, _consts[16]))
	L = base.B2i32(bN == 0)
	goto X
Y:
	if L != 0 {
		aG = L
		ad = f
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	N = bP
	goto Z
aa:
	m.StepsLeft = b - 1
	bR = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = N
		i = e
		j = f
		k = o
		l = 6
		goto a
	}
	ac = bR
	goto ab
ac:
	bU = 18703064
	aC = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aC - ac
	bV = 18703100
	bW = *(*int32)(unsafe.Add(a, _consts[19]))
	aD = bW - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aD
	aE = aD
	aF = aC
	goto ad
af:
	bY = *(*int32)(unsafe.Add(a, _consts[20]))
	O = bY
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		h = O
		i = e
		j = ad
		k = o
		l = 7
		goto a
	}
	goto ai
aj:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+300))
	ae = aH
	P = base.B2i32(aH == 0)
	goto ak
al:
	aI = b2
	goto am
an:
	Q = ae
	aJ = P
	aK = v
	p = o
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
	r = Q
	d = aJ
	R = aK
aw:
	b5 = m.G1
	if b5 == 0 {
		goto ax
	}
	S = R
ay:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 8) != 0 {
		goto az
	}
aA:
	cb = m.G1
	if cb == 0 {
		A = S
		B = p
		goto c
	}
	af = S
g:
	cc = m.G1
	if cc == 0 {
		goto aB
	}
	T = af
aC:
	ce = m.G1
	if ce == 0 {
		goto aD
	}
	U = T
aE:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 9) != 0 {
		goto aF
	}
	ag = p
aG:
	cj = m.G1
	if cj == 0 {
		goto aH
	}
	aQ = U
aI:
	aR = aQ
	ah = ag
aJ:
	co = m.G1
	if co == 0 {
		goto aK
	}
	V = aR
aL:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 10) != 0 {
		goto aM
	}
aN:
	A = V
	B = ah
c:
	cs = m.G1
	if r != 0 {
		goto aO
	}
	aS = 1
aP:
	if aS == 0 {
		Q = r
		aJ = d
		aK = A
		p = B
		goto au
	}
	aT = r
	aU = d
	aV = A
	aW = B
	goto ao
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = b4
	d = Q
	R = base.B2i32(c == 0)
	goto aw
ax:
	if R != 0 {
		af = R
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(b6) <= uint32(d) {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(b7) <= uint32(d) {
		goto aR
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(b8)) {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		A = aM
		B = p
		goto c
	}
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aO = base.B2i32(aN == 0)
	if aN == 0 {
		af = aO
		goto g
	}
	S = aO
	goto ay
aR:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	A = aL
	B = p
	goto c
az:
	m.StepsLeft = b - 1
	Fn1582(m, c, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = r
		i = d
		j = S
		k = p
		l = 8
		goto a
	}
	goto aA
aB:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	T = base.B2i32(cd == 0)
	goto aC
aD:
	if T != 0 {
		aR = T
		ah = p
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	U = cf
	goto aE
aF:
	m.StepsLeft = b - 1
	ch = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = r
		i = d
		j = U
		k = p
		l = 9
		goto a
	}
	ag = ch
	goto aG
aH:
	ck = 18703064
	cl = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cl - ag
	cm = 18703100
	cn = *(*int32)(unsafe.Add(a, _consts[19]))
	aP = cn - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aP
	aQ = aP
	goto aI
aK:
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	V = cp
	goto aL
aM:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = r
		i = d
		j = V
		k = ah
		l = 10
		goto a
	}
	goto aN
aO:
	aS = cs
	goto aP
ap:
	m.StepsLeft = b - 1
	Fn1662(m, n)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = aT
		i = aU
		j = aV
		k = aW
		l = 11
		goto a
	}
	goto f
	goto f
}
func Fn2773(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bH, bI, bJ, bK, bL, i, bM, bN, bO, bP, bQ, bR, bS, G, x int32
	var aC, y, aa, aD, z, bT, bU, bV, bW, bX, bY, bZ, f, b0, aE, aF int32
	var aG, A, B, c, b1, b2, aH, b3, b4, H, b5, ab, aI, ac, I, b6 int32
	var aJ, J, e, b7, aK, K, ad, b8, aL, aM, t, ae, aN, af, b9, ca int32
	var aO, ag, L, cb, aP, j, aQ, aR, N, cc, cd, ce, g, O, cf, cg int32
	var P, ch, ci, aS, cj, ah, ck, cl, aT, cm, cn, aU, aV, aW, aX, Q int32
	var co, cp, C, cq, cr, cs, aY, ct, cu, aZ, a0, D, ai, aj, cv, R int32
	var a1, a2, a3, a4, a5, ak, a6, a7, cw, al, a8, a9, ba, bb, S, bc int32
	var bd, be, bf, bg, am, an, cx, bh, bi, ao, d, cy, bj, bk, bl, ap int32
	var aq, cz, bm, T, ar, cA, bn, bo, u, as, E, bp, bq, cB, br, v int32
	var w, cC, cD, U, cE, cF, V, cG, cH, cI, at, cJ, cK, bs, cL, cM int32
	var bt, bu, bv, bw, au, cN, cO, W, cP, cQ, cR, cS, bx, F, av, cT int32
	var by, X, bz, bA, bB, bC, bD, aw, ax, ay, az, cU, cV, Y, cW, cX int32
	var Z, cY, cZ, c0, aA, c1, c2, c3, c4, c5, bE, bF, bG, c6, c7, aB int32
	var c8, c9, da, db, dc, k, l, n, o, p, q, r, dd, de, df, dg int32
	var dh, di, s, dj, dk, dl int32
	_, _, _, _, _, _ = cl, cm, cK, cL, c2, c4
	h = 0
	bH = m.G1
	if bH == 2 {
		goto e
	}
	G = l0
	x = h
	aC = h
	y = h
	aa = h
	aD = h
	z = h
f:
	bT = m.G1
	if bT == 2 {
		goto g
	}
	f = h
h:
	b0 = m.G1
	if b0 == 0 {
		goto i
	}
	A = G
	B = aC
	c = aD
j:
	b1 = m.G1
	if b1 == 0 {
		goto k
	}
l:
	b2 = m.G1
	aH = 0
	if base.B2i32(b2 == aH)|base.B2i32(f == aH) != 0 {
		goto m
	}
	H = A
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aI = B
p:
	ac = H
	I = aI
b:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	J = ac
	e = aa
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	K = J
	ad = I
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	aL = x
v:
	aM = K
	t = aL
	ae = ad
	aN = y
	af = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	ag = aM
	L = aN
y:
	cb = m.G1
	if L != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	a0 = ag
	D = ae
	ai = L
	aj = af
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	a2 = a0
	a3 = t
E:
	a4 = a2
	a5 = a3
	ak = D
	a6 = ai
	a7 = aj
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	bc = a4
	bd = ak
H:
	be = bc
	bf = a5
	bg = bd
	am = a6
	an = a7
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	ao = be
	d = e
K:
	cy = m.G1
	if cy == 0 {
		goto L
	}
	ap = ao
	aq = bg
M:
	cz = m.G1
	if cz == 0 {
		goto N
	}
	T = ap
	ar = bf
O:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	bn = T
	bo = aq
Q:
	u = bn
	as = ar
	E = bo
	bp = am
	bq = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto S
	}
	v = bp
	w = bq
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = as
V:
	cE = m.G1
	if cE == 0 {
		goto W
	}
	V = U
X:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	at = V
Z:
	cJ = m.G1
	if cJ == 0 {
		goto aa
	}
	bu = at
	bv = w
ab:
	bw = bu
	au = bv
ac:
	cN = m.G1
	if cN == 0 {
		goto ad
	}
	W = bw
ae:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	cR = m.G1
	if cR == 0 {
		goto ah
	}
	bx = W
ai:
	F = bx
	av = au
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	bA = u
	bB = E
	bC = v
al:
	bD = bA
	aw = F
	ax = bB
	ay = bC
	az = av
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	Y = bD
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	Z = Y
aq:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 5) != 0 {
		goto ar
	}
	aA = Z
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	bF = aA
au:
	bG = bF
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	aB = bG
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
c:
	da = m.G1
	if da == 0 {
		goto az
	}
d:
	db = m.G1
	if db == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = bM
	x = bS
	aC = bN
	y = bO
	aa = bP
	aD = bQ
	z = bR
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = r
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 28
	m.StepsLeft = b
	return 0
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = bZ
	goto h
i:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	A = aG
	B = base.B2i32(aG == aE)
	c = aF
	goto j
k:
	if B != 0 {
		ac = A
		I = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	b3 = Fn1784(m, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = A
		l = x
		n = B
		o = y
		p = aa
		q = z
		r = 0
		goto a
	}
	H = b3
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ab != 0 {
		ac = H
		I = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	aI = ab
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = base.B2i32(aJ == 0)
	e = aJ
	goto r
s:
	if J != 0 {
		be = J
		bf = x
		bg = I
		am = y
		an = z
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = base.B2i32(aK <= 0)
	ad = aK
	goto t
u:
	if K != 0 {
		a4 = K
		a5 = x
		ak = ad
		a6 = y
		a7 = z
		goto F
	}
	aL = 0
	goto v
x:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ca+t<<2)))
	ag = aO
	L = base.B2i32(aO == 0)
	goto y
z:
	aP = cb
	goto A
B:
	j = ag
	aQ = ae
	aR = L
	N = af
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	g = aQ
	O = aR
aD:
	cf = m.G1
	if cf == 0 {
		goto aE
	}
	P = O
aF:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 1) != 0 {
		goto aG
	}
	ah = P
aH:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	aV = ah
	aW = N
aJ:
	aX = aV
	Q = aW
aK:
	co = m.G1
	if co == 0 {
		goto aL
	}
	C = aX
aM:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto aN
	}
aO:
	cs = m.G1
	if cs == 0 {
		goto aP
	}
	aY = j
aQ:
	ct = m.G1
	if ct != 0 {
		goto aR
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = cu
aS:
	a0 = aY
	D = aZ
	ai = C
	aj = Q
	goto C
aC:
	cd = *(*int32)(unsafe.Add(a, _consts[16]))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	g = ce
	O = base.B2i32(cd == 0)
	goto aD
aE:
	if O != 0 {
		aX = O
		Q = N
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, _consts[17]))
	P = cg
	goto aF
aG:
	m.StepsLeft = b - 1
	ci = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		k = j
		l = t
		n = g
		o = P
		p = e
		q = N
		r = aS
		goto a
	}
	ah = ci
	goto aH
aI:
	cl = 18703064
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = aT - ah
	cm = 18703100
	cn = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = cn - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aU
	aV = aU
	aW = aT
	goto aJ
aL:
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	C = cp
	goto aM
aN:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = j
		l = t
		n = g
		o = C
		p = e
		q = Q
		r = 2
		goto a
	}
	goto aO
aP:
	if g != 0 {
		j = g
		aQ = g
		aR = C
		N = Q
		goto aB
	}
	aY = g
	goto aQ
aR:
	aZ = g
	goto aS
D:
	R = t + 1
	a1 = base.B2i32(R < D)
	if R < D {
		aM = a1
		t = R
		ae = D
		aN = ai
		af = aj
		goto w
	}
	a2 = a1
	a3 = R
	goto E
G:
	al = ak << 2
	a8 = 0
	a9 = base.B2i32(al == a8)
	if a9 == a8 {
		goto aT
	}
	bb = a9
aU:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bc = al
	bd = bb
	goto H
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	base.MemoryFill(m, ba, int32(0), al)
	bb = ba
	goto aU
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ao = base.B2i32(bi == bh)
	d = bi
	goto K
L:
	if ao != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = 1
	bl = bj - bk
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	ap = base.B2i32(bk < bj)
	aq = bl
	goto M
N:
	if ap != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = base.B2i32(bm <= 0)
	ar = bm
	goto O
P:
	if T != 0 {
		bD = T
		aw = ar
		ax = aq
		ay = am
		az = an
		goto am
	}
	bn = d + 40
	bo = 0
	goto Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	v = br
	w = base.B2i32(br == 0)
	goto T
U:
	if w != 0 {
		F = as
		av = w
		goto aj
	}
	cD = *(*int32)(unsafe.Add(a, _consts[16]))
	U = base.B2i32(cD == 0)
	goto V
W:
	if U != 0 {
		bw = U
		au = w
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, _consts[17]))
	V = cF
	goto X
Y:
	m.StepsLeft = b - 1
	cH = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = u
		l = V
		n = E
		o = v
		p = d
		q = w
		r = 3
		goto a
	}
	at = cH
	goto Z
aa:
	cK = 18703064
	bs = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = bs - at
	cL = 18703100
	cM = *(*int32)(unsafe.Add(a, _consts[19]))
	bt = cM - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = bt
	bu = bt
	bv = bs
	goto ab
ad:
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
	W = cO
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = u
		l = W
		n = E
		o = v
		p = d
		q = au
		r = 4
		goto a
	}
	goto ag
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = cS
	goto ai
ak:
	by = u + 12
	X = E + 1
	bz = base.B2i32(X < F)
	if X < F {
		u = by
		as = F
		E = X
		bp = bz
		bq = av
		goto R
	}
	bA = by
	bB = X
	bC = bz
	goto al
an:
	cV = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = base.B2i32(cV == 0)
	goto ao
ap:
	if Y != 0 {
		bG = Y
		goto av
	}
	cX = *(*int32)(unsafe.Add(a, _consts[17]))
	Z = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	cZ = m.T0[Z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = Z
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 5
		goto a
	}
	aA = cZ
	goto as
at:
	c2 = 18703064
	c3 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = c3 - aA
	c4 = 18703100
	c5 = *(*int32)(unsafe.Add(a, _consts[19]))
	bE = c5 - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = bE
	bF = bE
	goto au
aw:
	c7 = *(*int32)(unsafe.Add(a, _consts[20]))
	aB = c7
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		k = aB
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 6
		goto a
	}
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto d
aA:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return dc
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, q, l, aj, ak, al, am, an, ao, ap, aq, ar, bU int32
	var bV, bW, bX, bY, bZ, b0, J, b1, b2, as, K, at, au, b3, av, b4 int32
	var b5, r, L, N, aw, ax, ay, s, z, az, aA, O, n, aB, b6, b7 int32
	var aC, P, b8, b9, aD, A, Q, R, aE, aF, ca, cb, aG, aH, o, cc int32
	var aI, aJ, t, S, cd, B, aK, ce, T, U, cf, aL, aM, aN, aO, h int32
	var aP, aQ, aR, V, aS, W, aT, aU, X, aV, Y, Z, C, cg, aa, ch int32
	var aW, ab, u, i, ci, aX, aY, aZ, a0, a1, ac, a2, a3, p, a4, cj int32
	var ck, a5, cl, cm, cn, co, cp, cq, v, D, w, cr, a6, cs, a7, ct int32
	var cu, E, cv, a8, F, cw, a9, ba, ad, cx, cy, bb, cz, G, cA, bc int32
	var bd, be, cB, c, bf, cC, cD, bg, bh, bi, bj, ae, cE, cF, g, cG int32
	var x, cH, bk, af, bl, bm, bn, bo, bp, cI, cJ, bq, br, bs, H, bt int32
	var cK, ag, cL, bu, bv, bw, cM, cN, cO, cP, cQ, cR, e, cS, cT, cU int32
	var cV, bx, ah, I, y, by, bz, j, cW, cX, cY, cZ, c0, c1, ai, bA int64
	var bB, bC int64
	_ = cc
	f = 0
	bD = m.G1
	if bD == 2 {
		goto d
	}
	k = l0
	q = l1
	l = l2
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	aq = f
	ar = f
	bx = 0
e:
	bU = m.G1
	if bU == 2 {
		goto f
	}
	J = f
g:
	b1 = m.G1
	if b1 == 0 {
		goto h
	}
	aM = q
	aN = aj
	aO = ak
	h = al
	aP = am
	aQ = an
	aR = ao
	V = ap
	aS = aq
	W = ar
i:
	aT = aM
	aU = aN
	X = aO
	aV = aP
	Y = aQ
	Z = aR
	C = aS
	ah = bx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto k
	}
	ab = aT
	u = aU
	i = aV
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	aZ = ab
	a0 = u
	a1 = Y
n:
	ac = aZ
	a2 = a0
	a3 = X
	p = a1
	a4 = Z
	I = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto p
	}
	v = a2
	D = a3
	w = a4
q:
	cr = m.G1
	if w != 0 {
		goto r
	}
	a6 = 1
s:
	if a6 != 0 {
		goto t
	}
	F = w
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	ad = v
	y = I
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 1) != 0 {
		goto x
	}
	G = ad
y:
	cA = m.G1
	if G != 0 {
		goto z
	}
	bc = 1
A:
	if bc == 0 {
		c = G
		bf = F
		bz = y
		goto B
	}
	bd = G
	be = F
	by = y
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	c = bd
	bf = be
	bz = by
B:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	bm = c
	bn = D
	bo = p
	bp = bf
	bA = bz
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	bq = bo
H:
	br = bm
	bs = bn
	H = bq
	bt = bp
	bB = bA
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
d:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 56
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
	cV = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bI
	q = bT
	l = bJ
	aj = bK
	ak = bL
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	bx = cV
	goto e
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bw
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 56
	m.StepsLeft = b
	return
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	J = b0
	goto g
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if b2 != 0 {
		goto a
	}
	as = q * 12
	K = l + 32
	at = as + K
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = b3 + au*56
	b4 = *(*int32)(unsafe.Add(a, uint32(av-48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av-52)))
	r = b4 - b5 + 1
	L = q
	N = l + as + 40
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
	if L <= aw {
		t = -1
		S = aw
		goto L
	}
	ax = L - 1
	ay = N - 12
	s = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if s == 0 {
		L = ax
		N = ay
		goto K
	}
	z = 0
	if s <= z {
		o = z
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	if s != 1 {
		goto M
	}
	R = z
	aE = aA
N:
	aF = az + aE*56
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = ca - cb + 1
	if aG < R {
		goto O
	}
	aH = aG
P:
	o = aH
c:
	cc = base.B2i32(o < r)
	if o < r {
		goto Q
	}
	aI = ax
R:
	if o < r {
		goto S
	}
	aJ = o
T:
	t = aI
	S = aJ
L:
	cd = base.B2i32(t < 0)
	if t < 0 {
		goto U
	}
	B = t
V:
	aK = K + B*12
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	U = B + 1
	cf = base.B2i32(T <= U)
	if T <= U {
		goto a
	}
	if t < 0 {
		goto W
	}
	aL = S
X:
	aM = cf
	aN = B
	aO = S
	h = aK
	aP = cd
	aQ = T
	aR = r
	V = aL
	aS = U
	W = K
	goto i
M:
	O = z
	n = az + 60
	aB = aA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n-56)))
	aC = b6 - b7 + 1
	if aC < O {
		goto Z
	}
	P = aC
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = b8 - b9 + 1
	if aD < P {
		goto ab
	}
	A = aD
ac:
	Q = aB + 2
	if s&2147483646 != Q {
		O = A
		n = n + 112
		aB = Q
		goto Y
	}
	if s&1 == 0 {
		o = A
		goto c
	}
	R = A
	aE = Q
	goto N
Z:
	P = O
	goto aa
ab:
	A = P
	goto ac
O:
	aH = R
	goto P
Q:
	aI = -1
	goto R
S:
	aJ = 0
	goto T
U:
	B = q
	goto V
W:
	aL = r
	goto X
k:
	aa = W + C*12
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ch != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = base.B2i32(aW <= 0)
	u = aW
	i = aa
	goto l
m:
	if ab != 0 {
		br = u
		bs = X
		H = Y
		bt = Z
		bB = ah
		goto I
	}
	aX = 56
	aY = u * aX
	aZ = u + 1
	a0 = aY
	a1 = aY - aX
	goto n
p:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = p + ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if V < cl-cm+1 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cp = *(*int32)(unsafe.Add(a, _consts[22]))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = cq
	D = co
	w = cp
	goto q
r:
	a6 = cr
	goto s
t:
	cs = m.G1
	a7 = 0
	if base.B2i32(cs == a7)|base.B2i32(J == a7) != 0 {
		goto ad
	}
	E = w
ae:
	cv = m.G1
	if E != 0 {
		goto af
	}
	a8 = 1
ag:
	if a8 == 0 {
		bd = v
		be = E
		by = I
		goto C
	}
	F = E
	goto u
ad:
	m.StepsLeft = b - 1
	ct = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		bu = v
		bv = w
		bC = I
		bw = 0
		goto b
	}
	E = ct
	goto ae
af:
	a8 = cv
	goto ag
v:
	a9 = 56
	ba = v*a9 + a9
	ad = ba
	y = base.I64_extend_i32_u(ba)
	goto w
x:
	m.StepsLeft = b - 1
	cy = Fn1591(m, D, y)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cz = m.G1
	if cz == bb {
		bu = ad
		bv = F
		bC = y
		bw = bb
		goto b
	}
	G = cy
	goto y
z:
	bc = cA
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 7
	goto a
E:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = cD * 56
	bh = 0
	bi = base.B2i32(bg == bh)
	if bi == bh {
		goto ah
	}
	ae = bi
ai:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = p + cF
	cW = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c1
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cG + x
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cH - x
	bk = p - 56
	af = ac - x
	bl = base.B2i32(uint32(x) < uint32(af))
	if uint32(x) < uint32(af) {
		ac = af
		a2 = bl
		a3 = g
		p = bk
		a4 = ae
		I = ai
		goto o
	}
	bm = bl
	bn = g
	bo = bk
	bp = ae
	bA = ai
	goto F
ah:
	bj = c + 56
	base.MemoryCopy(m, bj, c, bg)
	ae = bj
	goto ai
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bq = cJ
	goto H
J:
	ag = C + 1
	cL = base.B2i32(ag < H)
	if ag < H {
		aT = cL
		aU = br
		X = bs
		aV = i
		Y = H
		Z = bt
		C = ag
		ah = bB
		goto j
	}
	goto a
	goto a
}
func Fn3020(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aI, aJ, aK, aL, aM, t, aN, aO, aP, aQ, aR, aS, b, E, ad int32
	var A, h, i, aT, aU, aV, aW, aX, aY, aZ, g, a0, ap, a1, a2, d int32
	var a3, B, a4, ae, af, F, G, a5, aq, a6, ar, a7, a8, H, a9, u int32
	var ba, bb, I, bc, as, bd, be, J, K, at, au, bf, ag, av, aw, bg int32
	var bh, ah, ax, L, ai, r, f, bi, bj, bk, ay, az, N, O, bl, bm int32
	var bn, bo, aA, bp, aB, aC, aj, bq, P, br, j, C, bs, bt, bu, Q int32
	var bv, bw, bx, by, aD, R, bz, bA, bB, v, ak, al, w, bC, bD, bE int32
	var e, bF, bG, S, aE, bH, aF, bI, D, bJ, aG, bK, aH, bL, s, x int32
	var am, an, ao, bM, bN, T, U, V, W, X, bO, Y, Z, aa, ab, ac int32
	var bP, bQ, bR, k, l, n, o, p, q, bS, bT, bU, bV, bW, bX, y int32
	var bY, bZ, b0 int32
	z = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	b = l0
	E = l1
	ad = z
	A = z
	h = z
	i = z
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	g = z
k:
	a0 = m.G1
	ap = 0
	if base.B2i32(a0 == ap)|base.B2i32(g == ap) != 0 {
		goto l
	}
	d = E
m:
	a3 = m.G1
	if a3 != 0 {
		goto n
	}
	B = base.B2i32(b == 0)
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	F = B
	G = A
q:
	a5 = m.G1
	if F != 0 {
		goto r
	}
	aq = 1
s:
	if aq != 0 {
		goto t
	}
u:
	a8 = m.G1
	if a8 != 0 {
		goto v
	}
	H = base.B2i32(b == d)
w:
	a9 = m.G1
	if a9 == 0 {
		goto x
	}
	L = H
	ai = G
	r = h
	f = i
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	N = L
	O = ai
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	aC = N
	aj = O
E:
	bq = m.G1
	if bq != 0 {
		goto F
	}
	P = base.B2i32(f == 0)
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	j = P
	C = aj
I:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	Q = r
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	R = d
M:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	v = R
	ak = j
	al = C
	w = Q
Q:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	e = ak
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
	am = v
	an = al
	ao = w
U:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	T = am
	U = e
	V = an
	W = ao
	X = f
b:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	bR = m.G1
	if bR == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = aN
	E = aS
	ad = aO
	A = aP
	h = aQ
	i = aR
	goto i
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = c
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto k
l:
	m.StepsLeft = c - 1
	a1 = Fn5985(m, E, 7, 16781361, 3361)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = E
		l = ad
		n = A
		o = h
		p = i
		q = 0
		goto a
	}
	d = a1
	goto m
n:
	B = ad
	goto o
p:
	if B != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	if b&3 != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae & 2048
	if af != 0 {
		Y = d
		Z = ae
		aa = af
		ab = h
		ac = i
		goto c
	}
	F = base.B2i32(ae&16415 != 16389)
	G = af
	goto q
r:
	aq = a5
	goto s
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	goto u
ab:
	m.StepsLeft = c - 1
	Fn7454(m, b)
	a = m.M
	c = m.StepsLeft
	ar = 1
	a7 = m.G1
	if a7 == ar {
		k = d
		l = F
		n = G
		o = h
		p = i
		q = ar
		goto a
	}
	goto ac
v:
	H = F
	goto w
x:
	if H != 0 {
		T = d
		U = H
		V = G
		W = h
		X = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&12288 == 0 {
		goto ad
	}
	if u&4096 == 0 {
		K = u
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if I == 0 {
		J = u
		goto d
	}
	if I&3 != 0 {
		J = u
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if bc&8 != 0 {
		J = u
		goto d
	}
	as = I + 16
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bd - 1
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	J = be
d:
	K = J & -4097
f:
	at = 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-4169729 | at
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au&at != 0 {
		goto ae
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = bf
af:
	if K&31 == 26 {
		ah = 0
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aw = 66584576
	if av&aw != aw {
		goto ag
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+16))))
	ah = bh - 12
g:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(int32(uint32(ah)>>2) < ag)
	ai = ag
	r = ax
	f = ax & 8192
	goto y
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(b+20)))
	m.StepsLeft = c - 1
	Fn4506(m, ba)
	a = m.M
	c = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	K = bb
	goto f
ae:
	ag = int32(uint32(au)>>15) & 127
	goto af
ag:
	ah = int32(uint32(av)>>17) & 508
	goto g
z:
	if L != 0 {
		aC = L
		aj = ai
		goto E
	}
	if f != 0 {
		goto ah
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ay = bj
	az = bk
ai:
	N = az
	O = ay
	goto A
ah:
	ay = int32(uint32(r)>>15) & 127
	az = d + 12
	goto ai
B:
	m.StepsLeft = c - 1
	Fn2962(m, b, 0, O, N, b)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		k = d
		l = N
		n = O
		o = r
		p = f
		q = 2
		goto a
	}
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&8192 != 0 {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aB = bp
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = bo&-4161537 | aB<<15
	m.StepsLeft = c
	return b
aj:
	aB = int32(uint32(aA)>>15) & 127
	goto ak
F:
	P = aC
	goto G
H:
	if P != 0 {
		v = d
		ak = P
		al = aj
		w = r
		goto Q
	}
	j = int32(uint32(r)>>15) & 127
	C = b + 20
	goto I
J:
	m.StepsLeft = c - 1
	bt = Fn4430(m, j, 4)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = d
		l = j
		n = C
		o = r
		p = f
		q = 3
		goto a
	}
	Q = bt
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw & -4169729
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bx&32 != 0 {
		goto al
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aD = by
am:
	R = aD
	goto M
al:
	aD = d + 12
	goto am
N:
	m.StepsLeft = c - 1
	Fn2962(m, b, 0, j, R, b)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = R
		l = j
		n = C
		o = Q
		p = f
		q = 4
		goto a
	}
	goto O
P:
	m.StepsLeft = c
	return b
R:
	m.StepsLeft = c - 1
	bD = Fn2978(m, v)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = v
		l = ak
		n = al
		o = w
		p = f
		q = 5
		goto a
	}
	e = bD
	goto S
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bG & -4169729
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aE = 20
	bH = *(*int32)(unsafe.Add(a, uint32(v+aE)))
	*(*int32)(unsafe.Add(a, uint32(b+aE))) = bH
	aF = 12
	bI = *(*int32)(unsafe.Add(a, uint32(v+aF)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = bI
	D = e & 3
	if e == 0 {
		s = S
		x = w
		goto e
	}
	if D != 0 {
		s = S
		x = w
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bJ&8 != 0 {
		s = S
		x = w
		goto e
	}
	aG = e + 16
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bK + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	s = bL
	x = aH
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 4096
	if e == 0 {
		T = D
		U = e
		V = s
		W = x
		X = f
		goto b
	}
	if D != 0 {
		T = D
		U = e
		V = s
		W = x
		X = f
		goto b
	}
	am = D
	an = s
	ao = x
	goto U
V:
	m.StepsLeft = c - 1
	Fn4361(m, b, e)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		k = am
		l = e
		n = an
		o = ao
		p = f
		q = 6
		goto a
	}
	goto W
X:
	m.StepsLeft = c
	return b
Y:
	m.StepsLeft = c - 1
	Fn3997(m, b)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c8, c9, da, db, dc, e, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, c, al, bg, bh, bi, bj, bk, bl, bm, bn, z, do, dp, dq int32
	var dr, ds, dt, du, p, dv, bW, dw, dx, d, dy, bo, bX, dz, bp, bY int32
	var bq, q, am, an, br, dA, bs, bZ, dB, ao, dC, ap, aq, ar, r, as int32
	var dD, b0, b1, b2, s, b3, A, at, b4, b5, au, b6, k, b7, dE, dF int32
	var dG, b8, b9, dH, ca, cb, cc, cd, B, j, ce, av, cf, dI, C, cg int32
	var dJ, dK, ch, ci, cj, dL, ck, cl, dM, aw, ax, ay, az, dN, dO, cm int32
	var dP, aA, dQ, cn, bt, dR, bu, bv, aB, aC, aD, D, aE, E, F, dS int32
	var dT, aF, dU, aG, dV, G, co, dW, cp, cq, l, bw, aH, bx, aI, by int32
	var dX, bz, dY, dZ, d0, d1, d2, bA, d3, d4, d5, bB, cr, bC, d6, d7 int32
	var d8, d9, ea, eb, ec, bD, ed, ee, aJ, ef, cs, eg, eh, H, ei, ct int32
	var ej, ek, cu, bE, el, em, cv, en, eo, cw, cx, cy, ep, eq, er, es int32
	var et, eu, bF, ev, ew, ex, cz, ey, t, ez, cA, aK, I, n, cB, aL int32
	var J, cC, o, eA, cD, bG, K, eB, cE, eC, eD, cF, cG, cH, cI, cJ int32
	var L, aM, N, cK, aN, cL, eE, bH, eF, eG, cM, eH, aO, aP, aQ, aR int32
	var eI, aS, eJ, eK, eL, eM, eN, aT, eO, eP, eQ, eR, f, bI, O, cN int32
	var eS, eT, eU, eV, eW, eX, eY, aU, eZ, u, e0, e1, cO, cP, cQ, P int32
	var Q, e2, bJ, cR, e3, cS, e4, e5, e6, cT, e7, cU, aV, e8, e9, cV int32
	var fa, bK, fb, R, aW, aX, fc, fd, fe, bL, bM, bN, bO, ff, fg, fh int32
	var fi, fj, fk, aY, fl, fm, fn, cW, fo, aZ, fp, cX, bP, fq, a0, a1 int32
	var S, a2, a3, a4, fr, fs, a5, ft, a6, fu, fv, fw, fx, fy, T, fz int32
	var fA, fB, fC, fD, i, v, U, cY, V, fE, fF, fG, fH, fI, fJ, fK int32
	var W, fL, w, fM, fN, cZ, c0, bQ, x, y, fO, a7, bR, bS, fP, c1 int32
	var fQ, fR, c2, fS, c3, fT, c4, a8, fU, fV, c5, fW, X, fX, fY, fZ int32
	var f0, a9, ba, bb, f1, f2, f3, bc, bd, be, bf, f4, f5, f6, f7, f8 int32
	var f9, Y, ga, gb, gc, c6, gd, bT, ge, bU, gf, c7, bV, gg, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, gh, gi, gj, gk, gl, gm int32
	var g, gn, gp, gq int32
	_ = em
	h = 0
	c8 = m.G1
	if c8 == 2 {
		goto s
	}
	c = l0
	al = l1
	bg = h
	bh = h
	bi = h
	bj = h
	bk = h
	bl = h
	bm = h
	bn = h
	z = h
t:
	do = m.G1
	if do == 2 {
		goto u
	}
	p = h
v:
	dv = m.G1
	bW = 0
	if base.B2i32(dv == bW)|base.B2i32(p == bW) != 0 {
		goto w
	}
	d = bj
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	bq = al
	q = bg
	am = bh
	an = bi
	br = bk
z:
	dA = m.G1
	if dA == 0 {
		goto A
	}
	ap = bq
	aq = br
	ar = bl
	r = bm
	as = bn
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	b2 = ap
	s = an
	b3 = ar
	A = as
	at = z
D:
	b4 = b2
	b5 = q
	au = am
	b6 = aq
	k = b3
	b7 = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto F
	}
	cb = b4
	cc = b5
	cd = au
	B = b6
G:
	j = cb
	ce = cc
	av = cd
	cf = b7
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto I
	}
	aw = j
	ax = ce
	ay = av
	az = cf
J:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(p == 1) != 0 {
		goto K
	}
	aA = ax
L:
	dQ = m.G1
	if dQ == 0 {
		goto M
	}
	bt = aA
N:
	dR = m.G1
	if dR == 0 {
		bU = bt
		goto g
	}
	bu = aw
	bv = bt
	aB = ay
	aC = s
	aD = B
	D = k
	aE = az
	E = A
	F = at
h:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	l = c
	bw = bu
	aH = bv
	bx = aB
	aI = aC
	by = aD
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(p == 2) != 0 {
		goto Q
	}
	t = bw
R:
	ez = m.G1
	if ez == 0 {
		goto S
	}
	cA = t
	aK = D
	I = aE
T:
	n = cA
	cB = aH
	aL = bx
	J = aI
	cC = d
	o = by
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto V
	}
	bG = cB
	K = cC
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
	cH = n
	cI = bG
	cJ = aL
	L = J
	aM = o
Y:
	N = cH
	cK = cI
	aN = cJ
	cL = K
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto aa
	}
	aO = N
	aP = cK
	aQ = aN
	aR = cL
ab:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(p == 3) != 0 {
		goto ac
	}
	aZ = aP
ad:
	fp = m.G1
	if fp == 0 {
		goto ae
	}
	bP = aZ
af:
	fq = m.G1
	if fq == 0 {
		bU = bP
		goto g
	}
	a0 = aO
	a1 = bP
	S = aQ
	a2 = L
	a3 = aR
	a4 = aM
i:
	fr = m.G1
	if fr == 0 {
		goto ag
	}
	a5 = a1
ah:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(p == 4) != 0 {
		goto ai
	}
	bT = a5
aj:
	ge = m.G1
	if ge == 0 {
		goto ak
	}
	bU = bT
g:
	gf = m.G1
	if gf != 0 {
		goto al
	}
	c7 = 6
am:
	bV = c7
j:
	gg = m.G1
	if gg == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 44
	dc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dd
	al = dn
	bg = de
	bh = df
	bi = dg
	bj = dh
	bk = di
	bl = dj
	bm = dk
	bn = dl
	z = dm
	goto t
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ak
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aj
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 44
	m.StepsLeft = b
	return 0
u:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	p = du
	goto v
w:
	m.StepsLeft = b - 1
	dw = Fn5985(m, al, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		Z = c
		aa = al
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		af = bk
		ag = bl
		ah = bm
		ai = bn
		aj = z
		ak = 0
		goto a
	}
	d = dw
	goto x
y:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bo & 8192
	if bX != 0 {
		goto ao
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bp = dz
ap:
	bY = 0
	bq = bp
	q = bY
	am = bo
	an = bX
	br = base.B2i32(bp == bY)
	goto z
ao:
	bp = int32(uint32(bo)>>15) & 127
	goto ap
A:
	if br != 0 {
		bV = q
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = bs & 8192
	if bZ != 0 {
		goto aq
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ao = dB
ar:
	dC = base.B2i32(ao == 0)
	if ao == 0 {
		bV = q
		goto j
	}
	ap = base.B2i32(16 < bq)
	aq = bs
	ar = bZ
	r = ao
	as = dC
	goto B
aq:
	ao = int32(uint32(bs)>>15) & 127
	goto ar
C:
	if ap != 0 {
		bu = ap
		bv = q
		aB = am
		aC = an
		aD = aq
		D = ar
		aE = r
		E = as
		F = z
		goto h
	}
	b0 = base.B2i32(16 < r)
	if 16 < r {
		bu = b0
		bv = q
		aB = am
		aC = an
		aD = aq
		D = ar
		aE = r
		E = as
		F = z
		goto h
	}
	b1 = 12
	b2 = b0
	s = d + b1
	b3 = 0
	A = c + b1
	at = c + 20
	goto D
F:
	if au&8192 == 0 {
		goto as
	}
	if k < int32(uint32(au)>>15)&127 {
		b8 = A
		goto k
	}
	m.StepsLeft = b
	return 0
k:
	b9 = k << 2
	dH = *(*int32)(unsafe.Add(a, uint32(b8+b9)))
	ca = 0
	cb = ca
	cc = b9
	cd = ca
	B = dH
	goto G
at:
	dG = *(*int32)(unsafe.Add(a, uint32(at)))
	b8 = dG
	goto k
as:
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if k < dF {
		goto at
	}
	m.StepsLeft = b
	return 0
I:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 == 0 {
		goto au
	}
	ch = base.B2i32(uint32(j) < uint32(int32(uint32(C)>>15)&127))
	if uint32(j) < uint32(int32(uint32(C)>>15)&127) {
		ck = s
		cl = ch
		goto l
	}
	ci = s
	cj = ch
av:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = j
	b5 = ci
	au = dL
	b6 = B
	k = k + 1
	b7 = cj
	goto E
l:
	dM = *(*int32)(unsafe.Add(a, uint32(ck+av)))
	aw = j + 1
	ax = dM
	ay = av + 4
	az = cl
	goto J
au:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	dJ = base.B2i32(cg <= j)
	if cg <= j {
		ci = dJ
		cj = C
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ck = dK
	cl = C
	goto l
K:
	m.StepsLeft = b - 1
	dO = Fn3033(m, B, ax)
	a = m.M
	b = m.StepsLeft
	cm = 1
	dP = m.G1
	if dP == cm {
		Z = c
		aa = aw
		ab = ax
		ac = ay
		ad = s
		ae = d
		af = B
		ag = k
		ah = az
		ai = A
		aj = at
		ak = cm
		goto a
	}
	aA = dO
	goto L
M:
	cn = base.B2i32(aA == 0)
	if aA == 0 {
		j = aw
		ce = cn
		av = ay
		cf = az
		goto H
	}
	bt = cn
	goto N
O:
	if aC != 0 {
		goto aw
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = dT
ax:
	if D != 0 {
		goto ay
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aG = dU
az:
	dV = base.B2i32(aG < aF)
	if aG < aF {
		goto aA
	}
	G = c
aB:
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if co&8192 != 0 {
		goto aC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G+12)))
	cp = dW
aD:
	if aG < aF {
		goto aE
	}
	cq = d
aF:
	l = cq
	bw = dV
	aH = cp
	bx = 0
	aI = G
	by = G + 12
	goto P
aw:
	aF = int32(uint32(aB)>>15) & 127
	goto ax
ay:
	aG = int32(uint32(aD)>>15) & 127
	goto az
aA:
	G = d
	goto aB
aC:
	cp = int32(uint32(co)>>15) & 127
	goto aD
aE:
	cq = c
	goto aF
Q:
	bz = 0
	dY = m.G1
	if dY == 2 {
		goto aG
	}
	bB = aH
	cr = bz
	bC = bz
aH:
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	bD = bz
aJ:
	ed = m.G1
	if ed == 0 {
		goto aK
	}
	aJ = cr
aL:
	ef = m.G1
	cs = 0
	if base.B2i32(ef == cs)|base.B2i32(bD == cs) != 0 {
		goto aM
	}
	H = aJ
aN:
	ei = m.G1
	if ei == 0 {
		goto aO
	}
	bE = bC
aP:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(bD == 1) != 0 {
		goto aQ
	}
aR:
	eo = m.G1
	if eo == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ey = m.G1
	if ey == 1 {
		Z = l
		aa = bw
		ab = aH
		ac = bx
		ad = aI
		ae = d
		af = by
		ag = D
		ah = aE
		ai = E
		aj = F
		ak = 2
		goto a
	}
	t = cz
	goto R
aG:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = d3
	cr = d5
	bC = d4
	goto aH
n:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cy
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cx
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	cz = 0
	goto m
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bD = ec
	goto aJ
aK:
	ee = *(*int32)(unsafe.Add(a, _consts[23]))
	aJ = ee
	goto aL
aM:
	m.StepsLeft = b - 1
	eg = Fn4367(m, aJ, 24, 18072396)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		cw = aJ
		cx = bC
		cy = 0
		goto n
	}
	H = eg
	goto aN
aO:
	ct = H + 20
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if ej&1 != 0 {
		goto aT
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ek
aU:
	bE = cu
	goto aP
aT:
	cu = ct
	goto aU
aQ:
	m.StepsLeft = b - 1
	em = Fn7382(m, bE, 18072468, bB)
	a = m.M
	b = m.StepsLeft
	cv = 1
	en = m.G1
	if en == cv {
		cw = H
		cx = bE
		cy = cv
		goto n
	}
	goto aR
aS:
	cz = H
	goto m
S:
	if t == 0 {
		goto o
	}
	if t&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 0
o:
	cA = 0
	aK = aI + 20
	I = t
	goto T
V:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = cD & 8192
	K = cD
	goto W
X:
	if bG == 0 {
		goto aV
	}
	if uint32(n) < uint32(int32(uint32(K)>>15)&127) {
		a0 = n
		a1 = o
		S = aL
		a2 = J
		a3 = K
		a4 = o
		goto i
	}
	cF = o
aW:
	cG = 0
	cH = cG
	cI = cF
	cJ = cG
	L = l + 12
	aM = l + 20
	goto Y
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	eC = base.B2i32(cE <= n)
	if cE <= n {
		cF = eC
		goto aW
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aK)))
	a0 = n
	a1 = eD
	S = aL
	a2 = J
	a3 = K
	a4 = o
	goto i
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if bH&8192 == 0 {
		goto aX
	}
	if uint32(N) < uint32(int32(uint32(bH)>>15)&127) {
		cM = L
		goto p
	}
	m.StepsLeft = b
	return 0
p:
	eH = *(*int32)(unsafe.Add(a, uint32(cM+aN)))
	aO = N + 1
	aP = eH
	aQ = aN + 4
	aR = bH
	goto ab
aY:
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	cM = eG
	goto p
aX:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if N < eF {
		goto aY
	}
	m.StepsLeft = b
	return 0
ac:
	aS = 0
	eJ = m.G1
	if eJ == 2 {
		goto aZ
	}
	f = I
	bI = aP
	O = aS
	cN = aS
a0:
	eS = m.G1
	if eS == 2 {
		goto a1
	}
	aU = aS
a2:
	eZ = m.G1
	if eZ != 0 {
		goto a3
	}
	u = base.B2i32(f == 0)
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	cQ = aS
	P = O
	Q = u
a6:
	e2 = m.G1
	if e2 == 0 {
		goto a7
	}
a8:
	e3 = m.G1
	cS = 0
	if base.B2i32(e3 == cS)|base.B2i32(aU == cS) != 0 {
		goto a9
	}
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
bc:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
	aV = f
be:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aU == 1) != 0 {
		goto bf
	}
	bK = aV
bg:
	fb = m.G1
	if fb == 0 {
		goto bh
	}
	R = bK
	aW = P
	aX = Q
d:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aU == 2) != 0 {
		goto bi
	}
bj:
	fe = m.G1
	if fe == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fo = m.G1
	if fo == 1 {
		Z = l
		aa = aO
		ab = aP
		ac = aQ
		ad = L
		ae = aR
		af = aM
		ag = aK
		ah = I
		ai = E
		aj = F
		ak = 3
		goto a
	}
	aZ = cW
	goto ad
aZ:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	eP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	f = eO
	bI = eP
	O = eR
	cN = eQ
	goto a0
e:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bO
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	cW = 0
	goto q
a1:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aU = eY
	goto a2
a3:
	u = cN
	goto a4
a5:
	if u != 0 {
		R = f
		aW = O
		aX = u
		goto d
	}
	if f&3 != 0 {
		R = f
		aW = O
		aX = u
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e1&31 != 12 {
		R = f
		aW = O
		aX = u
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cP = cO & -2
	cQ = cP
	P = cO
	Q = cP
	goto a6
a7:
	bJ = cQ
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 18072396 {
		goto bc
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bJ+52)))
	if cR != 0 {
		bJ = cR
		goto bl
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn3913(m, Q, 18072396)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bL = f
		bM = P
		bN = Q
		bO = 0
		goto e
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cT = f + 20
	if P&1 != 0 {
		goto bm
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = e7
bn:
	aV = cU
	goto be
bm:
	cU = cT
	goto bn
bf:
	m.StepsLeft = b - 1
	e9 = Fn7388(m, aV, bI)
	a = m.M
	b = m.StepsLeft
	cV = 1
	fa = m.G1
	if fa == cV {
		bL = aV
		bM = P
		bN = Q
		bO = cV
		goto e
	}
	bK = e9
	goto bg
bh:
	cW = base.B2i32(bK != 0)
	goto q
bi:
	m.StepsLeft = b - 1
	Fn3914(m, R, 16796180)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bL = R
		bM = aW
		bN = aX
		bO = 2
		goto e
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cX = base.B2i32(aZ == 0)
	if aZ == 0 {
		N = aO
		cK = cX
		aN = aQ
		cL = aR
		goto Z
	}
	bP = cX
	goto af
ag:
	fs = *(*int32)(unsafe.Add(a, uint32(a1+S)))
	a5 = fs
	goto ah
ai:
	a6 = 0
	fu = m.G1
	if fu == 2 {
		goto bo
	}
	i = I
	v = a5
	U = a6
	cY = a6
	V = a6
bp:
	fE = m.G1
	if fE == 2 {
		goto bq
	}
	W = a6
br:
	fL = m.G1
	if fL != 0 {
		goto bs
	}
	w = base.B2i32(i == 0)
bt:
	fM = m.G1
	if fM == 0 {
		goto bu
	}
	bQ = U
	x = w
	y = V
bv:
	fO = m.G1
	if fO == 0 {
		goto bw
	}
	bS = bQ
bx:
	fP = m.G1
	c1 = 0
	if base.B2i32(fP == c1)|base.B2i32(W == c1) != 0 {
		goto by
	}
bz:
	fR = m.G1
	if fR == 0 {
		goto bA
	}
	c2 = bS
bB:
	fS = m.G1
	if fS == 0 {
		goto bC
	}
	a8 = c2
bD:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(W == 1) != 0 {
		goto bE
	}
	X = a8
bF:
	fX = m.G1
	if fX == 0 {
		goto bG
	}
bH:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(W == 2) != 0 {
		goto bI
	}
b:
	f0 = m.G1
	if f0 == 0 {
		goto bJ
	}
	a9 = X
	ba = x
	bb = y
f:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(W == 3) != 0 {
		goto bK
	}
bL:
	f3 = m.G1
	if f3 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gd = m.G1
	if gd == 1 {
		Z = l
		aa = a0
		ab = a5
		ac = S
		ad = a2
		ae = a3
		af = a4
		ag = aK
		ah = I
		ai = E
		aj = F
		ak = 4
		goto a
	}
	bT = c6
	goto aj
bo:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 20
	fy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	fA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(T)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i = fz
	v = fD
	U = fA
	cY = fB
	V = fC
	goto bp
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bf
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = be
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	c6 = 0
	goto r
bq:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	W = fK
	goto br
bs:
	w = cY
	goto bt
bu:
	if w != 0 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	if i&3 != 0 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(i)))
	if fN&31 != 12 {
		a9 = U
		ba = w
		bb = V
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	c0 = cZ & -2
	bQ = c0
	x = c0
	y = cZ
	goto bv
bw:
	a7 = bQ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 18072396 {
		c2 = a7
		goto bB
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a7+52)))
	if bR != 0 {
		a7 = bR
		goto bN
	}
	bS = bR
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3913(m, x, 18072396)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bc = bS
		bd = x
		be = y
		bf = 0
		goto c
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c3 = i + 20
	if y&1 != 0 {
		goto bO
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = fT
bP:
	a8 = c4
	goto bD
bO:
	c4 = c3
	goto bP
bE:
	m.StepsLeft = b - 1
	fV = Fn7390(m, a8, v)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fW = m.G1
	if fW == c5 {
		bc = a8
		bd = x
		be = y
		bf = c5
		goto c
	}
	X = fV
	goto bF
bG:
	if X != 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	if v&3 != 0 {
		goto b
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4361(m, i, v)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		bc = X
		bd = x
		be = y
		bf = 2
		goto c
	}
	goto b
bJ:
	c6 = base.B2i32(X == 0)
	goto r
bK:
	m.StepsLeft = b - 1
	Fn3914(m, i, 16796180)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		bc = a9
		bd = ba
		be = bb
		bf = 3
		goto c
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	n = a0 + 1
	cB = bT
	aL = S + 4
	J = a2
	cC = a3
	o = a4
	goto U
al:
	c7 = bU
	goto am
an:
	m.StepsLeft = b
	return bV
}
func Fn3150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e5, e6, e7, e8, e9, e, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, G, v, ar int32
	var d, as, n, at, w, au, cM, cN, bf, cO, bg, Z, bh, aa, ab, ac int32
	var ad, ae, af, fw, fx, fy, fz, fA, fB, fC, x, fD, fE, av, cP, aw int32
	var bi, ax, ag, bj, o, fF, ay, ah, az, bk, cQ, aA, aB, aC, aD, aE int32
	var fG, cR, aF, aG, fH, cS, ai, fI, fJ, fK, fL, fM, y, fN, fO, fP int32
	var fQ, fR, fS, fT, bl, aj, bm, cT, cU, aH, aI, fU, fV, fW, fX, fY int32
	var fZ, f0, aJ, f1, f2, cV, aK, aL, f3, f4, aM, f5, cW, cX, f6, f7 int32
	var ak, f8, cY, aN, f9, cZ, ga, c0, gb, H, gc, c1, gd, c2, bn, bo int32
	var ge, gf, gg, bp, gh, bq, br, bs, bt, bu, gi, gj, gk, gl, gm, gn int32
	var z, gp, gq, gr, c3, gs, c4, c5, c6, gt, c7, j, p, aO, aP, aQ int32
	var aR, gu, aS, gv, c8, c9, r, A, B, C, da, l, db, dc, bv, dd int32
	var bw, bx, gw, de, by, df, dg, aT, c, k, bz, gx, dh, di, dj, dk int32
	var dl, al, h, D, I, am, gy, dm, gz, gA, bA, bB, E, aU, aV, aW int32
	var dn, bC, bD, bE, do, bF, dp, bG, bH, bI, dq, dr, ds, dt, s, bJ int32
	var du, dv, bK, bL, gB, dw, dx, bM, dy, bN, dz, bO, aX, aY, gC, bP int32
	var gD, dA, gE, dB, gF, dC, dD, aZ, dE, a0, a1, an, ao, ap, gG, dF int32
	var dG, a2, i, gH, gI, gJ, bQ, q, bR, t, F, a3, a4, a5, dH, bS int32
	var bT, bU, dI, bV, dJ, bW, bX, bY, dK, dL, aq, dM, dN, u, bZ, dO int32
	var dP, b0, b1, gK, dQ, dR, b2, dS, b3, dT, b4, a6, a7, gL, b5, gM int32
	var dU, gN, dV, gO, dW, dX, a8, dY, dZ, b6, b7, b8, b9, gP, a9, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, gQ, ef int32
	var eg, eh, gR, ca, gS, ei, ej, ek, gT, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, gU, el, gV, gW, gX, gY, gZ, em, g0 int32
	var g1, cp, en, g2, g3, g4, g5, g6, g7, g8, eo, g9, ha, ba, hb, cq int32
	var cr, hc, ep, hd, he, hf, hg, hh, hi, hj, hk, eq, hl, hm, hn, ho int32
	var hp, cs, bb, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, hq int32
	var hr, hs, ht, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, hu, eF, hv, hw, hx, hy, hz, eG, hA, hB, cF, eH, hC, hD, hE int32
	var hF, hG, hH, hI, eI, hJ, hK, bc, hL, cG, cH, hM, eJ, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, eK, hV, hW, hX, hY, hZ, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, h0, h1, h2, h3, h4, h5 int32
	var f, h6, h7, h8 int32
	var cI, eL, h9, ia, eM, ib, ic, eN, eO, cJ, eP, id, ie, eQ, bd, eR int64
	var ig, eS, eT, eU, cK, eV, ih, ii, eW, ij, ik, eX, eY, cL, eZ, il int64
	var im, e0, be, e1, in, e2, e3, e4 int64
	g = 0
	e5 = m.G1
	if e5 == 2 {
		goto p
	}
	G = l0
	v = l1
	ar = l2
	d = l3
	as = l4
	n = l5
	at = l6
	w = l7
	au = l8
	cM = g
	cN = g
	bf = g
	cO = g
	bg = g
	Z = g
	bh = g
	aa = g
	ab = g
	ac = g
	ad = g
	ae = g
	af = g
q:
	fw = m.G1
	if fw == 2 {
		goto r
	}
	x = g
s:
	fD = m.G1
	if fD == 0 {
		goto t
	}
	ax = cM
	ag = cN
	bj = bf
	o = cO
u:
	fF = m.G1
	if fF == 0 {
		goto v
	}
	aA = at
	aB = ax
	aC = bj
	aD = bg
	aE = bh
w:
	fG = m.G1
	if fG == 0 {
		goto x
	}
	aF = aA
	aG = w
y:
	fH = m.G1
	cS = 0
	if base.B2i32(fH == cS)|base.B2i32(x == cS) != 0 {
		goto z
	}
	c4 = aF
A:
	c5 = c4
	c6 = aG
B:
	gt = m.G1
	if gt != 0 {
		goto C
	}
	c7 = d
D:
	j = c5
	p = c7
	aO = aB
	aP = aC
	aQ = aD
	aR = aE
g:
	gu = m.G1
	if gu != 0 {
		goto E
	}
	aS = base.B2i32(n == 0)
F:
	gv = m.G1
	if gv == 0 {
		goto G
	}
	c9 = aS
	r = aa
	A = ac
	B = ad
	C = ae
H:
	da = aO
	l = c9
	db = aP
	dc = aQ
	bv = Z
	dd = aR
	bw = ab
	bx = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto J
	}
	aT = da
	c = db
	k = dc
	bz = dd
K:
	gx = m.G1
	if gx == 0 {
		goto L
	}
	al = aT
	h = bv
	D = bz
	I = bw
	am = bx
M:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(x == 1) != 0 {
		goto N
	}
O:
	gA = m.G1
	if gA == 0 {
		goto P
	}
	a0 = al
	a1 = h
	an = D
	ao = I
	ap = am
Q:
	gG = m.G1
	if gG == 0 {
		goto R
	}
	a2 = a0
	i = a1
S:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(x == 2) != 0 {
		goto T
	}
U:
	gJ = m.G1
	if gJ == 0 {
		goto V
	}
W:
	dZ = a2
	b6 = i
	b7 = an
	b8 = ao
	b9 = ap
X:
	gP = m.G1
	if gP == 0 {
		goto Y
	}
	d1 = dZ
	d2 = l
Z:
	d3 = d1
	d4 = d2
	d5 = c
	d6 = k
	d7 = b6
	d8 = b7
	d9 = r
	ea = b8
	eb = A
	ec = B
	ed = C
	ee = b9
aa:
	gQ = m.G1
	if gQ == 0 {
		goto ab
	}
	cb = j
	cc = p
	cd = d3
	ce = d4
	cf = d5
	cg = d6
	ch = d7
	ci = d8
	cj = d9
	ck = ea
	cl = eb
	cm = ec
	cn = ed
	co = ee
ac:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
ae:
	hp = m.G1
	if hp == 0 {
		goto af
	}
	cs = cb
	bb = cc
	ct = cd
	cu = ce
	cv = cf
	cw = cg
	cx = ch
	cy = ci
	cz = cj
	cA = ck
	cB = cl
	cC = cm
	cD = cn
	cE = co
ag:
	hq = m.G1
	if hq == 0 {
		goto ah
	}
ai:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(x == 4) != 0 {
		goto aj
	}
ak:
	ht = m.G1
	if ht == 0 {
		goto al
	}
	er = cs
	es = bb
	et = ct
	eu = cu
	ev = cv
	ew = cw
	ex = cx
	ey = cy
	ez = cz
	eA = cA
	eB = cB
	eC = cC
	eD = cD
	eE = cE
am:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(x == 5) != 0 {
		goto an
	}
ao:
	hZ = m.G1
	if hZ == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
p:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 88
	e9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = fa
	v = fv
	ar = fb
	d = fc
	as = fd
	n = fe
	at = ff
	w = fg
	au = fh
	cM = fi
	cN = fj
	bf = fk
	cO = fl
	bg = fm
	Z = fn
	bh = fo
	aa = fp
	ab = fq
	ac = fr
	ad = fs
	ae = ft
	af = fu
	goto q
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = Y
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = X
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 88
	m.StepsLeft = b
	return
r:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	x = fC
	goto s
t:
	fE = m.G0
	av = fE - 16
	m.G0 = av
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cP
	if d == cP {
		bi = bf
		goto h
	}
	aw = d << 2
	if aw == 0 {
		bi = aw
		goto h
	}
	base.MemoryFill(m, G, int32(0), aw)
	bi = aw
h:
	ax = base.B2i32(uint32(d) <= uint32(w))
	ag = av
	bj = bi
	o = av
	goto u
v:
	if ax != 0 {
		j = at
		p = w
		aO = ax
		aP = bj
		aQ = bg
		aR = bh
		goto g
	}
	ay = d<<1 + n
	ah = base.I32_rem_u_s(n, d)
	az = d - ah
	if uint32(ah) < uint32(az) {
		goto aq
	}
	bk = ah
ar:
	cQ = base.B2i32(uint32(ay+bk) <= uint32(v))
	if uint32(ay+bk) <= uint32(v) {
		j = at
		p = w
		aO = cQ
		aP = ah
		aQ = az
		aR = ay
		goto g
	}
	aA = base.B2i32(255 < uint32(d))
	aB = cQ
	aC = ah
	aD = az
	aE = ay
	goto w
aq:
	bk = az
	goto ar
x:
	if aA == 0 {
		goto as
	}
	if 1073741824 <= uint32(d) {
		cb = aA
		cc = w
		cd = aB
		ce = ag
		cf = aC
		cg = aD
		ch = Z
		ci = aE
		cj = aa
		ck = ab
		cl = ac
		cm = ad
		cn = ae
		co = af
		goto ac
	}
	aF = d << 2
	aG = o + 12
	goto y
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cR = ag - (d<<2+15)&-16
	m.G0 = cR
	c5 = cR
	c6 = w
	goto B
z:
	ai = 0
	fI = m.G1
	if fI == 2 {
		goto at
	}
	bl = aG
	aj = aF
	bm = 1
	cT = ai
	cU = ai
	aH = ai
	aI = ai
au:
	fU = m.G1
	if fU == 2 {
		goto av
	}
	aJ = ai
aw:
	f1 = m.G1
	if f1 == 0 {
		goto ax
	}
	aK = cT
	aL = cU
ay:
	f3 = m.G1
	if f3 == 0 {
		goto az
	}
	aM = bl
aA:
	f5 = m.G1
	cW = 0
	if base.B2i32(f5 == cW)|base.B2i32(aJ == cW) != 0 {
		goto aB
	}
aC:
	f7 = m.G1
	if f7 == 0 {
		goto aD
	}
	ak = aM
aE:
	f8 = m.G1
	if f8 == 0 {
		goto aF
	}
	aN = aK
aG:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aJ == 1) != 0 {
		goto aH
	}
	H = aN
aI:
	gc = m.G1
	if gc == 0 {
		goto aJ
	}
	bn = aH
	bo = aI
aK:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aJ == 2) != 0 {
		goto aL
	}
	bp = ak
aM:
	gh = m.G1
	if gh == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gs = m.G1
	if gs == 1 {
		J = aF
		K = aG
		L = aB
		N = ag
		O = aC
		P = aD
		Q = Z
		R = aE
		S = aa
		T = ab
		U = ac
		V = ad
		W = ae
		X = af
		Y = 0
		goto a
	}
	c4 = c3
	goto A
at:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 28
	fM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bl = fN
	aj = fT
	bm = fO
	cT = fP
	cU = fQ
	aH = fR
	aI = fS
	goto au
d:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bu
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bt
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 28
	c3 = 0
	goto i
av:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aJ = f0
	goto aw
ax:
	f2 = m.G0
	cV = f2 - 16
	m.G0 = cV
	aK = base.B2i32(0 <= aj)
	aL = cV
	goto ay
az:
	if aK != 0 {
		ak = bl
		goto aE
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = f4
	goto aA
aB:
	cX = 0
	m.StepsLeft = b - 1
	Fn3887(m, aM, 16963171, cX)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		bq = aM
		br = aK
		bs = aH
		bt = aI
		bu = cX
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cY = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cY
	aN = cY
	goto aG
aH:
	cZ = 0
	m.StepsLeft = b - 1
	ga = Fn4353(m, aN, cZ, 32794, 1610612736, cZ, 16)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gb = m.G1
	if gb == c0 {
		bq = ak
		br = aN
		bs = aH
		bt = aI
		bu = c0
		goto d
	}
	H = ga
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	c1 = H + 12
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(gd)
	c2 = H + 4
	*(*int64)(unsafe.Add(a, uint32(c2))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	bn = c1
	bo = c2
	goto aK
aL:
	m.StepsLeft = b - 1
	gf = Fn4485(m, aj)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		bq = ak
		br = H
		bs = bn
		bt = bo
		bu = 2
		goto d
	}
	bp = gf
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(bm)
	m.G0 = aL + 16
	c3 = bp
	goto i
C:
	c7 = c6
	goto D
E:
	aS = ag
	goto F
G:
	if aS != 0 {
		d3 = aO
		d4 = aS
		d5 = aP
		d6 = aQ
		d7 = Z
		d8 = aR
		d9 = aa
		ea = ab
		eb = ac
		ec = ad
		ed = ae
		ee = af
		goto aa
	}
	c8 = d << 2
	c9 = 0
	r = c8
	A = p - d
	B = c8 + j
	C = base.B2i32(uint32(d) < 1073741824)
	goto H
J:
	de = n - l
	if uint32(d) < uint32(de) {
		goto aO
	}
	by = de
aP:
	df = by + d
	dg = df << 1
	aT = base.B2i32(uint32(v-l) < uint32(dg))
	c = df
	k = by
	bz = dg
	goto K
aO:
	by = d
	goto aP
L:
	if aT != 0 {
		a0 = aT
		a1 = bv
		an = bz
		ao = bw
		ap = bx
		goto Q
	}
	dh = 2
	di = k << (uint(dh) % 32)
	dj = l << (uint(dh) % 32)
	dk = dj + G
	dl = r + dk
	al = as + dj
	h = dk
	D = di + dl
	I = di
	am = dl
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, D, c, ar, d, al, k, j, p)
	a = m.M
	b = m.StepsLeft
	dm = 1
	gz = m.G1
	if gz == dm {
		J = j
		K = p
		L = al
		N = l
		O = c
		P = k
		Q = h
		R = D
		S = r
		T = I
		U = A
		V = B
		W = C
		X = am
		Y = dm
		goto a
	}
	goto O
P:
	if k == 0 {
		goto j
	}
	if I == 0 {
		goto j
	}
	base.MemoryFill(m, am, int32(0), I)
j:
	bA = 0
	if uint32(c) <= uint32(c) {
		goto aQ
	}
	bB = D
	E = h
aR:
	cI = base.I64_extend_i32_u(bA)
	if c == 0 {
		bd = cI
		goto k
	}
	if c != 1 {
		goto aS
	}
	do = bA
	eP = cI
aT:
	bF = do << 2
	id = int64(*(*uint32)(unsafe.Add(a, uint32(bF+E))))
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(bB+bF))))
	eQ = id + (eP + ie)
	*(*uint32)(unsafe.Add(a, uint32(h+bF))) = uint32(eQ)
	bd = int64(uint64(eQ) >> 32)
k:
	if uint32(c) < uint32(c) {
		goto aU
	}
	eU = bd
aV:
	if uint32(c) < uint32(c) {
		goto aW
	}
b:
	dZ = al
	b6 = h
	b7 = D
	b8 = I
	b9 = am
	goto X
aQ:
	bB = h
	E = D
	goto aR
aS:
	aU = bB
	aV = h
	aW = E
	dn = bA
	eL = cI
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	ia = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	eM = h9 + (eL + ia)
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(eM)
	bC = 4
	ib = int64(*(*uint32)(unsafe.Add(a, uint32(aW+bC))))
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(aU+bC))))
	eN = 32
	eO = ib + (ic + int64(uint64(eM)>>(uint(eN)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aV+bC))) = uint32(eO)
	cJ = int64(uint64(eO) >> (uint(eN) % 64))
	bD = 8
	bE = dn + 2
	if c&-2 != bE {
		aU = aU + bD
		aV = aV + bD
		aW = aW + bD
		dn = bE
		eL = cJ
		goto aX
	}
	if c&1 == 0 {
		bd = cJ
		goto k
	}
	do = bE
	eP = cJ
	goto aT
e:
	if base.B2i32(h == E)&base.B2i32(c == c) != 0 {
		goto b
	}
	if uint32(s) < uint32(c) {
		goto aY
	}
	aZ = s
aZ:
	if uint32(c) <= uint32(aZ) {
		goto b
	}
	dE = (c - aZ) << 2
	if dE == 0 {
		goto b
	}
	base.MemoryFill(m, h+aZ<<2, int32(0), dE)
	goto b
aU:
	dp = c << 2
	bG = E + dp
	bH = h + dp
	bI = c
	eR = bd
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eR == 0 {
		s = bI
		goto e
	}
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(bG))))
	eS = ig + 1
	*(*uint32)(unsafe.Add(a, uint32(bH))) = uint32(eS)
	dq = 4
	eT = int64(uint64(eS) >> 32)
	dr = bI + 1
	if c != dr {
		bG = bG + dq
		bH = bH + dq
		bI = dr
		eR = eT
		goto a0
	}
	eU = eT
	goto aV
aW:
	if eU == 0 {
		s = c
		goto e
	}
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = ds
	dt = c + ds
	if dt != c {
		s = dt
		goto e
	}
	goto b
aY:
	bJ = (c - s) & 3
	if bJ != 0 {
		goto a1
	}
	bM = s
a2:
	if uint32(s-c) <= 4294967292 {
		goto a3
	}
a4:
	aZ = c
	goto aZ
a1:
	du = s << 2
	dv = bJ
	bK = E + du
	bL = h + du
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = gB
	dw = 4
	dx = dv - 1
	if dx != 0 {
		dv = dx
		bK = bK + dw
		bL = bL + dw
		goto a5
	}
	bM = bJ + s
	goto a2
a3:
	dy = bM << 2
	bN = h
	dz = c - bM
	bO = E
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = bN + dy
	aY = dy + bO
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gC
	bP = 4
	gD = *(*int32)(unsafe.Add(a, uint32(aY+bP)))
	*(*int32)(unsafe.Add(a, uint32(aX+bP))) = gD
	dA = 8
	gE = *(*int32)(unsafe.Add(a, uint32(aY+dA)))
	*(*int32)(unsafe.Add(a, uint32(aX+dA))) = gE
	dB = 12
	gF = *(*int32)(unsafe.Add(a, uint32(aY+dB)))
	*(*int32)(unsafe.Add(a, uint32(aX+dB))) = gF
	dC = 16
	dD = dz - bP
	if dD != 0 {
		bN = bN + dC
		dz = dD
		bO = bO + dC
		goto a6
	}
	goto a4
R:
	if uint32(p) < uint32(d) {
		cs = j
		bb = p
		ct = a0
		cu = l
		cv = c
		cw = k
		cx = a1
		cy = an
		cz = r
		cA = ao
		cB = A
		cC = B
		cD = C
		cE = ap
		goto ag
	}
	if C == 0 {
		er = j
		es = p
		et = a0
		eu = l
		ev = c
		ew = k
		ex = a1
		ey = an
		ez = r
		eA = ao
		eB = A
		eC = B
		eD = C
		eE = ap
		goto am
	}
	dF = l << 2
	dG = dF + G
	if d == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, j, dG, r)
l:
	a2 = as + dF
	i = dG
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, i, c, ar, d, a2, k, B, A)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		J = j
		K = p
		L = a2
		N = l
		O = c
		P = k
		Q = i
		R = an
		S = r
		T = ao
		U = A
		V = B
		W = C
		X = ap
		Y = 2
		goto a
	}
	goto U
V:
	bQ = 0
	if uint32(c) <= uint32(d) {
		goto a7
	}
	q = c
	bR = j
	t = d
	F = i
a8:
	cK = base.I64_extend_i32_u(bQ)
	if t == 0 {
		be = cK
		goto m
	}
	if t != 1 {
		goto a9
	}
	dI = bQ
	eZ = cK
ba:
	bV = dI << 2
	il = int64(*(*uint32)(unsafe.Add(a, uint32(bV+F))))
	im = int64(*(*uint32)(unsafe.Add(a, uint32(bR+bV))))
	e0 = il + (eZ + im)
	*(*uint32)(unsafe.Add(a, uint32(i+bV))) = uint32(e0)
	be = int64(uint64(e0) >> 32)
m:
	if uint32(t) < uint32(q) {
		goto bb
	}
	aq = t
	e4 = be
bc:
	if uint32(aq) < uint32(c) {
		goto bd
	}
c:
	goto W
a7:
	q = d
	bR = i
	t = c
	F = j
	goto a8
a9:
	a3 = bR
	a4 = i
	a5 = F
	dH = bQ
	eV = cK
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(a3))))
	eW = ih + (eV + ii)
	*(*uint32)(unsafe.Add(a, uint32(a4))) = uint32(eW)
	bS = 4
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(a5+bS))))
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(a3+bS))))
	eX = 32
	eY = ij + (ik + int64(uint64(eW)>>(uint(eX)%64)))
	*(*uint32)(unsafe.Add(a, uint32(a4+bS))) = uint32(eY)
	cL = int64(uint64(eY) >> (uint(eX) % 64))
	bT = 8
	bU = dH + 2
	if t&-2 != bU {
		a3 = a3 + bT
		a4 = a4 + bT
		a5 = a5 + bT
		dH = bU
		eV = cL
		goto be
	}
	if t&1 == 0 {
		be = cL
		goto m
	}
	dI = bU
	eZ = cL
	goto ba
f:
	if base.B2i32(i == F)&base.B2i32(c == q) != 0 {
		goto c
	}
	if uint32(u) < uint32(q) {
		goto bf
	}
	a8 = u
bg:
	if uint32(c) <= uint32(a8) {
		goto c
	}
	dY = (c - a8) << 2
	if dY == 0 {
		goto c
	}
	base.MemoryFill(m, i+a8<<2, int32(0), dY)
	goto c
bb:
	dJ = t << 2
	bW = F + dJ
	bX = i + dJ
	bY = t
	e1 = be
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		u = bY
		goto f
	}
	in = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	e2 = in + 1
	*(*uint32)(unsafe.Add(a, uint32(bX))) = uint32(e2)
	dK = 4
	e3 = int64(uint64(e2) >> 32)
	dL = bY + 1
	if q != dL {
		bW = bW + dK
		bX = bX + dK
		bY = dL
		e1 = e3
		goto bh
	}
	aq = q
	e4 = e3
	goto bc
bd:
	if e4 == 0 {
		u = aq
		goto f
	}
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(i+aq<<2))) = dM
	dN = aq + dM
	if dN != c {
		u = dN
		goto f
	}
	goto c
bf:
	bZ = (q - u) & 3
	if bZ != 0 {
		goto bi
	}
	b2 = u
bj:
	if uint32(u-q) <= 4294967292 {
		goto bk
	}
bl:
	a8 = q
	goto bg
bi:
	dO = u << 2
	dP = bZ
	b0 = F + dO
	b1 = i + dO
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = gK
	dQ = 4
	dR = dP - 1
	if dR != 0 {
		dP = dR
		b0 = b0 + dQ
		b1 = b1 + dQ
		goto bm
	}
	b2 = bZ + u
	goto bj
bk:
	dS = b2 << 2
	b3 = i
	dT = q - b2
	b4 = F
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = b3 + dS
	a7 = dS + b4
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = gL
	b5 = 4
	gM = *(*int32)(unsafe.Add(a, uint32(a7+b5)))
	*(*int32)(unsafe.Add(a, uint32(a6+b5))) = gM
	dU = 8
	gN = *(*int32)(unsafe.Add(a, uint32(a7+dU)))
	*(*int32)(unsafe.Add(a, uint32(a6+dU))) = gN
	dV = 12
	gO = *(*int32)(unsafe.Add(a, uint32(a7+dV)))
	*(*int32)(unsafe.Add(a, uint32(a6+dV))) = gO
	dW = 16
	dX = dT - b5
	if dX != 0 {
		b3 = b3 + dW
		dT = dX
		b4 = b4 + dW
		goto bn
	}
	goto bl
Y:
	a9 = l + k
	d0 = base.B2i32(uint32(a9) < uint32(n))
	if uint32(a9) < uint32(n) {
		da = d0
		l = a9
		db = c
		dc = k
		bv = b6
		dd = b7
		bw = b8
		bx = b9
		goto I
	}
	d1 = d0
	d2 = a9
	goto Z
ab:
	ef = d + n
	if ef == v {
		goto n
	}
	eg = (v - ef) << 2
	if eg == 0 {
		goto n
	}
	eh = 2
	base.MemoryFill(m, d<<(uint(eh)%32)+G+n<<(uint(eh)%32), int32(0), eg)
n:
	gR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gR != 0 {
		goto bo
	}
bp:
	m.G0 = o + 16
	m.StepsLeft = b
	return
bo:
	ca = o + 12
	gS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gS == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ca)))
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(ca))) = ej
	if ei == ej {
		goto o
	}
	ek = ei + 4
	gT = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(ek))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, gT)
	a = m.M
	b = m.StepsLeft
o:
	goto bp
ad:
	el = 0
	gV = m.G1
	if gV == 2 {
		goto bq
	}
	cp = d
	en = el
br:
	g2 = m.G1
	if g2 == 2 {
		goto bs
	}
	eo = el
bt:
	g9 = m.G1
	if g9 == 0 {
		goto bu
	}
	cq = cp
	cr = en
bv:
	hc = m.G1
	ep = 0
	if base.B2i32(hc == ep)|base.B2i32(eo == ep) != 0 {
		goto bw
	}
bx:
	he = m.G1
	if he == 0 {
		goto by
	}
bz:
	ho = m.G1
	if ho == 1 {
		J = cb
		K = cc
		L = cd
		N = ce
		O = cf
		P = cg
		Q = ch
		R = ci
		S = cj
		T = ck
		U = cl
		V = cm
		W = cn
		X = co
		Y = 3
		goto a
	}
	goto ae
bq:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(em)))
	g1 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	cp = g0
	en = g1
	goto br
bA:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cq
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = cr
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	goto bz
bs:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	eo = g8
	goto bt
bu:
	ha = m.G0
	ba = ha - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = cp
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 4
	hb = *(*int32)(unsafe.Add(a, _consts[10]))
	cq = hb
	cr = ba
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3887(m, cq, 16956367, cr)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bA
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3907(m, 16889410, o)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		J = cs
		K = bb
		L = ct
		N = cu
		O = cv
		P = cw
		Q = cx
		R = cy
		S = cz
		T = cA
		U = cB
		V = cC
		W = cD
		X = cE
		Y = 4
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eF = 0
	hv = m.G1
	if hv == 2 {
		goto bB
	}
	cF = 4
	eH = eF
bC:
	hC = m.G1
	if hC == 2 {
		goto bD
	}
	eI = eF
bE:
	hJ = m.G1
	if hJ == 0 {
		goto bF
	}
	cG = cF
	cH = eH
bG:
	hM = m.G1
	eJ = 0
	if base.B2i32(hM == eJ)|base.B2i32(eI == eJ) != 0 {
		goto bH
	}
bI:
	hO = m.G1
	if hO == 0 {
		goto bJ
	}
bK:
	hY = m.G1
	if hY == 1 {
		J = er
		K = es
		L = et
		N = eu
		O = ev
		P = ew
		Q = ex
		R = ey
		S = ez
		T = eA
		U = eB
		V = eC
		W = eD
		X = eE
		Y = 5
		goto a
	}
	goto ao
bB:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(eG)))
	hB = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	cF = hA
	eH = hB
	goto bC
bL:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cG
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = cH
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 8
	goto bK
bD:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	eI = hI
	goto bE
bF:
	hK = m.G0
	bc = hK - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = cF
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = d
	hL = *(*int32)(unsafe.Add(a, _consts[10]))
	cG = hL
	cH = bc
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3887(m, cG, 16956367, cH)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto bL
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c5, c6, c7, c8, c9, g, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, bv, X, x, y, K, bw, aH, bx, L, by, dk, dl, dm, dn, do int32
	var dp, dq, e, dr, ds, aI, dt, Y, bz, du, aJ, C, aK, d, s, Z int32
	var dv, bA, bB, dw, dx, dy, dz, dA, bC, dB, dC, aa, bD, dD, dE, dF int32
	var dG, dH, dI, dJ, bE, dK, dL, aL, dM, bF, dN, dO, bG, dP, dQ, dR int32
	var dS, dT, dU, dV, bH, dW, dX, dY, bI, dZ, c, d0, ab, d1, d2, d3 int32
	var aM, d4, d5, d6, d7, d8, ac, d9, ea, eb, ec, z, ad, bJ, aN, ed int32
	var ee, ef, eg, eh, ei, ej, aO, ek, el, ae, em, bK, en, eo, t, ep int32
	var aP, eq, er, bL, es, et, bM, eu, bN, bO, bP, ev, ew, ex, ey, ez int32
	var eA, af, eB, eC, eD, aQ, bQ, eE, bR, N, eF, eG, eH, bS, bT, bU int32
	var bV, f, O, A, h, bW, bX, eI, bY, ag, u, eJ, bZ, eK, eL, b0 int32
	var eM, eN, b1, b2, ah, D, eO, b3, b4, eP, aR, P, E, v, eQ, b5 int32
	var eR, F, eS, eT, eU, eV, eW, ai, eX, eY, eZ, e0, aS, b6, b7, b8 int32
	var e1, e2, e3, e4, e5, e6, e7, aT, e8, e9, b9, aj, aU, fa, ca, cb int32
	var cc, G, H, cd, aV, ak, ce, fb, cf, fc, aW, cg, al, Q, aX, aY int32
	var R, S, aZ, a0, fd, ch, ci, fe, ff, am, cj, fg, a1, fh, an, a2 int32
	var fi, fj, ck, fk, cl, cm, cn, fl, fm, fn, fo, fp, fq, ao, fr, fs int32
	var ft, co, fu, a3, fv, cp, fw, ap, fx, fy, a4, fz, aq, ar, fA, fB int32
	var fC, a5, fD, a6, as, fE, w, fF, fG, fH, fI, fJ, T, fK, fL, fM int32
	var fN, fO, a7, a8, cq, cr, cs, fP, fQ, fR, fS, fT, fU, fV, a9, fW int32
	var fX, ct, ba, bb, fY, cu, cv, cw, cx, I, bc, bd, be, cy, fZ, cz int32
	var f0, bf, cA, at, bg, bh, U, bi, f1, cB, cC, f2, f3, au, f4, av int32
	var f5, cD, f6, cE, f7, cF, cG, f8, f9, ga, gb, gc, gd, V, ge, gf int32
	var gg, cH, gh, bj, gi, bk, bl, bm, gj, gk, gl, cI, aw, ax, ay, gm int32
	var bn, az, bo, cJ, gn, cK, cL, cM, aA, aB, aC, bp, gp, gq, gr, bq int32
	var gs, br, cN, cO, cP, gt, cQ, W, J, aD, bs, gu, gv, gw, cR, aE int32
	var aF, gx, gy, gz, cS, gA, cT, cU, gB, gC, cV, bt, cW, gD, cX, cY int32
	var aG, bu, gE, gF, gG, cZ, c0, c1, c2, c3, c4, gH, i, j, k, l int32
	var n, o, p, q, gI, gJ, gK, gL, gM, gN, r, gO, gP, gQ int32
	B = 0
	c5 = m.G1
	if c5 == 2 {
		goto n
	}
	bv = l0
	X = l1
	x = l2
	y = l3
	K = l4
	bw = B
	aH = B
	bx = B
	L = B
	by = B
o:
	dk = m.G1
	if dk == 2 {
		goto p
	}
	e = B
q:
	dr = m.G1
	if dr == 0 {
		goto r
	}
	C = bv
	aK = X
	d = bw
	s = bx
	Z = by
s:
	dv = m.G1
	bA = 0
	if base.B2i32(dv == bA)|base.B2i32(e == bA) != 0 {
		goto t
	}
	c = aH
u:
	d0 = m.G1
	if d0 != 0 {
		goto v
	}
	ab = 2
w:
	d1 = m.G1
	if d1 == 0 {
		goto x
	}
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	bR = ab
A:
	N = bR
g:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	eH = m.G1
	if eH == 0 {
		goto D
	}
	bT = C
	bU = N
	bV = x
	f = L
E:
	O = bT
	A = bU
	h = bV
	bW = y
	bX = K
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = m.G1
	if eI == 0 {
		goto G
	}
	ag = bW
	u = bX
H:
	eJ = m.G1
	if eJ == 0 {
		goto I
	}
	ah = O
	D = ag
J:
	eO = m.G1
	if eO == 0 {
		goto K
	}
	P = ah
	E = A
	v = h
L:
	eQ = m.G1
	if P != 0 {
		goto M
	}
	b5 = 1
N:
	if b5 != 0 {
		goto O
	}
	cp = P
P:
	fw = m.G1
	if fw != 0 {
		goto Q
	}
	ap = base.B2i32(E != 1)
R:
	fx = m.G1
	if fx == 0 {
		goto S
	}
	aq = ap
	ar = E
T:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	a5 = aq
V:
	fD = m.G1
	if fD == 0 {
		aw = a5
		ax = ar
		ay = v
		goto d
	}
	a6 = a5
	as = ar
W:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	bj = a6
Y:
	gi = m.G1
	if gi == 0 {
		aw = bj
		ax = as
		ay = v
		goto d
	}
	bk = bj
	bl = as
	bm = v
Z:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	cI = bk
ab:
	aw = cI
	ax = bl
	ay = bm
d:
	gm = m.G1
	if gm == 0 {
		goto ac
	}
	bn = aw
	az = ax
	bo = ay
	cJ = D
ad:
	gn = m.G1
	if gn == 0 {
		goto ae
	}
	cM = cJ
af:
	aA = bn
	aB = az
	aC = bo
	bp = cM
ag:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	bq = bp
ai:
	gs = m.G1
	if gs == 0 {
		c0 = aA
		c1 = aB
		c2 = aC
		c3 = bq
		c4 = u
		goto aj
	}
	br = aA
	cN = aB
	cO = aC
	cP = bq
ak:
	gt = m.G1
	if gt != 0 {
		goto al
	}
	cQ = br
am:
	W = br
	J = cN
	aD = cO
	bs = cQ
an:
	gu = m.G1
	if gu == 0 {
		goto ao
	}
	aE = bs
	aF = u
ap:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	cS = aE
ar:
	gA = m.G1
	if gA == 0 {
		goto as
	}
	aG = cS
	bu = aF
at:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	cZ = aG
av:
	c0 = W
	c1 = J
	c2 = aD
	c3 = cZ
	c4 = bu
aj:
	gH = m.G1
	if gH == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 40
	c9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	db = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	de = *(*int32)(unsafe.Add(a, uint32(g)+20))
	df = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	di = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = da
	X = dj
	x = db
	y = dc
	K = dd
	bw = de
	aH = dg
	bx = df
	L = dh
	by = di
	goto o
a:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = q
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = Z
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 40
	m.StepsLeft = b
	return 0
p:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	e = dq
	goto q
r:
	ds = m.G0
	aI = ds - 32
	m.G0 = aI
	dt = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = Y
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bz&8192 != 0 {
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	aJ = du
ay:
	C = aJ + 1
	aK = aJ
	d = aI
	s = Y
	Z = dt
	goto s
ax:
	aJ = int32(uint32(bz)>>15) & 127
	goto ay
t:
	bB = 0
	dw = m.G1
	if dw == 2 {
		goto az
	}
	aa = C
	bD = bB
aA:
	dD = m.G1
	if dD == 2 {
		goto aB
	}
	bE = bB
aC:
	dK = m.G1
	if dK == 0 {
		goto aD
	}
	aL = bD
aE:
	dM = m.G1
	bF = 0
	if base.B2i32(dM == bF)|base.B2i32(bE == bF) != 0 {
		goto aF
	}
	bG = aa
aG:
	dP = m.G1
	if dP == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		i = C
		j = aK
		k = x
		l = y
		n = K
		o = aH
		p = L
		q = 0
		goto a
	}
	c = bI
	goto u
az:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bC)))
	dC = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aa = dB
	bD = dC
	goto aA
aI:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aa
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aL
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bI = 0
	goto h
aB:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bE = dJ
	goto aC
aD:
	dL = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = dL
	goto aE
aF:
	m.StepsLeft = b - 1
	dN = Fn2958(m, aL, aa)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aI
	}
	bG = dN
	goto aG
aH:
	bI = bG
	goto h
v:
	ab = aK
	goto w
x:
	switch x {
	case 0:
		N = ab
		goto g
	case 1:
		goto aJ
	default:
	}
	goto y
aJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	N = d2
	goto g
z:
	aM = 0
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	z = x
	ad = y
	bJ = aM
	aN = aM
aL:
	ed = m.G1
	if ed == 2 {
		goto aM
	}
	aO = aM
aN:
	ek = m.G1
	if ek == 0 {
		goto aO
	}
	ae = bJ
aP:
	em = m.G1
	bK = 0
	if base.B2i32(em == bK)|base.B2i32(aO == bK) != 0 {
		goto aQ
	}
	t = ae
aR:
	ep = m.G1
	if ep != 0 {
		goto aS
	}
	aP = base.B2i32(z <= 0)
aT:
	eq = m.G1
	if eq == 0 {
		goto aU
	}
aV:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aO == 1) != 0 {
		goto aW
	}
aX:
	et = m.G1
	if et == 0 {
		goto aY
	}
e:
	eu = m.G1
	if eu == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = 1
	eE = m.G1
	if eE == bQ {
		i = C
		j = ab
		k = x
		l = y
		n = K
		o = c
		p = L
		q = bQ
		goto a
	}
	bR = aQ
	goto A
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	z = d9
	ad = ec
	bJ = ea
	aN = eb
	goto aL
i:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bP
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bO
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	aQ = 0
	goto f
aM:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aO = ej
	goto aN
aO:
	el = *(*int32)(unsafe.Add(a, _consts[24]))
	ae = el
	goto aP
aQ:
	m.StepsLeft = b - 1
	en = Fn2958(m, ae, z)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bN = ae
		bO = aN
		bP = 0
		goto i
	}
	t = en
	goto aR
aS:
	aP = aN
	goto aT
aU:
	if aP != 0 {
		goto e
	}
	if ad == 0 {
		goto e
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2962(m, t, 0, z, ad, t)
	a = m.M
	b = m.StepsLeft
	bL = 1
	es = m.G1
	if es == bL {
		bN = t
		bO = aP
		bP = bL
		goto i
	}
	goto aX
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if bM&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bM&-4161537 | z<<15
	aQ = t
	goto f
aZ:
	aQ = t
	goto f
B:
	m.StepsLeft = b - 1
	Fn2970(m, c, 0, N)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = C
		j = N
		k = x
		l = y
		n = K
		o = c
		p = L
		q = 2
		goto a
	}
	goto C
D:
	bS = 0
	bT = s + 12
	bU = bS
	bV = bS
	f = s + 20
	goto E
G:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = bY
	u = bY & 8192
	goto H
I:
	if u == 0 {
		goto a0
	}
	b1 = base.B2i32(uint32(h) < uint32(int32(uint32(ag)>>15)&127))
	if uint32(h) < uint32(int32(uint32(ag)>>15)&127) {
		bn = O
		az = A
		bo = h
		cJ = b1
		goto ad
	}
	b2 = b1
a1:
	ah = base.B2i32(Z != 2)
	D = b2
	goto J
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eK = base.B2i32(bZ <= h)
	if bZ <= h {
		b2 = eK
		goto a1
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(eL+A)))
	eM = base.B2i32(b0 == 2)
	if b0 == 2 {
		aA = O
		aB = A
		aC = h
		bp = eM
		goto ag
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	W = O
	J = A
	aD = h
	bs = eN
	goto an
K:
	if ah != 0 {
		bk = ah
		bl = A
		bm = h
		goto Z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = b3 & 8192
	if b4 != 0 {
		goto a2
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = eP
a3:
	P = base.B2i32(aR < 2)
	E = aR
	v = b4
	goto L
a2:
	aR = int32(uint32(b3)>>15) & 127
	goto a3
M:
	b5 = eQ
	goto N
O:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 3) != 0 {
		goto a4
	}
	a3 = P
a5:
	fv = m.G1
	if fv == 0 {
		aw = a3
		ax = E
		ay = v
		goto d
	}
	cp = a3
	goto P
a4:
	F = 0
	eS = m.G1
	if eS == 2 {
		goto a6
	}
	aS = c
	b6 = F
	b7 = F
	b8 = F
a7:
	e1 = m.G1
	if e1 == 2 {
		goto a8
	}
	aT = F
a9:
	e8 = m.G1
	if e8 == 0 {
		goto ba
	}
	G = aS
	H = b6
	cd = F
	aV = b7
	ak = b8
	ce = F
bb:
	fb = m.G1
	if fb == 0 {
		goto bc
	}
	aZ = G
	a0 = H
bd:
	fd = m.G1
	ch = 0
	if base.B2i32(fd == ch)|base.B2i32(aT == ch) != 0 {
		goto be
	}
bf:
	ff = m.G1
	if ff == 0 {
		goto bg
	}
	am = aZ
	cj = a0
bh:
	fg = m.G1
	if fg != 0 {
		goto bi
	}
	a1 = ak + 12
bj:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
	ck = am
bl:
	fk = m.G1
	if fk == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fu = m.G1
	if fu == 1 {
		i = P
		j = E
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 3
		goto a
	}
	a3 = co
	goto a5
a6:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aS = eX
	b6 = eY
	b7 = e0
	b8 = eZ
	goto a7
k:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cn
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = cl
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aV
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	co = 0
	goto j
a8:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aT = e7
	goto a9
ba:
	e9 = m.G0
	b9 = 16
	aj = e9 - b9
	m.G0 = aj
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aS
	fa = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(fa+b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = cb & 2147418113
	G = ca
	H = cc
	cd = base.B2i32(cc == 858980353)
	aV = aU
	ak = aj
	ce = cb
	goto bb
bc:
	if cd != 0 {
		R = G
		S = H
		goto b
	}
	if H == 1145307137 {
		R = G
		S = H
		goto b
	}
	if ce&2 == 0 {
		goto bn
	}
	al = G
	Q = H
bo:
	if Q == 858980353 {
		R = al
		S = Q
		goto b
	}
	aX = base.B2i32(Q == 1145307137)
	if Q == 1145307137 {
		R = al
		S = aX
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(al-4)))
	if aY != 0 {
		am = aY
		cj = aX
		goto bh
	}
	R = aY
	S = aX
b:
	aZ = R
	a0 = S
	goto bd
bn:
	cf = G
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	aW = fc & -4
	cg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cg&2 == 0 {
		cf = aW
		goto bp
	}
	al = aW
	Q = cg & 2147418113
	goto bo
be:
	ci = 0
	m.StepsLeft = b - 1
	Fn8505(m, 16844658, 2, ci)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cl = aZ
		cm = a0
		cn = ci
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	a1 = cj
	goto bj
bk:
	an = 1
	a2 = 0
	m.StepsLeft = b - 1
	fi = Fn8667(m, aV, am, an, a1, a2, a2, a2, an)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == an {
		cl = am
		cm = a1
		cn = an
		goto k
	}
	ck = fi
	goto bl
bm:
	m.G0 = ak + 16
	co = ck
	goto j
Q:
	ap = cp
	goto R
S:
	if ap != 0 {
		a6 = ap
		as = E
		goto W
	}
	if v != 0 {
		goto bq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a4 = fy
br:
	fz = *(*int32)(unsafe.Add(a, uint32(a4)))
	aq = fz
	ar = a4
	goto T
bq:
	a4 = c + 12
	goto br
U:
	m.StepsLeft = b - 1
	fB = Fn8668(m, aq)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		i = aq
		j = ar
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 4
		goto a
	}
	a5 = fB
	goto V
X:
	w = 0
	fF = m.G1
	if fF == 2 {
		goto bs
	}
	a7 = w
	a8 = w
	cq = w
	cr = w
	cs = w
bt:
	fP = m.G1
	if fP == 2 {
		goto bu
	}
	a9 = w
bv:
	fW = m.G1
	if fW == 0 {
		goto bw
	}
	cx = w
	I = cq
	bc = cr
	bd = w
	be = cs
	cy = w
bx:
	fZ = m.G1
	if fZ == 0 {
		goto by
	}
	bi = I
bz:
	f1 = m.G1
	cB = 0
	if base.B2i32(f1 == cB)|base.B2i32(a9 == cB) != 0 {
		goto bA
	}
bB:
	f3 = m.G1
	if f3 == 0 {
		goto bC
	}
	au = bi
bD:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(a9 == 1) != 0 {
		goto bE
	}
	cE = au
bF:
	f7 = m.G1
	if f7 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gh = m.G1
	if gh == 1 {
		i = a6
		j = as
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 5
		goto a
	}
	bj = cH
	goto Y
bs:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	fL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(T)+16))
	a7 = fK
	a8 = fL
	cq = fM
	cr = fO
	cs = fN
	goto bt
m:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cG
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bc
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 20
	cH = 0
	goto l
bu:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	a9 = fV
	goto bv
bw:
	fX = m.G0
	ct = 16
	ba = fX - ct
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	fY = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(fY+ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = cv & 2147418113
	cx = base.B2i32(cw == 858980353)
	I = cu
	bc = bb
	bd = cw
	be = ba
	cy = cv
	goto bx
by:
	if cx != 0 {
		U = I
		goto c
	}
	if bd == 1145307137 {
		U = I
		goto c
	}
	if cy&2 == 0 {
		goto bH
	}
	at = I
	bg = bd
bI:
	if bg == 858980353 {
		U = at
		goto c
	}
	if bg == 1145307137 {
		U = at
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(at-4)))
	if bh != 0 {
		au = bh
		goto bD
	}
	U = bh
c:
	bi = U
	goto bz
bH:
	cz = I
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cz-4)))
	bf = f0 & -4
	cA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cA&2 == 0 {
		cz = bf
		goto bJ
	}
	at = bf
	bg = cA & 2147418113
	goto bI
bA:
	cC = 0
	m.StepsLeft = b - 1
	Fn8505(m, 16844658, 2, cC)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		cF = bi
		cG = cC
		goto m
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	av = 0
	m.StepsLeft = b - 1
	f5 = Fn8667(m, bc, au, a7, a8, av, av, av, av)
	a = m.M
	b = m.StepsLeft
	cD = 1
	f6 = m.G1
	if f6 == cD {
		cF = au
		cG = cD
		goto m
	}
	cE = f5
	goto bF
bG:
	m.G0 = be + 16
	cH = cE
	goto l
aa:
	m.StepsLeft = b - 1
	gk = Fn2972(m, Z, c)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		i = bk
		j = bl
		k = bm
		l = D
		n = u
		o = c
		p = f
		q = 6
		goto a
	}
	cI = gk
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 20
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(az+s+12)))
	cL = base.B2i32(cK != 2)
	if cK != 2 {
		br = bn
		cN = az
		cO = bo
		cP = cL
		goto ak
	}
	cM = cL
	goto af
ah:
	m.StepsLeft = b - 1
	gq = Fn2972(m, c, 2)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		i = aA
		j = aB
		k = aC
		l = bp
		n = u
		o = c
		p = f
		q = 7
		goto a
	}
	bq = gq
	goto ai
al:
	cQ = cP
	goto am
ao:
	gv = *(*int32)(unsafe.Add(a, uint32(J+bs)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gv
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	gw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	cR = d + 12
	aE = cR
	aF = cR
	goto ap
aq:
	m.StepsLeft = b - 1
	gy = Fn4040(m, 1965, aE, 1966, aF, d)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		i = W
		j = J
		k = aD
		l = aE
		n = aF
		o = c
		p = f
		q = 8
		goto a
	}
	cS = gy
	goto ar
as:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = base.B2i32(cT != 10)
	if cU == 0 {
		goto bK
	}
	cX = cT
	cY = cU
bL:
	aG = cX
	bu = cY
	goto at
bK:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gB&32 != 0 {
		goto bM
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)))
	cV = gC
bN:
	bt = 2
	*(*int32)(unsafe.Add(a, uint32(cV+J))) = bt
	cW = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cW
	gD = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bt
	cX = bt
	cY = gD
	goto bL
bM:
	cV = W
	goto bN
au:
	m.StepsLeft = b - 1
	gF = Fn2972(m, c, aG)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		i = W
		j = J
		k = aD
		l = aG
		n = bu
		o = c
		p = f
		q = 9
		goto a
	}
	cZ = gF
	goto av
aw:
	O = c0
	A = c1 + 4
	h = c2 + 1
	bW = c3
	bX = c4
	goto F
}
func Fn3999(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cR, cS, cT, cU, cV, x, cW, cX, cY, cZ, c0, l, y, be, bf int32
	var p, c1, c2, c3, c4, c5, c6, c7, d, c8, c9, bg, da, bh, bi, bj int32
	var bk, db, au, dc, z, e, dd, de, P, df, bl, r, dg, dh, di, dj int32
	var dk, Q, dl, dm, dn, do, s, bm, bn, bo, dp, dq, dr, ds, dt, du int32
	var dv, bp, dw, dx, av, R, dy, dz, bq, br, bs, bt, S, aw, ax, bu int32
	var dA, T, dB, dC, bv, A, U, dD, bw, dE, bx, dF, dG, ay, dH, by int32
	var dI, dJ, dK, bz, az, dL, dM, dN, dO, dP, dQ, dR, V, dS, dT, dU int32
	var bA, dV, B, dW, dX, t, bB, dY, W, dZ, d0, d1, d2, d3, aA, d4 int32
	var d5, d6, X, aB, bC, d7, d8, d9, ea, eb, ec, ed, bD, ee, ef, aC int32
	var eg, bE, bF, eh, ei, bG, ej, ek, el, em, en, eo, ep, aD, eq, er int32
	var es, bH, bI, et, aE, eu, Y, ev, bJ, ew, ex, ey, ez, eA, bK, eB int32
	var eC, C, bL, eD, eE, eF, eG, eH, eI, eJ, bM, eK, eL, aF, eM, bN int32
	var eN, eO, bO, eP, eQ, eR, eS, eT, eU, eV, bP, eW, eX, eY, bQ, eZ int32
	var u, e0, bR, Z, D, e1, aa, e2, bS, e3, e4, e5, e6, e7, ab, e8 int32
	var e9, fa, fb, aG, aH, E, bT, fc, fd, fe, ff, fg, fh, fi, bU, fj int32
	var fk, aI, aJ, fl, bV, fm, fn, bW, fo, fp, fq, fr, fs, ft, fu, ac int32
	var fv, fw, fx, bX, fy, bY, aK, fz, fA, fB, bZ, aL, c, k, fC, fD int32
	var fE, b0, fF, fG, b1, b2, fH, b3, ad, aM, fI, fJ, fK, fL, fM, fN int32
	var b4, fO, fP, ae, aN, fQ, fR, fS, fT, fU, fV, fW, fX, b5, fY, fZ int32
	var b6, f0, f1, f2, f3, f4, f5, f6, b7, f7, f8, f9, b8, ga, n, gb int32
	var af, gc, b9, gd, ge, ca, aO, cb, gf, F, gg, cc, gh, gi, cd, aP int32
	var ce, gj, ag, G, H, gk, gl, gm, gn, cf, aQ, gp, ah, gq, aR, gr int32
	var gs, gt, gu, gv, cg, gw, gx, ai, ch, gy, gz, gA, gB, gC, gD, gE int32
	var ci, gF, cj, q, ck, gG, gH, gI, cl, gJ, gK, aS, gL, cm, gM, gN int32
	var gO, gP, gQ, gR, gS, cn, gT, gU, gV, co, gW, I, gX, cp, cq, aj int32
	var J, gY, gZ, g0, aT, g1, K, aU, g2, cr, g3, g4, aV, g5, aW, g6 int32
	var g7, g8, g9, ha, aX, hb, hc, hd, aY, o, cs, he, hf, hg, hh, hi int32
	var hj, hk, aZ, hl, hm, a0, ct, ak, hn, ho, hp, cu, hq, hr, a1, hs int32
	var al, ht, hu, cv, hv, cw, hw, cx, cy, hx, hy, hz, hA, hB, hC, a2 int32
	var hD, hE, hF, cz, hG, cA, hH, cB, am, L, hI, an, hJ, cC, hK, hL int32
	var hM, hN, hO, ao, hP, hQ, hR, hS, a3, a4, N, cD, hT, hU, hV, hW int32
	var hX, hY, hZ, cE, h0, h1, a5, a6, h2, cF, h3, h4, cG, h5, h6, h7 int32
	var h8, h9, ia, ib, ap, ic, id, ie, cH, ig, cI, a7, ih, ii, ij, cJ int32
	var cK, cL, ik, il, aq, v, im, cM, in, io, ar, ip, iq, as, ir, a8 int32
	var at, is, it, a9, ba, bb, bc, iu, cN, cO, cP, cQ, iv, iw, bd, ix int32
	var iy, iz, f, g, h, i, j, iA, iB, iC, iD, iE, iF, O, iG, iH int32
	var iI int32
	w = 0
	cR = m.G1
	if cR == 2 {
		goto t
	}
	l = l0
	y = w
	be = w
	bf = w
	p = w
u:
	c1 = m.G1
	if c1 == 2 {
		goto v
	}
	d = w
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	z = be
	e = bf
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	P = z
A:
	df = m.G1
	bl = 0
	if base.B2i32(df == bl)|base.B2i32(d == bl) != 0 {
		goto B
	}
	B = P
C:
	dW = m.G1
	dX = m.G1
	if dX != 0 {
		goto D
	}
	t = base.B2i32(B != 2)
E:
	if t != 0 {
		goto F
	}
	bB = 1
G:
	if bB != 0 {
		goto H
	}
	Y = B
I:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	u = Y
K:
	e0 = m.G1
	if e0 == 0 {
		goto L
	}
	Z = t
	D = p
M:
	e1 = m.G1
	if e1 == 0 {
		goto N
	}
	aa = Z
O:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	bY = aa
Q:
	aK = bY
R:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	bZ = aK
T:
	aL = bZ
	c = u
	k = D
U:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	b0 = aL
W:
	fF = m.G1
	if fF == 0 {
		goto X
	}
	ad = l
	aM = b0
Y:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	n = ad
aa:
	gb = m.G1
	if gb != 0 {
		goto ab
	}
	af = base.B2i32(n == 2)
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
	G = n
	H = af
ae:
	gk = m.G1
	if gk|H == 0 {
		aQ = G >> 1
		goto af
	}
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 7) != 0 {
		goto ag
	}
	cf = G
ah:
	aQ = cf
af:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	ah = aQ
aj:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	I = ah
al:
	gX = m.G1
	if gX == 0 {
		goto am
	}
	cq = H
an:
	aj = I
	J = cq
b:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
	aT = aj
ap:
	g1 = m.G1
	if g1 == 0 {
		cK = aT
		cL = J
		goto aq
	}
	K = aT
	aU = J
ar:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	aV = aU
at:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
	cA = K
av:
	hH = m.G1
	if hH == 0 {
		goto aw
	}
	am = cA
	L = aV
ax:
	hI = m.G1
	if hI == 0 {
		goto ay
	}
	an = am
az:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	cI = an
aB:
	a7 = cI
aC:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	cJ = a7
aE:
	cK = cJ
	cL = L
aq:
	ik = m.G1
	if ik == 0 {
		goto aF
	}
	aq = cK
	v = cL
aG:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 14) != 0 {
		goto aH
	}
	ar = aq
aI:
	ip = m.G1
	if ip == 0 {
		goto aJ
	}
	at = ar
aK:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 15) != 0 {
		goto aL
	}
aM:
	a9 = at
	ba = v
	bb = c
	bc = k
c:
	iu = m.G1
	if iu == 0 {
		goto aN
	}
	cN = a9
	cO = ba
	cP = bb
	cQ = bc
aO:
	iv = m.G1
	if iv == 0 {
		goto aP
	}
	bd = cN
aQ:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(d == 16) != 0 {
		goto aR
	}
aS:
	iz = m.G1
	if iz == 0 {
		goto aT
	}
	m.StepsLeft = b
	return
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = cW
	y = c0
	be = cX
	bf = cY
	p = cZ
	goto u
a:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = j
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = i
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 20
	m.StepsLeft = b
	return
v:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	d = c7
	goto w
x:
	c9 = m.G0
	bg = c9 - 48
	m.G0 = bg
	da = m.G0
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	if bh != 0 {
		au = bh
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(da-16)+12)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		au = bj
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	au = db
d:
	dc = *(*int32)(unsafe.Add(a, uint32(au+312)))
	z = base.B2i32(dc == 2)
	e = bg
	goto y
z:
	if z != 0 {
		a9 = l
		ba = y
		bb = z
		bc = p
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if de&2 != 0 {
		a9 = l
		ba = y
		bb = z
		bc = p
		goto c
	}
	P = e + 40
	goto A
B:
	r = 0
	dg = m.G1
	if dg == 2 {
		goto aU
	}
	s = P
	bm = r
	bn = r
	bo = r
aV:
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	bp = r
aX:
	dw = m.G1
	if dw == 0 {
		goto aY
	}
	bt = r
	S = bm
	aw = bn
	ax = bo
	bu = r
aZ:
	dA = m.G1
	if dA == 0 {
		goto a0
	}
	A = S
	U = ax
a1:
	dD = m.G1
	if A != 0 {
		goto a2
	}
	bw = 1
a3:
	if bw != 0 {
		goto a4
	}
	by = A
a5:
	dI = m.G1
	if dI == 0 {
		goto a6
	}
	bz = by
a7:
	az = bz
e:
	dL = m.G1
	if dL == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		f = l
		g = y
		h = P
		i = p
		j = 0
		goto a
	}
	B = bA
	goto C
aU:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = dl
	bm = dn
	bn = do
	bo = dm
	goto aV
a9:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	bA = 0
	goto f
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bp = dv
	goto aX
aY:
	dx = m.G0
	av = dx - 16
	m.G0 = av
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	dz = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bq = 2
	br = dy + dz<<(uint(bq)%32)
	bs = *(*int32)(unsafe.Add(a, uint32(R+8)))
	bt = br
	S = bq
	aw = av
	ax = bs
	bu = base.B2i32(uint32(br) <= uint32(bs))
	goto aZ
a0:
	if bu == 0 {
		goto ba
	}
bb:
	if s == 0 {
		az = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	az = S
	goto e
bc:
	A = base.B2i32(s == 0)
	U = T
	goto a1
ba:
	T = ax
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T+16)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC&128 == 0 {
		goto bc
	}
	bv = T + 28
	if uint32(bv) < uint32(bt) {
		T = bv
		goto bd
	}
	goto bb
a2:
	bw = dD
	goto a3
a4:
	dE = m.G1
	bx = 0
	if base.B2i32(dE == bx)|base.B2i32(bp == bx) != 0 {
		goto be
	}
	ay = A
bf:
	dH = m.G1
	if dH == 0 {
		goto bg
	}
bh:
	by = ay
	goto a5
be:
	m.StepsLeft = b - 1
	dF = Fn8935(m, U)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto a9
	}
	ay = dF
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	goto bh
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	dK = Fn5558(m, dJ)
	a = m.M
	b = m.StepsLeft
	bz = dK
	goto a7
a8:
	m.G0 = aw + 16
	bA = az
	goto f
D:
	t = y
	goto E
F:
	bB = dW
	goto G
H:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 1) != 0 {
		goto bi
	}
	aE = B
bj:
	eu = m.G1
	if eu == 0 {
		aL = t
		c = aE
		k = p
		goto U
	}
	Y = aE
	goto I
bi:
	W = 0
	dZ = m.G1
	if dZ == 2 {
		goto bk
	}
	X = W
	aB = W
	bC = W
bl:
	d7 = m.G1
	if d7 == 2 {
		goto bm
	}
	bD = W
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	aC = bC
bp:
	eg = m.G1
	bE = 0
	if base.B2i32(eg == bE)|base.B2i32(bD == bE) != 0 {
		goto bq
	}
	bG = X
br:
	ej = m.G1
	if ej == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bI = 1
	et = m.G1
	if et == bI {
		f = l
		g = t
		h = B
		i = p
		j = bI
		goto a
	}
	aE = bH
	goto bj
bk:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	X = d4
	aB = d5
	bC = d6
	goto bl
bt:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bF
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bH = 0
	goto g
bm:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bD = ed
	goto bn
bo:
	ef = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = ef
	goto bp
bq:
	bF = 0
	m.StepsLeft = b - 1
	eh = Fn7442(m, aC, X, aB, bF)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bt
	}
	bG = eh
	goto br
bs:
	bH = bG
	goto g
J:
	bJ = 0
	ew = m.G1
	if ew == 2 {
		goto bu
	}
	C = Y
	bL = bJ
bv:
	eD = m.G1
	if eD == 2 {
		goto bw
	}
	bM = bJ
bx:
	eK = m.G1
	if eK == 0 {
		goto by
	}
	aF = bL
bz:
	eM = m.G1
	bN = 0
	if base.B2i32(eM == bN)|base.B2i32(bM == bN) != 0 {
		goto bA
	}
	bO = C
bB:
	eP = m.G1
	if eP == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		f = l
		g = t
		h = Y
		i = p
		j = 2
		goto a
	}
	u = bQ
	goto K
bu:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bK)))
	eC = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	C = eB
	bL = eC
	goto bv
bD:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = C
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aF
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	bQ = 0
	goto h
bw:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bM = eJ
	goto bx
by:
	m.StepsLeft = b - 1
	eL = Fn5948(m, C)
	a = m.M
	b = m.StepsLeft
	aF = eL
	goto bz
bA:
	m.StepsLeft = b - 1
	eN = Fn7447(m, aF, C)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bD
	}
	bO = eN
	goto bB
bC:
	bQ = bO
	goto h
L:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Z = bR
	D = base.B2i32(bR == 0)
	goto M
N:
	if D != 0 {
		aK = Z
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	aa = e + 32
	goto O
P:
	bS = 0
	e3 = m.G1
	if e3 == 2 {
		goto bE
	}
	aG = u
	aH = 16902869
	E = aa
	bT = bS
bF:
	fc = m.G1
	if fc == 2 {
		goto bG
	}
	bU = bS
bH:
	fj = m.G1
	if fj == 0 {
		goto bI
	}
	aJ = bT
bJ:
	fl = m.G1
	bV = 0
	if base.B2i32(fl == bV)|base.B2i32(bU == bV) != 0 {
		goto bK
	}
	bW = E
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fy = m.G1
	if fy == 1 {
		f = l
		g = aa
		h = u
		i = D
		j = 3
		goto a
	}
	bY = bX
	goto Q
bE:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aG = e8
	aH = e9
	E = fa
	bT = fb
	goto bF
bN:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = 0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aJ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	bX = 0
	goto i
bG:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bU = fi
	goto bH
bI:
	fk = m.G0
	aI = fk - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = E
	aJ = aI
	goto bJ
bK:
	m.StepsLeft = b - 1
	fm = Fn7330(m, aG, aH, E)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bN
	}
	bW = fm
	goto bL
bM:
	m.G0 = aJ + 16
	bX = bW
	goto i
S:
	m.StepsLeft = b - 1
	fA = Fn7455(m, u, 16990249, 2)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		f = l
		g = aK
		h = u
		i = D
		j = 4
		goto a
	}
	bZ = fA
	goto T
V:
	m.StepsLeft = b - 1
	fD = Fn7455(m, c, 16872436, 52)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = l
		g = aL
		h = c
		i = k
		j = 5
		goto a
	}
	b0 = fD
	goto W
X:
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = 12288
	b2 = base.B2i32(fG&b1 != b1)
	if b2 == 0 {
		goto bO
	}
	b3 = l
bP:
	ad = b3
	aM = b2
	goto Y
bO:
	fH = *(*int32)(unsafe.Add(a, uint32(l+20)))
	b3 = fH
	goto bP
Z:
	fJ = m.G1
	if fJ == 2 {
		goto bQ
	}
	ae = ad
	aN = 174
bR:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bS
	}
	b5 = 0
bT:
	if base.B2i32(fQ == 0)|base.B2i32(b5 == 0) != 0 {
		goto bU
	}
	b6 = ae
bV:
	f0 = m.G1
	if f0 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ga = m.G1
	if ga == 1 {
		f = ad
		g = aM
		h = c
		i = k
		j = 6
		goto a
	}
	n = b8
	goto aa
bQ:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 8
	fN = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(b4)))
	fP = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ae = fO
	aN = fP
	goto bR
bX:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ae
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aN
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 8
	b8 = 0
	goto j
bS:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	b5 = fX
	goto bT
bU:
	m.StepsLeft = b - 1
	fY = Fn8376(m, ae, aN, 2)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bX
	}
	b6 = fY
	goto bV
bW:
	b8 = b6
	goto j
ab:
	af = aM
	goto ac
ad:
	if af != 0 {
		aj = n
		J = af
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b9&8192 != 0 {
		goto bY
	}
	gd = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ge = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ca = gd
	aO = ge
bZ:
	cb = 2
	if aO == 0 {
		F = cb
		goto k
	}
	if aO <= 0 {
		F = cb
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ca+0)))
	F = gf
k:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	gg = base.B2i32(F == 2)
	if F == 2 {
		aj = n
		J = gg
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if cc&8192 != 0 {
		goto b0
	}
	gh = *(*int32)(unsafe.Add(a, uint32(n+20)))
	gi = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cd = gh
	aP = gi
b1:
	ce = 2
	if aP == 0 {
		ag = ce
		goto l
	}
	if aP <= 1 {
		ag = ce
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	ag = gj
l:
	G = ag
	H = base.B2i32(ag&1 == 0)
	goto ae
bY:
	ca = n + 12
	aO = int32(uint32(b9)>>15) & 127
	goto bZ
b0:
	cd = n + 12
	aP = int32(uint32(cc)>>15) & 127
	goto b1
ag:
	m.StepsLeft = b - 1
	gm = Fn5792(m, G)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = G
		g = H
		h = c
		i = k
		j = 7
		goto a
	}
	cf = gm
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aQ
	ah = e + 44
	goto aj
ak:
	aR = 0
	gr = m.G1
	if gr == 2 {
		goto b2
	}
	ai = ah
	ch = aR
b3:
	gy = m.G1
	if gy == 2 {
		goto b4
	}
	ci = aR
b5:
	gF = m.G1
	if gF == 0 {
		goto b6
	}
	q = ch
	ck = aR
b7:
	gG = m.G1
	if gG == 0 {
		goto b8
	}
b9:
	gI = m.G1
	cl = 0
	if base.B2i32(gI == cl)|base.B2i32(ci == cl) != 0 {
		goto ca
	}
	aS = q
cb:
	gL = m.G1
	if gL == 0 {
		goto cc
	}
cd:
	cm = aS
ce:
	gM = m.G1
	if gM == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gW = m.G1
	if gW == 1 {
		f = ah
		g = H
		h = c
		i = k
		j = 8
		goto a
	}
	I = co
	goto al
b2:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cg)))
	gx = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ai = gw
	ch = gx
	goto b3
cg:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ai
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = q
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 8
	co = 0
	goto m
b4:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ci = gE
	goto b5
b6:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = cj
	ck = base.B2i32(cj == 0)
	goto b7
b8:
	if ck != 0 {
		goto n
	}
	if q&3 != 0 {
		goto n
	}
	gH = *(*int32)(unsafe.Add(a, uint32(q)))
	if gH&31 == 5 {
		cm = q
		goto ce
	}
n:
	goto b9
ca:
	m.StepsLeft = b - 1
	gJ = Fn5985(m, q, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto cg
	}
	aS = gJ
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS
	goto cd
cf:
	co = cm
	goto m
am:
	cp = base.B2i32(I != 2)
	if I != 2 {
		K = I
		aU = cp
		goto ar
	}
	cq = cp
	goto an
ao:
	m.StepsLeft = b - 1
	gZ = Fn7455(m, c, 17007608, 63)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		f = aj
		g = J
		h = c
		i = k
		j = 9
		goto a
	}
	aT = gZ
	goto ap
as:
	cr = 1
	m.StepsLeft = b - 1
	g3 = Fn7455(m, c, 17010059, cr)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == cr {
		f = K
		g = aU
		h = c
		i = k
		j = 10
		goto a
	}
	aV = g3
	goto at
au:
	aW = 0
	g6 = m.G1
	if g6 == 2 {
		goto ch
	}
	aY = c
	o = K
	cs = aW
ci:
	he = m.G1
	if he == 2 {
		goto cj
	}
	aZ = aW
ck:
	hl = m.G1
	if hl == 0 {
		goto cl
	}
	ct = aW
	ak = cs
cm:
	hn = m.G1
	if hn == 0 {
		goto cn
	}
co:
	hp = m.G1
	cu = 0
	if base.B2i32(hp == cu)|base.B2i32(aZ == cu) != 0 {
		goto cp
	}
	a1 = o
cq:
	hs = m.G1
	if hs == 0 {
		goto cr
	}
cs:
	al = a1
ct:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aZ == 1) != 0 {
		goto cu
	}
	cw = al
cv:
	hw = m.G1
	if hw == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hG = m.G1
	if hG == 1 {
		f = K
		g = aV
		h = c
		i = k
		j = 11
		goto a
	}
	cA = cz
	goto av
ch:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(aX)))
	hc = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = hb
	o = hc
	cs = hd
	goto ci
p:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cy
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ak
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 12
	cz = 0
	goto o
cj:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	aZ = hk
	goto ck
cl:
	hm = m.G0
	a0 = hm - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = o
	ct = base.B2i32(o == 0)
	ak = a0
	goto cm
cn:
	if ct != 0 {
		goto q
	}
	if o&3 != 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	if ho&31 == 5 {
		al = o
		goto ct
	}
q:
	goto co
cp:
	m.StepsLeft = b - 1
	hq = Fn5985(m, o, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		cx = o
		cy = 0
		goto p
	}
	a1 = hq
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a1
	goto cs
cu:
	m.StepsLeft = b - 1
	hu = Fn7523(m, aY, al)
	a = m.M
	b = m.StepsLeft
	cv = 1
	hv = m.G1
	if hv == cv {
		cx = al
		cy = cv
		goto p
	}
	cw = hu
	goto cv
cw:
	m.G0 = ak + 16
	cz = cw
	goto o
aw:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	am = cB
	L = base.B2i32(cB == 0)
	goto ax
ay:
	if L != 0 {
		a7 = am
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	an = e + 16
	goto az
aA:
	cC = 0
	hK = m.G1
	if hK == 2 {
		goto cx
	}
	a3 = c
	a4 = 16902869
	N = an
	cD = cC
cy:
	hT = m.G1
	if hT == 2 {
		goto cz
	}
	cE = cC
cA:
	h0 = m.G1
	if h0 == 0 {
		goto cB
	}
	a6 = cD
cC:
	h2 = m.G1
	cF = 0
	if base.B2i32(h2 == cF)|base.B2i32(cE == cF) != 0 {
		goto cD
	}
	cG = N
cE:
	h5 = m.G1
	if h5 == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ig = m.G1
	if ig == 1 {
		f = an
		g = L
		h = c
		i = k
		j = 12
		goto a
	}
	cI = cH
	goto aB
cx:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(ao)))
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	a3 = hP
	a4 = hQ
	N = hR
	cD = hS
	goto cy
cG:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a6
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 16
	cH = 0
	goto r
cz:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cE = hZ
	goto cA
cB:
	h1 = m.G0
	a5 = h1 - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = N
	a6 = a5
	goto cC
cD:
	m.StepsLeft = b - 1
	h3 = Fn7330(m, a3, a4, N)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto cG
	}
	cG = h3
	goto cE
cF:
	m.G0 = a6 + 16
	cH = cG
	goto r
aD:
	m.StepsLeft = b - 1
	ii = Fn7455(m, c, 16999676, 36)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		f = a7
		g = L
		h = c
		i = k
		j = 13
		goto a
	}
	cJ = ii
	goto aE
aF:
	il = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = il
	v = e + 44
	goto aG
aH:
	cM = 1
	m.StepsLeft = b - 1
	in = Fn7354(m, aq, cM, v)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == cM {
		f = aq
		g = v
		h = c
		i = k
		j = 14
		goto a
	}
	ar = in
	goto aI
aJ:
	iq = base.B2i32(ar == 0)
	if ar == 0 {
		cN = iq
		cO = v
		cP = c
		cQ = k
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if as == 0 {
		a8 = 2
		goto s
	}
	if as&1 != 0 {
		a8 = as<<8 | 14
		goto s
	}
	m.StepsLeft = b - 1
	ir = Fn7835(m, as)
	a = m.M
	b = m.StepsLeft
	a8 = ir
s:
	at = a8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3896(m, c, at)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		f = at
		g = v
		h = c
		i = k
		j = 15
		goto a
	}
	goto aM
aN:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	iw = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = iw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3887(m, bd, 16904449, e)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = bd
		g = cO
		h = cP
		i = cQ
		j = 16
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c9, da, db, dc, dd, g, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, c, e, af, ba, bW, bb, bc, bd, bX, be, bf, dp, dq, dr int32
	var ds, dt, du, dv, h, dw, dx, bY, ag, d, dy, bZ, b0, b1, f, j int32
	var ah, ai, E, C, dz, F, aj, b2, y, ak, bg, dA, bh, bi, b3, b4 int32
	var bj, J, dB, b5, bk, dC, dD, dE, dF, dG, b6, dH, dI, b7, b8, dJ int32
	var dK, dL, dM, dN, dO, dP, b9, dQ, dR, ca, dS, al, am, dT, dU, cb int32
	var an, dV, cc, dW, dX, cd, bl, dY, dZ, d0, d1, d2, d3, d4, ce, d5 int32
	var d6, d7, cf, d8, z, d9, ea, cg, eb, ch, K, ao, ec, ap, ed, ee int32
	var aq, S, T, ef, eg, ci, eh, ar, ei, cj, ej, ck, cl, L, as, at int32
	var au, cm, ek, cn, G, H, k, l, av, el, em, aw, en, eo, ax, ep int32
	var ay, eq, er, es, et, eu, az, ev, ew, ex, ey, aA, co, cp, cq, ez int32
	var eA, eB, eC, eD, eE, eF, bm, eG, eH, bn, aB, aC, bo, eI, cr, eJ int32
	var eK, aD, eL, eM, cs, ct, eN, eO, cu, eP, cv, cw, eQ, cx, cy, eR int32
	var eS, eT, eU, eV, eW, aE, eX, eY, eZ, cz, e0, aF, e1, e2, aG, e3 int32
	var e4, e5, e6, e7, U, e8, e9, fa, fb, fc, V, N, cA, cB, bp, fd int32
	var fe, ff, fg, fh, fi, fj, aH, fk, fl, cC, fm, fn, bq, D, fo, aI int32
	var fp, cD, fq, fr, aJ, fs, ft, aK, fu, fv, cE, fw, br, fx, fy, fz int32
	var bs, bt, bu, fA, cF, fB, fC, fD, bv, bw, bx, by, bz, fE, fF, fG int32
	var fH, fI, fJ, W, fK, fL, fM, fN, aL, fO, cG, bA, bB, bC, fP, fQ int32
	var fR, bD, fS, O, I, cH, cI, aM, bE, X, fT, bF, fU, A, aN, fV int32
	var bG, bH, cJ, cK, bI, P, fW, bJ, fX, fY, fZ, f0, f1, cL, f2, f3 int32
	var cM, cN, f4, f5, f6, f7, f8, f9, ga, cO, gb, gc, cP, gd, aO, aP int32
	var ge, gf, cQ, aQ, gg, cR, gh, gi, cS, bK, gj, gk, gl, gm, gn, gp int32
	var gq, cT, gr, gs, gt, cU, gu, B, gv, gw, cV, gx, cW, Q, aR, gy int32
	var aS, gz, gA, aT, Y, Z, gB, gC, gD, aU, gE, cX, gF, cY, cZ, R int32
	var aV, aW, aX, gG, c0, c1, c2, c3, bL, aa, ab, ac, aY, gH, c4, ad int32
	var aZ, gI, a0, gJ, gK, bM, gL, c5, bN, c6, c7, gM, a1, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, gN, c8, gO, gP, a2, a3, ae, a4, a5, a6, a7 int32
	var a8, a9, gQ, gR, gS, n, o, p, q, r, s, t, u, v, w, gT int32
	var gU, gV, gW, gX, gY, i, gZ, g0, g1 int32
	_ = fB
	x = 0
	c9 = m.G1
	if c9 == 2 {
		goto r
	}
	c = l0
	e = l1
	af = l2
	ba = x
	bW = x
	bb = x
	bc = x
	bd = x
	bX = x
	be = x
	bf = x
s:
	dp = m.G1
	if dp == 2 {
		goto t
	}
	h = x
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	ag = bW
	d = bX
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	bZ = ag
	b0 = bb
y:
	b1 = ba
	f = bZ
	j = b0
	ah = bc
	ai = bd
	E = be
	C = bf
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = m.G1
	if dz == 0 {
		goto A
	}
	y = b1
	ak = ah
	bg = ai
B:
	dA = m.G1
	if dA == 0 {
		goto C
	}
	bj = ak
	J = bg
D:
	dB = m.G1
	b5 = 0
	if base.B2i32(dB == b5)|base.B2i32(h == b5) != 0 {
		goto E
	}
	z = E
F:
	d9 = m.G1
	if d9 == 0 {
		goto G
	}
	K = bj
	ao = C
H:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	aq = J
	S = z
	T = ao
J:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
	ar = aq
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	ck = K
	cl = ar
N:
	L = ck
	as = cl
	at = S
	au = T
b:
	if L != 0 {
		goto O
	}
	cm = y + 16
P:
	ek = m.G1
	if ek != 0 {
		goto Q
	}
	cn = cm
R:
	G = L
	H = as
	k = at
	l = au
	av = cn
f:
	el = m.G1
	if el == 0 {
		goto S
	}
	aw = av
T:
	en = m.G1
	if en == 0 {
		goto U
	}
	ax = aw
V:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	aF = ax
X:
	e1 = m.G1
	if e1 == 0 {
		goto Y
	}
Z:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
ab:
	aL = aF
ac:
	fO = m.G1
	if fO == 0 {
		goto ad
	}
	bB = f
	bC = j
ae:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	bD = aL
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
ai:
	O = c
	I = e
	cH = bD
	cI = bB
	aM = bC
	bE = G
	X = H
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = m.G1
	if fT == 0 {
		goto ak
	}
	A = cH
	aN = cI
al:
	fV = m.G1
	if fV == 0 {
		goto am
	}
	bI = aN
	P = bE
an:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 5) != 0 {
		goto ao
	}
	B = aM
ap:
	gv = m.G1
	if gv == 0 {
		goto aq
	}
	Q = bI
	aR = X
ar:
	gy = m.G1
	if gy == 0 {
		goto as
	}
	aT = B
	Y = P
	Z = aR
at:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	aU = aT
av:
	gE = m.G1
	if gE == 0 {
		goto aw
	}
	cY = Q
	cZ = aU
ax:
	R = cY
	aV = cZ
	aW = Y
	aX = Z
c:
	gG = m.G1
	if gG != 0 {
		goto ay
	}
	c0 = A + 16
	if R != 0 {
		goto az
	}
	c1 = c0
aA:
	c2 = c0
	c3 = c1
aB:
	bL = R
	aa = c2
	ab = aW
	ac = aX
	aY = c3
g:
	gH = m.G1
	if gH == 0 {
		goto aC
	}
	ad = aY
	aZ = bL
aD:
	gI = m.G1
	if gI == 0 {
		goto aE
	}
	a0 = aZ
aF:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 7) != 0 {
		goto aG
	}
aH:
	bM = a0
aI:
	gL = m.G1
	if gL == 0 {
		goto aJ
	}
	c6 = O
	c7 = I
aK:
	gM = m.G1
	if gM == 0 {
		goto aL
	}
	a1 = c6
	bO = c7
	bP = ad
	bQ = bM
	bR = aa
	bS = ab
	bT = ac
	bU = k
	bV = l
aM:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 8) != 0 {
		goto aN
	}
aO:
	gP = m.G1
	if gP == 0 {
		goto aP
	}
	a2 = a1
	a3 = bO
	ae = bP
	a4 = bQ
	a5 = bR
	a6 = bS
	a7 = bT
	a8 = bU
	a9 = bV
d:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 9) != 0 {
		goto aQ
	}
aR:
	gS = m.G1
	if gS == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 44
	dd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	di = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = de
	e = do
	af = df
	ba = dg
	bW = dh
	bb = dj
	bc = di
	bd = dk
	bX = dl
	be = dm
	bf = dn
	goto s
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = w
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 44
	m.StepsLeft = b
	return 0
t:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	h = dv
	goto u
v:
	dx = m.G0
	bY = dx - 32
	m.G0 = bY
	ag = base.B2i32(c <= 0)
	d = bY
	goto w
x:
	if ag != 0 {
		a1 = c
		bO = e
		bP = ba
		bQ = ag
		bR = bb
		bS = bc
		bT = bd
		bU = be
		bV = bf
		goto aM
	}
	bZ = e
	b0 = c
	goto y
A:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		a2 = c
		a3 = e
		ae = F
		a4 = f
		a5 = j
		a6 = ah
		a7 = ai
		a8 = E
		a9 = C
		goto d
	}
	if F&3 != 0 {
		a2 = c
		a3 = e
		ae = F
		a4 = f
		a5 = j
		a6 = ah
		a7 = ai
		a8 = E
		a9 = C
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	b2 = base.B2i32(aj&31 != 3)
	if aj&31 != 3 {
		a2 = c
		a3 = e
		ae = F
		a4 = f
		a5 = j
		a6 = aj
		a7 = b2
		a8 = E
		a9 = C
		goto d
	}
	y = F
	ak = base.B2i32(aj&65536 == 0)
	bg = b2
	goto B
C:
	if ak == 0 {
		goto aT
	}
	b3 = ak
	b4 = bg
aU:
	G = b3
	H = b4
	k = E
	l = C
	av = y + 16
	goto f
aV:
	bj = bi
	J = bh
	goto D
aT:
	bh = y + 96
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 0 {
		goto aV
	}
	b3 = bi
	b4 = bh
	goto aU
E:
	bk = 0
	dC = m.G1
	if dC == 2 {
		goto aW
	}
	b7 = bk
	b8 = bk
aX:
	dJ = m.G1
	if dJ == 2 {
		goto aY
	}
	b9 = bk
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	al = b7
	am = b8
a1:
	dT = m.G1
	if dT == 0 {
		goto a2
	}
	an = al
a3:
	dV = m.G1
	cc = 0
	if base.B2i32(dV == cc)|base.B2i32(b9 == cc) != 0 {
		goto a4
	}
	cd = an
a5:
	bl = cd
h:
	dY = m.G1
	if dY == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		n = c
		o = e
		p = y
		q = f
		r = j
		s = bj
		t = J
		u = E
		v = C
		w = 0
		goto a
	}
	z = cf
	goto F
aW:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(b6)))
	dI = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = dH
	b8 = dI
	goto aX
a7:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = am
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	cf = 0
	goto i
aY:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	b9 = dP
	goto aZ
a0:
	dR = m.G0
	ca = dR - 16
	m.G0 = ca
	dS = *(*int32)(unsafe.Add(a, _consts[28]))
	al = dS
	am = ca
	goto a1
a2:
	if al == 0 {
		goto a8
	}
	dU = *(*int32)(unsafe.Add(a, _consts[29]))
	if dU == 0 {
		bl = al
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cb
	an = cb
	goto a3
a8:
	bl = 18712896
	goto h
a4:
	m.StepsLeft = b - 1
	dW = Fn8755(m, an)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto a7
	}
	cd = dW
	goto a5
a6:
	m.G0 = am + 16
	cf = bl
	goto i
G:
	if z == 0 {
		goto j
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if ea != 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if cg == 0 {
		G = cg
		H = J
		k = z
		l = C
		av = y + 16
		goto f
	}
j:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ch = 0
	K = ch
	ao = base.B2i32(eb&1 == ch)
	goto H
I:
	if ao != 0 {
		L = K
		as = J
		at = z
		au = ao
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	ed = base.B2i32(ap == 0)
	if ap == 0 {
		L = K
		as = ap
		at = z
		au = ed
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = ap
	S = ee
	T = d + 16
	goto J
K:
	m.StepsLeft = b - 1
	eg = Fn7354(m, aq, S, T)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eh = m.G1
	if eh == ci {
		n = c
		o = e
		p = y
		q = f
		r = j
		s = K
		t = aq
		u = S
		v = T
		w = ci
		goto a
	}
	ar = eg
	goto L
M:
	cj = base.B2i32(ar == 0)
	if ar == 0 {
		L = K
		as = cj
		at = S
		au = T
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = ej
	cl = cj
	goto N
O:
	cm = L
	goto P
Q:
	cn = y
	goto R
S:
	em = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = base.B2i32(em == 0)
	goto T
U:
	if aw != 0 {
		aL = aw
		goto ac
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = eo
	goto V
W:
	ay = 0
	eq = m.G1
	if eq == 2 {
		goto a9
	}
	aA = ax
	co = ay
	cp = ay
	cq = ay
ba:
	ez = m.G1
	if ez == 2 {
		goto bb
	}
	bm = ay
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
	aB = co
	aC = cp
	bo = cq
be:
	eI = m.G1
	cr = 0
	if base.B2i32(eI == cr)|base.B2i32(bm == cr) != 0 {
		goto bf
	}
	aD = aA
bg:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto bh
	}
	cs = base.B2i32(aD == 2)
bi:
	if cs != 0 {
		goto bj
	}
	ct = 1
bk:
	if ct != 0 {
		goto bl
	}
	cw = aB
bm:
	eQ = m.G1
	if eQ == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		n = c
		o = e
		p = ax
		q = f
		r = j
		s = G
		t = H
		u = k
		v = l
		w = 2
		goto a
	}
	aF = cz
	goto X
a9:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(az)))
	ew = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = ev
	co = ey
	cp = ew
	cq = ex
	goto ba
l:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cy
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cx
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aB
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	cz = 0
	goto k
bb:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bm = eF
	goto bc
bd:
	eH = m.G0
	bn = eH - 16
	m.G0 = bn
	aB = 2
	aC = bn + 15
	bo = bn
	goto be
bf:
	m.StepsLeft = b - 1
	eJ = Fn8321(m, aA, aC, 4561)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cx = aA
		cy = 0
		goto l
	}
	aD = eJ
	goto bg
bh:
	cs = aC
	goto bi
bj:
	ct = eL
	goto bk
bl:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(bm == 1) != 0 {
		goto bo
	}
	cv = aB
bp:
	cw = cv
	goto bm
bo:
	m.StepsLeft = b - 1
	eO = Fn7450(m, aD)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eP = m.G1
	if eP == cu {
		cx = aD
		cy = cu
		goto l
	}
	cv = eO
	goto bp
bn:
	m.G0 = bo + 16
	cz = cw
	goto k
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	goto Z
aa:
	aG = 0
	e3 = m.G1
	if e3 == 2 {
		goto bq
	}
	V = 16810300
	N = d
	cA = aG
	cB = aG
	bp = aG
br:
	fd = m.G1
	if fd == 2 {
		goto bs
	}
	aH = aG
bt:
	fk = m.G1
	if fk == 0 {
		goto bu
	}
	bq = cA
	D = cB
bv:
	fo = m.G1
	if fo == 0 {
		goto bw
	}
	aI = bq
bx:
	fp = m.G1
	cD = 0
	if base.B2i32(fp == cD)|base.B2i32(aH == cD) != 0 {
		goto by
	}
	aJ = aI
bz:
	fs = m.G1
	if fs == 0 {
		goto bA
	}
	aK = bp
bB:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aH == 1) != 0 {
		goto bC
	}
	br = N
bD:
	fx = m.G1
	if fx == 0 {
		goto bE
	}
	bs = V
	bt = br
	bu = aJ
bF:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aH == 2) != 0 {
		goto bG
	}
m:
	fD = m.G1
	if fD == 0 {
		goto bH
	}
n:
	fN = m.G1
	if fN == 1 {
		n = c
		o = e
		p = aF
		q = f
		r = j
		s = G
		t = H
		u = k
		v = l
		w = 3
		goto a
	}
	goto ab
bq:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 20
	e7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(U)))
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = e8
	N = fc
	cA = e9
	cB = fa
	bp = fb
	goto br
e:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = bz
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bv
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = by
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 20
	goto n
bs:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aH = fj
	goto bt
bu:
	fl = m.G0
	cC = fl - 16
	m.G0 = cC
	m.StepsLeft = b - 1
	fm = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bq = base.B2i32(fn == 2)
	D = cC
	goto bv
bw:
	if bq != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	aI = D + 8
	goto bx
by:
	m.StepsLeft = b - 1
	fq = Fn8720(m, aI)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bv = V
		bw = N
		bx = aI
		by = bp
		bz = 0
		goto e
	}
	aJ = fq
	goto bz
bA:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aK = ft
	goto bB
bC:
	m.StepsLeft = b - 1
	fv = Fn3894(m, 0, aJ, aK, V, N)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fw = m.G1
	if fw == cE {
		bv = V
		bw = N
		bx = aJ
		by = aK
		bz = cE
		goto e
	}
	br = fv
	goto bD
bE:
	fy = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = br
	fz = *(*int32)(unsafe.Add(a, _consts[31]))
	bs = fy
	bt = fz
	bu = D + 12
	goto bF
bG:
	cF = 1
	m.StepsLeft = b - 1
	fB = Fn8603(m, bs, bt, cF, bu)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cF {
		bv = bs
		bw = bt
		bx = bu
		by = aK
		bz = 2
		goto e
	}
	goto m
bH:
	m.G0 = D + 16
	goto n
ad:
	cG = f + 4
	bA = j - 1
	if bA != 0 {
		b1 = aL
		f = cG
		j = bA
		ah = G
		ai = H
		E = k
		C = l
		goto z
	}
	bB = cG
	bC = bA
	goto ae
af:
	m.StepsLeft = b - 1
	fQ = Fn8741(m)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		n = c
		o = e
		p = aL
		q = bB
		r = bC
		s = G
		t = H
		u = k
		v = l
		w = 4
		goto a
	}
	bD = fQ
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
	goto ai
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bF
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+2)))
	A = bF
	aN = base.B2i32(fU&1 == 0)
	goto al
am:
	if aN == 0 {
		goto bI
	}
	cJ = aN
	cK = bE
bJ:
	bL = cJ
	aa = aM
	ab = cK
	ac = X
	aY = A + 16
	goto g
bK:
	bI = bH
	P = bG
	goto an
bI:
	bG = A + 96
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 0 {
		goto bK
	}
	cJ = bH
	cK = bG
	goto bJ
ao:
	bJ = 0
	fX = m.G1
	if fX == 2 {
		goto bL
	}
	cM = bJ
	cN = bJ
bM:
	f4 = m.G1
	if f4 == 2 {
		goto bN
	}
	cO = bJ
bO:
	gb = m.G1
	if gb == 0 {
		goto bP
	}
	aO = cM
	aP = cN
bQ:
	ge = m.G1
	if ge == 0 {
		goto bR
	}
	aQ = aO
bS:
	gg = m.G1
	cR = 0
	if base.B2i32(gg == cR)|base.B2i32(cO == cR) != 0 {
		goto bT
	}
	cS = aQ
bU:
	bK = cS
o:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gu = m.G1
	if gu == 1 {
		n = O
		o = I
		p = A
		q = bI
		r = aM
		s = P
		t = X
		u = k
		v = l
		w = 5
		goto a
	}
	B = cU
	goto ap
bL:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = f2
	cN = f3
	goto bM
bW:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aP
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	cU = 0
	goto p
bN:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cO = ga
	goto bO
bP:
	gc = m.G0
	cP = gc - 16
	m.G0 = cP
	gd = *(*int32)(unsafe.Add(a, _consts[28]))
	aO = gd
	aP = cP
	goto bQ
bR:
	if aO == 0 {
		goto bX
	}
	gf = *(*int32)(unsafe.Add(a, _consts[29]))
	if gf == 0 {
		bK = aO
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cQ
	aQ = cQ
	goto bS
bX:
	bK = 18712896
	goto o
bT:
	m.StepsLeft = b - 1
	gh = Fn8755(m, aQ)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bW
	}
	cS = gh
	goto bU
bV:
	m.G0 = aP + 16
	cU = bK
	goto p
aq:
	if B == 0 {
		goto q
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if gw != 0 {
		goto q
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if cV == 0 {
		bL = cV
		aa = B
		ab = P
		ac = X
		aY = A + 16
		goto g
	}
q:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	cW = 0
	Q = cW
	aR = base.B2i32(gx&1 == cW)
	goto ar
as:
	if aR != 0 {
		R = Q
		aV = B
		aW = P
		aX = aR
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	gz = base.B2i32(aS == 0)
	if aS == 0 {
		R = Q
		aV = B
		aW = aS
		aX = gz
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = gA
	Y = aS
	Z = d + 28
	goto at
au:
	m.StepsLeft = b - 1
	gC = Fn7354(m, Y, aT, Z)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		n = O
		o = I
		p = A
		q = Q
		r = aT
		s = Y
		t = Z
		u = k
		v = l
		w = 6
		goto a
	}
	aU = gC
	goto av
aw:
	cX = base.B2i32(aU == 0)
	if aU == 0 {
		R = Q
		aV = cX
		aW = Y
		aX = Z
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cY = gF
	cZ = cX
	goto ax
ay:
	c2 = aV
	c3 = A
	goto aB
az:
	c1 = R
	goto aA
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	ad = c4
	aZ = base.B2i32(c4 == 0)
	goto aD
aE:
	if aZ != 0 {
		bM = aZ
		goto aI
	}
	a0 = d + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7868(m, ad, 2237, a0)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		n = O
		o = I
		p = ad
		q = a0
		r = aa
		s = ab
		t = ac
		u = k
		v = l
		w = 7
		goto a
	}
	goto aH
aJ:
	c5 = I + 4
	bN = O - 1
	if bN != 0 {
		O = bN
		I = c5
		cH = ad
		cI = bM
		aM = aa
		bE = ab
		X = ac
		goto aj
	}
	c6 = bN
	c7 = c5
	goto aK
aL:
	m.G0 = d + 32
	m.StepsLeft = b
	return af
aN:
	c8 = 1
	m.StepsLeft = b - 1
	Fn8492(m, a1, c8, -1)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == c8 {
		n = a1
		o = bO
		p = bP
		q = bQ
		r = bR
		s = bS
		t = bT
		u = bU
		v = bV
		w = 8
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn3890(m, ae, 3)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		n = a2
		o = a3
		p = ae
		q = a4
		r = a5
		s = a6
		t = a7
		u = a8
		v = a9
		w = 9
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, x, l, an int32
	var ao, ap, aq, bh, bi, bj, bk, bl, bm, bn, T, bo, bp, ar, bq, as int32
	var d, g, e, n, br, bs, bt, o, bu, at, bv, bw, bx, by, bz, y int32
	var bA, bB, bC, bD, p, z, q, A, bE, bF, bG, bH, bI, bJ, bK, U int32
	var bL, bM, au, bN, bO, av, bP, bQ, bR, bS, bT, h, bU, bV, bW, bX int32
	var bY, bZ, r, aw, ax, B, V, W, b0, b1, b2, b3, b4, b5, b6, C int32
	var b7, b8, ay, D, s, b9, t, ca, az, aA, cb, cc, X, cd, E, aB int32
	var ce, cf, F, G, cg, aC, ch, ci, cj, ck, cl, u, cm, cn, co, cp int32
	var cq, H, I, J, Y, aD, cr, cs, ct, cu, cv, cw, cx, Z, cy, cz int32
	var aa, K, L, cA, N, cB, aE, aF, cC, cD, ab, cE, ac, cF, cG, aG int32
	var cH, aH, aI, cI, aJ, aK, cJ, cK, cL, cM, cN, cO, v, cP, cQ, cR int32
	var aL, aM, cS, aN, O, aO, aP, cT, aQ, ad, ae, cU, cV, P, cW, cX int32
	var cY, aR, aS, cZ, af, ag, ah, ai, c0, c1, c2, c3, c4, c5, i, c6 int32
	var c7, c8, aT, c9, aj, da, Q, db, dc, aU, dd, aV, de, aW, aX, df int32
	var dg, dh, di, dj, dk, R, dl, dm, dn, ak, do, j, dp, dq, dr, ds int32
	var dt, w, S, du, dv, aY, dw, dx, dy, aZ, al, dz, dA, a0, dB, a1 int32
	var am, dC, a2, a3, a4, a5, dD, dE, dF, dG, dH, dI, k, dJ, dK, dL int32
	var dM, dN int64
	c = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	x = l0
	l = l1
	an = c
	ao = c
	ap = c
	aq = c
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	T = c
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	d = an
	g = ao
	e = ap
	n = aq
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	o = n
q:
	bu = m.G1
	at = 0
	if base.B2i32(bu == at)|base.B2i32(T == at) != 0 {
		goto r
	}
	j = g
s:
	dp = m.G1
	if dp == 0 {
		goto t
	}
u:
	w = j
	S = o
a:
	du = m.G1
	if du == 0 {
		goto v
	}
	al = d
w:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(T == 1) != 0 {
		goto x
	}
	a1 = w
y:
	am = a1
d:
	dC = m.G1
	if dC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = bb
	l = bg
	an = bc
	ao = be
	ap = bd
	aq = bf
	goto k
e:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a5
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a4
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	m.StepsLeft = b
	return 0
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	T = bn
	goto m
n:
	bp = m.G0
	ar = bp - 32
	m.G0 = ar
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = bq
	g = as
	e = ar
	n = base.B2i32(as == 0)
	goto o
p:
	if n == 0 {
		goto A
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bt != 0 {
		w = g
		S = n
		goto a
	}
B:
	o = base.B2i32(g != 0)
	goto q
A:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bs == 0 {
		goto B
	}
	w = g
	S = n
	goto a
r:
	bv = m.G1
	if bv == 2 {
		goto C
	}
	p = -2
	z = o
	q = x
	A = d
D:
	bE = m.G1
	if bE == 2 {
		goto E
	}
	U = c
F:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto G
	}
	au = base.B2i32(p == -2)
H:
	if bL|au == 0 {
		goto I
	}
J:
	bO = m.G1
	av = 0
	if base.B2i32(bO == av)|base.B2i32(U == av) != 0 {
		goto K
	}
	aj = p
L:
	da = m.G1
	if da == 0 {
		ak = aj
		goto b
	}
	Q = aj
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(U == 1) != 0 {
		goto N
	}
	aV = Q
O:
	de = m.G1
	if de == 0 {
		ak = aV
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	do = m.G1
	if do == 1 {
		a2 = d
		a3 = g
		a4 = o
		a5 = 0
		goto e
	}
	j = ak
	goto s
C:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = bA
	z = bD
	q = bB
	A = bC
	goto D
f:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aX
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = z
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	ak = 0
	goto b
E:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	U = bK
	goto F
G:
	au = 0
	goto H
I:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bN != 47 {
		Q = p
		goto M
	}
	goto J
K:
	bP = m.G1
	if bP == 2 {
		goto P
	}
	r = q
	aw = c
	ax = c
	B = c
	V = z
	W = A
Q:
	b0 = m.G1
	if b0 == 2 {
		goto R
	}
	C = c
S:
	b7 = m.G1
	if b7 == 0 {
		goto T
	}
	D = aw
	s = ax
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	t = D
W:
	ca = m.G1
	az = 0
	if base.B2i32(ca == az)|base.B2i32(C == az) != 0 {
		goto X
	}
	X = r
Y:
	cd = m.G1
	if cd == 0 {
		O = X
		aO = t
		aP = B
		goto Z
	}
	E = X
	aB = t
aa:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	F = aB
	G = B
ac:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(C == 1) != 0 {
		goto ad
	}
	aN = E
ae:
	O = aN
	aO = F
	aP = G
Z:
	cT = m.G1
	if cT == 0 {
		goto af
	}
	ad = aO
	ae = aP
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	P = ad
ai:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
	aR = P
ak:
	aS = aR
al:
	cZ = m.G1
	if cZ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		aW = p
		aX = 0
		goto f
	}
	aj = aT
	goto L
P:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = bU
	aw = bV
	ax = bW
	B = bX
	V = bZ
	W = bY
	goto Q
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ai
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	aT = 0
	goto g
R:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	C = b6
	goto S
T:
	b8 = m.G0
	ay = b8 - 16
	m.G0 = ay
	D = 0
	s = ay
	goto U
V:
	if D != 0 {
		E = r
		aB = D
		goto aa
	}
	t = s + 12
	goto W
X:
	aA = 1
	m.StepsLeft = b - 1
	cb = Fn9616(m, r, t, 18893972, 18893976, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aA {
		af = r
		ag = t
		ah = B
		ai = 0
		goto c
	}
	X = cb
	goto Y
ab:
	cf = *(*int32)(unsafe.Add(a, _consts[35]))
	F = s + 12
	G = cf
	goto ac
ad:
	aC = 0
	ch = m.G1
	if ch == 2 {
		goto an
	}
	H = E
	I = F
	J = 18893972
	Y = G
	aD = aC
ao:
	cr = m.G1
	if cr == 2 {
		goto ap
	}
	Z = aC
aq:
	cy = m.G1
	if cy == 0 {
		goto ar
	}
	K = Y
	L = aD
as:
	cA = m.G1
	if cA == 0 {
		goto at
	}
	N = K
au:
	cB = m.G1
	aE = 0
	if base.B2i32(cB == aE)|base.B2i32(Z == aE) != 0 {
		goto av
	}
	ab = N
aw:
	cE = m.G1
	if cE == 0 {
		aI = ab
		goto ax
	}
	ac = ab
ay:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aH = ac
aA:
	aI = aH
ax:
	cI = m.G1
	if cI == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = 1
	cS = m.G1
	if cS == aM {
		af = E
		ag = F
		ah = G
		ai = aM
		goto c
	}
	aN = aL
	goto ae
an:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = cm
	I = cq
	J = cn
	Y = co
	aD = cp
	goto ao
i:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aK
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aL = 0
	goto h
ap:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	Z = cx
	goto aq
ar:
	cz = m.G0
	aa = cz - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	K = 0
	L = aa
	goto as
at:
	if K != 0 {
		ac = K
		goto ay
	}
	N = L + 12
	goto au
av:
	aF = 0
	m.StepsLeft = b - 1
	cC = Fn9616(m, H, I, J, N, aF)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aJ = N
		aK = aF
		goto i
	}
	ab = cC
	goto aw
az:
	m.StepsLeft = b - 1
	cG = Fn9636(m, H, I, J)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cH = m.G1
	if cH == aG {
		aJ = ac
		aK = aG
		goto i
	}
	aH = cG
	goto aA
aB:
	m.G0 = L + 16
	aL = aI
	goto h
af:
	aQ = -1
	ad = aQ
	ae = base.B2i32(O != aQ)
	goto ag
ah:
	if ae != 0 {
		cV = *(*int32)(unsafe.Add(a, _consts[36]))
		P = cV
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 44
	aS = ad
	goto al
aj:
	m.StepsLeft = b - 1
	cX = Fn9609(m, O, P, W, V)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		af = O
		ag = P
		ah = ae
		ai = 2
		goto c
	}
	aR = cX
	goto ak
am:
	m.G0 = s + 16
	aT = aS
	goto g
N:
	m.StepsLeft = b - 1
	dc = Fn9609(m, Q, q, A, z)
	a = m.M
	b = m.StepsLeft
	aU = 1
	dd = m.G1
	if dd == aU {
		aW = Q
		aX = aU
		goto f
	}
	aV = dc
	goto O
t:
	if 0 <= j {
		am = j
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, _consts[33]))
	if dq != 52 {
		am = j
		goto d
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ds != 0 {
		w = j
		S = o
		goto a
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(dt)
	goto u
v:
	if d != 0 {
		goto aC
	}
	aZ = 0
aD:
	al = aZ
	goto w
aC:
	dM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dN
	dv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aY = 1000
	dw = base.I32_div_s(dv, aY)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_s(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(d+24)))
	dy = base.I32_div_s(dx, aY)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_s(dy)
	aZ = e
	goto aD
x:
	m.StepsLeft = b - 1
	dA = Fn9627(m, x, al)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dB = m.G1
	if dB == a0 {
		a2 = al
		a3 = w
		a4 = S
		a5 = a0
		goto e
	}
	a1 = dA
	goto y
z:
	m.G0 = e + 32
	m.StepsLeft = b
	return am
}
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cL, cM, cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, e, f int32
	var h, j, bf, q, bg, cX, cY, cZ, c0, c1, c2, c3, r, c4, c5, bh int32
	var bi, c6, R, A, c7, bj, c8, ax, bk, c9, B, ay, S, da, bl, db int32
	var bm, dc, dd, az, de, T, df, bn, dg, dh, bo, di, U, dj, bp, k int32
	var V, dk, bq, br, bs, bt, bu, s, l, dl, bv, dm, W, dn, do, dp int32
	var dq, dr, aA, ds, dt, du, C, bw, bx, dv, dw, dx, dy, dz, dA, dB int32
	var X, dC, dD, by, dE, t, aB, dF, dG, dH, dI, dJ, dK, dL, bz, bA int32
	var dM, Y, bB, dN, Z, dO, bC, dP, dQ, bD, dR, D, dS, bE, dT, dU int32
	var dV, dW, aC, aD, dX, dY, dZ, d0, d1, d2, aE, d3, d4, d5, d6, d7 int32
	var aF, aa, d8, ab, d9, ea, eb, ec, ed, ac, ee, ef, eg, eh, E, bF int32
	var bG, ad, ei, ej, ek, el, em, en, eo, ae, ep, eq, bH, er, es, aG int32
	var u, v, et, eu, ev, ew, bI, ex, af, ey, bJ, ez, eA, aH, eB, F int32
	var eC, bK, eD, eE, eF, G, eG, aI, aJ, eH, eI, eJ, eK, eL, eM, ag int32
	var eN, eO, eP, bL, eQ, aK, eR, bM, bN, eS, aL, aM, bO, aN, aO, eT int32
	var aP, eU, bP, aQ, aR, eV, eW, eX, d, ah, bQ, aS, bR, eY, ai, w int32
	var x, bS, eZ, bT, e0, bU, aj, bV, bW, aT, bX, aU, ak, bY, bZ, aV int32
	var e1, b0, b1, e2, b2, e3, b3, al, b4, b5, aW, b6, aX, am, b7, b8 int32
	var aY, b9, an, ca, cb, aZ, cc, a0, ao, cd, ce, a1, cf, ap, a2, a3 int32
	var a4, aq, e4, cg, c, g, n, e5, ch, ci, cj, ck, y, cl, z, H int32
	var cm, cn, ar, co, cp, a5, cq, a6, as, cr, cs, a7, e6, ct, cu, e7 int32
	var cv, e8, cw, at, cx, cy, a8, cz, a9, au, cA, cB, ba, cC, cD, av int32
	var cE, cF, bb, cG, bc, aw, cH, cI, bd, e9, cJ, be, fa, cK, fb, i int32
	var fc, I, J, K, L, N, O, P, fd, fe, ff, fg, fh, fi, p, fj int32
	var fk, fl int32
	Q = 0
	cL = m.G1
	if cL == 2 {
		goto s
	}
	e = l0
	f = l1
	h = l2
	j = l3
	bf = Q
	q = Q
	bg = Q
t:
	cX = m.G1
	if cX == 2 {
		goto u
	}
	r = Q
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	R = bf
	A = bg
x:
	c7 = m.G1
	if c7 == 0 {
		goto y
	}
	S = R
z:
	da = m.G1
	if f != 0 {
		goto A
	}
	bl = 1
B:
	if bl != 0 {
		goto C
	}
	T = S
D:
	df = m.G1
	if h != 0 {
		goto E
	}
	bn = 1
F:
	if bn != 0 {
		goto G
	}
	k = h
	V = T
H:
	dk = m.G1
	if dk == 0 {
		goto I
	}
	s = j
	l = q
J:
	dl = m.G1
	if s != 0 {
		goto K
	}
	bv = 1
L:
	if bv != 0 {
		goto M
	}
	bM = s
	bN = V
N:
	eS = m.G1
	if eS == 0 {
		goto O
	}
	aM = k
	bO = bM
	aN = bN
	aO = l
P:
	eT = m.G1
	if eT == 0 {
		goto Q
	}
	aQ = e
	aR = f
R:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(r == 4) != 0 {
		goto S
	}
T:
	eX = m.G1
	if eX == 0 {
		goto U
	}
	d = aQ
	ah = aR
	bQ = aM
	aS = aN
	bR = aO
V:
	eY = m.G1
	if eY == 0 {
		goto W
	}
	ap = d
	a2 = ah
	a3 = bQ
	a4 = aS
	aq = bR
j:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
	c = ap
	g = a4
	n = aq
e:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
Z:
	i = g
a:
	fc = m.G1
	if fc == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	cR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = cQ
	f = cW
	h = cR
	j = cS
	bf = cT
	q = cU
	bg = cV
	goto t
c:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = P
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 28
	m.StepsLeft = b
	return 0
u:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	r = c3
	goto v
w:
	c5 = m.G0
	bh = 16
	bi = c5 - bh
	m.G0 = bi
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(e+bh))))
	R = base.B2i32(c6&72 != 64)
	A = bi
	goto x
y:
	if R != 0 {
		ay = R
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	c8 = base.B2i32(bj == 0)
	if bj == 0 {
		ay = c8
		goto k
	}
	ax = 0
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	if bk == ax {
		B = ax
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bk+168)))
	if c9 != 0 {
		B = ax
		goto l
	}
	B = 1
l:
	if B != 0 {
		aM = h
		bO = j
		aN = B
		aO = q
		goto P
	}
	ay = B
k:
	S = ay
	goto z
A:
	bl = da
	goto B
C:
	db = m.G1
	bm = 0
	if base.B2i32(db == bm)|base.B2i32(r == bm) != 0 {
		goto ab
	}
	az = S
ac:
	de = m.G1
	if de == 0 {
		i = az
		goto a
	}
	T = az
	goto D
ab:
	m.StepsLeft = b - 1
	dc = Fn4432(m, e, h, j)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		I = e
		J = f
		K = h
		L = j
		N = S
		O = q
		P = 0
		goto c
	}
	az = dc
	goto ac
E:
	bn = df
	goto F
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	U = T
ae:
	dj = m.G1
	if dj != 0 {
		goto af
	}
	if U != 0 {
		d = e
		ah = f
		bQ = h
		aS = U
		bR = q
		goto V
	}
	bp = 1
ag:
	k = bp
	V = U
	goto H
ad:
	m.StepsLeft = b - 1
	dh = Fn4432(m, e, 0, j)
	a = m.M
	b = m.StepsLeft
	bo = 1
	di = m.G1
	if di == bo {
		I = e
		J = f
		K = h
		L = j
		N = T
		O = q
		P = bo
		goto c
	}
	U = dh
	goto ae
af:
	bp = h
	goto ag
I:
	if f == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f-4)))
	br = bq & 3
	if br == 1 {
		goto m
	}
	bs = -8
	if br != 0 {
		goto ah
	}
	bt = bs
ai:
	bu = bq&bs + bt
aj:
	s = base.B2i32(j == 0)
	l = bu
	goto J
m:
	bu = 0
	goto aj
ah:
	bt = -4
	goto ai
K:
	bv = dl
	goto L
M:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 2) != 0 {
		goto ak
	}
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
	aa = V
an:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(r == 3) != 0 {
		goto ao
	}
	aK = s
ap:
	eR = m.G1
	if eR == 0 {
		goto aq
	}
	bM = aK
	bN = aa
	goto N
ak:
	W = 0
	dn = m.G1
	if dn == 2 {
		goto ar
	}
	C = e
	bw = W
	bx = W
as:
	dv = m.G1
	if dv == 2 {
		goto at
	}
	X = W
au:
	dC = m.G1
	if dC == 0 {
		goto av
	}
	t = bw
	aB = bx
aw:
	dF = m.G1
	if dF == 0 {
		goto ax
	}
	Y = aB
	bB = W
ay:
	dN = m.G1
	if dN == 0 {
		goto az
	}
	Z = C
aA:
	dO = m.G1
	bC = 0
	if base.B2i32(dO == bC)|base.B2i32(X == bC) != 0 {
		goto aB
	}
	bD = Z
aC:
	dR = m.G1
	if dR == 0 {
		goto b
	}
	D = bD
aD:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(X == 2) != 0 {
		goto aG
	}
b:
	dW = m.G1
	if dW == 0 {
		goto aH
	}
n:
	d6 = m.G1
	if d6 == 1 {
		I = e
		J = f
		K = k
		L = s
		N = V
		O = l
		P = 2
		goto c
	}
	goto al
ar:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	du = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = ds
	bw = du
	bx = dt
	goto as
f:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aD
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = t
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto n
at:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	X = dB
	goto au
av:
	dD = m.G0
	by = dD - 16
	m.G0 = by
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	t = by
	aB = base.B2i32(dE != 1)
	goto aw
ax:
	if aB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dG = Fn8080(m)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, _consts[39]))
	dI = *(*int32)(unsafe.Add(a, _consts[14]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+608)))
	if dJ != 0 {
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if dK&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dL = Fn8080(m)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto b
	}
	bz = 9
	if dH&bz == bz {
		goto aI
	}
	bA = 45568
aJ:
	m.StepsLeft = b - 1
	dM = Fn7996(m)
	a = m.M
	b = m.StepsLeft
	Y = bA
	bB = dM
	goto ay
aI:
	bA = 111104
	goto aJ
az:
	if bB != 0 {
		D = C
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	Z = t + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	dP = Fn7995(m, 2476, Z)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		aC = Z
		aD = 0
		goto f
	}
	bD = dP
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn4390(m, D)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dT = m.G1
	if dT == bE {
		aC = D
		aD = bE
		goto f
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4451(m, D, Y)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aC = D
		aD = 2
		goto f
	}
	goto b
aH:
	m.G0 = t + 16
	goto n
am:
	m.StepsLeft = b - 1
	aF = Fn9754(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		c = e
		g = aF
		n = l
		goto e
	}
	aa = aF
	goto an
ao:
	ab = 0
	d9 = m.G1
	if d9 == 2 {
		goto aK
	}
	E = e
	bF = ab
	bG = ab
	ad = 107008
aL:
	ei = m.G1
	if ei == 2 {
		goto aM
	}
	ae = ab
aN:
	ep = m.G1
	if ep == 0 {
		goto aO
	}
	aG = ab
	u = bF
	v = bG
aP:
	et = m.G1
	if et == 0 {
		goto aQ
	}
	bI = aG
aR:
	ex = m.G1
	if ex == 0 {
		goto aS
	}
	af = E
aT:
	ey = m.G1
	bJ = 0
	if base.B2i32(ey == bJ)|base.B2i32(ae == bJ) != 0 {
		goto aU
	}
	aH = af
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	F = aH
aX:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ae == 1) != 0 {
		goto aY
	}
aZ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ae == 2) != 0 {
		goto a0
	}
a1:
	G = u
d:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eQ = m.G1
	if eQ == 1 {
		I = e
		J = f
		K = k
		L = s
		N = aa
		O = l
		P = 3
		goto c
	}
	aK = bL
	goto ap
aK:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = ee
	bF = eh
	bG = eg
	ad = ef
	goto aL
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aJ
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = u
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bL = 0
	goto o
aM:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ae = eo
	goto aN
aO:
	eq = m.G0
	bH = eq - 16
	m.G0 = bH
	er = *(*int32)(unsafe.Add(a, _consts[14]))
	es = *(*int32)(unsafe.Add(a, uint32(er+608)))
	aG = es
	u = 1
	v = bH
	goto aP
aQ:
	if aG != 0 {
		G = u
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if eu&8 != 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	ev = Fn8080(m)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		G = u
		goto d
	}
	m.StepsLeft = b - 1
	ew = Fn7996(m)
	a = m.M
	b = m.StepsLeft
	bI = ew
	goto aR
aS:
	if bI != 0 {
		F = E
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	af = v + 8
	goto aT
aU:
	m.StepsLeft = b - 1
	ez = Fn7995(m, 2476, af)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aI = af
		aJ = 0
		goto g
	}
	aH = ez
	goto aV
aW:
	G = base.B2i32(aH != 0)
	goto d
aY:
	m.StepsLeft = b - 1
	Fn4390(m, F)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eD = m.G1
	if eD == bK {
		aI = F
		aJ = bK
		goto g
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4451(m, F, ad)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aI = F
		aJ = 2
		goto g
	}
	goto a1
a2:
	m.G0 = v + 16
	bL = G
	goto o
aq:
	if aK != 0 {
		ap = e
		a2 = f
		a3 = k
		a4 = aa
		aq = l
		goto j
	}
	i = 0
	goto a
O:
	m.StepsLeft = b - 1
	aL = Fn9754(m, f, k)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		ap = e
		a2 = f
		a3 = k
		a4 = aL
		aq = l
		goto j
	}
	c = e
	g = aL
	n = l
	goto e
Q:
	aP = e + 16
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	bP = eU&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(A))) = 16905925
	aQ = aP
	aR = bP
	goto R
S:
	m.StepsLeft = b - 1
	Fn3907(m, 16934656, A)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		I = aQ
		J = aR
		K = aM
		L = bO
		N = aN
		O = aO
		P = 4
		goto c
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	ai = Fn9756(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, ah)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(ai) <= 8191 {
		goto a3
	}
	if w == 0 {
		goto h
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = b1
	if b1 < w {
		goto a4
	}
	b3 = 0 - w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = al - b3
	if uint32(b4) <= uint32(al) {
		goto a6
	}
	b5 = 0
a7:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if al == aW {
		goto a8
	}
	b6 = aW
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if al != aW {
		goto a5
	}
	aX = d + 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(aX)))
	b7 = am - b3
	if uint32(b7) <= uint32(am) {
		goto bb
	}
	b8 = 0
bc:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if am == aY {
		goto bd
	}
	b9 = aY
be:
	*(*int32)(unsafe.Add(a, uint32(aX))) = b9
	if am != aY {
		goto ba
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = an - ai
	if uint32(ca) <= uint32(an) {
		goto bf
	}
	cb = 0
bg:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == aZ {
		goto bh
	}
	cc = aZ
bi:
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if an != aZ {
		goto h
	}
	a0 = d + 4
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a0)))
	cd = ao - ai
	if uint32(cd) <= uint32(ao) {
		goto bk
	}
	ce = 0
bl:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ao == a1 {
		goto bm
	}
	cf = a1
bn:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf
	if ao != a1 {
		goto bj
	}
i:
	i = aS
	goto a
a3:
	x = w - ai
	*(*int32)(unsafe.Add(a, _consts[40])) = x
	if 4294950912 < uint32(x+-8192) {
		goto i
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = bS
	if bS < x {
		goto bo
	}
	bU = 0 - x
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = aj - bU
	if uint32(bV) <= uint32(aj) {
		goto bq
	}
	bW = 0
br:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == aT {
		goto bs
	}
	bX = aT
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if aj != aT {
		goto bp
	}
	aU = d + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aU)))
	bY = ak - bU
	if uint32(bY) <= uint32(ak) {
		goto bv
	}
	bZ = 0
bw:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e1 = base.B2i32(ak == aV)
	if ak == aV {
		goto bx
	}
	b0 = aV
by:
	*(*int32)(unsafe.Add(a, uint32(aU))) = b0
	if e1 == 0 {
		goto bu
	}
	goto i
bo:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ + x
	bT = d + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = e0 + x
	goto i
bq:
	bW = bV
	goto br
bs:
	bX = bW
	goto bt
bv:
	bZ = bY
	goto bw
bx:
	b0 = bZ
	goto by
a4:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e2 + w
	b2 = d + 4
	e3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = e3 + w
	goto h
a6:
	b5 = b4
	goto a7
a8:
	b6 = b5
	goto a9
bb:
	b8 = b7
	goto bc
bd:
	b9 = b8
	goto be
bf:
	cb = ca
	goto bg
bh:
	cc = cb
	goto bi
bk:
	ce = cd
	goto bl
bm:
	cf = ce
	goto bn
X:
	m.StepsLeft = b - 1
	cg = Fn9754(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		c = ap
		g = cg
		n = aq
		goto e
	}
	i = 0
	goto a
Y:
	if g == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g-4)))
	ci = ch & 3
	if ci == 1 {
		goto p
	}
	cj = -8
	if ci != 0 {
		goto bz
	}
	ck = cj
bA:
	y = ch&cj + ck
bB:
	cl = y - n
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(n|y) <= 8191 {
		goto bC
	}
	if z == 0 {
		goto q
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = cu
	if cu < z {
		goto bD
	}
	cw = 0 - z
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = at - cw
	if uint32(cx) <= uint32(at) {
		goto bF
	}
	cy = 0
bG:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 == at {
		goto bH
	}
	cz = a8
bI:
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if at != a8 {
		goto bE
	}
	a9 = c + 4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(a9)))
	cA = au - cw
	if uint32(cA) <= uint32(au) {
		goto bK
	}
	cB = 0
bL:
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if au == ba {
		goto bM
	}
	cC = ba
bN:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cC
	if au != ba {
		goto bJ
	}
q:
	if uint32(n) < uint32(y) {
		be = cl
		goto r
	}
	if n == y {
		i = g
		goto a
	}
	cD = n - y
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = av - cD
	if uint32(cE) <= uint32(av) {
		goto bP
	}
	cF = 0
bQ:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb == av {
		goto bR
	}
	cG = bb
bS:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if av != bb {
		goto bO
	}
	bc = c + 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bc)))
	cH = aw - cD
	if uint32(cH) <= uint32(aw) {
		goto bU
	}
	cI = 0
bV:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e9 = base.B2i32(bd == aw)
	if bd == aw {
		goto bW
	}
	cJ = bd
bX:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ
	if e9 == 0 {
		goto bT
	}
	i = g
	goto a
p:
	y = 0
	goto bB
bz:
	ck = -4
	goto bA
r:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = be + fa
	cK = c + 4
	fb = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = be + fb
	goto Z
bC:
	H = z + cl
	*(*int32)(unsafe.Add(a, _consts[40])) = H
	if 4294950912 < uint32(H+-8192) {
		i = g
		goto a
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = cm
	if cm < H {
		be = H
		goto r
	}
	cn = 0 - H
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	co = ar - cn
	if uint32(co) <= uint32(ar) {
		goto bZ
	}
	cp = 0
b0:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 == ar {
		goto b1
	}
	cq = a5
b2:
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if ar != a5 {
		goto bY
	}
	a6 = c + 4
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a6)))
	cr = as - cn
	if uint32(cr) <= uint32(as) {
		goto b4
	}
	cs = 0
b5:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	e6 = base.B2i32(a7 == as)
	if a7 == as {
		goto b6
	}
	ct = a7
b7:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct
	if e6 == 0 {
		goto b3
	}
	i = g
	goto a
bZ:
	cp = co
	goto b0
b1:
	cq = cp
	goto b2
b4:
	cs = cr
	goto b5
b6:
	ct = cs
	goto b7
bD:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + z
	cv = c + 4
	e8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = e8 + z
	goto q
bF:
	cy = cx
	goto bG
bH:
	cz = cy
	goto bI
bK:
	cB = cA
	goto bL
bM:
	cC = cB
	goto bN
bP:
	cF = cE
	goto bQ
bR:
	cG = cF
	goto bS
bU:
	cI = cH
	goto bV
bW:
	cJ = cI
	goto bX
aa:
	m.G0 = A + 16
	m.StepsLeft = b
	return i
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cJ, cK, cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, A, ah, B, n, bn, aA, bo, bp, aB, bq int32
	var aC, R, br, aD, aE, c3, c4, c5, c6, c7, c8, c9, ai, da, db, bs int32
	var bt, bu, aF, l, s, C, aj, dc, bv, bw, aG, dd, bx, aH, de, df int32
	var dg, dh, di, ak, dj, dk, dl, dm, c, h, by, bz, dn, do, dp, dq int32
	var dr, ds, dt, aI, du, aJ, aK, dv, bA, bB, aL, al, dw, bC, dx, D int32
	var dy, dz, bD, bE, aM, dA, bF, dB, dC, aN, dD, j, t, dE, bG, bH int32
	var bI, dF, X, dG, Y, aO, dH, dI, bJ, dJ, bK, dK, bL, S, dL, bM int32
	var bN, bO, dM, dN, dO, dP, dQ, dR, am, dS, dT, dU, aP, dV, aQ, dW int32
	var dX, bP, bQ, E, p, dY, aR, T, dZ, bR, bS, bT, bU, U, aS, Z int32
	var d0, bV, bW, an, d1, bX, bY, bZ, b0, b1, F, u, v, b2, q, aT int32
	var aU, aV, ao, d2, d3, ap, d4, b3, b4, w, x, r, d5, d6, aW, d7 int32
	var d8, d9, ea, eb, aq, ec, ed, ee, ef, d, i, b5, b6, eg, eh, ei int32
	var ej, ek, el, em, aX, en, aY, aZ, eo, b7, b8, a0, ar, ep, b9, eq int32
	var G, er, es, ca, cb, a1, et, cc, eu, ev, a2, ew, k, y, ex, cd int32
	var ce, cf, ey, aa, ez, ab, a3, eA, eB, cg, eC, ch, eD, ci, V, eE int32
	var cj, ck, cl, eF, eG, eH, eI, eJ, eK, as, eL, eM, eN, a4, cm, eO int32
	var a5, eP, eQ, cn, co, o, z, eR, ac, eS, at, a6, W, au, av, aw int32
	var eT, cp, ax, cq, cr, cs, ct, eU, H, I, J, K, L, N, O, P int32
	var Q, eV, cu, eW, eX, eY, eZ, e0, ad, e1, e2, e3, e4, e5, cv, cw int32
	var ae, ay, az, e6, e7, e8, e9, fa, fb, fc, cx, fd, cy, fe, cz, cA int32
	var cB, ff, a7, cC, af, cD, fg, fh, cE, a8, fi, cF, fj, fk, cG, cH int32
	var fl, fm, fn, fo, fp, fq, fr, ag, fs, ft, fu, a9, fv, cI, ba, fw int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, fx, fy, fz, fA int32
	var fB, fC, g, fD, fE, fF int32
	e = 0
	cJ = m.G1
	if cJ == 2 {
		goto r
	}
	A = l0
	ah = l1
	B = l2
	n = l3
	bn = e
	aA = e
	bo = e
	bp = e
	aB = e
	bq = e
	aC = e
	R = e
	br = e
	aD = e
	aE = e
s:
	c3 = m.G1
	if c3 == 2 {
		goto t
	}
	ai = e
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	aF = bn
	l = bo
	s = bp
	C = bq
	aj = br
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	aG = aF
y:
	dd = m.G1
	bx = 0
	if base.B2i32(dd == bx)|base.B2i32(ai == bx) != 0 {
		goto z
	}
	aQ = aG
A:
	dW = m.G1
	if dW != 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = base.B2i32(aQ == 0)
	bQ = dX
C:
	E = bP
	p = bQ
l:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	aR = aA
	T = aC
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	U = aR
	aS = aD
	Z = aE
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	bZ = n
	b0 = U
	b1 = l
	F = aS
I:
	u = bZ
	v = p
	b2 = b0
	q = b1
	aT = s
	aU = E
	aV = C
	ao = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	ap = b2
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	w = ap
	x = aU
	r = aV
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ai == 1) != 0 {
		goto Q
	}
	a5 = v
R:
	eP = m.G1
	if eP == 0 {
		goto S
	}
	cn = a5
	co = ao
T:
	o = cn
	z = co
m:
	eR = m.G1
	if eR == 0 {
		goto U
	}
	at = o
	a6 = w
	W = aT
	au = x
	av = r
	aw = z
n:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cr = u
	cs = a6
	ct = q
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	H = cr
	I = at
	J = cs
	K = ct
	L = W
	N = au
	O = av
	P = aw
	Q = F
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ai == 2) != 0 {
		goto Y
	}
	cI = T
Z:
	ba = cI
o:
	fw = m.G1
	if fw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 60
	cN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = cO
	ah = c2
	B = cP
	n = cQ
	bn = cR
	aA = cS
	bo = cT
	bp = cU
	aB = cV
	bq = cW
	aC = cZ
	R = cX
	br = cY
	aD = c0
	aE = c1
	goto s
h:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bm
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bl
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 60
	m.StepsLeft = b
	return 0
t:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ai = c9
	goto u
v:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	bs = A + 16
	bt = bs + n<<3 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aF = base.B2i32(bu != B)
	l = db
	s = bu
	C = bt
	aj = bs
	goto w
x:
	if aF == 0 {
		goto ab
	}
	bv = 0
	bw = base.B2i32(l&16777216 == bv)
	if bw == bv {
		goto ac
	}
	aG = bw
	goto y
ab:
	E = 1
	p = l
	goto l
ac:
	E = 0
	p = l
	goto l
z:
	aH = 0
	de = m.G1
	if de == 2 {
		goto ad
	}
	c = B
	h = s
	by = aH
	bz = aH
ae:
	dn = m.G1
	if dn == 2 {
		goto af
	}
	aI = aH
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aJ = by
	aK = bz
ai:
	dv = m.G1
	if dv == 0 {
		goto aj
	}
	aL = aJ
	al = aK
ak:
	dw = m.G1
	if dw == 0 {
		goto al
	}
	aM = aL
am:
	dA = m.G1
	bF = 0
	if base.B2i32(dA == bF)|base.B2i32(aI == bF) != 0 {
		goto an
	}
	aN = c
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
	j = aN
	t = aM
a:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	aO = t
ar:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aI == 1) != 0 {
		goto as
	}
	bK = j
at:
	dK = m.G1
	if dK != 0 {
		goto au
	}
	bL = bK ^ 1
av:
	S = bL
d:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dV = m.G1
	if dV == 1 {
		bb = n
		bc = aG
		bd = aA
		be = l
		bf = s
		bg = aB
		bh = C
		bi = aC
		bj = R
		bk = aD
		bl = aE
		bm = 0
		goto h
	}
	aQ = aP
	goto A
ad:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c = dj
	h = dm
	by = dk
	bz = dl
	goto ae
p:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bO
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bM
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	aP = 0
	goto i
af:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aI = dt
	goto ag
ah:
	aJ = 0
	aK = base.B2i32(c == h)
	goto ai
aj:
	if aK != 0 {
		S = aJ
		goto d
	}
	bA = 0
	bB = base.B2i32(c == bA)
	aL = bB
	al = bB | base.B2i32(c&3 != bA)
	goto ak
al:
	if al != 0 {
		j = c
		t = aL
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(bC&31 != 5)
	if bC&31 != 5 {
		j = c
		t = dx
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dy = *(*int32)(unsafe.Add(a, _consts[4]))
	if D != dy {
		j = c
		t = D
		goto a
	}
	if h == 0 {
		j = c
		t = D
		goto a
	}
	if h&3 != 0 {
		j = c
		t = D
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if dz&31 != 5 {
		j = c
		t = D
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bE = base.B2i32(bD != D)
	if bD != D {
		j = c
		t = bE
		goto a
	}
	aM = bE
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn7528(m, c, h)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bM = c
		bN = aM
		bO = 0
		goto p
	}
	aN = dB
	goto ao
ap:
	aP = aN
	goto i
aq:
	bG = -1
	if j == 10 {
		S = bG
		goto d
	}
	if h == 10 {
		S = bG
		goto d
	}
	bH = base.B2i32(j&255 == 14)
	if bH == 0 {
		goto ax
	}
ay:
	X = 1
	if h&255 == 14 {
		S = X
		goto d
	}
	if h == 0 {
		Y = X
		goto f
	}
	if h&3 != 0 {
		Y = X
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	if dG&31 == 20 {
		S = X
		goto d
	}
	Y = X
f:
	aO = Y
	goto ar
ax:
	if al != 0 {
		Y = bH
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	dF = base.B2i32(bI&31 != 20)
	if bI&31 != 20 {
		Y = dF
		goto f
	}
	goto ay
as:
	m.StepsLeft = b - 1
	dI = Fn3033(m, j, h)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dJ = m.G1
	if dJ == bJ {
		bM = j
		bN = aO
		bO = bJ
		goto p
	}
	bK = dI
	goto at
au:
	bL = aO
	goto av
aw:
	aP = S
	goto i
B:
	bP = aB
	bQ = aQ
	goto C
D:
	aR = p & 32768
	T = 5
	goto E
F:
	if aR != 0 {
		ba = T
		goto o
	}
	bR = 20
	bS = 15
	bT = int32(uint32(p)>>(uint(bR)%32)) & bS
	bU = int32(uint32(l)>>(uint(bR)%32)) & bS
	U = base.B2i32(bT != bU)
	aS = bT
	Z = bU
	goto G
H:
	if U != 0 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = aS
		goto c
	}
	bV = 16
	bW = 15
	an = int32(uint32(l)>>(uint(bV)%32)) & bW
	if an != int32(uint32(p)>>(uint(bV)%32))&bW {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = an
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if s != d1 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = an
		goto c
	}
	if E != 0 {
		goto az
	}
	bX = n + 1
	bY = base.B2i32(uint32(bX) < uint32(Z))
	if bY == 0 {
		goto aA
	}
	bZ = n<<3 + 12
	b0 = bY
	b1 = bX
	F = an
	goto I
az:
	m.StepsLeft = b
	return n
aA:
	m.StepsLeft = b
	return 4
K:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+aj))))
	ap = base.B2i32(d3 == ah)
	goto L
M:
	if ap != 0 {
		b3 = u + aj
		b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
		w = base.B2i32(b4 != B)
		x = b3
		r = b4
		goto N
	}
	at = v
	a6 = ap
	W = int32(uint32(v)>>20) & 15
	au = aU
	av = aV
	aw = ao
	goto n
O:
	if w == 0 {
		goto aB
	}
	if v&16777216 != 0 {
		goto aC
	}
	goto P
aB:
	o = v
	z = 1
	goto m
aC:
	o = v
	z = 0
	goto m
Q:
	aW = 0
	d7 = m.G1
	if d7 == 2 {
		goto aD
	}
	d = B
	i = r
	b5 = aW
	b6 = aW
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	aX = aW
aG:
	en = m.G1
	if en == 0 {
		goto aH
	}
	aY = b5
	aZ = b6
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	a0 = aY
	ar = aZ
aK:
	ep = m.G1
	if ep == 0 {
		goto aL
	}
	a1 = a0
aM:
	et = m.G1
	cc = 0
	if base.B2i32(et == cc)|base.B2i32(aX == cc) != 0 {
		goto aN
	}
	a2 = d
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
	k = a2
	y = a1
b:
	ex = m.G1
	if ex == 0 {
		goto aQ
	}
	a3 = y
aR:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aX == 1) != 0 {
		goto aS
	}
	ch = k
aT:
	eD = m.G1
	if eD != 0 {
		goto aU
	}
	ci = ch ^ 1
aV:
	V = ci
e:
	eE = m.G1
	if eE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = 1
	eO = m.G1
	if eO == cm {
		bb = u
		bc = v
		bd = w
		be = q
		bf = aT
		bg = x
		bh = r
		bi = T
		bj = ao
		bk = F
		bl = Z
		bm = cm
		goto h
	}
	a5 = a4
	goto R
aD:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d = ec
	i = ef
	b5 = ed
	b6 = ee
	goto aE
q:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cl
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ar
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	a4 = 0
	goto j
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aX = em
	goto aG
aH:
	aY = 0
	aZ = base.B2i32(d == i)
	goto aI
aJ:
	if aZ != 0 {
		V = aY
		goto e
	}
	b7 = 0
	b8 = base.B2i32(d == b7)
	a0 = b8
	ar = b8 | base.B2i32(d&3 != b7)
	goto aK
aL:
	if ar != 0 {
		k = d
		y = a0
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = base.B2i32(b9&31 != 5)
	if b9&31 != 5 {
		k = d
		y = eq
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, _consts[4]))
	if G != er {
		k = d
		y = G
		goto b
	}
	if i == 0 {
		k = d
		y = G
		goto b
	}
	if i&3 != 0 {
		k = d
		y = G
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if es&31 != 5 {
		k = d
		y = G
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cb = base.B2i32(ca != G)
	if ca != G {
		k = d
		y = cb
		goto b
	}
	a1 = cb
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn7528(m, d, i)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cj = d
		ck = a1
		cl = 0
		goto q
	}
	a2 = eu
	goto aO
aP:
	a4 = a2
	goto j
aQ:
	cd = -1
	if k == 10 {
		V = cd
		goto e
	}
	if i == 10 {
		V = cd
		goto e
	}
	ce = base.B2i32(k&255 == 14)
	if ce == 0 {
		goto aX
	}
aY:
	aa = 1
	if i&255 == 14 {
		V = aa
		goto e
	}
	if i == 0 {
		ab = aa
		goto g
	}
	if i&3 != 0 {
		ab = aa
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if ez&31 == 20 {
		V = aa
		goto e
	}
	ab = aa
g:
	a3 = ab
	goto aR
aX:
	if ar != 0 {
		ab = ce
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	ey = base.B2i32(cf&31 != 20)
	if cf&31 != 20 {
		ab = ey
		goto g
	}
	goto aY
aS:
	m.StepsLeft = b - 1
	eB = Fn3033(m, k, i)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eC = m.G1
	if eC == cg {
		cj = k
		ck = a3
		cl = cg
		goto q
	}
	ch = eB
	goto aT
aU:
	ci = a3
	goto aV
aW:
	a4 = V
	goto j
S:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	cn = eQ
	co = base.B2i32(a5 == 0)
	goto T
U:
	if o&32768 != 0 {
		ba = T
		goto o
	}
	ac = int32(uint32(o)>>20) & 15
	if Z != ac {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if F != int32(uint32(o)>>16)&15 {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if r != eS {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if z == 0 {
		at = o
		a6 = w
		W = ac
		au = x
		av = r
		aw = z
		goto n
	}
	m.StepsLeft = b
	return q
V:
	cp = u + 8
	ax = q + 1
	cq = base.B2i32(uint32(ax) < uint32(W))
	if uint32(ax) < uint32(W) {
		u = cp
		v = at
		b2 = cq
		q = ax
		aT = W
		aU = au
		aV = av
		ao = aw
		goto J
	}
	cr = cp
	cs = cq
	ct = ax
	goto W
X:
	m.StepsLeft = b
	return 4
Y:
	cu = 0
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	cv = cu
	cw = e
	ae = A
	ay = ah
	az = B
a0:
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	cx = e
a2:
	fd = m.G1
	if fd == 0 {
		goto a3
	}
	a7 = cv
	cC = cu
	af = cw
	cD = e
a4:
	fg = m.G1
	if fg == 0 {
		goto a5
	}
	a8 = a7
a6:
	fi = m.G1
	cF = 0
	if base.B2i32(fi == cF)|base.B2i32(cx == cF) != 0 {
		goto a7
	}
	cG = a8
a8:
	cH = cG
a9:
	fl = m.G1
	if fl == 0 {
		a9 = cH
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fv = m.G1
	if fv == 1 {
		bb = H
		bc = I
		bd = J
		be = K
		bf = L
		bg = N
		bh = O
		bi = T
		bj = P
		bk = Q
		bl = Z
		bm = 2
		goto h
	}
	cI = a9
	goto Z
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cv = e5
	cw = e4
	ae = e1
	ay = e2
	az = e3
	goto a0
ba:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = a8
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	a9 = 0
	goto k
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cx = fc
	goto a2
a3:
	cy = ae + 16
	fe = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fe ^ ay*16843009
	cA = 2139062143
	cB = int32(uint32(base.I32_ctz((cz&cA+cA|cz^-1)&-2139062144)) >> 3)
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	a7 = 4
	cC = base.B2i32(uint32(int32(uint32(ff)>>20)&15) <= uint32(cB))
	af = cB
	cD = cy
	goto a4
a5:
	if cC != 0 {
		cH = a7
		goto a9
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cD+af<<3+4)))
	cE = base.B2i32(fh != az)
	if cE == 0 {
		a9 = af
		goto k
	}
	a8 = cE
	goto a6
a7:
	m.StepsLeft = b - 1
	fj = Fn4629(m, ae, ay, az, af)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto ba
	}
	cG = fj
	goto a8
aa:
	m.StepsLeft = b
	return ba
}
func Fn4827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bm, bn, bo, bp, bq, v, br, bs, bt, bu, bv, au, c, d, f int32
	var av, bw, bx, by, bz, bA, bB, bC, h, bD, bE, aw, G, w, bF, ax int32
	var W, H, bG, ay, X, bH, az, bI, bJ, I, bK, J, bL, bM, bN, aA int32
	var bO, aB, g, bP, bQ, Y, aC, aD, bR, bS, Z, aE, aF, aa, bT, aG int32
	var aH, ab, bU, bV, bW, bX, bY, bZ, K, b0, b1, b2, b3, q, aI, aJ int32
	var ac, b4, b5, b6, b7, b8, b9, ca, aK, cb, cc, aL, ad, ae, cd, aM int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, L, co, cp, cq, cr, r int32
	var i, cs, ct, aN, af, aO, cu, cv, N, cw, aP, aQ, ag, cx, aR, cy int32
	var cz, cA, cB, cC, cD, cE, aS, cF, cG, cH, cI, cJ, cK, cL, aT, cM int32
	var cN, O, cO, aU, aV, cP, cQ, aW, cR, cS, cT, cU, cV, cW, aX, cX int32
	var cY, cZ, c0, c1, aY, c2, e, c3, aZ, c4, c5, a0, c6, x, c7, a1 int32
	var c8, ah, c9, da, db, dc, dd, ai, de, df, dg, P, a2, a3, dh, di int32
	var dj, dk, dl, dm, dn, a4, do, dp, a5, aj, a6, dq, dr, a7, Q, R int32
	var S, ds, a8, dt, du, y, dv, a9, dw, ak, dx, dy, dz, dA, dB, dC int32
	var al, dD, dE, dF, ba, dG, o, dH, T, dI, bb, bc, am, s, dJ, dK int32
	var dL, bd, be, t, bf, dM, dN, dO, p, dP, an, bg, bh, ao, ap, U int32
	var dQ, dR, z, A, B, dS, C, D, E, dT, dU, dV, aq, ar, as, dW int32
	var bi, bj, dX, dY, bk, V, bl, dZ, d0, at, d1, d2, d3, j, k, l int32
	var n, d4, d5, d6, d7, d8, d9, F, ea, eb, ec int32
	_ = ce
	u = 0
	bm = m.G1
	if bm == 2 {
		goto k
	}
	au = l0
	c = l1
	d = l2
	f = l3
	av = u
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	h = u
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	G = au
	w = av
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	H = G
r:
	bG = m.G1
	if H != 0 {
		goto s
	}
	ay = 1
t:
	X = 0
	bH = m.G1
	if base.B2i32(bH == X)|base.B2i32(h == X) != 0 {
		goto u
	}
	az = X
v:
	if az != 0 {
		goto w
	}
x:
	bJ = m.G1
	if bJ != 0 {
		goto y
	}
	I = base.B2i32(f == 1)
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	J = I
B:
	bL = m.G1
	if bL|J != 0 {
		goto C
	}
	g = f >> 1
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	ab = J
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	r = ab
	i = g
b:
	cs = m.G1
	if cs == 0 {
		goto I
	}
	N = r
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	ag = N
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	e = i
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	x = ag
P:
	c7 = m.G1
	if x != 0 {
		goto Q
	}
	a1 = 1
R:
	if a1 == 0 {
		am = x
		s = d
		goto e
	}
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	o = d
T:
	dH = m.G1
	if dH == 0 {
		goto U
	}
	bc = x
V:
	am = bc
	s = o
e:
	dJ = m.G1
	if dJ == 0 {
		goto W
	}
	be = am
	t = s
	bf = e
X:
	dM = m.G1
	if dM == 0 {
		goto Y
	}
	bg = be
	bh = bf
Z:
	ao = bg
	ap = t
	U = bh
aa:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	z = ao
	A = ap
	B = U
c:
	dS = m.G1
	if dS == 0 {
		goto ad
	}
	C = z
	D = A
	E = B
d:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	dV = m.G1
	if dV == 0 {
		goto ag
	}
	aq = C
	ar = D
	as = E
ah:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	dY = m.G1
	if dY == 0 {
		goto ak
	}
	bk = aq
	V = ar
	bl = as
al:
	dZ = m.G1
	if dZ == 0 {
		goto am
	}
	at = bk
an:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	d3 = m.G1
	if d3 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	au = br
	c = bv
	d = bs
	f = bt
	av = bu
	goto l
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = n
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = w
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	m.StepsLeft = b
	return 0
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	h = bC
	goto n
o:
	bE = m.G0
	aw = bE - 16
	m.G0 = aw
	G = base.B2i32(c == 0)
	w = aw
	goto p
q:
	if G != 0 {
		C = G
		D = d
		E = f
		goto d
	}
	ax = c & 3
	if ax != 0 {
		C = ax
		D = d
		E = f
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		C = W
		D = d
		E = f
		goto d
	}
	H = base.B2i32(W&16415 != 16389)
	goto r
s:
	ay = bG
	goto t
u:
	az = ay
	goto v
w:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = H
		k = d
		l = f
		n = 0
		goto a
	}
	goto x
y:
	I = H
	goto z
A:
	if I != 0 {
		r = I
		i = f
		goto b
	}
	J = base.B2i32(f&1 == 0)
	goto B
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto ar
	}
	aB = f
as:
	g = aB
	goto D
ar:
	m.StepsLeft = b - 1
	bN = Fn5792(m, f)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bO = m.G1
	if bO == aA {
		j = J
		k = d
		l = f
		n = aA
		goto a
	}
	aB = bN
	goto as
E:
	bQ = base.B2i32(g <= 0)
	if g <= 0 {
		r = bQ
		i = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&1015808 != 0 {
		r = Y
		i = g
		goto b
	}
	if Y&31 == 26 {
		Z = 12
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aD = 66584576
	if aC&aD != aD {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR+16))))
	Z = bS
f:
	aE = Z - 20
	aF = 39
	if uint32(aE) < uint32(aF) {
		goto au
	}
	aa = aF
av:
	bT = base.B2i32(uint32(g) <= uint32(int32(uint32(aa)>>3)))
	if uint32(g) <= uint32(int32(uint32(aa)>>3)) {
		r = bT
		i = g
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(33554431 < uint32(aG))
	if 33554431 < uint32(aG) {
		r = aH
		i = g
		goto b
	}
	ab = aH
	goto F
at:
	Z = int32(uint32(aC)>>17)&508 + 12
	goto f
au:
	aa = aE
	goto av
G:
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	q = c
	aI = u
	aJ = u
	ac = g
ax:
	b4 = m.G1
	if b4 == 2 {
		goto ay
	}
	aK = u
az:
	cb = m.G1
	if cb == 0 {
		goto aA
	}
	ad = aI
	ae = aJ
aB:
	cd = m.G1
	aM = 0
	if base.B2i32(cd == aM)|base.B2i32(aK == aM) != 0 {
		goto aC
	}
aD:
	cg = m.G1
	if cg == 0 {
		goto aE
	}
g:
	cr = m.G1
	if cr == 1 {
		j = ab
		k = d
		l = g
		n = 2
		goto a
	}
	goto H
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = b0
	aI = b3
	aJ = b2
	ac = b1
	goto ax
aF:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ad
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	goto g
ay:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aK = ca
	goto az
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if cc&16777216 != 0 {
		goto aG
	}
	aL = 17959920
aH:
	ad = q + 16
	ae = aL
	goto aB
aG:
	aL = 17959808
	goto aH
aC:
	m.StepsLeft = b - 1
	ce = Fn7340(m, ad, ae, ac)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aF
	}
	goto aD
aE:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ch | 32768
	goto g
I:
	ct = m.G0
	aN = 16
	af = ct - aN
	m.G0 = af
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aO
	cu = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	cv = Fn8479(m, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + aN
	N = base.B2i32(base.B2i32(cv != 0) == 0)
	goto J
K:
	if N != 0 {
		be = N
		t = d
		bf = i
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, _consts[41]))
	aQ = base.B2i32(d != aP)
	if d != aP {
		aq = aQ
		ar = d
		as = i
		goto ah
	}
	ag = aQ
	goto L
M:
	aR = 0
	cy = m.G1
	if cy == 2 {
		goto aI
	}
	aS = aR
aJ:
	cF = m.G1
	if cF == 2 {
		goto aK
	}
	aT = aR
aL:
	cM = m.G1
	if cM == 0 {
		goto aM
	}
	O = aS
aN:
	cO = m.G1
	aU = 0
	if base.B2i32(cO == aU)|base.B2i32(aT == aU) != 0 {
		goto aO
	}
	aW = O
aP:
	cR = m.G1
	if cR == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		j = ag
		k = d
		l = i
		n = 3
		goto a
	}
	e = aY
	goto N
aI:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto aJ
aR:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aV
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aX
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = O
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aX
	aY = 0
	goto h
aK:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aT = cL
	goto aL
aM:
	cN = *(*int32)(unsafe.Add(a, _consts[42]))
	O = cN
	goto aN
aO:
	aV = 0
	m.StepsLeft = b - 1
	cP = Fn6307(m, O, aV)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aR
	}
	aW = cP
	goto aP
aQ:
	aY = aW
	goto h
O:
	aZ = e + 20
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if c4&1 != 0 {
		goto aS
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = c5
aT:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	x = base.B2i32(c6<<30>>31&6 == 0)
	goto P
aS:
	a0 = aZ
	goto aT
Q:
	a1 = c7
	goto R
S:
	ah = 0
	c9 = m.G1
	if c9 == 2 {
		goto aU
	}
	P = e
	a2 = ah
	a3 = ah
aV:
	dh = m.G1
	if dh == 2 {
		goto aW
	}
	a4 = ah
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	Q = P
	R = a2
	S = a3
aZ:
	ds = m.G1
	a8 = 0
	if base.B2i32(ds == a8)|base.B2i32(a4 == a8) != 0 {
		goto a0
	}
	y = Q
a1:
	dv = m.G1
	if dv == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		j = x
		k = d
		l = e
		n = 4
		goto a
	}
	o = ba
	goto T
aU:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	df = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	P = de
	a2 = dg
	a3 = df
	goto aV
a3:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = R
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	ba = 0
	goto i
aW:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a4 = dn
	goto aX
aY:
	dp = m.G0
	a5 = 16
	aj = dp - a5
	m.G0 = aj
	a6 = P + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(P+a5))))
	if dq&1 == 0 {
		goto a4
	}
	a7 = a6
a5:
	Q = aj + 12
	R = aj
	S = a7
	goto aZ
a4:
	dr = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dr
	goto a5
a0:
	m.StepsLeft = b - 1
	dt = Fn6315(m, S, Q)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a3
	}
	y = dt
	goto a1
a2:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dw&2 != 0 {
		goto a6
	}
	if a9 != -1 {
		ak = y
		goto j
	}
a7:
	ak = y ^ -1
j:
	m.G0 = R + 16
	ba = ak
	goto i
a6:
	if y != a9 {
		goto a7
	}
	ak = y
	goto j
U:
	T = 3
	dI = base.B2i32(uint32(o+T) < uint32(T))
	if uint32(o+T) < uint32(T) {
		am = dI
		s = o
		goto e
	}
	bb = base.B2i32(o != 2)
	if o != 2 {
		bk = bb
		V = o
		bl = e
		goto al
	}
	bc = bb
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dK | 16384
	dL = base.B2i32(e == 0)
	if e == 0 {
		z = dL
		A = s
		B = e
		goto c
	}
	bd = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		ao = bd
		ap = s
		U = e
		goto aa
	}
	z = bd
	A = s
	B = e
	goto c
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dN & -16385
	dO = *(*int32)(unsafe.Add(a, _consts[41]))
	if dO == t {
		goto a8
	}
	p = t
a9:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	dP = base.B2i32(p == 0)
	if p == 0 {
		z = dP
		A = t
		B = p
		goto c
	}
	an = p & 3
	if an != 0 {
		z = an
		A = t
		B = p
		goto c
	}
	bg = an
	bh = p
	goto Z
a8:
	p = 2
	goto a9
ab:
	m.StepsLeft = b - 1
	Fn4361(m, c, U)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		j = ao
		k = ap
		l = U
		n = 5
		goto a
	}
	goto ac
ad:
	m.G0 = w + 16
	m.StepsLeft = b
	return c
ae:
	m.StepsLeft = b - 1
	Fn3997(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = C
		k = D
		l = E
		n = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bi = 1
	bj = 0
	m.StepsLeft = b - 1
	Fn8492(m, bi, bj, bj)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bi {
		j = aq
		k = ar
		l = as
		n = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(w))) = V ^ V>>31
	d0 = *(*int32)(unsafe.Add(a, _consts[43]))
	at = d0
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3887(m, at, 16966553, w)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = at
		k = V
		l = bl
		n = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cA, cB, cC, cD, cE, s, cF, cG, cH, cI, cJ, cK, cL, cM, p int32
	var d, T, be, bf, ay, az, aA, cN, cO, cP, cQ, cR, cS, cT, f, cU int32
	var cV, bg, U, c, cW, bh, cX, cY, bi, aB, bj, cZ, c0, V, H, I int32
	var W, c1, bk, c2, bl, aC, c3, c4, c5, c6, c7, bm, c8, c9, C, bn int32
	var da, db, dc, dd, de, df, dg, aD, dh, bo, X, bp, di, Y, dj, bq int32
	var dk, dl, aE, dm, J, br, dn, do, aF, dp, dq, bs, dr, bt, ds, bu int32
	var bv, bw, dt, du, dv, dw, dx, dy, bx, dz, dA, dB, aG, dC, Z, dD int32
	var aH, q, aa, dE, by, ab, ac, bz, bA, bB, bC, K, ad, ae, af, ag int32
	var dF, aI, dG, dH, ah, aJ, bD, aK, e, dI, dJ, bE, aL, bF, dK, dL int32
	var ai, dM, dN, aM, bG, dO, bH, dP, dQ, aj, bI, bJ, dR, bK, ak, aN int32
	var dS, aO, dT, dU, dV, dW, dX, D, dY, dZ, d0, d1, d2, d3, al, aP int32
	var aQ, aR, aS, bL, d4, d5, d6, d7, d8, d9, ea, bM, eb, ec, aT, ed int32
	var bN, ee, ef, bO, eg, eh, ei, ej, ek, el, em, E, en, eo, ep, bP int32
	var eq, aU, er, r, bQ, es, bR, bS, L, t, am, et, aV, N, eu, bT int32
	var ev, ew, ex, ey, ez, eA, eB, u, eC, eD, eE, eF, eG, eH, eI, bU int32
	var eJ, bV, eK, eL, eM, bW, eN, eO, bX, bY, eP, eQ, eR, eS, eT, eU int32
	var bZ, eV, eW, eX, eY, eZ, b0, e0, an, e1, b1, e2, b2, aW, e3, aX int32
	var ao, b3, e4, ap, aY, aZ, e5, a0, e6, e7, e8, e9, fa, b4, fb, fc int32
	var aq, b5, fd, fe, ff, fg, fh, fi, fj, b6, fk, b7, A, b8, fl, fm int32
	var fn, b9, fo, fp, a1, fq, ca, fr, fs, ft, fu, fv, fw, fx, cb, fy int32
	var fz, fA, cc, fB, cd, fC, fD, ce, a2, v, g, fE, cf, cg, a3, fF int32
	var fG, fH, a4, fI, O, ar, as, fJ, ch, P, w, x, fK, at, fL, fM int32
	var fN, ci, cj, y, au, Q, fO, fP, R, fQ, ck, fR, fS, fT, a5, fU int32
	var cl, fV, av, fW, fX, fY, cm, fZ, cn, co, cp, cq, cr, S, f0, aw int32
	var f1, f2, f3, a6, f4, f5, f6, f7, f8, F, f9, ga, gb, gc, gd, ge int32
	var a7, a8, a9, ax, cs, ct, gf, gg, gh, gi, gj, gk, gl, cu, gm, gn int32
	var ba, cv, bb, bc, gp, cw, gq, gr, cx, gs, gt, gu, gv, gw, gx, gy int32
	var G, gz, gA, gB, cy, gC, cz, bd, gD, h, i, j, k, l, n, o int32
	var gE, gF, gG, gH, gI, gJ, z, gK, gL, gM int32
	B = 0
	cA = m.G1
	if cA == 2 {
		goto p
	}
	p = l0
	d = l1
	T = l2
	be = B
	bf = B
	ay = B
	az = B
	aA = B
q:
	cN = m.G1
	if cN == 2 {
		goto r
	}
	f = B
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	U = be
	c = bf
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	V = U
	H = ay
	I = az
	W = aA
w:
	c1 = m.G1
	if I != 0 {
		goto x
	}
	bk = 1
y:
	if bk == 0 {
		q = V
		aa = W
		goto e
	}
	c2 = m.G1
	bl = 0
	if base.B2i32(c2 == bl)|base.B2i32(f == bl) != 0 {
		goto z
	}
	Z = W
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
	q = V
	aa = Z
e:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	bA = p
	bB = H
	bC = I
D:
	K = bA
	ad = q
	ae = bB
	af = bC
	ag = aa
f:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	dH = m.G1
	if dH == 0 {
		goto G
	}
	ah = K
	aJ = ad
	bD = ae
	aK = af
	e = ag
H:
	dI = m.G1
	if dI == 0 {
		goto I
	}
	ai = bD
J:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	ak = aJ
	aN = ai
L:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	aU = ak
N:
	er = m.G1
	if er == 0 {
		bd = aU
		goto g
	}
	r = aU
	bQ = aN
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	L = ah
	t = bQ
	am = aK
Q:
	et = m.G1
	if et == 0 {
		goto R
	}
	N = am
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	an = L
U:
	e1 = m.G1
	if e1 == 0 {
		goto V
	}
	b2 = an
	aW = N
W:
	e3 = m.G1
	if e3 == 0 {
		goto X
	}
	ap = b2
	aY = t
	aZ = aW
Y:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 4) != 0 {
		goto Z
	}
	cd = ap
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	ce = aY
ac:
	a2 = cd
	v = ce
	g = aZ
h:
	fE = m.G1
	if fE == 0 {
		goto ad
	}
	a3 = a2
ae:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	a4 = a3
ag:
	fI = m.G1
	if fI == 0 {
		P = a4
		w = v
		x = g
		goto b
	}
	O = a4
	ar = v
	as = g
c:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	ch = O
ai:
	P = ch
	w = ar
	x = as
b:
	fK = m.G1
	if fK == 0 {
		goto aj
	}
	at = P
ak:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
	y = at
	au = d
	Q = r
ao:
	fO = m.G1
	if fO == 0 {
		goto ap
	}
	R = au
aq:
	fQ = m.G1
	if R != 0 {
		goto ar
	}
	ck = 1
as:
	if ck != 0 {
		goto at
	}
	cl = R
au:
	fV = m.G1
	if fV != 0 {
		goto av
	}
	av = c + 28
aw:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
	cm = av
ay:
	fZ = m.G1
	if fZ == 0 {
		goto az
	}
	cp = cm
	cq = Q
aA:
	cr = cp
	S = cq
aB:
	f0 = m.G1
	if f0 == 0 {
		goto aC
	}
	aw = cr
aD:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
aF:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 10) != 0 {
		goto aG
	}
	cz = S
aH:
	bd = cz
g:
	gD = m.G1
	if gD == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = cF
	d = cM
	T = cG
	be = cH
	bf = cI
	ay = cJ
	az = cK
	aA = cL
	goto q
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = o
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 32
	m.StepsLeft = b
	return 0
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	f = cT
	goto s
t:
	cV = m.G0
	bg = cV - 32
	m.G0 = bg
	U = base.B2i32(p <= 0)
	c = bg
	goto u
v:
	if U != 0 {
		K = p
		ad = U
		ae = ay
		af = az
		ag = aA
		goto f
	}
	bh = 2
	cX = *(*int32)(unsafe.Add(a, uint32(p<<(uint(bh)%32)+d-4)))
	cY = m.G0
	bi = 16
	aB = cY - bi
	m.G0 = aB
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bj
	cZ = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	c0 = Fn8478(m, cZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bi
	V = p
	H = cX
	I = base.B2i32(c0 == 0)
	W = bh
	goto w
x:
	bk = c1
	goto y
z:
	aC = 0
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	C = H
	bn = aC
aK:
	da = m.G1
	if da == 2 {
		goto aL
	}
	aD = aC
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	X = bn
	bp = aC
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
	Y = X
aQ:
	dj = m.G1
	bq = 0
	if base.B2i32(dj == bq)|base.B2i32(aD == bq) != 0 {
		goto aR
	}
	aE = C
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	J = aE
	br = Y
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
	aF = br
aW:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aD == 1) != 0 {
		goto aX
	}
	bt = J
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dC = m.G1
	if dC == 1 {
		h = p
		i = d
		j = V
		k = H
		l = I
		n = W
		o = 0
		goto a
	}
	Z = aG
	goto A
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	C = c8
	bn = c9
	goto aK
i:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	aG = 0
	goto d
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aD = dg
	goto aM
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	X = bo
	bp = bo & 32768
	goto aO
aP:
	if bp != 0 {
		J = C
		br = X
		goto aU
	}
	Y = int32(uint32(X)>>16) & 15
	goto aQ
aR:
	m.StepsLeft = b - 1
	dk = Fn4637(m, C, Y)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		bu = C
		bv = Y
		bw = 0
		goto i
	}
	aE = dk
	goto aS
aT:
	aG = aE
	goto d
aV:
	do = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aF = do
	goto aW
aX:
	m.StepsLeft = b - 1
	dq = Fn4637(m, J, aF)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dr = m.G1
	if dr == bs {
		bu = J
		bv = aF
		bw = bs
		goto i
	}
	bt = dq
	goto aY
aZ:
	aG = bt
	goto d
B:
	aH = p - 1
	if aH != 0 {
		q = aH
		aa = Z
		goto e
	}
	K = 0
	ad = aH
	ae = H
	af = I
	ag = Z
	goto f
C:
	by = 1
	if uint32(by) < uint32(q) {
		goto a0
	}
	ab = by
a1:
	ac = base.B2i32(uint32(ab) < uint32(q))
	bz = base.B2i32(ab+ac == q)
	if ab+ac == q {
		ah = p
		aJ = q
		bD = bz
		aK = ac
		e = aa
		goto H
	}
	bA = q
	bB = bz
	bC = ac
	goto D
a0:
	ab = 2
	goto a1
E:
	aI = 1
	m.StepsLeft = b - 1
	Fn8492(m, K, aI, 3)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == aI {
		h = K
		i = d
		j = ad
		k = ae
		l = af
		n = ag
		o = aI
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dJ = m.G0
	bE = 16
	aL = dJ - bE
	m.G0 = aL
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bF
	dK = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	m.StepsLeft = b - 1
	dL = Fn8479(m, dK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + bE
	ai = base.B2i32(dL != 0)
	goto J
K:
	if ai != 0 {
		r = aJ
		bQ = ai
		goto O
	}
	dN = m.G0
	aM = dN - 16
	m.G0 = aM
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bG
	dO = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	bH = Fn8496(m, dO)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto a2
	}
	aj = 0
a3:
	m.G0 = aM + 16
	bI = 0
	bJ = base.B2i32(aj&1 == bI)
	if bJ == bI {
		goto a4
	}
	m.StepsLeft = b - 1
	dR = Fn7835(m, aj)
	a = m.M
	b = m.StepsLeft
	bK = dR
a5:
	ak = bK
	aN = bJ
	goto L
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+32)))
	aj = dQ
	goto a3
a4:
	bK = aj<<8 | 14
	goto a5
M:
	aO = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	al = T
	aP = ak
	aQ = ah
	aR = d
	aS = aO
	bL = aO
a7:
	d4 = m.G1
	if d4 == 2 {
		goto a8
	}
	bM = aO
a9:
	eb = m.G1
	if eb == 0 {
		goto ba
	}
	aT = bL
bb:
	ed = m.G1
	bN = 0
	if base.B2i32(ed == bN)|base.B2i32(bM == bN) != 0 {
		goto bc
	}
	bO = al
bd:
	eg = m.G1
	if eg == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eq = m.G1
	if eq == 1 {
		h = ah
		i = d
		j = ak
		k = aN
		l = aK
		n = e
		o = 2
		goto a
	}
	aU = bP
	goto N
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	al = dY
	aP = dZ
	aQ = d0
	aR = d1
	aS = d2
	bL = d3
	goto a7
bf:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(E))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aT
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bP = 0
	goto j
a8:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bM = ea
	goto a9
ba:
	m.StepsLeft = b - 1
	ec = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	aT = ec
	goto bb
bc:
	m.StepsLeft = b - 1
	ee = Fn3737(m, al, aP, aQ, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bf
	}
	bO = ee
	goto bd
be:
	bP = bO
	goto j
P:
	bR = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = 2
	L = bS
	t = bR
	am = base.B2i32(r != bS)
	goto Q
R:
	if am != 0 {
		b2 = L
		aW = am
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aV == 2 {
		O = L
		ar = t
		as = aV
		goto c
	}
	N = aV
	goto S
T:
	bT = 0
	ev = m.G1
	if ev == 2 {
		goto bg
	}
	u = N
bh:
	eC = m.G1
	if eC == 2 {
		goto bi
	}
	bU = bT
bj:
	eJ = m.G1
	if eJ != 0 {
		goto bk
	}
	bV = base.B2i32(u == 0)
bl:
	eK = m.G1
	if eK == 0 {
		goto bm
	}
bn:
	eM = m.G1
	bW = 0
	if base.B2i32(eM == bW)|base.B2i32(bU == bW) != 0 {
		goto bo
	}
	bX = u
bp:
	bY = bX
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		h = L
		i = d
		j = r
		k = t
		l = N
		n = e
		o = 3
		goto a
	}
	an = b0
	goto U
bg:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	u = eB
	goto bh
bs:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bZ
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = u
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bZ
	b0 = 0
	goto k
bi:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bU = eI
	goto bj
bk:
	bV = bT
	goto bl
bm:
	if bV != 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if eL&31 == 5 {
		bY = u
		goto bq
	}
l:
	goto bn
bo:
	m.StepsLeft = b - 1
	eN = Fn5987(m, u, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	bX = eN
	goto bp
br:
	b0 = bY
	goto k
V:
	if an != 2 {
		O = an
		ar = t
		as = N
		goto c
	}
	b1 = d + 4
	e2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a2 = b1
	v = t
	g = e2
	goto h
X:
	if uint32(r) < 3 {
		O = t
		ar = t
		as = aW
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	ao = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	e4 = base.B2i32(aX == ao)
	if aX == ao {
		a2 = e4
		v = ao
		g = b3
		goto h
	}
	ap = c + 16
	aY = ao
	aZ = b3
	goto Y
Z:
	a0 = 0
	e6 = m.G1
	if e6 == 2 {
		goto bt
	}
	aq = ap
	b5 = a0
bu:
	fd = m.G1
	if fd == 2 {
		goto bv
	}
	b6 = a0
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
	A = b5
	b8 = a0
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
bA:
	fn = m.G1
	b9 = 0
	if base.B2i32(fn == b9)|base.B2i32(b6 == b9) != 0 {
		goto bB
	}
	a1 = A
bC:
	fq = m.G1
	if fq == 0 {
		goto bD
	}
bE:
	ca = a1
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fB = m.G1
	if fB == 1 {
		h = ap
		i = d
		j = r
		k = aY
		l = aZ
		n = e
		o = 4
		goto a
	}
	cd = cc
	goto aa
bt:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(b4)))
	fc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aq = fb
	b5 = fc
	goto bu
bH:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aq
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = A
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	cc = 0
	goto m
bv:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b6 = fj
	goto bw
bx:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = b7
	b8 = base.B2i32(b7 == 0)
	goto by
bz:
	if b8 != 0 {
		goto n
	}
	if A&3 != 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if fm&31 == 5 {
		ca = A
		goto bF
	}
n:
	goto bA
bB:
	m.StepsLeft = b - 1
	fo = Fn5985(m, A, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bH
	}
	a1 = fo
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	goto bE
bG:
	cc = ca
	goto m
ab:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = fD
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g == 2 {
		P = -1
		w = v
		x = g
		goto b
	}
	cf = 0
	cg = base.B2i32(g&1 == cf)
	if cg != cf {
		a3 = cg
		goto ae
	}
	P = g >> 1
	w = v
	x = g
	goto b
af:
	m.StepsLeft = b - 1
	fG = Fn5792(m, g)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = a3
		i = d
		j = r
		k = v
		l = g
		n = e
		o = 5
		goto a
	}
	a4 = fG
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	ch = -1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	at = c + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5133(m, T, r, d, e, at)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = at
		i = d
		j = r
		k = w
		l = x
		n = e
		o = 6
		goto a
	}
	goto am
an:
	ci = 2
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cj == ci {
		bd = ci
		goto g
	}
	y = cj
	au = base.B2i32(e == 2)
	Q = 0
	goto ao
ap:
	if au != 0 {
		cr = au
		S = Q
		goto aB
	}
	fP = *(*int32)(unsafe.Add(a, _consts[45]))
	R = fP
	goto aq
ar:
	ck = fQ
	goto as
at:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 7) != 0 {
		goto bI
	}
	a5 = R
bJ:
	fU = m.G1
	if fU == 0 {
		goto bK
	}
bL:
	cl = a5
	goto au
bI:
	m.StepsLeft = b - 1
	fS = Fn7829(m, 16832952, 5)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = y
		i = R
		j = Q
		k = w
		l = x
		n = e
		o = 7
		goto a
	}
	a5 = fS
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, _consts[45])) = a5
	goto bL
av:
	av = cl
	goto aw
ax:
	m.StepsLeft = b - 1
	fX = Fn3371(m, e, 18725280, -2, av)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		h = y
		i = av
		j = Q
		k = w
		l = x
		n = e
		o = 8
		goto a
	}
	cm = fX
	goto ay
az:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = base.B2i32(cn != 10)
	cp = co
	cq = co & base.B2i32(cn&-3 != 0)
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	aw = c + 4
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5134(m, aw, y)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = y
		i = aw
		j = S
		k = w
		l = x
		n = e
		o = 9
		goto a
	}
	goto aF
aG:
	a6 = 0
	f4 = m.G1
	if f4 == 2 {
		goto bM
	}
	a7 = 2908
	a8 = c
	a9 = 2909
	ax = y
	cs = a6
	ct = a6
bN:
	gf = m.G1
	if gf == 2 {
		goto bO
	}
	cu = a6
bP:
	gm = m.G1
	if gm == 0 {
		goto bQ
	}
	bb = cs
	bc = ct
bR:
	gp = m.G1
	cw = 0
	if base.B2i32(gp == cw)|base.B2i32(cu == cw) != 0 {
		goto bS
	}
	cx = ax
bT:
	gs = m.G1
	if gs == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gC = m.G1
	if gC == 1 {
		h = y
		i = aw
		j = S
		k = w
		l = x
		n = e
		o = 10
		goto a
	}
	cz = cy
	goto aH
bM:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	ga = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a7 = f9
	a8 = ga
	a9 = gb
	ax = gc
	cs = ge
	ct = gd
	goto bN
bV:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bb
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 24
	cy = 0
	goto o
bO:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cu = gl
	goto bP
bQ:
	gn = m.G0
	ba = gn - 16
	m.G0 = ba
	cv = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cv
	bb = cv
	bc = ba
	goto bR
bS:
	m.StepsLeft = b - 1
	gq = Fn4043(m, bb, a7, a8, a9, ax)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bV
	}
	cx = gq
	goto bT
bU:
	m.G0 = bc + 16
	cy = cx
	goto o
aI:
	m.G0 = c + 32
	m.StepsLeft = b
	return bd
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cr, cs, ct, cu, cv, g, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, t, u, K, aa, bj, bk, x, aG, bl, ab, y, cH, cI, cJ int32
	var cK, cL, cM, cN, f, cO, cP, bm, bn, ac, h, ad, cQ, cR, N, ae int32
	var bo, bp, af, aH, ag, aI, A, c, ah, cS, ai, bq, aJ, aK, aj, cT int32
	var br, cU, cV, bs, ak, C, d, cW, al, cX, aL, cY, cZ, c0, c1, c2 int32
	var bt, c3, c4, am, bu, c5, c6, c7, c8, c9, da, db, bv, dc, bw, D int32
	var bx, dd, de, df, by, dg, dh, aM, di, bz, dj, dk, dl, dm, dn, do int32
	var dp, bA, dq, dr, ds, bB, bC, dt, bD, du, dv, an, dw, dx, dy, bE int32
	var dz, bF, bG, aN, dA, dB, dC, aO, dD, ao, dE, bH, e, bI, bJ, v int32
	var ap, dF, dG, bK, aP, E, dH, bL, dI, dJ, aQ, bM, dK, bN, dL, dM int32
	var bO, O, dN, dO, dP, dQ, dR, dS, aq, dT, dU, dV, dW, ar, aR, aS int32
	var aT, dX, dY, dZ, d0, d1, d2, d3, d4, bP, bQ, d5, d6, bR, d7, d8 int32
	var d9, ea, eb, ec, ed, as, ee, ef, eg, bS, eh, aU, ei, aV, at, ej int32
	var ek, el, bT, bU, i, em, bV, au, L, en, bW, eo, bX, av, ep, aW int32
	var eq, er, es, et, eu, aX, ev, ew, ex, aY, z, bY, ey, ez, eA, eB int32
	var eC, eD, eE, aZ, eF, eG, a0, bZ, aw, eH, eI, eJ, b0, eK, eL, a1 int32
	var eM, ax, eN, eO, b1, eP, b2, eQ, b3, b4, eR, eS, eT, eU, eV, eW int32
	var a2, eX, eY, eZ, b5, e0, b6, e1, ay, b7, b8, b9, az, a3, F, G int32
	var e2, e3, a4, aA, ca, cb, cc, cd, a5, P, e4, a6, e5, e6, e7, e8 int32
	var e9, a7, fa, fb, fc, Q, ce, cf, fd, fe, ff, fg, fh, fi, fj, cg int32
	var fk, ch, fl, aB, aC, fm, ci, a8, fn, fo, H, fp, a9, cj, fq, ck int32
	var cl, fr, fs, ft, fu, fv, fw, ba, fx, fy, fz, cm, fA, aD, fB, B int32
	var I, R, J, fC, fD, cn, co, bb, fE, fF, fG, fH, fI, cp, aE, S int32
	var T, U, fJ, fK, fL, aF, fM, cq, V, W, X, Y, Z, fN, fO, bc int32
	var bd, be, bf, bg, bh, bi, fP, fQ, fR, j, k, l, n, o, p, q int32
	var r, fS, fT, fU, fV, fW, fX, s, fY, fZ, f0 int32
	w = 0
	cr = m.G1
	if cr == 2 {
		goto o
	}
	t = l0
	u = l1
	K = l2
	aa = w
	bj = w
	bk = w
	x = w
	aG = w
	bl = w
	ab = w
	y = w
p:
	cH = m.G1
	if cH == 2 {
		goto q
	}
	f = w
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	ac = bj
	h = bk
	ad = bl
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	ag = aa
	aI = ac
	A = aG
	c = ad
	ah = ab
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	aK = ag
	aj = aI
x:
	cT = m.G1
	br = 0
	if base.B2i32(cT == br)|base.B2i32(f == br) != 0 {
		goto y
	}
	bs = ah
z:
	ak = aK
	C = aj
	d = bs
d:
	cW = m.G1
	if cW == 0 {
		goto A
	}
	al = ak
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	bD = al
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	an = bD
F:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bE = an
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	bG = bE
J:
	aN = bG
K:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	aO = aN
M:
	dD = m.G1
	if dD != 0 {
		goto N
	}
	ao = base.B2i32(aO == 0)
O:
	dE = m.G1
	if dE == 0 {
		goto P
	}
	bH = x
	e = A
Q:
	bI = ao
	bJ = C
	v = bH
	ap = y
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto S
	}
	aP = bI
	E = bJ
T:
	dH = m.G1
	if dH == 0 {
		goto U
	}
	O = aP
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	aU = E
X:
	ei = m.G1
	if ei == 0 {
		bU = O
		i = aU
		goto Y
	}
	aV = O
	at = aU
Z:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	bT = at
ab:
	bU = aV
	i = bT
Y:
	em = m.G1
	if em == 0 {
		goto ac
	}
	au = bU
	L = ap
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	av = L
af:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	b6 = au
ah:
	e1 = m.G1
	if e1 == 0 {
		goto ai
	}
	b8 = b6
	b9 = i
aj:
	az = b8
	a3 = b9
	F = v
	G = av
ak:
	e2 = m.G1
	if e2 == 0 {
		goto al
	}
	a5 = az
	P = a3
am:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aD = a5
ao:
	fB = m.G1
	if fB == 0 {
		goto ap
	}
	B = aD
	I = P
	R = F
	J = G
b:
	fC = m.G1
	if fC == 0 {
		goto aq
	}
	bb = R
ar:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	fG = m.G1
	if fG == 0 {
		goto au
	}
	cp = bb
av:
	aE = B
	S = I
	T = cp
	U = J
e:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	aF = aE
ax:
	fM = m.G1
	if aF != 0 {
		goto ay
	}
	cq = 1
az:
	if cq == 0 {
		bI = aF
		bJ = S
		v = T
		ap = U
		goto R
	}
	V = aF
	W = S
	X = T
	Y = e
	Z = U
c:
	fN = m.G1
	if fN == 0 {
		goto aA
	}
	bc = V
	bd = W
	be = X
	bf = Y
	bg = c
	bh = d
	bi = Z
f:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
aC:
	fR = m.G1
	if fR == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 44
	cv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = cw
	u = cG
	K = cx
	aa = cy
	bj = cz
	bk = cA
	x = cB
	aG = cC
	bl = cD
	ab = cE
	y = cF
	goto p
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = r
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 44
	m.StepsLeft = b
	return 0
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	f = cN
	goto r
s:
	cP = m.G0
	bm = cP - 16
	m.G0 = bm
	bn = 0
	ac = bn
	h = bm
	ad = base.B2i32(t < bn)
	goto t
u:
	if ad != 0 {
		bc = aa
		bd = ac
		be = x
		bf = aG
		bg = ad
		bh = ab
		bi = y
		goto f
	}
	if t <= 0 {
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	N = 1
	ae = cR
aF:
	if uint32(t) <= uint32(N) {
		goto aG
	}
	bo = 2
	bp = *(*int32)(unsafe.Add(a, uint32(N<<(uint(bo)%32)+u)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bp
	af = N + 1
	aH = base.B2i32(bp == bo)
aH:
	if t != af {
		bc = aa
		bd = af
		be = x
		bf = aH
		bg = ae
		bh = ab
		bi = y
		goto f
	}
	ag = base.B2i32(ae == 2)
	aI = af
	A = aH
	c = ae
	ah = 0
	goto v
aE:
	N = ac
	ae = 2
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	af = N
	aH = 1
	goto aH
w:
	if ag != 0 {
		ak = ag
		C = aI
		d = ah
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = 0
	aJ = base.B2i32(ai&1 == bq)
	if aJ != bq {
		aK = aJ
		aj = ai
		goto x
	}
	ak = aJ
	C = ai
	d = ai >> 1
	goto d
y:
	m.StepsLeft = b - 1
	cU = Fn5792(m, aj)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = aK
		k = aj
		l = x
		n = A
		o = c
		p = ah
		q = y
		r = 0
		goto a
	}
	bs = cU
	goto z
A:
	if A != 0 {
		aN = ak
		goto K
	}
	al = h + 12
	goto B
C:
	aL = 0
	cY = m.G1
	if cY == 2 {
		goto aI
	}
	am = al
	bu = aL
aJ:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	bv = aL
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	D = bu
	bx = aL
aN:
	dd = m.G1
	if dd == 0 {
		goto aO
	}
aP:
	df = m.G1
	by = 0
	if base.B2i32(df == by)|base.B2i32(bv == by) != 0 {
		goto aQ
	}
	aM = D
aR:
	di = m.G1
	if di == 0 {
		goto aS
	}
aT:
	bz = aM
aU:
	dj = m.G1
	if dj == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = 1
	dt = m.G1
	if dt == bC {
		j = al
		k = C
		l = x
		n = A
		o = c
		p = d
		q = y
		r = bC
		goto a
	}
	bD = bB
	goto D
aI:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	am = c3
	bu = c4
	goto aJ
aW:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = am
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = D
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bB = 0
	goto g
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bv = db
	goto aL
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bw
	bx = base.B2i32(bw == 0)
	goto aN
aO:
	if bx != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if de&31 == 5 {
		bz = D
		goto aU
	}
h:
	goto aP
aQ:
	m.StepsLeft = b - 1
	dg = Fn5985(m, D, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aW
	}
	aM = dg
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(am))) = aM
	goto aT
aV:
	bB = bz
	goto g
E:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = dv
	goto F
G:
	m.StepsLeft = b - 1
	dx = Fn7418(m, an, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = an
		k = C
		l = x
		n = A
		o = c
		p = d
		q = y
		r = 2
		goto a
	}
	bE = dx
	goto H
I:
	bF = u + 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = 2
	bG = bF
	goto J
L:
	m.StepsLeft = b - 1
	dB = Fn4984(m, K)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = aN
		k = C
		l = x
		n = A
		o = c
		p = d
		q = y
		r = 3
		goto a
	}
	aO = dB
	goto M
N:
	ao = aO
	goto O
P:
	if ao != 0 {
		V = ao
		W = C
		X = x
		Y = A
		Z = y
		goto c
	}
	bH = c
	e = K + 20
	goto Q
S:
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	aP = base.B2i32(bK == 0)
	E = bK
	goto T
U:
	if aP != 0 {
		goto i
	}
	if E&3 != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	dI = base.B2i32(bL&31 == 11)
	if bL&31 == 11 {
		aV = dI
		at = E
		goto Z
	}
i:
	dJ = m.G0
	aQ = dJ - 16
	m.G0 = aQ
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bM
	dK = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.StepsLeft = b - 1
	bN = Fn8496(m, dK)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto aX
	}
	bO = 0
aY:
	m.G0 = aQ + 16
	O = bO
	goto V
aX:
	dL = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+32)))
	bO = dM
	goto aY
W:
	dO = m.G1
	if dO == 2 {
		goto aZ
	}
	ar = E
	aR = O
	aS = t
	aT = u
a0:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto a1
	}
	bP = 0
a2:
	if base.B2i32(dX == 0)|base.B2i32(bP == 0) != 0 {
		goto a3
	}
	bR = ar
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		j = O
		k = E
		l = v
		n = e
		o = c
		p = d
		q = ap
		r = 4
		goto a
	}
	aU = bS
	goto X
aZ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	dU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = dT
	aR = dU
	aS = dV
	aT = dW
	goto a0
a6:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bQ
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aT
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bS = 0
	goto j
a1:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bP = d4
	goto a2
a3:
	bQ = 0
	m.StepsLeft = b - 1
	d5 = Fn8540(m, ar, aR, aS, aT, bQ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a6
	}
	bR = d5
	goto a4
a5:
	bS = bR
	goto j
aa:
	m.StepsLeft = b - 1
	ek = Fn5041(m, t, u, at)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = aV
		k = at
		l = v
		n = e
		o = c
		p = d
		q = ap
		r = 5
		goto a
	}
	bT = ek
	goto ab
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = bV
	L = base.B2i32(bV == 2)
	goto ad
ae:
	if L == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	eo = base.B2i32(i == 2)
	if i == 2 {
		B = c
		I = i
		R = eo
		J = L
		goto b
	}
	bX = base.B2i32(c != 2)
	if c != 2 {
		az = c
		a3 = bX
		F = c
		G = L
		goto ak
	}
	B = c
	I = bX
	R = c
	J = L
	goto b
a8:
	av = bW
	goto af
a7:
	bW = base.B2i32(i != 2)
	if i != 2 {
		goto a8
	}
	B = v
	I = i
	R = v
	J = bW
	goto b
ag:
	aW = 0
	eq = m.G1
	if eq == 2 {
		goto a9
	}
	aY = au
	z = i
	bY = aW
ba:
	ey = m.G1
	if ey == 2 {
		goto bb
	}
	aZ = aW
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	bZ = aW
	aw = bY
be:
	eH = m.G1
	if eH == 0 {
		goto bf
	}
bg:
	eJ = m.G1
	b0 = 0
	if base.B2i32(eJ == b0)|base.B2i32(aZ == b0) != 0 {
		goto bh
	}
	a1 = z
bi:
	eM = m.G1
	if eM == 0 {
		goto bj
	}
bk:
	ax = a1
bl:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aZ == 1) != 0 {
		goto bm
	}
	b2 = ax
bn:
	eQ = m.G1
	if eQ == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		j = au
		k = i
		l = v
		n = e
		o = c
		p = d
		q = av
		r = 6
		goto a
	}
	b6 = b5
	goto ah
a9:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	ew = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = ev
	z = ew
	bY = ex
	goto ba
l:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = b4
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aw
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	b5 = 0
	goto k
bb:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	aZ = eE
	goto bc
bd:
	eG = m.G0
	a0 = eG - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = z
	bZ = base.B2i32(z == 0)
	aw = a0
	goto be
bf:
	if bZ != 0 {
		goto m
	}
	if z&3 != 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	if eI&31 == 5 {
		ax = z
		goto bl
	}
m:
	goto bg
bh:
	m.StepsLeft = b - 1
	eK = Fn5985(m, z, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		b3 = z
		b4 = 0
		goto l
	}
	a1 = eK
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a1
	goto bk
bm:
	m.StepsLeft = b - 1
	eO = Fn7523(m, aY, ax)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eP = m.G1
	if eP == b1 {
		b3 = ax
		b4 = b1
		goto l
	}
	b2 = eO
	goto bn
bo:
	m.G0 = aw + 16
	b5 = b2
	goto k
ai:
	ay = 2
	b7 = base.B2i32(v == ay)
	if v == ay {
		B = ay
		I = b7
		R = v
		J = av
		goto b
	}
	b8 = ay
	b9 = b7
	goto aj
al:
	if t <= 0 {
		V = az
		W = a3
		X = F
		Y = e
		Z = G
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e3+12)))
	if d <= a4 {
		V = az
		W = a4
		X = F
		Y = e
		Z = G
		goto c
	}
	aA = d - a4
	ca = 0
	cb = base.B2i32(aA+1073741824 < ca)
	if cb != ca {
		a5 = cb
		P = aA
		goto am
	}
	cc = 1
	cd = aA<<(uint(cc)%32) | cc
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	aE = cd
	S = aA
	T = F
	U = G
	goto e
an:
	a6 = 0
	e5 = m.G1
	if e5 == 2 {
		goto bp
	}
	Q = P
	ce = a6
	cf = a6
bq:
	fd = m.G1
	if fd == 2 {
		goto br
	}
	cg = a6
bs:
	fk = m.G1
	if fk == 0 {
		goto bt
	}
	aB = ce
	aC = cf
bu:
	fm = m.G1
	ci = 0
	if base.B2i32(fm == ci)|base.B2i32(cg == ci) != 0 {
		goto bv
	}
	H = aB
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fA = m.G1
	if fA == 1 {
		j = a5
		k = P
		l = F
		n = e
		o = c
		p = d
		q = G
		r = 7
		goto a
	}
	aD = cm
	goto ao
bp:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 12
	e9 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(a7)))
	fb = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	Q = fa
	ce = fb
	cf = fc
	goto bq
by:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = aC
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	cm = 0
	goto n
br:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cg = fj
	goto bs
bt:
	ch = Q >> 31
	fl = *(*int32)(unsafe.Add(a, _consts[46]))
	aB = fl
	aC = ch ^ Q - ch
	goto bu
bv:
	a8 = 1
	m.StepsLeft = b - 1
	fn = Fn3147(m, aB, a8, a8)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == a8 {
		goto by
	}
	H = fn
	goto bw
bx:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9&16384 != 0 {
		goto bz
	}
	fq = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aC
	ck = a9
	cl = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cl
	if Q < 0 {
		goto bB
	}
bC:
	cm = H
	goto n
bz:
	cj = a9&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	ck = cj
	cl = aC
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(H))) = ck & -8193
	goto bC
ap:
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	aE = aD
	S = P
	T = F
	U = G
	goto e
aq:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fD+41))))
	co = base.B2i32(cn == 255)
	if cn == 255 {
		V = B
		W = I
		X = co
		Y = e
		Z = J
		goto c
	}
	bb = co
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4987(m, K)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = B
		k = I
		l = bb
		n = e
		o = c
		p = d
		q = J
		r = 8
		goto a
	}
	goto at
au:
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(fH+41))) = uint8(fI)
	cp = B
	goto av
aw:
	m.StepsLeft = b - 1
	fK = Fn4984(m, K)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		j = aE
		k = S
		l = T
		n = e
		o = c
		p = d
		q = U
		r = 9
		goto a
	}
	aF = fK
	goto ax
ay:
	cq = fM
	goto az
aA:
	fO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	m.StepsLeft = b
	return fO
aB:
	m.StepsLeft = b - 1
	Fn8492(m, t, 0, 2)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = bc
		k = bd
		l = be
		n = bf
		o = bg
		p = bh
		q = bi
		r = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5171(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cG, cH, cI, cJ, cK, e, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, g, bo, bp, bq, ao, T, U, V, br, W, X, Y int32
	var Z, cY, cZ, c0, c1, c2, c3, c4, h, c5, c6, bs, bt, bu, I, ap int32
	var c, aS, c7, bv, c8, c9, aq, y, da, bw, bx, db, dc, dd, de, df int32
	var by, dg, dh, ar, bz, di, aT, dj, dk, dl, dm, dn, do, dp, dq, bA int32
	var dr, ds, aU, dt, du, dv, bB, dw, dx, dy, dz, dA, dB, bC, dC, dD int32
	var dE, bD, dF, aa, dG, ab, dH, as, dI, dJ, bE, dK, bF, dL, dM, bG int32
	var at, dN, bH, aV, bI, bJ, au, av, aW, dO, ac, dP, dQ, dR, dS, dT int32
	var J, dU, dV, dW, dX, dY, dZ, aw, ax, ay, az, K, bK, d0, d1, d2 int32
	var d3, d4, d5, d6, aX, d7, d8, bL, z, bM, d9, bN, aY, ea, bO, eb int32
	var ec, aZ, ed, a0, ee, ef, bP, eg, bQ, a1, eh, bR, bS, ei, ej, ek int32
	var el, em, en, L, eo, ep, eq, bT, er, bU, bV, aA, aB, i, es, et int32
	var bW, ad, ae, af, ag, eu, A, B, C, D, E, bX, bY, bZ, a2, ah int32
	var ev, ew, ex, ey, aC, aD, aE, ez, aF, eA, eB, eC, eD, eE, ai, eF int32
	var eG, eH, eI, eJ, a3, a4, aj, b0, b1, eK, eL, eM, eN, eO, eP, eQ int32
	var b2, eR, eS, b3, N, b4, a5, eT, aG, eU, b5, eV, eW, a6, eX, eY int32
	var b6, a7, eZ, e0, e1, e2, e3, e4, e5, ak, e6, e7, e8, b7, e9, O int32
	var fa, fb, fc, fd, fe, ff, fg, P, j, k, l, fh, b8, fi, fj, fk int32
	var fl, fm, fn, fo, fp, aH, fq, fr, fs, ft, fu, fv, fw, fx, b9, fy int32
	var fz, ca, fA, fB, fC, fD, fE, fF, fG, cb, fH, fI, fJ, fK, fL, cc int32
	var fM, a8, fN, cd, a9, fO, ce, fP, fQ, fR, fS, fT, cf, fU, fV, aI int32
	var cg, fW, ba, fX, fY, fZ, f0, f1, f2, f3, f4, ch, f5, f6, bb, f7 int32
	var f8, f9, ci, ga, gb, gc, gd, ge, gf, cj, gg, gh, gi, ck, gj, al int32
	var gk, am, gl, aJ, gm, gn, gp, cl, gq, gr, cm, gs, bc, cn, co, aK int32
	var aL, gt, an, gu, gv, gw, gx, gy, Q, gz, gA, gB, gC, gD, gE, aM int32
	var aN, aO, aP, R, cp, gF, gG, gH, gI, gJ, gK, gL, bd, gM, gN, cq int32
	var F, cr, gO, cs, be, gP, ct, gQ, gR, bf, gS, bg, gT, gU, cu, gV int32
	var cv, bh, gW, cw, cx, gX, gY, gZ, g0, g1, g2, S, g3, g4, g5, cy int32
	var g6, cz, cA, G, g7, bi, bj, aQ, g8, cB, bk, cC, g9, aR, ha, bl int32
	var bm, hb, bn, hc, cD, H, hd, n, o, p, q, r, s, t, u, v int32
	var w, x, he, hf, hg, hh, hi, hj, f, hk, hl, hm int32
	var cE, hn, cF, ho int64
	d = 0
	cG = m.G1
	if cG == 2 {
		goto r
	}
	g = l0
	bo = d
	bp = d
	bq = d
	ao = d
	T = d
	U = d
	V = d
	br = d
	W = d
	X = d
	Y = d
	Z = d
s:
	cY = m.G1
	if cY == 2 {
		goto t
	}
	h = d
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	I = bo
	ap = bp
	c = bq
	aS = br
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	aq = ap
	y = ao
y:
	da = m.G1
	bw = 0
	if base.B2i32(da == bw)|base.B2i32(h == bw) != 0 {
		goto z
	}
	aa = aq
A:
	dG = m.G1
	if dG != 0 {
		goto B
	}
	ab = base.B2i32(aa == 2)
C:
	dH = m.G1
	if dH == 0 {
		goto D
	}
	as = I
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bF = as
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	at = bF
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	au = aa
	av = y
	aW = ab
K:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	bU = au
M:
	bV = at
	aA = av
	aB = aW
	i = bU
N:
	es = m.G1
	if es == 0 {
		goto O
	}
	ad = bV
	ae = i
	af = aA
	ag = aB
c:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
Q:
	bX = ad
	bY = ae
	bZ = af
	a2 = ag
	ah = U
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = m.G1
	if ev == 0 {
		goto S
	}
	aC = bX
	aD = bY
	aE = bZ
T:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	O = aD
V:
	fa = m.G1
	if fa == 0 {
		goto W
	}
	P = aC
	j = O
	k = aE
	l = a2
X:
	fh = m.G1
	if l != 0 {
		goto Y
	}
	b8 = 1
Z:
	if b8 != 0 {
		goto aa
	}
	a9 = ah
ab:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	al = P
ad:
	gk = m.G1
	if gk != 0 {
		goto ae
	}
	am = base.B2i32(al == 2)
af:
	gl = m.G1
	if gl == 0 {
		goto ag
	}
	aJ = al
ah:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	cl = aJ
aj:
	gq = m.G1
	if gq == 0 {
		goto ak
	}
	cm = cl
al:
	gs = m.G1
	if gs == 0 {
		goto am
	}
	aK = cm
	aL = j
an:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cz = aK
ap:
	cA = aL
	G = cz
aq:
	g7 = m.G1
	if g7 == 0 {
		goto ar
	}
	bj = G
	aQ = cA
d:
	g8 = m.G1
	if k != 0 {
		goto as
	}
	cB = 1
at:
	if cB == 0 {
		bl = aQ
		bm = k
		goto e
	}
	bk = bj
	cC = aQ
au:
	g9 = m.G1
	if g9 == 0 {
		goto av
	}
	bl = cC
	bm = k
e:
	hb = m.G1
	if hb == 0 {
		goto aw
	}
ax:
	bn = bl
f:
	hc = m.G1
	if hc != 0 {
		goto ay
	}
	cD = -1
az:
	H = cD
b:
	hd = m.G1
	if hd == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 52
	cK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cL
	bo = cX
	bp = cM
	bq = cN
	ao = cO
	T = cP
	U = cQ
	V = cR
	br = cS
	W = cT
	X = cU
	Y = cV
	Z = cW
	goto s
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = x
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 52
	m.StepsLeft = b
	return 0
t:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	h = c4
	goto u
v:
	c6 = m.G0
	bs = c6 - 4112
	m.G0 = bs
	bt = g + 24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	I = bu
	ap = base.B2i32(bu == 0)
	c = bs
	aS = bt
	goto w
x:
	if ap != 0 {
		ad = I
		ae = ap
		af = ao
		ag = T
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bv != 0 {
		ad = I
		ae = bv
		af = ao
		ag = T
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = c9
	y = c8
	goto y
z:
	bx = 0
	db = m.G1
	if db == 2 {
		goto aB
	}
	ar = aq
	bz = bx
aC:
	di = m.G1
	if di != 0 {
		goto aD
	}
	aT = 2
aE:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	bA = bx
aG:
	if base.B2i32(dj == 0)|base.B2i32(bA == 0) != 0 {
		goto aH
	}
	aU = ar
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dF = m.G1
	if dF == 1 {
		n = I
		o = aq
		p = y
		q = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 0
		goto a
	}
	aa = bD
	goto A
aK:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aT
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bD = 0
	goto g
aB:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	dh = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ar = dg
	bz = dh
	goto aC
aD:
	aT = bz
	goto aE
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bA = dq
	goto aG
aH:
	m.StepsLeft = b - 1
	dr = Fn3915(m, ar, 18080544)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aK
	}
	aU = dr
	goto aI
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if du != 0 {
		goto aL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bB = dv
aM:
	bD = bB
	goto g
aL:
	bB = aT
	goto aM
B:
	ab = T
	goto C
D:
	if ab != 0 {
		at = I
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	as = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	dJ = Fn7995(m, 2939, as)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dK = m.G1
	if dK == bE {
		n = as
		o = aa
		p = y
		q = ab
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = bE
		goto a
	}
	bF = dJ
	goto G
H:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = dM & -3
	bV = bG
	aA = y
	aB = ab
	i = base.B2i32(bG != 0)
	goto N
J:
	bH = -1
	aV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bI = base.B2i32(aV != bH)
	if bI != 0 {
		bJ = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
		au = aV + bJ
		av = c + 12
		aW = bI
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	H = bH
	goto b
L:
	ac = 0
	dP = m.G1
	if dP == 2 {
		goto aN
	}
	aw = au
	ax = ac
	ay = av
	az = ac
	K = at
	bK = ac
aO:
	d0 = m.G1
	if d0 == 2 {
		goto aP
	}
	aX = ac
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	z = bK
	bM = ac
aS:
	d9 = m.G1
	if d9 == 0 {
		goto aT
	}
	aY = K
aU:
	ea = m.G1
	bO = 0
	if base.B2i32(ea == bO)|base.B2i32(aX == bO) != 0 {
		goto aV
	}
	aZ = aY
aW:
	ed = m.G1
	if ed == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aX:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aX == 1) != 0 {
		goto aY
	}
	bQ = a0
aZ:
	a1 = bQ
h:
	eh = m.G1
	if eh == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	er = m.G1
	if er == 1 {
		n = at
		o = au
		p = av
		q = aW
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 2
		goto a
	}
	bU = bT
	goto M
aN:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	dV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aw = dU
	ax = dV
	ay = dW
	az = dX
	K = dY
	bK = dZ
	goto aO
j:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bS
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 24
	bT = 0
	goto i
aP:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aX = d6
	goto aQ
aR:
	d8 = m.G0
	bL = d8 - 16
	m.G0 = bL
	z = bL
	bM = base.B2i32(K == 0)
	goto aS
aT:
	if bM != 0 {
		a0 = K
		goto aX
	}
	cE = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cE)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hn = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hn
		bN = base.I32_wrap_i64(cE) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bN
		aY = bN
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	a1 = -1
	goto h
aV:
	m.StepsLeft = b - 1
	eb = Fn9577(m, aw, ax, ay, az, z)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bR = aY
		bS = 0
		goto j
	}
	aZ = eb
	goto aW
aY:
	m.StepsLeft = b - 1
	ef = Fn9577(m, aw, ax, ay, az, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eg = m.G1
	if eg == bP {
		bR = a0
		bS = bP
		goto j
	}
	bQ = ef
	goto aZ
a0:
	m.G0 = z + 16
	bT = a1
	goto i
O:
	et = base.B2i32(0 < i)
	if 0 < i {
		ad = et
		ae = i
		af = aA
		ag = aB
		goto c
	}
	bW = i + 1
	switch bW {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bW
		ae = i
		af = aA
		ag = aB
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 73
	bn = i
	goto f
P:
	A = g + 16
	B = g + 20
	C = g + 12
	D = g + 8
	E = g + 4
	goto Q
S:
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = ey
	aD = ew
	aE = ex
	goto T
U:
	aF = 0
	eA = m.G1
	if eA == 2 {
		goto a1
	}
	a3 = aC
	a4 = aD
	aj = aE
	b0 = aF
	b1 = aF
a2:
	eK = m.G1
	if eK == 2 {
		goto a3
	}
	b2 = aF
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	N = b0
	b4 = aF
	a5 = b1
a6:
	eT = m.G1
	if eT == 0 {
		goto a7
	}
	aG = a5
a8:
	eU = m.G1
	b5 = 0
	if base.B2i32(eU == b5)|base.B2i32(b2 == b5) != 0 {
		goto a9
	}
	a6 = aj
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	b6 = aG
bc:
	a7 = b6
k:
	eZ = m.G1
	if eZ == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e9 = m.G1
	if e9 == 1 {
		n = aC
		o = aD
		p = aE
		q = a2
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 3
		goto a
	}
	O = b7
	goto V
a1:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 20
	eE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	a3 = eF
	a4 = eG
	aj = eH
	b0 = eJ
	b1 = eI
	goto a2
be:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = N
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 20
	b7 = 0
	goto l
a3:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	b2 = eQ
	goto a4
a5:
	eS = m.G0
	b3 = eS - 16
	m.G0 = b3
	N = b3
	b4 = base.B2i32(0 <= aj)
	a5 = -1
	goto a6
a7:
	if b4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
		aG = N + 12
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	a7 = a5
	goto k
a9:
	m.StepsLeft = b - 1
	eV = Fn9602(m, a3, a4, aj, aG)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto be
	}
	a6 = eV
	goto ba
bb:
	if a6 == 0 {
		eY = *(*int32)(unsafe.Add(a, uint32(N)+12))
		b6 = eY
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = a6
	a7 = -1
	goto k
bd:
	m.G0 = N + 16
	b7 = a7
	goto l
W:
	if 0 <= O {
		H = O
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if fb != 0 {
		H = O
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, _consts[33]))
	if fc != 6 {
		H = O
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	fe = *(*int32)(unsafe.Add(a, _consts[33]))
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	P = fg
	j = fd
	k = fe
	l = ff
	goto X
Y:
	b8 = fh
	goto Z
aa:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 4) != 0 {
		goto bf
	}
	a8 = ah
bg:
	fN = m.G1
	if a8 != 0 {
		goto bh
	}
	cd = 1
bi:
	if cd == 0 {
		bn = j
		goto f
	}
	a9 = a8
	goto ab
bf:
	fj = m.G1
	if fj == 2 {
		goto bj
	}
	aH = P
bk:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bl
	}
	b9 = 0
bm:
	if base.B2i32(fq == 0)|base.B2i32(b9 == 0) != 0 {
		goto bn
	}
	ca = aH
bo:
	fA = m.G1
	if fA == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fM = m.G1
	if fM == 1 {
		n = P
		o = j
		p = k
		q = l
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 4
		goto a
	}
	a8 = cc
	goto bg
bj:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aH = fp
	goto bk
bq:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + cb
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aH
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + cb
	cc = 0
	goto m
bl:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	b9 = fx
	goto bm
bn:
	m.StepsLeft = b - 1
	fy = Fn3915(m, aH, 18080544)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bq
	}
	ca = fy
	goto bo
bp:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ca+136))))
	cc = fB
	goto m
bh:
	cd = fN
	goto bi
ac:
	ce = 0
	fP = m.G1
	if fP == 2 {
		goto br
	}
	aI = P
	cg = ce
bs:
	fW = m.G1
	if fW != 0 {
		goto bt
	}
	ba = 2
bu:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bv
	}
	ch = ce
bw:
	if base.B2i32(fX == 0)|base.B2i32(ch == 0) != 0 {
		goto bx
	}
	bb = aI
by:
	f7 = m.G1
	if f7 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		n = P
		o = j
		p = k
		q = l
		r = a9
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 5
		goto a
	}
	al = ck
	goto ad
bA:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aI
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ba
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	ck = 0
	goto n
br:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cf)))
	fV = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aI = fU
	cg = fV
	goto bs
bt:
	ba = cg
	goto bu
bv:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ch = f4
	goto bw
bx:
	m.StepsLeft = b - 1
	f5 = Fn3915(m, aI, 18080544)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bA
	}
	bb = f5
	goto by
bz:
	f8 = *(*int32)(unsafe.Add(a, uint32(bb+248)))
	if f8 != 0 {
		goto bB
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bb+244)))
	ci = f9
bC:
	ck = ci
	goto n
bB:
	ci = ba
	goto bC
ae:
	am = a9
	goto af
ag:
	if am != 0 {
		cm = al
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	aJ = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	gn = Fn7995(m, 2939, aJ)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		n = aJ
		o = j
		p = k
		q = l
		r = am
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 6
		goto a
	}
	cl = gn
	goto aj
ak:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cA = j
	G = base.B2i32(gr&-3 != 0)
	goto aq
am:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cn = base.B2i32(bc != -1)
	if cn != 0 {
		co = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
		aK = bc + co
		aL = c + 12
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	bj = -1
	aQ = cn
	goto d
ao:
	an = 0
	gu = m.G1
	if gu == 2 {
		goto bD
	}
	aM = aK
	aN = an
	aO = aL
	aP = an
	R = l
	cp = an
bE:
	gF = m.G1
	if gF == 2 {
		goto bF
	}
	bd = an
bG:
	gM = m.G1
	if gM == 0 {
		goto bH
	}
	F = cp
	cr = an
bI:
	gO = m.G1
	if gO == 0 {
		goto bJ
	}
	be = R
bK:
	gP = m.G1
	ct = 0
	if base.B2i32(gP == ct)|base.B2i32(bd == ct) != 0 {
		goto bL
	}
	bf = be
bM:
	gS = m.G1
	if gS == 0 {
		bh = bf
		goto o
	}
	bg = bf
bN:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(bd == 1) != 0 {
		goto bO
	}
	cv = bg
bP:
	bh = cv
o:
	gW = m.G1
	if gW == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g6 = m.G1
	if g6 == 1 {
		n = aK
		o = aL
		p = k
		q = l
		r = am
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 7
		goto a
	}
	cz = cy
	goto ap
bD:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 24
	gy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	gA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gz
	aN = gA
	aO = gB
	aP = gC
	R = gD
	cp = gE
	goto bE
q:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cx
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cy = 0
	goto p
bF:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bd = gL
	goto bG
bH:
	gN = m.G0
	cq = gN - 16
	m.G0 = cq
	F = cq
	cr = base.B2i32(R == 0)
	goto bI
bJ:
	if cr != 0 {
		bg = R
		goto bN
	}
	cF = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cF)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		ho = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = ho
		cs = base.I32_wrap_i64(cF) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = cs
		be = cs
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	bh = -1
	goto o
bL:
	m.StepsLeft = b - 1
	gQ = Fn9577(m, aM, aN, aO, aP, F)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cw = be
		cx = 0
		goto q
	}
	bf = gQ
	goto bM
bO:
	m.StepsLeft = b - 1
	gU = Fn9577(m, aM, aN, aO, aP, 0)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gV = m.G1
	if gV == cu {
		cw = bg
		cx = cu
		goto q
	}
	cv = gU
	goto bP
bQ:
	m.G0 = F + 16
	cy = bh
	goto p
ar:
	bi = base.B2i32(0 < G)
	if 0 < G {
		bk = G
		cC = bi
		goto au
	}
	if G != 0 {
		bj = G
		aQ = bi
		goto d
	}
	bl = bi
	bm = 73
	goto e
as:
	cB = g8
	goto at
av:
	aR = -1
	ha = base.B2i32(bk != aR)
	if bk != aR {
		bX = ha
		bY = aR
		bZ = k
		a2 = l
		ah = am
		goto R
	}
	H = aR
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[33])) = bm
	goto ax
ay:
	cD = bn
	goto az
aA:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn5174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, g, bn, bo, bp, al, T, U, V, bq, W, X, Y int32
	var Z, cX, cY, cZ, c0, c1, c2, c3, h, c4, c5, br, bs, bt, I, am int32
	var c, aS, c6, bu, c7, c8, an, y, c9, bv, bw, da, db, dc, dd, de int32
	var bx, df, dg, ao, by, dh, aT, di, dj, dk, dl, dm, dn, do, dp, bz int32
	var dq, dr, aU, ds, dt, du, bA, dv, dw, dx, dy, dz, dA, bB, dB, dC int32
	var dD, bC, dE, aa, dF, ab, dG, ap, dH, dI, bD, dJ, bE, dK, dL, bF int32
	var aq, dM, bG, aV, bH, bI, ar, as, aW, dN, ac, dO, dP, dQ, dR, dS int32
	var J, dT, dU, dV, dW, dX, dY, at, au, av, aw, K, bJ, dZ, d0, d1 int32
	var d2, d3, d4, d5, aX, d6, d7, bK, z, bL, d8, bM, aY, d9, bN, ea int32
	var eb, aZ, ec, a0, ed, ee, bO, ef, bP, a1, eg, bQ, bR, eh, ei, ej int32
	var ek, el, em, L, en, eo, ep, bS, eq, bT, bU, ax, ay, i, er, es int32
	var bV, ad, ae, af, ag, et, A, B, C, D, E, bW, bX, bY, a2, ah int32
	var eu, ev, ew, ex, az, aA, aB, ey, bZ, ez, eA, eB, eC, eD, aC, eE int32
	var eF, eG, eH, a3, a4, a5, b0, eI, eJ, eK, eL, eM, eN, eO, b1, eP int32
	var eQ, N, a6, aD, aE, eR, b2, b3, eS, eT, aF, eU, b4, eV, b5, eW int32
	var eX, eY, eZ, e0, e1, aG, e2, e3, e4, b6, e5, O, e6, e7, e8, e9 int32
	var fa, fb, fc, P, j, k, l, fd, b7, fe, ff, fg, fh, fi, fj, fk int32
	var fl, aH, fm, fn, fo, fp, fq, fr, fs, ft, b8, fu, fv, b9, fw, fx int32
	var fy, fz, fA, fB, fC, ca, fD, fE, fF, fG, fH, cb, fI, a7, fJ, cc int32
	var a8, fK, cd, fL, fM, fN, fO, fP, ce, fQ, fR, aI, cf, fS, a9, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, cg, f1, f2, ba, f3, f4, f5, ch, f6 int32
	var f7, f8, f9, ga, gb, ci, gc, gd, ge, cj, gf, ai, gg, aj, gh, aJ int32
	var gi, gj, gk, ck, gl, gm, cl, gn, bb, cm, cn, aK, aL, gp, ak, gq int32
	var gr, gs, gt, gu, Q, gv, gw, gx, gy, gz, gA, aM, aN, aO, aP, R int32
	var co, gB, gC, gD, gE, gF, gG, gH, bc, gI, gJ, cp, F, cq, gK, cr int32
	var bd, gL, cs, gM, gN, be, gO, bf, gP, gQ, ct, gR, cu, bg, gS, cv int32
	var cw, gT, gU, gV, gW, gX, gY, S, gZ, g0, g1, cx, g2, cy, cz, G int32
	var g3, bh, bi, aQ, g4, cA, bj, cB, g5, aR, g6, bk, bl, g7, bm, g8 int32
	var cC, H, g9, n, o, p, q, r, s, t, u, v, w, x, ha, hb int32
	var hc, hd, he, hf, f, hg, hh, hi int32
	var cD, hj, cE, hk int64
	d = 0
	cF = m.G1
	if cF == 2 {
		goto q
	}
	g = l0
	bn = d
	bo = d
	bp = d
	al = d
	T = d
	U = d
	V = d
	bq = d
	W = d
	X = d
	Y = d
	Z = d
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	h = d
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	I = bn
	am = bo
	c = bp
	aS = bq
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	an = am
	y = al
x:
	c9 = m.G1
	bv = 0
	if base.B2i32(c9 == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	aa = an
z:
	dF = m.G1
	if dF != 0 {
		goto A
	}
	ab = base.B2i32(aa == 2)
B:
	dG = m.G1
	if dG == 0 {
		goto C
	}
	ap = I
D:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bE = ap
F:
	dK = m.G1
	if dK == 0 {
		goto G
	}
	aq = bE
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	ar = aa
	as = y
	aW = ab
J:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	bT = ar
L:
	bU = aq
	ax = as
	ay = aW
	i = bT
M:
	er = m.G1
	if er == 0 {
		goto N
	}
	ad = bU
	ae = i
	af = ax
	ag = ay
c:
	et = m.G1
	if et == 0 {
		goto O
	}
	A = V
	B = W
	C = X
	D = Y
	E = Z
P:
	bW = ad
	bX = ae
	bY = af
	a2 = ag
	ah = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G1
	if eu == 0 {
		goto R
	}
	az = bW
	aA = bX
	aB = bY
S:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	O = aA
U:
	e6 = m.G1
	if e6 == 0 {
		goto V
	}
	P = az
	j = O
	k = aB
	l = a2
W:
	fd = m.G1
	if l != 0 {
		goto X
	}
	b7 = 1
Y:
	if b7 != 0 {
		goto Z
	}
	a8 = ah
aa:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
	ai = P
ac:
	gg = m.G1
	if gg != 0 {
		goto ad
	}
	aj = base.B2i32(ai == 2)
ae:
	gh = m.G1
	if gh == 0 {
		goto af
	}
	aJ = ai
ag:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	ck = aJ
ai:
	gl = m.G1
	if gl == 0 {
		goto aj
	}
	cl = ck
ak:
	gn = m.G1
	if gn == 0 {
		goto al
	}
	aK = cl
	aL = j
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	cy = aK
ao:
	cz = aL
	G = cy
ap:
	g3 = m.G1
	if g3 == 0 {
		goto aq
	}
	bi = G
	aQ = cz
d:
	g4 = m.G1
	if k != 0 {
		goto ar
	}
	cA = 1
as:
	if cA == 0 {
		bk = aQ
		bl = k
		goto e
	}
	bj = bi
	cB = aQ
at:
	g5 = m.G1
	if g5 == 0 {
		goto au
	}
	bk = cB
	bl = k
e:
	g7 = m.G1
	if g7 == 0 {
		goto av
	}
aw:
	bm = bk
f:
	g8 = m.G1
	if g8 != 0 {
		goto ax
	}
	cC = -1
ay:
	H = cC
b:
	g9 = m.G1
	if g9 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 52
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = cK
	bn = cW
	bo = cL
	bp = cM
	al = cN
	T = cO
	U = cP
	V = cQ
	bq = cR
	W = cS
	X = cT
	Y = cU
	Z = cV
	goto r
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = x
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 52
	m.StepsLeft = b
	return 0
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h = c3
	goto t
u:
	c5 = m.G0
	br = c5 - 4112
	m.G0 = br
	bs = g + 24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	am = base.B2i32(bt == 0)
	c = br
	aS = bs
	goto v
w:
	if am != 0 {
		ad = I
		ae = am
		af = al
		ag = T
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu != 0 {
		ad = I
		ae = bu
		af = al
		ag = T
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	an = c8
	y = c7
	goto x
y:
	bw = 0
	da = m.G1
	if da == 2 {
		goto aA
	}
	ao = an
	by = bw
aB:
	dh = m.G1
	if dh != 0 {
		goto aC
	}
	aT = 2
aD:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aE
	}
	bz = bw
aF:
	if base.B2i32(di == 0)|base.B2i32(bz == 0) != 0 {
		goto aG
	}
	aU = ao
aH:
	ds = m.G1
	if ds == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		n = I
		o = an
		p = y
		q = T
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 0
		goto a
	}
	aa = bC
	goto z
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bC = 0
	goto g
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	dg = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ao = df
	by = dg
	goto aB
aC:
	aT = by
	goto aD
aE:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bz = dp
	goto aF
aG:
	m.StepsLeft = b - 1
	dq = Fn3915(m, ao, 18080544)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aJ
	}
	aU = dq
	goto aH
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(aU+248)))
	if dt != 0 {
		goto aK
	}
	du = *(*int32)(unsafe.Add(a, uint32(aU+244)))
	bA = du
aL:
	bC = bA
	goto g
aK:
	bA = aT
	goto aL
A:
	ab = T
	goto B
C:
	if ab != 0 {
		aq = I
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	ap = c + 12
	goto D
E:
	m.StepsLeft = b - 1
	dI = Fn7995(m, 2939, ap)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dJ = m.G1
	if dJ == bD {
		n = ap
		o = aa
		p = y
		q = ab
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = bD
		goto a
	}
	bE = dI
	goto F
G:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bF = dL & -3
	bU = bF
	ax = y
	ay = ab
	i = base.B2i32(bF != 0)
	goto M
I:
	bG = -1
	aV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bH = base.B2i32(aV != bG)
	if bH != 0 {
		bI = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
		ar = aV + bI
		as = c + 12
		aW = bH
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	H = bG
	goto b
K:
	ac = 0
	dO = m.G1
	if dO == 2 {
		goto aM
	}
	at = ar
	au = as
	av = ac
	aw = ac
	K = aq
	bJ = ac
aN:
	dZ = m.G1
	if dZ == 2 {
		goto aO
	}
	aX = ac
aP:
	d6 = m.G1
	if d6 == 0 {
		goto aQ
	}
	z = bJ
	bL = ac
aR:
	d8 = m.G1
	if d8 == 0 {
		goto aS
	}
	aY = K
aT:
	d9 = m.G1
	bN = 0
	if base.B2i32(d9 == bN)|base.B2i32(aX == bN) != 0 {
		goto aU
	}
	aZ = aY
aV:
	ec = m.G1
	if ec == 0 {
		a1 = aZ
		goto h
	}
	a0 = aZ
aW:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aX == 1) != 0 {
		goto aX
	}
	bP = a0
aY:
	a1 = bP
h:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		n = aq
		o = ar
		p = as
		q = aW
		r = U
		s = V
		t = W
		u = X
		v = Y
		w = Z
		x = 2
		goto a
	}
	bT = bS
	goto L
aM:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	dU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(J)+20))
	at = dT
	au = dU
	av = dV
	aw = dW
	K = dX
	bJ = dY
	goto aN
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bS = 0
	goto i
aO:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aX = d5
	goto aP
aQ:
	d7 = m.G0
	bK = d7 - 16
	m.G0 = bK
	z = bK
	bL = base.B2i32(K == 0)
	goto aR
aS:
	if bL != 0 {
		a0 = K
		goto aW
	}
	cD = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if !(1000000 <= uint64(cD)) {
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
		hj = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(z))) = hj
		bM = base.I32_wrap_i64(cD) * 1000
		*(*int32)(unsafe.Add(a, uint32(z)+8)) = bM
		aY = bM
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	a1 = -1
	goto h
aU:
	m.StepsLeft = b - 1
	ea = Fn9577(m, at, au, av, aw, z)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bQ = aY
		bR = 0
		goto j
	}
	aZ = ea
	goto aV
aX:
	m.StepsLeft = b - 1
	ee = Fn9577(m, at, au, av, aw, 0)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ef = m.G1
	if ef == bO {
		bQ = a0
		bR = bO
		goto j
	}
	bP = ee
	goto aY
aZ:
	m.G0 = z + 16
	bS = a1
	goto i
N:
	es = base.B2i32(0 < i)
	if 0 < i {
		ad = es
		ae = i
		af = ax
		ag = ay
		goto c
	}
	bV = i + 1
	switch bV {
	case 0:
		H = i
		goto b
	case 1:
	default:
		ad = bV
		ae = i
		af = ax
		ag = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 73
	bm = i
	goto f
O:
	A = g + 20
	B = g + 16
	C = g + 12
	D = g + 8
	E = g + 4
	goto P
R:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	ew = *(*int32)(unsafe.Add(a, uint32(A)))
	ex = *(*int32)(unsafe.Add(a, uint32(C)))
	az = ex
	aA = ev
	aB = ew
	goto S
T:
	bZ = 0
	ez = m.G1
	if ez == 2 {
		goto a0
	}
	a3 = az
	a4 = aA
	a5 = aB
	b0 = bZ
a1:
	eI = m.G1
	if eI == 2 {
		goto a2
	}
	b1 = bZ
a3:
	eP = m.G1
	if eP == 0 {
		goto a4
	}
	a6 = a4
	aD = a5
	aE = b0
a5:
	eR = m.G1
	b2 = 0
	if base.B2i32(eR == b2)|base.B2i32(b1 == b2) != 0 {
		goto a6
	}
	aF = aD
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		n = az
		o = aA
		p = aB
		q = a2
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 3
		goto a
	}
	O = b6
	goto U
a0:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(aC)))
	eF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	a3 = eE
	a4 = eF
	a5 = eG
	b0 = eH
	goto a1
a9:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = a3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	b6 = 0
	goto k
a2:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	b1 = eO
	goto a3
a4:
	eQ = m.G0
	N = eQ - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a4
	a6 = N + 8
	aD = N + 4
	aE = N
	goto a5
a6:
	b3 = 1
	m.StepsLeft = b - 1
	eS = Fn9600(m, a3, a6, b3, aD)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == b3 {
		goto a9
	}
	aF = eS
	goto a7
a8:
	if aF != 0 {
		goto ba
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b5 = eV
bb:
	m.G0 = aE + 16
	b6 = b5
	goto k
ba:
	if aF == 76 {
		goto bc
	}
	b4 = aF
bd:
	*(*int32)(unsafe.Add(a, _consts[33])) = b4
	b5 = -1
	goto bb
bc:
	b4 = 8
	goto bd
V:
	if 0 <= O {
		H = O
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e7 != 0 {
		H = O
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[33]))
	if e8 != 6 {
		H = O
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	fa = *(*int32)(unsafe.Add(a, _consts[33]))
	fb = *(*int32)(unsafe.Add(a, uint32(aS)))
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	P = fc
	j = e9
	k = fa
	l = fb
	goto W
X:
	b7 = fd
	goto Y
Z:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 4) != 0 {
		goto be
	}
	a7 = ah
bf:
	fJ = m.G1
	if a7 != 0 {
		goto bg
	}
	cc = 1
bh:
	if cc == 0 {
		bm = j
		goto f
	}
	a8 = a7
	goto aa
be:
	ff = m.G1
	if ff == 2 {
		goto bi
	}
	aH = P
bj:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto bk
	}
	b8 = 0
bl:
	if base.B2i32(fm == 0)|base.B2i32(b8 == 0) != 0 {
		goto bm
	}
	b9 = aH
bn:
	fw = m.G1
	if fw == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		n = P
		o = j
		p = k
		q = l
		r = ah
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 4
		goto a
	}
	a7 = cb
	goto bf
bi:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aH = fl
	goto bj
bp:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + ca
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aH
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + ca
	cb = 0
	goto l
bk:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	b8 = ft
	goto bl
bm:
	m.StepsLeft = b - 1
	fu = Fn3915(m, aH, 18080544)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bp
	}
	b9 = fu
	goto bn
bo:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b9+136))))
	cb = fx
	goto l
bg:
	cc = fJ
	goto bh
ab:
	cd = 0
	fL = m.G1
	if fL == 2 {
		goto bq
	}
	aI = P
	cf = cd
br:
	fS = m.G1
	if fS != 0 {
		goto bs
	}
	a9 = 2
bt:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bu
	}
	cg = cd
bv:
	if base.B2i32(fT == 0)|base.B2i32(cg == 0) != 0 {
		goto bw
	}
	ba = aI
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gf = m.G1
	if gf == 1 {
		n = P
		o = j
		p = k
		q = l
		r = a8
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 5
		goto a
	}
	ai = cj
	goto ac
bz:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aI
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = a9
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 8
	cj = 0
	goto m
bq:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aI = fQ
	cf = fR
	goto br
bs:
	a9 = cf
	goto bt
bu:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cg = f0
	goto bv
bw:
	m.StepsLeft = b - 1
	f1 = Fn3915(m, aI, 18080544)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bz
	}
	ba = f1
	goto bx
by:
	f4 = *(*int32)(unsafe.Add(a, uint32(ba+248)))
	if f4 != 0 {
		goto bA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba+244)))
	ch = f5
bB:
	cj = ch
	goto m
bA:
	ch = a9
	goto bB
ad:
	aj = a8
	goto ae
af:
	if aj != 0 {
		cl = ai
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	aJ = c + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	gj = Fn7995(m, 2939, aJ)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		n = aJ
		o = j
		p = k
		q = l
		r = aj
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 6
		goto a
	}
	ck = gj
	goto ai
aj:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cz = j
	G = base.B2i32(gm&-3 != 0)
	goto ap
al:
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cm = base.B2i32(bb != -1)
	if cm != 0 {
		cn = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
		aK = bb + cn
		aL = c + 12
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	bi = -1
	aQ = cm
	goto d
an:
	ak = 0
	gq = m.G1
	if gq == 2 {
		goto bC
	}
	aM = aK
	aN = aL
	aO = ak
	aP = ak
	R = l
	co = ak
bD:
	gB = m.G1
	if gB == 2 {
		goto bE
	}
	bc = ak
bF:
	gI = m.G1
	if gI == 0 {
		goto bG
	}
	F = co
	cq = ak
bH:
	gK = m.G1
	if gK == 0 {
		goto bI
	}
	bd = R
bJ:
	gL = m.G1
	cs = 0
	if base.B2i32(gL == cs)|base.B2i32(bc == cs) != 0 {
		goto bK
	}
	be = bd
bL:
	gO = m.G1
	if gO == 0 {
		bg = be
		goto n
	}
	bf = be
bM:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bc == 1) != 0 {
		goto bN
	}
	cu = bf
bO:
	bg = cu
n:
	gS = m.G1
	if gS == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g2 = m.G1
	if g2 == 1 {
		n = aK
		o = aL
		p = k
		q = l
		r = aj
		s = A
		t = B
		u = C
		v = D
		w = E
		x = 7
		goto a
	}
	cy = cx
	goto ao
bC:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	gw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aM = gv
	aN = gw
	aO = gx
	aP = gy
	R = gz
	co = gA
	goto bD
p:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cw
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = F
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 24
	cx = 0
	goto o
bE:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bc = gH
	goto bF
bG:
	gJ = m.G0
	cp = gJ - 16
	m.G0 = cp
	F = cp
	cq = base.B2i32(R == 0)
	goto bH
bI:
	if cq != 0 {
		bf = R
		goto bM
	}
	cE = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if !(1000000 <= uint64(cE)) {
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
		hk = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(F))) = hk
		cr = base.I32_wrap_i64(cE) * 1000
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = cr
		bd = cr
		goto bJ
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	bg = -1
	goto n
bK:
	m.StepsLeft = b - 1
	gM = Fn9577(m, aM, aN, aO, aP, F)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cv = bd
		cw = 0
		goto p
	}
	be = gM
	goto bL
bN:
	m.StepsLeft = b - 1
	gQ = Fn9577(m, aM, aN, aO, aP, 0)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gR = m.G1
	if gR == ct {
		cv = bf
		cw = ct
		goto p
	}
	cu = gQ
	goto bO
bP:
	m.G0 = F + 16
	cx = bg
	goto o
aq:
	bh = base.B2i32(0 < G)
	if 0 < G {
		bj = G
		cB = bh
		goto at
	}
	if G != 0 {
		bi = G
		aQ = bh
		goto d
	}
	bk = bh
	bl = 73
	goto e
ar:
	cA = g4
	goto as
au:
	aR = -1
	g6 = base.B2i32(bj != aR)
	if bj != aR {
		bW = g6
		bX = aR
		bY = k
		a2 = l
		ah = aj
		goto Q
	}
	H = aR
	goto b
av:
	*(*int32)(unsafe.Add(a, _consts[33])) = bl
	goto aw
ax:
	cC = bm
	goto ay
az:
	m.G0 = c + 4112
	m.StepsLeft = b
	return H
}
func Fn5189(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, du, dv, dw, dx, dy, i, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, J, bS, al, bT, a3, a4, X, a5, a6, am, an, ao, dL int32
	var dM, dN, dO, dP, dQ, dR, o, dS, bU, bV, a7, j, dT, bW, Y, dU int32
	var dV, dW, dX, dY, Z, dZ, d0, d1, d2, d3, ap, bX, bY, bZ, b0, d4 int32
	var d5, d6, d7, d8, d9, ea, aq, eb, ec, b1, b2, b3, a8, ed, ee, aa int32
	var ab, ac, ar, ef, b4, as, eg, b5, eh, ei, ad, ej, b6, P, b7, ek int32
	var b8, at, el, em, b9, en, Q, eo, a9, ep, ca, eq, er, ba, es, et int32
	var cb, eu, bb, bc, bd, be, ev, ew, ex, ey, ez, eA, ae, eB, eC, eD int32
	var cc, eE, c, eF, cd, eG, ce, eH, au, R, p, q, eI, eJ, av, eK int32
	var bf, eL, eM, eN, eO, eP, aw, eQ, eR, eS, eT, bg, ax, cf, cg, eU int32
	var eV, eW, eX, eY, eZ, e0, ch, e1, e2, bh, ci, bi, bj, e3, cj, ck int32
	var e4, e5, cl, e6, e7, e8, e9, fa, fb, fc, ay, fd, fe, ff, cm, cn int32
	var fg, bk, fh, co, cp, cq, cr, cs, f, ct, fi, r, s, t, L, az int32
	var S, l, fj, af, fk, fl, fm, fn, fo, aA, fp, fq, fr, fs, K, cu int32
	var cv, cw, ft, fu, fv, fw, fx, fy, fz, bl, fA, aB, fB, cx, aC, bm int32
	var bn, fC, cy, cz, bo, aD, fD, cA, bp, fE, cB, fF, fG, bq, fH, fI int32
	var fJ, cC, cD, br, fK, cE, fL, cF, cG, cH, fM, fN, fO, fP, fQ, fR int32
	var aE, fS, fT, fU, fV, fW, bs, fX, ag, fY, cI, fZ, f0, f1, bt, f2 int32
	var cJ, f3, cK, g, aF, f4, f5, aG, f6, f7, cL, cM, bu, aH, f8, f9 int32
	var ga, ah, gb, cN, bv, cO, aI, bw, gc, gd, ge, bx, gf, aJ, gg, by int32
	var gh, gi, gj, gk, gl, aK, gm, gn, gp, gq, h, bz, bA, cP, gr, gs int32
	var gt, gu, gv, gw, gx, ai, gy, aj, gz, gA, aL, aM, cQ, cR, gB, cS int32
	var gC, gD, gE, cT, T, gF, gG, gH, cU, gI, bB, gJ, U, ak, gK, gL int32
	var gM, cV, cW, gN, gO, bC, gP, gQ, gR, aN, aO, aP, gS, gT, gU, gV int32
	var gW, gX, aQ, gY, gZ, g0, cX, g1, u, cY, cZ, g2, aR, g3, g4, g5 int32
	var bD, g6, c0, g7, c1, c2, bE, bF, g8, g9, ha, aS, aT, N, hb, hc int32
	var hd, he, hf, hg, aU, hh, hi, hj, hk, aV, bG, bH, bI, hl, hm, hn int32
	var ho, hp, hq, hr, hs, c3, c4, ht, hu, c5, hv, hw, hx, hy, hz, hA int32
	var hB, aW, hC, hD, hE, c6, hF, V, c7, hG, W, hH, hI, hJ, hK, c8 int32
	var bJ, hL, c9, hM, bK, da, aX, aY, aZ, a0, hN, db, dc, dd, de, hO int32
	var df, hP, hQ, hR, hS, hT, hU, hV, dg, hW, hX, hY, hZ, h0, h1, h2 int32
	var dh, h3, h4, bL, h5, di, dj, h6, h7, h8, h9, ia, ib, ic, dk, id int32
	var ie, ig, ih, ii, ij, ik, v, w, x, y, z, A, B, C, D, E int32
	var F, G, il, im, in, io, ip, iq, k, ir, is, it int32
	var dl, iu, iv, bM, bN, iw, ix, bO, bP, d, e, iy, dm, dn, bQ, do int64
	var dp, O, dq, iz, bR, dr, a1, a2, ds, dt, H, I int64
	n = 0
	dl = 0
	du = m.G1
	if du == 2 {
		goto n
	}
	J = l0
	bS = n
	al = n
	bT = n
	a3 = n
	a4 = n
	X = n
	a5 = n
	a6 = n
	am = n
	an = n
	ao = n
	bM = dl
	bN = dl
o:
	dL = m.G1
	if dL == 2 {
		goto p
	}
	o = n
q:
	dS = m.G1
	if dS == 0 {
		goto r
	}
	a7 = bS
	j = bT
s:
	dT = m.G1
	bW = 0
	if base.B2i32(dT == bW)|base.B2i32(o == bW) != 0 {
		goto t
	}
	c = a3
u:
	eF = m.G1
	if eF == 0 {
		goto v
	}
	au = a7
	R = a4
	p = a5
	q = a6
	bO = bM
	bP = bN
w:
	eI = m.G1
	if eI == 0 {
		goto x
	}
	av = au
y:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	bk = av
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	cq = R
	cr = X
C:
	cs = bk
	f = cq
	ct = cr
D:
	fi = m.G1
	if fi == 0 {
		goto E
	}
	r = ct
	s = am
	t = an
F:
	L = J
	az = cs
	S = al
	l = ao
	d = bO
	e = bP
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
H:
	fW = m.G1
	if fW == 0 {
		goto I
	}
	bs = az
J:
	fX = m.G1
	if fX == 0 {
		goto K
	}
	ag = bs
L:
	fY = m.G1
	if ag != 0 {
		goto M
	}
	cI = 1
N:
	if cI != 0 {
		goto O
	}
	cJ = L
P:
	f3 = m.G1
	if f3 != 0 {
		goto Q
	}
	dm = 16384
	if dm <= e {
		goto R
	}
	dn = e
S:
	cK = base.I32_wrap_i64(dn)
T:
	g = cJ
	aF = cK
U:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	aG = S
W:
	f6 = m.G1
	if f6 == 0 {
		goto X
	}
	bu = aF
	aH = aG
Y:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ah = bu
aa:
	gb = m.G1
	if gb == 0 {
		goto ab
	}
	aI = ah
	bw = aH
ac:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	bx = bw
ae:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aJ = aI
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(o == 6) != 0 {
		goto ah
	}
	u = aJ
ai:
	cY = 0
	if cY < u {
		goto aj
	}
	cZ = cY
ak:
	g2 = m.G1
	if g2 != 0 {
		goto al
	}
	aR = cZ
am:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bD = aR
ao:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	c1 = u
	c2 = bD
	dp = d
aq:
	bE = c1
	bF = c2
	O = dp
h:
	g8 = m.G1
	if g8 == 0 {
		goto ar
	}
	aS = bE
	aT = bF
	N = l
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(o == 8) != 0 {
		goto at
	}
	V = aS
au:
	c7 = 1
	hG = m.G1
	if hG != 0 {
		goto av
	}
	W = base.B2i32(V&c7 == 0)
aw:
	hH = m.G1
	if W|hH == 0 {
		bJ = V >> (uint(c7) % 32)
		goto ax
	}
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(o == 9) != 0 {
		goto ay
	}
	c8 = V
az:
	bJ = c8
ax:
	hL = m.G1
	if hL == 0 {
		goto aA
	}
	da = bJ
	dr = e
aB:
	aX = g
	aY = da
	aZ = W
	a0 = N
	a1 = O
	a2 = dr
d:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	db = aX
	dc = aY
	dd = aZ
	de = a0
	ds = a1
	dt = a2
aD:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(o == 10) != 0 {
		goto aE
	}
aF:
	ik = m.G1
	if ik == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + -64
	dy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	iu = *(*int64)(unsafe.Add(a, uint32(i)+24))
	iv = *(*int64)(unsafe.Add(a, uint32(i)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dG = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = dz
	bS = dK
	al = dA
	bT = dB
	a3 = dC
	a4 = dD
	X = dE
	a5 = dF
	a6 = dG
	am = dH
	an = dI
	ao = dJ
	bM = iu
	bN = iv
	goto o
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = G
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = F
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - -64
	m.StepsLeft = b
	return 0
p:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	o = dR
	goto q
r:
	bU = m.G0
	bV = bU - 32
	m.G0 = bV
	a7 = bU
	j = bV
	goto s
t:
	Y = 0
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	ap = 16384
	bX = Y
	bY = Y
	bZ = Y
	b0 = Y
aI:
	d4 = m.G1
	if d4 == 2 {
		goto aJ
	}
	aq = Y
aK:
	eb = m.G1
	if eb == 0 {
		goto aL
	}
	aa = bX
	ab = bY
	ac = bZ
	ar = b0
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
	as = ap
aO:
	eg = m.G1
	b5 = 0
	if base.B2i32(eg == b5)|base.B2i32(aq == b5) != 0 {
		goto aP
	}
	ad = aa
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	P = as
	b7 = ad
aS:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	at = b7
aU:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aq == 1) != 0 {
		goto aV
	}
	Q = at
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	a9 = ab
aY:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aq == 2) != 0 {
		goto aZ
	}
	ba = P
a0:
	es = m.G1
	if es == 0 {
		goto a1
	}
a2:
	cb = Q
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		v = J
		w = a7
		x = al
		y = a3
		z = a4
		A = X
		B = a5
		C = a6
		D = am
		E = an
		F = ao
		H = bM
		I = bN
		G = 0
		goto a
	}
	c = cc
	goto u
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ap = dZ
	bX = d3
	bY = d0
	bZ = d1
	b0 = d2
	goto aI
e:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = be
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ar
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	cc = 0
	goto i
aJ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aq = ea
	goto aK
aL:
	ec = m.G0
	b1 = ec - 16
	m.G0 = b1
	b2 = ap + 17
	b3 = 24
	if uint32(b3) < uint32(b2) {
		goto a5
	}
	a8 = b3
a6:
	m.StepsLeft = b - 1
	ed = Fn4472(m, a8)
	a = m.M
	b = m.StepsLeft
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.B2i32(ed == 0)
	ab = a8
	ac = b1
	ar = ee
	goto aM
a5:
	a8 = b2
	goto a6
aN:
	if aa != 0 {
		P = ap
		b7 = aa
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b4
	as = b4
	goto aO
aP:
	m.StepsLeft = b - 1
	eh = Fn4356(m, as, ar, 5, ab)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bb = as
		bc = aa
		bd = ab
		be = 0
		goto e
	}
	ad = eh
	goto aQ
aR:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+16))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b6
	cb = ad
	goto a3
aT:
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b8
	at = b8
	goto aU
aV:
	m.StepsLeft = b - 1
	em = Fn4356(m, at, ar, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	en = m.G1
	if en == b9 {
		bb = P
		bc = at
		bd = ab
		be = b9
		goto e
	}
	Q = em
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = P
	*(*int64)(unsafe.Add(a, uint32(Q+12))) = 0
	a9 = Q + 16
	goto aY
aZ:
	ca = 1
	m.StepsLeft = b - 1
	eq = Fn4508(m, P, ca)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == ca {
		bb = P
		bc = Q
		bd = a9
		be = 2
		goto e
	}
	ba = eq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(et)
	goto a2
a4:
	m.G0 = ac + 16
	cc = cb
	goto i
v:
	iw = *(*int64)(unsafe.Add(a, uint32(J+24)))
	cd = J + 16
	ix = *(*int64)(unsafe.Add(a, uint32(cd)))
	eG = *(*int32)(unsafe.Add(a, _consts[47]))
	ce = J + 32
	eH = *(*int32)(unsafe.Add(a, uint32(ce)))
	au = eH
	R = eG
	p = cd
	q = ce
	bO = iw
	bP = ix
	goto w
x:
	if au != 0 {
		cs = au
		f = R
		ct = X
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	av = eJ
	goto y
z:
	bf = 0
	eL = m.G1
	if eL == 2 {
		goto a7
	}
	bg = av
	ax = R
	cf = bf
	cg = bf
a8:
	eU = m.G1
	if eU == 2 {
		goto a9
	}
	ch = bf
ba:
	e1 = m.G1
	if e1 == 0 {
		goto bb
	}
	bi = cf
	bj = cg
bc:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(ch == cj) != 0 {
		goto bd
	}
	cl = ax
be:
	e6 = m.G1
	if e6 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cn = 1
	fg = m.G1
	if fg == cn {
		v = J
		w = av
		x = al
		y = c
		z = R
		A = X
		B = p
		C = q
		D = am
		E = an
		F = ao
		H = bO
		I = bP
		G = cn
		goto a
	}
	bk = cm
	goto A
a7:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	eR = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bg = eQ
	ax = eR
	cf = eT
	cg = eS
	goto a8
bg:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ck
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bi
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	cm = 0
	goto j
a9:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ch = e0
	goto ba
bb:
	e2 = m.G0
	bh = e2 - 16
	m.G0 = bh
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ci
	bi = ci
	bj = bh
	goto bc
bd:
	ck = 0
	m.StepsLeft = b - 1
	e4 = Fn8526(m, bi, bg, ax, ck)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bg
	}
	cl = e4
	goto be
bf:
	m.G0 = bj + 16
	cm = cl
	goto j
B:
	co = *(*int32)(unsafe.Add(a, _consts[48]))
	if bk != 0 {
		goto bh
	}
	cp = co
bi:
	cq = cp
	cr = co
	goto C
bh:
	cp = R
	goto bi
E:
	r = J + 48
	s = J + 4
	t = c + 12
	goto F
G:
	af = 0
	fk = m.G1
	if fk == 2 {
		goto bj
	}
	K = c
	cu = af
	cv = af
	cw = af
bk:
	ft = m.G1
	if ft == 2 {
		goto bl
	}
	bl = af
bm:
	fA = m.G1
	if fA == 0 {
		goto bn
	}
	cx = af
	aC = cu
	bm = cv
	bn = cw
bo:
	fC = m.G1
	if fC == 0 {
		goto bp
	}
	bo = aC
	aD = bn
bq:
	fD = m.G1
	if aD != 0 {
		goto br
	}
	cA = 1
bs:
	bp = 0
	fE = m.G1
	if base.B2i32(fE == bp)|base.B2i32(bl == bp) != 0 {
		goto bt
	}
	cB = bp
bu:
	if cB != 0 {
		goto bv
	}
	bq = bo
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	cC = aD
by:
	cD = bq
	br = cC
bz:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(bl == 1) != 0 {
		goto bA
	}
b:
	fV = m.G1
	if fV == 1 {
		v = L
		w = az
		x = S
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 2
		goto a
	}
	goto H
bj:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aA)))
	fq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	K = fp
	cu = fq
	cv = fs
	cw = fr
	goto bk
k:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = cH
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = K
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bm
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	goto b
bl:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bl = fz
	goto bm
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if aB&8192 == 0 {
		goto b
	}
	if K == 0 {
		goto b
	}
	if K&3 != 0 {
		goto b
	}
	if aB&1073745920 == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cx = base.B2i32(uint32(aB&532676608) < 12582912)
	aC = aB
	bm = fB
	bn = 1
	goto bo
bp:
	if cx != 0 {
		cD = aC
		br = bn
		goto bz
	}
	cy = 127
	cz = int32(uint32(aC)>>22) & cy
	bo = cz
	aD = base.B2i32(cz != cy)
	goto bq
br:
	cA = fD
	goto bs
bt:
	cB = cA
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn3462(m, K)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cF = bo
		cG = aD
		cH = 0
		goto k
	}
	bq = fF
	goto bw
bx:
	m.StepsLeft = b - 1
	fI = Fn3469(m, bq)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	cC = fJ
	goto by
bA:
	m.StepsLeft = b - 1
	Fn7411(m, K, bm, 0, br)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fL = m.G1
	if fL == cE {
		cF = cD
		cG = br
		cH = cE
		goto k
	}
	goto b
I:
	iy = *(*int64)(unsafe.Add(a, uint32(p)))
	bs = base.B2i32(0 <= iy)
	goto J
K:
	if bs == 0 {
		g = L
		aF = 16384
		goto U
	}
	ag = base.B2i32(e != 0)
	goto L
M:
	cI = fY
	goto N
O:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(o == 3) != 0 {
		goto bB
	}
	bt = L
bC:
	f2 = m.G1
	if f2 == 0 {
		aX = bt
		aY = ag
		aZ = S
		a0 = l
		a1 = d
		a2 = e
		goto d
	}
	cJ = bt
	goto P
bB:
	m.StepsLeft = b - 1
	f0 = Fn7418(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		v = L
		w = ag
		x = S
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 3
		goto a
	}
	bt = f0
	goto bC
Q:
	cK = ag
	goto T
R:
	dn = dm
	goto S
V:
	f5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = f5
	goto W
X:
	if aG != 0 {
		aI = aF
		bw = aG
		goto ac
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	cL = 1
	cM = aF<<(uint(cL)%32) | cL
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	bu = cM
	aH = f7
	goto Y
Z:
	m.StepsLeft = b - 1
	f9 = Fn8516(m, aH, f, 2, j)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		v = g
		w = bu
		x = aH
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 4
		goto a
	}
	ah = f9
	goto aa
ab:
	cN = *(*int32)(unsafe.Add(a, _consts[48]))
	bv = base.B2i32(f != cN)
	if f != cN {
		bE = ah
		bF = bv
		O = d
		goto h
	}
	cO = base.B2i32(ah != 2)
	if ah != 2 {
		bE = cO
		bF = bv
		O = d
		goto h
	}
	aX = g
	aY = cO
	aZ = bv
	a0 = l
	a1 = d
	a2 = e
	goto d
ad:
	m.StepsLeft = b - 1
	gd = Fn7418(m, c, 16384)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		v = g
		w = aI
		x = bw
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 5
		goto a
	}
	bx = gd
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	aJ = j + 8
	goto ag
ah:
	by = 0
	gh = m.G1
	if gh == 2 {
		goto bD
	}
	h = c
	bz = 2943
	bA = aJ
	cP = by
bE:
	gr = m.G1
	if gr == 2 {
		goto bF
	}
	ai = by
bG:
	gy = m.G1
	if gy != 0 {
		goto bH
	}
	aj = base.B2i32(h == 0)
bI:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto bJ
	}
	if aj != 0 {
		U = h
		ak = aj
		goto f
	}
	if h&3 != 0 {
		U = h
		ak = aj
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL&2048 != 0 {
		U = h
		ak = aL
		goto f
	}
	aM = aL
	cQ = base.B2i32(aL&16415 != 16389)
bK:
	if cQ != 0 {
		goto bL
	}
	cR = 1
bM:
	if cR != 0 {
		goto bN
	}
	T = aM
bO:
	gF = m.G1
	if gF == 0 {
		goto bP
	}
bQ:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ai == 1) != 0 {
		goto bR
	}
	bB = h
bS:
	gJ = m.G1
	if gJ == 0 {
		goto bT
	}
	U = bB
	ak = T
f:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(ai == 2) != 0 {
		goto bU
	}
bV:
	gM = m.G1
	if gM == 0 {
		goto bW
	}
	cV = U
	cW = ak
bX:
	gN = m.G1
	if gN == 0 {
		goto bY
	}
	bC = cV
bZ:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(ai == 3) != 0 {
		goto b0
	}
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g1 = m.G1
	if g1 == 1 {
		v = g
		w = aJ
		x = bx
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 6
		goto a
	}
	u = cX
	goto ai
bD:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aK)))
	gn = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	h = gm
	bz = gn
	bA = gp
	cP = gq
	goto bE
c:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = aP
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	cX = 0
	goto l
bF:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	ai = gx
	goto bG
bH:
	aj = cP
	goto bI
bJ:
	aM = aj
	cQ = by
	goto bK
bL:
	cR = gz
	goto bM
bN:
	gB = m.G1
	cS = 0
	if base.B2i32(gB == cS)|base.B2i32(ai == cS) != 0 {
		goto b3
	}
b4:
	gD = m.G1
	if gD != 0 {
		goto b5
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = gE
b6:
	T = cT
	goto bO
b3:
	m.StepsLeft = b - 1
	Fn7454(m, h)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		aN = h
		aO = aM
		aP = 0
		goto c
	}
	goto b4
b5:
	cT = aM
	goto b6
bP:
	if T&524288 != 0 {
		cV = h
		cW = T
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T | 524288
	goto bQ
bR:
	m.StepsLeft = b - 1
	gH = Fn4044(m, bz, bA, 2920, h)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gI = m.G1
	if gI == cU {
		aN = h
		aO = T
		aP = cU
		goto c
	}
	bB = gH
	goto bS
bT:
	cX = bB
	goto l
bU:
	m.StepsLeft = b - 1
	Fn3997(m, U)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aN = U
		aO = ak
		aP = 2
		goto c
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = gO
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn3887(m, bC, 16859557, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aN = bC
		aO = cW
		aP = 3
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cZ = u
	goto ak
al:
	aR = bx
	goto am
an:
	m.StepsLeft = b - 1
	g4 = Fn7418(m, c, aR)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		v = g
		w = u
		x = aR
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = l
		H = d
		I = e
		G = 7
		goto a
	}
	bD = g4
	goto ao
ap:
	if u < 0 {
		aX = g
		aY = u
		aZ = bD
		a0 = l
		a1 = d
		a2 = e
		goto d
	}
	c0 = base.B2i32(u == 0)
	if u == 0 {
		db = g
		dc = u
		dd = c0
		de = l
		ds = d
		dt = e
		goto aD
	}
	bQ = 0
	g7 = base.B2i32(d < bQ)
	if d < bQ {
		goto b7
	}
	do = base.I64_extend_i32_u(u)
b8:
	c1 = g7
	c2 = c0
	dp = d + do
	goto aq
b7:
	do = bQ
	goto b8
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	ha = *(*int32)(unsafe.Add(a, _consts[49]))
	aS = g9
	aT = ha
	N = j + 8
	goto as
at:
	hc = m.G1
	if hc == 2 {
		goto b9
	}
	aV = aS
	bG = aT
	bH = 1
	bI = N
ca:
	hl = m.G1
	hm = m.G1
	if hm == 2 {
		goto cb
	}
	c3 = 0
cc:
	if base.B2i32(hl == 0)|base.B2i32(c3 == 0) != 0 {
		goto cd
	}
	c5 = aV
ce:
	hv = m.G1
	if hv == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hF = m.G1
	if hF == 1 {
		v = g
		w = aS
		x = aT
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		H = O
		I = e
		G = 8
		goto a
	}
	V = c6
	goto au
b9:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aU)))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = hh
	bG = hi
	bH = hj
	bI = hk
	goto ca
cg:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bI
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	c6 = 0
	goto m
cb:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	c3 = hs
	goto cc
cd:
	c4 = 1
	m.StepsLeft = b - 1
	ht = Fn8540(m, aV, bG, bH, bI, c4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == c4 {
		goto cg
	}
	c5 = ht
	goto ce
cf:
	c6 = c5
	goto m
av:
	W = aT
	goto aw
ay:
	m.StepsLeft = b - 1
	hJ = Fn5792(m, V)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		v = g
		w = V
		x = W
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = N
		H = O
		I = e
		G = 9
		goto a
	}
	c8 = hJ
	goto az
aA:
	dq = base.I64_extend_i32_s(bJ)
	iz = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dq + iz
	bR = e - dq
	c9 = *(*int32)(unsafe.Add(a, _consts[48]))
	hM = base.B2i32(f != c9)
	if f != c9 {
		L = g
		az = hM
		S = W
		l = N
		d = O
		e = bR
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if bK != 0 {
		L = g
		az = bK
		S = W
		l = N
		d = O
		e = bR
		goto g
	}
	da = bK
	dr = bR
	goto aB
aC:
	m.G0 = j + 32
	m.StepsLeft = b
	return 2
aE:
	df = 0
	hP = m.G1
	if hP == 2 {
		goto ch
	}
	dg = df
ci:
	hW = m.G1
	if hW == 2 {
		goto cj
	}
	dh = df
ck:
	h3 = m.G1
	if h3 == 0 {
		goto cl
	}
	bL = dg
cm:
	h5 = m.G1
	di = 0
	if base.B2i32(h5 == di)|base.B2i32(dh == di) != 0 {
		goto cn
	}
co:
	h7 = m.G1
	if h7 == 0 {
		goto cp
	}
cq:
	ij = m.G1
	if ij == 1 {
		v = db
		w = dc
		x = dd
		y = c
		z = f
		A = r
		B = p
		C = q
		D = s
		E = t
		F = de
		H = ds
		I = dt
		G = 10
		goto a
	}
	goto aF
ch:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	dg = hV
	goto ci
cr:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = dj
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dk = 4
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + dk
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = bL
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + dk
	goto cq
cj:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dh = h2
	goto ck
cl:
	h4 = *(*int32)(unsafe.Add(a, _consts[50]))
	bL = h4
	goto cm
cn:
	dj = 0
	m.StepsLeft = b - 1
	Fn3887(m, bL, 16900681, dj)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5244(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bq, br, bs, bt, bu, bv, bw, c, bx, by, bz, bA, bB, bC, bD int32
	var d, bE, aj, bF, bG, bH, aP, aQ, aR, ak, bI, aS, bJ, bK, bL, bM int32
	var bN, bO, bP, w, bQ, bR, bS, bT, bU, bV, e, aT, E, F, G, h int32
	var bW, bX, bY, bZ, b0, b1, b2, i, b3, x, b4, b5, aU, aV, H, al int32
	var u, b6, I, aW, am, an, ao, b7, aX, b8, b9, aY, J, ca, aZ, cb int32
	var y, cc, ap, cd, ad, aq, g, ce, ar, cf, cg, ch, ci, cj, K, ck int32
	var cl, cm, cn, co, as, at, ae, a0, a1, cp, cq, cr, cs, ct, cu, cv int32
	var a2, cw, cx, au, a3, cy, cz, cA, av, aw, cB, a4, cC, cD, a5, cE int32
	var cF, cG, cH, cI, cJ, cK, L, cL, cM, cN, a6, a7, cO, f, cP, z int32
	var N, O, cQ, v, a8, cR, a9, P, ax, Q, R, cS, af, ay, az, cT int32
	var cU, cV, aA, cW, cX, A, cY, ba, cZ, bb, B, S, T, U, V, W int32
	var c0, c1, c2, bc, aB, aC, aD, aE, aF, c3, c4, ag, c5, c6, c7, bd int32
	var aG, aH, aI, aJ, aK, c8, c9, ah, da, db, dc, X, Y, Z, C, aa int32
	var ab, dd, de, df, be, bf, bg, bh, bi, bj, dg, dh, aL, di, dj, dk int32
	var j, k, l, n, o, p, q, r, s, dl, dm, dn, do, dp, dq, D int32
	var dr, ds, dt, bk, bl, bm, bn, du, aM, bo, dv, ac, ai, dw, dx, dy int32
	var aN, aO, dz, dA, dB, dC, dD, bp, dE, dF, dG, dH, dI int32
	var dJ, dK int64
	t = 0
	bq = m.G1
	if bq == 2 {
		goto h
	}
	c = l0
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	d = t
k:
	bE = m.G1
	if bE != 0 {
		goto l
	}
	aj = c
m:
	bF = base.B2i32(aj == 0)
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto n
	}
	if aj == 0 {
		ac = c
		ai = d
		goto b
	}
	if c&3 != 0 {
		ac = c
		ai = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&2048 != 0 {
		ac = c
		ai = d
		goto b
	}
	aQ = base.B2i32(aP&16415 != 16389)
o:
	if aQ != 0 {
		goto p
	}
	aR = 1
q:
	ak = 0
	bI = m.G1
	if base.B2i32(bI == ak)|base.B2i32(d == ak) != 0 {
		goto r
	}
	aS = ak
s:
	if aS != 0 {
		goto t
	}
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	aM = c
	bo = d
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	ac = aM
	ai = bo
b:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(ai == 2) != 0 {
		goto y
	}
z:
	dy = m.G1
	if dy == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	c = bw
	goto i
c:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aO
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bp
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aN
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bp
	m.StepsLeft = b
	return 0
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	d = bD
	goto k
l:
	aj = 1
	goto m
n:
	aQ = bF
	goto o
p:
	aR = bG
	goto q
r:
	aS = aR
	goto s
t:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aN = c
		aO = 0
		goto c
	}
	goto u
v:
	bL = m.G1
	if bL == 2 {
		goto B
	}
	e = c
	aT = t
	E = t
	F = t
	G = t
	h = t
C:
	bW = m.G1
	if bW == 2 {
		goto D
	}
	i = t
E:
	b3 = m.G1
	if b3 != 0 {
		goto F
	}
	x = base.B2i32(e == 0)
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	H = x
	al = E
	u = F
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	an = al
	ao = G
K:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(i == aX) != 0 {
		goto L
	}
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	aY = an
	J = ao
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
	ad = e
	aq = H
	g = aY
Q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 1) != 0 {
		goto R
	}
	f = u
S:
	cP = m.G1
	if cP == 0 {
		goto T
	}
	P = ad
	ax = aq
	Q = J
	R = h
U:
	cS = m.G1
	if cS == 0 {
		goto V
	}
	az = ax
W:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
Y:
	cV = m.G1
	if cV == 0 {
		goto Z
	}
	aA = az
aa:
	cW = m.G1
	if cW == 0 {
		goto ab
	}
	B = P
	S = aA
	T = g
	U = f
	V = Q
	W = R
d:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 3) != 0 {
		goto ac
	}
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	bc = B
	aB = S
	aC = T
	aD = U
	aE = V
	aF = W
af:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
	ag = bc
ah:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 4) != 0 {
		goto ai
	}
aj:
	c7 = m.G1
	if c7 == 0 {
		goto ak
	}
	bd = ag
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
al:
	c8 = m.G1
	if c8 == 0 {
		goto am
	}
	ah = bd
an:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 5) != 0 {
		goto ao
	}
ap:
	dc = m.G1
	if dc == 0 {
		goto aq
	}
	X = ah
	Y = aG
	Z = aH
	C = aI
	aa = aJ
	ab = aK
e:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 6) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	be = X
	bf = Y
	bg = Z
	bh = C
	bi = aa
	bj = ab
au:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	aL = be
aw:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 7) != 0 {
		goto ax
	}
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = 1
	du = m.G1
	if du == bn {
		aN = bk
		aO = bn
		goto c
	}
	aM = bm
	bo = bl
	goto w
B:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 24
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = bQ
	aT = bR
	E = bS
	F = bV
	G = bT
	h = bU
	goto C
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = s
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = r
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	bk = j
	bl = q
	bm = 0
	goto f
D:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	i = b2
	goto E
F:
	x = aT
	goto G
H:
	if x != 0 {
		B = e
		S = x
		T = E
		U = F
		V = G
		W = h
		goto d
	}
	if e&3 != 0 {
		B = e
		S = x
		T = E
		U = F
		V = G
		W = h
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5&31 != 12 {
		B = e
		S = x
		T = E
		U = F
		V = G
		W = h
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = aU & -2
	H = aV
	al = aV
	u = aU
	goto I
J:
	I = al
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = base.B2i32(I == 17960768)
	if I == 17960768 {
		aY = I
		J = aW
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if am != 0 {
		I = am
		goto aA
	}
	an = am
	ao = aW
	goto K
L:
	m.StepsLeft = b - 1
	Fn3913(m, H, 17960768)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = c
		k = e
		l = H
		n = an
		o = u
		p = ao
		q = d
		r = h
		s = 0
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aZ = e + 20
	if u&1 == 0 {
		goto aB
	}
	y = aZ
aC:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(y+9))))
	if cc&2 != 0 {
		bc = e
		aB = H
		aC = y
		aD = u
		aE = J
		aF = h
		goto af
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if ap != 0 {
		bd = e
		aG = ap
		aH = y
		aI = u
		aJ = J
		aK = h
		goto al
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ad = cd
	aq = ap
	g = y
	goto Q
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = cb
	goto aC
R:
	ar = 0
	cf = m.G1
	if cf == 2 {
		goto aD
	}
	as = ad
	at = 20
	ae = 17960768
	a0 = ar
	a1 = ar
aE:
	cp = m.G1
	if cp == 2 {
		goto aF
	}
	a2 = ar
aG:
	cw = m.G1
	if cw == 0 {
		goto aH
	}
	av = a0
	aw = a1
aI:
	cB = m.G1
	a4 = 0
	if base.B2i32(cB == a4)|base.B2i32(a2 == a4) != 0 {
		goto aJ
	}
	a5 = ae
aK:
	cE = m.G1
	if cE == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	cO = m.G1
	if cO == a7 {
		j = c
		k = ad
		l = aq
		n = g
		o = u
		p = J
		q = d
		r = h
		s = a7
		goto a
	}
	f = a6
	goto S
aD:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	co = *(*int32)(unsafe.Add(a, uint32(K)+16))
	as = ck
	at = cl
	ae = cm
	a0 = co
	a1 = cn
	goto aE
aM:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = av
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	a6 = 0
	goto g
aF:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a2 = cv
	goto aG
aH:
	cx = m.G0
	au = cx - 16
	m.G0 = au
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a3
	cy = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+328)))
	av = cA
	aw = au
	goto aI
aJ:
	m.StepsLeft = b - 1
	cC = Fn4368(m, av, as, at, ae)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aM
	}
	a5 = cC
	goto aK
aL:
	m.G0 = aw + 16
	a6 = a5
	goto g
T:
	z = f + 20
	N = *(*int32)(unsafe.Add(a, uint32(f+16)))
	O = N & 1
	if O == 0 {
		goto aN
	}
	v = z
aO:
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(v+16))) = a8
	*(*int64)(unsafe.Add(a, uint32(v+8))) = 8589934592
	if f == a8 {
		X = z
		Y = v
		Z = g
		C = f
		aa = N
		ab = O
		goto e
	}
	if f&3 != 0 {
		X = z
		Y = v
		Z = g
		C = f
		aa = N
		ab = O
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR&31 != 12 {
		X = z
		Y = v
		Z = g
		C = f
		aa = N
		ab = O
		goto e
	}
	a9 = N & -2
	P = z
	ax = a9
	Q = a9
	R = O
	goto U
aN:
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	v = cQ
	goto aO
V:
	af = ax
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 17960768 {
		aA = af
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if ay != 0 {
		af = ay
		goto aP
	}
	az = ay
	goto W
X:
	m.StepsLeft = b - 1
	Fn3913(m, Q, 17960768)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = P
		l = az
		n = g
		o = f
		p = Q
		q = d
		r = R
		s = 2
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if R == 0 {
		goto aQ
	}
	A = P
aR:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	if cY&2 != 0 {
		be = A
		bf = aA
		bg = g
		bh = f
		bi = Q
		bj = R
		goto au
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(A))) = dJ
	ba = g + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cZ
	bb = g + 8
	dK = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	bk = c
	bl = d
	bm = f
	goto f
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	A = cX
	goto aR
ac:
	m.StepsLeft = b - 1
	Fn3914(m, B, 16829325)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		j = c
		k = B
		l = S
		n = T
		o = U
		p = V
		q = d
		r = W
		s = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c4 = *(*int32)(unsafe.Add(a, _consts[51]))
	ag = c4
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3887(m, ag, 16981651, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		j = c
		k = ag
		l = aB
		n = aC
		o = aD
		p = aE
		q = d
		r = aF
		s = 4
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	c9 = *(*int32)(unsafe.Add(a, _consts[52]))
	ah = c9
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3887(m, ah, 16981349, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = c
		k = ah
		l = aG
		n = aH
		o = aI
		p = aJ
		q = d
		r = aK
		s = 5
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn3914(m, C, 16829325)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = c
		k = X
		l = Y
		n = Z
		o = C
		p = aa
		q = d
		r = ab
		s = 6
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dh = *(*int32)(unsafe.Add(a, _consts[51]))
	aL = dh
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16981651, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = c
		k = aL
		l = bf
		n = bg
		o = bh
		p = bi
		q = d
		r = bj
		s = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return aM
y:
	m.StepsLeft = b - 1
	Fn3997(m, ac)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aN = ac
		aO = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, ae, c, g, h, q, bC, bD, af, aq, bE, bF, bG, c1 int32
	var c2, c3, c4, c5, c6, c7, r, c8, c9, bH, bI, bJ, da, bK, db, a1 int32
	var a2, d, v, s, dc, bL, dd, de, j, df, dg, ar, dh, di, as, bM int32
	var bN, bO, N, bP, bQ, w, dj, dk, a3, dl, at, dm, dn, bR, do, au int32
	var dp, dq, dr, bS, ds, dt, av, bT, bU, bV, bW, O, P, aw, du, ax int32
	var dv, dw, ag, bX, dx, bY, bZ, b0, a4, a5, a6, b1, Q, R, dy, dz int32
	var b2, b3, dA, a7, ay, dB, dC, dD, dE, dF, dG, b4, dH, dI, ah, ai int32
	var dJ, dK, dL, dM, dN, dO, dP, a8, dQ, b5, dR, b6, b7, dS, dT, a9 int32
	var dU, az, dV, dW, ba, dX, dY, b8, dZ, b9, d0, ca, cb, cc, d1, d2 int32
	var d3, d4, d5, d6, cd, d7, d8, d9, bb, ea, ce, aA, aj, eb, cf, ec int32
	var ed, ee, i, ef, eg, l, cg, k, t, S, u, eh, ak, aB, ei, T int32
	var aC, aD, al, am, an, ch, ci, cj, ck, bc, aE, aF, aG, aH, ej, ao int32
	var U, ap, bd, aI, aJ, ek, be, aK, aL, aM, cl, bf, bg, cm, cn, n int32
	var aN, x, aO, aP, aQ, aR, aS, V, el, co, aT, em, cp, aU, bh, aV int32
	var aW, en, aX, bi, cq, eo, cr, cs, ct, cu, W, X, y, Y, Z, aa int32
	var ab, z, ac, ad, ep, bj, eq, er, es, et, eu, bk, ev, ew, ex, o int32
	var cv, bl, ey, ez, eA, eB, eC, eD, eE, bm, eF, eG, cw, cx, eH, bn int32
	var bo, eI, cy, bp, eJ, eK, A, eL, bq, eM, eN, eO, eP, cz, eQ, cA int32
	var cB, eR, cC, cD, cE, eS, eT, eU, eV, eW, eX, br, eY, eZ, e0, bs int32
	var e1, bt, e2, e3, e4, e5, e6, e7, e8, aY, e9, fa, fb, fc, bu, bv int32
	var bw, bx, fd, fe, ff, fg, fh, fi, fj, by, fk, fl, bz, fm, fn, aZ int32
	var bA, fo, cF, cG, fp, fq, bB, fr, cH, fs, ft, cI, cJ, fu, fv, fw int32
	var fx, fy, fz, a0, fA, fB, fC, fD, fE, B, C, D, E, F, G, H int32
	var I, J, K, L, fF, fG, fH, fI, fJ, fK, f, fL, fM, fN int32
	_ = en
	p = 0
	cK = m.G1
	if cK == 2 {
		goto n
	}
	ae = l0
	c = l1
	g = l2
	h = l3
	q = l4
	bC = p
	bD = p
	af = p
	aq = p
	bE = p
	bF = p
	bG = p
o:
	c1 = m.G1
	if c1 == 2 {
		goto p
	}
	r = p
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	a1 = bC
	a2 = bD
	d = bE
	v = bF
	s = bG
s:
	dc = m.G1
	bL = 0
	if base.B2i32(dc == bL)|base.B2i32(r == bL) != 0 {
		goto t
	}
	j = a2
u:
	df = m.G1
	if df == 0 {
		goto v
	}
	ar = a1
w:
	dh = m.G1
	if dh == 0 {
		goto x
	}
	bO = ar
	N = af
	bP = aq
y:
	bQ = bO
	w = bP
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto A
	}
	at = bQ
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	au = at
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	bS = au
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	bV = bS
	bW = w
H:
	O = bV
	P = N
	aw = bW
c:
	du = m.G1
	if du != 0 {
		goto I
	}
	ax = 0
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	b1 = g
	Q = h
	R = ax
L:
	dy = m.G1
	if dy|q == 0 {
		goto M
	}
	a7 = b1
	ay = q
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	ce = a7
P:
	aA = ce
	aj = ay
Q:
	eb = m.G1
	if R != 0 {
		goto R
	}
	cf = 1
S:
	if cf == 0 {
		aE = aA
		aF = Q
		aG = aj
		aH = R
		goto d
	}
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(r == 4) != 0 {
		goto T
	}
	i = R
U:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	aE = aA
	aF = Q
	aG = aj
	aH = i
d:
	ej = m.G1
	if ej == 0 {
		goto W
	}
	ao = aE
	U = aF
	ap = aG
	bd = O
	aI = aH
	aJ = s
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	n = ao
	aN = U
	x = ap
	aO = bd
	aP = j
	aQ = P
	aR = aI
	aS = d
	V = aJ
e:
	el = m.G1
	if el == 0 {
		goto Z
	}
	ct = c
	cu = aN
aa:
	W = ct
	X = n
	y = cu
	Y = x
	Z = aO
	aa = aP
	ab = aQ
	z = aR
	ac = aS
	ad = V
b:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(r == 5) != 0 {
		goto ab
	}
	bt = W
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
ae:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(r == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 48
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = cP
	c = c0
	g = cQ
	h = cR
	q = cS
	bC = cT
	bD = cU
	af = cV
	aq = cW
	bE = cX
	bF = cY
	bG = cZ
	goto o
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = L
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = K
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 48
	m.StepsLeft = b
	return 0
p:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	r = c7
	goto q
r:
	c9 = m.G0
	bH = c9 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = bI << 2
	da = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bK = bJ + da
	db = *(*int32)(unsafe.Add(a, uint32(bK)))
	a1 = bJ
	a2 = bK
	d = db
	v = bH
	s = bI
	goto s
t:
	m.StepsLeft = b - 1
	dd = Fn5503(m, ae, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		B = c
		C = g
		D = h
		E = q
		F = a1
		G = a2
		H = af
		I = aq
		J = d
		K = s
		L = 0
		goto a
	}
	j = dd
	goto u
v:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ar = base.B2i32(dg != 142)
	goto w
x:
	if ar != 0 {
		O = ar
		P = af
		aw = aq
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	as = di + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = base.B2i32(uint32(bM) <= uint32(as))
	if uint32(bM) <= uint32(as) {
		O = bN
		P = af
		aw = as
		goto c
	}
	bO = bN
	N = g + 4
	bP = as
	goto y
A:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	a3 = *(*int32)(unsafe.Add(a, uint32(dk+w<<2)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dl != 142 {
		O = a3
		P = N
		aw = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	at = a3
	goto B
C:
	m.StepsLeft = b - 1
	dn = Fn5503(m, ae, at, c)
	a = m.M
	b = m.StepsLeft
	bR = 1
	do = m.G1
	if do == bR {
		B = c
		C = g
		D = h
		E = q
		F = at
		G = j
		H = N
		I = w
		J = d
		K = s
		L = bR
		goto a
	}
	au = dn
	goto D
E:
	m.StepsLeft = b - 1
	dq = Fn7526(m, j, au)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		B = c
		C = g
		D = h
		E = q
		F = au
		G = j
		H = N
		I = w
		J = d
		K = s
		L = 2
		goto a
	}
	bS = dq
	goto F
G:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	av = dt + 1
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = base.B2i32(uint32(av) < uint32(bT))
	if uint32(av) < uint32(bT) {
		bQ = bU
		w = av
		goto z
	}
	bV = bU
	bW = av
	goto H
I:
	ax = aw
	goto J
K:
	if s != 0 {
		a4 = g
		a5 = h
		a6 = ax
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = dw + 1
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = base.B2i32(ag != bX)
	if ag != bX {
		a4 = dx
		a5 = ag
		a6 = ax
		goto i
	}
	bY = 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b0 = base.B2i32(bZ == 48)
	if bZ == 48 {
		aE = b0
		aF = ag
		aG = q
		aH = bY
		goto d
	}
	a4 = b0
	a5 = ag
	a6 = bY
i:
	b1 = a4
	Q = a5
	R = a6
	goto L
M:
	dz = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dz+336)))
	b3 = base.B2i32(base.B2i32(b2 == 18089772) == 0)
	if base.B2i32(b2 == 18089772) == 0 {
		aA = b3
		aj = q
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = b3
	ay = dA
	goto N
O:
	dC = m.G1
	if dC == 2 {
		goto ai
	}
	ah = j
	ai = ay
aj:
	dJ = m.G1
	if dJ == 2 {
		goto ak
	}
	a8 = 0
al:
	dQ = m.G1
	if ai != 0 {
		goto am
	}
	b5 = 1
an:
	if b5 != 0 {
		goto ao
	}
	az = ah
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	ba = ai
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(a8 == 1) != 0 {
		goto as
	}
	b9 = az
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ea = m.G1
	if ea == 1 {
		B = c
		C = a7
		D = Q
		E = ay
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 3
		goto a
	}
	ce = bb
	goto P
ai:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(b4)))
	dI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ah = dH
	ai = dI
	goto aj
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = cc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bb = 0
	goto f
ak:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a8 = dP
	goto al
am:
	b5 = dQ
	goto an
ao:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(a8 == b6) != 0 {
		goto av
	}
	a9 = ah
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	az = a9
	goto ap
av:
	b7 = 0
	m.StepsLeft = b - 1
	dS = Fn3491(m, ah, b7)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ca = ah
		cb = ai
		cc = b7
		goto j
	}
	a9 = dS
	goto aw
ax:
	bb = a9
	goto f
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(ai+68)))
	ba = dW & 16777215
	goto ar
as:
	m.StepsLeft = b - 1
	dY = Fn3491(m, az, ba)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dZ = m.G1
	if dZ == b8 {
		ca = az
		cb = ba
		cc = b8
		goto j
	}
	b9 = dY
	goto at
au:
	bb = b9
	goto f
R:
	cf = eb
	goto S
T:
	m.StepsLeft = b - 1
	ed = Fn6856(m, j)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		B = c
		C = aA
		D = Q
		E = aj
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 4
		goto a
	}
	i = ed
	goto U
V:
	eg = base.B2i32(i == 2)
	if i == 2 {
		aE = eg
		aF = Q
		aG = aj
		aH = i
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	cg = 8
	k = *(*int32)(unsafe.Add(a, uint32(d+cg)))
	t = *(*int32)(unsafe.Add(a, uint32(c+60)))
	S = *(*int32)(unsafe.Add(a, uint32(t+cg)))
	u = *(*int32)(unsafe.Add(a, uint32(c+112)))
	eh = *(*int32)(unsafe.Add(a, uint32(S+u<<2)))
	if uint32(k) < uint32(eh) {
		ao = k
		U = u
		ap = l
		bd = S
		aI = i
		aJ = t
		goto X
	}
	ak = u + 1
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ak) < uint32(aB) {
		goto ay
	}
az:
	W = c
	X = k
	y = u + l
	Y = l
	Z = S
	aa = ak
	ab = aB
	z = i
	ac = d
	ad = t
	goto b
aA:
	T = u + 9
	if uint32(T) < uint32(aB) {
		goto aB
	}
	aC = aB
aC:
	if uint32(aC) <= uint32(ak) {
		n = k
		aN = u
		x = l
		aO = S
		aP = ak
		aQ = aC
		aR = i
		aS = T
		V = t
		goto e
	}
	aD = aC - 1
	al = u
	am = S + u<<2 + 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(k) < uint32(an) {
		goto aE
	}
	if k == an {
		goto aF
	}
	ck = am + 4
	bc = al + 1
	if aD != bc {
		al = bc
		am = ck
		goto aD
	}
	n = k
	aN = bc
	x = l
	aO = ck
	aP = an
	aQ = aD
	aR = i
	aS = T
	V = t
	goto e
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(ak<<2+S)))
	if uint32(ei) <= uint32(k) {
		goto aA
	}
	goto az
aB:
	aC = T
	goto aC
aE:
	ch = c + 112
	*(*int32)(unsafe.Add(a, uint32(ch))) = al
	W = ch
	X = k
	y = al + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
aF:
	ci = c + 112
	cj = al + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	W = ci
	X = k
	y = cj + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
W:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
Y:
	be = U - 8
	if uint32(U) < uint32(be) {
		goto aG
	}
	aK = be
aH:
	aL = U
	aM = bd + U<<2 - 4
	cl = be
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aL) <= uint32(aK) {
		n = ao
		aN = aL
		x = ap
		aO = aM
		aP = cl
		aQ = aK
		aR = aI
		aS = d
		V = aJ
		goto e
	}
	bf = aL - 1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	cm = aM - 4
	if uint32(ao) < uint32(bg) {
		aL = bf
		aM = cm
		cl = bg
		goto aI
	}
	cn = c + 112
	*(*int32)(unsafe.Add(a, uint32(cn))) = bf
	W = cn
	X = ao
	y = bf + ap
	Y = ap
	Z = cm
	aa = bg
	ab = aK
	z = aI
	ac = d
	ad = aJ
	goto b
aG:
	aK = 0
	goto aH
Z:
	co = 8
	aT = v + co
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	cp = *(*int32)(unsafe.Add(a, uint32(V+co)))
	aU = 0
	bh = em - 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(uint32(bh-aU)>>1) + aU
	aW = *(*int32)(unsafe.Add(a, uint32(cp+aV<<2)))
	if n == aW {
		goto aK
	}
	en = base.B2i32(uint32(aW) < uint32(n))
	if uint32(aW) < uint32(n) {
		goto aL
	}
	aX = aU
aM:
	if uint32(aW) < uint32(n) {
		goto aN
	}
	bi = aV - 1
aO:
	if uint32(aX) <= uint32(bi) {
		aU = aX
		bh = bi
		goto aJ
	}
	cq = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cq + x
	eo = *(*int32)(unsafe.Add(a, uint32(cp+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = n - eo
aP:
	cr = c + 112
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs - x
	ct = cr
	cu = cs
	goto aa
aK:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = x + aV
	goto aP
aL:
	aX = aV + 1
	goto aM
aN:
	bi = bh
	goto aO
ab:
	bj = 0
	eq = m.G1
	if eq == 2 {
		goto aQ
	}
	o = z
	cv = bj
	bl = bj
aR:
	ey = m.G1
	if ey == 2 {
		goto aS
	}
	bm = bj
aT:
	eF = m.G1
	if eF == 0 {
		goto aU
	}
	bo = cv
aV:
	eI = m.G1
	cy = 0
	if base.B2i32(eI == cy)|base.B2i32(bm == cy) != 0 {
		goto aW
	}
	A = bo
aX:
	eL = m.G1
	if eL != 0 {
		goto aY
	}
	bq = base.B2i32(A == 0)
aZ:
	eM = m.G1
	if eM == 0 {
		goto a0
	}
a1:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(bm == 1) != 0 {
		goto a2
	}
	cA = A
a3:
	cB = cA
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e1 = m.G1
	if e1 == 1 {
		B = W
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 5
		goto a
	}
	bt = bs
	goto ac
aQ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bk)))
	ew = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	o = ev
	cv = ex
	bl = ew
	goto aR
k:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cE
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(br))) = o
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cD
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bs = 0
	goto g
aS:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bm = eE
	goto aT
aU:
	eG = base.B2i32(o == 0)
	if o == 0 {
		bn = eG
		goto h
	}
	cw = o & 3
	if cw != 0 {
		bn = cw
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	eH = base.B2i32(cx&31 != 5)
	if cx&31 != 5 {
		bn = eH
		goto h
	}
	bs = o
	goto g
h:
	bo = bn
	goto aV
aW:
	bp = 0
	m.StepsLeft = b - 1
	eJ = Fn8516(m, o, 3473, bp, bp)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cC = bo
		cD = bl
		cE = bp
		goto k
	}
	A = eJ
	goto aX
aY:
	bq = bl
	goto aZ
a0:
	if bq != 0 {
		goto l
	}
	if A&3 != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if eN&31 == 5 {
		cB = A
		goto a4
	}
l:
	goto a1
a2:
	m.StepsLeft = b - 1
	eP = Fn5963(m, o)
	a = m.M
	b = m.StepsLeft
	cz = 1
	eQ = m.G1
	if eQ == cz {
		cC = A
		cD = bq
		cE = cz
		goto k
	}
	cA = eP
	goto a3
a5:
	bs = cB
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	goto ae
af:
	e4 = m.G1
	if e4 == 2 {
		goto a6
	}
	bu = ae
	bv = y
	bw = 16994009
	bx = v
a7:
	fd = m.G1
	if fd == 2 {
		goto a8
	}
	by = 0
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	aZ = bu
	bA = bx
bb:
	fo = m.G1
	cF = 0
	if base.B2i32(fo == cF)|base.B2i32(by == cF) != 0 {
		goto bc
	}
	bB = aZ
bd:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(by == 1) != 0 {
		goto be
	}
bf:
	ft = m.G1
	if ft == 0 {
		goto bg
	}
bh:
	fD = m.G1
	if fD == 1 {
		B = bt
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 6
		goto a
	}
	goto ag
a6:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bu = e9
	bv = fa
	bw = fb
	bx = fc
	goto a7
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cI
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bA
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	goto bh
a8:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	by = fj
	goto a9
ba:
	fl = m.G0
	bz = fl - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bx
	m.StepsLeft = b - 1
	fm = Fn5558(m, bu)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aZ = fm
	bA = fn
	goto bb
bc:
	cG = 0
	m.StepsLeft = b - 1
	fp = Fn3886(m, 2, aZ, bv, -1, cG, bw, bA)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		cI = aZ
		cJ = cG
		goto m
	}
	bB = fp
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4016(m, bB)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fs = m.G1
	if fs == cH {
		cI = bB
		cJ = cH
		goto m
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dP, dQ, dR, dS, dT, c, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, X, bc, aq, ar, bd, cb int32
	var be, bf, bg, bh, cc, bi, bj, bk, bl, cd, ce, bm, cf, ed, ee, ef int32
	var eg, eh, ei, ej, n, ek, cg, as, ch, el, ci, cj, at, au, av, Y int32
	var bn, em, ck, en, eo, ep, eq, er, es, et, aw, eu, ev, ew, ex, ey int32
	var ez, eA, eB, cl, cm, eC, eD, cn, eE, eF, eG, eH, eI, eJ, co, eK int32
	var eL, eM, eN, eO, cp, eP, k, eQ, bo, cq, cr, cs, o, K, Z, ct int32
	var cu, ax, f, aa, l, g, ab, eR, cv, O, bp, eS, cw, eT, eU, cx int32
	var cy, cz, bq, br, eV, P, eW, eX, eY, eZ, e0, Q, e1, e2, e3, e4 int32
	var e5, e6, i, cA, cB, ay, bs, az, e7, e8, e9, fa, fb, fc, fd, bt int32
	var fe, bu, ff, cC, cD, aA, bv, fg, bw, bx, by, cE, fh, ac, aB, aC int32
	var aD, aE, fi, cF, fj, fk, bz, fl, bA, bB, bC, bD, bE, fm, fn, cG int32
	var fo, cH, aF, fp, cI, cJ, cK, cL, cM, cN, fq, fr, fs, ft, fu, fv int32
	var R, fw, fx, fy, cO, cP, fz, cQ, fA, cR, fB, cS, fC, bF, bG, aG int32
	var aH, fD, fE, fF, cT, fG, v, p, bH, aI, fH, aJ, ad, fI, bI, fJ int32
	var bJ, bK, w, q, bL, fK, bM, fL, fM, fN, fO, fP, bN, fQ, fR, fS int32
	var r, cU, cV, fT, fU, fV, fW, fX, fY, fZ, aK, f0, f1, cW, bO, S int32
	var f2, f3, f4, ae, f5, cX, f6, cY, f7, f8, bP, f9, aL, ga, cZ, gb int32
	var c0, gc, bQ, gd, aM, ge, gf, gg, c1, gh, gi, c2, c3, gj, bR, bS int32
	var bT, gk, gl, gm, gn, gp, gq, bU, gr, gs, gt, c4, gu, s, gv, c5 int32
	var gw, gx, c6, aN, t, gy, c7, gz, c8, gA, gB, gC, gD, c9, da, af int32
	var ag, gE, db, gF, bV, gG, gH, gI, gJ, gK, dc, gL, gM, h, dd, gN int32
	var gO, gP, gQ, gR, gS, gT, bW, gU, de, df, dg, bX, gV, gW, gX, bY int32
	var gY, dh, gZ, g0, aO, g1, g2, di, g3, dj, aP, g4, dk, dl, g5, g6 int32
	var g7, g8, g9, ha, dm, hb, hc, hd, dn, he, do, aQ, hf, aR, hg, hh int32
	var hi, hj, hk, aS, hl, hm, hn, ho, j, dp, dq, ah, hp, hq, hr, hs int32
	var ht, hu, hv, T, hw, hx, dr, ds, aT, bZ, hy, dt, b0, hz, du, hA int32
	var hB, u, hC, aU, hD, aV, dv, dw, ai, b1, hE, hF, dx, hG, aj, hH int32
	var hI, hJ, aW, aX, hK, hL, hM, dy, L, U, V, W, hN, hO, hP, aY int32
	var hQ, hR, hS, dz, hT, ak, al, am, an, ao, hU, hV, hW, hX, hY, hZ int32
	var aZ, h0, h1, h2, dA, h3, ap, h4, dB, h5, h6, h7, h8, h9, b2, ia int32
	var ib, ic, b3, b4, a0, id, ie, ig, ih, ii, ij, ik, il, dC, dD, im int32
	var in, dE, io, ip, iq, ir, is, it, iu, b5, iv, iw, ix, dF, iy, a1 int32
	var iz, b6, a2, iA, dG, a3, a4, a5, a6, iB, iC, iD, b7, iE, a7, a8 int32
	var a9, N, iF, iG, iH, dH, dI, ba, iI, dJ, dK, dL, dM, dN, bb, b8 int32
	var b9, ca, iJ, iK, iL, dO, iM, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, iN, iO, iP, iQ, iR, iS, d, iT, iU, iV int32
	e = 0
	dP = m.G1
	if dP == 2 {
		goto w
	}
	X = l0
	bc = l1
	aq = l2
	ar = l3
	bd = l4
	cb = e
	be = e
	bf = e
	bg = e
	bh = e
	cc = e
	bi = e
	bj = e
	bk = e
	bl = e
	cd = e
	ce = e
	bm = e
	cf = e
x:
	ed = m.G1
	if ed == 2 {
		goto y
	}
	n = e
z:
	ek = m.G1
	if ek == 0 {
		goto A
	}
	at = cb
	au = cc
	av = cd
	Y = ce
	bn = cf
B:
	em = m.G1
	ck = 0
	if base.B2i32(em == ck)|base.B2i32(n == ck) != 0 {
		goto C
	}
	k = bk
D:
	eQ = m.G1
	if eQ == 0 {
		goto E
	}
	cq = bg
	cr = bi
	cs = bj
	o = bm
F:
	K = X
	Z = bc
	ct = at
	cu = be
	ax = bf
	f = cq
	aa = bh
	l = cr
	g = cs
	ab = bl
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto H
	}
	O = ct
	bp = cu
I:
	eS = m.G1
	if eS == 0 {
		goto J
	}
	bq = O
	br = bp
K:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	cQ = Z
M:
	fA = m.G1
	if fA == 0 {
		goto N
	}
	bF = K
	bG = cQ
	aG = bq
	aH = br
O:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
	cT = bF
Q:
	fG = m.G1
	if fG == 0 {
		goto R
	}
	v = cT
	p = bG
	bH = aG
	aI = aH
j:
	fH = m.G1
	if fH == 0 {
		goto S
	}
	w = bH
	q = aI
	bL = ax
T:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
	s = ab
V:
	gv = m.G1
	if gv == 0 {
		goto W
	}
	aN = bL
	t = aa
X:
	gy = m.G1
	if gy == 0 {
		goto Y
	}
	af = w
	ag = aN
Z:
	gE = m.G1
	if af != 0 {
		goto aa
	}
	db = 1
ab:
	if db != 0 {
		goto ac
	}
	aQ = q
ad:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	ap = af
af:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
	a1 = aQ
ah:
	iz = m.G1
	if iz == 0 {
		goto ai
	}
	a3 = ap
	a4 = a1
	a5 = ag
	a6 = f
aj:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
	b7 = a3
al:
	iE = m.G1
	if iE == 0 {
		bb = b7
		b8 = a4
		b9 = a5
		ca = a6
		goto am
	}
	a7 = b7
	a8 = a4
	a9 = a5
	N = a6
d:
	iF = m.G1
	if iF == 0 {
		goto an
	}
	dK = a7
	dL = a8
	dM = a9
	dN = N
ao:
	bb = dK
	b8 = dL
	b9 = dM
	ca = dN
am:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(n == 8) != 0 {
		goto ap
	}
	dO = b8
aq:
	iM = m.G1
	if iM == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
w:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 76
	dT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dU
	bc = ec
	aq = dV
	ar = dW
	bd = dX
	cb = dY
	be = dZ
	bf = d0
	bg = d1
	bh = d2
	cc = d3
	bi = d4
	bj = d5
	bk = d8
	bl = d9
	cd = d6
	ce = d7
	bm = ea
	cf = eb
	goto x
a:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = J
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bn
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 76
	m.StepsLeft = b
	return
y:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	n = ej
	goto z
A:
	cg = *(*int32)(unsafe.Add(a, uint32(X+24)))
	as = *(*int32)(unsafe.Add(a, uint32(X+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	if ch&8192 != 0 {
		goto as
	}
	el = *(*int32)(unsafe.Add(a, uint32(as+12)))
	ci = el
at:
	cj = 12
	at = ci
	au = as
	av = cg
	Y = as + cj
	bn = cg + cj
	goto B
as:
	ci = int32(uint32(ch)>>15) & 127
	goto at
C:
	en = m.G1
	if en == 2 {
		goto au
	}
	aw = at
av:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto aw
	}
	cl = 0
ax:
	if base.B2i32(eu == 0)|base.B2i32(cl == 0) != 0 {
		goto ay
	}
	cn = aw
az:
	eE = m.G1
	if eE == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		x = X
		y = bc
		z = at
		A = be
		B = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		J = 0
		goto a
	}
	k = cp
	goto D
au:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aw = et
	goto av
aB:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cm
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + co
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aw
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + co
	cp = 0
	goto k
aw:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cl = eB
	goto ax
ay:
	cm = 0
	m.StepsLeft = b - 1
	eC = Fn2958(m, cm, aw)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aB
	}
	cn = eC
	goto az
aA:
	cp = cn
	goto k
E:
	bo = 0
	cq = bo
	cr = bo
	cs = bo
	o = au + 20
	goto F
H:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	O = cv
	bp = cv & 8192
	goto I
J:
	if bp == 0 {
		goto aC
	}
	cx = base.B2i32(uint32(g) < uint32(int32(uint32(O)>>15)&127))
	if uint32(g) < uint32(int32(uint32(O)>>15)&127) {
		v = K
		p = Z
		bH = cx
		aI = Y
		goto j
	}
	cy = cx
	cz = Y
aD:
	bq = cy
	br = cz
	goto K
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	eT = base.B2i32(cw <= g)
	if cw <= g {
		cy = O
		cz = eT
		goto aD
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	v = K
	p = Z
	bH = O
	aI = eU
	goto j
L:
	P = 0
	eW = m.G1
	if eW == 2 {
		goto aE
	}
	i = k
	cA = P
	cB = P
	ay = P
	bs = P
	az = P
aF:
	e7 = m.G1
	if e7 == 2 {
		goto aG
	}
	bt = P
aH:
	fe = m.G1
	if fe != 0 {
		goto aI
	}
	bu = base.B2i32(i == 0)
aJ:
	ff = m.G1
	if ff == 0 {
		goto aK
	}
	aA = bu
	bv = cB
aL:
	fg = m.G1
	if fg == 0 {
		goto aM
	}
	ac = aA
	aB = bv
	aC = ay
	aD = bs
	aE = az
aN:
	fi = m.G1
	cF = 0
	if base.B2i32(fi == cF)|base.B2i32(bt == cF) != 0 {
		goto aO
	}
	bz = aB
aP:
	fl = m.G1
	if fl == 0 {
		goto aQ
	}
aR:
	bA = ac
	bB = bz
	bC = aC
	bD = aD
	bE = aE
l:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bt == 1) != 0 {
		goto aS
	}
	cH = i
aT:
	aF = cH
e:
	fp = m.G1
	if fp == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cP = 1
	fz = m.G1
	if fz == cP {
		x = K
		y = Z
		z = bq
		A = br
		B = ax
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = cP
		goto a
	}
	cQ = cO
	goto M
aE:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 24
	e0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	i = e1
	cA = e2
	cB = e6
	ay = e3
	bs = e4
	az = e5
	goto aF
n:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cN
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cM
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	cO = 0
	goto m
aG:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bt = fd
	goto aH
aI:
	bu = cA
	goto aJ
aK:
	if bu != 0 {
		aF = i
		goto e
	}
	if i&3 != 0 {
		aF = i
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = cC & 2048
	if cD != 0 {
		aF = i
		goto e
	}
	aA = cC & 16789504
	bv = cD
	goto aL
aM:
	if aA != 0 {
		bA = aA
		bB = bv
		bC = ay
		bD = bs
		bE = az
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bx = i + 16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by <= bw {
		bA = bw
		bB = by
		bC = ay
		bD = bx
		bE = az
		goto l
	}
	cE = i + 20
	fh = *(*int32)(unsafe.Add(a, uint32(cE)))
	ac = bw
	aB = by
	aC = fh
	aD = bx
	aE = cE
	goto aN
aO:
	m.StepsLeft = b - 1
	fj = Fn4504(m, aC, ac, 4, aB)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		cI = ac
		cJ = aB
		cK = aC
		cL = aD
		cM = aE
		cN = 0
		goto n
	}
	bz = fj
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	goto aR
aS:
	m.StepsLeft = b - 1
	fn = Fn5968(m, i)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fo = m.G1
	if fo == cG {
		cI = bA
		cJ = bB
		cK = bC
		cL = bD
		cM = bE
		cN = cG
		goto n
	}
	cH = fn
	goto aT
aU:
	cO = aF
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(K+24))) = k
	cR = K + 16
	fB = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = K + 12
	fC = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	bF = cS
	bG = cR
	aG = fB
	aH = fC
	goto O
P:
	m.StepsLeft = b - 1
	fE = Fn3020(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		x = bF
		y = bG
		z = aG
		A = aH
		B = ax
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = 2
		goto a
	}
	cT = fE
	goto Q
R:
	m.StepsLeft = b
	return
S:
	aJ = 0
	ad = *(*int32)(unsafe.Add(a, uint32(aI+l)))
	fI = base.B2i32(ad == aJ)
	if ad == aJ {
		bJ = aJ
		bK = fI
		goto o
	}
	bI = ad & 3
	if bI != 0 {
		bJ = aJ
		bK = bI
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	bJ = base.B2i32(fJ&31 == 5)
	bK = bI
o:
	w = bJ
	q = ad
	bL = bK
	goto T
U:
	bM = 0
	fL = m.G1
	if fL == 2 {
		goto aV
	}
	r = q
	cU = bM
	cV = bM
aW:
	fT = m.G1
	if fT == 2 {
		goto aX
	}
	aK = bM
aY:
	f0 = m.G1
	if f0 == 0 {
		goto aZ
	}
	bO = cU
	S = cV
a0:
	f2 = m.G1
	if f2 == 0 {
		goto a1
	}
	ae = bO
a2:
	f5 = m.G1
	if ae != 0 {
		goto a3
	}
	cX = 1
a4:
	if cX != 0 {
		goto a5
	}
	aL = ae
a6:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aK == 1) != 0 {
		goto a7
	}
	bQ = r
a8:
	gd = m.G1
	if gd == 0 {
		goto a9
	}
	aM = bQ
ba:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aK == 2) != 0 {
		goto bb
	}
	c1 = aM
bc:
	gh = m.G1
	if gh == 0 {
		goto bd
	}
	c2 = c1
be:
	c3 = c2
bf:
	gj = m.G1
	if gj == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gu = m.G1
	if gu == 1 {
		x = v
		y = p
		z = w
		A = q
		B = bL
		C = f
		D = aa
		E = l
		F = g
		G = k
		H = ab
		I = o
		J = 3
		goto a
	}
	s = c4
	goto V
aV:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	fR = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	r = fQ
	cU = fS
	cV = fR
	goto aW
f:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bT
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = S
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	c4 = 0
	goto p
aX:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aK = fZ
	goto aY
aZ:
	f1 = m.G0
	cW = f1 - 16
	m.G0 = cW
	bO = base.B2i32(r == 0)
	S = cW
	goto a0
a1:
	if bO != 0 {
		goto q
	}
	if r&3 != 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f3&31 == 5 {
		c3 = r
		goto bf
	}
q:
	f4 = *(*int32)(unsafe.Add(a, _consts[53]))
	ae = f4
	goto a2
a3:
	cX = f5
	goto a4
a5:
	f6 = m.G1
	cY = 0
	if base.B2i32(f6 == cY)|base.B2i32(aK == cY) != 0 {
		goto bh
	}
	bP = ae
bi:
	f9 = m.G1
	if f9 == 0 {
		goto bj
	}
bk:
	aL = bP
	goto a6
bh:
	m.StepsLeft = b - 1
	f7 = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bR = r
		bS = ae
		bT = 0
		goto f
	}
	bP = f7
	goto bi
bj:
	*(*int32)(unsafe.Add(a, _consts[53])) = bP
	goto bk
a7:
	cZ = 0
	m.StepsLeft = b - 1
	gb = Fn8654(m, r, aL, cZ, cZ, r)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gc = m.G1
	if gc == c0 {
		bR = r
		bS = aL
		bT = c0
		goto f
	}
	bQ = gb
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bQ
	aM = S + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	gf = Fn7496(m, aM)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		bR = aM
		bS = aL
		bT = 2
		goto f
	}
	c1 = gf
	goto bc
bd:
	gi = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c2 = gi
	goto be
bg:
	m.G0 = S + 16
	c4 = c3
	goto p
W:
	c5 = s + 16
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gw&32 != 0 {
		goto bl
	}
	c6 = c5
bm:
	aN = base.B2i32(w == 0)
	t = c6
	goto X
bl:
	gx = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = gx
	goto bm
Y:
	if aN != 0 {
		goto g
	}
	switch p - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		a7 = w
		a8 = q
		a9 = aN
		N = f
		goto d
	default:
	}
g:
	gB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gB != 0 {
		goto r
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gC == 47 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
r:
	gD = *(*int32)(unsafe.Add(a, uint32(ar)))
	c9 = 0
	da = (base.B2i32(gD != c9) | w) & 1
	if da == c9 {
		goto bp
	}
bq:
	af = base.B2i32(w == 0)
	ag = da
	goto Z
bn:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gA = base.B2i32(c8 == 47)
	if c8 == 47 {
		a7 = w
		a8 = q
		a9 = gA
		N = f
		goto d
	}
	goto g
bo:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	gz = base.B2i32(c7 == 126)
	if c7 == 126 {
		goto g
	}
	a7 = w
	a8 = q
	a9 = gz
	N = f
	goto d
bp:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto bq
aa:
	db = gE
	goto ab
ac:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(n == 4) != 0 {
		goto br
	}
	do = q
bs:
	aQ = do
	goto ad
br:
	bV = 0
	gG = m.G1
	if gG == 2 {
		goto bt
	}
	h = q
	dd = bV
bu:
	gN = m.G1
	if gN == 2 {
		goto bv
	}
	bW = bV
bw:
	gU = m.G1
	if gU == 0 {
		goto bx
	}
	dg = bV
	bX = dd
by:
	gV = m.G1
	if gV == 0 {
		goto bz
	}
	bY = bX
bA:
	gY = m.G1
	dh = 0
	if base.B2i32(gY == dh)|base.B2i32(bW == dh) != 0 {
		goto bB
	}
	aO = h
bC:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bW == 1) != 0 {
		goto bD
	}
	dj = aO
bE:
	aP = dj
h:
	g4 = m.G1
	if g4 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		x = v
		y = p
		z = af
		A = q
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 4
		goto a
	}
	do = dn
	goto bs
bt:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(dc)))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	h = gL
	dd = gM
	goto bu
t:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dl
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dk
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bY
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	dn = 0
	goto s
bv:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bW = gT
	goto bw
bx:
	de = h & 3
	if h == 0 {
		goto i
	}
	if de != 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if df&16415 != 16389 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = df & -16411
i:
	dg = base.B2i32(h == 0)
	bX = de
	goto by
bz:
	if dg != 0 {
		aP = h
		goto h
	}
	if bX != 0 {
		aP = h
		goto h
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gW&8 != 0 {
		aP = h
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bY = gX
	goto bA
bB:
	m.StepsLeft = b - 1
	gZ = Fn7418(m, h, bY)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dk = h
		dl = 0
		goto t
	}
	aO = gZ
	goto bC
bD:
	m.StepsLeft = b - 1
	g2 = Fn5968(m, aO)
	a = m.M
	b = m.StepsLeft
	di = 1
	g3 = m.G1
	if g3 == di {
		dk = aO
		dl = di
		goto t
	}
	dj = g2
	goto bE
bF:
	dn = aP
	goto s
ae:
	aR = 0
	hg = m.G1
	if hg == 2 {
		goto bG
	}
	j = s
	dp = aR
	dq = aR
	ah = aR
bH:
	hp = m.G1
	if hp == 2 {
		goto bI
	}
	T = aR
bJ:
	hw = m.G1
	if hw == 0 {
		goto bK
	}
	aT = dp
	bZ = dq
bL:
	hy = m.G1
	if aT != 0 {
		goto bM
	}
	dt = 1
bN:
	b0 = 0
	hz = m.G1
	if base.B2i32(hz == b0)|base.B2i32(T == b0) != 0 {
		goto bO
	}
	du = b0
bP:
	if du != 0 {
		goto bQ
	}
	u = bZ
bR:
	hC = m.G1
	if hC != 0 {
		goto bS
	}
	aU = base.B2i32(u&-3 == 0)
bT:
	hD = m.G1
	if hD == 0 {
		goto bU
	}
	ai = aU
	b1 = ah
bV:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(T == 1) != 0 {
		goto bW
	}
	aj = b1
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	aW = ai
	aX = u
bZ:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(T == 2) != 0 {
		goto b0
	}
	dy = j
b1:
	L = dy
	U = aW
	V = aX
	W = aj
c:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(T == 3) != 0 {
		goto b2
	}
	aY = L
b3:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(T == 4) != 0 {
		goto b4
	}
	dz = aY
b5:
	hT = m.G1
	if hT == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h3 = m.G1
	if h3 == 1 {
		x = v
		y = p
		z = af
		A = aQ
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 5
		goto a
	}
	ap = dA
	goto af
bG:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 16
	hk = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	hm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	j = hl
	dp = hm
	dq = ho
	ah = hn
	goto bH
b:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = ao
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = an
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 16
	dA = 0
	goto u
bI:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	T = hv
	goto bJ
bK:
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	dr = 127
	ds = int32(uint32(hx)>>22) & dr
	aT = base.B2i32(ds != dr)
	bZ = ds
	goto bL
bM:
	dt = hy
	goto bN
bO:
	du = dt
	goto bP
bQ:
	m.StepsLeft = b - 1
	hA = Fn3462(m, j)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		ak = j
		al = aT
		am = bZ
		an = ah
		ao = 0
		goto b
	}
	u = hA
	goto bR
bS:
	aU = aT
	goto bT
bU:
	if aU != 0 {
		L = j
		U = aU
		V = u
		W = ah
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[54]))
	if aV == u {
		L = j
		U = aV
		V = u
		W = ah
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	dw = base.B2i32(dv == 0)
	if dv == 0 {
		L = j
		U = aV
		V = u
		W = dw
		goto c
	}
	ai = aV
	b1 = dw
	goto bV
bW:
	m.StepsLeft = b - 1
	hF = Fn7432(m, j)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hG = m.G1
	if hG == dx {
		ak = j
		al = ai
		am = u
		an = b1
		ao = dx
		goto b
	}
	aj = hF
	goto bX
bY:
	if aj != 0 {
		L = j
		U = ai
		V = u
		W = aj
		goto c
	}
	m.StepsLeft = b - 1
	hI = Fn3469(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hJ = Fn3469(m, ai)
	a = m.M
	b = m.StepsLeft
	aW = hJ
	aX = hI
	goto bZ
b0:
	m.StepsLeft = b - 1
	hL = Fn7456(m, j, aX, aW)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		ak = j
		al = aW
		am = aX
		an = aj
		ao = 2
		goto b
	}
	dy = hL
	goto b1
b2:
	m.StepsLeft = b - 1
	hO = Fn4178(m, L)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		ak = L
		al = U
		am = V
		an = W
		ao = 3
		goto b
	}
	aY = hO
	goto b3
b4:
	m.StepsLeft = b - 1
	hR = Fn7462(m, aY)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		ak = aY
		al = U
		am = V
		an = W
		ao = 4
		goto b
	}
	dz = hR
	goto b5
b6:
	dA = dz
	goto u
ag:
	dB = 2
	h5 = m.G1
	if h5 == dB {
		goto b7
	}
	b3 = ap
	b4 = 0
	a0 = dB
b8:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto b9
	}
	dC = 0
ca:
	if base.B2i32(id == 0)|base.B2i32(dC == 0) != 0 {
		goto cb
	}
	dE = a0
cc:
	io = m.G1
	if io == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iy = m.G1
	if iy == 1 {
		x = v
		y = p
		z = ap
		A = aQ
		B = ag
		C = f
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 6
		goto a
	}
	a1 = dF
	goto ah
b7:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 12
	h9 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(b2)))
	ib = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b3 = ib
	b4 = ic
	a0 = ia
	goto b8
ce:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = dD
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a0
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	dF = 0
	goto v
b9:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dC = il
	goto ca
cb:
	dD = 0
	m.StepsLeft = b - 1
	im = Fn4201(m, a0, b3, b4, dD)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto ce
	}
	dE = im
	goto cc
cd:
	dF = dE
	goto v
ai:
	if a1 == 2 {
		goto cf
	}
	b6 = a1
cg:
	a2 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	iA = base.B2i32(f < a2)
	if f < a2 {
		goto ch
	}
	dG = f
ci:
	a3 = b6
	a4 = a2
	a5 = iA
	a6 = dG
	goto aj
cf:
	b6 = ap
	goto cg
ch:
	dG = a2
	goto ci
ak:
	m.StepsLeft = b - 1
	iC = Fn7416(m, a3)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		x = v
		y = p
		z = a3
		A = a4
		B = a5
		C = a6
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 7
		goto a
	}
	b7 = iC
	goto al
an:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if iG&32 != 0 {
		goto cj
	}
	iH = *(*int32)(unsafe.Add(a, uint32(av+20)))
	dH = iH
ck:
	dI = *(*int32)(unsafe.Add(a, uint32(dH+l)))
	ba = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	iI = base.B2i32(N < ba)
	if N < ba {
		goto cl
	}
	dJ = N
cm:
	dK = dI
	dL = ba
	dM = iI
	dN = dJ
	goto ao
cj:
	dH = bn
	goto ck
cl:
	dJ = ba
	goto cm
ap:
	m.StepsLeft = b - 1
	iK = Fn2972(m, k, bb)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		x = v
		y = p
		z = bb
		A = b8
		B = b9
		C = ca
		D = t
		E = l
		F = g
		G = k
		H = s
		I = o
		J = 8
		goto a
	}
	dO = iK
	goto aq
ar:
	K = v
	Z = p
	ct = bb
	cu = dO
	ax = b9
	f = ca
	aa = t
	l = l + 4
	g = g + 1
	ab = s
	goto G
}
func Fn6425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cm, cn, co, cp, cq, j, cr, cs, ct, cu, cv, cw, y, k, a8 int32
	var a9, ba, l, cx, cy, cz, cA, cB, cC, cD, e, cE, cF, bb, cG, ap int32
	var bc, bd, cH, cI, aq, c, z, A, cJ, be, cK, bf, cL, cM, cN, cO int32
	var cP, K, cQ, cR, cS, cT, n, ar, f, as, cU, cV, cW, cX, cY, cZ int32
	var c0, L, c1, c2, bg, o, bh, c3, c4, bi, at, c5, c6, c7, c8, c9 int32
	var au, da, db, dc, B, bj, bk, dd, de, df, dg, dh, di, dj, bl, dk int32
	var bm, dl, N, O, dm, bn, av, dn, do, g, dp, aw, bo, dq, bp, bq int32
	var dr, ds, dt, du, dv, dw, ax, dx, dy, dz, br, dA, bs, bt, ay, dB int32
	var P, dC, dD, az, dE, dF, dG, dH, dI, aA, dJ, dK, dL, C, bu, bv int32
	var dM, dN, dO, dP, dQ, dR, dS, bw, dT, bx, dU, Q, R, dV, by, aB int32
	var dW, dX, h, dY, aC, bz, dZ, bA, bB, d0, d1, d2, d3, d4, d5, aD int32
	var d6, d7, d8, bC, bD, d9, bE, bF, aE, ea, eb, S, aF, ec, bG, ed int32
	var ee, ef, eg, eh, T, ei, ej, ek, el, U, aG, aH, aI, em, en, eo int32
	var ep, eq, er, es, et, bH, bI, eu, ev, bJ, ew, ex, ey, ez, eA, eB int32
	var eC, V, eD, eE, eF, bK, eG, bL, eH, aJ, aK, aL, eI, eJ, eK, eL int32
	var eM, eN, W, eO, eP, eQ, bM, eR, D, eS, eT, bN, X, E, eU, aM int32
	var bO, Y, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, e4, aN, aO, aa int32
	var aP, e5, e6, e7, e8, e9, fa, fb, fc, bP, bQ, fd, fe, bR, ff, fg int32
	var fh, fi, fj, fk, fl, ab, fm, fn, fo, bS, bT, fp, bU, fq, bV, ac int32
	var aQ, fr, bW, bX, aR, aS, fs, bY, ft, aT, fu, bZ, fv, ad, F, p int32
	var fw, fx, ae, fy, fz, fA, b0, b1, fB, af, fC, fD, fE, fF, fG, fH int32
	var ag, fI, fJ, fK, fL, aU, aV, ah, aW, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, b2, b3, fU, fV, b4, fW, fX, fY, fZ, f0, f1, f2, ai, f3, f4 int32
	var f5, b5, f6, b6, f7, aj, b7, aX, aY, f8, b8, b9, aZ, f9, a0, ga int32
	var ca, gb, cb, cc, ak, i, G, gc, gd, ge, gf, al, am, an, gg, a1 int32
	var gh, gi, gj, gk, gl, H, gm, gn, gp, gq, gr, a2, a3, ao, cd, ce int32
	var gs, gt, gu, gv, gw, gx, gy, cf, gz, gA, a4, cg, gB, gC, gD, a5 int32
	var a6, gE, ch, gF, gG, ci, gH, gI, gJ, gK, gL, gM, gN, I, gO, gP int32
	var gQ, cj, gR, q, gS, ck, gT, gU, J, cl, gV, gW, gX, a7, gY, r int32
	var s, t, u, v, w, gZ, g0, g1, g2, g3, g4, x, g5, g6, g7 int32
	_ = gW
	d = 0
	cm = m.G1
	if cm == 2 {
		goto l
	}
	y = l0
	k = l1
	a8 = d
	a9 = d
	ba = d
	l = d
m:
	cx = m.G1
	if cx == 2 {
		goto n
	}
	e = d
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	c = a8
	z = a9
	A = ba
q:
	cJ = m.G1
	if A != 0 {
		goto r
	}
	be = 1
s:
	if be != 0 {
		goto t
	}
	X = z
	E = A
u:
	eU = m.G1
	if eU == 0 {
		goto v
	}
	Y = y
w:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	bU = Y
y:
	fq = m.G1
	if fq == 0 {
		goto z
	}
	ac = bU
	aQ = k
A:
	fr = m.G1
	if ac != 0 {
		goto B
	}
	bW = 1
C:
	if bW == 0 {
		ak = ac
		i = aQ
		G = X
		goto b
	}
	bX = ac
	aR = aQ
	aS = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = m.G1
	if fs == 0 {
		goto E
	}
	ad = bX
	F = aR
	p = aS
F:
	fw = m.G1
	if fw == 0 {
		goto G
	}
	ae = ad
H:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	b0 = ae
J:
	b1 = b0
K:
	fB = m.G1
	if fB != 0 {
		goto L
	}
	af = c + 8
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b6 = af
O:
	f7 = m.G1
	if f7 == 0 {
		goto P
	}
	aX = b6
	aY = F
Q:
	f8 = m.G1
	if f8 == 0 {
		ak = aX
		i = aY
		G = p
		goto b
	}
	b8 = aX
	b9 = aY
	aZ = p
R:
	f9 = m.G1
	if f9 == 0 {
		goto S
	}
	cb = b8
	cc = b9
T:
	ak = cb
	i = cc
	G = aZ
b:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	al = ak
	am = E
	an = l
V:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	q = G
X:
	gS = m.G1
	if gS == 0 {
		goto Y
	}
	cl = al
Z:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
ab:
	a7 = q
d:
	gY = m.G1
	if gY == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = cr
	k = cw
	a8 = cs
	a9 = ct
	ba = cu
	l = cv
	goto m
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = w
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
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
	e = cD
	goto o
p:
	cF = m.G0
	bb = cF - 48
	m.G0 = bb
	cG = m.G0
	ap = cG - 16
	m.G0 = ap
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	cH = *(*int32)(unsafe.Add(a, uint32(bd+248)))
	if cH == 0 {
		goto ad
	}
	aq = 2
ae:
	m.G0 = ap + 16
	c = bb
	z = aq
	A = base.B2i32(aq == 2)
	goto q
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(bd+244)))
	aq = cI
	goto ae
r:
	be = cJ
	goto s
t:
	cK = m.G1
	bf = 0
	if base.B2i32(cK == bf)|base.B2i32(e == bf) != 0 {
		goto af
	}
	D = z
ag:
	eS = m.G1
	if eS == 0 {
		goto ah
	}
	bN = A
ai:
	X = D
	E = bN
	goto u
af:
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	n = y
	ar = d
	f = k
	as = z
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	L = d
am:
	c1 = m.G1
	if c1 != 0 {
		goto an
	}
	c2 = m.G0
	bg = c2 - 16
	m.G0 = bg
	o = bg
	bh = base.B2i32(n+1073741824 < 0)
ao:
	c3 = m.G1
	if bh|c3 != 0 {
		goto ap
	}
	bt = 1
	ay = n<<(uint(bt)%32) | bt
aq:
	dB = m.G1
	if dB == 0 {
		goto ar
	}
	P = ay
as:
	dC = m.G1
	if dC|P != 0 {
		goto at
	}
	bF = 1
	aE = f<<(uint(bF)%32) | bF
au:
	ea = m.G1
	if ea == 0 {
		goto av
	}
	S = aE
	aF = f
aw:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(L == 2) != 0 {
		goto ax
	}
	bL = S
ay:
	eH = m.G1
	if eH == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eR = m.G1
	if eR == 1 {
		r = y
		s = k
		t = z
		u = A
		v = l
		w = 0
		goto a
	}
	D = bM
	goto ag
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = cT
	ar = cS
	f = cR
	as = cQ
	goto ak
c:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aL
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = o
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	bM = 0
	goto e
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	L = c0
	goto am
an:
	o = ar
	bh = ar
	goto ao
ap:
	c4 = m.G1
	bi = 0
	if base.B2i32(c4 == bi)|base.B2i32(L == bi) != 0 {
		goto aA
	}
	bs = n
aB:
	ay = bs
	goto aq
aA:
	at = 0
	c5 = m.G1
	if c5 == 2 {
		goto aC
	}
	B = n
	bj = at
	bk = at
aD:
	dd = m.G1
	if dd == 2 {
		goto aE
	}
	bl = at
aF:
	dk = m.G1
	if dk == 0 {
		goto aG
	}
	N = bj
	O = bk
aH:
	dm = m.G1
	bn = 0
	if base.B2i32(dm == bn)|base.B2i32(bl == bn) != 0 {
		goto aI
	}
	g = N
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dA = m.G1
	if dA == 1 {
		aJ = n
		aK = f
		aL = 0
		goto c
	}
	bs = br
	goto aB
aC:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	db = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	B = da
	bj = db
	bk = dc
	goto aD
aL:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = B
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = O
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	br = 0
	goto f
aE:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bl = dj
	goto aF
aG:
	bm = B >> 31
	dl = *(*int32)(unsafe.Add(a, _consts[46]))
	N = dl
	O = bm ^ B - bm
	goto aH
aI:
	av = 1
	m.StepsLeft = b - 1
	dn = Fn3147(m, N, av, av)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == av {
		goto aL
	}
	g = dn
	goto aJ
aK:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw&16384 != 0 {
		goto aM
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = O
	bp = aw
	bq = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bq
	if B < 0 {
		goto aO
	}
aP:
	br = g
	goto f
aM:
	bo = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = bo
	bq = O
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(g))) = bp & -8193
	goto aP
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	P = base.B2i32(f+1073741824 < 0)
	goto as
at:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(L == 1) != 0 {
		goto aQ
	}
	bE = P
aR:
	aE = bE
	goto au
aQ:
	az = 0
	dE = m.G1
	if dE == 2 {
		goto aS
	}
	C = f
	bu = az
	bv = az
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bw = az
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	Q = bu
	R = bv
aX:
	dV = m.G1
	by = 0
	if base.B2i32(dV == by)|base.B2i32(bw == by) != 0 {
		goto aY
	}
	h = Q
aZ:
	dY = m.G1
	if dY == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = 1
	d9 = m.G1
	if d9 == bD {
		aJ = P
		aK = f
		aL = bD
		goto c
	}
	bE = bC
	goto aR
aS:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = dJ
	bu = dK
	bv = dL
	goto aT
a1:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = R
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	bC = 0
	goto g
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bw = dS
	goto aV
aW:
	bx = C >> 31
	dU = *(*int32)(unsafe.Add(a, _consts[46]))
	Q = dU
	R = bx ^ C - bx
	goto aX
aY:
	aB = 1
	m.StepsLeft = b - 1
	dW = Fn3147(m, Q, aB, aB)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == aB {
		goto a1
	}
	h = dW
	goto aZ
a0:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC&16384 != 0 {
		goto a2
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = R
	bA = aC
	bB = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bB
	if C < 0 {
		goto a4
	}
a5:
	bC = h
	goto g
a2:
	bz = aC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	bA = bz
	bB = R
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(h))) = bA & -8193
	goto a5
av:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aE
	eb = *(*int32)(unsafe.Add(a, _consts[55]))
	S = eb
	aF = o + 8
	goto aw
ax:
	bG = 2
	ed = m.G1
	if ed == bG {
		goto a6
	}
	U = as
	aG = S
	aH = bG
	aI = aF
a7:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto a8
	}
	bH = 0
a9:
	if base.B2i32(em == 0)|base.B2i32(bH == 0) != 0 {
		goto ba
	}
	bJ = U
bb:
	ew = m.G1
	if ew == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eG = m.G1
	if eG == 1 {
		aJ = S
		aK = aF
		aL = 2
		goto c
	}
	bL = bK
	goto ay
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+8))
	el = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = ei
	aG = ej
	aH = ek
	aI = el
	goto a7
bd:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bI
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bK = 0
	goto h
a8:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bH = et
	goto a9
ba:
	bI = 0
	m.StepsLeft = b - 1
	eu = Fn8528(m, U, aG, aH, aI, 10, bI)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bd
	}
	bJ = eu
	goto bb
bc:
	bK = bJ
	goto h
az:
	m.G0 = o + 16
	bM = bL
	goto e
ah:
	eT = base.B2i32(D != 10)
	if D != 10 {
		a7 = D
		goto d
	}
	bN = eT
	goto ai
v:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	Y = c + 8
	goto w
x:
	eW = m.G1
	if eW == 2 {
		goto be
	}
	aN = Y
	aO = 0
	aa = 3548
	aP = -1
bf:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bg
	}
	bP = 0
bh:
	if base.B2i32(e5 == 0)|base.B2i32(bP == 0) != 0 {
		goto bi
	}
	bR = aa
bj:
	ff = m.G1
	if ff == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = 1
	fp = m.G1
	if fp == bT {
		r = Y
		s = k
		t = X
		u = E
		v = l
		w = bT
		goto a
	}
	bU = bS
	goto y
be:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aN = e2
	aO = e4
	aa = e1
	aP = e3
	goto bf
bl:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	bS = 0
	goto i
bg:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bP = fc
	goto bh
bi:
	bQ = 0
	m.StepsLeft = b - 1
	fd = Fn7982(m, aa, aN, aP, aO, bQ)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bl
	}
	bR = fd
	goto bj
bk:
	bS = bR
	goto i
z:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = base.B2i32(0 <= bV)
	aQ = bV
	goto A
B:
	bW = fr
	goto C
E:
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	ft = base.B2i32(bY != 27)
	if bY != 27 {
		b8 = ft
		b9 = aR
		aZ = aS
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	bZ = fu ^ -1
	fv = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	ad = base.B2i32(bZ&fv == 0)
	F = aT
	p = bZ
	goto F
G:
	if ad != 0 {
		b1 = ad
		goto K
	}
	fx = *(*int32)(unsafe.Add(a, uint32(F+28)))
	ae = fx
	goto H
I:
	m.StepsLeft = b - 1
	fz = Fn7903(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		r = ae
		s = F
		t = p
		u = E
		v = l
		w = 2
		goto a
	}
	b0 = fz
	goto J
L:
	af = b1
	goto M
N:
	fD = m.G1
	if fD == 2 {
		goto bm
	}
	aU = af
	aV = 0
	ah = 3548
	aW = -1
bn:
	fM = m.G1
	fN = m.G1
	if fN == 2 {
		goto bo
	}
	b2 = 0
bp:
	if base.B2i32(fM == 0)|base.B2i32(b2 == 0) != 0 {
		goto bq
	}
	b4 = ah
br:
	fW = m.G1
	if fW == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f6 = m.G1
	if f6 == 1 {
		r = af
		s = F
		t = p
		u = E
		v = l
		w = 3
		goto a
	}
	b6 = b5
	goto O
bm:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aU = fJ
	aV = fL
	ah = fI
	aW = fK
	goto bn
bt:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = b3
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aV
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	b5 = 0
	goto j
bo:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	b2 = fT
	goto bp
bq:
	b3 = 0
	m.StepsLeft = b - 1
	fU = Fn7982(m, ah, aU, aW, aV, b3)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bt
	}
	b4 = fU
	goto br
bs:
	b5 = b4
	goto j
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = base.B2i32(aj < 0)
	if aj < 0 {
		bX = b7
		aR = aj
		aS = p
		goto D
	}
	aX = b7
	aY = aj
	goto Q
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ga = base.B2i32(a0 != -1)
	if a0 != -1 {
		ak = ga
		i = a0
		G = aZ
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ca
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cb = ca
	cc = gb
	goto T
U:
	if i != 0 {
		gd = *(*int32)(unsafe.Add(a, uint32(c)+40))
		ge = *(*int32)(unsafe.Add(a, uint32(c)+32))
		gf = *(*int32)(unsafe.Add(a, _consts[56]))
		al = gf
		am = gd
		an = ge
		goto V
	}
	a7 = 2
	goto d
W:
	a1 = 0
	gh = m.G1
	if gh == 2 {
		goto bu
	}
	a2 = al
	a3 = 12
	ao = 18066044
	cd = a1
	ce = a1
bv:
	gs = m.G1
	if gs == 2 {
		goto bw
	}
	cf = a1
bx:
	gz = m.G1
	if gz == 0 {
		goto by
	}
	a5 = cd
	a6 = ce
bz:
	gE = m.G1
	ch = 0
	if base.B2i32(gE == ch)|base.B2i32(cf == ch) != 0 {
		goto bA
	}
	ci = ao
bB:
	gH = m.G1
	if gH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		r = al
		s = i
		t = G
		u = am
		v = an
		w = 4
		goto a
	}
	q = cj
	goto X
bu:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 20
	gl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(H)))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	a2 = gm
	a3 = gn
	ao = gp
	cd = gr
	ce = gq
	goto bv
bD:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	cj = 0
	goto k
bw:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cf = gy
	goto bx
by:
	gA = m.G0
	a4 = gA - 16
	m.G0 = a4
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cg
	gB = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+328)))
	a5 = gD
	a6 = a4
	goto bz
bA:
	m.StepsLeft = b - 1
	gF = Fn4368(m, a5, a2, a3, ao)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bD
	}
	ci = gF
	goto bB
bC:
	m.G0 = a6 + 16
	cj = ci
	goto k
Y:
	ck = q + 20
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if gT&1 == 0 {
		goto bE
	}
	J = ck
bF:
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J+8))) = am
	*(*int32)(unsafe.Add(a, uint32(J+4))) = an
	cl = J
	goto Z
bE:
	gU = *(*int32)(unsafe.Add(a, uint32(ck)))
	J = gU
	goto bF
aa:
	m.StepsLeft = b - 1
	gW = Fn5968(m, q)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		r = cl
		s = i
		t = q
		u = am
		v = an
		w = 5
		goto a
	}
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return a7
}
func Fn6520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bO, bP, bQ, bR, bS, g, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var F, h, aP, S, z, T, x, G, A, b2, b3, b4, b5, b6, b7, b8 int32
	var i, b9, ca, H, cb, aQ, cc, aR, ae, cd, ce, cf, cg, ch, I, ci int32
	var cj, ck, cl, cm, af, ag, U, aS, aT, cn, co, cp, cq, cr, cs, ct int32
	var aU, cu, cv, ah, aV, cw, cx, cy, ai, aj, cz, aW, cA, cB, aX, cC int32
	var cD, cE, cF, cG, cH, cI, J, cJ, cK, cL, aY, cM, d, cN, aZ, cO int32
	var cP, ak, a0, V, K, W, cQ, al, am, cR, a1, cS, X, cT, an, ao int32
	var a2, ap, aq, j, cU, cV, cW, e, cX, cY, cZ, ar, a3, a4, c0, c1 int32
	var a5, c2, a6, c, as, at, B, c3, c4, c5, c6, c7, c8, Y, c9, da int32
	var db, dc, au, L, av, aw, dd, de, df, dg, dh, di, dj, a7, dk, dl int32
	var dm, dn, ax, a8, a9, ay, do, ba, dp, dq, bb, dr, ds, dt, du, dv int32
	var dw, dx, Z, dy, dz, dA, bc, dB, az, dC, aA, bd, be, dD, dE, bf int32
	var dF, bg, aa, aB, aC, dG, bh, bi, aD, aE, dH, dI, n, dJ, N, dK int32
	var dL, dM, dN, dO, O, dP, dQ, dR, dS, dT, y, bj, bk, bl, bm, dU int32
	var dV, dW, dX, dY, dZ, d0, aF, d1, d2, P, d3, ab, bn, bo, bp, bq int32
	var aG, C, D, aH, d4, br, d5, d6, ac, d7, d8, bs, d9, E, ea, eb int32
	var ec, bt, bu, ed, ee, ef, eg, eh, ei, Q, ej, ek, el, bv, em, k int32
	var en, eo, R, ep, bw, eq, er, es, bx, et, ad, by, bz, bA, aI, aJ int32
	var eu, ev, ew, bB, bC, ex, bD, ey, ez, eA, aK, eB, eC, eD, eE, eF int32
	var bE, aL, aM, aN, eG, eH, eI, bF, eJ, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, eK, eL, aO, eM, eN, eO, o, p, q, r, s, t, u, v, w int32
	var eP, eQ, eR, eS, eT, eU, l, eV, eW, eX int32
	var eY, eZ, e0, e1 int64
	f = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	F = l0
	h = l1
	aP = f
	S = f
	z = f
	T = f
	x = f
	G = f
	A = f
i:
	b2 = m.G1
	if b2 == 2 {
		goto j
	}
	i = f
k:
	b9 = m.G1
	if b9 == 0 {
		goto l
	}
	H = aP
m:
	cb = m.G1
	if H != 0 {
		goto n
	}
	aQ = 1
o:
	if aQ != 0 {
		goto p
	}
	bG = F
	bH = H
	bI = S
	bJ = z
	bK = T
	bL = x
	bM = G
	bN = A
q:
	eK = m.G1
	if eK == 0 {
		goto r
	}
	aO = bG
s:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 7) != 0 {
		goto t
	}
u:
	eO = m.G1
	if eO == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 36
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = bT
	h = b1
	aP = bU
	S = bV
	z = bW
	T = bX
	x = bY
	G = bZ
	A = b0
	goto i
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = w
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = v
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = b
	return 0
j:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	i = b8
	goto k
l:
	ca = *(*int32)(unsafe.Add(a, uint32(h+84)))
	H = base.B2i32(ca == 0)
	goto m
n:
	aQ = cb
	goto o
p:
	cc = m.G1
	aR = 0
	if base.B2i32(cc == aR)|base.B2i32(i == aR) != 0 {
		goto w
	}
	d = T
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	V = F
	K = H
	W = S
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	am = W
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	X = am
b:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	ap = V
	aq = K
	j = G
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	e = X
H:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	c = ap
	as = aq
	at = z
	B = A
J:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	az = as
L:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	aa = az
	aB = at
	aC = x
N:
	dG = m.G1
	if aa != 0 {
		goto O
	}
	bh = 1
P:
	if bh != 0 {
		goto Q
	}
	aL = aa
	aM = aB
	aN = aC
R:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
	bF = c
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	bG = bF
	bH = aL
	bI = e
	bJ = aM
	bK = d
	bL = aN
	bM = j
	bN = B
	goto q
w:
	ae = 0
	cd = m.G1
	if cd == 2 {
		goto V
	}
	af = F
	ag = 8
	U = 18067088
	aS = ae
	aT = ae
W:
	cn = m.G1
	if cn == 2 {
		goto X
	}
	aU = ae
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	ai = aS
	aj = aT
aa:
	cz = m.G1
	aW = 0
	if base.B2i32(cz == aW)|base.B2i32(aU == aW) != 0 {
		goto ab
	}
	aX = U
ac:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cM = m.G1
	if cM == 1 {
		o = F
		p = H
		q = S
		r = z
		s = T
		t = x
		u = G
		v = A
		w = 0
		goto a
	}
	d = aY
	goto x
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	af = ci
	ag = cj
	U = ck
	aS = cm
	aT = cl
	goto W
ae:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ai
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	aY = 0
	goto c
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aU = ct
	goto Y
Z:
	cv = m.G0
	ah = cv - 16
	m.G0 = ah
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aV
	cw = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+328)))
	ai = cy
	aj = ah
	goto aa
ab:
	m.StepsLeft = b - 1
	cA = Fn4368(m, ai, af, ag, U)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ae
	}
	aX = cA
	goto ac
ad:
	m.G0 = aj + 16
	aY = aX
	goto c
y:
	aZ = d + 20
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cO&1 == 0 {
		goto af
	}
	ak = aZ
ag:
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	V = ak
	K = a0
	W = base.B2i32(a0 == 0)
	goto z
af:
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = cP
	goto ag
A:
	if W != 0 {
		X = W
		goto b
	}
	al = K & 3
	if al != 0 {
		X = al
		goto b
	}
	am = al
	goto B
C:
	m.StepsLeft = b - 1
	Fn4361(m, d, K)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cS = m.G1
	if cS == a1 {
		o = V
		p = K
		q = am
		r = z
		s = d
		t = x
		u = G
		v = A
		w = a1
		goto a
	}
	goto D
E:
	an = h + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(V+4))) = ao
	a2 = ao + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a2
	ap = an
	aq = a2
	j = ao
	goto F
G:
	m.StepsLeft = b - 1
	cV = Fn4485(m, 12)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		o = ap
		p = aq
		q = X
		r = z
		s = d
		t = x
		u = j
		v = A
		w = 2
		goto a
	}
	e = cV
	goto H
I:
	cY = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	cZ = *(*int32)(unsafe.Add(a, uint32(h+84)))
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = 0
	a4 = base.B2i32(ar == a3)
	if a4 == a3 {
		goto ah
	}
	a6 = ar
ai:
	c = cZ
	as = a6
	at = a4
	B = h - -64
	goto J
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	a5 = c1 + 320
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(c2)
	a6 = a5
	goto ai
K:
	c4 = m.G1
	if c4 == 2 {
		goto aj
	}
	au = 0
	L = c
	av = j
	aw = e
ak:
	dd = m.G1
	if dd == 2 {
		goto al
	}
	a7 = f
am:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto an
	}
	dm = *(*int32)(unsafe.Add(a, uint32(L+16)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = -1
	a8 = base.B2i32(dm == int32(1)<<(uint(dn)%32))
ao:
	if a8 != 0 {
		goto ap
	}
	a9 = 1
aq:
	ay = 0
	do = m.G1
	if base.B2i32(do == ay)|base.B2i32(a7 == ay) != 0 {
		goto ar
	}
	ba = ay
as:
	if ba != 0 {
		goto at
	}
	bb = ax
au:
	dr = m.G1
	if dr == 0 {
		bc = bb
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		o = c
		p = as
		q = e
		r = at
		s = d
		t = x
		u = j
		v = B
		w = 3
		goto a
	}
	az = bc
	goto L
aj:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	da = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	db = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	au = dc
	L = c9
	av = da
	aw = db
	goto ak
av:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bc = 0
	goto d
al:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a7 = dj
	goto am
an:
	ax = au
	a8 = au
	goto ao
ap:
	a9 = dk
	goto aq
ar:
	ba = a9
	goto as
at:
	m.StepsLeft = b - 1
	dp = Fn7357(m, L, av, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto av
	}
	bb = dp
	goto au
M:
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = 0
	be = base.B2i32(aA == bd)
	if be == bd {
		goto aw
	}
	bg = aA
ax:
	aa = base.B2i32(0 <= az)
	aB = bg
	aC = be
	goto N
aw:
	dD = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	bf = dE + 320
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(dF)
	bg = bf
	goto ax
O:
	bh = dG
	goto P
Q:
	bi = aa
	aD = aB
	aE = aC
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto az
	}
	n = bi
aA:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 4) != 0 {
		goto aB
	}
	k = aD
aC:
	en = m.G1
	if en == 0 {
		goto aD
	}
	R = aE
aE:
	ep = m.G1
	if R != 0 {
		goto aF
	}
	bw = 1
aG:
	if bw != 0 {
		goto aH
	}
	aI = n
	aJ = R
aI:
	eu = m.G1
	if eu == 0 {
		goto aJ
	}
	bB = aI
	bC = aJ
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	bE = bB
aM:
	aL = bE
	aM = k
	aN = bC
	goto R
az:
	dI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = dI
	goto aA
aB:
	N = 0
	dK = m.G1
	if dK == 2 {
		goto aN
	}
	y = c
	bj = N
	bk = N
	bl = N
	bm = N
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aF = N
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	aG = bj
	C = bk
	D = bl
	aH = bm
aS:
	d4 = m.G1
	br = 0
	if base.B2i32(d4 == br)|base.B2i32(aF == br) != 0 {
		goto aT
	}
	ac = aH
aU:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aF == 1) != 0 {
		goto aV
	}
	E = aG
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	em = m.G1
	if em == 1 {
		o = c
		p = n
		q = e
		r = aD
		s = d
		t = aE
		u = j
		v = B
		w = 4
		goto a
	}
	k = bv
	goto aC
aN:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(O)))
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = dP
	bj = dT
	bk = dQ
	bl = dR
	bm = dS
	goto aO
f:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bu
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bt
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	bv = 0
	goto e
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aF = d0
	goto aQ
aR:
	d2 = m.G0
	P = d2 - 32
	m.G0 = P
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = d3
	eY = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = eZ
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bn = int32(12) << (uint(ab) % 32)
	if 5 <= uint32(ab) {
		goto aY
	}
	bp = ab
	bq = 0
aZ:
	aG = bp
	C = P
	D = int32(int64(bq) + int64(bn))
	aH = bn
	goto aS
aY:
	bo = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[57])))
	bp = bo
	bq = bo << 2
	goto aZ
aT:
	m.StepsLeft = b - 1
	d5 = Fn4485(m, D)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bt = aH
		bu = 0
		goto f
	}
	ac = d5
	goto aU
aV:
	m.StepsLeft = b - 1
	d8 = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d9 = m.G1
	if d9 == bs {
		bt = ac
		bu = bs
		goto f
	}
	E = d8
	goto aW
aX:
	if D == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y+20)))
	base.MemoryCopy(m, ac, eb, D)
g:
	ec = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ec
	e0 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = e1
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ac
	m.G0 = C + 32
	bv = E
	goto e
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = base.B2i32(eo != n)
	goto aE
aF:
	bw = ep
	goto aG
aH:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(i == 5) != 0 {
		goto a0
	}
	bx = R
a1:
	et = m.G1
	if et == 0 {
		goto a2
	}
	bz = n
	bA = bx
a3:
	aI = bz
	aJ = bA
	goto aI
a0:
	m.StepsLeft = b - 1
	er = Fn7357(m, k, j, e)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = c
		p = n
		q = e
		r = k
		s = d
		t = R
		u = j
		v = B
		w = 5
		goto a
	}
	bx = er
	goto a1
a2:
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	by = base.B2i32(ad == n)
	if ad == n {
		bB = by
		bC = ad
		goto aK
	}
	bz = by
	bA = ad
	goto a3
aJ:
	ev = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if !(5 <= uint32(ew)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, ev)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, k)
	a = m.M
	b = m.StepsLeft
	bi = aI
	aD = k
	aE = aJ
	goto ay
aL:
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	if bD != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(h+84))) = k
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	if aK != 0 {
		goto a6
	}
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if !(5 <= uint32(eF)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, eE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, c)
	a = m.M
	b = m.StepsLeft
	bE = aK
	goto aM
a4:
	ey = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(ez+320))) = uint8(eA)
	goto a5
a6:
	eB = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+12)))
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(eC+320))) = uint8(eD)
	goto a7
S:
	m.StepsLeft = b - 1
	eH = Fn5968(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = c
		p = aL
		q = e
		r = aM
		s = d
		t = aN
		u = j
		v = B
		w = 6
		goto a
	}
	bF = eH
	goto T
U:
	m.StepsLeft = b
	return d
r:
	eL = *(*int32)(unsafe.Add(a, _consts[58]))
	aO = eL
	goto s
t:
	m.StepsLeft = b - 1
	Fn3887(m, aO, 16896286, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = aO
		p = bH
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 7
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bh, bi, bj, bk, bl, l, bm, bn, bo, bp, bq, c, d, aq, ar int32
	var as, br, bs, bt, bu, bv, bw, bx, t, by, at, H, k, bz, au, u int32
	var v, bA, bB, w, x, av, aw, ax, I, J, K, bC, L, y, ay, az int32
	var N, O, aA, bD, bE, P, z, aB, bF, n, Q, bG, aC, bH, aD, bI int32
	var bJ, bK, bL, bM, h, bN, bO, bP, bQ, bR, bS, bT, R, i, aE, aF int32
	var aG, S, T, bU, bV, bW, bX, bY, bZ, b0, U, b1, b2, aH, aI, V int32
	var f, A, b3, b4, B, o, b5, aJ, b6, b7, g, b8, aK, aL, W, X int32
	var b9, ca, Y, cb, aM, cc, cd, ce, cf, cg, C, ch, ci, cj, ck, Z int32
	var aa, ab, aN, cl, cm, cn, co, cp, cq, cr, aO, cs, ct, p, ac, ad int32
	var cu, aP, ae, cv, cw, cx, cy, cz, cA, cB, cC, cD, D, cE, cF, cG int32
	var aQ, cH, cI, cJ, cK, cL, cM, aR, cN, aS, af, cO, aT, aU, aV, aW int32
	var aX, cP, cQ, cR, cS, cT, cU, j, cV, cW, cX, aY, cY, ag, cZ, aZ int32
	var a0, c0, a1, ah, q, r, E, c1, a2, c2, c3, a3, c4, ai, c5, a4 int32
	var c6, a5, c7, c8, c9, da, db, a6, dc, dd, aj, ak, de, df, dg, dh int32
	var di, dj, dk, a7, dl, dm, a8, a9, F, al, ba, bb, dn, bc, bd, do int32
	var dp, dq, be, dr, ds, dt, du, dv, dw, dx, bf, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, bg, G, dK, am, an, ao, ap, dL, dM int32
	var dN, dO, dP, dQ, s, dR, dS, dT int32
	_, _ = cv, do
	e = 0
	bh = m.G1
	if bh == 2 {
		goto n
	}
	c = l0
	d = l1
	aq = e
	ar = e
	as = e
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	t = e
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	H = aq
	k = as
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	u = H
	v = ar
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	I = u
	J = v
	K = e
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	N = I
	O = J
	aA = K
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	n = N
	Q = O
A:
	bG = m.G1
	if n != 0 {
		goto B
	}
	aC = 1
C:
	if aC != 0 {
		goto D
	}
	a0 = n
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	q = d
	r = a0
	E = Q
G:
	c1 = m.G1
	if E != 0 {
		goto H
	}
	a2 = 1
I:
	if a2 != 0 {
		goto J
	}
	a4 = r
K:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(t == 2) != 0 {
		goto L
	}
d:
	dC = m.G1
	if dC == 0 {
		goto M
	}
e:
	dE = m.G1
	if dE == 0 {
		goto N
	}
f:
	dG = m.G1
	if dG == 0 {
		goto O
	}
P:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
g:
	dJ = m.G1
	if dJ != 0 {
		goto R
	}
	bg = -5
S:
	G = bg
a:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bm
	d = bq
	aq = bn
	ar = bo
	as = bp
	goto o
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ap
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	t = bx
	goto q
r:
	at = 0
	H = base.B2i32(d == at)
	k = at
	goto s
t:
	if H != 0 {
		G = k
		goto a
	}
	base.MemoryCopy(m, c, d, int32(400))
	au = *(*int32)(unsafe.Add(a, uint32(d+100)))
	u = au
	v = base.B2i32(au == 0)
	goto u
v:
	if v == 0 {
		goto U
	}
	aw = v
V:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	I = base.B2i32(ax == 0)
	J = aw
	K = ax
	goto w
U:
	bB = *(*int32)(unsafe.Add(a, uint32(d+104)))
	w = bB - u
	m.StepsLeft = b - 1
	x = Fn9751(m, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto P
	}
	if w != 0 {
		goto W
	}
X:
	av = w + x
	*(*int32)(unsafe.Add(a, uint32(c+104))) = av
	*(*int32)(unsafe.Add(a, uint32(c+100))) = x
	aw = av
	goto V
W:
	base.MemoryCopy(m, x, u, w)
	goto X
x:
	if I == 0 {
		goto Y
	}
	ay = J
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d+56)))
	N = base.B2i32(az == 0)
	O = ay
	aA = az
	goto y
Y:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	y = Fn9751(m, L)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto aa
	}
	if L != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	ay = y
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto f
ab:
	base.MemoryCopy(m, y, K, L)
	goto ac
z:
	if N == 0 {
		goto ad
	}
	aB = O
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(d+68)))
	n = base.B2i32(bF == 0)
	Q = aB
	goto A
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	P = bE << 3
	m.StepsLeft = b - 1
	z = Fn9751(m, P)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto af
	}
	if P != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = z
	aB = z
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	goto e
ag:
	base.MemoryCopy(m, z, aA, P)
	goto ah
B:
	aC = bG
	goto C
D:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(t == aD) != 0 {
		goto ai
	}
	ag = n
aj:
	cZ = m.G1
	if ag != 0 {
		goto ak
	}
	aZ = 1
al:
	if aZ == 0 {
		goto d
	}
	a0 = ag
	goto E
ai:
	bI = m.G1
	if bI == 2 {
		goto am
	}
	R = c
	i = d
	aE = e
	aF = e
	aG = e
	S = e
	T = e
an:
	bU = m.G1
	if bU == 2 {
		goto ao
	}
	U = e
ap:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	V = aE
	f = aF
	A = aG
ar:
	b3 = m.G1
	if b3 == 0 {
		goto as
	}
	B = V
	o = A
at:
	b5 = m.G1
	aJ = 0
	if base.B2i32(b5 == aJ)|base.B2i32(U == aJ) != 0 {
		goto au
	}
	g = B
av:
	b8 = m.G1
	if b8 == 0 {
		goto aw
	}
	W = S
	X = T
ax:
	b9 = m.G1
	if b9 == 0 {
		goto ay
	}
	Y = i
az:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(U == 1) != 0 {
		goto aA
	}
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
h:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
aE:
	aR = o
aF:
	cN = m.G1
	if cN != 0 {
		goto aG
	}
	aS = 0
aH:
	af = aS
i:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cY = m.G1
	if cY == 1 {
		am = d
		an = n
		ao = Q
		ap = 0
		goto b
	}
	ag = aY
	goto aj
am:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 28
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = bN
	i = bT
	aE = bO
	aF = bP
	aG = bQ
	S = bR
	T = bS
	goto an
k:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aX
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aW
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 28
	aY = 0
	goto j
ao:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	U = b0
	goto ap
aq:
	b2 = m.G0
	aH = b2 - 32
	m.G0 = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i+68)))
	V = aI
	f = aH
	A = base.B2i32(aI == 0)
	goto ar
as:
	if A != 0 {
		aR = A
		goto aF
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	B = b4
	o = -5
	goto at
au:
	m.StepsLeft = b - 1
	b6 = Fn7342(m, 18070888, B)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aT = i
		aU = B
		aV = S
		aW = T
		aX = 0
		goto k
	}
	g = b6
	goto av
aw:
	if g == 0 {
		af = o
		goto i
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i+68)))
	W = base.B2i32(aL == aK)
	X = aL
	goto ax
ay:
	if W != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3913
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	ca = *(*int32)(unsafe.Add(a, uint32(i+60)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ca
	Y = f + 12
	goto az
aA:
	aM = 0
	cc = m.G1
	if cc == 2 {
		goto aJ
	}
	Z = X
	aa = 3914
	ab = Y
	aN = aM
aK:
	cl = m.G1
	if cl == 2 {
		goto aL
	}
	aO = aM
aM:
	cs = m.G1
	if cs == 0 {
		goto aN
	}
	ac = aa
	ad = aN
aO:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(aO == aP) != 0 {
		goto aP
	}
aQ:
	cx = m.G1
	if cx == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = 1
	cH = m.G1
	if cH == aQ {
		aT = Y
		aU = g
		aV = W
		aW = X
		aX = aQ
		goto k
	}
	goto aB
aJ:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Z = ch
	aa = ci
	ab = cj
	aN = ck
	goto aK
aS:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ae
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ad
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	goto l
aL:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aO = cr
	goto aM
aN:
	ct = m.G0
	p = ct - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	ac = p + 8
	ad = p
	goto aO
aP:
	ae = 0
	m.StepsLeft = b - 1
	cv = Fn7369(m, Z, 4075, ae, ac, ae)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = ad + 16
	goto l
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cJ == 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if !(5 <= uint32(cL)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, g)
	a = m.M
	b = m.StepsLeft
	af = o
	goto i
aD:
	*(*int32)(unsafe.Add(a, uint32(R+68))) = g
	goto aE
aG:
	aS = aR
	goto aH
aI:
	m.G0 = f + 32
	aY = af
	goto j
ak:
	aZ = cZ
	goto al
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+392)))
	if a1 == 0 {
		G = k
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn9751(m, 400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+392))) = ah
	q = ah
	r = a1
	E = base.B2i32(ah == 0)
	goto G
H:
	a2 = c1
	goto I
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(t == 1) != 0 {
		goto aT
	}
	ai = r
aU:
	c5 = m.G1
	if c5 == 0 {
		goto aV
	}
aW:
	a4 = ai
	goto K
aT:
	m.StepsLeft = b - 1
	c3 = Fn6952(m, q, r)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c4 = m.G1
	if c4 == a3 {
		am = q
		an = r
		ao = E
		ap = a3
		goto b
	}
	ai = c3
	goto aU
aV:
	if ai == 0 {
		G = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn9752(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+392))) = 0
	goto aW
L:
	a5 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aX
	}
	aj = c
	ak = a5
aY:
	de = m.G1
	if de == 2 {
		goto aZ
	}
	a7 = a5
a0:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto a1
	}
	a8 = aj + 68
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	F = a8
	al = a9
	ba = base.B2i32(a9 == 0)
a2:
	if ba != 0 {
		goto a3
	}
	bb = 1
a4:
	if bb == 0 {
		goto c
	}
	dn = m.G1
	bc = 0
	if base.B2i32(dn == bc)|base.B2i32(a7 == bc) != 0 {
		goto a5
	}
a6:
	dq = m.G1
	if dq == 0 {
		goto a7
	}
c:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dB = m.G1
	if dB == 1 {
		am = q
		an = a4
		ao = E
		ap = 2
		goto b
	}
	goto d
aX:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	dd = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aj = dc
	ak = dd
	goto aY
a9:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bd
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = F
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = al
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto m
aZ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a7 = dk
	goto a0
a1:
	F = aj
	al = ak
	ba = ak
	goto a2
a3:
	bb = dl
	goto a4
a5:
	bd = 0
	m.StepsLeft = b - 1
	do = Fn7370(m, al, 3912, bd)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto a9
	}
	goto a6
a7:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if be == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7351(m, be)
	a = m.M
	b = m.StepsLeft
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto m
M:
	dD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn9752(m, dD)
	a = m.M
	b = m.StepsLeft
	goto e
N:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn9752(m, dF)
	a = m.M
	b = m.StepsLeft
	goto f
O:
	dH = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn9752(m, dH)
	a = m.M
	b = m.StepsLeft
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	goto g
R:
	bg = k
	goto S
T:
	m.StepsLeft = b
	return G
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, d, c, h, H, aK, am, I, an, J, K, L, aL int32
	var D, bN, bO, bP, bQ, bR, bS, bT, n, bU, aM, aN, ao, N, bV, aO int32
	var bW, bX, e, bY, aP, V, W, bZ, aQ, aR, X, Y, b0, aS, b1, b2 int32
	var aT, b3, aU, Z, b4, aV, aW, aX, b5, b6, ap, b7, b8, b9, aY, aa int32
	var ab, ac, ca, cb, cc, aq, cd, ce, aZ, a0, ar, as, a1, cf, at, cg int32
	var a2, ch, ci, au, a3, av, cj, a4, a5, a6, i, F, o, j, q, k int32
	var ck, cl, cm, cn, E, co, cp, cq, cr, aw, cs, ax, ct, a7, a8, ay int32
	var az, cu, cv, cw, a9, O, P, cx, aA, ba, ad, cy, aB, ae, G, cz int32
	var af, cA, ag, cB, cC, cD, bb, bc, Q, cE, bd, ah, aC, be, bf, bg int32
	var bh, bi, aD, cF, bj, bk, bl, ai, aE, bm, bn, cG, bo, aj, cH, bp int32
	var bq, br, aF, R, ak, S, aG, bs, cI, T, cJ, cK, cL, U, cM, aH int32
	var aI, al, cN, bt, cO, aJ, cP, bu, p, cQ, r, s, t, u, v, w int32
	var x, y, z, A, B, C, cR, cS, cT, cU, cV, cW, g, cX, cY, cZ int32
	l = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	d = l0
	c = l1
	h = l2
	H = l3
	aK = l
	am = l
	I = l
	an = l
	J = l
	K = l
	L = l
	aL = l
	D = l
f:
	bN = m.G1
	if bN == 2 {
		goto g
	}
	n = l
h:
	bU = m.G1
	if bU == 0 {
		goto i
	}
	ao = aK
	N = aL
j:
	bV = m.G1
	aO = 0
	if base.B2i32(bV == aO)|base.B2i32(n == aO) != 0 {
		goto k
	}
	e = an
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	V = ao
	W = am
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	X = V
	Y = W
p:
	b0 = m.G1
	if X != 0 {
		goto q
	}
	aS = 1
r:
	if aS != 0 {
		goto s
	}
	Z = Y
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	aa = X
	ab = Z
	ac = I
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	aq = aa
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	a0 = ab
z:
	ar = aq
	as = a0
	a1 = ac
A:
	cf = m.G1
	if cf != 0 {
		goto B
	}
	at = base.B2i32(ar != 3145728)
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	i = at
	F = as
	o = a1
	j = J
	q = K
	k = L
E:
	ck = m.G1
	if ck|h == 0 {
		goto F
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	E = D
H:
	co = m.G1
	if co == 0 {
		goto I
	}
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	aw = d
L:
	cs = m.G1
	if cs == 0 {
		ay = aw
		az = F
		goto M
	}
	ax = aw
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	a7 = ax
	a8 = F
O:
	ay = a7
	az = a8
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
	a9 = az
Q:
	O = ay
	P = a9
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aB = O
	ae = c
	G = h
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	af = aB
V:
	cA = m.G1
	if cA == 0 {
		goto W
	}
	ag = af
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 6) != 0 {
		goto Y
	}
	bb = ae
Z:
	bc = ag
	Q = bb
aa:
	cE = m.G1
	if cE == 0 {
		goto ab
	}
	be = bc
	bf = Q
	bg = G
ac:
	bh = be
	bi = bf
	aD = bg
ad:
	cF = m.G1
	if cF != 0 {
		goto ae
	}
	bj = aD + i
af:
	bk = bh
	bl = bi
	ai = aD
	aE = bj
	bm = P
	bn = E
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	bp = bk
	bq = bl
	br = bm
ai:
	aF = bp
	R = bq
	ak = ai
	S = aE
	aG = br
	bs = o
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI != 0 {
		goto ak
	}
	T = R + S
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	U = aF
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bt = R
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	aJ = bt
ar:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	bu = aJ + ak
at:
	p = bu
a:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 52
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bA
	c = bM
	h = bB
	H = bC
	aK = bD
	am = bE
	I = bF
	an = bG
	J = bH
	K = bI
	L = bJ
	aL = bK
	D = bL
	goto f
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = C
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	n = bT
	goto h
i:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	ao = aM
	N = aN
	goto j
k:
	m.StepsLeft = b - 1
	bW = Fn3496(m, d, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = d
		s = c
		t = h
		u = ao
		v = am
		w = I
		x = an
		y = J
		z = K
		A = L
		B = D
		C = 0
		goto b
	}
	e = bW
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aP & 3145728
	W = aP
	goto n
o:
	if V != 0 {
		ar = V
		as = W
		a1 = I
		goto A
	}
	aQ = 127
	aR = int32(uint32(W)>>22) & aQ
	X = base.B2i32(aR != aQ)
	Y = aR
	goto p
q:
	aS = b0
	goto r
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto av
	}
	aU = Y
aw:
	Z = aU
	goto t
av:
	m.StepsLeft = b - 1
	b2 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b3 = m.G1
	if b3 == aT {
		r = d
		s = c
		t = h
		u = X
		v = Y
		w = I
		x = e
		y = J
		z = K
		A = L
		B = D
		C = aT
		goto b
	}
	aU = b2
	goto aw
u:
	aV = c + 16
	aW = 0
	if Z < aW {
		ap = aW
		goto d
	}
	aX = Z & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if b5 <= aX {
		ap = 0
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[60])))
	ap = b6
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aY = aV
ay:
	aa = aY
	ab = ap
	ac = b7
	goto v
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = b9
	goto ay
w:
	m.StepsLeft = b - 1
	cb = Fn7430(m, aa, ac, ab)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = d
		s = c
		t = h
		u = aa
		v = ab
		w = ac
		x = e
		y = J
		z = K
		A = L
		B = D
		C = 2
		goto b
	}
	aq = cb
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = aq | ce&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	a0 = aZ
	goto z
B:
	at = ar
	goto C
D:
	if at == 0 {
		goto az
	}
	a2 = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto aA
	}
	au = a2
aB:
	a3 = c + 16
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as&8192 != 0 {
		goto aC
	}
	a4 = a3
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a6 = base.B2i32(a5 <= av)
	if a6 == 0 {
		goto aE
	}
	i = au
	F = a6
	o = av
	j = au + av
	q = a4
	k = a5
	goto E
az:
	p = -1
	goto a
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	au = ci
	goto aB
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cj
	goto aD
aE:
	p = -1
	goto a
F:
	bk = d
	bl = c
	ai = 0
	aE = i
	bm = F
	bn = D
	goto ag
G:
	m.StepsLeft = b - 1
	cm = Fn7492(m, d)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = D
		C = 3
		goto b
	}
	E = cm
	goto H
I:
	if H != 0 {
		ax = d
		goto c
	}
	if E != 0 {
		ax = d
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn7491(m, d, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 4
		goto b
	}
	aw = cq
	goto L
N:
	if H != 0 {
		O = o
		P = k
		goto R
	}
	a7 = o
	a8 = k
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn7491(m, c, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = ay
		s = c
		t = h
		u = i
		v = az
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 5
		goto b
	}
	a9 = cv
	goto Q
S:
	aA = -1
	if h < 0 {
		goto aF
	}
	ad = h
aG:
	cy = base.B2i32(O-ad < P)
	if O-ad < P {
		p = aA
		goto a
	}
	aB = cy
	ae = aA
	G = ad
	goto T
aF:
	ba = O + h
	if ba < 0 {
		p = aA
		goto a
	}
	ad = ba
	goto aG
U:
	if H != 0 {
		bh = aB
		bi = ae
		aD = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	af = base.B2i32(E == 0)
	goto V
W:
	if af == 0 {
		bc = af
		Q = G + i
		goto aa
	}
	ag = N + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cC = Fn7509(m, i, j, ag, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = ag
		s = ae
		t = G
		u = i
		v = P
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 6
		goto b
	}
	bb = cC
	goto Z
ab:
	if uint32(j) < uint32(Q) {
		goto aH
	}
	bd = Q
aI:
	if Q != 0 {
		goto aJ
	}
	ah = 0
aK:
	if ah != 0 {
		goto aL
	}
	aC = j
aM:
	be = aC
	bf = ah
	bg = aC - i
	goto ac
aH:
	bd = j
	goto aI
aJ:
	ah = bd
	goto aK
aL:
	aC = ah
	goto aM
ae:
	bj = i
	goto af
ah:
	if k == 0 {
		goto aN
	}
	bo = o - ai
	m.StepsLeft = b - 1
	aj = Fn6828(m, q, k, aE, bo, e)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(aj < 0)
	if aj < 0 {
		p = aj
		goto a
	}
	bp = cH
	bq = aj
	br = bo
	goto ai
aN:
	p = ai
	goto a
ak:
	T = bs
	goto al
am:
	m.StepsLeft = b - 1
	cK = Fn6995(m, e, S, T, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = aF
		s = R
		t = ak
		u = S
		v = aG
		w = T
		x = e
		y = j
		z = q
		A = k
		B = bn
		C = 7
		goto b
	}
	U = cK
	goto an
ao:
	if U == T {
		aJ = R
		goto ar
	}
	aH = U - S
	aI = aG - aH
	if !(0 < aI) {
		bt = aH
		goto ap
	}
	m.StepsLeft = b - 1
	al = Fn6828(m, q, k, U, aI, e)
	a = m.M
	b = m.StepsLeft
	cN = base.B2i32(al < 0)
	if al < 0 {
		p = al
		goto a
	}
	aF = cN
	R = al
	ak = aH + ak
	S = U
	aG = aI
	bs = T
	goto aj
aq:
	p = -1
	goto a
as:
	bu = aJ
	goto at
au:
	m.G0 = N + 16
	m.StepsLeft = b
	return p
}
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cX, cY, cZ, c0, c1, E, c2, c3, c4, c5, c6, c7, c8, s, B int32
	var z, bu, aP, bv, aQ, c9, da, db, dc, dd, de, df, f, dg, dh, bw int32
	var ag, A, di, ah, aR, dj, bx, ai, e, X, t, dk, dl, by, dm, dn int32
	var bz, C, do, aS, bA, F, aj, dp, dq, Y, ak, dr, bB, bC, bD, al int32
	var am, an, ao, ds, bE, ap, dt, du, dv, dw, dx, aq, dy, dz, dA, dB int32
	var aT, bF, bG, bH, dC, dD, dE, dF, dG, dH, dI, bI, dJ, dK, aU, Z int32
	var dL, G, dM, dN, dO, dP, dQ, dR, bJ, dS, dT, aV, dU, bK, dV, aW int32
	var dW, ar, aX, aY, aZ, dX, bL, bM, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var as, d6, d7, d8, bN, d9, ea, aa, at, au, av, aw, ax, eb, bO, bP int32
	var ec, ed, ab, H, d, T, c, I, ee, ef, eg, ay, eh, bQ, ei, ej int32
	var bR, ek, az, D, el, bS, em, en, eo, ep, eq, bT, er, es, aA, bU int32
	var et, a0, eu, ev, ew, ex, ey, ez, eA, eB, bV, eC, eD, a1, eE, bW int32
	var eF, eG, a2, eH, eI, eJ, eK, eL, eM, bX, eN, eO, eP, bY, eQ, ac int32
	var eR, aB, J, eS, eT, eU, aC, eV, bZ, eW, b0, b1, b2, g, q, h int32
	var eX, aD, eY, b3, b4, b5, a3, eZ, b6, e0, e1, e2, e3, e4, aE, e5 int32
	var e6, e7, e8, aF, a4, a5, a6, e9, fa, fb, fc, fd, fe, ff, fg, b7 int32
	var b8, b9, fh, fi, ca, fj, fk, fl, fm, fn, fo, fp, aG, fq, fr, fs int32
	var cb, ft, a7, fu, cc, cd, fv, U, fw, K, fx, fy, fz, fA, ce, fB int32
	var fC, a8, fD, cf, fE, a9, fF, fG, cg, V, fH, fI, ch, fJ, fK, ci int32
	var cj, ba, fL, fM, ad, fN, fO, ck, bb, cl, cm, cn, co, aH, aI, fP int32
	var bc, fQ, fR, fS, fT, fU, bd, fV, fW, fX, ae, cp, cq, fY, fZ, f0 int32
	var f1, f2, f3, f4, cr, f5, cs, f6, aJ, aK, f7, ct, be, f8, f9, L int32
	var ga, bf, cu, gb, cv, cw, gc, gd, ge, gf, gg, gh, bg, gi, gj, gk int32
	var cx, gl, bh, gm, aL, N, gn, cy, aM, O, gp, cz, cA, cB, bi, bj int32
	var gq, gr, gs, bk, gt, bl, P, gu, cC, gv, gw, Q, gx, cD, cE, cF int32
	var cG, cH, bm, gy, bn, gz, gA, gB, gC, gD, bo, gE, gF, gG, af, cI int32
	var cJ, gH, gI, gJ, gK, gL, gM, gN, cK, gO, cL, gP, aN, aO, gQ, cM int32
	var bp, gR, gS, R, gT, bq, cN, gU, cO, cP, gV, gW, gX, gY, gZ, g0 int32
	var br, g1, g2, g3, cQ, g4, cR, u, v, r, w, x, y, g5, cS, cT int32
	var cU, cV, bs, cW, g6, g7, bt, g8, g9, ha, i, j, k, l, n, o int32
	var p, hb, hc, hd, he, hf, hg, S, hh, hi, hj int32
	W = 0
	cX = m.G1
	if cX == 2 {
		goto r
	}
	s = l0
	B = l1
	z = l2
	bu = W
	aP = W
	bv = W
	aQ = W
s:
	c9 = m.G1
	if c9 == 2 {
		goto t
	}
	f = W
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	ag = bu
	A = bv
w:
	di = m.G1
	if di == 0 {
		goto x
	}
	ai = s
	e = ag
	X = aP
	t = aQ
y:
	dk = m.G1
	if dk|ai == 0 {
		C = X >> 1
		goto z
	}
	dl = m.G1
	by = 0
	if base.B2i32(dl == by)|base.B2i32(f == by) != 0 {
		goto A
	}
	bz = X
B:
	C = bz
z:
	do = m.G1
	if do == 0 {
		goto C
	}
	al = ai
	am = B
	an = z
	ao = C
D:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	ea = m.G1
	if ea == 0 {
		u = al
		v = am
		r = an
		w = e
		x = ao
		y = t
		goto b
	}
	aa = al
	at = am
	au = an
	av = e
	aw = ao
	ax = t
h:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	ed = m.G1
	if ed == 0 {
		goto I
	}
	ab = aa
	H = at
	d = au
	T = av
	c = aw
	I = ax
c:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ay = ab
K:
	eh = m.G1
	if eh == 0 {
		goto L
	}
	az = ay
	D = T
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	ac = I
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	aB = az
	J = H
Q:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	aC = aB
S:
	eV = m.G1
	if eV == 0 {
		goto T
	}
	b0 = aC
	b1 = D
U:
	b2 = b0
	g = J
	q = b1
	h = ac
V:
	eX = m.G1
	if eX != 0 {
		goto W
	}
	aD = base.B2i32(q == 0)
X:
	eY = m.G1
	if eY == 0 {
		goto Y
	}
	a3 = aD
Z:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	a7 = a3
ab:
	fu = m.G1
	if fu == 0 {
		goto ac
	}
	aH = a7
	aI = d
ad:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
	bh = aI
af:
	gm = m.G1
	if gm == 0 {
		u = aH
		v = g
		r = bh
		w = q
		x = c
		y = h
		goto b
	}
	aL = aH
	N = bh
d:
	gn = m.G1
	if gn == 0 {
		goto ag
	}
	aM = aL
	O = q
ah:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	bj = aM
aj:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	bk = O
al:
	gt = m.G1
	if gt == 0 {
		goto am
	}
an:
	bl = bj
	P = bk
ao:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	Q = N
aq:
	gx = m.G1
	if gx == 0 {
		goto ar
	}
	bm = bl
as:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
	cR = Q
au:
	u = bm
	v = g
	r = cR
	w = P
	x = c
	y = h
b:
	g5 = m.G1
	if g5 == 0 {
		goto av
	}
	cS = u
	cT = v
	cU = r
	cV = w
	bs = x
	cW = y
aw:
	g6 = m.G1
	if g6 == 0 {
		goto ax
	}
	bt = cS
ay:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
aA:
	ha = m.G1
	if ha == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 28
	c1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	s = c2
	B = c8
	z = c3
	bu = c4
	aP = c5
	bv = c6
	aQ = c7
	goto s
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = p
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = o
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 28
	m.StepsLeft = b
	return 0
t:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	f = df
	goto u
v:
	dh = m.G0
	bw = dh - 16
	m.G0 = bw
	ag = base.B2i32(s <= 0)
	A = bw
	goto w
x:
	if ag != 0 {
		aa = s
		at = B
		au = z
		av = ag
		aw = aP
		ax = aQ
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	aR = base.B2i32(s == 1)
	if s == 1 {
		ab = s
		H = B
		d = z
		T = ah
		c = 0
		I = aR
		goto c
	}
	dj = base.B2i32(s != 2)
	if s != 2 {
		aa = s
		at = B
		au = z
		av = ah
		aw = dj
		ax = aR
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ai = base.B2i32(bx&1 == 0)
	e = ah
	X = bx
	t = aR
	goto y
A:
	m.StepsLeft = b - 1
	dm = Fn5792(m, X)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = ai
		j = B
		k = z
		l = e
		n = X
		o = t
		p = 0
		goto a
	}
	bz = dm
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bA = 0
	F = base.B2i32(bA <= C)
	if F == bA {
		goto aC
	}
	dq = base.B2i32(C <= aS)
	if C <= aS {
		ab = dq
		H = F
		d = z
		T = e
		c = C
		I = t
		goto c
	}
	Y = C
aD:
	ak = 2
	dr = base.B2i32(e == 0)
	if e == 0 {
		u = dr
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bB = e & 3
	if bB != 0 {
		u = bB
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = base.B2i32(bC&31 != 6)
	if bC&31 != 6 {
		u = bD
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	al = bD
	am = F
	an = ak
	ao = Y
	goto D
aC:
	aj = aS + C
	dp = base.B2i32(aj < 0)
	if aj < 0 {
		Y = aj
		goto aD
	}
	ab = dp
	H = F
	d = z
	T = e
	c = aj
	I = t
	goto c
E:
	bE = 2
	ap = 0
	dt = m.G1
	if dt == bE {
		goto aE
	}
	aT = bE
	bF = ap
	bG = ap
	bH = ap
aF:
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	bI = ap
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	aX = bF
	aY = bG
	aZ = bH
aJ:
	dX = m.G1
	bL = 0
	if base.B2i32(dX == bL)|base.B2i32(bI == bL) != 0 {
		goto aK
	}
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
i:
	bN = 1
	d9 = m.G1
	if d9 == bN {
		i = al
		j = am
		k = an
		l = e
		n = ao
		o = t
		p = bN
		goto a
	}
	goto F
aE:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aT = dy
	bF = dz
	bG = dB
	bH = dA
	goto aF
aN:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aT
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	goto i
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bI = dI
	goto aH
aI:
	dK = m.G0
	aU = dK - 16
	m.G0 = aU
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = Z
	dL = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	G = dL
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	if dM != 0 {
		goto aP
	}
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dP&2147418113 == 1717960705 {
		goto aR
	}
	bJ = G + 28
	dS = *(*int32)(unsafe.Add(a, uint32(Z)))
	dT = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(bJ) < uint32(dS+dT<<2) {
		G = bJ
		goto aO
	}
	ar = 0
e:
	aX = ar
	aY = Z
	aZ = aU
	goto aJ
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dU&2 != 0 {
		ar = aV
		goto e
	}
	bK = aV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bK-4)))
	aW = dV & -4
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dW&2 == 0 {
		bK = aW
		goto aT
	}
	ar = aW
	goto e
aP:
	dN = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dN != 0 {
		goto aS
	}
	goto aQ
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	ar = dR
	goto e
aK:
	bM = 1
	m.StepsLeft = b - 1
	Fn8544(m, aY, aX, bM, aT)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bM {
		goto aN
	}
	goto aL
aM:
	m.G0 = aZ + 16
	goto i
G:
	bO = 1
	bP = 2
	m.StepsLeft = b - 1
	Fn8492(m, aa, bO, bP)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bO {
		i = aa
		j = at
		k = au
		l = av
		n = aw
		o = ax
		p = bP
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	ef = Fn7492(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		i = ab
		j = H
		k = d
		l = T
		n = c
		o = I
		p = 3
		goto a
	}
	ay = ef
	goto K
L:
	if ay != 0 {
		b2 = ay
		g = H
		q = T
		h = I
		goto V
	}
	bQ = d + 16
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ei&32 != 0 {
		goto aU
	}
	bR = bQ
aV:
	ek = *(*int32)(unsafe.Add(a, uint32(d+12)))
	az = ek
	D = bR
	goto M
aU:
	ej = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = ej
	goto aV
N:
	bS = 0
	em = m.G1
	if em == 2 {
		goto aW
	}
	aA = d
	bU = bS
aX:
	et = m.G1
	if et != 0 {
		goto aY
	}
	a0 = 0
aZ:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto a0
	}
	bV = bS
a1:
	if base.B2i32(eu == 0)|base.B2i32(bV == 0) != 0 {
		goto a2
	}
	a1 = aA
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eQ = m.G1
	if eQ == 1 {
		i = az
		j = H
		k = d
		l = D
		n = c
		o = I
		p = 4
		goto a
	}
	ac = bY
	goto O
a5:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aA
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = a0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	bY = 0
	goto j
aW:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bT)))
	es = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aA = er
	bU = es
	goto aX
aY:
	a0 = bU
	goto aZ
a0:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bV = eB
	goto a1
a2:
	m.StepsLeft = b - 1
	eC = Fn3462(m, aA)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto a5
	}
	a1 = eC
	goto a3
a4:
	if a1 < 0 {
		a2 = a0
		goto k
	}
	bW = a1 & 16777215
	eF = *(*int32)(unsafe.Add(a, _consts[59]))
	if eF <= bW {
		a2 = 0
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bW<<4)+uint32(_consts[60])))
	a2 = eG
k:
	bY = a2
	goto j
P:
	aB = az + D
	J = D + c
	goto Q
R:
	m.StepsLeft = b - 1
	eT = Fn7000(m, ac, D, J, aB)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = aB
		j = J
		k = d
		l = D
		n = c
		o = ac
		p = 5
		goto a
	}
	aC = eT
	goto S
T:
	bZ = base.B2i32(aC != J)
	if aC != J {
		cS = bZ
		cT = J
		cU = d
		cV = D
		bs = c
		cW = ac
		goto aw
	}
	eW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b0 = bZ
	b1 = eW
	goto U
W:
	aD = b2
	goto X
Y:
	if aD != 0 {
		aL = aD
		N = d
		goto d
	}
	b3 = q & 3
	if b3 != 0 {
		aL = b3
		N = d
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b5 = base.B2i32(b4&31 != 6)
	if b4&31 != 6 {
		aL = b5
		N = d
		goto d
	}
	a3 = b5
	goto Z
aa:
	b6 = 0
	e0 = m.G1
	if e0 == 2 {
		goto a6
	}
	aF = q
	a4 = d
	a5 = c
	a6 = b6
a7:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto a8
	}
	b7 = b6
a9:
	if base.B2i32(e9 == 0)|base.B2i32(b7 == 0) != 0 {
		goto ba
	}
	ca = aF
bb:
	fj = m.G1
	if fj == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ft = m.G1
	if ft == 1 {
		i = a3
		j = g
		k = d
		l = q
		n = c
		o = h
		p = 6
		goto a
	}
	a7 = cb
	goto ab
a6:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 16
	e4 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = e5
	a4 = e6
	a5 = e7
	a6 = e8
	goto a7
bd:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = b9
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = a6
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	cb = 0
	goto l
a8:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	b7 = fg
	goto a9
ba:
	b8 = 1
	b9 = 0
	m.StepsLeft = b - 1
	fh = Fn6847(m, aF, a4, a5, a6, b8, b9)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == b8 {
		goto bd
	}
	ca = fh
	goto bb
bc:
	cb = ca
	goto l
ac:
	cc = 0
	cd = base.B2i32(cc <= a7)
	if cd == cc {
		goto be
	}
	fv = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(fv-16)+12)) = U
	fw = *(*int32)(unsafe.Add(a, uint32(U+8)))
	K = fw
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(K)))
	if fx != 0 {
		goto bg
	}
bh:
	fz = *(*int32)(unsafe.Add(a, uint32(K+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fA&2147418113 == 1717960705 {
		goto bi
	}
	ce = K + 28
	fB = *(*int32)(unsafe.Add(a, uint32(U)))
	fC = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(ce) < uint32(fB+fC<<2) {
		K = ce
		goto bf
	}
f:
	ci = U + 68
bj:
	cj = 2
	ba = *(*int32)(unsafe.Add(a, uint32(ci)))
	if ba == 0 {
		ad = cj
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fL&126976 != 8192 {
		ad = cj
		goto m
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	ad = fM
m:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if fN&32 != 0 {
		goto bk
	}
	ck = ad + 36
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = 0
	cm = base.B2i32(bb+1073741824 < cl)
	if cm == cl {
		goto bm
	}
	aH = cm
	aI = bb
	goto ad
be:
	u = cd
	v = g
	r = 2
	w = q
	x = c
	y = h
	goto b
n:
	ci = V - 8
	goto bj
g:
	fH = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if fH == V {
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	ch = 5
	if fI&ch != ch {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(V+4)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+1)))
	if fK&1 == 0 {
		goto n
	}
	goto f
bi:
	fG = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(fG+4)))
	if cg == 0 {
		goto f
	}
	V = cg
	goto g
bn:
	a8 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if fD&2 != 0 {
		V = a8
		goto g
	}
	cf = a8
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	a9 = fE & -4
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if fF&2 == 0 {
		cf = a9
		goto bo
	}
	V = a9
	goto g
bg:
	fy = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fy != 0 {
		goto bn
	}
	goto bh
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	ck = fO
	goto bl
bm:
	cn = 1
	co = bb << (uint(cn) % 32)
	u = co
	v = g
	r = co | cn
	w = q
	x = c
	y = h
	goto b
ae:
	bc = 0
	fQ = m.G1
	if fQ == 2 {
		goto bp
	}
	ae = aI
	cp = bc
	cq = bc
bq:
	fY = m.G1
	if fY == 2 {
		goto br
	}
	cr = bc
bs:
	f5 = m.G1
	if f5 == 0 {
		goto bt
	}
	aJ = cp
	aK = cq
bu:
	f7 = m.G1
	ct = 0
	if base.B2i32(f7 == ct)|base.B2i32(cr == ct) != 0 {
		goto bv
	}
	L = aJ
bw:
	ga = m.G1
	if ga == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gl = m.G1
	if gl == 1 {
		i = aH
		j = g
		k = aI
		l = q
		n = c
		o = h
		p = 7
		goto a
	}
	bh = cx
	goto af
bp:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(bd)))
	fW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ae = fV
	cp = fW
	cq = fX
	goto bq
by:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = aK
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 12
	cx = 0
	goto o
br:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cr = f4
	goto bs
bt:
	cs = ae >> 31
	f6 = *(*int32)(unsafe.Add(a, _consts[46]))
	aJ = f6
	aK = cs ^ ae - cs
	goto bu
bv:
	be = 1
	m.StepsLeft = b - 1
	f8 = Fn3147(m, aJ, be, be)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == be {
		goto by
	}
	L = f8
	goto bw
bx:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf&16384 != 0 {
		goto bz
	}
	gb = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = aK
	cv = bf
	cw = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = cw
	if ae < 0 {
		goto bB
	}
bC:
	cx = L
	goto o
bz:
	cu = bf&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	cv = cu
	cw = aK
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(L))) = cv & -8193
	goto bC
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aM = base.B2i32(cy == 0)
	O = cy
	goto ah
ai:
	if aM != 0 {
		bi = aM
		goto p
	}
	cz = O & 3
	if cz != 0 {
		bi = cz
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	cB = base.B2i32(cA&31 == 5)
	if cA&31 == 5 {
		bl = cB
		P = O
		goto ao
	}
	bi = cB
p:
	bj = bi
	goto aj
ak:
	m.StepsLeft = b - 1
	gr = Fn5985(m, O, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		i = bj
		j = g
		k = N
		l = O
		n = c
		o = h
		p = 8
		goto a
	}
	bk = gr
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bk
	goto an
ap:
	cC = 1
	m.StepsLeft = b - 1
	gv = Fn7548(m, N, P, c, cC)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cC {
		i = bl
		j = g
		k = N
		l = P
		n = c
		o = h
		p = 9
		goto a
	}
	Q = gv
	goto aq
ar:
	cD = 0
	cE = base.B2i32(cD <= Q)
	if cE == cD {
		goto bD
	}
	cF = base.B2i32(1073741823 < uint32(Q))
	if cF == 0 {
		goto bE
	}
	bm = cF
	goto as
bD:
	u = cE
	v = g
	r = 2
	w = P
	x = c
	y = h
	goto b
bE:
	cG = 1
	cH = Q << (uint(cG) % 32)
	u = cH
	v = g
	r = cH | cG
	w = P
	x = c
	y = h
	goto b
at:
	bn = 0
	gz = m.G1
	if gz == 2 {
		goto bF
	}
	af = Q
	cI = bn
	cJ = bn
bG:
	gH = m.G1
	if gH == 2 {
		goto bH
	}
	cK = bn
bI:
	gO = m.G1
	if gO == 0 {
		goto bJ
	}
	aN = cI
	aO = cJ
bK:
	gQ = m.G1
	cM = 0
	if base.B2i32(gQ == cM)|base.B2i32(cK == cM) != 0 {
		goto bL
	}
	R = aN
bM:
	gT = m.G1
	if gT == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g4 = m.G1
	if g4 == 1 {
		i = bm
		j = g
		k = Q
		l = P
		n = c
		o = h
		p = 10
		goto a
	}
	cR = cQ
	goto au
bF:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bo)))
	gF = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	af = gE
	cI = gF
	cJ = gG
	goto bG
bO:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(br))) = af
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aO
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	cQ = 0
	goto q
bH:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cK = gN
	goto bI
bJ:
	cL = af >> 31
	gP = *(*int32)(unsafe.Add(a, _consts[46]))
	aN = gP
	aO = cL ^ af - cL
	goto bK
bL:
	bp = 1
	m.StepsLeft = b - 1
	gR = Fn3147(m, aN, bp, bp)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == bp {
		goto bO
	}
	R = gR
	goto bM
bN:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq&16384 != 0 {
		goto bP
	}
	gU = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = aO
	cO = bq
	cP = 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cP
	if af < 0 {
		goto bR
	}
bS:
	cQ = R
	goto q
bP:
	cN = bq&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	cO = cN
	cP = aO
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(R))) = cO & -8193
	goto bS
av:
	m.G0 = A + 16
	m.StepsLeft = b
	return r
ax:
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	g7 = *(*int32)(unsafe.Add(a, _consts[61]))
	bt = g7
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3887(m, bt, 16779482, A)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		i = bt
		j = cT
		k = cU
		l = cV
		n = bs
		o = cW
		p = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, av, r, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	av = L
	r = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	av = bt
	r = bs
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn7720(m, N, O, 8192)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[59]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[60])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = base.B2i32(g != aH)
	if g != aH {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	U = b0
	V = aJ
	W = bY
	w = bZ
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	if g == bS {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn7417(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7454(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn3484(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3490(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3997(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-97)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-97)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-97)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-97)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-97)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 - 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 - 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba - 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc - 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd - 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c5 = *(*int32)(unsafe.Add(a, _consts[4]))
	af = c5
	ag = c3
	y = c4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn7417(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn7721(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn7722(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[62]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3887(m, at, 16815822, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, av, r, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	av = L
	r = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	av = bt
	r = bs
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn7720(m, N, O, 16384)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[59]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[60])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = base.B2i32(g != aH)
	if g != aH {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	U = b0
	V = aJ
	W = bY
	w = bZ
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	if g == bS {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn7417(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7454(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn3484(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3490(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3997(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-65)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-65)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-65)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-65)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-65)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc | 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd | 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c5 = *(*int32)(unsafe.Add(a, _consts[4]))
	af = c5
	ag = c3
	y = c4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn7417(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn7721(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn7722(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[62]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3887(m, at, 16815822, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cd, ce, cf, cg, ch, f, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, u, ae, c, bm, bn, bo, aU, aV, af, ag, ah, ai, cu int32
	var cv, cw, cx, cy, cz, cA, e, cB, cC, bp, cD, bq, br, aW, aj, d int32
	var cE, bs, aX, cF, bt, cG, cH, ak, cI, bu, bv, cJ, cK, aY, aZ, cL int32
	var cM, bw, al, a0, a1, w, cN, a2, bx, A, by, B, bz, a3, a4, am int32
	var a5, cO, a6, C, an, cP, bA, bB, bC, a7, a8, cQ, cR, bD, cS, a9 int32
	var cT, H, bE, cU, D, E, y, v, cV, cW, cX, x, cY, cZ, c0, bF int32
	var ao, bG, ba, bH, bb, c1, c2, bI, bJ, ap, aq, c3, bK, c4, c5, c6 int32
	var bL, ar, c7, bM, bN, c8, c9, bc, da, db, bd, bO, dc, dd, U, I int32
	var as, F, at, V, au, de, df, dg, W, dh, di, dj, X, Y, Z, aa int32
	var dk, dl, dm, be, dn, bP, bQ, bf, J, K, av, aw, ax, ay, az, do int32
	var bR, aA, L, dp, aB, dq, dr, ds, dt, du, N, dv, dw, dx, dy, dz int32
	var dA, aC, G, z, bg, bS, bT, dB, dC, dD, dE, dF, dG, dH, bh, dI int32
	var dJ, bU, bV, O, bW, ab, dK, dL, bX, dM, dN, bi, dO, bY, bZ, P int32
	var dP, aD, dQ, dR, b0, dS, aE, dT, dU, aF, dV, bj, dW, b1, dX, aG int32
	var b2, dY, b3, b4, ac, dZ, b5, bk, d0, b6, b7, b8, d1, d2, d3, d4 int32
	var d5, d6, Q, d7, d8, d9, b9, ea, aH, eb, aI, ec, ed, ee, ca, aJ int32
	var R, S, cb, aK, aL, aM, aN, aO, aP, ef, ad, eg, eh, aQ, ei, ej int32
	var ek, bl, el, aR, T, em, aS, en, eo, ep, aT, eq, er, cc, es, g int32
	var h, i, j, k, l, n, o, p, q, r, et, eu, ev, ew, ex, ey int32
	var s, ez, eA, eB int32
	t = 0
	cd = m.G1
	if cd == 2 {
		goto k
	}
	u = l0
	ae = l1
	c = l2
	bm = t
	bn = t
	bo = t
	aU = t
	aV = t
	af = t
	ag = t
	ah = t
	ai = t
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	e = t
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	aW = bm
	aj = bn
	d = bo
p:
	cE = m.G1
	if aj != 0 {
		goto q
	}
	bs = 1
r:
	aX = 0
	cF = m.G1
	if base.B2i32(cF == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
	bt = aX
t:
	if bt != 0 {
		goto u
	}
	ak = aW
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	al = ak
	a0 = aj
	a1 = aU
	w = aV
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	bx = a0
z:
	A = ae
	by = al
	B = bx
	bz = a1
	a3 = af
	a4 = ag
	am = ah
	a5 = ai
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto B
	}
	C = by
	an = bz
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	a8 = an
E:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	a9 = C
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
I:
	H = a9
	bE = a8
J:
	cU = m.G1
	if cU == 0 {
		goto K
	}
	D = bE
	E = a3
	y = a4
	v = a5
L:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	x = am
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	ba = A
	bH = H
	bb = B
R:
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	ap = u
	aq = bH
T:
	c3 = m.G1
	if ap != 0 {
		goto U
	}
	bK = 1
V:
	if bK != 0 {
		goto W
	}
	ar = aq
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	U = ap
	I = ba
	as = ar
	F = bb
	at = D
	V = w
	au = E
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	W = as
ab:
	dh = m.G1
	if dh == 0 {
		goto ac
	}
	X = at
	Y = V
	Z = au
	aa = y
ad:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	be = I
af:
	dn = m.G1
	if dn == 0 {
		aJ = U
		R = be
		S = W
		cb = F
		aK = X
		aL = Y
		aM = Z
		aN = aa
		aO = x
		aP = v
		goto ag
	}
	bP = U
	bQ = be
	bf = W
	J = F
	K = X
	av = Y
	aw = Z
	ax = aa
	ay = x
	az = v
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	aA = bP
	L = bQ
aj:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	aH = bf
al:
	eb = m.G1
	if eb != 0 {
		goto am
	}
	aI = aH + J
an:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	ca = L
ap:
	aJ = aA
	R = ca
	S = aH
	cb = aI
	aK = K
	aL = av
	aM = aw
	aN = ax
	aO = ay
	aP = az
ag:
	ef = m.G1
	if ef != 0 {
		goto aq
	}
	ad = base.B2i32(0 < S)
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	aQ = aJ
at:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	bl = S
av:
	el = m.G1
	if el == 0 {
		cc = bl
		goto aw
	}
	aR = aQ
	T = bl
c:
	em = m.G1
	if em != 0 {
		goto ax
	}
	aS = aR - (R + T)
ay:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	aT = T
aA:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	cc = aT
aw:
	es = m.G1
	if es == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 48
	ch = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = ci
	ae = ct
	c = cj
	bm = ck
	bn = cl
	bo = cm
	aU = cn
	aV = co
	af = cp
	ag = cq
	ah = cs
	ai = cr
	goto l
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = r
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 48
	m.StepsLeft = b
	return 0
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	e = cA
	goto n
o:
	cC = m.G0
	bp = cC - 288
	m.G0 = bp
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = 127
	br = int32(uint32(cD)>>22) & bq
	aW = br
	aj = base.B2i32(br != bq)
	d = bp
	goto p
q:
	bs = cE
	goto r
s:
	bt = bs
	goto t
u:
	m.StepsLeft = b - 1
	cG = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = u
		h = ae
		i = aW
		j = aj
		k = aU
		l = aV
		n = af
		o = ag
		p = ah
		q = ai
		r = 0
		goto a
	}
	ak = cG
	goto v
w:
	bu = 0
	if ak < bu {
		aY = bu
		goto d
	}
	bv = ak & 16777215
	cJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if cJ <= bv {
		aY = 0
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[60])))
	aY = cK
d:
	aZ = c + 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cL&32 != 0 {
		goto aE
	}
	bw = aZ
aF:
	al = base.B2i32(u <= 0)
	a0 = bw
	a1 = aY
	w = aZ
	goto x
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bw = cM
	goto aF
y:
	if al != 0 {
		bP = u
		bQ = ae
		bf = al
		J = a0
		K = a1
		av = w
		aw = af
		ax = ag
		ay = ah
		az = ai
		goto ah
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	bx = a2
	goto z
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a6
	C = a6
	an = base.B2i32(a6 == 0)
	goto C
D:
	if an != 0 {
		a7 = an
		goto e
	}
	bA = C & 3
	if bA != 0 {
		a7 = bA
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	bC = base.B2i32(bB&31 == 5)
	if bB&31 == 5 {
		H = C
		bE = bC
		goto J
	}
	a7 = bC
e:
	a8 = a7
	goto E
F:
	m.StepsLeft = b - 1
	cR = Fn5985(m, C, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cS = m.G1
	if cS == bD {
		g = u
		h = A
		i = C
		j = B
		k = a8
		l = w
		n = a3
		o = a4
		p = am
		q = a5
		r = bD
		goto a
	}
	a9 = cR
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a9
	goto I
K:
	D = d + 16
	E = base.B2i32(B == 0)
	y = d + 12
	v = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	cW = Fn3496(m, c, H)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = u
		h = A
		i = H
		j = B
		k = D
		l = w
		n = E
		o = y
		p = am
		q = v
		r = 2
		goto a
	}
	x = cW
	goto N
O:
	m.StepsLeft = b - 1
	Fn7734(m, H, D, E, y, v, x)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = u
		h = A
		i = H
		j = B
		k = D
		l = w
		n = E
		o = y
		p = x
		q = v
		r = 3
		goto a
	}
	goto P
Q:
	bF = A + 4
	ao = B + 1
	bG = base.B2i32(ao != u)
	if ao != u {
		A = bF
		by = bG
		B = ao
		bz = D
		a3 = E
		a4 = y
		am = x
		a5 = v
		goto A
	}
	ba = bF
	bH = bG
	bb = ao
	goto R
S:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = 127
	bJ = int32(uint32(c2)>>22) & bI
	ap = base.B2i32(bJ != bI)
	aq = bJ
	goto T
U:
	bK = c3
	goto V
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto aG
	}
	bL = aq
aH:
	ar = bL
	goto X
aG:
	m.StepsLeft = b - 1
	c5 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = ap
		h = ba
		i = aq
		j = bb
		k = D
		l = w
		n = E
		o = y
		p = x
		q = v
		r = 4
		goto a
	}
	bL = c5
	goto aH
Y:
	bM = 0
	if ar < bM {
		bc = bM
		goto f
	}
	bN = ar & 16777215
	c8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if c8 <= bN {
		bc = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[60])))
	bc = c9
f:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aI
	}
	bd = w
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = bO
	I = bc
	as = d + 16
	F = bd + bO
	at = dc
	V = bd
	au = dd
	goto Z
aI:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = db
	goto aJ
aa:
	m.StepsLeft = b - 1
	df = Fn7735(m, V, F, I, as, at, au)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = U
		h = I
		i = as
		j = F
		k = at
		l = V
		n = au
		o = y
		p = x
		q = v
		r = 5
		goto a
	}
	W = df
	goto ab
ac:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = d + 16
	Y = W + V
	Z = di
	aa = dj
	goto ad
ae:
	m.StepsLeft = b - 1
	dl = Fn7736(m, c, Y, F, I, X, Z, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = U
		h = I
		i = W
		j = F
		k = X
		l = Y
		n = Z
		o = aa
		p = x
		q = v
		r = 6
		goto a
	}
	be = dl
	goto af
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = bR
	L = J + bR
	goto aj
ak:
	aB = 0
	dq = m.G1
	if dq == 2 {
		goto aK
	}
	aC = c
	G = J
	z = L
	bg = K
	bS = aB
	bT = aB
aL:
	dB = m.G1
	if dB == 2 {
		goto aM
	}
	bh = aB
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	O = bS
	bW = aB
	ab = bT
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
aR:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(bh == bX) != 0 {
		goto aS
	}
	bi = aC
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	bY = O
aV:
	bZ = bi
	P = bY
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP != 0 {
		goto aX
	}
	aD = ab + 12
aY:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(bh == 1) != 0 {
		goto aZ
	}
	aE = aD
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	bj = P
a2:
	dW = m.G1
	if dW == 0 {
		ac = bj
		goto b
	}
	b1 = bj
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	b4 = b1
a5:
	ac = b4
b:
	dZ = m.G1
	if dZ != 0 {
		goto a6
	}
	b5 = ac - G
a7:
	bk = b5
g:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		g = aA
		h = L
		i = bf
		j = J
		k = K
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = 7
		goto a
	}
	aH = b9
	goto al
aK:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 24
	du = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(N)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aC = dv
	G = dw
	z = dx
	bg = dy
	bS = dz
	bT = dA
	goto aL
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b8
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = ab
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	b9 = 0
	goto h
aM:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bh = dH
	goto aN
aO:
	dJ = m.G0
	bU = dJ - 16
	m.G0 = bU
	bV = 0
	O = bV
	bW = base.B2i32(G == bV)
	ab = bU
	goto aP
aQ:
	if bW != 0 {
		bk = O
		goto g
	}
	if uint32(z) <= uint32(G) {
		bk = O
		goto g
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn7492(m, aC)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		b6 = aC
		b7 = O
		b8 = 0
		goto i
	}
	bi = dM
	goto aT
aU:
	if bi != 0 {
		b1 = O
		goto a3
	}
	bY = G
	goto aV
aX:
	aD = bZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	dR = Fn3505(m, P, z, aD, bg)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	dS = m.G1
	if dS == b0 {
		b6 = aD
		b7 = P
		b8 = b0
		goto i
	}
	aE = dR
	goto a0
a1:
	if uint32(aE-9) < 5 {
		goto j
	}
	if aE == 0 {
		goto j
	}
	if aE != 32 {
		ac = P
		goto b
	}
j:
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aF = P + dU
	dV = base.B2i32(uint32(aF) < uint32(z))
	if uint32(aF) < uint32(z) {
		bZ = dV
		P = aF
		goto aW
	}
	bj = aF
	goto a2
a4:
	aG = G
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b2 != 0 {
		goto ba
	}
bb:
	b3 = aG + 1
	if b3 != z {
		aG = b3
		goto a9
	}
	b4 = z
	goto a5
ba:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[63]))))
	if dY == 0 {
		ac = aG
		goto b
	}
	goto bb
a6:
	b5 = ac
	goto a7
a8:
	m.G0 = ab + 16
	b9 = bk
	goto h
am:
	aI = J
	goto an
ao:
	m.StepsLeft = b - 1
	ed = Fn7738(m, c, aI, L, K)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = aA
		h = L
		i = aH
		j = aI
		k = K
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = 8
		goto a
	}
	ca = ed
	goto ap
aq:
	ad = cb
	goto ar
as:
	if ad != 0 {
		aR = aJ
		T = S
		goto c
	}
	if 0 < R {
		aR = aJ
		T = S
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = eh
	goto at
au:
	m.StepsLeft = b - 1
	ej = Fn7447(m, aQ, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		g = aQ
		h = R
		i = S
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 9
		goto a
	}
	bl = ej
	goto av
ax:
	aS = aR
	goto ay
az:
	m.StepsLeft = b - 1
	eo = Fn7512(m, c, T, aS)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = aS
		h = R
		i = T
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	aT = eo
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn7498(m, aT, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = aS
		h = R
		i = aT
		j = ad
		k = aK
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 11
		goto a
	}
	goto aC
aD:
	m.G0 = d + 288
	m.StepsLeft = b
	return cc
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, e, I, z, ac, aZ, aC, aD, a0, T, J, j, k, cd int32
	var ce, cf, cg, ch, ci, cj, h, ck, cl, a1, cm, ad, A, cn, a2, a3 int32
	var co, cp, U, cq, aE, cr, a4, cs, ct, cu, K, cv, B, cw, cx, cy int32
	var cz, a5, cA, cB, aF, cC, a6, cD, aG, cE, cF, a7, L, cG, cH, a8 int32
	var cI, cJ, a9, ba, aH, cK, cL, l, cM, cN, cO, bb, cP, bc, bd, cQ int32
	var cR, ae, aI, be, C, f, aJ, c, af, cS, cT, bf, bg, ag, ah, cU int32
	var bh, cV, cW, bi, cX, bj, ai, cY, bk, bl, cZ, c0, aK, bm, aj, V int32
	var W, c1, bn, c2, c3, aL, ak, X, c4, c5, c6, c7, c8, c9, aM, da int32
	var db, dc, al, aN, aO, dd, de, df, dg, dh, di, dj, dk, bo, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, aP, du, dv, dw, bq, dx, aQ, dy int32
	var br, bs, dz, bt, Y, D, E, F, dA, am, dB, an, bu, G, aR, dC int32
	var bv, dD, dE, dF, dG, dH, bw, dI, dJ, ao, bx, dK, dL, dM, dN, dO int32
	var dP, dQ, by, dR, dS, aS, dT, bz, dU, dV, bA, dW, dX, dY, dZ, d0 int32
	var d1, d2, bB, d3, d4, d5, bC, d6, H, d7, ap, d8, bD, bE, N, O int32
	var P, Q, bF, R, n, bG, d9, ea, aT, eb, aU, ec, ed, bH, bI, bJ int32
	var ee, ef, aV, bK, eg, aq, Z, eh, ei, ej, ar, ek, el, aa, ab, em int32
	var en, eo, aW, ep, bL, aX, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var eq, as, at, S, au, av, aw, ax, ay, az, er, aA, es, et, eu, aB int32
	var ev, ew, aY, ex, o, p, q, r, s, t, u, v, w, x, y, ey int32
	var ez, eA, eB, eC, eD, g, eE, eF, eG int32
	i = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	e = l0
	I = l1
	z = l2
	ac = l3
	aZ = i
	aC = i
	aD = i
	a0 = i
	T = i
	J = i
	j = i
	k = i
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	h = i
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ad = aZ
	A = a0
r:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(h == a2) != 0 {
		goto s
	}
	U = ac
t:
	cq = m.G1
	if cq != 0 {
		goto u
	}
	aE = base.B2i32(0 <= U)
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	C = I
	f = U
	aJ = aE
	c = aC
	af = aD
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	ag = aJ
	ah = af
z:
	cU = m.G1
	if ah != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	ai = ag
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	aj = ai
	V = ah
	W = T
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	ak = aj
	X = J
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	aQ = ak
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
	br = aQ
	bs = X
L:
	dz = m.G1
	if dz != 0 {
		goto M
	}
	bt = f + 1
N:
	Y = bt
	D = V
	E = W
	F = bs
d:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	am = z
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	G = am
	aR = Y
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	H = aR
T:
	d7 = m.G1
	if d7 != 0 {
		goto U
	}
	ap = base.B2i32(G < 2)
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	bD = G
	bE = f
	N = E
	O = F
	P = j
	Q = k
X:
	bF = ap
	R = bD
	n = bE
	bG = D
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	aT = bF
aa:
	eb = m.G1
	if eb == 0 {
		goto ab
	}
	aq = aT
	Z = bG
ac:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	ar = aq
ae:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
ag:
	aa = ar
	ab = Z
e:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	aW = aa
ai:
	ep = m.G1
	if ep == 0 {
		goto aj
	}
	bM = R
	bN = n
ak:
	bO = aW
	bP = bM
	bQ = bN
	bR = ab
	bS = N
	bT = O
	bU = P
	bV = Q
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	as = bO
	at = bP
	S = bQ
	au = H
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = bV
f:
	er = m.G1
	if er != 0 {
		goto an
	}
	aA = as - S
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aB = au
aq:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	aY = aB
g:
	ex = m.G1
	if ex == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 48
	b0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = b1
	I = cc
	z = b2
	ac = b3
	aZ = b4
	aC = b5
	aD = b6
	a0 = b7
	T = b8
	J = b9
	j = ca
	k = cb
	goto n
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = y
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
	m.StepsLeft = b
	return 0
o:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = cj
	goto p
q:
	cl = m.G0
	a1 = cl - 16
	m.G0 = a1
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = cm
	A = a1
	goto r
s:
	a3 = 0
	m.StepsLeft = b - 1
	co = Fn7729(m, I, e, ad, ac, a3)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = I
		p = z
		q = ac
		r = ad
		s = aC
		t = aD
		u = T
		v = J
		w = j
		x = k
		y = a3
		goto a
	}
	U = co
	goto t
u:
	aE = ad
	goto v
w:
	if aE == 0 {
		goto au
	}
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a4
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs&31 == 5 {
		goto av
	}
	cu = m.G0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cu-16)+12)) = K
	cv = *(*int32)(unsafe.Add(a, uint32(K+8)))
	B = cv
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if cw != 0 {
		goto ax
	}
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz&2147418113 == 1717960705 {
		goto az
	}
	a5 = B + 28
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(a5) < uint32(cA+cB<<2) {
		B = a5
		goto aw
	}
b:
	a9 = K + 68
aA:
	ba = 2
	aH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if aH == 0 {
		l = ba
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cK&126976 != 8192 {
		l = ba
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	l = cL
h:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cM&32 != 0 {
		goto aB
	}
	bb = l + 36
	cP = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bc = bb
	bd = bb + cP<<2
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = cQ
	aI = cR
	be = l
aD:
	C = ae
	f = aI
	aJ = ae
	c = be
	af = base.B2i32(aI != ae)
	goto x
au:
	aY = 2
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ae = U + ct
	aI = U
	be = a4
	goto aD
i:
	a9 = L - 8
	goto aA
c:
	cG = *(*int32)(unsafe.Add(a, uint32(K - -64)))
	if cG == L {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	a8 = 5
	if cH&a8 != a8 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L+4)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if cJ&1 == 0 {
		goto i
	}
	goto b
az:
	cF = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	if a7 == 0 {
		goto b
	}
	L = a7
	goto c
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC&2 != 0 {
		L = aF
		goto c
	}
	a6 = aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	aG = cD & -4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cE&2 == 0 {
		a6 = aG
		goto aF
	}
	L = aG
	goto c
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cx != 0 {
		goto aE
	}
	goto ay
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(l+44)))
	cO = *(*int32)(unsafe.Add(a, uint32(l+48)))
	bc = cN
	bd = cO
	goto aC
y:
	if af != 0 {
		Y = aJ
		D = af
		E = T
		F = J
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 127
	bg = int32(uint32(cT)>>22) & bf
	ag = bg
	ah = base.B2i32(bg != bf)
	goto z
A:
	bh = cU
	goto B
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto aG
	}
	bj = ag
aH:
	ai = bj
	goto D
aG:
	m.StepsLeft = b - 1
	cW = Fn3462(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cX = m.G1
	if cX == bi {
		o = C
		p = z
		q = f
		r = ag
		s = c
		t = ah
		u = T
		v = J
		w = j
		x = k
		y = bi
		goto a
	}
	bj = cW
	goto aH
E:
	bk = 0
	if ai < bk {
		aK = bk
		goto j
	}
	bl = ai & 16777215
	cZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if cZ <= bl {
		aK = 0
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[60])))
	aK = c0
j:
	bm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aj = base.B2i32(bm <= f)
	V = aK
	W = bm
	goto F
G:
	if aj != 0 {
		br = aj
		bs = J
		goto L
	}
	bn = e + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c2&32 != 0 {
		goto aI
	}
	aL = bn
aJ:
	ak = aL + W
	X = f + aL
	goto H
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	aL = c3
	goto aJ
I:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	al = X
	aN = ak
	aO = V
aL:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aM
	}
	bo = 0
aN:
	if base.B2i32(dd == 0)|base.B2i32(bo == 0) != 0 {
		goto aO
	}
	bp = al
aP:
	dn = m.G1
	if dn == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dx = m.G1
	if dx == 1 {
		o = C
		p = z
		q = f
		r = ak
		s = c
		t = V
		u = W
		v = X
		w = j
		x = k
		y = 2
		goto a
	}
	aQ = bq
	goto J
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	db = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	al = da
	aN = db
	aO = dc
	goto aL
aR:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = al
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bq = 0
	goto k
aM:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bo = dk
	goto aN
aO:
	m.StepsLeft = b - 1
	dl = Fn6993(m, al, aN, aO)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aR
	}
	bp = dl
	goto aP
aQ:
	bq = bp
	goto k
K:
	Y = f + aQ
	D = V
	E = W
	F = X
	goto d
M:
	bt = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	am = base.B2i32(c == 2)
	goto P
Q:
	if am != 0 {
		as = C
		at = am
		S = f
		au = Y
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bu = base.B2i32(an == 1)
	if an == 1 {
		as = C
		at = an
		S = f
		au = bu
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	G = an
	aR = bu
	goto R
S:
	bv = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	ao = G
	bx = bv
aT:
	dK = m.G1
	if dK == 2 {
		goto aU
	}
	by = bv
aV:
	dR = m.G1
	if dR == 0 {
		goto aW
	}
	aS = bx
aX:
	dT = m.G1
	bz = 0
	if base.B2i32(dT == bz)|base.B2i32(by == bz) != 0 {
		goto aY
	}
	bA = ao
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		o = C
		p = G
		q = f
		r = aR
		s = c
		t = D
		u = E
		v = F
		w = j
		x = k
		y = 3
		goto a
	}
	H = bC
	goto T
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bw)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ao = dI
	bx = dJ
	goto aT
a1:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aS
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bC = 0
	goto l
aU:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aV
aW:
	dS = *(*int32)(unsafe.Add(a, _consts[24]))
	aS = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn2958(m, aS, ao)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto a1
	}
	bA = dU
	goto aZ
a0:
	bC = bA
	goto l
U:
	ap = C
	goto V
W:
	if ap != 0 {
		bO = ap
		bP = G
		bQ = f
		bR = D
		bS = E
		bT = F
		bU = j
		bV = k
		goto al
	}
	bD = G - 1
	bE = 40
	N = c + 44
	O = c + 36
	P = c + 28
	Q = c + 48
	goto X
Z:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aT = ea & 32
	goto aa
ab:
	if aT == 0 {
		goto a2
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = *(*int32)(unsafe.Add(a, uint32(n+ed-36)))
	bI = 0
	bJ = base.B2i32(bI <= bH)
	if bJ == bI {
		goto a3
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = bH
	bK = ee
a4:
	eg = *(*int32)(unsafe.Add(a, uint32(bK+n-36)))
	aq = aV
	Z = eg - aV
	goto ac
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	aV = aU
	bK = O + ef<<2
	goto a4
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(n+c)))
	ec = base.B2i32(0 <= aU)
	if 0 <= aU {
		goto a5
	}
	aa = 2
	ab = ec
	goto e
a3:
	aa = 2
	ab = bJ
	goto e
ad:
	m.StepsLeft = b - 1
	ei = Fn7512(m, e, aq, Z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		o = aq
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 4
		goto a
	}
	ar = ei
	goto ae
af:
	m.StepsLeft = b - 1
	Fn7498(m, ar, e)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = ar
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 5
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	en = Fn2972(m, H, aa)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		o = aa
		p = R
		q = n
		r = H
		s = c
		t = ab
		u = N
		v = O
		w = P
		x = Q
		y = 6
		goto a
	}
	aW = en
	goto ai
aj:
	bL = n + 4
	aX = R - 1
	if aX != 0 {
		bF = aW
		R = aX
		n = bL
		bG = ab
		goto Y
	}
	bM = aX
	bN = bL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	aY = H
	goto g
an:
	aA = as
	goto ao
ap:
	m.StepsLeft = b - 1
	et = Fn7512(m, e, S, aA)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		o = aA
		p = at
		q = S
		r = au
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 7
		goto a
	}
	aB = et
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7498(m, aB, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		o = aA
		p = at
		q = S
		r = aB
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 8
		goto a
	}
	goto as
at:
	m.G0 = A + 16
	m.StepsLeft = b
	return aY
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bL, bM, bN, bO, bP, y, bQ, bR, bS, bT, bU, f, d, z, A int32
	var B, bV, bW, bX, bY, bZ, b0, b1, n, b2, b3, b4, aW, aX, b5, aY int32
	var aZ, b6, b7, e, b8, O, b9, aj, ca, cb, cc, a0, C, P, cd, a1 int32
	var ak, ce, a2, a3, al, a4, Q, cf, am, cg, ch, a5, R, an, ci, cj int32
	var S, ck, cl, cm, cn, co, cp, o, cq, cr, cs, ct, cu, cv, a6, h int32
	var a7, p, ao, ap, cw, cx, cy, cz, cA, cB, cC, D, cD, cE, a8, a9 int32
	var cF, q, cG, i, cH, cI, cJ, cK, ba, cL, cM, aq, cN, bb, cO, ar int32
	var cP, cQ, bc, r, cR, cS, bd, cT, cU, be, bf, as, cV, cW, at, T int32
	var j, cX, bg, bh, cY, cZ, c, c0, E, c1, c2, bi, c3, c4, s, t int32
	var c5, au, c6, c7, c8, c9, da, db, dc, bj, dd, de, g, df, dg, bk int32
	var dh, di, dj, bl, dk, bm, dl, dm, dn, do, bn, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, U, dy, dz, dA, dB, dC, V, dD, dE, dF, dG, av int32
	var bo, bp, bq, dH, dI, dJ, dK, dL, dM, dN, br, dO, dP, aw, F, dQ int32
	var k, dR, dS, dT, dU, dV, dW, bs, dX, dY, ax, dZ, bt, d0, ay, d1 int32
	var W, az, aA, aB, d2, bu, bv, d3, d4, d5, d6, d7, d8, d9, ea, X int32
	var eb, ec, ed, ee, ef, Y, Z, aa, ab, ac, eg, eh, ei, ej, ek, el int32
	var u, em, en, eo, bw, ep, aC, eq, aD, aE, aF, er, bx, ad, es, et int32
	var eu, ev, ew, ae, ex, ey, ez, eA, aG, by, bz, bA, eB, eC, eD, eE int32
	var eF, eG, eH, bB, eI, eJ, aH, G, eK, l, eL, eM, eN, eO, eP, eQ int32
	var bC, eR, eS, aI, eT, bD, eU, aJ, eV, af, aK, aL, aM, eW, bE, bF int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, ag, e5, e6, e7, e8, e9, aN, aO int32
	var ah, aP, fa, fb, fc, fd, fe, ff, v, fg, fh, fi, fj, fk, fl, ai int32
	var aQ, aR, aS, aT, aU, fm, fn, fo, fp, fq, fr, fs, ft, bG, fu, fv int32
	var bH, fw, fx, fy, fz, fA, fB, fC, w, fD, fE, fF, bI, fG, bJ, aV int32
	var fH, H, I, J, K, L, fI, fJ, fK, fL, fM, fN, N, fO, fP, fQ int32
	var bK, fR, fS int64
	x = 0
	bL = m.G1
	if bL == 2 {
		goto u
	}
	f = l0
	d = l1
	z = l2
	A = l3
	B = l4
v:
	bV = m.G1
	if bV == 2 {
		goto w
	}
	n = x
x:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = base.B2i32(b4&31 != 5)
z:
	if aW != 0 {
		goto A
	}
	aX = 1
B:
	if aX != 0 {
		goto C
	}
	aN = f
	aO = d
	ah = z
	aP = A
D:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
	bJ = ah
F:
	aV = bJ
j:
	fH = m.G1
	if fH == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f = bQ
	d = bR
	z = bS
	A = bT
	B = bU
	goto v
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = L
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = B
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	m.StepsLeft = b
	return 0
w:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto x
y:
	aW = 0
	goto z
A:
	aX = b2
	goto B
C:
	b5 = m.G1
	aY = 0
	if base.B2i32(b5 == aY)|base.B2i32(n == aY) != 0 {
		goto H
	}
	e = z
I:
	b8 = m.G1
	if b8 == 0 {
		goto J
	}
	O = A
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	aj = O
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	Q = aj
O:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	a5 = d
Q:
	R = a5
	an = Q
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
	S = f
T:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto U
	}
	aC = S
V:
	eq = m.G1
	if eq == 0 {
		goto W
	}
	aD = aC
	aE = R
	aF = an
X:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(n == 3) != 0 {
		goto Y
	}
Z:
	e9 = m.G1
	if e9 == 0 {
		goto aa
	}
	aN = aD
	aO = aE
	ah = e
	aP = aF
	goto D
H:
	aZ = 1
	m.StepsLeft = b - 1
	b6 = Fn7548(m, d, f, z, aZ)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aZ {
		H = f
		I = d
		J = z
		K = A
		L = 0
		goto a
	}
	e = b6
	goto I
J:
	if A == 0 {
		aV = e
		goto j
	}
	O = base.B2i32(e < 0)
	goto K
L:
	if O != 0 {
		aD = f
		aE = d
		aF = O
		goto X
	}
	aj = base.B2i32(d == 0)
	goto M
N:
	if aj != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cb&8 != 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	a4 = cc
ab:
	Q = a4
	goto O
d:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	C = d + 4
b:
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if P == 0 {
		goto ac
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if cd&8220 != 0 {
		goto ad
	}
	a2 = P
ae:
	a3 = a2
af:
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	if a3 == al {
		R = d
		an = al
		goto R
	}
	a4 = al
	goto ab
k:
	switch d {
	case 0:
		C = 18728596
		goto b
	default:
	case 2:
		goto ag
	case 6:
		goto ah
	}
	if d&1 != 0 {
		goto ai
	}
	a0 = 18730076
aj:
	C = a0
	goto b
ah:
	C = 18728592
	goto b
ag:
	C = 18728588
	goto b
ai:
	a0 = 18728524
	goto aj
ac:
	a3 = 0
	goto af
ad:
	a1 = P
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if ce&8220 != 0 {
		a1 = ak
		goto ak
	}
	a2 = ak
	goto ae
P:
	am = 1
	m.StepsLeft = b - 1
	cg = Fn7422(m, Q, d, am)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == am {
		H = f
		I = d
		J = e
		K = Q
		L = am
		goto a
	}
	a5 = cg
	goto Q
S:
	cj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	S = cj
	goto T
U:
	cl = m.G1
	if cl == 2 {
		goto al
	}
	a6 = x
	h = R
	a7 = x
	p = e
	ao = S
	ap = x
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	D = x
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	T = a6
	j = a7
aq:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(D == bg) != 0 {
		goto ar
	}
	c = T
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	E = ap
au:
	c1 = m.G1
	if c1 == 0 {
		goto av
	}
aw:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(D == 1) != 0 {
		goto ax
	}
e:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	s = h
	t = p
az:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(D == 2) != 0 {
		goto aA
	}
aB:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(D == 3) != 0 {
		goto aC
	}
aD:
	ef = m.G1
	if ef == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ep = m.G1
	if ep == 1 {
		H = S
		I = R
		J = e
		K = an
		L = 2
		goto a
	}
	aC = bw
	goto V
al:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = cv
	h = cq
	a7 = cs
	p = cu
	ao = cr
	ap = ct
	goto am
c:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ac
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ab
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bw = 0
	goto l
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	D = cC
	goto ao
ap:
	cE = m.G0
	a8 = 16
	a9 = cE - a8
	m.G0 = a9
	cF = m.G0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cF-a8)+12)) = q
	cG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	i = cG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if cH != 0 {
		goto aG
	}
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK&2147418113 == 1717960705 {
		goto aI
	}
	ba = i + 28
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	cM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(ba) < uint32(cL+cM<<2) {
		i = ba
		goto aF
	}
f:
	be = q + 68
aJ:
	bf = 2
	as = *(*int32)(unsafe.Add(a, uint32(be)))
	if as == 0 {
		at = bf
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if cV&126976 != 8192 {
		at = bf
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as+12)))
	at = cW
m:
	T = at
	j = a9
	goto aq
n:
	be = r - 8
	goto aJ
g:
	cR = *(*int32)(unsafe.Add(a, uint32(q - -64)))
	if cR == r {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = 5
	if cS&bd != bd {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1)))
	if cU&1 == 0 {
		goto n
	}
	goto f
aI:
	cQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if bc == 0 {
		goto f
	}
	r = bc
	goto g
aK:
	aq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cN&2 != 0 {
		r = aq
		goto g
	}
	bb = aq
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	ar = cO & -4
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cP&2 == 0 {
		bb = ar
		goto aL
	}
	r = ar
	goto g
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cI != 0 {
		goto aK
	}
	goto aH
ar:
	bh = 1
	m.StepsLeft = b - 1
	cY = Fn6839(m, T, bh)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bh {
		Y = T
		Z = h
		aa = p
		ab = ap
		ac = 0
		goto c
	}
	c = cY
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	E = base.B2i32(h == 0)
	goto au
av:
	if E != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4361(m, c, h)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c3 = m.G1
	if c3 == bi {
		Y = c
		Z = h
		aa = p
		ab = E
		ac = bi
		goto c
	}
	goto e
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p + ao
	s = j + 12
	t = j + 8
	goto az
aA:
	au = 1
	c6 = m.G1
	if c6 == 2 {
		goto aM
	}
	bj = 0
aN:
	dd = m.G1
	if dd == 0 {
		goto aO
	}
aP:
	do = m.G1
	bn = 0
	if base.B2i32(do == bn)|base.B2i32(bj == bn) != 0 {
		goto aQ
	}
aR:
	dq = m.G1
	if dq == 0 {
		goto aS
	}
o:
	dw = m.G1
	if dw == 1 {
		Y = c
		Z = s
		aa = t
		ab = E
		ac = 2
		goto c
	}
	goto aB
aT:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	goto o
aM:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bj = dc
	goto aN
aO:
	de = m.G0
	g = de - 16
	m.G0 = g
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if df&32 != 0 {
		goto aU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if 2 <= dj {
		goto aV
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(g))) = bK
	m.StepsLeft = b - 1
	dk = Fn7023(m, g, au)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		goto p
	}
	bm = 4
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	base.MemoryCopy(m, dl, s, bm)
	dm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, dm, t, bm)
	fR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = fS
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dn | 8192
q:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = au
	m.G0 = g + 16
	goto o
p:
	goto aP
aU:
	m.StepsLeft = b - 1
	dg = Fn7023(m, c+36, au)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto p
	}
	bk = 4
	dh = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, dh, s, bk)
	di = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, di, t, bk)
	goto q
aV:
	bl = 4
	base.MemoryCopy(m, c+36, s, bl)
	base.MemoryCopy(m, c+40, t, bl)
	goto q
aQ:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aT
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	U = 0
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	av = c
	bo = U
	bp = U
	bq = U
aX:
	dH = m.G1
	if dH == 2 {
		goto aY
	}
	br = U
aZ:
	dO = m.G1
	if dO == 0 {
		goto a0
	}
	az = bo
	aA = bp
	aB = bq
a1:
	d2 = m.G1
	bu = 0
	if base.B2i32(d2 == bu)|base.B2i32(br == bu) != 0 {
		goto a2
	}
a3:
	d4 = m.G1
	if d4 == 0 {
		goto a4
	}
r:
	ee = m.G1
	if ee == 1 {
		Y = c
		Z = s
		aa = t
		ab = E
		ac = 3
		goto c
	}
	goto aD
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	av = dD
	bo = dE
	bp = dG
	bq = dF
	goto aX
a5:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aA
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	goto r
aY:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	br = dN
	goto aZ
a0:
	dP = m.G0
	aw = dP - 16
	m.G0 = aw
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = F
	dQ = *(*int32)(unsafe.Add(a, uint32(F+8)))
	k = dQ
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if dR != 0 {
		goto a7
	}
a8:
	dT = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU&2147418113 == 1717960705 {
		goto a9
	}
	bs = k + 28
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	dY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if uint32(bs) < uint32(dX+dY<<2) {
		k = bs
		goto a6
	}
	W = 0
h:
	az = W
	aA = F
	aB = aw
	goto a1
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dZ&2 != 0 {
		W = ax
		goto h
	}
	bt = ax
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bt-4)))
	ay = d0 & -4
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if d1&2 == 0 {
		bt = ay
		goto bb
	}
	W = ay
	goto h
a7:
	dS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if dS != 0 {
		goto ba
	}
	goto a8
a9:
	dV = *(*int32)(unsafe.Add(a, uint32(k+8)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	W = dW
	goto h
a2:
	bv = 1
	m.StepsLeft = b - 1
	Fn8544(m, aA, az, bv, av)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bv {
		goto a5
	}
	goto a3
a4:
	m.G0 = aB + 16
	goto r
aE:
	m.G0 = j + 16
	bw = c
	goto l
W:
	if B == 0 {
		aV = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	m.StepsLeft = b
	return e
Y:
	bx = 2
	ad = 0
	es = m.G1
	if es == bx {
		goto bc
	}
	aG = bx
	by = ad
	bz = ad
	bA = ad
bd:
	eB = m.G1
	if eB == 2 {
		goto be
	}
	bB = ad
bf:
	eI = m.G1
	if eI == 0 {
		goto bg
	}
	aK = by
	aL = bz
	aM = bA
bh:
	eW = m.G1
	bE = 0
	if base.B2i32(eW == bE)|base.B2i32(bB == bE) != 0 {
		goto bi
	}
bj:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
s:
	e8 = m.G1
	if e8 == 1 {
		H = aD
		I = aE
		J = e
		K = aF
		L = 3
		goto a
	}
	goto Z
bc:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 16
	ew = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(ae)))
	ey = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aG = ex
	by = ey
	bz = eA
	bA = ez
	goto bd
bl:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto s
be:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bB = eH
	goto bf
bg:
	eJ = m.G0
	aH = eJ - 16
	m.G0 = aH
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = G
	eK = *(*int32)(unsafe.Add(a, uint32(G+8)))
	l = eK
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if eL != 0 {
		goto bn
	}
bo:
	eN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO&2147418113 == 1717960705 {
		goto bp
	}
	bC = l + 28
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	eS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if uint32(bC) < uint32(eR+eS<<2) {
		l = bC
		goto bm
	}
	af = 0
i:
	aK = af
	aL = G
	aM = aH
	goto bh
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(l+16)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eT&2 != 0 {
		af = aI
		goto i
	}
	bD = aI
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bD-4)))
	aJ = eU & -4
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eV&2 == 0 {
		bD = aJ
		goto br
	}
	af = aJ
	goto i
bn:
	eM = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if eM != 0 {
		goto bq
	}
	goto bo
bp:
	eP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	af = eQ
	goto i
bi:
	bF = 1
	m.StepsLeft = b - 1
	Fn8544(m, aL, aK, bF, aG)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bF {
		goto bl
	}
	goto bj
bk:
	m.G0 = aM + 16
	goto s
aa:
	m.StepsLeft = b
	return e
E:
	fb = m.G1
	if fb == 2 {
		goto bs
	}
	ai = aN
	aQ = B
	aR = aP
	aS = 0
	aT = aO
	aU = ah
bt:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto bu
	}
	bG = 0
bv:
	if base.B2i32(fm == 0)|base.B2i32(bG == 0) != 0 {
		goto bw
	}
	bH = ai
bx:
	fw = m.G1
	if fw == 0 {
		bI = bH
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fG = m.G1
	if fG == 1 {
		H = aN
		I = aO
		J = ah
		K = aP
		L = 4
		goto a
	}
	bJ = bI
	goto F
bs:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	fh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ai = fg
	aQ = fl
	aR = fk
	aS = fj
	aT = fh
	aU = fi
	goto bt
by:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aQ
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 24
	bI = 0
	goto t
bu:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	bG = ft
	goto bv
bw:
	m.StepsLeft = b - 1
	fu = Fn6847(m, ai, aT, aU, aS, aR, aQ)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto by
	}
	bH = fu
	goto bx
G:
	m.StepsLeft = b
	return aV
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, co, cp, cq, cr, cs, e, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, f, c, y, t, aJ, S, u, aK, be, I, bf, q, cF int32
	var cG, cH, cI, cJ, cK, cL, g, cM, cN, bg, cO, T, z, cP, bh, U int32
	var V, cQ, bi, bj, W, aL, cR, bk, aM, cS, bl, cT, cU, X, cV, bm int32
	var bn, bo, cW, cX, aN, cY, cZ, c0, bp, Y, Z, aa, c1, c2, bq, c3 int32
	var aO, c4, c5, br, bs, v, aP, A, c6, c7, bt, J, K, c8, B, c9 int32
	var da, db, ab, dc, ac, dd, bu, aQ, L, bv, aR, C, de, d, r, df int32
	var dg, dh, w, di, ad, dj, ae, dk, bw, bx, dl, by, dm, dn, do, dp int32
	var dq, bz, dr, ds, af, bA, dt, du, dv, dw, dx, dy, dz, bB, dA, dB int32
	var ag, dC, bC, aS, dD, dE, E, dF, bD, dG, bE, dH, dI, dJ, dK, dL int32
	var dM, bF, dN, dO, dP, bG, dQ, bH, bI, s, dR, ah, dS, x, dT, aT int32
	var dU, dV, dW, dX, dY, ai, dZ, d0, d1, d2, aU, aj, bJ, bK, d3, d4 int32
	var d5, d6, d7, d8, d9, bL, ea, eb, aV, aW, ak, ec, bM, ed, ee, bN int32
	var ef, eg, bO, eh, ei, ej, ek, el, em, al, en, eo, ep, bP, eq, am int32
	var er, es, bQ, N, et, aX, eu, ev, ew, ex, ey, an, ez, eA, eB, eC int32
	var aY, ao, bR, bS, eD, eE, eF, eG, eH, eI, eJ, bT, eK, eL, aZ, a0 int32
	var ap, eM, bU, eN, eO, bV, eP, eQ, bW, eR, eS, eT, eU, eV, eW, aq int32
	var eX, eY, eZ, bX, e0, ar, e1, bY, bZ, O, b0, e2, b1, b2, as, at int32
	var e3, a1, e4, e5, e6, e7, e8, au, e9, fa, fb, fc, a2, av, b3, b4 int32
	var fd, fe, ff, fg, fh, fi, fj, b5, fk, fl, a3, a4, aw, fm, b6, fn int32
	var fo, b7, fp, fq, b8, fr, fs, ft, fu, fv, fw, ax, fx, fy, fz, b9 int32
	var fA, ay, fB, ca, cb, F, G, H, fC, cc, cd, ce, az, P, Q, fD int32
	var aA, fE, fF, fG, aB, fH, cf, aC, aD, R, aE, aF, fI, cg, aG, a5 int32
	var a6, a7, a8, fJ, ch, a9, ba, bb, bc, fK, fL, fM, aH, aI, fN, fO int32
	var fP, ci, cj, ck, cl, cm, cn, fQ, fR, fS, bd, fT, fU, fV, i, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, h, f2, f3, f4 int32
	D = 0
	co = m.G1
	if co == 2 {
		goto k
	}
	f = l0
	c = l1
	y = l2
	t = l3
	aJ = l4
	S = l5
	u = l6
	aK = D
	be = D
	I = D
	bf = D
	q = D
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	g = D
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	T = be
	z = bf
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	U = aK
	V = T
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	W = U
	aL = V
t:
	cR = m.G1
	if W != 0 {
		goto u
	}
	bk = 1
v:
	aM = 0
	cS = m.G1
	if base.B2i32(cS == aM)|base.B2i32(g == aM) != 0 {
		goto w
	}
	bl = aM
x:
	if bl != 0 {
		goto y
	}
	X = aL
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	Y = W
	Z = X
	aa = I
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aO = Y
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = Z
F:
	v = aO
	aP = bs
	A = aa
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	J = f
	K = aP
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	B = K
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	ab = v
M:
	dc = m.G1
	if dc != 0 {
		goto N
	}
	ac = base.B2i32(ab == 0)
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	bu = ac
Q:
	aQ = bu
	L = ab
	bv = B
	aR = A
	C = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto S
	}
	d = aQ
	r = bv
T:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	w = L
V:
	di = m.G1
	if di != 0 {
		goto W
	}
	ad = base.B2i32(uint32(w) < 256)
X:
	dj = m.G1
	if dj == 0 {
		goto Y
	}
	ae = ad
Z:
	dk = m.G1
	if dk|ae == 0 {
		goto aa
	}
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	bH = ae
ac:
	bI = w
	s = bH
ad:
	dR = m.G1
	if dR != 0 {
		goto ae
	}
	ah = base.B2i32(S == 0)
af:
	dS = m.G1
	if dS == 0 {
		goto ag
	}
	x = ah
ah:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	am = C
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	N = am
al:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	ar = s
an:
	e1 = m.G1
	if e1 == 0 {
		goto ao
	}
	bZ = x
	O = ar
	b0 = N
ap:
	e2 = m.G1
	if e2 == 0 {
		goto aq
	}
	as = bZ
	at = b0
ar:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	ay = O
at:
	fB = m.G1
	if fB == 0 {
		goto au
	}
	cb = ay
av:
	F = as
	G = cb
	H = at
b:
	fC = m.G1
	if fC == 0 {
		goto aw
	}
	ce = F
ax:
	az = ce
	P = G
	Q = H
d:
	fD = m.G1
	if fD != 0 {
		goto ay
	}
	aA = d
az:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
	aB = az
aB:
	fH = m.G1
	if aB != 0 {
		goto aC
	}
	cf = 1
aD:
	if cf == 0 {
		aQ = d
		L = aB
		bv = aA
		aR = P
		C = Q
		goto R
	}
	aC = d
	aD = aB
	R = aA
	aE = P
	aF = Q
c:
	fI = m.G1
	if fI != 0 {
		goto aE
	}
	cg = y - R
aF:
	aG = cg
	a5 = aD
	a6 = R
	a7 = aE
	a8 = aF
e:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	ch = aG
	a9 = a5
	ba = a6
	bb = a7
	bc = a8
aH:
	fK = m.G1
	if fK == 0 {
		goto aI
	}
	aH = ch
	aI = c
aJ:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
aL:
	fP = m.G1
	if fP == 0 {
		goto aM
	}
	ci = aH
	cj = aI
	ck = a9
	cl = ba
	cm = bb
	cn = bc
aN:
	fQ = m.G1
	if fQ == 0 {
		goto aO
	}
	bd = ci
aP:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 10) != 0 {
		goto aQ
	}
aR:
	fV = m.G1
	if fV == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ct
	c = cE
	y = cu
	t = cv
	aJ = cw
	S = cx
	u = cy
	aK = cz
	be = cA
	I = cB
	bf = cC
	q = cD
	goto l
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 48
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
	g = cL
	goto n
o:
	cN = m.G0
	bg = cN - 32
	m.G0 = bg
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(t+71))))
	T = cO & 1
	z = bg
	goto p
q:
	if T != 0 {
		ch = f
		a9 = aK
		ba = T
		bb = I
		bc = q
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	U = bh & 3145728
	V = bh
	goto r
s:
	if U != 0 {
		v = U
		aP = V
		A = I
		goto G
	}
	bi = 127
	bj = int32(uint32(V)>>22) & bi
	W = base.B2i32(bj != bi)
	aL = bj
	goto t
u:
	bk = cR
	goto v
w:
	bl = bk
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		i = f
		j = c
		k = W
		l = aL
		n = I
		o = q
		p = 0
		goto a
	}
	X = cT
	goto z
A:
	bm = f + 16
	bn = 0
	if X < bn {
		aN = bn
		goto f
	}
	bo = X & 16777215
	cW = *(*int32)(unsafe.Add(a, _consts[59]))
	if cW <= bo {
		aN = 0
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[60])))
	aN = cX
f:
	cY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cZ&32 != 0 {
		goto aT
	}
	bp = bm
aU:
	Y = bp
	Z = aN
	aa = cY
	goto B
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = c0
	goto aU
C:
	m.StepsLeft = b - 1
	c2 = Fn7430(m, Y, aa, Z)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c3 = m.G1
	if c3 == bq {
		i = f
		j = c
		k = Y
		l = Z
		n = aa
		o = q
		p = bq
		goto a
	}
	aO = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = c5&-3145729 | aO
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	bs = br
	goto F
H:
	c7 = base.B2i32(v == 3145728)
	if v == 3145728 {
		ci = c7
		cj = c
		ck = v
		cl = aP
		cm = A
		cn = q
		goto aN
	}
	bt = 0
	J = bt
	K = base.B2i32(c == bt)
	goto I
J:
	if K != 0 {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	if uint32(y) <= uint32(c) {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	B = y
	goto K
L:
	m.StepsLeft = b - 1
	da = Fn6996(m, t, c, B, B)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = J
		j = c
		k = v
		l = B
		n = A
		o = q
		p = 2
		goto a
	}
	ab = da
	goto M
N:
	ac = J
	goto O
P:
	if ac != 0 {
		aC = ac
		aD = ab
		R = B
		aE = A
		aF = q
		goto c
	}
	bu = B
	goto Q
S:
	d = L
	r = aQ
	goto T
U:
	m.StepsLeft = b - 1
	dg = Fn3505(m, L, y, 0, t)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = d
		j = c
		k = L
		l = r
		n = aR
		o = C
		p = 3
		goto a
	}
	w = dg
	goto V
W:
	ad = aR
	goto X
Y:
	if ad != 0 {
		F = w
		G = ad
		H = C
		goto b
	}
	ae = base.B2i32(1073741823 < uint32(w))
	goto Z
aa:
	bw = 1
	bx = w << (uint(bw) % 32)
	bI = bx
	s = bx | bw
	goto ad
ab:
	by = 0
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	af = w
	bA = by
aW:
	dt = m.G1
	if dt == 2 {
		goto aX
	}
	bB = by
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	ag = bA
a0:
	dC = m.G1
	bC = 0
	if base.B2i32(dC == bC)|base.B2i32(bB == bC) != 0 {
		goto a1
	}
	E = ag
a2:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		i = d
		j = c
		k = w
		l = r
		n = ae
		o = C
		p = 4
		goto a
	}
	bH = bG
	goto ac
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	af = dr
	bA = ds
	goto aW
a4:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ag
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bG = 0
	goto g
aX:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bB = dz
	goto aY
aZ:
	dB = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = dB
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	dD = Fn3147(m, ag, aS, aS)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aS {
		goto a4
	}
	E = dD
	goto a2
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if bD&16384 != 0 {
		goto a5
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = af
	bE = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bE
	bG = E
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(E))) = bD&-16744449 | 32768
	bE = af
	goto a6
ae:
	ah = bI
	goto af
ag:
	if ah != 0 {
		bZ = ah
		O = s
		b0 = C
		goto ap
	}
	x = 256
	goto ah
ai:
	aT = 0
	dU = m.G1
	if dU == 2 {
		goto a7
	}
	aU = S
	aj = s
	bJ = aT
	bK = aT
a8:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	bL = aT
ba:
	ea = m.G1
	if ea == 0 {
		goto bb
	}
	aW = bJ
	ak = bK
bc:
	ec = m.G1
	bM = 0
	if base.B2i32(ec == bM)|base.B2i32(bL == bM) != 0 {
		goto bd
	}
	bN = aj
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = C
		p = 5
		goto a
	}
	am = bP
	goto aj
a7:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aU = dZ
	aj = d0
	bJ = d2
	bK = d1
	goto a8
bg:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aU
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aW
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bP = 0
	goto h
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bL = d9
	goto ba
bb:
	eb = m.G0
	aV = eb - 16
	m.G0 = aV
	aW = aV + 12
	ak = aV
	goto bc
bd:
	m.StepsLeft = b - 1
	ed = Fn4651(m, aU, aj, aW)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bg
	}
	bN = ed
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.G0 = ak + 16
	if bN != 0 {
		goto bh
	}
	bO = 2
bi:
	bP = bO
	goto h
bh:
	bO = eg
	goto bi
ak:
	es = base.B2i32(am == 2)
	if am == 2 {
		F = x
		G = s
		H = es
		goto b
	}
	bQ = base.B2i32(u == 0)
	if u == 0 {
		az = x
		P = s
		Q = bQ
		goto d
	}
	N = bQ
	goto al
am:
	aX = 0
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	aY = u
	ao = s
	bR = aX
	bS = aX
bk:
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	bT = aX
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	a0 = bR
	ap = bS
bo:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bp
	}
	bV = ao
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = N
		p = 6
		goto a
	}
	ar = bX
	goto an
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(an)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aY = ez
	ao = eA
	bR = eC
	bS = eB
	goto bk
bs:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	bX = 0
	goto i
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bm
bn:
	eL = m.G0
	aZ = eL - 16
	m.G0 = aZ
	a0 = aZ + 12
	ap = aZ
	goto bo
bp:
	m.StepsLeft = b - 1
	eN = Fn4651(m, aY, ao, a0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	bV = eN
	goto bq
br:
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.G0 = ap + 16
	if bV != 0 {
		goto bt
	}
	bW = 2
bu:
	bX = bW
	goto i
bt:
	bW = eQ
	goto bu
ao:
	bY = base.B2i32(ar != 2)
	if ar != 2 {
		F = x
		G = bY
		H = N
		goto b
	}
	az = x
	P = bY
	Q = N
	goto d
aq:
	b1 = 256
	b2 = base.B2i32(u == 0)
	if u == 0 {
		F = b1
		G = O
		H = b2
		goto b
	}
	as = b1
	at = b2
	goto ar
as:
	a1 = 0
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	a2 = u
	av = O
	b3 = a1
	b4 = a1
bw:
	fd = m.G1
	if fd == 2 {
		goto bx
	}
	b5 = a1
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
	a4 = b3
	aw = b4
bA:
	fm = m.G1
	b6 = 0
	if base.B2i32(fm == b6)|base.B2i32(b5 == b6) != 0 {
		goto bB
	}
	b7 = av
bC:
	fp = m.G1
	if fp == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		i = d
		j = c
		k = as
		l = r
		n = O
		o = at
		p = 7
		goto a
	}
	ay = b9
	goto at
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	fa = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a2 = e9
	av = fa
	b3 = fc
	b4 = fb
	goto bw
bE:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a4
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	b9 = 0
	goto j
bx:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b5 = fj
	goto by
bz:
	fl = m.G0
	a3 = fl - 16
	m.G0 = a3
	a4 = a3 + 12
	aw = a3
	goto bA
bB:
	m.StepsLeft = b - 1
	fn = Fn4651(m, a2, av, a4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bE
	}
	b7 = fn
	goto bC
bD:
	fq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.G0 = aw + 16
	if b7 != 0 {
		goto bF
	}
	b8 = 2
bG:
	b9 = b8
	goto j
bF:
	b8 = fq
	goto bG
au:
	ca = base.B2i32(ay != 2)
	if ay != 2 {
		aC = d
		aD = as
		R = r
		aE = ca
		aF = at
		goto c
	}
	cb = ca
	goto av
aw:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		aC = d
		aD = cd
		R = r
		aE = G
		aF = H
		goto c
	}
	ce = cd
	goto ax
ay:
	aA = r
	goto az
aA:
	m.StepsLeft = b - 1
	fF = Fn6996(m, t, c, d, y)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = d
		j = c
		k = az
		l = aA
		n = P
		o = Q
		p = 8
		goto a
	}
	aB = fF
	goto aB
aC:
	cf = fH
	goto aD
aE:
	cg = aC
	goto aF
aG:
	m.G0 = z + 32
	m.StepsLeft = b
	return aG
aI:
	fL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fL
	fM = *(*int32)(unsafe.Add(a, _consts[62]))
	aH = fM
	aI = z + 16
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3887(m, aH, 16815822, aI)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = aH
		j = aI
		k = a9
		l = ba
		n = bb
		o = bc
		p = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fR
	fS = *(*int32)(unsafe.Add(a, _consts[62]))
	bd = fS
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3887(m, bd, 16813307, z)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = bd
		j = cj
		k = ck
		l = cl
		n = cm
		o = cn
		p = 10
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cM, cN, cO, cP, cQ, v, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c, d, e, bG, w, ao, C, f, bH, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, a3, bI, c9, a4, bJ, da, db, av, ap, dc, dd, aq, aw int32
	var bK, bL, a5, ax, de, bM, df, dg, a6, dh, bN, a7, di, dj, R, dk int32
	var dl, bO, a8, dm, bP, ay, dn, a9, bQ, do, bR, S, bS, dp, dq, ba int32
	var dr, T, D, bT, ds, G, bU, bV, bW, ar, x, az, y, dt, bX, du int32
	var bY, dv, dw, dx, dy, dz, bb, dA, dB, dC, bc, aA, bZ, dD, aB, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, b0, b1, dM, dN, aC, dO, b2, dP, b3 int32
	var bd, dQ, dR, dS, dT, dU, dV, be, dW, dX, dY, b4, b5, dZ, U, d0 int32
	var d1, bf, b6, bg, b7, b8, bh, aD, d2, d3, d4, g, d5, aE, d6, b9 int32
	var aF, aG, aH, ca, V, cb, d7, bi, d8, d9, cc, aI, W, ea, bj, bk int32
	var eb, ec, aJ, ed, cd, bl, ce, cf, cg, H, I, J, K, L, ee, ef int32
	var ch, eg, bm, aK, eh, ei, ej, k, z, X, Y, N, h, O, ek, aL int32
	var el, em, en, eo, ep, aM, eq, er, es, et, i, ci, bn, as, eu, ev int32
	var ew, ex, ey, ez, eA, aN, eB, aO, eC, eD, cj, aP, aQ, eE, ck, eF int32
	var eG, A, eH, aR, eI, eJ, cl, aS, aT, eK, eL, cm, eM, cn, eN, eO int32
	var co, cp, cq, cr, cs, eP, ct, cu, cv, cw, eQ, eR, bo, eS, eT, eU int32
	var bp, bq, br, bs, bt, eV, eW, eX, eY, eZ, e0, aU, e1, e2, e3, cx int32
	var e4, Z, e5, aV, e6, cy, at, E, cz, cA, e7, cB, e8, e9, cC, aW int32
	var bu, cD, cE, fa, aX, fb, aY, au, fc, fd, fe, ff, cF, aZ, cG, cH int32
	var cI, cJ, bv, bw, bx, by, fg, a0, fh, bz, fi, fj, cK, aa, ab, ac int32
	var P, ad, ae, af, ag, fk, Q, ah, ai, aj, ak, al, am, an, fl, cL int32
	var fm, fn, a1, bA, bB, a2, bC, bD, bE, bF, fo, fp, fq, l, n, o int32
	var p, q, r, s, t, u, fr, fs, ft, fu, fv, fw, B, fx, fy, fz int32
	_ = fd
	F = 0
	cM = m.G1
	if cM == 2 {
		goto n
	}
	c = l0
	d = l1
	e = l2
	bG = F
	w = F
	ao = F
	C = F
	f = F
	bH = F
o:
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	j = F
q:
	c7 = m.G1
	if c7 == 0 {
		goto r
	}
	av = bG
	ap = bH
s:
	dc = m.G1
	if dc == 0 {
		goto t
	}
	a5 = av
	ax = ao
u:
	de = m.G1
	bM = 0
	if base.B2i32(de == bM)|base.B2i32(j == bM) != 0 {
		goto v
	}
	a6 = a5
w:
	dh = m.G1
	if dh == 0 {
		aa = c
		ab = d
		ac = e
		P = a6
		ad = w
		ae = ax
		af = C
		ag = f
		goto b
	}
	bN = a6
	a7 = ax
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	ar = bN
	x = w
	az = a7
	y = C
z:
	dt = m.G1
	if ar != 0 {
		goto A
	}
	bX = 1
B:
	if bX == 0 {
		k = c
		z = e
		X = ar
		Y = x
		N = az
		h = y
		O = f
		goto c
	}
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	U = ar
D:
	d0 = m.G1
	if d0 == 0 {
		goto E
	}
	bh = U
	aD = az
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	g = bh
H:
	d5 = m.G1
	if d5 != 0 {
		goto I
	}
	aE = base.B2i32(c == 0)
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	b9 = x
	aF = aD
	aG = f
L:
	aH = c
	ca = aE
	V = b9
	cb = y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	aI = ca
	W = cb
O:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	bk = aI
Q:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
S:
	aJ = bk
h:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	ce = aH
	cf = V
U:
	cg = ce
	H = aJ
	I = cf
	J = aF
	K = W
	L = aG
V:
	ee = m.G1
	if ee == 0 {
		goto W
	}
	aK = cg
X:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 4) != 0 {
		goto Y
	}
Z:
	ej = m.G1
	if ej == 0 {
		aa = aK
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	k = aK
	z = H
	X = g
	Y = I
	N = J
	h = K
	O = L
c:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
	Z = Y
ab:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	aV = X
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	cy = aV
af:
	at = d
	E = cy
	cz = N
	cA = O
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = m.G1
	if e7 == 0 {
		goto ah
	}
	aY = cz
	au = cA
ai:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
ak:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	cH = at
	cI = E
	cJ = aY
am:
	bv = cH
	bw = cI
	bx = cJ
	by = au
an:
	fg = m.G1
	if fg != 0 {
		goto ao
	}
	a0 = ap + 12
ap:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(j == 7) != 0 {
		goto aq
	}
	cK = bw
ar:
	aa = a0
	ab = bv
	ac = z
	P = cK
	ad = Z
	ae = bx
	af = h
	ag = by
b:
	fk = m.G1
	if fk == 0 {
		goto as
	}
	Q = aa
	ah = ab
	ai = ac
	aj = P
	ak = ad
	al = ae
	am = af
	an = ag
d:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 8) != 0 {
		goto at
	}
au:
	fn = m.G1
	if fn == 0 {
		goto av
	}
	a1 = Q
	bA = ah
	bB = ai
	a2 = aj
	bC = ak
	bD = al
	bE = am
	bF = an
i:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 9) != 0 {
		goto aw
	}
ax:
	fq = m.G1
	if fq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 36
	cQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cR
	d = cZ
	e = cS
	bG = cT
	w = cW
	ao = cU
	C = cV
	f = cX
	bH = cY
	goto o
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = u
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ap
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 36
	m.StepsLeft = b
	return 0
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	j = c6
	goto q
r:
	c8 = m.G0
	a3 = 16
	bI = c8 - a3
	m.G0 = bI
	c9 = m.G0
	a4 = c9 - a3
	m.G0 = a4
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bJ
	da = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	m.StepsLeft = b - 1
	db = Fn8478(m, da)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + a3
	av = base.B2i32(db == 0)
	ap = bI
	goto s
t:
	if av != 0 {
		bN = av
		a7 = ao
		goto x
	}
	dd = base.B2i32(1 < c)
	if 1 < c {
		Q = c
		ah = d
		ai = e
		aj = dd
		ak = w
		al = ao
		am = C
		an = f
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		Q = c
		ah = d
		ai = e
		aj = aq
		ak = w
		al = ao
		am = C
		an = f
		goto d
	}
	aw = aq & 3
	if aw != 0 {
		Q = c
		ah = d
		ai = e
		aj = aq
		ak = w
		al = aw
		am = C
		an = f
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = base.B2i32(bK&31 != 8)
	if bK&31 != 8 {
		Q = c
		ah = d
		ai = e
		aj = bL
		ak = w
		al = aw
		am = C
		an = f
		goto d
	}
	a5 = bL
	ax = aw
	goto u
v:
	m.StepsLeft = b - 1
	df = Fn5976(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = c
		n = d
		o = e
		p = a5
		q = w
		r = ax
		s = C
		t = f
		u = 0
		goto a
	}
	a6 = df
	goto w
y:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dj&32 == 0 {
		goto az
	}
	a9 = e
aA:
	bQ = 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	if do&1 != 0 {
		goto aB
	}
	bR = 96
aC:
	S = *(*int32)(unsafe.Add(a, uint32(bR+a9)))
	if S == 2 {
		T = S
		D = bQ
		goto e
	}
	bS = S + 20
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if dp&1 == 0 {
		goto aD
	}
	ba = bS
aE:
	if ba == 0 {
		T = S
		D = bQ
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ba)))
	T = S
	D = dr
e:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if bT&8192 != 0 {
		goto aF
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D+12)))
	G = ds
aG:
	if c < 0 {
		a1 = c
		bA = d
		bB = e
		a2 = G
		bC = T
		bD = a7
		bE = D
		bF = f
		goto i
	}
	bU = base.B2i32(G == -1)
	if bU == 0 {
		goto aH
	}
	bW = bU
aI:
	ar = base.B2i32(c != G)
	x = T
	az = bW
	y = D
	goto z
az:
	R = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if dk&8223 != 8194 {
		goto aK
	}
	if R == 0 {
		goto aL
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if dl&8220 != 0 {
		goto aM
	}
	bP = R
aN:
	ay = bP
aO:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+94))))
	if dn&32 == 0 {
		R = ay
		goto aJ
	}
	a9 = ay
	goto aA
aK:
	T = w
	D = 2
	goto e
aL:
	ay = 0
	goto aO
aM:
	bO = R
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(bO+20)))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dm&8220 != 0 {
		bO = a8
		goto aP
	}
	bP = a8
	goto aN
aB:
	bR = 104
	goto aC
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(bS)))
	ba = dq
	goto aE
aF:
	G = int32(uint32(bT)>>15) & 127
	goto aG
aH:
	bV = base.B2i32(G < c)
	if G < c {
		a1 = c
		bA = d
		bB = e
		a2 = G
		bC = T
		bD = bV
		bE = D
		bF = f
		goto i
	}
	bW = bV
	goto aI
A:
	bX = dt
	goto B
C:
	bY = 0
	dv = m.G1
	if dv == 2 {
		goto aQ
	}
	bc = e
	aA = 3281
	bZ = bY
aR:
	dD = m.G1
	if dD != 0 {
		goto aS
	}
	aB = 0
aT:
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto aU
	}
	b0 = bY
aV:
	if base.B2i32(dE == 0)|base.B2i32(b0 == 0) != 0 {
		goto aW
	}
	aC = aA
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = 1
	dZ = m.G1
	if dZ == b5 {
		l = c
		n = d
		o = e
		p = ar
		q = x
		r = az
		s = y
		t = f
		u = b5
		goto a
	}
	U = b4
	goto D
aZ:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = b1
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aB
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	b4 = 0
	goto j
aQ:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	dB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = dA
	aA = dB
	bZ = dC
	goto aR
aS:
	aB = bZ
	goto aT
aU:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	b0 = dL
	goto aV
aW:
	b1 = 0
	m.StepsLeft = b - 1
	dM = Fn8509(m, bc, aA, b1)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	aC = dM
	goto aX
aY:
	if aC == 0 {
		bd = aB
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if b2 == 0 {
		bd = aB
		goto k
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dP&15 != 7 {
		goto a0
	}
	b3 = 0
a1:
	bd = b3
k:
	b4 = bd
	goto j
a0:
	b3 = aC
	goto a1
E:
	d1 = base.B2i32(U == 0)
	if U == 0 {
		k = c
		z = e
		X = U
		Y = x
		N = d1
		h = y
		O = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U+8)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = base.B2i32(b6&15 != 1)
	if b6&15 != 1 {
		k = c
		z = e
		X = bf
		Y = x
		N = bg
		h = y
		O = f
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	b8 = base.B2i32(b7 != 4265)
	if b7 != 4265 {
		k = c
		z = e
		X = b8
		Y = x
		N = bg
		h = y
		O = f
		goto c
	}
	bh = b8
	aD = bg
	goto F
G:
	m.StepsLeft = b - 1
	d3 = Fn5959(m, e)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = c
		n = d
		o = e
		p = bh
		q = x
		r = aD
		s = y
		t = f
		u = 2
		goto a
	}
	g = d3
	goto H
I:
	aE = e
	goto J
K:
	if aE != 0 {
		cg = c
		H = aE
		I = x
		J = aD
		K = y
		L = f
		goto V
	}
	b9 = 0
	aF = g + 16
	aG = g + 20
	goto L
N:
	bi = *(*int32)(unsafe.Add(a, uint32(d+V)))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if d8&4064 != 0 {
		goto a2
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	cc = d9
a3:
	*(*int32)(unsafe.Add(a, uint32(cc+V))) = bi
	aI = base.B2i32(bi == 0)
	W = bi
	goto O
a2:
	cc = aF
	goto a3
P:
	if aI != 0 {
		aJ = aI
		goto h
	}
	bj = W & 3
	if bj != 0 {
		aJ = bj
		goto h
	}
	bk = bj
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4361(m, g, W)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = aH
		n = d
		o = bk
		p = g
		q = V
		r = aF
		s = W
		t = aG
		u = 3
		goto a
	}
	goto S
T:
	cd = V + 4
	bl = aH - 1
	if bl != 0 {
		aH = bl
		ca = aJ
		V = cd
		cb = W
		goto M
	}
	ce = bl
	cf = cd
	goto U
W:
	ef = base.B2i32(g == 0)
	if g == 0 {
		aa = ef
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	ch = g & 3
	if ch != 0 {
		aa = ch
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bm = eg & 8
	if bm != 0 {
		aa = bm
		ab = d
		ac = H
		P = g
		ad = I
		ae = J
		af = K
		ag = L
		goto b
	}
	aK = bm
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8322(m, g)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		l = aK
		n = d
		o = H
		p = g
		q = I
		r = J
		s = K
		t = L
		u = 4
		goto a
	}
	goto Z
aa:
	aL = 0
	el = m.G1
	if el == 2 {
		goto a4
	}
	i = k
	ci = aL
	bn = aL
	as = aL
a5:
	eu = m.G1
	if eu == 2 {
		goto a6
	}
	aN = aL
a7:
	eB = m.G1
	if eB != 0 {
		goto a8
	}
	aO = base.B2i32(i < 0)
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	aP = aO
	aQ = bn
bb:
	eE = m.G1
	ck = 0
	if base.B2i32(eE == ck)|base.B2i32(aN == ck) != 0 {
		goto bc
	}
	A = aP
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
	aR = aQ
bf:
	eI = m.G1
	if eI == 0 {
		goto bg
	}
	aS = aR
	aT = as
bh:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aN == 1) != 0 {
		goto bi
	}
	cn = i
bj:
	eN = m.G1
	if eN == 0 {
		goto bk
	}
	cp = cn
bl:
	cq = cp
	cr = aS
	cs = aT
bm:
	eP = m.G1
	if eP == 0 {
		goto bn
	}
	ct = cq
	cu = A
	cv = cr
	cw = cs
bo:
	eQ = m.G1
	if eQ == 0 {
		goto bp
	}
	bo = ct
bq:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aN == 2) != 0 {
		goto br
	}
bs:
	eU = m.G1
	if eU == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e4 = m.G1
	if e4 == 1 {
		l = k
		n = d
		o = z
		p = X
		q = Y
		r = N
		s = h
		t = O
		u = 5
		goto a
	}
	Z = cx
	goto ab
a4:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	er = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	es = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	i = eq
	ci = et
	bn = er
	as = es
	goto a5
f:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bt
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bs
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	cx = 0
	goto l
a6:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aN = eA
	goto a7
a8:
	aO = ci
	goto a9
ba:
	if aO != 0 {
		ct = i
		cu = aO
		cv = bn
		cw = as
		goto bo
	}
	eD = *(*int32)(unsafe.Add(a, _consts[64]))
	if 4 < uint32(i) {
		goto m
	}
	if uint32(i) <= 2 {
		goto m
	}
	cj = i<<3 + 20
bu:
	aP = eD
	aQ = cj
	goto bb
m:
	cj = 40
	goto bu
bc:
	m.StepsLeft = b - 1
	eF = Fn4357(m, aP, 8, aQ)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bp = i
		bq = aP
		br = aQ
		bs = as
		bt = 0
		goto f
	}
	A = eF
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	aR = base.B2i32(uint32(i) < 5)
	goto bf
bg:
	if aR != 0 {
		cq = i
		cr = aR
		cs = as
		goto bm
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eJ&16777216 != 0 {
		goto bv
	}
	cl = 17959920
bw:
	aS = A + 16
	aT = cl
	goto bh
bv:
	cl = 17959808
	goto bw
bi:
	m.StepsLeft = b - 1
	eL = Fn7340(m, aS, aT, i)
	a = m.M
	b = m.StepsLeft
	cm = 1
	eM = m.G1
	if eM == cm {
		bp = i
		bq = A
		br = aS
		bs = aT
		bt = cm
		goto f
	}
	cn = eL
	goto bj
bk:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	co = eO | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	cp = co
	goto bl
bn:
	cx = A
	goto l
bp:
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
	bo = eR
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3887(m, bo, 16963210, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bp = bo
		bq = cu
		br = cv
		bs = cw
		bt = 2
		goto f
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = Z
	aV = base.B2i32(k == 0)
	goto ad
ae:
	if aV != 0 {
		bv = d
		bw = aV
		bx = N
		by = O
		goto an
	}
	cy = 0
	goto af
ah:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB&8192 != 0 {
		goto bx
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	e9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cC = e8
	aW = e9
by:
	bu = 2
	if aW == 0 {
		aX = bu
		goto g
	}
	if E < 0 {
		goto bz
	}
	if aW <= E {
		aX = bu
		goto g
	}
	cE = E
bA:
	fa = *(*int32)(unsafe.Add(a, uint32(cC+cE<<2)))
	aX = fa
g:
	fb = *(*int32)(unsafe.Add(a, uint32(at)))
	aY = aX
	au = fb
	goto ai
bx:
	cC = h + 12
	aW = int32(uint32(cB)>>15) & 127
	goto by
bz:
	cD = aW + E
	if 0 <= cD {
		cE = cD
		goto bA
	}
	aX = bu
	goto g
aj:
	m.StepsLeft = b - 1
	fd = Fn4667(m, Z, aY, au)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		l = k
		n = at
		o = z
		p = E
		q = Z
		r = aY
		s = h
		t = au
		u = 6
		goto a
	}
	goto ak
al:
	cF = at + 4
	aZ = E + 1
	cG = base.B2i32(aZ != k)
	if aZ != k {
		at = cF
		E = aZ
		cz = cG
		cA = au
		goto ag
	}
	cH = cF
	cI = aZ
	cJ = cG
	goto am
ao:
	a0 = k
	goto ap
aq:
	bz = 1
	m.StepsLeft = b - 1
	fi = Fn5977(m, bz, a0, z, bz)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == bz {
		l = a0
		n = bv
		o = z
		p = bw
		q = Z
		r = bx
		s = h
		t = by
		u = 7
		goto a
	}
	cK = fi
	goto ar
as:
	m.G0 = ap + 16
	m.StepsLeft = b
	return P
at:
	cL = 0
	m.StepsLeft = b - 1
	Fn8492(m, Q, cL, cL)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		l = Q
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = an
		u = 8
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn8492(m, a1, 0, a2)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		l = a1
		n = bA
		o = bB
		p = a2
		q = bC
		r = bD
		s = bE
		t = bF
		u = 9
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7976(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ci, cj, ck, cl, cm, c, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, l, y, bb, bc, ao, ap, bd, aq, be, H, cx, cy, cz, cA, cB int32
	var cC, cD, i, cE, bf, bg, bh, cF, ar, I, z, as, cG, bi, cH, cI int32
	var cJ, cK, bj, bk, bl, at, bm, bn, cL, bo, au, g, bp, j, R, cM int32
	var av, cN, aw, bq, cO, cP, ax, cQ, br, bs, bt, ay, A, cR, az, cS int32
	var cT, aA, cU, bu, aB, cV, cW, cX, J, bv, aC, S, cY, T, cZ, c0 int32
	var c1, c2, c3, U, c4, c5, c6, c7, V, bw, bx, aD, c8, c9, da, db int32
	var dc, dd, de, aE, df, dg, by, dh, W, K, di, bz, aF, dj, dk, X int32
	var dl, aG, dm, dn, Y, do, aH, dp, dq, bA, bB, dr, bC, bD, bE, ds int32
	var dt, du, dv, dw, dx, Z, dy, dz, dA, bF, dB, bG, aa, ab, ac, dC int32
	var bH, bI, bJ, aI, aJ, n, aK, dD, dE, bK, B, C, aL, aM, aN, aO int32
	var dF, dG, dH, dI, bL, dJ, bM, bN, bO, bP, bQ, bR, dK, bS, bT, bU int32
	var aP, e, h, dL, dM, aQ, dN, aR, bV, dO, dP, aS, dQ, bW, bX, bY int32
	var ad, aT, dR, bZ, dS, dT, L, dU, dV, aU, aV, b0, b1, aW, b2, aX int32
	var dW, aY, k, aZ, dX, dY, dZ, a0, D, E, d0, b3, d1, ae, d2, d3 int32
	var d4, d5, d6, af, d7, d8, d9, ea, ag, b4, b5, a1, eb, ec, ed, ee int32
	var ef, eg, eh, a2, ei, ej, b6, ek, ah, N, el, b7, a3, em, en, a4 int32
	var eo, a5, ep, eq, a6, er, a7, es, et, eu, b8, b9, ca, ev, ew, ex int32
	var ey, ez, eA, ai, eB, eC, eD, eE, eF, eG, aj, F, O, eH, eI, eJ int32
	var P, ak, eK, cb, cc, al, am, eL, eM, o, p, q, r, s, t, u int32
	var v, eN, eO, eP, eQ, eR, eS, d, eT, eU, eV int32
	var eW, eX, w, a8, eY, Q, a9, cd, ce, an, cf, cg, ch, G, eZ, ba int64
	var x int64
	_ = es
	f = 0
	ci = m.G1
	if ci == 2 {
		goto k
	}
	l = l0
	w = l1
	y = l2
	bb = f
	bc = f
	ao = f
	ap = f
	bd = f
	aq = f
	be = f
	H = f
	a8 = 0
l:
	cx = m.G1
	if cx == 2 {
		goto m
	}
	i = f
n:
	cE = m.G1
	if cE == 0 {
		goto o
	}
	ar = bb
	I = bc
	z = bd
	as = be
p:
	cG = m.G1
	bi = 0
	if base.B2i32(cG == bi)|base.B2i32(i == bi) != 0 {
		goto q
	}
	Q = a8
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	au = ar
	g = I
	bp = ao
	j = ap
	R = aq
t:
	cM = m.G1
	if cM == 0 {
		goto u
	}
	ay = au
	A = bp
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	aA = ay
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	aC = aA
	S = g
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	bG = aC
B:
	aa = bG
	ab = S
	ac = A
b:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	aI = aa
	aJ = ab
	n = ac
	aK = j
D:
	dD = m.G1
	if dD == 0 {
		goto E
	}
	bK = aI
	B = aK
	C = H
	ce = Q
F:
	aL = y
	aM = bK
	aN = aJ
	aO = R
	an = ce
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto H
	}
	G = an
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	bL = aL
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
	bU = bL
	aP = aM
	e = aN
	h = aO
M:
	dL = m.G1
	if dL == 0 {
		goto N
	}
	ad = bU
	aT = aP
O:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	L = aT
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	b0 = ad
	b1 = e
S:
	aW = b0
	b2 = L
	aX = b1
T:
	dW = m.G1
	if dW == 0 {
		goto U
	}
	aY = aW
	k = b2
	aZ = aX
e:
	dX = m.G1
	if dX == 0 {
		goto V
	}
	D = aY
	E = aZ
W:
	d0 = m.G1
	if D != 0 {
		goto X
	}
	b3 = 1
Y:
	if b3 != 0 {
		goto Z
	}
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	aj = D
	F = k
	O = E
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
	ba = G
ad:
	eJ = m.G1
	if eJ == 0 {
		goto ae
	}
	cb = F
	cc = O
af:
	al = cb
	am = cc
d:
	eL = m.G1
	if eL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 56
	cm = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eX = *(*int64)(unsafe.Add(a, uint32(c)+4))
	l = cn
	w = eX
	y = co
	bb = cp
	bc = cq
	ao = cr
	ap = cs
	bd = ct
	aq = cu
	be = cv
	H = cw
	a8 = eW
	goto l
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 56
	m.StepsLeft = b
	return 0
m:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	i = cD
	goto n
o:
	bf = m.G0
	bg = bf - 16
	m.G0 = bg
	bh = l + 160
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ar = bf
	I = bh
	z = bg
	as = cF
	goto p
q:
	m.StepsLeft = b - 1
	eY = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		o = y
		p = ar
		q = I
		r = ao
		s = ap
		t = aq
		u = H
		x = a8
		v = 0
		goto a
	}
	Q = eY
	goto r
s:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cK = cJ&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cK)
	bj = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+180)))
	at = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 0
	bn = base.B2i32(at&8192 == bm)
	if bn == bm {
		goto ah
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	bo = cL
ai:
	au = bo
	g = bj
	bp = at
	j = bk
	R = bn
	goto t
ah:
	bo = int32(uint32(at)>>15) & 127
	goto ai
u:
	if au == 0 {
		goto aj
	}
	bq = j + 160
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cP = cO & 127
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cP)
	ax = g + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	br = cQ | 2
	*(*int32)(unsafe.Add(a, uint32(ax))) = br
	bs = ax
	bt = br
ak:
	ay = bs
	A = bt
	goto v
aj:
	av = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cN = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aw = av & (cN ^ -1)
	if aw != 0 {
		bs = aw
		bt = av
		goto ak
	}
	aa = aw
	ab = g
	ac = av
	goto b
w:
	az = 1
	m.StepsLeft = b - 1
	cS = Fn7903(m, j, az)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == az {
		o = y
		p = ay
		q = g
		r = A
		s = j
		t = R
		u = H
		x = Q
		v = az
		goto a
	}
	aA = cS
	goto x
y:
	if aA == 0 {
		goto al
	}
am:
	cW = *(*int32)(unsafe.Add(a, uint32(j+248)))
	if cW != 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j+244)))
	J = cX
ao:
	bv = base.B2i32(J == 2)
	if J == 2 {
		aa = bv
		ab = J
		ac = A
		goto b
	}
	aC = bv
	S = J
	goto z
al:
	bu = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cV = base.B2i32((bu^-1)&aB&10 == 0)
	if (bu^-1)&aB&10 == 0 {
		aa = cV
		ab = aB
		ac = A
		goto b
	}
	goto am
an:
	J = 2
	goto ao
A:
	T = 0
	cZ = m.G1
	if cZ == 2 {
		goto ap
	}
	V = S
	bw = T
	bx = T
	aD = T
aq:
	c8 = m.G1
	if c8 == 2 {
		goto ar
	}
	aE = T
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	W = bw
	K = bx
au:
	di = m.G1
	bz = 0
	if base.B2i32(di == bz)|base.B2i32(aE == bz) != 0 {
		goto av
	}
	X = W
aw:
	dl = m.G1
	if dl != 0 {
		goto ax
	}
	aG = base.B2i32(X != 10)
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	Y = X
aA:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
	bA = Y
aC:
	bB = bA
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dB = m.G1
	if dB == 1 {
		o = y
		p = aC
		q = S
		r = A
		s = j
		t = R
		u = H
		x = Q
		v = 2
		goto a
	}
	bG = bF
	goto B
ap:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = c4
	bw = c7
	bx = c5
	aD = c6
	goto aq
g:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bE
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bF = 0
	goto f
ar:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aE = de
	goto as
at:
	dg = m.G0
	by = dg - 16
	m.G0 = by
	dh = *(*int32)(unsafe.Add(a, _consts[65]))
	W = dh
	K = by
	goto au
av:
	aF = 0
	m.StepsLeft = b - 1
	dj = Fn8653(m, V, W, aF, aF)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bC = W
		bD = aD
		bE = aF
		goto g
	}
	X = dj
	goto aw
ax:
	aG = aD
	goto ay
az:
	if aG != 0 {
		bB = X
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	dn = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = dn
	goto aA
aB:
	aH = 1
	m.StepsLeft = b - 1
	dp = Fn8516(m, V, Y, aH, K)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == aH {
		bC = Y
		bD = aG
		bE = aH
		goto g
	}
	bA = dp
	goto aC
aE:
	m.G0 = K + 16
	bF = bB
	goto f
C:
	bH = l + 160
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bJ = 1
	aI = bJ
	aJ = bI
	n = bH
	aK = base.B2i32(bI&3 != bJ)
	goto D
E:
	if aK != 0 {
		al = aI
		am = aJ
		goto d
	}
	a9 = w - Q
	dE = base.B2i32(uint64(w) < uint64(a9))
	if uint64(w) < uint64(a9) {
		goto aF
	}
	cd = a9
aG:
	bK = dE
	B = l + 24
	C = base.B2i32(1 < uint32(y))
	ce = cd
	goto F
aF:
	cd = 0
	goto aG
H:
	cf = 1000000000
	cg = base.I64_div_u_s(an, cf)
	*(*int64)(unsafe.Add(a, uint32(z))) = cg
	ch = an - cg*cf
	*(*uint32)(unsafe.Add(a, uint32(z)+8)) = uint32(ch)
	G = ch
	goto I
J:
	m.StepsLeft = b - 1
	dH = Fn9583(m, z, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		o = aL
		p = aM
		q = aN
		r = n
		s = B
		t = aO
		u = C
		x = G
		v = 3
		goto a
	}
	bL = dH
	goto K
L:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+180)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP&8192 != 0 {
		goto aH
	}
	bR = bO + 12
	dK = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = bR
	bT = dK
aI:
	bU = bS
	aP = bT
	e = bM
	h = bN
	goto M
aH:
	bQ = int32(uint32(bP) >> 15)
	bS = bQ
	bT = bQ & 127
	goto aI
N:
	if aP == 0 {
		goto aJ
	}
	bV = h + 160
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	dP = dO & 127
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dP)
	aS = e + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	bW = dQ | 2
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW
	bX = bW
	bY = aS
aK:
	ad = bX
	aT = bY
	goto O
aJ:
	dM = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aQ = dM ^ -1
	dN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aR = aQ & dN
	if aR != 0 {
		bX = aR
		bY = aQ
		goto aK
	}
	aW = aR
	b2 = aQ
	aX = e
	goto T
P:
	bZ = 1
	m.StepsLeft = b - 1
	dS = Fn7903(m, h, bZ)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bZ {
		o = ad
		p = aT
		q = e
		r = n
		s = B
		t = h
		u = C
		x = G
		v = 4
		goto a
	}
	L = dS
	goto Q
R:
	if L != 0 {
		aY = ad
		k = L
		aZ = e
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = (dV ^ -1) & aU & 10
	if aV != 0 {
		aY = aV
		k = L
		aZ = aU
		goto e
	}
	b0 = aV
	b1 = aU
	goto S
U:
	aj = aW
	F = 0
	O = aX
	goto c
V:
	dY = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if dY != 0 {
		goto aL
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+244)))
	a0 = dZ
aM:
	D = base.B2i32(a0 == 2)
	E = a0
	goto W
aL:
	a0 = 2
	goto aM
X:
	b3 = d0
	goto Y
Z:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 5) != 0 {
		goto aN
	}
aO:
	goto aa
aN:
	ae = 0
	d2 = m.G1
	if d2 == 2 {
		goto aP
	}
	ag = E
	b4 = ae
	b5 = ae
	a1 = ae
aQ:
	eb = m.G1
	if eb == 2 {
		goto aR
	}
	a2 = ae
aS:
	ei = m.G1
	if ei == 0 {
		goto aT
	}
	ah = b4
	N = b5
aU:
	el = m.G1
	b7 = 0
	if base.B2i32(el == b7)|base.B2i32(a2 == b7) != 0 {
		goto aV
	}
	a4 = ah
aW:
	eo = m.G1
	if eo != 0 {
		goto aX
	}
	a5 = base.B2i32(a4 != 10)
aY:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
	a6 = a4
a0:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(a2 == 1) != 0 {
		goto a1
	}
h:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		o = D
		p = k
		q = E
		r = n
		s = B
		t = h
		u = C
		x = G
		v = 5
		goto a
	}
	goto aO
aP:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(af)))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = d7
	b4 = ea
	b5 = d8
	a1 = d9
	goto aQ
j:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ca
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b9
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	goto i
aR:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	a2 = eh
	goto aS
aT:
	ej = m.G0
	b6 = ej - 16
	m.G0 = b6
	ek = *(*int32)(unsafe.Add(a, _consts[65]))
	ah = ek
	N = b6
	goto aU
aV:
	a3 = 0
	m.StepsLeft = b - 1
	em = Fn8653(m, ag, ah, a3, a3)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		b8 = ah
		b9 = a1
		ca = a3
		goto j
	}
	a4 = em
	goto aW
aX:
	a5 = a1
	goto aY
aZ:
	if a5 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	eq = *(*int32)(unsafe.Add(a, _consts[66]))
	a6 = eq
	goto a0
a1:
	a7 = 1
	m.StepsLeft = b - 1
	es = Fn8516(m, ag, a6, a7, N)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == a7 {
		b8 = a6
		b9 = a5
		ca = a7
		goto j
	}
	goto h
a2:
	m.G0 = N + 16
	goto i
ab:
	if k == 0 {
		aj = D
		F = k
		O = E
		goto c
	}
	if C != 0 {
		aj = D
		F = k
		O = E
		goto c
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l+160))))
	al = k
	am = eG
	goto d
ac:
	m.StepsLeft = b - 1
	eZ = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = aj
		p = F
		q = O
		r = n
		s = B
		t = h
		u = C
		x = G
		v = 6
		goto a
	}
	ba = eZ
	goto ad
ae:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint64(w) < uint64(ba) {
		al = F
		am = P
		goto d
	}
	ak = 1
	eK = base.B2i32(P&3 == ak)
	if P&3 == ak {
		aL = eK
		aM = ak
		aN = P
		aO = h
		an = w - ba
		goto G
	}
	cb = ak
	cc = P
	goto af
ag:
	eM = am&252 | as&3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eM)
	m.G0 = z + 16
	m.StepsLeft = b
	return al
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var x, d, S, e, aj, ak, T, U, i, b5, b6, b7, b8, b9, ca, cb int32
	var g, cc, a3, cd, ce, V, al, cf, a4, am, cg, ch, ci, cj, ck, an int32
	var cl, cm, cn, h, a5, a6, co, cp, cq, cr, cs, ct, cu, a7, cv, cw int32
	var a8, ao, F, cx, cy, ap, cz, aq, a9, cA, cB, ar, ba, bb, cC, cD int32
	var as, bc, cE, cF, bd, W, be, at, cG, bf, cH, cI, au, cJ, K, cK int32
	var bg, av, cL, cM, cN, cO, cP, cQ, cR, aw, cS, cT, cU, bh, cV, bi int32
	var y, ax, cW, X, cX, cY, bj, cZ, b, c0, bk, c1, c2, bl, ay, bm int32
	var c3, az, Y, G, u, c4, Z, c5, bn, aa, ab, c6, c7, c8, aA, c9 int32
	var aB, aC, da, bo, db, dc, dd, de, df, L, dg, dh, di, dj, dk, C int32
	var D, aD, aE, bp, dl, dm, dn, do, dp, dq, dr, aF, ds, bq, dt, aG int32
	var br, du, bs, dv, bt, bu, bv, ac, aH, aI, dw, bw, dx, dy, ad, dz int32
	var bx, dA, dB, by, bz, dC, dD, dE, dF, dG, dH, N, dI, dJ, dK, bA int32
	var dL, bB, f, aJ, bC, dM, H, dN, dO, dP, bD, dQ, ae, dR, aK, aL int32
	var dS, dT, af, dU, ag, bE, dV, dW, dX, dY, bF, v, ah, dZ, I, d0 int32
	var aM, d1, aN, aO, O, z, A, d2, d3, d4, d5, d6, bG, B, d7, d8 int32
	var J, bH, aP, d9, bI, bJ, P, Q, R, ea, eb, ec, aQ, ed, bK, aR int32
	var bL, bM, bN, ee, aS, aT, aU, aV, aW, aX, ef, bO, aY, ai, aZ, a0 int32
	var a1, a2, eg, eh, ei, ej, ek, bP, bQ, el, j, k, l, n, o, p int32
	var q, r, s, em, en, eo, ep, eq, er, w, es, et, eu int32
	E = 0
	bR = m.G1
	if bR == 2 {
		goto u
	}
	x = l0
	d = l1
	S = l2
	e = l3
	aj = E
	ak = E
	T = E
	U = E
	i = E
v:
	b5 = m.G1
	if b5 == 2 {
		goto w
	}
	g = E
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	V = S
	al = ak
z:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(g == a4) != 0 {
		goto A
	}
	bi = V
B:
	y = bi
	ax = al
C:
	cW = m.G1
	if cW != 0 {
		goto D
	}
	X = 0
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	b = ax
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	Y = X
	G = T
	u = U
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	Z = Y
K:
	c5 = m.G1
	if c5 == 0 {
		goto L
	}
	aa = Z
	ab = G
M:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	aA = aa
O:
	c9 = m.G1
	if c9 == 0 {
		f = aA
		aJ = ab
		goto h
	}
	aB = aA
	aC = ab
P:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bB = aB
R:
	f = bB
	aJ = aC
h:
	if f != 0 {
		goto S
	}
	bC = 0
T:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	H = bC
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	bD = y
X:
	dQ = m.G1
	if dQ != 0 {
		goto Y
	}
	ae = base.B2i32(e == 0)
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	aL = ae
ab:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	af = aL
i:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	dY = m.G1
	if dY == 0 {
		bQ = 255
		goto ai
	}
	bF = af
	v = f
	ah = H
aj:
	dZ = m.G1
	if dZ != 0 {
		goto ak
	}
	I = d & 524287
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	O = ah
	z = u
	A = i
an:
	d2 = m.G1
	if d2 == 0 {
		goto ao
	}
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
ar:
	d5 = m.G1
	if d5 == 0 {
		goto as
	}
	bG = O
at:
	B = bG
j:
	d7 = m.G1
	if d7 == 0 {
		goto au
	}
	P = B
	Q = z
	R = A
k:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
	aQ = e
aw:
	ed = m.G1
	if ed == 0 {
		aY = d
		ai = aQ
		aZ = v
		a0 = P
		a1 = Q
		a2 = R
		goto l
	}
	bK = aQ
	aR = v
	bL = P
	bM = Q
	bN = R
ax:
	ee = m.G1
	if ee == 0 {
		goto ay
	}
az:
	aS = d
	aT = bK
	aU = aR
	aV = bL
	aW = bM
	aX = bN
m:
	ef = m.G1
	if ef != 0 {
		goto aA
	}
	bO = b
aB:
	aY = aS
	ai = bO
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
l:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 9) != 0 {
		goto aC
	}
aD:
	ei = m.G1
	if ei != 0 {
		goto aE
	}
	ej = *(*int32)(unsafe.Add(a, _consts[67]))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+I*20+16))))
	bP = ek - 1
aF:
	bQ = bP
ai:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = bW
	d = b4
	S = bX
	e = bY
	aj = bZ
	ak = b0
	T = b1
	U = b2
	i = b3
	goto v
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = s
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 36
	m.StepsLeft = c
	return 0
w:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	g = cb
	goto x
y:
	if S != 0 {
		y = S
		ax = ak
		goto C
	}
	a3 = d & 524287 * 20
	cd = *(*int32)(unsafe.Add(a, _consts[67]))
	ce = *(*int32)(unsafe.Add(a, uint32(a3+cd+4)))
	V = ce
	al = a3
	goto z
A:
	am = 0
	cg = m.G1
	if cg == 2 {
		goto aH
	}
	h = V
	a5 = am
	a6 = am
aI:
	co = m.G1
	if co == 2 {
		goto aJ
	}
	a7 = am
aK:
	cv = m.G1
	if cv == 0 {
		goto aL
	}
	ao = a5
	F = a6
aM:
	cx = m.G1
	if cx == 0 {
		goto aN
	}
	ap = ao
aO:
	cz = m.G1
	if cz == 0 {
		goto aP
	}
	at = ap
aQ:
	cG = m.G1
	bf = 0
	if base.B2i32(cG == bf)|base.B2i32(a7 == bf) != 0 {
		goto aR
	}
	au = h
aS:
	cJ = m.G1
	if cJ == 0 {
		av = au
		goto n
	}
	K = au
d:
	cK = m.G1
	if cK != 0 {
		goto aT
	}
	bg = K<<4 | 15
aU:
	av = bg
n:
	cL = m.G1
	if cL == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cV = m.G1
	if cV == 1 {
		j = d
		k = V
		l = e
		n = aj
		o = al
		p = T
		q = U
		r = i
		s = 0
		goto a
	}
	bi = bh
	goto B
aH:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	h = cl
	a5 = cn
	a6 = cm
	goto aI
aW:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = h
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = F
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto o
aJ:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a7 = cu
	goto aK
aL:
	cw = m.G0
	a8 = cw - 16
	m.G0 = a8
	ao = base.B2i32(uint32(h) < 175)
	F = a8
	goto aM
aN:
	if ao != 0 {
		av = h
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, _consts[68]))
	ap = base.B2i32(uint32(cy) <= uint32(h))
	goto aO
aP:
	if ap != 0 {
		K = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aq
	a9 = aq + 20
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if cA&1 == 0 {
		goto aX
	}
	ar = a9
aY:
	ba = 0
	bb = int32(uint32(h) >> 9)
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(cC) <= uint32(bb) {
		W = ba
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	if as == 0 {
		W = ba
		goto p
	}
	bc = as + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if cE&1 != 0 {
		goto aZ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cF
a0:
	W = bd + h&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	if W == 0 {
		K = h
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if be == 0 {
		K = h
		goto d
	}
	at = be
	goto aQ
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	ar = cB
	goto aY
aZ:
	bd = bc
	goto a0
aR:
	m.StepsLeft = c - 1
	cH = Fn7822(m, at)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aW
	}
	au = cH
	goto aS
aT:
	bg = K
	goto aU
aV:
	m.G0 = F + 16
	bh = av
	goto o
D:
	X = aj
	goto E
F:
	m.StepsLeft = c - 1
	cY = Fn8369(m, x)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cZ = m.G1
	if cZ == bj {
		j = d
		k = y
		l = e
		n = X
		o = ax
		p = T
		q = U
		r = i
		s = bj
		goto a
	}
	b = cY
	goto G
H:
	bk = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c1 == bk {
		goto a1
	}
	bl = bk
a2:
	if b == 0 {
		az = X
		goto q
	}
	if b&3 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay&31 != 26 {
		goto e
	}
	if ay&127002 == 53274 {
		goto e
	}
	if ay&131072 != 0 {
		goto a3
	}
	bm = 1610612736
a4:
	az = bm
q:
	Y = az
	G = bl
	u = base.B2i32(d&67108864 == 0)
	goto I
a1:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bl = c2 & 1
	goto a2
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	az = c3
	goto q
a3:
	bm = 1879048193
	goto a4
J:
	if u != 0 {
		bF = y
		v = Y
		ah = G
		goto aj
	}
	Z = base.B2i32(Y&67108864 == 0)
	goto K
L:
	if Z != 0 {
		aB = Z
		aC = G
		goto P
	}
	bn = base.B2i32(G == 0)
	if G == 0 {
		f = b
		aJ = bn
		goto h
	}
	aa = b
	ab = bn
	goto M
N:
	m.StepsLeft = c - 1
	c7 = Fn4850(m, aa)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		j = d
		k = y
		l = e
		n = aa
		o = b
		p = ab
		q = u
		r = i
		s = 2
		goto a
	}
	aA = c7
	goto O
Q:
	bo = 0
	db = m.G1
	if db == 2 {
		goto a5
	}
	C = x
	D = b
	aD = d
	aE = 1
	bp = bo
a6:
	dl = m.G1
	if dl == 2 {
		goto a7
	}
	aF = bo
a8:
	ds = m.G1
	if ds == 0 {
		goto a9
	}
	aH = aE
	aI = bp
ba:
	dw = m.G1
	bw = 0
	if base.B2i32(dw == bw)|base.B2i32(aF == bw) != 0 {
		goto bb
	}
	ad = C
bc:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aF == 1) != 0 {
		goto bd
	}
be:
	dB = m.G1
	if dB == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dL = m.G1
	if dL == 1 {
		j = d
		k = y
		l = e
		n = aB
		o = b
		p = aC
		q = u
		r = i
		s = 3
		goto a
	}
	bB = bA
	goto R
a5:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = dg
	D = dk
	aD = dh
	aE = di
	bp = dj
	goto a6
s:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bz
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aI
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bA = 0
	goto r
a7:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aF = dr
	goto a8
a9:
	bq = 0
	if D != 0 {
		goto bg
	}
	bt = bq
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if bu&256 == 0 {
		ac = bq
		goto f
	}
	bv = 1
	if C == 0 {
		ac = bv
		goto f
	}
	if C&3 != 0 {
		ac = bv
		goto f
	}
	ac = base.B2i32(bu&30 != 2)
f:
	aH = aE + bt
	aI = ac
	goto ba
bg:
	dt = *(*int32)(unsafe.Add(a, _consts[67]))
	if D&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if aG&31 != 26 {
		goto g
	}
	if aG&127002 == 53274 {
		goto g
	}
	if aG&131072 != 0 {
		goto bi
	}
	br = 1610612736
bj:
	bs = br
bk:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt+bs&524287*20+16))))
	bt = dv
	goto bh
g:
	du = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bs = du
	goto bk
bi:
	br = 1879048193
	goto bj
bb:
	m.StepsLeft = c - 1
	dx = Fn4849(m, C, aD, aH, aI)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		by = C
		bz = 0
		goto s
	}
	ad = dx
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn8384(m, D, 4585, ad, 0)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		by = ad
		bz = bx
		goto s
	}
	goto be
bf:
	bA = ad
	goto r
S:
	bC = f + 12
	goto T
U:
	H = aJ
	goto V
W:
	m.StepsLeft = c - 1
	dO = Fn7357(m, H, y, e)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = d
		k = y
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 4
		goto a
	}
	bD = dO
	goto X
Y:
	ae = bD
	goto Z
aa:
	if ae != 0 {
		af = ae
		goto i
	}
	aK = e & 3
	if aK != 0 {
		af = aK
		goto i
	}
	aL = aK
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn4361(m, f, e)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = d
		k = aL
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 5
		goto a
	}
	goto ad
ae:
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag&31 != 26 {
		goto b
	}
	if ag&127002 == 53274 {
		goto b
	}
	if d&268435456 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag & -131078
t:
	goto af
b:
	bE = f + 8
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV&1677197312 | d&-1677197313
	goto t
bl:
	*(*int32)(unsafe.Add(a, uint32(f))) = ag | 131072
	goto t
ag:
	m.StepsLeft = c - 1
	Fn8374(m, x, f, b)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = d
		k = af
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 6
		goto a
	}
	goto ah
ak:
	I = bF
	goto al
am:
	if ah != 0 {
		P = ah
		Q = u
		R = i
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, _consts[67]))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+I*20+16))))
	aN = d1 - 1
	aO = aN & 255
	if uint32(int32(uint32(v)>>19)&127) <= uint32(aO) {
		P = aM
		Q = aN
		R = aO
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aO<<2+b+12))) = e
	O = aM
	z = aN
	A = base.B2i32(e == 0)
	goto an
ao:
	if A != 0 {
		B = O
		goto j
	}
	if e&3 != 0 {
		B = O
		goto j
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn4361(m, b, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = O
		q = z
		r = A
		s = 7
		goto a
	}
	goto ar
as:
	d6 = *(*int32)(unsafe.Add(a, _consts[67]))
	bG = d6
	goto at
au:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+v&524287*20+16))))
	if uint32(z&255) < uint32(d8) {
		aY = d
		ai = b
		aZ = v
		a0 = B
		a1 = z
		a2 = A
		goto l
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&31 != 26 {
		goto c
	}
	bH = base.B2i32(J&127002 == 53274)
	if J&127002 == 53274 {
		goto c
	}
	if d&268435456 == 0 {
		bK = bH
		aR = J
		bL = B
		bM = z
		bN = A
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J | 131072
	aS = d
	aT = bH
	aU = J
	aV = B
	aW = z
	aX = A
	goto m
c:
	aP = b + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	bI = d9 & 1677197312
	bJ = bI | d&-1744306177
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ
	aS = bJ
	aT = bI
	aU = aP
	aV = B
	aW = z
	aX = A
	goto m
av:
	m.StepsLeft = c - 1
	eb = Fn8397(m, x, b, v, d, e)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = P
		q = Q
		r = R
		s = 8
		goto a
	}
	aQ = eb
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR & -131078
	goto az
aA:
	bO = aT
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn8374(m, x, ai, b)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = aY
		k = I
		l = ai
		n = aZ
		o = b
		p = a0
		q = a1
		r = a2
		s = 9
		goto a
	}
	goto aD
aE:
	bP = b
	goto aF
aG:
	m.StepsLeft = c
	return bQ & 255
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cu, cv, cw, cx, cy, i, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, g, ac, e, f, h, bk, bl, bm, am, ad, aX, aY int32
	var v, cM, cN, cO, cP, cQ, cR, cS, D, cT, cU, E, bn, bo, c, av int32
	var d, cV, bp, cW, cX, w, cY, cZ, c0, aw, y, c1, an, ax, c2, ae int32
	var af, F, c3, c4, aZ, bq, c5, c6, c7, c8, c9, ay, da, db, dc, dd int32
	var ag, az, br, bs, de, df, dg, dh, di, dj, dk, a0, dl, dm, aA, dn int32
	var aB, aC, do, bt, dp, dq, G, dr, ds, dt, du, a1, a2, dv, dw, bu int32
	var dx, bv, a3, dy, bw, bx, by, bz, dz, dA, dB, dC, dD, dE, aD, dF int32
	var dG, dH, bA, bB, dI, H, dJ, ao, bC, bD, bE, bF, A, B, bG, dK int32
	var dL, bH, q, x, dM, dN, I, dO, dP, ap, aE, dQ, dR, dS, aF, dT int32
	var bI, bJ, ah, dU, dV, bK, a4, a5, bL, bM, bN, a6, aG, dW, bO, dX int32
	var dY, dZ, bP, bQ, aH, aI, aJ, d0, aK, d1, d2, d3, d4, d5, J, d6 int32
	var d7, d8, d9, ea, eb, ec, aq, ar, ai, C, a7, bR, a8, ed, ee, ef int32
	var eg, eh, ei, ej, as, ek, el, em, aL, en, bS, eo, ep, K, eq, er int32
	var at, es, et, bT, eu, aM, ev, ew, bU, bV, ex, ey, ez, a9, eA, ba int32
	var eB, eC, eD, eE, eF, bW, bX, eG, aN, aO, aP, aQ, aR, eH, eI, eJ int32
	var eK, eL, eM, L, eN, eO, eP, bY, eQ, bZ, eR, eS, eT, b0, b1, N int32
	var aj, bb, ak, eU, bc, b2, b3, au, aS, aT, eV, eW, eX, bd, eY, j int32
	var k, l, n, r, o, s, t, u, eZ, e0, e1, b4, b5, b6, b7, b8 int32
	var b9, be, ca, cb, cc, e2, cd, ce, cf, cg, ch, aU, ci, cj, ck, e3 int32
	var bf, e4, cl, cm, cn, e5, bg, e6, e7, e8, e9, fa, co, fb, fc, O int32
	var al, fd, fe, ff, fg, fh, fi, fj, aV, fk, fl, cp, fm, aW, fn, cq int32
	var fo, fp, bh, fq, cr, fr, fs, cs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var bi, bj, fB, fC, fD, fE, fF, fG, ct, fH, fI, fJ, fK, fL, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, fM, fN, fO, fP, fQ int32
	var fR, p, fS, fT, fU int32
	z = 0
	cu = m.G1
	if cu == 2 {
		goto m
	}
	g = l0
	ac = l1
	e = l2
	f = l3
	h = l4
	bk = z
	bl = z
	bm = z
	am = z
	ad = z
	aX = z
	aY = z
	v = z
n:
	cM = m.G1
	if cM == 2 {
		goto o
	}
	D = z
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	c = bk
	av = bl
	d = bm
r:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(D == bp) != 0 {
		goto s
	}
	w = aX
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	aw = av
	y = aY
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	ae = aw
	af = am
	F = ad
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	H = ae
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	bE = af
	bF = F
D:
	A = H
	B = bE
	bG = bF
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	q = bG
	x = v
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aE = A
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(D == 2) != 0 {
		goto J
	}
	aF = aE
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	bJ = aF
M:
	ah = bJ
c:
	dU = m.G1
	if dU == 0 {
		goto N
	}
	aG = h
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	aH = e
	aI = aG
	aJ = ah
Q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(D == 3) != 0 {
		goto R
	}
	bZ = f
S:
	eR = m.G1
	if eR == 0 {
		goto T
	}
	b0 = aH
	b1 = aJ
U:
	N = b0
	aj = bZ
	bb = aI
	ak = b1
g:
	eU = m.G1
	if eU == 0 {
		goto V
	}
	au = g
	aS = bb
	aT = B
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(D == 4) != 0 {
		goto X
	}
	bd = d
Y:
	eY = m.G1
	if eY == 0 {
		b5 = au
		b6 = N
		b7 = aj
		b8 = aS
		b9 = ak
		be = bd
		ca = aT
		cb = q
		cc = x
		goto Z
	}
	j = au
	k = N
	l = aj
	n = aS
	r = ak
	o = bd
	s = aT
	t = q
	u = x
a:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(D == 5) != 0 {
		goto aa
	}
	b4 = o
ab:
	b5 = j
	b6 = k
	b7 = l
	b8 = n
	b9 = r
	be = b4
	ca = s
	cb = t
	cc = u
Z:
	e2 = m.G1
	if e2 == 0 {
		goto ac
	}
	cd = b5
	ce = b6
	cf = b7
	cg = b8
	ch = b9
	aU = be
	ci = ca
	cj = cb
	ck = cc
ad:
	e3 = m.G1
	if e3 == 0 {
		goto ae
	}
	cm = cd
	cn = c
af:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(D == 6) != 0 {
		goto ag
	}
ah:
	fL = m.G1
	if fL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 52
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = cz
	ac = cL
	e = cA
	f = cB
	h = cC
	bk = cD
	bl = cE
	bm = cF
	am = cG
	ad = cH
	aX = cI
	aY = cJ
	v = cK
	goto n
b:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ab
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aa
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 52
	m.StepsLeft = b
	return 0
o:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	D = cS
	goto p
q:
	cU = m.G0
	E = cU - 96
	m.G0 = E
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = e
	if h != 0 {
		goto aj
	}
	bo = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 303130
	c = E
	av = E + 4
	d = bn
	goto r
aj:
	bo = 4
	goto ak
s:
	m.StepsLeft = b - 1
	cW = Fn8515(m, d, g, ac, av)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = av
		V = d
		W = am
		X = ad
		Y = aX
		Z = aY
		aa = v
		ab = 0
		goto b
	}
	w = cW
	goto t
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	aw = base.B2i32(w == 0)
	y = c0
	goto v
w:
	if aw != 0 {
		j = g
		k = e
		l = f
		n = h
		r = aw
		o = d
		s = am
		t = ad
		u = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if an == 0 {
		j = g
		k = e
		l = f
		n = h
		r = an
		o = d
		s = am
		t = ad
		u = v
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if ax == 0 {
		j = g
		k = e
		l = f
		n = h
		r = an
		o = d
		s = ax
		t = ad
		u = v
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ae = an
	af = ax
	F = c2&15 - 7
	goto x
y:
	switch F {
	case 0:
		j = g
		k = e
		l = f
		n = h
		r = ae
		o = d
		s = af
		t = F
		u = v
		goto a
	default:
		A = ae
		B = af
		bG = F
		goto E
	case 4:
	}
	goto z
A:
	aZ = 0
	bq = 2
	c5 = m.G1
	if c5 == bq {
		goto al
	}
	ag = ae
	az = bq
	br = aZ
	bs = aZ
am:
	de = m.G1
	if de == 2 {
		goto an
	}
	a0 = aZ
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	aB = br
	aC = bs
aq:
	do = m.G1
	bt = 0
	if base.B2i32(do == bt)|base.B2i32(a0 == bt) != 0 {
		goto ar
	}
	G = az
as:
	dr = m.G1
	if dr == 0 {
		goto at
	}
	a1 = ag
	a2 = aC
au:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(a0 == 1) != 0 {
		goto av
	}
	bv = G
aw:
	a3 = bv
h:
	dy = m.G1
	if dy == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dI = m.G1
	if dI == bB {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = ae
		V = d
		W = af
		X = F
		Y = w
		Z = y
		aa = v
		ab = bB
		goto b
	}
	H = bA
	goto B
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	db = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ag = dd
	az = da
	br = db
	bs = dc
	goto am
j:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bz
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bx
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = by
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bA = 0
	goto i
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a0 = dk
	goto ao
ap:
	dm = m.G0
	aA = dm - 16
	m.G0 = aA
	dn = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dn
	aB = aA
	aC = aA + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	dp = Fn8607(m, az, ag, aC)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bw = ag
		bx = az
		by = aC
		bz = 0
		goto j
	}
	G = dp
	goto as
at:
	if G == 0 {
		goto ay
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if ds != 0 {
		a3 = G
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	a1 = du
	a2 = dt
	goto au
ay:
	a3 = 0
	goto h
av:
	m.StepsLeft = b - 1
	dw = Fn8520(m, G, a1, a2)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dx = m.G1
	if dx == bu {
		bw = a1
		bx = G
		by = a2
		bz = bu
		goto j
	}
	bv = dw
	goto aw
ax:
	m.G0 = aB + 16
	bA = a3
	goto i
C:
	if H == 0 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = af
		t = F
		u = v
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ao == 0 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = ao
		t = F
		u = v
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bD = base.B2i32(bC&15 == 7)
	if bC&15 == 7 {
		j = g
		k = e
		l = f
		n = h
		r = H
		o = d
		s = ao
		t = bD
		u = v
		goto a
	}
	bE = ao
	bF = bD
	goto D
F:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	bH = int32(uint32(dL)>>18) & 3
	q = bH
	x = base.B2i32(bH == 1)
	goto G
H:
	if x != 0 {
		ah = A
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if dN == 2961 {
		ah = A
		goto c
	}
	if base.B2i32(h == 0)&base.B2i32(q == 2) != 0 {
		j = g
		k = e
		l = f
		n = h
		r = A
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	if h != 0 {
		ah = A
		goto c
	}
	if q != 3 {
		ah = A
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if I == 0 {
		ap = I
		goto e
	}
	if I&3 != 0 {
		ap = I
		goto e
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if dO&31 != 28 {
		ap = I
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ap = dP
e:
	if y == 10 {
		j = g
		k = e
		l = f
		n = h
		r = ap
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	aE = ap
	goto I
J:
	m.StepsLeft = b - 1
	dR = Fn5966(m, y, aE)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		P = g
		Q = e
		R = f
		S = h
		T = c
		U = aE
		V = d
		W = B
		X = q
		Y = w
		Z = y
		aa = x
		ab = 2
		goto b
	}
	aF = dR
	goto K
L:
	bI = base.B2i32(aF == 0)
	if aF == 0 {
		j = g
		k = e
		l = f
		n = h
		r = bI
		o = d
		s = B
		t = q
		u = x
		goto a
	}
	bJ = bI
	goto M
N:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if dV&2 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	aG = base.B2i32(129 <= e)
	goto O
az:
	bK = d + 104
	m.StepsLeft = b - 1
	Fn7981(m, bK)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if uint32(a4) < uint32(a5) {
		goto aB
	}
	bL = (a4-a5)>>2 + 1
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(d+108)))
	bN = int32(uint32(bM) >> 2)
	if bN == 0 {
		goto aD
	}
	if uint32(bM) < 8196 {
		goto aE
	}
	a6 = base.B2i32(uint32(bN-2048) < uint32(bL))
k:
	if a6 != 0 {
		cd = g
		ce = e
		cf = f
		cg = h
		ch = ah
		aU = d
		ci = B
		cj = q
		ck = x
		goto ad
	}
	goto aA
aB:
	bL = (a5 - a4) >> 2
	goto aC
aD:
	a6 = 0
	goto k
aE:
	a6 = 1
	goto k
P:
	if aG == 0 {
		goto aF
	}
	bO = 8
	dX = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bO)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	bP = 0
	bQ = base.B2i32(dZ&15 == bP)
	if bQ == bP {
		goto aG
	}
	aH = c + 80
	aI = c + 88
	aJ = c + 92
	goto Q
aF:
	N = e
	aj = f
	bb = aG
	ak = 0
	goto g
aG:
	N = e
	aj = f
	bb = bQ
	ak = 0
	goto g
R:
	aK = 0
	d1 = m.G1
	if d1 == 2 {
		goto aH
	}
	aq = aH
	ar = f
	ai = aI
	C = aJ
	a7 = aK
	bR = aK
	a8 = aK
aI:
	ed = m.G1
	if ed == 2 {
		goto aJ
	}
	as = aK
aK:
	ek = m.G1
	if ek == 0 {
		goto aL
	}
	aL = bR
aM:
	en = m.G1
	bS = 0
	if base.B2i32(en == bS)|base.B2i32(as == bS) != 0 {
		goto aN
	}
	K = aL
aO:
	eq = m.G1
	if eq == 0 {
		goto aP
	}
	at = a8
aQ:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(as == 1) != 0 {
		goto aR
	}
	aM = ar
aS:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	bU = base.B2i32(a7 == 0)
aU:
	if bU != 0 {
		goto aV
	}
	bV = 1
aW:
	if bV != 0 {
		goto aX
	}
	ba = C
aY:
	eB = m.G1
	if eB == 0 {
		goto aZ
	}
a0:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(as == 3) != 0 {
		goto a1
	}
	bW = ba
a2:
	bX = bW
a3:
	eG = m.G1
	if eG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		P = g
		Q = aH
		R = f
		S = aI
		T = c
		U = aJ
		V = d
		W = B
		X = q
		Y = w
		Z = y
		aa = x
		ab = 3
		goto b
	}
	bZ = bY
	goto S
aH:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 28
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aq = d6
	ar = ec
	ai = d7
	C = d8
	a7 = d9
	bR = ea
	a8 = eb
	goto aI
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aR
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = aQ
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
	bY = 0
	goto l
aJ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	as = ej
	goto aK
aL:
	el = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = el | 1
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = em
	goto aM
aN:
	m.StepsLeft = b - 1
	eo = Fn2964(m, aL)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aN = ar
		aO = C
		aP = aL
		aQ = a8
		aR = 0
		goto d
	}
	K = eo
	goto aO
aP:
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	at = er
	goto aQ
aR:
	m.StepsLeft = b - 1
	et = Fn2974(m, K, ar, at)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eu = m.G1
	if eu == bT {
		aN = ar
		aO = C
		aP = K
		aQ = at
		aR = bT
		goto d
	}
	aM = et
	goto aS
aT:
	bU = aM
	goto aU
aV:
	bV = ev
	goto aW
aX:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(as == 2) != 0 {
		goto a5
	}
	a9 = C
a6:
	eA = m.G1
	if eA == 0 {
		bX = a9
		goto a3
	}
	ba = a9
	goto aY
a5:
	m.StepsLeft = b - 1
	ey = Fn2975(m, K)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aN = aM
		aO = C
		aP = K
		aQ = at
		aR = 2
		goto d
	}
	a9 = ey
	goto a6
aZ:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = eC | 64
	goto a0
a1:
	m.StepsLeft = b - 1
	eE = Fn4634(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aN = aM
		aO = ba
		aP = K
		aQ = at
		aR = 3
		goto d
	}
	bW = eE
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = bX
	bY = aq
	goto l
T:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b0 = eT
	b1 = eS
	goto U
V:
	bc = d + 80
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 44
	au = c + 52
	aS = bc
	aT = b2
	goto W
X:
	m.StepsLeft = b - 1
	eW = Fn8591(m, d, au, aj)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		P = au
		Q = N
		R = aj
		S = aS
		T = c
		U = ak
		V = d
		W = aT
		X = q
		Y = w
		Z = y
		aa = x
		ab = 4
		goto b
	}
	bd = eW
	goto Y
aa:
	m.StepsLeft = b - 1
	e0 = Fn8659(m, o, j, ac, k, l, n, y)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		P = j
		Q = k
		R = l
		S = n
		T = c
		U = r
		V = o
		W = s
		X = t
		Y = w
		Z = y
		aa = u
		ab = 5
		goto b
	}
	b4 = e0
	goto ab
ac:
	m.G0 = c + 96
	m.StepsLeft = b
	return be
ae:
	bf = aU + 84
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cl = e4 | 2
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cl)
	cm = cl
	cn = bf
	goto af
ag:
	bg = 0
	e6 = m.G1
	if e6 == 2 {
		goto a7
	}
	O = aU
	al = bg
a8:
	fd = m.G1
	if fd == 2 {
		goto a9
	}
	aV = bg
ba:
	fk = m.G1
	if fk == 0 {
		goto bb
	}
	cp = bg
bc:
	fm = m.G1
	if fm == 0 {
		goto bd
	}
	aW = al
be:
	fn = m.G1
	cq = 0
	if base.B2i32(fn == cq)|base.B2i32(aV == cq) != 0 {
		goto bf
	}
bg:
	fp = m.G1
	if fp == 0 {
		goto bh
	}
	bh = aW
bi:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aV == 1) != 0 {
		goto bj
	}
bk:
	fs = m.G1
	if fs == 0 {
		goto bl
	}
	cs = bh
bm:
	ft = m.G1
	if ft == 0 {
		goto bn
	}
bo:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aV == 2) != 0 {
		goto bp
	}
bq:
	fA = m.G1
	if fA == 0 {
		goto br
	}
bs:
	fK = m.G1
	if fK == 1 {
		P = cm
		Q = ce
		R = cf
		S = cg
		T = cn
		U = ch
		V = aU
		W = ci
		X = cj
		Y = w
		Z = y
		aa = ck
		ab = 6
		goto b
	}
	goto ah
a7:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(co)))
	fc = *(*int32)(unsafe.Add(a, uint32(co)+4))
	O = fb
	al = fc
	goto a8
f:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bi
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	goto bs
a9:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aV = fj
	goto ba
bb:
	m.StepsLeft = b - 1
	fl = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	cp = fl
	goto bc
bd:
	if cp != 0 {
		bh = al
		goto bi
	}
	if 2 <= uint32(al) {
		cs = al
		goto bm
	}
	aW = al ^ 1
	goto be
bf:
	m.StepsLeft = b - 1
	Fn8488(m, O, aW)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bi = aW
		bj = 0
		goto f
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn3907(m, 16936128, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fr = m.G1
	if fr == cr {
		bi = bh
		bj = cr
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	fu = 2
	*(*uint8)(unsafe.Add(a, uint32(O+84))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(O+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+216)))
	*(*int32)(unsafe.Add(a, uint32(O+76))) = fx
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4036(m, O, 6)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bi = cs
		bj = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8724(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bI, bJ, bK, bL, bM, l, bN, bO, bP, bQ, bR, bS, c, aI, aJ int32
	var L, aK, N, bT, bU, bV, bW, bX, bY, bZ, q, b0, b1, aL, ai, aM int32
	var b2, b3, aj, b4, r, g, s, b5, aN, b6, aO, b7, b8, b9, ca, cb int32
	var t, cc, cd, ce, cf, cg, h, aP, aQ, ak, al, ch, ci, cj, ck, cl int32
	var cm, cn, n, co, aR, cp, aS, cq, aT, aU, u, O, cr, aV, am, cs int32
	var aW, aX, P, an, i, ct, aY, ao, cu, cv, cw, cx, cy, v, cz, cA int32
	var cB, cC, cD, ap, aq, Q, aZ, a0, cE, cF, cG, cH, cI, cJ, cK, a1 int32
	var cL, cM, ar, a2, cN, cO, cP, as, at, cQ, a3, cR, cS, a4, cT, cU int32
	var cV, cW, cX, cY, cZ, w, c0, c1, c2, a5, c3, d, c4, a6, c5, c6 int32
	var x, a7, f, y, R, c7, au, av, c8, a8, c9, aw, da, a9, z, A int32
	var db, dc, dd, de, ba, j, S, df, bb, ax, dg, dh, bc, di, T, bd int32
	var U, ay, az, dj, dk, dl, V, aA, be, dm, dn, do, dp, dq, dr, bf int32
	var ds, dt, aB, W, du, dv, dw, dx, dy, dz, dA, bg, dB, bh, bi, X int32
	var dC, dD, bj, dE, dF, dG, dH, dI, dJ, dK, bk, dL, dM, dN, dO, dP int32
	var B, C, D, E, F, G, dQ, dR, dS, dT, dU, dV, H, dW, dX, dY int32
	var aC, dZ, aD, d0, bl, d1, bm, I, Y, d2, bn, aE, d3, bo, bp, bq int32
	var Z, aa, J, d4, d5, d6, d7, d8, d9, br, ea, eb, ab, aF, ec, ed int32
	var ee, ef, eg, eh, ei, bs, ej, bt, aG, ek, bu, el, em, bv, en, eo int32
	var ep, eq, er, es, et, bw, eu, ev, ew, bx, by, ex, K, ey, ez, k int32
	var eA, eB, eC, eD, eE, eF, o, bz, bA, eG, eH, eI, bB, eJ, eK, ac int32
	var eL, eM, bC, eN, bD, bE, bF, eO, eP, eQ, eR, eS, eT, eU, eV, aH int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, bG, e4, e5, e6, e7, e8, e9, fa int32
	var bH, fb, fc, fd, fe, ff, fg, fh, ad, ae, af, ag, ah, fi, fj, fk int32
	var fl, fm, fn, p, fo, fp, fq int32
	var fr, fs int64
	e = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	c = l0
	aI = e
	aJ = e
	L = e
	aK = e
	N = e
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	q = e
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	r = aI
	g = aJ
	s = aK
t:
	b5 = m.G1
	if r != 0 {
		goto u
	}
	aN = 1
v:
	if aN != 0 {
		goto w
	}
	bl = r
x:
	d1 = m.G1
	if d1 == 0 {
		goto y
	}
	Z = bl
	aa = L
	J = N
z:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	K = Z
B:
	ey = m.G1
	if ey == 0 {
		goto C
	}
	k = aa
D:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
H:
	o = K
	bz = k
	bA = J
I:
	eG = m.G1
	eH = m.G1
	if eH != 0 {
		goto J
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eI&8 != 0 {
		goto K
	}
	bC = g
L:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bD = bC
	bE = base.B2i32(eN&1 == 0)
M:
	if bE != 0 {
		goto N
	}
	bF = 1
O:
	if bF != 0 {
		goto P
	}
Q:
	fh = m.G1
	if fh == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = bN
	aI = bS
	aJ = bO
	L = bP
	aK = bQ
	N = bR
	goto p
b:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ah
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ag
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	q = bZ
	goto r
s:
	b1 = m.G0
	aL = 16
	ai = b1 - aL
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	aM = c + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aL))))
	if b2&1 == 0 {
		goto S
	}
	aj = aM
T:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	r = base.B2i32(b4 != 1)
	g = aj
	s = ai
	goto t
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aj = b3
	goto T
u:
	aN = b5
	goto v
w:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(q == aO) != 0 {
		goto U
	}
	aD = r
V:
	d0 = m.G1
	if d0 == 0 {
		o = aD
		bz = L
		bA = N
		goto I
	}
	bl = aD
	goto x
U:
	b7 = m.G1
	if b7 == 2 {
		goto W
	}
	h = c
	aP = e
	aQ = e
	ak = e
	al = e
X:
	ch = m.G1
	if ch == 2 {
		goto Y
	}
	n = e
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	P = h
	an = aP
	i = aQ
ab:
	ct = m.G1
	aY = 0
	if base.B2i32(ct == aY)|base.B2i32(n == aY) != 0 {
		goto ac
	}
	d = ak
ad:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
	f = P
	y = an
	R = al
af:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	av = R
ah:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(n == 1) != 0 {
		goto ai
	}
aj:
	aw = av
i:
	da = m.G1
	if da == 0 {
		goto ak
	}
	z = y
	A = aw
al:
	db = m.G1
	if db == 0 {
		goto am
	}
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(n == 2) != 0 {
		goto ao
	}
f:
	de = m.G1
	if de == 0 {
		goto ap
	}
	j = z
	S = i
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	U = f
	ay = j
	az = S
as:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(n == 3) != 0 {
		goto at
	}
au:
	dl = m.G1
	if dl == 0 {
		aC = d
		goto g
	}
	V = U
	aA = ay
	be = az
av:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 4) != 0 {
		goto aw
	}
h:
	dP = m.G1
	if dP == 0 {
		aC = d
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		ad = r
		ae = g
		af = L
		ag = N
		ah = 0
		goto b
	}
	aD = aC
	goto V
W:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = cc
	aP = cd
	aQ = ce
	ak = cg
	al = cf
	goto X
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = G
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(H))) = B
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = F
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	aC = 0
	goto g
Y:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto Z
aa:
	aR = h + 20
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	aS = cp & 1
	if aS == 0 {
		goto ax
	}
	aT = aR
ay:
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	u = h + 4
c:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O == 0 {
		goto az
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if cr&8220 != 0 {
		goto aA
	}
	aW = O
aB:
	aX = aW
aC:
	P = aX
	an = aS
	i = aT
	goto ab
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = cq
	goto ay
j:
	switch h {
	case 0:
		u = 18728596
		goto c
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if h&1 != 0 {
		goto aF
	}
	aU = 18730076
aG:
	u = aU
	goto c
aE:
	u = 18728592
	goto c
aD:
	u = 18728588
	goto c
aF:
	aU = 18728524
	goto aG
az:
	aX = 0
	goto aC
aA:
	aV = O
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cs&8220 != 0 {
		aV = am
		goto aH
	}
	aW = am
	goto aB
ac:
	ao = 0
	cu = m.G1
	if cu == 2 {
		goto aI
	}
	ap = P
	aq = 32
	Q = 18065712
	aZ = ao
	a0 = ao
aJ:
	cE = m.G1
	if cE == 2 {
		goto aK
	}
	a1 = ao
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
	as = aZ
	at = a0
aN:
	cQ = m.G1
	a3 = 0
	if base.B2i32(cQ == a3)|base.B2i32(a1 == a3) != 0 {
		goto aO
	}
	a4 = Q
aP:
	cT = m.G1
	if cT == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c3 = m.G1
	if c3 == 1 {
		B = P
		C = an
		D = i
		E = ak
		F = al
		G = 0
		goto a
	}
	d = a5
	goto ad
aI:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = cz
	aq = cA
	Q = cB
	aZ = cD
	a0 = cC
	goto aJ
aR:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = as
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	a5 = 0
	goto k
aK:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a1 = cK
	goto aL
aM:
	cM = m.G0
	ar = cM - 16
	m.G0 = ar
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a2
	cN = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+328)))
	as = cP
	at = ar
	goto aN
aO:
	m.StepsLeft = b - 1
	cR = Fn4368(m, as, ap, aq, Q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aR
	}
	a4 = cR
	goto aP
aQ:
	m.G0 = at + 16
	a5 = a4
	goto k
ae:
	a6 = d + 20
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if c5&1 == 0 {
		goto aS
	}
	x = a6
aT:
	fr = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fs
	a7 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	f = x
	y = a7
	R = base.B2i32(a7 == 0)
	goto af
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	x = c6
	goto aT
ag:
	if R != 0 {
		aw = R
		goto i
	}
	au = y & 3
	if au != 0 {
		aw = au
		goto i
	}
	av = au
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4361(m, d, y)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c9 = m.G1
	if c9 == a8 {
		B = f
		C = y
		D = i
		E = d
		F = av
		G = a8
		goto a
	}
	goto aj
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = a9
	A = base.B2i32(a9 == 0)
	goto al
am:
	if A != 0 {
		goto f
	}
	if z&3 != 0 {
		goto f
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4361(m, d, z)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		B = f
		C = z
		D = i
		E = d
		F = A
		G = 2
		goto a
	}
	goto f
ap:
	ba = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = ba
	S = base.B2i32(ba != i+24)
	goto aq
ar:
	if S != 0 {
		V = f
		aA = j
		be = S
		goto av
	}
	bb = 8
	ax = f + 24
	*(*int32)(unsafe.Add(a, uint32(f+bb))) = ax
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(j-bb)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dh
	bc = 4
	di = *(*int32)(unsafe.Add(a, uint32(j-bc)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = di
	T = *(*int32)(unsafe.Add(a, uint32(j+bc)))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = T
	if T == 0 {
		goto h
	}
	bd = T & 3
	if bd != 0 {
		goto h
	}
	U = T
	ay = bd
	az = ax
	goto as
at:
	m.StepsLeft = b - 1
	Fn4361(m, d, U)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		B = U
		C = ay
		D = az
		E = d
		F = A
		G = 3
		goto a
	}
	goto au
aw:
	dn = m.G1
	if dn == 2 {
		goto aU
	}
	aB = d
	W = aA
aV:
	du = m.G1
	if du == 2 {
		goto aW
	}
	bg = 0
aX:
	dB = m.G1
	if dB == 0 {
		goto aY
	}
	bi = V
	X = W
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
a1:
	dD = m.G1
	bj = 0
	if base.B2i32(dD == bj)|base.B2i32(bg == bj) != 0 {
		goto a2
	}
d:
	dO = m.G1
	if dO == 1 {
		B = V
		C = aA
		D = be
		E = d
		F = A
		G = 4
		goto a
	}
	goto h
aU:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bf)))
	dt = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aB = ds
	W = dt
	goto aV
a3:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aB
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = X
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	goto d
aW:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bg = dA
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(V+8))) = W
	bh = *(*int32)(unsafe.Add(a, uint32(W+4)))
	bi = base.B2i32(bh == 0)
	X = bh
	goto aZ
a0:
	if bi != 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4361(m, aB, X)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a3
	}
	goto d
y:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	I = c + 4
e:
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if Y == 0 {
		goto a4
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if d2&8220 != 0 {
		goto a5
	}
	bo = Y
a6:
	bp = bo
a7:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	Z = bp
	aa = bq & 255
	J = bq
	goto z
l:
	switch c {
	case 0:
		I = 18728596
		goto e
	default:
	case 2:
		goto a8
	case 6:
		goto a9
	}
	if c&1 != 0 {
		goto ba
	}
	bm = 18730076
bb:
	I = bm
	goto e
a9:
	I = 18728592
	goto e
a8:
	I = 18728588
	goto e
ba:
	bm = 18728524
	goto bb
a4:
	bp = 0
	goto a7
a5:
	bn = Y
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if d3&8220 != 0 {
		bn = aE
		goto bc
	}
	bo = aE
	goto a6
A:
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	ab = Z
	aF = aa
be:
	ec = m.G1
	if ec == 2 {
		goto bf
	}
	bs = 0
bg:
	ej = m.G1
	if ej == 0 {
		goto bh
	}
	aG = aF
bi:
	ek = m.G1
	bu = 0
	if base.B2i32(ek == bu)|base.B2i32(bs == bu) != 0 {
		goto bj
	}
	bv = ab
bk:
	en = m.G1
	if en == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = 1
	ex = m.G1
	if ex == by {
		ad = Z
		ae = g
		af = aa
		ag = J
		ah = by
		goto b
	}
	K = bx
	goto B
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	eb = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ab = ea
	aF = eb
	goto be
bm:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	bx = 0
	goto m
bf:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bs = ei
	goto bg
bh:
	if aF&-2 == 2 {
		goto bn
	}
	bt = 16
bo:
	aG = bt
	goto bi
bn:
	bt = 8
	goto bo
bj:
	m.StepsLeft = b - 1
	el = Fn4367(m, ab, aG, 18065712)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bm
	}
	bv = el
	goto bk
bl:
	bx = bv
	goto m
C:
	ez = *(*int32)(unsafe.Add(a, uint32(K+20)))
	k = ez
	goto D
E:
	m.StepsLeft = b - 1
	Fn8723(m, K, k, g)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ad = K
		ae = g
		af = k
		ag = J
		ah = 2
		goto b
	}
	goto F
G:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eD)
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	eF = J&768 | eE&64767
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(eF)
	goto H
J:
	bD = g
	bE = c
	goto M
K:
	bB = o + 20
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if eJ&1 == 0 {
		goto bp
	}
	ac = bB
bq:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	eM = eL | 2048
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(eM)
	bC = ac
	goto L
bp:
	eK = *(*int32)(unsafe.Add(a, uint32(bB)))
	ac = eK
	goto bq
N:
	bF = eG
	goto O
P:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(q == 3) != 0 {
		goto br
	}
bs:
	goto Q
br:
	eP = m.G1
	if eP == 2 {
		goto bt
	}
	aH = o
bu:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bv
	}
	bG = 0
bw:
	if base.B2i32(eW == 0)|base.B2i32(bG == 0) != 0 {
		goto bx
	}
by:
	e5 = m.G1
	if e5 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fg = m.G1
	if fg == 1 {
		ad = o
		ae = bD
		af = bz
		ag = bA
		ah = 3
		goto b
	}
	goto bs
bt:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	aH = eV
	goto bu
bz:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + bH
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = aH
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + bH
	goto n
bv:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bG = e3
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn6521(m, aH)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bz
	}
	goto by
R:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	m.G0 = s + 16
	m.StepsLeft = b
	return o
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ct, cu, cv, cw, cx, n, cy, cz, cA, cB, cC, cD, cE, cF, aQ int32
	var am, O, k, aR, aS, aT, r, cG, cH, cI, cJ, cK, cL, cM, t, cN int32
	var cO, aU, aV, aW, cP, aX, an, c, e, h, cQ, aY, ao, cR, cS, cT int32
	var cU, u, d, j, cV, aZ, cW, a0, cX, cY, cZ, ap, aq, a1, a2, c0 int32
	var c1, c2, c3, ar, a3, a4, c4, c5, a5, c6, x, c7, c8, a6, as, c9 int32
	var da, db, dc, dd, a7, de, df, a8, a9, dg, dh, di, dj, dk, dl, dm int32
	var ba, dn, do, bb, dp, P, Q, dq, dr, bc, R, ds, bd, dt, du, be int32
	var at, dv, dw, dx, dy, dz, dA, dB, bf, dC, dD, dE, bg, dF, l, dG int32
	var dH, bh, au, av, aw, dI, dJ, bi, dK, bj, ax, S, T, dL, bk, dM int32
	var ay, U, az, dN, dO, dP, dQ, dR, dS, dT, dU, V, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, bl, d3, d4, bm, d5, d6, d7, d8, d9, ea, bn, eb int32
	var ec, ed, ee, ef, bo, eg, bp, aA, aB, y, eh, ei, bq, br, v, bs int32
	var ej, aC, bt, ek, aD, aE, bu, bv, el, W, z, X, o, em, Y, en int32
	var eo, ep, aF, eq, er, bw, bx, aG, es, Z, A, w, by, aa, B, ab int32
	var bz, et, bA, bB, C, bC, bD, bE, eu, bF, bG, ev, bH, bI, i, ac int32
	var bJ, ew, bK, bL, D, ad, p, aH, ae, ex, bM, ey, aI, ez, aJ, eA int32
	var eB, eC, eD, eE, eF, bN, bO, af, eG, bP, bQ, bR, eH, ag, bS, eI int32
	var E, bT, bU, F, bV, bW, bX, eJ, bY, bZ, b0, b1, b2, aK, eK, b3 int32
	var b4, b5, b6, b7, eL, eM, eN, b8, b9, aL, eO, ca, cb, cc, cd, ce int32
	var eP, eQ, eR, f, cf, eS, eT, G, cg, ah, ch, ci, eU, eV, eW, H int32
	var cj, ai, ck, aM, aj, aN, aO, eX, eY, eZ, e0, e1, e2, cl, e3, e4 int32
	var ak, aP, e5, e6, e7, e8, e9, fa, fb, fc, cm, fd, fe, cn, ff, fg int32
	var fh, fi, fj, fk, fl, co, fm, fn, fo, cp, fp, cq, g, fq, I, J int32
	var K, L, N, fr, fs, ft, fu, fv, fw, q, fx, fy, fz int32
	var cr, fA, al, cs, fB int64
	s = 0
	ct = m.G1
	if ct == 2 {
		goto u
	}
	aQ = l0
	am = l1
	O = l2
	k = s
	aR = s
	aS = s
	aT = s
	r = s
v:
	cG = m.G1
	if cG == 2 {
		goto w
	}
	t = s
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	an = aQ
	c = am
	e = aR
	h = aT
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	u = an
	d = O
	j = aS
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	x = u
D:
	c7 = m.G1
	if c7|x == 0 {
		ax = x
		S = k
		T = c + 16
		goto h
	}
	c8 = m.G1
	a6 = 0
	if base.B2i32(c8 == a6)|base.B2i32(t == a6) != 0 {
		goto E
	}
	l = x
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	aw = k
H:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
	bj = c
J:
	ax = l
	S = aw
	T = bj
h:
	dL = m.G1
	if dL == 0 {
		goto K
	}
	ay = ax
	U = T
	az = S
L:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
	bp = U
N:
	aA = ay
	aB = az
	y = bp
i:
	eh = m.G1
	if eh == 0 {
		goto O
	}
	bq = aA
P:
	br = bq
	v = y
	bs = aB
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
	W = br
	z = v
	X = bs
	o = r
S:
	em = m.G1
	if em == 0 {
		goto T
	}
	Y = W
U:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(t == 3) != 0 {
		goto V
	}
	aF = z
W:
	eq = m.G1
	if eq == 0 {
		goto X
	}
	bx = Y
	aG = aF
Y:
	es = m.G1
	if es == 0 {
		goto Z
	}
	aM = bx
	aj = aG
	aN = X
	aO = o
j:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(t == 4) != 0 {
		goto aa
	}
	cq = h
ab:
	g = cq
b:
	fq = m.G1
	if fq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = cy
	am = cF
	O = cz
	k = cA
	aR = cB
	aS = cC
	aT = cD
	r = cE
	goto v
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = N
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = L
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 32
	m.StepsLeft = b
	return 0
w:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	t = cM
	goto x
y:
	cO = m.G0
	aU = cO - 16
	m.G0 = aU
	aV = 4
	aW = am + aV
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cP - aV
	aX = *(*int32)(unsafe.Add(a, uint32(O+12)))
	an = base.B2i32(aX == 0)
	c = aX
	e = aU
	h = 2
	goto z
A:
	if an != 0 {
		g = h
		goto b
	}
	if c&3 != 0 {
		g = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ao = 8
	cR = *(*int32)(unsafe.Add(a, uint32(aY+ao)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+ao)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+ao)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	u = cU&31 - 1
	d = aY
	j = cT
	goto B
C:
	switch u {
	case 0:
		goto ad
	case 1, 2:
	default:
		ay = u
		U = c
		az = k
		goto L
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if cr == 0 {
		goto ae
	}
	c3 = m.G0
	ar = c3 - 16
	m.G0 = ar
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a3 != 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	c4 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	a5 = c5
ag:
	fA = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = ar + 16
	if base.B2i32(cr == fA) == 0 {
		aM = u
		aj = c
		aN = k
		aO = r
		goto j
	}
k:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	x = base.B2i32(c6&64 == 0)
	goto D
ad:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	cW = base.B2i32(aZ&96 == 0)
	if aZ&96 == 0 {
		br = cW
		v = c
		bs = k
		goto Q
	}
	a0 = c + 12
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	aA = a0
	aB = k
	y = cX
	goto i
ae:
	cY = *(*int32)(unsafe.Add(a, _consts[11]))
	if cY != 0 {
		goto k
	}
	cZ = m.G0
	ap = 16
	aq = cZ - ap
	m.G0 = aq
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a2+ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+32)))
	m.G0 = aq + ap
	if c2 == c0 {
		goto k
	}
	aM = u
	aj = c
	aN = k
	aO = r
	goto j
af:
	a5 = a3
	goto ag
E:
	as = 0
	c9 = m.G1
	if c9 == 2 {
		goto ah
	}
	a8 = as
	a9 = as
ai:
	dg = m.G1
	if dg == 2 {
		goto aj
	}
	ba = as
ak:
	dn = m.G1
	if dn == 0 {
		goto al
	}
	P = a8
	Q = a9
am:
	dq = m.G1
	if dq == 0 {
		goto an
	}
	R = P
ao:
	ds = m.G1
	bd = 0
	if base.B2i32(ds == bd)|base.B2i32(ba == bd) != 0 {
		goto ap
	}
	be = R
aq:
	at = be
l:
	dv = m.G1
	if dv == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dF = m.G1
	if dF == 1 {
		I = x
		J = c
		K = k
		L = r
		N = 0
		goto c
	}
	l = bg
	goto F
ah:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	df = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = de
	a9 = df
	goto ai
as:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = R
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Q
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	bg = 0
	goto m
aj:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ba = dm
	goto ak
al:
	do = m.G0
	bb = do - 16
	m.G0 = bb
	dp = *(*int32)(unsafe.Add(a, _consts[28]))
	P = dp
	Q = bb
	goto am
an:
	if P == 0 {
		goto at
	}
	dr = *(*int32)(unsafe.Add(a, _consts[29]))
	if dr == 0 {
		at = P
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bc
	R = bc
	goto ao
at:
	at = 18712896
	goto l
ap:
	m.StepsLeft = b - 1
	dt = Fn8755(m, R)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto as
	}
	be = dt
	goto aq
ar:
	m.G0 = Q + 16
	bg = at
	goto m
G:
	dH = base.B2i32(l == 0)
	if l == 0 {
		av = dH
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if bh != 0 {
		av = bh
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if au != 0 {
		av = au
		goto d
	}
	ax = l
	S = au
	T = c + 16
	goto h
d:
	aw = av
	goto H
I:
	m.StepsLeft = b - 1
	dJ = Fn3287(m, c, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		I = l
		J = c
		K = aw
		L = r
		N = bi
		goto c
	}
	bj = dJ
	goto J
K:
	bk = T + 8
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	aA = bk
	aB = S
	y = dM
	goto i
M:
	dO = m.G1
	if dO == 2 {
		goto au
	}
	V = U
av:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aw
	}
	bl = 0
ax:
	if base.B2i32(dV == 0)|base.B2i32(bl == 0) != 0 {
		goto ay
	}
	bm = V
az:
	d5 = m.G1
	if d5 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eg = m.G1
	if eg == 1 {
		I = ay
		J = U
		K = az
		L = r
		N = 2
		goto c
	}
	bp = bo
	goto N
au:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	V = dU
	goto av
aB:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bn
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = V
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bn
	bo = 0
	goto n
aw:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bl = d2
	goto ax
ay:
	m.StepsLeft = b - 1
	d3 = Fn8369(m, V)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aB
	}
	bm = d3
	goto az
aA:
	bo = bm
	goto n
O:
	ei = base.B2i32(y == 0)
	if y == 0 {
		g = h
		goto b
	}
	bq = ei
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10
	if v&3 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC&31 != 26 {
		goto e
	}
	if aC&127002 == 53274 {
		goto e
	}
	if aC&131072 != 0 {
		goto aC
	}
	bt = 1610612736
aD:
	aD = bt
aE:
	al = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(al)
	aE = base.I32_wrap_i64(int64(uint64(al)>>32)) & 524287
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	bu = v + 12
	bv = aD & -2079850497
	if aE == bv {
		goto aF
	}
	W = base.B2i32(aD&67108864 == 0)
	z = bu
	X = aE
	o = bv
	goto S
e:
	ek = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aD = ek
	goto aE
aC:
	bt = 1879048193
	goto aD
aF:
	cs = 255
	if al&cs == cs {
		g = h
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(bu+base.I32_wrap_i64(al)&255<<2)))
	g = el
	goto b
T:
	if W != 0 {
		bx = W
		aG = z
		goto Y
	}
	Y = e + 12
	goto U
V:
	m.StepsLeft = b - 1
	eo = Fn7354(m, z, j, Y)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		I = Y
		J = z
		K = X
		L = o
		N = 3
		goto c
	}
	aF = eo
	goto W
X:
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aF != 0 {
		goto aG
	}
	bw = 2
aH:
	g = bw
	goto b
aG:
	bw = er
	goto aH
Z:
	Z = e + 4
	A = e + 8
	w = 0
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if by == 524287 {
		goto aI
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bH = 524287
	bI = 20
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = i + o&bH*bI
	bJ = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if bJ != 0 {
		goto aJ
	}
	bL = 2147483647
aK:
	if 174 < uint32(j) {
		goto aL
	}
	D = j
aM:
	ad = by&bH*bI + i
	p = ac
	aH = bL
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if uint32(ev&255) < uint32(ae) {
		goto aO
	}
	af = p
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(af+8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	if bJ != 0 {
		goto aQ
	}
	bP = af
aR:
	if eG != 0 {
		goto aS
	}
	bQ = bP
aT:
	bR = 20
	eH = base.I32_div_s(bQ-i, bR)
	ag = i + eH&524287*bR
	bS = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if bS == 0 {
		goto o
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if uint32(eI) < 10 {
		goto o
	}
	E = 0
	bT = *(*int32)(unsafe.Add(a, _consts[70]))
	bU = bT + bS<<4 - 16
	if bU == E {
		f = E
		goto a
	}
	F = bU
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if D != bV {
		goto aV
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	b6 = i + eJ&524287*20
aW:
	b7 = 20
	eL = base.I32_div_s(b6-i, b7)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(i+eL&524287*b7+16))))
	eN = eM - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eN)
f:
	f = 1
a:
	if f != 0 {
		goto aX
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eV&64 != 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = base.I64_extend_i32_u(o)<<32 | 255
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	H = eW
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = H | 262144
	if cj == H {
		g = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if H == ai {
		goto a0
	}
	ck = ai
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ai != H {
		H = ai
		goto aZ
	}
	g = h
	goto b
p:
	ce = 20
	eP = base.I32_div_s(cd-B, ce)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+eP&524287*ce+16))))
	eR = eQ - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eR)
	goto f
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if b8 == 524287 {
		f = w
		goto a
	}
	b9 = b8
	aL = ab
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if eO == aa {
		cd = aL
		goto p
	}
	ca = 524287
	cb = B + b9&ca*20
	cc = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	if cc != ca {
		b9 = cc
		aL = cb
		goto a2
	}
	f = w
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	if 174 < uint32(j) {
		goto a3
	}
	aa = j
a4:
	B = *(*int32)(unsafe.Add(a, _consts[67]))
	ab = B + o&524287*20
	bz = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bz == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if uint32(et) < 10 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[70]))
	bB = bA + bz<<4 - 16
	if bB == 0 {
		f = w
		goto a
	}
	C = bB
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa != bC {
		goto a6
	}
	eu = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cd = B + eu&524287*20
	goto p
a3:
	aa = int32(uint32(j) >> 4)
	goto a4
a7:
	f = w
	goto a
r:
	bG = bA + bF<<4 - 16
	if bG != 0 {
		C = bG
		goto a5
	}
	goto a7
a6:
	if uint32(aa) < uint32(bC) {
		goto a8
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if bE != 0 {
		bF = bE
		goto r
	}
	f = w
	goto a
a8:
	bD = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if bD == 0 {
		f = w
		goto a
	}
	bF = bD
	goto r
aJ:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if 9 < uint32(ew) {
		goto a9
	}
	bK = 2147483647
ba:
	bL = bK
	goto aK
a9:
	bK = 2
	goto ba
aL:
	D = int32(uint32(j) >> 4)
	goto aM
aO:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if uint32(ae) < uint32(ex) {
		goto bb
	}
	aJ = ad
bc:
	if aJ == p {
		goto bd
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if D == eB {
		goto be
	}
	eF = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bN = i + eF&524287*20
	bO = 1
	if bO < aH {
		ad = aJ
		p = bN
		aH = aH - bO
		goto aN
	}
	af = bN
	goto aP
bb:
	bM = ad
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	aI = i + ey&524287*20
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if uint32(ae) < uint32(ez) {
		bM = aI
		goto bf
	}
	aJ = aI
	goto bc
bd:
	eA = base.I32_div_s(p-i, int32(20))
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	goto f
be:
	eC = ae - 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, _consts[67]))
	eE = base.I32_div_s(p-eD, int32(20))
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	goto f
o:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if b1 == 524287 {
		f = b0
		goto a
	}
	b2 = b1
	aK = ag
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if eK == D {
		b6 = aK
		goto aW
	}
	b3 = 524287
	b4 = i + b2&b3*20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if b5 != b3 {
		b2 = b5
		aK = b4
		goto bg
	}
	f = b0
	goto a
aQ:
	bP = ac
	goto aR
aS:
	bQ = af
	goto aT
bh:
	f = E
	goto a
s:
	bZ = bT + bY<<4 - 16
	if bZ != 0 {
		F = bZ
		goto aU
	}
	goto bh
aV:
	if uint32(D) < uint32(bV) {
		goto bi
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if bX != 0 {
		bY = bX
		goto s
	}
	f = E
	goto a
bi:
	bW = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if bW == 0 {
		f = E
		goto a
	}
	bY = bW
	goto s
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == cf {
		goto g
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eS&64 != 0 {
		goto bj
	}
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = fB | base.I64_extend_i32_u(cf)<<32
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	G = eT
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = G | 262144
	if cg == G {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == G {
		goto bl
	}
	ch = ah
bm:
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if G != ah {
		G = ah
		goto bk
	}
g:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci == 255 {
		g = h
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aG+ci<<2)))
	g = eU
	goto b
bj:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = -1
	goto g
bl:
	ch = cg
	goto bm
aY:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = -1
	g = h
	goto b
a0:
	ck = cj
	goto a1
aa:
	eY = m.G1
	if eY == 2 {
		goto bn
	}
	ak = aj
	aP = j
bo:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bp
	}
	cm = 0
bq:
	if base.B2i32(e5 == 0)|base.B2i32(cm == 0) != 0 {
		goto br
	}
	cn = ak
bs:
	ff = m.G1
	if ff == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fp = m.G1
	if fp == 1 {
		I = aM
		J = aj
		K = aN
		L = aO
		N = 4
		goto c
	}
	cq = cp
	goto ab
bn:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ak = e3
	aP = e4
	goto bo
bu:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ak
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aP
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	cp = 0
	goto t
bp:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cm = fc
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn8376(m, ak, aP, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bu
	}
	cn = fd
	goto bs
bt:
	cp = cn
	goto t
ac:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, cB, cC, cD, cE, cF, A, cG, cH, cI, cJ, cK, cL, cM, cN, b int32
	var aT, d, bq, br, B, aU, F, cO, cP, cQ, cR, cS, cT, cU, h, cV int32
	var bs, Y, Z, I, i, cW, bt, cX, cY, f, cZ, aa, c0, c1, aV, c2 int32
	var bu, aW, c3, aX, c4, c5, c6, c7, c8, bv, c9, da, bw, bx, db, dc int32
	var dd, de, df, dg, dh, by, di, dj, bz, dk, ab, ac, dl, dm, bA, ad int32
	var dn, bB, do, dp, bC, aY, dq, dr, ds, dt, du, dv, dw, bD, dx, dy int32
	var dz, bE, bF, dA, z, dB, dC, dD, dE, bG, J, ae, dF, af, dG, dH int32
	var ag, O, P, dI, dJ, dK, ah, dL, bH, dM, bI, bJ, K, ai, aj, ak int32
	var dN, bK, bL, bM, bN, C, t, aZ, al, dO, dP, am, e, dQ, bO, dR int32
	var dS, G, dT, dU, dV, an, ao, dW, dX, dY, Q, dZ, bP, bQ, g, bR int32
	var d0, R, d1, ap, a0, S, a1, d2, bS, d3, T, aq, d4, bT, d5, d6 int32
	var d7, bU, ar, D, d8, d9, as, ea, at, eb, U, ec, ed, ee, ef, eg int32
	var au, eh, ei, ej, ek, av, bV, bW, bX, el, em, en, eo, ep, eq, er int32
	var bY, es, et, a2, bZ, b0, b1, b2, b3, eu, aw, ev, b4, ax, b5, ay int32
	var ew, b6, ex, b7, b8, b9, ca, cb, ey, a3, a4, ez, cc, eA, eB, eC int32
	var eD, eE, eF, eG, eH, az, eI, eJ, eK, eL, cd, eM, eN, a5, eO, a6 int32
	var aA, eP, ce, cf, cg, V, W, X, eQ, eR, eS, ch, ci, aB, eT, eU int32
	var a7, eV, cj, eW, a8, aC, a9, eX, eY, aD, aE, aF, aG, aH, eZ, aI int32
	var ck, ba, bb, bc, bd, e0, e1, aJ, e2, be, e3, e4, e5, e6, e7, aK int32
	var e8, e9, fa, fb, L, bf, cl, cm, fc, fd, fe, ff, fg, fh, fi, bg int32
	var fj, fk, cn, co, aL, bh, fl, cp, fm, fn, bi, fo, cq, fp, fq, cr int32
	var cs, fr, fs, ft, fu, fv, fw, aM, fx, fy, fz, fA, fB, j, u, v int32
	var w, x, y, fC, bj, fD, fE, fF, fG, fH, aN, fI, fJ, fK, fL, N int32
	var aO, bk, ct, fM, fN, fO, fP, fQ, fR, fS, bl, fT, bm, fU, aP, aQ int32
	var cu, fV, cv, fW, aR, bn, fX, cw, fY, fZ, bo, f0, f1, bp, f2, cx int32
	var f3, f4, cy, cz, cA, f5, f6, f7, f8, f9, ga, aS, gb, gc, gd, ge int32
	var gf, k, l, n, o, p, q, r, s, gg, gh, gi, gj, gk, gl, E int32
	var gm, gn, gp int32
	H = 0
	cB = m.G1
	if cB == 2 {
		goto q
	}
	b = l0
	aT = l1
	d = l2
	bq = H
	br = H
	B = H
	aU = H
	F = H
r:
	cO = m.G1
	if cO == 2 {
		goto s
	}
	h = H
t:
	cV = m.G1
	if cV == 0 {
		goto u
	}
	Z = aT
	I = bq
	i = br
v:
	cW = m.G1
	bt = 0
	if base.B2i32(cW == bt)|base.B2i32(h == bt) != 0 {
		goto w
	}
	f = aU
x:
	cZ = m.G1
	if cZ != 0 {
		goto y
	}
	aa = base.B2i32(f == 0)
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	aV = aa
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	aW = aV
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	z = I
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	J = aW
	ae = F
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	ag = z
	O = B
	P = ae
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	ah = ag
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	bI = J
	bJ = ah
N:
	K = bI
	ai = bJ
	aj = O
	ak = P
c:
	dN = m.G1
	if dN != 0 {
		goto O
	}
	bK = b + 16
	if K != 0 {
		goto P
	}
	bL = bK
Q:
	bM = bK
	bN = bL
R:
	C = bM
	t = aj
	aZ = ak
	al = bN
f:
	dO = m.G1
	if dO == 0 {
		goto S
	}
	am = al
	e = aZ
T:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	G = am
V:
	dT = m.G1
	if dT == 0 {
		goto W
	}
	an = G
	ao = C
X:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	Q = an
Z:
	dZ = m.G1
	if dZ == 0 {
		goto aa
	}
	bQ = ao
ab:
	g = Q
	bR = bQ
ac:
	d0 = m.G1
	if d0 == 0 {
		goto ad
	}
	T = bR
	aq = t
ae:
	d4 = m.G1
	if T != 0 {
		goto af
	}
	bT = 1
ag:
	if bT == 0 {
		aD = b
		aE = g
		aF = d
		aG = T
		aH = aq
		goto d
	}
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
ai:
	d7 = m.G1
	if d7 == 0 {
		goto aj
	}
	ar = T
	D = aq
ak:
	d8 = m.G1
	if d8 == 0 {
		goto al
	}
	as = ar
am:
	ea = m.G1
	if ea == 0 {
		goto an
	}
	at = as
ao:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	cd = at
ar:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	V = g
	W = d
	X = cd
at:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 7) != 0 {
		goto au
	}
av:
	eS = m.G1
	if eS == 0 {
		goto aw
	}
	a8 = V
	aC = W
	a9 = X
ax:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 8) != 0 {
		goto ay
	}
az:
	aD = b
	aE = a8
	aF = aC
	aG = a9
	aH = D
d:
	eZ = m.G1
	if eZ == 0 {
		goto aA
	}
	aI = aD
	ck = aE
	ba = aF
	bb = aG
	bc = aH
	bd = e
aB:
	e0 = m.G1
	if e0 == 0 {
		goto aC
	}
	aJ = ck
aD:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 9) != 0 {
		goto aE
	}
aF:
	fB = m.G1
	if fB == 0 {
		goto aG
	}
	j = aI
	u = aJ
	v = ba
	w = bb
	x = bc
	y = bd
b:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 10) != 0 {
		goto aH
	}
aI:
	gf = m.G1
	if gf == 0 {
		goto aJ
	}
	m.StepsLeft = c
	return
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 32
	cF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b = cG
	aT = cN
	d = cH
	bq = cI
	br = cJ
	B = cK
	aU = cL
	F = cM
	goto r
a:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = s
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 32
	m.StepsLeft = c
	return
s:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	h = cU
	goto t
u:
	bs = m.G0
	Y = bs - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aT
	Z = Y + 4
	I = bs
	i = Y
	goto v
w:
	m.StepsLeft = c - 1
	cX = Fn7847(m, Z)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = b
		l = Z
		n = d
		o = I
		p = B
		q = aU
		r = F
		s = 0
		goto a
	}
	f = cX
	goto x
y:
	aa = Z
	goto z
A:
	if aa != 0 {
		aI = b
		ck = aa
		ba = d
		bb = I
		bc = B
		bd = F
		goto aB
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aV = base.B2i32(c1&1 == 0)
	goto B
C:
	if aV == 0 {
		goto aK
	}
aL:
	C = I
	t = B
	aZ = F
	al = b + 16
	goto f
aM:
	aW = bu
	goto D
aK:
	bu = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if bu != 0 {
		goto aM
	}
	goto aL
E:
	aX = 0
	c4 = m.G1
	if c4 == 2 {
		goto aN
	}
	bw = aX
	bx = aX
aO:
	db = m.G1
	if db == 2 {
		goto aP
	}
	by = aX
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
	ab = bw
	ac = bx
aS:
	dl = m.G1
	if dl == 0 {
		goto aT
	}
	ad = ab
aU:
	dn = m.G1
	bB = 0
	if base.B2i32(dn == bB)|base.B2i32(by == bB) != 0 {
		goto aV
	}
	bC = ad
aW:
	aY = bC
g:
	dq = m.G1
	if dq == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bF = 1
	dA = m.G1
	if dA == bF {
		k = b
		l = aW
		n = d
		o = I
		p = B
		q = f
		r = F
		s = bF
		goto a
	}
	z = bE
	goto F
aN:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	da = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = c9
	bx = da
	goto aO
aY:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ad
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ac
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	bE = 0
	goto h
aP:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	by = dh
	goto aQ
aR:
	dj = m.G0
	bz = dj - 16
	m.G0 = bz
	dk = *(*int32)(unsafe.Add(a, _consts[28]))
	ab = dk
	ac = bz
	goto aS
aT:
	if ab == 0 {
		goto aZ
	}
	dm = *(*int32)(unsafe.Add(a, _consts[29]))
	if dm == 0 {
		aY = ab
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bA
	ad = bA
	goto aU
aZ:
	aY = 18712896
	goto g
aV:
	m.StepsLeft = c - 1
	do = Fn8755(m, ad)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aY
	}
	bC = do
	goto aW
aX:
	m.G0 = ac + 16
	bE = aY
	goto h
G:
	if z == 0 {
		goto i
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if dC != 0 {
		goto i
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if dD == 0 {
		C = z
		t = B
		aZ = F
		al = b + 16
		goto f
	}
i:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bG = 0
	J = bG
	ae = base.B2i32(dE&1 == bG)
	goto H
I:
	if ae != 0 {
		K = J
		ai = z
		aj = B
		ak = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+96)))
	dG = base.B2i32(af == 0)
	if af == 0 {
		K = J
		ai = z
		aj = dG
		ak = af
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = dH
	O = i + 12
	P = af
	goto J
K:
	m.StepsLeft = c - 1
	dJ = Fn7354(m, P, ag, O)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = b
		l = J
		n = d
		o = ag
		p = O
		q = f
		r = P
		s = 2
		goto a
	}
	ah = dJ
	goto L
M:
	bH = base.B2i32(ah == 0)
	if ah == 0 {
		K = J
		ai = bH
		aj = O
		ak = P
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = dM
	bJ = bH
	goto N
O:
	bM = ai
	bN = K
	goto R
P:
	bL = K
	goto Q
S:
	dP = *(*int32)(unsafe.Add(a, uint32(al+44)))
	am = i + 12
	e = dP
	goto T
U:
	bO = 1
	m.StepsLeft = c - 1
	dR = Fn8560(m, e, f, am, bO)
	a = m.M
	c = m.StepsLeft
	dS = m.G1
	if dS == bO {
		k = b
		l = am
		n = d
		o = C
		p = t
		q = f
		r = e
		s = 3
		goto a
	}
	G = dR
	goto V
W:
	if G != 0 {
		g = G
		bR = C
		goto ac
	}
	if b == 0 {
		j = b
		u = G
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	if b&3 != 0 {
		j = b
		u = G
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)))
	if dU&31 != 3 {
		j = b
		u = G
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, _consts[71]))
	an = dV
	ao = i + 12
	goto X
Y:
	m.StepsLeft = c - 1
	dX = Fn8560(m, an, f, ao, 0)
	a = m.M
	c = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		k = b
		l = an
		n = d
		o = ao
		p = t
		q = f
		r = e
		s = 4
		goto a
	}
	Q = dX
	goto Z
aa:
	bP = base.B2i32(Q == 0)
	if Q == 0 {
		j = b
		u = Q
		v = d
		w = bP
		x = t
		y = e
		goto b
	}
	bQ = bP
	goto ab
ad:
	R = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if R == 0 {
		j = b
		u = g
		v = d
		w = R
		x = t
		y = e
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ap = d1&15 - 7
	switch ap {
	case 0:
		j = b
		u = g
		v = d
		w = R
		x = ap
		y = e
		goto b
	default:
		bS = ap
	case 4:
		goto a0
	}
a1:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	T = base.B2i32(int32(uint32(d3)>>18)&3 == d)
	aq = bS
	goto ae
a0:
	a0 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if a0 == 0 {
		j = b
		u = g
		v = d
		w = a0
		x = ap
		y = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = base.B2i32(S == 0)
	if S == 0 {
		j = b
		u = g
		v = d
		w = S
		x = a1
		y = e
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d2&15 == 7 {
		j = b
		u = g
		v = d
		w = S
		x = a1
		y = e
		goto b
	}
	bS = a1
	goto a1
af:
	bT = d4
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn8593(m, g, b, 0)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = b
		l = g
		n = d
		o = T
		p = aq
		q = f
		r = e
		s = 5
		goto a
	}
	goto ai
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = bU
	D = base.B2i32(bU == b)
	goto ak
al:
	if base.B2i32(D == 0)&base.B2i32(ar != e) != 0 {
		a8 = g
		aC = d
		a9 = ar
		goto ax
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[11]))
	as = d9
	goto am
an:
	if as != 0 {
		cd = as
		goto ar
	}
	at = i + 8
	goto ao
ap:
	U = 0
	ec = m.G1
	if ec == 2 {
		goto a2
	}
	av = at
	bV = U
	bW = U
	bX = U
a3:
	el = m.G1
	if el == 2 {
		goto a4
	}
	bY = U
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
	b4 = U
	ax = bV
	b5 = bW
	ay = bX
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	a4 = b5
a9:
	ez = m.G1
	cc = 0
	if base.B2i32(ez == cc)|base.B2i32(bY == cc) != 0 {
		goto ba
	}
j:
	eB = m.G1
	if eB == 0 {
		goto bb
	}
k:
	eL = m.G1
	if eL == 1 {
		k = b
		l = g
		n = d
		o = at
		p = D
		q = f
		r = e
		s = 6
		goto a
	}
	goto aq
a2:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = eh
	bV = ek
	bW = ei
	bX = ej
	goto a3
bc:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(az))) = av
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	goto k
a4:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bY = er
	goto a5
a6:
	et = m.G0
	a2 = et - 16
	m.G0 = a2
	bZ = *(*int32)(unsafe.Add(a, _consts[14]))
	b0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b0 != 0 {
		aw = b0
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b1
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b1+28)))
	if b3 == b2 {
		aw = b2
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	aw = eu
l:
	ev = *(*int32)(unsafe.Add(a, uint32(bZ+44)))
	b4 = base.B2i32(aw != ev)
	ax = a2
	b5 = aw
	ay = bZ
	goto a7
a8:
	if b4 == 0 {
		goto bd
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b8 != 0 {
		a3 = b8
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b9
	ca = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	if cb == ca {
		a3 = ca
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	a3 = ey
m:
	a4 = a3
	goto a9
bd:
	b6 = ay + 48
	ex = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = ex + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	*(*int32)(unsafe.Add(a, uint32(av))) = b7
	goto j
ba:
	m.StepsLeft = c - 1
	Fn8976(m, a4, ay, av)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bc
	}
	goto j
bb:
	m.G0 = ax + 16
	goto k
as:
	eN = *(*int32)(unsafe.Add(a, _consts[11]))
	if eN == 0 {
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if eO&15 == 11 {
		goto be
	}
	aA = g
bf:
	eP = *(*int32)(unsafe.Add(a, uint32(aA)))
	ce = eP&-786433 | d<<18
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	cf = aA
	cg = ce
bg:
	V = cf
	W = cg
	X = a5
	goto at
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if a6 == 0 {
		cf = a6
		cg = d
		goto bg
	}
	aA = a6
	goto bf
au:
	m.StepsLeft = c - 1
	Fn8554(m, b, f)
	a = m.M
	c = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		k = b
		l = V
		n = W
		o = X
		p = D
		q = f
		r = e
		s = 7
		goto a
	}
	goto av
aw:
	ch = *(*int32)(unsafe.Add(a, _consts[11]))
	if ch != 0 {
		aD = ch
		aE = V
		aF = W
		aG = X
		aH = D
		goto d
	}
	ci = i + 8
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	eT = *(*int32)(unsafe.Add(a, uint32(aB+184)))
	eU = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	if eT == eU {
	}
	a7 = aB + 48
	eV = *(*int32)(unsafe.Add(a, uint32(a7)))
	cj = eV - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cj
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	eW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eW == 0 {
		goto bh
	}
bi:
	aD = ci
	aE = V
	aF = W
	aG = X
	aH = D
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(aB+44))) = 0
	goto bi
ay:
	m.StepsLeft = c - 1
	Fn8574(m, b, f, 5, 0, aC)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = b
		l = a8
		n = aC
		o = a9
		p = D
		q = f
		r = e
		s = 8
		goto a
	}
	goto az
aA:
	m.G0 = i + 16
	m.StepsLeft = c
	return
aC:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = e1
	goto aD
aE:
	be = 0
	e3 = m.G1
	if e3 == 2 {
		goto bj
	}
	L = aI
	bf = aJ
	cl = be
	cm = be
bk:
	fc = m.G1
	if fc == 2 {
		goto bl
	}
	bg = be
bm:
	fj = m.G1
	if fj == 0 {
		goto bn
	}
	aL = cl
	bh = cm
bo:
	fl = m.G1
	cp = 0
	if base.B2i32(fl == cp)|base.B2i32(bg == cp) != 0 {
		goto bp
	}
	bi = aL
bq:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(bg == 1) != 0 {
		goto br
	}
bs:
	fq = m.G1
	if fq == 0 {
		goto bt
	}
bu:
	fA = m.G1
	if fA == 1 {
		k = aI
		l = aJ
		n = ba
		o = bb
		p = bc
		q = f
		r = bd
		s = 9
		goto a
	}
	goto aF
bj:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	L = e8
	bf = fb
	cl = e9
	cm = fa
	goto bk
n:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cs
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bh
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto bu
bl:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bg = fi
	goto bm
bn:
	if L == 0 {
		goto e
	}
	if L&3 != 0 {
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	if fk&31 != 3 {
		goto e
	}
	cn = 41
	co = 16974540
bv:
	aL = co
	bh = cn
	goto bo
e:
	cn = 40
	co = 16974352
	goto bv
bp:
	m.StepsLeft = c - 1
	fm = Fn7426(m, aL, bh)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cr = aL
		cs = 0
		goto n
	}
	bi = fm
	goto bq
br:
	m.StepsLeft = c - 1
	Fn4015(m, bi, L, bf)
	a = m.M
	c = m.StepsLeft
	cq = 1
	fp = m.G1
	if fp == cq {
		cr = bi
		cs = cq
		goto n
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bj = 0
	fD = m.G1
	if fD == 2 {
		goto bw
	}
	N = j
	aO = f
	bk = bj
	ct = bj
bx:
	fM = m.G1
	if fM == 2 {
		goto by
	}
	bl = bj
bz:
	fT = m.G1
	if fT == 0 {
		goto bA
	}
	aR = bk
	bn = ct
bB:
	fX = m.G1
	cw = 0
	if base.B2i32(fX == cw)|base.B2i32(bl == cw) != 0 {
		goto bC
	}
	bo = aR
bD:
	f0 = m.G1
	if f0 == 0 {
		goto bE
	}
	bp = aO
bF:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bl == 1) != 0 {
		goto bG
	}
bH:
	f4 = m.G1
	if f4 == 0 {
		goto bI
	}
bJ:
	ge = m.G1
	if ge == 1 {
		k = j
		l = u
		n = v
		o = w
		p = x
		q = f
		r = y
		s = 10
		goto a
	}
	goto aI
bw:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(aN)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	N = fI
	aO = fL
	bk = fJ
	ct = fK
	goto bx
o:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = cA
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bn
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 16
	goto bJ
by:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bl = fS
	goto bz
bA:
	bm = 0
	if N == bm {
		aP = bm
		goto p
	}
	if N&3 != 0 {
		aP = bm
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(N)))
	aP = base.B2i32(fU&31 == 3)
p:
	aQ = bk << 2 & 12
	if aP != 0 {
		goto bK
	}
	cu = aQ + 17958836
bL:
	fV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if aP != 0 {
		goto bM
	}
	cv = aQ + 17958804
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(cv)))
	aR = fW
	bn = fV
	goto bB
bK:
	cu = aQ + 17958852
	goto bL
bM:
	cv = aQ + 17958820
	goto bN
bC:
	m.StepsLeft = c - 1
	fY = Fn7426(m, bn, aR)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cy = aO
		cz = aR
		cA = 0
		goto o
	}
	bo = fY
	goto bD
bE:
	m.StepsLeft = c - 1
	f1 = Fn3904(m, aO)
	a = m.M
	c = m.StepsLeft
	bp = f1
	goto bF
bG:
	m.StepsLeft = c - 1
	Fn4015(m, bo, N, bp)
	a = m.M
	c = m.StepsLeft
	cx = 1
	f3 = m.G1
	if f3 == cx {
		cy = bp
		cz = bo
		cA = cx
		goto o
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, aJ, aK, aL, aM, j, aN, aO, aP, aQ, aR, aS, aT, E, l int32
	var v, w, I, x, J, aU, aV, aW, aX, aY, aZ, a0, F, a1, K, p int32
	var y, a2, L, z, q, a3, A, N, O, P, r, Q, a4, R, a5, S int32
	var T, G, U, V, a6, W, X, s, t, g, a7, a8, h, a9, Y, ba int32
	var Z, aa, bb, bc, ab, ac, u, B, bd, ad, be, bf, c, ae, bg, i int32
	var bh, af, C, bi, bj, bk, ag, f, d, e, bl, D, ah, ai, aj, ak int32
	var al, am, an, ao, bm, ap, aq, ar, as, at, au, bn, av, bo, bp, bq int32
	var br, bs, bt, bu, aw, bv, bw, bx, by, bz, bA, bB, ax, bC, bD, n int32
	var H, bE, ay, bF, bG, bH, bI, bJ, bK, bL, bM, az, bN, bO, bP, bQ int32
	var bR, aA, bS, bT, aB, aC, aD, aE, aF, aG, aH, bU, bV, bW, bX, bY int32
	var bZ, k, b0, b1, b2 int32
	_ = bF
	o = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	E = l0
	l = l1
	v = l2
	w = o
	I = o
	x = o
	J = o
d:
	aU = m.G1
	if aU == 2 {
		goto e
	}
	F = o
f:
	a1 = m.G1
	if a1 == 0 {
		goto g
	}
	p = I
	y = J
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	z = v
	q = y
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	A = w
	N = p
l:
	O = l
	P = z
	r = N
	Q = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	S = O
	T = P
o:
	G = S
	U = T
	V = Q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	s = G
	t = U
	g = V
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	u = s
	B = t
t:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(F == ad) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		f = u
		d = B
		e = g
		goto a
	}
	c = u
	ae = B
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	f = c
	d = ae
	e = g
a:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	ai = f
	aj = r
z:
	ak = ai
	al = d
	am = A
	an = aj
	ao = e
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	ap = ak
	aq = al
	ar = am
	as = an
	at = ao
	au = q
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(F == 1) != 0 {
		goto D
	}
E:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	m.StepsLeft = b
	return
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	E = aN
	l = aO
	v = aP
	w = aT
	I = aQ
	x = aR
	J = aS
	goto d
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aH
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aD
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = a0
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(l+16)))
	p = K
	y = base.B2i32(K == 0)
	goto h
i:
	if y != 0 {
		ap = l
		aq = v
		ar = w
		as = p
		at = x
		au = y
		goto C
	}
	L = p - v
	z = base.B2i32(L == 0)
	q = L
	goto j
k:
	if z != 0 {
		ak = l
		al = z
		am = w
		an = p
		ao = x
		goto A
	}
	A = l + 20
	N = 0
	goto l
n:
	R = r << 2
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	S = R + a5
	T = R
	goto o
q:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	s = W
	t = X
	g = base.B2i32(X == 11)
	goto r
s:
	if g != 0 {
		c = s
		ae = t
		goto w
	}
	a8 = base.B2i32(t != 117)
	if t != 117 {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a9 = base.B2i32(h == 0)
	if h == 0 {
		f = h
		d = a9
		e = g
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ba = base.B2i32(Y != 141)
	if Y != 141 {
		f = h
		d = ba
		e = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aa = base.B2i32(Z != 1)
	if Z != 1 {
		f = h
		d = aa
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = aa
	ac = bc
H:
	u = ac
	B = ab
	goto t
G:
	ab = a8
	ac = s
	goto H
u:
	m.StepsLeft = b - 1
	Fn9260(m, E, u)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aB = u
		aC = B
		aD = A
		aE = r
		aF = g
		aG = q
		aH = 0
		goto b
	}
	goto v
x:
	i = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bh = base.B2i32(i == 0)
	if i == 0 {
		f = c
		d = i
		e = bh
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if af != 0 {
		f = c
		d = i
		e = af
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if C != 0 {
		f = c
		d = i
		e = C
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bi != 0 {
		f = c
		d = i
		e = C
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+20)))
	bk = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ag = bk << 2
	G = bj + ag - 4
	U = ag
	V = C
	goto p
y:
	D = r + 1
	ah = base.B2i32(q != D)
	if q != D {
		O = ah
		P = d
		r = D
		Q = e
		goto m
	}
	ai = ah
	aj = D
	goto z
B:
	m.StepsLeft = b
	return
D:
	av = 0
	bo = m.G1
	if bo == 2 {
		goto I
	}
	aw = av
J:
	bv = m.G1
	if bv == 2 {
		goto K
	}
	ax = av
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	H = aw
N:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(ax == ay) != 0 {
		goto O
	}
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	aA = 1
	bS = m.G1
	if bS == aA {
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = au
		aH = aA
		goto b
	}
	goto E
I:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aw = bu
	goto J
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + az
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + az
	goto R
K:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ax = bB
	goto L
M:
	bD = m.G0
	n = bD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1486
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16853853
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(n))) = 16948634
	H = n
	goto N
O:
	m.StepsLeft = b - 1
	bF = Fn9710(m, 18698112, 17008085, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bm, bn, bo, bp, bq, l, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var B, U, aL, aM, aN, aO, as, V, W, bA, bB, bC, bD, bE, bF, bG int32
	var x, bH, bI, aP, aQ, aR, at, C, e, c, bJ, aS, bK, au, bL, bM int32
	var X, Y, Z, bN, aT, bO, bP, aa, av, aU, bQ, aV, ab, t, bR, aw int32
	var bS, bT, ac, ad, ae, bU, aW, bV, bW, y, f, aX, bX, aY, z, d int32
	var D, bY, ax, E, af, u, w, n, F, G, v, ag, H, aZ, h, i int32
	var j, k, g, a0, a1, a2, a3, ay, I, az, J, a4, a5, ah, a6, a7 int32
	var aA, aB, bZ, b0, ai, aj, ak, aC, b1, b2, b3, aD, a8, a9, aE, b4 int32
	var aF, b5, b6, al, am, an, b7, b8, b9, ba, bb, bc, aG, ca, bd, aH int32
	var aI, ao, be, bf, bg, bh, ap, cb, aJ, cc, cd, aK, aq, ar, ce, cf int32
	var cg, bi, bj, bk, ch, bl, o, p, q, ci, A, cj, K, L, N, O int32
	var P, Q, R, S, T, ck, cl, cm, cn, co, cp, r, cq, cr, cs int32
	s = 0
	bm = m.G1
	if bm == 2 {
		goto f
	}
	B = l0
	U = l1
	aL = s
	aM = s
	aN = s
	aO = s
	as = s
	V = s
	W = s
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	x = s
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	at = aL
	C = aM
	e = aN
	c = aO
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	X = B
	Y = U
	Z = at
m:
	bN = m.G1
	aT = 0
	if base.B2i32(bN == aT)|base.B2i32(x == aT) != 0 {
		goto n
	}
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	aa = X
	av = Y
	aU = Z
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	ab = aU
	t = as
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	ac = aa
	ad = av
	ae = ab
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	y = ac
	f = ad
	aX = ae
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	z = aX
	d = V
	D = W
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	ai = y
	aj = f
	ak = z
	aC = c
C:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 2) != 0 {
		goto D
	}
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	aD = ai
	a8 = aj
	a9 = ak
	aE = aC
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	al = aD
	am = a8
	an = a9
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(x == 3) != 0 {
		goto J
	}
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	ba = al
	bb = am
	bc = an
	aG = aE
M:
	ca = m.G1
	if ca != 0 {
		goto N
	}
	bd = aG + d
O:
	aH = ba
	aI = bb
	ao = bc
	be = e
	bf = aG
	bg = t
	bh = D
	ap = bd
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	aK = aH
	aq = aI
	ar = ao
R:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(x == 4) != 0 {
		goto S
	}
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	bi = aq
	bj = ar
	bk = ap
V:
	ch = m.G1
	if ch != 0 {
		goto W
	}
	bl = 10
X:
	o = bi
	p = bl
	q = bk
b:
	ci = m.G1
	if ci == 0 {
		goto Y
	}
Z:
	A = p
c:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
	bq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+24))
	by = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+32))
	B = br
	U = bs
	aL = bt
	aM = bz
	aN = bu
	aO = bv
	as = bw
	V = bx
	W = by
	goto g
d:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = T
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = C
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 36
	m.StepsLeft = b
	return 0
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	x = bG
	goto i
j:
	bI = m.G0
	aP = bI - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	at = base.B2i32(aQ == aR)
	C = aP
	e = aQ
	c = aR
	goto k
l:
	if at == 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	bL = *(*int32)(unsafe.Add(a, uint32(au+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(au+24)))
	X = au
	Y = bL
	Z = bM
	goto m
ab:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bK = base.B2i32(aS == 92)
	if aS == 92 {
		aa = B
		av = U
		aU = bK
		goto q
	}
	goto ac
n:
	m.StepsLeft = b - 1
	Fn9435(m, X, Y, Z, 16827352, 37)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		K = X
		L = Y
		N = Z
		O = e
		P = c
		Q = as
		R = V
		S = W
		T = 0
		goto d
	}
	goto o
p:
	A = -1
	goto c
r:
	aV = c + 1
	ab = base.B2i32(e != aV)
	t = aV
	goto s
t:
	if ab != 0 {
		y = aa
		f = av
		aX = ab
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	bS = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	bT = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	ac = aw
	ad = bS
	ae = bT
	goto u
v:
	m.StepsLeft = b - 1
	Fn9435(m, ac, ad, ae, 16887669, 25)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bV = m.G1
	if bV == aW {
		K = ac
		L = ad
		N = ae
		O = e
		P = c
		Q = t
		R = V
		S = W
		T = aW
		goto d
	}
	goto w
x:
	A = -1
	goto c
z:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	z = aY
	d = c + 2
	D = aY - 48
	goto A
B:
	switch D {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto ad
	default:
		aD = y
		a8 = f
		a9 = z
		aE = c
		goto G
	case 44:
		o = f
		p = z
		q = d
		goto b
	case 49:
		goto ae
	case 53:
		goto af
	case 54:
		goto ag
	case 62:
		bi = f
		bj = z
		bk = d
		goto V
	case 66:
		goto ah
	case 68:
		goto ai
	case 70:
		goto aj
	case 72:
	}
	a0 = 2
	a1 = C + 12
	a2 = 0
	a3 = e - d
	if uint32(a3) <= uint32(e) {
		goto ak
	}
	ay = a2
al:
	I = 0
	az = a2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == a0 {
		a7 = a0
		goto an
	}
	if I == ay {
		goto ao
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	a4 = J - 48
	if uint32(a4&255) <= 9 {
		ah = a4
		goto e
	}
	if uint32((J-97)&255) <= 5 {
		goto ap
	}
	if 6 <= uint32((J-65)&255) {
		goto aq
	}
	a5 = J - 55
ar:
	ah = a5
e:
	a6 = I + 1
	if uint32(ah) < 16 {
		I = a6
		az = ah + az<<4
		goto am
	}
	a7 = a6 - 1
an:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a7
as:
	aA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aA != 0 {
		ba = y
		bb = f
		bc = az
		aG = aA
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	ai = aB
	aj = bZ
	ak = b0
	aC = aA
	goto C
ad:
	if uint32(e) <= uint32(t) {
		goto at
	}
	ax = e - t
	E = z - 48
	af = 1
	if uint32(e) < uint32(ax) {
		goto au
	}
	u = ax
av:
	if u == 1 {
		h = E
		i = u
		j = c
		k = ax
		g = af
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if 10 <= uint32((w-48)&255) {
		goto aw
	}
	n = w - 48
ax:
	if 7 < uint32(n) {
		h = E
		i = u
		j = c
		k = n
		g = af
		goto a
	}
	F = n + E<<3
	G = 2
	if u == G {
		h = F
		i = u
		j = c
		k = n
		g = G
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ag = v - 48
	if 10 <= uint32(ag&255) {
		goto ay
	}
	H = ag
az:
	if 7 < uint32(H) {
		h = F
		i = v
		j = H
		k = n
		g = G
		goto a
	}
	aZ = 3
	h = H | F<<(uint(aZ)%32)
	i = v
	j = H
	k = n
	g = aZ
a:
	aH = y
	aI = f
	ao = h
	be = i
	bf = j
	bg = k
	bh = g
	ap = d + g - 1
	goto P
af:
	o = f
	p = 27
	q = d
	goto b
ae:
	o = f
	p = 7
	q = d
	goto b
aj:
	o = f
	p = 11
	q = d
	goto b
ag:
	o = f
	p = 12
	q = d
	goto b
ah:
	o = f
	p = 13
	q = d
	goto b
ai:
	o = f
	p = 9
	q = d
	goto b
at:
	h = 0
	i = e
	j = c
	k = t
	g = 0
	goto a
au:
	u = 0
	goto av
aw:
	if uint32((w-97)&255) < 6 {
		h = E
		i = u
		j = c
		k = w
		g = af
		goto a
	}
	if 6 <= uint32((w-65)&255) {
		h = E
		i = u
		j = c
		k = w
		g = af
		goto a
	}
	n = w - 55
	goto ax
ay:
	if uint32((v-97)&255) < 6 {
		h = F
		i = v
		j = ag
		k = n
		g = G
		goto a
	}
	if 6 <= uint32((v-65)&255) {
		h = F
		i = v
		j = ag
		k = n
		g = G
		goto a
	}
	H = v - 55
	goto az
ak:
	ay = a3
	goto al
ao:
	*(*int32)(unsafe.Add(a, uint32(a1))) = ay
	goto as
ap:
	ah = J - 87
	goto e
aq:
	a5 = -1
	goto ar
D:
	m.StepsLeft = b - 1
	Fn9435(m, ai, aj, ak, 16874194, 18)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		K = ai
		L = aj
		N = ak
		O = e
		P = aC
		Q = t
		R = d
		S = D
		T = 2
		goto d
	}
	goto E
F:
	A = -1
	goto c
H:
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	al = aF
	am = b5
	an = b6
	goto I
J:
	m.StepsLeft = b - 1
	Fn9435(m, al, am, an, 16887727, 26)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = al
		L = am
		N = an
		O = e
		P = aE
		Q = t
		R = d
		S = D
		T = 3
		goto d
	}
	goto K
L:
	A = -1
	goto c
N:
	bd = d
	goto O
Q:
	if uint32(ao) < 256 {
		o = aI
		p = ao
		q = ap
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	aK = aJ
	aq = cc
	ar = cd
	goto R
S:
	m.StepsLeft = b - 1
	Fn9435(m, aK, aq, ar, 16884394, 19)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		K = aK
		L = aq
		N = ar
		O = be
		P = bf
		Q = bg
		R = ap
		S = bh
		T = 4
		goto d
	}
	goto T
U:
	A = -1
	goto c
W:
	bl = bj
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	goto Z
aa:
	m.G0 = C + 16
	m.StepsLeft = b
	return A
}
func Fn9757(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if l3|h != 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if i == h {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	av = n
	K = l
	s = aW
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	w = be
	j = bb | base.I64_extend_i32_u(base.B2i32(bc|bd != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	av = a8
	K = a7
	s = 16 - aY
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
